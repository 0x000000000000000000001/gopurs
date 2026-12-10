module Gopurs.Opt.Linear.LinearRecordState
  ( optimizeDecls
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as CU
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo, recordFieldName)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass

-- | Module-level fail-closed linear record-state pointer promotion.
-- |
-- | When a pure loop (`GoFor` / `GoForRange`) linearly updates a large closed-record
-- | accumulator (`>= 3` fields) via `acc = Step(args..., acc, ...)`, and `Step`
-- | (and any module-local tail callees it delegates to) never lets the record
-- | parameter escape whole and only returns the parameter unchanged, updated via
-- | `GoRecordUpdateNative` / `GoRecordDict`, or via tail-call to another eligible
-- | helper, this pass synthesizes `Step___gopurs_mut(args..., st *GRec, ...)`
-- | mutating only modified fields in place and rewrites the loop call site to
-- | `Step___gopurs_mut(args..., &acc, ...)`.
-- |
-- | Soundness invariants:
-- |   1. All update RHS expressions are evaluated into local temps BEFORE writing
-- |      any field of `*st`, preserving exact pre-update read semantics.
-- |   2. Only linear overwriting call sites (`acc = F(..., acc, ...)`) where `acc`
-- |      is a plain local variable not mentioned in any other argument and not
-- |      aliased by `&acc` elsewhere in the enclosing function are rewritten.
-- |   3. Any escape of the record parameter whole (closure capture, non-tail call,
-- |      container store, mutation, or opaque raw Go) fails closed.

type EligibleInfo =
  { paramIdx :: Int
  , recVar :: String
  , recTy :: GoType
  , mbRetTmp :: Maybe String
  , loopAlias :: Maybe String
  }

type FnRec =
  { name :: GoSymbol
  , params :: Array (Tuple String GoType)
  , result :: GoType
  , body :: GoExpr
  }

normField :: String -> String
normField f =
  if String.indexOf (Pattern "P_") f == Just 0 then f
  else recordFieldName f

