module Gopurs.Opt.Linear.OwnedArrayPipelines
  ( optimizeDecls
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust, maybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as CU
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoCode (referencedImports)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol, generated)
import Gopurs.Ast.Walk (anyGoExprChild, containsIdent, exprMentionsIdent, flattenBlocks, isIdentChar, isSimpleIdent, mapGoExprChildren, takeBracedGroup)
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass

-- | Fail-closed unique-ownership slice reuse for pure functional array pipelines.
-- |
-- | Preserves exact persistent PureScript semantics on aliased inputs, zero
-- | `unsafe`, zero reference counts, and 100% Go `-race` safety across all
-- | concrete native slice element types (`Int`, `Number`, `String`, `Boolean`,
-- | `Record`, `ADT`, `newtype`, nested slices):
-- |   1. Local fresh-buffer `updateAt` in-place mutation when the freshly
-- |      allocated source slice does not escape and is dead after the merge.
-- |   2. On-demand owned-slice companions (`<fn>__own`) for eligible pure
-- |      slice transformers:
-- |        - `updateAt` + fallback tail return
-- |        - pointwise `map` / `mapWithIndex` (in-place for all types/lengths)
-- |        - stencil `map` / `mapWithIndex` (stack scratch within 4 KiB budget,
-- |          copy back into owned buffer, fallback to `make` above budget)
-- |        - constant-bound `ArrayBindArray` (stack scratch within 4 KiB budget,
-- |          copy back when `len(p) == count`, fallback to `make` otherwise)
-- |        - composed pipelines (nested chains, straight-line multi-slice
-- |          record pipelines, and range-fold accumulator loops)
-- |   3. Sound call-site rewriting (fresh intermediates, range-fold loops and
-- |      TCO loops with one-time defensive clone for non-fresh inputs, plus
-- |      zero-copy 3-index subslice for read-only non-escaping slice arguments).

type OwnInfo =
  { origName :: String
  , ownName :: String
  , ownSym :: GoSymbol
  , ownedParams :: Array Int
  , ownDecl :: GoDecl
  , deps :: Set String
  }

type ReadOnlyMap = Map String (Set Int)

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls =
  let
    ownerTag = "generated/" <> modNameStr
    freshFns = collectFreshSliceFns ownerTag decls
    readOnlyParams = collectReadOnlySliceParams ownerTag decls
    catalog = buildOwnCatalog modNameStr ownerTag freshFns readOnlyParams decls
    step acc decl = case decl of
      GoFunctionDecl fn | fn.name.owner == ownerTag ->
        let
          r = rewriteFunctionDecl freshFns readOnlyParams catalog acc.used fn
        in
          { changed: acc.changed || r.changed, used: r.used, out: Array.snoc acc.out (GoFunctionDecl r.fn) }
      other ->
        acc { out = Array.snoc acc.out other }
    rewritten = foldl step { changed: false, used: Set.empty, out: [] } decls
    neededOwnNames = closeOwnDeps catalog rewritten.used
    ownDecls = Array.mapMaybe
      (\origName -> map _.ownDecl (Map.lookup origName catalog))
      (Array.fromFoldable neededOwnNames)
  in
    if Set.isEmpty neededOwnNames && not rewritten.changed then decls
    else rewritten.out <> ownDecls

closeOwnDeps :: Map String OwnInfo -> Set String -> Set String
closeOwnDeps catalog initial = go initial
  where
  go seen =
    let
      next = foldl
        (\acc name -> case Map.lookup name catalog of
          Just info -> Set.union acc info.deps
          Nothing -> acc)
        seen
        (Array.fromFoldable seen)
    in
      if Set.size next == Set.size seen then seen else go next

--------------------------------------------------------------------------------
-- 1. Element Types, Physical Stack Byte Budget & Basic AST Helpers
--------------------------------------------------------------------------------

stackBudgetBytes :: Int
stackBudgetBytes = 4096

-- Estimate stack size in bytes for self-contained Go types (those whose Go
-- type syntax contains no cross-package symbol names). Fails closed (Nothing)
-- on cross-package struct pointers, interfaces, or generic parameters.
selfContainedElemBytes :: GoType -> Maybe Int
selfContainedElemBytes = case _ of
  TypeBool -> Just 1
  TypeUint32 -> Just 4
  TypeInt64 -> Just 8
  TypeFloat64 -> Just 8
  TypeString -> Just 16
  TypeValue -> Just 24
  TypeNativeArray inner -> map (const 24) (selfContainedElemBytes inner)
  TypeStructValue _ slots ->
    foldl
      (\mAcc t -> do
        a <- mAcc
        b <- selfContainedElemBytes t
        pure (a + max 8 b))
      (Just 0)
      slots
  TypeRecord fields
    | not (Array.null fields) ->
        foldl
          (\mAcc (Tuple _ t) -> do
            a <- mAcc
            b <- selfContainedElemBytes t
            pure (a + max 8 b))
          (Just 0)
          fields
  _ -> Nothing

maxStackElemsFor :: GoType -> Maybe Int
maxStackElemsFor elemTy = do
  sz <- selfContainedElemBytes elemTy
  let eff = max 8 sz
  pure (min 64 (max 1 (stackBudgetBytes / eff)))

collectTypeImports :: GoType -> Array String
collectTypeImports ty = Array.fromFoldable (go ty Set.empty)
  where
  go t acc = case t of
    TypeValue -> Set.insert "gopurs/output/gopurs_runtime" acc
    TypeStructPointer p -> foldl (flip go) acc p.typeArgs
    TypeRecord fields -> foldl (\a (Tuple _ ft) -> go ft a) acc fields
    TypeInterface name -> foldl (flip Set.insert) acc (referencedImports name)
    TypePointer inner -> go inner acc
    TypeNativeArray inner -> go inner acc
    TypeFunc args ret -> go ret (foldl (flip go) acc args)
    TypeResults results -> foldl (flip go) acc results
    TypeStructValue _ fields -> foldl (flip go) acc fields
    TypeChurchSum _ slots -> foldl (flip go) acc slots
    _ -> acc

isDiscardOf :: String -> GoExpr -> Boolean
isDiscardOf v = case _ of
  GoMutate "_" (GoVar u) -> u == v
  GoRaw { text } -> String.trim text == ("_ = " <> v)
  _ -> false

mentionsAnyVar :: Set String -> GoExpr -> Boolean
mentionsAnyVar vars expr =
  Array.any (\v -> exprMentionsIdent v expr) (Array.fromFoldable vars)

callsSelf :: String -> GoExpr -> Boolean
callsSelf fnName = go
  where
  go = case _ of
    GoRef (SymbolReference sym) -> sym.name == fnName
    GoRaw { text } -> containsIdent fnName text
    other -> anyGoExprChild go other

exprHasNestedGoFor :: GoExpr -> Boolean
exprHasNestedGoFor = go
  where
  go = case _ of
    GoFor _ _ -> true
    GoRaw { text } -> String.contains (Pattern "__loop_done_") text
    GoFuncLit _ _ _ _ -> false
    GoFuncBlock _ _ _ -> false
    other -> anyGoExprChild go other

-- Suffix `end_branch_` labels and `goto end_branch_` jumps inside a duplicated
-- loop body so the fast stack-scratch branch and fallback branch never share
-- duplicate Go label names in the same function scope.
renameBranchLabels :: String -> GoExpr -> GoExpr
renameBranchLabels suffix = go
  where
  go = case _ of
    GoRaw r ->
      let
        t1 = String.replaceAll (Pattern "goto end_branch_") (Replacement ("goto end_branch_" <> suffix <> "_")) r.text
        t2 =
          if String.indexOf (Pattern "end_branch_") (String.trim t1) == Just 0 then
            String.replaceAll (Pattern "end_branch_") (Replacement ("end_branch_" <> suffix <> "_")) t1
          else t1
      in GoRaw (r { text = t2 })
    GoFuncLit ps ss ret ty -> GoFuncLit ps ss ret ty
    GoFuncBlock ps ss ty -> GoFuncBlock ps ss ty
    other -> mapGoExprChildren go other

normBodyOf :: forall r. { params :: Array (Tuple String GoType), body :: GoExpr | r } -> GoExpr
normBodyOf fn =
  TailReturnPass.optimizeWithParams (Set.fromFoldable (map fst fn.params)) fn.body

bodyStmtsOf :: GoExpr -> Maybe (Array GoExpr)
bodyStmtsOf = case _ of
  GoBlock ss -> Just (flattenBlocks ss)
  GoReturn e -> Just [ GoReturn e ]
  other -> Just [ other ]

isMakeSliceExpr :: GoExpr -> Boolean
isMakeSliceExpr = case _ of
  GoCall (GoVar "make") _ -> true
  GoRaw { text } -> String.indexOf (Pattern "make([]") (String.trim text) == Just 0
  _ -> false

isSliceLitExpr :: GoExpr -> Boolean
isSliceLitExpr = case _ of
  GoRaw { text } ->
    let t = String.trim text
    in String.take 2 t == "[]" && isJust (String.stripSuffix (Pattern "}") t)
  _ -> false

isFreshSliceExpr :: Set String -> GoExpr -> Boolean
isFreshSliceExpr freshFns = case _ of
  e | isMakeSliceExpr e -> true
  e | isSliceLitExpr e -> true
  GoCall (GoRef (SymbolReference sym)) _ -> Set.member sym.name freshFns
  GoCall (GoFuncLit [] stmts ret (TypeNativeArray _)) [] ->
    isFreshInBlock freshFns stmts ret
  _ -> false

isFreshInBlock :: Set String -> Array GoExpr -> GoExpr -> Boolean
isFreshInBlock freshFns stmts ret =
  let
    freshLocals = foldl
      (\acc stmt -> case stmt of
        GoAssign v rhs | isFreshSliceExpr freshFns rhs -> Set.insert v acc
        _ -> acc)
      Set.empty
      stmts
    isFreshRet e = case e of
      GoVar v -> Set.member v freshLocals
      other -> isFreshSliceExpr freshFns other
    allInnerReturnsFresh = Array.all checkStmt stmts
    checkStmt = case _ of
      GoReturn e -> isFreshRet e
      GoBlock ss -> Array.all checkStmt ss
      GoIfElse _ y n -> Array.all checkStmt y && Array.all checkStmt n
      GoFor _ ss -> Array.all checkStmt ss
      GoForRange _ ss -> Array.all checkStmt ss
      GoFuncLit _ _ _ _ -> true
      GoFuncBlock _ _ _ -> true
      _ -> true
  in
    isFreshRet ret && allInnerReturnsFresh

