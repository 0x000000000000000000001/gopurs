module Gopurs.Ast.Printer where

import Prelude
import Data.Array as Array
import Data.Either (Either)
import Data.Foldable (any, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoDecl(..), GoBinding, GoFile, GoType(..), goTypeToStr, isAliasGetterExpr, isPureTopLevelConstantExpr, isStatelessFuncExpr, recordFieldName, recordLabelUnits, sanitizeName)
import Gopurs.Ast.GoCode (BoundGoCode, renderBoundCode)
import Gopurs.Ast.GoSymbol (GoSymbol, RenderContext, referenceName)
import Gopurs.Ast.Printer.Builder (Out, emit, emitMany, withOut)
import Gopurs.Ast.Walk (anyGoExprChild, flattenBlocks)
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass
import PureScript.Backend.Optimizer.FfiSupport (hashString)

foreign import escapeGoStringImpl :: String -> String

escapeGoString :: String -> String
escapeGoString = escapeGoStringImpl

quoteGoString :: String -> String
quoteGoString s = "\"" <> escapeGoString s <> "\""

type AliasMap = Map.Map GoType String

-- | Write elements separated by `separator`, with no leading separator.
writeJoined :: forall a. String -> (Out -> a -> Out) -> Out -> Array a -> Out
writeJoined separator write = go 0
  where
  go i out xs = case Array.index xs i of
    Nothing -> out
    Just x -> go (i + 1) (write (if i == 0 then out else emit out separator) x) xs

writeSeparated :: String -> Out -> Array GoExpr -> Out
writeSeparated = writeSeparatedWith Map.empty

writeSeparatedWith :: AliasMap -> String -> Out -> Array GoExpr -> Out
writeSeparatedWith aliases separator out exprs = writeJoined separator (writeGoExprWith aliases) out exprs

writeStatements :: Out -> Array GoExpr -> Out
writeStatements = writeStatementsWith Map.empty

writeStatementsWith :: AliasMap -> Out -> Array GoExpr -> Out
writeStatementsWith aliases out stmts =
  let
    flat = flattenBlocks stmts
    n = Array.length flat
    go i acc
      | i >= n = acc
      | otherwise = case Array.index flat i of
          Nothing -> acc
          Just stmt ->
            let
              o0 = if i == 0 then acc else emit acc "\n"
              o1 = case stmt of
                GoAssign name e ->
                  let
                    a1 = writeBindingRhsWith aliases (emitMany o0 [ name, " := " ]) e
                  in
                    if name == "_" || varReadInStmts name flat (i + 1) then a1
                    else emitMany a1 [ "\n_ = ", name ]
                _ -> writeGoExprWith aliases o0 stmt
            in
              go (i + 1) o1
  in
    go 0 out

isRawScopeBarrier :: String -> Boolean
isRawScopeBarrier text =
  String.contains (Pattern "{") text
    || String.contains (Pattern "}") text
    || String.contains (Pattern ":=") text
    || String.contains (Pattern "var ") text
    || String.contains (Pattern "case ") text
    || String.contains (Pattern "default:") text
    || String.contains (Pattern "const ") text
    || String.contains (Pattern "type ") text

-- Conservative, zero-allocation reachability check for local variable reads.
-- Returns `true` ONLY when Go is guaranteed to observe an unshadowed read of
-- `name` in the remaining statements of the current block, making `_ = name`
-- redundant. Returns `false` on any raw code or potential shadowing barrier.
varReadInStmts :: String -> Array GoExpr -> Int -> Boolean
varReadInStmts name stmts = go
  where
  n = Array.length stmts
  go i
    | i >= n = false
    | otherwise = case Array.index stmts i of
        Nothing -> false
        Just stmt -> case stmt of
          GoAssign v rhs ->
            if varReadInExpr name rhs then true
            else if v == name then false
            else go (i + 1)
          GoRaw code ->
            if isRawScopeBarrier code.text then false
            else go (i + 1)
          GoMutate _ rhs ->
            if varReadInExpr name rhs then true
            else go (i + 1)
          _ ->
            if varReadInExpr name stmt then true
            else go (i + 1)

varReadInExpr :: String -> GoExpr -> Boolean
varReadInExpr name = go
  where
  go = case _ of
    GoVar v -> v == name
    GoBlock stmts -> varReadInStmts name (flattenBlocks stmts) 0
    GoRecordUpdateStatic orig _ updates fallback ->
      go orig
        || ( not (isStaticUpdateLocal name)
              && (any (\(Tuple _ e) -> go e) updates || any (\(Tuple _ e) -> go e) fallback)
          )
    GoRecordUpdateNative _ orig updates ->
      go orig || (name /= "clone" && any (\(Tuple _ e) -> go e) updates)
    GoIIFE v binding body -> go binding || (v /= name && go body)
    GoLetRec bindings body ->
      not (any (\(Tuple v _) -> v == name) bindings)
        && (any (\(Tuple _ e) -> go e) bindings || go body)
    GoFor _ stmts -> varReadInStmts name (flattenBlocks stmts) 0
    GoForRange rangeStmt stmts ->
      not (String.contains (Pattern name) rangeStmt)
        && varReadInStmts name (flattenBlocks stmts) 0
    GoIfElse cond yes no ->
      go cond
        || varReadInStmts name (flattenBlocks yes) 0
        || varReadInStmts name (flattenBlocks no) 0
    GoFuncBlock params stmts _ ->
      not (any (\(Tuple p _) -> p == name) params)
        && varReadInStmts name (flattenBlocks stmts) 0
    GoFuncLit params stmts retExpr _ ->
      not (any (\(Tuple p _) -> p == name) params)
        && varReadInStmts name (flattenBlocks (Array.snoc stmts (GoReturn retExpr))) 0
    other -> anyGoExprChild go other

  isStaticUpdateLocal v =
    v == "origVal" || v == "r" || v == "newVals" || v == "newR" || v == "clone" || v == "keys" || v == "v0" || v == "v1"

writeExprArray :: Out -> Array GoExpr -> Out
writeExprArray = writeExprArrayWith Map.empty

writeExprArrayWith :: AliasMap -> Out -> Array GoExpr -> Out
writeExprArrayWith aliases out exprs = writeSeparatedWith aliases ", " out exprs

-- | Write a Go type, substituting hoisted top-level record aliases.
writeGoType :: AliasMap -> Out -> GoType -> Out
writeGoType aliases out ty = case ty of
  TypeRecord fields -> case Map.lookup ty aliases of
    Just aliasName -> emit out aliasName
    Nothing -> writeRecordStruct aliases out fields
  TypeStructPointer { structName, typeArgs } ->
    let out1 = emitMany out [ "*", structName ]
    in if Array.null typeArgs then out1
       else emit (writeJoined ", " (writeGoType aliases) (emit out1 "[") typeArgs) "]"
  TypePointer inner ->
    writeGoType aliases (emit out "*") inner
  TypeNativeArray inner ->
    writeGoType aliases (emit out "[]") inner
  TypeFunc args ret ->
    let out1 = writeJoined ", " (writeGoType aliases) (emit out "func(") args
    in writeGoType aliases (emit out1 ") ") ret
  TypeResults results ->
    if Array.null results then out
    else emit (writeJoined ", " (writeGoType aliases) (emit out "(") results) ")"
  TypeStructValue _ fields ->
    let
      n = Array.length fields
      go i acc
        | i >= n = acc
        | otherwise = case Array.index fields i of
            Nothing -> acc
            Just fty ->
              let o0 = if i == 0 then acc else emit acc "; "
              in go (i + 1) (writeGoType aliases (emitMany o0 [ "V", show i, " " ]) fty)
    in
      emit (go 0 (emit out "struct{")) "}"
  TypeChurchSum _ slots ->
    writeGoType aliases out (TypeStructValue "" slots)
  _ ->
    emit out (goTypeToStr ty)

