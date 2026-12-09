module Gopurs.Opt.Linear.LinearList.Analysis
  ( abstractions
  , collectCandidate
  , collectFilters
  , collectListShapes
  , collectTopFolders
  , collectTopFreshProducers
  , collectTopRangeProducers
  , extendLocalFolders
  , extendLocalProducers
  , extendLocalRanges
  , isEmpty
  , isFreshListExpr
  , isHarmlessIntAdd
  , isSimpleInt
  , localGlobal
  , mentionsLevel
  , modulePrefix
  , spine
  , strip
  ) where

import Prelude
import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Either (Either(..))
import Data.Foldable (all, any, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (unwrap)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Codegen.CodegenState (CodegenMetadata)
import Gopurs.Metadata.ConstructorLayout as Layout
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), constructorNames, rawGo, sanitizeName)
import Gopurs.Ast.GoTypes (exprTypeToGoType)
import Gopurs.Ast.Printer (printGoExpr)
import Gopurs.Ast.WorkerNames as WorkerNames
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendOperator(..), BackendOperator1(..), BackendOperator2(..), BackendOperatorNum(..), BackendOperatorOrd(..), BackendSyntax(..), Level, Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn
import Gopurs.Opt.Linear.LinearList.Types (FoldLoop, FreshProducer, LinearCandidate, ListShape, LocalRef, RangeLoop, TailStep(..), TopFolder, TopRangeProducer)

modulePrefix :: ModuleName -> String
modulePrefix = String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap
strip :: NeutralExpr -> BackendSyntax NeutralExpr
strip (NeutralExpr syn) = case syn of
  Typed _ inner -> strip inner
  Syn.TypeApp inner _ -> strip inner
  _ -> syn
annotation :: NeutralExpr -> Maybe ExprType
annotation (NeutralExpr syn) = case syn of
  Typed ty _ -> Just ty
  Syn.TypeApp inner _ -> annotation inner
  _ -> Nothing
arrow :: ExprType -> { args :: Array ExprType, result :: ExprType }
arrow (ForAll _ ty) = arrow ty
arrow (Func args result) = let next = arrow result in { args: args <> next.args, result: next.result }
arrow ty = { args: [], result: ty }
abstractions :: NeutralExpr -> { args :: Array LocalRef, body :: NeutralExpr }
abstractions expr = case strip expr of
  Abs args body -> let next = abstractions body in { args: NEA.toArray args <> next.args, body: next.body }
  UncurriedAbs args body | not (Array.null args) ->
    let next = abstractions body in { args: args <> next.args, body: next.body }
  _ -> { args: [], body: expr }
spine :: NeutralExpr -> { head :: NeutralExpr, args :: Array NeutralExpr }
spine expr = case strip expr of
  App fn args -> let prior = spine fn in prior { args = prior.args <> NEA.toArray args }
  UncurriedApp fn args -> let prior = spine fn in prior { args = prior.args <> args }
  _ -> { head: expr, args: [] }
qualify :: ModuleName -> Qualified Ident -> Qualified Ident
qualify current (Qualified mbMod ident) = Qualified (Just (fromMaybe current mbMod)) ident
sameLocal :: LocalRef -> NeutralExpr -> Boolean
sameLocal (Tuple _ lvl) expr = case strip expr of
  Local _ found -> found == lvl
  _ -> false
localGlobal :: ModuleName -> NeutralExpr -> Maybe Ident
localGlobal current expr = case strip expr of
  Var (Qualified mbMod name) | mbMod == Nothing || mbMod == Just current -> Just name
  _ -> Nothing
-- Collect all singly-linked Int list ADTs (both module-local declarations and
-- imported pointer ADTs such as Data.List.Types.List) whose native Go layout is
-- a verified 2-field pointer struct { Rc, V0 int64, V1 *Self }.
collectListShapes :: CodegenMetadata -> BackendModule -> Array ListShape
collectListShapes metadata mod = localShapes <> importedShapes
  where
  unit = modulePrefix mod.name
  localShapes = Array.mapMaybe makeLocal mod.dataDecls
  localFullNames = Set.fromFoldable $ map (\decl -> unwrap mod.name <> "." <> decl.name) mod.dataDecls
  importedShapes = Array.mapMaybe makeImported (Map.toUnfoldable metadata.pointerAdtPaths)

  makeLocal decl = do
    let fullName = unwrap mod.name <> "." <> decl.name
        typeArgs = Array.replicate (Array.length decl.vars) Int
        ty = ADT fullName (String.split (Pattern ".") fullName) typeArgs
        variables = Map.fromFoldable (Array.zip decl.vars typeArgs)
        substitute = case _ of
          TypeVar name -> fromMaybe (TypeVar name) (Map.lookup name variables)
          ADT name path args -> ADT name path (map substitute args)
          other -> other
    Tuple emptyCtor consCtor <- case decl.constructors of
      [ a, b ] | Array.null a.fields -> Just (Tuple a b)
      [ a, b ] | Array.null b.fields -> Just (Tuple b a)
      _ -> Nothing
    guard (map substitute consCtor.fields == [ Int, ty ])
    let consNames = constructorNames unit consCtor.name
        emptyNames = constructorNames unit emptyCtor.name
    path <- Map.lookup fullName metadata.pointerAdtPaths
    guard (path.ctorName == consCtor.name && path.arity == Array.length decl.vars)
    leaf <- Map.lookup emptyNames.baseStructName metadata.pointerAdtLeaves
    guard (leaf.nodeBaseStruct == consNames.baseStructName && leaf.nodeCtor == consCtor.name)
    pointer <- case exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors unit ty of
      TypeStructPointer p -> Just p
      _ -> Nothing
    let goType = TypeStructPointer pointer
        layout = Layout.layout metadata unit consCtor.name (Just goType)
    fields <- layout.constructorFields
    guard (Array.length fields.vars == Array.length pointer.typeArgs && Array.length fields.fields == 2)
    guard (Layout.fieldType metadata unit fields pointer.typeArgs 0 == TypeInt64)
    guard (Layout.fieldType metadata unit fields pointer.typeArgs 1 == goType)
    pure
      { ty
      , pointer
      , goType
      , empty: Qualified (Just mod.name) (Ident emptyCtor.name)
      , cons: Qualified (Just mod.name) (Ident consCtor.name)
      }

  makeImported (Tuple fullName path) = do
    guard (not (Set.member fullName localFullNames))
    let parts = String.split (Pattern ".") fullName
    { init: ownerParts } <- Array.unsnoc parts
    guard (not (Array.null ownerParts))
    let ownerModStr = String.joinWith "." ownerParts
        ownerMod = ModuleName ownerModStr
        ownerUnit = modulePrefix ownerMod
        typeArgs = Array.replicate path.arity Int
        ty = ADT fullName parts typeArgs
    consInfo <- Map.lookup (ownerUnit <> "." <> path.ctorName) metadata.ctorTypes
    guard (Array.length consInfo.vars == path.arity)
    let variables = Map.fromFoldable (Array.zip consInfo.vars typeArgs)
        substitute = case _ of
          TypeVar name -> fromMaybe (TypeVar name) (Map.lookup name variables)
          ADT name p args -> ADT name p (map substitute args)
          other -> other
    guard (map substitute consInfo.fields == [ Int, ty ])
    let consNames = constructorNames ownerUnit path.ctorName
        leafPrefix = "Data_" <> ownerUnit <> "_"
    emptyCtorName <- Array.findMap (\(Tuple leafBase leaf) ->
      if leaf.nodeBaseStruct == consNames.baseStructName && leaf.nodeCtor == path.ctorName then
        String.stripPrefix (Pattern leafPrefix) leafBase
      else Nothing) (Map.toUnfoldable metadata.pointerAdtLeaves)
    emptyInfo <- Map.lookup (ownerUnit <> "." <> emptyCtorName) metadata.ctorTypes
    guard (Array.null emptyInfo.fields)
    pointer <- case exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors unit ty of
      TypeStructPointer p -> Just p
      _ -> Nothing
    let goType = TypeStructPointer pointer
        layout = Layout.layout metadata ownerUnit path.ctorName (Just goType)
    fields <- layout.constructorFields
    guard (Array.length fields.vars == Array.length pointer.typeArgs && Array.length fields.fields == 2)
    guard (Layout.fieldType metadata unit fields pointer.typeArgs 0 == TypeInt64)
    guard (Layout.fieldType metadata unit fields pointer.typeArgs 1 == goType)
    pure
      { ty
      , pointer
      , goType
      , empty: Qualified (Just ownerMod) (Ident emptyCtorName)
      , cons: Qualified (Just ownerMod) (Ident path.ctorName)
      }