-- Emit a defensive one-time clone expression `append(x[:0:0], x...)` that works
-- for ANY Go slice type `[]T` with zero type syntax or extra imports.
cloneSliceStmts :: String -> String -> GoExpr -> Array GoExpr
cloneSliceStmts targetVar tmpVar initExpr =
  [ GoAssign tmpVar initExpr
  , GoAssign targetVar (GoCall (GoVar "append") [ rawGo (tmpVar <> "[:0:0]"), rawGo (tmpVar <> "...") ])
  ]

--------------------------------------------------------------------------------
-- 2. Same-Module Fresh-Return & Read-Only Parameter Summaries
--------------------------------------------------------------------------------

collectFreshSliceFns :: String -> Array GoDecl -> Set String
collectFreshSliceFns ownerTag decls = go 0 Set.empty
  where
  fns = Array.mapMaybe
    (\d -> case d of
      GoFunctionDecl fn
        | fn.name.owner == ownerTag
        , TypeNativeArray _ <- fn.result ->
            Just { name: fn.name.name, body: normBodyOf fn }
      _ -> Nothing)
    decls

  go iter acc
    | iter >= 4 = acc
    | otherwise =
        let
          next = foldl
            (\s fn ->
              if Set.member fn.name s then s
              else if bodyAlwaysReturnsFresh s fn.body then Set.insert fn.name s
              else s)
            acc
            fns
        in
          if Set.size next == Set.size acc then acc else go (iter + 1) next

  bodyAlwaysReturnsFresh freshSet body = case bodyStmtsOf body of
    Nothing -> false
    Just stmts ->
      let
        freshVars = foldl
          (\vs s -> case s of
            GoAssign v rhs | isFreshSliceExpr freshSet rhs -> Set.insert v vs
            _ -> vs)
          Set.empty
          stmts
        hasReturn = Array.any stmtHasReturn stmts
        allFresh = Array.all (stmtReturnsOnlyFresh freshSet freshVars) stmts
      in
        hasReturn && allFresh

  stmtHasReturn = case _ of
    GoReturn _ -> true
    GoBlock ss -> Array.any stmtHasReturn ss
    GoIfElse _ y n -> Array.any stmtHasReturn y || Array.any stmtHasReturn n
    GoFor _ ss -> Array.any stmtHasReturn ss
    GoForRange _ ss -> Array.any stmtHasReturn ss
    _ -> false

  stmtReturnsOnlyFresh freshSet freshVars = case _ of
    GoReturn e -> case e of
      GoVar v -> Set.member v freshVars
      other -> isFreshSliceExpr freshSet other
    GoBlock ss -> Array.all (stmtReturnsOnlyFresh freshSet freshVars) ss
    GoIfElse _ y n -> Array.all (stmtReturnsOnlyFresh freshSet freshVars) y && Array.all (stmtReturnsOnlyFresh freshSet freshVars) n
    GoFor _ ss -> Array.all (stmtReturnsOnlyFresh freshSet freshVars) ss
    GoForRange _ ss -> Array.all (stmtReturnsOnlyFresh freshSet freshVars) ss
    GoFuncLit _ _ _ _ -> true
    GoFuncBlock _ _ _ -> true
    _ -> true

collectReadOnlySliceParams :: String -> Array GoDecl -> ReadOnlyMap
collectReadOnlySliceParams ownerTag decls = go 0 Map.empty
  where
  fns = Array.mapMaybe
    (\d -> case d of
      GoFunctionDecl fn | fn.name.owner == ownerTag ->
        let
          sliceParams = Array.mapMaybe
            (\(Tuple idx (Tuple pName pTy)) -> case pTy of
              TypeNativeArray _ | isSimpleIdent pName -> Just (Tuple idx pName)
              _ -> Nothing)
            (Array.mapWithIndex Tuple fn.params)
        in
          if Array.null sliceParams then Nothing
          else Just { name: fn.name.name, sliceParams, body: normBodyOf fn }
      _ -> Nothing)
    decls

  go iter acc
    | iter >= 4 = acc
    | otherwise =
        let
          next = foldl
            (\m fn ->
              let
                good = Set.fromFoldable $ Array.mapMaybe
                  (\(Tuple idx pName) ->
                    if isReadOnlySliceParam acc pName fn.body then Just idx else Nothing)
                  fn.sliceParams
              in
                if Set.isEmpty good then m else Map.insert fn.name good m)
            acc
            fns
        in
          if next == acc then acc else go (iter + 1) next

isReadOnlySliceParam :: ReadOnlyMap -> String -> GoExpr -> Boolean
isReadOnlySliceParam roMap param body = case bodyStmtsOf body of
  Nothing -> false
  Just stmts -> (checkStmts (Set.singleton param) stmts).ok
  where
  checkStmts tracked stmts =
    foldl step { ok: true, tracked } stmts
    where
    step acc stmt
      | not acc.ok = acc
      | otherwise = case stmt of
          GoMutate "_" (GoVar v) | Set.member v acc.tracked -> acc
          GoAssign v (GoVar src)
            | Set.member src acc.tracked && isSimpleIdent v && not (Set.member v acc.tracked) ->
                acc { tracked = Set.insert v acc.tracked }
          GoAssign _ rhs ->
            if exprUsesTrackedReadOnly acc.tracked rhs then acc else acc { ok = false }
          GoMutate lhs rhs ->
            if Array.any (\v -> containsIdent v lhs) (Array.fromFoldable acc.tracked) then
              acc { ok = false }
            else if exprUsesTrackedReadOnly acc.tracked rhs then acc
            else acc { ok = false }
          GoReturn e ->
            if exprUsesTrackedReadOnly acc.tracked e then acc else acc { ok = false }
          GoBlock ss ->
            let r = checkStmts acc.tracked ss
            in acc { ok = r.ok }
          GoIfElse c y n ->
            if not (exprUsesTrackedReadOnly acc.tracked c) then acc { ok = false }
            else
              let
                ry = checkStmts acc.tracked y
                rn = checkStmts acc.tracked n
              in acc { ok = ry.ok && rn.ok }
          GoFor _ ss ->
            let r = checkStmts acc.tracked ss
            in acc { ok = r.ok }
          GoForRange hdr ss ->
            let
              hdrOk =
                not (Array.any (\v -> containsIdent v hdr) (Array.fromFoldable acc.tracked))
                  || isSafeRangeHeader acc.tracked hdr
              r = checkStmts acc.tracked ss
            in
              acc { ok = hdrOk && r.ok }
          other ->
            if not (mentionsAnyVar acc.tracked other) then acc
            else if exprUsesTrackedReadOnly acc.tracked other then acc
            else acc { ok = false }

  isSafeRangeHeader tracked hdr =
    case String.indexOf (Pattern ":= range ") hdr of
      Just idx ->
        let target = String.trim (String.drop (idx + 9) hdr)
        in Set.member target tracked
      Nothing -> false

  exprUsesTrackedReadOnly tracked = goExpr
    where
    goExpr e
      | not (mentionsAnyVar tracked e) = true
      | otherwise = case e of
          GoCall (GoVar "len") [ GoVar v ] | Set.member v tracked -> true
          GoCall (GoVar "cap") [ GoVar v ] | Set.member v tracked -> true
          GoIndex (GoVar v) idx | Set.member v tracked -> goExpr idx
          GoCall (GoRef (SymbolReference sym)) args ->
            case Map.lookup sym.name roMap of
              Just roIdxs ->
                Array.all
                  (\(Tuple idx arg) -> case arg of
                    GoVar v | Set.member v tracked -> Set.member idx roIdxs
                    other -> goExpr other)
                  (Array.mapWithIndex Tuple args)
              Nothing -> false
          GoCall (GoSelector (GoVar "gopurs_runtime") "ParForRanges") [ nArg, minArg, lblArg, GoFuncLit _ bodyStmts retExpr _ ] ->
            goExpr nArg && goExpr minArg && goExpr lblArg && (checkStmts tracked bodyStmts).ok && goExpr retExpr
          GoCall fn args -> goExpr fn && Array.all goExpr args
          GoBinOp _ l r -> goExpr l && goExpr r
          GoPrefixOp _ x -> goExpr x
          GoSelector o _ -> goExpr o
          GoStructAccess o _ -> goExpr o
          GoRecordFieldAccess o _ -> goExpr o
          GoRecordDict _ ps -> Array.all (goExpr <<< snd) ps
          GoStructValue _ _ args -> Array.all goExpr args
          GoConstructor _ _ _ args -> Array.all goExpr args
          GoTypeAssertion x _ -> goExpr x
          GoIndex o i -> goExpr o && goExpr i
          GoVar v -> not (Set.member v tracked)
          GoRaw { text } -> rawOnlyPassesTrackedToRoCalls roMap tracked text
          _ -> false

-- Check that every identifier occurrence of any `v` in `tracked` inside a
-- `GoRaw` expression (such as a slice literal `[c 0, c 1, c 2, c 3, c 4]`)
-- appears exclusively as a read-only argument to `len(v)` or a same-module
-- call `fn(..., v, ...)` whose corresponding parameter index is in `roMap`.
rawOnlyPassesTrackedToRoCalls :: ReadOnlyMap -> Set String -> String -> Boolean
rawOnlyPassesTrackedToRoCalls roMap tracked text =
  Array.all checkIdent (Array.fromFoldable tracked)
  where
  txtLen = CU.length text

  checkIdent ident =
    let
      idLen = CU.length ident
      pat = Pattern ident
      search pos
        | pos + idLen > txtLen = true
        | otherwise = case CU.indexOf' pat pos text of
            Nothing -> true
            Just idx ->
              let
                prevOk = idx == 0 || case CU.charAt (idx - 1) text of
                  Just c -> not (isIdentChar c)
                  Nothing -> true
                nextPos = idx + idLen
                nextOk = nextPos >= txtLen || case CU.charAt nextPos text of
                  Just c -> not (isIdentChar c)
                  Nothing -> true
              in
                if prevOk && nextOk then
                  isSafeCallArg idx nextPos && search nextPos
                else
                  search (idx + 1)
    in
      if idLen == 0 then true else search 0

  isSafeCallArg idx nextPos =
    let
      afterWs = skipSpacesFwd nextPos
      afterOk = case CU.charAt afterWs text of
        Just c -> c == ',' || c == ')'
        Nothing -> false
    in
      afterOk && case findEnclosingCall idx of
        Nothing -> false
        Just { fnName, argIdx } ->
          (fnName == "len" && argIdx == 0)
            || case Map.lookup fnName roMap of
                Just roIdxs -> Set.member argIdx roIdxs
                Nothing -> false

  skipSpacesFwd i = case CU.charAt i text of
    Just c | c == ' ' || c == '\t' || c == '\n' -> skipSpacesFwd (i + 1)
    _ -> i

  -- Scan backwards from `idx` to find the enclosing `fnName(` and count top-level
  -- commas to obtain the exact argument index.
  findEnclosingCall idx = goBack (idx - 1) 0 0
    where
    goBack i depth commas
      | i < 0 = Nothing
      | otherwise = case CU.charAt i text of
          Nothing -> Nothing
          Just ')' -> goBack (i - 1) (depth + 1) commas
          Just '}' -> goBack (i - 1) (depth + 1) commas
          Just ']' -> goBack (i - 1) (depth + 1) commas
          Just '{' -> if depth == 0 then Nothing else goBack (i - 1) (depth - 1) commas
          Just '[' -> if depth == 0 then Nothing else goBack (i - 1) (depth - 1) commas
          Just '(' ->
            if depth > 0 then goBack (i - 1) (depth - 1) commas
            else
              let
                fnEnd = skipSpacesBack (i - 1)
                fnStart = scanIdentBack fnEnd
                fnName = CU.slice fnStart (fnEnd + 1) text
              in
                if isSimpleIdent fnName then Just { fnName, argIdx: commas }
                else Nothing
          Just ',' ->
            if depth == 0 then goBack (i - 1) 0 (commas + 1)
            else goBack (i - 1) depth commas
          Just _ -> goBack (i - 1) depth commas

  skipSpacesBack i
    | i < 0 = -1
    | otherwise = case CU.charAt i text of
        Just c | c == ' ' || c == '\t' || c == '\n' -> skipSpacesBack (i - 1)
        _ -> i

  scanIdentBack i
    | i < 0 = 0
    | otherwise = case CU.charAt i text of
        Just c | isIdentChar c -> scanIdentBack (i - 1)
        _ -> i + 1

