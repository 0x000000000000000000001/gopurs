package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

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
			m.PostPbo = cloneArtifactPtr(mod.PostPbo)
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
		roots = append(roots, absolute(workspace, ffiDir))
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
			filepath.Join(root, relSlash) + ".go",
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
