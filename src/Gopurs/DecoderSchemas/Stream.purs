-- Transactional decoding for schemas already proved by Admission/Programs.
-- Only successful complete parses escape; every rejection restarts the old text
-- decoder. Speculation therefore admits constructors and total scalar decoding,
-- never opaque decoders or error callbacks.
module Gopurs.DecoderSchemas.Stream (build, derivedStreamSources, supported) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (all, any, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust)
import Data.Newtype (unwrap, wrap)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Codegen.CodegenState (CodegenMetadata)
import Gopurs.DecoderSchemas.Types (Program(..), Schema(..), complete)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), goTypeToStr, rawGo, recordFieldName)
import Gopurs.Ast.GoSymbol as Symbol
import Gopurs.Ast.GoTypes (exprTypeToGoType)
import Gopurs.Ast.Printer (printGoExpr)
import PureScript.Backend.Optimizer.CoreFn (Ident(..), Literal(..), ModuleName(..), ProperName(..), Qualified(..))
import PureScript.Backend.Optimizer.CoreFn as CoreFn
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (Level)
import PureScript.Backend.Optimizer.Syntax as Syn

type Rendering =
  { metadata :: CodegenMetadata
  , owner :: String
  , recordValue :: Array (Tuple String Schema) -> String
  , constructValue :: String -> NeutralExpr -> String
  , constructValueDirect :: String -> NeutralExpr -> String
  , v2 :: Boolean
  }

type Read = { key :: String, path :: String, schema :: Schema, nullable :: Boolean }

data SlotRepr
  = SlotTagString
  | SlotScalar String
  | SlotScalarArray String
  | SlotRecordArray (Array (Tuple String String)) (Array (Tuple String GoType))
  | SlotValue

type SlotInfo =
  { index :: Int
  , read :: Read
  , repr :: SlotRepr
  }

type BoundField =
  { slot :: SlotInfo
  , optional :: Boolean
  , nullable :: Boolean
  }

data StreamParam
  = ParamValue Level
  | ParamScalar Level String
  | ParamOptionalScalar Level Level String
  | ParamScalarArray Level String
  | ParamRecordArray Level (Array (Tuple String String))

type ReturnPlan =
  { levels :: Array Level
  , params :: Array StreamParam
  , useStreamConstruct :: Boolean
  }

supported :: Schema -> Boolean
supported = case _ of
  Scalar tag -> Array.elem tag [ "Int", "Number", "String", "Boolean" ]
  Sequence child -> supported child
  Optional child -> supported child
  ObjectSchema fields ->
    let keys = map fst fields
    in Array.length (Array.nub keys) == Array.length keys && all (supported <<< \(Tuple _ child) -> child) fields
  Derived program -> isJust (readFields "" program)
  Custom -> false

-- Derived reads are already complete (no nested Derived or Custom). Compare
-- their actual shapes, not decoder names or tags, before sharing a value slot.
sameSchema :: Schema -> Schema -> Boolean
sameSchema left right = case left, right of
  Scalar a, Scalar b -> a == b
  Sequence a, Sequence b -> sameSchema a b
  Optional a, Optional b -> sameSchema a b
  ObjectSchema a, ObjectSchema b -> Array.length a == Array.length b
    && all identity (Array.zipWith (\(Tuple ka va) (Tuple kb vb) -> ka == kb && sameSchema va vb) a b)
  _, _ -> false

programReads :: String -> Program Schema -> Array Read
programReads path = case _ of
  ReadField _ key _ nullable schema next ->
    [ { key, path: path <> "_read", schema, nullable } ] <> programReads (path <> "_next") next
  Choices branches other -> Array.concat (Array.mapWithIndex (\i (Tuple _ branch) ->
    programReads (path <> "_case" <> show i) branch) branches) <> programReads (path <> "_else") other
  _ -> []

readFields :: String -> Program Schema -> Maybe (Array Read)
readFields path program = do
  guard (pureProgram program && uniqueReads [] program)
  foldl insert (Just []) (programReads path program)
  where
  insert previous field = do
    fields <- previous
    guard (complete field.schema && supported field.schema)
    case Array.findIndex (\existing -> existing.key == field.key) fields of
      Nothing -> pure (Array.snoc fields field)
      Just index -> do
        existing <- Array.index fields index
        guard (sameSchema existing.schema field.schema)
        Array.updateAt index (existing { nullable = existing.nullable || field.nullable }) fields

-- Decoding one container twice creates independent results in the old worker.
-- Sharing a slot for those reads would introduce a mutable alias in the output.
-- Branches have independent paths; sharing their slot is safe because only one
-- branch executes. Repeated uses of one decoded local keep their original alias.
uniqueReads :: Array String -> Program Schema -> Boolean
uniqueReads seen = case _ of
  ReadField _ key _ _ _ next ->
    not (Array.elem key seen) && uniqueReads (Array.snoc seen key) next
  Choices branches other -> all (\(Tuple _ branch) -> uniqueReads seen branch) branches && uniqueReads seen other
  _ -> true

-- Keep the construction proof explicit at this speculative boundary as well
-- as in Programs.valueExpr. A future Program extension cannot silently admit
-- calls or effects before the complete input has been accepted.
pureProgram :: Program Schema -> Boolean
pureProgram = case _ of
  ReadField _ _ _ _ _ next -> pureProgram next
  Choices branches other -> all (\(Tuple _ branch) -> pureProgram branch) branches && pureProgram other
  ReturnValue value -> pureConstruction value
  TypeMismatch _ -> true

pureConstruction :: NeutralExpr -> Boolean
pureConstruction (NeutralExpr syntax) = case syntax of
  Syn.Typed _ inner -> pureConstruction inner
  Syn.TypeApp inner _ -> pureConstruction inner
  Syn.Local _ _ -> true
  Syn.Lit (LitString _) -> true
  Syn.Lit (LitInt _) -> true
  Syn.Lit (LitNumber _) -> true
  Syn.Lit (LitBoolean _) -> true
  Syn.CtorSaturated _ _ _ _ fields -> all (\(Tuple _ value) -> pureConstruction value) fields
  _ -> false

valueLevels :: NeutralExpr -> Array Level
valueLevels = Set.toUnfoldable <<< collect
  where
  collect (NeutralExpr syn) = case syn of
    Syn.Local _ level -> Set.singleton level
    _ -> foldl (\levels child -> Set.union levels (collect child)) Set.empty syn