--------------------------------------------------------------------------------
-- 3. Local In-Place `updateAt` Rewrite (Part 1 & Shape 1)
--------------------------------------------------------------------------------

type ParsedUpdateAt =
  { idxVar :: String
  , idxExpr :: GoExpr
  , valVar :: String
  , valExpr :: GoExpr
  , srcVar :: String
  }

parseUpdateAtIIFE :: GoExpr -> Maybe ParsedUpdateAt
parseUpdateAtIIFE = case _ of
  GoCall (GoFuncLit [] stmts (GoStructValue "Data.Maybe.Maybe" _ [ GoVar outV, GoRaw { text: "true" } ]) (TypeStructValue "Data.Maybe.Maybe" [ TypeNativeArray _, TypeBool ])) [] ->
    let
      clean = Array.filter (\s -> case s of
        GoMutate "_" (GoVar _) -> false
        _ -> true) stmts
    in case clean of
      [ GoAssign idxVar idxExpr
      , GoAssign valVar valExpr
      , GoAssign srcAlias (GoVar srcVar)
      , GoIfElse (GoRaw { text: condTxt }) [ GoReturn (GoStructValue "Data.Maybe.Maybe" _ [ _, GoRaw { text: "false" } ]) ] []
      , GoAssign outVar2 _
      , GoRaw { text: copyTxt }
      , GoMutate mutLhs (GoVar mutVal)
      ]
        | outVar2 == outV
        , mutVal == valVar
        , mutLhs == (outV <> "[" <> idxVar <> "]")
        , String.contains (Pattern ("uint64(" <> idxVar <> ") >= uint64(len(" <> srcAlias <> "))")) condTxt
        , String.contains (Pattern ("copy(" <> outV <> ", " <> srcAlias <> ")")) copyTxt
        , isSimpleIdent srcVar ->
            Just { idxVar, idxExpr, valVar, valExpr, srcVar }
      _ -> Nothing
  _ -> Nothing

-- Rewrite fresh-owned `updateAt` + fallback merge/return patterns in a statement
-- sequence. `initialOwned` contains parameters or outer variables already known
-- to be uniquely owned; fresh local assignments inside `stmts` are added as we
-- scan forward. Returns updated statements and whether any rewrite occurred.
rewriteUpdateAtSeq :: Set String -> ReadOnlyMap -> Set String -> Array GoExpr -> { changed :: Boolean, stmts :: Array GoExpr }
rewriteUpdateAtSeq freshFns roMap initialOwned stmts0 = go 0 initialOwned Map.empty [] false
  where
  n = Array.length stmts0

  -- `aliases` maps a source owned var to read-only local alias vars created before `updateAt`
  -- (e.g. `arrayIndex_arg_3 := c1_3_0`). All aliases must be dead after the `updateAt` merge.
  go idx owned aliases out changed
    | idx >= n = { changed, stmts: out }
    | otherwise = case Array.index stmts0 idx of
        Nothing -> { changed, stmts: out }
        Just stmt ->
          case stmt of
            GoAssign maybeVar rhs
              | Just upd <- parseUpdateAtIIFE rhs
              , Set.member upd.srcVar owned ->
                  case tryRewriteAt idx maybeVar upd owned aliases of
                    Just { consumedEnd, replacement, newOwned } ->
                      go consumedEnd newOwned (Map.delete upd.srcVar aliases) (out <> replacement) true
                    Nothing ->
                      go (idx + 1) (trackEscape owned aliases stmt) aliases (Array.snoc out stmt) changed
            GoAssign v (GoVar src)
              | Set.member src owned && isSimpleIdent v && v /= src ->
                  let
                    aliases' = Map.insertWith Set.union src (Set.singleton v) aliases
                  in
                    go (idx + 1) owned aliases' (Array.snoc out stmt) changed
            GoAssign v rhs ->
              let
                owned1 = trackEscape owned aliases stmt
                owned2 = if isFreshSliceExpr freshFns rhs && isSimpleIdent v then Set.insert v owned1 else owned1
              in
                go (idx + 1) owned2 aliases (Array.snoc out stmt) changed
            _ ->
              go (idx + 1) (trackEscape owned aliases stmt) aliases (Array.snoc out stmt) changed

  trackEscape owned aliases stmt =
    foldl
      (\acc v ->
        let
          vSet = Set.insert v (fromMaybe Set.empty (Map.lookup v aliases))
        in
          if stmtKeepsReadOnly roMap vSet stmt then acc
          else Set.delete v acc)
      owned
      (Array.fromFoldable owned)

  tryRewriteAt idx maybeVar upd owned aliases =
    let
      next0 = idx + 1
      next1 = case Array.index stmts0 next0 of
        Just s | isDiscardOf maybeVar s -> next0 + 1
        _ -> next0
      trackedDead = Set.insert maybeVar (Set.insert upd.srcVar (fromMaybe Set.empty (Map.lookup upd.srcVar aliases)))
      inPlaceCore =
        [ GoAssign upd.idxVar upd.idxExpr
        , GoAssign upd.valVar upd.valExpr
        , GoIfElse
            (rawGo ("uint64(" <> upd.idxVar <> ") < uint64(len(" <> upd.srcVar <> "))"))
            [ GoMutate (upd.srcVar <> "[" <> upd.idxVar <> "]") (GoVar upd.valVar) ]
            []
        ]
    in
      -- Case A: `var __t []T; if !(maybe.V1) { __t = src } else { __t = maybe.V0 }`
      case Array.index stmts0 next1, Array.index stmts0 (next1 + 1) of
        Just (GoRaw { text: varDeclTxt }), Just (GoIfElse cond yes no)
          | Just tmpVar <- matchVarDecl varDeclTxt
          , isFallbackAssign maybeVar upd.srcVar tmpVar cond yes no ->
              let
                after = Array.drop (next1 + 2) stmts0
              in
                if Array.any (mentionsAnyVar trackedDead) after then Nothing
                else
                  let
                    -- Look ahead for immediate alias `c2 := __t` so `c2` inherits ownership cleanly.
                    baseOwned = Set.insert tmpVar (Set.delete upd.srcVar owned)
                  in
                    Just
                      { consumedEnd: next1 + 2
                      , replacement: inPlaceCore <> [ GoAssign tmpVar (GoVar upd.srcVar) ]
                      , newOwned: baseOwned
                      }
        -- Case B: tail return `if !(maybe.V1) { return src } else { return maybe.V0 }`
        Just (GoIfElse cond yes no), _
          | isFallbackReturn maybeVar upd.srcVar cond yes no ->
              let
                after = Array.drop (next1 + 1) stmts0
              in
                if Array.any (mentionsAnyVar trackedDead) after then Nothing
                else
                  Just
                    { consumedEnd: next1 + 1
                    , replacement: inPlaceCore <> [ GoReturn (GoVar upd.srcVar) ]
                    , newOwned: Set.delete upd.srcVar owned
                    }
        _, _ -> Nothing

  matchVarDecl txt =
    let t = String.trim txt
    in case String.stripPrefix (Pattern "var ") t of
      Just rest -> case String.indexOf (Pattern " ") rest of
        Just sp ->
          let v = String.take sp rest
          in if isSimpleIdent v && not (String.contains (Pattern "=") rest) then Just v else Nothing
        Nothing -> Nothing
      Nothing -> Nothing

  isFieldOf maybeVar field = case _ of
    GoSelector (GoVar m) f -> m == maybeVar && f == field
    GoStructAccess (GoVar m) f -> m == maybeVar && f == field
    _ -> false

  isNegV1 maybeVar = case _ of
    GoPrefixOp "!" inner -> isFieldOf maybeVar "V1" inner
    GoBinOp "==" inner (GoRaw { text: "false" }) -> isFieldOf maybeVar "V1" inner
    GoBinOp "!=" inner (GoRaw { text: "true" }) -> isFieldOf maybeVar "V1" inner
    _ -> false

  isPosV1 maybeVar = isFieldOf maybeVar "V1"

  isV0Of maybeVar = isFieldOf maybeVar "V0"

  isFallbackAssign maybeVar srcVar tmpVar cond yes no =
    (isNegV1 maybeVar cond
      && yes == [ GoMutate tmpVar (GoVar srcVar) ]
      && case no of
          [ GoMutate t rhs ] -> t == tmpVar && isV0Of maybeVar rhs
          _ -> false)
    || (isPosV1 maybeVar cond
      && (case yes of
          [ GoMutate t rhs ] -> t == tmpVar && isV0Of maybeVar rhs
          _ -> false)
      && no == [ GoMutate tmpVar (GoVar srcVar) ])

  isFallbackReturn maybeVar srcVar cond yes no =
    (isNegV1 maybeVar cond
      && yes == [ GoReturn (GoVar srcVar) ]
      && case no of
          [ GoReturn rhs ] -> isV0Of maybeVar rhs
          _ -> false)
    || (isPosV1 maybeVar cond
      && (case yes of
          [ GoReturn rhs ] -> isV0Of maybeVar rhs
          _ -> false)
      && no == [ GoReturn (GoVar srcVar) ])

