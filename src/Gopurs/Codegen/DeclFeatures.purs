-- | Single-pass conservative feature scanner over module Go AST declarations.
-- | Computes a bitmask of structural constructs present in a module so Go-AST
-- | optimization passes whose required constructs are absent skip the module
-- | in O(1) with zero semantic change.
module Gopurs.Codegen.DeclFeatures
  ( DeclFeatures
  , scanDecls
  , hasFeature
  , hasAnyFeature
  , bitGoFor
  , bitGoForRange
  , bitSTArray
  , bitOrdMap
  , bitBoxedCtor
  , bitConstructor
  , bitFuncLit
  , bitRecord
  , bitNativeArray
  , bitNativeArrayReturn
  , bitStructValue
  , bitStructValueReturn
  , bitStringReturn
  , bitJoinWith
  , bitConcatString
  , bitApply
  , bitCharCode
  , bitGuardedMul
  , bitBoxMaybeRaw
  , bitAllInt32
  , bitStructDecl
  , bitEqFn
  , bitIfElse
  , bitSTRef
  , bitFromCodePointArray
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Int.Bits ((.&.), (.|.))
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..))
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Ast.Walk (foldGoExprChildren)

type DeclFeatures = Int

bitGoFor :: Int
bitGoFor = 1

bitGoForRange :: Int
bitGoForRange = 2

bitSTArray :: Int
bitSTArray = 4

bitOrdMap :: Int
bitOrdMap = 8

bitBoxedCtor :: Int
bitBoxedCtor = 16

bitConstructor :: Int
bitConstructor = 32

bitFuncLit :: Int
bitFuncLit = 64

bitRecord :: Int
bitRecord = 128

bitNativeArray :: Int
bitNativeArray = 256

bitNativeArrayReturn :: Int
bitNativeArrayReturn = 512

bitStructValue :: Int
bitStructValue = 1024

bitStructValueReturn :: Int
bitStructValueReturn = 2048

bitStringReturn :: Int
bitStringReturn = 4096

bitJoinWith :: Int
bitJoinWith = 8192

bitConcatString :: Int
bitConcatString = 16384

bitApply :: Int
bitApply = 32768

bitCharCode :: Int
bitCharCode = 65536

bitGuardedMul :: Int
bitGuardedMul = 131072

bitBoxMaybeRaw :: Int
bitBoxMaybeRaw = 262144

bitAllInt32 :: Int
bitAllInt32 = 524288

bitStructDecl :: Int
bitStructDecl = 1048576

bitEqFn :: Int
bitEqFn = 2097152

bitIfElse :: Int
bitIfElse = 4194304

bitSTRef :: Int
bitSTRef = 8388608

bitFromCodePointArray :: Int
bitFromCodePointArray = 16777216

hasFeature :: DeclFeatures -> Int -> Boolean
hasFeature mask bit = (mask .&. bit) /= 0

hasAnyFeature :: DeclFeatures -> Int -> Boolean
hasAnyFeature mask bits = (mask .&. bits) /= 0

scanDecls :: Array GoDecl -> DeclFeatures
scanDecls = foldl scanDecl 0

scanDecl :: Int -> GoDecl -> Int
scanDecl acc = case _ of
  GoFunctionDecl fn ->
    let
      a0 = case fn.result of
        TypeNativeArray _ -> acc .|. bitNativeArrayReturn .|. bitNativeArray
        TypeStructValue _ _ -> acc .|. bitStructValueReturn .|. bitStructValue
        TypeString -> acc .|. bitStringReturn
        _ -> acc
      a1 =
        if String.stripSuffix (Pattern "___eq") fn.name.name /= Nothing then a0 .|. bitEqFn
        else a0
      a2 = case fn.params, fn.result of
        [ Tuple _ TypeString ], TypeBool -> a1 .|. bitCharCode
        _, _ -> a1
      a3 = scanType (foldl (\m (Tuple _ ty) -> scanType m ty) a2 fn.params) fn.result
    in
      scanExpr a3 fn.body
  GoCachedValue b ->
    scanExpr (scanType acc b.goType) b.expression
  GoInitDecl _ expr ->
    scanExpr acc expr
  GoStructDecl s ->
    foldl (\m (Tuple _ ty) -> scanType m ty) (acc .|. bitStructDecl) s.fields
  GoForeignGetter _ ->
    acc

