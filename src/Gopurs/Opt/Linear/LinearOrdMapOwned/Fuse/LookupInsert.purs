module Gopurs.Opt.Linear.LinearOrdMapOwned.Fuse.LookupInsert
  ( FuseCallbacks
  , tryFuseLookup
  ) where

import Prelude
import Data.Array as Array
import Data.Maybe (Maybe(..))
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as CU
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.Printer (printGoExpr)
import Gopurs.Ast.Walk (allGoExprChildren, containsIdent)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Analysis (exprMentionsAny, extractBranchGroup)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Fuse.HitRewrite (collectExprVars, isPureKeyOrMapExpr, rewriteHitStmts)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Types (derefBareResV0, noRawResV0Use)

type FuseCallbacks =
  { goExpr :: GoExpr -> GoExpr
  , fuseStmts :: Array GoExpr -> Array GoExpr
  }

type LookupMatch =
  { resVar :: String
  , valTy :: GoType
  , adtName :: String
  , insertHelper :: String
  , keyExpr :: GoExpr
  , mapExpr :: GoExpr
  , buildNewLookup :: GoType -> GoExpr
  , buildPtrLookup :: GoType -> GoExpr
  }

buildScalarPtrLookup
  :: (GoExpr -> GoExpr)
  -> String
  -> GoType
  -> GoType
  -> String
  -> GoExpr
  -> GoExpr
  -> GoExpr
  -> String
  -> String
  -> GoType
  -> GoExpr
buildScalarPtrLookup goExpr resVar keyTy valTy adtName unboxFn keyExpr mapExpr ptrHelper fallbackHelper slotTy =
  let
    ptrCall = GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") ptrHelper) [ valTy ]) [ GoVar "_k", GoVar "_m" ]
    fbBody =
      [ GoAssign "_unbox" (goExpr unboxFn)
      , rawGo "_fb := _unbox(_bv)"
      , GoReturn (GoStructValue adtName [ TypePointer valTy, TypeBool, TypeBool ] [ rawGo "&_fb", rawGo "true", rawGo "false" ])
      ]
  in
    GoAssign resVar
      (GoCall
        (GoFuncBlock [ Tuple "_k" keyTy, Tuple "_m" TypeValue ]
          [ rawGo ("_ptr, _mut, _st := " <> printGoExpr ptrCall)
          , GoIfElse (rawGo "_st == 1")
              [ GoReturn (GoStructValue adtName [ TypePointer valTy, TypeBool, TypeBool ] [ GoVar "_ptr", rawGo "true", GoVar "_mut" ]) ]
              []
          , GoIfElse (rawGo "_st == 0")
              [ GoReturn (GoStructValue adtName [ TypePointer valTy, TypeBool, TypeBool ] []) ]
              []
          , GoIfElse (rawGo ("_bv, _bok := gopurs_runtime." <> fallbackHelper <> "(_k, _m); _bok"))
              fbBody
              []
          , GoReturn (GoStructValue adtName [ TypePointer valTy, TypeBool, TypeBool ] [])
          ]
          slotTy)
        [ goExpr keyExpr, goExpr mapExpr ])

buildScalarSlotLookup
  :: (GoExpr -> GoExpr)
  -> String
  -> GoType
  -> GoType
  -> String
  -> GoExpr
  -> GoExpr
  -> GoExpr
  -> String
  -> GoType
  -> GoExpr
buildScalarSlotLookup goExpr resVar keyTy valTy adtName unboxFn keyExpr mapExpr slotHelper slotTy =
  GoAssign resVar
    (GoCall
      (GoFuncBlock [ Tuple "_k" keyTy, Tuple "_m" TypeValue ]
        [ GoAssign "_unbox" (goExpr unboxFn)
        , rawGo ("_ptr, _v, _ok := gopurs_runtime." <> slotHelper <> "(_k, _m, _unbox)")
        , GoReturn (GoStructValue adtName [ valTy, TypeBool, TypePointer valTy ] [ GoVar "_v", GoVar "_ok", GoVar "_ptr" ])
        ]
        slotTy)
      [ goExpr keyExpr, goExpr mapExpr ])

buildTuplePtrLookup
  :: (GoExpr -> GoExpr)
  -> String
  -> String
  -> GoType
  -> GoType
  -> String
  -> GoExpr
  -> GoExpr
  -> GoExpr
  -> GoExpr
  -> GoExpr
  -> GoExpr
  -> GoType
  -> GoExpr
