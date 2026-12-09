package main

import (
	"go/ast"
	"go/token"
	"runtime"
	"strings"
	"sync"
)

var goPredeclared = map[string]bool{
	// Types
	"any": true, "bool": true, "byte": true, "comparable": true,
	"complex64": true, "complex128": true, "error": true,
	"float32": true, "float64": true,
	"int": true, "int8": true, "int16": true, "int32": true, "int64": true,
	"rune": true, "string": true,
	"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true, "uintptr": true,
	// Constants & zero value
	"true": true, "false": true, "iota": true, "nil": true,
	// Builtin functions
	"append": true, "cap": true, "clear": true, "close": true, "complex": true,
	"copy": true, "delete": true, "imag": true, "len": true, "make": true,
	"max": true, "min": true, "new": true, "panic": true, "print": true,
	"println": true, "real": true, "recover": true,
}

var goPredeclaredTypes = map[string]bool{
	"any": true, "bool": true, "byte": true, "comparable": true,
	"complex64": true, "complex128": true, "error": true,
	"float32": true, "float64": true,
	"int": true, "int8": true, "int16": true, "int32": true, "int64": true,
	"rune": true, "string": true,
	"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true, "uintptr": true,
}

var goKeywords = map[string]bool{
	"break": true, "case": true, "chan": true, "const": true, "continue": true,
	"default": true, "defer": true, "else": true, "fallthrough": true, "for": true,
	"func": true, "go": true, "goto": true, "if": true, "import": true,
	"interface": true, "map": true, "package": true, "range": true, "return": true,
	"select": true, "struct": true, "switch": true, "type": true, "var": true,
}

func fastWorkers(n int) int {
	w := runtime.GOMAXPROCS(0)
	if w > 8 {
		w = 8
	}
	if w < 1 {
		w = 1
	}
	if n < w {
		w = n
	}
	if w < 1 {
		return 1
	}
	return w
}

func parallelFor(n int, fn func(i int)) {
	if n <= 0 {
		return
	}
	workers := fastWorkers(n)
	if workers == 1 || n <= 2 {
		for i := 0; i < n; i++ {
			fn(i)
		}
		return
	}
	var wg sync.WaitGroup
	wg.Add(workers)
	chunk := (n + workers - 1) / workers
	for w := 0; w < workers; w++ {
		start := w * chunk
		if start >= n {
			wg.Done()
			continue
		}
		end := start + chunk
		if end > n {
			end = n
		}
		go func(s, e int) {
			defer wg.Done()
			for i := s; i < e; i++ {
				fn(i)
			}
		}(start, end)
	}
	wg.Wait()
}

func isValidGoIdent(s string) bool {
	if s == "" || goKeywords[s] {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isLetter := c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if i == 0 {
			if !isLetter {
				return false
			}
		} else if !isLetter && !isDigit {
			return false
		}
	}
	return true
}

func isMajorVersionSegment(seg string) bool {
	if len(seg) < 2 || seg[0] != 'v' {
		return false
	}
	if seg[1] == '0' {
		return false
	}
	if len(seg) == 2 && seg[1] < '2' {
		return false
	}
	for i := 1; i < len(seg); i++ {
		if seg[i] < '0' || seg[i] > '9' {
			return false
		}
	}
	return true
}

func defaultImportPackageName(importPath string) string {
	idx := strings.LastIndexByte(importPath, '/')
	last := importPath
	if idx >= 0 {
		last = importPath[idx+1:]
	}
	if isMajorVersionSegment(last) && idx > 0 {
		prefix := importPath[:idx]
		prevIdx := strings.LastIndexByte(prefix, '/')
		if prevIdx >= 0 {
			return prefix[prevIdx+1:]
		}
		return prefix
	}
	return last
}

func receiverBaseTypeName(expr ast.Expr) (string, bool) {
	for {
		switch t := expr.(type) {
		case *ast.StarExpr:
			expr = t.X
		case *ast.IndexExpr:
			expr = t.X
		case *ast.IndexListExpr:
			expr = t.X
		case *ast.ParenExpr:
			expr = t.X
		case *ast.Ident:
			return t.Name, true
		default:
			return "", false
		}
	}
}