isEmpty :: ModuleName -> ListShape -> NeutralExpr -> Boolean
isEmpty current shape expr = case strip expr of
  CtorSaturated ctor _ _ _ fields -> qualify current ctor == shape.empty && Array.null fields
  Var ctor -> qualify current ctor == shape.empty
  _ -> false
consFields :: ModuleName -> ListShape -> NeutralExpr -> Maybe (Tuple NeutralExpr NeutralExpr)
consFields current shape expr = case strip expr of
  CtorSaturated ctor _ _ _ [ Tuple _ h, Tuple _ t ] | qualify current ctor == shape.cons -> Just (Tuple h t)
  _ -> Nothing
isField :: ModuleName -> ListShape -> LocalRef -> Int -> NeutralExpr -> Boolean
isField current shape ref index expr = case strip expr of
  Accessor base (GetCtorField ctor _ _ _ _ found) ->
    qualify current ctor == shape.cons && found == index && sameLocal ref base
  _ -> false
isTag :: ModuleName -> Qualified Ident -> LocalRef -> NeutralExpr -> Boolean
isTag current expected ref expr = case strip expr of
  PrimOp (Op1 (OpIsTag ctor) target) -> qualify current ctor == expected && sameLocal ref target
  _ -> false
listCases :: ModuleName -> ListShape -> LocalRef -> NeutralExpr -> Maybe { empty :: NeutralExpr, cons :: NeutralExpr }
listCases current shape ref expr = case strip expr of
  Branch choices failure -> case NEA.toArray choices, strip failure of
    [ Pair emptyTest emptyBody, Pair consTest consBody ], Fail _
      | isTag current shape.empty ref emptyTest && isTag current shape.cons ref consTest ->
        Just { empty: emptyBody, cons: consBody }
    [ Pair consTest consBody, Pair emptyTest emptyBody ], Fail _
      | isTag current shape.empty ref emptyTest && isTag current shape.cons ref consTest ->
        Just { empty: emptyBody, cons: consBody }
    _, _ -> Nothing
  _ -> Nothing
-- Recognize module-local list filter functions (either tail-recursive
-- filter/prepend/reverse matching ListFilter.purs, or direct-recursive filter).
collectFilters :: ModuleName -> Array ListShape -> Array (Tuple Ident NeutralExpr) -> Map.Map Ident ListShape
collectFilters current shapes bindings =
  Map.fromFoldable $ Array.mapMaybe (\(Tuple name expr) -> map (Tuple name) (recognizeFilter current shapes name expr)) bindings
recognizeFilter :: ModuleName -> Array ListShape -> Ident -> NeutralExpr -> Maybe ListShape
recognizeFilter current shapes name expr = do
  sig <- arrow <$> annotation expr
  listTy <- case sig.args, sig.result of
    [ Func [ Int ] Boolean, ty ], ret | ty == ret -> Just ty
    _, _ -> Nothing
  shape <- Array.find (\s -> s.ty == listTy) shapes
  let lambda = abstractions expr
  Tuple predicate source <- case lambda.args of
    [ p, s ] -> Just (Tuple p s)
    _ -> Nothing
  if matchReverseFilter current shape predicate source lambda.body
    || matchDirectFilter current shape name predicate source lambda.body then
    Just shape
  else
    Nothing
type LocalLoop =
  { level :: Level
  , name :: Ident
  , input :: LocalRef
  , acc :: LocalRef
  , body :: NeutralExpr
  , initial :: Array NeutralExpr
  }
matchLocalLoop :: ListShape -> NeutralExpr -> Maybe LocalLoop
matchLocalLoop shape expr = case strip expr of
  LetRec level bindings body -> do
    let entry = spine body
    loopName <- case strip entry.head of
      Local (Just n) l | l == level -> Just n
      _ -> Nothing
    selected <- snd <$> Array.find (\(Tuple n _) -> n == loopName) (NEA.toArray bindings)
    guard (all (not <<< Array.null <<< _.args <<< abstractions <<< snd) bindings)
    sig <- arrow <$> annotation selected
    guard (sig.args == [ shape.ty, shape.ty ] && sig.result == shape.ty)
    let lambda = abstractions selected
    Tuple input acc <- case lambda.args of
      [ a, b ] -> Just (Tuple a b)
      _ -> Nothing
    guard (snd input /= snd acc && snd input /= level && snd acc /= level)
    pure { level, name: loopName, input, acc, body: lambda.body, initial: entry.args }
  _ -> Nothing
matchHoistedLoop :: ListShape -> Level -> NEA.NonEmptyArray (Tuple Ident NeutralExpr) -> Maybe LocalLoop
matchHoistedLoop shape level bindings = do
  Tuple loopName selected <- case NEA.toArray bindings of
    [ single ] -> Just single
    _ -> Nothing
  guard (not (Array.null (abstractions selected).args))
  sig <- arrow <$> annotation selected
  guard (sig.args == [ shape.ty, shape.ty ] && sig.result == shape.ty)
  let lambda = abstractions selected
  Tuple input acc <- case lambda.args of
    [ a, b ] -> Just (Tuple a b)
    _ -> Nothing
  guard (snd input /= snd acc && snd input /= level && snd acc /= level)
  pure { level, name: loopName, input, acc, body: lambda.body, initial: [] }
mentionsBareLocal :: ModuleName -> ListShape -> LocalRef -> NeutralExpr -> Boolean
mentionsBareLocal current shape ref expr
  | isField current shape ref 0 expr = false
  | otherwise = case expr of
      NeutralExpr (Local _ l) -> l == snd ref
      NeutralExpr syn -> any (mentionsBareLocal current shape ref) syn
replaceHeadAccess :: ModuleName -> ListShape -> LocalRef -> NeutralExpr -> NeutralExpr
replaceHeadAccess current shape ref expr@(NeutralExpr syn)
  | isField current shape ref 0 expr = NeutralExpr (Local (fst ref) (snd ref))
  | otherwise = NeutralExpr (map (replaceHeadAccess current shape ref) syn)
matchLoopSelfCall :: LocalLoop -> NeutralExpr -> Maybe (Tuple NeutralExpr NeutralExpr)
matchLoopSelfCall loop expr = do
  let call = spine expr
  guard case strip call.head of
    Local _ l -> l == loop.level
    _ -> false
  case call.args of
    [ a, b ] -> Just (Tuple a b)
    _ -> Nothing
