module Gopurs.Opt.Linear.SlabLoops.Purity
  ( GroupFn
  , canResetHoistedRslab
  , collectNonEffectFreeCallArgs
  , computePureFns
  , exprMentionsIdent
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
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..))
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)
import Gopurs.Opt.Linear.SlabLoops.Core (isEffectFree)

type GroupFn = { name :: String, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr }
collectNonEffectFreeCallArgs
  :: Map String (Array Boolean)
  -> Map String (Array Boolean)
  -> GroupFn
  -> Map String (Array Boolean)
collectNonEffectFreeCallArgs _ liveMap fn = go liveMap fn.body
  where
  goMany :: Map String (Array Boolean) -> Array GoExpr -> Map String (Array Boolean)
  goMany acc xs = foldl go acc xs

  goPropsStr :: Map String (Array Boolean) -> Array (Tuple String GoExpr) -> Map String (Array Boolean)
  goPropsStr acc ps = foldl (\m (Tuple _ v) -> go m v) acc ps

  goPropsInt :: Map String (Array Boolean) -> Array (Tuple Int GoExpr) -> Map String (Array Boolean)
  goPropsInt acc ps = foldl (\m (Tuple _ v) -> go m v) acc ps

  go :: Map String (Array Boolean) -> GoExpr -> Map String (Array Boolean)
  go acc = case _ of
    GoCall (GoRef (SymbolReference sym)) args ->
      let
        acc1 = case Map.lookup sym.name acc of
          Just mask | Array.length mask == Array.length args ->
            let mask' = Array.zipWith (\keep arg -> keep || not (isEffectFree arg)) mask args
            in Map.insert sym.name mask' acc
          _ -> acc
      in goMany acc1 args
    GoCall f args -> goMany (go acc f) args
    GoTypeApply f _ -> go acc f
    GoSelector e _ -> go acc e
    GoBlock stmts -> goMany acc stmts
    GoReturn e -> go acc e
    GoAssign _ e -> go acc e
    GoMutate _ e -> go acc e
    GoIfElse c y n -> goMany (goMany (go acc c) y) n
    GoFor _ inner -> goMany acc inner
    GoForRange _ inner -> goMany acc inner
    GoFuncBlock _ body _ -> goMany acc body
    GoFuncLit _ body ret _ -> go (goMany acc body) ret
    GoConstructor _ _ _ args -> goMany acc args
    GoConstructorDict _ args -> goMany acc args
    GoConstructorAccess e _ _ _ _ -> go acc e
    GoBoxStructPointer _ e -> go acc e
    GoBoxIntArray e -> go acc e
    GoUnboxIntArray e -> go acc e
    GoFreshFilterArray e -> go acc e
    GoStructValue _ _ args -> goMany acc args
    GoRecordDict _ props -> goPropsStr acc props
    GoRecordUpdateNative _ orig props -> goPropsStr (go acc orig) props
    GoRecordUpdateDict orig props -> goPropsStr (go acc orig) props
    GoRecordUpdateStatic orig _ u1 u2 -> goPropsStr (goPropsInt (go acc orig) u1) u2
    GoRecordAccess e _ -> go acc e
    GoStructAccess e _ -> go acc e
    GoRecordFieldAccess e _ -> go acc e
    GoRecordAccessStatic e _ _ -> go acc e
    GoBinOp _ l r -> go (go acc l) r
    GoPrefixOp _ e -> go acc e
    GoTypeAssertion e _ -> go acc e
    GoIndex e i -> go (go acc e) i
    GoIIFE _ b body -> go (go acc b) body
    GoLetRec binds body -> go (goPropsStr acc binds) body
    GoBranch bs d -> go (foldl (\m (Tuple c v) -> go (go m c) v) acc bs) d
    _ -> acc
exprMentionsIdent :: String -> GoExpr -> Boolean
exprMentionsIdent name = go
  where
  pat = Pattern name
  go :: GoExpr -> Boolean
  go = case _ of
    GoVar v -> v == name
    GoRef (LocalReference v) -> v == name
    GoRaw { text } -> String.contains pat text
    GoCall f args -> go f || Array.any go args
    GoTypeApply f _ -> go f
    GoSelector e _ -> go e
    GoBlock stmts -> Array.any go stmts
    GoReturn e -> go e
    GoAssign k e -> k == name || go e
    GoMutate k e -> String.contains pat k || go e
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoFor _ inner -> Array.any go inner
    GoForRange h inner -> String.contains pat h || Array.any go inner
    GoFuncBlock _ body _ -> Array.any go body
    GoFuncLit _ body ret _ -> Array.any go body || go ret
    GoConstructor _ _ _ args -> Array.any go args
    GoConstructorDict _ args -> Array.any go args
    GoConstructorAccess e _ _ _ _ -> go e
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoStructValue _ _ args -> Array.any go args
    GoRecordDict _ props -> Array.any (go <<< snd) props
    GoRecordUpdateNative _ orig props -> go orig || Array.any (go <<< snd) props
    GoRecordUpdateDict orig props -> go orig || Array.any (go <<< snd) props
    GoRecordUpdateStatic orig _ u1 u2 -> go orig || Array.any (go <<< snd) u1 || Array.any (go <<< snd) u2
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ e -> go e
    GoTypeAssertion e _ -> go e
    GoIndex e i -> go e || go i
    GoIIFE _ b body -> go b || go body
    GoLetRec binds body -> Array.any (go <<< snd) binds || go body
    GoBranch bs d -> Array.any (\(Tuple c v) -> go c || go v) bs || go d
    _ -> false
