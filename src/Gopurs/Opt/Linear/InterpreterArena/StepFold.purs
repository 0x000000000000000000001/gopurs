module Gopurs.Opt.Linear.InterpreterArena.StepFold
  ( LoopModel
  , StateVar
  , StepRule
  , StaticVal
  , analyzeLoopModel
  , extractConstAdts
  , tryFoldArm
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Int as Int
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType, rawGo, structTypeName)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)

-- | Bounded static known-tag transition partial evaluation for InterpreterArena.
-- |
-- | When an interpreter loop's continuation arm constructs a statically known
-- | ADT tree (single constructor, coalesced `__adt_pack_*`, or constant ADT)
-- | whose tag matches a pure push / state-update / dispatch rule of the
-- | enclosing interpreter loop, symbolically step through those known-tag
-- | transitions (up to a small depth bound) using a compile-time virtual stack.
-- |
-- | Soundness & fail-closed guarantees:
-- |   - Only accepts a superstep when every exit branch leaves the virtual
-- |     stack empty (`vStack == []`), so the enclosing loop's post-dispatch
-- |     stack pop (`stk = stk[:len(stk)-1]`) and `continue` remain exact.
-- |   - Only folds when at least one interpreter transition was eliminated and
-- |     every leaf materializes cleanly into an existing `IaArena` slot.
-- |   - Never modifies the open-world `default: Apply(k, arg)` fallback.
-- |   - Hygienically alpha-renames all inlined local bindings (`__sf_<name>_<id>`).

type FnRec =
  { name :: GoSymbol
  , params :: Array (Tuple String GoType)
  , result :: GoType
  , body :: GoExpr
  }

type StateVar =
  { iterVar :: String
  , loopVar :: String
  }

data StaticVal
  = SVExpr GoExpr
  | SVCtor
      { hash :: String
      , ctorTypeStr :: String
      , fields :: Array StaticVal
      }
  | SVCap1 String GoExpr
  | SVCap2 String String GoExpr GoExpr
  | SVUfn String

data StepRule
  = PushStepRule { nextField :: Int, pushField :: Int }
  | PopDispatchRule { argField :: Int, wrapInt :: Boolean }
  | DirectStateStep { updates :: Array (Tuple String GoExpr), nextProgField :: Int }
  | DirectApplyStep { calleeField :: Int, argExpr :: GoExpr, updates :: Array (Tuple String GoExpr) }
  | NestedSwitchRule { outerField :: Int, subRules :: Map String StepRule }

type LoopModel =
  { progIter :: String
  , progLoop :: String
  , mbStk :: Maybe String
  , loopLabel :: String
  , stateVars :: Array StateVar
  , iterToLoop :: Map String String
  , loopToIter :: Map String String
  , rules :: Map String StepRule
  }

data StepTree
  = STProduce (Array GoExpr) StaticVal
  | STIf (Array GoExpr) GoExpr StepTree StepTree

type ArenaSlotMap = Map String String -- ctorTypeStr -> arena fieldName (e.g. "S3")

--------------------------------------------------------------------------------
-- 1. Extract constant ADTs (`Get_<mod>___const_adt_*`) from module declarations
--------------------------------------------------------------------------------

extractConstAdts :: String -> Array GoDecl -> Map String StaticVal
extractConstAdts modNameStr = foldl step Map.empty
  where
  prefix = "Get_" <> modNameStr <> "___const_adt_"

  step acc = case _ of
    GoCachedValue b
      | Just rest <- String.stripPrefix (Pattern (modNameStr <> "___const_adt_")) b.identifier.name ->
          case parseStaticExpr modNameStr Map.empty Map.empty Map.empty b.expression of
            Just sv@(SVCtor _) -> Map.insert (prefix <> rest) sv acc
            _ -> acc
    _ -> acc

--------------------------------------------------------------------------------
-- 2. Analyze the unexpanded interpreter loop body into a LoopModel
--------------------------------------------------------------------------------

analyzeLoopModel
  :: String
  -> String
  -> String
  -> Maybe String
  -> Array GoExpr
  -> Maybe LoopModel
analyzeLoopModel loopLabel progLoop progIter mbStk loopStmts = do
  let
    stateVars = collectStateVars progLoop loopStmts
    iterToLoop = Map.fromFoldable (map (\s -> Tuple s.iterVar s.loopVar) stateVars)
    loopToIter = Map.fromFoldable (map (\s -> Tuple s.loopVar s.iterVar) stateVars)
    stateLoopSet = Set.fromFoldable (map _.loopVar stateVars)
  switchArms <- extractTopSwitch progIter loopStmts
  let
    rules = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple hash armStmts) ->
        map (Tuple hash) (classifyTopArm loopLabel progLoop progIter mbStk stateLoopSet iterToLoop armStmts))
      switchArms
  if Map.isEmpty rules then Nothing
  else Just { progIter, progLoop, mbStk, loopLabel, stateVars, iterToLoop, loopToIter, rules }

