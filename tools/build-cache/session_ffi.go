package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"gopurs/c1c"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
)

type observation struct {
	input       Input
	fingerprint Fingerprint
	bytes       []byte
	entries     []os.DirEntry
}
type ffiResolver struct {
	mu         sync.Mutex
	workspace  string
	persistDir string
	observed   map[string]observation
	roots      []string
}

func (r *ffiResolver) observe(kind, path string) (observation, error) {
	path = absolute(r.workspace, path)
	name := kind + "/" + path
	r.mu.Lock()
	if saved, ok := r.observed[name]; ok {
		r.mu.Unlock()
		return saved, nil
	}
	r.mu.Unlock()
	input := Input{Name: name, Kind: kind, Path: path}
	f, bytes, entries, err := readObservation(r.workspace, input)
	if err != nil {
		return observation{}, err
	}
	if r.persistDir != "" && f.Kind == "file" && f.State == "file" && f.Resolved != "" {
		if info, statErr := os.Stat(f.Resolved); statErr == nil {
			if stamp, okStamp := fileStampFromInfo(info); okStamp {
				storeStatDigest(f.Resolved, stamp, f.Digest, r.persistDir)
			}
		}
	}
	value := observation{input, f, bytes, entries}
	r.mu.Lock()
	if saved, ok := r.observed[name]; ok {
		r.mu.Unlock()
		return saved, nil
	}
	r.observed[name] = value
	r.mu.Unlock()
	return value, nil
}

