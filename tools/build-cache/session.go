package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

type SourceModule struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	HasForeign bool   `json:"hasForeign"`
}

type frozenSourceHash struct {
	Name string `json:"name"`
	Hash string `json:"hash"`
}

type memoryTastManifestEntry struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Digest string `json:"digest"`
}

type cachedMemTastManifest struct {
	entries []memoryTastManifestEntry
	digest  string
}

var memTastManifestCache = struct {
	mu      sync.RWMutex
	entries map[string]cachedMemTastManifest
}{
	entries: map[string]cachedMemTastManifest{},
}

func readMemoryTastManifest(path string) ([]memoryTastManifestEntry, string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	rawSHA := digest(data)
	memTastManifestCache.mu.RLock()
	cached, ok := memTastManifestCache.entries[rawSHA]
	memTastManifestCache.mu.RUnlock()
	if ok {
		return cached.entries, cached.digest, nil
	}
	var entries []memoryTastManifestEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, "", fmt.Errorf("invalid memory TAST manifest %s: %w", path, err)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	parts := make([]string, 0, 3*len(entries))
	for _, e := range entries {
		if !validModule(e.Name) || e.Digest == "" {
			return nil, "", fmt.Errorf("invalid memory TAST entry: %s", e.Name)
		}
		parts = append(parts, e.Name, e.Path, e.Digest)
	}
	d := Key("tast", parts...)
	memTastManifestCache.mu.Lock()
	if len(memTastManifestCache.entries) > 16 {
		memTastManifestCache.entries = map[string]cachedMemTastManifest{}
	}
	memTastManifestCache.entries[rawSHA] = cachedMemTastManifest{entries: entries, digest: d}
	memTastManifestCache.mu.Unlock()
	return entries, d, nil
}

type FrozenFFI struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	File   string `json:"file"`
	Found  bool   `json:"found"`
	Digest string `json:"digest"`
}

type SessionRequest struct {
	Operation   string         `json:"operation"`
	OutputDir   string         `json:"outputDir,omitempty"`
	Options     []Setting      `json:"options"`
	Force       bool           `json:"force"`
	Stage       string         `json:"stage"`
	Modules     []SourceModule `json:"modules"`
	Entries     []string       `json:"entries"`
	Diagnostics bool           `json:"diagnostics"`
	ModuleCache bool           `json:"moduleCache"`
	Owners      []string       `json:"owners,omitempty"`
	All         bool           `json:"all,omitempty"`
	Parts       []string       `json:"parts,omitempty"`
	Reused      []ReusedModule `json:"reused,omitempty"`
}

type SessionResponse struct {
	Status         string       `json:"status"`
	Reason         string       `json:"reason"`
	Root           string       `json:"root"`
	CacheRoot      string       `json:"cacheRoot"`
	Stage          string       `json:"stage"`
	Input          string       `json:"input"`
	InputLayout    string       `json:"inputLayout"`
	Output         string       `json:"output"`
	Count          int          `json:"count"`
	Context        string       `json:"context"`
	SameTAST       bool         `json:"sameTast"`
	FFI            []FrozenFFI  `json:"ffi"`
	PackageRequest string       `json:"packageRequest"`
	PackageResult  string       `json:"packageResult"`
	Contributions  []FrozenPart `json:"contributions,omitempty"`
	Capsule        *string      `json:"capsule"`
}

type buildSession struct {
	Spec     Spec           `json:"spec"`
	Snapshot Snapshot       `json:"snapshot"`
	Count    int            `json:"count"`
	Modules  []SourceModule `json:"modules"`
	Planned  bool           `json:"planned"`
}

type recipe struct {
	Schema int     `json:"schema"`
	Inputs []Input `json:"inputs"`
}

// Record root-field shapes without decoding or copying their full payloads.
// json.Unmarshal still validates the complete JSON before calling this method.
type tastArray bool

func (array *tastArray) UnmarshalJSON(data []byte) error {
	*array = len(data) > 0 && data[0] == '['
	return nil
}

func validateTypedModule(module, path string, data []byte) error {
	return validateTypedModuleWithDigest(module, path, digest(data), "", data)
}