levelOccurrences :: Level -> NeutralExpr -> Int
levelOccurrences target (NeutralExpr syn) = case syn of
  Syn.Local _ level -> if level == target then 1 else 0
  _ -> foldl (\n child -> n + levelOccurrences target child) 0 syn

maxExprLevel :: NeutralExpr -> Int
maxExprLevel (NeutralExpr syn) = case syn of
  Syn.Local _ level -> unwrap level
  Syn.Let _ level v b -> max (unwrap level) (max (maxExprLevel v) (maxExprLevel b))
  Syn.Abs refs b -> max (foldl (\m (Tuple _ l) -> max m (unwrap l)) (-1) refs) (maxExprLevel b)
  _ -> foldl (\m child -> max m (maxExprLevel child)) (-1) syn

isInlineScalar :: Schema -> Boolean
isInlineScalar = case _ of
  Scalar tag -> Array.elem tag [ "Int", "Number", "String", "Boolean" ]
  _ -> false

isInlineObjectField :: Boolean -> Schema -> Boolean
isInlineObjectField v2 = case _ of
  Scalar tag -> isInlineScalar (Scalar tag)
  Optional (Scalar tag) | v2 -> isInlineScalar (Scalar tag)
  _ -> false

scalarExprType :: String -> CoreFn.ExprType
scalarExprType = case _ of
  "Int" -> CoreFn.Int
  "Number" -> CoreFn.Number
  "String" -> CoreFn.String
  _ -> CoreFn.Boolean

scalarGoType :: String -> GoType
scalarGoType = case _ of
  "Int" -> TypeInt64
  "Number" -> TypeFloat64
  "String" -> TypeString
  _ -> TypeBool

scalarGoTypeName :: String -> String
scalarGoTypeName = goTypeToStr <<< scalarGoType

recordExprType :: Array (Tuple String String) -> CoreFn.ExprType
recordExprType fields =
  CoreFn.Record (CoreFn.Row (map (\(Tuple k tag) -> Tuple k (scalarExprType tag)) fields) Nothing)

boxScalarExpr :: String -> String -> String
boxScalarExpr tag expr = case tag of
  "Int" -> "gopurs_runtime.Int(" <> expr <> ")"
  "Number" -> "gopurs_runtime.Float(" <> expr <> ")"
  "String" -> "gopurs_runtime.Str(" <> expr <> ")"
  _ -> "gopurs_runtime.Bool(" <> expr <> ")"

hasMaybePointerAdt :: CodegenMetadata -> Boolean
hasMaybePointerAdt metadata =
  Map.member "Data_Maybe.Just" metadata.ctorTypes
    && Map.member "Data_Maybe.Nothing" metadata.ctorTypes
    && Map.member "Data_Data_Maybe_Nothing" metadata.pointerAdtLeaves
    && not (Set.member "Constructor_Data_Maybe_Just" metadata.elidedCtors)

collectProgramUses :: Map.Map Level String -> Program Schema -> { returnKeys :: Set.Set String, optionalKeys :: Set.Set String }
collectProgramUses env = case _ of
  ReadField level key optional _ _ next ->
    let sub = collectProgramUses (Map.insert level key env) next
    in sub { optionalKeys = if optional then Set.insert key sub.optionalKeys else sub.optionalKeys }
  Choices branches other ->
    foldl mergeUses (collectProgramUses env other) (map (\(Tuple _ branch) -> collectProgramUses env branch) branches)
  ReturnValue value ->
    let keys = Set.fromFoldable (Array.mapMaybe (\l -> Map.lookup l env) (valueLevels value))
    in { returnKeys: keys, optionalKeys: Set.empty }
  TypeMismatch _ -> { returnKeys: Set.empty, optionalKeys: Set.empty }
  where
  mergeUses a b =
    { returnKeys: Set.union a.returnKeys b.returnKeys
    , optionalKeys: Set.union a.optionalKeys b.optionalKeys
    }

classifySlot :: CodegenMetadata -> String -> Set.Set String -> Set.Set String -> Int -> Read -> SlotInfo
classifySlot metadata owner returnKeys optionalKeys index read =
  let
    isOpt = Set.member read.key optionalKeys
    repr = case read.schema of
      Scalar "String" | not (Set.member read.key returnKeys) -> SlotTagString
      Scalar tag | isInlineScalar (Scalar tag) -> SlotScalar tag
      Sequence (Scalar tag) | not isOpt && Array.elem tag [ "Int", "Number", "String" ] ->
        SlotScalarArray tag
      Sequence (ObjectSchema objFields) | not isOpt && not (Array.null objFields) && Array.length objFields <= 64 ->
        case extractScalarFields objFields of
          Nothing -> SlotValue
          Just rawFields ->
            let
              elemGo = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors owner (recordExprType rawFields)
            in case elemGo of
              TypeRecord sortedGoFields -> SlotRecordArray rawFields sortedGoFields
              _ -> SlotValue
      _ -> SlotValue
  in { index, read, repr }
  where
  extractScalarFields fields =
    let
      pairs = Array.mapMaybe (\(Tuple k s) -> case s of
        Scalar tag | isInlineScalar s -> Just (Tuple k tag)
        _ -> Nothing) fields
    in if Array.length pairs == Array.length fields then Just pairs else Nothing

analyzeDerived :: CodegenMetadata -> String -> String -> Program Schema -> Maybe (Array SlotInfo)
analyzeDerived metadata owner path program = do
  fields <- readFields path program
  guard (Array.length fields <= 64)
  let uses = collectProgramUses Map.empty program
  pure (Array.mapWithIndex (classifySlot metadata owner uses.returnKeys uses.optionalKeys) fields)

