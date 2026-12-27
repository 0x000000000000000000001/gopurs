package c1c

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MissingFFIMarker = "//gopurs:missing-ffi-v1:"

type missingFFI struct {
	Binding string `json:"binding"`
	Module  string `json:"module"`
	Symbol  string `json:"symbol"`
	Path    string `json:"path"`
}

// FileFFIDecl is the file-local dependency summary of a single top-level Go
// declaration for missing-FFI reachability.
type FileFFIDecl struct {
	Function     bool               `json:"f,omitempty"`
	ValueIdents  []string           `json:"v,omitempty"`
	EvalIdents   []string           `json:"e,omitempty"`
	EvalCalls    []FileFFIEvalCall  `json:"c,omitempty"`
}

type FileFFIEvalCall struct {
	Callee    string   `json:"k,omitempty"`
	ExtraEval []string `json:"x,omitempty"`
}

// FileFFISummary captures everything CheckMissingFFI needs from one Go source
// file so unchanged files can be cached across incremental builds by SHA-256.
type FileFFISummary struct {
	Missing   []missingFFI            `json:"m,omitempty"`
	Decls     map[string]*FileFFIDecl `json:"d,omitempty"`
	InitRoots []string                `json:"r,omitempty"`
}

type ffiSource struct {
	file      *ast.File
	imports   map[string]string
	selectors map[*ast.Ident]bool
}

type ffiDeclaration struct {
	source     *ffiSource
	node       ast.Node
	evaluation []ast.Node
	function   bool
}

type ffiReference struct {
	name string
	// A value reached from an entry or passed as an argument can carry a
	// callback. Its complete body is needed. Eager initialization only visits
	// executed expressions, leaving stored closures alone.
	value bool
}

// CheckMissingFFI follows references in the emitted, monolithic Go source.
// Intrinsics have already been lowered, and unreferenced library bindings do
// not become roots merely because their modules were compiled. Native Go
// dynamic dispatch remains guarded by the generated runtime stubs.
func CheckMissingFFI(files map[string]string, entries []string) error {
	if len(entries) == 0 {
		return nil
	}
	hasMissing := false
	paths := make([]string, 0, len(files))
	for path, text := range files {
		paths = append(paths, path)
		hasMissing = hasMissing || strings.Contains(text, MissingFFIMarker)
	}
	if !hasMissing {
		return nil
	}
	sort.Strings(paths)
	summaries := make([]*FileFFISummary, len(paths))
	for i, path := range paths {
		summary, err := SummarizeFFIFile(path, files[path])
		if err != nil {
			return err
		}
		summaries[i] = summary
	}
	return CheckMissingFFISummaries(summaries, entries)
}

