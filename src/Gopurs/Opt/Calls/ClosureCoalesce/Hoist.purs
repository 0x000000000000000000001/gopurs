module Gopurs.Opt.Calls.ClosureCoalesce.Hoist
  ( LiftState
  , Scope
  , addNonInt64Local
  , addTypedLocal
  , addTypedParams
  , collectMutatedVars
  , collectNonEscapingApplyOnlyVars
  , emptyScope
  , hasGenericParam
  , isGuaranteedInt64Expr
  , isRuntimeFuncCall
  , parseRawShortDecl
  , parseRawVarDecl
  , scopeForRangeHeader
  , tryLiftFunc
  ) where

import Prelude

import Data.Array as Array
import Data.Enum (fromEnum, toEnum)
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.CodePoints as CodePoints
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..))
import Gopurs.Ast.GoSymbol (GoReference(..), generated)
import Gopurs.Ast.Walk (anyGoExprChild, foldGoExprChildren, isSimpleIdent)

type LiftState =
  { nextId :: Int
  , decls :: Array GoDecl
  }

type Scope =
  { locals :: Set String
  , int64Locals :: Set String
  }

hasGenericParam :: GoType -> Boolean
hasGenericParam = case _ of
  TypeGenericParam _ -> true
  TypeRecord fields -> Array.any (hasGenericParam <<< snd) fields
  TypeStructPointer { typeArgs } -> Array.any hasGenericParam typeArgs
  TypePointer inner -> hasGenericParam inner
  TypeNativeArray inner -> hasGenericParam inner
  TypeFunc args ret -> hasGenericParam ret || Array.any hasGenericParam args
  TypeResults results -> Array.any hasGenericParam results
  TypeStructValue _ fields -> Array.any hasGenericParam fields
  _ -> false

hasGenericParamInExpr :: GoExpr -> Boolean
hasGenericParamInExpr = go
  where
  go = case _ of
    GoTypeApply fn tys -> go fn || Array.any hasGenericParam tys
    GoRecordDict ty fields -> hasGenericParam ty || Array.any (go <<< snd) fields
    GoRecordUpdateNative ty base fields -> hasGenericParam ty || go base || Array.any (go <<< snd) fields
    GoConstructor _ _ tys args -> Array.any hasGenericParam tys || Array.any go args
    GoConstructorAccess o _ tys _ _ -> go o || Array.any hasGenericParam tys
    GoTypeAssertion e ty -> go e || hasGenericParam ty
    GoFuncBlock ps ss rt -> Array.any (hasGenericParam <<< snd) ps || hasGenericParam rt || Array.any go ss
    GoFuncLit ps ss ret rt -> Array.any (hasGenericParam <<< snd) ps || hasGenericParam rt || Array.any go ss || go ret
    GoStructValue _ tys args -> Array.any hasGenericParam tys || Array.any go args
    other -> anyGoExprChild go other

isNumericLit :: String -> Boolean
isNumericLit text =
  let codes = map fromEnum (CodePoints.toCodePointArray text)
  in
    not (Array.null codes)
      && Array.all (\c -> (c >= 48 && c <= 57) || c == 46 || c == 45 || c == 43 || c == 101 || c == 69) codes
      && case Array.head codes of
        Just first -> (first >= 48 && first <= 57) || first == 45
        Nothing -> false

isIdentStart :: Int -> Boolean
isIdentStart c = c == 95 || (c >= 65 && c <= 90) || (c >= 97 && c <= 122)

isIdentChar :: Int -> Boolean
isIdentChar c = isIdentStart c || (c >= 48 && c <= 57)

emptyScope :: Scope
emptyScope = { locals: Set.empty, int64Locals: Set.empty }

addTypedLocal :: Set String -> String -> GoType -> Scope -> Scope
addTypedLocal mutated name ty sc
  | name == "" || name == "_" = sc
  | otherwise =
      { locals: Set.insert name sc.locals
      , int64Locals:
          if ty == TypeInt64 && not (Set.member name mutated) then
            Set.insert name sc.int64Locals
          else
            Set.delete name sc.int64Locals
      }

