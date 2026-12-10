module Gopurs.Opt.Linear.SlabLoops.Hoist
  ( RslabEntry
  , addForwardingWrappers
  , filterByMask
  , hoistRslabInDecl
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
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol, generated)
import Gopurs.Opt.Linear.SlabLoops.Core (hasAnyLoop, isEffectFree)
import Gopurs.Opt.Linear.SlabLoops.Purity (canResetHoistedRslab, exprMentionsIdent)

type RslabEntry =
  { arity :: Int
  , rslabSym :: GoSymbol
  , structTypeStr :: String
  , structInit :: String
  , hoistInit :: String
  , liveMask :: Array Boolean
  , numStructSlabs :: Int
  , numSliceSlabs :: Int
  , allowReset :: Boolean
  }
type HoistCtx =
  { entries :: Map String RslabEntry
  , pureFns :: Set String
  , readOnlyScalarFns :: Set String
  , scalarPureFns :: Set String
  }
-- | Hoist stack-allocated `__rslab` buffers outside synchronous `GoFor` and
-- | `GoForRange` loops that directly call module-level `rslab` entry wrappers.
-- | Amortizes geometric slab growth across loop iterations while keeping
-- | escaping closures isolated (each loop inside an escaping closure hoists
-- | its own slab buffer). When iteration-local escape analysis proves that
-- | pointers allocated from a hoisted slab never outlive the loop iteration,
-- | resets the slab bump indices at the start of each iteration to reuse the
-- | warmed backing buffers in O(1) with zero per-iteration heap growth.
hoistRslabInDecl :: HoistCtx -> GoDecl -> GoDecl
hoistRslabInDecl ctx = case _ of
  GoFunctionDecl fn ->
    let r = hoistExpr ctx 0 fn.body
    in GoFunctionDecl (fn { body = r.expr })
  GoCachedValue binding ->
    let r = hoistExpr ctx 0 binding.expression
    in GoCachedValue (binding { expression = r.expr })
  other -> other
type HoistLoopState =
  { nextId :: Int
  , byType :: Map String String
  , order :: Array { varName :: String, info :: RslabEntry }
  }
