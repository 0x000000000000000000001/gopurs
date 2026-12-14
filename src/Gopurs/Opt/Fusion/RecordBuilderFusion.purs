module Gopurs.Opt.Fusion.RecordBuilderFusion
  ( optimize
  ) where

import Prelude

import Control.Monad.State (State, evalState, get, put)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldl, foldr)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set as Set
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst)
import Gopurs.Ast.GoTypes (closedRowFields, visibleRecordFields)
import Gopurs.Opt.Effects.ImmediateApplications.Scope (freshen, hasRecursion, maximumLevel, occurrences, substitute)
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ExprType(Any, Boolean, Char, ConstrainedType, ForAll, Func, Int, Number, Record, Row, String), Ident(..), Literal(..), ModuleName(..), Prop(..), Qualified(..))
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendSyntax(..), Level(..), Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

-- Fuse linear `Record.Builder` pipelines (`copyRecord` followed by any chain of
-- `unsafeInsert`, `unsafeModify`, `unsafeDelete`, `unsafeRename`, and closed
-- `Record.Unsafe.Union.unsafeUnionFn`) into a single closed `LitRecord`.
--
-- Evaluation order is preserved strictly: every non-repeatable step argument
-- (base record, inserted value, modified field value, merged record) is bound
-- in a `Let` at the exact point of its original operation, so the symbolic
-- builder state contains only repeatable expressions (`Local`, scalar literals,
-- or field accesses on an already-bound immutable record `Local`).
optimize :: BackendModule -> BackendModule
optimize mod = mod
  { bindings = map (\group -> group
      { bindings = map (\(Tuple name expr) ->
          if containsRecordBuilderOp expr then
            Tuple name (evalState (rewrite Map.empty Map.empty expr) (maximumLevel expr + 1))
          else
            Tuple name expr) group.bindings
      }) mod.bindings
  }

containsRecordBuilderOp :: NeutralExpr -> Boolean
containsRecordBuilderOp (NeutralExpr syn) = case syn of
  Var (Qualified (Just (ModuleName m)) (Ident n)) ->
    (m == "Record.Builder" && (n == "copyRecord" || n == "unsafeInsert" || n == "unsafeModify" || n == "unsafeDelete" || n == "unsafeRename"))
    || (m == "Record.Unsafe" && (n == "unsafeSet" || n == "unsafeDelete"))
    || (m == "Record.Unsafe.Union" && (n == "unsafeUnionFn" || n == "_unsafeUnionFn"))
  _ -> Syn.anySyntaxChild containsRecordBuilderOp syn

type TypeEnv = Map.Map Level ExprType

type PrefixBind =
  { ident :: Maybe Ident
  , level :: Level
  , value :: NeutralExpr
  }

type BuilderState =
  { fields :: Map.Map String NeutralExpr
  , resultType :: Maybe ExprType
  , didFuse :: Boolean
  }

type BuilderEval =
  { prefix :: Array PrefixBind
  , state :: BuilderState
  , consumed :: Set.Set Level
  }

type PendingBuilders = Map.Map Level BuilderState

freshLevel :: State Int Level
freshLevel = do
  n <- get
  put (n + 1)
  pure (Level n)

