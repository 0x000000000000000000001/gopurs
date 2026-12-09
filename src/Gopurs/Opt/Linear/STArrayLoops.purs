module Gopurs.Opt.Linear.STArrayLoops
  ( optimizeDecls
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
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo, recordFieldName)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Opt.Linear.SlabLoops as SlabLoops
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass

-- | General loop-invariant `STArray` backing-slice hoisting for `GoFor` loops.
-- |
-- | When a `GoFor` loop contains no potentially-resizing operations (no push,
-- | pop, splice, modify, or arbitrary calls) and accesses one or more
-- | loop-invariant `STArray` values via inline `STArrayInts` / `STArrayFloats`
-- | / `STArrayBools` / `STArrayTyped[T]` peek/poke fast paths, hoists the
-- | backing slice extraction (`__st_sl_N := gopurs_runtime.STArray*(arr)`)
-- | once before the loop so the Go compiler keeps `(ptr, len)` in registers
-- | and avoids repeated `(*STArray)` loads and generic interface type
-- | assertions on every iteration.
-- |
-- | Soundness:
-- |   - `peek` and `poke` never resize or replace an already-active typed
-- |     backing slice. If the `STArray` is not currently in that typed
-- |     representation (e.g. `Ints32` or `Values`), the hoisted slice is `nil`
-- |     (`len == 0`) so `uint64(idx) < uint64(len(__st_sl_N))` is always false
-- |     and execution takes the existing unmodified slow fallback branch.

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls =
  let
    resizeFreeFns = computeResizeFreeFns modNameStr decls
    kindStableFns = computeKindStableFns modNameStr decls
  in map (optimizeDecl resizeFreeFns kindStableFns) decls

computeResizeFreeFns :: String -> Array GoDecl -> Set String
computeResizeFreeFns modNameStr decls =
  let
    ownerTag = "generated/" <> modNameStr
    fnList = Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn | fn.name.owner == ownerTag -> Just fn
        _ -> Nothing)
      decls
    fnMap = Map.fromFoldable (map (\fn -> Tuple fn.name.name fn) fnList)
    fixpoint current =
      let
        next = Set.filter
          (\name -> case Map.lookup name fnMap of
            Just fn -> bodyIsResizeFree current fn.body
            Nothing -> false)
          current
      in
        if Set.size next == Set.size current then next else fixpoint next
  in
    fixpoint (Set.fromFoldable (Map.keys fnMap))

computeKindStableFns :: String -> Array GoDecl -> Set String
computeKindStableFns modNameStr decls =
  let
    ownerTag = "generated/" <> modNameStr
    fnList = Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn | fn.name.owner == ownerTag -> Just fn
        _ -> Nothing)
      decls
    fnMap = Map.fromFoldable (map (\fn -> Tuple fn.name.name fn) fnList)
    fixpoint current =
      let
        next = Set.filter
          (\name -> case Map.lookup name fnMap of
            Just fn -> bodyIsKindStable current [ fn.body ]
            Nothing -> false)
          current
      in
        if Set.size next == Set.size current then next else fixpoint next
  in
    fixpoint (Set.fromFoldable (Map.keys fnMap))

optimizeDecl :: Set String -> Set String -> GoDecl -> GoDecl
optimizeDecl rfFns ksFns = case _ of
  GoFunctionDecl fn ->
    let
      paramNames = Set.fromFoldable (map fst fn.params)
      body0 = TailReturnPass.optimizeWithParams paramNames fn.body
      body1 = simplifyProvenInt32Muls paramNames body0
      body2 = rewriteExpr rfFns ksFns body1
    in GoFunctionDecl (fn { body = unboxDeadLocalMaybe body2 })
  GoCachedValue b ->
    GoCachedValue (b { expression = rewriteExpr rfFns ksFns (simplifyProvenInt32Muls Set.empty b.expression) })
  GoInitDecl sym e ->
    GoInitDecl sym (rewriteExpr rfFns ksFns (simplifyProvenInt32Muls Set.empty e))
  other -> other

rewriteExpr :: Set String -> Set String -> GoExpr -> GoExpr
rewriteExpr rfFns ksFns = go
  where
  go = case _ of
    GoBlock stmts -> GoBlock (Array.concatMap (rewriteStmtInBlock rfFns ksFns) stmts)
    GoFor label stmts ->
      let stmts0 = optimizeLoopRecordUpdates label stmts
      in case tryHoistFor rfFns ksFns label stmts0 of
        Just hoisted -> GoBlock hoisted
        Nothing -> GoFor label (Array.concatMap (rewriteStmtInBlock rfFns ksFns) stmts0)
    GoForRange hdr stmts ->
      case tryHoistForRange rfFns ksFns hdr stmts of
        Just hoisted -> GoBlock hoisted
        Nothing -> GoForRange hdr (Array.concatMap (rewriteStmtInBlock rfFns ksFns) stmts)
    GoIfElse c y n -> GoIfElse (go c) (Array.concatMap (rewriteStmtInBlock rfFns ksFns) y) (Array.concatMap (rewriteStmtInBlock rfFns ksFns) n)
    GoFuncBlock ps ss rt -> GoFuncBlock ps (Array.concatMap (rewriteStmtInBlock rfFns ksFns) ss) rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps (Array.concatMap (rewriteStmtInBlock rfFns ksFns) ss) (go ret) rt
    GoCall fn args -> GoCall (go fn) (map go args)
    GoTypeApply fn tys -> GoTypeApply (go fn) tys
    GoSelector e f -> GoSelector (go e) f
    GoReturn e -> GoReturn (go e)
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    GoConstructor t s tys args -> GoConstructor t s tys (map go args)
    GoConstructorDict t args -> GoConstructorDict t (map go args)
    GoConstructorAccess o s tys i b -> GoConstructorAccess (go o) s tys i b
    GoBoxStructPointer h e -> GoBoxStructPointer h (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    GoRecordDict ty props -> GoRecordDict ty (map (map go) props)
    GoRecordUpdateNative ty o props -> GoRecordUpdateNative ty (go o) (map (map go) props)
    GoRecordUpdateDict o props -> GoRecordUpdateDict (go o) (map (map go) props)
    GoRecordUpdateStatic o sz u1 u2 -> GoRecordUpdateStatic (go o) sz (map (map go) u1) (map (map go) u2)
    GoRecordAccess o f -> GoRecordAccess (go o) f
    GoStructAccess o f -> GoStructAccess (go o) f
    GoRecordFieldAccess o f -> GoRecordFieldAccess (go o) f
    GoRecordAccessStatic o sz i -> GoRecordAccessStatic (go o) sz i
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoIndex e i -> GoIndex (go e) (go i)
    GoIIFE k b body -> GoIIFE k (go b) (go body)
    GoLetRec bs body -> GoLetRec (map (map go) bs) (go body)
    GoBranch bs def -> GoBranch (map (\(Tuple c v) -> Tuple (go c) (go v)) bs) (go def)
    other -> other

rewriteStmtInBlock :: Set String -> Set String -> GoExpr -> Array GoExpr
rewriteStmtInBlock rfFns ksFns = case _ of
  GoFor label stmts ->
    let stmts0 = optimizeLoopRecordUpdates label stmts
    in case tryHoistFor rfFns ksFns label stmts0 of
      Just hoisted -> hoisted
      Nothing -> [ GoFor label (Array.concatMap (rewriteStmtInBlock rfFns ksFns) stmts0) ]
  GoForRange hdr stmts ->
    case tryHoistForRange rfFns ksFns hdr stmts of
      Just hoisted -> hoisted
      Nothing -> [ GoForRange hdr (Array.concatMap (rewriteStmtInBlock rfFns ksFns) stmts) ]
  other -> [ rewriteExpr rfFns ksFns other ]

type SliceSite =
  { slVar :: String
  , sliceFn :: String
  , arrVar :: String
  , idxVar :: String
  }

-- Match `<slVar> := <sliceFn>(<arrVar>); uint64(<idxVar>) < uint64(len(<slVar>))`
matchSliceCond :: String -> Maybe SliceSite
matchSliceCond rawText = do
  let parts = String.split (Pattern "; ") (String.trim rawText)
  case parts of
    [ bindPart, checkPart ] -> do
      Tuple slVar rhs <- case String.split (Pattern " := ") bindPart of
        [ l, r ] -> Just (Tuple (String.trim l) (String.trim r))
        _ -> Nothing
      let isSupportedFn fn =
            fn == "gopurs_runtime.STArrayInts"
              || fn == "gopurs_runtime.STArrayFloats"
              || fn == "gopurs_runtime.STArrayBools"
              || fn == "gopurs_runtime.STArrayVals"
              || (String.stripPrefix (Pattern "gopurs_runtime.STArrayTyped[") fn /= Nothing
                    && String.stripSuffix (Pattern "]") fn /= Nothing)
      -- Split `<sliceFn>(<arrVar>)` at last '('
      openIdx <- String.lastIndexOf (Pattern "(") rhs
      if String.stripSuffix (Pattern ")") rhs == Nothing then Nothing else pure unit
      let sliceFn = String.take openIdx rhs
      let arrVar = String.drop (openIdx + 1) (String.take (String.length rhs - 1) rhs)
      if not (isSupportedFn sliceFn) || not (isSimpleIdent arrVar) || not (isSimpleIdent slVar) then Nothing else pure unit
      -- Match `uint64(<idxVar>) < uint64(len(<slVar>))`
      let expectedSuffix = ") < uint64(len(" <> slVar <> "))"
      idxVar <- String.stripPrefix (Pattern "uint64(") checkPart >>= String.stripSuffix (Pattern expectedSuffix)
      if not (isSimpleIdent idxVar) then Nothing else pure unit
      Just { slVar, sliceFn, arrVar, idxVar }
    _ -> Nothing

isSimpleIdent :: String -> Boolean
isSimpleIdent s =
  s /= ""
    && not (String.contains (Pattern " ") s)
    && not (String.contains (Pattern ".") s)
    && not (String.contains (Pattern "(") s)
    && not (String.contains (Pattern ")") s)
    && not (String.contains (Pattern "[") s)
    && not (String.contains (Pattern "]") s)
    && not (String.contains (Pattern "*") s)

-- ---- Resize-freedom analysis ----

resizeFreeRuntimeMethods :: Set String
resizeFreeRuntimeMethods = Set.fromFoldable
  [ "STArrayInts", "STArrayInt32s", "STArrayFloats", "STArrayBools", "STArrayVals", "STArrayTyped"
  , "STArrayPeekIntMaybeSlow", "STArrayPeekFloatMaybeSlow", "STArrayPeekBoolMaybeSlow", "STArrayPeekValueMaybeSlow", "STArrayPeekTypedMaybeSlow"
  , "STArrayPokeIntSlow", "STArrayPokeFloatSlow", "STArrayPokeBoolSlow", "STArrayPokeValueSlow", "STArrayPokeTypedSlow"
  , "STArrayLength"
  , "IntAdd", "IntSub", "IntMul", "IntMulSlow", "IntDiv", "IntMod", "IntModPos64", "IntNeg", "IntNegate", "IntAbs"
  , "IntShl", "IntShr", "IntZshr", "IntAnd", "IntOr", "IntXor", "IntBitAnd", "IntBitOr", "IntBitXor", "IntComplement", "IntBitNot"
  , "FloatAdd", "FloatSub", "FloatMul", "FloatDiv", "FloatMod", "FloatNegate", "FloatAbs"
  , "IntEq", "IntLt", "IntGt", "IntLe", "IntGe", "FloatEq", "FloatLt", "FloatGt", "FloatLe", "FloatGe"
  , "BoolAnd", "BoolOr", "BoolNot"
  , "Int", "Float", "Bool", "Str", "Box", "Unbox", "Fail", "CoerceToStruct"
  , "RecordGet", "RecordUpdate1", "RecordUpdate2"
  , "AllInt32", "AllInt21", "AxpyFloat64", "SumInt64Wrap32", "AddConstInt64Wrap32InPlace", "AddConstInt32InPlace", "ArgMinDistSq2DFloat64"
  ]

resizeFreeBuiltins :: Set String
resizeFreeBuiltins = Set.fromFoldable
  [ "len", "cap", "min", "max", "panic", "int", "int32", "int64", "uint32", "uint64", "float64", "byte", "rune" ]

bodyIsResizeFree :: Set String -> GoExpr -> Boolean
bodyIsResizeFree rfFns e = loopIsResizeFree rfFns [ e ]

loopIsResizeFree :: Set String -> Array GoExpr -> Boolean
loopIsResizeFree rfFns = Array.all go
  where
  go = case _ of
    GoBlock ss -> Array.all go ss
    GoIfElse c y n -> go c && Array.all go y && Array.all go n
    GoFor _ ss -> Array.all go ss
    GoForRange h ss -> not (rawHasRiskyCall h) && Array.all go ss
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    GoCall (GoFuncBlock _ ss _) args -> Array.all go args && Array.all go ss
    GoCall (GoFuncLit _ ss ret _) args -> Array.all go args && Array.all go ss && go ret
    GoCall callee args -> isSafeCallee callee && Array.all go args
    GoTypeApply f _ -> go f
    GoSelector e _ -> go e
    GoConstructor _ _ _ args -> Array.all go args
    GoConstructorDict _ args -> Array.all go args
    GoConstructorAccess e _ _ _ _ -> go e
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoStructValue _ _ args -> Array.all go args
    GoRecordDict _ ps -> Array.all (go <<< snd) ps
    GoRecordUpdateNative _ o ps -> go o && Array.all (go <<< snd) ps
    GoRecordUpdateDict o ps -> go o && Array.all (go <<< snd) ps
    GoRecordUpdateStatic o _ u1 u2 -> go o && Array.all (go <<< snd) u1 && Array.all (go <<< snd) u2
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoBinOp _ l r -> go l && go r
    GoPrefixOp _ e -> go e
    GoTypeAssertion e _ -> go e
    GoIndex e i -> go e && go i
    GoIIFE _ b body -> go b && go body
    GoBranch bs d -> Array.all (\(Tuple c v) -> go c && go v) bs && go d
    -- Non-immediately-called closures inside slow fallback args (e.g. BoxRec/UnboxRec) are safe if body is resize-free
    GoFuncBlock _ ss _ -> Array.all go ss
    GoFuncLit _ ss ret _ -> Array.all go ss && go ret
    GoLetRec _ _ -> false
    GoRaw { text } -> not (rawHasRiskyCall text)
    _ -> true

  isSafeCallee = case _ of
    GoVar v -> Set.member v resizeFreeBuiltins
    GoSelector (GoVar "gopurs_runtime") m -> Set.member m resizeFreeRuntimeMethods
    GoSelector (GoVar "math") _ -> true
    GoTypeApply (GoSelector (GoVar "gopurs_runtime") m) _ -> Set.member m resizeFreeRuntimeMethods
    GoRef (SymbolReference sym) ->
      Set.member sym.name rfFns
        || String.stripPrefix (Pattern "Get_") sym.name /= Nothing
        || String.stripPrefix (Pattern "UnboxRec_") sym.name /= Nothing
        || String.stripPrefix (Pattern "BoxRec_") sym.name /= Nothing
        || String.stripPrefix (Pattern "Call_Data_Ord_min") sym.name /= Nothing
        || String.stripPrefix (Pattern "Call_Data_Ord_max") sym.name /= Nothing
    _ -> false

rawHasRiskyCall :: String -> Boolean
rawHasRiskyCall text =
  String.contains (Pattern "STArrayPush") text
    || String.contains (Pattern "STArrayPop") text
    || String.contains (Pattern "STArraySplice") text
    || String.contains (Pattern "STArrayModify") text
    || String.contains (Pattern "STArrayShift") text
    || String.contains (Pattern "STArrayUnshift") text
    || String.contains (Pattern "STArrayFreeze") text
    || String.contains (Pattern "Apply") text
    || String.contains (Pattern "Call_") text
    || String.contains (Pattern "Exec_") text

-- ---- Alias & invariance analysis ----

tryHoistFor :: Set String -> Set String -> String -> Array GoExpr -> Maybe (Array GoExpr)
tryHoistFor rfFns ksFns label bodyStmts
  | not (SlabLoops.hasContinue label bodyStmts) = Nothing
  | not (loopIsResizeFree rfFns bodyStmts) = Nothing
  | otherwise =
      let
        info = collectLoopInfo bodyStmts
        resolveRoot v = goResolve 0 v
          where
          goResolve depth cur
            | depth > 8 || Map.member cur info.mutates = cur
            | otherwise = case Map.lookup cur info.aliases of
                Just (Just parent) | parent /= cur -> goResolve (depth + 1) parent
                _ -> cur

        isInvariantRoot r =
          not (Set.member r info.declared)
            && Array.all (\rhs -> case rhs of
                GoVar x -> resolveRoot x == r
                _ -> false) (fromMaybe [] (Map.lookup r info.mutates))

        sites = collectSliceSites bodyStmts
        -- Collect unique (root, sliceFn) pairs in encounter order
        pairs = foldl
          (\acc site ->
            let root = resolveRoot site.arrVar
                key = Tuple root site.sliceFn
            in if isInvariantRoot root && not (Array.elem key acc) then
                 Array.snoc acc key
               else acc)
          []
          sites
      in
        if Array.null pairs then
          trySpecializeNativeCountedFor rfFns ksFns label info resolveRoot isInvariantRoot bodyStmts
        else
          let
            hoistMap :: Map (Tuple String String) String
            hoistMap = Map.fromFoldable $ Array.mapWithIndex
              (\i pair -> Tuple pair ("__st_sl_" <> label <> "_" <> show i))
              pairs
            decls = Array.mapWithIndex
              (\i (Tuple root sliceFn) ->
                let v = "__st_sl_" <> label <> "_" <> show i
                in [ rawGo (v <> " := " <> sliceFn <> "(" <> root <> ")")
                   , rawGo ("_ = " <> v)
                   ])
              pairs
            rewrittenBody = map (rewriteSliceChecks resolveRoot hoistMap) bodyStmts
            hoistedVars = Set.fromFoldable (Map.values hoistMap)
            inPlaceBody = optimizeInPlaceRecordSTArray resolveRoot hoistedVars rewrittenBody
            -- Also recurse into any inner loops inside the rewritten body
            finalBody = Array.concatMap (rewriteStmtInBlock rfFns ksFns) inPlaceBody
            slowLoop = GoFor label finalBody
            loopStmts = specializeNonEmptyFastLoop rfFns ksFns (Just label) info resolveRoot isInvariantRoot pairs hoistMap (GoFor label) rewrittenBody slowLoop
          in
            Just (Array.concat decls <> loopStmts)

trySpecializeNativeCountedFor
  :: Set String
  -> Set String
  -> String
  -> LoopInfo
  -> (String -> String)
  -> (String -> Boolean)
  -> Array GoExpr
  -> Maybe (Array GoExpr)
trySpecializeNativeCountedFor rfFns ksFns label info resolveRoot isInvariantRoot bodyStmts =
  let
    finalBody = Array.concatMap (rewriteStmtInBlock rfFns ksFns) bodyStmts
    counted = optimizeCountedFastLoop label info resolveRoot isInvariantRoot Map.empty Set.empty finalBody
  in
    if Array.null counted.preLoopStmts || Array.null counted.extraGuards then Nothing
    else
      let
        slowLoop = GoFor label finalBody
        fastLoop0 = GoFor label counted.optBody
        definedLabels = collectDefinedLabels fastLoop0
        suffix = pickFreshLabelSuffix definedLabels 0
      in
        case renameDefinedLabels definedLabels suffix fastLoop0 of
          Nothing -> Nothing
          Just fastLoop ->
            let
              guardCond = rawGo (String.joinWith " && " counted.extraGuards)
            in
              Just (counted.beforeGuard <> [ GoIfElse guardCond (counted.preLoopStmts <> [ fastLoop ]) [ slowLoop ] ])

extractForRangeHeaderVars :: String -> Maybe (Set String)
extractForRangeHeaderVars hdr =
  let
    trimmed = String.trim hdr
    clauses = map String.trim (String.split (Pattern ";") trimmed)
    parseDeclLhs clause = case String.split (Pattern ":=") clause of
      [ lhs, _ ] ->
        let vars = Array.filter (\v -> v /= "_" && isSimpleIdent v) (map String.trim (String.split (Pattern ",") lhs))
        in Just (Set.fromFoldable vars)
      _ -> Nothing
  in case clauses of
    [ rangeClause ] | String.contains (Pattern " range ") rangeClause -> parseDeclLhs rangeClause
    [ initClause, _, postClause ] -> do
      declVars <- parseDeclLhs initClause
      -- Only allow simple post-clause mutation of the declared loop index (e.g. `i++` or `i--`).
      let postTarget =
            case String.stripSuffix (Pattern "++") postClause of
              Just v -> Just (String.trim v)
              Nothing -> map String.trim (String.stripSuffix (Pattern "--") postClause)
      case postTarget of
        Just v | Set.member v declVars -> Just declVars
        _ -> Nothing
    _ -> Nothing

tryHoistForRange :: Set String -> Set String -> String -> Array GoExpr -> Maybe (Array GoExpr)
tryHoistForRange rfFns ksFns hdr bodyStmts
  | rawHasRiskyCall hdr = Nothing
  | not (loopIsResizeFree rfFns bodyStmts) = Nothing
  | otherwise = do
      hdrVars <- extractForRangeHeaderVars hdr
      let
        info0 = collectLoopInfo bodyStmts
        info = info0 { declared = Set.union hdrVars info0.declared }
        resolveRoot v = goResolve 0 v
          where
          goResolve depth cur
            | depth > 8 || Map.member cur info.mutates = cur
            | otherwise = case Map.lookup cur info.aliases of
                Just (Just parent) | parent /= cur -> goResolve (depth + 1) parent
                _ -> cur

        isInvariantRoot r =
          not (Set.member r info.declared)
            && Array.all (\rhs -> case rhs of
                GoVar x -> resolveRoot x == r
                _ -> false) (fromMaybe [] (Map.lookup r info.mutates))

        sites = collectSliceSites bodyStmts
        entries = foldl
          (\acc site ->
            let root = resolveRoot site.arrVar
                key = Tuple root site.sliceFn
            in if isInvariantRoot root && not (Array.any (\e -> e.key == key) acc) then
                 Array.snoc acc { key, varName: "__st_h_" <> site.slVar }
               else acc)
          []
          sites
      if Array.null entries then Nothing
      else
        let
          hoistMap :: Map (Tuple String String) String
          hoistMap = Map.fromFoldable (map (\e -> Tuple e.key e.varName) entries)
          decls = map
            (\e ->
              let Tuple root sliceFn = e.key
              in [ rawGo (e.varName <> " := " <> sliceFn <> "(" <> root <> ")")
                 , rawGo ("_ = " <> e.varName)
                 ])
            entries
          rewrittenBody = map (rewriteSliceChecks resolveRoot hoistMap) bodyStmts
          hoistedVars = Set.fromFoldable (Map.values hoistMap)
          inPlaceBody = optimizeInPlaceRecordSTArray resolveRoot hoistedVars rewrittenBody
          finalBody = Array.concatMap (rewriteStmtInBlock rfFns ksFns) inPlaceBody
          slowLoop = GoForRange hdr finalBody
          pairs = map _.key entries
          loopStmts = specializeNonEmptyFastLoop rfFns ksFns Nothing info resolveRoot isInvariantRoot pairs hoistMap (GoForRange hdr) rewrittenBody slowLoop
        in
          Just (Array.concat decls <> loopStmts)

type LoopInfo =
  { declared :: Set String
  , aliases :: Map String (Maybe String)
  , mutates :: Map String (Array GoExpr)
  }

collectLoopInfo :: Array GoExpr -> LoopInfo
collectLoopInfo = foldl go { declared: Set.empty, aliases: Map.empty, mutates: Map.empty }
  where
  recordAlias lhs mbSrc acc =
    let
      aliases' = case Map.lookup lhs acc.aliases of
        Nothing -> Map.insert lhs mbSrc acc.aliases
        Just existing -> if existing == mbSrc then acc.aliases else Map.insert lhs Nothing acc.aliases
    in acc { declared = Set.insert lhs acc.declared, aliases = aliases' }

  recordMut lhs rhs acc =
    acc { mutates = Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) rhs)) lhs acc.mutates }

  goMany acc xs = foldl go acc xs

  go acc = case _ of
    GoAssign lhs rhs ->
      let
        acc1 = case rhs of
          GoVar src -> recordAlias lhs (Just src) acc
          _ -> recordAlias lhs Nothing acc
      in go acc1 rhs
    GoMutate lhs rhs ->
      case String.stripPrefix (Pattern "var ") lhs of
        Just rest ->
          case Array.index (String.split (Pattern " ") (String.trim rest)) 0 of
            Just name | isSimpleIdent name ->
              let
                acc1 = case rhs of
                  GoVar src -> recordAlias name (Just src) acc
                  _ -> recordAlias name Nothing acc
              in go acc1 rhs
            _ -> go acc rhs
        Nothing ->
          let acc1 = if lhs /= "_" && isSimpleIdent lhs then recordMut lhs rhs acc else acc
          in go acc1 rhs
    GoBlock ss -> goMany acc ss
    GoIfElse c y n -> goMany (goMany (go acc c) y) n
    GoFor _ ss -> goMany acc ss
    GoForRange _ ss -> goMany acc ss
    GoReturn e -> go acc e
    GoCall fn args -> goMany (go acc fn) args
    GoFuncBlock _ ss _ -> goMany acc ss
    GoFuncLit _ ss ret _ -> go (goMany acc ss) ret
    GoRaw { text } -> collectRawInfo (String.trim text) acc
    _ -> acc

  collectRawInfo t acc =
    case String.stripPrefix (Pattern "var ") t of
      Just rest ->
        case String.split (Pattern " = ") rest of
          [ lhsPart, rhsPart ] ->
            case Array.index (String.split (Pattern " ") (String.trim lhsPart)) 0 of
              Just name | isSimpleIdent name ->
                let rhsTrim = String.trim rhsPart
                in recordAlias name (if isSimpleIdent rhsTrim then Just rhsTrim else Nothing) acc
              _ -> acc
          _ ->
            case Array.index (String.split (Pattern " ") (String.trim rest)) 0 of
              Just name | isSimpleIdent name -> recordAlias name Nothing acc
              _ -> acc
      Nothing ->
        case String.split (Pattern " := ") t of
          [ lhsPart, rhsPart ] ->
            let
              lhsTrim = String.trim lhsPart
              rhsTrim = String.trim rhsPart
            in
              if isSimpleIdent lhsTrim then
                recordAlias lhsTrim (if isSimpleIdent rhsTrim then Just rhsTrim else Nothing) acc
              else
                foldl (\a v -> if isSimpleIdent v then recordAlias v Nothing a else a) acc
                  (map String.trim (String.split (Pattern ",") lhsTrim))
          _ ->
            case String.split (Pattern " = ") t of
              [ lhsPart, rhsPart ] ->
                let lhsTrim = String.trim lhsPart
                in if lhsTrim /= "_" && isSimpleIdent lhsTrim then
                     recordMut lhsTrim (rawGo (String.trim rhsPart)) acc
                   else acc
              _ -> acc

