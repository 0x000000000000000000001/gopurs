module Gopurs.Intrinsics.ArrayIntrinsics.Common
  ( ArrayIntrinsic(..)
  , canUnboxCurriedFold
  , emitCurriedFold
  , freshenBranchLabels
  , fuseAppendOnlyIIFE
  , isIntArrayFold
  , isNullaryPointerAdtSeed
  , isWholePointerAdt
  , loopNames
  , recordUnboxerFor
  , scalarArrayElement
  , scalarGoTypeOf
  , typedRecordArrayElement
  , typedRecordGoTypeOf
  , unwrapTcoExprExpr
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Gopurs.Metadata.AdtMetadata (PointerAdtPaths)
import Gopurs.Intrinsics.ArrayIntrinsics.Callback as Callback
import Gopurs.Codegen.CallArguments (Arguments, applyBoxed)
import Gopurs.Codegen.CallArguments as CallArguments
import Gopurs.Codegen.ExprAnalysis (extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), StructPointer, rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, canBoxTypedRecord, registerRecordUnboxer)
import Gopurs.Ast.GoTypes (goTypeOf)
import Gopurs.Ast.Walk (isSimpleIdent, mapGoExprChildren)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..))
import PureScript.Backend.Optimizer.Syntax as Syn

data ArrayIntrinsic = MapArray | MapWithIndexArray | FoldlArray | FoldrArray | FilterArray | BindArray | ZipWithArray | AnyArray | AllArray
derive instance Eq ArrayIntrinsic
loopNames :: ArrayIntrinsic -> Int -> { arrValName :: String, arrGoName :: String, resGoName :: String, iName :: String, vName :: String }
loopNames intrinsic depth =
  let
    name = case intrinsic of
      MapArray -> "arrayMap"
      MapWithIndexArray -> "mapWithIndex"
      FoldlArray -> "foldlArray"
      FoldrArray -> "foldrArray"
      FilterArray -> "filterImpl"
      BindArray -> "arrayBind"
      ZipWithArray -> "zipWith"
      AnyArray -> "arrayAny"
      AllArray -> "arrayAll"
    iifeName = name <> show depth
  in
    { arrValName: "arr_val_" <> iifeName, arrGoName: "arr_go_" <> iifeName
    , resGoName: "res_go_" <> iifeName, iName: "i_" <> iifeName, vName: "v_" <> iifeName
    }
emitCurriedFold :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> ExprResult
emitCurriedFold translate context@{ codegenStateRef, modNameStr } nextId fn args =
  let
    translateArgument index argumentId arg =
      let
        result = translate (childContext context Nothing) argumentId arg
        boxed = boxGoExpr codegenStateRef modNameStr result.expr result.exprType
        -- Inspect the fresh-array marker before capture hides it behind a
        -- variable. Its existing ownership proof and normalization stay intact.
        expr = if index == 2 && isIntArrayFold fn args then
          normalizeFreshIntArrayRoundtrip (show result.nextId) boxed
        else boxed
      in result { expr = expr, exprType = TypeValue }
    captured = CallArguments.capture { prefix: "arrayIntrinsic_arg_", markUsed: false }
      translateArgument nextId (Array.take 3 args)
    loop = curriedFold context captured
    remaining = Array.drop 3 args
  in
    if Array.null remaining then
      { stmts: captured.stmts, expr: loop, exprType: TypeValue, nextId: captured.nextId }
    else
      let
        resultName = "arrayIntrinsic_result_" <> show captured.nextId
        capturedRemaining = CallArguments.capture { prefix: "arrayIntrinsic_extra_", markUsed: false }
          (\_ argumentId arg ->
            let result = translate (childContext context Nothing) argumentId arg
            in result { expr = boxGoExpr codegenStateRef modNameStr result.expr result.exprType, exprType = TypeValue })
          (captured.nextId + 1) remaining
      in
        { stmts: captured.stmts <> StmtLeaf (GoAssign resultName loop) <> capturedRemaining.stmts
        , expr: applyBoxed (GoVar resultName) capturedRemaining.exprs
        , exprType: TypeValue
        , nextId: capturedRemaining.nextId
        }
