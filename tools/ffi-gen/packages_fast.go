package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
)

// requires full go/types resolution (explicit record field renaming, dot
// imports, cross-file unexported member access, ambiguous external imports or
// unresolved identifiers), or (nil, true, err) on a deterministic input error.
func tryPackageSourcesFast(request PackageRequest, density uint64) (*PackageResult, bool, error) {
	if request.PackagePath == "" || request.GoVersion == "" || len(request.Files) == 0 {
		return nil, true, fmt.Errorf("Go source binding requires a package, Go version and source files")
	}
	if types.SizesFor("gc", request.Arch) == nil {
		return nil, true, fmt.Errorf("unsupported Go target architecture: %s", request.Arch)
	}
	if density == 0 {
		return nil, true, fmt.Errorf("zero package anchor density")
	}
	inputs := append([]SourceInput(nil), request.Files...)
	sort.Slice(inputs, func(i, j int) bool { return inputs[i].Path < inputs[j].Path })
	for i, input := range inputs {
		if input.Owner == "" || input.Path == "" || (i > 0 && input.Path == inputs[i-1].Path) {
			return nil, true, fmt.Errorf("missing owner or duplicate Go source path: %q", input.Path)
		}
		if path.Base(input.Path) != input.Path || !strings.HasSuffix(input.Path, ".go") {
			return nil, true, fmt.Errorf("package source must have a unique Go basename: %s", input.Path)
		}
		namespace, _, ok := strings.Cut(input.Owner, "/")
		if !ok || (namespace != "generated" && namespace != "ffi") || input.Module == "" {
			return nil, true, fmt.Errorf("package source requires generated/ffi owner and module: %s", input.Path)
		}
		if len(input.Records) > 0 || strings.Contains(input.Content, "/*gopurs:record-") {
			return nil, false, nil
		}
	}

	fastUnits := make([]fastUnit, len(inputs))
	parallelFor(len(inputs), func(i int) {
		input := inputs[i]
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, input.Path, input.Content, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			fastUnits[i].parseErr = err
			return
		}
		tokFile := fset.File(file.Pos())
		fu := fastUnit{
			index:           i,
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
				fastUnits[i] = fu
				return
			}
			if target == "C" {
				fu.parseErr = fmt.Errorf("cgo must remain in a native package: %s", input.Path)
				fastUnits[i] = fu
				return
			}
			fu.allImports = append(fu.allImports, target)
			if spec.Name != nil {
				if spec.Name.Name == "." {
					fu.fallback = true
					fastUnits[i] = fu
					return
				}
				if spec.Name.Name == "_" {
					fu.blankImports[target] = true
				} else {
					if _, dup := fu.fileImports[spec.Name.Name]; dup {
						fu.fallback = true
						fastUnits[i] = fu
						return
					}
					fu.fileImports[spec.Name.Name] = target
				}
			} else {
				localName := defaultImportPackageName(target)
				if !isValidGoIdent(localName) {
					fu.fallback = true
					fastUnits[i] = fu
					return
				}
				if _, dup := fu.fileImports[localName]; dup {
					fu.fallback = true
					fastUnits[i] = fu
					return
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
						fastUnits[i] = fu
						return
					}
					recvName, ok := receiverBaseTypeName(decl.Recv.List[0].Type)
					if !ok {
						fu.fallback = true
						fastUnits[i] = fu
						return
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
						fastUnits[i] = fu
						return
					}
					if initIndex < len(input.Initializers) {
						if annotation != nil && *annotation != input.Initializers[initIndex] {
							fu.parseErr = fmt.Errorf("conflicting initializer identity in %s", input.Path)
							fastUnits[i] = fu
							return
						}
						bound.Symbols = append(bound.Symbols, input.Initializers[initIndex])
					} else if annotation != nil {
						bound.Symbols = append(bound.Symbols, *annotation)
					} else if strings.HasPrefix(input.Owner, "ffi/") {
						bound.Symbols = append(bound.Symbols, SourceSymbol{input.Owner, fmt.Sprintf("init/%d", initIndex)})
					} else {
						fu.parseErr = fmt.Errorf("missing generated initializer identity in %s", input.Path)
						fastUnits[i] = fu
						return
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
				fastUnits[i] = fu
				return
			}
			unit.bound.Declarations = append(unit.bound.Declarations, bound)
		}
		if len(input.Initializers) > initIndex {
			fu.parseErr = fmt.Errorf("unused initializer identities in %s", input.Path)
			fastUnits[i] = fu
			return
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
		fastUnits[i] = fu
	})

	// Check parse errors and fallbacks in deterministic sorted order.
	coalesced := true
	for i := range fastUnits {
		if fastUnits[i].parseErr != nil {
			return nil, true, fastUnits[i].parseErr
		}
		if fastUnits[i].fallback {
			if os.Getenv("GOPURS_TRACE_FAST_PKG") == "1" {
				fmt.Fprintf(os.Stderr, "[fast-pkg] fallback in parse unit %s: %s\n", fastUnits[i].unit.input.Path, fastUnits[i].fallbackReason)
			}
			return nil, false, nil
		}
		if !fastUnits[i].coalesceOK {
			coalesced = false
		}
	}

	// Build global symbol tables and declarationGraph sequentially (fast, O(N)).
	graph := &declarationGraph{
		byUnit:      map[*sourceUnit][]int{},
		bySymbol:    map[SourceSymbol]int{},
		attach:      map[int][]int{},
		annotations: map[*sourceUnit][]sourceEdit{},
	}
	units := make([]*sourceUnit, len(fastUnits))
	topLevelByName := map[string]int{}
	topLevelTypesRaw := map[string]ast.Expr{}
	unexportedMemberFiles := map[string]map[int]bool{}
	identities := map[SourceSymbol]string{}
	allImports := map[string]bool{}
	unitIndexOf := make([]int, 0, len(fastUnits)*4)

	for i := range fastUnits {
		fu := &fastUnits[i]
		unit := fu.unit
		units[i] = unit
		if len(fu.annotations) > 0 {
			graph.annotations[unit] = fu.annotations
		}
		for _, imp := range fu.allImports {
			allImports[imp] = true
		}
		for _, m := range fu.unexportedMembers {
			if unexportedMemberFiles[m] == nil {
				unexportedMemberFiles[m] = map[int]bool{}
			}
			unexportedMemberFiles[m][i] = true
		}
		for name, ty := range fu.typeDefs {
			topLevelTypesRaw[name] = ty
		}
		for declIdx, bound := range unit.bound.Declarations {
			id := len(graph.declarations)
			graph.byUnit[unit] = append(graph.byUnit[unit], id)
			graph.declarations = append(graph.declarations, packageDeclaration{unit: unit, index: declIdx})
			graph.edges = append(graph.edges, map[int]bool{})
			graph.parent = append(graph.parent, id)
			unitIndexOf = append(unitIndexOf, i)
			for _, symbol := range bound.Symbols {
				if symbol.Owner != unit.input.Owner || symbol.Name == "" {
					return nil, true, fmt.Errorf("invalid Go declaration identity in %s: %+v", unit.input.Path, symbol)
				}
				if previous, exists := identities[symbol]; exists {
					return nil, true, fmt.Errorf("duplicate Go declaration identity in %s and %s: %+v", previous, unit.input.Path, symbol)
				}
				identities[symbol] = unit.input.Path
				graph.bySymbol[symbol] = id
				if bound.Kind != "method" && bound.Kind != "init" && !strings.HasPrefix(symbol.Name, "blank/") {
					if _, dup := topLevelByName[symbol.Name]; dup {
						// Duplicate package-level name across files -> fall back to go/types for exact diagnostic.
						return nil, false, nil
					}
					topLevelByName[symbol.Name] = id
				}
			}
		}
	}

	// Classify top-level type definitions (struct vs map/slice vs other), following aliases.
	topLevelTypeKind := make(map[string]byte, len(topLevelTypesRaw))
	for name := range topLevelTypesRaw {
		cur := topLevelTypesRaw[name]
		kind := byte('o')
		for depth := 0; depth < 8 && cur != nil; depth++ {
			switch t := cur.(type) {
			case *ast.ParenExpr:
				cur = t.X
			case *ast.StructType:
				kind = 's'
				cur = nil
			case *ast.MapType, *ast.ArrayType:
				kind = 'm'
				cur = nil
			case *ast.Ident:
				next, ok := topLevelTypesRaw[t.Name]
				if !ok {
					cur = nil
				} else {
					cur = next
				}
			default:
				cur = nil
			}
		}
		topLevelTypeKind[name] = kind
	}

	// Build identities, unites for ffi / Get_+cache_+once_+Call_ / methods / register inits.
	for id := range graph.declarations {
		declaration := &graph.declarations[id]
		unit, index := declaration.unit, declaration.index
		bound := unit.bound.Declarations[index]
		namespace, _, _ := strings.Cut(unit.input.Owner, "/")
		names := make([]string, 0, len(bound.Symbols))
		for _, symbol := range bound.Symbols {
			names = append(names, symbol.Name)
		}
		sort.Strings(names)
		if bound.Kind != "method" && bound.Kind != "init" {
			declaration.identity = []any{"gopurs/symbol-v1", namespace, unit.input.Module, bound.Kind, names}
		}
		if namespace == "ffi" {
			graph.unite(id, graph.byUnit[unit][0])
		}
		for _, name := range names {
			if bound.Kind == "function" && strings.HasPrefix(name, "Get_") {
				suffix := strings.TrimPrefix(name, "Get_")
				cache, hasCache := graph.bySymbol[SourceSymbol{unit.input.Owner, "cache_" + suffix}]
				once, hasOnce := graph.bySymbol[SourceSymbol{unit.input.Owner, "once_" + suffix}]
				if hasCache && hasOnce {
					graph.unite(id, cache)
					graph.unite(id, once)
				}
				if worker, ok := graph.bySymbol[SourceSymbol{unit.input.Owner, "Call_" + suffix}]; ok {
					graph.unite(id, worker)
				}
			}
		}
	}

	for id := range graph.declarations {
		declaration := &graph.declarations[id]
		unit, index := declaration.unit, declaration.index
		bound := unit.bound.Declarations[index]
		namespace, _, _ := strings.Cut(unit.input.Owner, "/")
		prefix := []any{"gopurs/symbol-v1", namespace, unit.input.Module}
		switch bound.Kind {
		case "method":
			recvName := fastUnits[unitIndexOf[id]].methodReceivers[index]
			receiver, ok := topLevelByName[recvName]
			if !ok {
				return nil, false, nil
			}
			graph.unite(id, receiver)
			graph.attach[receiver] = append(graph.attach[receiver], id)
			graph.uniteList = append(graph.uniteList, [2]int{id, receiver})
			method := unit.decls[index].(*ast.FuncDecl)
			declaration.identity = append(prefix, "method", graph.declarations[receiver].identity, []string{method.Name.Name})
		case "init":
			name := bound.Symbols[0].Name
			if namespace == "ffi" {
				graph.initializers = append(graph.initializers, id)
				declaration.identity = append(prefix, "init-slot", []string{"init#" + strings.TrimPrefix(name, "init/")})
				declaration.anchor = sourceHash(identityJSON([]string{"gopurs/ffi-init-atom-v1", unit.input.Module}))
			} else if constructor, ok := strings.CutPrefix(name, "register/"); ok {
				target, found := graph.bySymbol[SourceSymbol{unit.input.Owner, constructor}]
				if !found || unit.bound.Declarations[index].Symbols[0].Owner != unit.input.Owner || graph.declarations[target].identity == nil {
					return nil, true, fmt.Errorf("missing initializer constructor: %+v", bound.Symbols[0])
				}
				graph.unite(id, target)
				graph.attach[target] = append(graph.attach[target], id)
				graph.uniteList = append(graph.uniteList, [2]int{id, target})
				graph.unorderedInits = append(graph.unorderedInits, id)
				declaration.identity = append(prefix, "struct-getter", graph.declarations[target].identity)
			} else {
				graph.initializers = append(graph.initializers, id)
				declaration.identity = append(prefix, "initializer", name)
			}
		}
		declaration.key = sourceHash(identityJSON(declaration.identity))
		if declaration.anchor == "" {
			declaration.anchor = declaration.key
		}
	}

	// Parallel lexical scope walk across all declarations.
	nDecls := len(graph.declarations)
	declInfos := make([]fastDeclInfo, nDecls)
	parallelFor(len(fastUnits), func(uIdx int) {
		fu := &fastUnits[uIdx]
		unit := fu.unit
		ids := graph.byUnit[unit]
		for _, id := range ids {
			decl := unit.decls[graph.declarations[id].index]
			walker := fastScopeWalker{
				unitIdx:               uIdx,
				tokFile:               unit.token,
				fileImports:           fu.fileImports,
				topLevelByName:        topLevelByName,
				topLevelTypeKind:      topLevelTypeKind,
				unexportedMemberFiles: unexportedMemberFiles,
				edgeSeen:              map[int]bool{},
				reserved:              map[string]bool{},
			}
			walker.visitTopDecl(decl)
			if walker.fallback {
				declInfos[id].fallback = true
				declInfos[id].fallbackReason = walker.fallbackReason
				return
			}
			hasVarInit := false
			isPureVar := false
			if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.VAR {
				isGenerated := strings.HasPrefix(unit.input.Owner, "generated/")
				isFFI := strings.HasPrefix(unit.input.Owner, "ffi/")
				allPure := isGenerated || isFFI
				for _, spec := range gd.Specs {
					vs, ok := spec.(*ast.ValueSpec)
					if !ok {
						allPure = false
						continue
					}
					if isFFI && allPure {
						if len(vs.Names) == 0 {
							allPure = false
						}
						for _, name := range vs.Names {
							if !isGeneratedFFIBridgeVarName(name.Name) {
								allPure = false
								break
							}
						}
					}
					if len(vs.Values) > 0 {
						hasVarInit = true
						if allPure {
							for _, expr := range vs.Values {
								if !isPureInitExprFast(fu.fileImports, topLevelTypeKind, expr) {
									allPure = false
									break
								}
							}
						}
					}
				}
				isPureVar = hasVarInit && allPure
			}
			reservedSlice := make([]string, 0, len(walker.reserved))
			for name := range walker.reserved {
				reservedSlice = append(reservedSlice, name)
			}
			var unexpRefs []string
			if len(walker.unexportedRefs) > 0 {
				unexpRefs = make([]string, 0, len(walker.unexportedRefs))
				for name := range walker.unexportedRefs {
					unexpRefs = append(unexpRefs, name)
				}
			}
			declInfos[id] = fastDeclInfo{
				edges:          walker.edges,
				unites:         walker.unites,
				pkgRefs:        walker.pkgRefs,
				importEdits:    walker.importEdits,
				reserved:       reservedSlice,
				unexportedRefs: unexpRefs,
				hasVarInit:     hasVarInit,
				isPureVar:      isPureVar,
			}
		}
	})

	// Merge edges & unites in deterministic declaration order; check any fallback.
	varInitDecls := []int{}
	unexpCheckDecls := []int{}
	for id := 0; id < nDecls; id++ {
		if declInfos[id].fallback {
			if os.Getenv("GOPURS_TRACE_FAST_PKG") == "1" {
				fmt.Fprintf(os.Stderr, "[fast-pkg] fallback in decl %s: %s\n", graph.declarations[id].unit.input.Path, declInfos[id].fallbackReason)
			}
			return nil, false, nil
		}
		for _, provider := range declInfos[id].edges {
			graph.edges[id][provider] = true
		}
		for _, provider := range declInfos[id].unites {
			graph.unite(id, provider)
			graph.uniteList = append(graph.uniteList, [2]int{id, provider})
		}
		if declInfos[id].hasVarInit && !declInfos[id].isPureVar {
			varInitDecls = append(varInitDecls, id)
		}
		if len(declInfos[id].unexportedRefs) > 0 {
			unexpCheckDecls = append(unexpCheckDecls, id)
		}
	}

	// Verify cross-file unexported member accesses by graph reachability:
	// declaration D in file B can only hold a value of a type declared in file A
	// (A != B) if some declaration of file A is reachable from D in graph.edges.
	if len(unexpCheckDecls) > 0 {
		for _, id := range unexpCheckDecls {
			selfUnit := unitIndexOf[id]
			targetUnits := map[int]string{}
			for _, name := range declInfos[id].unexportedRefs {
				for ownerUnit := range unexportedMemberFiles[name] {
					if ownerUnit != selfUnit {
						targetUnits[ownerUnit] = name
					}
				}
			}
			if len(targetUnits) == 0 {
				continue
			}
			visited := map[int]bool{id: true}
			stack := []int{id}
			for len(stack) > 0 {
				cur := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				for next := range graph.edges[cur] {
					if visited[next] {
						continue
					}
					visited[next] = true
					if memberName, hit := targetUnits[unitIndexOf[next]]; hit {
						if graph.root(id) != graph.root(next) {
							if os.Getenv("GOPURS_TRACE_FAST_PKG") == "1" {
								fmt.Fprintf(os.Stderr, "[fast-pkg] unite reachable cross-file unexported member %q: %s <-> %s\n",
									memberName, graph.declarations[id].unit.input.Path, graph.declarations[next].unit.input.Path)
							}
							graph.edges[id][next] = true
							graph.unite(id, next)
							graph.uniteList = append(graph.uniteList, [2]int{id, next})
						}
					}
					stack = append(stack, next)
				}
			}
		}
	}

	// Compute Go-spec initialization order for non-pure var initializers.
	if len(varInitDecls) > 0 {
		orderedVars, ok := computeVarInitOrder(varInitDecls, graph.edges)
		if !ok {
			// Cycle among var initializers -> let go/types report exact diagnostic.
			return nil, false, nil
		}
		graph.initializers = append(orderedVars, graph.initializers...)
	}
	for i := 1; i < len(graph.initializers); i++ {
		graph.edges[graph.initializers[i]][graph.initializers[i-1]] = true
	}

	var live []bool
	if request.PruneDead {
		live = pruneGraphToLive(graph, request.Entries)
	}
	plan, err := planPackagesWithLive(graph, density, live, request.Entries)
	if err != nil {
		return nil, true, err
	}
	if request.PruneDead && live != nil {
		prunedImports := map[string]bool{}
		for i := range fastUnits {
			fu := &fastUnits[i]
			hasLive := false
			for _, id := range graph.byUnit[fu.unit] {
				if live[id] {
					hasLive = true
					break
				}
			}
			if hasLive {
				for _, imp := range fu.allImports {
					prunedImports[imp] = true
				}
			} else {
				for imp := range fu.blankImports {
					prunedImports[imp] = true
				}
			}
		}
		allImports = prunedImports
	}

	res, err := renderPackagesFast(request, fastUnits, graph, plan, declInfos, coalesced, allImports)
	return res, true, err
}

