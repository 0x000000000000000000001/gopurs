module Gopurs.Opt.Calls.AdtMicroOpts
  ( optimizeDecls
  , optimizeDeclsWith
  ) where

import Prelude

import Data.Array as Array
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)
import Gopurs.Ast.Printer (printGoExpr)
import Gopurs.Ast.Walk (allGoExprChildren, anyGoExprChild, mapGoExprChildren)
import Gopurs.Opt.Calls.SmallLoopClean (cleanSmallLoopDecl)

-- | General ADT and Maybe micro-optimizations on Go AST declarations:
-- | 1. Pure structural ADT Eq pointer-identity short-circuit: prepends an O(1)
-- |    `x.Type == 9 && y.Type == 9 && x.IntVal == y.IntVal && x.UnsafePtr == y.UnsafePtr`
-- |    fast return to reflexive structural ADT equality functions that contain
-- |    no floating-point comparisons or unknown calls.
-- | 2. Common-prefix sum-type field projection: collapses multi-branch tag
-- |    dispatches on a single pure scrutinee that all read the same leading
-- |    field `V<idx>` from module constructors with identical struct prefix
-- |    layouts into a single tag-check + single pointer load.
-- | 3. Flat `fromMaybe` & Maybe-branch safe-index collapse (single & conjoined pair):
-- |    - Collapses single-use flat Maybe init + `if !res.V1 { dst = pureDef } else { dst = res.V0 }`
-- |      into `dst := pureDef; if cond { dst = elem }`.
-- |    - Collapses single-use flat Maybe init (Array.index or STArray.peek) consumed
-- |      immediately by `if !res.V1 { nothing } else { just }` or `if res.V1 { just } else { nothing }`
-- |      (unwrapping redundant inner `if !res.V1` guards in the Nothing arm)
-- |      directly into `if cond { ... } else { nothing }`, eliminating Maybe struct zero-init and copies.
-- |    - Collapses conjoined pair Maybe checks `if t1.V1 && t2.V1 { just } else { nothing }`.
-- | 4. Consecutive curried `gopurs_runtime.Apply` fusion:
-- |    - Fuses single-use `t := gopurs_runtime.Apply(f, a1)` immediately consumed by
-- |      `gopurs_runtime.Apply(t, a2)` (with pure atomic `a2`) into `Apply2(f, a1, a2)`
-- |      (and transitively up to `Apply5`), eliminating intermediate closure allocations
-- |      on `TypeFunc2..5` dictionary methods and curried callbacks.

type StructCatalog = Map String { typeParams :: Array (Tuple String GoType), fields :: Array (Tuple String GoType) }

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls = optimizeDeclsWith { hasLoop: true, hasEqOrOpt: true }

optimizeDeclsWith :: { hasLoop :: Boolean, hasEqOrOpt :: Boolean } -> String -> Array GoDecl -> Array GoDecl
optimizeDeclsWith hints _modNameStr decls
  | not hints.hasLoop && not hints.hasEqOrOpt = decls
  | otherwise =
      let
        structs :: StructCatalog
        structs =
          if not hints.hasEqOrOpt then Map.empty
          else Map.fromFoldable $ Array.mapMaybe
            (\d -> case d of
              GoStructDecl s -> Just (Tuple s.name.name { typeParams: s.typeParams, fields: s.fields })
              _ -> Nothing)
            decls

        reflexiveEqFns :: Set String
        reflexiveEqFns =
          if not hints.hasEqOrOpt then Set.empty
          else Set.fromFoldable $ Array.mapMaybe
            (\d -> case d of
              GoFunctionDecl fn
                | [ Tuple x TypeValue, Tuple y TypeValue ] <- fn.params
                , fn.result == TypeBool
                , x /= "_", y /= "_"
                , String.stripSuffix (Pattern "___eq") fn.name.name /= Nothing
                , isPureReflexiveAdtEq fn.name.name x y fn.body ->
                    Just fn.name.name
              _ -> Nothing)
            decls
      in
        map
          (\d ->
            let d1 = if hints.hasEqOrOpt then optDecl structs reflexiveEqFns d else d
            in if hints.hasLoop then cleanSmallLoopDecl d1 else d1)
          decls

optDecl :: StructCatalog -> Set String -> GoDecl -> GoDecl
optDecl structs reflexiveEqFns = case _ of
  GoFunctionDecl fn ->
    let
      body1 = optExpr structs reflexiveEqFns fn.body
      body2 = maybeAddEqPtrFastPath fn.name.name fn.params fn.result body1
    in
      GoFunctionDecl (fn { body = body2 })
  GoCachedValue b ->
    GoCachedValue (b { expression = optExpr structs reflexiveEqFns b.expression })
  other -> other

--------------------------------------------------------------------------------
-- 1. Pure Structural ADT Eq Pointer-Identity Short-Circuit
--------------------------------------------------------------------------------

maybeAddEqPtrFastPath :: String -> Array (Tuple String GoType) -> GoType -> GoExpr -> GoExpr
maybeAddEqPtrFastPath fnName params result body =
  case params, result of
    [ Tuple x TypeValue, Tuple y TypeValue ], TypeBool
      | x /= "_", y /= "_"
      , String.stripSuffix (Pattern "___eq") fnName /= Nothing
      , isPureReflexiveAdtEq fnName x y body ->
          let
            guard = rawGo
              (x <> ".Type == 9 && " <> y <> ".Type == 9 && "
                <> x <> ".IntVal == " <> y <> ".IntVal && "
                <> x <> ".UnsafePtr == " <> y <> ".UnsafePtr")
            fastCheck = GoIfElse guard [ GoReturn (rawGo "true") ] []
          in case body of
            GoBlock ss -> GoBlock (Array.cons fastCheck ss)
            other -> GoBlock [ fastCheck, other ]
    _, _ -> body

-- Strictly verify that the function only compares ADT tags, Int/String/Bool
-- scalars, and self-recursive calls (NO FloatVal, NO unknown calls, NO side effects).
isPureReflexiveAdtEq :: String -> String -> String -> GoExpr -> Boolean
isPureReflexiveAdtEq selfName p1 p2 root =
  hasAdtTagCheck root && check root
  where
  hasAdtTagCheck = case _ of
    GoRaw r -> String.contains (Pattern ".Type == 9") r.text
    GoBlock ss -> Array.any hasAdtTagCheck ss
    GoIfElse c y n -> hasAdtTagCheck c || Array.any hasAdtTagCheck y || Array.any hasAdtTagCheck n
    GoReturn e -> hasAdtTagCheck e
    GoAssign _ e -> hasAdtTagCheck e
    GoMutate _ e -> hasAdtTagCheck e
    GoBinOp _ l r -> hasAdtTagCheck l || hasAdtTagCheck r
    _ -> false

  isEqCallee = case _ of
    GoRef (SymbolReference sym) -> sym.name == selfName
    GoRef (LocalReference name) -> name == selfName
    GoVar name -> name == selfName
    _ -> false

  check = case _ of
    GoVar _ -> true
    GoInt _ -> true
    GoString _ -> true
    GoRaw r ->
      let t = String.trim r.text
      in not (String.contains (Pattern "Float") t)
        && not (String.contains (Pattern "float") t)
        && not (String.contains (Pattern "Apply") t)
        && not (String.contains (Pattern "EqValue") t)
        && not (String.contains (Pattern "Fail") t)
    GoBinOp op l r ->
      (op == "==" || op == "!=" || op == "&&" || op == "||") && check l && check r
    GoPrefixOp "!" e -> check e
    GoSelector o f ->
      (f == "IntVal" || f == "Type" || f == "UnsafePtr" || f == "V0" || f == "V1" || f == "V2" || f == "V3")
        && check o
    GoCall (GoSelector o "StrVal") [] -> check o
    GoConstructorAccess o _ _ _ _ -> check o
    GoCall fn args | isEqCallee fn -> Array.all check args
    GoBlock ss -> Array.all check ss
    GoIfElse c y n -> check c && Array.all check y && Array.all check n
    GoReturn e -> check e
    GoAssign _ e -> check e
    GoMutate k e -> k /= p1 && k /= p2 && check e
    _ -> false

