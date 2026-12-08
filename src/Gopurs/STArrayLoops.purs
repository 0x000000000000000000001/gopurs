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
import Data.Tuple (Tuple(..), snd)
import Gopurs.GoAst (GoDecl(..), GoExpr(..), rawGo)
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
      case tryHoistFor rfFns label stmts of
        Just hoisted -> GoBlock hoisted
        Nothing -> GoFor label (Array.concatMap (rewriteStmtInBlock rfFns) stmts)
    GoForRange hdr stmts -> GoForRange hdr (Array.concatMap (rewriteStmtInBlock rfFns) stmts)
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
    case tryHoistFor rfFns label stmts of
      Just hoisted -> hoisted
      Nothing -> [ GoFor label (Array.concatMap (rewriteStmtInBlock rfFns) stmts) ]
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
  [ "STArrayInts", "STArrayInt32s", "STArrayFloats", "STArrayBools", "STArrayTyped"
  , "STArrayPeekIntMaybeSlow", "STArrayPeekFloatMaybeSlow", "STArrayPeekBoolMaybeSlow", "STArrayPeekTypedMaybeSlow"
  , "STArrayPokeIntSlow", "STArrayPokeFloatSlow", "STArrayPokeBoolSlow", "STArrayPokeTypedSlow"
  , "STArrayLength"
  , "IntAdd", "IntSub", "IntMul", "IntDiv", "IntMod", "IntModPos64", "IntNeg", "IntNegate", "IntAbs"
  , "IntShl", "IntShr", "IntZshr", "IntAnd", "IntOr", "IntXor", "IntComplement", "IntBitNot"
  , "FloatAdd", "FloatSub", "FloatMul", "FloatDiv", "FloatMod", "FloatNegate", "FloatAbs"
  , "IntEq", "IntLt", "IntGt", "IntLe", "IntGe", "FloatEq", "FloatLt", "FloatGt", "FloatLe", "FloatGe"
  , "BoolAnd", "BoolOr", "BoolNot"
  , "Int", "Float", "Bool", "Str", "Box", "Unbox", "Fail", "CoerceToStruct"
  , "RecordGet", "RecordUpdate1", "RecordUpdate2"
  ]

resizeFreeBuiltins :: Set String
resizeFreeBuiltins = Set.fromFoldable
  [ "len", "cap", "min", "max", "int", "int32", "int64", "uint32", "uint64", "float64", "byte", "rune" ]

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
            -- Also recurse into any inner loops inside the rewritten body
            finalBody = Array.concatMap (rewriteStmtInBlock rfFns) rewrittenBody
          in
            Just (Array.concat decls <> [ GoFor label finalBody ])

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
