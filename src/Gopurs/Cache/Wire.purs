module Gopurs.Cache.Wire
  ( class Codec, encode, decode, write, writeV2, hashV2, read, hash, genericEncode, genericDecode
  , class Constructors, class Arguments, class Fields, class EncodeFields
  , encodeConstructor, decodeConstructor, argumentCount, encodeArguments, decodeArguments
  , encodeFields, decodeFields, encodeFieldsFrom
  , class KeyOrder, compareKey
  , Encoder, Decoder, EncodeContext, DecodeContext
  , stringUnits, unitsString, numberBits, bitsNumber, compareStrings, hex
  ) where

import Prelude hiding (one)

import Control.Alt ((<|>))
import Control.Alternative (guard)
import Control.Monad.ST as ST
import Control.Monad.ST.Global (Global)
import Control.Monad.ST.Global as STGlobal
import Control.Monad.ST.Ref as STRef
import Data.Array as Array
import Data.Array.NonEmpty (NonEmptyArray)
import Data.Array.NonEmpty as NEA
import Data.Array.ST (STArray)
import Data.Array.ST as STArray
import Data.Generic.Rep (class Generic, Argument(..), Constructor(..), NoArguments(..), Product(..), Sum(..), from, to)
import Data.List (List)
import Data.List as List
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String.CodeUnits as CU
import Data.Symbol (class IsSymbol, reflectSymbol)
import Data.Tuple (Tuple(..), fst)
import Effect (Effect, forE)
import Gopurs.Cache.TypeMemo as TypeMemo
import Gopurs.Ast.GoAst (GoType(..))
import Gopurs.Ast.GoSymbol (GoReference(..))
import Prim.Row as Row
import Prim.RowList (class RowToList, Cons, Nil, RowList)
import PureScript.Backend.Optimizer.Analysis as A
import PureScript.Backend.Optimizer.CoreFn as C
import PureScript.Backend.Optimizer.Semantics as S
import PureScript.Backend.Optimizer.Syntax as B
import Record as Record
import Type.Proxy (Proxy(..))

-- Host helpers handle scalars, compact GW2/v1 graph encoding & decoding,
-- string interning and a private identity shortcut. All business constructors,
-- field names, arities and ordered-container invariants are defined here;
-- host identities never enter the portable representation.
foreign import stringUnits :: String -> String
foreign import unitsString :: String -> String
foreign import numberBits :: Number -> String
foreign import bitsNumber :: String -> Number
foreign import hash :: String -> String
foreign import compareStrings :: String -> String -> Int
foreign import hex :: String -> Boolean

foreign import data Encoder :: Type
foreign import data Decoder :: Type

foreign import encCreate :: Effect Encoder
foreign import encUnit :: Encoder -> Effect Int
foreign import encBool :: Encoder -> Boolean -> Effect Int
foreign import encInt :: Encoder -> Int -> Effect Int
foreign import encNumber :: Encoder -> Number -> Effect Int
foreign import encString :: Encoder -> String -> Effect Int
foreign import encArray :: Encoder -> Array Int -> Effect Int
foreign import encCtor0 :: Encoder -> String -> Effect Int
foreign import encCtor1 :: Encoder -> String -> Int -> Effect Int
foreign import encCtor2 :: Encoder -> String -> Int -> Int -> Effect Int
foreign import encCtor3 :: Encoder -> String -> Int -> Int -> Int -> Effect Int
foreign import encCtor4 :: Encoder -> String -> Int -> Int -> Int -> Int -> Effect Int
foreign import encCtor5 :: Encoder -> String -> Int -> Int -> Int -> Int -> Int -> Effect Int
foreign import encCtorN :: Encoder -> String -> Array Int -> Effect Int
foreign import encRecord :: Encoder -> Array String -> Array Int -> Effect Int
foreign import encRecord2 :: Encoder -> String -> Int -> String -> Int -> Effect Int
foreign import encRecord3 :: Encoder -> String -> Int -> String -> Int -> String -> Int -> Effect Int
foreign import encRecord4 :: Encoder -> String -> Int -> String -> Int -> String -> Int -> String -> Int -> Effect Int
foreign import encType :: Encoder -> Int -> Effect Int
foreign import encFinishV2 :: Encoder -> Int -> Effect String
foreign import encFinishV1 :: Encoder -> Int -> Effect String
foreign import encHashV2 :: Encoder -> Int -> Effect String

foreign import decParse :: String -> Decoder
foreign import decOk :: Decoder -> Boolean
foreign import decRoot :: Decoder -> Int
foreign import decTypeCount :: Decoder -> Int
foreign import decTypeNode :: Decoder -> Int -> Int
foreign import decNodeCount :: Decoder -> Int
foreign import decKind :: Decoder -> Int -> Int
foreign import decBoolVal :: Decoder -> Int -> Boolean
foreign import decIntVal :: Decoder -> Int -> Int
foreign import decNumberVal :: Decoder -> Int -> Number
foreign import decStringVal :: Decoder -> Int -> String
foreign import decArrayLen :: Decoder -> Int -> Int
foreign import decArrayElem :: Decoder -> Int -> Int -> Int
foreign import decCtorTag :: Decoder -> Int -> String
foreign import decCtorArity :: Decoder -> Int -> Int
foreign import decCtorArg :: Decoder -> Int -> Int -> Int
foreign import decRecordLen :: Decoder -> Int -> Int
foreign import decRecordField :: Decoder -> Int -> Int -> String
foreign import decRecordVal :: Decoder -> Int -> Int -> Int

kindUnit :: Int
kindUnit = 1

kindBool :: Int
kindBool = 2

kindInt :: Int
kindInt = 3

kindNumber :: Int
kindNumber = 4

kindString :: Int
kindString = 5

kindArray :: Int
kindArray = 6

kindCtor :: Int
kindCtor = 7

kindRecord :: Int
kindRecord = 8

type EncodeContext = { enc :: Encoder, typeMemo :: TypeMemo.TypeMemo }
type DecodeContext =
  { dec :: Decoder
  , types :: Array C.ExprType
  , expressions :: Map Int S.NeutralExpr
  }

class Codec a where
  encode :: EncodeContext -> a -> Effect Int
  decode :: DecodeContext -> Int -> Maybe a

-- Legacy JSON v1 portable representation (retained for v1 test vectors).
write :: forall a. Codec a => a -> Effect String
write value = do
  enc <- encCreate
  typeMemo <- TypeMemo.create
  root <- encode { enc, typeMemo } value
  encFinishV1 enc root

-- Compact GW2 printable-ASCII binary graph representation for disk cache & keys.
writeV2 :: forall a. Codec a => a -> Effect String
writeV2 value = do
  enc <- encCreate
  typeMemo <- TypeMemo.create
  root <- encode { enc, typeMemo } value
  encFinishV2 enc root

-- Direct SHA-256 digest of the canonical GW2 representation.
hashV2 :: forall a. Codec a => a -> Effect String
hashV2 value = do
  enc <- encCreate
  typeMemo <- TypeMemo.create
  root <- encode { enc, typeMemo } value
  encHashV2 enc root

-- Reads both compact GW2 and legacy JSON v1 wire payloads seamlessly.
read :: forall a. Codec a => String -> Maybe a
read text =
  let dec = decParse text
  in if not (decOk dec) then Nothing
     else do
       types <- decodeTypes dec
       let expressions = decodeExpressions dec types
       decode { dec, types, expressions } (decRoot dec)

decodeTypes :: Decoder -> Maybe (Array C.ExprType)
decodeTypes dec = ST.run do
  let count = decTypeCount dec
  arr <- STArray.new
  okRef <- STRef.new true
  let
    loop i =
      if i >= count then pure unit
      else do
        ok <- STRef.read okRef
        if not ok then pure unit
        else do
          cur <- STArray.unsafeFreeze arr
          case decodeType { dec, types: cur, expressions: Map.empty } (decTypeNode dec i) of
            Just ty -> do
              void (STArray.push ty arr)
              loop (i + 1)
            Nothing -> void (STRef.write false okRef)
  loop 0
  ok <- STRef.read okRef
  if ok then Just <$> STArray.unsafeFreeze arr else pure Nothing

decodeExpressions :: Decoder -> Array C.ExprType -> Map Int S.NeutralExpr
decodeExpressions dec types = go 0 Map.empty
  where
  count = decNodeCount dec
  go i acc
    | i >= count = acc
    | decKind dec i == kindCtor && decCtorTag dec i == "NeutralExpr" && decCtorArity dec i == 1 =
        case S.NeutralExpr <$> decodeBackendSyntax { dec, types, expressions: acc } (decCtorArg dec i 0) of
          Just value -> go (i + 1) (Map.insert i value acc)
          Nothing -> go (i + 1) acc
    | otherwise = go (i + 1) acc

-- Direct constructor codecs avoid rebuilding recursive Generic dictionaries and
-- materializing Sum/Product trees at every AST node.
one :: forall a. Codec a => EncodeContext -> String -> a -> Effect Int
one ctx tag a = do
  a' <- encode ctx a
  encCtor1 ctx.enc tag a'

two :: forall a b. Codec a => Codec b => EncodeContext -> String -> a -> b -> Effect Int
two ctx tag a b = do
  a' <- encode ctx a
  b' <- encode ctx b
  encCtor2 ctx.enc tag a' b'