collectSliceSites :: Array GoExpr -> Array SliceSite
collectSliceSites = Array.concatMap go
  where
  go = case _ of
    GoIfElse (GoRaw { text }) yes no ->
      let here = case matchSliceCond text of
            Just site -> [ site ]
            Nothing -> []
      in here <> Array.concatMap go yes <> Array.concatMap go no
    GoIfElse _ yes no -> Array.concatMap go yes <> Array.concatMap go no
    GoBlock ss -> Array.concatMap go ss
    GoFor _ ss -> Array.concatMap go ss
    GoForRange _ ss -> Array.concatMap go ss
    GoFuncBlock _ ss _ -> Array.concatMap go ss
    GoFuncLit _ ss _ _ -> Array.concatMap go ss
    _ -> []

rewriteSliceChecks :: (String -> String) -> Map (Tuple String String) String -> GoExpr -> GoExpr
rewriteSliceChecks resolveRoot hoistMap = go
  where
  go = case _ of
    GoIfElse cond@(GoRaw { text }) yes no ->
      case matchSliceCond text of
        Just site ->
          let key = Tuple (resolveRoot site.arrVar) site.sliceFn
          in case Map.lookup key hoistMap of
            Just hVar ->
              let
                newCond = rawGo ("uint64(" <> site.idxVar <> ") < uint64(len(" <> hVar <> "))")
                yes' = map (replaceSliceVar site.slVar hVar <<< go) yes
                no' = map go no
              in GoIfElse newCond yes' no'
            Nothing -> GoIfElse cond (map go yes) (map go no)
        Nothing -> GoIfElse cond (map go yes) (map go no)
    GoIfElse c y n -> GoIfElse c (map go y) (map go n)
    GoBlock ss -> GoBlock (map go ss)
    GoFor lbl ss -> GoFor lbl (map go ss)
    GoForRange hdr ss -> GoForRange hdr (map go ss)
    GoFuncBlock ps ss rt -> GoFuncBlock ps (map go ss) rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps (map go ss) ret rt
    other -> other

  replaceSliceVar oldVar newVar = rep
    where
    pat = Pattern oldVar
    repl = Replacement newVar
    rep = case _ of
      GoVar v | v == oldVar -> GoVar newVar
      GoRaw r -> GoRaw (r { text = String.replaceAll pat repl r.text })
      GoMutate lhs rhs -> GoMutate (String.replaceAll pat repl lhs) (rep rhs)
      GoAssign lhs rhs -> GoAssign lhs (rep rhs)
      GoIndex e i -> GoIndex (rep e) (rep i)
      GoCall fn args -> GoCall (rep fn) (map rep args)
      GoBlock ss -> GoBlock (map rep ss)
      GoIfElse c y n -> GoIfElse (rep c) (map rep y) (map rep n)
      GoReturn e -> GoReturn (rep e)
      other -> other

-- ---- Pass 5B-R1: In-place loop-variable closed-record update ----
-- Eliminates full-struct copy & store-to-load forwarding stalls on tail-recursive
-- loops carrying a closed-record accumulator (especially structs with >4 fields).

optimizeLoopRecordUpdates :: String -> Array GoExpr -> Array GoExpr
optimizeLoopRecordUpdates label stmts
  | not (SlabLoops.hasContinue label stmts) = stmts
  | otherwise = foldl (tryInPlaceLoopRecord label) stmts (findLoopRecordHeaders stmts)

findLoopRecordHeaders :: Array GoExpr -> Array { iterVar :: String, loopVar :: String }
findLoopRecordHeaders = Array.mapMaybe matchHeader
  where
  matchHeader = case _ of
    GoRaw { text } -> do
      rest <- String.stripPrefix (Pattern "var ") (String.trim text)
      spIdx <- String.indexOf (Pattern " ") rest
      let iterVar = String.take spIdx rest
      let afterName = String.trim (String.drop (spIdx + 1) rest)
      if not (isSimpleIdent iterVar) || String.stripPrefix (Pattern "struct{") afterName == Nothing then Nothing
      else do
        let eqSuffix = " = " <> iterVar <> "_loop"
        if String.stripSuffix (Pattern eqSuffix) afterName == Nothing then Nothing
        else Just { iterVar, loopVar: iterVar <> "_loop" }
    _ -> Nothing

tryInPlaceLoopRecord :: String -> Array GoExpr -> { iterVar :: String, loopVar :: String } -> Array GoExpr
tryInPlaceLoopRecord label stmts { iterVar, loopVar } =
  let
    isHeaderDecl = case _ of
      GoRaw { text } ->
        let t = String.trim text
        in String.stripPrefix (Pattern ("var " <> iterVar <> " struct{")) t /= Nothing
             && String.stripSuffix (Pattern (" = " <> loopVar)) t /= Nothing
      _ -> false
    isDiscardIter = case _ of
      GoRaw { text } -> String.trim text == ("_ = " <> iterVar)
      _ -> false
    bodyOnly = Array.filter (\s -> not (isHeaderDecl s) && not (isDiscardIter s)) stmts
    checkState = checkLoopRecStmts label iterVar loopVar bodyOnly
  in
    if checkState.ok && checkState.hasRecordUpdate then
      rewriteLoopRecStmts iterVar loopVar bodyOnly
    else stmts

checkLoopRecStmts :: String -> String -> String -> Array GoExpr -> { ok :: Boolean, hasRecordUpdate :: Boolean }
checkLoopRecStmts label iterVar loopVar = goSeq
  where
  goSeq ss = goIdx 0 { ok: true, hasRecordUpdate: false }
    where
    goIdx idx acc
      | not acc.ok = acc
      | otherwise = case Array.index ss idx of
          Nothing -> acc
          Just (GoMutate lhs rhs) | lhs == loopVar ->
            -- Must be followed only by non-conflicting tail mutates before GoContinue label
            -- (any dead statements after GoContinue are unreachable).
            let
              rest = Array.drop (idx + 1) ss
              validTail = case Array.findIndex (\s -> s == GoContinue label) rest of
                Just contIdx ->
                  Array.all (\s -> case s of
                    GoMutate oLhs oRhs -> oLhs /= loopVar && oLhs /= iterVar && not (mentionsVar iterVar oRhs) && not (mentionsVar loopVar oRhs)
                    _ -> false) (Array.take contIdx rest)
                Nothing -> false
              validRhs = case rhs of
                GoVar v | v == iterVar -> Just false
                GoRecordUpdateNative _ (GoVar v) updates | v == iterVar && not (Array.null updates) ->
                  if Array.all (\u -> exprSafeForInPlace iterVar loopVar (snd u)) updates then Just true else Nothing
                _ -> Nothing
            in case validRhs of
              Just isUpd | validTail -> { ok: true, hasRecordUpdate: acc.hasRecordUpdate || isUpd }
              _ -> { ok: false, hasRecordUpdate: false }
          Just stmt ->
            let r = checkStmt stmt
            in goIdx (idx + 1) { ok: acc.ok && r.ok, hasRecordUpdate: acc.hasRecordUpdate || r.hasRecordUpdate }

  checkStmt = case _ of
    GoBlock ss -> goSeq ss
    GoIfElse c y n ->
      if not (exprSafeForInPlace iterVar loopVar c) then { ok: false, hasRecordUpdate: false }
      else
        let ry = goSeq y
            rn = goSeq n
        in { ok: ry.ok && rn.ok, hasRecordUpdate: ry.hasRecordUpdate || rn.hasRecordUpdate }
    GoFor _ ss -> goSeq ss
    GoForRange h ss ->
      if rawMentionsWord iterVar h || rawMentionsWord loopVar h then { ok: false, hasRecordUpdate: false }
      else goSeq ss
    GoMutate lhs rhs ->
      if lhs == iterVar || lhs == loopVar || rawMentionsWord iterVar lhs || rawMentionsWord loopVar lhs
        || not (exprSafeForInPlace iterVar loopVar rhs)
      then { ok: false, hasRecordUpdate: false }
      else { ok: true, hasRecordUpdate: false }
    GoAssign lhs rhs ->
      if lhs == iterVar || lhs == loopVar || not (exprSafeForInPlace iterVar loopVar rhs)
      then { ok: false, hasRecordUpdate: false }
      else { ok: true, hasRecordUpdate: false }
    GoReturn e -> { ok: exprSafeForInPlace iterVar loopVar e, hasRecordUpdate: false }
    GoContinue _ -> { ok: true, hasRecordUpdate: false }
    GoRaw { text } -> { ok: not (rawMentionsWord iterVar text) && not (rawMentionsWord loopVar text), hasRecordUpdate: false }
    other -> { ok: exprSafeForInPlace iterVar loopVar other, hasRecordUpdate: false }

exprSafeForInPlace :: String -> String -> GoExpr -> Boolean
exprSafeForInPlace iterVar loopVar = go
  where
  go = case _ of
    GoVar v -> v /= loopVar
    GoRaw { text } -> not (rawMentionsWord iterVar text) && not (rawMentionsWord loopVar text)
    GoFuncBlock _ ss _ -> not (Array.any (mentionsVar iterVar) ss) && not (Array.any (mentionsVar loopVar) ss)
    GoFuncLit _ ss ret _ -> not (Array.any (mentionsVar iterVar) ss) && not (mentionsVar iterVar ret) && not (Array.any (mentionsVar loopVar) ss) && not (mentionsVar loopVar ret)
    GoLetRec _ _ -> false
    GoCall (GoFuncLit _ ss ret _) args -> Array.all go args && Array.all go ss && go ret
    GoCall (GoFuncBlock _ ss _) args -> Array.all go args && Array.all go ss
    GoCall fn args -> go fn && Array.all go args
    GoTypeApply f _ -> go f
    GoSelector e _ -> go e
    GoReturn e -> go e
    GoAssign lhs e -> lhs /= iterVar && lhs /= loopVar && go e
    GoMutate lhs e -> lhs /= iterVar && lhs /= loopVar && not (rawMentionsWord iterVar lhs) && not (rawMentionsWord loopVar lhs) && go e
    GoBlock ss -> Array.all go ss
    GoIfElse c y n -> go c && Array.all go y && Array.all go n
    GoFor _ ss -> Array.all go ss
    GoForRange h ss -> not (rawMentionsWord iterVar h) && not (rawMentionsWord loopVar h) && Array.all go ss
    GoConstructor _ _ _ args -> Array.all go args
    GoConstructorDict _ args -> Array.all go args
    GoConstructorAccess e _ _ _ _ -> go e
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoStructValue _ _ args -> Array.all go args
    GoRecordDict _ ps -> Array.all (go <<< snd) ps
    GoRecordUpdateNative _ o ps -> go o && Array.all (go <<< snd) ps
    GoRecordUpdateDict o ps -> go o && Array.all (go <<< snd) ps
    GoRecordUpdateStatic o _ u1 u2 -> go o && Array.all (go <<< snd) u1 && Array.all (go <<< snd) u2
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoBinOp _ l r -> go l && go r
    GoPrefixOp _ e -> go e
    GoTypeAssertion e _ -> go e
    GoIndex e i -> go e && go i
    GoIIFE k b body -> k /= iterVar && k /= loopVar && go b && go body
    GoBranch bs d -> Array.all (\(Tuple c v) -> go c && go v) bs && go d
    _ -> true

mentionsVar :: String -> GoExpr -> Boolean
mentionsVar target = go
  where
  go = case _ of
    GoVar v -> v == target
    GoRaw { text } -> rawMentionsWord target text
    GoBlock ss -> Array.any go ss
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoFor _ ss -> Array.any go ss
    GoForRange h ss -> rawMentionsWord target h || Array.any go ss
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoMutate lhs e -> rawMentionsWord target lhs || go e
    GoCall fn args -> go fn || Array.any go args
    GoTypeApply f _ -> go f
    GoSelector e _ -> go e
    GoFuncBlock _ ss _ -> Array.any go ss
    GoFuncLit _ ss ret _ -> Array.any go ss || go ret
    GoConstructor _ _ _ args -> Array.any go args
    GoConstructorDict _ args -> Array.any go args
    GoConstructorAccess e _ _ _ _ -> go e
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoStructValue _ _ args -> Array.any go args
    GoRecordDict _ ps -> Array.any (go <<< snd) ps
    GoRecordUpdateNative _ o ps -> go o || Array.any (go <<< snd) ps
    GoRecordUpdateDict o ps -> go o || Array.any (go <<< snd) ps
    GoRecordUpdateStatic o _ u1 u2 -> go o || Array.any (go <<< snd) u1 || Array.any (go <<< snd) u2
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ e -> go e
    GoTypeAssertion e _ -> go e
    GoIndex e i -> go e || go i
    GoIIFE _ b body -> go b || go body
    GoLetRec bs body -> Array.any (go <<< snd) bs || go body
    GoBranch bs d -> Array.any (\(Tuple c v) -> go c || go v) bs || go d
    _ -> false

rawMentionsWord :: String -> String -> Boolean
rawMentionsWord word text =
  let
    wLen = String.length word
    isIdentChar ch =
      (ch >= "a" && ch <= "z")
        || (ch >= "A" && ch <= "Z")
        || (ch >= "0" && ch <= "9")
        || ch == "_"
    searchFrom s = case String.indexOf (Pattern word) s of
      Nothing -> false
      Just idx ->
        let
          prevOk = idx == 0 || not (isIdentChar (String.take 1 (String.drop (idx - 1) s)))
          afterStr = String.drop (idx + wLen) s
          nextOk = afterStr == "" || not (isIdentChar (String.take 1 afterStr))
        in
          if prevOk && nextOk then true
          else searchFrom (String.drop (idx + 1) s)
  in
    if word == "" then false else searchFrom text

rewriteLoopRecStmts :: String -> String -> Array GoExpr -> Array GoExpr
rewriteLoopRecStmts iterVar loopVar = Array.concatMap goStmt
  where
  ren = renameGoVar iterVar loopVar
  goStmt = case _ of
    GoMutate lhs (GoVar v) | lhs == loopVar && v == iterVar -> []
    GoMutate lhs (GoRecordUpdateNative _ (GoVar v) updates) | lhs == loopVar && v == iterVar ->
      case updates of
        [ Tuple f e ] -> [ GoMutate (loopVar <> "." <> recordFieldName f) (ren e) ]
        _ ->
          let
            evals = Array.mapWithIndex (\i (Tuple _ e) -> GoAssign ("__ru_" <> show i) (ren e)) updates
            writes = Array.mapWithIndex (\i (Tuple f _) -> GoMutate (loopVar <> "." <> recordFieldName f) (GoVar ("__ru_" <> show i))) updates
          in [ GoBlock (evals <> writes) ]
    GoBlock ss -> [ GoBlock (Array.concatMap goStmt ss) ]
    GoIfElse c y n -> [ GoIfElse (ren c) (Array.concatMap goStmt y) (Array.concatMap goStmt n) ]
    GoFor l ss -> [ GoFor l (Array.concatMap goStmt ss) ]
    GoForRange h ss -> [ GoForRange h (Array.concatMap goStmt ss) ]
    other -> [ ren other ]

renameGoVar :: String -> String -> GoExpr -> GoExpr
renameGoVar oldVar newVar = go
  where
  go = case _ of
    GoVar v | v == oldVar -> GoVar newVar
    GoBlock ss -> GoBlock (map go ss)
    GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
    GoFor l ss -> GoFor l (map go ss)
    GoForRange h ss -> GoForRange h (map go ss)
    GoReturn e -> GoReturn (go e)
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    GoCall fn args -> GoCall (go fn) (map go args)
    GoTypeApply f tys -> GoTypeApply (go f) tys
    GoSelector e f -> GoSelector (go e) f
    GoFuncBlock ps ss rt -> GoFuncBlock ps (map go ss) rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps (map go ss) (go ret) rt
    GoConstructor t s tys args -> GoConstructor t s tys (map go args)
    GoConstructorDict t args -> GoConstructorDict t (map go args)
    GoConstructorAccess o s tys i b -> GoConstructorAccess (go o) s tys i b
    GoBoxStructPointer h e -> GoBoxStructPointer h (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    GoRecordDict ty ps -> GoRecordDict ty (map (map go) ps)
    GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (go o) (map (map go) ps)
    GoRecordUpdateDict o ps -> GoRecordUpdateDict (go o) (map (map go) ps)
    GoRecordUpdateStatic o sz u1 u2 -> GoRecordUpdateStatic (go o) sz (map (map go) u1) (map (map go) u2)
    GoRecordAccess o f -> GoRecordAccess (go o) f
    GoStructAccess o f -> GoStructAccess (go o) f
    GoRecordFieldAccess o f -> GoRecordFieldAccess (go o) f
    GoRecordAccessStatic o sz i -> GoRecordAccessStatic (go o) sz i
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoIndex e i -> GoIndex (go e) (go i)
    GoIIFE k b body -> GoIIFE k (go b) (go body)
    GoLetRec bs body -> GoLetRec (map (map go) bs) (go body)
    GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (go c) (go v)) bs) (go d)
    other -> other

-- ---- Pass 5B-R2: In-place typed-record STArray peek + field update + poke ----
-- Turns `rec := hVar[idx]; ...; hVar[idx] = rec { f = e }` on hoisted typed
-- slices into pointer peek (`&hVar[idx]`) + direct field writes (`hVar[idx].f = e`),
-- eliminating full-struct copies and store-to-load forwarding stalls.

