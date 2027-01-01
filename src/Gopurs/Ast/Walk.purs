-- | Shared Go AST traversal, identifier, and statement-block helpers used
-- | across optimization passes.
module Gopurs.Ast.Walk
  ( allGoExprChildren
  , anyGoExprChild
  , containsIdent
  , exprMentionsIdent
  , flattenBlocks
  , foldGoExprChildren
  , isIdentChar
  , isIdentStartChar
  , isSimpleIdent
  , mapGoExprChildren
  , normField
  , rawBraceBalance
  , rawBraceDelta
  , takeBracedGroup
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.CodeUnits as CU
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoExpr(..), recordFieldName)
import Gopurs.Ast.GoSymbol (GoReference(..))

-- | Whether a character can start a Go identifier (`[A-Za-z_]`).
isIdentStartChar :: Char -> Boolean
isIdentStartChar c =
  (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'

-- | Whether a character can continue a Go identifier (`[A-Za-z0-9_]`).
isIdentChar :: Char -> Boolean
isIdentChar c =
  isIdentStartChar c || (c >= '0' && c <= '9')

-- | True when `s` is a non-empty plain Go identifier (`[A-Za-z_][A-Za-z0-9_]*`).
isSimpleIdent :: String -> Boolean
isSimpleIdent s =
  let
    len = CU.length s
  in
    len > 0 && checkStart (CU.charAt 0 s) && checkRest 1
  where
  checkStart = case _ of
    Just c -> isIdentStartChar c
    Nothing -> false

  checkRest i
    | i >= CU.length s = true
    | otherwise = case CU.charAt i s of
        Just c | isIdentChar c -> checkRest (i + 1)
        _ -> false

-- | True when `ident` appears in `text` as a whole identifier token
-- | (not bordered on either side by an identifier character).
containsIdent :: String -> String -> Boolean
containsIdent ident text =
  if idLen == 0 then false
  else search 0
  where
  idLen = CU.length ident
  txtLen = CU.length text
  pat = Pattern ident

  search pos
    | pos + idLen > txtLen = false
    | otherwise = case CU.indexOf' pat pos text of
        Nothing -> false
        Just idx ->
          let
            prevOk = idx == 0 || case CU.charAt (idx - 1) text of
              Just c -> not (isIdentChar c)
              Nothing -> true
            nextPos = idx + idLen
            nextOk = nextPos >= txtLen || case CU.charAt nextPos text of
              Just c -> not (isIdentChar c)
              Nothing -> true
          in
            if prevOk && nextOk then true
            else search (idx + 1)

-- | Normalize a PureScript record label to its Go struct field name (`P_...`).
normField :: String -> String
normField f =
  if String.indexOf (Pattern "P_") f == Just 0 then f
  else recordFieldName f

-- | Recursively flatten nested `GoBlock` statements into a flat statement list.
flattenBlocks :: Array GoExpr -> Array GoExpr
flattenBlocks = Array.concatMap case _ of
  GoBlock inner -> flattenBlocks inner
  other -> [ other ]

-- | Scan raw Go source text for lexical `{` / `}` braces outside string
-- | literals (`"..."`, `` `...` ``), rune literals (`'...'`), and comments
-- | (`//...`, `/*...*/`).
-- |
-- | Returns:
-- | - `minDelta`: the lowest running brace depth reached during the snippet
-- |   (negative when the snippet closes an enclosing brace before reopening,
-- |   such as `}`, `} }`, or `} else {`), and
-- | - `endDelta`: the net change in brace depth at the end of the snippet.
rawBraceBalance :: String -> { minDelta :: Int, endDelta :: Int }
rawBraceBalance text
  | text == "{" = { minDelta: 0, endDelta: 1 }
  | text == "}" = { minDelta: -1, endDelta: -1 }
  | text == "} }" = { minDelta: -2, endDelta: -2 }
  | otherwise = go 0 0 0 0
  where
  len = CU.length text

  go :: Int -> Int -> Int -> Int -> { minDelta :: Int, endDelta :: Int }
  go mode i cur minD
    | i >= len = { minDelta: minD, endDelta: cur }
    | otherwise = case mode of
        0 -> case CU.charAt i text of
          Just '"' -> go 1 (i + 1) cur minD
          Just '`' -> go 2 (i + 1) cur minD
          Just '\'' -> go 3 (i + 1) cur minD
          Just '/' -> case CU.charAt (i + 1) text of
            Just '/' -> go 4 (i + 2) cur minD
            Just '*' -> go 5 (i + 2) cur minD
            _ -> go 0 (i + 1) cur minD
          Just '{' -> go 0 (i + 1) (cur + 1) minD
          Just '}' ->
            let nextCur = cur - 1
            in go 0 (i + 1) nextCur (min minD nextCur)
          _ -> go 0 (i + 1) cur minD
        1 -> case CU.charAt i text of
          Just '\\' -> go 1 (i + 2) cur minD
          Just '"' -> go 0 (i + 1) cur minD
          _ -> go 1 (i + 1) cur minD
        2 -> case CU.charAt i text of
          Just '`' -> go 0 (i + 1) cur minD
          _ -> go 2 (i + 1) cur minD
        3 -> case CU.charAt i text of
          Just '\\' -> go 3 (i + 2) cur minD
          Just '\'' -> go 0 (i + 1) cur minD
          _ -> go 3 (i + 1) cur minD
        4 -> case CU.charAt i text of
          Just '\n' -> go 0 (i + 1) cur minD
          _ -> go 4 (i + 1) cur minD
        _ -> case CU.charAt i text of
          Just '*' -> case CU.charAt (i + 1) text of
            Just '/' -> go 0 (i + 2) cur minD
            _ -> go 5 (i + 1) cur minD
          _ -> go 5 (i + 1) cur minD

-- | Net lexical `{` / `}` brace delta of a raw Go snippet.
rawBraceDelta :: String -> Int
rawBraceDelta text = (rawBraceBalance text).endDelta

-- | Extract a balanced raw `{ ... }` statement group starting at `startIdx`,
-- | tracking nested raw block headers (`switch ... {`, `if ... {`, `} }`, etc.).
takeBracedGroup :: Int -> Array GoExpr -> Maybe { inner :: Array GoExpr, nextIdx :: Int }
takeBracedGroup startIdx arr = case Array.index arr startIdx of
  Just (GoRaw r) | String.trim r.text == "{" -> go (startIdx + 1) 1 []
  _ -> Nothing
  where
  go i depth acc = case Array.index arr i of
    Nothing -> Nothing
    Just stmt@(GoRaw r) ->
      let
        t = String.trim r.text
        bal = rawBraceBalance r.text
      in
        if depth == 1 && t == "}" then
          Just { inner: acc, nextIdx: i + 1 }
        else if depth + bal.minDelta <= 0 then
          Nothing
        else
          go (i + 1) (depth + bal.endDelta) (Array.snoc acc stmt)
    Just stmt -> go (i + 1) depth (Array.snoc acc stmt)

-- | True when `target` is referenced anywhere inside `expr` (including raw Go
-- | snippets, `for range` headers, and nested blocks/closures).
exprMentionsIdent :: String -> GoExpr -> Boolean
exprMentionsIdent target = go
  where
  go = case _ of
    GoVar v -> v == target
    GoRef (LocalReference v) -> v == target
    GoRaw { text } -> containsIdent target text
    GoAssign v rhs -> v == target || go rhs
    GoMutate v rhs -> containsIdent target v || go rhs
    GoForRange h ss -> containsIdent target h || Array.any go ss
    GoIIFE v b body -> v == target || go b || go body
    GoLetRec bs body -> Array.any (\(Tuple v e) -> v == target || go e) bs || go body
    other -> anyGoExprChild go other

-- | Apply `f` to every immediate `GoExpr` child of a node, preserving all
-- | metadata, names, labels, and types.
mapGoExprChildren :: (GoExpr -> GoExpr) -> GoExpr -> GoExpr
mapGoExprChildren f = case _ of
  GoCall fn args -> GoCall (f fn) (map f args)
  GoTypeApply fn tys -> GoTypeApply (f fn) tys
  GoSelector e fld -> GoSelector (f e) fld
  GoBlock ss -> GoBlock (map f ss)
  GoReturn e -> GoReturn (f e)
  GoAssign lhs rhs -> GoAssign lhs (f rhs)
  GoRecordDict ty ps -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (f v)) ps)
  GoRecordUpdateDict base ps -> GoRecordUpdateDict (f base) (map (\(Tuple k v) -> Tuple k (f v)) ps)
  GoRecordUpdateStatic base shape u1 u2 ->
    GoRecordUpdateStatic (f base) shape
      (map (\(Tuple k v) -> Tuple k (f v)) u1)
      (map (\(Tuple k v) -> Tuple k (f v)) u2)
  GoRecordUpdateNative ty base ps -> GoRecordUpdateNative ty (f base) (map (\(Tuple k v) -> Tuple k (f v)) ps)
  GoIIFE v b body -> GoIIFE v (f b) (f body)
  GoLetRec bs body -> GoLetRec (map (\(Tuple k v) -> Tuple k (f v)) bs) (f body)
  GoRecordAccess e fld -> GoRecordAccess (f e) fld
  GoStructAccess e fld -> GoStructAccess (f e) fld
  GoRecordFieldAccess e fld -> GoRecordFieldAccess (f e) fld
  GoRecordAccessStatic e a b -> GoRecordAccessStatic (f e) a b
  GoConstructor tag sym tys args -> GoConstructor tag sym tys (map f args)
  GoConstructorDict tag args -> GoConstructorDict tag (map f args)
  GoConstructorAccess e sym tys i b -> GoConstructorAccess (f e) sym tys i b
  GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (f c) (f v)) bs) (f d)
  GoBinOp op l r -> GoBinOp op (f l) (f r)
  GoPrefixOp op e -> GoPrefixOp op (f e)
  GoTypeAssertion e ty -> GoTypeAssertion (f e) ty
  GoIndex e i -> GoIndex (f e) (f i)
  GoBoxStructPointer s e -> GoBoxStructPointer s (f e)
  GoBoxIntArray e -> GoBoxIntArray (f e)
  GoUnboxIntArray e -> GoUnboxIntArray (f e)
  GoFreshFilterArray e -> GoFreshFilterArray (f e)
  GoFor lbl ss -> GoFor lbl (map f ss)
  GoForRange hdr ss -> GoForRange hdr (map f ss)
  GoMutate lhs rhs -> GoMutate lhs (f rhs)
  GoIfElse c y n -> GoIfElse (f c) (map f y) (map f n)
  GoFuncBlock ps ss ty -> GoFuncBlock ps (map f ss) ty
  GoFuncLit ps ss ret ty -> GoFuncLit ps (map f ss) (f ret) ty
  GoStructValue nm tys args -> GoStructValue nm tys (map f args)
  leaf -> leaf

