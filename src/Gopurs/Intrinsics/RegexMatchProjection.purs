module Gopurs.Intrinsics.RegexMatchProjection (optimize, rewrite, helperName, helperType, testHelperName, adapterName) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.CodeUnits as CU
import Data.String.Pattern (Pattern(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Gopurs.Cache.LookupTable as LookupTable
import Gopurs.Codegen.CodegenState (CodegenMetadata)
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.CoreFn as CoreFn
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendOperator(..), BackendOperator1(..), BackendSyntax(..), Level, Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn
import Gopurs.Opt.IrSyntax (annotation, strip, typed)

helperName :: String
helperName = "Data.String.Regex.matchWholeImpl"

testHelperName :: String
testHelperName = "Data.String.Regex.test"

adapterName :: String
adapterName = "Data.Array.NonEmpty.adaptMaybe"

resultType :: ExprType
resultType = Record (Row [ Tuple "matched" Boolean, Tuple "text" String ] Nothing)

matchedStringType :: ExprType
matchedStringType = ADT "Data.Maybe.Maybe" [ "Data", "Maybe", "Maybe" ] [ String ]

helperType :: ExprType
helperType = Func [ ADT "Data.String.Regex.Regex" [ "Data", "String", "Regex", "Regex" ] [], String ] resultType

testHelperType :: ExprType
testHelperType = Func [ ADT "Data.String.Regex.Regex" [ "Data", "String", "Regex", "Regex" ] [], String ] Boolean

-- The port explicitly opts into this contract. Older ports retain Regex.match.
-- Source references introduced here are included in the usual worker/cache
-- dependency collection because this pass runs before prepareModule finishes.
optimize :: CodegenMetadata -> BackendModule -> BackendModule
optimize metadata mod =
  let
    canMatchWhole = map normalize (LookupTable.lookup helperName metadata.globalTypes) == Just helperType
    canTest = map normalize (LookupTable.lookup testHelperName metadata.globalTypes) == Just testHelperType
  in
    if not canMatchWhole && not canTest then mod
    else mod { bindings = map (\group -> group { bindings = map (\(Tuple name value) -> Tuple name (visit canMatchWhole canTest value)) group.bindings }) mod.bindings }
  where
  visit canMatchWhole canTest original =
    let
      rewritten = case if canMatchWhole then rewriteWith (standardAdapter metadata) original else Nothing of
        Just r -> r
        Nothing -> case if canTest then rewriteExistence original else Nothing of
          Just r -> r
          Nothing -> original
    in
      case rewritten of
        NeutralExpr syntax -> NeutralExpr (map (visit canMatchWhole canTest) syntax)

-- Project `let m = Regex.match re s in body` to `Regex.test re s` when `m` is
-- only ever tag-tested (`Just` / `Nothing`) and its capture array is unused.
rewriteExistence :: NeutralExpr -> Maybe NeutralExpr
rewriteExistence original = do
  binding <- case strip original of
    Let ident level value body -> Just { ident, level, value, body }
    _ -> Nothing
  Tuple fn args <- application binding.value
  guard (named "Data.String.Regex" "match" fn && Array.length args == 2)
  arguments <- NEA.fromArray args
  guard (onlyTagTested binding.level binding.body)
  let call = typed Boolean (NeutralExpr (App
        (typed testHelperType (NeutralExpr (Var (Qualified (Just (ModuleName "Data.String.Regex")) (Ident "test")))))
        arguments))
      body' = replaceTagTests binding.ident binding.level binding.body
  pure (replace original (NeutralExpr (Let binding.ident binding.level call body')))

onlyTagTested :: Level -> NeutralExpr -> Boolean
onlyTagTested level expression@(NeutralExpr syntax)
  | justTest level expression || nothingTest level expression = true
  | otherwise = case strip expression of
      Local _ found | found == level -> false
      _ -> Syn.allSyntaxChild (onlyTagTested level) syntax

replaceTagTests :: Maybe Ident -> Level -> NeutralExpr -> NeutralExpr
replaceTagTests ident level expression@(NeutralExpr syntax)
  | justTest level expression = replace expression (typed Boolean (NeutralExpr (Local ident level)))
  | nothingTest level expression = replace expression (typed Boolean (NeutralExpr (PrimOp (Op1 OpBooleanNot (typed Boolean (NeutralExpr (Local ident level)))))))
  | otherwise = NeutralExpr (map (replaceTagTests ident level) syntax)

-- Admit the complete match/Just/head/Just consumer, then replace only the
-- observed whole-match value. Unknown uses, aliases, escapes, extra groups,
-- different constructors and unguarded payload accesses retain the original.
rewrite :: NeutralExpr -> Maybe NeutralExpr
rewrite = rewriteWith (named "Data.Array.NonEmpty" "adaptMaybe")

rewriteWith :: (NeutralExpr -> Boolean) -> NeutralExpr -> Maybe NeutralExpr
rewriteWith adapter original = do
  binding <- case strip original of
    Let ident level value body -> Just { ident, level, value, body }
    _ -> Nothing
  Tuple fn args <- application binding.value
  guard (named "Data.String.Regex" "match" fn && Array.length args == 2)
  arguments <- NEA.fromArray args
  let
    rewriteBranchExpr branchExpr = do
      outer <- justBranch binding.level branchExpr
      guard (independent [ binding.level ] outer.failure)
      first <- extractWholeHead adapter binding.level outer.success
      inner <- justBranch first.level first.body
      guard (independent ([ binding.level, first.level ] <> first.extraLevels) inner.failure)
      -- The only successful payload use is Just.value0. Reject references to the
      -- original array anywhere, including in callbacks and delayed computations.
      guard (independent ([ binding.level ] <> first.extraLevels) inner.success)
      let result = typed resultType (NeutralExpr (Local binding.ident binding.level))
          text = typed String (NeutralExpr (Accessor result (GetProp "text")))
          matched = typed Boolean (NeutralExpr (Accessor result (GetProp "matched")))
      success <- replacePayload first.level text inner.success
      let innerBody = replace first.body (NeutralExpr (Branch (NEA.singleton (Pair matched success)) inner.failure))
      pure (replace branchExpr (NeutralExpr (Branch (NEA.singleton (Pair matched innerBody)) outer.failure)))
  body' <- case rewriteBranchExpr binding.body of
    Just direct -> Just direct
    Nothing -> case strip binding.body of
      Let resIdent resLvl resVal resCont
        | resLvl /= binding.level && independent [ binding.level ] resCont -> do
            resVal' <- rewriteBranchExpr resVal
            pure (replace binding.body (NeutralExpr (Let resIdent resLvl resVal' resCont)))
      EffectBind resIdent resLvl resVal resCont
        | resLvl /= binding.level && independent [ binding.level ] resCont -> do
            resVal' <- rewriteBranchExpr resVal
            pure (replace binding.body (NeutralExpr (EffectBind resIdent resLvl resVal' resCont)))
      _ -> Nothing
  let call = typed resultType (NeutralExpr (App
        (typed helperType (NeutralExpr (Var (Qualified (Just (ModuleName "Data.String.Regex")) (Ident "matchWholeImpl")))))
        arguments))
  pure (replace original (NeutralExpr (Let binding.ident binding.level call body')))

-- Match either `let first = wholeHead (Just.V0 m) in body` or the fully-inlined
-- `let idx = Data.Array.indexImpl Just Nothing (Just.V0 m) 0 in let first = (if isTag Just idx then Just.V0 idx else Fail _) in body`.
extractWholeHead
  :: (NeutralExpr -> Boolean)
  -> Level
  -> NeutralExpr
  -> Maybe { level :: Level, body :: NeutralExpr, extraLevels :: Array Level }
extractWholeHead adapter matchLvl expr = case strip expr of
  Let _ level value body
    | level /= matchLvl && wholeHead adapter matchLvl value ->
        Just { level, body, extraLevels: [] }
    | level /= matchLvl && isIndexZero matchLvl value ->
        case strip body of
          Let _ headLvl headVal headBody
            | headLvl /= matchLvl && headLvl /= level && isJustUnwrap level headVal ->
                Just { level: headLvl, body: headBody, extraLevels: [ level ] }
          _ -> Nothing
  _ -> Nothing

isIndexZero :: Level -> NeutralExpr -> Boolean
isIndexZero matchLvl expr = case strip expr of
  UncurriedApp fn [ justArg, nothingArg, arrArg, idxArg ] ->
    check fn justArg nothingArg arrArg idxArg
  _ -> case application expr of
    Just (Tuple fn [ justArg, nothingArg, arrArg, idxArg ]) ->
      check fn justArg nothingArg arrArg idxArg
    _ -> false
  where
  check fn justArg nothingArg arrArg idxArg =
    named "Data.Array" "indexImpl" fn
      && isCanonicalJustArg justArg
      && isCanonicalNothingArg nothingArg
      && payload matchLvl arrArg
      && case strip idxArg of
           Lit (CoreFn.LitInt 0) -> true
           _ -> false

isCanonicalJustArg :: NeutralExpr -> Boolean
isCanonicalJustArg expr = case strip expr of
  Var q -> q == just
  CtorDef _ (CoreFn.ProperName "Maybe") (Ident "Just") _ -> true
  Abs params body | NEA.length params == 1 ->
    let Tuple _ pLvl = NEA.head params
    in case strip body of
      CtorSaturated q _ _ (Ident "Just") [ Tuple _ field ] -> q == just && local pLvl field
      _ -> false
  _ -> false

isCanonicalNothingArg :: NeutralExpr -> Boolean
isCanonicalNothingArg expr = case strip expr of
  Var q -> q == nothing
  CtorSaturated q _ _ (Ident "Nothing") [] -> q == nothing
  _ -> false

isJustUnwrap :: Level -> NeutralExpr -> Boolean
isJustUnwrap level expr = case strip expr of
  Branch branches fallback -> case NEA.toArray branches, strip fallback of
    [ Pair cond val ], Fail _ -> justTest level cond && payload level val
    _, _ -> false
  _ -> false

justBranch :: Level -> NeutralExpr -> Maybe { success :: NeutralExpr, failure :: NeutralExpr }
justBranch level expression = case strip expression of
  Branch branches failure -> case NEA.toArray branches of
    [ Pair condition success ] | justTest level condition -> Just { success, failure }
    [ Pair cond1 b1, Pair cond2 b2 ]
      | justTest level cond1 && nothingTest level cond2 -> Just { success: b1, failure: b2 }
      | nothingTest level cond1 && justTest level cond2 -> Just { success: b2, failure: b1 }
    _ -> Nothing
  _ -> Nothing

justTest :: Level -> NeutralExpr -> Boolean
justTest level expression = case strip expression of
  PrimOp (Op1 (OpIsTag ctor) value) -> ctor == just && local level value
  _ -> false

nothingTest :: Level -> NeutralExpr -> Boolean
nothingTest level expression = case strip expression of
  PrimOp (Op1 (OpIsTag ctor) value) -> ctor == nothing && local level value
  _ -> false

nothing :: Qualified Ident
nothing = Qualified (Just (ModuleName "Data.Maybe")) (Ident "Nothing")

wholeHead :: (NeutralExpr -> Boolean) -> Level -> NeutralExpr -> Boolean
wholeHead adapter level expression = case application expression of
  Just (Tuple fn [ value ]) -> named "Data.Array.NonEmpty" "head" fn && payload level value
  Just (Tuple fn [ head, value ])
    | adapter fn
    , named "Data.Array" "head" head
    , payload level value
    -- PBO retains the result annotation on this application but can introduce
    -- an unannotated Var for its monomorphized callee.
    , named "Data.Array.NonEmpty" "adaptMaybe" fn
        || map normalize (annotation expression) == Just matchedStringType -> true
  -- Inlined `adaptMaybe head x` = `fromJust partial (Data.Array.head x)`
  Just (Tuple fn [ _, inner ])
    | namedOrMono "Data.Maybe" "fromJust" fn
    , Just (Tuple headFn [ value ]) <- application inner
    , namedOrMono "Data.Array" "head" headFn
    , payload level value -> true
  _ -> false
  where
  namedOrMono owner base expr = case strip expr of
    Var (Qualified (Just (ModuleName m)) (Ident n)) ->
      m == owner && (n == base || String.indexOf (Pattern (base <> "__")) n == Just 0)
    _ -> false

payload :: Level -> NeutralExpr -> Boolean
payload level expression = case strip expression of
  Accessor value (GetCtorField ctor _ _ (Ident "Just") _ 0) -> ctor == just && local level value
  _ -> false

replacePayload :: Level -> NeutralExpr -> NeutralExpr -> Maybe NeutralExpr
replacePayload level value expression@(NeutralExpr syntax)
  | payload level expression = Just value
  | otherwise = case strip expression of
      Local _ found | found == level -> Nothing
      _ -> NeutralExpr <$> traverse (replacePayload level value) syntax

independent :: Array Level -> NeutralExpr -> Boolean
independent levels (NeutralExpr syntax) = case syntax of
  Local _ level -> not (Array.elem level levels)
  _ -> Syn.allSyntaxChild (independent levels) syntax

local :: Level -> NeutralExpr -> Boolean
local level expression = case strip expression of
  Local _ found -> level == found
  _ -> false

just :: Qualified Ident
just = Qualified (Just (ModuleName "Data.Maybe")) (Ident "Just")

named :: String -> String -> NeutralExpr -> Boolean
named owner name expression = case strip expression of
  Var found -> found == Qualified (Just (ModuleName owner)) (Ident name)
  _ -> false

application :: NeutralExpr -> Maybe (Tuple NeutralExpr (Array NeutralExpr))
application expression = case strip expression of
  App fn args -> case application fn of
    Just (Tuple head prior) -> Just (Tuple head (prior <> NEA.toArray args))
    Nothing -> Just (Tuple fn (NEA.toArray args))
  _ -> Nothing

replace :: NeutralExpr -> NeutralExpr -> NeutralExpr
replace (NeutralExpr syntax) replacement = case syntax of
  Typed ty value -> typed ty (replace value replacement)
  Syn.TypeApp value ty -> NeutralExpr (Syn.TypeApp (replace value replacement) ty)
  _ -> replacement

normalize :: ExprType -> ExprType
normalize (ForAll _ ty) = normalize ty
normalize (Func args ret) = case normalize ret of
  Func more result -> Func (map normalize args <> more) result
  result -> Func (map normalize args) result
normalize ty = ty

-- Monomorphization appends a decimal hash to the original name. globalTypes
-- indexes original TAST declarations, before that pass: a source declaration
-- bearing the same suffix must not acquire the adapter's semantics. Require
-- the precise instantiated adapter type as well as the original declaration.
standardAdapter :: CodegenMetadata -> NeutralExpr -> Boolean
standardAdapter metadata expression
  | named "Data.Array.NonEmpty" "adaptMaybe" expression = true
  | otherwise = case strip expression of
      Var (Qualified (Just (ModuleName "Data.Array.NonEmpty")) (Ident name)) ->
        case String.stripPrefix (Pattern "adaptMaybe__") name of
          Just suffix -> suffix /= ""
            && Array.all (\c -> c >= '0' && c <= '9') (CU.toCharArray suffix)
            && (case map normalize (LookupTable.lookup adapterName metadata.globalTypes) of
                  Just Any -> false
                  Just _ -> true
                  Nothing -> false)
            && not (LookupTable.member ("Data.Array.NonEmpty." <> name) metadata.globalTypes)
            && (case map normalize (annotation expression) of
                  Nothing -> true
                  Just ty -> ty == adapterType)
          Nothing -> false
      _ -> false
  where
  maybeString = matchedStringType
  maybeMaybeString = ADT "Data.Maybe.Maybe" [ "Data", "Maybe", "Maybe" ] [ maybeString ]
  values = CoreFn.Array maybeString
  adapterType = Func [ Func [ values ] maybeMaybeString, values ] maybeString