stmtKeepsReadOnly :: ReadOnlyMap -> Set String -> GoExpr -> Boolean
stmtKeepsReadOnly roMap tracked stmt =
  if not (mentionsAnyVar tracked stmt) then true
  else case stmt of
    GoMutate "_" (GoVar v) | Set.member v tracked -> true
    GoAssign _ rhs -> exprReadOnly rhs
    GoMutate lhs rhs ->
      not (Array.any (\v -> containsIdent v lhs) (Array.fromFoldable tracked)) && exprReadOnly rhs
    GoIfElse c y n ->
      exprReadOnly c && Array.all (stmtKeepsReadOnly roMap tracked) y && Array.all (stmtKeepsReadOnly roMap tracked) n
    GoBlock ss -> Array.all (stmtKeepsReadOnly roMap tracked) ss
    _ -> false
  where
  exprReadOnly e
    | not (mentionsAnyVar tracked e) = true
    | otherwise = case e of
        GoCall (GoVar "len") [ GoVar v ] | Set.member v tracked -> true
        GoIndex (GoVar v) idx | Set.member v tracked -> exprReadOnly idx
        GoCall (GoRef (SymbolReference sym)) args ->
          case Map.lookup sym.name roMap of
            Just roIdxs ->
              Array.all
                (\(Tuple i arg) -> case arg of
                  GoVar v | Set.member v tracked -> Set.member i roIdxs
                  other -> exprReadOnly other)
                (Array.mapWithIndex Tuple args)
            Nothing -> false
        GoCall fn args -> exprReadOnly fn && Array.all exprReadOnly args
        GoBinOp _ l r -> exprReadOnly l && exprReadOnly r
        GoPrefixOp _ x -> exprReadOnly x
        GoSelector o _ -> exprReadOnly o
        GoStructAccess o _ -> exprReadOnly o
        GoRecordFieldAccess o _ -> exprReadOnly o
        GoRecordDict _ ps -> Array.all (exprReadOnly <<< snd) ps
        GoStructValue _ _ args -> Array.all exprReadOnly args
        GoConstructor _ _ _ args -> Array.all exprReadOnly args
        GoIndex o i -> exprReadOnly o && exprReadOnly i
        GoVar v -> not (Set.member v tracked)
        _ -> false

--------------------------------------------------------------------------------
-- 4. On-Demand `__own` Companion Analysis (Shapes 1, 2, 3, and 4 Fixpoint)
--------------------------------------------------------------------------------

buildOwnCatalog :: String -> String -> Set String -> ReadOnlyMap -> Array GoDecl -> Map String OwnInfo
buildOwnCatalog modNameStr ownerTag freshFns roMap decls =
  let
    fns = Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn
          | fn.name.owner == ownerTag
          , not (String.contains (Pattern "___gopurs_cold_") fn.name.name)
          , not (callsSelf fn.name.name fn.body) ->
              Just fn
        _ -> Nothing)
      decls
    base = foldl
      (\acc fn -> case analyzeLeafOwnFn modNameStr freshFns roMap fn of
        Just info -> Map.insert info.origName info acc
        Nothing -> acc)
      Map.empty
      fns
  in
    expandComposed 0 fns base
  where
  expandComposed iter fns catalog
    | iter >= 4 = catalog
    | otherwise =
        let
          next = foldl
            (\acc fn ->
              if Map.member fn.name.name acc then acc
              else case analyzeComposedOwnFn modNameStr freshFns roMap acc fn of
                Just info -> Map.insert info.origName info acc
                Nothing -> acc)
            catalog
            fns
        in
          if Map.size next == Map.size catalog then catalog
          else expandComposed (iter + 1) fns next

mkOwnInfo :: String -> { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr } -> Array Int -> Set String -> GoExpr -> OwnInfo
mkOwnInfo modNameStr fn ownedParams deps newBody =
  let
    ownName = fn.name.name <> "__own"
    ownSym = generated modNameStr ownName
  in
    { origName: fn.name.name
    , ownName
    , ownSym
    , ownedParams
    , deps
    , ownDecl: GoFunctionDecl
        { name: ownSym
        , params: fn.params
        , result: fn.result
        , body: newBody
        }
    }

analyzeLeafOwnFn
  :: String
  -> Set String
  -> ReadOnlyMap
  -> { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr }
  -> Maybe OwnInfo
analyzeLeafOwnFn modNameStr freshFns roMap fn = case fn.result of
  TypeNativeArray elemTy ->
    let
      normBody = normBodyOf fn
      matchingParams = Array.mapMaybe
        (\(Tuple idx (Tuple pName pTy)) ->
          if pTy == TypeNativeArray elemTy && isSimpleIdent pName then Just (Tuple idx pName)
          else Nothing)
        (Array.mapWithIndex Tuple fn.params)
    in
      Array.findMap
        (\(Tuple pIdx pName) ->
          case tryShape1UpdateAt modNameStr freshFns roMap fn pIdx pName normBody of
            Just info -> Just info
            Nothing -> case tryShape2Map modNameStr roMap fn elemTy pIdx pName normBody of
              Just info -> Just info
              Nothing -> tryShape3ConstBind modNameStr roMap fn elemTy pIdx pName normBody)
        matchingParams
  _ -> Nothing

-- Shape 1: `updateAt` + fallback tail return on owned parameter `pName`.
tryShape1UpdateAt
  :: String
  -> Set String
  -> ReadOnlyMap
  -> { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr }
  -> Int
  -> String
  -> GoExpr
  -> Maybe OwnInfo
tryShape1UpdateAt modNameStr freshFns roMap fn pIdx pName normBody = do
  stmts <- bodyStmtsOf normBody
  let r = rewriteUpdateAtSeq freshFns roMap (Set.singleton pName) stmts
  if r.changed then Just (mkOwnInfo modNameStr fn [ pIdx ] Set.empty (GoBlock r.stmts))
  else Nothing

-- Shape 2: `map` / `mapWithIndex` over owned parameter `pName` returning same `[]T`.
--   2a (pointwise): overwrite `pName` in place (`res_go := arr_go`) for ALL types & lengths.
--   2b (stencil): stack scratch `[capN]T` (<= 4 KiB) + `copy(arr_go, __own_buf[:len(arr_go)])`
--                 for `len(arr_go) <= capN`, fallback to `make` above `capN`.
tryShape2Map
  :: String
  -> ReadOnlyMap
  -> { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr }
  -> GoType
  -> Int
  -> String
  -> GoExpr
  -> Maybe OwnInfo
tryShape2Map modNameStr roMap fn elemTy pIdx pName normBody = do
  stmts <- bodyStmtsOf normBody
  parsed <- parseMapBody pName stmts
  let
    aliasSet = Set.fromFoldable [ pName, parsed.arrValVar, parsed.arrGoVar ]
    prefixSafe = Array.all (stmtKeepsReadOnly roMap aliasSet) parsed.prefix
  if not prefixSafe then Nothing
  else if isPointwiseLoop aliasSet parsed.arrGoVar parsed.loopStmt then
    let
      newStmts =
        parsed.prefix
        <> parsed.arrBindStmts
        <> [ GoAssign parsed.resVar (GoVar parsed.arrGoVar)
           , parsed.loopStmt
           , GoReturn (GoVar parsed.resVar)
           ]
    in
      Just (mkOwnInfo modNameStr fn [ pIdx ] Set.empty (GoBlock newStmts))
  else do
    capN <- maxStackElemsFor elemTy
    seqLoop <- extractSeqMapLoop parsed.loopStmt
    if exprHasNestedGoFor seqLoop then Nothing
    else
      let
        bufVar = "__own_buf"
        elemTyStr = goTypeToStr elemTy
        elemImps = collectTypeImports elemTy
        stackLoop = renameBranchLabels "own" (replaceVarInMutLhs parsed.resVar bufVar seqLoop)
        fastBranch =
          [ GoRaw { text: "var " <> bufVar <> " [" <> show capN <> "]" <> elemTyStr, imports: elemImps }
          , stackLoop
          , rawGo ("copy(" <> parsed.arrGoVar <> ", " <> bufVar <> "[:len(" <> parsed.arrGoVar <> ")])")
          , GoReturn (GoVar parsed.arrGoVar)
          ]
        newStmts =
          parsed.prefix
          <> parsed.arrBindStmts
          <> [ GoIfElse (rawGo ("len(" <> parsed.arrGoVar <> ") <= " <> show capN)) fastBranch []
             , parsed.makeStmt
             , parsed.loopStmt
             , GoReturn (GoVar parsed.resVar)
             ]
      in
        Just (mkOwnInfo modNameStr fn [ pIdx ] Set.empty (GoBlock newStmts))
  where
  parseMapBody p ss = do
    u1 <- Array.unsnoc ss
    retVar <- case u1.last of
      GoReturn (GoVar v) -> Just v
      _ -> Nothing
    u2 <- Array.unsnoc u1.init
    let loopStmt = u2.last
    u3 <- Array.unsnoc u2.init
    case u3.last of
      makeStmt@(GoAssign resVar (GoCall (GoVar "make") [ _, GoCall (GoVar "len") [ lenArg ] ]))
        | resVar == retVar
        , Just arrGoVar <- extractVarOrRawIdent lenArg ->
            findArrBinds p arrGoVar u3.init >>= \{ prefix, arrValVar, arrBindStmts } ->
              Just { prefix, arrValVar, arrGoVar, arrBindStmts, resVar, makeStmt, loopStmt }
      _ -> Nothing

  extractVarOrRawIdent = case _ of
    GoVar v | isSimpleIdent v -> Just v
    GoRaw { text } ->
      let t = String.trim text
      in if isSimpleIdent t then Just t else Nothing
    _ -> Nothing

  findArrBinds p arrGoVar ss =
    let
      trimmed = case Array.last ss of
        Just s | isDiscardOf arrGoVar s -> Array.dropEnd 1 ss
        _ -> ss
    in case Array.unsnoc trimmed of
      Just { init: s1, last: sArrGo@(GoAssign vGo (GoVar arrValVar)) } | vGo == arrGoVar ->
        if arrValVar == p then
          Just { prefix: s1, arrValVar: p, arrBindStmts: [ sArrGo, GoMutate "_" (GoVar arrGoVar) ] }
        else
          let
            t1 = case Array.last s1 of
              Just s | isDiscardOf arrValVar s -> Array.dropEnd 1 s1
              _ -> s1
          in case Array.unsnoc t1 of
            Just { init: prefix, last: sArrVal@(GoAssign vVal (GoVar src)) } | vVal == arrValVar && src == p ->
              Just
                { prefix
                , arrValVar
                , arrBindStmts: [ sArrVal, GoMutate "_" (GoVar arrValVar), sArrGo, GoMutate "_" (GoVar arrGoVar) ]
                }
            _ -> Nothing
      _ -> Nothing

  isPointwiseLoop aliasSet arrGoVar = case _ of
    GoForRange hdr body ->
      isRangeOver arrGoVar hdr && not (Array.any (mentionsAnyVar aliasSet) body)
    GoIfElse _ [ GoCall (GoSelector (GoVar "gopurs_runtime") "ParForRanges") [ _, _, _, GoFuncLit _ [ GoForRange _ parBody ] _ _ ] ] [ GoForRange hdr seqBody ] ->
      isRangeOver arrGoVar hdr
        && not (Array.any (mentionsAnyVar aliasSet) seqBody)
        && parBodyPointwise aliasSet arrGoVar parBody
    _ -> false

  isRangeOver arrGoVar hdr =
    case String.indexOf (Pattern ":= range ") hdr of
      Just idx -> String.trim (String.drop (idx + 9) hdr) == arrGoVar
      Nothing -> false

  parBodyPointwise aliasSet arrGoVar parBody = case Array.uncons parBody of
    Just { head: GoAssign _ (GoIndex (GoVar src) _), tail } | src == arrGoVar ->
      not (Array.any (mentionsAnyVar aliasSet) tail)
    _ -> false

  extractSeqMapLoop = case _ of
    l@(GoForRange _ _) -> Just l
    GoIfElse _ _ [ l@(GoForRange _ _) ] -> Just l
    _ -> Nothing

  replaceVarInMutLhs fromVar toVar = goExpr
    where
    goExpr = case _ of
      GoMutate lhs rhs ->
        let
          lhs' = case String.stripPrefix (Pattern (fromVar <> "[")) lhs of
            Just rest -> toVar <> "[" <> rest
            Nothing -> lhs
        in GoMutate lhs' (goExpr rhs)
      other -> mapGoExprChildren goExpr other

