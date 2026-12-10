package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strconv"
	"strings"
)

func parseFastUnit(index int, input SourceInput) fastUnit {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, input.Path, input.Content, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return fastUnit{parseErr: err}
	}
	tokFile := fset.File(file.Pos())
	fu := fastUnit{
		index:           index,
		fileImports:     map[string]string{},
		blankImports:    map[string]bool{},
		coalesceOK:      true,
		methodReceivers: map[int]string{},
		typeDefs:        map[string]ast.Expr{},
		typeUnexported:  map[string][]string{},
	}
	prefix := input.Content[:tokFile.Offset(file.Package)]
	if strings.Contains(prefix, "//go:") || strings.Contains(prefix, "// +build") || strings.Contains(prefix, "//line ") {
		fu.coalesceOK = false
	}
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if strings.HasPrefix(comment.Text, "// gopurs-source-") || strings.HasPrefix(comment.Text, "//line ") || strings.HasPrefix(comment.Text, "/*line ") {
				fu.coalesceOK = false
			}
			if strings.HasPrefix(comment.Text, "//gopurs:init-v1:") {
				fu.annotations = append(fu.annotations, sourceEdit{start: tokFile.Offset(comment.Pos()), end: tokFile.Offset(comment.End())})
			}
		}
	}
	sort.Slice(fu.annotations, func(a, b int) bool { return fu.annotations[a].start < fu.annotations[b].start })

	for _, spec := range file.Imports {
		target, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			fu.parseErr = err
			return fu
		}
		if target == "C" {
			fu.parseErr = fmt.Errorf("cgo must remain in a native package: %s", input.Path)
			return fu
		}
		fu.allImports = append(fu.allImports, target)
		if spec.Name != nil {
			if spec.Name.Name == "." {
				fu.fallback = true
				return fu
			}
			if spec.Name.Name == "_" {
				fu.blankImports[target] = true
			} else {
				if _, dup := fu.fileImports[spec.Name.Name]; dup {
					fu.fallback = true
					return fu
				}
				fu.fileImports[spec.Name.Name] = target
			}
		} else {
			localName := defaultImportPackageName(target)
			if !isValidGoIdent(localName) {
				fu.fallback = true
				return fu
			}
			if _, dup := fu.fileImports[localName]; dup {
				fu.fallback = true
				return fu
			}
			fu.fileImports[localName] = target
		}
	}

	unit := &sourceUnit{
		input: input,
		file:  file,
		token: tokFile,
		bound: BoundSource{
			Owner: input.Owner, Path: input.Path, Text: input.Content,
			Imports: []SourceImport{}, Identifiers: []string{}, References: []SourceReference{},
			Declarations: []SourceDeclaration{}, Uses: map[string]int{},
		},
	}
	initIndex := 0
	for _, declaration := range file.Decls {
		if gd, ok := declaration.(*ast.GenDecl); ok && gd.Tok == token.IMPORT {
			continue
		}
		declIdx := len(unit.decls)
		unit.decls = append(unit.decls, declaration)
		bound := SourceDeclaration{
			Start:   tokFile.Offset(declaration.Pos()),
			End:     tokFile.Offset(declaration.End()),
			Symbols: []SourceSymbol{},
		}
		switch decl := declaration.(type) {
		case *ast.FuncDecl:
			if decl.Recv != nil {
				bound.Kind = "method"
				if len(decl.Recv.List) != 1 {
					fu.fallback = true
					return fu
				}
				recvName, ok := receiverBaseTypeName(decl.Recv.List[0].Type)
				if !ok {
					fu.fallback = true
					return fu
				}
				fu.methodReceivers[declIdx] = recvName
				if decl.Name.Name != "_" {
					bound.Symbols = append(bound.Symbols, SourceSymbol{input.Owner, recvName + "." + decl.Name.Name})
					if !ast.IsExported(decl.Name.Name) {
						fu.typeUnexported[recvName] = append(fu.typeUnexported[recvName], decl.Name.Name)
					} else if decl.Type != nil {
						fu.exportedSigTypes = append(fu.exportedSigTypes, decl.Type)
					}
				}
			} else if decl.Name.Name == "init" {
				bound.Kind = "init"
				annotation, err := initializerAnnotation(decl)
				if err != nil {
					fu.parseErr = fmt.Errorf("%s: %w", input.Path, err)
					return fu
				}
				if initIndex < len(input.Initializers) {
					if annotation != nil && *annotation != input.Initializers[initIndex] {
						fu.parseErr = fmt.Errorf("conflicting initializer identity in %s", input.Path)
						return fu
					}
					bound.Symbols = append(bound.Symbols, input.Initializers[initIndex])
				} else if annotation != nil {
					bound.Symbols = append(bound.Symbols, *annotation)
				} else if strings.HasPrefix(input.Owner, "ffi/") {
					bound.Symbols = append(bound.Symbols, SourceSymbol{input.Owner, fmt.Sprintf("init/%d", initIndex)})
				} else {
					fu.parseErr = fmt.Errorf("missing generated initializer identity in %s", input.Path)
					return fu
				}
				initIndex++
			} else {
				bound.Kind = "function"
				if decl.Name.Name != "_" {
					bound.Symbols = append(bound.Symbols, SourceSymbol{input.Owner, decl.Name.Name})
					if ast.IsExported(decl.Name.Name) && decl.Type != nil {
						fu.exportedSigTypes = append(fu.exportedSigTypes, decl.Type)
					}
				}
			}
		case *ast.GenDecl:
			bound.Kind = decl.Tok.String()
			for _, spec := range decl.Specs {
				switch sp := spec.(type) {
				case *ast.ValueSpec:
					anyExported := false
					for _, name := range sp.Names {
						if name.Name != "_" {
							bound.Symbols = append(bound.Symbols, SourceSymbol{input.Owner, name.Name})
							if ast.IsExported(name.Name) {
								anyExported = true
							}
						}
					}
					if anyExported {
						if sp.Type != nil {
							fu.exportedSigTypes = append(fu.exportedSigTypes, sp.Type)
						}
						for _, val := range sp.Values {
							fu.exportedSigTypes = append(fu.exportedSigTypes, val)
						}
					}
				case *ast.TypeSpec:
					if sp.Name.Name != "_" {
						bound.Symbols = append(bound.Symbols, SourceSymbol{input.Owner, sp.Name.Name})
						fu.typeDefs[sp.Name.Name] = sp.Type
						var mems []string
						collectUnexportedFromType(sp.Type, &mems)
						if len(mems) > 0 {
							fu.typeUnexported[sp.Name.Name] = append(fu.typeUnexported[sp.Name.Name], mems...)
						}
						if ast.IsExported(sp.Name.Name) {
							fu.exportedSigTypes = append(fu.exportedSigTypes, sp.Type)
						}
					}
				}
			}
			if len(bound.Symbols) == 0 {
				bound.Symbols = append(bound.Symbols, SourceSymbol{input.Owner, fmt.Sprintf("blank/%d", len(unit.bound.Declarations))})
			}
		default:
			fu.fallback = true
			return fu
		}
		unit.bound.Declarations = append(unit.bound.Declarations, bound)
	}
	if len(input.Initializers) > initIndex {
		fu.parseErr = fmt.Errorf("unused initializer identities in %s", input.Path)
		return fu
	}
	// Compute only the unexported fields/methods that can escape this file
	// through an exported type or exported declaration signature. File-private
	// helper structs (never mentioned in any exported signature) cannot be
	// accessed by another file unless that file references them by name
	// (which already unites the declarations into the same package).
	if len(fu.typeUnexported) > 0 || len(fu.exportedSigTypes) > 0 {
		exposedTypes := map[string]bool{}
		for name := range fu.typeDefs {
			if ast.IsExported(name) {
				exposedTypes[name] = true
			}
		}
		for _, sigExpr := range fu.exportedSigTypes {
			collectUnexportedFromType(sigExpr, &fu.unexportedMembers)
			ast.Inspect(sigExpr, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					if _, isLocalType := fu.typeDefs[id.Name]; isLocalType {
						exposedTypes[id.Name] = true
					}
				}
				return true
			})
		}
		// Transitively mark any local unexported type referenced by an exposed type.
		queue := make([]string, 0, len(exposedTypes))
		for name := range exposedTypes {
			queue = append(queue, name)
		}
		for len(queue) > 0 {
			cur := queue[len(queue)-1]
			queue = queue[:len(queue)-1]
			if ty, ok := fu.typeDefs[cur]; ok {
				ast.Inspect(ty, func(n ast.Node) bool {
					if id, ok := n.(*ast.Ident); ok {
						if _, isLocalType := fu.typeDefs[id.Name]; isLocalType && !exposedTypes[id.Name] {
							exposedTypes[id.Name] = true
							queue = append(queue, id.Name)
						}
					}
					return true
				})
			}
		}
		for name := range exposedTypes {
			fu.unexportedMembers = append(fu.unexportedMembers, fu.typeUnexported[name]...)
		}
	}
	fu.unit = unit
	return fu
}

