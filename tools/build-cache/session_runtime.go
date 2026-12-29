package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"gopurs/c1c"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

var ffiIdentClass = func() [256]uint8 {
	var t [256]uint8
	for c := 'a'; c <= 'z'; c++ {
		t[c] = 1
	}
	for c := 'A'; c <= 'Z'; c++ {
		t[c] = 1
	}
	t['_'] = 1
	for c := '0'; c <= '9'; c++ {
		t[c] = 2
	}
	return t
}()

type ffiTokenMatcher struct {
	want      map[string]struct{}
	firstByte [256]bool
	minLen    int
	maxLen    int
	raw       [][]byte
}

func isASCIIIdentToken(s string) bool {
	if len(s) == 0 || ffiIdentClass[s[0]] != 1 {
		return false
	}
	for i := 1; i < len(s); i++ {
		if ffiIdentClass[s[i]] == 0 {
			return false
		}
	}
	return true
}

func newFFITokenMatcher(symbols []string) ffiTokenMatcher {
	m := ffiTokenMatcher{minLen: 1<<30 - 1}
	for _, sym := range symbols {
		if isASCIIIdentToken(sym) {
			if m.want == nil {
				m.want = make(map[string]struct{}, len(symbols))
			}
			m.want[sym] = struct{}{}
			m.firstByte[sym[0]] = true
			if len(sym) < m.minLen {
				m.minLen = len(sym)
			}
			if len(sym) > m.maxLen {
				m.maxLen = len(sym)
			}
		} else if sym != "" {
			m.raw = append(m.raw, []byte(sym))
		}
	}
	return m
}

func (m *ffiTokenMatcher) matches(src []byte) bool {
	if len(m.want) > 0 {
		// For 1-2 tokens, SIMD-accelerated bytes.Index beats byte-by-byte scanning.
		if len(m.want) <= 2 {
			for sym := range m.want {
				if bytes.Contains(src, []byte(sym)) {
					return true
				}
			}
		} else {
			n := len(src)
			minLen, maxLen := m.minLen, m.maxLen
			for i := 0; i < n; {
				b := src[i]
				if ffiIdentClass[b] == 1 {
					start := i
					i++
					for i < n && ffiIdentClass[src[i]] != 0 {
						i++
					}
					if m.firstByte[b] {
						tokLen := i - start
						if tokLen >= minLen && tokLen <= maxLen {
							if _, ok := m.want[string(src[start:i])]; ok {
								return true
							}
						}
					}
				} else {
					i++
				}
			}
		}
	}
	for _, tok := range m.raw {
		if bytes.Contains(src, tok) {
			return true
		}
	}
	return false
}