-- Shape 3: Constant-bound single or doubly-nested `ArrayBindArray` with owned
-- parameter `pName` of the same slice type `[]T`, within the 4 KiB stack budget.
tryShape3ConstBind
  :: String
  -> ReadOnlyMap
  -> { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr }
  -> GoType
  -> Int
  -> String
  -> GoExpr
  -> Maybe OwnInfo
tryShape3ConstBind modNameStr roMap fn elemTy pIdx pName normBody = do
  capN <- maxStackElemsFor elemTy
  stmts <- bodyStmtsOf normBody
  u1 <- Array.unsnoc stmts
  retVar <- case u1.last of
    GoReturn (GoVar v) -> Just v
    _ -> Nothing
  u2 <- Array.unsnoc u1.init
  Tuple outerHdr outerBody <- case u2.last of
    GoForRange h b -> Just (Tuple h b)
    _ -> Nothing
  u3 <- Array.unsnoc u2.init
  resVar <- case u3.last of
    GoAssign rv (GoCall (GoVar "make") [ _, GoInt 0, _ ]) -> Just rv
    _ -> Nothing
  let beforeMake = u3.init
  if resVar /= retVar then Nothing
  else do
    { outerCount } <- parseConstRangeSetup outerHdr beforeMake
    -- Verify `pName` is proven read-only and non-escaping across the entire function.
    let pReadOnly = maybe false (Set.member pIdx) (Map.lookup fn.name.name roMap)
    if not pReadOnly then Nothing
    else do
      -- Rewrite append-only loop body to write into `__own_buf[__own_idx]`.
      { totalCount, rewrittenBody } <- rewriteCountedAppendBody resVar "__own_buf" "__own_idx" outerCount outerBody
      if totalCount < 1 || totalCount > capN then Nothing
      else
        let
          elemTyStr = goTypeToStr elemTy
          elemImps = collectTypeImports elemTy
          sliceTyStr = goTypeToStr (TypeNativeArray elemTy)
          newStmts =
            beforeMake
            <> [ GoRaw { text: "var __own_buf [" <> show totalCount <> "]" <> elemTyStr, imports: elemImps }
               , GoAssign "__own_idx" (GoInt 0)
               , GoForRange outerHdr rewrittenBody
               , GoIfElse (rawGo ("len(" <> pName <> ") == __own_idx"))
                   [ rawGo ("copy(" <> pName <> ", __own_buf[:__own_idx])")
                   , GoReturn (GoVar pName)
                   ]
                   []
               , GoAssign "__own_out" (GoRaw { text: "make(" <> sliceTyStr <> ", __own_idx)", imports: elemImps })
               , rawGo "copy(__own_out, __own_buf[:__own_idx])"
               , GoReturn (GoVar "__own_out")
               ]
        in
          Just (mkOwnInfo modNameStr fn [ pIdx ] Set.empty (GoBlock newStmts))

extractConstInt :: GoExpr -> Maybe Int
extractConstInt = case _ of
  GoInt n -> Just n
  GoCall (GoVar "int64") [ GoInt n ] -> Just n
  GoPrefixOp "-" (GoInt n) -> Just (-n)
  GoCall (GoVar "int64") [ GoPrefixOp "-" (GoInt n) ] -> Just (-n)
  _ -> Nothing

parseConstRangeSetup :: String -> Array GoExpr -> Maybe { prefix :: Array GoExpr, outerCount :: Int }
parseConstRangeSetup loopHdr stmts = do
  -- Match trailing `ab_lo := int64(A); ab_hi := int64(B); ab_step := int64(1); ab_len := ...; if ab_lo > ab_hi { ... }`
  let
    cleanLen = Array.length stmts
  if cleanLen < 5 then Nothing
  else
    let
      -- Allow optional `_ = ab_len` emitted inside inner loops
      sNoDisc = case Array.last stmts of
        Just (GoMutate "_" (GoVar _)) -> Array.dropEnd 1 stmts
        _ -> stmts
      tail5 = Array.takeEnd 5 sNoDisc
      prefix = Array.dropEnd 5 sNoDisc
    in case tail5 of
      [ GoAssign loVar loExpr
      , GoAssign hiVar hiExpr
      , GoAssign _ _
      , GoAssign lenVar _
      , GoIfElse (GoBinOp ">" (GoVar loV2) (GoVar hiV2)) _ []
      ]
        | Just loVal <- extractConstInt loExpr
        , Just hiVal <- extractConstInt hiExpr
        , loV2 == loVar && hiV2 == hiVar && containsIdent lenVar loopHdr ->
            let cnt = if loVal <= hiVal then hiVal - loVal + 1 else loVal - hiVal + 1
            in if cnt > 0 then Just { prefix, outerCount: cnt } else Nothing
      _ ->
        -- Also handle `_ = ab_len` positioned BEFORE `if ab_lo > ab_hi` (as in inner fused loops).
        let tail6 = Array.takeEnd 6 stmts
            prefix6 = Array.dropEnd 6 stmts
        in case tail6 of
          [ GoAssign loVar loExpr
          , GoAssign hiVar hiExpr
          , GoAssign _ _
          , GoAssign lenVar _
          , GoMutate "_" (GoVar lenV2)
          , GoIfElse (GoBinOp ">" (GoVar loV2) (GoVar hiV2)) _ []
          ]
            | Just loVal <- extractConstInt loExpr
            , Just hiVal <- extractConstInt hiExpr
            , lenV2 == lenVar && loV2 == loVar && hiV2 == hiVar && containsIdent lenVar loopHdr ->
                let cnt = if loVal <= hiVal then hiVal - loVal + 1 else loVal - hiVal + 1
                in if cnt > 0 then Just { prefix: prefix6, outerCount: cnt } else Nothing
          _ -> Nothing

-- Rewrite either a single loop body ending in `resVar = append(resVar, elem)`
-- or an outer loop containing a single constant-bound inner `GoForRange` whose
-- body ends in `resVar = append(resVar, elem)`. Fails closed if `resVar` is
-- referenced anywhere else.
rewriteCountedAppendBody :: String -> String -> String -> Int -> Array GoExpr -> Maybe { totalCount :: Int, rewrittenBody :: Array GoExpr }
rewriteCountedAppendBody resVar bufVar idxVar outerCount body =
  case Array.unsnoc body of
    -- Single-level: last stmt is `resVar = append(resVar, elem)`
    Just { init, last: GoMutate lhs (GoCall (GoVar "append") [ GoVar v, elemExpr ]) }
      | lhs == resVar && v == resVar
      , not (Array.any (exprMentionsIdent resVar) init)
      , not (exprMentionsIdent resVar elemExpr) ->
          Just
            { totalCount: outerCount
            , rewrittenBody: init <> [ GoMutate (bufVar <> "[" <> idxVar <> "]") elemExpr, rawGo (idxVar <> "++") ]
            }
    -- Two-level nested constant-bound `ArrayBindArray` (e.g. theta / pi / chi)
    Just { init: beforeInner, last: GoForRange innerHdr innerBody }
      | not (Array.any (exprMentionsIdent resVar) beforeInner) -> do
          { outerCount: innerCount } <- parseConstRangeSetup innerHdr beforeInner
          uInner <- Array.unsnoc innerBody
          case uInner.last of
            GoMutate lhs (GoCall (GoVar "append") [ GoVar v, elemExpr ])
              | lhs == resVar && v == resVar
              , not (Array.any (exprMentionsIdent resVar) uInner.init)
              , not (exprMentionsIdent resVar elemExpr) ->
                  Just
                    { totalCount: outerCount * innerCount
                    , rewrittenBody: beforeInner <> [ GoForRange innerHdr (uInner.init <> [ GoMutate (bufVar <> "[" <> idxVar <> "]") elemExpr, rawGo (idxVar <> "++") ]) ]
                    }
            _ -> Nothing
    _ -> Nothing

-- Shape 4: Composed `__own` companions (4a nested chain, 4b straight-line
-- multi-step pipeline, 4c range-fold loop).
analyzeComposedOwnFn
  :: String
  -> Set String
  -> ReadOnlyMap
  -> Map String OwnInfo
  -> { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr }
  -> Maybe OwnInfo
analyzeComposedOwnFn modNameStr freshFns roMap catalog fn =
  let normBody = normBodyOf fn
  in case tryShape4aNestedChain modNameStr catalog fn normBody of
    Just info -> Just info
    Nothing -> case tryShape4cRangeFoldOwn modNameStr catalog fn normBody of
      Just info -> Just info
      Nothing -> tryShape4bPipeline modNameStr freshFns roMap catalog fn normBody

-- Shape 4a: `return f_m(..., f_1(..., p))`
tryShape4aNestedChain
  :: String
  -> Map String OwnInfo
  -> { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr }
  -> GoExpr
  -> Maybe OwnInfo
