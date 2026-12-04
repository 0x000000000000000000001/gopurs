package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

const inputPackFormat = "gopurs/frozen-inputs-v1"

type frozenInput struct {
	Name     string `json:"name"`
	Resolved string `json:"resolved"`
	Object   Object `json:"object"`
	Offset   int64  `json:"offset"`
	Store    string `json:"store,omitempty"`
}

type frozenInputIndex struct {
	Format  string        `json:"format"`
	Bytes   int64         `json:"bytes"`
	Modules []frozenInput `json:"modules"`
}

type sharedInputStoreEntry struct {
	Offset int64 `json:"o"`
	Bytes  int64 `json:"b"`
}

type sharedInputStore struct {
	Schema  int                              `json:"schema"`
	Size    int64                            `json:"size"`
	Entries map[string]sharedInputStoreEntry `json:"entries"`
}

func loadSharedInputStore(tastCacheDir string) *sharedInputStore {
	if tastCacheDir == "" || statCacheDisabled() {
		return nil
	}
	packPath := filepath.Join(tastCacheDir, "input-store-v1.pack")
	info, err := os.Lstat(packPath)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 {
		return nil
	}
	raw, err := os.ReadFile(filepath.Join(tastCacheDir, "input-store-v1.json"))
	if err != nil {
		return nil
	}
	var store sharedInputStore
	if json.Unmarshal(raw, &store) != nil || store.Schema != 1 || store.Size != info.Size() || len(store.Entries) == 0 {
		return nil
	}
	return &store
}

func publishSharedInputStore(tastCacheDir, stage string, packBytes int64, modules []frozenInput) {
	if tastCacheDir == "" || packBytes <= 0 || len(modules) == 0 || statCacheDisabled() {
		return
	}
	packDst := filepath.Join(tastCacheDir, "input-store-v1.pack")
	if _, err := os.Lstat(packDst); err == nil {
		return
	}
	entries := make(map[string]sharedInputStoreEntry, len(modules))
	for _, m := range modules {
		if m.Store != "" || m.Object.SHA256 == "" || m.Offset < 0 || m.Object.Bytes < 0 {
			return
		}
		entries[m.Object.SHA256] = sharedInputStoreEntry{Offset: m.Offset, Bytes: m.Object.Bytes}
	}
	if err := os.Link(filepath.Join(stage, "input.pack"), packDst); err != nil {
		return
	}
	encoded, err := json.Marshal(sharedInputStore{Schema: 1, Size: packBytes, Entries: entries})
	if err != nil {
		_ = os.Remove(packDst)
		return
	}
	if err := atomicReplaceFileFast(filepath.Join(tastCacheDir, "input-store-v1.json"), encoded, 0600); err != nil {
		_ = os.Remove(packDst)
		return
	}
	sharedStoreCacheMu.Lock()
	sharedStoreCache[tastCacheDir] = &sharedInputStore{Schema: 1, Size: packBytes, Entries: entries}
	sharedStoreCacheMu.Unlock()
}

var (
	sharedStoreCacheMu sync.RWMutex
	sharedStoreCache   = map[string]*sharedInputStore{}
)

func getSharedInputStore(tastCacheDir string) *sharedInputStore {
	if tastCacheDir == "" || statCacheDisabled() {
		return nil
	}
	sharedStoreCacheMu.RLock()
	cached := sharedStoreCache[tastCacheDir]
	sharedStoreCacheMu.RUnlock()
	if cached != nil {
		return cached
	}
	loaded := loadSharedInputStore(tastCacheDir)
	if loaded != nil {
		sharedStoreCacheMu.Lock()
		sharedStoreCache[tastCacheDir] = loaded
		sharedStoreCacheMu.Unlock()
	}
	return loaded
}

// HasSharedInput reports whether a content-verified corefn.json blob for sha
// is stored in output/.gopurs-cache/input-store-v1.pack so preparation proof
// hashing can be deferred lazily until that specific module is edited.
func HasSharedInput(output, sha string) bool {
	if output == "" || sha == "" || statCacheDisabled() {
		return false
	}
	tastCacheDir := filepath.Join(output, ".gopurs-cache")
	st := getSharedInputStore(tastCacheDir)
	if st == nil {
		return false
	}
	entry, ok := st.Entries[sha]
	return ok && entry.Bytes >= 0 && entry.Offset >= 0 && entry.Offset+entry.Bytes <= st.Size
}

