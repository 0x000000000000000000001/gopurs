module Gopurs.Ast.GoAst where

import Prelude
import Data.Generic.Rep (class Generic)
import Data.Int as Int
import Data.Tuple (Tuple(..))
import Data.String as String
import Data.String (Pattern(..), Replacement(..))
import PureScript.Backend.Optimizer.CoreFn (ModuleName)
import Gopurs.Ast.GoCode (GoCode, opaqueCode)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol, generated)
import Data.Maybe (Maybe(..))
import Data.Newtype (unwrap)
import Data.Array as Array
import Data.Enum (fromEnum)
import Data.String.CodePoints as CodePoints

data GoExpr
  = GoVar String
  | GoRef GoReference
  | GoString String
  | GoInt Int
  | GoCall GoExpr (Array GoExpr)
  | GoTypeApply GoExpr (Array GoType)
  | GoSelector GoExpr String
  | GoBlock (Array GoExpr)
  | GoReturn GoExpr
  | GoAssign String GoExpr
  | GoRecordDict GoType (Array (Tuple String GoExpr))
  | GoRecordUpdateDict GoExpr (Array (Tuple String GoExpr))
  | GoRecordUpdateStatic GoExpr Int (Array (Tuple Int GoExpr)) (Array (Tuple String GoExpr))
  | GoRecordUpdateNative GoType GoExpr (Array (Tuple String GoExpr))
  | GoIIFE String GoExpr GoExpr
  | GoLetRec (Array (Tuple String GoExpr)) GoExpr
  | GoRecordAccess GoExpr String
  | GoStructAccess GoExpr String
  | GoRecordFieldAccess GoExpr String
  | GoRecordAccessStatic GoExpr Int Int
  | GoConstructor String GoSymbol (Array GoType) (Array GoExpr)
  | GoConstructorDict String (Array GoExpr)
  | GoConstructorAccess GoExpr GoSymbol (Array GoType) Int Boolean
  | GoBranch (Array (Tuple GoExpr GoExpr)) GoExpr
  | GoBinOp String GoExpr GoExpr
  | GoPrefixOp String GoExpr
  | GoTypeAssertion GoExpr GoType
  | GoIndex GoExpr GoExpr
  -- Retain the operand and its imports until the final rendering.
  | GoBoxStructPointer String GoExpr
  -- Keep these conversions structured until the array consumer is known.
  | GoBoxIntArray GoExpr
  | GoUnboxIntArray GoExpr
  -- Only the intrinsic filter's private []Value buffer may carry this marker.
  | GoFreshFilterArray GoExpr
  | GoRaw GoCode
  | GoFor String (Array GoExpr)
  | GoForRange String (Array GoExpr)
  | GoContinue String
  | GoMutate String GoExpr
  | GoIfElse GoExpr (Array GoExpr) (Array GoExpr)
  -- A native function body with explicit returns, including loop bodies.
  -- Parameter grouping and runtime wrappers are chosen before printing.
  | GoFuncBlock (Array (Tuple String GoType)) (Array GoExpr) GoType
  | GoFuncLit (Array (Tuple String GoType)) (Array GoExpr) GoExpr GoType
  | GoStructValue String (Array GoType) (Array GoExpr)

derive instance eqGoExpr :: Eq GoExpr

type GoBinding =
  { identifier :: GoSymbol
  , expression :: GoExpr
  , goType :: GoType
  }

data GoDecl
  = GoCachedValue GoBinding
  | GoStructDecl
      { name :: GoSymbol
      , typeParams :: Array (Tuple String GoType)
      , fields :: Array (Tuple String GoType)
      }
  | GoFunctionDecl
      { name :: GoSymbol
      , params :: Array (Tuple String GoType)
      , result :: GoType
      , body :: GoExpr
      }
  | GoInitDecl GoSymbol GoExpr
  | GoForeignGetter { name :: GoSymbol, value :: GoSymbol }

type GoFile =
  { packageName :: String
  , imports :: Array String
  , declarationGroups :: Array (Array GoDecl)
  }

-- Opaque syntax carries its dependencies alongside its text. Structured
-- expressions and declarations expose their dependencies to GoImports.
rawGo :: String -> GoExpr
rawGo = GoRaw <<< opaqueCode