type fastUnit struct {
	index             int
	unit              *sourceUnit
	fileImports       map[string]string // local ident -> import path
	blankImports      map[string]bool
	allImports        []string
	annotations       []sourceEdit
	coalesceOK        bool
	methodReceivers   map[int]string // decl index within unit -> receiver type name
	unexportedMembers []string       // unexported fields/methods exposed in exported types/signatures
	typeDefs          map[string]ast.Expr
	typeUnexported    map[string][]string // typeName -> unexported fields/methods of that type
	exportedSigTypes  []ast.Expr          // types appearing in exported decl signatures
	fallback          bool
	fallbackReason    string
	parseErr          error
}

type fastPkgRef struct {
	start    int
	end      int
	name     string
	provider int
}

type fastImportEdit struct {
	start     int
	end       int
	target    string
	localName string
}

type fastDeclInfo struct {
	edges          []int
	unites         []int
	pkgRefs        []fastPkgRef
	importEdits    []fastImportEdit
	reserved       []string
	unexportedRefs []string
	hasVarInit     bool
	isPureVar      bool
	fallback       bool
	fallbackReason string
}

type litKeyMode int

const (
	litKeyUnknown litKeyMode = iota
	litKeyStruct
	litKeyExpr
	litKeyExternal
)

type fastScopeWalker struct {
	unitIdx               int
	tokFile               *token.File
	fileImports           map[string]string
	topLevelByName        map[string]int
	topLevelTypeKind      map[string]byte
	unexportedMemberFiles map[string]map[int]bool
	scopes                []map[string]bool

	edges          []int
	edgeSeen       map[int]bool
	unites         []int
	pkgRefs        []fastPkgRef
	importEdits    []fastImportEdit
	reserved       map[string]bool
	unexportedRefs map[string]bool
	fallback       bool
	fallbackReason string
}

func (w *fastScopeWalker) setFallback(reason string) {
	if !w.fallback {
		w.fallback = true
		w.fallbackReason = reason
	}
}

func (w *fastScopeWalker) pushScope() {
	w.scopes = append(w.scopes, nil)
}

func (w *fastScopeWalker) popScope() {
	w.scopes = w.scopes[:len(w.scopes)-1]
}

func (w *fastScopeWalker) bindLocal(name string) {
	if name == "" || name == "_" {
		return
	}
	w.reserved[name] = true
	top := len(w.scopes) - 1
	if top < 0 {
		return
	}
	if w.scopes[top] == nil {
		w.scopes[top] = map[string]bool{name: true}
	} else {
		w.scopes[top][name] = true
	}
}

func (w *fastScopeWalker) isLocal(name string) bool {
	for i := len(w.scopes) - 1; i >= 0; i-- {
		if w.scopes[i] != nil && w.scopes[i][name] {
			return true
		}
	}
	return false
}

func (w *fastScopeWalker) checkUnexportedMember(name string) {
	if name == "" || ast.IsExported(name) {
		return
	}
	owners := w.unexportedMemberFiles[name]
	if len(owners) == 0 {
		return
	}
	for ownerUnit := range owners {
		if ownerUnit != w.unitIdx {
			if w.unexportedRefs == nil {
				w.unexportedRefs = map[string]bool{}
			}
			w.unexportedRefs[name] = true
			return
		}
	}
}

func (w *fastScopeWalker) resolveIdent(ident *ast.Ident) {
	if ident == nil || w.fallback {
		return
	}
	name := ident.Name
	if name == "_" {
		w.reserved[name] = true
		return
	}
	if w.isLocal(name) {
		w.reserved[name] = true
		return
	}
	if target, ok := w.fileImports[name]; ok {
		w.importEdits = append(w.importEdits, fastImportEdit{
			start:     w.tokFile.Offset(ident.Pos()),
			end:       w.tokFile.Offset(ident.End()),
			target:    target,
			localName: name,
		})
		return
	}
	w.reserved[name] = true
	if provider, ok := w.topLevelByName[name]; ok {
		if !w.edgeSeen[provider] {
			w.edgeSeen[provider] = true
			w.edges = append(w.edges, provider)
		}
		if !ast.IsExported(name) {
			w.unites = append(w.unites, provider)
		}
		w.pkgRefs = append(w.pkgRefs, fastPkgRef{
			start:    w.tokFile.Offset(ident.Pos()),
			end:      w.tokFile.Offset(ident.End()),
			name:     name,
			provider: provider,
		})
		return
	}
	if goPredeclared[name] {
		return
	}
	// Unknown identifier: either an unaliased external import with a non-matching
	// package name or a genuine Go type/scope error. Fall back to go/types.
	w.setFallback("unresolved ident: " + name)
}

