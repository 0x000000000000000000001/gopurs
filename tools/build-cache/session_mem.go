package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

type memFrozenStage struct {
	output     string
	byName     map[string][]byte
	index      map[string]frozenInput
	mu         sync.Mutex
	localPack  *os.File
	sharedPack *os.File
}

type memStageSnapEntry struct {
	observedTast map[string]tastObservedModule
	tastDirStamp fileStatStamp
}

type memStagePkgSourceEntry struct {
	stamp fileStatStamp
	sha   string
	data  []byte
}

var (
	memStageMu         sync.RWMutex
	memStageFiles      = map[string]map[string][]byte{}
	memFrozenStages    = map[string]*memFrozenStage{}
	memStageSnaps      = map[string]memStageSnapEntry{}
	memStagePkgSources = map[string]map[string]memStagePkgSourceEntry{}
)

func lookupMemStagePkgSource(stage, path string) ([]byte, string, bool) {
	if stage == "" || path == "" || statCacheDisabled() {
		return nil, "", false
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, "", false
	}
	st, ok := fileStampFromInfo(info)
	if !ok || !statStampTrustworthy(st) {
		return nil, "", false
	}
	memStageMu.RLock()
	bucket := memStagePkgSources[stage]
	var entry memStagePkgSourceEntry
	var hit bool
	if bucket != nil {
		entry, hit = bucket[path]
	}
	memStageMu.RUnlock()
	if !hit || entry.stamp != st {
		return nil, "", false
	}
	return entry.data, entry.sha, true
}

func storeMemStagePkgSource(stage, path string, data []byte, sha string) {
	if stage == "" || path == "" || statCacheDisabled() {
		return
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return
	}
	st, ok := fileStampFromInfo(info)
	if !ok || !statStampTrustworthy(st) {
		return
	}
	memStageMu.Lock()
	bucket := memStagePkgSources[stage]
	if bucket == nil {
		bucket = make(map[string]memStagePkgSourceEntry, 256)
		memStagePkgSources[stage] = bucket
	}
	bucket[path] = memStagePkgSourceEntry{stamp: st, sha: sha, data: data}
	memStageMu.Unlock()
}

func registerMemStageSnap(stage string, obs map[string]tastObservedModule, dirSt fileStatStamp) {
	if stage == "" || len(obs) == 0 {
		return
	}
	memStageMu.Lock()
	memStageSnaps[stage] = memStageSnapEntry{observedTast: obs, tastDirStamp: dirSt}
	memStageMu.Unlock()
}

func lookupMemStageSnap(stage string) (map[string]tastObservedModule, fileStatStamp, bool) {
	if stage == "" {
		return nil, fileStatStamp{}, false
	}
	memStageMu.RLock()
	entry, ok := memStageSnaps[stage]
	memStageMu.RUnlock()
	if !ok {
		return nil, fileStatStamp{}, false
	}
	return entry.observedTast, entry.tastDirStamp, true
}

// ReadSnapshotStamp extracts sha256(snapshot.compiler + "/" + tast.digest)
// from a manifest.json or session.json file without decoding the entire
// document into PureScript JSON AST nodes. Returns "" on any error or mismatch.
func ReadSnapshotStamp(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var doc struct {
		Snapshot struct {
			Compiler string `json:"compiler"`
			Inputs   []struct {
				Name   string `json:"name"`
				Kind   string `json:"kind"`
				Digest string `json:"digest"`
			} `json:"inputs"`
		} `json:"snapshot"`
	}
	if json.Unmarshal(data, &doc) != nil {
		return ""
	}
	if doc.Snapshot.Compiler == "" {
		return ""
	}
	tastDigest := ""
	tastCount := 0
	for _, in := range doc.Snapshot.Inputs {
		if in.Name == "tast" && in.Kind == "tast" {
			tastDigest = in.Digest
			tastCount++
		}
	}
	if tastCount != 1 {
		return ""
	}
	return digest([]byte(doc.Snapshot.Compiler + "/" + tastDigest))
}

// ReadProofEnvelopeHash verifies the SHA-256 envelope of proof.json in native
// Go and returns its hash without decoding the inner PureScript payload.
// Returns "" on any error or hash mismatch.
func ReadProofEnvelopeHash(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var env struct {
		Hash    string `json:"hash"`
		Payload string `json:"payload"`
	}
	if json.Unmarshal(data, &env) != nil || env.Hash == "" {
		return ""
	}
	if digest([]byte(env.Payload)) != env.Hash {
		return ""
	}
	return env.Hash
}

