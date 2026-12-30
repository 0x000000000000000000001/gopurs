// Handwritten FFI for Gopurs.Frontend.MuHost; keep in sync with MuHost.purs.
package Gopurs_Frontend_MuHost

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
)

type MuHostReadResult struct {
	Error string
	Ok    bool
	Value string
}

type MuHostReadFileItem struct {
	Error string
	Ok    bool
	Path  string
	Value string
}

type MuHostWriteResult struct {
	Error string
	Ok    bool
}

type MuHostWriteOutputItem struct {
	Json    string
	ModName string
}

type MuHostWriteFileItem struct {
	Content string
	Path    string
}

type MuHostStatItem struct {
	Exists  bool
	MtimeNs string
	Path    string
	Size    int64
}

type MuHostNumberResult struct {
	Ok    bool
	Value float64
}

type MuHostIntResult struct {
	Ok    bool
	Value int64
}

type MuHostDagPlan struct {
	DepFlat    []int64
	DepOffsets []int64
	Order      []int64
}

func ReadTextFile(path string) MuHostReadResult {
	data, err := os.ReadFile(path)
	if err != nil {
		return MuHostReadResult{Ok: false, Value: "", Error: err.Error()}
	}
	return MuHostReadResult{Ok: true, Value: string(data), Error: ""}
}

func LookupEnvImpl(key string) MuHostReadResult {
	if v, ok := os.LookupEnv(key); ok {
		return MuHostReadResult{Ok: true, Value: v, Error: ""}
	}
	return MuHostReadResult{Ok: false, Value: "", Error: ""}
}

func EnableBatchMode() {}

func ReleaseProcessArena() {}

func ReadTextFilesPar(paths []string) []MuHostReadFileItem {
	n := len(paths)
	if n == 0 {
		return []MuHostReadFileItem{}
	}
	out := make([]MuHostReadFileItem, n)
	if n <= 4 {
		for i, p := range paths {
			data, err := os.ReadFile(p)
			if err != nil {
				out[i] = MuHostReadFileItem{Path: p, Ok: false, Error: err.Error()}
			} else {
				out[i] = MuHostReadFileItem{Path: p, Ok: true, Value: string(data)}
			}
		}
		return out
	}
	workers := runtime.GOMAXPROCS(0)
	if workers > 8 {
		workers = 8
	}
	if workers > n {
		workers = n
	}
	var next atomic.Int64
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for {
				i := int(next.Add(1) - 1)
				if i >= n {
					return
				}
				p := paths[i]
				data, err := os.ReadFile(p)
				if err != nil {
					out[i] = MuHostReadFileItem{Path: p, Ok: false, Error: err.Error()}
				} else {
					out[i] = MuHostReadFileItem{Path: p, Ok: true, Value: string(data)}
				}
			}
		}()
	}
	wg.Wait()
	return out
}

func WriteTextFile(path string, content string) MuHostWriteResult {
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return MuHostWriteResult{Ok: false, Error: err.Error()}
	}
	return MuHostWriteResult{Ok: true, Error: ""}
}

func isCoarseRacilyClean(mtimeNs, ctimeNs, nowNs int64) bool {
	if mtimeNs%1_000_000 != 0 || ctimeNs%1_000_000 != 0 {
		return false
	}
	cutoff := nowNs - int64(2*time.Second)
	return ctimeNs > cutoff || mtimeNs > cutoff
}

func statFileToken(path string, info os.FileInfo) string {
	hashContent := func() string {
		data, err := os.ReadFile(path)
		if err != nil {
			return ""
		}
		sum := sha256.Sum256(data)
		return "sha256:" + hex.EncodeToString(sum[:])
	}
	if os.Getenv("GOPURS_DISABLE_STAT_CACHE") == "1" {
		return hashContent()
	}
	mtimeNs := info.ModTime().UnixNano()
	sys := info.Sys()
	if sys == nil {
		return hashContent()
	}
	v := reflect.ValueOf(sys)
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return hashContent()
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return hashContent()
	}
	ctimeField := v.FieldByName("Ctimespec")
	if !ctimeField.IsValid() {
		ctimeField = v.FieldByName("Ctim")
	}
	inoField := v.FieldByName("Ino")
	devField := v.FieldByName("Dev")
	if !ctimeField.IsValid() || !inoField.IsValid() || !devField.IsValid() {
		return hashContent()
	}
	secField := ctimeField.FieldByName("Sec")
	nsecField := ctimeField.FieldByName("Nsec")
	if !secField.IsValid() || !nsecField.IsValid() {
		return hashContent()
	}
	ctimeNs := secField.Int()*1_000_000_000 + nsecField.Int()
	// Guard against coarse-granularity filesystems (ms/s ticks) within a 2s window
	// where either ctime or mtime is recent enough that an in-place rewrite
	// (including one preserving an older mtime) could keep timestamps unchanged.
	if isCoarseRacilyClean(mtimeNs, ctimeNs, time.Now().UnixNano()) {
		return hashContent()
	}
	var inoVal uint64
	switch inoField.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		inoVal = uint64(inoField.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		inoVal = inoField.Uint()
	default:
		return hashContent()
	}
	var devVal uint64
	switch devField.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		devVal = uint64(devField.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		devVal = devField.Uint()
	default:
		return hashContent()
	}
	return strconv.FormatInt(mtimeNs, 10) + ":" + strconv.FormatInt(ctimeNs, 10) + ":" + strconv.FormatUint(inoVal, 10) + ":" + strconv.FormatUint(devVal, 10)
}

func StatFilesPar(paths []string) []MuHostStatItem {
	n := len(paths)
	if n == 0 {
		return []MuHostStatItem{}
	}
	out := make([]MuHostStatItem, n)
	statOne := func(i int) {
		p := paths[i]
		info, err := os.Stat(p)
		if err != nil {
			out[i] = MuHostStatItem{Path: p, Exists: false, MtimeNs: "", Size: 0}
			return
		}
		out[i] = MuHostStatItem{
			Path:    p,
			Exists:  true,
			MtimeNs: statFileToken(p, info),
			Size:    info.Size(),
		}
	}
	if n <= 8 {
		for i := 0; i < n; i++ {
			statOne(i)
		}
		return out
	}
	workers := runtime.GOMAXPROCS(0)
	if workers > 8 {
		workers = 8
	}
	if workers > n {
		workers = n
	}
	var next atomic.Int64
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for {
				i := int(next.Add(1) - 1)
				if i >= n {
					return
				}
				statOne(i)
			}
		}()
	}
	wg.Wait()
	return out
}

func WriteFilesPar(items []MuHostWriteFileItem) MuHostWriteResult {
	n := len(items)
	if n == 0 {
		return MuHostWriteResult{Ok: true, Error: ""}
	}
	dirs := make(map[string]struct{}, 8)
	for _, it := range items {
		d := filepath.Dir(it.Path)
		if _, ok := dirs[d]; !ok {
			dirs[d] = struct{}{}
			if err := os.MkdirAll(d, 0o755); err != nil {
				return MuHostWriteResult{Ok: false, Error: "mu: failed to create " + d + ": " + err.Error()}
			}
		}
	}
	if n <= 4 {
		for _, it := range items {
			if err := os.WriteFile(it.Path, []byte(it.Content), 0o644); err != nil {
				return MuHostWriteResult{Ok: false, Error: "mu: failed to write " + it.Path + ": " + err.Error()}
			}
		}
		return MuHostWriteResult{Ok: true, Error: ""}
	}
	errs := make([]string, n)
	workers := runtime.GOMAXPROCS(0)
	if workers > 8 {
		workers = 8
	}
	if workers > n {
		workers = n
	}
	var next atomic.Int64
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for {
				i := int(next.Add(1) - 1)
				if i >= n {
					return
				}
				it := items[i]
				if err := os.WriteFile(it.Path, []byte(it.Content), 0o644); err != nil {
					errs[i] = "mu: failed to write " + it.Path + ": " + err.Error()
				}
			}
		}()
	}
	wg.Wait()
	for i := 0; i < n; i++ {
		if errs[i] != "" {
			return MuHostWriteResult{Ok: false, Error: errs[i]}
		}
	}
	return MuHostWriteResult{Ok: true, Error: ""}
}