three :: forall a b c. Codec a => Codec b => Codec c => EncodeContext -> String -> a -> b -> c -> Effect Int
three ctx tag a b c = do
  a' <- encode ctx a
  b' <- encode ctx b
  c' <- encode ctx c
  encCtor3 ctx.enc tag a' b' c'

four :: forall a b c d. Codec a => Codec b => Codec c => Codec d => EncodeContext -> String -> a -> b -> c -> d -> Effect Int
four ctx tag a b c d = do
  a' <- encode ctx a
  b' <- encode ctx b
  c' <- encode ctx c
  d' <- encode ctx d
  encCtor4 ctx.enc tag a' b' c' d'

five :: forall a b c d e. Codec a => Codec b => Codec c => Codec d => Codec e => EncodeContext -> String -> a -> b -> c -> d -> e -> Effect Int
five ctx tag a b c d e = do
  a' <- encode ctx a
  b' <- encode ctx b
  c' <- encode ctx c
  d' <- encode ctx d
  e' <- encode ctx e
  encCtor5 ctx.enc tag a' b' c' d' e'

six :: forall a b c d e f. Codec a => Codec b => Codec c => Codec d => Codec e => Codec f => EncodeContext -> String -> a -> b -> c -> d -> e -> f -> Effect Int
six ctx tag a b c d e f = do
  a' <- encode ctx a
  b' <- encode ctx b
  c' <- encode ctx c
  d' <- encode ctx d
  e' <- encode ctx e
  f' <- encode ctx f
  encCtorN ctx.enc tag [ a', b', c', d', e', f' ]

decArrayItems :: forall a. Codec a => DecodeContext -> Int -> Maybe (Array a)
decArrayItems ctx id =
  if decKind ctx.dec id /= kindArray then Nothing
  else ST.run do
    let d = ctx.dec
    let len = decArrayLen d id
    arr <- STArray.new
    okRef <- STRef.new true
    let
      loop i =
        if i >= len then pure unit
        else do
          ok <- STRef.read okRef
          if not ok then pure unit
          else case decode ctx (decArrayElem d id i) of
            Just v -> do
              void (STArray.push v arr)
              loop (i + 1)
            Nothing -> void (STRef.write false okRef)
    loop 0
    ok <- STRef.read okRef
    if ok then Just <$> STArray.unsafeFreeze arr else pure Nothing

instance Codec Unit where
  encode ctx _ = encUnit ctx.enc
  decode ctx id = if decKind ctx.dec id == kindUnit then Just unit else Nothing

instance Codec Boolean where
  encode ctx value = encBool ctx.enc value
  decode ctx id = if decKind ctx.dec id == kindBool then Just (decBoolVal ctx.dec id) else Nothing

instance Codec Int where
  encode ctx value = encInt ctx.enc value
  decode ctx id = if decKind ctx.dec id == kindInt then Just (decIntVal ctx.dec id) else Nothing

instance Codec Number where
  encode ctx value = encNumber ctx.enc value
  decode ctx id = if decKind ctx.dec id == kindNumber then Just (decNumberVal ctx.dec id) else Nothing

instance Codec String where
  encode ctx value = encString ctx.enc value
  decode ctx id = if decKind ctx.dec id == kindString then Just (decStringVal ctx.dec id) else Nothing

instance Codec Char where
  encode ctx value = encode ctx (CU.singleton value) >>= encCtor1 ctx.enc "Char"
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "Char" && decCtorArity ctx.dec id == 1 then do
      text <- decode ctx (decCtorArg ctx.dec id 0)
      guard (CU.length text == 1)
      CU.charAt 0 text
    else Nothing

encodeArrayWith :: forall a. EncodeContext -> (EncodeContext -> a -> Effect Int) -> Array a -> Effect Int
encodeArrayWith ctx encElem values = do
  let n = Array.length values
  if n == 0 then encArray ctx.enc []
  else if n == 1 then case Array.index values 0 of
    Just v0 -> do
      id0 <- encElem ctx v0
      encArray ctx.enc [ id0 ]
    Nothing -> encArray ctx.enc []
  else if n == 2 then case Array.index values 0, Array.index values 1 of
    Just v0, Just v1 -> do
      id0 <- encElem ctx v0
      id1 <- encElem ctx v1
      encArray ctx.enc [ id0, id1 ]
    _, _ -> encArray ctx.enc []
  else do
    arr <- STGlobal.toEffect STArray.new
    forE 0 n \i -> case Array.index values i of
      Just v -> do
        id <- encElem ctx v
        void (STGlobal.toEffect (STArray.push id arr))
      Nothing -> pure unit
    encoded <- STGlobal.toEffect (STArray.unsafeFreeze arr)
    encArray ctx.enc encoded

instance Codec a => Codec (Array a) where
  encode ctx values = encodeArrayWith ctx encode values
  decode = decArrayItems

instance Codec a => Codec (NonEmptyArray a) where
  encode ctx values = do
    encoded <- encode ctx (NEA.toArray values)
    encCtor1 ctx.enc "NonEmptyArray" encoded
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "NonEmptyArray" && decCtorArity ctx.dec id == 1 then
      decode ctx (decCtorArg ctx.dec id 0) >>= NEA.fromArray
    else Nothing

instance Codec a => Codec (List a) where
  encode ctx values = do
    encoded <- encode ctx (Array.fromFoldable values)
    encCtor1 ctx.enc "List" encoded
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "List" && decCtorArity ctx.dec id == 1 then
      List.fromFoldable <$> (decode ctx (decCtorArg ctx.dec id 0) :: Maybe (Array a))
    else Nothing

instance Codec a => Codec (Maybe a) where
  encode ctx = case _ of
    Nothing -> encCtor0 ctx.enc "Nothing"
    Just value -> one ctx "Just" value
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else case decCtorTag ctx.dec id, decCtorArity ctx.dec id of
      "Nothing", 0 -> Just Nothing
      "Just", 1 -> Just <$> decode ctx (decCtorArg ctx.dec id 0)
      _, _ -> Nothing

instance (Codec a, Codec b) => Codec (Tuple a b) where
  encode ctx (Tuple a b) = two ctx "Tuple" a b
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "Tuple" && decCtorArity ctx.dec id == 2 then
      Tuple <$> decode ctx (decCtorArg ctx.dec id 0) <*> decode ctx (decCtorArg ctx.dec id 1)
    else Nothing

-- Native maps retain their host's ordering internally. The persistent format
-- uses PureScript/JS ordering, including UTF-16 (not UTF-8) string comparison.
-- Decoding rebuilds the map with its ordinary host comparator after checking
-- the canonical portable list; it never serializes the balancing/tree shape.
class KeyOrder a where
  compareKey :: a -> a -> Ordering

instance KeyOrder String where
  compareKey a b = compare (compareStrings a b) 0
instance KeyOrder Int where
  compareKey = compare
instance KeyOrder C.Ident where
  compareKey (C.Ident a) (C.Ident b) = compareKey a b
instance KeyOrder C.ModuleName where
  compareKey (C.ModuleName a) (C.ModuleName b) = compareKey a b
instance KeyOrder C.ProperName where
  compareKey (C.ProperName a) (C.ProperName b) = compareKey a b
instance KeyOrder B.Level where
  compareKey (B.Level a) (B.Level b) = compareKey a b
instance KeyOrder a => KeyOrder (Maybe a) where
  compareKey Nothing Nothing = EQ
  compareKey Nothing (Just _) = LT
  compareKey (Just _) Nothing = GT
  compareKey (Just a) (Just b) = compareKey a b
instance KeyOrder a => KeyOrder (C.Qualified a) where
  compareKey (C.Qualified am a) (C.Qualified bm b) = case compareKey am bm of
    EQ -> compareKey a b
    order -> order
instance KeyOrder C.ReExport where
  compareKey (C.ReExport am a) (C.ReExport bm b) = case compareKey am bm of
    EQ -> compareKey a b
    order -> order
instance KeyOrder S.EvalRef where
  compareKey (S.EvalExtern a) (S.EvalExtern b) = compareKey a b
  compareKey (S.EvalExtern _) (S.EvalLocal _ _) = LT
  compareKey (S.EvalLocal _ _) (S.EvalExtern _) = GT
  compareKey (S.EvalLocal am a) (S.EvalLocal bm b) = case compareKey am bm of
    EQ -> compareKey a b
    order -> order
instance KeyOrder S.InlineAccessor where
  compareKey (S.InlineProp a) (S.InlineProp b) = compareKey a b
  compareKey (S.InlineProp _) _ = LT
  compareKey _ (S.InlineProp _) = GT
  compareKey (S.InlineSpineProp a) (S.InlineSpineProp b) = compareKey a b
  compareKey (S.InlineSpineProp _) S.InlineRef = LT
  compareKey S.InlineRef (S.InlineSpineProp _) = GT
  compareKey S.InlineRef S.InlineRef = EQ

ascending :: forall a. KeyOrder a => Array a -> Boolean
ascending values = go 1
  where
  n = Array.length values
  go i
    | i >= n = true
    | otherwise = case Array.index values (i - 1), Array.index values i of
        Just a, Just b | compareKey a b == LT -> go (i + 1)
        _, _ -> false

ordered :: forall a. KeyOrder a => Array a -> Array a
ordered values = if ascending values then values else Array.sortBy compareKey values

