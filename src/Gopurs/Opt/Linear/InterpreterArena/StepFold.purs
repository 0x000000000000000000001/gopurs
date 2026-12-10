module Gopurs.Opt.Linear.InterpreterArena.StepFold
  ( StaticVal
  , extractConstAdts
  , tryFoldArm
  , module PooledStack
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Int as Int
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType, rawGo, structTypeName)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)
import Gopurs.Ast.Walk (flattenBlocks, mapGoExprChildren)
import Gopurs.Opt.Linear.InterpreterArena.StepFold.PooledStack (LoopModel, PopTarget, StateVar, StepRule(..), analyzeLoopModel, optimizeSwitchArms, rewritePooledStack) as PooledStack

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

data StepTree
  = STProduce (Array GoExpr) StaticVal
  | STIf (Array GoExpr) GoExpr StepTree StepTree

type ArenaSlotMap = Map String String -- ctorTypeStr -> arena fieldName (e.g. "S3")

type FoldCtx =
  { modNameStr :: String
  , model :: PooledStack.LoopModel
  , mbPopTarget :: Maybe PooledStack.PopTarget
  , fnMap :: Map String FnRec
  , constAdts :: Map String StaticVal
  , arenaSlots :: ArenaSlotMap
  }

type FoldStepResult =
  { stmts :: Array GoExpr
  , steps :: Int
  , fid :: Int
  , hitPop :: Boolean
  }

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
-- 2. Producer Body -> Static StepTree Extractor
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
-- 3. Bounded Symbolic Partial Evaluator (`tryFoldArm`)
--------------------------------------------------------------------------------

-- | Try to partially evaluate a `Cap1`/`Cap2P`/`IaUfn` arm inside an
-- | interpreter loop. Returns `Just stmts` only when at least 1 interpreter
-- | transition was eliminated, every branch finishes with an empty virtual
-- | stack (`vStack == []`), and every leaf materializes into an existing
-- | `IaArena` slot.
tryFoldArm
  :: String
  -> PooledStack.LoopModel
  -> Maybe PooledStack.PopTarget
  -> Map String FnRec
  -> Map String StaticVal
  -> ArenaSlotMap
  -> String
  -> Array GoExpr
  -> Int
  -> Maybe { stmts :: Array GoExpr, nextId :: Int, hitPop :: Boolean }
tryFoldArm modNameStr model mbPopTarget fnMap constAdts arenaSlots fnName callArgs fid0 = do
  -- Extract the producer's initial StepTree (with hygienic renamed locals)
  init <- extractProducerTree modNameStr fnMap constAdts fnName callArgs fid0
  let
    ctx = { modNameStr, model, mbPopTarget, fnMap, constAdts, arenaSlots }
    initStateEnv = Map.fromFoldable (map (\s -> Tuple s.iterVar (GoVar s.iterVar)) model.stateVars)
  res <- foldStepTree ctx 0 0 initStateEnv [] init.tree init.nextId
  if res.steps > 0 then Just { stmts: res.stmts, nextId: res.fid, hitPop: res.hitPop }
  else Nothing

foldMaxDepth :: Int
foldMaxDepth = 10

foldStepTree
  :: FoldCtx
  -> Int
  -> Int
  -> Map String GoExpr
  -> Array StaticVal
  -> StepTree
  -> Int
  -> Maybe FoldStepResult
foldStepTree ctx depth steps stateEnv vStack tree fid = case tree of
  STProduce preStmts sv -> do
    r <- foldStepVal ctx depth steps stateEnv vStack sv fid
    Just { stmts: preStmts <> r.stmts, steps: r.steps, fid: r.fid, hitPop: r.hitPop }
  STIf preStmts cond yTree nTree -> do
    ry <- foldStepTree ctx depth steps stateEnv vStack yTree fid
    rn <- foldStepTree ctx depth steps stateEnv vStack nTree ry.fid
    Just
      { stmts: preStmts <> [ GoIfElse cond ry.stmts rn.stmts ]
      , steps: max ry.steps rn.steps
      , fid: rn.fid
      , hitPop: ry.hitPop || rn.hitPop
      }

foldStepVal
  :: FoldCtx
  -> Int
  -> Int
  -> Map String GoExpr
  -> Array StaticVal
  -> StaticVal
  -> Int
  -> Maybe FoldStepResult
