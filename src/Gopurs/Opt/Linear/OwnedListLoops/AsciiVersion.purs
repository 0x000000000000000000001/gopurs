module Gopurs.Opt.Linear.OwnedListLoops.AsciiVersion
  ( AnalyzedDecl
  , propagateAsciiDecls
  , versionAsciiLoops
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
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)
import Gopurs.Ast.Walk (foldGoExprChildren)
import Gopurs.Opt.Linear.OwnedListLoops.AsciiHoist (isAsciiSlicePreservingBody, rewriteCallerAsciiSplit)
import Gopurs.Opt.Linear.OwnedListLoops.AsciiVersion.DominatedChars (SimpleStringPred, collectSimpleStringPredicates, simplifyAsciiTrue, versionAsciiExpr)
import Gopurs.Opt.Linear.OwnedListLoops.Common (AsciiHoistResult, prependStmts, suffixAllLocalLabels)
import Gopurs.Opt.Linear.OwnedListLoops.SpanFastScan as SpanFastScan

type AnalyzedDecl =
  { decl :: GoDecl
  , ascii :: Maybe
      { name :: GoSymbol
      , params :: Array (Tuple String GoType)
      , result :: GoType
      , hoisted :: AsciiHoistResult
      }
  }

type AsciiTarget =
  { asciiSym :: GoSymbol
  , arity :: Int
  , hoistParamIndices :: Array Int
  , hoistParams :: Array String
  }

type WrapperTarget =
  { target :: AsciiTarget
  , fn :: { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType }
  , calleeAsciiSym :: GoSymbol
  , callArgs :: Array GoExpr
  }

type CallerSplitResult =
  { param :: String
  , fastBody :: GoExpr
  , used :: Set String
  }

type RewrittenDecl =
  { item :: AnalyzedDecl
  , rewrittenBody :: Maybe GoExpr
  , callerSplit :: Maybe CallerSplitResult
  , used :: Set String
  }

type BorrowHoistState =
  { nextId :: Int
  , decls :: Array GoExpr
  , byKey :: Map String String
  }

type AsciiCallRewrite =
  { expr :: GoExpr
  , used :: Set String
  }

propagateAsciiDecls :: Array AnalyzedDecl -> Array GoDecl
propagateAsciiDecls analyzed =
  let
    allFnNames :: Set String
    allFnNames = Set.fromFoldable $ Array.mapMaybe
      (\item -> case item.decl of
        GoFunctionDecl fn -> Just fn.name.name
        _ -> Nothing)
      analyzed

    directTargets :: Map String AsciiTarget
    directTargets = collectDirectAsciiTargets allFnNames analyzed

    wrapperTargets :: Map String WrapperTarget
    wrapperTargets = collectWrapperAsciiTargets allFnNames directTargets analyzed

    asciiTargets :: Map String AsciiTarget
    asciiTargets = Map.union directTargets (map _.target wrapperTargets)

    predMap :: Map String SimpleStringPred
    predMap = collectSimpleStringPredicates (map _.decl analyzed)

    asciiSliceTargets :: Set String
    asciiSliceTargets = collectAsciiSliceTargets predMap directTargets analyzed
  in
    if Map.isEmpty asciiTargets then
      map _.decl analyzed
    else
      let
        rewritten :: Array RewrittenDecl
        rewritten = map (rewriteCandidateDecl asciiTargets asciiSliceTargets wrapperTargets) analyzed

        usedDirectly :: Set String
        usedDirectly = foldl (\acc r -> Set.union acc r.used) Set.empty rewritten

        -- If a wrapper is used, its underlying direct target is also used.
        usedTargets :: Set String
        usedTargets = foldl
          (\acc wName -> case Map.lookup wName wrapperTargets of
            Just w | Set.member wName acc ->
              case String.stripSuffix (Pattern "___gopurs_ascii") w.calleeAsciiSym.name of
                Just origCallee -> Set.insert origCallee acc
                Nothing -> acc
            _ -> acc)
          usedDirectly
          (Array.fromFoldable usedDirectly)
      in
        if Set.isEmpty usedTargets then
          map _.decl analyzed
        else
          Array.concatMap (emitPropagatedDecl predMap asciiTargets wrapperTargets usedTargets) rewritten

collectDirectAsciiTargets :: Set String -> Array AnalyzedDecl -> Map String AsciiTarget
collectDirectAsciiTargets allFnNames analyzed =
  Map.fromFoldable $ Array.mapMaybe
    (\item -> do
      a <- item.ascii
      if String.stripSuffix (Pattern "___gopurs_ascii") a.name.name /= Nothing
        || Set.member (a.name.name <> "___gopurs_ascii") allFnNames
        || Array.any (\(Tuple p _) -> String.stripPrefix (Pattern "__ascii_") p /= Nothing) a.params then
        Nothing
      else do
        indices <- traverse (\p -> Array.findIndex (\(Tuple name _) -> name == p) a.params) a.hoisted.hoistParams
        Just $ Tuple a.name.name
          { asciiSym: a.name { name = a.name.name <> "___gopurs_ascii" }
          , arity: Array.length a.params
          , hoistParamIndices: indices
          , hoistParams: a.hoisted.hoistParams
          })
    analyzed

