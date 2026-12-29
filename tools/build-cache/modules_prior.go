package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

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
			case "postpbo":
				if memo.PostPbo == nil {
					continue
				}
				object = memo.PostPbo.Object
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
			if part == "postpbo" {
				if memo.PostPbo == nil {
					continue
				}
				objects = append(objects, memo.PostPbo.Object)
				result = append(result, FrozenPart{Name: owner, Part: part})
				continue
			}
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
