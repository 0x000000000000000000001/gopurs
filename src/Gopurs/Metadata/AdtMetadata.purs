module Gopurs.Metadata.AdtMetadata
  ( PointerAdtMetadata
  , PointerAdtPaths
  , PointerAdtLeaf
  , EnumAdtMetadata
  , FlatSumCtor
  , FlatSumAdt
  , FlatSumAdts
  , buildPointerAdtMetadata
  , buildEnumAdtMetadata
  , buildFlatSumAdtMetadata
  , lookupFlatSumByCtor
  ) where

import Prelude

import Data.Array as Array
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Newtype (unwrap)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoType(..), constructorNames)
import PureScript.Backend.Optimizer.CoreFn (Ann, DataConstructor, DataDecl, ExprType(..), Module(..))
import PureScript.Backend.Optimizer.FfiSupport (hashString)

-- Keys are fully qualified PureScript type names. Arity comes from the
-- declaration, including synthetic class dictionaries.
type PointerAdtPaths = Map String
  { ctorName :: String
  , arity :: Int
  -- Concrete products observed at higher-order boundaries in this program.
  -- Source preparation populates the Tuple entry; other entries remain empty.
  , sharedPairs :: Array (Array ExprType)
  }

-- The leaf table is keyed by Data_<module>_<nullary constructor> runtime tags.
type PointerAdtLeaf = { nodeBaseStruct :: String, nodeCtor :: String }

type PointerAdtMetadata =
  { pointerAdtPaths :: PointerAdtPaths
  , pointerAdtNodes :: Set String
  , pointerAdtLeaves :: Map String PointerAdtLeaf
  }

type EnumAdtMetadata =
  { enumAdts :: Set String
  , enumCtors :: Set String
  }

type FlatSumCtor =
  { ctorName :: String
  , baseStructName :: String
  , structName :: String
  , modPrefix :: String
  , tagHash :: String
  , fieldSlots :: Array Int
  , fieldTypes :: Array GoType
  }

type FlatSumAdt =
  { adtPath :: String
  , slots :: Array GoType
  , ctors :: Array FlatSumCtor
  }

type FlatSumAdts = Map String FlatSumAdt

type PointerAdtInfo =
  { adtPath :: String
  , nodeCtor :: String
  , nodeBaseStruct :: String
  , leafBaseStruct :: Maybe String
  , arity :: Int
  }

type EnumAdtInfo =
  { adtPath :: String
  , constructorStructs :: Array String
  }

-- Inspect dataDecls after synthetic class declarations have been added.
buildPointerAdtMetadata :: Array (Module Ann) -> PointerAdtMetadata
buildPointerAdtMetadata modules =
  let
    declarations = Array.concatMap modulePointerAdts modules
  in
    { pointerAdtPaths: Map.fromFoldable (map (\info -> Tuple info.adtPath { ctorName: info.nodeCtor, arity: info.arity, sharedPairs: [] }) declarations)
    , pointerAdtNodes: Set.fromFoldable (map _.nodeBaseStruct declarations)
    , pointerAdtLeaves: Map.fromFoldable (Array.mapMaybe pointerLeafEntry declarations)
    }

modulePointerAdts :: Module Ann -> Array PointerAdtInfo
modulePointerAdts (Module mod) =
  Array.mapMaybe (pointerAdtInfo (unwrap mod.name)) mod.dataDecls

-- A pointer stores the payload constructor and nil can represent one nullary
-- alternative. Multiple nullary constructors need their distinct runtime tags.
pointerAdtInfo :: String -> DataDecl -> Maybe PointerAdtInfo
pointerAdtInfo moduleName declaration =
  case Array.filter (\constructor -> not (Array.null constructor.fields)) declaration.constructors of
    [ node ] | Array.length declaration.constructors <= 2 -> Just
      { adtPath: moduleName <> "." <> declaration.name
      , nodeCtor: node.name
      , nodeBaseStruct: constructorStructName moduleName node.name
      , leafBaseStruct: uniqueLeafStructName moduleName declaration.constructors
      , arity: Array.length declaration.vars
      }
    _ -> Nothing

uniqueLeafStructName :: String -> Array DataConstructor -> Maybe String
uniqueLeafStructName moduleName constructors =
  case Array.filter (\constructor -> Array.null constructor.fields) constructors of
    [ leaf ] | leaf.name /= "" -> Just (constructorStructName moduleName leaf.name)
    _ -> Nothing

pointerLeafEntry :: PointerAdtInfo -> Maybe (Tuple String PointerAdtLeaf)
pointerLeafEntry info =
  map (\name -> Tuple name { nodeBaseStruct: info.nodeBaseStruct, nodeCtor: info.nodeCtor }) info.leafBaseStruct

-- Inspect original ADTs. In particular, an empty class dictionary is not an enum.
buildEnumAdtMetadata :: Array (Module Ann) -> EnumAdtMetadata
buildEnumAdtMetadata modules =
  let
    declarations = Array.concatMap moduleEnumAdts modules
  in
    { enumAdts: Set.fromFoldable (map _.adtPath declarations)
    , enumCtors: Set.fromFoldable (Array.concatMap _.constructorStructs declarations)
    }

moduleEnumAdts :: Module Ann -> Array EnumAdtInfo
moduleEnumAdts (Module mod) =
  Array.mapMaybe (enumAdtInfo (unwrap mod.name)) mod.dataDecls

