module Gopurs.Opt.Effects.EffectRefHoist
  ( hoist
  , hoistWithInvariants
  , hoistInvariantParams
  , guardLoopIntMuls
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (all, any, foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoFunctions (Parameters)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Data.Tuple (Tuple(..), fst)

-- Hoist loop-invariant parameters of an effectTailLoop out of the GoFor body
-- so large invariant structs/values are bound once before the loop instead of
-- copied on every iteration.
hoistInvariantParams
  :: Parameters
  -> Parameters
  -> Array String
  -> Array GoExpr
  -> { preLoop :: Array GoExpr, loopStmts :: Array GoExpr }
hoistInvariantParams params lParams effLoopNames bodyStmts =
  let
    invariant = findInvariantParams params effLoopNames bodyStmts
    invLpNames = Set.fromFoldable
      (Array.mapMaybe (\(Tuple (Tuple pName _) lpName) ->
        if Set.member pName invariant then Just lpName else Nothing)
        (Array.zip params effLoopNames))
    preLoop = Array.concatMap
      (\(Tuple (Tuple pName ty) (Tuple (Tuple origLoopName _) lpName)) ->
        if Set.member pName invariant then
          [ rawGo ("var " <> pName <> " " <> goTypeToStr ty <> " = " <> origLoopName)
          , GoMutate "_" (GoVar pName)
          ]
        else if lpName == origLoopName then
          []
        else
          [ GoAssign lpName (GoVar origLoopName) ])
      (Array.zip params (Array.zip lParams effLoopNames))
    bindMutVars = Array.concatMap
      (\(Tuple (Tuple pName ty) lpName) ->
        if Set.member pName invariant then []
        else
          [ rawGo ("var " <> pName <> " " <> goTypeToStr ty <> " = " <> lpName)
          , GoMutate "_" (GoVar pName)
          ])
      (Array.zip params effLoopNames)
    dropInvMutates = Array.concatMap go
      where
      go = case _ of
        GoMutate target _ | Set.member target invLpNames -> []
        GoBlock inner -> [ GoBlock (Array.concatMap go inner) ]
        GoIfElse c y n -> [ GoIfElse c (Array.concatMap go y) (Array.concatMap go n) ]
        GoFor lbl inner -> [ GoFor lbl (Array.concatMap go inner) ]
        GoForRange hdr inner -> [ GoForRange hdr (Array.concatMap go inner) ]
        other -> [ other ]
  in
    { preLoop
    , loopStmts: bindMutVars <> dropInvMutates bodyStmts
    }

-- Hoist a single loop-invariant Effect.Ref out of a self-tail-recursive Effect
-- loop when the loop body performs no escaping closures or unknown effectful
-- calls. Acquires Mu.Lock() once before the loop, caches Val (or unboxed int64
-- when every read uses .IntVal and every write stores gopurs_runtime.Int(...))
-- in a loop-local variable, and flushes Val + Mu.Unlock() before every return.
hoist
  :: Parameters
  -> Array String
  -> Array GoExpr
  -> Array GoExpr
  -> Maybe { preLoop :: Array GoExpr, loopStmts :: Array GoExpr }
hoist = hoistWithInvariants Set.empty

hoistWithInvariants
  :: Set String
  -> Parameters
  -> Array String
  -> Array GoExpr
  -> Array GoExpr
  -> Maybe { preLoop :: Array GoExpr, loopStmts :: Array GoExpr }
hoistWithInvariants extraInvariants params effLoopNames initLoopVars loopStmts = do
  let
    invariantParams = Set.union extraInvariants (findInvariantParams params effLoopNames loopStmts)
  if Set.isEmpty invariantParams then Nothing
  else do
    let aliases = collectAliases invariantParams loopStmts
    -- Ensure the loop body contains no closures or unknown calls that could
    -- alias/mutate the ref or spawn goroutines.
    if not (all isSafeEffectStmt loopStmts) then Nothing
    else do
      -- Find every AsEffectRef(arg) binding: stVar := gopurs_runtime.AsEffectRef(arg).
      let refBinds = collectAsEffectRefs loopStmts
      if Array.null refBinds then Nothing
      else do
        -- Resolve every AsEffectRef argument to a canonical invariant root.
        resolved <- resolveSingleRoot aliases invariantParams refBinds
        let
          stVars = Set.fromFoldable (map _.stVar refBinds)
          -- Verify every stVar is used exclusively via Mu.Lock/Unlock and .Val reads/writes.
        if not (all (validStVarUsage stVars) loopStmts) then Nothing
        else do
          let
            curVars = collectValReadVars stVars loopStmts
            hasWrites = hasAtLeastOneWrite stVars loopStmts
            allInt64 =
              not (Set.isEmpty curVars)
              && all (onlyIntValReads curVars) loopStmts
              && all (onlyIntWrites stVars) loopStmts
            preRefExpr = toPreLoopExpr resolved
            stName = "__gopurs_hoist_ref_st"
            valName = "__gopurs_hoist_ref_val"
            preLoop =
              initLoopVars
              <> [ GoAssign stName (GoCall (GoSelector (GoVar "gopurs_runtime") "AsEffectRef") [ preRefExpr ])
                 , GoCall (GoSelector (GoSelector (GoVar stName) "Mu") "Lock") []
                 , GoAssign valName
                     (if allInt64 then
                       GoSelector (GoSelector (GoVar stName) "Val") "IntVal"
                      else
                       GoSelector (GoVar stName) "Val")
                 , GoMutate "_" (GoVar valName)
                 ]
            rewritten = Array.concatMap (rewriteStmt stVars curVars allInt64 hasWrites stName valName) loopStmts
          Just { preLoop, loopStmts: rewritten }

data FieldAccessKind
  = AccessSelector
  | AccessStruct
  | AccessRecordField

derive instance eqFieldAccessKind :: Eq FieldAccessKind

data InvariantRoot
  = RootParam String
  | RootField FieldAccessKind String String

derive instance eqInvariantRoot :: Eq InvariantRoot

findInvariantParams :: Parameters -> Array String -> Array GoExpr -> Set String
findInvariantParams params effLoopNames stmts =
  let
    pairs = Array.zipWith (\p lp -> Tuple (fst p) lp) params effLoopNames
    checkParam (Tuple pName lpName) = all (mutationPreserves pName lpName) stmts
  in
    Set.fromFoldable (map fst (Array.filter checkParam pairs))

mutationPreserves :: String -> String -> GoExpr -> Boolean
mutationPreserves pName lpName = go
  where
  go = case _ of
    GoMutate target rhs | target == lpName -> rhs == GoVar pName
    GoBlock inner -> all go inner
    GoIfElse _ y n -> all go y && all go n
    GoFor _ inner -> all go inner
    GoForRange _ inner -> all go inner
    _ -> true

collectAliases :: Set String -> Array GoExpr -> Map String InvariantRoot
collectAliases invariantParams stmts =
  let
    initMap = foldl (\m p -> Map.insert p (RootParam p) m) Map.empty (Array.fromFoldable invariantParams)
    step m = case _ of
      GoAssign target (GoVar src) -> case Map.lookup src m of
        Just root -> Map.insert target root m
        Nothing -> m
      GoAssign target (GoSelector (GoVar src) field) -> case Map.lookup src m of
        Just (RootParam p) -> Map.insert target (RootField AccessSelector p field) m
        _ -> m
      GoAssign target (GoStructAccess (GoVar src) field) -> case Map.lookup src m of
        Just (RootParam p) -> Map.insert target (RootField AccessStruct p field) m
        _ -> m
      GoAssign target (GoRecordFieldAccess (GoVar src) field) -> case Map.lookup src m of
        Just (RootParam p) -> Map.insert target (RootField AccessRecordField p field) m
        _ -> m
      GoBlock inner -> foldl step m inner
      GoIfElse _ y n -> foldl step (foldl step m y) n
      _ -> m
  in
    foldl step initMap stmts

collectAsEffectRefs :: Array GoExpr -> Array { stVar :: String, arg :: GoExpr }
collectAsEffectRefs = Array.concatMap go
  where
  go = case _ of
    GoAssign stVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsEffectRef") [ arg ]) ->
      [ { stVar, arg } ]
    GoBlock inner -> Array.concatMap go inner
    GoIfElse _ y n -> Array.concatMap go y <> Array.concatMap go n
    _ -> []

resolveSingleRoot :: Map String InvariantRoot -> Set String -> Array { stVar :: String, arg :: GoExpr } -> Maybe InvariantRoot
resolveSingleRoot aliases _ binds = do
  let
    resolveArg = case _ of
      GoVar v -> Map.lookup v aliases
      GoSelector (GoVar v) field -> case Map.lookup v aliases of
        Just (RootParam p) -> Just (RootField AccessSelector p field)
        _ -> Nothing
      GoStructAccess (GoVar v) field -> case Map.lookup v aliases of
        Just (RootParam p) -> Just (RootField AccessStruct p field)
        _ -> Nothing
      GoRecordFieldAccess (GoVar v) field -> case Map.lookup v aliases of
        Just (RootParam p) -> Just (RootField AccessRecordField p field)
        _ -> Nothing
      _ -> Nothing
  first <- Array.head binds
  root <- resolveArg first.arg
  if all (\b -> resolveArg b.arg == Just root) binds then Just root else Nothing

toPreLoopExpr :: InvariantRoot -> GoExpr
toPreLoopExpr = case _ of
  RootParam p -> GoVar p
  RootField AccessSelector p f -> GoSelector (GoVar p) f
  RootField AccessStruct p f -> GoStructAccess (GoVar p) f
  RootField AccessRecordField p f -> GoRecordFieldAccess (GoVar p) f

isUnreachableRaw :: GoExpr -> Boolean
isUnreachableRaw = case _ of
  GoRaw code -> String.contains (Pattern "panic(\"unreachable\")") code.text
  _ -> false

isSafeEffectStmt :: GoExpr -> Boolean
isSafeEffectStmt = go
  where
  go = case _ of
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    GoRaw code -> not (String.contains (Pattern "Apply") code.text || String.contains (Pattern "Fail") code.text)
    GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") args | any isUnreachableRaw args -> true
    GoCall fn args -> isSafeCall fn && all go args
    GoBlock inner -> all go inner
    GoIfElse c y n -> go c && all go y && all go n
    GoFor _ inner -> all go inner
    GoForRange _ inner -> all go inner
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    GoBinOp _ l r -> go l && go r
    GoPrefixOp _ e -> go e
    GoSelector e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoIndex e i -> go e && go i
    GoTypeAssertion e _ -> go e
    GoBoxStructPointer _ e -> go e
    GoConstructor _ _ _ args -> all go args
    GoStructValue _ _ args -> all go args
    GoConstructorAccess e _ _ _ _ -> go e
    GoBranch bs d -> all (\(Tuple c v) -> go c && go v) bs && go d
    GoIIFE _ v b -> go v && go b
    _ -> true

isSafeCall :: GoExpr -> Boolean
isSafeCall = case _ of
  GoSelector (GoVar "gopurs_runtime") name ->
    Array.elem name
      [ "AsEffectRef"
      , "Int", "Bool", "Float", "Str", "StrWithCodeUnits"
      , "IntAdd", "IntSub", "IntMul", "IntMulExact32", "IntDiv", "IntMod"
      , "IntModPos64", "IntModPos32", "IntDivPos64", "IntDivPos32"
      , "IntBitAnd", "IntBitOr", "IntBitXor", "IntBitNot", "IntShl", "IntShr", "IntZshr"
      , "IntComplement", "IntNegate"
      ]
  GoSelector (GoSelector (GoVar _) "Mu") name -> name == "Lock" || name == "Unlock"
  GoRef (SymbolReference sym) -> sym.name == "Get_Data_Unit_unit"
  GoRef (LocalReference name) -> name == "Get_Data_Unit_unit"
  GoVar name -> name == "Get_Data_Unit_unit" || name == "int64" || name == "int32" || name == "uint64"
  _ -> false

validStVarUsage :: Set String -> GoExpr -> Boolean
validStVarUsage stVars = goStmt
  where
  mentionsSt = case _ of
    GoVar v -> Set.member v stVars
    GoSelector e _ -> mentionsSt e
    GoStructAccess e _ -> mentionsSt e
    GoRecordFieldAccess e _ -> mentionsSt e
    GoRecordAccess e _ -> mentionsSt e
    GoRecordAccessStatic e _ _ -> mentionsSt e
    GoCall f args -> mentionsSt f || any mentionsSt args
    GoBinOp _ l r -> mentionsSt l || mentionsSt r
    GoPrefixOp _ e -> mentionsSt e
    GoIndex e i -> mentionsSt e || mentionsSt i
    GoTypeAssertion e _ -> mentionsSt e
    GoBoxStructPointer _ e -> mentionsSt e
    GoConstructor _ _ _ args -> any mentionsSt args
    GoStructValue _ _ args -> any mentionsSt args
    GoConstructorAccess e _ _ _ _ -> mentionsSt e
    _ -> false

  goStmt = case _ of
    GoAssign stVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsEffectRef") [ arg ]) | Set.member stVar stVars ->
      not (mentionsSt arg)
    GoCall (GoSelector (GoSelector (GoVar stVar) "Mu") m) [] | Set.member stVar stVars && (m == "Lock" || m == "Unlock") ->
      true
    GoMutate "_" (GoVar stVar) | Set.member stVar stVars ->
      true
    GoAssign _ (GoSelector (GoVar stVar) "Val") | Set.member stVar stVars ->
      true
    GoMutate target rhs | isStValTarget target ->
      not (mentionsSt rhs)
    GoBlock inner -> all goStmt inner
    GoIfElse c y n -> not (mentionsSt c) && all goStmt y && all goStmt n
    GoFor _ inner -> all goStmt inner
    GoForRange _ inner -> all goStmt inner
    GoAssign _ e -> not (mentionsSt e)
    GoMutate _ e -> not (mentionsSt e)
    GoReturn e -> not (mentionsSt e)
    other -> not (mentionsSt other)

  isStValTarget target = any (\st -> target == st <> ".Val") (Array.fromFoldable stVars)

collectValReadVars :: Set String -> Array GoExpr -> Set String
collectValReadVars stVars stmts =
  let
    mutated = collectMutatedVars stmts
    direct = Set.fromFoldable (Array.concatMap goDirect stmts)
    expand s =
      let s' = foldl stepAlias s stmts
      in if s' == s then s else expand s'
    stepAlias s = case _ of
      GoAssign alias (GoVar src)
        | Set.member src s && not (Set.member alias mutated) -> Set.insert alias s
      GoBlock inner -> foldl stepAlias s inner
      GoIfElse _ y n -> foldl stepAlias (foldl stepAlias s y) n
      _ -> s
  in
    expand direct
  where
  goDirect = case _ of
    GoAssign curVar (GoSelector (GoVar stVar) "Val") | Set.member stVar stVars -> [ curVar ]
    GoBlock inner -> Array.concatMap goDirect inner
    GoIfElse _ y n -> Array.concatMap goDirect y <> Array.concatMap goDirect n
    _ -> []

  collectMutatedVars = Set.fromFoldable <<< Array.concatMap goMut
    where
    goMut = case _ of
      GoMutate target _ | target /= "_" -> [ target ]
      GoBlock inner -> Array.concatMap goMut inner
      GoIfElse _ y n -> Array.concatMap goMut y <> Array.concatMap goMut n
      GoFor _ inner -> Array.concatMap goMut inner
      GoForRange _ inner -> Array.concatMap goMut inner
      _ -> []

onlyIntValReads :: Set String -> GoExpr -> Boolean
onlyIntValReads curVars = goStmt
  where
  goExpr = case _ of
    GoSelector (GoVar v) "IntVal" | Set.member v curVars -> true
    GoVar v | Set.member v curVars -> false
    GoCall f args -> goExpr f && all goExpr args
    GoSelector e _ -> goExpr e
    GoStructAccess e _ -> goExpr e
    GoRecordFieldAccess e _ -> goExpr e
    GoRecordAccess e _ -> goExpr e
    GoRecordAccessStatic e _ _ -> goExpr e
    GoBinOp _ l r -> goExpr l && goExpr r
    GoPrefixOp _ e -> goExpr e
    GoIndex e i -> goExpr e && goExpr i
    GoTypeAssertion e _ -> goExpr e
    GoBoxStructPointer _ e -> goExpr e
    GoConstructor _ _ _ args -> all goExpr args
    GoStructValue _ _ args -> all goExpr args
    GoConstructorAccess e _ _ _ _ -> goExpr e
    _ -> true

  goStmt = case _ of
    GoAssign curVar (GoSelector (GoVar _) "Val") | Set.member curVar curVars -> true
    GoAssign alias (GoVar src) | Set.member alias curVars && Set.member src curVars -> true
    GoMutate "_" (GoVar curVar) | Set.member curVar curVars -> true
    GoBlock inner -> all goStmt inner
    GoIfElse c y n -> goExpr c && all goStmt y && all goStmt n
    GoFor _ inner -> all goStmt inner
    GoForRange _ inner -> all goStmt inner
    GoAssign _ e -> goExpr e
    GoMutate _ e -> goExpr e
    GoReturn e -> goExpr e
    other -> goExpr other

onlyIntWrites :: Set String -> GoExpr -> Boolean
onlyIntWrites stVars = go
  where
  isStVal target = any (\st -> target == st <> ".Val") (Array.fromFoldable stVars)
  go = case _ of
    GoMutate target rhs | isStVal target -> case rhs of
      GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ _ ] -> true
      _ -> false
    GoBlock inner -> all go inner
    GoIfElse _ y n -> all go y && all go n
    GoFor _ inner -> all go inner
    GoForRange _ inner -> all go inner
    _ -> true

hasAtLeastOneWrite :: Set String -> Array GoExpr -> Boolean
hasAtLeastOneWrite stVars = any go
  where
  isStVal target = any (\st -> target == st <> ".Val") (Array.fromFoldable stVars)
  go = case _ of
    GoMutate target _ | isStVal target -> true
    GoBlock inner -> any go inner
    GoIfElse _ y n -> any go y || any go n
    _ -> false

rewriteStmt :: Set String -> Set String -> Boolean -> Boolean -> String -> String -> GoExpr -> Array GoExpr
rewriteStmt stVars curVars allInt64 hasWrites stName valName = goStmt
  where
  isStVal target = any (\st -> target == st <> ".Val") (Array.fromFoldable stVars)

  goExpr = case _ of
    GoSelector (GoVar v) "IntVal" | allInt64 && Set.member v curVars -> GoVar v
    GoCall f args -> GoCall (goExpr f) (map goExpr args)
    GoSelector e f -> GoSelector (goExpr e) f
    GoStructAccess e f -> GoStructAccess (goExpr e) f
    GoRecordFieldAccess e f -> GoRecordFieldAccess (goExpr e) f
    GoRecordAccess e f -> GoRecordAccess (goExpr e) f
    GoRecordAccessStatic e i s -> GoRecordAccessStatic (goExpr e) i s
    GoBinOp op l r -> GoBinOp op (goExpr l) (goExpr r)
    GoPrefixOp op e -> GoPrefixOp op (goExpr e)
    GoIndex e i -> GoIndex (goExpr e) (goExpr i)
    GoTypeAssertion e t -> GoTypeAssertion (goExpr e) t
    GoBoxStructPointer h e -> GoBoxStructPointer h (goExpr e)
    GoConstructor tag sym tys args -> GoConstructor tag sym tys (map goExpr args)
    GoStructValue n tys args -> GoStructValue n tys (map goExpr args)
    GoConstructorAccess e sym tys i b -> GoConstructorAccess (goExpr e) sym tys i b
    other -> other

  flushAndUnlock =
    (if hasWrites then
      [ GoMutate (stName <> ".Val")
          (if allInt64 then
            GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar valName ]
           else
            GoVar valName)
      ]
     else [])
    <> [ GoCall (GoSelector (GoSelector (GoVar stName) "Mu") "Unlock") [] ]

  goStmt = case _ of
    GoAssign stVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsEffectRef") [ _ ]) | Set.member stVar stVars ->
      []
    GoCall (GoSelector (GoSelector (GoVar stVar) "Mu") m) [] | Set.member stVar stVars && (m == "Lock" || m == "Unlock") ->
      []
    GoMutate "_" (GoVar stVar) | Set.member stVar stVars ->
      []
    GoAssign curVar (GoSelector (GoVar stVar) "Val") | Set.member stVar stVars ->
      [ GoAssign curVar (GoVar valName)
      , GoMutate "_" (GoVar curVar)
      ]
    GoAssign alias (GoVar src) | allInt64 && Set.member alias curVars && Set.member src curVars ->
      [ GoAssign alias (GoVar src)
      , GoMutate "_" (GoVar alias)
      ]
    GoMutate "_" (GoVar curVar) | allInt64 && Set.member curVar curVars ->
      []
    GoMutate target rhs | isStVal target ->
      if allInt64 then case rhs of
        GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ inner ] ->
          [ GoMutate valName (goExpr inner) ]
        _ -> [ GoMutate valName (goExpr rhs) ]
      else [ GoMutate valName (goExpr rhs) ]
    GoReturn e ->
      flushAndUnlock <> [ GoReturn (goExpr e) ]
    GoBlock inner ->
      [ GoBlock (Array.concatMap goStmt inner) ]
    GoIfElse c y n ->
      [ GoIfElse (goExpr c) (Array.concatMap goStmt y) (Array.concatMap goStmt n) ]
    GoAssign t e ->
      [ GoAssign t (goExpr e) ]
    GoMutate t e ->
      [ GoMutate t (goExpr e) ]
    other ->
      [ goExpr other ]

