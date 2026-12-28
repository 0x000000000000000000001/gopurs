package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

type moduleDecls struct {
	names       map[string]bool
	references  map[string]map[string]bool
	imports     map[string]bool
	hasType     bool
	hasInit     bool
	hasMethod   bool
	hasVarValue bool
}

// inspectModuleSource resolves cross-package references with the same symbol
// table the planner owns. References are keyed by declaration so a body edit
// that keeps the declaration set but changes an edge is rejected.
func inspectModuleSource(source string, symbol func(string) (string, bool), aliases map[string]string, external map[string]string) (*moduleDecls, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "module.go", source, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	result := &moduleDecls{names: map[string]bool{}, references: map[string]map[string]bool{}, imports: map[string]bool{}}
	selectors := map[*ast.Ident]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		if selector, ok := node.(*ast.SelectorExpr); ok {
			selectors[selector.Sel] = true
		}
		return true
	})
	occurrences := map[string]int{}
	add := func(name string, node ast.Node) {
		key := name
		if occurrences[name] > 0 {
			key = name + "#" + strconv.Itoa(occurrences[name])
		}
		occurrences[name]++
		references := map[string]bool{}
		ast.Inspect(node, func(value ast.Node) bool {
			switch typed := value.(type) {
			case *ast.SelectorExpr:
				base, ok := typed.X.(*ast.Ident)
				if ok {
					if pkg, found := aliases[base.Name]; found {
						references[pkg+"\x00"+typed.Sel.Name] = true
					} else if path, found := external[base.Name]; found {
						result.imports[path] = true
					}
				}
			case *ast.Ident:
				if selectors[typed] || typed.Obj != nil || symbol == nil {
					return true
				}
				if pkg, found := symbol(typed.Name); found {
					references[pkg+"\x00"+typed.Name] = true
				}
			}
			return true
		})
		result.references[key] = references
	}
	for _, declaration := range file.Decls {
		switch value := declaration.(type) {
		case *ast.FuncDecl:
			if value.Recv != nil && len(value.Recv.List) > 0 {
				result.hasMethod = true
			}
			name := value.Name.Name
			if name == "init" {
				result.hasInit = true
			}
			result.names[name] = true
			add(name, value)
		case *ast.GenDecl:
			if value.Tok == token.TYPE {
				result.hasType = true
			}
			for _, item := range value.Specs {
				switch spec := item.(type) {
				case *ast.TypeSpec:
					result.names[spec.Name.Name] = true
					add(spec.Name.Name, spec)
				case *ast.ValueSpec:
					if value.Tok == token.VAR && len(spec.Values) > 0 {
						result.hasVarValue = true
					}
					for _, name := range spec.Names {
						if name.Name == "_" {
							continue
						}
						result.names[name.Name] = true
						add(name.Name, spec)
					}
				}
			}
		}
	}
	return result, nil
}

func (index *overlayIndex) activeSection(sourcePath string, result *packagePlanResult, overlay *packageOverlayRecord, entries []string) (overlaySectionRef, string, error) {
	if overlay != nil && overlay.SourcePath == sourcePath && overlay.PlanHash == result.PlanHash {
		// The overlay bundle is a complete package (package clause and imports
		// included), not a marked fragment. Its single section is the module.
		if bundle := index.bundles[overlay.Package+"/"+packageBundleName]; bundle != nil && len(bundle.sections) == 1 {
			return overlaySectionRef{bundle, bundle.sections[0]}, overlay.Package, nil
		}
		return overlaySectionRef{}, "", fmt.Errorf("overlay package is missing from the published plan")
	}
	candidates := index.sections[sourcePath]
	if len(candidates) == 0 {
		return overlaySectionRef{}, "", fmt.Errorf("changed source is not published as a generated section")
	}
	if len(candidates) == 1 {
		return candidates[0], candidates[0].bundle.packageName, nil
	}
	// A previous overlay can leave the original section next to its replacement.
	// Without a matching record, only an entry target disambiguates them.
	unit := strings.TrimSuffix(sourcePath, ".go")
	target := ""
	for _, entry := range entries {
		if strings.ReplaceAll(entry, ".", "_") == unit {
			for _, candidate := range candidates {
				for _, placement := range result.Entries {
					if placement.Symbol.Owner == "generated/"+unit && placement.Package == "gopurs/output/purescript/"+candidate.bundle.packageName {
						target = candidate.bundle.packageName
					}
				}
			}
		}
	}
	if target != "" {
		for _, candidate := range candidates {
			if candidate.bundle.packageName == target {
				return candidate, target, nil
			}
		}
	}
	return overlaySectionRef{}, "", fmt.Errorf("ambiguous published source section: %s", sourcePath)
}

func sectionSource(ref overlaySectionRef) string {
	if ref.bundle.coalesced {
		return "package " + ref.bundle.packageName + "\n" + ref.section.source
	}
	return ref.section.source
}

