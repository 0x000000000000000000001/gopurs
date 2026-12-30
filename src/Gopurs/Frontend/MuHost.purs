module Gopurs.Frontend.MuHost
  ( gopursMuHost
  , gopursPerfOps
  , expandGlobs
  , fileExists
  , hasCorefnOutput
  , ensureGoDependencies
  , startGoDepsPrewarm
  , waitGoDepsPrewarm
  , runGoBuild
  , FastSpagoResult
  , tryFastSpagoScope
  , saveFastSpagoScope
  , readTextFile
  , readTextFilesPar
  , statFilesPar
  , lookupEnv
  , writeTextFile
  , mkdirAll
  , readPackEntries
  , writePackEntries
  , parMap
  , joinStrings
  , printLine
  , printErrLine
  , newPtrMemo
  , enableBatchMode
  , releaseProcessArena
  , largeWorkspaceArenaThreshold
  , shouldReleaseProcessArena
  ) where

import Prelude

import Data.Maybe (Maybe(..))
import Effect (Effect)
import Mu.Api
  ( DagPlan
  , MuHost
  , MuPerfOps
  , PtrMemo(..)
  , ReadFileItem
  , ReadResult
  , StatItem
  , StrInterner(..)
  , WriteFileItem
  , WriteOutputItem
  , WriteResult
  )

type NumberResult =
  { ok :: Boolean
  , value :: Number
  }

type IntResult =
  { ok :: Boolean
  , value :: Int
  }

type FastSpagoResult =
  { ok :: Boolean
  , files :: Array String
  , packageDirs :: Array String
  , censorWarnings :: Array String
  , goModMatched :: Boolean
  }

foreign import data NativePtrMemo :: Type
foreign import data NativeStrInterner :: Type
foreign import data NativeCodePoints :: Type

foreign import expandGlobs :: Array String -> Effect (Array String)
foreign import enableBatchMode :: Effect Unit
foreign import releaseProcessArena :: Effect Unit
foreign import readTextFile :: String -> Effect ReadResult
foreign import lookupEnvImpl :: String -> Effect ReadResult
foreign import readTextFilesPar :: Array String -> Effect (Array ReadFileItem)
foreign import statFilesPar :: Array String -> Effect (Array StatItem)
foreign import writeTextFile :: String -> String -> Effect WriteResult
foreign import writeFilesPar :: Array WriteFileItem -> Effect WriteResult
foreign import writeOutputsPar :: String -> Boolean -> Array WriteOutputItem -> Effect WriteResult
foreign import fileExists :: String -> Effect Boolean
foreign import hasCorefnOutput :: String -> Effect Boolean
foreign import ensureGoDependencies :: String -> Array String -> Array String -> Effect WriteResult
foreign import startGoDepsPrewarm :: String -> String -> Boolean -> Effect Int
foreign import waitGoDepsPrewarm :: Int -> Effect Unit
foreign import runGoBuild :: String -> String -> Boolean -> Effect WriteResult
foreign import tryFastSpagoScope :: String -> String -> String -> String -> String -> String -> Boolean -> String -> Effect FastSpagoResult
foreign import saveFastSpagoScope :: String -> String -> String -> String -> String -> Boolean -> String -> Array String -> Array String -> Array String -> Effect WriteResult
foreign import mkdirAll :: String -> Effect WriteResult
foreign import packExistingKeys :: String -> Effect (Array String)
foreign import readPackEntries :: String -> Array String -> Effect (Array ReadFileItem)
foreign import writePackEntries :: String -> Boolean -> Array WriteFileItem -> Effect WriteResult
foreign import writeColdCache :: String -> String -> Array String -> Array String -> Array String -> Array String -> Effect WriteResult
foreign import startAsyncOutputWriter :: String -> Effect Int
foreign import enqueueOutputFile :: Int -> String -> String -> String
foreign import flushAsyncOutputWriter :: forall a. a -> Effect WriteResult
foreign import sha256Hex :: String -> String
foreign import parMap :: forall a b. (a -> b) -> Array a -> Array b
foreign import runDag
  :: forall env res
   . Int
  -> Array Int
  -> Array Int
  -> Array Int
  -> env
  -> (env -> Int -> res)
  -> (res -> env -> env)
  -> (res -> Boolean)
  -> Array res
foreign import printLine :: String -> Effect Unit
foreign import printErrLine :: String -> Effect Unit
foreign import printCompiledSummary :: String -> Boolean -> Array String -> Effect Unit