--------------------------------------------------------------------------------
-- 2 & 3. Statement-Block Rewriters (Common-Prefix Projection + Flat fromMaybe)
--------------------------------------------------------------------------------

optExpr :: StructCatalog -> Set String -> GoExpr -> GoExpr
optExpr structs reflexiveEqFns = go
  where
  goStmts ss =
    let
      step1 = map go ss
      step2 = collapseCommonPrefixBranches structs step1
      step3 = collapseFlatFromMaybe step2
      step4 = injectInlineEqPtrFastPath reflexiveEqFns step3
      step5 = fuseChainedApply step4
    in step5

  go = case _ of
    GoBlock ss -> GoBlock (goStmts ss)
    GoFor lbl ss -> GoFor lbl (goStmts ss)
    GoForRange hdr ss -> GoForRange hdr (goStmts ss)
    GoIfElse c y n -> GoIfElse (go c) (goStmts y) (goStmts n)
    GoFuncBlock ps ss rt -> GoFuncBlock ps (goStmts ss) rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps (goStmts ss) (go ret) rt
    other -> mapGoExprChildren go other

--------------------------------------------------------------------------------
-- 2. Common-Prefix Sum-Type Field Projection
--------------------------------------------------------------------------------

-- Inject pointer-identity short-circuit before inlined reflexive structural
-- ADT equality switches (`var __tN bool; if x.Type == 9 { switch x.IntVal { ... } } { __tN = ... } end_branch_N:`).
injectInlineEqPtrFastPath :: Set String -> Array GoExpr -> Array GoExpr
injectInlineEqPtrFastPath reflexiveEqFns stmts
  | Set.isEmpty reflexiveEqFns = stmts
  | otherwise = loop 0 []
      where
      n = Array.length stmts
      loop i acc
        | i >= n = acc
        | otherwise = case tryMatchInlineEq i of
            Just { xVar, yVar, tmpVar, endLbl, switchStart } ->
              let
                guard = rawGo
                  (xVar <> ".Type == 9 && " <> yVar <> ".Type == 9 && "
                    <> xVar <> ".IntVal == " <> yVar <> ".IntVal && "
                    <> xVar <> ".UnsafePtr == " <> yVar <> ".UnsafePtr")
                fastCheck = GoIfElse guard [ GoMutate tmpVar (rawGo "true"), rawGo ("goto " <> endLbl) ] []
                pre = Array.slice i switchStart stmts
              in
                loop switchStart (acc <> pre <> [ fastCheck ])
            Nothing -> case Array.index stmts i of
              Just s -> loop (i + 1) (Array.snoc acc s)
              Nothing -> acc

      tryMatchInlineEq idx = do
        tmpVar <- case Array.index stmts idx of
          Just (GoRaw { text }) ->
            String.stripPrefix (Pattern "var ") (String.trim text) >>= String.stripSuffix (Pattern " bool")
          _ -> Nothing
        let swIdx = idx + 1
        xVar <- case Array.index stmts swIdx of
          Just (GoRaw { text }) ->
            String.stripPrefix (Pattern "if ") (String.trim text) >>= String.stripSuffix (Pattern ".Type == 9 {")
          _ -> Nothing
        case Array.index stmts (swIdx + 1) of
          Just (GoRaw { text }) | String.trim text == ("switch " <> xVar <> ".IntVal {") -> pure unit
          _ -> Nothing
        -- Walk cases until `} }`
        { endSwIdx, arms } <- collectSwitchCases (swIdx + 2) tmpVar []
        if Array.length arms < 2 then Nothing else pure unit
        -- Expect fallback `{ tmpVar = fbRhs }` followed by `endLbl:`
        Tuple fbRhs afterFbIdx <- case Array.index stmts (endSwIdx + 1), Array.index stmts (endSwIdx + 2), Array.index stmts (endSwIdx + 3) of
          Just (GoRaw { text: "{" }), Just (GoMutate lhs rhs), Just (GoRaw { text: "}" }) | lhs == tmpVar ->
            Just (Tuple rhs (endSwIdx + 4))
          Just (GoBlock [ GoMutate lhs rhs ]), _, _ | lhs == tmpVar ->
            Just (Tuple rhs (endSwIdx + 2))
          _, _, _ -> Nothing
        endLbl <- case Array.index stmts afterFbIdx of
          Just (GoRaw { text }) -> String.stripSuffix (Pattern ":") (String.trim text)
          _ -> Nothing
        if not (Array.all (\a -> a.gotoLbl == endLbl) arms) then Nothing else pure unit
        -- Extract yVar from the first case arm's `(y.Type == 9 && y.IntVal == tag)` check
        yVar <- case Array.head arms of
          Just a -> extractTagCheckVar a.tag a.rhs
          Nothing -> Nothing
        if yVar == xVar then Nothing else pure unit
        -- Every case arm must check `y.Type == 9 && y.IntVal == a.tag` and be pure reflexive Eq
        if not (Array.all (\a -> extractTagCheckVar a.tag a.rhs == Just yVar && isPureInlineEqRhs xVar yVar a.rhs) arms) then Nothing
        else if not (isTagMatchedFallback xVar yVar fbRhs && isPureInlineEqRhs xVar yVar fbRhs) then Nothing
        else Just { xVar, yVar, tmpVar, endLbl, switchStart: swIdx }

      collectSwitchCases k tmpVar acc = case Array.index stmts k of
        Just (GoRaw { text }) | String.trim text == "} }" -> Just { endSwIdx: k, arms: acc }
        Just (GoRaw { text }) | Just tag <- String.stripPrefix (Pattern "case ") (String.trim text) >>= String.stripSuffix (Pattern ":") ->
          case Array.index stmts (k + 1), Array.index stmts (k + 2) of
            Just (GoMutate lhs rhs), Just (GoRaw { text: gText })
              | lhs == tmpVar
              , Just lbl <- String.stripPrefix (Pattern "goto ") (String.trim gText) ->
                  collectSwitchCases (k + 3) tmpVar (Array.snoc acc { tag: String.trim tag, rhs, gotoLbl: String.trim lbl })
            _, _ -> Nothing
        _ -> Nothing

      parseTagRaw tag text =
        let
          t0 = String.trim text
          t1 = fromMaybe t0 (String.stripPrefix (Pattern "(") t0 >>= String.stripSuffix (Pattern ")"))
        in case String.split (Pattern ".Type == 9 && ") t1 of
          [ v1, rest ] ->
            if rest == (v1 <> ".IntVal == " <> tag) then Just v1 else Nothing
          _ -> Nothing

      extractTagCheckVar tag = case _ of
        GoRaw { text } -> parseTagRaw tag text
        GoBinOp "&&" l _ -> extractTagCheckVar tag l
        _ -> Nothing

      isTagMatchedFallback xVar yVar = case _ of
        GoBinOp "&&" (GoRaw { text: tx }) (GoBinOp "&&" (GoRaw { text: ty }) _) ->
          isSameTagPair xVar yVar tx ty
        GoBinOp "&&" (GoRaw { text: tx }) (GoRaw { text: ty }) ->
          isSameTagPair xVar yVar tx ty
        _ -> false

      isSameTagPair xVar yVar tx ty =
        let
          extractTag v text =
            let
              t0 = String.trim text
              t1 = fromMaybe t0 (String.stripPrefix (Pattern "(") t0 >>= String.stripSuffix (Pattern ")"))
            in String.stripPrefix (Pattern (v <> ".Type == 9 && " <> v <> ".IntVal == ")) t1
        in case extractTag xVar tx, extractTag yVar ty of
          Just t1, Just t2 -> t1 == t2 && t1 /= ""
          _, _ -> false

      isPureInlineEqRhs xVar yVar = chk
        where
        chk = case _ of
          GoBinOp "&&" l r -> chk l && chk r
          GoBinOp "==" l r -> chkScalar l && chkScalar r
          GoCall fn [ a, b ] ->
            let
              fnName = case fn of
                GoRef (SymbolReference sym) -> Just sym.name
                GoRef (LocalReference nm) -> Just nm
                GoVar nm -> Just nm
                _ -> Nothing
            in case fnName of
              Just nm | Set.member nm reflexiveEqFns -> chkField xVar a && chkField yVar b
              _ -> false
          GoRaw { text } ->
            let t = String.trim text
            in String.contains (Pattern ".Type == 9 && ") t
              && not (String.contains (Pattern "Float") t)
              && not (String.contains (Pattern "float") t)
          _ -> false

        chkField v = case _ of
          GoConstructorAccess (GoVar u) _ _ _ _ -> u == v
          GoSelector (GoVar u) f -> u == v && (f == "IntVal" || f == "V0" || f == "V1" || f == "V2" || f == "V3")
          _ -> false

        chkScalar = case _ of
          GoConstructorAccess (GoVar u) _ _ _ _ -> u == xVar || u == yVar
          GoSelector o f -> (f == "IntVal" || f == "V0" || f == "V1" || f == "V2" || f == "V3") && chkScalar o
          GoCall (GoSelector o "StrVal") [] -> chkScalar o
          GoVar u -> u == xVar || u == yVar
          GoInt _ -> true
          GoString _ -> true
          _ -> false

