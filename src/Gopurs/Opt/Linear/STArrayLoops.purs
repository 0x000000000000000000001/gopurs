module Gopurs.Opt.Linear.STArrayLoops
  ( optimizeDecls
  ) where

import Prelude
import Data.Array as Array
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..))
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass
import Gopurs.Opt.Linear.STArrayLoops.Common (bodyIsResizeFree)
import Gopurs.Opt.Linear.STArrayLoops.Hoist (bodyIsKindStable, rewriteExpr, unboxDeadLocalMaybe)
import Gopurs.Opt.Linear.STArrayLoops.Int32Range (simplifyProvenInt32Muls)

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls =
  let
    rf0 = computeResizeFreeFns modNameStr Set.empty decls
    ks0 = computeKindStableFns modNameStr false Set.empty decls
    ks640 = computeKindStableFns modNameStr true Set.empty decls
    decls1 = map (optimizeDecl rf0 ks0 ks640) decls
    promoting = Set.fromFoldable (Array.mapMaybe declHasEnsureInt64s decls1)
  in
    if Set.isEmpty promoting then decls1
    else
      let
        rf1 = computeResizeFreeFns modNameStr promoting decls
        ks1 = computeKindStableFns modNameStr false promoting decls
        ks641 = computeKindStableFns modNameStr true promoting decls
      in map (optimizeDecl rf1 ks1 ks641) decls

declHasEnsureInt64s :: GoDecl -> Maybe String
declHasEnsureInt64s = case _ of
  GoFunctionDecl fn | exprHasEnsureInt64s fn.body -> Just fn.name.name
  _ -> Nothing

exprHasEnsureInt64s :: GoExpr -> Boolean
exprHasEnsureInt64s = go
  where
  go = case _ of
    GoRaw { text } -> String.contains (Pattern "STArrayEnsureInt64s") text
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

optimizeDecl :: Set String -> Set String -> Set String -> GoDecl -> GoDecl
optimizeDecl rfFns ksFns ks64Fns = case _ of
  GoFunctionDecl fn ->
    let
      paramNames = Set.fromFoldable (map fst fn.params)
      body0 = TailReturnPass.optimizeWithParams paramNames fn.body
      body1 = simplifyProvenInt32Muls paramNames body0
      body2 = rewriteExpr rfFns ksFns ks64Fns body1
    in GoFunctionDecl (fn { body = unboxDeadLocalMaybe body2 })
  GoCachedValue b ->
    GoCachedValue (b { expression = rewriteExpr rfFns ksFns ks64Fns (simplifyProvenInt32Muls Set.empty b.expression) })
  GoInitDecl sym e ->
    GoInitDecl sym (rewriteExpr rfFns ksFns ks64Fns (simplifyProvenInt32Muls Set.empty e))
  other -> other