-- | Compute the greatest fixpoint of same-module `GoFunctionDecl`s that are
-- | side-effect-free (no global/caller-heap mutations, no foreign/unknown
-- | calls, no escaping closures) and the subset returning pointer-free Go
-- | scalar types (`int64`, `float64`, `bool`).
computePureFns :: String -> Array GoDecl -> { pureFns :: Set String, readOnlyScalarFns :: Set String, scalarPureFns :: Set String }
computePureFns modNameStr decls =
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
            Just fn -> isPureFunction current fn
            Nothing -> false)
          current
      in
        if Set.size next == Set.size current then next else fixpoint next
    pureFns = fixpoint (Set.fromFoldable (Map.keys fnMap))
    isScalarResult = case _ of
      TypeInt64 -> true
      TypeFloat64 -> true
      TypeBool -> true
      _ -> false
    scalarPureFns = Set.filter
      (\name -> case Map.lookup name fnMap of
        Just fn -> isScalarResult fn.result
        Nothing -> false)
      pureFns
    readOnlyScalarFns = Set.filter
      (\name -> case Map.lookup name fnMap of
        Just fn ->
          isScalarResult fn.result
            && not (Array.any (\(Tuple p _) -> p == "__rslab") fn.params)
        Nothing -> false)
      pureFns
  in
    { pureFns, readOnlyScalarFns, scalarPureFns }
pureRuntimeMethods :: Set String
pureRuntimeMethods = Set.fromFoldable
  [ "Int", "Float", "Bool", "Str", "StrWithCodeUnits", "NormalizeStringValue"
  , "IntAdd", "IntSub", "IntMul", "IntMulExact32", "IntMulSlow", "IntDiv", "IntMod", "IntModPos64", "IntModPos32", "IntNeg", "IntNegate"
  , "IntShl", "IntShr", "IntZshr", "IntAnd", "IntOr", "IntXor", "IntComplement"
  , "IntBitAnd", "IntBitOr", "IntBitXor", "IntBitShl", "IntBitShr", "IntBitZshr"
  , "FloatAdd", "FloatSub", "FloatMul", "FloatDiv", "FloatMod"
  , "CharCode", "StringIsCachedASCII", "StringIsASCIISlow", "StringIsASCII", "StringIsASCIIFast"
  , "StringCharAtCU", "StringLengthCU", "StringTakeCU", "StringDropCU", "StringSliceCU"
  , "SliceTakeASCII", "SliceDropASCII", "SliceRangeASCII"
  , "ConcatString", "ConcatString3", "ConcatString4"
  , "EqValue", "OrdCompareValue"
  , "RecordGet", "RecordDict0", "RecordDict1", "RecordDict2", "RecordDict3", "RecordDict4", "RecordDict5"
  , "RecordShape1", "RecordShape2", "RecordShape3", "RecordShape4", "RecordShape5"
  , "RecordFields2", "RecordIntFields2"
  , "CoerceToStruct", "BorrowIntArray", "BorrowStringArray", "BorrowFloatArray", "BorrowTypedSlice", "TryUnboxTypedSlice", "BoxTypedSlice"
  , "ArrayValues", "Array", "IntArray", "StringArray", "FloatArray", "ArraySnocVal"
  , "OrdMapLookupInt", "OrdMapLookupIntFast", "OrdMapLookupStr", "OrdMapLookupNum", "OrdMapLookupTupleIntInt", "OrdMapLookupTupleIntStr"
  , "OrdMapLookupIntTyped", "OrdMapLookupStrTyped", "OrdMapLookupTupleIntIntTyped"
  , "OrdMapLookupSlotIntTyped", "OrdMapLookupSlotStrTyped", "OrdMapLookupSlotTupleIntIntTyped"
  , "OrdMapMemberInt", "OrdMapMemberStr", "OrdMapMemberTupleIntInt", "OrdMapMemberTupleIntStr"
  , "OrdMapSize", "OrdMapIsEmpty"
  , "OrdMapInsertInt", "OrdMapInsertStr", "OrdMapInsertNum", "OrdMapInsertTupleIntInt"
  , "OrdMapInsertIntTyped", "OrdMapInsertStrTyped", "OrdMapInsertTupleIntIntTyped"
  , "OrdMapDeleteInt", "OrdMapDeleteStr", "OrdMapDeleteNum", "OrdMapDeleteTupleIntInt"
  , "OrdMapFindMin", "OrdMapFindMax", "OrdMapFindMinInt", "OrdMapFindMaxInt", "OrdMapFindMinIntTyped", "OrdMapFindMaxIntTyped"
  , "OrdMapEq", "OrdMapEqStr", "OrdMapEqInt"
  , "Fail", "Box", "Unbox"
  ]
