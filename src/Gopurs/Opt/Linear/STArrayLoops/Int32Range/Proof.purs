module Gopurs.Opt.Linear.STArrayLoops.Int32Range.Proof
  ( Int32Key(..)
  , intLitOf
  , isProvenInt32
  , isSignedInt32
  , matchGuardedMul
  , rawCouldMutateOrAddr
  , simplifyProvenInt32Muls
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), recordFieldName)
import Gopurs.Ast.Walk (anyGoExprChild, foldGoExprChildren, isSimpleIdent, mapGoExprChildren)

data Int32Key
  = ScalarKey String
  | FieldKey String String

derive instance eqInt32Key :: Eq Int32Key
derive instance ordInt32Key :: Ord Int32Key

type Int32Scan =
  { declared :: Set String
  , tainted :: Set String
  , recordTainted :: Set String
  , writes :: Map Int32Key (Array GoExpr)
  , recFields :: Map String (Set String)
  , recCopies :: Map String (Array (Tuple String (Set String)))
  }

simplifyProvenInt32Muls :: Set String -> Set String -> Set String -> GoExpr -> GoExpr
simplifyProvenInt32Muls paramNames provenInt32Params int32Slices body =
  if not (hasGuardedMul body) then body
  else
    let proven = computeProvenInt32 paramNames provenInt32Params int32Slices body
    in
      if Set.isEmpty proven then body
      else rewriteGuardedMuls int32Slices proven body

hasGuardedMul :: GoExpr -> Boolean
hasGuardedMul = go
  where
  go = case _ of
    expr@(GoCall _ _) | matchGuardedMul expr /= Nothing -> true
    other -> anyGoExprChild go other

matchGuardedMul :: GoExpr -> Maybe { checkedSide :: String, shift :: Int, lhs :: GoExpr, rhs :: GoExpr }
matchGuardedMul = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") fn)
    [ lhs, rhs, GoBinOp "<<" (GoCall (GoVar "int64") [ GoInt 1 ]) (GoInt shift) ]
    | fn == "IntMulGuardedLeft" ->
        Just { checkedSide: "guardedLeft", shift, lhs, rhs }
    | fn == "IntMulGuardedRight" ->
        Just { checkedSide: "guardedRight", shift, lhs, rhs }
  GoCall
    (GoFuncBlock [ Tuple "guardedLeft" TypeInt64, Tuple "guardedRight" TypeInt64 ]
      [ GoIfElse
          (GoBinOp "<="
            (GoCall (GoVar "uint64")
              [ GoBinOp "+" (GoVar checkedSide)
                  (GoBinOp "<<" (GoCall (GoVar "int64") [ GoInt 1 ]) (GoInt shift))
              ])
            (GoBinOp "<<" (GoCall (GoVar "uint64") [ GoInt 2 ]) (GoInt shift2)))
          [ GoReturn
              (GoCall (GoVar "int64")
                [ GoCall (GoVar "int32") [ GoBinOp "*" (GoVar "guardedLeft") (GoVar "guardedRight") ] ])
          ]
          []
      , GoReturn
          (GoCall (GoSelector (GoVar "gopurs_runtime") mulFn) [ GoVar "guardedLeft", GoVar "guardedRight" ])
      ]
      TypeInt64)
    [ lhs, rhs ]
    | shift == shift2
    , (checkedSide == "guardedLeft" || checkedSide == "guardedRight")
    , (mulFn == "IntMul" || mulFn == "IntMulSlow") ->
        Just { checkedSide, shift, lhs, rhs }
  _ -> Nothing

