package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
)

const moduleSourceCodec = "gopurs/go-source-gzip-v1"

func (s store) stageModuleSource(root string, source StagedModuleSource, previous []ModuleSource, packer *packWriter) (ModuleSource, error) {
	data, err := os.ReadFile(absolute(root, source.Source))
	if err != nil {
		return ModuleSource{}, err
	}
	raw := Object{SHA256: digest(data), Bytes: int64(len(data))}
	for _, prior := range previous {
		if prior.Kind == source.Kind && prior.Codec == moduleSourceCodec && prior.Raw == raw {
			if _, err := s.readModuleSource(prior); err == nil {
				return prior, nil
			}
		}
	}
	var compressed bytes.Buffer
	writer, err := gzip.NewWriterLevel(&compressed, gzip.BestSpeed)
	if err != nil {
		return ModuleSource{}, err
	}
	// No timestamp or filename: all hosts use this producer and byte framing.
	if _, err := writer.Write(data); err != nil {
		return ModuleSource{}, err
	}
	if err := writer.Close(); err != nil {
		return ModuleSource{}, err
	}
	object, err := packer.put(compressed.Bytes())
	return ModuleSource{Kind: source.Kind, Codec: moduleSourceCodec, Object: object, Raw: raw}, err
}

func (s store) readModuleSource(source ModuleSource) ([]byte, error) {
	data, err := s.readObject(source.Object)
	if err != nil {
		return nil, err
	}
	input := bytes.NewReader(data)
	reader, err := gzip.NewReader(input)
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	reader.Multistream(false)
	raw, err := io.ReadAll(io.LimitReader(reader, source.Raw.Bytes+1))
	if err != nil || int64(len(raw)) != source.Raw.Bytes || digest(raw) != source.Raw.SHA256 || input.Len() != 0 {
		return nil, fmt.Errorf("invalid module source object: %s", source.Object.SHA256)
	}
	return raw, nil
}

// Module candidates are an immutable private copy of one committed manifest.
// They are hints until the typed producer checks the prepared/optimizer/emitter
// keys and decodes the business schemas. No public output is used as authority.
func freezeModuleCache(stage string, state buildSession, force bool, result *SessionResponse) error {
	index := []ModuleMemo{}
	s := store{root: state.Spec.Output, cache: cacheDirectory(state.Spec)}
	if err := s.ensurePacks(); err != nil {
		return err
	}
	lockPath := publicLockPath(s.root)
	if info, err := os.Lstat(lockPath); err == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("cache lock is not a regular file")
	}
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	manifest, _, manifestSHA := s.readManifestWithSHA()
	if !force && manifest != nil && manifest.Diagnostics == nil &&
		manifest.Snapshot.Compiler == state.Snapshot.Compiler &&
		manifest.Snapshot.Workspace == state.Spec.Workspace && manifest.Snapshot.Output == state.Spec.Output {
		// The preparation producer is deterministic for a complete TAST inventory
		// and compiler. The typed driver must additionally match its options and
		// initial directives before reusing any prepared fingerprint from this index.
		result.SameTAST = sameTASTInputs(manifest.Snapshot, state.Snapshot)
		if lazyModules(state.Spec) {
			return freezeLazyModuleCacheWithSHA(stage, state, manifest, manifestSHA, s)
		}
		outputs := map[string][]OwnedOutput{}
		for _, output := range manifest.Outputs {
			if output.Kind == "module" || output.Kind == "ffi" {
				outputs[output.Module] = append(outputs[output.Module], output)
			}
		}
		for _, memo := range manifest.Modules {
			if !validCapsuleArtifact(memo.Capsule) {
				memo.Capsule = nil
			}
			files := map[string][]byte{}
			valid := true
			for i, part := range memo.Parts {
				data, err := s.readObject(part.Object)
				// The committed producer validated these bytes; the typed driver
				// will additionally validate the business schema before reuse.
				if err != nil {
					valid = false
					break
				}
				files[fmt.Sprintf("%d.json", i)] = data
			}
			if valid && memo.Reads != nil {
				data, err := s.readObject(memo.Reads.Object)
				if err != nil {
					valid = false
				} else {
					files["reads.json"] = data
				}
			}
			body := false
			if len(memo.Sources) != 0 {
				for _, source := range memo.Sources {
					data, err := s.readModuleSource(source)
					if err != nil {
						valid = false
						break
					}
					files[source.Kind+".go"] = data
					body = body || source.Kind == "module"
				}
			} else {
				// Legacy and monolithic manifests already retain these exact bytes
				// as outputs; migration needs no duplicate compressed object.
				for _, output := range outputs[memo.Name] {
					data, err := s.readObject(output.Object)
					if err != nil {
						valid = false
						break
					}
					files[output.Kind+".go"] = data
					body = body || output.Kind == "module"
				}
			}
			if !valid || !body {
				continue
			}
			directory := filepath.Join(stage, "prior", memo.Name)
			if err := os.Mkdir(directory, 0700); err != nil {
				return err
			}
			for name, bytes := range files {
				if err := os.WriteFile(filepath.Join(directory, name), bytes, 0400); err != nil {
					return err
				}
			}
			index = append(index, memo)
		}
	}
	data, err := json.Marshal(index)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(stage, "prior", "index.json"), data, 0400)
}