collectStateVars :: String -> Array GoExpr -> Array StateVar
collectStateVars progLoop = Array.mapMaybe parseStateDecl
  where
  parseStateDecl = case _ of
    GoRaw r -> do
      let t = String.trim r.text
      rest <- String.stripPrefix (Pattern "var ") t
      eqIdx <- String.indexOf (Pattern " = ") rest
      let
        lhs = String.trim (String.take eqIdx rest)
        rhs = String.trim (String.drop (eqIdx + 3) rest)
      iterVar <- Array.head (String.split (Pattern " ") lhs)
      if rhs /= progLoop && iterVar /= "" && String.stripSuffix (Pattern "_loop") rhs /= Nothing then
        Just { iterVar, loopVar: rhs }
      else Nothing
    _ -> Nothing

-- Extract `case <hash>:` arms from `if <v>.Type == 9 { switch <v>.IntVal { ... } }`.
extractTopSwitch :: String -> Array GoExpr -> Maybe (Array (Tuple String (Array GoExpr)))
extractTopSwitch scrutVar stmts =
  let
    flat = flattenBlocks stmts
    hdr1 = "if " <> scrutVar <> ".Type == 9 {"
    hdr2 = "switch " <> scrutVar <> ".IntVal {"
  in do
    i1 <- Array.findIndex (\s -> rawTextEq hdr1 s) flat
    if rawTextEq hdr2 (fromMaybe (rawGo "") (Array.index flat (i1 + 1))) then
      let bodyAfter = Array.drop (i1 + 2) flat
      in Just (splitSwitchArms bodyAfter)
    else Nothing

-- Split flat statements inside a `switch { case H: ... case H2: ... } }` respecting nested switches.
splitSwitchArms :: Array GoExpr -> Array (Tuple String (Array GoExpr))
splitSwitchArms stmts =
  let
    res = foldl step { depth: 0, done: false, curHash: Nothing, curArm: [], arms: [] } stmts
  in
    case res.curHash of
      Just h -> Array.snoc res.arms (Tuple h res.curArm)
      Nothing -> res.arms
  where
  flush st = case st.curHash of
    Just h -> st { curHash = Nothing, curArm = [], arms = Array.snoc st.arms (Tuple h st.curArm) }
    Nothing -> st

  step st stmt
    | st.done = st
    | otherwise = case stmt of
        GoRaw r ->
          let t = String.trim r.text
          in
            if t == "} }" then
              if st.depth == 0 then (flush st) { done = true }
              else st { depth = st.depth - 1, curArm = Array.snoc st.curArm stmt }
            else if String.stripPrefix (Pattern "switch ") t /= Nothing then
              st { depth = st.depth + 1, curArm = Array.snoc st.curArm stmt }
            else case parseCaseHash t of
              Just h | st.depth == 0 ->
                let st1 = flush st
                in st1 { curHash = Just h, curArm = [] }
              _ ->
                st { curArm = Array.snoc st.curArm stmt }
        _ ->
          case st.curHash of
            Just _ -> st { curArm = Array.snoc st.curArm stmt }
            Nothing -> st

parseCaseHash :: String -> Maybe String
parseCaseHash t = do
  rest <- String.stripPrefix (Pattern "case ") t
  h <- String.stripSuffix (Pattern ":") rest
  if h /= "" && not (String.contains (Pattern " ") h) then Just h else Nothing

classifyTopArm
  :: String
  -> String
  -> String
  -> Maybe String
  -> Set String
  -> Map String String
  -> Array GoExpr
  -> Maybe StepRule
classifyTopArm loopLabel progLoop progIter mbStk stateLoopSet iterToLoop armStmts =
  let
    flat = flattenBlocks armStmts
  in
    case matchPushStep loopLabel progLoop progIter mbStk stateLoopSet iterToLoop flat of
      Just r -> Just r
      Nothing -> case matchPopDispatch loopLabel progLoop progIter mbStk stateLoopSet iterToLoop flat of
        Just r -> Just r
        Nothing -> case matchNestedSwitch loopLabel progLoop progIter stateLoopSet iterToLoop flat of
          Just r -> Just r
          Nothing -> matchSingleLevelStep loopLabel progLoop progIter Nothing stateLoopSet flat

-- Match `Bind`-like arm: identity state updates, `progLoop = progIter.V<next>`, `stk = append(stk, progIter.V<push>)`, `continue`.
matchPushStep
  :: String
  -> String
  -> String
  -> Maybe String
  -> Set String
  -> Map String String
  -> Array GoExpr
  -> Maybe StepRule
matchPushStep loopLabel progLoop progIter mbStk stateLoopSet iterToLoop stmts = do
  stk <- mbStk
  { init, last } <- Array.unsnoc stmts
  if last /= GoContinue loopLabel then Nothing else pure unit
  let
    step acc s = do
      st <- acc
      case s of
        GoMutate lhs rhs
          | lhs == progLoop -> case matchCtorField1 progIter rhs of
              Just fIdx | st.nextField == Nothing -> Just (st { nextField = Just fIdx })
              _ -> Nothing
          | lhs == stk -> case rhs of
              GoCall (GoVar "append") [ GoVar s0, pushed ] | s0 == stk ->
                case matchCtorField1 progIter pushed of
                  Just fIdx | st.pushField == Nothing -> Just (st { pushField = Just fIdx })
                  _ -> Nothing
              _ -> Nothing
          | Set.member lhs stateLoopSet ->
              if isIdentityStateMut iterToLoop lhs rhs then Just st else Nothing
          | otherwise -> Nothing
        _ -> Nothing
  res <- foldl step (Just { nextField: Nothing, pushField: Nothing }) init
  nextField <- res.nextField
  pushField <- res.pushField
  Just (PushStepRule { nextField, pushField })