isSimpleIdent :: String -> Boolean
isSimpleIdent s =
  let n = CU.length s
  in n > 0 && go 0
  where
  isCh i c =
    (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' || (i > 0 && c >= '0' && c <= '9')
  go i
    | i >= CU.length s = true
    | otherwise = case CU.charAt i s of
        Just c | isCh i c -> go (i + 1)
        _ -> false

containsIdent :: String -> String -> Boolean
containsIdent needle haystack =
  let
    nLen = CU.length needle
    hLen = CU.length haystack
    isIdCh c =
      (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
    go pos
      | pos + nLen > hLen = false
      | CU.take nLen (CU.drop pos haystack) == needle =
          let
            beforeOk = pos == 0 || case CU.charAt (pos - 1) haystack of
              Just c -> not (isIdCh c)
              Nothing -> true
            afterOk = case CU.charAt (pos + nLen) haystack of
              Just c -> not (isIdCh c)
              Nothing -> true
          in if beforeOk && afterOk then true else go (pos + 1)
      | otherwise = go (pos + 1)
  in if nLen == 0 then false else go 0

-- Every occurrence of `v` in raw Go text must be a field read `v.P_...` (never whole `v`).
rawOnlyFieldReads :: String -> String -> Boolean
rawOnlyFieldReads v text =
  let
    t = String.trim text
  in
    if t == ("_ = " <> v) then true
    else
      let
        vLen = CU.length v
        tLen = CU.length text
        isIdCh c =
          (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
        go pos
          | pos + vLen > tLen = true
          | CU.take vLen (CU.drop pos text) == v =
              let
                beforeOk = pos == 0 || case CU.charAt (pos - 1) text of
                  Just c -> not (isIdCh c)
                  Nothing -> true
                afterOk = case CU.charAt (pos + vLen) text of
                  Just c -> not (isIdCh c)
                  Nothing -> true
              in
                if beforeOk && afterOk then
                  let suffix = CU.drop (pos + vLen) text
                  in
                    if CU.take 3 suffix == ".P_" then go (pos + vLen + 3)
                    else false
                else go (pos + 1)
          | otherwise = go (pos + 1)
      in go 0

isRuntimeFailExpr :: GoExpr -> Boolean
isRuntimeFailExpr = case _ of
  GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "Fail") _) _ -> true
  GoCall (GoSelector (GoVar "gopurs_runtime") "Fail") _ -> true
  GoRaw r -> String.indexOf (Pattern "gopurs_runtime.Fail") (String.trim r.text) == Just 0
  _ -> false

-- Detect if `body` is a `GoBlock` ending with `GoReturn (GoVar tmp)` where `tmp`
-- is declared uninitialized (`var tmp ...`) and never read anywhere else.
detectRetTmp :: GoExpr -> Maybe String
detectRetTmp = case _ of
  GoBlock stmts -> case Array.unsnoc stmts of
    Just { init, last: GoReturn (GoVar tmp) }
      | isSimpleIdent tmp
      , hasUninitializedDecl tmp init
      , Array.all (noReadOfTmp tmp) init ->
          Just tmp
    _ -> Nothing
  _ -> Nothing
  where
  hasUninitializedDecl tmp ss =
    Array.any (\s -> case s of
      GoRaw r ->
        let t = String.trim r.text
        in String.indexOf (Pattern ("var " <> tmp <> " ")) t == Just 0
          && not (String.contains (Pattern "=") t)
      _ -> false) ss

  noReadOfTmp tmp = check
    where
    check = case _ of
      GoVar v -> v /= tmp
      GoMutate lhs rhs ->
        if lhs == tmp then check rhs
        else not (containsIdent tmp lhs) && check rhs
      GoAssign lhs rhs -> lhs /= tmp && check rhs
      GoReturn e -> check e
      GoBlock ss -> Array.all check ss
      GoFor _ ss -> Array.all check ss
      GoForRange h ss -> not (containsIdent tmp h) && Array.all check ss
      GoIfElse c y n -> check c && Array.all check y && Array.all check n
      GoFuncBlock ps ss _ ->
        if Array.any (\(Tuple p _) -> p == tmp) ps then true else Array.all check ss
      GoFuncLit ps ss e _ ->
        if Array.any (\(Tuple p _) -> p == tmp) ps then true else Array.all check ss && check e
      GoCall fn args -> check fn && Array.all check args
      GoTypeApply fn _ -> check fn
      GoSelector o _ -> check o
      GoStructAccess o _ -> check o
      GoRecordAccess o _ -> check o
      GoRecordFieldAccess o _ -> check o
      GoRecordAccessStatic o _ _ -> check o
      GoRecordDict _ ps -> Array.all (check <<< snd) ps
      GoRecordUpdateDict o ps -> check o && Array.all (check <<< snd) ps
      GoRecordUpdateStatic o _ us fb -> check o && Array.all (check <<< snd) us && Array.all (check <<< snd) fb
      GoRecordUpdateNative _ o ps -> check o && Array.all (check <<< snd) ps
      GoIIFE v e b -> check e && (v == tmp || check b)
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
      GoRaw r ->
        let t = String.trim r.text
        in (String.indexOf (Pattern ("var " <> tmp <> " ")) t == Just 0 && not (String.contains (Pattern "=") t))
          || t == ("_ = " <> tmp)
          || not (containsIdent tmp r.text)
      _ -> true

localCalleeName :: String -> GoExpr -> Maybe String
localCalleeName modNameStr = case _ of
  GoVar name -> Just name
  GoRef (LocalReference name) -> Just name
  GoRef (SymbolReference sym) | sym.owner == "generated/" <> modNameStr -> Just sym.name
  _ -> Nothing

makeMutCallee :: GoExpr -> GoExpr
makeMutCallee = case _ of
  GoVar name -> GoVar (name <> "___gopurs_mut")
  GoRef (LocalReference name) -> GoRef (LocalReference (name <> "___gopurs_mut"))
  GoRef (SymbolReference sym) -> GoRef (SymbolReference (sym { name = sym.name <> "___gopurs_mut" }))
  other -> other

-- Check that `recVar` never escapes whole (only field accesses `recVar.P_...`).
exprNoWholeEscape :: String -> GoExpr -> Boolean
exprNoWholeEscape v = check
  where
  check = case _ of
    GoVar v' -> v' /= v
    GoRef (LocalReference v') -> v' /= v
    GoRecordAccess (GoVar v') _ | v' == v -> true
    GoStructAccess (GoVar v') _ | v' == v -> true
    GoRecordFieldAccess (GoVar v') _ | v' == v -> true
    GoSelector (GoVar v') f | v' == v -> String.indexOf (Pattern "P_") f == Just 0
    GoMutate "_" (GoVar v') | v' == v -> true
    GoRaw r -> rawOnlyFieldReads v r.text
    GoBlock ss -> Array.all check ss
    GoFor _ ss -> Array.all check ss
    GoForRange h ss -> not (containsIdent v h) && Array.all check ss
    GoIfElse c y n -> check c && Array.all check y && Array.all check n
    GoFuncBlock ps ss _ ->
      -- Zero-arg IIFEs (e.g. from MapOps / fuseLookupInsert) may read `v.P_...` safely;
      -- non-zero-arg closures must not capture `v` at all.
      if Array.null ps then Array.all check ss
      else if Array.any (\(Tuple p _) -> p == v) ps then true
      else not (exprMentionsVar v (GoBlock ss))
    GoFuncLit ps ss e _ ->
      if Array.null ps then Array.all check ss && check e
      else if Array.any (\(Tuple p _) -> p == v) ps then true
      else not (exprMentionsVar v (GoBlock ss) || exprMentionsVar v e)
    GoCall fn args -> check fn && Array.all check args
    GoTypeApply fn _ -> check fn
    GoSelector o _ -> check o
    GoStructAccess o _ -> check o
    GoRecordAccess o _ -> check o
    GoRecordFieldAccess o _ -> check o
    GoRecordAccessStatic o _ _ -> check o
    GoReturn e -> check e
    GoAssign lhs e -> lhs /= v && check e
    GoMutate lhs e -> not (containsIdent v lhs) && check e
    GoRecordDict _ ps -> Array.all (check <<< snd) ps
    GoRecordUpdateDict o ps -> check o && Array.all (check <<< snd) ps
    GoRecordUpdateStatic o _ us fb -> check o && Array.all (check <<< snd) us && Array.all (check <<< snd) fb
    GoRecordUpdateNative _ o ps -> check o && Array.all (check <<< snd) ps
    GoIIFE bv e b -> check e && (bv == v || check b)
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

exprMentionsVar :: String -> GoExpr -> Boolean
exprMentionsVar v = check
  where
  check = case _ of
    GoVar v' -> v' == v
    GoRaw r -> containsIdent v r.text
    GoBlock ss -> Array.any check ss
    GoFor _ ss -> Array.any check ss
    GoForRange h ss -> containsIdent v h || Array.any check ss
    GoIfElse c y n -> check c || Array.any check y || Array.any check n
    GoFuncBlock ps ss _ ->
      if Array.any (\(Tuple p _) -> p == v) ps then false else Array.any check ss
    GoFuncLit ps ss e _ ->
      if Array.any (\(Tuple p _) -> p == v) ps then false else Array.any check ss || check e
    GoCall fn args -> check fn || Array.any check args
    GoTypeApply fn _ -> check fn
    GoSelector o _ -> check o
    GoStructAccess o _ -> check o
    GoRecordAccess o _ -> check o
    GoRecordFieldAccess o _ -> check o
    GoRecordAccessStatic o _ _ -> check o
    GoReturn e -> check e
    GoAssign lhs e -> lhs == v || check e
    GoMutate lhs e -> containsIdent v lhs || check e
    GoRecordDict _ ps -> Array.any (check <<< snd) ps
    GoRecordUpdateDict o ps -> check o || Array.any (check <<< snd) ps
    GoRecordUpdateStatic o _ us fb -> check o || Array.any (check <<< snd) us || Array.any (check <<< snd) fb
    GoRecordUpdateNative _ o ps -> check o || Array.any (check <<< snd) ps
    GoIIFE bv e b -> check e || (bv /= v && check b)
    GoLetRec bs b -> Array.any (check <<< snd) bs || check b
    GoConstructor _ _ _ args -> Array.any check args
    GoConstructorDict _ args -> Array.any check args
    GoConstructorAccess o _ _ _ _ -> check o
    GoBranch arms def -> Array.any (\(Tuple c t) -> check c || check t) arms || check def
    GoBinOp _ l r -> check l || check r
    GoPrefixOp _ e -> check e
    GoTypeAssertion e _ -> check e
    GoIndex e i -> check e || check i
    GoBoxStructPointer _ e -> check e
    GoBoxIntArray e -> check e
    GoUnboxIntArray e -> check e
    GoFreshFilterArray e -> check e
    GoStructValue _ _ args -> Array.any check args
    _ -> false

verifyTailResultExpr :: String -> Map String EligibleInfo -> String -> GoType -> GoExpr -> Boolean
verifyTailResultExpr modNameStr eligible recVar recTy = case _ of
  GoVar v -> v == recVar
  GoRecordUpdateNative _ (GoVar v) updates ->
    v == recVar && Array.all (exprNoWholeEscape recVar <<< snd) updates
  GoRecordDict _ pairs ->
    Array.all (exprNoWholeEscape recVar <<< snd) pairs
  GoCall fn args | Just callee <- localCalleeName modNameStr fn ->
    case Map.lookup callee eligible of
      Just cInfo | cInfo.recTy == recTy ->
        case Array.index args cInfo.paramIdx of
          Just (GoVar v) | v == recVar ->
            Array.all (\(Tuple i a) -> i == cInfo.paramIdx || exprNoWholeEscape recVar a)
              (Array.mapWithIndex Tuple args)
          _ -> false
      _ -> false
  other -> isRuntimeFailExpr other

-- Extract loop iteration alias `var <alias> <ty> = <recVar>` from a top-level
-- tail-recursive `GoFor` body when `recVar` is updated only in-place at loop tail.
extractLoopAlias :: String -> GoExpr -> Maybe String
extractLoopAlias recVar = case _ of
  GoFor _ ss -> Array.findMap (matchIterBinding recVar) ss
  GoBlock [ GoFor _ ss ] -> Array.findMap (matchIterBinding recVar) ss
  _ -> Nothing

matchIterBinding :: String -> GoExpr -> Maybe String
matchIterBinding recVar = case _ of
  GoRaw r ->
    let
      t = String.trim r.text
      eqSuffix = " = " <> recVar
    in do
      rest <- String.stripPrefix (Pattern "var ") t
      lhs <- String.stripSuffix (Pattern eqSuffix) rest
      alias <- Array.head (String.split (Pattern " ") (String.trim lhs))
      if isSimpleIdent alias && alias /= recVar then Just alias else Nothing
  _ -> Nothing

isDirectRecFieldLhs :: String -> String -> Boolean
isDirectRecFieldLhs recVar lhs =
  case String.stripPrefix (Pattern (recVar <> ".P_")) (String.trim lhs) of
    Just rest -> isSimpleIdent rest
    Nothing -> false

verifyMutBody :: String -> Map String EligibleInfo -> String -> GoType -> Maybe String -> Maybe String -> GoExpr -> Boolean
verifyMutBody modNameStr eligible recVar recTy mbRetTmp mbLoopAlias body = case mbLoopAlias of
  Just alias ->
    case mbRetTmp, body of
      Nothing, GoFor lbl ss -> verifyLoopBody lbl alias ss
      Nothing, GoBlock [ GoFor lbl ss ] -> verifyLoopBody lbl alias ss
      _, _ -> false
  Nothing -> case mbRetTmp, body of
    Just retTmp, GoBlock stmts ->
      case Array.unsnoc stmts of
        Just { init, last: GoReturn (GoVar v) } | v == retTmp ->
          Array.all (verifyStmt false recVar (Just retTmp)) init
        _ -> false
    Nothing, GoFor _ ss ->
      Array.all (verifyStmt true recVar Nothing) ss
    Nothing, GoBlock [ GoFor _ ss ] ->
      Array.all (verifyStmt true recVar Nothing) ss
    Nothing, _ ->
      verifyStmt false recVar Nothing body
    _, _ -> false
  where
  -- Verify a TCO GoFor loop body where `var alias T = recVar` binds the
  -- iteration snapshot and `recVar` is written ONLY via record updates right
  -- before `continue` (no statement after `recVar = ...` may read `alias`/`recVar`).
  verifyLoopBody lbl alias stmts =
    let
      bindCount = Array.length (Array.filter (\s -> matchIterBinding recVar s == Just alias) stmts)
      withoutBind = Array.filter
        (\s -> matchIterBinding recVar s /= Just alias && case s of
          GoRaw r -> String.trim r.text /= ("_ = " <> alias) && String.trim r.text /= ("_ = " <> recVar)
          _ -> true)
        stmts
    in
      bindCount == 1 && verifySeq withoutBind
    where
    verifySeq ss = go 0
      where
      n = Array.length ss
      go i
        | i >= n = true
        | otherwise = case Array.index ss i of
            Nothing -> true
            Just s -> case s of
              GoMutate lhs rhs | lhs == recVar ->
                let
                  tailStmts = Array.drop (i + 1) ss
                  noLaterRead = Array.all
                    (\t -> not (exprMentionsVar alias t) && not (exprMentionsVar recVar t))
                    tailStmts
                in
                  noLaterRead
                    && verifyLoopRecUpdate rhs
                    && verifySeq tailStmts
              _ ->
                verifyLoopStmt s && go (i + 1)

    verifyLoopRecUpdate = case _ of
      GoVar v -> v == alias
      GoRecordUpdateNative _ (GoVar v) updates ->
        v == alias
          && Array.all (\p -> exprNoWholeEscape alias (snd p) && not (exprMentionsVar recVar (snd p))) updates
      GoRecordDict _ pairs ->
        Array.all (\p -> exprNoWholeEscape alias (snd p) && not (exprMentionsVar recVar (snd p))) pairs
      _ -> false

    verifyLoopStmt = case _ of
      GoBlock ss -> verifySeq ss
      GoIfElse c y n ->
        exprNoWholeEscape alias c && not (exprMentionsVar recVar c) && verifySeq y && verifySeq n
      GoAssign lhs rhs ->
        lhs /= alias && lhs /= recVar && exprNoWholeEscape alias rhs && not (exprMentionsVar recVar rhs)
      GoMutate lhs rhs ->
        lhs /= alias && not (containsIdent alias lhs) && not (containsIdent recVar lhs)
          && exprNoWholeEscape alias rhs && not (exprMentionsVar recVar rhs)
      GoReturn rhs ->
        not (exprMentionsVar recVar rhs) && verifyTailResultExpr modNameStr eligible alias recTy rhs
      GoContinue l -> l == lbl
      GoFor _ _ -> false
      GoForRange _ _ -> false
      GoRaw r -> rawOnlyFieldReads alias r.text && not (containsIdent recVar r.text)
      other -> exprNoWholeEscape alias other && not (exprMentionsVar recVar other)

  verifyStmt allowFieldMut activeVar mTmp = case _ of
    GoBlock ss -> Array.all (verifyStmt allowFieldMut activeVar mTmp) ss
    GoIfElse c y n ->
      exprNoWholeEscape activeVar c
        && Array.all (verifyStmt allowFieldMut activeVar mTmp) y
        && Array.all (verifyStmt allowFieldMut activeVar mTmp) n
    GoAssign lhs rhs ->
      lhs /= activeVar && exprNoWholeEscape activeVar rhs
    GoMutate lhs rhs ->
      case mTmp of
        Just tmp | lhs == tmp ->
          verifyTailResultExpr modNameStr eligible activeVar recTy rhs
        _ ->
          if allowFieldMut && isDirectRecFieldLhs activeVar lhs then
            exprNoWholeEscape activeVar rhs
          else
            not (containsIdent activeVar lhs) && exprNoWholeEscape activeVar rhs
    GoReturn rhs ->
      case mTmp of
        Just _ -> false -- mixed early return + retTmp: fail closed
        Nothing -> verifyTailResultExpr modNameStr eligible activeVar recTy rhs
    GoContinue _ -> allowFieldMut
    GoFor _ _ -> false
    GoForRange _ _ -> false
    GoRaw r -> rawOnlyFieldReads activeVar r.text
    other -> exprNoWholeEscape activeVar other

-- Collect candidates and compute greatest fixpoint of eligible functions.
optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls =
  let
    fnDecls :: Map String FnRec
    fnDecls = foldl
      (\acc d -> case d of
        GoFunctionDecl fn ->
          let
            paramNames = Set.fromFoldable (map fst fn.params)
            normBody = case fn.result of
              TypeRecord fields | Array.length fields >= 3 ->
                TailReturnPass.optimizeWithParams paramNames fn.body
              _ -> fn.body
          in Map.insert fn.name.name (fn { body = normBody }) acc
        _ -> acc)
      Map.empty
      decls

    initialEligible :: Map String EligibleInfo
    initialEligible = foldl
      (\acc d -> case d of
        GoFunctionDecl fn
          | TypeRecord fields <- fn.result
          , Array.length fields >= 3
          , not (String.contains (Pattern "___gopurs_mut") fn.name.name)
          , not (String.contains (Pattern "___gopurs_into") fn.name.name) ->
              case Array.findIndex (\(Tuple _ pty) -> pty == fn.result) fn.params of
                Just idx -> case Array.index fn.params idx of
                  Just (Tuple recVar recTy) ->
                    let
                      normBody = fromMaybe fn.body (map _.body (Map.lookup fn.name.name fnDecls))
                      mbRetTmp = detectRetTmp normBody
                      loopAlias = extractLoopAlias recVar normBody
                    in Map.insert fn.name.name { paramIdx: idx, recVar, recTy, mbRetTmp, loopAlias } acc
                  Nothing -> acc
                Nothing -> acc
        _ -> acc)
      Map.empty
      decls

    fixpoint :: Map String EligibleInfo -> Map String EligibleInfo
    fixpoint cur =
      let
        next = Map.filterWithKey
          (\fnName info -> case Map.lookup fnName fnDecls of
            Just fn -> verifyMutBody modNameStr cur info.recVar info.recTy info.mbRetTmp info.loopAlias fn.body
            Nothing -> false)
          cur
      in if Map.size next == Map.size cur then cur else fixpoint next

    eligible = fixpoint initialEligible
  in
    if Map.isEmpty eligible then decls
    else
      let
        -- Rewrite linear loop call sites across all declarations and collect used mut helpers.
        rewritten = foldl
          (\acc d ->
            let r = rewriteDeclCallSites modNameStr eligible d
            in { decls: Array.snoc acc.decls r.decl, used: Set.union acc.used r.used })
          { decls: [], used: Set.empty }
          decls
      in
        if Set.isEmpty rewritten.used then decls
        else
          let
            -- Transitive closure of `used` mut helpers (e.g. stepOp -> lruGet, lruPut)
            allUsed = closeUsed modNameStr eligible fnDecls rewritten.used
            mutDecls = Array.mapMaybe
              (\fnName -> do
                info <- Map.lookup fnName eligible
                fn <- Map.lookup fnName fnDecls
                Just (synthesizeMutDecl modNameStr eligible fn info))
              (Array.fromFoldable allUsed)
          in rewritten.decls <> mutDecls

closeUsed
  :: String
  -> Map String EligibleInfo
  -> Map String FnRec
  -> Set String
  -> Set String
closeUsed modNameStr eligible fnDecls = go
  where
  go cur =
    let
      added = foldl
        (\s fnName -> case Map.lookup fnName fnDecls, Map.lookup fnName eligible of
          Just fn, Just info ->
            let activeVar = fromMaybe info.recVar info.loopAlias
            in Set.union s (collectTailMutCallees modNameStr eligible activeVar info.recTy info.mbRetTmp fn.body)
          _, _ -> s)
        cur
        (Array.fromFoldable cur)
    in if Set.size added == Set.size cur then cur else go added

collectTailMutCallees :: String -> Map String EligibleInfo -> String -> GoType -> Maybe String -> GoExpr -> Set String
collectTailMutCallees modNameStr eligible recVar recTy mbRetTmp = go
  where
  checkRhs = case _ of
    GoCall fn args | Just callee <- localCalleeName modNameStr fn ->
      case Map.lookup callee eligible of
        Just cInfo | cInfo.recTy == recTy ->
          case Array.index args cInfo.paramIdx of
            Just (GoVar v) | v == recVar -> Set.singleton callee
            _ -> Set.empty
        _ -> Set.empty
    _ -> Set.empty

  go = case _ of
    GoBlock ss -> foldl (\acc s -> Set.union acc (go s)) Set.empty ss
    GoFor _ ss -> foldl (\acc s -> Set.union acc (go s)) Set.empty ss
    GoIfElse _ y n ->
      Set.union
        (foldl (\acc s -> Set.union acc (go s)) Set.empty y)
        (foldl (\acc s -> Set.union acc (go s)) Set.empty n)
    GoReturn rhs ->
      case mbRetTmp of
        Nothing -> checkRhs rhs
        Just _ -> Set.empty
    GoMutate lhs rhs ->
      case mbRetTmp of
        Just tmp | lhs == tmp -> checkRhs rhs
        _ -> Set.empty
    _ -> Set.empty

-- Rewrite `acc = F(a0, acc, a2)` inside GoFor / GoForRange loops into `F___gopurs_mut(a0, &acc, a2)`
rewriteDeclCallSites :: String -> Map String EligibleInfo -> GoDecl -> { decl :: GoDecl, used :: Set String }
rewriteDeclCallSites modNameStr eligible = case _ of
  GoFunctionDecl fn ->
    let
      addrTaken = collectAddrTaken fn.body
      r = rewriteExprInLoops modNameStr false addrTaken eligible fn.body
    in { decl: GoFunctionDecl (fn { body = r.expr }), used: r.used }
  GoCachedValue b ->
    let
      addrTaken = collectAddrTaken b.expression
      r = rewriteExprInLoops modNameStr false addrTaken eligible b.expression
    in { decl: GoCachedValue (b { expression = r.expr }), used: r.used }
  GoInitDecl sym expr ->
    let
      addrTaken = collectAddrTaken expr
      r = rewriteExprInLoops modNameStr false addrTaken eligible expr
    in { decl: GoInitDecl sym r.expr, used: r.used }
  other -> { decl: other, used: Set.empty }

collectAddrTaken :: GoExpr -> Set String
collectAddrTaken = go
  where
  go = case _ of
    GoPrefixOp "&" (GoVar v) -> Set.singleton v
    GoRaw r ->
      extractRawAddrTaken r.text
    GoBlock ss -> foldl (\a s -> Set.union a (go s)) Set.empty ss
    GoFor _ ss -> foldl (\a s -> Set.union a (go s)) Set.empty ss
    GoForRange _ ss -> foldl (\a s -> Set.union a (go s)) Set.empty ss
    GoIfElse c y n ->
      Set.union (go c)
        (Set.union
          (foldl (\a s -> Set.union a (go s)) Set.empty y)
          (foldl (\a s -> Set.union a (go s)) Set.empty n))
    GoFuncBlock _ ss _ -> foldl (\a s -> Set.union a (go s)) Set.empty ss
    GoFuncLit _ ss e _ -> Set.union (go e) (foldl (\a s -> Set.union a (go s)) Set.empty ss)
    GoCall fn args -> Set.union (go fn) (foldl (\a x -> Set.union a (go x)) Set.empty args)
    GoTypeApply fn _ -> go fn
    GoSelector o _ -> go o
    GoStructAccess o _ -> go o
    GoRecordAccess o _ -> go o
    GoRecordFieldAccess o _ -> go o
    GoRecordAccessStatic o _ _ -> go o
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    GoRecordDict _ ps -> foldl (\a p -> Set.union a (go (snd p))) Set.empty ps
    GoRecordUpdateDict o ps -> Set.union (go o) (foldl (\a p -> Set.union a (go (snd p))) Set.empty ps)
    GoRecordUpdateStatic o _ us fb ->
      Set.union (go o)
        (Set.union
          (foldl (\a p -> Set.union a (go (snd p))) Set.empty us)
          (foldl (\a p -> Set.union a (go (snd p))) Set.empty fb))
    GoRecordUpdateNative _ o ps -> Set.union (go o) (foldl (\a p -> Set.union a (go (snd p))) Set.empty ps)
    GoIIFE _ e b -> Set.union (go e) (go b)
    GoLetRec bs b -> Set.union (go b) (foldl (\a p -> Set.union a (go (snd p))) Set.empty bs)
    GoStructValue _ _ args -> foldl (\a x -> Set.union a (go x)) Set.empty args
    GoConstructor _ _ _ args -> foldl (\a x -> Set.union a (go x)) Set.empty args
    GoConstructorDict _ args -> foldl (\a x -> Set.union a (go x)) Set.empty args
    GoConstructorAccess o _ _ _ _ -> go o
    GoBranch arms def -> Set.union (go def) (foldl (\a (Tuple c t) -> Set.union a (Set.union (go c) (go t))) Set.empty arms)
    GoPrefixOp _ e -> go e
    GoBinOp _ l r -> Set.union (go l) (go r)
    GoTypeAssertion e _ -> go e
    GoIndex e i -> Set.union (go e) (go i)
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    _ -> Set.empty

extractRawAddrTaken :: String -> Set String
extractRawAddrTaken text = go 0 Set.empty
  where
  n = CU.length text
  isIdCh c =
    (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
  readIdent i acc
    | i >= n = Tuple acc i
    | otherwise = case CU.charAt i text of
        Just c | isIdCh c -> readIdent (i + 1) (acc <> CU.singleton c)
        _ -> Tuple acc i
  go i acc
    | i >= n = acc
    | otherwise = case CU.charAt i text of
        Just '&' ->
          let Tuple ident nextI = readIdent (i + 1) ""
          in if CU.length ident > 0 then go nextI (Set.insert ident acc) else go (i + 1) acc
        _ -> go (i + 1) acc

rewriteExprInLoops :: String -> Boolean -> Set String -> Map String EligibleInfo -> GoExpr -> { expr :: GoExpr, used :: Set String }
rewriteExprInLoops modNameStr inLoop addrTaken eligible = go inLoop
  where
  goList il arr = foldl
    (\acc e ->
      let r = go il e
      in { items: Array.snoc acc.items r.expr, used: Set.union acc.used r.used })
    { items: [], used: Set.empty }
    arr

  goPairs :: forall k. Boolean -> Array (Tuple k GoExpr) -> { items :: Array (Tuple k GoExpr), used :: Set String }
  goPairs il ps = foldl
    (\acc (Tuple k v) ->
      let r = go il v
      in { items: Array.snoc acc.items (Tuple k r.expr), used: Set.union acc.used r.used })
    { items: [], used: Set.empty }
    ps

  go il = case _ of
    GoMutate accVar (GoCall fn args)
      | il
      , isSimpleIdent accVar
      , not (Set.member accVar addrTaken)
      , Just fnName <- localCalleeName modNameStr fn
      , Just info <- Map.lookup fnName eligible
      , Just (GoVar argVar) <- Array.index args info.paramIdx
      , argVar == accVar
      , Array.all (\(Tuple i a) -> i == info.paramIdx || not (exprMentionsVar accVar a)) (Array.mapWithIndex Tuple args) ->
          let
            rArgs = goList il args
            mutArgs = fromMaybe rArgs.items (Array.updateAt info.paramIdx (GoPrefixOp "&" (GoVar accVar)) rArgs.items)
          in
            { expr: GoCall (makeMutCallee fn) mutArgs
            , used: Set.insert fnName rArgs.used
            }
    GoFor lbl ss ->
      let r = goList true ss
      in { expr: GoFor lbl r.items, used: r.used }
    GoForRange hdr ss ->
      let r = goList true ss
      in { expr: GoForRange hdr r.items, used: r.used }
    GoBlock ss ->
      let r = goList il ss
      in { expr: GoBlock r.items, used: r.used }
    GoIfElse c y n ->
      let
        rc = go il c
        ry = goList il y
        rn = goList il n
      in { expr: GoIfElse rc.expr ry.items rn.items, used: Set.union rc.used (Set.union ry.used rn.used) }
    GoFuncBlock ps ss ty ->
      let r = goList false ss
      in { expr: GoFuncBlock ps r.items ty, used: r.used }
    GoFuncLit ps ss e ty ->
      let
        rs = goList false ss
        re = go false e
      in { expr: GoFuncLit ps rs.items re.expr ty, used: Set.union rs.used re.used }
    GoCall fn args ->
      let
        rf = go il fn
        ra = goList il args
      in { expr: GoCall rf.expr ra.items, used: Set.union rf.used ra.used }
    GoTypeApply fn tys ->
      let r = go il fn
      in { expr: GoTypeApply r.expr tys, used: r.used }
    GoReturn e ->
      let r = go il e
      in { expr: GoReturn r.expr, used: r.used }
    GoAssign v e ->
      let r = go il e
      in { expr: GoAssign v r.expr, used: r.used }
    GoMutate l e ->
      let r = go il e
      in { expr: GoMutate l r.expr, used: r.used }
    GoIIFE v e b ->
      let
        re = go il e
        rb = go il b
      in { expr: GoIIFE v re.expr rb.expr, used: Set.union re.used rb.used }
    GoLetRec bs b ->
      let
        rbs = goPairs il bs
        rb = go il b
      in { expr: GoLetRec rbs.items rb.expr, used: Set.union rbs.used rb.used }
    GoRecordDict ty ps ->
      let r = goPairs il ps
      in { expr: GoRecordDict ty r.items, used: r.used }
    GoRecordUpdateNative ty o ps ->
      let
        ro = go il o
        rp = goPairs il ps
      in { expr: GoRecordUpdateNative ty ro.expr rp.items, used: Set.union ro.used rp.used }
    GoRecordUpdateDict o ps ->
      let
        ro = go il o
        rp = goPairs il ps
      in { expr: GoRecordUpdateDict ro.expr rp.items, used: Set.union ro.used rp.used }
    GoRecordUpdateStatic o n us fb ->
      let
        ro = go il o
        rus = goPairs il us
        rfb = goPairs il fb
      in { expr: GoRecordUpdateStatic ro.expr n rus.items rfb.items, used: Set.union ro.used (Set.union rus.used rfb.used) }
    GoStructValue n tys args ->
      let r = goList il args
      in { expr: GoStructValue n tys r.items, used: r.used }
    GoConstructor n sym tys args ->
      let r = goList il args
      in { expr: GoConstructor n sym tys r.items, used: r.used }
    GoConstructorDict n args ->
      let r = goList il args
      in { expr: GoConstructorDict n r.items, used: r.used }
    GoConstructorAccess o s tys i b ->
      let r = go il o
      in { expr: GoConstructorAccess r.expr s tys i b, used: r.used }
    GoSelector o f ->
      let r = go il o
      in { expr: GoSelector r.expr f, used: r.used }
    GoStructAccess o f ->
      let r = go il o
      in { expr: GoStructAccess r.expr f, used: r.used }
    GoRecordAccess o f ->
      let r = go il o
      in { expr: GoRecordAccess r.expr f, used: r.used }
    GoRecordFieldAccess o f ->
      let r = go il o
      in { expr: GoRecordFieldAccess r.expr f, used: r.used }
    GoRecordAccessStatic o i j ->
      let r = go il o
      in { expr: GoRecordAccessStatic r.expr i j, used: r.used }
    GoBranch arms def ->
      let
        rArms = foldl
          (\acc (Tuple c t) ->
            let
              rc = go il c
              rt = go il t
            in { items: Array.snoc acc.items (Tuple rc.expr rt.expr), used: Set.union acc.used (Set.union rc.used rt.used) })
          { items: [], used: Set.empty }
          arms
        rDef = go il def
      in { expr: GoBranch rArms.items rDef.expr, used: Set.union rArms.used rDef.used }
    GoBinOp op l r ->
      let
        rl = go il l
        rr = go il r
      in { expr: GoBinOp op rl.expr rr.expr, used: Set.union rl.used rr.used }
    GoPrefixOp op e ->
      let r = go il e
      in { expr: GoPrefixOp op r.expr, used: r.used }
    GoTypeAssertion e ty ->
      let r = go il e
      in { expr: GoTypeAssertion r.expr ty, used: r.used }
    GoIndex e i ->
      let
        re = go il e
        ri = go il i
      in { expr: GoIndex re.expr ri.expr, used: Set.union re.used ri.used }
    GoBoxStructPointer s e ->
      let r = go il e
      in { expr: GoBoxStructPointer s r.expr, used: r.used }
    GoBoxIntArray e ->
      let r = go il e
      in { expr: GoBoxIntArray r.expr, used: r.used }
    GoUnboxIntArray e ->
      let r = go il e
      in { expr: GoUnboxIntArray r.expr, used: r.used }
    GoFreshFilterArray e ->
      let r = go il e
      in { expr: GoFreshFilterArray r.expr, used: r.used }
    other -> { expr: other, used: Set.empty }

-- Synthesize `F___gopurs_mut(..., st *GRec, ...)` mutating `*st` in place.
synthesizeMutDecl
  :: String
  -> Map String EligibleInfo
  -> FnRec
  -> EligibleInfo
  -> GoDecl
synthesizeMutDecl modNameStr eligible fn info =
  let
    mutParams = fromMaybe fn.params
      (Array.updateAt info.paramIdx (Tuple info.recVar (TypePointer info.recTy)) fn.params)
    mutBody = rewriteMutBody modNameStr eligible info fn.body
  in
    GoFunctionDecl
      { name: fn.name { name = fn.name.name <> "___gopurs_mut" }
      , params: mutParams
      , result: TypeResults []
      , body: mutBody
      }

-- Replace whole identifier occurrences of `oldVar` with `newVar` (used when
-- promoting a TCO loop snapshot `var alias T = recVar` to direct `*recVar` access).
substLoopVar :: String -> String -> GoExpr -> GoExpr
substLoopVar oldVar newVar = go
  where
  replaceIdent text =
    let
      nLen = CU.length oldVar
      tLen = CU.length text
      isIdCh c =
        (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
      loop pos acc
        | pos >= tLen = acc
        | pos + nLen <= tLen && CU.take nLen (CU.drop pos text) == oldVar =
            let
              beforeOk = pos == 0 || case CU.charAt (pos - 1) text of
                Just c -> not (isIdCh c)
                Nothing -> true
              afterOk = case CU.charAt (pos + nLen) text of
                Just c -> not (isIdCh c)
                Nothing -> true
            in
              if beforeOk && afterOk then loop (pos + nLen) (acc <> newVar)
              else loop (pos + 1) (acc <> CU.take 1 (CU.drop pos text))
        | otherwise = loop (pos + 1) (acc <> CU.take 1 (CU.drop pos text))
    in if containsIdent oldVar text then loop 0 "" else text

  go = case _ of
    GoVar v -> GoVar (if v == oldVar then newVar else v)
    GoRef (LocalReference v) -> GoRef (LocalReference (if v == oldVar then newVar else v))
    GoRaw r -> GoRaw (r { text = replaceIdent r.text })
    GoBlock ss -> GoBlock (map go ss)
    GoFor lbl ss -> GoFor lbl (map go ss)
    GoForRange h ss -> GoForRange (replaceIdent h) (map go ss)
    GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
    GoFuncBlock ps ss ty ->
      if Array.any (\(Tuple p _) -> p == oldVar) ps then GoFuncBlock ps ss ty
      else GoFuncBlock ps (map go ss) ty
    GoFuncLit ps ss e ty ->
      if Array.any (\(Tuple p _) -> p == oldVar) ps then GoFuncLit ps ss e ty
      else GoFuncLit ps (map go ss) (go e) ty
    GoCall fn args -> GoCall (go fn) (map go args)
    GoTypeApply fn tys -> GoTypeApply (go fn) tys
    GoSelector o f -> GoSelector (go o) f
    GoStructAccess o f -> GoStructAccess (go o) f
    GoRecordAccess o f -> GoRecordAccess (go o) f
    GoRecordFieldAccess o f -> GoRecordFieldAccess (go o) f
    GoRecordAccessStatic o i j -> GoRecordAccessStatic (go o) i j
    GoReturn e -> GoReturn (go e)
    GoAssign lhs e -> GoAssign lhs (go e)
    GoMutate lhs e -> GoMutate (replaceIdent lhs) (go e)
    GoRecordDict ty ps -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (go v)) ps)
    GoRecordUpdateDict o ps -> GoRecordUpdateDict (go o) (map (\(Tuple k v) -> Tuple k (go v)) ps)
    GoRecordUpdateStatic o n us fb -> GoRecordUpdateStatic (go o) n (map (\(Tuple k v) -> Tuple k (go v)) us) (map (\(Tuple k v) -> Tuple k (go v)) fb)
    GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (go o) (map (\(Tuple k v) -> Tuple k (go v)) ps)
    GoIIFE v e b -> GoIIFE v (go e) (if v == oldVar then b else go b)
    GoLetRec bs b -> GoLetRec (map (\(Tuple k v) -> Tuple k (go v)) bs) (go b)
    GoConstructor n sym tys args -> GoConstructor n sym tys (map go args)
    GoConstructorDict n args -> GoConstructorDict n (map go args)
    GoConstructorAccess o s tys i b -> GoConstructorAccess (go o) s tys i b
    GoBranch arms def -> GoBranch (map (\(Tuple c t) -> Tuple (go c) (go t)) arms) (go def)
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoIndex e i -> GoIndex (go e) (go i)
    GoBoxStructPointer s e -> GoBoxStructPointer s (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    other -> other

rewriteMutBody :: String -> Map String EligibleInfo -> EligibleInfo -> GoExpr -> GoExpr
rewriteMutBody modNameStr eligible info rawBody =
  let
    body = case info.loopAlias of
      Just alias ->
        let
          stripAndSub ss =
            map (substLoopVar alias info.recVar)
              (Array.filter
                (\s -> matchIterBinding info.recVar s /= Just alias && case s of
                  GoRaw r -> String.trim r.text /= ("_ = " <> alias)
                  _ -> true)
                ss)
        in case rawBody of
          GoFor lbl ss -> GoFor lbl (stripAndSub ss)
          GoBlock [ GoFor lbl ss ] -> GoFor lbl (stripAndSub ss)
          other -> other
      Nothing -> rawBody
  in case info.mbRetTmp, body of
    Just retTmp, GoBlock stmts ->
      let
        initStmts = fromMaybe stmts (Array.init stmts)
        cleaned = Array.filter (\s -> case s of
          GoRaw r ->
            let t = String.trim r.text
            in not (String.indexOf (Pattern ("var " <> retTmp <> " ")) t == Just 0 && not (String.contains (Pattern "=") t))
              && t /= ("_ = " <> retTmp)
          _ -> true) initStmts
      in GoBlock (rwStmts (Just retTmp) 0 cleaned).stmts
    Nothing, GoBlock stmts ->
      GoBlock (rwStmts Nothing 0 stmts).stmts
    Nothing, other ->
      GoBlock (rwStmts Nothing 0 [ other ]).stmts
    _, other -> other
  where
  rwStmts mTmp id0 arr = foldl
    (\acc s ->
      let r = rwStmt mTmp acc.nextId s
      in { stmts: acc.stmts <> r.stmts, nextId: r.nextId })
    { stmts: [], nextId: id0 }
    arr

  rwStmt mTmp uid = case _ of
    GoBlock ss ->
      let r = rwStmts mTmp uid ss
      in { stmts: [ GoBlock r.stmts ], nextId: r.nextId }
    GoFor lbl ss ->
      let r = rwStmts mTmp uid ss
      in { stmts: [ GoFor lbl r.stmts ], nextId: r.nextId }
    GoIfElse c y n ->
      let
        ry = rwStmts mTmp uid y
        rn = rwStmts mTmp ry.nextId n
      in { stmts: [ GoIfElse c ry.stmts rn.stmts ], nextId: rn.nextId }
    GoMutate lhs rhs ->
      case mTmp of
        Just tmp | lhs == tmp -> emitTailUpdate false uid rhs
        _ | lhs == info.recVar -> emitTailUpdate false uid rhs
        _ -> { stmts: [ GoMutate lhs rhs ], nextId: uid }
    GoReturn rhs ->
      case mTmp of
        Nothing -> emitTailUpdate true uid rhs
        Just _ -> { stmts: [ GoReturn rhs ], nextId: uid }
    other -> { stmts: [ other ], nextId: uid }

  emitTailUpdate isRet uid rhs =
    let
      retTail = if isRet then [ rawGo "return" ] else []
    in
      case rhs of
        GoVar v | v == info.recVar ->
          { stmts: retTail, nextId: uid }
        GoRecordUpdateNative _ (GoVar v) updates | v == info.recVar ->
          if Array.length updates == 1 then
            case Array.head updates of
              Just (Tuple f e) ->
                { stmts: [ GoMutate (info.recVar <> "." <> normField f) e ] <> retTail, nextId: uid }
              Nothing -> { stmts: retTail, nextId: uid }
          else
            let
              indexed = Array.mapWithIndex Tuple updates
              assigns = map (\(Tuple i (Tuple _ e)) -> GoAssign ("__lrm_" <> show uid <> "_" <> show i) e) indexed
              muts = map (\(Tuple i (Tuple f _)) -> GoMutate (info.recVar <> "." <> normField f) (GoVar ("__lrm_" <> show uid <> "_" <> show i))) indexed
            in { stmts: assigns <> muts <> retTail, nextId: uid + 1 }
        GoRecordDict _ pairs ->
          let
            indexed = Array.mapWithIndex Tuple pairs
            assigns = map (\(Tuple i (Tuple _ e)) -> GoAssign ("__lrm_" <> show uid <> "_" <> show i) e) indexed
            tmpPairs = map (\(Tuple i (Tuple f _)) -> Tuple f (GoVar ("__lrm_" <> show uid <> "_" <> show i))) indexed
            writeAll = GoMutate ("*" <> info.recVar) (GoRecordDict info.recTy tmpPairs)
          in { stmts: assigns <> [ writeAll ] <> retTail, nextId: uid + 1 }
        GoCall fn args | Just callee <- localCalleeName modNameStr fn ->
          case Map.lookup callee eligible of
            Just _ ->
              { stmts: [ GoCall (makeMutCallee fn) args ] <> retTail, nextId: uid }
            Nothing ->
              { stmts: [ GoMutate "_" rhs ] <> retTail, nextId: uid }
        other | isRuntimeFailExpr other ->
          { stmts: [ GoMutate "_" other ] <> retTail, nextId: uid }
        other ->
          { stmts: [ GoMutate ("*" <> info.recVar) other ] <> retTail, nextId: uid }
