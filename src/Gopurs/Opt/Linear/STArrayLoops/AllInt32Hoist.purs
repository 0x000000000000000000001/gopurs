module Gopurs.Opt.Linear.STArrayLoops.AllInt32Hoist
  ( optimizeDecls
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Opt.Linear.STArrayLoops.CountedOpt (rawMentionsWord)
import Gopurs.Opt.Linear.STArrayLoops.SliceParams.Analysis (FnDeclRec, collectModuleFns, collectNonCallFnRefs, isLocalLiftedName)

-- | Interprocedural `AllInt32` hoisting for nested loops over immutable `[]int64` slices.
-- |
-- | When a module-private function `F` checks `gopurs_runtime.AllInt32(p[:...])`
-- | on a read-only `[]int64` parameter `p` and is called inside a loop from a
-- | module-local caller chain, hoist `gopurs_runtime.AllInt32(slice)` once to
-- | the outermost entry call site and pass a `bool` flag `__st_all32` down the
-- | chain. Inside `F`, rewrite `AllInt32(sliceExpr)` to
-- | `(__st_all32 || gopurs_runtime.AllInt32(sliceExpr))` so prefix checks remain
-- | 100% semantics-preserving even if an element past the sub-slice exceeds int32.
optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls =
  let
    ownerTag = "generated/" <> modNameStr
    moduleFns = collectModuleFns modNameStr decls
    nonCallRefs = collectNonCallFnRefs modNameStr decls

    -- Step 1: Find private functions with an `AllInt32(p[:...])` check on a read-only `[]int64` param `p`.
    seedTargets :: Map String Int
    seedTargets = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple fnName fn) ->
        if not (isLocalLiftedName fnName) || Set.member fnName nonCallRefs then Nothing
        else findAllInt32Param fn)
      (Map.toUnfoldable moduleFns :: Array (Tuple String FnDeclRec))
  in
    if Map.isEmpty seedTargets then decls
    else
      let
        -- Step 2: Collect all call edges (caller -> callee, inLoop, argIdx -> argVar) across ALL decls.
        allCalls = collectAllModuleCalls ownerTag moduleFns decls
        -- Check whether every call to `fnName` comes from a GoFunctionDecl (never GoCachedValue/GoInitDecl
        -- passing an unhoisted call without rewriting; actually we rewrite ALL call sites in all decls!).
        -- Step 3: Propagate upward through module-private callers that call a target inside a loop
        -- while forwarding one of their own read-only `[]int64` params!
        chainParams :: Map String Int
        chainParams = propagateUp moduleFns nonCallRefs allCalls seedTargets

        -- Filter to targets actually reached via at least one loop call site.
        calledInLoop :: Set String
        calledInLoop = Set.fromFoldable $ Array.mapMaybe
          (\c -> if c.inLoop && Map.member c.callee chainParams then Just c.callee else Nothing)
          allCalls

        activeFns :: Map String Int
        activeFns =
          if Set.isEmpty calledInLoop then Map.empty
          else
            -- Keep only functions in `chainParams` that are either called in a loop
            -- or transitively lead to a function called in a loop.
            filterActive chainParams allCalls calledInLoop
      in
        if Map.isEmpty activeFns then decls
        else map (rewriteDecl ownerTag activeFns) decls

-- Find the first read-only `[]int64` parameter `p` of `fn` that appears inside
-- `gopurs_runtime.AllInt32(p[...])` or `gopurs_runtime.AllInt32(p)` in `fn.body`.
findAllInt32Param :: FnDeclRec -> Maybe (Tuple String Int)
findAllInt32Param fn =
  let
    int64Params = Array.mapMaybe
      (\(Tuple i (Tuple p ty)) -> if ty == TypeNativeArray TypeInt64 then Just (Tuple p i) else Nothing)
      (Array.mapWithIndex Tuple fn.params)
  in
    Array.findMap
      (\(Tuple p i) ->
        if exprHasAllInt32On p fn.body && sliceParamIsReadOnly p fn.body then Just (Tuple fn.name.name i)
        else Nothing)
      int64Params