type PrefixArm =
  { tagHash :: String
  , scrutExpr :: GoExpr
  , sym :: GoSymbol
  , typeArgs :: Array GoType
  , fieldIdx :: Int
  , isPtr :: Boolean
  , dstOrRet :: Maybe { dstVar :: String, endLbl :: String }
  }

collapseCommonPrefixBranches :: StructCatalog -> Array GoExpr -> Array GoExpr
collapseCommonPrefixBranches structs stmts = loop 0 []
  where
  n = Array.length stmts

  loop idx acc
    | idx >= n = acc
    | otherwise =
        case tryMatchMutateChain idx of
          Just { replacement, nextIdx } -> loop nextIdx (acc <> replacement)
          Nothing -> case tryMatchReturnChain idx of
            Just { replacement, nextIdx } -> loop nextIdx (acc <> replacement)
            Nothing -> case Array.index stmts idx of
              Just s -> loop (idx + 1) (Array.snoc acc s)
              Nothing -> acc

  -- Match:
  --   var <dst> <T>
  --   { var __t_tag_a Value = <scrut>; _ = __t_tag_a; if (__t_tag_a.Type == 9 && __t_tag_a.IntVal == H1) { <dst> = (*C1)(<scrut>.UnsafePtr).V<k>; goto <lbl> } }
  --   ... (2+ arms with identical struct prefix up to V<k>)
  --   { <dst> = gopurs_runtime.Fail[<T>](...) }
  --   <lbl>:
  tryMatchMutateChain startIdx = do
    declStmt <- Array.index stmts startIdx
    dstVar <- parseSimpleVarDecl declStmt
    armsRes <- collectBracedArms (startIdx + 1) (Just dstVar) []
    if Array.length armsRes.arms < 2 then Nothing else pure unit
    firstArm <- Array.head armsRes.arms
    { endLbl } <- firstArm.dstOrRet
    if not (allCompatiblePrefix structs armsRes.arms) then Nothing else pure unit
    failBlock <- extractBracedGroup armsRes.nextIdx
    failExpr <- case failBlock.body of
      [ GoMutate lhs rhs ] | lhs == dstVar && isFailExpr rhs -> Just rhs
      _ -> Nothing
    lblStmt <- Array.index stmts failBlock.nextIdx
    if not (isExactLabel endLbl lblStmt) then Nothing else pure unit
    -- Guard: endLbl must not be targeted elsewhere in the surrounding block.
    let
      tagCond = buildTagCond "__cp_scrut" (map _.tagHash armsRes.arms)
      readExpr = GoConstructorAccess (GoVar "__cp_scrut") firstArm.sym firstArm.typeArgs firstArm.fieldIdx firstArm.isPtr
      replacement =
        [ declStmt
        , rawGo "{"
        , GoAssign "__cp_scrut" firstArm.scrutExpr
        , GoIfElse (rawGo tagCond) [ GoMutate dstVar readExpr ] [ GoMutate dstVar failExpr ]
        , rawGo "}"
        ]
    Just { replacement, nextIdx: failBlock.nextIdx + 1 }

  -- Match return form (e.g. `treeWeight`):
  --   { if (<scrut>.Type == 9 && <scrut>.IntVal == H1) { return (*C1)(<scrut>.UnsafePtr).V<k> } }
  --   { if (<scrut>.Type == 9 && <scrut>.IntVal == H2) { return (*C2)(<scrut>.UnsafePtr).V<k> } }
  --   { return gopurs_runtime.Fail[<T>](...) }
  tryMatchReturnChain startIdx = do
    armsRes <- collectBracedArms startIdx Nothing []
    if Array.length armsRes.arms < 2 then Nothing else pure unit
    firstArm <- Array.head armsRes.arms
    if not (allCompatiblePrefix structs armsRes.arms) then Nothing else pure unit
    failBlock <- extractBracedGroup armsRes.nextIdx
    failExpr <- case failBlock.body of
      [ GoReturn rhs ] | isFailExpr rhs -> Just rhs
      _ -> Nothing
    let
      tagCond = buildTagCond "__cp_scrut" (map _.tagHash armsRes.arms)
      readExpr = GoConstructorAccess (GoVar "__cp_scrut") firstArm.sym firstArm.typeArgs firstArm.fieldIdx firstArm.isPtr
      replacement =
        [ rawGo "{"
        , GoAssign "__cp_scrut" firstArm.scrutExpr
        , GoIfElse (rawGo tagCond) [ GoReturn readExpr ] [ GoReturn failExpr ]
        , rawGo "}"
        ]
    Just { replacement, nextIdx: failBlock.nextIdx }

  extractBracedGroup i = case Array.index stmts i of
    Just (GoRaw r) | String.trim r.text == "{" -> findClose (i + 1) 1 []
    _ -> Nothing
    where
    findClose j depth acc
      | j >= n = Nothing
      | otherwise = case Array.index stmts j of
          Just s@(GoRaw r) ->
            let t = String.trim r.text
            in
              if t == "{" then findClose (j + 1) (depth + 1) (Array.snoc acc s)
              else if t == "}" then
                if depth == 1 then Just { body: acc, nextIdx: j + 1 }
                else findClose (j + 1) (depth - 1) (Array.snoc acc s)
              else findClose (j + 1) depth (Array.snoc acc s)
          Just s -> findClose (j + 1) depth (Array.snoc acc s)
          Nothing -> Nothing

  collectBracedArms i mbDst acc =
    case extractBracedGroup i of
      Just grp -> case parsePrefixArm mbDst grp.body of
        Just arm -> collectBracedArms grp.nextIdx mbDst (Array.snoc acc arm)
        Nothing -> Just { arms: acc, nextIdx: i }
      Nothing -> Just { arms: acc, nextIdx: i }