-- Keep the runtime tag, PureScript identity and Go names distinct.
-- structPointer is the single constructor of the instantiated name.
type StructPointer =
  { baseStructName :: String -- Runtime tag identity.
  , fullName :: String -- Fully qualified PureScript type.
  , fullPath :: String -- Instantiated Go constructor name.
  , structName :: String -- Go constructor name without type arguments.
  , symbol :: GoSymbol -- Owner of that single named Go declaration.
  , typeArgs :: Array GoType
  }

-- The caller supplies its module prefix. In particular, metadata for elided
-- constructors retains module dots; normal Go declarations supply underscores.
constructorNames :: String -> String -> { baseStructName :: String, structName :: String, symbol :: GoSymbol }
constructorNames modulePrefix constructorName =
  let suffix = modulePrefix <> "_" <> sanitizeName constructorName
      structName = "Constructor_" <> suffix
      unit = String.replaceAll (Pattern ".") (Replacement "_") modulePrefix
  in { baseStructName: "Data_" <> suffix, structName, symbol: generated unit structName }

structPointer :: forall r. { baseStructName :: String, fullName :: String, structName :: String, symbol :: GoSymbol | r } -> Array GoType -> GoType
structPointer { baseStructName, fullName, structName, symbol } typeArgs =
  TypeStructPointer { baseStructName, fullName, structName, symbol, fullPath: structTypeName structName typeArgs, typeArgs }

structTypeName :: String -> Array GoType -> String
structTypeName name args = name <> if Array.null args then "" else "[" <> String.joinWith ", " (map goTypeToStr args) <> "]"

data GoType
  = TypeValue
  | TypeInt64
  | TypeFloat64
  | TypeFloat32
  | TypeString
  | TypeBool
  | TypeUint32
  | TypeBytes
  | TypeStructPointer StructPointer
  | TypeRecord (Array (Tuple String GoType))
  | TypeInterface String
  | TypeNamed GoSymbol
  | TypePointer GoType
  | TypeNativeArray GoType
  | TypeGenericParam String
  | TypeFunc (Array GoType) GoType
  -- Valid only in a function result position; Go has no first-class tuples.
  | TypeResults (Array GoType)
  | TypeStructValue String (Array GoType)
  | TypeChurchSum (Array (Tuple String GoType)) (Array GoType)

derive instance eqGoType :: Eq GoType
derive instance ordGoType :: Ord GoType
derive instance Generic GoType _

goTypeToStr :: GoType -> String
goTypeToStr TypeInt64 = "int64"
goTypeToStr TypeFloat64 = "float64"
goTypeToStr TypeFloat32 = "float32"
goTypeToStr TypeString = "string"
goTypeToStr TypeBool = "bool"
goTypeToStr TypeUint32 = "uint32"
goTypeToStr TypeBytes = "[]byte"
goTypeToStr (TypeStructPointer { fullPath }) = "*" <> fullPath
goTypeToStr (TypeInterface name) = name
goTypeToStr (TypeNamed symbol) = symbol.name
goTypeToStr (TypePointer ty) = "*" <> goTypeToStr ty
goTypeToStr (TypeNativeArray inner) = "[]" <> goTypeToStr inner
goTypeToStr (TypeGenericParam name) = "T_" <> sanitizeName name
goTypeToStr (TypeFunc args ret) = "func(" <> String.joinWith ", " (map goTypeToStr args) <> ") " <> goTypeToStr ret
goTypeToStr (TypeResults results) = "(" <> String.joinWith ", " (map goTypeToStr results) <> ")"
goTypeToStr (TypeStructValue _ fields) = "struct{" <> String.joinWith "; " (Array.mapWithIndex (\i t -> "V" <> show i <> " " <> goTypeToStr t) fields) <> "}"
goTypeToStr (TypeChurchSum _ slots) = "struct{" <> String.joinWith "; " (Array.mapWithIndex (\i t -> "V" <> show i <> " " <> goTypeToStr t) slots) <> "}"
goTypeToStr (TypeRecord fields) = goRecordStructName fields
goTypeToStr _ = "gopurs_runtime.Value"

