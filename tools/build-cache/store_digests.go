package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Content-addressed TAST metadata cache keyed strictly by SHA-256 of the raw
// corefn.json bytes. Because every property here is a pure function of the
// exact bytes already hashed, cache hits are cryptographically exact.
type tastHeaderEntry struct {
	Imports    []string `json:"i,omitempty"`
	ReExports  []string `json:"r,omitempty"`
	ModulePath string   `json:"p,omitempty"`
	Foreign    []string `json:"f,omitempty"`
	ValidTast  bool     `json:"v"`
}

type tastHeaderDiskCache struct {
	Schema  int                        `json:"schema"`
	Entries map[string]tastHeaderEntry `json:"entries"`
}

var tastHeaders = struct {
	mu      sync.RWMutex
	entries map[string]tastHeaderEntry
	loaded  map[string]bool
	dirty   map[string]bool
}{
	entries: map[string]tastHeaderEntry{},
	loaded:  map[string]bool{},
	dirty:   map[string]bool{},
}

func loadTastHeaderCache(cacheDir string) {
	if cacheDir == "" {
		return
	}
	tastHeaders.mu.RLock()
	already := tastHeaders.loaded[cacheDir]
	tastHeaders.mu.RUnlock()
	if already {
		return
	}
	path := filepath.Join(cacheDir, "tast-headers-v1.json")
	data, err := os.ReadFile(path)
	tastHeaders.mu.Lock()
	defer tastHeaders.mu.Unlock()
	if tastHeaders.loaded[cacheDir] {
		return
	}
	tastHeaders.loaded[cacheDir] = true
	if err != nil {
		return
	}
	var disk tastHeaderDiskCache
	if json.Unmarshal(data, &disk) != nil || disk.Schema != 1 || disk.Entries == nil {
		return
	}
	for sha, entry := range disk.Entries {
		if digestPattern.MatchString(sha) {
			if _, exists := tastHeaders.entries[sha]; !exists {
				tastHeaders.entries[sha] = entry
			}
		}
	}
}

func saveTastHeaderCache(cacheDir string, keepSHAs []string) {
	if cacheDir == "" || len(keepSHAs) == 0 {
		return
	}
	tastHeaders.mu.Lock()
	if !tastHeaders.dirty[cacheDir] {
		tastHeaders.mu.Unlock()
		return
	}
	snapshot := make(map[string]tastHeaderEntry, len(keepSHAs))
	for _, sha := range keepSHAs {
		if entry, ok := tastHeaders.entries[sha]; ok {
			snapshot[sha] = entry
		}
	}
	tastHeaders.dirty[cacheDir] = false
	tastHeaders.mu.Unlock()
	if len(snapshot) == 0 {
		return
	}
	data, err := json.Marshal(tastHeaderDiskCache{Schema: 1, Entries: snapshot})
	if err != nil {
		return
	}
	_ = os.MkdirAll(cacheDir, 0700)
	_ = atomicReplaceFileFast(filepath.Join(cacheDir, "tast-headers-v1.json"), data, 0600)
}

func lookupTastHeader(sha string) (tastHeaderEntry, bool) {
	tastHeaders.mu.RLock()
	entry, ok := tastHeaders.entries[sha]
	tastHeaders.mu.RUnlock()
	return entry, ok
}

func parseTastHeader(sha string, data []byte, cacheDir string) (tastHeaderEntry, bool, error) {
	tastHeaders.mu.RLock()
	entry, ok := tastHeaders.entries[sha]
	tastHeaders.mu.RUnlock()
	if ok {
		return entry, true, nil
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return tastHeaderEntry{}, false, err
	}
	isArray := func(key string) bool {
		v := bytes.TrimSpace(raw[key])
		return len(v) > 0 && v[0] == '['
	}
	parsed := tastHeaderEntry{
		ValidTast: isArray("typeTable") && isArray("dataDecls") && isArray("classDecls"),
	}
	if v := raw["imports"]; len(v) > 0 {
		var imps []struct {
			ModuleName []string `json:"moduleName"`
		}
		if json.Unmarshal(v, &imps) == nil {
			for _, imp := range imps {
				if len(imp.ModuleName) > 0 {
					parsed.Imports = append(parsed.Imports, strings.Join(imp.ModuleName, "."))
				}
			}
		}
	}
	if v := bytes.TrimSpace(raw["reExports"]); len(v) > 0 && v[0] == '{' {
		var re map[string]json.RawMessage
		if json.Unmarshal(v, &re) == nil {
			for k := range re {
				parsed.ReExports = append(parsed.ReExports, k)
			}
			sort.Strings(parsed.ReExports)
		}
	}
	if v := raw["modulePath"]; len(v) > 0 {
		_ = json.Unmarshal(v, &parsed.ModulePath)
	}
	if v := raw["foreign"]; len(v) > 0 {
		_ = json.Unmarshal(v, &parsed.Foreign)
	}
	tastHeaders.mu.Lock()
	tastHeaders.entries[sha] = parsed
	if cacheDir != "" {
		tastHeaders.dirty[cacheDir] = true
	}
	tastHeaders.mu.Unlock()
	return parsed, false, nil
}

