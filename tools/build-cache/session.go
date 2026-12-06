package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"

	"gopurs/c1c"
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
		roots = append(roots, filepath.Join(r.workspace, ffiDir))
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
	for _, root := range roots {
		for _, candidate := range []string{
			filepath.Join(root, "src", filepath.FromSlash(strings.ReplaceAll(module.Name, ".", "/"))) + ".go",
			filepath.Join(root, "src", module.Name) + ".go", filepath.Join(root, module.Name) + ".go",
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
	runtimeRefsMemMu     sync.RWMutex
	runtimeRefsMem       = map[string]c1c.RuntimeRefsResult{}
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