func publishSession(stage string, state buildSession, req SessionRequest, result *SessionResponse) error {
	if len(req.Reused) != 0 && !usesGoPackages(state.Spec) {
		if err := restorePriorSources(stage, state); err != nil {
			return err
		}
	}
	if !state.Planned {
		return fmt.Errorf("build inputs were not frozen")
	}
	outputs := []StagedOutput{}
	var expectedOutputs map[string]Object
	seen := map[string]bool{}
	add := func(kind, module, path string, optional bool) error {
		if seen[path] {
			return fmt.Errorf("generated path collision: %s", path)
		}
		seen[path] = true
		source := filepath.Join(stage, "output", filepath.FromSlash(path))
		if _, err := os.Stat(source); optional && os.IsNotExist(err) {
			return nil
		}
		outputs = append(outputs, StagedOutput{Path: path, Kind: kind, Module: module, Source: source})
		return nil
	}
	if err := add("runtime", "", "gopurs_runtime/runtime.go", false); err != nil {
		return err
	}
	for _, extra := range []string{
		"gopurs_runtime/simd_asm.go",
		"gopurs_runtime/simd_generic.go",
		"gopurs_runtime/simd_arm64.s",
		"gopurs_runtime/simd_amd64.s",
		"gopurs_runtime/gpu_darwin.go",
		"gopurs_runtime/gpu_darwin_arm64.s",
		"gopurs_runtime/gpu_stub.go",
	} {
		if err := add("runtime", "", extra, true); err != nil {
			return err
		}
	}
	if usesGoPackages(state.Spec) {
		files, expected, err := packageOutputPlanInOutput(stage, state.Spec.Output, state.Modules, req.Entries)
		if err != nil {
			return err
		}
		outputs = append(outputs, files...)
		expectedOutputs = expected
	} else {
		for _, module := range state.Modules {
			name := strings.ReplaceAll(module.Name, ".", "_")
			if err := add("module", module.Name, "purescript/"+name+".go", false); err != nil {
				return err
			}
			if module.HasForeign {
				if err := add("ffi", module.Name, "purescript/"+name+"_ffi.go", true); err != nil {
					return err
				}
			}
		}
	}
	for _, module := range req.Entries {
		if err := add("entry", module, module+"/main/main.go", false); err != nil {
			return err
		}
	}
	if len(req.Entries) > 0 {
		if err := add("entry", req.Entries[len(req.Entries)-1], "main/main.go", false); err != nil {
			return err
		}
	}
	if pruneMainOption(state.Spec) != "" && usesGoPackages(state.Spec) && os.Getenv("GOPURS_PRUNE_RUNTIME") != "0" {
		outputs = pruneSessionRuntime(stage, cacheDirectory(state.Spec), outputs, expectedOutputs)
	}
	publication := Request{
		Schema: Schema, Operation: "publish", Spec: state.Spec, ExpectedKey: state.Snapshot.Key,
		Outputs: outputs, checkLegacy: true, expectedOutputs: expectedOutputs,
		retireAfterCommit: usesGoPackages(state.Spec) || packPublicationEnabled(),
	}
	type stagedReadMirror struct {
		name string
		path string
		data []byte
	}
	var readMirrors []stagedReadMirror
	if req.ModuleCache {
		reused := map[string]ReusedModule{}
		if len(req.Reused) != 0 {
			prior, err := getLazyPrior(stage, state)
			if err != nil {
				return err
			}
			publication.inherited = prior.manifest
			publication.inheritedStore = &prior.store
			for _, memo := range req.Reused {
				if _, duplicate := reused[memo.Name]; duplicate {
					return fmt.Errorf("duplicate reused module: %s", memo.Name)
				}
				if _, exists := prior.modules[memo.Name]; !exists {
					return fmt.Errorf("unknown reused module: %s", memo.Name)
				}
				reused[memo.Name] = memo
			}
		}
		for _, source := range state.Modules {
			if memo, ok := reused[source.Name]; ok {
				publication.Modules = append(publication.Modules, memo.staged())
				delete(reused, source.Name)
				continue
			}
			var memo ModuleMemo
			directory := filepath.Join(stage, "modules", source.Name)
			relPrefix := "modules/" + source.Name + "/"
			data, memOK := readMemStagedFile(stage, relPrefix+"memo.json")
			if !memOK {
				var err error
				data, err = os.ReadFile(filepath.Join(directory, "memo.json"))
				if err != nil {
					return err
				}
			}
			if err := strictJSON(data, &memo); err != nil {
				return err
			}
			if memo.Name != source.Name {
				return fmt.Errorf("module memo name mismatch")
			}
			mod := StagedModule{Name: memo.Name, Prepared: memo.Prepared, OptimizerEnvironment: memo.OptimizerEnvironment,
				EmitterEnvironment: memo.EmitterEnvironment, CallerDemands: memo.CallerDemands, Metadata: memo.Metadata, FFIDigest: memo.FFIDigest}
			for i, codec := range moduleCodecs {
				fileName := fmt.Sprintf("%d.json", i)
				partData, _ := readMemStagedFile(stage, relPrefix+fileName)
				mod.Parts = append(mod.Parts, StagedArtifact{Codec: codec, Source: filepath.Join(directory, fileName), data: partData})
			}
			readsPath := filepath.Join(directory, "reads.json")
			if readsData, okR := readMemStagedFile(stage, relPrefix+"reads.json"); okR {
				mod.Reads = &StagedArtifact{Codec: moduleReadsCodec, Source: readsPath, data: readsData}
				readMirrors = append(readMirrors, stagedReadMirror{name: source.Name, path: readsPath, data: readsData})
			} else if _, err := os.Stat(readsPath); err == nil {
				mod.Reads = &StagedArtifact{Codec: moduleReadsCodec, Source: readsPath}
				readMirrors = append(readMirrors, stagedReadMirror{name: source.Name, path: readsPath})
			} else if !os.IsNotExist(err) {
				return err
			}
			capsulePath := filepath.Join(directory, "capsule.json")
			if capsuleData, okC := readMemStagedFile(stage, relPrefix+"capsule.json"); okC {
				mod.Capsule = &StagedArtifact{Codec: bindingCapsuleCodec, Source: capsulePath, data: capsuleData}
			} else if info, err := os.Lstat(capsulePath); err == nil && info.Mode().IsRegular() {
				mod.Capsule = &StagedArtifact{Codec: bindingCapsuleCodec, Source: capsulePath}
			}
			postPboPath := filepath.Join(directory, "postpbo.json")
			if postPboData, okP := readMemStagedFile(stage, relPrefix+"postpbo.json"); okP {
				mod.PostPbo = &StagedArtifact{Codec: modulePostPboCodec, Source: postPboPath, data: postPboData}
			} else if info, err := os.Lstat(postPboPath); err == nil && info.Mode().IsRegular() {
				mod.PostPbo = &StagedArtifact{Codec: modulePostPboCodec, Source: postPboPath}
			}
			if usesGoPackages(state.Spec) {
				name := strings.ReplaceAll(source.Name, ".", "_")
				mod.Sources = append(mod.Sources, StagedModuleSource{"module", filepath.Join(stage, "output", "purescript", name+".go")})
				if source.HasForeign {
					mod.Sources = append(mod.Sources, StagedModuleSource{"ffi", filepath.Join(stage, "output", "purescript", name+"_ffi.go")})
				}
			}
			publication.Modules = append(publication.Modules, mod)
		}
		if len(reused) != 0 {
			return fmt.Errorf("reused module outside current inventory")
		}
	}
	if req.Diagnostics {
		file := filepath.Join(stage, "diagnostics.json")
		if err := os.WriteFile(file, []byte(`["unit"]`), 0600); err != nil {
			return err
		}
		publication.Diagnostics = &StagedArtifact{Codec: "gopurs/diagnostics-v1", Source: file}
	}
	if obsTast, tastDirSt, hasTastDir := lookupMemStageSnap(stage); hasTastDir && len(obsTast) > 0 {
		snapCopy := state.Snapshot
		publication.observedTast = obsTast
		publication.tastDirStamp = tastDirSt
		publication.hasTastDir = true
		publication.expectedSnap = &snapCopy
	}
	response, err := execute(publication)
	if err != nil {
		return err
	}
	if response.Status != "published" {
		return fmt.Errorf("%s during publication; retry the build", response.Reason)
	}
	// Publish the flat reads-v1 diagnostic mirror only when explicitly requested;
	// normal incremental builds read exclusively from the committed manifest/owners-v2.
	if len(readMirrors) > 0 && os.Getenv("GOPURS_READS_MIRROR") == "1" {
		readsDir := filepath.Join(cacheDirectory(state.Spec), "reads-v1")
		if os.MkdirAll(readsDir, 0700) == nil {
			_ = boundedEach(len(readMirrors), func(i int) error {
				dst := filepath.Join(readsDir, readMirrors[i].name+".json")
				if readMirrors[i].data != nil {
					_ = os.WriteFile(dst, readMirrors[i].data, 0600)
				} else {
					_ = os.Remove(dst)
					_ = linkOrCopy(readMirrors[i].path, dst)
				}
				return nil
			})
		}
	}
	if usesGoPackages(state.Spec) {
		updateSourceBundlesCacheOnPublish(stage, cacheDirectory(state.Spec), state.Spec.Output)
	}
	// This is a lookup hint, not authority. A stale/corrupt recipe cannot match
	// the manifest's content key; concurrent writers can at worst cause a miss.
	data, _ := json.Marshal(recipe{Schema: Schema, Inputs: state.Spec.Inputs})
	if err := atomicWrite(filepath.Join(cacheDirectory(state.Spec), "recipe.json"), data, 0600); err != nil {
		return err
	}
	saveStatDigestCache(filepath.Join(state.Spec.Output, ".gopurs-cache"))
	result.Status = "published"
	return nil
}