optimizeInPlaceRecordSTArray :: (String -> String) -> Set String -> Array GoExpr -> Array GoExpr
optimizeInPlaceRecordSTArray resolveRoot hoistedVars = goBlock
  where
  goBlock stmts = goAt 0 (map recurseStmt stmts)
    where
    recurseStmt = case _ of
      GoBlock ss -> GoBlock (goBlock ss)
      GoIfElse c y n -> GoIfElse c (goBlock y) (goBlock n)
      GoFor l ss -> GoFor l (goBlock ss)
      GoForRange h ss -> GoForRange h (goBlock ss)
      other -> other

    goAt idx ss = case Array.index ss idx of
      Nothing -> ss
      Just _ -> case tryFuseAt idx ss of
        Just ss' -> goAt (idx + 1) ss'
        Nothing -> goAt (idx + 1) ss

    tryFuseAt idx ss = do
      -- Match:
      --   ss[idx]   = var <pkVal> struct{...}
      --   ss[idx+1] = if uint64(<pkIdx>) < uint64(len(<hVar>)) { <pkVal> = <hVar>[<pkIdx>] } else { <slowPeek> }
      --   ss[idx+2] = <recVar> := <pkVal>
      Tuple pkVal structTy <- case Array.index ss idx of
        Just (GoRaw { text }) -> do
          rest <- String.stripPrefix (Pattern "var ") (String.trim text)
          sp <- String.indexOf (Pattern " ") rest
          let v = String.take sp rest
          let ty = String.trim (String.drop (sp + 1) rest)
          if isSimpleIdent v && String.stripPrefix (Pattern "struct{") ty /= Nothing then Just (Tuple v ty) else Nothing
        _ -> Nothing
      { pkIdx, hVar, slowPeek } <- case Array.index ss (idx + 1) of
        Just (GoIfElse (GoRaw { text: cond }) [ GoMutate mLhs (GoRaw { text: mRhs }) ] slowBr)
          | mLhs == pkVal -> do
              Tuple pIdx hV <- matchHoistedBounds cond
              if Set.member hV hoistedVars && String.trim mRhs == (hV <> "[" <> pIdx <> "]") then
                Just { pkIdx: pIdx, hVar: hV, slowPeek: slowBr }
              else Nothing
        _ -> Nothing
      recVar <- case Array.index ss (idx + 2) of
        Just (GoAssign rV (GoVar pV)) | pV == pkVal -> Just rV
        _ -> Nothing
      let afterPeek = Array.drop (idx + 3) ss
      if Array.any (mentionsVar pkVal) afterPeek then Nothing else pure unit
      -- Scan forward for matching poke of `recVar { updates }` into `hVar[poIdx]`
      let pkRoot = resolveRoot pkIdx
      found <- findMatchingPoke hVar pkRoot recVar afterPeek
      let beforePoke = Array.take found.updIdx afterPeek
      let betweenUpdAndIf = Array.slice (found.updIdx + 1) found.ifIdx afterPeek
      let afterPoke = Array.drop (found.ifIdx + 1) afterPeek
      if Array.any (mentionsVar found.poVal) afterPoke then Nothing else pure unit
      -- Verify recVar is only ever accessed via field projections (no bare escapes/closures)
      -- and afterPoke never reads any field mutated by `found.updates`.
      let mutatedFields = Set.fromFoldable (map (recordFieldName <<< fst) found.updates)
      if not (Array.all (onlyFieldReadsOf recVar Set.empty) beforePoke)
        || not (Array.all (\u -> onlyFieldReadsOf recVar Set.empty (snd u)) found.updates)
        || not (Array.all (onlyFieldReadsOf recVar mutatedFields) afterPoke)
      then Nothing
      else
        let
          ptrVar = "__stPtr_" <> pkVal
          fbVar = "__stFb_" <> pkVal
          slowPeek' = map (renameSlowVar pkVal fbVar) slowPeek
          newPeekStmts =
            [ rawGo ("var " <> ptrVar <> " *" <> structTy)
            , GoIfElse (rawGo ("uint64(" <> pkIdx <> ") < uint64(len(" <> hVar <> "))"))
                [ GoMutate ptrVar (rawGo ("&" <> hVar <> "[" <> pkIdx <> "]")) ]
                ([ rawGo ("var " <> fbVar <> " " <> structTy) ] <> slowPeek' <> [ GoMutate ptrVar (rawGo ("&" <> fbVar)) ])
            ]
          renRec = renameGoVar recVar ptrVar
          stripDiscard v = Array.filter (\s -> case s of
            GoRaw { text } -> String.trim text /= ("_ = " <> v)
            _ -> true)
          beforePoke' = map renRec (stripDiscard recVar beforePoke)
          between' = stripDiscard found.poVal betweenUpdAndIf
          afterPoke' = map renRec (stripDiscard recVar afterPoke)
          updPrefix = "__stU_" <> found.poVal <> "_"
          evalTemps = Array.mapWithIndex
            (\i (Tuple _ e) -> GoAssign (updPrefix <> show i) (renRec e))
            found.updates
          fastWrites = Array.mapWithIndex
            (\i (Tuple f _) -> GoMutate (hVar <> "[" <> found.poIdx <> "]." <> recordFieldName f) (GoVar (updPrefix <> show i)))
            found.updates
          slowWrites = Array.mapWithIndex
            (\i (Tuple f _) -> GoMutate (found.poVal <> "." <> recordFieldName f) (GoVar (updPrefix <> show i)))
            found.updates
          newPokeIf = GoIfElse (rawGo ("uint64(" <> found.poIdx <> ") < uint64(len(" <> hVar <> "))"))
            (fastWrites <> [ GoMutate found.poOk (rawGo "true") ])
            (if Array.null found.slowPoke then []
             else [ GoAssign found.poVal (rawGo ("*" <> ptrVar)) ] <> slowWrites <> found.slowPoke)
          prefix = Array.take idx ss
        in Just (prefix <> newPeekStmts <> beforePoke' <> evalTemps <> between' <> [ newPokeIf ] <> afterPoke')

    matchHoistedBounds cond = do
      let t = String.trim cond
      rest <- String.stripPrefix (Pattern "uint64(") t
      mid <- String.indexOf (Pattern ") < uint64(len(") rest
      let idxV = String.take mid rest
      let after = String.drop (mid + 15) rest
      hV <- String.stripSuffix (Pattern "))") after
      if isSimpleIdent idxV && isSimpleIdent hV then Just (Tuple idxV hV) else Nothing

    stmtWritesOrClobbers hVar pkRoot = case _ of
      GoMutate lhs _ -> rawMentionsWord hVar lhs || lhs == pkRoot
      GoIfElse _ y n -> Array.any (stmtWritesOrClobbers hVar pkRoot) y || Array.any (stmtWritesOrClobbers hVar pkRoot) n
      GoBlock ss -> Array.any (stmtWritesOrClobbers hVar pkRoot) ss
      GoFor _ _ -> true
      GoForRange _ _ -> true
      GoRaw { text } -> rawMentionsWord hVar text || rawHasRiskyCall text
      other -> exprHasWriteCall other

    exprHasWriteCall = case _ of
      GoCall fn args -> isWriteCallee fn || Array.any exprHasWriteCall args
      GoAssign _ e -> exprHasWriteCall e
      GoMutate _ e -> exprHasWriteCall e
      GoReturn e -> exprHasWriteCall e
      GoBinOp _ l r -> exprHasWriteCall l || exprHasWriteCall r
      GoRecordUpdateNative _ o ps -> exprHasWriteCall o || Array.any (exprHasWriteCall <<< snd) ps
      _ -> false

    isWriteCallee = case _ of
      GoSelector (GoVar "gopurs_runtime") m -> String.contains (Pattern "STArrayPoke") m
      GoTypeApply (GoSelector (GoVar "gopurs_runtime") m) _ -> String.contains (Pattern "STArrayPoke") m
      GoRef (SymbolReference sym) ->
        String.stripPrefix (Pattern "Exec_") sym.name /= Nothing
          || String.stripPrefix (Pattern "Call_") sym.name /= Nothing
      _ -> false

    findMatchingPoke hVar pkRoot recVar afterPeek = goScan 0
      where
      goScan i = case Array.index afterPeek i of
        Nothing -> Nothing
        Just (GoAssign poVal (GoRecordUpdateNative _ (GoVar rV) updates))
          | rV == recVar && not (Array.null updates) ->
              -- Look up to 6 statements ahead for the hoisted poke `if`
              findPokeIf (i + 1) (min (Array.length afterPeek) (i + 7)) poVal updates
          where
          findPokeIf k limit poV upds
            | k >= limit = Nothing
            | otherwise = case Array.index afterPeek k of
                Just (GoIfElse (GoRaw { text: cond }) [ GoMutate sLhs (GoVar sRhs), GoMutate poOk (GoRaw { text: "true" }) ] slowPoke)
                  | sRhs == poV ->
                      case matchHoistedBounds cond of
                        Just (Tuple poIdx hV)
                          | hV == hVar
                          , resolveRoot poIdx == pkRoot
                          , String.trim sLhs == (hV <> "[" <> poIdx <> "]") ->
                              Just { updIdx: i, ifIdx: k, poVal: poV, poIdx, poOk, updates: upds, slowPoke }
                        _ -> Nothing
                Just (GoRaw { text }) | String.trim text == ("_ = " <> poV) || String.stripPrefix (Pattern "var ") (String.trim text) /= Nothing || String.stripPrefix (Pattern "_ = ") (String.trim text) /= Nothing ->
                  findPokeIf (k + 1) limit poV upds
                Just (GoAssign _ rhs) | not (mentionsVar recVar rhs) && not (mentionsVar poV rhs) ->
                  findPokeIf (k + 1) limit poV upds
                _ -> Nothing
        Just s ->
          if stmtWritesOrClobbers hVar pkRoot s then Nothing
          else goScan (i + 1)

    onlyFieldReadsOf recVar forbiddenFields = go
      where
      go = case _ of
        GoVar v -> v /= recVar
        GoStructAccess (GoVar v) f | v == recVar -> not (Set.member f forbiddenFields)
        GoRecordFieldAccess (GoVar v) f | v == recVar -> not (Set.member (recordFieldName f) forbiddenFields)
        GoRaw { text } -> String.trim text == ("_ = " <> recVar) || not (rawMentionsWord recVar text)
        GoFuncBlock _ ss _ -> not (Array.any (mentionsVar recVar) ss)
        GoFuncLit _ ss ret _ -> not (Array.any (mentionsVar recVar) ss) && not (mentionsVar recVar ret)
        GoLetRec _ _ -> false
        GoBlock ss -> Array.all go ss
        GoIfElse c y n -> go c && Array.all go y && Array.all go n
        GoFor _ ss -> Array.all go ss
        GoForRange h ss -> not (rawMentionsWord recVar h) && Array.all go ss
        GoReturn e -> go e
        GoAssign _ e -> go e
        GoMutate lhs e -> not (rawMentionsWord recVar lhs) && go e
        GoCall fn args -> go fn && Array.all go args
        GoTypeApply f _ -> go f
        GoSelector e _ -> go e
        GoConstructor _ _ _ args -> Array.all go args
        GoConstructorDict _ args -> Array.all go args
        GoConstructorAccess e _ _ _ _ -> go e
        GoBoxStructPointer _ e -> go e
        GoBoxIntArray e -> go e
        GoUnboxIntArray e -> go e
        GoFreshFilterArray e -> go e
        GoStructValue _ _ args -> Array.all go args
        GoRecordDict _ ps -> Array.all (go <<< snd) ps
        GoRecordUpdateNative _ o ps -> go o && Array.all (go <<< snd) ps
        GoRecordUpdateDict o ps -> go o && Array.all (go <<< snd) ps
        GoRecordUpdateStatic o _ u1 u2 -> go o && Array.all (go <<< snd) u1 && Array.all (go <<< snd) u2
        GoRecordAccess e _ -> go e
        GoStructAccess e _ -> go e
        GoRecordFieldAccess e _ -> go e
        GoRecordAccessStatic e _ _ -> go e
        GoBinOp _ l r -> go l && go r
        GoPrefixOp _ e -> go e
        GoTypeAssertion e _ -> go e
        GoIndex e i -> go e && go i
        GoIIFE _ b body -> go b && go body
        GoBranch bs d -> Array.all (\(Tuple c v) -> go c && go v) bs && go d
        _ -> true

    renameSlowVar oldV newV = rep
      where
      rep = case _ of
        GoVar v | v == oldV -> GoVar newV
        GoMutate lhs rhs -> GoMutate (if lhs == oldV then newV else lhs) (rep rhs)
        GoAssign lhs rhs -> GoAssign lhs (rep rhs)
        GoIfElse c y n -> GoIfElse (rep c) (map rep y) (map rep n)
        GoBlock ss -> GoBlock (map rep ss)
        GoCall fn args -> GoCall (rep fn) (map rep args)
        GoRaw r -> GoRaw (r { text = String.replaceAll (Pattern oldV) (Replacement newV) r.text })
        other -> other

-- ---- Pass 6A: Non-empty leaf fast-loop specialization for hoisted STArrays ----
-- When every hoisted STArray root has a single slice kind and the loop body
-- contains no kind-changing or arbitrary calls, guard `len(sl0) > 0 && ...`
-- once before the loop so the fast branch strips all `//go:noinline`
-- `STArray*Slow` fallbacks and replaces `STArrayLength(root)` with `int64(len(sl))`.
-- Soundness: when `len(sl_i) > 0`, `root_i` permanently holds that typed backing
-- slice for the entire resize-free, kind-stable loop (even if two roots alias at
-- runtime, both must share the same kind to both have `len > 0`). Thus any
-- failed `uint64(idx) < uint64(len(sl_i))` check is guaranteed out-of-bounds.

specializeNonEmptyFastLoop
  :: Set String
  -> Set String
  -> Maybe String
  -> LoopInfo
  -> (String -> String)
  -> (String -> Boolean)
  -> Array (Tuple String String)
  -> Map (Tuple String String) String
  -> (Array GoExpr -> GoExpr)
  -> Array GoExpr
  -> GoExpr
  -> Array GoExpr
specializeNonEmptyFastLoop rfFns ksFns mbForLabel info resolveRoot isInvariantRoot pairs hoistMap wrapLoop rewrittenBody slowLoop =
  let
    uniqueRoots = Set.size (Set.fromFoldable (map fst pairs)) == Array.length pairs
    hoistedVarList = Array.mapMaybe (\pair -> Map.lookup pair hoistMap) pairs
    hoistedVars = Set.fromFoldable hoistedVarList
    hoistedKinds = Map.fromFoldable
      (Array.mapMaybe (\pair@(Tuple _ sliceFn) -> map (\hVar -> Tuple hVar sliceFn) (Map.lookup pair hoistMap)) pairs)
    rootToVar = Map.fromFoldable
      (Array.mapMaybe (\pair@(Tuple root _) -> map (Tuple root) (Map.lookup pair hoistMap)) pairs)
  in
    if not uniqueRoots || Array.null hoistedVarList then [ slowLoop ]
    else
      let
        stripped = stripSlowFallbacks resolveRoot rootToVar hoistedVars rewrittenBody
      in
        if stripped.count == 0 || not (bodyIsKindStable ksFns stripped.stmts) then [ slowLoop ]
        else
          let
            inPlaceFast = optimizeInPlaceRecordSTArray resolveRoot hoistedVars stripped.stmts
            fastFinalBody0 = Array.concatMap (rewriteStmtInBlock rfFns ksFns) inPlaceFast
            counted = case mbForLabel of
              Just lbl -> optimizeCountedFastLoop lbl info resolveRoot isInvariantRoot hoistedKinds hoistedVars fastFinalBody0
              Nothing -> { beforeGuard: [], extraGuards: [], preLoopStmts: [], optBody: fastFinalBody0 }
            masked = eliminateMaskedBounds hoistedVars info counted.optBody
            fastLoop0 = wrapLoop masked.stmts
            definedLabels = collectDefinedLabels fastLoop0
            suffix = pickFreshLabelSuffix definedLabels 0
          in
            case renameDefinedLabels definedLabels suffix fastLoop0 of
              Nothing -> [ slowLoop ]
              Just fastLoop ->
                let
                  baseGuards = map (\h -> "len(" <> h <> ") > 0") hoistedVarList
                  guardCond = rawGo (String.joinWith " && " (baseGuards <> counted.extraGuards <> masked.guards))
                in
                  counted.beforeGuard <> [ GoIfElse guardCond (counted.preLoopStmts <> [ fastLoop ]) [ slowLoop ] ]

-- | Static masked-shift bounds elimination inside non-empty fast STArray loops:
-- | When an index variable `idx` is provably in `[0, maxIdx]` via bitmask `& M`
-- | and optional logical right shift `IntZshr(_, S)` / `>> S` (with `M >= 0`),
-- | strengthen the loop entry guard to `len(sl) > maxIdx` and eliminate the
-- | per-access `if uint64(idx) < uint64(len(sl))` bounds check inside the loop.
eliminateMaskedBounds
  :: Set String
  -> LoopInfo
  -> Array GoExpr
  -> { stmts :: Array GoExpr, guards :: Array String }
eliminateMaskedBounds hoistedVars info stmts =
  let
    mutated = Map.keys info.mutates
    bounds = collectBounds mutated Map.empty stmts
    rw = rewriteStmts bounds stmts
    guards = map (\(Tuple hVar maxIdx) -> "len(" <> hVar <> ") > " <> show maxIdx)
      (Map.toUnfoldable rw.reqLen :: Array (Tuple String Int))
  in { stmts: rw.stmts, guards }
  where
  shiftRightNonNeg :: Int -> Int -> Int
  shiftRightNonNeg m s
    | s <= 0 || m <= 0 = m
    | otherwise = shiftRightNonNeg (m / 2) (s - 1)

  parseNonNegIntLit :: GoExpr -> Maybe Int
  parseNonNegIntLit = case _ of
    GoInt m | m >= 0 -> Just m
    GoCall (GoVar "int64") [ GoInt m ] | m >= 0 -> Just m
    GoRaw { text } -> case Int.fromString (String.trim text) of
      Just m | m >= 0 -> Just m
      _ -> Nothing
    _ -> Nothing

  evalBound :: Map String Int -> GoExpr -> Maybe Int
  evalBound env = case _ of
    GoVar v -> Map.lookup v env
    GoBinOp "&" _ rhs | Just m <- parseNonNegIntLit rhs -> Just m
    GoBinOp "&" lhs _ | Just m <- parseNonNegIntLit lhs -> Just m
    GoCall (GoSelector (GoVar "gopurs_runtime") "IntBitAnd") [ _, rhs ] | Just m <- parseNonNegIntLit rhs -> Just m
    GoCall (GoSelector (GoVar "gopurs_runtime") "IntBitAnd") [ lhs, _ ] | Just m <- parseNonNegIntLit lhs -> Just m
    GoCall (GoSelector (GoVar "gopurs_runtime") "IntZshr") [ e, sExpr ]
      | Just s <- parseNonNegIntLit sExpr, s < 31 ->
          map (\m -> shiftRightNonNeg m s) (evalBound env e)
    GoBinOp ">>" e sExpr
      | Just s <- parseNonNegIntLit sExpr, s < 31 ->
          map (\m -> shiftRightNonNeg m s) (evalBound env e)
    _ -> Nothing

  collectBounds :: Set String -> Map String Int -> Array GoExpr -> Map String Int
  collectBounds mutated = foldl step
    where
    step env = case _ of
      GoAssign v rhs | not (Set.member v mutated) ->
        case evalBound env rhs of
          Just b -> Map.insert v b env
          Nothing -> env
      GoBlock ss -> collectBounds mutated env ss
      GoIfElse _ y n -> collectBounds mutated (collectBounds mutated env y) n
      _ -> env

  rewriteStmts :: Map String Int -> Array GoExpr -> { stmts :: Array GoExpr, reqLen :: Map String Int }
  rewriteStmts bounds = foldl step { stmts: [], reqLen: Map.empty }
    where
    recordReq hVar maxIdx m =
      Map.alter (\cur -> Just (max maxIdx (fromMaybe 0 cur))) hVar m

    step acc s = case s of
      GoIfElse (GoRaw { text }) yes _
        | Just (Tuple idxV hVar) <- matchHoistedBoundsTop text
        , Set.member hVar hoistedVars
        , Just maxIdx <- Map.lookup idxV bounds ->
            let ry = rewriteStmts bounds yes
            in
              { stmts: Array.snoc acc.stmts (GoBlock ry.stmts)
              , reqLen: Map.unionWith max (recordReq hVar maxIdx acc.reqLen) ry.reqLen
              }
      GoBlock ss ->
        let r = rewriteStmts bounds ss
        in { stmts: Array.snoc acc.stmts (GoBlock r.stmts), reqLen: Map.unionWith max acc.reqLen r.reqLen }
      GoIfElse c y n ->
        let
          ry = rewriteStmts bounds y
          rn = rewriteStmts bounds n
        in
          { stmts: Array.snoc acc.stmts (GoIfElse c ry.stmts rn.stmts)
          , reqLen: Map.unionWith max acc.reqLen (Map.unionWith max ry.reqLen rn.reqLen)
          }
      other -> acc { stmts = Array.snoc acc.stmts other }

-- | Eliminate dead local `BoxMaybe` IIFEs (`mb := func() Value { _v := src; if _v.V1 { return Just{_v.V0} }; return Nothing }()`)
-- | when `mb` is only consumed by `Just`/`Nothing` tag checks and `.V0` field extractions
-- | within the same lexical block (and `src` is never mutated afterward).
unboxDeadLocalMaybe :: GoExpr -> GoExpr
unboxDeadLocalMaybe = goExpr
  where
  parseBoxMaybeRaw :: String -> Maybe { srcVar :: String, elemTy :: String }
  parseBoxMaybeRaw raw = do
    let lines = map String.trim (String.split (Pattern "\n") (String.trim raw))
    case lines of
      [ "func() gopurs_runtime.Value {", bindLine, "if _v.V1 {", retJustLine, "}", "return gopurs_runtime.Value{Type: 9, IntVal: 930809136}", "}()" ] -> do
        srcVar <- String.stripPrefix (Pattern "_v := ") bindLine
        if not (isSimpleIdent srcVar) then Nothing else pure unit
        r1 <- String.stripPrefix (Pattern "return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[") retJustLine
        elemTy <- String.stripSuffix (Pattern "]{Rc: 1, V0: _v.V0})}") r1
        Just { srcVar, elemTy }
      _ -> Nothing

  goExpr = case _ of
    GoBlock ss -> GoBlock (goStmts ss)
    GoFor lbl ss -> GoFor lbl (goStmts ss)
    GoForRange hdr ss -> GoForRange hdr (goStmts ss)
    GoIfElse c y n -> GoIfElse (goExpr c) (goStmts y) (goStmts n)
    GoFuncBlock ps ss rt -> GoFuncBlock ps (goStmts ss) rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps (goStmts ss) (goExpr ret) rt
    GoAssign k e -> GoAssign k (goExpr e)
    GoMutate k e -> GoMutate k (goExpr e)
    GoReturn e -> GoReturn (goExpr e)
    GoCall fn args -> GoCall (goExpr fn) (map goExpr args)
    other -> other

  goStmts :: Array GoExpr -> Array GoExpr
  goStmts stmts = step 0 []
    where
    n = Array.length stmts
    step i acc
      | i >= n = acc
      | otherwise = case Array.index stmts i of
          Nothing -> acc
          Just s@(GoAssign mbVar (GoRaw { text }))
            | Just info <- parseBoxMaybeRaw text ->
                let rest = Array.drop (i + 1) stmts
                in if not (srcIsMutated info.srcVar rest) then
                     let rewrittenRest = map (replaceMaybeUses mbVar info.srcVar info.elemTy) rest
                     in if not (Array.any (mentionsVar mbVar) rewrittenRest) then
                          -- Recursively process remaining statements with mbVar eliminated
                          acc <> goStmts rewrittenRest
                        else
                          step (i + 1) (Array.snoc acc s)
                   else
                     step (i + 1) (Array.snoc acc s)
          Just s -> step (i + 1) (Array.snoc acc (goExpr s))

  srcIsMutated :: String -> Array GoExpr -> Boolean
  srcIsMutated src = Array.any check
    where
    check = case _ of
      GoAssign v _ | v == src -> true
      GoMutate lhs _ | lhs == src -> true
      GoBlock ss -> Array.any check ss
      GoFor _ ss -> Array.any check ss
      GoForRange _ ss -> Array.any check ss
      GoIfElse _ y n -> Array.any check y || Array.any check n
      _ -> false

  replaceMaybeUses :: String -> String -> String -> GoExpr -> GoExpr
  replaceMaybeUses mbVar srcVar elemTy = rw
    where
    justCheck = "(" <> mbVar <> ".Type == 9 && " <> mbVar <> ".IntVal == 930809136 && " <> mbVar <> ".UnsafePtr != nil)"
    justCheckBare = mbVar <> ".Type == 9 && " <> mbVar <> ".IntVal == 930809136 && " <> mbVar <> ".UnsafePtr != nil"
    nothingCheck = "(" <> mbVar <> ".Type == 9 && " <> mbVar <> ".IntVal == 930809136 && " <> mbVar <> ".UnsafePtr == nil)"
    nothingCheckBare = mbVar <> ".Type == 9 && " <> mbVar <> ".IntVal == 930809136 && " <> mbVar <> ".UnsafePtr == nil"
    unwrapPat = "(*Constructor_Data_Maybe_Just[" <> elemTy <> "])(" <> mbVar <> ".UnsafePtr).V0"
    unwrapPat2 = "(*Constructor_Data_Maybe_Just[" <> elemTy <> "])((" <> mbVar <> ").UnsafePtr).V0"

    rwRaw t =
      let trimmed = String.trim t
      in if trimmed == ("_ = " <> mbVar) then "_ = " <> srcVar
         else
           String.replaceAll (Pattern unwrapPat2) (Replacement (srcVar <> ".V0"))
             (String.replaceAll (Pattern unwrapPat) (Replacement (srcVar <> ".V0"))
               (String.replaceAll (Pattern justCheck) (Replacement ("(" <> srcVar <> ".V1)"))
                 (String.replaceAll (Pattern justCheckBare) (Replacement (srcVar <> ".V1"))
                   (String.replaceAll (Pattern nothingCheck) (Replacement ("(!" <> srcVar <> ".V1)"))
                     (String.replaceAll (Pattern nothingCheckBare) (Replacement ("!" <> srcVar <> ".V1")) t)))))

    rw = case _ of
      GoMutate "_" (GoVar v) | v == mbVar -> GoMutate "_" (GoVar srcVar)
      GoConstructorAccess (GoVar v) sym _ 0 _
        | v == mbVar && sym.name == "Constructor_Data_Maybe_Just" ->
            GoStructAccess (GoVar srcVar) "V0"
      GoRaw r -> GoRaw (r { text = rwRaw r.text })
      GoBlock ss -> GoBlock (map rw ss)
      GoFor lbl ss -> GoFor lbl (map rw ss)
      GoForRange hdr ss -> GoForRange hdr (map rw ss)
      GoIfElse c y n -> GoIfElse (rw c) (map rw y) (map rw n)
      GoAssign k e -> GoAssign k (rw e)
      GoMutate k e -> GoMutate k (rw e)
      GoReturn e -> GoReturn (rw e)
      GoCall fn args -> GoCall (rw fn) (map rw args)
      GoTypeApply fn tys -> GoTypeApply (rw fn) tys
      GoSelector o f -> GoSelector (rw o) f
      GoStructAccess o f -> GoStructAccess (rw o) f
      GoRecordAccess o f -> GoRecordAccess (rw o) f
      GoRecordFieldAccess o f -> GoRecordFieldAccess (rw o) f
      GoConstructorAccess o sym tys i b -> GoConstructorAccess (rw o) sym tys i b
      GoConstructor tag sym tys args -> GoConstructor tag sym tys (map rw args)
      GoConstructorDict tag args -> GoConstructorDict tag (map rw args)
      GoBoxStructPointer h e -> GoBoxStructPointer h (rw e)
      GoStructValue n tys args -> GoStructValue n tys (map rw args)
      GoRecordDict ty ps -> GoRecordDict ty (map (\(Tuple k e) -> Tuple k (rw e)) ps)
      GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (rw o) (map (\(Tuple k e) -> Tuple k (rw e)) ps)
      GoBinOp op l r -> GoBinOp op (rw l) (rw r)
      GoPrefixOp op e -> GoPrefixOp op (rw e)
      GoIndex e i -> GoIndex (rw e) (rw i)
      GoFuncBlock ps ss rt ->
        if Array.any (\(Tuple p _) -> p == mbVar) ps then GoFuncBlock ps ss rt
        else GoFuncBlock ps (map rw ss) rt
      GoFuncLit ps ss ret rt ->
        if Array.any (\(Tuple p _) -> p == mbVar) ps then GoFuncLit ps ss ret rt
        else GoFuncLit ps (map rw ss) (rw ret) rt
      other -> other

matchHoistedBoundsTop :: String -> Maybe (Tuple String String)
matchHoistedBoundsTop cond = do
  let t = String.trim cond
  rest <- String.stripPrefix (Pattern "uint64(") t
  mid <- String.indexOf (Pattern ") < uint64(len(") rest
  let idxV = String.take mid rest
  let after = String.drop (mid + 15) rest
  hV <- String.stripSuffix (Pattern "))") after
  if isSimpleIdent idxV && isSimpleIdent hV then Just (Tuple idxV hV) else Nothing

slowPokeArrVar :: GoExpr -> Maybe String
slowPokeArrVar = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") m) args
    | m == "STArrayPokeIntSlow"
        || m == "STArrayPokeFloatSlow"
        || m == "STArrayPokeBoolSlow"
        || m == "STArrayPokeValueSlow" ->
        case Array.index args 0 of
          Just (GoVar arrV) -> Just arrV
          _ -> Nothing
  GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "STArrayPokeTypedSlow") _) args ->
    case Array.index args 0 of
      Just (GoVar arrV) -> Just arrV
      _ -> Nothing
  _ -> Nothing