-- | Recognize 1-line forwarding wrappers (`func F(ps...) { return G(args...) }`)
-- | where `G` is in `directTargets` (e.g. MutualTailRec SCC wrappers).
collectWrapperAsciiTargets :: Set String -> Map String AsciiTarget -> Array AnalyzedDecl -> Map String WrapperTarget
collectWrapperAsciiTargets allFnNames directTargets analyzed =
  Map.fromFoldable $ Array.mapMaybe
    (\item -> case item.decl of
      GoFunctionDecl fn
        | not (Map.member fn.name.name directTargets)
        , String.stripSuffix (Pattern "___gopurs_ascii") fn.name.name == Nothing
        , not (Set.member (fn.name.name <> "___gopurs_ascii") allFnNames) ->
            let
              retCall = case fn.body of
                GoReturn (GoCall (GoRef (SymbolReference sym)) args) -> Just { sym, args }
                GoBlock [ GoReturn (GoCall (GoRef (SymbolReference sym)) args) ] -> Just { sym, args }
                _ -> Nothing
            in do
              { sym, args } <- retCall
              calleeTgt <- Map.lookup sym.name directTargets
              if Array.length args /= calleeTgt.arity then Nothing else pure unit
              mapped <- traverse
                (\cIdx -> do
                  arg <- Array.index args cIdx
                  pName <- case arg of
                    GoVar v -> Just v
                    _ -> Nothing
                  pIdx <- Array.findIndex (\(Tuple nm _) -> nm == pName) fn.params
                  Just (Tuple pIdx pName))
                calleeTgt.hoistParamIndices
              Just $ Tuple fn.name.name
                { target:
                    { asciiSym: fn.name { name = fn.name.name <> "___gopurs_ascii" }
                    , arity: Array.length fn.params
                    , hoistParamIndices: map fst mapped
                    , hoistParams: map snd mapped
                    }
                , fn: { name: fn.name, params: fn.params, result: fn.result }
                , calleeAsciiSym: calleeTgt.asciiSym
                , callArgs: args
                }
      _ -> Nothing)
    analyzed

collectAsciiSliceTargets :: Map String SimpleStringPred -> Map String AsciiTarget -> Array AnalyzedDecl -> Set String
collectAsciiSliceTargets predMap directTargets analyzed =
  Set.fromFoldable $ Array.mapMaybe
    (\item -> do
      a <- item.ascii
      if Map.member a.name.name directTargets then
        let
          asciiVarSet = Set.fromFoldable (map (\p -> "__ascii_" <> p) a.hoisted.hoistParams)
          simplified = simplifyAsciiTrue predMap asciiVarSet a.hoisted.bodyNoPreamble
        in if isAsciiSlicePreservingBody a.params a.hoisted.hoistParams a.result simplified then
             Just a.name.name
           else Nothing
      else Nothing)
    analyzed

rewriteCandidateDecl
  :: Map String AsciiTarget
  -> Set String
  -> Map String WrapperTarget
  -> AnalyzedDecl
  -> RewrittenDecl
rewriteCandidateDecl asciiTargets asciiSliceTargets wrapperTargets item = case item.ascii of
  Just a ->
    let r = rewriteAsciiCalls asciiTargets a.hoisted.knownAscii a.hoisted.bodyNoPreamble
    in { item, rewrittenBody: Just r.expr, callerSplit: Nothing, used: r.used }
  Nothing ->
    case item.decl of
      GoFunctionDecl fn | not (Map.member fn.name.name wrapperTargets) ->
        case rewriteCallerAsciiSplit asciiTargets asciiSliceTargets fn.params fn.body of
          Just cs -> { item, rewrittenBody: Nothing, callerSplit: Just cs, used: cs.used }
          Nothing -> { item, rewrittenBody: Nothing, callerSplit: Nothing, used: Set.empty }
      _ -> { item, rewrittenBody: Nothing, callerSplit: Nothing, used: Set.empty }

buildAsciiGuard :: Array String -> { asciiCond :: GoExpr, falseDecls :: Array GoExpr }
buildAsciiGuard hoistParams =
  let
    asciiChecks = map (\p -> rawGo ("gopurs_runtime.StringIsASCIIFast(" <> p <> ")")) hoistParams
    asciiCond = case Array.uncons asciiChecks of
      Just { head, tail } -> foldl (GoBinOp "&&") head tail
      Nothing -> rawGo "false"
    falseDecls = Array.concatMap
      (\p ->
        [ rawGo ("__ascii_" <> p <> " := false")
        , rawGo ("_ = __ascii_" <> p)
        ])
      hoistParams
  in { asciiCond, falseDecls }

emitPropagatedDecl
  :: Map String SimpleStringPred
  -> Map String AsciiTarget
  -> Map String WrapperTarget
  -> Set String
  -> RewrittenDecl
  -> Array GoDecl
