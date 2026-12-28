module Gopurs.Intrinsics.ListOps.Foldl
  ( named
  , namedPrefix
  , consPtrType
  , listInputSpec
  , extractListFilter
  , fuseLetZipReverse
  , emitListFoldl
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), constructorNames, goTypeToStr, rawGo, structPointer)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoTypes (goTypeOf)
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.ExprAnalysis (getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), ModuleName(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendSyntax(..), Level(..))
import PureScript.Backend.Optimizer.Syntax as Syn

type ListFilterMatch =
  { predP :: Tuple (Maybe Ident) Level
  , predBody :: TcoExpr
  , innerXs :: TcoExpr
  }

type ListMapMatch =
  { mapP :: Tuple (Maybe Ident) Level
  , mapBody :: TcoExpr
  , innerXs :: TcoExpr
  }

type ListZipWithMatch =
  { aP :: Tuple (Maybe Ident) Level
  , bP :: Tuple (Maybe Ident) Level
  , zipBody :: TcoExpr
  , xsA :: TcoExpr
  , xsB :: TcoExpr
  }

type FoldlSetup =
  { accP :: Tuple (Maybe Ident) Level
  , elemP :: Tuple (Maybe Ident) Level
  , body :: TcoExpr
  , rInit :: ExprResult
  , accGoTy :: GoType
  , initExpr :: GoExpr
  }

named :: String -> String -> TcoExpr -> Boolean
named modName name expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName) && target.name == name
  Nothing -> false

namedPrefix :: String -> String -> TcoExpr -> Boolean
namedPrefix modName base expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName)
    && (target.name == base || String.indexOf (Pattern (base <> "__")) target.name == Just 0)
  Nothing -> false

consPtrType :: GoType -> GoType
consPtrType elemTy =
  let c = constructorNames "Data_List_Types" "Cons"
  in structPointer { baseStructName: c.baseStructName, fullName: "Data.List.Types.List", structName: c.structName, symbol: c.symbol } [ elemTy ]

-- Extract element GoType of a List expression from its GoType (preferring native
-- `*Cons[T]` to avoid any Rebox!) or its TAST type.
listInputSpec
  :: ExprContext
  -> String
  -> ExprResult
  -> { initStmt :: GoExpr, headVar :: String, elemGoTy :: GoType }
listInputSpec { codegenStateRef, modNameStr } varName res = case res.exprType of
  TypeStructPointer ptr | ptr.structName == "Constructor_Data_List_Types_Cons", [ elemTy ] <- ptr.typeArgs ->
    { initStmt: GoAssign varName res.expr, headVar: varName, elemGoTy: elemTy }
  _ ->
    let
      valConsPtr = consPtrType TypeValue
      coerced = coerceGoExpr codegenStateRef modNameStr res.expr res.exprType valConsPtr
    in
      { initStmt: GoAssign varName coerced, headVar: varName, elemGoTy: TypeValue }

extractListFilter :: TcoExpr -> Maybe ListFilterMatch
extractListFilter expr = case collectGoSpine expr of
  Tuple fn spine
    | namedPrefix "Data.List" "filter" fn
    , [ predArg, innerXs ] <- getGoSpineArgs spine
    , Abs params body <- unwrapTcoExpr predArg
    , NEA.length params == 1 ->
        Just { predP: NEA.head params, predBody: body, innerXs }
  _ -> Nothing

extractListMap :: TcoExpr -> Maybe ListMapMatch
extractListMap expr = case collectGoSpine expr of
  Tuple fn spine ->
    let args = getGoSpineArgs spine
    in case unwrapTcoExpr fn, args of
      _, [ f, innerXs ]
        | namedPrefix "Data.List.Types" "listMap" fn
        , Abs params body <- unwrapTcoExpr f
        , NEA.length params == 1 ->
            Just { mapP: NEA.head params, mapBody: body, innerXs }
      Accessor dict (GetProp "map"), [ f, innerXs ]
        | named "Data.List.Types" "functorList" dict
        , Abs params body <- unwrapTcoExpr f
        , NEA.length params == 1 ->
            Just { mapP: NEA.head params, mapBody: body, innerXs }
      _, [ dict, f, innerXs ]
        | namedPrefix "Data.Functor" "map" fn && named "Data.List.Types" "functorList" dict
        , Abs params body <- unwrapTcoExpr f
        , NEA.length params == 1 ->
            Just { mapP: NEA.head params, mapBody: body, innerXs }
      _, _ -> Nothing

extractListZipWith :: TcoExpr -> Maybe ListZipWithMatch
extractListZipWith expr = case collectGoSpine expr of
  Tuple fn spine
    | namedPrefix "Data.List" "zipWith" fn
    , [ f, xsA, xsB ] <- getGoSpineArgs spine
    , Abs params body <- unwrapTcoExpr f ->
        let grouped = collectCurriedAbs params body
        in case NEA.toArray grouped.args of
          [ aP, bP ] -> Just { aP, bP, zipBody: grouped.body, xsA, xsB }
          _ -> Nothing
  _ -> Nothing

