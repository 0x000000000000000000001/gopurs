module Gopurs.Opt.Linear.STArrayLoops.Hoist.RecordAccum
  ( optimizeInPlaceRecordSTArray
  , optimizeLoopRecordUpdates
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoExpr(..), rawGo, recordFieldName)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Ast.Walk (allGoExprChildren, isSimpleIdent, mapGoExprChildren)
import Gopurs.Opt.Linear.STArrayLoops.Common (rawHasRiskyCall)
import Gopurs.Opt.Linear.STArrayLoops.CountedOpt (mentionsVar, rawMentionsWord)
import Gopurs.Opt.Linear.SlabLoops as SlabLoops

type MatchedRecordPoke =
  { updIdx :: Int
  , ifIdx :: Int
  , poVal :: String
  , poIdx :: String
  , poOk :: String
  , updates :: Array (Tuple String GoExpr)
  , slowPoke :: Array GoExpr
  }

optimizeLoopRecordUpdates :: String -> Array GoExpr -> Array GoExpr
optimizeLoopRecordUpdates label stmts
  | not (SlabLoops.hasContinue label stmts) = stmts
  | otherwise = foldl (tryInPlaceLoopRecord label) stmts (findLoopRecordHeaders stmts)

findLoopRecordHeaders :: Array GoExpr -> Array { iterVar :: String, loopVar :: String }
findLoopRecordHeaders = Array.mapMaybe matchHeader
  where
  matchHeader = case _ of
    GoRaw { text } -> do
      rest <- String.stripPrefix (Pattern "var ") (String.trim text)
      spIdx <- String.indexOf (Pattern " ") rest
      let iterVar = String.take spIdx rest
      let afterName = String.trim (String.drop (spIdx + 1) rest)
      if not (isSimpleIdent iterVar) || String.stripPrefix (Pattern "struct{") afterName == Nothing then Nothing
      else do
        let eqSuffix = " = " <> iterVar <> "_loop"
        if String.stripSuffix (Pattern eqSuffix) afterName == Nothing then Nothing
        else Just { iterVar, loopVar: iterVar <> "_loop" }
    _ -> Nothing

tryInPlaceLoopRecord :: String -> Array GoExpr -> { iterVar :: String, loopVar :: String } -> Array GoExpr
tryInPlaceLoopRecord label stmts { iterVar, loopVar } =
  let
    isHeaderDecl = case _ of
      GoRaw { text } ->
        let t = String.trim text
        in String.stripPrefix (Pattern ("var " <> iterVar <> " struct{")) t /= Nothing
             && String.stripSuffix (Pattern (" = " <> loopVar)) t /= Nothing
      _ -> false
    isDiscardIter = case _ of
      GoRaw { text } -> String.trim text == ("_ = " <> iterVar)
      _ -> false
    bodyOnly = Array.filter (\s -> not (isHeaderDecl s) && not (isDiscardIter s)) stmts
    checkState = checkLoopRecStmts label iterVar loopVar bodyOnly
  in
    if checkState.ok && checkState.hasRecordUpdate then
      rewriteLoopRecStmts iterVar loopVar bodyOnly
    else stmts

