module Gopurs.Opt.Loops.LetRecProductUnbox.Types
  ( ProductShape(..)
  , countLeaves
  , extractDeclaredLeafTypes
  , extractParamTypes
  , extractReturnType
  , hasProductCtor
  , hasUnknownType
  , inferSiteParamType
  , isAlreadyConcreteClosedRecord
  , isClosedConcreteType
  , isUnknownType
  , losesTypedProductField
  , unwrapForAllType
  ) where

import Prelude

import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (all, any, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Tuple (Tuple(..), snd)
import Gopurs.Opt.Calls.RecursiveEtaExpand.Common (collectApp)
import Gopurs.Opt.IrSyntax (annotation, strip)
import PureScript.Backend.Optimizer.CoreFn (ConstructorType, ExprType(..), Ident, ProperName, Qualified)
import PureScript.Backend.Optimizer.CoreFn as CF
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..), Level, Pair(..))

data ProductShape
  = LeafSlot
  | ProductCtor (Qualified Ident) ConstructorType ProperName Ident (Array (Tuple String ProductShape))
  | ProductRecord (Array (Tuple String ProductShape))

derive instance eqProductShape :: Eq ProductShape

countLeaves :: ProductShape -> Int
countLeaves = case _ of
  LeafSlot -> 1
  ProductCtor _ _ _ _ fields -> foldl (\acc (Tuple _ s) -> acc + countLeaves s) 0 fields
  ProductRecord fields -> foldl (\acc (Tuple _ s) -> acc + countLeaves s) 0 fields

hasProductCtor :: ProductShape -> Boolean
hasProductCtor = case _ of
  LeafSlot -> false
  ProductCtor _ _ _ _ _ -> true
  ProductRecord fields -> any (hasProductCtor <<< snd) fields

unwrapForAllType :: ExprType -> ExprType
unwrapForAllType = case _ of
  ForAll _ inner -> unwrapForAllType inner
  other -> other

isUnknownType :: ExprType -> Boolean
isUnknownType = case _ of
  Any -> true
  TypeVar _ -> true
  _ -> false

hasUnknownType :: ExprType -> Boolean
hasUnknownType = case _ of
  Any -> true
  TypeVar _ -> true
  Array inner -> hasUnknownType inner
  Record (Row fields Nothing) -> any (hasUnknownType <<< snd) fields
  Record _ -> true
  ADT _ _ args -> any hasUnknownType args
  CF.TypeApp f args -> hasUnknownType f || any hasUnknownType args
  Func args ret -> any hasUnknownType args || hasUnknownType ret
  ForAll _ _ -> true
  _ -> false

isClosedConcreteType :: ExprType -> Boolean
isClosedConcreteType = case _ of
  Int -> true
  Number -> true
  Boolean -> true
  String -> true
  Char -> true
  Array inner -> isClosedConcreteType inner
  Record (Row fields Nothing) -> all (isClosedConcreteType <<< snd) fields
  ADT _ _ args -> all isClosedConcreteType args
  CF.TypeApp f args -> isClosedConcreteType f && all isClosedConcreteType args
  _ -> false

isAlreadyConcreteClosedRecord :: ExprType -> Boolean
isAlreadyConcreteClosedRecord ty = case unwrapForAllType ty of
  Record (Row fields Nothing) -> not (Array.null fields) && all (not <<< isUnknownType <<< snd) fields
  _ -> false

extractDeclaredLeafTypes :: ExprType -> ProductShape -> Array (Maybe ExprType)
extractDeclaredLeafTypes = go
  where
  go ty shape = case shape of
    LeafSlot ->
      let t = unwrapForAllType ty
      in if isUnknownType t then [ Nothing ] else [ Just t ]
    ProductRecord fieldShapes -> case unwrapForAllType ty of
      Record (Row rowFields Nothing) ->
        let fieldMap = Map.fromFoldable rowFields
        in Array.concatMap (\(Tuple k sub) -> go (fromMaybe Any (Map.lookup k fieldMap)) sub) fieldShapes
      _ -> Array.replicate (countLeaves shape) Nothing
    ProductCtor _ _ _ _ fieldShapes -> case unwrapForAllType ty of
      ADT "Data.Tuple.Tuple" _ [ t0, t1 ] -> case fieldShapes of
        [ Tuple _ s0, Tuple _ s1 ] -> go t0 s0 <> go t1 s1
        _ -> Array.replicate (countLeaves shape) Nothing
      CF.TypeApp (CF.TypeApp (ADT "Data.Tuple.Tuple" _ []) [ t0 ]) [ t1 ] -> case fieldShapes of
        [ Tuple _ s0, Tuple _ s1 ] -> go t0 s0 <> go t1 s1
        _ -> Array.replicate (countLeaves shape) Nothing
      _ -> Array.replicate (countLeaves shape) Nothing