planReturnValue :: CodegenMetadata -> Map.Map Level BoundField -> NeutralExpr -> ReturnPlan
planReturnValue metadata scope value =
  let
    levels = valueLevels value
    maybeOK = hasMaybePointerAdt metadata
    baseFresh = max (maxExprLevel value) (foldl (\m l -> max m (unwrap l)) (-1) levels) + 1
    step acc level = case Map.lookup level scope of
      Just { slot, optional: false } -> case slot.repr of
        SlotScalar tag -> acc { params = Array.snoc acc.params (ParamScalar level tag), typed = true }
        SlotScalarArray tag -> acc { params = Array.snoc acc.params (ParamScalarArray level tag), typed = true }
        SlotRecordArray rawFields _ -> acc { params = Array.snoc acc.params (ParamRecordArray level rawFields), typed = true }
        _ -> acc { params = Array.snoc acc.params (ParamValue level) }
      Just { slot, optional: true } -> case slot.repr of
        SlotScalar tag | maybeOK && levelOccurrences level value == 1 ->
          let hasLevel = wrap acc.nextFresh
          in acc { nextFresh = acc.nextFresh + 1, params = Array.snoc acc.params (ParamOptionalScalar hasLevel level tag), typed = true }
        _ -> acc { params = Array.snoc acc.params (ParamValue level) }
      Nothing -> acc { params = Array.snoc acc.params (ParamValue level) }
    built = foldl step { nextFresh: baseFresh, params: [], typed: false } levels
  in { levels, params: built.params, useStreamConstruct: built.typed && not (Array.null levels) }

rewriteOptionalLocals :: Map.Map Level Level -> NeutralExpr -> NeutralExpr
rewriteOptionalLocals optMap original@(NeutralExpr syn) = case syn of
  Syn.Local _ level -> case Map.lookup level optMap of
    Just hasLevel ->
      NeutralExpr (Syn.Typed CoreFn.Any (NeutralExpr (Syn.Branch
        (NEA.singleton (Syn.Pair
          (NeutralExpr (Syn.Local Nothing hasLevel))
          (NeutralExpr (Syn.CtorSaturated
            (Qualified (Just (ModuleName "Data.Maybe")) (Ident "Just"))
            CoreFn.SumType
            (ProperName "Maybe")
            (Ident "Just")
            [ Tuple "value0" (NeutralExpr (Syn.Local Nothing level)) ]))))
        (NeutralExpr (Syn.CtorSaturated
          (Qualified (Just (ModuleName "Data.Maybe")) (Ident "Nothing"))
          CoreFn.SumType
          (ProperName "Maybe")
          (Ident "Nothing")
          [])))))
    Nothing -> original
  _ -> NeutralExpr (map (rewriteOptionalLocals optMap) syn)

-- Emit typed stream constructors alongside the ordinary DOM/text constructors
-- so ABI2 derived workers construct ADTs without boxing or reboxing payloads.
derivedStreamSources :: CodegenMetadata -> String -> String -> Schema -> Array (Tuple Ident NeutralExpr)
derivedStreamSources metadata prefix name schema = case schema of
  Derived program -> case analyzeDerived metadata prefix name program of
    Just slots ->
      let slotByKey = Map.fromFoldable (map (\s -> Tuple s.read.key s) slots)
      in collectSources slotByKey Map.empty name program
    Nothing -> []
  Sequence inner -> derivedStreamSources metadata prefix (name <> "_item") inner
  Optional inner -> derivedStreamSources metadata prefix (name <> "_item") inner
  ObjectSchema fields -> Array.concat (Array.mapWithIndex (\i (Tuple _ child) ->
    derivedStreamSources metadata prefix (name <> "_field" <> show i) child) fields)
  _ -> []
  where
  collectSources slotByKey scope path = case _ of
    ReadField level key optional nullable _ next ->
      let scope' = case Map.lookup key slotByKey of
            Just slot -> Map.insert level { slot, optional, nullable } scope
            Nothing -> scope
      in collectSources slotByKey scope' (path <> "_next") next
    Choices branches other ->
      Array.concat (Array.mapWithIndex (\i (Tuple _ branch) ->
        collectSources slotByKey scope (path <> "_case" <> show i) branch) branches)
        <> collectSources slotByKey scope (path <> "_else") other
    ReturnValue value ->
      let plan = planReturnValue metadata scope value
      in if not plan.useStreamConstruct then []
        else
          let
            optMap = Map.fromFoldable (Array.mapMaybe (case _ of
              ParamOptionalScalar hasL valL _ -> Just (Tuple valL hasL)
              _ -> Nothing) plan.params)
            paramPairs = Array.concatMap (case _ of
              ParamValue l -> [ Tuple l CoreFn.Any ]
              ParamScalar l tag -> [ Tuple l (scalarExprType tag) ]
              ParamOptionalScalar hasL valL tag -> [ Tuple hasL CoreFn.Boolean, Tuple valL (scalarExprType tag) ]
              ParamScalarArray l tag -> [ Tuple l (CoreFn.Array (scalarExprType tag)) ]
              ParamRecordArray l rawFields -> [ Tuple l (CoreFn.Array (recordExprType rawFields)) ]) plan.params
            rewritten = if Map.isEmpty optMap then value else rewriteOptionalLocals optMap value
            paramTypes = map snd paramPairs
            paramRefs = map (\(Tuple l _) -> Tuple Nothing l) paramPairs
            bodyExpr = case NEA.fromArray paramRefs of
              Nothing -> rewritten
              Just refs -> NeutralExpr (Syn.Typed (CoreFn.Func paramTypes CoreFn.Any) (NeutralExpr (Syn.Abs refs rewritten)))
            ident = fromMaybe path (String.stripPrefix (Pattern (prefix <> "_")) path) <> "_stream_construct"
          in [ Tuple (Ident ident) bodyExpr ]
    TypeMismatch _ -> []

children :: Boolean -> String -> Schema -> Array (Tuple String Schema)
children v2 name = case _ of
  Sequence child -> if isInlineScalar child then [] else [ Tuple (name <> "_item") child ]
  Optional child -> if isInlineScalar child then [] else [ Tuple (name <> "_item") child ]
  ObjectSchema fields -> Array.catMaybes (Array.mapWithIndex (\i (Tuple _ child) ->
    if isInlineObjectField v2 child then Nothing else Just (Tuple (name <> "_field" <> show i) child)) fields)
  Derived program -> Array.mapMaybe (\read ->
    if isInlineScalar read.schema then Nothing else Just (Tuple read.path read.schema)) (programReads name program)
  _ -> []