computeProvenInt32 :: Set String -> Set String -> Set String -> GoExpr -> Set Int32Key
computeProvenInt32 paramNames provenInt32Params int32Slices root =
  let
    unprovenParams = Set.difference paramNames provenInt32Params
    initWrites = Map.fromFoldable $ map (\p -> Tuple (ScalarKey p) [ GoInt 0 ]) (Set.toUnfoldable provenInt32Params :: Array String)
    initScan :: Int32Scan
    initScan =
      { declared: provenInt32Params
      , tainted: unprovenParams
      , recordTainted: paramNames
      , writes: initWrites
      , recFields: Map.empty
      , recCopies: Map.empty
      }
    scan = scanInt32Writes initScan root
    -- Propagate known record fields across copy edges (e.g. arg -> state -> parameter)
    propagatedFields = propagateRecFields scan.recCopies scan.recFields
    -- Materialize copy edges into per-field writes on clean record variables
    allWrites = foldl
      (\ws (Tuple dst copies) ->
        if Set.member dst scan.tainted || Set.member dst scan.recordTainted then ws
        else
          let dstFields = fromMaybe Set.empty (Map.lookup dst propagatedFields)
          in foldl
            (\ws1 (Tuple src excluded) ->
              foldl
                (\ws2 f ->
                  if Set.member f excluded then ws2
                  else Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) (GoStructAccess (GoVar src) f))) (FieldKey dst f) ws2)
                ws1
                (Set.toUnfoldable dstFields :: Array String))
            ws
            copies)
      scan.writes
      (Map.toUnfoldable scan.recCopies :: Array (Tuple String (Array (Tuple String (Set String)))))

    candidates :: Set Int32Key
    candidates = Set.filter isEligible (Map.keys allWrites)
      where
      isEligible = case _ of
        ScalarKey v -> Set.member v scan.declared && not (Set.member v scan.tainted)
        FieldKey v _ -> Set.member v scan.declared && not (Set.member v scan.tainted) && not (Set.member v scan.recordTainted)

    fixpoint current =
      let
        next = Set.filter
          (\k -> case Map.lookup k allWrites of
            Just ws | not (Array.null ws) -> Array.all (isProvenInt32 int32Slices current) ws
            _ -> false)
          current
      in
        if Set.size next == Set.size current then next else fixpoint next
  in
    fixpoint candidates

scanInt32Writes :: Int32Scan -> GoExpr -> Int32Scan
scanInt32Writes = walk
  where
  addWrite k e st =
    st { writes = Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) e)) k st.writes }

  addRecField v f st =
    st { recFields = Map.alter (\cur -> Just (Set.insert f (fromMaybe Set.empty cur))) v st.recFields }

  addRecCopy dst src excluded st =
    st { recCopies = Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) (Tuple src excluded))) dst st.recCopies }

  recordWriteToVar v rhs st = case rhs of
    GoRecordDict _ props ->
      foldl (\s (Tuple f e) ->
        let fn = recordFieldName f
        in addRecField v fn (addWrite (FieldKey v fn) e s))
        st
        props
    GoRecordUpdateNative _ (GoVar src) props ->
      let
        updFields = Set.fromFoldable (map (recordFieldName <<< fst) props)
        s1 = addRecCopy v src updFields st
      in foldl (\s (Tuple f e) ->
        let fn = recordFieldName f
        in addRecField v fn (addWrite (FieldKey v fn) e s))
        s1
        props
    GoVar src ->
      addRecCopy v src Set.empty (addWrite (ScalarKey v) rhs st)
    _ ->
      let s1 = addWrite (ScalarKey v) rhs st
      in s1 { recordTainted = Set.insert v s1.recordTainted }

  declareVar v mbRhs st =
    if Set.member v st.declared || Set.member v st.tainted then
      st { tainted = Set.insert v st.tainted, recordTainted = Set.insert v st.recordTainted }
    else
      let s1 = st { declared = Set.insert v st.declared }
      in case mbRhs of
        Just rhs -> recordWriteToVar v rhs s1
        Nothing -> addWrite (ScalarKey v) (GoInt 0) (s1 { recordTainted = Set.insert v s1.recordTainted })

  taintAll tokens st =
    foldl (\s v -> s { tainted = Set.insert v s.tainted, recordTainted = Set.insert v s.recordTainted }) st tokens

  walkMany st xs = foldl walk st xs

  walk st = case _ of
    GoAssign v rhs ->
      walk (declareVar v (Just rhs) st) rhs
    GoMutate lhs rhs ->
      let
        st1 =
          if lhs == "_" then st
          else if isSimpleIdent lhs then recordWriteToVar lhs rhs st
          else case String.split (Pattern ".") lhs of
            [ v, f ] | isSimpleIdent v && isSimpleIdent f ->
              addRecField v f (addWrite (FieldKey v f) rhs st)
            _ ->
              case String.stripPrefix (Pattern "var ") lhs of
                Just rest -> case String.stripSuffix (Pattern " int64") rest of
                  Just v | isSimpleIdent v -> declareVar v (Just rhs) st
                  _ -> taintAll (extractIdentTokens lhs) st
                Nothing -> st
      in walk st1 rhs
    GoPrefixOp "&" (GoVar v) ->
      st { tainted = Set.insert v st.tainted, recordTainted = Set.insert v st.recordTainted }
    GoRaw { text } ->
      let t = String.trim text
      in case String.stripPrefix (Pattern "var ") t of
        Just rest ->
          case String.stripSuffix (Pattern " int64") rest of
            Just v | isSimpleIdent v -> declareVar v Nothing st
            _ -> case String.split (Pattern " int64 = ") rest of
              [ v, rhsStr ] | isSimpleIdent v && isSimpleIdent (String.trim rhsStr) ->
                declareVar v (Just (GoVar (String.trim rhsStr))) st
              _ -> taintAll (extractIdentTokens rest) st
        Nothing ->
          case String.stripPrefix (Pattern "_ = ") t of
            Just _ -> st
            Nothing ->
              if rawCouldMutateOrAddr t then taintAll (extractIdentTokens t) st
              else st
    GoForRange hdr ss -> walkMany (taintAll (extractIdentTokens hdr) st) ss
    GoFuncBlock ps ss _ -> walkMany (taintAll (map fst ps) st) ss
    GoFuncLit ps ss ret _ -> walk (walkMany (taintAll (map fst ps) st) ss) ret
    GoIIFE k b bd -> walk (walk (taintAll [ k ] st) b) bd
    GoLetRec bs bd -> walk (walkMany (taintAll (map fst bs) st) (map snd bs)) bd
    other -> foldGoExprChildren walk st other

