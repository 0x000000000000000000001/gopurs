module Gopurs.Opt.Linear.LinearList.Types
  ( FoldLoop
  , FreshProducer
  , FusedWorker
  , LinearCandidate
  , ListShape
  , LocalRef
  , RangeLoop
  , RewriteState
  , TailStep(..)
  , TopFolder
  , TopRangeProducer
  ) where

import Data.Either (Either)
import Data.Map as Map
import Data.Maybe (Maybe)
import Data.Tuple (Tuple)
import Gopurs.Ast.GoAst (GoExpr, GoType, StructPointer)
import Gopurs.Ast.WorkerNames as WorkerNames
import PureScript.Backend.Optimizer.CoreFn (ExprType, Ident, Qualified)
import PureScript.Backend.Optimizer.Semantics (NeutralExpr)
import PureScript.Backend.Optimizer.Syntax (Level)

type LocalRef = Tuple (Maybe Ident) Level
type ListShape =
  { ty :: ExprType
  , pointer :: StructPointer
  , goType :: GoType
  , empty :: Qualified Ident
  , cons :: Qualified Ident
  }
data TailStep
  = TailDirect
  | TailFilterSelf GoExpr
  | TailFiltered
      { predParam :: LocalRef
      , predBody :: NeutralExpr
      }
type LinearCandidate =
  { original :: Ident
  , worker :: Ident
  , native :: String
  , shape :: ListShape
  , input :: LocalRef
  , lets :: Array { ref :: LocalRef, rhs :: GoExpr, goType :: GoType }
  , headExpr :: GoExpr
  , headIsOriginal :: Boolean
  , tailStep :: TailStep
  , predExpr :: Maybe GoExpr
  , predExpr32 :: Maybe GoExpr
  , hoistedDivisors :: Array { varName :: String, divisorExpr :: GoExpr }
  , isHeadDivExcl :: Boolean
  }
type FreshProducer =
  { accIndex :: Int
  , arity :: Int
  , shape :: ListShape
  }
type RangeLoop =
  { currIndex :: Int
  , accIndex :: Int
  , shape :: ListShape
  , limitExpr :: NeutralExpr
  }
type TopRangeProducer =
  { startIndex :: Int
  , endIndex :: Int
  , shape :: ListShape
  }
type FoldLoop =
  { listIndex :: Int
  , accIndex :: Int
  , arity :: Int
  , shape :: ListShape
  , stepExpr :: GoExpr
  , isAddFold :: Boolean
  , stepKey :: String
  }
type TopFolder =
  { shape :: ListShape
  , listIndex :: Int
  , seedSource :: Either Int NeutralExpr
  , arity :: Int
  , requireHarmlessAt :: Maybe Int
  , stepExpr :: GoExpr
  , isAddFold :: Boolean
  , stepKey :: String
  }
type FusedWorker =
  { worker :: Ident
  , native :: String
  , candidate :: LinearCandidate
  , stepExpr :: GoExpr
  , isAddFold :: Boolean
  }
type RewriteState =
  { names :: WorkerNames.Names
  , fusedByKey :: Map.Map String FusedWorker
  , fusedItems :: Array FusedWorker
  }