exprHasAllInt32On :: String -> GoExpr -> Boolean
exprHasAllInt32On param = go
  where
  pat1 = Pattern ("gopurs_runtime.AllInt32(" <> param <> "[")
  pat2 = Pattern ("gopurs_runtime.AllInt32(" <> param <> ")")
  go = case _ of
    GoRaw { text } -> String.contains pat1 text || String.contains pat2 text
    GoBlock ss -> Array.any go ss
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoFor _ ss -> Array.any go ss
    GoForRange _ ss -> Array.any go ss
    GoFuncBlock _ ss _ -> Array.any go ss
    GoFuncLit _ ss r _ -> Array.any go ss || go r
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    GoCall f as -> go f || Array.any go as
    _ -> false

sliceParamIsReadOnly :: String -> GoExpr -> Boolean
sliceParamIsReadOnly param body = not (go body)
  where
  -- Fail closed if any mutation to `param[...]` or risky runtime call on `param` appears.
  rawMutates t =
    rawMentionsWord param t
      && (String.contains (Pattern (param <> "[")) t && String.contains (Pattern " = ") t
            || String.contains (Pattern "InPlace") t
            || String.contains (Pattern "copy(") t)
  go = case _ of
    GoMutate lhs rhs ->
      String.contains (Pattern (param <> "[")) lhs
        || lhs == param && case rhs of
             GoVar _ -> false
             _ -> true
        || go rhs
    GoRaw { text } -> rawMutates text
    GoCall (GoVar "copy") args | Array.index args 0 == Just (GoVar param) -> true
    GoCall (GoSelector (GoVar "gopurs_runtime") m) args
      | String.contains (Pattern "InPlace") m && Array.any (\a -> a == GoVar param) args -> true
    GoBlock ss -> Array.any go ss
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoFor _ ss -> Array.any go ss
    GoForRange _ ss -> Array.any go ss
    GoFuncBlock _ ss _ -> Array.any go ss
    GoFuncLit _ ss r _ -> Array.any go ss || go r
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoCall f as -> go f || Array.any go as
    _ -> false

type CallSiteRec =
  { caller :: Maybe String
  , callee :: String
  , inLoop :: Boolean
  , args :: Array GoExpr
  }

collectAllModuleCalls :: String -> Map String FnDeclRec -> Array GoDecl -> Array CallSiteRec
collectAllModuleCalls ownerTag moduleFns = Array.concatMap goDecl
  where
  goDecl = case _ of
    GoFunctionDecl fn -> goExpr (Just fn.name.name) false fn.body
    GoCachedValue b -> goExpr Nothing false b.expression
    GoInitDecl _ e -> goExpr Nothing false e
    _ -> []

  goExpr caller inLoop = case _ of
    GoCall (GoRef (SymbolReference sym)) args | sym.owner == ownerTag && Map.member sym.name moduleFns ->
      [ { caller, callee: sym.name, inLoop, args } ] <> Array.concatMap (goExpr caller inLoop) args
    GoBlock ss -> Array.concatMap (goExpr caller inLoop) ss
    GoIfElse c y n -> goExpr caller inLoop c <> Array.concatMap (goExpr caller inLoop) y <> Array.concatMap (goExpr caller inLoop) n
    GoFor _ ss -> Array.concatMap (goExpr caller true) ss
    GoForRange _ ss -> Array.concatMap (goExpr caller true) ss
    GoFuncBlock _ ss _ -> Array.concatMap (goExpr caller inLoop) ss
    GoFuncLit _ ss r _ -> Array.concatMap (goExpr caller inLoop) ss <> goExpr caller inLoop r
    GoReturn e -> goExpr caller inLoop e
    GoAssign _ e -> goExpr caller inLoop e
    GoMutate _ e -> goExpr caller inLoop e
    GoCall f as -> goExpr caller inLoop f <> Array.concatMap (goExpr caller inLoop) as
    GoBinOp _ l r -> goExpr caller inLoop l <> goExpr caller inLoop r
    GoPrefixOp _ e -> goExpr caller inLoop e
    GoSelector e _ -> goExpr caller inLoop e
    GoTypeApply f _ -> goExpr caller inLoop f
    GoIndex e i -> goExpr caller inLoop e <> goExpr caller inLoop i
    GoStructValue _ _ as -> Array.concatMap (goExpr caller inLoop) as
    GoConstructor _ _ _ as -> Array.concatMap (goExpr caller inLoop) as
    GoRecordDict _ ps -> Array.concatMap (goExpr caller inLoop <<< snd) ps
    GoRecordUpdateNative _ o ps -> goExpr caller inLoop o <> Array.concatMap (goExpr caller inLoop <<< snd) ps
    GoIIFE _ b bd -> goExpr caller inLoop b <> goExpr caller inLoop bd
    GoBranch bs d -> Array.concatMap (\(Tuple c v) -> goExpr caller inLoop c <> goExpr caller inLoop v) bs <> goExpr caller inLoop d
    _ -> []