propagateRecFields
  :: Map String (Array (Tuple String (Set String)))
  -> Map String (Set String)
  -> Map String (Set String)
propagateRecFields copies = goProp
  where
  edges = Map.toUnfoldable copies :: Array (Tuple String (Array (Tuple String (Set String))))

  goProp cur =
    let
      step m (Tuple dst cs) =
        let
          extra = foldl (\acc (Tuple src _) -> Set.union acc (fromMaybe Set.empty (Map.lookup src cur))) Set.empty cs
        in if Set.isEmpty extra then m
           else Map.alter (\prev -> Just (Set.union (fromMaybe Set.empty prev) extra)) dst m
      next = foldl step cur edges
    in if next == cur then cur else goProp next

rawCouldMutateOrAddr :: String -> Boolean
rawCouldMutateOrAddr t =
  String.contains (Pattern ":=") t
    || String.contains (Pattern " = ") t
    || String.contains (Pattern "+=") t
    || String.contains (Pattern "-=") t
    || String.contains (Pattern "*=") t
    || String.contains (Pattern "/=") t
    || String.contains (Pattern "%=") t
    || String.contains (Pattern "&=") t
    || String.contains (Pattern "|=") t
    || String.contains (Pattern "^=") t
    || String.contains (Pattern "++") t
    || String.contains (Pattern "--") t
    || String.contains (Pattern "&") t

extractIdentTokens :: String -> Array String
extractIdentTokens text = go 0 "" []
  where
  len = String.length text
  isId ch = (ch >= "a" && ch <= "z") || (ch >= "A" && ch <= "Z") || (ch >= "0" && ch <= "9") || ch == "_"

  go i cur acc
    | i >= len = if cur == "" then acc else Array.snoc acc cur
    | otherwise =
        let ch = String.take 1 (String.drop i text)
        in if isId ch then go (i + 1) (cur <> ch) acc
           else if cur == "" then go (i + 1) "" acc
           else go (i + 1) "" (Array.snoc acc cur)

isSignedInt32 :: Int -> Boolean
isSignedInt32 n = n >= (-2147483648) && n <= 2147483647

