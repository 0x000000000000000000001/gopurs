package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"sort"
	"strings"
	"unicode/utf16"
)

type PackageRequest struct {
	BindRequest
	Entries   []SourceSymbol `json:"entries"`
	PruneDead bool           `json:"pruneDead,omitempty"`
}

type PackageFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// A PureScript module stem starts with a letter; a leading digit avoids even
// case-insensitive collisions during migration from per-module source files.
const packageBundleName = "0_gopurs_package.go"

type SymbolPlacement struct {
	Symbol  SourceSymbol `json:"symbol"`
	Package string       `json:"package"`
}

type GoPackage struct {
	Name         string   `json:"name"`
	Dependencies []string `json:"dependencies"`
	Declarations int      `json:"declarations"`
}

type PackageResult struct {
	Format   string            `json:"format"`
	Packages []GoPackage       `json:"packages"`
	Files    []PackageFile     `json:"files"`
	Entries  []SymbolPlacement `json:"entries"`
	PlanHash string            `json:"planHash"`
}

type packageDeclaration struct {
	unit     *sourceUnit
	index    int
	identity any
	key      string
	anchor   string
}

type declarationGraph struct {
	sources        *resolvedSources
	declarations   []packageDeclaration
	byUnit         map[*sourceUnit][]int
	bySymbol       map[SourceSymbol]int
	edges          []map[int]bool
	parent         []int
	initializers   []int
	unorderedInits []int
	attach         map[int][]int
	uniteList      [][2]int
	recordFields   map[*types.Var]string
	annotations    map[*sourceUnit][]sourceEdit
}

// Match G01's canonical JSON, including ASCII escaping of UTF-16 pairs.
func identityJSON(value any) string {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		panic(err) // All callers supply strings, integers and lists only.
	}
	var result strings.Builder
	for _, char := range strings.TrimSuffix(buffer.String(), "\n") {
		if char < 128 {
			result.WriteRune(char)
		} else {
			for _, unit := range utf16.Encode([]rune{char}) {
				fmt.Fprintf(&result, "\\u%04x", unit)
			}
		}
	}
	return result.String()
}

func sourceHash(text string) string {
	return sourceBytesHash([]byte(text))
}

func sourceBytesHash(data []byte) string {
	value := sha256.Sum256(data)
	return hex.EncodeToString(value[:])
}

func (graph *declarationGraph) root(index int) int {
	for graph.parent[index] != index {
		graph.parent[index] = graph.parent[graph.parent[index]]
		index = graph.parent[index]
	}
	return index
}

func (graph *declarationGraph) unite(a, b int) {
	a, b = graph.root(a), graph.root(b)
	if a != b {
		if a > b {
			a, b = b, a
		}
		graph.parent[b] = a
	}
}

func (graph *declarationGraph) objectDeclaration(object types.Object) (int, error) {
	unit, index, err := graph.sources.containing(sourceOrigin(object))
	if err != nil {
		return 0, err
	}
	return graph.byUnit[unit][index], nil
}

func (graph *declarationGraph) recordField(object types.Object) string {
	if field, ok := object.(*types.Var); ok && field.IsField() {
		return graph.recordFields[field.Origin()]
	}
	return ""
}