-- Match `Pure`-like arm: `if len(stk) == 0 { ... } else { id-state-updates; progLoop = Apply(stk[len-1], arg); stk = stk[:len-1]; continue }`.
matchPopDispatch
  :: String
  -> String
  -> String
  -> Maybe String
  -> Set String
  -> Map String String
  -> Array GoExpr
  -> Maybe StepRule
matchPopDispatch loopLabel progLoop progIter mbStk stateLoopSet iterToLoop stmts = do
  stk <- mbStk
  case stmts of
    [ GoIfElse (GoRaw cond) _ elseStmts ]
      | String.trim cond.text == ("(len(" <> stk <> ") == 0)") -> do
          let flatElse = flattenBlocks elseStmts
          { init, last } <- Array.unsnoc flatElse
          if last /= GoContinue loopLabel then Nothing else pure unit
          { init: beforePop, last: popStmt } <- Array.unsnoc init
          if not (isStkPop stk popStmt) then Nothing else pure unit
          let
            step acc s = do
              st <- acc
              case s of
                GoMutate lhs rhs
                  | lhs == progLoop -> case rhs of
                      GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ kExpr, argExpr ]
                        | isStkTop stk kExpr -> do
                            parsed <- matchPopArg progIter argExpr
                            Just (st { argInfo = Just parsed })
                      _ -> Nothing
                  | Set.member lhs stateLoopSet ->
                      if isIdentityStateMut iterToLoop lhs rhs then Just st else Nothing
                  | otherwise -> Nothing
                _ -> Nothing
          res <- foldl step (Just { argInfo: Nothing }) beforePop
          info <- res.argInfo
          Just (PopDispatchRule info)
    _ -> Nothing
  where
  isStkPop stk = case _ of
    GoRaw r -> String.trim r.text == (stk <> " = " <> stk <> "[:len(" <> stk <> ")-1]")
    GoMutate lhs (GoRaw r) -> lhs == stk && String.trim r.text == (stk <> "[:len(" <> stk <> ")-1]")
    _ -> false

  isStkTop stk = case _ of
    GoRaw r -> String.trim r.text == (stk <> "[len(" <> stk <> ")-1]")
    _ -> false

  matchPopArg v = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoSelector inner "IntVal" ] ->
      map (\idx -> { argField: idx, wrapInt: true }) (matchCtorField1 v inner)
    other ->
      map (\idx -> { argField: idx, wrapInt: false }) (matchCtorField1 v other)

-- Match `Impure`-like arm: `var __t_sw_... = (*Outer)(prog.UnsafePtr).V<k>; if __t_sw.Type == 9 { switch __t_sw.IntVal { ... } }`.
matchNestedSwitch
  :: String
  -> String
  -> String
  -> Set String
  -> Map String String
  -> Array GoExpr
  -> Maybe StepRule
matchNestedSwitch loopLabel progLoop progIter stateLoopSet _iterToLoop stmts = do
  firstStmt <- Array.head stmts
  { tmpVar, outerField } <- parseSwitchTempDecl progIter firstStmt
  subArms <- extractTopSwitch tmpVar (Array.drop 1 stmts)
  let
    subRules = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple subHash subStmts) ->
        map (Tuple subHash) (matchSingleLevelStep loopLabel progLoop progIter (Just outerField) stateLoopSet (flattenBlocks subStmts)))
      subArms
  if Map.isEmpty subRules then Nothing
  else Just (NestedSwitchRule { outerField, subRules })

parseSwitchTempDecl :: String -> GoExpr -> Maybe { tmpVar :: String, outerField :: Int }
parseSwitchTempDecl progIter = case _ of
  GoRaw r -> do
    let t = String.trim r.text
    rest <- String.stripPrefix (Pattern "var ") t
    eqIdx <- String.indexOf (Pattern " gopurs_runtime.Value = ") rest
    let
      tmpVar = String.trim (String.take eqIdx rest)
      rhs = String.trim (String.drop (eqIdx + 24) rest)
    idxStr <- String.stripPrefix (Pattern ("(" <> progIter <> ".UnsafePtr).V")) (dropUntilParen rhs)
    outerField <- Int.fromString idxStr
    Just { tmpVar, outerField }
  _ -> Nothing
  where
  dropUntilParen s = case String.indexOf (Pattern ("(" <> progIter <> ".UnsafePtr).V")) s of
    Just i -> String.drop i s
    Nothing -> ""

-- Match a straight-line state-update or Apply arm (either 1-level on progIter, or 2-level on progIter.V<outerField>).
matchSingleLevelStep
  :: String
  -> String
  -> String
  -> Maybe Int
  -> Set String
  -> Array GoExpr
  -> Maybe StepRule
