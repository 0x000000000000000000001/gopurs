package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
)

const (
	packIndexFormat = "gopurs-publication-packs"
	packIndexSchema = 1
	packPublication = "GOPURS_PACK_PUBLICATION"
	packGroups      = 8
)

type packEntry struct {
	Pack   string `json:"pack"`
	Offset int64  `json:"offset"`
	Bytes  int64  `json:"bytes"`
}

type packIndexFile struct {
	Format  string               `json:"format"`
	Schema  int                  `json:"schema"`
	Objects map[string]packEntry `json:"objects"`
}

type packDB struct {
	mu      sync.Mutex
	entries map[string]packEntry
	files   map[string]*os.File
}

type stagedPackObject struct {
	sha    string
	data   []byte
	offset int64
}

type packGroup struct {
	objects []stagedPackObject
}

type packWriter struct {
	store   *store
	enabled bool
	mu      sync.Mutex
	groups  [packGroups]*packGroup
	pending map[string]bool
}

func packPublicationEnabled() bool {
	return os.Getenv(packPublication) != "0"
}

func validPackEntry(entry packEntry) bool {
	return digestPattern.MatchString(entry.Pack) && entry.Offset >= 0 && entry.Bytes >= 0
}

type cachedPackIndex struct {
	stamp   fileStatStamp
	entries map[string]packEntry
}

var packIndexMem = struct {
	mu      sync.RWMutex
	entries map[string]cachedPackIndex
}{entries: map[string]cachedPackIndex{}}

