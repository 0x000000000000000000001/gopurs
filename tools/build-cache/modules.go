package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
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
			if valid && memo.PostPbo != nil {
				data, err := s.readObject(memo.PostPbo.Object)
				if err != nil {
					valid = false
				} else {
					files["postpbo.json"] = data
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
			memo.Reads, memo.PostPbo, memo.Sources = nil, nil, nil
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