matchSingleLevelStep loopLabel progLoop progIter mbOuter stateLoopSet stmts = do
  { init, last } <- Array.unsnoc stmts
  if last /= GoContinue loopLabel then Nothing else pure unit
  let
    matchField e = case mbOuter of
      Nothing -> matchCtorField1 progIter e
      Just outerIdx -> matchCtorField2 progIter outerIdx e

    step acc s = do
      st <- acc
      case s of
        GoMutate lhs rhs
          | lhs == progLoop -> case rhs of
              GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ kExpr, argExpr ]
                | Just cIdx <- matchField kExpr ->
                    Just (st { applyInfo = Just { calleeField: cIdx, argExpr } })
              _ -> case matchField rhs of
                Just fIdx -> Just (st { nextField = Just fIdx })
                Nothing -> Nothing
          | Set.member lhs stateLoopSet ->
              Just (st { updates = Array.snoc st.updates (Tuple lhs rhs) })
          | otherwise -> Nothing
        _ -> Nothing
  res <- foldl step (Just { updates: [], nextField: Nothing, applyInfo: Nothing }) init
  case res.applyInfo, res.nextField of
    Just { calleeField, argExpr }, Nothing ->
      Just (DirectApplyStep { calleeField, argExpr, updates: res.updates })
    Nothing, Just nextProgField ->
      Just (DirectStateStep { updates: res.updates, nextProgField })
    _, _ -> Nothing

--------------------------------------------------------------------------------
-- 3. Producer Body -> Static StepTree Extractor
--------------------------------------------------------------------------------

extractProducerTree
  :: String
  -> Map String FnRec
  -> Map String StaticVal
  -> String
  -> Array GoExpr
  -> Int
  -> Maybe { tree :: StepTree, nextId :: Int }
