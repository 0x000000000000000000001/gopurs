// Handwritten FFI for Gopurs.Cache.BuildCache; keep in sync with the .purs foreign imports.
package Gopurs_Cache_BuildCache

import "gopurs/output/gopurs_build_cache"

func Exchange(request string, _ any) string {
	return gopurs_build_cache.Exchange(request)
}

func SessionExchange(request string, _ any) string {
	return gopurs_build_cache.SessionExchange(request)
}

func SessionExchangeOnMiss(request string, onMiss func(string) func(), _ any) string {
	return gopurs_build_cache.SessionExchangeOnMiss(request, func(seed string) {
		onMiss(seed)()
	})
}

func WriteStagedFile(stage, relPath, content string, _ any) bool {
	return gopurs_build_cache.WriteStagedFile(stage, relPath, content)
}

func HasDirectFrozenInputs(stage string, _ any) bool {
	return gopurs_build_cache.HasDirectFrozenInputs(stage)
}

func ReadFrozenInput(stage, name string, _ any) string {
	return gopurs_build_cache.ReadFrozenInput(stage, name)
}

func HasSharedInput(output, sha string, _ any) bool {
	return gopurs_build_cache.HasSharedInput(output, sha)
}

func ReadSharedInput(output, sha string, _ any) string {
	return gopurs_build_cache.ReadSharedInput(output, sha)
}

func ReadSnapshotStamp(path string, _ any) string {
	return gopurs_build_cache.ReadSnapshotStamp(path)
}

func ReadProofEnvelopeHash(path string, _ any) string {
	return gopurs_build_cache.ReadProofEnvelopeHash(path)
}

func PruneReachableModules(rootModule, ffiDir string, names, paths, depsCsvs []string, _ any) string {
	return gopurs_build_cache.PruneReachableModules(rootModule, ffiDir, names, paths, depsCsvs)
}