matchReverseLoop :: ModuleName -> ListShape -> LocalRef -> NeutralExpr -> Boolean
matchReverseLoop current shape source expr = case check of
  Just _ -> true
  Nothing -> false
  where
  check = do
    loop <- matchLocalLoop shape expr
    Tuple initSrc initAcc <- case loop.initial of
      [ a, b ] -> Just (Tuple a b)
      _ -> Nothing
    guard (sameLocal source initSrc && isEmpty current shape initAcc)
    cases <- listCases current shape loop.input loop.body
    guard (sameLocal loop.acc cases.empty)
    Tuple nextTail nextAcc <- matchLoopSelfCall loop cases.cons
    Tuple head tail <- consFields current shape nextAcc
    guard (isField current shape loop.input 1 nextTail
      && isField current shape loop.input 0 head
      && sameLocal loop.acc tail)
matchReverseFilter :: ModuleName -> ListShape -> LocalRef -> LocalRef -> NeutralExpr -> Boolean
matchReverseFilter current shape predicate source body = case check of
  Just _ -> true
  Nothing -> false
  where
  check = do
    loop <- matchLocalLoop shape body
    Tuple initSrc initAcc <- case loop.initial of
      [ a, b ] -> Just (Tuple a b)
      _ -> Nothing
    guard (sameLocal source initSrc && isEmpty current shape initAcc)
    cases <- listCases current shape loop.input loop.body
    guard (matchReverseLoop current shape loop.acc cases.empty)
    { cond, yes, no } <- case strip cases.cons of
      Branch choices no -> case NEA.toArray choices of
        [ Pair cond yes ] -> Just { cond, yes, no }
        _ -> Nothing
      _ -> Nothing
    let call = spine cond
    arg <- case call.args of
      [ a ] -> Just a
      _ -> Nothing
    guard (sameLocal predicate call.head && isField current shape loop.input 0 arg)
    Tuple yesTail yesAcc <- matchLoopSelfCall loop yes
    Tuple noTail noAcc <- matchLoopSelfCall loop no
    Tuple head tail <- consFields current shape yesAcc
    guard (isField current shape loop.input 1 yesTail && isField current shape loop.input 1 noTail)
    guard (isField current shape loop.input 0 head && sameLocal loop.acc tail && sameLocal loop.acc noAcc)
matchDirectFilter :: ModuleName -> ListShape -> Ident -> LocalRef -> LocalRef -> NeutralExpr -> Boolean
matchDirectFilter current shape name predicate source body = case check of
  Just _ -> true
  Nothing -> false
  where
  check = do
    cases <- listCases current shape source body
    guard (isEmpty current shape cases.empty)
    { cond, yes, no } <- case strip cases.cons of
      Branch choices no -> case NEA.toArray choices of
        [ Pair cond yes ] -> Just { cond, yes, no }
        _ -> Nothing
      _ -> Nothing
    let call = spine cond
    arg <- case call.args of
      [ a ] -> Just a
      _ -> Nothing
    guard (sameLocal predicate call.head && isField current shape source 0 arg)
    Tuple head tailCall <- consFields current shape yes
    guard (isField current shape source 0 head)
    let isSelfTail e = case spine e of
          { head: h, args: [ pArg, tArg ] } ->
            localGlobal current h == Just name && sameLocal predicate pArg && isField current shape source 1 tArg
          _ -> false
    guard (isSelfTail tailCall && isSelfTail no)
-- Recognize a self-recursive linear TRMC list transformer.
collectCandidate
  :: ModuleName
  -> Array ListShape
  -> Map.Map Ident ListShape
  -> { names :: WorkerNames.Names, items :: Array LinearCandidate }
  -> { recursive :: Boolean, bindings :: Array (Tuple Ident NeutralExpr) }
  -> { names :: WorkerNames.Names, items :: Array LinearCandidate }
collectCandidate current shapes filters acc group = case group.bindings of
  [ Tuple name expr ] | group.recursive -> case recognizeCandidate current shapes filters name expr of
    Just found ->
      let
        worker = WorkerNames.fresh "__gopurs_linear_" name acc.names
        native = "Call_" <> modulePrefix current <> "_" <> sanitizeName (unwrap worker)
        candidate = found { worker = worker, native = native }
      in
        { names: WorkerNames.reserve worker acc.names
        , items: Array.snoc acc.items candidate
        }
    Nothing -> acc
  _ -> acc
type ScalarVal = { expr :: GoExpr, goType :: GoType }
type ScalarEnv = Map.Map Level ScalarVal
recognizeCandidate
  :: ModuleName
  -> Array ListShape
  -> Map.Map Ident ListShape
  -> Ident
  -> NeutralExpr
  -> Maybe LinearCandidate