-- The general curried fold keeps its boxed accumulator and its existing
-- fresh-filter normalization. Map/filter use the shared native emitter above.
curriedFold :: ExprContext -> Arguments -> GoExpr
curriedFold { depth } accArgs =
  let
    { arrValName, arrGoName, resGoName, vName } = loopNames FoldlArray depth
    fExpr = fromMaybe (rawGo "nil") (Array.index accArgs.exprs 0)
    initExpr = fromMaybe (rawGo "nil") (Array.index accArgs.exprs 1)
    arrExpr = fromMaybe (rawGo "nil") (Array.index accArgs.exprs 2)
    loopBody = GoMutate resGoName (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2") [ fExpr, GoVar resGoName, GoVar vName ])
    iifeBody = GoBlock
      [ GoAssign resGoName initExpr
      , GoAssign arrGoName (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoVar arrValName ])
      , GoForRange ("_, " <> vName <> " := range " <> arrGoName) [ loopBody ]
      , GoReturn (GoVar resGoName)
      ]
  in GoIIFE arrValName arrExpr iifeBody
canUnboxCurriedFold :: ExprContext -> Array TcoExpr -> Boolean
canUnboxCurriedFold context args = case args of
  [ cb, seed, arr ] ->
    let
      isLambda = case unwrapTcoExpr cb of
        Abs _ _ -> true
        _ -> false
      hasDirectWorker = case Callback.worker context 2 cb of
        Just info -> case info.fArgs of
          [ accTy, _ ] -> accTy == info.fRet && accTy /= TypeValue
          _ -> false
        Nothing -> false
      scalarSeed = (case unwrapTcoExpr seed of
        Lit (LitInt _) -> true
        Lit (LitNumber _) -> true
        Lit (LitBoolean _) -> true
        Lit (LitString _) -> true
        Lit (LitRecord _) -> true
        Lit (LitArray _) -> true
        _ -> false) || scalarGoTypeOf context (getExprType seed) /= Nothing || case getExprType seed of
          Array _ -> true
          _ -> false
      scalarArr = scalarArrayElement context arr /= Nothing
      nativeRecordArr = case getExprType arr of
        Array element -> case goTypeOf context.metadata context.modNameStr element of
          TypeRecord _ -> true
          TypeStructPointer _ -> true
          _ -> false
        _ -> false
    in hasDirectWorker || (isLambda && (scalarSeed || scalarArr || nativeRecordArr))
  _ -> false
unwrapTcoExprExpr :: TcoExpr -> TcoExpr
unwrapTcoExprExpr expr@(TcoExpr _ syntax) = case syntax of
  Typed _ inner -> unwrapTcoExprExpr inner
  _ -> expr
scalarGoTypeOf :: ExprContext -> ExprType -> Maybe GoType
scalarGoTypeOf { metadata, modNameStr } element =
  let scalar = goTypeOf metadata modNameStr element
  in case scalar of
    TypeInt64 -> Just scalar
    TypeFloat64 -> Just scalar
    TypeFloat32 -> Just scalar
    TypeString -> Just scalar
    TypeBool -> Just scalar
    _ -> Nothing
-- Scalar views are read-only: remove only an explicit Int-array copy and
-- normalize each selected element when producing the fresh result buffer.
scalarArrayElement :: ExprContext -> TcoExpr -> Maybe GoType
scalarArrayElement context expression = case getExprType expression of
  Array element -> scalarGoTypeOf context element
  _ -> Nothing
recordUnboxerFor :: ExprContext -> Array (Tuple String GoType) -> Maybe GoExpr
recordUnboxerFor { codegenStateRef, modNameStr } fields =
  if canBoxTypedRecord fields then Just (registerRecordUnboxer codegenStateRef modNameStr fields)
  else Nothing
typedRecordGoTypeOf :: ExprContext -> ExprType -> Maybe GoType
typedRecordGoTypeOf { metadata, modNameStr } element =
  case goTypeOf metadata modNameStr element of
    ty@(TypeRecord fields) | canBoxTypedRecord fields -> Just ty
    _ -> Nothing
