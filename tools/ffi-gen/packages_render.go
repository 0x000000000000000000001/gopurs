package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
)

type sourceEdit struct {
	start, end int
	text       string
	qualifier  string
}

func writeSourceEdits(buffer *strings.Builder, text string, start, end int, edits []sourceEdit, aliases map[string]string) error {
	sort.Slice(edits, func(i, j int) bool { return edits[i].start < edits[j].start })
	for _, edit := range edits {
		if edit.start < start || edit.end <= edit.start || edit.end > end {
			return fmt.Errorf("overlapping or out-of-range Go package edit")
		}
		buffer.WriteString(text[start:edit.start])
		if edit.qualifier != "" {
			buffer.WriteString(aliases[edit.qualifier])
		}
		buffer.WriteString(edit.text)
		start = edit.end
	}
	buffer.WriteString(text[start:end])
	return nil
}

func renderPackages(request PackageRequest, graph *declarationGraph, plan *packagePlan) (*PackageResult, error) {
	// File-level build/line directives retain their original file boundaries.
	// Ordinary generated/FFI sources share one file per package: this does not
	// change the dependency partition, variable initialization or init order.
	coalesced := true
	for _, unit := range graph.sources.units {
		prefix := unit.input.Content[:unit.token.Offset(unit.file.Package)]
		if strings.Contains(prefix, "//go:") || strings.Contains(prefix, "// +build") || strings.Contains(prefix, "//line ") {
			coalesced = false
		}
		for _, group := range unit.file.Comments {
			for _, comment := range group.List {
				if strings.HasPrefix(comment.Text, "// gopurs-source-") || strings.HasPrefix(comment.Text, "//line ") || strings.HasPrefix(comment.Text, "/*line ") {
					coalesced = false
				}
			}
		}
	}
	type sourceFragment struct {
		unit *sourceUnit
		ids  []int
	}
	byPackage := make([][]sourceFragment, len(plan.packages))
	imports := map[string]bool{}
	for _, unit := range graph.sources.units {
		byPlacement := map[int][]int{}
		hasLive := false
		for _, id := range graph.byUnit[unit] {
			p := plan.placement[id]
			if p < 0 {
				continue
			}
			hasLive = true
			byPlacement[p] = append(byPlacement[p], id)
		}
		for p, ids := range byPlacement {
			byPackage[p] = append(byPackage[p], sourceFragment{unit, ids})
		}
		for _, spec := range unit.file.Imports {
			target, _ := strconv.Unquote(spec.Path.Value)
			if target == "C" {
				return nil, fmt.Errorf("cgo must remain in a native package: %s", unit.input.Path)
			}
			if hasLive || !request.PruneDead || (spec.Name != nil && spec.Name.Name == "_") {
				imports[target] = true
			}
		}
	}
	result := &PackageResult{Format: "gopurs/go-packages-v1", Packages: plan.packages, Files: []PackageFile{}, Entries: []SymbolPlacement{}, PlanHash: plan.hash}
	sources := graph.sources
	type fileGroup struct {
		placement int
		fragments []sourceFragment
		name      string
	}
	groups := []fileGroup{}
	packageReserved := make([]map[string]bool, len(plan.packages))
	for p, fragments := range byPackage {
		sort.Slice(fragments, func(i, j int) bool { return fragments[i].unit.input.Path < fragments[j].unit.input.Path })
		packageReserved[p] = map[string]bool{}
		for _, fragment := range fragments {
			for _, id := range fragment.ids {
				for _, symbol := range fragment.unit.bound.Declarations[graph.declarations[id].index].Symbols {
					packageReserved[p][symbol.Name] = true
				}
			}
		}
		if coalesced {
			groups = append(groups, fileGroup{p, fragments, packageBundleName})
		} else {
			for _, fragment := range fragments {
				groups = append(groups, fileGroup{p, []sourceFragment{fragment}, fragment.unit.input.Path})
			}
		}
	}
	// Typed edits are collected while discovering imports and reserved names.
	// Their import aliases become known only after that complete first pass.
	editsByDeclaration := make([][]sourceEdit, len(graph.declarations))
	for _, group := range groups {
		p, fragments := group.placement, group.fragments
		reserved, needed, blank := map[string]bool{}, map[string]bool{}, map[string]bool{}
		for name := range packageReserved[p] {
			reserved[name] = true
		}
		preferred := map[string]map[string]bool{}
		selectors := map[*ast.Ident]bool{}
		var failure error
		for _, fragment := range fragments {
			unit := fragment.unit
			dotted := map[string]bool{}
			for _, spec := range unit.file.Imports {
				target, _ := strconv.Unquote(spec.Path.Value)
				if spec.Name != nil {
					if spec.Name.Name == "." {
						dotted[target] = true
					}
					if spec.Name.Name == "_" {
						blank[target] = true
					}
				}
			}
			for _, id := range fragment.ids {
				ast.Inspect(unit.decls[graph.declarations[id].index], func(node ast.Node) bool {
					if selector, ok := node.(*ast.SelectorExpr); ok && len(dotted) > 0 {
						selectors[selector.Sel] = true
					}
					ident, ok := node.(*ast.Ident)
					if !ok || failure != nil {
						return failure == nil
					}
					object := sources.info.Uses[ident]
					fieldObject := object
					if fieldObject == nil {
						fieldObject = sources.info.Defs[ident]
					}
					fieldName := graph.recordField(fieldObject)
					if fieldName != "" {
						editsByDeclaration[id] = append(editsByDeclaration[id], sourceEdit{
							start: unit.token.Offset(ident.Pos()), end: unit.token.Offset(ident.End()), text: fieldName,
						})
					}
					object = sourceOrigin(object)
					if imported, ok := object.(*types.PkgName); ok {
						target := imported.Imported().Path()
						needed[target] = true
						if preferred[target] == nil {
							preferred[target] = map[string]bool{}
						}
						preferred[target][imported.Name()] = true
						if fieldName == "" {
							editsByDeclaration[id] = append(editsByDeclaration[id], sourceEdit{
								start: unit.token.Offset(ident.Pos()), end: unit.token.Offset(ident.End()), qualifier: target,
							})
						}
						return true
					}
					reserved[ident.Name] = true
					if object == nil {
						return true
					}
					target := ""
					if !selectors[ident] && object.Pkg() != nil && dotted[object.Pkg().Path()] && object.Parent() == object.Pkg().Scope() {
						target = object.Pkg().Path()
						needed[target] = true
					} else if symbol, ok := sources.owned[object]; ok {
						if method, ok := object.(*types.Func); ok && receiverObject(method) != nil {
							return true
						}
						provider := plan.placement[graph.bySymbol[symbol]]
						if provider != p {
							if !object.Exported() {
								failure = fmt.Errorf("private symbol crosses packages: %+v", symbol)
								return false
							}
							target = request.PackagePath + "/" + plan.packages[provider].Name
							needed[target] = true
						}
					}
					if fieldName == "" && target != "" {
						editsByDeclaration[id] = append(editsByDeclaration[id], sourceEdit{
							start: unit.token.Offset(ident.Pos()), end: unit.token.Offset(ident.End()),
							text: "." + ident.Name, qualifier: target,
						})
					}
					return true
				})
			}
		}
		if failure != nil {
			return nil, failure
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
		// Keep an existing external alias only when every use agrees, and no
		// declaration/local name or other import can shadow it after coalescing.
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
		paths := []string{}
		for target := range needed {
			if aliases[target] == "" {
				paths = append(paths, target)
			}
		}
		generated, err := packageAliases(paths, reserved)
		if err != nil {
			return nil, err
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
		// Most bytes are retained source text. Reserve their size once, then
		// splice edits directly into the final file instead of copying every
		// declaration through another growing buffer.
		sourceBytes := 0
		for _, fragment := range fragments {
			for _, id := range fragment.ids {
				decl := fragment.unit.bound.Declarations[graph.declarations[id].index]
				sourceBytes += decl.End - decl.Start + 1
			}
		}
		content.Grow(sourceBytes)
		if !coalesced {
			unit := fragments[0].unit
			content.WriteString(unit.input.Content[:unit.token.Offset(unit.file.Package)])
		}
		fmt.Fprintf(&content, "package %s\n", plan.packages[p].Name)
		writePackageImports(&content, aliases)
		for _, fragment := range fragments {
			unit := fragment.unit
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
				edits := editsByDeclaration[id]
				editsByDeclaration[id] = nil
				annotations := graph.annotations[unit]
				first := sort.Search(len(annotations), func(i int) bool { return annotations[i].start >= start })
				for _, annotation := range annotations[first:] {
					if annotation.end > unit.token.Offset(decl.End()) {
						break
					}
					edits = append(edits, annotation)
				}
				if err := writeSourceEdits(&content, unit.input.Content, start, unit.token.Offset(decl.End()), edits, aliases); err != nil {
					return nil, err
				}
				content.WriteByte('\n')
			}
			if coalesced {
				content.WriteString("// gopurs-source-end-v1\n")
			}
		}
		result.Files = append(result.Files, PackageFile{plan.packages[p].Name + "/" + group.name, content.String()})
	}
	return completePackageRendering(request, graph, plan, result, imports)
}

func completePackageRendering(request PackageRequest, graph *declarationGraph, plan *packagePlan, result *PackageResult, imports map[string]bool) (*PackageResult, error) {
	// All external packages initialized before the former monolithic package.
	// Retain that union even for an entry referencing only a small generated leaf.
	externalImports := map[string]string{}
	for p := range imports {
		externalImports[p] = "_"
	}
	var external strings.Builder
	external.WriteString("package init_external\n")
	writePackageImports(&external, externalImports)
	result.Files = append(result.Files, PackageFile{"init_external/init.go", external.String()})
	effects := map[int]bool{}
	for _, id := range graph.initializers {
		effects[plan.placement[id]] = true
	}
	for _, id := range graph.unorderedInits {
		effects[plan.placement[id]] = true
	}
	for p, pkg := range plan.packages {
		dependencies := map[string]string{}
		for _, name := range pkg.Dependencies {
			dependencies[request.PackagePath+"/"+name] = "_"
		}
		if effects[p] {
			dependencies[request.PackagePath+"/init_external"] = "_"
		}
		var content strings.Builder
		fmt.Fprintf(&content, "package %s\n", pkg.Name)
		writePackageImports(&content, dependencies)
		result.Files = append(result.Files, PackageFile{pkg.Name + "/zz_gopurs_order.go", content.String()})
	}
	retained := map[string]string{request.PackagePath + "/init_external": "_"}
	if n := len(graph.initializers); n > 0 {
		retained[request.PackagePath+"/"+plan.packages[plan.placement[graph.initializers[n-1]]].Name] = "_"
	}
	for _, id := range graph.unorderedInits {
		retained[request.PackagePath+"/"+plan.packages[plan.placement[id]].Name] = "_"
	}
	var initialization strings.Builder
	initialization.WriteString("package init_all\n")
	writePackageImports(&initialization, retained)
	result.Files = append(result.Files, PackageFile{"init_all/init.go", initialization.String()})
	for _, entry := range request.Entries {
		id, ok := graph.bySymbol[entry]
		if !ok || !ast.IsExported(entry.Name) || plan.placement[id] < 0 {
			return nil, fmt.Errorf("missing or private Go entry: %+v", entry)
		}
		result.Entries = append(result.Entries, SymbolPlacement{entry, request.PackagePath + "/" + plan.packages[plan.placement[id]].Name})
	}
	sort.Slice(result.Files, func(i, j int) bool { return result.Files[i].Path < result.Files[j].Path })
	for i := 1; i < len(result.Files); i++ {
		if result.Files[i-1].Path == result.Files[i].Path {
			return nil, fmt.Errorf("generated package file collision: %s", result.Files[i].Path)
		}
	}
	return result, nil
}

// This is the field ABI, not a capitalization heuristic. In particular, labels
// "type", "go__type", "a-b" and "a_minus_b" have distinct exported spellings.
func exportedRecordField(encoded string) (string, error) {
	if len(encoded)%4 != 0 {
		return "", fmt.Errorf("invalid UTF-16 record label: %q", encoded)
	}
	units := make([]uint16, 0, len(encoded)/4)
	ascii := encoded != ""
	for i := 0; i < len(encoded); i += 4 {
		value, err := strconv.ParseUint(encoded[i:i+4], 16, 16)
		if err != nil || strings.ToLower(encoded[i:i+4]) != encoded[i:i+4] {
			return "", fmt.Errorf("invalid UTF-16 record label: %q", encoded)
		}
		units = append(units, uint16(value))
		letter := value == '_' || value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z'
		ascii = ascii && (letter || i > 0 && value >= '0' && value <= '9')
	}
	if ascii {
		return "P_" + string(utf16.Decode(units)), nil
	}
	return "PX_" + encoded, nil
}

func bindRecordFields(sources *resolvedSources) (map[*types.Var]string, map[*sourceUnit][]sourceEdit, error) {
	// A tuple, ADT payload and record can have identical anonymous Go shapes.
	// Only explicit producer metadata owns a field rename, including in FFI.
	fields := map[*types.Var]string{}
	annotations := map[*sourceUnit][]sourceEdit{}
	for _, unit := range sources.units {
		declared := map[string]SourceRecord{}
		for _, layout := range unit.input.Records {
			if previous, exists := declared[layout.Type]; exists && identityJSON(previous.Labels) != identityJSON(layout.Labels) {
				return nil, nil, fmt.Errorf("ambiguous record labels in %s: %s", unit.input.Path, layout.Type)
			}
			declared[layout.Type] = layout
		}
		used := map[string]bool{}
		comments := []*ast.Comment{}
		markers := map[*ast.Comment]bool{}
		for _, group := range unit.file.Comments {
			for _, comment := range group.List {
				comments = append(comments, comment)
				if strings.HasPrefix(comment.Text, "/*gopurs:record-") {
					markers[comment] = false
				}
				if strings.HasPrefix(comment.Text, "//gopurs:init-v1:") {
					annotations[unit] = append(annotations[unit], sourceEdit{start: unit.token.Offset(comment.Pos()), end: unit.token.Offset(comment.End())})
				}
			}
		}
		var failure error
		ast.Inspect(unit.file, func(node ast.Node) bool {
			structure, ok := node.(*ast.StructType)
			if !ok || failure != nil {
				return failure == nil
			}
			spelling := unit.input.Content[unit.token.Offset(structure.Pos()):unit.token.Offset(structure.End())]
			layout, ok := declared[spelling]
			last := sort.Search(len(comments), func(i int) bool { return comments[i].End() >= structure.Fields.Closing }) - 1
			if last >= 0 {
				comment := comments[last]
				if _, marker := markers[comment]; marker && comment.Pos() > structure.Fields.Opening && strings.TrimSpace(unit.input.Content[unit.token.Offset(comment.End()):unit.token.Offset(structure.Fields.Closing)]) == "" {
					labels, err := recordAnnotation(comment.Text)
					if err != nil {
						failure = fmt.Errorf("%s: %w", unit.input.Path, err)
						return false
					}
					if ok && identityJSON(labels) != identityJSON(layout.Labels) {
						failure = fmt.Errorf("contradictory record annotation in %s", unit.input.Path)
						return false
					}
					layout, ok = SourceRecord{spelling, labels}, true
					markers[comment] = true
					annotations[unit] = append(annotations[unit], sourceEdit{start: unit.token.Offset(comment.Pos()), end: unit.token.Offset(comment.End())})
				}
			}
			if !ok {
				return true
			}
			used[spelling] = true
			objects := []*types.Var{}
			for _, field := range structure.Fields.List {
				if len(field.Names) == 0 {
					failure = fmt.Errorf("record metadata names an embedded Go field in %s", unit.input.Path)
					return false
				}
				for _, name := range field.Names {
					objects = append(objects, sources.info.Defs[name].(*types.Var).Origin())
				}
			}
			if len(objects) != len(layout.Labels) {
				failure = fmt.Errorf("record label count mismatch in %s: %s", unit.input.Path, spelling)
				return false
			}
			names := []string{}
			for i, label := range layout.Labels {
				name, err := exportedRecordField(label)
				if err != nil {
					failure = err
					return false
				}
				for _, previous := range names {
					if previous == name {
						failure = fmt.Errorf("duplicate record label in %s: %s", unit.input.Path, label)
						return false
					}
				}
				names = append(names, name)
				if previous, ok := fields[objects[i]]; ok && previous != name {
					failure = fmt.Errorf("ambiguous record field identity in %s: %s", unit.input.Path, objects[i].Name())
					return false
				}
				fields[objects[i]] = name
			}
			return true
		})
		if failure != nil {
			return nil, nil, failure
		}
		for spelling := range declared {
			if !used[spelling] {
				return nil, nil, fmt.Errorf("unused record metadata in %s: %s", unit.input.Path, spelling)
			}
		}
		for marker, used := range markers {
			if !used {
				return nil, nil, fmt.Errorf("record annotation outside its struct in %s at %d", unit.input.Path, unit.token.Offset(marker.Pos()))
			}
		}
		sort.Slice(annotations[unit], func(i, j int) bool { return annotations[unit][i].start < annotations[unit][j].start })
	}
	return fields, annotations, nil
}

func recordAnnotation(comment string) ([]string, error) {
	const prefix = "/*gopurs:record-v1:"
	if !strings.HasPrefix(comment, prefix) || !strings.HasSuffix(comment, "*/") {
		return nil, fmt.Errorf("unsupported record annotation: %s", comment)
	}
	count, encoded, ok := strings.Cut(strings.TrimSuffix(strings.TrimPrefix(comment, prefix), "*/"), ":")
	n, err := strconv.Atoi(count)
	if !ok || err != nil || n < 0 || strconv.Itoa(n) != count {
		return nil, fmt.Errorf("invalid record annotation count: %s", comment)
	}
	labels := strings.Split(encoded, ",")
	if n == 0 && encoded == "" {
		labels = []string{}
	}
	if len(labels) != n {
		return nil, fmt.Errorf("invalid record annotation labels: %s", comment)
	}
	return labels, nil
}

func writePackageImports(buffer *strings.Builder, imports map[string]string) {
	if len(imports) == 0 {
		return
	}
	buffer.WriteString("\nimport (\n")
	for _, p := range sortedKeys(imports) {
		fmt.Fprintf(buffer, "\t%s %s\n", imports[p], strconv.Quote(p))
	}
	buffer.WriteString(")\n")
}
