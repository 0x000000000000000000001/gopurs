module Gopurs.Intrinsics.StateIdentityOps
  ( emit
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CallAnalysis (qualifiedTarget)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), constructorNames, structPointer)
import Gopurs.Ast.GoConversions (boxGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ModuleName(..))
import PureScript.Backend.Optimizer.FfiSupport (hashString)

-- Specialize `Control.Monad.State.Trans` dictionaries instantiated on
-- `Data.Identity` (`type State s = StateT s Identity`).
-- Because `Identity` is a zero-cost newtype, `StateT s Identity a` is directly
-- `s -> Tuple a s`: eliminating `ap`'s double `bind` + `Identity` closure layers
-- turns `applyStateT monadIdentity` from 7 closures + 14 Apply calls into 0
-- closures + 3 direct Apply calls, and pre-caches superclass thunks.
emit :: ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit { metadata, codegenStateRef, modNameStr } nextId fn args = do
  { mbMod, name } <- qualifiedTarget fn
  guard (mbMod == Just (ModuleName "Control.Monad.State.Trans"))
  arg <- case args of
    [ single ] -> Just single
    _ -> Nothing
  guard (Map.member "Data_Tuple.Tuple" metadata.ctorTypes)
  case name of
    "functorStateT" -> do
      guard (isNamed "Data.Identity" "functorIdentity" arg)
      guard (hasClassFields "Data.Functor.Functor" [ "map" ])
      pure { stmts: StmtEmpty, expr: emitFunctorDict, exprType: TypeValue, nextId }
    "applyStateT" -> do
      guard (isNamed "Data.Identity" "monadIdentity" arg)
      guard (hasClassFields "Data.Functor.Functor" [ "map" ])
      guard (hasClassFields "Control.Apply.Apply" [ "Functor0", "apply" ])
      pure { stmts: StmtEmpty, expr: emitApplyDict, exprType: TypeValue, nextId }
    "applicativeStateT" -> do
      guard (isNamed "Data.Identity" "monadIdentity" arg)
      guard (hasClassFields "Data.Functor.Functor" [ "map" ])
      guard (hasClassFields "Control.Apply.Apply" [ "Functor0", "apply" ])
      guard (hasClassFields "Control.Applicative.Applicative" [ "Apply0", "pure" ])
      pure { stmts: StmtEmpty, expr: emitApplicativeDict, exprType: TypeValue, nextId }
    "bindStateT" -> do
      guard (isNamed "Data.Identity" "monadIdentity" arg)
      guard (hasClassFields "Data.Functor.Functor" [ "map" ])
      guard (hasClassFields "Control.Apply.Apply" [ "Functor0", "apply" ])
      guard (hasClassFields "Control.Bind.Bind" [ "Apply0", "bind" ])
      pure { stmts: StmtEmpty, expr: emitBindDict, exprType: TypeValue, nextId }
    "monadStateT" -> do
      guard (isNamed "Data.Identity" "monadIdentity" arg)
      guard (hasClassFields "Data.Functor.Functor" [ "map" ])
      guard (hasClassFields "Control.Apply.Apply" [ "Functor0", "apply" ])
      guard (hasClassFields "Control.Applicative.Applicative" [ "Apply0", "pure" ])
      guard (hasClassFields "Control.Bind.Bind" [ "Apply0", "bind" ])
      guard (hasClassFields "Control.Monad.Monad" [ "Applicative0", "Bind1" ])
      pure { stmts: StmtEmpty, expr: emitMonadDict, exprType: TypeValue, nextId }
    _ -> Nothing
  where
  hasClassFields fullName expectedNames = case Map.lookup fullName metadata.classDeclsFields of
    Just info -> map _.name info.fields == expectedNames && Array.length info.vars == 1
    Nothing -> false

  rt name' = GoSelector (GoVar "gopurs_runtime") name'

  tupleNames = constructorNames "Data_Tuple" "Tuple"
  tuplePtr = structPointer { baseStructName: tupleNames.baseStructName, fullName: "Data.Tuple.Tuple", structName: tupleNames.structName, symbol: tupleNames.symbol } [ TypeValue, TypeValue ]
  mkTuple v0 v1 =
    boxGoExpr codegenStateRef modNameStr
      (GoConstructor (hashString tupleNames.baseStructName) tupleNames.symbol [ TypeValue, TypeValue ] [ v0, v1 ])
      tuplePtr
  tupleField expr idx = GoConstructorAccess expr tupleNames.symbol [ TypeValue, TypeValue ] idx false

  boxClassDict modPrefix ctorName fullName fields =
    let
      names = constructorNames modPrefix ctorName
      ptr = structPointer { baseStructName: names.baseStructName, fullName, structName: names.structName, symbol: names.symbol } [ TypeValue ]
    in
      boxGoExpr codegenStateRef modNameStr
        (GoConstructor (hashString names.baseStructName) names.symbol [ TypeValue ] fields)
        ptr

  constThunk varName =
    GoCall (rt "Func")
      [ GoFuncBlock [ Tuple "_" TypeValue ] [ GoReturn (GoVar varName) ] TypeValue ]

  mapFn =
    GoCall (rt "Func3")
      [ GoFuncBlock [ Tuple "_f" TypeValue, Tuple "_v" TypeValue, Tuple "_s" TypeValue ]
          [ GoAssign "_t" (GoCall (rt "Apply") [ GoVar "_v", GoVar "_s" ])
          , GoReturn (mkTuple (GoCall (rt "Apply") [ GoVar "_f", tupleField (GoVar "_t") 0 ]) (tupleField (GoVar "_t") 1))
          ] TypeValue
      ]

  applyFn =
    GoCall (rt "Func3")
      [ GoFuncBlock [ Tuple "_f" TypeValue, Tuple "_a" TypeValue, Tuple "_s" TypeValue ]
          [ GoAssign "_t1" (GoCall (rt "Apply") [ GoVar "_f", GoVar "_s" ])
          , GoAssign "_t2" (GoCall (rt "Apply") [ GoVar "_a", tupleField (GoVar "_t1") 1 ])
          , GoReturn (mkTuple (GoCall (rt "Apply") [ tupleField (GoVar "_t1") 0, tupleField (GoVar "_t2") 0 ]) (tupleField (GoVar "_t2") 1))
          ] TypeValue
      ]

  pureFn =
    GoCall (rt "Func2")
      [ GoFuncBlock [ Tuple "_a" TypeValue, Tuple "_s" TypeValue ]
          [ GoReturn (mkTuple (GoVar "_a") (GoVar "_s")) ] TypeValue
      ]

  bindFn =
    GoCall (rt "Func3")
      [ GoFuncBlock [ Tuple "_v" TypeValue, Tuple "_f" TypeValue, Tuple "_s" TypeValue ]
          [ GoAssign "_t" (GoCall (rt "Apply") [ GoVar "_v", GoVar "_s" ])
          , GoReturn (GoCall (rt "Apply2") [ GoVar "_f", tupleField (GoVar "_t") 0, tupleField (GoVar "_t") 1 ])
          ] TypeValue
      ]

  emitFunctorDict =
    boxClassDict "Data_Functor" "Functor" "Data.Functor.Functor" [ mapFn ]

  emitApplyDict =
    GoCall (GoFuncBlock []
      [ GoAssign "_functor" emitFunctorDict
      , GoReturn (boxClassDict "Control_Apply" "Apply" "Control.Apply.Apply" [ constThunk "_functor", applyFn ])
      ] TypeValue) []

  emitApplicativeDict =
    GoCall (GoFuncBlock []
      [ GoAssign "_functor" emitFunctorDict
      , GoAssign "_apply" (boxClassDict "Control_Apply" "Apply" "Control.Apply.Apply" [ constThunk "_functor", applyFn ])
      , GoReturn (boxClassDict "Control_Applicative" "Applicative" "Control.Applicative.Applicative" [ constThunk "_apply", pureFn ])
      ] TypeValue) []

  emitBindDict =
    GoCall (GoFuncBlock []
      [ GoAssign "_functor" emitFunctorDict
      , GoAssign "_apply" (boxClassDict "Control_Apply" "Apply" "Control.Apply.Apply" [ constThunk "_functor", applyFn ])
      , GoReturn (boxClassDict "Control_Bind" "Bind" "Control.Bind.Bind" [ constThunk "_apply", bindFn ])
      ] TypeValue) []

  emitMonadDict =
    GoCall (GoFuncBlock []
      [ GoAssign "_functor" emitFunctorDict
      , GoAssign "_apply" (boxClassDict "Control_Apply" "Apply" "Control.Apply.Apply" [ constThunk "_functor", applyFn ])
      , GoAssign "_applicative" (boxClassDict "Control_Applicative" "Applicative" "Control.Applicative.Applicative" [ constThunk "_apply", pureFn ])
      , GoAssign "_bind" (boxClassDict "Control_Bind" "Bind" "Control.Bind.Bind" [ constThunk "_apply", bindFn ])
      , GoReturn (boxClassDict "Control_Monad" "Monad" "Control.Monad.Monad" [ constThunk "_applicative", constThunk "_bind" ])
      ] TypeValue) []

isNamed :: String -> String -> TcoExpr -> Boolean
isNamed modName name expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName) && target.name == name
  Nothing -> false