func clonePackEntries(src map[string]packEntry) map[string]packEntry {
	out := make(map[string]packEntry, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

// A missing index is an ordinary empty cache. A corrupt index is treated as
// empty too: packed objects become unreachable and the next publication can
// rebuild them. This is a cache miss, never a trust decision.
func (s *store) ensurePacks() error {
	if s.packs != nil {
		return nil
	}
	s.packs = &packDB{entries: map[string]packEntry{}, files: map[string]*os.File{}}
	path := filepath.Join(s.cache, "packs", "index.json")
	info, statErr := os.Lstat(path)
	if os.IsNotExist(statErr) {
		return nil
	}
	if statErr != nil {
		return statErr
	}
	st, okSt := fileStampFromInfo(info)
	if okSt && !statCacheDisabled() && statStampTrustworthy(st) {
		packIndexMem.mu.RLock()
		cached, hit := packIndexMem.entries[path]
		packIndexMem.mu.RUnlock()
		if hit && cached.stamp == st {
			s.packs.entries = clonePackEntries(cached.entries)
			return nil
		}
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var index packIndexFile
	if strictJSON(data, &index) != nil || index.Format != packIndexFormat || index.Schema != packIndexSchema || index.Objects == nil {
		return nil
	}
	for name, entry := range index.Objects {
		if !digestPattern.MatchString(name) || !validPackEntry(entry) {
			return nil
		}
	}
	s.packs.entries = index.Objects
	if okSt && !statCacheDisabled() && statStampTrustworthy(st) {
		packIndexMem.mu.Lock()
		if len(packIndexMem.entries) >= 64 {
			packIndexMem.entries = map[string]cachedPackIndex{}
		}
		packIndexMem.entries[path] = cachedPackIndex{stamp: st, entries: clonePackEntries(index.Objects)}
		packIndexMem.mu.Unlock()
	}
	return nil
}

func (s store) packFile(pack string) (*os.File, error) {
	if s.packs == nil {
		return nil, fmt.Errorf("missing/corrupt pack: %s", pack)
	}
	s.packs.mu.Lock()
	defer s.packs.mu.Unlock()
	if f := s.packs.files[pack]; f != nil {
		return f, nil
	}
	f, err := os.Open(filepath.Join(s.cache, "packs", pack+".pack"))
	if err != nil {
		return nil, err
	}
	s.packs.files[pack] = f
	return f, nil
}

func (s store) packedObjectFile(entry packEntry, obj Object) (*os.File, error) {
	if !validPackEntry(entry) || entry.Bytes != obj.Bytes {
		return nil, fmt.Errorf("missing/corrupt object: %s", obj.SHA256)
	}
	f, err := s.packFile(entry.Pack)
	if err != nil {
		return nil, fmt.Errorf("missing/corrupt object: %s", obj.SHA256)
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() < entry.Offset+entry.Bytes {
		return nil, fmt.Errorf("missing/corrupt object: %s", obj.SHA256)
	}
	return f, nil
}

func (s store) readPackedObject(entry packEntry, obj Object) ([]byte, error) {
	f, err := s.packedObjectFile(entry, obj)
	if err != nil {
		return nil, err
	}
	data := make([]byte, int(entry.Bytes))
	if _, err := f.ReadAt(data, entry.Offset); err != nil {
		return nil, fmt.Errorf("missing/corrupt object: %s", obj.SHA256)
	}
	if digest(data) != obj.SHA256 {
		return nil, fmt.Errorf("missing/corrupt object: %s", obj.SHA256)
	}
	return data, nil
}

func newPackWriter(s *store) *packWriter {
	return &packWriter{store: s, enabled: packPublicationEnabled(), pending: map[string]bool{}}
}

// put keeps new private artifacts in memory until flush. Objects already
// present individually or in a committed pack are not rewritten. The writer is
// used only for module artifacts; public outputs keep their individual files.
func (w *packWriter) put(data []byte) (Object, error) {
	obj := Object{SHA256: digest(data), Bytes: int64(len(data))}
	if !w.enabled {
		return w.store.putStagedObject(data)
	}
	repairPacked := false
	if w.store.packs != nil {
		if entry, ok := w.store.packs.entries[obj.SHA256]; ok {
			// A lazy read can fail after lookup returned inputs-changed. The
			// full fallback must repair that indexed object from fresh bytes.
			// Keep the index immutable while producers run in parallel; flush
			// replaces the entry after every producer has joined.
			if _, err := w.store.readPackedObject(entry, obj); err == nil {
				return obj, nil
			}
			repairPacked = true
		}
	}
	if !repairPacked && fileMatches(filepath.Join(w.store.cache, "objects", obj.SHA256), obj) {
		return obj, nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.pending[obj.SHA256] {
		return obj, nil
	}
	value, err := strconv.ParseUint(obj.SHA256[:2], 16, 8)
	if err != nil {
		return Object{}, fmt.Errorf("invalid object digest: %s", obj.SHA256)
	}
	group := int(value) % packGroups
	if w.groups[group] == nil {
		w.groups[group] = &packGroup{}
	}
	w.groups[group].objects = append(w.groups[group].objects, stagedPackObject{sha: obj.SHA256, data: data})
	w.pending[obj.SHA256] = true
	return obj, nil
}

func (w *packWriter) flush() error {
	if !w.enabled {
		return nil
	}
	directory := filepath.Join(w.store.cache, "packs")
	if err := privateDirectory(directory); err != nil {
		return err
	}
	type pendingPack struct {
		group *packGroup
		pack  string
		path  string
		data  []byte
	}
	nonEmpty := make([]*packGroup, 0, packGroups)
	for _, group := range w.groups {
		if group != nil && len(group.objects) > 0 {
			nonEmpty = append(nonEmpty, group)
		}
	}
	if len(nonEmpty) == 0 {
		return nil
	}
	packs := make([]pendingPack, len(nonEmpty))
	if err := boundedEach(len(nonEmpty), func(i int) error {
		group := nonEmpty[i]
		sort.Slice(group.objects, func(a, b int) bool { return group.objects[a].sha < group.objects[b].sha })
		total := 0
		for j := range group.objects {
			total += len(group.objects[j].data)
		}
		var content bytes.Buffer
		content.Grow(total)
		for j := range group.objects {
			group.objects[j].offset = int64(content.Len())
			content.Write(group.objects[j].data)
		}
		data := content.Bytes()
		pack := digest(data)
		path := filepath.Join(directory, pack+".pack")
		if !fileMatches(path, Object{SHA256: pack, Bytes: int64(len(data))}) {
			if err := atomicReplaceFileFast(path, data, 0600); err != nil {
				return err
			}
			w.store.packs.mu.Lock()
			if file := w.store.packs.files[pack]; file != nil {
				_ = file.Close()
				delete(w.store.packs.files, pack)
			}
			w.store.packs.mu.Unlock()
		}
		packs[i] = pendingPack{group: group, pack: pack, path: path, data: data}
		return nil
	}); err != nil {
		return err
	}
	// Persist every renamed pack file in the packs directory before committing
	// index.json, which itself atomically writes and syncs the directory.
	if err := syncDirectory(directory); err != nil {
		return err
	}
	for _, item := range packs {
		if info, err := os.Lstat(item.path); err == nil {
			if st, ok := fileStampFromInfo(info); ok {
				storeStatDigest(item.path, st, item.pack, filepath.Join(w.store.root, ".gopurs-cache"))
			}
		}
		for _, object := range item.group.objects {
			w.store.packs.entries[object.sha] = packEntry{Pack: item.pack, Offset: object.offset, Bytes: int64(len(object.data))}
		}
	}
	return w.writeIndex()
}

func (s *store) writePackIndex() error {
	directory := filepath.Join(s.cache, "packs")
	if err := privateDirectory(directory); err != nil {
		return err
	}
	data, err := json.Marshal(packIndexFile{Format: packIndexFormat, Schema: packIndexSchema, Objects: s.packs.entries})
	if err != nil {
		return err
	}
	indexPath := filepath.Join(directory, "index.json")
	if err := atomicWrite(indexPath, data, 0600); err != nil {
		return err
	}
	if !statCacheDisabled() {
		if info, err := os.Lstat(indexPath); err == nil {
			if st, ok := fileStampFromInfo(info); ok && statStampTrustworthy(st) {
				packIndexMem.mu.Lock()
				packIndexMem.entries[indexPath] = cachedPackIndex{stamp: st, entries: clonePackEntries(s.packs.entries)}
				packIndexMem.mu.Unlock()
			}
		}
	}
	return nil
}

func (w *packWriter) writeIndex() error {
	return w.store.writePackIndex()
}

func (s *store) invalidatePack(pack string) {
	s.packs.mu.Lock()
	defer s.packs.mu.Unlock()
	for name, entry := range s.packs.entries {
		if entry.Pack == pack {
			delete(s.packs.entries, name)
		}
	}
	if file := s.packs.files[pack]; file != nil {
		_ = file.Close()
		delete(s.packs.files, pack)
	}
	packIndexMem.mu.Lock()
	delete(packIndexMem.entries, filepath.Join(s.cache, "packs", "index.json"))
	packIndexMem.mu.Unlock()
}

func (s *store) invalidateAllPacks() {
	if s.packs == nil {
		return
	}
	s.packs.mu.Lock()
	empty := len(s.packs.entries) == 0 && len(s.packs.files) == 0
	for _, file := range s.packs.files {
		_ = file.Close()
	}
	s.packs.entries = map[string]packEntry{}
	s.packs.files = map[string]*os.File{}
	s.packs.mu.Unlock()
	packIndexMem.mu.Lock()
	delete(packIndexMem.entries, filepath.Join(s.cache, "packs", "index.json"))
	packIndexMem.mu.Unlock()
	if !empty {
		_ = s.writePackIndex()
	}
}

func packGroupFor(sha string) int {
	value, err := strconv.ParseUint(sha[:2], 16, 8)
	if err != nil {
		return 0
	}
	return int(value) % packGroups
}

// Rewrite only groups that contain more than one pack or bytes no longer
// referenced. This bounds pack growth without a full-cache rewrite per edit.
func (s *store) compactPackGroups() (bool, error) {
	return s.compactPackGroupsThreshold(2, 1)
}

func (s *store) compactPackGroupsThreshold(minPacks int, minWasteBytes int64) (bool, error) {
	if len(s.packs.entries) == 0 {
		return false, nil
	}
	type groupState struct {
		shas      []string
		packs     map[string]bool
		fileBytes int64
		refBytes  int64
	}
	groups := map[int]*groupState{}
	sizes := map[string]int64{}
	for sha, entry := range s.packs.entries {
		group := groups[packGroupFor(sha)]
		if group == nil {
			group = &groupState{packs: map[string]bool{}}
			groups[packGroupFor(sha)] = group
		}
		group.shas = append(group.shas, sha)
		group.packs[entry.Pack] = true
		group.refBytes += entry.Bytes
		if _, ok := sizes[entry.Pack]; !ok {
			info, err := os.Stat(filepath.Join(s.cache, "packs", entry.Pack+".pack"))
			if err != nil {
				return false, err
			}
			sizes[entry.Pack] = info.Size()
		}
	}
	ids := []int{}
	for id, group := range groups {
		for pack := range group.packs {
			group.fileBytes += sizes[pack]
		}
		waste := group.fileBytes - group.refBytes
		needsCompact := len(group.packs) >= minPacks ||
			(minWasteBytes <= 1 && group.fileBytes != group.refBytes) ||
			(minWasteBytes > 1 && waste >= minWasteBytes && group.fileBytes > group.refBytes*2)
		if needsCompact {
			sort.Strings(group.shas)
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	if len(ids) == 0 {
		return false, nil
	}
	type groupResult struct {
		pack       string
		entries    map[string]packEntry
		failedPack string
	}
	results := make([]groupResult, len(ids))
	// All readers share an immutable index. Each task owns its new entries and
	// pack; boundedEach joins every task before reporting the first error.
	err := boundedEach(len(ids), func(i int) error {
		group := groups[ids[i]]
		result := groupResult{entries: map[string]packEntry{}}
		var content bytes.Buffer
		for _, sha := range group.shas {
			entry := s.packs.entries[sha]
			data, err := s.validateObject(Object{SHA256: sha, Bytes: entry.Bytes})
			if err != nil {
				results[i].failedPack = entry.Pack
				return err
			}
			offset := int64(content.Len())
			content.Write(data)
			result.entries[sha] = packEntry{Offset: offset, Bytes: entry.Bytes}
		}
		pack := digest(content.Bytes())
		result.pack = pack
		path := filepath.Join(s.cache, "packs", pack+".pack")
		if !fileMatches(path, Object{SHA256: pack, Bytes: int64(content.Len())}) {
			if err := atomicReplaceFileFast(path, content.Bytes(), 0600); err != nil {
				results[i] = result
				return err
			}
		}
		for sha, entry := range result.entries {
			entry.Pack = pack
			result.entries[sha] = entry
		}
		results[i] = result
		return nil
	})
	// Failed sources and newly produced targets can have cached handles naming
	// an older inode after atomic repair. Close them only after every reader has
	// joined, without evicting references or files. A target can already match
	// its hash on disk while a cached descriptor still names the previous inode.
	s.packs.mu.Lock()
	for _, result := range results {
		for _, pack := range []string{result.failedPack, result.pack} {
			if file := s.packs.files[pack]; file != nil {
				if closeErr := file.Close(); closeErr != nil {
					err = errors.Join(err, fmt.Errorf("close compacted pack %s: %w", pack, closeErr))
				}
				delete(s.packs.files, pack)
			}
		}
	}
	s.packs.mu.Unlock()
	if err != nil {
		return false, err
	}
	oldPacks := map[string]bool{}
	newPacks := map[string]bool{}
	nextEntries := make(map[string]packEntry, len(s.packs.entries))
	for sha, entry := range s.packs.entries {
		nextEntries[sha] = entry
	}
	for i, result := range results {
		for sha, entry := range result.entries {
			nextEntries[sha] = entry
		}
		for pack := range groups[ids[i]].packs {
			oldPacks[pack] = true
		}
		newPacks[result.pack] = true
	}
	// Persist every renamed pack file in the packs directory before committing
	// the new index. Failed tasks may leave only unreferenced packs.
	if err := syncDirectory(filepath.Join(s.cache, "packs")); err != nil {
		return false, err
	}
	nextStore := store{root: s.root, cache: s.cache, packs: &packDB{entries: nextEntries}}
	if err := nextStore.writePackIndex(); err != nil {
		return false, err
	}
	s.packs.entries = nextEntries
	directory := filepath.Join(s.cache, "packs")
	retired := []string{}
	for pack := range oldPacks {
		if !newPacks[pack] {
			retired = append(retired, pack)
		}
	}
	sort.Strings(retired)
	s.packs.mu.Lock()
	for _, pack := range retired {
		if file := s.packs.files[pack]; file != nil {
			if closeErr := file.Close(); closeErr != nil {
				err = errors.Join(err, fmt.Errorf("close retired pack %s: %w", pack, closeErr))
			}
			delete(s.packs.files, pack)
		}
	}
	s.packs.mu.Unlock()
	if err != nil {
		return false, err
	}
	for _, pack := range retired {
		if err := os.Remove(filepath.Join(directory, pack+".pack")); err != nil && !os.IsNotExist(err) {
			return false, err
		}
	}
	return true, syncDirectory(directory)
}

func (s *store) retirePackObjects(manifest *Manifest) error {
	if s.packs == nil || len(s.packs.entries) == 0 {
		return nil
	}
	retained := map[string]bool{}
	for _, artifact := range retainedArtifacts(*manifest) {
		retained[artifact.Object.SHA256] = true
	}
	packs := map[string]bool{}
	removedEntries := 0
	for name, entry := range s.packs.entries {
		if retained[name] {
			packs[entry.Pack] = true
			continue
		}
		delete(s.packs.entries, name)
		removedEntries++
	}
	directory := filepath.Join(s.cache, "packs")
	entries, err := os.ReadDir(directory)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	removedPacks := false
	for _, entry := range entries {
		if entry.Type().IsRegular() && filepath.Ext(entry.Name()) == ".pack" && !packs[entry.Name()[:len(entry.Name())-len(".pack")]] {
			if err := os.Remove(filepath.Join(directory, entry.Name())); err != nil {
				return err
			}
			removedPacks = true
		}
	}
	compacted, err := s.compactPackGroupsThreshold(8, 256*1024)
	if err != nil {
		return err
	}
	if !compacted && (removedPacks || len(s.packs.entries) == 0 || removedEntries >= 64) {
		if err := os.MkdirAll(directory, 0700); err != nil {
			return err
		}
		if err := s.writePackIndex(); err != nil {
			return err
		}
	}
	return nil
}
