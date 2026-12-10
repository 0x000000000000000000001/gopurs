module Gopurs.Intrinsics.StringOps.Fusion
  ( emitFromCharArrayMap
  , emitCountPrefix
  , fuseCountPrefixLet
  , fuseFromCharArrayMapLet
  , asciiCharPredWorker
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Char as Char
import Data.Foldable (foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), isJust)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as SCU
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, curriedTarget, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.CodegenState (FunctionInfo)
import Gopurs.Codegen.ExprAnalysis (unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident, Literal(..), ModuleName(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendOperator(..), BackendOperator1(..), BackendOperator2(..), BackendOperatorOrd(..), BackendSyntax(..), Level(..), Pair(..))

named :: String -> String -> TcoExpr -> Boolean
named modName name expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName) && target.name == name
  Nothing -> false

namedPrefix :: String -> String -> TcoExpr -> Boolean
namedPrefix modName base expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName)
    && (target.name == base || String.indexOf (Pattern (base <> "__")) target.name == Just 0)
  Nothing -> false

-- ---- Fuse Data.String.CodeUnits.fromCharArray (map f (toCharArray s)) ----

directStringToString :: ExprContext -> TcoExpr -> Maybe FunctionInfo
directStringToString context fnExpr = do
  target <- curriedTarget context.bound fnExpr
  let
    isLocal = map (\(ModuleName mn) -> String.replaceAll (Pattern ".") (Replacement "_") mn) target.mbMod == Just context.modNameStr
      || target.mbMod == Nothing
  info <- if isLocal then Map.lookup target.name context.moduleFunctions
    else do
      ModuleName mn <- target.mbMod
      Map.lookup (mn <> "." <> target.name) context.metadata.globalFunctions
  guard (info.arity == 1 && info.fArgs == [ TypeString ] && info.fRet == TypeString)
  pure info

extractFromCharArrayMap :: TcoExpr -> Maybe { fArg :: TcoExpr, sArg :: TcoExpr }
extractFromCharArrayMap expr = do
  let
    Tuple fn spine = collectGoSpine expr
    args = getGoSpineArgs spine
  guard (named "Data.String.CodeUnits" "fromCharArray" fn)
  mappedArg <- case args of
    [ m ] -> Just m
    _ -> Nothing
  let
    Tuple mapHead mapSpine = collectGoSpine mappedArg
    mapArgs = getGoSpineArgs mapSpine
  Tuple fArg charsArg <- case mapArgs of
    [ f, xs ] | named "Data.Functor" "arrayMap" mapHead || named "Data.Array" "mapImpl" mapHead ->
      Just (Tuple f xs)
    [ dict, f, xs ] | namedPrefix "Data.Functor" "map" mapHead && named "Data.Functor" "functorArray" dict ->
      Just (Tuple f xs)
    _ -> Nothing
  let
    Tuple toCharHead toCharSpine = collectGoSpine charsArg
  sArg <- case getGoSpineArgs toCharSpine of
    [ s ] | named "Data.String.CodeUnits" "toCharArray" toCharHead -> Just s
    _ -> Nothing
  pure { fArg, sArg }

