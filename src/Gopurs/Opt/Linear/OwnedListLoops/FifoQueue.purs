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
import Data.Maybe (Maybe(..), fromMaybe, isJust)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Ast.Printer (printGoExpr)
import Gopurs.Opt.Linear.OwnedListLoops.Common (containsIdent, exprMentions, extractConsElemType, isIgnorableBlankUse, isListReverseSym, isNilConsExpr, isSimpleIdent, parseVarDeclName)

type QueueIterVar =
  { varName :: String
  , loopName :: String
  , structTyStr :: String
  , fieldA :: String -- unprefixed PureScript field name (e.g. "back")
  , fieldB :: String -- unprefixed PureScript field name (e.g. "front")
  , consPtrTyStr :: String
  , elemTyStr :: String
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
data QueueElemMode
  = QModePlain String
  | QModeTuple2 String String -- T0, T1 scalar types for *Constructor_Data_Tuple_Tuple[T0, T1]
data PopSource
  = PopInlineFront
  | PopInlineRev String
  | PopHelperRes String
type FifoPopHelper =
  { frontField :: String
  , backField :: String
  , returnsUnboxedTuple2 :: Boolean
  }
type QueueMatch =
  { frontField :: String
  , backField :: String
  , prefixStmts :: Array GoExpr
  , arm1Body :: Array GoExpr
  , arm2NonEmpty :: Array GoExpr
  , arm2Empty :: Array GoExpr
  , popSrc :: PopSource
  , elemMode :: QueueElemMode
  , trailingStmts :: Array GoExpr
  }
flattenGoBlocks :: Array GoExpr -> Array GoExpr
flattenGoBlocks = Array.concatMap go
  where
  go = case _ of
    GoBlock inner -> flattenGoBlocks inner
    other -> [ other ]
applyFifoQueueRingBuffer
  :: Map String FifoPopHelper
  -> { preDecls :: Array GoExpr, stmts :: Array GoExpr }
  -> QueueIterVar
  -> { preDecls :: Array GoExpr, stmts :: Array GoExpr }
applyFifoQueueRingBuffer fifoPopHelpers acc qv =
  let flatStmts = flattenGoBlocks acc.stmts
  in case matchFifoQueueLoop qv flatStmts of
    Just m ->
      let rewritten = rewriteFifoQueueLoop qv m
      in { preDecls: acc.preDecls <> rewritten.preDecls, stmts: rewritten.stmts }
    Nothing -> case matchFifoPopHelperLoop fifoPopHelpers qv flatStmts of
      Just m ->
        let rewritten = rewriteFifoQueueLoop qv m
        in { preDecls: acc.preDecls <> rewritten.preDecls, stmts: rewritten.stmts }
      Nothing -> acc
matchFifoQueueLoop :: QueueIterVar -> Array GoExpr -> Maybe QueueMatch
matchFifoQueueLoop qv stmts = do
  let
    q = qv.varName
    lp = qv.loopName
    -- Find the two consecutive queue pop blocks (either flat `rawGo "{" ... rawGo "}"`
    -- pairs emitted by ControlExprs, or structured `GoBlock` pairs).
    findPopPair idx =
      if idx >= Array.length stmts then Nothing
      else case tryPopPairAt qv stmts idx of
        Just found -> Just { idx, span: found.span, pair: found.pair }
        Nothing -> findPopPair (idx + 1)
  { idx, span, pair } <- findPopPair 0
  let
    prefixStmts = Array.take idx stmts
    trailingStmts = Array.drop (idx + span) stmts
    iterDeclText = "var " <> q <> " " <> qv.structTyStr <> " = " <> lp
    iterUseText = "_ = " <> q
    loopUseText = "_ = " <> lp
    -- Prefix must only contain loop header / iteration bindings and not leak q or q_loop.
    prefixSafe = Array.all (\s -> case s of
      GoRaw { text } ->
        text == iterDeclText || text == iterUseText || text == loopUseText
          || (not (containsIdent q text) && not (containsIdent lp text))
      other -> not (exprMentions q other) && not (exprMentions lp other)) prefixStmts
    -- Trailing statements (if any) must be dead/unreachable fail or not mention q/q_loop.
    trailingSafe = Array.all (\s -> not (exprMentions q s) && not (exprMentions lp s)) trailingStmts
    emptySafe = Array.all (\s -> not (exprMentions q s) && not (exprMentions lp s) && not (exprMentions pair.revVar s)) pair.arm2Empty
    -- Inline leading immutable single-use local aliases for popped head/queue
    -- (emitted when PBO inlines an unexported `popQ` helper into the loop body).
    arm1Body = inlinePoppedQueueAliases qv pair.frontField pair.backField PopInlineFront pair.arm1Body
    arm2NonEmpty = inlinePoppedQueueAliases qv pair.frontField pair.backField (PopInlineRev pair.revVar) pair.arm2NonEmpty
  if not (prefixSafe && trailingSafe && emptySafe) then Nothing
  else do
    -- Validate arm1 uses q / q_loop exclusively via pop head, thread q1, push onto back, assign q_loop.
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
tryPopPairAt
  :: QueueIterVar
  -> Array GoExpr
  -> Int
  -> Maybe { span :: Int, pair :: { frontField :: String, backField :: String, arm1Body :: Array GoExpr, revVar :: String, arm2NonEmpty :: Array GoExpr, arm2Empty :: Array GoExpr } }
tryPopPairAt qv stmts idx =
  case Array.slice idx (idx + 10) stmts of
    [ GoRaw l1, GoRaw d1, GoRaw u1, GoIfElse (GoRaw c1) arm1 [], GoRaw r1
    , GoRaw l2, GoRaw d2, GoRaw u2, GoIfElse (GoRaw c2) arm2Outer [], GoRaw r2
    ] | l1.text == "{" && r1.text == "}" && l2.text == "{" && r2.text == "}" -> do
        { revVar, revCall, cRev, arm2NonEmpty, arm2Empty } <- extractRevBranch (flattenGoBlocks arm2Outer)
        matchPopPairFields qv d1.text u1.text c1.text (flattenGoBlocks arm1) d2.text u2.text c2.text revVar revCall cRev (flattenGoBlocks arm2NonEmpty) (flattenGoBlocks arm2Empty)
          <#> \pair -> { span: 10, pair }
    _ ->
      case Array.index stmts idx, Array.index stmts (idx + 1) of
        Just (GoBlock [ GoRaw d1, GoRaw u1, GoIfElse (GoRaw c1) arm1 [] ]),
        Just (GoBlock [ GoRaw d2, GoRaw u2, GoIfElse (GoRaw c2) arm2Outer [] ]) -> do
          { revVar, revCall, cRev, arm2NonEmpty, arm2Empty } <- extractRevBranch (flattenGoBlocks arm2Outer)
          matchPopPairFields qv d1.text u1.text c1.text (flattenGoBlocks arm1) d2.text u2.text c2.text revVar revCall cRev (flattenGoBlocks arm2NonEmpty) (flattenGoBlocks arm2Empty)
            <#> \pair -> { span: 2, pair }
        _, _ -> Nothing
  where
  extractRevBranch xs = case Array.uncons xs of
    Just { head: GoAssign revVar revCall, tail: rest0 } ->
      let
        rest1 = case Array.uncons rest0 of
          Just { head: u, tail } | isIgnorableBlankUse revVar u -> tail
          _ -> rest0
      in case rest1 of
        [ GoIfElse (GoRaw cRev) arm2NonEmpty arm2Empty ] ->
          Just { revVar, revCall, cRev: cRev.text, arm2NonEmpty, arm2Empty }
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
  :: QueueIterVar
  -> String -> String -> String -> Array GoExpr
  -> String -> String -> String -> String -> GoExpr -> String -> Array GoExpr -> Array GoExpr
  -> Maybe { frontField :: String, backField :: String, arm1Body :: Array GoExpr, revVar :: String, arm2NonEmpty :: Array GoExpr, arm2Empty :: Array GoExpr }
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
unwrapFieldAccess :: GoExpr -> Maybe (Tuple GoExpr String)
unwrapFieldAccess = case _ of
  GoSelector inner f -> Just (Tuple inner f)
  GoStructAccess inner f -> Just (Tuple inner f)
  _ -> Nothing
isPoppedHeadExpr :: String -> String -> PopSource -> GoExpr -> Boolean
isPoppedHeadExpr q frontField src e = case src, e of
  PopInlineFront, GoConstructorAccess (GoRecordFieldAccess (GoVar x) f) sym _ 0 true ->
    x == q && f == frontField && sym.name == "Constructor_Data_List_Types_Cons"
  PopInlineRev rev, GoConstructorAccess (GoVar x) sym _ 0 true ->
    x == rev && sym.name == "Constructor_Data_List_Types_Cons"
  PopHelperRes resVar, _ ->
    case unwrapFieldAccess e of
      Just (Tuple mid "V0") -> case unwrapFieldAccess mid of
        Just (Tuple (GoVar x) "V0") -> x == resVar
        _ -> false
      _ -> false
  _, _ -> false
isPoppedQueueExpr :: String -> String -> String -> PopSource -> GoExpr -> Boolean
isPoppedQueueExpr q frontField backField src e = case src, e of
  PopInlineFront, GoRecordUpdateNative _ (GoVar x) [ Tuple f (GoConstructorAccess (GoRecordFieldAccess (GoVar x2) f2) sym _ 1 true) ] ->
    x == q && x2 == q && f == frontField && f2 == frontField && sym.name == "Constructor_Data_List_Types_Cons"
  PopInlineRev rev, GoRecordDict (TypeRecord _) props ->
    Array.length props == 2
      && Array.any (\(Tuple f v) -> f == backField && isNilConsExpr v) props
      && Array.any (\(Tuple f v) -> f == frontField && case v of
          GoConstructorAccess (GoVar x) sym _ 1 true -> x == rev && sym.name == "Constructor_Data_List_Types_Cons"
          _ -> false) props
  PopHelperRes resVar, _ ->
    case unwrapFieldAccess e of
      Just (Tuple mid "V1") -> case unwrapFieldAccess mid of
        Just (Tuple (GoVar x) "V0") -> x == resVar
        _ -> false
      _ -> false
  _, _ -> false

-- Inline leading local `h := poppedHead` and `q1 := poppedQueue` alias bindings
-- produced when PBO inlines an unexported `popQ` helper into the loop body.
-- Each alias is checked independently so a safe popped-head alias unboxes Tuple2
-- fields while any alias mentioned in GoRaw or mutated stays intact in prefix.
inlinePoppedQueueAliases :: QueueIterVar -> String -> String -> PopSource -> Array GoExpr -> Array GoExpr
inlinePoppedQueueAliases qv frontField backField popSrc stmts =
  let
    q = qv.varName
    -- Walk past contiguous leading head/queue bindings and blank discards.
    splitLeading idx acc = case Array.index stmts idx of
      Nothing -> acc
      Just s -> case s of
        GoAssign v rhs
          | not (Map.member v acc.candidates)
          , isPoppedQueueExpr q frontField backField popSrc rhs ->
              splitLeading (idx + 1)
                (acc { candidates = Map.insert v { rhs, isQueue: true, stmt: s } acc.candidates
                     , order = Array.snoc acc.order v })
        GoAssign v rhs
          | not (Map.member v acc.candidates)
          , isPoppedHeadExpr q frontField popSrc rhs ->
              splitLeading (idx + 1)
                (acc { candidates = Map.insert v { rhs, isQueue: false, stmt: s } acc.candidates
                     , order = Array.snoc acc.order v })
        other | isBlankDiscard other ->
              splitLeading (idx + 1) (acc { blanks = Array.snoc acc.blanks other })
        _ -> acc { rest = Array.drop idx stmts }

    isBlankDiscard = case _ of
      GoMutate "_" (GoVar _) -> true
      GoRaw { text } -> String.stripPrefix (Pattern "_ = ") (String.trim text) /= Nothing
      _ -> false

    found = splitLeading 0 { candidates: Map.empty, order: [], blanks: [], rest: [] }
  in
    if Map.isEmpty found.candidates then stmts
    else
      let
        isEligible v info =
          not (varMutatedOrShadowed v found.rest)
            && (if info.isQueue then countVarUses v found.rest <= 1 else true)
        subs = foldl
          (\m v -> case Map.lookup v found.candidates of
            Just info | isEligible v info -> Map.insert v info.rhs m
            _ -> m)
          Map.empty
          found.order
        keptStmts = Array.mapMaybe
          (\v -> if Map.member v subs then Nothing
                 else map _.stmt (Map.lookup v found.candidates))
          found.order
        keptBlanks = Array.filter
          (\b -> not (Array.any (\v -> isIgnorableBlankUse v b) (Array.fromFoldable (Map.keys subs))))
          found.blanks
      in
        if Map.isEmpty subs then stmts
        else keptStmts <> keptBlanks <> map (substAliasExpr subs) found.rest
  where
  varMutatedOrShadowed v = Array.any check
    where
    check = case _ of
      GoAssign k e -> k == v || check e
      GoMutate k e -> k == v || containsIdent v k || check e
      GoRaw { text } -> containsIdent v text
      GoBlock ss -> Array.any check ss
      GoIfElse c y n -> check c || Array.any check y || Array.any check n
      GoFor _ ss -> Array.any check ss
      GoForRange h ss -> containsIdent v h || Array.any check ss
      GoFuncBlock ps ss _ -> Array.any (\(Tuple p _) -> p == v) ps || Array.any check ss
      GoFuncLit ps ss r _ -> Array.any (\(Tuple p _) -> p == v) ps || Array.any check ss || check r
      GoCall fn args -> check fn || Array.any check args
      GoReturn e -> check e
      GoRecordDict _ ps -> Array.any (check <<< snd) ps
      GoRecordUpdateNative _ o ps -> check o || Array.any (check <<< snd) ps
      GoConstructor _ _ _ args -> Array.any check args
      GoStructValue _ _ args -> Array.any check args
      GoBinOp _ l r -> check l || check r
      GoPrefixOp _ e -> check e
      GoSelector e _ -> check e
      GoConstructorAccess e _ _ _ _ -> check e
      GoRecordFieldAccess e _ -> check e
      GoStructAccess e _ -> check e
      _ -> false

  countVarUses v = foldl (\acc s -> acc + countExpr s) 0
    where
    countExpr = case _ of
      GoVar x -> if x == v then 1 else 0
      GoBlock ss -> foldl (\a s -> a + countExpr s) 0 ss
      GoIfElse c y n -> countExpr c + foldl (\a s -> a + countExpr s) 0 y + foldl (\a s -> a + countExpr s) 0 n
      GoFor _ ss -> foldl (\a s -> a + countExpr s) 0 ss
      GoForRange _ ss -> foldl (\a s -> a + countExpr s) 0 ss
      GoFuncBlock _ ss _ -> foldl (\a s -> a + countExpr s) 0 ss
      GoFuncLit _ ss r _ -> foldl (\a s -> a + countExpr s) 0 ss + countExpr r
      GoAssign _ e -> countExpr e
      GoMutate _ e -> countExpr e
      GoReturn e -> countExpr e
      GoCall fn args -> countExpr fn + foldl (\a s -> a + countExpr s) 0 args
      GoTypeApply fn _ -> countExpr fn
      GoSelector e _ -> countExpr e
      GoConstructor _ _ _ args -> foldl (\a s -> a + countExpr s) 0 args
      GoConstructorDict _ args -> foldl (\a s -> a + countExpr s) 0 args
      GoConstructorAccess e _ _ _ _ -> countExpr e
      GoBoxStructPointer _ e -> countExpr e
      GoBoxIntArray e -> countExpr e
      GoUnboxIntArray e -> countExpr e
      GoFreshFilterArray e -> countExpr e
      GoStructValue _ _ args -> foldl (\a s -> a + countExpr s) 0 args
      GoRecordDict _ ps -> foldl (\a (Tuple _ e) -> a + countExpr e) 0 ps
      GoRecordUpdateNative _ o ps -> countExpr o + foldl (\a (Tuple _ e) -> a + countExpr e) 0 ps
      GoRecordUpdateDict o ps -> countExpr o + foldl (\a (Tuple _ e) -> a + countExpr e) 0 ps
      GoRecordAccess e _ -> countExpr e
      GoStructAccess e _ -> countExpr e
      GoRecordFieldAccess e _ -> countExpr e
      GoBinOp _ l r -> countExpr l + countExpr r
      GoPrefixOp _ e -> countExpr e
      GoTypeAssertion e _ -> countExpr e
      GoIndex e i -> countExpr e + countExpr i
      _ -> 0

  substAliasExpr subs = go
    where
    go = case _ of
      GoVar x -> fromMaybe (GoVar x) (Map.lookup x subs)
      GoBlock ss -> GoBlock (map go ss)
      GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
      GoFor lbl ss -> GoFor lbl (map go ss)
      GoForRange h ss -> GoForRange h (map go ss)
      GoFuncBlock ps ss rt -> GoFuncBlock ps (map go ss) rt
      GoFuncLit ps ss r rt -> GoFuncLit ps (map go ss) (go r) rt
      GoAssign k e -> GoAssign k (go e)
      GoMutate k e -> GoMutate k (go e)
      GoReturn e -> GoReturn (go e)
      GoCall fn args -> GoCall (go fn) (map go args)
      GoTypeApply fn tys -> GoTypeApply (go fn) tys
      GoSelector e f -> GoSelector (go e) f
      GoConstructor tag sym tys args -> GoConstructor tag sym tys (map go args)
      GoConstructorDict tag args -> GoConstructorDict tag (map go args)
      GoConstructorAccess e sym tys i b -> GoConstructorAccess (go e) sym tys i b
      GoBoxStructPointer h e -> GoBoxStructPointer h (go e)
      GoBoxIntArray e -> GoBoxIntArray (go e)
      GoUnboxIntArray e -> GoUnboxIntArray (go e)
      GoFreshFilterArray e -> GoFreshFilterArray (go e)
      GoStructValue n tys args -> GoStructValue n tys (map go args)
      GoRecordDict ty ps -> GoRecordDict ty (map (map go) ps)
      GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (go o) (map (map go) ps)
      GoRecordUpdateDict o ps -> GoRecordUpdateDict (go o) (map (map go) ps)
      GoRecordUpdateStatic o sz u1 u2 -> GoRecordUpdateStatic (go o) sz (map (map go) u1) (map (map go) u2)
      GoRecordAccess e f -> GoRecordAccess (go e) f
      GoStructAccess e f -> GoStructAccess (go e) f
      GoRecordFieldAccess e f -> GoRecordFieldAccess (go e) f
      GoRecordAccessStatic e sz i -> GoRecordAccessStatic (go e) sz i
      GoBinOp op l r -> GoBinOp op (go l) (go r)
      GoPrefixOp op e -> GoPrefixOp op (go e)
      GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
      GoIndex e i -> GoIndex (go e) (go i)
      other -> other
-- Validate a queue pop arm (`arm1Body` or `arm2NonEmpty`) and confirm:
--   1. `q` / `rev` ONLY appear as `poppedHead`, `poppedQueue` (initializing a
--      local carrier IIFE or direct queue var), and `q_loop = carrier.qField`.
--   2. Inside the carrier, the ONLY mutation to the queue is pushing onto
--      `backField` via `&Cons{elem, cur.backField}`.
--   3. `q`, `q_loop`, `rev`, and the queue carrier never escape.
validateQueueArm
  :: QueueIterVar
  -> String
  -> String
  -> PopSource
  -> Array GoExpr
  -> Maybe { pushCount :: Int, tuple2Ok :: Boolean }
validateQueueArm qv frontField backField popSrc stmts =
  let
    q = qv.varName
    lp = qv.loopName
    forbidden = case popSrc of
      PopInlineRev rev -> [ q, lp, rev ]
      PopInlineFront -> [ q, lp ]
      PopHelperRes resVar -> [ q, lp, resVar ]

    mentionsAny vars expr = Array.any (\v -> exprMentions v expr) vars

    -- Check a fold/carrier IIFE `resVar := func() RecTy { ... }()` whose
    -- accumulator record holds the queue in field `qField`.
    checkCarrierIife iifeStmts resGoVar =
      let
        -- Find `resGoVar := RecTy{..., qField: poppedQueue, ...}`
        initInfo = Array.findMap (\s -> case s of
          GoAssign dst (GoRecordDict (TypeRecord _) props) | dst == resGoVar ->
            Array.findMap (\(Tuple f val) ->
              if isPoppedQueueExpr q frontField backField popSrc val then Just f else Nothing) props
          _ -> Nothing) iifeStmts
      in case initInfo of
        Nothing -> Nothing
        Just qField ->
          let
            -- Walk iifeStmts ensuring resGoVar / accSnap / tmp vars never leak qField
            -- and every update to qField is either identity or Cons-push onto backField.
            checkIifeStmts carriers st xs = foldl (checkIifeStmt carriers) st xs

            checkIifeStmt carriers st s
              | not st.ok = st
              | otherwise = case s of
                  GoAssign dst (GoRecordDict (TypeRecord _) props) | dst == resGoVar ->
                    foldl (\acc (Tuple f val) ->
                      if f == qField then acc
                      else checkSafeExpr acc val) st props
                  GoAssign _ (GoVar src) | Set.member src carriers ->
                    -- Handled by passing updated carrier set in GoForRange below
                    st
                  GoAssign dst rhs ->
                    if Set.member dst carriers then st { ok = false }
                    else checkSafeExpr st rhs
                  GoMutate target rhs | Set.member target carriers ->
                    checkCarrierRhs carriers st rhs
                  GoMutate "_" (GoVar _) -> st
                  GoMutate target rhs ->
                    if Array.any (\v -> containsIdent v target) (forbidden <> Array.fromFoldable carriers) then
                      st { ok = false }
                    else checkSafeExpr st rhs
                  GoForRange header inner ->
                    if Array.any (\v -> containsIdent v header) (forbidden <> Array.fromFoldable carriers) then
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
                      st1 = checkSafeExpr st cond
                      st2 = checkIifeStmts carriers st1 y
                    in checkIifeStmts carriers st2 n
                  GoRaw { text } ->
                    if Array.any (\v -> containsIdent v text) forbidden then st { ok = false }
                    else if text == "{" || text == "}" || String.indexOf (Pattern "var ") text == Just 0 || String.indexOf (Pattern "goto ") text == Just 0 || String.indexOf (Pattern "end_branch_") text == Just 0 || String.indexOf (Pattern "_ = ") text == Just 0 then
                      st
                    else if Array.any (\v -> containsIdent v text) (Array.fromFoldable carriers) then
                      st { ok = false }
                    else st
                  other -> checkSafeExpr st other

            checkCarrierRhs carriers st rhs = case rhs of
              GoVar x | Set.member x carriers -> st
              GoRecordDict (TypeRecord _) props ->
                foldl (\acc (Tuple f val) ->
                  if f == qField then checkQueueFieldPush carriers acc val
                  else checkSafeExpr acc val) st props
              _ -> st { ok = false }

            checkQueueFieldPush carriers st val = case val of
              GoRecordUpdateNative _ (GoRecordFieldAccess (GoVar c) qf)
                [ Tuple bf (GoConstructor _ sym _ [ pushedElem, GoRecordFieldAccess (GoRecordFieldAccess (GoVar c2) qf2) bf2 ]) ]
                | Set.member c carriers && c2 == c && qf == qField && qf2 == qField && bf == backField && bf2 == backField && sym.name == "Constructor_Data_List_Types_Cons" ->
                    let
                      st1 = checkSafeExpr st pushedElem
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

    checkSafeExpr :: { ok :: Boolean, pushCount :: Int, tuple2Ok :: Boolean } -> GoExpr -> { ok :: Boolean, pushCount :: Int, tuple2Ok :: Boolean }
    checkSafeExpr st expr
      | not st.ok = st
      | otherwise = case expr of
          -- Tuple2 projection on popped head: ((head)).V0 / .V1 or popRes.V0.V0.V0 / .V1
          GoConstructorAccess inner tSym _ idx true
            | isPoppedHeadExpr q frontField popSrc inner && tSym.name == "Constructor_Data_Tuple_Tuple" && (idx == 0 || idx == 1) ->
                st
          _ | Just (Tuple inner f) <- unwrapFieldAccess expr
            , isPoppedHeadExpr q frontField popSrc inner && (f == "V0" || f == "V1") ->
                st
          -- Plain popped head read
          _ | isPoppedHeadExpr q frontField popSrc expr ->
                st { tuple2Ok = false }
          GoVar x | Array.elem x forbidden -> st { ok = false }
          GoRaw { text } ->
            if Array.any (\v -> containsIdent v text) forbidden then st { ok = false } else st
          GoCall (GoFuncBlock [] body _) [] -> foldl checkInnerStmt st body
          GoCall (GoFuncLit [] body ret _) [] -> checkSafeExpr (foldl checkInnerStmt st body) ret
          GoFuncBlock _ body _ ->
            if Array.any (\s -> mentionsAny forbidden s) body then st { ok = false } else st
          GoFuncLit _ body ret _ ->
            if Array.any (\s -> mentionsAny forbidden s) body || mentionsAny forbidden ret then st { ok = false } else st
          GoCall fn args -> foldl checkSafeExpr (checkSafeExpr st fn) args
          GoTypeApply fn _ -> checkSafeExpr st fn
          GoSelector e _ -> checkSafeExpr st e
          GoBlock inner -> foldl checkInnerStmt st inner
          GoReturn e -> checkSafeExpr st e
          GoAssign _ e -> checkSafeExpr st e
          GoMutate _ e -> checkSafeExpr st e
          GoIfElse c y n -> foldl checkInnerStmt (foldl checkInnerStmt (checkSafeExpr st c) y) n
          GoForRange _ inner -> foldl checkInnerStmt st inner
          GoConstructor _ _ _ args -> foldl checkSafeExpr st args
          GoConstructorDict _ args -> foldl checkSafeExpr st args
          GoConstructorAccess e _ _ _ _ -> checkSafeExpr st e
          GoBoxStructPointer _ e -> checkSafeExpr st e
          GoBoxIntArray e -> checkSafeExpr st e
          GoUnboxIntArray e -> checkSafeExpr st e
          GoFreshFilterArray e -> checkSafeExpr st e
          GoStructValue _ _ args -> foldl checkSafeExpr st args
          GoRecordDict _ props -> foldl (\s (Tuple _ e) -> checkSafeExpr s e) st props
          GoRecordUpdateNative _ orig props -> foldl (\s (Tuple _ e) -> checkSafeExpr s e) (checkSafeExpr st orig) props
          GoRecordUpdateDict orig props -> foldl (\s (Tuple _ e) -> checkSafeExpr s e) (checkSafeExpr st orig) props
          GoRecordUpdateStatic orig _ u1 u2 ->
            foldl (\s (Tuple _ e) -> checkSafeExpr s e)
              (foldl (\s (Tuple _ e) -> checkSafeExpr s e) (checkSafeExpr st orig) u1)
              u2
          GoRecordAccess e _ -> checkSafeExpr st e
          GoStructAccess e _ -> checkSafeExpr st e
          GoRecordFieldAccess e _ -> checkSafeExpr st e
          GoRecordAccessStatic e _ _ -> checkSafeExpr st e
          GoBinOp _ l r -> checkSafeExpr (checkSafeExpr st l) r
          GoPrefixOp _ e -> checkSafeExpr st e
          GoTypeAssertion e _ -> checkSafeExpr st e
          GoIndex e i -> checkSafeExpr (checkSafeExpr st e) i
          GoIIFE _ b body -> checkSafeExpr (checkSafeExpr st b) body
          GoLetRec binds body ->
            if Array.any (\(Tuple _ b) -> mentionsAny forbidden b) binds then st { ok = false }
            else checkSafeExpr st body
          GoBranch bs d ->
            checkSafeExpr (foldl (\s (Tuple c b) -> checkSafeExpr (checkSafeExpr s c) b) st bs) d
          _ -> st

    checkInnerStmt :: { ok :: Boolean, pushCount :: Int, tuple2Ok :: Boolean } -> GoExpr -> { ok :: Boolean, pushCount :: Int, tuple2Ok :: Boolean }
    checkInnerStmt st = case _ of
      GoAssign _ e -> checkSafeExpr st e
      GoMutate _ e -> checkSafeExpr st e
      GoReturn e -> checkSafeExpr st e
      GoBlock inner -> foldl checkInnerStmt st inner
      GoIfElse c y n -> foldl checkInnerStmt (foldl checkInnerStmt (checkSafeExpr st c) y) n
      GoForRange _ inner -> foldl checkInnerStmt st inner
      other -> checkSafeExpr st other

    -- Top-level arm walk: tracks carrier outer var `resOuter -> qField`.
    stepArm st stmt
      | not st.ok = st
      | otherwise = case stmt of
          GoAssign dst (GoCall (GoFuncLit [] iifeStmts (GoVar resGoVar) _) []) ->
            case checkCarrierIife iifeStmts resGoVar of
              Just info ->
                st
                  { carriers = Map.insert dst info.qField st.carriers
                  , pushCount = st.pushCount + info.pushCount
                  , tuple2Ok = st.tuple2Ok && info.tuple2Ok
                  }
              Nothing ->
                let s1 = checkSafeExpr { ok: true, pushCount: 0, tuple2Ok: st.tuple2Ok } (GoCall (GoFuncLit [] iifeStmts (GoVar resGoVar) TypeValue) [])
                in st { ok = s1.ok, tuple2Ok = s1.tuple2Ok }
          GoMutate target (GoRecordFieldAccess (GoVar resVar) qf)
            | target == lp && Map.lookup resVar st.carriers == Just qf ->
                st { updatedLoop = true }
          GoMutate target _ | target == lp ->
            st { ok = false }
          GoAssign dst rhs ->
            let s1 = checkSafeExpr { ok: true, pushCount: 0, tuple2Ok: st.tuple2Ok } rhs
            in st { ok = s1.ok && not (Array.elem dst forbidden) && not (exprMentionsCarrierQ st.carriers rhs), tuple2Ok = s1.tuple2Ok }
          GoMutate target rhs ->
            let s1 = checkSafeExpr { ok: true, pushCount: 0, tuple2Ok: st.tuple2Ok } rhs
            in st { ok = s1.ok && not (Array.any (\v -> containsIdent v target) forbidden) && not (exprMentionsCarrierQ st.carriers rhs), tuple2Ok = s1.tuple2Ok }
          GoContinue _ -> st
          GoRaw { text } ->
            if Array.any (\v -> containsIdent v text) forbidden then st { ok = false } else st
          other ->
            let s1 = checkSafeExpr { ok: true, pushCount: 0, tuple2Ok: st.tuple2Ok } other
            in st { ok = s1.ok && not (exprMentionsCarrierQ st.carriers other), tuple2Ok = s1.tuple2Ok }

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

    final = foldl stepArm { ok: true, carriers: Map.empty, pushCount: 0, tuple2Ok: true, updatedLoop: false } stmts
  in
    if final.ok && final.updatedLoop then Just { pushCount: final.pushCount, tuple2Ok: final.tuple2Ok }
    else Nothing
-- Structural alpha-equivalence between arm1 (`q.front != nil`) and arm2NonEmpty (`rev != nil`)
-- after replacing `poppedHead -> __CANON_HEAD` and `poppedQueue -> __CANON_Q1` and normalizing
-- locally introduced variable & branch label names in deterministic encounter order.
alphaEqQueueArms :: QueueIterVar -> String -> String -> String -> Array GoExpr -> Array GoExpr -> Boolean
alphaEqQueueArms qv frontField backField revVar arm1 arm2 =
  canonicalizeQueueArm qv frontField backField Nothing arm1
    == canonicalizeQueueArm qv frontField backField (Just revVar) arm2
canonicalizeQueueArm :: QueueIterVar -> String -> String -> Maybe String -> Array GoExpr -> Array GoExpr
canonicalizeQueueArm qv frontField backField mbRev stmts =
  (goStmts { env: Map.empty, next: 0 } stmts).stmts
  where
  q = qv.varName
  bindName st name =
    let canon = "__c" <> show st.next
    in { st: { env: Map.insert name canon st.env, next: st.next + 1 }, canon }
  lookupName st name = fromMaybe name (Map.lookup name st.env)

  goStmts st xs =
    foldl
      (\acc s ->
        let r = goStmt acc.st s
        in { st: r.st, stmts: Array.snoc acc.stmts r.stmt })
      { st, stmts: [] }
      xs

  goStmt st = case _ of
    GoAssign dst rhs ->
      let
        rr = goExpr st rhs
        b = bindName rr.st dst
      in { st: b.st, stmt: GoAssign b.canon rr.expr }
    GoMutate dst rhs ->
      let
        rr = goExpr st rhs
      in { st: rr.st, stmt: GoMutate (lookupName rr.st dst) rr.expr }
    GoForRange header inner ->
      let
        -- Normalize `_, v_fl_N := range arr_go_fl_N`
        rH = canonRangeHeader st header
        rI = goStmts rH.st inner
      in { st: rI.st, stmt: GoForRange rH.header rI.stmts }
    GoBlock inner ->
      let r = goStmts st inner
      in { st: r.st, stmt: GoBlock r.stmts }
    GoIfElse c y n ->
      let
        rc = goExpr st c
        ry = goStmts rc.st y
        rn = goStmts ry.st n
      in { st: rn.st, stmt: GoIfElse rc.expr ry.stmts rn.stmts }
    GoReturn e ->
      let r = goExpr st e
      in { st: r.st, stmt: GoReturn r.expr }
    GoRaw { text } ->
      canonRawStmt st text
    other ->
      let r = goExpr st other
      in { st: r.st, stmt: r.expr }

  canonRangeHeader st header = case String.indexOf (Pattern " := range ") header of
    Just idx ->
      let
        lhs = String.take idx header
        rhs = String.drop (idx + 10) header
        parts = map String.trim (String.split (Pattern ",") lhs)
        res = foldl (\acc p ->
          if p == "_" then { st: acc.st, ps: Array.snoc acc.ps "_" }
          else let b = bindName acc.st p in { st: b.st, ps: Array.snoc acc.ps b.canon }) { st, ps: [] } parts
      in { st: res.st, header: String.joinWith ", " res.ps <> " := range " <> lookupName res.st rhs }
    Nothing -> { st, header }

  canonRawStmt st text =
    case String.stripPrefix (Pattern "var ") text of
      Just rest -> case String.indexOf (Pattern " ") rest of
        Just spIdx ->
          let
            nm = String.take spIdx rest
            ty = String.drop (spIdx + 1) rest
            b = bindName st nm
          in { st: b.st, stmt: rawGo ("var " <> b.canon <> " " <> ty) }
        Nothing -> { st, stmt: rawGo text }
      Nothing -> case String.stripPrefix (Pattern "goto ") text of
        Just lbl ->
          let
            r = case Map.lookup lbl st.env of
              Just c -> { st, canon: c }
              Nothing -> bindName st lbl
          in { st: r.st, stmt: rawGo ("goto " <> r.canon) }
        Nothing -> case String.stripSuffix (Pattern ":") text of
          Just lbl | isSimpleIdent lbl ->
            let
              r = case Map.lookup lbl st.env of
                Just c -> { st, canon: c }
                Nothing -> bindName st lbl
            in { st: r.st, stmt: rawGo (r.canon <> ":") }
          _ -> case String.stripPrefix (Pattern "_ = ") text of
            Just nm -> { st, stmt: rawGo ("_ = " <> lookupName st nm) }
            Nothing -> { st, stmt: rawGo text }

  popSrc = case mbRev of
    Nothing -> PopInlineFront
    Just rev -> PopInlineRev rev

  goExpr st e
    | isPoppedHeadExpr q frontField popSrc e = { st, expr: GoVar "__CANON_HEAD" }
    | isPoppedQueueExpr q frontField backField popSrc e = { st, expr: GoVar "__CANON_Q1" }
    | otherwise = case e of
        GoVar v -> { st, expr: GoVar (lookupName st v) }
        GoRaw { text } -> { st, expr: canonRawExpr st text }
        GoCall fn args ->
          let
            rf = goExpr st fn
            ra = foldl (\acc a -> let r = goExpr acc.st a in { st: r.st, xs: Array.snoc acc.xs r.expr }) { st: rf.st, xs: [] } args
          in { st: ra.st, expr: GoCall rf.expr ra.xs }
        GoTypeApply fn tys ->
          let rf = goExpr st fn in { st: rf.st, expr: GoTypeApply rf.expr tys }
        GoSelector x f ->
          let rx = goExpr st x in { st: rx.st, expr: GoSelector rx.expr f }
        GoFuncBlock ps body rt ->
          let
            rp = foldl (\acc (Tuple p ty) -> let b = bindName acc.st p in { st: b.st, ps: Array.snoc acc.ps (Tuple b.canon ty) }) { st, ps: [] } ps
            rb = goStmts rp.st body
          in { st: rb.st, expr: GoFuncBlock rp.ps rb.stmts rt }
        GoFuncLit ps body ret rt ->
          let
            rp = foldl (\acc (Tuple p ty) -> let b = bindName acc.st p in { st: b.st, ps: Array.snoc acc.ps (Tuple b.canon ty) }) { st, ps: [] } ps
            rb = goStmts rp.st body
            rr = goExpr rb.st ret
          in { st: rr.st, expr: GoFuncLit rp.ps rb.stmts rr.expr rt }
        GoConstructor tag sym tys args ->
          let ra = foldl (\acc a -> let r = goExpr acc.st a in { st: r.st, xs: Array.snoc acc.xs r.expr }) { st, xs: [] } args
          in { st: ra.st, expr: GoConstructor tag sym tys ra.xs }
        GoConstructorAccess x sym tys i b ->
          let rx = goExpr st x in { st: rx.st, expr: GoConstructorAccess rx.expr sym tys i b }
        GoBoxStructPointer h x ->
          let rx = goExpr st x in { st: rx.st, expr: GoBoxStructPointer h rx.expr }
        GoStructValue n tys args ->
          let ra = foldl (\acc a -> let r = goExpr acc.st a in { st: r.st, xs: Array.snoc acc.xs r.expr }) { st, xs: [] } args
          in { st: ra.st, expr: GoStructValue n tys ra.xs }
        GoRecordDict ty props ->
          let rp = foldl (\acc (Tuple k v) -> let r = goExpr acc.st v in { st: r.st, ps: Array.snoc acc.ps (Tuple k r.expr) }) { st, ps: [] } props
          in { st: rp.st, expr: GoRecordDict ty rp.ps }
        GoRecordUpdateNative ty orig props ->
          let
            ro = goExpr st orig
            rp = foldl (\acc (Tuple k v) -> let r = goExpr acc.st v in { st: r.st, ps: Array.snoc acc.ps (Tuple k r.expr) }) { st: ro.st, ps: [] } props
          in { st: rp.st, expr: GoRecordUpdateNative ty ro.expr rp.ps }
        GoRecordFieldAccess x f ->
          let rx = goExpr st x in { st: rx.st, expr: GoRecordFieldAccess rx.expr f }
        GoRecordAccess x f ->
          let rx = goExpr st x in { st: rx.st, expr: GoRecordAccess rx.expr f }
        GoStructAccess x f ->
          let rx = goExpr st x in { st: rx.st, expr: GoStructAccess rx.expr f }
        GoBinOp op l r ->
          let
            rl = goExpr st l
            rr = goExpr rl.st r
          in { st: rr.st, expr: GoBinOp op rl.expr rr.expr }
        GoPrefixOp op x ->
          let rx = goExpr st x in { st: rx.st, expr: GoPrefixOp op rx.expr }
        GoBlock inner ->
          let rb = goStmts st inner in { st: rb.st, expr: GoBlock rb.stmts }
        GoIfElse c y n ->
          let
            rc = goExpr st c
            ry = goStmts rc.st y
            rn = goStmts ry.st n
          in { st: rn.st, expr: GoIfElse rc.expr ry.stmts rn.stmts }
        other -> { st, expr: other }

  canonRawExpr st text = case String.stripPrefix (Pattern "(!") text >>= String.stripSuffix (Pattern ")") of
    Just inner -> case String.indexOf (Pattern ".") inner of
      Just dotIdx ->
        let base = String.take dotIdx inner
            rest = String.drop dotIdx inner
        in rawGo ("(!" <> lookupName st base <> rest <> ")")
      Nothing -> rawGo ("(!" <> lookupName st inner <> ")")
    Nothing -> rawGo text
rewriteFifoQueueLoop :: QueueIterVar -> QueueMatch -> { preDecls :: Array GoExpr, stmts :: Array GoExpr }
rewriteFifoQueueLoop qv m =
  let
    q = qv.varName
    lp = qv.loopName
    qBuf = "__q_buf_" <> q
    qData = "__q_data_" <> q
    qHead = "__q_head_" <> q
    qTail = "__q_tail_" <> q
    qLen = "__q_len_" <> q
    qCur = "__q_cur_" <> q
    frontGo = "P_" <> m.frontField
    backGo = "P_" <> m.backField

    ringElemTyStr = case m.elemMode of
      QModePlain t -> t
      QModeTuple2 t0 t1 -> "struct{ V0 " <> t0 <> "; V1 " <> t1 <> " }"

    unpackNodeVal nodeExpr = case m.elemMode of
      QModePlain _ -> nodeExpr
      QModeTuple2 _ _ -> ringElemTyStr <> "{" <> nodeExpr <> ".V0, " <> nodeExpr <> ".V1}"

    emitGrow =
      "if " <> qLen <> " == len(" <> qData <> ") {\n"
        <> "__qn := make([]" <> ringElemTyStr <> ", len(" <> qData <> ")<<1)\n"
        <> "__qk := copy(__qn, " <> qData <> "[" <> qHead <> ":])\n"
        <> "copy(__qn[__qk:], " <> qData <> "[:" <> qHead <> "])\n"
        <> qData <> " = __qn\n"
        <> qHead <> " = 0\n"
        <> qTail <> " = " <> qLen <> "\n"
        <> "}"

    emitEnqueueRaw valCode =
      emitGrow <> "\n"
        <> qData <> "[" <> qTail <> "] = " <> valCode <> "\n"
        <> qTail <> " = (" <> qTail <> " + 1) & (len(" <> qData <> ") - 1)\n"
        <> qLen <> "++"

    isSmallScalarGoTy t = t == "int64" || t == "float64" || t == "bool" || t == "int32"

    stackCapStr = case m.elemMode of
      QModePlain t | isSmallScalarGoTy t -> "256"
      QModeTuple2 t0 t1 | isSmallScalarGoTy t0 && isSmallScalarGoTy t1 -> "256"
      _ -> "64"

    preDecls =
      [ rawGo ("var " <> qBuf <> " [" <> stackCapStr <> "]" <> ringElemTyStr)
      , rawGo (qData <> " := " <> qBuf <> "[:]")
      , rawGo (qHead <> ", " <> qTail <> ", " <> qLen <> " := 0, 0, 0")
      , rawGo ("for __qc := " <> lp <> "." <> frontGo <> "; __qc != nil; __qc = __qc.V1 {\n" <> emitEnqueueRaw (unpackNodeVal "__qc.V0") <> "\n}")
      , rawGo ("if " <> lp <> "." <> backGo <> " != nil {\n"
          <> "var __qtmp [8]" <> ringElemTyStr <> "\n"
          <> "__qb := __qtmp[:0]\n"
          <> "for __qc := " <> lp <> "." <> backGo <> "; __qc != nil; __qc = __qc.V1 {\n"
          <> "__qb = append(__qb, " <> unpackNodeVal "__qc.V0" <> ")\n"
          <> "}\n"
          <> "for __qi := len(__qb) - 1; __qi >= 0; __qi-- {\n"
          <> emitEnqueueRaw "__qb[__qi]" <> "\n"
          <> "}\n"
          <> "}")
      ]

    iterDeclText = "var " <> q <> " " <> qv.structTyStr <> " = " <> lp
    iterUseText = "_ = " <> q
    loopUseText = "_ = " <> lp

    cleanPrefix = Array.filter (\s -> case s of
      GoRaw { text } -> text /= iterDeclText && text /= iterUseText && text /= loopUseText
      _ -> true) m.prefixStmts

    dummyQueue = rawGo (qv.structTyStr <> "{}")

    rewriteArmStmts :: Array GoExpr -> Array GoExpr
    rewriteArmStmts xs = Array.concatMap rewriteArmStmt xs

    rewriteArmStmt :: GoExpr -> Array GoExpr
    rewriteArmStmt = case _ of
      GoMutate target _ | target == lp -> []
      GoAssign dst rhs -> [ GoAssign dst (rewriteArmExpr rhs) ]
      GoMutate dst rhs -> [ GoMutate dst (rewriteArmExpr rhs) ]
      GoReturn e -> [ GoReturn (rewriteArmExpr e) ]
      GoBlock inner -> [ GoBlock (rewriteArmStmts inner) ]
      GoIfElse c y n -> [ GoIfElse (rewriteArmExpr c) (rewriteArmStmts y) (rewriteArmStmts n) ]
      GoForRange h inner -> [ GoForRange h (rewriteArmStmts inner) ]
      other -> [ rewriteArmExpr other ]

    rewritePushElem :: GoExpr -> String
    rewritePushElem elemExpr = case m.elemMode, elemExpr of
      QModeTuple2 _ _, GoConstructor _ _ _ [ e0, e1 ] ->
        ringElemTyStr <> "{" <> printGoExpr (rewriteArmExpr e0) <> ", " <> printGoExpr (rewriteArmExpr e1) <> "}"
      _, _ ->
        printGoExpr (rewriteArmExpr elemExpr)

    rewriteArmExpr :: GoExpr -> GoExpr
    rewriteArmExpr e
      | isPoppedQueueExpr q m.frontField m.backField m.popSrc e = dummyQueue
      | isPoppedHeadExpr q m.frontField m.popSrc e = GoVar qCur
      | otherwise = case e of
          GoConstructorAccess inner tSym _ idx true
            | isPoppedHeadExpr q m.frontField m.popSrc inner && tSym.name == "Constructor_Data_Tuple_Tuple" && (idx == 0 || idx == 1) ->
                GoSelector (GoVar qCur) ("V" <> show idx)
          _ | Just (Tuple inner f) <- unwrapFieldAccess e
            , isPoppedHeadExpr q m.frontField m.popSrc inner && (f == "V0" || f == "V1") ->
                GoSelector (GoVar qCur) f
          GoRecordUpdateNative _ (GoRecordFieldAccess (GoVar _) _)
            [ Tuple bf (GoConstructor _ sym _ [ pushedElem, GoRecordFieldAccess (GoRecordFieldAccess (GoVar _) _) bf2 ]) ]
            | bf == m.backField && bf2 == m.backField && sym.name == "Constructor_Data_List_Types_Cons" ->
                GoCall (GoFuncLit [] [ rawGo (emitEnqueueRaw (rewritePushElem pushedElem)) ] dummyQueue (TypeInterface qv.structTyStr)) []
          GoCall fn args -> GoCall (rewriteArmExpr fn) (map rewriteArmExpr args)
          GoTypeApply fn tys -> GoTypeApply (rewriteArmExpr fn) tys
          GoSelector x f -> GoSelector (rewriteArmExpr x) f
          GoBlock inner -> GoBlock (rewriteArmStmts inner)
          GoReturn x -> GoReturn (rewriteArmExpr x)
          GoAssign k x -> GoAssign k (rewriteArmExpr x)
          GoMutate k x -> GoMutate k (rewriteArmExpr x)
          GoIfElse c y n -> GoIfElse (rewriteArmExpr c) (rewriteArmStmts y) (rewriteArmStmts n)
          GoForRange h inner -> GoForRange h (rewriteArmStmts inner)
          GoFuncBlock ps body rt -> GoFuncBlock ps (rewriteArmStmts body) rt
          GoFuncLit ps body ret rt -> GoFuncLit ps (rewriteArmStmts body) (rewriteArmExpr ret) rt
          GoConstructor tag sym tys args -> GoConstructor tag sym tys (map rewriteArmExpr args)
          GoConstructorDict tag args -> GoConstructorDict tag (map rewriteArmExpr args)
          GoConstructorAccess x sym tys i b -> GoConstructorAccess (rewriteArmExpr x) sym tys i b
          GoBoxStructPointer h x -> GoBoxStructPointer h (rewriteArmExpr x)
          GoBoxIntArray x -> GoBoxIntArray (rewriteArmExpr x)
          GoUnboxIntArray x -> GoUnboxIntArray (rewriteArmExpr x)
          GoFreshFilterArray x -> GoFreshFilterArray (rewriteArmExpr x)
          GoStructValue n tys args -> GoStructValue n tys (map rewriteArmExpr args)
          GoRecordDict ty props -> GoRecordDict ty (map (\(Tuple k x) -> Tuple k (rewriteArmExpr x)) props)
          GoRecordUpdateNative ty orig props -> GoRecordUpdateNative ty (rewriteArmExpr orig) (map (\(Tuple k x) -> Tuple k (rewriteArmExpr x)) props)
          GoRecordUpdateDict orig props -> GoRecordUpdateDict (rewriteArmExpr orig) (map (\(Tuple k x) -> Tuple k (rewriteArmExpr x)) props)
          GoRecordUpdateStatic orig sz u1 u2 ->
            GoRecordUpdateStatic (rewriteArmExpr orig) sz
              (map (\(Tuple k x) -> Tuple k (rewriteArmExpr x)) u1)
              (map (\(Tuple k x) -> Tuple k (rewriteArmExpr x)) u2)
          GoRecordAccess x f -> GoRecordAccess (rewriteArmExpr x) f
          GoStructAccess x f -> GoStructAccess (rewriteArmExpr x) f
          GoRecordFieldAccess x f -> GoRecordFieldAccess (rewriteArmExpr x) f
          GoRecordAccessStatic x sz idx -> GoRecordAccessStatic (rewriteArmExpr x) sz idx
          GoBinOp op l r -> GoBinOp op (rewriteArmExpr l) (rewriteArmExpr r)
          GoPrefixOp op x -> GoPrefixOp op (rewriteArmExpr x)
          GoTypeAssertion x ty -> GoTypeAssertion (rewriteArmExpr x) ty
          GoIndex x i -> GoIndex (rewriteArmExpr x) (rewriteArmExpr i)
          GoIIFE k b body -> GoIIFE k (rewriteArmExpr b) (rewriteArmExpr body)
          GoLetRec binds body -> GoLetRec (map (\(Tuple k x) -> Tuple k (rewriteArmExpr x)) binds) (rewriteArmExpr body)
          GoBranch bs d -> GoBranch (map (\(Tuple c b) -> Tuple (rewriteArmExpr c) (rewriteArmExpr b)) bs) (rewriteArmExpr d)
          other -> other

    popHeadStmts =
      [ rawGo (qCur <> " := " <> qData <> "[" <> qHead <> "]")
      , rawGo (qHead <> " = (" <> qHead <> " + 1) & (len(" <> qData <> ") - 1)")
      , rawGo (qLen <> "--")
      , rawGo ("_ = " <> qCur)
      ]

    dispatchStmt =
      GoIfElse (rawGo (qLen <> " > 0"))
        (popHeadStmts <> rewriteArmStmts m.arm1Body)
        m.arm2Empty
  in
    { preDecls
    , stmts: cleanPrefix <> [ dispatchStmt ] <> m.trailingStmts
    }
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
matchFifoPopHelperFn
  :: Array (Tuple String GoType)
  -> GoType
  -> GoExpr
  -> Maybe FifoPopHelper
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
    flat = flattenGoBlocks (case body of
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
            checkFrontPopArm qParam frontField tOut endLbl (flattenGoBlocks arm1)
            checkBackRevPopArm qParam frontField backField tOut endLbl (flattenGoBlocks arm2)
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
              checkRevNonEmpty qParam frontField backField revVar tIn (flattenGoBlocks nonEmptyArm)
              checkRevEmpty tIn (flattenGoBlocks emptyArm)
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
                    Just { idx, span: scanned.nextIdx - idx + 1, keptPrefix: scanned.kept, popResVar, helper, emptyArm: flattenGoBlocks thenStmts, nonEmptyArm: flattenGoBlocks elseStmts }
                  else if isOkCond popResVar cond then
                    Just { idx, span: scanned.nextIdx - idx + 1, keptPrefix: scanned.kept, popResVar, helper, emptyArm: flattenGoBlocks elseStmts, nonEmptyArm: flattenGoBlocks thenStmts }
                  else Nothing
                _ -> Nothing
        _ -> Nothing
    found <- findCall 0
    let
      prefixStmts = Array.take found.idx stmts <> found.keptPrefix
      trailingStmts = Array.drop (found.idx + found.span) stmts
      iterDeclText = "var " <> q <> " " <> qv.structTyStr <> " = " <> lp
      iterUseText = "_ = " <> q
      loopUseText = "_ = " <> lp
      prefixSafe = Array.all (\s -> case s of
        GoRaw { text } ->
          text == iterDeclText || text == iterUseText || text == loopUseText
            || (not (containsIdent q text) && not (containsIdent lp text))
        other -> not (exprMentions q other) && not (exprMentions lp other)) prefixStmts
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
