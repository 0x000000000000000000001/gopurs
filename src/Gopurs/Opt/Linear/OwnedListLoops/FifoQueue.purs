module Gopurs.Opt.Linear.OwnedListLoops.FifoQueue
  ( FifoPopHelper
  , applyFifoQueueRingBuffer
  , collectFifoPopHelpers
  , parseQueueIterBinding
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), isJust)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..))
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Ast.Walk (containsIdent, flattenBlocks, foldGoExprChildren, isSimpleIdent)
import Gopurs.Opt.Linear.OwnedListLoops.Common (exprMentions, extractConsElemType, isIgnorableBlankUse, isListReverseSym, parseVarDeclName)
import Gopurs.Opt.Linear.OwnedListLoops.FifoQueue.Rewrite (PopSource(..), QueueElemMode(..), QueueIterVar, QueueMatch, alphaEqQueueArms, inlinePoppedQueueAliases, isPoppedHeadExpr, isPoppedQueueExpr, rewriteFifoQueueLoop, unwrapFieldAccess)

type FifoPopHelper =
  { frontField :: String
  , backField :: String
  , returnsUnboxedTuple2 :: Boolean
  }

type ArmCheckState =
  { ok :: Boolean
  , pushCount :: Int
  , tuple2Ok :: Boolean
  }

type QueueArmCtx =
  { q :: String
  , frontField :: String
  , backField :: String
  , popSrc :: PopSource
  , forbidden :: Array String
  }

parseQueueIterBinding :: GoExpr -> Maybe QueueIterVar
parseQueueIterBinding = case _ of
  GoRaw { text } -> do
    rest <- String.stripPrefix (Pattern "var ") text
    spIdx <- String.indexOf (Pattern " ") rest
    let varName = String.take spIdx rest
    let afterVar = String.drop (spIdx + 1) rest
    let suffix = " = " <> varName <> "_loop"
    structTyStr <- String.stripSuffix (Pattern suffix) afterVar
    body <- String.stripPrefix (Pattern "struct{") structTyStr >>= String.stripSuffix (Pattern "}")
    let
      lines = Array.filter (\l -> String.length l > 0) (map String.trim (String.split (Pattern "\n") body))
    Tuple line0 line1 <- case lines of
      [ l0, l1 ] -> Just (Tuple l0 l1)
      _ -> Nothing
    Tuple f0 ty0 <- parseStructFieldLine line0
    Tuple f1 ty1 <- parseStructFieldLine line1
    if ty0 /= ty1 then Nothing
    else do
      elemTyStr <- extractConsElemType ty0
      Just
        { varName
        , loopName: varName <> "_loop"
        , structTyStr
        , fieldA: f0
        , fieldB: f1
        , consPtrTyStr: ty0
        , elemTyStr
        }
  _ -> Nothing

parseStructFieldLine :: String -> Maybe (Tuple String String)
parseStructFieldLine line = do
  spIdx <- String.indexOf (Pattern " ") line
  let goField = String.take spIdx line
  let tyStr = String.trim (String.drop (spIdx + 1) line)
  psField <- String.stripPrefix (Pattern "P_") goField
  if isSimpleIdent psField then Just (Tuple psField tyStr) else Nothing

applyFifoQueueRingBuffer :: Map String FifoPopHelper -> { preDecls :: Array GoExpr, stmts :: Array GoExpr } -> QueueIterVar -> { preDecls :: Array GoExpr, stmts :: Array GoExpr }
applyFifoQueueRingBuffer fifoPopHelpers acc qv =
  let flatStmts = flattenBlocks acc.stmts
  in case matchFifoQueueLoop qv flatStmts of
    Just m ->
      let rewritten = rewriteFifoQueueLoop qv m
      in { preDecls: acc.preDecls <> rewritten.preDecls, stmts: rewritten.stmts }
    Nothing -> case matchFifoPopHelperLoop fifoPopHelpers qv flatStmts of
      Just m ->
        let rewritten = rewriteFifoQueueLoop qv m
        in { preDecls: acc.preDecls <> rewritten.preDecls, stmts: rewritten.stmts }
      Nothing -> acc

isQueuePrefixSafe :: QueueIterVar -> Array GoExpr -> Boolean
isQueuePrefixSafe qv =
  let
    q = qv.varName
    lp = qv.loopName
    iterDeclText = "var " <> q <> " " <> qv.structTyStr <> " = " <> lp
    iterUseText = "_ = " <> q
    loopUseText = "_ = " <> lp
  in
    Array.all (\s -> case s of
      GoRaw { text } ->
        text == iterDeclText || text == iterUseText || text == loopUseText
          || (not (containsIdent q text) && not (containsIdent lp text))
      other -> not (exprMentions q other) && not (exprMentions lp other))

stmtsSafeFrom :: Array String -> Array GoExpr -> Boolean
stmtsSafeFrom vars = Array.all (\s -> Array.all (\v -> not (exprMentions v s)) vars)