checkLoopRecStmts :: String -> String -> String -> Array GoExpr -> { ok :: Boolean, hasRecordUpdate :: Boolean }
checkLoopRecStmts label iterVar loopVar = goSeq
  where
  goSeq ss = goIdx 0 { ok: true, hasRecordUpdate: false }
    where
    goIdx idx acc
      | not acc.ok = acc
      | otherwise = case Array.index ss idx of
          Nothing -> acc
          Just (GoMutate lhs rhs) | lhs == loopVar ->
            -- Must be followed only by non-conflicting tail mutates before GoContinue label
            -- (any dead statements after GoContinue are unreachable).
            let
              rest = Array.drop (idx + 1) ss
              validTail = case Array.findIndex (\s -> s == GoContinue label) rest of
                Just contIdx ->
                  Array.all (\s -> case s of
                    GoMutate oLhs oRhs -> oLhs /= loopVar && oLhs /= iterVar && not (mentionsVar iterVar oRhs) && not (mentionsVar loopVar oRhs)
                    _ -> false) (Array.take contIdx rest)
                Nothing -> false
              validRhs = case rhs of
                GoVar v | v == iterVar -> Just false
                GoRecordUpdateNative _ (GoVar v) updates | v == iterVar && not (Array.null updates) ->
                  if Array.all (\u -> exprSafeForInPlace iterVar loopVar (snd u)) updates then Just true else Nothing
                _ -> Nothing
            in case validRhs of
              Just isUpd | validTail -> { ok: true, hasRecordUpdate: acc.hasRecordUpdate || isUpd }
              _ -> { ok: false, hasRecordUpdate: false }
          Just stmt ->
            let r = checkStmt stmt
            in goIdx (idx + 1) { ok: acc.ok && r.ok, hasRecordUpdate: acc.hasRecordUpdate || r.hasRecordUpdate }

  checkStmt = case _ of
    GoBlock ss -> goSeq ss
    GoIfElse c y n ->
      if not (exprSafeForInPlace iterVar loopVar c) then { ok: false, hasRecordUpdate: false }
      else
        let ry = goSeq y
            rn = goSeq n
        in { ok: ry.ok && rn.ok, hasRecordUpdate: ry.hasRecordUpdate || rn.hasRecordUpdate }
    GoFor _ ss -> goSeq ss
    GoForRange h ss ->
      if rawMentionsWord iterVar h || rawMentionsWord loopVar h then { ok: false, hasRecordUpdate: false }
      else goSeq ss
    GoMutate lhs rhs ->
      if lhs == iterVar || lhs == loopVar || rawMentionsWord iterVar lhs || rawMentionsWord loopVar lhs
        || not (exprSafeForInPlace iterVar loopVar rhs)
      then { ok: false, hasRecordUpdate: false }
      else { ok: true, hasRecordUpdate: false }
    GoAssign lhs rhs ->
      if lhs == iterVar || lhs == loopVar || not (exprSafeForInPlace iterVar loopVar rhs)
      then { ok: false, hasRecordUpdate: false }
      else { ok: true, hasRecordUpdate: false }
    GoReturn e -> { ok: exprSafeForInPlace iterVar loopVar e, hasRecordUpdate: false }
    GoContinue _ -> { ok: true, hasRecordUpdate: false }
    GoRaw { text } -> { ok: not (rawMentionsWord iterVar text) && not (rawMentionsWord loopVar text), hasRecordUpdate: false }
    other -> { ok: exprSafeForInPlace iterVar loopVar other, hasRecordUpdate: false }

exprSafeForInPlace :: String -> String -> GoExpr -> Boolean
exprSafeForInPlace iterVar loopVar = go
  where
  go = case _ of
    GoVar v -> v /= loopVar
    GoRaw { text } -> not (rawMentionsWord iterVar text) && not (rawMentionsWord loopVar text)
    GoFuncBlock _ ss _ -> not (Array.any (mentionsVar iterVar) ss) && not (Array.any (mentionsVar loopVar) ss)
    GoFuncLit _ ss ret _ -> not (Array.any (mentionsVar iterVar) ss) && not (mentionsVar iterVar ret) && not (Array.any (mentionsVar loopVar) ss) && not (mentionsVar loopVar ret)
    GoLetRec _ _ -> false
    GoCall (GoFuncLit _ ss ret _) args -> Array.all go args && Array.all go ss && go ret
    GoCall (GoFuncBlock _ ss _) args -> Array.all go args && Array.all go ss
    GoAssign lhs e -> lhs /= iterVar && lhs /= loopVar && go e
    GoMutate lhs e -> lhs /= iterVar && lhs /= loopVar && not (rawMentionsWord iterVar lhs) && not (rawMentionsWord loopVar lhs) && go e
    GoForRange h ss -> not (rawMentionsWord iterVar h) && not (rawMentionsWord loopVar h) && Array.all go ss
    GoIIFE k b body -> k /= iterVar && k /= loopVar && go b && go body
    other -> allGoExprChildren go other

rewriteLoopRecStmts :: String -> String -> Array GoExpr -> Array GoExpr
rewriteLoopRecStmts iterVar loopVar = Array.concatMap goStmt
  where
  ren = renameGoVar iterVar loopVar

  goStmt = case _ of
    GoMutate lhs (GoVar v) | lhs == loopVar && v == iterVar -> []
    GoMutate lhs (GoRecordUpdateNative _ (GoVar v) updates) | lhs == loopVar && v == iterVar ->
      case updates of
        [ Tuple f e ] -> [ GoMutate (loopVar <> "." <> recordFieldName f) (ren e) ]
        _ ->
          let
            evals = Array.mapWithIndex (\i (Tuple _ e) -> GoAssign ("__ru_" <> show i) (ren e)) updates
            writes = Array.mapWithIndex (\i (Tuple f _) -> GoMutate (loopVar <> "." <> recordFieldName f) (GoVar ("__ru_" <> show i))) updates
          in [ GoBlock (evals <> writes) ]
    GoBlock ss -> [ GoBlock (Array.concatMap goStmt ss) ]
    GoIfElse c y n -> [ GoIfElse (ren c) (Array.concatMap goStmt y) (Array.concatMap goStmt n) ]
    GoFor l ss -> [ GoFor l (Array.concatMap goStmt ss) ]
    GoForRange h ss -> [ GoForRange h (Array.concatMap goStmt ss) ]
    other -> [ ren other ]

