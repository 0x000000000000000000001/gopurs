module Gopurs.Opt.Linear.STArrayLoops
  ( optimizeDecls
  ) where

import Prelude
import Data.Array as Array
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.Tuple (Tuple(..), fst)
import Gopurs.Ast.GoAst (GoDecl(..))
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass
import Gopurs.Opt.Linear.STArrayLoops.Common (bodyIsResizeFree)
import Gopurs.Opt.Linear.STArrayLoops.Hoist (bodyIsKindStable, rewriteExpr, unboxDeadLocalMaybe)
import Gopurs.Opt.Linear.STArrayLoops.Int32Range (simplifyProvenInt32Muls)

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls =
  let
    resizeFreeFns = computeResizeFreeFns modNameStr decls
    kindStableFns = computeKindStableFns modNameStr decls
  in map (optimizeDecl resizeFreeFns kindStableFns) decls
computeResizeFreeFns :: String -> Array GoDecl -> Set String
computeResizeFreeFns modNameStr decls =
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
    fixpoint (Set.fromFoldable (Map.keys fnMap))
computeKindStableFns :: String -> Array GoDecl -> Set String
computeKindStableFns modNameStr decls =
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
            Just fn -> bodyIsKindStable current [ fn.body ]
            Nothing -> false)
          current
      in
        if Set.size next == Set.size current then next else fixpoint next
  in
    fixpoint (Set.fromFoldable (Map.keys fnMap))
optimizeDecl :: Set String -> Set String -> GoDecl -> GoDecl
optimizeDecl rfFns ksFns = case _ of
  GoFunctionDecl fn ->
    let
      paramNames = Set.fromFoldable (map fst fn.params)
      body0 = TailReturnPass.optimizeWithParams paramNames fn.body
      body1 = simplifyProvenInt32Muls paramNames body0
      body2 = rewriteExpr rfFns ksFns body1
    in GoFunctionDecl (fn { body = unboxDeadLocalMaybe body2 })
  GoCachedValue b ->
    GoCachedValue (b { expression = rewriteExpr rfFns ksFns (simplifyProvenInt32Muls Set.empty b.expression) })
  GoInitDecl sym e ->
    GoInitDecl sym (rewriteExpr rfFns ksFns (simplifyProvenInt32Muls Set.empty e))
  other -> other