slowPeekMaybeArrVar :: GoExpr -> Maybe String
slowPeekMaybeArrVar = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") m) args
    | m == "STArrayPeekIntMaybeSlow"
        || m == "STArrayPeekFloatMaybeSlow"
        || m == "STArrayPeekBoolMaybeSlow"
        || m == "STArrayPeekValueMaybeSlow" ->
        case Array.index args 0 of
          Just (GoVar arrV) -> Just arrV
          _ -> Nothing
  GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "STArrayPeekTypedMaybeSlow") _) args ->
    case Array.index args 0 of
      Just (GoVar arrV) -> Just arrV
      _ -> Nothing
  _ -> Nothing

stripSlowFallbacks
  :: (String -> String)
  -> Map String String
  -> Set String
  -> Array GoExpr
  -> { stmts :: Array GoExpr, count :: Int }
stripSlowFallbacks resolveRoot rootToVar hoistedVars = goArray
  where
  arrMatchesHoisted arrV hVar =
    Set.member hVar hoistedVars && Map.lookup (resolveRoot arrV) rootToVar == Just hVar

  goArray ss = foldl
    (\acc s ->
      let r = goExpr s
      in { stmts: Array.snoc acc.stmts r.expr, count: acc.count + r.count })
    { stmts: [], count: 0 }
    ss

  goExpr = case _ of
    GoIfElse cond@(GoRaw { text }) yes no ->
      case matchHoistedBoundsTop text of
        Just (Tuple _ hVar) | Set.member hVar hoistedVars ->
          case no of
            -- Inline Poke or Inline Peek Maybe: `else { ok/res = STArray*Slow(arr, ...) }`
            [ GoMutate _ slowCall ] ->
              let
                mbArr = case slowPokeArrVar slowCall of
                  Just a -> Just a
                  Nothing -> slowPeekMaybeArrVar slowCall
              in case mbArr of
                Just arrV | arrMatchesHoisted arrV hVar ->
                  let ry = goArray yes
                  in { expr: GoIfElse cond ry.stmts [], count: ry.count + 1 }
                _ ->
                  let ry = goArray yes
                      rn = goArray no
                  in { expr: GoIfElse cond ry.stmts rn.stmts, count: ry.count + rn.count }
            -- Inline Peek Default: `else { slow := STArrayPeek*MaybeSlow(...); if slow.V1 { v = slow.V0 } else { defStmts } }`
            [ GoAssign slowVar slowCall
            , GoIfElse (GoSelector (GoVar slowVar1) "V1")
                [ GoMutate _ (GoSelector (GoVar slowVar2) "V0") ]
                defStmts
            ] | slowVar == slowVar1 && slowVar == slowVar2 ->
              case slowPeekMaybeArrVar slowCall of
                Just arrV | arrMatchesHoisted arrV hVar ->
                  let ry = goArray yes
                      rd = goArray defStmts
                  in { expr: GoIfElse cond ry.stmts rd.stmts, count: ry.count + rd.count + 1 }
                _ ->
                  let ry = goArray yes
                      rn = goArray no
                  in { expr: GoIfElse cond ry.stmts rn.stmts, count: ry.count + rn.count }
            _ ->
              let ry = goArray yes
                  rn = goArray no
              in { expr: GoIfElse cond ry.stmts rn.stmts, count: ry.count + rn.count }
        _ ->
          let ry = goArray yes
              rn = goArray no
          in { expr: GoIfElse cond ry.stmts rn.stmts, count: ry.count + rn.count }
    GoIfElse c y n ->
      let rc = goExpr c
          ry = goArray y
          rn = goArray n
      in { expr: GoIfElse rc.expr ry.stmts rn.stmts, count: rc.count + ry.count + rn.count }
    GoBlock ss ->
      let rs = goArray ss
      in { expr: GoBlock rs.stmts, count: rs.count }
    GoFor lbl ss ->
      let rs = goArray ss
      in { expr: GoFor lbl rs.stmts, count: rs.count }
    GoForRange hdr ss ->
      let rs = goArray ss
      in { expr: GoForRange hdr rs.stmts, count: rs.count }
    GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayLength") [ GoVar arrV ] ->
      case Map.lookup (resolveRoot arrV) rootToVar of
        Just hVar ->
          { expr: GoCall (GoVar "int64") [ GoCall (GoVar "len") [ GoVar hVar ] ], count: 1 }
        Nothing ->
          { expr: GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayLength") [ GoVar arrV ], count: 0 }
    GoCall fn args ->
      let rf = goExpr fn
          ra = goArray args
      in { expr: GoCall rf.expr ra.stmts, count: rf.count + ra.count }
    GoAssign k e ->
      let re = goExpr e
      in { expr: GoAssign k re.expr, count: re.count }
    GoMutate k e ->
      let re = goExpr e
      in { expr: GoMutate k re.expr, count: re.count }
    GoReturn e ->
      let re = goExpr e
      in { expr: GoReturn re.expr, count: re.count }
    GoBinOp op l r ->
      let rl = goExpr l
          rr = goExpr r
      in { expr: GoBinOp op rl.expr rr.expr, count: rl.count + rr.count }
    GoPrefixOp op e ->
      let re = goExpr e
      in { expr: GoPrefixOp op re.expr, count: re.count }
    GoIndex e i ->
      let re = goExpr e
          ri = goExpr i
      in { expr: GoIndex re.expr ri.expr, count: re.count + ri.count }
    GoSelector e f ->
      let re = goExpr e
      in { expr: GoSelector re.expr f, count: re.count }
    GoTypeAssertion e ty ->
      let re = goExpr e
      in { expr: GoTypeAssertion re.expr ty, count: re.count }
    GoRecordDict ty ps ->
      let
        step acc (Tuple k v) =
          let rv = goExpr v
          in { ps: Array.snoc acc.ps (Tuple k rv.expr), count: acc.count + rv.count }
        r = foldl step { ps: [], count: 0 } ps
      in { expr: GoRecordDict ty r.ps, count: r.count }
    GoRecordUpdateNative ty o ps ->
      let
        ro = goExpr o
        step acc (Tuple k v) =
          let rv = goExpr v
          in { ps: Array.snoc acc.ps (Tuple k rv.expr), count: acc.count + rv.count }
        r = foldl step { ps: [], count: ro.count } ps
      in { expr: GoRecordUpdateNative ty ro.expr r.ps, count: r.count }
    GoFuncBlock ps ss rt ->
      let rs = goArray ss
      in { expr: GoFuncBlock ps rs.stmts rt, count: rs.count }
    GoFuncLit ps ss ret rt ->
      let rs = goArray ss
          rr = goExpr ret
      in { expr: GoFuncLit ps rs.stmts rr.expr rt, count: rs.count + rr.count }
    GoStructValue n tys args ->
      let ra = goArray args
      in { expr: GoStructValue n tys ra.stmts, count: ra.count }
    GoConstructor t s tys args ->
      let ra = goArray args
      in { expr: GoConstructor t s tys ra.stmts, count: ra.count }
    other -> { expr: other, count: 0 }

-- Ensure no remaining operation in the stripped body can call `promoteToVals`
-- or mutate/resize any STArray's backing representation.
bodyIsKindStable :: Set String -> Array GoExpr -> Boolean
bodyIsKindStable ksFns = Array.all go
  where
  go = case _ of
    GoBlock ss -> Array.all go ss
    GoIfElse c y n -> go c && Array.all go y && Array.all go n
    GoFor _ ss -> Array.all go ss
    GoForRange h ss -> not (rawHasKindRisk h) && Array.all go ss
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    GoCall (GoFuncBlock _ ss _) args -> Array.all go args && Array.all go ss
    GoCall (GoFuncLit _ ss ret _) args -> Array.all go args && Array.all go ss && go ret
    GoCall callee args -> isKindStableCallee callee && Array.all go args
    GoTypeApply f _ -> go f
    GoSelector e _ -> go e
    GoConstructor _ _ _ args -> Array.all go args
    GoConstructorDict _ args -> Array.all go args
    GoConstructorAccess e _ _ _ _ -> go e
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoStructValue _ _ args -> Array.all go args
    GoRecordDict _ ps -> Array.all (go <<< snd) ps
    GoRecordUpdateNative _ o ps -> go o && Array.all (go <<< snd) ps
    GoRecordUpdateDict o ps -> go o && Array.all (go <<< snd) ps
    GoRecordUpdateStatic o _ u1 u2 -> go o && Array.all (go <<< snd) u1 && Array.all (go <<< snd) u2
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoBinOp _ l r -> go l && go r
    GoPrefixOp _ e -> go e
    GoTypeAssertion e _ -> go e
    GoIndex e i -> go e && go i
    GoIIFE _ b body -> go b && go body
    GoBranch bs d -> Array.all (\(Tuple c v) -> go c && go v) bs && go d
    GoFuncBlock _ ss _ -> Array.all go ss
    GoFuncLit _ ss ret _ -> Array.all go ss && go ret
    GoLetRec _ _ -> false
    GoRaw { text } -> not (rawHasKindRisk text)
    _ -> true

  rawHasKindRisk text =
    rawHasRiskyCall text
      || String.contains (Pattern "STArrayPoke") text

  isKindStableRuntime m =
    Set.member m resizeFreeRuntimeMethods
      && not (String.contains (Pattern "STArrayPoke") m)

  isKindStableCallee = case _ of
    GoVar v -> Set.member v resizeFreeBuiltins
    GoSelector (GoVar "gopurs_runtime") m -> isKindStableRuntime m
    GoSelector (GoVar "math") _ -> true
    GoTypeApply (GoSelector (GoVar "gopurs_runtime") m) _ -> isKindStableRuntime m
    GoRef (SymbolReference sym) ->
      Set.member sym.name ksFns
        || String.stripPrefix (Pattern "Get_") sym.name /= Nothing
        || String.stripPrefix (Pattern "UnboxRec_") sym.name /= Nothing
        || String.stripPrefix (Pattern "BoxRec_") sym.name /= Nothing
        || String.stripPrefix (Pattern "Call_Data_Ord_min") sym.name /= Nothing
        || String.stripPrefix (Pattern "Call_Data_Ord_max") sym.name /= Nothing
    _ -> false

parseLabelDecl :: String -> Maybe String
parseLabelDecl raw =
  let t = String.trim raw
  in case String.stripSuffix (Pattern ": ;") t of
    Just lbl | isSimpleIdent lbl && lbl /= "default" -> Just lbl
    _ -> case String.stripSuffix (Pattern ":") t of
      Just lbl | isSimpleIdent lbl && lbl /= "default" -> Just lbl
      _ -> Nothing

collectDefinedLabels :: GoExpr -> Set String
collectDefinedLabels = go Set.empty
  where
  go acc = case _ of
    GoFor lbl ss -> foldl go (Set.insert lbl acc) ss
    GoForRange _ ss -> foldl go acc ss
    GoBlock ss -> foldl go acc ss
    GoIfElse _ y n -> foldl go (foldl go acc y) n
    GoRaw { text } -> case parseLabelDecl text of
      Just lbl -> Set.insert lbl acc
      Nothing -> acc
    -- Closures have their own Go label scope; do not descend into them.
    GoFuncBlock _ _ _ -> acc
    GoFuncLit _ _ _ _ -> acc
    _ -> acc

pickFreshLabelSuffix :: Set String -> Int -> String
pickFreshLabelSuffix labels k =
  let suf = "_f" <> show k
      collision = Array.any (\l -> String.stripSuffix (Pattern suf) l /= Nothing) (Set.toUnfoldable labels)
  in if collision then pickFreshLabelSuffix labels (k + 1) else suf

renameDefinedLabels :: Set String -> String -> GoExpr -> Maybe GoExpr
renameDefinedLabels definedLabels suffix =
  if Set.isEmpty definedLabels then Just else go
  where
  labelList :: Array String
  labelList = Set.toUnfoldable definedLabels

  ren l = if Set.member l definedLabels then l <> suffix else l

  rewriteRawText text =
    let t = String.trim text
    in case String.stripSuffix (Pattern ": ;") t of
      Just lbl | Set.member lbl definedLabels -> Just (lbl <> suffix <> ": ;")
      _ -> case String.stripSuffix (Pattern ":") t of
        Just lbl | Set.member lbl definedLabels -> Just (lbl <> suffix <> ":")
        _ -> case String.stripPrefix (Pattern "goto ") t of
          Just lbl | Set.member lbl definedLabels -> Just ("goto " <> lbl <> suffix)
          _ -> case String.stripPrefix (Pattern "continue ") t of
            Just lbl | Set.member lbl definedLabels -> Just ("continue " <> lbl <> suffix)
            _ -> case String.stripPrefix (Pattern "break ") t of
              Just lbl | Set.member lbl definedLabels -> Just ("break " <> lbl <> suffix)
              _ ->
                if Array.any (\l -> rawMentionsWord l text) labelList then Nothing
                else Just text

  go = case _ of
    GoFor lbl ss -> map (GoFor (ren lbl)) (traverse go ss)
    GoForRange hdr ss ->
      if Array.any (\l -> rawMentionsWord l hdr) labelList then Nothing
      else map (GoForRange hdr) (traverse go ss)
    GoContinue lbl -> Just (GoContinue (ren lbl))
    GoBlock ss -> map GoBlock (traverse go ss)
    GoIfElse c y n -> do
      c' <- go c
      y' <- traverse go y
      n' <- traverse go n
      pure (GoIfElse c' y' n')
    GoRaw r -> map (\t -> GoRaw (r { text = t })) (rewriteRawText r.text)
    GoFuncBlock ps ss rt -> Just (GoFuncBlock ps ss rt)
    GoFuncLit ps ss ret rt -> Just (GoFuncLit ps ss ret rt)
    GoReturn e -> map GoReturn (go e)
    GoAssign k e -> map (GoAssign k) (go e)
    GoMutate k e -> map (GoMutate k) (go e)
    GoCall fn args -> do
      fn' <- go fn
      args' <- traverse go args
      pure (GoCall fn' args')
    other -> Just other

-- ---- Pass 6B: Unwrap `guardedIntProduct` on proven 32-bit Int locals ----
-- Tracks function-local `int64` scalars and closed-record fields whose initial
-- value and every mutation are proven signed 32-bit integers (`[-2^31, 2^31-1]`).
-- Parameters and untyped/opaque values are NEVER assumed Int32.
-- Whenever `guardedIntProduct` has `shift >= 32` (`otherBits <= 21`), any
-- proven Int32 checked operand is mathematically guaranteed within `[-2^shift, 2^shift]`,
-- so the IIFE + branch + `r.IntMul` fallback simplifies directly to `int64(int32(a * b))`.

data Int32Key
  = ScalarKey String
  | FieldKey String String

derive instance eqInt32Key :: Eq Int32Key
derive instance ordInt32Key :: Ord Int32Key

type Int32Scan =
  { declared :: Set String
  , tainted :: Set String
  , recordTainted :: Set String
  , writes :: Map Int32Key (Array GoExpr)
  , recFields :: Map String (Set String)
  , recCopies :: Map String (Array (Tuple String (Set String)))
  }

simplifyProvenInt32Muls :: Set String -> GoExpr -> GoExpr
simplifyProvenInt32Muls paramNames body =
  if not (hasGuardedMul body) then body
  else
    let
      proven = computeProvenInt32 paramNames body
    in
      if Set.isEmpty proven then body
      else rewriteGuardedMuls proven body

hasGuardedMul :: GoExpr -> Boolean
hasGuardedMul = go
  where
  go = case _ of
    expr@(GoCall _ _) | matchGuardedMul expr /= Nothing -> true
    GoCall fn args -> go fn || Array.any go args
    GoBlock ss -> Array.any go ss
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoFor _ ss -> Array.any go ss
    GoForRange _ ss -> Array.any go ss
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    GoFuncBlock _ ss _ -> Array.any go ss
    GoFuncLit _ ss ret _ -> Array.any go ss || go ret
    GoTypeApply f _ -> go f
    GoSelector e _ -> go e
    GoConstructor _ _ _ args -> Array.any go args
    GoConstructorDict _ args -> Array.any go args
    GoConstructorAccess e _ _ _ _ -> go e
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoStructValue _ _ args -> Array.any go args
    GoRecordDict _ ps -> Array.any (go <<< snd) ps
    GoRecordUpdateNative _ o ps -> go o || Array.any (go <<< snd) ps
    GoRecordUpdateDict o ps -> go o || Array.any (go <<< snd) ps
    GoRecordUpdateStatic o _ u1 u2 -> go o || Array.any (go <<< snd) u1 || Array.any (go <<< snd) u2
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ e -> go e
    GoTypeAssertion e _ -> go e
    GoIndex e i -> go e || go i
    GoIIFE _ b bd -> go b || go bd
    GoLetRec bs bd -> Array.any (go <<< snd) bs || go bd
    GoBranch bs d -> Array.any (\(Tuple c v) -> go c || go v) bs || go d
    _ -> false

matchGuardedMul :: GoExpr -> Maybe { checkedSide :: String, shift :: Int, lhs :: GoExpr, rhs :: GoExpr }
matchGuardedMul = case _ of
  GoCall
    (GoFuncBlock [ Tuple "guardedLeft" TypeInt64, Tuple "guardedRight" TypeInt64 ]
      [ GoIfElse
          (GoBinOp "<="
            (GoCall (GoVar "uint64")
              [ GoBinOp "+" (GoVar checkedSide)
                  (GoBinOp "<<" (GoCall (GoVar "int64") [ GoInt 1 ]) (GoInt shift))
              ])
            (GoBinOp "<<" (GoCall (GoVar "uint64") [ GoInt 2 ]) (GoInt shift2)))
          [ GoReturn
              (GoCall (GoVar "int64")
                [ GoCall (GoVar "int32") [ GoBinOp "*" (GoVar "guardedLeft") (GoVar "guardedRight") ] ])
          ]
          []
      , GoReturn
          (GoCall (GoSelector (GoVar "gopurs_runtime") mulFn) [ GoVar "guardedLeft", GoVar "guardedRight" ])
      ]
      TypeInt64)
    [ lhs, rhs ]
    | shift == shift2
    , (checkedSide == "guardedLeft" || checkedSide == "guardedRight")
    , (mulFn == "IntMul" || mulFn == "IntMulSlow") ->
        Just { checkedSide, shift, lhs, rhs }
  _ -> Nothing

computeProvenInt32 :: Set String -> GoExpr -> Set Int32Key
computeProvenInt32 paramNames root =
  let
    initScan :: Int32Scan
    initScan =
      { declared: Set.empty
      , tainted: paramNames
      , recordTainted: paramNames
      , writes: Map.empty
      , recFields: Map.empty
      , recCopies: Map.empty
      }
    scan = walk initScan root
    -- Propagate known record fields across copy edges (e.g. arg -> state -> parameter)
    propagatedFields = propagateRecFields scan.recCopies scan.recFields
    -- Materialize copy edges into per-field writes on clean record variables
    allWrites = foldl
      (\ws (Tuple dst copies) ->
        if Set.member dst scan.tainted || Set.member dst scan.recordTainted then ws
        else
          let dstFields = fromMaybe Set.empty (Map.lookup dst propagatedFields)
          in foldl
            (\ws1 (Tuple src excluded) ->
              foldl
                (\ws2 f ->
                  if Set.member f excluded then ws2
                  else Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) (GoStructAccess (GoVar src) f))) (FieldKey dst f) ws2)
                ws1
                (Set.toUnfoldable dstFields :: Array String))
            ws
            copies)
      scan.writes
      (Map.toUnfoldable scan.recCopies :: Array (Tuple String (Array (Tuple String (Set String)))))

    candidates :: Set Int32Key
    candidates = Set.filter isEligible (Map.keys allWrites)
      where
      isEligible = case _ of
        ScalarKey v -> Set.member v scan.declared && not (Set.member v scan.tainted)
        FieldKey v _ -> Set.member v scan.declared && not (Set.member v scan.tainted) && not (Set.member v scan.recordTainted)

    fixpoint current =
      let
        next = Set.filter
          (\k -> case Map.lookup k allWrites of
            Just ws | not (Array.null ws) -> Array.all (isProvenInt32 current) ws
            _ -> false)
          current
      in
        if Set.size next == Set.size current then next else fixpoint next
  in
    fixpoint candidates
  where
  addWrite k e st =
    st { writes = Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) e)) k st.writes }

  addRecField v f st =
    st { recFields = Map.alter (\cur -> Just (Set.insert f (fromMaybe Set.empty cur))) v st.recFields }

  addRecCopy dst src excluded st =
    st { recCopies = Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) (Tuple src excluded))) dst st.recCopies }

  recordWriteToVar v rhs st = case rhs of
    GoRecordDict _ props ->
      foldl (\s (Tuple f e) ->
        let fn = recordFieldName f
        in addRecField v fn (addWrite (FieldKey v fn) e s))
        st
        props
    GoRecordUpdateNative _ (GoVar src) props ->
      let
        updFields = Set.fromFoldable (map (recordFieldName <<< fst) props)
        s1 = addRecCopy v src updFields st
      in foldl (\s (Tuple f e) ->
        let fn = recordFieldName f
        in addRecField v fn (addWrite (FieldKey v fn) e s))
        s1
        props
    GoVar src ->
      addRecCopy v src Set.empty (addWrite (ScalarKey v) rhs st)
    _ ->
      let s1 = addWrite (ScalarKey v) rhs st
      in s1 { recordTainted = Set.insert v s1.recordTainted }

  declareVar v mbRhs st =
    if Set.member v st.declared || Set.member v st.tainted then
      st { tainted = Set.insert v st.tainted, recordTainted = Set.insert v st.recordTainted }
    else
      let s1 = st { declared = Set.insert v st.declared }
      in case mbRhs of
        Just rhs -> recordWriteToVar v rhs s1
        Nothing -> addWrite (ScalarKey v) (GoInt 0) (s1 { recordTainted = Set.insert v s1.recordTainted })

  taintAll tokens st =
    foldl (\s v -> s { tainted = Set.insert v s.tainted, recordTainted = Set.insert v s.recordTainted }) st tokens

  walkMany st xs = foldl walk st xs

  walk st = case _ of
    GoAssign v rhs ->
      walk (declareVar v (Just rhs) st) rhs
    GoMutate lhs rhs ->
      let
        st1 =
          if lhs == "_" then st
          else if isSimpleIdent lhs then recordWriteToVar lhs rhs st
          else case String.split (Pattern ".") lhs of
            [ v, f ] | isSimpleIdent v && isSimpleIdent f ->
              addRecField v f (addWrite (FieldKey v f) rhs st)
            _ ->
              case String.stripPrefix (Pattern "var ") lhs of
                Just rest -> case String.stripSuffix (Pattern " int64") rest of
                  Just v | isSimpleIdent v -> declareVar v (Just rhs) st
                  _ -> taintAll (extractIdentTokens lhs) st
                Nothing -> st
      in walk st1 rhs
    GoPrefixOp "&" (GoVar v) ->
      st { tainted = Set.insert v st.tainted, recordTainted = Set.insert v st.recordTainted }
    GoPrefixOp _ e -> walk st e
    GoRaw { text } ->
      let t = String.trim text
      in case String.stripPrefix (Pattern "var ") t of
        Just rest ->
          case String.stripSuffix (Pattern " int64") rest of
            Just v | isSimpleIdent v -> declareVar v Nothing st
            _ -> case String.split (Pattern " int64 = ") rest of
              [ v, rhsStr ] | isSimpleIdent v && isSimpleIdent (String.trim rhsStr) ->
                declareVar v (Just (GoVar (String.trim rhsStr))) st
              _ -> taintAll (extractIdentTokens rest) st
        Nothing ->
          case String.stripPrefix (Pattern "_ = ") t of
            Just _ -> st
            Nothing ->
              if rawCouldMutateOrAddr t then taintAll (extractIdentTokens t) st
              else st
    GoFor _ ss -> walkMany st ss
    GoForRange hdr ss -> walkMany (taintAll (extractIdentTokens hdr) st) ss
    GoBlock ss -> walkMany st ss
    GoIfElse c y n -> walkMany (walkMany (walk st c) y) n
    GoReturn e -> walk st e
    GoCall fn args -> walkMany (walk st fn) args
    GoTypeApply f _ -> walk st f
    GoSelector e _ -> walk st e
    GoFuncBlock ps ss _ -> walkMany (taintAll (map fst ps) st) ss
    GoFuncLit ps ss ret _ -> walk (walkMany (taintAll (map fst ps) st) ss) ret
    GoConstructor _ _ _ args -> walkMany st args
    GoConstructorDict _ args -> walkMany st args
    GoConstructorAccess e _ _ _ _ -> walk st e
    GoBoxStructPointer _ e -> walk st e
    GoBoxIntArray e -> walk st e
    GoUnboxIntArray e -> walk st e
    GoFreshFilterArray e -> walk st e
    GoStructValue _ _ args -> walkMany st args
    GoRecordDict _ ps -> walkMany st (map snd ps)
    GoRecordUpdateNative _ o ps -> walkMany (walk st o) (map snd ps)
    GoRecordUpdateDict o ps -> walkMany (walk st o) (map snd ps)
    GoRecordUpdateStatic o _ u1 u2 -> walkMany (walkMany (walk st o) (map snd u1)) (map snd u2)
    GoRecordAccess e _ -> walk st e
    GoStructAccess e _ -> walk st e
    GoRecordFieldAccess e _ -> walk st e
    GoRecordAccessStatic e _ _ -> walk st e
    GoBinOp _ l r -> walk (walk st l) r
    GoTypeAssertion e _ -> walk st e
    GoIndex e i -> walk (walk st e) i
    GoIIFE k b bd -> walk (walk (taintAll [ k ] st) b) bd
    GoLetRec bs bd -> walk (walkMany (taintAll (map fst bs) st) (map snd bs)) bd
    GoBranch bs d -> walk (foldl (\s (Tuple c v) -> walk (walk s c) v) st bs) d
    _ -> st

  propagateRecFields copies fields0 = goProp fields0
    where
    edges = Map.toUnfoldable copies :: Array (Tuple String (Array (Tuple String (Set String))))
    goProp cur =
      let
        step m (Tuple dst cs) =
          let
            extra = foldl (\acc (Tuple src _) -> Set.union acc (fromMaybe Set.empty (Map.lookup src cur))) Set.empty cs
          in if Set.isEmpty extra then m
             else Map.alter (\prev -> Just (Set.union (fromMaybe Set.empty prev) extra)) dst m
        next = foldl step cur edges
      in if next == cur then cur else goProp next