typedRecordArrayElement :: ExprContext -> TcoExpr -> Maybe GoType
typedRecordArrayElement context expression = case getExprType expression of
  Array element -> typedRecordGoTypeOf context element
  _ -> Nothing
-- Require the resolved intrinsic, concrete scalar callback, and a fresh
-- filter array source that actually needs normalizeFreshIntArrayRoundtrip.
-- Other Array Int folds safely use the unboxed emitInlineFoldLambda path.
isIntArrayFold :: TcoExpr -> Array TcoExpr -> Boolean
isIntArrayFold fn args = case unwrapTcoExpr fn, args of
  Var (Qualified (Just (ModuleName "Data.Foldable")) (Ident "foldlArray")), [ callback, seed, arr ] ->
    case extractFuncType callback, unwrapTcoExpr seed of
      Just { fArgs: [ Int, Int ], fRet: Int }, Lit (LitInt _) -> isFilterSource arr
      _, _ -> false
  _, _ -> false
  where
  isFilterSource e = case unwrapTcoExpr e of
    App f _ -> isFilterTarget f
    UncurriedApp f _ -> isFilterTarget f
    _ -> false
  isFilterTarget f = case unwrapTcoExpr f of
    Var (Qualified (Just (ModuleName "Data.Array")) (Ident n)) -> n == "filter" || n == "filterImpl"
    Syn.TypeApp inner _ -> isFilterTarget inner
    _ -> false
normalizeFreshIntArrayRoundtrip :: String -> GoExpr -> GoExpr
normalizeFreshIntArrayRoundtrip suffix expr = case expr of
  GoBoxIntArray (GoUnboxIntArray (GoCall (GoSelector (GoVar "gopurs_runtime") "Array") [ GoFreshFilterArray filtered ])) ->
    let
      sourceName = "source_int_array_" <> suffix
      itemsName = "items_int_array_" <> suffix
      indexName = "i_int_array_" <> suffix
      valueName = "v_int_array_" <> suffix
      source = GoCall (GoSelector (GoVar "gopurs_runtime") "Array") [ filtered ]
      -- The source runs once, before these IIFE-local names enter scope. The
      -- filter's make/append owns this buffer; do not search through variables,
      -- calls or storage for a marker. Normalize every Value before the fold
      -- to preserve IntVal/tag/pointer semantics of the two original copies.
      body = GoBlock
        [ GoAssign itemsName (GoCall (rawGo "(*[]gopurs_runtime.Value)") [ GoSelector (GoVar sourceName) "UnsafePtr" ])
        , GoForRange (indexName <> ", " <> valueName <> " := range *" <> itemsName)
            [ GoMutate ("(*" <> itemsName <> ")[" <> indexName <> "]")
                (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoSelector (GoVar valueName) "IntVal" ])
            ]
        , GoReturn (GoVar sourceName)
        ]
    in
      GoIIFE sourceName source body
  _ -> expr
lookupPointerAdtInfo :: PointerAdtPaths -> String -> Maybe { ctorName :: String, arity :: Int, sharedPairs :: Array (Array ExprType) }
lookupPointerAdtInfo ptrPaths fullName = case Map.lookup fullName ptrPaths of
  Just info -> Just info
  Nothing -> Map.lookup (fullName <> "$Dict") ptrPaths
isWholePointerAdt :: PointerAdtPaths -> StructPointer -> Boolean
isWholePointerAdt ptrPaths ptr = case lookupPointerAdtInfo ptrPaths ptr.fullName of
  Just info ->
    String.stripSuffix (Pattern ("_" <> info.ctorName)) ptr.structName /= Nothing
      || ptr.structName == ("Constructor_" <> info.ctorName)
  Nothing -> false
isNullaryPointerAdtSeed
  :: PointerAdtPaths
  -> Map.Map String { vars :: Array String, fields :: Array ExprType }
  -> String
  -> StructPointer
  -> TcoExpr
  -> Boolean