-- | Refuse unboxing when flattening a typed `ProductCtor` (such as a specialized
-- | `CatQueue a` or custom product ADT whose constructor field types are not
-- | declared in `extractDeclaredLeafTypes`) would downgrade any field to an
-- | unknown type (`Any` or `TypeVar`), which forces O(N) deep `Rebox_*` copies
-- | per loop iteration in Go codegen.
losesTypedProductField :: ExprType -> ProductShape -> Array ExprType -> Boolean
losesTypedProductField rootTy rootShape leafTypes = snd (go 0 rootTy rootShape)
  where
  go off ty shape = case shape of
    LeafSlot ->
      let
        t = unwrapForAllType ty
        leaf = fromMaybe Any (Array.index leafTypes off)
      in
        Tuple (off + 1) (not (isUnknownType t) && isUnknownType leaf)
    ProductRecord fieldShapes -> case unwrapForAllType ty of
      Record (Row rowFields Nothing) ->
        let fieldMap = Map.fromFoldable rowFields
        in foldl
          (\(Tuple o lost) (Tuple k sub) ->
            let Tuple o' lostSub = go o (fromMaybe Any (Map.lookup k fieldMap)) sub
            in Tuple o' (lost || lostSub))
          (Tuple off false)
          fieldShapes
      _ -> Tuple (off + countLeaves shape) false
    ProductCtor _ _ _ _ fieldShapes -> case unwrapForAllType ty of
      ADT "Data.Tuple.Tuple" _ [ t0, t1 ] -> case fieldShapes of
        [ Tuple _ s0, Tuple _ s1 ] ->
          let
            Tuple o1 l0 = go off t0 s0
            Tuple o2 l1 = go o1 t1 s1
          in
            Tuple o2 (l0 || l1)
        _ -> checkOpaqueProduct off shape
      CF.TypeApp (CF.TypeApp (ADT "Data.Tuple.Tuple" _ []) [ t0 ]) [ t1 ] -> case fieldShapes of
        [ Tuple _ s0, Tuple _ s1 ] ->
          let
            Tuple o1 l0 = go off t0 s0
            Tuple o2 l1 = go o1 t1 s1
          in
            Tuple o2 (l0 || l1)
        _ -> checkOpaqueProduct off shape
      t | isUnknownType t ->
        Tuple (off + countLeaves shape) false
      _ ->
        checkOpaqueProduct off shape

  checkOpaqueProduct off shape =
    let
      n = countLeaves shape
      slice = Array.slice off (off + n) leafTypes
    in
      Tuple (off + n) (any hasUnknownType slice)

-- | Fallback parameter type inference from call-site `Typed` annotations when
-- | the enclosing `LetRec` lambda lost its `Typed` wrapper.
inferSiteParamType :: Level -> Int -> Int -> Level -> NeutralExpr -> NeutralExpr -> Maybe ExprType
inferSiteParamType recLvl arity paramIdx paramLvl body scope =
  let
    tys = collect Nothing Map.empty scope <> collect (Just paramLvl) Map.empty body
  in
    case Array.uncons tys of
      Just { head, tail } | all (_ == head) tail -> Just head
      _ -> Nothing
  where
  isRecLocal expr = case strip expr of
    Local _ l -> l == recLvl
    _ -> false

  collect mbSelf exprs expr = case collectApp expr of
    Just { head, args } | isRecLocal head && Array.length args == arity ->
      let
        here = case Array.index args paramIdx of
          Just arg -> argTypes mbSelf exprs arg
          Nothing -> []
      in
        here <> Array.concatMap (collect mbSelf exprs) args
    _ -> case strip expr of
      Let _ l rhs inner ->
        collect mbSelf exprs rhs <> collect mbSelf (Map.insert l rhs exprs) inner
      syn -> Array.concatMap (collect mbSelf exprs) (Array.fromFoldable syn)

  argTypes mbSelf exprs arg = case arg of
    NeutralExpr (Typed ty inner) ->
      let t = unwrapForAllType ty
      in if hasUnknownType t then argTypes mbSelf exprs inner else [ t ]
    _ -> case strip arg of
      Local _ l
        | mbSelf == Just l -> []
        | Just rhs <- Map.lookup l exprs -> argTypes mbSelf (Map.delete l exprs) rhs
        | otherwise -> []
      Let _ l rhs inner -> argTypes mbSelf (Map.insert l rhs exprs) inner
      Branch cases fb ->
        Array.concatMap (argTypes mbSelf exprs) (Array.snoc (map (\(Pair _ b) -> b) (NEA.toArray cases)) fb)
      _ -> []

extractParamTypes :: Int -> NeutralExpr -> Array (Tuple (Maybe Ident) Level) -> NeutralExpr -> NeutralExpr -> Array ExprType
extractParamTypes arity rhs _params _body _scope =
  case annotation rhs of
    Just ty -> peelFunc arity ty
    Nothing -> Array.replicate arity Any
  where
  peelFunc n ty
    | n <= 0 = []
    | otherwise = case ty of
        ForAll _ inner -> peelFunc n inner
        Func args ret ->
          if Array.length args >= n then Array.take n args
          else args <> peelFunc (n - Array.length args) ret
        _ -> Array.replicate n Any

extractReturnType :: Int -> NeutralExpr -> ExprType
extractReturnType arity rhs = case annotation rhs of
  Just ty -> peelRet arity ty
  Nothing -> Any
  where
  peelRet n ty
    | n <= 0 = ty
    | otherwise = case ty of
        ForAll _ inner -> peelRet n inner
        Func args ret ->
          if Array.length args >= n then
            let rem = Array.drop n args
            in if Array.null rem then ret else Func rem ret
          else peelRet (n - Array.length args) ret
        _ -> Any