enumAdtInfo :: String -> DataDecl -> Maybe EnumAdtInfo
enumAdtInfo moduleName declaration =
  if not (Array.null declaration.constructors) && Array.all (\constructor -> Array.null constructor.fields) declaration.constructors then
    Just
      { adtPath: moduleName <> "." <> declaration.name
      , constructorStructs: map (\constructor -> constructorStructName moduleName constructor.name) declaration.constructors
      }
  else Nothing

constructorStructName :: String -> String -> String
constructorStructName moduleName constructorName =
  let
    packageName = String.replaceAll (Pattern ".") (Replacement "_") moduleName
  in
    (constructorNames packageName constructorName).baseStructName

-- Monomorphic closed multi-constructor ADTs whose fields are all primitive
-- scalars can be represented inline as tagged value structs (`TypeStructValue`)
-- with a trailing `uint32` constructor tag hash instead of heap-allocating and
-- boxing every constructor into `gopurs_runtime.Value`.
buildFlatSumAdtMetadata :: Array (Module Ann) -> FlatSumAdts
buildFlatSumAdtMetadata modules =
  Map.fromFoldable (Array.concatMap moduleFlatSumAdts modules)

lookupFlatSumByCtor :: FlatSumAdts -> String -> Maybe FlatSumAdt
lookupFlatSumByCtor flatSumAdts baseStructName =
  Array.find (\adt -> Array.any (\c -> c.baseStructName == baseStructName) adt.ctors)
    (Array.fromFoldable (Map.values flatSumAdts))

moduleFlatSumAdts :: Module Ann -> Array (Tuple String FlatSumAdt)
moduleFlatSumAdts (Module mod) =
  Array.mapMaybe (flatSumAdtInfo (unwrap mod.name)) mod.dataDecls

flatSumAdtInfo :: String -> DataDecl -> Maybe (Tuple String FlatSumAdt)
flatSumAdtInfo moduleName declaration =
  let
    ctorCount = Array.length declaration.constructors
    nonEmptyCtors = Array.filter (\c -> not (Array.null c.fields)) declaration.constructors
    isTwoCtorPointerAdt = ctorCount == 2 && Array.length nonEmptyCtors == 1
  in
    if not (Array.null declaration.vars)
      || ctorCount < 1
      || ctorCount > 16
      || Array.null nonEmptyCtors
      || isTwoCtorPointerAdt then
      Nothing
    else do
      typedCtors <- traverse (\c -> map (\fts -> { ctor: c, fieldTypes: fts }) (traverse scalarPrimitiveGoType c.fields)) declaration.constructors
      let
        countKind k fts = Array.length (Array.filter (_ == k) fts)
        maxKind k = Array.foldl (\acc c -> max acc (countKind k c.fieldTypes)) 0 typedCtors
        maxInt = maxKind TypeInt64
        maxFloat = maxKind TypeFloat64
        maxBool = maxKind TypeBool
        maxStr = maxKind TypeString
        totalSlots = maxInt + maxFloat + maxBool + maxStr
        fitsSlots =
          if ctorCount == 1 then totalSlots >= 2 && totalSlots <= 4 && maxStr <= 1
          else totalSlots <= 3 && maxStr <= 1
      if not fitsSlots then
        Nothing
      else
        let
          intOff = 0
          floatOff = maxInt
          boolOff = floatOff + maxFloat
          strOff = boolOff + maxBool
          slots = Array.replicate maxInt TypeInt64
            <> Array.replicate maxFloat TypeFloat64
            <> Array.replicate maxBool TypeBool
            <> Array.replicate maxStr TypeString
            <> [ TypeUint32 ]
          modPrefix = String.replaceAll (Pattern ".") (Replacement "_") moduleName
          assignSlots fts =
            ( Array.foldl
                ( \acc ft -> case ft of
                    TypeInt64 -> acc { out = Array.snoc acc.out (intOff + acc.i), i = acc.i + 1 }
                    TypeFloat64 -> acc { out = Array.snoc acc.out (floatOff + acc.f), f = acc.f + 1 }
                    TypeBool -> acc { out = Array.snoc acc.out (boolOff + acc.b), b = acc.b + 1 }
                    TypeString -> acc { out = Array.snoc acc.out (strOff + acc.s), s = acc.s + 1 }
                    _ -> acc
                )
                { out: [], i: 0, f: 0, b: 0, s: 0 }
                fts
            ).out
          ctors = map
            ( \{ ctor, fieldTypes } ->
                let
                  names = constructorNames modPrefix ctor.name
                in
                  { ctorName: ctor.name
                  , baseStructName: names.baseStructName
                  , structName: names.structName
                  , modPrefix
                  , tagHash: hashString names.baseStructName
                  , fieldSlots: assignSlots fieldTypes
                  , fieldTypes
                  }
            )
            typedCtors
          hashes = map _.tagHash ctors
          adtPath = moduleName <> "." <> declaration.name
        in
          if Array.length (Array.nub hashes) == Array.length ctors then
            Just (Tuple adtPath { adtPath, slots, ctors })
          else Nothing
  where
  scalarPrimitiveGoType = case _ of
    Int -> Just TypeInt64
    Number -> Just TypeFloat64
    Boolean -> Just TypeBool
    String -> Just TypeString
    Char -> Just TypeString
    _ -> Nothing