func declSpanStart(tokFile *token.File, decl ast.Decl) int {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		if d.Doc != nil {
			return tokFile.Offset(d.Doc.Pos())
		}
	case *ast.GenDecl:
		if d.Doc != nil {
			return tokFile.Offset(d.Doc.Pos())
		}
	}
	return tokFile.Offset(decl.Pos())
}

// pruneOverlaySourceToPublished strips dead top-level declarations from a raw
// edited module source when the published bundle was produced with PruneDead=true,
// preserving overlay eligibility as long as every live declaration stays present
// and none of the live declarations newly references any stripped declaration.
func pruneOverlaySourceToPublished(
	newSource string,
	oldDecls *moduleDecls,
	newDecls *moduleDecls,
	symbol func(string) (string, bool),
	aliases map[string]string,
	external map[string]string,
) (string, *moduleDecls, bool) {
	if len(newDecls.names) <= len(oldDecls.names) {
		return "", nil, false
	}
	for name := range oldDecls.names {
		if !newDecls.names[name] {
			return "", nil, false
		}
	}
	removedNames := map[string]bool{}
	for name := range newDecls.names {
		if !oldDecls.names[name] {
			removedNames[name] = true
		}
	}
	for name := range oldDecls.names {
		for ref := range newDecls.references[name] {
			_, sym, _ := strings.Cut(ref, "\x00")
			if removedNames[sym] {
				return "", nil, false
			}
		}
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "module.go", newSource, parser.ParseComments)
	if err != nil {
		return "", nil, false
	}
	tokFile := fset.File(file.Pos())
	type cutSpan struct{ start, end int }
	var cuts []cutSpan
	var keptDecls []ast.Decl
	for _, decl := range file.Decls {
		if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.IMPORT {
			continue
		}
		keep := false
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv != nil {
				keep = true
			} else if d.Name.Name == "init" || oldDecls.names[d.Name.Name] {
				keep = true
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch sp := spec.(type) {
				case *ast.TypeSpec:
					if oldDecls.names[sp.Name.Name] {
						keep = true
					}
				case *ast.ValueSpec:
					for _, n := range sp.Names {
						if n.Name == "_" || oldDecls.names[n.Name] {
							keep = true
						}
					}
				}
			}
		default:
			keep = true
		}
		if keep {
			keptDecls = append(keptDecls, decl)
		} else {
			cuts = append(cuts, cutSpan{start: declSpanStart(tokFile, decl), end: tokFile.Offset(decl.End())})
		}
	}
	if len(cuts) == 0 {
		return "", nil, false
	}
	for _, decl := range keptDecls {
		revived := false
		ast.Inspect(decl, func(n ast.Node) bool {
			if revived {
				return false
			}
			if id, ok := n.(*ast.Ident); ok && removedNames[id.Name] && (id.Obj == nil || (file.Scope != nil && id.Obj == file.Scope.Objects[id.Name])) {
				revived = true
				return false
			}
			return true
		})
		if revived {
			return "", nil, false
		}
	}
	var sb strings.Builder
	sb.Grow(len(newSource))
	cursor := 0
	for _, c := range cuts {
		if c.start < cursor || c.end > len(newSource) {
			return "", nil, false
		}
		sb.WriteString(newSource[cursor:c.start])
		cursor = c.end
	}
	sb.WriteString(newSource[cursor:])
	pruned := sb.String()
	prunedDecls, err := inspectModuleSource(pruned, symbol, aliases, external)
	if err != nil {
		return "", nil, false
	}
	return pruned, prunedDecls, true
}

func compareDeclarations(old, new *moduleDecls) (string, bool) {
	if !reflect.DeepEqual(old.names, new.names) {
		return "declaration-set-changed", false
	}
	if !reflect.DeepEqual(old.references, new.references) {
		return "declaration-references-changed", false
	}
	if !reflect.DeepEqual(old.imports, new.imports) {
		return "module-imports-changed", false
	}
	return "", true
}

func externalAliases(imports map[string]string) map[string]string {
	out := map[string]string{}
	for path, alias := range imports {
		if strings.HasPrefix(path, "gopurs/output/purescript/") || alias == "_" || alias == "." {
			continue
		}
		out[alias] = path
	}
	return out
}

// Lookup keeps local precedence without copying every exported declaration
// for each section of the changed module. The index is immutable after load.
func (index *overlayIndex) symbolLookup(pkg string) func(string) (string, bool) {
	local := index.packageSymbols[pkg]
	return func(name string) (string, bool) {
		if owner, found := local[name]; found {
			return owner, true
		}
		owner, found := index.exported[name]
		return owner, found
	}
}

func (index *overlayIndex) symbolsFor(pkg string) map[string]string {
	symbols := map[string]string{}
	for name, owner := range index.packageSymbols[pkg] {
		symbols[name] = owner
	}
	for name, owner := range index.exported {
		if _, local := symbols[name]; !local {
			symbols[name] = owner
		}
	}
	return symbols
}

