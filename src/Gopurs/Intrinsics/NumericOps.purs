module Gopurs.Intrinsics.NumericOps
  ( emit
  , emitOrderingTagTest
  , extractScalarOrdArgs
  ) where

import Prelude

import Data.Enum (fromEnum)
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.CodeUnits as CU
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CallAnalysis (collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.ExprAnalysis (extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, TranslateExpr, childContext)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), constructorNames, rawGo)
import Gopurs.Ast.GoConversions (coerceGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FfiSupport (hashString)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendSyntax(Accessor, CtorSaturated, Lit))
import PureScript.Backend.Optimizer.Syntax as Syn

emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId _expression fn args =
  case emitIntOps translate context nextId fn args of
    Just r -> Just r
    Nothing -> case emitNumberOps translate context nextId fn args of
      Just r -> Just r
      Nothing -> case emitFloat32Ops translate context nextId fn args of
        Just r -> Just r
        Nothing -> emitScalarOrdCompare translate context nextId fn args

emitScalarOrdCompare :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitScalarOrdCompare translate context nextId fn args =
  case emitOrdImpl translate context nextId fn args of
    Just r -> Just r
    Nothing -> case emitOrdDictCompare translate context nextId fn args of
      Just r -> Just r
      Nothing -> emitOrdMinMax translate context nextId fn args

-- Inline `Data.Ord.ord{Int,Number,String,Char,Boolean}Impl lt eq gt x y` when
-- `lt`/`eq`/`gt` are the canonical `Data.Ordering` enum tags (`LT`/`EQ`/`GT`).
emitOrdImpl :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitOrdImpl translate context nextId fn args = case args of
  [ ltArg, eqArg, gtArg, aArg, bArg ] -> do
    kind <-
      if named "Data.Ord" "ordIntImpl" fn then Just TypeInt64
      else if named "Data.Ord" "ordNumberImpl" fn then Just TypeFloat64
      else if named "Data.Ord" "ordStringImpl" fn || named "Data.Ord" "ordCharImpl" fn then Just TypeString
      else if named "Data.Ord" "ordBooleanImpl" fn then Just TypeBool
      else Nothing
    if isOrderingCtor "LT" ltArg && isOrderingCtor "EQ" eqArg && isOrderingCtor "GT" gtArg then
      emitInlineOrdCmp translate context nextId kind aArg bArg
    else
      Nothing
  _ -> Nothing

isOrderingCtor :: String -> TcoExpr -> Boolean
isOrderingCtor ctorName expr = case unwrapTcoExpr expr of
  CtorSaturated (Qualified (Just (ModuleName "Data.Ordering")) _) _ _ (Ident name) [] -> name == ctorName
  _ -> named "Data.Ordering" ctorName expr

emitOrdDictCompare :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitOrdDictCompare translate context nextId fn args = do
  Tuple dict (Tuple aArg bArg) <- case unwrapTcoExpr fn, args of
    Accessor d (GetProp "compare"), [ a, b ] -> Just (Tuple d (Tuple a b))
    _, [ d, a, b ] | named "Data.Ord" "compare" fn -> Just (Tuple d (Tuple a b))
    _, _ -> Nothing
  kind <-
    if named "Data.Ord" "ordInt" dict then Just TypeInt64
    else if named "Data.Ord" "ordNumber" dict then Just TypeFloat64
    else if named "Data.Ord" "ordString" dict || named "Data.Ord" "ordChar" dict then Just TypeString
    else if named "Data.Ord" "ordBoolean" dict then Just TypeBool
    else Nothing
  emitInlineOrdCmp translate context nextId kind aArg bArg

