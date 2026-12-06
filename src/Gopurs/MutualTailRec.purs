module Gopurs.MutualTailRec
  ( declarations
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Foldable (any, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst)
import Effect.Ref as Ref
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.ExprAnalysis (extractExprFuncType, functionResultAfter, getExprType)
import Gopurs.ExprContext (ExprContext, LoopTarget, TranslateExpr, bindParameters, flattenStmts)
import Gopurs.GoAst (GoDecl(..), GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.GoConversions (coerceGoExpr)
import Gopurs.GoFunctions (namedParameters)
import Gopurs.GoSymbol (GoReference(..), generated)
import Gopurs.ModuleWorkers (boxedWrapper)
import Gopurs.SlabLoops as SlabLoops
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)

type PeerWorker =
  { ident :: String
  , args :: Array String
  , body :: TcoExpr
  , val :: TcoExpr
  }

-- Lower a mutually tail-recursive binding group of 2..16 functions sharing a
-- uniform parameter/return ABI into a single flat state-machine loop:
--   func Call_<mod>___scc_<first>(__scc_state int64, __scc_p0 T0, ...) Ret
-- Each peer Call_<mod>_<peer> becomes a 1-line inlineable trampoline, and
-- every tail call between peers becomes a zero-overhead `continue __scc_loop`.
declarations :: TranslateExpr -> ExprContext -> Array PeerWorker -> Maybe (Array GoDecl)
declarations translate context@{ codegenStateRef, modNameStr, moduleFunctions } fns = do
  guard (Array.length fns >= 2 && Array.length fns <= 16)
  infos <- traverse (\fn -> do
    guard (not (Array.null fn.args))
    info <- Map.lookup fn.ident moduleFunctions
    guard (info.arity == Array.length fn.args)
    pure info
  ) fns
  firstInfo <- Array.head infos
  firstFn <- Array.head fns
  let
    sharedArgs = firstInfo.fArgs
    sharedRet = firstInfo.fRet
  guard (Array.all (\info -> info.fArgs == sharedArgs && info.fRet == sharedRet) infos)
  let
    sccName = "Call_" <> modNameStr <> "___scc_" <> firstFn.ident
    sccLabel = "__scc_loop_" <> firstFn.ident
    stateVar = "__scc_state"
    sharedLoopParams = Array.mapWithIndex (\i _ -> "__scc_p" <> show i <> "_loop") sharedArgs
    sccParams = Array.cons (Tuple stateVar TypeInt64) (Array.zip sharedLoopParams sharedArgs)
    targets :: Array LoopTarget
    targets = Array.mapWithIndex
      (\stateIdx fn ->
        { ident: fn.ident
        , loopLabel: sccLabel
        , loopParams: sharedLoopParams
        , goTypes: sharedArgs
        , extraMutates: [ Tuple stateVar (GoCall (GoVar "int64") [ GoInt stateIdx ]) ]
        })
      fns
    -- Thread nextId sequentially across all peers so Go labels (`end_branch_N`)
    -- are guaranteed unique within the single merged SCC function!
    -- Snapshot codegenStateRef first and roll back if no peer actually performs
    -- a mutual/self tail jump, so speculative lifted/localrec helpers aren't leaked.
  translatedArms <- unsafePerformEffect do
    savedState <- Ref.read codegenStateRef
    let
      translatedPeers = foldl
        (\acc (Tuple stateIdx fn) ->
          let
            params = namedParameters fn.args sharedArgs
            expectedBodyType = map (functionResultAfter (Array.length fn.args)) (extractExprFuncType (getExprType fn.val))
            workerCtx = context
              { depth = 0
              , bound = bindParameters params Map.empty
              , tcoIdent = Just fn.ident
              , loopCtx = targets
              , options = { isTail: true, inEffectBlock: false }
              , mbExpectedExprType = expectedBodyType
              , mbExpectedGoType = Just sharedRet
              }
            res = translate workerCtx acc.nextId fn.body
            retExpr = coerceGoExpr codegenStateRef modNameStr res.expr res.exprType sharedRet
            paramBinds = Array.zipWith
              (\(Tuple pName pTy) loopParam ->
                rawGo ("var " <> pName <> " " <> goTypeToStr pTy <> " = " <> loopParam <> "\n_ = " <> pName))
              params
              sharedLoopParams
            flatBody = flattenStmts res.stmts
            tailReturn = case Array.last flatBody of
              Just (GoContinue _) -> []
              _ -> [ GoReturn retExpr ]
            armStmts = paramBinds <> flatBody <> tailReturn
          in
            { nextId: res.nextId + 1
            , arms: Array.snoc acc.arms { stateIdx, fn, params, stmts: armStmts }
            }
        )
        { nextId: 0, arms: [] }
        (Array.mapWithIndex Tuple fns)
    if any (\arm -> any (hasContinue sccLabel) arm.stmts) translatedPeers.arms then
      pure (Just translatedPeers.arms)
    else do
      Ref.write savedState codegenStateRef
      pure Nothing
  let
    switchBody = Array.concatMap
      (\arm -> [ rawGo ("case " <> show arm.stateIdx <> ":") ] <> arm.stmts)
      translatedArms
      <> [ rawGo "default:", rawGo "panic(\"unreachable mutual-rec state\")" ]
    loopExpr = SlabLoops.optimize (GoFor sccLabel
      ([ rawGo ("switch " <> stateVar <> " {") ] <> switchBody <> [ rawGo "}" ]))
    sccDecl = GoFunctionDecl
      { name: generated modNameStr sccName
      , params: sccParams
      , result: sharedRet
      , body: loopExpr
      }
    peerFuncDecls = map
      (\arm ->
        let
          peerWorkerName = "Call_" <> modNameStr <> "_" <> arm.fn.ident
          callArgs = Array.cons (GoCall (GoVar "int64") [ GoInt arm.stateIdx ]) (map (GoVar <<< fst) arm.params)
          callBody = GoBlock [ GoReturn (GoCall (GoRef (SymbolReference (generated modNameStr sccName))) callArgs) ]
        in
          GoFunctionDecl
            { name: generated modNameStr peerWorkerName
            , params: arm.params
            , result: sharedRet
            , body: callBody
            }
      )
      translatedArms
    cachedValues = map
      (\arm ->
        GoCachedValue
          { identifier: generated modNameStr (modNameStr <> "_" <> arm.fn.ident)
          , expression: boxedWrapper context arm.fn.ident arm.params sharedRet
          , goType: TypeValue
          }
      )
      translatedArms
  pure $ unsafePerformEffect do
    Ref.modify_ (\s -> s { declarations = s.declarations <> [ sccDecl ] <> peerFuncDecls }) codegenStateRef
    pure cachedValues

hasContinue :: String -> GoExpr -> Boolean
hasContinue label = case _ of
  GoContinue l -> l == label
  GoBlock stmts -> any (hasContinue label) stmts
  GoIfElse _ y n -> any (hasContinue label) y || any (hasContinue label) n
  GoFor _ stmts -> any (hasContinue label) stmts
  GoForRange _ stmts -> any (hasContinue label) stmts
  _ -> false