ascendingPairs :: forall k v. KeyOrder k => Array (Tuple k v) -> Boolean
ascendingPairs values = go 1
  where
  n = Array.length values
  go i
    | i >= n = true
    | otherwise = case Array.index values (i - 1), Array.index values i of
        Just (Tuple a _), Just (Tuple b _) | compareKey a b == LT -> go (i + 1)
        _, _ -> false

instance (Ord k, KeyOrder k, Codec k, Codec v) => Codec (Map k v) where
  encode ctx value = do
    let entries = Map.toUnfoldable value :: Array (Tuple k v)
        sorted = if ascendingPairs entries then entries else Array.sortBy (\a b -> compareKey (fst a) (fst b)) entries
    encoded <- encode ctx sorted
    encCtor1 ctx.enc "Map" encoded
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "Map" && decCtorArity ctx.dec id == 1 then do
      entries <- decode ctx (decCtorArg ctx.dec id 0) :: Maybe (Array (Tuple k v))
      guard (ascendingPairs entries)
      pure (Map.fromFoldable entries)
    else Nothing

instance (Ord a, KeyOrder a, Codec a) => Codec (Set a) where
  encode ctx value = do
    encoded <- encode ctx (ordered (Set.toUnfoldable value :: Array a))
    encCtor1 ctx.enc "Set" encoded
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "Set" && decCtorArity ctx.dec id == 1 then do
      entries <- decode ctx (decCtorArg ctx.dec id 0) :: Maybe (Array a)
      guard (ascending entries)
      pure (Set.fromFoldable entries)
    else Nothing

instance (RowToList row fields, Fields fields row) => Codec (Record row) where
  encode ctx value = do
    names <- STGlobal.toEffect STArray.new
    vals <- STGlobal.toEffect STArray.new
    encodeFields (Proxy :: Proxy fields) ctx names vals value
    namesArr <- STGlobal.toEffect (STArray.unsafeFreeze names)
    valsArr <- STGlobal.toEffect (STArray.unsafeFreeze vals)
    encRecord ctx.enc namesArr valsArr
  decode ctx id =
    if decKind ctx.dec id /= kindRecord then Nothing
    else decodeFields (Proxy :: Proxy fields) ctx id 0 (decRecordLen ctx.dec id)

class EncodeFields (fields :: RowList Type) (row :: Row Type) where
  encodeFieldsFrom :: Proxy fields -> EncodeContext -> STArray Global String -> STArray Global Int -> Record row -> Effect Unit

instance EncodeFields Nil row where
  encodeFieldsFrom _ _ _ _ _ = pure unit

instance (IsSymbol label, Codec a, EncodeFields tail row, Row.Cons label a rest row) => EncodeFields (Cons label a tail) row where
  encodeFieldsFrom _ ctx names vals record = do
    value <- encode ctx (Record.get label record)
    void (STGlobal.toEffect (STArray.push (reflectSymbol label) names))
    void (STGlobal.toEffect (STArray.push value vals))
    encodeFieldsFrom (Proxy :: Proxy tail) ctx names vals record
    where label = Proxy :: Proxy label

class Fields (fields :: RowList Type) (row :: Row Type) | fields -> row where
  encodeFields :: Proxy fields -> EncodeContext -> STArray Global String -> STArray Global Int -> Record row -> Effect Unit
  decodeFields :: Proxy fields -> DecodeContext -> Int -> Int -> Int -> Maybe (Record row)

instance Fields Nil () where
  encodeFields _ _ _ _ _ = pure unit
  decodeFields _ _ _ idx len = if idx == len then Just {} else Nothing

instance (IsSymbol label, Codec a, Fields tail rest, EncodeFields tail row, Row.Cons label a rest row, Row.Lacks label rest) => Fields (Cons label a tail) row where
  encodeFields _ ctx names vals record = do
    value <- encode ctx (Record.get label record)
    void (STGlobal.toEffect (STArray.push (reflectSymbol label) names))
    void (STGlobal.toEffect (STArray.push value vals))
    encodeFieldsFrom (Proxy :: Proxy tail) ctx names vals record
    where label = Proxy :: Proxy label
  decodeFields _ ctx id idx len =
    if idx >= len || decRecordField ctx.dec id idx /= reflectSymbol label then Nothing
    else do
      decoded <- decode ctx (decRecordVal ctx.dec id idx)
      rest <- decodeFields (Proxy :: Proxy tail) ctx id (idx + 1) len
      pure (Record.insert label decoded rest)
    where label = Proxy :: Proxy label

genericEncode :: forall a rep. Generic a rep => Constructors rep => EncodeContext -> a -> Effect Int
genericEncode ctx value = do
  result <- encodeConstructor ctx (from value)
  encCtorN ctx.enc result.tag result.args

genericDecode :: forall a rep. Generic a rep => Constructors rep => DecodeContext -> Int -> Maybe a
genericDecode ctx id =
  if decKind ctx.dec id /= kindCtor then Nothing
  else
    let d = ctx.dec
        tag = decCtorTag d id
        arity = decCtorArity d id
    in to <$> decodeConstructor ctx tag id 0 arity

class Constructors rep where
  encodeConstructor :: EncodeContext -> rep -> Effect { tag :: String, args :: Array Int }
  decodeConstructor :: DecodeContext -> String -> Int -> Int -> Int -> Maybe rep

instance (Constructors a, Constructors b) => Constructors (Sum a b) where
  encodeConstructor ctx (Inl a) = encodeConstructor ctx a
  encodeConstructor ctx (Inr b) = encodeConstructor ctx b
  decodeConstructor ctx tag id offset arity =
    (Inl <$> decodeConstructor ctx tag id offset arity) <|> (Inr <$> decodeConstructor ctx tag id offset arity)

instance (IsSymbol name, Arguments args) => Constructors (Constructor name args) where
  encodeConstructor ctx (Constructor args) = do
    values <- encodeArguments ctx args
    pure { tag: reflectSymbol (Proxy :: Proxy name), args: values }
  decodeConstructor ctx tag id offset arity = do
    guard (tag == reflectSymbol (Proxy :: Proxy name))
    Constructor <$> decodeArguments ctx id offset arity

class Arguments rep where
  argumentCount :: Proxy rep -> Int
  encodeArguments :: EncodeContext -> rep -> Effect (Array Int)
  decodeArguments :: DecodeContext -> Int -> Int -> Int -> Maybe rep

instance Arguments NoArguments where
  argumentCount _ = 0
  encodeArguments _ _ = pure []
  decodeArguments _ _ _ len = if len == 0 then Just NoArguments else Nothing

instance Codec a => Arguments (Argument a) where
  argumentCount _ = 1
  encodeArguments ctx (Argument a) = Array.singleton <$> encode ctx a
  decodeArguments ctx id offset len =
    if len == 1 then Argument <$> decode ctx (decCtorArg ctx.dec id offset)
    else Nothing

instance (Arguments a, Arguments b) => Arguments (Product a b) where
  argumentCount _ = argumentCount (Proxy :: Proxy a) + argumentCount (Proxy :: Proxy b)
  encodeArguments ctx (Product a b) = append <$> encodeArguments ctx a <*> encodeArguments ctx b
  decodeArguments ctx id offset len =
    if len < count then Nothing
    else Product
      <$> decodeArguments ctx id offset count
      <*> decodeArguments ctx id (offset + count) (len - count)
    where count = argumentCount (Proxy :: Proxy a)

-- This explicit list is the versioned business schema: adding a constructor or
-- changing a record changes its portable representation and compiler identity.
instance Codec C.Ident where
  encode ctx (C.Ident value) = one ctx "Ident" value
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "Ident" && decCtorArity ctx.dec id == 1 then
      C.Ident <$> decode ctx (decCtorArg ctx.dec id 0)
    else Nothing

instance Codec C.ModuleName where
  encode ctx (C.ModuleName value) = one ctx "ModuleName" value
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "ModuleName" && decCtorArity ctx.dec id == 1 then
      C.ModuleName <$> decode ctx (decCtorArg ctx.dec id 0)
    else Nothing

instance Codec C.ProperName where
  encode ctx (C.ProperName value) = one ctx "ProperName" value
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "ProperName" && decCtorArity ctx.dec id == 1 then
      C.ProperName <$> decode ctx (decCtorArg ctx.dec id 0)
    else Nothing

instance Codec a => Codec (C.Qualified a) where
  encode ctx (C.Qualified name value) = two ctx "Qualified" name value
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "Qualified" && decCtorArity ctx.dec id == 2 then
      C.Qualified <$> decode ctx (decCtorArg ctx.dec id 0) <*> decode ctx (decCtorArg ctx.dec id 1)
    else Nothing

encodeMaybeWith :: forall a. EncodeContext -> (EncodeContext -> a -> Effect Int) -> Maybe a -> Effect Int
encodeMaybeWith ctx encElem = case _ of
  Nothing -> encCtor0 ctx.enc "Nothing"
  Just v -> do
    v' <- encElem ctx v
    encCtor1 ctx.enc "Just" v'

encodeSourcePos :: EncodeContext -> C.SourcePos -> Effect Int
encodeSourcePos ctx pos = do
  col <- encInt ctx.enc pos.column
  line <- encInt ctx.enc pos.line
  encRecord2 ctx.enc "column" col "line" line

encodeSourceSpan :: EncodeContext -> C.SourceSpan -> Effect Int
encodeSourceSpan ctx sp = do
  end <- encodeSourcePos ctx sp.end
  path <- encString ctx.enc sp.path
  start <- encodeSourcePos ctx sp.start
  encRecord3 ctx.enc "end" end "path" path "start" start

