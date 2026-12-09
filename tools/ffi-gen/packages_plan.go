package main

import (
	"container/heap"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type packagePlan struct {
	packages  []GoPackage
	placement []int
	hash      string
}

// pruneGraphToLive computes exact Go declaration reachability from explicit
// entries, side-effectful initializers, and FFI blank declarations, following
// symbol edges, receiver->method attachments, and constructor->register-init
// attachments. Rebuilds DSU unions over live declarations only so dead Get_*
// wrappers or unused FFI functions cannot pull dead nodes into live packages.
func pruneGraphToLive(graph *declarationGraph, entries []SourceSymbol) []bool {
	if len(entries) == 0 {
		return nil
	}
	n := len(graph.declarations)
	live := make([]bool, n)
	queue := make([]int, 0, n/2)
	mark := func(id int) {
		if !live[id] {
			live[id] = true
			queue = append(queue, id)
		}
	}
	for _, entry := range entries {
		id, ok := graph.bySymbol[entry]
		if !ok {
			// Let completePackageRendering report the exact missing-entry diagnostic.
			return nil
		}
		mark(id)
	}
	for _, id := range graph.initializers {
		mark(id)
	}
	for id := 0; id < n; id++ {
		decl := &graph.declarations[id]
		if !strings.HasPrefix(decl.unit.input.Owner, "ffi/") {
			continue
		}
		bound := decl.unit.bound.Declarations[decl.index]
		for _, sym := range bound.Symbols {
			if strings.HasPrefix(sym.Name, "blank/") {
				mark(id)
				break
			}
		}
	}
	for len(queue) > 0 {
		cur := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		for provider := range graph.edges[cur] {
			mark(provider)
		}
		for _, attached := range graph.attach[cur] {
			mark(attached)
		}
	}
	// Rebuild DSU unions strictly over live declarations.
	for i := 0; i < n; i++ {
		graph.parent[i] = i
	}
	for unit, ids := range graph.byUnit {
		if !strings.HasPrefix(unit.input.Owner, "ffi/") {
			continue
		}
		firstLive := -1
		for _, id := range ids {
			if !live[id] {
				continue
			}
			if firstLive < 0 {
				firstLive = id
			} else {
				graph.unite(id, firstLive)
			}
		}
	}
	for id := 0; id < n; id++ {
		if !live[id] {
			continue
		}
		decl := &graph.declarations[id]
		bound := decl.unit.bound.Declarations[decl.index]
		if bound.Kind != "function" {
			continue
		}
		for _, sym := range bound.Symbols {
			if strings.HasPrefix(sym.Name, "Get_") {
				suffix := strings.TrimPrefix(sym.Name, "Get_")
				if c, ok := graph.bySymbol[SourceSymbol{decl.unit.input.Owner, "cache_" + suffix}]; ok && live[c] {
					if o, ok := graph.bySymbol[SourceSymbol{decl.unit.input.Owner, "once_" + suffix}]; ok && live[o] {
						graph.unite(id, c)
						graph.unite(id, o)
					}
				}
				if w, ok := graph.bySymbol[SourceSymbol{decl.unit.input.Owner, "Call_" + suffix}]; ok && live[w] {
					graph.unite(id, w)
				}
			}
		}
	}
	for _, pair := range graph.uniteList {
		if live[pair[0]] && live[pair[1]] {
			graph.unite(pair[0], pair[1])
		}
	}
	keptUnordered := graph.unorderedInits[:0]
	for _, id := range graph.unorderedInits {
		if live[id] {
			keptUnordered = append(keptUnordered, id)
		}
	}
	graph.unorderedInits = keptUnordered
	return live
}

func planPackagesWithLive(graph *declarationGraph, density uint64, live []bool, entries []SourceSymbol) (*packagePlan, error) {
	if density == 0 {
		return nil, fmt.Errorf("zero package anchor density")
	}
	n := len(graph.declarations)
	oldToNew := make([]int, n)
	newToOld := make([]int, 0, n)
	for i := 0; i < n; i++ {
		if live == nil || live[i] {
			oldToNew[i] = len(newToOld)
			newToOld = append(newToOld, i)
		} else {
			oldToNew[i] = -1
		}
	}
	m := len(newToOld)
	edges := make([][]int, m)
	// Bidirectional ownership edges let the same SCC implementation absorb unions.
	for newCaller, oldCaller := range newToOld {
		root := graph.root(oldCaller)
		if root != oldCaller && oldToNew[root] >= 0 {
			newRoot := oldToNew[root]
			edges[newCaller] = append(edges[newCaller], newRoot)
			edges[newRoot] = append(edges[newRoot], newCaller)
		}
		for provider := range graph.edges[oldCaller] {
			if newProv := oldToNew[provider]; newProv >= 0 {
				edges[newCaller] = append(edges[newCaller], newProv)
			}
		}
	}
	components := stronglyConnected(edges)
	componentOf, keys := make([]int, m), make([]string, len(components))
	componentModules := make([]string, len(components))
	seenKeys := map[string]bool{}
	for id, component := range components {
		anchors := map[string]bool{}
		primaryModule := ""
		for _, node := range component {
			componentOf[node] = id
			oldNode := newToOld[node]
			anchors[graph.declarations[oldNode].anchor] = true
			mod := graph.declarations[oldNode].unit.input.Module
			if primaryModule == "" || mod < primaryModule {
				primaryModule = mod
			}
		}
		componentModules[id] = primaryModule
		keys[id] = sourceHash(strings.Join(sortedKeys(anchors), "\n") + "\n")
		if seenKeys[keys[id]] {
			return nil, fmt.Errorf("component identity collision: %s", keys[id])
		}
		seenKeys[keys[id]] = true
	}
	dag := make([]map[int]bool, len(components))
	for i := range dag {
		dag[i] = map[int]bool{}
	}
	for caller, providers := range edges {
		for _, provider := range providers {
			a, b := componentOf[caller], componentOf[provider]
			if a != b {
				dag[a][b] = true
			}
		}
	}
	callers, pending := make([][]int, len(dag)), make([]int, len(dag))
	for caller, providers := range dag {
		pending[caller] = len(providers)
		for provider := range providers {
			callers[provider] = append(callers[provider], caller)
		}
	}
	entryModules := map[string]bool{}
	for _, entry := range entries {
		if id, ok := graph.bySymbol[entry]; ok {
			entryModules[graph.declarations[id].unit.input.Module] = true
		}
	}
	uniqueModules := map[string]bool{}
	for _, mod := range componentModules {
		uniqueModules[mod] = true
	}
	largeProject := density > 1 && len(uniqueModules) > 320
	// Track distinct external caller modules per module so shared utility
	// modules do not coalesce with unrelated high-fan-out modules (which would
	// inflate Go's direct-importer recompilation blast radius on incremental edits).
	modExternalCallers := map[string]map[string]bool{}
	if density > 1 && len(uniqueModules) > 80 {
		for provider, cs := range callers {
			provMod := componentModules[provider]
			if provMod == "" {
				continue
			}
			for _, caller := range cs {
				callerMod := componentModules[caller]
				if callerMod != "" && callerMod != provMod {
					s := modExternalCallers[provMod]
					if s == nil {
						s = map[string]bool{}
						modExternalCallers[provMod] = s
					}
					s[callerMod] = true
				}
			}
		}
	}
	// On large projects, tie-break ready components by fanout bucket
	// (0: high-fanout >12, 1: mid-shared 4..12, 2: leaf 0..3) before module
	// name so alphabetical order does not alternate high/mid/leaf modules and
	// shatter the graph into thousands of tiny packages.
	var componentBuckets []uint8
	if largeProject {
		componentBuckets = make([]uint8, len(dag))
		for id := range dag {
			nCallers := len(modExternalCallers[componentModules[id]])
			switch {
			case nCallers > 12:
				componentBuckets[id] = 0
			case nCallers >= 4:
				componentBuckets[id] = 1
			default:
				componentBuckets[id] = 2
			}
		}
	}
	ready := &anchorQueue{buckets: componentBuckets, modules: componentModules, keys: keys}
	sameModuleReady := &anchorQueue{keys: keys}
	for caller := range dag {
		if pending[caller] == 0 {
			heap.Push(ready, caller)
		}
	}
	moduleMod := uint64(3)
	if density > 1 {
		switch {
		case len(uniqueModules) > 320:
			moduleMod = uint64(len(uniqueModules) / 20)
		case len(uniqueModules) > 80:
			moduleMod = 16
		case len(uniqueModules) > 24:
			moduleMod = 8
		}
	}
	effectiveDensity := density
	if uint64(len(components)) > density*40 {
		effectiveDensity = uint64(len(components)) / 40
	}
	plan := &packagePlan{placement: make([]int, n)}
	for i := range plan.placement {
		plan.placement[i] = -1
	}
	packageNames := map[string]bool{}
	seenModules := map[string]bool{}
	visited := 0
	currentModule := ""
	currentBytes := 0
	currentPkgMaxModCallers := 0
	currentPkgCallers := map[string]bool{}
	for sameModuleReady.Len() > 0 || ready.Len() > 0 {
		var id int
		if sameModuleReady.Len() > 0 {
			id = heap.Pop(sameModuleReady).(int)
		} else {
			id = heap.Pop(ready).(int)
			for ready.Len() > 0 && componentModules[ready.nodes[0]] == componentModules[id] {
				heap.Push(sameModuleReady, heap.Pop(ready).(int))
			}
		}
		visited++
		mod := componentModules[id]
		anchor, _ := hex.DecodeString(keys[id][:16])
		boundary := !largeProject && binary.BigEndian.Uint64(anchor)%effectiveDensity == 0
		modCallers := modExternalCallers[mod]
		moduleBoundary := false
		if currentModule != "" && mod != currentModule {
			maxDecls := 220
			maxBytes := 100000
			if largeProject {
				maxDecls = 360
				maxBytes = 150000
			}
			if entryModules[mod] || entryModules[currentModule] {
				moduleBoundary = true
			} else if density > 1 && len(uniqueModules) > 80 && len(plan.packages) > 0 && (plan.packages[len(plan.packages)-1].Declarations >= maxDecls || currentBytes >= maxBytes) {
				moduleBoundary = true
			} else if largeProject && len(currentPkgCallers) > 0 {
				// Only isolate mid-fanout shared utilities (4..12 external callers)
				// when merging them with the current package would inflate their
				// direct-importer blast radius beyond 14 callers. Leaf modules (0..3)
				// and foundational stdlib modules (>12) keep coalescing tightly, and
				// a non-mid-shared module that adds zero new callers never splits.
				isMidShared := len(modCallers) >= 4 && len(modCallers) <= 12
				curHasMidShared := currentPkgMaxModCallers >= 4 && currentPkgMaxModCallers <= 12
				if isMidShared || curHasMidShared {
					combined := len(currentPkgCallers)
					for c := range modCallers {
						if !currentPkgCallers[c] {
							combined++
						}
					}
					if combined > 14 && (isMidShared || combined > len(currentPkgCallers)) {
						moduleBoundary = true
					}
				}
			}
			if !moduleBoundary && !largeProject && !seenModules[mod] {
				modDigest := sha256.Sum256([]byte("gopurs/module-boundary-v1/" + mod))
				moduleBoundary = binary.BigEndian.Uint64(modDigest[:8])%moduleMod == 0
			}
		}
		seenModules[mod] = true
		if len(plan.packages) == 0 || boundary || moduleBoundary {
			name := "p_" + keys[id][:32]
			if len(plan.packages) == 0 && !boundary {
				name = "p_root"
			} else if moduleBoundary && !boundary {
				modNameHash := sha256.Sum256([]byte("gopurs/pkg-mod-v1/" + mod))
				candidate := "p_" + hex.EncodeToString(modNameHash[:])[:32]
				if !packageNames[candidate] {
					name = candidate
				}
			}
			if packageNames[name] {
				return nil, fmt.Errorf("package name collision: %s", name)
			}
			packageNames[name] = true
			plan.packages = append(plan.packages, GoPackage{Name: name, Dependencies: []string{}})
			currentBytes = 0
			currentPkgMaxModCallers = 0
			currentPkgCallers = map[string]bool{}
		}
		if len(modCallers) > currentPkgMaxModCallers {
			currentPkgMaxModCallers = len(modCallers)
		}
		for c := range modCallers {
			currentPkgCallers[c] = true
		}
		currentModule = mod
		p := len(plan.packages) - 1
		for _, node := range components[id] {
			oldNode := newToOld[node]
			plan.placement[oldNode] = p
			plan.packages[p].Declarations++
			decl := graph.declarations[oldNode]
			if decl.unit != nil && decl.index >= 0 && decl.index < len(decl.unit.decls) {
				if dn := decl.unit.decls[decl.index]; dn != nil {
					currentBytes += int(dn.End() - dn.Pos())
				}
			}
		}
		for _, caller := range callers[id] {
			pending[caller]--
			if pending[caller] == 0 {
				if componentModules[caller] == currentModule {
					heap.Push(sameModuleReady, caller)
				} else {
					heap.Push(ready, caller)
				}
			}
		}
	}
	if visited != len(components) {
		return nil, fmt.Errorf("cyclic condensed package graph")
	}
	dependencies := make([]map[string]bool, len(plan.packages))
	for i := range dependencies {
		dependencies[i] = map[string]bool{}
	}
	assignments := make([][2]string, 0, m)
	for _, oldID := range newToOld {
		declaration := graph.declarations[oldID]
		p := plan.placement[oldID]
		assignments = append(assignments, [2]string{declaration.key, plan.packages[p].Name})
		for provider := range graph.edges[oldID] {
			q := plan.placement[provider]
			if q < 0 {
				continue
			}
			if q != p {
				if q > p {
					return nil, fmt.Errorf("non-topological package edge: %d -> %d", p, q)
				}
				dependencies[p][plan.packages[q].Name] = true
			}
		}
	}
	for p := range plan.packages {
		plan.packages[p].Dependencies = sortedKeys(dependencies[p])
	}
	sort.Slice(assignments, func(i, j int) bool { return assignments[i][0] < assignments[j][0] })
	plan.hash = sourceHash(identityJSON(assignments))
	return plan, nil
}

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// Module-aligned packages coalesced to ~12-25 Go packages keep cold `go build`
// parallel without excessive per-package `compile` process overhead, while
// isolating entry modules so single-file incremental edits stay small.
func PackageSources(request PackageRequest) (*PackageResult, error) {
	return packageSources(request, 384)
}

func packageSources(request PackageRequest, density uint64) (*PackageResult, error) {
	if result, ok, err := tryPackageSourcesFast(request, density); err != nil {
		return nil, err
	} else if ok {
		return result, nil
	}
	return packageSourcesTyped(request, density)
}

func packageSourcesTyped(request PackageRequest, density uint64) (*PackageResult, error) {
	sources, err := resolveSources(request.BindRequest)
	if err != nil {
		return nil, err
	}
	graph, err := packageGraph(sources)
	if err != nil {
		return nil, err
	}
	var live []bool
	if request.PruneDead {
		live = pruneGraphToLive(graph, request.Entries)
	}
	plan, err := planPackagesWithLive(graph, density, live, request.Entries)
	if err != nil {
		return nil, err
	}
	return renderPackages(request, graph, plan)
}

func Packages(content string) (string, error) {
	var request PackageRequest
	if err := json.Unmarshal([]byte(content), &request); err != nil {
		return "", fmt.Errorf("decode Go package request: %w", err)
	}
	result, err := PackageSources(request)
	if err != nil {
		return "", err
	}
	encoded, err := json.Marshal(result)
	return string(encoded), err
}

// An alias depends on its path and the complete reserved-name set. All hash
// collisions extend together; iteration order cannot select a shorter winner.
func packageAliases(paths []string, reserved map[string]bool) (map[string]string, error) {
	digests := map[string]string{}
	seen := map[string]string{}
	for _, p := range paths {
		digest := sourceHash(p)
		if previous, ok := seen[digest]; ok && previous != p {
			return nil, fmt.Errorf("import hash collision: %s and %s", previous, p)
		}
		digests[p], seen[digest] = digest, p
	}
	result := map[string]string{}
	for _, p := range paths {
		digest, width := digests[p], 6
		for {
			alias := "g" + digest[:width]
			collision := reserved[alias]
			for other, hash := range digests {
				if other != p && hash[:width] == digest[:width] {
					collision = true
				}
			}
			if !collision {
				result[p] = alias
				break
			}
			if width < 64 {
				width++
			} else {
				for reserved[alias] {
					alias += "_"
				}
				result[p] = alias
				break
			}
		}
	}
	return result, nil
}