func (w *fastScopeWalker) classifyLitType(t ast.Expr) (litKeyMode, ast.Expr) {
	for t != nil {
		switch e := t.(type) {
		case *ast.ParenExpr:
			t = e.X
		case *ast.StarExpr:
			t = e.X
		case *ast.StructType:
			return litKeyStruct, nil
		case *ast.MapType:
			return litKeyExpr, e.Value
		case *ast.ArrayType:
			return litKeyExpr, e.Elt
		case *ast.Ident:
			if w.isLocal(e.Name) {
				return litKeyUnknown, nil
			}
			switch w.topLevelTypeKind[e.Name] {
			case 's':
				return litKeyStruct, nil
			case 'm':
				return litKeyExpr, nil
			default:
				return litKeyUnknown, nil
			}
		case *ast.IndexExpr:
			t = e.X
		case *ast.IndexListExpr:
			t = e.X
		case *ast.SelectorExpr:
			return litKeyExternal, nil
		default:
			return litKeyUnknown, nil
		}
	}
	return litKeyUnknown, nil
}

func (w *fastScopeWalker) visitFieldTypes(fl *ast.FieldList) {
	if fl == nil {
		return
	}
	for _, field := range fl.List {
		for _, name := range field.Names {
			w.reserved[name.Name] = true
		}
		if field.Type != nil {
			w.visitExpr(field.Type, nil)
		}
	}
}

func (w *fastScopeWalker) bindFieldNames(fl *ast.FieldList) {
	if fl == nil {
		return
	}
	for _, field := range fl.List {
		for _, name := range field.Names {
			w.bindLocal(name.Name)
		}
	}
}

func (w *fastScopeWalker) visitFuncType(ft *ast.FuncType, bindParams bool) {
	if ft == nil {
		return
	}
	if ft.TypeParams != nil {
		for _, field := range ft.TypeParams.List {
			for _, name := range field.Names {
				w.bindLocal(name.Name)
			}
		}
		w.visitFieldTypes(ft.TypeParams)
	}
	w.visitFieldTypes(ft.Params)
	w.visitFieldTypes(ft.Results)
	if bindParams {
		w.bindFieldNames(ft.Params)
		w.bindFieldNames(ft.Results)
	}
}