func sameTASTInputs(a, b Snapshot) bool {
	find := func(snapshot Snapshot) (Fingerprint, bool) {
		var found Fingerprint
		count := 0
		for _, input := range snapshot.Inputs {
			if input.Kind == "tast" {
				found = input
				count++
			}
		}
		return found, count == 1 && found.Name == "tast" && found.State == "directory"
	}
	x, okA := find(a)
	y, okB := find(b)
	return okA && okB && x == y
}

// ReusedModule carries only producer keys. Artifact identities always come from
// the private committed manifest captured at begin, never from this request.
type ReusedModule struct {
	Name                 string `json:"name"`
	Prepared             string `json:"prepared"`
	OptimizerEnvironment string `json:"optimizerEnvironment"`
	CallerDemands        string `json:"callerDemands"`
	EmitterEnvironment   string `json:"emitterEnvironment"`
	Metadata             string `json:"metadata"`
	FFIDigest            string `json:"ffiDigest"`
}

func (m ReusedModule) staged() StagedModule {
	return StagedModule{Inherited: true, Name: m.Name, Prepared: m.Prepared, OptimizerEnvironment: m.OptimizerEnvironment, CallerDemands: m.CallerDemands, EmitterEnvironment: m.EmitterEnvironment, Metadata: m.Metadata, FFIDigest: m.FFIDigest}
}
func lazyModules(spec Spec) bool {
	for _, option := range spec.Options {
		if option.Name == "module-lazy" && option.Value == "1" {
			return true
		}
	}
	return false
}

type lazyPrior struct {
	state        buildSession
	mu           sync.Mutex
	manifest     *Manifest
	modules      map[string]ModuleMemo
	outputs      map[string]map[string]Object
	store        store
	materialized map[string]bool
}

// Native hosts retain one parsed index per build; helper-process hosts read the
// same private manifest. Every materialized file is bound to its expected hash.
var lazyPriors = struct {
	sync.Mutex
	values map[string]*lazyPrior
}{values: map[string]*lazyPrior{}}

func newLazyPrior(manifest *Manifest, s store) *lazyPrior {
	p := &lazyPrior{manifest: manifest, store: s, modules: map[string]ModuleMemo{}, outputs: map[string]map[string]Object{}, materialized: map[string]bool{}}
	for _, memo := range manifest.Modules {
		p.modules[memo.Name] = memo
	}
	for _, output := range manifest.Outputs {
		if output.Kind == "module" || output.Kind == "ffi" {
			if p.outputs[output.Module] == nil {
				p.outputs[output.Module] = map[string]Object{}
			}
			p.outputs[output.Module][output.Kind] = output.Object
		}
	}
	return p
}

type frozenReads struct {
	Name string  `json:"name"`
	Text *string `json:"text"`
}

type cachedOwnersV2 struct {
	Schema      int               `json:"schema"`
	PackDigests map[string]string `json:"packDigests"`
	Entries     map[string]string `json:"entries"` // Reads.Object.SHA256 -> raw reads JSON text
}

