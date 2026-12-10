module Gopurs.Opt.Fusion.ListProducerFusion.Rewrite
  ( CmpOp(..)
  , MatchedProducer
  , ProducerInfo
  , endsWith
  , extractIntLit
  , flipCmpOp
  , parseCmpOp
  , rewriteDecl
  , substExpr
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust)
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType, rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)
import Gopurs.Ast.Walk (allGoExprChildren, containsIdent, foldGoExprChildren, mapGoExprChildren)

data CmpOp
  = CmpEq
  | CmpLe
  | CmpLt
  | CmpGe
  | CmpGt

derive instance eqCmpOp :: Eq CmpOp

type ProducerInfo =
  { name :: String
  , sym :: GoSymbol
  , arity :: Int
  , kIdx :: Int
  , accIdx :: Int
  , extraIdxs :: Array Int
  , kVar :: String
  , accVar :: String
  , extraVars :: Array (Tuple Int String) -- (paramIndex, localVarName)
  , elemGoTy :: GoType
  , consFullPath :: String
  , cmpOp :: CmpOp -- condition `k <cmpOp> stopExpr` triggers `return acc`
  , stopExpr :: GoExpr -- expressed in terms of extraVars / constants
  , isUp :: Boolean -- false = IntSub(k, step), true = IntAdd(k, step)
  , step :: Int -- >= 1 (== 1 when cmpOp == CmpEq)
  , elemExpr :: GoExpr -- pure expression over kVar and extraVars
  }

type MatchedProducer =
  { xsVar :: String
  , producer :: ProducerInfo
  , startExpr :: GoExpr
  , extraArgs :: Array (Tuple Int GoExpr) -- (paramIndex, argExpr)
  , consumedCount :: Int -- number of statements consumed from slice
  }

type ProducerMatcher = Array GoExpr -> Maybe MatchedProducer

endsWith :: String -> String -> Boolean
endsWith suffix str =
  let
    n = String.length str
    m = String.length suffix
  in
    n >= m && String.drop (n - m) str == suffix

extractIntLit :: GoExpr -> Maybe Int
extractIntLit = case _ of
  GoInt n -> Just n
  GoCall (GoVar "int64") [ GoInt n ] -> Just n
  GoPrefixOp "-" inner -> map negate (extractIntLit inner)
  _ -> Nothing

parseCmpOp :: String -> Maybe CmpOp
parseCmpOp = case _ of
  "==" -> Just CmpEq
  "<=" -> Just CmpLe
  "<" -> Just CmpLt
  ">=" -> Just CmpGe
  ">" -> Just CmpGt
  _ -> Nothing

flipCmpOp :: CmpOp -> CmpOp
flipCmpOp = case _ of
  CmpEq -> CmpEq
  CmpLe -> CmpGe
  CmpLt -> CmpGt
  CmpGe -> CmpLe
  CmpGt -> CmpLt

-- ============================================================================
-- 1. Declaration & statement-list rewrite driver
-- ============================================================================

rewriteDecl :: ProducerMatcher -> GoDecl -> GoDecl
rewriteDecl matchAtHead = case _ of
  GoFunctionDecl fn -> GoFunctionDecl (fn { body = rewriteExpr matchAtHead fn.body })
  GoCachedValue b -> GoCachedValue (b { expression = rewriteExpr matchAtHead b.expression })
  GoInitDecl sym e -> GoInitDecl sym (rewriteExpr matchAtHead e)
  other -> other

rewriteExpr :: ProducerMatcher -> GoExpr -> GoExpr
rewriteExpr matchAtHead = go
  where
  go = case _ of
    GoBlock stmts -> GoBlock (rewriteStmts matchAtHead stmts)
    GoFuncBlock params stmts ret -> GoFuncBlock params (rewriteStmts matchAtHead stmts) ret
    GoFuncLit params stmts retExpr retTy -> GoFuncLit params (rewriteStmts matchAtHead stmts) (go retExpr) retTy
    GoIfElse c y n -> GoIfElse (go c) (rewriteStmts matchAtHead y) (rewriteStmts matchAtHead n)
    GoFor l stmts -> GoFor l (rewriteStmts matchAtHead stmts)
    GoForRange h stmts -> GoForRange h (rewriteStmts matchAtHead stmts)
    other -> mapGoExprChildren go other