// ReadSharedInput loads and SHA-256 verifies a frozen corefn.json blob from
// output/.gopurs-cache/input-store-v1.pack. Returns "" on miss or mismatch.
func ReadSharedInput(output, sha string) string {
	if output == "" || sha == "" || statCacheDisabled() {
		return ""
	}
	tastCacheDir := filepath.Join(output, ".gopurs-cache")
	st := getSharedInputStore(tastCacheDir)
	if st == nil {
		return ""
	}
	entry, ok := st.Entries[sha]
	if !ok || entry.Bytes < 0 || entry.Offset < 0 || entry.Offset+entry.Bytes > st.Size {
		return ""
	}
	pack, err := openFrozenInputFile(filepath.Join(tastCacheDir, "input-store-v1.pack"))
	if err != nil {
		return ""
	}
	defer pack.Close()
	data := make([]byte, int(entry.Bytes))
	if _, err := pack.ReadAt(data, entry.Offset); err != nil && !(err == io.EOF && len(data) == 0) {
		return ""
	}
	if digest(data) != sha {
		return ""
	}
	return string(data)
}

func packedInputs(spec Spec) bool {
	for _, option := range spec.Options {
		if option.Name == "input-layout" {
			return option.Value == "packed-v1"
		}
	}
	return false
}

func inputLayout(spec Spec) string {
	for _, option := range spec.Options {
		if option.Name == "input-layout" {
			if option.Value == "packed-v1" || option.Value == "memory-v1" {
				return option.Value
			}
		}
	}
	return ""
}

func isMemoryTastOptions(options []Setting) bool {
	for _, option := range options {
		if option.Name == "input-format" && option.Value == "mu-memory-v1" {
			return true
		}
	}
	return false
}

// Readers hash their own observed bytes concurrently. Appends write
// sequentially under the lock so the filesystem never allocates/zeroes sparse
// gaps between out-of-order concurrent pwrite offsets, while surfacing write
// errors immediately.
type inputPackWriter struct {
	file  *os.File
	mu    sync.Mutex
	bytes int64
}

func newInputPackWriter(stage string) (*inputPackWriter, error) {
	file, err := os.OpenFile(filepath.Join(stage, "input.pack"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, err
	}
	return &inputPackWriter{file: file}, nil
}

func (writer *inputPackWriter) append(f Fingerprint, data []byte) (frozenInput, error) {
	if !validModule(f.Name) {
		return frozenInput{}, fmt.Errorf("invalid frozen input module: %s", f.Name)
	}
	writer.mu.Lock()
	defer writer.mu.Unlock()
	entry := frozenInput{Name: f.Name, Resolved: f.Resolved, Object: Object{f.Digest, int64(len(data))}, Offset: writer.bytes}
	n, err := writer.file.Write(data)
	if err == nil && n != len(data) {
		err = io.ErrShortWrite
	}
	writer.bytes += int64(len(data))
	return entry, err
}

func (writer *inputPackWriter) finish(stage string, modules []frozenInput) error {
	// The caller joins all append tasks before finish. Any failed reservation
	// aborts the session instead: a partially written pack must have no index.
	if err := writer.file.Chmod(0400); err != nil {
		return err
	}
	if err := writer.file.Close(); err != nil {
		return err
	}
	data, err := json.Marshal(frozenInputIndex{Format: inputPackFormat, Bytes: writer.bytes, Modules: modules})
	if err != nil {
		return err
	}
	return writePrivateFile(filepath.Join(stage, "input-index.json"), data)
}

func openFrozenInputFile(path string) (*os.File, error) {
	before, err := os.Lstat(path)
	if err != nil || !before.Mode().IsRegular() {
		return nil, fmt.Errorf("frozen input is not a regular file: %s", path)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	after, afterErr := os.Lstat(path)
	if err != nil || afterErr != nil || !after.Mode().IsRegular() || !os.SameFile(before, info) || !os.SameFile(info, after) {
		file.Close()
		return nil, fmt.Errorf("frozen input file changed while opening: %s", path)
	}
	return file, nil
}

// The complete index is bound to the original TAST snapshot, including resolved
// symlink targets. A damaged offset/hash inventory cannot redefine that input.
func readFrozenInputIndex(stage string, state buildSession) (*frozenInputIndex, error) {
	file, err := openFrozenInputFile(filepath.Join(stage, "input-index.json"))
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}
	var index frozenInputIndex
	if err := strictJSON(data, &index); err != nil {
		return nil, err
	}
	if index.Format != inputPackFormat || index.Bytes < 0 || len(index.Modules) != state.Count {
		return nil, fmt.Errorf("invalid frozen input inventory")
	}
	parts := make([]string, 0, 3*len(index.Modules))
	previous := ""
	localModules := make([]frozenInput, 0, len(index.Modules))
	for _, entry := range index.Modules {
		if !validModule(entry.Name) || entry.Name <= previous || !filepath.IsAbs(entry.Resolved) ||
			!validObject(entry.Object) || entry.Offset < 0 || (entry.Store != "" && entry.Store != "shared") {
			return nil, fmt.Errorf("invalid frozen input entry: %s", entry.Name)
		}
		if entry.Store == "" {
			if entry.Offset > index.Bytes || entry.Object.Bytes > index.Bytes-entry.Offset {
				return nil, fmt.Errorf("invalid frozen input entry: %s", entry.Name)
			}
			localModules = append(localModules, entry)
		}
		previous = entry.Name
		parts = append(parts, entry.Name, entry.Resolved, entry.Object.SHA256)
	}
	expected := ""
	for _, input := range state.Snapshot.Inputs {
		if input.Name == "tast" && input.Kind == "tast" {
			if expected != "" {
				return nil, fmt.Errorf("ambiguous frozen TAST snapshot")
			}
			expected = input.Digest
		}
	}
	if expected == "" || Key("tast", parts...) != expected {
		return nil, fmt.Errorf("frozen input inventory does not match TAST snapshot")
	}
	// Append completion order is independent of canonical module order. Require
	// every byte in stage/input.pack to belong to exactly one local indexed source,
	// without gaps/overlap.
	ordered := append([]frozenInput{}, localModules...)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].Offset == ordered[j].Offset {
			return ordered[i].Object.Bytes < ordered[j].Object.Bytes
		}
		return ordered[i].Offset < ordered[j].Offset
	})
	end := int64(0)
	for _, entry := range ordered {
		if entry.Offset != end {
			return nil, fmt.Errorf("frozen input ranges overlap or have gaps")
		}
		end += entry.Object.Bytes
	}
	if end != index.Bytes {
		return nil, fmt.Errorf("incomplete frozen input ranges")
	}
	return &index, nil
}