// computeVarInitOrder topologically orders non-pure package variable initializers
// according to Go's package initialization rule: earliest in declaration order
// whose transitive variable dependencies are already initialized.
func computeVarInitOrder(vars []int, edges []map[int]bool) ([]int, bool) {
	if len(vars) <= 1 {
		return vars, true
	}
	isVar := make(map[int]int, len(vars))
	for idx, id := range vars {
		isVar[id] = idx
	}
	k := len(vars)
	deps := make([][]int, k)
	inDeg := make([]int, k)
	rdeps := make([][]int, k)
	for i, start := range vars {
		visited := map[int]bool{start: true}
		stack := make([]int, 0, len(edges[start]))
		for next := range edges[start] {
			if !visited[next] {
				visited[next] = true
				stack = append(stack, next)
			}
		}
		for len(stack) > 0 {
			cur := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if depIdx, ok := isVar[cur]; ok && depIdx != i {
				deps[i] = append(deps[i], depIdx)
				rdeps[depIdx] = append(rdeps[depIdx], i)
				inDeg[i]++
			}
			for next := range edges[cur] {
				if !visited[next] {
					visited[next] = true
					stack = append(stack, next)
				}
			}
		}
	}
	ordered := make([]int, 0, k)
	done := make([]bool, k)
	for len(ordered) < k {
		picked := -1
		for i := 0; i < k; i++ {
			if !done[i] && inDeg[i] == 0 {
				picked = i
				break
			}
		}
		if picked < 0 {
			return nil, false
		}
		done[picked] = true
		ordered = append(ordered, vars[picked])
		for _, dependent := range rdeps[picked] {
			inDeg[dependent]--
		}
	}
	return ordered, true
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