-- Hoist pre-loop int32 range checks for pure IntMul operands inside self-tail
-- loops so IntMul can use the inlined IntMulExact32 fast path (handling LCG
-- and hash multipliers > 2^26 when |a*b| <= 2^53) without duplicating the loop.
guardLoopIntMuls
  :: Set String
  -> Parameters
  -> Array String
  -> Array GoExpr
  -> Array GoExpr
  -> { preLoop :: Array GoExpr, loopStmts :: Array GoExpr }
guardLoopIntMuls extraInvariants params effLoopNames preLoop loopStmts =
  let
    invariantParams = Set.union extraInvariants (findInvariantParams params effLoopNames loopStmts)
    int64Params = Set.fromFoldable (Array.mapMaybe (\(Tuple n ty) -> if ty == TypeInt64 then Just n else Nothing) params)
    loopNameByParam = Map.fromFoldable (Array.zipWith (\p lp -> Tuple (fst p) lp) params effLoopNames)
    -- Collect writes to every non-invariant int64 loop param and local temp.
    paramBackWrites = collectMutWrites loopStmts
    localAssigns = collectLocalAssigns loopStmts
    isNarrowingOp = case _ of
      GoInt n -> n >= bottom && n <= top
      GoCall (GoVar "int64") [ GoInt n ] -> n >= bottom && n <= top
      GoCall (GoSelector (GoVar "gopurs_runtime") fn) _ ->
        Array.elem fn
          [ "IntAdd", "IntSub", "IntMul", "IntMulExact32", "IntNegate"
          , "IntBitAnd", "IntBitOr", "IntBitXor", "IntBitNot"
          , "IntShl", "IntShr", "IntZshr"
          , "IntModPos64", "IntModPos32", "IntDivPos64", "IntDivPos32"
          ]
      GoBinOp "&" _ (GoInt m) -> m >= 0 && m <= top
      _ -> false
    -- Fixed-point of local variables (assigned or mutated) whose values are
    -- guaranteed int32 once initial int32 params pass the pre-loop check.
    mutatedTargets = Set.fromFoldable (Map.keys paramBackWrites)
    initNormParams = Set.filter (\p -> not (Set.member p invariantParams)) int64Params
    initNormTemps = Set.union (Set.fromFoldable (Map.keys localAssigns)) mutatedTargets
    exprIsNorm pSet tSet = case _ of
      GoVar v -> Set.member v pSet || Set.member v tSet
      e -> isNarrowingOp e
    fixNorm pSet tSet =
      let
        tSet' = Set.filter (\t ->
          let
            aWrites = fromMaybe [] (Map.lookup t localAssigns)
            mWrites = fromMaybe [] (Map.lookup t paramBackWrites)
            allW = aWrites <> mWrites
          in not (Array.null allW) && all (exprIsNorm pSet tSet) allW
        ) tSet
        pSet' = Set.filter (\p ->
          case Map.lookup p loopNameByParam of
            Nothing -> false
            Just lp ->
              let ws = fromMaybe [] (Map.lookup lp paramBackWrites)
              in not (Array.null ws) && all (exprIsNorm pSet tSet') ws
        ) pSet
      in
        if pSet' == pSet && tSet' == tSet then { pSet, tSet }
        else fixNorm pSet' tSet'
    { pSet: normParams, tSet: normTemps } = fixNorm initNormParams initNormTemps
    -- Given an IntMul operand, return Just (array of pre-loop check exprs) if
    -- it is pure and provably int32 once those pre-loop exprs fit in int32.
    operandChecks :: GoExpr -> Maybe (Array GoExpr)
    operandChecks expr
      | isNarrowingOp expr && isPureExpr expr = Just []
      | otherwise = case expr of
          GoVar v
            | Set.member v normParams ->
                map (\lp -> [ GoVar lp ]) (Map.lookup v loopNameByParam)
            | Set.member v normTemps ->
                -- Depends on all normParams being int32 on entry (conservative)
                Just (Array.mapMaybe (\p -> map GoVar (Map.lookup p loopNameByParam)) (Array.fromFoldable normParams))
            | Set.member v invariantParams ->
                Just [ GoVar v ]
            | otherwise -> Nothing
          GoSelector (GoVar v) f | Set.member v invariantParams ->
            Just [ GoSelector (GoVar v) f ]
          GoStructAccess (GoVar v) f | Set.member v invariantParams ->
            Just [ GoStructAccess (GoVar v) f ]
          GoRecordFieldAccess (GoVar v) f | Set.member v invariantParams ->
            Just [ GoRecordFieldAccess (GoVar v) f ]
          _ -> Nothing
    -- Rewrite statements, lifting qualifying IntMul calls out of pure arithmetic
    -- expressions when operands are pure.
    rew = rewriteStmts operandChecks 0 [] loopStmts
    uniqueChecks = Array.nubEq rew.checks
  in
    if rew.nextId == 0 || Array.length uniqueChecks > 6 then
      { preLoop, loopStmts }
    else
      let
        fits32 e = GoBinOp "==" (GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ e ] ]) e
        guardExpr = case Array.uncons uniqueChecks of
          Nothing -> rawGo "true"
          Just { head, tail } -> foldl (GoBinOp "&&") (fits32 head) (map fits32 tail)
        okVar = "__gopurs_mul32_ok"
      in
        { preLoop: preLoop <> [ GoAssign okVar guardExpr, GoMutate "_" (GoVar okVar) ]
        , loopStmts: rew.stmts
        }
  where
  fromMaybe d = case _ of
    Just x -> x
    Nothing -> d

  isPureExpr = case _ of
    GoVar _ -> true
    GoInt _ -> true
    GoSelector e _ -> isPureExpr e
    GoStructAccess e _ -> isPureExpr e
    GoRecordFieldAccess e _ -> isPureExpr e
    GoBinOp op l r -> op /= "/" && op /= "%" && isPureExpr l && isPureExpr r
    GoPrefixOp _ e -> isPureExpr e
    GoCall (GoVar fn) [ a ] | fn == "int64" || fn == "int32" || fn == "uint64" -> isPureExpr a
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) args ->
      Array.elem fn
        [ "IntAdd", "IntSub", "IntMul", "IntMulExact32", "IntNegate"
        , "IntBitAnd", "IntBitOr", "IntBitXor", "IntBitNot"
        , "IntShl", "IntShr", "IntZshr"
        , "IntModPos64", "IntModPos32", "IntDivPos64", "IntDivPos32"
        ] && all isPureExpr args
    _ -> false

  collectMutWrites = foldl step Map.empty
    where
    addWrite m k v = Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) v)) k m
    step m = case _ of
      GoMutate target rhs | target /= "_" -> addWrite m target rhs
      GoBlock inner -> foldl step m inner
      GoIfElse _ y n -> foldl step (foldl step m y) n
      GoFor _ inner -> foldl step m inner
      GoForRange _ inner -> foldl step m inner
      _ -> m

  collectLocalAssigns = foldl step Map.empty
    where
    addWrite m k v = Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) v)) k m
    step m = case _ of
      GoAssign target rhs -> addWrite m target rhs
      GoBlock inner -> foldl step m inner
      GoIfElse _ y n -> foldl step (foldl step m y) n
      GoFor _ inner -> foldl step m inner
      GoForRange _ inner -> foldl step m inner
      _ -> m

  rewriteExpr operandChecks st = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") "IntMul") [ a, b ] ->
      let
        ra = rewriteExpr operandChecks st a
        rb = rewriteExpr operandChecks ra.st b
      in case operandChecks a, operandChecks b of
        Just ca, Just cb | isPureExpr ra.expr && isPureExpr rb.expr ->
          let
            tmp = "__gopurs_mul32_" <> show rb.st.nextId
            mulStmts =
              [ rawGo ("var " <> tmp <> " int64")
              , GoIfElse (GoVar "__gopurs_mul32_ok")
                  [ GoMutate tmp (GoCall (GoSelector (GoVar "gopurs_runtime") "IntMulExact32") [ ra.expr, rb.expr ]) ]
                  [ GoMutate tmp (GoCall (GoSelector (GoVar "gopurs_runtime") "IntMul") [ ra.expr, rb.expr ]) ]
              ]
          in
            { expr: GoVar tmp
            , st: { nextId: rb.st.nextId + 1, checks: rb.st.checks <> ca <> cb, lifted: rb.st.lifted <> mulStmts }
            }
        _, _ ->
          { expr: GoCall (GoSelector (GoVar "gopurs_runtime") "IntMul") [ ra.expr, rb.expr ], st: rb.st }
    GoCall fn args | isSafeOuterCall fn ->
      let
        step acc arg =
          let r = rewriteExpr operandChecks acc.st arg
          in { args: Array.snoc acc.args r.expr, st: r.st }
        res = foldl step { args: [], st } args
      in { expr: GoCall fn res.args, st: res.st }
    GoBinOp op l r | op /= "&&" && op /= "||" ->
      let
        rl = rewriteExpr operandChecks st l
        rr = rewriteExpr operandChecks rl.st r
      in { expr: GoBinOp op rl.expr rr.expr, st: rr.st }
    GoPrefixOp op e ->
      let re = rewriteExpr operandChecks st e
      in { expr: GoPrefixOp op re.expr, st: re.st }
    other -> { expr: other, st }

  isSafeOuterCall = case _ of
    GoVar fn -> fn == "int64" || fn == "int32" || fn == "max" || fn == "min"
    GoSelector (GoVar "gopurs_runtime") fn ->
      Array.elem fn
        [ "Int", "IntAdd", "IntSub", "IntMul", "IntMulExact32", "IntNegate"
        , "IntBitAnd", "IntBitOr", "IntBitXor", "IntBitNot"
        , "IntShl", "IntShr", "IntZshr"
        , "IntModPos64", "IntModPos32", "IntDivPos64", "IntDivPos32"
        ]
    _ -> false

  rewriteStmts operandChecks nextId0 checks0 = foldl step { nextId: nextId0, checks: checks0, stmts: [] }
    where
    step acc = case _ of
      GoAssign t e ->
        let r = rewriteExpr operandChecks { nextId: acc.nextId, checks: acc.checks, lifted: [] } e
        in { nextId: r.st.nextId, checks: r.st.checks, stmts: acc.stmts <> r.st.lifted <> [ GoAssign t r.expr ] }
      GoMutate t e ->
        let r = rewriteExpr operandChecks { nextId: acc.nextId, checks: acc.checks, lifted: [] } e
        in { nextId: r.st.nextId, checks: r.st.checks, stmts: acc.stmts <> r.st.lifted <> [ GoMutate t r.expr ] }
      GoReturn e ->
        let r = rewriteExpr operandChecks { nextId: acc.nextId, checks: acc.checks, lifted: [] } e
        in { nextId: r.st.nextId, checks: r.st.checks, stmts: acc.stmts <> r.st.lifted <> [ GoReturn r.expr ] }
      GoBlock inner ->
        let r = rewriteStmts operandChecks acc.nextId acc.checks inner
        in { nextId: r.nextId, checks: r.checks, stmts: Array.snoc acc.stmts (GoBlock r.stmts) }
      GoIfElse c y n ->
        let
          rc = rewriteExpr operandChecks { nextId: acc.nextId, checks: acc.checks, lifted: [] } c
          ry = rewriteStmts operandChecks rc.st.nextId rc.st.checks y
          rn = rewriteStmts operandChecks ry.nextId ry.checks n
        in { nextId: rn.nextId, checks: rn.checks, stmts: acc.stmts <> rc.st.lifted <> [ GoIfElse rc.expr ry.stmts rn.stmts ] }
      other ->
        acc { stmts = Array.snoc acc.stmts other }