encodeSourceBindingId :: EncodeContext -> C.SourceBindingId -> Effect Int
encodeSourceBindingId ctx (C.SourceBindingId rec) = do
  bid <- encInt ctx.enc rec.bindingId
  mn <- encode ctx rec.moduleName
  r <- encRecord2 ctx.enc "bindingId" bid "moduleName" mn
  encCtor1 ctx.enc "SourceBindingId" r

encodeBindingUsage :: EncodeContext -> C.BindingUsage -> Effect Int
encodeBindingUsage ctx u = do
  binding <- encodeSourceBindingId ctx u.binding
  esc <- encode ctx u.hasEscapingUseContext
  maxU <- encode ctx u.maxUses
  encRecord3 ctx.enc "binding" binding "hasEscapingUseContext" esc "maxUses" maxU

encodeVariableUse :: EncodeContext -> C.VariableUse -> Effect Int
encodeVariableUse ctx u = do
  binding <- encodeSourceBindingId ctx u.binding
  lastUse <- encode ctx u.lastLocalUse
  encRecord2 ctx.enc "binding" binding "lastLocalUse" lastUse

encodeSourceUsage :: EncodeContext -> C.SourceUsage -> Effect Int
encodeSourceUsage ctx u = do
  bu <- encodeMaybeWith ctx encodeBindingUsage u.bindingUsage
  vu <- encodeMaybeWith ctx encodeVariableUse u.variableUse
  encRecord2 ctx.enc "bindingUsage" bu "variableUse" vu

encodeDataConstructor :: EncodeContext -> C.DataConstructor -> Effect Int
encodeDataConstructor ctx c = do
  fields <- encode ctx c.fields
  name <- encString ctx.enc c.name
  encRecord2 ctx.enc "fields" fields "name" name

encodeDataDecl :: EncodeContext -> C.DataDecl -> Effect Int
encodeDataDecl ctx d = do
  ctors <- encodeArrayWith ctx encodeDataConstructor d.constructors
  name <- encString ctx.enc d.name
  vars <- encode ctx d.vars
  encRecord3 ctx.enc "constructors" ctors "name" name "vars" vars

encodeClassDecl :: EncodeContext -> C.ClassDecl -> Effect Int
encodeClassDecl ctx c = do
  methods <- encode ctx c.methods
  name <- encString ctx.enc c.name
  supers <- encode ctx c.superclasses
  vars <- encode ctx c.vars
  encRecord4 ctx.enc "methods" methods "name" name "superclasses" supers "vars" vars

instance Codec C.Ann where
  encode ctx (C.Ann rec) = do
    meta <- encode ctx rec.meta
    sourceUsage <- encodeMaybeWith ctx encodeSourceUsage rec.sourceUsage
    span <- encodeSourceSpan ctx rec.span
    ty <- encodeMaybeExprType ctx rec."type"
    r <- encRecord4 ctx.enc "meta" meta "sourceUsage" sourceUsage "span" span "type" ty
    encCtor1 ctx.enc "Ann" r
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "Ann" && decCtorArity ctx.dec id == 1 then
      C.Ann <$> decode ctx (decCtorArg ctx.dec id 0)
    else Nothing

instance Codec C.SourceBindingId where
  encode = encodeSourceBindingId
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "SourceBindingId" && decCtorArity ctx.dec id == 1 then
      C.SourceBindingId <$> decode ctx (decCtorArg ctx.dec id 0)
    else Nothing

instance Codec C.ExprType where
  encode = encodeExprType
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "TypeRef" && decCtorArity ctx.dec id == 1 then do
      index <- decode ctx (decCtorArg ctx.dec id 0)
      Array.index ctx.types index
    else Nothing

encodeExprType :: EncodeContext -> C.ExprType -> Effect Int
encodeExprType ctx value = do
  known <- TypeMemo.lookup ctx.typeMemo value
  index <- if known >= 0 then pure known else do
    encoded <- encodeType ctx value
    index <- encType ctx.enc encoded
    TypeMemo.insert ctx.typeMemo value index
    pure index
  encodedIdx <- encInt ctx.enc index
  encCtor1 ctx.enc "TypeRef" encodedIdx

encodeMaybeExprType :: EncodeContext -> Maybe C.ExprType -> Effect Int
encodeMaybeExprType ctx = case _ of
  Nothing -> encCtor0 ctx.enc "Nothing"
  Just ty -> do
    id <- encodeExprType ctx ty
    encCtor1 ctx.enc "Just" id

encodeStringArray :: EncodeContext -> Array String -> Effect Int
encodeStringArray ctx values = do
  let n = Array.length values
  if n == 0 then encArray ctx.enc []
  else if n == 1 then case Array.index values 0 of
    Just s0 -> do
      id0 <- encString ctx.enc s0
      encArray ctx.enc [ id0 ]
    Nothing -> encArray ctx.enc []
  else if n == 2 then case Array.index values 0, Array.index values 1 of
    Just s0, Just s1 -> do
      id0 <- encString ctx.enc s0
      id1 <- encString ctx.enc s1
      encArray ctx.enc [ id0, id1 ]
    _, _ -> encArray ctx.enc []
  else do
    arr <- STGlobal.toEffect STArray.new
    forE 0 n \i -> case Array.index values i of
      Just s -> do
        id <- encString ctx.enc s
        void (STGlobal.toEffect (STArray.push id arr))
      Nothing -> pure unit
    encoded <- STGlobal.toEffect (STArray.unsafeFreeze arr)
    encArray ctx.enc encoded

encodeExprTypeArray :: EncodeContext -> Array C.ExprType -> Effect Int
encodeExprTypeArray ctx values = do
  let n = Array.length values
  if n == 0 then encArray ctx.enc []
  else if n == 1 then case Array.index values 0 of
    Just v0 -> do
      id0 <- encodeExprType ctx v0
      encArray ctx.enc [ id0 ]
    Nothing -> encArray ctx.enc []
  else if n == 2 then case Array.index values 0, Array.index values 1 of
    Just v0, Just v1 -> do
      id0 <- encodeExprType ctx v0
      id1 <- encodeExprType ctx v1
      encArray ctx.enc [ id0, id1 ]
    _, _ -> encArray ctx.enc []
  else do
    arr <- STGlobal.toEffect STArray.new
    forE 0 n \i -> case Array.index values i of
      Just v -> do
        id <- encodeExprType ctx v
        void (STGlobal.toEffect (STArray.push id arr))
      Nothing -> pure unit
    encoded <- STGlobal.toEffect (STArray.unsafeFreeze arr)
    encArray ctx.enc encoded

encodeRowFields :: EncodeContext -> Array (Tuple String C.ExprType) -> Effect Int
encodeRowFields ctx values = do
  let n = Array.length values
  if n == 0 then encArray ctx.enc []
  else if n == 1 then case Array.index values 0 of
    Just (Tuple k0 v0) -> do
      ek0 <- encString ctx.enc k0
      ev0 <- encodeExprType ctx v0
      id0 <- encCtor2 ctx.enc "Tuple" ek0 ev0
      encArray ctx.enc [ id0 ]
    Nothing -> encArray ctx.enc []
  else do
    arr <- STGlobal.toEffect STArray.new
    forE 0 n \i -> case Array.index values i of
      Just (Tuple k v) -> do
        ek <- encString ctx.enc k
        ev <- encodeExprType ctx v
        id <- encCtor2 ctx.enc "Tuple" ek ev
        void (STGlobal.toEffect (STArray.push id arr))
      Nothing -> pure unit
    encoded <- STGlobal.toEffect (STArray.unsafeFreeze arr)
    encArray ctx.enc encoded

encodeConstraints :: EncodeContext -> Array (Tuple (Array String) (Array C.ExprType)) -> Effect Int
encodeConstraints ctx values = do
  let n = Array.length values
  if n == 0 then encArray ctx.enc []
  else if n == 1 then case Array.index values 0 of
    Just (Tuple c0 a0) -> do
      ec0 <- encodeStringArray ctx c0
      ea0 <- encodeExprTypeArray ctx a0
      id0 <- encCtor2 ctx.enc "Tuple" ec0 ea0
      encArray ctx.enc [ id0 ]
    Nothing -> encArray ctx.enc []
  else do
    arr <- STGlobal.toEffect STArray.new
    forE 0 n \i -> case Array.index values i of
      Just (Tuple c a) -> do
        ec <- encodeStringArray ctx c
        ea <- encodeExprTypeArray ctx a
        id <- encCtor2 ctx.enc "Tuple" ec ea
        void (STGlobal.toEffect (STArray.push id arr))
      Nothing -> pure unit
    encoded <- STGlobal.toEffect (STArray.unsafeFreeze arr)
    encArray ctx.enc encoded