renameGoVar :: String -> String -> GoExpr -> GoExpr
renameGoVar oldVar newVar = go
  where
  go = case _ of
    GoVar v | v == oldVar -> GoVar newVar
    other -> mapGoExprChildren go other

optimizeInPlaceRecordSTArray :: (String -> String) -> Set String -> Array GoExpr -> Array GoExpr
optimizeInPlaceRecordSTArray resolveRoot hoistedVars = goBlock
  where
  goBlock stmts = goAt 0 (map recurseStmt stmts)
    where
    recurseStmt = case _ of
      GoBlock ss -> GoBlock (goBlock ss)
      GoIfElse c y n -> GoIfElse c (goBlock y) (goBlock n)
      GoFor l ss -> GoFor l (goBlock ss)
      GoForRange h ss -> GoForRange h (goBlock ss)
      other -> other

    goAt idx ss = case Array.index ss idx of
      Nothing -> ss
      Just _ -> case tryFuseRecordPeekPoke resolveRoot hoistedVars idx ss of
        Just ss' -> goAt (idx + 1) ss'
        Nothing -> goAt (idx + 1) ss

tryFuseRecordPeekPoke :: (String -> String) -> Set String -> Int -> Array GoExpr -> Maybe (Array GoExpr)
tryFuseRecordPeekPoke resolveRoot hoistedVars idx ss = do
  -- Match:
  --   ss[idx]   = var <pkVal> struct{...}
  --   ss[idx+1] = if uint64(<pkIdx>) < uint64(len(<hVar>)) { <pkVal> = <hVar>[<pkIdx>] } else { <slowPeek> }
  --   ss[idx+2] = <recVar> := <pkVal>
  Tuple pkVal structTy <- case Array.index ss idx of
    Just (GoRaw { text }) -> do
      rest <- String.stripPrefix (Pattern "var ") (String.trim text)
      sp <- String.indexOf (Pattern " ") rest
      let v = String.take sp rest
      let ty = String.trim (String.drop (sp + 1) rest)
      if isSimpleIdent v && String.stripPrefix (Pattern "struct{") ty /= Nothing then Just (Tuple v ty) else Nothing
    _ -> Nothing
  { pkIdx, hVar, slowPeek } <- case Array.index ss (idx + 1) of
    Just (GoIfElse (GoRaw { text: cond }) [ GoMutate mLhs (GoRaw { text: mRhs }) ] slowBr)
      | mLhs == pkVal -> do
          Tuple pIdx hV <- matchHoistedBounds cond
          if Set.member hV hoistedVars && String.trim mRhs == (hV <> "[" <> pIdx <> "]") then
            Just { pkIdx: pIdx, hVar: hV, slowPeek: slowBr }
          else Nothing
    _ -> Nothing
  recVar <- case Array.index ss (idx + 2) of
    Just (GoAssign rV (GoVar pV)) | pV == pkVal -> Just rV
    _ -> Nothing
  let afterPeek = Array.drop (idx + 3) ss
  if Array.any (mentionsVar pkVal) afterPeek then Nothing else pure unit
  -- Scan forward for matching poke of `recVar { updates }` into `hVar[poIdx]`
  let pkRoot = resolveRoot pkIdx
  found <- findMatchingPoke resolveRoot hVar pkRoot recVar afterPeek
  let beforePoke = Array.take found.updIdx afterPeek
  let betweenUpdAndIf = Array.slice (found.updIdx + 1) found.ifIdx afterPeek
  let afterPoke = Array.drop (found.ifIdx + 1) afterPeek
  if Array.any (mentionsVar found.poVal) afterPoke then Nothing else pure unit
  -- Verify recVar is only ever accessed via field projections (no bare escapes/closures)
  -- and afterPoke never reads any field mutated by `found.updates`.
  let mutatedFields = Set.fromFoldable (map (recordFieldName <<< fst) found.updates)
  if not (Array.all (onlyFieldReadsOf recVar Set.empty) beforePoke)
    || not (Array.all (\u -> onlyFieldReadsOf recVar Set.empty (snd u)) found.updates)
    || not (Array.all (onlyFieldReadsOf recVar mutatedFields) afterPoke)
  then Nothing
  else
    let
      ptrVar = "__stPtr_" <> pkVal
      fbVar = "__stFb_" <> pkVal
      slowPeek' = map (renameSlowVar pkVal fbVar) slowPeek
      newPeekStmts =
        [ rawGo ("var " <> ptrVar <> " *" <> structTy)
        , GoIfElse (rawGo ("uint64(" <> pkIdx <> ") < uint64(len(" <> hVar <> "))"))
            [ GoMutate ptrVar (rawGo ("&" <> hVar <> "[" <> pkIdx <> "]")) ]
            ([ rawGo ("var " <> fbVar <> " " <> structTy) ] <> slowPeek' <> [ GoMutate ptrVar (rawGo ("&" <> fbVar)) ])
        ]
      renRec = renameGoVar recVar ptrVar
      stripDiscard v = Array.filter (\s -> case s of
        GoRaw { text } -> String.trim text /= ("_ = " <> v)
        _ -> true)
      beforePoke' = map renRec (stripDiscard recVar beforePoke)
      between' = stripDiscard found.poVal betweenUpdAndIf
      afterPoke' = map renRec (stripDiscard recVar afterPoke)
      updPrefix = "__stU_" <> found.poVal <> "_"
      evalTemps = Array.mapWithIndex
        (\i (Tuple _ e) -> GoAssign (updPrefix <> show i) (renRec e))
        found.updates
      fastWrites = Array.mapWithIndex
        (\i (Tuple f _) -> GoMutate (hVar <> "[" <> found.poIdx <> "]." <> recordFieldName f) (GoVar (updPrefix <> show i)))
        found.updates
      slowWrites = Array.mapWithIndex
        (\i (Tuple f _) -> GoMutate (found.poVal <> "." <> recordFieldName f) (GoVar (updPrefix <> show i)))
        found.updates
      newPokeIf = GoIfElse (rawGo ("uint64(" <> found.poIdx <> ") < uint64(len(" <> hVar <> "))"))
        (fastWrites <> [ GoMutate found.poOk (rawGo "true") ])
        (if Array.null found.slowPoke then []
         else [ GoAssign found.poVal (rawGo ("*" <> ptrVar)) ] <> slowWrites <> found.slowPoke)
      prefix = Array.take idx ss
    in Just (prefix <> newPeekStmts <> beforePoke' <> evalTemps <> between' <> [ newPokeIf ] <> afterPoke')

matchHoistedBounds :: String -> Maybe (Tuple String String)
matchHoistedBounds cond = do
  let t = String.trim cond
  rest <- String.stripPrefix (Pattern "uint64(") t
  mid <- String.indexOf (Pattern ") < uint64(len(") rest
  let idxV = String.take mid rest
  let after = String.drop (mid + 15) rest
  hV <- String.stripSuffix (Pattern "))") after
  if isSimpleIdent idxV && isSimpleIdent hV then Just (Tuple idxV hV) else Nothing

stmtWritesOrClobbers :: String -> String -> GoExpr -> Boolean
stmtWritesOrClobbers hVar pkRoot = case _ of
  GoMutate lhs _ -> rawMentionsWord hVar lhs || lhs == pkRoot
  GoIfElse _ y n -> Array.any (stmtWritesOrClobbers hVar pkRoot) y || Array.any (stmtWritesOrClobbers hVar pkRoot) n
  GoBlock ss -> Array.any (stmtWritesOrClobbers hVar pkRoot) ss
  GoFor _ _ -> true
  GoForRange _ _ -> true
  GoRaw { text } -> rawMentionsWord hVar text || rawHasRiskyCall text
  other -> exprHasWriteCall other

exprHasWriteCall :: GoExpr -> Boolean
exprHasWriteCall = case _ of
  GoCall fn args -> isWriteCallee fn || Array.any exprHasWriteCall args
  GoAssign _ e -> exprHasWriteCall e
  GoMutate _ e -> exprHasWriteCall e
  GoReturn e -> exprHasWriteCall e
  GoBinOp _ l r -> exprHasWriteCall l || exprHasWriteCall r
  GoRecordUpdateNative _ o ps -> exprHasWriteCall o || Array.any (exprHasWriteCall <<< snd) ps
  _ -> false

isWriteCallee :: GoExpr -> Boolean
isWriteCallee = case _ of
  GoSelector (GoVar "gopurs_runtime") m -> String.contains (Pattern "STArrayPoke") m
  GoTypeApply (GoSelector (GoVar "gopurs_runtime") m) _ -> String.contains (Pattern "STArrayPoke") m
  GoRef (SymbolReference sym) ->
    String.stripPrefix (Pattern "Exec_") sym.name /= Nothing
      || String.stripPrefix (Pattern "Call_") sym.name /= Nothing
  _ -> false

findMatchingPoke :: (String -> String) -> String -> String -> String -> Array GoExpr -> Maybe MatchedRecordPoke
findMatchingPoke resolveRoot hVar pkRoot recVar afterPeek = goScan 0
  where
  goScan i = case Array.index afterPeek i of
    Nothing -> Nothing
    Just (GoAssign poVal (GoRecordUpdateNative _ (GoVar rV) updates))
      | rV == recVar && not (Array.null updates) ->
          -- Look up to 6 statements ahead for the hoisted poke `if`
          findPokeIf (i + 1) (min (Array.length afterPeek) (i + 7)) poVal updates
      where
      findPokeIf k limit poV upds
        | k >= limit = Nothing
        | otherwise = case Array.index afterPeek k of
            Just (GoIfElse (GoRaw { text: cond }) [ GoMutate sLhs (GoVar sRhs), GoMutate poOk (GoRaw { text: "true" }) ] slowPoke)
              | sRhs == poV ->
                  case matchHoistedBounds cond of
                    Just (Tuple poIdx hV)
                      | hV == hVar
                      , resolveRoot poIdx == pkRoot
                      , String.trim sLhs == (hV <> "[" <> poIdx <> "]") ->
                          Just { updIdx: i, ifIdx: k, poVal: poV, poIdx, poOk, updates: upds, slowPoke }
                    _ -> Nothing
            Just (GoRaw { text }) | String.trim text == ("_ = " <> poV) || String.stripPrefix (Pattern "var ") (String.trim text) /= Nothing || String.stripPrefix (Pattern "_ = ") (String.trim text) /= Nothing ->
              findPokeIf (k + 1) limit poV upds
            Just (GoAssign _ rhs) | not (mentionsVar recVar rhs) && not (mentionsVar poV rhs) ->
              findPokeIf (k + 1) limit poV upds
            _ -> Nothing
    Just s ->
      if stmtWritesOrClobbers hVar pkRoot s then Nothing
      else goScan (i + 1)

onlyFieldReadsOf :: String -> Set String -> GoExpr -> Boolean
onlyFieldReadsOf recVar forbiddenFields = go
  where
  go = case _ of
    GoVar v -> v /= recVar
    GoStructAccess (GoVar v) f | v == recVar -> not (Set.member f forbiddenFields)
    GoRecordFieldAccess (GoVar v) f | v == recVar -> not (Set.member (recordFieldName f) forbiddenFields)
    GoRaw { text } -> String.trim text == ("_ = " <> recVar) || not (rawMentionsWord recVar text)
    GoFuncBlock _ ss _ -> not (Array.any (mentionsVar recVar) ss)
    GoFuncLit _ ss ret _ -> not (Array.any (mentionsVar recVar) ss) && not (mentionsVar recVar ret)
    GoLetRec _ _ -> false
    GoForRange h ss -> not (rawMentionsWord recVar h) && Array.all go ss
    GoMutate lhs e -> not (rawMentionsWord recVar lhs) && go e
    other -> allGoExprChildren go other

renameSlowVar :: String -> String -> GoExpr -> GoExpr
renameSlowVar oldV newV = rep
  where
  rep = case _ of
    GoVar v | v == oldV -> GoVar newV
    GoMutate lhs rhs -> GoMutate (if lhs == oldV then newV else lhs) (rep rhs)
    GoAssign lhs rhs -> GoAssign lhs (rep rhs)
    GoIfElse c y n -> GoIfElse (rep c) (map rep y) (map rep n)
    GoBlock ss -> GoBlock (map rep ss)
    GoCall fn args -> GoCall (rep fn) (map rep args)
    GoRaw r -> GoRaw (r { text = String.replaceAll (Pattern oldV) (Replacement newV) r.text })
    other -> other