-- Inline `Data.Ord.min` / `Data.Ord.max` for canonical scalar `Ord` dictionaries
-- (`ordInt`, `ordNumber`, `ordString`, `ordChar`) as well as monomorphized
-- `Data.Ord.min__<hash>` / `max__<hash>` (sound by PureScript typeclass coherence).
emitOrdMinMax :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitOrdMinMax translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  target <- qualifiedTarget fn
  if target.mbMod /= Just (ModuleName "Data.Ord") then Nothing
  else do
    Tuple isMin isMono <-
      if target.name == "min" then Just (Tuple true false)
      else if target.name == "max" then Just (Tuple false false)
      else if String.indexOf (Pattern "min__") target.name == Just 0 then Just (Tuple true true)
      else if String.indexOf (Pattern "max__") target.name == Just 0 then Just (Tuple false true)
      else Nothing
    Tuple kind (Tuple aArg bArg) <- case isMono, args of
      false, [ dict, a, b ] -> do
        k <-
          if named "Data.Ord" "ordInt" dict then Just TypeInt64
          else if named "Data.Ord" "ordNumber" dict then Just TypeFloat64
          else if named "Data.Ord" "ordString" dict || named "Data.Ord" "ordChar" dict then Just TypeString
          else Nothing
        Just (Tuple k (Tuple a b))
      true, [ a, b ] -> do
        k <- scalarFromExprType (case extractFuncType fn of
          Just { fArgs: [ t0, t1 ] } | t0 == t1 -> t0
          _ -> case getExprType a of
            Any -> getExprType b
            t0 -> t0)
        Just (Tuple k (Tuple a b))
      _, _ -> Nothing
    let
      kCtx = (childContext context Nothing) { mbExpectedGoType = Just kind }
      rA = translate kCtx nextId aArg
      rB = translate kCtx rA.nextId bArg
      aGo = coerceGoExpr codegenStateRef modNameStr rA.expr rA.exprType kind
      bGo = coerceGoExpr codegenStateRef modNameStr rB.expr rB.exprType kind
      -- PureScript `min x y` returns `x` on LT/EQ and `y` on GT (`x <= y ? x : y`);
      -- `max x y` returns `y` on LT and `x` on EQ/GT (`x < y ? y : x`).
      -- For `int64` and `string` (no NaN), Go's builtin `min`/`max` is 100% exact.
      -- For `float64`, preserve PureScript's exact NaN tie-breaking inline.
      expr = case kind of
        TypeFloat64 ->
          let
            cmpOp = if isMin then "<=" else "<"
            thenVal = if isMin then GoVar "_a" else GoVar "_b"
            elseVal = if isMin then GoVar "_b" else GoVar "_a"
          in
            GoCall
              (GoFuncBlock [ Tuple "_a" TypeFloat64, Tuple "_b" TypeFloat64 ]
                [ GoIfElse (GoBinOp cmpOp (GoVar "_a") (GoVar "_b")) [ GoReturn thenVal ] []
                , GoReturn elseVal
                ] TypeFloat64)
              [ aGo, bGo ]
        _ ->
          GoCall (GoVar (if isMin then "min" else "max")) [ aGo, bGo ]
    pure
      { stmts: rA.stmts <> rB.stmts
      , expr
      , exprType: kind
      , nextId: rB.nextId
      }
  where
  scalarFromExprType = case _ of
    Int -> Just TypeInt64
    Number -> Just TypeFloat64
    String -> Just TypeString
    Char -> Just TypeString
    _ -> Nothing

-- Simplify `OpIsTag Data.Ordering.{LT,EQ,GT} (compare a b)` directly to a
-- native Go comparison (`<`, `==`, `>`) without constructing an Ordering tag.
emitOrderingTagTest :: TranslateExpr -> ExprContext -> Int -> String -> TcoExpr -> Maybe ExprResult
emitOrderingTagTest translate context@{ codegenStateRef, modNameStr } nextId tagName expr = do
  { kind, aArg, bArg } <- extractScalarOrdArgs expr
  let
    rA = translate ((childContext context Nothing) { mbExpectedGoType = Just kind }) nextId aArg
    rB = translate ((childContext context Nothing) { mbExpectedGoType = Just kind }) rA.nextId bArg
    aGo = coerceGoExpr codegenStateRef modNameStr rA.expr rA.exprType kind
    bGo = coerceGoExpr codegenStateRef modNameStr rB.expr rB.exprType kind
  cmpExpr <- case kind, tagName of
    TypeInt64, "LT" -> Just (GoBinOp "<" aGo bGo)
    TypeInt64, "EQ" -> Just (GoBinOp "==" aGo bGo)
    TypeInt64, "GT" -> Just (GoBinOp ">" aGo bGo)
    TypeString, "LT" -> Just (fastAsciiStringCmp "<" aGo bGo)
    TypeString, "EQ" -> Just (GoBinOp "==" aGo bGo)
    TypeString, "GT" -> Just (fastAsciiStringCmp ">" aGo bGo)
    TypeFloat64, "LT" -> Just (GoBinOp "<" aGo bGo)
    TypeFloat64, "EQ" -> Just (GoBinOp "==" aGo bGo)
    TypeBool, "LT" -> Just (GoBinOp "&&" (GoPrefixOp "!" aGo) bGo)
    TypeBool, "EQ" -> Just (GoBinOp "==" aGo bGo)
    TypeBool, "GT" -> Just (GoBinOp "&&" aGo (GoPrefixOp "!" bGo))
    _, _ -> Nothing
  pure
    { stmts: rA.stmts <> rB.stmts
    , expr: cmpExpr
    , exprType: TypeBool
    , nextId: rB.nextId
    }