extractListReverse :: TcoExpr -> Maybe TcoExpr
extractListReverse expr = case collectGoSpine expr of
  Tuple fn spine
    | namedPrefix "Data.List" "reverse" fn
    , [ inner ] <- getGoSpineArgs spine -> Just inner
  _ -> Nothing

sameLocalExpr :: TcoExpr -> TcoExpr -> Boolean
sameLocalExpr a b = case unwrapTcoExpr a, unwrapTcoExpr b of
  Local _ l1, Local _ l2 -> l1 == l2
  _, _ -> false

extractListFoldlCall
  :: TcoExpr
  -> Maybe
      { accP :: Tuple (Maybe Ident) Level
      , elemP :: Tuple (Maybe Ident) Level
      , body :: TcoExpr
      , initArg :: TcoExpr
      , xsArg :: TcoExpr
      }
extractListFoldlCall expr =
  let
    Tuple fn spine = collectGoSpine expr
    args = getGoSpineArgs spine
  in do
    { stepArg, initArg, xsArg } <- case unwrapTcoExpr fn, args of
      Accessor dict (GetProp "foldl"), [ step, init, xs ]
        | named "Data.List.Types" "foldableList" dict -> Just { stepArg: step, initArg: init, xsArg: xs }
      _, [ dict, step, init, xs ]
        | namedPrefix "Data.Foldable" "foldl" fn && named "Data.List.Types" "foldableList" dict ->
          Just { stepArg: step, initArg: init, xsArg: xs }
      _, _ -> Nothing
    { accP, elemP, body } <- case unwrapTcoExpr stepArg of
      Abs params b ->
        let grouped = collectCurriedAbs params b
        in case NEA.toArray grouped.args of
          [ a, e ] -> Just { accP: a, elemP: e, body: grouped.body }
          _ -> Nothing
      _ -> Nothing
    pure { accP, elemP, body, initArg, xsArg }