addTypedParams :: Set String -> Array (Tuple String GoType) -> Scope -> Scope
addTypedParams mutated ps sc =
  foldl (\s (Tuple p ty) -> addTypedLocal mutated p ty s) sc ps

addNonInt64Local :: String -> Scope -> Scope
addNonInt64Local name sc
  | name == "" || name == "_" = sc
  | otherwise =
      { locals: Set.insert name sc.locals
      , int64Locals: Set.delete name sc.int64Locals
      }

scopeForRangeHeader :: String -> Scope -> Scope
scopeForRangeHeader hdr sc =
  let
    hdrVars = case String.indexOf (Pattern ":=") hdr of
      Nothing -> []
      Just idx -> extractIdents (String.take idx hdr)
  in foldl (flip addNonInt64Local) sc hdrVars

-- | Conservative collector of any local variable mutated or address-taken
-- | anywhere inside a function body. Fail-closed: if a `GoRaw` statement
-- | assigns, increments/decrements, or takes the address of an identifier
-- | (other than a clean `var <name> <type> = ...` declaration), mark it.
collectMutatedVars :: GoExpr -> Set String
collectMutatedVars = go Set.empty
  where
  go acc = case _ of
    GoMutate v rhs -> go (Set.insert v acc) rhs
    GoRaw code -> collectRawMutations code.text acc
    GoPrefixOp "&" (GoVar v) -> Set.insert v acc
    GoForRange hdr ss -> foldl go (collectRawMutations hdr acc) ss
    other -> foldGoExprChildren go acc other

-- | Collect local variables uniquely declared in a function body whose sole
-- | runtime observations are saturated 1-arg `gopurs_runtime.Apply(v, arg)`
-- | calls (and optional `_ = v` discards). Keeping such non-escaping bindings
-- | as plain `gopurs_runtime.Func(func(...) ...)` lets the Go-AST native local
-- | function pass unbox them into direct Go calls that Go can inline and
-- | stack-allocate, whereas lifting them to `FuncCapInt`/`FuncCapInt2` hides
-- | the closure behind an indirect runtime dispatch.
collectNonEscapingApplyOnlyVars :: Array (Tuple String GoType) -> GoExpr -> Set String
collectNonEscapingApplyOnlyVars params body =
  let
    initDecls = foldl (\m (Tuple p _) -> bump p m) Map.empty params
    final = walk { decls: initDecls, applies: Map.empty, bad: Set.empty } body
  in
    Map.keys $ Map.filterWithKey
      (\name count ->
        count == 1
          && not (Set.member name final.bad)
          && fromMaybe 0 (Map.lookup name final.applies) >= 1)
      final.decls
  where
  bump name m
    | name == "" || name == "_" = m
    | otherwise = Map.alter (\prev -> Just (fromMaybe 0 prev + 1)) name m

  markBad name st
    | name == "" || name == "_" = st
    | otherwise = st { bad = Set.insert name st.bad }

  markIdents text st = foldl (flip markBad) st (extractIdents text)

  isRuntimeApply = case _ of
    GoSelector (GoVar "gopurs_runtime") "Apply" -> true
    GoVar "gopurs_runtime.Apply" -> true
    _ -> false

  walkRaw text st =
    foldl checkLine st (String.split (Pattern "\n") text)
    where
    checkLine acc rawLine =
      let t = String.trim rawLine
      in
        if t == "" || t == "{" || t == "}" then acc
        else case String.stripPrefix (Pattern "_ = ") t of
          Just rest | isSimpleIdent (String.trim rest) -> acc
          _ -> case parseRawVarDecl t of
            Just { name, rhs } ->
              markIdents rhs (acc { decls = bump name acc.decls })
            Nothing -> case parseRawShortDecl t of
              Just name ->
                let rhs = case String.indexOf (Pattern ":=") t of
                      Just idx -> String.drop (idx + 2) t
                      Nothing -> ""
                in markIdents rhs (acc { decls = bump name acc.decls })
              Nothing -> markIdents t acc

  walk st = case _ of
    GoAssign name rhs ->
      walk (st { decls = bump name st.decls }) rhs
    GoMutate "_" (GoVar _) -> st
    GoMutate lhs rhs ->
      walk (markBad lhs st) rhs
    GoCall fn [ GoVar callee, arg ] | isRuntimeApply fn ->
      walk (st { applies = bump callee st.applies }) arg
    GoVar v -> markBad v st
    GoRef (LocalReference v) -> markBad v st
    GoRaw code -> walkRaw code.text st
    GoFuncBlock ps ss _ ->
      let st1 = foldl (\acc (Tuple p _) -> acc { decls = bump p acc.decls }) st ps
      in foldl walk st1 ss
    GoFuncLit ps ss ret _ ->
      let
        st1 = foldl (\acc (Tuple p _) -> acc { decls = bump p acc.decls }) st ps
        st2 = foldl walk st1 ss
      in walk st2 ret
    GoIIFE k b inner ->
      let st1 = walk st b
      in walk (st1 { decls = bump k st1.decls }) inner
    GoLetRec bs inner ->
      let
        st1 = foldl (\acc (Tuple k _) -> acc { decls = bump k acc.decls }) st bs
        st2 = foldl (\acc (Tuple _ v) -> walk acc v) st1 bs
      in walk st2 inner
    GoForRange hdr ss ->
      let
        st1 = case String.indexOf (Pattern ":=") hdr of
          Just idx ->
            let
              lhsVars = extractIdents (String.take idx hdr)
              rhsPart = String.drop (idx + 2) hdr
              withDecls = foldl (\acc v -> acc { decls = bump v acc.decls }) st lhsVars
            in markIdents rhsPart withDecls
          Nothing -> markIdents hdr st
      in foldl walk st1 ss
    other -> foldGoExprChildren walk st other

