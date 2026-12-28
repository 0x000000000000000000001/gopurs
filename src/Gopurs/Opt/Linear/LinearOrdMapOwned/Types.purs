module Gopurs.Opt.Linear.LinearOrdMapOwned.Types
  ( AnalysisCtx
  , FnInfo
  , LinAtom(..)
  , LinState
  , LoopCheckCfg
  , Slot(..)
  , SlotKey
  , appendAtomPath
  , atomOverlaps
  , atomOverlapsAny
  , atomPath
  , atomVar
  , bindLive
  , calleeName
  , candidateSlotsForType
  , clearVar
  , derefBareResV0
  , isPrefixOf
  , isVarTracked
  , joinStates
  , killLive
  , noRawResV0Use
  , pathsOverlap
  , refName
  , safeReadAfterWrite
  , selectorChain
  , slotAtom
  , slotDottedPath
  , trackedVars
  , typeHasSlot
  , varHasBare
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..))
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Ast.Walk (allGoExprChildren, containsIdent, mapGoExprChildren, normField)

data Slot
  = BareSlot
  | FieldPath (Array String)
derive instance eqSlot :: Eq Slot
derive instance ordSlot :: Ord Slot

data LinAtom
  = LinVar String
  | LinFieldPath String (Array String)

derive instance eqLinAtom :: Eq LinAtom
derive instance ordLinAtom :: Ord LinAtom

type SlotKey =
  { fnName :: String
  , paramIdx :: Int
  , slot :: Slot
  }

type FnInfo =
  { params :: Array (Tuple String GoType)
  , result :: GoType
  , body :: GoExpr
  }

type LinState =
  { live :: Set LinAtom
  , dead :: Set LinAtom
  , mutated :: Boolean
  , terminated :: Boolean
  }

type LoopCheckCfg =
  { label :: String
  , loopVar :: String
  , slot :: Slot
  , doneLabel :: Maybe String
  , resVar :: Maybe String
  , returnsSlot :: Boolean
  }

type AnalysisCtx =
  { allowed :: Set SlotKey
  , readOnlySlots :: Set SlotKey
  , mutatesMap :: Map SlotKey Boolean
  , slot :: Slot
  , loopCfg :: Maybe LoopCheckCfg
  }

slotAtom :: String -> Slot -> LinAtom
slotAtom varName = case _ of
  BareSlot -> LinVar varName
  FieldPath path ->
    if Array.null path then LinVar varName
    else LinFieldPath varName path

atomVar :: LinAtom -> String
atomVar = case _ of
  LinVar v -> v
  LinFieldPath v _ -> v

atomPath :: LinAtom -> Array String
atomPath = case _ of
  LinVar _ -> []
  LinFieldPath _ p -> p

appendAtomPath :: LinAtom -> Array String -> LinAtom
appendAtomPath atom extra =
  let combined = atomPath atom <> extra
  in
    if Array.null combined then LinVar (atomVar atom)
    else LinFieldPath (atomVar atom) combined

isPrefixOf :: Array String -> Array String -> Boolean
isPrefixOf p full =
  Array.length p <= Array.length full
    && Array.take (Array.length p) full == p

pathsOverlap :: Array String -> Array String -> Boolean
pathsOverlap a b = isPrefixOf a b || isPrefixOf b a

atomOverlaps :: LinAtom -> LinAtom -> Boolean
atomOverlaps a b =
  atomVar a == atomVar b && pathsOverlap (atomPath a) (atomPath b)

atomOverlapsAny :: LinAtom -> Set LinAtom -> Boolean
atomOverlapsAny a = Array.any (atomOverlaps a) <<< Array.fromFoldable

calleeName :: GoExpr -> Maybe String
calleeName = case _ of
  GoRef ref -> Just (refName ref)
  GoVar name -> Just name
  _ -> Nothing

selectorChain :: GoExpr -> Array String -> GoExpr
selectorChain base = foldl GoSelector base

slotDottedPath :: String -> Array String -> String
slotDottedPath varName path =
  if Array.null path then varName
  else varName <> "." <> String.joinWith "." path

trackedVars :: LinState -> Set String
trackedVars st =
  Set.union (Set.map atomVar st.live) (Set.map atomVar st.dead)

varHasBare :: String -> Set LinAtom -> Boolean
varHasBare v s = Set.member (LinVar v) s

isVarTracked :: String -> LinState -> Boolean
isVarTracked v st =
  Set.member v (trackedVars st)

killLive :: Boolean -> LinState -> LinState
killLive didMutate st =
  st
    { live = Set.empty
    , dead = Set.union st.dead st.live
    , mutated = st.mutated || didMutate
    }

clearVar :: String -> LinState -> LinState
clearVar v st =
  let keep a = atomVar a /= v
  in st { live = Set.filter keep st.live, dead = Set.filter keep st.dead }

bindLive :: LinAtom -> LinState -> LinState
bindLive a st =
  let
    v = atomVar a
    st' = clearVar v st
  in st' { live = Set.insert a st'.live }

joinStates :: Array LinState -> Maybe LinState
joinStates states =
  let
    active = Array.filter (not <<< _.terminated) states
    anyMut = Array.any _.mutated states
  in
    case Array.uncons active of
      Nothing ->
        Just { live: Set.empty, dead: Set.empty, mutated: anyMut, terminated: true }
      Just { head, tail } ->
        let
          liveInter = foldl (\acc s -> Set.intersection acc s.live) head.live tail
          deadUnion = foldl (\acc s -> Set.union acc s.dead) head.dead tail
          -- Any atom live in one branch and dead/missing in another becomes conservatively dead.
          liveUnion = foldl (\acc s -> Set.union acc s.live) head.live tail
          droppedLive = Set.difference liveUnion liveInter
        in
          Just
            { live: liveInter
            , dead: Set.difference (Set.union deadUnion droppedLive) liveInter
            , mutated: anyMut
            , terminated: false
            }