rewrite :: TypeEnv -> PendingBuilders -> NeutralExpr -> State Int NeutralExpr
rewrite env pending expr@(NeutralExpr syn) = case syn of
  Typed ty inner -> do
    let isLetOrWrapped = case inner of
          NeutralExpr (Let _ _ _ _) -> true
          NeutralExpr (Typed _ _) -> true
          NeutralExpr (TypeApp _ _) -> true
          _ -> false
    mbEval <- if isLetOrWrapped then pure Nothing else tryEvalBuilderM env pending (Just ty) expr
    case mbEval of
      Just eval | eval.state.didFuse ->
        pure (wrapPrefix eval.prefix (materialize env (withResultType (Just ty) eval.state)))
      _ -> do
        let env' = bindFuncParamTypes ty inner env
        NeutralExpr <<< Typed ty <$> rewrite env' pending inner

  TypeApp inner ty ->
    NeutralExpr <<< flip TypeApp ty <$> rewrite env pending inner

  Let mbId lvl rhs body -> do
    tryBuilder <- tryEvalBuilderM env pending Nothing rhs
    case tryBuilder of
      Just eval -> do
        let pendingAfter = foldl (flip Map.delete) pending eval.consumed
        if canDeferBuilder lvl body then do
          let pendingNext = Map.insert lvl eval.state pendingAfter
          body' <- rewrite env pendingNext body
          pure (wrapPrefix eval.prefix body')
        else if eval.state.didFuse || not (Set.isEmpty eval.consumed) then do
          let
            rhsTypeHint = outerRecordType rhs
            mat = materialize env (withResultType rhsTypeHint eval.state)
            newRhs = wrapPrefix eval.prefix mat
            env' = recordLocalType env lvl newRhs
          body' <- rewrite env' pendingAfter body
          pure (NeutralExpr (Let mbId lvl newRhs body'))
        else do
          rhs' <- rewrite env Map.empty rhs
          let env' = recordLocalType env lvl rhs'
          body' <- rewrite env' pending body
          pure (NeutralExpr (Let mbId lvl rhs' body'))
      Nothing -> do
        rhs' <- rewrite env pending rhs
        let env' = recordLocalType env lvl rhs'
        body' <- rewrite env' pending body
        pure (NeutralExpr (Let mbId lvl rhs' body'))

  LetRec baseLvl bindings body -> do
    bindings' <- traverse (\(Tuple ident val) -> Tuple ident <$> rewrite env Map.empty val) bindings
    body' <- rewrite env Map.empty body
    pure (NeutralExpr (LetRec baseLvl bindings' body'))

  Local _ lvl | Just st <- Map.lookup lvl pending ->
    pure (materialize env st)

  App fn args | Just (Tuple mbId lvl) <- singleAbsParam fn, [ arg ] <- NEA.toArray args -> do
    tryArg <- tryEvalBuilderM env pending Nothing arg
    case tryArg of
      Just eval -> do
        let pendingAfter = foldl (flip Map.delete) pending eval.consumed
        case stripAbsBody fn of
          Just absBody | canDeferBuilder lvl absBody -> do
            body' <- rewrite env (Map.insert lvl eval.state pendingAfter) absBody
            pure (wrapPrefix eval.prefix body')
          _ -> rewriteFallback env pending expr
      Nothing -> rewriteFallback env pending expr

  _ -> rewriteFallback env pending expr

rewriteFallback :: TypeEnv -> PendingBuilders -> NeutralExpr -> State Int NeutralExpr
rewriteFallback env pending expr@(NeutralExpr syn) = do
  trySelf <- tryEvalBuilderM env pending Nothing expr
  case trySelf of
    Just eval | eval.state.didFuse ->
      pure (wrapPrefix eval.prefix (materialize env (withResultType (outerRecordType expr) eval.state)))
    _ -> case syn of
      Abs params body ->
        NeutralExpr <<< Abs params <$> rewrite env Map.empty body
      UncurriedAbs params body ->
        NeutralExpr <<< UncurriedAbs params <$> rewrite env Map.empty body
      UncurriedEffectAbs params body ->
        NeutralExpr <<< UncurriedEffectAbs params <$> rewrite env Map.empty body
      Branch pairs fallback -> do
        pairs' <- traverse (\(Pair cond branchBody) -> Pair <$> rewrite env Map.empty cond <*> rewrite env Map.empty branchBody) pairs
        fallback' <- rewrite env Map.empty fallback
        pure (NeutralExpr (Branch pairs' fallback'))
      EffectBind mbId lvl val body -> do
        val' <- rewrite env Map.empty val
        body' <- rewrite env Map.empty body
        pure (NeutralExpr (EffectBind mbId lvl val' body'))
      EffectDefer body ->
        NeutralExpr <<< EffectDefer <$> rewrite env Map.empty body
      _ -> NeutralExpr <$> traverse (rewrite env pending) syn

tryEvalBuilderM :: TypeEnv -> PendingBuilders -> Maybe ExprType -> NeutralExpr -> State Int (Maybe BuilderEval)
tryEvalBuilderM env pending hintType expr@(NeutralExpr syn) = case syn of
  Typed ty inner -> do
    let nextHint = case ty of
          Record _ -> Just ty
          _ -> hintType
    mb <- tryEvalBuilderM env pending nextHint inner
    pure (map (\ev -> ev { state = withResultType nextHint ev.state }) mb)

  TypeApp inner _ ->
    tryEvalBuilderM env pending hintType inner

  Local _ lvl -> case Map.lookup lvl pending of
    Just st -> pure (Just { prefix: [], state: st, consumed: Set.singleton lvl })
    Nothing -> pure Nothing

  Let mbId lvl rhs body -> do
    tryRhs <- tryEvalBuilderM env pending Nothing rhs
    case tryRhs of
      Just rhsEval -> do
        let pendingAfter = foldl (flip Map.delete) pending rhsEval.consumed
        if occurrences lvl body == 1 then do
          mbBody <- tryEvalBuilderM env (Map.insert lvl rhsEval.state pendingAfter) hintType body
          case mbBody of
            Just bodyEval -> pure (Just
              { prefix: rhsEval.prefix <> bodyEval.prefix
              , state: bodyEval.state
              , consumed: rhsEval.consumed <> Set.delete lvl bodyEval.consumed
              })
            Nothing -> pure Nothing
        else pure Nothing
      Nothing -> do
        -- Non-builder Let inside a builder RHS (e.g. `let tmp = { tag: "v1" } in unsafeUnionFn tmp r`):
        -- only rewrite rhs if body actually evaluates to a builder (prevents O(2^N) re-traversal on deep Lets).
        if anyLevelUsed pending rhs then pure Nothing
        else do
          let env' = recordLocalType env lvl rhs
          mbBody <- tryEvalBuilderM env' pending hintType body
          case mbBody of
            Just bodyEval -> do
              rhs' <- rewrite env Map.empty rhs
              pure (Just
                { prefix: Array.cons { ident: mbId, level: lvl, value: rhs' } bodyEval.prefix
                , state: bodyEval.state
                , consumed: bodyEval.consumed
                })
            Nothing -> pure Nothing

  App fn args | Just (Tuple mbId lvl) <- singleAbsParam fn, [ arg ] <- NEA.toArray args ->
    case stripAbsBody fn of
      Just absBody | occurrences lvl absBody == 1 -> do
        tryArg <- tryEvalBuilderM env pending Nothing arg
        case tryArg of
          Just argEval -> do
            let pendingAfter = foldl (flip Map.delete) pending argEval.consumed
            mbBody <- tryEvalBuilderM env (Map.insert lvl argEval.state pendingAfter) hintType absBody
            case mbBody of
              Just bodyEval -> pure (Just
                { prefix: argEval.prefix <> bodyEval.prefix
                , state: bodyEval.state
                , consumed: argEval.consumed <> Set.delete lvl bodyEval.consumed
                })
              Nothing -> pure Nothing
          Nothing -> evalBuilderCall env pending hintType expr
      _ -> evalBuilderCall env pending hintType expr

  _ -> evalBuilderCall env pending hintType expr

evalBuilderCall :: TypeEnv -> PendingBuilders -> Maybe ExprType -> NeutralExpr -> State Int (Maybe BuilderEval)
evalBuilderCall env pending hintType expr = case collectSpine expr of
  Tuple head args -> case qualifiedTarget head, args of
    -- Record.Builder.copyRecord base
    Just { mod: "Record.Builder", name: "copyRecord" }, [ base ] -> do
      let
        headHint = case outerExprType head of
          Just fnTy -> case peelForAllConstrained fnTy of
            Func [ argTy ] _ -> case argTy of
              Record _ -> Just argTy
              _ -> Nothing
            _ -> Nothing
          Nothing -> Nothing
        effectiveHint = case hintType of
          Just _ -> hintType
          Nothing -> headHint
      mbSrc <- extractClosedRecordSource env effectiveHint base
      case mbSrc of
        Just src -> pure (Just
          { prefix: src.prefix
          , state: { fields: src.fields, resultType: src.recordType, didFuse: false }
          , consumed: Set.empty
          })
        Nothing -> pure Nothing

    -- Record.Builder.unsafeInsert "k" v rec  /  Record.Unsafe.unsafeSet "k" v rec
    Just { mod, name }, [ labelExpr, valExpr, recExpr ]
      | (mod == "Record.Builder" && name == "unsafeInsert")
        || (mod == "Record.Unsafe" && name == "unsafeSet")
      , Just label <- stringLiteral labelExpr -> do
          if anyLevelUsed pending valExpr then pure Nothing
          else do
            mbRec <- tryEvalBuilderM env pending Nothing recExpr
            case mbRec of
              Just recEval -> do
                val' <- rewrite env Map.empty valExpr
                bound <- bindIfNeeded "rb_ins" val'
                pure (Just
                  { prefix: recEval.prefix <> bound.prefix
                  , state:
                      { fields: Map.insert label bound.ref recEval.state.fields
                      , resultType: Nothing
                      , didFuse: true
                      }
                  , consumed: recEval.consumed
                  })
              Nothing -> pure Nothing

    -- Record.Builder.unsafeModify "k" f rec
    Just { mod: "Record.Builder", name: "unsafeModify" }, [ labelExpr, fnExpr, recExpr ]
      | Just label <- stringLiteral labelExpr -> do
          if anyLevelUsed pending fnExpr then pure Nothing
          else do
            mbRec <- tryEvalBuilderM env pending Nothing recExpr
            case mbRec of
              Just recEval -> case Map.lookup label recEval.state.fields of
                Nothing -> pure Nothing
                Just oldVal -> do
                  fn' <- rewrite env Map.empty fnExpr
                  prevBound <- bindIfRepeatableOrLocal "rb_prev" oldVal
                  applied <- applyModifyFn fn' prevBound.ref
                  modBound <- bindIfNeeded "rb_mod" applied
                  pure (Just
                    { prefix: recEval.prefix <> prevBound.prefix <> modBound.prefix
                    , state:
                        { fields: Map.insert label modBound.ref recEval.state.fields
                        , resultType: Nothing
                        , didFuse: true
                        }
                    , consumed: recEval.consumed
                    })
              Nothing -> pure Nothing

    -- Record.Builder.unsafeDelete "k" rec  /  Record.Unsafe.unsafeDelete "k" rec
    Just { mod, name }, [ labelExpr, recExpr ]
      | (mod == "Record.Builder" || mod == "Record.Unsafe") && name == "unsafeDelete"
      , Just label <- stringLiteral labelExpr -> do
          mbRec <- tryEvalBuilderM env pending Nothing recExpr
          case mbRec of
            Just recEval -> pure (Just
              { prefix: recEval.prefix
              , state:
                  { fields: Map.delete label recEval.state.fields
                  , resultType: Nothing
                  , didFuse: true
                  }
              , consumed: recEval.consumed
              })
            Nothing -> pure Nothing

    -- Record.Builder.unsafeRename "k1" "k2" rec
    Just { mod: "Record.Builder", name: "unsafeRename" }, [ fromExpr, toExpr, recExpr ]
      | Just fromLabel <- stringLiteral fromExpr
      , Just toLabel <- stringLiteral toExpr -> do
          mbRec <- tryEvalBuilderM env pending Nothing recExpr
          case mbRec of
            Just recEval -> case Map.lookup fromLabel recEval.state.fields of
              Nothing -> pure Nothing
              Just oldVal -> pure (Just
                { prefix: recEval.prefix
                , state:
                    { fields: Map.insert toLabel oldVal (Map.delete fromLabel recEval.state.fields)
                    , resultType: Nothing
                    , didFuse: true
                    }
                , consumed: recEval.consumed
                })
            Nothing -> pure Nothing

    -- Record.Unsafe.Union.unsafeUnionFn / _unsafeUnionFn left right  (left takes precedence over right)
    Just { mod: "Record.Unsafe.Union", name }, [ leftExpr, rightExpr ]
      | name == "unsafeUnionFn" || name == "_unsafeUnionFn" -> do
      -- Case A: right is builder state, left is a closed record (Builder.merge / union / disjointUnion)
      if not (anyLevelUsed pending leftExpr) then do
        mbRight <- tryEvalBuilderM env pending Nothing rightExpr
        case mbRight of
          Just rightEval -> do
            left' <- rewrite env Map.empty leftExpr
            mbLeft <- extractClosedRecordSource env Nothing left'
            case mbLeft of
              Just leftSrc -> pure (Just
                { prefix: leftSrc.prefix <> rightEval.prefix
                , state:
                    { fields: Map.union leftSrc.fields rightEval.state.fields
                    , resultType: Nothing
                    , didFuse: true
                    }
                , consumed: rightEval.consumed
                })
              Nothing -> pure Nothing
          Nothing -> tryLeftBuilder env pending leftExpr rightExpr
      else tryLeftBuilder env pending leftExpr rightExpr

    -- Control.Semigroupoid.compose semigroupoidFn f g x  ==>  f (g x)
    Just { mod: "Control.Semigroupoid", name: "compose" }, [ dict, f, g, x ]
      | isSemigroupoidFn dict -> do
          mbX <- tryEvalBuilderM env pending Nothing x
          case mbX of
            Just xEval -> do
              mbG <- applyBuilderFn env pending g xEval
              case mbG of
                Just gEval -> applyBuilderFn env pending f gEval
                Nothing -> pure Nothing
            Nothing -> pure Nothing

    -- Control.Semigroupoid.composeFlipped semigroupoidFn f g x  ==>  g (f x)
    Just { mod: "Control.Semigroupoid", name: "composeFlipped" }, [ dict, f, g, x ]
      | isSemigroupoidFn dict -> do
          mbX <- tryEvalBuilderM env pending Nothing x
          case mbX of
            Just xEval -> do
              mbF <- applyBuilderFn env pending f xEval
              case mbF of
                Just fEval -> applyBuilderFn env pending g fEval
                Nothing -> pure Nothing
            Nothing -> pure Nothing

    -- Control.Category.identity categoryFn x  ==>  x
    Just { mod: "Control.Category", name: "identity" }, [ dict, x ]
      | isCategoryFn dict ->
          tryEvalBuilderM env pending hintType x

    _, _ -> pure Nothing

isSemigroupoidFn :: NeutralExpr -> Boolean
isSemigroupoidFn expr = case qualifiedTarget expr of
  Just { mod: "Control.Semigroupoid", name: "semigroupoidFn" } -> true
  _ -> false

isCategoryFn :: NeutralExpr -> Boolean
isCategoryFn expr = case qualifiedTarget expr of
  Just { mod: "Control.Category", name: "categoryFn" } -> true
  _ -> false

-- Apply a builder function (a lambda, composed chain via `<<<` / `>>>`,
-- `identity`, or `Let`-wrapped builder lambda) to an in-flight `BuilderEval`.
applyBuilderFn :: TypeEnv -> PendingBuilders -> NeutralExpr -> BuilderEval -> State Int (Maybe BuilderEval)
applyBuilderFn env pending fnExpr incoming = case fnExpr of
  NeutralExpr (Typed _ inner) -> applyBuilderFn env pending inner incoming
  NeutralExpr (TypeApp inner _) -> applyBuilderFn env pending inner incoming
  NeutralExpr (Let mbId lvl rhs body) -> do
    if anyLevelUsed pending rhs then pure Nothing
    else do
      rhs' <- rewrite env Map.empty rhs
      freshLvl <- freshLevel
      let
        bodyRenamed = substitute lvl (NeutralExpr (Local mbId freshLvl)) body
        env' = recordLocalType env freshLvl rhs'
      mbRes <- applyBuilderFn env' pending bodyRenamed incoming
      pure (map (\ev -> ev { prefix = Array.cons { ident: mbId, level: freshLvl, value: rhs' } ev.prefix }) mbRes)
  _ -> case stripSyntax fnExpr of
    Abs params absBody | [ Tuple _ pLvl ] <- NEA.toArray params, occurrences pLvl absBody == 1 -> do
      mbRes <- tryEvalBuilderM env (Map.insert pLvl incoming.state pending) Nothing absBody
      pure (map (\ev ->
        { prefix: incoming.prefix <> ev.prefix
        , state: ev.state
        , consumed: incoming.consumed <> Set.delete pLvl ev.consumed
        }) mbRes)
    _ -> case collectSpine fnExpr of
      Tuple head args -> case qualifiedTarget head, args of
        Just { mod: "Control.Semigroupoid", name: "compose" }, [ dict, f, g ] | isSemigroupoidFn dict -> do
          mbG <- applyBuilderFn env pending g incoming
          case mbG of
            Just gEval -> applyBuilderFn env pending f gEval
            Nothing -> pure Nothing
        Just { mod: "Control.Semigroupoid", name: "composeFlipped" }, [ dict, f, g ] | isSemigroupoidFn dict -> do
          mbF <- applyBuilderFn env pending f incoming
          case mbF of
            Just fEval -> applyBuilderFn env pending g fEval
            Nothing -> pure Nothing
        Just { mod: "Control.Category", name: "identity" }, [ dict ] | isCategoryFn dict ->
          pure (Just incoming)
        _, _ -> pure Nothing

tryLeftBuilder :: TypeEnv -> PendingBuilders -> NeutralExpr -> NeutralExpr -> State Int (Maybe BuilderEval)
tryLeftBuilder env pending leftExpr rightExpr = do
  if anyLevelUsed pending rightExpr then pure Nothing
  else do
    mbLeft <- tryEvalBuilderM env pending Nothing leftExpr
    case mbLeft of
      Just leftEval -> do
        right' <- rewrite env Map.empty rightExpr
        mbRight <- extractClosedRecordSource env Nothing right'
        case mbRight of
          Just rightSrc -> pure (Just
            { prefix: leftEval.prefix <> rightSrc.prefix
            , state:
                { fields: Map.union leftEval.state.fields rightSrc.fields
                , resultType: Nothing
                , didFuse: true
                }
            , consumed: leftEval.consumed
            })
          Nothing -> pure Nothing
      Nothing -> pure Nothing

-- Beta-reduce a direct non-recursive single-parameter lambda immediately so
-- `unsafeModify "a" (\x -> x + i) r` collapses even inside `LetRec` scopes.
applyModifyFn :: NeutralExpr -> NeutralExpr -> State Int NeutralExpr
applyModifyFn fnExpr argRef = case stripSyntax fnExpr of
  Abs params body | [ Tuple _ pLvl ] <- NEA.toArray params, not (hasRecursion body), occurrences pLvl body <= 1 -> do
    renamed <- freshen argRef
    pure (substitute pLvl renamed body)
  _ -> pure (NeutralExpr (App fnExpr (NEA.singleton argRef)))

-- Extract initial closed fields from either a `LitRecord` or any closed-row
-- typed record expression.
extractClosedRecordSource
  :: TypeEnv
  -> Maybe ExprType
  -> NeutralExpr
  -> State Int (Maybe { prefix :: Array PrefixBind, fields :: Map.Map String NeutralExpr, recordType :: Maybe ExprType })
extractClosedRecordSource env hintType expr = case stripSyntax expr of
  Lit (LitRecord props) -> do
    stepped <- traverse
      (\(Prop k v) -> do
        bound <- bindIfNeeded ("rb_lit_" <> k) v
        pure { prefix: bound.prefix, entry: Tuple k bound.ref }
      )
      props
    let
      prefix = Array.concatMap _.prefix stepped
      fields = Map.fromFoldable (map _.entry stepped)
      recTy = case outerRecordType expr of
        Just t -> Just t
        Nothing -> hintType
    pure (Just { prefix, fields, recordType: recTy })
  _ ->
    let
      mbRecTy = case lookupExprType env expr of
        Just ty@(Record row) | Just _ <- closedRowFields row -> Just ty
        _ -> case hintType of
          Just ty@(Record row) | Just _ <- closedRowFields row -> Just ty
          _ -> Nothing
    in
      case mbRecTy of
        Just ty@(Record row) | Just rawFields <- closedRowFields row -> do
          let visFields = visibleRecordFields rawFields
          bound <- bindIfRepeatableOrLocal "rb_base" expr
          let
            fields = Map.fromFoldable
              (map (\(Tuple k fTy) ->
                Tuple k (NeutralExpr (Typed fTy (NeutralExpr (Accessor bound.ref (GetProp k)))))
              ) visFields)
          pure (Just { prefix: bound.prefix, fields, recordType: Just ty })
        _ -> pure Nothing

bindIfNeeded :: String -> NeutralExpr -> State Int { prefix :: Array PrefixBind, ref :: NeutralExpr }
bindIfNeeded baseName expr
  | isTrivialValue expr = pure { prefix: [], ref: expr }
  | otherwise = do
      lvl <- freshLevel
      let
        ident = Just (Ident baseName)
        localRef = case outerExprType expr of
          Just ty -> NeutralExpr (Typed ty (NeutralExpr (Local ident lvl)))
          Nothing -> NeutralExpr (Local ident lvl)
      pure { prefix: [ { ident, level: lvl, value: expr } ], ref: localRef }

bindIfRepeatableOrLocal :: String -> NeutralExpr -> State Int { prefix :: Array PrefixBind, ref :: NeutralExpr }
bindIfRepeatableOrLocal baseName expr = case stripSyntax expr of
  Local _ _ -> pure { prefix: [], ref: expr }
  _ -> bindIfNeeded baseName expr

isTrivialValue :: NeutralExpr -> Boolean
isTrivialValue expr = case stripSyntax expr of
  Local _ _ -> true
  Lit (LitInt _) -> true
  Lit (LitNumber _) -> true
  Lit (LitString _) -> true
  Lit (LitChar _) -> true
  Lit (LitBoolean _) -> true
  _ -> false

materialize :: TypeEnv -> BuilderState -> NeutralExpr
materialize env st =
  let
    entries = Map.toUnfoldable st.fields :: Array (Tuple String NeutralExpr)
    props = map (\(Tuple k v) -> Prop k v) entries
    litExpr = NeutralExpr (Lit (LitRecord props))
    mbRecordType = case st.resultType of
      Just ty@(Record row) | Just rowFields <- closedRowFields row ->
        let
          vis = visibleRecordFields rowFields
          rowKeys = Set.fromFoldable (map fst vis)
          stateKeys = Map.keys st.fields
        in
          if rowKeys == stateKeys then Just ty else synthesizeRecordType env entries
      _ -> synthesizeRecordType env entries
  in
    case mbRecordType of
      Just ty -> NeutralExpr (Typed ty litExpr)
      Nothing -> litExpr

synthesizeRecordType :: TypeEnv -> Array (Tuple String NeutralExpr) -> Maybe ExprType
synthesizeRecordType env entries =
  let
    fieldTypes = map (\(Tuple k v) -> Tuple k (fromMaybe Any (lookupExprType env v))) entries
  in
    Just (Record (Row fieldTypes Nothing))

withResultType :: Maybe ExprType -> BuilderState -> BuilderState
withResultType mbTy st = case mbTy of
  Just ty@(Record row) | Just _ <- closedRowFields row -> st { resultType = Just ty }
  _ -> st

wrapPrefix :: Array PrefixBind -> NeutralExpr -> NeutralExpr
wrapPrefix prefix body = foldr (\b acc -> NeutralExpr (Let b.ident b.level b.value acc)) body prefix

-- Check that `lvl` is used linearly (once) and directly as the record input of
-- a fusible builder operation along the strict evaluation spine of `body`.
canDeferBuilder :: Level -> NeutralExpr -> Boolean
canDeferBuilder lvl body = occurrences lvl body == 1 && checkConsumer false lvl body

checkConsumer :: Boolean -> Level -> NeutralExpr -> Boolean
checkConsumer underOp lvl expr@(NeutralExpr syn) = case syn of
  Local _ l | l == lvl -> underOp
  Typed _ inner -> checkConsumer underOp lvl inner
  TypeApp inner _ -> checkConsumer underOp lvl inner
  Let _ l2 rhs body
    | l2 == lvl -> occurrences lvl rhs == 1 && checkConsumer underOp lvl rhs
    | occurrences lvl rhs == 0 -> checkConsumer underOp lvl body
    | occurrences lvl body == 0 -> occurrences lvl rhs == 1 && checkConsumer underOp lvl rhs
    | otherwise -> false
  App fn args | Just (Tuple _ l2) <- singleAbsParam fn, [ arg ] <- NEA.toArray args ->
    case stripAbsBody fn of
      Just absBody
        | l2 /= lvl && occurrences lvl absBody == 0 && occurrences lvl arg == 1 ->
            checkConsumer underOp lvl arg
      _ -> checkCallConsumer lvl expr
  _ -> checkCallConsumer lvl expr

checkCallConsumer :: Level -> NeutralExpr -> Boolean
checkCallConsumer lvl expr = case collectSpine expr of
  Tuple head args -> case qualifiedTarget head, args of
    Just { mod, name }, [ labelExpr, valExpr, recExpr ]
      | ((mod == "Record.Builder" && name == "unsafeInsert")
          || (mod == "Record.Unsafe" && name == "unsafeSet")
          || (mod == "Record.Builder" && name == "unsafeModify"))
      , Just _ <- stringLiteral labelExpr
      , occurrences lvl valExpr == 0 ->
          checkConsumer true lvl recExpr
    Just { mod, name }, [ labelExpr, recExpr ]
      | (mod == "Record.Builder" || mod == "Record.Unsafe") && name == "unsafeDelete"
      , Just _ <- stringLiteral labelExpr ->
          checkConsumer true lvl recExpr
    Just { mod: "Record.Builder", name: "unsafeRename" }, [ fromExpr, toExpr, recExpr ]
      | Just _ <- stringLiteral fromExpr
      , Just _ <- stringLiteral toExpr ->
          checkConsumer true lvl recExpr
    Just { mod: "Record.Unsafe.Union", name }, [ l, r ]
      | name == "unsafeUnionFn" || name == "_unsafeUnionFn" ->
      (occurrences lvl l == 0 && checkConsumer true lvl r)
        || (occurrences lvl r == 0 && checkConsumer true lvl l)
    _, _ -> false

anyLevelUsed :: PendingBuilders -> NeutralExpr -> Boolean
anyLevelUsed pending expr
  | Map.isEmpty pending = false
  | otherwise = Array.any (\lvl -> occurrences lvl expr > 0) (Set.toUnfoldable (Map.keys pending) :: Array Level)

-- ---- AST & Type Helpers ----

collectSpine :: NeutralExpr -> Tuple NeutralExpr (Array NeutralExpr)
collectSpine = go []
  where
  go acc expr@(NeutralExpr syn) = case syn of
    Typed _ inner -> case inner of
      NeutralExpr (App _ _) -> go acc inner
      NeutralExpr (UncurriedApp _ _) -> go acc inner
      NeutralExpr (Typed _ _) -> go acc inner
      NeutralExpr (TypeApp _ _) -> go acc inner
      _ -> Tuple expr acc
    TypeApp inner _ -> go acc inner
    App fn args -> go (NEA.toArray args <> acc) fn
    UncurriedApp fn args -> go (args <> acc) fn
    _ -> Tuple expr acc

qualifiedTarget :: NeutralExpr -> Maybe { mod :: String, name :: String }
qualifiedTarget expr = case stripSyntax expr of
  Var (Qualified (Just (ModuleName mod)) (Ident name)) -> Just { mod, name }
  _ -> Nothing

stringLiteral :: NeutralExpr -> Maybe String
stringLiteral expr = case stripSyntax expr of
  Lit (LitString s) -> Just s
  _ -> Nothing

stripSyntax :: NeutralExpr -> BackendSyntax NeutralExpr
stripSyntax (NeutralExpr syn) = case syn of
  Typed _ inner -> stripSyntax inner
  TypeApp inner _ -> stripSyntax inner
  _ -> syn

singleAbsParam :: NeutralExpr -> Maybe (Tuple (Maybe Ident) Level)
singleAbsParam expr = case stripSyntax expr of
  Abs params _ -> case NEA.toArray params of
    [ param ] -> Just param
    _ -> Nothing
  _ -> Nothing

stripAbsBody :: NeutralExpr -> Maybe NeutralExpr
stripAbsBody expr = case stripSyntax expr of
  Abs _ body -> Just body
  _ -> Nothing

outerExprType :: NeutralExpr -> Maybe ExprType
outerExprType (NeutralExpr syn) = case syn of
  Typed ty _ -> Just ty
  _ -> Nothing

outerRecordType :: NeutralExpr -> Maybe ExprType
outerRecordType (NeutralExpr syn) = case syn of
  Typed ty@(Record row) _ | Just _ <- closedRowFields row -> Just ty
  Typed _ inner -> outerRecordType inner
  TypeApp inner _ -> outerRecordType inner
  _ -> Nothing

lookupExprType :: TypeEnv -> NeutralExpr -> Maybe ExprType
lookupExprType env (NeutralExpr syn) = case syn of
  Typed ty _ -> Just ty
  TypeApp inner _ -> lookupExprType env inner
  Local _ lvl -> Map.lookup lvl env
  Lit (LitInt _) -> Just Int
  Lit (LitNumber _) -> Just Number
  Lit (LitString _) -> Just String
  Lit (LitChar _) -> Just Char
  Lit (LitBoolean _) -> Just Boolean
  Lit (LitRecord props) ->
    Just (Record (Row (map (\(Prop k v) -> Tuple k (fromMaybe Any (lookupExprType env v))) props) Nothing))
  App fn args ->
    lookupExprType env fn >>= \fnTy -> applyFuncTypes fnTy (NEA.length args)
  UncurriedApp fn args ->
    lookupExprType env fn >>= \fnTy -> applyFuncTypes fnTy (Array.length args)
  _ -> Nothing

applyFuncTypes :: ExprType -> Int -> Maybe ExprType
applyFuncTypes ty n
  | n <= 0 = Just ty
  | otherwise = case peelForAllConstrained ty of
      Func params ret ->
        let k = Array.length params
        in if k <= n then applyFuncTypes ret (n - k)
           else Just (Func (Array.drop n params) ret)
      _ -> Nothing

recordLocalType :: TypeEnv -> Level -> NeutralExpr -> TypeEnv
recordLocalType env lvl rhs = case lookupExprType env rhs of
  Just ty -> Map.insert lvl ty env
  Nothing -> env

flattenFuncParams :: ExprType -> { params :: Array ExprType, ret :: ExprType }
flattenFuncParams ty = case peelForAllConstrained ty of
  Func ps ret ->
    let rest = flattenFuncParams ret
    in { params: ps <> rest.params, ret: rest.ret }
  other -> { params: [], ret: other }

bindFuncParamTypes :: ExprType -> NeutralExpr -> TypeEnv -> TypeEnv
bindFuncParamTypes ty expr env = case stripSyntax expr of
  Abs params body ->
    let
      flat = flattenFuncParams ty
      paramList = NEA.toArray params
      pairs = Array.zip paramList flat.params
      env' = foldl (\m (Tuple (Tuple _ lvl) pTy) -> Map.insert lvl pTy m) env pairs
      remaining = Array.drop (Array.length paramList) flat.params
      nextTy = if Array.null remaining then flat.ret else Func remaining flat.ret
    in
      bindFuncParamTypes nextTy body env'
  UncurriedAbs params _ ->
    let
      flat = flattenFuncParams ty
      pairs = Array.zip params flat.params
    in
      foldl (\m (Tuple (Tuple _ lvl) pTy) -> Map.insert lvl pTy m) env pairs
  _ -> env

peelForAllConstrained :: ExprType -> ExprType
peelForAllConstrained = case _ of
  ForAll _ body -> peelForAllConstrained body
  ConstrainedType _ body -> peelForAllConstrained body
  other -> other