func currentPackDigests(manifest *Manifest, source, pinned store) (map[string]string, bool) {
	if statCacheDisabled() || !packPublicationEnabled() || pinned.packs == nil {
		return nil, false
	}
	packNames := map[string]bool{}
	for _, memo := range manifest.Modules {
		if memo.Reads == nil {
			continue
		}
		entry, ok := pinned.packs.entries[memo.Reads.Object.SHA256]
		if !ok {
			continue
		}
		packNames[entry.Pack] = true
	}
	if len(packNames) == 0 {
		return nil, false
	}
	persistCacheDir := ""
	if source.root != "" {
		persistCacheDir = filepath.Join(source.root, ".gopurs-cache")
		loadStatDigestCache(persistCacheDir)
	}
	digests := make(map[string]string, len(packNames))
	for pack := range packNames {
		pubPath := filepath.Join(source.cache, "packs", pack+".pack")
		info, err := os.Lstat(pubPath)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		if sha, _, hit := lookupStatDigest(pubPath, info); hit && sha != "" {
			digests[pack] = sha
			continue
		}
		f, oErr := os.Open(pubPath)
		if oErr != nil {
			continue
		}
		sha, _, dErr := digestReader(f)
		_ = f.Close()
		if dErr != nil || sha == "" {
			continue
		}
		if st, okSt := fileStampFromInfo(info); okSt {
			storeStatDigest(pubPath, st, sha, persistCacheDir)
		}
		digests[pack] = sha
	}
	return digests, len(digests) > 0
}

func loadDeltaCachedOwners(cacheDir string, currentDigests map[string]string) (map[string]string, map[string]bool) {
	if cacheDir == "" || len(currentDigests) == 0 {
		return nil, nil
	}
	raw, err := os.ReadFile(filepath.Join(cacheDir, "owners-v2.json"))
	if err != nil {
		return nil, nil
	}
	var disk cachedOwnersV2
	if json.Unmarshal(raw, &disk) != nil || disk.Schema != 3 || len(disk.Entries) == 0 {
		return nil, nil
	}
	validPacks := make(map[string]bool, len(currentDigests))
	for pack, cur := range currentDigests {
		if prev, ok := disk.PackDigests[pack]; ok && prev == cur {
			validPacks[pack] = true
		}
	}
	if len(validPacks) == 0 {
		return nil, nil
	}
	return disk.Entries, validPacks
}

func freezeLazyModuleCache(stage string, state buildSession, manifest *Manifest, s store) error {
	return freezeLazyModuleCacheWithSHA(stage, state, manifest, "", s)
}

