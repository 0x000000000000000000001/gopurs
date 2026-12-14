package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"gopurs/c1c"
)

// isSimpleTypedUnexportedVar reports whether decl is a single-name unexported
// explicitly-typed var with a simple (no FuncLit, no fixed-length ArrayType)
// initializer whose scalar literals can be updated in place without affecting
// package graph, types, exports, or initialization order.
func isSimpleTypedUnexportedVar(d *ast.GenDecl) bool {
	if d.Tok != token.VAR || d.Lparen != token.NoPos || len(d.Specs) != 1 {
		return false
	}
	vs, ok := d.Specs[0].(*ast.ValueSpec)
	if !ok || len(vs.Names) != 1 || ast.IsExported(vs.Names[0].Name) || vs.Type == nil || len(vs.Values) != 1 {
		return false
	}
	simple := true
	ast.Inspect(vs.Values[0], func(n ast.Node) bool {
		if !simple || n == nil {
			return false
		}
		switch node := n.(type) {
		case *ast.FuncLit:
			simple = false
			return false
		case *ast.ArrayType:
			if node.Len != nil {
				simple = false
				return false
			}
		}
		return true
	})
	return simple
}

func normalizeTypedVarDeclSource(declSrc string) string {
	fset := token.NewFileSet()
	tf := fset.AddFile("var.go", 1, len(declSrc))
	var s scanner.Scanner
	s.Init(tf, []byte(declSrc), nil, scanner.ScanComments)
	var out strings.Builder
	out.Grow(len(declSrc))
	braceDepth, parenDepth, bracketDepth := 0, 0, 0
	inInit := false
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		atTop := braceDepth == 0 && parenDepth == 0 && bracketDepth == 0
		if !inInit && atTop && tok == token.ASSIGN {
			inInit = true
		}
		switch tok {
		case token.LBRACE:
			braceDepth++
		case token.RBRACE:
			braceDepth--
		case token.LPAREN:
			parenDepth++
		case token.RPAREN:
			parenDepth--
		case token.LBRACK:
			bracketDepth++
		case token.RBRACK:
			bracketDepth--
		}
		out.WriteString(tok.String())
		out.WriteByte(':')
		if inInit && (tok == token.STRING || tok == token.FLOAT || tok == token.IMAG || tok == token.CHAR || (tok == token.INT && bracketDepth == 0)) {
			// Normalize scalar literal values inside typed unexported var initializers.
		} else if lit != "" {
			out.WriteString(lit)
		}
		out.WriteByte('\n')
	}
	return out.String()
}

// nonFuncDeclsUnchanged verifies that any type, method, init, or initialized
// package variable in an in-place updated section has byte-identical source
// between the published and rewritten versions (allowing pure scalar literal
// updates inside single-name unexported explicitly-typed package caches).
// When true, package graph, types, exports, and init order are preserved.
func nonFuncDeclsUnchanged(oldSection, newSection string) bool {
	extract := func(src string) ([]string, bool) {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "section.go", src, parser.SkipObjectResolution)
		if err != nil {
			return nil, false
		}
		tf := fset.File(file.Pos())
		var items []string
		for _, decl := range file.Decls {
			keep := false
			normalizeVar := false
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv != nil || d.Name.Name == "init" {
					keep = true
				}
			case *ast.GenDecl:
				if d.Tok == token.TYPE {
					keep = true
				} else if d.Tok == token.VAR {
					for _, sp := range d.Specs {
						if vs, ok := sp.(*ast.ValueSpec); ok && len(vs.Values) > 0 {
							keep = true
							normalizeVar = isSimpleTypedUnexportedVar(d)
							break
						}
					}
				}
			}
			if keep {
				start, end := tf.Offset(decl.Pos()), tf.Offset(decl.End())
				if start < 0 || end > len(src) || end < start {
					return nil, false
				}
				chunk := strings.TrimSpace(src[start:end])
				if normalizeVar {
					chunk = normalizeTypedVarDeclSource(chunk)
				}
				items = append(items, chunk)
			}
		}
		return items, true
	}
	oldItems, ok1 := extract(oldSection)
	newItems, ok2 := extract(newSection)
	return ok1 && ok2 && reflect.DeepEqual(oldItems, newItems)
}