// WriteStagedFile records a private stage artifact (such as modules/<mod>/<n>.json)
// in memory for the current in-process native Go build, avoiding thousands of
// short-lived temp files and APFS unlinks. Returns false when GOPURS_KEEP_STAGE=1
// so callers fall back to disk staging.
func WriteStagedFile(stage, relPath, content string) bool {
	if stage == "" || relPath == "" || os.Getenv("GOPURS_KEEP_STAGE") == "1" {
		return false
	}
	memStageMu.Lock()
	bucket := memStageFiles[stage]
	if bucket == nil {
		bucket = make(map[string][]byte, 256)
		memStageFiles[stage] = bucket
	}
	bucket[relPath] = []byte(content)
	memStageMu.Unlock()
	return true
}

func readMemStagedFile(stage, relPath string) ([]byte, bool) {
	memStageMu.RLock()
	bucket := memStageFiles[stage]
	var data []byte
	var ok bool
	if bucket != nil {
		data, ok = bucket[relPath]
	}
	memStageMu.RUnlock()
	return data, ok
}

func registerMemFrozenInputs(stage, output string, entries []frozenInput, memByName map[string][]byte) {
	if stage == "" || os.Getenv("GOPURS_KEEP_STAGE") == "1" {
		return
	}
	idx := make(map[string]frozenInput, len(entries))
	for _, entry := range entries {
		idx[entry.Name] = entry
	}
	memStageMu.Lock()
	memFrozenStages[stage] = &memFrozenStage{
		output: output,
		byName: memByName,
		index:  idx,
	}
	memStageMu.Unlock()
}

// HasDirectFrozenInputs reports whether ReadFrozenInput can serve frozen TAST
// corefn.json files directly without materializing stage/input/<mod>/corefn.json.
func HasDirectFrozenInputs(stage string) bool {
	if stage == "" || os.Getenv("GOPURS_KEEP_STAGE") == "1" {
		return false
	}
	memStageMu.RLock()
	_, ok := memFrozenStages[stage]
	memStageMu.RUnlock()
	return ok
}

// ReadFrozenInput returns the hash-verified frozen corefn.json text for module
// name from memory or the frozen pack without writing a temporary file to disk.
// Returns "" on miss or verification error so callers fall back safely.
func ReadFrozenInput(stage, name string) string {
	if stage == "" || name == "" || os.Getenv("GOPURS_KEEP_STAGE") == "1" {
		return ""
	}
	memStageMu.RLock()
	fs := memFrozenStages[stage]
	memStageMu.RUnlock()
	if fs == nil {
		return ""
	}
	if raw, ok := fs.byName[name]; ok {
		return string(raw)
	}
	entry, ok := fs.index[name]
	if !ok {
		return ""
	}
	fs.mu.Lock()
	var pack *os.File
	var err error
	if entry.Store == "shared" {
		if fs.sharedPack == nil {
			fs.sharedPack, err = openFrozenInputFile(filepath.Join(fs.output, ".gopurs-cache", "input-store-v1.pack"))
		}
		pack = fs.sharedPack
	} else {
		if fs.localPack == nil {
			fs.localPack, err = openFrozenInputFile(filepath.Join(stage, "input.pack"))
		}
		pack = fs.localPack
	}
	fs.mu.Unlock()
	if err != nil || pack == nil {
		return ""
	}
	data := make([]byte, int(entry.Object.Bytes))
	if _, err := pack.ReadAt(data, entry.Offset); err != nil && !(err == io.EOF && len(data) == 0) {
		return ""
	}
	if digest(data) != entry.Object.SHA256 {
		return ""
	}
	return string(data)
}

type memPinnedPackEntry struct {
	cacheDir string
	paths    []string
}

var (
	memPinnedMu    sync.Mutex
	memPinnedPacks = map[string]memPinnedPackEntry{}
)

func registerPinnedPacks(stage, cacheDir string, paths []string) {
	if stage == "" || len(paths) == 0 {
		return
	}
	memPinnedMu.Lock()
	memPinnedPacks[stage] = memPinnedPackEntry{cacheDir: cacheDir, paths: paths}
	memPinnedMu.Unlock()
}

