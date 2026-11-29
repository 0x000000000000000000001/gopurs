module Gopurs.SlabLoops
  ( optimize
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..))
import Gopurs.GoAst (GoExpr(..), GoType, rawGo, structTypeName)

-- General geometric slab allocation for pointer ADT constructors allocated inside
-- TCO `GoFor` loops (e.g. Cons cells, Tree nodes, AST builders).
-- Amortizes Go `runtime.newobject` calls by up to 1024x and lays out nodes
-- contiguously for linear cache-line traversal while preserving identical
-- `*Constructor_...` pointer identity, Rc=1, and GC semantics.

type SlabState =
  { slabs :: Map String Int
  , decls :: Array GoExpr
  , nextPtr :: Int
  }

optimize :: GoExpr -> GoExpr
optimize = case _ of
  GoFor label stmts -> optimizeFor label stmts
  GoBlock stmts -> GoBlock (map optimize stmts)
  other -> other

optimizeFor :: String -> Array GoExpr -> GoExpr
optimizeFor label stmts =
  let
    initial = { slabs: Map.empty, decls: [], nextPtr: 0 }
    res = rewriteStmts initial stmts
  in
    if Array.null res.state.decls then
      GoFor label stmts
    else
      GoBlock (res.state.decls <> [ GoFor label res.stmts ])

rewriteStmts :: SlabState -> Array GoExpr -> { state :: SlabState, stmts :: Array GoExpr }
rewriteStmts state stmts =
  foldl
    (\acc stmt ->
      let r = rewriteStmt acc.state stmt
      in { state: r.state, stmts: acc.stmts <> r.stmts }
    )
    { state, stmts: [] }
    stmts

rewriteStmt :: SlabState -> GoExpr -> { state :: SlabState, stmts :: Array GoExpr }
rewriteStmt state = case _ of
  GoMutate target (GoConstructor _ structName typeArgs args)
    | not (Array.null args) && not (Array.any containsConstructor args) ->
        emitSlabAlloc state structName.name typeArgs args (\ptr -> GoMutate target (GoVar ptr))
  GoAssign target (GoConstructor _ structName typeArgs args)
    | not (Array.null args) && not (Array.any containsConstructor args) ->
        emitSlabAlloc state structName.name typeArgs args (\ptr -> GoAssign target (GoVar ptr))
  GoBlock inner ->
    let r = rewriteStmts state inner
    in { state: r.state, stmts: [ GoBlock r.stmts ] }
  GoIfElse cond yes no ->
    let
      ry = rewriteStmts state yes
      rn = rewriteStmts ry.state no
    in
      { state: rn.state, stmts: [ GoIfElse cond ry.stmts rn.stmts ] }
  other ->
    { state, stmts: [ other ] }

emitSlabAlloc :: SlabState -> String -> Array GoType -> Array GoExpr -> (String -> GoExpr) -> { state :: SlabState, stmts :: Array GoExpr }
emitSlabAlloc state structName typeArgs args finish =
  let
    typeStr = structTypeName structName typeArgs
    Tuple slabIdx state1 = case Map.lookup typeStr state.slabs of
      Just idx -> Tuple idx state
      Nothing ->
        let
          idx = Map.size state.slabs
          slabVar = "__slab_" <> show idx
          idxVar = "__slab_idx_" <> show idx
          capVar = "__slab_cap_" <> show idx
          decls =
            [ rawGo ("var " <> slabVar <> " []" <> typeStr)
            , rawGo ("var " <> idxVar <> " int")
            , rawGo (capVar <> " := 16")
            ]
        in
          Tuple idx (state { slabs = Map.insert typeStr idx state.slabs, decls = state.decls <> decls })
    slabVar = "__slab_" <> show slabIdx
    idxVar = "__slab_idx_" <> show slabIdx
    capVar = "__slab_cap_" <> show slabIdx
    ptrVar = "__slab_ptr_" <> show state1.nextPtr
    state2 = state1 { nextPtr = state1.nextPtr + 1 }
    growStmt = GoIfElse
      (GoBinOp "==" (GoVar idxVar) (GoCall (GoVar "len") [ GoVar slabVar ]))
      [ rawGo (slabVar <> " = make([]" <> typeStr <> ", " <> capVar <> ")")
      , rawGo (idxVar <> " = 0")
      , rawGo ("if " <> capVar <> " < 4096 { " <> capVar <> " <<= 1 }")
      ]
      []
    fieldSets = Array.mapWithIndex (\i arg -> GoMutate (ptrVar <> ".V" <> show i) arg) args
    stmts =
      [ growStmt
      , rawGo (ptrVar <> " := &" <> slabVar <> "[" <> idxVar <> "]")
      , rawGo (idxVar <> "++")
      , rawGo (ptrVar <> ".Rc = 1")
      ]
      <> fieldSets
      <> [ finish ptrVar ]
  in
    { state: state2, stmts }

containsConstructor :: GoExpr -> Boolean
containsConstructor = case _ of
  GoConstructor _ _ _ _ -> true
  GoCall f args -> containsConstructor f || Array.any containsConstructor args
  GoSelector e _ -> containsConstructor e
  GoBlock stmts -> Array.any containsConstructor stmts
  GoReturn e -> containsConstructor e
  GoAssign _ e -> containsConstructor e
  GoMutate _ e -> containsConstructor e
  GoBinOp _ l r -> containsConstructor l || containsConstructor r
  GoPrefixOp _ e -> containsConstructor e
  GoIndex e i -> containsConstructor e || containsConstructor i
  GoTypeAssertion e _ -> containsConstructor e
  GoBoxStructPointer _ e -> containsConstructor e
  GoBoxIntArray e -> containsConstructor e
  GoUnboxIntArray e -> containsConstructor e
  GoFreshFilterArray e -> containsConstructor e
  GoIfElse c y n -> containsConstructor c || Array.any containsConstructor y || Array.any containsConstructor n
  GoBranch bs d -> Array.any (\(Tuple c v) -> containsConstructor c || containsConstructor v) bs || containsConstructor d
  GoStructValue _ _ args -> Array.any containsConstructor args
  GoConstructorAccess e _ _ _ _ -> containsConstructor e
  GoConstructorDict _ args -> Array.any containsConstructor args
  _ -> false
