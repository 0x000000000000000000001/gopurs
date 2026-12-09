module Gopurs.Opt.Linear.OwnedListLoops.FoldElim
  ( eliminateDeadFoldlAccs
  , fuseOrdMapSingletonInits
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Opt.Linear.OwnedListLoops.Common (exprMentions, isIgnorableBlankUse, parseVarDeclName, stmtsMentionIdent)

type SingletonInitInfo =
  { declIdx :: Int
  , lpName :: String
  , kExpr :: GoExpr
  , vExpr :: GoExpr
  }
isSingletonFnExpr :: GoExpr -> Boolean
isSingletonFnExpr = case _ of
  GoRef (SymbolReference sym) -> sym.name == "Get_Data_Map_Internal_singleton"
  GoRef (LocalReference name) -> name == "Get_Data_Map_Internal_singleton"
  GoVar name -> name == "Get_Data_Map_Internal_singleton"
  GoSelector _ name -> name == "Get_Data_Map_Internal_singleton"
  _ -> false
isPureSingletonKey :: GoExpr -> Boolean
isPureSingletonKey = case _ of
  GoVar _ -> true
  GoInt _ -> true
  _ -> false
isPureSingletonVal :: GoExpr -> Boolean
isPureSingletonVal = case _ of
  GoCall (GoRef (SymbolReference sym)) [] -> sym.name == "Get_Data_Unit_unit"
  GoCall (GoRef (LocalReference name)) [] -> name == "Get_Data_Unit_unit"
  GoCall (GoVar name) [] -> name == "Get_Data_Unit_unit"
  GoCall (GoSelector _ name) [] -> name == "Get_Data_Unit_unit"
  GoInt _ -> true
  GoString _ -> true
  _ -> false
parseOrdMapSingletonDecl :: Int -> GoExpr -> Maybe SingletonInitInfo
parseOrdMapSingletonDecl declIdx = case _ of
  GoMutate lhs (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2")
    [ GoCall fn []
    , GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ kExpr ]
    , vExpr
    ])
    | isSingletonFnExpr fn && isPureSingletonKey kExpr && isPureSingletonVal vExpr -> do
        rest <- String.stripPrefix (Pattern "var ") lhs
        lpName <- String.stripSuffix (Pattern " gopurs_runtime.Value") rest
        Just { declIdx, lpName, kExpr, vExpr }
  _ -> Nothing