propagateUp :: Map String FnDeclRec -> Set String -> Array CallSiteRec -> Map String Int -> Map String Int
propagateUp moduleFns nonCallRefs allCalls = fix
  where
  fix cur =
    let
      next = foldl
        (\acc c -> case c.caller, Map.lookup c.callee cur of
          Just callerName, Just calleeParamIdx
            | not (Map.member callerName acc)
            , isLocalLiftedName callerName
            , not (Set.member callerName nonCallRefs) ->
                case Map.lookup callerName moduleFns, Array.index c.args calleeParamIdx of
                  Just callerFn, Just (GoVar argVar) ->
                    case Array.findIndex (\(Tuple p ty) -> p == argVar && ty == TypeNativeArray TypeInt64) callerFn.params of
                      Just callerParamIdx | sliceParamIsReadOnly argVar callerFn.body ->
                        Map.insert callerName callerParamIdx acc
                      _ -> acc
                  _, _ -> acc
          _, _ -> acc)
        cur
        allCalls
    in if Map.size next == Map.size cur then cur else fix next

filterActive :: Map String Int -> Array CallSiteRec -> Set String -> Map String Int
filterActive chainParams allCalls calledInLoop =
  let
    -- Keep every fn in `chainParams` that is in `calledInLoop` or calls a kept fn.
    grow cur =
      let
        next = foldl
          (\acc c -> case c.caller of
            Just callerName | Map.member callerName chainParams && Set.member c.callee cur -> Set.insert callerName acc
            _ -> acc)
          cur
          allCalls
      in if Set.size next == Set.size cur then cur else grow next
    keepSet = grow calledInLoop
  in Map.filterKeys (\k -> Set.member k keepSet) chainParams

rewriteDecl :: String -> Map String Int -> GoDecl -> GoDecl
rewriteDecl ownerTag activeFns = case _ of
  GoFunctionDecl fn | fn.name.owner == ownerTag ->
    case Map.lookup fn.name.name activeFns of
      Just myParamIdx ->
        let
          myParamName = case Array.index fn.params myParamIdx of
            Just (Tuple p _) -> p
            Nothing -> ""
          newParams = Array.snoc fn.params (Tuple "__st_all32" TypeBool)
          body1 = rewriteExpr ownerTag activeFns (Just myParamName) fn.body
        in GoFunctionDecl (fn { params = newParams, body = body1 })
      Nothing ->
        GoFunctionDecl (fn { body = rewriteExpr ownerTag activeFns Nothing fn.body })
  GoCachedValue b ->
    GoCachedValue (b { expression = rewriteExpr ownerTag activeFns Nothing b.expression })
  GoInitDecl sym e ->
    GoInitDecl sym (rewriteExpr ownerTag activeFns Nothing e)
  other -> other