matchFifoQueueLoop :: QueueIterVar -> Array GoExpr -> Maybe QueueMatch
matchFifoQueueLoop qv stmts = do
  let
    q = qv.varName
    lp = qv.loopName
    findPopPair idx =
      if idx >= Array.length stmts then Nothing
      else case tryPopPairAt qv stmts idx of
        Just found -> Just { idx, span: found.span, pair: found.pair }
        Nothing -> findPopPair (idx + 1)
  { idx, span, pair } <- findPopPair 0
  let
    prefixStmts = Array.take idx stmts
    trailingStmts = Array.drop (idx + span) stmts
    prefixSafe = isQueuePrefixSafe qv prefixStmts
    trailingSafe = stmtsSafeFrom [ q, lp ] trailingStmts
    emptySafe = stmtsSafeFrom [ q, lp, pair.revVar ] pair.arm2Empty
    arm1Body = inlinePoppedQueueAliases qv pair.frontField pair.backField PopInlineFront pair.arm1Body
    arm2NonEmpty = inlinePoppedQueueAliases qv pair.frontField pair.backField (PopInlineRev pair.revVar) pair.arm2NonEmpty
  if not (prefixSafe && trailingSafe && emptySafe) then Nothing
  else do
    arm1Check <- validateQueueArm qv pair.frontField pair.backField PopInlineFront arm1Body
    arm2Check <- validateQueueArm qv pair.frontField pair.backField (PopInlineRev pair.revVar) arm2NonEmpty
    if not (arm1Check.pushCount >= 1 && arm2Check.pushCount >= 1) then Nothing
    else if not (alphaEqQueueArms qv pair.frontField pair.backField pair.revVar arm1Body arm2NonEmpty) then Nothing
    else
      let
        elemMode = case parseScalarTuple2Ptr qv.elemTyStr of
          Just (Tuple t0 t1) | arm1Check.tuple2Ok && arm2Check.tuple2Ok ->
            QModeTuple2 t0 t1
          _ ->
            QModePlain qv.elemTyStr
      in
        Just
          { frontField: pair.frontField
          , backField: pair.backField
          , prefixStmts
          , arm1Body
          , arm2NonEmpty
          , arm2Empty: pair.arm2Empty
          , popSrc: PopInlineFront
          , elemMode
          , trailingStmts
          }

type PopPairMatch =
  { frontField :: String
  , backField :: String
  , arm1Body :: Array GoExpr
  , revVar :: String
  , arm2NonEmpty :: Array GoExpr
  , arm2Empty :: Array GoExpr
  }