fuseOrdMapSingletonInits :: Array GoExpr -> Array GoExpr
fuseOrdMapSingletonInits stmts =
  go 0 stmts
  where
  go :: Int -> Array GoExpr -> Array GoExpr
  go idx cur =
    if idx >= Array.length cur then cur
    else case Array.index cur idx >>= parseOrdMapSingletonDecl idx of
      Nothing -> go (idx + 1) cur
      Just info ->
        case findMatchingTxBlock (idx + 1) info cur of
          Nothing -> go (idx + 1) cur
          Just { blockIdx, newBlock } ->
            let
              cur1 = fromMaybe cur (Array.updateAt idx (rawGo ("var " <> info.lpName <> " gopurs_runtime.Value")) cur)
              cur2 = fromMaybe cur1 (Array.updateAt blockIdx newBlock cur1)
            in
              go (idx + 1) cur2

  findMatchingTxBlock :: Int -> SingletonInitInfo -> Array GoExpr -> Maybe { blockIdx :: Int, newBlock :: GoExpr }
  findMatchingTxBlock i info cur =
    if i >= Array.length cur then Nothing
    else case Array.index cur i of
      Nothing -> Nothing
      Just stmt ->
        case stmt of
          GoAssign txVar (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapBeginInt") [ GoVar x ])
            | x == info.lpName ->
                let
                  afterStmts = Array.drop (i + 1) cur
                  newAssign = GoAssign txVar (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapBeginIntSingleton") [ info.kExpr, info.vExpr ])
                in
                  if stmtsMentionIdent info.lpName afterStmts then Nothing
                  else Just { blockIdx: i, newBlock: newAssign }
          GoBlock inner ->
            case rewriteOrdMapBeginInBlock info inner of
              Just newInner ->
                let afterStmts = Array.drop (i + 1) cur
                in if stmtsMentionIdent info.lpName afterStmts then Nothing
                   else Just { blockIdx: i, newBlock: GoBlock newInner }
              Nothing ->
                if stmtBlocksSingleton info stmt then Nothing
                else findMatchingTxBlock (i + 1) info cur
          _ ->
            if isIgnorableBlankUse info.lpName stmt then findMatchingTxBlock (i + 1) info cur
            else if stmtBlocksSingleton info stmt then Nothing
            else findMatchingTxBlock (i + 1) info cur

  stmtBlocksSingleton :: SingletonInitInfo -> GoExpr -> Boolean
  stmtBlocksSingleton info stmt =
    exprMentions info.lpName stmt || case info.kExpr of
      GoVar kv -> exprMutatesVar kv stmt
      _ -> false

  exprMutatesVar :: String -> GoExpr -> Boolean
  exprMutatesVar v = case _ of
    GoMutate dst _ -> dst == v
    GoBlock inner -> Array.any (exprMutatesVar v) inner
    GoIfElse _ y n -> Array.any (exprMutatesVar v) y || Array.any (exprMutatesVar v) n
    GoFor _ inner -> Array.any (exprMutatesVar v) inner
    GoForRange _ inner -> Array.any (exprMutatesVar v) inner
    _ -> false

  rewriteOrdMapBeginInBlock :: SingletonInitInfo -> Array GoExpr -> Maybe (Array GoExpr)
  rewriteOrdMapBeginInBlock info inner =
    case Array.findIndex isBeginStmt inner of
      Nothing -> Nothing
      Just bi ->
        let before = Array.take bi inner
        in if Array.any (\s -> not (isIgnorableBlankUse info.lpName s) && stmtBlocksSingleton info s) before then Nothing
           else case Array.index inner bi of
             Just (GoAssign txVar _) ->
               let
                 newAssign = GoAssign txVar (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapBeginIntSingleton") [ info.kExpr, info.vExpr ])
               in
                 Array.updateAt bi newAssign inner
             _ -> Nothing
    where
    isBeginStmt :: GoExpr -> Boolean
    isBeginStmt = case _ of
      GoAssign _ (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapBeginInt") [ GoVar x ]) -> x == info.lpName
      _ -> false
type LoopVarDecl =
  { varName :: String
  , loopName :: String
  , declText :: String
  }
parseAnyLoopVarDecl :: GoExpr -> Maybe LoopVarDecl
parseAnyLoopVarDecl = case _ of
  GoRaw { text } -> do
    rest <- String.stripPrefix (Pattern "var ") text
    spIdx <- String.indexOf (Pattern " ") rest
    let varName = String.take spIdx rest
    let afterVar = String.drop (spIdx + 1) rest
    let suffix = " = " <> varName <> "_loop"
    _ <- String.stripSuffix (Pattern suffix) afterVar
    Just { varName, loopName: varName <> "_loop", declText: text }
  _ -> Nothing
isZeroValueExpr :: GoExpr -> Boolean
isZeroValueExpr = case _ of
  GoRaw { text } ->
    let trimmed = String.trim text
    in trimmed == "gopurs_runtime.Value{}"
      || (String.stripSuffix (Pattern "{}") trimmed /= Nothing
          && String.indexOf (Pattern "struct{") trimmed == Just 0)
  GoStructValue _ _ args -> Array.null args
  _ -> false
extractDummySideStmts :: String -> GoExpr -> Maybe (Array GoExpr)
extractDummySideStmts snapVar = case _ of
  e | isZeroValueExpr e -> Just []
  GoRecordFieldAccess (GoVar s) _ | s == snapVar -> Just []
  GoCall (GoFuncLit [] sideStmts retExpr _) [] | isZeroValueExpr retExpr -> Just sideStmts
  GoCall (GoFuncBlock [] bodyStmts _) [] ->
    case Array.last bodyStmts of
      Just (GoReturn retExpr) | isZeroValueExpr retExpr -> Just (Array.dropEnd 1 bodyStmts)
      _ -> Nothing
  _ -> Nothing
type DeadFoldlRewrite =
  { resVar :: String
  , deadVars :: Array LoopVarDecl
  , replacement :: Array GoExpr
  }
tryMatchDeadFoldl :: Map String LoopVarDecl -> GoExpr -> Maybe DeadFoldlRewrite
tryMatchDeadFoldl loopVarMap = case _ of
  GoAssign resVar (GoCall (GoFuncLit [] iifeStmts (GoVar accVar) _) []) ->
    case iifeStmts of
      [ s0@(GoAssign arrValVar _), s1@(GoMutate "_" (GoVar arrValVar2)), GoAssign accVar2 (GoRecordDict (TypeRecord _) initProps), sourceAssign, GoForRange header rangeBody ]
        | arrValVar == arrValVar2 && accVar == accVar2 -> do
            deadVars <- collectDeadInitVars loopVarMap initProps
            rewrittenBody <- rewriteDeadFoldlRangeBody accVar rangeBody
            Just
              { resVar
              , deadVars
              , replacement: [ s0, s1, sourceAssign, GoForRange header rewrittenBody ]
              }
      _ -> Nothing
  _ -> Nothing
collectDeadInitVars :: Map String LoopVarDecl -> Array (Tuple String GoExpr) -> Maybe (Array LoopVarDecl)
collectDeadInitVars loopVarMap props =
  Array.concat <$> traverse checkProp props
  where
  checkProp :: Tuple String GoExpr -> Maybe (Array LoopVarDecl)
  checkProp (Tuple _ e)
    | isZeroValueExpr e = Just []
    | otherwise = case e of
        GoVar v -> case Map.lookup v loopVarMap of
          Just d -> Just [ d ]
          Nothing -> Nothing
        _ -> Nothing
rewriteDeadFoldlRangeBody :: String -> Array GoExpr -> Maybe (Array GoExpr)
rewriteDeadFoldlRangeBody accVar rangeBody = do
  s0 <- Array.index rangeBody 0
  s1 <- Array.index rangeBody 1
  snapVar <- case s0, s1 of
    GoAssign sv (GoVar av), GoMutate "_" (GoVar sv2) | av == accVar && sv == sv2 -> Just sv
    _, _ -> Nothing
  let n = Array.length rangeBody
  if n < 5 then Nothing
  else do
    lastStmt <- Array.index rangeBody (n - 1)
    prevStmt <- Array.index rangeBody (n - 2)
    case lastStmt, prevStmt of
      GoMutate dst (GoVar tmpVar), GoRaw { text: lblText } | dst == accVar -> do
        endLabel <- String.stripSuffix (Pattern ":") lblText
        varDeclIdx <- Array.findIndex (isTmpVarDecl tmpVar) rangeBody
        if varDeclIdx < 2 || varDeclIdx >= n - 2 then Nothing
        else do
          let elemBindStmts = Array.slice 2 varDeclIdx rangeBody
          if stmtsMentionIdent accVar elemBindStmts || stmtsMentionIdent snapVar elemBindStmts || stmtsMentionIdent tmpVar elemBindStmts then Nothing
          else do
            let branchStmts = Array.slice (varDeclIdx + 1) (n - 2) rangeBody
            rewritten <- rewriteDeadBranchStmts false accVar snapVar tmpVar endLabel branchStmts
            Just (elemBindStmts <> rewritten)
      _, _ -> Nothing
  where
  isTmpVarDecl :: String -> GoExpr -> Boolean
  isTmpVarDecl tmpVar = case _ of
    GoRaw { text } -> parseVarDeclName text == Just tmpVar
    _ -> false
rewriteDeadBranchStmts :: Boolean -> String -> String -> String -> String -> Array GoExpr -> Maybe (Array GoExpr)
rewriteDeadBranchStmts inNestedLoop accVar snapVar tmpVar endLabel xs =
  go 0 []
  where
  gotoText = "goto " <> endLabel
  mentionsAny :: GoExpr -> Boolean
  mentionsAny e = exprMentions accVar e || exprMentions snapVar e || exprMentions tmpVar e

  isGotoAt :: Int -> Boolean
  isGotoAt i = case Array.index xs i of
    Just (GoRaw { text }) -> text == gotoText
    _ -> false

  go :: Int -> Array GoExpr -> Maybe (Array GoExpr)
  go i acc =
    if i >= Array.length xs then Just acc
    else case Array.index xs i of
      Nothing -> Just acc
      Just stmt -> case stmt of
        GoMutate t (GoVar s) | t == tmpVar && s == snapVar ->
          if isGotoAt (i + 1) then
            if inNestedLoop then Nothing
            else go (i + 2) (Array.snoc acc (rawGo "continue"))
          else
            go (i + 1) acc
        GoMutate t (GoRecordDict _ props) | t == tmpVar -> do
          sideLists <- traverse (\(Tuple _ pe) -> extractDummySideStmts snapVar pe) props
          let sides = Array.concat sideLists
          if Array.any mentionsAny sides then Nothing
          else if isGotoAt (i + 1) then
            if inNestedLoop then Nothing
            else go (i + 2) (acc <> sides <> [ rawGo "continue" ])
          else
            go (i + 1) (acc <> sides)
        GoRaw { text } | text == gotoText ->
          if inNestedLoop then Nothing
          else go (i + 1) (Array.snoc acc (rawGo "continue"))
        GoRaw { text } | text == "{" || text == "}" ->
          go (i + 1) (Array.snoc acc stmt)
        GoIfElse c y n ->
          if mentionsAny c then Nothing
          else do
            y' <- rewriteDeadBranchStmts inNestedLoop accVar snapVar tmpVar endLabel y
            n' <- rewriteDeadBranchStmts inNestedLoop accVar snapVar tmpVar endLabel n
            go (i + 1) (Array.snoc acc (GoIfElse c y' n'))
        GoBlock inner -> do
          inner' <- rewriteDeadBranchStmts inNestedLoop accVar snapVar tmpVar endLabel inner
          go (i + 1) (Array.snoc acc (GoBlock inner'))
        GoFor lbl inner -> do
          inner' <- rewriteDeadBranchStmts true accVar snapVar tmpVar endLabel inner
          go (i + 1) (Array.snoc acc (GoFor lbl inner'))
        GoForRange hdr inner -> do
          inner' <- rewriteDeadBranchStmts true accVar snapVar tmpVar endLabel inner
          go (i + 1) (Array.snoc acc (GoForRange hdr inner'))
        other ->
          if mentionsAny other then Nothing
          else go (i + 1) (Array.snoc acc other)
eliminateDeadFoldlAccs :: Array GoExpr -> Array GoExpr
eliminateDeadFoldlAccs stmts =
  let
    loopDecls = Array.mapMaybe parseAnyLoopVarDecl (Array.take 24 stmts)
    loopVarMap = Map.fromFoldable (map (\d -> Tuple d.varName d) loopDecls)
    candidates = findDeadFoldls loopVarMap stmts
  in
    foldl tryApplyDeadFoldl stmts candidates
  where
  findDeadFoldls :: Map String LoopVarDecl -> Array GoExpr -> Array DeadFoldlRewrite
  findDeadFoldls loopVarMap xs = Array.concatMap goS xs
    where
    goS :: GoExpr -> Array DeadFoldlRewrite
    goS s = case tryMatchDeadFoldl loopVarMap s of
      Just rw -> [ rw ]
      Nothing -> case s of
        GoBlock inner -> findDeadFoldls loopVarMap inner
        GoIfElse _ y n -> findDeadFoldls loopVarMap y <> findDeadFoldls loopVarMap n
        _ -> []

  tryApplyDeadFoldl :: Array GoExpr -> DeadFoldlRewrite -> Array GoExpr
  tryApplyDeadFoldl cur rw =
    let
      deadVarNames = Set.fromFoldable (map _.varName rw.deadVars)
      deadLoopNames = Set.fromFoldable (map _.loopName rw.deadVars)
      deadDeclTexts = Set.fromFoldable (map _.declText rw.deadVars)

      stripStmts :: Array GoExpr -> Array GoExpr
      stripStmts xs = Array.concatMap stripStmt xs

      stripStmt :: GoExpr -> Array GoExpr
      stripStmt s = case s of
        GoAssign rv _ | rv == rw.resVar -> rw.replacement
        GoMutate lp (GoRecordFieldAccess (GoVar rv) _)
          | rv == rw.resVar && Set.member lp deadLoopNames -> []
        GoMutate "_" (GoVar x)
          | x == rw.resVar || Set.member x deadVarNames || Set.member x deadLoopNames -> []
        GoRaw { text }
          | Set.member text deadDeclTexts -> []
          | isDeadBlank text -> []
        GoBlock inner -> [ GoBlock (stripStmts inner) ]
        GoIfElse c y n -> [ GoIfElse c (stripStmts y) (stripStmts n) ]
        other -> [ other ]

      isDeadBlank :: String -> Boolean
      isDeadBlank text = case String.stripPrefix (Pattern "_ = ") text of
        Just name -> name == rw.resVar || Set.member name deadVarNames || Set.member name deadLoopNames
        Nothing -> false

      rewritten = stripStmts cur
      checkNames = Array.cons rw.resVar (Array.concatMap (\d -> [ d.varName, d.loopName ]) rw.deadVars)
      allDead = Array.all (\nm -> not (stmtsMentionIdent nm rewritten)) checkNames
    in
      if allDead then rewritten else cur