parsePrefixArm :: Maybe String -> Array GoExpr -> Maybe PrefixArm
parsePrefixArm mbDst body = case body of
  -- Temp-bound scrutinee form (with or without explicit `_ = tmpVar` discard):
  [ GoRaw rDecl, discStmt, GoIfElse (GoRaw rCond) armBody [] ] -> do
    { tmpVar, scrutText } <- parseTagTempDecl rDecl.text
    if not (isDiscardOf tmpVar discStmt) then Nothing else pure unit
    { testVar, hash } <- parseTagCondRaw rCond.text
    if testVar /= tmpVar then Nothing else pure unit
    parseArmBody scrutText mbDst hash armBody
  [ GoRaw rDecl, GoIfElse (GoRaw rCond) armBody [] ] -> do
    { tmpVar, scrutText } <- parseTagTempDecl rDecl.text
    { testVar, hash } <- parseTagCondRaw rCond.text
    if testVar /= tmpVar then Nothing else pure unit
    parseArmBody scrutText mbDst hash armBody
  -- Direct scrutinee form: `if (<scrut>.Type == 9 && <scrut>.IntVal == H) { ... }`
  [ GoIfElse (GoRaw rCond) armBody [] ] -> do
    { testVar, hash } <- parseTagCondRaw rCond.text
    parseArmBody testVar mbDst hash armBody
  _ -> Nothing
  where
  isDiscardOf v = case _ of
    GoMutate "_" (GoVar u) -> u == v
    GoRaw r -> String.trim r.text == ("_ = " <> v)
    _ -> false

parseArmBody :: String -> Maybe String -> String -> Array GoExpr -> Maybe PrefixArm
parseArmBody scrutText mbDst hash armBody = case mbDst, armBody of
  Just dstVar, [ GoMutate lhs (GoConstructorAccess scrutExpr sym typeArgs fieldIdx isPtr), GoRaw rGoto ]
    | lhs == dstVar
    , isPureScrutExpr scrutExpr
    , String.trim (printGoExpr scrutExpr) == scrutText
    , Just endLbl <- String.stripPrefix (Pattern "goto ") (String.trim rGoto.text) ->
        Just { tagHash: hash, scrutExpr, sym, typeArgs, fieldIdx, isPtr, dstOrRet: Just { dstVar, endLbl } }
  Nothing, [ GoReturn (GoConstructorAccess scrutExpr sym typeArgs fieldIdx isPtr) ]
    | isPureScrutExpr scrutExpr
    , String.trim (printGoExpr scrutExpr) == scrutText ->
        Just { tagHash: hash, scrutExpr, sym, typeArgs, fieldIdx, isPtr, dstOrRet: Nothing }
  _, _ -> Nothing

allCompatiblePrefix :: StructCatalog -> Array PrefixArm -> Boolean
allCompatiblePrefix structs arms = case Array.uncons arms of
  Nothing -> false
  Just { head: a0, tail } ->
    case lookupPrefix a0 of
      Nothing -> false
      Just p0 ->
        Array.all
          (\a ->
            a.scrutExpr == a0.scrutExpr
              && a.fieldIdx == a0.fieldIdx
              && a.isPtr == a0.isPtr
              && a.dstOrRet == a0.dstOrRet
              && lookupPrefix a == Just p0)
          tail
  where
  lookupPrefix arm = do
    info <- Map.lookup arm.sym.name structs
    -- Fail closed on generic structs unless typeArgs are empty (non-generic monomorphic constructors).
    if not (Array.null info.typeParams) || not (Array.null arm.typeArgs) then Nothing else pure unit
    let neededLen = arm.fieldIdx + 2 -- Rc + V0..V<fieldIdx>
    if Array.length info.fields < neededLen then Nothing else pure unit
    let prefix = Array.take neededLen info.fields
    case Array.head prefix, Array.last prefix of
      Just (Tuple "Rc" TypeUint32), Just (Tuple fName _)
        | fName == ("V" <> show arm.fieldIdx) -> Just prefix
      _, _ -> Nothing

buildTagCond :: String -> Array String -> String
buildTagCond v hashes =
  let
    checks = String.joinWith " || " (map (\h -> v <> ".IntVal == " <> h) hashes)
  in
    v <> ".Type == 9 && (" <> checks <> ")"

parseSimpleVarDecl :: GoExpr -> Maybe String
parseSimpleVarDecl = case _ of
  GoRaw r -> do
    rest <- String.stripPrefix (Pattern "var ") (String.trim r.text)
    if String.contains (Pattern "=") rest then Nothing else pure unit
    v <- Array.head (String.split (Pattern " ") (String.trim rest))
    if v /= "" then Just v else Nothing
  _ -> Nothing

parseTagTempDecl :: String -> Maybe { tmpVar :: String, scrutText :: String }
parseTagTempDecl text = do
  rest <- String.stripPrefix (Pattern "var ") (String.trim text)
  eqIdx <- String.indexOf (Pattern " gopurs_runtime.Value = ") rest
  let
    tmpVar = String.trim (String.take eqIdx rest)
    scrutText = String.trim (String.drop (eqIdx + 24) rest)
  if tmpVar /= "" && scrutText /= "" then Just { tmpVar, scrutText } else Nothing

parseTagCondRaw :: String -> Maybe { testVar :: String, hash :: String }
parseTagCondRaw text = do
  let t = stripParens (String.trim text)
  idx <- String.indexOf (Pattern ".Type == 9 && ") t
  let
    testVar = String.trim (String.take idx t)
    rest = String.drop (idx + 14) t
  hash <- String.stripPrefix (Pattern (testVar <> ".IntVal == ")) rest
  if testVar /= "" && hash /= "" && not (String.contains (Pattern " ") hash) then
    Just { testVar, hash }
  else Nothing
  where
  stripParens s = case String.stripPrefix (Pattern "(") s >>= String.stripSuffix (Pattern ")") of
    Just inner -> stripParens (String.trim inner)
    Nothing -> s

isExactLabel :: String -> GoExpr -> Boolean
isExactLabel lbl = case _ of
  GoRaw r -> String.trim r.text == (lbl <> ":")
  _ -> false

isFailExpr :: GoExpr -> Boolean
isFailExpr = case _ of
  GoRaw r -> String.stripPrefix (Pattern "gopurs_runtime.Fail[") (String.trim r.text) /= Nothing
  _ -> false

isPureScrutExpr :: GoExpr -> Boolean
isPureScrutExpr = case _ of
  GoVar _ -> true
  GoSelector (GoVar _) f -> f == "V0" || f == "V1"
  GoStructAccess (GoVar _) f -> f == "V0" || f == "V1"
  _ -> false

--------------------------------------------------------------------------------
-- 3. Flat `fromMaybe` Safe-Index Collapse
--------------------------------------------------------------------------------

type FlatMaybeCollapse =
  { emitted :: Array GoExpr
  , nextStmts :: Array GoExpr
  , nextIdx :: Int
  }

type FlatMaybeInit =
  { resVar :: String
  , cond :: GoExpr
  , elemExpr :: GoExpr
  }

type SingleAliasMatch =
  { target :: String
  , startScan :: Int
  , dropAlias :: Boolean
  }

type FromMaybeConsumer =
  { relIdx :: Int
  , consumedCount :: Int
  , declStmt :: GoExpr
  , dstVar :: String
  , defExpr :: GoExpr
  }

