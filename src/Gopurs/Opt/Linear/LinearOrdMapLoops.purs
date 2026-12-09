module Gopurs.Opt.Linear.LinearOrdMapLoops
  ( optimize
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Maybe (Maybe(..))
import Data.Set as Set
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..))
import Gopurs.Ast.GoFunctions (Parameters)
import Gopurs.Opt.Linear.SlabLoops as SlabLoops
import Gopurs.Opt.Linear.LinearOrdMapLoops.Analysis (discoverFixpoint, hasMutOp, rewriteStmts, verifyLoop)
import Gopurs.Opt.Linear.LinearOrdMapLoops.FlagOverlay (tryFlagOverlayLowering)

optimize :: Parameters -> GoExpr -> GoExpr
optimize params = case _ of
  GoFor label stmts -> optimizeFor params label stmts
  GoBlock stmts -> GoBlock (map (optimize params) stmts)
  GoIfElse cond yes no -> GoIfElse cond (map (optimize params) yes) (map (optimize params) no)
  other -> other
optimizeFor :: Parameters -> String -> Array GoExpr -> GoExpr
optimizeFor params label stmts =
  if not (SlabLoops.hasContinue label stmts) then
    GoFor label stmts
  else
    let
      candidates = Array.mapMaybe
        (\(Tuple name ty) -> case ty of
          TypeValue -> Just name
          _ -> Nothing)
        params
      step acc paramName = case tryPromoteParam label paramName acc.stmts of
        Nothing -> acc
        Just res -> { decls: acc.decls <> res.decls, stmts: res.stmts }
      final = foldl step { decls: [], stmts } candidates
    in
      if Array.null final.decls then
        GoFor label stmts
      else
        GoBlock (final.decls <> [ GoFor label final.stmts ])
tryPromoteParam :: String -> String -> Array GoExpr -> Maybe { decls :: Array GoExpr, stmts :: Array GoExpr }
tryPromoteParam label paramName stmts =
  let
    loopVar = paramName <> "_loop"
    initCarriers =
      { vars: Set.fromFoldable [ paramName, loopVar ]
      , fields: Set.empty
      }
    carriers = discoverFixpoint initCarriers stmts
    txVar = "__ordTx_" <> paramName
  in
    if not (hasMutOp carriers stmts) then Nothing
    else if verifyLoop label paramName loopVar carriers stmts then
      case tryFlagOverlayLowering paramName loopVar carriers stmts of
        Just flagRes -> Just flagRes
        Nothing ->
          Just
            { decls:
                [ GoAssign txVar (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapBeginInt") [ GoVar loopVar ])
                , GoMutate "_" (GoVar txVar)
                ]
            , stmts: rewriteStmts txVar carriers true stmts
            }
    else
      Nothing