// SummarizeFFIFile parses a single Go source file and extracts its file-local
// missing-FFI markers and top-level declaration reference edges.
func SummarizeFFIFile(path, text string) (*FileFFISummary, error) {
	file, err := parser.ParseFile(token.NewFileSet(), path, text, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("Go FFI reachability: %w", err)
	}
	summary := &FileFFISummary{
		Decls: map[string]*FileFFIDecl{},
	}
	source := &ffiSource{file, map[string]string{}, map[*ast.Ident]bool{}}
	for _, group := range file.Comments {
		for _, comment := range group.List {
			payload, found := strings.CutPrefix(comment.Text, MissingFFIMarker)
			if !found {
				continue
			}
			var missing missingFFI
			if err := json.Unmarshal([]byte(payload), &missing); err != nil || missing.Binding == "" || missing.Module == "" || missing.Symbol == "" || missing.Path == "" {
				return nil, fmt.Errorf("invalid missing Go FFI annotation in %s", path)
			}
			summary.Missing = append(summary.Missing, missing)
		}
	}
	for _, spec := range file.Imports {
		impPath, _ := strconv.Unquote(spec.Path.Value)
		name := impPath[strings.LastIndex(impPath, "/")+1:]
		if spec.Name != nil {
			name = spec.Name.Name
		}
		source.imports[name] = impPath
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch value := node.(type) {
		case *ast.SelectorExpr:
			source.selectors[value.Sel] = true
		case *ast.KeyValueExpr:
			if key, ok := value.Key.(*ast.Ident); ok && key.Obj == nil {
				source.selectors[key] = true
			}
		}
		return true
	})
	rawDecls := map[string]*ffiDeclaration{}
	for index, declaration := range file.Decls {
		switch value := declaration.(type) {
		case *ast.FuncDecl:
			if value.Recv != nil {
				continue
			}
			name := value.Name.Name
			decl := &ffiDeclaration{source: source, node: value, function: true}
			if value.Body != nil {
				decl.evaluation = []ast.Node{value.Body}
			}
			if name == "init" {
				name = fmt.Sprintf("init/%s/%d", path, index)
				summary.InitRoots = append(summary.InitRoots, name)
			}
			rawDecls[name] = decl
		case *ast.GenDecl:
			for specIndex, spec := range value.Specs {
				switch item := spec.(type) {
				case *ast.ValueSpec:
					decl := &ffiDeclaration{source: source, node: item}
					for _, expression := range item.Values {
						decl.evaluation = append(decl.evaluation, expression)
					}
					for nameIndex, name := range item.Names {
						binding := name.Name
						if binding == "_" {
							binding = fmt.Sprintf("blank/%s/%d/%d/%d", path, index, specIndex, nameIndex)
						}
						rawDecls[binding] = decl
						if value.Tok == token.VAR && len(item.Values) != 0 {
							summary.InitRoots = append(summary.InitRoots, binding)
						}
					}
				case *ast.TypeSpec:
					rawDecls[item.Name.Name] = &ffiDeclaration{source: source, node: item}
				}
			}
		}
	}
	for name, decl := range rawDecls {
		valSet := map[string]bool{}
		evalSet := map[string]bool{}
		evalValSet := map[string]bool{}
		var evalCalls []FileFFIEvalCall
		collectValueIdents(source, decl.node, valSet)
		for _, expr := range decl.evaluation {
			collectEvalIdents(source, expr, evalSet, evalValSet, &evalCalls)
		}
		// Any argument passed to a call during evaluation adds a value-edge,
		// which we record alongside ValueIdents? No: EvalIdents vs ValueIdents
		// are visited depending on ref.value! So keep evalValSet separate in EvalCalls
		// with empty Callee? Even cleaner: store them on FileFFIDecl!
		fd := &FileFFIDecl{
			Function:    decl.function,
			ValueIdents: sortedKeys(valSet),
			EvalIdents:  sortedKeys(evalSet),
			EvalCalls:   evalCalls,
		}
		if len(evalValSet) > 0 {
			for _, v := range sortedKeys(evalValSet) {
				fd.EvalCalls = append(fd.EvalCalls, FileFFIEvalCall{Callee: "!" + v})
			}
		}
		summary.Decls[name] = fd
	}
	return summary, nil
}

func sortedKeys(m map[string]bool) []string {
	if len(m) == 0 {
		return nil
	}
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func candidateIdent(source *ffiSource, node ast.Node) string {
	ident, ok := node.(*ast.Ident)
	if !ok || source.selectors[ident] || source.imports[ident.Name] != "" {
		return ""
	}
	if ident.Obj != nil && ident.Obj != source.file.Scope.Lookup(ident.Name) {
		return ""
	}
	return ident.Name
}

func collectValueIdents(source *ffiSource, node ast.Node, out map[string]bool) {
	ast.Inspect(node, func(n ast.Node) bool {
		if name := candidateIdent(source, n); name != "" {
			out[name] = true
		}
		return true
	})
}

func collectEvalIdents(source *ffiSource, node ast.Node, evalSet map[string]bool, evalValSet map[string]bool, calls *[]FileFFIEvalCall) {
	ast.Inspect(node, func(n ast.Node) bool {
		switch value := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			if storesRuntimeValue(source, value.Fun) {
				for _, argument := range value.Args {
					collectEvalIdents(source, argument, evalSet, evalValSet, calls)
				}
				return false
			}
			callee := calledExpression(value.Fun)
			if function, ok := callee.(*ast.FuncLit); ok {
				collectEvalIdents(source, function.Body, evalSet, evalValSet, calls)
			} else if name := candidateIdent(source, callee); name != "" {
				var extra []string
				if value.Fun != callee {
					extraSet := map[string]bool{}
					extraVal := map[string]bool{}
					var extraCalls []FileFFIEvalCall
					collectEvalIdents(source, value.Fun, extraSet, extraVal, &extraCalls)
					delete(extraSet, name)
					extra = sortedKeys(extraSet)
				}
				*calls = append(*calls, FileFFIEvalCall{Callee: name, ExtraEval: extra})
			} else {
				collectEvalIdents(source, value.Fun, evalSet, evalValSet, calls)
			}
			for _, argument := range value.Args {
				collectValueIdents(source, argument, evalValSet)
			}
			return false
		}
		if name := candidateIdent(source, n); name != "" {
			evalSet[name] = true
		}
		return true
	})
}