tryPopPairAt :: QueueIterVar -> Array GoExpr -> Int -> Maybe { span :: Int, pair :: PopPairMatch }
tryPopPairAt qv stmts idx =
  case Array.index stmts idx of
    Just (GoIfElse (GoRaw c1) arm1 arm2Outer)
      | not (Array.null arm2Outer)
      , Just f1 <- parseDirectQueueFieldNotNil qv c1.text ->
          finishDirect 1 f1 arm1 arm2Outer
    Just (GoIfElse (GoRaw c1) arm1 [])
      | Just f1 <- parseDirectQueueFieldNotNil qv c1.text
      , Just (GoIfElse (GoRaw c2) arm2Outer []) <- Array.index stmts (idx + 1)
      , c2.text == ("(" <> qv.varName <> ".P_" <> f1 <> " == nil)") ->
          finishDirect 2 f1 arm1 arm2Outer
    _ ->
      case Array.slice idx (idx + 10) stmts of
        [ GoRaw l1, GoRaw d1, GoRaw u1, GoIfElse (GoRaw c1) arm1 [], GoRaw r1
        , GoRaw l2, GoRaw d2, GoRaw u2, GoIfElse (GoRaw c2) arm2Outer [], GoRaw r2
        ] | l1.text == "{" && r1.text == "}" && l2.text == "{" && r2.text == "}" ->
            finish 10 d1.text u1.text c1.text arm1 d2.text u2.text c2.text arm2Outer
        _ ->
          case Array.index stmts idx, Array.index stmts (idx + 1) of
            Just (GoBlock [ GoRaw d1, GoRaw u1, GoIfElse (GoRaw c1) arm1 [] ]),
            Just (GoBlock [ GoRaw d2, GoRaw u2, GoIfElse (GoRaw c2) arm2Outer [] ]) ->
              finish 2 d1.text u1.text c1.text arm1 d2.text u2.text c2.text arm2Outer
            _, _ -> Nothing
  where
  parseDirectQueueFieldNotNil qv' text
    | text == ("(" <> qv'.varName <> ".P_" <> qv'.fieldA <> " != nil)") = Just qv'.fieldA
    | text == ("(" <> qv'.varName <> ".P_" <> qv'.fieldB <> " != nil)") = Just qv'.fieldB
    | otherwise = Nothing

  finishDirect span f1 arm1 arm2Outer = do
    { revVar, revCall, cRev, arm2NonEmpty, arm2Empty } <- extractRevBranch (flattenBlocks arm2Outer)
    if cRev /= ("(" <> revVar <> " != nil)") then Nothing
    else
      let backField = if f1 == qv.fieldA then qv.fieldB else qv.fieldA
      in case revCall of
        GoCall (GoRef (SymbolReference sym)) [ GoRecordFieldAccess (GoVar qvName) bf ]
          | isListReverseSym sym.name && qvName == qv.varName && bf == backField ->
              Just
                { span
                , pair:
                    { frontField: f1
                    , backField
                    , arm1Body: flattenBlocks arm1
                    , revVar
                    , arm2NonEmpty: flattenBlocks arm2NonEmpty
                    , arm2Empty: flattenBlocks arm2Empty
                    }
                }
        _ -> Nothing

  finish span d1 u1 c1 arm1 d2 u2 c2 arm2Outer = do
    { revVar, revCall, cRev, arm2NonEmpty, arm2Empty } <- extractRevBranch (flattenBlocks arm2Outer)
    pair <- matchPopPairFields qv d1 u1 c1 (flattenBlocks arm1) d2 u2 c2 revVar revCall cRev (flattenBlocks arm2NonEmpty) (flattenBlocks arm2Empty)
    Just { span, pair }

  extractRevBranch xs = case Array.uncons xs of
    Just { head: GoAssign revVar revCall, tail: rest0 } ->
      let
        rest1 = case Array.uncons rest0 of
          Just { head: u, tail } | isIgnorableBlankUse revVar u -> tail
          _ -> rest0
      in case rest1 of
        [ GoIfElse (GoRaw cRev) arm2NonEmpty arm2Empty ] ->
          Just { revVar, revCall, cRev: cRev.text, arm2NonEmpty, arm2Empty }
        [ GoRaw declInner, GoIfElse (GoRaw cRev) arm2NonEmpty arm2Empty, GoMutate outerTmp (GoVar innerTmp) ]
          | parseVarDeclName declInner.text == Just innerTmp ->
            Just
              { revVar, revCall, cRev: cRev.text, arm2NonEmpty
              , arm2Empty: [ GoRaw declInner ] <> arm2Empty <> [ GoMutate outerTmp (GoVar innerTmp) ]
              }
        [ GoRaw declInner, GoIfElse (GoRaw cRev) arm2NonEmpty arm2Empty, GoMutate outerTmp (GoVar innerTmp), GoRaw gotoStmt ]
          | parseVarDeclName declInner.text == Just innerTmp
          , String.indexOf (Pattern "goto ") gotoStmt.text == Just 0 ->
            Just
              { revVar, revCall, cRev: cRev.text, arm2NonEmpty
              , arm2Empty: [ GoRaw declInner ] <> arm2Empty <> [ GoMutate outerTmp (GoVar innerTmp), GoRaw gotoStmt ]
              }
        [ GoRaw declInner, GoIfElse (GoRaw cRev) arm2NonEmpty arm2Empty, GoReturn (GoVar innerTmp) ]
          | parseVarDeclName declInner.text == Just innerTmp ->
            Just
              { revVar, revCall, cRev: cRev.text, arm2NonEmpty
              , arm2Empty: [ GoRaw declInner ] <> arm2Empty <> [ GoReturn (GoVar innerTmp) ]
              }
        _ -> Nothing
    _ -> Nothing

matchPopPairFields
  :: QueueIterVar -> String -> String -> String -> Array GoExpr
  -> String -> String -> String -> String -> GoExpr -> String -> Array GoExpr -> Array GoExpr
  -> Maybe PopPairMatch
matchPopPairFields qv d1 u1 c1 arm1 d2 u2 c2 revVar revCall cRev arm2NonEmpty arm2Empty = do
  Tuple t1 f1 <- parseQueueFieldTagDecl qv d1
  Tuple t2 f2 <- parseQueueFieldTagDecl qv d2
  if f1 /= f2 || u1 /= ("_ = " <> t1) || u2 /= ("_ = " <> t2) then Nothing
  else if c1 /= ("(" <> t1 <> " != nil)") || c2 /= ("(" <> t2 <> " == nil)") then Nothing
  else if cRev /= ("(" <> revVar <> " != nil)") then Nothing
  else do
    let backField = if f1 == qv.fieldA then qv.fieldB else qv.fieldA
    case revCall of
      GoCall (GoRef (SymbolReference sym)) [ GoRecordFieldAccess (GoVar qvName) bf ]
        | isListReverseSym sym.name && qvName == qv.varName && bf == backField ->
            Just { frontField: f1, backField, arm1Body: arm1, revVar, arm2NonEmpty, arm2Empty }
      _ -> Nothing

parseQueueFieldTagDecl :: QueueIterVar -> String -> Maybe (Tuple String String)
parseQueueFieldTagDecl qv text = do
  rest <- String.stripPrefix (Pattern "var ") text
  spIdx <- String.indexOf (Pattern " ") rest
  let tv = String.take spIdx rest
  let afterTv = String.drop (spIdx + 1) rest
  let mid = qv.consPtrTyStr <> " = " <> qv.varName <> ".P_"
  field <- String.stripPrefix (Pattern mid) afterTv
  if isSimpleIdent tv && (field == qv.fieldA || field == qv.fieldB) then
    Just (Tuple tv field)
  else
    Nothing