// A generated module can span several planner packages. Keep those placements
// and replace its sections in place: private caches, shared callers and the
// initialization order then remain in their original packages. No import or
// declaration edge may change, and no type/init change is accepted here.
func preparePackageSections(stage string, state *buildSession, entries []string, request, previousRequest *packageFileRequest, previous *packagePlanResult, index *overlayIndex, changed packageSource) (*packageOverlayRecord, string, error) {
	return preparePackageSectionsProven(stage, state, entries, request, previousRequest, previous, index, changed, nil)
}

// hasDisallowedGoDirective rejects Go compiler/build directives that affect
// compilation units or ABI (e.g. //go:build, //go:embed, //go:linkname), while
// permitting gopurs's own benign //go:noinline annotations on function bodies.
func hasDisallowedGoDirective(source string) bool {
	pos := 0
	for {
		idx := strings.Index(source[pos:], "//go:")
		if idx < 0 {
			return false
		}
		start := pos + idx
		end := strings.IndexByte(source[start:], '\n')
		line := source[start:]
		if end >= 0 {
			line = source[start : start+end]
		}
		if strings.TrimSpace(line) != "//go:noinline" {
			return true
		}
		if end < 0 {
			return false
		}
		pos = start + end + 1
	}
}

func preparePackageSectionsProven(stage string, state *buildSession, entries []string, request, previousRequest *packageFileRequest, previous *packagePlanResult, index *overlayIndex, changed packageSource, literals *c1c.LiteralChanges) (*packageOverlayRecord, string, error) {
	return preparePackageSectionsProvenMode(stage, state, entries, request, previousRequest, previous, index, changed, literals, true)
}