buildTuplePtrLookup goExpr resVar kParam keyTy valTy adtName sK0 sK1 extFn unboxFn keyExpr mapExpr slotTy =
  let
    ptrCall = GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "OrdMapLookupSlotTupleIntIntPtr") [ valTy ]) [ GoVar "_k0", GoVar "_k1", GoVar "_m" ]
  in
    GoAssign resVar
      (GoCall
        (GoFuncBlock [ Tuple kParam keyTy, Tuple "_m" TypeValue ]
          [ sK0
          , sK1
          , rawGo ("_ptr, _mut, _st := " <> printGoExpr ptrCall)
          , GoIfElse (rawGo "_st == 1")
              [ GoReturn (GoStructValue adtName [ TypePointer valTy, TypeBool, TypeBool ] [ GoVar "_ptr", rawGo "true", GoVar "_mut" ]) ]
              []
          , GoIfElse (rawGo "_st == 0")
              [ GoReturn (GoStructValue adtName [ TypePointer valTy, TypeBool, TypeBool ] []) ]
              []
          , GoAssign "_ext" (goExpr extFn)
          , GoIfElse (rawGo "_bv, _bok := gopurs_runtime.OrdMapLookupTupleIntInt(_k0, _k1, _m, _ext); _bok")
              [ GoAssign "_unbox" (goExpr unboxFn)
              , rawGo "_fb := _unbox(_bv)"
              , GoReturn (GoStructValue adtName [ TypePointer valTy, TypeBool, TypeBool ] [ rawGo "&_fb", rawGo "true", rawGo "false" ])
              ]
              []
          , GoReturn (GoStructValue adtName [ TypePointer valTy, TypeBool, TypeBool ] [])
          ]
          slotTy)
        [ goExpr keyExpr, goExpr mapExpr ])

buildTupleSlotLookup
  :: (GoExpr -> GoExpr)
  -> String
  -> String
  -> GoType
  -> GoType
  -> String
  -> GoExpr
  -> GoExpr
  -> GoExpr
  -> GoExpr
  -> GoExpr
  -> GoExpr
  -> GoType
  -> GoExpr
buildTupleSlotLookup goExpr resVar kParam keyTy valTy adtName sK0 sK1 extFn unboxFn keyExpr mapExpr slotTy =
  GoAssign resVar
    (GoCall
      (GoFuncBlock [ Tuple kParam keyTy, Tuple "_m" TypeValue ]
        [ sK0
        , sK1
        , GoAssign "_ext" (goExpr extFn)
        , GoAssign "_unbox" (goExpr unboxFn)
        , rawGo "_ptr, _v, _ok := gopurs_runtime.OrdMapLookupSlotTupleIntIntTyped(_k0, _k1, _m, _ext, _unbox)"
        , GoReturn (GoStructValue adtName [ valTy, TypeBool, TypePointer valTy ] [ GoVar "_v", GoVar "_ok", GoVar "_ptr" ])
        ]
        slotTy)
      [ goExpr keyExpr, goExpr mapExpr ])

