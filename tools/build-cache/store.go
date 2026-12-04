package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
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

func startBackgroundBinaryDigest(path string) {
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
		storeToolBinaryDigest(resolved, info, h)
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

type store struct {
	root, cache string
	packs       *packDB
}
type pointer struct {
	Format   string `json:"format"`
	Schema   int    `json:"schema"`
	Manifest Object `json:"manifest"`
}

// The ownership journal is outside the disposable object cache. Before any
// public write it records both old and intended bytes, so an interrupted first
// publication cannot leave an unowned generated file behind.
type ownership struct {
	Format  string        `json:"format"`
	Schema  int           `json:"schema"`
	Output  string        `json:"output"`
	Outputs []OwnedOutput `json:"outputs"`
}
type ownershipEnvelope struct {
	SHA256  string          `json:"sha256"`
	Payload json.RawMessage `json:"payload"`
}

func digest(data []byte) string { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:]) }

type digestScratch struct {
	hash   hash.Hash
	buffer []byte
}

var digestScratches = sync.Pool{New: func() any {
	return &digestScratch{hash: sha256.New(), buffer: make([]byte, 512*1024)}
}}

// Readers used only for integrity do not need to retain the full file. Hide
// WriterTo so os.File's fallback cannot allocate another buffer per object.
// Copy through EOF; an earlier Stat is not a limit on the bytes being hashed.
func digestReader(reader io.Reader) (string, int64, error) {
	scratch := digestScratches.Get().(*digestScratch)
	defer digestScratches.Put(scratch)
	scratch.hash.Reset()
	n, err := io.CopyBuffer(scratch.hash, struct{ io.Reader }{reader}, scratch.buffer)
	if err != nil {
		return "", n, err
	}
	return hex.EncodeToString(scratch.hash.Sum(nil)), n, nil
}

func absolute(root, name string) string {
	if filepath.IsAbs(name) {
		return filepath.Clean(name)
	}
	return filepath.Join(root, name)
}

func strictJSON(data []byte, value any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(value); err != nil {
		return err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("trailing JSON")
	}
	return nil
}

// Exchange is the only host boundary: UTF-8 JSON in/out. The Go compiler links
// it directly; the JS compiler invokes the same code as a small helper process.
func Exchange(request string) string {
	result := Response{Schema: Schema, Status: "error"}
	var req Request
	if err := strictJSON([]byte(request), &req); err != nil {
		result.Reason = err.Error()
	} else {
		response, err := execute(req)
		if err != nil {
			result.Reason = err.Error()
		} else {
			result = response
		}
	}
	data, _ := json.Marshal(result)
	return string(data)
}

func execute(req Request) (Response, error) {
	if req.Schema != Schema {
		return Response{}, fmt.Errorf("request-version")
	}
	if req.Operation != "snapshot" && req.Operation != "lookup" && req.Operation != "publish" {
		return Response{}, fmt.Errorf("unknown operation")
	}
	if req.Spec.Workspace == "" || req.Spec.Output == "" {
		return Response{}, fmt.Errorf("workspace and output are required")
	}
	workspace, err := filepath.Abs(req.Spec.Workspace)
	if err != nil {
		return Response{}, err
	}
	workspace, err = filepath.EvalSymlinks(workspace)
	if err != nil {
		return Response{}, err
	}
	output, err := filepath.EvalSymlinks(absolute(workspace, req.Spec.Output))
	if err != nil {
		return Response{}, err
	}
	stat, err := os.Stat(output)
	if err != nil || !stat.IsDir() {
		return Response{}, fmt.Errorf("output is not a directory: %s", output)
	}
	req.Spec.Workspace = workspace
	req.Spec.Output = output
	s := store{root: output, cache: cacheDirectory(req.Spec)}
	if err := prepareCacheDirectories(req.Spec); err != nil {
		return Response{}, err
	}
	lockPath := publicLockPath(s.root)
	if info, err := os.Lstat(lockPath); err == nil && !info.Mode().IsRegular() {
		return Response{}, fmt.Errorf("cache lock is not a regular file")
	}
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return Response{}, err
	}
	defer lock.Close()
	// Never remove/replace the lock inode. The kernel releases it after crashes,
	// including SIGKILL, and coordinates JS/Go and containers sharing this file.
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return Response{}, err
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	if err := s.ensurePacks(); err != nil {
		return Response{}, err
	}
	var snap Snapshot
	var obsTast map[string]tastObservedModule
	var tastDirSt fileStatStamp
	var hasTastDir bool
	if req.Operation == "publish" && req.expectedSnap != nil && len(req.observedTast) > 0 && req.hasTastDir {
		snap, err = verifySnapshotUnchanged(req.Spec, *req.expectedSnap, req.observedTast, req.tastDirStamp, req.hasTastDir)
		obsTast, tastDirSt, hasTastDir = req.observedTast, req.tastDirStamp, req.hasTastDir
	} else {
		snap, obsTast, tastDirSt, hasTastDir, err = snapshotObserved(req.Spec)
	}
	if err != nil {
		return Response{}, err
	}
	response := Response{Schema: Schema, Status: "snapshot", Snapshot: &snap, observedTast: obsTast, tastDirStamp: tastDirSt, hasTastDir: hasTastDir}
	if req.Operation == "snapshot" {
		return response, nil
	}
	old, reason := s.readManifest()
	owned, err := s.readOwnership()
	if err != nil {
		return Response{}, err
	}
	var coveredOutputs *Manifest
	if req.Operation == "lookup" {
		coveredOutputs = old
	}
	otherOutputs, err := s.otherProfileOutputs(workspace, coveredOutputs)
	if err != nil {
		return Response{}, err
	}
	if req.Operation == "lookup" {
		response.Status = "miss"
		response.Reason = reason
		if old == nil {
			return response, nil
		}
		if !sameOwnership(owned, old.Outputs) {
			response.Reason = "publication-incomplete"
			return response, nil
		}
		if old.Snapshot.Workspace != workspace || old.Snapshot.Output != output || old.Snapshot.Key != snap.Key {
			response.Reason = "inputs-changed"
			return response, nil
		}
		currentPaths := make(map[string]bool, len(old.Outputs))
		for _, out := range old.Outputs {
			currentPaths[out.Path] = true
		}
		for _, out := range otherOutputs {
			if !currentPaths[out.Path] {
				response.Reason = "profile-outputs-changed"
				return response, nil
			}
		}
		for _, out := range old.Outputs {
			if _, err := s.readObject(out.Object); err != nil {
				response.Reason = "object-corrupt"
				return response, nil
			}
			path, err := s.destination(out.Path)
			if err != nil || !fileMatches(path, out.Object) {
				response.Reason = "output-changed"
				return response, nil
			}
		}
		parts := artifacts(*old)
		if err := boundedEach(len(parts), func(i int) error {
			// Publication validated the grammar of these exact bytes. Integrity
			// is checked on every read; reparsing an unchanged committed object
			// proves nothing additional and dominates large no-change builds.
			return s.verifyObject(parts[i].Object)
		}); err != nil {
			// A damaged pack cannot be trusted for a later selective reuse.
			s.invalidateAllPacks()
			response.Reason = "artifact-corrupt"
			return response, nil
		}
		if info, err := os.Lstat(filepath.Join(output, "go.mod")); err != nil || !info.Mode().IsRegular() {
			response.Reason = "go-mod-missing"
			return response, nil
		}
		check, err := snapshot(req.Spec)
		if err != nil {
			return Response{}, err
		}
		if check.Key != snap.Key {
			response.Reason = "inputs-changed"
			return response, nil
		}
		response.Status = "hit"
		response.Reason = ""
		response.Manifest = old
		return response, nil
	}
	if req.ExpectedKey != snap.Key {
		response.Status = "miss"
		response.Reason = "inputs-changed"
		return response, nil
	}
	manifest, stagedData, err := s.stageWithData(req, snap, old)
	if err != nil {
		return Response{}, err
	}
	// A valid committed manifest is also ownership evidence. In particular,
	// recover its obsolete outputs if the journal was removed or truncated to an
	// older valid inventory. The journal still supplies any uncommitted outputs.
	if old != nil && old.Snapshot.Output == output {
		owned = mergeOwnership(owned, old.Outputs)
	}
	if len(otherOutputs) != 0 {
		owned = mergeOwnership(owned, otherOutputs)
	}
	if req.checkLegacy && old == nil && owned == nil {
		if err := s.checkLegacyOutputs(manifest); err != nil {
			return Response{}, err
		}
	}
	// Never infer ownership by scanning *.go. An externally edited obsolete file
	// is a conflict; new intended bytes may replace a damaged current output.
	ownedPaths := map[string]bool{}
	for _, out := range owned {
		ownedPaths[out.Path] = true
	}
	current := map[string]bool{}
	for _, out := range manifest.Outputs {
		current[out.Path] = true
		path, err := s.destination(out.Path)
		if err != nil {
			return Response{}, err
		}
		if !ownedPaths[out.Path] {
			if _, err := os.Lstat(path); err == nil {
				if !fileMatches(path, out.Object) {
					return Response{}, fmt.Errorf("unowned output differs from fresh generation: %s", out.Path)
				}
			} else if !os.IsNotExist(err) {
				return Response{}, err
			}
		}
	}
	obsolete := []string{}
	byPath := map[string][]Object{}
	for _, out := range owned {
		byPath[out.Path] = append(byPath[out.Path], out.Object)
	}
	for relative, versions := range byPath {
		if current[relative] {
			continue
		}
		path, err := s.destination(relative)
		if err != nil {
			return Response{}, err
		}
		if _, err := os.Lstat(path); os.IsNotExist(err) {
			continue
		}
		matches := false
		for _, object := range versions {
			if fileMatches(path, object) {
				matches = true
				break
			}
		}
		if !matches {
			return Response{}, fmt.Errorf("obsolete output modified externally: %s", relative)
		}
		obsolete = append(obsolete, path)
	}
	sort.Strings(obsolete)
	// Staging may be expensive; reject a source edit before touching public files.
	check, err := verifySnapshotUnchanged(req.Spec, snap, obsTast, tastDirSt, hasTastDir)
	if err != nil {
		return Response{}, err
	}
	if check.Key != snap.Key {
		response.Status = "miss"
		response.Reason = "inputs-changed"
		return response, nil
	}
	var alreadySynced map[string]Object
	if old != nil && sameOwnership(owned, old.Outputs) {
		alreadySynced = make(map[string]Object, len(old.Outputs))
		for _, out := range old.Outputs {
			alreadySynced[out.Path] = out.Object
		}
	}
	if err := s.writeOwnership(mergeOwnership(owned, manifest.Outputs)); err != nil {
		return Response{}, err
	}
	if err := s.writeOutputsSyncedWithData(manifest.Outputs, alreadySynced, stagedData); err != nil {
		return Response{}, err
	}
	for _, path := range obsolete {
		if err := os.Remove(path); err != nil {
			return Response{}, err
		}
		if err := syncDirectory(filepath.Dir(path)); err != nil {
			return Response{}, err
		}
	}
	if err := s.ensureGoMod(); err != nil {
		return Response{}, err
	}
	check, err = verifySnapshotUnchanged(req.Spec, snap, obsTast, tastDirSt, hasTastDir)
	if err != nil {
		return Response{}, err
	}
	if check.Key != snap.Key {
		response.Status = "miss"
		response.Reason = "inputs-changed"
		return response, nil
	}
	// The pointer is the last semantic write. Interrupted publications leave the old
	// coherent manifest (whose output hashes may now miss), or the complete new one.
	data, err := json.Marshal(manifest)
	if err != nil {
		return Response{}, err
	}
	object, err := s.putObject(data)
	if err != nil {
		return Response{}, err
	}
	data, _ = json.Marshal(pointer{Format: Format, Schema: Schema, Manifest: object})
	if err := atomicWrite(filepath.Join(s.cache, "current.json"), data, 0600); err != nil {
		return Response{}, err
	}
	// Write a 64-byte digest of the exact published Go output tree so `gopurs --build`
	// can skip invoking `go build` when zero Go files changed and the target binary matches.
	if outDigest := outputsTreeDigest(manifest.Outputs); outDigest != "" {
		_ = atomicReplaceFileFast(filepath.Join(s.cache, "outputs-digest-v1"), []byte(outDigest+"\n"), 0600)
	}
	if err := s.writeOwnership(manifest.Outputs); err != nil {
		return Response{}, err
	}
	if req.retireAfterCommit {
		_ = s.retirePackageObjectsLocked(&manifest, object.SHA256)
	}
	response.Status = "published"
	response.Manifest = &manifest
	return response, nil
}

