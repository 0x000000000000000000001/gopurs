module Gopurs.Opt.Linear.OwnedListLoops.Common
  ( AsciiHoistResult
  , ConsStructCatalog
  , IterVar
  , NilInitInfo
  , applyOwnedReverse
  , collectConsStructCatalog
  , deadStripUnusedLocalClosures
  , defaultConsStructCatalog
  , exprMentions
  , extractConsElemType
  , isDiscardOf
  , isIgnorableBlankUse
  , isListReverseSym
  , isLocalFuncDefOf
  , isNilConsExpr
  , parseIterBinding
  , parseLocalFuncDeclName
  , parseNilLoopInit
  , parseVarDeclName
  , prependStmts
  , stmtsMentionIdent
  , stripUnusedRawLabels
  , suffixAllLocalLabels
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
import Data.String.CodeUnits as SCU
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Ast.Walk (anyGoExprChild, containsIdent, isSimpleIdent, mapGoExprChildren)

type ConsStructCatalog =
  { mono :: Map String { ctorName :: String, elemTyStr :: String }
  , poly :: Array { prefix :: String, ctorName :: String }
  }

defaultConsStructCatalog :: ConsStructCatalog
defaultConsStructCatalog =
  { mono: Map.empty
  , poly: [ { prefix: "*Constructor_Data_List_Types_Cons[", ctorName: "Constructor_Data_List_Types_Cons" } ]
  }

collectConsStructCatalog :: Array GoDecl -> ConsStructCatalog
collectConsStructCatalog = foldl step defaultConsStructCatalog
  where
  step cat = case _ of
    GoStructDecl { name, typeParams, fields } ->
      let
        payloadFields = case Array.uncons fields of
          Just { head: Tuple "Rc" _, tail } -> tail
          _ -> fields
      in case typeParams, payloadFields of
        [], [ Tuple "V0" elemTy, Tuple "V1" tailTy ]
          | goTypeToStr tailTy == "*" <> name.name ->
              cat { mono = Map.insert ("*" <> name.name) { ctorName: name.name, elemTyStr: goTypeToStr elemTy } cat.mono }
        [ Tuple tp _ ], [ Tuple "V0" (TypeGenericParam tp'), Tuple "V1" tailTy ]
          | tp == tp' && goTypeToStr tailTy == "*" <> name.name <> "[" <> tp <> "]" ->
              cat { poly = Array.snoc cat.poly { prefix: "*" <> name.name <> "[", ctorName: name.name } }
        _, _ -> cat
    _ -> cat

matchConsPtrType :: ConsStructCatalog -> String -> Maybe { ctorName :: String, elemTyStr :: String }
matchConsPtrType cat tyStr = case Map.lookup tyStr cat.mono of
  Just info -> Just info
  Nothing -> Array.findMap
    (\entry -> do
      inner <- String.stripPrefix (Pattern entry.prefix) tyStr
      elemTyStr <- String.stripSuffix (Pattern "]") inner
      Just { ctorName: entry.ctorName, elemTyStr })
    cat.poly

type AsciiHoistResult =
  { hoistParams :: Array String
  , knownAscii :: Map String String
  , preamble :: Array GoExpr
  , bodyNoPreamble :: GoExpr
  }

prependStmts :: Array GoExpr -> GoExpr -> GoExpr
prependStmts prefix = case _ of
  GoBlock stmts -> GoBlock (prefix <> stmts)
  other -> GoBlock (prefix <> [ other ])

type NilInitInfo = { consPtrTyStr :: String }

parseVarDeclName :: String -> Maybe String
parseVarDeclName lhs = do
  rest <- String.stripPrefix (Pattern "var ") lhs
  idx <- String.indexOf (Pattern " ") rest
  Just (String.take idx rest)

parseNilLoopInit :: ConsStructCatalog -> String -> GoExpr -> Maybe (Tuple String NilInitInfo)
parseNilLoopInit consCatalog lhs rhs = do
  rest <- String.stripPrefix (Pattern "var ") lhs
  idx <- String.indexOf (Pattern " ") rest
  let lpName = String.take idx rest
  let tyStr = String.trim (String.drop (idx + 1) rest)
  _ <- String.stripSuffix (Pattern "_loop") lpName
  _ <- matchConsPtrType consCatalog tyStr
  if isNilPtrExpr tyStr rhs then
    Just (Tuple lpName { consPtrTyStr: tyStr })
  else
    Nothing

isNilPtrExpr :: String -> GoExpr -> Boolean
isNilPtrExpr tyStr = case _ of
  GoRaw { text } ->
    text == "nil" || text == "(" <> tyStr <> ")(nil)"
  _ -> false

isNilConsExpr :: GoExpr -> Boolean
isNilConsExpr = case _ of
  GoRaw { text } ->
    text == "nil"
      || (String.indexOf (Pattern "(*Constructor_Data_List_Types_Cons[") text == Just 0
          && String.stripSuffix (Pattern ")(nil)") text /= Nothing)
  _ -> false

extractConsElemType :: String -> Maybe String
extractConsElemType tyStr = do
  inner <- String.stripPrefix (Pattern "*Constructor_Data_List_Types_Cons[") tyStr
  String.stripSuffix (Pattern "]") inner

type IterVar =
  { varName :: String
  , loopName :: String
  , consPtrTyStr :: String
  , consCtorName :: String
  , elemTyStr :: String
  }

parseIterBinding :: ConsStructCatalog -> GoExpr -> Maybe IterVar
parseIterBinding consCatalog = case _ of
  GoRaw { text } -> do
    rest <- String.stripPrefix (Pattern "var ") text
    spIdx <- String.indexOf (Pattern " ") rest
    let varName = String.take spIdx rest
    let afterVar = String.drop (spIdx + 1) rest
    let suffix = " = " <> varName <> "_loop"
    tyStr <- String.stripSuffix (Pattern suffix) afterVar
    { ctorName, elemTyStr } <- matchConsPtrType consCatalog tyStr
    Just { varName, loopName: varName <> "_loop", consPtrTyStr: tyStr, consCtorName: ctorName, elemTyStr }
  _ -> Nothing

applyOwnedReverse :: Map String NilInitInfo -> String -> Array GoExpr -> IterVar -> Array GoExpr
applyOwnedReverse nilInits label stmts iv =
  if iv.consCtorName /= "Constructor_Data_List_Types_Cons" then stmts
  else case Map.lookup iv.loopName nilInits of
    Nothing -> stmts
    Just _ ->
      if isOwnedConsAcc label iv stmts && hasReverseCall iv.varName stmts then
        rewriteReverseCalls iv stmts
      else
        stmts

isOwnedConsAcc :: String -> IterVar -> Array GoExpr -> Boolean
isOwnedConsAcc label iv stmts =
  let
    v = iv.varName
    lp = iv.loopName
    iterDeclText = "var " <> v <> " " <> iv.consPtrTyStr <> " = " <> lp
    iterUseText = "_ = " <> v
    loopUseText = "_ = " <> lp

    checkStmts :: Boolean -> Array GoExpr -> Boolean
    checkStmts canContinue xs =
      let
        canReachLaterContinue i =
          goTail (Array.drop (i + 1) xs)
        goTail tail = case Array.uncons tail of
          Nothing -> canContinue
          Just { head, tail: rest } ->
            if isUnconditionalExit head then false
            else if exprHasContinue label head then true
            else goTail rest
      in
        Array.all identity (Array.mapWithIndex (\i s -> checkStmt (canReachLaterContinue i) s) xs)

    isUnconditionalExit = case _ of
      GoReturn _ -> true
      GoRaw { text } -> String.indexOf (Pattern "goto ") (String.trim text) == Just 0
      _ -> false

    checkStmt :: Boolean -> GoExpr -> Boolean
    checkStmt canContinue = case _ of
      GoRaw { text } ->
        text == iterDeclText || text == iterUseText || text == loopUseText
          || (not (containsIdent v text) && not (containsIdent lp text))
      GoMutate target rhs | target == lp ->
        isValidAccUpdate rhs
      GoMutate target rhs ->
        not (containsIdent v target) && not (containsIdent lp target) && checkExpr canContinue rhs
      GoAssign target rhs ->
        target /= v && target /= lp && checkExpr canContinue rhs
      GoReturn rhs ->
        -- Return exits the function immediately, so acc is dead after reverse.
        checkExpr false rhs
      GoBlock inner ->
        checkStmts canContinue inner
      GoIfElse cond yes no ->
        not (exprMentions v cond) && not (exprMentions lp cond)
          && checkStmts canContinue yes
          && checkStmts canContinue no
      GoForRange header inner ->
        not (containsIdent v header) && not (containsIdent lp header)
          && checkStmts true inner
      GoFor _ inner ->
        not (stmtsMentionIdent v inner) && not (stmtsMentionIdent lp inner)
      other ->
        not (exprMentions v other) && not (exprMentions lp other)

    isValidAccUpdate = case _ of
      GoVar x -> x == v
      GoConstructor _ sym _ [ headExpr, GoVar tailVar ]
        | sym.name == "Constructor_Data_List_Types_Cons" && tailVar == v ->
            not (exprMentions v headExpr) && not (exprMentions lp headExpr)
      _ -> false

    checkExpr :: Boolean -> GoExpr -> Boolean
    checkExpr canContinue e = case e of
      GoCall (GoRef (SymbolReference sym)) [ GoVar arg ]
        | arg == v && isListReverseSym sym.name ->
            not canContinue
      _ -> not (exprMentions v e) && not (exprMentions lp e)
  in
    checkStmts false stmts

isListReverseSym :: String -> Boolean
isListReverseSym name = String.contains (Pattern "___gopurs_list_reverse_") name

hasReverseCall :: String -> Array GoExpr -> Boolean
hasReverseCall v = Array.any go
  where
  go = case _ of
    GoCall (GoRef (SymbolReference sym)) [ GoVar arg ] | arg == v && isListReverseSym sym.name -> true
    GoBlock inner -> Array.any go inner
    GoIfElse _ y n -> Array.any go y || Array.any go n
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    _ -> false

rewriteReverseCalls :: IterVar -> Array GoExpr -> Array GoExpr
rewriteReverseCalls iv = map go
  where
  v = iv.varName
  ty = iv.consPtrTyStr
  inPlaceRev = rawGo
    ("func(_cur " <> ty <> ") " <> ty <> " {\n"
      <> "var _prev " <> ty <> "\n"
      <> "for _cur != nil {\n"
      <> "_next := _cur.V1\n"
      <> "_cur.V1 = _prev\n"
      <> "_prev = _cur\n"
      <> "_cur = _next\n"
      <> "}\n"
      <> "return _prev\n"
      <> "}(" <> v <> ")")
  go = case _ of
    GoCall (GoRef (SymbolReference sym)) [ GoVar arg ] | arg == v && isListReverseSym sym.name ->
      inPlaceRev
    GoBlock inner -> GoBlock (map go inner)
    GoIfElse c y n -> GoIfElse c (map go y) (map go n)
    GoReturn e -> GoReturn (go e)
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    other -> other

exprHasContinue :: String -> GoExpr -> Boolean
exprHasContinue label = go
  where
  needle = Pattern ("continue " <> label)
  go = case _ of
    GoContinue target -> target == label
    GoBlock inner -> Array.any go inner
    GoIfElse _ y n -> Array.any go y || Array.any go n
    GoFor _ inner -> Array.any go inner
    GoForRange _ inner -> Array.any go inner
    GoRaw { text } -> String.contains needle text
    _ -> false

stmtsMentionIdent :: String -> Array GoExpr -> Boolean
stmtsMentionIdent name = Array.any (exprMentions name)

exprMentions :: String -> GoExpr -> Boolean
exprMentions name = go
  where
  go = case _ of
    GoVar v -> v == name
    GoRef (LocalReference v) -> v == name
    GoRaw { text } -> containsIdent name text
    GoAssign k e -> k == name || go e
    GoMutate k e -> containsIdent name k || go e
    GoForRange h inner -> containsIdent name h || Array.any go inner
    GoIIFE k b body -> k == name || go b || go body
    other -> anyGoExprChild go other

isIgnorableBlankUse :: String -> GoExpr -> Boolean
isIgnorableBlankUse name = case _ of
  GoRaw { text } -> text == "_ = " <> name
  GoMutate "_" (GoVar x) -> x == name
  _ -> false

parseLocalLabelDecl :: String -> Maybe String
parseLocalLabelDecl text =
  let
    t = String.trim text
    isPlainLbl lbl =
      lbl /= "" && lbl /= "default"
        && not (String.contains (Pattern " ") lbl)
        && not (String.contains (Pattern "\t") lbl)
        && not (String.contains (Pattern "\n") lbl)
  in case String.stripSuffix (Pattern ": ;") t of
    Just lbl | isPlainLbl lbl -> Just lbl
    _ -> case String.stripSuffix (Pattern ":;") t of
      Just lbl | isPlainLbl lbl -> Just lbl
      _ -> case String.stripSuffix (Pattern ":") t of
        Just lbl | isPlainLbl lbl -> Just lbl
        _ -> Nothing

collectDefinedLocalLabels :: GoExpr -> Set String
collectDefinedLocalLabels = go Set.empty
  where
  go acc = case _ of
    GoFor lbl ss ->
      let acc1 = if lbl == "" then acc else Set.insert lbl acc
      in foldl go acc1 ss
    GoRaw { text } -> case parseLocalLabelDecl text of
      Just lbl -> Set.insert lbl acc
      Nothing -> acc
    GoBlock ss -> foldl go acc ss
    GoForRange _ ss -> foldl go acc ss
    GoIfElse _ y n -> foldl go (foldl go acc y) n
    GoAssign _ e -> go acc e
    GoMutate _ e -> go acc e
    GoReturn e -> go acc e
    GoCall fn args -> foldl go (go acc fn) args
    -- Closures have their own Go label scope; do not descend into them.
    GoFuncBlock _ _ _ -> acc
    GoFuncLit _ _ _ _ -> acc
    _ -> acc

renameDefinedLocalLabels :: Set String -> String -> GoExpr -> GoExpr
renameDefinedLocalLabels labels suffix =
  if Set.isEmpty labels then identity else go
  where
  ren lbl = if Set.member lbl labels then lbl <> suffix else lbl

  rewriteRaw text =
    let t = String.trim text
    in case String.stripSuffix (Pattern ": ;") t of
      Just lbl | Set.member lbl labels -> lbl <> suffix <> ": ;"
      _ -> case String.stripSuffix (Pattern ":;") t of
        Just lbl | Set.member lbl labels -> lbl <> suffix <> ":;"
        _ -> case String.stripSuffix (Pattern ":") t of
          Just lbl | Set.member lbl labels -> lbl <> suffix <> ":"
          _ -> case String.stripPrefix (Pattern "goto ") t of
            Just lbl | Set.member lbl labels -> "goto " <> lbl <> suffix
            _ -> case String.stripPrefix (Pattern "continue ") t of
              Just lbl | Set.member lbl labels -> "continue " <> lbl <> suffix
              _ -> case String.stripPrefix (Pattern "break ") t of
                Just lbl | Set.member lbl labels -> "break " <> lbl <> suffix
                _ -> case String.stripPrefix (Pattern "if false { continue ") t >>= String.stripSuffix (Pattern " }") of
                  Just lbl | Set.member lbl labels -> "if false { continue " <> lbl <> suffix <> " }"
                  _ -> text

  go = case _ of
    GoFor lbl ss -> GoFor (ren lbl) (map go ss)
    GoContinue lbl -> GoContinue (ren lbl)
    GoRaw rec -> GoRaw (rec { text = rewriteRaw rec.text })
    GoBlock ss -> GoBlock (map go ss)
    GoForRange hdr ss -> GoForRange hdr (map go ss)
    GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    GoReturn e -> GoReturn (go e)
    GoCall fn args -> GoCall (go fn) (map go args)
    -- Closures have their own Go label scope; do not rename labels inside them.
    GoFuncBlock ps ss rt -> GoFuncBlock ps ss rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps ss ret rt
    other -> other

suffixAllLocalLabels :: String -> GoExpr -> GoExpr
suffixAllLocalLabels suffix expr = renameDefinedLocalLabels (collectDefinedLocalLabels expr) suffix expr

isSingleTypeExpr :: String -> Boolean
isSingleTypeExpr rest = go 0 0
  where
  len = SCU.length rest
  go i depth
    | i >= len = depth == 0 && len > 0
    | otherwise = case SCU.charAt i rest of
        Just '{' -> go (i + 1) (depth + 1)
        Just '}' -> if depth == 0 then false else go (i + 1) (depth - 1)
        Just '\n' -> if depth == 0 then false else go (i + 1) depth
        Just ';' -> if depth == 0 then false else go (i + 1) depth
        _ -> go (i + 1) depth

parseLocalFuncDeclName :: GoExpr -> Maybe String
parseLocalFuncDeclName = case _ of
  GoRaw { text } -> do
    rest <- String.stripPrefix (Pattern "var ") (String.trim text)
    if String.contains (Pattern "=") rest then Nothing else pure unit
    idx <- String.indexOf (Pattern " func(") rest
    let name = String.take idx rest
        tyPart = String.trim (String.drop (idx + 1) rest)
    if isSimpleIdent name && isSingleTypeExpr tyPart then Just name else Nothing
  _ -> Nothing

isDiscardOf :: String -> GoExpr -> Boolean
isDiscardOf name = case _ of
  GoMutate "_" (GoVar v) -> v == name
  GoRaw { text, imports } | Array.null imports ->
    String.trim text == ("_ = " <> name)
  _ -> false

isLocalFuncDefOf :: String -> GoExpr -> Boolean
isLocalFuncDefOf name = case _ of
  GoMutate k (GoFuncBlock _ _ _) -> k == name
  GoAssign k (GoFuncBlock _ _ _) -> k == name
  _ -> false

parseLocalVarDeclName :: GoExpr -> Maybe String
parseLocalVarDeclName = case _ of
  GoRaw { text } ->
    let t = String.trim text
    in case String.stripPrefix (Pattern "var ") t of
      Just rest | not (String.contains (Pattern "=") rest) ->
        case String.indexOf (Pattern " ") rest of
          Just idx ->
            let name = String.take idx rest
                tyPart = String.trim (String.drop (idx + 1) rest)
            in if isSimpleIdent name && isSingleTypeExpr tyPart then Just name else Nothing
          Nothing -> Nothing
      _ -> Nothing
  _ -> Nothing

deadStripUnusedLocalClosures :: Array GoExpr -> Array GoExpr
deadStripUnusedLocalClosures stmts =
  let
    funcCandidates = Array.mapMaybe parseLocalFuncDeclName stmts
    unusedFuncs = Set.fromFoldable $ Array.filter (\f ->
      let otherStmts = Array.filter
            (\s -> parseLocalFuncDeclName s /= Just f && not (isDiscardOf f s) && not (isLocalFuncDefOf f s))
            stmts
      in not (Array.any (exprMentions f) otherStmts)) funcCandidates
    plainVarCandidates = Array.mapMaybe (\s ->
      if parseLocalFuncDeclName s /= Nothing then Nothing
      else parseLocalVarDeclName s) stmts
    unusedVars = Set.fromFoldable $ Array.filter (\v ->
      let otherStmts = Array.filter
            (\s -> parseLocalVarDeclName s /= Just v && not (isDiscardOf v s))
            stmts
      in not (Array.any (exprMentions v) otherStmts)) plainVarCandidates
  in
    if Set.isEmpty unusedFuncs && Set.isEmpty unusedVars then stmts
    else
      let
        filtered = Array.filter
          (\s ->
            case parseLocalFuncDeclName s of
              Just f | Set.member f unusedFuncs -> false
              _ -> case parseLocalVarDeclName s of
                Just v | Set.member v unusedVars -> false
                _ ->
                  not (Array.any (\f -> isDiscardOf f s || isLocalFuncDefOf f s) (Array.fromFoldable unusedFuncs))
                  && not (Array.any (\v -> isDiscardOf v s) (Array.fromFoldable unusedVars)))
          stmts
      in deadStripUnusedLocalClosures filtered

parseStandaloneRawLabel :: GoExpr -> Maybe String
parseStandaloneRawLabel = case _ of
  GoRaw { text, imports } | Array.null imports ->
    let t = String.trim text
        mbLbl = case String.stripSuffix (Pattern ": ;") t of
          Just l -> Just (String.trim l)
          Nothing -> case String.stripSuffix (Pattern ":") t of
            Just l -> Just (String.trim l)
            Nothing -> Nothing
    in case mbLbl of
      Just l | isSimpleIdent l && l /= "default" -> Just l
      _ -> Nothing
  _ -> Nothing

collectReferencedJumpLabels :: GoExpr -> Set String
collectReferencedJumpLabels = go Set.empty
  where
  addRawText acc text =
    let
      parts = String.split (Pattern "\n") text
      step a line =
        let t = String.trim line
        in foldl (\s kw -> case String.indexOf (Pattern kw) t of
              Just idx ->
                let rest = String.trim (String.drop (idx + String.length kw) t)
                    tok = takeIdent rest
                in if tok == "" then s else Set.insert tok s
              Nothing -> s) a [ "goto ", "continue ", "break " ]
    in foldl step acc parts

  takeIdent s = goId 0 ""
    where
    chars = SCU.toCharArray s
    n = Array.length chars
    isId c = (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
    goId i cur
      | i >= n = cur
      | otherwise = case Array.index chars i of
          Just c | isId c -> goId (i + 1) (cur <> SCU.singleton c)
          _ -> cur

  go acc = case _ of
    GoContinue lbl -> if lbl == "" then acc else Set.insert lbl acc
    GoRaw { text } -> addRawText acc text
    GoBlock ss -> foldl go acc ss
    GoFor _ ss -> foldl go acc ss
    GoForRange _ ss -> foldl go acc ss
    GoIfElse c y n -> foldl go (foldl go (go acc c) y) n
    GoAssign _ e -> go acc e
    GoMutate _ e -> go acc e
    GoReturn e -> go acc e
    GoCall fn args -> foldl go (go acc fn) args
    GoTypeApply fn _ -> go acc fn
    GoSelector e _ -> go acc e
    GoFuncBlock _ ss _ -> foldl go acc ss
    GoFuncLit _ ss ret _ -> go (foldl go acc ss) ret
    GoBinOp _ l r -> go (go acc l) r
    GoPrefixOp _ e -> go acc e
    GoIndex e i -> go (go acc e) i
    GoStructValue _ _ args -> foldl go acc args
    GoConstructor _ _ _ args -> foldl go acc args
    GoRecordDict _ ps -> foldl (\a (Tuple _ e) -> go a e) acc ps
    GoRecordUpdateNative _ o ps -> foldl (\a (Tuple _ e) -> go a e) (go acc o) ps
    GoIIFE _ b body -> go (go acc b) body
    GoLetRec bs body -> go (foldl (\a (Tuple _ e) -> go a e) acc bs) body
    _ -> acc

stripUnusedRawLabels :: GoExpr -> GoExpr
stripUnusedRawLabels root =
  let
    used = collectReferencedJumpLabels root
    rwStmts = Array.mapMaybe (\s -> case parseStandaloneRawLabel s of
      Just lbl | not (Set.member lbl used) -> Nothing
      _ -> Just (rw s))
    rw = case _ of
      GoBlock ss -> GoBlock (rwStmts ss)
      GoFor lbl ss -> GoFor lbl (rwStmts ss)
      GoForRange hdr ss -> GoForRange hdr (rwStmts ss)
      GoIfElse c y n -> GoIfElse (rw c) (rwStmts y) (rwStmts n)
      GoFuncBlock ps ss rt -> GoFuncBlock ps (rwStmts ss) rt
      GoFuncLit ps ss ret rt -> GoFuncLit ps (rwStmts ss) (rw ret) rt
      other -> mapGoExprChildren rw other
  in rw root