type runtimeRefsDiskCache struct {
	Schema  int                              `json:"schema"`
	Entries map[string]c1c.RuntimeRefsResult `json:"entries"`
}

type prunedRuntimeDiskMeta struct {
	Key      string `json:"k"`
	KeepSimd bool   `json:"s"`
}

var (
	runtimeRefsMemMu      sync.RWMutex
	runtimeRefsMem        = map[string]c1c.RuntimeRefsResult{}
	runtimeRefsDiskLoaded = map[string]bool{}
)

func loadRuntimeRefsCache(cacheDir string) {
	if cacheDir == "" {
		return
	}
	runtimeRefsMemMu.RLock()
	loaded := runtimeRefsDiskLoaded[cacheDir]
	runtimeRefsMemMu.RUnlock()
	if loaded {
		return
	}
	raw, err := os.ReadFile(filepath.Join(cacheDir, "runtime-refs-v2.json"))
	runtimeRefsMemMu.Lock()
	defer runtimeRefsMemMu.Unlock()
	if runtimeRefsDiskLoaded[cacheDir] {
		return
	}
	runtimeRefsDiskLoaded[cacheDir] = true
	if err != nil {
		return
	}
	var disk runtimeRefsDiskCache
	if json.Unmarshal(raw, &disk) != nil || disk.Schema != 2 || disk.Entries == nil {
		return
	}
	for sha, res := range disk.Entries {
		if _, ok := runtimeRefsMem[sha]; !ok {
			runtimeRefsMem[sha] = res
		}
	}
}