hoistExpr :: HoistCtx -> Int -> GoExpr -> { nextId :: Int, expr :: GoExpr }
hoistExpr ctx nextId0 expr = case expr of
  GoFor label body ->
    hoistLoop ctx nextId0 (\b -> GoFor label b) body
  GoForRange header body ->
    hoistLoop ctx nextId0 (\b -> GoForRange header b) body
  GoBlock stmts ->
    let r = hoistExprs ctx nextId0 stmts
    in { nextId: r.nextId, expr: GoBlock r.exprs }
  GoIfElse c y n ->
    let
      rc = hoistExpr ctx nextId0 c
      ry = hoistExprs ctx rc.nextId y
      rn = hoistExprs ctx ry.nextId n
    in { nextId: rn.nextId, expr: GoIfElse rc.expr ry.exprs rn.exprs }
  GoReturn e ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoReturn r.expr }
  GoAssign k e ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoAssign k r.expr }
  GoMutate k e ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoMutate k r.expr }
  GoCall fn args ->
    let
      rf = hoistExpr ctx nextId0 fn
      ra = hoistExprs ctx rf.nextId args
    in { nextId: ra.nextId, expr: GoCall rf.expr ra.exprs }
  GoTypeApply fn tys ->
    let r = hoistExpr ctx nextId0 fn
    in { nextId: r.nextId, expr: GoTypeApply r.expr tys }
  GoSelector e f ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoSelector r.expr f }
  GoFuncBlock ps body rt ->
    let r = hoistExprs ctx nextId0 body
    in { nextId: r.nextId, expr: GoFuncBlock ps r.exprs rt }
  GoFuncLit ps body ret rt ->
    let
      rb = hoistExprs ctx nextId0 body
      rr = hoistExpr ctx rb.nextId ret
    in { nextId: rr.nextId, expr: GoFuncLit ps rb.exprs rr.expr rt }
  GoConstructor tag sym tys args ->
    let r = hoistExprs ctx nextId0 args
    in { nextId: r.nextId, expr: GoConstructor tag sym tys r.exprs }
  GoConstructorDict tag args ->
    let r = hoistExprs ctx nextId0 args
    in { nextId: r.nextId, expr: GoConstructorDict tag r.exprs }
  GoConstructorAccess e sym tys i b ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoConstructorAccess r.expr sym tys i b }
  GoBoxStructPointer h e ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoBoxStructPointer h r.expr }
  GoBoxIntArray e ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoBoxIntArray r.expr }
  GoUnboxIntArray e ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoUnboxIntArray r.expr }
  GoFreshFilterArray e ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoFreshFilterArray r.expr }
  GoStructValue n tys args ->
    let r = hoistExprs ctx nextId0 args
    in { nextId: r.nextId, expr: GoStructValue n tys r.exprs }
  GoRecordDict ty props ->
    let r = hoistPropsStr ctx nextId0 props
    in { nextId: r.nextId, expr: GoRecordDict ty r.props }
  GoRecordUpdateNative ty orig props ->
    let
      ro = hoistExpr ctx nextId0 orig
      rp = hoistPropsStr ctx ro.nextId props
    in { nextId: rp.nextId, expr: GoRecordUpdateNative ty ro.expr rp.props }
  GoRecordUpdateDict orig props ->
    let
      ro = hoistExpr ctx nextId0 orig
      rp = hoistPropsStr ctx ro.nextId props
    in { nextId: rp.nextId, expr: GoRecordUpdateDict ro.expr rp.props }
  GoRecordUpdateStatic orig sz u1 u2 ->
    let
      ro = hoistExpr ctx nextId0 orig
      ru1 = hoistPropsInt ctx ro.nextId u1
      ru2 = hoistPropsStr ctx ru1.nextId u2
    in { nextId: ru2.nextId, expr: GoRecordUpdateStatic ro.expr sz ru1.props ru2.props }
  GoRecordAccess e f ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoRecordAccess r.expr f }
  GoStructAccess e f ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoStructAccess r.expr f }
  GoRecordFieldAccess e f ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoRecordFieldAccess r.expr f }
  GoRecordAccessStatic e sz idx ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoRecordAccessStatic r.expr sz idx }
  GoBinOp op l r ->
    let
      rl = hoistExpr ctx nextId0 l
      rr = hoistExpr ctx rl.nextId r
    in { nextId: rr.nextId, expr: GoBinOp op rl.expr rr.expr }
  GoPrefixOp op e ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoPrefixOp op r.expr }
  GoTypeAssertion e ty ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoTypeAssertion r.expr ty }
  GoIndex e i ->
    let
      re = hoistExpr ctx nextId0 e
      ri = hoistExpr ctx re.nextId i
    in { nextId: ri.nextId, expr: GoIndex re.expr ri.expr }
  GoIIFE k b body ->
    let
      rb = hoistExpr ctx nextId0 b
      rbody = hoistExpr ctx rb.nextId body
    in { nextId: rbody.nextId, expr: GoIIFE k rb.expr rbody.expr }
  GoLetRec binds body ->
    let
      rb = hoistPropsStr ctx nextId0 binds
      rbody = hoistExpr ctx rb.nextId body
    in { nextId: rbody.nextId, expr: GoLetRec rb.props rbody.expr }
  GoBranch bs d ->
    let
      step acc (Tuple c v) =
        let
          rc = hoistExpr ctx acc.nextId c
          rv = hoistExpr ctx rc.nextId v
        in { nextId: rv.nextId, items: Array.snoc acc.items (Tuple rc.expr rv.expr) }
      rbs = foldl step { nextId: nextId0, items: [] } bs
      rd = hoistExpr ctx rbs.nextId d
    in { nextId: rd.nextId, expr: GoBranch rbs.items rd.expr }
  other ->
    { nextId: nextId0, expr: other }
hoistExprs :: HoistCtx -> Int -> Array GoExpr -> { nextId :: Int, exprs :: Array GoExpr }
hoistExprs ctx nextId0 = foldl
  (\acc e ->
    let r = hoistExpr ctx acc.nextId e
    in { nextId: r.nextId, exprs: Array.snoc acc.exprs r.expr })
  { nextId: nextId0, exprs: [] }
hoistPropsStr :: HoistCtx -> Int -> Array (Tuple String GoExpr) -> { nextId :: Int, props :: Array (Tuple String GoExpr) }
hoistPropsStr ctx nextId0 = foldl
  (\acc (Tuple k v) ->
    let r = hoistExpr ctx acc.nextId v
    in { nextId: r.nextId, props: Array.snoc acc.props (Tuple k r.expr) })
  { nextId: nextId0, props: [] }