func WriteOutputsPar(outputDir string, quiet bool, items []MuHostWriteOutputItem) MuHostWriteResult {
	n := len(items)
	if n == 0 {
		return MuHostWriteResult{Ok: true, Error: ""}
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return MuHostWriteResult{Ok: false, Error: "mu: failed to create " + outputDir + ": " + err.Error()}
	}
	errs := make([]string, n)
	workers := runtime.GOMAXPROCS(0)
	if workers > 8 {
		workers = 8
	}
	if workers > n {
		workers = n
	}
	var next atomic.Int64
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for {
				i := int(next.Add(1) - 1)
				if i >= n {
					return
				}
				it := items[i]
				modDir := outputDir + "/" + it.ModName
				if err := os.MkdirAll(modDir, 0o755); err != nil {
					errs[i] = "mu: failed to create " + modDir + ": " + err.Error()
					continue
				}
				outPath := modDir + "/corefn.json"
				if err := os.WriteFile(outPath, []byte(it.Json), 0o644); err != nil {
					errs[i] = "mu: failed to write " + outPath + ": " + err.Error()
				}
			}
		}()
	}
	wg.Wait()
	for i := 0; i < n; i++ {
		if errs[i] != "" {
			return MuHostWriteResult{Ok: false, Error: errs[i]}
		}
	}
	PrintCompiledSummary(outputDir, quiet, func() []string {
		names := make([]string, n)
		for i, it := range items {
			names[i] = it.ModName
		}
		return names
	}())
	return MuHostWriteResult{Ok: true, Error: ""}
}

func MkdirAll(path string) MuHostWriteResult {
	if err := os.MkdirAll(path, 0o755); err != nil {
		return MuHostWriteResult{Ok: false, Error: err.Error()}
	}
	return MuHostWriteResult{Ok: true, Error: ""}
}

