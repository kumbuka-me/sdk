// Package build implements development-time validation and Go and TinyGo WASI packaging.
// It is a host tool, not a guest capability.
package build

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/kumbuka-me/sdk/pluginpackage"
)

// Build validates and compiles a project, then writes a deterministic package.
func Build(ctx context.Context, directory, destination string) error {
	return BuildWithCompiler(ctx, directory, destination, "go")
}

// BuildWithCompiler builds a package with an explicitly selected WASI compiler.
func BuildWithCompiler(ctx context.Context, directory, destination, compiler string) error {
	if compiler != "go" && compiler != "tinygo" {
		return fmt.Errorf("unsupported compiler %q: choose go or tinygo", compiler)
	}
	project, err := loadProject(directory)
	if err != nil {
		return err
	}
	if project.manifest.RequiresWASM() {
		wasm, err := compileWASM(ctx, directory, project.toolchain, compiler)
		if err != nil {
			return err
		}
		project.files["plugin.wasm"] = wasm
	}

	archive, err := writeArchive(project.files)
	if err != nil {
		return err
	}
	if _, err := pluginpackage.Read(archive); err != nil {
		return err
	}
	return writePackage(destination, archive)
}

// compileWASM builds one plugin with the selected compiler and validated module toolchain.
func compileWASM(ctx context.Context, directory, toolchain, compiler string) ([]byte, error) {
	temporary, err := os.MkdirTemp("", "kumbuka-plugin-build-*")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(temporary) }()

	outputPath := filepath.Join(temporary, "plugin.wasm")
	executable, arguments := compilerCommand(compiler, outputPath)
	command := exec.CommandContext(ctx, executable, arguments...)
	command.Dir = directory
	command.Env = wasmBuildEnvironment(toolchain)
	if output, err := command.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("build %s with %s: %w\n%s", directory, compiler, err, output)
	}
	return readRegular(outputPath, pluginpackage.MaxWASMBytes)
}

// compilerCommand preserves the shared reactor ABI for both supported compilers.
func compilerCommand(compiler, outputPath string) (string, []string) {
	if compiler == "tinygo" {
		return "tinygo", []string{"build", "-target=wasip1", "-buildmode=c-shared", "-buildvcs=false", "-no-debug", "-o", outputPath, "."}
	}
	return "go", []string{"build", "-trimpath", "-buildvcs=false", "-buildmode=c-shared", "-ldflags=-s -w -buildid=", "-o", outputPath, "."}
}

// wasmBuildEnvironment returns a clean environment for deterministic WASI compilation.
func wasmBuildEnvironment(toolchain string) []string {
	environment := make([]string, 0, len(os.Environ())+6)
	for _, value := range os.Environ() {
		key, _, _ := strings.Cut(value, "=")
		switch key {
		case "GOOS", "GOARCH", "GOFLAGS", "GOWORK", "GOTOOLCHAIN", "CGO_ENABLED":
			continue
		}
		environment = append(environment, value)
	}
	return append(
		environment,
		"GOOS=wasip1",
		"GOARCH=wasm",
		"CGO_ENABLED=0",
		"GOFLAGS=",
		"GOWORK=off",
		"GOTOOLCHAIN="+toolchain,
	)
}

// writeArchive serializes validated package files into a deterministic ZIP archive.
func writeArchive(files map[string][]byte) ([]byte, error) {
	if len(files) > pluginpackage.MaxFiles {
		return nil, fmt.Errorf("too many plugin files")
	}

	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)

	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	for _, name := range names {
		header := &zip.FileHeader{Name: name, Method: zip.Deflate}
		header.SetMode(0o644)
		writer, err := archive.CreateHeader(header)
		if err != nil {
			return nil, err
		}
		if _, err := writer.Write(files[name]); err != nil {
			return nil, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

// writePackage atomically replaces a package only when its contents changed.
func writePackage(destination string, archive []byte) error {
	directory := filepath.Dir(destination)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return err
	}

	previous, _ := os.ReadFile(destination)
	if bytes.Equal(previous, archive) {
		return nil
	}

	temporary, err := os.CreateTemp(directory, "."+filepath.Base(destination)+".tmp-*")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer func() { _ = os.Remove(temporaryPath) }()

	if err := temporary.Chmod(0o644); err != nil {
		_ = temporary.Close()
		return err
	}
	if _, err := temporary.Write(archive); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(temporaryPath, destination)
}