hoistPropsInt :: HoistCtx -> Int -> Array (Tuple Int GoExpr) -> { nextId :: Int, props :: Array (Tuple Int GoExpr) }
hoistPropsInt ctx nextId0 = foldl
  (\acc (Tuple k v) ->
    let r = hoistExpr ctx acc.nextId v
    in { nextId: r.nextId, props: Array.snoc acc.props (Tuple k r.expr) })
  { nextId: nextId0, props: [] }
hoistLoop :: HoistCtx -> Int -> (Array GoExpr -> GoExpr) -> Array GoExpr -> { nextId :: Int, expr :: GoExpr }
hoistLoop ctx nextId0 mkLoop body =
  let
    st0 = { nextId: nextId0, byType: Map.empty, order: [] }
    res = rewriteSyncStmts ctx st0 body
  in
    if Array.null res.st.order then
      { nextId: res.st.nextId, expr: mkLoop res.stmts }
    else
      let
        decls = map (\h -> rawGo (h.varName <> " := " <> h.info.structTypeStr <> "{" <> h.info.hoistInit <> "}")) res.st.order
        resetStmts = Array.concatMap
          (\h ->
            if h.info.allowReset && canResetHoistedRslab ctx.pureFns ctx.readOnlyScalarFns ctx.scalarPureFns h.varName res.stmts then
              (if h.info.numStructSlabs > 0 then
                map (\i -> rawGo (h.varName <> ".I" <> show i <> " = 0")) (Array.range 0 (h.info.numStructSlabs - 1))
              else [])
              <> (if h.info.numSliceSlabs > 0 then
                map (\i -> rawGo (h.varName <> ".Sli" <> show i <> " = 0")) (Array.range 0 (h.info.numSliceSlabs - 1))
              else [])
            else [])
          res.st.order
      in
        { nextId: res.st.nextId, expr: GoBlock (decls <> [ mkLoop (resetStmts <> res.stmts) ]) }
rewriteSyncStmts :: HoistCtx -> HoistLoopState -> Array GoExpr -> { st :: HoistLoopState, stmts :: Array GoExpr }
rewriteSyncStmts ctx st0 = foldl
  (\acc s ->
    let r = rewriteSyncExpr ctx acc.st s
    in { st: r.st, stmts: Array.snoc acc.stmts r.expr })
  { st: st0, stmts: [] }
rewriteSyncPropsStr :: HoistCtx -> HoistLoopState -> Array (Tuple String GoExpr) -> { st :: HoistLoopState, props :: Array (Tuple String GoExpr) }
rewriteSyncPropsStr ctx st0 = foldl
  (\acc (Tuple k v) ->
    let r = rewriteSyncExpr ctx acc.st v
    in { st: r.st, props: Array.snoc acc.props (Tuple k r.expr) })
  { st: st0, props: [] }
rewriteSyncPropsInt :: HoistCtx -> HoistLoopState -> Array (Tuple Int GoExpr) -> { st :: HoistLoopState, props :: Array (Tuple Int GoExpr) }
rewriteSyncPropsInt ctx st0 = foldl
  (\acc (Tuple k v) ->
    let r = rewriteSyncExpr ctx acc.st v
    in { st: r.st, props: Array.snoc acc.props (Tuple k r.expr) })
  { st: st0, props: [] }