rawCouldMutateOrAddr :: String -> Boolean
rawCouldMutateOrAddr t =
  String.contains (Pattern ":=") t
    || String.contains (Pattern " = ") t
    || String.contains (Pattern "+=") t
    || String.contains (Pattern "-=") t
    || String.contains (Pattern "*=") t
    || String.contains (Pattern "/=") t
    || String.contains (Pattern "%=") t
    || String.contains (Pattern "&=") t
    || String.contains (Pattern "|=") t
    || String.contains (Pattern "^=") t
    || String.contains (Pattern "++") t
    || String.contains (Pattern "--") t
    || String.contains (Pattern "&") t

extractIdentTokens :: String -> Array String
extractIdentTokens text = go 0 "" []
  where
  len = String.length text
  isId ch = (ch >= "a" && ch <= "z") || (ch >= "A" && ch <= "Z") || (ch >= "0" && ch <= "9") || ch == "_"
  go i cur acc
    | i >= len = if cur == "" then acc else Array.snoc acc cur
    | otherwise =
        let ch = String.take 1 (String.drop i text)
        in if isId ch then go (i + 1) (cur <> ch) acc
           else if cur == "" then go (i + 1) "" acc
           else go (i + 1) "" (Array.snoc acc cur)

isSignedInt32 :: Int -> Boolean
isSignedInt32 n = n >= (-2147483648) && n <= 2147483647

intLitOf :: GoExpr -> Maybe Int
intLitOf = case _ of
  GoInt n -> Just n
  GoCall (GoVar "int64") [ GoInt n ] -> Just n
  _ -> Nothing

isProvenInt32 :: Set Int32Key -> GoExpr -> Boolean
isProvenInt32 proven = go
  where
  go = case _ of
    GoInt n -> isSignedInt32 n
    GoVar v -> Set.member (ScalarKey v) proven
    GoStructAccess (GoVar v) f -> Set.member (FieldKey v f) proven
    GoRecordFieldAccess (GoVar v) f -> Set.member (FieldKey v (recordFieldName f)) proven
    GoCall (GoVar "int64") [ GoInt n ] -> isSignedInt32 n
    GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ _ ] ] -> true
    GoCall (GoVar fn) [ a, b ] | fn == "min" || fn == "max" -> go a && go b
    GoCall (GoSelector (GoVar "gopurs_runtime") m) args
      | m == "IntAdd"
          || m == "IntSub"
          || m == "IntMul"
          || m == "IntNegate"
          || m == "IntBitAnd"
          || m == "IntBitOr"
          || m == "IntBitXor"
          || m == "IntBitNot"
          || m == "IntShl"
          || m == "IntShr"
          || m == "IntZshr" -> true
      | m == "IntModPos64" -> case args of
          [ _, d ] -> case intLitOf d of
            Just n -> n > 0 && n <= 2147483647
            Nothing -> false
          _ -> false
      | otherwise -> false
    GoBinOp "&" a b ->
      isNonNegInt32Lit a || isNonNegInt32Lit b
    GoBinOp ">>" a b ->
      go a && case intLitOf b of
        Just n -> n >= 0 && n <= 63
        Nothing -> false
    expr | matchGuardedMul expr /= Nothing -> true
    _ -> false

  isNonNegInt32Lit e = case intLitOf e of
    Just n -> n >= 0 && n <= 2147483647
    Nothing -> false

isRuntimeGoExpr :: GoExpr -> Boolean
isRuntimeGoExpr = case _ of
  GoVar _ -> true
  GoIndex _ _ -> true
  GoSelector _ _ -> true
  GoStructAccess _ _ -> true
  GoRecordFieldAccess _ _ -> true
  GoCall (GoVar name) [ arg ] | name == "int64" || name == "int32" || name == "int" -> isRuntimeGoExpr arg
  GoCall _ _ -> true
  GoBinOp _ l r -> isRuntimeGoExpr l || isRuntimeGoExpr r
  GoPrefixOp _ v -> isRuntimeGoExpr v
  _ -> false

rewriteGuardedMuls :: Set Int32Key -> GoExpr -> GoExpr
rewriteGuardedMuls proven = go
  where
  go = case _ of
    GoCall fn args ->
      let
        args' = map go args
        rebuilt = GoCall fn args'
      in case matchGuardedMul rebuilt of
        Just { checkedSide, shift, lhs, rhs } ->
          let checkedExpr = if checkedSide == "guardedLeft" then lhs else rhs
          in if shift >= 32 && isProvenInt32 proven checkedExpr && (isRuntimeGoExpr lhs || isRuntimeGoExpr rhs) then
               if intLitOf lhs == Just 1 && isProvenInt32 proven rhs then rhs
               else if intLitOf rhs == Just 1 && isProvenInt32 proven lhs then lhs
               else GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoBinOp "*" lhs rhs ] ]
             else GoCall (go fn) args'
        Nothing -> GoCall (go fn) args'
    GoBlock ss -> GoBlock (map go ss)
    GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
    GoFor lbl ss -> GoFor lbl (map go ss)
    GoForRange hdr ss -> GoForRange hdr (map go ss)
    GoReturn e -> GoReturn (go e)
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    GoFuncBlock ps ss rt -> GoFuncBlock ps (map go ss) rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps (map go ss) (go ret) rt
    GoTypeApply f tys -> GoTypeApply (go f) tys
    GoSelector e f -> GoSelector (go e) f
    GoConstructor t s tys args -> GoConstructor t s tys (map go args)
    GoConstructorDict t args -> GoConstructorDict t (map go args)
    GoConstructorAccess o s tys i b -> GoConstructorAccess (go o) s tys i b
    GoBoxStructPointer h e -> GoBoxStructPointer h (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    GoRecordDict ty ps -> GoRecordDict ty (map (map go) ps)
    GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (go o) (map (map go) ps)
    GoRecordUpdateDict o ps -> GoRecordUpdateDict (go o) (map (map go) ps)
    GoRecordUpdateStatic o sz u1 u2 -> GoRecordUpdateStatic (go o) sz (map (map go) u1) (map (map go) u2)
    GoRecordAccess o f -> GoRecordAccess (go o) f
    GoStructAccess o f -> GoStructAccess (go o) f
    GoRecordFieldAccess o f -> GoRecordFieldAccess (go o) f
    GoRecordAccessStatic o sz i -> GoRecordAccessStatic (go o) sz i
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoIndex e i -> GoIndex (go e) (go i)
    GoIIFE k b bd -> GoIIFE k (go b) (go bd)
    GoLetRec bs bd -> GoLetRec (map (map go) bs) (go bd)
    GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (go c) (go v)) bs) (go d)
    other -> other

-- ---- Pass 6C: Counted-loop induction, affine BCE, sub-slice hoisting & LICM ----
-- Inside a kind-stable, stripped STArray fast `GoFor` loop with a monotonic
-- unit-step int64 induction variable `iv` (`iv < limit` or `iv <= limit`),
-- adds ONE pre-loop overflow + slice-bounds guard so the fast loop:
--   1. Hoists pure loop-invariant `r.IntMul(invA, invB)` and invariant native
--      `arrayIndex` IIFEs out of the loop.
--   2. Unwraps `iv_loop = r.IntAdd(iv, 1)` (and `r.IntAdd(iv, 1)` / `r.IntSub(iv, 1)`)
--      to native Go arithmetic (`iv + 1`, `iv - 1`).
--   3. Hoists guarded sub-slices (`sub := sl[base : base + hiExcl]`) before the
--      loop, eliminating per-iteration `r.IntAdd(base, iv)`, runtime bounds
--      checks, `arrayIndex` IIFEs, and known-Just `if (!v.V1)` branches, while
--      exposing contiguous slice loops to Go's native BCE and Phase 4 SIMD.

type CountedOptResult =
  { beforeGuard :: Array GoExpr
  , extraGuards :: Array String
  , preLoopStmts :: Array GoExpr
  , optBody :: Array GoExpr
  }

type CountedIV =
  { iv :: String
  , ivLoop :: String
  , limitRoot :: String
  , inclusive :: Boolean
  }

type AffineIdx =
  { base :: Maybe String
  , offset :: Int
  }

type SafeIndexSite =
  { arrArg :: String
  , idxArg :: String
  , arrSrc :: String
  , slotTy :: GoType
  , zeroExpr :: GoExpr
  , maybeTy :: GoType
  }

type SubSlicePlan =
  { sliceVar :: String
  , base :: Maybe String
  , minOff :: Int
  , maxOff :: Int
  , subVar :: String
  , isInt64 :: Boolean
  }

type StridedSite =
  { sliceVar :: String
  , stride :: String
  , off :: Int
  , col :: Maybe String
  }

type StridedPlan =
  { sliceVar :: String
  , stride :: String
  , off :: Int
  , col :: Maybe String
  , strVar :: String
  }

optimizeCountedFastLoop
  :: String
  -> LoopInfo
  -> (String -> String)
  -> (String -> Boolean)
  -> Map String String
  -> Set String
  -> Array GoExpr
  -> CountedOptResult
optimizeCountedFastLoop label info resolveRoot isInvariantRoot hoistedKinds hoistedVars bodyStmts =
  let
    noChange = { beforeGuard: [], extraGuards: [], preLoopStmts: [], optBody: bodyStmts }
  in
    case detectCountedIV info resolveRoot isInvariantRoot bodyStmts of
      Nothing -> noChange
      Just civ ->
        let
          -- Step 1: Hoist loop-invariant `r.IntMul(invA, invB)` before the guard
          -- so hoisted products can participate as affine bases in the guard!
          mulHoist = hoistInvariantIntMuls label info resolveRoot isInvariantRoot bodyStmts
          body1 = mulHoist.stmts
          isInv' r = Set.member r mulHoist.hoistedSet || isInvariantRoot r
          -- Step 2: Collect single-assignment immutable local expressions
          localExprs = collectImmutableLocals info body1
          -- Step 3: Collect affine slice sites, strided slice sites & invariant safeIndex sites
          collected = collectAffineAndInvSites civ resolveRoot isInv' hoistedKinds hoistedVars localExprs body1
          -- Build deduplicated sub-slice plans grouped by (sliceVar, base)
          plans :: Array SubSlicePlan
          plans = Array.mapWithIndex
            (\i (Tuple (Tuple sliceVar base) { minOff, maxOff, isInt64 }) ->
              { sliceVar, base, minOff, maxOff, subVar: "__st_sub_" <> label <> "_" <> show i, isInt64 })
            (Map.toUnfoldable collected.affineGroups :: Array (Tuple (Tuple String (Maybe String)) { minOff :: Int, maxOff :: Int, isInt64 :: Boolean }))
          planMap :: Map (Tuple String (Maybe String)) SubSlicePlan
          planMap = Map.fromFoldable (map (\p -> Tuple (Tuple p.sliceVar p.base) p) plans)
          stridedPlans :: Array StridedPlan
          stridedPlans = Array.mapWithIndex
            (\i s ->
              { sliceVar: s.sliceVar
              , stride: s.stride
              , off: s.off
              , col: s.col
              , strVar: "__st_str_" <> label <> "_" <> show i
              })
            collected.stridedSites
          stridedMap :: Map StridedSite StridedPlan
          stridedMap = Map.fromFoldable (map (\p -> Tuple { sliceVar: p.sliceVar, stride: p.stride, off: p.off, col: p.col } p) stridedPlans)
          needsIvStart = Array.any (\p -> p.minOff < 0) plans
          ivStartVar = "__st_iv0_" <> label
          hiExcl = if civ.inclusive then "(" <> civ.limitRoot <> " + 1)" else civ.limitRoot
          maxAffinePos = foldl (\m p -> if p.maxOff > m then p.maxOff else m) 0 plans
          globalMaxPos = foldl (\m s -> let po = if s.off > 0 then s.off else 0 in if po > m then po else m) maxAffinePos stridedPlans
          ivGuard =
            if civ.inclusive then
              civ.ivLoop <> " >= 0 && " <> civ.ivLoop <> " <= " <> civ.limitRoot <> " && " <> civ.limitRoot <> " <= " <> show (2147483646 - globalMaxPos)
            else
              civ.ivLoop <> " >= 0 && " <> civ.ivLoop <> " < " <> civ.limitRoot <> " && " <> civ.limitRoot <> " <= " <> show (2147483647 - globalMaxPos)
          planGuards = Array.concatMap (buildPlanGuards civ hiExcl) plans
          stridedGuards = Array.concatMap (buildStridedGuards civ hiExcl) stridedPlans
          ivStartStmts =
            if needsIvStart then [ rawGo (ivStartVar <> " := " <> civ.ivLoop), rawGo ("_ = " <> ivStartVar) ]
            else []
          subSliceStmts = Array.concatMap (buildSubSliceDecl civ hiExcl ivStartVar) plans
          stridedInitStmts = Array.concatMap (buildStridedInit civ) stridedPlans
          -- Build pre-loop bindings for hoisted invariant native `arrayIndex` IIFEs
          invIdxEntries = Array.mapWithIndex
            (\i entry ->
              let vName = "__st_idx_" <> label <> "_" <> show i
              in { key: entry.key, varName: vName, slotTy: entry.site.slotTy, decl: buildInvSafeIndexDecl vName entry.arrRoot entry.invIdx entry.site })
            collected.invIndexes
          invIdxPairs = map (\e -> Tuple e.key e.varName) invIdxEntries
          -- Rewrite loop body
          rewritten = rewriteCountedBody civ resolveRoot isInv' hoistedVars localExprs planMap stridedMap invIdxPairs ivStartVar body1
          folded = foldKnownJustBranches rewritten.knownJust rewritten.stmts
          unwrapped = map (unwrapUnitIVArith civ.iv civ.ivLoop) folded
          pruned = pruneDeadPureLoopAssigns unwrapped
          withStridedStep =
            if Array.null stridedPlans then pruned
            else insertStridedIncrements label stridedPlans pruned
          -- Step 4: SIMD-guarded Int32/Int21 range hoisting for guardedMul & r.IntMul
          rangeOpt = optimizeLoopIntRangeMuls civ hiExcl hoistedKinds plans invIdxEntries withStridedStep
          invBeforeDecls = Array.concatMap
            (\e -> [ e.decl, rawGo ("_ = " <> e.varName) ])
            invIdxEntries
          invOkGuards = map (\e -> e.varName <> ".V1") invIdxEntries
        in
          { beforeGuard: mulHoist.decls <> invBeforeDecls
          , extraGuards: [ ivGuard ] <> planGuards <> stridedGuards <> invOkGuards <> rangeOpt.rangeGuards
          , preLoopStmts: ivStartStmts <> subSliceStmts <> stridedInitStmts
          , optBody: rangeOpt.stmts
          }