intLitOf :: GoExpr -> Maybe Int
intLitOf = case _ of
  GoInt n -> Just n
  GoCall (GoVar "int64") [ GoInt n ] -> Just n
  _ -> Nothing

isProvenInt32 :: Set String -> Set Int32Key -> GoExpr -> Boolean
isProvenInt32 int32Slices proven = go
  where
  isInt32SliceReadRaw txt =
    case String.stripPrefix (Pattern "int64(") (String.trim txt) >>= String.stripSuffix (Pattern ")") of
      Just inner -> case String.indexOf (Pattern "[") inner of
        Just idx -> Set.member (String.trim (String.take idx inner)) int32Slices
        Nothing -> false
      Nothing -> false

  go = case _ of
    GoInt n -> isSignedInt32 n
    GoRaw { text } | isInt32SliceReadRaw text -> true
    GoVar v -> Set.member (ScalarKey v) proven
    GoStructAccess (GoVar v) f -> Set.member (FieldKey v f) proven
    GoRecordFieldAccess (GoVar v) f -> Set.member (FieldKey v (recordFieldName f)) proven
    GoCall (GoVar "int64") [ GoInt n ] -> isSignedInt32 n
    GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ _ ] ] -> true
    GoCall (GoVar fn) [ a, b ] | fn == "min" || fn == "max" -> go a && go b
    GoCall (GoSelector (GoVar "gopurs_runtime") m) args
      | m == "IntAdd"
          || m == "IntSub"
          || m == "IntMul"
          || m == "IntNegate"
          || m == "IntBitAnd"
          || m == "IntBitOr"
          || m == "IntBitXor"
          || m == "IntBitNot"
          || m == "IntShl"
          || m == "IntShr"
          || m == "IntZshr" -> true
      | m == "IntModPos64" -> case args of
          [ _, d ] -> case intLitOf d of
            Just n -> n > 0 && n <= 2147483647
            Nothing -> false
          _ -> false
      | otherwise -> false
    GoBinOp "&" a b ->
      isNonNegInt32Lit a || isNonNegInt32Lit b
    GoBinOp ">>" a b ->
      go a && case intLitOf b of
        Just n -> n >= 0 && n <= 63
        Nothing -> false
    expr | matchGuardedMul expr /= Nothing -> true
    _ -> false

  isNonNegInt32Lit e = case intLitOf e of
    Just n -> n >= 0 && n <= 2147483647
    Nothing -> false

isRuntimeGoExpr :: GoExpr -> Boolean
isRuntimeGoExpr = case _ of
  GoVar _ -> true
  GoIndex _ _ -> true
  GoSelector _ _ -> true
  GoStructAccess _ _ -> true
  GoRecordFieldAccess _ _ -> true
  GoCall (GoVar name) [ arg ] | name == "int64" || name == "int32" || name == "int" -> isRuntimeGoExpr arg
  GoCall _ _ -> true
  GoBinOp _ l r -> isRuntimeGoExpr l || isRuntimeGoExpr r
  GoPrefixOp _ v -> isRuntimeGoExpr v
  _ -> false

rewriteGuardedMuls :: Set String -> Set Int32Key -> GoExpr -> GoExpr
rewriteGuardedMuls int32Slices proven = go
  where
  go = case _ of
    GoCall fn args ->
      let
        args' = map go args
        rebuilt = GoCall fn args'
      in case matchGuardedMul rebuilt of
        Just { checkedSide, shift, lhs, rhs } ->
          let checkedExpr = if checkedSide == "guardedLeft" then lhs else rhs
          in if shift >= 32 && isProvenInt32 int32Slices proven checkedExpr && (isRuntimeGoExpr lhs || isRuntimeGoExpr rhs) then
               if intLitOf lhs == Just 1 && isProvenInt32 int32Slices proven rhs then rhs
               else if intLitOf rhs == Just 1 && isProvenInt32 int32Slices proven lhs then lhs
               else GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoBinOp "*" lhs rhs ] ]
             else GoCall (go fn) args'
        Nothing -> GoCall (go fn) args'
    other -> mapGoExprChildren go other