func packageGraph(sources *resolvedSources) (*declarationGraph, error) {
	graph := &declarationGraph{sources: sources, byUnit: map[*sourceUnit][]int{}, bySymbol: map[SourceSymbol]int{}, attach: map[int][]int{}}
	var err error
	graph.recordFields, graph.annotations, err = bindRecordFields(sources)
	if err != nil {
		return nil, err
	}
	for _, unit := range sources.units {
		if path.Base(unit.input.Path) != unit.input.Path || !strings.HasSuffix(unit.input.Path, ".go") {
			return nil, fmt.Errorf("package source must have a unique Go basename: %s", unit.input.Path)
		}
		for index, bound := range unit.bound.Declarations {
			id := len(graph.declarations)
			graph.byUnit[unit] = append(graph.byUnit[unit], id)
			graph.declarations = append(graph.declarations, packageDeclaration{unit: unit, index: index})
			graph.edges = append(graph.edges, map[int]bool{})
			graph.parent = append(graph.parent, id)
			for _, symbol := range bound.Symbols {
				graph.bySymbol[symbol] = id
			}
		}
	}
	for id := range graph.declarations {
		declaration := &graph.declarations[id]
		unit, index := declaration.unit, declaration.index
		bound := unit.bound.Declarations[index]
		namespace, _, ok := strings.Cut(unit.input.Owner, "/")
		if !ok || (namespace != "generated" && namespace != "ffi") || unit.input.Module == "" {
			return nil, fmt.Errorf("package source requires generated/ffi owner and module: %s", unit.input.Path)
		}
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
		var failure error
		ast.Inspect(unit.decls[index], func(node ast.Node) bool {
			ident, ok := node.(*ast.Ident)
			if !ok || failure != nil {
				return failure == nil
			}
			object := sources.info.Uses[ident]
			if object == nil || object.Pkg() != sources.pkg {
				return true
			}
			object = sourceOrigin(object)
			_, global := sources.owned[object]
			field, isField := object.(*types.Var)
			method, isMethod := object.(*types.Func)
			member := isField && field.IsField() || isMethod && receiverObject(method) != nil
			if !global && !member {
				return true
			}
			var provider int
			provider, failure = graph.objectDeclaration(object)
			if failure != nil {
				return false
			}
			graph.edges[id][provider] = true
			if !object.Exported() && graph.recordField(object) == "" {
				graph.unite(id, provider)
				graph.uniteList = append(graph.uniteList, [2]int{id, provider})
			}
			return true
		})
		if failure != nil {
			return nil, failure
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
			method := unit.decls[index].(*ast.FuncDecl)
			object := sources.info.Defs[method.Name].(*types.Func)
			receiver, err := graph.objectDeclaration(receiverObject(object))
			if err != nil {
				return nil, err
			}
			graph.unite(id, receiver)
			graph.attach[receiver] = append(graph.attach[receiver], id)
			graph.uniteList = append(graph.uniteList, [2]int{id, receiver})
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
					return nil, fmt.Errorf("missing initializer constructor: %+v", bound.Symbols[0])
				}
				// Commutative struct-getter registration: colocate with its constructor
				// so any importer of the constructor runs it without chaining modules.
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
	variables := []int{}
	for _, initializer := range sources.info.InitOrder {
		previous := -1
		for _, variable := range initializer.Lhs {
			id, err := graph.objectDeclaration(variable)
			if err != nil {
				return nil, err
			}
			if previous >= 0 && previous != id {
				return nil, fmt.Errorf("initializer spans multiple declarations")
			}
			previous = id
		}
		if previous >= 0 && !isPureGeneratedVarInit(sources, &graph.declarations[previous]) {
			variables = append(variables, previous)
		}
	}
	graph.initializers = append(variables, graph.initializers...)
	for i := 1; i < len(graph.initializers); i++ {
		graph.edges[graph.initializers[i]][graph.initializers[i-1]] = true
	}
	return graph, nil
}

var pureRuntimeInitFuncs = map[string]bool{
	"Int": true, "Number": true, "Float": true, "Str": true, "String": true, "StrWithCodeUnits": true,
	"Bool": true, "Boolean": true, "Char": true, "Unit": true, "Nil": true,
	"Any": true, "AnyToValue": true, "Box": true,
	"Array": true, "IntArray": true, "Int32Array": true, "ByteArray": true, "FloatArray": true, "StringArray": true,
	"Bytes": true, "BytesValue": true,
	"Func": true, "Func1": true, "Func2": true, "Func3": true, "Func4": true,
	"Func5": true, "Func6": true, "Func7": true, "Func8": true, "Func9": true, "Func10": true, "Func11": true,
	"FuncAny": true, "WithFunctionData": true, "MemoSuperclassThunk": true,
	"Wrap0": true, "Wrap1": true, "Wrap2": true, "Wrap3": true, "Wrap4": true, "Wrap5": true,
	"Constructor": true, "Constructor0": true, "Constructor1": true, "Constructor2": true, "Constructor3": true, "Constructor4": true, "Constructor5": true,
	"Record": true, "Record0": true, "Record1": true, "Record2": true, "Record3": true, "Record4": true, "Record5": true,
	"RecordDict": true, "RecordDict0": true, "RecordDictInterned": true, "RecordDictWithShape": true,
	"RecordDict1": true, "RecordDict2": true, "RecordDict3": true, "RecordDict4": true, "RecordDict5": true,
	"RecordShape1": true, "RecordShape2": true, "RecordShape3": true, "RecordShape4": true, "RecordShape5": true,
	"InternRecordShape": true,
	"InternRecordKeys1": true, "InternRecordKeys2": true, "InternRecordKeys3": true, "InternRecordKeys4": true, "InternRecordKeys5": true,
	"NewRecordKeys1": true, "NewRecordKeys2": true, "NewRecordKeys3": true, "NewRecordKeys4": true, "NewRecordKeys5": true,
	"Just": true, "Nothing": true, "Left": true, "Right": true, "MkTuple": true,
	"OrdMapEmpty": true,
}

func isGeneratedFFIBridgeVarName(name string) bool {
	return strings.HasPrefix(name, "_Gopurs_") ||
		strings.HasPrefix(name, "GopursRecordKeys_") ||
		strings.HasPrefix(name, "GopursRecordShape_")
}

func isPureGeneratedVarInit(sources *resolvedSources, decl *packageDeclaration) bool {
	isGenerated := strings.HasPrefix(decl.unit.input.Owner, "generated/")
	isFFI := strings.HasPrefix(decl.unit.input.Owner, "ffi/")
	if !isGenerated && !isFFI {
		return false
	}
	genDecl, ok := decl.unit.decls[decl.index].(*ast.GenDecl)
	if !ok || genDecl.Tok != token.VAR {
		return false
	}
	for _, spec := range genDecl.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			return false
		}
		if isFFI {
			if len(vs.Names) == 0 {
				return false
			}
			for _, name := range vs.Names {
				if !isGeneratedFFIBridgeVarName(name.Name) {
					return false
				}
			}
		}
		for _, expr := range vs.Values {
			if !isPureInitExpr(sources, expr) {
				return false
			}
		}
	}
	return true
}

