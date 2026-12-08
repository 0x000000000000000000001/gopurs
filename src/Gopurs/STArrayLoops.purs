module Gopurs.STArrayLoops
  ( optimizeDecls
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.GoAst (GoDecl(..), GoExpr(..), rawGo, recordFieldName)
import Gopurs.GoSymbol (GoReference(..))
import Gopurs.SlabLoops as SlabLoops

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
  in map (optimizeDecl resizeFreeFns) decls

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

optimizeDecl :: Set String -> GoDecl -> GoDecl
optimizeDecl rfFns = case _ of
  GoFunctionDecl fn -> GoFunctionDecl (fn { body = rewriteExpr rfFns fn.body })
  GoCachedValue b -> GoCachedValue (b { expression = rewriteExpr rfFns b.expression })
  GoInitDecl sym e -> GoInitDecl sym (rewriteExpr rfFns e)
  other -> other

rewriteExpr :: Set String -> GoExpr -> GoExpr
rewriteExpr rfFns = go
  where
  go = case _ of
    GoBlock stmts -> GoBlock (Array.concatMap (rewriteStmtInBlock rfFns) stmts)
    GoFor label stmts ->
      let stmts0 = optimizeLoopRecordUpdates label stmts
      in case tryHoistFor rfFns label stmts0 of
        Just hoisted -> GoBlock hoisted
        Nothing -> GoFor label (Array.concatMap (rewriteStmtInBlock rfFns) stmts0)
    GoForRange hdr stmts ->
      case tryHoistForRange rfFns hdr stmts of
        Just hoisted -> GoBlock hoisted
        Nothing -> GoForRange hdr (Array.concatMap (rewriteStmtInBlock rfFns) stmts)
    GoIfElse c y n -> GoIfElse (go c) (Array.concatMap (rewriteStmtInBlock rfFns) y) (Array.concatMap (rewriteStmtInBlock rfFns) n)
    GoFuncBlock ps ss rt -> GoFuncBlock ps (Array.concatMap (rewriteStmtInBlock rfFns) ss) rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps (Array.concatMap (rewriteStmtInBlock rfFns) ss) (go ret) rt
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

rewriteStmtInBlock :: Set String -> GoExpr -> Array GoExpr
rewriteStmtInBlock rfFns = case _ of
  GoFor label stmts ->
    let stmts0 = optimizeLoopRecordUpdates label stmts
    in case tryHoistFor rfFns label stmts0 of
      Just hoisted -> hoisted
      Nothing -> [ GoFor label (Array.concatMap (rewriteStmtInBlock rfFns) stmts0) ]
  GoForRange hdr stmts ->
    case tryHoistForRange rfFns hdr stmts of
      Just hoisted -> hoisted
      Nothing -> [ GoForRange hdr (Array.concatMap (rewriteStmtInBlock rfFns) stmts) ]
  other -> [ rewriteExpr rfFns other ]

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
  , "IntAdd", "IntSub", "IntMul", "IntDiv", "IntMod", "IntModPos64", "IntNeg", "IntNegate", "IntAbs"
  , "IntShl", "IntShr", "IntZshr", "IntAnd", "IntOr", "IntXor", "IntBitAnd", "IntBitOr", "IntBitXor", "IntComplement", "IntBitNot"
  , "FloatAdd", "FloatSub", "FloatMul", "FloatDiv", "FloatMod", "FloatNegate", "FloatAbs"
  , "IntEq", "IntLt", "IntGt", "IntLe", "IntGe", "FloatEq", "FloatLt", "FloatGt", "FloatLe", "FloatGe"
  , "BoolAnd", "BoolOr", "BoolNot"
  , "Int", "Float", "Bool", "Str", "Box", "Unbox", "Fail", "CoerceToStruct"
  , "RecordGet", "RecordUpdate1", "RecordUpdate2"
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

tryHoistFor :: Set String -> String -> Array GoExpr -> Maybe (Array GoExpr)
tryHoistFor rfFns label bodyStmts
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
        if Array.null pairs then Nothing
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
            inPlaceBody = optimizeInPlaceRecordSTArray resolveRoot (Set.fromFoldable (Map.values hoistMap)) rewrittenBody
            -- Also recurse into any inner loops inside the rewritten body
            finalBody = Array.concatMap (rewriteStmtInBlock rfFns) inPlaceBody
          in
            Just (Array.concat decls <> [ GoFor label finalBody ])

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

tryHoistForRange :: Set String -> String -> Array GoExpr -> Maybe (Array GoExpr)
tryHoistForRange rfFns hdr bodyStmts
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
          inPlaceBody = optimizeInPlaceRecordSTArray resolveRoot (Set.fromFoldable (Map.values hoistMap)) rewrittenBody
          finalBody = Array.concatMap (rewriteStmtInBlock rfFns) inPlaceBody
        in
          Just (Array.concat decls <> [ GoForRange hdr finalBody ])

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
            ([ GoAssign found.poVal (rawGo ("*" <> ptrVar)) ] <> slowWrites <> found.slowPoke)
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