// This resolver is used by both compiler hosts. Its trace includes unsuccessful
// candidates, skipped paths and every directory used to choose search roots.
func (r *ffiResolver) searchRoots(ffiDir string) ([]string, error) {
	r.mu.Lock()
	if r.roots != nil {
		roots := r.roots
		r.mu.Unlock()
		return roots, nil
	}
	r.mu.Unlock()
	roots := []string{}
	for _, name := range []string{".spago", "spago.d"} {
		dir := filepath.Join(r.workspace, name)
		parent, err := r.observe("directory", dir)
		if err != nil {
			return nil, err
		}
		for _, entry := range parent.entries {
			pkgDir := filepath.Join(dir, entry.Name())
			pkg, err := r.observe("directory", pkgDir)
			if err != nil {
				return nil, err
			}
			if pkg.fingerprint.State != "directory" {
				continue
			}
			versions := []string{}
			for _, child := range pkg.entries {
				if !strings.HasPrefix(child.Name(), "v") {
					continue
				}
				path := filepath.Join(pkgDir, child.Name())
				version, err := r.observe("directory", path)
				if err != nil {
					return nil, err
				}
				if version.fingerprint.State == "directory" {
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
		roots = append(roots, absolute(r.workspace, ffiDir))
	}
	roots = append(roots, r.workspace)
	for _, dir := range roots {
		if _, err := r.observe("directory", dir); err != nil {
			return nil, err
		}
	}
	r.mu.Lock()
	if r.roots == nil {
		r.roots = roots
	}
	out := r.roots
	r.mu.Unlock()
	return out, nil
}

func (r *ffiResolver) resolve(module SourceModule, ffiDir string) (observation, bool, error) {
	if module.Path != "" {
		candidate := module.Path
		if strings.HasSuffix(candidate, ".purs") {
			candidate = strings.TrimSuffix(candidate, ".purs") + ".go"
		}
		found, err := r.observe("file", candidate)
		if err != nil {
			return observation{}, false, err
		}
		if found.fingerprint.State == "file" {
			return found, true, nil
		}
	}
	roots, err := r.searchRoots(ffiDir)
	if err != nil {
		return observation{}, false, err
	}
	relSlash := filepath.FromSlash(strings.ReplaceAll(module.Name, ".", "/"))
	for _, root := range roots {
		for _, candidate := range []string{
			filepath.Join(root, "src", relSlash) + ".go",
			filepath.Join(root, "src", module.Name) + ".go",
			filepath.Join(root, relSlash) + ".go",
			filepath.Join(root, module.Name) + ".go",
		} {
			found, err := r.observe("file", candidate)
			if err != nil {
				return observation{}, false, err
			}
			if found.fingerprint.State == "file" {
				return found, true, nil
			}
		}
	}
	return observation{}, false, nil
}

func planSession(stage string, state *buildSession, modules []SourceModule, result *SessionResponse) error {
	if state.Planned {
		return fmt.Errorf("build inputs already planned")
	}
	if len(modules) != state.Count {
		return fmt.Errorf("TAST decoding did not produce every inventoried module")
	}
	resolver := ffiResolver{
		workspace:  state.Spec.Workspace,
		persistDir: filepath.Join(state.Spec.Output, ".gopurs-cache"),
		observed:   map[string]observation{},
	}
	ffiDir := ""
	for _, option := range state.Spec.Options {
		if option.Name == "ffi" {
			ffiDir = option.Value
		}
	}
	seen := map[string]bool{}
	foreignIndices := make([]int, 0, len(modules)/4)
	for i, module := range modules {
		if !validModule(module.Name) || seen[module.Name] {
			return fmt.Errorf("invalid/duplicate module: %s", module.Name)
		}
		seen[module.Name] = true
		if module.HasForeign {
			foreignIndices = append(foreignIndices, i)
		}
	}
	resolvedFFI := make([]FrozenFFI, len(foreignIndices))
	if err := boundedEach(len(foreignIndices), func(k int) error {
		i := foreignIndices[k]
		module := modules[i]
		found, exists, err := resolver.resolve(module, ffiDir)
		if err != nil {
			return err
		}
		ffi := FrozenFFI{Name: module.Name, Found: exists, Digest: Key("ffi-absent", module.Name)}
		if exists {
			ffi.Digest = Key("ffi-module", found.input.Path, found.fingerprint.Resolved, found.fingerprint.Digest)
			ffi.Path, ffi.File = found.input.Path, filepath.Join(stage, "ffi", fmt.Sprintf("%d.go", i))
			if err := os.WriteFile(ffi.File, found.bytes, 0400); err != nil {
				return err
			}
		}
		resolvedFFI[k] = ffi
		return nil
	}); err != nil {
		return err
	}
	result.FFI = append(result.FFI, resolvedFFI...)
	expected := append([]Fingerprint{}, state.Snapshot.Inputs...)
	for _, value := range resolver.observed {
		state.Spec.Inputs = append(state.Spec.Inputs, value.input)
		expected = append(expected, value.fingerprint)
	}
	sort.Slice(expected, func(i, j int) bool { return expected[i].Name < expected[j].Name })
	expectedSnap := state.Snapshot
	expectedSnap.Inputs = expected
	obsTast, tastDirSt, hasTastDir := lookupMemStageSnap(stage)
	current, err := verifySnapshotUnchanged(state.Spec, expectedSnap, obsTast, tastDirSt, hasTastDir)
	if err != nil {
		return err
	}
	if current.Compiler != state.Snapshot.Compiler || !reflect.DeepEqual(current.Inputs, expected) {
		return fmt.Errorf("inputs changed while freezing FFI; retry the build")
	}
	state.Snapshot, state.Modules, state.Planned = current, modules, true
	if err := saveSession(stage, *state); err != nil {
		return err
	}
	result.Status = "planned"
	return nil
}

func saveSession(stage string, state buildSession) error {
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	// Private staging metadata needs atomic visibility, not a crash-durability fsync.
	return atomicReplaceFileFast(filepath.Join(stage, "session.json"), data, 0600)
}

type ffiSummaryDiskCache struct {
	Schema  int                            `json:"schema"`
	Entries map[string]*c1c.FileFFISummary `json:"entries"`
}

var (
	ffiSummaryMemMu      sync.RWMutex
	ffiSummaryMem        = map[string]*c1c.FileFFISummary{}
	ffiSummaryDiskLoaded = map[string]bool{}
)

func loadFFISummaryDiskCache(cacheRoot string) {
	if cacheRoot == "" {
		return
	}
	ffiSummaryMemMu.RLock()
	loaded := ffiSummaryDiskLoaded[cacheRoot]
	ffiSummaryMemMu.RUnlock()
	if loaded {
		return
	}
	raw, err := os.ReadFile(filepath.Join(cacheRoot, "ffi-reach-v2.json"))
	ffiSummaryMemMu.Lock()
	defer ffiSummaryMemMu.Unlock()
	if ffiSummaryDiskLoaded[cacheRoot] {
		return
	}
	ffiSummaryDiskLoaded[cacheRoot] = true
	if err != nil {
		return
	}
	var disk ffiSummaryDiskCache
	if json.Unmarshal(raw, &disk) != nil || disk.Schema != 2 || disk.Entries == nil {
		return
	}
	for k, v := range disk.Entries {
		if v != nil {
			if _, ok := ffiSummaryMem[k]; !ok {
				ffiSummaryMem[k] = v
			}
		}
	}
}

func saveFFISummaryDiskCache(cacheRoot string, keepKeys []string) {
	if cacheRoot == "" || len(keepKeys) == 0 {
		return
	}
	ffiSummaryMemMu.RLock()
	entries := make(map[string]*c1c.FileFFISummary, len(keepKeys))
	for _, k := range keepKeys {
		if v := ffiSummaryMem[k]; v != nil {
			entries[k] = v
		}
	}
	ffiSummaryMemMu.RUnlock()
	if len(entries) == 0 {
		return
	}
	if encoded, err := json.Marshal(ffiSummaryDiskCache{Schema: 2, Entries: entries}); err == nil {
		_ = os.MkdirAll(cacheRoot, 0700)
		_ = atomicReplaceFileFast(filepath.Join(cacheRoot, "ffi-reach-v2.json"), encoded, 0600)
	}
}

func loadOrComputeFFISummaryWithData(stage string, state buildSession, file packageSource, preloaded []byte) (*c1c.FileFFISummary, string, bool, error) {
	cacheKey := digest([]byte("ffi-reach-v1\x00" + file.Path + "\x00" + file.SHA256))
	ffiSummaryMemMu.RLock()
	cached := ffiSummaryMem[cacheKey]
	ffiSummaryMemMu.RUnlock()
	if cached != nil {
		return cached, cacheKey, false, nil
	}
	data := preloaded
	if data == nil {
		var err error
		data, err = readPackageSource(stage, state, file)
		if err != nil {
			return nil, cacheKey, false, fmt.Errorf("incremental cache: %w", err)
		}
	}
	summary, err := c1c.SummarizeFFIFile(file.Path, string(data))
	if err != nil {
		return nil, cacheKey, false, err
	}
	ffiSummaryMemMu.Lock()
	if len(ffiSummaryMem) >= 4096 {
		ffiSummaryMem = map[string]*c1c.FileFFISummary{}
	}
	ffiSummaryMem[cacheKey] = summary
	ffiSummaryMemMu.Unlock()
	return summary, cacheKey, true, nil
}

type ffiValidationFastCache struct {
	Schema        int               `json:"schema"`
	FFIDigest     string            `json:"ffiDigest"`
	HasMissing    bool              `json:"hasMissing"`
	GenFiles      map[string]string `json:"genFiles,omitempty"`
	EntryOwners   map[string]string `json:"entryOwners,omitempty"`
	UnsafeSymbols []string          `json:"unsafeSymbols,omitempty"`
}

func computeFFISetDigest(entries []string, ffiFiles []packageSource) string {
	parts := make([]string, 0, 1+len(entries)+3*len(ffiFiles))
	parts = append(parts, "entries:"+strings.Join(entries, ","))
	for _, f := range ffiFiles {
		parts = append(parts, f.Owner, f.Path, f.SHA256)
	}
	return Key("ffi-valid-v1", parts...)
}

func tryFastValidateSessionFFI(stage string, state buildSession, cacheRoot string, entries []string, ffiFiles, genFiles []packageSource) (bool, error) {
	if cacheRoot == "" || os.Getenv("GOPURS_VERIFY_HASHES") == "1" {
		return false, nil
	}
	raw, err := os.ReadFile(filepath.Join(cacheRoot, "ffi-valid-v1.json"))
	if err != nil {
		return false, nil
	}
	var cached ffiValidationFastCache
	if json.Unmarshal(raw, &cached) != nil || cached.Schema != 1 {
		return false, nil
	}
	ffiDigest := computeFFISetDigest(entries, ffiFiles)
	if cached.FFIDigest != ffiDigest {
		return false, nil
	}
	if !cached.HasMissing {
		return true, nil
	}
	if len(genFiles) != len(cached.GenFiles) {
		return false, nil
	}
	var changed []packageSource
	for _, f := range genFiles {
		prevSHA, ok := cached.GenFiles[f.Path]
		if !ok {
			return false, nil
		}
		if prevSHA != f.SHA256 {
			changed = append(changed, f)
		}
	}
	if len(changed) == 0 {
		return true, nil
	}
	if len(changed) > 16 {
		return false, nil
	}
	unsafe := make(map[string]bool, len(cached.UnsafeSymbols))
	for _, sym := range cached.UnsafeSymbols {
		unsafe[sym] = true
	}
	changedPaths := make(map[string]bool, len(changed))
	for _, f := range changed {
		changedPaths[f.Path] = true
	}
	summaries := make([]*c1c.FileFFISummary, len(changed))
	if err := boundedEach(len(changed), func(i int) error {
		data, err := readPackageSource(stage, state, changed[i])
		if err != nil {
			return err
		}
		summary, err := c1c.SummarizeFFIFile(changed[i].Path, string(data))
		if err != nil {
			return err
		}
		summaries[i] = summary
		return nil
	}); err != nil {
		return false, nil
	}
	for i, s := range summaries {
		if !c1c.SummaryCleanAgainstUnsafe(s, unsafe) {
			return false, nil
		}
		path := changed[i].Path
		for entry, ownerPath := range cached.EntryOwners {
			if ownerPath == path && s.Decls[entry] == nil {
				return false, nil
			}
		}
	}
	// Update only changed genFile SHAs in the small fast-validation cache.
	for _, f := range changed {
		cached.GenFiles[f.Path] = f.SHA256
	}
	if encoded, err := json.Marshal(cached); err == nil {
		_ = atomicReplaceFileFast(filepath.Join(cacheRoot, "ffi-valid-v1.json"), encoded, 0600)
	}
	return true, nil
}

func saveFastValidateSessionFFI(cacheRoot string, entries []string, ffiFiles, genFiles []packageSource, hasMissing bool, allSummaries []*c1c.FileFFISummary, genSummaries []*c1c.FileFFISummary, roots []string) {
	if cacheRoot == "" {
		return
	}
	record := ffiValidationFastCache{
		Schema:     1,
		FFIDigest:  computeFFISetDigest(entries, ffiFiles),
		HasMissing: hasMissing,
	}
	if hasMissing {
		record.GenFiles = make(map[string]string, len(genFiles))
		for _, f := range genFiles {
			record.GenFiles[f.Path] = f.SHA256
		}
		record.EntryOwners = make(map[string]string, len(roots))
		for i, f := range genFiles {
			s := genSummaries[i]
			if s == nil {
				continue
			}
			for _, root := range roots {
				if s.Decls[root] != nil {
					record.EntryOwners[root] = f.Path
				}
			}
		}
		record.UnsafeSymbols = c1c.UnsafeFFISymbols(allSummaries)
	}
	if encoded, err := json.Marshal(record); err == nil {
		_ = os.MkdirAll(cacheRoot, 0700)
		_ = atomicReplaceFileFast(filepath.Join(cacheRoot, "ffi-valid-v1.json"), encoded, 0600)
	}
}

func validateSessionFFI(stage string, state buildSession, entries []string) error {
	if !state.Planned {
		return fmt.Errorf("FFI validation requires frozen build inputs")
	}
	if len(entries) == 0 {
		return nil
	}
	files, err := packageSources(stage, state)
	if err != nil {
		return fmt.Errorf("incremental cache: %w", err)
	}
	cacheRoot := cacheDirectory(state.Spec)
	var ffiFiles []packageSource
	var genFiles []packageSource
	for _, file := range files {
		if strings.HasPrefix(file.Owner, "ffi/") {
			ffiFiles = append(ffiFiles, file)
		} else {
			genFiles = append(genFiles, file)
		}
	}
	if ok, err := tryFastValidateSessionFFI(stage, state, cacheRoot, entries, ffiFiles, genFiles); err != nil {
		return err
	} else if ok {
		return nil
	}
	loadFFISummaryDiskCache(cacheRoot)
	// Fast pre-scan: if no FFI file contains MissingFFIMarker, no missing FFI
	// stub exists anywhere in this build and we avoid parsing any Go ASTs.
	markerBytes := []byte(c1c.MissingFFIMarker)
	ffiRaw := make([][]byte, len(ffiFiles))
	ffiHasMarker := make([]bool, len(ffiFiles))
	if err := boundedEach(len(ffiFiles), func(i int) error {
		data, err := readPackageSource(stage, state, ffiFiles[i])
		if err != nil {
			return fmt.Errorf("incremental cache: %w", err)
		}
		ffiRaw[i] = data
		ffiHasMarker[i] = bytes.Contains(data, markerBytes)
		return nil
	}); err != nil {
		return err
	}
	anyMarker := false
	for _, has := range ffiHasMarker {
		if has {
			anyMarker = true
			break
		}
	}
	if !anyMarker {
		saveFastValidateSessionFFI(cacheRoot, entries, ffiFiles, genFiles, false, nil, nil, nil)
		return nil
	}

	ffiSummaries := make([]*c1c.FileFFISummary, len(ffiFiles))
	ffiKeys := make([]string, len(ffiFiles))
	dirty := false
	var dirtyMu sync.Mutex
	if err := boundedEach(len(ffiFiles), func(i int) error {
		summary, k, computed, err := loadOrComputeFFISummaryWithData(stage, state, ffiFiles[i], ffiRaw[i])
		if err != nil {
			return err
		}
		ffiSummaries[i] = summary
		ffiKeys[i] = k
		if computed {
			dirtyMu.Lock()
			dirty = true
			dirtyMu.Unlock()
		}
		return nil
	}); err != nil {
		return err
	}
	missing := false
	for _, s := range ffiSummaries {
		if s != nil && len(s.Missing) > 0 {
			missing = true
			break
		}
	}
	if !missing {
		if dirty {
			saveFFISummaryDiskCache(cacheRoot, ffiKeys)
		}
		saveFastValidateSessionFFI(cacheRoot, entries, ffiFiles, genFiles, false, nil, nil, nil)
		return nil
	}
	// Demand-driven reverse reachability: only parse generated Go files whose
	// raw source mentions a symbol in the backward closure of missing FFI stubs
	// (plus the entry module files to verify every entry root exists). Any file
	// not mentioning a symbol in the fixed-point backward closure cannot have a
	// reference edge into it, so skipping its Go AST parse is exact.
	roots := make([]string, 0, len(entries))
	entryMods := make(map[string]bool, len(entries))
	for _, module := range entries {
		roots = append(roots, "Get_"+strings.ReplaceAll(module, ".", "_")+"_main")
		entryMods[module] = true
	}
	genSummaries := make([]*c1c.FileFFISummary, len(genFiles))
	genKeys := make([]string, len(genFiles))
	genRaw := make([][]byte, len(genFiles))
	genParsed := make([]bool, len(genFiles))

	// Check which generated files already have cached summaries in memory/disk
	// or own an entry point; for the rest, only read bytes on demand.
	var initialParse []int
	for i, f := range genFiles {
		if entryMods[f.Module] {
			initialParse = append(initialParse, i)
		}
	}
	parseBatch := func(indices []int) error {
		if len(indices) == 0 {
			return nil
		}
		return boundedEach(len(indices), func(k int) error {
			idx := indices[k]
			summary, key, computed, err := loadOrComputeFFISummaryWithData(stage, state, genFiles[idx], genRaw[idx])
			if err != nil {
				return err
			}
			genSummaries[idx] = summary
			genKeys[idx] = key
			genParsed[idx] = true
			if computed {
				dirtyMu.Lock()
				dirty = true
				dirtyMu.Unlock()
			}
			return nil
		})
	}
	if err := parseBatch(initialParse); err != nil {
		return err
	}
	// Read remaining generated files only once for fast byte-substring scanning.
	var unread []int
	for i := range genFiles {
		if !genParsed[i] {
			unread = append(unread, i)
		}
	}
	if len(unread) > 0 {
		if err := boundedEach(len(unread), func(k int) error {
			idx := unread[k]
			data, err := readPackageSource(stage, state, genFiles[idx])
			if err != nil {
				return fmt.Errorf("incremental cache: %w", err)
			}
			genRaw[idx] = data
			return nil
		}); err != nil {
			return err
		}
	}
	// If any entry root wasn't found in the entry module files, parse any file
	// mentioning that root symbol so CheckMissingFFISummaries validates entries.
	var missingRootFiles []int
	for _, root := range roots {
		found := false
		for _, s := range ffiSummaries {
			if s != nil && s.Decls[root] != nil {
				found = true
				break
			}
		}
		if !found {
			for i, s := range genSummaries {
				if s != nil && s.Decls[root] != nil {
					found = true
					break
				}
				_ = i
			}
		}
		if !found {
			rb := []byte(root)
			for i := range genFiles {
				if !genParsed[i] && bytes.Contains(genRaw[i], rb) {
					missingRootFiles = append(missingRootFiles, i)
				}
			}
		}
	}
	if err := parseBatch(missingRootFiles); err != nil {
		return err
	}

	collectActiveSummaries := func() []*c1c.FileFFISummary {
		out := make([]*c1c.FileFFISummary, 0, len(ffiSummaries)+16)
		out = append(out, ffiSummaries...)
		for _, s := range genSummaries {
			if s != nil {
				out = append(out, s)
			}
		}
		return out
	}

	seenUnsafe := map[string]bool{}
	frontier := c1c.UnsafeFFISymbols(collectActiveSummaries())
	for len(frontier) > 0 {
		var newSyms []string
		for _, sym := range frontier {
			if !seenUnsafe[sym] {
				seenUnsafe[sym] = true
				newSyms = append(newSyms, sym)
			}
		}
		if len(newSyms) == 0 {
			break
		}
		matcher := newFFITokenMatcher(newSyms)
		matched := make([]bool, len(genFiles))
		_ = boundedEach(len(genFiles), func(i int) error {
			if genParsed[i] || len(genRaw[i]) == 0 {
				return nil
			}
			if matcher.matches(genRaw[i]) {
				matched[i] = true
			}
			return nil
		})
		var toParse []int
		for i, ok := range matched {
			if ok {
				toParse = append(toParse, i)
			}
		}
		if len(toParse) == 0 {
			break
		}
		if err := parseBatch(toParse); err != nil {
			return err
		}
		frontier = c1c.UnsafeFFISymbols(collectActiveSummaries())
	}

	if dirty {
		keep := make([]string, 0, len(ffiKeys)+len(genKeys))
		keep = append(keep, ffiKeys...)
		for _, k := range genKeys {
			if k != "" {
				keep = append(keep, k)
			}
		}
		saveFFISummaryDiskCache(cacheRoot, keep)
	}
	allSummaries := collectActiveSummaries()
	if err := c1c.CheckMissingFFISummaries(allSummaries, roots); err != nil {
		return err
	}
	saveFastValidateSessionFFI(cacheRoot, entries, ffiFiles, genFiles, true, allSummaries, genSummaries, roots)
	return nil
}
