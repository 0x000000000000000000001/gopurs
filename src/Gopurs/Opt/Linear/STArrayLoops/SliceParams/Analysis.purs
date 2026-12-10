module Gopurs.Opt.Linear.STArrayLoops.SliceParams.Analysis
  ( SliceElemKind(..)
  , FactoryKind(..)
  , FnDeclRec
  , RootUsage
  , FnAnalysis
  , Int32FnData
  , MatchedSTOp(..)
  , SpecKey
  , emptyRootUsage
  , elemKindToGoType
  , elemKindTag
  , elemKindSliceFn
  , collectModuleFns
  , isLocalLiftedName
  , collectNonCallFnRefs
  , matchFactoryCall
  , factoryBaseKind
  , emitFactoryExpr
  , matchVarValueCopy
  , matchDeadUse
  , matchSTArrayIfElse
  , analyzeFunction
  , isSignedInt32
  , isInt32TypedExpr
  , isUncondInt32Runtime
  , isGuardedMulCall
  , collectInt32FnData
  , proveModuleInt32
  , computeProvenInt32Params
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Int as Int
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..))
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)
import Gopurs.Opt.Linear.STArrayLoops.Common (isSimpleIdent, matchSliceCond)
import Gopurs.Opt.Linear.STArrayLoops.CountedOpt (rawMentionsWord)

data SliceElemKind
  = ElemInt32
  | ElemInt64
  | ElemFloat64
  | ElemBool
  | ElemValue

derive instance eqSliceElemKind :: Eq SliceElemKind
derive instance ordSliceElemKind :: Ord SliceElemKind

elemKindToGoType :: SliceElemKind -> GoType
elemKindToGoType = case _ of
  ElemInt32 -> TypeNativeArray (TypeInterface "int32")
  ElemInt64 -> TypeNativeArray TypeInt64
  ElemFloat64 -> TypeNativeArray TypeFloat64
  ElemBool -> TypeNativeArray TypeBool
  ElemValue -> TypeNativeArray TypeValue

elemKindTag :: SliceElemKind -> String
elemKindTag = case _ of
  ElemInt32 -> "i32"
  ElemInt64 -> "i64"
  ElemFloat64 -> "f64"
  ElemBool -> "b"
  ElemValue -> "v"

elemKindSliceFn :: SliceElemKind -> String
elemKindSliceFn = case _ of
  ElemInt32 -> "gopurs_runtime.STArrayInt32s"
  ElemInt64 -> "gopurs_runtime.STArrayInts"
  ElemFloat64 -> "gopurs_runtime.STArrayFloats"
  ElemBool -> "gopurs_runtime.STArrayBools"
  ElemValue -> "gopurs_runtime.STArrayVals"

data FactoryKind
  = FacReplicateInt GoExpr GoExpr
  | FacReplicateFloat GoExpr GoExpr
  | FacReplicateBool GoExpr GoExpr
  | FacThawInts GoExpr
  | FacThawFloats GoExpr
  | FacThawBools GoExpr
  | FacRangeInt GoExpr GoExpr

derive instance eqFactoryKind :: Eq FactoryKind

type FnDeclRec =
  { name :: GoSymbol
  , params :: Array (Tuple String GoType)
  , result :: GoType
  , body :: GoExpr
  }

type RootUsage =
  { safe :: Boolean
  , sliceFns :: Set String
  , hasAccess :: Boolean
  , hasPoke :: Boolean
  , hasFreeze :: Boolean
  , pokeValVars :: Array String
  , peekDefaults :: Array GoExpr
  , passedTo :: Array { callee :: String, paramIdx :: Int }
  , swappedWith :: Set String
  }

emptyRootUsage :: RootUsage
emptyRootUsage =
  { safe: true
  , sliceFns: Set.empty
  , hasAccess: false
  , hasPoke: false
  , hasFreeze: false
  , pokeValVars: []
  , peekDefaults: []
  , passedTo: []
  , swappedWith: Set.empty
  }

type FnAnalysis =
  { factories :: Map String FactoryKind
  , valueParams :: Map String Int
  , paramIdxToName :: Map Int String
  , rootMap :: Map String String
  , usage :: Map String RootUsage
  , localRhs :: Map String GoExpr
  , pokeValInt32 :: Map String Boolean
  }

type SpecKey = Tuple String (Array (Tuple Int SliceElemKind))

-- ============================================================================
-- Module Function Indexing & Call-Site Collection
-- ============================================================================

collectModuleFns :: String -> Array GoDecl -> Map String FnDeclRec
collectModuleFns modNameStr decls =
  let ownerTag = "generated/" <> modNameStr
  in Map.fromFoldable $ Array.mapMaybe
    (\d -> case d of
      GoFunctionDecl fn | fn.name.owner == ownerTag -> Just (Tuple fn.name.name fn)
      _ -> Nothing)
    decls

isLocalLiftedName :: String -> Boolean
isLocalLiftedName name =
  String.contains (Pattern "___gopurs_local") name
    || String.contains (Pattern "__gopurs_sl_") name

-- Collect all functions referenced as non-call values (never mutate in-place).
collectNonCallFnRefs :: String -> Array GoDecl -> Set String
collectNonCallFnRefs modNameStr decls = foldl goDecl Set.empty decls
  where
  ownerTag = "generated/" <> modNameStr
  goDecl acc = case _ of
    GoFunctionDecl fn -> goExpr acc fn.body
    GoCachedValue b -> goExpr acc b.expression
    GoInitDecl _ e -> goExpr acc e
    _ -> acc
  goExpr acc = case _ of
    GoCall (GoRef (SymbolReference _)) args -> foldl goExpr acc args
    GoRef (SymbolReference sym) | sym.owner == ownerTag -> Set.insert sym.name acc
    GoBlock ss -> foldl goExpr acc ss
    GoIfElse c y n -> foldl goExpr (foldl goExpr (goExpr acc c) y) n
    GoFor _ ss -> foldl goExpr acc ss
    GoForRange _ ss -> foldl goExpr acc ss
    GoReturn e -> goExpr acc e
    GoAssign _ e -> goExpr acc e
    GoMutate _ e -> goExpr acc e
    GoCall fn args -> foldl goExpr (goExpr acc fn) args
    GoTypeApply f _ -> goExpr acc f
    GoSelector e _ -> goExpr acc e
    GoFuncBlock _ ss _ -> foldl goExpr acc ss
    GoFuncLit _ ss ret _ -> goExpr (foldl goExpr acc ss) ret
    GoConstructor _ _ _ args -> foldl goExpr acc args
    GoConstructorDict _ args -> foldl goExpr acc args
    GoConstructorAccess e _ _ _ _ -> goExpr acc e
    GoBoxStructPointer _ e -> goExpr acc e
    GoBoxIntArray e -> goExpr acc e
    GoUnboxIntArray e -> goExpr acc e
    GoFreshFilterArray e -> goExpr acc e
    GoStructValue _ _ args -> foldl goExpr acc args
    GoRecordDict _ ps -> foldl (\a (Tuple _ e) -> goExpr a e) acc ps
    GoRecordUpdateNative _ o ps -> foldl (\a (Tuple _ e) -> goExpr a e) (goExpr acc o) ps
    GoRecordUpdateDict o ps -> foldl (\a (Tuple _ e) -> goExpr a e) (goExpr acc o) ps
    GoRecordUpdateStatic o _ u1 u2 ->
      foldl (\a (Tuple _ e) -> goExpr a e) (foldl (\a (Tuple _ e) -> goExpr a e) (goExpr acc o) u1) u2
    GoRecordAccess e _ -> goExpr acc e
    GoStructAccess e _ -> goExpr acc e
    GoRecordFieldAccess e _ -> goExpr acc e
    GoRecordAccessStatic e _ _ -> goExpr acc e
    GoBinOp _ l r -> goExpr (goExpr acc l) r
    GoPrefixOp _ e -> goExpr acc e
    GoTypeAssertion e _ -> goExpr acc e
    GoIndex e i -> goExpr (goExpr acc e) i
    GoIIFE _ b bd -> goExpr (goExpr acc b) bd
    GoLetRec bs bd -> goExpr (foldl (\a (Tuple _ e) -> goExpr a e) acc bs) bd
    GoBranch bs d -> goExpr (foldl (\a (Tuple c v) -> goExpr (goExpr a c) v) acc bs) d
    _ -> acc