// In-process digest memoization for large immutable executables (the frozen
// compiler snapshot inside GOPURS_COMPILER_SNAPSHOT and multi-MB Go toolchain
// binaries), always verified against (path, dev, ino, size, modTimeNano).
type largeBinaryStamp struct {
	resolved string
	dev      uint64
	ino      uint64
	size     int64
	modNano  int64
}

var largeBinaryDigests = struct {
	mu      sync.RWMutex
	entries map[largeBinaryStamp]string
	pending map[string]*pendingBinaryDigest
}{
	entries: map[largeBinaryStamp]string{},
	pending: map[string]*pendingBinaryDigest{},
}

type pendingBinaryDigest struct {
	done   chan struct{}
	stamp  largeBinaryStamp
	digest string
	ok     bool
}

func lookupCachedTastHeader(sha string) (tastHeaderEntry, bool) {
	tastHeaders.mu.RLock()
	entry, ok := tastHeaders.entries[sha]
	tastHeaders.mu.RUnlock()
	return entry, ok
}

func startBackgroundBinaryDigest(path string, sourcePath string) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.Mode().IsRegular() {
		return
	}
	dev, ino, ok := statDevIno(info)
	if !ok {
		return
	}
	stamp := largeBinaryStamp{
		resolved: resolved,
		dev:      dev,
		ino:      ino,
		size:     info.Size(),
		modNano:  info.ModTime().UnixNano(),
	}
	if cached, hit := lookupToolBinaryDigest(resolved, info); hit {
		largeBinaryDigests.mu.Lock()
		largeBinaryDigests.entries[stamp] = cached
		largeBinaryDigests.mu.Unlock()
		return
	}
	// When target is a kernel-verified CoW clone or hardlink of the running
	// executable, reuse the persistent digest cache keyed by the stable source
	// executable stat stamp rather than re-hashing hundreds of MB per process.
	var srcInfo os.FileInfo
	if sourcePath != "" && sameRunningBinary(sourcePath) {
		if si, serr := os.Stat(sourcePath); serr == nil && si.Mode().IsRegular() && si.Size() == info.Size() {
			srcInfo = si
			if cached, hit := lookupToolBinaryDigest(sourcePath, si); hit {
				largeBinaryDigests.mu.Lock()
				largeBinaryDigests.entries[stamp] = cached
				largeBinaryDigests.mu.Unlock()
				return
			}
		}
	}
	p := &pendingBinaryDigest{done: make(chan struct{}), stamp: stamp}
	largeBinaryDigests.mu.Lock()
	largeBinaryDigests.pending[resolved] = p
	largeBinaryDigests.mu.Unlock()
	go func() {
		defer close(p.done)
		f, err := os.Open(resolved)
		if err != nil {
			return
		}
		defer f.Close()
		h, _, err := digestReader(f)
		if err != nil {
			return
		}
		p.digest = h
		p.ok = true
		largeBinaryDigests.mu.Lock()
		largeBinaryDigests.entries[stamp] = h
		delete(largeBinaryDigests.pending, resolved)
		largeBinaryDigests.mu.Unlock()
		if srcInfo != nil && sameRunningBinary(sourcePath) {
			storeToolBinaryDigest(sourcePath, srcInfo, h)
		} else {
			storeToolBinaryDigest(resolved, info, h)
		}
	}()
}

