package build

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCompilerSelection(t *testing.T) {
	for _, compiler := range []string{"go", "tinygo"} {
		executable, args := compilerCommand(compiler, "out.wasm")
		assert.Equal(t, compiler, executable)
		assert.Contains(t, args, "-buildmode=c-shared")
		assert.Contains(t, args, "out.wasm")
		if compiler == "tinygo" {
			assert.Contains(t, args, "-target=wasip1")
			assert.Contains(t, args, "-no-debug")
			assert.NotContains(t, args, "-trimpath")
		}
	}
	assert.ErrorContains(t, BuildWithCompiler(context.Background(), t.TempDir(), "unused", "unknown"), "unsupported compiler")
}
