module Gopurs.Opt.Calls.ClosedCallHoist
  ( optimizeDecls
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), isPureConstantExpr)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol, generated)

-- | General hoisting of lambda-invariant pure closed closure-building calls
-- | (e.g. `Call_Mod_tokKeyword("let")`, under-saturated `Apply(Get_Mod_f(), c)`)
-- | out of function/lambda bodies into deduplicated lazy `sync.Once` module
-- | `GoCachedValue` CAFs.
-- |
-- | Soundness invariants:
-- |   1. Only hoists expressions with zero free local variables (closed pure
-- |      constants, zero-arg `Get_*()` getters, or recursively closed pure
-- |      closure calls) located inside a parameterized function or nested
-- |      lambda (`inLambda = true`).
-- |   2. Tracks guaranteed remaining closure arity (`>= 1`): a hoisted call
-- |      must prove it returns an immutable function value (`TypeValue` closure
-- |      with arity >= 1) without executing eager side effects, allocations of
-- |      mutable `Rc == 1` ADTs/slices, or partial operations outside deferred
-- |      `GoFuncBlock`/`GoFuncLit` bodies. Under-saturated `Apply` is allowed
-- |      only when `calleeArity - appliedArgs >= 1`, so `Effect`/`ST` thunks
-- |      (arity 1) are never executed when hoisted.
-- |   3. Emitted as lazy `sync.Once` `GoCachedValue` getters (`Get_<mod>___caf_call_N`),
-- |      preventing Go package `init()` cycles and avoiding eager evaluation on
-- |      unreached branches.

type Analysis =
  { getterArity :: Map String Int
  , pureFnArity :: Map String Int
  }

type HoistState =
  { nextId :: Int
  , cache :: Map String GoSymbol
  , decls :: Array GoDecl
  }

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls =
  let
    analysis = analyzeDecls modNameStr decls
  in
    if Map.isEmpty analysis.pureFnArity && Map.isEmpty analysis.getterArity then decls
    else
      let
        step acc decl = case decl of
          GoFunctionDecl fn ->
            let
              inLam = not (Array.null fn.params)
              r = rewriteExpr modNameStr analysis fn.name.name inLam acc.st fn.body
            in
              { st: r.st, out: Array.snoc acc.out (GoFunctionDecl (fn { body = r.expr })) }
          GoCachedValue b ->
            let
              selfGetter = "Get_" <> b.identifier.name
              r = rewriteExpr modNameStr analysis selfGetter false acc.st b.expression
            in
              { st: r.st, out: Array.snoc acc.out (GoCachedValue (b { expression = r.expr })) }
          other ->
            acc { out = Array.snoc acc.out other }

        res = foldl step { st: { nextId: 0, cache: Map.empty, decls: [] }, out: [] } decls
      in
        if Array.null res.st.decls then decls
        else res.out <> res.st.decls

analyzeDecls :: String -> Array GoDecl -> Analysis
analyzeDecls modNameStr decls =
  let
    callPrefix = "Call_" <> modNameStr <> "_"
    cachedVals = Array.mapMaybe
      (\d -> case d of
        GoCachedValue b | b.goType == TypeValue -> Just b
        _ -> Nothing)
      decls

    valueFns = Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn
          | fn.result == TypeValue
          , not (Array.null fn.params)
          , String.indexOf (Pattern callPrefix) fn.name.name == Just 0 ->
              Just fn
        _ -> Nothing)
      decls

    computeGetters gMap pMap = foldl
      (\acc b ->
        let
          gName = "Get_" <> b.identifier.name
          arity = closureExprArity gMap pMap b.expression
        in
          if arity >= 2 then Map.insert gName arity acc else acc)
      gMap
      cachedVals

    fixpoint iter gMap pMap =
      if iter <= 0 then { getterArity: gMap, pureFnArity: pMap }
      else
        let
          g1 = computeGetters gMap pMap
          p1 = foldl
            (\acc fn ->
              case bodyClosureReturnArity g1 acc fn.body of
                Just arity | arity >= 1 -> Map.insert fn.name.name arity acc
                _ -> acc)
            pMap
            valueFns
          g2 = computeGetters g1 p1
        in
          if Map.size g2 == Map.size gMap && Map.size p1 == Map.size pMap then
            { getterArity: g2, pureFnArity: p1 }
          else
            fixpoint (iter - 1) g2 p1
  in
    fixpoint 6 Map.empty Map.empty