-- Avoid Go's runtime.cmpstring call when ordering a cheap pure string/char atom
-- against a 1-byte ASCII literal (e.g. `c >= '0' && c <= '9'`, `c >= 'a' && c <= 'z'`).
-- Byte-lexicographic semantics match Go `<` / `>` identically for all UTF-8 strings.
fastAsciiStringCmp :: String -> GoExpr -> GoExpr -> GoExpr
fastAsciiStringCmp op aGo bGo =
  case extractAsciiByte bGo, isCheapStringAtom aGo of
    Just code, true -> cmpVarVsByte op aGo code
    _, _ -> case extractAsciiByte aGo, isCheapStringAtom bGo of
      Just code, true -> cmpVarVsByte (if op == "<" then ">" else "<") bGo code
      _, _ -> GoBinOp op aGo bGo
  where
  extractAsciiByte = case _ of
    GoString s | CU.length s == 1 ->
      case CU.charAt 0 s of
        Just ch ->
          let n = fromEnum ch
          in if n >= 0 && n < 128 then Just n else Nothing
        Nothing -> Nothing
    _ -> Nothing

  isCheapStringAtom = case _ of
    GoVar _ -> true
    GoSelector (GoVar _) _ -> true
    GoRecordFieldAccess (GoVar _) _ -> true
    _ -> false

  cmpVarVsByte cmpOp sExpr code =
    let
      lenExpr = GoCall (GoVar "len") [ sExpr ]
      b0 = GoIndex sExpr (GoInt 0)
      byteLit = rawGo ("byte(" <> show code <> ")")
    in
      if cmpOp == "<" then
        -- s < k  <=>  len(s) == 0 || s[0] < byte(k)
        GoBinOp "||"
          (GoBinOp "==" lenExpr (GoInt 0))
          (GoBinOp "<" b0 byteLit)
      else
        -- s > k  <=>  len(s) > 0 && (s[0] > byte(k) || (s[0] == byte(k) && len(s) > 1))
        GoBinOp "&&"
          (GoBinOp ">" lenExpr (GoInt 0))
          (GoBinOp "||"
            (GoBinOp ">" b0 byteLit)
            (GoBinOp "&&"
              (GoBinOp "==" b0 byteLit)
              (GoBinOp ">" lenExpr (GoInt 1))))

extractScalarOrdArgs :: TcoExpr -> Maybe { kind :: GoType, aArg :: TcoExpr, bArg :: TcoExpr }
extractScalarOrdArgs e =
  let Tuple fn spine = collectGoSpine e
      args = getGoSpineArgs spine
  in case unwrapTcoExpr fn, args of
    _, [ ltArg, eqArg, gtArg, a, b ]
      | isOrderingCtor "LT" ltArg && isOrderingCtor "EQ" eqArg && isOrderingCtor "GT" gtArg -> do
          kind <-
            if named "Data.Ord" "ordIntImpl" fn then Just TypeInt64
            else if named "Data.Ord" "ordNumberImpl" fn then Just TypeFloat64
            else if named "Data.Ord" "ordStringImpl" fn || named "Data.Ord" "ordCharImpl" fn then Just TypeString
            else if named "Data.Ord" "ordBooleanImpl" fn then Just TypeBool
            else Nothing
          pure { kind, aArg: a, bArg: b }
    Accessor d (GetProp "compare"), [ a, b ] -> do
      kind <- ordDictKind d
      pure { kind, aArg: a, bArg: b }
    _, [ d, a, b ] | named "Data.Ord" "compare" fn -> do
      kind <- ordDictKind d
      pure { kind, aArg: a, bArg: b }
    _, _ -> Nothing
  where
  ordDictKind d
    | named "Data.Ord" "ordInt" d = Just TypeInt64
    | named "Data.Ord" "ordNumber" d = Just TypeFloat64
    | named "Data.Ord" "ordString" d || named "Data.Ord" "ordChar" d = Just TypeString
    | named "Data.Ord" "ordBoolean" d = Just TypeBool
    | otherwise = Nothing