inlineScalarRead :: Boolean -> String -> String -> String
inlineScalarRead v2 target = case _ of
  "Int" -> if v2
    then "{ _i, _ok := p.int64(); if !_ok { " <> failure <> " }; " <> target <> " = gopurs_runtime.Int(_i) }"
    else "{ _n, _ok := p.number(); if !_ok { " <> failure <> " }; _i, _ok := intFromNumber(_n); if !_ok { " <> failure <> " }; " <> target <> " = gopurs_runtime.Int(_i) }"
  "String" -> "{ _v, _ok := p.string(true); if !_ok { " <> failure <> " }; " <> target <> " = gopurs_runtime.Str(_v) }"
  "Number" -> "{ _v, _ok := p.number(); if !_ok { " <> failure <> " }; " <> target <> " = gopurs_runtime.Float(_v) }"
  _ -> "{ _v, _ok := p.boolean(); if !_ok { " <> failure <> " }; " <> target <> " = gopurs_runtime.Bool(_v) }"

inlineScalarReadJust :: String -> String -> String
inlineScalarReadJust target = case _ of
  "Int" -> "{ _i, _ok := p.int64(); if !_ok { " <> failure <> " }; " <> target <> " = p.just(plan, gopurs_runtime.Int(_i)) }"
  "String" -> "{ _v, _ok := p.string(true); if !_ok { " <> failure <> " }; " <> target <> " = p.just(plan, gopurs_runtime.Str(_v)) }"
  "Number" -> "{ _v, _ok := p.number(); if !_ok { " <> failure <> " }; " <> target <> " = p.just(plan, gopurs_runtime.Float(_v)) }"
  _ -> "{ _v, _ok := p.boolean(); if !_ok { " <> failure <> " }; " <> target <> " = p.just(plan, gopurs_runtime.Bool(_v)) }"

inlineNativeScalarRead :: String -> String -> String -> String -> String
inlineNativeScalarRead failStmt target ownedStr = case _ of
  "Int" -> "{ _v, _ok := p.int64(); if !_ok { " <> failStmt <> " }; " <> target <> " = _v }"
  "Number" -> "{ _v, _ok := p.number(); if !_ok { " <> failStmt <> " }; " <> target <> " = _v }"
  "String" -> "{ _v, _ok := p.string(" <> ownedStr <> "); if !_ok { " <> failStmt <> " }; " <> target <> " = _v }"
  _ -> "{ _v, _ok := p.boolean(); if !_ok { " <> failStmt <> " }; " <> target <> " = _v }"

build :: Rendering -> String -> Schema -> Array GoDecl
build rendering name schema
  | supported schema = emit rendering false name schema
  | otherwise = []

emit :: Rendering -> Boolean -> String -> Schema -> Array GoDecl
emit rendering@{ metadata, owner, v2 } direct name schema = keysDecls <> [ worker ] <> nested
  where
  recordType = TypeNamed <<< Symbol.foreignSymbol "Data_Argonaut_Decode_Internal_Record"
  parserParam = Tuple "p" (TypePointer (TypeNamed (Symbol.foreignSymbol "Data_Argonaut_Decode_Parser" "argonautStreamParser")))
  keysDecls = case schema of
    ObjectSchema fields | v2 ->
      let count = Array.length fields
      in if count >= 1 && count <= 5 then
          let slotKeys = Array.reverse (map fst fields)
          in [ GoCachedValue
                { identifier: Symbol.generated owner (name <> "_keys")
                , goType: TypeInterface ("*gopurs_runtime.RecordKeys" <> show count)
                , expression: GoCall (GoSelector (GoVar "gopurs_runtime") ("InternRecordKeys" <> show count)) (map GoString slotKeys)
                }
             ]
         else []
    _ -> []
  worker = GoFunctionDecl
    { name: Symbol.generated owner (name <> "_stream")
    , params:
        [ Tuple "plan" (TypePointer (recordType "recordDecodePlan"))
        , Tuple "kind" (TypePointer (recordType "fieldKind"))
        , parserParam
        ]
    , result: TypeResults [ TypeValue, TypeBool ]
    , body: rawGo (body rendering direct name schema)
    }
  childDirect = direct || case schema of
    Derived _ -> true
    _ -> false
  nested = case schema of
    Derived program | v2 -> case analyzeDerived metadata owner name program of
      Just slots -> Array.concatMap emitDerivedSlot slots
      Nothing -> Array.concatMap (\(Tuple child value) -> emit rendering true child value) (children false name schema)
    _ -> Array.concatMap (\(Tuple child value) -> emit rendering childDirect child value) (children v2 name schema)
  emitDerivedSlot slot = case slot.repr of
    SlotTagString -> []
    SlotScalar _ -> []
    SlotScalarArray tag -> [ emitTypedScalarArray owner parserParam slot.read.path tag ]
    SlotRecordArray rawFields sortedGoFields -> [ emitTypedRecordArray owner parserParam slot.read.path rawFields sortedGoFields ]
    SlotValue ->
      if isInlineScalar slot.read.schema then []
      else emit rendering true slot.read.path slot.read.schema

emitTypedScalarArray :: String -> Tuple String GoType -> String -> String -> GoDecl
emitTypedScalarArray owner parserParam path tag =
  let
    elemTy = scalarGoType tag
    elemStr = goTypeToStr elemTy
    Tuple readExpr copyFn = case tag of
      "Int" -> Tuple "p.int64()" "copyInt64s"
      "Number" -> Tuple "p.number()" "copyFloat64s"
      _ -> Tuple "p.string(true)" "copyStrings"
    fnBody =
      "if !p.enter() { return nil, false }; if !p.take('[') { return nil, false }\n"
        <> "var stack [16]" <> elemStr <> "\nn := 0\nvar heap []" <> elemStr <> "\n"
        <> "if !p.take(']') { for {\n"
        <> "_v, _ok := " <> readExpr <> "; if !_ok { return nil, false }\n"
        <> "if heap != nil { heap = append(heap, _v) } else if n < 16 { stack[n] = _v; n++ } else { heap = make([]" <> elemStr <> ", 17, 32); copy(heap, stack[:]); heap[16] = _v }\n"
        <> "if p.take(']') { break }; if !p.take(',') { return nil, false }\n} }\n"
        <> "p.leave()\nif heap != nil { return heap, true }\nreturn p." <> copyFn <> "(stack[:n]), true"
  in GoFunctionDecl
    { name: Symbol.generated owner (path <> "_typed_stream")
    , params: [ parserParam ]
    , result: TypeResults [ TypeNativeArray elemTy, TypeBool ]
    , body: rawGo fnBody
    }

