-- | General NeutralExpr normalization pass that lowers residual synchronous
-- | `ST` / `Effect` monadic primitives (`bind_`, `bindE`, `pure_`, `pureE`,
-- | `Control.Bind.bind` on `bindST`/`bindEffect`, `Control.Applicative.pure` on
-- | `applicativeST`/`applicativeEffect`, `STRef` `newImpl`/`read`/`write`) and
-- | `Partial.Unsafe._unsafePartial (\_ -> body)` when PBO's rewrite budget
-- | leaves them un-lowered inside large functions.
-- |
-- | Every rewrite preserves exact strict evaluation order by keeping non-inert
-- | operand evaluations outside `EffectDefer`.
module Gopurs.Opt.Effects.ResidualEffectBind
  ( optimize
  ) where

import Prelude

import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Effect (Effect)
import Effect.Ref (Ref)
import Effect.Ref as Ref
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Opt.Effects.ImmediateApplications.Scope (maximumLevel, occurrences)
import Gopurs.Opt.IrSyntax (isLeafSyntax, strip)
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendEffect(..), BackendSyntax(..), Level(..))

data KnownVal
  = KnownBindST
  | KnownBindEffect
  | KnownApplicativeST
  | KnownApplicativeEffect
  | KnownBindFn
  | KnownPureFn
  | KnownBindPartial NeutralExpr
  | KnownOrdInt
  | KnownOrdIntCompare
  | KnownPureAlias (Maybe Ident) Level
  | KnownEffectWrap (Maybe Ident) Level NeutralExpr
  | KnownPartialThunk NeutralExpr
  | KnownDeadDict

type Env = Map Level KnownVal

optimize :: BackendModule -> BackendModule
optimize mod = mod
  { bindings = map
      (\group -> group
        { bindings = map
            (\(Tuple name expr) ->
              Tuple name (unsafePerformEffect do
                if not (needsPass expr) then pure expr
                else do
                  levelRef <- Ref.new (maximumLevel expr + 1)
                  rewrite levelRef Map.empty expr))
            group.bindings
        })
      mod.bindings
  }

-- Fast O(N) pre-scan so modules without residual monadic binds or
-- `_unsafePartial` incur near-zero overhead.
needsPass :: NeutralExpr -> Boolean
needsPass (NeutralExpr syn) = case syn of
  Var (Qualified (Just (ModuleName m)) (Ident n)) ->
    (m == "Control.Monad.ST.Internal" && (n == "bind_" || n == "pure_" || n == "bindST" || n == "applicativeST"))
      || (m == "Effect" && (n == "bindE" || n == "pureE" || n == "bindEffect" || n == "applicativeEffect"))
      || (m == "Partial.Unsafe" && n == "_unsafePartial")
  _ -> Array.any needsPass (foldl Array.snoc [] syn)

allocLevel :: Ref Int -> Effect Level
allocLevel ref = do
  n <- Ref.read ref
  Ref.write (n + 1) ref
  pure (Level n)

