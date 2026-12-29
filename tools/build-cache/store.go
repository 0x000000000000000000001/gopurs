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
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
)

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
	obsoleteDirs := map[string]bool{}
	for _, path := range obsolete {
		if err := os.Remove(path); err != nil {
			return Response{}, err
		}
		dir := filepath.Dir(path)
		if err := syncDirectory(dir); err != nil {
			return Response{}, err
		}
		obsoleteDirs[dir] = true
	}
	if len(obsoleteDirs) > 0 {
		pruneEmptyOutputDirs(s.root, obsoleteDirs)
	}
	if err := s.canonicalizeOutputDirs(manifest.Outputs); err != nil {
		return Response{}, err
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

func pruneEmptyOutputDirs(root string, dirs map[string]bool) {
	cleanRoot := filepath.Clean(root)
	ordered := make([]string, 0, len(dirs))
	for dir := range dirs {
		ordered = append(ordered, filepath.Clean(dir))
	}
	sort.Slice(ordered, func(i, j int) bool {
		di := strings.Count(ordered[i], string(os.PathSeparator))
		dj := strings.Count(ordered[j], string(os.PathSeparator))
		if di != dj {
			return di > dj
		}
		return ordered[i] > ordered[j]
	})
	for _, dir := range ordered {
		for dir != cleanRoot && strings.HasPrefix(dir, cleanRoot+string(os.PathSeparator)) {
			base := filepath.Base(dir)
			if base == ".gopurs-cache" || base == ".mu-cache" {
				break
			}
			if err := os.Remove(dir); err != nil {
				break
			}
			dir = filepath.Dir(dir)
		}
	}
}

// canonicalizeOutputDirs reconciles on-disk directory casing for compiler-owned
// output directories on case-insensitive filesystems (such as macOS APFS).
// When an existing directory aliases the canonical sorted-order name only by
// case (verified via os.SameFile) and contains exclusively current owned
// outputs, a two-step rename restores exact clean-build directory casing.
func (s store) canonicalizeOutputDirs(outputs []OwnedOutput) error {
	if len(outputs) == 0 {
		return nil
	}
	sorted := append([]OwnedOutput(nil), outputs...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Path < sorted[j].Path })

	ownedFilesLower := make(map[string]bool, len(sorted))
	ownedDirsLower := make(map[string]bool, len(sorted))
	type dirLevel struct {
		parentRel string
		wantName  string
	}
	seenDir := make(map[string]bool, len(sorted))
	levels := make(map[int][]dirLevel)
	maxDepth := 0

	for _, out := range sorted {
		rel := strings.TrimPrefix(filepath.ToSlash(out.Path), "/")
		ownedFilesLower[strings.ToLower(rel)] = true
		parts := strings.Split(rel, "/")
		for depth := 0; depth < len(parts)-1; depth++ {
			parentRel := strings.Join(parts[:depth], "/")
			wantName := parts[depth]
			fullRel := wantName
			if parentRel != "" {
				fullRel = parentRel + "/" + wantName
			}
			fullLower := strings.ToLower(fullRel)
			ownedDirsLower[fullLower] = true
			if !seenDir[fullLower] {
				seenDir[fullLower] = true
				levels[depth] = append(levels[depth], dirLevel{
					parentRel: parentRel,
					wantName:  wantName,
				})
				if depth > maxDepth {
					maxDepth = depth
				}
			}
		}
	}

	for depth := 0; depth <= maxDepth; depth++ {
		items := levels[depth]
		if len(items) == 0 {
			continue
		}
		byParent := make(map[string][]string)
		parents := make([]string, 0, len(items))
		for _, item := range items {
			if _, ok := byParent[item.parentRel]; !ok {
				parents = append(parents, item.parentRel)
			}
			byParent[item.parentRel] = append(byParent[item.parentRel], item.wantName)
		}
		sort.Strings(parents)
		for _, parentRel := range parents {
			parentAbs := s.root
			if parentRel != "" {
				parentAbs = filepath.Join(s.root, filepath.FromSlash(parentRel))
			}
			entries, err := os.ReadDir(parentAbs)
			if err != nil {
				return err
			}
			exact := make(map[string]bool, len(entries))
			for _, e := range entries {
				exact[e.Name()] = true
			}
			for _, want := range byParent[parentRel] {
				if want == ".gopurs-cache" || want == ".mu-cache" || exact[want] {
					continue
				}
				var actual string
				for _, e := range entries {
					if e.Name() != want && strings.EqualFold(e.Name(), want) && e.IsDir() && e.Type()&os.ModeSymlink == 0 {
						actual = e.Name()
						break
					}
				}
				if actual == "" {
					continue
				}
				actualAbs := filepath.Join(parentAbs, actual)
				wantAbs := filepath.Join(parentAbs, want)
				actualInfo, errA := os.Lstat(actualAbs)
				wantInfo, errW := os.Lstat(wantAbs)
				if errA != nil || errW != nil || !actualInfo.IsDir() || !os.SameFile(actualInfo, wantInfo) {
					continue
				}
				actualRel := actual
				if parentRel != "" {
					actualRel = parentRel + "/" + actual
				}
				onlyOwned, err := dirContainsOnlyOwned(actualAbs, actualRel, ownedFilesLower, ownedDirsLower)
				if err != nil {
					return err
				}
				if !onlyOwned {
					continue
				}
				tmpName := fmt.Sprintf(".gopurs-case-%d-%d", fastTxnPid, fastTxnSeq.Add(1))
				tmpAbs := filepath.Join(parentAbs, tmpName)
				if err := os.Rename(actualAbs, tmpAbs); err != nil {
					return err
				}
				if err := os.Rename(tmpAbs, wantAbs); err != nil {
					_ = os.Rename(tmpAbs, actualAbs)
					return err
				}
				if err := syncDirectory(parentAbs); err != nil {
					return err
				}
				delete(exact, actual)
				exact[want] = true
			}
		}
	}
	return nil
}

func dirContainsOnlyOwned(dirAbs, dirRel string, ownedFilesLower, ownedDirsLower map[string]bool) (bool, error) {
	entries, err := os.ReadDir(dirAbs)
	if err != nil {
		return false, err
	}
	for _, entry := range entries {
		name := entry.Name()
		childRel := dirRel + "/" + name
		childLower := strings.ToLower(childRel)
		childAbs := filepath.Join(dirAbs, name)
		info, err := os.Lstat(childAbs)
		if err != nil {
			return false, err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return false, nil
		}
		if info.IsDir() {
			if !ownedDirsLower[childLower] {
				return false, nil
			}
			ok, err := dirContainsOnlyOwned(childAbs, childRel, ownedFilesLower, ownedDirsLower)
			if err != nil || !ok {
				return false, err
			}
			continue
		}
		if !info.Mode().IsRegular() || !ownedFilesLower[childLower] {
			return false, nil
		}
	}
	return true, nil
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
		if mod.PostPbo != nil {
			parts = append(parts, *mod.PostPbo)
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