-- Helper identities describe Go types, independently of transport annotations.
-- Recurse through every composite so nested records cannot rename a helper.
structTypeIdentity :: String -> Array GoType -> String
structTypeIdentity name args = name <> if Array.null args then "" else "[" <> String.joinWith ", " (map goTypeIdentity args) <> "]"

goTypeIdentity :: GoType -> String
goTypeIdentity (TypeStructPointer { structName, typeArgs }) = "*" <> structTypeIdentity structName typeArgs
goTypeIdentity (TypePointer ty) = "*" <> goTypeIdentity ty
goTypeIdentity (TypeNativeArray inner) = "[]" <> goTypeIdentity inner
goTypeIdentity (TypeFunc args ret) = "func(" <> String.joinWith ", " (map goTypeIdentity args) <> ") " <> goTypeIdentity ret
goTypeIdentity (TypeResults results) = "(" <> String.joinWith ", " (map goTypeIdentity results) <> ")"
goTypeIdentity (TypeStructValue _ fields) = "struct{" <> String.joinWith "; " (Array.mapWithIndex (\i t -> "V" <> show i <> " " <> goTypeIdentity t) fields) <> "}"
goTypeIdentity (TypeChurchSum variants slots) =
  "church{" <> String.joinWith "; " (map (\(Tuple k t) -> k <> ":" <> goTypeIdentity t) variants) <> "}|"
    <> String.joinWith ";" (map goTypeIdentity slots)
goTypeIdentity (TypeRecord fields) =
  "struct{\n" <> String.joinWith "\n" (map (\(Tuple k v) -> "\t" <> recordFieldName k <> " " <> goTypeIdentity v) fields) <> "\n}"
goTypeIdentity ty = goTypeToStr ty

goRecordStructName :: Array (Tuple String GoType) -> String
goRecordStructName fields =
  "struct{\n" <> String.joinWith "\n" (map (\(Tuple k v) -> "\t" <> recordFieldName k <> " " <> goTypeToStr v) fields) <> "\n}"

-- Hex UTF-16 preserves isolated surrogates and non-ASCII record labels.
recordLabelUnits :: String -> String
recordLabelUnits = String.joinWith "" <<< map (encodePoint <<< fromEnum) <<< CodePoints.toCodePointArray
  where
  encodePoint point
    | point > 65535 = encode (55296 + div (point - 65536) 1024) <> encode (56320 + mod (point - 65536) 1024)
    | otherwise = encode point
  encode value =
    let hex = Int.toStringAs Int.hexadecimal value
    in String.take (4 - String.length hex) "0000" <> hex

-- Exported, injective field ABI matching tools/ffi-gen exportedRecordField.
-- Pure ASCII identifiers map to "P_<label>"; all other labels (empty, starting
-- with digit, non-ASCII, punctuation, isolated surrogates) map to "PX_<utf16hex>".
-- Emitting exported field names directly removes the need for go/types field
-- renaming during multi-package splitting.
recordFieldName :: String -> String
recordFieldName = memoizeName \label ->
  let
    codes = CodePoints.toCodePointArray label
    isLetter n = n == 95 || (n >= 65 && n <= 90) || (n >= 97 && n <= 122)
    isDigit n = n >= 48 && n <= 57
    isAsciiIdent = case Array.uncons codes of
      Nothing -> false
      Just { head, tail } ->
        isLetter (fromEnum head)
          && Array.all (\c -> let n = fromEnum c in isLetter n || isDigit n) tail
  in
    if isAsciiIdent then "P_" <> label
    else "PX_" <> recordLabelUnits label



capitalize :: String -> String
capitalize "" = ""
capitalize s =
  let
    firstChar = String.take 1 s
  in
    if firstChar >= "a" && firstChar <= "z" then String.toUpper firstChar <> String.drop 1 s
    else if firstChar == "_" then "_" <> capitalize (String.drop 1 s)
    else s

sanitizeName :: String -> String
sanitizeName = memoizeName sanitizeNameUncached

foreign import memoizeName :: (String -> String) -> String -> String