recognizeCandidate current shapes filters name expr = do
  sig <- arrow <$> annotation expr
  listTy <- case sig.args, sig.result of
    [ ty ], ret | ty == ret -> Just ty
    _, _ -> Nothing
  shape <- Array.find (\s -> s.ty == listTy) shapes
  let lambda = abstractions expr
  input <- case lambda.args of
    [ a ] -> Just a
    _ -> Nothing
  cases <- listCases current shape input lambda.body
  guard (isEmpty current shape cases.empty)
  -- Peel any leading scalar Let bindings (e.g. `p = cur.V0`) inside the Cons branch.
  peeled <- peelScalarLets current shape input Map.empty [] cases.cons
  let
    Tuple mbHoistedLoop bodyAfterLoop = case strip peeled.body of
      LetRec level bindings inner -> case matchHoistedLoop shape level bindings of
        Just loop -> Tuple (Just loop) inner
        Nothing -> Tuple Nothing peeled.body
      _ -> Tuple Nothing peeled.body
  case consFields current shape bodyAfterLoop of
    Just (Tuple headRaw tailCallRaw) -> do
      headVal <- compileScalar current shape input "__curVal" Nothing peeled.env headRaw
      guard (headVal.goType == TypeInt64)
      let headIsOriginal = isField current shape input 0 headRaw || case strip headRaw of
            Local _ lvl -> Map.lookup lvl peeled.origHeadLocals == Just true
            _ -> false
          tailCall = spine tailCallRaw
      guard (localGlobal current tailCall.head == Just name)
      nextArg <- case tailCall.args of
        [ a ] -> Just a
        _ -> Nothing
      Tuple tailStep { predExpr, predExpr32, hoistedDivisors, isHeadDivExcl } <-
        if isField current shape input 1 nextArg then
          Just (Tuple TailDirect { predExpr: Nothing, predExpr32: Nothing, hoistedDivisors: [], isHeadDivExcl: false })
        else
          let
            fromKnownFilter = do
              let fCall = spine nextArg
                  isKnownFilter = case localGlobal current fCall.head of
                    Just filterName -> case Map.lookup filterName filters of
                      Just filterShape -> filterShape.ty == shape.ty
                      Nothing -> false
                    Nothing -> case strip fCall.head of
                      Var (Qualified (Just (ModuleName "Data.List")) (Ident "filter")) ->
                        shape.ty == ADT "Data.List.Types.List" [ "Data", "List", "Types", "List" ] [ Int ]
                      _ -> false
              guard isKnownFilter
              Tuple predLambda tailArg <- case fCall.args of
                [ p, t ] -> Just (Tuple p t)
                _ -> Nothing
              guard (isField current shape input 1 tailArg)
              let pLam = abstractions predLambda
              predParam <- case pLam.args of
                [ x ] -> Just x
                _ -> Nothing
              pure (Tuple predParam pLam.body)
            fromInlineFilter = do
              Tuple loop initialArgs <- case mbHoistedLoop of
                Just hoisted -> do
                  Tuple a b <- matchLoopSelfCall hoisted nextArg
                  pure (Tuple hoisted [ a, b ])
                Nothing -> do
                  localLoop <- matchLocalLoop shape nextArg
                  pure (Tuple localLoop localLoop.initial)
              Tuple tailArg initAcc <- case initialArgs of
                [ a, b ] -> Just (Tuple a b)
                _ -> Nothing
              guard (isField current shape input 1 tailArg && isEmpty current shape initAcc)
              lcases <- listCases current shape loop.input loop.body
              guard (matchReverseLoop current shape loop.acc lcases.empty)
              { cond, yes, no } <- case strip lcases.cons of
                Branch choices no -> case NEA.toArray choices of
                  [ Pair cond yes ] -> Just { cond, yes, no }
                  _ -> Nothing
                _ -> Nothing
              let
                isKeep e = case matchLoopSelfCall loop e of
                  Just (Tuple nextTail nextAcc) -> case consFields current shape nextAcc of
                    Just (Tuple hd tl) ->
                      isField current shape loop.input 1 nextTail
                        && isField current shape loop.input 0 hd
                        && sameLocal loop.acc tl
                    Nothing -> false
                  Nothing -> false
                isDrop e = case matchLoopSelfCall loop e of
                  Just (Tuple nextTail nextAcc) ->
                    isField current shape loop.input 1 nextTail && sameLocal loop.acc nextAcc
                  Nothing -> false
              rawCond <-
                if isKeep yes && isDrop no then Just cond
                else if isDrop yes && isKeep no then Just (NeutralExpr (PrimOp (Op1 OpBooleanNot cond)))
                else Nothing
              guard (not (mentionsBareLocal current shape loop.input rawCond))
              let predBody = replaceHeadAccess current shape loop.input rawCond
              pure (Tuple loop.input predBody)
          in do
            Tuple predParam predBody <- case fromKnownFilter of
              Just found -> Just found
              Nothing -> fromInlineFilter
            guard (snd predParam /= snd input && not (Map.member (snd predParam) peeled.env))
            let predEnv = Map.insert (snd predParam) { expr: GoVar "__x", goType: TypeInt64 } peeled.env
            predVal <- compileScalar current shape input "__curVal" Nothing predEnv predBody
            guard (predVal.goType == TypeBool)
            let pred32Res = compileScalar32 current shape input (snd predParam) peeled.env predEnv predBody
                divExcl = isHeadDivisibilityExclusion current shape input peeled.origHeadLocals (snd predParam) predBody
            pure (Tuple (TailFiltered { predParam, predBody })
              { predExpr: Just predVal.expr
              , predExpr32: map _.expr pred32Res
              , hoistedDivisors: fromMaybe [] (map _.divisors pred32Res)
              , isHeadDivExcl: divExcl
              })
      pure
        { original: name
        , worker: name
        , native: ""
        , shape
        , input
        , lets: peeled.lets
        , headExpr: headVal.expr
        , headIsOriginal
        , tailStep
        , predExpr
        , predExpr32
        , hoistedDivisors
        , isHeadDivExcl
        }
    Nothing ->
      -- Standalone direct-recursive filter / filterMap:
      -- `f (Cons h t) = if cond h then Cons (headExpr h) (f t) else f t`
      case strip peeled.body of
        Branch choices fallback -> do
          Pair cond yes <- case NEA.toArray choices of
            [ branch ] -> Just branch
            _ -> Nothing
          condVal <- compileScalar current shape input "__curVal" Nothing peeled.env cond
          guard (condVal.goType == TypeBool)
          let isSelfTail e = case spine e of
                { head: h, args: [ a ] } -> localGlobal current h == Just name && isField current shape input 1 a
                _ -> false
              matchBranch keepBranch dropBranch keepCond = do
                Tuple headRaw tailCallRaw <- consFields current shape keepBranch
                guard (isSelfTail tailCallRaw && isSelfTail dropBranch)
                headVal <- compileScalar current shape input "__curVal" Nothing peeled.env headRaw
                guard (headVal.goType == TypeInt64)
                let headIsOriginal = isField current shape input 0 headRaw || case strip headRaw of
                      Local _ lvl -> Map.lookup lvl peeled.origHeadLocals == Just true
                      _ -> false
                pure
                  { original: name
                  , worker: name
                  , native: ""
                  , shape
                  , input
                  , lets: peeled.lets
                  , headExpr: headVal.expr
                  , headIsOriginal
                  , tailStep: TailFilterSelf keepCond
                  , predExpr: Nothing
                  , predExpr32: Nothing
                  , hoistedDivisors: []
                  , isHeadDivExcl: false
                  }
          case matchBranch yes fallback condVal.expr of
            Just found -> Just found
            Nothing -> matchBranch fallback yes (GoPrefixOp "!" condVal.expr)
        _ -> Nothing
-- Structural recognition of pure head-divisibility exclusion predicates:
-- `not (x `mod` h == 0)` / `x `mod` h /= 0` (including Branch-desugared `not`)
-- where `x` is the filter parameter and `h` is the current element head.
isHeadDivisibilityExclusion
  :: ModuleName
  -> ListShape
  -> LocalRef
  -> Map.Map Level Boolean
  -> Level
  -> NeutralExpr
  -> Boolean
isHeadDivisibilityExclusion current shape input origHeads paramLvl = go
  where
  isHead e = isField current shape input 0 e || case strip e of
    Local _ lvl -> Map.lookup lvl origHeads == Just true
    _ -> false
  isParam e = case strip e of
    Local _ lvl -> lvl == paramLvl
    _ -> false
  isModParamHead e = case strip e of
    PrimOp (Op2 (OpIntNum OpMod) l r) -> isParam l && isHead r
    _ -> false
  isModZero e = case strip e of
    PrimOp (Op2 (OpIntOrd OpEq) a b) ->
      (isModParamHead a && case strip b of
        Lit (LitInt 0) -> true
        _ -> false)
      || (isModParamHead b && case strip a of
        Lit (LitInt 0) -> true
        _ -> false)
    _ -> false
  isModNonZero e = case strip e of
    PrimOp (Op2 (OpIntOrd OpNotEq) a b) ->
      (isModParamHead a && case strip b of
        Lit (LitInt 0) -> true
        _ -> false)
      || (isModParamHead b && case strip a of
        Lit (LitInt 0) -> true
        _ -> false)
    _ -> false
  go e = case strip e of
    PrimOp (Op1 OpBooleanNot child) -> isModZero child
    Branch choices fallback -> case NEA.toArray choices of
      [ Pair cond yes ] -> case strip yes, strip fallback of
        Lit (LitBoolean false), Lit (LitBoolean true) -> isModZero cond
        Lit (LitBoolean true), Lit (LitBoolean false) -> isModNonZero cond
        _, _ -> false
      _ -> false
    _ -> isModNonZero e
peelScalarLets
  :: ModuleName
  -> ListShape
  -> LocalRef
  -> ScalarEnv
  -> Array { ref :: LocalRef, rhs :: GoExpr, goType :: GoType }
  -> NeutralExpr
  -> Maybe
       { env :: ScalarEnv
       , origHeadLocals :: Map.Map Level Boolean
       , lets :: Array { ref :: LocalRef, rhs :: GoExpr, goType :: GoType }
       , body :: NeutralExpr
       }
