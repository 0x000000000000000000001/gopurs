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
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass
import Gopurs.Ast.Walk (allGoExprChildren, anyGoExprChild, containsIdent, foldGoExprChildren, isSimpleIdent, mapGoExprChildren, normField)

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
      GoForRange h ss -> not (containsIdent tmp h) && Array.all check ss
      GoFuncBlock ps ss _ ->
        if Array.any (\(Tuple p _) -> p == tmp) ps then true else Array.all check ss
      GoFuncLit ps ss e _ ->
        if Array.any (\(Tuple p _) -> p == tmp) ps then true else Array.all check ss && check e
      GoIIFE v e b -> check e && (v == tmp || check b)
      GoRaw r ->
        let t = String.trim r.text
        in (String.indexOf (Pattern ("var " <> tmp <> " ")) t == Just 0 && not (String.contains (Pattern "=") t))
          || t == ("_ = " <> tmp)
          || not (containsIdent tmp r.text)
      other -> allGoExprChildren check other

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
    GoForRange h ss -> not (containsIdent v h) && Array.all check ss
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
    GoAssign lhs e -> lhs /= v && check e
    GoMutate lhs e -> not (containsIdent v lhs) && check e
    GoIIFE bv e b -> check e && (bv == v || check b)
    other -> allGoExprChildren check other

exprMentionsVar :: String -> GoExpr -> Boolean
exprMentionsVar v = check
  where
  check = case _ of
    GoVar v' -> v' == v
    GoRaw r -> containsIdent v r.text
    GoForRange h ss -> containsIdent v h || Array.any check ss
    GoFuncBlock ps ss _ ->
      if Array.any (\(Tuple p _) -> p == v) ps then false else Array.any check ss
    GoFuncLit ps ss e _ ->
      if Array.any (\(Tuple p _) -> p == v) ps then false else Array.any check ss || check e
    GoAssign lhs e -> lhs == v || check e
    GoMutate lhs e -> containsIdent v lhs || check e
    GoIIFE bv e b -> check e || (bv /= v && check b)
    other -> anyGoExprChild check other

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
collectAddrTaken = go Set.empty
  where
  go acc = case _ of
    GoPrefixOp "&" (GoVar v) -> Set.insert v acc
    GoRaw r -> Set.union acc (extractRawAddrTaken r.text)
    other -> foldGoExprChildren go acc other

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
rewriteExprInLoops modNameStr inLoop addrTaken eligible root =
  let
    used = collectUsed inLoop Set.empty root
  in
    if Set.isEmpty used then { expr: root, used }
    else { expr: rwExpr inLoop root, used }
  where
  matchMutCall = case _ of
    GoMutate accVar (GoCall fn args)
      | isSimpleIdent accVar
      , not (Set.member accVar addrTaken)
      , Just fnName <- localCalleeName modNameStr fn
      , Just info <- Map.lookup fnName eligible
      , Just (GoVar argVar) <- Array.index args info.paramIdx
      , argVar == accVar
      , Array.all (\(Tuple i a) -> i == info.paramIdx || not (exprMentionsVar accVar a)) (Array.mapWithIndex Tuple args) ->
          Just { accVar, fn, fnName, info, args }
    _ -> Nothing

  collectUsed il acc expr = case expr of
    GoFor _ ss -> foldl (collectUsed true) acc ss
    GoForRange _ ss -> foldl (collectUsed true) acc ss
    GoFuncBlock _ ss _ -> foldl (collectUsed false) acc ss
    GoFuncLit _ ss e _ -> collectUsed false (foldl (collectUsed false) acc ss) e
    _ | il, Just m <- matchMutCall expr ->
        foldl (collectUsed il) (Set.insert m.fnName acc) m.args
    other -> foldGoExprChildren (collectUsed il) acc other

  rwExpr il expr = case expr of
    GoFor lbl ss -> GoFor lbl (map (rwExpr true) ss)
    GoForRange hdr ss -> GoForRange hdr (map (rwExpr true) ss)
    GoFuncBlock ps ss ty -> GoFuncBlock ps (map (rwExpr false) ss) ty
    GoFuncLit ps ss e ty -> GoFuncLit ps (map (rwExpr false) ss) (rwExpr false e) ty
    _ | il, Just m <- matchMutCall expr ->
        let
          rArgs = map (rwExpr il) m.args
          mutArgs = fromMaybe rArgs (Array.updateAt m.info.paramIdx (GoPrefixOp "&" (GoVar m.accVar)) rArgs)
        in GoCall (makeMutCallee m.fn) mutArgs
    other -> mapGoExprChildren (rwExpr il) other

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
    GoForRange h ss -> GoForRange (replaceIdent h) (map go ss)
    GoFuncBlock ps ss ty ->
      if Array.any (\(Tuple p _) -> p == oldVar) ps then GoFuncBlock ps ss ty
      else GoFuncBlock ps (map go ss) ty
    GoFuncLit ps ss e ty ->
      if Array.any (\(Tuple p _) -> p == oldVar) ps then GoFuncLit ps ss e ty
      else GoFuncLit ps (map go ss) (go e) ty
    GoMutate lhs e -> GoMutate (replaceIdent lhs) (go e)
    GoIIFE v e b -> GoIIFE v (go e) (if v == oldVar then b else go b)
    other -> mapGoExprChildren go other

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
