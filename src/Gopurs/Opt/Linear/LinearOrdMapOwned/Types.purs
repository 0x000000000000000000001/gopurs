module Gopurs.Opt.Linear.LinearOrdMapOwned.Types
  ( AnalysisCtx
  , FnInfo
  , LinAtom(..)
  , LinState
  , LoopCheckCfg
  , Slot(..)
  , SlotKey
  , bindLive
  , candidateSlotsForType
  , clearVar
  , containsIdent
  , isVarTracked
  , joinStates
  , killLive
  , normField
  , refName
  , slotAtom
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
import Data.String.CodeUnits as CU
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr, GoType(..), recordFieldName)
import Gopurs.Ast.GoSymbol (GoReference(..))

data Slot
  = BareSlot
  | FieldSlot String
derive instance eqSlot :: Eq Slot
derive instance ordSlot :: Ord Slot
data LinAtom
  = LinVar String
  | LinField String String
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
  , mutatesMap :: Map SlotKey Boolean
  , slot :: Slot
  , loopCfg :: Maybe LoopCheckCfg
  }
normField :: String -> String
normField f =
  if String.indexOf (Pattern "P_") f == Just 0 then f
  else recordFieldName f
slotAtom :: String -> Slot -> LinAtom
slotAtom varName = case _ of
  BareSlot -> LinVar varName
  FieldSlot f -> LinField varName f
atomVar :: LinAtom -> String
atomVar = case _ of
  LinVar v -> v
  LinField v _ -> v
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
containsIdent :: String -> String -> Boolean
containsIdent needle haystack =
  let
    nLen = CU.length needle
    hLen = CU.length haystack
    isIdentChar c =
      (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
    isBoundary idx =
      let
        beforeOk = case CU.charAt (idx - 1) haystack of
          Just c -> not (isIdentChar c)
          Nothing -> true
        afterOk = case CU.charAt (idx + nLen) haystack of
          Just c -> not (isIdentChar c)
          Nothing -> true
      in beforeOk && afterOk
    go offset =
      if offset + nLen > hLen then false
      else case String.indexOf (Pattern needle) (CU.drop offset haystack) of
        Nothing -> false
        Just rel ->
          let pos = offset + rel
          in if isBoundary pos then true else go (pos + 1)
  in
    nLen > 0 && go 0
refName :: GoReference -> String
refName = case _ of
  LocalReference s -> s
  SymbolReference sym -> sym.name
candidateSlotsForType :: GoType -> Array Slot
candidateSlotsForType = case _ of
  TypeValue -> [ BareSlot ]
  TypeRecord fields ->
    Array.mapMaybe
      (\(Tuple fName fTy) -> case fTy of
        TypeValue -> Just (FieldSlot (normField fName))
        _ -> Nothing)
      fields
  _ -> []
typeHasSlot :: Slot -> GoType -> Boolean
typeHasSlot slot ty = case slot, ty of
  BareSlot, TypeValue -> true
  FieldSlot f, TypeRecord fields ->
    Array.any (\(Tuple k ft) -> normField k == f && ft == TypeValue) fields
  _, _ -> false