peelScalarLets current shape input env lets expr = go env Map.empty lets expr
  where
  go curEnv origHeads curLets currentExpr = case strip currentExpr of
    Let mbIdent lvl rhs next -> do
      compiled <- compileScalar current shape input "__curVal" Nothing curEnv rhs
      let varName = "__s" <> show (Array.length curLets)
          isOrig = isField current shape input 0 rhs || case strip rhs of
            Local _ l -> Map.lookup l origHeads == Just true
            _ -> false
          nextEnv = Map.insert lvl { expr: GoVar varName, goType: compiled.goType } curEnv
          nextOrig = if isOrig then Map.insert lvl true origHeads else origHeads
          nextLets = Array.snoc curLets { ref: Tuple mbIdent lvl, rhs: compiled.expr, goType: compiled.goType }
      go nextEnv nextOrig nextLets next
    _ -> Just { env: curEnv, origHeadLocals: origHeads, lets: curLets, body: currentExpr }
type HoistedDivisor = { varName :: String, divisorExpr :: GoExpr }
compileScalar32
  :: ModuleName
  -> ListShape
  -> LocalRef
  -> Level
  -> ScalarEnv
  -> ScalarEnv
  -> NeutralExpr
  -> Maybe { expr :: GoExpr, divisors :: Array HoistedDivisor }
compileScalar32 current shape input predParamLvl outerEnv predEnv expr = do
  val <- compileScalar current shape input "__curVal" (Just { predParamLvl, outerEnv }) predEnv expr
  guard (val.goType == TypeBool)
  pure { expr: val.expr, divisors: val.divisors }
type ScalarValOut = { expr :: GoExpr, goType :: GoType, divisors :: Array HoistedDivisor }
type Mode32 = { predParamLvl :: Level, outerEnv :: ScalarEnv }
-- Compile pure total Int/Boolean scalar expressions. Any call, effect,
-- closure, or reference to the input list spine itself is rejected.
-- When mode32 is Just, input elements are proven to fit signed int32, so
-- loop-invariant modulo-zero checks hoist a Lemire Divisor32 reciprocal.
compileScalar :: ModuleName -> ListShape -> LocalRef -> String -> Maybe Mode32 -> ScalarEnv -> NeutralExpr -> Maybe ScalarValOut
compileScalar current shape input headVar mode32 env expr = case strip expr of
  Lit (LitInt n) -> Just { expr: GoCall (GoVar "int64") [ GoInt n ], goType: TypeInt64, divisors: [] }
  Lit (LitBoolean b) -> Just { expr: rawGo (if b then "true" else "false"), goType: TypeBool, divisors: [] }
  Local _ lvl -> map (\v -> { expr: v.expr, goType: v.goType, divisors: [] }) (Map.lookup lvl env)
  Accessor base (GetCtorField ctor _ _ _ _ 0)
    | qualify current ctor == shape.cons && sameLocal input base ->
      Just { expr: GoVar headVar, goType: TypeInt64, divisors: [] }
  PrimOp (Op1 OpBooleanNot child) -> do
    c <- compileScalar current shape input headVar mode32 env child
    guard (c.goType == TypeBool)
    pure { expr: GoPrefixOp "!" c.expr, goType: TypeBool, divisors: c.divisors }
  PrimOp (Op1 OpIntNegate child) -> do
    c <- compileScalar current shape input headVar mode32 env child
    guard (c.goType == TypeInt64)
    pure { expr: GoCall (GoVar "int64") [ GoPrefixOp "-" (GoCall (GoVar "int32") [ c.expr ]) ], goType: TypeInt64, divisors: c.divisors }
  PrimOp (Op1 OpIntBitNot child) -> do
    c <- compileScalar current shape input headVar mode32 env child
    guard (c.goType == TypeInt64)
    pure { expr: GoCall (GoVar "int64") [ GoPrefixOp "^" (GoCall (GoVar "int32") [ c.expr ]) ], goType: TypeInt64, divisors: c.divisors }
  PrimOp (Op2 op left right) -> compileBinOp current shape input headVar mode32 env op left right
  Branch branches fallback -> case NEA.toArray branches of
    [ Pair cond yes ] -> do
      c <- compileScalar current shape input headVar mode32 env cond
      guard (c.goType == TypeBool)
      case strip yes, strip fallback of
        Lit (LitBoolean false), Lit (LitBoolean true) ->
          Just { expr: GoPrefixOp "!" c.expr, goType: TypeBool, divisors: c.divisors }
        Lit (LitBoolean true), Lit (LitBoolean false) ->
          Just c
        _, _ -> Nothing
    _ -> Nothing
  _ -> Nothing
compileBinOp :: ModuleName -> ListShape -> LocalRef -> String -> Maybe Mode32 -> ScalarEnv -> BackendOperator2 -> NeutralExpr -> NeutralExpr -> Maybe ScalarValOut
compileBinOp current shape input headVar mode32 env op left right =
  case op of
    OpIntOrd OpEq -> case modZeroCheck left right of
      Just val -> Just val
      Nothing -> binOrd "==" left right
    OpIntOrd OpNotEq -> case modZeroCheck left right of
      Just val -> Just (val { expr = GoPrefixOp "!" val.expr })
      Nothing -> binOrd "!=" left right
    OpIntOrd OpLt -> binOrd "<" left right
    OpIntOrd OpLte -> binOrd "<=" left right
    OpIntOrd OpGt -> binOrd ">" left right
    OpIntOrd OpGte -> binOrd ">=" left right
    OpIntNum OpAdd -> binRuntime "IntAdd" left right
    OpIntNum OpSubtract -> binRuntime "IntSub" left right
    OpIntNum OpMultiply -> binRuntime "IntMul" left right
    OpIntNum OpDivide -> binRuntime "IntDiv" left right
    OpIntNum OpMod -> binRuntime "IntMod" left right
    OpBooleanAnd -> binBool "&&" left right
    OpBooleanOr -> binBool "||" left right
    OpBooleanOrd OpEq -> binBool "==" left right
    OpBooleanOrd OpNotEq -> binBool "!=" left right
    _ -> Nothing
  where
  binOrd sym a b = do
    la <- compileScalar current shape input headVar mode32 env a
    rb <- compileScalar current shape input headVar mode32 env b
    guard (la.goType == TypeInt64 && rb.goType == TypeInt64)
    pure { expr: GoBinOp sym la.expr rb.expr, goType: TypeBool, divisors: la.divisors <> rb.divisors }
  binBool sym a b = do
    la <- compileScalar current shape input headVar mode32 env a
    rb <- compileScalar current shape input headVar mode32 env b
    guard (la.goType == TypeBool && rb.goType == TypeBool)
    pure { expr: GoBinOp sym la.expr rb.expr, goType: TypeBool, divisors: la.divisors <> rb.divisors }
  binRuntime fn a b = do
    la <- compileScalar current shape input headVar mode32 env a
    rb <- compileScalar current shape input headVar mode32 env b
    guard (la.goType == TypeInt64 && rb.goType == TypeInt64)
    pure { expr: GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ la.expr, rb.expr ], goType: TypeInt64, divisors: la.divisors <> rb.divisors }
  modZeroCheck a b = case strip a, strip b of
    PrimOp (Op2 (OpIntNum OpMod) x y), Lit (LitInt 0) -> compileModZero x y
    Lit (LitInt 0), PrimOp (Op2 (OpIntNum OpMod) x y) -> compileModZero x y
    _, _ -> Nothing
  compileModZero x y = do
    lx <- compileScalar current shape input headVar mode32 env x
    ry <- compileScalar current shape input headVar mode32 env y
    guard (lx.goType == TypeInt64 && ry.goType == TypeInt64)
    case mode32 of
      Just m | not (mentionsLevel m.predParamLvl y) ->
        let
          divName = "__div0"
          -- Only hoist when no earlier divisor was already named __div0;
          -- otherwise fall back to direct int32 modulo.
        in if Array.null lx.divisors && Array.null ry.divisors then
          pure
            { expr: GoCall (GoSelector (GoVar divName) "Divides") [ GoCall (GoVar "int32") [ lx.expr ] ]
            , goType: TypeBool
            , divisors: [ { varName: divName, divisorExpr: ry.expr } ]
            }
        else
          pure
            { expr: GoBinOp "||"
                (GoBinOp "==" (GoCall (GoVar "int32") [ ry.expr ]) (GoCall (GoVar "int32") [ GoInt 0 ]))
                (GoBinOp "==" (GoBinOp "%" (GoCall (GoVar "int32") [ lx.expr ]) (GoCall (GoVar "int32") [ ry.expr ])) (GoCall (GoVar "int32") [ GoInt 0 ]))
            , goType: TypeBool
            , divisors: lx.divisors <> ry.divisors
            }
      Just _ ->
        pure
          { expr: GoBinOp "||"
              (GoBinOp "==" (GoCall (GoVar "int32") [ ry.expr ]) (GoCall (GoVar "int32") [ GoInt 0 ]))
              (GoBinOp "==" (GoBinOp "%" (GoCall (GoVar "int32") [ lx.expr ]) (GoCall (GoVar "int32") [ ry.expr ])) (GoCall (GoVar "int32") [ GoInt 0 ]))
          , goType: TypeBool
          , divisors: lx.divisors <> ry.divisors
          }
      Nothing ->
        pure
          { expr: GoCall (GoSelector (GoVar "gopurs_runtime") "IntModZero") [ lx.expr, ry.expr ]
          , goType: TypeBool
          , divisors: []
          }