// CheckMissingFFISummaries resolves missing-FFI reachability from precomputed
// per-file summaries.
func CheckMissingFFISummaries(summaries []*FileFFISummary, entries []string) error {
	if len(entries) == 0 {
		return nil
	}
	decls := map[string]*FileFFIDecl{}
	missing := map[string]missingFFI{}
	var roots []ffiReference
	for _, s := range summaries {
		if s == nil {
			continue
		}
		for _, m := range s.Missing {
			missing[m.Binding] = m
		}
		for k, d := range s.Decls {
			decls[k] = d
		}
		for _, r := range s.InitRoots {
			roots = append(roots, ffiReference{r, false})
		}
	}
	if len(missing) == 0 {
		return nil
	}
	for _, entry := range entries {
		if decls[entry] == nil {
			return fmt.Errorf("missing Go entry for FFI validation: %s", entry)
		}
		roots = append(roots, ffiReference{entry, true})
	}
	visited := map[ffiReference]bool{}
	required := map[string]missingFFI{}
	for len(roots) != 0 {
		last := len(roots) - 1
		ref := roots[last]
		roots = roots[:last]
		if visited[ref] {
			continue
		}
		visited[ref] = true
		if m, ok := missing[ref.name]; ok && ref.value {
			required[ref.name] = m
		}
		decl := decls[ref.name]
		if decl == nil {
			continue
		}
		if ref.value {
			for _, name := range decl.ValueIdents {
				if decls[name] != nil {
					roots = append(roots, ffiReference{name, true})
				}
			}
		} else {
			for _, name := range decl.EvalIdents {
				if target := decls[name]; target != nil && !target.Function {
					roots = append(roots, ffiReference{name, false})
				}
			}
			for _, call := range decl.EvalCalls {
				if strings.HasPrefix(call.Callee, "!") {
					name := call.Callee[1:]
					if decls[name] != nil {
						roots = append(roots, ffiReference{name, true})
					}
					continue
				}
				if target := decls[call.Callee]; target != nil {
					roots = append(roots, ffiReference{call.Callee, !target.Function})
				} else {
					for _, name := range call.ExtraEval {
						if extraTarget := decls[name]; extraTarget != nil && !extraTarget.Function {
							roots = append(roots, ffiReference{name, false})
						}
					}
				}
			}
		}
	}
	diagnostics := make([]string, 0, len(required))
	for _, m := range required {
		msg := fmt.Sprintf(
			"FFI error in module %s (%s): missing Go implementation for %s. Add the Go binding in that file or the --ffi directory, or select the Go library port in workspace.extraPackages.",
			m.Module, m.Path, m.Symbol)
		if exported, ok := findUnexportedGoSymbol(m.Path, m.Symbol); ok {
			msg += fmt.Sprintf(" Found unexported Go symbol %q in that file; Go FFI bindings must be exported (e.g. %q).", m.Symbol, exported)
		} else if strings.Contains(filepath.ToSlash(m.Path), ".spago/") {
			msg += " See docs/migration.md and bootstrap-sources.json for official gopurs-* Go library ports."
		}
		diagnostics = append(diagnostics, msg)
	}
	if len(diagnostics) == 0 {
		return nil
	}
	sort.Strings(diagnostics)
	return fmt.Errorf("%s", strings.Join(diagnostics, "\n"))
}

func findUnexportedGoSymbol(path, symbol string) (string, bool) {
	if path == "" || symbol == "" || ast.IsExported(symbol) {
		return "", false
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, 0)
	if err != nil {
		return "", false
	}
	found := false
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil && d.Name != nil && d.Name.Name == symbol {
				found = true
			}
		case *ast.GenDecl:
			if d.Tok == token.VAR || d.Tok == token.CONST {
				for _, spec := range d.Specs {
					if vs, ok := spec.(*ast.ValueSpec); ok {
						for _, name := range vs.Names {
							if name != nil && name.Name == symbol {
								found = true
							}
						}
					}
				}
			}
		}
		if found {
			break
		}
	}
	if !found {
		return "", false
	}
	r, size := utf8.DecodeRuneInString(symbol)
	if r == utf8.RuneError && size <= 1 {
		return "", false
	}
	return string(unicode.ToUpper(r)) + symbol[size:], true
}