isNullaryPointerAdtSeed ptrPaths ctorTypes modNameStr ptr seedExpr = case lookupPointerAdtInfo ptrPaths ptr.fullName of
  Just info -> case unwrapTcoExpr seedExpr of
    CtorSaturated _ _ _ (Ident ctorName) [] -> ctorName /= info.ctorName
    Var (Qualified mbMod (Ident ctorName)) | ctorName /= info.ctorName ->
      let
        modKey = case mbMod of
          Just (ModuleName m) -> String.replaceAll (Pattern ".") (Replacement "_") m
          Nothing -> modNameStr
      in case Map.lookup (modKey <> "." <> ctorName) ctorTypes of
        Just ctorInfo -> Array.null ctorInfo.fields
        Nothing -> false
    _ -> false
  Nothing -> false

fuseAppendOnlyIIFE :: String -> GoType -> GoExpr -> Maybe (Array GoExpr)
fuseAppendOnlyIIFE resVar elemTy = case _ of
  GoCall (GoFuncLit [] stmts (GoVar retVar) (TypeNativeArray ty)) []
    | ty == elemTy
    , retVar /= resVar ->
        splitAtInit retVar stmts >>= \{ before, after } ->
          if Array.any (mentionsVar retVar) before then Nothing
          else map (\rewritten -> before <> rewritten) (rewriteStmts retVar resVar after)
  _ -> Nothing
  where
  isEmptySliceInit :: GoExpr -> Boolean
  isEmptySliceInit = case _ of
    GoCall (GoVar "make") [ _, GoInt 0, _ ] -> true
    GoCall (GoVar "make") [ _, GoInt 0 ] -> true
    GoRaw r -> String.contains (Pattern "{}") r.text
    _ -> false

  splitAtInit :: String -> Array GoExpr -> Maybe { before :: Array GoExpr, after :: Array GoExpr }
  splitAtInit target ss = go 0
    where
    go i = case Array.index ss i of
      Nothing -> Nothing
      Just (GoAssign v rhs) | v == target && isEmptySliceInit rhs ->
        Just { before: Array.take i ss, after: Array.drop (i + 1) ss }
      Just _ -> go (i + 1)

  mentionsVar :: String -> GoExpr -> Boolean
  mentionsVar target = go
    where
    many xs = Array.any go xs
    go = case _ of
      GoVar v -> v == target
      GoRaw r -> String.contains (Pattern target) r.text
      GoCall fn args -> go fn || many args
      GoTypeApply fn _ -> go fn
      GoSelector o _ -> go o
      GoBlock ss -> many ss
      GoReturn e -> go e
      GoAssign v e -> v == target || go e
      GoMutate l r -> String.contains (Pattern target) l || go r
      GoIfElse c y n -> go c || many y || many n
      GoFor _ ss -> many ss
      GoForRange h ss -> String.contains (Pattern target) h || many ss
      GoFuncBlock _ ss _ -> many ss
      GoFuncLit _ ss e _ -> many ss || go e
      GoRecordDict _ ps -> Array.any (\(Tuple _ e) -> go e) ps
      GoRecordUpdateDict o ps -> go o || Array.any (\(Tuple _ e) -> go e) ps
      GoRecordUpdateNative _ o ps -> go o || Array.any (\(Tuple _ e) -> go e) ps
      GoRecordUpdateStatic o _ us fb -> go o || Array.any (\(Tuple _ e) -> go e) us || Array.any (\(Tuple _ e) -> go e) fb
      GoRecordAccess o _ -> go o
      GoStructAccess o _ -> go o
      GoRecordFieldAccess o _ -> go o
      GoRecordAccessStatic o _ _ -> go o
      GoConstructor _ _ _ args -> many args
      GoConstructorDict _ args -> many args
      GoConstructorAccess o _ _ _ _ -> go o
      GoBranch arms def -> Array.any (\(Tuple c t) -> go c || go t) arms || go def
      GoBinOp _ l r -> go l || go r
      GoPrefixOp _ e -> go e
      GoTypeAssertion e _ -> go e
      GoIndex e i -> go e || go i
      GoBoxStructPointer _ e -> go e
      GoBoxIntArray e -> go e
      GoUnboxIntArray e -> go e
      GoFreshFilterArray e -> go e
      GoStructValue _ _ args -> many args
      GoIIFE v e b -> v == target || go e || go b
      GoLetRec bs b -> Array.any (\(Tuple _ e) -> go e) bs || go b
      _ -> false

  isLazyReserve :: String -> GoExpr -> Boolean
  isLazyReserve fromVar = case _ of
    GoIfElse (GoBinOp "==" (GoCall (GoVar "len") [ GoVar v ]) (GoInt 0))
      [ GoMutate lhs (GoCall (GoVar "make") [ _, GoInt 0, capExpr ]) ]
      []
      | v == fromVar && lhs == fromVar && not (mentionsVar fromVar capExpr) -> true
    _ -> false

  rewriteStmts :: String -> String -> Array GoExpr -> Maybe (Array GoExpr)
  rewriteStmts fromVar toVar = Array.foldM
    (\acc s ->
      if isLazyReserve fromVar s then Just acc
      else map (Array.snoc acc) (rewriteStmt fromVar toVar s))
    []

  rewriteStmt :: String -> String -> GoExpr -> Maybe GoExpr
  rewriteStmt fromVar toVar = case _ of
    GoMutate lhs (GoCall (GoVar "append") [ GoVar v, elem ])
      | lhs == fromVar && v == fromVar && not (mentionsVar fromVar elem) ->
          Just (GoMutate toVar (GoCall (GoVar "append") [ GoVar toVar, elem ]))
    GoBlock ss -> map GoBlock (rewriteStmts fromVar toVar ss)
    GoIfElse cond yes no
      | not (mentionsVar fromVar cond) -> do
          yes' <- rewriteStmts fromVar toVar yes
          no' <- rewriteStmts fromVar toVar no
          Just (GoIfElse cond yes' no')
    GoFor lbl ss -> map (GoFor lbl) (rewriteStmts fromVar toVar ss)
    GoForRange h ss
      | not (String.contains (Pattern fromVar) h) ->
          map (GoForRange h) (rewriteStmts fromVar toVar ss)
    stmt
      | not (mentionsVar fromVar stmt) -> Just stmt
      | otherwise -> Nothing

