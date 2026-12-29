package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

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
	// Resolve destinations and create parent directories sequentially in sorted
	// output order before concurrent writes. On case-insensitive filesystems,
	// parallel os.MkdirAll on sibling entries like "Main/main/main.go" and
	// "main/main.go" would otherwise race on the on-disk directory casing.
	paths := make([]string, len(outputs))
	createdDirs := make(map[string]bool, len(outputs))
	for i, out := range outputs {
		path, err := s.destination(out.Path)
		if err != nil {
			return err
		}
		paths[i] = path
		dir := filepath.Dir(path)
		if !createdDirs[dir] {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return err
			}
			createdDirs[dir] = true
		}
	}
	needsSync := make([]bool, len(outputs))
	if err := boundedEach(len(outputs), func(i int) error {
		out := outputs[i]
		path := paths[i]
		if fileMatches(path, out.Object) {
			if alreadySynced == nil || alreadySynced[out.Path] != out.Object {
				needsSync[i] = true
			}
			return nil
		}
		needsSync[i] = true
		data, ok := stagedData[out.Path]
		if !ok {
			var err error
			data, err = s.readObject(out.Object)
			if err != nil {
				return err
			}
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
			if !ok || len(mod.Parts) != 0 || mod.Reads != nil || mod.Capsule != nil || mod.PostPbo != nil || len(mod.Sources) != 0 {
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
		if mod.PostPbo != nil {
			a, err := s.stageArtifact(req.Spec.Workspace, *mod.PostPbo, validated, packer)
			if err != nil {
				return err
			}
			memo.PostPbo = &a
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