parseScalarTuple2Ptr :: String -> Maybe (Tuple String String)
parseScalarTuple2Ptr tyStr = do
  inner <- String.stripPrefix (Pattern "*Constructor_Data_Tuple_Tuple[") tyStr >>= String.stripSuffix (Pattern "]")
  commaIdx <- String.indexOf (Pattern ", ") inner
  let t0 = String.take commaIdx inner
  let t1 = String.drop (commaIdx + 2) inner
  if isSimpleScalarGoType t0 && isSimpleScalarGoType t1 then Just (Tuple t0 t1) else Nothing
  where
  isSimpleScalarGoType t = t == "int64" || t == "float64" || t == "bool" || t == "string"

checkSafeQueueExpr :: QueueArmCtx -> ArmCheckState -> GoExpr -> ArmCheckState
checkSafeQueueExpr ctx st expr
  | not st.ok = st
  | otherwise = case expr of
      -- Tuple2 projection on popped head: ((head)).V0 / .V1 or popRes.V0.V0.V0 / .V1
      GoConstructorAccess inner tSym _ idx true
        | isPoppedHeadExpr ctx.q ctx.frontField ctx.popSrc inner && tSym.name == "Constructor_Data_Tuple_Tuple" && (idx == 0 || idx == 1) ->
            st
      _ | Just (Tuple inner f) <- unwrapFieldAccess expr
        , isPoppedHeadExpr ctx.q ctx.frontField ctx.popSrc inner && (f == "V0" || f == "V1") ->
            st
      -- Plain popped head read
      _ | isPoppedHeadExpr ctx.q ctx.frontField ctx.popSrc expr ->
            st { tuple2Ok = false }
      GoVar x | Array.elem x ctx.forbidden -> st { ok = false }
      GoRaw { text } ->
        if Array.any (\v -> containsIdent v text) ctx.forbidden then st { ok = false } else st
      GoCall (GoFuncBlock [] body _) [] -> foldl (checkSafeQueueExpr ctx) st body
      GoCall (GoFuncLit [] body ret _) [] -> checkSafeQueueExpr ctx (foldl (checkSafeQueueExpr ctx) st body) ret
      GoFuncBlock _ body _ ->
        if Array.any (mentionsAny ctx.forbidden) body then st { ok = false } else st
      GoFuncLit _ body ret _ ->
        if Array.any (mentionsAny ctx.forbidden) body || mentionsAny ctx.forbidden ret then st { ok = false } else st
      GoFor _ _ -> st
      GoLetRec binds body ->
        if Array.any (\(Tuple _ b) -> mentionsAny ctx.forbidden b) binds then st { ok = false }
        else checkSafeQueueExpr ctx st body
      other -> foldGoExprChildren (checkSafeQueueExpr ctx) st other
  where
  mentionsAny vars e = Array.any (\v -> exprMentions v e) vars

