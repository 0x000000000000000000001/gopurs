package main

import (
	"encoding/json"
	"fmt"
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

type FrozenFFI struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	File   string `json:"file"`
	Found  bool   `json:"found"`
	Digest string `json:"digest"`
}

type SessionRequest struct {
	Operation   string         `json:"operation"`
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
		return fmt.Errorf("module %s (%s) requires TAST metadata arrays typeTable, dataDecls and classDecls. Use the typed PureScript fork and rebuild from clean frontend output, preserving go.mod/go.sum. Check purs on PATH, including npm's node_modules/.bin", module, path)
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
	output, err := filepath.EvalSymlinks(filepath.Join(workspace, "output"))
	if err != nil {
		return err
	}
	result.Root = output
	if req.Operation == "begin" {
		compiler, err := CompilerInputs()
		if err != nil {
			return err
		}
		spec := Spec{Workspace: workspace, Output: output, Compiler: compiler, Options: req.Options,
			Inputs: []Input{{Name: "tast", Kind: "tast", Path: output}}}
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
		if os.Getenv("GOPURS_KEEP_STAGE") == "1" {
			result.Status = "kept"
			return nil
		}
		result.Status = "closed"
		return removeAllParallel(stage)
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
			case "modules", "workspace", "packages", "output", "input":
				sub, subErr := os.ReadDir(child)
				if subErr == nil && len(sub) > 0 {
					for _, s := range sub {
						sPath := filepath.Join(child, s.Name())
						if entry.Name() == "output" && s.IsDir() && s.Name() == "purescript" {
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
		_ = boundedEach(len(targets), func(i int) error {
			return os.RemoveAll(targets[i])
		})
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
	data, err := os.ReadFile(filepath.Join(cacheDirectory(spec), "recipe.json"))
	if err == nil && strictJSON(data, &saved) == nil && saved.Schema == Schema {
		spec.Inputs = saved.Inputs
		lookup, lookupErr := execute(Request{Schema: Schema, Operation: "lookup", Spec: spec})
		if lookupErr == nil {
			observed = lookup.Snapshot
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
	initial, available := baseSnapshot(spec, observed)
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
			os.RemoveAll(stage)
		}
	}()
	input, output := filepath.Join(stage, "input"), filepath.Join(stage, "output")
	for _, dir := range []string{input, output, filepath.Join(stage, "ffi"), filepath.Join(stage, "modules"), filepath.Join(stage, "prior")} {
		if err := os.Mkdir(dir, 0700); err != nil {
			return err
		}
	}
	// Freeze the actual bytes later decoded by PBO, not just their before/after
	// hashes. An edit-and-revert during optimization cannot poison this build.
	entries, err := os.ReadDir(spec.Output)
	if err != nil {
		return err
	}
	tastCacheDir := filepath.Join(spec.Output, ".gopurs-cache")
	var observedTast map[string]tastObservedModule
	if prune := pruneMainOption(spec); prune != "" {
		observedTast, err = reachableTastModulesObserved(spec.Workspace, spec.Output, spec.Output, prune, ffiDirOption(spec), tastCacheDir, true)
		if err != nil {
			return err
		}
	} else {
		loadTastHeaderCache(tastCacheDir)
	}
	moduleParts := make([][]string, len(entries))
	moduleHashes := make([]frozenSourceHash, len(entries))
	moduleInputs := make([]frozenInput, len(entries))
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
			if checkTypedInput {
				if !obs.HasHeader || !obs.ValidTast {
					if err := validateTypedModuleWithDigest(obs.Name, f.Resolved, obs.Digest, tastCacheDir, bytes); err != nil {
						return err
					}
				}
			}
		} else {
			resolved, _, ok, err := resolveChildCorefn(spec.Output, spec.Output, entry.Name())
			if err != nil {
				return err
			}
			if !ok {
				return nil
			}
			corefnPath := filepath.Join(spec.Output, entry.Name(), "corefn.json")
			bytes, err = os.ReadFile(corefnPath)
			if err != nil {
				return err
			}
			sha := digest(bytes)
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
	keepSHAs := make([]string, 0, len(entries))
	for i, part := range moduleParts {
		if len(part) != 0 {
			parts = append(parts, part...)
			sourceHashes = append(sourceHashes, moduleHashes[i])
			keepSHAs = append(keepSHAs, moduleHashes[i].Hash)
			if inputPack != nil {
				frozenInputs = append(frozenInputs, moduleInputs[i])
			}
		}
	}
	saveTastHeaderCache(tastCacheDir, keepSHAs)
	count := len(sourceHashes)
	if Key("tast", parts...) != initial.Inputs[0].Digest {
		return fmt.Errorf("TAST changed while freezing inputs; retry the build")
	}
	if inputPack != nil {
		if err := inputPack.finish(stage, frozenInputs); err != nil {
			return err
		}
	}
	check, err := snapshot(spec)
	if err != nil {
		return err
	}
	if check.Key != initial.Key {
		return fmt.Errorf("inputs changed while freezing TAST; retry the build")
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
	workspace string
	observed  map[string]observation
	roots     []string
}

func (r *ffiResolver) observe(kind, path string) (observation, error) {
	path = absolute(r.workspace, path)
	name := kind + "/" + path
	if saved, ok := r.observed[name]; ok {
		return saved, nil
	}
	input := Input{Name: name, Kind: kind, Path: path}
	f, bytes, entries, err := readObservation(r.workspace, input)
	if err != nil {
		return observation{}, err
	}
	value := observation{input, f, bytes, entries}
	r.observed[name] = value
	return value, nil
}

// This resolver is used by both compiler hosts. Its trace includes unsuccessful
// candidates, skipped paths and every directory used to choose search roots.
func (r *ffiResolver) searchRoots(ffiDir string) ([]string, error) {
	if r.roots != nil {
		return r.roots, nil
	}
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
	r.roots = roots
	return roots, nil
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
	resolver := ffiResolver{workspace: state.Spec.Workspace, observed: map[string]observation{}}
	ffiDir := ""
	for _, option := range state.Spec.Options {
		if option.Name == "ffi" {
			ffiDir = option.Value
		}
	}
	seen := map[string]bool{}
	for i, module := range modules {
		if !validModule(module.Name) || seen[module.Name] {
			return fmt.Errorf("invalid/duplicate module: %s", module.Name)
		}
		seen[module.Name] = true
		if !module.HasForeign {
			continue
		}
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
		result.FFI = append(result.FFI, ffi)
	}
	expected := append([]Fingerprint{}, state.Snapshot.Inputs...)
	for _, value := range resolver.observed {
		state.Spec.Inputs = append(state.Spec.Inputs, value.input)
		expected = append(expected, value.fingerprint)
	}
	sort.Slice(expected, func(i, j int) bool { return expected[i].Name < expected[j].Name })
	current, err := snapshot(state.Spec)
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

var (
	ffiSummaryMemMu sync.RWMutex
	ffiSummaryMem   = map[string]*c1c.FileFFISummary{}
)

func loadOrComputeFFISummary(stage string, state buildSession, cacheDir string, file packageSource) (*c1c.FileFFISummary, error) {
	cacheKey := digest([]byte("ffi-reach-v1\x00" + file.Path + "\x00" + file.SHA256))
	ffiSummaryMemMu.RLock()
	cached := ffiSummaryMem[cacheKey]
	ffiSummaryMemMu.RUnlock()
	if cached != nil {
		return cached, nil
	}
	diskPath := filepath.Join(cacheDir, cacheKey+".json")
	if raw, err := os.ReadFile(diskPath); err == nil {
		var summary c1c.FileFFISummary
		if json.Unmarshal(raw, &summary) == nil {
			ffiSummaryMemMu.Lock()
			ffiSummaryMem[cacheKey] = &summary
			ffiSummaryMemMu.Unlock()
			return &summary, nil
		}
	}
	data, err := readPackageSource(stage, state, file)
	if err != nil {
		return nil, fmt.Errorf("incremental cache: %w", err)
	}
	summary, err := c1c.SummarizeFFIFile(file.Path, string(data))
	if err != nil {
		return nil, err
	}
	if encoded, err := json.Marshal(summary); err == nil {
		_ = os.MkdirAll(cacheDir, 0700)
		_ = atomicReplaceFileFast(diskPath, encoded, 0600)
	}
	ffiSummaryMemMu.Lock()
	ffiSummaryMem[cacheKey] = summary
	ffiSummaryMemMu.Unlock()
	return summary, nil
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
	cacheDir := filepath.Join(cacheDirectory(state.Spec), "ffi-reach-v1")
	var ffiFiles []packageSource
	var genFiles []packageSource
	for _, file := range files {
		if strings.HasPrefix(file.Owner, "ffi/") {
			ffiFiles = append(ffiFiles, file)
		} else {
			genFiles = append(genFiles, file)
		}
	}
	ffiSummaries := make([]*c1c.FileFFISummary, len(ffiFiles))
	if err := boundedEach(len(ffiFiles), func(i int) error {
		summary, err := loadOrComputeFFISummary(stage, state, cacheDir, ffiFiles[i])
		if err != nil {
			return err
		}
		ffiSummaries[i] = summary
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
		return nil
	}
	// Resolve reachability only when a stub exists. Cached per-SHA256 summaries
	// let unchanged generated files stay lazy in the source cache without
	// materializing or re-parsing them.
	genSummaries := make([]*c1c.FileFFISummary, len(genFiles))
	if err := boundedEach(len(genFiles), func(i int) error {
		summary, err := loadOrComputeFFISummary(stage, state, cacheDir, genFiles[i])
		if err != nil {
			return err
		}
		genSummaries[i] = summary
		return nil
	}); err != nil {
		return err
	}
	allSummaries := make([]*c1c.FileFFISummary, 0, len(ffiSummaries)+len(genSummaries))
	allSummaries = append(allSummaries, ffiSummaries...)
	allSummaries = append(allSummaries, genSummaries...)
	roots := make([]string, 0, len(entries))
	for _, module := range entries {
		roots = append(roots, "Get_"+strings.ReplaceAll(module, ".", "_")+"_main")
	}
	return c1c.CheckMissingFFISummaries(allSummaries, roots)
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
		files, expected, err := packageOutputPlan(stage, state.Modules, req.Entries)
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
	publication := Request{Schema: Schema, Operation: "publish", Spec: state.Spec, ExpectedKey: state.Snapshot.Key, Outputs: outputs, checkLegacy: true, expectedOutputs: expectedOutputs}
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
			data, err := os.ReadFile(filepath.Join(directory, "memo.json"))
			if err != nil {
				return err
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
				mod.Parts = append(mod.Parts, StagedArtifact{Codec: codec, Source: filepath.Join(directory, fmt.Sprintf("%d.json", i))})
			}
			readsPath := filepath.Join(directory, "reads.json")
			if _, err := os.Stat(readsPath); err == nil {
				mod.Reads = &StagedArtifact{Codec: moduleReadsCodec, Source: readsPath}
			} else if !os.IsNotExist(err) {
				return err
			}
			capsulePath := filepath.Join(directory, "capsule.json")
			if info, err := os.Lstat(capsulePath); err == nil && info.Mode().IsRegular() {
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
	response, err := execute(publication)
	if err != nil {
		return err
	}
	if response.Status != "published" {
		return fmt.Errorf("%s during publication; retry the build", response.Reason)
	}
	// This is a lookup hint, not authority. A stale/corrupt recipe cannot match
	// the manifest's content key; concurrent writers can at worst cause a miss.
	data, _ := json.Marshal(recipe{Schema: Schema, Inputs: state.Spec.Inputs})
	if err := atomicWrite(filepath.Join(cacheDirectory(state.Spec), "recipe.json"), data, 0600); err != nil {
		return err
	}
	if usesGoPackages(state.Spec) || packPublicationEnabled() {
		// Cache maintenance is best-effort after the semantic commit. A failed
		// removal leaves disposable objects; it cannot undo a successful build.
		s := store{root: state.Spec.Output, cache: cacheDirectory(state.Spec)}
		_ = s.retirePackageObjects()
	}
	result.Status = "published"
	return nil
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