scanType :: Int -> GoType -> Int
scanType acc = case _ of
  TypeRecord fields ->
    foldl (\m (Tuple _ ty) -> scanType m ty) (acc .|. bitRecord) fields
  TypeNativeArray inner ->
    scanType (acc .|. bitNativeArray) inner
  TypeStructValue _ fields ->
    foldl scanType (acc .|. bitStructValue) fields
  TypeStructPointer { typeArgs } ->
    foldl scanType acc typeArgs
  TypePointer inner ->
    scanType acc inner
  TypeFunc args ret ->
    scanType (foldl scanType acc args) ret
  TypeResults rs ->
    foldl scanType acc rs
  TypeChurchSum fields slots ->
    foldl scanType (foldl (\m (Tuple _ ty) -> scanType m ty) acc fields) slots
  TypeInterface name ->
    scanName acc name
  _ -> acc

scanName :: Int -> String -> Int
scanName acc name =
  let
    a1 = if (acc .&. bitSTArray) == 0 && (String.contains (Pattern "STArray") name || String.contains (Pattern "MakeSlice") name || String.contains (Pattern "CloneSlice") name || String.contains (Pattern "MakeRangeSlice") name) then acc .|. bitSTArray else acc
    a2 = if (a1 .&. bitOrdMap) == 0 && (String.contains (Pattern "OrdMap") name || String.contains (Pattern "OrdStrShort") name) then a1 .|. bitOrdMap else a1
    a3 = if (a2 .&. bitJoinWith) == 0 && String.contains (Pattern "JoinWith") name then a2 .|. bitJoinWith else a2
    a4 = if (a3 .&. bitConcatString) == 0 && String.contains (Pattern "ConcatString") name then a3 .|. bitConcatString else a3
    a5 = if (a4 .&. bitCharCode) == 0 && (String.contains (Pattern "CharCode") name || String.contains (Pattern "CharToEnum") name || String.contains (Pattern "StringIsASCII") name || String.contains (Pattern "DecodeCodeUnit") name || String.contains (Pattern "StringUncons") name || String.contains (Pattern "ToCharArray") name) then a4 .|. bitCharCode else a4
    a6 = if (a5 .&. bitAllInt32) == 0 && String.contains (Pattern "AllInt32") name then a5 .|. bitAllInt32 else a5
    a7 = if (a6 .&. bitSTRef) == 0 && (name == "NewSTRef" || name == "Bool") then a6 .|. bitSTRef else a6
    a8 = if (a7 .&. bitFromCodePointArray) == 0 && String.contains (Pattern "StringFromCodePointArray") name then a7 .|. bitFromCodePointArray else a7
    a9 = if (a8 .&. bitGuardedMul) == 0 && (name == "IntMulGuardedLeft" || name == "IntMulGuardedRight" || name == "IntMul") then a8 .|. bitGuardedMul else a8
  in
    if (a9 .&. bitApply) == 0 && name == "Apply" then a9 .|. bitApply else a9

rawBitsMask :: Int
rawBitsMask = bitSTArray .|. bitOrdMap .|. bitRecord .|. bitStructValue .|. bitJoinWith .|. bitConcatString .|. bitApply .|. bitCharCode .|. bitGuardedMul .|. bitBoxMaybeRaw .|. bitAllInt32 .|. bitFromCodePointArray