func (w *fastScopeWalker) visitExpr(expr ast.Expr, expectedType ast.Expr) {
	if expr == nil || w.fallback {
		return
	}
	switch e := expr.(type) {
	case *ast.Ident:
		w.resolveIdent(e)
	case *ast.BasicLit:
		return
	case *ast.ParenExpr:
		w.visitExpr(e.X, expectedType)
	case *ast.UnaryExpr:
		w.visitExpr(e.X, nil)
	case *ast.BinaryExpr:
		w.visitExpr(e.X, nil)
		w.visitExpr(e.Y, nil)
	case *ast.StarExpr:
		w.visitExpr(e.X, nil)
	case *ast.Ellipsis:
		if e.Elt != nil {
			w.visitExpr(e.Elt, nil)
		}
	case *ast.SelectorExpr:
		w.visitExpr(e.X, nil)
		if e.Sel != nil {
			w.reserved[e.Sel.Name] = true
			w.checkUnexportedMember(e.Sel.Name)
		}
	case *ast.IndexExpr:
		w.visitExpr(e.X, nil)
		w.visitExpr(e.Index, nil)
	case *ast.IndexListExpr:
		w.visitExpr(e.X, nil)
		for _, idx := range e.Indices {
			w.visitExpr(idx, nil)
		}
	case *ast.SliceExpr:
		w.visitExpr(e.X, nil)
		w.visitExpr(e.Low, nil)
		w.visitExpr(e.High, nil)
		w.visitExpr(e.Max, nil)
	case *ast.TypeAssertExpr:
		w.visitExpr(e.X, nil)
		w.visitExpr(e.Type, nil)
	case *ast.CallExpr:
		w.visitExpr(e.Fun, nil)
		for _, arg := range e.Args {
			w.visitExpr(arg, nil)
		}
	case *ast.FuncLit:
		w.pushScope()
		w.visitFuncType(e.Type, true)
		w.visitBlock(e.Body)
		w.popScope()
	case *ast.FuncType:
		w.pushScope()
		w.visitFuncType(e, false)
		w.popScope()
	case *ast.ArrayType:
		w.visitExpr(e.Len, nil)
		w.visitExpr(e.Elt, nil)
	case *ast.MapType:
		w.visitExpr(e.Key, nil)
		w.visitExpr(e.Value, nil)
	case *ast.ChanType:
		w.visitExpr(e.Value, nil)
	case *ast.StructType:
		if e.Fields != nil {
			for _, field := range e.Fields.List {
				for _, name := range field.Names {
					w.reserved[name.Name] = true
				}
				w.visitExpr(field.Type, nil)
			}
		}
	case *ast.InterfaceType:
		if e.Methods != nil {
			for _, method := range e.Methods.List {
				for _, name := range method.Names {
					w.reserved[name.Name] = true
				}
				w.visitExpr(method.Type, nil)
			}
		}
	case *ast.CompositeLit:
		if e.Type != nil {
			w.visitExpr(e.Type, nil)
		}
		effType := e.Type
		if effType == nil {
			effType = expectedType
		}
		mode, elemType := w.classifyLitType(effType)
		for _, elt := range e.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				switch mode {
				case litKeyStruct:
					if id, isIdent := kv.Key.(*ast.Ident); isIdent {
						w.reserved[id.Name] = true
						w.checkUnexportedMember(id.Name)
					} else {
						w.visitExpr(kv.Key, nil)
					}
					w.visitExpr(kv.Value, nil)
				case litKeyExpr:
					w.visitExpr(kv.Key, nil)
					w.visitExpr(kv.Value, elemType)
				case litKeyExternal:
					if id, isIdent := kv.Key.(*ast.Ident); isIdent {
						w.reserved[id.Name] = true
						if !w.isLocal(id.Name) {
							if _, isTop := w.topLevelByName[id.Name]; isTop {
								w.fallback = true
								return
							}
							if _, isImp := w.fileImports[id.Name]; isImp {
								w.fallback = true
								return
							}
						}
					} else {
						w.visitExpr(kv.Key, nil)
					}
					w.visitExpr(kv.Value, nil)
				default:
					if id, isIdent := kv.Key.(*ast.Ident); isIdent {
						w.reserved[id.Name] = true
						if !w.isLocal(id.Name) {
							if _, isTop := w.topLevelByName[id.Name]; isTop {
								w.fallback = true
								return
							}
							if _, isImp := w.fileImports[id.Name]; isImp {
								w.fallback = true
								return
							}
						}
						w.checkUnexportedMember(id.Name)
					} else {
						w.visitExpr(kv.Key, nil)
					}
					w.visitExpr(kv.Value, nil)
				}
			} else {
				w.visitExpr(elt, elemType)
			}
		}
	case *ast.KeyValueExpr:
		w.visitExpr(e.Key, nil)
		w.visitExpr(e.Value, nil)
	default:
		w.fallback = true
	}
}

func (w *fastScopeWalker) visitBlock(block *ast.BlockStmt) {
	if block == nil || w.fallback {
		return
	}
	w.pushScope()
	for _, stmt := range block.List {
		w.visitStmt(stmt)
		if w.fallback {
			break
		}
	}
	w.popScope()
}