allocHoistedVar :: HoistLoopState -> RslabEntry -> { st :: HoistLoopState, varName :: String }
allocHoistedVar st info = case Map.lookup info.structTypeStr st.byType of
  Just varName ->
    let
      order' = map
        (\h -> if h.varName == varName then h { info = h.info { allowReset = h.info.allowReset && info.allowReset } } else h)
        st.order
    in { st: st { order = order' }, varName }
  Nothing ->
    let
      varName = "__rslab_h_" <> show st.nextId
      st1 =
        { nextId: st.nextId + 1
        , byType: Map.insert info.structTypeStr varName st.byType
        , order: Array.snoc st.order { varName, info }
        }
    in { st: st1, varName }
rewriteSyncExpr :: HoistCtx -> HoistLoopState -> GoExpr -> { st :: HoistLoopState, expr :: GoExpr }
rewriteSyncExpr ctx st0 expr = case expr of
  GoCall (GoRef (SymbolReference sym)) args
    | Just info <- Map.lookup sym.name ctx.entries
    , Array.length args == info.arity
    , droppedArgsEffectFree info.liveMask args ->
        let
          ra = rewriteSyncStmts ctx st0 (filterByMask info.liveMask args)
          alloc = allocHoistedVar ra.st info
        in
          { st: alloc.st
          , expr: GoCall (GoRef (SymbolReference info.rslabSym)) (Array.snoc ra.stmts (rawGo ("&" <> alloc.varName)))
          }
  GoCall (GoFuncBlock [] body rt) [] ->
    let rb = rewriteSyncStmts ctx st0 body
    in { st: rb.st, expr: GoCall (GoFuncBlock [] rb.stmts rt) [] }
  GoCall (GoFuncLit [] body ret rt) [] ->
    let
      rb = rewriteSyncStmts ctx st0 body
      rr = rewriteSyncExpr ctx rb.st ret
    in { st: rr.st, expr: GoCall (GoFuncLit [] rb.stmts rr.expr rt) [] }
  -- Escaping closures: never share the outer loop's slab; optimize inner loops independently.
  GoFuncBlock ps body rt ->
    let r = hoistExprs ctx st0.nextId body
    in { st: st0 { nextId = r.nextId }, expr: GoFuncBlock ps r.exprs rt }
  GoFuncLit ps body ret rt ->
    let
      rb = hoistExprs ctx st0.nextId body
      rr = hoistExpr ctx rb.nextId ret
    in { st: st0 { nextId = rr.nextId }, expr: GoFuncLit ps rb.exprs rr.expr rt }
  GoLetRec binds body ->
    let
      rb = hoistPropsStr ctx st0.nextId binds
      rbody = rewriteSyncExpr ctx (st0 { nextId = rb.nextId }) body
    in { st: rbody.st, expr: GoLetRec rb.props rbody.expr }
  GoCall fn args ->
    let
      rf = rewriteSyncExpr ctx st0 fn
      ra = rewriteSyncStmts ctx rf.st args
    in { st: ra.st, expr: GoCall rf.expr ra.stmts }
  GoTypeApply fn tys ->
    let r = rewriteSyncExpr ctx st0 fn
    in { st: r.st, expr: GoTypeApply r.expr tys }
  GoSelector e f ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoSelector r.expr f }
  GoBlock stmts ->
    let r = rewriteSyncStmts ctx st0 stmts
    in { st: r.st, expr: GoBlock r.stmts }
  GoFor label inner ->
    let r = rewriteSyncStmts ctx st0 inner
    in { st: r.st, expr: GoFor label r.stmts }
  GoForRange header inner ->
    let r = rewriteSyncStmts ctx st0 inner
    in { st: r.st, expr: GoForRange header r.stmts }
  GoIfElse c y n ->
    let
      rc = rewriteSyncExpr ctx st0 c
      ry = rewriteSyncStmts ctx rc.st y
      rn = rewriteSyncStmts ctx ry.st n
    in { st: rn.st, expr: GoIfElse rc.expr ry.stmts rn.stmts }
  GoReturn e ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoReturn r.expr }
  GoAssign k e ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoAssign k r.expr }
  GoMutate k e ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoMutate k r.expr }
  GoConstructor tag sym tys args ->
    let r = rewriteSyncStmts ctx st0 args
    in { st: r.st, expr: GoConstructor tag sym tys r.stmts }
  GoConstructorDict tag args ->
    let r = rewriteSyncStmts ctx st0 args
    in { st: r.st, expr: GoConstructorDict tag r.stmts }
  GoConstructorAccess e sym tys i b ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoConstructorAccess r.expr sym tys i b }
  GoBoxStructPointer h e ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoBoxStructPointer h r.expr }
  GoBoxIntArray e ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoBoxIntArray r.expr }
  GoUnboxIntArray e ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoUnboxIntArray r.expr }
  GoFreshFilterArray e ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoFreshFilterArray r.expr }
  GoStructValue n tys args ->
    let r = rewriteSyncStmts ctx st0 args
    in { st: r.st, expr: GoStructValue n tys r.stmts }
  GoRecordDict ty props ->
    let r = rewriteSyncPropsStr ctx st0 props
    in { st: r.st, expr: GoRecordDict ty r.props }
  GoRecordUpdateNative ty orig props ->
    let
      ro = rewriteSyncExpr ctx st0 orig
      rp = rewriteSyncPropsStr ctx ro.st props
    in { st: rp.st, expr: GoRecordUpdateNative ty ro.expr rp.props }
  GoRecordUpdateDict orig props ->
    let
      ro = rewriteSyncExpr ctx st0 orig
      rp = rewriteSyncPropsStr ctx ro.st props
    in { st: rp.st, expr: GoRecordUpdateDict ro.expr rp.props }
  GoRecordUpdateStatic orig sz u1 u2 ->
    let
      ro = rewriteSyncExpr ctx st0 orig
      ru1 = rewriteSyncPropsInt ctx ro.st u1
      ru2 = rewriteSyncPropsStr ctx ru1.st u2
    in { st: ru2.st, expr: GoRecordUpdateStatic ro.expr sz ru1.props ru2.props }
  GoRecordAccess e f ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoRecordAccess r.expr f }
  GoStructAccess e f ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoStructAccess r.expr f }
  GoRecordFieldAccess e f ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoRecordFieldAccess r.expr f }
  GoRecordAccessStatic e sz idx ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoRecordAccessStatic r.expr sz idx }
  GoBinOp op l r ->
    let
      rl = rewriteSyncExpr ctx st0 l
      rr = rewriteSyncExpr ctx rl.st r
    in { st: rr.st, expr: GoBinOp op rl.expr rr.expr }
  GoPrefixOp op e ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoPrefixOp op r.expr }
  GoTypeAssertion e ty ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoTypeAssertion r.expr ty }
  GoIndex e i ->
    let
      re = rewriteSyncExpr ctx st0 e
      ri = rewriteSyncExpr ctx re.st i
    in { st: ri.st, expr: GoIndex re.expr ri.expr }
  GoIIFE k b body ->
    let
      rb = rewriteSyncExpr ctx st0 b
      rbody = rewriteSyncExpr ctx rb.st body
    in { st: rbody.st, expr: GoIIFE k rb.expr rbody.expr }
  GoBranch bs d ->
    let
      step acc (Tuple c v) =
        let
          rc = rewriteSyncExpr ctx acc.st c
          rv = rewriteSyncExpr ctx rc.st v
        in { st: rv.st, items: Array.snoc acc.items (Tuple rc.expr rv.expr) }
      rbs = foldl step { st: st0, items: [] } bs
      rd = rewriteSyncExpr ctx rbs.st d
    in { st: rd.st, expr: GoBranch rbs.items rd.expr }
  other ->
    { st: st0, expr: other }