sanitizeNameUncached :: String -> String
sanitizeNameUncached name =
  let
    s1 = String.replaceAll (Pattern "/") (Replacement "_slash_")
      $ String.replaceAll (Pattern "\\") (Replacement "_bslash_")
      $ String.replaceAll (Pattern "<") (Replacement "_less_")
      $ String.replaceAll (Pattern ">") (Replacement "_greater_")
      $ String.replaceAll (Pattern "=") (Replacement "_eq_")
      $ String.replaceAll (Pattern "+") (Replacement "_plus_")
      $ String.replaceAll (Pattern "-") (Replacement "_minus_")
      $ String.replaceAll (Pattern "*") (Replacement "_times_")
      $ String.replaceAll (Pattern ":") (Replacement "_colon_")
      $ String.replaceAll (Pattern "|") (Replacement "_bar_")
      $ String.replaceAll (Pattern "&") (Replacement "_amp_")
      $ String.replaceAll (Pattern "^") (Replacement "_caret_")
      $ String.replaceAll (Pattern "~") (Replacement "_tilde_")
      $ String.replaceAll (Pattern "?") (Replacement "_qmark_")
      $ String.replaceAll (Pattern "!") (Replacement "_bang_")
      $ String.replaceAll (Pattern "@") (Replacement "_at_")
      $ String.replaceAll (Pattern "#") (Replacement "_hash_")
      $ String.replaceAll (Pattern "%") (Replacement "_percent_")
      $ String.replaceAll (Pattern "\"") (Replacement "_quote_")
      $ String.replaceAll (Pattern ".") (Replacement "_dot_")
      $ String.replaceAll (Pattern "'") (Replacement "_prime_")
      $ String.replaceAll (Pattern "$") (Replacement "_dollar_") name
    
    s2 = if s1 == "break" || s1 == "default" || s1 == "func" || s1 == "interface" || s1 == "select" || s1 == "case" || s1 == "defer" || s1 == "go" || s1 == "map" || s1 == "struct" || s1 == "chan" || s1 == "else" || s1 == "goto" || s1 == "package" || s1 == "switch" || s1 == "const" || s1 == "fallthrough" || s1 == "if" || s1 == "range" || s1 == "type" || s1 == "continue" || s1 == "for" || s1 == "import" || s1 == "return" || s1 == "var" || s1 == "init" || s1 == "append" || s1 == "make" || s1 == "len" || s1 == "cap" || s1 == "new" || s1 == "close" || s1 == "delete" || s1 == "complex" || s1 == "real" || s1 == "imag" || s1 == "panic" || s1 == "recover" || s1 == "print" || s1 == "println" then "go__" <> s1 else s1
    
    firstChar = String.take 1 s2
  in
    if firstChar == "0" || firstChar == "1" || firstChar == "2" || firstChar == "3" || firstChar == "4" || firstChar == "5" || firstChar == "6" || firstChar == "7" || firstChar == "8" || firstChar == "9" then "X_" <> s2
    else if s2 == "" then "X_empty"
    else s2

getStructName :: String -> Maybe ModuleName -> String -> String
getStructName modNameStr mbMod ctorName =
  let
    modNamePart = case mbMod of
      Just mn -> sanitizeName (String.replaceAll (Pattern ".") (Replacement "_") (unwrap mn))
      Nothing -> modNameStr
  in
    (constructorNames modNamePart ctorName).baseStructName