emitInlineOrdCmp :: TranslateExpr -> ExprContext -> Int -> GoType -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitInlineOrdCmp translate context@{ codegenStateRef, modNameStr } nextId kind aArg bArg =
  let
    rA = translate ((childContext context Nothing) { mbExpectedGoType = Just kind }) nextId aArg
    rB = translate ((childContext context Nothing) { mbExpectedGoType = Just kind }) rA.nextId bArg
    aGo = coerceGoExpr codegenStateRef modNameStr rA.expr rA.exprType kind
    bGo = coerceGoExpr codegenStateRef modNameStr rB.expr rB.exprType kind
    ltTag = rawGo ("uint32(" <> hashString (constructorNames "Data_Ordering" "LT").baseStructName <> ")")
    eqTag = rawGo ("uint32(" <> hashString (constructorNames "Data_Ordering" "EQ").baseStructName <> ")")
    gtTag = rawGo ("uint32(" <> hashString (constructorNames "Data_Ordering" "GT").baseStructName <> ")")
    xVar = "ordCmp_x_" <> show rB.nextId
    yVar = "ordCmp_y_" <> show rB.nextId
    bodyStmts = case kind of
      TypeBool ->
        [ GoIfElse (GoBinOp "&&" (GoPrefixOp "!" (GoVar xVar)) (GoVar yVar)) [ GoReturn ltTag ] []
        , GoIfElse (GoBinOp "==" (GoVar xVar) (GoVar yVar)) [ GoReturn eqTag ] []
        , GoReturn gtTag
        ]
      _ ->
        [ GoIfElse (GoBinOp "<" (GoVar xVar) (GoVar yVar)) [ GoReturn ltTag ] []
        , GoIfElse (GoBinOp "==" (GoVar xVar) (GoVar yVar)) [ GoReturn eqTag ] []
        , GoReturn gtTag
        ]
    cmpCall = GoCall (GoFuncBlock [ Tuple xVar kind, Tuple yVar kind ] bodyStmts TypeUint32) [ aGo, bGo ]
  in
    Just
      { stmts: rA.stmts <> rB.stmts
      , expr: cmpCall
      , exprType: TypeUint32
      , nextId: rB.nextId + 1
      }

unwrapFn :: TcoExpr -> TcoExpr
unwrapFn expr = case unwrapTcoExpr expr of
  Syn.TypeApp inner _ -> unwrapFn inner
  _ -> expr

named :: String -> String -> TcoExpr -> Boolean
named modName name expr = case qualifiedTarget (unwrapFn expr) of
  Just target -> target.mbMod == Just (ModuleName modName) && target.name == name
  Nothing -> false

isCanonicalJust :: TcoExpr -> Boolean
isCanonicalJust expr = named "Data.Maybe" "Just" expr

isCanonicalNothing :: TcoExpr -> Boolean
isCanonicalNothing expr = case unwrapTcoExpr expr of
  CtorSaturated (Qualified (Just (ModuleName "Data.Maybe")) _) _ _ (Ident "Nothing") [] -> true
  _ -> named "Data.Maybe" "Nothing" expr

-- ---- 1. Data.Int intrinsics & fast parser ----

emitIntOps :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitIntOps translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ x ] | named "Data.Int" "toNumber" fn ->
      let
        rx = translate (childContext context (Just Int)) nextId x
        xi = coerceGoExpr codegenStateRef modNameStr rx.expr rx.exprType TypeInt64
      in
        Just
          { stmts: rx.stmts
          , expr: GoCall (GoVar "float64") [ xi ]
          , exprType: TypeFloat64
          , nextId: rx.nextId
          }
    [ x ] | named "Data.Int" "floor" fn -> emitIntClamp translate context nextId "IntFloor" x
    [ x ] | named "Data.Int" "ceil" fn -> emitIntClamp translate context nextId "IntCeil" x
    [ x ] | named "Data.Int" "round" fn -> emitIntClamp translate context nextId "IntRound" x
    [ s ] | named "Data.Int" "fromString" fn ->
      emitParseInt10 translate context nextId s
    [ rArg, s ] | named "Data.Int" "fromStringAs" fn ->
      case unwrapTcoExpr rArg of
        Lit (LitInt 10) -> emitParseInt10 translate context nextId s
        _ -> emitParseIntRadix translate context nextId rArg s
    [ justArg, nothingArg, rArg, s ]
      | named "Data.Int" "fromStringAsImpl" fn && isCanonicalJust justArg && isCanonicalNothing nothingArg ->
        case unwrapTcoExpr rArg of
          Lit (LitInt 10) -> emitParseInt10 translate context nextId s
          _ -> emitParseIntRadix translate context nextId rArg s
    _ -> Nothing