-- ============================================================================
-- Factory & STArray Pattern Matchers
-- ============================================================================

matchFactoryCall :: GoExpr -> Maybe FactoryKind
matchFactoryCall = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") m) args -> case m, args of
    "STArrayReplicateInt", [ n, x ] -> Just (FacReplicateInt n x)
    "STArrayReplicateFloat", [ n, x ] -> Just (FacReplicateFloat n x)
    "STArrayReplicateBool", [ n, x ] -> Just (FacReplicateBool n x)
    "STArrayThawInts", [ xs ] -> Just (FacThawInts xs)
    "STArrayThawFloats", [ xs ] -> Just (FacThawFloats xs)
    "STArrayThawBools", [ xs ] -> Just (FacThawBools xs)
    "STArrayRangeInt", [ lo, hi ] -> Just (FacRangeInt lo hi)
    _, _ -> Nothing
  _ -> Nothing

factoryBaseKind :: FactoryKind -> SliceElemKind
factoryBaseKind = case _ of
  FacReplicateInt _ _ -> ElemInt32
  FacReplicateFloat _ _ -> ElemFloat64
  FacReplicateBool _ _ -> ElemBool
  FacThawInts _ -> ElemInt64
  FacThawFloats _ -> ElemFloat64
  FacThawBools _ -> ElemBool
  FacRangeInt _ _ -> ElemInt32

emitFactoryExpr :: Boolean -> SliceElemKind -> FactoryKind -> GoExpr
emitFactoryExpr isReadOnly kind fac =
  let rt m = GoSelector (GoVar "gopurs_runtime") m
  in case kind, fac of
    ElemInt32, FacReplicateInt n x -> GoCall (rt "MakeSliceInt32") [ n, x ]
    ElemInt64, FacReplicateInt n x -> GoCall (rt "MakeSliceInt64") [ n, x ]
    ElemFloat64, FacReplicateFloat n x -> GoCall (rt "MakeSliceFloat64") [ n, x ]
    ElemBool, FacReplicateBool n x -> GoCall (rt "MakeSliceBool") [ n, x ]
    ElemInt64, FacThawInts xs ->
      if isReadOnly then xs else GoCall (rt "CloneSliceInt64") [ xs ]
    ElemFloat64, FacThawFloats xs ->
      if isReadOnly then xs else GoCall (rt "CloneSliceFloat64") [ xs ]
    ElemBool, FacThawBools xs ->
      if isReadOnly then xs else GoCall (rt "CloneSliceBool") [ xs ]
    ElemInt32, FacRangeInt lo hi -> GoCall (rt "MakeRangeSliceInt32") [ lo, hi ]
    ElemInt64, FacRangeInt lo hi -> GoCall (rt "MakeRangeSliceInt64") [ lo, hi ]
    _, _ -> GoCall (rt "STArrayNew") []

matchVarValueCopy :: String -> Maybe (Tuple String String)
matchVarValueCopy text = do
  rest <- String.stripPrefix (Pattern "var ") (String.trim text)
  case String.split (Pattern " gopurs_runtime.Value = ") rest of
    [ lhs, rhs ] ->
      let l = String.trim lhs
          r = String.trim rhs
      in if isSimpleIdent l && isSimpleIdent r then Just (Tuple l r) else Nothing
    _ -> Nothing

matchDeadUse :: String -> Maybe String
matchDeadUse text = do
  v <- String.stripPrefix (Pattern "_ = ") (String.trim text)
  let v' = String.trim v
  if isSimpleIdent v' then Just v' else Nothing

data MatchedSTOp
  = OpIntPoke
      { arrVar :: String
      , idxVar :: String
      , valVar :: String
      , okVar :: String
      }
  | OpSimplePoke
      { sliceFn :: String
      , arrVar :: String
      , idxVar :: String
      , valExpr :: GoExpr
      , okVar :: String
      }
  | OpIntPeekMaybe
      { arrVar :: String
      , idxVar :: String
      , resVar :: String
      , sl32Var :: String
      , fast32Text :: String
      , sl64Var :: String
      , fast64Text :: String
      }
  | OpSimplePeekMaybe
      { sliceFn :: String
      , arrVar :: String
      , idxVar :: String
      , resVar :: String
      , slVar :: String
      , fastText :: String
      }
  | OpIntPeekDefault
      { arrVar :: String
      , idxVar :: String
      , valVar :: String
      , defaultStmts :: Array GoExpr
      }
  | OpSimplePeekDefault
      { sliceFn :: String
      , arrVar :: String
      , idxVar :: String
      , valVar :: String
      , defaultStmts :: Array GoExpr
      }

matchSTArrayIfElse :: GoExpr -> Array GoExpr -> Array GoExpr -> Maybe MatchedSTOp
matchSTArrayIfElse cond yes no = case cond of
  GoRaw { text } -> do
    site <- matchSliceCond text
    case site.sliceFn, site.int32ValVar of
      "gopurs_runtime.STArrayInt32s", Just valVar ->
        matchIntPoke site valVar yes no
      "gopurs_runtime.STArrayInt32s", Nothing ->
        matchIntPeek site yes no
      fn, Nothing
        | fn == "gopurs_runtime.STArrayFloats"
            || fn == "gopurs_runtime.STArrayBools"
            || fn == "gopurs_runtime.STArrayVals" ->
            case matchSimplePoke site fn yes no of
              Just op -> Just op
              Nothing -> matchSimplePeek site fn yes no
      _, _ -> Nothing
  _ -> Nothing

