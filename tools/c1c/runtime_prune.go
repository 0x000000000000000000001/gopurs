package c1c

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const runtimeImportPath = "gopurs/output/gopurs_runtime"

// RuntimeRefsResult summarizes all gopurs_runtime symbols and method selectors
// referenced by one Go file.
type RuntimeRefsResult struct {
	Unsafe     bool     `json:"u,omitempty"`
	AllMethods bool     `json:"a,omitempty"`
	Symbols    []string `json:"s,omitempty"`
	Methods    []string `json:"m,omitempty"`
}

// PruneRuntimeResult holds the pruned runtime.go source and whether SIMD companion
// files (simd_asm.go, simd_generic.go, simd_*.s) are still referenced.
type PruneRuntimeResult struct {
	Source   []byte
	KeepSimd bool
	Kept     int
	Total    int
}

// CollectRuntimeRefs extracts every gopurs_runtime.<Symbol> and exported
// non-package method selector/interface method referenced by src.
// If the file dot-imports gopurs_runtime or imports an external local companion
// package under gopurs/output/ (outside gopurs_runtime and purescript/), Unsafe
// is true so callers conservatively retain the complete runtime.
func CollectRuntimeRefs(filename string, src []byte) (RuntimeRefsResult, error) {
	if !bytes.Contains(src, []byte("gopurs/output/")) {
		return RuntimeRefsResult{}, nil
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, 0)
	if err != nil {
		return RuntimeRefsResult{Unsafe: true}, err
	}
	aliases := map[string]bool{}
	importedPkgs := map[string]bool{}
	allMethods := false
	for _, imp := range file.Imports {
		importPath, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		localName := path.Base(importPath)
		if imp.Name != nil {
			localName = imp.Name.Name
		}
		if localName != "_" && localName != "." {
			importedPkgs[localName] = true
		}
		if importPath == "reflect" {
			allMethods = true
		}
		if importPath == runtimeImportPath {
			if imp.Name != nil {
				switch imp.Name.Name {
				case ".":
					return RuntimeRefsResult{Unsafe: true}, nil
				case "_":
					continue
				default:
					aliases[imp.Name.Name] = true
				}
			} else {
				aliases["gopurs_runtime"] = true
			}
			continue
		}
		if strings.HasPrefix(importPath, "gopurs/output/") &&
			importPath != "gopurs/output/purescript" &&
			!strings.HasPrefix(importPath, "gopurs/output/purescript/") {
			return RuntimeRefsResult{Unsafe: true}, nil
		}
	}
	seen := map[string]bool{}
	seenMethods := map[string]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if ident, ok := x.X.(*ast.Ident); ok {
				if aliases[ident.Name] {
					seen[x.Sel.Name] = true
					return true
				}
				if importedPkgs[ident.Name] {
					return true
				}
			}
			if !allMethods && ast.IsExported(x.Sel.Name) {
				seenMethods[x.Sel.Name] = true
			}
		case *ast.InterfaceType:
			if !allMethods && x.Methods != nil {
				for _, field := range x.Methods.List {
					for _, name := range field.Names {
						if ast.IsExported(name.Name) {
							seenMethods[name.Name] = true
						}
					}
				}
			}
		}
		return true
	})
	var symbols []string
	if len(seen) > 0 {
		symbols = make([]string, 0, len(seen))
		for name := range seen {
			symbols = append(symbols, name)
		}
		sort.Strings(symbols)
	}
	var methods []string
	if !allMethods && len(seenMethods) > 0 {
		methods = make([]string, 0, len(seenMethods))
		for name := range seenMethods {
			methods = append(methods, name)
		}
		sort.Strings(methods)
	}
	return RuntimeRefsResult{
		AllMethods: allMethods,
		Symbols:    symbols,
		Methods:    methods,
	}, nil
}

type runtimeImport struct {
	localName string
	rawLine   string
	always    bool
}

type runtimeUnit struct {
	id         int
	prefix     string // "", "type ", "var "
	start      int
	end        int
	declares   []string
	recvType   string
	methodName string
	isInit     bool
	refs       []string
	methodRefs []string
	pkgRefs    []string
}

type runtimeIndex struct {
	sha           string
	src           []byte
	imports       []runtimeImport
	units         []runtimeUnit
	bySymbol      map[string][]int
	methodsByType map[string][]int
	methodsByName map[string][]int
	simdSymbols   map[string]bool
	simdRefs      []string
	simdMethods   []string
}