matchLookupTyped :: (GoExpr -> GoExpr) -> GoExpr -> Maybe LookupMatch
matchLookupTyped goExpr = case _ of
  GoAssign resVar
    (GoCall
      (GoFuncBlock [ Tuple "_k" keyTy, Tuple "_m" TypeValue ]
        [ GoAssign "_unbox" unboxFn
        , GoRaw rawCall
        , GoReturn (GoStructValue adtName [ valTy, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
        ]
        (TypeStructValue _ [ _, TypeBool ]))
      [ keyExpr, mapExpr ])
    | isPureKeyOrMapExpr keyExpr && isPureKeyOrMapExpr mapExpr ->
        case String.trim rawCall.text of
          "_v, _ok := gopurs_runtime.OrdMapLookupIntTyped(_k, _m, _unbox)" ->
            Just
              { resVar, valTy, adtName, insertHelper: "OrdMapInsertIntTyped", keyExpr, mapExpr
              , buildNewLookup: buildScalarSlotLookup goExpr resVar keyTy valTy adtName unboxFn keyExpr mapExpr "OrdMapLookupSlotIntTyped"
              , buildPtrLookup: buildScalarPtrLookup goExpr resVar keyTy valTy adtName unboxFn keyExpr mapExpr "OrdMapLookupSlotIntPtr" "OrdMapLookupInt"
              }
          "_v, _ok := gopurs_runtime.OrdMapLookupStrTyped(_k, _m, _unbox)" ->
            Just
              { resVar, valTy, adtName, insertHelper: "OrdMapInsertStrTyped", keyExpr, mapExpr
              , buildNewLookup: buildScalarSlotLookup goExpr resVar keyTy valTy adtName unboxFn keyExpr mapExpr "OrdMapLookupSlotStrTyped"
              , buildPtrLookup: buildScalarPtrLookup goExpr resVar keyTy valTy adtName unboxFn keyExpr mapExpr "OrdMapLookupSlotStrPtr" "OrdMapLookupStr"
              }
          _ -> Nothing
  GoAssign resVar
    (GoCall
      (GoFuncBlock [ Tuple kParam keyTy, Tuple "_m" TypeValue ]
        [ sK0@(GoAssign "_k0" _)
        , sK1@(GoAssign "_k1" _)
        , GoAssign "_ext" extFn
        , GoAssign "_unbox" unboxFn
        , GoRaw rawCall
        , GoReturn (GoStructValue adtName [ valTy, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
        ]
        (TypeStructValue _ [ _, TypeBool ]))
      [ keyExpr, mapExpr ])
    | isPureKeyOrMapExpr keyExpr && isPureKeyOrMapExpr mapExpr
    , String.trim rawCall.text == "_v, _ok := gopurs_runtime.OrdMapLookupTupleIntIntTyped(_k0, _k1, _m, _ext, _unbox)" ->
        Just
          { resVar, valTy, adtName, insertHelper: "OrdMapInsertTupleIntIntTyped", keyExpr, mapExpr
          , buildNewLookup: buildTupleSlotLookup goExpr resVar kParam keyTy valTy adtName sK0 sK1 extFn unboxFn keyExpr mapExpr
          , buildPtrLookup: buildTuplePtrLookup goExpr resVar kParam keyTy valTy adtName sK0 sK1 extFn unboxFn keyExpr mapExpr
          }
  _ -> Nothing

isPtrModeValTy :: GoType -> Boolean
isPtrModeValTy = case _ of
  TypeRecord _ -> true
  TypeNativeArray _ -> true
  TypeStructValue _ _ -> true
  _ -> false

tryFuseLookup
  :: Boolean
  -> FuseCallbacks
  -> Int
  -> Array GoExpr
  -> Maybe { emitted :: Array GoExpr, nextIdx :: Int }
tryFuseLookup uniqueSliceOrdMaps cb idx stmts = do
  s0 <- Array.index stmts idx
  lk <- matchLookupTyped cb.goExpr s0
  let
    -- Skip optional `_ = resVar` or uninitialized `var __t...` decls between lookup and branch
    skipMid i acc = case Array.index stmts i of
      Just s | isBlankDiscard lk.resVar s || isTempVarDecl s ->
        skipMid (i + 1) (Array.snoc acc s)
      _ -> Tuple i acc
    Tuple branchIdx midStmts = skipMid (idx + 1) []
    restAll = Array.drop (idx + 1) stmts
  -- Soundness: resVar may ONLY be accessed via `.V0` / `.V1` (never passed/assigned whole)
  if not (Array.all (onlyFieldV0V1Use lk.resVar) restAll) then Nothing
  else
    let
      kStr = printGoExpr lk.keyExpr
      mStr = printGoExpr lk.mapExpr
      kmVars = Set.union (collectExprVars lk.keyExpr) (collectExprVars lk.mapExpr)
      slotTy = TypeStructValue lk.adtName [ lk.valTy, TypeBool, TypePointer lk.valTy ]
      ptrSlotTy = TypeStructValue lk.adtName [ TypePointer lk.valTy, TypeBool, TypeBool ]
      mkCfg ptrMode =
        { uniqueSliceOrdMaps
        , ptrMode
        , resVar: lk.resVar
        , insertHelper: lk.insertHelper
        , kStr
        , mStr
        , mapExpr: lk.mapExpr
        , kmVars
        }
      canTryPtr restAfter missS hitS =
        isPtrModeValTy lk.valTy
          && not (Array.any (exprMentionsAny (Set.singleton lk.resVar)) restAfter)
          && not (Array.any (exprMentionsAny (Set.singleton lk.resVar)) missS)
          && noRawResV0Use lk.resVar hitS
    in case Array.index stmts branchIdx of
      Just (GoIfElse cond yes no) -> do
        isHitThen <- matchBoolV1Cond lk.resVar cond
        let
          hitStmts = if isHitThen then yes else no
          missStmts = if isHitThen then no else yes
          restAfter = Array.drop (branchIdx + 1) stmts
          tryPtr = canTryPtr restAfter missStmts hitStmts
          resPtr = rewriteHitStmts (mkCfg true) hitStmts
        if tryPtr && resPtr.changed && resPtr.ptrSafe then
          let
            newLookupAssign = lk.buildPtrLookup ptrSlotTy
            rewrittenHit = map (derefBareResV0 lk.resVar) resPtr.stmts
            yes' = cb.fuseStmts (if isHitThen then rewrittenHit else missStmts)
            no' = cb.fuseStmts (if isHitThen then missStmts else rewrittenHit)
          in Just { emitted: [ newLookupAssign ] <> midStmts <> [ GoIfElse (cb.goExpr cond) yes' no' ], nextIdx: branchIdx + 1 }
        else
          let res = rewriteHitStmts (mkCfg false) hitStmts
          in if not res.changed then Nothing
          else
            let
              newLookupAssign = lk.buildNewLookup slotTy
              yes' = cb.fuseStmts (if isHitThen then res.stmts else missStmts)
              no' = cb.fuseStmts (if isHitThen then missStmts else res.stmts)
            in Just { emitted: [ newLookupAssign ] <> midStmts <> [ GoIfElse (cb.goExpr cond) yes' no' ], nextIdx: branchIdx + 1 }
      Just _ -> do
        grp <- extractBranchGroup branchIdx stmts
        case grp.arms of
          [ arm1, arm2 ]
            | Array.null arm1.condStmts
            , Array.null arm2.condStmts
            , Just cond <- arm1.mbCond
            , Nothing <- arm2.mbCond -> do
                isHitArm1 <- matchBoolV1Cond lk.resVar cond
                let
                  hitStmts = if isHitArm1 then arm1.body else arm2.body
                  missStmts = if isHitArm1 then arm2.body else arm1.body
                  restAfter = Array.drop grp.nextIdx stmts
                  tryPtr = canTryPtr restAfter missStmts hitStmts
                case Array.index stmts (grp.nextIdx - 1) of
                  Just (GoRaw lblRaw) | Just endLbl <- String.stripSuffix (Pattern ":") lblRaw.text ->
                    let resPtr = rewriteHitStmts (mkCfg true) hitStmts
                    in if tryPtr && resPtr.changed && resPtr.ptrSafe then
                      let
                        newLookupAssign = lk.buildPtrLookup ptrSlotTy
                        rewrittenHit = map (derefBareResV0 lk.resVar) resPtr.stmts
                        arm1Body = cb.fuseStmts (if isHitArm1 then rewrittenHit else arm1.body)
                        arm2Body = cb.fuseStmts (if isHitArm1 then arm2.body else rewrittenHit)
                        rebuilt =
                          [ rawGo "{"
                          , GoIfElse (cb.goExpr cond) (Array.snoc arm1Body (rawGo ("goto " <> endLbl))) []
                          , rawGo "}"
                          , rawGo "{"
                          ] <> arm2Body <>
                          [ rawGo "}"
                          , rawGo (endLbl <> ":")
                          ]
                      in Just { emitted: [ newLookupAssign ] <> midStmts <> rebuilt, nextIdx: grp.nextIdx }
                    else
                      let res = rewriteHitStmts (mkCfg false) hitStmts
                      in if not res.changed then Nothing
                      else
                        let
                          newLookupAssign = lk.buildNewLookup slotTy
                          arm1Body = cb.fuseStmts (if isHitArm1 then res.stmts else arm1.body)
                          arm2Body = cb.fuseStmts (if isHitArm1 then arm2.body else res.stmts)
                          rebuilt =
                            [ rawGo "{"
                            , GoIfElse (cb.goExpr cond) (Array.snoc arm1Body (rawGo ("goto " <> endLbl))) []
                            , rawGo "}"
                            , rawGo "{"
                            ] <> arm2Body <>
                            [ rawGo "}"
                            , rawGo (endLbl <> ":")
                            ]
                        in Just { emitted: [ newLookupAssign ] <> midStmts <> rebuilt, nextIdx: grp.nextIdx }
                  _ -> Nothing
          _ -> Nothing
      Nothing -> Nothing

isTempVarDecl :: GoExpr -> Boolean
isTempVarDecl = case _ of
  GoRaw r ->
    let t = String.trim r.text
    in String.indexOf (Pattern "var ") t == Just 0 && not (String.contains (Pattern "=") t)
  _ -> false

isBlankDiscard :: String -> GoExpr -> Boolean
isBlankDiscard v = case _ of
  GoMutate "_" (GoVar v') -> v == v'
  GoRaw r -> String.trim r.text == ("_ = " <> v)
  _ -> false

matchBoolV1Cond :: String -> GoExpr -> Maybe Boolean
matchBoolV1Cond v = case _ of
  GoStructAccess (GoVar v') "V1" | v' == v -> Just true
  GoSelector (GoVar v') "V1" | v' == v -> Just true
  GoRecordFieldAccess (GoVar v') "V1" | v' == v -> Just true
  GoPrefixOp "!" (GoStructAccess (GoVar v') "V1") | v' == v -> Just false
  GoPrefixOp "!" (GoSelector (GoVar v') "V1") | v' == v -> Just false
  GoPrefixOp "!" (GoRecordFieldAccess (GoVar v') "V1") | v' == v -> Just false
  GoRaw r ->
    let t = String.trim r.text
    in
      if t == (v <> ".V1") || t == ("(" <> v <> ".V1)") then Just true
      else if t == ("!" <> v <> ".V1") || t == ("(!" <> v <> ".V1)") then Just false
      else Nothing
  _ -> Nothing

rawOnlyFieldV0V1 :: String -> String -> Boolean
rawOnlyFieldV0V1 v text =
  let
    vLen = CU.length v
    tLen = CU.length text
    isIdCh c =
      (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
    goPos pos
      | pos + vLen > tLen = true
      | CU.take vLen (CU.drop pos text) == v =
          let
            beforeOk = pos == 0 || case CU.charAt (pos - 1) text of
              Just c -> not (isIdCh c)
              Nothing -> true
            afterCh = CU.charAt (pos + vLen) text
            afterOk = case afterCh of
              Just c -> not (isIdCh c)
              Nothing -> true
          in
            if beforeOk && afterOk then
              let suffix = CU.drop (pos + vLen) text
              in
                if CU.take 3 suffix == ".V0" || CU.take 3 suffix == ".V1" then
                  case CU.charAt 3 suffix of
                    Just c | isIdCh c -> false
                    _ -> goPos (pos + vLen + 3)
                else false
            else goPos (pos + 1)
      | otherwise = goPos (pos + 1)
  in goPos 0

onlyFieldV0V1Use :: String -> GoExpr -> Boolean
onlyFieldV0V1Use v = check
  where
  check = case _ of
    GoVar v' -> v' /= v
    GoStructAccess (GoVar v') f | v' == v -> f == "V0" || f == "V1"
    GoSelector (GoVar v') f | v' == v -> f == "V0" || f == "V1"
    GoRecordFieldAccess (GoVar v') f | v' == v -> f == "V0" || f == "V1"
    GoMutate "_" (GoVar v') | v' == v -> true
    GoRaw r ->
      let t = String.trim r.text
      in t == ("_ = " <> v) || rawOnlyFieldV0V1 v r.text
    GoForRange h ss -> not (containsIdent v h) && Array.all check ss
    GoFuncBlock ps ss _ ->
      if Array.any (\(Tuple p _) -> p == v) ps then true else Array.all check ss
    GoFuncLit ps ss e _ ->
      if Array.any (\(Tuple p _) -> p == v) ps then true else Array.all check ss && check e
    GoAssign lhs e -> lhs /= v && check e
    GoMutate lhs e -> not (containsIdent v lhs) && check e
    GoIIFE bv e b -> check e && (bv == v || check b)
    other -> allGoExprChildren check other
