package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path"
	"sort"
	"strings"
)

// tryPackageSourcesFast partitions and renders Go packages without invoking
// go/types.Config.Check by resolving package-level symbols and external imports
// through Go's exact lexical scoping rules in parallel.
//
// Returns (result, true, nil) on success, (nil, false, nil) if any input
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
		fastUnits[i] = parseFastUnit(i, inputs[i])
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
