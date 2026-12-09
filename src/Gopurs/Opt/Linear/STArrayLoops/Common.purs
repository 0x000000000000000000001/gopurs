module Gopurs.Opt.Linear.STArrayLoops.Common
  ( LoopInfo
  , bodyIsResizeFree
  , collectLoopInfo
  , collectSliceSites
  , isSimpleIdent
  , loopIsResizeFree
  , matchSliceCond
  , rawHasRiskyCall
  , resizeFreeBuiltins
  , resizeFreeRuntimeMethods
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