tryShape4aNestedChain modNameStr catalog fn normBody = case fn.result, bodyStmtsOf normBody of
  TypeNativeArray elemTy, Just [ GoReturn retExpr ] ->
    let
      candidates = Array.mapMaybe
        (\(Tuple idx (Tuple pName pTy)) ->
          if pTy == TypeNativeArray elemTy && isSimpleIdent pName then Just (Tuple idx pName) else Nothing)
        (Array.mapWithIndex Tuple fn.params)
    in
      Array.findMap
        (\(Tuple pIdx pName) -> do
          r <- rewriteLinearCallChain catalog pName retExpr
          if r.count > 0 then
            Just (mkOwnInfo modNameStr fn [ pIdx ] r.deps (GoReturn r.expr))
          else Nothing)
        candidates
  _, _ -> Nothing

-- Rewrite a nested chain `f_m(..., f_1(..., targetVar))` where each `f_i` has a
-- single-owned-param `__own` companion and no sibling arg mentions `targetVar`.
rewriteLinearCallChain :: Map String OwnInfo -> String -> GoExpr -> Maybe { count :: Int, deps :: Set String, expr :: GoExpr }
rewriteLinearCallChain catalog targetVar = go
  where
  go = case _ of
    GoVar v | v == targetVar -> Just { count: 0, deps: Set.empty, expr: GoVar v }
    GoCall (GoRef (SymbolReference sym)) args -> do
      let origName = fromMaybe sym.name (String.stripSuffix (Pattern "__own") sym.name)
      info <- Map.lookup origName catalog
      ownIdx <- case info.ownedParams of
        [ k ] -> Just k
        _ -> Nothing
      let
        siblingsSafe = Array.all
          (\(Tuple i a) -> i == ownIdx || not (exprMentionsIdent targetVar a))
          (Array.mapWithIndex Tuple args)
      if not siblingsSafe then Nothing
      else do
        innerArg <- Array.index args ownIdx
        r <- go innerArg
        args' <- Array.updateAt ownIdx r.expr args
        pure
          { count: r.count + 1
          , deps: Set.insert info.origName r.deps
          , expr: GoCall (GoRef (SymbolReference info.ownSym)) args'
          }
    _ -> Nothing

-- Shape 4c: Range-fold accumulator loop `rf_res := p; for ... { rf_acc := rf_res; ...; rf_res = chain(rf_acc) }; return rf_res`
tryShape4cRangeFoldOwn
  :: String
  -> Map String OwnInfo
  -> { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr }
  -> GoExpr
  -> Maybe OwnInfo
tryShape4cRangeFoldOwn modNameStr catalog fn normBody = case fn.result, bodyStmtsOf normBody of
  TypeNativeArray elemTy, Just stmts -> do
    u1 <- Array.unsnoc stmts
    retVar <- case u1.last of
      GoReturn (GoVar v) -> Just v
      _ -> Nothing
    u2 <- Array.unsnoc u1.init
    Tuple loopHdr loopBody <- case u2.last of
      GoForRange h b -> Just (Tuple h b)
      _ -> Nothing
    u3 <- Array.unsnoc u2.init
    Tuple resVar pName <- case u3.last of
      GoAssign rv (GoVar pn) -> Just (Tuple rv pn)
      _ -> Nothing
    let prefix = u3.init
    if resVar /= retVar then Nothing
    else do
      pIdx <- Array.findIndex (\(Tuple name ty) -> name == pName && ty == TypeNativeArray elemTy) fn.params
      if Array.any (exprMentionsIdent pName) prefix || Array.any (exprMentionsIdent pName) loopBody then Nothing
      else do
        r <- rewriteRangeFoldBody catalog resVar loopBody
        let
          newStmts = prefix <> [ GoAssign resVar (GoVar pName), GoForRange loopHdr r.body, GoReturn (GoVar resVar) ]
        Just (mkOwnInfo modNameStr fn [ pIdx ] r.deps (GoBlock newStmts))
  _, _ -> Nothing

rewriteRangeFoldBody :: Map String OwnInfo -> String -> Array GoExpr -> Maybe { deps :: Set String, body :: Array GoExpr }
rewriteRangeFoldBody catalog resVar body = do
  u <- Array.unsnoc body
  Tuple lhs rhs <- case u.last of
    GoMutate l r -> Just (Tuple l r)
    _ -> Nothing
  let beforeUpdate = u.init
  if lhs /= resVar then Nothing
  else case Array.uncons beforeUpdate of
    Just { head: GoAssign accVar (GoVar src), tail }
      | src == resVar && accVar /= resVar ->
          let
            restSafe = Array.all (\s -> isDiscardOf accVar s || (not (exprMentionsIdent accVar s) && not (exprMentionsIdent resVar s))) tail
          in
            if not restSafe || exprMentionsIdent resVar rhs then Nothing
            else do
              r <- rewriteLinearCallChain catalog accVar rhs
              if r.count > 0 then
                Just
                  { deps: r.deps
                  , body: [ GoAssign accVar (GoVar resVar) ] <> tail <> [ GoMutate resVar r.expr ]
                  }
              else Nothing
    _ -> Nothing

-- Shape 4b: Straight-line multi-step pipeline returning either an owned slice
-- or a closed record of owned slices (e.g. `runRound`).
tryShape4bPipeline
  :: String
  -> Set String
  -> ReadOnlyMap
  -> Map String OwnInfo
  -> { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr }
  -> GoExpr
  -> Maybe OwnInfo
tryShape4bPipeline modNameStr freshFns roMap catalog fn normBody =
  let
    resultOk = case fn.result of
      TypeNativeArray _ -> true
      TypeRecord fields -> Array.any (\(Tuple _ t) -> case t of
        TypeNativeArray _ -> true
        _ -> false) fields
      _ -> false
    sliceParamMap = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple idx (Tuple pName pTy)) -> case pTy of
        TypeNativeArray _ | isSimpleIdent pName -> Just (Tuple pName idx)
        _ -> Nothing)
      (Array.mapWithIndex Tuple fn.params)
  in
    if not resultOk || Map.isEmpty sliceParamMap then Nothing
    else do
      stmts0 <- bodyStmtsOf normBody
      -- Rewrite any straight-line local `updateAt` using fresh or owned params first,
      -- then thread ownership through `__own` calls where consumed vars are dead afterwards.
      let
        initParamSet = Map.keys sliceParamMap
        step1 = rewriteStraightLineCalls freshFns roMap catalog sliceParamMap stmts0
        step2 = rewriteUpdateAtSeq (Set.union freshFns step1.ownRetFns) roMap initParamSet step1.stmts
      if Set.isEmpty step1.consumedParams then Nothing
      else
        let
          ownedIdxs = Array.sort (Array.mapMaybe (\p -> Map.lookup p sliceParamMap) (Array.fromFoldable step1.consumedParams))
        in
          if Array.null ownedIdxs then Nothing
          else Just (mkOwnInfo modNameStr fn ownedIdxs step1.deps (GoBlock step2.stmts))

rewriteStraightLineCalls
  :: Set String
  -> ReadOnlyMap
  -> Map String OwnInfo
  -> Map String Int
  -> Array GoExpr
  -> { stmts :: Array GoExpr, consumedParams :: Set String, deps :: Set String, ownRetFns :: Set String }
rewriteStraightLineCalls freshFns roMap catalog sliceParamMap stmts0 =
  go 0 (Map.keys sliceParamMap) Set.empty Set.empty Set.empty []
  where
  n = Array.length stmts0

  go idx alive consumed deps ownRetFns out
    | idx >= n = { stmts: out, consumedParams: consumed, deps, ownRetFns }
    | otherwise = case Array.index stmts0 idx of
        Nothing -> { stmts: out, consumedParams: consumed, deps, ownRetFns }
        Just stmt ->
          let after = Array.drop (idx + 1) stmts0
          in case stmt of
            GoAssign dstVar (GoCall (GoRef (SymbolReference sym)) args)
              | Just info <- Map.lookup sym.name catalog
              , [ ownIdx ] <- info.ownedParams
              , Just (GoVar srcVar) <- Array.index args ownIdx
              , Set.member srcVar alive
              , not (Array.any (exprMentionsIdent srcVar) after)
              , Array.all (\(Tuple i a) -> i == ownIdx || not (exprMentionsIdent srcVar a)) (Array.mapWithIndex Tuple args) ->
                  let
                    newCall = GoCall (GoRef (SymbolReference info.ownSym)) args
                    alive1 = Set.delete srcVar alive
                    alive2 = if isSimpleIdent dstVar then Set.insert dstVar alive1 else alive1
                    consumed' = if Map.member srcVar sliceParamMap then Set.insert srcVar consumed else consumed
                  in
                    go (idx + 1) alive2 consumed' (Set.insert info.origName deps) (Set.insert info.ownName ownRetFns) (Array.snoc out (GoAssign dstVar newCall))
            _ ->
              let
                alive1 = foldl
                  (\acc v ->
                    if stmtKeepsReadOnly roMap (Set.singleton v) stmt then acc
                    else Set.delete v acc)
                  alive
                  (Array.fromFoldable alive)
                alive2 = case stmt of
                  GoAssign v rhs | isFreshSliceExpr freshFns rhs && isSimpleIdent v -> Set.insert v alive1
                  _ -> alive1
              in
                go (idx + 1) alive2 consumed deps ownRetFns (Array.snoc out stmt)

--------------------------------------------------------------------------------
-- 5. Sound Call-Site Rewriting Across Module Functions
--------------------------------------------------------------------------------

rewriteFunctionDecl
  :: Set String
  -> ReadOnlyMap
  -> Map String OwnInfo
  -> Set String
  -> { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr }
  -> { changed :: Boolean, used :: Set String, fn :: { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr } }
rewriteFunctionDecl freshFns roMap catalog used0 fn =
  let
    normBody = normBodyOf fn
    r1 = rewriteLocalUpdateAtInBody freshFns roMap normBody
    r2 = rewriteRangeFoldLoops freshFns roMap catalog used0 r1.body
    r3 = rewriteTcoLoops freshFns catalog r2.used r2.expr
    r4 = rewriteFreshChainsInExpr freshFns catalog r3.used r3.expr
    r5 = rewriteReadOnlySlices roMap r4.expr
    changed = r1.changed || r2.changed || r3.changed || r4.changed || r5.changed
  in
    if changed then { changed: true, used: r4.used, fn: fn { body = r5.expr } }
    else { changed: false, used: used0, fn }

rewriteLocalUpdateAtInBody :: Set String -> ReadOnlyMap -> GoExpr -> { changed :: Boolean, body :: GoExpr }
rewriteLocalUpdateAtInBody freshFns roMap body = case bodyStmtsOf body of
  Nothing -> { changed: false, body }
  Just stmts ->
    let r = rewriteUpdateAtSeq freshFns roMap Set.empty stmts
    in if r.changed then { changed: true, body: GoBlock r.stmts }
       else { changed: false, body }