var (
	runtimeIndexMu    sync.RWMutex
	runtimeIndexCache = map[string]*runtimeIndex{}
)

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func peelReceiverType(expr ast.Expr) string {
	for {
		switch e := expr.(type) {
		case *ast.StarExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.IndexListExpr:
			expr = e.X
		case *ast.ParenExpr:
			expr = e.X
		case *ast.Ident:
			return e.Name
		default:
			return ""
		}
	}
}

func docStartOffset(fset *token.FileSet, doc *ast.CommentGroup, declPos token.Pos) int {
	if doc != nil {
		for _, c := range doc.List {
			if strings.HasPrefix(c.Text, "//go:") {
				return fset.Position(doc.Pos()).Offset
			}
		}
	}
	return fset.Position(declPos).Offset
}

func collectNodeRefs(node ast.Node, importedPkgs map[string]bool) ([]string, []string, []string) {
	refs := map[string]bool{}
	methodRefs := map[string]bool{}
	pkgs := map[string]bool{}
	var walk func(ast.Node)
	walk = func(n ast.Node) {
		if n == nil {
			return
		}
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if ident, ok := x.X.(*ast.Ident); ok && importedPkgs[ident.Name] {
				pkgs[ident.Name] = true
				return
			}
			methodRefs[x.Sel.Name] = true
			// Walk receiver expression X; Sel is recorded as a potential method reference.
			walk(x.X)
			return
		case *ast.InterfaceType:
			if x.Methods != nil {
				for _, field := range x.Methods.List {
					for _, name := range field.Names {
						if name.Name != "_" {
							methodRefs[name.Name] = true
						}
					}
					if field.Type != nil {
						walk(field.Type)
					}
				}
			}
			return
		case *ast.Ident:
			if x.Name != "_" {
				refs[x.Name] = true
			}
			return
		}
		ast.Inspect(n, func(child ast.Node) bool {
			if child == nil || child == n {
				return true
			}
			switch c := child.(type) {
			case *ast.SelectorExpr:
				walk(c)
				return false
			case *ast.InterfaceType:
				walk(c)
				return false
			case *ast.Ident:
				if c.Name != "_" {
					refs[c.Name] = true
				}
				return false
			}
			return true
		})
	}
	walk(node)
	refList := make([]string, 0, len(refs))
	for name := range refs {
		refList = append(refList, name)
	}
	methodList := make([]string, 0, len(methodRefs))
	for name := range methodRefs {
		methodList = append(methodList, name)
	}
	pkgList := make([]string, 0, len(pkgs))
	for name := range pkgs {
		pkgList = append(pkgList, name)
	}
	return refList, methodList, pkgList
}

func extractSimdInfo(simdSources [][]byte) (map[string]bool, []string, []string) {
	declared := map[string]bool{}
	refSet := map[string]bool{}
	methodSet := map[string]bool{}
	fset := token.NewFileSet()
	for _, src := range simdSources {
		if len(src) == 0 {
			continue
		}
		file, err := parser.ParseFile(fset, "simd.go", src, 0)
		if err != nil {
			continue
		}
		imported := map[string]bool{}
		for _, imp := range file.Imports {
			importPath, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				continue
			}
			localName := path.Base(importPath)
			if imp.Name != nil {
				localName = imp.Name.Name
			}
			imported[localName] = true
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name != nil && fn.Name.Name != "init" {
				declared[fn.Name.Name] = true
			}
			refs, mRefs, _ := collectNodeRefs(decl, imported)
			for _, ref := range refs {
				refSet[ref] = true
			}
			for _, m := range mRefs {
				methodSet[m] = true
			}
		}
	}
	refs := make([]string, 0, len(refSet))
	for ref := range refSet {
		if !declared[ref] {
			refs = append(refs, ref)
		}
	}
	sort.Strings(refs)
	methods := make([]string, 0, len(methodSet))
	for m := range methodSet {
		methods = append(methods, m)
	}
	sort.Strings(methods)
	return declared, refs, methods
}