writeRecordStruct :: AliasMap -> Out -> Array (Tuple String GoType) -> Out
writeRecordStruct aliases out fields
  | Array.null fields = emit out "struct{}"
  | otherwise =
      let
        out1 = emit out "struct{\n"
        out2 = writeJoined "\n" (\o (Tuple k v) -> writeGoType aliases (emitMany o [ "\t", recordFieldName k, " " ]) v) out1 fields
      in
        emit out2 "\n}"

writeTypeArgs :: AliasMap -> Out -> Array GoType -> Out
writeTypeArgs aliases out typeArgs
  | Array.null typeArgs = out
  | otherwise = emit (writeJoined ", " (writeGoType aliases) (emit out "[") typeArgs) "]"

-- A short declaration (or blank assignment) provides no type for nil.
-- Other expression positions retain the surrounding Go type context.
printBindingRhs :: GoExpr -> String
printBindingRhs expr = withOut (\out -> writeBindingRhs out expr)

writeBindingRhs :: Out -> GoExpr -> Out
writeBindingRhs = writeBindingRhsWith Map.empty

writeBindingRhsWith :: AliasMap -> Out -> GoExpr -> Out
writeBindingRhsWith aliases out (GoConstructor _ structName typeArgs []) =
  emit (writeTypeArgs aliases (emitMany out [ "(*", structName.name ]) typeArgs) ")(nil)"
writeBindingRhsWith aliases out expr = writeGoExprWith aliases out expr

printGoExpr :: GoExpr -> String
printGoExpr goExpr = withOut (\out -> writeGoExpr out goExpr)

writeGoExpr :: Out -> GoExpr -> Out
writeGoExpr = writeGoExprWith Map.empty

writeGoExprWith :: AliasMap -> Out -> GoExpr -> Out
writeGoExprWith aliases out goExpr = case goExpr of
  GoVar name ->
    emit out name
  GoRef reference ->
    emit out (referenceName reference)
  GoString s ->
    emitMany out [ "\"", escapeGoString s, "\"" ]
  GoInt i ->
    emit out (show i)
  GoRaw code ->
    emit out code.text
  GoCall f args ->
    emit (writeExprArrayWith aliases (emit (writeGoExprWith aliases out f) "(") args) ")"
  GoTypeApply f types ->
    writeTypeArgs aliases (writeGoExprWith aliases out f) types
  GoSelector obj field ->
    emitMany (writeGoExprWith aliases out obj) [ ".", field ]
  GoBinOp op left right ->
    writeBinOpWith aliases out op left right
  GoPrefixOp op expr ->
    writePrefixOpWith aliases out op expr
  GoTypeAssertion expr t ->
    emit (writeGoType aliases (emit (writeGoExprWith aliases out expr) ".(") t) ")"
  GoIndex expr index ->
    emit (writeGoExprWith aliases (emitMany (writeGoExprWith aliases (emit out "(") expr) [ ")[" ]) index) "]"
  GoBoxStructPointer tag expr ->
    emit (writeGoExprWith aliases (emitMany out [ "gopurs_runtime.Value{Type: 9, IntVal: ", tag, ", UnsafePtr: unsafe.Pointer(" ]) expr) ")}"
  GoBoxIntArray expr ->
    emit (writeGoExprWith aliases (emit out "gopurs_runtime.IntArray(") expr) ")"
  GoUnboxIntArray expr ->
    emit (writeGoExprWith aliases (emit out "gopurs_runtime.UnboxIntArray(") expr) ")"
  GoFreshFilterArray expr ->
    writeGoExprWith aliases out expr
  GoRecordDict goType props ->
    writeRecordDictWith aliases out goType props
  GoRecordUpdateDict orig props ->
    writeRecordUpdateDictWith aliases out orig props
  GoRecordUpdateStatic orig size updates fallbackUpdates ->
    writeRecordUpdateStaticWith aliases out orig size updates fallbackUpdates
  GoRecordUpdateNative goType orig updates ->
    writeRecordUpdateNativeWith aliases out goType orig updates
  GoRecordAccess obj prop ->
    emitMany (writeGoExprWith aliases (emit out "gopurs_runtime.RecordGet(") obj) [ ", ", quoteGoString prop, ")" ]
  GoStructAccess obj prop ->
    emitMany (writeGoExprWith aliases out obj) [ ".", prop ]
  GoRecordFieldAccess obj label ->
    emitMany (writeGoExprWith aliases out obj) [ ".", recordFieldName label ]
  GoRecordAccessStatic obj size idx ->
    writeRecordAccessStaticWith aliases out obj size idx
  GoConstructor tag structName typeArgs args ->
    writeConstructorWith aliases out tag structName typeArgs args
  GoConstructorDict tag args ->
    writeConstructorDictWith aliases out tag args
  GoConstructorAccess obj structName typeArgs idx isNative ->
    writeConstructorAccessWith aliases out obj structName typeArgs idx isNative
  GoStructValue adtName fields exprs ->
    writeStructValueWith aliases out adtName fields exprs
  GoBlock stmts ->
    writeStatementsWith aliases out stmts
  GoReturn e ->
    writeGoExprWith aliases (emit out "return ") e
  GoAssign name e ->
    writeAssignExprWith aliases out name e
  GoIIFE name binding body ->
    writeIifeWith aliases out name binding body
  GoLetRec bindings body ->
    writeLetRecWith aliases out bindings body
  GoBranch branches def ->
    writeBranchWith aliases out branches def
  GoFor label stmts ->
    writeForWith aliases out label stmts
  GoForRange rangeStmt stmts ->
    writeForRangeWith aliases out rangeStmt stmts
  GoContinue label ->
    emitMany out [ "continue ", label ]
  GoIfElse cond trueStmts falseStmts ->
    writeIfElseWith aliases out cond trueStmts falseStmts
  GoMutate name expr ->
    writeGoExprWith aliases (emitMany out [ name, " = " ]) expr
  GoFuncBlock params stmts retType ->
    writeFuncBlockWith aliases out params stmts retType
  GoFuncLit params stmts retExpr retType ->
    writeGoExprWith aliases out (GoFuncBlock params (stmts <> [ GoReturn retExpr ]) retType)

-- Operators

writeBinOpWith :: AliasMap -> Out -> String -> GoExpr -> GoExpr -> Out
writeBinOpWith aliases out op left right =
  let
    out1 = emitMany (writeGoExprWith aliases (emit out "(") left) [ ") ", op, " (" ]
  in
    emit (writeGoExprWith aliases out1 right) ")"

-- Keep a dereferenced slice usable as a postfix operand as well as a full
-- expression: *(pointer)[0] indexes the pointer, while (*(pointer))[0]
-- indexes the slice. Some native array consumers append indexing/slicing.
writePrefixOpWith :: AliasMap -> Out -> String -> GoExpr -> Out
writePrefixOpWith aliases out "*" expr =
  emit (writeGoExprWith aliases (emit out "(*(") expr) "))"
writePrefixOpWith aliases out op expr =
  emit (writeGoExprWith aliases (emitMany out [ op, "(" ]) expr) ")"

-- Records and structs