encodeType :: EncodeContext -> C.ExprType -> Effect Int
encodeType ctx = case _ of
  C.Int -> encCtor0 ctx.enc "Int"
  C.Number -> encCtor0 ctx.enc "Number"
  C.String -> encCtor0 ctx.enc "String"
  C.Char -> encCtor0 ctx.enc "Char"
  C.Boolean -> encCtor0 ctx.enc "Boolean"
  C.Unit -> encCtor0 ctx.enc "Unit"
  C.Any -> encCtor0 ctx.enc "Any"
  C.TypeLevelString a -> do
    a' <- encString ctx.enc a
    encCtor1 ctx.enc "TypeLevelString" a'
  C.Array a -> do
    a' <- encodeExprType ctx a
    encCtor1 ctx.enc "Array" a'
  C.TypeVar a -> do
    a' <- encString ctx.enc a
    encCtor1 ctx.enc "TypeVar" a'
  C.ADT a b c -> do
    a' <- encString ctx.enc a
    b' <- encodeStringArray ctx b
    c' <- encodeExprTypeArray ctx c
    encCtor3 ctx.enc "ADT" a' b' c'
  C.TypeApp a b -> do
    a' <- encodeExprType ctx a
    b' <- encodeExprTypeArray ctx b
    encCtor2 ctx.enc "TypeApp" a' b'
  C.Func a b -> do
    a' <- encodeExprTypeArray ctx a
    b' <- encodeExprType ctx b
    encCtor2 ctx.enc "Func" a' b'
  C.Row a b -> do
    a' <- encodeRowFields ctx a
    b' <- encodeMaybeExprType ctx b
    encCtor2 ctx.enc "Row" a' b'
  C.Record a -> do
    a' <- encodeExprType ctx a
    encCtor1 ctx.enc "Record" a'
  C.ForAll a b -> do
    a' <- encodeStringArray ctx a
    b' <- encodeExprType ctx b
    encCtor2 ctx.enc "ForAll" a' b'
  C.TypeLam a b -> do
    a' <- encodeStringArray ctx a
    b' <- encodeExprType ctx b
    encCtor2 ctx.enc "TypeLam" a' b'
  C.ConstrainedType a b -> do
    a' <- encodeConstraints ctx a
    b' <- encodeExprType ctx b
    encCtor2 ctx.enc "ConstrainedType" a' b'

decodeType :: DecodeContext -> Int -> Maybe C.ExprType
decodeType ctx id =
  if decKind ctx.dec id /= kindCtor then Nothing
  else
    let d = ctx.dec
    in case decCtorTag d id, decCtorArity d id of
      "Int", 0 -> Just C.Int
      "Number", 0 -> Just C.Number
      "String", 0 -> Just C.String
      "Char", 0 -> Just C.Char
      "Boolean", 0 -> Just C.Boolean
      "Unit", 0 -> Just C.Unit
      "Any", 0 -> Just C.Any
      "TypeLevelString", 1 -> C.TypeLevelString <$> decode ctx (decCtorArg d id 0)
      "Array", 1 -> C.Array <$> decode ctx (decCtorArg d id 0)
      "TypeVar", 1 -> C.TypeVar <$> decode ctx (decCtorArg d id 0)
      "ADT", 3 -> C.ADT <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1) <*> decode ctx (decCtorArg d id 2)
      "TypeApp", 2 -> C.TypeApp <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
      "Func", 2 -> C.Func <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
      "Row", 2 -> C.Row <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
      "Record", 1 -> C.Record <$> decode ctx (decCtorArg d id 0)
      "ForAll", 2 -> C.ForAll <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
      "TypeLam", 2 -> C.TypeLam <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
      "ConstrainedType", 2 -> C.ConstrainedType <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
      _, _ -> Nothing

instance Codec C.Meta where
  encode ctx = case _ of
    C.IsConstructor a b -> two ctx "IsConstructor" a b
    C.IsNewtype -> encCtor0 ctx.enc "IsNewtype"
    C.IsTypeClassConstructor -> encCtor0 ctx.enc "IsTypeClassConstructor"
    C.IsForeign -> encCtor0 ctx.enc "IsForeign"
    C.IsWhere -> encCtor0 ctx.enc "IsWhere"
    C.IsSyntheticApp -> encCtor0 ctx.enc "IsSyntheticApp"
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else
      let d = ctx.dec
      in case decCtorTag d id, decCtorArity d id of
        "IsConstructor", 2 -> C.IsConstructor <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
        "IsNewtype", 0 -> Just C.IsNewtype
        "IsTypeClassConstructor", 0 -> Just C.IsTypeClassConstructor
        "IsForeign", 0 -> Just C.IsForeign
        "IsWhere", 0 -> Just C.IsWhere
        "IsSyntheticApp", 0 -> Just C.IsSyntheticApp
        _, _ -> Nothing

instance Codec C.ConstructorType where
  encode ctx = case _ of
    C.ProductType -> encCtor0 ctx.enc "ProductType"
    C.SumType -> encCtor0 ctx.enc "SumType"
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else case decCtorTag ctx.dec id, decCtorArity ctx.dec id of
      "ProductType", 0 -> Just C.ProductType
      "SumType", 0 -> Just C.SumType
      _, _ -> Nothing

instance Codec C.Comment where
  encode ctx = case _ of
    C.LineComment a -> one ctx "LineComment" a
    C.BlockComment a -> one ctx "BlockComment" a
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else case decCtorTag ctx.dec id, decCtorArity ctx.dec id of
      "LineComment", 1 -> C.LineComment <$> decode ctx (decCtorArg ctx.dec id 0)
      "BlockComment", 1 -> C.BlockComment <$> decode ctx (decCtorArg ctx.dec id 0)
      _, _ -> Nothing

moduleRecordFields :: Array String
moduleRecordFields =
  [ "classDecls", "comments", "dataDecls", "decls", "exports", "foreign", "imports", "name", "path", "reExports", "span" ]

instance Codec a => Codec (C.Module a) where
  encode ctx (C.Module rec) = do
    classDecls <- encodeArrayWith ctx encodeClassDecl rec.classDecls
    comments <- encode ctx rec.comments
    dataDecls <- encodeArrayWith ctx encodeDataDecl rec.dataDecls
    decls <- encode ctx rec.decls
    exports <- encode ctx rec.exports
    foreigns <- encode ctx rec.foreign
    imports <- encode ctx rec.imports
    name <- encode ctx rec.name
    path <- encString ctx.enc rec.path
    reExports <- encode ctx rec.reExports
    span <- encodeSourceSpan ctx rec.span
    r <- encRecord ctx.enc moduleRecordFields
      [ classDecls, comments, dataDecls, decls, exports, foreigns, imports, name, path, reExports, span ]
    encCtor1 ctx.enc "Module" r
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "Module" && decCtorArity ctx.dec id == 1 then
      C.Module <$> decode ctx (decCtorArg ctx.dec id 0)
    else Nothing

instance Codec a => Codec (C.Import a) where
  encode ctx (C.Import a b) = two ctx "Import" a b
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "Import" && decCtorArity ctx.dec id == 2 then
      C.Import <$> decode ctx (decCtorArg ctx.dec id 0) <*> decode ctx (decCtorArg ctx.dec id 1)
    else Nothing

instance Codec C.ReExport where
  encode ctx (C.ReExport a b) = two ctx "ReExport" a b
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "ReExport" && decCtorArity ctx.dec id == 2 then
      C.ReExport <$> decode ctx (decCtorArg ctx.dec id 0) <*> decode ctx (decCtorArg ctx.dec id 1)
    else Nothing

instance Codec a => Codec (C.Bind a) where
  encode ctx = case _ of
    C.NonRec a -> one ctx "NonRec" a
    C.Rec a -> one ctx "Rec" a
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else case decCtorTag ctx.dec id, decCtorArity ctx.dec id of
      "NonRec", 1 -> C.NonRec <$> decode ctx (decCtorArg ctx.dec id 0)
      "Rec", 1 -> C.Rec <$> decode ctx (decCtorArg ctx.dec id 0)
      _, _ -> Nothing

instance Codec a => Codec (C.Binding a) where
  encode ctx (C.Binding a b c) = three ctx "Binding" a b c
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "Binding" && decCtorArity ctx.dec id == 3 then
      C.Binding <$> decode ctx (decCtorArg ctx.dec id 0) <*> decode ctx (decCtorArg ctx.dec id 1) <*> decode ctx (decCtorArg ctx.dec id 2)
    else Nothing

instance Codec a => Codec (C.Expr a) where
  encode ctx = case _ of
    C.ExprVar a b -> two ctx "ExprVar" a b
    C.ExprLit a b -> two ctx "ExprLit" a b
    C.ExprConstructor a b c d -> four ctx "ExprConstructor" a b c d
    C.ExprAccessor a b c -> three ctx "ExprAccessor" a b c
    C.ExprUpdate a b c -> three ctx "ExprUpdate" a b c
    C.ExprAbs a b c -> three ctx "ExprAbs" a b c
    C.ExprApp a b c -> three ctx "ExprApp" a b c
    C.ExprCase a b c -> three ctx "ExprCase" a b c
    C.ExprLet a b c -> three ctx "ExprLet" a b c
    C.ExprTypeApp a b c -> three ctx "ExprTypeApp" a b c
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else
      let d = ctx.dec
      in case decCtorTag d id, decCtorArity d id of
        "ExprVar", 2 -> C.ExprVar <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
        "ExprLit", 2 -> C.ExprLit <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
        "ExprConstructor", 4 -> C.ExprConstructor <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1) <*> decode ctx (decCtorArg d id 2) <*> decode ctx (decCtorArg d id 3)
        "ExprAccessor", 3 -> C.ExprAccessor <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1) <*> decode ctx (decCtorArg d id 2)
        "ExprUpdate", 3 -> C.ExprUpdate <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1) <*> decode ctx (decCtorArg d id 2)
        "ExprAbs", 3 -> C.ExprAbs <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1) <*> decode ctx (decCtorArg d id 2)
        "ExprApp", 3 -> C.ExprApp <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1) <*> decode ctx (decCtorArg d id 2)
        "ExprCase", 3 -> C.ExprCase <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1) <*> decode ctx (decCtorArg d id 2)
        "ExprLet", 3 -> C.ExprLet <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1) <*> decode ctx (decCtorArg d id 2)
        "ExprTypeApp", 3 -> C.ExprTypeApp <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1) <*> decode ctx (decCtorArg d id 2)
        _, _ -> Nothing