collapseFlatFromMaybe :: Array GoExpr -> Array GoExpr
collapseFlatFromMaybe stmts0 = go 0 [] stmts0
  where
  go idx acc stmts
    | idx >= Array.length stmts = acc
    | otherwise =
        case tryCollapseFlatMaybeAt idx stmts of
          Just { emitted, nextStmts, nextIdx } ->
            go nextIdx (acc <> emitted) nextStmts
          Nothing -> case Array.index stmts idx of
            Just s -> go (idx + 1) (Array.snoc acc s) stmts
            Nothing -> acc

tryCollapseFlatMaybeAt :: Int -> Array GoExpr -> Maybe FlatMaybeCollapse
tryCollapseFlatMaybeAt i stmts =
  case tryCollapseFromMaybeAt i stmts of
    Just r -> Just r
    Nothing -> case tryCollapseBranchAt i stmts of
      Just r -> Just r
      Nothing -> tryCollapsePairBranchAt i stmts

tryCollapseFromMaybeAt :: Int -> Array GoExpr -> Maybe FlatMaybeCollapse
tryCollapseFromMaybeAt i stmts = do
  s1 <- Array.index stmts i
  s2 <- Array.index stmts (i + 1)
  { resVar, cond, elemExpr } <- matchFlatMaybeInit s1 s2
  -- Optional alias: `alias := resVar; _ = alias`
  let
    afterInit = i + 2
    mbAlias = matchSingleAlias resVar stmts afterInit
    { target, startScan, dropAlias } = fromMaybe { target: resVar, startScan: afterInit, dropAlias: false } mbAlias
    restAfter = Array.drop startScan stmts
  -- If aliased, `resVar` must never appear again after the alias.
  if dropAlias && Array.any (mentionsVar resVar) restAfter then Nothing else pure unit
  -- Find the single consumer `var dst T; if (!target.V1) { dst = pureDef } else { dst = target.V0 }` in `restAfter`.
  matchConsumer <- findSingleFromMaybeConsumer target restAfter
  let
    dstVar = matchConsumer.dstVar
    -- Ensure `dstVar` is not mentioned between `startScan` and consumer index (so declaring it early is safe).
    between = Array.slice 0 matchConsumer.relIdx restAfter
  if Array.any (mentionsVar dstVar) between then Nothing else pure unit
  let
    emitted =
      [ matchConsumer.declStmt
      , GoMutate dstVar matchConsumer.defExpr
      , GoIfElse cond [ GoMutate dstVar elemExpr ] []
      ]
    absConsumer = startScan + matchConsumer.relIdx
    beforeConsumer = Array.slice startScan absConsumer stmts
    afterConsumer = Array.drop (absConsumer + matchConsumer.consumedCount) stmts
    nextStmts = Array.take i stmts <> emitted <> beforeConsumer <> afterConsumer
  Just { emitted, nextStmts, nextIdx: i + Array.length emitted }

-- Collapse `res := Maybe{zero, false}; if cond { res = Maybe{elem, true} }; [alias := res]; [var __t T]; if (!target.V1) { nothing } else { just }`
-- directly into `[var __t T]; if cond { el := elem; just[target.V0 -> el] } else { nothing }`.
tryCollapseBranchAt :: Int -> Array GoExpr -> Maybe FlatMaybeCollapse
tryCollapseBranchAt i stmts = do
  s1 <- Array.index stmts i
  s2 <- Array.index stmts (i + 1)
  { resVar, cond, elemExpr } <- matchFlatMaybeInit s1 s2
  let
    afterInit = i + 2
    mbAlias = matchSingleAlias resVar stmts afterInit
    { target, startScan, dropAlias } = fromMaybe { target: resVar, startScan: afterInit, dropAlias: false } mbAlias
    restAfter = Array.drop startScan stmts
  if dropAlias && Array.any (mentionsVar resVar) restAfter then Nothing else pure unit
  -- Allow an optional `var __tN T` immediately before the consuming `if`.
  let
    Tuple optDecls ifIdx = case Array.index stmts startScan of
      Just declS | Just dv <- parseSimpleVarDecl declS, not (mentionsVar dv cond) && not (mentionsVar dv elemExpr) ->
        Tuple [ declS ] (startScan + 1)
      _ -> Tuple [] startScan
  ifStmt <- Array.index stmts ifIdx
  { justStmts, rawNothingStmts } <- case ifStmt of
    GoIfElse ifCond y n
      | isNotV1 target ifCond -> Just { justStmts: n, rawNothingStmts: y }
      | isV1 target ifCond -> Just { justStmts: y, rawNothingStmts: n }
    _ -> Nothing
  let
    nothingStmts = unwrapRedundantNothingGuard target rawNothingStmts
    afterIf = Array.drop (ifIdx + 1) stmts
  if Array.any (mentionsVar target) afterIf || Array.any (mentionsVar target) nothingStmts then Nothing else pure unit
  if not (Array.all (onlyV0Uses target) justStmts) then Nothing else pure unit
  let
    elVar = target <> "__v"
    usesV0 = Array.any (mentionsVar target) justStmts
    useDirect = usesV0 && canDirectSubIndex elemExpr justStmts
  if usesV0 && not useDirect && Array.any (mentionsVar elVar) justStmts then Nothing else pure unit
  let
    justBody =
      if not usesV0 then justStmts
      else if useDirect then
        map (replaceV0WithExpr target elemExpr) justStmts
      else
        Array.cons (GoAssign elVar elemExpr) (map (replaceV0With target elVar) justStmts)
    emitted = optDecls <> [ GoIfElse cond justBody nothingStmts ]
    nextStmts = Array.take i stmts <> emitted <> afterIf
  Just { emitted, nextStmts, nextIdx: i + Array.length emitted }

