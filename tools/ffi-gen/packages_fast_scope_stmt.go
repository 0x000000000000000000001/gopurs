package main

import (
	"go/ast"
	"go/token"
)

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