foreign import newNativePtrMemo :: Int -> NativePtrMemo
foreign import nativePtrMemoApply :: forall a b. NativePtrMemo -> (a -> b) -> a -> b
foreign import newNativeStrInterner :: Int -> NativeStrInterner
foreign import nativeStrIntern :: NativeStrInterner -> String -> String
foreign import joinStrings :: String -> Array String -> String
foreign import joinInts :: String -> Array Int -> String
foreign import escapeJsonString :: String -> String
foreign import escapeLine :: String -> String
foreign import unescapeLine :: String -> String
foreign import splitLines :: String -> Array String
foreign import parseNumberImpl :: String -> NumberResult
foreign import parseHexIntImpl :: String -> IntResult
foreign import charFromCode :: Int -> Char
foreign import newNativeCodePoints :: String -> NativeCodePoints
foreign import nativeCodePointsArray :: NativeCodePoints -> Array Int
foreign import nativeCodePointsSlice :: NativeCodePoints -> Int -> Int -> String
foreign import codePointsToString :: Array Int -> String
foreign import isUnicodeLower :: Int -> Boolean
foreign import isUnicodeUpper :: Int -> Boolean
foreign import isUnicodeOp :: Int -> Boolean
foreign import buildDagPlan :: Array String -> Array String -> DagPlan
foreign import computeAncestors :: Array Int -> Array Int -> Array Int -> Array Boolean

parseNumber :: String -> Maybe Number
parseNumber s =
  let res = parseNumberImpl s
  in if res.ok then Just res.value else Nothing

lookupEnv :: String -> Effect (Maybe String)
lookupEnv key = do
  res <- lookupEnvImpl key
  pure (if res.ok then Just res.value else Nothing)

parseHexInt :: String -> Maybe Int
parseHexInt s =
  let res = parseHexIntImpl s
  in if res.ok then Just res.value else Nothing

newPtrMemo :: Int -> PtrMemo
newPtrMemo capHint =
  let m = newNativePtrMemo capHint
  in PtrMemo (\f x -> nativePtrMemoApply m f x)

newStrInterner :: Int -> StrInterner
newStrInterner capHint =
  let m = newNativeStrInterner capHint
  in StrInterner (\s -> nativeStrIntern m s)

-- | Module-count threshold above which multi-threaded batch builds exit the
-- | process-lifetime sticky arena to keep peak RSS bounded on large workspaces.
largeWorkspaceArenaThreshold :: Int
largeWorkspaceArenaThreshold = 250

-- | Returns `true` when a batch build spans enough modules under multi-threaded
-- | optimization that exiting the process-sticky arena prevents unbounded
-- | cross-thread retention.
shouldReleaseProcessArena :: Int -> Int -> Boolean
shouldReleaseProcessArena moduleCount optimizerJobs =
  moduleCount >= largeWorkspaceArenaThreshold && optimizerJobs > 1

-- | Go/JS-accelerated `MuPerfOps` owned by `gopurs` (zero FFI dependency inside `mu`).
gopursPerfOps :: MuPerfOps
gopursPerfOps =
  { newPtrMemo
  , newStrInterner
  , joinStrings: \sep xs -> joinStrings sep xs
  , joinInts: \sep xs -> joinInts sep xs
  , escapeJsonString: \s -> escapeJsonString s
  , escapeLine: \s -> escapeLine s
  , unescapeLine: \s -> unescapeLine s
  , splitLines: \s -> splitLines s
  , parseNumber: \s -> parseNumber s
  , parseHexInt: \s -> parseHexInt s
  , charFromCode: \c -> charFromCode c
  , mkCodePointSource: \s ->
      let ncp = newNativeCodePoints s
      in
        { cps: nativeCodePointsArray ncp
        , slice: \start end -> nativeCodePointsSlice ncp start end
        }
  , codePointsToString: \cps -> codePointsToString cps
  , isUnicodeLower: \c -> isUnicodeLower c
  , isUnicodeUpper: \c -> isUnicodeUpper c
  , isUnicodeOp: \c -> isUnicodeOp c
  , buildDagPlan: \ns cs -> buildDagPlan ns cs
  , computeAncestors: \os fs ss -> computeAncestors os fs ss
  }

-- | `MuHost` capability adapter implemented on the `gopurs` side.
gopursMuHost :: MuHost
gopursMuHost =
  { expandGlobs
  , readTextFile
  , readTextFilesPar
  , statFilesPar
  , writeTextFile
  , writeFilesPar
  , writeOutputsPar
  , fileExists
  , mkdirAll
  , packExistingKeys
  , readPackEntries
  , writePackEntries
  , writeColdCache
  , startAsyncOutputWriter
  , enqueueOutputFile
  , flushAsyncOutputWriter
  , sha256Hex
  , parMap
  , runDag
  , printLine
  , printErrLine
  , printCompiledSummary
  , perf: gopursPerfOps
  , encodeModuleJson: Nothing
  }