func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func isTastCorefnFile(p string) bool {
	data, err := os.ReadFile(p)
	if err != nil {
		return false
	}
	if !bytes.Contains(data, []byte(`"dataDecls"`)) && !bytes.Contains(data, []byte(`"classDecls"`)) && !bytes.Contains(data, []byte(`"typeTable"`)) {
		return false
	}
	var probe struct {
		DataDecls  json.RawMessage `json:"dataDecls"`
		ClassDecls json.RawMessage `json:"classDecls"`
		TypeTable  json.RawMessage `json:"typeTable"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return false
	}
	return len(probe.DataDecls) > 0 || len(probe.ClassDecls) > 0 || len(probe.TypeTable) > 0
}

func HasCorefnOutput(outputDir string) bool {
	// If mu already owns this output directory (.mu-cache exists), keep embedded mu
	// active unless --from-corefn is passed explicitly.
	if _, err := os.Stat(filepath.Join(outputDir, ".mu-cache")); err == nil {
		return false
	}
	entries, err := os.ReadDir(outputDir)
	if err != nil {
		return false
	}
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		name := ent.Name()
		if strings.HasPrefix(name, ".") || name == "gopurs_runtime" || name == "purescript" || name == "main" {
			continue
		}
		if isTastCorefnFile(filepath.Join(outputDir, name, "corefn.json")) {
			return true
		}
	}
	return false
}

type goDepsManifest struct {
	Schema  int               `json:"schema"`
	Require map[string]string `json:"require"`
}

func parseGoModRequires(content string) map[string]string {
	reqs := make(map[string]string)
	inBlock := false
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(rawLine)
		if idx := strings.Index(line, "//"); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		if line == "" {
			continue
		}
		if inBlock {
			if line == ")" {
				inBlock = false
				continue
			}
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				reqs[fields[0]] = fields[1]
			}
			continue
		}
		if strings.HasPrefix(line, "require (") || line == "require(" {
			inBlock = true
			continue
		}
		if strings.HasPrefix(line, "require ") {
			fields := strings.Fields(strings.TrimPrefix(line, "require "))
			if len(fields) >= 2 {
				reqs[fields[0]] = fields[1]
			}
		}
	}
	return reqs
}

func EnsureGoDependencies(outputDir string, pkgDirs []string, reachablePursPaths []string) MuHostWriteResult {
	type pinnedDep struct {
		version string
		srcPath string
	}
	reqs := make(map[string]pinnedDep)
	seenDir := make(map[string]struct{}, len(pkgDirs))
	loadManifestFromDir := func(rawDir string) (bool, *MuHostWriteResult) {
		dir := rawDir
		if dir == "" {
			dir = "."
		}
		if absDir, err := filepath.Abs(dir); err == nil {
			dir = absDir
		} else {
			dir = filepath.Clean(dir)
		}
		if _, ok := seenDir[dir]; ok {
			return false, nil
		}
		seenDir[dir] = struct{}{}
		manifestPath := filepath.Join(dir, "go-dependencies.json")
		data, err := os.ReadFile(manifestPath)
		if err != nil {
			return false, nil
		}
		var m goDepsManifest
		if err := json.Unmarshal(data, &m); err != nil {
			res := MuHostWriteResult{Ok: false, Error: "invalid go-dependencies.json " + manifestPath + ": " + err.Error()}
			return true, &res
		}
		if m.Schema != 1 || m.Require == nil {
			res := MuHostWriteResult{Ok: false, Error: "invalid go-dependencies.json schema: " + manifestPath}
			return true, &res
		}
		for mod, ver := range m.Require {
			if prev, exists := reqs[mod]; exists && prev.version != ver {
				res := MuHostWriteResult{Ok: false, Error: fmt.Sprintf("conflicting Go dependency %s: %s (%s) vs %s (%s)", mod, prev.version, prev.srcPath, ver, manifestPath)}
				return true, &res
			}
			reqs[mod] = pinnedDep{version: ver, srcPath: manifestPath}
		}
		return true, nil
	}
	for _, dir := range pkgDirs {
		if _, errRes := loadManifestFromDir(dir); errRes != nil {
			return *errRes
		}
	}
	if len(reachablePursPaths) > 0 {
		seenAncestor := make(map[string]struct{})
		pathExists := func(p string) bool {
			_, err := os.Stat(p)
			return err == nil
		}
		for _, p := range reachablePursPaths {
			if !strings.HasSuffix(p, ".purs") {
				continue
			}
			goPath := strings.TrimSuffix(p, ".purs") + ".go"
			if !pathExists(goPath) {
				continue
			}
			resolved := goPath
			if realPath, err := filepath.EvalSymlinks(goPath); err == nil {
				resolved = realPath
			}
			if absPath, err := filepath.Abs(resolved); err == nil {
				resolved = absPath
			}
			dir := filepath.Dir(resolved)
			for depth := 0; depth < 8; depth++ {
				if _, ok := seenAncestor[dir]; ok {
					break
				}
				seenAncestor[dir] = struct{}{}
				found, errRes := loadManifestFromDir(dir)
				if errRes != nil {
					return *errRes
				}
				if found {
					break
				}
				if pathExists(filepath.Join(dir, "spago.yaml")) ||
					pathExists(filepath.Join(dir, "go.mod")) ||
					pathExists(filepath.Join(dir, ".git")) {
					break
				}
				parent := filepath.Dir(dir)
				if parent == dir {
					break
				}
				dir = parent
			}
		}
	}
	if len(reqs) == 0 {
		return MuHostWriteResult{Ok: true, Error: ""}
	}

	modPath := filepath.Join(outputDir, "go.mod")
	sumPath := filepath.Join(outputDir, "go.sum")
	origMod, modErr := os.ReadFile(modPath)
	origSum, sumErr := os.ReadFile(sumPath)
	existing := map[string]string{}
	if modErr == nil {
		existing = parseGoModRequires(string(origMod))
	}

	missingMods := make([]string, 0, len(reqs))
	names := make([]string, 0, len(reqs))
	for mod := range reqs {
		names = append(names, mod)
	}
	sort.Strings(names)
	for _, mod := range names {
		dep := reqs[mod]
		if curVer, ok := existing[mod]; ok {
			if curVer != dep.version {
				return MuHostWriteResult{Ok: false, Error: fmt.Sprintf("Go dependency %s: output/go.mod pins %s, but %s requires %s", mod, curVer, dep.srcPath, dep.version)}
			}
		} else {
			missingMods = append(missingMods, mod)
		}
	}
	if len(missingMods) == 0 && modErr == nil {
		return MuHostWriteResult{Ok: true, Error: ""}
	}

	// Only run `go get` for missing modules actually imported by a reachable Go FFI file.
	if len(missingMods) > 0 && len(reachablePursPaths) > 0 {
		needed := make(map[string]bool, len(missingMods))
		for _, p := range reachablePursPaths {
			if !strings.HasSuffix(p, ".purs") {
				continue
			}
			goPath := strings.TrimSuffix(p, ".purs") + ".go"
			data, err := os.ReadFile(goPath)
			if err != nil {
				continue
			}
			text := string(data)
			for _, mod := range missingMods {
				if !needed[mod] && strings.Contains(text, "\""+mod) {
					needed[mod] = true
				}
			}
			if len(needed) == len(missingMods) {
				break
			}
		}
		filtered := make([]string, 0, len(needed))
		for _, mod := range missingMods {
			if needed[mod] {
				filtered = append(filtered, mod)
			}
		}
		missingMods = filtered
	}

	missing := make([]string, 0, len(missingMods))
	for _, mod := range missingMods {
		missing = append(missing, mod+"@"+reqs[mod].version)
	}
	if len(missing) == 0 {
		if modErr != nil {
			if err := os.MkdirAll(outputDir, 0o755); err != nil {
				return MuHostWriteResult{Ok: false, Error: "failed to create " + outputDir + ": " + err.Error()}
			}
			if err := os.WriteFile(modPath, []byte("module gopurs/output\n\ngo 1.24.0\n"), 0o644); err != nil {
				return MuHostWriteResult{Ok: false, Error: "failed to write " + modPath + ": " + err.Error()}
			}
		}
		return MuHostWriteResult{Ok: true, Error: ""}
	}

	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return MuHostWriteResult{Ok: false, Error: "failed to create " + outputDir + ": " + err.Error()}
	}
	rollback := func() {
		if modErr != nil {
			_ = os.Remove(modPath)
		} else {
			_ = os.WriteFile(modPath, origMod, 0o644)
		}
		if sumErr != nil {
			_ = os.Remove(sumPath)
		} else {
			_ = os.WriteFile(sumPath, origSum, 0o644)
		}
	}
	if modErr != nil {
		if err := os.WriteFile(modPath, []byte("module gopurs/output\n\ngo 1.24.0\n"), 0o644); err != nil {
			return MuHostWriteResult{Ok: false, Error: "failed to write " + modPath + ": " + err.Error()}
		}
	}
	cmdArgs := append([]string{"get"}, missing...)
	cmd := exec.Command("go", cmdArgs...)
	cmd.Dir = outputDir
	env := make([]string, 0, len(os.Environ())+3)
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "GOWORK=") || strings.HasPrefix(kv, "GOTOOLCHAIN=") || strings.HasPrefix(kv, "GOFLAGS=") {
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "GOWORK=off", "GOTOOLCHAIN=local", "GOFLAGS=")
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		rollback()
		return MuHostWriteResult{Ok: false, Error: fmt.Sprintf("go %s failed: %v\n%s", strings.Join(cmdArgs, " "), err, strings.TrimSpace(string(out)))}
	}
	return MuHostWriteResult{Ok: true, Error: ""}
}

func PrintLine(message string) {
	fmt.Println(message)
}

func PrintErrLine(message string) {
	fmt.Fprintln(os.Stderr, message)
}

func PrintCompiledSummary(outputDir string, quiet bool, modNames []string) {
	n := len(modNames)
	if n == 0 {
		return
	}
	if quiet {
		bw := bufio.NewWriter(os.Stderr)
		for i, m := range modNames {
			fmt.Fprintf(bw, "[%d of %d] Compiling %s\n", i+1, n, m)
		}
		_ = bw.Flush()
	} else {
		bw := bufio.NewWriter(os.Stdout)
		for _, m := range modNames {
			fmt.Fprintf(bw, "mu: compiled %s -> %s/%s/corefn.json\n", m, outputDir, m)
		}
		_ = bw.Flush()
	}
}

var (
	muHostPackCacheMu    sync.Mutex
	muHostPackCachePath  string
	muHostPackCacheBytes []byte
	muHostPackCacheIndex map[string][2]int
)

func muHostLoadPackLocked(packPath string) {
	if muHostPackCachePath == packPath && muHostPackCacheIndex != nil {
		return
	}
	data, err := os.ReadFile(packPath)
	if err != nil {
		muHostPackCachePath = packPath
		muHostPackCacheBytes = nil
		muHostPackCacheIndex = map[string][2]int{}
		return
	}
	idx := make(map[string][2]int, 512)
	pos := 0
	n := len(data)
	for pos+8 <= n {
		kLen := int(binary.BigEndian.Uint32(data[pos : pos+4]))
		vLen := int(binary.BigEndian.Uint32(data[pos+4 : pos+8]))
		pos += 8
		if kLen < 0 || vLen < 0 || pos+kLen+vLen > n {
			break
		}
		k := string(data[pos : pos+kLen])
		vStart := pos + kLen
		vEnd := vStart + vLen
		idx[k] = [2]int{vStart, vEnd}
		pos = vEnd
	}
	muHostPackCachePath = packPath
	muHostPackCacheBytes = data
	muHostPackCacheIndex = idx
}

func PackExistingKeys(packPath string) []string {
	muHostPackCacheMu.Lock()
	defer muHostPackCacheMu.Unlock()
	muHostLoadPackLocked(packPath)
	out := make([]string, 0, len(muHostPackCacheIndex))
	for k := range muHostPackCacheIndex {
		out = append(out, k)
	}
	return out
}

func ReadPackEntries(packPath string, keys []string) []MuHostReadFileItem {
	muHostPackCacheMu.Lock()
	defer muHostPackCacheMu.Unlock()
	muHostLoadPackLocked(packPath)
	out := make([]MuHostReadFileItem, len(keys))
	for i, k := range keys {
		span, ok := muHostPackCacheIndex[k]
		if !ok {
			out[i] = MuHostReadFileItem{Path: k, Ok: false, Error: "missing pack entry: " + k}
		} else {
			out[i] = MuHostReadFileItem{Path: k, Ok: true, Value: string(muHostPackCacheBytes[span[0]:span[1]])}
		}
	}
	return out
}

func WritePackEntries(packPath string, reset bool, items []MuHostWriteFileItem) MuHostWriteResult {
	muHostPackCacheMu.Lock()
	defer muHostPackCacheMu.Unlock()
	muHostPackCachePath = ""
	muHostPackCacheBytes = nil
	muHostPackCacheIndex = nil
	if len(items) == 0 && !reset {
		return MuHostWriteResult{Ok: true, Error: ""}
	}
	dir := filepath.Dir(packPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return MuHostWriteResult{Ok: false, Error: "mu: failed to create " + dir + ": " + err.Error()}
	}
	total := 0
	for _, it := range items {
		total += 8 + len(it.Path) + len(it.Content)
	}
	buf := make([]byte, total)
	pos := 0
	for _, it := range items {
		binary.BigEndian.PutUint32(buf[pos:pos+4], uint32(len(it.Path)))
		binary.BigEndian.PutUint32(buf[pos+4:pos+8], uint32(len(it.Content)))
		pos += 8
		copy(buf[pos:], it.Path)
		pos += len(it.Path)
		copy(buf[pos:], it.Content)
		pos += len(it.Content)
	}
	if reset {
		if err := os.WriteFile(packPath, buf, 0o644); err != nil {
			return MuHostWriteResult{Ok: false, Error: "mu: failed to write " + packPath + ": " + err.Error()}
		}
		return MuHostWriteResult{Ok: true, Error: ""}
	}
	f, err := os.OpenFile(packPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return MuHostWriteResult{Ok: false, Error: "mu: failed to open " + packPath + ": " + err.Error()}
	}
	_, werr := f.Write(buf)
	cerr := f.Close()
	if werr != nil {
		return MuHostWriteResult{Ok: false, Error: "mu: failed to append " + packPath + ": " + werr.Error()}
	}
	if cerr != nil {
		return MuHostWriteResult{Ok: false, Error: "mu: failed to close " + packPath + ": " + cerr.Error()}
	}
	return MuHostWriteResult{Ok: true, Error: ""}
}

func WriteColdCache(packPath string, manifestPath string, modKeys []string, ifaceStrs []string, instsStrs []string, manifestEntries []string) MuHostWriteResult {
	dir := filepath.Dir(packPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return MuHostWriteResult{Ok: false, Error: "mu: failed to create " + dir + ": " + err.Error()}
	}
	n := len(modKeys)
	var wg sync.WaitGroup
	var packErr, manErr string
	wg.Add(2)
	go func() {
		defer wg.Done()
		total := 0
		for i := 0; i < n; i++ {
			kLen := len(modKeys[i]) + 6
			total += 8 + kLen + len(ifaceStrs[i])
			if len(instsStrs[i]) > 0 {
				total += 8 + kLen + len(instsStrs[i])
			}
		}
		buf := make([]byte, total)
		pos := 0
		for i := 0; i < n; i++ {
			mk := modKeys[i]
			ifc := ifaceStrs[i]
			kLen := len(mk) + 6
			binary.BigEndian.PutUint32(buf[pos:pos+4], uint32(kLen))
			binary.BigEndian.PutUint32(buf[pos+4:pos+8], uint32(len(ifc)))
			pos += 8
			copy(buf[pos:], mk)
			pos += len(mk)
			copy(buf[pos:], ".iface")
			pos += 6
			copy(buf[pos:], ifc)
			pos += len(ifc)
			ins := instsStrs[i]
			if len(ins) > 0 {
				binary.BigEndian.PutUint32(buf[pos:pos+4], uint32(kLen))
				binary.BigEndian.PutUint32(buf[pos+4:pos+8], uint32(len(ins)))
				pos += 8
				copy(buf[pos:], mk)
				pos += len(mk)
				copy(buf[pos:], ".insts")
				pos += 6
				copy(buf[pos:], ins)
				pos += len(ins)
			}
		}
		muHostPackCacheMu.Lock()
		muHostPackCachePath = ""
		muHostPackCacheBytes = nil
		muHostPackCacheIndex = nil
		muHostPackCacheMu.Unlock()
		if err := os.WriteFile(packPath, buf, 0o644); err != nil {
			packErr = "mu: failed to write " + packPath + ": " + err.Error()
		}
	}()
	go func() {
		defer wg.Done()
		var sb strings.Builder
		sb.Grow(32 + len(manifestEntries)*256)
		sb.WriteString("mu-externs-v3\n")
		sb.WriteString(strconv.Itoa(len(manifestEntries)))
		for _, e := range manifestEntries {
			sb.WriteByte('\n')
			sb.WriteString(e)
		}
		f, err := os.OpenFile(manifestPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
		if err != nil {
			manErr = "mu: failed to write " + manifestPath + ": " + err.Error()
			return
		}
		_, werr := f.WriteString(sb.String())
		cerr := f.Close()
		if werr != nil {
			manErr = "mu: failed to write " + manifestPath + ": " + werr.Error()
		} else if cerr != nil {
			manErr = "mu: failed to close " + manifestPath + ": " + cerr.Error()
		}
	}()
	wg.Wait()
	if packErr != "" {
		return MuHostWriteResult{Ok: false, Error: packErr}
	}
	if manErr != "" {
		return MuHostWriteResult{Ok: false, Error: manErr}
	}
	return MuHostWriteResult{Ok: true, Error: ""}
}

type muHostAsyncWriteJob struct {
	modName string
	jsonStr string
}

var (
	muHostAsyncOutMu  sync.Mutex
	muHostAsyncOutDir string
	muHostAsyncOutCh  chan muHostAsyncWriteJob
	muHostAsyncOutWg  sync.WaitGroup
	muHostAsyncOutErr string
)

func writeOutputFileSync(outputDir string, modName string, jsonStr string) string {
	modDir := outputDir + "/" + modName
	if err := os.Mkdir(modDir, 0o755); err != nil && !os.IsExist(err) {
		if err2 := os.MkdirAll(modDir, 0o755); err2 != nil {
			return "mu: failed to create " + modDir + ": " + err2.Error()
		}
	}
	outPath := modDir + "/corefn.json"
	if err := os.WriteFile(outPath, []byte(jsonStr), 0o644); err != nil {
		return "mu: failed to write " + outPath + ": " + err.Error()
	}
	return ""
}

func StartAsyncOutputWriter(outputDir string) int64 {
	muHostAsyncOutMu.Lock()
	muHostAsyncOutDir = outputDir
	muHostAsyncOutErr = ""
	muHostAsyncOutCh = make(chan muHostAsyncWriteJob, 256)
	ch := muHostAsyncOutCh
	muHostAsyncOutMu.Unlock()
	_ = os.MkdirAll(outputDir, 0o755)
	writers := 8
	muHostAsyncOutWg.Add(writers)
	for w := 0; w < writers; w++ {
		go func() {
			defer muHostAsyncOutWg.Done()
			for job := range ch {
				if err := writeOutputFileSync(outputDir, job.modName, job.jsonStr); err != "" {
					muHostAsyncOutMu.Lock()
					if muHostAsyncOutErr == "" {
						muHostAsyncOutErr = err
					}
					muHostAsyncOutMu.Unlock()
				}
			}
		}()
	}
	return 1
}

func EnqueueOutputFile(_ int64, modName string, jsonStr string) string {
	ch := muHostAsyncOutCh
	if ch == nil {
		return writeOutputFileSync(muHostAsyncOutDir, modName, jsonStr)
	}
	ch <- muHostAsyncWriteJob{modName: modName, jsonStr: jsonStr}
	return ""
}

func FlushAsyncOutputWriter[A any](_ A) MuHostWriteResult {
	muHostAsyncOutMu.Lock()
	ch := muHostAsyncOutCh
	muHostAsyncOutCh = nil
	muHostAsyncOutMu.Unlock()
	if ch != nil {
		close(ch)
		muHostAsyncOutWg.Wait()
	}
	muHostAsyncOutMu.Lock()
	err := muHostAsyncOutErr
	muHostAsyncOutErr = ""
	muHostAsyncOutMu.Unlock()
	if err != "" {
		return MuHostWriteResult{Ok: false, Error: err}
	}
	return MuHostWriteResult{Ok: true, Error: ""}
}

func Sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func muHostExpandOneGlob(pat string) []string {
	if !strings.ContainsAny(pat, "*?[") {
		return []string{pat}
	}
	if idx := strings.Index(pat, "**"); idx >= 0 {
		prefix := strings.TrimSuffix(pat[:idx], "/")
		if prefix == "" {
			prefix = "."
		}
		suffix := strings.TrimPrefix(pat[idx+2:], "/")
		walkRoot := prefix
		if fi, lerr := os.Lstat(prefix); lerr == nil && (fi.Mode()&os.ModeSymlink) != 0 {
			if resolved, rerr := filepath.EvalSymlinks(prefix); rerr == nil {
				walkRoot = resolved
			}
		}
		hasSlash := strings.Contains(suffix, "/")
		extSuffix := ""
		if !hasSlash && strings.HasPrefix(suffix, "*.") && !strings.ContainsAny(suffix[2:], "*?[") {
			extSuffix = suffix[1:]
		}
		var matched []string
		_ = filepath.WalkDir(walkRoot, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			relPath := path
			if walkRoot != prefix {
				if rel, rerr := filepath.Rel(walkRoot, path); rerr == nil {
					relPath = filepath.Join(prefix, rel)
				}
			}
			if suffix == "" {
				matched = append(matched, relPath)
				return nil
			}
			if extSuffix != "" {
				if strings.HasSuffix(d.Name(), extSuffix) {
					matched = append(matched, relPath)
				}
				return nil
			}
			target := d.Name()
			if hasSlash {
				if rel, rerr := filepath.Rel(prefix, relPath); rerr == nil {
					target = filepath.ToSlash(rel)
				}
			}
			if ok, _ := filepath.Match(suffix, target); ok {
				matched = append(matched, relPath)
			}
			return nil
		})
		sort.Strings(matched)
		return matched
	}
	if matches, err := filepath.Glob(pat); err == nil {
		sort.Strings(matches)
		return matches
	}
	return nil
}

func ExpandGlobs(patterns []string) []string {
	n := len(patterns)
	if n == 0 {
		return []string{}
	}
	perPat := make([][]string, n)
	if n <= 2 {
		for i, pat := range patterns {
			perPat[i] = muHostExpandOneGlob(pat)
		}
	} else {
		workers := runtime.GOMAXPROCS(0) * 2
		if workers > 16 {
			workers = 16
		}
		if workers > n {
			workers = n
		}
		var next atomic.Int64
		var wg sync.WaitGroup
		wg.Add(workers)
		for w := 0; w < workers; w++ {
			go func() {
				defer wg.Done()
				for {
					i := int(next.Add(1) - 1)
					if i >= n {
						return
					}
					perPat[i] = muHostExpandOneGlob(patterns[i])
				}
			}()
		}
		wg.Wait()
	}
	total := 0
	for _, ms := range perPat {
		total += len(ms)
	}
	seen := make(map[string]struct{}, total)
	out := make([]string, 0, total)
	for _, ms := range perPat {
		for _, m := range ms {
			if _, ok := seen[m]; !ok {
				seen[m] = struct{}{}
				out = append(out, m)
			}
		}
	}
	return out
}

func ParMap[A, B any](f func(A) B, xs []A) []B {
	n := len(xs)
	if n == 0 {
		return nil
	}
	if n == 1 {
		return []B{f(xs[0])}
	}
	workers := runtime.GOMAXPROCS(0)
	if workers > n {
		workers = n
	}
	out := make([]B, n)
	var next atomic.Int64
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for {
				i := int(next.Add(1) - 1)
				if i >= n {
					return
				}
				out[i] = f(xs[i])
			}
		}()
	}
	wg.Wait()
	return out
}

func RunDag[Env, Res any](
	_ int64,
	depOffsets []int64,
	depFlat []int64,
	priorities []int64,
	initEnv Env,
	workerFn func(Env, int64) Res,
	commitFn func(Res, Env) Env,
	isErrFn func(Res) bool,
) []Res {
	n := len(priorities)
	if n == 0 {
		return nil
	}
	indegree := make([]int32, n)
	depCount := make([]int32, n)
	for i := 0; i < n; i++ {
		start := int(depOffsets[i])
		end := int(depOffsets[i+1])
		indegree[i] = int32(end - start)
		for k := start; k < end; k++ {
			depCount[depFlat[k]]++
		}
	}
	revOffsets := make([]int32, n+1)
	for i := 0; i < n; i++ {
		revOffsets[i+1] = revOffsets[i] + depCount[i]
	}
	revFlat := make([]int32, revOffsets[n])
	cursor := make([]int32, n)
	copy(cursor, revOffsets[:n])
	for i := 0; i < n; i++ {
		start := int(depOffsets[i])
		end := int(depOffsets[i+1])
		for k := start; k < end; k++ {
			d := depFlat[k]
			revFlat[cursor[d]] = int32(i)
			cursor[d]++
		}
	}
	cpWeight := make([]int64, n)
	for i := n - 1; i >= 0; i-- {
		maxW := int64(0)
		for k := revOffsets[i]; k < revOffsets[i+1]; k++ {
			if w := cpWeight[revFlat[k]]; w > maxW {
				maxW = w
			}
		}
		selfW := priorities[i]
		if selfW < 256 {
			selfW = 256
		}
		cpWeight[i] = selfW + maxW
	}
	ready := make([]int, 0, n)
	heapPush := func(node int) {
		ready = append(ready, node)
		i := len(ready) - 1
		for i > 0 {
			p := (i - 1) >> 1
			if cpWeight[ready[p]] >= cpWeight[ready[i]] {
				break
			}
			ready[p], ready[i] = ready[i], ready[p]
			i = p
		}
	}
	heapPop := func() int {
		top := ready[0]
		last := ready[len(ready)-1]
		ready = ready[:len(ready)-1]
		if len(ready) > 0 {
			ready[0] = last
			i := 0
			sz := len(ready)
			for {
				l := 2*i + 1
				if l >= sz {
					break
				}
				best := l
				r := l + 1
				if r < sz && cpWeight[ready[r]] > cpWeight[ready[l]] {
					best = r
				}
				if cpWeight[ready[i]] >= cpWeight[ready[best]] {
					break
				}
				ready[i], ready[best] = ready[best], ready[i]
				i = best
			}
		}
		return top
	}
	for i := 0; i < n; i++ {
		if indegree[i] == 0 {
			heapPush(i)
		}
	}
	results := make([]Res, n)
	var mu sync.Mutex
	cond := sync.NewCond(&mu)
	sharedEnv := initEnv
	remaining := n
	hadErr := false
	var firstErr Res

	workers := runtime.GOMAXPROCS(0)
	if workers > n {
		workers = n
	}
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for {
				mu.Lock()
				for len(ready) == 0 && remaining > 0 && !hadErr {
					cond.Wait()
				}
				if hadErr || remaining == 0 {
					mu.Unlock()
					return
				}
				node := heapPop()
				snap := sharedEnv
				mu.Unlock()

				res := workerFn(snap, int64(node))
				isErr := isErrFn(res)

				mu.Lock()
				if isErr {
					if !hadErr {
						hadErr = true
						firstErr = res
					}
					cond.Broadcast()
					mu.Unlock()
					return
				}
				results[node] = res
				sharedEnv = commitFn(res, sharedEnv)
				remaining--
				rStart := revOffsets[node]
				rEnd := revOffsets[node+1]
				pushed := 0
				for k := rStart; k < rEnd; k++ {
					dep := int(revFlat[k])
					indegree[dep]--
					if indegree[dep] == 0 {
						heapPush(dep)
						pushed++
					}
				}
				if remaining == 0 || pushed > 1 {
					cond.Broadcast()
				} else if pushed == 1 {
					cond.Signal()
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if hadErr {
		return []Res{firstErr}
	}
	return results
}

type nativePtrMemoEntry[A comparable, B any] struct {
	k A
	v B
}

type nativePtrMemoImpl[A comparable, B any] struct {
	byKey map[A]B
	n     int
	small [4]nativePtrMemoEntry[A, B]
}

type NativePtrMemo struct {
	impl any
}

func NewNativePtrMemo(_ int64) *NativePtrMemo {
	return &NativePtrMemo{}
}

func NativePtrMemoApply[A comparable, B any](m *NativePtrMemo, f func(A) B, v A) B {
	st, ok := m.impl.(*nativePtrMemoImpl[A, B])
	if !ok {
		st = &nativePtrMemoImpl[A, B]{}
		m.impl = st
	}
	if st.byKey != nil {
		if cached, hit := st.byKey[v]; hit {
			return cached
		}
		res := f(v)
		st.byKey[v] = res
		return res
	}
	for i := 0; i < st.n; i++ {
		if st.small[i].k == v {
			return st.small[i].v
		}
	}
	res := f(v)
	if st.byKey != nil {
		st.byKey[v] = res
		return res
	}
	for i := 0; i < st.n; i++ {
		if st.small[i].k == v {
			st.small[i].v = res
			return res
		}
	}
	if st.n < len(st.small) {
		st.small[st.n] = nativePtrMemoEntry[A, B]{k: v, v: res}
		st.n++
		return res
	}
	mp := make(map[A]B, 8)
	for i := 0; i < st.n; i++ {
		mp[st.small[i].k] = st.small[i].v
	}
	mp[v] = res
	st.byKey = mp
	return res
}

type NativeStrInterner struct {
	byStr map[string]string
}

func NewNativeStrInterner(capHint int64) *NativeStrInterner {
	c := int(capHint)
	if c < 16 {
		c = 16
	}
	return &NativeStrInterner{byStr: make(map[string]string, c)}
}

func NativeStrIntern(m *NativeStrInterner, s string) string {
	if id, ok := m.byStr[s]; ok {
		return id
	}
	id := "#" + strconv.Itoa(len(m.byStr))
	m.byStr[s] = id
	return id
}

func JoinStrings(sep string, xs []string) string {
	return strings.Join(xs, sep)
}

func JoinInts(sep string, xs []int64) string {
	n := len(xs)
	if n == 0 {
		return ""
	}
	var sb strings.Builder
	sb.Grow(n * 4)
	sb.WriteString(strconv.FormatInt(xs[0], 10))
	for i := 1; i < n; i++ {
		sb.WriteString(sep)
		sb.WriteString(strconv.FormatInt(xs[i], 10))
	}
	return sb.String()
}

func EscapeJsonString(s string) string {
	needsEscape := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x20 || c == '"' || c == '\\' || (c == 0xED && i+2 < len(s) && s[i+1] >= 0xA0 && s[i+1] <= 0xBF && s[i+2] >= 0x80 && s[i+2] <= 0xBF) {
			needsEscape = true
			break
		}
	}
	if !needsEscape {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + 8)
	const hexChars = "0123456789abcdef"
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if c < 0x20 {
				b.WriteString(`\u00`)
				b.WriteByte(hexChars[c>>4])
				b.WriteByte(hexChars[c&0x0f])
			} else if c == 0xED && i+2 < len(s) && s[i+1] >= 0xA0 && s[i+1] <= 0xBF && s[i+2] >= 0x80 && s[i+2] <= 0xBF {
				cp := (uint32(c&0x0f) << 12) | (uint32(s[i+1]&0x3f) << 6) | uint32(s[i+2]&0x3f)
				b.WriteString(`\u`)
				b.WriteByte(hexChars[(cp>>12)&0x0f])
				b.WriteByte(hexChars[(cp>>8)&0x0f])
				b.WriteByte(hexChars[(cp>>4)&0x0f])
				b.WriteByte(hexChars[cp&0x0f])
				i += 2
			} else {
				b.WriteByte(c)
			}
		}
	}
	return b.String()
}

func EscapeLine(s string) string {
	needs := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' || c == '\n' || c == '\r' || c == '\t' {
			needs = true
			break
		}
	}
	if !needs {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + 8)
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func UnescapeLine(s string) string {
	if strings.IndexByte(s, '\\') < 0 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			switch s[i] {
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case '\\':
				b.WriteByte('\\')
			default:
				b.WriteByte('\\')
				b.WriteByte(s[i])
			}
		} else {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func SplitLines(s string) []string {
	return strings.Split(s, "\n")
}

func ParseNumberImpl(s string) MuHostNumberResult {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return MuHostNumberResult{Ok: false, Value: 0}
	}
	return MuHostNumberResult{Ok: true, Value: v}
}

func ParseHexIntImpl(s string) MuHostIntResult {
	v, err := strconv.ParseInt(s, 16, 64)
	if err != nil {
		return MuHostIntResult{Ok: false, Value: 0}
	}
	return MuHostIntResult{Ok: true, Value: v}
}

func muHostWriteWTF8CodePoint(b *strings.Builder, cp int64) {
	if cp >= 0xD800 && cp <= 0xDFFF {
		b.WriteByte(byte(0xE0 | (cp >> 12)))
		b.WriteByte(byte(0x80 | ((cp >> 6) & 0x3F)))
		b.WriteByte(byte(0x80 | (cp & 0x3F)))
		return
	}
	b.WriteRune(rune(cp))
}

func CharFromCode(code int64) string {
	if code >= 0xD800 && code <= 0xDFFF {
		return string([]byte{
			byte(0xE0 | (code >> 12)),
			byte(0x80 | ((code >> 6) & 0x3F)),
			byte(0x80 | (code & 0x3F)),
		})
	}
	return string(rune(code))
}

type MuHostCodePoints struct {
	src     string
	isASCII bool
	runes   []rune
}

func NewNativeCodePoints(s string) *MuHostCodePoints {
	isASCII := true
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			isASCII = false
			break
		}
	}
	if isASCII {
		return &MuHostCodePoints{src: s, isASCII: true}
	}
	return &MuHostCodePoints{src: s, isASCII: false, runes: []rune(s)}
}

func NativeCodePointsArray(ncp *MuHostCodePoints) []int64 {
	if ncp.isASCII {
		s := ncp.src
		out := make([]int64, len(s))
		for i := 0; i < len(s); i++ {
			out[i] = int64(s[i])
		}
		return out
	}
	rs := ncp.runes
	out := make([]int64, len(rs))
	for i, r := range rs {
		out[i] = int64(r)
	}
	return out
}

func NativeCodePointsSlice(ncp *MuHostCodePoints, start int64, end int64) string {
	if ncp.isASCII {
		n := int64(len(ncp.src))
		if start < 0 {
			start = 0
		}
		if end > n {
			end = n
		}
		if start >= end {
			return ""
		}
		return strings.Clone(ncp.src[start:end])
	}
	n := int64(len(ncp.runes))
	if start < 0 {
		start = 0
	}
	if end > n {
		end = n
	}
	if start >= end {
		return ""
	}
	return string(ncp.runes[start:end])
}

func CodePointsToString(cps []int64) string {
	if len(cps) == 0 {
		return ""
	}
	isASCII := true
	for _, cp := range cps {
		if cp >= 0x80 || cp < 0 {
			isASCII = false
			break
		}
	}
	if isASCII {
		buf := make([]byte, len(cps))
		for i, cp := range cps {
			buf[i] = byte(cp)
		}
		return string(buf)
	}
	var b strings.Builder
	b.Grow(len(cps) * 2)
	for i := 0; i < len(cps); i++ {
		cp := cps[i]
		if cp >= 0xD800 && cp <= 0xDBFF && i+1 < len(cps) {
			next := cps[i+1]
			if next >= 0xDC00 && next <= 0xDFFF {
				b.WriteRune(rune(0x10000 + ((cp - 0xD800) << 10) + (next - 0xDC00)))
				i++
				continue
			}
		}
		muHostWriteWTF8CodePoint(&b, cp)
	}
	return b.String()
}

func IsUnicodeLower(cp int64) bool {
	r := rune(cp)
	return unicode.IsLower(r) || unicode.Is(unicode.Lm, r) || unicode.Is(unicode.Lo, r)
}

func IsUnicodeUpper(cp int64) bool {
	r := rune(cp)
	return unicode.IsUpper(r) || unicode.IsTitle(r)
}

func IsUnicodeOp(cp int64) bool {
	r := rune(cp)
	return unicode.IsSymbol(r) || unicode.IsPunct(r)
}

func BuildDagPlan(names []string, depCsvs []string) MuHostDagPlan {
	n := len(names)
	if n == 0 {
		return MuHostDagPlan{Order: []int64{}, DepOffsets: []int64{0}, DepFlat: []int64{}}
	}
	nameToIdx := make(map[string]int, n)
	for i, name := range names {
		nameToIdx[name] = i
	}
	indegree := make([]int32, n)
	revCount := make([]int32, n)
	seen := make([]int32, n)
	localDeps := make([]int32, 0, n*8)
	localOffs := make([]int32, n+1)
	for i := 0; i < n; i++ {
		stamp := int32(i + 1)
		seen[i] = stamp
		csv := depCsvs[i]
		start := 0
		for pos := 0; pos <= len(csv); pos++ {
			if pos == len(csv) || csv[pos] == ',' {
				if pos > start {
					depName := csv[start:pos]
					if dIdx, ok := nameToIdx[depName]; ok && seen[dIdx] != stamp {
						seen[dIdx] = stamp
						localDeps = append(localDeps, int32(dIdx))
						indegree[i]++
						revCount[dIdx]++
					}
				}
				start = pos + 1
			}
		}
		localOffs[i+1] = int32(len(localDeps))
	}
	revOffs := make([]int32, n+1)
	for i := 0; i < n; i++ {
		revOffs[i+1] = revOffs[i] + revCount[i]
	}
	revFlat := make([]int32, revOffs[n])
	cursor := make([]int32, n)
	copy(cursor, revOffs[:n])
	for i := 0; i < n; i++ {
		for k := localOffs[i]; k < localOffs[i+1]; k++ {
			d := localDeps[k]
			revFlat[cursor[d]] = int32(i)
			cursor[d]++
		}
	}
	ready := make([]int, 0, n)
	heapPush := func(idx int) {
		ready = append(ready, idx)
		i := len(ready) - 1
		for i > 0 {
			p := (i - 1) >> 1
			if names[ready[p]] <= names[ready[i]] {
				break
			}
			ready[p], ready[i] = ready[i], ready[p]
			i = p
		}
	}
	heapPop := func() int {
		top := ready[0]
		last := ready[len(ready)-1]
		ready = ready[:len(ready)-1]
		if len(ready) > 0 {
			ready[0] = last
			i := 0
			sz := len(ready)
			for {
				l := 2*i + 1
				if l >= sz {
					break
				}
				best := l
				r := l + 1
				if r < sz && names[ready[r]] < names[ready[l]] {
					best = r
				}
				if names[ready[i]] <= names[ready[best]] {
					break
				}
				ready[i], ready[best] = ready[best], ready[i]
				i = best
			}
		}
		return top
	}
	for i := 0; i < n; i++ {
		if indegree[i] == 0 {
			heapPush(i)
		}
	}
	order := make([]int64, 0, n)
	posInOrder := make([]int64, n)
	for len(ready) > 0 {
		u := heapPop()
		posInOrder[u] = int64(len(order))
		order = append(order, int64(u))
		for k := revOffs[u]; k < revOffs[u+1]; k++ {
			v := int(revFlat[k])
			indegree[v]--
			if indegree[v] == 0 {
				heapPush(v)
			}
		}
	}
	if len(order) < n {
		return MuHostDagPlan{Order: []int64{-1}, DepOffsets: []int64{0}, DepFlat: []int64{}}
	}
	dagOffs := make([]int64, n+1)
	dagFlat := make([]int64, 0, len(localDeps))
	for newIdx := 0; newIdx < n; newIdx++ {
		origIdx := int(order[newIdx])
		for k := localOffs[origIdx]; k < localOffs[origIdx+1]; k++ {
			dagFlat = append(dagFlat, posInOrder[localDeps[k]])
		}
		dagOffs[newIdx+1] = int64(len(dagFlat))
	}
	return MuHostDagPlan{Order: order, DepOffsets: dagOffs, DepFlat: dagFlat}
}

func ComputeAncestors(depOffsets []int64, depFlat []int64, seeds []int64) []bool {
	n := len(depOffsets) - 1
	if n <= 0 {
		return nil
	}
	visited := make([]bool, n)
	stack := make([]int, 0, len(seeds)*2+16)
	for _, s := range seeds {
		idx := int(s)
		if idx >= 0 && idx < n && !visited[idx] {
			visited[idx] = true
			stack = append(stack, idx)
		}
	}
	for len(stack) > 0 {
		u := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		start := int(depOffsets[u])
		end := int(depOffsets[u+1])
		for k := start; k < end; k++ {
			d := int(depFlat[k])
			if d >= 0 && d < n && !visited[d] {
				visited[d] = true
				stack = append(stack, d)
			}
		}
	}
	return visited
}

var (
	goPrewarmMu     sync.Mutex
	goPrewarmNextID int64 = 1
	goPrewarmDone         = map[int64]chan struct{}{}
)

var runtimeCoreStdPkgs = []string{
	"bytes", "context", "encoding/binary", "fmt", "io", "math", "math/bits",
	"os", "reflect", "runtime", "slices", "sort", "strconv",
	"strings", "sync", "sync/atomic", "time", "unicode/utf8",
}

func scanGoFileImports(path string, out map[string]struct{}) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	lines := strings.Split(string(data), "\n")
	for _, rawLine := range lines {
		t := strings.TrimSpace(rawLine)
		if t == "" {
			continue
		}
		if t == "//go:build ignore" || t == "// +build ignore" {
			return
		}
		if !strings.HasPrefix(t, "//") {
			break
		}
	}
	inBlock := false
	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if idx := strings.Index(line, "//"); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "import (") {
			inBlock = true
			continue
		}
		if inBlock && line == ")" {
			inBlock = false
			continue
		}
		if !inBlock && !strings.HasPrefix(line, "import ") {
			continue
		}
		q1 := strings.IndexByte(line, '"')
		if q1 < 0 {
			continue
		}
		rest := line[q1+1:]
		q2 := strings.IndexByte(rest, '"')
		if q2 <= 0 {
			continue
		}
		out[rest[:q2]] = struct{}{}
	}
}

func scanGoDirImports(dir string, skipAbs string, out map[string]struct{}) {
	if dir == "" {
		return
	}
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "output" || name == "node_modules" {
				return filepath.SkipDir
			}
			if skipAbs != "" {
				if absP, absErr := filepath.Abs(p); absErr == nil && absP == skipAbs {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") {
			scanGoFileImports(p, out)
		}
		return nil
	})
}

func discoverLocalSpagoPackageDirs() []string {
	data, err := os.ReadFile("spago.yaml")
	if err != nil {
		return nil
	}
	var dirs []string
	for _, rawLine := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(rawLine)
		if !strings.HasPrefix(line, "path:") {
			continue
		}
		val := strings.TrimSpace(strings.TrimPrefix(line, "path:"))
		val = strings.Trim(val, "\"'")
		if val != "" {
			dirs = append(dirs, filepath.Join(val, "src"))
		}
	}
	return dirs
}

func isAllowedPrewarmPkg(imp string, allowedMods map[string]string, allowStd bool) bool {
	if imp == "" || imp == "C" || imp == "unsafe" || strings.HasPrefix(imp, "gopurs/") || strings.HasPrefix(imp, ".") {
		return false
	}
	firstSeg := imp
	if slash := strings.IndexByte(imp, '/'); slash >= 0 {
		firstSeg = imp[:slash]
	}
	if !strings.ContainsRune(firstSeg, '.') {
		// Pure Go standard library package (exclude internal/vendor).
		return allowStd && !strings.HasPrefix(imp, "internal/") && !strings.HasPrefix(imp, "vendor/")
	}
	for mod := range allowedMods {
		if imp == mod || strings.HasPrefix(imp, mod+"/") {
			return true
		}
	}
	return false
}

// StartGoDepsPrewarm launches a one-shot background `go build` of external & stdlib
// packages into the caller's active GOCACHE on cold builds (when output/main/main.go
// does not yet exist) so they overlap with mu + PBO + Go codegen.
func StartGoDepsPrewarm(outputDir string, ffiDir string, devMode bool) int64 {
	if _, err := os.Stat(filepath.Join(outputDir, "main", "main.go")); err == nil {
		return 0
	}
	modBytes, err := os.ReadFile(filepath.Join(outputDir, "go.mod"))
	if err != nil {
		return 0
	}
	allowedMods := parseGoModRequires(string(modBytes))
	directImps := make(map[string]struct{}, 64)
	for _, p := range runtimeCoreStdPkgs {
		directImps[p] = struct{}{}
	}
	skipOutputAbs, _ := filepath.Abs(outputDir)
	scanGoDirImports(ffiDir, skipOutputAbs, directImps)
	scanGoDirImports("src", skipOutputAbs, directImps)
	scanGoDirImports("test", skipOutputAbs, directImps)
	pkgSet := make(map[string]struct{}, len(directImps)+32)
	for imp := range directImps {
		if isAllowedPrewarmPkg(imp, allowedMods, true) {
			pkgSet[imp] = struct{}{}
		}
	}
	// Scan local spago package dirs for third-party modules pinned in go.mod so
	// they prewarm during mu + PBO instead of stalling go build. Do not prewarm
	// unrelated Go stdlib packages from unused FFI files (e.g. net/http, os/exec).
	if len(allowedMods) > 0 {
		depImps := make(map[string]struct{}, 64)
		for _, srcDir := range discoverLocalSpagoPackageDirs() {
			scanGoDirImports(srcDir, skipOutputAbs, depImps)
		}
		for imp := range depImps {
			if isAllowedPrewarmPkg(imp, allowedMods, false) {
				pkgSet[imp] = struct{}{}
			}
		}
	}
	if len(pkgSet) == 0 {
		return 0
	}
	pkgs := make([]string, 0, len(pkgSet))
	for imp := range pkgSet {
		pkgs = append(pkgs, imp)
	}
	sort.Strings(pkgs)
	pWorkers := "8"
	if len(pkgs) > 24 {
		pWorkers = "4"
	}
	args := []string{"build", "-buildvcs=false", "-pgo=off", "-p=" + pWorkers}
	if devMode {
		args = append(args, "-gcflags=all=-N -l")
	}
	args = append(args, pkgs...)
	cmd := exec.Command("go", args...)
	cmd.Dir = outputDir
	if err := cmd.Start(); err != nil {
		return 0
	}
	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()
	goPrewarmMu.Lock()
	tok := goPrewarmNextID
	goPrewarmNextID++
	goPrewarmDone[tok] = done
	goPrewarmMu.Unlock()
	return tok
}

func WaitGoDepsPrewarm(tok int64) {
	if tok <= 0 {
		return
	}
	goPrewarmMu.Lock()
	done, ok := goPrewarmDone[tok]
	if ok {
		delete(goPrewarmDone, tok)
	}
	goPrewarmMu.Unlock()
	if ok && done != nil {
		<-done
	}
}

type goBuildStamp struct {
	Key    string `json:"k"`
	AbsOut string `json:"o"`
	Size   int64  `json:"s"`
	Token  string `json:"t"`
}

func computeGoBuildKey(outputDir string, absOut string, devMode bool) string {
	digestPath := filepath.Join(outputDir, ".gopurs-cache", "outputs-digest-v1")
	if devMode {
		digestPath = filepath.Join(outputDir, ".gopurs-cache", "profiles", "dev", "outputs-digest-v1")
	}
	outDigest, err := os.ReadFile(digestPath)
	if err != nil {
		return ""
	}
	trimmed := strings.TrimSpace(string(outDigest))
	if len(trimmed) != 64 {
		return ""
	}
	goMod, err := os.ReadFile(filepath.Join(outputDir, "go.mod"))
	if err != nil {
		return ""
	}
	goSum, _ := os.ReadFile(filepath.Join(outputDir, "go.sum"))
	h := sha256.New()
	h.Write([]byte("go-build-v1\x00"))
	h.Write([]byte(trimmed))
	h.Write([]byte{0})
	if devMode {
		h.Write([]byte("dev\x00"))
	} else {
		h.Write([]byte("rel\x00"))
	}
	h.Write([]byte(absOut))
	h.Write([]byte{0})
	h.Write(goMod)
	h.Write([]byte{0})
	h.Write(goSum)
	return hex.EncodeToString(h.Sum(nil))
}

var (
	goBuildPFlagOnce sync.Once
	goBuildPFlag     string
)

// On hybrid Apple Silicon CPUs (P-cores + E-cores), capping `go build -p` to the
// performance-core count avoids scheduling heavy `go tool compile` jobs on slower
// E-cores and reduces APFS/GOCACHE lock contention on large multi-package builds.
func goBuildParallelFlag() string {
	goBuildPFlagOnce.Do(func() {
		if runtime.GOOS != "darwin" {
			return
		}
		out, err := exec.Command("/usr/sbin/sysctl", "-n", "hw.perflevel0.logicalcpu").Output()
		if err != nil {
			return
		}
		pCores, err := strconv.Atoi(strings.TrimSpace(string(out)))
		if err != nil || pCores <= 0 || pCores >= runtime.NumCPU() {
			return
		}
		goBuildPFlag = "-p=" + strconv.Itoa(pCores)
	})
	return goBuildPFlag
}

func RunGoBuild(outputDir string, outBin string, devMode bool) MuHostWriteResult {
	absOut, err := filepath.Abs(outBin)
	if err != nil {
		return MuHostWriteResult{Ok: false, Error: "invalid output binary path: " + err.Error()}
	}
	if mkErr := os.MkdirAll(filepath.Dir(absOut), 0o755); mkErr != nil {
		return MuHostWriteResult{Ok: false, Error: "failed to create output binary directory: " + mkErr.Error()}
	}
	stampPath := filepath.Join(outputDir, ".gopurs-cache", "go-build-stamp-v1.json")
	buildKey := computeGoBuildKey(outputDir, absOut, devMode)
	if buildKey != "" {
		if raw, rErr := os.ReadFile(stampPath); rErr == nil {
			var prev goBuildStamp
			if json.Unmarshal(raw, &prev) == nil && prev.Key == buildKey && prev.AbsOut == absOut && prev.Token != "" {
				if info, sErr := os.Stat(absOut); sErr == nil && info.Mode().IsRegular() &&
					info.Size() == prev.Size && statFileToken(absOut, info) == prev.Token {
					if os.Getenv("GOPURS_QUIET") != "1" {
						fmt.Fprintf(os.Stderr, "[gopurs] go build: 0 ms (cached binary)\n")
					}
					return MuHostWriteResult{Ok: true, Error: ""}
				}
			}
		}
	}
	args := []string{"build", "-buildvcs=false", "-pgo=off"}
	if pFlag := goBuildParallelFlag(); pFlag != "" {
		args = append(args, pFlag)
	}
	if devMode {
		args = append(args, "-gcflags=all=-N -l", "-ldflags=-s -w")
	}
	args = append(args, "-o", absOut, "./main")
	t0 := time.Now()
	cmd := exec.Command("go", args...)
	cmd.Dir = outputDir
	out, runErr := cmd.CombinedOutput()
	if os.Getenv("GOPURS_QUIET") != "1" {
		fmt.Fprintf(os.Stderr, "[gopurs] go build: %d ms\n", time.Since(t0).Milliseconds())
	}
	if runErr != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = runErr.Error()
		}
		return MuHostWriteResult{Ok: false, Error: "go build failed:\n" + msg}
	}
	if buildKey != "" {
		if info, sErr := os.Stat(absOut); sErr == nil && info.Mode().IsRegular() {
			if tok := statFileToken(absOut, info); tok != "" {
				if raw, mErr := json.Marshal(goBuildStamp{
					Key:    buildKey,
					AbsOut: absOut,
					Size:   info.Size(),
					Token:  tok,
				}); mErr == nil {
					_ = os.WriteFile(stampPath, raw, 0o600)
				}
			}
		}
	}
	return MuHostWriteResult{Ok: true, Error: ""}
}

type FastSpagoResult struct {
	CensorWarnings []string
	Files          []string
	GoModMatched   bool
	Ok             bool
	PackageDirs    []string
}

type fastSpagoDisk struct {
	Schema         int      `json:"s"`
	ScopeKey       string   `json:"k"`
	IncludeTests   bool     `json:"t"`
	PackageName    string   `json:"p"`
	YamlStamp      string   `json:"y"`
	LockStamp      string   `json:"l"`
	GoModStamp     string   `json:"g"`
	PackageDirs    []string `json:"d"`
	CensorWarnings []string `json:"c"`
	Files          []string `json:"f"`
}

func fileStampToken(path string) string {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	tok := statFileToken(path, info)
	if tok == "" {
		return ""
	}
	return strconv.FormatInt(info.Size(), 10) + ":" + tok
}

func TryFastSpagoScope(cachePath, scopePath, scopeKey, spagoYaml, spagoLock, goModPath string, includeTests bool, pkgName string) FastSpagoResult {
	empty := FastSpagoResult{Ok: false, Files: []string{}, PackageDirs: []string{}, CensorWarnings: []string{}, GoModMatched: false}
	if scopeKey == "" {
		return empty
	}
	scopeBytes, err := os.ReadFile(scopePath)
	if err != nil || string(scopeBytes) != scopeKey {
		return empty
	}
	raw, err := os.ReadFile(cachePath)
	if err != nil {
		return empty
	}
	var disk fastSpagoDisk
	if json.Unmarshal(raw, &disk) != nil || disk.Schema != 1 || disk.ScopeKey != scopeKey ||
		disk.IncludeTests != includeTests || disk.PackageName != pkgName || len(disk.Files) == 0 {
		return empty
	}
	yStamp := fileStampToken(spagoYaml)
	lStamp := fileStampToken(spagoLock)
	if yStamp == "" || lStamp == "" || yStamp != disk.YamlStamp || lStamp != disk.LockStamp {
		return empty
	}
	goModMatched := disk.GoModStamp != "" && fileStampToken(goModPath) == disk.GoModStamp
	if disk.PackageDirs == nil {
		disk.PackageDirs = []string{}
	}
	if disk.CensorWarnings == nil {
		disk.CensorWarnings = []string{}
	}
	return FastSpagoResult{
		CensorWarnings: disk.CensorWarnings,
		Files:          disk.Files,
		GoModMatched:   goModMatched,
		Ok:             true,
		PackageDirs:    disk.PackageDirs,
	}
}

func SaveFastSpagoScope(cachePath, scopeKey, spagoYaml, spagoLock, goModPath string, includeTests bool, pkgName string, packageDirs, censorWarnings, files []string) MuHostWriteResult {
	if scopeKey == "" || len(files) == 0 {
		return MuHostWriteResult{Ok: true, Error: ""}
	}
	yStamp := fileStampToken(spagoYaml)
	lStamp := fileStampToken(spagoLock)
	if yStamp == "" || lStamp == "" {
		return MuHostWriteResult{Ok: true, Error: ""}
	}
	disk := fastSpagoDisk{
		Schema:         1,
		ScopeKey:       scopeKey,
		IncludeTests:   includeTests,
		PackageName:    pkgName,
		YamlStamp:      yStamp,
		LockStamp:      lStamp,
		GoModStamp:     fileStampToken(goModPath),
		PackageDirs:    packageDirs,
		CensorWarnings: censorWarnings,
		Files:          files,
	}
	raw, err := json.Marshal(disk)
	if err != nil {
		return MuHostWriteResult{Ok: false, Error: err.Error()}
	}
	_ = os.MkdirAll(filepath.Dir(cachePath), 0o755)
	if err := os.WriteFile(cachePath, raw, 0o644); err != nil {
		return MuHostWriteResult{Ok: false, Error: err.Error()}
	}
	return MuHostWriteResult{Ok: true, Error: ""}
}