emitTypedRecordArray :: String -> Tuple String GoType -> String -> Array (Tuple String String) -> Array (Tuple String GoType) -> GoDecl
emitTypedRecordArray owner parserParam path rawFields sortedGoFields =
  let
    elemGoType = TypeRecord sortedGoFields
    elemStr = goTypeToStr elemGoType
    count = Array.length rawFields
    fullMask = allBitsExpr count
    fieldCase i (Tuple key tag) =
      let bit = "(uint64(1)<<" <> show i <> ")"
      in "case " <> quote key <> ":\nif seenMask&" <> bit <> " != 0 { return nil, false }; seenMask |= " <> bit <> "\n"
        <> inlineNativeScalarRead "return nil, false" ("item." <> recordFieldName key) "true" tag
    fnBody =
      "if !p.enter() { return nil, false }; if !p.take('[') { return nil, false }\n"
        <> "var stack [16]" <> elemStr <> "\nn := 0\nvar heap []" <> elemStr <> "\n"
        <> "if !p.take(']') { for {\n"
        <> "if !p.enter() { return nil, false }; if !p.take('{') { return nil, false }\n"
        <> "var seenMask uint64\nvar item " <> elemStr <> "\n"
        <> "if !p.take('}') { for {\n"
        <> "key, ok := p.key(); if !ok { return nil, false }\nswitch key {\n"
        <> String.joinWith "\n" (Array.mapWithIndex fieldCase rawFields)
        <> "\ndefault: return nil, false\n}\nif p.take('}') { break }; if !p.take(',') { return nil, false }\n} }\n"
        <> "if seenMask != " <> fullMask <> " { return nil, false }\np.leave()\n"
        <> "if heap != nil { heap = append(heap, item) } else if n < 16 { stack[n] = item; n++ } else { heap = make([]" <> elemStr <> ", 17, 32); copy(heap, stack[:]); heap[16] = item }\n"
        <> "if p.take(']') { break }; if !p.take(',') { return nil, false }\n} }\n"
        <> "p.leave()\nif heap != nil { return heap, true }\nif n == 0 { return nil, true }\n"
        <> "out := make([]" <> elemStr <> ", n)\ncopy(out, stack[:n])\nreturn out, true"
  in GoFunctionDecl
    { name: Symbol.generated owner (path <> "_typed_stream")
    , params: [ parserParam ]
    , result: TypeResults [ TypeNativeArray elemGoType, TypeBool ]
    , body: rawGo fnBody
    }

allBitsExpr :: Int -> String
allBitsExpr count
  | count <= 0 = "uint64(0)"
  | count >= 64 = "^uint64(0)"
  | otherwise = "((uint64(1)<<" <> show count <> ")-1)"

bitsMaskExpr :: Array Int -> String
bitsMaskExpr indices =
  "(" <> String.joinWith "|" (map (\i -> "(uint64(1)<<" <> show i <> ")") indices) <> ")"

failure :: String
failure = "return gopurs_runtime.Value{}, false"

quote :: String -> String
quote = printGoExpr <<< GoString

entry :: String -> String
entry name = name <> "_stream"

isDerived :: Schema -> Boolean
isDerived (Derived _) = true
isDerived _ = false

call :: String -> String -> String
call name kind = entry name <> "(plan, " <> kind <> ", p)"

enter :: String -> String
enter token = "if !p.enter() { " <> failure <> " }; if !p.take('" <> token <> "') { " <> failure <> " }\n"

sequenceBodyV2 :: Boolean -> String -> Schema -> String
sequenceBodyV2 direct name child = enter "[" <> case child of
  Scalar "Number" ->
    stackLoop "float64" "_v, _ok := p.number(); if !_ok { " "_v" "floatArrayCopy" "floatArrayOwned"
  Scalar "String" ->
    stackLoop "string" "_v, _ok := p.string(true); if !_ok { " "_v" "stringArrayCopy" "stringArrayOwned"
  Scalar "Int" ->
    stackLoop "int64" "_v, _ok := p.int64(); if !_ok { " "_v" "intArrayCopy" "intArrayOwned"
  _ ->
    let readItem = case child of
          Scalar tag | isInlineScalar child -> "var value gopurs_runtime.Value\n" <> inlineScalarRead true "value" tag <> "\n"
          _ -> "value, ok := " <> call (name <> "_item") (if direct || isDerived child then "nil" else "kind.inner")
            <> "; if !ok { " <> failure <> " }\n"
    in "var stack [16]gopurs_runtime.Value\nn := 0\nvar heap []gopurs_runtime.Value\nif !p.take(']') { for {\n"
      <> readItem
      <> "if heap != nil { heap = append(heap, value) } else if n < 16 { stack[n] = value; n++ } else { heap = make([]gopurs_runtime.Value, 17, 32); copy(heap, stack[:]); heap[16] = value }\n"
      <> "if p.take(']') { break }; if !p.take(',') { " <> failure <> " }\n} }\n"
      <> "p.leave()\nif heap != nil { return p.arrayValueOwned(heap), true }\nreturn p.arrayValueCopy(stack[:n]), true"
  where
  stackLoop elemTy readPrefix elemExpr copyFn ownedFn =
    "var stack [16]" <> elemTy <> "\nn := 0\nvar heap []" <> elemTy <> "\nif !p.take(']') { for {\n"
      <> readPrefix <> failure <> " }\n"
      <> "if heap != nil { heap = append(heap, " <> elemExpr <> ") } else if n < 16 { stack[n] = " <> elemExpr <> "; n++ } else { heap = make([]" <> elemTy <> ", 17, 32); copy(heap, stack[:]); heap[16] = " <> elemExpr <> " }\n"
      <> "if p.take(']') { break }; if !p.take(',') { " <> failure <> " }\n} }\n"
      <> "p.leave()\nif heap != nil { return p." <> ownedFn <> "(heap), true }\nreturn p." <> copyFn <> "(stack[:n]), true"