rewriteStmts :: ProducerMatcher -> Array GoExpr -> Array GoExpr
rewriteStmts matchAtHead stmts = go 0 []
  where
  n = Array.length stmts

  go idx acc
    | idx >= n = acc
    | otherwise =
        let rem = Array.drop idx stmts
        in case matchProducerAndConsumer matchAtHead rem of
          Just { replacement, consumed } ->
            go (idx + consumed) (acc <> map (rewriteExpr matchAtHead) replacement)
          Nothing ->
            case Array.index stmts idx of
              Just s -> go (idx + 1) (Array.snoc acc (rewriteExpr matchAtHead s))
              Nothing -> acc

matchProducerAndConsumer :: ProducerMatcher -> Array GoExpr -> Maybe { replacement :: Array GoExpr, consumed :: Int }
matchProducerAndConsumer matchAtHead rem = do
  mp <- matchAtHead rem
  let afterProd = Array.drop mp.consumedCount rem
  -- Skip optional `_ = xsVar` immediately after producer.
  let
    Tuple skippedUnderscore afterSkip = case Array.uncons afterProd of
      Just { head: GoMutate "_" (GoVar v), tail } | v == mp.xsVar -> Tuple 1 tail
      Just { head: GoRaw c, tail } | String.trim c.text == ("_ = " <> mp.xsVar) -> Tuple 1 tail
      _ -> Tuple 0 afterProd
  -- Consumer must be the very next statement (containing a GoFuncLit / GoFuncBlock IIFE
  -- consuming xsVar) OR a sibling `cur := xsVar; ...; for ; cur != nil; cur = cur.V1` sequence.
  case Array.uncons afterSkip of
    Nothing -> Nothing
    Just { head: consumerStmt, tail: restAfterConsumer } ->
      -- xsVar must NEVER be referenced in restAfterConsumer!
      if exprsMentionVar mp.xsVar restAfterConsumer then Nothing
      else case tryFuseInStmt mp consumerStmt of
        Just fusedStmt ->
          Just
            { replacement: [ fusedStmt ]
            , consumed: mp.consumedCount + skippedUnderscore + 1
            }
        Nothing ->
          -- Try sibling `cur := xsVar; ...; for ; cur != nil; cur = cur.V1` directly in afterSkip.
          case tryFuseSiblingLoop mp afterSkip of
            Just { replacement, consumed: siblingConsumed } ->
              Just
                { replacement
                , consumed: mp.consumedCount + skippedUnderscore + siblingConsumed
                }
            Nothing -> Nothing

-- ============================================================================
-- 2. Consumer matching & fused loop emission
-- ============================================================================

-- Find a single immediately-invoked GoFuncLit / GoFuncBlock inside `stmt` that
-- consumes `mp.xsVar` in a read-only `for ; cur != nil; cur = cur.V1` loop,
-- with zero other occurrences of `mp.xsVar` anywhere else in `stmt`.
tryFuseInStmt :: MatchedProducer -> GoExpr -> Maybe GoExpr
tryFuseInStmt mp stmt =
  if countVarRefs mp.xsVar stmt /= 1 then Nothing
  else rewriteSingleConsumerIife mp stmt

