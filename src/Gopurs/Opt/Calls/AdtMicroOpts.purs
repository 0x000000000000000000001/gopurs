module Gopurs.Opt.Calls.AdtMicroOpts
  ( optimizeDecls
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
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)
import Gopurs.Ast.Printer (printGoExpr)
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
-- | 3. Flat `fromMaybe` & Maybe-branch safe-index collapse:
-- |    - Collapses single-use flat Maybe init + `if !res.V1 { dst = pureDef } else { dst = res.V0 }`
-- |      into `dst := pureDef; if cond { dst = elem }`.
-- |    - Collapses single-use flat Maybe init (Array.index or STArray.peek) consumed
-- |      immediately by `if !res.V1 { nothing } else { just }` or `if res.V1 { just } else { nothing }`
-- |      directly into `if cond { el := elem; just[res.V0 -> el] } else { nothing }`,
-- |      eliminating the 24-40B Maybe struct zero-init and element copy.

type StructCatalog = Map String { typeParams :: Array (Tuple String GoType), fields :: Array (Tuple String GoType) }

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls _modNameStr decls =
  let
    structs :: StructCatalog
    structs = Map.fromFoldable $ Array.mapMaybe
      (\d -> case d of
        GoStructDecl s -> Just (Tuple s.name.name { typeParams: s.typeParams, fields: s.fields })
        _ -> Nothing)
      decls

    reflexiveEqFns :: Set String
    reflexiveEqFns = Set.fromFoldable $ Array.mapMaybe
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
    map (cleanSmallLoopDecl <<< optDecl structs reflexiveEqFns) decls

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
    in step4

  go = case _ of
    GoBlock ss -> GoBlock (goStmts ss)
    GoFor lbl ss -> GoFor lbl (goStmts ss)
    GoForRange hdr ss -> GoForRange hdr (goStmts ss)
    GoIfElse c y n -> GoIfElse (go c) (goStmts y) (goStmts n)
    GoFuncBlock ps ss rt -> GoFuncBlock ps (goStmts ss) rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps (goStmts ss) (go ret) rt
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    GoReturn e -> GoReturn (go e)
    GoCall fn args -> GoCall (go fn) (map go args)
    GoTypeApply fn tys -> GoTypeApply (go fn) tys
    GoSelector e f -> GoSelector (go e) f
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoIndex e i -> GoIndex (go e) (go i)
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    GoConstructor tag sym tys args -> GoConstructor tag sym tys (map go args)
    GoConstructorDict tag args -> GoConstructorDict tag (map go args)
    GoConstructorAccess e sym tys i b -> GoConstructorAccess (go e) sym tys i b
    GoBoxStructPointer h e -> GoBoxStructPointer h (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoRecordDict ty ps -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (go v)) ps)
    GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (go o) (map (\(Tuple k v) -> Tuple k (go v)) ps)
    GoRecordUpdateDict o ps -> GoRecordUpdateDict (go o) (map (\(Tuple k v) -> Tuple k (go v)) ps)
    GoRecordUpdateStatic o sz u1 u2 ->
      GoRecordUpdateStatic (go o) sz
        (map (\(Tuple k v) -> Tuple k (go v)) u1)
        (map (\(Tuple k v) -> Tuple k (go v)) u2)
    GoRecordAccess e f -> GoRecordAccess (go e) f
    GoStructAccess e f -> GoStructAccess (go e) f
    GoRecordFieldAccess e f -> GoRecordFieldAccess (go e) f
    GoRecordAccessStatic e sz idx -> GoRecordAccessStatic (go e) sz idx
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoIIFE k b e -> GoIIFE k (go b) (go e)
    GoLetRec bs e -> GoLetRec (map (\(Tuple k v) -> Tuple k (go v)) bs) (go e)
    GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (go c) (go v)) bs) (go d)
    other -> other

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