instance Codec a => Codec (C.CaseAlternative a) where
  encode ctx (C.CaseAlternative a b) = two ctx "CaseAlternative" a b
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "CaseAlternative" && decCtorArity ctx.dec id == 2 then
      C.CaseAlternative <$> decode ctx (decCtorArg ctx.dec id 0) <*> decode ctx (decCtorArg ctx.dec id 1)
    else Nothing

instance Codec a => Codec (C.CaseGuard a) where
  encode ctx = case _ of
    C.Unconditional a -> one ctx "Unconditional" a
    C.Guarded a -> one ctx "Guarded" a
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else case decCtorTag ctx.dec id, decCtorArity ctx.dec id of
      "Unconditional", 1 -> C.Unconditional <$> decode ctx (decCtorArg ctx.dec id 0)
      "Guarded", 1 -> C.Guarded <$> decode ctx (decCtorArg ctx.dec id 0)
      _, _ -> Nothing

instance Codec a => Codec (C.Guard a) where
  encode ctx (C.Guard a b) = two ctx "Guard" a b
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "Guard" && decCtorArity ctx.dec id == 2 then
      C.Guard <$> decode ctx (decCtorArg ctx.dec id 0) <*> decode ctx (decCtorArg ctx.dec id 1)
    else Nothing

instance Codec a => Codec (C.Prop a) where
  encode ctx (C.Prop name value) = two ctx "Prop" name value
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "Prop" && decCtorArity ctx.dec id == 2 then
      C.Prop <$> decode ctx (decCtorArg ctx.dec id 0) <*> decode ctx (decCtorArg ctx.dec id 1)
    else Nothing

instance Codec a => Codec (C.Literal a) where
  encode ctx = case _ of
    C.LitInt value -> one ctx "LitInt" value
    C.LitNumber value -> one ctx "LitNumber" value
    C.LitString value -> one ctx "LitString" value
    C.LitChar value -> one ctx "LitChar" value
    C.LitBoolean value -> one ctx "LitBoolean" value
    C.LitArray value -> one ctx "LitArray" value
    C.LitRecord value -> one ctx "LitRecord" value
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else
      let d = ctx.dec
      in case decCtorTag d id, decCtorArity d id of
        "LitInt", 1 -> C.LitInt <$> decode ctx (decCtorArg d id 0)
        "LitNumber", 1 -> C.LitNumber <$> decode ctx (decCtorArg d id 0)
        "LitString", 1 -> C.LitString <$> decode ctx (decCtorArg d id 0)
        "LitChar", 1 -> C.LitChar <$> decode ctx (decCtorArg d id 0)
        "LitBoolean", 1 -> C.LitBoolean <$> decode ctx (decCtorArg d id 0)
        "LitArray", 1 -> C.LitArray <$> decode ctx (decCtorArg d id 0)
        "LitRecord", 1 -> C.LitRecord <$> decode ctx (decCtorArg d id 0)
        _, _ -> Nothing

instance Codec a => Codec (C.Binder a) where
  encode ctx = case _ of
    C.BinderNull a -> one ctx "BinderNull" a
    C.BinderVar a b -> two ctx "BinderVar" a b
    C.BinderNamed a b c -> three ctx "BinderNamed" a b c
    C.BinderLit a b -> two ctx "BinderLit" a b
    C.BinderConstructor a b c d -> four ctx "BinderConstructor" a b c d
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else
      let d = ctx.dec
      in case decCtorTag d id, decCtorArity d id of
        "BinderNull", 1 -> C.BinderNull <$> decode ctx (decCtorArg d id 0)
        "BinderVar", 2 -> C.BinderVar <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
        "BinderNamed", 3 -> C.BinderNamed <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1) <*> decode ctx (decCtorArg d id 2)
        "BinderLit", 2 -> C.BinderLit <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
        "BinderConstructor", 4 -> C.BinderConstructor <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1) <*> decode ctx (decCtorArg d id 2) <*> decode ctx (decCtorArg d id 3)
        _, _ -> Nothing

instance Codec a => Codec (B.BackendSyntax a) where
  encode = encodeBackendSyntax
  decode = decodeBackendSyntax

encodeBackendSyntax :: forall a. Codec a => EncodeContext -> B.BackendSyntax a -> Effect Int
encodeBackendSyntax ctx = case _ of
  B.Var a -> one ctx "Var" a
  B.Local a b -> two ctx "Local" a b
  B.Lit a -> one ctx "Lit" a
  B.App a b -> two ctx "App" a b
  B.TypeApp a b -> two ctx "TypeApp" a b
  B.Abs a b -> two ctx "Abs" a b
  B.UncurriedApp a b -> two ctx "UncurriedApp" a b
  B.UncurriedAbs a b -> two ctx "UncurriedAbs" a b
  B.UncurriedEffectApp a b -> two ctx "UncurriedEffectApp" a b
  B.UncurriedEffectAbs a b -> two ctx "UncurriedEffectAbs" a b
  B.Accessor a b -> two ctx "Accessor" a b
  B.Update a b -> two ctx "Update" a b
  B.CtorSaturated a b c d e -> five ctx "CtorSaturated" a b c d e
  B.CtorDef a b c d -> four ctx "CtorDef" a b c d
  B.LetRec a b c -> three ctx "LetRec" a b c
  B.Let a b c d -> four ctx "Let" a b c d
  B.EffectBind a b c d -> four ctx "EffectBind" a b c d
  B.EffectPure a -> one ctx "EffectPure" a
  B.EffectDefer a -> one ctx "EffectDefer" a
  B.Branch a b -> two ctx "Branch" a b
  B.PrimOp a -> one ctx "PrimOp" a
  B.PrimEffect a -> one ctx "PrimEffect" a
  B.PrimUndefined -> encCtor0 ctx.enc "PrimUndefined"
  B.Fail a -> one ctx "Fail" a
  B.Typed a b -> two ctx "Typed" a b

decodeBackendSyntax :: forall a. Codec a => DecodeContext -> Int -> Maybe (B.BackendSyntax a)
decodeBackendSyntax ctx id =
  if decKind ctx.dec id /= kindCtor then Nothing
  else
    let d = ctx.dec
    in case decCtorTag d id, decCtorArity d id of
      "Var", 1 -> B.Var <$> decode ctx (decCtorArg d id 0)
      "Local", 2 -> B.Local <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
      "Lit", 1 -> B.Lit <$> decode ctx (decCtorArg d id 0)
      "App", 2 -> B.App <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
      "TypeApp", 2 -> B.TypeApp <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
      "Abs", 2 -> B.Abs <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
      "UncurriedApp", 2 -> B.UncurriedApp <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
      "UncurriedAbs", 2 -> B.UncurriedAbs <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
      "UncurriedEffectApp", 2 -> B.UncurriedEffectApp <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
      "UncurriedEffectAbs", 2 -> B.UncurriedEffectAbs <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
      "Accessor", 2 -> B.Accessor <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
      "Update", 2 -> B.Update <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
      "CtorSaturated", 5 -> B.CtorSaturated <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1) <*> decode ctx (decCtorArg d id 2) <*> decode ctx (decCtorArg d id 3) <*> decode ctx (decCtorArg d id 4)
      "CtorDef", 4 -> B.CtorDef <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1) <*> decode ctx (decCtorArg d id 2) <*> decode ctx (decCtorArg d id 3)
      "LetRec", 3 -> B.LetRec <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1) <*> decode ctx (decCtorArg d id 2)
      "Let", 4 -> B.Let <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1) <*> decode ctx (decCtorArg d id 2) <*> decode ctx (decCtorArg d id 3)
      "EffectBind", 4 -> B.EffectBind <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1) <*> decode ctx (decCtorArg d id 2) <*> decode ctx (decCtorArg d id 3)
      "EffectPure", 1 -> B.EffectPure <$> decode ctx (decCtorArg d id 0)
      "EffectDefer", 1 -> B.EffectDefer <$> decode ctx (decCtorArg d id 0)
      "Branch", 2 -> B.Branch <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
      "PrimOp", 1 -> B.PrimOp <$> decode ctx (decCtorArg d id 0)
      "PrimEffect", 1 -> B.PrimEffect <$> decode ctx (decCtorArg d id 0)
      "PrimUndefined", 0 -> Just B.PrimUndefined
      "Fail", 1 -> B.Fail <$> decode ctx (decCtorArg d id 0)
      "Typed", 2 -> B.Typed <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
      _, _ -> Nothing

instance Codec B.Level where
  encode ctx (B.Level n) = one ctx "Level" n
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "Level" && decCtorArity ctx.dec id == 1 then
      B.Level <$> decode ctx (decCtorArg ctx.dec id 0)
    else Nothing