foldStepVal ctx depth steps stateEnv vStack sv fid
  | depth >= foldMaxDepth = finishFoldLeaf ctx steps stateEnv vStack sv fid
  | otherwise = case sv of
      SVCtor { hash, fields } -> case Map.lookup hash ctx.model.rules of
        Just (PooledStack.PushStepRule { nextField, pushField }) -> do
          nextProg <- Array.index fields nextField
          pushed <- Array.index fields pushField
          foldStepVal ctx (depth + 1) (steps + 1) stateEnv (Array.snoc vStack pushed) nextProg fid

        Just (PooledStack.DirectStateStep { updates, nextProgField }) -> do
          nextProg <- Array.index fields nextProgField
          applied <- applyFoldStateUpdates ctx.model stateEnv fields Nothing updates fid
          r <- foldStepVal ctx (depth + 1) (steps + 1) applied.stateEnv vStack nextProg applied.fid
          Just { stmts: applied.stmts <> r.stmts, steps: r.steps, fid: r.fid, hitPop: r.hitPop }

        Just (PooledStack.DirectApplyStep { calleeField, argExpr, updates }) -> do
          callee <- Array.index fields calleeField
          applied <- applyFoldStateUpdates ctx.model stateEnv fields Nothing updates fid
          let argVal = evalStepExpr ctx.model.progIter stateEnv fields Nothing argExpr
          foldStepInvoke ctx (depth + 1) (steps + 1) applied.stateEnv vStack callee argVal applied.stmts applied.fid

        Just (PooledStack.NestedSwitchRule { outerField, subRules }) ->
          case Array.index fields outerField of
            Just (SVCtor { hash: subHash, fields: subFields }) ->
              case Map.lookup subHash subRules of
                Just (PooledStack.DirectStateStep { updates, nextProgField }) -> do
                  nextProg <- Array.index subFields nextProgField
                  applied <- applyFoldStateUpdates ctx.model stateEnv fields (Just { outerField, subFields }) updates fid
                  r <- foldStepVal ctx (depth + 1) (steps + 1) applied.stateEnv vStack nextProg applied.fid
                  Just { stmts: applied.stmts <> r.stmts, steps: r.steps, fid: r.fid, hitPop: r.hitPop }
                Just (PooledStack.DirectApplyStep { calleeField, argExpr, updates }) -> do
                  callee <- Array.index subFields calleeField
                  applied <- applyFoldStateUpdates ctx.model stateEnv fields (Just { outerField, subFields }) updates fid
                  let argVal = evalStepExpr ctx.model.progIter stateEnv fields (Just { outerField, subFields }) argExpr
                  foldStepInvoke ctx (depth + 1) (steps + 1) applied.stateEnv vStack callee argVal applied.stmts applied.fid
                _ -> finishFoldLeaf ctx steps stateEnv vStack sv fid
            _ -> finishFoldLeaf ctx steps stateEnv vStack sv fid

        Just (PooledStack.PopDispatchRule { argField, wrapInt }) ->
          case Array.unsnoc vStack of
            Just { init: vStack', last: topK } -> do
              rawArg <- Array.index fields argField
              argExpr <- staticToGoExpr rawArg
              let
                finalArg =
                  if wrapInt then simplifyIntWrap argExpr
                  else argExpr
              foldStepInvoke ctx (depth + 1) (steps + 1) stateEnv vStack' topK finalArg [] fid
            Nothing ->
              finishFoldLeaf ctx steps stateEnv vStack sv fid

        Nothing ->
          finishFoldLeaf ctx steps stateEnv vStack sv fid
      _ ->
        finishFoldLeaf ctx steps stateEnv vStack sv fid

foldStepInvoke
  :: FoldCtx
  -> Int
  -> Int
  -> Map String GoExpr
  -> Array StaticVal
  -> StaticVal
  -> GoExpr
  -> Array GoExpr
  -> Int
  -> Maybe FoldStepResult
foldStepInvoke ctx depth steps stateEnv vStack callee argExpr preStmts fid = case callee of
  SVUfn ufnName -> do
    ex <- extractProducerTree ctx.modNameStr ctx.fnMap ctx.constAdts ufnName [ argExpr ] fid
    r <- foldStepTree ctx depth steps stateEnv vStack ex.tree ex.nextId
    Just { stmts: preStmts <> r.stmts, steps: r.steps, fid: r.fid, hitPop: r.hitPop }
  SVCap1 capFn cap0 -> do
    ex <- extractProducerTree ctx.modNameStr ctx.fnMap ctx.constAdts capFn [ cap0, argExpr ] fid
    r <- foldStepTree ctx depth steps stateEnv vStack ex.tree ex.nextId
    Just { stmts: preStmts <> r.stmts, steps: r.steps, fid: r.fid, hitPop: r.hitPop }
  SVCap2 _ cap2Fn cap0 cap1 -> do
    ex <- extractProducerTree ctx.modNameStr ctx.fnMap ctx.constAdts cap2Fn [ cap0, cap1, argExpr ] fid
    r <- foldStepTree ctx depth steps stateEnv vStack ex.tree ex.nextId
    Just { stmts: preStmts <> r.stmts, steps: r.steps, fid: r.fid, hitPop: r.hitPop }
  _ -> Nothing

applyFoldStateUpdates
  :: PooledStack.LoopModel
  -> Map String GoExpr
  -> Array StaticVal
  -> Maybe { outerField :: Int, subFields :: Array StaticVal }
  -> Array (Tuple String GoExpr)
  -> Int
  -> Maybe { stmts :: Array GoExpr, stateEnv :: Map String GoExpr, fid :: Int }
applyFoldStateUpdates model stateEnv outerFields mbInner updates fidStart =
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
          let tmp = "__sf_" <> iterVar <> "_" <> show st.fid
          in
            Just
              { stmts: st.stmts <> [ GoAssign tmp rhs', GoMutate "_" (GoVar tmp) ]
              , nextEnv: Map.insert iterVar (GoVar tmp) st.nextEnv
              , fid: st.fid + 1
              }
  in do
    r <- foldl step (Just { stmts: [], nextEnv: stateEnv, fid: fidStart }) updates
    Just { stmts: r.stmts, stateEnv: r.nextEnv, fid: r.fid }

-- | Soundness gate: ONLY finalize when `vStack` is completely empty and the
-- | final `prog` either stays inside the PopDispatch scalar-register inner loop
-- | (`mbPopTarget`), or materializes cleanly into an existing `IaArena` slot.
finishFoldLeaf
  :: FoldCtx
  -> Int
  -> Map String GoExpr
  -> Array StaticVal
  -> StaticVal
  -> Int
  -> Maybe FoldStepResult
finishFoldLeaf ctx steps stateEnv vStack sv fid
  | not (Array.null vStack) = Nothing
  | otherwise = case ctx.mbPopTarget of
      Just pt ->
        let
          stateIterMuts = Array.mapMaybe
            (\s -> case Map.lookup s.iterVar stateEnv of
              Just expr | expr /= GoVar s.iterVar -> Just (GoMutate s.iterVar expr)
              _ -> Nothing)
            ctx.model.stateVars
        in case sv of
          SVCtor { hash, fields }
            | hash == pt.popHash
            , Array.length fields == 1
            , pt.argField == 0 -> do
                rawVal <- Array.index fields 0 >>= staticToGoExpr
                let
                  nextPv =
                    if pt.wrapInt then case rawVal of
                      GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ inner ] -> inner
                      other -> GoSelector other "IntVal"
                    else rawVal
                  pvTmp = "__sf_pv_" <> show fid
                Just
                  { stmts:
                      [ GoAssign pvTmp nextPv ]
                        <> stateIterMuts
                        <> [ GoMutate pt.popValVar (GoVar pvTmp)
                           , rawGo (pt.stkVar <> " = " <> pt.stkVar <> "[:len(" <> pt.stkVar <> ")-1]")
                           , GoContinue pt.popLoopLbl
                           ]
                  , steps: steps + 1
                  , fid: fid + 1
                  , hitPop: true
                  }
          _ | steps == 0 -> Nothing
            | otherwise -> do
                progStmts <- materializeFoldProg ctx.model ctx.arenaSlots sv
                Just { stmts: stateIterMuts <> progStmts, steps, fid, hitPop: false }
      Nothing
        | steps == 0 -> Nothing
        | otherwise -> do
            let
              stateWriteStmts = Array.mapMaybe
                (\s -> case Map.lookup s.iterVar stateEnv of
                  Just expr | expr /= GoVar s.iterVar -> Just (GoMutate s.loopVar expr)
                  _ -> Nothing)
                ctx.model.stateVars
            progStmts <- materializeFoldProg ctx.model ctx.arenaSlots sv
            Just { stmts: stateWriteStmts <> progStmts, steps, fid, hitPop: false }

materializeFoldProg :: PooledStack.LoopModel -> ArenaSlotMap -> StaticVal -> Maybe (Array GoExpr)
materializeFoldProg model arenaSlots = case _ of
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
-- 4. Expression Substitution & AST Helpers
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
    other -> mapGoExprChildren rw other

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
    GoFuncBlock ps ss rt ->
      let ren' = foldl (\m (Tuple p _) -> Map.delete p m) ren ps
      in GoFuncBlock ps (map (substVarsExpr ren') ss) rt
    GoFuncLit ps ss ret rt ->
      let ren' = foldl (\m (Tuple p _) -> Map.delete p m) ren ps
      in GoFuncLit ps (map (substVarsExpr ren') ss) (substVarsExpr ren' ret) rt
    e@(GoIIFE _ _ _) -> e
    e@(GoLetRec _ _) -> e
    other -> mapGoExprChildren rw other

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
