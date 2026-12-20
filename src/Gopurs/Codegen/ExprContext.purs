module Gopurs.Codegen.ExprContext
  ( LocalBinding
  , LocalEnv
  , KeyOrd(..)
  , LocalEqTarget(..)
  , LiftedLocal
  , InlineLoop
  , DirectEffectInfo
  , DirectEffectInline
  , ModuleFunctions
  , module ExportCodegenState
  , LoopTarget
  , LoopContext
  , ExprOptions
  , ExprResult
  , StmtTree(..)
  , flattenStmts
  , wrapInStmts
  , ExprContext
  , TranslateExpr
  , childContext
  , bindParameters
  , isDeferredCellName
  ) where

import Prelude
import Data.Array as Array
import Data.List as List
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.String.CodeUnits as String
import Data.Tuple (Tuple(..))
import Effect.Ref (Ref)
import Gopurs.Codegen.CodegenState (CodegenMetadata, CodegenState, FunctionInfo, PureWorkerInfo)
import Gopurs.Codegen.CodegenState (PureWorkerInfo) as ExportCodegenState
import Gopurs.Ast.GoAst (GoExpr(..), GoType)
import Gopurs.Ast.GoSymbol (GoReference, GoSymbol)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ExprType)

data LocalEqTarget
  = DirectEq GoSymbol
  | ArrayEq GoSymbol

type LiftedLocal =
  { ref :: GoReference
  , fArgs :: Array GoType
  , fRet :: GoType
  , arity :: Int
  , captures :: Array GoExpr
  , captureKeys :: Array String
  }

type InlineLoop =
  { loopParams :: Array (Tuple String GoType)
  , loopStmts :: Array GoExpr
  , resVar :: String
  , doneLabel :: String
  , hasGoto :: Boolean
  , fArgs :: Array GoType
  , fRet :: GoType
  , arity :: Int
  }

type DirectEffectInline =
  { params :: Array String
  , paramTypes :: Array ExprType
  , body :: TcoExpr
  }

type DirectEffectInfo =
  { reference :: GoReference
  , fArgs :: Array GoType
  , fRet :: GoType
  , arity :: Int
  , inlineBody :: Maybe DirectEffectInline
  , captures :: Array GoExpr
  , captureKeys :: Array String
  }

type LocalBinding =
  { name :: String
  , goType :: GoType
  }

-- Keys are original localId values; each binding's name is the emitted Go name,
-- which may have been renamed.
type LocalEnv = Map String LocalBinding

type ModuleFunctions = Map String FunctionInfo

data KeyOrd = OrdInt | OrdString | OrdNumber | OrdTupleIntStr | OrdTupleIntInt

derive instance Eq KeyOrd

type LoopTarget =
  { ident :: String
  , loopLabel :: String
  , loopParams :: Array String
  , goTypes :: Array GoType
  , extraMutates :: Array (Tuple String GoExpr)
  }

type LoopContext = Array LoopTarget

type ExprOptions =
  { isTail :: Boolean
  , inEffectBlock :: Boolean
  }

type ExprResult =
  { stmts :: StmtTree
  , expr :: GoExpr
  , exprType :: GoType
  , nextId :: Int
  }

data StmtTree = StmtEmpty | StmtLeaf GoExpr | StmtAppend StmtTree StmtTree

instance Semigroup StmtTree where
  append StmtEmpty a = a
  append a StmtEmpty = a
  append a b = StmtAppend a b

instance Monoid StmtTree where
  mempty = StmtEmpty

flattenStmts :: StmtTree -> Array GoExpr
flattenStmts tree = Array.fromFoldable (go List.Nil tree)
  where
  go acc StmtEmpty = acc
  go acc (StmtLeaf s) = List.Cons s acc
  go acc (StmtAppend a b) =
    let
      acc' = go acc b
    in
      go acc' a

wrapInStmts :: Array String -> StmtTree -> GoType -> GoExpr -> GoExpr
wrapInStmts _ stmts retType expr =
  let
    stmtsArr = flattenStmts stmts
  in
    if Array.length stmtsArr == 0 then expr
    else GoCall (GoFuncLit [] stmtsArr expr retType) []

-- Child translation receives an explicit context and returns the next free
-- identifier with its statements. Family emitters never import CodeGen.
type ExprContext =
  { metadata :: CodegenMetadata
  , backendModule :: BackendModule
  , codegenStateRef :: Ref CodegenState
  , depth :: Int
  , modNameStr :: String
  , recVars :: Array String
  , moduleFunctions :: ModuleFunctions
  , localOrdKinds :: Map String KeyOrd
  , localStateIdentityDicts :: Map String ExprType
  , localConstDicts :: Map String TcoExpr
  , localPureWorkers :: Map String PureWorkerInfo
  , localAdtCtors :: Map String (Set String)
  , localEqDicts :: Map String LocalEqTarget
  , localExprTypes :: Map String ExprType
  , unusedModuleArgs :: Map String (Array Boolean)
  , liftedLocals :: Map String LiftedLocal
  , inlineLoops :: Map String InlineLoop
  , directEffects :: Map String DirectEffectInfo
  , bound :: LocalEnv
  , tcoIdent :: Maybe String
  , loopCtx :: LoopContext
  , options :: ExprOptions
  , mbExpectedExprType :: Maybe ExprType
  , mbExpectedGoType :: Maybe GoType
  }

type TranslateExpr = ExprContext -> Int -> TcoExpr -> ExprResult

-- Extend a lexical environment without discarding captured outer bindings.
-- Only parameters shadow their original localId keys.
bindParameters :: Array (Tuple String GoType) -> LocalEnv -> LocalEnv
bindParameters params bound =
  foldl (\acc (Tuple name goType) -> Map.insert name { name, goType } acc) bound params

-- Deferred recursive value cells (`(*name_cell)`) remain nil until their
-- complete initializer publishes the pointer. Passes that eagerly evaluate
-- outer captures by value (lambda lifting, cold-branch outlining, step defer)
-- must never capture them before publication.
isDeferredCellName :: String -> Boolean
isDeferredCellName name = String.take 2 name == "(*"

-- Ordinary operands are non-tail values, outside the enclosing effect block.
-- Their expected type is explicit rather than inherited from the parent.
childContext :: ExprContext -> Maybe ExprType -> ExprContext
childContext context expected = context
  { depth = context.depth + 1
  , tcoIdent = Nothing
  , loopCtx = []
  , options = { isTail: false, inEffectBlock: false }
  , mbExpectedExprType = expected
  , mbExpectedGoType = Nothing
  }
