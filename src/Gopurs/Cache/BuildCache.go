// Handwritten FFI for Gopurs.Cache.BuildCache; keep in sync with the .purs foreign imports.
package Gopurs_Cache_BuildCache

import "gopurs/output/gopurs_build_cache"

func Exchange(request string) string {
	return gopurs_build_cache.Exchange(request)
}

func SessionExchange(request string) string {
	return gopurs_build_cache.SessionExchange(request)
}

func SessionExchangeOnMiss(request string, onMiss func(string)) string {
	return gopurs_build_cache.SessionExchangeOnMiss(request, onMiss)
}

func WriteStagedFile(stage, relPath, content string) bool {
	return gopurs_build_cache.WriteStagedFile(stage, relPath, content)
}

func HasDirectFrozenInputs(stage string) bool {
	return gopurs_build_cache.HasDirectFrozenInputs(stage)
}

func ReadFrozenInput(stage, name string) string {
	return gopurs_build_cache.ReadFrozenInput(stage, name)
}

func HasSharedInput(output, sha string) bool {
	return gopurs_build_cache.HasSharedInput(output, sha)
}

func ReadSharedInput(output, sha string) string {
	return gopurs_build_cache.ReadSharedInput(output, sha)
}

func ReadSnapshotStamp(path string) string {
	return gopurs_build_cache.ReadSnapshotStamp(path)
}

func ReadProofEnvelopeHash(path string) string {
	return gopurs_build_cache.ReadProofEnvelopeHash(path)
}

func PruneReachableModules(rootModule, ffiDir string, names, paths, depsCsvs []string) string {
	return gopurs_build_cache.PruneReachableModules(rootModule, ffiDir, names, paths, depsCsvs)
}