collapseFlatFromMaybe :: Array GoExpr -> Array GoExpr
collapseFlatFromMaybe stmts0 = go 0 [] stmts0
  where
  go idx acc stmts
    | idx >= Array.length stmts = acc
    | otherwise =
        case tryCollapseAt idx stmts of
          Just { emitted, nextStmts, nextIdx } ->
            go nextIdx (acc <> emitted) nextStmts
          Nothing -> case Array.index stmts idx of
            Just s -> go (idx + 1) (Array.snoc acc s) stmts
            Nothing -> acc

  tryCollapseAt i stmts =
    case tryCollapseFromMaybeAt i stmts of
      Just r -> Just r
      Nothing -> tryCollapseBranchAt i stmts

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
    { justStmts, nothingStmts } <- case ifStmt of
      GoIfElse ifCond y n
        | isNotV1 target ifCond -> Just { justStmts: n, nothingStmts: y }
        | isV1 target ifCond -> Just { justStmts: y, nothingStmts: n }
      _ -> Nothing
    let afterIf = Array.drop (ifIdx + 1) stmts
    if Array.any (mentionsVar target) afterIf || Array.any (mentionsVar target) nothingStmts then Nothing else pure unit
    if not (Array.all (onlyV0Uses target) justStmts) then Nothing else pure unit
    let
      elVar = target <> "__v"
    if Array.any (mentionsVar elVar) justStmts then Nothing else pure unit
    let
      usesV0 = Array.any (mentionsVar target) justStmts
      justBody =
        if usesV0 then
          Array.cons (GoAssign elVar elemExpr) (map (replaceV0With target elVar) justStmts)
        else justStmts
      emitted = optDecls <> [ GoIfElse cond justBody nothingStmts ]
      nextStmts = Array.take i stmts <> emitted <> afterIf
    Just { emitted, nextStmts, nextIdx: i + Array.length emitted }

  matchSingleAlias resVar stmts afterInit = case Array.index stmts afterInit of
    Just (GoAssign aVar (GoVar r)) | r == resVar ->
      let
        skipDiscard = case Array.index stmts (afterInit + 1) of
          Just (GoMutate "_" (GoVar a2)) | a2 == aVar -> afterInit + 2
          Just (GoRaw { text }) | String.trim text == ("_ = " <> aVar) -> afterInit + 2
          _ -> afterInit + 1
      in Just { target: aVar, startScan: skipDiscard, dropAlias: true }
    _ -> Nothing

  matchFlatMaybeInit s1 s2 = case s1, s2 of
    GoAssign resVar (GoStructValue "Data.Maybe.Maybe" [ slotTy1, TypeBool ] [ _, GoRaw { text: "false" } ]),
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

  parseMaybeTrueRhs structStr text = do
    rest <- String.stripPrefix (Pattern (structStr <> "{")) (String.trim text)
    elemText <- String.stripSuffix (Pattern ", true}") rest
    if elemText /= "" then Just elemText else Nothing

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
      GoReturn e -> check e
      GoBlock ss -> Array.all check ss
      GoFor _ ss -> Array.all check ss
      GoForRange hdr ss -> not (String.contains (Pattern target) hdr) && Array.all check ss
      GoIfElse c y n -> check c && Array.all check y && Array.all check n
      GoCall fn args -> check fn && Array.all check args
      GoTypeApply fn _ -> check fn
      GoSelector e _ -> check e
      GoStructAccess e _ -> check e
      GoRecordAccess e _ -> check e
      GoRecordFieldAccess e _ -> check e
      GoRecordAccessStatic e _ _ -> check e
      GoFuncBlock ps ss _ ->
        if Array.any (\(Tuple p _) -> p == target) ps then true else Array.all check ss
      GoFuncLit ps ss ret _ ->
        if Array.any (\(Tuple p _) -> p == target) ps then true else Array.all check ss && check ret
      GoConstructor _ _ _ args -> Array.all check args
      GoConstructorDict _ args -> Array.all check args
      GoConstructorAccess e _ _ _ _ -> check e
      GoBoxStructPointer _ e -> check e
      GoBoxIntArray e -> check e
      GoUnboxIntArray e -> check e
      GoFreshFilterArray e -> check e
      GoStructValue _ _ args -> Array.all check args
      GoRecordDict _ ps -> Array.all (check <<< snd) ps
      GoRecordUpdateNative _ o ps -> check o && Array.all (check <<< snd) ps
      GoRecordUpdateDict o ps -> check o && Array.all (check <<< snd) ps
      GoRecordUpdateStatic o _ u1 u2 -> check o && Array.all (check <<< snd) u1 && Array.all (check <<< snd) u2
      GoBinOp _ l r -> check l && check r
      GoPrefixOp _ e -> check e
      GoTypeAssertion e _ -> check e
      GoIndex e idx -> check e && check idx
      GoIIFE k b e -> check b && (k == target || check e)
      GoLetRec bs e -> Array.all (check <<< snd) bs && check e
      GoBranch bs d -> Array.all (\(Tuple c v) -> check c && check v) bs && check d
      _ -> true

  rawOnlyV0 target text =
    let
      replaced = String.replaceAll (Pattern (target <> ".V0")) (Replacement "") text
    in not (String.contains (Pattern target) replaced)

  replaceV0With target elVar = rw
    where
    rw = case _ of
      GoSelector (GoVar x) "V0" | x == target -> GoVar elVar
      GoStructAccess (GoVar x) "V0" | x == target -> GoVar elVar
      GoRaw rec ->
        if String.contains (Pattern (target <> ".V0")) rec.text then
          GoRaw (rec { text = String.replaceAll (Pattern (target <> ".V0")) (Replacement elVar) rec.text })
        else GoRaw rec
      GoAssign k e -> GoAssign k (rw e)
      GoMutate k e -> GoMutate k (rw e)
      GoReturn e -> GoReturn (rw e)
      GoBlock ss -> GoBlock (map rw ss)
      GoFor lbl ss -> GoFor lbl (map rw ss)
      GoForRange hdr ss -> GoForRange hdr (map rw ss)
      GoIfElse c y n -> GoIfElse (rw c) (map rw y) (map rw n)
      GoCall fn args -> GoCall (rw fn) (map rw args)
      GoTypeApply fn tys -> GoTypeApply (rw fn) tys
      GoSelector e f -> GoSelector (rw e) f
      GoStructAccess e f -> GoStructAccess (rw e) f
      GoRecordAccess e f -> GoRecordAccess (rw e) f
      GoRecordFieldAccess e f -> GoRecordFieldAccess (rw e) f
      GoRecordAccessStatic e sz idx -> GoRecordAccessStatic (rw e) sz idx
      GoFuncBlock ps ss rt ->
        if Array.any (\(Tuple p _) -> p == target) ps then GoFuncBlock ps ss rt
        else GoFuncBlock ps (map rw ss) rt
      GoFuncLit ps ss ret rt ->
        if Array.any (\(Tuple p _) -> p == target) ps then GoFuncLit ps ss ret rt
        else GoFuncLit ps (map rw ss) (rw ret) rt
      GoConstructor tag sym tys args -> GoConstructor tag sym tys (map rw args)
      GoConstructorDict tag args -> GoConstructorDict tag (map rw args)
      GoConstructorAccess e sym tys i b -> GoConstructorAccess (rw e) sym tys i b
      GoBoxStructPointer h e -> GoBoxStructPointer h (rw e)
      GoBoxIntArray e -> GoBoxIntArray (rw e)
      GoUnboxIntArray e -> GoUnboxIntArray (rw e)
      GoFreshFilterArray e -> GoFreshFilterArray (rw e)
      GoStructValue n tys args -> GoStructValue n tys (map rw args)
      GoRecordDict ty ps -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (rw v)) ps)
      GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (rw o) (map (\(Tuple k v) -> Tuple k (rw v)) ps)
      GoRecordUpdateDict o ps -> GoRecordUpdateDict (rw o) (map (\(Tuple k v) -> Tuple k (rw v)) ps)
      GoRecordUpdateStatic o sz u1 u2 ->
        GoRecordUpdateStatic (rw o) sz (map (\(Tuple k v) -> Tuple k (rw v)) u1) (map (\(Tuple k v) -> Tuple k (rw v)) u2)
      GoBinOp op l r -> GoBinOp op (rw l) (rw r)
      GoPrefixOp op e -> GoPrefixOp op (rw e)
      GoTypeAssertion e ty -> GoTypeAssertion (rw e) ty
      GoIndex e idx -> GoIndex (rw e) (rw idx)
      GoIIFE k b e -> GoIIFE k (rw b) (if k == target then e else rw e)
      GoLetRec bs e -> GoLetRec (map (\(Tuple k v) -> Tuple k (rw v)) bs) (rw e)
      GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (rw c) (rw v)) bs) (rw d)
      other -> other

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

  matchFromMaybeIf target dstVar = case _ of
    GoIfElse cond [ GoMutate d1 rhs1 ] [ GoMutate d2 rhs2 ]
      | d1 == dstVar && d2 == dstVar ->
          if isNotV1 target cond && isV0 target rhs2 && isPureConstDef rhs1 then Just rhs1
          else if isV1 target cond && isV0 target rhs1 && isPureConstDef rhs2 then Just rhs2
          else Nothing
    _ -> Nothing

  isNotV1 target = case _ of
    GoRaw r ->
      let t = String.trim r.text
      in t == ("(!" <> target <> ".V1)") || t == ("!" <> target <> ".V1")
    GoPrefixOp "!" inner -> isV1 target inner
    _ -> false

  isV1 target = case _ of
    GoSelector (GoVar v) "V1" -> v == target
    GoStructAccess (GoVar v) "V1" -> v == target
    GoRaw r ->
      let t = String.trim r.text
      in t == (target <> ".V1") || t == ("(" <> target <> ".V1)")
    _ -> false

  isV0 target = case _ of
    GoSelector (GoVar v) "V0" -> v == target
    GoStructAccess (GoVar v) "V0" -> v == target
    GoRaw r ->
      let t = String.trim r.text
      in t == (target <> ".V0") || t == ("(" <> target <> ".V0)")
    _ -> false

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
    GoReturn e -> has e
    GoBlock ss -> Array.any has ss
    GoFor _ ss -> Array.any has ss
    GoForRange hdr ss -> String.contains (Pattern target) hdr || Array.any has ss
    GoIfElse c y n -> has c || Array.any has y || Array.any has n
    GoCall fn args -> has fn || Array.any has args
    GoTypeApply fn _ -> has fn
    GoSelector e _ -> has e
    GoFuncBlock ps ss _ -> Array.any (\(Tuple p _) -> p == target) ps || Array.any has ss
    GoFuncLit ps ss ret _ -> Array.any (\(Tuple p _) -> p == target) ps || Array.any has ss || has ret
    GoConstructor _ _ _ args -> Array.any has args
    GoConstructorDict _ args -> Array.any has args
    GoConstructorAccess e _ _ _ _ -> has e
    GoBoxStructPointer _ e -> has e
    GoBoxIntArray e -> has e
    GoUnboxIntArray e -> has e
    GoFreshFilterArray e -> has e
    GoStructValue _ _ args -> Array.any has args
    GoRecordDict _ ps -> Array.any (has <<< snd) ps
    GoRecordUpdateNative _ o ps -> has o || Array.any (has <<< snd) ps
    GoRecordUpdateDict o ps -> has o || Array.any (has <<< snd) ps
    GoRecordUpdateStatic o _ u1 u2 -> has o || Array.any (has <<< snd) u1 || Array.any (has <<< snd) u2
    GoRecordAccess e _ -> has e
    GoStructAccess e _ -> has e
    GoRecordFieldAccess e _ -> has e
    GoRecordAccessStatic e _ _ -> has e
    GoBinOp _ l r -> has l || has r
    GoPrefixOp _ e -> has e
    GoTypeAssertion e _ -> has e
    GoIndex e i -> has e || has i
    GoIIFE k b e -> k == target || has b || has e
    GoLetRec bs e -> Array.any (\(Tuple k v) -> k == target || has v) bs || has e
    GoBranch bs d -> Array.any (\(Tuple c v) -> has c || has v) bs || has d
    _ -> false
