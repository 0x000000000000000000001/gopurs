module Gopurs.Opt.Calls.MultiReturn
  ( optimizeDecls
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)
import Gopurs.Ast.Printer (printGoExpr)
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass

-- | Flatten nested `TypeStructValue` (`Either`/`Maybe`/`Tuple`) return types
-- | on same-module Go functions into native Go multi-return `(T0, T1, ..., Tk)`.
-- |
-- | Go's SSA backend only register-promotes structs with <= 4 scalar/pointer
-- | fields (`canSSA`); larger or nested structs like `Either Int (Tuple Int Value)`
-- | (6 fields) spill to stack frames and emit zeroing prologues on every call.
-- | Lowering internal call edges to `___gopurs_mret` companions returning flat
-- | Go multi-returns keeps every leaf (<= 3 fields) in CPU registers while
-- | preserving the original struct-returning wrapper ABI for external callers.

type FlatSlot =
  { path :: Array String -- e.g. ["V1", "V0"]
  , pathStr :: String    -- e.g. "V1.V0"
  , goType :: GoType
  }

type MretTarget =
  { origName :: String
  , mretSym :: GoSymbol
  , arity :: Int
  , origResult :: GoType
  , slots :: Array FlatSlot
  , flatResult :: GoType
  }

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls =
  let
    ownerTag = "generated/" <> modNameStr
    allFnNames :: Set String
    allFnNames = Set.fromFoldable $ Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn -> Just fn.name.name
        _ -> Nothing)
      decls

    targets :: Map String MretTarget
    targets = Map.fromFoldable $ Array.mapMaybe (eligibleTarget ownerTag allFnNames) decls
  in
    if Map.isEmpty targets then decls
    else
      let
        -- Rewrite direct call sites across all module decls (after TailReturnPass
        -- exposes direct GoReturn struct constructions and simple bindings).
        rewrittenDecls = map (rewriteDeclCalls targets) decls
        usedTargets = foldl (\acc r -> Set.union acc r.used) Set.empty rewrittenDecls
        activeTargets = Map.filterKeys (\k -> Set.member k usedTargets) targets
      in
        if Set.isEmpty usedTargets then decls
        else
          Array.concatMap (emitDecl activeTargets) rewrittenDecls

eligibleTarget :: String -> Set String -> GoDecl -> Maybe (Tuple String MretTarget)
eligibleTarget ownerTag allFnNames = case _ of
  GoFunctionDecl fn
    | fn.name.owner == ownerTag
    , TypeStructValue _ _ <- fn.result
    , String.stripSuffix (Pattern "___gopurs_mret") fn.name.name == Nothing
    , not (Set.member (fn.name.name <> "___gopurs_mret") allFnNames)
    , not (hasRawReturn fn.body) ->
        let
          leafCount = goSsaLeafCount fn.result
          slots = flattenStructSlots [] fn.result
          nSlots = Array.length slots
        in
          if leafCount >= 4
            && leafCount <= 8
            && nSlots >= 2
            && nSlots <= 6
            && Array.all (\s -> isSelfContainedLeafType s.goType && goSsaLeafCount s.goType <= 3) slots then
            Just $ Tuple fn.name.name
              { origName: fn.name.name
              , mretSym: fn.name { name = fn.name.name <> "___gopurs_mret" }
              , arity: Array.length fn.params
              , origResult: fn.result
              , slots
              , flatResult: TypeResults (map _.goType slots)
              }
          else Nothing
  _ -> Nothing

goSsaLeafCount :: GoType -> Int
goSsaLeafCount = case _ of
  TypeValue -> 3
  TypeString -> 2
  TypeNativeArray _ -> 3
  TypeInterface _ -> 2
  TypeStructValue _ fields -> foldl (\acc f -> acc + goSsaLeafCount f) 0 fields
  TypeRecord fields -> foldl (\acc (Tuple _ f) -> acc + goSsaLeafCount f) 0 fields
  _ -> 1

isSelfContainedLeafType :: GoType -> Boolean
isSelfContainedLeafType = case _ of
  TypeInt64 -> true
  TypeFloat64 -> true
  TypeBool -> true
  TypeString -> true
  TypeUint32 -> true
  TypeValue -> true
  TypeNativeArray TypeInt64 -> true
  TypeNativeArray TypeFloat64 -> true
  TypeNativeArray TypeString -> true
  TypeNativeArray TypeValue -> true
  _ -> false

flattenStructSlots :: Array String -> GoType -> Array FlatSlot
flattenStructSlots prefix = case _ of
  TypeStructValue _ fields ->
    Array.concat $ Array.mapWithIndex
      (\i f -> flattenStructSlots (Array.snoc prefix ("V" <> show i)) f)
      fields
  other ->
    [ { path: prefix
      , pathStr: String.joinWith "." prefix
      , goType: other
      }
    ]

hasRawReturn :: GoExpr -> Boolean
hasRawReturn = go
  where
  go = case _ of
    GoRaw { text } -> String.contains (Pattern "return ") text || String.contains (Pattern "return\n") text
    GoBlock stmts -> Array.any go stmts
    GoFor _ stmts -> Array.any go stmts
    GoForRange _ stmts -> Array.any go stmts
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    GoCall (GoFuncBlock [] body _) [] -> Array.any go body
    GoCall (GoFuncLit [] body ret _) [] -> Array.any go body || go ret
    GoCall f args -> go f || Array.any go args
    -- Escaping closures have their own returns, not outer function returns.
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    _ -> false

type RewrittenDecl =
  { origDecl :: GoDecl
  , bodyOpt :: Maybe GoExpr
  , used :: Set String
  }