func freezeLazyModuleCacheWithSHA(stage string, state buildSession, manifest *Manifest, manifestSHA string, s store) error {
	pinned, err := pinLazyArtifacts(stage, manifest, s)
	if err != nil {
		return err
	}
	p := newLazyPrior(manifest, pinned)
	p.state = state
	manifestDst := filepath.Join(stage, "prior", "manifest.json")
	linkedManifest := false
	if manifestSHA != "" {
		manifestSrc := filepath.Join(s.cache, "objects", manifestSHA)
		if infoB, statErr := os.Lstat(manifestSrc); statErr == nil && infoB.Mode().IsRegular() {
			beforeSt, hadBeforeSt := fileStampFromInfo(infoB)
			if os.Link(manifestSrc, manifestDst) == nil {
				linkedManifest = true
				// POSIX hardlink bumps st_ctime without altering content; refresh
				// manifestMem only when (dev, ino, size, mtime) are unchanged.
				if hadBeforeSt {
					if infoA, errA := os.Lstat(manifestSrc); errA == nil {
						if afterSt, okA := fileStampFromInfo(infoA); okA &&
							afterSt.Dev == beforeSt.Dev && afterSt.Ino == beforeSt.Ino &&
							afterSt.Size == beforeSt.Size && afterSt.MtimeNs == beforeSt.MtimeNs {
							manifestMem.mu.Lock()
							if entry, ok := manifestMem.entries[manifestSrc]; ok && entry.stamp == beforeSt {
								entry.stamp = afterSt
								manifestMem.entries[manifestSrc] = entry
							}
							manifestMem.mu.Unlock()
						}
					}
				}
			}
		}
	}
	if !linkedManifest {
		data, err := json.Marshal(manifest)
		if err != nil {
			return err
		}
		if err := os.WriteFile(manifestDst, data, 0400); err != nil {
			return err
		}
	}
	index := make([]ModuleMemo, len(manifest.Modules))
	valid := make([]bool, len(index))
	packDigests, canCacheOwners := currentPackDigests(manifest, s, pinned)
	cachedEntries, validPacks := loadDeltaCachedOwners(s.cache, packDigests)
	reads := make([]frozenReads, len(index))
	newCacheEntries := make(map[string]string, len(index))
	var cacheMu sync.Mutex
	missedCount := 0
	if err := boundedEach(len(index), func(i int) error {
		memo := manifest.Modules[i]
		if !validCapsuleArtifact(memo.Capsule) {
			memo.Capsule = nil
		}
		reads[i].Name = memo.Name
		if memo.Reads != nil {
			sha := memo.Reads.Object.SHA256
			hitText := ""
			hitOK := false
			if cachedEntries != nil && pinned.packs != nil {
				if entry, okP := pinned.packs.entries[sha]; okP && validPacks[entry.Pack] {
					if text, okE := cachedEntries[sha]; okE {
						hitText = text
						hitOK = true
					}
				}
			}
			if !hitOK {
				data, err := p.store.validateObject(memo.Reads.Object)
				if err != nil {
					return nil
				} // absent proof forces ordinary optimization
				hitText = string(data)
				cacheMu.Lock()
				missedCount++
				cacheMu.Unlock()
			}
			text := hitText
			reads[i].Text = &text
			if canCacheOwners {
				cacheMu.Lock()
				newCacheEntries[sha] = text
				cacheMu.Unlock()
			}
		}
		index[i], valid[i] = memo, true
		return nil
	}); err != nil {
		return err
	}
	allValid := true
	for _, v := range valid {
		if !v {
			allValid = false
			break
		}
	}
	// Keep unknown proofs distinct from known empty proofs, without creating a
	// temporary directory and file for every unchanged module. Explicit reads
	// materialization still uses the authoritative pinned manifest below.
	ownersData, err := json.Marshal(reads)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(stage, "prior", "owners.json"), ownersData, 0400); err != nil {
		return err
	}
	if allValid && canCacheOwners && s.cache != "" && (missedCount > 0 || len(validPacks) != len(packDigests)) {
		if encoded, mErr := json.Marshal(cachedOwnersV2{
			Schema:      3,
			PackDigests: packDigests,
			Entries:     newCacheEntries,
		}); mErr == nil {
			_ = atomicReplaceFileFast(filepath.Join(s.cache, "owners-v2.json"), encoded, 0600)
		}
	}
	retained := make([]ModuleMemo, 0, len(index))
	for i, memo := range index {
		if valid[i] {
			// These objects remain in the authoritative private manifest. The
			// typed candidate index consumes only keys and numbered parts.
			memo.Reads, memo.Sources = nil, nil
			retained = append(retained, memo)
		}
	}
	indexData, err := json.Marshal(retained)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(stage, "prior", "index.json"), indexData, 0400); err != nil {
		return err
	}
	lazyPriors.Lock()
	lazyPriors.values[stage] = p
	lazyPriors.Unlock()
	return nil
}
func getLazyPrior(stage string, state buildSession) (*lazyPrior, error) {
	lazyPriors.Lock()
	defer lazyPriors.Unlock()
	if p := lazyPriors.values[stage]; p != nil {
		return p, nil
	}
	data, err := os.ReadFile(filepath.Join(stage, "prior", "manifest.json"))
	if err != nil {
		return nil, err
	}
	var manifest Manifest
	if err := strictJSON(data, &manifest); err != nil {
		return nil, err
	}
	if err := validateManifest(manifest); err != nil {
		return nil, err
	}
	if manifest.Snapshot.Compiler != state.Snapshot.Compiler || manifest.Snapshot.Workspace != state.Spec.Workspace || manifest.Snapshot.Output != state.Spec.Output || manifest.Diagnostics != nil {
		return nil, fmt.Errorf("incompatible private module snapshot")
	}
	s := store{root: state.Spec.Output, cache: filepath.Join(stage, "prior", "objects-cache")}
	if err := s.ensurePacks(); err != nil {
		return nil, err
	}
	p := newLazyPrior(&manifest, s)
	p.state = state
	lazyPriors.values[stage] = p
	return p, nil
}
func forgetLazyPrior(stage string) {
	lazyPriors.Lock()
	p := lazyPriors.values[stage]
	delete(lazyPriors.values, stage)
	lazyPriors.Unlock()
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.store.packs != nil {
		p.store.packs.mu.Lock()
		defer p.store.packs.mu.Unlock()
		for _, file := range p.store.packs.files {
			_ = file.Close()
		}
	}
}
func materializePrior(stage string, state buildSession, owners, parts []string) error {
	p, err := getLazyPrior(stage, state)
	if err != nil {
		return err
	}
	type workItem struct {
		key         string
		object      Object
		source      *ModuleSource
		destination string
	}
	var work []workItem
	p.mu.Lock()
	for _, owner := range owners {
		memo, ok := p.modules[owner]
		if !ok {
			p.mu.Unlock()
			return fmt.Errorf("unknown prior module: %s", owner)
		}
		for _, part := range parts {
			key := owner + "/" + part
			if p.materialized[key] {
				continue
			}
			var object Object
			var source *ModuleSource
			ext := ".json"
			switch part {
			case "0", "1", "2", "3":
				i := int(part[0] - '0')
				if i >= len(memo.Parts) {
					p.mu.Unlock()
					return fmt.Errorf("missing prior part: %s", key)
				}
				object = memo.Parts[i].Object
			case "reads":
				if memo.Reads == nil {
					continue
				}
				object = memo.Reads.Object
			case "module", "ffi":
				ext = ".go"
				for i := range memo.Sources {
					if memo.Sources[i].Kind == part {
						s := memo.Sources[i]
						source = &s
						object = s.Raw
						break
					}
				}
				if source == nil {
					object = p.outputs[owner][part]
				}
				if object.SHA256 == "" {
					if part == "ffi" {
						continue
					}
					p.mu.Unlock()
					return fmt.Errorf("missing prior source: %s", key)
				}
			default:
				p.mu.Unlock()
				return fmt.Errorf("invalid prior part: %s", part)
			}
			work = append(work, workItem{
				key:         key,
				object:      object,
				source:      source,
				destination: filepath.Join(stage, "prior", owner, part+ext),
			})
		}
	}
	p.mu.Unlock()
	if len(work) == 0 {
		return nil
	}
	if err := boundedEach(len(work), func(i int) error {
		item := work[i]
		if fileMatches(item.destination, item.object) {
			return nil
		}
		var data []byte
		var err error
		if item.source == nil {
			data, err = p.store.validateObject(item.object)
		} else {
			data, err = p.store.readModuleSource(*item.source)
		}
		if err != nil {
			return fmt.Errorf("materializing %s: %w", item.key, err)
		}
		if err := os.MkdirAll(filepath.Dir(item.destination), 0700); err != nil {
			return err
		}
		return writePrivateFile(item.destination, data)
	}); err != nil {
		return err
	}
	p.mu.Lock()
	for _, item := range work {
		p.materialized[item.key] = true
	}
	p.mu.Unlock()
	return nil
}