writeRecordDictWith :: AliasMap -> Out -> GoType -> Array (Tuple String GoExpr) -> Out
writeRecordDictWith aliases out goType props = case goType of
  TypeRecord _ ->
    let
      out1 = emit (writeGoType aliases out goType) "{"
      out2 = writeExprArrayWith aliases out1 (map (\(Tuple _ v) -> v) props)
    in
      emit out2 "}"
  TypeStructPointer { structName, typeArgs } ->
    let
      capitalize s = String.toUpper (String.take 1 s) <> String.drop 1 s
      out1 = emit (writeTypeArgs aliases (emitMany out [ "(&", structName ]) typeArgs) "{"
      out2 = writeJoined ", " (\o (Tuple k v) -> writeGoExprWith aliases (emitMany o [ capitalize k, ": " ]) v) out1 props
    in
      emit out2 "})"
  _ ->
    case Array.length props of
      0 -> emit out "gopurs_runtime.RecordDict0()"
      1 -> case Array.index props 0 of
        Just (Tuple k0 v0) ->
          let out1 = emitMany out [ "gopurs_runtime.RecordDict1(", quoteGoString k0, ", " ]
          in emit (writeGoExprWith aliases out1 v0) ")"
        Nothing -> out
      2 -> case Tuple (Array.index props 0) (Array.index props 1) of
        Tuple (Just (Tuple k0 v0)) (Just (Tuple k1 v1)) ->
          let out1 = emitMany out [ "gopurs_runtime.RecordDict2(", quoteGoString k0, ", ", quoteGoString k1, ", " ]
          in emit (writeExprArrayWith aliases out1 [ v0, v1 ]) ")"
        _ -> out
      3 -> case Tuple (Tuple (Array.index props 0) (Array.index props 1)) (Array.index props 2) of
        Tuple (Tuple (Just (Tuple k0 v0)) (Just (Tuple k1 v1))) (Just (Tuple k2 v2)) ->
          let out1 = emitMany out [ "gopurs_runtime.RecordDict3(", quoteGoString k0, ", ", quoteGoString k1, ", ", quoteGoString k2, ", " ]
          in emit (writeExprArrayWith aliases out1 [ v0, v1, v2 ]) ")"
        _ -> out
      4 -> case Tuple (Tuple (Array.index props 0) (Array.index props 1)) (Tuple (Array.index props 2) (Array.index props 3)) of
        Tuple (Tuple (Just (Tuple k0 v0)) (Just (Tuple k1 v1))) (Tuple (Just (Tuple k2 v2)) (Just (Tuple k3 v3))) ->
          let out1 = emitMany out [ "gopurs_runtime.RecordDict4(", quoteGoString k0, ", ", quoteGoString k1, ", ", quoteGoString k2, ", ", quoteGoString k3, ", " ]
          in emit (writeExprArrayWith aliases out1 [ v0, v1, v2, v3 ]) ")"
        _ -> out
      5 -> case Tuple (Tuple (Array.index props 0) (Array.index props 1)) (Tuple (Tuple (Array.index props 2) (Array.index props 3)) (Array.index props 4)) of
        Tuple (Tuple (Just (Tuple k0 v0)) (Just (Tuple k1 v1))) (Tuple (Tuple (Just (Tuple k2 v2)) (Just (Tuple k3 v3))) (Just (Tuple k4 v4))) ->
          let out1 = emitMany out [ "gopurs_runtime.RecordDict5(", quoteGoString k0, ", ", quoteGoString k1, ", ", quoteGoString k2, ", ", quoteGoString k3, ", ", quoteGoString k4, ", " ]
          in emit (writeExprArrayWith aliases out1 [ v0, v1, v2, v3, v4 ]) ")"
        _ -> out
      _ ->
        let
          keysStr = String.joinWith ", " (map (\(Tuple k _) -> quoteGoString k) props)
          out1 = emitMany out [ "gopurs_runtime.RecordDictInterned([]string{", keysStr, "}, []gopurs_runtime.Value{" ]
          out2 = writeExprArrayWith aliases out1 (map (\(Tuple _ v) -> v) props)
        in
          emit out2 "})"

writeRecordUpdateDictWith :: AliasMap -> Out -> GoExpr -> Array (Tuple String GoExpr) -> Out
writeRecordUpdateDictWith aliases out orig props =
  let
    keysStr = String.joinWith ", " (map (\(Tuple k _) -> quoteGoString k) props)
    writeGeneric o =
      let
        out1 = emitMany o [ "gopurs_runtime.RecordSetDict(" ]
        out2 = writeGoExprWith aliases out1 orig
        out3 = emitMany out2 [ ", []string{", keysStr, "}, []gopurs_runtime.Value{" ]
        out4 = writeExprArrayWith aliases out3 (map (\(Tuple _ v) -> v) props)
      in
        emit out4 "})"
  in
    case Array.length props of
      1 -> case props of
        [ Tuple k v ] ->
          let
            out1 = emitMany out [ "gopurs_runtime.RecordUpdate1(" ]
            out2 = writeGoExprWith aliases out1 orig
            out3 = emitMany out2 [ ", ", quoteGoString k, ", " ]
          in
            emit (writeGoExprWith aliases out3 v) ")"
        _ -> writeGeneric out
      2 -> case props of
        [ Tuple k1 v1, Tuple k2 v2 ] ->
          let
            out1 = emitMany out [ "gopurs_runtime.RecordUpdate2(" ]
            out2 = writeGoExprWith aliases out1 orig
            out3 = emitMany out2 [ ", ", quoteGoString k1, ", " ]
            out4 = writeGoExprWith aliases out3 v1
            out5 = emitMany out4 [ ", ", quoteGoString k2, ", " ]
          in
            emit (writeGoExprWith aliases out5 v2) ")"
        _ -> writeGeneric out
      3 -> case props of
        [ Tuple k1 v1, Tuple k2 v2, Tuple k3 v3 ] ->
          let
            out1 = emitMany out [ "gopurs_runtime.RecordUpdate3(" ]
            out2 = writeGoExprWith aliases out1 orig
            out3 = emitMany out2 [ ", ", quoteGoString k1, ", " ]
            out4 = writeGoExprWith aliases out3 v1
            out5 = emitMany out4 [ ", ", quoteGoString k2, ", " ]
            out6 = writeGoExprWith aliases out5 v2
            out7 = emitMany out6 [ ", ", quoteGoString k3, ", " ]
          in
            emit (writeGoExprWith aliases out7 v3) ")"
        _ -> writeGeneric out
      _ -> writeGeneric out

writeRecordUpdateStaticWith
  :: AliasMap
  -> Out
  -> GoExpr
  -> Int
  -> Array (Tuple Int GoExpr)
  -> Array (Tuple String GoExpr)
  -> Out