func saveRuntimeRefsCache(cacheDir string, keepSHAs []string) {
	if cacheDir == "" || len(keepSHAs) == 0 {
		return
	}
	runtimeRefsMemMu.RLock()
	entries := make(map[string]c1c.RuntimeRefsResult, len(keepSHAs))
	for _, sha := range keepSHAs {
		if res, ok := runtimeRefsMem[sha]; ok {
			entries[sha] = res
		}
	}
	runtimeRefsMemMu.RUnlock()
	if len(entries) == 0 {
		return
	}
	if data, err := json.Marshal(runtimeRefsDiskCache{Schema: 2, Entries: entries}); err == nil {
		_ = os.MkdirAll(cacheDir, 0700)
		_ = atomicReplaceFileFast(filepath.Join(cacheDir, "runtime-refs-v2.json"), data, 0600)
	}
}

func pruneSessionRuntime(stage, cacheDir string, outputs []StagedOutput, expected map[string]Object) []StagedOutput {
	rtIdx := -1
	var simdPaths []string
	var scanIndices []int
	for i, out := range outputs {
		if out.Path == "gopurs_runtime/runtime.go" {
			rtIdx = i
			continue
		}
		if strings.HasPrefix(out.Path, "gopurs_runtime/") {
			if strings.HasSuffix(out.Path, ".go") {
				simdPaths = append(simdPaths, out.Source)
			}
			continue
		}
		if strings.HasSuffix(out.Path, ".go") {
			scanIndices = append(scanIndices, i)
		}
	}
	if rtIdx < 0 || len(scanIndices) == 0 {
		return outputs
	}
	rtBytes, err := os.ReadFile(outputs[rtIdx].Source)
	if err != nil || len(rtBytes) < 4096 {
		return outputs
	}
	loadRuntimeRefsCache(cacheDir)
	results := make([]c1c.RuntimeRefsResult, len(scanIndices))
	shas := make([]string, len(scanIndices))
	dirtyRefs := false
	var dirtyMu sync.Mutex
	scanErr := boundedEach(len(scanIndices), func(k int) error {
		out := outputs[scanIndices[k]]
		sha := ""
		if expected != nil {
			if obj, ok := expected[out.Path]; ok && obj.SHA256 != "" {
				sha = obj.SHA256
			}
		}
		if sha != "" {
			shas[k] = sha
			runtimeRefsMemMu.RLock()
			cached, hit := runtimeRefsMem[sha]
			runtimeRefsMemMu.RUnlock()
			if hit {
				results[k] = cached
				return nil
			}
		}
		data, err := os.ReadFile(out.Source)
		if err != nil {
			return err
		}
		if sha == "" {
			sha = digest(data)
			shas[k] = sha
			runtimeRefsMemMu.RLock()
			cached, hit := runtimeRefsMem[sha]
			runtimeRefsMemMu.RUnlock()
			if hit {
				results[k] = cached
				return nil
			}
		}
		res, err := c1c.CollectRuntimeRefs(out.Path, data)
		if err != nil {
			return err
		}
		runtimeRefsMemMu.Lock()
		if len(runtimeRefsMem) >= 4096 {
			runtimeRefsMem = map[string]c1c.RuntimeRefsResult{}
		}
		runtimeRefsMem[sha] = res
		runtimeRefsMemMu.Unlock()
		dirtyMu.Lock()
		dirtyRefs = true
		dirtyMu.Unlock()
		results[k] = res
		return nil
	})
	if scanErr != nil {
		return outputs
	}
	if dirtyRefs {
		saveRuntimeRefsCache(cacheDir, shas)
	}
	rootSet := map[string]bool{}
	methodSet := map[string]bool{}
	keepAllMethods := false
	for _, res := range results {
		if res.Unsafe {
			return outputs
		}
		if res.AllMethods {
			keepAllMethods = true
		}
		for _, sym := range res.Symbols {
			rootSet[sym] = true
		}
		if !keepAllMethods {
			for _, m := range res.Methods {
				methodSet[m] = true
			}
		}
	}
	if len(rootSet) == 0 {
		return outputs
	}
	roots := make([]string, 0, len(rootSet))
	for sym := range rootSet {
		roots = append(roots, sym)
	}
	sort.Strings(roots)
	var rootMethods []string
	if !keepAllMethods && len(methodSet) > 0 {
		rootMethods = make([]string, 0, len(methodSet))
		for m := range methodSet {
			rootMethods = append(rootMethods, m)
		}
		sort.Strings(rootMethods)
	}

	// Fast disk cache for the pruned runtime itself when (full runtime SHA, sorted roots, methods) match.
	methodTag := strings.Join(rootMethods, ",")
	if keepAllMethods {
		methodTag = "*"
	}
	pruneKey := Key("runtime-pruned-v2", digest(rtBytes), strings.Join(roots, ","), methodTag)
	prunedPath := filepath.Join(stage, "output", "gopurs_runtime", "runtime.pruned.go")
	if cacheDir != "" {
		metaPath := filepath.Join(cacheDir, "runtime-pruned-v2.json")
		goPath := filepath.Join(cacheDir, "runtime-pruned-v2.go")
		if rawMeta, err := os.ReadFile(metaPath); err == nil {
			var meta prunedRuntimeDiskMeta
			if json.Unmarshal(rawMeta, &meta) == nil && meta.Key == pruneKey {
				if cachedGo, err := os.ReadFile(goPath); err == nil && len(cachedGo) > 0 {
					if err := os.WriteFile(prunedPath, cachedGo, 0600); err == nil {
						hasGpuRootHit := false
						for _, r := range roots {
							if strings.HasPrefix(r, "GpuTry") || r == "GpuAvailable" {
								hasGpuRootHit = true
								break
							}
						}
						next := make([]StagedOutput, 0, len(outputs))
						for i, out := range outputs {
							if i == rtIdx {
								out.Source = prunedPath
								next = append(next, out)
								continue
							}
							if !meta.KeepSimd && strings.HasPrefix(out.Path, "gopurs_runtime/simd_") {
								continue
							}
							if !hasGpuRootHit && strings.HasPrefix(out.Path, "gopurs_runtime/gpu_") {
								continue
							}
							next = append(next, out)
						}
						return next
					}
				}
			}
		}
	}

	simdSources := make([][]byte, 0, len(simdPaths))
	for _, p := range simdPaths {
		if data, err := os.ReadFile(p); err == nil {
			simdSources = append(simdSources, data)
		}
	}
	pruned, err := c1c.PruneRuntime(rtBytes, simdSources, roots, rootMethods, keepAllMethods)
	if err != nil || len(pruned.Source) == 0 {
		return outputs
	}
	if err := os.WriteFile(prunedPath, pruned.Source, 0600); err != nil {
		return outputs
	}
	if cacheDir != "" {
		_ = os.MkdirAll(cacheDir, 0700)
		if rawMeta, err := json.Marshal(prunedRuntimeDiskMeta{Key: pruneKey, KeepSimd: pruned.KeepSimd}); err == nil {
			_ = atomicReplaceFileFast(filepath.Join(cacheDir, "runtime-pruned-v2.go"), pruned.Source, 0600)
			_ = atomicReplaceFileFast(filepath.Join(cacheDir, "runtime-pruned-v2.json"), rawMeta, 0600)
		}
	}
	hasGpuRoot := false
	for _, r := range roots {
		if strings.HasPrefix(r, "GpuTry") || r == "GpuAvailable" {
			hasGpuRoot = true
			break
		}
	}
	next := make([]StagedOutput, 0, len(outputs))
	for i, out := range outputs {
		if i == rtIdx {
			out.Source = prunedPath
			next = append(next, out)
			continue
		}
		if !pruned.KeepSimd && strings.HasPrefix(out.Path, "gopurs_runtime/simd_") {
			continue
		}
		if !hasGpuRoot && strings.HasPrefix(out.Path, "gopurs_runtime/gpu_") {
			continue
		}
		next = append(next, out)
	}
	return next
}