isSimpleInt :: NeutralExpr -> Boolean
isSimpleInt expr = case strip expr of
  Lit (LitInt _) -> true
  Local _ _ -> annotation expr == Just Int
  _ -> false
isLitInt :: Int -> NeutralExpr -> Boolean
isLitInt expected expr = case strip expr of
  Lit (LitInt n) -> n == expected
  _ -> false
isHarmlessIntAdd :: NeutralExpr -> Boolean
isHarmlessIntAdd expr = case strip expr of
  Var (Qualified (Just owner) (Ident name)) -> unwrap owner == "Data.Semiring" && name == "intAdd"
  _ -> false
-- Recognize a descending range builder loop:
--   go curr acc = if curr < limit then acc else go (curr - 1) (Cons curr acc)
-- (with either parameter order for curr/acc and either `curr < limit` or `limit > curr`).
analyzeRangeLoop :: ModuleName -> Array ListShape -> Level -> Ident -> NeutralExpr -> Maybe RangeLoop
analyzeRangeLoop current shapes selfLevel selfName expr = do
  sig <- arrow <$> annotation expr
  shape <- Array.find (\s -> s.ty == sig.result) shapes
  let lambda = abstractions expr
  guard (Array.length lambda.args == 2 && Array.length sig.args == 2)
  { currIndex, accIndex, currRef, accRef } <- case sig.args, lambda.args of
    [ Int, ty ], [ a, b ] | ty == shape.ty ->
      Just { currIndex: 0, accIndex: 1, currRef: a, accRef: b }
    [ ty, Int ], [ a, b ] | ty == shape.ty ->
      Just { currIndex: 1, accIndex: 0, currRef: b, accRef: a }
    _, _ -> Nothing
  guard (snd currRef /= snd accRef && snd currRef /= selfLevel && snd accRef /= selfLevel)
  { cond, step } <- case strip lambda.body of
    Branch choices step -> case NEA.toArray choices of
      [ Pair cond done ] | sameLocal accRef done -> Just { cond, step }
      _ -> Nothing
    _ -> Nothing
  limitExpr <- case strip cond of
    PrimOp (Op2 (OpIntOrd OpLt) lhs rhs) | sameLocal currRef lhs -> Just rhs
    PrimOp (Op2 (OpIntOrd OpGt) lhs rhs) | sameLocal currRef rhs -> Just lhs
    _ -> Nothing
  guard (isSimpleInt limitExpr && not (mentionsLevel selfLevel limitExpr) && not (mentionsLevel (snd currRef) limitExpr) && not (mentionsLevel (snd accRef) limitExpr))
  let recur = spine step
  guard case strip recur.head of
    Local mbName l -> l == selfLevel && (mbName == Nothing || mbName == Just selfName)
    _ -> false
  guard (Array.length recur.args == 2)
  nextCurr <- Array.index recur.args currIndex
  nextAcc <- Array.index recur.args accIndex
  guard case strip nextCurr of
    PrimOp (Op2 (OpIntNum OpSubtract) a b) -> sameLocal currRef a && isLitInt 1 b
    PrimOp (Op2 (OpIntNum OpAdd) a b) -> (sameLocal currRef a && isLitInt (-1) b) || (isLitInt (-1) a && sameLocal currRef b)
    _ -> false
  Tuple head tail <- consFields current shape nextAcc
  guard (sameLocal currRef head && sameLocal accRef tail)
  pure { currIndex, accIndex, shape, limitExpr }
collectTopRangeProducers :: ModuleName -> Array ListShape -> Array (Tuple Ident NeutralExpr) -> Map.Map Ident TopRangeProducer
collectTopRangeProducers current shapes bindings =
  Map.fromFoldable $ Array.mapMaybe (\(Tuple name expr) -> map (Tuple name) (analyzeTopRange current shapes expr)) bindings
analyzeTopRange :: ModuleName -> Array ListShape -> NeutralExpr -> Maybe TopRangeProducer
analyzeTopRange current shapes expr = do
  sig <- arrow <$> annotation expr
  shape <- Array.find (\s -> s.ty == sig.result) shapes
  guard (sig.args == [ Int, Int ])
  let lambda = abstractions expr
  Tuple p0 p1 <- case lambda.args of
    [ a, b ] -> Just (Tuple a b)
    _ -> Nothing
  case strip lambda.body of
    LetRec level bindings body -> do
      let entries = NEA.toArray bindings
      guard (all (not <<< Array.null <<< _.args <<< abstractions <<< snd) entries)
      let call = spine body
      loopName <- case strip call.head of
        Local (Just n) l | l == level -> Just n
        _ -> Nothing
      rhs <- snd <$> Array.find (\(Tuple n _) -> n == loopName) entries
      rl <- analyzeRangeLoop current [ shape ] level loopName rhs
      guard (Array.length call.args == 2)
      initCurr <- Array.index call.args rl.currIndex
      initAcc <- Array.index call.args rl.accIndex
      guard (isEmpty current shape initAcc)
      if sameLocal p0 rl.limitExpr && sameLocal p1 initCurr then
        Just { startIndex: 0, endIndex: 1, shape }
      else if sameLocal p1 rl.limitExpr && sameLocal p0 initCurr then
        Just { startIndex: 1, endIndex: 0, shape }
      else
        Nothing
    _ -> Nothing