-- Collapse two consecutive single-use flat Maybe inits (with optional pure
-- intervening bindings) consumed by `if t1.V1 && t2.V1 { just } else { nothing }`.
tryCollapsePairBranchAt :: Int -> Array GoExpr -> Maybe FlatMaybeCollapse
tryCollapsePairBranchAt i stmts = do
  s1 <- Array.index stmts i
  s2 <- Array.index stmts (i + 1)
  m1 <- matchFlatMaybeInit s1 s2
  if not (isPureBoundsCond m1.cond) then Nothing else pure unit
  let
    afterInit1 = i + 2
    mbAlias1 = matchSingleAlias m1.resVar stmts afterInit1
    a1 = fromMaybe { target: m1.resVar, startScan: afterInit1, dropAlias: false } mbAlias1
  -- Collect 0..4 pure intervening `GoAssign` bindings between init1 and init2.
  { intervening, nextPos: i2 } <- collectPureIntervening a1.startScan m1.resVar a1.target m1.cond m1.elemExpr stmts
  s3 <- Array.index stmts i2
  s4 <- Array.index stmts (i2 + 1)
  m2 <- matchFlatMaybeInit s3 s4
  if not (isPureBoundsCond m2.cond) then Nothing else pure unit
  if m2.resVar == m1.resVar || m2.resVar == a1.target then Nothing else pure unit
  if mentionsVar m1.resVar m2.cond || mentionsVar m1.resVar m2.elemExpr
    || mentionsVar a1.target m2.cond || mentionsVar a1.target m2.elemExpr then Nothing else pure unit
  let
    afterInit2 = i2 + 2
    mbAlias2 = matchSingleAlias m2.resVar stmts afterInit2
    a2 = fromMaybe { target: m2.resVar, startScan: afterInit2, dropAlias: false } mbAlias2
  if a2.target == a1.target || a2.target == m1.resVar then Nothing else pure unit
  let restAfter2 = Array.drop a2.startScan stmts
  if a1.dropAlias && Array.any (mentionsVar m1.resVar) restAfter2 then Nothing else pure unit
  if a2.dropAlias && Array.any (mentionsVar m2.resVar) restAfter2 then Nothing else pure unit
  let
    Tuple optDecls ifIdx = case Array.index stmts a2.startScan of
      Just declS
        | Just dv <- parseSimpleVarDecl declS
        , not (mentionsVar dv m1.cond) && not (mentionsVar dv m1.elemExpr)
        , not (mentionsVar dv m2.cond) && not (mentionsVar dv m2.elemExpr) ->
            Tuple [ declS ] (a2.startScan + 1)
      _ -> Tuple [] a2.startScan
  ifStmt <- Array.index stmts ifIdx
  { condPair, justStmts, nothingStmts } <- case ifStmt of
    GoIfElse (GoBinOp "&&" c1 c2) y n
      | isV1 a1.target c1 && isV1 a2.target c2 ->
          Just { condPair: GoBinOp "&&" m1.cond m2.cond, justStmts: y, nothingStmts: n }
      | isV1 a2.target c1 && isV1 a1.target c2 ->
          Just { condPair: GoBinOp "&&" m2.cond m1.cond, justStmts: y, nothingStmts: n }
    _ -> Nothing
  let afterIf = Array.drop (ifIdx + 1) stmts
  if Array.any (mentionsVar a1.target) afterIf || Array.any (mentionsVar a2.target) afterIf then Nothing else pure unit
  if Array.any (mentionsVar a1.target) nothingStmts || Array.any (mentionsVar a2.target) nothingStmts then Nothing else pure unit
  if not (Array.all (onlyV0Uses a1.target) justStmts) || not (Array.all (onlyV0Uses a2.target) justStmts) then Nothing else pure unit
  let
    elVar1 = a1.target <> "__v"
    elVar2 = a2.target <> "__v"
    uses1 = Array.any (mentionsVar a1.target) justStmts
    uses2 = Array.any (mentionsVar a2.target) justStmts
    direct1 = uses1 && canDirectSubIndex m1.elemExpr justStmts
    direct2 = uses2 && canDirectSubIndex m2.elemExpr justStmts
  if (uses1 && not direct1 && Array.any (mentionsVar elVar1) justStmts)
    || (uses2 && not direct2 && Array.any (mentionsVar elVar2) justStmts) then Nothing else pure unit
  let
    step1 =
      if not uses1 then Tuple [] justStmts
      else if direct1 then Tuple [] (map (replaceV0WithExpr a1.target m1.elemExpr) justStmts)
      else Tuple [ GoAssign elVar1 m1.elemExpr ] (map (replaceV0With a1.target elVar1) justStmts)
    Tuple binds1 body1 = step1
    step2 =
      if not uses2 then Tuple [] body1
      else if direct2 then Tuple [] (map (replaceV0WithExpr a2.target m2.elemExpr) body1)
      else Tuple [ GoAssign elVar2 m2.elemExpr ] (map (replaceV0With a2.target elVar2) body1)
    Tuple binds2 body2 = step2
    justBody = binds1 <> binds2 <> body2
    emitted = intervening <> optDecls <> [ GoIfElse condPair justBody nothingStmts ]
    nextStmts = Array.take i stmts <> emitted <> afterIf
  Just { emitted, nextStmts, nextIdx: i + Array.length emitted }

unwrapRedundantNothingGuard :: String -> Array GoExpr -> Array GoExpr
unwrapRedundantNothingGuard target ss = case ss of
  [ GoIfElse innerCond innerYes _ ] | isNotV1 target innerCond -> innerYes
  [ GoBlock [ GoIfElse innerCond innerYes _ ] ] | isNotV1 target innerCond -> innerYes
  _ -> ss

collectPureIntervening
  :: Int
  -> String
  -> String
  -> GoExpr
  -> GoExpr
  -> Array GoExpr
  -> Maybe { intervening :: Array GoExpr, nextPos :: Int }
collectPureIntervening startIdx res1 target1 cond1 elem1 stmts = go startIdx 0 []
  where
  go pos count acc
    | count > 4 = Nothing
    | otherwise = case Array.index stmts pos, Array.index stmts (pos + 1) of
        Just sA, Just sB | Just _ <- matchFlatMaybeInit sA sB ->
          Just { intervening: acc, nextPos: pos }
        Just stmt@(GoAssign k v), _
          | k /= res1 && k /= target1
          , isPureAtomicArg v
          , not (mentionsVar res1 v) && not (mentionsVar target1 v)
          , not (mentionsVar k cond1) && not (mentionsVar k elem1) ->
              go (pos + 1) (count + 1) (Array.snoc acc stmt)
        _, _ -> Nothing

isPureBoundsCond :: GoExpr -> Boolean
isPureBoundsCond = case _ of
  GoBinOp op l r | op == "<" || op == "<=" || op == ">" || op == ">=" || op == "==" || op == "!=" ->
    isPureBoundsAtom l && isPureBoundsAtom r
  GoRaw { text } ->
    let t = String.trim text
    in String.contains (Pattern "uint64(") t
      && String.contains (Pattern "len(") t
      && not (String.contains (Pattern "Apply") t)
  _ -> false

isPureBoundsAtom :: GoExpr -> Boolean
isPureBoundsAtom = case _ of
  GoVar _ -> true
  GoInt _ -> true
  GoCall (GoVar fn) [ arg ] | fn == "uint64" || fn == "int64" || fn == "len" -> isPureBoundsAtom arg
  _ -> false

canDirectSubIndex :: GoExpr -> Array GoExpr -> Boolean
canDirectSubIndex elemExpr justStmts = case elemExpr of
  GoIndex (GoVar arr) (GoVar idx) ->
    not (Array.any (mentionsVar arr) justStmts)
      && not (Array.any (mentionsVar idx) justStmts)
      && not (Array.any hasLoopOrFuncOrSliceWrite justStmts)
  _ -> false

hasLoopOrFuncOrSliceWrite :: GoExpr -> Boolean
hasLoopOrFuncOrSliceWrite = check
  where
  check = case _ of
    GoFor _ _ -> true
    GoForRange _ _ -> true
    GoFuncLit _ _ _ _ -> true
    GoFuncBlock _ _ _ -> true
    GoMutate lhs e -> String.contains (Pattern "[") lhs || check e
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) args ->
      String.contains (Pattern "Poke") fn
        || String.contains (Pattern "Splice") fn
        || String.contains (Pattern "Thaw") fn
        || String.contains (Pattern "Sort") fn
        || String.contains (Pattern "Reverse") fn
        || String.contains (Pattern "Shift") fn
        || String.contains (Pattern "Pop") fn
        || String.contains (Pattern "Modify") fn
        || Array.any check args
    GoRaw { text } ->
      String.contains (Pattern "for ") text
        || String.contains (Pattern "func(") text
        || String.contains (Pattern "Poke") text
    other -> anyGoExprChild check other

matchSingleAlias :: String -> Array GoExpr -> Int -> Maybe SingleAliasMatch
matchSingleAlias resVar stmts afterInit = case Array.index stmts afterInit of
  Just (GoAssign aVar (GoVar r)) | r == resVar ->
    let
      skipDiscard = case Array.index stmts (afterInit + 1) of
        Just (GoMutate "_" (GoVar a2)) | a2 == aVar -> afterInit + 2
        Just (GoRaw { text }) | String.trim text == ("_ = " <> aVar) -> afterInit + 2
        _ -> afterInit + 1
    in Just { target: aVar, startScan: skipDiscard, dropAlias: true }
  _ -> Nothing