runtimeFuncArity :: String -> Int
runtimeFuncArity = case _ of
  "Func" -> 1
  "Func2" -> 2
  "Func3" -> 3
  "Func4" -> 4
  "Func5" -> 5
  "Func6" -> 6
  "Func7" -> 7
  "Func8" -> 8
  "Func9" -> 9
  "Func10" -> 10
  "Func11" -> 11
  _ -> 0

runtimeApplyArity :: String -> Int
runtimeApplyArity = case _ of
  "Apply" -> 1
  "Apply2" -> 2
  "Apply3" -> 3
  "Apply4" -> 4
  "Apply5" -> 5
  _ -> 0

isRuntimeScalarBox :: String -> Boolean
isRuntimeScalarBox = case _ of
  "Int" -> true
  "Float" -> true
  "Number" -> true
  "Float32" -> true
  "Bool" -> true
  "Str" -> true
  "StrWithCodeUnits" -> true
  "NegativeZero" -> true
  "Char" -> true
  "Unit" -> true
  _ -> false

-- Guaranteed closure arity returned by an eager pure expression (0 = unknown/not a closure).
closureExprArity :: Map String Int -> Map String Int -> GoExpr -> Int
closureExprArity getterArity pureFnArity = go
  where
  go = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ GoFuncBlock _ ss _ ]
      | runtimeFuncArity fn > 0 ->
          let
            a = runtimeFuncArity fn
            nested = if a == 1 then singleReturnClosureArity ss else 0
          in a + nested
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ GoFuncLit _ _ ret _ ]
      | runtimeFuncArity fn > 0 ->
          let
            a = runtimeFuncArity fn
            nested = if a == 1 then go ret else 0
          in a + nested
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ GoRef (SymbolReference sym) ]
      | runtimeFuncArity fn > 0 ->
          runtimeFuncArity fn + fromMaybe 0 (Map.lookup sym.name pureFnArity)
    GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionData") [ inner, GoFuncBlock _ _ _ ] ->
      go inner
    GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionData") [ inner, GoFuncLit _ _ _ _ ] ->
      go inner
    GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionDataPair") [ inner, GoFuncBlock _ _ _ ] ->
      go inner
    GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionDataPair") [ inner, GoFuncLit _ _ _ _ ] ->
      go inner
    GoCall (GoRef (SymbolReference sym)) [] ->
      fromMaybe 0 (Map.lookup sym.name getterArity)
    GoCall (GoRef (SymbolReference sym)) args
      | Array.all (isPureEagerExpr getterArity pureFnArity) args ->
          fromMaybe 0 (Map.lookup sym.name pureFnArity)
    GoCall (GoSelector (GoVar "gopurs_runtime") ap) args
      | runtimeApplyArity ap > 0 && Array.length args == runtimeApplyArity ap + 1 ->
          case Array.uncons args of
            Just { head: fnExpr, tail: argExprs }
              | Array.all (isPureEagerExpr getterArity pureFnArity) argExprs ->
                  let rem = go fnExpr - Array.length argExprs
                  in if rem >= 1 then rem else 0
            _ -> 0
    _ -> 0

  singleReturnClosureArity ss = case Array.last ss of
    Just (GoReturn e) | Array.length ss == 1 -> go e
    _ -> 0