scalarResultPureRuntimeMethods :: Set String
scalarResultPureRuntimeMethods = Set.fromFoldable
  [ "IntAdd", "IntSub", "IntMul", "IntMulSlow", "IntDiv", "IntMod", "IntModPos64", "IntModPos32", "IntNeg", "IntNegate"
  , "IntShl", "IntShr", "IntZshr", "IntAnd", "IntOr", "IntXor", "IntComplement"
  , "IntBitAnd", "IntBitOr", "IntBitXor", "IntBitShl", "IntBitShr", "IntBitZshr"
  , "FloatAdd", "FloatSub", "FloatMul", "FloatDiv", "FloatMod"
  , "CharCode", "StringLengthCU", "StringIsASCII", "StringIsCachedASCII", "StringIsASCIISlow", "StringIsASCIIFast"
  , "OrdMapMemberInt", "OrdMapMemberStr", "OrdMapMemberTupleIntInt", "OrdMapMemberTupleIntStr"
  , "OrdMapSize", "OrdMapIsEmpty", "OrdMapEq", "OrdMapEqStr", "OrdMapEqInt"
  , "EqValue", "OrdCompareValue"
  ]
pureGoBuiltins :: Set String
pureGoBuiltins = Set.fromFoldable
  [ "len", "cap", "min", "max", "int", "int32", "int64", "uint32", "uint64", "float64", "byte", "rune", "string", "new", "make" ]
scalarResultGoBuiltins :: Set String
scalarResultGoBuiltins = Set.fromFoldable
  [ "len", "cap", "min", "max", "int", "int32", "int64", "uint32", "uint64", "float64", "byte", "rune" ]
collectLocalDecls :: Array (Tuple String GoType) -> GoExpr -> Set String
collectLocalDecls params body =
  let
    initLocals = Set.fromFoldable (map fst params)
    extractRawLocal text =
      let t = String.trim text
      in case String.stripPrefix (Pattern "var ") t of
        Just rest -> case Array.index (String.split (Pattern " ") (String.trim rest)) 0 of
          Just name | isSimpleIdent name -> [ name ]
          _ -> []
        Nothing -> case String.split (Pattern " := ") t of
          [ lhs, _ ] ->
            Array.filter isSimpleIdent (map String.trim (String.split (Pattern ",") lhs))
          _ -> []
    extractRangeLocals header =
      case String.split (Pattern ":=") header of
        [ lhs, _ ] -> Array.filter isSimpleIdent (map String.trim (String.split (Pattern ",") lhs))
        _ -> []
    go acc = case _ of
      GoAssign k e -> go (Set.insert k acc) e
      GoIIFE k b e -> go (go (Set.insert k acc) b) e
      GoForRange h inner -> foldl go (foldl (flip Set.insert) acc (extractRangeLocals h)) inner
      GoFor _ inner -> foldl go acc inner
      GoBlock stmts -> foldl go acc stmts
      GoIfElse c y n -> foldl go (foldl go (go acc c) y) n
      GoReturn e -> go acc e
      GoMutate lhs e ->
        let acc1 = foldl (flip Set.insert) acc (extractRawLocal lhs)
        in go acc1 e
      GoCall (GoFuncBlock ps inner _) args ->
        foldl go (foldl go (foldl (\s (Tuple p _) -> Set.insert p s) acc ps) inner) args
      GoCall (GoFuncLit ps inner ret _) args ->
        let acc1 = foldl (\s (Tuple p _) -> Set.insert p s) acc ps
        in foldl go (go (foldl go acc1 inner) ret) args
      GoCall f args -> foldl go (go acc f) args
      GoTypeApply f _ -> go acc f
      GoSelector e _ -> go acc e
      GoConstructor _ _ _ args -> foldl go acc args
      GoConstructorDict _ args -> foldl go acc args
      GoConstructorAccess e _ _ _ _ -> go acc e
      GoBoxStructPointer _ e -> go acc e
      GoBoxIntArray e -> go acc e
      GoUnboxIntArray e -> go acc e
      GoFreshFilterArray e -> go acc e
      GoStructValue _ _ args -> foldl go acc args
      GoRecordDict _ props -> foldl (\m (Tuple _ v) -> go m v) acc props
      GoRecordUpdateNative _ o props -> foldl (\m (Tuple _ v) -> go m v) (go acc o) props
      GoRecordUpdateDict o props -> foldl (\m (Tuple _ v) -> go m v) (go acc o) props
      GoRecordUpdateStatic o _ u1 u2 -> foldl (\m (Tuple _ v) -> go m v) (foldl (\m (Tuple _ v) -> go m v) (go acc o) u1) u2
      GoRecordAccess e _ -> go acc e
      GoStructAccess e _ -> go acc e
      GoRecordFieldAccess e _ -> go acc e
      GoRecordAccessStatic e _ _ -> go acc e
      GoBinOp _ l r -> go (go acc l) r
      GoPrefixOp _ e -> go acc e
      GoTypeAssertion e _ -> go acc e
      GoIndex e i -> go (go acc e) i
      GoBranch bs d -> go (foldl (\m (Tuple c v) -> go (go m c) v) acc bs) d
      GoRaw { text } -> foldl (flip Set.insert) acc (extractRawLocal text)
      _ -> acc
  in
    go initLocals body
