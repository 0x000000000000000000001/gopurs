module Gopurs.Opt.Calls.DominatedBranchCse
  ( optimize
  ) where

import Prelude

import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldl)
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.Tuple (Tuple(..))
import Gopurs.Opt.IrSyntax (annotation, strip, typed)
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (Ident(..), Literal(..), Prop(..))
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendOperator(..), BackendOperator2(..), BackendOperatorNum(..), BackendSyntax(..), Level(..), Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

-- | General dominated CSE for pure small `Branch` / `Update` call arguments
-- | (e.g. `if state.consumed then state { consumed = false } else state`
-- | repeated across nested `<|>` continuation lambdas in a single call).
-- |
-- | Soundness invariants:
-- |   1. Only hoists an argument `arg_i` that is ALREADY evaluated
-- |      unconditionally before the call (`App` / `UncurriedApp`). Zero
-- |      speculative work is introduced on paths that do not reach `arg_i`.
-- |   2. Only matches strictly pure, total, immutable expressions containing
-- |      solely `Local`, `Lit` scalars, `Accessor` (`GetProp` / `GetCtorField`),
-- |      `Update`, total `PrimOp` (no array indexing, division, modulo, or
-- |      floating-point ops), and `Branch` (no `Fail`), within a small size
-- |      bound (`<= 24` nodes).
-- |   3. Only substitutes dominated occurrences in later arguments `arg_{j > i}`
-- |      whose path does not shadow any De Bruijn `Level` referenced by `arg_i`,
-- |      preserving any `Typed` annotation at the replaced site.
-- |   4. Allocates a binding-globally-fresh `Level` (`maxLevel + 1`), preventing
-- |      any De Bruijn level collision.

type HoistedLet =
  { ident :: Maybe Ident
  , level :: Level
  , value :: NeutralExpr
  }

optimize :: BackendModule -> BackendModule
optimize mod =
  mod { bindings = map (\g -> g { bindings = map (\(Tuple id e) -> Tuple id (optimizeExpr e)) g.bindings }) mod.bindings }

optimizeExpr :: NeutralExpr -> NeutralExpr
optimizeExpr root = (go (maxLevel root + 1) root).expr
  where
  go :: Int -> NeutralExpr -> { nextLvl :: Int, expr :: NeutralExpr }
  go nextLvl expr@(NeutralExpr syn) = case syn of
    Typed ty inner ->
      let r = go nextLvl inner
      in { nextLvl: r.nextLvl, expr: NeutralExpr (Typed ty r.expr) }
    Syn.TypeApp inner ty ->
      let r = go nextLvl inner
      in { nextLvl: r.nextLvl, expr: NeutralExpr (Syn.TypeApp r.expr ty) }
    UncurriedApp fn args ->
      let
        rf = go nextLvl fn
        rArgs = hoistCallArgs go rf.nextLvl args
      in
        { nextLvl: rArgs.nextLvl
        , expr: wrapLets rArgs.lets (NeutralExpr (UncurriedApp rf.expr rArgs.args))
        }
    App fn args ->
      let
        rf = go nextLvl fn
        rArgs = hoistCallArgs go rf.nextLvl (NEA.toArray args)
      in
        case NEA.fromArray rArgs.args of
          Just nea ->
            { nextLvl: rArgs.nextLvl
            , expr: wrapLets rArgs.lets (NeutralExpr (App rf.expr nea))
            }
          Nothing ->
            { nextLvl: rf.nextLvl, expr }
    Abs ps body ->
      let r = go nextLvl body
      in { nextLvl: r.nextLvl, expr: NeutralExpr (Abs ps r.expr) }
    UncurriedAbs ps body ->
      let r = go nextLvl body
      in { nextLvl: r.nextLvl, expr: NeutralExpr (UncurriedAbs ps r.expr) }
    UncurriedEffectAbs ps body ->
      let r = go nextLvl body
      in { nextLvl: r.nextLvl, expr: NeutralExpr (UncurriedEffectAbs ps r.expr) }
    Let id lvl v b ->
      let
        rv = go nextLvl v
        rb = go rv.nextLvl b
      in { nextLvl: rb.nextLvl, expr: NeutralExpr (Let id lvl rv.expr rb.expr) }
    LetRec lvl bs b ->
      let
        rbs = foldl
          (\acc (Tuple k v) ->
            let r = go acc.nextLvl v
            in { nextLvl: r.nextLvl, bs: Array.snoc acc.bs (Tuple k r.expr) })
          { nextLvl, bs: [] }
          (NEA.toArray bs)
        rb = go rbs.nextLvl b
      in
        case NEA.fromArray rbs.bs of
          Just nea -> { nextLvl: rb.nextLvl, expr: NeutralExpr (LetRec lvl nea rb.expr) }
          Nothing -> { nextLvl: rb.nextLvl, expr }
    EffectBind id lvl v b ->
      let
        rv = go nextLvl v
        rb = go rv.nextLvl b
      in { nextLvl: rb.nextLvl, expr: NeutralExpr (EffectBind id lvl rv.expr rb.expr) }
    EffectPure inner ->
      let r = go nextLvl inner
      in { nextLvl: r.nextLvl, expr: NeutralExpr (EffectPure r.expr) }
    EffectDefer inner ->
      let r = go nextLvl inner
      in { nextLvl: r.nextLvl, expr: NeutralExpr (EffectDefer r.expr) }
    Branch ps def ->
      let
        rps = foldl
          (\acc (Pair c b) ->
            let
              rc = go acc.nextLvl c
              rb = go rc.nextLvl b
            in { nextLvl: rb.nextLvl, ps: Array.snoc acc.ps (Pair rc.expr rb.expr) })
          { nextLvl, ps: [] }
          (NEA.toArray ps)
        rd = go rps.nextLvl def
      in
        case NEA.fromArray rps.ps of
          Just nea -> { nextLvl: rd.nextLvl, expr: NeutralExpr (Branch nea rd.expr) }
          Nothing -> { nextLvl: rd.nextLvl, expr }
    _ ->
      { nextLvl, expr }

