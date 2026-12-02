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
      , totalDecls: 0
      }
      modArray
    ffiRoots = Array.concatMap (scanFfiGoRoots indexed.byGoKey) ffiTexts
    seedArray =
      ([ Tuple mainModule "main" ]
        <> Array.filter (\k -> Map.member k indexed.exprs || Map.member k indexed.reExports) reservedRoots
        <> ffiRoots)
    seedList = List.fromFoldable seedArray
    initialEntries = foldl
      (\acc (Tuple modName ident) ->
        Map.alter (\prev -> Just (Set.insert ident (fromMaybe Set.empty prev))) modName acc)
      Map.empty
      seedArray
    { visited: live, entryRoots } = bfs indexed Set.empty initialEntries seedList
    liveByModule = foldl
      (\acc (Tuple modName ident) ->
        if Map.member (Tuple modName ident) indexed.exprs then
          Map.alter (\prev -> Just (Set.insert ident (fromMaybe Set.empty prev))) modName acc
        else acc)
      Map.empty
      (Set.toUnfoldable live :: Array DeclKey)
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
  { exprs :: Map DeclKey (Expr Ann)
  , peers :: Map DeclKey (Array DeclKey)
  , reExports :: Map DeclKey DeclKey
  , byGoKey :: Map String DeclKey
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
        acc { reExports = Map.insert (Tuple modName (unwrap ident)) (Tuple (unwrap origMod) (unwrap ident)) acc.reExports })
      acc1
      m.reExports

indexBind :: String -> String -> Index -> Bind Ann -> Index
indexBind modName goMod acc = case _ of
  NonRec (Binding _ ident expr) ->
    let
      name = unwrap ident
      key = Tuple modName name
      goKey = goMod <> "_" <> sanitizeName name
    in
      acc
        { exprs = Map.insert key expr acc.exprs
        , byGoKey = Map.insert goKey key acc.byGoKey
        , totalDecls = acc.totalDecls + 1
        }
  Rec bs ->
    let
      keys = map (\(Binding _ ident _) -> Tuple modName (unwrap ident)) bs
    in
      foldl
        (\st (Binding _ ident expr) ->
          let
            name = unwrap ident
            key = Tuple modName name
            goKey = goMod <> "_" <> sanitizeName name
          in
            st
              { exprs = Map.insert key expr st.exprs
              , peers = Map.insert key keys st.peers
              , byGoKey = Map.insert goKey key st.byGoKey
              , totalDecls = st.totalDecls + 1
              })
        acc
        bs

bfs :: Index -> Set DeclKey -> Map String (Set String) -> List DeclKey -> { visited :: Set DeclKey, entryRoots :: Map String (Set String) }
bfs idx = go
  where
  addEntry entries (Tuple targetMod targetIdent) =
    Map.alter (\prev -> Just (Set.insert targetIdent (fromMaybe Set.empty prev))) targetMod entries

  go visited entries Nil = { visited, entryRoots: entries }
  go visited entries (key@(Tuple curMod _) : rest)
    | Set.member key visited = go visited entries rest
    | otherwise =
        let
          visited' = Set.insert key visited
          Tuple entries1 rest1 = case Map.lookup key idx.reExports of
            Just target@(Tuple targetMod _) ->
              let
                e' = if targetMod /= curMod then addEntry entries target else entries
                q' = if Set.member target visited' then rest else target : rest
              in Tuple e' q'
            _ -> Tuple entries rest
          rest2 = case Map.lookup key idx.peers of
            Just ps -> foldl (\q p -> if Set.member p visited' then q else p : q) rest1 ps
            Nothing -> rest1
          Tuple entries3 rest3 = case Map.lookup key idx.exprs of
            Just expr -> collectExprRefsWithEntries idx curMod visited' entries1 rest2 expr
            Nothing -> Tuple entries1 rest2
        in
          go visited' entries3 rest3

enqueueIfKnownWithEntries :: Index -> String -> Set DeclKey -> Tuple (Map String (Set String)) (List DeclKey) -> DeclKey -> Tuple (Map String (Set String)) (List DeclKey)
enqueueIfKnownWithEntries idx curMod visited acc@(Tuple entries q) key@(Tuple targetMod targetIdent)
  | Map.member key idx.exprs || Map.member key idx.reExports =
      let
        entries' = if targetMod /= curMod
          then Map.alter (\prev -> Just (Set.insert targetIdent (fromMaybe Set.empty prev))) targetMod entries
          else entries
        q' = if Set.member key visited then q else key : q
      in Tuple entries' q'
  | otherwise = acc

collectExprRefsWithEntries :: Index -> String -> Set DeclKey -> Map String (Set String) -> List DeclKey -> Expr Ann -> Tuple (Map String (Set String)) (List DeclKey)
collectExprRefsWithEntries idx curMod visited entries0 q0 = goExpr (Tuple entries0 q0)
  where
  goExpr acc = case _ of
    ExprVar _ (Qualified mbMod ident) ->
      let targetMod = fromMaybe curMod (map unwrap mbMod)
      in enqueueIfKnownWithEntries idx curMod visited acc (Tuple targetMod (unwrap ident))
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
        acc' = enqueueIfKnownWithEntries idx curMod visited acc (Tuple targetMod (unwrap ctorIdent))
      in
        foldl goBinder acc' bs

-- | Compute the exact set of locally live declarations inside a single module
-- | given its cross-module entry roots from a prior full pruneModules pass.
localLiveDecls :: Set String -> Module Ann -> Set String
localLiveDecls roots mod@(Module m) =
  let
    modName = unwrap m.name
    idx = indexModule
      { exprs: Map.empty, peers: Map.empty, reExports: Map.empty, byGoKey: Map.empty, totalDecls: 0 }
      mod
    seeds = List.fromFoldable (Array.mapMaybe (\ident ->
      let key = Tuple modName ident
      in if Map.member key idx.exprs then Just key else Nothing) (Set.toUnfoldable roots :: Array String))
    { visited } = bfs idx Set.empty Map.empty seeds
  in
    Set.fromFoldable (Array.mapMaybe (\(Tuple mn ident) ->
      if mn == modName && Map.member (Tuple mn ident) idx.exprs then Just ident else Nothing)
      (Set.toUnfoldable visited :: Array DeclKey))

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
scanFfiGoRoots :: Map String DeclKey -> String -> Array DeclKey
scanFfiGoRoots byGoKey text
  | not (String.contains (Pattern "Get_") text) && not (String.contains (Pattern "Call_") text) = []
  | otherwise =
      let
        len = SCU.length text
        scan i acc
          | i >= len = acc
          | otherwise = case SCU.charAt i text of
              Just c | isIdentChar c ->
                let
                  end = findEnd (i + 1)
                  tok = SCU.slice i end text
                  acc' = case stripPrefix tok of
                    Just rest -> case Map.lookup rest byGoKey of
                      Just key -> Array.snoc acc key
                      Nothing -> acc
                    Nothing -> acc
                in
                  scan end acc'
              _ -> scan (i + 1) acc
        findEnd j
          | j >= len = j
          | otherwise = case SCU.charAt j text of
              Just c | isIdentChar c -> findEnd (j + 1)
              _ -> j
        stripPrefix tok = case String.stripPrefix (Pattern "Get_") tok of
          Just rest -> Just rest
          Nothing -> String.stripPrefix (Pattern "Call_") tok
      in
        scan 0 []