rewriteSingleConsumerIife :: MatchedProducer -> GoExpr -> Maybe GoExpr
rewriteSingleConsumerIife mp = go
  where
  go = case _ of
    GoCall (GoFuncLit [] bodyStmts retExpr retTy) [] -> do
      fusedBody <- fuseLoopInBlock mp bodyStmts (exprMentionsVar mp.xsVar retExpr)
      pure (GoCall (GoFuncLit [] fusedBody retExpr retTy) [])
    GoCall (GoFuncBlock [] bodyStmts retTy) [] -> do
      fusedBody <- fuseLoopInBlock mp bodyStmts false
      pure (GoCall (GoFuncBlock [] fusedBody retTy) [])
    GoReturn e -> map GoReturn (go e)
    GoAssign v e -> map (GoAssign v) (go e)
    GoMutate v e -> map (GoMutate v) (go e)
    GoCall f args ->
      if exprMentionsVar mp.xsVar f then Nothing
      else
        let
          idxs = Array.mapMaybe (\(Tuple i a) -> if exprMentionsVar mp.xsVar a then Just i else Nothing) (Array.mapWithIndex Tuple args)
        in case idxs of
          [ targetIdx ] -> do
            arg <- Array.index args targetIdx
            arg' <- go arg
            args' <- Array.updateAt targetIdx arg' args
            pure (GoCall f args')
          _ -> Nothing
    GoBinOp op l r ->
      if exprMentionsVar mp.xsVar l && not (exprMentionsVar mp.xsVar r) then
        map (\l' -> GoBinOp op l' r) (go l)
      else if exprMentionsVar mp.xsVar r && not (exprMentionsVar mp.xsVar l) then
        map (\r' -> GoBinOp op l r') (go r)
      else Nothing
    _ -> Nothing

tryFuseSiblingLoop :: MatchedProducer -> Array GoExpr -> Maybe { replacement :: Array GoExpr, consumed :: Int }
tryFuseSiblingLoop mp stmts = do
  { curVar, preStmts, loopIdx, loopBody, afterLoop } <- findCurLoopAtHead mp.xsVar stmts
  -- Ensure neither xsVar nor curVar is referenced after the loop.
  if exprsMentionVar mp.xsVar afterLoop || exprsMentionVar curVar afterLoop then Nothing
  else do
    fused <- buildFusedSection mp curVar preStmts loopBody
    pure { replacement: fused, consumed: loopIdx + 1 }

fuseLoopInBlock :: MatchedProducer -> Array GoExpr -> Boolean -> Maybe (Array GoExpr)
fuseLoopInBlock mp stmts retMentionsXs =
  if retMentionsXs then Nothing
  else do
    { curVar, preStmts, loopBody, afterLoop } <- findCurLoopAtHead mp.xsVar stmts
    if exprsMentionVar mp.xsVar afterLoop || exprsMentionVar curVar afterLoop then Nothing
    else do
      fused <- buildFusedSection mp curVar preStmts loopBody
      pure (fused <> afterLoop)

findCurLoopAtHead
  :: String
  -> Array GoExpr
  -> Maybe { curVar :: String, preStmts :: Array GoExpr, loopIdx :: Int, loopBody :: Array GoExpr, afterLoop :: Array GoExpr }
findCurLoopAtHead xsVar stmts = do
  -- Statement 0: `curVar := xsVar`
  curVar <- case Array.index stmts 0 of
    Just (GoAssign c (GoVar v)) | v == xsVar -> Just c
    _ -> Nothing
  let
    startIdx = case Array.index stmts 1 of
      Just (GoMutate "_" (GoVar c)) | c == curVar -> 2
      Just (GoRaw r) | String.trim r.text == ("_ = " <> curVar) -> 2
      _ -> 1
    expectedHeader = "; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1"
    scan i preAcc = case Array.index stmts i of
      Nothing -> Nothing
      Just (GoForRange h loopBody) | String.trim h == expectedHeader ->
        -- Check loopBody uses curVar ONLY as `curVar.V0` (never escaping, never mutated, never curVar.V1).
        if isReadOnlyCurHeadOnly curVar loopBody && not (exprsMentionVar xsVar loopBody) then
          Just { curVar, preStmts: preAcc, loopIdx: i, loopBody, afterLoop: Array.drop (i + 1) stmts }
        else Nothing
      Just s ->
        -- Pre-loop statements must not reference xsVar or curVar, and must be small/pure setup (<= 8 stmts).
        if i - startIdx >= 8 || exprMentionsVar xsVar s || exprMentionsVar curVar s then Nothing
        else scan (i + 1) (Array.snoc preAcc s)
  scan startIdx []

-- Verify `curVar` is ONLY accessed as `GoSelector (GoVar curVar) "V0"` inside `stmts`.
isReadOnlyCurHeadOnly :: String -> Array GoExpr -> Boolean
isReadOnlyCurHeadOnly curVar = goStmts
  where
  goStmts xs = Array.all go xs
  go = case _ of
    GoSelector (GoVar v) "V0" | v == curVar -> true
    GoVar v -> v /= curVar
    GoRaw c -> not (containsIdent curVar c.text)
    GoAssign v e -> v /= curVar && go e
    GoMutate v e -> v /= curVar && go e
    GoIIFE v rhs body -> v /= curVar && go rhs && go body
    GoLetRec bs body -> Array.all (\(Tuple k v) -> k /= curVar && go v) bs && go body
    GoForRange h xs -> not (containsIdent curVar h) && goStmts xs
    GoFuncBlock ps xs _ -> not (Array.any (\(Tuple p _) -> p == curVar) ps) && goStmts xs
    GoFuncLit ps xs ret _ -> not (Array.any (\(Tuple p _) -> p == curVar) ps) && goStmts xs && go ret
    other -> allGoExprChildren go other

-- Replace every `GoSelector (GoVar curVar) "V0"` with `replacement`.
replaceCurHead :: String -> GoExpr -> Array GoExpr -> Array GoExpr
replaceCurHead curVar replacement = map go
  where
  go = case _ of
    GoSelector (GoVar v) "V0" | v == curVar -> replacement
    other -> mapGoExprChildren go other

type PreSizedBuf =
  { bufVar :: String
  , sliceTyExpr :: GoExpr
  , sliceTyStr :: String
  , origCap :: GoExpr
  }

matchTempSliceMake :: GoExpr -> Maybe PreSizedBuf
matchTempSliceMake = case _ of
  GoAssign bufVar (GoCall (GoVar "make") [ sliceTyExpr@(GoRaw sliceTy), GoInt 0, origCap ])
    | isJust (extractIntLit origCap) && String.indexOf (Pattern "[]") (String.trim sliceTy.text) == Just 0 ->
        Just { bufVar, sliceTyExpr, sliceTyStr: String.trim sliceTy.text, origCap }
  _ -> Nothing

buildFusedSection :: MatchedProducer -> String -> Array GoExpr -> Array GoExpr -> Maybe (Array GoExpr)
buildFusedSection mp curVar preStmts loopBody =
  let
    prod = mp.producer
    pfx = "__lp_" <> curVar
    startVar = pfx <> "_start"
    stopVar = pfx <> "_stop"
    kVar = pfx <> "_k"
    cntVar = pfx <> "_cnt"
    capVar = pfx <> "_cap"
    firstVar = pfx <> "_first"
    stepsVar = pfx <> "_steps"

    extraBindings = Array.mapWithIndex
      (\i (Tuple paramIdx argExpr) ->
        let vName = pfx <> "_e" <> show i
        in { paramIdx, vName, stmt: GoAssign vName argExpr })
      mp.extraArgs

    extraSub = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple paramIdx localName) ->
        map (\b -> Tuple localName (GoVar b.vName)) (Array.find (\b -> b.paramIdx == paramIdx) extraBindings))
      prod.extraVars

    instStopExpr = substExpr extraSub prod.stopExpr
    elemSub = Map.insert prod.kVar (GoVar kVar) extraSub
    instElemExpr = substExpr elemSub prod.elemExpr

    -- Partition preStmts into:
    -- 1. Any `buf := make([]T, 0, constCap)` -> hoist `var buf []T`, size dynamically in fast branch, origCap in slow branch.
    -- 2. All other preStmts -> stay before the `if`.
    partitioned = foldl
      (\acc s -> case matchTempSliceMake s of
        Just b -> acc
          { hoisted = Array.snoc acc.hoisted (rawGo ("var " <> b.bufVar <> " " <> b.sliceTyStr))
          , fastInits = Array.snoc acc.fastInits b
          , slowInits = Array.snoc acc.slowInits (GoMutate b.bufVar (GoCall (GoVar "make") [ b.sliceTyExpr, GoInt 0, b.origCap ]))
          }
        Nothing -> acc { hoisted = Array.snoc acc.hoisted s })
      { hoisted: [], fastInits: [], slowInits: [] }
      preStmts

    hasPreSized = not (Array.null partitioned.fastInits)
    fastBufSetup =
      if not hasPreSized then []
      else
        [ rawGo (capVar <> " := int(" <> cntVar <> ")")
        , rawGo ("if " <> capVar <> " > 65536 { " <> capVar <> " = 65536 }")
        , rawGo ("if " <> capVar <> " < 0 { " <> capVar <> " = 0 }")
        ] <> map (\b -> GoMutate b.bufVar (GoCall (GoVar "make") [ b.sliceTyExpr, GoInt 0, GoVar capVar ])) partitioned.fastInits

    fastBody = replaceCurHead curVar instElemExpr loopBody

    stepStr = show prod.step
    step64 = "int64(" <> stepStr <> ")"
    minI32 = "int64(-2147483648)"
    maxI32 = "int64(2147483647)"
    inI32 v = "(" <> v <> " >= " <> minI32 <> " && " <> v <> " <= " <> maxI32 <> ")"

    -- Exact int32 non-wraparound runtime guard + fast-path loop & trip count.
    fastSpec =
      if not prod.isUp then
        -- Countdown: k_next = k - step
        case prod.cmpOp of
          CmpEq ->
            -- step == 1 guaranteed by analysis.
            -- When start >= stop (and both int32): pushed start, start-1, ..., stop+1.
            -- Head-to-tail order: k = stop+1, stop+2, ..., start (count = start - stop).
            { guardCond: rawGo (startVar <> " >= " <> stopVar <> " && " <> inI32 startVar <> " && " <> inI32 stopVar)
            , fastStmts:
                (if hasPreSized then [ rawGo (cntVar <> " := " <> startVar <> " - " <> stopVar) ] else [])
                  <> fastBufSetup
                  <> [ GoForRange (kVar <> " := " <> stopVar <> " + 1; " <> kVar <> " <= " <> startVar <> "; " <> kVar <> "++") fastBody ]
            }
          CmpLe ->
            -- Exit when k <= stop. Guard ensures stop - step doesn't underflow int32.
            -- If start <= stop -> 0 iterations; else first = start - ((start - stop - 1)/step)*step.
            { guardCond: rawGo (inI32 startVar <> " && " <> stopVar <> " >= " <> minI32 <> "+" <> step64 <> " && " <> stopVar <> " <= " <> maxI32)
            , fastStmts:
                [ rawGo ("var " <> cntVar <> " int64")
                , rawGo ("var " <> firstVar <> " int64")
                , GoIfElse (rawGo (startVar <> " > " <> stopVar))
                    [ rawGo (stepsVar <> " := (" <> startVar <> " - " <> stopVar <> " - 1) / " <> step64)
                    , rawGo (firstVar <> " = " <> startVar <> " - " <> stepsVar <> "*" <> step64)
                    , rawGo (cntVar <> " = " <> stepsVar <> " + 1")
                    ]
                    [ rawGo (firstVar <> " = " <> startVar <> " + 1") ]
                , rawGo ("_ = " <> cntVar)
                ] <> fastBufSetup
                  <> [ GoForRange (kVar <> " := " <> firstVar <> "; " <> kVar <> " <= " <> startVar <> "; " <> kVar <> " += " <> step64) fastBody ]
            }
          CmpLt ->
            -- Exit when k < stop. If start < stop -> 0 iterations; else first = start - ((start - stop)/step)*step.
            { guardCond: rawGo (inI32 startVar <> " && " <> stopVar <> " >= " <> minI32 <> "+" <> step64 <> " && " <> stopVar <> " <= " <> maxI32)
            , fastStmts:
                [ rawGo ("var " <> cntVar <> " int64")
                , rawGo ("var " <> firstVar <> " int64")
                , GoIfElse (rawGo (startVar <> " >= " <> stopVar))
                    [ rawGo (stepsVar <> " := (" <> startVar <> " - " <> stopVar <> ") / " <> step64)
                    , rawGo (firstVar <> " = " <> startVar <> " - " <> stepsVar <> "*" <> step64)
                    , rawGo (cntVar <> " = " <> stepsVar <> " + 1")
                    ]
                    [ rawGo (firstVar <> " = " <> startVar <> " + 1") ]
                , rawGo ("_ = " <> cntVar)
                ] <> fastBufSetup
                  <> [ GoForRange (kVar <> " := " <> firstVar <> "; " <> kVar <> " <= " <> startVar <> "; " <> kVar <> " += " <> step64) fastBody ]
            }
          _ ->
            { guardCond: GoVar "false", fastStmts: [] }
      else
        -- Countup: k_next = k + step
        case prod.cmpOp of
          CmpEq ->
            -- step == 1. When start <= stop: pushed start, start+1, ..., stop-1.
            -- Head-to-tail order: k = stop-1, stop-2, ..., start (count = stop - start).
            { guardCond: rawGo (startVar <> " <= " <> stopVar <> " && " <> inI32 startVar <> " && " <> inI32 stopVar)
            , fastStmts:
                (if hasPreSized then [ rawGo (cntVar <> " := " <> stopVar <> " - " <> startVar) ] else [])
                  <> fastBufSetup
                  <> [ GoForRange (kVar <> " := " <> stopVar <> " - 1; " <> kVar <> " >= " <> startVar <> "; " <> kVar <> "--") fastBody ]
            }
          CmpGe ->
            -- Exit when k >= stop. If start >= stop -> 0 iterations; else first = start + ((stop - start - 1)/step)*step.
            { guardCond: rawGo (inI32 startVar <> " && " <> stopVar <> " >= " <> minI32 <> " && " <> stopVar <> " <= " <> maxI32 <> "-" <> step64)
            , fastStmts:
                [ rawGo ("var " <> cntVar <> " int64")
                , rawGo ("var " <> firstVar <> " int64")
                , GoIfElse (rawGo (startVar <> " < " <> stopVar))
                    [ rawGo (stepsVar <> " := (" <> stopVar <> " - " <> startVar <> " - 1) / " <> step64)
                    , rawGo (firstVar <> " = " <> startVar <> " + " <> stepsVar <> "*" <> step64)
                    , rawGo (cntVar <> " = " <> stepsVar <> " + 1")
                    ]
                    [ rawGo (firstVar <> " = " <> startVar <> " - 1") ]
                , rawGo ("_ = " <> cntVar)
                ] <> fastBufSetup
                  <> [ GoForRange (kVar <> " := " <> firstVar <> "; " <> kVar <> " >= " <> startVar <> "; " <> kVar <> " -= " <> step64) fastBody ]
            }
          CmpGt ->
            -- Exit when k > stop. If start > stop -> 0 iterations; else first = start + ((stop - start)/step)*step.
            { guardCond: rawGo (inI32 startVar <> " && " <> stopVar <> " >= " <> minI32 <> " && " <> stopVar <> " <= " <> maxI32 <> "-" <> step64)
            , fastStmts:
                [ rawGo ("var " <> cntVar <> " int64")
                , rawGo ("var " <> firstVar <> " int64")
                , GoIfElse (rawGo (startVar <> " <= " <> stopVar))
                    [ rawGo (stepsVar <> " := (" <> stopVar <> " - " <> startVar <> ") / " <> step64)
                    , rawGo (firstVar <> " = " <> startVar <> " + " <> stepsVar <> "*" <> step64)
                    , rawGo (cntVar <> " = " <> stepsVar <> " + 1")
                    ]
                    [ rawGo (firstVar <> " = " <> startVar <> " - 1") ]
                , rawGo ("_ = " <> cntVar)
                ] <> fastBufSetup
                  <> [ GoForRange (kVar <> " := " <> firstVar <> "; " <> kVar <> " >= " <> startVar <> "; " <> kVar <> " -= " <> step64) fastBody ]
            }
          _ ->
            { guardCond: GoVar "false", fastStmts: [] }

    -- Fallback: invoke the original producer directly with captured arguments & run original loop.
    fallbackCallArgs = Array.mapMaybe
      (\idx ->
        if idx == prod.kIdx then Just (GoVar startVar)
        else if idx == prod.accIdx then Just (rawGo ("(*" <> prod.consFullPath <> ")(nil)"))
        else map (\b -> GoVar b.vName) (Array.find (\b -> b.paramIdx == idx) extraBindings))
      (Array.range 0 (prod.arity - 1))

    slowStmts =
      [ GoAssign curVar (GoCall (GoRef (SymbolReference prod.sym)) fallbackCallArgs)
      , GoMutate "_" (GoVar curVar)
      ] <> partitioned.slowInits
        <> [ GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1") loopBody ]

    setupStmts =
      [ GoAssign startVar mp.startExpr ]
        <> map _.stmt extraBindings
        <> [ GoAssign stopVar instStopExpr ]
        <> partitioned.hoisted
  in
    if Array.length fallbackCallArgs /= prod.arity then Nothing
    else Just (setupStmts <> [ GoIfElse fastSpec.guardCond fastSpec.fastStmts slowStmts ])

-- ============================================================================
-- 3. AST substitution & variable-reference utilities
-- ============================================================================

substExpr :: Map String GoExpr -> GoExpr -> GoExpr
substExpr sub = go
  where
  go = case _ of
    GoVar v -> fromMaybe (GoVar v) (Map.lookup v sub)
    GoCall f args -> GoCall (go f) (map go args)
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoSelector e f -> GoSelector (go e) f
    GoIndex e i -> GoIndex (go e) (go i)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoBoxStructPointer t e -> GoBoxStructPointer t (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoConstructor t s ts args -> GoConstructor t s ts (map go args)
    GoConstructorDict t args -> GoConstructorDict t (map go args)
    GoConstructorAccess e s ts i b -> GoConstructorAccess (go e) s ts i b
    GoStructValue n ts args -> GoStructValue n ts (map go args)
    GoRecordDict ty ps -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (go v)) ps)
    GoRecordAccess e f -> GoRecordAccess (go e) f
    GoStructAccess e f -> GoStructAccess (go e) f
    GoRecordFieldAccess e f -> GoRecordFieldAccess (go e) f
    GoRecordAccessStatic e i n -> GoRecordAccessStatic (go e) i n
    other -> other

