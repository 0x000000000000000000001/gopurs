package c1c

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"path"
	"sort"
	"strconv"
	"strings"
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
	file, err := parser.ParseFile(fset, filename, src, parser.ImportsOnly)
	if err != nil {
		return RuntimeRefsResult{Unsafe: true}, err
	}
	aliases := map[string]bool{}
	importedPkgs := map[string]bool{}
	allMethods := false
	scanStart := 0
	if file.Name != nil {
		scanStart = fset.Position(file.Name.End()).Offset
	}
	for _, decl := range file.Decls {
		if end := fset.Position(decl.End()).Offset; end > scanStart {
			scanStart = end
		}
	}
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
	if scanStart < 0 || scanStart > len(src) {
		scanStart = 0
	}
	body := src[scanStart:]
	scanFset := token.NewFileSet()
	scanFile := scanFset.AddFile(filename, scanFset.Base(), len(body))
	var s scanner.Scanner
	scanErr := false
	s.Init(scanFile, body, func(token.Position, string) { scanErr = true }, 0)

	seen := map[string]bool{}
	seenMethods := map[string]bool{}
	var t1Tok, t2Tok, t3Tok token.Token
	var t1Lit, t2Lit string
	braceDepth := 0
	var ifaceDepths []int

	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		if tok == token.LBRACE {
			braceDepth++
			if !allMethods && t1Tok == token.INTERFACE {
				ifaceDepths = append(ifaceDepths, braceDepth)
			}
		} else if tok == token.RBRACE {
			if len(ifaceDepths) > 0 && ifaceDepths[len(ifaceDepths)-1] == braceDepth {
				ifaceDepths = ifaceDepths[:len(ifaceDepths)-1]
			}
			if braceDepth > 0 {
				braceDepth--
			}
		} else if tok == token.IDENT && t1Tok == token.PERIOD {
			if t2Tok == token.IDENT && t3Tok != token.PERIOD {
				if aliases[t2Lit] {
					seen[lit] = true
				} else if importedPkgs[t2Lit] {
					// Package-qualified reference to another imported package.
				} else if !allMethods && ast.IsExported(lit) {
					seenMethods[lit] = true
				}
			} else if !allMethods && ast.IsExported(lit) {
				seenMethods[lit] = true
			}
		} else if !allMethods && tok == token.LPAREN && len(ifaceDepths) > 0 && ifaceDepths[len(ifaceDepths)-1] == braceDepth {
			if t1Tok == token.IDENT && t2Tok != token.PERIOD && ast.IsExported(t1Lit) {
				seenMethods[t1Lit] = true
			}
		}
		t3Tok = t2Tok
		t2Tok, t2Lit = t1Tok, t1Lit
		t1Tok, t1Lit = tok, lit
	}
	if scanErr || braceDepth != 0 {
		return collectRuntimeRefsAST(filename, src)
	}
	return finalizeRuntimeRefs(allMethods, seen, seenMethods), nil
}

func finalizeRuntimeRefs(allMethods bool, seen, seenMethods map[string]bool) RuntimeRefsResult {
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
	}
}

func collectRuntimeRefsAST(filename string, src []byte) (RuntimeRefsResult, error) {
	if !bytes.Contains(src, []byte("gopurs/output/")) {
		return RuntimeRefsResult{}, nil
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.SkipObjectResolution)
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
	return finalizeRuntimeRefs(allMethods, seen, seenMethods), nil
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