func (w *fastScopeWalker) visitStmt(stmt ast.Stmt) {
	if stmt == nil || w.fallback {
		return
	}
	switch s := stmt.(type) {
	case *ast.EmptyStmt:
		return
	case *ast.BlockStmt:
		w.visitBlock(s)
	case *ast.ExprStmt:
		w.visitExpr(s.X, nil)
	case *ast.SendStmt:
		w.visitExpr(s.Chan, nil)
		w.visitExpr(s.Value, nil)
	case *ast.IncDecStmt:
		w.visitExpr(s.X, nil)
	case *ast.GoStmt:
		w.visitExpr(s.Call, nil)
	case *ast.DeferStmt:
		w.visitExpr(s.Call, nil)
	case *ast.ReturnStmt:
		for _, res := range s.Results {
			w.visitExpr(res, nil)
		}
	case *ast.BranchStmt:
		if s.Label != nil {
			w.reserved[s.Label.Name] = true
		}
	case *ast.LabeledStmt:
		if s.Label != nil {
			w.reserved[s.Label.Name] = true
		}
		w.visitStmt(s.Stmt)
	case *ast.AssignStmt:
		if s.Tok == token.DEFINE {
			for _, rhs := range s.Rhs {
				w.visitExpr(rhs, nil)
			}
			for _, lhs := range s.Lhs {
				if id, ok := lhs.(*ast.Ident); ok {
					w.bindLocal(id.Name)
				} else {
					w.visitExpr(lhs, nil)
				}
			}
		} else {
			for _, lhs := range s.Lhs {
				w.visitExpr(lhs, nil)
			}
			for _, rhs := range s.Rhs {
				w.visitExpr(rhs, nil)
			}
		}
	case *ast.DeclStmt:
		gd, ok := s.Decl.(*ast.GenDecl)
		if !ok {
			w.fallback = true
			return
		}
		for _, spec := range gd.Specs {
			switch sp := spec.(type) {
			case *ast.ValueSpec:
				if sp.Type != nil {
					w.visitExpr(sp.Type, nil)
				}
				for _, val := range sp.Values {
					w.visitExpr(val, sp.Type)
				}
				for _, name := range sp.Names {
					w.bindLocal(name.Name)
				}
			case *ast.TypeSpec:
				w.bindLocal(sp.Name.Name)
				if sp.TypeParams != nil {
					w.pushScope()
					for _, field := range sp.TypeParams.List {
						for _, name := range field.Names {
							w.bindLocal(name.Name)
						}
					}
					w.visitFieldTypes(sp.TypeParams)
					w.visitExpr(sp.Type, nil)
					w.popScope()
				} else {
					w.visitExpr(sp.Type, nil)
				}
			}
		}
	case *ast.IfStmt:
		w.pushScope()
		w.visitStmt(s.Init)
		w.visitExpr(s.Cond, nil)
		w.visitBlock(s.Body)
		w.visitStmt(s.Else)
		w.popScope()
	case *ast.ForStmt:
		w.pushScope()
		w.visitStmt(s.Init)
		w.visitExpr(s.Cond, nil)
		w.visitStmt(s.Post)
		w.visitBlock(s.Body)
		w.popScope()
	case *ast.RangeStmt:
		w.pushScope()
		w.visitExpr(s.X, nil)
		if s.Tok == token.DEFINE {
			if id, ok := s.Key.(*ast.Ident); ok {
				w.bindLocal(id.Name)
			} else {
				w.visitExpr(s.Key, nil)
			}
			if id, ok := s.Value.(*ast.Ident); ok {
				w.bindLocal(id.Name)
			} else {
				w.visitExpr(s.Value, nil)
			}
		} else {
			w.visitExpr(s.Key, nil)
			w.visitExpr(s.Value, nil)
		}
		w.visitBlock(s.Body)
		w.popScope()
	case *ast.SwitchStmt:
		w.pushScope()
		w.visitStmt(s.Init)
		w.visitExpr(s.Tag, nil)
		if s.Body != nil {
			for _, item := range s.Body.List {
				cc, ok := item.(*ast.CaseClause)
				if !ok {
					w.fallback = true
					break
				}
				for _, expr := range cc.List {
					w.visitExpr(expr, nil)
				}
				w.pushScope()
				for _, bs := range cc.Body {
					w.visitStmt(bs)
				}
				w.popScope()
			}
		}
		w.popScope()
	case *ast.TypeSwitchStmt:
		w.pushScope()
		w.visitStmt(s.Init)
		var boundName string
		switch a := s.Assign.(type) {
		case *ast.AssignStmt:
			for _, rhs := range a.Rhs {
				if ta, ok := rhs.(*ast.TypeAssertExpr); ok {
					w.visitExpr(ta.X, nil)
				} else {
					w.visitExpr(rhs, nil)
				}
			}
			if len(a.Lhs) == 1 {
				if id, ok := a.Lhs[0].(*ast.Ident); ok {
					boundName = id.Name
					w.reserved[boundName] = true
				}
			}
		case *ast.ExprStmt:
			if ta, ok := a.X.(*ast.TypeAssertExpr); ok {
				w.visitExpr(ta.X, nil)
			} else {
				w.visitExpr(a.X, nil)
			}
		}
		if s.Body != nil {
			for _, item := range s.Body.List {
				cc, ok := item.(*ast.CaseClause)
				if !ok {
					w.fallback = true
					break
				}
				for _, expr := range cc.List {
					w.visitExpr(expr, nil)
				}
				w.pushScope()
				if boundName != "" {
					w.bindLocal(boundName)
				}
				for _, bs := range cc.Body {
					w.visitStmt(bs)
				}
				w.popScope()
			}
		}
		w.popScope()
	case *ast.SelectStmt:
		if s.Body != nil {
			for _, item := range s.Body.List {
				cc, ok := item.(*ast.CommClause)
				if !ok {
					w.fallback = true
					break
				}
				w.pushScope()
				w.visitStmt(cc.Comm)
				for _, bs := range cc.Body {
					w.visitStmt(bs)
				}
				w.popScope()
			}
		}
	default:
		w.fallback = true
	}
}

