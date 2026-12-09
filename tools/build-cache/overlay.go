package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const packageOverlayFormat = "gopurs/go-package-overlay-v1"
const packageBundleName = "0_gopurs_package.go"
const sourceMarker = "// gopurs-source-v1: "
const sourceEndMarker = "// gopurs-source-end-v1"

type packageOverlayRecord struct {
	Format          string   `json:"format"`
	PlanHash        string   `json:"planHash"`
	Module          string   `json:"moduleName"`
	SourcePath      string   `json:"sourcePath"`
	Package         string   `json:"package"`
	OriginalPackage string   `json:"originalPackage"`
	Symbols         []string `json:"symbols"`
}

func packageOverlayEnabled() bool {
	return os.Getenv("GOPURS_GO_PACKAGE_OVERLAY") == "1"
}

func readOverlayRecord(cache string) *packageOverlayRecord {
	data, err := os.ReadFile(filepath.Join(cache, "go-packages", "plan-v1", "overlay.json"))
	if err != nil {
		return nil
	}
	var record packageOverlayRecord
	if strictJSON(data, &record) != nil || record.Format != packageOverlayFormat || !digestPattern.MatchString(record.PlanHash) {
		return nil
	}
	return &record
}

type overlaySection struct {
	path   string
	source string
	names  map[string]bool
}

type overlayBundle struct {
	file        packagePlanFile
	packageName string
	source      string
	imports     map[string]string // import path -> effective alias
	aliases     map[string]string // effective alias -> generated package
	sections    []overlaySection
	coalesced   bool
}

type overlayIndex struct {
	bundles        map[string]*overlayBundle
	order          []string
	packageSymbols map[string]map[string]string
	exported       map[string]string
	sections       map[string][]overlaySectionRef
}

type overlaySectionRef struct {
	bundle  *overlayBundle
	section overlaySection
}

func extractSourceSections(source string) ([]overlaySection, error) {
	sections := []overlaySection{}
	position := 0
	for {
		start := strings.Index(source[position:], sourceMarker)
		if start < 0 {
			break
		}
		start += position
		lineEnd := strings.IndexByte(source[start:], '\n')
		if lineEnd < 0 {
			return nil, fmt.Errorf("unterminated Go source marker")
		}
		lineEnd += start
		encoded := strings.TrimSpace(source[start+len(sourceMarker) : lineEnd])
		decoded, err := hex.DecodeString(encoded)
		if err != nil || len(decoded) == 0 {
			return nil, fmt.Errorf("invalid Go source marker")
		}
		name := string(decoded)
		if strings.ContainsAny(name, "/\\\x00") || name == "." || name == ".." {
			return nil, fmt.Errorf("invalid Go source marker path: %s", name)
		}
		bodyStart := lineEnd + 1
		end := strings.Index(source[bodyStart:], sourceEndMarker)
		if end < 0 {
			return nil, fmt.Errorf("missing Go source end marker")
		}
		end += bodyStart
		sections = append(sections, overlaySection{path: name, source: source[bodyStart:end]})
		position = end + len(sourceEndMarker)
	}
	return sections, nil
}