collectRawMutations :: String -> Set String -> Set String
collectRawMutations text acc =
  foldl checkLine acc (String.split (Pattern "\n") text)
  where
  checkLine a rawLine =
    let line = String.trim rawLine
    in
      if line == "" || line == "{" || line == "}" || String.take 4 line == "_ = " then a
      else case parseRawVarDecl line of
        Just { rhs } ->
          -- `var x T = rhs` declares x cleanly; still check if rhs takes `&y`.
          collectAmpersandTargets rhs a
        Nothing ->
          -- Any other raw line containing `=`, `++`, `--`, or `&` may mutate
          -- any identifier appearing on the line.
          if String.contains (Pattern "=") line
            || String.contains (Pattern "++") line
            || String.contains (Pattern "--") line
            || String.contains (Pattern "&") line then
            foldl (flip Set.insert) a (extractIdents line)
          else a

collectAmpersandTargets :: String -> Set String -> Set String
collectAmpersandTargets text acc =
  if not (String.contains (Pattern "&") text) then acc
  else
    foldl
      (\a part -> case Array.head (extractIdents part) of
        Just v -> Set.insert v a
        Nothing -> a)
      acc
      (Array.drop 1 (String.split (Pattern "&") text))

extractIdents :: String -> Array String
extractIdents s = go 0 [] []
  where
  codes = map fromEnum (CodePoints.toCodePointArray s)
  n = Array.length codes
  fromCodes cs = CodePoints.fromCodePointArray (Array.mapMaybe toEnum cs)
  go i cur out
    | i >= n = if Array.null cur then out else Array.snoc out (fromCodes cur)
    | otherwise = case Array.index codes i of
        Nothing -> out
        Just c
          | Array.null cur && isIdentStart c -> go (i + 1) [ c ] out
          | not (Array.null cur) && isIdentChar c -> go (i + 1) (Array.snoc cur c) out
          | otherwise ->
              let out' = if Array.null cur then out else Array.snoc out (fromCodes cur)
              in go (i + 1) [] out'