-- | Check a fold/carrier IIFE `resVar := func() RecTy { ... }()` whose
-- | accumulator record holds the queue in field `qField`.
checkCarrierIife :: QueueArmCtx -> Array GoExpr -> String -> Maybe { qField :: String, pushCount :: Int, tuple2Ok :: Boolean }
checkCarrierIife ctx iifeStmts resGoVar =
  let
    -- Find `resGoVar := RecTy{..., qField: poppedQueue, ...}`
    initInfo = Array.findMap (\s -> case s of
      GoAssign dst (GoRecordDict (TypeRecord _) props) | dst == resGoVar ->
        Array.findMap (\(Tuple f val) ->
          if isPoppedQueueExpr ctx.q ctx.frontField ctx.backField ctx.popSrc val then Just f else Nothing) props
      _ -> Nothing) iifeStmts
  in case initInfo of
    Nothing -> Nothing
    Just qField ->
      let
        checkIifeStmts :: Set String -> ArmCheckState -> Array GoExpr -> ArmCheckState
        checkIifeStmts carriers st xs = foldl (checkIifeStmt carriers) st xs

        checkIifeStmt carriers st s
          | not st.ok = st
          | otherwise = case s of
              GoAssign dst (GoRecordDict (TypeRecord _) props) | dst == resGoVar ->
                foldl (\acc (Tuple f val) ->
                  if f == qField then acc
                  else checkSafeQueueExpr ctx acc val) st props
              GoAssign _ (GoVar src) | Set.member src carriers ->
                -- Handled by passing updated carrier set in GoForRange below
                st
              GoAssign dst rhs ->
                if Set.member dst carriers then st { ok = false }
                else checkSafeQueueExpr ctx st rhs
              GoMutate target rhs | Set.member target carriers ->
                checkCarrierRhs carriers st rhs
              GoMutate "_" (GoVar _) -> st
              GoMutate target rhs ->
                if Array.any (\v -> containsIdent v target) (ctx.forbidden <> Array.fromFoldable carriers) then
                  st { ok = false }
                else checkSafeQueueExpr ctx st rhs
              GoForRange header inner ->
                if Array.any (\v -> containsIdent v header) (ctx.forbidden <> Array.fromFoldable carriers) then
                  st { ok = false }
                else
                  -- Collect carrier aliases inside the loop (`accSnap := resGoVar`, `var __tN ...`)
                  let
                    innerCarriers = foldl (\cs is -> case is of
                      GoAssign snap (GoVar src) | Set.member src cs -> Set.insert snap cs
                      GoRaw { text } -> case parseVarDeclName text of
                        Just tv -> Set.insert tv cs
                        Nothing -> cs
                      _ -> cs) carriers inner
                  in checkIifeStmts innerCarriers st inner
              GoBlock inner -> checkIifeStmts carriers st inner
              GoIfElse cond y n ->
                let
                  st1 = checkSafeQueueExpr ctx st cond
                  st2 = checkIifeStmts carriers st1 y
                in checkIifeStmts carriers st2 n
              GoRaw { text } ->
                if Array.any (\v -> containsIdent v text) ctx.forbidden then st { ok = false }
                else if text == "{" || text == "}" || String.indexOf (Pattern "var ") text == Just 0 || String.indexOf (Pattern "goto ") text == Just 0 || String.indexOf (Pattern "end_branch_") text == Just 0 || String.indexOf (Pattern "_ = ") text == Just 0 then
                  st
                else if Array.any (\v -> containsIdent v text) (Array.fromFoldable carriers) then
                  st { ok = false }
                else st
              other -> checkSafeQueueExpr ctx st other

        checkCarrierRhs carriers st rhs = case rhs of
          GoVar x | Set.member x carriers -> st
          GoRecordDict (TypeRecord _) props ->
            foldl (\acc (Tuple f val) ->
              if f == qField then checkQueueFieldPush carriers acc val
              else checkSafeQueueExpr ctx acc val) st props
          _ -> st { ok = false }

        checkQueueFieldPush carriers st val = case val of
          GoRecordUpdateNative _ (GoRecordFieldAccess (GoVar c) qf)
            [ Tuple bf (GoConstructor _ sym _ [ pushedElem, GoRecordFieldAccess (GoRecordFieldAccess (GoVar c2) qf2) bf2 ]) ]
            | Set.member c carriers && c2 == c && qf == qField && qf2 == qField && bf == ctx.backField && bf2 == ctx.backField && sym.name == "Constructor_Data_List_Types_Cons" ->
                let
                  st1 = checkSafeQueueExpr ctx st pushedElem
                  isT2 = case pushedElem of
                    GoConstructor _ tSym _ [ _, _ ] -> tSym.name == "Constructor_Data_Tuple_Tuple"
                    _ -> false
                in
                  st1 { pushCount = st1.pushCount + 1, tuple2Ok = st1.tuple2Ok && isT2 }
          GoRecordFieldAccess (GoVar c) qf | Set.member c carriers && qf == qField -> st
          _ -> st { ok = false }

        res = checkIifeStmts (Set.singleton resGoVar) { ok: true, pushCount: 0, tuple2Ok: true } iifeStmts
      in
        if res.ok then Just { qField, pushCount: res.pushCount, tuple2Ok: res.tuple2Ok }
        else Nothing

exprMentionsCarrierQ :: Map String String -> GoExpr -> Boolean
exprMentionsCarrierQ carriers = go
  where
  go = case _ of
    GoRecordFieldAccess (GoVar v) f -> Map.lookup v carriers == Just f
    GoVar v -> Map.member v carriers
    GoRaw { text } -> Array.any (\v -> containsIdent v text) (Array.fromFoldable (Map.keys carriers))
    GoCall fn args -> go fn || Array.any go args
    GoSelector e _ -> go e
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ e -> go e
    GoRecordDict _ ps -> Array.any (go <<< snd) ps
    GoRecordUpdateNative _ o ps -> go o || Array.any (go <<< snd) ps
    GoConstructor _ _ _ args -> Array.any go args
    GoStructValue _ _ args -> Array.any go args
    GoBlock xs -> Array.any go xs
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    _ -> false