func renderPackagesFast(
	request PackageRequest,
	fastUnits []fastUnit,
	graph *declarationGraph,
	plan *packagePlan,
	declInfos []fastDeclInfo,
	coalesced bool,
	imports map[string]bool,
) (*PackageResult, error) {
	type sourceFragment struct {
		fu  *fastUnit
		ids []int
	}
	byPackage := make([][]sourceFragment, len(plan.packages))
	for i := range fastUnits {
		fu := &fastUnits[i]
		unit := fu.unit
		byPlacement := map[int][]int{}
		for _, id := range graph.byUnit[unit] {
			p := plan.placement[id]
			if p < 0 {
				continue
			}
			byPlacement[p] = append(byPlacement[p], id)
		}
		for p, ids := range byPlacement {
			byPackage[p] = append(byPackage[p], sourceFragment{fu, ids})
		}
	}
	type fileGroup struct {
		placement int
		fragments []sourceFragment
		name      string
	}
	groups := make([]fileGroup, 0, len(plan.packages))
	packageReserved := make([]map[string]bool, len(plan.packages))
	for p, fragments := range byPackage {
		sort.Slice(fragments, func(i, j int) bool { return fragments[i].fu.unit.input.Path < fragments[j].fu.unit.input.Path })
		packageReserved[p] = map[string]bool{}
		for _, fragment := range fragments {
			for _, id := range fragment.ids {
				for _, symbol := range fragment.fu.unit.bound.Declarations[graph.declarations[id].index].Symbols {
					packageReserved[p][symbol.Name] = true
				}
			}
		}
		if coalesced {
			groups = append(groups, fileGroup{p, fragments, packageBundleName})
		} else {
			for _, fragment := range fragments {
				groups = append(groups, fileGroup{p, []sourceFragment{fragment}, fragment.fu.unit.input.Path})
			}
		}
	}

	rendered := make([]PackageFile, len(groups))
	groupErrs := make([]error, len(groups))
	parallelFor(len(groups), func(gIdx int) {
		group := groups[gIdx]
		p, fragments := group.placement, group.fragments
		reserved := make(map[string]bool, len(packageReserved[p])+64)
		for name := range packageReserved[p] {
			reserved[name] = true
		}
		needed := map[string]bool{}
		blank := map[string]bool{}
		preferred := map[string]map[string]bool{}

		editsByIdx := make([][]sourceEdit, 0, len(fragments)*4)
		for _, fragment := range fragments {
			for target := range fragment.fu.blankImports {
				blank[target] = true
			}
			for _, id := range fragment.ids {
				info := &declInfos[id]
				for _, r := range info.reserved {
					reserved[r] = true
				}
				var edits []sourceEdit
				if len(info.importEdits) > 0 || len(info.pkgRefs) > 0 {
					edits = make([]sourceEdit, 0, len(info.importEdits)+len(info.pkgRefs))
				}
				for _, ie := range info.importEdits {
					needed[ie.target] = true
					if preferred[ie.target] == nil {
						preferred[ie.target] = map[string]bool{}
					}
					preferred[ie.target][ie.localName] = true
					edits = append(edits, sourceEdit{start: ie.start, end: ie.end, qualifier: ie.target})
				}
				for _, ref := range info.pkgRefs {
					providerPkg := plan.placement[ref.provider]
					if providerPkg != p {
						if !ast.IsExported(ref.name) {
							groupErrs[gIdx] = fmt.Errorf("private symbol crosses packages: %s", ref.name)
							return
						}
						target := request.PackagePath + "/" + plan.packages[providerPkg].Name
						needed[target] = true
						edits = append(edits, sourceEdit{
							start: ref.start, end: ref.end, text: "." + ref.name, qualifier: target,
						})
					}
				}
				editsByIdx = append(editsByIdx, edits)
			}
		}

		aliases, counts := map[string]string{}, map[string]int{}
		for _, names := range preferred {
			for name := range names {
				counts[name]++
			}
		}
		const runtimePath = "gopurs/output/gopurs_runtime"
		if needed[runtimePath] {
			alias := "r"
			for reserved[alias] {
				alias += "_"
			}
			aliases[runtimePath], reserved[alias] = alias, true
		}
		for target, names := range preferred {
			if target == runtimePath || len(names) != 1 {
				continue
			}
			for name := range names {
				if !reserved[name] && counts[name] == 1 {
					aliases[target], reserved[name] = name, true
				}
			}
		}
		paths := make([]string, 0, len(needed))
		for target := range needed {
			if aliases[target] == "" {
				paths = append(paths, target)
			}
		}
		generated, err := packageAliases(paths, reserved)
		if err != nil {
			groupErrs[gIdx] = err
			return
		}
		for target, alias := range generated {
			aliases[target] = alias
		}
		for target := range blank {
			if !needed[target] {
				aliases[target] = "_"
			}
		}

		var content strings.Builder
		sourceBytes := 0
		for _, fragment := range fragments {
			for _, id := range fragment.ids {
				decl := fragment.fu.unit.bound.Declarations[graph.declarations[id].index]
				sourceBytes += decl.End - decl.Start + 1
			}
		}
		content.Grow(sourceBytes + 256)
		if !coalesced {
			unit := fragments[0].fu.unit
			content.WriteString(unit.input.Content[:unit.token.Offset(unit.file.Package)])
		}
		fmt.Fprintf(&content, "package %s\n", plan.packages[p].Name)
		writePackageImports(&content, aliases)

		editCursor := 0
		for _, fragment := range fragments {
			unit := fragment.fu.unit
			annotations := fragment.fu.annotations
			if coalesced {
				fmt.Fprintf(&content, "\n// gopurs-source-v1: %x\n", []byte(unit.input.Path))
				content.WriteString(unit.input.Content[:unit.token.Offset(unit.file.Package)])
			}
			for _, id := range fragment.ids {
				index := graph.declarations[id].index
				decl := unit.decls[index]
				start := unit.token.Offset(unit.file.Name.End())
				if index > 0 {
					start = unit.token.Offset(unit.decls[index-1].End())
				} else {
					for _, spec := range unit.file.Decls {
						if imported, ok := spec.(*ast.GenDecl); ok && imported.Tok == token.IMPORT {
							start = unit.token.Offset(imported.End())
						}
					}
				}
				edits := editsByIdx[editCursor]
				editCursor++
				if len(annotations) > 0 {
					declEnd := unit.token.Offset(decl.End())
					first := sort.Search(len(annotations), func(i int) bool { return annotations[i].start >= start })
					for _, annotation := range annotations[first:] {
						if annotation.end > declEnd {
							break
						}
						edits = append(edits, annotation)
					}
				}
				if err := writeSourceEdits(&content, unit.input.Content, start, unit.token.Offset(decl.End()), edits, aliases); err != nil {
					groupErrs[gIdx] = err
					return
				}
				content.WriteByte('\n')
			}
			if coalesced {
				content.WriteString("// gopurs-source-end-v1\n")
			}
		}
		rendered[gIdx] = PackageFile{plan.packages[p].Name + "/" + group.name, content.String()}
	})

	for _, err := range groupErrs {
		if err != nil {
			return nil, err
		}
	}
	result := &PackageResult{
		Format:   "gopurs/go-packages-v1",
		Packages: plan.packages,
		Files:    rendered,
		Entries:  []SymbolPlacement{},
		PlanHash: plan.hash,
	}
	return completePackageRendering(request, graph, plan, result, imports)
}