matchFlatMaybeInit :: GoExpr -> GoExpr -> Maybe FlatMaybeInit
matchFlatMaybeInit s1 s2 = case s1, s2 of
  GoAssign resVar (GoStructValue "Data.Maybe.Maybe" [ slotTy1, TypeBool ] [ _, GoRaw { text: "false" } ]),
  GoIfElse cond
    [ GoMutate resVar1 (GoStructValue "Data.Maybe.Maybe" [ slotTy2, TypeBool ] [ elemExpr, GoRaw { text: "true" } ]) ]
    []
    | resVar1 == resVar && slotTy1 == slotTy2 ->
        Just { resVar, cond, elemExpr }
  GoAssign resVar (GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "Zero") [ TypeStructValue "Data.Maybe.Maybe" [ slotTy1, TypeBool ] ]) []),
  GoIfElse cond
    [ GoMutate resVar1 (GoStructValue "Data.Maybe.Maybe" [ slotTy2, TypeBool ] [ elemExpr, GoRaw { text: "true" } ]) ]
    []
    | resVar1 == resVar && slotTy1 == slotTy2 ->
        Just { resVar, cond, elemExpr }
  GoRaw { text: declText },
  GoIfElse cond [ GoMutate resVar1 (GoRaw { text: rhsText }) ] []
    | Just { resVar, structStr } <- parseMaybeVarDecl declText
    , resVar1 == resVar
    , Just elemText <- parseMaybeTrueRhs structStr rhsText ->
        Just { resVar, cond, elemExpr: rawGo elemText }
  _, _ -> Nothing

parseMaybeVarDecl :: String -> Maybe { resVar :: String, structStr :: String }
parseMaybeVarDecl text = do
  let t = String.trim text
  rest <- String.stripPrefix (Pattern "var ") t
  if String.contains (Pattern "=") rest then Nothing else pure unit
  sp <- String.indexOf (Pattern " struct{V0 ") rest
  let
    resVar = String.trim (String.take sp rest)
    structStr = String.trim (String.drop (sp + 1) rest)
  if resVar /= "" && String.stripSuffix (Pattern "; V1 bool}") structStr /= Nothing then
    Just { resVar, structStr }
  else Nothing

parseMaybeTrueRhs :: String -> String -> Maybe String
parseMaybeTrueRhs structStr text = do
  rest <- String.stripPrefix (Pattern (structStr <> "{")) (String.trim text)
  elemText <- String.stripSuffix (Pattern ", true}") rest
  if elemText /= "" then Just elemText else Nothing

onlyV0Uses :: String -> GoExpr -> Boolean
onlyV0Uses target = check
  where
  check = case _ of
    GoVar x -> x /= target
    GoSelector (GoVar x) "V0" | x == target -> true
    GoStructAccess (GoVar x) "V0" | x == target -> true
    GoSelector (GoVar x) _ | x == target -> false
    GoStructAccess (GoVar x) _ | x == target -> false
    GoMutate "_" (GoVar x) | x == target -> true
    GoRaw { text } ->
      let t = String.trim text
      in if t == ("_ = " <> target) then true
        else if not (String.contains (Pattern target) text) then true
        else rawOnlyV0 target text
    GoAssign k e -> k /= target && check e
    GoMutate k e -> not (String.contains (Pattern target) k) && check e
    GoForRange hdr ss -> not (String.contains (Pattern target) hdr) && Array.all check ss
    GoFuncBlock ps ss _ ->
      if Array.any (\(Tuple p _) -> p == target) ps then true else Array.all check ss
    GoFuncLit ps ss ret _ ->
      if Array.any (\(Tuple p _) -> p == target) ps then true else Array.all check ss && check ret
    GoIIFE k b e -> check b && (k == target || check e)
    other -> allGoExprChildren check other

rawOnlyV0 :: String -> String -> Boolean
rawOnlyV0 target text =
  let
    replaced = String.replaceAll (Pattern (target <> ".V0")) (Replacement "") text
  in not (String.contains (Pattern target) replaced)

replaceV0With :: String -> String -> GoExpr -> GoExpr
replaceV0With target elVar = replaceV0WithExpr target (GoVar elVar)

replaceV0WithExpr :: String -> GoExpr -> GoExpr -> GoExpr
replaceV0WithExpr target replExpr = rw
  where
  replText = case replExpr of
    GoVar v -> v
    _ -> "(" <> printGoExpr replExpr <> ")"
  rw = case _ of
    GoSelector (GoVar x) "V0" | x == target -> replExpr
    GoStructAccess (GoVar x) "V0" | x == target -> replExpr
    GoRaw rec ->
      if String.contains (Pattern (target <> ".V0")) rec.text then
        GoRaw (rec { text = String.replaceAll (Pattern (target <> ".V0")) (Replacement replText) rec.text })
      else GoRaw rec
    GoFuncBlock ps ss rt ->
      if Array.any (\(Tuple p _) -> p == target) ps then GoFuncBlock ps ss rt
      else GoFuncBlock ps (map rw ss) rt
    GoFuncLit ps ss ret rt ->
      if Array.any (\(Tuple p _) -> p == target) ps then GoFuncLit ps ss ret rt
      else GoFuncLit ps (map rw ss) (rw ret) rt
    GoIIFE k b e -> GoIIFE k (rw b) (if k == target then e else rw e)
    other -> mapGoExprChildren rw other

findSingleFromMaybeConsumer :: String -> Array GoExpr -> Maybe FromMaybeConsumer
findSingleFromMaybeConsumer target rest =
  let
    lenR = Array.length rest
    scan k
      | k >= lenR = Nothing
      | otherwise = case Array.index rest k, Array.index rest (k + 1) of
          Just declS, Just ifS | Just dstVar <- parseSimpleVarDecl declS ->
            case matchFromMaybeIf target dstVar ifS of
              Just defExpr ->
                let
                  before = Array.slice 0 k rest
                  after = Array.drop (k + 2) rest
                in
                  if not (Array.any (mentionsVar target) before)
                    && not (Array.any (mentionsVar target) after) then
                    Just { relIdx: k, consumedCount: 2, declStmt: declS, dstVar, defExpr }
                  else Nothing
              Nothing -> scan (k + 1)
          _, _ -> scan (k + 1)
  in scan 0

matchFromMaybeIf :: String -> String -> GoExpr -> Maybe GoExpr
matchFromMaybeIf target dstVar = case _ of
  GoIfElse cond [ GoMutate d1 rhs1 ] [ GoMutate d2 rhs2 ]
    | d1 == dstVar && d2 == dstVar ->
        if isNotV1 target cond && isV0 target rhs2 && isPureConstDef rhs1 then Just rhs1
        else if isV1 target cond && isV0 target rhs1 && isPureConstDef rhs2 then Just rhs2
        else Nothing
  _ -> Nothing

isNotV1 :: String -> GoExpr -> Boolean
isNotV1 target = case _ of
  GoRaw r ->
    let t = String.trim r.text
    in t == ("(!" <> target <> ".V1)") || t == ("!" <> target <> ".V1")
  GoPrefixOp "!" inner -> isV1 target inner
  _ -> false

isV1 :: String -> GoExpr -> Boolean
isV1 target = case _ of
  GoSelector (GoVar v) "V1" -> v == target
  GoStructAccess (GoVar v) "V1" -> v == target
  GoRaw r ->
    let t = String.trim r.text
    in t == (target <> ".V1") || t == ("(" <> target <> ".V1)")
  _ -> false