func outputsTreeDigest(outputs []OwnedOutput) string {
	h := sha256.New()
	for _, out := range outputs {
		h.Write([]byte(out.Path))
		h.Write([]byte{0})
		h.Write([]byte(out.Object.SHA256))
		h.Write([]byte{'\n'})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func privateDirectory(path string) error {
	if err := os.Mkdir(path, 0700); err != nil && !os.IsExist(err) {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("cache directory is not a real directory: %s", path)
	}
	return nil
}

func snapshot(spec Spec) (Snapshot, error) {
	return snapshotWithFingerprints(spec, fingerprintsFor(pruneMainOption(spec), ffiDirOption(spec)))
}

func pruneMainOption(spec Spec) string {
	for _, opt := range spec.Options {
		if opt.Name == "prune-main" && opt.Value != "" {
			return opt.Value
		}
	}
	return ""
}

func ffiDirOption(spec Spec) string {
	for _, opt := range spec.Options {
		if opt.Name == "ffi" && opt.Value != "" {
			return opt.Value
		}
	}
	return ""
}

type dirEvalCache struct {
	mu      sync.RWMutex
	entries map[string]string
}

func newDirEvalCache() *dirEvalCache {
	return &dirEvalCache{entries: map[string]string{}}
}

func (c *dirEvalCache) resolve(absPath string) (string, os.FileInfo, error) {
	info, err := os.Lstat(absPath)
	if err != nil {
		return "", nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		statInfo, sErr := os.Stat(absPath)
		if sErr != nil {
			return "", nil, sErr
		}
		resolved, rErr := filepath.EvalSymlinks(absPath)
		if rErr != nil {
			return "", nil, rErr
		}
		return resolved, statInfo, nil
	}
	parent := filepath.Dir(absPath)
	c.mu.RLock()
	resolvedParent, ok := c.entries[parent]
	c.mu.RUnlock()
	if !ok {
		var rErr error
		resolvedParent, rErr = filepath.EvalSymlinks(parent)
		if rErr != nil {
			return "", nil, rErr
		}
		c.mu.Lock()
		c.entries[parent] = resolvedParent
		c.mu.Unlock()
	}
	return filepath.Join(resolvedParent, filepath.Base(absPath)), info, nil
}

func snapshotObserved(spec Spec) (Snapshot, map[string]tastObservedModule, fileStatStamp, bool, error) {
	pruneMain := pruneMainOption(spec)
	ffiDir := ffiDirOption(spec)
	persistCacheDir := ""
	if spec.Output != "" {
		persistCacheDir = filepath.Join(spec.Output, ".gopurs-cache")
	}
	dirEval := newDirEvalCache()
	var capturedObs map[string]tastObservedModule
	var capturedDirStamp fileStatStamp
	var hasDirStamp bool
	var mu sync.Mutex
	snap, err := snapshotWithFingerprints(spec, func(root string, inputs []Input) ([]Fingerprint, error) {
		items := append([]Input{}, inputs...)
		sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
		result := make([]Fingerprint, len(items))
		for i, input := range items {
			if input.Name == "" || (i > 0 && items[i-1].Name == input.Name) {
				return nil, fmt.Errorf("duplicate/empty input name")
			}
		}
		if err := boundedEach(len(items), func(i int) error {
			input := items[i]
			f, _, _, obs, dirSt, hasDir, err := observeInputWithOptions(root, input, false, pruneMain, ffiDir, persistCacheDir, dirEval)
			if err != nil {
				return err
			}
			result[i] = f
			if input.Kind == "tast" && obs != nil {
				mu.Lock()
				capturedObs = obs
				capturedDirStamp = dirSt
				hasDirStamp = hasDir
				mu.Unlock()
			}
			return nil
		}); err != nil {
			return nil, err
		}
		return result, nil
	})
	return snap, capturedObs, capturedDirStamp, hasDirStamp, err
}

type cachedDirDigest struct {
	stamp  fileStatStamp
	digest string
}

var dirStatMem = struct {
	mu      sync.RWMutex
	entries map[string]cachedDirDigest
}{entries: map[string]cachedDirDigest{}}

type cachedManifestEntry struct {
	stamp    fileStatStamp
	manifest *Manifest
}

var manifestMem = struct {
	mu      sync.RWMutex
	entries map[string]cachedManifestEntry
}{entries: map[string]cachedManifestEntry{}}

func cloneArtifactPtr(src *Artifact) *Artifact {
	if src == nil {
		return nil
	}
	cp := *src
	return &cp
}

func cloneManifest(src *Manifest) *Manifest {
	if src == nil {
		return nil
	}
	cp := *src
	if src.Snapshot.Inputs != nil {
		cp.Snapshot.Inputs = append([]Fingerprint(nil), src.Snapshot.Inputs...)
	}
	if src.Outputs != nil {
		cp.Outputs = append([]OwnedOutput(nil), src.Outputs...)
	}
	if src.Modules != nil {
		cp.Modules = make([]ModuleMemo, len(src.Modules))
		for i, mod := range src.Modules {
			m := mod
			if mod.Parts != nil {
				m.Parts = append([]Artifact(nil), mod.Parts...)
			}
			m.Reads = cloneArtifactPtr(mod.Reads)
			m.Capsule = cloneArtifactPtr(mod.Capsule)
			if mod.Sources != nil {
				m.Sources = append([]ModuleSource(nil), mod.Sources...)
			}
			cp.Modules[i] = m
		}
	}
	cp.Diagnostics = cloneArtifactPtr(src.Diagnostics)
	return &cp
}

func verifySnapshotUnchanged(spec Spec, prev Snapshot, observedTast map[string]tastObservedModule, tastDirStamp fileStatStamp, hasTastDir bool) (Snapshot, error) {
	if statCacheDisabled() || len(observedTast) == 0 || !hasTastDir || !statStampTrustworthy(tastDirStamp) {
		return snapshot(spec)
	}
	prevByName := make(map[string]Fingerprint, len(prev.Inputs))
	var prevTast *Fingerprint
	for i := range prev.Inputs {
		prevByName[prev.Inputs[i].Name] = prev.Inputs[i]
		if prev.Inputs[i].Kind == "tast" && prev.Inputs[i].Name == "tast" {
			prevTast = &prev.Inputs[i]
		}
	}
	if prevTast == nil || prevTast.Resolved == "" {
		return snapshot(spec)
	}
	dirInfo, err := os.Lstat(prevTast.Resolved)
	if err != nil || !dirInfo.IsDir() {
		return snapshot(spec)
	}
	dirSt, okDir := fileStampFromInfo(dirInfo)
	if !okDir || dirSt != tastDirStamp {
		return snapshot(spec)
	}
	obsList := make([]tastObservedModule, 0, len(observedTast))
	for _, obs := range observedTast {
		if !obs.HasStamp || !statStampTrustworthy(obs.Stamp) || obs.Resolved == "" {
			return snapshot(spec)
		}
		obsList = append(obsList, obs)
	}
	allMatch := true
	var matchMu sync.Mutex
	_ = boundedEach(len(obsList), func(i int) error {
		obs := obsList[i]
		info, statErr := os.Lstat(obs.Resolved)
		if statErr != nil || !info.Mode().IsRegular() {
			matchMu.Lock()
			allMatch = false
			matchMu.Unlock()
			return nil
		}
		st, okSt := fileStampFromInfo(info)
		if !okSt || st != obs.Stamp {
			matchMu.Lock()
			allMatch = false
			matchMu.Unlock()
		}
		return nil
	})
	if !allMatch {
		return snapshot(spec)
	}
	// All reachable TAST files and the output directory stat match; verify
	// compiler identity and all non-TAST inputs (FFI files, directories) live,
	// using Lstat + stat-cache/dirStatMem/dirEvalCache fast paths when unchanged.
	pruneMain := pruneMainOption(spec)
	ffiDir := ffiDirOption(spec)
	persistCacheDir := ""
	if spec.Output != "" {
		persistCacheDir = filepath.Join(spec.Output, ".gopurs-cache")
	}
	dirEval := newDirEvalCache()
	return snapshotWithFingerprints(spec, func(root string, inputs []Input) ([]Fingerprint, error) {
		items := append([]Input{}, inputs...)
		sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
		result := make([]Fingerprint, len(items))
		for i, input := range items {
			if input.Name == "" || (i > 0 && items[i-1].Name == input.Name) {
				return nil, fmt.Errorf("duplicate/empty input name")
			}
		}
		if err := boundedEach(len(items), func(i int) error {
			input := items[i]
			absPath := absolute(root, input.Path)
			if input.Kind == "tast" && input.Name == "tast" && absPath == prevTast.Path {
				result[i] = *prevTast
				return nil
			}
			if prevFP, okPrev := prevByName[input.Name]; okPrev && prevFP.Kind == input.Kind && prevFP.Path == absPath {
				if prevFP.State == "missing" {
					if _, sErr := os.Stat(absPath); os.IsNotExist(sErr) {
						result[i] = prevFP
						return nil
					}
				} else if prevFP.Resolved != "" {
					if input.Kind == "file" && prevFP.State == "file" {
						if resolved, info, rErr := dirEval.resolve(absPath); rErr == nil && resolved == prevFP.Resolved && info.Mode().IsRegular() {
							if sha, _, hit := lookupStatDigest(prevFP.Resolved, info); hit && sha == prevFP.Digest {
								result[i] = prevFP
								return nil
							}
						}
					} else if input.Kind == "directory" && prevFP.State == "directory" {
						if resolved, info, rErr := dirEval.resolve(absPath); rErr == nil && resolved == prevFP.Resolved && info.IsDir() {
							if st, okSt := fileStampFromInfo(info); okSt && statStampTrustworthy(st) {
								dirStatMem.mu.RLock()
								cached, hit := dirStatMem.entries[prevFP.Resolved]
								dirStatMem.mu.RUnlock()
								if hit && cached.stamp == st && cached.digest == prevFP.Digest {
									result[i] = prevFP
									return nil
								}
							}
						}
					}
				}
			}
			f, _, _, _, _, _, err := observeInputWithOptions(root, input, false, pruneMain, ffiDir, persistCacheDir, dirEval)
			if err != nil {
				return err
			}
			result[i] = f
			return nil
		}); err != nil {
			return nil, err
		}
		return result, nil
	})
}

type tastObservedModule struct {
	Name      string
	Resolved  string
	Digest    string
	ValidTast bool
	HasHeader bool
	HasStamp  bool
	Stamp     fileStatStamp
	Bytes     []byte
}

func resolveChildCorefn(outputDir, outputResolved, mod string) (string, os.FileInfo, bool, error) {
	dirPath := filepath.Join(outputDir, mod)
	dirInfo, err := os.Lstat(dirPath)
	if os.IsNotExist(err) {
		return "", nil, false, nil
	}
	if err != nil {
		return "", nil, false, err
	}
	dirSymlink := dirInfo.Mode()&os.ModeSymlink != 0
	if dirSymlink {
		statInfo, statErr := os.Stat(dirPath)
		if os.IsNotExist(statErr) {
			return "", nil, false, nil
		}
		if statErr != nil {
			return "", nil, false, statErr
		}
		if !statInfo.IsDir() {
			return "", nil, false, nil
		}
	} else if !dirInfo.IsDir() {
		return "", nil, false, nil
	}
	filePath := filepath.Join(dirPath, "corefn.json")
	fileInfo, err := os.Lstat(filePath)
	if os.IsNotExist(err) {
		return "", nil, false, nil
	}
	if err != nil {
		return "", nil, false, err
	}
	fileSymlink := fileInfo.Mode()&os.ModeSymlink != 0
	if fileSymlink {
		statInfo, statErr := os.Stat(filePath)
		if os.IsNotExist(statErr) {
			return "", nil, false, nil
		}
		if statErr != nil {
			return "", nil, false, statErr
		}
		fileInfo = statInfo
	}
	if !fileInfo.Mode().IsRegular() {
		return "", nil, false, fmt.Errorf("input is not a regular file: %s", filePath)
	}
	if !dirSymlink && !fileSymlink && outputResolved != "" {
		return filepath.Join(outputResolved, mod, "corefn.json"), fileInfo, true, nil
	}
	resolved, err := filepath.EvalSymlinks(filePath)
	if err != nil {
		return "", nil, false, err
	}
	return resolved, fileInfo, true, nil
}

// Compute the transitive module import/re-export closure starting from rootModule,
// including any modules referenced directly from handwritten Go FFI files of reachable
// modules (for example JSURI.go calling Get_Effect_Exception_error() without a
// PureScript import of Effect.Exception).
// Returns nil (no pruning) if rootModule's corefn.json is missing or unreadable so
// downstream error handling preserves exact diagnostics.
func reachableTastModules(workspace, outputDir, rootModule, ffiDir string) (map[string]bool, error) {
	observed, err := reachableTastModulesObserved(workspace, outputDir, "", rootModule, ffiDir, "", false)
	if err != nil || observed == nil {
		return nil, err
	}
	out := make(map[string]bool, len(observed))
	for k := range observed {
		out[k] = true
	}
	return out, nil
}

func reachableTastModulesObserved(workspace, outputDir, outputResolved, rootModule, ffiDir, cacheDir string, retainBytes bool) (map[string]tastObservedModule, error) {
	if rootModule == "" {
		return nil, nil
	}
	rootFile := filepath.Join(outputDir, rootModule, "corefn.json")
	if _, err := os.Stat(rootFile); err != nil {
		return nil, nil
	}
	if cacheDir != "" {
		loadTastHeaderCache(cacheDir)
		loadStatDigestCache(cacheDir)
	}
	outputEntries, err := os.ReadDir(outputDir)
	if err != nil {
		return nil, nil
	}
	goModToPursMod := make(map[string]string, len(outputEntries))
	existingEntries := make(map[string]bool, len(outputEntries))
	for _, entry := range outputEntries {
		name := entry.Name()
		if name == "" || name[0] == '.' {
			continue
		}
		existingEntries[name] = true
		goModToPursMod[strings.ReplaceAll(name, ".", "_")] = name
	}
	ffiSearchRoots := collectPruneFFIRoots(workspace, ffiDir)

	seen := map[string]bool{rootModule: true}
	observed := map[string]tastObservedModule{}
	frontier := []string{rootModule}
	for len(frontier) > 0 {
		discovered := make([][]string, len(frontier))
		obsList := make([]tastObservedModule, len(frontier))
		hasObs := make([]bool, len(frontier))
		if err := boundedEach(len(frontier), func(i int) error {
			mod := frontier[i]
			resolved, fileInfo, ok, err := resolveChildCorefn(outputDir, outputResolved, mod)
			if err != nil {
				return err
			}
			if !ok {
				return nil
			}
			var sha string
			var hdr tastHeaderEntry
			var hdrErr error
			var data []byte
			hitFast := false
			if !retainBytes {
				if cachedSha, _, hit := lookupStatDigest(resolved, fileInfo); hit {
					if cachedHdr, okHdr := lookupCachedTastHeader(cachedSha); okHdr {
						sha = cachedSha
						hdr = cachedHdr
						hitFast = true
					}
				}
			}
			if !hitFast {
				data, err = os.ReadFile(filepath.Join(outputDir, mod, "corefn.json"))
				if err != nil {
					return nil
				}
				sha = digest(data)
				if stamp, okStamp := fileStampFromInfo(fileInfo); okStamp {
					storeStatDigest(resolved, stamp, sha, cacheDir)
				}
				hdr, _, hdrErr = parseTastHeader(sha, data, cacheDir)
			}
			obsStamp, obsHasStamp := fileStampFromInfo(fileInfo)
			obs := tastObservedModule{
				Name:      mod,
				Resolved:  resolved,
				Digest:    sha,
				ValidTast: hdrErr == nil && hdr.ValidTast,
				HasHeader: hdrErr == nil,
				HasStamp:  obsHasStamp,
				Stamp:     obsStamp,
			}
			if retainBytes {
				obs.Bytes = data
			}
			obsList[i] = obs
			hasObs[i] = true
			if hdrErr != nil {
				return nil
			}
			deps := make([]string, 0, len(hdr.Imports)+len(hdr.ReExports))
			deps = append(deps, hdr.Imports...)
			deps = append(deps, hdr.ReExports...)
			if len(hdr.Foreign) > 0 && workspace != "" {
				if ffiBytes := readPruneFFI(workspace, mod, hdr.ModulePath, ffiSearchRoots); len(ffiBytes) > 0 {
					deps = append(deps, scanFFIModuleRefs(ffiBytes, goModToPursMod)...)
				}
			}
			discovered[i] = deps
			return nil
		}); err != nil {
			return nil, err
		}
		for i, mod := range frontier {
			if hasObs[i] {
				observed[mod] = obsList[i]
			}
		}
		next := []string{}
		for _, deps := range discovered {
			for _, dep := range deps {
				if dep == "" || seen[dep] || !existingEntries[dep] {
					continue
				}
				if _, err := os.Stat(filepath.Join(outputDir, dep, "corefn.json")); err == nil {
					seen[dep] = true
					next = append(next, dep)
				}
			}
		}
		frontier = next
	}
	return observed, nil
}

func collectPruneFFIRoots(workspace, ffiDir string) []string {
	if workspace == "" {
		return nil
	}
	roots := []string{}
	for _, name := range []string{".spago", "spago.d"} {
		dir := filepath.Join(workspace, name)
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			pkgDir := filepath.Join(dir, entry.Name())
			children, err := os.ReadDir(pkgDir)
			if err != nil {
				continue
			}
			versions := []string{}
			for _, child := range children {
				if !strings.HasPrefix(child.Name(), "v") {
					continue
				}
				path := filepath.Join(pkgDir, child.Name())
				if info, err := os.Stat(path); err == nil && info.IsDir() {
					versions = append(versions, path)
				}
			}
			if len(versions) == 0 {
				roots = append(roots, pkgDir)
			} else {
				roots = append(roots, versions...)
			}
		}
	}
	if ffiDir != "" {
		roots = append(roots, filepath.Join(workspace, ffiDir))
	}
	roots = append(roots, workspace)
	return roots
}

type cachedPruneFFI struct {
	stamp fileStatStamp
	data  []byte
}

var pruneFFICache = struct {
	mu      sync.RWMutex
	entries map[string]cachedPruneFFI
}{entries: map[string]cachedPruneFFI{}}

func readPruneFFIFileCached(path string) ([]byte, bool) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, false
	}
	st, okSt := fileStampFromInfo(info)
	if okSt && !statCacheDisabled() && statStampTrustworthy(st) {
		pruneFFICache.mu.RLock()
		cached, hit := pruneFFICache.entries[path]
		pruneFFICache.mu.RUnlock()
		if hit && cached.stamp == st {
			return cached.data, true
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	if okSt && !statCacheDisabled() && statStampTrustworthy(st) {
		pruneFFICache.mu.Lock()
		if len(pruneFFICache.entries) >= 2048 {
			pruneFFICache.entries = map[string]cachedPruneFFI{}
		}
		pruneFFICache.entries[path] = cachedPruneFFI{stamp: st, data: data}
		pruneFFICache.mu.Unlock()
	}
	return data, true
}

func readPruneFFI(workspace, modName, modPath string, roots []string) []byte {
	if modPath != "" {
		candidate := modPath
		if strings.HasSuffix(candidate, ".purs") {
			candidate = strings.TrimSuffix(candidate, ".purs") + ".go"
		}
		if data, ok := readPruneFFIFileCached(absolute(workspace, candidate)); ok {
			return data
		}
	}
	relSlash := filepath.FromSlash(strings.ReplaceAll(modName, ".", "/"))
	for _, root := range roots {
		for _, candidate := range []string{
			filepath.Join(root, "src", relSlash) + ".go",
			filepath.Join(root, "src", modName) + ".go",
			filepath.Join(root, modName) + ".go",
		} {
			if data, ok := readPruneFFIFileCached(candidate); ok {
				return data
			}
		}
	}
	return nil
}

func isGoIdentByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

func scanFFIModuleRefs(src []byte, goModToPursMod map[string]string) []string {
	var deps []string
	var added map[string]bool
	matchPrefix := func(rest string) {
		// Find longest <GoMod> prefix followed by '_' that maps to an existing output module.
		for idx := len(rest) - 1; idx > 0; idx-- {
			if rest[idx] != '_' {
				continue
			}
			if mod, ok := goModToPursMod[rest[:idx]]; ok {
				if added == nil {
					added = map[string]bool{}
				}
				if !added[mod] {
					added[mod] = true
					deps = append(deps, mod)
				}
				return
			}
		}
	}
	n := len(src)
	for i := 0; i < n; {
		b := src[i]
		// Skip line comments
		if b == '/' && i+1 < n && src[i+1] == '/' {
			i += 2
			for i < n && src[i] != '\n' {
				i++
			}
			continue
		}
		// Skip block comments
		if b == '/' && i+1 < n && src[i+1] == '*' {
			i += 2
			for i+1 < n && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			if i+1 < n {
				i += 2
			}
			continue
		}
		// Skip string/rune/raw string literals
		if b == '"' || b == '\'' {
			q := b
			i++
			for i < n && src[i] != q {
				if src[i] == '\\' && i+1 < n {
					i += 2
				} else {
					i++
				}
			}
			if i < n {
				i++
			}
			continue
		}
		if b == '`' {
			i++
			for i < n && src[i] != '`' {
				i++
			}
			if i < n {
				i++
			}
			continue
		}
		if (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_' {
			start := i
			i++
			for i < n && isGoIdentByte(src[i]) {
				i++
			}
			tok := string(src[start:i])
			switch {
			case strings.HasPrefix(tok, "Get_"):
				matchPrefix(tok[4:])
			case strings.HasPrefix(tok, "Call_"):
				matchPrefix(tok[5:])
			case strings.HasPrefix(tok, "New_"):
				matchPrefix(tok[4:])
			case strings.HasPrefix(tok, "Is_"):
				matchPrefix(tok[3:])
			case strings.HasPrefix(tok, "Value_"):
				matchPrefix(tok[6:])
			case tok[0] >= 'A' && tok[0] <= 'Z' && strings.ContainsRune(tok, '_'):
				matchPrefix(tok)
			}
			continue
		}
		i++
	}
	return deps
}

func snapshotWithFingerprints(spec Spec, observe func(string, []Input) ([]Fingerprint, error)) (Snapshot, error) {
	if spec.Output != "" {
		loadStatDigestCache(filepath.Join(spec.Output, ".gopurs-cache"))
	}
	type observation struct {
		items []Fingerprint
		err   error
	}
	compilerDone := make(chan observation, 1)
	go func() {
		items, err := observe(spec.Workspace, spec.Compiler)
		compilerDone <- observation{items, err}
	}()
	inputs, inputErr := observe(spec.Workspace, spec.Inputs)
	compiler := <-compilerDone
	// Join both independent reads before returning. Preserve the serial error
	// priority, including compiler artifact validation before any input error.
	if compiler.err != nil {
		return Snapshot{}, compiler.err
	}
	parts := []string{}
	hasCompiler := false
	for _, f := range compiler.items {
		if f.Kind != "file" || f.State != "file" {
			return Snapshot{}, fmt.Errorf("compiler resource absent/not a file: %s", f.Path)
		}
		if f.Name == "compiler" {
			hasCompiler = true
		}
		parts = append(parts, f.Name, f.Digest)
	}
	if !hasCompiler {
		return Snapshot{}, fmt.Errorf("compiler artifact is required")
	}
	identity := Key("compiler", parts...)
	if inputErr != nil {
		return Snapshot{}, inputErr
	}
	return snapshotFromFingerprints(spec, identity, inputs)
}

func snapshotFromFingerprints(spec Spec, identity string, inputs []Fingerprint) (Snapshot, error) {
	options, err := sortedSettings(spec.Options)
	if err != nil {
		return Snapshot{}, err
	}
	parts := []string{spec.Workspace, spec.Output, identity, Key("options", options...)}
	hasTast := false
	for _, f := range inputs {
		if f.Kind == "tast" && f.Resolved == spec.Output {
			hasTast = true
		}
		parts = append(parts, f.Name, f.Kind, f.Path, f.Resolved, f.State, f.Digest)
	}
	if !hasTast {
		return Snapshot{}, fmt.Errorf("output TAST inventory is required")
	}
	return Snapshot{Workspace: spec.Workspace, Output: spec.Output, Compiler: identity, Key: Key("build", parts...), Inputs: inputs}, nil
}

// A lookup has just observed the compiler and the saved input recipe. Reuse
// its observations for the base recipe only when every requested input agrees.
// The freeze and post-freeze snapshot still check the bytes independently.
func baseSnapshot(spec Spec, observed *Snapshot) (Snapshot, bool) {
	if observed == nil || observed.Workspace != spec.Workspace || observed.Output != spec.Output {
		return Snapshot{}, false
	}
	byName := map[string]Fingerprint{}
	for _, item := range observed.Inputs {
		byName[item.Name] = item
	}
	inputs := []Fingerprint{}
	seen := map[string]bool{}
	for _, input := range spec.Inputs {
		item, ok := byName[input.Name]
		if !ok || input.Name == "" || seen[input.Name] || item.Kind != input.Kind || item.Path != absolute(spec.Workspace, input.Path) {
			return Snapshot{}, false
		}
		seen[input.Name] = true
		inputs = append(inputs, item)
	}
	sort.Slice(inputs, func(i, j int) bool { return inputs[i].Name < inputs[j].Name })
	result, err := snapshotFromFingerprints(spec, observed.Compiler, inputs)
	return result, err == nil
}

func fingerprints(root string, inputs []Input) ([]Fingerprint, error) {
	return fingerprintsFor("", "")(root, inputs)
}

func fingerprintsFor(pruneMain, ffiDir string) func(string, []Input) ([]Fingerprint, error) {
	return func(root string, inputs []Input) ([]Fingerprint, error) {
		items := append([]Input{}, inputs...)
		sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
		result := make([]Fingerprint, len(items))
		for i, input := range items {
			if input.Name == "" || (i > 0 && items[i-1].Name == input.Name) {
				return nil, fmt.Errorf("duplicate/empty input name")
			}
		}
		if err := boundedEach(len(items), func(i int) error {
			input := items[i]
			f, err := fingerprintWithPrune(root, input, pruneMain, ffiDir)
			if err != nil {
				return err
			}
			result[i] = f
			return nil
		}); err != nil {
			return nil, err
		}
		return result, nil
	}
}

func fingerprint(root string, input Input) (Fingerprint, error) {
	return fingerprintWithPrune(root, input, "", "")
}

func fingerprintWithPrune(root string, input Input, pruneMain, ffiDir string) (Fingerprint, error) {
	f, _, _, err := observeInput(root, input, false, pruneMain, ffiDir)
	return f, err
}

// The resolver consumes exactly the bytes/entries whose fingerprint it records.
func readObservation(root string, input Input) (Fingerprint, []byte, []os.DirEntry, error) {
	return observeInput(root, input, true, "", "")
}

func observeInput(root string, input Input, retainBytes bool, pruneMain, ffiDir string) (Fingerprint, []byte, []os.DirEntry, error) {
	f, data, entries, _, _, _, err := observeInputWithTast(root, input, retainBytes, pruneMain, ffiDir)
	return f, data, entries, err
}

func observeInputWithTast(root string, input Input, retainBytes bool, pruneMain, ffiDir string) (Fingerprint, []byte, []os.DirEntry, map[string]tastObservedModule, fileStatStamp, bool, error) {
	return observeInputWithOptions(root, input, retainBytes, pruneMain, ffiDir, "", nil)
}

func observeInputWithOptions(root string, input Input, retainBytes bool, pruneMain, ffiDir, persistCacheDir string, dirEval *dirEvalCache) (Fingerprint, []byte, []os.DirEntry, map[string]tastObservedModule, fileStatStamp, bool, error) {
	var nilObs map[string]tastObservedModule
	var zeroStamp fileStatStamp
	f := Fingerprint{Name: input.Name, Kind: input.Kind, Path: absolute(root, input.Path), State: "missing"}
	if input.Kind != "file" && input.Kind != "directory" && input.Kind != "tast" {
		return f, nil, nil, nilObs, zeroStamp, false, fmt.Errorf("unknown input kind")
	}
	var info os.FileInfo
	var err error
	if dirEval != nil {
		f.Resolved, info, err = dirEval.resolve(f.Path)
		if os.IsNotExist(err) {
			return f, nil, nil, nilObs, zeroStamp, false, nil
		}
		if err != nil {
			return f, nil, nil, nilObs, zeroStamp, false, err
		}
	} else {
		info, err = os.Stat(f.Path)
		if os.IsNotExist(err) {
			return f, nil, nil, nilObs, zeroStamp, false, nil
		}
		if err != nil {
			return f, nil, nil, nilObs, zeroStamp, false, err
		}
		f.Resolved, err = filepath.EvalSymlinks(f.Path)
		if err != nil {
			return f, nil, nil, nilObs, zeroStamp, false, err
		}
	}
	if input.Kind == "file" {
		if !info.Mode().IsRegular() {
			return f, nil, nil, nilObs, zeroStamp, false, fmt.Errorf("input is not a regular file: %s", f.Path)
		}
		if !retainBytes {
			if cached, stamp, hit := lookupLargeBinaryDigest(f.Resolved, info); hit {
				f.State, f.Digest = "file", cached
				return f, nil, nil, nilObs, zeroStamp, false, nil
			} else if cached, statStamp, hit := lookupStatDigest(f.Resolved, info); hit {
				f.State, f.Digest = "file", cached
				return f, nil, nil, nilObs, zeroStamp, false, nil
			} else {
				file, err := os.Open(f.Path)
				if err != nil {
					return f, nil, nil, nilObs, zeroStamp, false, err
				}
				defer file.Close()
				hash, _, err := digestReader(file)
				if err != nil {
					return f, nil, nil, nilObs, zeroStamp, false, err
				}
				storeLargeBinaryDigest(stamp, hash)
				if info.Size() >= 4<<20 {
					storeToolBinaryDigest(f.Resolved, info, hash)
				}
				storeStatDigest(f.Resolved, statStamp, hash, persistCacheDir)
				f.State, f.Digest = "file", hash
				return f, nil, nil, nilObs, zeroStamp, false, nil
			}
		}
		data, err := os.ReadFile(f.Path)
		if err != nil {
			return f, nil, nil, nilObs, zeroStamp, false, err
		}
		f.State = "file"
		f.Digest = digest(data)
		return f, data, nil, nilObs, zeroStamp, false, nil
	}
	if !info.IsDir() {
		if input.Kind == "tast" && info.Mode().IsRegular() {
			_, d, rErr := readMemoryTastManifest(f.Path)
			if rErr != nil {
				return f, nil, nil, nilObs, zeroStamp, false, rErr
			}
			// Preserve output directory identity for build-cache snapshot validation.
			f.Resolved = filepath.Dir(filepath.Dir(f.Resolved))
			f.State = "directory"
			f.Digest = d
			return f, nil, nil, nilObs, zeroStamp, false, nil
		}
		// A symlink's target can become a directory without changing its parent.
		// Record skipped non-directories too, so new search roots invalidate hits.
		if input.Kind == "directory" {
			f.State = "not-directory"
			f.Digest = Key("file-type", strconv.FormatUint(uint64(info.Mode().Type()), 10))
			return f, nil, nil, nilObs, zeroStamp, false, nil
		}
		return f, nil, nil, nilObs, zeroStamp, false, fmt.Errorf("input is not a directory: %s", f.Path)
	}
	dirStamp, hasDirStamp := fileStampFromInfo(info)
	entries, err := os.ReadDir(f.Path)
	if err != nil {
		return f, nil, nil, nilObs, zeroStamp, false, err
	}
	parts := []string{}
	if input.Kind == "tast" {
		cacheDir := filepath.Join(f.Resolved, ".gopurs-cache")
		if pruneMain != "" {
			observed, err := reachableTastModulesObserved(root, f.Path, f.Resolved, pruneMain, ffiDir, cacheDir, false)
			if err != nil {
				return f, nil, nil, nilObs, zeroStamp, false, err
			}
			if observed != nil {
				for _, entry := range entries {
					if obs, ok := observed[entry.Name()]; ok {
						parts = append(parts, obs.Name, obs.Resolved, obs.Digest)
					}
				}
				f.State = "directory"
				f.Digest = Key(input.Kind, parts...)
				return f, nil, entries, observed, dirStamp, hasDirStamp, nil
			}
		}
		loadStatDigestCache(cacheDir)
		// Hash independent modules concurrently, preserving the inventory order
		// in the content key. Every task finishes before the snapshot is used.
		modules := make([][]string, len(entries))
		if err := boundedEach(len(entries), func(i int) error {
			entry := entries[i]
			resolved, fileInfo, ok, err := resolveChildCorefn(f.Path, f.Resolved, entry.Name())
			if err != nil {
				return err
			}
			if !ok {
				return nil
			}
			if cached, _, hit := lookupStatDigest(resolved, fileInfo); hit {
				modules[i] = []string{entry.Name(), resolved, cached}
				return nil
			}
			file, err := os.Open(filepath.Join(f.Path, entry.Name(), "corefn.json"))
			if err != nil {
				return err
			}
			defer file.Close()
			hash, _, err := digestReader(file)
			if err != nil {
				return err
			}
			if stamp, okStamp := fileStampFromInfo(fileInfo); okStamp {
				storeStatDigest(resolved, stamp, hash, cacheDir)
			}
			modules[i] = []string{entry.Name(), resolved, hash}
			return nil
		}); err != nil {
			return f, nil, nil, nilObs, zeroStamp, false, err
		}
		for _, module := range modules {
			parts = append(parts, module...)
		}
	} else {
		for _, entry := range entries {
			path := filepath.Join(f.Path, entry.Name())
			info, err := os.Lstat(path)
			if err != nil {
				return f, nil, nil, nilObs, zeroStamp, false, err
			}
			link := ""
			if info.Mode()&os.ModeSymlink != 0 {
				link, err = os.Readlink(path)
				if err != nil {
					return f, nil, nil, nilObs, zeroStamp, false, err
				}
			}
			parts = append(parts, entry.Name(), strconv.FormatUint(uint64(info.Mode().Type()), 10), link)
		}
	}
	f.State = "directory"
	f.Digest = Key(input.Kind, parts...)
	if input.Kind == "directory" && hasDirStamp && !statCacheDisabled() && statStampTrustworthy(dirStamp) {
		dirStatMem.mu.Lock()
		if len(dirStatMem.entries) >= 2048 {
			dirStatMem.entries = map[string]cachedDirDigest{}
		}
		dirStatMem.entries[f.Resolved] = cachedDirDigest{stamp: dirStamp, digest: f.Digest}
		dirStatMem.mu.Unlock()
	}
	return f, nil, entries, nilObs, zeroStamp, false, nil
}

func (s store) destination(relative string) (string, error) {
	path := s.root
	for _, part := range strings.Split(relative, "/") {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("invalid output path")
		}
		path = filepath.Join(path, part)
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("output symlink: %s", path)
		}
		if path != filepath.Join(s.root, filepath.FromSlash(relative)) && !info.IsDir() {
			return "", fmt.Errorf("output parent is not a directory: %s", path)
		}
		if path == filepath.Join(s.root, filepath.FromSlash(relative)) && !info.Mode().IsRegular() {
			return "", fmt.Errorf("output is not a regular file: %s", path)
		}
	}
	return path, nil
}