func isPureInitExpr(sources *resolvedSources, expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.BasicLit, *ast.Ident, *ast.FuncLit:
		return true
	case *ast.ParenExpr:
		return isPureInitExpr(sources, e.X)
	case *ast.UnaryExpr:
		return e.Op != token.ARROW && isPureInitExpr(sources, e.X)
	case *ast.BinaryExpr:
		return isPureInitExpr(sources, e.X) && isPureInitExpr(sources, e.Y)
	case *ast.SelectorExpr:
		return isPureInitExpr(sources, e.X)
	case *ast.IndexExpr:
		return isPureInitExpr(sources, e.X) && isPureInitExpr(sources, e.Index)
	case *ast.SliceExpr:
		if !isPureInitExpr(sources, e.X) {
			return false
		}
		if e.Low != nil && !isPureInitExpr(sources, e.Low) {
			return false
		}
		if e.High != nil && !isPureInitExpr(sources, e.High) {
			return false
		}
		if e.Max != nil && !isPureInitExpr(sources, e.Max) {
			return false
		}
		return true
	case *ast.TypeAssertExpr:
		return isPureInitExpr(sources, e.X)
	case *ast.CompositeLit:
		for _, elt := range e.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				if !isPureInitExpr(sources, kv.Key) || !isPureInitExpr(sources, kv.Value) {
					return false
				}
			} else if !isPureInitExpr(sources, elt) {
				return false
			}
		}
		return true
	case *ast.CallExpr:
		if tv, ok := sources.info.Types[e.Fun]; ok && tv.IsType() {
			for _, arg := range e.Args {
				if !isPureInitExpr(sources, arg) {
					return false
				}
			}
			return true
		}
		if ident, ok := e.Fun.(*ast.Ident); ok {
			if _, ok := sources.info.Uses[ident].(*types.Builtin); ok {
				switch ident.Name {
				case "len", "cap", "new", "make", "complex", "real", "imag", "min", "max":
					for _, arg := range e.Args {
						if !isPureInitExpr(sources, arg) {
							return false
						}
					}
					return true
				}
			}
		}
		if sel, ok := e.Fun.(*ast.SelectorExpr); ok {
			if fn, ok := sources.info.Uses[sel.Sel].(*types.Func); ok && fn.Pkg() != nil &&
				fn.Pkg().Path() == "gopurs/output/gopurs_runtime" && pureRuntimeInitFuncs[fn.Name()] {
				for _, arg := range e.Args {
					if !isPureInitExpr(sources, arg) {
						return false
					}
				}
				return true
			}
		}
		return false
	default:
		return false
	}
}