detectCountedIV :: LoopInfo -> (String -> String) -> (String -> Boolean) -> Array GoExpr -> Maybe CountedIV
detectCountedIV info resolveRoot isInvariantRoot stmts =
  let
    headerInt64s :: Map String String
    headerInt64s = Map.fromFoldable (Array.mapMaybe matchInt64Header stmts)

    matchInt64Header = case _ of
      GoRaw { text } -> do
        rest <- String.stripPrefix (Pattern "var ") (String.trim text)
        case String.split (Pattern " int64 = ") rest of
          [ iv, ivLoop ] | isSimpleIdent iv && isSimpleIdent (String.trim ivLoop) ->
            let lp = String.trim ivLoop
            in if not (Set.member lp info.declared) then Just (Tuple iv lp) else Nothing
          _ -> Nothing
      _ -> Nothing

    definedLabels = collectDefinedLabels (GoBlock stmts)

    firstExecStmt ss = goIdx 0
      where
      goIdx i = case Array.index ss i of
        Nothing -> Nothing
        Just s -> case s of
          GoRaw { text } ->
            let t = String.trim text
            in if String.stripPrefix (Pattern "var ") t /= Nothing
                 || String.stripPrefix (Pattern "_ = ") t /= Nothing
                 || t == "{"
                 || t == "}"
               then goIdx (i + 1)
               else Just s
          GoBlock inner -> case firstExecStmt inner of
            Just found -> Just found
            Nothing -> goIdx (i + 1)
          _ -> Just s

    exitTerminates exitStmts = case Array.last exitStmts of
      Just (GoReturn _) -> true
      Just (GoRaw { text }) -> case String.stripPrefix (Pattern "goto ") (String.trim text) of
        Just lbl -> not (Set.member (String.trim lbl) definedLabels)
        Nothing -> false
      Just (GoBlock inner) -> exitTerminates inner
      _ -> false
  in do
    firstStmt <- firstExecStmt stmts
    { op, iv, limVar, exitStmts } <- case firstStmt of
      GoIfElse (GoBinOp op (GoVar iv) (GoVar limVar)) exitStmts [] -> Just { op, iv, limVar, exitStmts }
      _ -> Nothing
    inclusive <- case op of
      ">=" -> Just false
      ">" -> Just true
      _ -> Nothing
    ivLoop <- Map.lookup iv headerInt64s
    let limitRoot = resolveRoot limVar
    if not (isInvariantRoot limitRoot)
      || Set.member limitRoot info.declared
      || limitRoot == ivLoop
      || not (exitTerminates exitStmts)
      || Map.member iv info.mutates
    then Nothing
    else
      let
        ivLoopMuts = fromMaybe [] (Map.lookup ivLoop info.mutates)
        allUnitInc = not (Array.null ivLoopMuts) && Array.all (isUnitIncOf iv) ivLoopMuts
        ivLoopClean = checkIvLoopUsage iv ivLoop stmts
      in
        if allUnitInc && ivLoopClean then Just { iv, ivLoop, limitRoot, inclusive }
        else Nothing

isUnitIncOf :: String -> GoExpr -> Boolean
isUnitIncOf iv = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ GoVar v, one ] -> v == iv && intLitOf one == Just 1
  GoBinOp "+" (GoVar v) one -> v == iv && intLitOf one == Just 1
  _ -> false

-- Ensure `ivLoop` is never read except in its own `var iv int64 = ivLoop` header,
-- never mutated via GoRaw, and never referenced inside nested loops or closures.
checkIvLoopUsage :: String -> String -> Array GoExpr -> Boolean
checkIvLoopUsage iv ivLoop = Array.all goTop
  where
  expectedHeader = "var " <> iv <> " int64 = " <> ivLoop
  goTop = case _ of
    GoRaw { text } ->
      let t = String.trim text
      in t == expectedHeader
           || (not (rawMentionsWord ivLoop t)
                && (String.stripPrefix (Pattern "_ = ") t /= Nothing
                      || not (rawCouldMutateOrAddr t && rawMentionsWord iv t)))
    GoMutate lhs rhs | lhs == ivLoop -> not (mentionsVar ivLoop rhs)
    GoMutate lhs rhs -> not (rawMentionsWord ivLoop lhs) && not (rawMentionsWord iv lhs) && goExpr rhs
    GoBlock ss -> Array.all goTop ss
    GoIfElse c y n -> goExpr c && Array.all goTop y && Array.all goTop n
    -- Fail closed if nested loops or closures mention ivLoop
    GoFor _ ss -> not (Array.any (mentionsVar ivLoop) ss)
    GoForRange h ss -> not (rawMentionsWord ivLoop h) && not (Array.any (mentionsVar ivLoop) ss)
    GoFuncBlock _ ss _ -> not (Array.any (mentionsVar ivLoop) ss)
    GoFuncLit _ ss ret _ -> not (Array.any (mentionsVar ivLoop) ss) && not (mentionsVar ivLoop ret)
    other -> goExpr other

  goExpr e = not (mentionsVar ivLoop e)

hoistInvariantIntMuls
  :: String
  -> LoopInfo
  -> (String -> String)
  -> (String -> Boolean)
  -> Array GoExpr
  -> { decls :: Array GoExpr, hoistedSet :: Set String, stmts :: Array GoExpr }
hoistInvariantIntMuls label info resolveRoot isInvariantRoot stmts =
  let
    isInvVar v =
      let r = resolveRoot v
      in isInvariantRoot r && not (Set.member r info.declared)

    collectPairs acc = case _ of
      GoCall (GoSelector (GoVar "gopurs_runtime") "IntMul") [ GoVar a, GoVar b ]
        | isInvVar a && isInvVar b ->
            let pair = Tuple (resolveRoot a) (resolveRoot b)
            in if Array.elem pair acc then acc else Array.snoc acc pair
      GoBlock ss -> foldl collectPairs acc ss
      GoIfElse c y n -> foldl collectPairs (foldl collectPairs (collectPairs acc c) y) n
      GoAssign _ e -> collectPairs acc e
      GoMutate _ e -> collectPairs acc e
      GoReturn e -> collectPairs acc e
      GoCall fn args -> foldl collectPairs (collectPairs acc fn) args
      GoBinOp _ l r -> collectPairs (collectPairs acc l) r
      GoPrefixOp _ e -> collectPairs acc e
      GoIndex e i -> collectPairs (collectPairs acc e) i
      GoSelector e _ -> collectPairs acc e
      GoStructValue _ _ args -> foldl collectPairs acc args
      GoRecordDict _ ps -> foldl (\a (Tuple _ e) -> collectPairs a e) acc ps
      GoRecordUpdateNative _ o ps -> foldl (\a (Tuple _ e) -> collectPairs a e) (collectPairs acc o) ps
      -- Do not descend into nested loops or closures
      GoFor _ _ -> acc
      GoForRange _ _ -> acc
      GoFuncBlock _ _ _ -> acc
      GoFuncLit _ _ _ _ -> acc
      _ -> acc

    pairs = foldl collectPairs [] stmts
  in
    if Array.null pairs then { decls: [], hoistedSet: Set.empty, stmts }
    else
      let
        pairMap = Map.fromFoldable $ Array.mapWithIndex
          (\i p -> Tuple p ("__st_licm_" <> label <> "_" <> show i))
          pairs
        decls = Array.concat $ Array.mapWithIndex
          (\i (Tuple aR bR) ->
            let v = "__st_licm_" <> label <> "_" <> show i
            in [ GoAssign v (GoCall (GoSelector (GoVar "gopurs_runtime") "IntMul") [ GoVar aR, GoVar bR ])
               , rawGo ("_ = " <> v)
               ])
          pairs
        hoistedSet = Set.fromFoldable (Map.values pairMap)
        rep = case _ of
          GoCall (GoSelector (GoVar "gopurs_runtime") "IntMul") [ GoVar a, GoVar b ]
            | isInvVar a && isInvVar b ->
                case Map.lookup (Tuple (resolveRoot a) (resolveRoot b)) pairMap of
                  Just v -> GoVar v
                  Nothing -> GoCall (GoSelector (GoVar "gopurs_runtime") "IntMul") [ GoVar a, GoVar b ]
          GoBlock ss -> GoBlock (map rep ss)
          GoIfElse c y n -> GoIfElse (rep c) (map rep y) (map rep n)
          GoAssign k e -> GoAssign k (rep e)
          GoMutate k e -> GoMutate k (rep e)
          GoReturn e -> GoReturn (rep e)
          GoCall fn args -> GoCall (rep fn) (map rep args)
          GoBinOp op l r -> GoBinOp op (rep l) (rep r)
          GoPrefixOp op e -> GoPrefixOp op (rep e)
          GoIndex e i -> GoIndex (rep e) (rep i)
          GoSelector e f -> GoSelector (rep e) f
          GoStructValue n tys args -> GoStructValue n tys (map rep args)
          GoRecordDict ty ps -> GoRecordDict ty (map (map rep) ps)
          GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (rep o) (map (map rep) ps)
          other -> other
      in { decls, hoistedSet, stmts: map rep stmts }

collectImmutableLocals :: LoopInfo -> Array GoExpr -> Map String GoExpr
collectImmutableLocals info stmts =
  let
    step st = case _ of
      GoAssign v rhs ->
        if Set.member v st.seen || Map.member v info.mutates then
          st { poisoned = Set.insert v st.poisoned }
        else
          st { seen = Set.insert v st.seen, exprs = Map.insert v rhs st.exprs }
      GoBlock ss -> foldl step st ss
      GoIfElse _ y n -> foldl step (foldl step st y) n
      GoFor _ _ -> st
      GoForRange _ _ -> st
      GoFuncBlock _ _ _ -> st
      GoFuncLit _ _ _ _ -> st
      _ -> st
    res = foldl step { seen: Set.empty, poisoned: Set.empty, exprs: Map.empty } stmts
  in foldl (\m v -> Map.delete v m) res.exprs (Set.toUnfoldable res.poisoned :: Array String)

matchSafeNativeIndex :: GoExpr -> Maybe SafeIndexSite
matchSafeNativeIndex = case _ of
  GoCall
    (GoFuncLit []
      [ GoAssign "arrayIndex_value" (GoVar arrArg)
      , GoAssign arrSrc (GoVar "arrayIndex_value")
      , GoIfElse
          (GoBinOp "<"
            (GoCall (GoVar "uint64") [ GoVar idxArg ])
            (GoCall (GoVar "uint64") [ GoCall (GoVar "len") [ GoRaw { text: arrSrc1 } ] ]))
          [ GoReturn
              (GoStructValue "Data.Maybe.Maybe" [ slotTy, TypeBool ]
                [ GoIndex (GoRaw { text: arrSrc2 }) (GoVar idxArg1), GoRaw { text: "true" } ])
          ]
          []
      ]
      (GoStructValue "Data.Maybe.Maybe" [ slotTy1, TypeBool ] [ zeroExpr, GoRaw { text: "false" } ])
      maybeTy)
    []
    | arrSrc1 == arrSrc
    , arrSrc2 == ("(" <> arrSrc <> ")")
    , idxArg1 == idxArg
    , slotTy == slotTy1 ->
        Just { arrArg, idxArg, arrSrc, slotTy, zeroExpr, maybeTy }
  _ -> Nothing

analyzeAffineIdx
  :: CountedIV
  -> (String -> String)
  -> (String -> Boolean)
  -> Map String GoExpr
  -> GoExpr
  -> Maybe AffineIdx
analyzeAffineIdx civ resolveRoot isInv localExprs = go 0
  where
  okOff o = o >= (-16) && o <= 16

  resolveInvVar v =
    case Map.lookup v localExprs of
      Just (GoVar u) -> resolveInvVar u
      _ ->
        let r = resolveRoot v
        in if isInv r && r /= civ.ivLoop && v /= civ.iv then Just r else Nothing

  go depth expr
    | depth > 8 = Nothing
    | otherwise = case expr of
        GoVar v
          | v == civ.iv -> Just { base: Nothing, offset: 0 }
          | otherwise -> case Map.lookup v localExprs of
              Just rhs -> go (depth + 1) rhs
              Nothing -> Nothing
        GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ a, b ] -> combineAdd (depth + 1) a b
        GoBinOp "+" a b -> combineAdd (depth + 1) a b
        GoCall (GoSelector (GoVar "gopurs_runtime") "IntSub") [ a, b ] -> combineSub (depth + 1) a b
        GoBinOp "-" a b -> combineSub (depth + 1) a b
        _ -> Nothing

  combineAdd d a b = case intLitOf b of
    Just c -> do
      aff <- go d a
      let o = aff.offset + c
      if okOff o then Just (aff { offset = o }) else Nothing
    Nothing -> case intLitOf a of
      Just c -> do
        aff <- go d b
        let o = aff.offset + c
        if okOff o then Just (aff { offset = o }) else Nothing
      Nothing -> case go d a, b of
        Just { base: Nothing, offset }, GoVar bv ->
          case resolveInvVar bv of
            Just bRoot -> Just { base: Just bRoot, offset }
            Nothing -> Nothing
        _, _ -> case a, go d b of
          GoVar av, Just { base: Nothing, offset } ->
            case resolveInvVar av of
              Just aRoot -> Just { base: Just aRoot, offset }
              Nothing -> Nothing
          _, _ -> Nothing

  combineSub d a b = case intLitOf b of
    Just c -> do
      aff <- go d a
      let o = aff.offset - c
      if okOff o then Just (aff { offset = o }) else Nothing
    Nothing -> Nothing

analyzeInvariantIdx
  :: CountedIV
  -> (String -> String)
  -> (String -> Boolean)
  -> Map String GoExpr
  -> GoExpr
  -> Maybe GoExpr
analyzeInvariantIdx civ resolveRoot isInv localExprs = go 0
  where
  go depth expr
    | depth > 8 = Nothing
    | otherwise = case expr of
        GoInt n -> Just (GoInt n)
        GoCall (GoVar "int64") [ GoInt n ] -> Just (GoCall (GoVar "int64") [ GoInt n ])
        GoVar v
          | v == civ.iv || v == civ.ivLoop -> Nothing
          | otherwise -> case Map.lookup v localExprs of
              Just rhs -> go (depth + 1) rhs
              Nothing ->
                let r = resolveRoot v
                in if isInv r && r /= civ.ivLoop then Just (GoVar r) else Nothing
        GoCall (GoSelector (GoVar "gopurs_runtime") m) [ a, b ]
          | m == "IntAdd" || m == "IntSub" || m == "IntMul" -> do
              a' <- go (depth + 1) a
              b' <- go (depth + 1) b
              pure (GoCall (GoSelector (GoVar "gopurs_runtime") m) [ a', b' ])
        GoBinOp op a b
          | op == "+" || op == "-" -> do
              a' <- go (depth + 1) a
              b' <- go (depth + 1) b
              pure (GoBinOp op a' b')
        _ -> Nothing

type InvIndexEntry =
  { key :: Tuple String GoExpr
  , arrRoot :: String
  , invIdx :: GoExpr
  , site :: SafeIndexSite
  }

collectAffineAndInvSites
  :: CountedIV
  -> (String -> String)
  -> (String -> Boolean)
  -> Map String String
  -> Set String
  -> Map String GoExpr
  -> Array GoExpr
  -> { affineGroups :: Map (Tuple String (Maybe String)) { minOff :: Int, maxOff :: Int, isInt64 :: Boolean }
     , invIndexes :: Array InvIndexEntry
     , stridedSites :: Array StridedSite
     }
collectAffineAndInvSites civ resolveRoot isInv hoistedKinds hoistedVars localExprs =
  foldl go { affineGroups: Map.empty, invIndexes: [], stridedSites: [] }
  where
  addAffine sliceVar base offset isI64 acc =
    let
      k = Tuple sliceVar base
      upd = case _ of
        Nothing -> Just { minOff: offset, maxOff: offset, isInt64: isI64 }
        Just cur -> Just { minOff: min cur.minOff offset, maxOff: max cur.maxOff offset, isInt64: cur.isInt64 && isI64 }
    in acc { affineGroups = Map.alter upd k acc.affineGroups }

  addStrided site acc =
    if Array.elem site acc.stridedSites then acc
    else acc { stridedSites = Array.snoc acc.stridedSites site }

  addInvIndex arrRoot invIdx site acc =
    let k = Tuple arrRoot invIdx
    in if Array.any (\e -> e.key == k) acc.invIndexes then acc
       else acc { invIndexes = Array.snoc acc.invIndexes { key: k, arrRoot, invIdx, site } }

  go acc = case _ of
    GoIfElse (GoRaw { text }) yes no ->
      let
        acc1 = case matchHoistedBoundsTop text of
          Just (Tuple idxVar hVar) | Set.member hVar hoistedVars ->
            let isI64 = Map.lookup hVar hoistedKinds == Just "gopurs_runtime.STArrayInts"
            in case analyzeAffineIdx civ resolveRoot isInv localExprs (GoVar idxVar) of
              Just aff -> addAffine hVar aff.base aff.offset isI64 acc
              Nothing -> case analyzeStridedIdx civ resolveRoot isInv localExprs (GoVar idxVar) of
                Just st -> addStrided (st { sliceVar = hVar }) acc
                Nothing -> acc
          _ -> acc
      in foldl go (foldl go acc1 yes) no
    GoIfElse _ yes no -> foldl go (foldl go acc yes) no
    GoAssign _ rhs -> case matchSafeNativeIndex rhs of
      Just site ->
        let arrRoot = resolveRoot site.arrArg
            isI64 = site.slotTy == TypeInt64
        in if not (isInv arrRoot) then acc
           else case analyzeAffineIdx civ resolveRoot isInv localExprs (GoVar site.idxArg) of
             Just aff -> addAffine arrRoot aff.base aff.offset isI64 acc
             Nothing -> case analyzeInvariantIdx civ resolveRoot isInv localExprs (GoVar site.idxArg) of
               Just invIdx -> addInvIndex arrRoot invIdx site acc
               Nothing -> acc
      Nothing -> acc
    GoBlock ss -> foldl go acc ss
    -- Do not descend into nested loops or closures
    GoFor _ _ -> acc
    GoForRange _ _ -> acc
    GoFuncBlock _ _ _ -> acc
    GoFuncLit _ _ _ _ -> acc
    _ -> acc

analyzeStridedIdx
  :: CountedIV
  -> (String -> String)
  -> (String -> Boolean)
  -> Map String GoExpr
  -> GoExpr
  -> Maybe StridedSite
analyzeStridedIdx civ resolveRoot isInv localExprs = go 0
  where
  resolveInvVar v =
    case Map.lookup v localExprs of
      Just (GoVar u) -> resolveInvVar u
      _ ->
        let r = resolveRoot v
        in if isInv r && r /= civ.ivLoop && v /= civ.iv then Just r else Nothing

  matchScaled d expr = case expr of
    GoVar v -> case Map.lookup v localExprs of
      Just rhs | d < 6 -> matchScaled (d + 1) rhs
      _ -> Nothing
    GoCall (GoSelector (GoVar "gopurs_runtime") "IntMul") [ a, b ] -> matchMulPair a b
    GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoBinOp "*" a b ] ] -> matchMulPair a b
    GoBinOp "*" a b -> matchMulPair a b
    _ -> Nothing

  matchMulPair a b = case analyzeAffineIdx civ resolveRoot isInv localExprs a, b of
    Just { base: Nothing, offset }, GoVar sv ->
      map (\stride -> { sliceVar: "", stride, off: offset, col: Nothing }) (resolveInvVar sv)
    _, _ -> case a, analyzeAffineIdx civ resolveRoot isInv localExprs b of
      GoVar sv, Just { base: Nothing, offset } ->
        map (\stride -> { sliceVar: "", stride, off: offset, col: Nothing }) (resolveInvVar sv)
      _, _ -> Nothing

  go d expr
    | d > 8 = Nothing
    | otherwise = case expr of
        GoVar v -> case Map.lookup v localExprs of
          Just rhs -> go (d + 1) rhs
          Nothing -> Nothing
        GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ a, b ] -> matchAdd d a b
        GoBinOp "+" a b -> matchAdd d a b
        _ -> matchScaled d expr

  matchAdd d a b = case matchScaled (d + 1) a, b of
    Just st, GoVar cv -> map (\c -> st { col = Just c }) (resolveInvVar cv)
    _, _ -> case a, matchScaled (d + 1) b of
      GoVar cv, Just st -> map (\c -> st { col = Just c }) (resolveInvVar cv)
      _, _ -> Nothing