-- | Validate a queue pop arm (`arm1Body` or `arm2NonEmpty`) and confirm:
-- |   1. `q` / `rev` ONLY appear as `poppedHead`, `poppedQueue` (initializing a
-- |      local carrier IIFE or direct queue var), and `q_loop = carrier.qField`.
-- |   2. Inside the carrier, the ONLY mutation to the queue is pushing onto
-- |      `backField` via `&Cons{elem, cur.backField}`.
-- |   3. `q`, `q_loop`, `rev`, and the queue carrier never escape.
validateQueueArm :: QueueIterVar -> String -> String -> PopSource -> Array GoExpr -> Maybe { pushCount :: Int, tuple2Ok :: Boolean }
validateQueueArm qv frontField backField popSrc stmts =
  let
    q = qv.varName
    lp = qv.loopName
    forbidden = case popSrc of
      PopInlineRev rev -> [ q, lp, rev ]
      PopInlineFront -> [ q, lp ]
      PopHelperRes resVar -> [ q, lp, resVar ]
    ctx = { q, frontField, backField, popSrc, forbidden }
    checkRhs t2Ok e = checkSafeQueueExpr ctx { ok: true, pushCount: 0, tuple2Ok: t2Ok } e

    -- Top-level arm walk: tracks carrier outer var `resOuter -> qField`.
    stepArm st stmt
      | not st.ok = st
      | otherwise = case stmt of
          GoAssign dst (GoCall (GoFuncLit [] iifeStmts (GoVar resGoVar) _) []) ->
            case checkCarrierIife ctx iifeStmts resGoVar of
              Just info ->
                st
                  { carriers = Map.insert dst info.qField st.carriers
                  , pushCount = st.pushCount + info.pushCount
                  , tuple2Ok = st.tuple2Ok && info.tuple2Ok
                  }
              Nothing ->
                let s1 = checkRhs st.tuple2Ok (GoCall (GoFuncLit [] iifeStmts (GoVar resGoVar) TypeValue) [])
                in st { ok = s1.ok, tuple2Ok = s1.tuple2Ok }
          GoMutate target (GoRecordFieldAccess (GoVar resVar) qf)
            | target == lp && Map.lookup resVar st.carriers == Just qf ->
                st { updatedLoop = true }
          GoMutate target _ | target == lp ->
            st { ok = false }
          GoAssign dst rhs ->
            let s1 = checkRhs st.tuple2Ok rhs
            in st { ok = s1.ok && not (Array.elem dst forbidden) && not (exprMentionsCarrierQ st.carriers rhs), tuple2Ok = s1.tuple2Ok }
          GoMutate target rhs ->
            let s1 = checkRhs st.tuple2Ok rhs
            in st { ok = s1.ok && not (Array.any (\v -> containsIdent v target) forbidden) && not (exprMentionsCarrierQ st.carriers rhs), tuple2Ok = s1.tuple2Ok }
          GoContinue _ -> st
          GoRaw { text } ->
            if Array.any (\v -> containsIdent v text) forbidden then st { ok = false } else st
          other ->
            let s1 = checkRhs st.tuple2Ok other
            in st { ok = s1.ok && not (exprMentionsCarrierQ st.carriers other), tuple2Ok = s1.tuple2Ok }

    final = foldl stepArm { ok: true, carriers: Map.empty, pushCount: 0, tuple2Ok: true, updatedLoop: false } stmts
  in
    if final.ok && final.updatedLoop then Just { pushCount: final.pushCount, tuple2Ok: final.tuple2Ok }
    else Nothing

collectFifoPopHelpers :: Array GoDecl -> Map String FifoPopHelper
collectFifoPopHelpers decls =
  Map.fromFoldable (Array.mapMaybe matchDecl decls)
  where
  matchDecl :: GoDecl -> Maybe (Tuple String FifoPopHelper)
  matchDecl = case _ of
    GoFunctionDecl fn -> do
      helper <- matchFifoPopHelperFn fn.params fn.result fn.body
      Just (Tuple fn.name.name helper)
    _ -> Nothing

matchFifoPopHelperFn :: Array (Tuple String GoType) -> GoType -> GoExpr -> Maybe FifoPopHelper
matchFifoPopHelperFn params result body = do
  Tuple qParam qTy <- case params of
    [ p ] -> Just p
    _ -> Nothing
  Tuple f0 f1 <- case qTy of
    TypeRecord [ Tuple n0 (TypeStructPointer p0), Tuple n1 (TypeStructPointer p1) ]
      | p0.structName == "Constructor_Data_List_Types_Cons"
      , p1.structName == "Constructor_Data_List_Types_Cons"
      , p0.fullPath == p1.fullPath ->
          Just (Tuple n0 n1)
    _ -> Nothing
  returnsUnboxedTuple2 <- case result of
    TypeStructValue "Data.Maybe.Maybe" [ TypeStructValue "Data.Tuple.Tuple" [ elemRetTy, retQTy ], TypeBool ]
      | retQTy == qTy ->
          case elemRetTy of
            TypeStructValue "Data.Tuple.Tuple" [ _, _ ] -> Just true
            _ -> Just false
    _ -> Nothing
  let
    flat = flattenBlocks (case body of
      GoBlock xs -> xs
      other -> [ other ])
  -- Try both (front, back) field orientations.
  case matchHelperBody qParam f0 f1 returnsUnboxedTuple2 flat of
    Just h -> Just h
    Nothing -> matchHelperBody qParam f1 f0 returnsUnboxedTuple2 flat

matchHelperBody :: String -> String -> String -> Boolean -> Array GoExpr -> Maybe FifoPopHelper
matchHelperBody qParam frontField backField returnsUnboxedTuple2 stmts = do
  -- Expect `var tOut ...`, then branch 1 (`front != nil`), branch 2 (`front == nil`),
  -- optional Fail branch, `end_branch_*:`, `return tOut`.
  let n = Array.length stmts
  if n < 12 then Nothing
  else do
    s0 <- Array.index stmts 0
    tOut <- case s0 of
      GoRaw { text } -> parseVarDeclName text
      _ -> Nothing
    lastS <- Array.index stmts (n - 1)
    prevS <- Array.index stmts (n - 2)
    endLbl <- case prevS, lastS of
      GoRaw { text: lbl }, GoReturn (GoVar r) | r == tOut -> String.stripSuffix (Pattern ":") lbl
      _, _ -> Nothing
    let mid = Array.slice 1 (n - 2) stmts
    case Array.slice 0 10 mid of
      [ GoRaw l1, GoRaw d1, u1, GoIfElse (GoRaw c1) arm1 [], GoRaw r1
      , GoRaw l2, GoRaw d2, u2, GoIfElse (GoRaw c2) arm2 [], GoRaw r2
      ] | l1.text == "{" && r1.text == "}" && l2.text == "{" && r2.text == "}" -> do
          tag1 <- extractQueueFieldTagVar qParam frontField d1.text
          tag2 <- extractQueueFieldTagVar qParam frontField d2.text
          if not (isIgnorableBlankUse tag1 u1) || not (isIgnorableBlankUse tag2 u2) then Nothing
          else if c1.text /= ("(" <> tag1 <> " != nil)") || c2.text /= ("(" <> tag2 <> " == nil)") then Nothing
          else do
            checkFrontPopArm qParam frontField tOut endLbl (flattenBlocks arm1)
            checkBackRevPopArm qParam frontField backField tOut endLbl (flattenBlocks arm2)
            Just { frontField, backField, returnsUnboxedTuple2 }
      _ -> Nothing