-- Recognize a tail-recursive scalar fold loop over a singly-linked Int list:
--   go Nil acc = acc
--   go (Cons x xs) acc = go xs (step acc x)
analyzeFoldLoop :: ModuleName -> Array ListShape -> Level -> Ident -> NeutralExpr -> Maybe FoldLoop
analyzeFoldLoop current shapes selfLevel selfName expr = do
  sig <- arrow <$> annotation expr
  guard (sig.result == Int)
  let lambda = abstractions expr
      arity = Array.length lambda.args
  guard (arity == 2 && Array.length sig.args == 2)
  { shape, listIndex, accIndex, listRef, accRef } <- case sig.args, lambda.args of
    [ ty, Int ], [ a, b ] -> do
      s <- Array.find (\sh -> sh.ty == ty) shapes
      pure { shape: s, listIndex: 0, accIndex: 1, listRef: a, accRef: b }
    [ Int, ty ], [ a, b ] -> do
      s <- Array.find (\sh -> sh.ty == ty) shapes
      pure { shape: s, listIndex: 1, accIndex: 0, listRef: b, accRef: a }
    _, _ -> Nothing
  guard (snd listRef /= snd accRef && snd listRef /= selfLevel && snd accRef /= selfLevel)
  compileFoldBody current shape (\h -> case strip h of
    Local mbName l -> l == selfLevel && (mbName == Nothing || mbName == Just selfName)
    _ -> false) listIndex accIndex 2 listRef accRef lambda.body
compileFoldBody
  :: ModuleName
  -> ListShape
  -> (NeutralExpr -> Boolean)
  -> Int
  -> Int
  -> Int
  -> LocalRef
  -> LocalRef
  -> NeutralExpr
  -> Maybe FoldLoop
compileFoldBody current shape isSelfHead listIndex accIndex arity listRef accRef body = do
  cases <- listCases current shape listRef body
  guard (sameLocal accRef cases.empty)
  let recur = spine cases.cons
  guard (isSelfHead recur.head && Array.length recur.args == arity)
  nextList <- Array.index recur.args listIndex
  nextAcc <- Array.index recur.args accIndex
  guard (isField current shape listRef 1 nextList)
  let stepEnv = Map.singleton (snd accRef) { expr: GoVar "__acc", goType: TypeInt64 }
  stepVal <- compileScalar current shape listRef "__elem" Nothing stepEnv nextAcc
  guard (stepVal.goType == TypeInt64)
  let isAddFold = case strip nextAcc of
        PrimOp (Op2 (OpIntNum OpAdd) a b) ->
          (sameLocal accRef a && isField current shape listRef 0 b)
            || (isField current shape listRef 0 a && sameLocal accRef b)
        _ -> false
      stepKey = printGoExpr stepVal.expr
  pure { listIndex, accIndex, arity, shape, stepExpr: stepVal.expr, isAddFold, stepKey }
collectTopFolders :: ModuleName -> Array ListShape -> Array (Tuple Ident NeutralExpr) -> Map.Map Ident TopFolder
collectTopFolders current shapes bindings =
  Map.fromFoldable $ Array.mapMaybe (\(Tuple name expr) -> map (Tuple name) (analyzeTopFolder current shapes name expr)) bindings
analyzeTopFolder :: ModuleName -> Array ListShape -> Ident -> NeutralExpr -> Maybe TopFolder
analyzeTopFolder current shapes name expr = do
  sig <- arrow <$> annotation expr
  guard (sig.result == Int)
  let lambda = abstractions expr
  guard (Array.length lambda.args == Array.length sig.args)
  case sig.args, lambda.args of
    -- 1-arg wrapper: `sumList lst = let go ... in go lst seed`
    [ ty ], [ listParam ] -> do
      shape <- Array.find (\s -> s.ty == ty) shapes
      case strip lambda.body of
        LetRec level bindings body -> do
          let entries = NEA.toArray bindings
          guard (all (not <<< Array.null <<< _.args <<< abstractions <<< snd) entries)
          let call = spine body
          loopName <- case strip call.head of
            Local (Just n) l | l == level -> Just n
            _ -> Nothing
          rhs <- snd <$> Array.find (\(Tuple n _) -> n == loopName) entries
          fl <- analyzeFoldLoop current [ shape ] level loopName rhs
          guard (Array.length call.args == fl.arity)
          listArg <- Array.index call.args fl.listIndex
          seedArg <- Array.index call.args fl.accIndex
          guard (sameLocal listParam listArg)
          guard case strip seedArg of
            Lit (LitInt _) -> true
            _ -> false
          pure
            { shape
            , listIndex: 0
            , seedSource: Right seedArg
            , arity: 1
            , requireHarmlessAt: Nothing
            , stepExpr: fl.stepExpr
            , isAddFold: fl.isAddFold
            , stepKey: fl.stepKey
            }
        _ -> Nothing
    -- 2-arg direct tail-recursive folder OR 2-arg wrapper around local LetRec folder:
    [ ty, Int ], [ a, b ] -> do
      shape <- Array.find (\s -> s.ty == ty) shapes
      fl <- matchTwoArgFolder current shape name 0 1 a b lambda.body
      pure
        { shape
        , listIndex: 0
        , seedSource: Left 1
        , arity: 2
        , requireHarmlessAt: Nothing
        , stepExpr: fl.stepExpr
        , isAddFold: fl.isAddFold
        , stepKey: fl.stepKey
        }
    [ Int, ty ], [ a, b ] -> do
      shape <- Array.find (\s -> s.ty == ty) shapes
      fl <- matchTwoArgFolder current shape name 1 0 b a lambda.body
      pure
        { shape
        , listIndex: 1
        , seedSource: Left 0
        , arity: 2
        , requireHarmlessAt: Nothing
        , stepExpr: fl.stepExpr
        , isAddFold: fl.isAddFold
        , stepKey: fl.stepKey
        }
    -- 3-arg specialized foldl: `foldl intAdd acc lst = ...`
    [ Func [ Int, Int ] Int, Int, ty ], [ _, accParam, listParam ] -> do
      shape <- Array.find (\s -> s.ty == ty) shapes
      cases <- listCases current shape listParam lambda.body
      guard (sameLocal accParam cases.empty)
      let recur = spine cases.cons
      guard (localGlobal current recur.head == Just name)
      case recur.args of
        [ fnArg, _, nextList ] | isHarmlessIntAdd fnArg && isField current shape listParam 1 nextList -> do
          fl <- compileFoldBody current shape (\h -> localGlobal current h == Just name) 2 1 3 listParam accParam lambda.body
          pure
            { shape
            , listIndex: 2
            , seedSource: Left 1
            , arity: 3
            , requireHarmlessAt: Just 0
            , stepExpr: fl.stepExpr
            , isAddFold: fl.isAddFold
            , stepKey: fl.stepKey
            }
        _ -> Nothing
    _, _ -> Nothing
matchTwoArgFolder
  :: ModuleName
  -> ListShape
  -> Ident
  -> Int
  -> Int
  -> LocalRef
  -> LocalRef
  -> NeutralExpr
  -> Maybe FoldLoop
matchTwoArgFolder current shape name listIndex accIndex listParam seedParam body =
  case compileFoldBody current shape (\h -> localGlobal current h == Just name) listIndex accIndex 2 listParam seedParam body of
    Just fl -> Just fl
    Nothing -> case strip body of
      LetRec level bindings innerBody -> do
        let entries = NEA.toArray bindings
        guard (all (not <<< Array.null <<< _.args <<< abstractions <<< snd) entries)
        let call = spine innerBody
        loopName <- case strip call.head of
          Local (Just n) l | l == level -> Just n
          _ -> Nothing
        rhs <- snd <$> Array.find (\(Tuple n _) -> n == loopName) entries
        fl <- analyzeFoldLoop current [ shape ] level loopName rhs
        guard (Array.length call.args == fl.arity)
        listArg <- Array.index call.args fl.listIndex
        seedArg <- Array.index call.args fl.accIndex
        guard (sameLocal listParam listArg && sameLocal seedParam seedArg)
        pure fl
      _ -> Nothing