emitPropagatedDecl predMap asciiTargets wrapperTargets usedTargets r =
  case r.item.ascii, r.rewrittenBody of
    Just a, Just bodyNoPreamble ->
      case Map.lookup a.name.name asciiTargets of
        Just target | Set.member a.name.name usedTargets ->
          let
            asciiVarSet = Set.fromFoldable (map (\p -> "__ascii_" <> p) a.hoisted.hoistParams)
            -- Pure ASCII-specialized companion: no bool flag params, no `if __ascii_p`
            -- branches, and no UTF-16 `StringCharAtCU` / `CharCode` fallback bloat.
            companionDecl = GoFunctionDecl
              { name: target.asciiSym
              , params: a.params
              , result: a.result
              , body: simplifyAsciiTrue predMap asciiVarSet bodyNoPreamble
              }
            wrapperParams = Array.mapWithIndex
              (\i (Tuple p ty) -> Tuple (if p == "_" then "__ascii_arg_" <> show i else p) ty)
              a.params
            wrapperArgs = map (GoVar <<< fst) wrapperParams
            { asciiCond, falseDecls } = buildAsciiGuard a.hoisted.hoistParams
            fallbackStmts = case suffixAllLocalLabels "__fb" a.hoisted.bodyNoPreamble of
              GoBlock stmts -> stmts
              other -> [ other ]
            wrapperDecl = GoFunctionDecl
              { name: a.name
              , params: wrapperParams
              , result: a.result
              , body: GoBlock
                  ([ GoIfElse asciiCond [ GoReturn (GoCall (GoRef (SymbolReference target.asciiSym)) wrapperArgs) ] [] ]
                    <> falseDecls
                    <> fallbackStmts)
              }
          in
            [ companionDecl, wrapperDecl ]
        _ | not (Set.isEmpty r.used) ->
          let
            asciiVarSet = Set.fromFoldable (map (\p -> "__ascii_" <> p) a.hoisted.hoistParams)
            { asciiCond, falseDecls } = buildAsciiGuard a.hoisted.hoistParams
            fastStmts = case simplifyAsciiTrue predMap asciiVarSet bodyNoPreamble of
              GoBlock stmts -> stmts
              other -> [ other ]
            fallbackStmts = case suffixAllLocalLabels "__fb" a.hoisted.bodyNoPreamble of
              GoBlock stmts -> stmts
              other -> [ other ]
          in
            [ GoFunctionDecl
                { name: a.name
                , params: a.params
                , result: a.result
                , body: GoBlock [ GoIfElse asciiCond fastStmts (falseDecls <> fallbackStmts) ]
                }
            ]
        _ ->
          [ GoFunctionDecl
              { name: a.name
              , params: a.params
              , result: a.result
              , body: prependStmts a.hoisted.preamble bodyNoPreamble
              }
          ]
    _, _ ->
      case r.item.decl of
        GoFunctionDecl fn
          | Just cs <- r.callerSplit ->
              let
                fastStmts = case cs.fastBody of
                  GoBlock ss -> ss
                  other -> [ other ]
                slowStmts = case suffixAllLocalLabels "__fb" fn.body of
                  GoBlock ss -> ss
                  other -> [ other ]
                cond = rawGo ("gopurs_runtime.StringIsASCIIFast(" <> cs.param <> ")")
              in [ GoFunctionDecl (fn { body = GoBlock [ GoIfElse cond fastStmts slowStmts ] }) ]
          | Just w <- Map.lookup fn.name.name wrapperTargets
          , Set.member fn.name.name usedTargets ->
              let
                wComp = GoFunctionDecl
                  { name: w.target.asciiSym
                  , params: w.fn.params
                  , result: w.fn.result
                  , body: GoReturn (GoCall (GoRef (SymbolReference w.calleeAsciiSym)) w.callArgs)
                  }
              in [ wComp, r.item.decl ]
        _ -> [ r.item.decl ]

-- | Post-SliceProducerFusion loop-level ASCII versioning:
-- | When a function declares one or more `__ascii_<p>` booleans and contains a
-- | `GoFor` loop that tests them inside the loop body, split the `GoFor` into
-- | `if __ascii_p1 && ... { <ASCII-specialized fast loop> } else { <UTF-16 fallback loop> }`,
-- | renaming ONLY labels defined inside the duplicated loop so outer gotos stay intact.
versionAsciiLoops :: Array GoDecl -> Array GoDecl
versionAsciiLoops decls =
  let
    predMap = collectSimpleStringPredicates decls
  in
    map (rewriteDecl predMap) decls
  where
  rewriteDecl predMap = case _ of
    GoFunctionDecl fn ->
      let
        body0 = hoistConstBorrowArrays fn.body
        body1 = hoistLoopInvariantBoxing body0
        body2 =
          if String.contains (Pattern "___gopurs_ascii") fn.name.name then
            simplifyAsciiTrue predMap Set.empty body1
          else versionAsciiExpr predMap Set.empty body1
        body3 = SpanFastScan.optimizeExpr body2
      in
        GoFunctionDecl (fn { body = body3 })
    other -> other

-- | Hoist loop-invariant `gopurs_runtime.Borrow{String,Int,Float}Array(Get_*())`
-- | calls out of enclosing `GoFor` / `GoForRange` loops (top-level pure cached
-- | getters are immutable, so hoisting avoids repeated `sync.Once` atomic loads).
hoistConstBorrowArrays :: GoExpr -> GoExpr
hoistConstBorrowArrays = goOuter 0 >>> _.expr
  where
  goOuter :: Int -> GoExpr -> { nextId :: Int, expr :: GoExpr }
  goOuter id0 = case _ of
    loop@(GoFor _ _) -> hoistLoop id0 loop
    loop@(GoForRange _ _) -> hoistLoop id0 loop
    GoBlock ss -> let r = goOuterList id0 ss in { nextId: r.nextId, expr: GoBlock r.xs }
    GoIfElse c y n ->
      let
        ry = goOuterList id0 y
        rn = goOuterList ry.nextId n
      in { nextId: rn.nextId, expr: GoIfElse c ry.xs rn.xs }
    GoFuncBlock ps ss rt -> let r = goOuterList id0 ss in { nextId: r.nextId, expr: GoFuncBlock ps r.xs rt }
    GoFuncLit ps ss ret rt ->
      let
        rs = goOuterList id0 ss
        re = goOuter rs.nextId ret
      in { nextId: re.nextId, expr: GoFuncLit ps rs.xs re.expr rt }
    GoAssign k e -> let r = goOuter id0 e in { nextId: r.nextId, expr: GoAssign k r.expr }
    GoMutate k e -> let r = goOuter id0 e in { nextId: r.nextId, expr: GoMutate k r.expr }
    GoReturn e -> let r = goOuter id0 e in { nextId: r.nextId, expr: GoReturn r.expr }
    GoCall fn args ->
      let
        rf = goOuter id0 fn
        ra = goOuterList rf.nextId args
      in { nextId: ra.nextId, expr: GoCall rf.expr ra.xs }
    other -> { nextId: id0, expr: other }

  hoistLoop id0 loop =
    let r = hoistBorrowInLoop id0 loop
    in if Array.null r.decls then { nextId: id0, expr: loop }
       else { nextId: r.nextId, expr: GoBlock (r.decls <> [ r.expr ]) }

  goOuterList id0 xs =
    foldl (\a x -> let r = goOuter a.nextId x in { nextId: r.nextId, xs: Array.snoc a.xs r.expr }) { nextId: id0, xs: [] } xs