body :: Rendering -> Boolean -> String -> Schema -> String
body rendering@{ metadata, owner, v2 } direct name = case _ of
  Scalar "Int" -> if v2
    then "value, ok := p.int64(); if !ok { " <> failure <> " }; return gopurs_runtime.Int(value), true"
    else "number, ok := p.number(); if !ok { " <> failure <> " }; value, ok := intFromNumber(number); if !ok { " <> failure <> " }; return gopurs_runtime.Int(value), true"
  Scalar tag ->
    let Tuple method box = case tag of
          "String" -> Tuple "string(true)" "Str"
          "Number" -> Tuple "number()" "Float"
          _ -> Tuple "boolean()" "Bool"
    in "value, ok := p." <> method <> "; if !ok { " <> failure <> " }; return gopurs_runtime." <> box <> "(value), true"
  Optional child ->
    let mkJustExpr v = if v2 then "p.just(plan, " <> v <> ")" else "plan.mkJust(" <> v <> ")"
    in "if p.peek() == 'n' { if !p.null() { " <> failure <> " }; return plan.mkNothing(), true }\n"
      <> case child of
        Scalar tag | isInlineScalar child ->
          "var value gopurs_runtime.Value\n" <> inlineScalarRead v2 "value" tag <> "\nreturn " <> mkJustExpr "value" <> ", true"
        _ ->
          "value, ok := " <> call (name <> "_item") (if direct || isDerived child then "nil" else "kind.inner")
            <> "; if !ok { " <> failure <> " }; return " <> mkJustExpr "value" <> ", true"
  Sequence child -> if v2 then sequenceBodyV2 direct name child else enter "["
    <> "var values []gopurs_runtime.Value\nif !p.take(']') { for {\n"
    <> (case child of
          Scalar tag | isInlineScalar child ->
            "var value gopurs_runtime.Value\n" <> inlineScalarRead false "value" tag <> "\n"
          _ ->
            "value, ok := " <> call (name <> "_item") (if direct || isDerived child then "nil" else "kind.inner")
              <> "; if !ok { " <> failure <> " }\n")
    <> "if len(values) == 0 { values = make([]gopurs_runtime.Value, 0, 4) }\n"
    <> "values = append(values, value)\nif p.take(']') { break }; if !p.take(',') { " <> failure <> " }\n} }\n"
    <> "p.leave(); return gopurs_runtime.Array(values), true"
  ObjectSchema fields -> objectBody rendering direct name fields
  Derived program ->
    if v2 then case analyzeDerived metadata owner name program of
      Just slots -> derivedBodyV2 rendering slots name program
      Nothing -> case readFields name program of
        Just fields -> derivedBody rendering fields name program
        Nothing -> failure
    else case readFields name program of
      Just fields -> derivedBody rendering fields name program
      Nothing -> failure
  Custom -> failure

-- Only these containers entered a depth frame. Rejected parsers are discarded
-- at the root, so restoring depth on failure adds no observable behavior.
objectBody :: Rendering -> Boolean -> String -> Array (Tuple String Schema) -> String
objectBody rendering@{ v2 } direct name fields
  | v2 && Array.length fields <= 64 = objectBodyV2 rendering direct name fields
  | otherwise =
      (if direct then "" else "plan = kind.plan\n") <> enter "{"
        <> "var seen [" <> show (Array.length fields) <> "]bool\n_ = seen\n"
        <> String.joinWith "\n" (Array.mapWithIndex (\i _ -> "var value" <> show i <> " gopurs_runtime.Value") fields)
        <> "\nif !p.take('}') { for {\nkey, ok := p.string(false); if !ok || !p.take(':') { " <> failure <> " }\nswitch key {\n"
        <> String.joinWith "\n" (Array.mapWithIndex field fields)
        <> "\ndefault: " <> failure <> "\n}\nif p.take('}') { break }; if !p.take(',') { " <> failure <> " }\n} }\n"
        <> String.joinWith "\n" (Array.mapWithIndex absent fields)
        <> "\np.leave(); return " <> recordExpr <> ", true"
  where
  count = Array.length fields
  recordExpr = if v2 && count >= 1 && count <= 5 then
    let values = Array.reverse (Array.mapWithIndex (\i _ -> "value" <> show i) fields)
    in "p.record" <> show count <> "(Get_" <> name <> "_keys(), " <> String.joinWith ", " values <> ")"
    else rendering.recordValue fields
  field i (Tuple key child) =
    let index = show i
        kind = if direct || isDerived child then "nil" else "plan.fields[" <> index <> "].kind"
        readStmt = case child of
          Scalar tag | isInlineScalar child -> inlineScalarRead v2 ("value" <> index) tag
          _ -> "value, ok := " <> call (name <> "_field" <> index) kind <> "; if !ok { " <> failure <> " }; value" <> index <> " = value"
    in "case " <> quote key <> ":\nif seen[" <> index <> "] { " <> failure <> " }; seen[" <> index <> "] = true\n" <> readStmt
  absent i (Tuple _ child) =
    let fallback = case child of
          Optional _ -> "value" <> show i <> " = plan.mkNothing()"
          _ -> failure
    in "if !seen[" <> show i <> "] { " <> fallback <> " }"

objectBodyV2 :: Rendering -> Boolean -> String -> Array (Tuple String Schema) -> String
objectBodyV2 rendering direct name fields =
  (if direct then "" else "plan = kind.plan\n") <> enter "{"
    <> "var seenMask uint64\n_ = seenMask\n"
    <> String.joinWith "\n" (Array.mapWithIndex (\i _ -> "var value" <> show i <> " gopurs_runtime.Value") fields)
    <> "\nif !p.take('}') { for {\nkey, ok := p.key(); if !ok { " <> failure <> " }\nswitch key {\n"
    <> String.joinWith "\n" (Array.mapWithIndex field fields)
    <> "\ndefault: " <> failure <> "\n}\nif p.take('}') { break }; if !p.take(',') { " <> failure <> " }\n} }\n"
    <> requiredCheck
    <> String.joinWith "\n" (map (\i -> "if seenMask&(uint64(1)<<" <> show i <> ") == 0 { value" <> show i <> " = plan.mkNothing() }") optIndices)
    <> "\np.leave(); return " <> recordExpr <> ", true"
  where
  count = Array.length fields
  reqIndices = Array.catMaybes (Array.mapWithIndex (\i (Tuple _ child) -> case child of
    Optional _ -> Nothing
    _ -> Just i) fields)
  optIndices = Array.catMaybes (Array.mapWithIndex (\i (Tuple _ child) -> case child of
    Optional _ -> Just i
    _ -> Nothing) fields)
  requiredCheck
    | Array.null reqIndices = ""
    | Array.length reqIndices == count = "if seenMask != " <> allBitsExpr count <> " { " <> failure <> " }\n"
    | otherwise =
        let mask = bitsMaskExpr reqIndices
        in "if seenMask&" <> mask <> " != " <> mask <> " { " <> failure <> " }\n"
  recordExpr = if count >= 1 && count <= 5 then
    let values = Array.reverse (Array.mapWithIndex (\i _ -> "value" <> show i) fields)
    in "p.record" <> show count <> "(Get_" <> name <> "_keys(), " <> String.joinWith ", " values <> ")"
    else rendering.recordValue fields
  field i (Tuple key child) =
    let index = show i
        bit = "(uint64(1)<<" <> index <> ")"
        kind = if direct || isDerived child then "nil" else "plan.fields[" <> index <> "].kind"
        readStmt = case child of
          Scalar tag | isInlineScalar child -> inlineScalarRead true ("value" <> index) tag
          Optional (Scalar tag) | isInlineScalar (Scalar tag) ->
            "if p.peek() == 'n' { if !p.null() { " <> failure <> " }; value" <> index <> " = plan.mkNothing() } else { "
              <> inlineScalarReadJust ("value" <> index) tag <> " }"
          _ -> "value, ok := " <> call (name <> "_field" <> index) kind <> "; if !ok { " <> failure <> " }; value" <> index <> " = value"
    in "case " <> quote key <> ":\nif seenMask&" <> bit <> " != 0 { " <> failure <> " }; seenMask |= " <> bit <> "\n" <> readStmt