-- | Suffix function-scoped Go labels defined inside a duplicated branch arm
-- | (`GoFor`, standalone `GoRaw` labels such as `end_branch_N:`, and their
-- | matching `goto`/`break`/`continue` references) without descending into
-- | nested function literals or altering jumps to enclosing labels.
freshenBranchLabels :: String -> Array GoExpr -> Array GoExpr
freshenBranchLabels suffix stmts =
  let
    defined = foldl collectStmt Set.empty stmts
  in
    if Set.isEmpty defined then stmts
    else map (rewriteExpr defined) stmts
  where
  standaloneLabel :: String -> Maybe String
  standaloneLabel text =
    let t = String.trim text
    in case String.stripSuffix (Pattern ":") t of
      Just name | name /= "default" && isSimpleIdent name -> Just name
      _ -> Nothing

  collectStmt :: Set String -> GoExpr -> Set String
  collectStmt acc = case _ of
    GoFuncLit _ _ _ _ -> acc
    GoFuncBlock _ _ _ -> acc
    GoFor lbl body ->
      let acc' = if lbl /= "" then Set.insert lbl acc else acc
      in foldl collectStmt acc' body
    GoForRange _ body -> foldl collectStmt acc body
    GoBlock body -> foldl collectStmt acc body
    GoIfElse cond yes no ->
      let acc1 = collectStmt acc cond
          acc2 = foldl collectStmt acc1 yes
      in foldl collectStmt acc2 no
    GoRaw r -> case standaloneLabel r.text of
      Just lbl -> Set.insert lbl acc
      Nothing -> acc
    other -> collectExpr acc other

  collectExpr :: Set String -> GoExpr -> Set String
  collectExpr acc = case _ of
    GoFuncLit _ _ _ _ -> acc
    GoFuncBlock _ _ _ -> acc
    GoCall f args -> foldl collectStmt (collectStmt acc f) args
    GoAssign _ e -> collectStmt acc e
    GoMutate _ e -> collectStmt acc e
    GoReturn e -> collectStmt acc e
    GoIIFE _ e b -> collectStmt (collectStmt acc e) b
    GoLetRec bs b -> collectStmt (foldl (\a (Tuple _ e) -> collectStmt a e) acc bs) b
    GoBranch arms def -> collectStmt (foldl (\a (Tuple c t) -> collectStmt (collectStmt a c) t) acc arms) def
    GoBinOp _ l r -> collectStmt (collectStmt acc l) r
    GoPrefixOp _ e -> collectStmt acc e
    GoTypeAssertion e _ -> collectStmt acc e
    GoIndex e i -> collectStmt (collectStmt acc e) i
    GoSelector e _ -> collectStmt acc e
    GoRecordAccess e _ -> collectStmt acc e
    GoStructAccess e _ -> collectStmt acc e
    GoRecordFieldAccess e _ -> collectStmt acc e
    GoRecordAccessStatic e _ _ -> collectStmt acc e
    GoRecordDict _ fs -> foldl (\a (Tuple _ e) -> collectStmt a e) acc fs
    GoRecordUpdateDict e fs -> foldl (\a (Tuple _ x) -> collectStmt a x) (collectStmt acc e) fs
    GoRecordUpdateStatic e _ is fs ->
      foldl (\a (Tuple _ x) -> collectStmt a x) (foldl (\a (Tuple _ x) -> collectStmt a x) (collectStmt acc e) is) fs
    GoRecordUpdateNative _ e fs -> foldl (\a (Tuple _ x) -> collectStmt a x) (collectStmt acc e) fs
    GoConstructor _ _ _ args -> foldl collectStmt acc args
    GoConstructorDict _ args -> foldl collectStmt acc args
    GoConstructorAccess e _ _ _ _ -> collectStmt acc e
    GoBoxStructPointer _ e -> collectStmt acc e
    GoBoxIntArray e -> collectStmt acc e
    GoUnboxIntArray e -> collectStmt acc e
    GoFreshFilterArray e -> collectStmt acc e
    GoStructValue _ _ args -> foldl collectStmt acc args
    GoTypeApply e _ -> collectStmt acc e
    _ -> acc

  renameLbl :: Set String -> String -> String
  renameLbl defined lbl =
    if Set.member lbl defined then lbl <> "_" <> suffix else lbl

  rewriteRaw :: Set String -> String -> String
  rewriteRaw defined text =
    let t = String.trim text
    in case standaloneLabel t of
      Just lbl | Set.member lbl defined ->
        String.replace (Pattern (lbl <> ":")) (Replacement (lbl <> "_" <> suffix <> ":")) text
      _ ->
        let
          rewriteJump kw = case String.stripPrefix (Pattern (kw <> " ")) t of
            Just lbl | Set.member lbl defined ->
              Just (String.replace (Pattern (kw <> " " <> lbl)) (Replacement (kw <> " " <> lbl <> "_" <> suffix)) text)
            _ -> Nothing
        in case rewriteJump "goto" of
          Just out -> out
          Nothing -> case rewriteJump "break" of
            Just out -> out
            Nothing -> fromMaybe text (rewriteJump "continue")

  rewriteExpr :: Set String -> GoExpr -> GoExpr
  rewriteExpr defined = go
    where
    go = case _ of
      GoFuncLit ps ss ret ty -> GoFuncLit ps ss ret ty
      GoFuncBlock ps ss ty -> GoFuncBlock ps ss ty
      GoFor lbl body -> GoFor (renameLbl defined lbl) (map go body)
      GoContinue lbl -> GoContinue (renameLbl defined lbl)
      GoRaw r -> GoRaw (r { text = rewriteRaw defined r.text })
      other -> mapGoExprChildren go other