func validateTypedModuleWithDigest(module, path, sha, cacheDir string, data []byte) error {
	hdr, _, err := parseTastHeader(sha, data, cacheDir)
	if err != nil {
		return fmt.Errorf("invalid CoreFn JSON in module %s (%s): %w", module, path, err)
	}
	if !hdr.ValidTast {
		return fmt.Errorf("module %s (%s) requires TAST metadata arrays typeTable, dataDecls and classDecls. Omit --from-corefn to compile directly with gopurs' embedded mu frontend, or use the typed PureScript fork and rebuild from clean frontend output, preserving go.mod/go.sum (check purs on PATH, including npm's node_modules/.bin)", module, path)
	}
	return nil
}

// SessionExchange is the driver's producer protocol. Storage v1 remains usable
// independently. No PureScript runtime representation crosses this boundary.
func SessionExchange(request string) string {
	return SessionExchangeOnMiss(request, nil)
}

// A callback is optional and belongs only to this request. It may schedule a
// private preload, but cannot authorize any reuse or publish a session.
func SessionExchangeOnMiss(request string, onMiss func(string)) string {
	response := SessionResponse{Status: "error", FFI: []FrozenFFI{}}
	var req SessionRequest
	if err := strictJSON([]byte(request), &req); err != nil {
		response.Reason = err.Error()
	} else if err := sessionOperationOnMiss(req, &response, onMiss); err != nil {
		response.Status, response.Reason = "error", err.Error()
	}
	data, _ := json.Marshal(response)
	return string(data)
}

func sessionOperation(req SessionRequest, result *SessionResponse) error {
	return sessionOperationOnMiss(req, result, nil)
}