// Iterative Kosaraju: recursive Go/PureScript stacks are not a corpus limit.
func stronglyConnected(edges [][]int) [][]int {
	reverse := make([][]int, len(edges))
	for caller, providers := range edges {
		for _, provider := range providers {
			reverse[provider] = append(reverse[provider], caller)
		}
	}
	type frame struct{ node, next int }
	seen, order := make([]bool, len(edges)), []int{}
	for root := range edges {
		if seen[root] {
			continue
		}
		seen[root] = true
		stack := []frame{{node: root}}
		for len(stack) > 0 {
			current := &stack[len(stack)-1]
			if current.next == len(edges[current.node]) {
				order = append(order, current.node)
				stack = stack[:len(stack)-1]
				continue
			}
			child := edges[current.node][current.next]
			current.next++
			if !seen[child] {
				seen[child] = true
				stack = append(stack, frame{node: child})
			}
		}
	}
	seen = make([]bool, len(edges))
	components := [][]int{}
	for i := len(order) - 1; i >= 0; i-- {
		root := order[i]
		if seen[root] {
			continue
		}
		seen[root] = true
		stack, component := []int{root}, []int{}
		for len(stack) > 0 {
			node := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			component = append(component, node)
			for _, caller := range reverse[node] {
				if !seen[caller] {
					seen[caller] = true
					stack = append(stack, caller)
				}
			}
		}
		components = append(components, component)
	}
	return components
}

type anchorQueue struct {
	buckets []uint8
	modules []string
	keys    []string
	nodes   []int
}

func (q anchorQueue) Len() int { return len(q.nodes) }
func (q anchorQueue) Less(i, j int) bool {
	if q.buckets != nil {
		if bi, bj := q.buckets[q.nodes[i]], q.buckets[q.nodes[j]]; bi != bj {
			return bi < bj
		}
	}
	if q.modules != nil {
		if mi, mj := q.modules[q.nodes[i]], q.modules[q.nodes[j]]; mi != mj {
			return mi < mj
		}
	}
	return q.keys[q.nodes[i]] < q.keys[q.nodes[j]]
}
func (q anchorQueue) Swap(i, j int) { q.nodes[i], q.nodes[j] = q.nodes[j], q.nodes[i] }
func (q *anchorQueue) Push(x any)   { q.nodes = append(q.nodes, x.(int)) }
func (q *anchorQueue) Pop() any {
	x := q.nodes[len(q.nodes)-1]
	q.nodes = q.nodes[:len(q.nodes)-1]
	return x
}