isV0 :: String -> GoExpr -> Boolean
isV0 target = case _ of
  GoSelector (GoVar v) "V0" -> v == target
  GoStructAccess (GoVar v) "V0" -> v == target
  GoRaw r ->
    let t = String.trim r.text
    in t == (target <> ".V0") || t == ("(" <> target <> ".V0)")
  _ -> false

isPureConstDef :: GoExpr -> Boolean
isPureConstDef = case _ of
  GoInt _ -> true
  GoString _ -> true
  GoCall (GoVar "int64") [ GoInt _ ] -> true
  GoCall (GoVar "float64") [ GoInt _ ] -> true
  GoRaw r ->
    let t = String.trim r.text
    in t == "true" || t == "false" || t == "int64(0)" || t == "int64(-1)"
  _ -> false

mentionsVar :: String -> GoExpr -> Boolean
mentionsVar target = has
  where
  has = case _ of
    GoVar x -> x == target
    GoRaw { text } -> String.contains (Pattern target) text
    GoAssign k e -> k == target || has e
    GoMutate k e -> String.contains (Pattern target) k || has e
    GoForRange hdr ss -> String.contains (Pattern target) hdr || Array.any has ss
    GoFuncBlock ps ss _ -> Array.any (\(Tuple p _) -> p == target) ps || Array.any has ss
    GoFuncLit ps ss ret _ -> Array.any (\(Tuple p _) -> p == target) ps || Array.any has ss || has ret
    GoIIFE k b e -> k == target || has b || has e
    GoLetRec bs e -> Array.any (\(Tuple k v) -> k == target || has v) bs || has e
    other -> anyGoExprChild has other

--------------------------------------------------------------------------------
-- 4. Consecutive Curried `gopurs_runtime.Apply` Fusion
--------------------------------------------------------------------------------

fuseChainedApply :: Array GoExpr -> Array GoExpr
fuseChainedApply stmts0 = go 0 [] stmts0
  where
  go idx acc stmts
    | idx >= Array.length stmts = acc
    | otherwise = case tryFuseApplyAt idx stmts of
        Just nextStmts -> go idx acc nextStmts
        Nothing -> case Array.index stmts idx of
          Just s -> go (idx + 1) (Array.snoc acc s) stmts
          Nothing -> acc

tryFuseApplyAt :: Int -> Array GoExpr -> Maybe (Array GoExpr)
tryFuseApplyAt i stmts = do
  s1 <- Array.index stmts i
  { tmp, k1, args1 } <- matchApplyAssign s1
  let
    nextIdx = case Array.index stmts (i + 1) of
      Just (GoMutate "_" (GoVar u)) | u == tmp -> i + 2
      Just (GoRaw { text }) | String.trim text == ("_ = " <> tmp) -> i + 2
      _ -> i + 1
  sNext <- Array.index stmts nextIdx
  let rest = Array.drop (nextIdx + 1) stmts
  if Array.any (mentionsVar tmp) rest then Nothing else pure unit
  sNext' <- fuseApplyInStmt tmp k1 args1 sNext
  if mentionsVar tmp sNext' then Nothing else pure unit
  Just (Array.take i stmts <> [ sNext' ] <> rest)

matchApplyAssign :: GoExpr -> Maybe { tmp :: String, k1 :: Int, args1 :: Array GoExpr }
matchApplyAssign = case _ of
  GoAssign tmp (GoCall (GoSelector (GoVar "gopurs_runtime") fnName) args)
    | Just k1 <- applyFnArity fnName
    , k1 >= 1 && k1 <= 4
    , Array.length args == k1 + 1 ->
        Just { tmp, k1, args1: args }
  _ -> Nothing

applyFnArity :: String -> Maybe Int
applyFnArity = case _ of
  "Apply" -> Just 1
  "Apply2" -> Just 2
  "Apply3" -> Just 3
  "Apply4" -> Just 4
  _ -> Nothing

applyFnForArity :: Int -> Maybe String
applyFnForArity = case _ of
  2 -> Just "Apply2"
  3 -> Just "Apply3"
  4 -> Just "Apply4"
  5 -> Just "Apply5"
  _ -> Nothing

fuseApplyInStmt :: String -> Int -> Array GoExpr -> GoExpr -> Maybe GoExpr
fuseApplyInStmt tmp k1 args1 = case _ of
  GoAssign lhs rhs | lhs /= tmp -> GoAssign lhs <$> fuseApplyInExpr tmp k1 args1 rhs
  GoMutate lhs rhs | not (String.contains (Pattern tmp) lhs) && not (String.contains (Pattern "[") lhs) ->
    GoMutate lhs <$> fuseApplyInExpr tmp k1 args1 rhs
  GoReturn rhs -> GoReturn <$> fuseApplyInExpr tmp k1 args1 rhs
  _ -> Nothing

fuseApplyInExpr :: String -> Int -> Array GoExpr -> GoExpr -> Maybe GoExpr
fuseApplyInExpr tmp k1 args1 = go
  where
  go = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") fn2) args2
      | Just k2 <- applyFnArity fn2
      , Just mergedFn <- applyFnForArity (k1 + k2)
      , Just { head: GoVar callee, tail: extraArgs } <- Array.uncons args2
      , callee == tmp
      , Array.length extraArgs == k2
      , Array.all (\a -> isPureAtomicArg a && not (mentionsVar tmp a)) extraArgs ->
          Just (GoCall (GoSelector (GoVar "gopurs_runtime") mergedFn) (args1 <> extraArgs))
    GoSelector inner field -> (\i' -> GoSelector i' field) <$> go inner
    GoCall (GoSelector inner m) [] | m == "StrVal" || m == "FloatVal" ->
      (\i' -> GoCall (GoSelector i' m) []) <$> go inner
    GoPrefixOp op inner -> GoPrefixOp op <$> go inner
    GoBinOp op l r
      | not (mentionsVar tmp r) -> (\l' -> GoBinOp op l' r) <$> go l
      | isPureAtomicArg l && not (mentionsVar tmp l) -> (\r' -> GoBinOp op l r') <$> go r
    GoCall fn@(GoVar v) [ inner ] | v == "int64" || v == "float64" || v == "bool" || v == "uint32" ->
      (\i' -> GoCall fn [ i' ]) <$> go inner
    GoCall fn@(GoSelector (GoVar "gopurs_runtime") c) [ inner ] | c == "Int" || c == "Float" || c == "Bool" || c == "Str" ->
      (\i' -> GoCall fn [ i' ]) <$> go inner
    _ -> Nothing

isPureAtomicArg :: GoExpr -> Boolean
isPureAtomicArg = case _ of
  GoVar _ -> true
  GoInt _ -> true
  GoString _ -> true
  GoCall (GoSelector (GoVar "gopurs_runtime") c) [ a ] | c == "Int" || c == "Float" || c == "Bool" || c == "Str" ->
    isPureAtomicArg a
  GoCall (GoSelector (GoVar "gopurs_runtime") "StrWithCodeUnits") [ GoString _, GoInt _ ] -> true
  GoCall (GoVar c) [ a ] | c == "int64" || c == "float64" || c == "bool" || c == "uint32" ->
    isPureAtomicArg a
  GoRaw { text } ->
    let t = String.trim text
    in t == "gopurs_runtime.Value{}"
      || t == "true"
      || t == "false"
      || t == "nil"
      || (String.stripPrefix (Pattern "gopurs_runtime.Value{") t /= Nothing
            && String.stripSuffix (Pattern "}") t /= Nothing
            && not (String.contains (Pattern "(") t))
      || (String.stripPrefix (Pattern "int64(") t /= Nothing
            && String.stripSuffix (Pattern ")") t /= Nothing
            && not (String.contains (Pattern ",") t))
  _ -> false