derivedBodyV2 :: Rendering -> Array SlotInfo -> String -> Program Schema -> String
derivedBodyV2 rendering slots name program =
  enter "{"
    <> "var seenMask uint64\n_ = seenMask\n"
    <> (if hasAnyNullable then "var nullMask uint64\n_ = nullMask\n" else "")
    <> String.joinWith "\n" (map declareSlot slots)
    <> "\nif !p.take('}') { for {\nkey, ok := p.key(); if !ok { " <> failure <> " }\nswitch key {\n"
    <> String.joinWith "\n" (map scanSlot slots)
    <> "\ndefault: " <> failure <> "\n}\nif p.take('}') { break }; if !p.take(',') { " <> failure <> " }\n} }\n"
    <> programCodeV2 rendering slotByKey Map.empty name program
  where
  hasAnyNullable = any (\s -> s.read.nullable) slots
  slotByKey = Map.fromFoldable (map (\s -> Tuple s.read.key s) slots)
  slotVar i = "slot_" <> show i
  declareSlot slot =
    let v = slotVar slot.index
        ty = case slot.repr of
          SlotTagString -> "string"
          SlotScalar tag -> scalarGoTypeName tag
          SlotScalarArray tag -> "[]" <> scalarGoTypeName tag
          SlotRecordArray _ sortedGoFields -> "[]" <> goTypeToStr (TypeRecord sortedGoFields)
          SlotValue -> "gopurs_runtime.Value"
    in "var " <> v <> " " <> ty <> "; _ = " <> v
  scanSlot slot =
    let i = show slot.index
        bit = "(uint64(1)<<" <> i <> ")"
        v = slotVar slot.index
        decode = case slot.repr of
          SlotTagString -> inlineNativeScalarRead failure v "false" "String"
          SlotScalar tag -> inlineNativeScalarRead failure v "true" tag
          SlotScalarArray _ -> "{ _v, _ok := " <> slot.read.path <> "_typed_stream(p); if !_ok { " <> failure <> " }; " <> v <> " = _v }"
          SlotRecordArray _ _ -> "{ _v, _ok := " <> slot.read.path <> "_typed_stream(p); if !_ok { " <> failure <> " }; " <> v <> " = _v }"
          SlotValue -> case slot.read.schema of
            Scalar tag | isInlineScalar slot.read.schema -> inlineScalarRead true v tag
            _ -> "value, ok := " <> call slot.read.path "nil" <> "; if !ok { " <> failure <> " }; " <> v <> " = value"
    in "case " <> quote slot.read.key <> ":\nif seenMask&" <> bit <> " != 0 { " <> failure <> " }; seenMask |= " <> bit <> "\n"
      <> if slot.read.nullable then
        "if p.peek() == 'n' { if !p.null() { " <> failure <> " }; nullMask |= " <> bit <> " } else { " <> decode <> " }"
      else decode