-- Rewrite `Call_f(..., Call_g(...))` to `Call_f__own(..., Call_g(...))` when the
-- argument is proven fresh and `f` has a single owned parameter at that index.
rewriteFreshChainsInExpr
  :: Set String
  -> Map String OwnInfo
  -> Set String
  -> GoExpr
  -> { changed :: Boolean, used :: Set String, expr :: GoExpr }
rewriteFreshChainsInExpr freshFns catalog used0 = go used0
  where
  go used expr = case expr of
    GoCall (GoRef (SymbolReference sym)) args ->
      let
        rArgs = goArr used args
      in case Map.lookup sym.name catalog of
        Just info | [ ownIdx ] <- info.ownedParams ->
          case Array.index rArgs.exprs ownIdx of
            Just argExpr | isFreshSliceExpr freshFns argExpr || isOwnCall catalog argExpr ->
              { changed: true
              , used: Set.insert info.origName rArgs.used
              , expr: GoCall (GoRef (SymbolReference info.ownSym)) rArgs.exprs
              }
            _ -> { changed: rArgs.changed, used: rArgs.used, expr: GoCall (GoRef (SymbolReference sym)) rArgs.exprs }
        _ -> { changed: rArgs.changed, used: rArgs.used, expr: GoCall (GoRef (SymbolReference sym)) rArgs.exprs }
    GoBlock ss ->
      let r = goArr used ss
      in { changed: r.changed, used: r.used, expr: GoBlock r.exprs }
    GoReturn e ->
      let r = go used e
      in { changed: r.changed, used: r.used, expr: GoReturn r.expr }
    GoAssign v e ->
      let r = go used e
      in { changed: r.changed, used: r.used, expr: GoAssign v r.expr }
    GoMutate l e ->
      let r = go used e
      in { changed: r.changed, used: r.used, expr: GoMutate l r.expr }
    GoIfElse c y n ->
      let
        rC = go used c
        rY = goArr rC.used y
        rN = goArr rY.used n
      in { changed: rC.changed || rY.changed || rN.changed, used: rN.used, expr: GoIfElse rC.expr rY.exprs rN.exprs }
    GoFor lbl ss ->
      let r = goArr used ss
      in { changed: r.changed, used: r.used, expr: GoFor lbl r.exprs }
    GoForRange hdr ss ->
      let r = goArr used ss
      in { changed: r.changed, used: r.used, expr: GoForRange hdr r.exprs }
    GoFuncLit ps ss ret ty ->
      let
        rS = goArr used ss
        rR = go rS.used ret
      in { changed: rS.changed || rR.changed, used: rR.used, expr: GoFuncLit ps rS.exprs rR.expr ty }
    GoFuncBlock ps ss ty ->
      let rS = goArr used ss
      in { changed: rS.changed, used: rS.used, expr: GoFuncBlock ps rS.exprs ty }
    other -> { changed: false, used, expr: other }

  goArr used xs =
    foldl
      (\acc x ->
        let r = go acc.used x
        in { changed: acc.changed || r.changed, used: r.used, exprs: Array.snoc acc.exprs r.expr })
      { changed: false, used, exprs: [] }
      xs

isOwnCall :: Map String OwnInfo -> GoExpr -> Boolean
isOwnCall catalog = case _ of
  GoCall (GoRef (SymbolReference sym)) _ ->
    Array.any (\info -> info.ownName == sym.name) (Array.fromFoldable (Map.values catalog))
  _ -> false

-- Rewrite range-fold loops `rf_res := init; for ... { rf_acc := rf_res; ...; rf_res = chain(rf_acc) }`
-- by cloning `init` once before the loop (unless already proven fresh) and rewriting
-- `chain(rf_acc)` to `__own` companions.
rewriteRangeFoldLoops
  :: Set String
  -> ReadOnlyMap
  -> Map String OwnInfo
  -> Set String
  -> GoExpr
  -> { changed :: Boolean, used :: Set String, expr :: GoExpr }
rewriteRangeFoldLoops freshFns _roMap catalog used0 body = case bodyStmtsOf body of
  Nothing -> { changed: false, used: used0, expr: body }
  Just stmts ->
    let r = goSeq 0 used0 [] false stmts
    in if r.changed then { changed: true, used: r.used, expr: GoBlock r.out }
       else { changed: false, used: used0, expr: body }
  where
  goSeq idx used out changed stmts
    | idx >= Array.length stmts = { changed, used, out }
    | otherwise = case Array.index stmts idx, Array.index stmts (idx + 1) of
        Just (GoAssign resVar initExpr), Just (GoForRange loopHdr loopBody)
          | isSimpleIdent resVar
          , String.indexOf (Pattern "rf_res_") resVar == Just 0
          , Just rBody <- rewriteRangeFoldBody catalog resVar loopBody ->
              let
                initStmts =
                  if isFreshSliceExpr freshFns initExpr then
                    [ GoAssign resVar initExpr ]
                  else
                    cloneSliceStmts resVar ("__own_init_" <> resVar) initExpr
              in
                goSeq (idx + 2) (Set.union used rBody.deps) (out <> initStmts <> [ GoForRange loopHdr rBody.body ]) true stmts
        Just s, _ ->
          goSeq (idx + 1) used (Array.snoc out s) changed stmts
        Nothing, _ -> { changed, used, out }

-- Rewrite TCO `GoFor` loops whose slice loop variables are updated via a single
-- `__own`-eligible call (returning either a slice or a closed record of slices,
-- e.g. `runPipeline` calling `runRound`).
rewriteTcoLoops
  :: Set String
  -> Map String OwnInfo
  -> Set String
  -> GoExpr
  -> { changed :: Boolean, used :: Set String, expr :: GoExpr }
rewriteTcoLoops freshFns catalog used0 body = case bodyStmtsOf body of
  Nothing -> { changed: false, used: used0, expr: body }
  Just stmts ->
    case tryRewriteTcoInSeq freshFns catalog used0 stmts of
      Just r -> { changed: true, used: r.used, expr: GoBlock r.stmts }
      Nothing -> { changed: false, used: used0, expr: body }

tryRewriteTcoInSeq
  :: Set String
  -> Map String OwnInfo
  -> Set String
  -> Array GoExpr
  -> Maybe { used :: Set String, stmts :: Array GoExpr }
tryRewriteTcoInSeq freshFns catalog used0 stmts =
  case findBracedTcoLoop stmts of
    Just { before, loopLabel, loopInitStmts, loopBody, after } ->
      rewriteTcoCore freshFns catalog used0 before loopLabel loopInitStmts loopBody after true
    Nothing ->
      case Array.findIndex (\s -> case s of
        GoFor _ _ -> true
        _ -> false) stmts of
        Just idx -> case Array.index stmts idx of
          Just (GoFor loopLabel loopBody) ->
            let
              loopInitStmts = Array.take idx stmts
              after = Array.drop (idx + 1) stmts
            in
              rewriteTcoCore freshFns catalog used0 [] loopLabel loopInitStmts loopBody after false
          _ -> Nothing
        Nothing -> Nothing

findBracedTcoLoop :: Array GoExpr -> Maybe { before :: Array GoExpr, loopLabel :: String, loopInitStmts :: Array GoExpr, loopBody :: Array GoExpr, after :: Array GoExpr }
findBracedTcoLoop stmts = go 0
  where
  go i
    | i >= Array.length stmts = Nothing
    | otherwise = case takeBracedGroup i stmts of
        Just { inner, nextIdx } ->
          case Array.unsnoc inner of
            Just { init: loopInitStmts, last: GoFor loopLabel loopBody } ->
              Just { before: Array.take i stmts, loopLabel, loopInitStmts, loopBody, after: Array.drop nextIdx stmts }
            _ -> go (i + 1)
        Nothing -> go (i + 1)

rewriteTcoCore
  :: Set String
  -> Map String OwnInfo
  -> Set String
  -> Array GoExpr
  -> String
  -> Array GoExpr
  -> Array GoExpr
  -> Array GoExpr
  -> Boolean
  -> Maybe { used :: Set String, stmts :: Array GoExpr }
rewriteTcoCore freshFns catalog used0 before loopLabel loopInitStmts loopBody after wrappedInBraces = do
  -- Parse `var v_loop []T = initExpr` declarations in `loopInitStmts`.
  let initDecls = collectLoopVarInits loopInitStmts
  -- Parse `var v []T = v_loop` bindings at top of `loopBody`.
  let varToLoop = collectLoopVarCopies loopBody
  -- Find the trailing continuation block `{ st := Call_f(...); ...; continue loopLabel }`.
  { header, contStmts, wrapCont } <- splitTrailingContinueBlock loopLabel loopBody
  -- Match `st := Call_f(args...)` followed by loop-var updates and `continue loopLabel`.
  { callIdx, dstVar, info, newCall, usedLoopVars } <- matchTcoStepCall catalog varToLoop contStmts
  -- Every owned loop variable must be initialized in `loopInitStmts` and NOT
  -- mutated/aliased anywhere else in `contStmts` after `callIdx` except its own re-assignment.
  let
    allInited = Array.all (\lv -> Map.member lv initDecls) (Array.fromFoldable usedLoopVars)
  if not allInited then Nothing
  else
    let
      -- Clone any non-fresh loop initializer ONCE before entering the `for` loop.
      patchedInits = Array.concatMap
        (\s -> case parseVarInit s of
          Just { varName, lhs, initExpr }
            | Set.member varName usedLoopVars && not (isFreshSliceExpr freshFns initExpr) ->
                let tmp = "__own_tco_" <> varName
                in [ GoAssign tmp initExpr
                   , GoMutate lhs (GoCall (GoVar "append") [ rawGo (tmp <> "[:0:0]"), rawGo (tmp <> "...") ])
                   ]
          _ -> [ s ])
        loopInitStmts
      contStmts' = fromMaybe contStmts (Array.updateAt callIdx (GoAssign dstVar newCall) contStmts)
      newLoopBody = header <> wrapCont contStmts'
      newLoop = GoFor loopLabel newLoopBody
      coreStmts =
        if wrappedInBraces then
          before <> [ rawGo "{" ] <> patchedInits <> [ newLoop, rawGo "}" ] <> after
        else
          before <> patchedInits <> [ newLoop ] <> after
    in
      Just { used: Set.insert info.origName used0, stmts: coreStmts }

parseVarInit :: GoExpr -> Maybe { varName :: String, lhs :: String, initExpr :: GoExpr }
parseVarInit = case _ of
  GoMutate lhs initExpr ->
    case String.stripPrefix (Pattern "var ") (String.trim lhs) of
      Just rest -> case String.indexOf (Pattern " ") rest of
        Just sp ->
          let v = String.take sp rest
          in if isSimpleIdent v then Just { varName: v, lhs, initExpr } else Nothing
        Nothing -> Nothing
      Nothing -> Nothing
  _ -> Nothing