extractQueueFieldTagVar :: String -> String -> String -> Maybe String
extractQueueFieldTagVar qParam field declText = do
  rest <- String.stripPrefix (Pattern "var ") declText
  spIdx <- String.indexOf (Pattern " ") rest
  let tagVar = String.take spIdx rest
  let afterTag = String.drop (spIdx + 1) rest
  _ <- String.stripSuffix (Pattern (" = " <> qParam <> ".P_" <> field)) afterTag
  Just tagVar

isHelperHeadExpr :: String -> String -> Maybe String -> GoExpr -> Boolean
isHelperHeadExpr qParam frontField mbRev e =
  let
    src = case mbRev of
      Nothing -> PopInlineFront
      Just rev -> PopInlineRev rev
  in
    if isPoppedHeadExpr qParam frontField src e then true
    else case e of
      -- Unbox Tuple2 IIFE: func() struct{V0 T0; V1 T1} { _tp := <head>; if _tp == nil { ... }; return Tuple{_tp.V0, _tp.V1} }()
      GoCall (GoFuncBlock [] [ GoAssign tpVar headExpr, GoIfElse _ _ _, GoReturn (GoStructValue "Data.Tuple.Tuple" _ [ GoSelector (GoVar t0) "V0", GoSelector (GoVar t1) "V1" ]) ] _) []
        | t0 == tpVar && t1 == tpVar -> isPoppedHeadExpr qParam frontField src headExpr
      _ -> false

checkFrontPopArm :: String -> String -> String -> String -> Array GoExpr -> Maybe Unit
checkFrontPopArm qParam frontField tOut endLbl arm = case arm of
  [ GoMutate dst (GoStructValue "Data.Maybe.Maybe" _ [ GoStructValue "Data.Tuple.Tuple" _ [ headExpr, qUpd ], GoRaw okLit ]), GoRaw gotoS ]
    | dst == tOut
    , okLit.text == "true"
    , gotoS.text == ("goto " <> endLbl)
    , isHelperHeadExpr qParam frontField Nothing headExpr
    , isPoppedQueueExpr qParam frontField "" PopInlineFront qUpd ->
        Just unit
  _ -> Nothing

checkBackRevPopArm :: String -> String -> String -> String -> String -> Array GoExpr -> Maybe Unit
checkBackRevPopArm qParam frontField backField tOut endLbl arm = case Array.uncons arm of
  Just { head: GoAssign revVar revCall, tail: rest0 } ->
    if not (isListReverseOfField qParam backField revCall) then Nothing
    else
      let
        rest1 = case Array.uncons rest0 of
          Just { head: u, tail } | isIgnorableBlankUse revVar u -> tail
          _ -> rest0
      in case rest1 of
        [ GoRaw declT, GoIfElse (GoRaw condRev) nonEmptyArm emptyArm, GoMutate dst (GoVar tIn), GoRaw gotoS ]
          | parseVarDeclName declT.text == Just tIn
          , condRev.text == ("(" <> revVar <> " != nil)")
          , dst == tOut
          , gotoS.text == ("goto " <> endLbl) -> do
              checkRevNonEmpty qParam frontField backField revVar tIn (flattenBlocks nonEmptyArm)
              checkRevEmpty tIn (flattenBlocks emptyArm)
        _ -> Nothing
  _ -> Nothing

isListReverseOfField :: String -> String -> GoExpr -> Boolean
isListReverseOfField qParam backField = case _ of
  GoCall fn [ arg ] -> isRevFn fn && isBackField arg
  _ -> false
  where
  isRevFn = case _ of
    GoRef (SymbolReference sym) -> String.contains (Pattern "___gopurs_list_reverse_") sym.name
    GoRef (LocalReference name) -> String.contains (Pattern "___gopurs_list_reverse_") name
    GoVar name -> String.contains (Pattern "___gopurs_list_reverse_") name
    _ -> false
  isBackField = case _ of
    GoRecordFieldAccess (GoVar x) f -> x == qParam && f == backField
    GoSelector (GoVar x) f -> x == qParam && (f == backField || f == ("P_" <> backField))
    _ -> false