func materializeInputs(stage string, state buildSession, owners []string, all bool) error {
	if !packedInputs(state.Spec) {
		return nil // Older clients/sessions already have a complete input tree.
	}
	if all && len(owners) != 0 {
		return fmt.Errorf("all frozen inputs cannot be combined with named inputs")
	}
	if err := privateDirectory(stage); err != nil {
		return err
	}
	index, err := readFrozenInputIndex(stage, state)
	if err != nil {
		return err
	}
	byName := make(map[string]frozenInput, len(index.Modules))
	for _, entry := range index.Modules {
		byName[entry.Name] = entry
	}
	selected := []frozenInput{}
	if all {
		selected = index.Modules
	} else {
		seen := map[string]bool{}
		for _, name := range owners {
			entry, ok := byName[name]
			if !validModule(name) || !ok || seen[name] {
				return fmt.Errorf("invalid or duplicate frozen input owner: %s", name)
			}
			seen[name] = true
			selected = append(selected, entry)
		}
	}
	if len(selected) == 0 {
		return nil
	}
	input := filepath.Join(stage, "input")
	if err := privateDirectory(input); err != nil {
		return err
	}
	pack, err := openFrozenInputFile(filepath.Join(stage, "input.pack"))
	if err != nil {
		return err
	}
	defer pack.Close()
	info, err := pack.Stat()
	if err != nil || info.Size() != index.Bytes {
		return fmt.Errorf("frozen input pack size changed")
	}
	var sharedPack *os.File
	needsShared := false
	for _, entry := range selected {
		if entry.Store == "shared" {
			needsShared = true
			break
		}
	}
	if needsShared {
		sharedPack, err = openFrozenInputFile(filepath.Join(state.Spec.Output, ".gopurs-cache", "input-store-v1.pack"))
		if err != nil {
			return err
		}
		defer sharedPack.Close()
	}
	return boundedEach(len(selected), func(i int) error {
		entry := selected[i]
		directory := filepath.Join(input, entry.Name)
		if err := privateDirectory(directory); err != nil {
			return err
		}
		destination := filepath.Join(directory, "corefn.json")
		if info, err := os.Lstat(destination); err == nil && !info.Mode().IsRegular() {
			return fmt.Errorf("frozen input destination is not a regular file: %s", entry.Name)
		} else if err != nil && !os.IsNotExist(err) {
			return err
		}
		if fileMatches(destination, entry.Object) {
			return nil
		}
		srcPack := pack
		if entry.Store == "shared" {
			srcPack = sharedPack
		}
		data := make([]byte, int(entry.Object.Bytes))
		if _, err := srcPack.ReadAt(data, entry.Offset); err != nil && !(err == io.EOF && len(data) == 0) {
			return fmt.Errorf("reading frozen input %s: %w", entry.Name, err)
		}
		if digest(data) != entry.Object.SHA256 {
			return fmt.Errorf("frozen input bytes changed: %s", entry.Name)
		}
		return writePrivateFile(destination, data)
	})
}
