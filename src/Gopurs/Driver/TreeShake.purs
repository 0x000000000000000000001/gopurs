module Gopurs.Driver.TreeShake
  ( TreeShakeResult
  , pruneModules
  , pruneModulesWith
  , pruneModulesParallel
  , pruneModulesParallelWith
  , filterModuleDecls
  , filterModuleDeclsWithExports
  , prunedSourceHashes
  , prunedSourceHashesWithExports
  , localLiveDecls
  , localLiveDeclsWith
  , moduleExternalRefs
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.FunctorWithIndex (mapWithIndex)
import Data.List (List(..), (:))
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust)
import Data.Newtype (unwrap)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as SCU
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Effect.Aff (Aff)
import Gopurs.Analysis.PurlogDemand as PurlogDemand
import Gopurs.Cache.Wire as Wire
import Gopurs.Ast.GoAst (sanitizeName)
import PureScript.Backend.Optimizer.CoreFn (Ann, Bind(..), Binder(..), Binding(..), CaseAlternative(..), CaseGuard(..), Expr(..), Guard(..), Literal(..), Module(..), Prop(..), Qualified(..), ReExport(..))

type DeclKey = Tuple String String

data TargetList
  = TNil
  | TCons String String TargetList

type TreeShakeResult =
  { modules :: List (Module Ann)
  , liveByModule :: Map String (Set String)
  , entryRoots :: Map String (Set String)
  , totalDecls :: Int
  , keptDecls :: Int
  , totalExports :: Int
  , keptExports :: Int
  }

type ModuleGraph =
  { modName :: String
  , declCount :: Int
  , refs :: Map String TargetList
  , peers :: Map String TargetList
  , reExports :: Map String String
  }

type GraphIndex =
  { modules :: Map String ModuleGraph
  , totalDecls :: Int
  }

reservedRoots :: Array DeclKey
reservedRoots =
  [ Tuple "Data.Unit" "unit"
  , Tuple "Data.Ordering" "LT"
  , Tuple "Data.Ordering" "EQ"
  , Tuple "Data.Ordering" "GT"
  , Tuple "Data.Maybe" "Just"
  , Tuple "Data.Maybe" "Nothing"
  , Tuple "Data.Either" "Left"
  , Tuple "Data.Either" "Right"
  , Tuple "Data.Tuple" "Tuple"
  , Tuple "Data.Ring" "negate"
  , Tuple "Data.Argonaut.Decode.Internal.Record" "schemaDecoderABI1"
  , Tuple "Data.Argonaut.Decode.Internal.Record" "borrowObject"
  , Tuple "Data.Argonaut.Decode.Parser" "textDecoderABI1"
  , Tuple "Data.Argonaut.Decode.Parser" "streamDecoderABI1"
  , Tuple "Data.Argonaut.Decode.Parser" "streamDecoderABI2"
  , Tuple "Data.String.Regex" "matchWholeImpl"
  , Tuple "Data.String.Regex" "test"
  , Tuple "Data.Array.NonEmpty" "adaptMaybe"
  ]

-- | Whole-program declaration-level tree-shaking on TAST for an explicit --main
-- | entry point. Preserves all dataDecls, classDecls, and foreign declarations
-- | while removing unreachable top-level PureScript bindings before
-- | monomorphization, PBO, and Go codegen. Handwritten FFI Go sources are
-- | scanned for Get_/Call_ references so cross-language roots stay live.
pruneModules :: String -> Array String -> List (Module Ann) -> TreeShakeResult
pruneModules = pruneModulesWith true

pruneModulesWith :: Boolean -> String -> Array String -> List (Module Ann) -> TreeShakeResult
pruneModulesWith usePurlog mainModule ffiTexts modules =
  let
    modArray = Array.fromFoldable modules
  in
    if usePurlog then
      let
        entries = map PurlogDemand.extractModuleFacts modArray
        res = PurlogDemand.solveGopursDemand true mainModule ffiTexts modules modArray entries
      in
        { modules: res.modules
        , liveByModule: res.liveByModule
        , entryRoots: res.entryRoots
        , totalDecls: res.totalDecls
        , keptDecls: res.keptDecls
        , totalExports: res.totalExports
        , keptExports: res.keptExports
        }
    else
      let modGraphs = map buildModuleGraph modArray
      in finishPrune mainModule ffiTexts modules modArray modGraphs