buildStridedGuards :: CountedIV -> String -> StridedPlan -> Array String
buildStridedGuards civ hiExcl p =
  let
    hiIv = "(" <> hiExcl <> " - 1)" <> formatOffset p.off
    hiIdx = "(" <> hiIv <> ") * " <> p.stride <> case p.col of
      Just c -> " + " <> c
      Nothing -> ""
  in
    [ p.stride <> " >= 0"
    , p.stride <> " <= 2147483647"
    ]
      <> (case p.col of
            Just c -> [ c <> " >= 0", c <> " <= 2147483647" ]
            Nothing -> [])
      <> (if p.off < 0 then [ civ.ivLoop <> " >= " <> show (-p.off) ] else [])
      <> [ hiIdx <> " <= 2147483647"
         , hiIdx <> " < int64(len(" <> p.sliceVar <> "))"
         ]

buildStridedInit :: CountedIV -> StridedPlan -> Array GoExpr
buildStridedInit civ p =
  let
    initIdx = "(" <> civ.ivLoop <> formatOffset p.off <> ") * " <> p.stride <> case p.col of
      Just c -> " + " <> c
      Nothing -> ""
  in
    [ rawGo (p.strVar <> " := " <> initIdx)
    , rawGo ("_ = " <> p.strVar)
    ]

insertStridedIncrements :: String -> Array StridedPlan -> Array GoExpr -> Array GoExpr
insertStridedIncrements label plans = goArray
  where
  incStmts = map (\p -> GoMutate p.strVar (GoBinOp "+" (GoVar p.strVar) (GoVar p.stride))) plans
  goArray ss = Array.concatMap goStmt ss
  goStmt = case _ of
    GoContinue lbl | lbl == label -> incStmts <> [ GoContinue lbl ]
    GoBlock ss -> [ GoBlock (goArray ss) ]
    GoIfElse c y n -> [ GoIfElse c (goArray y) (goArray n) ]
    -- Do not descend into nested loops or closures
    other -> [ other ]

formatOffset :: Int -> String
formatOffset o
  | o > 0 = " + " <> show o
  | o < 0 = " - " <> show (-o)
  | otherwise = ""

buildPlanGuards :: CountedIV -> String -> SubSlicePlan -> Array String
buildPlanGuards civ hiExcl p =
  let
    maxPos = if p.maxOff > 0 then p.maxOff else 0
  in case p.base of
    Nothing ->
      (if p.minOff < 0 then [ civ.ivLoop <> " >= " <> show (-p.minOff) ] else [])
        <> [ hiExcl <> formatOffset p.maxOff <> " <= int64(len(" <> p.sliceVar <> "))" ]
    Just baseRoot ->
      [ baseRoot <> " >= 0"
      , baseRoot <> " <= " <> show (2147483647 - maxPos) <> " - " <> hiExcl
      ]
        <> (if p.minOff < 0 then [ baseRoot <> " + " <> civ.ivLoop <> " >= " <> show (-p.minOff) ] else [])
        <> [ baseRoot <> " + " <> hiExcl <> formatOffset p.maxOff <> " <= int64(len(" <> p.sliceVar <> "))" ]

buildSubSliceExpr :: String -> String -> SubSlicePlan -> String
buildSubSliceExpr hiExcl ivStartExpr p =
  if p.minOff >= 0 then
    case p.base of
      Nothing -> p.sliceVar <> "[:" <> hiExcl <> formatOffset p.maxOff <> "]"
      Just b -> p.sliceVar <> "[" <> b <> " : " <> b <> " + " <> hiExcl <> formatOffset p.maxOff <> "]"
  else
    let
      basePrefix = case p.base of
        Nothing -> ""
        Just b -> b <> " + "
      lo = basePrefix <> ivStartExpr <> formatOffset p.minOff
      hi = basePrefix <> hiExcl <> formatOffset p.maxOff
    in p.sliceVar <> "[" <> lo <> " : " <> hi <> "]"

buildSubSliceDecl :: CountedIV -> String -> String -> SubSlicePlan -> Array GoExpr
buildSubSliceDecl _ hiExcl ivStartVar p =
  [ rawGo (p.subVar <> " := " <> buildSubSliceExpr hiExcl ivStartVar p)
  , rawGo ("_ = " <> p.subVar)
  ]

buildInvSafeIndexDecl :: String -> String -> GoExpr -> SafeIndexSite -> GoExpr
buildInvSafeIndexDecl vName arrRoot invIdx site =
  let
    idxTmp = vName <> "_i"
    inBounds = GoBinOp "<"
      (GoCall (GoVar "uint64") [ GoVar idxTmp ])
      (GoCall (GoVar "uint64") [ GoCall (GoVar "len") [ GoVar arrRoot ] ])
    justRet = GoStructValue "Data.Maybe.Maybe" [ site.slotTy, TypeBool ]
      [ GoIndex (GoVar arrRoot) (GoVar idxTmp), rawGo "true" ]
    nothingRet = GoStructValue "Data.Maybe.Maybe" [ site.slotTy, TypeBool ]
      [ site.zeroExpr, rawGo "false" ]
  in
    GoAssign vName
      (GoCall
        (GoFuncLit []
          [ GoAssign idxTmp invIdx
          , GoIfElse inBounds [ GoReturn justRet ] []
          ]
          nothingRet
          site.maybeTy)
        [])

subIdxAst :: CountedIV -> String -> SubSlicePlan -> Int -> GoExpr
subIdxAst civ ivStartVar p offset
  | p.minOff >= 0 =
      if offset == 0 then GoVar civ.iv
      else GoBinOp "+" (GoVar civ.iv) (GoInt offset)
  | otherwise =
      let
        delta = offset - p.minOff
        rel = GoBinOp "-" (GoVar civ.iv) (GoVar ivStartVar)
      in if delta == 0 then rel else GoBinOp "+" rel (GoInt delta)

subIdxText :: CountedIV -> String -> SubSlicePlan -> Int -> String
subIdxText civ ivStartVar p offset
  | p.minOff >= 0 =
      if offset == 0 then civ.iv
      else civ.iv <> "+" <> show offset
  | otherwise =
      let delta = offset - p.minOff
      in if delta == 0 then civ.iv <> "-" <> ivStartVar
         else "(" <> civ.iv <> "-" <> ivStartVar <> ")+" <> show delta

rewriteCountedBody
  :: CountedIV
  -> (String -> String)
  -> (String -> Boolean)
  -> Set String
  -> Map String GoExpr
  -> Map (Tuple String (Maybe String)) SubSlicePlan
  -> Map StridedSite StridedPlan
  -> Array (Tuple (Tuple String GoExpr) String)
  -> String
  -> Array GoExpr
  -> { stmts :: Array GoExpr, knownJust :: Set String }
rewriteCountedBody civ resolveRoot isInv hoistedVars localExprs planMap stridedMap invIdxPairs ivStartVar = goArray
  where
  goArray ss = foldl
    (\acc s ->
      let r = goStmt s
      in { stmts: Array.snoc acc.stmts r.stmt, knownJust: Set.union acc.knownJust r.knownJust })
    { stmts: [], knownJust: Set.empty }
    ss

  replaceHoistedAccess oldStr newStr = rep
    where
    pat = Pattern oldStr
    repl = Replacement newStr
    rep = case _ of
      GoRaw r -> GoRaw (r { text = String.replaceAll pat repl r.text })
      GoMutate lhs rhs -> GoMutate (String.replaceAll pat repl lhs) (rep rhs)
      GoAssign lhs rhs -> GoAssign lhs (rep rhs)
      GoBlock ss -> GoBlock (map rep ss)
      GoIfElse c y n -> GoIfElse (rep c) (map rep y) (map rep n)
      GoCall fn args -> GoCall (rep fn) (map rep args)
      GoReturn e -> GoReturn (rep e)
      other -> other

  goStmt = case _ of
    GoIfElse cond@(GoRaw { text }) yes no ->
      case matchHoistedBoundsTop text of
        Just (Tuple idxVar hVar) | Set.member hVar hoistedVars ->
          case analyzeAffineIdx civ resolveRoot isInv localExprs (GoVar idxVar) of
            Just aff ->
              case Map.lookup (Tuple hVar aff.base) planMap of
                Just plan ->
                  let
                    oldAcc = hVar <> "[" <> idxVar <> "]"
                    newAcc = plan.subVar <> "[" <> subIdxText civ ivStartVar plan aff.offset <> "]"
                    yes' = map (replaceHoistedAccess oldAcc newAcc) yes
                    ry = goArray yes'
                  in { stmt: GoBlock ry.stmts, knownJust: ry.knownJust }
                Nothing ->
                  let ry = goArray yes
                      rn = goArray no
                  in { stmt: GoIfElse cond ry.stmts rn.stmts, knownJust: Set.union ry.knownJust rn.knownJust }
            Nothing ->
              case analyzeStridedIdx civ resolveRoot isInv localExprs (GoVar idxVar) of
                Just st ->
                  case Map.lookup (st { sliceVar = hVar }) stridedMap of
                    Just sp ->
                      let
                        oldAcc = hVar <> "[" <> idxVar <> "]"
                        newAcc = hVar <> "[" <> sp.strVar <> "]"
                        yes' = map (replaceHoistedAccess oldAcc newAcc) yes
                        ry = goArray yes'
                      in { stmt: GoBlock ry.stmts, knownJust: ry.knownJust }
                    Nothing ->
                      let ry = goArray yes
                          rn = goArray no
                      in { stmt: GoIfElse cond ry.stmts rn.stmts, knownJust: Set.union ry.knownJust rn.knownJust }
                Nothing ->
                  let ry = goArray yes
                      rn = goArray no
                  in { stmt: GoIfElse cond ry.stmts rn.stmts, knownJust: Set.union ry.knownJust rn.knownJust }
        _ ->
          let ry = goArray yes
              rn = goArray no
          in { stmt: GoIfElse cond ry.stmts rn.stmts, knownJust: Set.union ry.knownJust rn.knownJust }
    GoIfElse c y n ->
      let ry = goArray y
          rn = goArray n
      in { stmt: GoIfElse c ry.stmts rn.stmts, knownJust: Set.union ry.knownJust rn.knownJust }
    GoAssign resVar rhs -> case matchSafeNativeIndex rhs of
      Just site ->
        let arrRoot = resolveRoot site.arrArg
        in if not (isInv arrRoot) then { stmt: GoAssign resVar rhs, knownJust: Set.empty }
           else case analyzeAffineIdx civ resolveRoot isInv localExprs (GoVar site.idxArg) of
             Just aff ->
               case Map.lookup (Tuple arrRoot aff.base) planMap of
                 Just plan ->
                   let
                     elemExpr = GoIndex (GoVar plan.subVar) (subIdxAst civ ivStartVar plan aff.offset)
                     justVal = GoStructValue "Data.Maybe.Maybe" [ site.slotTy, TypeBool ] [ elemExpr, rawGo "true" ]
                   in { stmt: GoAssign resVar justVal, knownJust: Set.singleton resVar }
                 Nothing -> { stmt: GoAssign resVar rhs, knownJust: Set.empty }
             Nothing -> case analyzeInvariantIdx civ resolveRoot isInv localExprs (GoVar site.idxArg) of
               Just invIdx -> case Array.find (\p -> fst p == Tuple arrRoot invIdx) invIdxPairs of
                 Just (Tuple _ invVar) -> { stmt: GoAssign resVar (GoVar invVar), knownJust: Set.singleton resVar }
                 Nothing -> { stmt: GoAssign resVar rhs, knownJust: Set.empty }
               Nothing -> { stmt: GoAssign resVar rhs, knownJust: Set.empty }
      Nothing -> { stmt: GoAssign resVar rhs, knownJust: Set.empty }
    GoBlock ss ->
      let rs = goArray ss
      in { stmt: GoBlock rs.stmts, knownJust: rs.knownJust }
    other -> { stmt: other, knownJust: Set.empty }

foldKnownJustBranches :: Set String -> Array GoExpr -> Array GoExpr
foldKnownJustBranches knownJust
  | Set.isEmpty knownJust = identity
  | otherwise = map go
  where
  matchV1 = case _ of
    GoSelector (GoVar v) "V1" -> Just v
    GoStructAccess (GoVar v) "V1" -> Just v
    GoConstructorAccess (GoVar v) _ _ 1 _ -> Just v
    _ -> Nothing

  matchRawNotV1 t = do
    let s = String.trim t
    inner <- case String.stripPrefix (Pattern "(!") s of
      Just r -> String.stripSuffix (Pattern ".V1)") r
      Nothing -> do
        r <- String.stripPrefix (Pattern "!") s
        String.stripSuffix (Pattern ".V1") r
    if isSimpleIdent inner then Just inner else Nothing

  matchRawV1 t = do
    let s = String.trim t
    inner <- case String.stripPrefix (Pattern "(") s of
      Just r -> String.stripSuffix (Pattern ".V1)") r
      Nothing -> String.stripSuffix (Pattern ".V1") s
    if isSimpleIdent inner then Just inner else Nothing

  go = case _ of
    GoIfElse (GoPrefixOp "!" inner) yes justBr ->
      case matchV1 inner of
        Just v | Set.member v knownJust -> GoBlock (map go justBr)
        _ -> GoIfElse (GoPrefixOp "!" inner) (map go yes) (map go justBr)
    GoIfElse (GoRaw r) yes no ->
      case matchRawNotV1 r.text of
        Just v | Set.member v knownJust -> GoBlock (map go no)
        _ -> case matchRawV1 r.text of
          Just v | Set.member v knownJust -> GoBlock (map go yes)
          _ -> GoIfElse (GoRaw r) (map go yes) (map go no)
    GoIfElse cond yes no ->
      case matchV1 cond of
        Just v | Set.member v knownJust -> GoBlock (map go yes)
        _ -> GoIfElse cond (map go yes) (map go no)
    GoBlock ss -> GoBlock (map go ss)
    other -> other

-- Drop pure single-use dead local definitions left behind after affine/strided
-- index rewriting (crucially including dead `r.IntMul(...)` calls whose
-- `//go:noinline IntMulSlow` prevents Go from dead-code-eliminating them).
pruneDeadPureLoopAssigns :: Array GoExpr -> Array GoExpr
pruneDeadPureLoopAssigns = iterate 4
  where
  iterate n ss
    | n <= 0 = ss
    | otherwise =
        let
          declared = collectAssigns ss
          used = collectUses ss
          dead = Set.difference declared used
        in
          if Set.isEmpty dead then ss
          else
            let ss' = dropDead dead ss
            in iterate (n - 1) ss'

  isPureRhs = case _ of
    GoVar _ -> true
    GoInt _ -> true
    GoBinOp _ l r -> isPureRhs l && isPureRhs r
    GoPrefixOp _ e -> isPureRhs e
    GoCall (GoVar fn) args | Set.member fn resizeFreeBuiltins -> Array.all isPureRhs args
    GoCall (GoSelector (GoVar "gopurs_runtime") m) args
      | m == "IntAdd" || m == "IntSub" || m == "IntMul" || m == "IntMulSlow"
          || m == "IntNegate" || m == "IntBitAnd" || m == "IntBitOr" || m == "IntBitXor"
          || m == "IntShl" || m == "IntShr" || m == "IntZshr" ->
          Array.all isPureRhs args
    _ -> false

  isDeadIndexTemp v =
    String.stripPrefix (Pattern "__inlEff_idx_") v /= Nothing
      || String.stripPrefix (Pattern "__inlEff_arr_") v /= Nothing
      || String.stripPrefix (Pattern "__stPkIdx_") v /= Nothing
      || String.stripPrefix (Pattern "__stPkArr_") v /= Nothing
      || String.stripPrefix (Pattern "__stPoIdx_") v /= Nothing
      || String.stripPrefix (Pattern "__stPoArr_") v /= Nothing
      || String.stripPrefix (Pattern "arrayIndex_arg_") v /= Nothing

  collectAssigns = foldl goA Set.empty
    where
    goA acc = case _ of
      GoAssign v rhs | isSimpleIdent v && isDeadIndexTemp v && isPureRhs rhs -> Set.insert v acc
      GoBlock ss -> foldl goA acc ss
      GoIfElse _ y n -> foldl goA (foldl goA acc y) n
      _ -> acc

  collectUses = foldl goU Set.empty
    where
    addRawWords txt acc =
      let
        isWordChar c = (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
        -- Split on non-word characters by scanning code units via String.split isn't needed;
        -- instead check against assigned candidates in `dropDead` or collect raw text.
        _ = isWordChar
      in Set.insert ("__RAW__:" <> txt) acc
    goU acc = case _ of
      GoVar v -> Set.insert v acc
      GoAssign _ rhs -> goU acc rhs
      GoMutate lhs rhs -> goU (addRawWords lhs acc) rhs
      GoRaw { text } ->
        let t = String.trim text
        in case String.stripPrefix (Pattern "_ = ") t of
          Just v | isSimpleIdent (String.trim v) -> acc
          _ -> addRawWords t acc
      GoBlock ss -> foldl goU acc ss
      GoIfElse c y n -> foldl goU (foldl goU (goU acc c) y) n
      GoFor _ ss -> foldl goU acc ss
      GoForRange h ss -> foldl goU (addRawWords h acc) ss
      GoReturn e -> goU acc e
      GoCall fn args -> foldl goU (goU acc fn) args
      GoTypeApply f _ -> goU acc f
      GoSelector e _ -> goU acc e
      GoStructAccess e _ -> goU acc e
      GoRecordFieldAccess e _ -> goU acc e
      GoRecordAccess e _ -> goU acc e
      GoRecordAccessStatic e _ _ -> goU acc e
      GoConstructor _ _ _ args -> foldl goU acc args
      GoConstructorDict _ args -> foldl goU acc args
      GoConstructorAccess e _ _ _ _ -> goU acc e
      GoBoxStructPointer _ e -> goU acc e
      GoBoxIntArray e -> goU acc e
      GoUnboxIntArray e -> goU acc e
      GoFreshFilterArray e -> goU acc e
      GoStructValue _ _ args -> foldl goU acc args
      GoRecordDict _ ps -> foldl (\a (Tuple _ e) -> goU a e) acc ps
      GoRecordUpdateNative _ o ps -> foldl (\a (Tuple _ e) -> goU a e) (goU acc o) ps
      GoRecordUpdateDict o ps -> foldl (\a (Tuple _ e) -> goU a e) (goU acc o) ps
      GoRecordUpdateStatic o _ u1 u2 -> foldl (\a (Tuple _ e) -> goU a e) (foldl (\a (Tuple _ e) -> goU a e) (goU acc o) u1) u2
      GoBinOp _ l r -> goU (goU acc l) r
      GoPrefixOp _ e -> goU acc e
      GoTypeAssertion e _ -> goU acc e
      GoIndex e i -> goU (goU acc e) i
      GoFuncBlock _ ss _ -> foldl goU acc ss
      GoFuncLit _ ss ret _ -> goU (foldl goU acc ss) ret
      GoIIFE _ b bd -> goU (goU acc b) bd
      GoLetRec bs bd -> goU (foldl (\a (Tuple _ e) -> goU a e) acc bs) bd
      GoBranch bs d -> goU (foldl (\a (Tuple c v) -> goU (goU a c) v) acc bs) d
      _ -> acc

  dropDead deadCandidates ss =
    let
      rawTexts = Array.mapMaybe
        (\u -> String.stripPrefix (Pattern "__RAW__:") u)
        (Set.toUnfoldable (collectUses ss) :: Array String)
      trulyDead = Set.filter (\v -> not (Array.any (rawMentionsWord v) rawTexts)) deadCandidates
      filterStmt = case _ of
        GoAssign v rhs | Set.member v trulyDead && isPureRhs rhs -> []
        GoRaw { text } ->
          case String.stripPrefix (Pattern "_ = ") (String.trim text) of
            Just v | Set.member (String.trim v) trulyDead -> []
            _ -> [ rawGo text ]
        GoBlock inner -> [ GoBlock (Array.concatMap filterStmt inner) ]
        GoIfElse c y n -> [ GoIfElse c (Array.concatMap filterStmt y) (Array.concatMap filterStmt n) ]
        other -> [ other ]
    in
      if Set.isEmpty trulyDead then ss
      else Array.concatMap filterStmt ss

-- Under `0 <= iv <= 2147483646`, `iv + 1 <= 2147483647` and `iv - 1 >= -1`,
-- so both `r.IntAdd(iv, 1)` and `r.IntSub(iv, 1)` are exact in signed int32.
unwrapUnitIVArith :: String -> String -> GoExpr -> GoExpr
unwrapUnitIVArith iv _ = go
  where
  go = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ GoVar v, one ]
      | v == iv && intLitOf one == Just 1 -> GoBinOp "+" (GoVar v) (GoInt 1)
    GoCall (GoSelector (GoVar "gopurs_runtime") "IntSub") [ GoVar v, one ]
      | v == iv && intLitOf one == Just 1 -> GoBinOp "-" (GoVar v) (GoInt 1)
    GoBlock ss -> GoBlock (map go ss)
    GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    GoReturn e -> GoReturn (go e)
    GoCall fn args -> GoCall (go fn) (map go args)
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoIndex e i -> GoIndex (go e) (go i)
    GoSelector e f -> GoSelector (go e) f
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    GoRecordDict ty ps -> GoRecordDict ty (map (map go) ps)
    GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (go o) (map (map go) ps)
    -- Do not descend into nested loops or closures
    other -> other

-- ---- Pass 6C-Range: SIMD-guarded Int32/Int21 range hoisting ----
-- Eliminates `guardedIntProduct` (`shift >= 32`) and `r.IntMul` slow paths inside
-- counted fast loops by guarding the exact read sub-slice(s) ONCE before the loop
-- with `gopurs_runtime.AllInt32(sub)` or `gopurs_runtime.AllInt21(sub)` (plus O(1)
-- scalar checks for hoisted invariant Maybe-Int reads). 100% sound even under
-- arbitrary wide int64 inputs or STArray aliasing.

type RangeOptResult =
  { rangeGuards :: Array String
  , invBeforeGuard :: Set String
  , stmts :: Array GoExpr
  }

type Int21Deps =
  { subs :: Set String
  , invs :: Set String
  }

optimizeLoopIntRangeMuls
  :: CountedIV
  -> String
  -> Map String String
  -> Array SubSlicePlan
  -> Array { key :: Tuple String GoExpr, varName :: String, slotTy :: GoType, decl :: GoExpr }
  -> Array GoExpr
  -> RangeOptResult