func preparePackageSectionsProvenMode(stage string, state *buildSession, entries []string, request, previousRequest *packageFileRequest, previous *packagePlanResult, index *overlayIndex, changed packageSource, literals *c1c.LiteralChanges, stageUnchanged bool) (*packageOverlayRecord, string, error) {
	if _, err := topologicalPackages(previous.Packages); err != nil {
		return nil, "published package graph is not reusable", nil
	}
	source, err := os.ReadFile(changed.Source)
	if err != nil {
		return nil, "", err
	}
	if digest(source) != changed.SHA256 {
		return nil, "generated source changed during preparation", nil
	}
	if hasDisallowedGoDirective(string(source)) {
		return nil, "module contains a Go directive", nil
	}
	if literals == nil {
		literals = packageLiteralChanges(stage, state, previousRequest, changed, source)
	}

	references := index.sections[changed.Path]
	placements := map[string]string{}
	oldDecls := map[string]*moduleDecls{}
	for _, reference := range references {
		bundle := reference.bundle
		if !bundle.coalesced || oldDecls[bundle.file.Path] != nil {
			return nil, "ambiguous published source partition", nil
		}
		for _, alias := range bundle.imports {
			if alias == "." {
				return nil, "published package uses a dot import", nil
			}
		}
		declarations, err := inspectModuleSource(sectionSource(reference), index.symbolLookup(bundle.packageName), bundle.aliases, externalAliases(bundle.imports))
		if err != nil {
			return nil, "published module partition does not parse", nil
		}
		if !reflect.DeepEqual(declarations.names, reference.section.names) {
			return nil, "published declaration index is ambiguous", nil
		}
		for name := range declarations.names {
			if _, exists := placements[name]; exists {
				return nil, "duplicate published declaration: " + name, nil
			}
			placements[name] = bundle.packageName
		}
		oldDecls[bundle.file.Path] = declarations
	}
	newDecls, err := inspectModuleSource(string(source), nil, nil, nil)
	if err != nil {
		return nil, "new module source does not parse", nil
	}
	if request.PruneDead && len(newDecls.names) > len(placements) {
		publishedNames := make(map[string]bool, len(placements))
		for name := range placements {
			publishedNames[name] = true
		}
		stubOld := &moduleDecls{names: publishedNames}
		if prunedSource, prunedDecls, ok := pruneOverlaySourceToPublished(string(source), stubOld, newDecls, nil, nil, nil); ok {
			source = []byte(prunedSource)
			newDecls = prunedDecls
		}
	}
	if len(newDecls.names) != len(placements) {
		return nil, "declaration-set-changed", nil
	}
	for name := range newDecls.names {
		if _, exists := placements[name]; !exists {
			return nil, "declaration-set-changed", nil
		}
	}
	replacements := map[string]string{}
	for _, reference := range references {
		bundle := reference.bundle
		fragment := ""
		var err error
		if literals != nil {
			var rewritten string
			rewritten, err = literals.Apply(sectionSource(reference))
			fragment = strings.TrimPrefix(rewritten, "package "+bundle.packageName+"\n")
		} else {
			symbols := index.symbolsFor(bundle.packageName)
			for name, pkg := range placements {
				symbols[name] = pkg
			}
			fragment, err = c1c.PartitionSource(string(source), bundle.packageName, placements, symbols, bundle.imports, func(pkg string) string {
				return request.PackagePath + "/" + pkg
			})
		}
		if err != nil {
			return nil, "module partition cannot reuse published imports: " + err.Error(), nil
		}
		if fragment == reference.section.source {
			continue
		}
		oldDecl := oldDecls[bundle.file.Path]
		newSection := "package " + bundle.packageName + "\n" + fragment
		declarations, err := inspectModuleSource(newSection, index.symbolLookup(bundle.packageName), bundle.aliases, externalAliases(bundle.imports))
		if err != nil {
			return nil, "rewritten module partition does not parse", nil
		}
		if oldDecl.hasType || oldDecl.hasMethod || oldDecl.hasInit || oldDecl.hasVarValue ||
			declarations.hasType || declarations.hasMethod || declarations.hasInit || declarations.hasVarValue {
			if !nonFuncDeclsUnchanged(sectionSource(reference), newSection) {
				return nil, "module partition has a type, method, init or initialized variable", nil
			}
		}
		if reason, ok := compareDeclarations(oldDecl, declarations); !ok {
			return nil, reason, nil
		}
		oldSignature, oldErr := sourceSignature(changed.Path, []byte(sectionSource(reference)))
		newSignature, newErr := sourceSignature(changed.Path, []byte(newSection))
		if oldErr != nil || newErr != nil || oldSignature != newSignature {
			return nil, "module partition signature changed", nil
		}
		marker := sourceMarker + hex.EncodeToString([]byte(changed.Path)) + "\n"
		start := strings.Index(bundle.source, marker)
		if start < 0 || strings.Count(bundle.source, marker) != 1 {
			return nil, "ambiguous published source marker", nil
		}
		start += len(marker)
		end := strings.Index(bundle.source[start:], sourceEndMarker)
		if end < 0 || bundle.source[start:start+end] != reference.section.source {
			return nil, "published source section changed", nil
		}
		replacement := bundle.source[:start] + fragment + bundle.source[start+end:]
		if replacement != bundle.source {
			replacements[bundle.file.Path] = replacement
		}
	}
	directory := filepath.Join(stage, "packages")
	complete := false
	defer func() {
		if !complete {
			os.RemoveAll(directory)
			os.Remove(filepath.Join(stage, "package-result.json"))
		}
	}()
	files := append([]packagePlanFile{}, previous.Files...)
	skipClone := make(map[string]bool, len(replacements))
	for p := range replacements {
		skipClone[p] = true
	}
	if !stageUnchanged {
		if len(replacements) > 0 {
			if err := os.Mkdir(directory, 0700); err != nil {
				return nil, "", err
			}
		}
		for i := range files {
			file := &files[i]
			if replacement, ok := replacements[file.Path]; ok {
				data := []byte(replacement)
				file.SHA256, file.Bytes, file.ReusePublished = digest(data), int64(len(data)), false
				if err := writePackagesFile(filepath.Join(directory, filepath.FromSlash(file.Path)), replacement); err != nil {
					return nil, "", err
				}
			} else {
				file.ReusePublished = true
			}
		}
	} else if clonePublishedPackagesTree(filepath.Join(state.Spec.Output, "purescript"), directory, files, skipClone) {
		for i := range files {
			file := &files[i]
			file.ReusePublished = false
			if replacement, ok := replacements[file.Path]; ok {
				data := []byte(replacement)
				file.SHA256, file.Bytes = digest(data), int64(len(data))
				if err := writePackagesFile(filepath.Join(directory, filepath.FromSlash(file.Path)), replacement); err != nil {
					return nil, "", err
				}
			}
		}
	} else {
		if err := os.Mkdir(directory, 0700); err != nil {
			return nil, "", err
		}
		dirs := map[string]bool{}
		for i := range files {
			dir := filepath.Dir(filepath.Join(directory, filepath.FromSlash(files[i].Path)))
			if !dirs[dir] {
				dirs[dir] = true
				if err := os.MkdirAll(dir, 0700); err != nil {
					return nil, "", err
				}
			}
		}
		if err := boundedEach(len(files), func(i int) error {
			file := &files[i]
			file.ReusePublished = false
			destination := filepath.Join(directory, filepath.FromSlash(file.Path))
			if replacement, ok := replacements[file.Path]; ok {
				data := []byte(replacement)
				file.SHA256, file.Bytes = digest(data), int64(len(data))
				return os.WriteFile(destination, data, 0600)
			}
			return linkOrCopy(filepath.Join(state.Spec.Output, "purescript", filepath.FromSlash(file.Path)), destination)
		}); err != nil {
			return nil, "", err
		}
	}
	result := *previous
	result.Files = files
	result.PlanHash = Key("go-package-sections", previous.PlanHash, changed.Path, changed.SHA256)
	encoded, err := json.Marshal(result)
	if err != nil {
		return nil, "", err
	}
	if err := os.WriteFile(filepath.Join(stage, "package-result.json"), encoded, 0400); err != nil {
		return nil, "", err
	}
	if _, err := packageOutputsInOutput(stage, state.Spec.Output, state.Modules, entries); err != nil {
		return nil, "section result does not satisfy the package contract: " + err.Error(), nil
	}
	packages := []string{}
	for _, reference := range references {
		packages = append(packages, reference.bundle.packageName)
	}
	sort.Strings(packages)
	complete = true
	// There is no new overlay package. Leave package-overlay.json absent so
	// publication clears any old relocation record; the next edit revalidates
	// the current section partition and its newly published content hashes.
	return &packageOverlayRecord{Format: packageOverlayFormat, PlanHash: result.PlanHash, Module: changed.Module,
		SourcePath: changed.Path, Package: fmt.Sprintf("retained-%d", len(packages)), OriginalPackage: strings.Join(packages, ",")}, "", nil
}