-- | Parallel version that extracts per-module declaration dependency graphs
-- | across the preparation worker pool before running the solver.
pruneModulesParallel
  :: (forall a. Array (Unit -> a) -> Aff (Array a))
  -> String
  -> Array String
  -> List (Module Ann)
  -> Aff TreeShakeResult
pruneModulesParallel = pruneModulesParallelWith true

pruneModulesParallelWith
  :: Boolean
  -> (forall a. Array (Unit -> a) -> Aff (Array a))
  -> String
  -> Array String
  -> List (Module Ann)
  -> Aff TreeShakeResult
pruneModulesParallelWith usePurlog runJobs mainModule ffiTexts modules = do
  let modArray = Array.fromFoldable modules
  if usePurlog then do
    entries <- runJobs (map (\mod _ -> PurlogDemand.extractModuleFacts mod) modArray)
    let res = PurlogDemand.solveGopursDemand true mainModule ffiTexts modules modArray entries
    pure
      { modules: res.modules
      , liveByModule: res.liveByModule
      , entryRoots: res.entryRoots
      , totalDecls: res.totalDecls
      , keptDecls: res.keptDecls
      , totalExports: res.totalExports
      , keptExports: res.keptExports
      }
  else do
    modGraphs <- runJobs (map (\mod _ -> buildModuleGraph mod) modArray)
    pure (finishPrune mainModule ffiTexts modules modArray modGraphs)

finishPrune :: String -> Array String -> List (Module Ann) -> Array (Module Ann) -> Array ModuleGraph -> TreeShakeResult
finishPrune mainModule ffiTexts modules modArray modGraphs =
  let
    indexed = foldl
      (\acc mg -> { modules: Map.insert mg.modName mg acc.modules, totalDecls: acc.totalDecls + mg.declCount })
      { modules: Map.empty, totalDecls: 0 }
      modGraphs
    ffiTokens = Set.fromFoldable (Array.concatMap extractFfiGoTokens ffiTexts)
    hasKnown modName ident = case Map.lookup modName indexed.modules of
      Just mg -> Map.member ident mg.refs || Map.member ident mg.reExports
      Nothing -> false
    seeds0 =
      if Set.isEmpty ffiTokens then TNil
      else resolveFfiTokens ffiTokens modArray TNil
    seeds1 = foldl
      (\acc (Tuple m i) -> if hasKnown m i then TCons m i acc else acc)
      seeds0
      reservedRoots
    seedList = TCons mainModule "main" seeds1
    collectSeedEntries acc = case _ of
      TNil -> acc
      TCons m i rest -> collectSeedEntries (addModIdent acc m i) rest
    initialEntries = collectSeedEntries Map.empty seedList
    { liveByModule, entryRoots } = bfsGraph indexed Map.empty Map.empty initialEntries seedList
    prunedModules = map
      (\mod@(Module m) ->
        let kept = fromMaybe Set.empty (Map.lookup (unwrap m.name) liveByModule)
        in filterModuleDecls kept mod)
      modules
    keptDecls = foldl (\n s -> n + Set.size s) 0 (Map.values liveByModule)
    totalExports = foldl (\n (Module m) -> n + Array.length m.exports) 0 modules
    keptExports = foldl (\n (Module m) -> n + Array.length m.exports) 0 prunedModules
  in
    { modules: prunedModules
    , liveByModule
    , entryRoots
    , totalDecls: indexed.totalDecls
    , keptDecls
    , totalExports
    , keptExports
    }

addModIdent :: Map String (Set String) -> String -> String -> Map String (Set String)
addModIdent entries modName ident =
  case Map.lookup modName entries of
    Just s | Set.member ident s -> entries
    Just s -> Map.insert modName (Set.insert ident s) entries
    Nothing -> Map.insert modName (Set.singleton ident) entries