// scanTopLevelNames is deliberately syntactic. The caller parses only the
// changed module; a whole-program AST walk would dominate the skipped planner.
// Braces in strings and comments are ignored so a column-zero local variable
// inside a function is not mistaken for a package declaration.
func scanTopLevelNames(source string) map[string]bool {
	names := map[string]bool{}
	depth, state, group := 0, 0, ""
	atLineStart := true
	process := func(line string) {
		if group != "" {
			if strings.HasPrefix(line, ")") {
				group = ""
				return
			}
			if line == "" || (line[0] != '\t' && line[0] != ' ') {
				return
			}
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "//") {
				return
			}
			for _, field := range strings.Split(trimmed, ",") {
				name := field
				if index := strings.IndexAny(name, " \t=[]"); index >= 0 {
					name = name[:index]
				}
				if name != "" && name != "_" {
					names[name] = true
				}
			}
			return
		}
		keyword := ""
		for _, candidate := range []string{"func", "type", "var", "const"} {
			if strings.HasPrefix(line, candidate+" ") {
				keyword = candidate
				break
			}
		}
		if keyword == "" {
			return
		}
		rest := strings.TrimSpace(line[len(keyword):])
		if rest == "(" {
			group = keyword
			return
		}
		if keyword == "func" && strings.HasPrefix(rest, "(") {
			return
		}
		first := rest
		if index := strings.IndexAny(first, " \t(["); index >= 0 {
			first = first[:index]
		}
		for _, field := range strings.Split(first, ",") {
			name := strings.TrimSpace(field)
			if name != "" && name != "_" {
				names[name] = true
			}
		}
	}
	for i := 0; i < len(source); {
		character := source[i]
		if atLineStart && state == 0 && depth == 0 {
			end := strings.IndexByte(source[i:], '\n')
			line := source[i:]
			if end >= 0 {
				line = source[i : i+end]
			}
			process(line)
			atLineStart = false
		}
		switch state {
		case 0:
			switch {
			case character == '/' && i+1 < len(source) && source[i+1] == '/':
				state, i = 1, i+2
				continue
			case character == '/' && i+1 < len(source) && source[i+1] == '*':
				state, i = 2, i+2
				continue
			case character == '"':
				state = 3
			case character == '`':
				state = 4
			case character == '\'':
				state = 5
			case character == '{':
				depth++
			case character == '}':
				if depth > 0 {
					depth--
				}
			case character == '\n':
				atLineStart = true
			}
		case 1:
			if character == '\n' {
				state, atLineStart = 0, true
			}
		case 2:
			if character == '*' && i+1 < len(source) && source[i+1] == '/' {
				state, i = 0, i+2
				continue
			}
		case 3, 5:
			if character == '\\' {
				i++
			} else if (state == 3 && character == '"') || (state == 5 && character == '\'') {
				state = 0
			}
		case 4:
			if character == '`' {
				state = 0
			}
		}
		i++
	}
	return names
}

func parseBundleImports(source []byte, packageName string) (map[string]string, map[string]string, error) {
	file, err := parser.ParseFile(token.NewFileSet(), "bundle.go", source, parser.ImportsOnly)
	if err != nil {
		return nil, nil, err
	}
	if file.Name.Name != packageName {
		return nil, nil, fmt.Errorf("bundle package mismatch: %s", packageName)
	}
	imports := map[string]string{}
	aliases := map[string]string{}
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, nil, err
		}
		alias := ""
		if spec.Name != nil {
			alias = spec.Name.Name
		} else {
			alias = path[strings.LastIndex(path, "/")+1:]
		}
		imports[path] = alias
		if generated, ok := strings.CutPrefix(path, "gopurs/output/purescript/"); ok && !strings.ContainsAny(generated, "/\\") {
			aliases[alias] = generated
		}
	}
	return imports, aliases, nil
}

type overlayNamesCacheFile struct {
	Schema  int                            `json:"schema"`
	Entries map[string]map[string][]string `json:"entries"` // file.SHA256 -> sectionPath -> sorted top-level names
}

func loadOverlayNamesCache(cacheDir string) map[string]map[string][]string {
	if cacheDir == "" || statCacheDisabled() {
		return nil
	}
	raw, err := os.ReadFile(filepath.Join(cacheDir, "go-packages", "plan-v1", "overlay-names-v1.json"))
	if err != nil {
		return nil
	}
	var disk overlayNamesCacheFile
	if json.Unmarshal(raw, &disk) != nil || disk.Schema != 1 || disk.Entries == nil {
		return nil
	}
	return disk.Entries
}

func saveOverlayNamesCache(cacheDir string, entries map[string]map[string][]string) {
	if cacheDir == "" || len(entries) == 0 || statCacheDisabled() {
		return
	}
	if encoded, err := json.Marshal(overlayNamesCacheFile{Schema: 1, Entries: entries}); err == nil {
		dir := filepath.Join(cacheDir, "go-packages", "plan-v1")
		_ = os.MkdirAll(dir, 0700)
		_ = atomicReplaceFileFast(filepath.Join(dir, "overlay-names-v1.json"), encoded, 0600)
	}
}