writeRecordUpdateStaticWith aliases out orig size updates fallbackUpdates =
  let
    structName = if size >= 6 then "gopurs_runtime.RecordData" else "gopurs_runtime.RecordData" <> show size
    typeVal = if size >= 6 then "gopurs_runtime.TypeRecordData" else "gopurs_runtime.TypeRecord" <> show size
    writeFallback o =
      let
        fallbackKeys = String.joinWith ", " (map (\(Tuple k _) -> quoteGoString k) fallbackUpdates)
        out1 = emitMany o [ "gopurs_runtime.RecordUpdateDict(origVal, []string{", fallbackKeys, "}, []gopurs_runtime.Value{" ]
      in
        emit (writeExprArrayWith aliases out1 (map (\(Tuple _ v) -> v) fallbackUpdates)) "})"
    writeUpdates withBracket o =
      writeJoined "\n"
        ( \acc (Tuple idx val) ->
            let
              head = if withBracket then "newVals[" else "clone.V"
              suffix = if withBracket then "] = " else " = "
            in
              writeGoExprWith aliases (emitMany acc [ head, show idx, suffix ]) val
        )
        o
        updates
  in
    if size >= 6 then
      let
        out1 = emit out "func() gopurs_runtime.Value {\norigVal := "
        out2 = writeGoExprWith aliases out1 orig
        out3 = emitMany out2 [ "\nif origVal.Type != ", typeVal, " {\nreturn " ]
        out4 = writeFallback out3
        out5 = emitMany out4 [ "\n}\nr := (*", structName, ")(origVal.UnsafePtr)\nnewVals := make([]gopurs_runtime.Value, len(r.Vals))\ncopy(newVals, r.Vals)\n" ]
        out6 = emitMany (writeUpdates true out5) [ "\n" ]
        out7 = emitMany out6 [ "newR := gopurs_runtime.RecordData{Keys: r.Keys, Vals: newVals, Shape: r.Shape}\nreturn gopurs_runtime.Value{Type: ", typeVal, ", UnsafePtr: unsafe.Pointer(&newR)}\n}()" ]
      in
        out7
    else if size == 2 then
      let
        out1 = emit out "func() gopurs_runtime.Value {\norigVal := "
        out2 = writeGoExprWith aliases out1 orig
        out3 = emitMany out2 [ "\nif origVal.Type != ", typeVal, " && origVal.Type != gopurs_runtime.TypeRecord2Int32 {\nreturn " ]
        out4 = writeFallback out3
        out5 = emit out4 "\n}\nkeys, v0, v1 := gopurs_runtime.RecordFields2(origVal)\n"
        out6 = writeJoined "\n"
          (\o (Tuple idx value) -> writeGoExprWith aliases (emitMany o [ "v", show idx, " = " ]) value)
          out5 updates
      in
        emit out6 "\nreturn gopurs_runtime.RecordShape2(keys, v0, v1)\n}()"
    else
      let
        out1 = emit out "func() gopurs_runtime.Value {\norigVal := "
        out2 = writeGoExprWith aliases out1 orig
        out3 = emitMany out2 [ "\nif origVal.Type != ", typeVal, " {\nreturn " ]
        out4 = writeFallback out3
        out5 = emitMany out4 [ "\n}\nclone := *((*", structName, ")(origVal.UnsafePtr))\n" ]
        out6 = emitMany (writeUpdates false out5) [ "\n" ]
        out7 = emitMany out6 [ "return gopurs_runtime.Value{Type: ", typeVal, ", UnsafePtr: unsafe.Pointer(&clone)}\n}()" ]
      in
        out7

writeRecordUpdateNativeWith :: AliasMap -> Out -> GoType -> GoExpr -> Array (Tuple String GoExpr) -> Out
writeRecordUpdateNativeWith aliases out goType orig updates =
  let
    flatUpdates = flattenNativeRecordUpdates orig updates
    out1 = emit (writeGoType aliases (emit out "func() ") goType) " {\nclone := "
    out2 = writeGoExprWith aliases out1 orig
    out3 = writeJoined "\n" (\o (Tuple path val) -> writeGoExprWith aliases (emitMany o [ "clone.", path, " = " ]) val) (emit out2 "\n") flatUpdates
  in
    emit out3 "\nreturn clone\n}()"