func exportedNames(names map[string]bool) []string {
	out := []string{}
	for name := range names {
		if ast.IsExported(name) {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

func identifierByte(value byte) bool {
	return value == '_' || value >= '0' && value <= '9' || value >= 'A' && value <= 'Z' || value >= 'a' && value <= 'z'
}

func anyIdentifier(source string, wanted map[string]bool) bool {
	for i := 0; i < len(source); {
		if !identifierByte(source[i]) || source[i] >= '0' && source[i] <= '9' {
			i++
			continue
		}
		start := i
		for i < len(source) && identifierByte(source[i]) {
			i++
		}
		if wanted[source[start:i]] {
			return true
		}
	}
	return false
}

func freeRewriteAlias(source string) string {
	alias := "c1c_overlay"
	for strings.Contains(source, alias) {
		alias += "_"
	}
	return alias
}

func overlayPackageName(module string) string {
	sum := sha256.Sum256([]byte("gopurs/go-package-overlay/" + module))
	return "p_" + hex.EncodeToString(sum[:])[:32]
}

func readPackageRequest(path string) (*packageFileRequest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var request packageFileRequest
	if err := strictJSON(data, &request); err != nil {
		return nil, err
	}
	return &request, nil
}

func changedPackageSource(previous, current *packageFileRequest) (packageSource, string) {
	oldFiles := map[string]packageSource{}
	for _, file := range previous.Files {
		oldFiles[file.Path] = file
	}
	changed := []packageSource{}
	for _, file := range current.Files {
		old, ok := oldFiles[file.Path]
		if !ok || old.Owner != file.Owner || old.Module != file.Module || old.SHA256 != file.SHA256 {
			changed = append(changed, file)
		}
	}
	if len(changed) != 1 {
		return packageSource{}, "expected exactly one changed Go source"
	}
	return changed[0], ""
}

func topologicalPackages(packages []packagePlanPackage) ([]packagePlanPackage, error) {
	byName := map[string]packagePlanPackage{}
	for _, pkg := range packages {
		if _, exists := byName[pkg.Name]; exists {
			return nil, fmt.Errorf("duplicate package: %s", pkg.Name)
		}
		byName[pkg.Name] = pkg
	}
	state := map[string]int{}
	order := []string{}
	var visit func(string) error
	visit = func(name string) error {
		switch state[name] {
		case 1:
			return fmt.Errorf("cyclic package graph at %s", name)
		case 2:
			return nil
		}
		pkg, ok := byName[name]
		if !ok {
			return fmt.Errorf("missing package dependency: %s", name)
		}
		state[name] = 1
		dependencies := append([]string{}, pkg.Dependencies...)
		sort.Strings(dependencies)
		for _, dependency := range dependencies {
			if err := visit(dependency); err != nil {
				return err
			}
		}
		state[name] = 2
		order = append(order, name)
		return nil
	}
	names := make([]string, 0, len(byName))
	for name := range byName {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if err := visit(name); err != nil {
			return nil, err
		}
	}
	result := make([]packagePlanPackage, 0, len(order))
	for _, name := range order {
		result = append(result, byName[name])
	}
	return result, nil
}

func writePackagesFile(destination, content string) error {
	if err := os.MkdirAll(filepath.Dir(destination), 0700); err != nil {
		return err
	}
	return os.WriteFile(destination, []byte(content), 0600)
}

// Reuse an unchanged published blob without copying it. Publication reads the
// private link, so the public file is never modified; packageOutputs verifies
// the bytes before commit.
func linkOrCopy(source, destination string) error {
	if err := os.MkdirAll(filepath.Dir(destination), 0700); err != nil {
		return err
	}
	if err := cloneFileDarwin(source, destination); err == nil {
		return nil
	}
	if err := os.Link(source, destination); err == nil {
		return nil
	} else if os.IsExist(err) {
		return err
	}
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	return os.WriteFile(destination, data, 0600)
}

// clonePublishedPackagesTree clones output/purescript into stage/packages in a
// single APFS clonefileat syscall on darwin, pruning any entry outside the
// expected file set (and returning false to fall back if anything is missing or
// unsupported).
func clonePublishedPackagesTree(srcDir, dstDir string, files []packagePlanFile, skip map[string]bool) bool {
	if cloneFileDarwin(srcDir, dstDir) != nil {
		return false
	}
	expected := make(map[string]bool, len(files))
	for _, f := range files {
		if !skip[f.Path] {
			expected[filepath.FromSlash(f.Path)] = true
		}
	}
	present := 0
	ok := true
	err := filepath.Walk(dstDir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == dstDir {
			return nil
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dstDir, path)
		if err != nil {
			return err
		}
		if !expected[rel] {
			_ = os.Remove(path)
			return nil
		}
		present++
		return nil
	})
	if err != nil || present != len(expected) {
		ok = false
	}
	if !ok {
		_ = os.RemoveAll(dstDir)
		return false
	}
	// Remove any empty cloned directories left after pruning skipped/extra files.
	if entries, err := os.ReadDir(dstDir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				sub := filepath.Join(dstDir, e.Name())
				if subEntries, sErr := os.ReadDir(sub); sErr == nil && len(subEntries) == 0 {
					_ = os.Remove(sub)
				}
			}
		}
	}
	return true
}