func loadOverlayIndex(result *packagePlanResult, sources map[string]verifiedPackageFile, overlayPackage string) (*overlayIndex, error) {
	return loadOverlayIndexCached("", result, sources, overlayPackage, "")
}

type sourceBundlesCacheFile struct {
	Schema   int                 `json:"schema"`
	PlanHash string              `json:"planHash"`
	FilesKey string              `json:"filesKey"`
	Bundles  map[string][]string `json:"bundles"`
}

func sourceBundlesFilesKey(files []packagePlanFile) string {
	parts := make([]string, 0, len(files)*3)
	for _, f := range files {
		parts = append(parts, f.Path, f.Kind, f.SHA256)
	}
	return Key("source-bundles-v1", parts...)
}

func scanBundleMarkerSources(data []byte) []string {
	text := string(data)
	seen := map[string]bool{}
	var out []string
	pos := 0
	for {
		idx := strings.Index(text[pos:], sourceMarker)
		if idx < 0 {
			break
		}
		start := pos + idx
		lineEnd := strings.IndexByte(text[start:], '\n')
		if lineEnd < 0 {
			break
		}
		lineEnd += start
		encoded := strings.TrimSpace(text[start+len(sourceMarker) : lineEnd])
		if decoded, err := hex.DecodeString(encoded); err == nil && len(decoded) > 0 {
			name := string(decoded)
			if !seen[name] {
				seen[name] = true
				out = append(out, name)
			}
		}
		pos = lineEnd + 1
	}
	return out
}

func loadSourceBundlesCache(cacheDir string, result *packagePlanResult) map[string][]string {
	if cacheDir == "" || result == nil {
		return nil
	}
	raw, err := os.ReadFile(filepath.Join(cacheDir, "go-packages", "plan-v1", "source-bundles-v1.json"))
	if err != nil {
		return nil
	}
	var disk sourceBundlesCacheFile
	if json.Unmarshal(raw, &disk) != nil || disk.Schema != 1 || disk.PlanHash != result.PlanHash ||
		disk.FilesKey != sourceBundlesFilesKey(result.Files) || disk.Bundles == nil {
		return nil
	}
	return disk.Bundles
}

func saveSourceBundlesCache(cacheDir string, result *packagePlanResult, bundles map[string][]string) {
	if cacheDir == "" || result == nil || len(bundles) == 0 {
		return
	}
	disk := sourceBundlesCacheFile{
		Schema:   1,
		PlanHash: result.PlanHash,
		FilesKey: sourceBundlesFilesKey(result.Files),
		Bundles:  bundles,
	}
	if encoded, err := json.Marshal(disk); err == nil {
		dir := filepath.Join(cacheDir, "go-packages", "plan-v1")
		_ = os.MkdirAll(dir, 0700)
		_ = atomicReplaceFileFast(filepath.Join(dir, "source-bundles-v1.json"), encoded, 0600)
	}
}