flattenNativeRecordUpdates :: GoExpr -> Array (Tuple String GoExpr) -> Array (Tuple String GoExpr)
flattenNativeRecordUpdates orig updates =
  if not (isPureRecordPath orig) then
    map (\(Tuple prop val) -> Tuple (recordFieldName prop) val) updates
  else
    (foldl step { seen: Set.empty, out: [] } updates).out
  where
  isPureRecordPath = case _ of
    GoVar _ -> true
    GoRecordFieldAccess inner _ -> isPureRecordPath inner
    GoSelector inner _ -> isPureRecordPath inner
    GoStructAccess inner _ -> isPureRecordPath inner
    _ -> false

  step acc (Tuple prop val) =
    let
      canFlatten = not (Set.member prop acc.seen)
      seen' = Set.insert prop acc.seen
    in
      if canFlatten then
        { seen: seen', out: acc.out <> expand (GoRecordFieldAccess orig prop) (recordFieldName prop) val }
      else
        { seen: seen', out: Array.snoc acc.out (Tuple (recordFieldName prop) val) }

  hasMatchingSlotUpdate expectedOrig args =
    Array.any identity
      (Array.mapWithIndex
        (\k arg ->
          let slotOrig = GoSelector expectedOrig ("V" <> show k)
          in case arg of
            GoRecordUpdateNative _ innerOrig _ -> innerOrig == slotOrig
            GoStructValue _ _ innerArgs -> hasMatchingSlotUpdate slotOrig innerArgs
            _ -> arg == slotOrig)
        args)

  expand expectedOrig prefix = case _ of
    GoRecordUpdateNative _ innerOrig innerUpdates | innerOrig == expectedOrig ->
      (foldl
        (\a (Tuple p v) ->
          let
            pField = prefix <> "." <> recordFieldName p
          in
            if not (Set.member p a.seen) then
              { seen: Set.insert p a.seen, out: a.out <> expand (GoRecordFieldAccess expectedOrig p) pField v }
            else
              { seen: a.seen, out: Array.snoc a.out (Tuple pField v) })
        { seen: Set.empty, out: [] }
        innerUpdates).out
    GoStructValue _ _ args | hasMatchingSlotUpdate expectedOrig args ->
      Array.concat $ Array.mapWithIndex
        (\k arg ->
          let
            slotName = "V" <> show k
            slotOrig = GoSelector expectedOrig slotName
            slotPath = prefix <> "." <> slotName
          in
            if arg == slotOrig then []
            else expand slotOrig slotPath arg)
        args
    other -> [ Tuple prefix other ]

writeRecordAccessStaticWith :: AliasMap -> Out -> GoExpr -> Int -> Int -> Out
writeRecordAccessStaticWith aliases out obj size idx =
  if size >= 6 then
    emitMany (writeGoExprWith aliases (emit out "((*gopurs_runtime.RecordData)(") obj) [ ".UnsafePtr)).Vals[", show idx, "]" ]
  else if size == 2 then
    emitMany (writeGoExprWith aliases (emit out "gopurs_runtime.RecordAt2(") obj) [ ", ", show idx, ")" ]
  else
    emitMany (writeGoExprWith aliases (emitMany out [ "((*gopurs_runtime.RecordData", show size, ")(" ]) obj) [ ".UnsafePtr)).V", show idx ]

-- Constructors and struct values

writeConstructorWith :: AliasMap -> Out -> String -> GoSymbol -> Array GoType -> Array GoExpr -> Out
writeConstructorWith aliases out tag structName typeArgs args =
  if Array.null args then
    emit out "nil"
  else if tag == "" then
    let
      out1 = emit (writeTypeArgs aliases (emitMany out [ "(&", structName.name ]) typeArgs) "{"
      out2 = foldl
        (\acc (Tuple i arg) ->
          let acc' = if i > 0 then emit acc ", " else acc
          in writeGoExprWith aliases (emitMany acc' [ "V", show i, ": " ]) arg)
        out1
        (Array.mapWithIndex Tuple args)
    in
      emit out2 "})"
  else
    let out1 = emit (writeTypeArgs aliases (emitMany out [ "(&", structName.name ]) typeArgs) "{1, "
    in emit (writeExprArrayWith aliases out1 args) "})"

writeConstructorDictWith :: AliasMap -> Out -> String -> Array GoExpr -> Out
writeConstructorDictWith aliases out tag args =
  let len = Array.length args
  in
    if len <= 5 then
      let out1 = emitMany out [ "gopurs_runtime.Constructor", show len, "(\"", tag, "\"", (if len > 0 then ", " else "") ]
      in emit (writeExprArrayWith aliases out1 args) ")"
    else
      let out1 = emitMany out [ "gopurs_runtime.Constructor(\"", tag, "\", []gopurs_runtime.Value{" ]
      in emit (writeExprArrayWith aliases out1 args) "})"

writeConstructorAccessWith :: AliasMap -> Out -> GoExpr -> GoSymbol -> Array GoType -> Int -> Boolean -> Out
writeConstructorAccessWith aliases out obj structName typeArgs idx isNative =
  if isNative then
    emitMany (writeGoExprWith aliases (emit out "(") obj) [ ").V", show idx ]
  else
    let out1 = emit (writeTypeArgs aliases (emitMany out [ "(*", structName.name ]) typeArgs) ")("
    in emitMany (writeGoExprWith aliases out1 obj) [ ".UnsafePtr).V", show idx ]

writeStructValueWith :: AliasMap -> Out -> String -> Array GoType -> Array GoExpr -> Out
writeStructValueWith aliases out adtName fields exprs =
  let out1 = emit (writeGoType aliases out (TypeStructValue adtName fields)) "{"
  in emit (writeExprArrayWith aliases out1 exprs) "}"

-- Control flow, bindings, and functions

writeAssignExprWith :: AliasMap -> Out -> String -> GoExpr -> Out
writeAssignExprWith aliases out name e =
  let
    out1 = emitMany out [ name, " := " ]
    out2 = writeBindingRhsWith aliases out1 e
  in
    emitMany out2 [ "\n_ = ", name ]

writeIifeWith :: AliasMap -> Out -> String -> GoExpr -> GoExpr -> Out
writeIifeWith aliases out name binding body =
  let
    out1 = emit out "func() gopurs_runtime.Value {\n"
    out2 =
      if name == "_" then
        writeBindingRhsWith aliases (emitMany out1 [ name, " = " ]) binding
      else
        let assigned = writeBindingRhsWith aliases (emitMany out1 [ name, " := " ]) binding
        in if varReadInExpr name body then assigned else emitMany assigned [ "\n_ = ", name ]
  in
    case body of
      GoBlock _ -> emit (writeGoExprWith aliases (emit out2 "\n") body) "\n}()"
      _ -> emit (writeGoExprWith aliases (emit out2 "\nreturn ") body) "\n}()"

writeLetRecWith :: AliasMap -> Out -> Array (Tuple String GoExpr) -> GoExpr -> Out
writeLetRecWith aliases out bindings body =
  let
    out1 = emit out "func() gopurs_runtime.Value {\n"
    out2 = emitMany (writeJoined "\n" (\o (Tuple name _) -> emitMany o [ "var ", name, " gopurs_runtime.Value" ]) out1 bindings) [ "\n" ]
    unusedBindings = Array.filter
      (\(Tuple name _) -> not (varReadInExpr name body || any (\(Tuple _ e) -> varReadInExpr name e) bindings))
      bindings
    out3 =
      if Array.null unusedBindings then out2
      else emitMany (writeJoined "\n" (\o (Tuple name _) -> emitMany o [ "_ = ", name ]) out2 unusedBindings) [ "\n" ]
    out4 = emitMany (writeJoined "\n" (\o (Tuple name expr) -> writeGoExprWith aliases (emitMany o [ name, " = " ]) expr) out3 bindings) [ "\n" ]
  in
    emit (writeGoExprWith aliases (emit out4 "return ") body) "\n}()"

writeBranchWith :: AliasMap -> Out -> Array (Tuple GoExpr GoExpr) -> GoExpr -> Out
writeBranchWith aliases out branches def =
  let
    out1 = emit out "func() gopurs_runtime.Value {\n"
    out2 = writeJoined "\n"
      ( \o (Tuple cond t) ->
          emit (writeGoExprWith aliases (emit (writeGoExprWith aliases (emitMany o [ "if (" ]) cond) ").IntVal != 0 {\nreturn ") t) "\n}"
      )
      out1
      branches
  in
    emit (writeGoExprWith aliases (emit out2 "\nreturn ") def) "\n}()"

writeForWith :: AliasMap -> Out -> String -> Array GoExpr -> Out
writeForWith aliases out label stmts =
  let
    out1 =
      if label == "" then emit out "for {\n"
      else emitMany out [ label, ":\nfor {\nif false { continue ", label, " }\n" ]
  in
    emit (writeStatementsWith aliases out1 stmts) "\n}"

writeForRangeWith :: AliasMap -> Out -> String -> Array GoExpr -> Out
writeForRangeWith aliases out rangeStmt stmts =
  let out1 = emitMany out [ "for ", rangeStmt, " {\n" ]
  in emit (writeStatementsWith aliases out1 stmts) "\n}"

writeIfElseWith :: AliasMap -> Out -> GoExpr -> Array GoExpr -> Array GoExpr -> Out
writeIfElseWith aliases out cond trueStmts falseStmts =
  let
    out1 = emit (writeGoExprWith aliases (emit out "if ") cond) " {\n"
    out2 = writeStatementsWith aliases out1 trueStmts
  in
    if Array.null falseStmts then emit out2 "\n}"
    else emit (writeStatementsWith aliases (emit out2 "\n} else {\n") falseStmts) "\n}"

writeFuncBlockWith :: AliasMap -> Out -> Array (Tuple String GoType) -> Array GoExpr -> GoType -> Out
writeFuncBlockWith aliases out params stmts retType =
  let
    out1 = emit out "func("
    out2 = writeParamsWith aliases out1 params
    out3 = emit (writeGoType aliases (emit out2 ") ") retType) " {\n"
  in
    emit (writeStatementsWith aliases out3 stmts) "\n}"

printGoDeclVar :: GoBinding -> String
printGoDeclVar binding = withOut (\out -> writeGoDeclVar out binding)

writeGoDeclVar :: Out -> GoBinding -> Out
writeGoDeclVar = writeGoDeclVarWith Map.empty

writeGoDeclVarWith :: AliasMap -> Out -> GoBinding -> Out
writeGoDeclVarWith aliases out { identifier: symbol, expression, goType } =
  let
    identifier = symbol.name
  in
    if (goType == TypeValue && isStatelessFuncExpr expression) || isAliasGetterExpr identifier expression then
      let
        noinline =
          if goType == TypeValue && isStatelessFuncExpr expression && exprReturnsComplexClosure expression then
            "//go:noinline\n"
          else
            ""
        out1 = emit (writeGoType aliases (emitMany out [ noinline, "func Get_", identifier, "() " ]) goType) " {\n\treturn "
        out2 = writeGoExprWith aliases out1 expression
      in
        emit out2 "\n}"
    else if isPureTopLevelConstantExpr expression then
      let
        out1 = emit (writeGoType aliases (emitMany out [ "var cache_", identifier, " " ]) goType) " = "
        out2 = writeGoExprWith aliases out1 expression
        out3 = emit (writeGoType aliases (emitMany out2 [ "\nfunc Get_", identifier, "() " ]) goType) " {\n\treturn cache_"
      in
        emitMany out3 [ identifier, "\n}" ]
    else
      let
        out1 = emit (writeGoType aliases (emitMany out [ "var cache_", identifier, " " ]) goType) ("\nvar once_" <> identifier <> " sync.Once\nfunc Get_" <> identifier <> "() ")
        out2 = emit (writeGoType aliases out1 goType) (" {\n\tonce_" <> identifier <> ".Do(func() {\n\t\tcache_" <> identifier <> " = ")
        out3 = writeGoExprWith aliases out2 expression
      in
        emitMany out3 [ "\n\t})\n\treturn cache_", identifier, "\n}" ]

printGoDecl :: GoDecl -> String
printGoDecl decl = withOut (\out -> writeGoDecl out decl)

writeGoDecl :: Out -> GoDecl -> Out
writeGoDecl = writeGoDeclWith Map.empty

writeGoDeclWith :: AliasMap -> Out -> GoDecl -> Out
writeGoDeclWith aliases out = case _ of
  GoCachedValue binding -> writeGoDeclVarWith aliases out binding
  GoStructDecl { name, typeParams, fields } ->
    let
      out0 = emitMany out [ "type ", name.name ]
      out1 = if Array.null typeParams then out0 else emit (writeParamsWith aliases (emit out0 "[") typeParams) "]"
      out2 = emit out1 " struct {\n\t"
      out3 = writeJoined "\n\t" (\o (Tuple field ty) -> writeGoType aliases (emitMany o [ field, " " ]) ty) out2 fields
    in
      emit out3 "\n}\n"
  GoFunctionDecl { name, params, result, body } ->
    let
      optBody = TailReturnPass.optimizeWithParams (Set.fromFoldable (map fst params)) body
      noinline =
        if String.contains (Pattern "___gopurs_cold_") name.name || returnsLoopClosure optBody then
          "//go:noinline\n"
        else
          ""
      out1 = emitMany out [ noinline, "func ", name.name, "(" ]
      out2 = writeParamsWith aliases out1 params
      out3 = emit (writeGoType aliases (emit out2 ") ") result) " {\n"
    in
      emit (writeGoExprWith aliases out3 optBody) "\n}"
  GoInitDecl symbol body ->
    emit (writeGoExprWith aliases (emitMany out
      [ "//gopurs:init-v1:", recordLabelUnits symbol.owner, ":", recordLabelUnits symbol.name
      , "\nfunc init() {\n" ]) body) "\n}\n"
  GoForeignGetter { name, value } ->
    emitMany out [ "func ", name.name, "() gopurs_runtime.Value {\n\treturn ", value.name, "\n}" ]

returnsLoopClosure :: GoExpr -> Boolean
returnsLoopClosure = case _ of
  GoBlock [ GoReturn expr ] -> exprReturnsComplexClosure expr
  GoBlock [ GoAssign _ rhs, GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionData") _) ] ->
    exprReturnsComplexClosure rhs
  GoBlock [ GoAssign _ rhs1, GoAssign _ rhs2, GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionDataPair") _) ] ->
    exprReturnsComplexClosure rhs1 || exprReturnsComplexClosure rhs2
  GoReturn expr -> exprReturnsComplexClosure expr
  _ -> false

-- Go's cross-package inliner clones closure bodies from export data without
-- re-running inlining on calls inside those cloned closures. Prevent outer
-- wrappers that return closures containing loops or nested closures from being
-- inlined across packages so inner hot loops retain full Go inlining.
exprReturnsComplexClosure :: GoExpr -> Boolean
exprReturnsComplexClosure = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionData") [ fn, native ] ->
    exprReturnsComplexClosure fn || exprReturnsComplexClosure native
  GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionDataPair") [ fn, native, unboxed ] ->
    exprReturnsComplexClosure fn || exprReturnsComplexClosure native || exprReturnsComplexClosure unboxed
  GoCall (GoSelector (GoVar "gopurs_runtime") _) [ arg ] -> exprReturnsComplexClosure arg
  GoCall (GoVar name) [ arg ] | String.indexOf (Pattern "gopurs_runtime.") name == Just 0 ->
    exprReturnsComplexClosure arg
  GoFuncBlock _ stmts _ -> any hasInnerClosureOrLoop stmts
  GoFuncLit _ stmts body _ -> any hasInnerClosureOrLoop stmts || hasInnerClosureOrLoop body
  _ -> false
  where
  hasInnerClosureOrLoop = case _ of
    GoFor _ _ -> true
    GoForRange _ _ -> true
    GoFuncBlock _ _ _ -> true
    GoFuncLit _ _ _ _ -> true
    GoBranch _ _ -> true
    GoIIFE _ _ _ -> true
    GoLetRec _ _ -> true
    GoBlock inner -> any hasInnerClosureOrLoop inner
    GoReturn expr -> hasInnerClosureOrLoop expr
    GoAssign _ expr -> hasInnerClosureOrLoop expr
    GoMutate _ expr -> hasInnerClosureOrLoop expr
    GoIfElse cond y n -> hasInnerClosureOrLoop cond || any hasInnerClosureOrLoop y || any hasInnerClosureOrLoop n
    GoCall fn args -> hasInnerClosureOrLoop fn || any hasInnerClosureOrLoop args
    GoTypeApply expr _ -> hasInnerClosureOrLoop expr
    GoSelector expr _ -> hasInnerClosureOrLoop expr
    GoRecordDict _ fields -> any (hasInnerClosureOrLoop <<< snd) fields
    GoRecordUpdateDict base fields -> hasInnerClosureOrLoop base || any (hasInnerClosureOrLoop <<< snd) fields
    GoRecordUpdateStatic base _ indexed named -> hasInnerClosureOrLoop base || any (hasInnerClosureOrLoop <<< snd) indexed || any (hasInnerClosureOrLoop <<< snd) named
    GoRecordUpdateNative _ base fields -> hasInnerClosureOrLoop base || any (hasInnerClosureOrLoop <<< snd) fields
    GoRecordAccess expr _ -> hasInnerClosureOrLoop expr
    GoStructAccess expr _ -> hasInnerClosureOrLoop expr
    GoRecordFieldAccess expr _ -> hasInnerClosureOrLoop expr
    GoRecordAccessStatic expr _ _ -> hasInnerClosureOrLoop expr
    GoConstructor _ _ _ args -> any hasInnerClosureOrLoop args
    GoConstructorDict _ args -> any hasInnerClosureOrLoop args
    GoConstructorAccess expr _ _ _ _ -> hasInnerClosureOrLoop expr
    GoBinOp _ l r -> hasInnerClosureOrLoop l || hasInnerClosureOrLoop r
    GoPrefixOp _ expr -> hasInnerClosureOrLoop expr
    GoTypeAssertion expr _ -> hasInnerClosureOrLoop expr
    GoIndex expr idx -> hasInnerClosureOrLoop expr || hasInnerClosureOrLoop idx
    GoBoxStructPointer _ expr -> hasInnerClosureOrLoop expr
    GoBoxIntArray expr -> hasInnerClosureOrLoop expr
    GoUnboxIntArray expr -> hasInnerClosureOrLoop expr
    GoFreshFilterArray expr -> hasInnerClosureOrLoop expr
    GoStructValue _ _ args -> any hasInnerClosureOrLoop args
    _ -> false

printParams :: Array (Tuple String GoType) -> String
printParams params = withOut (\out -> writeParams out params)

writeParams :: Out -> Array (Tuple String GoType) -> Out
writeParams = writeParamsWith Map.empty

writeParamsWith :: AliasMap -> Out -> Array (Tuple String GoType) -> Out
writeParamsWith aliases = writeJoined ", " (\o (Tuple name ty) -> writeGoType aliases (emitMany o [ name, " " ]) ty)

-- | Collect repeated anonymous record struct types in a GoFile and assign them
-- | deterministic exported top-level Go type aliases (`type GRec_<owner>_<hash> = struct{...}`).
-- | Go type aliases preserve exact structural identity across packages with zero casts.
collectRecordAliases :: Array (Array GoDecl) -> { aliases :: AliasMap, decls :: Array (Tuple String GoType) }
collectRecordAliases groups =
  case extractOwner groups of
    Nothing -> { aliases: Map.empty, decls: [] }
    Just owner ->
      let
        topCounts = foldl (\acc grp -> foldl (flip collectDeclRecords) acc grp) Map.empty groups
      in
        if Map.isEmpty topCounts then { aliases: Map.empty, decls: [] }
        else
          let
            maxDepth = foldl (\acc (Tuple ty _) -> max acc (recordDepth ty)) 0 (Map.toUnfoldable topCounts :: Array (Tuple GoType Int))
            hoisted = sweepDepth maxDepth topCounts []
          in
            if Array.null hoisted then { aliases: Map.empty, decls: [] }
            else buildAliasTable owner hoisted
  where
  extractOwner groups_ = map cleanOwner (Array.findMap (Array.findMap declOwner) groups_)
  cleanOwner raw =
    let stripped = fromMaybe raw (String.stripPrefix (Pattern "generated/") raw)
    in sanitizeName (fromMaybe stripped (String.stripPrefix (Pattern "ffi/") stripped))
  declOwner = case _ of
    GoCachedValue { identifier } -> Just identifier.owner
    GoStructDecl { name } -> Just name.owner
    GoFunctionDecl { name } -> Just name.owner
    GoInitDecl symbol _ -> Just symbol.owner
    GoForeignGetter { name } -> Just name.owner

  hasGenericParam = case _ of
    TypeGenericParam _ -> true
    TypeRecord fields -> any (hasGenericParam <<< snd) fields
    TypeStructPointer { typeArgs } -> any hasGenericParam typeArgs
    TypePointer inner -> hasGenericParam inner
    TypeNativeArray inner -> hasGenericParam inner
    TypeFunc args ret -> hasGenericParam ret || any hasGenericParam args
    TypeResults results -> any hasGenericParam results
    TypeStructValue _ fields -> any hasGenericParam fields
    TypeChurchSum variants slots -> any (hasGenericParam <<< snd) variants || any hasGenericParam slots
    _ -> false

  recordDepth = case _ of
    TypeRecord fields -> 1 + foldl (\acc (Tuple _ ty) -> max acc (recordDepth ty)) 0 fields
    TypeStructPointer { typeArgs } -> foldl (\acc ty -> max acc (recordDepth ty)) 0 typeArgs
    TypePointer inner -> recordDepth inner
    TypeNativeArray inner -> recordDepth inner
    TypeFunc args ret -> max (recordDepth ret) (foldl (\acc ty -> max acc (recordDepth ty)) 0 args)
    TypeResults results -> foldl (\acc ty -> max acc (recordDepth ty)) 0 results
    TypeStructValue _ fields -> foldl (\acc ty -> max acc (recordDepth ty)) 0 fields
    TypeChurchSum _ slots -> foldl (\acc ty -> max acc (recordDepth ty)) 0 slots
    _ -> 0

  addTopRecords :: Int -> GoType -> Map.Map GoType Int -> Map.Map GoType Int
  addTopRecords delta ty acc = case ty of
    TypeRecord fields ->
      if not (Array.null fields) && not (hasGenericParam ty) then
        Map.alter (\prev -> Just (fromMaybe 0 prev + delta)) ty acc
      else
        foldl (\m (Tuple _ fty) -> addTopRecords delta fty m) acc fields
    TypeStructPointer { typeArgs } -> foldl (\m a -> addTopRecords delta a m) acc typeArgs
    TypePointer inner -> addTopRecords delta inner acc
    TypeNativeArray inner -> addTopRecords delta inner acc
    TypeFunc args ret -> addTopRecords delta ret (foldl (\m a -> addTopRecords delta a m) acc args)
    TypeResults results -> foldl (\m a -> addTopRecords delta a m) acc results
    TypeStructValue _ fields -> foldl (\m a -> addTopRecords delta a m) acc fields
    TypeChurchSum _ slots -> foldl (\m a -> addTopRecords delta a m) acc slots
    _ -> acc

  addChildRecords :: Int -> GoType -> Map.Map GoType Int -> Map.Map GoType Int
  addChildRecords delta (TypeRecord fields) acc =
    foldl (\m (Tuple _ fty) -> addTopRecords delta fty m) acc fields
  addChildRecords _ _ acc = acc

  collectDeclRecords :: GoDecl -> Map.Map GoType Int -> Map.Map GoType Int
  collectDeclRecords decl acc = case decl of
    GoCachedValue { identifier, expression, goType } ->
      let
        -- Non-stateless / non-alias cached values print `goType` twice (var + Get_).
        tyMult = if (goType == TypeValue && isStatelessFuncExpr expression) || isAliasGetterExpr identifier.name expression then 1 else 2
      in
        collectExprRecords expression (addTopRecords tyMult goType acc)
    GoStructDecl { fields } ->
      foldl (\m (Tuple _ ty) -> addTopRecords 1 ty m) acc fields
    GoFunctionDecl { params, result, body } ->
      collectExprRecords body (addTopRecords 1 result (foldl (\m (Tuple _ ty) -> addTopRecords 1 ty m) acc params))
    GoInitDecl _ body ->
      collectExprRecords body acc
    GoForeignGetter _ ->
      acc

  collectBindingRecords :: GoExpr -> Map.Map GoType Int -> Map.Map GoType Int
  collectBindingRecords (GoConstructor _ _ typeArgs []) acc =
    foldl (\m ty -> addTopRecords 1 ty m) acc typeArgs
  collectBindingRecords expr acc = collectExprRecords expr acc

  collectExprRecords :: GoExpr -> Map.Map GoType Int -> Map.Map GoType Int
  collectExprRecords expr acc = case expr of
    GoCall f args -> foldl (\m a -> collectExprRecords a m) (collectExprRecords f acc) args
    GoTypeApply f types -> foldl (\m ty -> addTopRecords 1 ty m) (collectExprRecords f acc) types
    GoSelector obj _ -> collectExprRecords obj acc
    GoBlock stmts -> foldl (\m s -> collectExprRecords s m) acc stmts
    GoReturn e -> collectExprRecords e acc
    GoAssign _ e -> collectBindingRecords e acc
    GoRecordDict ty props ->
      let acc1 = case ty of
            TypeRecord _ -> addTopRecords 1 ty acc
            TypeStructPointer _ -> addTopRecords 1 ty acc
            _ -> acc
      in foldl (\m (Tuple _ v) -> collectExprRecords v m) acc1 props
    GoRecordUpdateDict orig props ->
      foldl (\m (Tuple _ v) -> collectExprRecords v m) (collectExprRecords orig acc) props
    GoRecordUpdateStatic orig _ updates fallback ->
      foldl (\m (Tuple _ v) -> collectExprRecords v m)
        (foldl (\m (Tuple _ v) -> collectExprRecords v m) (collectExprRecords orig acc) updates)
        fallback
    GoRecordUpdateNative ty orig updates ->
      foldl (\m (Tuple _ v) -> collectExprRecords v m) (collectExprRecords orig (addTopRecords 1 ty acc)) updates
    GoIIFE _ binding body -> collectExprRecords body (collectBindingRecords binding acc)
    GoLetRec bindings body -> collectExprRecords body (foldl (\m (Tuple _ e) -> collectExprRecords e m) acc bindings)
    GoRecordAccess obj _ -> collectExprRecords obj acc
    GoStructAccess obj _ -> collectExprRecords obj acc
    GoRecordFieldAccess obj _ -> collectExprRecords obj acc
    GoRecordAccessStatic obj _ _ -> collectExprRecords obj acc
    GoConstructor _ _ typeArgs args ->
      if Array.null args then acc
      else foldl (\m a -> collectExprRecords a m) (foldl (\m ty -> addTopRecords 1 ty m) acc typeArgs) args
    GoConstructorDict _ args -> foldl (\m a -> collectExprRecords a m) acc args
    GoConstructorAccess obj _ typeArgs _ isNative ->
      let acc1 = if isNative then acc else foldl (\m ty -> addTopRecords 1 ty m) acc typeArgs
      in collectExprRecords obj acc1
    GoBranch branches def ->
      collectExprRecords def (foldl (\m (Tuple c t) -> collectExprRecords t (collectExprRecords c m)) acc branches)
    GoBinOp _ l r -> collectExprRecords r (collectExprRecords l acc)
    GoPrefixOp _ e -> collectExprRecords e acc
    GoTypeAssertion e ty -> addTopRecords 1 ty (collectExprRecords e acc)
    GoIndex e idx -> collectExprRecords idx (collectExprRecords e acc)
    GoBoxStructPointer _ e -> collectExprRecords e acc
    GoBoxIntArray e -> collectExprRecords e acc
    GoUnboxIntArray e -> collectExprRecords e acc
    GoFreshFilterArray e -> collectExprRecords e acc
    GoFor _ stmts -> foldl (\m s -> collectExprRecords s m) acc stmts
    GoForRange _ stmts -> foldl (\m s -> collectExprRecords s m) acc stmts
    GoMutate _ e -> collectExprRecords e acc
    GoIfElse cond yes no ->
      foldl (\m s -> collectExprRecords s m)
        (foldl (\m s -> collectExprRecords s m) (collectExprRecords cond acc) yes)
        no
    GoFuncBlock params stmts ret ->
      foldl (\m s -> collectExprRecords s m)
        (addTopRecords 1 ret (foldl (\m (Tuple _ ty) -> addTopRecords 1 ty m) acc params))
        stmts
    GoFuncLit params stmts retExpr ret ->
      collectExprRecords retExpr
        (foldl (\m s -> collectExprRecords s m)
          (addTopRecords 1 ret (foldl (\m (Tuple _ ty) -> addTopRecords 1 ty m) acc params))
          stmts)
    GoStructValue _ fields exprs ->
      foldl (\m e -> collectExprRecords e m) (foldl (\m ty -> addTopRecords 1 ty m) acc fields) exprs
    _ -> acc

  sweepDepth :: Int -> Map.Map GoType Int -> Array GoType -> Array GoType
  sweepDepth d counts hoisted
    | d <= 0 = hoisted
    | otherwise =
        let
          entries = Array.filter (\(Tuple ty _) -> recordDepth ty == d) (Map.toUnfoldable counts :: Array (Tuple GoType Int))
          step acc (Tuple ty cnt) =
            let
              nFields = case ty of
                TypeRecord fs -> Array.length fs
                _ -> 0
              shouldHoist = cnt >= 2 && (nFields >= 2 || d >= 2 || cnt >= 3)
            in
              if shouldHoist then
                { counts: addChildRecords 1 ty acc.counts, hoisted: Array.snoc acc.hoisted ty }
              else
                { counts: addChildRecords cnt ty acc.counts, hoisted: acc.hoisted }
          next = foldl step { counts, hoisted } entries
        in
          sweepDepth (d - 1) next.counts next.hoisted

  buildAliasTable :: String -> Array GoType -> { aliases :: AliasMap, decls :: Array (Tuple String GoType) }
  buildAliasTable owner hoisted =
    let
      byHash = foldl
        (\acc ty ->
          let
            keyStr = goTypeToStr ty
            h = hashString keyStr
          in
            Map.alter (\prev -> Just (Array.snoc (fromMaybe [] prev) (Tuple keyStr ty))) h acc)
        Map.empty
        hoisted
      named = Array.concatMap
        (\(Tuple h bucket) ->
          let sorted = Array.sortBy (comparing fst) bucket
          in case sorted of
            [ Tuple _ ty ] -> [ Tuple ("GRec_" <> owner <> "_" <> h) ty ]
            _ -> Array.mapWithIndex (\idx (Tuple _ ty) -> Tuple ("GRec_" <> owner <> "_" <> h <> "_" <> show idx) ty) sorted)
        (Map.toUnfoldable byHash :: Array (Tuple String (Array (Tuple String GoType))))
      sortedNamed = Array.sortBy (comparing fst) named
      aliases = Map.fromFoldable (map (\(Tuple n ty) -> Tuple ty n) sortedNamed)
    in
      { aliases, decls: sortedNamed }

printGoFile :: GoFile -> String
printGoFile file = withOut (\out -> writeGoFile out file)

printBoundGoCode :: RenderContext -> BoundGoCode -> Either String String
printBoundGoCode = renderBoundCode

-- Metadata accompanying the exact monolithic text. The parser checks lexical
-- bindings later, including opaque fragments, without inventing init ordinals.
declaredSymbols :: GoFile -> Array GoSymbol
declaredSymbols file = Array.concatMap (Array.concatMap symbols) file.declarationGroups
  where
  symbols = case _ of
    GoCachedValue { identifier, expression, goType } ->
      let
        prefixes =
          if (goType == TypeValue && isStatelessFuncExpr expression) || isAliasGetterExpr identifier.name expression then [ "Get_" ]
          else if isPureTopLevelConstantExpr expression then [ "cache_", "Get_" ]
          else [ "cache_", "once_", "Get_" ]
      in map (\prefix -> identifier { name = prefix <> identifier.name }) prefixes
    GoStructDecl { name } -> [ name ]
    GoFunctionDecl { name } -> [ name ]
    GoForeignGetter { name } -> [ name ]
    GoInitDecl _ _ -> []

initializerSymbols :: GoFile -> Array GoSymbol
initializerSymbols file = Array.concatMap (Array.mapMaybe case _ of
  GoInitDecl symbol _ -> Just symbol
  _ -> Nothing) file.declarationGroups

writeGoFile :: Out -> GoFile -> Out
writeGoFile out { packageName, imports, declarationGroups } =
  let
    { aliases, decls: aliasDecls } = collectRecordAliases declarationGroups
    out1 = emitMany out [ "package ", packageName, "\n\nimport (\n" ]
    out2 = writeJoined "\n"
      ( \o path ->
          let alias = fromMaybe "" (Array.last (String.split (Pattern "/") path))
          in emitMany o [ "\t", alias, " \"", path, "\"" ]
      )
      out1
      imports
    out3 = emitMany out2 [ "\n)\n\n" ]
    out3b =
      if Array.null aliasDecls then out3
      else
        let
          writeAlias o (Tuple aliasName ty) = case ty of
            TypeRecord fields -> writeRecordStruct aliases (emitMany o [ "type ", aliasName, " = " ]) fields
            _ -> writeGoType aliases (emitMany o [ "type ", aliasName, " = " ]) ty
        in
          emit (writeJoined "\n\n" writeAlias out3 aliasDecls) "\n\n"
    writeGroup o group = writeJoined "\n\n" (writeGoDeclWith aliases) o group
    out4 = writeJoined "\n\n" writeGroup out3b declarationGroups
  in
    emit out4 "\n"