// UnsafeFFISymbols computes a conservative superset of all declaration names
// from which any missing FFI stub is transitively reachable. Any file edit that
// introduces no missing stubs and references no symbol in this set cannot make
// any missing stub reachable from any entry or init root.
func UnsafeFFISymbols(summaries []*FileFFISummary) []string {
	unsafe := map[string]bool{}
	var queue []string
	rev := map[string][]string{}
	addRev := func(target, from string) {
		if target != "" && target != from {
			rev[target] = append(rev[target], from)
		}
	}
	for _, s := range summaries {
		if s == nil {
			continue
		}
		for _, m := range s.Missing {
			if !unsafe[m.Binding] {
				unsafe[m.Binding] = true
				queue = append(queue, m.Binding)
			}
		}
		for name, decl := range s.Decls {
			if decl == nil {
				continue
			}
			for _, id := range decl.ValueIdents {
				addRev(id, name)
			}
			for _, id := range decl.EvalIdents {
				addRev(id, name)
			}
			for _, call := range decl.EvalCalls {
				callee := strings.TrimPrefix(call.Callee, "!")
				addRev(callee, name)
				for _, extra := range call.ExtraEval {
					addRev(extra, name)
				}
			}
		}
	}
	if len(queue) == 0 {
		return nil
	}
	for len(queue) > 0 {
		cur := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		for _, prev := range rev[cur] {
			if !unsafe[prev] {
				unsafe[prev] = true
				queue = append(queue, prev)
			}
		}
	}
	return sortedKeys(unsafe)
}

// SummaryCleanAgainstUnsafe reports whether a single file summary defines no
// missing FFI stubs and references no symbol in the unsafe backward closure.
func SummaryCleanAgainstUnsafe(summary *FileFFISummary, unsafe map[string]bool) bool {
	if summary == nil || len(summary.Missing) > 0 {
		return false
	}
	if len(unsafe) == 0 {
		return true
	}
	for _, decl := range summary.Decls {
		if decl == nil {
			continue
		}
		for _, id := range decl.ValueIdents {
			if unsafe[id] {
				return false
			}
		}
		for _, id := range decl.EvalIdents {
			if unsafe[id] {
				return false
			}
		}
		for _, call := range decl.EvalCalls {
			if unsafe[strings.TrimPrefix(call.Callee, "!")] {
				return false
			}
			for _, extra := range call.ExtraEval {
				if unsafe[extra] {
					return false
				}
			}
		}
	}
	return true
}

func calledExpression(expression ast.Expr) ast.Expr {
	for {
		switch value := expression.(type) {
		case *ast.ParenExpr:
			expression = value.X
		case *ast.IndexExpr:
			expression = value.X
		case *ast.IndexListExpr:
			expression = value.X
		default:
			return expression
		}
	}
}

func storesRuntimeValue(source *ffiSource, expression ast.Expr) bool {
	selector, ok := calledExpression(expression).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	base, ok := selector.X.(*ast.Ident)
	if !ok || base.Obj != nil || source.imports[base.Name] != "gopurs/output/gopurs_runtime" {
		return false
	}
	// These runtime constructors store or wrap their values without invoking
	// callbacks. Their arguments still execute before storage. Keep this list
	// tied to the implementations in runtime/runtime.go, including Func11.
	switch selector.Sel.Name {
	case "Func", "Func2", "Func3", "Func4", "Func5", "Func6", "Func7",
		"Func8", "Func9", "Func10", "Func11", "FuncAny", "WithFunctionData", "MemoSuperclassThunk",
		"CountedIntIterator", "CountedIntIteratorValue", "IntAddFunc",
		"ComposeCountedIntIterators", "TryComposeCountedIntIterators", "TryAddCountedIntIterators",
		"ComposeCountedIntIteratorsFast", "AddCountedIntIteratorsFast",
		"ComposeCountedIntIteratorsSlow", "AddCountedIntIteratorsSlow",
		"SuccCountedIterOuterSlow", "SuccCountedIterInnerSlow",
		"Wrap0", "Wrap1", "Wrap2", "Wrap3", "Wrap4", "Wrap5",
		"Any", "AnyToValue", "Box", "Array", "IntArray", "Int32Array", "ByteArray", "StringArray", "FloatArray", "Record", "RecordDict",
		"RecordDict0", "RecordDict1", "RecordDict2", "RecordDict3", "RecordDict4", "RecordDict5",
		"RecordDictInterned", "RecordDictWithShape", "InternRecordShape",
		"RecordShape1", "RecordShape2", "RecordShape3", "RecordShape4", "RecordShape5",
		"InternRecordKeys1", "InternRecordKeys2", "InternRecordKeys3", "InternRecordKeys4", "InternRecordKeys5",
		"Constructor", "Constructor0", "Constructor1", "Constructor2", "Constructor3", "Constructor4", "Constructor5":
		return true
	default:
		return false
	}
}