matchIntPoke :: { slVar :: String, sliceFn :: String, arrVar :: String, idxVar :: String, int32ValVar :: Maybe String } -> String -> Array GoExpr -> Array GoExpr -> Maybe MatchedSTOp
matchIntPoke site valVar yes no = case yes, no of
  [ GoMutate lhs1 (GoCall (GoVar "int32") [ GoVar v1 ]), GoMutate okVar (GoRaw { text: "true" }) ]
  , [ GoIfElse (GoRaw { text: cond64 })
        [ GoMutate lhs64 (GoVar v2), GoMutate okVar2 (GoRaw { text: "true" }) ]
        [ GoMutate okVar3 (GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayPokeIntSlow") [ GoVar arrS, GoVar idxS, GoVar valS ]) ]
    ]
    | lhs1 == (site.slVar <> "[" <> site.idxVar <> "]")
    , v1 == valVar && v2 == valVar && valS == valVar
    , okVar2 == okVar && okVar3 == okVar
    , arrS == site.arrVar && idxS == site.idxVar
    , Just s64 <- matchSliceCond cond64
    , s64.sliceFn == "gopurs_runtime.STArrayInts"
    , s64.arrVar == site.arrVar && s64.idxVar == site.idxVar
    , lhs64 == (s64.slVar <> "[" <> site.idxVar <> "]") ->
        Just (OpIntPoke { arrVar: site.arrVar, idxVar: site.idxVar, valVar, okVar })
  _, _ -> Nothing

matchSimplePoke :: { slVar :: String, sliceFn :: String, arrVar :: String, idxVar :: String, int32ValVar :: Maybe String } -> String -> Array GoExpr -> Array GoExpr -> Maybe MatchedSTOp
matchSimplePoke site fn yes no =
  let
    expectedSlow = case fn of
      "gopurs_runtime.STArrayFloats" -> "STArrayPokeFloatSlow"
      "gopurs_runtime.STArrayBools" -> "STArrayPokeBoolSlow"
      "gopurs_runtime.STArrayVals" -> "STArrayPokeValueSlow"
      _ -> ""
  in case yes, no of
    [ GoMutate lhs1 valExpr, GoMutate okVar (GoRaw { text: "true" }) ]
    , [ GoMutate okVar2 (GoCall (GoSelector (GoVar "gopurs_runtime") slowFn) [ GoVar arrS, GoVar idxS, valExpr2 ]) ]
      | slowFn == expectedSlow
      , lhs1 == (site.slVar <> "[" <> site.idxVar <> "]")
      , okVar2 == okVar
      , arrS == site.arrVar && idxS == site.idxVar
      , valExpr == valExpr2 ->
          Just (OpSimplePoke { sliceFn: fn, arrVar: site.arrVar, idxVar: site.idxVar, valExpr, okVar })
    _, _ -> Nothing

matchIntPeek :: { slVar :: String, sliceFn :: String, arrVar :: String, idxVar :: String, int32ValVar :: Maybe String } -> Array GoExpr -> Array GoExpr -> Maybe MatchedSTOp
matchIntPeek site yes no = case yes, no of
  [ GoMutate resVar (GoRaw { text: fast32Text }) ]
  , [ GoIfElse (GoRaw { text: cond64 })
        [ GoMutate resVar2 (GoRaw { text: fast64Text }) ]
        slowBranch
    ]
    | resVar2 == resVar
    , Just s64 <- matchSliceCond cond64
    , s64.sliceFn == "gopurs_runtime.STArrayInts"
    , s64.arrVar == site.arrVar && s64.idxVar == site.idxVar ->
        case slowBranch of
          [ GoMutate resVar3 (GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayPeekIntMaybeSlow") [ GoVar arrS, GoVar idxS ]) ]
            | resVar3 == resVar && arrS == site.arrVar && idxS == site.idxVar ->
                Just (OpIntPeekMaybe { arrVar: site.arrVar, idxVar: site.idxVar, resVar, sl32Var: site.slVar, fast32Text, sl64Var: s64.slVar, fast64Text })
          [ GoAssign slowVar (GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayPeekIntMaybeSlow") [ GoVar arrS, GoVar idxS ])
          , GoIfElse (GoSelector (GoVar slowVar1) "V1")
              [ GoMutate resVar3 (GoSelector (GoVar slowVar2) "V0") ]
              defaultStmts
          ]
            | slowVar1 == slowVar && slowVar2 == slowVar
            , resVar3 == resVar && arrS == site.arrVar && idxS == site.idxVar
            , String.trim fast32Text == ("int64(" <> site.slVar <> "[" <> site.idxVar <> "])")
            , String.trim fast64Text == (s64.slVar <> "[" <> site.idxVar <> "]") ->
                Just (OpIntPeekDefault { arrVar: site.arrVar, idxVar: site.idxVar, valVar: resVar, defaultStmts })
          _ -> Nothing
  _, _ -> Nothing

matchSimplePeek :: { slVar :: String, sliceFn :: String, arrVar :: String, idxVar :: String, int32ValVar :: Maybe String } -> String -> Array GoExpr -> Array GoExpr -> Maybe MatchedSTOp
matchSimplePeek site fn yes no =
  let
    expectedSlow = case fn of
      "gopurs_runtime.STArrayFloats" -> "STArrayPeekFloatMaybeSlow"
      "gopurs_runtime.STArrayBools" -> "STArrayPeekBoolMaybeSlow"
      "gopurs_runtime.STArrayVals" -> "STArrayPeekValueMaybeSlow"
      _ -> ""
  in case yes, no of
    [ GoMutate resVar (GoRaw { text: fastText }) ]
    , [ GoMutate resVar2 (GoCall (GoSelector (GoVar "gopurs_runtime") slowFn) [ GoVar arrS, GoVar idxS ]) ]
      | slowFn == expectedSlow
      , resVar2 == resVar && arrS == site.arrVar && idxS == site.idxVar ->
          Just (OpSimplePeekMaybe { sliceFn: fn, arrVar: site.arrVar, idxVar: site.idxVar, resVar, slVar: site.slVar, fastText })
    [ GoMutate valVar (GoRaw { text: fastText }) ]
    , [ GoAssign slowVar (GoCall (GoSelector (GoVar "gopurs_runtime") slowFn) [ GoVar arrS, GoVar idxS ])
      , GoIfElse (GoSelector (GoVar slowVar1) "V1")
          [ GoMutate valVar2 (GoSelector (GoVar slowVar2) "V0") ]
          defaultStmts
      ]
      | slowFn == expectedSlow
      , slowVar1 == slowVar && slowVar2 == slowVar
      , valVar2 == valVar && arrS == site.arrVar && idxS == site.idxVar
      , String.trim fastText == (site.slVar <> "[" <> site.idxVar <> "]") ->
          Just (OpSimplePeekDefault { sliceFn: fn, arrVar: site.arrVar, idxVar: site.idxVar, valVar, defaultStmts })
    _, _ -> Nothing

-- ============================================================================
-- Single-Function Alias & Safe-Usage Analysis (Fail-Closed)
-- ============================================================================

analyzeFunction :: String -> Map String FnDeclRec -> FnDeclRec -> FnAnalysis
analyzeFunction modNameStr moduleFns fn =
  let
    ownerTag = "generated/" <> modNameStr
    valueParams = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple i (Tuple p ty)) -> if ty == TypeValue then Just (Tuple p i) else Nothing)
      (Array.mapWithIndex Tuple fn.params)
    paramIdxToName = Map.fromFoldable $ Array.mapWithIndex (\i (Tuple p _) -> Tuple i p) fn.params

    -- Pass 1: Collect local factory bindings, single-assignment RHS, and raw aliases.
    scan0 = scanBindings fn.body
    factories = Map.filterKeys (\k -> not (Set.member k scan0.multiBound) && not (Map.member k valueParams)) scan0.factories
    roots = Set.union (Set.fromFoldable (Map.keys valueParams)) (Set.fromFoldable (Map.keys factories))

    -- Resolve alias chains `u -> root` (only single-assigned non-mutated aliases, or root itself).
    rootMap = resolveAliases roots scan0.aliasEdges scan0.mutatedVars scan0.shadowedVars

    -- Pass 2: Validate EVERY expression/statement in `fn.body` against `rootMap`.
    initUsage = Map.fromFoldable (map (\r -> Tuple r emptyRootUsage) (Set.toUnfoldable roots :: Array String))
    finalUsage = validateBody ownerTag moduleFns roots rootMap scan0.localRhs fn.body initUsage
    -- Also mark any root whose name is shadowed by an inner closure parameter as unsafe.
    usage1 = foldl (\u v -> markUnsafe v u) finalUsage (Set.toUnfoldable (Set.intersection roots scan0.shadowedVars) :: Array String)
  in
    { factories
    , valueParams
    , paramIdxToName
    , rootMap
    , usage: usage1
    , localRhs: scan0.localRhs
    , pokeValInt32: Map.empty
    }

type BindingScan =
  { factories :: Map String FactoryKind
  , aliasEdges :: Map String (Maybe String)
  , localRhs :: Map String GoExpr
  , multiBound :: Set String
  , mutatedVars :: Set String
  , shadowedVars :: Set String
  }

scanBindings :: GoExpr -> BindingScan
scanBindings rootExpr = go initScan rootExpr
  where
  initScan =
    { factories: Map.empty
    , aliasEdges: Map.empty
    , localRhs: Map.empty
    , multiBound: Set.empty
    , mutatedVars: Set.empty
    , shadowedVars: Set.empty
    }

  recordAssign lhs rhs acc =
    let
      sameFacDup = case matchFactoryCall rhs, Map.lookup lhs acc.factories of
        Just fk, Just prevFk -> fk == prevFk && not (Set.member lhs acc.multiBound)
        _, _ -> false
      isDup = (Map.member lhs acc.aliasEdges || Set.member lhs acc.multiBound) && not sameFacDup
      multi' = if isDup then Set.insert lhs acc.multiBound else acc.multiBound
      edges' = case rhs of
        GoVar src ->
          if isDup then Map.insert lhs Nothing acc.aliasEdges
          else Map.insert lhs (Just src) acc.aliasEdges
        _ -> Map.insert lhs Nothing acc.aliasEdges
      facs' = case matchFactoryCall rhs of
        Just fk | not isDup -> Map.insert lhs fk acc.factories
        _ -> Map.delete lhs acc.factories
      rhsMap' = if isDup then Map.delete lhs acc.localRhs else Map.insert lhs rhs acc.localRhs
    in acc { factories = facs', aliasEdges = edges', localRhs = rhsMap', multiBound = multi' }

  goMany acc xs = foldl go acc xs

  go acc = case _ of
    GoAssign lhs rhs ->
      let acc1 = recordAssign lhs rhs acc
      in go acc1 rhs
    GoMutate lhs rhs ->
      let acc1 = if lhs /= "_" && isSimpleIdent lhs then acc { mutatedVars = Set.insert lhs acc.mutatedVars } else acc
      in go acc1 rhs
    GoRaw { text } -> case matchVarValueCopy text of
      Just (Tuple lhs rhsVar) -> recordAssign lhs (GoVar rhsVar) acc
      Nothing -> acc
    GoBlock ss -> goMany acc ss
    GoIfElse c y n -> goMany (goMany (go acc c) y) n
    GoFor _ ss -> goMany acc ss
    GoForRange _ ss -> goMany acc ss
    GoReturn e -> go acc e
    GoCall fn args -> goMany (go acc fn) args
    GoTypeApply f _ -> go acc f
    GoSelector e _ -> go acc e
    GoFuncBlock ps ss _ ->
      let acc1 = foldl (\a (Tuple p _) -> a { shadowedVars = Set.insert p a.shadowedVars }) acc ps
      in goMany acc1 ss
    GoFuncLit ps ss ret _ ->
      let acc1 = foldl (\a (Tuple p _) -> a { shadowedVars = Set.insert p a.shadowedVars }) acc ps
      in go (goMany acc1 ss) ret
    GoConstructor _ _ _ args -> goMany acc args
    GoConstructorDict _ args -> goMany acc args
    GoConstructorAccess e _ _ _ _ -> go acc e
    GoBoxStructPointer _ e -> go acc e
    GoBoxIntArray e -> go acc e
    GoUnboxIntArray e -> go acc e
    GoFreshFilterArray e -> go acc e
    GoStructValue _ _ args -> goMany acc args
    GoRecordDict _ ps -> foldl (\a (Tuple _ e) -> go a e) acc ps
    GoRecordUpdateNative _ o ps -> foldl (\a (Tuple _ e) -> go a e) (go acc o) ps
    GoRecordUpdateDict o ps -> foldl (\a (Tuple _ e) -> go a e) (go acc o) ps
    GoRecordUpdateStatic o _ u1 u2 ->
      foldl (\a (Tuple _ e) -> go a e) (foldl (\a (Tuple _ e) -> go a e) (go acc o) u1) u2
    GoRecordAccess e _ -> go acc e
    GoStructAccess e _ -> go acc e
    GoRecordFieldAccess e _ -> go acc e
    GoRecordAccessStatic e _ _ -> go acc e
    GoBinOp _ l r -> go (go acc l) r
    GoPrefixOp _ e -> go acc e
    GoTypeAssertion e _ -> go acc e
    GoIndex e i -> go (go acc e) i
    GoIIFE _ b bd -> go (go acc b) bd
    GoLetRec bs bd -> go (foldl (\a (Tuple _ e) -> go a e) acc bs) bd
    GoBranch bs d -> go (foldl (\a (Tuple c v) -> go (go a c) v) acc bs) d
    _ -> acc

resolveAliases :: Set String -> Map String (Maybe String) -> Set String -> Set String -> Map String String
resolveAliases roots aliasEdges mutatedVars shadowedVars =
  let
    resolveOne depth v
      | depth > 12 = Nothing
      | Set.member v shadowedVars = Nothing
      | Set.member v roots = Just v
      | Set.member v mutatedVars = Nothing
      | otherwise = case Map.lookup v aliasEdges of
          Just (Just parent) | parent /= v -> resolveOne (depth + 1) parent
          _ -> Nothing
    allKeys = Set.union roots (Set.fromFoldable (Map.keys aliasEdges))
  in
    Map.fromFoldable $ Array.mapMaybe
      (\k -> map (\r -> Tuple k r) (resolveOne 0 k))
      (Set.toUnfoldable allKeys :: Array String)

adjustMap :: forall k v. Ord k => (v -> v) -> k -> Map k v -> Map k v
adjustMap f = Map.update (Just <<< f)

markUnsafe :: String -> Map String RootUsage -> Map String RootUsage
markUnsafe root u = adjustMap (_ { safe = false }) root u

validateBody
  :: String
  -> Map String FnDeclRec
  -> Set String
  -> Map String String
  -> Map String GoExpr
  -> GoExpr
  -> Map String RootUsage
  -> Map String RootUsage
validateBody ownerTag moduleFns roots rootMap _localRhs bodyExpr initUsage = goStmt initUsage bodyExpr
  where
  trackedVars :: Array String
  trackedVars = Set.toUnfoldable (Map.keys rootMap)

  rootOf :: String -> Maybe String
  rootOf v = Map.lookup v rootMap

  failRawText txt acc =
    foldl
      (\a v ->
        if rawMentionsWord v txt then
          case rootOf v of
            Just r -> markUnsafe r a
            Nothing -> a
        else a)
      acc
      trackedVars

  failTrackedInExpr acc expr = case expr of
    GoVar v -> case rootOf v of
      Just r -> markUnsafe r acc
      Nothing -> acc
    GoRaw { text } -> failRawText text acc
    GoBlock ss -> foldl failTrackedInExpr acc ss
    GoIfElse c y n -> foldl failTrackedInExpr (foldl failTrackedInExpr (failTrackedInExpr acc c) y) n
    GoFor _ ss -> foldl failTrackedInExpr acc ss
    GoForRange h ss -> foldl failTrackedInExpr (failRawText h acc) ss
    GoReturn e -> failTrackedInExpr acc e
    GoAssign _ e -> failTrackedInExpr acc e
    GoMutate lhs e -> failTrackedInExpr (failRawText lhs acc) e
    GoCall fn args -> foldl failTrackedInExpr (failTrackedInExpr acc fn) args
    GoTypeApply f _ -> failTrackedInExpr acc f
    GoSelector e _ -> failTrackedInExpr acc e
    GoFuncBlock _ ss _ -> foldl failTrackedInExpr acc ss
    GoFuncLit _ ss ret _ -> failTrackedInExpr (foldl failTrackedInExpr acc ss) ret
    GoConstructor _ _ _ args -> foldl failTrackedInExpr acc args
    GoConstructorDict _ args -> foldl failTrackedInExpr acc args
    GoConstructorAccess e _ _ _ _ -> failTrackedInExpr acc e
    GoBoxStructPointer _ e -> failTrackedInExpr acc e
    GoBoxIntArray e -> failTrackedInExpr acc e
    GoUnboxIntArray e -> failTrackedInExpr acc e
    GoFreshFilterArray e -> failTrackedInExpr acc e
    GoStructValue _ _ args -> foldl failTrackedInExpr acc args
    GoRecordDict _ ps -> foldl (\a (Tuple _ e) -> failTrackedInExpr a e) acc ps
    GoRecordUpdateNative _ o ps -> foldl (\a (Tuple _ e) -> failTrackedInExpr a e) (failTrackedInExpr acc o) ps
    GoRecordUpdateDict o ps -> foldl (\a (Tuple _ e) -> failTrackedInExpr a e) (failTrackedInExpr acc o) ps
    GoRecordUpdateStatic o _ u1 u2 ->
      foldl (\a (Tuple _ e) -> failTrackedInExpr a e) (foldl (\a (Tuple _ e) -> failTrackedInExpr a e) (failTrackedInExpr acc o) u1) u2
    GoRecordAccess e _ -> failTrackedInExpr acc e
    GoStructAccess e _ -> failTrackedInExpr acc e
    GoRecordFieldAccess e _ -> failTrackedInExpr acc e
    GoRecordAccessStatic e _ _ -> failTrackedInExpr acc e
    GoBinOp _ l r -> failTrackedInExpr (failTrackedInExpr acc l) r
    GoPrefixOp _ e -> failTrackedInExpr acc e
    GoTypeAssertion e _ -> failTrackedInExpr acc e
    GoIndex e i -> failTrackedInExpr (failTrackedInExpr acc e) i
    GoIIFE _ b bd -> failTrackedInExpr (failTrackedInExpr acc b) bd
    GoLetRec bs bd -> failTrackedInExpr (foldl (\a (Tuple _ e) -> failTrackedInExpr a e) acc bs) bd
    GoBranch bs d -> failTrackedInExpr (foldl (\a (Tuple c v) -> failTrackedInExpr (failTrackedInExpr a c) v) acc bs) d
    _ -> acc

  recordSliceUse root fnName isPoke mbValVar mbDef acc =
    adjustMap
      (\u -> u
        { sliceFns = Set.insert fnName u.sliceFns
        , hasAccess = true
        , hasPoke = u.hasPoke || isPoke
        , pokeValVars = case mbValVar of
            Just v -> Array.snoc u.pokeValVars v
            Nothing -> u.pokeValVars
        , peekDefaults = case mbDef of
            Just d -> Array.snoc u.peekDefaults d
            Nothing -> u.peekDefaults
        })
      root
      acc

  goStmt acc stmt = case stmt of
    GoBlock ss -> foldl goStmt acc ss
    GoFor _ ss -> foldl goStmt acc ss
    GoForRange h ss -> foldl goStmt (failRawText h acc) ss
    GoRaw { text } ->
      case matchDeadUse text of
        Just _ -> acc
        Nothing -> case matchVarValueCopy text of
          Just (Tuple lhs rhsVar) -> case rootOf rhsVar of
            Just r ->
              if Map.lookup lhs rootMap == Just r then acc
              else markUnsafe r acc
            Nothing -> acc
          Nothing -> failTrackedInExpr acc stmt
    GoAssign lhs rhs ->
      case matchFactoryCall rhs of
        Just _ | Set.member lhs roots ->
          -- Factory arguments themselves must not reference other tracked roots.
          failTrackedInExpr acc rhs
        _ -> case rhs of
          GoVar v -> case rootOf v of
            Just r ->
              if Map.lookup lhs rootMap == Just r then acc
              else markUnsafe r acc
            Nothing -> acc
          _ -> goExpr acc rhs
    GoMutate lhs rhs ->
      if lhs == "_" then case rhs of
        GoVar _ -> acc
        _ -> goExpr acc rhs
      else case rootOf lhs, rhs of
        Just rL, GoVar vR -> case rootOf vR of
          Just rR | Set.member lhs roots ->
            if rL == rR then acc
            else
              -- Two roots swapped in a loop header (e.g. ping-pong buffers).
              let a1 = adjustMap (\u -> u { swappedWith = Set.insert rR u.swappedWith }) rL acc
              in adjustMap (\u -> u { swappedWith = Set.insert rL u.swappedWith }) rR a1
          Just rR -> markUnsafe rR (markUnsafe rL acc)
          Nothing -> markUnsafe rL acc
        Just rL, _ -> goExpr (markUnsafe rL acc) rhs
        Nothing, _ -> goExpr (failRawText lhs acc) rhs
    GoIfElse c y n ->
      case matchSTArrayIfElse c y n of
        Just op -> case op of
          OpIntPoke { arrVar, valVar } -> case rootOf arrVar of
            Just r -> recordSliceUse r "gopurs_runtime.STArrayInt32s" true (Just valVar) Nothing acc
            Nothing -> foldl goStmt (foldl goStmt (goExpr acc c) y) n
          OpSimplePoke { sliceFn, arrVar, valExpr } -> case rootOf arrVar of
            Just r -> goExpr (recordSliceUse r sliceFn true Nothing Nothing acc) valExpr
            Nothing -> foldl goStmt (foldl goStmt (goExpr acc c) y) n
          OpIntPeekMaybe { arrVar } -> case rootOf arrVar of
            Just r -> recordSliceUse r "gopurs_runtime.STArrayInt32s" false Nothing Nothing acc
            Nothing -> foldl goStmt (foldl goStmt (goExpr acc c) y) n
          OpSimplePeekMaybe { sliceFn, arrVar } -> case rootOf arrVar of
            Just r -> recordSliceUse r sliceFn false Nothing Nothing acc
            Nothing -> foldl goStmt (foldl goStmt (goExpr acc c) y) n
          OpIntPeekDefault { arrVar, defaultStmts } -> case rootOf arrVar of
            Just r ->
              let defExpr = extractDefaultAssignVal defaultStmts
                  a1 = recordSliceUse r "gopurs_runtime.STArrayInt32s" false Nothing defExpr acc
              in foldl goStmt a1 defaultStmts
            Nothing -> foldl goStmt (foldl goStmt (goExpr acc c) y) n
          OpSimplePeekDefault { sliceFn, arrVar, defaultStmts } -> case rootOf arrVar of
            Just r ->
              let a1 = recordSliceUse r sliceFn false Nothing Nothing acc
              in foldl goStmt a1 defaultStmts
            Nothing -> foldl goStmt (foldl goStmt (goExpr acc c) y) n
        Nothing -> foldl goStmt (foldl goStmt (goExpr acc c) y) n
    GoReturn e -> goExpr acc e
    other -> goExpr acc other

  goExpr acc expr = case expr of
    GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayLength") [ GoVar v ] ->
      case rootOf v of
        Just r -> adjustMap (\u -> u { hasAccess = true }) r acc
        Nothing -> acc
    GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayUnsafeFreeze") [ GoVar v ] ->
      case rootOf v of
        Just r -> adjustMap (\u -> u { hasAccess = true, hasFreeze = true }) r acc
        Nothing -> acc
    GoCall (GoRef (SymbolReference sym)) args
      | sym.owner == ownerTag
      , Just calleeFn <- Map.lookup sym.name moduleFns ->
          foldl
            (\a (Tuple i arg) -> case arg of
              GoVar v | Just r <- rootOf v ->
                case Array.index calleeFn.params i of
                  Just (Tuple _ TypeValue) ->
                    adjustMap (\u -> u { passedTo = Array.snoc u.passedTo { callee: sym.name, paramIdx: i } }) r a
                  _ -> markUnsafe r a
              _ -> goExpr a arg)
            acc
            (Array.mapWithIndex Tuple args)
    GoFuncBlock _ ss _ -> foldl goStmt acc ss
    GoFuncLit _ ss ret _ -> goExpr (foldl goStmt acc ss) ret
    GoBlock ss -> foldl goStmt acc ss
    GoIfElse _ _ _ -> goStmt acc expr
    GoFor _ _ -> goStmt acc expr
    GoForRange _ _ -> goStmt acc expr
    GoCall (GoFuncBlock _ ss _) args -> foldl goStmt (foldl goExpr acc args) ss
    GoCall (GoFuncLit _ ss ret _) args -> goExpr (foldl goStmt (foldl goExpr acc args) ss) ret
    GoCall fn args -> foldl goExpr (goExpr acc fn) args
    GoBinOp _ l r -> goExpr (goExpr acc l) r
    GoPrefixOp _ e -> goExpr acc e
    GoSelector e _ -> goExpr acc e
    GoTypeApply f _ -> goExpr acc f
    GoIndex e i -> goExpr (goExpr acc e) i
    GoConstructor _ _ _ args -> foldl goExpr acc args
    GoConstructorDict _ args -> foldl goExpr acc args
    GoConstructorAccess e _ _ _ _ -> goExpr acc e
    GoBoxStructPointer _ e -> goExpr acc e
    GoBoxIntArray e -> goExpr acc e
    GoUnboxIntArray e -> goExpr acc e
    GoFreshFilterArray e -> goExpr acc e
    GoStructValue _ _ args -> foldl goExpr acc args
    GoRecordDict _ ps -> foldl (\a (Tuple _ e) -> goExpr a e) acc ps
    GoRecordUpdateNative _ o ps -> foldl (\a (Tuple _ e) -> goExpr a e) (goExpr acc o) ps
    GoRecordUpdateDict o ps -> foldl (\a (Tuple _ e) -> goExpr a e) (goExpr acc o) ps
    GoRecordUpdateStatic o _ u1 u2 ->
      foldl (\a (Tuple _ e) -> goExpr a e) (foldl (\a (Tuple _ e) -> goExpr a e) (goExpr acc o) u1) u2
    GoRecordAccess e _ -> goExpr acc e
    GoStructAccess e _ -> goExpr acc e
    GoRecordFieldAccess e _ -> goExpr acc e
    GoRecordAccessStatic e _ _ -> goExpr acc e
    GoTypeAssertion e _ -> goExpr acc e
    GoIIFE _ b bd -> goExpr (goExpr acc b) bd
    GoBranch bs d -> goExpr (foldl (\a (Tuple c v) -> goExpr (goExpr a c) v) acc bs) d
    -- Any bare GoVar of a tracked root in an unrecognized expression position fails closed!
    other -> failTrackedInExpr acc other

extractDefaultAssignVal :: Array GoExpr -> Maybe GoExpr
extractDefaultAssignVal ss = case Array.last ss of
  Just (GoMutate _ rhs) -> Just rhs
  _ -> Nothing

-- ============================================================================
-- Module-Wide Proven-Int32 Fixpoint (Coinductive for ElemInt32 candidates)
-- ============================================================================

isSignedInt32 :: Int -> Boolean
isSignedInt32 n = n >= (-2147483648) && n <= 2147483647

intLitOf :: GoExpr -> Maybe Int
intLitOf = case _ of
  GoInt n -> Just n
  GoCall (GoVar "int64") [ GoInt n ] -> Just n
  GoRaw { text } -> Int.fromString (String.trim text)
  _ -> Nothing

isUncondInt32Runtime :: String -> Array GoExpr -> Boolean
isUncondInt32Runtime m args = case m of
  "IntAdd" -> true
  "IntSub" -> true
  "IntMul" -> true
  "IntMulExact32" -> true
  "IntMulSlow" -> true
  "IntNegate" -> true
  "IntBitAnd" -> true
  "IntBitOr" -> true
  "IntBitXor" -> true
  "IntBitNot" -> true
  "IntShl" -> true
  "IntShr" -> true
  "IntZshr" -> true
  "IntModPos32" -> true
  "IntDivPos32" -> true
  "IntModPos64" -> case args of
    [ _, d ] -> case intLitOf d of
      Just n -> n > 0 && n <= 2147483647
      Nothing -> false
    _ -> false
  _ -> false

isGuardedMulCall :: GoExpr -> Boolean
isGuardedMulCall = case _ of
  GoCall (GoFuncBlock [ Tuple "guardedLeft" TypeInt64, Tuple "guardedRight" TypeInt64 ]
    [ GoIfElse _ [ GoReturn (GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ _ ] ]) ] []
    , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") mulFn) _)
    ] TypeInt64) [ _, _ ] -> mulFn == "IntMul" || mulFn == "IntMulSlow"
  _ -> false

type Int32FnData =
  { writes :: Map String (Array GoExpr)
  , tainted :: Set String
  , returns :: Array GoExpr
  , peekValRoots :: Map String { arrRoot :: String, defExpr :: Maybe GoExpr }
  , callsTo :: Array { callee :: String, argIdx :: Int, argExpr :: GoExpr }
  }

collectInt32FnData :: String -> Map String FnDeclRec -> Map String String -> FnDeclRec -> Int32FnData
collectInt32FnData modNameStr moduleFns rootMap fn =
  let
    ownerTag = "generated/" <> modNameStr
    initD =
      { writes: Map.empty
      , tainted: Set.empty
      , returns: []
      , peekValRoots: Map.empty
      , callsTo: []
      }
    addWrite v rhs d = d { writes = Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) rhs)) v d.writes }
    scanCalls d expr = case expr of
      GoCall (GoRef (SymbolReference sym)) args | sym.owner == ownerTag && Map.member sym.name moduleFns ->
        let d1 = foldl (\a (Tuple i arg) -> a { callsTo = Array.snoc a.callsTo { callee: sym.name, argIdx: i, argExpr: arg } }) d (Array.mapWithIndex Tuple args)
        in foldl scanCalls d1 args
      GoCall f args -> foldl scanCalls (scanCalls d f) args
      GoBinOp _ l r -> scanCalls (scanCalls d l) r
      GoPrefixOp _ e -> scanCalls d e
      GoSelector e _ -> scanCalls d e
      GoIndex e i -> scanCalls (scanCalls d e) i
      GoStructValue _ _ args -> foldl scanCalls d args
      GoConstructor _ _ _ args -> foldl scanCalls d args
      GoRecordDict _ ps -> foldl (\a (Tuple _ e) -> scanCalls a e) d ps
      GoRecordUpdateNative _ o ps -> foldl (\a (Tuple _ e) -> scanCalls a e) (scanCalls d o) ps
      GoFuncBlock _ ss _ -> foldl goStmt d ss
      GoFuncLit _ ss ret _ -> scanCalls (foldl goStmt d ss) ret
      GoBlock ss -> foldl goStmt d ss
      GoIfElse _ _ _ -> goStmt d expr
      GoFor _ _ -> goStmt d expr
      GoForRange _ _ -> goStmt d expr
      GoBranch bs def -> goStmt (foldl (\a (Tuple c v) -> goStmt (scanCalls a c) v) d bs) def
      GoIIFE _ b bd -> goStmt (goStmt d b) bd
      GoTypeAssertion e _ -> scanCalls d e
      GoTypeApply f _ -> scanCalls d f
      GoRecordAccess e _ -> scanCalls d e
      GoStructAccess e _ -> scanCalls d e
      GoRecordFieldAccess e _ -> scanCalls d e
      GoRecordAccessStatic e _ _ -> scanCalls d e
      GoBoxStructPointer _ e -> scanCalls d e
      GoBoxIntArray e -> scanCalls d e
      GoUnboxIntArray e -> scanCalls d e
      GoFreshFilterArray e -> scanCalls d e
      _ -> d
    goStmt d = case _ of
      GoBlock ss -> foldl goStmt d ss
      GoFor _ ss -> foldl goStmt d ss
      GoForRange _ ss -> foldl goStmt d ss
      GoBranch bs def -> goStmt (foldl (\a (Tuple c v) -> goStmt (scanCalls a c) v) d bs) def
      GoIIFE _ b bd -> goStmt (goStmt d b) bd
      GoAssign lhs rhs -> scanCalls (addWrite lhs rhs d) rhs
      GoMutate lhs rhs ->
        let
          d1 =
            case parseVarInt64DeclLhs lhs of
              Just v -> addWrite v rhs d
              Nothing -> if lhs /= "_" && isSimpleIdent lhs then addWrite lhs rhs d else d
        in scanCalls d1 rhs
      GoReturn e -> scanCalls (d { returns = Array.snoc d.returns e }) e
      GoRaw { text } -> case parseVarInt64Copy text of
        Just (Tuple lhs rhsVar) -> addWrite lhs (GoVar rhsVar) d
        Nothing -> d
      GoIfElse c y n ->
        case matchSTArrayIfElse c y n of
          Just (OpIntPeekDefault { arrVar, valVar, defaultStmts }) ->
            let
              d1 = case Map.lookup arrVar rootMap of
                Just r -> d { peekValRoots = Map.insert valVar { arrRoot: r, defExpr: extractDefaultAssignVal defaultStmts } d.peekValRoots }
                Nothing -> d { tainted = Set.insert valVar d.tainted }
            in foldl goStmt d1 defaultStmts
          _ -> foldl goStmt (foldl goStmt (scanCalls d c) y) n
      other -> scanCalls d other
  in goStmt initD fn.body