-- | True when `p` holds for at least one immediate `GoExpr` child of a node.
anyGoExprChild :: (GoExpr -> Boolean) -> GoExpr -> Boolean
anyGoExprChild p = case _ of
  GoCall fn args -> p fn || Array.any p args
  GoTypeApply fn _ -> p fn
  GoSelector e _ -> p e
  GoBlock ss -> Array.any p ss
  GoReturn e -> p e
  GoAssign _ rhs -> p rhs
  GoRecordDict _ ps -> Array.any (p <<< snd) ps
  GoRecordUpdateDict base ps -> p base || Array.any (p <<< snd) ps
  GoRecordUpdateStatic base _ u1 u2 -> p base || Array.any (p <<< snd) u1 || Array.any (p <<< snd) u2
  GoRecordUpdateNative _ base ps -> p base || Array.any (p <<< snd) ps
  GoIIFE _ b body -> p b || p body
  GoLetRec bs body -> Array.any (p <<< snd) bs || p body
  GoRecordAccess e _ -> p e
  GoStructAccess e _ -> p e
  GoRecordFieldAccess e _ -> p e
  GoRecordAccessStatic e _ _ -> p e
  GoConstructor _ _ _ args -> Array.any p args
  GoConstructorDict _ args -> Array.any p args
  GoConstructorAccess e _ _ _ _ -> p e
  GoBranch bs d -> Array.any (\(Tuple c v) -> p c || p v) bs || p d
  GoBinOp _ l r -> p l || p r
  GoPrefixOp _ e -> p e
  GoTypeAssertion e _ -> p e
  GoIndex e i -> p e || p i
  GoBoxStructPointer _ e -> p e
  GoBoxIntArray e -> p e
  GoUnboxIntArray e -> p e
  GoFreshFilterArray e -> p e
  GoFor _ ss -> Array.any p ss
  GoForRange _ ss -> Array.any p ss
  GoMutate _ rhs -> p rhs
  GoIfElse c y n -> p c || Array.any p y || Array.any p n
  GoFuncBlock _ ss _ -> Array.any p ss
  GoFuncLit _ ss ret _ -> Array.any p ss || p ret
  GoStructValue _ _ args -> Array.any p args
  _ -> false