func fileMatches(path string, obj Object) bool {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != obj.Bytes {
		return false
	}
	if cached, _, hit := lookupStatDigest(path, info); hit {
		return cached == obj.SHA256
	}
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	hash, count, err := digestReader(file)
	if err != nil || count != obj.Bytes {
		return false
	}
	if stamp, okStamp := fileStampFromInfo(info); okStamp {
		storeStatDigest(path, stamp, hash, "")
	}
	return hash == obj.SHA256
}

// Called under the publication lock, after all conflicts have been checked and
// the union ownership journal is durable. Paths are unique in the validated
// manifest. Every write finishes before commit (or return on error); a partial
// publication is recoverable from the journal, just like process interruption.
func (s store) writeOutputs(outputs []OwnedOutput) error {
	return s.writeOutputsSynced(outputs, nil)
}

func (s store) writeOutputsSynced(outputs []OwnedOutput, alreadySynced map[string]Object) error {
	return s.writeOutputsSyncedWithData(outputs, alreadySynced, nil)
}

func (s store) writeOutputsSyncedWithData(outputs []OwnedOutput, alreadySynced map[string]Object, stagedData map[string][]byte) error {
	statCacheDir := ""
	if s.root != "" {
		statCacheDir = filepath.Join(s.root, ".gopurs-cache")
		loadStatDigestCache(statCacheDir)
	}
	paths := make([]string, len(outputs))
	needsSync := make([]bool, len(outputs))
	if err := boundedEach(len(outputs), func(i int) error {
		out := outputs[i]
		path, err := s.destination(out.Path)
		if err != nil {
			return err
		}
		paths[i] = path
		if fileMatches(path, out.Object) {
			if alreadySynced == nil || alreadySynced[out.Path] != out.Object {
				needsSync[i] = true
			}
			return nil
		}
		needsSync[i] = true
		data, ok := stagedData[out.Path]
		if !ok {
			data, err = s.readObject(out.Object)
			if err != nil {
				return err
			}
		}
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		if err := atomicReplaceFileFast(path, data, 0644); err != nil {
			return err
		}
		if statCacheDir != "" {
			if info, sErr := os.Lstat(path); sErr == nil {
				if stamp, okS := fileStampFromInfo(info); okS {
					storeStatDigest(path, stamp, out.Object.SHA256, statCacheDir)
				}
			}
		}
		return nil
	}); err != nil {
		return err
	}
	// Join all writers, then persist directory entries once per directory before
	// deletion or commit. Unchanged outputs whose exact (path, object) was already
	// committed in a clean prior ownership journal already passed this barrier.
	parents := map[string]bool{}
	root := filepath.Clean(s.root)
	for i, path := range paths {
		if !needsSync[i] {
			continue
		}
		for directory := filepath.Dir(path); ; directory = filepath.Dir(directory) {
			parents[directory] = true
			if directory == root {
				break
			}
		}
	}
	byDepth := map[int][]string{}
	depths := make([]int, 0, 8)
	for directory := range parents {
		depth := strings.Count(directory, string(filepath.Separator))
		if _, ok := byDepth[depth]; !ok {
			depths = append(depths, depth)
		}
		byDepth[depth] = append(byDepth[depth], directory)
	}
	sort.Slice(depths, func(i, j int) bool { return depths[i] > depths[j] })
	for _, depth := range depths {
		level := byDepth[depth]
		sort.Strings(level)
		if err := boundedEach(len(level), func(i int) error {
			return syncDirectory(level[i])
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s store) putObject(data []byte) (Object, error) {
	obj := Object{SHA256: digest(data), Bytes: int64(len(data))}
	path := filepath.Join(s.cache, "objects", obj.SHA256)
	if fileMatches(path, obj) {
		return obj, nil
	}
	return obj, atomicWrite(path, data, 0600)
}

// Stage owns the publication lock and joins all writers before the final
// atomic manifest commit. Atomic temp+rename prevents partial reads without
// incurring thousands of per-object fsync stalls on APFS.
func (s store) putStagedObject(data []byte) (Object, error) {
	return s.putStagedObjectExpected(data, nil)
}

func (s store) putStagedObjectExpected(data []byte, expected *Object) (Object, error) {
	obj := Object{SHA256: digest(data), Bytes: int64(len(data))}
	if expected != nil && obj != *expected {
		return Object{}, fmt.Errorf("staged bytes differ from expected SHA/length")
	}
	path := filepath.Join(s.cache, "objects", obj.SHA256)
	if fileMatches(path, obj) {
		return obj, nil
	}
	return obj, atomicReplaceFileFast(path, data, 0600)
}

// validateObject is the read-only variant used by parallel lookup. It never
// mutates the pack index; a failed batch invalidates all packs once joined.
func (s *store) validateObject(obj Object) ([]byte, error) {
	if !validObject(obj) {
		return nil, fmt.Errorf("invalid object reference")
	}
	if s.packs != nil {
		if entry, ok := s.packs.entries[obj.SHA256]; ok {
			return s.readPackedObject(entry, obj)
		}
	}
	path := filepath.Join(s.cache, "objects", obj.SHA256)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != obj.Bytes {
		return nil, fmt.Errorf("missing/corrupt object: %s", obj.SHA256)
	}
	data, err := os.ReadFile(path)
	if err != nil || int64(len(data)) != obj.Bytes || digest(data) != obj.SHA256 {
		return nil, fmt.Errorf("missing/corrupt object: %s", obj.SHA256)
	}
	return data, nil
}

// Check every byte without retaining an object that the caller will not use.
// Packed objects remain authoritative when indexed, including on corruption.
func (s *store) verifyObject(obj Object) error {
	if !validObject(obj) {
		return fmt.Errorf("invalid object reference")
	}
	var reader io.Reader
	if s.packs != nil {
		if entry, ok := s.packs.entries[obj.SHA256]; ok {
			file, err := s.packedObjectFile(entry, obj)
			if err != nil {
				return err
			}
			reader = io.NewSectionReader(file, entry.Offset, entry.Bytes)
		}
	}
	if reader == nil {
		path := filepath.Join(s.cache, "objects", obj.SHA256)
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() != obj.Bytes {
			return fmt.Errorf("missing/corrupt object: %s", obj.SHA256)
		}
		file, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("missing/corrupt object: %s", obj.SHA256)
		}
		defer file.Close()
		reader = file
	}
	hash, count, err := digestReader(reader)
	if err != nil || count != obj.Bytes || hash != obj.SHA256 {
		return fmt.Errorf("missing/corrupt object: %s", obj.SHA256)
	}
	return nil
}

func (s *store) readObject(obj Object) ([]byte, error) {
	data, err := s.validateObject(obj)
	if err != nil && s.packs != nil {
		if entry, ok := s.packs.entries[obj.SHA256]; ok {
			// Drop the whole unusable pack from the index. The next publication
			// reparses the staged source and writes a fresh pack.
			s.invalidatePack(entry.Pack)
			_ = s.writePackIndex()
		}
	}
	return data, err
}

func mergeOwnership(left, right []OwnedOutput) []OwnedOutput {
	items := map[string]OwnedOutput{}
	for _, list := range [][]OwnedOutput{left, right} {
		for _, out := range list {
			items[out.Path+"\x00"+out.Object.SHA256] = out
		}
	}
	keys := make([]string, 0, len(items))
	for key := range items {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	result := make([]OwnedOutput, 0, len(keys))
	for _, key := range keys {
		result = append(result, items[key])
	}
	return result
}

func sameOwnership(left, right []OwnedOutput) bool {
	l, r := mergeOwnership(nil, left), mergeOwnership(nil, right)
	if len(l) != len(r) {
		return false
	}
	for i := range l {
		if l[i] != r[i] {
			return false
		}
	}
	return true
}

func (s store) readOwnership() ([]OwnedOutput, error) {
	path := filepath.Join(s.root, ".gopurs-ownership.json")
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("ownership journal is not a regular file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var envelope ownershipEnvelope
	var journal ownership
	if strictJSON(data, &envelope) != nil || digest(envelope.Payload) != envelope.SHA256 || strictJSON(envelope.Payload, &journal) != nil || journal.Format != Format || journal.Schema != Schema || journal.Output != s.root {
		return nil, fmt.Errorf("ownership journal is incompatible/corrupt")
	}
	for _, out := range journal.Outputs {
		if !legacyOwnedOutputPath(out.Kind, out.Module, out.Path) || !validObject(out.Object) {
			return nil, fmt.Errorf("ownership journal has an invalid output")
		}
	}
	return journal.Outputs, nil
}

func (s store) writeOwnership(outputs []OwnedOutput) error {
	payload, err := json.Marshal(ownership{Format: Format, Schema: Schema, Output: s.root, Outputs: mergeOwnership(nil, outputs)})
	if err != nil {
		return err
	}
	data, err := json.Marshal(ownershipEnvelope{SHA256: digest(payload), Payload: payload})
	if err != nil {
		return err
	}
	path := filepath.Join(s.root, ".gopurs-ownership.json")
	if previous, err := os.ReadFile(path); err == nil && bytes.Equal(previous, data) {
		return nil
	}
	return atomicWrite(path, data, 0600)
}

func (s store) readManifest() (*Manifest, string) {
	m, reason, _ := s.readManifestWithSHA()
	return m, reason
}

func (s store) readManifestWithSHA() (*Manifest, string, string) {
	data, err := os.ReadFile(filepath.Join(s.cache, "current.json"))
	if os.IsNotExist(err) {
		return nil, "cache-absent", ""
	}
	if err != nil {
		return nil, "manifest-unreadable", ""
	}
	var p pointer
	if strictJSON(data, &p) != nil || p.Format != Format || p.Schema != Schema {
		return nil, "manifest-version-or-corrupt", ""
	}
	objPath := filepath.Join(s.cache, "objects", p.Manifest.SHA256)
	var objStamp fileStatStamp
	var hasObjStamp bool
	if !statCacheDisabled() {
		if info, sErr := os.Lstat(objPath); sErr == nil && info.Mode().IsRegular() && info.Size() == p.Manifest.Bytes {
			if st, okSt := fileStampFromInfo(info); okSt && statStampTrustworthy(st) {
				objStamp, hasObjStamp = st, true
				manifestMem.mu.RLock()
				cached, hit := manifestMem.entries[objPath]
				manifestMem.mu.RUnlock()
				if hit && cached.stamp == st && cached.manifest != nil {
					return cloneManifest(cached.manifest), "", p.Manifest.SHA256
				}
			}
		}
	}
	data, err = s.readObject(p.Manifest)
	if err != nil {
		return nil, "manifest-object-corrupt", ""
	}
	var m Manifest
	if strictJSON(data, &m) != nil || validateManifest(m) != nil {
		return nil, "manifest-invalid", ""
	}
	if hasObjStamp {
		manifestMem.mu.Lock()
		if len(manifestMem.entries) >= 32 {
			manifestMem.entries = map[string]cachedManifestEntry{}
		}
		manifestMem.entries[objPath] = cachedManifestEntry{stamp: objStamp, manifest: cloneManifest(&m)}
		manifestMem.mu.Unlock()
	}
	return &m, "", p.Manifest.SHA256
}

func (s store) stage(req Request, snap Snapshot, previous *Manifest) (Manifest, error) {
	m, _, err := s.stageWithData(req, snap, previous)
	return m, err
}

func (s store) stageWithData(req Request, snap Snapshot, previous *Manifest) (Manifest, map[string][]byte, error) {
	if err := s.ensurePacks(); err != nil {
		return Manifest{}, nil, err
	}
	m := Manifest{Format: Format, Schema: Schema, Snapshot: snap, Outputs: make([]OwnedOutput, len(req.Outputs)), Modules: make([]ModuleMemo, len(req.Modules)), GoMod: "create-if-absent", GoSum: "external"}
	packer := newPackWriter(&s)
	validated := map[Artifact]bool{}
	priorSources := map[string][]ModuleSource{}
	priorOutputs := map[string]Object{}
	inherited := map[string]ModuleMemo{}
	if req.inherited != nil {
		if req.inherited.Snapshot.Compiler != snap.Compiler || req.inherited.Snapshot.Workspace != snap.Workspace || req.inherited.Snapshot.Output != snap.Output || req.inherited.Diagnostics != nil {
			return m, nil, fmt.Errorf("incompatible inherited module snapshot")
		}
		for _, memo := range req.inherited.Modules {
			inherited[memo.Name] = memo
		}
	}
	if previous != nil {
		for _, part := range artifacts(*previous) {
			validated[part] = true
		}
		for _, memo := range previous.Modules {
			priorSources[memo.Name] = memo.Sources
		}
		for _, out := range previous.Outputs {
			priorOutputs[out.Path] = out.Object
		}
	}
	if err := validateExpectedOutputs(req); err != nil {
		return m, nil, err
	}
	stagedRaw := make([][]byte, len(req.Outputs))
	if err := boundedEach(len(req.Outputs), func(i int) error {
		out := req.Outputs[i]
		if !outputPath(out.Kind, out.Module, out.Path) {
			return fmt.Errorf("unowned output path: %s", out.Path)
		}
		source := absolute(req.Spec.Workspace, out.Source)
		var expected *Object
		if object, ok := req.expectedOutputs[out.Path]; ok {
			expected = &object
			if priorObj, hasPrior := priorOutputs[out.Path]; hasPrior && priorObj == object && fileMatches(source, object) {
				objPath := filepath.Join(s.cache, "objects", object.SHA256)
				if info, err := os.Lstat(objPath); err == nil && info.Mode().IsRegular() && info.Size() == object.Bytes {
					m.Outputs[i] = OwnedOutput{Path: out.Path, Kind: out.Kind, Module: out.Module, Object: object}
					return nil
				}
			}
			info, err := os.Lstat(source)
			if err != nil || !info.Mode().IsRegular() || info.Size() != object.Bytes {
				return fmt.Errorf("emitted Go file changed before publication: %s", out.Path)
			}
		}
		data, err := os.ReadFile(source)
		if err != nil {
			return err
		}
		obj, err := s.putStagedObjectExpected(data, expected)
		if err != nil {
			return err
		}
		stagedRaw[i] = data
		m.Outputs[i] = OwnedOutput{Path: out.Path, Kind: out.Kind, Module: out.Module, Object: obj}
		return nil
	}); err != nil {
		return m, nil, err
	}
	stagedData := make(map[string][]byte, len(req.Outputs))
	for i, data := range stagedRaw {
		if data != nil {
			stagedData[req.Outputs[i].Path] = data
		}
	}
	sort.Slice(m.Outputs, func(i, j int) bool { return m.Outputs[i].Path < m.Outputs[j].Path })
	packOK := map[string]int64{}
	if !statCacheDisabled() && s.packs != nil && previous != nil && req.inherited != nil && previous.Snapshot.Key == req.inherited.Snapshot.Key {
		needPacks := map[string]bool{}
		for _, mod := range req.Modules {
			if !mod.Inherited {
				continue
			}
			if prior, ok := inherited[mod.Name]; ok {
				for _, part := range artifacts(Manifest{Modules: []ModuleMemo{prior}}) {
					if entry, okP := s.packs.entries[part.Object.SHA256]; okP {
						needPacks[entry.Pack] = true
					}
				}
			}
		}
		for pack := range needPacks {
			pPath := filepath.Join(s.cache, "packs", pack+".pack")
			if info, err := os.Lstat(pPath); err == nil && info.Mode().IsRegular() {
				if sha, _, hit := lookupStatDigest(pPath, info); hit && sha == pack {
					packOK[pack] = info.Size()
				}
			}
		}
	}
	if err := boundedEach(len(req.Modules), func(i int) error {
		mod := req.Modules[i]
		if mod.Inherited {
			prior, ok := inherited[mod.Name]
			if !ok || len(mod.Parts) != 0 || mod.Reads != nil || mod.Capsule != nil || len(mod.Sources) != 0 {
				return fmt.Errorf("invalid inherited module: %s", mod.Name)
			}
			for _, part := range artifacts(Manifest{Modules: []ModuleMemo{prior}}) {
				if s.packs != nil {
					if entry, okP := s.packs.entries[part.Object.SHA256]; okP {
						if packSize, verified := packOK[entry.Pack]; verified && entry.Bytes == part.Object.Bytes && entry.Offset >= 0 && entry.Offset+entry.Bytes <= packSize {
							continue
						}
					}
				}
				if err := s.verifyObject(part.Object); err != nil {
					// A concurrent publisher may have retired this generation.
					// Restore only from the pinned, hash-checked snapshot; a
					// corrupt still-indexed pack is an error, not a cache hit.
					_, indexed := s.packs.entries[part.Object.SHA256]
					if req.inheritedStore == nil || indexed {
						return fmt.Errorf("inherited module %s: %w", mod.Name, err)
					}
					data, readErr := req.inheritedStore.validateObject(part.Object)
					if readErr != nil {
						return fmt.Errorf("inherited module %s: %w", mod.Name, readErr)
					}
					if _, err := packer.put(data); err != nil {
						return err
					}
				}
			}
			prior.Prepared, prior.OptimizerEnvironment, prior.CallerDemands = mod.Prepared, mod.OptimizerEnvironment, mod.CallerDemands
			prior.EmitterEnvironment, prior.Metadata, prior.FFIDigest = mod.EmitterEnvironment, mod.Metadata, mod.FFIDigest
			prior.Capsule = nil // Revalidate optional anchors against the complete new generation below.
			m.Modules[i] = prior
			return nil
		}
		memo := ModuleMemo{Name: mod.Name, Prepared: mod.Prepared, OptimizerEnvironment: mod.OptimizerEnvironment, EmitterEnvironment: mod.EmitterEnvironment, CallerDemands: mod.CallerDemands, Metadata: mod.Metadata, FFIDigest: mod.FFIDigest, Parts: []Artifact{}}
		for _, part := range mod.Parts {
			a, err := s.stageArtifact(req.Spec.Workspace, part, validated, packer)
			if err != nil {
				return err
			}
			memo.Parts = append(memo.Parts, a)
		}
		for _, source := range mod.Sources {
			a, err := s.stageModuleSource(req.Spec.Workspace, source, priorSources[mod.Name], packer)
			if err != nil {
				return err
			}
			memo.Sources = append(memo.Sources, a)
		}
		if mod.Reads != nil {
			a, err := s.stageArtifact(req.Spec.Workspace, *mod.Reads, validated, packer)
			if err != nil {
				return err
			}
			memo.Reads = &a
		}
		m.Modules[i] = memo
		return nil
	}); err != nil {
		return m, nil, err
	}
	if err := s.stageCapsules(req, snap, previous, &m, packer); err != nil {
		return m, nil, err
	}
	if req.Diagnostics != nil {
		a, err := s.stageArtifact(req.Spec.Workspace, *req.Diagnostics, validated, packer)
		if err != nil {
			return m, nil, err
		}
		m.Diagnostics = &a
	}
	if err := validateManifest(m); err != nil {
		return m, nil, err
	}
	if err := packer.flush(); err != nil {
		return m, nil, err
	}
	// This also covers byte-identical objects left by an interrupted/failed stage
	// whose renames were not yet durable. It precedes ownership and public writes.
	return m, stagedData, syncDirectory(filepath.Join(s.cache, "objects"))
}

// A private expected inventory must cover exactly the package outputs. A nil
// inventory retains the storage API's historical caller-supplied output path.
func validateExpectedOutputs(req Request) error {
	if req.expectedOutputs == nil {
		return nil
	}
	seen := map[string]bool{}
	for _, out := range req.Outputs {
		expected, exists := req.expectedOutputs[out.Path]
		switch out.Kind {
		case "package", "ffi-package", "order", "package-init":
			if !exists || !validObject(expected) || seen[out.Path] {
				return fmt.Errorf("missing/invalid/duplicate expected emitted Go output: %s", out.Path)
			}
			seen[out.Path] = true
		default:
			if exists {
				return fmt.Errorf("unexpected expectation for non-package output: %s", out.Path)
			}
		}
	}
	if len(seen) != len(req.expectedOutputs) {
		return fmt.Errorf("expected emitted Go output is outside request inventory")
	}
	return nil
}

// Each task owns its result slot; completion order cannot reorder a manifest.
// The caller retains the publication lock until every task has been joined,
// including on failure. Staging joins before ownership/public writes; output
// publication joins before deletion, the final input check and commit. Equal
// objects may race to replace the same digest with the same durable bytes.
func boundedEach(count int, task func(int) error) error {
	errors := make([]error, count)
	workers := min(8, count)
	var pending sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		pending.Add(1)
		go func(start int) {
			defer pending.Done()
			for i := start; i < count; i += workers {
				errors[i] = task(i)
			}
		}(worker)
	}
	pending.Wait()
	for _, err := range errors {
		if err != nil {
			return err
		}
	}
	return nil
}

func (s store) stageArtifact(root string, part StagedArtifact, validated map[Artifact]bool, packer *packWriter) (Artifact, error) {
	data := part.data
	if data == nil {
		var err error
		data, err = os.ReadFile(absolute(root, part.Source))
		if err != nil {
			return Artifact{}, err
		}
	}
	identity := Artifact{Codec: part.Codec, Object: Object{SHA256: digest(data), Bytes: int64(len(data))}}
	if !validated[identity] {
		validate := validateWire
		if part.Codec == moduleReadsCodec {
			validate = validateReadOwners
		}
		if err := validate(data); err != nil {
			return Artifact{}, err
		}
	}
	obj, err := packer.put(data)
	return Artifact{Codec: part.Codec, Object: obj}, err
}

func artifacts(m Manifest) []Artifact {
	parts := []Artifact{}
	for _, mod := range m.Modules {
		parts = append(parts, mod.Parts...)
		if mod.Reads != nil {
			parts = append(parts, *mod.Reads)
		}
		for _, source := range mod.Sources {
			parts = append(parts, Artifact{Codec: source.Codec, Object: source.Object})
		}
	}
	if m.Diagnostics != nil {
		parts = append(parts, *m.Diagnostics)
	}
	return parts
}

// Compilation caches rely on atomic temp+rename visibility rather than per-file
// NVMe fsync barriers (matching go build, cargo, iris, and purs). Set
// GOPURS_CACHE_FSYNC=1 to opt into crash-durable fsync barriers.
func cacheFsyncEnabled() bool {
	return os.Getenv("GOPURS_CACHE_FSYNC") == "1"
}

func atomicWrite(path string, data []byte, mode os.FileMode) error {
	if !cacheFsyncEnabled() {
		return atomicReplaceFileFast(path, data, mode)
	}
	if err := atomicReplaceFile(path, data, mode); err != nil {
		return err
	}
	return syncDirectory(filepath.Dir(path))
}

// The replacement has durable contents. Its directory entry becomes durable
// only after the caller's directory barrier (immediate in atomicWrite, grouped
// for private staged objects and journal-covered public outputs). A failure
// before that barrier cannot commit a manifest referencing the replacement.
func atomicReplaceFile(path string, data []byte, mode os.FileMode) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".gopurs-txn-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Chmod(mode); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

var (
	fastTxnPid = os.Getpid()
	fastTxnSeq atomic.Uint64
)

func atomicReplaceFileFast(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	tmp := filepath.Join(dir, fmt.Sprintf(".gopurs-txn-%d-%d", fastTxnPid, fastTxnSeq.Add(1)))
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		// Fallback to CreateTemp if name collided (e.g. reused PID across containers).
		f, err = os.CreateTemp(dir, ".gopurs-txn-")
		if err != nil {
			return err
		}
		tmp = f.Name()
		if chErr := f.Chmod(mode); chErr != nil {
			f.Close()
			_ = os.Remove(tmp)
			return chErr
		}
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func syncDirectory(path string) error {
	if !cacheFsyncEnabled() {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}

func (s store) ensureGoMod() error {
	path := filepath.Join(s.root, "go.mod")
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("go.mod is not a regular file")
		}
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	// Exclusive link publishes a complete initial file without replacing a file
	// concurrently created by Go. Dependencies, replace/toolchain and go.sum are
	// not compiler-owned and are never overwritten or garbage-collected.
	f, err := os.CreateTemp(s.root, ".gopurs-mod-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString("module gopurs/output\n\ngo 1.22\n"); err != nil {
		f.Close()
		return err
	}
	if err := f.Chmod(0644); err != nil {
		f.Close()
		return err
	}
	if cacheFsyncEnabled() {
		if err := f.Sync(); err != nil {
			f.Close()
			return err
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Link(f.Name(), path); err != nil && !os.IsExist(err) {
		return err
	}
	return syncDirectory(s.root)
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
// coarser timestamps require at least 2s of age before trusting a stat hit.
func statStampTrustworthy(stamp fileStatStamp) bool {
	if stamp.MtimeNs%1_000_000 != 0 || stamp.CtimeNs%1_000_000 != 0 {
		return true
	}
	return time.Now().UnixNano()-stamp.MtimeNs >= int64(2*time.Second)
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