func (w *fastScopeWalker) visitTopDecl(decl ast.Decl) {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		if d.Name != nil {
			w.reserved[d.Name.Name] = true
		}
		w.pushScope()
		if d.Recv != nil {
			// Receiver type is evaluated in file scope, before binding receiver var name.
			// Note: receiver type parameters (e.g. func (b Box[T]) Get() T) bind T in method scope.
			for _, field := range d.Recv.List {
				for _, name := range field.Names {
					w.reserved[name.Name] = true
				}
				w.visitReceiverType(field.Type)
			}
			w.bindFieldNames(d.Recv)
		}
		w.visitFuncType(d.Type, true)
		w.visitBlock(d.Body)
		w.popScope()
	case *ast.GenDecl:
		for _, spec := range d.Specs {
			switch sp := spec.(type) {
			case *ast.ValueSpec:
				for _, name := range sp.Names {
					w.reserved[name.Name] = true
				}
				if sp.Type != nil {
					w.visitExpr(sp.Type, nil)
				}
				for _, val := range sp.Values {
					w.visitExpr(val, sp.Type)
				}
			case *ast.TypeSpec:
				w.reserved[sp.Name.Name] = true
				if sp.TypeParams != nil {
					w.pushScope()
					for _, field := range sp.TypeParams.List {
						for _, name := range field.Names {
							w.bindLocal(name.Name)
						}
					}
					w.visitFieldTypes(sp.TypeParams)
					w.visitExpr(sp.Type, nil)
					w.popScope()
				} else {
					w.visitExpr(sp.Type, nil)
				}
			}
		}
	default:
		w.fallback = true
	}
}

// visitReceiverType visits a method receiver type such as *Box[T, U].
// The base type name is resolved in package scope; any type parameter idents
// inside [...] are bound into the method's local scope.
func (w *fastScopeWalker) visitReceiverType(expr ast.Expr) {
	switch e := expr.(type) {
	case *ast.StarExpr:
		w.visitReceiverType(e.X)
	case *ast.ParenExpr:
		w.visitReceiverType(e.X)
	case *ast.IndexExpr:
		w.visitReceiverType(e.X)
		if id, ok := e.Index.(*ast.Ident); ok {
			w.bindLocal(id.Name)
		}
	case *ast.IndexListExpr:
		w.visitReceiverType(e.X)
		for _, idx := range e.Indices {
			if id, ok := idx.(*ast.Ident); ok {
				w.bindLocal(id.Name)
			}
		}
	case *ast.Ident:
		w.resolveIdent(e)
	default:
		w.visitExpr(expr, nil)
	}
}