rewriteDeclCalls :: Map String MretTarget -> GoDecl -> RewrittenDecl
rewriteDeclCalls targets = case _ of
  decl@(GoFunctionDecl fn) ->
    let
      optBody = TailReturnPass.optimize fn.body
      mbSelfFlat = map _.flatResult (Map.lookup fn.name.name targets)
      r = rewriteCallSites mbSelfFlat targets optBody
    in
      { origDecl: decl
      , bodyOpt: Just r.expr
      , used: r.used
      }
  GoCachedValue binding ->
    let
      r = rewriteCallSites Nothing targets binding.expression
    in
      { origDecl: GoCachedValue (binding { expression = r.expr })
      , bodyOpt: Nothing
      , used: r.used
      }
  decl ->
    { origDecl: decl, bodyOpt: Nothing, used: Set.empty }

emitDecl :: Map String MretTarget -> RewrittenDecl -> Array GoDecl
emitDecl activeTargets r = case r.origDecl, r.bodyOpt of
  GoFunctionDecl fn, Just bodyAfterCalls ->
    case Map.lookup fn.name.name activeTargets of
      Just target ->
        let
          mretBody = rewriteReturnsForTarget target activeTargets bodyAfterCalls
          mretDecl = GoFunctionDecl
            { name: target.mretSym
            , params: fn.params
            , result: target.flatResult
            , body: mretBody
            }
          wrapperParams = Array.mapWithIndex
            (\i (Tuple p ty) -> Tuple (if p == "_" then "__mr_arg_" <> show i else p) ty)
            fn.params
          wrapperArgs = map (GoVar <<< fst) wrapperParams
          wVars = Array.mapWithIndex (\i _ -> "__mr_w_" <> show i) target.slots
          wDecls = Array.zipWith (\v slot -> rawGo ("var " <> v <> " " <> goTypeToStr slot.goType)) wVars target.slots
          wCall = GoMutate (String.joinWith ", " wVars) (GoCall (GoRef (SymbolReference target.mretSym)) wrapperArgs)
          wRet = GoReturn (buildStructValue target.origResult (map GoVar wVars))
          wrapperDecl = GoFunctionDecl
            { name: fn.name
            , params: wrapperParams
            , result: target.origResult
            , body: GoBlock (wDecls <> [ wCall, wRet ])
            }
        in
          [ mretDecl, wrapperDecl ]
      _ ->
        [ GoFunctionDecl (fn { body = bodyAfterCalls }) ]
  decl, _ -> [ decl ]

-- Reconstruct a nested GoStructValue from a flat array of leaf expressions.
buildStructValue :: GoType -> Array GoExpr -> GoExpr
buildStructValue ty leaves = (go ty leaves).expr
  where
  go :: GoType -> Array GoExpr -> { expr :: GoExpr, rest :: Array GoExpr }
  go t xs = case t of
    TypeStructValue adtName fields ->
      let
        step acc f =
          let r = go f acc.rest
          in { args: Array.snoc acc.args r.expr, rest: r.rest }
        res = foldl step { args: [], rest: xs } fields
      in { expr: GoStructValue adtName fields res.args, rest: res.rest }
    _ -> case Array.uncons xs of
      Just { head, tail } -> { expr: head, rest: tail }
      Nothing -> { expr: rawGo "gopurs_runtime.Value{}", rest: [] }

-- ============================================================================
-- Call-site rewriting: unpack `v := target(args)` into flat multi-return vars
-- ============================================================================

