-- | Whole-program declaration reachability and cross-module export demand for
-- | `gopurs`, powered by the shared `Purlog.Demand` SoA semi-naive Datalog
-- | solver.
module Gopurs.Analysis.PurlogDemand
  ( ModuleFactEntry
  , DemandPruneSummary
  , CachedPostPboInfo
  , PostPboModuleInput
  , postPboCacheSchema
  , extractModuleFacts
  , solveGopursDemand
  , solveLocalLiveDecls
  , solveLocalLiveDeclsFromEntry
  , externalRefsFromEntry
  , moduleExternalRefs
  , rootExternalRefsFromEntry
  , filterModuleDeclsWithExports
  , extractPostPboModuleInput
  , postPboModuleInputFromCached
  , cachedPostPboInfoFor
  , solvePostPboDemand
  , pruneBackendModule
  , findWokenCachedModules
  , formatPostPboDemandSummary
  , postPboStateHash
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.FoldableWithIndex (foldlWithIndex)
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
import Effect (Effect)
import Gopurs.Ast.GoAst (sanitizeName)
import Gopurs.Cache.Wire as Wire
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn
  ( Ann(..)
  , Bind(..)
  , Binder(..)
  , Binding(..)
  , CaseAlternative(..)
  , CaseGuard(..)
  , Expr(..)
  , Guard(..)
  , Literal(..)
  , Module(..)
  , Prop(..)
  , Qualified(..)
  , ReExport(..)
  )
import PureScript.Backend.Optimizer.PostPboDemand as PPD
import Purlog.Demand
  ( DeclRef
  , DemandResult
  , DemandStats
  , ModuleFacts
  , defaultPolicy
  , solveDemand
  )

type ModuleFactEntry =
  { modName :: String
  , facts :: ModuleFacts
  , declOnlyRefs :: Map String (Array DeclRef)
  , declNames :: Set String
  , reExportNames :: Set String
  , declCount :: Int
  }

type DemandPruneSummary =
  { modules :: List (Module Ann)
  , liveByModule :: Map String (Set String)
  , entryRoots :: Map String (Set String)
  , totalDecls :: Int
  , keptDecls :: Int
  , totalExports :: Int
  , keptExports :: Int
  , stats :: DemandStats
  }

type CachedPostPboInfo =
  { schema :: Int
  , exports :: Array String
  , foreignNames :: Array String
  , declRefs :: Map String (Array DeclRef)
  , declNames :: Set String
  , postPboWhole :: Boolean
  , postPboLiveDecls :: Set String
  , postPboExtDecls :: Set String
  }

type PostPboModuleInput =
  { modName :: String
  , facts :: ModuleFacts
  , declNames :: Set String
  }

postPboCacheSchema :: Int
postPboCacheSchema = 1

reservedRoots :: Array DeclRef
reservedRoots =
  [ { mod: "Data.Unit", ident: "unit" }
  , { mod: "Data.Ordering", ident: "LT" }
  , { mod: "Data.Ordering", ident: "EQ" }
  , { mod: "Data.Ordering", ident: "GT" }
  , { mod: "Data.Maybe", ident: "Just" }
  , { mod: "Data.Maybe", ident: "Nothing" }
  , { mod: "Data.Either", ident: "Left" }
  , { mod: "Data.Either", ident: "Right" }
  , { mod: "Data.Tuple", ident: "Tuple" }
  , { mod: "Data.Ring", ident: "negate" }
  , { mod: "Data.Argonaut.Decode.Internal.Record", ident: "schemaDecoderABI1" }
  , { mod: "Data.Argonaut.Decode.Internal.Record", ident: "borrowObject" }
  , { mod: "Data.Argonaut.Decode.Parser", ident: "textDecoderABI1" }
  , { mod: "Data.Argonaut.Decode.Parser", ident: "streamDecoderABI1" }
  , { mod: "Data.Argonaut.Decode.Parser", ident: "streamDecoderABI2" }
  , { mod: "Data.String.Regex", ident: "matchWholeImpl" }
  , { mod: "Data.String.Regex", ident: "test" }
  , { mod: "Data.Array.NonEmpty", ident: "adaptMaybe" }
  ]

-- | Extract `Purlog.Demand.ModuleFacts` for one CoreFn module in a single pass.
-- | Tracks lexical shadowing for `Qualified Nothing` variables, links mutually
-- | recursive binding groups in a ring (O(k) edges), and encodes re-export
-- | forwarding edges so cross-module re-export chains stay sound.
extractModuleFacts :: Module Ann -> ModuleFactEntry
extractModuleFacts (Module m) =
  let
    selfMod = unwrap m.name
    reExports = foldl
      (\acc (ReExport origMod ident) ->
        Map.insert (unwrap ident) (unwrap origMod) acc)
      Map.empty
      m.reExports
    reExportNames = Map.keys reExports
    declNames = foldl collectDeclNames Set.empty m.decls
    localNames = Set.union declNames reExportNames
    built = foldl (addBind selfMod localNames) { refs: Map.empty, declCount: 0 } m.decls
    declRefsWithReExports = foldl
      (\acc (Tuple ident origMod) ->
        let edge = { mod: origMod, ident }
        in Map.alter (\prev -> Just (Array.snoc (fromMaybe [] prev) edge)) ident acc)
      built.refs
      (Map.toUnfoldable reExports :: Array (Tuple String String))
    foreignNames = map unwrap (Array.fromFoldable (Map.keys m.foreign))
  in
    { modName: selfMod
    , facts:
        { name: selfMod
        , exports: map unwrap m.exports
        , foreignNames
        , declRefs: declRefsWithReExports
        }
    , declOnlyRefs: built.refs
    , declNames
    , reExportNames
    , declCount: built.declCount
    }

collectDeclNames :: Set String -> Bind Ann -> Set String
collectDeclNames acc = case _ of
  NonRec (Binding _ ident _) -> Set.insert (unwrap ident) acc
  Rec bs -> foldl (\s (Binding _ ident _) -> Set.insert (unwrap ident) s) acc bs

addBind
  :: String
  -> Set String
  -> { refs :: Map String (Array DeclRef), declCount :: Int }
  -> Bind Ann
  -> { refs :: Map String (Array DeclRef), declCount :: Int }
addBind selfMod localNames acc = case _ of
  NonRec (Binding _ ident expr) ->
    let
      name = unwrap ident
      refs = Array.fromFoldable (collectExprRefs selfMod localNames Set.empty expr Nil)
    in
      { refs: Map.insert name refs acc.refs
      , declCount: acc.declCount + 1
      }
  Rec bs ->
    let
      n = Array.length bs
      peerNames = map (\(Binding _ ident _) -> unwrap ident) bs
      addPeer idx st (Binding _ ident expr) =
        let
          name = unwrap ident
          seed =
            if n <= 1 then Nil
            else case Array.index peerNames ((idx + 1) `mod` n) of
              Just nextPeer -> { mod: selfMod, ident: nextPeer } : Nil
              Nothing -> Nil
          refs = Array.fromFoldable (collectExprRefs selfMod localNames Set.empty expr seed)
        in
          { refs: Map.insert name refs st.refs
          , declCount: st.declCount + 1
          }
    in
      foldlWithIndex addPeer acc bs

collectExprRefs :: String -> Set String -> Set String -> Expr Ann -> List DeclRef -> List DeclRef
collectExprRefs selfMod localNames = goAcc
  where
  addLocal loc name acc =
    if not (Set.member name loc) && Set.member name localNames then
      { mod: selfMod, ident: name } : acc
    else acc

  addQualified targetMod name acc =
    if targetMod == selfMod then
      if Set.member name localNames then { mod: selfMod, ident: name } : acc
      else acc
    else { mod: targetMod, ident: name } : acc

  goAcc loc expr acc = case expr of
    ExprVar _ (Qualified Nothing ident) -> addLocal loc (unwrap ident) acc
    ExprVar _ (Qualified (Just m) ident) -> addQualified (unwrap m) (unwrap ident) acc
    ExprLit _ lit -> case lit of
      LitArray es -> foldl (\a e -> goAcc loc e a) acc es
      LitRecord ps -> foldl (\a (Prop _ e) -> goAcc loc e a) acc ps
      _ -> acc
    ExprConstructor _ _ _ _ -> acc
    ExprAccessor _ e _ -> goAcc loc e acc
    ExprUpdate _ e ps -> foldl (\a (Prop _ v) -> goAcc loc v a) (goAcc loc e acc) ps
    ExprAbs _ ident body -> goAcc (Set.insert (unwrap ident) loc) body acc
    ExprApp _ f a -> goAcc loc a (goAcc loc f acc)
    ExprTypeApp _ e _ -> goAcc loc e acc
    ExprLet _ binds body ->
      let
        step st = case _ of
          NonRec (Binding _ ident e) ->
            { loc: Set.insert (unwrap ident) st.loc
            , acc: goAcc st.loc e st.acc
            }
          Rec bs ->
            let
              recLoc = foldl (\s (Binding _ ident _) -> Set.insert (unwrap ident) s) st.loc bs
              acc' = foldl (\a (Binding _ _ e) -> goAcc recLoc e a) st.acc bs
            in
              { loc: recLoc, acc: acc' }
        afterBinds = foldl step { loc, acc } binds
      in
        goAcc afterBinds.loc body afterBinds.acc
    ExprCase _ scs alts ->
      let
        acc0 = foldl (\a s -> goAcc loc s a) acc scs
        goAlt a (CaseAlternative binders guard) =
          let
            bRes = foldl collectBinder { loc, acc: a } binders
          in
            case guard of
              Unconditional e -> goAcc bRes.loc e bRes.acc
              Guarded gs -> foldl (\a2 (Guard g e) -> goAcc bRes.loc e (goAcc bRes.loc g a2)) bRes.acc gs
      in
        foldl goAlt acc0 alts

  collectBinder st = case _ of
    BinderNull _ -> st
    BinderVar _ ident -> st { loc = Set.insert (unwrap ident) st.loc }
    BinderNamed _ ident b -> collectBinder (st { loc = Set.insert (unwrap ident) st.loc }) b
    BinderLit _ lit -> case lit of
      LitArray bs -> foldl collectBinder st bs
      LitRecord ps -> foldl (\s (Prop _ b) -> collectBinder s b) st ps
      _ -> st
    BinderConstructor _ _ (Qualified mbMod ctorIdent) bs ->
      let
        acc' = case mbMod of
          Nothing ->
            if Set.member (unwrap ctorIdent) localNames then
              { mod: selfMod, ident: unwrap ctorIdent } : st.acc
            else st.acc
          Just m -> addQualified (unwrap m) (unwrap ctorIdent) st.acc
      in
        foldl collectBinder (st { acc = acc' }) bs

-- | Solve whole-program reachability and cross-module export demand using
-- | `Purlog.Demand.solveDemand`, then filter module declarations and narrow
-- | `exports` to externally demanded declarations.
solveGopursDemand
  :: String
  -> Array String
  -> List (Module Ann)
  -> Array (Module Ann)
  -> Array ModuleFactEntry
  -> DemandPruneSummary
solveGopursDemand mainModule ffiTexts modules modArray entries =
  let
    entryByMod = Map.fromFoldable (map (\e -> Tuple e.modName e) entries)
    totalDecls = foldl (\n e -> n + e.declCount) 0 entries
    hasKnown r = case Map.lookup r.mod entryByMod of
      Just e -> Set.member r.ident e.declNames || Set.member r.ident e.reExportNames
      Nothing -> false
    ffiTokens = Set.fromFoldable (Array.concatMap extractFfiGoTokens ffiTexts)
    ffiRoots =
      if Set.isEmpty ffiTokens then []
      else resolveFfiTokens ffiTokens modArray
    knownReserved = Array.filter hasKnown reservedRoots
    policy = (defaultPolicy mainModule)
      { extraRootDecls = knownReserved <> ffiRoots
      }
    demand = solveDemand policy (map _.facts entries)
    liveByModule = Map.mapMaybeWithKey
      (\modNm rawSet -> case Map.lookup modNm entryByMod of
        Nothing -> Nothing
        Just e ->
          let filtered = Set.intersection rawSet e.declNames
          in if Set.isEmpty filtered then Nothing else Just filtered)
      demand.reachableDeclsByMod
    entryRoots = Map.mapMaybeWithKey
      (\modNm rawSet -> case Map.lookup modNm entryByMod of
        Nothing -> Nothing
        Just e ->
          let filtered = Set.intersection rawSet (Set.union e.declNames e.reExportNames)
          in if Set.isEmpty filtered then Nothing else Just filtered)
      demand.extDemandedByMod
    pruneOne mod@(Module m) =
      let
        name = unwrap m.name
        live = fromMaybe Set.empty (Map.lookup name liveByModule)
        ext = fromMaybe Set.empty (Map.lookup name entryRoots)
      in
        filterModuleDeclsWithExports live ext mod
    prunedModules = map pruneOne modules
    keptDecls = foldl (\n s -> n + Set.size s) 0 (Map.values liveByModule)
    totalExports = foldl (\n (Module m) -> n + Array.length m.exports) 0 modules
    keptExports = foldl (\n (Module m) -> n + Array.length m.exports) 0 prunedModules
  in
    { modules: prunedModules
    , liveByModule
    , entryRoots
    , totalDecls
    , keptDecls
    , totalExports
    , keptExports
    , stats: demand.stats
    }

-- | Compute the exact set of locally live declarations inside a single module
-- | from its cross-module `entryRoots`, matching `extractModuleFacts`'s
-- | lexical shadowing and mutual-recursion semantics.
solveLocalLiveDecls :: Set String -> Module Ann -> Set String
solveLocalLiveDecls roots mod = solveLocalLiveDeclsFromEntry roots (extractModuleFacts mod)

solveLocalLiveDeclsFromEntry :: Set String -> ModuleFactEntry -> Set String
solveLocalLiveDeclsFromEntry roots entry =
  let
    localRoots = Array.mapMaybe
      (\nm -> if Set.member nm entry.declNames then Just { mod: entry.modName, ident: nm } else Nothing)
      (Set.toUnfoldable roots :: Array String)
  in
    if Array.null localRoots then Set.empty
    else
      let
        seedMod = "__purlog_local_seed__"
        seedFacts =
          { name: seedMod
          , exports: [ "main" ]
          , foreignNames: []
          , declRefs: Map.singleton "main" localRoots
          }
        policy = defaultPolicy seedMod
        demand = solveDemand policy [ seedFacts, entry.facts ]
      in
        Set.intersection
          (fromMaybe Set.empty (Map.lookup entry.modName demand.reachableDeclsByMod))
          entry.declNames

-- | Collect sorted external "Mod.ident" references reachable from a set of
-- | live declarations using pre-extracted module facts.
externalRefsFromEntry :: Set String -> ModuleFactEntry -> Array String
externalRefsFromEntry liveIdents entry =
  Set.toUnfoldable $ foldl addIdent Set.empty (Set.toUnfoldable liveIdents :: Array String)
  where
  addIdent acc ident = case Map.lookup ident entry.declOnlyRefs of
    Nothing -> acc
    Just refs -> foldl
      (\s ref -> if ref.mod /= entry.modName then Set.insert (ref.mod <> "." <> ref.ident) s else s)
      acc
      refs

moduleExternalRefs :: Set String -> Module Ann -> Array String
moduleExternalRefs liveIdents mod = externalRefsFromEntry liveIdents (extractModuleFacts mod)

-- | Compute sorted external references reachable from each individual root
-- | declaration in a single module, reusing one `extractModuleFacts` pass.
rootExternalRefsFromEntry :: Set String -> ModuleFactEntry -> Array { name :: String, idents :: Array String }
rootExternalRefsFromEntry roots entry =
  map
    (\root ->
      let liveR = solveLocalLiveDeclsFromEntry (Set.singleton root) entry
      in { name: root, idents: externalRefsFromEntry liveR entry })
    (Set.toUnfoldable roots :: Array String)

-- | Filter declarations to `live` and narrow `exports` to `extDemanded`
-- | (preserving foreigns and untyped live bindings so PBO `untypedPrivateGlobals`
-- | does not force unexpected inlining on untyped locals).
filterModuleDeclsWithExports :: Set String -> Set String -> Module Ann -> Module Ann
filterModuleDeclsWithExports live ext (Module m) =
  let
    keepBind = case _ of
      NonRec (Binding _ ident _) -> Set.member (unwrap ident) live
      Rec bs -> Array.any (\(Binding _ ident _) -> Set.member (unwrap ident) live) bs
    decls' = Array.filter keepBind m.decls
    untypedNames = foldl collectUntyped Set.empty decls'
    keptExports = Array.filter
      (\ident ->
        let nm = unwrap ident
        in Set.member nm ext
          || Map.member ident m.foreign
          || Set.member nm untypedNames)
      m.exports
  in
    Module (m { decls = decls', exports = keptExports })

collectUntyped :: Set String -> Bind Ann -> Set String
collectUntyped acc = case _ of
  NonRec b -> checkOne acc b
  Rec bs -> foldl checkOne acc bs
  where
  checkOne s (Binding (Ann ann) ident expr) =
    if ann.type == Nothing && exprUntyped expr then Set.insert (unwrap ident) s else s

exprUntyped :: Expr Ann -> Boolean
exprUntyped = case _ of
  ExprVar (Ann ann) _ -> ann.type == Nothing
  ExprLit (Ann ann) _ -> ann.type == Nothing
  ExprAbs (Ann ann) _ _ -> ann.type == Nothing
  ExprApp (Ann ann) _ _ -> ann.type == Nothing
  ExprTypeApp (Ann ann) _ _ -> ann.type == Nothing
  ExprLet (Ann ann) _ _ -> ann.type == Nothing
  ExprCase (Ann ann) _ _ -> ann.type == Nothing
  ExprConstructor (Ann ann) _ _ _ -> ann.type == Nothing
  ExprAccessor (Ann ann) _ _ -> ann.type == Nothing
  ExprUpdate (Ann ann) _ _ -> ann.type == Nothing

isIdentChar :: Char -> Boolean
isIdentChar c =
  (c >= 'a' && c <= 'z')
    || (c >= 'A' && c <= 'Z')
    || (c >= '0' && c <= '9')
    || c == '_'
    || c == '$'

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

resolveFfiTokens :: Set String -> Array (Module Ann) -> Array DeclRef
resolveFfiTokens ffiTokens modArray =
  resolveFfiTokensFromNames ffiTokens (map extractModNames modArray)
  where
  extractModNames (Module m) =
    { modName: unwrap m.name
    , declNames: foldl collectDeclNames Set.empty m.decls
    }

resolveFfiTokensFromNames :: forall r. Set String -> Array { modName :: String, declNames :: Set String | r } -> Array DeclRef
resolveFfiTokensFromNames ffiTokens entries =
  let
    tokenArr = Set.toUnfoldable ffiTokens :: Array String
    resolveMod acc entry =
      let
        modName = entry.modName
        prefix = String.replaceAll (Pattern ".") (Replacement "_") modName <> "_"
      in
        if not (Array.any (\tok -> isJust (String.stripPrefix (Pattern prefix) tok)) tokenArr) then acc
        else
          foldl
            (\a name ->
              let goKey = prefix <> sanitizeName name
              in if Set.member goKey ffiTokens then { mod: modName, ident: name } : a else a)
            acc
            (Set.toUnfoldable entry.declNames :: Array String)
  in
    Array.fromFoldable (foldl resolveMod Nil entries)

-- | Extract exact unpruned post-PBO declaration facts from an optimized
-- | `BackendModule` (delegating AST reference extraction to shared PBO
-- | `PostPboDemand.extractBackendDeclRefs` and merging re-export edges).
extractPostPboModuleInput :: Module Ann -> BackendModule -> PostPboModuleInput
extractPostPboModuleInput (Module m) backendMod =
  let
    selfMod = unwrap backendMod.name
    rawRefs = PPD.extractBackendDeclRefs backendMod
    reExports = foldl
      (\acc (ReExport origMod ident) -> Map.insert (unwrap ident) (unwrap origMod) acc)
      Map.empty
      m.reExports
    declRefsWithReExports = foldl
      (\acc (Tuple ident origMod) ->
        let edge = { mod: origMod, ident }
        in Map.alter (\prev -> Just (Array.snoc (fromMaybe [] prev) edge)) ident acc)
      rawRefs
      (Map.toUnfoldable reExports :: Array (Tuple String String))
    foreignNames = map unwrap (Array.fromFoldable (Map.keys backendMod.foreign))
    declNames = Set.union (Map.keys rawRefs) (Map.keys reExports)
  in
    { modName: selfMod
    , facts:
        { name: selfMod
        , exports: map unwrap m.exports
        , foreignNames
        , declRefs: declRefsWithReExports
        }
    , declNames
    }

postPboModuleInputFromCached :: String -> CachedPostPboInfo -> PostPboModuleInput
postPboModuleInputFromCached name info =
  { modName: name
  , facts:
      { name
      , exports: info.exports
      , foreignNames: info.foreignNames
      , declRefs: info.declRefs
      }
  , declNames: info.declNames
  }

cachedPostPboInfoFor :: DemandResult -> PostPboModuleInput -> CachedPostPboInfo
cachedPostPboInfoFor demand input =
  let
    st = PPD.cachedPostPboStateFor demand input.modName
  in
    { schema: postPboCacheSchema
    , exports: input.facts.exports
    , foreignNames: input.facts.foreignNames
    , declRefs: input.facts.declRefs
    , declNames: input.declNames
    , postPboWhole: st.postPboWhole
    , postPboLiveDecls: st.postPboLiveDecls
    , postPboExtDecls: st.postPboExtDecls
    }

-- | Solve whole-program Post-PBO declaration reachability and cross-module
-- | export demand using the exact same Go root policy (`reservedRoots` +
-- | scanned FFI `Get_`/`Call_` roots) via shared `PostPboDemand`.
solvePostPboDemand :: String -> Array String -> Array PostPboModuleInput -> DemandResult
solvePostPboDemand mainModule ffiTexts entries =
  let
    entryByMod = Map.fromFoldable (map (\e -> Tuple e.modName e) entries)
    hasKnown r = case Map.lookup r.mod entryByMod of
      Just e -> Set.member r.ident e.declNames || Array.elem r.ident e.facts.foreignNames
      Nothing -> false
    ffiTokens = Set.fromFoldable (Array.concatMap extractFfiGoTokens ffiTexts)
    ffiRoots =
      if Set.isEmpty ffiTokens then []
      else resolveFfiTokensFromNames ffiTokens entries
    knownReserved = Array.filter hasKnown reservedRoots
    policy = (defaultPolicy mainModule)
      { extraRootDecls = knownReserved <> ffiRoots
      }
  in
    PPD.solvePostPboDemand policy (map _.facts entries)

pruneBackendModule
  :: DemandResult
  -> Module Ann
  -> BackendModule
  -> { coreFnMod :: Module Ann, backendMod :: BackendModule }
pruneBackendModule = PPD.pruneBackendModule

findWokenCachedModules
  :: forall r
   . DemandResult
  -> Map String { postPboWhole :: Boolean, postPboLiveDecls :: Set String, postPboExtDecls :: Set String | r }
  -> Array String
findWokenCachedModules = PPD.findWokenCachedModules

formatPostPboDemandSummary :: DemandResult -> String
formatPostPboDemandSummary = PPD.formatPostPboDemandSummary "gopurs"

postPboStateHash :: DemandResult -> String -> Effect String
postPboStateHash demand modName = Wire.hashV2 (PPD.cachedPostPboStateFor demand modName)
