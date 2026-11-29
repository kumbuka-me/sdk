package pluginpackage

import (
	"runtime"
	"testing"
	"weak"

	"github.com/stretchr/testify/require"
)

func TestPackageCacheDoesNotOwnUnusedPackages(t *testing.T) {
	cache := &packageCacheState{}
	reference := populateWeakPackageCache(cache)
	for range 10 {
		runtime.GC()
		if reference.Value() == nil {
			break
		}
	}
	require.Nil(t, reference.Value(), "cache must not retain unused WASM packages")
	require.Nil(t, cache.lookup([32]byte{1}))
}

// Keep the strong reference outside the collecting test's stack frame.
//
//go:noinline
func populateWeakPackageCache(cache *packageCacheState) weak.Pointer[Package] {
	pkg := &Package{digest: [32]byte{1}, wasm: make([]byte, 1<<20)}
	cache.store(pkg)
	return weak.Make(pkg)
}

func TestPackageCacheReusesLivePackages(t *testing.T) {
	cache := &packageCacheState{}
	pkg := &Package{digest: [32]byte{2}}
	require.Same(t, pkg, cache.store(pkg))
	runtime.GC()
	require.Same(t, pkg, cache.lookup(pkg.digest))
	require.Same(t, pkg, cache.store(&Package{digest: pkg.digest}))
	runtime.KeepAlive(pkg)
}