func isPureInitExprFast(fileImports map[string]string, topLevelTypeKind map[string]byte, expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.BasicLit, *ast.Ident, *ast.FuncLit:
		return true
	case *ast.ParenExpr:
		return isPureInitExprFast(fileImports, topLevelTypeKind, e.X)
	case *ast.UnaryExpr:
		return e.Op != token.ARROW && isPureInitExprFast(fileImports, topLevelTypeKind, e.X)
	case *ast.BinaryExpr:
		return isPureInitExprFast(fileImports, topLevelTypeKind, e.X) && isPureInitExprFast(fileImports, topLevelTypeKind, e.Y)
	case *ast.SelectorExpr:
		return isPureInitExprFast(fileImports, topLevelTypeKind, e.X)
	case *ast.IndexExpr:
		return isPureInitExprFast(fileImports, topLevelTypeKind, e.X) && isPureInitExprFast(fileImports, topLevelTypeKind, e.Index)
	case *ast.SliceExpr:
		if !isPureInitExprFast(fileImports, topLevelTypeKind, e.X) {
			return false
		}
		if e.Low != nil && !isPureInitExprFast(fileImports, topLevelTypeKind, e.Low) {
			return false
		}
		if e.High != nil && !isPureInitExprFast(fileImports, topLevelTypeKind, e.High) {
			return false
		}
		if e.Max != nil && !isPureInitExprFast(fileImports, topLevelTypeKind, e.Max) {
			return false
		}
		return true
	case *ast.TypeAssertExpr:
		return isPureInitExprFast(fileImports, topLevelTypeKind, e.X)
	case *ast.CompositeLit:
		for _, elt := range e.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				if !isPureInitExprFast(fileImports, topLevelTypeKind, kv.Key) || !isPureInitExprFast(fileImports, topLevelTypeKind, kv.Value) {
					return false
				}
			} else if !isPureInitExprFast(fileImports, topLevelTypeKind, elt) {
				return false
			}
		}
		return true
	case *ast.CallExpr:
		if isSyntacticTypeConversion(e.Fun, topLevelTypeKind) {
			for _, arg := range e.Args {
				if !isPureInitExprFast(fileImports, topLevelTypeKind, arg) {
					return false
				}
			}
			return true
		}
		if ident, ok := e.Fun.(*ast.Ident); ok {
			switch ident.Name {
			case "len", "cap", "new", "make", "complex", "real", "imag", "min", "max":
				if _, shadowed := topLevelTypeKind[ident.Name]; !shadowed {
					for _, arg := range e.Args {
						if !isPureInitExprFast(fileImports, topLevelTypeKind, arg) {
							return false
						}
					}
					return true
				}
			}
		}
		if sel, ok := e.Fun.(*ast.SelectorExpr); ok {
			if pkgIdent, ok := sel.X.(*ast.Ident); ok {
				if fileImports[pkgIdent.Name] == "gopurs/output/gopurs_runtime" && pureRuntimeInitFuncs[sel.Sel.Name] {
					for _, arg := range e.Args {
						if !isPureInitExprFast(fileImports, topLevelTypeKind, arg) {
							return false
						}
					}
					return true
				}
			}
		}
		return false
	default:
		return false
	}
}

func isSyntacticTypeConversion(fun ast.Expr, topLevelTypeKind map[string]byte) bool {
	switch f := fun.(type) {
	case *ast.ParenExpr:
		return isSyntacticTypeConversion(f.X, topLevelTypeKind)
	case *ast.ArrayType, *ast.MapType, *ast.StructType, *ast.InterfaceType, *ast.ChanType, *ast.FuncType:
		return true
	case *ast.StarExpr:
		return isSyntacticTypeConversion(f.X, topLevelTypeKind)
	case *ast.Ident:
		if goPredeclaredTypes[f.Name] {
			return true
		}
		_, isType := topLevelTypeKind[f.Name]
		return isType
	default:
		return false
	}
}

func collectUnexportedFromType(expr ast.Expr, out *[]string) {
	switch t := expr.(type) {
	case *ast.StructType:
		if t.Fields != nil {
			for _, f := range t.Fields.List {
				if len(f.Names) == 0 {
					if embName, ok := receiverBaseTypeName(f.Type); ok && embName != "_" && !ast.IsExported(embName) {
						*out = append(*out, embName)
					}
				}
				for _, n := range f.Names {
					if n.Name != "_" && !ast.IsExported(n.Name) {
						*out = append(*out, n.Name)
					}
				}
				collectUnexportedFromType(f.Type, out)
			}
		}
	case *ast.InterfaceType:
		if t.Methods != nil {
			for _, m := range t.Methods.List {
				for _, n := range m.Names {
					if n.Name != "_" && !ast.IsExported(n.Name) {
						*out = append(*out, n.Name)
					}
				}
			}
		}
	case *ast.ArrayType:
		collectUnexportedFromType(t.Elt, out)
	case *ast.MapType:
		collectUnexportedFromType(t.Key, out)
		collectUnexportedFromType(t.Value, out)
	case *ast.StarExpr:
		collectUnexportedFromType(t.X, out)
	}
}

// tryPackageSourcesFast partitions and renders Go packages without invoking
// go/types.Config.Check by resolving package-level symbols and external imports
// through Go's exact lexical scoping rules in parallel.
//
// Returns (result, true, nil) on success, (nil, false, nil) if any input