-- | True when `p` holds for every immediate `GoExpr` child of a node.
allGoExprChildren :: (GoExpr -> Boolean) -> GoExpr -> Boolean
allGoExprChildren p = not <<< anyGoExprChild (not <<< p)

-- | Left fold over all immediate `GoExpr` children of a node.
foldGoExprChildren :: forall a. (a -> GoExpr -> a) -> a -> GoExpr -> a
foldGoExprChildren f acc = case _ of
  GoCall fn args -> foldl f (f acc fn) args
  GoTypeApply fn _ -> f acc fn
  GoSelector e _ -> f acc e
  GoBlock ss -> foldl f acc ss
  GoReturn e -> f acc e
  GoAssign _ rhs -> f acc rhs
  GoRecordDict _ ps -> foldl (\a (Tuple _ v) -> f a v) acc ps
  GoRecordUpdateDict base ps -> foldl (\a (Tuple _ v) -> f a v) (f acc base) ps
  GoRecordUpdateStatic base _ u1 u2 ->
    let
      a1 = foldl (\a (Tuple _ v) -> f a v) (f acc base) u1
    in
      foldl (\a (Tuple _ v) -> f a v) a1 u2
  GoRecordUpdateNative _ base ps -> foldl (\a (Tuple _ v) -> f a v) (f acc base) ps
  GoIIFE _ b body -> f (f acc b) body
  GoLetRec bs body -> f (foldl (\a (Tuple _ v) -> f a v) acc bs) body
  GoRecordAccess e _ -> f acc e
  GoStructAccess e _ -> f acc e
  GoRecordFieldAccess e _ -> f acc e
  GoRecordAccessStatic e _ _ -> f acc e
  GoConstructor _ _ _ args -> foldl f acc args
  GoConstructorDict _ args -> foldl f acc args
  GoConstructorAccess e _ _ _ _ -> f acc e
  GoBranch bs d -> f (foldl (\a (Tuple c v) -> f (f a c) v) acc bs) d
  GoBinOp _ l r -> f (f acc l) r
  GoPrefixOp _ e -> f acc e
  GoTypeAssertion e _ -> f acc e
  GoIndex e i -> f (f acc e) i
  GoBoxStructPointer _ e -> f acc e
  GoBoxIntArray e -> f acc e
  GoUnboxIntArray e -> f acc e
  GoFreshFilterArray e -> f acc e
  GoFor _ ss -> foldl f acc ss
  GoForRange _ ss -> foldl f acc ss
  GoMutate _ rhs -> f acc rhs
  GoIfElse c y n -> foldl f (foldl f (f acc c) y) n
  GoFuncBlock _ ss _ -> foldl f acc ss
  GoFuncLit _ ss ret _ -> f (foldl f acc ss) ret
  GoStructValue _ _ args -> foldl f acc args
  _ -> acc