-- Fuse `let mapped = map g (filter p xs) [or map/filter] in foldl f z (zipWith h mapped (reverse mapped))`
-- into a single flat Go slice pass with ZERO intermediate Cons allocations for
-- either `mapped` or `reverse mapped`.
fuseLetZipReverse :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
fuseLetZipReverse translate context@{ codegenStateRef, modNameStr } nextId _mbIdent lvl binding body = do
  guard (not (Set.member "*" context.metadata.sharedRecords))
  let
    Tuple isEffectPure targetBody = case unwrapTcoExpr body of
      EffectPure inner -> Tuple true inner
      _ -> Tuple false body
  foldCall <- extractListFoldlCall targetBody
  zw <- extractListZipWith foldCall.xsArg
  innerRev <- extractListReverse zw.xsB
  guard (isTargetLocal zw.xsA && isTargetLocal innerRev)
  guard (not (usesLevel lvl foldCall.initArg || usesLevel lvl zw.zipBody || usesLevel lvl foldCall.body))
  -- Recognize producer: map g (filter p xs), map g xs, or filter p xs.
  producer <- case extractListMap binding of
    Just mp -> case extractListFilter mp.innerXs of
      Just flt -> Just { mbPred: Just { p: flt.predP, body: flt.predBody }, mbMap: Just { p: mp.mapP, body: mp.mapBody }, srcXs: flt.innerXs }
      Nothing -> Just { mbPred: Nothing, mbMap: Just { p: mp.mapP, body: mp.mapBody }, srcXs: mp.innerXs }
    Nothing -> case extractListFilter binding of
      Just flt -> Just { mbPred: Just { p: flt.predP, body: flt.predBody }, mbMap: Nothing, srcXs: flt.innerXs }
      Nothing -> Nothing
  let
    rSrc = translate (childContext context Nothing) nextId producer.srcXs
    accExprTy = getExprType targetBody
    accGoFromExpr = foldAccType (goTypeOf context.metadata modNameStr accExprTy)
    initHint = case accGoFromExpr of
      TypeValue -> context.mbExpectedGoType
      t -> Just t
    rInit = translate ((childContext context (if accExprTy == Any then Nothing else Just accExprTy)) { mbExpectedGoType = initHint }) rSrc.nextId foldCall.initArg
    accGoTy = case accGoFromExpr of
      TypeValue -> case foldAccType rInit.exprType of
        TypeValue -> case context.mbExpectedGoType of
          Just expTy -> foldAccType expTy
          Nothing -> TypeValue
        t -> t
      t -> t
    initExpr = coerceGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType accGoTy
    suffix = show rInit.nextId
    prefix = "listFuseZipRev_" <> suffix
    curVar = prefix <> "_cur"
    inVar = prefix <> "_x"
    bufArrVar = prefix <> "_arr"
    bufVar = prefix <> "_buf"
    vaVar = prefix <> "_va"
    vbVar = prefix <> "_vb"
    accVar = prefix <> "_acc"
    snapVar = prefix <> "_snap"
    elemVar = prefix <> "_v"
    srcSpec = listInputSpec context curVar rSrc
    -- Translate optional filter predicate and optional map body over srcSpec.elemGoTy.
    Tuple predInfo nid1 = case producer.mbPred of
      Just { p: Tuple pId pLvl, body: pBody } ->
        let
          pCtx = (childContext context (Just Boolean))
            { bound = Map.insert (localId pId pLvl) { name: inVar, goType: srcSpec.elemGoTy } context.bound
            , mbExpectedGoType = Just TypeBool
            }
          rP = translate pCtx (rInit.nextId + 1) pBody
          cond = coerceGoExpr codegenStateRef modNameStr rP.expr rP.exprType TypeBool
        in Tuple (Just { stmts: flattenStmts rP.stmts, cond }) rP.nextId
      Nothing -> Tuple Nothing (rInit.nextId + 1)
    Tuple mapInfo nid2 = case producer.mbMap of
      Just { p: Tuple mId mLvl, body: mBody } ->
        let
          mCtx = (childContext context Nothing)
            { bound = Map.insert (localId mId mLvl) { name: inVar, goType: srcSpec.elemGoTy } context.bound }
          rM = translate mCtx nid1 mBody
        in Tuple { stmts: flattenStmts rM.stmts, expr: rM.expr, elemTy: rM.exprType } rM.nextId
      Nothing -> Tuple { stmts: [], expr: GoVar inVar, elemTy: srcSpec.elemGoTy } nid1
    bufElemTy = mapInfo.elemTy
    appendItemStmts = mapInfo.stmts <> [ GoMutate bufVar (GoCall (GoVar "append") [ GoVar bufVar, mapInfo.expr ]) ]
    collectBody = case predInfo of
      Just pi ->
        [ GoAssign inVar (GoSelector (GoVar curVar) "V0")
        , GoMutate "_" (GoVar inVar)
        ] <> pi.stmts <> [ GoIfElse pi.cond appendItemStmts [] ]
      Nothing ->
        [ GoAssign inVar (GoSelector (GoVar curVar) "V0")
        , GoMutate "_" (GoVar inVar)
        ] <> appendItemStmts
    Tuple zaId zaLvl = zw.aP
    Tuple zbId zbLvl = zw.bP
    zipCtx = (childContext context Nothing)
      { bound = Map.insert (localId zbId zbLvl) { name: vbVar, goType: bufElemTy }
          (Map.insert (localId zaId zaLvl) { name: vaVar, goType: bufElemTy } context.bound)
      }
    rZip = translate zipCtx nid2 zw.zipBody
    Tuple aId aLvl = foldCall.accP
    Tuple eId eLvl = foldCall.elemP
    bodyCtx = (childContext context (if accGoTy == TypeInt64 then Just Int else Nothing))
      { bound = Map.insert (localId eId eLvl) { name: elemVar, goType: rZip.exprType }
          (Map.insert (localId aId aLvl) { name: snapVar, goType: accGoTy } context.bound)
      , mbExpectedGoType = if accGoTy == TypeValue then Nothing else Just accGoTy
      }
    rBody = translate bodyCtx rZip.nextId foldCall.body
    nxtAcc = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accGoTy
    iVar = prefix <> "_i"
    nVar = prefix <> "_n"
    loopStmts =
      [ srcSpec.initStmt
      , rawGo ("var " <> bufArrVar <> " [16]" <> goTypeToStr bufElemTy)
      , GoAssign bufVar (rawGo (bufArrVar <> "[:0]"))
      , GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1") collectBody
      , GoAssign nVar (GoCall (GoVar "len") [ GoVar bufVar ])
      , GoAssign accVar initExpr
      , GoForRange (iVar <> " := 0; " <> iVar <> " < " <> nVar <> "; " <> iVar <> "++")
          ([ GoAssign snapVar (GoVar accVar)
           , GoMutate "_" (GoVar snapVar)
           , GoAssign vaVar (rawGo (bufVar <> "[" <> iVar <> "]"))
           , GoAssign vbVar (rawGo (bufVar <> "[" <> nVar <> "-1-" <> iVar <> "]"))
           , GoMutate "_" (GoVar vaVar)
           , GoMutate "_" (GoVar vbVar)
           ] <> flattenStmts rZip.stmts
             <> [ GoAssign elemVar rZip.expr, GoMutate "_" (GoVar elemVar) ]
             <> flattenStmts rBody.stmts
             <> [ GoMutate accVar nxtAcc ])
      ]
    foldExpr = GoCall (GoFuncLit [] loopStmts (GoVar accVar) accGoTy) []
  if isEffectPure && not context.options.inEffectBlock then
    let
      boxedRes = boxGoExpr codegenStateRef modNameStr foldExpr accGoTy
      thunk = GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
        [ GoFuncBlock [ Tuple "_" TypeValue ] [ GoReturn boxedRes ] TypeValue ]
    in
      pure { stmts: rSrc.stmts <> rInit.stmts, expr: thunk, exprType: TypeValue, nextId: rBody.nextId }
  else
    pure { stmts: rSrc.stmts <> rInit.stmts, expr: foldExpr, exprType: accGoTy, nextId: rBody.nextId }
  where
  isTargetLocal e = case unwrapTcoExpr e of
    Local _ l -> l == lvl
    _ -> false

  usesLevel targetLvl (TcoExpr _ syn) = case syn of
    Local _ l -> l == targetLvl
    _ -> Syn.anySyntaxChild (usesLevel targetLvl) syn