-- Conservative check that an eager expression (outside deferred GoFuncBlock/GoFuncLit)
-- performs no side effects, panics, or mutable allocations.
isPureEagerExpr :: Map String Int -> Map String Int -> GoExpr -> Boolean
isPureEagerExpr getterArity pureFnArity = go
  where
  go = case _ of
    GoVar _ -> true
    GoString _ -> true
    GoInt _ -> true
    GoFuncBlock _ _ _ -> true
    GoFuncLit _ _ _ _ -> true
    GoSelector inner _ -> go inner
    GoRecordFieldAccess inner _ -> go inner
    GoStructAccess inner _ -> go inner
    GoBinOp op l r -> op /= "/" && op /= "%" && go l && go r
    GoPrefixOp _ e -> go e
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) args ->
      if runtimeFuncArity fn > 0 then Array.all go args
      else if fn == "WithFunctionData" || fn == "WithFunctionDataPair" then Array.all go args
      else if isRuntimeScalarBox fn then Array.all go args
      else if runtimeApplyArity fn > 0 && Array.length args == runtimeApplyArity fn + 1 then
        case Array.uncons args of
          Just { head: fnExpr, tail: argExprs } ->
            closureExprArity getterArity pureFnArity fnExpr > Array.length argExprs && Array.all go argExprs
          Nothing -> false
      else false
    GoCall (GoRef (SymbolReference sym)) [] ->
      String.indexOf (Pattern "Get_") sym.name == Just 0
    GoCall (GoRef (SymbolReference sym)) args ->
      Map.member sym.name pureFnArity && Array.all go args
    e -> isPureConstantExpr e

bodyClosureReturnArity :: Map String Int -> Map String Int -> GoExpr -> Maybe Int
bodyClosureReturnArity getterArity pureFnArity = checkBlock
  where
  checkBlock = case _ of
    GoBlock ss -> checkStmts ss
    GoReturn e ->
      let a = closureExprArity getterArity pureFnArity e
      in if a >= 1 then Just a else Nothing
    _ -> Nothing

  checkStmts ss =
    let
      step acc s = case acc of
        Nothing -> Nothing
        Just mbArity -> case s of
          GoReturn e ->
            let a = closureExprArity getterArity pureFnArity e
            in if a >= 1 then Just (Just (maybe a (min a) mbArity)) else Nothing
          GoAssign _ e ->
            if isPureEagerExpr getterArity pureFnArity e then Just mbArity else Nothing
          GoRaw code | String.indexOf (Pattern "_ = ") (String.trim code.text) == Just 0 ->
            Just mbArity
          GoBlock inner ->
            case checkStmts inner of
              Just a -> Just (Just (maybe a (min a) mbArity))
              Nothing -> Nothing
          GoIfElse c t f ->
            if isPureEagerExpr getterArity pureFnArity c then
              case checkStmts t, checkStmts f of
                Just a1, Just a2 ->
                  let a = min a1 a2
                  in Just (Just (maybe a (min a) mbArity))
                _, _ -> Nothing
            else Nothing
          _ -> Nothing
    in
      case foldl step (Just Nothing) ss of
        Just (Just a) | a >= 1 -> Just a
        _ -> Nothing

  maybe d f = case _ of
    Nothing -> d
    Just x -> f x

-- Check whether an argument expression inside a hoisted call is completely closed
-- (no local variables) and pure.
isClosedPureArg :: Analysis -> String -> GoExpr -> Boolean
isClosedPureArg analysis selfName = go
  where
  go = case _ of
    GoString _ -> true
    GoInt _ -> true
    GoCall (GoRef (SymbolReference sym)) [] ->
      String.indexOf (Pattern "Get_") sym.name == Just 0 && sym.name /= selfName
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) args
      | isRuntimeScalarBox fn -> Array.all go args
    e@(GoCall _ _) -> isHoistableCall analysis selfName e
    e -> isPureConstantExpr e