exprsMentionVar :: String -> Array GoExpr -> Boolean
exprsMentionVar target = Array.any (exprMentionsVar target)

exprMentionsVar :: String -> GoExpr -> Boolean
exprMentionsVar target e = countVarRefs target e > 0

countVarRefs :: String -> GoExpr -> Int
countVarRefs target = go
  where
  sumArr xs = foldl (\a x -> a + go x) 0 xs
  go = case _ of
    GoVar v -> if v == target then 1 else 0
    GoRaw c -> if containsIdent target c.text then 1 else 0
    GoAssign v e -> (if v == target then 1 else 0) + go e
    GoMutate v e -> (if v == target then 1 else 0) + go e
    GoIIFE v rhs body -> (if v == target then 1 else 0) + go rhs + go body
    GoLetRec bs body -> foldl (\a (Tuple k v) -> a + (if k == target then 1 else 0) + go v) 0 bs + go body
    GoForRange h xs -> (if containsIdent target h then 1 else 0) + sumArr xs
    GoFuncBlock ps xs _ ->
      if Array.any (\(Tuple p _) -> p == target) ps then 0 else sumArr xs
    GoFuncLit ps xs ret _ ->
      if Array.any (\(Tuple p _) -> p == target) ps then 0 else sumArr xs + go ret
    other -> foldGoExprChildren (\a x -> a + go x) 0 other