-- | Parse canonical single-line `var <name> <type>` or `var <name> <type> = <rhs>`
-- | declarations emitted by `GoFunctions` / `ControlExprs` / `AdtExprs`.
parseRawVarDecl :: String -> Maybe { name :: String, isInt64 :: Boolean, rhs :: String }
parseRawVarDecl rawText = do
  let line = String.trim rawText
  if String.contains (Pattern "\n") line then Nothing else pure unit
  rest <- String.stripPrefix (Pattern "var ") line
  let trimmed = String.trim rest
  sp <- String.indexOf (Pattern " ") trimmed
  let name = String.take sp trimmed
  let afterName = String.trim (String.drop (sp + 1) trimmed)
  if not (isSimpleIdent name) then Nothing
  else case String.indexOf (Pattern "=") afterName of
    Nothing -> Just { name, isInt64: afterName == "int64", rhs: "" }
    Just eqIdx ->
      let
        tyPart = String.trim (String.take eqIdx afterName)
        rhsPart = String.trim (String.drop (eqIdx + 1) afterName)
      in Just { name, isInt64: tyPart == "int64", rhs: rhsPart }

-- | Parse simple `name := rhs` in a single-line `GoRaw` so enclosing scope
-- | tracks raw short declarations (e.g. from `SlabLoops` or `STArrayLoops`).
parseRawShortDecl :: String -> Maybe String
parseRawShortDecl rawText = do
  let line = String.trim rawText
  if String.contains (Pattern "\n") line then Nothing else pure unit
  idx <- String.indexOf (Pattern ":=") line
  let lhs = String.trim (String.take idx line)
  if isSimpleIdent lhs then Just lhs else Nothing

isGuaranteedInt64Expr :: Map String GoType -> Set String -> GoExpr -> Boolean
isGuaranteedInt64Expr fnRetMap int64Vars = go
  where
  go = case _ of
    GoVar v -> Set.member v int64Vars
    GoCall (GoVar "int64") [ _ ] -> true
    GoStructAccess _ "IntVal" -> true
    GoSelector _ "IntVal" -> true
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) _ -> Set.member fn int64RuntimeFns
    GoCall (GoRef (SymbolReference sym)) _ -> Map.lookup sym.name fnRetMap == Just TypeInt64
    GoCall (GoFuncBlock _ _ TypeInt64) _ -> true
    GoCall (GoFuncLit _ _ _ TypeInt64) _ -> true
    GoBinOp op l _
      | op == "+" || op == "-" || op == "*" || op == "/" || op == "%"
          || op == "&" || op == "|" || op == "^" || op == "<<" || op == ">>" ->
          go l
    GoPrefixOp op e | op == "-" || op == "^" -> go e
    _ -> false

int64RuntimeFns :: Set String
int64RuntimeFns = Set.fromFoldable
  [ "IntNegate", "IntAdd", "IntSub", "IntMul", "IntMulSlow", "IntMulGuardedLeft", "IntMulGuardedRight"
  , "IntBitNot", "IntBitAnd", "IntBitOr", "IntBitXor"
  , "IntShl", "IntShr", "IntZshr"
  , "IntDiv", "IntMod", "IntModPos64", "IntDivPos64"
  , "IntFloor", "IntCeil", "IntRound", "OrdMapSize"
  ]

allowedStaticGoVars :: Set String
allowedStaticGoVars = Set.fromFoldable
  [ "gopurs_runtime", "math", "unsafe", "strings", "strconv"
  , "int64", "int32", "int16", "int8", "int"
  , "uint64", "uint32", "uint16", "uint8", "uint", "uintptr"
  , "float64", "float32", "bool", "string", "byte", "rune", "any", "interface{}"
  , "len", "cap", "make", "append", "copy", "new", "nil", "true", "false"
  ]