rewrite :: Ref Int -> Env -> NeutralExpr -> Effect NeutralExpr
rewrite levelRef env original@(NeutralExpr syn) = case syn of
  Local _ lvl -> case Map.lookup lvl env of
    Just (KnownPureAlias srcIdent srcLvl) -> pure (NeutralExpr (Local srcIdent srcLvl))
    _ -> pure original

  _ | isLeafSyntax syn -> pure original

  Typed ty inner -> do
    inner' <- rewrite levelRef env inner
    pure (NeutralExpr (Typed ty inner'))

  Let mbIdent lvl rhs body -> do
    rhs' <- rewrite levelRef env rhs
    let
      mbKnown = case classifyKnown env rhs' of
        Just k -> Just k
        Nothing -> case strip rhs' of
          Local srcIdent srcLvl | occurrences lvl body >= 1 ->
            -- Transparently forward local copy chains while preserving the
            -- original binder's `(Maybe Ident, Level)` identity.
            case Map.lookup srcLvl env of
              Just k -> Just k
              Nothing -> Just (KnownPureAlias srcIdent srcLvl)
          App _ _ ->
            let Tuple h as = collectSpine rhs'
            in case classifyKnown env h, as of
              Just KnownBindFn, [ act ]
                | occurrences lvl body == 1 && (isInert act || isImmediateAppHead lvl body) ->
                    Just (KnownBindPartial act)
              _, _ ->
                if isPureDictExpr rhs' then Just KnownDeadDict else Nothing
          Abs params thunkBody | NEA.length params == 1 ->
            let Tuple _ pLvl = NEA.head params
            in if occurrences pLvl thunkBody == 0 && occurrences lvl body == 1 && onlyUsedAsUnsafePartialArg lvl body then
              Just (KnownPartialThunk thunkBody)
            else case matchEffectWrap pLvl thunkBody of
              Just { resIdent, resLvl, cont } | occurrences lvl body == 1 ->
                Just (KnownEffectWrap resIdent resLvl cont)
              _ -> Nothing
          _ ->
            if isPureDictExpr rhs' then Just KnownDeadDict else Nothing
      env' = case mbKnown of
        Just k -> Map.insert lvl k env
        Nothing -> Map.delete lvl env
    body' <- rewrite levelRef env' body
    if occurrences lvl body' == 0 && isPureDropable mbKnown rhs' then
      pure body'
    else
      case strip body' of
        EffectBind resIdent resLvl act cont
          | isLocalLevel lvl act
          , occurrences lvl cont == 0 ->
              collapseLetIntoBind mbIdent lvl rhs' body' resIdent resLvl cont false
        EffectDefer innerDefer -> case strip innerDefer of
          EffectBind resIdent resLvl act cont
            | isLocalLevel lvl act
            , occurrences lvl cont == 0 ->
                collapseLetIntoBind mbIdent lvl rhs' body' resIdent resLvl cont true
          _ ->
            pure (NeutralExpr (Let mbIdent lvl rhs' body'))
        _ ->
          pure (NeutralExpr (Let mbIdent lvl rhs' body'))
    where
    collapseLetIntoBind mId l r b resIdent resLvl cont wrapDefer =
      let
        peeled = peelLeadingLets r
        finish eff =
          let bound = buildEffectBind resIdent resLvl eff cont
          in wrapLets peeled.lets (if wrapDefer then NeutralExpr (EffectDefer bound) else bound)
      in case strip peeled.inner of
        EffectDefer innerEff | isEffectBody innerEff ->
          pure (finish innerEff)
        _ -> case lowerDirectSTRefPrim peeled.inner of
          Just prim -> case prim of
            NeutralExpr (PrimEffect (EffectRefNew initVal)) | not (isInert initVal) -> do
              vLvl <- allocLevel levelRef
              let vIdent = Just (Ident "__refInit")
              pure (wrapLets peeled.lets (NeutralExpr (Let vIdent vLvl initVal
                (let bound = buildEffectBind resIdent resLvl (NeutralExpr (PrimEffect (EffectRefNew (NeutralExpr (Local vIdent vLvl))))) cont
                 in if wrapDefer then NeutralExpr (EffectDefer bound) else bound))))
            NeutralExpr (PrimEffect (EffectRefWrite refExpr valExpr)) | not (isInert refExpr) || not (isInert valExpr) -> do
              vLvl <- allocLevel levelRef
              rLvl <- allocLevel levelRef
              let
                vIdent = Just (Ident "__refVal")
                rIdent = Just (Ident "__refRef")
              pure (wrapLets peeled.lets (NeutralExpr (Let vIdent vLvl valExpr
                (NeutralExpr (Let rIdent rLvl refExpr
                  (let bound = buildEffectBind resIdent resLvl (NeutralExpr (PrimEffect (EffectRefWrite (NeutralExpr (Local rIdent rLvl)) (NeutralExpr (Local vIdent vLvl))))) cont
                   in if wrapDefer then NeutralExpr (EffectDefer bound) else bound))))))
            _ -> pure (finish prim)
          Nothing ->
            pure (NeutralExpr (Let mId l r b))

  LetRec lvl binds body -> do
    let env' = Map.delete lvl env
    binds' <- traverse (\(Tuple id e) -> Tuple id <$> rewrite levelRef env' e) binds
    body' <- rewrite levelRef env' body
    pure (NeutralExpr (LetRec lvl binds' body'))

  Abs params body -> do
    let env' = foldl (\m (Tuple _ l) -> Map.delete l m) env params
    body' <- rewrite levelRef env' body
    pure (NeutralExpr (Abs params body'))

  UncurriedAbs params body -> do
    let env' = foldl (\m (Tuple _ l) -> Map.delete l m) env params
    body' <- rewrite levelRef env' body
    pure (NeutralExpr (UncurriedAbs params body'))

  UncurriedEffectAbs params body -> do
    let env' = foldl (\m (Tuple _ l) -> Map.delete l m) env params
    body' <- rewrite levelRef env' body
    pure (NeutralExpr (UncurriedEffectAbs params body'))

  EffectBind mbIdent lvl act cont -> do
    act' <- rewrite levelRef env act
    let env' = Map.delete lvl env
    cont' <- rewrite levelRef env' cont
    pure (buildEffectBind mbIdent lvl act' cont')

  _ -> do
    children <- traverse (rewrite levelRef env) syn
    let rebuilt = NeutralExpr children
    case children of
      App _ _ -> tryLowerApp levelRef env rebuilt
      _ -> pure rebuilt

classifyKnown :: Env -> NeutralExpr -> Maybe KnownVal
classifyKnown env expr = case strip expr of
  Var (Qualified (Just (ModuleName m)) (Ident n)) -> case m, n of
    "Control.Monad.ST.Internal", "bindST" -> Just KnownBindST
    "Control.Monad.ST.Internal", "applicativeST" -> Just KnownApplicativeST
    "Control.Monad.ST.Internal", "bind_" -> Just KnownBindFn
    "Control.Monad.ST.Internal", "pure_" -> Just KnownPureFn
    "Effect", "bindEffect" -> Just KnownBindEffect
    "Effect", "applicativeEffect" -> Just KnownApplicativeEffect
    "Effect", "bindE" -> Just KnownBindFn
    "Effect", "pureE" -> Just KnownPureFn
    "Data.Ord", "ordInt" -> Just KnownOrdInt
    _, _ -> Nothing
  Local _ lvl -> Map.lookup lvl env
  Accessor obj acc -> case classifyKnown env obj, acc of
    Just KnownBindST, GetProp "bind" -> Just KnownBindFn
    Just KnownBindST, GetCtorField (Qualified (Just (ModuleName "Control.Bind")) _) _ _ (Ident "Bind") _ 1 -> Just KnownBindFn
    Just KnownBindEffect, GetProp "bind" -> Just KnownBindFn
    Just KnownBindEffect, GetCtorField (Qualified (Just (ModuleName "Control.Bind")) _) _ _ (Ident "Bind") _ 1 -> Just KnownBindFn
    Just KnownApplicativeST, GetProp "pure" -> Just KnownPureFn
    Just KnownApplicativeST, GetCtorField (Qualified (Just (ModuleName "Control.Applicative")) _) _ _ (Ident "Applicative") _ 1 -> Just KnownPureFn
    Just KnownApplicativeEffect, GetProp "pure" -> Just KnownPureFn
    Just KnownApplicativeEffect, GetCtorField (Qualified (Just (ModuleName "Control.Applicative")) _) _ _ (Ident "Applicative") _ 1 -> Just KnownPureFn
    Just KnownOrdInt, GetProp "compare" -> Just KnownOrdIntCompare
    Just KnownOrdInt, GetCtorField (Qualified (Just (ModuleName "Data.Ord")) _) _ _ (Ident "Ord") _ 1 -> Just KnownOrdIntCompare
    _, _ -> Nothing
  App _ _ ->
    let Tuple head args = collectSpine expr
    in case strip head, args of
      Var (Qualified (Just (ModuleName "Control.Bind")) (Ident "bind")), [ dict ] ->
        case classifyKnown env dict of
          Just KnownBindST -> Just KnownBindFn
          Just KnownBindEffect -> Just KnownBindFn
          _ -> Nothing
      Var (Qualified (Just (ModuleName "Control.Applicative")) (Ident "pure")), [ dict ] ->
        case classifyKnown env dict of
          Just KnownApplicativeST -> Just KnownPureFn
          Just KnownApplicativeEffect -> Just KnownPureFn
          _ -> Nothing
      Var (Qualified (Just (ModuleName "Data.Ord")) (Ident "compare")), [ dict ] ->
        case classifyKnown env dict of
          Just KnownOrdInt -> Just KnownOrdIntCompare
          _ -> Nothing
      _, _ -> Nothing
  _ -> Nothing

isImmediateAppHead :: Level -> NeutralExpr -> Boolean
isImmediateAppHead target expr = case strip expr of
  App fn _ -> case strip fn of
    Local _ lvl -> lvl == target
    _ -> false
  _ -> false

isPureDictExpr :: NeutralExpr -> Boolean
isPureDictExpr e = case strip e of
  Var (Qualified (Just (ModuleName m)) (Ident n)) -> case m, n of
    "Data.Eq", _ | n == "eqInt" || n == "eqNumber" || n == "eqString" || n == "eqBoolean" || n == "eqChar" || n == "eq" -> true
    "Data.Ord", _ | n == "ordInt" || n == "ordNumber" || n == "ordString" || n == "ordBoolean" || n == "ordChar" || n == "compare" -> true
    "Data.Semiring", _ | n == "semiringInt" || n == "semiringNumber" || n == "add" || n == "mul" -> true
    "Data.Ring", _ | n == "ringInt" || n == "ringNumber" || n == "sub" -> true
    "Data.EuclideanRing", _ | n == "euclideanRingInt" || n == "euclideanRingNumber" -> true
    "Data.HeytingAlgebra", _ | n == "heytingAlgebraBoolean" -> true
    "Data.Semigroup", _ | n == "semigroupString" -> true
    "Control.Monad.ST.Internal", _ | n == "bindST" || n == "applicativeST" || n == "applyST" || n == "functorST" || n == "monadST" -> true
    "Effect", _ | n == "bindEffect" || n == "applicativeEffect" || n == "applyEffect" || n == "functorEffect" || n == "monadEffect" -> true
    "Control.Bind", "bind" -> true
    "Control.Applicative", "pure" -> true
    _, _ -> false
  Local _ _ -> true
  Accessor inner _ -> isPureDictExpr inner
  _ -> false

isPureDropable :: Maybe KnownVal -> NeutralExpr -> Boolean
isPureDropable mbKnown rhs = case mbKnown of
  Just (KnownPartialThunk _) -> true
  Just (KnownEffectWrap _ _ _) -> true
  Just (KnownBindPartial _) -> true
  Just (KnownPureAlias _ _) -> true
  Just KnownDeadDict -> true
  Just _ -> isPureDictExpr rhs
  Nothing -> false

matchEffectWrap :: Level -> NeutralExpr -> Maybe { resIdent :: Maybe Ident, resLvl :: Level, cont :: NeutralExpr }
matchEffectWrap paramLvl body = case strip body of
  EffectDefer inner -> matchBind inner
  _ -> matchBind body
  where
  matchBind e = case strip e of
    EffectBind resIdent resLvl act cont
      | isLocalLevel paramLvl act && occurrences paramLvl cont == 0 ->
          Just { resIdent, resLvl, cont }
    _ -> Nothing

onlyUsedAsUnsafePartialArg :: Level -> NeutralExpr -> Boolean
onlyUsedAsUnsafePartialArg target = go
  where
  go (NeutralExpr syn) = case syn of
    Local _ lvl -> lvl /= target
    App fn args -> case strip fn, NEA.toArray args of
      Var (Qualified (Just (ModuleName "Partial.Unsafe")) (Ident "_unsafePartial")), [ arg ] ->
        case strip arg of
          Local _ lvl | lvl == target -> true
          _ -> go arg
      _, _ -> go fn && Array.all go (NEA.toArray args)
    _ -> Array.all go (foldl Array.snoc [] syn)

collectSpine :: NeutralExpr -> Tuple NeutralExpr (Array NeutralExpr)
collectSpine expr = case strip expr of
  App fn args ->
    let Tuple h as = collectSpine fn
    in Tuple h (as <> NEA.toArray args)
  _ -> Tuple expr []

reapply :: NeutralExpr -> Array NeutralExpr -> NeutralExpr
reapply base extra = case NEA.fromArray extra of
  Nothing -> base
  Just ne -> NeutralExpr (App base ne)

isInert :: NeutralExpr -> Boolean
isInert expr = case strip expr of
  Local _ _ -> true
  Var _ -> true
  Lit (LitInt _) -> true
  Lit (LitNumber _) -> true
  Lit (LitString _) -> true
  Lit (LitChar _) -> true
  Lit (LitBoolean _) -> true
  EffectDefer _ -> true
  EffectBind _ _ _ _ -> true
  EffectPure _ -> true
  PrimEffect _ -> true
  UncurriedEffectApp _ _ -> true
  _ -> false

isEffectBody :: NeutralExpr -> Boolean
isEffectBody expr = case strip expr of
  EffectBind _ _ _ _ -> true
  EffectPure _ -> true
  PrimEffect _ -> true
  UncurriedEffectApp _ _ -> true
  Let _ _ _ body -> isEffectBody body
  _ -> false

-- Peel leading `Let`s wrapping an `EffectDefer` of a known effect body.
peelLeadingLets :: NeutralExpr -> { lets :: Array { ident :: Maybe Ident, lvl :: Level, rhs :: NeutralExpr }, inner :: NeutralExpr }
peelLeadingLets = go []
  where
  go acc expr = case strip expr of
    Let mbIdent lvl rhs body -> go (Array.snoc acc { ident: mbIdent, lvl, rhs }) body
    _ -> { lets: acc, inner: expr }

wrapLets :: Array { ident :: Maybe Ident, lvl :: Level, rhs :: NeutralExpr } -> NeutralExpr -> NeutralExpr
wrapLets lets body =
  Array.foldr (\l acc -> NeutralExpr (Let l.ident l.lvl l.rhs acc)) body lets

unwrapDeferIfEffect :: NeutralExpr -> NeutralExpr
unwrapDeferIfEffect expr = case strip expr of
  EffectDefer inner | isEffectBody inner -> inner
  _ -> expr

unwrapContDefer :: NeutralExpr -> NeutralExpr
unwrapContDefer expr = case go expr of
  Just unwrapped -> unwrapped
  Nothing -> expr
  where
  go e = case strip e of
    EffectDefer inner | isEffectBody inner -> Just inner
    Let mbIdent lvl rhs body -> map (\body' -> NeutralExpr (Let mbIdent lvl rhs body')) (go body)
    _ -> Nothing

isLocalLevel :: Level -> NeutralExpr -> Boolean
isLocalLevel target expr = case strip expr of
  Local _ lvl -> lvl == target
  _ -> false

lowerDirectSTRefPrim :: NeutralExpr -> Maybe NeutralExpr
lowerDirectSTRefPrim expr =
  let Tuple head args = collectSpine expr
  in case strip head, args of
    Var (Qualified (Just (ModuleName "Control.Monad.ST.Internal")) (Ident "newImpl")), [ initVal ] ->
      Just (NeutralExpr (PrimEffect (EffectRefNew initVal)))
    Var (Qualified (Just (ModuleName "Control.Monad.ST.Internal")) (Ident "read")), [ refExpr ] ->
      Just (NeutralExpr (PrimEffect (EffectRefRead refExpr)))
    Var (Qualified (Just (ModuleName "Control.Monad.ST.Internal")) (Ident "write")), [ valExpr, refExpr ] ->
      Just (NeutralExpr (PrimEffect (EffectRefWrite refExpr valExpr)))
    _, _ -> Nothing

buildEffectBind :: Maybe Ident -> Level -> NeutralExpr -> NeutralExpr -> NeutralExpr
buildEffectBind mbIdent lvl act cont =
  let
    actUnwrapped = case lowerDirectSTRefPrim act of
      Just prim -> prim
      Nothing -> unwrapDeferIfEffect act
    contUnwrapped = unwrapContDefer cont
  in
    NeutralExpr (EffectBind mbIdent lvl actUnwrapped contUnwrapped)

splitAbs1 :: NeutralExpr -> Maybe { ident :: Maybe Ident, lvl :: Level, body :: NeutralExpr }
splitAbs1 expr = case strip expr of
  Abs params body ->
    let
      Tuple ident lvl = NEA.head params
      restBody = case NEA.fromArray (NEA.tail params) of
        Nothing -> body
        Just rest -> NeutralExpr (Abs rest body)
    in Just { ident, lvl, body: restBody }
  _ -> Nothing

tryLowerApp :: Ref Int -> Env -> NeutralExpr -> Effect NeutralExpr
tryLowerApp levelRef env original =
  let
    Tuple head args = collectSpine original
    lowerBind act k rest = case splitAbs1 k of
      Nothing -> pure original
      Just { ident, lvl, body } -> do
        let peeled = peelLeadingLets act
        base <- case strip peeled.inner of
          EffectDefer innerEff | isEffectBody innerEff ->
            pure (wrapLets peeled.lets (NeutralExpr (EffectDefer (buildEffectBind ident lvl innerEff body))))
          _ | Just prim <- lowerDirectSTRefPrim peeled.inner -> case prim of
            NeutralExpr (PrimEffect (EffectRefNew initVal)) | not (isInert initVal) -> do
              vLvl <- allocLevel levelRef
              let vIdent = Just (Ident "__refInit")
              pure (wrapLets peeled.lets (NeutralExpr (Let vIdent vLvl initVal
                (NeutralExpr (EffectDefer (buildEffectBind ident lvl (NeutralExpr (PrimEffect (EffectRefNew (NeutralExpr (Local vIdent vLvl))))) body))))))
            NeutralExpr (PrimEffect (EffectRefWrite refExpr valExpr)) | not (isInert refExpr) || not (isInert valExpr) -> do
              vLvl <- allocLevel levelRef
              rLvl <- allocLevel levelRef
              let
                vIdent = Just (Ident "__refVal")
                rIdent = Just (Ident "__refRef")
              pure (wrapLets peeled.lets (NeutralExpr (Let vIdent vLvl valExpr
                (NeutralExpr (Let rIdent rLvl refExpr
                  (NeutralExpr (EffectDefer (buildEffectBind ident lvl (NeutralExpr (PrimEffect (EffectRefWrite (NeutralExpr (Local rIdent rLvl)) (NeutralExpr (Local vIdent vLvl))))) body))))))))
            _ ->
              pure (wrapLets peeled.lets (NeutralExpr (EffectDefer (buildEffectBind ident lvl prim body))))
          _ | isInert peeled.inner ->
            pure (wrapLets peeled.lets (NeutralExpr (EffectDefer (buildEffectBind ident lvl peeled.inner body))))
          _ -> do
            actLvl <- allocLevel levelRef
            let
              actIdent = Just (Ident "__effAct")
              actLocal = NeutralExpr (Local actIdent actLvl)
            pure (wrapLets peeled.lets (NeutralExpr (Let actIdent actLvl peeled.inner (NeutralExpr (EffectDefer (buildEffectBind ident lvl actLocal body))))))
        pure (reapply base rest)
    lowerPure val rest = do
      base <-
        if isInert val then
          pure (NeutralExpr (EffectDefer (NeutralExpr (EffectPure val))))
        else do
          vLvl <- allocLevel levelRef
          let vIdent = Just (Ident "__effPure")
          pure (NeutralExpr (Let vIdent vLvl val (NeutralExpr (EffectDefer (NeutralExpr (EffectPure (NeutralExpr (Local vIdent vLvl))))))))
      pure (reapply base rest)
  in
    case classifyKnown env head, args of
      Just (KnownEffectWrap resIdent resLvl cont), _ | Array.length args >= 1 ->
        case Array.index args 0 of
          Just act -> lowerBind act (NeutralExpr (Abs (NEA.singleton (Tuple resIdent resLvl)) cont)) (Array.drop 1 args)
          Nothing -> pure original
      Just (KnownBindPartial act), _ | Array.length args >= 1 ->
        case Array.index args 0 of
          Just k -> lowerBind act k (Array.drop 1 args)
          Nothing -> pure original
      Just KnownBindFn, _ | Array.length args >= 2 ->
        case Array.index args 0, Array.index args 1 of
          Just act, Just k -> lowerBind act k (Array.drop 2 args)
          _, _ -> pure original
      Just KnownPureFn, _ | Array.length args >= 1 ->
        case Array.index args 0 of
          Just val -> lowerPure val (Array.drop 1 args)
          Nothing -> pure original
      Just KnownOrdIntCompare, _ | Array.length args >= 2 ->
        case Array.index args 0, Array.index args 1 of
          Just a, Just b ->
            let
              ordIntVar = NeutralExpr (Var (Qualified (Just (ModuleName "Data.Ord")) (Ident "ordInt")))
              cmpVar = NeutralExpr (Var (Qualified (Just (ModuleName "Data.Ord")) (Ident "compare")))
              base = NeutralExpr (App cmpVar (NEA.cons' ordIntVar [ a, b ]))
            in pure (reapply base (Array.drop 2 args))
          _, _ -> pure original
      _, _ -> case strip head, args of
        Var (Qualified (Just (ModuleName "Control.Bind")) (Ident "bind")), _ | Array.length args >= 3 ->
          case Array.index args 0, Array.index args 1, Array.index args 2 of
            Just dict, Just act, Just k -> case classifyKnown env dict of
              Just KnownBindST -> lowerBind act k (Array.drop 3 args)
              Just KnownBindEffect -> lowerBind act k (Array.drop 3 args)
              _ -> pure original
            _, _, _ -> pure original
        Var (Qualified (Just (ModuleName "Control.Applicative")) (Ident "pure")), _ | Array.length args >= 2 ->
          case Array.index args 0, Array.index args 1 of
            Just dict, Just val -> case classifyKnown env dict of
              Just KnownApplicativeST -> lowerPure val (Array.drop 2 args)
              Just KnownApplicativeEffect -> lowerPure val (Array.drop 2 args)
              _ -> pure original
            _, _ -> pure original
        Var (Qualified (Just (ModuleName "Partial.Unsafe")) (Ident "_unsafePartial")), _ | Array.length args >= 1 ->
          case Array.index args 0 of
            Just arg0 -> case strip arg0 of
              Local _ lvl | Just (KnownPartialThunk thunkBody) <- Map.lookup lvl env ->
                pure (reapply thunkBody (Array.drop 1 args))
              Abs params thunkBody | NEA.length params == 1 ->
                let Tuple _ pLvl = NEA.head params
                in if occurrences pLvl thunkBody == 0 then
                  pure (reapply thunkBody (Array.drop 1 args))
                else pure original
              _ -> pure original
            Nothing -> pure original
        _, _ -> pure original