filterByMask :: forall a. Array Boolean -> Array a -> Array a
filterByMask mask xs =
  Array.mapMaybe (\(Tuple keep x) -> if keep then Just x else Nothing) (Array.zip mask xs)
droppedArgsEffectFree :: Array Boolean -> Array GoExpr -> Boolean
droppedArgsEffectFree mask args =
  Array.all (\(Tuple keep arg) -> keep || isEffectFree arg) (Array.zip mask args)
-- | For non-recursive, loop-free module wrapper functions (e.g. `runParser`,
-- | `evalState`) that synchronously forward to a single `rslab` SCC, emit a
-- | companion `<fn>___gopurs_rslab` forwarding `__rslab` so outer loops calling
-- | the wrapper can hoist `__rslab` across iterations.
addForwardingWrappers
  :: String
  -> Set String
  -> Map String RslabEntry
  -> Array GoDecl
  -> { decls :: Array GoDecl, entries :: Map String RslabEntry }
addForwardingWrappers modNameStr allFnNames entries0 decls0 =
  go 4 entries0 decls0
  where
  go remaining entries decls =
    let
      res = foldl step { decls: [], entries } decls
    in
      if remaining <= 1 || Map.size res.entries == Map.size entries then
        res
      else
        go (remaining - 1) res.entries res.decls

  step acc decl = case decl of
    GoFunctionDecl fn
      | fn.name.owner == ("generated/" <> modNameStr)
      , not (Map.member fn.name.name acc.entries)
      , String.stripSuffix (Pattern "___gopurs_rslab") fn.name.name == Nothing
      , not (Set.member (fn.name.name <> "___gopurs_rslab") allFnNames)
      , not (Array.any (\(Tuple p _) -> p == "__rslab") fn.params)
      , not (exprMentionsIdent fn.name.name fn.body)
      , not (hasAnyLoop fn.body) || isScalarResultType fn.result ->
          case tryBuildForwardingWrapper modNameStr acc.entries fn of
            Nothing -> acc { decls = Array.snoc acc.decls decl }
            Just fw ->
              { decls: acc.decls <> [ fw.rslabDecl, decl ]
              , entries: Map.insert fn.name.name fw.entry acc.entries
              }
    _ -> acc { decls = Array.snoc acc.decls decl }
tryBuildForwardingWrapper
  :: String
  -> Map String RslabEntry
  -> { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr }
  -> Maybe { rslabDecl :: GoDecl, entry :: RslabEntry }