// Initial adoption proves each legacy file against the fresh generation. Files
// without this evidence require a fresh generated-output namespace, not guesses
// about ownership based on a .go suffix. Text/assets outside it remain external.
func (s store) checkLegacyOutputs(manifest Manifest) error {
	intended := map[string]Object{}
	for _, out := range manifest.Outputs {
		intended[out.Path] = out.Object
	}
	entries, err := os.ReadDir(s.root)
	if err != nil {
		return err
	}
	dirs := []string{"purescript", "gopurs_runtime", "main"}
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") && entry.Name() != "purescript" && entry.Name() != "gopurs_runtime" && entry.Name() != "main" {
			dirs = append(dirs, filepath.Join(entry.Name(), "main"))
		}
	}
	for _, dir := range dirs {
		files, err := os.ReadDir(filepath.Join(s.root, dir))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		for _, file := range files {
			if !strings.HasSuffix(file.Name(), ".go") && !strings.HasSuffix(file.Name(), ".s") {
				continue
			}
			rel := filepath.ToSlash(filepath.Join(dir, file.Name()))
			obj, ok := intended[rel]
			if !ok || !fileMatches(filepath.Join(s.root, rel), obj) {
				return fmt.Errorf("legacy output has no verified ownership: %s; use an output directory containing only frontend artifacts for the first cached build", rel)
			}
		}
	}
	return nil
}