rewriteCallSites :: Maybe GoType -> Map String MretTarget -> GoExpr -> { expr :: GoExpr, used :: Set String }
rewriteCallSites mbSelfFlat targets = goExpr true
  where
  goStmts :: Boolean -> Array GoExpr -> { stmts :: Array GoExpr, used :: Set String }
  goStmts topLevel rawStmts = step 0 [] Set.empty
    where
    stmts = Array.concatMap (\s -> case s of
      GoBlock inner -> inner
      other -> [ other ]) rawStmts
    n = Array.length stmts
    step i acc used
      | i >= n = { stmts: acc, used }
      | otherwise = case Array.index stmts i of
          Nothing -> { stmts: acc, used }
          Just stmt -> case stmt of
            GoAssign v (GoCall (GoRef (SymbolReference sym)) args)
              | Just target <- Map.lookup sym.name targets
              , Array.length args == target.arity ->
                  let
                    ra = goExprs args
                    { scopeStmts, afterStmts } = splitLexicalScope (Array.drop (i + 1) stmts)
                  in
                    case tryUnpackVarInStmts v target scopeStmts of
                      Just unpacked ->
                        let
                          leafVars = Array.mapWithIndex (\k _ -> v <> "__mr_" <> show k) target.slots
                          usedFlags = map (\lv -> stmtsMentionIdent lv unpacked.stmts) leafVars
                          varDecls = Array.concat $ Array.zipWith
                            (\(Tuple lv slot) isUsed ->
                              if isUsed then [ rawGo ("var " <> lv <> " " <> goTypeToStr slot.goType) ]
                              else [])
                            (Array.zip leafVars target.slots) usedFlags
                          lhsNames = Array.zipWith (\lv isUsed -> if isUsed then lv else "_") leafVars usedFlags
                          callStmt = GoMutate (String.joinWith ", " lhsNames)
                            (GoCall (GoRef (SymbolReference target.mretSym)) ra.exprs)
                          restRes = goStmts topLevel (unpacked.stmts <> afterStmts)
                        in
                          { stmts: acc <> varDecls <> [ callStmt ] <> restRes.stmts
                          , used: Set.insert sym.name (Set.union used (Set.union ra.used restRes.used))
                          }
                      Nothing ->
                        let stmt' = GoAssign v (GoCall (GoRef (SymbolReference sym)) ra.exprs)
                        in step (i + 1) (Array.snoc acc stmt') (Set.union used ra.used)
            other ->
              let r = goExpr topLevel other
              in step (i + 1) (Array.snoc acc r.expr) (Set.union used r.used)

  goExprs :: Array GoExpr -> { exprs :: Array GoExpr, used :: Set String }
  goExprs = foldl
    (\acc e ->
      let r = goExpr false e
      in { exprs: Array.snoc acc.exprs r.expr, used: Set.union acc.used r.used })
    { exprs: [], used: Set.empty }

  goProps :: forall k. Array (Tuple k GoExpr) -> { props :: Array (Tuple k GoExpr), used :: Set String }
  goProps = foldl
    (\acc (Tuple k v) ->
      let r = goExpr false v
      in { props: Array.snoc acc.props (Tuple k r.expr), used: Set.union acc.used r.used })
    { props: [], used: Set.empty }

  goExpr :: Boolean -> GoExpr -> { expr :: GoExpr, used :: Set String }
  goExpr topLevel = case _ of
    GoBlock inner ->
      let r = goStmts topLevel inner
      in { expr: GoBlock r.stmts, used: r.used }
    GoFor lbl inner ->
      let r = goStmts topLevel inner
      in { expr: GoFor lbl r.stmts, used: r.used }
    GoForRange hdr inner ->
      let r = goStmts topLevel inner
      in { expr: GoForRange hdr r.stmts, used: r.used }
    GoIfElse c y n ->
      let
        rc = goExpr false c
        ry = goStmts topLevel y
        rn = goStmts topLevel n
      in { expr: GoIfElse rc.expr ry.stmts rn.stmts, used: Set.union rc.used (Set.union ry.used rn.used) }
    GoAssign k e ->
      let r = goExpr false e
      in { expr: GoAssign k r.expr, used: r.used }
    GoMutate k e ->
      let r = goExpr false e
      in { expr: GoMutate k r.expr, used: r.used }
    GoReturn (GoCall (GoRef (SymbolReference sym)) args)
      | topLevel
      , Just selfFlat <- mbSelfFlat
      , Just target <- Map.lookup sym.name targets
      , Array.length args == target.arity
      , target.flatResult == selfFlat ->
          let ra = goExprs args
          in { expr: GoReturn (GoCall (GoRef (SymbolReference sym)) ra.exprs), used: Set.insert sym.name ra.used }
    GoReturn e ->
      let r = goExpr false e
      in { expr: GoReturn r.expr, used: r.used }
    GoCall fn args ->
      let
        rf = goExpr false fn
        ra = goExprs args
      in { expr: GoCall rf.expr ra.exprs, used: Set.union rf.used ra.used }
    GoTypeApply fn tys ->
      let r = goExpr false fn
      in { expr: GoTypeApply r.expr tys, used: r.used }
    GoSelector e f ->
      let r = goExpr false e
      in { expr: GoSelector r.expr f, used: r.used }
    GoFuncBlock ps inner rt ->
      let r = goStmts false inner
      in { expr: GoFuncBlock ps r.stmts rt, used: r.used }
    GoFuncLit ps inner ret rt ->
      let
        r = goStmts false (Array.snoc inner (GoReturn ret))
      in case Array.unsnoc r.stmts of
        Just { init, last: GoReturn ret' } ->
          { expr: GoFuncLit ps init ret' rt, used: r.used }
        _ ->
          { expr: GoFuncBlock ps r.stmts rt, used: r.used }
    GoConstructor tag sym tys args ->
      let r = goExprs args
      in { expr: GoConstructor tag sym tys r.exprs, used: r.used }
    GoConstructorDict tag args ->
      let r = goExprs args
      in { expr: GoConstructorDict tag r.exprs, used: r.used }
    GoConstructorAccess e sym tys i b ->
      let r = goExpr false e
      in { expr: GoConstructorAccess r.expr sym tys i b, used: r.used }
    GoBoxStructPointer h e ->
      let r = goExpr false e
      in { expr: GoBoxStructPointer h r.expr, used: r.used }
    GoBoxIntArray e ->
      let r = goExpr false e
      in { expr: GoBoxIntArray r.expr, used: r.used }
    GoUnboxIntArray e ->
      let r = goExpr false e
      in { expr: GoUnboxIntArray r.expr, used: r.used }
    GoFreshFilterArray e ->
      let r = goExpr false e
      in { expr: GoFreshFilterArray r.expr, used: r.used }
    GoStructValue n tys args ->
      let r = goExprs args
      in { expr: GoStructValue n tys r.exprs, used: r.used }
    GoRecordDict ty props ->
      let r = goProps props
      in { expr: GoRecordDict ty r.props, used: r.used }
    GoRecordUpdateNative ty o props ->
      let
        ro = goExpr false o
        rp = goProps props
      in { expr: GoRecordUpdateNative ty ro.expr rp.props, used: Set.union ro.used rp.used }
    GoRecordUpdateDict o props ->
      let
        ro = goExpr false o
        rp = goProps props
      in { expr: GoRecordUpdateDict ro.expr rp.props, used: Set.union ro.used rp.used }
    GoRecordUpdateStatic o sz u1 u2 ->
      let
        ro = goExpr false o
        r1 = goProps u1
        r2 = goProps u2
      in { expr: GoRecordUpdateStatic ro.expr sz r1.props r2.props, used: Set.union ro.used (Set.union r1.used r2.used) }
    GoRecordAccess e f ->
      let r = goExpr false e
      in { expr: GoRecordAccess r.expr f, used: r.used }
    GoStructAccess e f ->
      let r = goExpr false e
      in { expr: GoStructAccess r.expr f, used: r.used }
    GoRecordFieldAccess e f ->
      let r = goExpr false e
      in { expr: GoRecordFieldAccess r.expr f, used: r.used }
    GoRecordAccessStatic e sz idx ->
      let r = goExpr false e
      in { expr: GoRecordAccessStatic r.expr sz idx, used: r.used }
    GoBinOp op l r ->
      let
        rl = goExpr false l
        rr = goExpr false r
      in { expr: GoBinOp op rl.expr rr.expr, used: Set.union rl.used rr.used }
    GoPrefixOp op e ->
      let r = goExpr false e
      in { expr: GoPrefixOp op r.expr, used: r.used }
    GoTypeAssertion e ty ->
      let r = goExpr false e
      in { expr: GoTypeAssertion r.expr ty, used: r.used }
    GoIndex e i ->
      let
        re = goExpr false e
        ri = goExpr false i
      in { expr: GoIndex re.expr ri.expr, used: Set.union re.used ri.used }
    GoIIFE k b body ->
      let
        rb = goExpr false b
        rbody = goExpr false body
      in { expr: GoIIFE k rb.expr rbody.expr, used: Set.union rb.used rbody.used }
    GoLetRec binds body ->
      let
        rb = goProps binds
        rbody = goExpr false body
      in { expr: GoLetRec rb.props rbody.expr, used: Set.union rb.used rbody.used }
    GoBranch bs d ->
      let
        rbs = foldl
          (\acc (Tuple c v) ->
            let
              rc = goExpr false c
              rv = goExpr false v
            in { items: Array.snoc acc.items (Tuple rc.expr rv.expr), used: Set.union acc.used (Set.union rc.used rv.used) })
          { items: [], used: Set.empty }
          bs
        rd = goExpr false d
      in { expr: GoBranch rbs.items rd.expr, used: Set.union rbs.used rd.used }
    other -> { expr: other, used: Set.empty }

-- Replace reads of struct variable `v` in `restStmts` with leaf variables `v__mr_k`.
-- Reassembles `buildStructValue` on rare whole-struct reads (e.g. cold fallback `_sv := v`).
-- Rejects (Nothing) if `v` is mutated or referenced inside an opaque GoRaw expression.
tryUnpackVarInStmts :: String -> MretTarget -> Array GoExpr -> Maybe { stmts :: Array GoExpr }
tryUnpackVarInStmts v target restStmts = do
  if stmtsMutateVar v restStmts then Nothing else pure unit
  stmts' <- substStmts restStmts
  Just { stmts: stmts' }
  where
  pat = Pattern v
  leafVars = Array.mapWithIndex (\k _ -> v <> "__mr_" <> show k) target.slots
  pathToLeaf :: Map String String
  pathToLeaf = Map.fromFoldable (Array.zipWith (\slot lv -> Tuple slot.pathStr lv) target.slots leafVars)
  reassembled = buildStructValue target.origResult (map GoVar leafVars)

  -- Extract a selector chain rooted at `GoVar v`, e.g. `v.V1.V0` -> Just ["V1", "V0"]
  selectorChain :: GoExpr -> Maybe (Array String)
  selectorChain = case _ of
    GoVar x | x == v -> Just []
    GoSelector inner f -> (\p -> Array.snoc p f) <$> selectorChain inner
    _ -> Nothing

  substStmts :: Array GoExpr -> Maybe (Array GoExpr)
  substStmts xs = Array.concat <$> traverse substStmt xs

  substStmt :: GoExpr -> Maybe (Array GoExpr)
  substStmt = case _ of
    GoMutate "_" (GoVar x) | x == v -> Just []
    GoRaw { text } | String.trim text == "_ = " <> v -> Just []
    other -> (\e -> [ e ]) <$> go other

  go :: GoExpr -> Maybe GoExpr
  go expr =
    let
      mbDirect = case selectorChain expr of
        Just chain | not (Array.null chain) ->
          let key = String.joinWith "." chain
          in case Map.lookup key pathToLeaf of
            Just lv -> Just (GoVar lv)
            Nothing ->
              case subStructType chain target.origResult of
                Just subTy ->
                  let
                    prefixDot = key <> "."
                    subLeaves = Array.mapMaybe
                      (\(Tuple slot lv) ->
                        if String.stripPrefix (Pattern prefixDot) slot.pathStr /= Nothing then Just (GoVar lv)
                        else Nothing)
                      (Array.zip target.slots leafVars)
                  in Just (buildStructValue subTy subLeaves)
                Nothing -> Nothing
        _ -> Nothing
    in case mbDirect of
      Just hit -> Just hit
      Nothing -> goFallback expr

  goFallback :: GoExpr -> Maybe GoExpr
  goFallback expr = case expr of
      GoVar x | x == v -> Just reassembled
      GoRef (LocalReference x) | x == v -> Just reassembled
      GoRaw { text } ->
        let tr = String.trim text
        in
          if not (String.contains pat tr) then Just expr
          else case String.stripPrefix (Pattern (v <> ".")) tr of
            Just pathStr -> case Map.lookup pathStr pathToLeaf of
              Just lv -> Just (GoVar lv)
              Nothing -> Nothing
            Nothing -> case String.stripPrefix (Pattern ("(!" <> v <> ".")) tr >>= String.stripSuffix (Pattern ")") of
              Just pathStr -> case Map.lookup pathStr pathToLeaf of
                Just lv -> Just (GoPrefixOp "!" (GoVar lv))
                Nothing -> Nothing
              Nothing -> Nothing
      GoBlock inner -> GoBlock <$> substStmts inner
      GoFor lbl inner -> GoFor lbl <$> substStmts inner
      GoForRange h inner ->
        if String.contains pat h then Nothing else GoForRange h <$> substStmts inner
      GoIfElse c y n -> GoIfElse <$> go c <*> substStmts y <*> substStmts n
      GoAssign k e ->
        if k == v then Nothing else GoAssign k <$> go e
      GoMutate k e ->
        if String.contains pat k then Nothing else GoMutate k <$> go e
      GoReturn e -> GoReturn <$> go e
      GoCall fn args -> GoCall <$> go fn <*> traverse go args
      GoTypeApply fn tys -> (\f -> GoTypeApply f tys) <$> go fn
      GoSelector e f -> (\e' -> GoSelector e' f) <$> go e
      GoFuncBlock ps inner rt ->
        if Array.any (\(Tuple p _) -> p == v) ps then Just expr
        else (\inner' -> GoFuncBlock ps inner' rt) <$> substStmts inner
      GoFuncLit ps inner ret rt ->
        if Array.any (\(Tuple p _) -> p == v) ps then Just expr
        else (\inner' ret' -> GoFuncLit ps inner' ret' rt) <$> substStmts inner <*> go ret
      GoConstructor tag sym tys args -> GoConstructor tag sym tys <$> traverse go args
      GoConstructorDict tag args -> GoConstructorDict tag <$> traverse go args
      GoConstructorAccess e sym tys i b -> (\e' -> GoConstructorAccess e' sym tys i b) <$> go e
      GoBoxStructPointer h e -> GoBoxStructPointer h <$> go e
      GoBoxIntArray e -> GoBoxIntArray <$> go e
      GoUnboxIntArray e -> GoUnboxIntArray <$> go e
      GoFreshFilterArray e -> GoFreshFilterArray <$> go e
      GoStructValue n tys args -> GoStructValue n tys <$> traverse go args
      GoRecordDict ty props -> GoRecordDict ty <$> traverse (\(Tuple k val) -> Tuple k <$> go val) props
      GoRecordUpdateNative ty o props -> GoRecordUpdateNative ty <$> go o <*> traverse (\(Tuple k val) -> Tuple k <$> go val) props
      GoRecordUpdateDict o props -> GoRecordUpdateDict <$> go o <*> traverse (\(Tuple k val) -> Tuple k <$> go val) props
      GoRecordUpdateStatic o sz u1 u2 ->
        GoRecordUpdateStatic <$> go o <*> pure sz <*> traverse (\(Tuple k val) -> Tuple k <$> go val) u1 <*> traverse (\(Tuple k val) -> Tuple k <$> go val) u2
      GoRecordAccess e f -> (\e' -> GoRecordAccess e' f) <$> go e
      GoStructAccess e f -> (\e' -> GoStructAccess e' f) <$> go e
      GoRecordFieldAccess e f -> (\e' -> GoRecordFieldAccess e' f) <$> go e
      GoRecordAccessStatic e sz idx -> (\e' -> GoRecordAccessStatic e' sz idx) <$> go e
      GoBinOp op l r -> GoBinOp op <$> go l <*> go r
      GoPrefixOp op e -> GoPrefixOp op <$> go e
      GoTypeAssertion e ty -> (\e' -> GoTypeAssertion e' ty) <$> go e
      GoIndex e i -> GoIndex <$> go e <*> go i
      GoIIFE k b body ->
        if k == v then GoIIFE k <$> go b <*> pure body
        else GoIIFE k <$> go b <*> go body
      GoLetRec binds body -> GoLetRec <$> traverse (\(Tuple k val) -> Tuple k <$> go val) binds <*> go body
      GoBranch bs d -> GoBranch <$> traverse (\(Tuple c val) -> Tuple <$> go c <*> go val) bs <*> go d
      other -> Just other

subStructType :: Array String -> GoType -> Maybe GoType
subStructType chain ty = case Array.uncons chain of
  Nothing -> Just ty
  Just { head, tail } -> case ty, String.stripPrefix (Pattern "V") head of
    TypeStructValue _ fields, Just idxStr ->
      case parseSmallInt idxStr >>= Array.index fields of
        Just fieldTy -> subStructType tail fieldTy
        Nothing -> Nothing
    _, _ -> Nothing

parseSmallInt :: String -> Maybe Int
parseSmallInt = case _ of
  "0" -> Just 0
  "1" -> Just 1
  "2" -> Just 2
  "3" -> Just 3
  "4" -> Just 4
  "5" -> Just 5
  _ -> Nothing

-- ============================================================================
-- Return-site rewriting: lower `GoReturn` inside `___gopurs_mret` to multi-return
-- ============================================================================

rewriteReturnsForTarget :: MretTarget -> Map String MretTarget -> GoExpr -> GoExpr
rewriteReturnsForTarget target allTargets body =
  pruneUnusedMretLeaves (goExpr Set.empty 0 body).expr
  where
  pruneUnusedMretLeaves :: GoExpr -> GoExpr
  pruneUnusedMretLeaves = case _ of
    GoBlock inner -> GoBlock (pruneStmts inner)
    GoFor lbl inner -> GoFor lbl (pruneStmts inner)
    GoForRange hdr inner -> GoForRange hdr (pruneStmts inner)
    GoIfElse c y n -> GoIfElse c (pruneStmts y) (pruneStmts n)
    GoFuncBlock ps inner rt -> GoFuncBlock ps (pruneStmts inner) rt
    GoFuncLit ps inner ret rt -> GoFuncLit ps (pruneStmts inner) ret rt
    other -> other

  pruneStmts :: Array GoExpr -> Array GoExpr
  pruneStmts stmts = step 0 []
    where
    n = Array.length stmts
    step i acc
      | i >= n = acc
      | otherwise = case Array.index stmts i of
          Nothing -> acc
          Just stmt -> case stmt of
            GoMutate lhs rhs | String.contains (Pattern "__mr_") lhs ->
              let
                parts = map String.trim (String.split (Pattern ",") lhs)
                rest = Array.drop (i + 1) stmts
                dead = Set.fromFoldable $ Array.filter
                  (\p -> p /= "_" && String.contains (Pattern "__mr_") p && not (stmtsMentionIdent p rest))
                  parts
              in
                if Set.isEmpty dead then
                  step (i + 1) (Array.snoc acc stmt)
                else
                  let
                    isDeadVarDecl = case _ of
                      GoRaw { text } ->
                        case String.stripPrefix (Pattern "var ") (String.trim text) of
                          Just afterVar ->
                            case Array.head (String.split (Pattern " ") afterVar) of
                              Just v -> Set.member v dead
                              Nothing -> false
                          Nothing -> false
                      _ -> false
                    acc' = Array.filter (not <<< isDeadVarDecl) acc
                    lhs' = String.joinWith ", " (map (\p -> if Set.member p dead then "_" else p) parts)
                  in
                    step (i + 1) (Array.snoc acc' (GoMutate lhs' rhs))
            other ->
              step (i + 1) (Array.snoc acc (pruneUnusedMretLeaves other))
  goStmts :: Set String -> Int -> Array GoExpr -> { nextId :: Int, stmts :: Array GoExpr }
  goStmts kf0 nid0 =
    let
      step acc s =
        let
          r = rewriteStmt acc.kf acc.nextId s
          kf' = case s of
            GoAssign dst _ -> Set.delete dst acc.kf
            GoMutate dst _ -> Set.delete dst acc.kf
            _ -> acc.kf
        in { kf: kf', nextId: r.nextId, stmts: acc.stmts <> r.stmts }
    in \stmts ->
      let res = foldl step { kf: kf0, nextId: nid0, stmts: [] } stmts
      in { nextId: res.nextId, stmts: res.stmts }

  branchKnownFalse :: Set String -> GoExpr -> Array GoExpr -> Array GoExpr -> { yesKf :: Set String, noKf :: Set String }
  branchKnownFalse kf cond yes no = case cond of
    GoVar v ->
      { yesKf: kf
      , noKf: if stmtsMutateVar v no then kf else Set.insert v kf
      }
    GoPrefixOp "!" (GoVar v) ->
      { yesKf: if stmtsMutateVar v yes then kf else Set.insert v kf
      , noKf: kf
      }
    _ -> { yesKf: kf, noKf: kf }

  rewriteStmt :: Set String -> Int -> GoExpr -> { nextId :: Int, stmts :: Array GoExpr }
  rewriteStmt kf nid = case _ of
    GoReturn e -> emitMultiReturn kf nid e
    GoBlock inner ->
      let r = goStmts kf nid inner
      in { nextId: r.nextId, stmts: [ GoBlock r.stmts ] }
    GoFor lbl inner ->
      let r = goStmts Set.empty nid inner
      in { nextId: r.nextId, stmts: [ GoFor lbl r.stmts ] }
    GoForRange hdr inner ->
      let r = goStmts Set.empty nid inner
      in { nextId: r.nextId, stmts: [ GoForRange hdr r.stmts ] }
    GoIfElse c y n ->
      let
        bk = branchKnownFalse kf c y n
        ry = goStmts bk.yesKf nid y
        rn = goStmts bk.noKf ry.nextId n
      in { nextId: rn.nextId, stmts: [ GoIfElse c ry.stmts rn.stmts ] }
    other -> { nextId: nid, stmts: [ other ] }

  goExpr :: Set String -> Int -> GoExpr -> { nextId :: Int, expr :: GoExpr }
  goExpr kf nid = case _ of
    GoBlock inner ->
      let r = goStmts kf nid inner
      in { nextId: r.nextId, expr: GoBlock r.stmts }
    GoFor lbl inner ->
      let r = goStmts Set.empty nid inner
      in { nextId: r.nextId, expr: GoFor lbl r.stmts }
    GoForRange hdr inner ->
      let r = goStmts Set.empty nid inner
      in { nextId: r.nextId, expr: GoForRange hdr r.stmts }
    GoIfElse c y n ->
      let
        bk = branchKnownFalse kf c y n
        ry = goStmts bk.yesKf nid y
        rn = goStmts bk.noKf ry.nextId n
      in { nextId: rn.nextId, expr: GoIfElse c ry.stmts rn.stmts }
    GoReturn e ->
      let r = emitMultiReturn kf nid e
      in case r.stmts of
        [ single ] -> { nextId: r.nextId, expr: single }
        many -> { nextId: r.nextId, expr: GoBlock many }
    other -> { nextId: nid, expr: other }

  emitMultiReturn :: Set String -> Int -> GoExpr -> { nextId :: Int, stmts :: Array GoExpr }
  emitMultiReturn kf nid expr0 =
    let expr = simplifyDeadTagRebox kf expr0
    in case expr of
      -- Direct tail call to another mret function with identical flattened signature.
      GoCall (GoRef (SymbolReference sym)) args
        | Just t <- Map.lookup sym.name allTargets
        , Array.length args == t.arity
        , t.flatResult == target.flatResult ->
            { nextId: nid, stmts: [ GoReturn (GoCall (GoRef (SymbolReference t.mretSym)) args) ] }
      _ -> case unpackStructExpr kf true nid target.origResult expr of
        Just unpacked ->
          let
            bindRes = bindReturnLeaves unpacked.nextId unpacked.leaves
            retStmts = unpacked.stmts <> bindRes.stmts <> [ GoReturn (rawGo (String.joinWith ", " bindRes.rendered)) ]
          in
            { nextId: bindRes.nextId
            , stmts:
                if Array.null unpacked.stmts then retStmts
                else [ rawGo "{" ] <> retStmts <> [ rawGo "}" ]
            }
        Nothing ->
          let
            tmp = "__mr_ret_" <> show nid
            leafExprs = map (\slot -> tmp <> "." <> slot.pathStr) target.slots
          in
            { nextId: nid + 1
            , stmts:
                [ GoAssign tmp expr
                , GoReturn (rawGo (String.joinWith ", " leafExprs))
                ]
            }

  -- Collapse dead-branch Either/Maybe coercion IIFEs emitted by GoConversions when
  -- the tag leaf variable is statically known false on the current branch.
  simplifyDeadTagRebox :: Set String -> GoExpr -> GoExpr
  simplifyDeadTagRebox kf expr = case expr of
    GoCall (GoFuncBlock []
      [ GoAssign "_sv" (GoStructValue "Data.Either.Either" _ [ leftVal, _, GoVar tagVar ])
      , GoIfElse (GoSelector (GoVar "_sv") "V2") _ []
      , GoReturn (GoStructValue "Data.Either.Either" outFields [ GoSelector (GoVar "_sv") "V0", zeroR, falseExpr ])
      ] _) []
      | Set.member tagVar kf ->
          GoStructValue "Data.Either.Either" outFields [ leftVal, zeroR, falseExpr ]
    GoCall (GoFuncBlock []
      [ GoAssign "_sv" (GoStructValue "Data.Maybe.Maybe" _ [ _, GoVar tagVar ])
      , GoIfElse (GoSelector (GoVar "_sv") "V1") _ []
      , GoReturn (GoStructValue "Data.Maybe.Maybe" outFields [ zeroV, falseExpr ])
      ] _) []
      | Set.member tagVar kf ->
          GoStructValue "Data.Maybe.Maybe" outFields [ zeroV, falseExpr ]
    _ -> expr

  zeroLeafExpr :: GoType -> Maybe GoExpr
  zeroLeafExpr = case _ of
    TypeInt64 -> Just (rawGo "int64(0)")
    TypeFloat64 -> Just (rawGo "float64(0)")
    TypeBool -> Just (rawGo "false")
    TypeString -> Just (rawGo "\"\"")
    TypeUint32 -> Just (rawGo "uint32(0)")
    TypeValue -> Just (rawGo "gopurs_runtime.Value{}")
    TypeNativeArray _ -> Just (rawGo "nil")
    _ -> Nothing

  -- Unpack a nested GoStructValue (including zero-valued empty-args struct literals
  -- and single-return synchronous 0-arg IIFEs emitted by SlabLoops / GoConversions)
  -- into flat leaf expressions + prefix stmts.
  unpackStructExpr :: Set String -> Boolean -> Int -> GoType -> GoExpr -> Maybe { nextId :: Int, stmts :: Array GoExpr, leaves :: Array GoExpr }
  unpackStructExpr kf allowInlineBlock nid ty expr0 =
    let expr = simplifyDeadTagRebox kf expr0
    in case ty, expr of
      TypeStructValue _ fields, GoStructValue _ _ [] -> do
        leaves <- traverse (\s -> zeroLeafExpr s.goType) (flattenStructSlots [] (TypeStructValue "" fields))
        Just { nextId: nid, stmts: [], leaves }
      TypeStructValue _ fields, GoRaw { text }
        | String.stripSuffix (Pattern "{}") (String.trim text) /= Nothing
        , String.stripPrefix (Pattern "struct{") (String.trim text) /= Nothing -> do
            leaves <- traverse (\s -> zeroLeafExpr s.goType) (flattenStructSlots [] (TypeStructValue "" fields))
            Just { nextId: nid, stmts: [], leaves }
      TypeStructValue _ fields, GoStructValue _ _ args | Array.length fields == Array.length args ->
        foldl
          (\mbAcc (Tuple f arg) -> do
            acc <- mbAcc
            r <- unpackStructExpr kf (allowInlineBlock && Array.null acc.stmts) acc.nextId f arg
            Just { nextId: r.nextId, stmts: acc.stmts <> r.stmts, leaves: acc.leaves <> r.leaves })
          (Just { nextId: nid, stmts: [], leaves: [] })
          (Array.zip fields args)
      TypeStructValue _ _, GoCall (GoFuncBlock [] fnBody _) [] ->
        case Array.unsnoc fnBody of
          Just { init, last: GoReturn retExpr } | allowInlineBlock && not (Array.any hasAnyReturn init) -> do
            r <- unpackStructExpr kf false nid ty retExpr
            Just { nextId: r.nextId, stmts: init <> r.stmts, leaves: r.leaves }
          _ ->
            -- Multi-return IIFE (e.g. cold Either/Maybe coercion): bind once and project leaves.
            let
              tmp = "__mr_slot_" <> show nid
              subSlots = flattenStructSlots [] ty
              leaves = map (\s -> foldl (\e seg -> GoSelector e seg) (GoVar tmp) s.path) subSlots
            in
              Just { nextId: nid + 1, stmts: [ GoAssign tmp expr ], leaves }
      TypeStructValue _ _, GoCall (GoFuncLit [] fnBody retExpr _) [] ->
        if not allowInlineBlock || Array.any hasAnyReturn fnBody then
          let
            tmp = "__mr_slot_" <> show nid
            subSlots = flattenStructSlots [] ty
            leaves = map (\s -> foldl (\e seg -> GoSelector e seg) (GoVar tmp) s.path) subSlots
          in
            Just { nextId: nid + 1, stmts: [ GoAssign tmp expr ], leaves }
        else do
          r <- unpackStructExpr kf false nid ty retExpr
          Just { nextId: r.nextId, stmts: fnBody <> r.stmts, leaves: r.leaves }
      TypeStructValue _ _, _ ->
        let
          tmp = "__mr_slot_" <> show nid
          subSlots = flattenStructSlots [] ty
          leaves = map (\s -> foldl (\e seg -> GoSelector e seg) (GoVar tmp) s.path) subSlots
        in
          Just { nextId: nid + 1, stmts: [ GoAssign tmp expr ], leaves }
      _, _ ->
        Just { nextId: nid, stmts: [], leaves: [ expr ] }

  -- Keep complex leaf expressions in structured GoAssign statements so GoImports
  -- sees all package/unsafe references and evaluation order stays left-to-right.
  bindReturnLeaves :: Int -> Array GoExpr -> { nextId :: Int, stmts :: Array GoExpr, rendered :: Array String }
  bindReturnLeaves nid = foldl
    (\acc leaf ->
      if isTrivialReturnLeaf leaf then
        { nextId: acc.nextId
        , stmts: acc.stmts
        , rendered: Array.snoc acc.rendered (printGoExpr leaf)
        }
      else
        let tmp = "__mr_v_" <> show acc.nextId
        in
          { nextId: acc.nextId + 1
          , stmts: Array.snoc acc.stmts (GoAssign tmp leaf)
          , rendered: Array.snoc acc.rendered tmp
          })
    { nextId: nid, stmts: [], rendered: [] }

isTrivialReturnLeaf :: GoExpr -> Boolean
isTrivialReturnLeaf = case _ of
  GoVar _ -> true
  GoInt _ -> true
  GoString _ -> true
  GoRaw { text } ->
    let t = String.trim text
    in t == "true" || t == "false" || t == "nil" || t == "int64(0)" || t == "float64(0)" || t == "\"\""
  _ -> false

hasAnyReturn :: GoExpr -> Boolean
hasAnyReturn = case _ of
  GoReturn _ -> true
  GoBlock stmts -> Array.any hasAnyReturn stmts
  GoFor _ stmts -> Array.any hasAnyReturn stmts
  GoForRange _ stmts -> Array.any hasAnyReturn stmts
  GoIfElse _ y n -> Array.any hasAnyReturn y || Array.any hasAnyReturn n
  _ -> false

stmtsMutateVar :: String -> Array GoExpr -> Boolean
stmtsMutateVar v = Array.any go
  where
  go = case _ of
    GoMutate dst rhs ->
      dst == v || String.stripPrefix (Pattern (v <> ".")) dst /= Nothing || go rhs
    GoBlock inner -> Array.any go inner
    GoFor _ inner -> Array.any go inner
    GoForRange _ inner -> Array.any go inner
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoAssign _ e -> go e
    GoReturn e -> go e
    GoCall fn args -> go fn || Array.any go args
    GoFuncBlock _ inner _ -> Array.any go inner
    GoFuncLit _ inner ret _ -> Array.any go inner || go ret
    _ -> false

stmtsMentionIdent :: String -> Array GoExpr -> Boolean
stmtsMentionIdent name = Array.any go
  where
  pat = Pattern name
  go = case _ of
    GoVar v -> v == name
    GoRef (LocalReference v) -> v == name
    GoRaw { text } -> String.contains pat text
    GoBlock inner -> Array.any go inner
    GoFor _ inner -> Array.any go inner
    GoForRange h inner -> String.contains pat h || Array.any go inner
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoAssign k e -> k == name || go e
    GoMutate k e -> String.contains pat k || go e
    GoReturn e -> go e
    GoCall fn args -> go fn || Array.any go args
    GoTypeApply fn _ -> go fn
    GoSelector e _ -> go e
    GoFuncBlock _ inner _ -> Array.any go inner
    GoFuncLit _ inner ret _ -> Array.any go inner || go ret
    GoConstructor _ _ _ args -> Array.any go args
    GoConstructorDict _ args -> Array.any go args
    GoConstructorAccess e _ _ _ _ -> go e
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoStructValue _ _ args -> Array.any go args
    GoRecordDict _ props -> Array.any (go <<< snd) props
    GoRecordUpdateNative _ o props -> go o || Array.any (go <<< snd) props
    GoRecordUpdateDict o props -> go o || Array.any (go <<< snd) props
    GoRecordUpdateStatic o _ u1 u2 -> go o || Array.any (go <<< snd) u1 || Array.any (go <<< snd) u2
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ e -> go e
    GoTypeAssertion e _ -> go e
    GoIndex e i -> go e || go i
    GoIIFE k b body -> k == name || go b || go body
    GoLetRec binds body -> Array.any (go <<< snd) binds || go body
    GoBranch bs d -> Array.any (\(Tuple c v) -> go c || go v) bs || go d
    _ -> false

-- Split a flat statement tail at the closing `}` of the current lexical block,
-- tracking nested raw `{` / `}` braces so unpacking never crosses sibling blocks.
splitLexicalScope :: Array GoExpr -> { scopeStmts :: Array GoExpr, afterStmts :: Array GoExpr }
splitLexicalScope stmts = go 0 0
  where
  n = Array.length stmts
  go i depth
    | i >= n = { scopeStmts: stmts, afterStmts: [] }
    | otherwise = case Array.index stmts i of
        Just (GoRaw { text }) ->
          let t = String.trim text
          in
            if t == "{" then go (i + 1) (depth + 1)
            else if t == "}" then
              if depth == 0 then
                { scopeStmts: Array.take i stmts, afterStmts: Array.drop i stmts }
              else go (i + 1) (depth - 1)
            else if t == "} }" then
              if depth <= 1 then
                { scopeStmts: Array.take i stmts, afterStmts: Array.drop i stmts }
              else go (i + 1) (depth - 2)
            else go (i + 1) depth
        _ -> go (i + 1) depth