refName :: GoReference -> String
refName = case _ of
  LocalReference s -> s
  SymbolReference sym -> sym.name

candidateSlotsForType :: GoType -> Array Slot
candidateSlotsForType ty = case ty of
  TypeValue -> [ BareSlot ]
  TypeRecord _ -> collectRecordPaths 4 [] ty
  _ -> []
  where
  collectRecordPaths :: Int -> Array String -> GoType -> Array Slot
  collectRecordPaths maxDepth prefix = case _ of
    TypeRecord fields | maxDepth > 0 ->
      Array.concatMap
        (\(Tuple fName fTy) ->
          let p = Array.snoc prefix (normField fName)
          in case fTy of
            TypeValue -> [ FieldPath p ]
            TypeRecord _ -> collectRecordPaths (maxDepth - 1) p fTy
            _ -> [])
        fields
    _ -> []

typeHasSlot :: Slot -> GoType -> Boolean
typeHasSlot slot ty = case slot of
  BareSlot -> ty == TypeValue
  FieldPath path -> not (Array.null path) && walkPath path ty
  where
  walkPath path cur = case Array.uncons path of
    Nothing -> cur == TypeValue
    Just { head, tail } -> case cur of
      TypeRecord fields ->
        Array.any (\(Tuple k ft) -> normField k == head && walkPath tail ft) fields
      _ -> false

isResV0Sel :: String -> GoExpr -> Boolean
isResV0Sel resVar = case _ of
  GoStructAccess (GoVar v) "V0" | v == resVar -> true
  GoSelector (GoVar v) "V0" | v == resVar -> true
  GoRecordFieldAccess (GoVar v) "V0" | v == resVar -> true
  _ -> false

-- | Fail-closed check: no raw Go snippet mentions `resVar` (except blank discard `_ = resVar`).
noRawResV0Use :: String -> Array GoExpr -> Boolean
noRawResV0Use resVar = Array.all check
  where
  check = case _ of
    GoRaw { text } ->
      let t = String.trim text
      in t == ("_ = " <> resVar) || not (containsIdent resVar t)
    GoForRange hdr ss -> not (containsIdent resVar hdr) && Array.all check ss
    GoMutate lhs e -> not (containsIdent resVar lhs) && check e
    other -> allGoExprChildren check other

-- | Verify that `expr` does not read any field of `resVar.V0` that was already
-- | mutated in place (`wt.all` = whole slot overwritten; `wt.fields` = mutated fields).
safeReadAfterWrite :: { all :: Boolean, fields :: Set String } -> String -> GoExpr -> Boolean
safeReadAfterWrite wt resVar = check
  where
  checkField f = not wt.all && not (Set.member (normField f) wt.fields)
  check = case _ of
    GoRecordFieldAccess base f | isResV0Sel resVar base -> checkField f
    GoRecordAccess base f | isResV0Sel resVar base -> checkField f
    GoStructAccess base f | isResV0Sel resVar base -> checkField f
    GoSelector base f | isResV0Sel resVar base -> checkField f
    GoStructAccess (GoVar v) f | v == resVar && (f == "V1" || f == "V2") -> true
    GoSelector (GoVar v) f | v == resVar && (f == "V1" || f == "V2") -> true
    GoVar v -> v /= resVar
    GoMutate "_" (GoVar v) | v == resVar -> true
    GoRaw { text } ->
      let t = String.trim text
      in t == ("_ = " <> resVar) || not (containsIdent resVar t)
    GoForRange hdr ss -> not (containsIdent resVar hdr) && Array.all check ss
    GoFuncBlock ps ss _ ->
      if Array.any (\(Tuple p _) -> p == resVar) ps then true else Array.all check ss
    GoFuncLit ps ss e _ ->
      if Array.any (\(Tuple p _) -> p == resVar) ps then true else Array.all check ss && check e
    GoAssign lhs e -> lhs /= resVar && check e
    GoMutate lhs e -> not (containsIdent resVar lhs) && check e
    GoIIFE bv e b -> check e && (bv == resVar || check b)
    other -> allGoExprChildren check other

-- | Rewrite bare whole-value reads of `resVar.V0` (when `V0` has pointer type `*V`)
-- | into `(*resVar.V0)`, while keeping direct struct field selectors `resVar.V0.P_f`
-- | untouched (Go auto-dereferences struct pointers on field selection with zero copy).
derefBareResV0 :: String -> GoExpr -> GoExpr
derefBareResV0 resVar = rw
  where
  rw expr = case expr of
    GoRecordFieldAccess base _ | isResV0Sel resVar base -> expr
    GoRecordAccess base _ | isResV0Sel resVar base -> expr
    GoStructAccess base _ | isResV0Sel resVar base -> expr
    GoSelector base _ | isResV0Sel resVar base -> expr
    _ | isResV0Sel resVar expr -> GoPrefixOp "*" expr
    GoFuncBlock ps ss ty ->
      if Array.any (\(Tuple p _) -> p == resVar) ps then expr
      else GoFuncBlock ps (map rw ss) ty
    GoFuncLit ps ss e ty ->
      if Array.any (\(Tuple p _) -> p == resVar) ps then expr
      else GoFuncLit ps (map rw ss) (rw e) ty
    GoIIFE v e b -> GoIIFE v (rw e) (if v == resVar then b else rw b)
    other -> mapGoExprChildren rw other