func buildRuntimeIndex(runtimeSrc []byte, simdSources [][]byte) (*runtimeIndex, error) {
	keyBuf := bytes.NewBuffer(nil)
	keyBuf.WriteString(sha256Hex(runtimeSrc))
	for _, s := range simdSources {
		keyBuf.WriteByte('|')
		keyBuf.WriteString(sha256Hex(s))
	}
	cacheKey := sha256Hex(keyBuf.Bytes())

	runtimeIndexMu.RLock()
	if cached := runtimeIndexCache[cacheKey]; cached != nil {
		runtimeIndexMu.RUnlock()
		return cached, nil
	}
	runtimeIndexMu.RUnlock()

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "runtime.go", runtimeSrc, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	importedPkgs := map[string]bool{}
	var imports []runtimeImport
	for _, imp := range file.Imports {
		importPath, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		localName := path.Base(importPath)
		always := false
		rawLine := imp.Path.Value
		if imp.Name != nil {
			localName = imp.Name.Name
			rawLine = imp.Name.Name + " " + imp.Path.Value
			if localName == "_" || localName == "." {
				always = true
			}
		}
		imports = append(imports, runtimeImport{
			localName: localName,
			rawLine:   rawLine,
			always:    always,
		})
		if !always {
			importedPkgs[localName] = true
		}
	}

	simdSymbols, simdRefs, simdMethods := extractSimdInfo(simdSources)
	idx := &runtimeIndex{
		sha:           cacheKey,
		src:           append([]byte(nil), runtimeSrc...),
		imports:       imports,
		bySymbol:      map[string][]int{},
		methodsByType: map[string][]int{},
		methodsByName: map[string][]int{},
		simdSymbols:   simdSymbols,
		simdRefs:      simdRefs,
		simdMethods:   simdMethods,
	}

	addUnit := func(u runtimeUnit) {
		u.id = len(idx.units)
		idx.units = append(idx.units, u)
		for _, name := range u.declares {
			idx.bySymbol[name] = append(idx.bySymbol[name], u.id)
		}
		if u.recvType != "" {
			idx.methodsByType[u.recvType] = append(idx.methodsByType[u.recvType], u.id)
			if u.methodName != "" {
				idx.methodsByName[u.methodName] = append(idx.methodsByName[u.methodName], u.id)
			}
		}
	}

	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			start := docStartOffset(fset, d.Doc, d.Pos())
			end := fset.Position(d.End()).Offset
			refs, methodRefs, pkgRefs := collectNodeRefs(d, importedPkgs)
			u := runtimeUnit{
				start:      start,
				end:        end,
				refs:       refs,
				methodRefs: methodRefs,
				pkgRefs:    pkgRefs,
			}
			if d.Recv == nil {
				if d.Name.Name == "init" {
					u.isInit = true
				} else {
					u.declares = []string{d.Name.Name}
				}
			} else if len(d.Recv.List) > 0 {
				u.recvType = peelReceiverType(d.Recv.List[0].Type)
				u.methodName = d.Name.Name
			}
			addUnit(u)

		case *ast.GenDecl:
			if d.Tok == token.IMPORT {
				continue
			}
			if d.Tok == token.CONST || len(d.Specs) <= 1 {
				// Keep entire const blocks atomically (preserves iota and implicit RHS),
				// and single-spec type/var decls verbatim with any doc directives.
				start := docStartOffset(fset, d.Doc, d.Pos())
				end := fset.Position(d.End()).Offset
				var declares []string
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if s.Name.Name != "_" {
							declares = append(declares, s.Name.Name)
						}
					case *ast.ValueSpec:
						for _, name := range s.Names {
							if name.Name != "_" {
								declares = append(declares, name.Name)
							}
						}
					}
				}
				if len(declares) == 0 {
					continue
				}
				refs, methodRefs, pkgRefs := collectNodeRefs(d, importedPkgs)
				addUnit(runtimeUnit{
					start:      start,
					end:        end,
					declares:   declares,
					refs:       refs,
					methodRefs: methodRefs,
					pkgRefs:    pkgRefs,
				})
				continue
			}
			// Grouped type (...) or var (...): split per spec so dead types/vars
			// inside a group are pruned individually.
			prefix := "var "
			if d.Tok == token.TYPE {
				prefix = "type "
			}
			for _, spec := range d.Specs {
				var declares []string
				var specDoc *ast.CommentGroup
				switch s := spec.(type) {
				case *ast.TypeSpec:
					specDoc = s.Doc
					if s.Name.Name != "_" {
						declares = append(declares, s.Name.Name)
					}
				case *ast.ValueSpec:
					specDoc = s.Doc
					for _, name := range s.Names {
						if name.Name != "_" {
							declares = append(declares, name.Name)
						}
					}
				}
				if len(declares) == 0 {
					continue
				}
				start := docStartOffset(fset, specDoc, spec.Pos())
				end := fset.Position(spec.End()).Offset
				refs, methodRefs, pkgRefs := collectNodeRefs(spec, importedPkgs)
				addUnit(runtimeUnit{
					prefix:     prefix,
					start:      start,
					end:        end,
					declares:   declares,
					refs:       refs,
					methodRefs: methodRefs,
					pkgRefs:    pkgRefs,
				})
			}
		}
	}

	runtimeIndexMu.Lock()
	if len(runtimeIndexCache) >= 8 {
		runtimeIndexCache = map[string]*runtimeIndex{}
	}
	runtimeIndexCache[cacheKey] = idx
	runtimeIndexMu.Unlock()
	return idx, nil
}