-- Pure constant expressions have no side effects, no free local variables,
-- no cross-module ordering dependencies, and cannot panic. Safe to evaluate
-- or hoist out of any function body.
isPureConstantExpr :: GoExpr -> Boolean
isPureConstantExpr = case _ of
  GoInt _ -> true
  GoString _ -> true
  GoPrefixOp "-" inner -> isPureConstantExpr inner
  GoRaw { text, imports } ->
    (Array.null imports || imports == [ "gopurs/output/gopurs_runtime" ])
      && (text == "true" || text == "false" || isNumericLiteral text || isPureConstSliceLiteral text)
  GoCall (GoVar name) [ arg ] | name == "int64" || name == "float64" || name == "float32" -> isPureConstantExpr arg
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) args -> case fn, args of
    "Int", [ a ] -> isPureConstantExpr a
    "Bool", [ a ] -> isPureConstantExpr a
    "Float", [ a ] -> isPureConstantExpr a
    "Str", [ a ] -> isPureConstantExpr a
    "StrWithCodeUnits", [ a, b ] -> isPureConstantExpr a && isPureConstantExpr b
    "NegativeZero", [] -> true
    "FloatArray", [ a ] -> isPureConstantExpr a
    "StringArray", [ a ] -> isPureConstantExpr a
    "BoxTypedSlice", [ a, GoRef (SymbolReference _) ] -> isPureConstantExpr a
    "InternRecordShape", xs -> Array.all isPureConstantExpr xs
    "InternRecordKeys1", xs -> Array.all isPureConstantExpr xs
    "InternRecordKeys2", xs -> Array.all isPureConstantExpr xs
    "InternRecordKeys3", xs -> Array.all isPureConstantExpr xs
    "InternRecordKeys4", xs -> Array.all isPureConstantExpr xs
    "InternRecordKeys5", xs -> Array.all isPureConstantExpr xs
    _, [ GoRef (SymbolReference _) ] | isRuntimeFuncName fn -> true
    _, _ -> false
  GoCall (GoSelector (GoVar "math") fn) args -> case fn, args of
    "NaN", [] -> true
    "Inf", [ a ] -> isPureConstantExpr a
    _, _ -> false
  GoBoxIntArray inner -> isPureConstantExpr inner
  GoRecordDict (TypeRecord _) props -> Array.all (\(Tuple _ e) -> isPureConstantExpr e) props
  GoBoxStructPointer _ inner -> isPureConstantExpr inner
  GoConstructor "" _ _ args -> Array.all isPureConstantExpr args
  _ -> false

-- Top-level GoCachedValue expressions have no enclosing local scope, so
-- embedded stateless function literals (e.g. from ClosedAdtHoist inlining
-- same-module stateless `.rodata` getters) can initialize an eager package
-- `var` without sync.Once.
isPureTopLevelConstantExpr :: GoExpr -> Boolean
isPureTopLevelConstantExpr = case _ of
  e | isStatelessFuncExpr e -> true
  GoBoxStructPointer _ inner -> isPureTopLevelConstantExpr inner
  GoConstructor "" _ _ args -> Array.all isPureTopLevelConstantExpr args
  e -> isPureConstantExpr e

isNumericLiteral :: String -> Boolean
isNumericLiteral text =
  let len = String.length text
  in len > 0 && Array.all (\c -> (c >= 48 && c <= 57) || c == 46 || c == 45 || c == 43 || c == 101 || c == 69)
    (map fromEnum (CodePoints.toCodePointArray text)) && case Array.head (map fromEnum (CodePoints.toCodePointArray text)) of
      Just first -> (first >= 48 && first <= 57) || first == 45
      Nothing -> false