func updateSourceBundlesCacheOnPublish(stage, cacheDir, outputDir string) {
	planDir := filepath.Join(cacheDir, "go-packages", "plan-v1")
	result, err := readPackagePlan(filepath.Join(stage, "package-result.json"))
	if err != nil {
		result, err = readPackagePlan(filepath.Join(planDir, "result.json"))
		if err != nil {
			return
		}
	}
	filesKey := sourceBundlesFilesKey(result.Files)
	existingPath := filepath.Join(planDir, "source-bundles-v1.json")
	var prev sourceBundlesCacheFile
	hasPrev := false
	if raw, rErr := os.ReadFile(existingPath); rErr == nil {
		if json.Unmarshal(raw, &prev) == nil && prev.Schema == 1 && prev.Bundles != nil {
			if prev.PlanHash == result.PlanHash && prev.FilesKey == filesKey {
				return
			}
			hasPrev = true
		}
	}
	// If this was an in-place section update (most files ReusePublished == true),
	// preserve existing bundle mappings for unchanged files and only rescan updated ones.
	reusedCount := 0
	var changedIndices []int
	for i, f := range result.Files {
		if f.Kind != "package" {
			continue
		}
		if f.ReusePublished {
			reusedCount++
		} else {
			changedIndices = append(changedIndices, i)
		}
	}
	if hasPrev && reusedCount > 0 && len(changedIndices) <= 8 {
		changedSet := make(map[string]bool, len(changedIndices))
		for _, idx := range changedIndices {
			changedSet[result.Files[idx].Path] = true
		}
		updated := make(map[string][]string, len(prev.Bundles))
		for src, paths := range prev.Bundles {
			var kept []string
			for _, bp := range paths {
				if !changedSet[bp] {
					kept = append(kept, bp)
				}
			}
			if len(kept) > 0 {
				updated[src] = kept
			}
		}
		ok := true
		for _, idx := range changedIndices {
			f := result.Files[idx]
			p := filepath.Join(outputDir, "purescript", filepath.FromSlash(f.Path))
			data, rErr := os.ReadFile(p)
			if rErr != nil {
				ok = false
				break
			}
			if filepath.Base(f.Path) == packageBundleName {
				for _, src := range scanBundleMarkerSources(data) {
					updated[src] = append(updated[src], f.Path)
				}
			} else {
				src := filepath.Base(f.Path)
				updated[src] = append(updated[src], f.Path)
			}
		}
		if ok {
			saveSourceBundlesCache(cacheDir, result, updated)
			return
		}
	}
	perFile := make([][]string, len(result.Files))
	scanErr := boundedEach(len(result.Files), func(i int) error {
		f := result.Files[i]
		if f.Kind != "package" {
			return nil
		}
		if filepath.Base(f.Path) != packageBundleName {
			perFile[i] = []string{filepath.Base(f.Path)}
			return nil
		}
		p := filepath.Join(outputDir, "purescript", filepath.FromSlash(f.Path))
		data, rErr := os.ReadFile(p)
		if rErr != nil {
			return rErr
		}
		perFile[i] = scanBundleMarkerSources(data)
		return nil
	})
	if scanErr != nil {
		return
	}
	bundles := make(map[string][]string, len(result.Files))
	for i, srcs := range perFile {
		if len(srcs) == 0 {
			continue
		}
		bp := result.Files[i].Path
		for _, src := range srcs {
			bundles[src] = append(bundles[src], bp)
		}
	}
	saveSourceBundlesCache(cacheDir, result, bundles)
}

// A partial index is only sufficient for an in-place, proven literal change:
// neither names nor edges can change. Other edits need the complete inventory.
func loadOverlayIndexForSource(result *packagePlanResult, sources map[string]verifiedPackageFile, overlayPackage, onlySource string) (*overlayIndex, error) {
	return loadOverlayIndexCached("", result, sources, overlayPackage, onlySource)
}