parseVarInt64DeclLhs :: String -> Maybe String
parseVarInt64DeclLhs lhs = do
  rest <- String.stripPrefix (Pattern "var ") (String.trim lhs)
  v <- String.stripSuffix (Pattern " int64") (String.trim rest)
  let v' = String.trim v
  if isSimpleIdent v' then Just v' else Nothing

parseVarInt64Copy :: String -> Maybe (Tuple String String)
parseVarInt64Copy text = do
  rest <- String.stripPrefix (Pattern "var ") (String.trim text)
  case String.split (Pattern " int64 = ") rest of
    [ lhs, rhs ] ->
      let l = String.trim lhs
          r = String.trim rhs
      in if isSimpleIdent l && isSimpleIdent r then Just (Tuple l r) else Nothing
    _ -> Nothing

isInt32TypedExpr :: GoExpr -> Boolean
isInt32TypedExpr = go32
  where
  go32 = case _ of
    GoInt n -> isSignedInt32 n
    GoCall (GoVar "int32") [ _ ] -> true
    GoBinOp op a b
      | op == "+" || op == "-" || op == "*" || op == "&" || op == "|" || op == "^" ->
          go32 a && go32 b
    GoPrefixOp op a | op == "-" || op == "^" -> go32 a
    _ -> false

-- Prove which variables, local-lifted params, and function returns are always signed int32,
-- assuming all arrays in `assumedInt32Roots :: Set (Tuple String String)` (fnName, rootVar) hold only int32.
proveModuleInt32
  :: String
  -> Map String FnDeclRec
  -> Map String FnAnalysis
  -> Map String Int32FnData
  -> Set (Tuple String String)
  -> { provenVars :: Map String (Set String), provenRets :: Set String }
