module Gopurs.Opt.Linear.LinearList.Analysis
  ( collectCandidate
  , collectFilters
  , collectListShapes
  , modulePrefix
  , module RangeFoldExport
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (all, any)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (unwrap)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), constructorNames, sanitizeName)
import Gopurs.Ast.GoTypes (exprTypeToGoType)
import Gopurs.Ast.WorkerNames as WorkerNames
import Gopurs.Codegen.CodegenState (CodegenMetadata)
import Gopurs.Metadata.ConstructorLayout as Layout
import Gopurs.Opt.IrSyntax (annotation, arrow, strip)
import Gopurs.Opt.Linear.LinearList.Analysis.RangeFold
  ( HoistedDivisor
  , ScalarEnv
  , abstractions
  , compileScalar
  , consFields
  , isEmpty
  , isField
  , listCases
  , localGlobal
  , sameLocal
  , spine
  )
import Gopurs.Opt.Linear.LinearList.Analysis.RangeFold
  ( abstractions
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
  , spine
  ) as RangeFoldExport
import Gopurs.Opt.Linear.LinearList.Types (LinearCandidate, ListShape, LocalRef, TailStep(..))
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendOperator(..), BackendOperator1(OpBooleanNot), BackendOperator2(..), BackendOperatorNum(OpMod), BackendOperatorOrd(OpEq, OpNotEq), BackendSyntax(Branch, Let, LetRec, Lit, Local, PrimOp, Var), Level, Pair(..))

modulePrefix :: ModuleName -> String
modulePrefix = String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap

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