extractProducerTree modNameStr fnMap constAdts = go 0
  where
  go depth fnName args fid
    | depth > 3 = Nothing
    | otherwise = do
        fn <- Map.lookup fnName fnMap
        if Array.length fn.params /= Array.length args then Nothing else pure unit
        -- Alpha-rename all params and local GoAssign vars to `__sf_<name>_<id>` for total hygiene.
        let
          renameParam acc (Tuple (Tuple p _) argExpr) =
            if p == "_" then
              acc { binds = Array.snoc acc.binds (GoMutate "_" argExpr) }
            else
              let fresh = "__sf_" <> p <> "_" <> show acc.fid
              in
                { fid: acc.fid + 1
                , binds: acc.binds <> [ GoAssign fresh argExpr, GoMutate "_" (GoVar fresh) ]
                , ren: Map.insert p fresh acc.ren
                }
          rParams = foldl renameParam { fid, binds: [], ren: Map.empty } (Array.zip fn.params args)
          bodyStmts = case fn.body of
            GoBlock ss -> ss
            other -> [ other ]
          -- Handle 1-line forwarding tail call (`Cap1_2 -> stepProgram`, `Cap2P_0 -> Cap2_0`)
        case bodyStmts of
          [ GoReturn (GoCall callee calleeArgs) ]
            | Just calleeName <- localCalleeName modNameStr callee
            , Map.member calleeName fnMap -> do
                let subArgs = map (substVarsExpr rParams.ren) calleeArgs
                inner <- go (depth + 1) calleeName subArgs rParams.fid
                Just { tree: prependStmts rParams.binds inner.tree, nextId: inner.nextId }
          _ -> do
            res <- traceStmts rParams.fid rParams.ren Map.empty Map.empty bodyStmts
            Just { tree: prependStmts rParams.binds res.tree, nextId: res.fid }

  prependStmts ps = case _ of
    STProduce ss sv -> STProduce (ps <> ss) sv
    STIf ss c y n -> STIf (ps <> ss) c y n

  -- Trace straight-line statements + optional 2-way `if cond { return ... } else { return ... }`
  traceStmts
    :: Int
    -> Map String String
    -> Map String (Map String (Map Int StaticVal))
    -> Map String (Map String String)
    -> Array GoExpr
    -> Maybe { tree :: StepTree, fid :: Int }
  traceStmts fid0 ren0 packs0 packTys0 stmts = walk 0 fid0 ren0 packs0 packTys0 [] (flattenBlocks stmts)
    where
    n = Array.length (flattenBlocks stmts)
    walk idx fid ren packs packTys emitted flat
      | idx >= n = Nothing
      | otherwise = case Array.index flat idx of
          Nothing -> Nothing
          Just stmt -> case stmt of
            GoRaw r ->
              let t = String.trim r.text
              in case parsePackNewTypes t of
                Just (Tuple pv fieldTys) ->
                  walk (idx + 1) fid ren packs (Map.insert pv fieldTys packTys) emitted flat
                Nothing ->
                  if isPackRcRaw t || t == "{" || t == "}" then
                    walk (idx + 1) fid ren packs packTys emitted flat
                  else Nothing
            GoMutate "_" _ ->
              walk (idx + 1) fid ren packs packTys emitted flat
            GoMutate lhs rhs
              | Just { packVar, fieldName, slotIdx } <- parsePackFieldLhs lhs -> do
                  let rhs' = substVarsExpr ren rhs
                  sv <- parseStaticExpr modNameStr constAdts packs packTys rhs'
                  let
                    packMap = fromMaybe Map.empty (Map.lookup packVar packs)
                    ctorMap = fromMaybe Map.empty (Map.lookup fieldName packMap)
                    packs' = Map.insert packVar (Map.insert fieldName (Map.insert slotIdx sv ctorMap) packMap) packs
                  walk (idx + 1) fid ren packs' packTys emitted flat
              | otherwise -> Nothing
            GoAssign v rhs ->
              let
                rhs' = substVarsExpr ren rhs
                fresh = "__sf_" <> v <> "_" <> show fid
                ren' = Map.insert v fresh ren
                emitted' = emitted <> [ GoAssign fresh rhs', GoMutate "_" (GoVar fresh) ]
              in
                walk (idx + 1) (fid + 1) ren' packs packTys emitted' flat
            GoReturn rhs -> do
              let rhs' = substVarsExpr ren rhs
              sv <- parseStaticExpr modNameStr constAdts packs packTys rhs'
              Just { tree: STProduce emitted sv, fid }
            GoIfElse cond yesStmts noStmts -> do
              let cond' = substVarsExpr ren cond
              let rest = Array.drop (idx + 1) flat
              let elseBranch = if Array.null noStmts then rest else noStmts
              rYes <- traceStmts fid ren packs packTys yesStmts
              rNo <- traceStmts rYes.fid ren packs packTys elseBranch
              Just { tree: STIf emitted cond' rYes.tree rNo.tree, fid: rNo.fid }
            _ -> Nothing

parseStaticExpr
  :: String
  -> Map String StaticVal
  -> Map String (Map String (Map Int StaticVal))
  -> Map String (Map String String)
  -> GoExpr
  -> Maybe StaticVal
parseStaticExpr modNameStr constAdts packs packTys expr = case expr of
  GoCall fn []
    | Just name <- localCalleeName modNameStr fn
    , Just sv <- Map.lookup name constAdts ->
        Just sv
  GoBoxStructPointer hash (GoRaw r)
    | Just { packVar, fieldName } <- parsePackAddr r.text -> do
        packMap <- Map.lookup packVar packs
        ctorMap <- Map.lookup fieldName packMap
        let
          ctorTypeStr = fromMaybe "" (Map.lookup packVar packTys >>= Map.lookup fieldName)
          maxIdx = foldl max (-1) (Array.fromFoldable (Map.keys ctorMap))
          fields = map (\i -> fromMaybe (SVExpr (rawGo "gopurs_runtime.Value{}")) (Map.lookup i ctorMap))
            (if maxIdx < 0 then [] else Array.range 0 maxIdx)
        Just (SVCtor { hash, ctorTypeStr, fields })
  GoBoxStructPointer hash (GoConstructor _ sym typeArgs args) ->
    let
      ctorTypeStr = structTypeName sym.name typeArgs
      fields = map (\a -> fromMaybe (SVExpr a) (parseStaticExpr modNameStr constAdts packs packTys a)) args
    in
      Just (SVCtor { hash, ctorTypeStr, fields })
  GoCall (GoSelector (GoVar "gopurs_runtime") "FuncCapInt") [ fnRef, cap0 ]
    | Just capFn <- localCalleeName modNameStr fnRef ->
        Just (SVCap1 capFn cap0)
  GoCall (GoSelector (GoVar "gopurs_runtime") "FuncCapInt2") [ cap2PRef, cap2Ref, cap0, cap1 ]
    | Just cap2PFn <- localCalleeName modNameStr cap2PRef
    , Just cap2Fn <- localCalleeName modNameStr cap2Ref ->
        Just (SVCap2 cap2PFn cap2Fn cap0 cap1)
  GoCall (GoSelector (GoVar "gopurs_runtime") "Func") [ ufnRef ]
    | Just ufnName <- localCalleeName modNameStr ufnRef ->
        Just (SVUfn ufnName)
  other -> Just (SVExpr other)

--------------------------------------------------------------------------------
-- 4. Bounded Symbolic Partial Evaluator (`tryFoldArm`)
--------------------------------------------------------------------------------

-- | Try to partially evaluate a `Cap1`/`Cap2P`/`IaUfn` arm inside an
-- | interpreter loop. Returns `Just stmts` only when at least 1 interpreter
-- | transition was eliminated, every branch finishes with an empty virtual
-- | stack (`vStack == []`), and every leaf materializes into an existing
-- | `IaArena` slot.
tryFoldArm
  :: String
  -> LoopModel
  -> Map String FnRec
  -> Map String StaticVal
  -> ArenaSlotMap
  -> String
  -> Array GoExpr
  -> Int
  -> Maybe { stmts :: Array GoExpr, nextId :: Int }
tryFoldArm modNameStr model fnMap constAdts arenaSlots fnName callArgs fid0 = do
  -- Extract the producer's initial StepTree (with hygienic renamed locals)
  init <- extractProducerTree modNameStr fnMap constAdts fnName callArgs fid0
  let
    initStateEnv = Map.fromFoldable (map (\s -> Tuple s.iterVar (GoVar s.iterVar)) model.stateVars)
  res <- stepTree 0 0 initStateEnv [] init.tree init.nextId
  if res.steps > 0 then Just { stmts: res.stmts, nextId: res.fid }
  else Nothing
  where
  maxDepth = 10

  stepTree
    :: Int
    -> Int
    -> Map String GoExpr
    -> Array StaticVal
    -> StepTree
    -> Int
    -> Maybe { stmts :: Array GoExpr, steps :: Int, fid :: Int }
  stepTree depth steps stateEnv vStack tree fid = case tree of
    STProduce preStmts sv -> do
      r <- stepVal depth steps stateEnv vStack sv fid
      Just { stmts: preStmts <> r.stmts, steps: r.steps, fid: r.fid }
    STIf preStmts cond yTree nTree -> do
      ry <- stepTree depth steps stateEnv vStack yTree fid
      rn <- stepTree depth steps stateEnv vStack nTree ry.fid
      Just
        { stmts: preStmts <> [ GoIfElse cond ry.stmts rn.stmts ]
        , steps: max ry.steps rn.steps
        , fid: rn.fid
        }

  stepVal
    :: Int
    -> Int
    -> Map String GoExpr
    -> Array StaticVal
    -> StaticVal
    -> Int
    -> Maybe { stmts :: Array GoExpr, steps :: Int, fid :: Int }
  stepVal depth steps stateEnv vStack sv fid
    | depth >= maxDepth = finishLeaf steps stateEnv vStack sv fid
    | otherwise = case sv of
        SVCtor { hash, fields } -> case Map.lookup hash model.rules of
          Just (PushStepRule { nextField, pushField }) -> do
            nextProg <- Array.index fields nextField
            pushed <- Array.index fields pushField
            stepVal (depth + 1) (steps + 1) stateEnv (Array.snoc vStack pushed) nextProg fid

          Just (DirectStateStep { updates, nextProgField }) -> do
            nextProg <- Array.index fields nextProgField
            applied <- applyStateUpdates stateEnv fields Nothing updates fid
            r <- stepVal (depth + 1) (steps + 1) applied.stateEnv vStack nextProg applied.fid
            Just { stmts: applied.stmts <> r.stmts, steps: r.steps, fid: r.fid }

          Just (DirectApplyStep { calleeField, argExpr, updates }) -> do
            callee <- Array.index fields calleeField
            applied <- applyStateUpdates stateEnv fields Nothing updates fid
            let argVal = evalStepExpr model.progIter stateEnv fields Nothing argExpr
            stepInvoke (depth + 1) (steps + 1) applied.stateEnv vStack callee argVal applied.stmts applied.fid

          Just (NestedSwitchRule { outerField, subRules }) ->
            case Array.index fields outerField of
              Just (SVCtor { hash: subHash, fields: subFields }) ->
                case Map.lookup subHash subRules of
                  Just (DirectStateStep { updates, nextProgField }) -> do
                    nextProg <- Array.index subFields nextProgField
                    applied <- applyStateUpdates stateEnv fields (Just { outerField, subFields }) updates fid
                    r <- stepVal (depth + 1) (steps + 1) applied.stateEnv vStack nextProg applied.fid
                    Just { stmts: applied.stmts <> r.stmts, steps: r.steps, fid: r.fid }
                  Just (DirectApplyStep { calleeField, argExpr, updates }) -> do
                    callee <- Array.index subFields calleeField
                    applied <- applyStateUpdates stateEnv fields (Just { outerField, subFields }) updates fid
                    let argVal = evalStepExpr model.progIter stateEnv fields (Just { outerField, subFields }) argExpr
                    stepInvoke (depth + 1) (steps + 1) applied.stateEnv vStack callee argVal applied.stmts applied.fid
                  _ -> finishLeaf steps stateEnv vStack sv fid
              _ -> finishLeaf steps stateEnv vStack sv fid

          Just (PopDispatchRule { argField, wrapInt }) ->
            case Array.unsnoc vStack of
              Just { init: vStack', last: topK } -> do
                rawArg <- Array.index fields argField
                argExpr <- staticToGoExpr rawArg
                let
                  finalArg =
                    if wrapInt then simplifyIntWrap argExpr
                    else argExpr
                stepInvoke (depth + 1) (steps + 1) stateEnv vStack' topK finalArg [] fid
              Nothing ->
                finishLeaf steps stateEnv vStack sv fid

          Nothing ->
            finishLeaf steps stateEnv vStack sv fid
        _ ->
          finishLeaf steps stateEnv vStack sv fid

  stepInvoke
    :: Int
    -> Int
    -> Map String GoExpr
    -> Array StaticVal
    -> StaticVal
    -> GoExpr
    -> Array GoExpr
    -> Int
    -> Maybe { stmts :: Array GoExpr, steps :: Int, fid :: Int }
  stepInvoke depth steps stateEnv vStack callee argExpr preStmts fid = case callee of
    SVUfn ufnName -> do
      ex <- extractProducerTree modNameStr fnMap constAdts ufnName [ argExpr ] fid
      r <- stepTree depth steps stateEnv vStack ex.tree ex.nextId
      Just { stmts: preStmts <> r.stmts, steps: r.steps, fid: r.fid }
    SVCap1 capFn cap0 -> do
      ex <- extractProducerTree modNameStr fnMap constAdts capFn [ cap0, argExpr ] fid
      r <- stepTree depth steps stateEnv vStack ex.tree ex.nextId
      Just { stmts: preStmts <> r.stmts, steps: r.steps, fid: r.fid }
    SVCap2 _ cap2Fn cap0 cap1 -> do
      ex <- extractProducerTree modNameStr fnMap constAdts cap2Fn [ cap0, cap1, argExpr ] fid
      r <- stepTree depth steps stateEnv vStack ex.tree ex.nextId
      Just { stmts: preStmts <> r.stmts, steps: r.steps, fid: r.fid }
    _ -> Nothing

  applyStateUpdates
    :: Map String GoExpr
    -> Array StaticVal
    -> Maybe { outerField :: Int, subFields :: Array StaticVal }
    -> Array (Tuple String GoExpr)
    -> Int
    -> Maybe { stmts :: Array GoExpr, stateEnv :: Map String GoExpr, fid :: Int }
  applyStateUpdates stateEnv outerFields mbInner updates fidStart =
    let
      step acc (Tuple loopVar rhs) = do
        st <- acc
        iterVar <- Map.lookup loopVar model.loopToIter
        let rhs' = evalStepExpr model.progIter stateEnv outerFields mbInner rhs
        case rhs' of
          GoVar v | Just (GoVar curV) <- Map.lookup iterVar stateEnv, v == curV ->
            -- No-op identity update (`st_loop = st`)
            Just st
          _ ->
            let
              tmp = "__sf_" <> iterVar <> "_" <> show st.fid
            in
              Just
                { stmts: st.stmts <> [ GoAssign tmp rhs', GoMutate "_" (GoVar tmp) ]
                , nextEnv: Map.insert iterVar (GoVar tmp) st.nextEnv
                , fid: st.fid + 1
                }
    in do
      r <- foldl step (Just { stmts: [], nextEnv: stateEnv, fid: fidStart }) updates
      Just { stmts: r.stmts, stateEnv: r.nextEnv, fid: r.fid }

  -- Soundness gate: ONLY finalize when `vStack` is completely empty and the
  -- final `prog` is either a dynamic GoExpr or a 1-node known constructor that
  -- maps directly onto an existing `IaArena` slot!
  finishLeaf
    :: Int
    -> Map String GoExpr
    -> Array StaticVal
    -> StaticVal
    -> Int
    -> Maybe { stmts :: Array GoExpr, steps :: Int, fid :: Int }
  finishLeaf steps stateEnv vStack sv fid
    | not (Array.null vStack) = Nothing
    | steps == 0 = Nothing
    | otherwise = do
        let
          stateWriteStmts = Array.mapMaybe
            (\s -> case Map.lookup s.iterVar stateEnv of
              Just expr | expr /= GoVar s.iterVar -> Just (GoMutate s.loopVar expr)
              _ -> Nothing)
            model.stateVars
        progStmts <- materializeProg sv
        Just { stmts: stateWriteStmts <> progStmts, steps, fid }

  materializeProg :: StaticVal -> Maybe (Array GoExpr)
  materializeProg = case _ of
    SVExpr e -> Just [ GoMutate model.progLoop e ]
    SVCtor { hash, ctorTypeStr, fields } -> do
      slotName <- Map.lookup ctorTypeStr arenaSlots
      fieldExprs <- Array.foldM (\acc f -> map (Array.snoc acc) (staticToGoExpr f)) [] fields
      let
        slotRef = "__ia." <> slotName
        setRc = rawGo (slotRef <> ".Rc = 1")
        setFields = Array.mapWithIndex (\i e -> GoMutate (slotRef <> ".V" <> show i) e) fieldExprs
        setProg = GoMutate model.progLoop (GoBoxStructPointer hash (rawGo ("&" <> slotRef)))
      Just ([ setRc ] <> setFields <> [ setProg ])
    _ -> Nothing

  staticToGoExpr :: StaticVal -> Maybe GoExpr
  staticToGoExpr = case _ of
    SVExpr e -> Just e
    _ -> Nothing

--------------------------------------------------------------------------------
-- 5. Expression Substitution & AST Helpers
--------------------------------------------------------------------------------

evalStepExpr
  :: String
  -> Map String GoExpr
  -> Array StaticVal
  -> Maybe { outerField :: Int, subFields :: Array StaticVal }
  -> GoExpr
  -> GoExpr
evalStepExpr progIter stateEnv outerFields mbInner = rw
  where
  fieldVal fields idx = case Array.index fields idx of
    Just (SVExpr e) -> Just e
    _ -> Nothing

  rw expr = case expr of
    GoVar v -> fromMaybe (GoVar v) (Map.lookup v stateEnv)
    GoConstructorAccess (GoConstructorAccess (GoVar v) _ _ oIdx _) _ _ iIdx _
      | v == progIter
      , Just { outerField, subFields } <- mbInner
      , oIdx == outerField
      , Just e <- fieldVal subFields iIdx -> e
    GoConstructorAccess (GoVar v) _ _ idx _
      | v == progIter
      , Just e <- fieldVal outerFields idx -> e
    GoSelector o "IntVal" ->
      case rw o of
        GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ inner ] -> inner
        o' -> GoSelector o' "IntVal"
    GoSelector o f -> GoSelector (rw o) f
    GoCall fn args -> GoCall (rw fn) (map rw args)
    GoBinOp op l r -> GoBinOp op (rw l) (rw r)
    GoPrefixOp op e -> GoPrefixOp op (rw e)
    GoFuncBlock ps ss rt -> GoFuncBlock ps (map rw ss) rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps (map rw ss) (rw ret) rt
    GoBlock ss -> GoBlock (map rw ss)
    GoIfElse c y n -> GoIfElse (rw c) (map rw y) (map rw n)
    GoReturn e -> GoReturn (rw e)
    GoAssign k e -> GoAssign k (rw e)
    GoMutate k e -> GoMutate k (rw e)
    other -> other

simplifyIntWrap :: GoExpr -> GoExpr
simplifyIntWrap = case _ of
  e@(GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ _ ]) -> e
  other -> GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoSelector other "IntVal" ]