emitFromCharArrayMap :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitFromCharArrayMap translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.String.CodeUnits" "fromCharArray" fn)
  mappedArg <- case args of
    [ m ] -> Just m
    _ -> Nothing
  let
    Tuple mapHead mapSpine = collectGoSpine mappedArg
    mapArgs = getGoSpineArgs mapSpine
  Tuple fArg charsArg <- case mapArgs of
    [ f, xs ] | named "Data.Functor" "arrayMap" mapHead || named "Data.Array" "mapImpl" mapHead ->
      Just (Tuple f xs)
    [ dict, f, xs ] | namedPrefix "Data.Functor" "map" mapHead && named "Data.Functor" "functorArray" dict ->
      Just (Tuple f xs)
    _ -> Nothing
  let
    Tuple toCharHead toCharSpine = collectGoSpine charsArg
  sArg <- case getGoSpineArgs toCharSpine of
    [ s ] | named "Data.String.CodeUnits" "toCharArray" toCharHead -> Just s
    _ -> Nothing
  let
    rs = translate (childContext context (Just String)) nextId sArg
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
    suffix = show rs.nextId
    cVar = "cuMap_c_" <> suffix
    c2Var = "cuMap_c2_" <> suffix
    has2Var = "cuMap_has2_" <> suffix
    szVar = "cuMap_sz_" <> suffix
    outVar = "cuMap_out_" <> suffix
    sbVar = "cuMap_sb_" <> suffix
    surrVar = "cuMap_surr_" <> suffix
    fVar = "cuMap_f_" <> suffix
    { preStmts, stepStmts, outExpr, finalNextId } = case directStringToString context fArg of
      Just info ->
        { preStmts: StmtEmpty
        , stepStmts: []
        , outExpr: GoCall (GoRef info.reference) [ GoVar cVar ]
        , finalNextId: rs.nextId + 1
        }
      Nothing -> case unwrapTcoExpr fArg of
        Abs params body | NEA.length params == 1 ->
          let
            Tuple ident lvl = NEA.head params
            bound' = Map.insert (localId ident lvl) { name: cVar, goType: TypeString } context.bound
            rBody = translate (childContext (context { bound = bound' }) (Just String)) (rs.nextId + 1) body
          in
            { preStmts: StmtEmpty
            , stepStmts: flattenStmts rBody.stmts
            , outExpr: coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType TypeString
            , finalNextId: rBody.nextId
            }
        _ ->
          let
            rF = translate (childContext context Nothing) (rs.nextId + 1) fArg
            fBox = boxGoExpr codegenStateRef modNameStr rF.expr rF.exprType
          in
            { preStmts: rF.stmts <> StmtLeaf (GoAssign fVar fBox)
            , stepStmts: []
            , outExpr: GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply")
                [ GoVar fVar, GoCall (GoSelector (GoVar "gopurs_runtime") "StrWithCodeUnits") [ GoVar cVar, GoInt 1 ] ]) "StrVal") []
            , finalNextId: rF.nextId
            }
    loopCall = GoCall (GoFuncBlock [ Tuple "_s" TypeString ]
      [ GoRaw { text: "var " <> sbVar <> " strings.Builder", imports: [ "strings" ] }
      , GoCall (GoSelector (GoVar sbVar) "Grow") [ GoCall (GoVar "len") [ GoVar "_s" ] ]
      , GoAssign surrVar (rawGo "false")
      , GoForRange "_i := 0; _i < len(_s);"
          [ rawGo ("var " <> cVar <> " string")
          , rawGo ("var " <> c2Var <> " string")
          , rawGo ("var " <> has2Var <> " bool")
          , GoIfElse (rawGo "_s[_i] < 0x80")
              [ GoMutate cVar (rawGo "_s[_i : _i+1]")
              , rawGo "_i++"
              ]
              [ rawGo ("var " <> szVar <> " int")
              , rawGo (cVar <> ", " <> c2Var <> ", " <> szVar <> ", " <> has2Var <> " = gopurs_runtime.DecodeCodeUnit(_s[_i:])")
              , rawGo ("_i += " <> szVar)
              ]
          , GoForRange ""
              ( stepStmts
                <> [ GoAssign outVar outExpr
                   , GoIfElse (rawGo ("len(" <> outVar <> ") == 1"))
                       [ GoCall (GoSelector (GoVar sbVar) "WriteByte") [ rawGo (outVar <> "[0]") ] ]
                       [ GoIfElse (rawGo ("len(" <> outVar <> ") >= 3 && !" <> surrVar <> " && gopurs_runtime.HasIsolatedSurrogateWTF8(" <> outVar <> ")"))
                           [ GoMutate surrVar (rawGo "true") ] []
                       , GoCall (GoSelector (GoVar sbVar) "WriteString") [ GoVar outVar ]
                       ]
                   , GoIfElse (rawGo ("!" <> has2Var)) [ rawGo "break" ] []
                   , GoMutate cVar (GoVar c2Var)
                   , GoMutate has2Var (rawGo "false")
                   ]
              )
          ]
      , GoIfElse (GoVar surrVar)
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "JoinCodeUnitSurrogates") [ GoCall (GoSelector (GoVar sbVar) "String") [] ]) ] []
      , GoReturn (GoCall (GoSelector (GoVar sbVar) "String") [])
      ] TypeString) [ sStr ]
  pure
    { stmts: rs.stmts <> preStmts
    , expr: loopCall
    , exprType: TypeString
    , nextId: finalNextId
    }

-- ---- Data.String.CodeUnits.countPrefix with native func(string) bool ----