proveModuleInt32 modNameStr moduleFns analyses fnDataMap assumedInt32Roots =
  let
    ownerTag = "generated/" <> modNameStr
    fnNames = Set.toUnfoldable (Map.keys moduleFns) :: Array String
    -- Gather all incoming call-site args for every local-lifted function param.
    incomingArgs :: Map (Tuple String Int) (Array (Tuple String GoExpr))
    incomingArgs = foldl
      (\acc (Tuple callerName fdata) ->
        foldl
          (\a c ->
            if isLocalLiftedName c.callee then
              Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) (Tuple callerName c.argExpr))) (Tuple c.callee c.argIdx) a
            else a)
          acc
          fdata.callsTo)
      Map.empty
      (Map.toUnfoldable fnDataMap :: Array (Tuple String Int32FnData))

    exprIsInt32 :: String -> Map String (Set String) -> Set String -> GoExpr -> Boolean
    exprIsInt32 fnName pVars pRets = go
      where
      myVars = fromMaybe Set.empty (Map.lookup fnName pVars)
      int32SliceSet = case Map.lookup fnName moduleFns of
        Just fn -> Set.fromFoldable $ Array.mapMaybe
          (\(Tuple p ty) -> if ty == TypeNativeArray (TypeInterface "int32") then Just p else Nothing)
          fn.params
        Nothing -> Set.empty
      isInt32SliceReadRaw txt =
        case String.stripPrefix (Pattern "int64(") (String.trim txt) >>= String.stripSuffix (Pattern ")") of
          Just inner -> case String.indexOf (Pattern "[") inner of
            Just idx -> Set.member (String.trim (String.take idx inner)) int32SliceSet
            Nothing -> false
          Nothing -> false
      go = case _ of
        GoInt n -> isSignedInt32 n
        GoCall (GoVar "int64") [ inner ] -> isInt32TypedExpr inner
        GoRaw { text } | isInt32SliceReadRaw text -> true
        GoVar v -> Set.member v myVars
        GoCall (GoSelector (GoVar "gopurs_runtime") m) args -> isUncondInt32Runtime m args
        GoCall (GoVar m) [ a, b ] | m == "min" || m == "max" -> go a && go b
        GoBinOp "&" a b ->
          case intLitOf a, intLitOf b of
            Just n, _ | n >= 0 && n <= 2147483647 -> true
            _, Just n | n >= 0 && n <= 2147483647 -> true
            _, _ -> false
        GoBinOp ">>" a b -> case intLitOf b of
          Just n | n >= 0 && n <= 63 -> go a
          _ -> false
        GoCall (GoRef (SymbolReference sym)) _ | sym.owner == ownerTag -> Set.member sym.name pRets
        e | isGuardedMulCall e -> true
        _ -> false

    -- Greatest fixpoint: start optimistic for all eligible local-lifted params,
    -- non-tainted locals, assumed-int32 peeks, and int64 returns, then shrink
    -- until every surviving entry's writes/call-args/returns are proven int32.
    initVars :: Map String (Set String)
    initVars = Map.fromFoldable $ Array.mapMaybe
      (\fnName ->
        case Map.lookup fnName moduleFns, Map.lookup fnName fnDataMap of
          Just fn, Just fdata ->
            let
              paramSet = Set.fromFoldable (map fst fn.params)
              candParams =
                if not (isLocalLiftedName fnName) then Set.empty
                else Set.fromFoldable $ Array.mapMaybe
                  (\(Tuple idx (Tuple p ty)) ->
                    if ty == TypeInt64 && not (Array.null (fromMaybe [] (Map.lookup (Tuple fnName idx) incomingArgs))) then
                      Just p
                    else Nothing)
                  (Array.mapWithIndex Tuple fn.params)
              candPeeks = Set.fromFoldable $ Array.mapMaybe
                (\(Tuple v { arrRoot }) ->
                  if not (Set.member v fdata.tainted) && Set.member (Tuple fnName arrRoot) assumedInt32Roots then Just v
                  else Nothing)
                (Map.toUnfoldable fdata.peekValRoots :: Array (Tuple String { arrRoot :: String, defExpr :: Maybe GoExpr }))
              candLocals = Set.fromFoldable $ Array.mapMaybe
                (\(Tuple v ws) ->
                  if not (Set.member v paramSet) && not (Set.member v fdata.tainted)
                    && not (Map.member v fdata.peekValRoots) && not (Array.null ws) then Just v
                  else Nothing)
                (Map.toUnfoldable fdata.writes :: Array (Tuple String (Array GoExpr)))
            in Just (Tuple fnName (Set.union candParams (Set.union candPeeks candLocals)))
          _, _ -> Nothing)
      fnNames

    initRets :: Set String
    initRets = Set.fromFoldable $ Array.mapMaybe
      (\fnName ->
        case Map.lookup fnName moduleFns, Map.lookup fnName fnDataMap of
          Just fn, Just fdata | fn.result == TypeInt64 && not (Array.null fdata.returns) -> Just fnName
          _, _ -> Nothing)
      fnNames

    step st =
      let
        nextVars = foldl
          (\acc fnName ->
            case Map.lookup fnName moduleFns, Map.lookup fnName fnDataMap of
              Just fn, Just fdata ->
                let
                  curSet = fromMaybe Set.empty (Map.lookup fnName acc)
                  paramIdxMap = Map.fromFoldable (Array.mapWithIndex (\i (Tuple p _) -> Tuple p i) fn.params)
                  kept = Set.filter
                    (\v ->
                      case Map.lookup v paramIdxMap of
                        Just idx ->
                          let
                            inArgs = fromMaybe [] (Map.lookup (Tuple fnName idx) incomingArgs)
                            loopMuts = fromMaybe [] (Map.lookup v fdata.writes)
                          in not (Array.null inArgs)
                               && Array.all (\(Tuple caller e) -> exprIsInt32 caller st.provenVars st.provenRets e) inArgs
                               && Array.all (exprIsInt32 fnName st.provenVars st.provenRets) loopMuts
                        Nothing -> case Map.lookup v fdata.peekValRoots of
                          Just { arrRoot, defExpr } ->
                            let
                              defOk = case defExpr of
                                Just de -> exprIsInt32 fnName st.provenVars st.provenRets de
                                Nothing -> false
                            in Set.member (Tuple fnName arrRoot) assumedInt32Roots
                                 && defOk
                                 && Array.all (exprIsInt32 fnName st.provenVars st.provenRets) (fromMaybe [] (Map.lookup v fdata.writes))
                          Nothing ->
                            let ws = fromMaybe [] (Map.lookup v fdata.writes)
                            in not (Array.null ws) && Array.all (exprIsInt32 fnName st.provenVars st.provenRets) ws)
                    curSet
                in Map.insert fnName kept acc
              _, _ -> acc)
          st.provenVars
          fnNames

        nextRets = Set.filter
          (\fnName ->
            case Map.lookup fnName fnDataMap of
              Just fdata -> Array.all (exprIsInt32 fnName nextVars st.provenRets) fdata.returns
              Nothing -> false)
          st.provenRets

        changed =
          Set.size nextRets /= Set.size st.provenRets
            || Array.any (\fnName -> Set.size (fromMaybe Set.empty (Map.lookup fnName nextVars)) /= Set.size (fromMaybe Set.empty (Map.lookup fnName st.provenVars))) fnNames
      in
        if changed then step { provenVars: nextVars, provenRets: nextRets }
        else { provenVars: nextVars, provenRets: nextRets }

    _ = analyses
  in
    step { provenVars: initVars, provenRets: initRets }

-- Compute proven signed-int32 parameters for all module-private functions
-- (`___gopurs_local*` and `*__gopurs_sl_*`) across a module so `simplifyProvenInt32Muls`
-- can eliminate redundant `guardedMul` checks on loop indices and accumulators.
computeProvenInt32Params :: String -> Array GoDecl -> Map String (Set String)
computeProvenInt32Params modNameStr decls =
  let
    moduleFns = collectModuleFns modNameStr decls
    fnDataMap = map (collectInt32FnData modNameStr moduleFns Map.empty) moduleFns
    proven = proveModuleInt32 modNameStr moduleFns Map.empty fnDataMap Set.empty
  in
    Map.fromFoldable $ Array.mapMaybe
      (\(Tuple fnName fn) ->
        if not (isLocalLiftedName fnName) then Nothing
        else
          let
            pSet = Set.fromFoldable (map fst fn.params)
            ok = Set.intersection pSet (fromMaybe Set.empty (Map.lookup fnName proven.provenVars))
          in if Set.isEmpty ok then Nothing else Just (Tuple fnName ok))
      (Map.toUnfoldable moduleFns :: Array (Tuple String FnDeclRec))