func sessionOperationOnMiss(req SessionRequest, result *SessionResponse, onMiss func(string)) error {
	workspace, err := os.Getwd()
	if err != nil {
		return err
	}
	workspace, err = filepath.EvalSymlinks(workspace)
	if err != nil {
		return err
	}
	rawOutput := req.OutputDir
	if rawOutput == "" {
		rawOutput = "output"
	}
	outputPath := rawOutput
	if !filepath.IsAbs(outputPath) {
		outputPath = filepath.Join(workspace, outputPath)
	}
	if req.Operation == "begin" && isMemoryTastOptions(req.Options) {
		_ = os.MkdirAll(outputPath, 0755)
	}
	output, err := filepath.EvalSymlinks(outputPath)
	if err != nil {
		return err
	}
	result.Root = output
	if req.Operation == "begin" {
		compiler, err := CompilerInputs()
		if err != nil {
			return err
		}
		tastInputPath := output
		if isMemoryTastOptions(req.Options) {
			tastInputPath = filepath.Join(output, ".mu-cache", "tast-manifest.json")
		}
		spec := Spec{Workspace: workspace, Output: output, Compiler: compiler, Options: req.Options,
			Inputs: []Input{{Name: "tast", Kind: "tast", Path: tastInputPath}}}
		if usesGoPackages(spec) {
			if err := (store{root: output}).ensureGoMod(); err != nil {
				return err
			}
			if err := packageToolchain(&spec); err != nil {
				return err
			}
		}
		return beginSessionOnMiss(spec, req.Force, result, onMiss)
	}
	stage := filepath.Clean(req.Stage)
	if filepath.Dir(stage) != filepath.Join(output, ".gopurs-cache", "stages") || !strings.HasPrefix(filepath.Base(stage), "build-") {
		return fmt.Errorf("invalid build staging directory")
	}
	// Native materialization is frequent (one small contribution per owner).
	// Its immutable inputs are already bound to this stage; avoid reparsing the
	// complete source/FFI inventory for every single part. Helper processes have
	// no cached state and use the ordinary checked protocol below.
	if req.Operation == "materialize" || req.Operation == "read-parts" || req.Operation == "read-capsule" {
		lazyPriors.Lock()
		prior := lazyPriors.values[stage]
		lazyPriors.Unlock()
		if prior != nil {
			state := prior.state
			if state.Spec.Workspace != workspace || state.Spec.Output != output || prior.manifest.Snapshot.Workspace != workspace || prior.manifest.Snapshot.Output != output {
				return fmt.Errorf("build workspace changed")
			}
			result.Stage, result.Input, result.Output, result.Count = stage, filepath.Join(stage, "input"), filepath.Join(stage, "output"), state.Count
			result.CacheRoot = cacheDirectory(state.Spec)
			result.InputLayout = inputLayout(state.Spec)
			if req.Operation == "read-parts" {
				return readSessionParts(stage, state, req, result)
			}
			if req.Operation == "read-capsule" {
				return readSessionCapsule(stage, state, req, result)
			}
			if err := materializePrior(stage, state, req.Owners, req.Parts); err != nil {
				return err
			}
			result.Status = "ready"
			return nil
		}
	}
	data, err := os.ReadFile(filepath.Join(stage, "session.json"))
	if err != nil {
		return err
	}
	var state buildSession
	if err := strictJSON(data, &state); err != nil {
		return err
	}
	if state.Spec.Workspace != workspace || state.Spec.Output != output {
		return fmt.Errorf("build workspace changed")
	}
	result.Stage, result.Input, result.Output, result.Count = stage, filepath.Join(stage, "input"), filepath.Join(stage, "output"), state.Count
	result.CacheRoot = cacheDirectory(state.Spec)
	result.InputLayout = inputLayout(state.Spec)
	switch req.Operation {
	case "plan":
		return planSession(stage, &state, req.Modules, result)
	case "materialize":
		if err := materializePrior(stage, state, req.Owners, req.Parts); err != nil {
			return err
		}
		result.Status = "ready"
		return nil
	case "read-parts":
		return readSessionParts(stage, state, req, result)
	case "read-capsule":
		return readSessionCapsule(stage, state, req, result)
	case "materialize-input":
		if err := materializeInputs(stage, state, req.Owners, req.All); err != nil {
			return err
		}
		result.Status = "ready"
		return nil
	case "packages":
		return preparePackageSessionWithForce(stage, &state, req.Entries, req.Force, result)
	case "validate-ffi":
		if err := validateSessionFFI(stage, state, req.Entries); err != nil {
			return err
		}
		result.Status = "ready"
		return nil
	case "publish":
		return publishSession(stage, state, req, result)
	case "abort":
		forgetLazyPrior(stage)
		pinnedCacheDir, pinnedPackPaths := takePinnedPacks(stage)
		type pinnedSnap struct {
			path  string
			sha   string
			stamp fileStatStamp
		}
		var pinnedBefore []pinnedSnap
		if len(pinnedPackPaths) > 0 && os.Getenv("GOPURS_KEEP_STAGE") != "1" {
			for _, p := range pinnedPackPaths {
				if info, err := os.Lstat(p); err == nil {
					if sha, st, hit := lookupStatDigest(p, info); hit {
						pinnedBefore = append(pinnedBefore, pinnedSnap{path: p, sha: sha, stamp: st})
					}
				}
			}
		}
		forgetMemStage(stage)
		if os.Getenv("GOPURS_KEEP_STAGE") == "1" {
			result.Status = "kept"
			return nil
		}
		result.Status = "closed"
		err := removeAllParallel(stage)
		if len(pinnedBefore) > 0 {
			for _, ps := range pinnedBefore {
				if info, errA := os.Lstat(ps.path); errA == nil {
					if stA, okA := fileStampFromInfo(info); okA &&
						stA.Dev == ps.stamp.Dev &&
						stA.Ino == ps.stamp.Ino &&
						stA.Size == ps.stamp.Size &&
						stA.MtimeNs == ps.stamp.MtimeNs {
						storeStatDigest(ps.path, stA, ps.sha, pinnedCacheDir)
					}
				}
			}
			saveStatDigestCache(pinnedCacheDir)
		}
		return err
	default:
		return fmt.Errorf("unknown driver cache operation")
	}
}