var stdInterfaceMethods = []string{
	"Error", "String", "GoString", "Format",
	"Len", "Less", "Swap",
	"Read", "Write", "Close",
	"MarshalJSON", "UnmarshalJSON", "MarshalText", "UnmarshalText",
}

// PruneRuntime computes the exact transitive closure of declarations in runtimeSrc
// reachable from rootSymbols (plus any init() functions and referenced methods of
// kept types), removes unused stdlib imports, and reports whether any SIMD symbol
// is still referenced. When keepAllMethods is true, every method of every kept
// type is retained conservatively.
func PruneRuntime(runtimeSrc []byte, simdSources [][]byte, rootSymbols, rootMethods []string, keepAllMethods bool) (PruneRuntimeResult, error) {
	idx, err := buildRuntimeIndex(runtimeSrc, simdSources)
	if err != nil {
		return PruneRuntimeResult{Source: runtimeSrc, KeepSimd: true}, err
	}

	liveUnits := make([]bool, len(idx.units))
	liveSymbols := make(map[string]bool, len(rootSymbols)*2)
	liveMethods := make(map[string]bool, len(rootMethods)+len(stdInterfaceMethods))
	queue := make([]int, 0, len(rootSymbols)*2)

	enqueueUnit := func(id int) {
		if id < 0 || id >= len(liveUnits) || liveUnits[id] {
			return
		}
		liveUnits[id] = true
		queue = append(queue, id)
	}
	keepSimd := false
	var markSymbol func(string)
	var markMethod func(string)
	markMethod = func(name string) {
		if name == "" || liveMethods[name] {
			return
		}
		liveMethods[name] = true
		for _, mid := range idx.methodsByName[name] {
			if liveSymbols[idx.units[mid].recvType] {
				enqueueUnit(mid)
			}
		}
	}
	markSymbol = func(name string) {
		if name == "" || liveSymbols[name] {
			return
		}
		liveSymbols[name] = true
		if !keepSimd && idx.simdSymbols[name] {
			keepSimd = true
			for _, ref := range idx.simdRefs {
				markSymbol(ref)
			}
			for _, m := range idx.simdMethods {
				markMethod(m)
			}
		}
		for _, uid := range idx.bySymbol[name] {
			enqueueUnit(uid)
		}
		for _, mid := range idx.methodsByType[name] {
			if keepAllMethods || liveMethods[idx.units[mid].methodName] {
				enqueueUnit(mid)
			}
		}
	}

	for _, m := range stdInterfaceMethods {
		liveMethods[m] = true
	}
	for _, m := range rootMethods {
		if m != "" {
			liveMethods[m] = true
		}
	}
	for _, u := range idx.units {
		if u.isInit {
			enqueueUnit(u.id)
		}
	}
	for _, root := range rootSymbols {
		markSymbol(root)
	}

	for head := 0; head < len(queue); head++ {
		u := idx.units[queue[head]]
		for _, decl := range u.declares {
			markSymbol(decl)
		}
		if u.recvType != "" {
			markSymbol(u.recvType)
		}
		for _, ref := range u.refs {
			markSymbol(ref)
		}
		for _, m := range u.methodRefs {
			markMethod(m)
		}
	}

	usedPkgs := map[string]bool{}
	keptCount := 0
	for i, alive := range liveUnits {
		if !alive {
			continue
		}
		keptCount++
		for _, p := range idx.units[i].pkgRefs {
			usedPkgs[p] = true
		}
	}

	var buf bytes.Buffer
	buf.Grow(len(idx.src) / 3)
	buf.WriteString("package gopurs_runtime\n\n")
	var keptImports []string
	for _, imp := range idx.imports {
		if imp.always || usedPkgs[imp.localName] {
			keptImports = append(keptImports, imp.rawLine)
		}
	}
	if len(keptImports) > 0 {
		buf.WriteString("import (\n")
		for _, line := range keptImports {
			buf.WriteByte('\t')
			buf.WriteString(line)
			buf.WriteByte('\n')
		}
		buf.WriteString(")\n\n")
	}
	for i, alive := range liveUnits {
		if !alive {
			continue
		}
		u := idx.units[i]
		if u.prefix != "" {
			buf.WriteString(u.prefix)
		}
		buf.Write(idx.src[u.start:u.end])
		buf.WriteString("\n\n")
	}

	return PruneRuntimeResult{
		Source:   buf.Bytes(),
		KeepSimd: keepSimd,
		Kept:     keptCount,
		Total:    len(idx.units),
	}, nil
}