rewriteExpr :: String -> Map String Int -> Maybe String -> GoExpr -> GoExpr
rewriteExpr ownerTag activeFns mbMyParam = go
  where
  rewriteAllInt32Raw param text =
    let
      prefix = "gopurs_runtime.AllInt32(" <> param
    in
      if not (String.contains (Pattern prefix) text) then text
      else rewriteOccurrences prefix text

  rewriteOccurrences prefix txt = case String.indexOf (Pattern prefix) txt of
    Nothing -> txt
    Just idx ->
      let
        before = String.take idx txt
        rest = String.drop idx txt
      in case findMatchingCloseParen 0 0 rest of
        Nothing -> txt
        Just closeIdx ->
          let
            callStr = String.take (closeIdx + 1) rest
            after = String.drop (closeIdx + 1) rest
          in before <> "(__st_all32 || " <> callStr <> ")" <> rewriteOccurrences prefix after

  findMatchingCloseParen depth i s
    | i >= String.length s = Nothing
    | otherwise =
        let ch = String.take 1 (String.drop i s)
        in if ch == "(" then findMatchingCloseParen (depth + 1) (i + 1) s
           else if ch == ")" then
             if depth == 1 then Just i
             else findMatchingCloseParen (depth - 1) (i + 1) s
           else findMatchingCloseParen depth (i + 1) s

  go = case _ of
    GoRaw r -> case mbMyParam of
      Just p -> GoRaw (r { text = rewriteAllInt32Raw p r.text })
      Nothing -> GoRaw r
    GoCall (GoRef (SymbolReference sym)) args
      | sym.owner == ownerTag
      , Just calleeParamIdx <- Map.lookup sym.name activeFns ->
          let
            args' = map go args
            flagExpr = case Array.index args' calleeParamIdx of
              Just (GoVar v) | mbMyParam == Just v -> GoVar "__st_all32"
              Just (GoVar v) -> GoCall (GoSelector (GoVar "gopurs_runtime") "AllInt32") [ GoVar v ]
              _ -> rawGo "false"
          in GoCall (GoRef (SymbolReference sym)) (Array.snoc args' flagExpr)
    GoBlock ss -> GoBlock (map go ss)
    GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
    GoFor lbl ss -> GoFor lbl (map go ss)
    GoForRange hdr ss -> GoForRange hdr (map go ss)
    GoReturn e -> GoReturn (go e)
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    GoCall f as -> GoCall (go f) (map go as)
    GoTypeApply f tys -> GoTypeApply (go f) tys
    GoSelector e s -> GoSelector (go e) s
    GoFuncBlock ps ss rt -> GoFuncBlock ps (map go ss) rt
    GoFuncLit ps ss r rt -> GoFuncLit ps (map go ss) (go r) rt
    GoConstructor t s tys as -> GoConstructor t s tys (map go as)
    GoConstructorDict t as -> GoConstructorDict t (map go as)
    GoConstructorAccess o s tys i b -> GoConstructorAccess (go o) s tys i b
    GoBoxStructPointer h e -> GoBoxStructPointer h (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoStructValue n tys as -> GoStructValue n tys (map go as)
    GoRecordDict ty ps -> GoRecordDict ty (map (map go) ps)
    GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (go o) (map (map go) ps)
    GoRecordUpdateDict o ps -> GoRecordUpdateDict (go o) (map (map go) ps)
    GoRecordUpdateStatic o sz u1 u2 -> GoRecordUpdateStatic (go o) sz (map (map go) u1) (map (map go) u2)
    GoRecordAccess o f -> GoRecordAccess (go o) f
    GoStructAccess o f -> GoStructAccess (go o) f
    GoRecordFieldAccess o f -> GoRecordFieldAccess (go o) f
    GoRecordAccessStatic o sz i -> GoRecordAccessStatic (go o) sz i
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoIndex e i -> GoIndex (go e) (go i)
    GoIIFE k b bd -> GoIIFE k (go b) (go bd)
    GoLetRec bs bd -> GoLetRec (map (map go) bs) (go bd)
    GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (go c) (go v)) bs) (go d)
    other -> other