-- Strict lexical validator for pure constant native Go slice literals emitted
-- by LiteralExprs.array (scalar slices and flat scalar-field struct slices).
-- Fails closed on any variable reference, function call, or package selector.
isPureConstSliceLiteral :: String -> Boolean
isPureConstSliceLiteral raw =
  let s = String.trim raw
  in case String.stripSuffix (Pattern "}") s of
    Nothing -> false
    Just withoutClose ->
      case String.stripPrefix (Pattern "[]int64{") withoutClose of
        Just body -> checkScalarList isConstInt64Expr body
        Nothing -> case String.stripPrefix (Pattern "[]float64{") withoutClose of
          Just body -> checkScalarList isConstFloat64Expr body
          Nothing -> case String.stripPrefix (Pattern "[]bool{") withoutClose of
            Just body -> checkScalarList isConstBoolExpr body
            Nothing -> case String.stripPrefix (Pattern "[]string{") withoutClose of
              Just body -> checkConstStringList body
              Nothing -> case String.stripPrefix (Pattern "[]struct{") withoutClose of
                Just rest -> checkConstStructSlice rest
                Nothing -> false
  where
  isIntLiteral txt =
    let cps = map fromEnum (CodePoints.toCodePointArray txt)
    in case Array.uncons cps of
      Nothing -> false
      Just { head, tail } ->
        if head == 45 then not (Array.null tail) && Array.all (\c -> c >= 48 && c <= 57) tail
        else (head >= 48 && head <= 57) && Array.all (\c -> c >= 48 && c <= 57) tail

  isConstInt64Expr part =
    let p = String.trim part
    in case String.stripPrefix (Pattern "int64(") p >>= String.stripSuffix (Pattern ")") of
      Just inner -> isIntLiteral (String.trim inner)
      Nothing -> isIntLiteral p

  isConstFloat64Expr part =
    let p = String.trim part
    in p == "gopurs_runtime.NegativeZero()"
      || case String.stripPrefix (Pattern "float64(") p >>= String.stripSuffix (Pattern ")") of
           Just inner -> isNumericLiteral (String.trim inner)
           Nothing -> isNumericLiteral p

  isConstBoolExpr part =
    let p = String.trim part
    in p == "true" || p == "false"

  isConstScalarFieldExpr part =
    isConstInt64Expr part || isConstFloat64Expr part || isConstBoolExpr part || isSingleQuotedGoString (String.trim part)

  checkScalarList :: (String -> Boolean) -> String -> Boolean
  checkScalarList pred body =
    let trimmed = String.trim body
    in if trimmed == "" then true
       else Array.all pred (String.split (Pattern ",") trimmed)

  isSingleQuotedGoString :: String -> Boolean
  isSingleQuotedGoString txt =
    let
      cps = map fromEnum (CodePoints.toCodePointArray txt)
      n = Array.length cps
      go idx esc
        | idx >= n - 1 = not esc
        | otherwise = case Array.index cps idx of
            Nothing -> false
            Just c ->
              if esc then go (idx + 1) false
              else if c == 92 then go (idx + 1) true
              else if c == 34 || c == 10 || c == 13 then false
              else go (idx + 1) false
    in n >= 2
      && Array.index cps 0 == Just 34
      && Array.index cps (n - 1) == Just 34
      && go 1 false

  checkConstStringList :: String -> Boolean
  checkConstStringList body =
    let cps = map fromEnum (CodePoints.toCodePointArray (String.trim body))
        n = Array.length cps
    in if n == 0 then true
       else scanStrings cps n 0

  scanStrings :: Array Int -> Int -> Int -> Boolean
  scanStrings cps n startIdx =
    let i = skipWs cps n startIdx
    in if i >= n then false
       else if Array.index cps i /= Just 34 then false
       else case scanQuoted cps n (i + 1) false of
         Nothing -> false
         Just afterQuote ->
           let j = skipWs cps n afterQuote
           in if j >= n then true
              else if Array.index cps j == Just 44 then scanStrings cps n (j + 1)
              else false

  skipWs :: Array Int -> Int -> Int -> Int
  skipWs cps n idx = case Array.index cps idx of
    Just c | c == 32 || c == 9 || c == 10 || c == 13 -> skipWs cps n (idx + 1)
    _ -> idx

  scanQuoted :: Array Int -> Int -> Int -> Boolean -> Maybe Int
  scanQuoted cps n idx esc
    | idx >= n = Nothing
    | otherwise = case Array.index cps idx of
        Nothing -> Nothing
        Just c ->
          if esc then scanQuoted cps n (idx + 1) false
          else if c == 92 then scanQuoted cps n (idx + 1) true
          else if c == 34 then Just (idx + 1)
          else if c == 10 || c == 13 then Nothing
          else scanQuoted cps n (idx + 1) false

  checkConstStructSlice :: String -> Boolean
  checkConstStructSlice rest = case String.indexOf (Pattern "}{") rest of
    Nothing -> false
    Just idx ->
      let
        fieldsText = String.take idx rest
        elemBody = String.trim (String.drop (idx + 2) rest)
        elemPrefix = "struct{" <> fieldsText <> "}{"
      in
        isSimpleScalarStructFields fieldsText &&
          (if elemBody == "" then true else scanStructElems elemPrefix elemBody)

  isSimpleScalarStructFields :: String -> Boolean
  isSimpleScalarStructFields fieldsText =
    let
      lines = Array.filter (\l -> l /= "") (map String.trim (String.split (Pattern "\n") fieldsText))
      validField line = case String.split (Pattern " ") line of
        [ fname, ftype ] ->
          String.take 2 fname == "P_"
            && (ftype == "int64" || ftype == "float64" || ftype == "bool" || ftype == "string" || ftype == "uint32")
        _ -> false
    in not (Array.null lines) && Array.all validField lines

  scanStructElems :: String -> String -> Boolean
  scanStructElems elemPrefix remaining =
    case String.stripPrefix (Pattern elemPrefix) (String.trim remaining) of
      Nothing -> false
      Just afterPrefix ->
        case findClosingBraceOutsideStrings afterPrefix of
          Nothing -> false
          Just closeIdx ->
            let
              fieldVals = String.take closeIdx afterPrefix
              rest = String.trim (String.drop (closeIdx + 1) afterPrefix)
              valsOk = checkFieldValues fieldVals
            in
              if not valsOk then false
              else if rest == "" then true
              else case String.stripPrefix (Pattern ",") rest of
                Just nextElems -> scanStructElems elemPrefix nextElems
                Nothing -> false

  findClosingBraceOutsideStrings :: String -> Maybe Int
  findClosingBraceOutsideStrings txt = go 0 false false
    where
    cps = map fromEnum (CodePoints.toCodePointArray txt)
    n = Array.length cps
    go idx inStr esc
      | idx >= n = Nothing
      | otherwise = case Array.index cps idx of
          Nothing -> Nothing
          Just c ->
            if inStr then
              if esc then go (idx + 1) true false
              else if c == 92 then go (idx + 1) true true
              else if c == 34 then go (idx + 1) false false
              else go (idx + 1) true false
            else if c == 34 then go (idx + 1) true false
            else if c == 125 then Just idx
            else if c == 123 then Nothing
            else go (idx + 1) false false

  checkFieldValues :: String -> Boolean
  checkFieldValues body =
    let
      rawCps = CodePoints.toCodePointArray body
      cps = map fromEnum rawCps
      n = Array.length cps
      go startIdx idx inStr esc acc
        | idx >= n =
            if inStr then Nothing
            else Just (Array.snoc acc (CodePoints.fromCodePointArray (Array.slice startIdx n rawCps)))
        | otherwise = case Array.index cps idx of
            Nothing -> Nothing
            Just c ->
              if inStr then
                if esc then go startIdx (idx + 1) true false acc
                else if c == 92 then go startIdx (idx + 1) true true acc
                else if c == 34 then go startIdx (idx + 1) false false acc
                else go startIdx (idx + 1) true false acc
              else if c == 34 then go startIdx (idx + 1) true false acc
              else if c == 44 then
                let part = CodePoints.fromCodePointArray (Array.slice startIdx idx rawCps)
                in go (idx + 1) (idx + 1) false false (Array.snoc acc part)
              else go startIdx (idx + 1) false false acc
    in case go 0 0 false false [] of
      Nothing -> false
      Just xs -> not (Array.null xs) && Array.all isConstScalarFieldExpr xs