emitIntClamp :: TranslateExpr -> ExprContext -> Int -> String -> TcoExpr -> Maybe ExprResult
emitIntClamp translate context@{ codegenStateRef, modNameStr } nextId helper x =
  let
    rx = translate (childContext context (Just Number)) nextId x
    xf = coerceGoExpr codegenStateRef modNameStr rx.expr rx.exprType TypeFloat64
  in
    Just
      { stmts: rx.stmts
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") helper) [ xf ]
      , exprType: TypeInt64
      , nextId: rx.nextId
      }

emitParseInt10 :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Maybe ExprResult
emitParseInt10 translate context@{ codegenStateRef, modNameStr } nextId sArg =
  let
    rs = translate (childContext context (Just String)) nextId sArg
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
    maybeTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
    call = GoCall (GoFuncBlock [ Tuple "_s" TypeString ]
      [ rawGo "_v, _ok := gopurs_runtime.ParseInt32(_s)"
      , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
          [ GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar "_v" ], GoVar "_ok" ])
      ] maybeTy) [ sStr ]
  in
    Just { stmts: rs.stmts, expr: call, exprType: maybeTy, nextId: rs.nextId }

emitParseIntRadix :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitParseIntRadix translate context@{ codegenStateRef, modNameStr } nextId rArg sArg =
  let
    rr = translate (childContext context (Just Int)) nextId rArg
    rs = translate (childContext context (Just String)) rr.nextId sArg
    rInt = coerceGoExpr codegenStateRef modNameStr rr.expr rr.exprType TypeInt64
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
    maybeTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
    call = GoCall (GoFuncBlock [ Tuple "_r" TypeInt64, Tuple "_s" TypeString ]
      [ rawGo "_v, _ok := gopurs_runtime.ParseInt32Radix(_r, _s)"
      , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
          [ GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar "_v" ], GoVar "_ok" ])
      ] maybeTy) [ rInt, sStr ]
  in
    Just { stmts: rr.stmts <> rs.stmts, expr: call, exprType: maybeTy, nextId: rs.nextId }

-- ---- 2. Data.Number math intrinsics & fast parser ----

mathUnaryName :: String -> Maybe String
mathUnaryName = case _ of
  "abs" -> Just "Abs"
  "acos" -> Just "Acos"
  "asin" -> Just "Asin"
  "atan" -> Just "Atan"
  "ceil" -> Just "Ceil"
  "cos" -> Just "Cos"
  "exp" -> Just "Exp"
  "floor" -> Just "Floor"
  "log" -> Just "Log"
  "sin" -> Just "Sin"
  "sqrt" -> Just "Sqrt"
  "tan" -> Just "Tan"
  "trunc" -> Just "Trunc"
  _ -> Nothing

mathBinaryName :: String -> Maybe String
mathBinaryName = case _ of
  "atan2" -> Just "Atan2"
  "max" -> Just "Max"
  "min" -> Just "Min"
  "remainder" -> Just "Mod"
  _ -> Nothing