func lookupLargeBinaryDigest(resolved string, info os.FileInfo) (string, largeBinaryStamp, bool) {
	if info == nil {
		return "", largeBinaryStamp{}, false
	}
	frozenRoot := os.Getenv(compilerSnapshotEnv)
	inFrozen := frozenRoot != "" && strings.HasPrefix(resolved, frozenRoot+string(filepath.Separator))
	if !inFrozen && info.Size() < 4<<20 {
		return "", largeBinaryStamp{}, false
	}
	dev, ino, ok := statDevIno(info)
	if !ok {
		return "", largeBinaryStamp{}, false
	}
	stamp := largeBinaryStamp{
		resolved: resolved,
		dev:      dev,
		ino:      ino,
		size:     info.Size(),
		modNano:  info.ModTime().UnixNano(),
	}
	largeBinaryDigests.mu.RLock()
	d, hit := largeBinaryDigests.entries[stamp]
	pend := largeBinaryDigests.pending[resolved]
	largeBinaryDigests.mu.RUnlock()
	if hit {
		return d, stamp, true
	}
	if cached, diskHit := lookupToolBinaryDigest(resolved, info); diskHit {
		largeBinaryDigests.mu.Lock()
		largeBinaryDigests.entries[stamp] = cached
		largeBinaryDigests.mu.Unlock()
		return cached, stamp, true
	}
	if pend != nil && pend.stamp == stamp {
		<-pend.done
		if pend.ok {
			return pend.digest, stamp, true
		}
	}
	return "", stamp, false
}

func storeLargeBinaryDigest(stamp largeBinaryStamp, d string) {
	if stamp.resolved == "" {
		return
	}
	largeBinaryDigests.mu.Lock()
	largeBinaryDigests.entries[stamp] = d
	largeBinaryDigests.mu.Unlock()
}

type fileStatStamp struct {
	Dev     uint64 `json:"d"`
	Ino     uint64 `json:"i"`
	Size    int64  `json:"s"`
	MtimeNs int64  `json:"m"`
	CtimeNs int64  `json:"c"`
}

type statDigestEntry struct {
	Stamp  fileStatStamp `json:"st"`
	SHA256 string        `json:"h"`
}

type statDigestDiskFile struct {
	Schema  int                        `json:"schema"`
	Entries map[string]statDigestEntry `json:"entries"`
}

const statCacheSchema = 1

type devInoKey struct {
	Dev uint64
	Ino uint64
}

var statDigests = struct {
	mu      sync.RWMutex
	entries map[string]statDigestEntry
	byInode map[devInoKey]statDigestEntry
	loaded  map[string]bool
	dirty   map[string]map[string]statDigestEntry
}{
	entries: map[string]statDigestEntry{},
	byInode: map[devInoKey]statDigestEntry{},
	loaded:  map[string]bool{},
	dirty:   map[string]map[string]statDigestEntry{},
}

func statCacheDisabled() bool {
	return os.Getenv("GOPURS_VERIFY_HASHES") == "1"
}

func fileStampFromInfo(info os.FileInfo) (fileStatStamp, bool) {
	if info == nil || !info.Mode().IsRegular() {
		return fileStatStamp{}, false
	}
	dev, ino, ok := statDevIno(info)
	if !ok {
		return fileStatStamp{}, false
	}
	ctime, okC := statCtimeNano(info)
	if !okC {
		return fileStatStamp{}, false
	}
	return fileStatStamp{
		Dev:     dev,
		Ino:     ino,
		Size:    info.Size(),
		MtimeNs: info.ModTime().UnixNano(),
		CtimeNs: ctime,
	}, true
}

// Guard against coarse-timestamp filesystems (classic "racy git" condition):
// sub-millisecond timestamps (APFS, ext4, xfs) distinguish rapid overwrites;
// coarser timestamps require both ctime and mtime to be at least 2s old before
// trusting a stat hit (so preserved older mtimes with a fresh coarse ctime still
// force content hashing).
func statStampTrustworthy(stamp fileStatStamp) bool {
	if stamp.MtimeNs%1_000_000 != 0 || stamp.CtimeNs%1_000_000 != 0 {
		return true
	}
	cutoff := time.Now().UnixNano() - int64(2*time.Second)
	return stamp.CtimeNs <= cutoff && stamp.MtimeNs <= cutoff
}

