module Gopurs.Driver.TreeShake
  ( TreeShakeResult
  , pruneModules
  , filterModuleDecls
  , prunedSourceHashes
  , localLiveDecls
  , moduleExternalRefs
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.FunctorWithIndex (mapWithIndex)
import Data.List (List(..), (:))
import Data.List as List
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (unwrap)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as SCU
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..))
import Gopurs.Cache.Wire as Wire
import Gopurs.GoAst (sanitizeName)
import PureScript.Backend.Optimizer.CoreFn (Ann, Bind(..), Binder(..), Binding(..), CaseAlternative(..), CaseGuard(..), Expr(..), Guard(..), Literal(..), Module(..), Prop(..), Qualified(..), ReExport(..))

type DeclKey = Tuple String String

type PackedKey = String

packKey :: String -> String -> PackedKey
packKey modName ident = modName <> "\x00" <> ident

type DeclTarget = { key :: PackedKey, modName :: String, ident :: String }

type TreeShakeResult =
  { modules :: List (Module Ann)
  , liveByModule :: Map String (Set String)
  , entryRoots :: Map String (Set String)
  , totalDecls :: Int
  , keptDecls :: Int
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
pruneModules mainModule ffiTexts modules =
  let
    modArray = Array.fromFoldable modules
    indexed = foldl indexModule
      { exprs: Map.empty
      , peers: Map.empty
      , reExports: Map.empty
      , byGoKey: Map.empty
      , keyInfo: Map.empty
      , totalDecls: 0
      }
      modArray
    ffiRoots = Array.concatMap (scanFfiGoRoots indexed.byGoKey) ffiTexts
    toTarget (Tuple modName ident) = { key: packKey modName ident, modName, ident }
    seedArray =
      ([ toTarget (Tuple mainModule "main") ]
        <> Array.mapMaybe
            (\k@(Tuple m i) ->
              let pk = packKey m i
              in if Map.member pk indexed.exprs || Map.member pk indexed.reExports then Just (toTarget k) else Nothing)
            reservedRoots
        <> ffiRoots)
    seedList = List.fromFoldable seedArray
    initialEntries = foldl
      (\acc t -> addEntryTarget acc t.modName t.ident)
      Map.empty
      seedArray
    { visited: live, entryRoots } = bfs indexed Set.empty initialEntries seedList
    liveByModule = foldl
      (\acc pk ->
        case Map.lookup pk indexed.keyInfo of
          Just info -> addEntryTarget acc info.modName info.ident
          Nothing -> acc)
      Map.empty
      (Set.toUnfoldable live :: Array PackedKey)
    prunedModules = map
      (\mod@(Module m) ->
        let kept = fromMaybe Set.empty (Map.lookup (unwrap m.name) liveByModule)
        in filterModuleDecls kept mod)
      modules
    keptDecls = foldl (\n s -> n + Set.size s) 0 (Map.values liveByModule)
  in
    { modules: prunedModules
    , liveByModule
    , entryRoots
    , totalDecls: indexed.totalDecls
    , keptDecls
    }

addEntryTarget :: Map String (Set String) -> String -> String -> Map String (Set String)
addEntryTarget entries modName ident =
  case Map.lookup modName entries of
    Just s | Set.member ident s -> entries
    Just s -> Map.insert modName (Set.insert ident s) entries
    Nothing -> Map.insert modName (Set.singleton ident) entries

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

type Index =
  { exprs :: Map PackedKey (Expr Ann)
  , peers :: Map PackedKey (Array DeclTarget)
  , reExports :: Map PackedKey DeclTarget
  , byGoKey :: Map String DeclTarget
  , keyInfo :: Map PackedKey DeclTarget
  , totalDecls :: Int
  }

indexModule :: Index -> Module Ann -> Index
indexModule acc0 (Module m) =
  let
    modName = unwrap m.name
    goMod = String.replaceAll (Pattern ".") (Replacement "_") modName
    acc1 = foldl (indexBind modName goMod) acc0 m.decls
  in
    foldl
      (\acc (ReExport origMod ident) ->
        let
          identStr = unwrap ident
          origModStr = unwrap origMod
          srcKey = packKey modName identStr
          target = { key: packKey origModStr identStr, modName: origModStr, ident: identStr }
        in
          acc { reExports = Map.insert srcKey target acc.reExports })
      acc1
      m.reExports

indexBind :: String -> String -> Index -> Bind Ann -> Index
indexBind modName goMod acc = case _ of
  NonRec (Binding _ ident expr) ->
    let
      name = unwrap ident
      key = packKey modName name
      target = { key, modName, ident: name }
      goKey = goMod <> "_" <> sanitizeName name
    in
      acc
        { exprs = Map.insert key expr acc.exprs
        , byGoKey = Map.insert goKey target acc.byGoKey
        , keyInfo = Map.insert key target acc.keyInfo
        , totalDecls = acc.totalDecls + 1
        }
  Rec bs ->
    let
      targets = map
        (\(Binding _ ident _) ->
          let name = unwrap ident
          in { key: packKey modName name, modName, ident: name })
        bs
    in
      foldl
        (\st (Binding _ ident expr) ->
          let
            name = unwrap ident
            key = packKey modName name
            target = { key, modName, ident: name }
            goKey = goMod <> "_" <> sanitizeName name
          in
            st
              { exprs = Map.insert key expr st.exprs
              , peers = Map.insert key targets st.peers
              , byGoKey = Map.insert goKey target st.byGoKey
              , keyInfo = Map.insert key target st.keyInfo
              , totalDecls = st.totalDecls + 1
              })
        acc
        bs

bfs :: Index -> Set PackedKey -> Map String (Set String) -> List DeclTarget -> { visited :: Set PackedKey, entryRoots :: Map String (Set String) }
bfs idx = go
  where
  go visited entries Nil = { visited, entryRoots: entries }
  go visited entries (t : rest)
    | Set.member t.key visited = go visited entries rest
    | otherwise =
        let
          curMod = t.modName
          visited' = Set.insert t.key visited
          Tuple entries1 rest1 = case Map.lookup t.key idx.reExports of
            Just target ->
              let
                e' = if target.modName /= curMod then addEntryTarget entries target.modName target.ident else entries
                q' = if Set.member target.key visited' then rest else target : rest
              in Tuple e' q'
            _ -> Tuple entries rest
          rest2 = case Map.lookup t.key idx.peers of
            Just ps -> foldl (\q p -> if Set.member p.key visited' then q else p : q) rest1 ps
            Nothing -> rest1
          Tuple entries3 rest3 = case Map.lookup t.key idx.exprs of
            Just expr -> collectExprRefsWithEntries idx curMod visited' entries1 rest2 expr
            Nothing -> Tuple entries1 rest2
        in
          go visited' entries3 rest3

enqueueIfKnownWithEntries :: Index -> String -> Set PackedKey -> Tuple (Map String (Set String)) (List DeclTarget) -> String -> String -> Tuple (Map String (Set String)) (List DeclTarget)
enqueueIfKnownWithEntries idx curMod visited acc@(Tuple entries q) targetMod targetIdent =
  let key = packKey targetMod targetIdent
  in if Map.member key idx.exprs || Map.member key idx.reExports then
       let
         entries' = if targetMod /= curMod
           then addEntryTarget entries targetMod targetIdent
           else entries
         q' = if Set.member key visited then q else { key, modName: targetMod, ident: targetIdent } : q
       in Tuple entries' q'
     else acc

collectExprRefsWithEntries :: Index -> String -> Set PackedKey -> Map String (Set String) -> List DeclTarget -> Expr Ann -> Tuple (Map String (Set String)) (List DeclTarget)
collectExprRefsWithEntries idx curMod visited entries0 q0 = goExpr (Tuple entries0 q0)
  where
  goExpr acc = case _ of
    ExprVar _ (Qualified mbMod ident) ->
      let targetMod = fromMaybe curMod (map unwrap mbMod)
      in enqueueIfKnownWithEntries idx curMod visited acc targetMod (unwrap ident)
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
    ExprLet _ binds body ->
      let acc' = foldl goBind acc binds
      in goExpr acc' body
    ExprCase _ exprs alts ->
      let acc' = foldl goExpr acc exprs
      in foldl goAlt acc' alts

  goBind acc = case _ of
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
    BinderConstructor _ _ (Qualified mbMod ctorIdent) bs ->
      let
        targetMod = fromMaybe curMod (map unwrap mbMod)
        acc' = enqueueIfKnownWithEntries idx curMod visited acc targetMod (unwrap ctorIdent)
      in
        foldl goBinder acc' bs

-- | Compute the exact set of locally live declarations inside a single module
-- | given its cross-module entry roots from a prior full pruneModules pass.
localLiveDecls :: Set String -> Module Ann -> Set String
localLiveDecls roots mod@(Module m) =
  let
    modName = unwrap m.name
    idx = indexModule
      { exprs: Map.empty, peers: Map.empty, reExports: Map.empty, byGoKey: Map.empty, keyInfo: Map.empty, totalDecls: 0 }
      mod
    seeds = List.fromFoldable (Array.mapMaybe (\ident ->
      let key = packKey modName ident
      in if Map.member key idx.exprs then Just { key, modName, ident } else Nothing) (Set.toUnfoldable roots :: Array String))
    { visited } = bfs idx Set.empty Map.empty seeds
  in
    Set.fromFoldable (Array.mapMaybe (\pk ->
      case Map.lookup pk idx.keyInfo of
        Just info | info.modName == modName -> Just info.ident
        _ -> Nothing)
      (Set.toUnfoldable visited :: Array PackedKey))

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

-- | Extract Get_<GoMod>_<ident> and Call_<GoMod>_<ident> identifiers from a
-- | handwritten Go FFI source and resolve them against the indexed TAST table.
-- | Scans a single O(n) char array so large FFI files never hit O(n^2) UTF-16
-- | indexing via SCU.charAt / SCU.slice.
scanFfiGoRoots :: Map String DeclTarget -> String -> Array DeclTarget
scanFfiGoRoots byGoKey text
  | not (String.contains (Pattern "Get_") text) && not (String.contains (Pattern "Call_") text) = []
  | otherwise =
      let
        chars = SCU.toCharArray text
        len = Array.length chars
        charAt idx = Array.index chars idx
        matchesGet i =
          charAt i == Just 'G'
            && charAt (i + 1) == Just 'e'
            && charAt (i + 2) == Just 't'
            && charAt (i + 3) == Just '_'
        matchesCall i =
          charAt i == Just 'C'
            && charAt (i + 1) == Just 'a'
            && charAt (i + 2) == Just 'l'
            && charAt (i + 3) == Just 'l'
            && charAt (i + 4) == Just '_'
        findEnd j
          | j >= len = j
          | otherwise = case charAt j of
              Just c | isIdentChar c -> findEnd (j + 1)
              _ -> j
        scan i acc
          | i >= len = acc
          | otherwise = case charAt i of
              Just c | isIdentChar c ->
                let
                  prefixLen =
                    if matchesGet i then 4
                    else if matchesCall i then 5
                    else 0
                in
                  if prefixLen > 0 then
                    let
                      start = i + prefixLen
                      end = findEnd start
                      rest = SCU.fromCharArray (Array.slice start end chars)
                      acc' = case Map.lookup rest byGoKey of
                        Just target -> target : acc
                        Nothing -> acc
                    in
                      scan end acc'
                  else
                    scan (findEnd (i + 1)) acc
              _ -> scan (i + 1) acc
      in
        Array.fromFoldable (List.reverse (scan 0 Nil))