func removeAllParallel(root string) error {
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return os.RemoveAll(root)
	}
	var targets []string
	for _, entry := range entries {
		child := filepath.Join(root, entry.Name())
		if entry.IsDir() {
			switch entry.Name() {
			case "prior":
				sub, subErr := os.ReadDir(child)
				if subErr == nil && len(sub) > 0 {
					for _, s := range sub {
						sPath := filepath.Join(child, s.Name())
						if s.IsDir() && s.Name() == "objects-cache" {
							for _, leaf := range []string{"objects", "packs"} {
								leafDir := filepath.Join(sPath, leaf)
								if leafEntries, lErr := os.ReadDir(leafDir); lErr == nil && len(leafEntries) > 0 {
									for _, le := range leafEntries {
										targets = append(targets, filepath.Join(leafDir, le.Name()))
									}
									continue
								}
								targets = append(targets, leafDir)
							}
							continue
						}
						targets = append(targets, sPath)
					}
					continue
				}
			case "modules", "workspace", "packages", "output", "input", "ffi":
				sub, subErr := os.ReadDir(child)
				if subErr == nil && len(sub) > 0 {
					for _, s := range sub {
						sPath := filepath.Join(child, s.Name())
						if (entry.Name() == "output" && s.IsDir() && s.Name() == "purescript") || (entry.Name() == "packages" && s.IsDir()) {
							if leaves, lErr := os.ReadDir(sPath); lErr == nil && len(leaves) > 0 {
								for _, leaf := range leaves {
									targets = append(targets, filepath.Join(sPath, leaf.Name()))
								}
								continue
							}
						}
						targets = append(targets, sPath)
					}
					continue
				}
			}
		}
		targets = append(targets, child)
	}
	if len(targets) > 1 {
		// Cap cleanup concurrency so stage teardown overlapping with `go build`
		// does not saturate APFS metadata locks and stall Go compilation startup.
		workers := 4
		if len(targets) < workers {
			workers = len(targets)
		}
		var wg sync.WaitGroup
		for w := 0; w < workers; w++ {
			wg.Add(1)
			go func(start int) {
				defer wg.Done()
				for i := start; i < len(targets); i += workers {
					_ = os.RemoveAll(targets[i])
				}
			}(w)
		}
		wg.Wait()
	}
	return os.RemoveAll(root)
}

func readSessionParts(stage string, state buildSession, req SessionRequest, result *SessionResponse) error {
	parts, err := readPriorParts(stage, state, req.Owners, req.Parts)
	if err != nil {
		return err
	}
	result.Contributions, result.Status = parts, "ready"
	return nil
}

func beginSession(spec Spec, force bool, result *SessionResponse) error {
	return beginSessionOnMiss(spec, force, result, nil)
}