func loadStatDigestCache(cacheDir string) {
	if cacheDir == "" || statCacheDisabled() {
		return
	}
	statDigests.mu.RLock()
	already := statDigests.loaded[cacheDir]
	statDigests.mu.RUnlock()
	if already {
		return
	}
	path := filepath.Join(cacheDir, "stat-cache-v1.json")
	data, err := os.ReadFile(path)
	statDigests.mu.Lock()
	defer statDigests.mu.Unlock()
	if statDigests.loaded[cacheDir] {
		return
	}
	statDigests.loaded[cacheDir] = true
	if err != nil {
		return
	}
	var disk statDigestDiskFile
	if json.Unmarshal(data, &disk) != nil || disk.Schema != statCacheSchema || disk.Entries == nil {
		return
	}
	for p, entry := range disk.Entries {
		if digestPattern.MatchString(entry.SHA256) {
			if _, exists := statDigests.entries[p]; !exists {
				statDigests.entries[p] = entry
			}
			if entry.Stamp.Ino != 0 {
				key := devInoKey{entry.Stamp.Dev, entry.Stamp.Ino}
				if _, exists := statDigests.byInode[key]; !exists {
					statDigests.byInode[key] = entry
				}
			}
		}
	}
}

func saveStatDigestCache(cacheDir string) {
	if cacheDir == "" || statCacheDisabled() {
		return
	}
	statDigests.mu.Lock()
	updates := statDigests.dirty[cacheDir]
	if len(updates) == 0 {
		statDigests.mu.Unlock()
		return
	}
	delete(statDigests.dirty, cacheDir)
	statDigests.mu.Unlock()

	path := filepath.Join(cacheDir, "stat-cache-v1.json")
	merged := map[string]statDigestEntry{}
	if existing, err := os.ReadFile(path); err == nil {
		var disk statDigestDiskFile
		if json.Unmarshal(existing, &disk) == nil && disk.Schema == statCacheSchema && disk.Entries != nil {
			merged = disk.Entries
		}
	}
	for p, entry := range updates {
		merged[p] = entry
	}
	// Keep the sidecar bounded so it stays sub-millisecond to load.
	if len(merged) > 8192 {
		trimmed := make(map[string]statDigestEntry, len(updates))
		for p, entry := range updates {
			trimmed[p] = entry
		}
		merged = trimmed
	}
	data, err := json.Marshal(statDigestDiskFile{Schema: statCacheSchema, Entries: merged})
	if err != nil {
		return
	}
	_ = os.MkdirAll(cacheDir, 0700)
	_ = atomicReplaceFileFast(path, data, 0600)
}

func lookupStatDigest(path string, info os.FileInfo) (string, fileStatStamp, bool) {
	if statCacheDisabled() || path == "" {
		return "", fileStatStamp{}, false
	}
	stamp, ok := fileStampFromInfo(info)
	if !ok || !statStampTrustworthy(stamp) {
		return "", stamp, false
	}
	statDigests.mu.RLock()
	entry, hit := statDigests.entries[path]
	if !hit || entry.Stamp != stamp {
		if stamp.Ino != 0 {
			if inodeEntry, okInode := statDigests.byInode[devInoKey{stamp.Dev, stamp.Ino}]; okInode && inodeEntry.Stamp == stamp {
				entry, hit = inodeEntry, true
			}
		}
	}
	statDigests.mu.RUnlock()
	if hit && entry.Stamp == stamp {
		return entry.SHA256, stamp, true
	}
	return "", stamp, false
}

func storeStatDigest(path string, stamp fileStatStamp, sha, persistDir string) {
	if statCacheDisabled() || path == "" || sha == "" || stamp.Ino == 0 {
		return
	}
	entry := statDigestEntry{Stamp: stamp, SHA256: sha}
	statDigests.mu.Lock()
	prev, existed := statDigests.entries[path]
	statDigests.entries[path] = entry
	statDigests.byInode[devInoKey{stamp.Dev, stamp.Ino}] = entry
	if persistDir != "" && (!existed || prev != entry) {
		bucket := statDigests.dirty[persistDir]
		if bucket == nil {
			bucket = map[string]statDigestEntry{}
			statDigests.dirty[persistDir] = bucket
		}
		bucket[path] = entry
	}
	statDigests.mu.Unlock()
}

// Per-user machine-local cache in os.TempDir() for immutable toolchain facts
// (go env output and compiler/go binary SHA-256 digests). Every entry is keyed
// by exact stat (dev, ino, size, mtime, ctime) or goEnvCacheKey, so cold builds
// in fresh output directories avoid re-spawning `go env` (~20ms) and re-hashing
// 59 MB of compiler/toolchain binaries (~50ms).
type globalToolCacheFile struct {
	Schema   int                        `json:"schema"`
	GoEnv    map[string]string          `json:"goEnv,omitempty"`
	Binaries map[string]statDigestEntry `json:"binaries,omitempty"`
}