func loadOverlayIndexCached(cacheDir string, result *packagePlanResult, sources map[string]verifiedPackageFile, overlayPackage, onlySource string) (*overlayIndex, error) {
	index := &overlayIndex{
		bundles: map[string]*overlayBundle{}, packageSymbols: map[string]map[string]string{},
		exported: map[string]string{}, sections: map[string][]overlaySectionRef{},
	}
	cachedBySHA := map[string]map[string][]string(nil)
	if onlySource == "" && cacheDir != "" {
		cachedBySHA = loadOverlayNamesCache(cacheDir)
	}
	newCacheBySHA := make([]struct {
		sha      string
		sections map[string][]string
		computed bool
	}, len(result.Files))
	bundles := make([]*overlayBundle, len(result.Files))
	if err := boundedEach(len(result.Files), func(position int) error {
		file := result.Files[position]
		if file.Kind != "package" && file.Kind != "ffi-package" {
			return nil
		}
		packageName, _, ok := strings.Cut(file.Path, "/")
		if !ok || !goPackagePattern.MatchString(packageName) {
			return fmt.Errorf("invalid published package path: %s", file.Path)
		}
		verified, ok := sources[file.Path]
		if !ok {
			if onlySource != "" {
				return nil
			}
			return fmt.Errorf("missing verified package: %s", file.Path)
		}
		if verified.importError != nil {
			return verified.importError
		}
		if verified.imports == nil {
			return fmt.Errorf("missing verified package imports: %s", file.Path)
		}
		text := verified.source
		bundle := &overlayBundle{file: file, packageName: packageName, source: text, imports: verified.imports, aliases: verified.aliases}
		if filepath.Base(file.Path) == packageBundleName {
			sections, err := extractSourceSections(text)
			if err != nil {
				return err
			}
			if len(sections) > 0 {
				bundle.coalesced = true
				bundle.sections = sections
			}
		}
		if len(bundle.sections) == 0 {
			name := filepath.Base(file.Path)
			bundle.sections = []overlaySection{{path: name, source: text}}
		}
		cachedSections := cachedBySHA[file.SHA256]
		hitAll := onlySource == "" && cachedSections != nil && len(cachedSections) == len(bundle.sections)
		if hitAll {
			for i := range bundle.sections {
				names, okS := cachedSections[bundle.sections[i].path]
				if !okS {
					hitAll = false
					break
				}
				m := make(map[string]bool, len(names))
				for _, n := range names {
					m[n] = true
				}
				bundle.sections[i].names = m
			}
		}
		if !hitAll {
			secMap := map[string][]string{}
			for i := range bundle.sections {
				if onlySource == "" || bundle.sections[i].path == onlySource {
					m := scanTopLevelNames(bundle.sections[i].source)
					bundle.sections[i].names = m
					if onlySource == "" && cacheDir != "" {
						list := make([]string, 0, len(m))
						for n := range m {
							list = append(list, n)
						}
						secMap[bundle.sections[i].path] = list
					}
				}
			}
			if onlySource == "" && cacheDir != "" {
				newCacheBySHA[position].sha = file.SHA256
				newCacheBySHA[position].sections = secMap
				newCacheBySHA[position].computed = true
			}
		} else if cacheDir != "" {
			newCacheBySHA[position].sha = file.SHA256
			newCacheBySHA[position].sections = cachedSections
		}
		bundles[position] = bundle
		return nil
	}); err != nil {
		return nil, err
	}
	if onlySource == "" && cacheDir != "" {
		dirty := false
		for i := range newCacheBySHA {
			if newCacheBySHA[i].computed {
				dirty = true
				break
			}
		}
		if dirty {
			out := make(map[string]map[string][]string, len(newCacheBySHA))
			for i := range newCacheBySHA {
				if newCacheBySHA[i].sha != "" && newCacheBySHA[i].sections != nil {
					out[newCacheBySHA[i].sha] = newCacheBySHA[i].sections
				}
			}
			saveOverlayNamesCache(cacheDir, out)
		}
	}
	counts := map[string]int{}
	total := 0
	for _, bundle := range bundles {
		if bundle != nil {
			for _, section := range bundle.sections {
				counts[bundle.packageName] += len(section.names)
				total += len(section.names)
			}
		}
	}
	index.exported = make(map[string]string, total)
	for name, count := range counts {
		index.packageSymbols[name] = make(map[string]string, count)
	}
	for _, bundle := range bundles {
		if bundle == nil {
			continue
		}
		file, packageName := bundle.file, bundle.packageName
		for i := range bundle.sections {
			index.sections[bundle.sections[i].path] = append(index.sections[bundle.sections[i].path], overlaySectionRef{bundle, bundle.sections[i]})
			for name := range bundle.sections[i].names {
				if name == "init" || name == "_" {
					continue
				}
				if index.packageSymbols[packageName] == nil {
					index.packageSymbols[packageName] = map[string]string{}
				}
				index.packageSymbols[packageName][name] = packageName
				if !ast.IsExported(name) {
					continue
				}
				if previous, ok := index.exported[name]; ok && previous != packageName {
					// A published overlay intentionally duplicates the old
					// declarations. The active overlay owns the exported name;
					// any other exported ambiguity rejects the delta.
					if previous == overlayPackage {
						continue
					}
					if packageName != overlayPackage {
						return nil, fmt.Errorf("ambiguous exported symbol: %s", name)
					}
				}
				index.exported[name] = packageName
			}
		}
		index.bundles[file.Path] = bundle
		index.order = append(index.order, file.Path)
	}
	return index, nil
}