checkRevNonEmpty :: String -> String -> String -> String -> String -> Array GoExpr -> Maybe Unit
checkRevNonEmpty qParam frontField backField revVar tIn arm = case arm of
  [ GoMutate dst (GoStructValue "Data.Maybe.Maybe" _ [ GoStructValue "Data.Tuple.Tuple" _ [ headExpr, qUpd ], GoRaw okLit ]) ]
    | dst == tIn
    , okLit.text == "true"
    , isHelperHeadExpr qParam frontField (Just revVar) headExpr
    , isPoppedQueueExpr qParam frontField backField (PopInlineRev revVar) qUpd ->
        Just unit
  _ -> Nothing

checkRevEmpty :: String -> Array GoExpr -> Maybe Unit
checkRevEmpty tIn arm = case arm of
  [ GoMutate dst (GoStructValue "Data.Maybe.Maybe" _ [ _, GoRaw okLit ]) ]
    | dst == tIn && okLit.text == "false" -> Just unit
  _ -> Nothing

matchFifoPopHelperLoop :: Map String FifoPopHelper -> QueueIterVar -> Array GoExpr -> Maybe QueueMatch
matchFifoPopHelperLoop helpers qv stmts =
  if Map.isEmpty helpers then Nothing
  else do
    let
      q = qv.varName
      lp = qv.loopName
      findCall idx =
        if idx >= Array.length stmts then Nothing
        else case tryHelperCallAt idx of
          Just found -> Just found
          Nothing -> findCall (idx + 1)
      extractCallName = case _ of
        GoRef (SymbolReference sym) -> Just sym.name
        GoRef (LocalReference name) -> Just name
        GoVar name -> Just name
        _ -> Nothing
      tryHelperCallAt idx = case Array.index stmts idx of
        Just (GoAssign popResVar (GoCall fnExpr [ GoVar argQ ]))
          | argQ == q -> do
              fnName <- extractCallName fnExpr
              helper <- Map.lookup fnName helpers
              let
                scanNext i kept = case Array.index stmts i of
                  Just s | isIgnorableBlankUse popResVar s -> scanNext (i + 1) kept
                  Just s@(GoRaw { text })
                    | isJust (parseVarDeclName text)
                    , not (containsIdent q text)
                    , not (containsIdent lp text)
                    , not (containsIdent popResVar text) ->
                        scanNext (i + 1) (Array.snoc kept s)
                  _ -> { nextIdx: i, kept }
                scanned = scanNext (idx + 1) []
              case Array.index stmts scanned.nextIdx of
                Just (GoIfElse cond thenStmts elseStmts) ->
                  if isNotOkCond popResVar cond then
                    Just { idx, span: scanned.nextIdx - idx + 1, keptPrefix: scanned.kept, popResVar, helper, emptyArm: flattenBlocks thenStmts, nonEmptyArm: flattenBlocks elseStmts }
                  else if isOkCond popResVar cond then
                    Just { idx, span: scanned.nextIdx - idx + 1, keptPrefix: scanned.kept, popResVar, helper, emptyArm: flattenBlocks elseStmts, nonEmptyArm: flattenBlocks thenStmts }
                  else Nothing
                _ -> Nothing
        _ -> Nothing
    found <- findCall 0
    let
      prefixStmts = Array.take found.idx stmts <> found.keptPrefix
      trailingStmts = Array.drop (found.idx + found.span) stmts
      prefixSafe = isQueuePrefixSafe qv prefixStmts
      trailingSafe = Array.all (\s -> not (exprMentions q s) && not (exprMentions lp s) && not (exprMentions found.popResVar s)) trailingStmts
      emptySafe = Array.all (\s -> not (exprMentions q s) && not (exprMentions lp s) && not (exprMentions found.popResVar s)) found.emptyArm
    if not (prefixSafe && trailingSafe && emptySafe) then Nothing
    else do
      let popSrc = PopHelperRes found.popResVar
      armCheck <- validateQueueArm qv found.helper.frontField found.helper.backField popSrc found.nonEmptyArm
      if armCheck.pushCount < 1 then Nothing
      else do
        elemMode <-
          if found.helper.returnsUnboxedTuple2 then
            case parseScalarTuple2Ptr qv.elemTyStr of
              Just (Tuple t0 t1) -> Just (QModeTuple2 t0 t1)
              Nothing -> Nothing
          else
            Just (QModePlain qv.elemTyStr)
        Just
          { frontField: found.helper.frontField
          , backField: found.helper.backField
          , prefixStmts
          , arm1Body: found.nonEmptyArm
          , arm2NonEmpty: found.nonEmptyArm
          , arm2Empty: found.emptyArm
          , popSrc
          , elemMode
          , trailingStmts
          }
  where
  isOkCond :: String -> GoExpr -> Boolean
  isOkCond v = case _ of
    GoSelector (GoVar x) "V1" -> x == v
    GoStructAccess (GoVar x) "V1" -> x == v
    GoRaw { text } -> text == (v <> ".V1") || text == ("(" <> v <> ".V1)")
    _ -> false

  isNotOkCond :: String -> GoExpr -> Boolean
  isNotOkCond v = case _ of
    GoPrefixOp "!" inner -> isOkCond v inner
    GoRaw { text } -> text == ("(!" <> v <> ".V1)") || text == ("!" <> v <> ".V1")
    _ -> false
