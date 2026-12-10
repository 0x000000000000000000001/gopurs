module Gopurs.Opt.Linear.OwnedListLoops.Common
  ( AsciiHoistResult
  , ConsStructCatalog
  , IterVar
  , NilInitInfo
  , applyOwnedReverse
  , collectConsStructCatalog
  , containsIdent
  , defaultConsStructCatalog
  , exprMentions
  , extractConsElemType
  , isIgnorableBlankUse
  , isListReverseSym
  , isNilConsExpr
  , isSimpleIdent
  , parseIterBinding
  , parseNilLoopInit
  , parseVarDeclName
  , prependStmts
  , stmtsMentionIdent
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
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..))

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
    GoCall fn args -> go fn || Array.any go args
    GoTypeApply fn _ -> go fn
    GoSelector e _ -> go e
    GoBlock inner -> Array.any go inner
    GoReturn e -> go e
    GoAssign k e -> k == name || go e
    GoMutate k e -> containsIdent name k || go e
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoFor _ inner -> Array.any go inner
    GoForRange h inner -> containsIdent name h || Array.any go inner
    GoFuncBlock _ body _ -> Array.any go body
    GoFuncLit _ body ret _ -> Array.any go body || go ret
    GoConstructor _ _ _ args -> Array.any go args
    GoConstructorDict _ args -> Array.any go args
    GoConstructorAccess e _ _ _ _ -> go e
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoStructValue _ _ args -> Array.any go args
    GoRecordDict _ props -> Array.any (go <<< snd) props
    GoRecordUpdateNative _ orig props -> go orig || Array.any (go <<< snd) props
    GoRecordUpdateDict orig props -> go orig || Array.any (go <<< snd) props
    GoRecordUpdateStatic orig _ u1 u2 -> go orig || Array.any (go <<< snd) u1 || Array.any (go <<< snd) u2
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ e -> go e
    GoTypeAssertion e _ -> go e
    GoIndex e i -> go e || go i
    GoIIFE k b body -> k == name || go b || go body
    GoLetRec binds body -> Array.any (go <<< snd) binds || go body
    GoBranch bs d -> Array.any (\(Tuple c b) -> go c || go b) bs || go d
    _ -> false
containsIdent :: String -> String -> Boolean
containsIdent name text = go 0
  where
  nLen = String.length name
  tLen = String.length text
  pat = Pattern name
  go pos =
    if pos >= tLen then false
    else case String.indexOf pat (String.drop pos text) of
      Nothing -> false
      Just rel ->
        let
          start = pos + rel
          end = start + nLen
          leftOk = start == 0 || not (isIdentChar (String.take 1 (String.drop (start - 1) text)))
          rightOk = end >= tLen || not (isIdentChar (String.take 1 (String.drop end text)))
        in
          if leftOk && rightOk then true
          else go (start + 1)
isIdentChar :: String -> Boolean
isIdentChar ch =
  (ch >= "a" && ch <= "z")
    || (ch >= "A" && ch <= "Z")
    || (ch >= "0" && ch <= "9")
    || ch == "_"
isSimpleIdent :: String -> Boolean
isSimpleIdent s =
  String.length s > 0 && Array.all isIdentChar (String.split (Pattern "") s)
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