directStringPred :: ExprContext -> TcoExpr -> Maybe FunctionInfo
directStringPred context predExpr = do
  target <- curriedTarget context.bound predExpr
  let
    isLocal = map (\(ModuleName mn) -> String.replaceAll (Pattern ".") (Replacement "_") mn) target.mbMod == Just context.modNameStr
      || target.mbMod == Nothing
  info <- if isLocal then Map.lookup target.name context.moduleFunctions
    else do
      ModuleName mn <- target.mbMod
      Map.lookup (mn <> "." <> target.name) context.metadata.globalFunctions
  guard (info.arity == 1 && info.fArgs == [ TypeString ] && info.fRet == TypeBool)
  pure info

emitCountPrefix :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitCountPrefix translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  guard (named "Data.String.CodeUnits" "countPrefix" fn)
  Tuple predArg sArg <- case args of
    [ p, s ] -> Just (Tuple p s)
    _ -> Nothing
  let
    rs = translate (childContext context (Just String)) nextId sArg
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
    -- Inline the ASCII fast-path loop at the call site so Go can inline the
    -- direct predicate and CharCode, eliminating indirect calls and slice allocs.
    inlineAsciiLoop extraDecls predExpr strExpr =
      GoCall (GoFuncBlock [ Tuple "_str" TypeString ]
        (extraDecls <>
        [ GoForRange "_i := 0; _i < len(_str); _i++"
            [ GoIfElse (rawGo "_str[_i] >= 0x80")
                [ GoReturn (GoBinOp "+" (rawGo "int64(_i)") (GoCall (GoSelector (GoVar "gopurs_runtime") "StringCountPrefixCU") [ predExpr, rawGo "_str[_i:]" ])) ] []
            , GoIfElse (GoPrefixOp "!" (GoCall predExpr [ rawGo "_str[_i : _i+1]" ]))
                [ GoReturn (rawGo "int64(_i)") ] []
            ]
        , GoReturn (rawGo "int64(len(_str))")
        ]) TypeInt64) [ strExpr ]
  case directStringPred context predArg of
    Just info ->
      pure
        { stmts: rs.stmts
        , expr: inlineAsciiLoop [] (GoRef info.reference) sStr
        , exprType: TypeInt64
        , nextId: rs.nextId
        }
    Nothing -> case unwrapTcoExpr predArg of
      Abs params body | NEA.length params == 1 ->
        let
          Tuple ident lvl = NEA.head params
          cVar = "cprefix_c_" <> show rs.nextId
          pVar = "cprefix_p_" <> show rs.nextId
          bound' = Map.insert (localId ident lvl) { name: cVar, goType: TypeString } context.bound
          resBody = translate (childContext (context { bound = bound' }) (Just Boolean)) (rs.nextId + 1) body
          predFn = GoFuncLit [ Tuple cVar TypeString ] (flattenStmts resBody.stmts)
            (coerceGoExpr codegenStateRef modNameStr resBody.expr resBody.exprType TypeBool) TypeBool
        in Just
          { stmts: rs.stmts
          , expr: inlineAsciiLoop [ GoAssign pVar predFn ] (GoVar pVar) sStr
          , exprType: TypeInt64
          , nextId: resBody.nextId
          }
      _ -> Nothing

-- ---- Fuse `let n = Data.String.CodeUnits.countPrefix p s in ... drop n s ...` ----

samePureTarget :: TcoExpr -> TcoExpr -> Boolean
samePureTarget a b = case unwrapTcoExpr a, unwrapTcoExpr b of
  Local _ l1, Local _ l2 -> l1 == l2
  Accessor e1 acc1, Accessor e2 acc2 -> acc1 == acc2 && samePureTarget e1 e2
  _, _ -> false

isDropOf :: Level -> TcoExpr -> TcoExpr -> Boolean
isDropOf nLvl sExpr expr =
  let Tuple h spine = collectGoSpine expr
      as = getGoSpineArgs spine
  in case as of
    [ nArg, sArg ] | named "Data.String.CodeUnits" "drop" h ->
      case unwrapTcoExpr nArg of
        Local _ l -> l == nLvl && samePureTarget sExpr sArg
        _ -> false
    _ -> false

hasDropOf :: Level -> TcoExpr -> TcoExpr -> Boolean
hasDropOf nLvl sExpr expr =
  if isDropOf nLvl sExpr expr then true
  else case expr of
    TcoExpr _ syntax -> foldl (\acc child -> acc || hasDropOf nLvl sExpr child) false syntax

replaceDropOf :: Level -> TcoExpr -> Level -> TcoExpr -> TcoExpr
replaceDropOf nLvl sExpr restLvl expr@(TcoExpr ann syntax) =
  if isDropOf nLvl sExpr expr then
    TcoExpr ann (Typed String (TcoExpr ann (Local Nothing restLvl)))
  else
    TcoExpr ann (map (replaceDropOf nLvl sExpr restLvl) syntax)

fuseCountPrefixLet :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
fuseCountPrefixLet translate context@{ codegenStateRef, modNameStr } nextId mbIdent nLvl binding body = do
  let Tuple fn spine = collectGoSpine binding
      args = getGoSpineArgs spine
  guard (named "Data.String.CodeUnits" "countPrefix" fn)
  Tuple predArg sArg <- case args of
    [ p, s ] -> Just (Tuple p s)
    _ -> Nothing
  guard (samePureTarget sArg sArg)
  guard (hasDropOf nLvl sArg body)
  info <- directStringPred context predArg
  let
    rs = translate (childContext context (Just String)) nextId sArg
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
    suffix = show rs.nextId
    nVar = "cpDrop_n_" <> suffix
    restVar = "cpDrop_rest_" <> suffix
    restLvl = Level (negate (rs.nextId + 100000))
    predRef = GoRef info.reference
    pairTy = TypeStructValue "Data.Tuple.Tuple" [ TypeInt64, TypeString ]
    scanCall = GoCall (GoFuncBlock [ Tuple "_str" TypeString ]
      [ GoForRange "_i := 0; _i < len(_str); _i++"
          [ GoIfElse (rawGo "_str[_i] >= 0x80")
              [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringCountPrefixAndDropCU") [ predRef, rawGo "_str[_i:]", rawGo "int64(_i)" ])
              ] []
          , GoIfElse (GoPrefixOp "!" (GoCall predRef [ rawGo "_str[_i : _i+1]" ]))
              [ GoReturn (GoStructValue "Data.Tuple.Tuple" [ TypeInt64, TypeString ] [ rawGo "int64(_i)", rawGo "_str[_i:]" ]) ] []
          ]
      , GoReturn (GoStructValue "Data.Tuple.Tuple" [ TypeInt64, TypeString ] [ rawGo "int64(len(_str))", GoString "" ])
      ] pairTy) [ sStr ]
    pairVar = "cpDrop_pair_" <> suffix
    body' = replaceDropOf nLvl sArg restLvl body
    newBound =
      Map.insert (localId mbIdent nLvl) { name: nVar, goType: TypeInt64 }
        (Map.insert (localId Nothing restLvl) { name: restVar, goType: TypeString } context.bound)
    rBody = translate (context { depth = context.depth + 1, bound = newBound }) (rs.nextId + 1) body'
    prelude =
      rs.stmts
      <> StmtLeaf (GoAssign pairVar scanCall)
      <> StmtLeaf (GoAssign nVar (GoSelector (GoVar pairVar) "V0"))
      <> StmtLeaf (GoMutate "_" (GoVar nVar))
      <> StmtLeaf (GoAssign restVar (GoSelector (GoVar pairVar) "V1"))
      <> StmtLeaf (GoMutate "_" (GoVar restVar))
  pure (rBody { stmts = prelude <> rBody.stmts })

-- ---- Deforest `let r = fromCharArray (map f (toCharArray s))` consumed by `foldl ... (toCharArray r)` and/or `length r` ----

type CharFoldCall =
  { accParam :: Tuple (Maybe Ident) Level
  , elemParam :: Tuple (Maybe Ident) Level
  , stepBody :: TcoExpr
  , initArg :: TcoExpr
  }

matchFoldlToCharArrayOf :: Level -> TcoExpr -> Maybe CharFoldCall
matchFoldlToCharArrayOf targetLvl expr = do
  let
    Tuple fn spine = collectGoSpine expr
    args = getGoSpineArgs spine
  { cbArg, initArg, arrArg } <- case unwrapTcoExpr fn, args of
    _, [ cb, seed, arr ] | named "Data.Foldable" "foldlArray" fn ->
      Just { cbArg: cb, initArg: seed, arrArg: arr }
    Accessor dict (GetProp "foldl"), [ cb, seed, arr ]
      | named "Data.Foldable" "foldableArray" dict ->
        Just { cbArg: cb, initArg: seed, arrArg: arr }
    _, [ dict, cb, seed, arr ]
      | namedPrefix "Data.Foldable" "foldl" fn && named "Data.Foldable" "foldableArray" dict ->
        Just { cbArg: cb, initArg: seed, arrArg: arr }
    _, _ -> Nothing
  let
    Tuple tcHead tcSpine = collectGoSpine arrArg
  case getGoSpineArgs tcSpine of
    [ rArg ] | named "Data.String.CodeUnits" "toCharArray" tcHead ->
      case unwrapTcoExpr rArg of
        Local _ l | l == targetLvl -> pure unit
        _ -> Nothing
    _ -> Nothing
  { accParam, elemParam, stepBody } <- case unwrapTcoExpr cbArg of
    Abs params b ->
      let grouped = collectCurriedAbs params b
      in case NEA.toArray grouped.args of
        [ a, e ] -> Just { accParam: a, elemParam: e, stepBody: grouped.body }
        _ -> Nothing
    UncurriedAbs [ a, e ] b -> Just { accParam: a, elemParam: e, stepBody: b }
    _ -> Nothing
  pure { accParam, elemParam, stepBody, initArg }

isCuLengthOf :: Level -> TcoExpr -> Boolean
isCuLengthOf targetLvl expr =
  let
    Tuple fn spine = collectGoSpine expr
    args = getGoSpineArgs spine
  in
    case args of
      [ arg ] | named "Data.String.CodeUnits" "length" fn ->
        case unwrapTcoExpr arg of
          Local _ l -> l == targetLvl
          _ -> false
      _ -> false

tcoUsesAnyLevel :: Set Level -> TcoExpr -> Boolean
tcoUsesAnyLevel lvls (TcoExpr _ syn) = case syn of
  Local _ l -> Set.member l lvls
  _ -> foldl (\acc child -> acc || tcoUsesAnyLevel lvls child) false syn

type CharMapFoldScan =
  { fold :: Maybe CharFoldCall
  , usesLength :: Boolean
  }

scanCharMapConsumers :: Level -> TcoExpr -> Maybe CharMapFoldScan
scanCharMapConsumers rLvl root = go true Set.empty { fold: Nothing, usesLength: false } root
  where
  go strict innerBound st expr@(TcoExpr _ syn) =
    case matchFoldlToCharArrayOf rLvl expr of
      Just fc ->
        if not strict || isJust st.fold then Nothing
        else
          let
            forbidden = Set.insert rLvl innerBound
            Tuple _ accLvl = fc.accParam
            Tuple _ elemLvl = fc.elemParam
            stepForbidden = Set.delete accLvl (Set.delete elemLvl forbidden)
          in
            if tcoUsesAnyLevel forbidden fc.initArg || tcoUsesAnyLevel stepForbidden fc.stepBody then Nothing
            else Just (st { fold = Just fc })
      Nothing ->
        if isCuLengthOf rLvl expr then
          Just (st { usesLength = true })
        else case syn of
          Local _ l | l == rLvl -> Nothing
          Typed _ inner -> go strict innerBound st inner
          EffectPure inner -> go strict innerBound st inner
          Let _ lvl rhs body -> do
            st1 <- go strict innerBound st rhs
            go strict (Set.insert lvl innerBound) st1 body
          LetRec lvl bindings body ->
            let
              inner' = Set.insert lvl innerBound
            in do
              st1 <- foldl (\m (Tuple _ rhs) -> m >>= \s -> go false inner' s rhs) (Just st) (NEA.toArray bindings)
              go strict inner' st1 body
          Abs params body ->
            let inner' = foldl (\s (Tuple _ l) -> Set.insert l s) innerBound (NEA.toArray params)
            in go false inner' st body
          UncurriedAbs params body ->
            let inner' = foldl (\s (Tuple _ l) -> Set.insert l s) innerBound params
            in go false inner' st body
          UncurriedEffectAbs params body ->
            let inner' = foldl (\s (Tuple _ l) -> Set.insert l s) innerBound params
            in go false inner' st body
          EffectBind _ lvl rhs body -> do
            st1 <- go strict innerBound st rhs
            go false (Set.insert lvl innerBound) st1 body
          EffectDefer inner -> go false innerBound st inner
          Branch branches def -> do
            st1 <- foldl (\m (Pair c b) -> m >>= \s -> go false innerBound s c >>= \s2 -> go false innerBound s2 b) (Just st) (NEA.toArray branches)
            go false innerBound st1 def
          PrimOp (Op2 OpBooleanAnd l r) -> do
            st1 <- go strict innerBound st l
            go false innerBound st1 r
          PrimOp (Op2 OpBooleanOr l r) -> do
            st1 <- go strict innerBound st l
            go false innerBound st1 r
          _ -> foldl (\m child -> m >>= \s -> go strict innerBound s child) (Just st) syn

replaceCharMapConsumers :: Level -> Level -> Maybe ExprType -> Level -> TcoExpr -> TcoExpr
replaceCharMapConsumers rLvl foldResLvl mbFoldExprTy cuLenLvl = go
  where
  go expr@(TcoExpr ann syn) =
    case matchFoldlToCharArrayOf rLvl expr of
      Just _ ->
        let base = TcoExpr ann (Local Nothing foldResLvl)
        in case mbFoldExprTy of
          Just ty -> TcoExpr ann (Typed ty base)
          Nothing -> base
      Nothing ->
        if isCuLengthOf rLvl expr then
          TcoExpr ann (Typed Int (TcoExpr ann (Local Nothing cuLenLvl)))
        else
          TcoExpr ann (map go syn)

fuseFromCharArrayMapLet :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
fuseFromCharArrayMapLet translate context@{ codegenStateRef, modNameStr } nextId _mbIdent rLvl binding body = do
  -- Never eagerly execute a loop outside an effect block if `body` is an Effect node.
  let
    bodyIsEffect = case unwrapTcoExpr body of
      EffectPure _ -> true
      EffectBind _ _ _ _ -> true
      EffectDefer _ -> true
      _ -> false
  guard (not bodyIsEffect || context.options.inEffectBlock)
  { fArg, sArg } <- extractFromCharArrayMap binding
  scan <- scanCharMapConsumers rLvl body
  fc <- scan.fold
  -- Translate source string and fold seed.
  let
    rs = translate (childContext context (Just String)) nextId sArg
    sStr = coerceGoExpr codegenStateRef modNameStr rs.expr rs.exprType TypeString
    initHint = case unwrapTcoExpr fc.initArg of
      Lit (LitInt _) -> Just TypeInt64
      Lit (LitNumber _) -> Just TypeFloat64
      Lit (LitBoolean _) -> Just TypeBool
      Lit (LitString _) -> Just TypeString
      _ -> Nothing
    seedExprTy = case initHint of
      Just TypeInt64 -> Just Int
      Just TypeFloat64 -> Just Number
      Just TypeBool -> Just Boolean
      Just TypeString -> Just String
      _ -> Nothing
    rInit = translate ((childContext context seedExprTy) { mbExpectedGoType = initHint }) rs.nextId fc.initArg
    accTy = case rInit.exprType of
      TypeInt64 -> TypeInt64
      TypeFloat64 -> TypeFloat64
      TypeBool -> TypeBool
      TypeString -> TypeString
      _ -> TypeValue
    initExpr = if accTy == TypeValue then boxGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType else rInit.expr
    accExprTy = case accTy of
      TypeInt64 -> Just Int
      TypeFloat64 -> Just Number
      TypeBool -> Just Boolean
      TypeString -> Just String
      _ -> Nothing
    suffix = show rInit.nextId
    sVar = "cuMapFold_s_" <> suffix
    cVar = "cuMapFold_c_" <> suffix
    c2Var = "cuMapFold_c2_" <> suffix
    has2Var = "cuMapFold_has2_" <> suffix
    szVar = "cuMapFold_sz_" <> suffix
    mcVar = "cuMapFold_mc_" <> suffix
    accVar = "cuMapFold_acc_" <> suffix
    snapVar = "cuMapFold_snap_" <> suffix
    lenVar = "cuMapFold_len_" <> suffix
    fVar = "cuMapFold_f_" <> suffix
    { fPreStmts, fStepStmts, mcExpr, nid1 } = case directStringToString context fArg of
      Just info ->
        { fPreStmts: StmtEmpty
        , fStepStmts: []
        , mcExpr: GoCall (GoRef info.reference) [ GoVar cVar ]
        , nid1: rInit.nextId + 1
        }
      Nothing -> case unwrapTcoExpr fArg of
        Abs params fBody | NEA.length params == 1 ->
          let
            Tuple ident lvl = NEA.head params
            bound' = Map.insert (localId ident lvl) { name: cVar, goType: TypeString } context.bound
            rFBody = translate (childContext (context { bound = bound' }) (Just String)) (rInit.nextId + 1) fBody
          in
            { fPreStmts: StmtEmpty
            , fStepStmts: flattenStmts rFBody.stmts
            , mcExpr: coerceGoExpr codegenStateRef modNameStr rFBody.expr rFBody.exprType TypeString
            , nid1: rFBody.nextId
            }
        _ ->
          let
            rF = translate (childContext context Nothing) (rInit.nextId + 1) fArg
            fBox = boxGoExpr codegenStateRef modNameStr rF.expr rF.exprType
          in
            { fPreStmts: rF.stmts <> StmtLeaf (GoAssign fVar fBox)
            , fStepStmts: []
            , mcExpr: GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply")
                [ GoVar fVar, GoCall (GoSelector (GoVar "gopurs_runtime") "StrWithCodeUnits") [ GoVar cVar, GoInt 1 ] ]) "StrVal") []
            , nid1: rF.nextId
            }
    Tuple accIdent accLvl = fc.accParam
    Tuple elemIdent elemLvl = fc.elemParam
    stepBound =
      Map.insert (localId accIdent accLvl) { name: snapVar, goType: accTy }
        (Map.insert (localId elemIdent elemLvl) { name: mcVar, goType: TypeString } context.bound)
    stepCtx = (childContext (context { bound = stepBound }) accExprTy)
      { mbExpectedGoType = if accTy == TypeValue then Nothing else Just accTy }
    rStep = translate stepCtx nid1 fc.stepBody
    nextAccExpr = if accTy == TypeValue then
      boxGoExpr codegenStateRef modNameStr rStep.expr rStep.exprType
    else
      coerceGoExpr codegenStateRef modNameStr rStep.expr rStep.exprType accTy
    innerBody =
      fStepStmts
        <> [ GoAssign mcVar mcExpr
           , GoAssign snapVar (GoVar accVar)
           , GoMutate "_" (GoVar snapVar)
           , GoMutate "_" (GoVar mcVar)
           ]
        <> flattenStmts rStep.stmts
        <> [ GoMutate accVar nextAccExpr ]
        <> (if scan.usesLength then [ rawGo (lenVar <> "++") ] else [])
        <> [ GoIfElse (rawGo ("!" <> has2Var)) [ rawGo "break" ] []
           , GoMutate cVar (GoVar c2Var)
           , GoMutate has2Var (rawGo "false")
           ]
    loopStmt = GoForRange ("_i := 0; _i < len(" <> sVar <> ");")
      [ rawGo ("var " <> cVar <> " string")
      , rawGo ("var " <> c2Var <> " string")
      , rawGo ("var " <> has2Var <> " bool")
      , GoIfElse (rawGo (sVar <> "[_i] < 0x80"))
          [ GoMutate cVar (rawGo (sVar <> "[_i : _i+1]"))
          , rawGo "_i++"
          ]
          [ rawGo ("var " <> szVar <> " int")
          , rawGo (cVar <> ", " <> c2Var <> ", " <> szVar <> ", " <> has2Var <> " = gopurs_runtime.DecodeCodeUnit(" <> sVar <> "[_i:])")
          , rawGo ("_i += " <> szVar)
          ]
      , GoForRange "" innerBody
      ]
    foldResLvl = Level (negate (rStep.nextId + 200000))
    cuLenLvl = Level (negate (rStep.nextId + 300000))
    body' = replaceCharMapConsumers rLvl foldResLvl accExprTy cuLenLvl body
    newBound =
      Map.insert (localId Nothing foldResLvl) { name: accVar, goType: accTy }
        (if scan.usesLength then Map.insert (localId Nothing cuLenLvl) { name: lenVar, goType: TypeInt64 } context.bound else context.bound)
    rBody = translate (context { depth = context.depth + 1, bound = newBound }) (rStep.nextId + 1) body'
    prelude =
      rs.stmts
        <> rInit.stmts
        <> fPreStmts
        <> StmtLeaf (GoAssign sVar sStr)
        <> StmtLeaf (GoAssign accVar initExpr)
        <> (if scan.usesLength then StmtLeaf (GoAssign lenVar (GoCall (GoVar "int64") [ GoInt 0 ])) else StmtEmpty)
        <> StmtLeaf loopStmt
  pure (rBody { stmts = prelude <> rBody.stmts })

-- ---- Compile-time 128-bit ASCII bitmask worker for total Char -> Boolean ----

asciiCharPredWorker :: Array (Tuple String GoType) -> GoType -> TcoExpr -> Maybe ExprResult
asciiCharPredWorker params resultType val = do
  paramName <- case params of
    [ Tuple name TypeString ] | resultType == TypeBool -> Just name
    _ -> Nothing
  Tuple paramLvl body <- case unwrapTcoExpr val of
    Abs absParams b | NEA.length absParams == 1 ->
      let Tuple _ lvl = NEA.head absParams
      in Just (Tuple lvl b)
    _ -> Nothing
  bits <- traverse (\code -> evalBool paramLvl code Map.empty body) (Array.range 0 128)
  bit0 <- Array.index bits 0
  nonAscii <- Array.index bits 128
  let
    lutBytes =
      foldl (\acc idx ->
        let
          isTrue = idx < 128 && Array.index bits idx == Just true
        in acc <> if isTrue then "\\x01" else "\\x00")
        ""
        (Array.range 0 255)
    lutExpr = "\"" <> lutBytes <> "\""
    stmts =
      StmtLeaf (GoIfElse (rawGo ("len(" <> paramName <> ") == 1 && " <> paramName <> "[0] < 0x80"))
        [ GoReturn (rawGo (lutExpr <> "[" <> paramName <> "[0]] != 0"))
        ] [])
      <> StmtLeaf (GoIfElse (rawGo ("len(" <> paramName <> ") == 0"))
        [ GoReturn (rawGo (if bit0 then "true" else "false")) ] [])
  pure
    { stmts
    , expr: rawGo (if nonAscii then "true" else "false")
    , exprType: TypeBool
    , nextId: 0
    }
  where
  isParam paramLvl expr = case unwrapTcoExpr expr of
    Local _ lvl -> lvl == paramLvl
    _ -> false
  evalInt paramLvl curCode env expr = case unwrapTcoExpr expr of
    Lit (LitInt n) | n >= 0 && n <= 127 -> Just n
    Local _ lvl -> Map.lookup lvl env
    _ ->
      let Tuple fn spine = collectGoSpine expr
          args = getGoSpineArgs spine
      in case args of
        [ arg ]
          | isParam paramLvl arg
          && (named "Data.Enum" "toCharCode" fn || named "Data.Char" "toCharCode" fn) ->
            Just curCode
        [ dict, arg ]
          | isParam paramLvl arg
          && namedPrefix "Data.Enum" "fromEnum" fn
          && named "Data.Enum" "enumChar" dict ->
            Just curCode
        _ -> Nothing
  evalCharCode paramLvl curCode expr = case unwrapTcoExpr expr of
    Lit (LitChar ch) ->
      let code = Char.toCharCode ch
      in if code >= 0 && code <= 127 then Just code else Nothing
    Lit (LitString s) | SCU.length s == 1 -> do
      ch <- SCU.charAt 0 s
      let code = Char.toCharCode ch
      guard (code >= 0 && code <= 127)
      pure code
    Local _ lvl | lvl == paramLvl -> Just curCode
    _ -> Nothing
  applyOrd op a b = case op of
    OpEq -> a == b
    OpNotEq -> a /= b
    OpLt -> a < b
    OpLte -> a <= b
    OpGt -> a > b
    OpGte -> a >= b
  evalBool paramLvl curCode env expr = case unwrapTcoExpr expr of
    Lit (LitBoolean b) -> Just b
    PrimOp (Op1 OpBooleanNot a) -> not <$> evalBool paramLvl curCode env a
    PrimOp (Op2 OpBooleanAnd a b) -> (&&) <$> evalBool paramLvl curCode env a <*> evalBool paramLvl curCode env b
    PrimOp (Op2 OpBooleanOr a b) -> (||) <$> evalBool paramLvl curCode env a <*> evalBool paramLvl curCode env b
    PrimOp (Op2 (OpIntOrd op) a b) -> applyOrd op <$> evalInt paramLvl curCode env a <*> evalInt paramLvl curCode env b
    PrimOp (Op2 (OpCharOrd op) a b) -> applyOrd op <$> evalCharCode paramLvl curCode a <*> evalCharCode paramLvl curCode b
    PrimOp (Op2 (OpStringOrd op) a b) -> applyOrd op <$> evalCharCode paramLvl curCode a <*> evalCharCode paramLvl curCode b
    Let _ lvl rhs body -> do
      v <- evalInt paramLvl curCode env rhs
      evalBool paramLvl curCode (Map.insert lvl v env) body
    Branch branches def ->
      evalBranches paramLvl curCode env (NEA.toArray branches) def
    _ -> Nothing
  evalBranches paramLvl curCode env branches def = case Array.uncons branches of
    Nothing -> evalBool paramLvl curCode env def
    Just { head: Pair cond res, tail } -> do
      c <- evalBool paramLvl curCode env cond
      if c then evalBool paramLvl curCode env res
      else evalBranches paramLvl curCode env tail def