collectLoopVarInits :: Array GoExpr -> Map String GoExpr
collectLoopVarInits =
  Map.fromFoldable <<< Array.mapMaybe \s ->
    map (\r -> Tuple r.varName r.initExpr) (parseVarInit s)

collectLoopVarCopies :: Array GoExpr -> Map String String
collectLoopVarCopies =
  Map.fromFoldable <<< Array.mapMaybe \s -> case parseVarInit s of
    Just { varName, initExpr: GoVar loopVar } -> Just (Tuple varName loopVar)
    _ -> case s of
      GoRaw { text } -> parseRawVarCopy text
      _ -> Nothing
  where
  parseRawVarCopy txt = do
    rest <- String.stripPrefix (Pattern "var ") (String.trim txt)
    sp <- String.indexOf (Pattern " ") rest
    let dst = String.take sp rest
    eqIdx <- String.lastIndexOf (Pattern "=") rest
    let src = String.trim (String.drop (eqIdx + 1) rest)
    if isSimpleIdent dst && isSimpleIdent src && dst /= src then Just (Tuple dst src)
    else Nothing

splitTrailingContinueBlock :: String -> Array GoExpr -> Maybe { header :: Array GoExpr, contStmts :: Array GoExpr, wrapCont :: Array GoExpr -> Array GoExpr }
splitTrailingContinueBlock loopLabel stmts = case Array.unsnoc stmts of
  Just { init, last: GoRaw { text: "}" } } ->
    case findOpenBrace init of
      Just openIdx ->
        let
          header = Array.take openIdx init
          contStmts = Array.drop (openIdx + 1) init
        in
          if Array.last contStmts == Just (GoContinue loopLabel) then
            Just { header, contStmts, wrapCont: \ss -> [ rawGo "{" ] <> ss <> [ rawGo "}" ] }
          else Nothing
      Nothing -> Nothing
  Just { init, last: GoBlock contStmts }
    | Array.last contStmts == Just (GoContinue loopLabel) ->
        Just { header: init, contStmts, wrapCont: \ss -> [ GoBlock ss ] }
  _
    | Array.last stmts == Just (GoContinue loopLabel) ->
        Just { header: [], contStmts: stmts, wrapCont: identity }
  _ -> Nothing
  where
  findOpenBrace arr = go (Array.length arr - 1) 0
    where
    go i depth
      | i < 0 = Nothing
      | otherwise = case Array.index arr i of
          Just (GoRaw { text: "}" }) -> go (i - 1) (depth + 1)
          Just (GoRaw { text: "{" }) ->
            if depth == 0 then Just i else go (i - 1) (depth - 1)
          _ -> go (i - 1) depth

matchTcoStepCall
  :: Map String OwnInfo
  -> Map String String
  -> Array GoExpr
  -> Maybe { callIdx :: Int, dstVar :: String, info :: OwnInfo, args :: Array GoExpr, newCall :: GoExpr, usedLoopVars :: Set String }
matchTcoStepCall catalog varToLoop contStmts =
  Array.findMap inspect (Array.mapWithIndex Tuple contStmts)
  where
  inspect (Tuple idx stmt) = case stmt of
    GoAssign dstVar (GoCall (GoRef (SymbolReference sym)) args) -> do
      info <- Map.lookup sym.name catalog
      -- Every owned parameter position must pass a distinct loop-carried local `v`
      -- mapped to `v_loop`, not appearing in any other arg, not mentioned in `after`
      -- (other than `v_loop = ...`), and every such `v_loop` must be overwritten in `after`.
      ownedPairs <- Array.foldM
        (\acc ownIdx -> case Array.index args ownIdx of
          Just (GoVar v) | Just lv <- Map.lookup v varToLoop -> Just (Array.snoc acc (Tuple ownIdx (Tuple v lv)))
          _ -> Nothing)
        []
        info.ownedParams
      let
        ownedVars = Set.fromFoldable (map (fst <<< snd) ownedPairs)
        ownedLoopVars = Set.fromFoldable (map (snd <<< snd) ownedPairs)
        distinctVars = Set.size ownedVars == Array.length info.ownedParams
        distinctLoopVars = Set.size ownedLoopVars == Array.length info.ownedParams
        ownIdxSet = Set.fromFoldable info.ownedParams
        noSiblingAlias = Array.all
          (\(Tuple i a) -> Set.member i ownIdxSet || not (mentionsAnyVar ownedVars a))
          (Array.mapWithIndex Tuple args)
        after = Array.drop (idx + 1) contStmts
        -- Check `after` consists solely of `v_loop = expr` updates and `continue`
        -- where no owned local `v` is read after being consumed, and every owned
        -- `v_loop` is overwritten by `dstVar` or `dstVar.P_field`.
        afterClean = Array.all (isCleanTcoUpdate dstVar ownedVars ownedLoopVars) after
        reassignedLoopVars = Set.fromFoldable $ Array.mapMaybe
          (\s -> case s of
            GoMutate lv rhs | Set.member lv ownedLoopVars && isDerivedFromDst dstVar rhs -> Just lv
            _ -> Nothing)
          after
      if distinctVars && distinctLoopVars && noSiblingAlias && afterClean && reassignedLoopVars == ownedLoopVars then
        Just
          { callIdx: idx
          , dstVar
          , info
          , args
          , newCall: GoCall (GoRef (SymbolReference info.ownSym)) args
          , usedLoopVars: ownedLoopVars
          }
      else Nothing
    _ -> Nothing

  isCleanTcoUpdate _dstVar ownedVars ownedLoopVars = case _ of
    GoContinue _ -> true
    GoMutate lhs rhs ->
      not (mentionsAnyVar ownedVars rhs)
        && not (mentionsAnyVar ownedLoopVars rhs)
        && (isSimpleIdent lhs)
    _ -> false

  isDerivedFromDst dstVar = case _ of
    GoVar v -> v == dstVar
    GoStructAccess (GoVar v) _ -> v == dstVar
    GoSelector (GoVar v) _ -> v == dstVar
    GoRecordFieldAccess (GoVar v) _ -> v == dstVar
    _ -> false

-- Rewrite `sliceNat` copying IIFEs passed directly as a proven read-only
-- non-escaping argument into an O(1) 3-index full slice expression
-- `sliceNat_src[sliceNat_s:sliceNat_e:sliceNat_e]`.
rewriteReadOnlySlices :: ReadOnlyMap -> GoExpr -> { changed :: Boolean, expr :: GoExpr }
rewriteReadOnlySlices roMap = go
  where
  go = case _ of
    GoCall fn@(GoRef (SymbolReference sym)) args ->
      let
        origName = fromMaybe sym.name (String.stripSuffix (Pattern "__own") sym.name)
        roIdxs = fromMaybe Set.empty (Map.lookup origName roMap)
        step acc (Tuple idx arg) =
          let
            rArg = go arg
            Tuple c2 arg2 =
              if Set.member idx roIdxs then
                case rewriteSliceIIFEToSubslice rArg.expr of
                  Just sub -> Tuple true sub
                  Nothing -> Tuple false rArg.expr
              else Tuple false rArg.expr
          in
            { changed: acc.changed || rArg.changed || c2, args: Array.snoc acc.args arg2 }
        r = foldl step { changed: false, args: [] } (Array.mapWithIndex Tuple args)
      in
        { changed: r.changed, expr: GoCall fn r.args }
    GoBlock ss ->
      let r = goArr ss
      in { changed: r.changed, expr: GoBlock r.exprs }
    GoReturn e ->
      let r = go e
      in { changed: r.changed, expr: GoReturn r.expr }
    GoAssign v e ->
      let r = go e
      in { changed: r.changed, expr: GoAssign v r.expr }
    GoMutate l e ->
      let r = go e
      in { changed: r.changed, expr: GoMutate l r.expr }
    GoIfElse c y n ->
      let
        rC = go c
        rY = goArr y
        rN = goArr n
      in { changed: rC.changed || rY.changed || rN.changed, expr: GoIfElse rC.expr rY.exprs rN.exprs }
    GoFor lbl ss ->
      let r = goArr ss
      in { changed: r.changed, expr: GoFor lbl r.exprs }
    GoForRange hdr ss ->
      let r = goArr ss
      in { changed: r.changed, expr: GoForRange hdr r.exprs }
    GoFuncLit ps ss ret ty ->
      let
        rS = goArr ss
        rR = go ret
      in { changed: rS.changed || rR.changed, expr: GoFuncLit ps rS.exprs rR.expr ty }
    GoFuncBlock ps ss ty ->
      let rS = goArr ss
      in { changed: rS.changed, expr: GoFuncBlock ps rS.exprs ty }
    other -> { changed: false, expr: other }

  goArr xs =
    foldl
      (\acc x ->
        let r = go x
        in { changed: acc.changed || r.changed, exprs: Array.snoc acc.exprs r.expr })
      { changed: false, exprs: [] }
      xs

rewriteSliceIIFEToSubslice :: GoExpr -> Maybe GoExpr
rewriteSliceIIFEToSubslice = case _ of
  GoCall (GoFuncLit [] stmts (GoVar outVar) sliceTy@(TypeNativeArray _)) []
    | String.indexOf (Pattern "sliceNat_out_") outVar == Just 0 ->
        case Array.takeEnd 2 stmts of
          [ GoAssign outV2 (GoRaw { text: makeTxt }), GoRaw { text: copyTxt } ]
            | outV2 == outVar
            , String.indexOf (Pattern "make(") makeTxt == Just 0
            , Just srcSlice <- extractCopySrc outVar copyTxt
            , Just { srcVar, sVar, eVar } <- parseSliceRange srcSlice ->
                let
                  prefix = Array.dropEnd 2 stmts
                  subExpr = rawGo (srcVar <> "[" <> sVar <> ":" <> eVar <> ":" <> eVar <> "]")
                in
                  Just (GoCall (GoFuncLit [] prefix subExpr sliceTy) [])
          _ -> Nothing
  _ -> Nothing
  where
  extractCopySrc outVar txt =
    String.stripPrefix (Pattern ("copy(" <> outVar <> ", ")) txt >>= String.stripSuffix (Pattern ")")

  parseSliceRange txt = case String.indexOf (Pattern "[") txt of
    Nothing -> Nothing
    Just br ->
      let
        srcVar = String.take br txt
        rest = String.drop (br + 1) txt
      in case String.stripSuffix (Pattern "]") rest of
        Nothing -> Nothing
        Just inner -> case String.split (Pattern ":") inner of
          [ sVar, eVar ] | isSimpleIdent srcVar && isSimpleIdent sVar && isSimpleIdent eVar ->
            Just { srcVar, sVar, eVar }
          _ -> Nothing