// The public plan is a hint. Skipping its global symbol scan additionally
// requires every published file to match the frozen committed generation.
// readPackagePlanFiles has already checked the bytes against these hashes;
// packageOutputs checks the staged bytes again before accepting the overlay.
func committedPackageFiles(stage string, state buildSession, result *packagePlanResult) bool {
	if !lazyModules(state.Spec) {
		return false
	}
	prior, err := getLazyPrior(stage, state)
	if err != nil {
		return false
	}
	outputs := map[string]OwnedOutput{}
	for _, output := range prior.manifest.Outputs {
		switch output.Kind {
		case "package", "ffi-package", "order", "package-init":
			outputs[output.Path] = output
		}
	}
	if len(outputs) != len(result.Files) {
		return false
	}
	for _, file := range result.Files {
		path := "purescript/" + file.Path
		output, ok := outputs[path]
		if !ok || output.Kind != file.Kind || output.Module != file.Module || output.Object != (Object{file.SHA256, file.Bytes}) {
			return false
		}
		delete(outputs, path)
	}
	return len(outputs) == 0
}

func packageLiteralChanges(stage string, state *buildSession, previousRequest *packageFileRequest, changed packageSource, source []byte) *c1c.LiteralChanges {
	priorPath := filepath.Join(stage, "prior", changed.Module, "module.go")
	if _, err := os.Stat(priorPath); os.IsNotExist(err) && lazyModules(state.Spec) {
		// A miss only disables this proof; the ordinary partition path below
		// can still handle modules without planner-owned field rewrites.
		_ = materializePrior(stage, *state, []string{changed.Module}, []string{"module"})
	}
	if raw, err := os.ReadFile(priorPath); err == nil {
		for _, file := range previousRequest.Files {
			if file.Path == changed.Path && file.Module == changed.Module && digest(raw) == file.SHA256 {
				literals, _ := c1c.CompareBodyLiterals(string(raw), string(source))
				return literals
			}
		}
	}
	return nil
}