func beginSessionOnMiss(spec Spec, force bool, result *SessionResponse, onMiss func(string)) error {
	result.CacheRoot = cacheDirectory(spec)
	result.InputLayout = inputLayout(spec)
	result.SameTAST = false
	baseInputs := spec.Inputs
	result.Reason = "recipe-absent"
	var saved recipe
	var observed *Snapshot
	var lookupObsTast map[string]tastObservedModule
	var lookupTastDirStamp fileStatStamp
	var lookupHasTastDir bool
	data, err := os.ReadFile(filepath.Join(cacheDirectory(spec), "recipe.json"))
	if err == nil && strictJSON(data, &saved) == nil && saved.Schema == Schema {
		spec.Inputs = saved.Inputs
		lookup, lookupErr := execute(Request{Schema: Schema, Operation: "lookup", Spec: spec})
		if lookupErr == nil {
			observed = lookup.Snapshot
			lookupObsTast = lookup.observedTast
			lookupTastDirStamp = lookup.tastDirStamp
			lookupHasTastDir = lookup.hasTastDir
			if lookup.Status == "hit" && !force && lookup.Manifest.Diagnostics == nil {
				result.Status, result.Reason = "hit", ""
				return nil
			}
			result.Reason = lookup.Reason
			if lookup.Manifest != nil && lookup.Manifest.Diagnostics != nil {
				result.Reason = "diagnostics-require-build"
			}
		} else {
			result.Reason = "recipe-unusable"
		}
	} else if err == nil {
		result.Reason = "recipe-corrupt"
	}
	// The lookup has released its lock and ruled out an early hit. This seed
	// is speculative: the consumer must still validate the frozen prior proof.
	if !force && onMiss != nil && observed != nil {
		if context, contextErr := moduleContext(spec, *observed); contextErr == nil {
			seed, seedErr := json.Marshal(struct {
				Root      string `json:"root"`
				CacheRoot string `json:"cacheRoot"`
				Context   string `json:"context"`
			}{spec.Output, cacheDirectory(spec), context})
			if seedErr == nil {
				func() {
					// An unavailable optional preload must not introduce a build failure.
					defer func() { _ = recover() }()
					onMiss(string(seed))
				}()
			}
		}
	}
	if force {
		result.Reason = "forced"
	}
	spec.Inputs = baseInputs
	tastCacheDir := filepath.Join(spec.Output, ".gopurs-cache")
	memTastMode := isMemoryTastOptions(spec.Options)
	prune := pruneMainOption(spec)
	if memTastMode {
		prune = ""
	}
	var observedTast map[string]tastObservedModule
	initial, available := baseSnapshot(spec, observed)
	if !available && prune != "" {
		observedTast, err = reachableTastModulesObserved(spec.Workspace, spec.Output, spec.Output, prune, ffiDirOption(spec), tastCacheDir, true)
		if err != nil {
			return err
		}
		if observedTast != nil {
			if entriesForInit, rdErr := os.ReadDir(spec.Output); rdErr == nil {
				parts := make([]string, 0, 3*len(observedTast))
				for _, entry := range entriesForInit {
					if obs, ok := observedTast[entry.Name()]; ok {
						parts = append(parts, obs.Name, obs.Resolved, obs.Digest)
					}
				}
				tastFP := Fingerprint{
					Name: "tast", Kind: "tast",
					Path: absolute(spec.Workspace, spec.Output), Resolved: spec.Output,
					State: "directory", Digest: Key("tast", parts...),
				}
				baseObserver := fingerprintsFor(prune, ffiDirOption(spec))
				snap, snapErr := snapshotWithFingerprints(spec, func(root string, inputs []Input) ([]Fingerprint, error) {
					if len(inputs) == 1 && inputs[0].Name == "tast" && inputs[0].Kind == "tast" && absolute(root, inputs[0].Path) == spec.Output {
						return []Fingerprint{tastFP}, nil
					}
					return baseObserver(root, inputs)
				})
				if snapErr == nil {
					initial, available = snap, true
				}
			}
		}
	}
	if !available {
		response, err := execute(Request{Schema: Schema, Operation: "snapshot", Spec: spec})
		if err != nil {
			return err
		}
		initial = *response.Snapshot
	}
	context, err := moduleContext(spec, initial)
	if err != nil {
		return err
	}
	result.Context = context
	if err := prepareCacheDirectories(spec); err != nil {
		return err
	}
	parent := filepath.Join(spec.Output, ".gopurs-cache", "stages")
	if err := privateDirectory(parent); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, "build-")
	if err != nil {
		return err
	}
	complete := false
	defer func() {
		if !complete {
			forgetMemStage(stage)
			os.RemoveAll(stage)
		}
	}()
	input, output := filepath.Join(stage, "input"), filepath.Join(stage, "output")
	for _, dir := range []string{input, output, filepath.Join(stage, "ffi"), filepath.Join(stage, "modules"), filepath.Join(stage, "prior")} {
		if err := os.Mkdir(dir, 0700); err != nil {
			return err
		}
	}
	if memTastMode {
		memEntries, memDigest, memErr := readMemoryTastManifest(spec.Inputs[0].Path)
		if memErr != nil {
			return memErr
		}
		if memDigest != initial.Inputs[0].Digest {
			return fmt.Errorf("TAST changed while freezing inputs; retry the build")
		}
		sourceHashes := make([]frozenSourceHash, len(memEntries))
		for i, e := range memEntries {
			sourceHashes[i] = frozenSourceHash{Name: e.Name, Hash: e.Digest}
		}
		count := len(sourceHashes)
		check, err := verifySnapshotUnchanged(spec, initial, nil, fileStatStamp{}, false)
		if err != nil {
			return err
		}
		if check.Key != initial.Key {
			return fmt.Errorf("inputs changed while freezing TAST; retry the build")
		}
		hashes, err := json.Marshal(sourceHashes)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(stage, "source-hashes.json"), hashes, 0400); err != nil {
			return err
		}
		state := buildSession{Spec: spec, Snapshot: check, Count: count}
		if err := freezeModuleCache(stage, state, force, result); err != nil {
			return err
		}
		if err := saveSession(stage, state); err != nil {
			return err
		}
		result.Status, result.Stage, result.Input, result.Output, result.Count = "miss", stage, input, output, count
		complete = true
		return nil
	}
	// Freeze the actual bytes later decoded by PBO, not just their before/after
	// hashes. An edit-and-revert during optimization cannot poison this build.
	entries, err := os.ReadDir(spec.Output)
	if err != nil {
		return err
	}
	var sharedInputs *sharedInputStore
	if packedInputs(spec) {
		sharedInputs = loadSharedInputStore(tastCacheDir)
	}
	if prune != "" {
		if observedTast == nil && sharedInputs != nil && lookupObsTast != nil {
			observedTast = lookupObsTast
		}
		if observedTast == nil {
			observedTast, err = reachableTastModulesObserved(spec.Workspace, spec.Output, spec.Output, prune, ffiDirOption(spec), tastCacheDir, sharedInputs == nil)
			if err != nil {
				return err
			}
		}
	} else {
		loadTastHeaderCache(tastCacheDir)
		loadStatDigestCache(tastCacheDir)
	}
	moduleParts := make([][]string, len(entries))
	moduleHashes := make([]frozenSourceHash, len(entries))
	moduleInputs := make([]frozenInput, len(entries))
	moduleRawBytes := make([][]byte, len(entries))
	checkTypedInput := false
	for _, option := range spec.Options {
		if option.Name == "input-format" && option.Value == "tast-v1" {
			checkTypedInput = true
		}
	}
	var inputPack *inputPackWriter
	if packedInputs(spec) {
		inputPack, err = newInputPackWriter(stage)
		if err != nil {
			return err
		}
		defer inputPack.file.Close()
	}
	if err := boundedEach(len(entries), func(i int) error {
		entry := entries[i]
		var f Fingerprint
		var bytes []byte
		if observedTast != nil {
			obs, ok := observedTast[entry.Name()]
			if !ok {
				return nil
			}
			f = Fingerprint{Name: obs.Name, Kind: "file", Path: filepath.Join(spec.Output, obs.Name, "corefn.json"), Resolved: obs.Resolved, State: "file", Digest: obs.Digest}
			bytes = obs.Bytes
			if inputPack != nil && sharedInputs != nil && (!checkTypedInput || (obs.HasHeader && obs.ValidTast)) {
				if se, hit := sharedInputs.Entries[obs.Digest]; hit && se.Bytes >= 0 && se.Offset >= 0 && se.Offset+se.Bytes <= sharedInputs.Size {
					if !validModule(f.Name) {
						return fmt.Errorf("invalid frozen input module: %s", f.Name)
					}
					moduleParts[i] = []string{f.Name, f.Resolved, f.Digest}
					moduleHashes[i] = frozenSourceHash{Name: entry.Name(), Hash: f.Digest}
					moduleInputs[i] = frozenInput{Name: f.Name, Resolved: f.Resolved, Object: Object{f.Digest, se.Bytes}, Offset: se.Offset, Store: "shared"}
					return nil
				}
			}
			if bytes == nil {
				bytes, err = os.ReadFile(f.Path)
				if err != nil {
					return err
				}
				actual := digest(bytes)
				f.Digest = actual
				if checkTypedInput && (!obs.HasHeader || !obs.ValidTast || actual != obs.Digest) {
					if err := validateTypedModuleWithDigest(obs.Name, f.Resolved, actual, tastCacheDir, bytes); err != nil {
						return err
					}
				}
			} else if checkTypedInput {
				if !obs.HasHeader || !obs.ValidTast {
					if err := validateTypedModuleWithDigest(obs.Name, f.Resolved, obs.Digest, tastCacheDir, bytes); err != nil {
						return err
					}
				}
			}
		} else {
			resolved, info, ok, err := resolveChildCorefn(spec.Output, spec.Output, entry.Name())
			if err != nil {
				return err
			}
			if !ok {
				return nil
			}
			corefnPath := filepath.Join(spec.Output, entry.Name(), "corefn.json")
			if inputPack != nil && sharedInputs != nil {
				if sha, _, statHit := lookupStatDigest(corefnPath, info); statHit {
					headerOK := !checkTypedInput
					if !headerOK {
						if hdr, okH := lookupTastHeader(sha); okH && hdr.ValidTast {
							headerOK = true
						}
					}
					if headerOK {
						if se, hit := sharedInputs.Entries[sha]; hit && se.Bytes >= 0 && se.Offset >= 0 && se.Offset+se.Bytes <= sharedInputs.Size {
							if !validModule(entry.Name()) {
								return fmt.Errorf("invalid frozen input module: %s", entry.Name())
							}
							moduleParts[i] = []string{entry.Name(), resolved, sha}
							moduleHashes[i] = frozenSourceHash{Name: entry.Name(), Hash: sha}
							moduleInputs[i] = frozenInput{Name: entry.Name(), Resolved: resolved, Object: Object{sha, se.Bytes}, Offset: se.Offset, Store: "shared"}
							return nil
						}
					}
				}
			}
			bytes, err = os.ReadFile(corefnPath)
			if err != nil {
				return err
			}
			sha := digest(bytes)
			if stamp, okStamp := fileStampFromInfo(info); okStamp {
				storeStatDigest(corefnPath, stamp, sha, tastCacheDir)
			}
			f = Fingerprint{Name: entry.Name(), Kind: "file", Path: corefnPath, Resolved: resolved, State: "file", Digest: sha}
			if checkTypedInput {
				if err := validateTypedModuleWithDigest(entry.Name(), f.Resolved, sha, tastCacheDir, bytes); err != nil {
					return err
				}
			}
		}
		moduleParts[i] = []string{f.Name, f.Resolved, f.Digest}
		moduleHashes[i] = frozenSourceHash{Name: entry.Name(), Hash: f.Digest}
		if inputPack != nil {
			moduleRawBytes[i] = bytes
			var packErr error
			moduleInputs[i], packErr = inputPack.append(f, bytes)
			return packErr
		}
		destination := filepath.Join(input, entry.Name())
		if err := os.Mkdir(destination, 0700); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(destination, "corefn.json"), bytes, 0400); err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	// Joining before validation and cleanup keeps the frozen generation private,
	// including on error. Its hash inventory retains the original module order.
	parts := []string{}
	sourceHashes := []frozenSourceHash{}
	frozenInputs := []frozenInput{}
	memByName := map[string][]byte{}
	keepSHAs := make([]string, 0, len(entries))
	for i, part := range moduleParts {
		if len(part) != 0 {
			parts = append(parts, part...)
			sourceHashes = append(sourceHashes, moduleHashes[i])
			keepSHAs = append(keepSHAs, moduleHashes[i].Hash)
			if inputPack != nil {
				frozenInputs = append(frozenInputs, moduleInputs[i])
				if moduleRawBytes[i] != nil {
					memByName[moduleHashes[i].Name] = moduleRawBytes[i]
				}
			}
		}
	}
	saveTastHeaderCache(tastCacheDir, keepSHAs)
	saveStatDigestCache(tastCacheDir)
	count := len(sourceHashes)
	if Key("tast", parts...) != initial.Inputs[0].Digest {
		return fmt.Errorf("TAST changed while freezing inputs; retry the build")
	}
	if inputPack != nil {
		if err := inputPack.finish(stage, frozenInputs); err != nil {
			return err
		}
		if sharedInputs == nil && inputPack.bytes > 0 {
			publishSharedInputStore(tastCacheDir, stage, inputPack.bytes, frozenInputs)
		}
		registerMemFrozenInputs(stage, spec.Output, frozenInputs, memByName)
	}
	check, err := verifySnapshotUnchanged(spec, initial, observedTast, lookupTastDirStamp, lookupHasTastDir)
	if err != nil {
		return err
	}
	if check.Key != initial.Key {
		return fmt.Errorf("inputs changed while freezing TAST; retry the build")
	}
	if len(observedTast) > 0 {
		dirSt, hasDir := lookupTastDirStamp, lookupHasTastDir
		if !hasDir {
			if info, sErr := os.Lstat(spec.Output); sErr == nil && info.IsDir() {
				dirSt, hasDir = fileStampFromInfo(info)
			}
		}
		if hasDir {
			registerMemStageSnap(stage, observedTast, dirSt)
		}
	}
	// These hashes describe the exact private bytes consumed by preparation.
	// Keeping them with the frozen input avoids reading every corefn twice.
	hashes, err := json.Marshal(sourceHashes)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(stage, "source-hashes.json"), hashes, 0400); err != nil {
		return err
	}
	state := buildSession{Spec: spec, Snapshot: check, Count: count}
	if err := freezeModuleCache(stage, state, force, result); err != nil {
		return err
	}
	if err := saveSession(stage, state); err != nil {
		return err
	}
	result.Status, result.Stage, result.Input, result.Output, result.Count = "miss", stage, input, output, count
	complete = true
	return nil
}