-- | Extract the single referenced variable from well-known `ControlExprs` /
-- | `AdtExprs` `GoRaw` condition/header fragments. Returns `Nothing` if the
-- | fragment does not match a known pure form (fail-closed).
matchSingleVarRaw :: String -> Maybe String
matchSingleVarRaw t =
  -- `if <v>.Type == 9 {`
  case String.stripPrefix (Pattern "if ") t >>= String.stripSuffix (Pattern ".Type == 9 {") of
    Just v | isSimpleIdent v -> Just v
    _ ->
      -- `switch <v>.IntVal {`
      case String.stripPrefix (Pattern "switch ") t >>= String.stripSuffix (Pattern ".IntVal {") of
        Just v | isSimpleIdent v -> Just v
        _ ->
          -- `(<v>.Type == 9 && <v>.IntVal == <digits>)`
          case String.stripPrefix (Pattern "(") t >>= String.stripSuffix (Pattern ")") of
            Just inner ->
              case String.indexOf (Pattern ".Type == 9 && ") inner of
                Just idx ->
                  let
                    v1 = String.take idx inner
                    rest = String.drop (idx + 14) inner
                  in
                    case String.stripPrefix (Pattern (v1 <> ".IntVal == ")) rest of
                      Just digits | isSimpleIdent v1 && isNumericLit digits -> Just v1
                      _ -> Nothing
                Nothing ->
                  -- `(!<v>.V<digits>)`
                  case String.stripPrefix (Pattern "!") inner of
                    Just rest -> matchDotVField rest
                    Nothing -> Nothing
            Nothing ->
              -- `<v>.V<digits>`
              matchDotVField t
  where
  matchDotVField s = case String.indexOf (Pattern ".V") s of
    Just idx ->
      let
        v = String.take idx s
        digits = String.drop (idx + 2) s
      in
        if isSimpleIdent v && isNumericLit digits then Just v else Nothing
    Nothing -> Nothing

-- | Check if a `GoRaw` node inside a candidate closure body is guaranteed free
-- | of references to any enclosing local variables (or declarations).
isSafeClosureRaw :: Set String -> String -> Boolean
isSafeClosureRaw boundInside rawText =
  let t = String.trim rawText
  in
    Array.elem t [ "", "{", "}", "} }", "true", "false", "nil", "break", "continue" ]
      || isNumericLit t
      || isSafeControlRaw t
      || case String.stripPrefix (Pattern "_ = ") t of
        Just rest -> isSimpleIdent (String.trim rest) && Set.member (String.trim rest) boundInside
        Nothing ->
          case String.stripPrefix (Pattern "uint32(") t >>= String.stripSuffix (Pattern ")") of
            Just inner -> isNumericLit (String.trim inner)
            Nothing ->
              -- Typed nil pointer literal: `(*Constructor_Foo[...])(nil)`
              case String.stripPrefix (Pattern "(*") t >>= String.stripSuffix (Pattern ")(nil)") of
                Just inner -> not (String.contains (Pattern " ") inner) || String.contains (Pattern ", ") inner
                Nothing -> false
  where
  isSafeControlRaw s =
    case String.stripPrefix (Pattern "goto ") s of
      Just lbl -> isSimpleIdent (String.trim lbl)
      Nothing ->
        case String.stripSuffix (Pattern ":") s of
          Just lbl | isSimpleIdent lbl -> true
          _ ->
            case String.stripPrefix (Pattern "case ") s >>= String.stripSuffix (Pattern ":") of
              Just digits -> isNumericLit (String.trim digits)
              Nothing ->
                case String.stripPrefix (Pattern "gopurs_runtime.Fail[") s >>= String.stripSuffix (Pattern "\")") of
                  Just inner -> String.contains (Pattern "](\"") inner
                  Nothing -> false