optimizeLoopIntRangeMuls civ hiExcl hoistedKinds plans invIdxEntries stmts =
  let
    noOp = { rangeGuards: [], invBeforeGuard: Set.empty, stmts }
    int64Subs :: Map String SubSlicePlan
    int64Subs = Map.fromFoldable (Array.mapMaybe (\p -> if p.isInt64 then Just (Tuple p.subVar p) else Nothing) plans)
    int64Invs :: Set String
    int64Invs = Set.fromFoldable (Array.mapMaybe (\e -> if e.slotTy == TypeInt64 then Just e.varName else Nothing) invIdxEntries)
    int64Hoisted :: Set String
    int64Hoisted = Set.fromFoldable
      (Array.mapMaybe (\(Tuple h k) -> if k == "gopurs_runtime.STArrayInts" then Just h else Nothing)
        (Map.toUnfoldable hoistedKinds :: Array (Tuple String String)))
  in
    if (Map.isEmpty int64Subs && Set.isEmpty int64Invs) || not (Array.any hasLoopRangeMul stmts) then
      noOp
    else
      let
        -- Collect local writes to check whether any int64 slice is mutated inside the loop
        uncondWrites = collectLoopLocalWrites stmts
        uncondInt32 = solveUncondInt32 civ.iv uncondWrites
        writeSafety = checkInt64SliceWrites int64Subs int64Hoisted uncondInt32 stmts
        canInt32 = writeSafety.allWritesInt32
        canInt21 = not writeSafety.hasAnyInt64Write
      in
        if not canInt32 && not canInt21 then noOp
        else
          let
            maybeSubMap = collectMaybeSubLocals int64Subs stmts
            invAliasMap = collectInvAliasLocals int64Invs stmts
            solved = solveLoopIntRanges civ.iv canInt32 canInt21 int64Subs invAliasMap maybeSubMap uncondWrites
            rewritten = rewriteLoopRangeMuls canInt32 canInt21 int64Subs invAliasMap maybeSubMap solved.v32 solved.v21 stmts
            used21Subs = rewritten.used21Subs
            used32Subs = Set.difference rewritten.used32Subs used21Subs
            used21Invs = rewritten.used21Invs
            sub21Guards = Array.mapMaybe
              (\sub -> map (\p -> "gopurs_runtime.AllInt21(" <> buildSubSliceExpr hiExcl civ.ivLoop p <> ")") (Map.lookup sub int64Subs))
              (Set.toUnfoldable used21Subs :: Array String)
            sub32Guards = Array.mapMaybe
              (\sub -> map (\p -> "gopurs_runtime.AllInt32(" <> buildSubSliceExpr hiExcl civ.ivLoop p <> ")") (Map.lookup sub int64Subs))
              (Set.toUnfoldable used32Subs :: Array String)
            inv21Guards = map
              (\iv -> "uint64(" <> iv <> ".V0 + (1<<21))>>22 == 0")
              (Set.toUnfoldable used21Invs :: Array String)
          in
            if rewritten.count == 0 then noOp
            else
              { rangeGuards: sub21Guards <> sub32Guards <> inv21Guards
              , invBeforeGuard: used21Invs
              , stmts: rewritten.stmts
              }

hasLoopRangeMul :: GoExpr -> Boolean
hasLoopRangeMul = go
  where
  isWideGuardedMul e = case matchGuardedMul e of
    Just g -> g.shift >= 32
    Nothing -> false

  go = case _ of
    e@(GoCall _ _) | isWideGuardedMul e -> true
    GoCall (GoSelector (GoVar "gopurs_runtime") "IntMul") [ _, _ ] -> true
    GoCall (GoFuncBlock [] ss _) [] -> Array.any go ss
    GoCall (GoFuncLit [] ss ret _) [] -> Array.any go ss || go ret
    GoBlock ss -> Array.any go ss
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    GoReturn e -> go e
    GoCall fn args -> go fn || Array.any go args
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ e -> go e
    GoIndex e i -> go e || go i
    GoSelector e _ -> go e
    GoStructAccess e _ -> go e
    GoStructValue _ _ args -> Array.any go args
    GoRecordDict _ ps -> Array.any (go <<< snd) ps
    GoRecordUpdateNative _ o ps -> go o || Array.any (go <<< snd) ps
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    GoFor _ _ -> false
    GoForRange _ _ -> false
    _ -> false

collectLoopLocalWrites :: Array GoExpr -> { writes :: Map String (Array GoExpr), tainted :: Set String }
collectLoopLocalWrites = foldl go { writes: Map.empty, tainted: Set.empty }
  where
  addW v e st = st { writes = Map.alter (\m -> Just (Array.snoc (fromMaybe [] m) e)) v st.writes }
  go st = case _ of
    GoAssign v rhs -> addW v rhs st
    GoMutate lhs rhs ->
      case String.stripPrefix (Pattern "var ") lhs of
        Just rest ->
          case Array.index (String.split (Pattern " ") (String.trim rest)) 0 of
            Just v | isSimpleIdent v -> addW v rhs st
            _ -> st
        Nothing ->
          if isSimpleIdent lhs && lhs /= "_" then addW lhs rhs st
          else st
    GoBlock ss -> foldl go st ss
    GoIfElse _ y n -> foldl go (foldl go st y) n
    GoCall (GoFuncBlock [] ss _) [] -> foldl go st ss
    GoCall (GoFuncLit [] ss _ _) [] -> foldl go st ss
    GoCall _ args -> foldl go st args
    GoReturn e -> go st e
    GoRaw { text } ->
      let t = String.trim text
      in case String.stripPrefix (Pattern "var ") t of
        Just rest ->
          case String.split (Pattern " = ") rest of
            [ lhsPart, rhsPart ] ->
              case Array.index (String.split (Pattern " ") (String.trim lhsPart)) 0 of
                Just v | isSimpleIdent v ->
                  let r = String.trim rhsPart
                  in if isSimpleIdent r then addW v (GoVar r) st
                     else st { tainted = Set.insert v st.tainted }
                _ -> st
            _ -> st
        Nothing ->
          case String.split (Pattern " = ") t of
            [ lhsPart, rhsPart ] ->
              let l = String.trim lhsPart
              in if isSimpleIdent l && l /= "_" then addW l (rawGo (String.trim rhsPart)) st
                 else st
            _ -> st
    GoFor _ _ -> st
    GoForRange _ _ -> st
    GoFuncBlock _ _ _ -> st
    GoFuncLit _ _ _ _ -> st
    _ -> st

solveUncondInt32 :: String -> { writes :: Map String (Array GoExpr), tainted :: Set String } -> Set String
solveUncondInt32 iv { writes, tainted } =
  let
    keys = Array.filter (\v -> not (Set.member v tainted)) (Set.toUnfoldable (Map.keys writes) :: Array String)
    step cur =
      let
        next = foldl
          (\acc v ->
            let ws = fromMaybe [] (Map.lookup v writes)
            in if not (Array.null ws) && Array.all (isProvenInt32 (Set.map ScalarKey acc)) ws then Set.insert v acc
               else acc)
          cur
          keys
      in if Set.size next == Set.size cur then cur else step next
  in step (Set.singleton iv)

checkInt64SliceWrites
  :: Map String SubSlicePlan
  -> Set String
  -> Set String
  -> Array GoExpr
  -> { hasAnyInt64Write :: Boolean, allWritesInt32 :: Boolean }
checkInt64SliceWrites int64Subs int64Hoisted uncondInt32 =
  foldl go { hasAnyInt64Write: false, allWritesInt32: true }
  where
  isTargetSlice s = Map.member s int64Subs || Set.member s int64Hoisted
  provenKeys = Set.map ScalarKey uncondInt32

  sliceTargetOf lhs = case String.indexOf (Pattern "[") lhs of
    Just idx ->
      let base = String.trim (String.take idx lhs)
      in if isSimpleIdent base && isTargetSlice base then Just base else Nothing
    Nothing -> Nothing

  go st = case _ of
    GoMutate lhs rhs -> case sliceTargetOf lhs of
      Just _ ->
        { hasAnyInt64Write: true
        , allWritesInt32: st.allWritesInt32 && isProvenInt32 provenKeys rhs
        }
      Nothing -> st
    GoRaw { text } ->
      case String.split (Pattern " = ") (String.trim text) of
        [ lhsPart, _ ] -> case sliceTargetOf lhsPart of
          Just _ -> { hasAnyInt64Write: true, allWritesInt32: false }
          Nothing -> st
        _ -> st
    GoBlock ss -> foldl go st ss
    GoIfElse _ y n -> foldl go (foldl go st y) n
    GoCall (GoFuncBlock [] ss _) [] -> foldl go st ss
    GoCall (GoFuncLit [] ss _ _) [] -> foldl go st ss
    GoCall _ args -> foldl go st args
    GoReturn e -> go st e
    GoFor _ _ -> st
    GoForRange _ _ -> st
    GoFuncBlock _ _ _ -> st
    GoFuncLit _ _ _ _ -> st
    _ -> st

collectMaybeSubLocals :: Map String SubSlicePlan -> Array GoExpr -> Map String String
collectMaybeSubLocals int64Subs = foldl go Map.empty
  where
  go acc = case _ of
    GoAssign v (GoStructValue "Data.Maybe.Maybe" _ [ GoIndex (GoVar sub) _, GoRaw { text: "true" } ])
      | Map.member sub int64Subs -> Map.insert v sub acc
    GoBlock ss -> foldl go acc ss
    GoIfElse _ y n -> foldl go (foldl go acc y) n
    _ -> acc

collectInvAliasLocals :: Set String -> Array GoExpr -> Map String String
collectInvAliasLocals int64Invs stmts =
  let
    seed = Map.fromFoldable (map (\v -> Tuple v v) (Set.toUnfoldable int64Invs :: Array String))
    go acc = case _ of
      GoAssign v (GoVar src) -> case Map.lookup src acc of
        Just invRoot -> Map.insert v invRoot acc
        Nothing -> acc
      GoBlock ss -> foldl go acc ss
      GoIfElse _ y n -> foldl go (foldl go acc y) n
      _ -> acc
  in foldl go seed stmts

matchInt64SubRead :: Map String SubSlicePlan -> GoExpr -> Maybe String
matchInt64SubRead int64Subs = case _ of
  GoIndex (GoVar sub) _ | Map.member sub int64Subs -> Just sub
  GoRaw { text } ->
    let t = String.trim text
    in case String.indexOf (Pattern "[") t of
      Just idx ->
        let base = String.trim (String.take idx t)
        in if isSimpleIdent base && Map.member base int64Subs && String.stripSuffix (Pattern "]") t /= Nothing then
             Just base
           else Nothing
      Nothing -> Nothing
  _ -> Nothing

matchV0Access :: GoExpr -> Maybe String
matchV0Access = case _ of
  GoSelector (GoVar v) "V0" -> Just v
  GoStructAccess (GoVar v) "V0" -> Just v
  GoConstructorAccess (GoVar v) _ _ 0 _ -> Just v
  _ -> Nothing

exprInt32Deps
  :: Boolean
  -> Map String SubSlicePlan
  -> Map String String
  -> Map String String
  -> Map String (Set String)
  -> GoExpr
  -> Maybe (Set String)
exprInt32Deps canInt32 int64Subs invAliasMap maybeSubMap v32 = go
  where
  go = case _ of
    GoInt n | isSignedInt32 n -> Just Set.empty
    GoCall (GoVar "int64") [ GoInt n ] | isSignedInt32 n -> Just Set.empty
    GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ _ ] ] -> Just Set.empty
    GoVar v -> Map.lookup v v32
    e | canInt32 && matchInt64SubRead int64Subs e /= Nothing ->
      map Set.singleton (matchInt64SubRead int64Subs e)
    e | matchV0Access e /= Nothing -> case matchV0Access e of
      Just mv ->
        if canInt32 then
          case Map.lookup mv maybeSubMap of
            Just sub -> Just (Set.singleton sub)
            Nothing -> Nothing
        else Nothing
      Nothing -> Nothing
    GoCall (GoSelector (GoVar "gopurs_runtime") m) args
      | m == "IntAdd" || m == "IntSub" || m == "IntMul" || m == "IntMulSlow"
          || m == "IntNegate" || m == "IntBitAnd" || m == "IntBitOr" || m == "IntBitXor"
          || m == "IntBitNot" || m == "IntShl" || m == "IntShr" || m == "IntZshr" ->
          Just Set.empty
      | m == "IntModPos64" -> case args of
          [ _, d ] -> case intLitOf d of
            Just n | n > 0 && n <= 2147483647 -> Just Set.empty
            _ -> Nothing
          _ -> Nothing
      | otherwise -> Nothing
    GoBinOp "&" a b ->
      case intLitOf a, intLitOf b of
        Just n, _ | n >= 0 && n <= 2147483647 -> Just Set.empty
        _, Just n | n >= 0 && n <= 2147483647 -> Just Set.empty
        _, _ -> Nothing
    GoBinOp ">>" a b -> case intLitOf b of
      Just n | n >= 0 && n <= 63 -> go a
      _ -> Nothing
    e | matchGuardedMul e /= Nothing -> Just Set.empty
    _ ->
      let _ = invAliasMap
      in Nothing

exprInt21Deps
  :: Boolean
  -> Map String SubSlicePlan
  -> Map String String
  -> Map String String
  -> Map String Int21Deps
  -> GoExpr
  -> Maybe Int21Deps
exprInt21Deps canInt21 int64Subs invAliasMap maybeSubMap v21
  | not canInt21 = const Nothing
  | otherwise = go
  where
  emptyD = { subs: Set.empty, invs: Set.empty }
  go = case _ of
    GoInt n | n >= (-2097152) && n <= 2097151 -> Just emptyD
    GoCall (GoVar "int64") [ GoInt n ] | n >= (-2097152) && n <= 2097151 -> Just emptyD
    GoVar v -> Map.lookup v v21
    e | matchInt64SubRead int64Subs e /= Nothing ->
      map (\sub -> { subs: Set.singleton sub, invs: Set.empty }) (matchInt64SubRead int64Subs e)
    e | matchV0Access e /= Nothing -> case matchV0Access e of
      Just mv ->
        case Map.lookup mv invAliasMap of
          Just invRoot -> Just { subs: Set.empty, invs: Set.singleton invRoot }
          Nothing -> map (\sub -> { subs: Set.singleton sub, invs: Set.empty }) (Map.lookup mv maybeSubMap)
      Nothing -> Nothing
    _ -> Nothing

solveLoopIntRanges
  :: String
  -> Boolean
  -> Boolean
  -> Map String SubSlicePlan
  -> Map String String
  -> Map String String
  -> { writes :: Map String (Array GoExpr), tainted :: Set String }
  -> { v32 :: Map String (Set String), v21 :: Map String Int21Deps }
solveLoopIntRanges iv canInt32 canInt21 int64Subs invAliasMap maybeSubMap { writes, tainted } =
  let
    keys = Array.filter (\v -> not (Set.member v tainted)) (Set.toUnfoldable (Map.keys writes) :: Array String)
    merge21 a b = { subs: Set.union a.subs b.subs, invs: Set.union a.invs b.invs }
    step st =
      let
        nextV21 = foldl
          (\acc v ->
            if Map.member v acc then acc
            else
              let ws = fromMaybe [] (Map.lookup v writes)
              in if Array.null ws then acc
                 else case traverse (exprInt21Deps canInt21 int64Subs invAliasMap maybeSubMap acc) ws of
                   Just ds -> Map.insert v (foldl merge21 { subs: Set.empty, invs: Set.empty } ds) acc
                   Nothing -> acc)
          st.v21
          keys
        nextV32 = foldl
          (\acc v ->
            if Map.member v acc then acc
            else
              case Map.lookup v nextV21 of
                Just d21 -> Map.insert v d21.subs acc
                Nothing ->
                  let ws = fromMaybe [] (Map.lookup v writes)
                  in if Array.null ws then acc
                     else case traverse (exprInt32Deps canInt32 int64Subs invAliasMap maybeSubMap acc) ws of
                       Just ds -> Map.insert v (foldl Set.union Set.empty ds) acc
                       Nothing -> acc)
          st.v32
          keys
      in
        if Map.size nextV32 == Map.size st.v32 && Map.size nextV21 == Map.size st.v21 then st
        else step { v32: nextV32, v21: nextV21 }
  in
    step { v32: Map.singleton iv Set.empty, v21: Map.empty }

rewriteLoopRangeMuls
  :: Boolean
  -> Boolean
  -> Map String SubSlicePlan
  -> Map String String
  -> Map String String
  -> Map String (Set String)
  -> Map String Int21Deps
  -> Array GoExpr
  -> { stmts :: Array GoExpr, used32Subs :: Set String, used21Subs :: Set String, used21Invs :: Set String, count :: Int }
rewriteLoopRangeMuls canInt32 canInt21 int64Subs invAliasMap maybeSubMap v32 v21 stmts =
  let
    emptyAcc = { used32Subs: Set.empty, used21Subs: Set.empty, used21Invs: Set.empty, count: 0 }
    mergeAcc a b =
      { used32Subs: Set.union a.used32Subs b.used32Subs
      , used21Subs: Set.union a.used21Subs b.used21Subs
      , used21Invs: Set.union a.used21Invs b.used21Invs
      , count: a.count + b.count
      }

    goArray ss = foldl
      (\st s ->
        let r = goExpr s
        in { stmts: Array.snoc st.stmts r.expr, acc: mergeAcc st.acc r.acc })
      { stmts: [], acc: emptyAcc }
      ss

    asInt32 e =
      case exprInt32Deps canInt32 int64Subs invAliasMap maybeSubMap v32 e of
        Just s -> Just { subs32: s, subs21: Set.empty, invs21: Set.empty }
        Nothing -> map (\d -> { subs32: Set.empty, subs21: d.subs, invs21: d.invs })
          (exprInt21Deps canInt21 int64Subs invAliasMap maybeSubMap v21 e)

    wrap32Mul a b = GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoBinOp "*" a b ] ]

    goExpr = case _ of
      GoCall (GoFuncBlock [] ss rt) [] ->
        let r = goArray ss
        in { expr: GoCall (GoFuncBlock [] r.stmts rt) [], acc: r.acc }
      GoCall (GoFuncLit [] ss ret rt) [] ->
        let rs = goArray ss
            rr = goExpr ret
        in { expr: GoCall (GoFuncLit [] rs.stmts rr.expr rt) [], acc: mergeAcc rs.acc rr.acc }
      GoCall fn args ->
        let
          ra = goArray args
          rebuilt = GoCall fn ra.stmts
        in case matchGuardedMul rebuilt of
          Just g | g.shift >= 32 ->
            let checked = if g.checkedSide == "guardedLeft" then g.lhs else g.rhs
            in case exprInt32Deps canInt32 int64Subs invAliasMap maybeSubMap v32 checked of
              Just deps ->
                { expr: wrap32Mul g.lhs g.rhs
                , acc: mergeAcc ra.acc { used32Subs: deps, used21Subs: Set.empty, used21Invs: Set.empty, count: 1 }
                }
              Nothing ->
                let rf = goExpr fn
                in { expr: GoCall rf.expr ra.stmts, acc: mergeAcc rf.acc ra.acc }
          _ -> case rebuilt of
            GoCall (GoSelector (GoVar "gopurs_runtime") "IntMul") [ a', b' ] | canInt21 ->
              case exprInt21Deps canInt21 int64Subs invAliasMap maybeSubMap v21 a', asInt32 b' of
                Just dA, Just dB ->
                  { expr: wrap32Mul a' b'
                  , acc: mergeAcc ra.acc
                      { used32Subs: dB.subs32
                      , used21Subs: Set.union dA.subs dB.subs21
                      , used21Invs: Set.union dA.invs dB.invs21
                      , count: 1
                      }
                  }
                _, _ -> case asInt32 a', exprInt21Deps canInt21 int64Subs invAliasMap maybeSubMap v21 b' of
                  Just dA, Just dB ->
                    { expr: wrap32Mul a' b'
                    , acc: mergeAcc ra.acc
                        { used32Subs: dA.subs32
                        , used21Subs: Set.union dB.subs dA.subs21
                        , used21Invs: Set.union dB.invs dA.invs21
                        , count: 1
                        }
                    }
                  _, _ -> { expr: rebuilt, acc: ra.acc }
            _ ->
              let rf = goExpr fn
              in { expr: GoCall rf.expr ra.stmts, acc: mergeAcc rf.acc ra.acc }
      GoBlock ss ->
        let r = goArray ss
        in { expr: GoBlock r.stmts, acc: r.acc }
      GoIfElse c y n ->
        let rc = goExpr c
            ry = goArray y
            rn = goArray n
        in { expr: GoIfElse rc.expr ry.stmts rn.stmts, acc: mergeAcc rc.acc (mergeAcc ry.acc rn.acc) }
      GoAssign k e ->
        let r = goExpr e
        in { expr: GoAssign k r.expr, acc: r.acc }
      GoMutate k e ->
        let r = goExpr e
        in { expr: GoMutate k r.expr, acc: r.acc }
      GoReturn e ->
        let r = goExpr e
        in { expr: GoReturn r.expr, acc: r.acc }
      GoBinOp op l r ->
        let rl = goExpr l
            rr = goExpr r
        in { expr: GoBinOp op rl.expr rr.expr, acc: mergeAcc rl.acc rr.acc }
      GoPrefixOp op e ->
        let r = goExpr e
        in { expr: GoPrefixOp op r.expr, acc: r.acc }
      GoIndex e i ->
        let re = goExpr e
            ri = goExpr i
        in { expr: GoIndex re.expr ri.expr, acc: mergeAcc re.acc ri.acc }
      GoSelector e f ->
        let r = goExpr e
        in { expr: GoSelector r.expr f, acc: r.acc }
      GoStructAccess e f ->
        let r = goExpr e
        in { expr: GoStructAccess r.expr f, acc: r.acc }
      GoStructValue n tys args ->
        let r = goArray args
        in { expr: GoStructValue n tys r.stmts, acc: r.acc }
      GoRecordDict ty ps ->
        let
          step st (Tuple k v) =
            let rv = goExpr v
            in { ps: Array.snoc st.ps (Tuple k rv.expr), acc: mergeAcc st.acc rv.acc }
          r = foldl step { ps: [], acc: emptyAcc } ps
        in { expr: GoRecordDict ty r.ps, acc: r.acc }
      GoRecordUpdateNative ty o ps ->
        let
          ro = goExpr o
          step st (Tuple k v) =
            let rv = goExpr v
            in { ps: Array.snoc st.ps (Tuple k rv.expr), acc: mergeAcc st.acc rv.acc }
          r = foldl step { ps: [], acc: ro.acc } ps
        in { expr: GoRecordUpdateNative ty ro.expr r.ps, acc: r.acc }
      -- Do not descend into nested loops or closures
      other -> { expr: other, acc: emptyAcc }

    res = goArray stmts
  in
    { stmts: res.stmts
    , used32Subs: res.acc.used32Subs
    , used21Subs: res.acc.used21Subs
    , used21Invs: res.acc.used21Invs
    , count: res.acc.count
    }
