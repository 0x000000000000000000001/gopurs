module Gopurs.Opt.Linear.STArrayLoops
  ( optimizeDecls
  , optimizeDeclsWith
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..))
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass
import Gopurs.Opt.Linear.STArrayLoops.AllInt32Hoist as AllInt32Hoist
import Gopurs.Opt.Linear.STArrayLoops.Common (bodyIsResizeFree)
import Gopurs.Opt.Linear.STArrayLoops.Hoist (bodyIsKindStable, rewriteExpr, unboxDeadLocalMaybe)
import Gopurs.Opt.Linear.STArrayLoops.Hoist.RecordAccum (optimizeLoopRecordUpdates)
import Gopurs.Ast.Walk (mapGoExprChildren)
import Gopurs.Opt.Linear.STArrayLoops.Int32Range (Int32ReturnMap, computeInt32ReturnFns, simplifyProvenInt32Muls)
import Gopurs.Opt.Linear.STArrayLoops.SliceParams as SliceParams
import Gopurs.Opt.Linear.STArrayLoops.SliceParams.Analysis (computeProvenInt32Params)

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls = optimizeDeclsWith
  { hasSTArray: true
  , hasLoopRecord: true
  , hasGuardedMul: true
  , hasBoxMaybeRaw: true
  , hasAllInt32: true
  }

type STArrayHints =
  { hasSTArray :: Boolean
  , hasLoopRecord :: Boolean
  , hasGuardedMul :: Boolean
  , hasBoxMaybeRaw :: Boolean
  , hasAllInt32 :: Boolean
  }

optimizeDeclsWith :: STArrayHints -> String -> Array GoDecl -> Array GoDecl
optimizeDeclsWith hints modNameStr decls0
  | not hints.hasSTArray && not hints.hasLoopRecord && not hints.hasGuardedMul && not hints.hasBoxMaybeRaw && not hints.hasAllInt32 =
      decls0
  | not hints.hasSTArray =
      let
        provenParams =
          if hints.hasGuardedMul then computeProvenInt32Params modNameStr decls0
          else Map.empty
        decls1 =
          if not hints.hasLoopRecord && not hints.hasGuardedMul && not hints.hasBoxMaybeRaw then decls0
          else map (optimizeDeclLight hints provenParams) decls0
      in
        if hints.hasAllInt32 then AllInt32Hoist.optimizeDecls modNameStr decls1
        else decls1
  | otherwise =
      let
        declsPre = map
          (\d -> case d of
            GoFunctionDecl fn ->
              let paramNames = Set.fromFoldable (map fst fn.params)
              in GoFunctionDecl (fn { body = TailReturnPass.optimizeWithParams paramNames fn.body })
            other -> other)
          decls0
        decls = SliceParams.optimizeDecls modNameStr declsPre
        provenParams = computeProvenInt32Params modNameStr decls
        int32RetFns = computeInt32ReturnFns modNameStr decls
        rf0 = computeResizeFreeFns modNameStr Set.empty decls
        ks0 = computeKindStableFns modNameStr false Set.empty decls
        ks640 = computeKindStableFns modNameStr true Set.empty decls
        decls1 = map (optimizeDecl int32RetFns provenParams rf0 ks0 ks640) decls
        promoting = Set.fromFoldable (Array.mapMaybe declHasEnsureInt64s decls1)
      in
        AllInt32Hoist.optimizeDecls modNameStr $
          if Set.isEmpty promoting then decls1
          else
            let
              rf1 = computeResizeFreeFns modNameStr promoting decls
              ks1 = computeKindStableFns modNameStr false promoting decls
              ks641 = computeKindStableFns modNameStr true promoting decls
            in map (optimizeDecl int32RetFns provenParams rf1 ks1 ks641) decls

rewriteLoopRecordOnly :: GoExpr -> GoExpr
rewriteLoopRecordOnly = go
  where
  go = case _ of
    GoFor label stmts -> GoFor label (map go (optimizeLoopRecordUpdates label stmts))
    other -> mapGoExprChildren go other

optimizeDeclLight :: STArrayHints -> Map String (Set String) -> GoDecl -> GoDecl
optimizeDeclLight hints provenParams = case _ of
  GoFunctionDecl fn ->
    let
      paramNames = Set.fromFoldable (map fst fn.params)
      body0 =
        if hints.hasGuardedMul || hints.hasLoopRecord then TailReturnPass.optimizeWithParams paramNames fn.body
        else fn.body
      body1 =
        if hints.hasGuardedMul then
          let
            nativeSlices = collectNativeSlices fn.params body0
            int32Slices = Set.fromFoldable $ Array.mapMaybe
              (\(Tuple k v) -> if v == "gopurs_runtime.STArrayInt32s" then Just k else Nothing)
              (Map.toUnfoldable nativeSlices :: Array (Tuple String String))
            myProvenParams = case Map.lookup fn.name.name provenParams of
              Just ps -> ps
              Nothing -> Set.empty
          in simplifyProvenInt32Muls paramNames myProvenParams int32Slices body0
        else body0
      body2 = if hints.hasLoopRecord then rewriteLoopRecordOnly body1 else body1
      body3 = if hints.hasBoxMaybeRaw then unboxDeadLocalMaybe body2 else body2
    in GoFunctionDecl (fn { body = body3 })
  GoCachedValue b ->
    let
      e1 = if hints.hasGuardedMul then simplifyProvenInt32Muls Set.empty Set.empty Set.empty b.expression else b.expression
      e2 = if hints.hasLoopRecord then rewriteLoopRecordOnly e1 else e1
    in GoCachedValue (b { expression = e2 })
  GoInitDecl sym e ->
    let
      e1 = if hints.hasGuardedMul then simplifyProvenInt32Muls Set.empty Set.empty Set.empty e else e
      e2 = if hints.hasLoopRecord then rewriteLoopRecordOnly e1 else e1
    in GoInitDecl sym e2
  other -> other