substVarsExpr :: Map String String -> GoExpr -> GoExpr
substVarsExpr ren = rw
  where
  rw = case _ of
    GoVar v -> GoVar (fromMaybe v (Map.lookup v ren))
    GoSelector o "IntVal" ->
      case rw o of
        GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ inner ] -> inner
        o' -> GoSelector o' "IntVal"
    GoSelector o f -> GoSelector (rw o) f
    GoCall fn args -> GoCall (rw fn) (map rw args)
    GoBinOp op l r -> GoBinOp op (rw l) (rw r)
    GoPrefixOp op e -> GoPrefixOp op (rw e)
    GoIndex o i -> GoIndex (rw o) (rw i)
    GoStructAccess o f -> GoStructAccess (rw o) f
    GoRecordAccess o f -> GoRecordAccess (rw o) f
    GoRecordFieldAccess o f -> GoRecordFieldAccess (rw o) f
    GoBoxStructPointer h e -> GoBoxStructPointer h (rw e)
    GoConstructor tag sym tys args -> GoConstructor tag sym tys (map rw args)
    GoStructValue n tys args -> GoStructValue n tys (map rw args)
    GoFuncBlock ps ss rt ->
      let ren' = foldl (\m (Tuple p _) -> Map.delete p m) ren ps
      in GoFuncBlock ps (map (substVarsExpr ren') ss) rt
    GoFuncLit ps ss ret rt ->
      let ren' = foldl (\m (Tuple p _) -> Map.delete p m) ren ps
      in GoFuncLit ps (map (substVarsExpr ren') ss) (substVarsExpr ren' ret) rt
    GoBlock ss -> GoBlock (map rw ss)
    GoIfElse c y n -> GoIfElse (rw c) (map rw y) (map rw n)
    GoReturn e -> GoReturn (rw e)
    GoAssign k e -> GoAssign k (rw e)
    GoMutate k e -> GoMutate k (rw e)
    other -> other

flattenBlocks :: Array GoExpr -> Array GoExpr
flattenBlocks = Array.concatMap case _ of
  GoBlock inner -> flattenBlocks inner
  other -> [ other ]

rawTextEq :: String -> GoExpr -> Boolean
rawTextEq expected = case _ of
  GoRaw r -> String.trim r.text == expected
  _ -> false

isIdentityStateMut :: Map String String -> String -> GoExpr -> Boolean
isIdentityStateMut iterToLoop lhs = case _ of
  GoVar v -> Map.lookup v iterToLoop == Just lhs
  _ -> false

matchCtorField1 :: String -> GoExpr -> Maybe Int
matchCtorField1 varName = case _ of
  GoConstructorAccess (GoVar v) _ _ idx _ | v == varName -> Just idx
  _ -> Nothing

matchCtorField2 :: String -> Int -> GoExpr -> Maybe Int
matchCtorField2 varName outerIdx = case _ of
  GoConstructorAccess (GoConstructorAccess (GoVar v) _ _ oIdx _) _ _ iIdx _
    | v == varName && oIdx == outerIdx -> Just iIdx
  _ -> Nothing

localCalleeName :: String -> GoExpr -> Maybe String
localCalleeName modNameStr = case _ of
  GoVar name -> Just name
  GoRef (LocalReference name) -> Just name
  GoRef (SymbolReference sym) | sym.owner == "generated/" <> modNameStr -> Just sym.name
  _ -> Nothing

parsePackNewTypes :: String -> Maybe (Tuple String (Map String String))
parsePackNewTypes t = do
  eqIdx <- String.indexOf (Pattern " := new(struct{ ") t
  let pv = String.trim (String.take eqIdx t)
  if String.indexOf (Pattern "__adt_pack_") pv /= Just 0 then Nothing else pure unit
  let rest = String.drop (eqIdx + 16) t
  inner <- String.stripSuffix (Pattern " })") rest
  let
    entries = Array.mapMaybe
      (\part ->
        let trimmed = String.trim part
        in case String.indexOf (Pattern " ") trimmed of
          Just sp -> Just (Tuple (String.take sp trimmed) (String.trim (String.drop (sp + 1) trimmed)))
          Nothing -> Nothing)
      (String.split (Pattern ";") inner)
  Just (Tuple pv (Map.fromFoldable entries))

isPackRcRaw :: String -> Boolean
isPackRcRaw t =
  String.indexOf (Pattern "__adt_pack_") t == Just 0
    && String.contains (Pattern ".Rc = ") t

parsePackFieldLhs :: String -> Maybe { packVar :: String, fieldName :: String, slotIdx :: Int }
parsePackFieldLhs lhs =
  if String.indexOf (Pattern "__adt_pack_") lhs /= Just 0 then Nothing
  else case String.split (Pattern ".") lhs of
    [ packVar, fieldName, vSlot ] -> do
      idxStr <- String.stripPrefix (Pattern "V") vSlot
      slotIdx <- Int.fromString idxStr
      Just { packVar, fieldName, slotIdx }
    _ -> Nothing

parsePackAddr :: String -> Maybe { packVar :: String, fieldName :: String }
parsePackAddr text = do
  rest <- String.stripPrefix (Pattern "&") (String.trim text)
  case String.split (Pattern ".") rest of
    [ packVar, fieldName ]
      | String.indexOf (Pattern "__adt_pack_") packVar == Just 0 ->
          Just { packVar, fieldName }
    _ -> Nothing