foldAccType :: GoType -> GoType
foldAccType = case _ of
  TypeInt64 -> TypeInt64
  TypeFloat64 -> TypeFloat64
  TypeString -> TypeString
  TypeBool -> TypeBool
  TypeUint32 -> TypeUint32
  t@(TypeStructPointer _) -> t
  t@(TypeRecord _) -> t
  t@(TypeNamed _) -> t
  t@(TypeNativeArray _) -> t
  t@(TypeStructValue _ _) -> t
  _ -> TypeValue

-- ---- Data.Foldable.foldl foldableList (unboxed + fused over zipWith/map/filter/reverse) ----

emitListFoldl :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitListFoldl translate context@{ codegenStateRef, modNameStr } nextId expression fn args = do
  { stepArg, initArg, xsArg } <- case unwrapTcoExpr fn, args of
    Accessor dict (GetProp "foldl"), [ step, init, xs ]
      | named "Data.List.Types" "foldableList" dict -> Just { stepArg: step, initArg: init, xsArg: xs }
    _, [ dict, step, init, xs ]
      | namedPrefix "Data.Foldable" "foldl" fn && named "Data.List.Types" "foldableList" dict ->
        Just { stepArg: step, initArg: init, xsArg: xs }
    _, _ -> Nothing
  let
    TcoExpr exprAn _ = expression
    accExprTy = getExprType expression
    accGoFromExpr = foldAccType (goTypeOf context.metadata modNameStr accExprTy)
    initHint = case accGoFromExpr of
      TypeValue -> context.mbExpectedGoType
      t -> Just t
    inlineStep = case unwrapTcoExpr stepArg of
      Abs params b ->
        let grouped = collectCurriedAbs params b
        in case NEA.toArray grouped.args of
          [ a, e ] -> Just { accP: a, elemP: e, body: grouped.body }
          _ -> Nothing
      _ -> Nothing
    { stepPreStmts, stepBound, accP, elemP, body, initNextId } = case inlineStep of
      Just st ->
        { stepPreStmts: StmtEmpty
        , stepBound: context.bound
        , accP: st.accP
        , elemP: st.elemP
        , body: st.body
        , initNextId: nextId
        }
      Nothing ->
        let
          aIdent = Just (Ident ("__listFold_a_" <> show nextId))
          eIdent = Just (Ident ("__listFold_e_" <> show nextId))
          aLvl = Level (-100000 - nextId * 3)
          eLvl = Level (-100001 - nextId * 3)
          aExpr = TcoExpr exprAn (Local aIdent aLvl)
          eExpr = TcoExpr exprAn (Local eIdent eLvl)
          isDirectRef expr = case unwrapTcoExpr expr of
            Local _ _ -> true
            Var _ -> true
            App innerFn innerArgs ->
              isDirectRef innerFn && Array.all isPureAtom (NEA.toArray innerArgs)
            _ -> false
          isPureAtom expr = case unwrapTcoExpr expr of
            Local _ _ -> true
            Var _ -> true
            Lit _ -> true
            _ -> false
        in
          if isDirectRef stepArg then
            { stepPreStmts: StmtEmpty
            , stepBound: context.bound
            , accP: Tuple aIdent aLvl
            , elemP: Tuple eIdent eLvl
            , body: TcoExpr exprAn (App stepArg (NEA.cons' aExpr [ eExpr ]))
            , initNextId: nextId + 1
            }
          else
            let
              rStep = translate (childContext context Nothing) (nextId + 1) stepArg
              stepVar = "listFold_step_" <> show rStep.nextId
              sIdent = Just (Ident stepVar)
              sLvl = Level (-100002 - nextId * 3)
              sExpr = TcoExpr exprAn (Local sIdent sLvl)
            in
              { stepPreStmts: rStep.stmts <> StmtLeaf (GoAssign stepVar rStep.expr) <> StmtLeaf (GoMutate "_" (GoVar stepVar))
              , stepBound: Map.insert (localId sIdent sLvl) { name: stepVar, goType: rStep.exprType } context.bound
              , accP: Tuple aIdent aLvl
              , elemP: Tuple eIdent eLvl
              , body: TcoExpr exprAn (App sExpr (NEA.cons' aExpr [ eExpr ]))
              , initNextId: rStep.nextId + 1
              }
    ctx' = context { bound = stepBound }
    rInit0 = translate ((childContext ctx' (if accExprTy == Any then Nothing else Just accExprTy)) { mbExpectedGoType = initHint }) initNextId initArg
    rInit = rInit0 { stmts = stepPreStmts <> rInit0.stmts }
    accGoTy = case accGoFromExpr of
      TypeValue -> case foldAccType rInit.exprType of
        TypeValue -> case context.mbExpectedGoType of
          Just expTy -> foldAccType expTy
          Nothing -> TypeValue
        t -> t
      t -> t
    initExpr = coerceGoExpr codegenStateRef modNameStr rInit.expr rInit.exprType accGoTy
    setup = { accP, elemP, body, rInit, accGoTy, initExpr }
  case extractListZipWith xsArg of
    Just zw -> case extractListReverse zw.xsB of
      Just innerB | sameLocalExpr zw.xsA innerB ->
        Just (emitFoldlZipReverse translate ctx' setup zw)
      _ ->
        Just (emitFoldlZip translate ctx' setup zw)
    Nothing -> case extractListReverse xsArg of
      Just innerXs ->
        Just (emitFoldlReverse translate ctx' setup innerXs)
      Nothing -> case extractListMap xsArg of
        Just mp -> case extractListFilter mp.innerXs of
          Just flt ->
            Just (emitFoldlFilterMap translate ctx' setup flt mp)
          Nothing ->
            Just (emitFoldlMap translate ctx' setup mp)
        Nothing -> case extractListFilter xsArg of
          Just flt ->
            Just (emitFoldlFilter translate ctx' setup flt)
          Nothing ->
            Just (emitFoldlDirect translate ctx' setup xsArg)

emitFoldlZipReverse :: TranslateExpr -> ExprContext -> FoldlSetup -> ListZipWithMatch -> ExprResult
emitFoldlZipReverse translate context@{ codegenStateRef, modNameStr } setup zw =
  let
    Tuple aId aLvl = setup.accP
    Tuple eId eLvl = setup.elemP
    accGoTy = setup.accGoTy
    rA = translate (childContext context Nothing) setup.rInit.nextId zw.xsA
    suffix = show rA.nextId
    prefix = "listFoldZipRev_" <> suffix
    curA = prefix <> "_cur"
    bufArrVar = prefix <> "_arr"
    bufVar = prefix <> "_buf"
    iVar = prefix <> "_i"
    nVar = prefix <> "_n"
    va = prefix <> "_va"
    vb = prefix <> "_vb"
    accVar = prefix <> "_acc"
    snapVar = prefix <> "_snap"
    elemVar = prefix <> "_v"
    specA = listInputSpec context curA rA
    Tuple zaId zaLvl = zw.aP
    Tuple zbId zbLvl = zw.bP
    zipCtx = (childContext context Nothing)
      { bound = Map.insert (localId zbId zbLvl) { name: vb, goType: specA.elemGoTy }
          (Map.insert (localId zaId zaLvl) { name: va, goType: specA.elemGoTy } context.bound)
      }
    rZip = translate zipCtx (rA.nextId + 1) zw.zipBody
    bodyCtx = (childContext context (if accGoTy == TypeInt64 then Just Int else Nothing))
      { bound = Map.insert (localId eId eLvl) { name: elemVar, goType: rZip.exprType }
          (Map.insert (localId aId aLvl) { name: snapVar, goType: accGoTy } context.bound)
      , mbExpectedGoType = if accGoTy == TypeValue then Nothing else Just accGoTy
      }
    rBody = translate bodyCtx rZip.nextId setup.body
    nxtAcc = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accGoTy
    loopStmts =
      [ specA.initStmt
      , rawGo ("var " <> bufArrVar <> " [16]" <> goTypeToStr specA.elemGoTy)
      , GoAssign bufVar (rawGo (bufArrVar <> "[:0]"))
      , GoForRange ("; " <> curA <> " != nil; " <> curA <> " = " <> curA <> ".V1")
          [ GoMutate bufVar (GoCall (GoVar "append") [ GoVar bufVar, GoSelector (GoVar curA) "V0" ]) ]
      , GoAssign nVar (GoCall (GoVar "len") [ GoVar bufVar ])
      , GoAssign accVar setup.initExpr
      , GoForRange (iVar <> " := 0; " <> iVar <> " < " <> nVar <> "; " <> iVar <> "++")
          ([ GoAssign snapVar (GoVar accVar)
           , GoMutate "_" (GoVar snapVar)
           , GoAssign va (rawGo (bufVar <> "[" <> iVar <> "]"))
           , GoAssign vb (rawGo (bufVar <> "[" <> nVar <> "-1-" <> iVar <> "]"))
           , GoMutate "_" (GoVar va)
           , GoMutate "_" (GoVar vb)
           ] <> flattenStmts rZip.stmts
             <> [ GoAssign elemVar rZip.expr, GoMutate "_" (GoVar elemVar) ]
             <> flattenStmts rBody.stmts
             <> [ GoMutate accVar nxtAcc ])
      ]
  in
    { stmts: setup.rInit.stmts <> rA.stmts
    , expr: GoCall (GoFuncLit [] loopStmts (GoVar accVar) accGoTy) []
    , exprType: accGoTy
    , nextId: rBody.nextId
    }

emitFoldlZip :: TranslateExpr -> ExprContext -> FoldlSetup -> ListZipWithMatch -> ExprResult
emitFoldlZip translate context@{ codegenStateRef, modNameStr } setup zw =
  let
    Tuple aId aLvl = setup.accP
    Tuple eId eLvl = setup.elemP
    accGoTy = setup.accGoTy
    rA = translate (childContext context Nothing) setup.rInit.nextId zw.xsA
    rB = translate (childContext context Nothing) rA.nextId zw.xsB
    suffix = show rB.nextId
    prefix = "listFoldZip_" <> suffix
    curA = prefix <> "_a"
    curB = prefix <> "_b"
    va = prefix <> "_va"
    vb = prefix <> "_vb"
    accVar = prefix <> "_acc"
    snapVar = prefix <> "_snap"
    elemVar = prefix <> "_v"
    specA = listInputSpec context curA rA
    specB = listInputSpec context curB rB
    Tuple zaId zaLvl = zw.aP
    Tuple zbId zbLvl = zw.bP
    zipCtx = (childContext context Nothing)
      { bound = Map.insert (localId zbId zbLvl) { name: vb, goType: specB.elemGoTy }
          (Map.insert (localId zaId zaLvl) { name: va, goType: specA.elemGoTy } context.bound)
      }
    rZip = translate zipCtx (rB.nextId + 1) zw.zipBody
    bodyCtx = (childContext context (if accGoTy == TypeInt64 then Just Int else Nothing))
      { bound = Map.insert (localId eId eLvl) { name: elemVar, goType: rZip.exprType }
          (Map.insert (localId aId aLvl) { name: snapVar, goType: accGoTy } context.bound)
      , mbExpectedGoType = if accGoTy == TypeValue then Nothing else Just accGoTy
      }
    rBody = translate bodyCtx rZip.nextId setup.body
    nxtAcc = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accGoTy
    loopStmts =
      [ specA.initStmt
      , specB.initStmt
      , GoAssign accVar setup.initExpr
      , GoForRange ("; " <> curA <> " != nil && " <> curB <> " != nil; " <> curA <> ", " <> curB <> " = " <> curA <> ".V1, " <> curB <> ".V1")
          ([ GoAssign snapVar (GoVar accVar)
           , GoMutate "_" (GoVar snapVar)
           , GoAssign va (GoSelector (GoVar curA) "V0")
           , GoAssign vb (GoSelector (GoVar curB) "V0")
           , GoMutate "_" (GoVar va)
           , GoMutate "_" (GoVar vb)
           ] <> flattenStmts rZip.stmts
             <> [ GoAssign elemVar rZip.expr, GoMutate "_" (GoVar elemVar) ]
             <> flattenStmts rBody.stmts
             <> [ GoMutate accVar nxtAcc ])
      ]
  in
    { stmts: setup.rInit.stmts <> rA.stmts <> rB.stmts
    , expr: GoCall (GoFuncLit [] loopStmts (GoVar accVar) accGoTy) []
    , exprType: accGoTy
    , nextId: rBody.nextId
    }

emitFoldlReverse :: TranslateExpr -> ExprContext -> FoldlSetup -> TcoExpr -> ExprResult
emitFoldlReverse translate context@{ codegenStateRef, modNameStr } setup innerXs =
  let
    Tuple aId aLvl = setup.accP
    Tuple eId eLvl = setup.elemP
    accGoTy = setup.accGoTy
    rXs = translate (childContext context Nothing) setup.rInit.nextId innerXs
    suffix = show rXs.nextId
    prefix = "listFoldRev_" <> suffix
    curVar = prefix <> "_cur"
    bufArrVar = prefix <> "_arr"
    bufVar = prefix <> "_buf"
    iVar = prefix <> "_i"
    accVar = prefix <> "_acc"
    snapVar = prefix <> "_snap"
    elemVar = prefix <> "_v"
    inSpec = listInputSpec context curVar rXs
    bodyCtx = (childContext context (if accGoTy == TypeInt64 then Just Int else Nothing))
      { bound = Map.insert (localId eId eLvl) { name: elemVar, goType: inSpec.elemGoTy }
          (Map.insert (localId aId aLvl) { name: snapVar, goType: accGoTy } context.bound)
      , mbExpectedGoType = if accGoTy == TypeValue then Nothing else Just accGoTy
      }
    rBody = translate bodyCtx (rXs.nextId + 1) setup.body
    nxtAcc = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accGoTy
    loopStmts =
      [ inSpec.initStmt
      , rawGo ("var " <> bufArrVar <> " [16]" <> goTypeToStr inSpec.elemGoTy)
      , GoAssign bufVar (rawGo (bufArrVar <> "[:0]"))
      , GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1")
          [ GoMutate bufVar (GoCall (GoVar "append") [ GoVar bufVar, GoSelector (GoVar curVar) "V0" ]) ]
      , GoAssign accVar setup.initExpr
      , GoForRange (iVar <> " := len(" <> bufVar <> ") - 1; " <> iVar <> " >= 0; " <> iVar <> "--")
          ([ GoAssign snapVar (GoVar accVar)
           , GoMutate "_" (GoVar snapVar)
           , GoAssign elemVar (rawGo (bufVar <> "[" <> iVar <> "]"))
           , GoMutate "_" (GoVar elemVar)
           ] <> flattenStmts rBody.stmts
             <> [ GoMutate accVar nxtAcc ])
      ]
  in
    { stmts: setup.rInit.stmts <> rXs.stmts
    , expr: GoCall (GoFuncLit [] loopStmts (GoVar accVar) accGoTy) []
    , exprType: accGoTy
    , nextId: rBody.nextId
    }

emitFoldlFilterMap :: TranslateExpr -> ExprContext -> FoldlSetup -> ListFilterMatch -> ListMapMatch -> ExprResult
emitFoldlFilterMap translate context@{ codegenStateRef, modNameStr } setup flt mp =
  let
    Tuple aId aLvl = setup.accP
    Tuple eId eLvl = setup.elemP
    accGoTy = setup.accGoTy
    rXs = translate (childContext context Nothing) setup.rInit.nextId flt.innerXs
    suffix = show rXs.nextId
    prefix = "listFoldFiltMap_" <> suffix
    curVar = prefix <> "_cur"
    inVar = prefix <> "_x"
    accVar = prefix <> "_acc"
    snapVar = prefix <> "_snap"
    elemVar = prefix <> "_v"
    inSpec = listInputSpec context curVar rXs
    Tuple pId pLvl = flt.predP
    predCtx = (childContext context (Just Boolean))
      { bound = Map.insert (localId pId pLvl) { name: inVar, goType: inSpec.elemGoTy } context.bound
      , mbExpectedGoType = Just TypeBool
      }
    rPred = translate predCtx (rXs.nextId + 1) flt.predBody
    condExpr = coerceGoExpr codegenStateRef modNameStr rPred.expr rPred.exprType TypeBool
    Tuple mId mLvl = mp.mapP
    mapCtx = (childContext context Nothing)
      { bound = Map.insert (localId mId mLvl) { name: inVar, goType: inSpec.elemGoTy } context.bound }
    rMap = translate mapCtx rPred.nextId mp.mapBody
    bodyCtx = (childContext context (if accGoTy == TypeInt64 then Just Int else Nothing))
      { bound = Map.insert (localId eId eLvl) { name: elemVar, goType: rMap.exprType }
          (Map.insert (localId aId aLvl) { name: snapVar, goType: accGoTy } context.bound)
      , mbExpectedGoType = if accGoTy == TypeValue then Nothing else Just accGoTy
      }
    rBody = translate bodyCtx rMap.nextId setup.body
    nxtAcc = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accGoTy
    loopStmts =
      [ inSpec.initStmt
      , GoAssign accVar setup.initExpr
      , GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1")
          ([ GoAssign inVar (GoSelector (GoVar curVar) "V0")
           , GoMutate "_" (GoVar inVar)
           ] <> flattenStmts rPred.stmts
             <> [ GoIfElse condExpr
                    (flattenStmts rMap.stmts
                      <> [ GoAssign elemVar rMap.expr
                         , GoMutate "_" (GoVar elemVar)
                         , GoAssign snapVar (GoVar accVar)
                         , GoMutate "_" (GoVar snapVar)
                         ]
                      <> flattenStmts rBody.stmts
                      <> [ GoMutate accVar nxtAcc ])
                    []
                ])
      ]
  in
    { stmts: setup.rInit.stmts <> rXs.stmts
    , expr: GoCall (GoFuncLit [] loopStmts (GoVar accVar) accGoTy) []
    , exprType: accGoTy
    , nextId: rBody.nextId
    }

emitFoldlMap :: TranslateExpr -> ExprContext -> FoldlSetup -> ListMapMatch -> ExprResult
emitFoldlMap translate context@{ codegenStateRef, modNameStr } setup mp =
  let
    Tuple aId aLvl = setup.accP
    Tuple eId eLvl = setup.elemP
    accGoTy = setup.accGoTy
    rXs = translate (childContext context Nothing) setup.rInit.nextId mp.innerXs
    suffix = show rXs.nextId
    prefix = "listFoldMap_" <> suffix
    curVar = prefix <> "_cur"
    inVar = prefix <> "_x"
    accVar = prefix <> "_acc"
    snapVar = prefix <> "_snap"
    elemVar = prefix <> "_v"
    inSpec = listInputSpec context curVar rXs
    Tuple mId mLvl = mp.mapP
    mapCtx = (childContext context Nothing)
      { bound = Map.insert (localId mId mLvl) { name: inVar, goType: inSpec.elemGoTy } context.bound }
    rMap = translate mapCtx (rXs.nextId + 1) mp.mapBody
    bodyCtx = (childContext context (if accGoTy == TypeInt64 then Just Int else Nothing))
      { bound = Map.insert (localId eId eLvl) { name: elemVar, goType: rMap.exprType }
          (Map.insert (localId aId aLvl) { name: snapVar, goType: accGoTy } context.bound)
      , mbExpectedGoType = if accGoTy == TypeValue then Nothing else Just accGoTy
      }
    rBody = translate bodyCtx rMap.nextId setup.body
    nxtAcc = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accGoTy
    loopStmts =
      [ inSpec.initStmt
      , GoAssign accVar setup.initExpr
      , GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1")
          ([ GoAssign snapVar (GoVar accVar)
           , GoMutate "_" (GoVar snapVar)
           , GoAssign inVar (GoSelector (GoVar curVar) "V0")
           , GoMutate "_" (GoVar inVar)
           ] <> flattenStmts rMap.stmts
             <> [ GoAssign elemVar rMap.expr, GoMutate "_" (GoVar elemVar) ]
             <> flattenStmts rBody.stmts
             <> [ GoMutate accVar nxtAcc ])
      ]
  in
    { stmts: setup.rInit.stmts <> rXs.stmts
    , expr: GoCall (GoFuncLit [] loopStmts (GoVar accVar) accGoTy) []
    , exprType: accGoTy
    , nextId: rBody.nextId
    }

emitFoldlFilter :: TranslateExpr -> ExprContext -> FoldlSetup -> ListFilterMatch -> ExprResult
emitFoldlFilter translate context@{ codegenStateRef, modNameStr } setup flt =
  let
    Tuple aId aLvl = setup.accP
    Tuple eId eLvl = setup.elemP
    accGoTy = setup.accGoTy
    rXs = translate (childContext context Nothing) setup.rInit.nextId flt.innerXs
    suffix = show rXs.nextId
    prefix = "listFoldFilt_" <> suffix
    curVar = prefix <> "_cur"
    accVar = prefix <> "_acc"
    snapVar = prefix <> "_snap"
    elemVar = prefix <> "_v"
    inSpec = listInputSpec context curVar rXs
    Tuple pId pLvl = flt.predP
    predCtx = (childContext context (Just Boolean))
      { bound = Map.insert (localId pId pLvl) { name: elemVar, goType: inSpec.elemGoTy } context.bound
      , mbExpectedGoType = Just TypeBool
      }
    rPred = translate predCtx (rXs.nextId + 1) flt.predBody
    condExpr = coerceGoExpr codegenStateRef modNameStr rPred.expr rPred.exprType TypeBool
    bodyCtx = (childContext context (if accGoTy == TypeInt64 then Just Int else Nothing))
      { bound = Map.insert (localId eId eLvl) { name: elemVar, goType: inSpec.elemGoTy }
          (Map.insert (localId aId aLvl) { name: snapVar, goType: accGoTy } context.bound)
      , mbExpectedGoType = if accGoTy == TypeValue then Nothing else Just accGoTy
      }
    rBody = translate bodyCtx rPred.nextId setup.body
    nxtAcc = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accGoTy
    loopStmts =
      [ inSpec.initStmt
      , GoAssign accVar setup.initExpr
      , GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1")
          ([ GoAssign elemVar (GoSelector (GoVar curVar) "V0")
           , GoMutate "_" (GoVar elemVar)
           ] <> flattenStmts rPred.stmts
             <> [ GoIfElse condExpr
                    ([ GoAssign snapVar (GoVar accVar), GoMutate "_" (GoVar snapVar) ]
                      <> flattenStmts rBody.stmts
                      <> [ GoMutate accVar nxtAcc ])
                    []
                ])
      ]
  in
    { stmts: setup.rInit.stmts <> rXs.stmts
    , expr: GoCall (GoFuncLit [] loopStmts (GoVar accVar) accGoTy) []
    , exprType: accGoTy
    , nextId: rBody.nextId
    }

emitFoldlDirect :: TranslateExpr -> ExprContext -> FoldlSetup -> TcoExpr -> ExprResult
emitFoldlDirect translate context@{ codegenStateRef, modNameStr } setup xsArg =
  let
    Tuple aId aLvl = setup.accP
    Tuple eId eLvl = setup.elemP
    accGoTy = setup.accGoTy
    rXs = translate (childContext context Nothing) setup.rInit.nextId xsArg
    suffix = show rXs.nextId
    prefix = "listFold_" <> suffix
    curVar = prefix <> "_cur"
    accVar = prefix <> "_acc"
    snapVar = prefix <> "_snap"
    elemVar = prefix <> "_v"
    inSpec = listInputSpec context curVar rXs
    bodyCtx = (childContext context (if accGoTy == TypeInt64 then Just Int else Nothing))
      { bound = Map.insert (localId eId eLvl) { name: elemVar, goType: inSpec.elemGoTy }
          (Map.insert (localId aId aLvl) { name: snapVar, goType: accGoTy } context.bound)
      , mbExpectedGoType = if accGoTy == TypeValue then Nothing else Just accGoTy
      }
    rBody = translate bodyCtx (rXs.nextId + 1) setup.body
    nxtAcc = coerceGoExpr codegenStateRef modNameStr rBody.expr rBody.exprType accGoTy
    loopStmts =
      [ inSpec.initStmt
      , GoAssign accVar setup.initExpr
      , GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1")
          ([ GoAssign snapVar (GoVar accVar)
           , GoMutate "_" (GoVar snapVar)
           , GoAssign elemVar (GoSelector (GoVar curVar) "V0")
           , GoMutate "_" (GoVar elemVar)
           ] <> flattenStmts rBody.stmts
             <> [ GoMutate accVar nxtAcc ])
      ]
  in
    { stmts: setup.rInit.stmts <> rXs.stmts
    , expr: GoCall (GoFuncLit [] loopStmts (GoVar accVar) accGoTy) []
    , exprType: accGoTy
    , nextId: rBody.nextId
    }