func takePinnedPacks(stage string) (string, []string) {
	if stage == "" {
		return "", nil
	}
	memPinnedMu.Lock()
	entry := memPinnedPacks[stage]
	delete(memPinnedPacks, stage)
	memPinnedMu.Unlock()
	return entry.cacheDir, entry.paths
}

func forgetMemStage(stage string) {
	if stage == "" {
		return
	}
	memStageMu.Lock()
	delete(memStageFiles, stage)
	delete(memStageSnaps, stage)
	delete(memStagePkgSources, stage)
	fs := memFrozenStages[stage]
	delete(memFrozenStages, stage)
	memStageMu.Unlock()
	if fs != nil {
		fs.mu.Lock()
		if fs.localPack != nil {
			_ = fs.localPack.Close()
			fs.localPack = nil
		}
		if fs.sharedPack != nil {
			_ = fs.sharedPack.Close()
			fs.sharedPack = nil
		}
		fs.mu.Unlock()
	}
}

// PruneReachableModules computes the exact set of modules reachable from rootModule
// by traversing PureScript CoreFn module deps and any Go FFI cross-module references,
// returning a newline-separated list of reachable module names.
func PruneReachableModules(rootModule, ffiDir string, names, paths, depsCsvs []string) string {
	n := len(names)
	if n == 0 || rootModule == "" {
		return strings.Join(names, "\n")
	}
	byName := make(map[string]int, n)
	goModToPursMod := make(map[string]string, n)
	for i, name := range names {
		byName[name] = i
		goModToPursMod[strings.ReplaceAll(name, ".", "_")] = name
	}
	if _, ok := byName[rootModule]; !ok {
		return strings.Join(names, "\n")
	}
	workspace, _ := os.Getwd()
	if workspace != "" {
		if resolved, err := filepath.EvalSymlinks(workspace); err == nil {
			workspace = resolved
		}
	}
	// Pre-index any Go FFI files under ffiDir once (O(F) instead of O(N*roots) stats).
	ffiExtraByMod := map[string]string{}
	if workspace != "" && ffiDir != "" {
		ffiRoot := absolute(workspace, ffiDir)
		_ = filepath.WalkDir(ffiRoot, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".go") {
				return nil
			}
			rel, rErr := filepath.Rel(ffiRoot, p)
			if rErr != nil {
				return nil
			}
			rel = filepath.ToSlash(strings.TrimSuffix(rel, ".go"))
			rel = strings.TrimPrefix(rel, "src/")
			modSlash := strings.ReplaceAll(rel, "/", ".")
			if _, ok := byName[modSlash]; ok {
				ffiExtraByMod[modSlash] = p
			} else if _, ok := byName[rel]; ok {
				ffiExtraByMod[rel] = p
			}
			return nil
		})
	}

	seen := make(map[string]bool, n)
	seen[rootModule] = true
	queue := []string{rootModule}
	for head := 0; head < len(queue); head++ {
		mod := queue[head]
		idx, ok := byName[mod]
		if !ok {
			continue
		}
		if idx < len(depsCsvs) && depsCsvs[idx] != "" {
			for _, dep := range strings.Split(depsCsvs[idx], ",") {
				if dep == "" || seen[dep] {
					continue
				}
				if _, exists := byName[dep]; exists {
					seen[dep] = true
					queue = append(queue, dep)
				}
			}
		}
		if workspace != "" {
			var ffiBytes []byte
			if idx < len(paths) && paths[idx] != "" {
				cand := paths[idx]
				if strings.HasSuffix(cand, ".purs") {
					cand = strings.TrimSuffix(cand, ".purs") + ".go"
				}
				if data, okRead := readPruneFFIFileCached(absolute(workspace, cand)); okRead {
					ffiBytes = data
				}
			}
			if len(ffiBytes) == 0 {
				if extraPath, okExtra := ffiExtraByMod[mod]; okExtra {
					if data, okRead := readPruneFFIFileCached(extraPath); okRead {
						ffiBytes = data
					}
				}
			}
			if len(ffiBytes) > 0 {
				for _, dep := range scanFFIModuleRefs(ffiBytes, goModToPursMod) {
					if !seen[dep] {
						seen[dep] = true
						queue = append(queue, dep)
					}
				}
			}
		}
	}
	sort.Strings(queue)
	return strings.Join(queue, "\n")
}