scanRaw :: Int -> String -> Int
scanRaw acc text
  | (acc .&. rawBitsMask) == rawBitsMask = acc
  | otherwise =
      let
        a1 = if (acc .&. bitSTArray) == 0 && (String.contains (Pattern "STArray") text || String.contains (Pattern "MakeSlice") text || String.contains (Pattern "CloneSlice") text || String.contains (Pattern "MakeRangeSlice") text) then acc .|. bitSTArray else acc
        a2 = if (a1 .&. bitOrdMap) == 0 && (String.contains (Pattern "OrdMap") text || String.contains (Pattern "OrdStrShort") text) then a1 .|. bitOrdMap else a1
        a3 = if (a2 .&. bitRecord) == 0 && String.contains (Pattern "struct{") text then a2 .|. bitRecord else a2
        a3b = if (a3 .&. bitStructValue) == 0 && String.contains (Pattern "; V1 bool}") text then a3 .|. bitStructValue else a3
        a4 = if (a3b .&. bitJoinWith) == 0 && String.contains (Pattern "JoinWith") text then a3b .|. bitJoinWith else a3b
        a5 = if (a4 .&. bitConcatString) == 0 && String.contains (Pattern "ConcatString") text then a4 .|. bitConcatString else a4
        a6 = if (a5 .&. bitApply) == 0 && String.contains (Pattern "Apply(") text then a5 .|. bitApply else a5
        a7 = if (a6 .&. bitCharCode) == 0 && (String.contains (Pattern "CharCode") text || String.contains (Pattern "CharToEnum") text || String.contains (Pattern "StringIsASCII") text || String.contains (Pattern "DecodeCodeUnit") text || String.contains (Pattern "StringUncons") text || String.contains (Pattern "ToCharArray") text) then a6 .|. bitCharCode else a6
        a8 = if (a7 .&. bitBoxMaybeRaw) == 0 && String.contains (Pattern "Constructor_Data_Maybe_Just[") text then a7 .|. bitBoxMaybeRaw else a7
        a9 = if (a8 .&. bitFromCodePointArray) == 0 && String.contains (Pattern "StringFromCodePointArray") text then a8 .|. bitFromCodePointArray else a8
        a10 = if (a9 .&. bitGuardedMul) == 0 && (String.contains (Pattern "IntMulGuarded") text || String.contains (Pattern "IntMul(") text) then a9 .|. bitGuardedMul else a9
      in
        if (a10 .&. bitAllInt32) == 0 && String.contains (Pattern "AllInt32") text then a10 .|. bitAllInt32 else a10

scanExpr :: Int -> GoExpr -> Int
scanExpr acc expr =
  let
    a0 = case expr of
      GoFor _ _ -> acc .|. bitGoFor
      GoForRange _ _ -> acc .|. bitGoForRange
      GoIfElse _ _ _ -> acc .|. bitIfElse
      GoBoxStructPointer _ (GoConstructor _ _ _ args) ->
        if Array.null args then acc .|. bitConstructor
        else acc .|. bitBoxedCtor .|. bitConstructor
      GoBoxStructPointer _ _ -> acc .|. bitConstructor
      GoConstructor _ _ typeArgs _ ->
        foldl scanType (acc .|. bitConstructor) typeArgs
      GoFuncBlock params _ ret ->
        let
          aG = case params of
            [ Tuple "guardedLeft" TypeInt64, Tuple "guardedRight" TypeInt64 ] -> acc .|. bitFuncLit .|. bitGuardedMul
            _ -> acc .|. bitFuncLit
        in scanType (foldl (\m (Tuple _ ty) -> scanType m ty) aG params) ret
      GoFuncLit params _ _ ret ->
        scanType (foldl (\m (Tuple _ ty) -> scanType m ty) (acc .|. bitFuncLit) params) ret
      GoRecordDict ty _ -> scanType (acc .|. bitRecord) ty
      GoRecordUpdateDict _ _ -> acc .|. bitRecord
      GoRecordUpdateStatic _ _ _ _ -> acc .|. bitRecord
      GoRecordUpdateNative ty _ _ -> scanType (acc .|. bitRecord) ty
      GoRecordAccess _ _ -> acc .|. bitRecord
      GoRecordFieldAccess _ _ -> acc .|. bitRecord
      GoRecordAccessStatic _ _ _ -> acc .|. bitRecord
      GoStructValue _ tys _ -> foldl scanType (acc .|. bitStructValue) tys
      GoSelector _ field -> scanName acc field
      GoVar name -> scanName acc name
      GoRef (SymbolReference sym) -> scanName acc sym.name
      GoRef (LocalReference name) -> scanName acc name
      GoRaw { text } -> scanRaw acc text
      GoTypeApply _ tys -> foldl scanType acc tys
      GoTypeAssertion _ ty -> scanType acc ty
      GoBoxIntArray _ -> acc .|. bitNativeArray
      GoUnboxIntArray _ -> acc .|. bitNativeArray
      GoFreshFilterArray _ -> acc .|. bitNativeArray
      _ -> acc
  in
    foldGoExprChildren scanExpr a0 expr
