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
  , derefBareResV0
  , isVarTracked
  , joinStates
  , killLive
  , noRawResV0Use
  , normField
  , refName
  , safeReadAfterWrite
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
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), recordFieldName)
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
    GoBlock ss -> Array.all check ss
    GoFor _ ss -> Array.all check ss
    GoForRange hdr ss -> not (containsIdent resVar hdr) && Array.all check ss
    GoIfElse c y n -> check c && Array.all check y && Array.all check n
    GoFuncBlock _ ss _ -> Array.all check ss
    GoFuncLit _ ss e _ -> Array.all check ss && check e
    GoCall fn args -> check fn && Array.all check args
    GoTypeApply fn _ -> check fn
    GoSelector o _ -> check o
    GoStructAccess o _ -> check o
    GoRecordAccess o _ -> check o
    GoRecordFieldAccess o _ -> check o
    GoRecordAccessStatic o _ _ -> check o
    GoReturn e -> check e
    GoAssign _ e -> check e
    GoMutate lhs e -> not (containsIdent resVar lhs) && check e
    GoRecordDict _ ps -> Array.all (check <<< snd) ps
    GoRecordUpdateDict o ps -> check o && Array.all (check <<< snd) ps
    GoRecordUpdateStatic o _ us fb -> check o && Array.all (check <<< snd) us && Array.all (check <<< snd) fb
    GoRecordUpdateNative _ o ps -> check o && Array.all (check <<< snd) ps
    GoIIFE _ e b -> check e && check b
    GoLetRec bs b -> Array.all (check <<< snd) bs && check b
    GoConstructor _ _ _ args -> Array.all check args
    GoConstructorDict _ args -> Array.all check args
    GoConstructorAccess o _ _ _ _ -> check o
    GoBranch arms def -> Array.all (\(Tuple c t) -> check c && check t) arms && check def
    GoBinOp _ l r -> check l && check r
    GoPrefixOp _ e -> check e
    GoTypeAssertion e _ -> check e
    GoIndex e i -> check e && check i
    GoBoxStructPointer _ e -> check e
    GoBoxIntArray e -> check e
    GoUnboxIntArray e -> check e
    GoFreshFilterArray e -> check e
    GoStructValue _ _ args -> Array.all check args
    _ -> true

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
    GoBlock ss -> Array.all check ss
    GoFor _ ss -> Array.all check ss
    GoForRange hdr ss -> not (containsIdent resVar hdr) && Array.all check ss
    GoIfElse c y n -> check c && Array.all check y && Array.all check n
    GoFuncBlock ps ss _ ->
      if Array.any (\(Tuple p _) -> p == resVar) ps then true else Array.all check ss
    GoFuncLit ps ss e _ ->
      if Array.any (\(Tuple p _) -> p == resVar) ps then true else Array.all check ss && check e
    GoCall fn args -> check fn && Array.all check args
    GoTypeApply fn _ -> check fn
    GoSelector o _ -> check o
    GoStructAccess o _ -> check o
    GoRecordAccess o _ -> check o
    GoRecordFieldAccess o _ -> check o
    GoRecordAccessStatic o _ _ -> check o
    GoReturn e -> check e
    GoAssign lhs e -> lhs /= resVar && check e
    GoMutate lhs e -> not (containsIdent resVar lhs) && check e
    GoRecordDict _ ps -> Array.all (check <<< snd) ps
    GoRecordUpdateDict o ps -> check o && Array.all (check <<< snd) ps
    GoRecordUpdateStatic o _ us fb -> check o && Array.all (check <<< snd) us && Array.all (check <<< snd) fb
    GoRecordUpdateNative _ o ps -> check o && Array.all (check <<< snd) ps
    GoIIFE bv e b -> check e && (bv == resVar || check b)
    GoLetRec bs b -> Array.all (check <<< snd) bs && check b
    GoConstructor _ _ _ args -> Array.all check args
    GoConstructorDict _ args -> Array.all check args
    GoConstructorAccess o _ _ _ _ -> check o
    GoBranch arms def -> Array.all (\(Tuple c t) -> check c && check t) arms && check def
    GoBinOp _ l r -> check l && check r
    GoPrefixOp _ e -> check e
    GoTypeAssertion e _ -> check e
    GoIndex e i -> check e && check i
    GoBoxStructPointer _ e -> check e
    GoBoxIntArray e -> check e
    GoUnboxIntArray e -> check e
    GoFreshFilterArray e -> check e
    GoStructValue _ _ args -> Array.all check args
    _ -> true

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
    GoBlock ss -> GoBlock (map rw ss)
    GoFor l ss -> GoFor l (map rw ss)
    GoForRange h ss -> GoForRange h (map rw ss)
    GoIfElse c y n -> GoIfElse (rw c) (map rw y) (map rw n)
    GoFuncBlock ps ss ty ->
      if Array.any (\(Tuple p _) -> p == resVar) ps then expr
      else GoFuncBlock ps (map rw ss) ty
    GoFuncLit ps ss e ty ->
      if Array.any (\(Tuple p _) -> p == resVar) ps then expr
      else GoFuncLit ps (map rw ss) (rw e) ty
    GoCall fn args -> GoCall (rw fn) (map rw args)
    GoTypeApply fn tys -> GoTypeApply (rw fn) tys
    GoSelector o f -> GoSelector (rw o) f
    GoStructAccess o f -> GoStructAccess (rw o) f
    GoRecordAccess o f -> GoRecordAccess (rw o) f
    GoRecordFieldAccess o f -> GoRecordFieldAccess (rw o) f
    GoRecordAccessStatic o n i -> GoRecordAccessStatic (rw o) n i
    GoReturn e -> GoReturn (rw e)
    GoAssign v e -> GoAssign v (rw e)
    GoMutate l r -> GoMutate l (rw r)
    GoRecordDict ty ps -> GoRecordDict ty (map (map rw) ps)
    GoRecordUpdateDict o ps -> GoRecordUpdateDict (rw o) (map (map rw) ps)
    GoRecordUpdateStatic o n us fb -> GoRecordUpdateStatic (rw o) n (map (map rw) us) (map (map rw) fb)
    GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (rw o) (map (map rw) ps)
    GoIIFE v e b -> GoIIFE v (rw e) (if v == resVar then b else rw b)
    GoLetRec bs b -> GoLetRec (map (map rw) bs) (rw b)
    GoConstructor n sym tys args -> GoConstructor n sym tys (map rw args)
    GoConstructorDict n args -> GoConstructorDict n (map rw args)
    GoConstructorAccess o sym tys i b -> GoConstructorAccess (rw o) sym tys i b
    GoBranch arms def -> GoBranch (map (\(Tuple c t) -> Tuple (rw c) (rw t)) arms) (rw def)
    GoBinOp op l r -> GoBinOp op (rw l) (rw r)
    GoPrefixOp op e -> GoPrefixOp op (rw e)
    GoTypeAssertion e ty -> GoTypeAssertion (rw e) ty
    GoIndex e i -> GoIndex (rw e) (rw i)
    GoBoxStructPointer s e -> GoBoxStructPointer s (rw e)
    GoBoxIntArray e -> GoBoxIntArray (rw e)
    GoUnboxIntArray e -> GoUnboxIntArray (rw e)
    GoFreshFilterArray e -> GoFreshFilterArray (rw e)
    GoStructValue n tys args -> GoStructValue n tys (map rw args)
    other -> other