emitNumberOps :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitNumberOps translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  target <- qualifiedTarget (unwrapFn fn)
  if target.mbMod /= Just (ModuleName "Data.Number") then Nothing
  else case target.name, args of
    "fromString", [ s ] ->
      emitParseNumber translate context nextId s
    "fromStringImpl", [ s, isFin, justArg, nothingArg ]
      | named "Data.Number" "isFinite" isFin && isCanonicalJust justArg && isCanonicalNothing nothingArg ->
        emitParseNumber translate context nextId s
    "isNaN", [ x ] ->
      let
        rx = translate (childContext context (Just Number)) nextId x
        xf = coerceGoExpr codegenStateRef modNameStr rx.expr rx.exprType TypeFloat64
      in
        Just { stmts: rx.stmts, expr: GoCall (GoSelector (GoVar "math") "IsNaN") [ xf ], exprType: TypeBool, nextId: rx.nextId }
    "round", [ x ] ->
      let
        rx = translate (childContext context (Just Number)) nextId x
        xf = coerceGoExpr codegenStateRef modNameStr rx.expr rx.exprType TypeFloat64
      in
        Just { stmts: rx.stmts, expr: GoCall (GoSelector (GoVar "gopurs_runtime") "NumberRound") [ xf ], exprType: TypeFloat64, nextId: rx.nextId }
    "pow", [ a, b ] ->
      let
        ra = translate (childContext context (Just Number)) nextId a
        rb = translate (childContext context (Just Number)) ra.nextId b
        af = coerceGoExpr codegenStateRef modNameStr ra.expr ra.exprType TypeFloat64
        bf = coerceGoExpr codegenStateRef modNameStr rb.expr rb.exprType TypeFloat64
      in
        Just { stmts: ra.stmts <> rb.stmts, expr: GoCall (GoSelector (GoVar "gopurs_runtime") "NumberPow") [ af, bf ], exprType: TypeFloat64, nextId: rb.nextId }
    name, [ x ] | Just goFn <- mathUnaryName name ->
      let
        rx = translate (childContext context (Just Number)) nextId x
        xf = coerceGoExpr codegenStateRef modNameStr rx.expr rx.exprType TypeFloat64
      in
        Just { stmts: rx.stmts, expr: GoCall (GoSelector (GoVar "math") goFn) [ xf ], exprType: TypeFloat64, nextId: rx.nextId }
    name, [ a, b ] | Just goFn <- mathBinaryName name ->
      let
        ra = translate (childContext context (Just Number)) nextId a
        rb = translate (childContext context (Just Number)) ra.nextId b
        af = coerceGoExpr codegenStateRef modNameStr ra.expr ra.exprType TypeFloat64
        bf = coerceGoExpr codegenStateRef modNameStr rb.expr rb.exprType TypeFloat64
      in
        Just { stmts: ra.stmts <> rb.stmts, expr: GoCall (GoSelector (GoVar "math") goFn) [ af, bf ], exprType: TypeFloat64, nextId: rb.nextId }
    _, _ -> Nothing

emitParseNumber :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Maybe ExprResult
emitParseNumber translate context@{ codegenStateRef, modNameStr } nextId sArg =
  let
    rs = translate (childContext context (Just String)) nextId sArg
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
    maybeTy = TypeStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
    call = GoCall (GoFuncBlock [ Tuple "_s" TypeString ]
      [ rawGo "_v, _ok := gopurs_runtime.ParseNumber(_s)"
      , GoReturn (GoStructValue "Data.Maybe.Maybe" [ TypeValue, TypeBool ]
          [ GoCall (GoSelector (GoVar "gopurs_runtime") "Float") [ GoVar "_v" ], GoVar "_ok" ])
      ] maybeTy) [ sStr ]
  in
    Just { stmts: rs.stmts, expr: call, exprType: maybeTy, nextId: rs.nextId }

-- ---- 3. Data.Float32 native IEEE-754 float32 intrinsics ----