tryBuildForwardingWrapper modNameStr entries fn =
  let
    st0 = { nextId: 0, byType: Map.empty, order: [] }
    res = rewriteSyncExpr { entries, pureFns: Set.empty, readOnlyScalarFns: Set.empty, scalarPureFns: Set.empty } st0 fn.body
  in
    case res.st.order of
      [ single ] ->
        let
          -- Replace `&__rslab_h_0` with `__rslab` (forwarded pointer parameter).
          fwdBody = replaceHoistedAddrWithRslab single.varName res.expr
          liveMask = map (\(Tuple p _) -> p /= "_" && exprMentionsIdent p fwdBody) fn.params
          rslabSym = generated modNameStr (fn.name.name <> "___gopurs_rslab")
          rslabParamTy = TypeInterface ("*" <> single.info.structTypeStr)
          rslabParams = Array.snoc (filterByMask liveMask fn.params) (Tuple "__rslab" rslabParamTy)
          rslabDecl = GoFunctionDecl
            { name: rslabSym
            , params: rslabParams
            , result: fn.result
            , body: fwdBody
            }
          entry =
            { arity: Array.length fn.params
            , rslabSym
            , structTypeStr: single.info.structTypeStr
            , structInit: single.info.structInit
            , hoistInit: single.info.hoistInit
            , liveMask
            , numStructSlabs: single.info.numStructSlabs
            , numSliceSlabs: single.info.numSliceSlabs
            , allowReset: single.info.allowReset || isScalarResultType fn.result
            }
        in
          Just { rslabDecl, entry }
      _ -> Nothing

isScalarResultType :: GoType -> Boolean
isScalarResultType = case _ of
  TypeInt64 -> true
  TypeFloat64 -> true
  TypeBool -> true
  _ -> false
replaceHoistedAddrWithRslab :: String -> GoExpr -> GoExpr
replaceHoistedAddrWithRslab varName = go
  where
  targetText = "&" <> varName
  go :: GoExpr -> GoExpr
  go = case _ of
    GoRaw { text } | text == targetText -> GoVar "__rslab"
    GoBlock stmts -> GoBlock (map go stmts)
    GoReturn e -> GoReturn (go e)
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    GoCall (GoFuncBlock [] body rt) [] -> GoCall (GoFuncBlock [] (map go body) rt) []
    GoCall (GoFuncLit [] body ret rt) [] -> GoCall (GoFuncLit [] (map go body) (go ret) rt) []
    GoCall f args -> GoCall (go f) (map go args)
    GoTypeApply f tys -> GoTypeApply (go f) tys
    GoSelector e f -> GoSelector (go e) f
    GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
    GoFor lbl inner -> GoFor lbl (map go inner)
    GoForRange h inner -> GoForRange h (map go inner)
    GoFuncBlock ps body rt -> GoFuncBlock ps body rt
    GoFuncLit ps body ret rt -> GoFuncLit ps body ret rt
    GoConstructor tag sym tys args -> GoConstructor tag sym tys (map go args)
    GoConstructorDict tag args -> GoConstructorDict tag (map go args)
    GoConstructorAccess e sym tys i b -> GoConstructorAccess (go e) sym tys i b
    GoBoxStructPointer h e -> GoBoxStructPointer h (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    GoRecordDict ty props -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (go v)) props)
    GoRecordUpdateNative ty orig props -> GoRecordUpdateNative ty (go orig) (map (\(Tuple k v) -> Tuple k (go v)) props)
    GoRecordUpdateDict orig props -> GoRecordUpdateDict (go orig) (map (\(Tuple k v) -> Tuple k (go v)) props)
    GoRecordUpdateStatic orig sz u1 u2 ->
      GoRecordUpdateStatic (go orig) sz (map (\(Tuple k v) -> Tuple k (go v)) u1) (map (\(Tuple k v) -> Tuple k (go v)) u2)
    GoRecordAccess e f -> GoRecordAccess (go e) f
    GoStructAccess e f -> GoStructAccess (go e) f
    GoRecordFieldAccess e f -> GoRecordFieldAccess (go e) f
    GoRecordAccessStatic e sz idx -> GoRecordAccessStatic (go e) sz idx
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoIndex e i -> GoIndex (go e) (go i)
    GoIIFE k b body -> GoIIFE k (go b) (go body)
    GoLetRec binds body -> GoLetRec binds (go body)
    GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (go c) (go v)) bs) (go d)
    other -> other