instance Codec a => Codec (B.Pair a) where
  encode ctx (B.Pair a b) = two ctx "Pair" a b
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "Pair" && decCtorArity ctx.dec id == 2 then
      B.Pair <$> decode ctx (decCtorArg ctx.dec id 0) <*> decode ctx (decCtorArg ctx.dec id 1)
    else Nothing

instance Codec B.BackendAccessor where
  encode ctx = case _ of
    B.GetProp a -> one ctx "GetProp" a
    B.GetIndex a -> one ctx "GetIndex" a
    B.GetCtorField a b c d e f -> six ctx "GetCtorField" a b c d e f
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else
      let d = ctx.dec
      in case decCtorTag d id, decCtorArity d id of
        "GetProp", 1 -> B.GetProp <$> decode ctx (decCtorArg d id 0)
        "GetIndex", 1 -> B.GetIndex <$> decode ctx (decCtorArg d id 0)
        "GetCtorField", 6 -> B.GetCtorField <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1) <*> decode ctx (decCtorArg d id 2) <*> decode ctx (decCtorArg d id 3) <*> decode ctx (decCtorArg d id 4) <*> decode ctx (decCtorArg d id 5)
        _, _ -> Nothing

instance Codec a => Codec (B.BackendOperator a) where
  encode ctx = case _ of
    B.Op1 a b -> two ctx "Op1" a b
    B.Op2 a b c -> three ctx "Op2" a b c
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else
      let d = ctx.dec
      in case decCtorTag d id, decCtorArity d id of
        "Op1", 2 -> B.Op1 <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
        "Op2", 3 -> B.Op2 <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1) <*> decode ctx (decCtorArg d id 2)
        _, _ -> Nothing

instance Codec B.BackendOperator1 where
  encode ctx = case _ of
    B.OpBooleanNot -> encCtor0 ctx.enc "OpBooleanNot"
    B.OpIntBitNot -> encCtor0 ctx.enc "OpIntBitNot"
    B.OpIntNegate -> encCtor0 ctx.enc "OpIntNegate"
    B.OpNumberNegate -> encCtor0 ctx.enc "OpNumberNegate"
    B.OpArrayLength -> encCtor0 ctx.enc "OpArrayLength"
    B.OpIsTag a -> one ctx "OpIsTag" a
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else case decCtorTag ctx.dec id, decCtorArity ctx.dec id of
      "OpBooleanNot", 0 -> Just B.OpBooleanNot
      "OpIntBitNot", 0 -> Just B.OpIntBitNot
      "OpIntNegate", 0 -> Just B.OpIntNegate
      "OpNumberNegate", 0 -> Just B.OpNumberNegate
      "OpArrayLength", 0 -> Just B.OpArrayLength
      "OpIsTag", 1 -> B.OpIsTag <$> decode ctx (decCtorArg ctx.dec id 0)
      _, _ -> Nothing

instance Codec B.BackendOperator2 where
  encode ctx = case _ of
    B.OpArrayIndex -> encCtor0 ctx.enc "OpArrayIndex"
    B.OpBooleanAnd -> encCtor0 ctx.enc "OpBooleanAnd"
    B.OpBooleanOr -> encCtor0 ctx.enc "OpBooleanOr"
    B.OpBooleanOrd a -> one ctx "OpBooleanOrd" a
    B.OpCharOrd a -> one ctx "OpCharOrd" a
    B.OpIntBitAnd -> encCtor0 ctx.enc "OpIntBitAnd"
    B.OpIntBitOr -> encCtor0 ctx.enc "OpIntBitOr"
    B.OpIntBitShiftLeft -> encCtor0 ctx.enc "OpIntBitShiftLeft"
    B.OpIntBitShiftRight -> encCtor0 ctx.enc "OpIntBitShiftRight"
    B.OpIntBitXor -> encCtor0 ctx.enc "OpIntBitXor"
    B.OpIntBitZeroFillShiftRight -> encCtor0 ctx.enc "OpIntBitZeroFillShiftRight"
    B.OpIntNum a -> one ctx "OpIntNum" a
    B.OpIntOrd a -> one ctx "OpIntOrd" a
    B.OpNumberNum a -> one ctx "OpNumberNum" a
    B.OpNumberOrd a -> one ctx "OpNumberOrd" a
    B.OpStringAppend -> encCtor0 ctx.enc "OpStringAppend"
    B.OpStringOrd a -> one ctx "OpStringOrd" a
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else
      let d = ctx.dec
      in case decCtorTag d id, decCtorArity d id of
        "OpArrayIndex", 0 -> Just B.OpArrayIndex
        "OpBooleanAnd", 0 -> Just B.OpBooleanAnd
        "OpBooleanOr", 0 -> Just B.OpBooleanOr
        "OpBooleanOrd", 1 -> B.OpBooleanOrd <$> decode ctx (decCtorArg d id 0)
        "OpCharOrd", 1 -> B.OpCharOrd <$> decode ctx (decCtorArg d id 0)
        "OpIntBitAnd", 0 -> Just B.OpIntBitAnd
        "OpIntBitOr", 0 -> Just B.OpIntBitOr
        "OpIntBitShiftLeft", 0 -> Just B.OpIntBitShiftLeft
        "OpIntBitShiftRight", 0 -> Just B.OpIntBitShiftRight
        "OpIntBitXor", 0 -> Just B.OpIntBitXor
        "OpIntBitZeroFillShiftRight", 0 -> Just B.OpIntBitZeroFillShiftRight
        "OpIntNum", 1 -> B.OpIntNum <$> decode ctx (decCtorArg d id 0)
        "OpIntOrd", 1 -> B.OpIntOrd <$> decode ctx (decCtorArg d id 0)
        "OpNumberNum", 1 -> B.OpNumberNum <$> decode ctx (decCtorArg d id 0)
        "OpNumberOrd", 1 -> B.OpNumberOrd <$> decode ctx (decCtorArg d id 0)
        "OpStringAppend", 0 -> Just B.OpStringAppend
        "OpStringOrd", 1 -> B.OpStringOrd <$> decode ctx (decCtorArg d id 0)
        _, _ -> Nothing

instance Codec B.BackendOperatorNum where
  encode ctx = case _ of
    B.OpAdd -> encCtor0 ctx.enc "OpAdd"
    B.OpDivide -> encCtor0 ctx.enc "OpDivide"
    B.OpMultiply -> encCtor0 ctx.enc "OpMultiply"
    B.OpSubtract -> encCtor0 ctx.enc "OpSubtract"
    B.OpMod -> encCtor0 ctx.enc "OpMod"
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else case decCtorTag ctx.dec id, decCtorArity ctx.dec id of
      "OpAdd", 0 -> Just B.OpAdd
      "OpDivide", 0 -> Just B.OpDivide
      "OpMultiply", 0 -> Just B.OpMultiply
      "OpSubtract", 0 -> Just B.OpSubtract
      "OpMod", 0 -> Just B.OpMod
      _, _ -> Nothing

instance Codec B.BackendOperatorOrd where
  encode ctx = case _ of
    B.OpEq -> encCtor0 ctx.enc "OpEq"
    B.OpNotEq -> encCtor0 ctx.enc "OpNotEq"
    B.OpGt -> encCtor0 ctx.enc "OpGt"
    B.OpGte -> encCtor0 ctx.enc "OpGte"
    B.OpLt -> encCtor0 ctx.enc "OpLt"
    B.OpLte -> encCtor0 ctx.enc "OpLte"
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else case decCtorTag ctx.dec id, decCtorArity ctx.dec id of
      "OpEq", 0 -> Just B.OpEq
      "OpNotEq", 0 -> Just B.OpNotEq
      "OpGt", 0 -> Just B.OpGt
      "OpGte", 0 -> Just B.OpGte
      "OpLt", 0 -> Just B.OpLt
      "OpLte", 0 -> Just B.OpLte
      _, _ -> Nothing

instance Codec a => Codec (B.BackendEffect a) where
  encode ctx = case _ of
    B.EffectRefNew a -> one ctx "EffectRefNew" a
    B.EffectRefRead a -> one ctx "EffectRefRead" a
    B.EffectRefWrite a b -> two ctx "EffectRefWrite" a b
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else
      let d = ctx.dec
      in case decCtorTag d id, decCtorArity d id of
        "EffectRefNew", 1 -> B.EffectRefNew <$> decode ctx (decCtorArg d id 0)
        "EffectRefRead", 1 -> B.EffectRefRead <$> decode ctx (decCtorArg d id 0)
        "EffectRefWrite", 2 -> B.EffectRefWrite <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
        _, _ -> Nothing

instance Codec A.Capture where
  encode ctx = case _ of
    A.CaptureNone -> encCtor0 ctx.enc "CaptureNone"
    A.CaptureBranch -> encCtor0 ctx.enc "CaptureBranch"
    A.CaptureClosure -> encCtor0 ctx.enc "CaptureClosure"
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else case decCtorTag ctx.dec id, decCtorArity ctx.dec id of
      "CaptureNone", 0 -> Just A.CaptureNone
      "CaptureBranch", 0 -> Just A.CaptureBranch
      "CaptureClosure", 0 -> Just A.CaptureClosure
      _, _ -> Nothing

usageRecordFields :: Array String
usageRecordFields = [ "access", "arities", "call", "captured", "case", "total", "update" ]