isHoistableCall :: Analysis -> String -> GoExpr -> Boolean
isHoistableCall analysis selfName = case _ of
  GoCall (GoRef (SymbolReference sym)) args
    | not (Array.null args)
    , sym.name /= selfName
    , Map.member sym.name analysis.pureFnArity ->
        Array.all (isClosedPureArg analysis selfName) args
  GoCall (GoSelector (GoVar "gopurs_runtime") ap) args
    | runtimeApplyArity ap > 0 && Array.length args == runtimeApplyArity ap + 1 ->
        case Array.uncons args of
          Just { head: fnExpr, tail: argExprs } ->
            let
              fnClosed = case fnExpr of
                GoCall (GoRef (SymbolReference sym)) [] ->
                  sym.name /= selfName && fromMaybe 0 (Map.lookup sym.name analysis.getterArity) > Array.length argExprs
                _ ->
                  isHoistableCall analysis selfName fnExpr
                    && closureExprArity analysis.getterArity analysis.pureFnArity fnExpr > Array.length argExprs
            in
              fnClosed && Array.all (isClosedPureArg analysis selfName) argExprs
          Nothing -> false
  _ -> false

-- Structural key for CAF deduplication. Fails closed (returns Nothing) if any
-- subexpression is unrecognized, preventing false collisions in `st.cache`.
exprKey :: GoExpr -> Maybe String
exprKey = case _ of
  GoString s -> Just ("S:" <> show s)
  GoInt n -> Just ("I:" <> show n)
  GoRaw c -> Just ("R:" <> show c.text <> "|" <> String.joinWith "," (map show c.imports))
  GoVar v -> Just ("V:" <> show v)
  GoRef (SymbolReference sym) -> Just ("Ref:" <> show sym.owner <> "." <> show sym.name)
  GoRef (LocalReference s) -> Just ("LRef:" <> show s)
  GoPrefixOp op e -> map (\k -> "Pre(" <> show op <> "," <> k <> ")") (exprKey e)
  GoBinOp op l r -> do
    kl <- exprKey l
    kr <- exprKey r
    pure ("Bin(" <> show op <> "," <> kl <> "," <> kr <> ")")
  GoSelector e f -> map (\k -> "Sel(" <> k <> "." <> show f <> ")") (exprKey e)
  GoCall fn args -> do
    kf <- exprKey fn
    ka <- traverse exprKey args
    pure ("Call(" <> kf <> ";" <> String.joinWith "," ka <> ")")
  GoBoxStructPointer h e -> map (\k -> "Box(" <> show h <> "," <> k <> ")") (exprKey e)
  GoBoxIntArray e -> map (\k -> "BoxIA(" <> k <> ")") (exprKey e)
  GoConstructor t sym _ args -> do
    ka <- traverse exprKey args
    pure ("Ctor(" <> show t <> "," <> show sym.name <> ";" <> String.joinWith "," ka <> ")")
  GoRecordDict _ props -> do
    kp <- traverse (\(Tuple k v) -> map (\kv -> show k <> ":" <> kv) (exprKey v)) props
    pure ("Rec(" <> String.joinWith "," kp <> ")")
  _ -> Nothing