programCodeV2 :: Rendering -> Map.Map String SlotInfo -> Map.Map Level BoundField -> String -> Program Schema -> String
programCodeV2 rendering@{ metadata } slotByKey scope name = case _ of
  ReadField level key optional nullable _ next ->
    case Map.lookup key slotByKey of
      Nothing -> failure
      Just slot ->
        let
          i = show slot.index
          bit = "(uint64(1)<<" <> i <> ")"
          lvl = show (unwrap level)
          scope' = Map.insert level { slot, optional, nullable } scope
          stepCode = if not optional then
            "if seenMask&" <> bit <> " == 0"
              <> (if slot.read.nullable then " || nullMask&" <> bit <> " != 0" else "")
              <> " { " <> failure <> " }\n"
          else
            let
              rejectNull = if not nullable && slot.read.nullable
                then "if nullMask&" <> bit <> " != 0 { " <> failure <> " }\n"
                else ""
            in case slot.repr of
              SlotScalar _ ->
                let hasCond = "seenMask&" <> bit <> " != 0" <> (if nullable && slot.read.nullable then " && nullMask&" <> bit <> " == 0" else "")
                in rejectNull <> "has_" <> lvl <> " := " <> hasCond <> "\n_ = has_" <> lvl <> "\n"
              SlotValue ->
                let missCond = "seenMask&" <> bit <> " == 0" <> (if nullable && slot.read.nullable then " || nullMask&" <> bit <> " != 0" else "")
                in rejectNull <> "var field_" <> lvl <> " gopurs_runtime.Value\nif " <> missCond
                  <> " { field_" <> lvl <> " = plan.mkNothing() } else { field_" <> lvl <> " = p.just(plan, slot_" <> i <> ") }\n_ = field_" <> lvl <> "\n"
              _ -> rejectNull
        in stepCode <> programCodeV2 rendering slotByKey scope' (name <> "_next") next
  Choices branches other ->
    String.joinWith "\n" (Array.mapWithIndex (\i (Tuple (Tuple level key) branch) ->
      let
        lhs = case Map.lookup level scope of
          Just { slot, optional: false } -> case slot.repr of
            SlotTagString -> "slot_" <> show slot.index
            SlotScalar "String" -> "slot_" <> show slot.index
            _ -> "slot_" <> show slot.index <> ".StrVal()"
          _ -> "field_" <> show (unwrap level) <> ".StrVal()"
      in "if " <> lhs <> " == " <> quote key <> " {\n"
        <> programCodeV2 rendering slotByKey scope (name <> "_case" <> show i) branch <> "\n}") branches)
      <> "\n" <> programCodeV2 rendering slotByKey scope (name <> "_else") other
  ReturnValue value ->
    let
      plan = planReturnValue metadata scope value
    in if Array.null plan.levels then
      "p.leave(); return Get_" <> name <> "_construct(), true"
    else if plan.useStreamConstruct then
      let
        rendered = map renderStreamArg plan.params
        preps = String.joinWith "" (map _.prep rendered)
        args = Array.concatMap _.args rendered
      in preps <> "p.leave(); return Call_" <> name <> "_stream_construct(" <> String.joinWith ", " args <> "), true"
    else
      let
        rendered = map renderBoxedArg plan.levels
        preps = String.joinWith "" (map _.prep rendered)
        args = map _.arg rendered
      in preps <> "p.leave(); return Call_" <> name <> "_construct(" <> String.joinWith ", " args <> "), true"
  TypeMismatch _ -> failure
  where
  renderStreamArg = case _ of
    ParamScalar level _ -> { prep: "", args: [ slotOf level ] }
    ParamScalarArray level _ -> { prep: "", args: [ slotOf level ] }
    ParamRecordArray level _ -> { prep: "", args: [ slotOf level ] }
    ParamOptionalScalar _ valLevel _ -> { prep: "", args: [ "has_" <> show (unwrap valLevel), slotOf valLevel ] }
    ParamValue level ->
      let b = renderBoxedArg level
      in { prep: b.prep, args: [ b.arg ] }
  renderBoxedArg level = case Map.lookup level scope of
    Just { slot, optional: false } -> case slot.repr of
      SlotScalar tag -> { prep: "", arg: boxScalarExpr tag ("slot_" <> show slot.index) }
      SlotTagString -> { prep: "", arg: "gopurs_runtime.Str(slot_" <> show slot.index <> ")" }
      _ -> { prep: "", arg: "slot_" <> show slot.index }
    Just { slot, optional: true } -> case slot.repr of
      SlotScalar tag ->
        let lvl = show (unwrap level)
            optVar = "opt_" <> lvl
        in { prep: "var " <> optVar <> " gopurs_runtime.Value\nif has_" <> lvl <> " { " <> optVar <> " = p.just(plan, " <> boxScalarExpr tag ("slot_" <> show slot.index) <> ") } else { " <> optVar <> " = plan.mkNothing() }\n"
           , arg: optVar
           }
      _ -> { prep: "", arg: "field_" <> show (unwrap level) }
    Nothing -> { prep: "", arg: "field_" <> show (unwrap level) }
  slotOf level = case Map.lookup level scope of
    Just { slot } -> "slot_" <> show slot.index
    Nothing -> "field_" <> show (unwrap level)

derivedBody :: Rendering -> Array Read -> String -> Program Schema -> String
derivedBody rendering@{ v2 } fields name program = enter "{"
  <> "var values [" <> count <> "]gopurs_runtime.Value; var seen, nulls [" <> count <> "]bool\n_ = values; _ = seen; _ = nulls\n"
  <> "if !p.take('}') { for {\nkey, ok := p.string(false); if !ok || !p.take(':') { " <> failure <> " }\nswitch key {\n"
  <> String.joinWith "\n" (Array.mapWithIndex field fields)
  <> "\ndefault: " <> failure <> "\n}\nif p.take('}') { break }; if !p.take(',') { " <> failure <> " }\n} }\n"
  <> programCode rendering fields name program
  where
  count = show (Array.length fields)
  field i read =
    let index = show i
        decode = case read.schema of
          Scalar tag | isInlineScalar read.schema -> inlineScalarRead v2 ("values[" <> index <> "]") tag
          _ -> "value, ok := " <> call read.path "nil" <> "; if !ok { " <> failure <> " }; values[" <> index <> "] = value"
    in "case " <> quote read.key <> ":\nif seen[" <> index <> "] { " <> failure <> " }; seen[" <> index <> "] = true\n"
      <> if read.nullable then
        "if p.peek() == 'n' { if !p.null() { " <> failure <> " }; nulls[" <> index <> "] = true } else { " <> decode <> " }"
      else decode

programCode :: Rendering -> Array Read -> String -> Program Schema -> String
programCode rendering@{ v2 } fields name = case _ of
  ReadField level key optional nullable _ next ->
    let index = show (fromMaybe 0 (Array.findIndex (\field -> field.key == key) fields))
        variable = local level
        missing = "!seen[" <> index <> "]" <> if nullable then " || nulls[" <> index <> "]" else ""
        absent = if optional then variable <> " = plan.mkNothing()" else failure
        value = "values[" <> index <> "]"
        justExpr = if v2 then "p.just(plan, " <> value <> ")" else "plan.mkJust(" <> value <> ")"
    in "var " <> variable <> " gopurs_runtime.Value\nif " <> missing <> " { " <> absent <> " } else {\n"
      <> "if nulls[" <> index <> "] { " <> failure <> " }\n"
      <> variable <> " = " <> (if optional then justExpr else value) <> "\n}\n_ = " <> variable <> "\n"
      <> programCode rendering fields (name <> "_next") next
  Choices branches other -> String.joinWith "\n" (Array.mapWithIndex (\i (Tuple (Tuple level key) branch) ->
    "if " <> local level <> ".StrVal() == " <> quote key <> " {\n" <> programCode rendering fields (name <> "_case" <> show i) branch <> "\n}") branches)
    <> "\n" <> programCode rendering fields (name <> "_else") other
  ReturnValue value -> "p.leave(); return " <> (if v2 then rendering.constructValueDirect else rendering.constructValue) name value <> ", true"
  TypeMismatch _ -> failure
  where
  local :: Level -> String
  local level = "field_" <> show (unwrap level)