type FrozenPart struct {
	Name string `json:"name"`
	Part string `json:"part"`
	Text string `json:"text"`
}

// Header consumers need verified bytes, not staging files. Batch reads keep
// the committed snapshot as authority and leave typed decoding and canonical
// visibility to the producer. Backend bodies and Go sources stay lazy.
func readPriorParts(stage string, state buildSession, owners, parts []string) ([]FrozenPart, error) {
	p, err := getLazyPrior(stage, state)
	if err != nil {
		return nil, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	objects := []Object{}
	result := []FrozenPart{}
	for _, owner := range owners {
		memo, ok := p.modules[owner]
		if !ok {
			return nil, fmt.Errorf("unknown prior module: %s", owner)
		}
		for _, part := range parts {
			if part != "2" && part != "3" {
				return nil, fmt.Errorf("invalid header part: %s", part)
			}
			i := int(part[0] - '0')
			if i >= len(memo.Parts) {
				return nil, fmt.Errorf("missing header part: %s/%s", owner, part)
			}
			objects = append(objects, memo.Parts[i].Object)
			result = append(result, FrozenPart{Name: owner, Part: part})
		}
	}
	if err := boundedEach(len(objects), func(i int) error {
		data, err := p.store.validateObject(objects[i])
		if err != nil {
			return fmt.Errorf("reading %s/%s: %w", result[i].Name, result[i].Part, err)
		}
		result[i].Text = string(data)
		return nil
	}); err != nil {
		return nil, err
	}
	return result, nil
}

func priorSourceObject(stage string, state buildSession, owner, kind string) (Object, error) {
	p, err := getLazyPrior(stage, state)
	if err != nil {
		return Object{}, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	memo, ok := p.modules[owner]
	if !ok {
		return Object{}, fmt.Errorf("unknown prior module: %s", owner)
	}
	for _, source := range memo.Sources {
		if source.Kind == kind {
			return source.Raw, nil
		}
	}
	if object := p.outputs[owner][kind]; object.SHA256 != "" {
		return object, nil
	}
	return Object{}, fmt.Errorf("missing prior source: %s/%s", owner, kind)
}

// The current planner consumes unqualified source files. Restore only missing
// files, so fresh producer output always wins. No PBO part is read here.
func restorePriorSources(stage string, state buildSession) error {
	if !lazyModules(state.Spec) {
		return nil
	}
	missing := []string{}
	for _, source := range state.Modules {
		name := strings.ReplaceAll(source.Name, ".", "_")
		if _, err := os.Stat(filepath.Join(stage, "output", "purescript", name+".go")); os.IsNotExist(err) {
			missing = append(missing, source.Name)
		} else if err != nil {
			return err
		}
	}
	if len(missing) == 0 {
		return nil
	}
	if err := materializePrior(stage, state, missing, []string{"module", "ffi"}); err != nil {
		return err
	}
	for _, owner := range missing {
		for _, kind := range []string{"module", "ffi"} {
			from := filepath.Join(stage, "prior", owner, kind+".go")
			name := strings.ReplaceAll(owner, ".", "_")
			if kind == "ffi" {
				name += "_ffi"
			}
			to := filepath.Join(stage, "output", "purescript", name+".go")
			if _, err := os.Stat(from); os.IsNotExist(err) && kind == "ffi" {
				continue
			}
			if err := os.MkdirAll(filepath.Dir(to), 0700); err != nil {
				return err
			}
			if err := os.Link(from, to); err != nil {
				data, err := os.ReadFile(from)
				if err != nil {
					return err
				}
				if err := os.WriteFile(to, data, 0600); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// Unlike publication, private staging needs atomic visibility but no durability
// barrier. Concurrent helper processes may materialize the same immutable part.
func writePrivateFile(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".materialize-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Chmod(0400); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// Pin immutable containers rather than unpacking every module. Cache GC may
// compact/remove public packs while this build is active; links keep exactly
// this generation available to both native and independent helper processes.
func pinLazyArtifacts(stage string, manifest *Manifest, source store) (store, error) {
	pinned := store{root: source.root, cache: filepath.Join(stage, "prior", "objects-cache")}
	for _, dir := range []string{"objects", "packs"} {
		if err := os.MkdirAll(filepath.Join(pinned.cache, dir), 0700); err != nil {
			return pinned, err
		}
	}
	index := packIndexFile{Format: packIndexFormat, Schema: packIndexSchema, Objects: map[string]packEntry{}}
	objects := []Object{}
	for _, part := range retainedArtifacts(*manifest) {
		objects = append(objects, part.Object)
	}
	for _, output := range manifest.Outputs {
		if output.Kind == "module" || output.Kind == "ffi" {
			objects = append(objects, output.Object)
		}
	}
	seenRel := map[string]bool{}
	relList := make([]string, 0, len(objects))
	packedEntries := make(map[string]packEntry, len(objects))
	for _, object := range objects {
		var rel string
		if entry, ok := source.packs.entries[object.SHA256]; ok {
			rel = filepath.Join("packs", entry.Pack+".pack")
			packedEntries[object.SHA256] = entry
		} else {
			rel = filepath.Join("objects", object.SHA256)
		}
		if !seenRel[rel] {
			seenRel[rel] = true
			relList = append(relList, rel)
		}
	}
	persistCacheDir := filepath.Join(source.root, ".gopurs-cache")
	pinnedPacks := make([]string, len(relList))
	relExists := make([]bool, len(relList))
	if err := boundedEach(len(relList), func(i int) error {
		relative := relList[i]
		from, to := filepath.Join(source.cache, relative), filepath.Join(pinned.cache, relative)
		isPack := strings.HasPrefix(relative, "packs"+string(filepath.Separator))
		var beforeSHA string
		var beforeStamp fileStatStamp
		var hadBefore bool
		if isPack {
			if infoB, errB := os.Lstat(from); errB == nil {
				beforeSHA, beforeStamp, hadBefore = lookupStatDigest(from, infoB)
			}
		}
		// Hardlink pinned packs/objects so they share the OS page cache with
		// the public cache (APFS clonefileat creates cold vnodes that fault on read).
		if err := os.Link(from, to); err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			data, readErr := os.ReadFile(from)
			if readErr != nil {
				if os.IsNotExist(readErr) {
					return nil
				}
				return readErr
			}
			if err := os.WriteFile(to, data, 0400); err != nil {
				return err
			}
		} else if isPack {
			pinnedPacks[i] = from
			// POSIX hardlink bumps st_nlink and st_ctime without altering content.
			// Refresh the stat-cache entry only when (dev, ino, size, mtime) are unchanged.
			if hadBefore {
				if infoA, errA := os.Lstat(from); errA == nil {
					if afterStamp, okA := fileStampFromInfo(infoA); okA &&
						afterStamp.Dev == beforeStamp.Dev &&
						afterStamp.Ino == beforeStamp.Ino &&
						afterStamp.Size == beforeStamp.Size &&
						afterStamp.MtimeNs == beforeStamp.MtimeNs {
						storeStatDigest(from, afterStamp, beforeSHA, persistCacheDir)
					}
				}
			}
		}
		relExists[i] = true
		return nil
	}); err != nil {
		return pinned, err
	}
	var linkedPacks []string
	for _, p := range pinnedPacks {
		if p != "" {
			linkedPacks = append(linkedPacks, p)
		}
	}
	if len(linkedPacks) > 0 {
		registerPinnedPacks(stage, persistCacheDir, linkedPacks)
	}
	existsByRel := make(map[string]bool, len(relList))
	for i, rel := range relList {
		existsByRel[rel] = relExists[i]
	}
	for sha, entry := range packedEntries {
		if existsByRel[filepath.Join("packs", entry.Pack+".pack")] {
			index.Objects[sha] = entry
		}
	}
	indexDst := filepath.Join(pinned.cache, "packs", "index.json")
	linkedIndex := false
	if source.packs != nil && len(index.Objects) > 0 {
		allSourcePacksPinned := true
		checkedPacks := map[string]bool{}
		for _, entry := range source.packs.entries {
			if checkedPacks[entry.Pack] {
				continue
			}
			checkedPacks[entry.Pack] = true
			if !existsByRel[filepath.Join("packs", entry.Pack+".pack")] {
				allSourcePacksPinned = false
				break
			}
		}
		if allSourcePacksPinned {
			indexSrc := filepath.Join(source.cache, "packs", "index.json")
			if infoB, statErr := os.Lstat(indexSrc); statErr == nil && infoB.Mode().IsRegular() {
				beforeSt, hadBeforeSt := fileStampFromInfo(infoB)
				if os.Link(indexSrc, indexDst) == nil {
					linkedIndex = true
					// Refresh packIndexMem ctime after our own hardlink when content is unchanged.
					if hadBeforeSt {
						if infoA, errA := os.Lstat(indexSrc); errA == nil {
							if afterSt, okA := fileStampFromInfo(infoA); okA &&
								afterSt.Dev == beforeSt.Dev && afterSt.Ino == beforeSt.Ino &&
								afterSt.Size == beforeSt.Size && afterSt.MtimeNs == beforeSt.MtimeNs {
								packIndexMem.mu.Lock()
								if entry, ok := packIndexMem.entries[indexSrc]; ok && entry.stamp == beforeSt {
									entry.stamp = afterSt
									packIndexMem.entries[indexSrc] = entry
								}
								packIndexMem.mu.Unlock()
							}
						}
					}
				}
			}
		}
	}
	if !linkedIndex {
		data, err := json.Marshal(index)
		if err != nil {
			return pinned, err
		}
		if err := os.WriteFile(indexDst, data, 0400); err != nil {
			return pinned, err
		}
	}
	// The private index was just written from this independent map. Native
	// readers can use it directly; helpers still read the same persisted bytes.
	pinned.packs = &packDB{entries: index.Objects, files: map[string]*os.File{}}
	return pinned, nil
}