hoistCall :: String -> HoistState -> GoExpr -> { st :: HoistState, expr :: GoExpr }
hoistCall modNameStr st expr =
  let
    mbKey = exprKey expr
  in
    case mbKey >>= \k -> Map.lookup k st.cache of
      Just getterSym ->
        { st, expr: GoCall (GoRef (SymbolReference getterSym)) [] }
      Nothing ->
        let
          idName = modNameStr <> "___caf_call_" <> show st.nextId
          decl = GoCachedValue
            { identifier: generated modNameStr idName
            , expression: expr
            , goType: TypeValue
            }
          getterSym = generated modNameStr ("Get_" <> idName)
          st' =
            { nextId: st.nextId + 1
            , cache: case mbKey of
                Just k -> Map.insert k getterSym st.cache
                Nothing -> st.cache
            , decls: Array.snoc st.decls decl
            }
        in
          { st: st', expr: GoCall (GoRef (SymbolReference getterSym)) [] }

rewriteMany
  :: (Boolean -> HoistState -> GoExpr -> { st :: HoistState, expr :: GoExpr })
  -> Boolean
  -> HoistState
  -> Array GoExpr
  -> { st :: HoistState, xs :: Array GoExpr }
rewriteMany go inLam st = foldl
  (\acc x ->
    let r = go inLam acc.st x
    in { st: r.st, xs: Array.snoc acc.xs r.expr })
  { st, xs: [] }

rewritePairs
  :: forall k
   . (Boolean -> HoistState -> GoExpr -> { st :: HoistState, expr :: GoExpr })
  -> Boolean
  -> HoistState
  -> Array (Tuple k GoExpr)
  -> { st :: HoistState, xs :: Array (Tuple k GoExpr) }
rewritePairs go inLam st = foldl
  (\acc (Tuple k v) ->
    let r = go inLam acc.st v
    in { st: r.st, xs: Array.snoc acc.xs (Tuple k r.expr) })
  { st, xs: [] }

rewriteExpr :: String -> Analysis -> String -> Boolean -> HoistState -> GoExpr -> { st :: HoistState, expr :: GoExpr }
rewriteExpr modNameStr analysis selfName = go
  where
  go inLam st expr = case expr of
    GoCall _ _ | inLam && isHoistableCall analysis selfName expr ->
      hoistCall modNameStr st expr
    GoBlock ss ->
      let r = rewriteMany go inLam st ss
      in { st: r.st, expr: GoBlock r.xs }
    GoCall fn args ->
      let
        rf = go inLam st fn
        ra = rewriteMany go inLam rf.st args
      in { st: ra.st, expr: GoCall rf.expr ra.xs }
    GoTypeApply fn tys ->
      let r = go inLam st fn
      in { st: r.st, expr: GoTypeApply r.expr tys }
    GoSelector obj f ->
      let r = go inLam st obj
      in { st: r.st, expr: GoSelector r.expr f }
    GoReturn e ->
      let r = go inLam st e
      in { st: r.st, expr: GoReturn r.expr }
    GoAssign k e ->
      let r = go inLam st e
      in { st: r.st, expr: GoAssign k r.expr }
    GoMutate k e ->
      let r = go inLam st e
      in { st: r.st, expr: GoMutate k r.expr }
    GoIfElse c y n ->
      let
        rc = go inLam st c
        ry = rewriteMany go inLam rc.st y
        rn = rewriteMany go inLam ry.st n
      in { st: rn.st, expr: GoIfElse rc.expr ry.xs rn.xs }
    GoFor lbl ss ->
      let r = rewriteMany go inLam st ss
      in { st: r.st, expr: GoFor lbl r.xs }
    GoForRange hdr ss ->
      let r = rewriteMany go inLam st ss
      in { st: r.st, expr: GoForRange hdr r.xs }
    GoFuncBlock ps ss rt ->
      let r = rewriteMany go true st ss
      in { st: r.st, expr: GoFuncBlock ps r.xs rt }
    GoFuncLit ps ss ret rt ->
      let
        rs = rewriteMany go true st ss
        rr = go true rs.st ret
      in { st: rr.st, expr: GoFuncLit ps rs.xs rr.expr rt }
    GoBranch bs d ->
      let
        rbs = foldl
          (\acc (Tuple c b) ->
            let
              rc = go inLam acc.st c
              rb = go inLam rc.st b
            in { st: rb.st, xs: Array.snoc acc.xs (Tuple rc.expr rb.expr) })
          { st, xs: [] }
          bs
        rd = go inLam rbs.st d
      in { st: rd.st, expr: GoBranch rbs.xs rd.expr }
    _ ->
      rewriteCompositeExpr go inLam st expr

rewriteCompositeExpr
  :: (Boolean -> HoistState -> GoExpr -> { st :: HoistState, expr :: GoExpr })
  -> Boolean
  -> HoistState
  -> GoExpr
  -> { st :: HoistState, expr :: GoExpr }
rewriteCompositeExpr go inLam st expr = case expr of
  GoConstructor tag sym tys args ->
    let r = rewriteMany go inLam st args
    in { st: r.st, expr: GoConstructor tag sym tys r.xs }
  GoConstructorDict tag args ->
    let r = rewriteMany go inLam st args
    in { st: r.st, expr: GoConstructorDict tag r.xs }
  GoConstructorAccess o sym tys i b ->
    let r = go inLam st o
    in { st: r.st, expr: GoConstructorAccess r.expr sym tys i b }
  GoBoxStructPointer h e ->
    let r = go inLam st e
    in { st: r.st, expr: GoBoxStructPointer h r.expr }
  GoBoxIntArray e ->
    let r = go inLam st e
    in { st: r.st, expr: GoBoxIntArray r.expr }
  GoUnboxIntArray e ->
    let r = go inLam st e
    in { st: r.st, expr: GoUnboxIntArray r.expr }
  GoFreshFilterArray e ->
    let r = go inLam st e
    in { st: r.st, expr: GoFreshFilterArray r.expr }
  GoStructValue n tys args ->
    let r = rewriteMany go inLam st args
    in { st: r.st, expr: GoStructValue n tys r.xs }
  GoRecordDict ty props ->
    let r = rewritePairs go inLam st props
    in { st: r.st, expr: GoRecordDict ty r.xs }
  GoRecordUpdateNative ty o props ->
    let
      ro = go inLam st o
      rp = rewritePairs go inLam ro.st props
    in { st: rp.st, expr: GoRecordUpdateNative ty ro.expr rp.xs }
  GoRecordUpdateDict o props ->
    let
      ro = go inLam st o
      rp = rewritePairs go inLam ro.st props
    in { st: rp.st, expr: GoRecordUpdateDict ro.expr rp.xs }
  GoRecordUpdateStatic o sz u1 u2 ->
    let
      ro = go inLam st o
      r1 = rewritePairs go inLam ro.st u1
      r2 = rewritePairs go inLam r1.st u2
    in { st: r2.st, expr: GoRecordUpdateStatic ro.expr sz r1.xs r2.xs }
  GoRecordAccess o f ->
    let r = go inLam st o
    in { st: r.st, expr: GoRecordAccess r.expr f }
  GoStructAccess o f ->
    let r = go inLam st o
    in { st: r.st, expr: GoStructAccess r.expr f }
  GoRecordFieldAccess o f ->
    let r = go inLam st o
    in { st: r.st, expr: GoRecordFieldAccess r.expr f }
  GoRecordAccessStatic o sz i ->
    let r = go inLam st o
    in { st: r.st, expr: GoRecordAccessStatic r.expr sz i }
  GoBinOp op l r ->
    let
      rl = go inLam st l
      rr = go inLam rl.st r
    in { st: rr.st, expr: GoBinOp op rl.expr rr.expr }
  GoPrefixOp op e ->
    let r = go inLam st e
    in { st: r.st, expr: GoPrefixOp op r.expr }
  GoTypeAssertion e ty ->
    let r = go inLam st e
    in { st: r.st, expr: GoTypeAssertion r.expr ty }
  GoIndex e i ->
    let
      re = go inLam st e
      ri = go inLam re.st i
    in { st: ri.st, expr: GoIndex re.expr ri.expr }
  GoIIFE k v b ->
    let
      rv = go inLam st v
      rb = go inLam rv.st b
    in { st: rb.st, expr: GoIIFE k rv.expr rb.expr }
  GoLetRec bs b ->
    let
      rbs = rewritePairs go inLam st bs
      rb = go inLam rbs.st b
    in { st: rb.st, expr: GoLetRec rbs.xs rb.expr }
  _ ->
    { st, expr }