hoistBorrowInLoop :: Int -> GoExpr -> { nextId :: Int, decls :: Array GoExpr, byKey :: Map String String, expr :: GoExpr }
hoistBorrowInLoop id0 root =
  let r = rw { nextId: id0, decls: [], byKey: Map.empty } root
  in { nextId: r.st.nextId, decls: r.st.decls, byKey: r.st.byKey, expr: r.expr }
  where
  isBorrowConst = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") bfn) [ GoCall (GoRef (SymbolReference sym)) [] ]
      | (bfn == "BorrowStringArray" || bfn == "BorrowIntArray" || bfn == "BorrowFloatArray")
      , String.stripPrefix (Pattern "Get_") sym.name /= Nothing ->
          Just (bfn <> ":" <> sym.name)
    _ -> Nothing

  wrap1 :: BorrowHoistState -> (GoExpr -> GoExpr) -> GoExpr -> { st :: BorrowHoistState, expr :: GoExpr }
  wrap1 st mk e =
    let res = rw st e
    in { st: res.st, expr: mk res.expr }

  wrapList :: BorrowHoistState -> (Array GoExpr -> GoExpr) -> Array GoExpr -> { st :: BorrowHoistState, expr :: GoExpr }
  wrapList st mk xs =
    let res = rwList st xs
    in { st: res.st, expr: mk res.xs }

  rwProps :: BorrowHoistState -> Array (Tuple String GoExpr) -> { st :: BorrowHoistState, ps :: Array (Tuple String GoExpr) }
  rwProps st ps =
    foldl (\a (Tuple k e) -> let re = rw a.st e in { st: re.st, ps: Array.snoc a.ps (Tuple k re.expr) }) { st, ps: [] } ps

  rw :: BorrowHoistState -> GoExpr -> { st :: BorrowHoistState, expr :: GoExpr }
  rw st expr = case isBorrowConst expr of
    Just key -> case Map.lookup key st.byKey of
      Just v -> { st, expr: GoVar v }
      Nothing ->
        let
          v = "__hoist_arr_" <> show st.nextId
          st' =
            { nextId: st.nextId + 1
            , decls: st.decls <> [ GoAssign v expr, GoMutate "_" (GoVar v) ]
            , byKey: Map.insert key v st.byKey
            }
        in { st: st', expr: GoVar v }
    Nothing -> case expr of
      GoBlock ss -> wrapList st GoBlock ss
      GoFor lbl ss -> wrapList st (GoFor lbl) ss
      GoForRange hdr ss -> wrapList st (GoForRange hdr) ss
      GoIfElse c y n ->
        let
          rc = rw st c
          ry = rwList rc.st y
          rn = rwList ry.st n
        in { st: rn.st, expr: GoIfElse rc.expr ry.xs rn.xs }
      GoAssign k e -> wrap1 st (GoAssign k) e
      GoMutate k e -> wrap1 st (GoMutate k) e
      GoReturn e -> wrap1 st GoReturn e
      GoCall (GoFuncBlock [] ss rt) [] ->
        let res = rwList st ss
        in { st: res.st, expr: GoCall (GoFuncBlock [] res.xs rt) [] }
      GoCall (GoFuncLit [] ss ret rt) [] ->
        let
          rs = rwList st ss
          re = rw rs.st ret
        in { st: re.st, expr: GoCall (GoFuncLit [] rs.xs re.expr rt) [] }
      GoCall fn args ->
        let
          rf = rw st fn
          ra = rwList rf.st args
        in { st: ra.st, expr: GoCall rf.expr ra.xs }
      GoBinOp op l r ->
        let
          rl = rw st l
          rr = rw rl.st r
        in { st: rr.st, expr: GoBinOp op rl.expr rr.expr }
      GoPrefixOp op e -> wrap1 st (GoPrefixOp op) e
      GoStructValue n tys args -> wrapList st (GoStructValue n tys) args
      GoRecordDict ty ps ->
        let res = rwProps st ps
        in { st: res.st, expr: GoRecordDict ty res.ps }
      GoRecordUpdateNative ty o ps ->
        let
          ro = rw st o
          rp = rwProps ro.st ps
        in { st: rp.st, expr: GoRecordUpdateNative ty ro.expr rp.ps }
      other -> { st, expr: other }

  rwList :: BorrowHoistState -> Array GoExpr -> { st :: BorrowHoistState, xs :: Array GoExpr }
  rwList st xs =
    foldl (\a x -> let r = rw a.st x in { st: r.st, xs: Array.snoc a.xs r.expr }) { st, xs: [] } xs

-- | Lazily hoist loop-invariant pure boxing calls (`BoxRec_*(x)` and
-- | `gopurs_runtime.BoxTypedSlice(x, BoxRec_*)`) out of `GoFor` / `GoForRange`
-- | loops using stack-allocated lazy-init locals before the loop and guarded
-- | init right before the consuming statement (zero evaluation on 0-trip loops
-- | or untaken branches, zero heap escape).
type BoxLicmEntry =
  { valVar :: String
  , okVar :: String
  , initExpr :: GoExpr
  }

type BoxLicmState =
  { nextId :: Int
  , entries :: Array BoxLicmEntry
  , byKey :: Map String BoxLicmEntry
  }

hoistLoopInvariantBoxing :: GoExpr -> GoExpr
hoistLoopInvariantBoxing = goOuter 0 >>> _.expr
  where
  goOuter :: Int -> GoExpr -> { nextId :: Int, expr :: GoExpr }
  goOuter id0 = case _ of
    loop@(GoFor _ _) -> hoistLoop id0 loop
    loop@(GoForRange _ _) -> hoistLoop id0 loop
    GoBlock ss -> let r = goOuterList id0 ss in { nextId: r.nextId, expr: GoBlock r.xs }
    GoIfElse c y n ->
      let
        ry = goOuterList id0 y
        rn = goOuterList ry.nextId n
      in { nextId: rn.nextId, expr: GoIfElse c ry.xs rn.xs }
    GoFuncBlock ps ss rt -> let r = goOuterList id0 ss in { nextId: r.nextId, expr: GoFuncBlock ps r.xs rt }
    GoFuncLit ps ss ret rt ->
      let
        rs = goOuterList id0 ss
        re = goOuter rs.nextId ret
      in { nextId: re.nextId, expr: GoFuncLit ps rs.xs re.expr rt }
    GoAssign k e -> let r = goOuter id0 e in { nextId: r.nextId, expr: GoAssign k r.expr }
    GoMutate k e -> let r = goOuter id0 e in { nextId: r.nextId, expr: GoMutate k r.expr }
    GoReturn e -> let r = goOuter id0 e in { nextId: r.nextId, expr: GoReturn r.expr }
    GoCall fn args ->
      let
        rf = goOuter id0 fn
        ra = goOuterList rf.nextId args
      in { nextId: ra.nextId, expr: GoCall rf.expr ra.xs }
    other -> { nextId: id0, expr: other }

  goOuterList id0 xs =
    foldl (\a x -> let r = goOuter a.nextId x in { nextId: r.nextId, xs: Array.snoc a.xs r.expr }) { nextId: id0, xs: [] } xs

  hoistLoop id0 loop =
    let
      modified = collectLoopModifiedIdents loop
      r = rwLoopStmt { nextId: id0, entries: [], byKey: Map.empty } modified loop
    in
      if Array.null r.st.entries then
        { nextId: id0, expr: loop }
      else
        let
          preDecls = Array.concatMap
            (\e ->
              [ rawGo ("var " <> e.valVar <> " gopurs_runtime.Value")
              , rawGo ("var " <> e.okVar <> " bool")
              , rawGo ("_ = " <> e.valVar)
              , rawGo ("_ = " <> e.okVar)
              ])
            r.st.entries
        in
          { nextId: r.st.nextId, expr: GoBlock (preDecls <> [ r.stmt ]) }

  matchInvariantBox :: Set String -> GoExpr -> Maybe String
  matchInvariantBox modified = case _ of
    GoCall (GoRef (SymbolReference sym)) [ GoVar x ]
      | String.stripPrefix (Pattern "BoxRec_") sym.name /= Nothing
      , x /= "_"
      , not (Set.member x modified) ->
          Just ("rec:" <> sym.name <> ":" <> x)
    GoCall (GoVar boxName) [ GoVar x ]
      | String.stripPrefix (Pattern "BoxRec_") boxName /= Nothing
      , x /= "_"
      , not (Set.member x modified) ->
          Just ("rec:" <> boxName <> ":" <> x)
    GoCall (GoSelector (GoVar "gopurs_runtime") "BoxTypedSlice") [ GoVar x, GoRef (SymbolReference sym) ]
      | String.stripPrefix (Pattern "BoxRec_") sym.name /= Nothing
      , x /= "_"
      , not (Set.member x modified) ->
          Just ("slice:" <> sym.name <> ":" <> x)
    GoCall (GoSelector (GoVar "gopurs_runtime") "BoxTypedSlice") [ GoVar x, GoVar boxName ]
      | String.stripPrefix (Pattern "BoxRec_") boxName /= Nothing
      , x /= "_"
      , not (Set.member x modified) ->
          Just ("slice:" <> boxName <> ":" <> x)
    _ -> Nothing

  rwLoopStmts :: BoxLicmState -> Set String -> Array GoExpr -> { st :: BoxLicmState, stmts :: Array GoExpr }
  rwLoopStmts st0 modified =
    foldl
      (\acc stmt ->
        let r = rwLoopStmt acc.st modified stmt
        in { st: r.st, stmts: acc.stmts <> r.pre <> [ r.stmt ] })
      { st: st0, stmts: [] }

  rwLoopStmt :: BoxLicmState -> Set String -> GoExpr -> { st :: BoxLicmState, pre :: Array GoExpr, stmt :: GoExpr }
  rwLoopStmt st modified = case _ of
    GoFor lbl ss ->
      let r = rwLoopStmts st modified ss
      in { st: r.st, pre: [], stmt: GoFor lbl r.stmts }
    GoForRange hdr ss ->
      let r = rwLoopStmts st modified ss
      in { st: r.st, pre: [], stmt: GoForRange hdr r.stmts }
    GoBlock ss ->
      let r = rwLoopStmts st modified ss
      in { st: r.st, pre: [], stmt: GoBlock r.stmts }
    GoIfElse c y n ->
      let
        rc = rwExpr st modified [] c
        ry = rwLoopStmts rc.st modified y
        rn = rwLoopStmts ry.st modified n
      in { st: rn.st, pre: rc.pre, stmt: GoIfElse rc.expr ry.stmts rn.stmts }
    GoAssign k e ->
      let re = rwExpr st modified [] e
      in { st: re.st, pre: re.pre, stmt: GoAssign k re.expr }
    GoMutate k e ->
      let re = rwExpr st modified [] e
      in { st: re.st, pre: re.pre, stmt: GoMutate k re.expr }
    GoReturn e ->
      let re = rwExpr st modified [] e
      in { st: re.st, pre: re.pre, stmt: GoReturn re.expr }
    stmt@(GoCall _ _) ->
      let re = rwExpr st modified [] stmt
      in { st: re.st, pre: re.pre, stmt: re.expr }
    other -> { st, pre: [], stmt: other }

  mkLazyInit :: BoxLicmEntry -> GoExpr
  mkLazyInit e =
    GoIfElse (GoPrefixOp "!" (GoVar e.okVar))
      [ GoMutate e.valVar e.initExpr
      , GoMutate e.okVar (rawGo "true")
      ]
      []

  rwExpr :: BoxLicmState -> Set String -> Array GoExpr -> GoExpr -> { st :: BoxLicmState, pre :: Array GoExpr, expr :: GoExpr }
  rwExpr st modified pre expr = case matchInvariantBox modified expr of
    Just key -> case Map.lookup key st.byKey of
      Just entry ->
        { st, pre: Array.snoc pre (mkLazyInit entry), expr: GoVar entry.valVar }
      Nothing ->
        let
          entry =
            { valVar: "__licm_box_" <> show st.nextId
            , okVar: "__licm_box_ok_" <> show st.nextId
            , initExpr: expr
            }
          st' =
            { nextId: st.nextId + 1
            , entries: Array.snoc st.entries entry
            , byKey: Map.insert key entry st.byKey
            }
        in { st: st', pre: Array.snoc pre (mkLazyInit entry), expr: GoVar entry.valVar }
    Nothing -> case expr of
      GoCall fn args ->
        let
          rf = rwExpr st modified pre fn
          ra = rwExprList rf.st modified rf.pre args
        in { st: ra.st, pre: ra.pre, expr: GoCall rf.expr ra.exprs }
      GoBinOp op l r ->
        if op == "&&" || op == "||" then
          let rl = rwExpr st modified pre l
          in { st: rl.st, pre: rl.pre, expr: GoBinOp op rl.expr r }
        else
          let
            rl = rwExpr st modified pre l
            rr = rwExpr rl.st modified rl.pre r
          in { st: rr.st, pre: rr.pre, expr: GoBinOp op rl.expr rr.expr }
      GoPrefixOp op e ->
        let re = rwExpr st modified pre e
        in { st: re.st, pre: re.pre, expr: GoPrefixOp op re.expr }
      GoSelector o f ->
        let ro = rwExpr st modified pre o
        in { st: ro.st, pre: ro.pre, expr: GoSelector ro.expr f }
      GoIndex o i ->
        let
          ro = rwExpr st modified pre o
          ri = rwExpr ro.st modified ro.pre i
        in { st: ri.st, pre: ri.pre, expr: GoIndex ro.expr ri.expr }
      GoBoxStructPointer tag e ->
        let re = rwExpr st modified pre e
        in { st: re.st, pre: re.pre, expr: GoBoxStructPointer tag re.expr }
      GoConstructor n sym tys args ->
        let ra = rwExprList st modified pre args
        in { st: ra.st, pre: ra.pre, expr: GoConstructor n sym tys ra.exprs }
      GoStructValue n tys args ->
        let ra = rwExprList st modified pre args
        in { st: ra.st, pre: ra.pre, expr: GoStructValue n tys ra.exprs }
      GoRecordDict ty ps ->
        let rp = rwProps st modified pre ps
        in { st: rp.st, pre: rp.pre, expr: GoRecordDict ty rp.ps }
      GoRecordUpdateNative ty o ps ->
        let
          ro = rwExpr st modified pre o
          rp = rwProps ro.st modified ro.pre ps
        in { st: rp.st, pre: rp.pre, expr: GoRecordUpdateNative ty ro.expr rp.ps }
      other -> { st, pre, expr: other }

  rwExprList st modified pre xs =
    foldl
      (\a x ->
        let r = rwExpr a.st modified a.pre x
        in { st: r.st, pre: r.pre, exprs: Array.snoc a.exprs r.expr })
      { st, pre, exprs: [] }
      xs

  rwProps st modified pre ps =
    foldl
      (\a (Tuple k v) ->
        let r = rwExpr a.st modified a.pre v
        in { st: r.st, pre: r.pre, ps: Array.snoc a.ps (Tuple k r.expr) })
      { st, pre, ps: [] }
      ps

collectLoopModifiedIdents :: GoExpr -> Set String
collectLoopModifiedIdents = go Set.empty
  where
  addIdent n s = if n == "_" || String.null n then s else Set.insert n s
  go acc = case _ of
    GoAssign k e -> go (addIdent k acc) e
    GoMutate lhs e -> go (Set.union acc (extractSimpleIdents lhs)) e
    GoForRange hdr ss ->
      let acc' = Set.union acc (extractHeaderModified hdr)
      in foldl go acc' ss
    GoFuncBlock ps ss _ ->
      let acc' = foldl (\s (Tuple p _) -> addIdent p s) acc ps
      in foldl go acc' ss
    GoFuncLit ps ss ret _ ->
      let acc' = foldl (\s (Tuple p _) -> addIdent p s) acc ps
      in go (foldl go acc' ss) ret
    GoRaw { text } -> Set.union acc (extractRawModified text)
    other -> foldGoExprChildren go acc other

  extractHeaderModified hdr = case String.indexOf (Pattern ":=") hdr of
    Just idx -> extractSimpleIdents (String.take idx hdr)
    Nothing -> case String.indexOf (Pattern "=") hdr of
      Just idx -> extractSimpleIdents (String.take idx hdr)
      Nothing -> Set.empty

  extractRawModified text =
    foldl
      (\s rawLine ->
        let
          line = String.trim rawLine
          s1 = case String.stripPrefix (Pattern "var ") line of
            Just rest -> Set.union s (extractFirstIdent rest)
            Nothing -> s
          s2 = case String.indexOf (Pattern ":=") line of
            Just idx -> Set.union s1 (extractSimpleIdents (String.take idx line))
            Nothing -> case String.indexOf (Pattern "=") line of
              Just idx ->
                let lhs = String.take idx line
                in if String.contains (Pattern "==") line || String.contains (Pattern "!=") line || String.contains (Pattern "<=") line || String.contains (Pattern ">=") line then
                     s1
                   else Set.union s1 (extractSimpleIdents lhs)
              Nothing -> s1
          s3 = if String.contains (Pattern "&") line then Set.union s2 (extractSimpleIdents line) else s2
        in s3)
      Set.empty
      (String.split (Pattern "\n") text)

  extractFirstIdent s = case Array.head (String.split (Pattern " ") (String.trim s)) of
    Just tok -> extractSimpleIdents tok
    Nothing -> Set.empty

  extractSimpleIdents text =
    let
      isStart c = (c >= "a" && c <= "z") || (c >= "A" && c <= "Z") || c == "_"
      isCont c = isStart c || (c >= "0" && c <= "9")
      len = String.length text
      scan i start acc
        | i >= len = flush start len acc
        | otherwise =
            let ch = String.take 1 (String.drop i text)
            in if start < 0 && isStart ch then scan (i + 1) i acc
               else if start >= 0 && isCont ch then scan (i + 1) start acc
               else if start >= 0 then scan (i + 1) (-1) (flush start i acc)
               else scan (i + 1) (-1) acc
      flush start end acc
        | start < 0 || end <= start = acc
        | otherwise =
            let tok = String.take (end - start) (String.drop start text)
            in if tok == "_" then acc else Set.insert tok acc
    in scan 0 (-1) Set.empty

isKnownAsciiArg :: Map String String -> GoExpr -> Boolean
isKnownAsciiArg known = case _ of
  GoVar v -> Map.member v known
  GoCall (GoFuncBlock [ Tuple "_n" TypeInt64, Tuple "_s" TypeString ] [ GoIfElse (GoVar _) _ [], GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ GoVar "_n", GoVar "_s" ]) ] TypeString) [ _, sExpr ]
    | fn == "StringTakeCU" || fn == "StringDropCU" -> isKnownAsciiArg known sExpr
  GoCall (GoFuncBlock [ Tuple "_a" TypeInt64, Tuple "_b" TypeInt64, Tuple "_s" TypeString ] [ GoIfElse (GoVar _) _ [], GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringSliceCU") [ GoVar "_a", GoVar "_b", GoVar "_s" ]) ] TypeString) [ _, _, sExpr ] ->
    isKnownAsciiArg known sExpr
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ _, sExpr ]
    | fn == "SliceTakeASCII" || fn == "SliceDropASCII" || fn == "StringTakeCU" || fn == "StringDropCU" -> isKnownAsciiArg known sExpr
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ _, _, sExpr ]
    | fn == "SliceRangeASCII" || fn == "StringSliceCU" -> isKnownAsciiArg known sExpr
  _ -> false

rewriteAsciiCallSite
  :: Map String AsciiTarget
  -> Map String String
  -> GoSymbol
  -> Array GoExpr
  -> Set String
  -> AsciiCallRewrite
rewriteAsciiCallSite targets known sym argsExprs argsUsed =
  case Map.lookup sym.name targets of
    Just target | Array.length argsExprs == target.arity ->
      let
        allKnown = Array.all
          (\idx -> case Array.index argsExprs idx of
            Just arg -> isKnownAsciiArg known arg
            Nothing -> false)
          target.hoistParamIndices
      in if allKnown then
          { expr: GoCall (GoRef (SymbolReference target.asciiSym)) argsExprs
          , used: Set.insert sym.name argsUsed
          }
        else
          { expr: GoCall (GoRef (SymbolReference sym)) argsExprs, used: argsUsed }
    _ ->
      { expr: GoCall (GoRef (SymbolReference sym)) argsExprs, used: argsUsed }

rewriteAsciiStmts
  :: Map String AsciiTarget
  -> Map String String
  -> Array GoExpr
  -> { known :: Map String String, stmts :: Array GoExpr, used :: Set String }
rewriteAsciiStmts targets known =
  foldl
    (\acc stmt ->
      let
        r = rewriteAsciiCalls targets acc.known stmt
        nextKnown = case stmt of
          GoAssign k (GoVar src) -> case Map.lookup src acc.known of
            Just asciiVar -> Map.insert k asciiVar acc.known
            Nothing -> Map.delete k acc.known
          GoAssign k _ -> Map.delete k acc.known
          GoMutate k _ | String.indexOf (Pattern "var ") k /= Just 0 -> Map.delete k acc.known
          _ -> acc.known
      in
        { known: nextKnown, stmts: Array.snoc acc.stmts r.expr, used: Set.union acc.used r.used })
    { known, stmts: [], used: Set.empty }

rewriteAsciiExprs :: Map String AsciiTarget -> Map String String -> Array GoExpr -> { exprs :: Array GoExpr, used :: Set String }
rewriteAsciiExprs targets known =
  foldl
    (\acc e ->
      let r = rewriteAsciiCalls targets known e
      in { exprs: Array.snoc acc.exprs r.expr, used: Set.union acc.used r.used })
    { exprs: [], used: Set.empty }

rewriteAsciiProps :: forall k. Map String AsciiTarget -> Map String String -> Array (Tuple k GoExpr) -> { props :: Array (Tuple k GoExpr), used :: Set String }
rewriteAsciiProps targets known =
  foldl
    (\acc (Tuple k v) ->
      let r = rewriteAsciiCalls targets known v
      in { props: Array.snoc acc.props (Tuple k r.expr), used: Set.union acc.used r.used })
    { props: [], used: Set.empty }

rewriteAsciiCalls :: Map String AsciiTarget -> Map String String -> GoExpr -> AsciiCallRewrite
rewriteAsciiCalls targets known = case _ of
  GoCall (GoRef (SymbolReference sym)) args ->
    let ra = rewriteAsciiExprs targets known args
    in rewriteAsciiCallSite targets known sym ra.exprs ra.used
  GoCall fn args ->
    let
      rf = rewriteAsciiCalls targets known fn
      ra = rewriteAsciiExprs targets known args
    in { expr: GoCall rf.expr ra.exprs, used: Set.union rf.used ra.used }
  GoBlock inner -> wrapStmts GoBlock inner
  GoFor lbl inner -> wrapStmts (GoFor lbl) inner
  GoForRange hdr inner -> wrapStmts (GoForRange hdr) inner
  GoIfElse c y n ->
    let
      rc = rewriteAsciiCalls targets known c
      ry = rewriteAsciiStmts targets known y
      rn = rewriteAsciiStmts targets known n
    in { expr: GoIfElse rc.expr ry.stmts rn.stmts, used: Set.union rc.used (Set.union ry.used rn.used) }
  GoAssign k e -> wrap1 (GoAssign k) e
  GoMutate k e -> wrap1 (GoMutate k) e
  GoReturn e -> wrap1 GoReturn e
  GoTypeApply fn tys -> wrap1 (\f -> GoTypeApply f tys) fn
  GoSelector e f -> wrap1 (\x -> GoSelector x f) e
  GoFuncBlock ps inner rt ->
    let
      known' = foldl (\m (Tuple p _) -> Map.delete p m) known ps
      res = rewriteAsciiStmts targets known' inner
    in { expr: GoFuncBlock ps res.stmts rt, used: res.used }
  GoFuncLit ps inner ret rt ->
    let
      known' = foldl (\m (Tuple p _) -> Map.delete p m) known ps
      rb = rewriteAsciiStmts targets known' inner
      rr = rewriteAsciiCalls targets rb.known ret
    in { expr: GoFuncLit ps rb.stmts rr.expr rt, used: Set.union rb.used rr.used }
  GoConstructor tag sym tys args -> wrapList (GoConstructor tag sym tys) args
  GoConstructorDict tag args -> wrapList (GoConstructorDict tag) args
  GoConstructorAccess e sym tys i b -> wrap1 (\x -> GoConstructorAccess x sym tys i b) e
  GoBoxStructPointer h e -> wrap1 (GoBoxStructPointer h) e
  GoBoxIntArray e -> wrap1 GoBoxIntArray e
  GoUnboxIntArray e -> wrap1 GoUnboxIntArray e
  GoFreshFilterArray e -> wrap1 GoFreshFilterArray e
  GoStructValue n tys args -> wrapList (GoStructValue n tys) args
  GoRecordDict ty props ->
    let res = rewriteAsciiProps targets known props
    in { expr: GoRecordDict ty res.props, used: res.used }
  GoRecordUpdateNative ty o props ->
    let
      ro = rewriteAsciiCalls targets known o
      rp = rewriteAsciiProps targets known props
    in { expr: GoRecordUpdateNative ty ro.expr rp.props, used: Set.union ro.used rp.used }
  GoRecordUpdateDict o props ->
    let
      ro = rewriteAsciiCalls targets known o
      rp = rewriteAsciiProps targets known props
    in { expr: GoRecordUpdateDict ro.expr rp.props, used: Set.union ro.used rp.used }
  GoRecordUpdateStatic o sz u1 u2 ->
    let
      ro = rewriteAsciiCalls targets known o
      r1 = rewriteAsciiProps targets known u1
      r2 = rewriteAsciiProps targets known u2
    in { expr: GoRecordUpdateStatic ro.expr sz r1.props r2.props, used: Set.union ro.used (Set.union r1.used r2.used) }
  GoRecordAccess e f -> wrap1 (\x -> GoRecordAccess x f) e
  GoStructAccess e f -> wrap1 (\x -> GoStructAccess x f) e
  GoRecordFieldAccess e f -> wrap1 (\x -> GoRecordFieldAccess x f) e
  GoRecordAccessStatic e sz idx -> wrap1 (\x -> GoRecordAccessStatic x sz idx) e
  GoBinOp op l r -> wrap2 (GoBinOp op) l r
  GoPrefixOp op e -> wrap1 (GoPrefixOp op) e
  GoTypeAssertion e ty -> wrap1 (\x -> GoTypeAssertion x ty) e
  GoIndex e i -> wrap2 GoIndex e i
  GoIIFE k b body ->
    let
      rb = rewriteAsciiCalls targets known b
      rbody = rewriteAsciiCalls targets (Map.delete k known) body
    in { expr: GoIIFE k rb.expr rbody.expr, used: Set.union rb.used rbody.used }
  GoLetRec binds body ->
    let
      known' = foldl (\m (Tuple k _) -> Map.delete k m) known binds
      rb = rewriteAsciiProps targets known' binds
      rbody = rewriteAsciiCalls targets known' body
    in { expr: GoLetRec rb.props rbody.expr, used: Set.union rb.used rbody.used }
  GoBranch bs d ->
    let
      rbs = foldl
        (\acc (Tuple c v) ->
          let
            rc = rewriteAsciiCalls targets known c
            rv = rewriteAsciiCalls targets known v
          in { items: Array.snoc acc.items (Tuple rc.expr rv.expr), used: Set.union acc.used (Set.union rc.used rv.used) })
        { items: [], used: Set.empty }
        bs
      rd = rewriteAsciiCalls targets known d
    in { expr: GoBranch rbs.items rd.expr, used: Set.union rbs.used rd.used }
  other -> { expr: other, used: Set.empty }
  where
  wrap1 :: (GoExpr -> GoExpr) -> GoExpr -> AsciiCallRewrite
  wrap1 mk e =
    let res = rewriteAsciiCalls targets known e
    in { expr: mk res.expr, used: res.used }

  wrap2 :: (GoExpr -> GoExpr -> GoExpr) -> GoExpr -> GoExpr -> AsciiCallRewrite
  wrap2 mk a b =
    let
      ra = rewriteAsciiCalls targets known a
      rb = rewriteAsciiCalls targets known b
    in { expr: mk ra.expr rb.expr, used: Set.union ra.used rb.used }

  wrapList :: (Array GoExpr -> GoExpr) -> Array GoExpr -> AsciiCallRewrite
  wrapList mk xs =
    let res = rewriteAsciiExprs targets known xs
    in { expr: mk res.exprs, used: res.used }

  wrapStmts :: (Array GoExpr -> GoExpr) -> Array GoExpr -> AsciiCallRewrite
  wrapStmts mk ss =
    let res = rewriteAsciiStmts targets known ss
    in { expr: mk res.stmts, used: res.used }