isSimpleIdent :: String -> Boolean
isSimpleIdent s =
  s /= ""
    && not (String.contains (Pattern ".") s)
    && not (String.contains (Pattern "[") s)
    && not (String.contains (Pattern "*") s)
    && not (String.contains (Pattern " ") s)
    && not (String.contains (Pattern "(") s)
    && not (String.contains (Pattern ")") s)
isPureFunction :: Set String -> { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr } -> Boolean
isPureFunction pureFns fn =
  let
    locals = collectLocalDecls fn.params fn.body
  in
    go locals fn.body
  where
  isSafeTarget locals target =
    target == "_"
      || Set.member target locals
      || (String.stripPrefix (Pattern "var ") target /= Nothing && not (String.contains (Pattern "(") target))
      || String.stripPrefix (Pattern "__rslab.") target /= Nothing
      || String.stripPrefix (Pattern "__slab_ptr_") target /= Nothing
      || String.stripPrefix (Pattern "__cu_") target /= Nothing

  isPureCallTarget locals = case _ of
    GoRef (SymbolReference sym) ->
      Set.member sym.name pureFns
        || String.contains (Pattern "___const_adt_") sym.name
        || sym.name == "Get_Data_Map_Internal_empty"
        || sym.name == "Get_Data_Unit_unit"
    GoVar v -> Set.member v pureGoBuiltins
    GoSelector (GoVar "gopurs_runtime") m -> Set.member m pureRuntimeMethods
    GoSelector obj m | m == "StrVal" || m == "FloatVal" -> go locals obj
    GoTypeApply (GoSelector (GoVar "gopurs_runtime") m) _ ->
      m == "Fail" || m == "CoerceToStruct" || m == "Unbox"
    _ -> false

  go locals = case _ of
    GoVar _ -> true
    GoRef (LocalReference _) -> true
    GoRef (SymbolReference sym) -> Set.member sym.name pureFns
    GoString _ -> true
    GoInt _ -> true
    GoContinue _ -> true
    GoBlock stmts -> Array.all (go locals) stmts
    GoReturn e -> go locals e
    GoAssign _ e -> go locals e
    GoMutate target e -> isSafeTarget locals target && go locals e
    GoIfElse c y n -> go locals c && Array.all (go locals) y && Array.all (go locals) n
    GoFor _ inner -> Array.all (go locals) inner
    GoForRange h inner ->
      not (String.contains (Pattern "(") h) && Array.all (go locals) inner
    -- Synchronous immediately-invoked lambdas (e.g. guarded IntMul / NativeAdts coercion).
    GoCall (GoFuncBlock ps inner _) args ->
      let locals' = foldl (\s (Tuple p _) -> Set.insert p s) locals ps
      in Array.all (go locals) args && Array.all (go locals') inner
    GoCall (GoFuncLit ps inner ret _) args ->
      let locals' = foldl (\s (Tuple p _) -> Set.insert p s) locals ps
      in Array.all (go locals) args && Array.all (go locals') inner && go locals' ret
    GoCall callee args ->
      isPureCallTarget locals callee && Array.all (go locals) args
    -- Escaping closures / LetRec: reject fail-closed.
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    GoLetRec _ _ -> false
    GoTypeApply f _ -> go locals f
    GoSelector e _ -> go locals e
    GoConstructor _ _ _ args -> Array.all (go locals) args
    GoConstructorDict _ args -> Array.all (go locals) args
    GoConstructorAccess e _ _ _ _ -> go locals e
    GoBoxStructPointer _ e -> go locals e
    GoBoxIntArray e -> go locals e
    GoUnboxIntArray e -> go locals e
    GoFreshFilterArray e -> go locals e
    GoStructValue _ _ args -> Array.all (go locals) args
    GoRecordDict _ props -> Array.all (go locals <<< snd) props
    GoRecordUpdateNative _ o props -> go locals o && Array.all (go locals <<< snd) props
    GoRecordUpdateDict o props -> go locals o && Array.all (go locals <<< snd) props
    GoRecordUpdateStatic o _ u1 u2 ->
      go locals o && Array.all (go locals <<< snd) u1 && Array.all (go locals <<< snd) u2
    GoRecordAccess e _ -> go locals e
    GoStructAccess e _ -> go locals e
    GoRecordFieldAccess e _ -> go locals e
    GoRecordAccessStatic e _ _ -> go locals e
    GoBinOp _ l r -> go locals l && go locals r
    GoPrefixOp _ e -> go locals e
    GoTypeAssertion e _ -> go locals e
    GoIndex e i -> go locals e && go locals i
    GoIIFE _ b body -> go locals b && go locals body
    GoBranch bs d -> Array.all (\(Tuple c v) -> go locals c && go locals v) bs && go locals d
    GoRaw { text } -> isPureRawText locals text
isPureRawText :: Set String -> String -> Boolean
isPureRawText locals rawText =
  let
    t = String.trim rawText
    hasForbiddenCall s =
      String.contains (Pattern "Call_") s
        || String.contains (Pattern "Get_") s
        || String.contains (Pattern "Apply") s
        || String.contains (Pattern "Func") s
        || String.contains (Pattern "Effect") s
        || String.contains (Pattern "ST") s
        || String.contains (Pattern "Ref") s
        || String.contains (Pattern "go ") s
  in
    if t == "" || t == "true" || t == "false" || t == "nil" || t == "{" || t == "}" || t == "} }"
      || t == "&__rslab" || t == "gopurs_runtime.Value{}" || t == "int64(0)" || t == "float64(0)"
      || t == "\"\"" || t == "uint32(0)"
      || t == "_a >= 0 && _b >= _a && _b <= int64(len(_s))" || t == "_s[_a:_b]"
      || t == "_n <= 0" || t == "_n < int64(len(_s))" || t == "_s[:int(_n)]" || t == "_s[int(_n):]"
      || t == "int64(len(_s))" then
      true
    else if (String.stripPrefix (Pattern "byte(") t /= Nothing || String.stripPrefix (Pattern "gopurs_runtime.StringIsASCIIFast(") t /= Nothing)
      && String.stripSuffix (Pattern ")") t /= Nothing && not (hasForbiddenCall t) && not (String.contains (Pattern ";") t) then
      true
    else if String.stripPrefix (Pattern "if false { continue ") t /= Nothing then
      true
    else if String.stripPrefix (Pattern "_ = ") t /= Nothing then
      not (String.contains (Pattern "(") t)
    else if String.stripPrefix (Pattern "goto ") t /= Nothing then
      not (String.contains (Pattern "(") t)
    else if not (String.contains (Pattern " ") t) && String.stripSuffix (Pattern ":") t /= Nothing then
      true
    else if case String.stripSuffix (Pattern ": ;") t of
      Just lbl -> isSimpleIdent lbl
      Nothing -> false then
      true
    else if String.stripPrefix (Pattern "var ") t /= Nothing then
      not (hasForbiddenCall t) && not (String.contains (Pattern "(") t)
    else if String.stripPrefix (Pattern "__rslab.") t /= Nothing
      || String.stripPrefix (Pattern "__rslab := struct{") t /= Nothing
      || String.stripPrefix (Pattern "if __rslab.") t /= Nothing
      || String.stripPrefix (Pattern "__slab_ptr_") t /= Nothing then
      not (hasForbiddenCall t)
    else if String.stripPrefix (Pattern "__ascii_") t /= Nothing then
      (String.contains (Pattern "StringIsCachedASCII") t
        || String.contains (Pattern "StringIsASCIIFast") t
        || String.contains (Pattern " := false") t
        || String.contains (Pattern " := true") t)
        && not (hasForbiddenCall t)
    else if String.stripPrefix (Pattern "if uint64(") t /= Nothing
      || String.stripPrefix (Pattern "if __ascii_") t /= Nothing
      || String.stripPrefix (Pattern "__cu_") t /= Nothing then
      (String.contains (Pattern "StringCharAtCU") t || String.contains (Pattern "= true }") t)
        && not (hasForbiddenCall t)
    else if (String.contains (Pattern "OrdMapLookup") t || String.contains (Pattern "OrdMapFindMin") t || String.contains (Pattern "OrdMapFindMax") t)
      && not (hasForbiddenCall t) then
      true
    else if String.stripPrefix (Pattern "gopurs_runtime.Fail[") t /= Nothing then
      not (String.contains (Pattern ";") t)
    else if String.stripPrefix (Pattern "panic(\"") t /= Nothing && String.stripSuffix (Pattern "\")") t /= Nothing then
      not (String.contains (Pattern ";") t)
    else if String.stripPrefix (Pattern "case ") t /= Nothing && String.stripSuffix (Pattern ":") t /= Nothing then
      not (String.contains (Pattern "(") t) && not (String.contains (Pattern ";") t)
    else if case String.stripPrefix (Pattern "switch ") t >>= String.stripSuffix (Pattern " {") of
      Just v -> isSimpleIdent (String.trim v) && Set.member (String.trim v) locals
      Nothing -> false then
      true
    else if String.stripPrefix (Pattern "(!") t /= Nothing && String.stripSuffix (Pattern ")") t /= Nothing then
      not (String.contains (Pattern "(") (String.drop 2 t))
    else if String.stripPrefix (Pattern "(*") t /= Nothing && String.stripSuffix (Pattern ")(nil)") t /= Nothing then
      true
    else if String.stripPrefix (Pattern "struct{") t /= Nothing && String.stripSuffix (Pattern "}{}") t /= Nothing then
      true
    else if (String.contains (Pattern ".Type == 9") t || String.contains (Pattern ".IntVal") t)
      && not (hasForbiddenCall t) && not (String.contains (Pattern ";") t)
      && (String.stripPrefix (Pattern "(") t /= Nothing
          || String.stripPrefix (Pattern "if ") t /= Nothing
          || String.stripPrefix (Pattern "switch ") t /= Nothing
          || String.stripPrefix (Pattern "case ") t /= Nothing) then
      true
    else if isSimpleDottedIdent locals t then
      true
    else if isSliceSlabRaw locals t then
      true
    else if isNativeAdtBoxRaw t then
      true
    else
      false
isSimpleDottedIdent :: Set String -> String -> Boolean
isSimpleDottedIdent locals t =
  let parts = String.split (Pattern ".") t
  in case Array.uncons parts of
    Just { head, tail } ->
      not (Array.null tail)
        && Set.member head locals
        && Array.all isSimpleIdent parts
    Nothing -> false
isSliceSlabRaw :: Set String -> String -> Boolean
isSliceSlabRaw locals t =
  case String.split (Pattern " = ") t of
    [ lhs, rhs ] | Set.member (String.trim lhs) locals ->
      String.stripPrefix (Pattern "__rslab.Sl") (String.trim rhs) /= Nothing
        || String.stripPrefix (Pattern "make([]") (String.trim rhs) /= Nothing
    _ -> case String.split (Pattern " := ") t of
      [ lhs, rhs ] | isSimpleIdent (String.trim lhs) ->
        String.stripPrefix (Pattern "[]") (String.trim rhs) /= Nothing
          && String.stripSuffix (Pattern "{}") (String.trim rhs) /= Nothing
      _ -> false
-- Recognizes the compiler-emitted pure NativeAdts Value boxing IIFE
-- (Data.Tuple / Data.Maybe / Data.Either) with no arbitrary calls.
isNativeAdtBoxRaw :: String -> Boolean
isNativeAdtBoxRaw t =
  let
    lines = map String.trim (String.split (Pattern "\n") t)
    hasForbidden s =
      String.contains (Pattern "Call_") s
        || String.contains (Pattern "Get_") s
        || String.contains (Pattern "Apply") s
        || String.contains (Pattern "Effect") s
        || String.contains (Pattern "ST") s
        || String.contains (Pattern "Ref") s
        || String.contains (Pattern "go ") s
        || String.contains (Pattern ";") s
    okLine line =
      line == "}"
        || line == "}()"
        || (String.stripPrefix (Pattern "if _v.") line /= Nothing && not (String.contains (Pattern "(") line))
        || (String.stripPrefix (Pattern "return gopurs_runtime.Value{Type: 9,") line /= Nothing && not (hasForbidden line))
  in
    case Array.uncons lines of
      Just { head: "func() gopurs_runtime.Value {", tail: rest1 } ->
        case Array.uncons rest1 of
          Just { head: bindLine, tail: rest2 } ->
            case String.stripPrefix (Pattern "_v := ") bindLine of
              Just rhs ->
                not (String.contains (Pattern "(") rhs)
                  && not (String.contains (Pattern ";") rhs)
                  && Array.all okLine rest2
              Nothing -> false
          Nothing -> false
      _ -> false
-- | Fail-closed iteration-local escape analysis for a hoisted `__rslab` buffer.
-- | Returns true iff every pointer allocated from `rslabVar` during one loop
-- | iteration is guaranteed dead before the next iteration starts:
-- | - `rslabVar` is only passed as `&<rslabVar>` to `pureFns` rslab workers.
-- | - No value tainted by such a call is returned, stored via `GoMutate`,
-- |   passed to any function outside `readOnlyScalarFns` / pure scalar runtime
-- |   helpers, or captured by any closure.
canResetHoistedRslab :: Set String -> Set String -> Set String -> String -> Array GoExpr -> Boolean
canResetHoistedRslab pureFns readOnlyScalarFns scalarPureFns rslabVar loopBody =
  case analyzeStmts Set.empty loopBody of
    Just _ -> true
    Nothing -> false
  where
  rslabAddr = "&" <> rslabVar
  rslabPat = Pattern rslabVar

  mentionsAnyTainted :: Set String -> String -> Boolean
  mentionsAnyTainted tainted text =
    Array.any (\v -> String.contains (Pattern v) text) (Array.fromFoldable tainted)

  analyzeStmts :: Set String -> Array GoExpr -> Maybe (Set String)
  analyzeStmts tainted0 stmts =
    foldl
      (\mbT stmt -> do
        tainted <- mbT
        analyzeStmt tainted stmt)
      (Just tainted0)
      stmts

  analyzeStmt :: Set String -> GoExpr -> Maybe (Set String)
  analyzeStmt tainted = case _ of
    GoAssign k rhs -> do
      isTainted <- analyzeExpr tainted rhs
      Just (if isTainted then Set.insert k tainted else Set.delete k tainted)
    GoMutate "_" rhs -> do
      _ <- analyzeExpr tainted rhs
      Just tainted
    GoMutate lhs rhs -> do
      isTainted <- analyzeExpr tainted rhs
      case String.stripPrefix (Pattern "var ") (String.trim lhs) of
        Just rest ->
          case Array.index (String.split (Pattern " ") (String.trim rest)) 0 of
            Just k | isSimpleIdent k && not (String.contains rslabPat lhs) ->
              Just (if isTainted then Set.insert k tainted else Set.delete k tainted)
            _ -> Nothing
        Nothing ->
          if isTainted || String.contains rslabPat lhs || mentionsAnyTainted tainted lhs then
            Nothing
          else
            Just tainted
    GoReturn e -> do
      isTainted <- analyzeExpr tainted e
      if isTainted then Nothing else Just tainted
    GoIfElse cond yes no -> do
      _ <- analyzeExpr tainted cond
      _ <- analyzeStmts tainted yes
      _ <- analyzeStmts tainted no
      Just tainted
    GoBlock inner -> do
      _ <- analyzeStmts tainted inner
      Just tainted
    GoFor _ inner -> do
      _ <- analyzeStmts tainted inner
      Just tainted
    GoForRange header inner ->
      if String.contains rslabPat header || mentionsAnyTainted tainted header then
        Nothing
      else do
        _ <- analyzeStmts tainted inner
        Just tainted
    other -> do
      _ <- analyzeExpr tainted other
      Just tainted

  -- Returns Just true if the expression may hold a pointer into `rslabVar`,
  -- Just false if guaranteed pointer-free / untainted, Nothing on forbidden escape.
  analyzeExpr :: Set String -> GoExpr -> Maybe Boolean
  analyzeExpr tainted = case _ of
    GoVar v ->
      if v == rslabVar then Nothing else Just (Set.member v tainted)
    GoRef (LocalReference v) ->
      if v == rslabVar then Nothing else Just (Set.member v tainted)
    GoRef (SymbolReference _) ->
      Just false
    GoString _ -> Just false
    GoInt _ -> Just false
    GoContinue _ -> Just false
    GoRaw { text } ->
      let tr = String.trim text
      in
        if String.contains rslabPat tr then
          Nothing
        else if not (mentionsAnyTainted tainted tr) then
          Just false
        else if Array.any (\v -> tr == "_ = " <> v) (Array.fromFoldable tainted) then
          Just false
        else if isSimpleDottedIdent tainted tr then
          Just (Array.last (String.split (Pattern ".") tr) /= Just "IntVal")
        else case String.stripPrefix (Pattern "(!") tr >>= String.stripSuffix (Pattern ")") of
          Just inner | isSimpleDottedIdent tainted inner -> Just false
          _ -> Nothing
    GoSelector e field -> do
      t <- analyzeExpr tainted e
      Just (if not t || field == "IntVal" then false else true)
    GoRecordFieldAccess e _ -> analyzeExpr tainted e
    GoStructAccess e _ -> analyzeExpr tainted e
    GoRecordAccess e _ -> analyzeExpr tainted e
    GoRecordAccessStatic e _ _ -> analyzeExpr tainted e
    GoConstructorAccess e _ _ _ _ -> analyzeExpr tainted e
    GoTypeAssertion e _ -> analyzeExpr tainted e
    GoBoxStructPointer _ e -> analyzeExpr tainted e
    GoBoxIntArray e -> analyzeExpr tainted e
    GoUnboxIntArray e -> analyzeExpr tainted e
    GoFreshFilterArray e -> analyzeExpr tainted e
    GoBinOp op l r -> do
      tl <- analyzeExpr tainted l
      tr <- analyzeExpr tainted r
      let isBoolOp = op == "==" || op == "!=" || op == "<" || op == "<=" || op == ">" || op == ">=" || op == "&&" || op == "||"
      Just (if isBoolOp then false else tl || tr)
    GoPrefixOp op e -> do
      t <- analyzeExpr tainted e
      Just (if op == "!" then false else t)
    GoIndex e i -> do
      te <- analyzeExpr tainted e
      ti <- analyzeExpr tainted i
      Just (te || ti)
    GoCall (GoRef (SymbolReference sym)) args
      | Just lastArg <- Array.last args
      , GoRaw { text } <- lastArg
      , String.trim text == rslabAddr ->
          if not (Set.member sym.name pureFns) then
            Nothing
          else do
            _ <- traverse (analyzeExpr tainted) (fromMaybe [] (Array.init args))
            Just (not (Set.member sym.name scalarPureFns))
    GoCall (GoRef (SymbolReference sym)) args
      | Set.member sym.name readOnlyScalarFns -> do
          _ <- traverse (analyzeExpr tainted) args
          Just false
    GoCall (GoSelector (GoVar "gopurs_runtime") m) args
      | Set.member m scalarResultPureRuntimeMethods -> do
          _ <- traverse (analyzeExpr tainted) args
          Just false
    GoCall (GoSelector obj "FloatVal") [] -> do
      _ <- analyzeExpr tainted obj
      Just false
    GoCall (GoVar v) args
      | Set.member v scalarResultGoBuiltins -> do
          _ <- traverse (analyzeExpr tainted) args
          Just false
    GoCall (GoFuncBlock ps body _) args | Array.length ps == Array.length args -> do
      argTaints <- traverse (analyzeExpr tainted) args
      let tainted' = foldl (\s (Tuple (Tuple p _) t) -> if t then Set.insert p s else Set.delete p s) tainted (Array.zip ps argTaints)
      analyzeSyncBlockReturn tainted' body
    GoCall (GoFuncLit ps body ret _) args | Array.length ps == Array.length args -> do
      argTaints <- traverse (analyzeExpr tainted) args
      let tainted' = foldl (\s (Tuple (Tuple p _) t) -> if t then Set.insert p s else Set.delete p s) tainted (Array.zip ps argTaints)
      taintedAfter <- analyzeStmts tainted' body
      analyzeExpr taintedAfter ret
    GoCall callee args -> do
      tc <- analyzeExpr tainted callee
      ta <- traverse (analyzeExpr tainted) args
      if tc || Array.any identity ta then Nothing else Just false
    GoTypeApply f _ -> do
      tf <- analyzeExpr tainted f
      if tf then Nothing else Just false
    GoConstructor _ _ _ args -> Array.any identity <$> traverse (analyzeExpr tainted) args
    GoConstructorDict _ args -> Array.any identity <$> traverse (analyzeExpr tainted) args
    GoStructValue _ _ args -> Array.any identity <$> traverse (analyzeExpr tainted) args
    GoRecordDict _ props -> Array.any identity <$> traverse (analyzeExpr tainted <<< snd) props
    GoRecordUpdateNative _ o props -> do
      to <- analyzeExpr tainted o
      tp <- traverse (analyzeExpr tainted <<< snd) props
      Just (to || Array.any identity tp)
    GoRecordUpdateDict o props -> do
      to <- analyzeExpr tainted o
      tp <- traverse (analyzeExpr tainted <<< snd) props
      Just (to || Array.any identity tp)
    GoRecordUpdateStatic o _ u1 u2 -> do
      to <- analyzeExpr tainted o
      t1 <- traverse (analyzeExpr tainted <<< snd) u1
      t2 <- traverse (analyzeExpr tainted <<< snd) u2
      Just (to || Array.any identity t1 || Array.any identity t2)
    GoIIFE k b body -> do
      tb <- analyzeExpr tainted b
      let tainted' = if tb then Set.insert k tainted else Set.delete k tainted
      analyzeExpr tainted' body
    GoBranch bs d -> do
      ts <- traverse (\(Tuple c v) -> (\_ tv -> tv) <$> analyzeExpr tainted c <*> analyzeExpr tainted v) bs
      td <- analyzeExpr tainted d
      Just (td || Array.any identity ts)
    -- Escaping closures / LetRec: reject if they mention `rslabVar` or any tainted variable.
    expr@(GoFuncBlock _ _ _) ->
      if exprMentionsIdent rslabVar expr || Array.any (\v -> exprMentionsIdent v expr) (Array.fromFoldable tainted) then
        Nothing
      else Just false
    expr@(GoFuncLit _ _ _ _) ->
      if exprMentionsIdent rslabVar expr || Array.any (\v -> exprMentionsIdent v expr) (Array.fromFoldable tainted) then
        Nothing
      else Just false
    expr@(GoLetRec _ _) ->
      if exprMentionsIdent rslabVar expr || Array.any (\v -> exprMentionsIdent v expr) (Array.fromFoldable tainted) then
        Nothing
      else Just false
    -- Statement forms in expression position (rare; fail-closed).
    _ -> Nothing

  -- Analyze a synchronous expression-level GoFuncBlock, allowing GoReturn to
  -- propagate taint to the block's result value instead of escaping the loop.
  analyzeSyncBlockReturn :: Set String -> Array GoExpr -> Maybe Boolean
  analyzeSyncBlockReturn tainted0 stmts =
    _.retTainted <$> foldl
      (\mbAcc stmt -> do
        acc <- mbAcc
        case stmt of
          GoReturn e -> do
            t <- analyzeExpr acc.tainted e
            Just (acc { retTainted = acc.retTainted || t })
          GoIfElse c y n -> do
            _ <- analyzeExpr acc.tainted c
            ty <- analyzeSyncBlockReturn acc.tainted y
            tn <- analyzeSyncBlockReturn acc.tainted n
            Just (acc { retTainted = acc.retTainted || ty || tn })
          GoBlock inner -> do
            tb <- analyzeSyncBlockReturn acc.tainted inner
            Just (acc { retTainted = acc.retTainted || tb })
          other -> do
            t' <- analyzeStmt acc.tainted other
            Just (acc { tainted = t' })
      )
      (Just { tainted: tainted0, retTainted: false })
      stmts