emitFloat32Ops :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFloat32Ops translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  target <- qualifiedTarget (unwrapFn fn)
  if target.mbMod /= Just (ModuleName "Data.Float32") then Nothing
  else
    let
      f32Ctx = (childContext context Nothing) { mbExpectedGoType = Just TypeFloat32 }
      asF32 r = coerceGoExpr codegenStateRef modNameStr r.expr r.exprType TypeFloat32
      binOp op retTy a b =
        let
          ra = translate f32Ctx nextId a
          rb = translate f32Ctx ra.nextId b
          rawExpr = GoBinOp op (asF32 ra) (asF32 rb)
          -- Go's spec allows ARM64 FMADDS fusion on bare `a*b + c`; explicit `float32(...)`
          -- enforces strict IEEE-754 per-op rounding with zero fusion drift.
          expr = if retTy == TypeFloat32 then GoCall (GoVar "float32") [ rawExpr ] else rawExpr
        in Just { stmts: ra.stmts <> rb.stmts, expr, exprType: retTy, nextId: rb.nextId }
      math1 goFn x =
        let rx = translate f32Ctx nextId x
        in Just
          { stmts: rx.stmts
          , expr: GoCall (GoVar "float32") [ GoCall (GoSelector (GoVar "math") goFn) [ GoCall (GoVar "float64") [ asF32 rx ] ] ]
          , exprType: TypeFloat32
          , nextId: rx.nextId
          }
      math2 goFn a b =
        let
          ra = translate f32Ctx nextId a
          rb = translate f32Ctx ra.nextId b
        in Just
          { stmts: ra.stmts <> rb.stmts
          , expr: GoCall (GoVar "float32") [ GoCall (GoSelector (GoVar "math") goFn) [ GoCall (GoVar "float64") [ asF32 ra ], GoCall (GoVar "float64") [ asF32 rb ] ] ]
          , exprType: TypeFloat32
          , nextId: rb.nextId
          }
    in case target.name, args of
      "fromNumber", [ x ] ->
        let
          rx = translate (childContext context (Just Number)) nextId x
          xf = coerceGoExpr codegenStateRef modNameStr rx.expr rx.exprType TypeFloat64
        in Just { stmts: rx.stmts, expr: GoCall (GoVar "float32") [ xf ], exprType: TypeFloat32, nextId: rx.nextId }
      "toNumber", [ x ] ->
        let rx = translate f32Ctx nextId x
        in Just { stmts: rx.stmts, expr: GoCall (GoVar "float64") [ asF32 rx ], exprType: TypeFloat64, nextId: rx.nextId }
      "fromInt", [ n ] ->
        let
          rn = translate (childContext context (Just Int)) nextId n
          ni = coerceGoExpr codegenStateRef modNameStr rn.expr rn.exprType TypeInt64
        in Just { stmts: rn.stmts, expr: GoCall (GoVar "float32") [ GoCall (GoVar "int32") [ ni ] ], exprType: TypeFloat32, nextId: rn.nextId }
      "floorToInt", [ x ] ->
        let rx = translate f32Ctx nextId x
        in Just
          { stmts: rx.stmts
          , expr: GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoCall (GoSelector (GoVar "math") "Floor") [ GoCall (GoVar "float64") [ asF32 rx ] ] ] ]
          , exprType: TypeInt64
          , nextId: rx.nextId
          }
      "negate", [ x ] ->
        let rx = translate f32Ctx nextId x
        in Just { stmts: rx.stmts, expr: GoPrefixOp "-" (asF32 rx), exprType: TypeFloat32, nextId: rx.nextId }
      "add", [ a, b ] -> binOp "+" TypeFloat32 a b
      "sub", [ a, b ] -> binOp "-" TypeFloat32 a b
      "mul", [ a, b ] -> binOp "*" TypeFloat32 a b
      "div", [ a, b ] -> binOp "/" TypeFloat32 a b
      "eq", [ a, b ] -> binOp "==" TypeBool a b
      "notEq", [ a, b ] -> binOp "!=" TypeBool a b
      "lt", [ a, b ] -> binOp "<" TypeBool a b
      "lte", [ a, b ] -> binOp "<=" TypeBool a b
      "gt", [ a, b ] -> binOp ">" TypeBool a b
      "gte", [ a, b ] -> binOp ">=" TypeBool a b
      "sqrt", [ x ] -> math1 "Sqrt" x
      "abs", [ x ] -> math1 "Abs" x
      "floor", [ x ] -> math1 "Floor" x
      "ceil", [ x ] -> math1 "Ceil" x
      "round", [ x ] -> math1 "Round" x
      "sin", [ x ] -> math1 "Sin" x
      "cos", [ x ] -> math1 "Cos" x
      "min", [ a, b ] -> math2 "Min" a b
      "max", [ a, b ] -> math2 "Max" a b
      "clamp", [ x, lo, hi ] ->
        let
          rx = translate f32Ctx nextId x
          rl = translate f32Ctx rx.nextId lo
          rh = translate f32Ctx rl.nextId hi
          call = GoCall (GoFuncBlock [ Tuple "_cx" TypeFloat32, Tuple "_cl" TypeFloat32, Tuple "_ch" TypeFloat32 ]
            [ GoIfElse (GoBinOp "<" (GoVar "_cx") (GoVar "_cl")) [ GoReturn (GoVar "_cl") ] []
            , GoIfElse (GoBinOp ">" (GoVar "_cx") (GoVar "_ch")) [ GoReturn (GoVar "_ch") ] []
            , GoReturn (GoVar "_cx")
            ] TypeFloat32) [ asF32 rx, asF32 rl, asF32 rh ]
        in Just { stmts: rx.stmts <> rl.stmts <> rh.stmts, expr: call, exprType: TypeFloat32, nextId: rh.nextId }
      _, _ -> Nothing