isVisited :: Map String (Set String) -> String -> String -> Boolean
isVisited visited modName ident =
  case Map.lookup modName visited of
    Just s -> Set.member ident s
    Nothing -> false

filterModuleDecls :: Set String -> Module Ann -> Module Ann
filterModuleDecls kept (Module m) =
  let
    keepBind = case _ of
      NonRec (Binding _ ident _) -> Set.member (unwrap ident) kept
      Rec bs -> Array.any (\(Binding _ ident _) -> Set.member (unwrap ident) kept) bs
    decls' = Array.filter keepBind m.decls
    keptExports = Array.filter
      (\ident -> Set.member (unwrap ident) kept || Map.member ident m.foreign)
      m.exports
  in
    Module (m { decls = decls', exports = keptExports })

filterModuleDeclsWithExports :: Set String -> Set String -> Module Ann -> Module Ann
filterModuleDeclsWithExports = PurlogDemand.filterModuleDeclsWithExports

-- | Mix the sorted kept declaration set into each module's dev sourceHash so
-- | ModuleCache stays sound if a root edit makes previously-dead bindings live.
prunedSourceHashes :: Map String (Set String) -> Map String String -> Map String String
prunedSourceHashes liveByModule rawHashes =
  mapWithIndex
    (\name rawHash ->
      let
        kept = fromMaybe Set.empty (Map.lookup name liveByModule)
        names = Set.toUnfoldable kept :: Array String
      in
        Wire.hash (rawHash <> "\x00dce-v1\x00" <> String.joinWith "," names))
    rawHashes

-- | Mix both live declarations and externally demanded exports into each
-- | module's sourceHash when Purlog export narrowing is active.
prunedSourceHashesWithExports :: Map String (Set String) -> Map String (Set String) -> Map String String -> Map String String
prunedSourceHashesWithExports liveByModule entryRoots rawHashes =
  mapWithIndex
    (\name rawHash ->
      let
        kept = fromMaybe Set.empty (Map.lookup name liveByModule)
        ext = fromMaybe Set.empty (Map.lookup name entryRoots)
        liveNames = Set.toUnfoldable kept :: Array String
        extNames = Set.toUnfoldable ext :: Array String
      in
        Wire.hash (rawHash <> "\x00dce-purlog-v1\x00" <> String.joinWith "," liveNames <> "\x00" <> String.joinWith "," extNames))
    rawHashes

-- | Extract a module's top-level declaration dependency graph in one pass.
-- | Only keeps references to known local declarations/re-exports or qualified
-- | external declarations, dropping all local lambda/let variables immediately.
buildModuleGraph :: Module Ann -> ModuleGraph
buildModuleGraph (Module m) =
  let
    modName = unwrap m.name
    reExports = foldl
      (\acc (ReExport origMod ident) ->
        Map.insert (unwrap ident) (unwrap origMod) acc)
      Map.empty
      m.reExports
    localNames = foldl collectDeclNames (Map.keys reExports) m.decls
    built = foldl (buildBind modName localNames) { refs: Map.empty, peers: Map.empty, declCount: 0 } m.decls
  in
    { modName
    , declCount: built.declCount
    , refs: built.refs
    , peers: built.peers
    , reExports
    }
  where
  collectDeclNames acc = case _ of
    NonRec (Binding _ ident _) -> Set.insert (unwrap ident) acc
    Rec bs -> foldl (\s (Binding _ ident _) -> Set.insert (unwrap ident) s) acc bs

  buildBind modName localNames acc = case _ of
    NonRec (Binding _ ident expr) ->
      let
        name = unwrap ident
        targets = collectExprTargets modName localNames expr TNil
      in
        { refs: Map.insert name targets acc.refs
        , peers: acc.peers
        , declCount: acc.declCount + 1
        }
    Rec bs ->
      let
        targets = foldl (\tl (Binding _ ident _) -> TCons modName (unwrap ident) tl) TNil bs
      in
        foldl
          (\st (Binding _ ident expr) ->
            let
              name = unwrap ident
              exprTargets = collectExprTargets modName localNames expr TNil
            in
              { refs: Map.insert name exprTargets st.refs
              , peers: Map.insert name targets st.peers
              , declCount: st.declCount + 1
              })
          acc
          bs

collectExprTargets :: String -> Set String -> Expr Ann -> TargetList -> TargetList
collectExprTargets curMod localNames = goExpr
  where
  addLocal ident acc =
    if Set.member ident localNames then TCons curMod ident acc else acc

  goExpr expr acc = case expr of
    ExprVar _ (Qualified Nothing ident) -> addLocal (unwrap ident) acc
    ExprVar _ (Qualified (Just m) ident) ->
      let targetMod = unwrap m
      in if targetMod == curMod
        then addLocal (unwrap ident) acc
        else TCons targetMod (unwrap ident) acc
    ExprLit _ lit -> case lit of
      LitArray es -> foldl (\a e -> goExpr e a) acc es
      LitRecord ps -> foldl (\a (Prop _ e) -> goExpr e a) acc ps
      _ -> acc
    ExprConstructor _ _ _ _ -> acc
    ExprAccessor _ e _ -> goExpr e acc
    ExprUpdate _ e ps -> foldl (\a (Prop _ v) -> goExpr v a) (goExpr e acc) ps
    ExprAbs _ _ body -> goExpr body acc
    ExprApp _ f a -> goExpr a (goExpr f acc)
    ExprTypeApp _ e _ -> goExpr e acc
    ExprLet _ binds body -> goExpr body (foldl goBind acc binds)
    ExprCase _ exprs alts -> foldl goAlt (foldl (\a e -> goExpr e a) acc exprs) alts

  goBind acc = case _ of
    NonRec (Binding _ _ e) -> goExpr e acc
    Rec bs -> foldl (\a (Binding _ _ e) -> goExpr e a) acc bs

  goAlt acc (CaseAlternative binders guard) =
    let acc' = foldl goBinder acc binders
    in case guard of
      Unconditional e -> goExpr e acc'
      Guarded gs -> foldl (\a (Guard g e) -> goExpr e (goExpr g a)) acc' gs

  goBinder acc = case _ of
    BinderNull _ -> acc
    BinderVar _ _ -> acc
    BinderNamed _ _ b -> goBinder acc b
    BinderLit _ lit -> case lit of
      LitArray bs -> foldl goBinder acc bs
      LitRecord ps -> foldl (\a (Prop _ b) -> goBinder a b) acc ps
      _ -> acc
    BinderConstructor _ _ (Qualified mbMod ctorIdent) bs ->
      let
        acc' = case mbMod of
          Nothing -> addLocal (unwrap ctorIdent) acc
          Just m ->
            let targetMod = unwrap m
            in if targetMod == curMod
              then addLocal (unwrap ctorIdent) acc
              else TCons targetMod (unwrap ctorIdent) acc
      in
        foldl goBinder acc' bs

bfsGraph
  :: GraphIndex
  -> Map String (Set String)
  -> Map String (Set String)
  -> Map String (Set String)
  -> TargetList
  -> { liveByModule :: Map String (Set String), entryRoots :: Map String (Set String) }
bfsGraph idx = go
  where
  go _ live entries TNil = { liveByModule: live, entryRoots: entries }
  go visited live entries (TCons curMod curIdent rest)
    | isVisited visited curMod curIdent = go visited live entries rest
    | otherwise =
        let
          visited' = addModIdent visited curMod curIdent
        in
          case Map.lookup curMod idx.modules of
            Nothing -> go visited' live entries rest
            Just curMg ->
              let
                Tuple entries1 rest1 = case Map.lookup curIdent curMg.reExports of
                  Just origMod ->
                    let
                      e' = if origMod /= curMod then addModIdent entries origMod curIdent else entries
                      q' = if isVisited visited' origMod curIdent then rest else TCons origMod curIdent rest
                    in Tuple e' q'
                  Nothing -> Tuple entries rest
                rest2 = case Map.lookup curIdent curMg.peers of
                  Just ps -> pushPeers visited' rest1 ps
                  Nothing -> rest1
              in
                case Map.lookup curIdent curMg.refs of
                  Just targets ->
                    let
                      live' = addModIdent live curMod curIdent
                      Tuple entries3 rest3 = visitTargets curMod visited' entries1 rest2 targets
                    in
                      go visited' live' entries3 rest3
                  Nothing ->
                    go visited' live entries1 rest2

  pushPeers visited q = case _ of
    TNil -> q
    TCons pMod pIdent more ->
      let q' = if isVisited visited pMod pIdent then q else TCons pMod pIdent q
      in pushPeers visited q' more

  visitTargets curMod visited entries q = case _ of
    TNil -> Tuple entries q
    TCons tMod tIdent more ->
      if tMod == curMod then
        let q' = if isVisited visited curMod tIdent then q else TCons tMod tIdent q
        in visitTargets curMod visited entries q' more
      else
        case Map.lookup tMod idx.modules of
          Nothing -> visitTargets curMod visited entries q more
          Just targetMg ->
            if Map.member tIdent targetMg.refs || Map.member tIdent targetMg.reExports then
              let
                entries' = addModIdent entries tMod tIdent
                q' = if isVisited visited tMod tIdent then q else TCons tMod tIdent q
              in visitTargets curMod visited entries' q' more
            else visitTargets curMod visited entries q more

-- | Compute the exact set of locally live declarations inside a single module
-- | given its cross-module entry roots from a prior full pruneModules pass.
localLiveDecls :: Set String -> Module Ann -> Set String
localLiveDecls = localLiveDeclsWith false

localLiveDeclsWith :: Boolean -> Set String -> Module Ann -> Set String
localLiveDeclsWith usePurlog roots mod =
  if usePurlog then PurlogDemand.solveLocalLiveDecls roots mod
  else
    let
      mg = buildModuleGraph mod
      idx = { modules: Map.singleton mg.modName mg, totalDecls: mg.declCount }
      seeds = foldl
        (\acc ident -> if Map.member ident mg.refs then TCons mg.modName ident acc else acc)
        TNil
        (Set.toUnfoldable roots :: Array String)
      { liveByModule } = bfsGraph idx Map.empty Map.empty Map.empty seeds
    in
      fromMaybe Set.empty (Map.lookup mg.modName liveByModule)

-- | Collect sorted external "Mod.ident" references reachable from the live
-- | declarations of a single module.
moduleExternalRefs :: Set String -> Module Ann -> Array String
moduleExternalRefs liveIdents (Module m) =
  Set.toUnfoldable (foldl collectBind Set.empty m.decls)
  where
  curMod = unwrap m.name
  addRef acc targetMod ident =
    if targetMod /= curMod then Set.insert (targetMod <> "." <> ident) acc else acc

  collectBind acc = case _ of
    NonRec (Binding _ ident expr)
      | Set.member (unwrap ident) liveIdents -> goExpr acc expr
      | otherwise -> acc
    Rec bs
      | Array.any (\(Binding _ ident _) -> Set.member (unwrap ident) liveIdents) bs ->
          foldl (\a (Binding _ _ expr) -> goExpr a expr) acc bs
      | otherwise -> acc

  goExpr acc = case _ of
    ExprVar _ (Qualified (Just targetMod) ident) -> addRef acc (unwrap targetMod) (unwrap ident)
    ExprVar _ _ -> acc
    ExprLit _ lit -> case lit of
      LitArray es -> foldl goExpr acc es
      LitRecord ps -> foldl (\a (Prop _ e) -> goExpr a e) acc ps
      _ -> acc
    ExprConstructor _ _ _ _ -> acc
    ExprAccessor _ e _ -> goExpr acc e
    ExprUpdate _ e ps -> foldl (\a (Prop _ v) -> goExpr a v) (goExpr acc e) ps
    ExprAbs _ _ body -> goExpr acc body
    ExprApp _ f a -> goExpr (goExpr acc f) a
    ExprTypeApp _ e _ -> goExpr acc e
    ExprLet _ binds body -> foldl goLocalBind (goExpr acc body) binds
    ExprCase _ exprs alts -> foldl goAlt (foldl goExpr acc exprs) alts

  goLocalBind acc = case _ of
    NonRec (Binding _ _ e) -> goExpr acc e
    Rec bs -> foldl (\a (Binding _ _ e) -> goExpr a e) acc bs

  goAlt acc (CaseAlternative binders guard) =
    let acc' = foldl goBinder acc binders
    in case guard of
      Unconditional e -> goExpr acc' e
      Guarded gs -> foldl (\a (Guard g e) -> goExpr (goExpr a g) e) acc' gs

  goBinder acc = case _ of
    BinderNull _ -> acc
    BinderVar _ _ -> acc
    BinderNamed _ _ b -> goBinder acc b
    BinderLit _ lit -> case lit of
      LitArray bs -> foldl goBinder acc bs
      LitRecord ps -> foldl (\a (Prop _ b) -> goBinder a b) acc ps
      _ -> acc
    BinderConstructor _ _ (Qualified (Just targetMod) ctorIdent) bs ->
      foldl goBinder (addRef acc (unwrap targetMod) (unwrap ctorIdent)) bs
    BinderConstructor _ _ _ bs -> foldl goBinder acc bs

isIdentChar :: Char -> Boolean
isIdentChar c =
  (c >= 'a' && c <= 'z')
    || (c >= 'A' && c <= 'Z')
    || (c >= '0' && c <= '9')
    || c == '_'
    || c == '$'

-- | Extract <GoMod>_<ident> tokens following Get_ or Call_ in a handwritten
-- | Go FFI source using fast substring search instead of scanning every char.
extractFfiGoTokens :: String -> Array String
extractFfiGoTokens text =
  scanPrefix (Pattern "Get_") 4 text <> scanPrefix (Pattern "Call_") 5 text
  where
  scanPrefix pat patLen src = Array.fromFoldable (go 0 Nil)
    where
    len = SCU.length src
    findEnd j
      | j >= len = j
      | otherwise = case SCU.charAt j src of
          Just c | isIdentChar c -> findEnd (j + 1)
          _ -> j
    go pos acc
      | pos >= len = acc
      | otherwise = case SCU.indexOf' pat pos src of
          Nothing -> acc
          Just idx ->
            let
              prevIsIdent = idx > 0 && isJust (SCU.charAt (idx - 1) src >>= \c -> if isIdentChar c then Just unit else Nothing)
              start = idx + patLen
            in
              if prevIsIdent then go start acc
              else
                let
                  end = findEnd start
                  tok = SCU.slice start end src
                  acc' = if end > start then tok : acc else acc
                in
                  go end acc'

-- | Resolve extracted FFI Get_/Call_ tokens against module declarations lazily,
-- | only calling sanitizeName on modules whose Go prefix appears in ffiTokens.
resolveFfiTokens :: Set String -> Array (Module Ann) -> TargetList -> TargetList
resolveFfiTokens ffiTokens modArray acc0 =
  let
    tokenArr = Set.toUnfoldable ffiTokens :: Array String
    resolveMod acc (Module m) =
      let
        modName = unwrap m.name
        prefix = String.replaceAll (Pattern ".") (Replacement "_") modName <> "_"
      in
        if not (Array.any (\tok -> isJust (String.stripPrefix (Pattern prefix) tok)) tokenArr) then acc
        else
          let
            checkIdent a ident =
              let
                name = unwrap ident
                goKey = prefix <> sanitizeName name
              in
                if Set.member goKey ffiTokens then TCons modName name a else a
            collect a = case _ of
              NonRec (Binding _ ident _) -> checkIdent a ident
              Rec bs -> foldl (\x (Binding _ ident _) -> checkIdent x ident) a bs
          in
            foldl collect acc m.decls
  in
    foldl resolveMod acc0 modArray