hoistCallArgs
  :: (Int -> NeutralExpr -> { nextLvl :: Int, expr :: NeutralExpr })
  -> Int
  -> Array NeutralExpr
  -> { nextLvl :: Int, lets :: Array HoistedLet, args :: Array NeutralExpr }
hoistCallArgs go lvl0 args0 = step { nextLvl: lvl0, lets: [], processed: [], remaining: args0 }
  where
  step { nextLvl, lets, processed, remaining } = case Array.uncons remaining of
    Nothing -> { nextLvl, lets, args: processed }
    Just { head: arg, tail: rest } ->
      let
        rArg = go nextLvl arg
        arg' = rArg.expr
      in
        if isCandidateCseExpr arg' && not (Array.null rest) then
          let
            freeLvls = collectFreeLevels arg'
            ident = Just (Ident ("__cse_" <> show rArg.nextLvl))
            freshLvl = Level rArg.nextLvl
            rawLocal = NeutralExpr (Local ident freshLvl)
            localRef = case annotation arg' of
              Just ty -> typed ty rawLocal
              Nothing -> rawLocal
            replaced = foldl
              (\acc x ->
                let rx = replaceDominated arg' freeLvls rawLocal localRef x
                in { changed: acc.changed || rx.changed, xs: Array.snoc acc.xs rx.expr })
              { changed: false, xs: [] }
              rest
          in
            if replaced.changed then
              step
                { nextLvl: rArg.nextLvl + 1
                , lets: Array.snoc lets { ident, level: freshLvl, value: arg' }
                , processed: Array.snoc processed localRef
                , remaining: replaced.xs
                }
            else
              step
                { nextLvl: rArg.nextLvl
                , lets
                , processed: Array.snoc processed arg'
                , remaining: rest
                }
        else
          step
            { nextLvl: rArg.nextLvl
            , lets
            , processed: Array.snoc processed arg'
            , remaining: rest
            }

wrapLets :: Array HoistedLet -> NeutralExpr -> NeutralExpr
wrapLets lets body =
  Array.foldr (\b acc -> NeutralExpr (Let b.ident b.level b.value acc)) body lets

-- Candidate: pure, total, small Branch or Update (no calls, no Fail, no Effects, no panicking ops).
isCandidateCseExpr :: NeutralExpr -> Boolean
isCandidateCseExpr expr = case strip expr of
  Branch _ _ -> check 24 expr >= 0
  Update _ _ -> check 24 expr >= 0
  _ -> false
  where
  check budget e
    | budget <= 0 = -1
    | otherwise = case strip e of
        Local _ _ -> budget - 1
        Lit (LitInt _) -> budget - 1
        Lit (LitBoolean _) -> budget - 1
        Lit (LitString _) -> budget - 1
        Lit (LitChar _) -> budget - 1
        Accessor inner acc -> case acc of
          GetProp _ -> check (budget - 1) inner
          GetCtorField _ _ _ _ _ _ -> check (budget - 1) inner
          _ -> -1
        Update inner ps ->
          let b1 = check (budget - 1) inner
          in foldl (\b (Prop _ v) -> if b < 0 then -1 else check b v) b1 ps
        PrimOp op -> case op of
          Op1 _ a -> check (budget - 1) a
          Op2 op2 a b -> case op2 of
            OpArrayIndex -> -1
            OpIntNum OpDivide -> -1
            OpIntNum OpMod -> -1
            OpNumberNum _ -> -1
            OpNumberOrd _ -> -1
            _ ->
              let b1 = check (budget - 1) a
              in if b1 < 0 then -1 else check b1 b
        Branch ps def ->
          let
            b1 = foldl
              (\b (Pair c v) ->
                if b < 0 then -1
                else
                  let bc = check b c
                  in if bc < 0 then -1 else check bc v)
              (budget - 1)
              (NEA.toArray ps)
          in if b1 < 0 then -1 else check b1 def
        _ -> -1

collectFreeLevels :: NeutralExpr -> Set Level
collectFreeLevels = go Set.empty
  where
  go acc expr = case strip expr of
    Local _ lvl -> Set.insert lvl acc
    Accessor inner _ -> go acc inner
    Update inner ps -> foldl (\s (Prop _ v) -> go s v) (go acc inner) ps
    PrimOp op -> case op of
      Op1 _ a -> go acc a
      Op2 _ a b -> go (go acc a) b
    Branch ps def ->
      let s1 = foldl (\s (Pair c v) -> go (go s c) v) acc (NEA.toArray ps)
      in go s1 def
    _ -> acc

-- Exact structural equality ignoring `Typed` / `TypeApp` wrappers and binder display names.
exactPureEq :: NeutralExpr -> NeutralExpr -> Boolean
exactPureEq a b = case strip a, strip b of
  Local _ l1, Local _ l2 -> l1 == l2
  Lit l1, Lit l2 -> case l1, l2 of
    LitInt x, LitInt y -> x == y
    LitBoolean x, LitBoolean y -> x == y
    LitString x, LitString y -> x == y
    LitChar x, LitChar y -> x == y
    _, _ -> false
  Accessor i1 a1, Accessor i2 a2 -> a1 == a2 && exactPureEq i1 i2
  Update i1 p1, Update i2 p2 ->
    exactPureEq i1 i2
      && Array.length p1 == Array.length p2
      && Array.all (\(Tuple (Prop k1 v1) (Prop k2 v2)) -> k1 == k2 && exactPureEq v1 v2) (Array.zip p1 p2)
  PrimOp o1, PrimOp o2 -> case o1, o2 of
    Op1 u1 x1, Op1 u2 x2 -> u1 == u2 && exactPureEq x1 x2
    Op2 u1 x1 y1, Op2 u2 x2 y2 -> u1 == u2 && exactPureEq x1 x2 && exactPureEq y1 y2
    _, _ -> false
  Branch ps1 d1, Branch ps2 d2 ->
    let
      a1 = NEA.toArray ps1
      a2 = NEA.toArray ps2
    in
      Array.length a1 == Array.length a2
        && exactPureEq d1 d2
        && Array.all (\(Tuple (Pair c1 v1) (Pair c2 v2)) -> exactPureEq c1 c2 && exactPureEq v1 v2) (Array.zip a1 a2)
  _, _ -> false

replaceDominated
  :: NeutralExpr
  -> Set Level
  -> NeutralExpr
  -> NeutralExpr
  -> NeutralExpr
  -> { changed :: Boolean, expr :: NeutralExpr }
replaceDominated target freeLvls rawLocal defaultReplacement = go
  where
  shadows lvl = Set.member lvl freeLvls
  go expr@(NeutralExpr syn) =
    if exactPureEq expr target then
      let
        repl = case annotation expr of
          Just ty -> typed ty rawLocal
          Nothing -> defaultReplacement
      in { changed: true, expr: repl }
    else case syn of
      Typed ty inner ->
        let r = go inner
        in { changed: r.changed, expr: NeutralExpr (Typed ty r.expr) }
      Syn.TypeApp inner ty ->
        let r = go inner
        in { changed: r.changed, expr: NeutralExpr (Syn.TypeApp r.expr ty) }
      Abs ps body ->
        if Array.any (\(Tuple _ l) -> shadows l) (NEA.toArray ps) then { changed: false, expr }
        else
          let r = go body
          in { changed: r.changed, expr: NeutralExpr (Abs ps r.expr) }
      UncurriedAbs ps body ->
        if Array.any (\(Tuple _ l) -> shadows l) ps then { changed: false, expr }
        else
          let r = go body
          in { changed: r.changed, expr: NeutralExpr (UncurriedAbs ps r.expr) }
      UncurriedEffectAbs ps body ->
        if Array.any (\(Tuple _ l) -> shadows l) ps then { changed: false, expr }
        else
          let r = go body
          in { changed: r.changed, expr: NeutralExpr (UncurriedEffectAbs ps r.expr) }
      Let id lvl v b ->
        let
          rv = go v
          rb = if shadows lvl then { changed: false, expr: b } else go b
        in { changed: rv.changed || rb.changed, expr: NeutralExpr (Let id lvl rv.expr rb.expr) }
      LetRec lvl bs b ->
        if shadows lvl then { changed: false, expr }
        else
          let
            rbs = foldl
              (\acc (Tuple k v) ->
                let r = go v
                in { changed: acc.changed || r.changed, xs: Array.snoc acc.xs (Tuple k r.expr) })
              { changed: false, xs: [] }
              (NEA.toArray bs)
            rb = go b
          in
            case NEA.fromArray rbs.xs of
              Just nea -> { changed: rbs.changed || rb.changed, expr: NeutralExpr (LetRec lvl nea rb.expr) }
              Nothing -> { changed: false, expr }
      EffectBind id lvl v b ->
        let
          rv = go v
          rb = if shadows lvl then { changed: false, expr: b } else go b
        in { changed: rv.changed || rb.changed, expr: NeutralExpr (EffectBind id lvl rv.expr rb.expr) }
      App fn args ->
        let
          rf = go fn
          ra = foldl
            (\acc x ->
              let r = go x
              in { changed: acc.changed || r.changed, xs: Array.snoc acc.xs r.expr })
            { changed: false, xs: [] }
            (NEA.toArray args)
        in
          case NEA.fromArray ra.xs of
            Just nea -> { changed: rf.changed || ra.changed, expr: NeutralExpr (App rf.expr nea) }
            Nothing -> { changed: false, expr }
      UncurriedApp fn args ->
        let
          rf = go fn
          ra = foldl
            (\acc x ->
              let r = go x
              in { changed: acc.changed || r.changed, xs: Array.snoc acc.xs r.expr })
            { changed: false, xs: [] }
            args
        in { changed: rf.changed || ra.changed, expr: NeutralExpr (UncurriedApp rf.expr ra.xs) }
      Branch ps def ->
        let
          rps = foldl
            (\acc (Pair c b) ->
              let
                rc = go c
                rb = go b
              in { changed: acc.changed || rc.changed || rb.changed, xs: Array.snoc acc.xs (Pair rc.expr rb.expr) })
            { changed: false, xs: [] }
            (NEA.toArray ps)
          rd = go def
        in
          case NEA.fromArray rps.xs of
            Just nea -> { changed: rps.changed || rd.changed, expr: NeutralExpr (Branch nea rd.expr) }
            Nothing -> { changed: false, expr }
      EffectPure inner ->
        let r = go inner
        in { changed: r.changed, expr: NeutralExpr (EffectPure r.expr) }
      EffectDefer inner ->
        let r = go inner
        in { changed: r.changed, expr: NeutralExpr (EffectDefer r.expr) }
      CtorSaturated q ct ty tag fs ->
        let
          rfs = foldl
            (\acc (Tuple k v) ->
              let r = go v
              in { changed: acc.changed || r.changed, xs: Array.snoc acc.xs (Tuple k r.expr) })
            { changed: false, xs: [] }
            fs
        in { changed: rfs.changed, expr: NeutralExpr (CtorSaturated q ct ty tag rfs.xs) }
      _ ->
        { changed: false, expr }

maxLevel :: NeutralExpr -> Int
maxLevel = go 0
  where
  lvlInt (Level n) = n
  go acc (NeutralExpr syn) = case syn of
    Local _ l -> max acc (lvlInt l)
    Let _ l v b -> go (go (max acc (lvlInt l)) v) b
    LetRec l bs b -> go (foldl (\m (Tuple _ v) -> go m v) (max acc (lvlInt l)) bs) b
    EffectBind _ l v b -> go (go (max acc (lvlInt l)) v) b
    Abs ps b -> go (foldl (\m (Tuple _ l) -> max m (lvlInt l)) acc ps) b
    UncurriedAbs ps b -> go (foldl (\m (Tuple _ l) -> max m (lvlInt l)) acc ps) b
    UncurriedEffectAbs ps b -> go (foldl (\m (Tuple _ l) -> max m (lvlInt l)) acc ps) b
    _ -> foldl go acc syn