-- Collect top-level functions proven to return a fresh, unaliased list.
collectTopFreshProducers :: ModuleName -> Array ListShape -> Array (Tuple Ident NeutralExpr) -> Map.Map Ident ListShape
collectTopFreshProducers current shapes bindings =
  Map.fromFoldable $ Array.mapMaybe (\(Tuple name expr) -> map (Tuple name) (topFreshProducer current shapes expr)) bindings
topFreshProducer :: ModuleName -> Array ListShape -> NeutralExpr -> Maybe ListShape
topFreshProducer current shapes expr = do
  sig <- arrow <$> annotation expr
  shape <- Array.find (\s -> s.ty == sig.result) shapes
  -- Conservative: no input parameter may itself be a list of this type.
  guard (not (Array.elem shape.ty sig.args))
  let lambda = abstractions expr
  guard (isFreshListExpr current shape Map.empty Map.empty Map.empty lambda.body)
  pure shape
-- Check if a LetRec binding is an accumulator-style fresh list builder loop:
-- all parameters except `accIndex` are non-list types, and every return path
-- returns only `acc`, `Nil`, or newly allocated `Cons` chains ending in `acc`/`Nil`.
analyzeFreshLoop :: ModuleName -> Array ListShape -> Level -> Ident -> NeutralExpr -> Maybe FreshProducer
analyzeFreshLoop current shapes level name expr = do
  sig <- arrow <$> annotation expr
  shape <- Array.find (\s -> s.ty == sig.result) shapes
  let lambda = abstractions expr
      arity = Array.length lambda.args
  guard (arity >= 1 && Array.length sig.args == arity)
  let listIndices = Array.mapMaybe (\(Tuple i ty) -> if ty == shape.ty then Just i else Nothing) (Array.mapWithIndex Tuple sig.args)
  accIndex <- case listIndices of
    [ idx ] -> Just idx
    _ -> Nothing
  accRef <- Array.index lambda.args accIndex
  guard (snd accRef /= level)
  guard (allFreshLoopReturns current shape level name accIndex accRef lambda.body)
  pure { accIndex, arity, shape }
allFreshLoopReturns :: ModuleName -> ListShape -> Level -> Ident -> Int -> LocalRef -> NeutralExpr -> Boolean
allFreshLoopReturns current shape selfLevel selfName accIndex accRef = go
  where
  go expr = case strip expr of
    Branch branches fallback ->
      all (\(Pair cond branch) -> not (mentionsLevel (snd accRef) cond) && go branch) branches
        && go fallback
    Let _ lvl rhs body ->
      not (mentionsLevel (snd accRef) rhs) && lvl /= snd accRef && go body
    _ ->
      isFreshTermFromAcc expr || isFreshSelfCall expr

  isFreshTermFromAcc expr =
    sameLocal accRef expr
      || isEmpty current shape expr
      || case consFields current shape expr of
           Just (Tuple h t) -> not (mentionsLevel (snd accRef) h) && isFreshTermFromAcc t
           Nothing -> false

  isFreshSelfCall expr =
    let call = spine expr
    in case strip call.head of
         Local mbName l | l == selfLevel && (mbName == Nothing || mbName == Just selfName) ->
           case Array.index call.args accIndex of
             Just accArg ->
               isFreshTermFromAcc accArg
                 && all (\(Tuple i a) -> i == accIndex || not (mentionsLevel (snd accRef) a))
                      (Array.mapWithIndex Tuple call.args)
             Nothing -> false
         _ -> false
mentionsLevel :: Level -> NeutralExpr -> Boolean
mentionsLevel target (NeutralExpr syn) = case syn of
  Local _ lvl -> lvl == target
  _ -> any (mentionsLevel target) syn
isFreshListExpr
  :: ModuleName
  -> ListShape
  -> Map.Map Ident ListShape
  -> Map.Map Ident LinearCandidate
  -> Map.Map LocalRef FreshProducer
  -> NeutralExpr
  -> Boolean
isFreshListExpr current shape topProducers candidates localProducers expr =
  if isEmpty current shape expr then true
  else case consFields current shape expr of
    Just (Tuple _ t) -> isFreshListExpr current shape topProducers candidates localProducers t
    Nothing -> case strip expr of
      LetRec level bindings body ->
        let nextLocals = extendLocalProducers current [ shape ] level bindings localProducers
        in isFreshListExpr current shape topProducers candidates nextLocals body
      Let _ _ _ _ -> false
      _ ->
        let call = spine expr
        in case strip call.head of
          Local mbName lvl -> case Map.lookup (Tuple mbName lvl) localProducers of
            Just prod | prod.shape.ty == shape.ty && Array.length call.args == prod.arity ->
              case Array.index call.args prod.accIndex of
                Just accInit -> isFreshListExpr current shape topProducers candidates localProducers accInit
                Nothing -> false
            _ -> false
          Var (Qualified mbMod name) | mbMod == Nothing || mbMod == Just current ->
            case Map.lookup name topProducers of
              Just s | s.ty == shape.ty -> true
              _ -> case Map.lookup name candidates of
                Just cand | cand.shape.ty == shape.ty -> case call.args of
                  [ arg ] -> isFreshListExpr current shape topProducers candidates localProducers arg
                  _ -> false
                _ -> false
          _ -> false
extendLocalProducers
  :: ModuleName
  -> Array ListShape
  -> Level
  -> NEA.NonEmptyArray (Tuple Ident NeutralExpr)
  -> Map.Map LocalRef FreshProducer
  -> Map.Map LocalRef FreshProducer
extendLocalProducers current shapes level bindings localProducers =
  let entries = NEA.toArray bindings
  in if all (not <<< Array.null <<< _.args <<< abstractions <<< snd) entries then
    foldl (\acc (Tuple name rhs) -> case analyzeFreshLoop current shapes level name rhs of
      Just prod -> Map.insert (Tuple (Just name) level) prod acc
      Nothing -> acc) localProducers entries
  else localProducers
extendLocalRanges
  :: ModuleName
  -> Array ListShape
  -> Level
  -> NEA.NonEmptyArray (Tuple Ident NeutralExpr)
  -> Map.Map LocalRef RangeLoop
  -> Map.Map LocalRef RangeLoop
extendLocalRanges current shapes level bindings localRanges =
  let entries = NEA.toArray bindings
  in if all (not <<< Array.null <<< _.args <<< abstractions <<< snd) entries then
    foldl (\acc (Tuple name rhs) -> case analyzeRangeLoop current shapes level name rhs of
      Just rl -> Map.insert (Tuple (Just name) level) rl acc
      Nothing -> acc) localRanges entries
  else localRanges
extendLocalFolders
  :: ModuleName
  -> Array ListShape
  -> Level
  -> NEA.NonEmptyArray (Tuple Ident NeutralExpr)
  -> Map.Map LocalRef FoldLoop
  -> Map.Map LocalRef FoldLoop
extendLocalFolders current shapes level bindings localFolders =
  let entries = NEA.toArray bindings
  in if all (not <<< Array.null <<< _.args <<< abstractions <<< snd) entries then
    foldl (\acc (Tuple name rhs) -> case analyzeFoldLoop current shapes level name rhs of
      Just fl -> Map.insert (Tuple (Just name) level) fl acc
      Nothing -> acc) localFolders entries
  else localFolders