isRuntimeFuncName :: String -> Boolean
isRuntimeFuncName = case _ of
  "Func" -> true
  "Func2" -> true
  "Func3" -> true
  "Func4" -> true
  "Func5" -> true
  "Func6" -> true
  "Func7" -> true
  "Func8" -> true
  "Func9" -> true
  "Func10" -> true
  _ -> false

-- Top-level stateless gopurs_runtime.Func..Func10 expressions wrap a package-level
-- function or non-capturing function literal stored in static .rodata. They
-- allocate zero heap memory and return an identical function pointer on every
-- call, so they need neither var cache_ nor sync.Once.
isStatelessFuncExpr :: GoExpr -> Boolean
isStatelessFuncExpr = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ arg ] | isRuntimeFuncName fn -> isStaticFuncArg arg
  GoCall (GoVar name) [ arg ] | isQualifiedRuntimeFuncName name -> isStaticFuncArg arg
  _ -> false
  where
  isQualifiedRuntimeFuncName name = case String.stripPrefix (Pattern "gopurs_runtime.") name of
    Just rest -> isRuntimeFuncName rest
    Nothing -> false
  isStaticFuncArg = case _ of
    GoRef _ -> true
    GoFuncLit _ _ _ _ -> true
    GoFuncBlock _ _ _ -> true
    _ -> false

-- A top-level getter whose body is just a zero-arg call to another Get_* getter
-- needs no cache_ var or sync.Once: the target getter already caches or computes
-- the value directly.
isAliasGetterExpr :: String -> GoExpr -> Boolean
isAliasGetterExpr selfIdentifier = case _ of
  GoCall (GoRef (SymbolReference sym)) [] ->
    String.take 4 sym.name == "Get_" && sym.name /= ("Get_" <> selfIdentifier)
  _ -> false