var globalToolCache = struct {
	mu     sync.RWMutex
	loaded bool
	data   globalToolCacheFile
}{
	data: globalToolCacheFile{Schema: 1, GoEnv: map[string]string{}, Binaries: map[string]statDigestEntry{}},
}

func globalToolCachePath() string {
	return filepath.Join(os.TempDir(), fmt.Sprintf("gopurs-toolcache-v1-%d.json", os.Getuid()))
}

func ensureGlobalToolCacheLoaded() {
	globalToolCache.mu.RLock()
	loaded := globalToolCache.loaded
	globalToolCache.mu.RUnlock()
	if loaded {
		return
	}
	path := globalToolCachePath()
	raw, err := os.ReadFile(path)
	globalToolCache.mu.Lock()
	defer globalToolCache.mu.Unlock()
	if globalToolCache.loaded {
		return
	}
	globalToolCache.loaded = true
	if err != nil {
		return
	}
	var disk globalToolCacheFile
	if json.Unmarshal(raw, &disk) != nil || disk.Schema != 1 {
		return
	}
	if disk.GoEnv == nil {
		disk.GoEnv = map[string]string{}
	}
	if disk.Binaries == nil {
		disk.Binaries = map[string]statDigestEntry{}
	}
	globalToolCache.data = disk
}

func persistGlobalToolCacheLocked() {
	if len(globalToolCache.data.GoEnv) > 32 {
		globalToolCache.data.GoEnv = map[string]string{}
	}
	if len(globalToolCache.data.Binaries) > 64 {
		globalToolCache.data.Binaries = map[string]statDigestEntry{}
	}
	encoded, err := json.Marshal(globalToolCache.data)
	if err != nil {
		return
	}
	_ = atomicReplaceFileFast(globalToolCachePath(), encoded, 0600)
}

func lookupGlobalGoEnv(key string) (string, bool) {
	if statCacheDisabled() || key == "" {
		return "", false
	}
	ensureGlobalToolCacheLoaded()
	globalToolCache.mu.RLock()
	val, ok := globalToolCache.data.GoEnv[key]
	globalToolCache.mu.RUnlock()
	return val, ok && val != ""
}

func storeGlobalGoEnv(key, value string) {
	if statCacheDisabled() || key == "" || value == "" {
		return
	}
	ensureGlobalToolCacheLoaded()
	globalToolCache.mu.Lock()
	if globalToolCache.data.GoEnv[key] != value {
		if len(globalToolCache.data.GoEnv) >= 32 {
			globalToolCache.data.GoEnv = map[string]string{}
		}
		globalToolCache.data.GoEnv[key] = value
		persistGlobalToolCacheLocked()
	}
	globalToolCache.mu.Unlock()
}

func lookupToolBinaryDigest(resolved string, info os.FileInfo) (string, bool) {
	if statCacheDisabled() || resolved == "" {
		return "", false
	}
	stamp, ok := fileStampFromInfo(info)
	if !ok || !statStampTrustworthy(stamp) {
		return "", false
	}
	ensureGlobalToolCacheLoaded()
	globalToolCache.mu.RLock()
	entry, hit := globalToolCache.data.Binaries[resolved]
	globalToolCache.mu.RUnlock()
	if hit && entry.Stamp == stamp && digestPattern.MatchString(entry.SHA256) {
		return entry.SHA256, true
	}
	return "", false
}

func storeToolBinaryDigest(resolved string, info os.FileInfo, sha string) {
	if statCacheDisabled() || resolved == "" || sha == "" {
		return
	}
	stamp, ok := fileStampFromInfo(info)
	if !ok || !statStampTrustworthy(stamp) {
		return
	}
	entry := statDigestEntry{Stamp: stamp, SHA256: sha}
	ensureGlobalToolCacheLoaded()
	globalToolCache.mu.Lock()
	if globalToolCache.data.Binaries[resolved] != entry {
		if len(globalToolCache.data.Binaries) >= 64 {
			globalToolCache.data.Binaries = map[string]statDigestEntry{}
		}
		globalToolCache.data.Binaries[resolved] = entry
		persistGlobalToolCacheLocked()
	}
	globalToolCache.mu.Unlock()
}