declHasEnsureInt64s :: GoDecl -> Maybe String
declHasEnsureInt64s = case _ of
  GoFunctionDecl fn | exprHasEnsureInt64s fn.body -> Just fn.name.name
  _ -> Nothing

exprHasEnsureInt64s :: GoExpr -> Boolean
exprHasEnsureInt64s = go
  where
  go = case _ of
    GoRaw { text } ->
      String.contains (Pattern "STArrayEnsureInt64s") text
        || String.contains (Pattern "STArrayEnsureInt32s") text
    GoBlock ss -> Array.any go ss
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoFor _ ss -> Array.any go ss
    GoForRange _ ss -> Array.any go ss
    GoFuncBlock _ ss _ -> Array.any go ss
    GoFuncLit _ ss ret _ -> Array.any go ss || go ret
    GoCall f as -> go f || Array.any go as
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    GoReturn e -> go e
    GoIIFE _ b e -> go b || go e
    GoLetRec bs e -> Array.any (\(Tuple _ v) -> go v) bs || go e
    _ -> false

computeResizeFreeFns :: String -> Set String -> Array GoDecl -> Set String
computeResizeFreeFns modNameStr excluded decls =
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
            Just fn -> bodyIsResizeFree current fn.body
            Nothing -> false)
          current
      in
        if Set.size next == Set.size current then next else fixpoint next
  in
    fixpoint (Set.difference (Set.fromFoldable (Map.keys fnMap)) excluded)

computeKindStableFns :: String -> Boolean -> Set String -> Array GoDecl -> Set String
computeKindStableFns modNameStr allowIntPoke excluded decls =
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
            Just fn -> bodyIsKindStable allowIntPoke current [ fn.body ]
            Nothing -> false)
          current
      in
        if Set.size next == Set.size current then next else fixpoint next
  in
    fixpoint (Set.difference (Set.fromFoldable (Map.keys fnMap)) excluded)

collectNativeSlices :: Array (Tuple String GoType) -> GoExpr -> Map String String
collectNativeSlices params body =
  let
    fromParams = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple p ty) -> case ty of
        TypeNativeArray (TypeInterface "byte") -> Just (Tuple p "gopurs_runtime.STArrayBytes")
        TypeNativeArray (TypeInterface "int32") -> Just (Tuple p "gopurs_runtime.STArrayInt32s")
        TypeNativeArray TypeInt64 -> Just (Tuple p "gopurs_runtime.STArrayInts")
        TypeNativeArray _ -> Just (Tuple p "native")
        _ -> Nothing)
      params
    go acc = case _ of
      GoAssign lhs (GoCall (GoSelector (GoVar "gopurs_runtime") m) _) ->
        if m == "MakeSliceByte" then Map.insert lhs "gopurs_runtime.STArrayBytes" acc
        else if m == "MakeSliceInt32" || m == "MakeRangeSliceInt32" then Map.insert lhs "gopurs_runtime.STArrayInt32s" acc
        else if m == "MakeSliceInt64" || m == "CloneSliceInt64" || m == "MakeRangeSliceInt64" then Map.insert lhs "gopurs_runtime.STArrayInts" acc
        else if m == "MakeSliceFloat64" || m == "CloneSliceFloat64" || m == "MakeSliceBool" || m == "CloneSliceBool" then Map.insert lhs "native" acc
        else acc
      GoAssign lhs (GoVar src) -> case Map.lookup src acc of
        Just k -> Map.insert lhs k acc
        Nothing -> acc
      GoBlock ss -> foldl go acc ss
      GoIfElse _ y n -> foldl go (foldl go acc y) n
      GoFor _ ss -> foldl go acc ss
      GoForRange _ ss -> foldl go acc ss
      GoFuncBlock _ ss _ -> foldl go acc ss
      GoFuncLit _ ss _ _ -> foldl go acc ss
      _ -> acc
  in go fromParams body

optimizeDecl :: Int32ReturnMap -> Map String (Set String) -> Set String -> Set String -> Set String -> GoDecl -> GoDecl
optimizeDecl int32RetFns provenParams rfFns ksFns ks64Fns = case _ of
  GoFunctionDecl fn ->
    let
      paramNames = Set.fromFoldable (map fst fn.params)
      nativeSlices = collectNativeSlices fn.params fn.body
      int32Slices = Set.fromFoldable $ Array.mapMaybe
        (\(Tuple k v) -> if v == "gopurs_runtime.STArrayInt32s" then Just k else Nothing)
        (Map.toUnfoldable nativeSlices :: Array (Tuple String String))
      myProvenParams = case Map.lookup fn.name.name provenParams of
        Just ps -> ps
        Nothing -> Set.empty
      body0 = TailReturnPass.optimizeWithParams paramNames fn.body
      body1 = simplifyProvenInt32Muls paramNames myProvenParams int32Slices body0
      body2 = rewriteExpr int32RetFns rfFns ksFns ks64Fns nativeSlices body1
    in GoFunctionDecl (fn { body = unboxDeadLocalMaybe body2 })
  GoCachedValue b ->
    GoCachedValue (b { expression = rewriteExpr int32RetFns rfFns ksFns ks64Fns Map.empty (simplifyProvenInt32Muls Set.empty Set.empty Set.empty b.expression) })
  GoInitDecl sym e ->
    GoInitDecl sym (rewriteExpr int32RetFns rfFns ksFns ks64Fns Map.empty (simplifyProvenInt32Muls Set.empty Set.empty Set.empty e))
  other -> other
