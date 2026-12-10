module Gopurs.Opt.Linear.STArrayLoops.Common
  ( LoopInfo
  , bodyIsResizeFree
  , collectLoopInfo
  , collectSliceSites
  , isSimpleIdent
  , loopIsResizeFree
  , matchHoistedBoundsTop
  , matchHoistedInt32BoundsTop
  , matchSliceCond
  , rawHasRiskyCall
  , resizeFreeBuiltins
  , resizeFreeRuntimeMethods
  , slowPeekMaybeArrVar
  , slowPokeArrVar
  , unwrapInt64Else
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
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoExpr(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..))

type SliceSite =
  { slVar :: String
  , sliceFn :: String
  , arrVar :: String
  , idxVar :: String
  , int32ValVar :: Maybe String
  }
-- Match `<slVar> := <sliceFn>(<arrVar>); uint64(<idxVar>) < uint64(len(<slVar>))`
-- optionally followed by ` && int64(int32(<valVar>)) == <valVar>` for STArrayInt32s pokes.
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
              || fn == "gopurs_runtime.STArrayInt32s"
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
      let expectedSuffix = ") < uint64(len(" <> slVar <> "))"
      case String.split (Pattern " && ") checkPart of
        [ boundsPart ] -> do
          idxVar <- String.stripPrefix (Pattern "uint64(") boundsPart >>= String.stripSuffix (Pattern expectedSuffix)
          if not (isSimpleIdent idxVar) then Nothing else pure unit
          Just { slVar, sliceFn, arrVar, idxVar, int32ValVar: Nothing }
        [ boundsPart, rangePart ] | sliceFn == "gopurs_runtime.STArrayInt32s" -> do
          idxVar <- String.stripPrefix (Pattern "uint64(") boundsPart >>= String.stripSuffix (Pattern expectedSuffix)
          valVar <- matchInt32RangePart rangePart
          if not (isSimpleIdent idxVar) || not (isSimpleIdent valVar) then Nothing else pure unit
          Just { slVar, sliceFn, arrVar, idxVar, int32ValVar: Just valVar }
        _ -> Nothing
    _ -> Nothing
  where
  matchInt32RangePart s = do
    rest <- String.stripPrefix (Pattern "int64(int32(") (String.trim s)
    case String.split (Pattern ")) == ") rest of
      [ v1, v2 ] | String.trim v1 == String.trim v2 -> Just (String.trim v1)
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
resizeFreeRuntimeMethods :: Set String
resizeFreeRuntimeMethods = Set.fromFoldable
  [ "STArrayInts", "STArrayInt32s", "STArrayFloats", "STArrayBools", "STArrayVals", "STArrayTyped"
  , "STArrayPeekIntMaybeSlow", "STArrayPeekFloatMaybeSlow", "STArrayPeekBoolMaybeSlow", "STArrayPeekValueMaybeSlow", "STArrayPeekTypedMaybeSlow"
  , "STArrayPokeIntSlow", "STArrayPokeFloatSlow", "STArrayPokeBoolSlow", "STArrayPokeValueSlow", "STArrayPokeTypedSlow"
  , "STArrayLength"
  , "MakeSliceInt32", "MakeSliceInt64", "MakeSliceFloat64", "MakeSliceBool"
  , "CloneSliceInt64", "CloneSliceFloat64", "CloneSliceBool"
  , "MakeRangeSliceInt32", "MakeRangeSliceInt64"
  , "IntAdd", "IntSub", "IntMul", "IntMulExact32", "IntMulSlow", "IntDiv", "IntMod", "IntModPos64", "IntModPos32", "IntDivPos64", "IntDivPos32", "IntNeg", "IntNegate", "IntAbs"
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
unwrapInt64Else :: Array GoExpr -> Array GoExpr
unwrapInt64Else = case _ of
  [ GoIfElse (GoRaw { text }) _ innerNo ]
    | Just site <- matchSliceCond text
    , site.sliceFn == "gopurs_runtime.STArrayInts" -> innerNo
  other -> other

collectSliceSites :: Array GoExpr -> Array SliceSite
collectSliceSites = Array.concatMap go
  where
  go = case _ of
    GoIfElse (GoRaw { text }) yes no ->
      case matchSliceCond text of
        Just site ->
          let noRec = if site.sliceFn == "gopurs_runtime.STArrayInt32s" then unwrapInt64Else no else no
          in [ site ] <> Array.concatMap go yes <> Array.concatMap go noRec
        Nothing -> Array.concatMap go yes <> Array.concatMap go no
    GoIfElse _ yes no -> Array.concatMap go yes <> Array.concatMap go no
    GoBlock ss -> Array.concatMap go ss
    GoFor _ ss -> Array.concatMap go ss
    GoForRange _ ss -> Array.concatMap go ss
    GoFuncBlock _ ss _ -> Array.concatMap go ss
    GoFuncLit _ ss _ _ -> Array.concatMap go ss
    _ -> []

matchHoistedBoundsTop :: String -> Maybe (Tuple String String)
matchHoistedBoundsTop cond = do
  let t = String.trim cond
  rest <- String.stripPrefix (Pattern "uint64(") t
  mid <- String.indexOf (Pattern ") < uint64(len(") rest
  let idxV = String.take mid rest
  let after = String.drop (mid + 15) rest
  hV <- String.stripSuffix (Pattern "))") after
  if isSimpleIdent idxV && isSimpleIdent hV then Just (Tuple idxV hV) else Nothing

matchHoistedInt32BoundsTop :: String -> Maybe { idxV :: String, hV :: String, valV :: String }
matchHoistedInt32BoundsTop cond = do
  let parts = String.split (Pattern " && ") (String.trim cond)
  case parts of
    [ boundsPart, rangePart ] -> do
      Tuple idxV hV <- matchHoistedBoundsTop boundsPart
      rest <- String.stripPrefix (Pattern "int64(int32(") (String.trim rangePart)
      case String.split (Pattern ")) == ") rest of
        [ v1, v2 ] | String.trim v1 == String.trim v2 && isSimpleIdent (String.trim v1) ->
          Just { idxV, hV, valV: String.trim v1 }
        _ -> Nothing
    _ -> Nothing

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