-- | Collect free variables captured from `enclosingScope` inside a candidate
-- | closure body. Returns `Nothing` (fail-closed) if any unknown `GoVar`,
-- | unanalyzed `GoRaw`, or `GoForRange` appears inside the closure.
analyzeClosureCaptures :: Scope -> String -> Array GoExpr -> Maybe (Set String)
analyzeClosureCaptures enclosingScope argName bodyStmts =
  let initBound = if argName == "" || argName == "_" then Set.empty else Set.singleton argName
  in map _.caps (walkStmts [ initBound ] Set.empty bodyStmts)
  where
  inBound :: Array (Set String) -> String -> Boolean
  inBound stack v = Array.any (Set.member v) stack

  unionBound :: Array (Set String) -> Set String
  unionBound = foldl Set.union Set.empty

  bindTop :: String -> Array (Set String) -> Array (Set String)
  bindTop v stack
    | v == "" || v == "_" = stack
    | otherwise = case Array.unsnoc stack of
        Nothing -> [ Set.singleton v ]
        Just { init, last } -> Array.snoc init (Set.insert v last)

  walkStmts :: Array (Set String) -> Set String -> Array GoExpr -> Maybe { stack :: Array (Set String), caps :: Set String }
  walkStmts stack caps stmts = foldl
    (\mbAcc stmt -> do
      acc <- mbAcc
      walkStmt acc.stack acc.caps stmt)
    (Just { stack, caps })
    stmts

  walkStmt :: Array (Set String) -> Set String -> GoExpr -> Maybe { stack :: Array (Set String), caps :: Set String }
  walkStmt stack caps = case _ of
    GoRaw { text } ->
      let t = String.trim text
      in
        if t == "{" then
          Just { stack: Array.snoc stack Set.empty, caps }
        else if t == "}" then
          Just { stack: fromMaybe stack (map _.init (Array.unsnoc stack)), caps }
        else case parseRawVarDecl t of
          Just { name, rhs }
            | rhs == "" || rhs == "true" || rhs == "false" || rhs == "nil" || isNumericLit rhs ->
                Just { stack: bindTop name stack, caps }
          _ -> case matchSingleVarRaw t of
            Just v -> do
              caps' <- walkVar stack caps v
              Just { stack, caps: caps' }
            Nothing ->
              if isSafeClosureRaw (unionBound stack) t then Just { stack, caps }
              else Nothing
    GoBlock ss -> walkStmts stack caps ss
    GoAssign name rhs -> do
      caps' <- walkExpr stack caps rhs
      Just { stack: bindTop name stack, caps: caps' }
    GoMutate name rhs -> do
      caps1 <- walkVar stack caps name
      caps2 <- walkExpr stack caps1 rhs
      Just { stack, caps: caps2 }
    GoIfElse c y n -> do
      caps1 <- walkExpr stack caps c
      r2 <- walkStmts (Array.snoc stack Set.empty) caps1 y
      r3 <- walkStmts (Array.snoc stack Set.empty) r2.caps n
      Just { stack, caps: r3.caps }
    GoFor _ ss -> do
      r <- walkStmts (Array.snoc stack Set.empty) caps ss
      Just { stack, caps: r.caps }
    GoForRange _ _ -> Nothing
    other -> do
      caps' <- walkExpr stack caps other
      Just { stack, caps: caps' }

  walkVar :: Array (Set String) -> Set String -> String -> Maybe (Set String)
  walkVar stack caps v
    | v == "_" = Just caps
    | inBound stack v = Just caps
    | Set.member v enclosingScope.locals = Just (Set.insert v caps)
    | Set.member v allowedStaticGoVars = Just caps
    | otherwise = Nothing

  walkExprs :: Array (Set String) -> Set String -> Array GoExpr -> Maybe (Set String)
  walkExprs stack caps = foldl (\mbC e -> mbC >>= \c -> walkExpr stack c e) (Just caps)

  walkExpr :: Array (Set String) -> Set String -> GoExpr -> Maybe (Set String)
  walkExpr stack caps = case _ of
    GoVar v -> walkVar stack caps v
    GoRef (LocalReference v) -> walkVar stack caps v
    GoRef (SymbolReference _) -> Just caps
    GoBlock ss -> map _.caps (walkStmts stack caps ss)
    GoMutate v e -> walkVar stack caps v >>= \c -> walkExpr stack c e
    GoIIFE v b body -> do
      c1 <- walkExpr stack caps b
      let innerStack = Array.snoc stack (if v == "_" then Set.empty else Set.singleton v)
      walkExpr innerStack c1 body
    GoLetRec bs body -> do
      let names = Set.fromFoldable (Array.filter (_ /= "_") (map fst bs))
      let innerStack = Array.snoc stack names
      c1 <- walkExprs innerStack caps (map snd bs)
      walkExpr innerStack c1 body
    GoRaw { text } ->
      let t = String.trim text
      in case matchSingleVarRaw t of
        Just v -> walkVar stack caps v
        Nothing ->
          if isSafeClosureRaw (unionBound stack) t then Just caps else Nothing
    GoFor _ ss -> map _.caps (walkStmts (Array.snoc stack Set.empty) caps ss)
    GoForRange _ _ -> Nothing
    GoIfElse c y n -> do
      c1 <- walkExpr stack caps c
      r2 <- walkStmts (Array.snoc stack Set.empty) c1 y
      r3 <- walkStmts (Array.snoc stack Set.empty) r2.caps n
      Just r3.caps
    GoFuncBlock ps ss _ ->
      let pset = Set.fromFoldable (Array.filter (_ /= "_") (map fst ps))
      in map _.caps (walkStmts (Array.snoc stack pset) caps ss)
    GoFuncLit ps ss ret _ ->
      let pset = Set.fromFoldable (Array.filter (_ /= "_") (map fst ps))
      in map _.caps (walkStmts (Array.snoc stack pset) caps (Array.snoc ss (GoReturn ret)))
    other -> foldGoExprChildren (\mbC e -> mbC >>= \c -> walkExpr stack c e) (Just caps) other

isRuntimeFuncCall :: GoExpr -> Boolean
isRuntimeFuncCall = case _ of
  GoSelector (GoVar "gopurs_runtime") "Func" -> true
  GoVar "gopurs_runtime.Func" -> true
  _ -> false

tryLiftFunc :: String -> Scope -> LiftState -> GoExpr -> Maybe { st :: LiftState, expr :: GoExpr }
tryLiftFunc modNameStr sc st = case _ of
  GoFuncBlock [ Tuple argName TypeValue ] bodyStmts TypeValue ->
    liftClosureBody modNameStr sc st argName bodyStmts
  GoFuncLit [ Tuple argName TypeValue ] bodyStmts retExpr TypeValue ->
    liftClosureBody modNameStr sc st argName (Array.snoc bodyStmts (GoReturn retExpr))
  _ -> Nothing

liftClosureBody :: String -> Scope -> LiftState -> String -> Array GoExpr -> Maybe { st :: LiftState, expr :: GoExpr }
liftClosureBody modNameStr sc st argName bodyStmts =
  if Array.any hasGenericParamInExpr bodyStmts then Nothing
  else case analyzeClosureCaptures sc argName bodyStmts of
    Nothing -> Nothing
    Just capSet ->
      let caps = Array.fromFoldable capSet
      in
        if not (Array.all (\v -> Set.member v sc.int64Locals) caps) then Nothing
        else case caps of
          [ c1 ] ->
            let
              id = st.nextId
              fnSym = generated modNameStr ("Cap1_" <> modNameStr <> "_" <> show id)
              decl = GoFunctionDecl
                { name: fnSym
                , params: [ Tuple c1 TypeInt64, Tuple argName TypeValue ]
                , result: TypeValue
                , body: GoBlock bodyStmts
                }
              st' = { nextId: id + 1, decls: Array.snoc st.decls decl }
              expr' = GoCall (GoSelector (GoVar "gopurs_runtime") "FuncCapInt")
                [ GoRef (SymbolReference fnSym), GoVar c1 ]
            in Just { st: st', expr: expr' }
          [ c1, c2 ] ->
            let
              id = st.nextId
              wideSym = generated modNameStr ("Cap2_" <> modNameStr <> "_" <> show id)
              packedSym = generated modNameStr ("Cap2P_" <> modNameStr <> "_" <> show id)
              wideDecl = GoFunctionDecl
                { name: wideSym
                , params: [ Tuple c1 TypeInt64, Tuple c2 TypeInt64, Tuple argName TypeValue ]
                , result: TypeValue
                , body: GoBlock bodyStmts
                }
              packedDecl = GoFunctionDecl
                { name: packedSym
                , params: [ Tuple "__gopurs_cap" TypeInt64, Tuple "__gopurs_arg" TypeValue ]
                , result: TypeValue
                , body: GoBlock
                    [ GoReturn $ GoCall (GoRef (SymbolReference wideSym))
                        [ GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoVar "__gopurs_cap" ] ]
                        , GoBinOp ">>" (GoVar "__gopurs_cap") (GoInt 32)
                        , GoVar "__gopurs_arg"
                        ]
                    ]
                }
              st' = { nextId: id + 1, decls: st.decls <> [ wideDecl, packedDecl ] }
              expr' = GoCall (GoSelector (GoVar "gopurs_runtime") "FuncCapInt2")
                [ GoRef (SymbolReference packedSym), GoRef (SymbolReference wideSym), GoVar c1, GoVar c2 ]
            in Just { st: st', expr: expr' }
          _ -> Nothing
