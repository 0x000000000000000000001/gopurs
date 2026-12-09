module Gopurs.Opt.Effects.EffectRefHoist
  ( hoist
  , hoistInvariantParams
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
import Data.Tuple (Tuple(..), fst)
import Gopurs.Ast.GoAst (GoExpr(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoFunctions (Parameters)
import Gopurs.Ast.GoSymbol (GoReference(..))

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
hoist params effLoopNames initLoopVars loopStmts = do
  let
    invariantParams = findInvariantParams params effLoopNames loopStmts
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
            allInt64 =
              not (Set.isEmpty curVars)
              && all (onlyIntValReads curVars) loopStmts
              && all (onlyIntWrites stVars) loopStmts
              && hasAtLeastOneWrite stVars loopStmts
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
                 ]
            rewritten = Array.concatMap (rewriteStmt stVars curVars allInt64 stName valName) loopStmts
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
      , "IntAdd", "IntSub", "IntMul", "IntDiv", "IntMod", "IntModPos64"
      , "IntBitAnd", "IntBitOr", "IntBitXor", "IntShl", "IntShr", "IntZshr"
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
collectValReadVars stVars = Set.fromFoldable <<< Array.concatMap go
  where
  go = case _ of
    GoAssign curVar (GoSelector (GoVar stVar) "Val") | Set.member stVar stVars -> [ curVar ]
    GoBlock inner -> Array.concatMap go inner
    GoIfElse _ y n -> Array.concatMap go y <> Array.concatMap go n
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

rewriteStmt :: Set String -> Set String -> Boolean -> String -> String -> GoExpr -> Array GoExpr
rewriteStmt stVars curVars allInt64 stName valName = goStmt
  where
  isStVal target = any (\st -> target == st <> ".Val") (Array.fromFoldable stVars)

  goExpr = case _ of
    GoSelector (GoVar v) "IntVal" | allInt64 && Set.member v curVars -> GoVar valName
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
    [ GoMutate (stName <> ".Val")
        (if allInt64 then
          GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar valName ]
         else
          GoVar valName)
    , GoCall (GoSelector (GoSelector (GoVar stName) "Mu") "Unlock") []
    ]

  goStmt = case _ of
    GoAssign stVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsEffectRef") [ _ ]) | Set.member stVar stVars ->
      []
    GoCall (GoSelector (GoSelector (GoVar stVar) "Mu") m) [] | Set.member stVar stVars && (m == "Lock" || m == "Unlock") ->
      []
    GoMutate "_" (GoVar stVar) | Set.member stVar stVars ->
      []
    GoAssign curVar (GoSelector (GoVar stVar) "Val") | Set.member stVar stVars ->
      if allInt64 then []
      else [ GoAssign curVar (GoVar valName) ]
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