instance Codec A.Usage where
  encode ctx (A.Usage rec) = do
    access <- encInt ctx.enc rec.access
    arities <- encode ctx rec.arities
    call <- encInt ctx.enc rec.call
    captured <- encode ctx rec.captured
    kase <- encInt ctx.enc rec.case
    total <- encInt ctx.enc rec.total
    update <- encInt ctx.enc rec.update
    r <- encRecord ctx.enc usageRecordFields [ access, arities, call, captured, kase, total, update ]
    encCtor1 ctx.enc "Usage" r
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "Usage" && decCtorArity ctx.dec id == 1 then
      A.Usage <$> decode ctx (decCtorArg ctx.dec id 0)
    else Nothing

instance Codec A.Complexity where
  encode ctx = case _ of
    A.Trivial -> encCtor0 ctx.enc "Trivial"
    A.Deref -> encCtor0 ctx.enc "Deref"
    A.KnownSize -> encCtor0 ctx.enc "KnownSize"
    A.NonTrivial -> encCtor0 ctx.enc "NonTrivial"
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else case decCtorTag ctx.dec id, decCtorArity ctx.dec id of
      "Trivial", 0 -> Just A.Trivial
      "Deref", 0 -> Just A.Deref
      "KnownSize", 0 -> Just A.KnownSize
      "NonTrivial", 0 -> Just A.NonTrivial
      _, _ -> Nothing

instance Codec A.ResultTerm where
  encode ctx = case _ of
    A.KnownNeutral -> encCtor0 ctx.enc "KnownNeutral"
    A.Unknown -> encCtor0 ctx.enc "Unknown"
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else case decCtorTag ctx.dec id, decCtorArity ctx.dec id of
      "KnownNeutral", 0 -> Just A.KnownNeutral
      "Unknown", 0 -> Just A.Unknown
      _, _ -> Nothing

analysisRecordFields :: Array String
analysisRecordFields = [ "args", "complexity", "deps", "externs", "result", "rewrite", "size", "usages" ]

instance Codec A.BackendAnalysis where
  encode ctx (A.BackendAnalysis rec) = do
    args <- encode ctx rec.args
    complexity <- encode ctx rec.complexity
    deps <- encode ctx rec.deps
    externs <- encBool ctx.enc rec.externs
    result <- encode ctx rec.result
    rewrite <- encBool ctx.enc rec.rewrite
    size <- encInt ctx.enc rec.size
    usages <- encode ctx rec.usages
    r <- encRecord ctx.enc analysisRecordFields [ args, complexity, deps, externs, result, rewrite, size, usages ]
    encCtor1 ctx.enc "BackendAnalysis" r
  decode ctx id =
    if decKind ctx.dec id == kindCtor && decCtorTag ctx.dec id == "BackendAnalysis" && decCtorArity ctx.dec id == 1 then
      A.BackendAnalysis <$> decode ctx (decCtorArg ctx.dec id 0)
    else Nothing

instance Codec S.ExternImpl where
  encode ctx = case _ of
    S.ExternExpr a b -> two ctx "ExternExpr" a b
    S.ExternDict a b c -> three ctx "ExternDict" a b c
    S.ExternCtor a b c d e -> five ctx "ExternCtor" a b c d e
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else
      let d = ctx.dec
      in case decCtorTag d id, decCtorArity d id of
        "ExternExpr", 2 -> S.ExternExpr <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
        "ExternDict", 3 -> S.ExternDict <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1) <*> decode ctx (decCtorArg d id 2)
        "ExternCtor", 5 -> S.ExternCtor <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1) <*> decode ctx (decCtorArg d id 2) <*> decode ctx (decCtorArg d id 3) <*> decode ctx (decCtorArg d id 4)
        _, _ -> Nothing

instance Codec S.EvalRef where
  encode ctx = case _ of
    S.EvalExtern a -> one ctx "EvalExtern" a
    S.EvalLocal a b -> two ctx "EvalLocal" a b
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else
      let d = ctx.dec
      in case decCtorTag d id, decCtorArity d id of
        "EvalExtern", 1 -> S.EvalExtern <$> decode ctx (decCtorArg d id 0)
        "EvalLocal", 2 -> S.EvalLocal <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
        _, _ -> Nothing

instance Codec S.InlineAccessor where
  encode ctx = case _ of
    S.InlineProp a -> one ctx "InlineProp" a
    S.InlineSpineProp a -> one ctx "InlineSpineProp" a
    S.InlineRef -> encCtor0 ctx.enc "InlineRef"
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else case decCtorTag ctx.dec id, decCtorArity ctx.dec id of
      "InlineProp", 1 -> S.InlineProp <$> decode ctx (decCtorArg ctx.dec id 0)
      "InlineSpineProp", 1 -> S.InlineSpineProp <$> decode ctx (decCtorArg ctx.dec id 0)
      "InlineRef", 0 -> Just S.InlineRef
      _, _ -> Nothing

instance Codec S.InlineDirective where
  encode ctx = case _ of
    S.InlineDefault -> encCtor0 ctx.enc "InlineDefault"
    S.InlineNever -> encCtor0 ctx.enc "InlineNever"
    S.InlineAlways -> encCtor0 ctx.enc "InlineAlways"
    S.InlineArity a -> one ctx "InlineArity" a
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else case decCtorTag ctx.dec id, decCtorArity ctx.dec id of
      "InlineDefault", 0 -> Just S.InlineDefault
      "InlineNever", 0 -> Just S.InlineNever
      "InlineAlways", 0 -> Just S.InlineAlways
      "InlineArity", 1 -> S.InlineArity <$> decode ctx (decCtorArg ctx.dec id 0)
      _, _ -> Nothing

instance Codec S.NeutralExpr where
  encode ctx (S.NeutralExpr value) = do
    encoded <- encodeBackendSyntax ctx value
    encCtor1 ctx.enc "NeutralExpr" encoded
  decode ctx id = Map.lookup id ctx.expressions

instance Codec GoType where
  encode ctx = case _ of
    TypeValue -> encCtor0 ctx.enc "TypeValue"
    TypeInt64 -> encCtor0 ctx.enc "TypeInt64"
    TypeFloat64 -> encCtor0 ctx.enc "TypeFloat64"
    TypeFloat32 -> encCtor0 ctx.enc "TypeFloat32"
    TypeString -> encCtor0 ctx.enc "TypeString"
    TypeBool -> encCtor0 ctx.enc "TypeBool"
    TypeUint32 -> encCtor0 ctx.enc "TypeUint32"
    TypeBytes -> encCtor0 ctx.enc "TypeBytes"
    TypeStructPointer a -> one ctx "TypeStructPointer" a
    TypeRecord a -> one ctx "TypeRecord" a
    TypeInterface a -> one ctx "TypeInterface" a
    TypeNamed a -> one ctx "TypeNamed" a
    TypePointer a -> one ctx "TypePointer" a
    TypeNativeArray a -> one ctx "TypeNativeArray" a
    TypeGenericParam a -> one ctx "TypeGenericParam" a
    TypeFunc a b -> two ctx "TypeFunc" a b
    TypeResults a -> one ctx "TypeResults" a
    TypeStructValue a b -> two ctx "TypeStructValue" a b
    TypeChurchSum a b -> two ctx "TypeChurchSum" a b
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else
      let d = ctx.dec
      in case decCtorTag d id, decCtorArity d id of
        "TypeValue", 0 -> Just TypeValue
        "TypeInt64", 0 -> Just TypeInt64
        "TypeFloat64", 0 -> Just TypeFloat64
        "TypeFloat32", 0 -> Just TypeFloat32
        "TypeString", 0 -> Just TypeString
        "TypeBool", 0 -> Just TypeBool
        "TypeUint32", 0 -> Just TypeUint32
        "TypeBytes", 0 -> Just TypeBytes
        "TypeStructPointer", 1 -> TypeStructPointer <$> decode ctx (decCtorArg d id 0)
        "TypeRecord", 1 -> TypeRecord <$> decode ctx (decCtorArg d id 0)
        "TypeInterface", 1 -> TypeInterface <$> decode ctx (decCtorArg d id 0)
        "TypeNamed", 1 -> TypeNamed <$> decode ctx (decCtorArg d id 0)
        "TypePointer", 1 -> TypePointer <$> decode ctx (decCtorArg d id 0)
        "TypeNativeArray", 1 -> TypeNativeArray <$> decode ctx (decCtorArg d id 0)
        "TypeGenericParam", 1 -> TypeGenericParam <$> decode ctx (decCtorArg d id 0)
        "TypeFunc", 2 -> TypeFunc <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
        "TypeResults", 1 -> TypeResults <$> decode ctx (decCtorArg d id 0)
        "TypeStructValue", 2 -> TypeStructValue <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
        "TypeChurchSum", 2 -> TypeChurchSum <$> decode ctx (decCtorArg d id 0) <*> decode ctx (decCtorArg d id 1)
        _, _ -> Nothing

instance Codec GoReference where
  encode ctx = case _ of
    LocalReference a -> one ctx "LocalReference" a
    SymbolReference a -> one ctx "SymbolReference" a
  decode ctx id =
    if decKind ctx.dec id /= kindCtor then Nothing
    else case decCtorTag ctx.dec id, decCtorArity ctx.dec id of
      "LocalReference", 1 -> LocalReference <$> decode ctx (decCtorArg ctx.dec id 0)
      "SymbolReference", 1 -> SymbolReference <$> decode ctx (decCtorArg ctx.dec id 0)
      _, _ -> Nothing
