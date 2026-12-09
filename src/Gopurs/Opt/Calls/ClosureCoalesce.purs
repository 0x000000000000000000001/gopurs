module Gopurs.Opt.Calls.ClosureCoalesce
  ( optimizeDecls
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
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo, structTypeName)
import Gopurs.Ast.GoCode (referencedImports)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol, generated)

-- | Phase 5A & 5B: General scalar-capture closure lifting and nested ADT
-- | constructor coalescing.
-- |
-- | 1. Scalar-capture closure lifting (`liftScalarClosures`):
-- |    Any `gopurs_runtime.Func(func(arg gopurs_runtime.Value) gopurs_runtime.Value { ... })`
-- |    whose free variables from enclosing scopes consist solely of 1 or 2
-- |    immutable `int64` locals (never mutated or address-taken anywhere in the
-- |    enclosing function) is lifted to static package-level function(s) and
-- |    constructed via `gopurs_runtime.FuncCapInt` (1 int64) or
-- |    `gopurs_runtime.FuncCapInt2` (2 int64s, packed into `Value.IntVal` with
-- |    zero heap allocations for all canonical 32-bit PureScript `Int`s and an
-- |    exact closure fallback for wider 64-bit values).
-- |
-- | 2. Nested ADT struct coalescing (`coalesceAdtDecls`):
-- |    Any `return`, `:=`, or `=` statement whose root expression directly
-- |    constructs a tree of 2..8 non-nullary, concrete `GoConstructor` nodes
-- |    (boxed or unboxed) is rewritten to allocate a single composite struct
-- |    `__adt_pack_N := new(struct{ F0 T0; F1 T1; ... })` and populate fields
-- |    in exact left-to-right operand evaluation order, preserving all
-- |    side-effect ordering, `Rc`, pointer identity, and GC safety while turning
-- |    k separate `runtime.mallocgc` calls into 1.

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls =
  decls
    # liftScalarClosures modNameStr
    # coalesceAdtDecls

--------------------------------------------------------------------------------
-- Shared type / AST helpers
--------------------------------------------------------------------------------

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
    GoCall fn args -> go fn || Array.any go args
    GoTypeApply fn tys -> go fn || Array.any hasGenericParam tys
    GoSelector obj _ -> go obj
    GoBlock ss -> Array.any go ss
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    GoRecordDict ty fields -> hasGenericParam ty || Array.any (go <<< snd) fields
    GoRecordUpdateDict base fields -> go base || Array.any (go <<< snd) fields
    GoRecordUpdateStatic base _ u1 u2 -> go base || Array.any (go <<< snd) u1 || Array.any (go <<< snd) u2
    GoRecordUpdateNative ty base fields -> hasGenericParam ty || go base || Array.any (go <<< snd) fields
    GoIIFE _ b body -> go b || go body
    GoLetRec bs body -> Array.any (go <<< snd) bs || go body
    GoRecordAccess o _ -> go o
    GoStructAccess o _ -> go o
    GoRecordFieldAccess o _ -> go o
    GoRecordAccessStatic o _ _ -> go o
    GoConstructor _ _ tys args -> Array.any hasGenericParam tys || Array.any go args
    GoConstructorDict _ args -> Array.any go args
    GoConstructorAccess o _ tys _ _ -> go o || Array.any hasGenericParam tys
    GoBranch bs def -> Array.any (\(Tuple c v) -> go c || go v) bs || go def
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ e -> go e
    GoTypeAssertion e ty -> go e || hasGenericParam ty
    GoIndex e i -> go e || go i
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoFor _ ss -> Array.any go ss
    GoForRange _ ss -> Array.any go ss
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoFuncBlock ps ss rt -> Array.any (hasGenericParam <<< snd) ps || hasGenericParam rt || Array.any go ss
    GoFuncLit ps ss ret rt -> Array.any (hasGenericParam <<< snd) ps || hasGenericParam rt || Array.any go ss || go ret
    GoStructValue _ tys args -> Array.any hasGenericParam tys || Array.any go args
    _ -> false

collectTypeImports :: GoType -> Set String -> Set String
collectTypeImports ty acc = case ty of
  TypeValue -> Set.insert "gopurs/output/gopurs_runtime" acc
  TypeStructPointer p -> foldl (flip collectTypeImports) acc p.typeArgs
  TypeRecord fields -> foldl (\a (Tuple _ t) -> collectTypeImports t a) acc fields
  TypeInterface name -> foldl (flip Set.insert) acc (referencedImports name)
  TypePointer inner -> collectTypeImports inner acc
  TypeNativeArray inner -> collectTypeImports inner acc
  TypeFunc args ret -> collectTypeImports ret (foldl (flip collectTypeImports) acc args)
  TypeResults results -> foldl (flip collectTypeImports) acc results
  TypeStructValue _ fields -> foldl (flip collectTypeImports) acc fields
  _ -> acc

isNumericLit :: String -> Boolean
isNumericLit text =
  let
    codes = map fromEnum (CodePoints.toCodePointArray text)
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

isSimpleIdent :: String -> Boolean
isSimpleIdent s =
  let
    codes = map fromEnum (CodePoints.toCodePointArray s)
  in
    case Array.uncons codes of
      Nothing -> false
      Just { head, tail } -> isIdentStart head && Array.all isIdentChar tail

--------------------------------------------------------------------------------
-- Pass 5A: Scalar-Capture Closure Lifting
--------------------------------------------------------------------------------

type LiftState =
  { nextId :: Int
  , decls :: Array GoDecl
  }

type Scope =
  { locals :: Set String
  , int64Locals :: Set String
  }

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

addNonInt64Local :: String -> Scope -> Scope
addNonInt64Local name sc
  | name == "" || name == "_" = sc
  | otherwise =
      { locals: Set.insert name sc.locals
      , int64Locals: Set.delete name sc.int64Locals
      }

liftScalarClosures :: String -> Array GoDecl -> Array GoDecl
liftScalarClosures modNameStr decls =
  let
    fnRetMap :: Map String GoType
    fnRetMap = Map.fromFoldable $ Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn -> Just (Tuple fn.name.name fn.result)
        _ -> Nothing)
      decls

    step acc decl = case decl of
      GoFunctionDecl fn
        | not (Array.any (hasGenericParam <<< snd) fn.params)
        , not (hasGenericParam fn.result) ->
            let
              mutated = collectMutatedVars fn.body
              initScope = foldl (\s (Tuple p ty) -> addTypedLocal mutated p ty s) emptyScope fn.params
              rewritten = rewriteExpr modNameStr fnRetMap mutated initScope acc.st fn.body
            in
              { st: rewritten.st, out: Array.snoc acc.out (GoFunctionDecl (fn { body = rewritten.expr })) }
      other ->
        acc { out = Array.snoc acc.out other }

    res = foldl step { st: { nextId: 0, decls: [] }, out: [] } decls
  in
    if Array.null res.st.decls then decls
    else res.out <> res.st.decls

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
    GoBlock ss -> foldl go acc ss
    GoCall fn args -> foldl go (go acc fn) args
    GoTypeApply fn _ -> go acc fn
    GoSelector o _ -> go acc o
    GoReturn e -> go acc e
    GoAssign _ e -> go acc e
    GoRecordDict _ fs -> foldl (\a (Tuple _ e) -> go a e) acc fs
    GoRecordUpdateDict b fs -> foldl (\a (Tuple _ e) -> go a e) (go acc b) fs
    GoRecordUpdateStatic b _ u1 u2 ->
      foldl (\a (Tuple _ e) -> go a e) (foldl (\a (Tuple _ e) -> go a e) (go acc b) u1) u2
    GoRecordUpdateNative _ b fs -> foldl (\a (Tuple _ e) -> go a e) (go acc b) fs
    GoIIFE _ b body -> go (go acc b) body
    GoLetRec bs body -> go (foldl (\a (Tuple _ e) -> go a e) acc bs) body
    GoRecordAccess o _ -> go acc o
    GoStructAccess o _ -> go acc o
    GoRecordFieldAccess o _ -> go acc o
    GoRecordAccessStatic o _ _ -> go acc o
    GoConstructor _ _ _ args -> foldl go acc args
    GoConstructorDict _ args -> foldl go acc args
    GoConstructorAccess o _ _ _ _ -> go acc o
    GoBranch bs def -> go (foldl (\a (Tuple c v) -> go (go a c) v) acc bs) def
    GoBinOp _ l r -> go (go acc l) r
    GoPrefixOp "&" (GoVar v) -> Set.insert v acc
    GoPrefixOp _ e -> go acc e
    GoTypeAssertion e _ -> go acc e
    GoIndex e i -> go (go acc e) i
    GoBoxStructPointer _ e -> go acc e
    GoBoxIntArray e -> go acc e
    GoUnboxIntArray e -> go acc e
    GoFreshFilterArray e -> go acc e
    GoFor _ ss -> foldl go acc ss
    GoForRange hdr ss -> foldl go (collectRawMutations hdr acc) ss
    GoIfElse c y n -> foldl go (foldl go (go acc c) y) n
    GoFuncBlock _ ss _ -> foldl go acc ss
    GoFuncLit _ ss ret _ -> go (foldl go acc ss) ret
    GoStructValue _ _ args -> foldl go acc args
    _ -> acc

collectRawMutations :: String -> Set String -> Set String
collectRawMutations text acc =
  let
    linesArr = String.split (Pattern "\n") text
  in
    foldl checkLine acc linesArr
  where
  checkLine a rawLine =
    let
      line = String.trim rawLine
    in
      if line == "" || line == "{" || line == "}" || String.take 4 line == "_ = " then
        a
      else case parseRawVarDecl line of
        Just { rhs } ->
          -- `var x T = rhs` declares x cleanly; still check if rhs takes `&y`.
          collectAmpersandTargets rhs a
        Nothing ->
          -- Any other raw line containing `=`, `++`, `--`, or `&` may mutate
          -- any identifier appearing on the line.
          let
            hasAssign =
              String.contains (Pattern "=") line
                || String.contains (Pattern "++") line
                || String.contains (Pattern "--") line
                || String.contains (Pattern "&") line
          in
            if not hasAssign then a
            else foldl (flip Set.insert) a (extractIdents line)

collectAmpersandTargets :: String -> Set String -> Set String
collectAmpersandTargets text acc =
  if not (String.contains (Pattern "&") text) then acc
  else
    let
      parts = Array.drop 1 (String.split (Pattern "&") text)
    in
      foldl
        (\a part -> case Array.head (extractIdents part) of
          Just v -> Set.insert v a
          Nothing -> a)
        acc
        parts

extractIdents :: String -> Array String
extractIdents s =
  let
    codes = map fromEnum (CodePoints.toCodePointArray s)
    n = Array.length codes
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
  in
    go 0 [] []
  where
  fromCodes cs = CodePoints.fromCodePointArray (Array.mapMaybe toEnum cs)

-- | Parse canonical single-line `var <name> <type>` or `var <name> <type> = <rhs>`
-- | declarations emitted by `GoFunctions` / `ControlExprs` / `AdtExprs`.
parseRawVarDecl :: String -> Maybe { name :: String, isInt64 :: Boolean, rhs :: String }
parseRawVarDecl rawText =
  let
    line = String.trim rawText
  in
    if String.contains (Pattern "\n") line then Nothing
    else case String.stripPrefix (Pattern "var ") line of
      Nothing -> Nothing
      Just rest ->
        let
          trimmed = String.trim rest
        in
          case String.indexOf (Pattern " ") trimmed of
            Nothing -> Nothing
            Just sp ->
              let
                name = String.take sp trimmed
                afterName = String.trim (String.drop (sp + 1) trimmed)
              in
                if not (isSimpleIdent name) then Nothing
                else case String.indexOf (Pattern "=") afterName of
                  Nothing ->
                    Just { name, isInt64: afterName == "int64", rhs: "" }
                  Just eqIdx ->
                    let
                      tyPart = String.trim (String.take eqIdx afterName)
                      rhsPart = String.trim (String.drop (eqIdx + 1) afterName)
                    in
                      Just { name, isInt64: tyPart == "int64", rhs: rhsPart }

-- | Parse simple `name := rhs` in a single-line `GoRaw` so enclosing scope
-- | tracks raw short declarations (e.g. from `SlabLoops` or `STArrayLoops`).
parseRawShortDecl :: String -> Maybe String
parseRawShortDecl rawText =
  let
    line = String.trim rawText
  in
    if String.contains (Pattern "\n") line then Nothing
    else case String.indexOf (Pattern ":=") line of
      Nothing -> Nothing
      Just idx ->
        let lhs = String.trim (String.take idx line)
        in if isSimpleIdent lhs then Just lhs else Nothing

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
  [ "IntNegate", "IntAdd", "IntSub", "IntMul", "IntMulSlow"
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
  let
    t = String.trim rawText
  in
    t == ""
      || t == "{"
      || t == "}"
      || t == "} }"
      || t == "true"
      || t == "false"
      || t == "nil"
      || t == "break"
      || t == "continue"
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
    -- `goto <label>`
    case String.stripPrefix (Pattern "goto ") s of
      Just lbl -> isSimpleIdent (String.trim lbl)
      Nothing ->
        -- `<label>:`
        case String.stripSuffix (Pattern ":") s of
          Just lbl | isSimpleIdent lbl -> true
          _ ->
            -- `case <digits>:`
            case String.stripPrefix (Pattern "case ") s >>= String.stripSuffix (Pattern ":") of
              Just digits -> isNumericLit (String.trim digits)
              Nothing ->
                -- `gopurs_runtime.Fail[<type>]("<msg>")`
                case String.stripPrefix (Pattern "gopurs_runtime.Fail[") s >>= String.stripSuffix (Pattern "\")") of
                  Just inner -> String.contains (Pattern "](\"") inner
                  Nothing -> false

-- | Collect free variables captured from `enclosingScope` inside a candidate
-- | closure body. Returns `Nothing` (fail-closed) if any unknown `GoVar`,
-- | unanalyzed `GoRaw`, or `GoForRange` appears inside the closure.
analyzeClosureCaptures :: Scope -> String -> Array GoExpr -> Maybe (Set String)
analyzeClosureCaptures enclosingScope argName bodyStmts =
  let
    initBound = if argName == "" || argName == "_" then Set.empty else Set.singleton argName
  in
    map _.caps (walkStmts [ initBound ] Set.empty bodyStmts)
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
              if isSafeClosureRaw (unionBound stack) t then
                Just { stack, caps }
              else
                Nothing
    GoBlock ss ->
      walkStmts stack caps ss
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
    GoForRange _ _ ->
      Nothing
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
    GoRef _ -> Just caps
    GoString _ -> Just caps
    GoInt _ -> Just caps
    GoContinue _ -> Just caps
    GoCall fn args -> walkExpr stack caps fn >>= \c -> walkExprs stack c args
    GoTypeApply fn _ -> walkExpr stack caps fn
    GoSelector o _ -> walkExpr stack caps o
    GoBlock ss -> map _.caps (walkStmts stack caps ss)
    GoReturn e -> walkExpr stack caps e
    GoAssign _ e -> walkExpr stack caps e
    GoMutate v e -> walkVar stack caps v >>= \c -> walkExpr stack c e
    GoRecordDict _ fs -> walkExprs stack caps (map snd fs)
    GoRecordUpdateDict b fs -> walkExpr stack caps b >>= \c -> walkExprs stack c (map snd fs)
    GoRecordUpdateStatic b _ u1 u2 ->
      walkExpr stack caps b >>= \c -> walkExprs stack c (map snd u1) >>= \c2 -> walkExprs stack c2 (map snd u2)
    GoRecordUpdateNative _ b fs -> walkExpr stack caps b >>= \c -> walkExprs stack c (map snd fs)
    GoIIFE v b body -> do
      c1 <- walkExpr stack caps b
      let innerStack = Array.snoc stack (if v == "_" then Set.empty else Set.singleton v)
      walkExpr innerStack c1 body
    GoLetRec bs body -> do
      let names = Set.fromFoldable (Array.filter (_ /= "_") (map fst bs))
      let innerStack = Array.snoc stack names
      c1 <- walkExprs innerStack caps (map snd bs)
      walkExpr innerStack c1 body
    GoRecordAccess o _ -> walkExpr stack caps o
    GoStructAccess o _ -> walkExpr stack caps o
    GoRecordFieldAccess o _ -> walkExpr stack caps o
    GoRecordAccessStatic o _ _ -> walkExpr stack caps o
    GoConstructor _ _ _ args -> walkExprs stack caps args
    GoConstructorDict _ args -> walkExprs stack caps args
    GoConstructorAccess o _ _ _ _ -> walkExpr stack caps o
    GoBranch bs def -> do
      c1 <- foldl (\mbC (Tuple cond val) -> mbC >>= \c -> walkExpr stack c cond >>= \c' -> walkExpr stack c' val) (Just caps) bs
      walkExpr stack c1 def
    GoBinOp _ l r -> walkExpr stack caps l >>= \c -> walkExpr stack c r
    GoPrefixOp _ e -> walkExpr stack caps e
    GoTypeAssertion e _ -> walkExpr stack caps e
    GoIndex e i -> walkExpr stack caps e >>= \c -> walkExpr stack c i
    GoBoxStructPointer _ e -> walkExpr stack caps e
    GoBoxIntArray e -> walkExpr stack caps e
    GoUnboxIntArray e -> walkExpr stack caps e
    GoFreshFilterArray e -> walkExpr stack caps e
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
    GoStructValue _ _ args -> walkExprs stack caps args

isRuntimeFuncCall :: GoExpr -> Boolean
isRuntimeFuncCall = case _ of
  GoSelector (GoVar "gopurs_runtime") "Func" -> true
  GoVar "gopurs_runtime.Func" -> true
  _ -> false

rewriteExpr
  :: String
  -> Map String GoType
  -> Set String
  -> Scope
  -> LiftState
  -> GoExpr
  -> { st :: LiftState, expr :: GoExpr }
rewriteExpr modNameStr fnRetMap mutated = go
  where
  goStmts :: Array Scope -> LiftState -> Array GoExpr -> { stack :: Array Scope, st :: LiftState, ss :: Array GoExpr }
  goStmts stack st ss = foldl
    (\acc stmt ->
      let
        curScope = fromMaybe emptyScope (Array.last acc.stack)
        stepStmt = case stmt of
          GoRaw code ->
            let t = String.trim code.text
            in
              if t == "{" then
                { stack: Array.snoc acc.stack curScope, st: acc.st, stmt }
              else if t == "}" then
                { stack: fromMaybe acc.stack (map _.init (Array.unsnoc acc.stack)), st: acc.st, stmt }
              else case parseRawVarDecl t of
                Just { name, isInt64 } ->
                  let nextSc = if isInt64 then addTypedLocal mutated name TypeInt64 curScope else addNonInt64Local name curScope
                  in { stack: setTop acc.stack nextSc, st: acc.st, stmt }
                Nothing -> case parseRawShortDecl t of
                  Just name ->
                    { stack: setTop acc.stack (addNonInt64Local name curScope), st: acc.st, stmt }
                  Nothing ->
                    { stack: acc.stack, st: acc.st, stmt }
          GoBlock inner ->
            let r = goStmts acc.stack acc.st inner
            in { stack: r.stack, st: r.st, stmt: GoBlock r.ss }
          GoAssign name rhs ->
            let
              r = go curScope acc.st rhs
              isInt = isGuaranteedInt64Expr fnRetMap curScope.int64Locals r.expr
              nextSc = if isInt then addTypedLocal mutated name TypeInt64 curScope else addNonInt64Local name curScope
            in
              { stack: setTop acc.stack nextSc, st: r.st, stmt: GoAssign name r.expr }
          GoMutate name rhs ->
            let r = go curScope acc.st rhs
            in { stack: acc.stack, st: r.st, stmt: GoMutate name r.expr }
          GoIfElse c y n ->
            let
              rc = go curScope acc.st c
              ry = goStmts [ curScope ] rc.st y
              rn = goStmts [ curScope ] ry.st n
            in
              { stack: acc.stack, st: rn.st, stmt: GoIfElse rc.expr ry.ss rn.ss }
          GoFor lbl inner ->
            let r = goStmts [ curScope ] acc.st inner
            in { stack: acc.stack, st: r.st, stmt: GoFor lbl r.ss }
          GoForRange hdr inner ->
            let
              hdrVars = case String.indexOf (Pattern ":=") hdr of
                Nothing -> []
                Just idx -> extractIdents (String.take idx hdr)
              innerSc = foldl (flip addNonInt64Local) curScope hdrVars
              r = goStmts [ innerSc ] acc.st inner
            in
              { stack: acc.stack, st: r.st, stmt: GoForRange hdr r.ss }
          other ->
            let r = go curScope acc.st other
            in { stack: acc.stack, st: r.st, stmt: r.expr }
      in
        { stack: stepStmt.stack, st: stepStmt.st, ss: Array.snoc acc.ss stepStmt.stmt })
    { stack, st, ss: [] }
    ss

  setTop :: Array Scope -> Scope -> Array Scope
  setTop stack sc = case Array.unsnoc stack of
    Nothing -> [ sc ]
    Just { init } -> Array.snoc init sc

  goMany :: Scope -> LiftState -> Array GoExpr -> { st :: LiftState, xs :: Array GoExpr }
  goMany sc st xs = foldl
    (\acc x ->
      let r = go sc acc.st x
      in { st: r.st, xs: Array.snoc acc.xs r.expr })
    { st, xs: [] }
    xs

  goPairs :: forall k. Scope -> LiftState -> Array (Tuple k GoExpr) -> { st :: LiftState, xs :: Array (Tuple k GoExpr) }
  goPairs sc st xs = foldl
    (\acc (Tuple k v) ->
      let r = go sc acc.st v
      in { st: r.st, xs: Array.snoc acc.xs (Tuple k r.expr) })
    { st, xs: [] }
    xs

  tryLiftFunc :: Scope -> LiftState -> GoExpr -> Maybe { st :: LiftState, expr :: GoExpr }
  tryLiftFunc sc st fnExpr = case fnExpr of
    GoFuncBlock [ Tuple argName TypeValue ] bodyStmts TypeValue ->
      liftBody sc st argName bodyStmts
    GoFuncLit [ Tuple argName TypeValue ] bodyStmts retExpr TypeValue ->
      liftBody sc st argName (Array.snoc bodyStmts (GoReturn retExpr))
    _ -> Nothing

  liftBody :: Scope -> LiftState -> String -> Array GoExpr -> Maybe { st :: LiftState, expr :: GoExpr }
  liftBody sc st argName bodyStmts =
    if Array.any hasGenericParamInExpr bodyStmts then Nothing
    else case analyzeClosureCaptures sc argName bodyStmts of
      Nothing -> Nothing
      Just capSet ->
        let
          caps = Array.fromFoldable capSet
        in
          if not (Array.all (\v -> Set.member v sc.int64Locals) caps) then
            Nothing
          else case caps of
            [ c1 ] ->
              let
                id = st.nextId
                fnName = "Cap1_" <> modNameStr <> "_" <> show id
                fnSym = generated modNameStr fnName
                decl = GoFunctionDecl
                  { name: fnSym
                  , params: [ Tuple c1 TypeInt64, Tuple argName TypeValue ]
                  , result: TypeValue
                  , body: GoBlock bodyStmts
                  }
                st' = { nextId: id + 1, decls: Array.snoc st.decls decl }
                expr' = GoCall (GoSelector (GoVar "gopurs_runtime") "FuncCapInt")
                  [ GoRef (SymbolReference fnSym), GoVar c1 ]
              in
                Just { st: st', expr: expr' }
            [ c1, c2 ] ->
              let
                id = st.nextId
                wideName = "Cap2_" <> modNameStr <> "_" <> show id
                wideSym = generated modNameStr wideName
                packedName = "Cap2P_" <> modNameStr <> "_" <> show id
                packedSym = generated modNameStr packedName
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
              in
                Just { st: st', expr: expr' }
            _ -> Nothing

  go :: Scope -> LiftState -> GoExpr -> { st :: LiftState, expr :: GoExpr }
  go sc st expr = case expr of
    GoCall fn [ arg ] | isRuntimeFuncCall fn ->
      -- First rewrite inside the closure bottom-up so nested closures lift first.
      let
        ra = go sc st arg
      in
        case tryLiftFunc sc ra.st ra.expr of
          Just lifted -> lifted
          Nothing -> { st: ra.st, expr: GoCall fn [ ra.expr ] }
    GoBlock ss ->
      let r = goStmts [ sc ] st ss
      in { st: r.st, expr: GoBlock r.ss }
    GoFuncBlock ps ss rt ->
      let
        innerSc = foldl (\s (Tuple p ty) -> addTypedLocal mutated p ty s) sc ps
        r = goStmts [ innerSc ] st ss
      in
        { st: r.st, expr: GoFuncBlock ps r.ss rt }
    GoFuncLit ps ss ret rt ->
      let
        innerSc = foldl (\s (Tuple p ty) -> addTypedLocal mutated p ty s) sc ps
        rs = goStmts [ innerSc ] st ss
        topSc = fromMaybe innerSc (Array.last rs.stack)
        rr = go topSc rs.st ret
      in
        { st: rr.st, expr: GoFuncLit ps rs.ss rr.expr rt }
    GoCall fn args ->
      let
        rf = go sc st fn
        ra = goMany sc rf.st args
      in { st: ra.st, expr: GoCall rf.expr ra.xs }
    GoTypeApply fn tys ->
      let r = go sc st fn
      in { st: r.st, expr: GoTypeApply r.expr tys }
    GoSelector o f ->
      let r = go sc st o
      in { st: r.st, expr: GoSelector r.expr f }
    GoReturn e ->
      let r = go sc st e
      in { st: r.st, expr: GoReturn r.expr }
    GoAssign k e ->
      let r = go sc st e
      in { st: r.st, expr: GoAssign k r.expr }
    GoMutate k e ->
      let r = go sc st e
      in { st: r.st, expr: GoMutate k r.expr }
    GoIfElse c y n ->
      let
        rc = go sc st c
        ry = goStmts [ sc ] rc.st y
        rn = goStmts [ sc ] ry.st n
      in { st: rn.st, expr: GoIfElse rc.expr ry.ss rn.ss }
    GoFor lbl ss ->
      let r = goStmts [ sc ] st ss
      in { st: r.st, expr: GoFor lbl r.ss }
    GoForRange hdr ss ->
      let
        hdrVars = case String.indexOf (Pattern ":=") hdr of
          Nothing -> []
          Just idx -> extractIdents (String.take idx hdr)
        innerSc = foldl (flip addNonInt64Local) sc hdrVars
        r = goStmts [ innerSc ] st ss
      in { st: r.st, expr: GoForRange hdr r.ss }
    GoRecordDict ty fs ->
      let r = goPairs sc st fs
      in { st: r.st, expr: GoRecordDict ty r.xs }
    GoRecordUpdateDict b fs ->
      let
        rb = go sc st b
        rf = goPairs sc rb.st fs
      in { st: rf.st, expr: GoRecordUpdateDict rb.expr rf.xs }
    GoRecordUpdateStatic b sz u1 u2 ->
      let
        rb = go sc st b
        r1 = goPairs sc rb.st u1
        r2 = goPairs sc r1.st u2
      in { st: r2.st, expr: GoRecordUpdateStatic rb.expr sz r1.xs r2.xs }
    GoRecordUpdateNative ty b fs ->
      let
        rb = go sc st b
        rf = goPairs sc rb.st fs
      in { st: rf.st, expr: GoRecordUpdateNative ty rb.expr rf.xs }
    GoIIFE k b body ->
      let
        rb = go sc st b
        isInt = isGuaranteedInt64Expr fnRetMap sc.int64Locals rb.expr
        innerSc = if isInt then addTypedLocal mutated k TypeInt64 sc else addNonInt64Local k sc
        rbody = go innerSc rb.st body
      in { st: rbody.st, expr: GoIIFE k rb.expr rbody.expr }
    GoLetRec bs body ->
      let
        innerSc = foldl (\s (Tuple k _) -> addNonInt64Local k s) sc bs
        rbs = goPairs innerSc st bs
        rbody = go innerSc rbs.st body
      in { st: rbody.st, expr: GoLetRec rbs.xs rbody.expr }
    GoRecordAccess o f ->
      let r = go sc st o
      in { st: r.st, expr: GoRecordAccess r.expr f }
    GoStructAccess o f ->
      let r = go sc st o
      in { st: r.st, expr: GoStructAccess r.expr f }
    GoRecordFieldAccess o f ->
      let r = go sc st o
      in { st: r.st, expr: GoRecordFieldAccess r.expr f }
    GoRecordAccessStatic o sz i ->
      let r = go sc st o
      in { st: r.st, expr: GoRecordAccessStatic r.expr sz i }
    GoConstructor tag sym tys args ->
      let r = goMany sc st args
      in { st: r.st, expr: GoConstructor tag sym tys r.xs }
    GoConstructorDict tag args ->
      let r = goMany sc st args
      in { st: r.st, expr: GoConstructorDict tag r.xs }
    GoConstructorAccess o sym tys i b ->
      let r = go sc st o
      in { st: r.st, expr: GoConstructorAccess r.expr sym tys i b }
    GoBranch bs def ->
      let
        rbs = foldl
          (\acc (Tuple c v) ->
            let
              rc = go sc acc.st c
              rv = go sc rc.st v
            in { st: rv.st, xs: Array.snoc acc.xs (Tuple rc.expr rv.expr) })
          { st, xs: [] }
          bs
        rdef = go sc rbs.st def
      in { st: rdef.st, expr: GoBranch rbs.xs rdef.expr }
    GoBinOp op l r ->
      let
        rl = go sc st l
        rr = go sc rl.st r
      in { st: rr.st, expr: GoBinOp op rl.expr rr.expr }
    GoPrefixOp op e ->
      let r = go sc st e
      in { st: r.st, expr: GoPrefixOp op r.expr }
    GoTypeAssertion e ty ->
      let r = go sc st e
      in { st: r.st, expr: GoTypeAssertion r.expr ty }
    GoIndex e i ->
      let
        re = go sc st e
        ri = go sc re.st i
      in { st: ri.st, expr: GoIndex re.expr ri.expr }
    GoBoxStructPointer h e ->
      let r = go sc st e
      in { st: r.st, expr: GoBoxStructPointer h r.expr }
    GoBoxIntArray e ->
      let r = go sc st e
      in { st: r.st, expr: GoBoxIntArray r.expr }
    GoUnboxIntArray e ->
      let r = go sc st e
      in { st: r.st, expr: GoUnboxIntArray r.expr }
    GoFreshFilterArray e ->
      let r = go sc st e
      in { st: r.st, expr: GoFreshFilterArray r.expr }
    GoStructValue n tys args ->
      let r = goMany sc st args
      in { st: r.st, expr: GoStructValue n tys r.xs }
    other ->
      { st, expr: other }

--------------------------------------------------------------------------------
-- Pass 5B: Nested ADT Struct Coalescing
--------------------------------------------------------------------------------

maxCoalesceNodes :: Int
maxCoalesceNodes = 8

type PackAccum =
  { fields :: Array String
  , imports :: Set String
  , stmts :: Array GoExpr
  }

coalesceAdtDecls :: Array GoDecl -> Array GoDecl
coalesceAdtDecls = map case _ of
  GoFunctionDecl fn ->
    let r = coalesceExpr 0 fn.body
    in GoFunctionDecl (fn { body = r.expr })
  other -> other

coalesceExpr :: Int -> GoExpr -> { nextId :: Int, expr :: GoExpr }
coalesceExpr = go
  where
  goMany id xs = foldl
    (\acc x ->
      let r = go acc.nextId x
      in { nextId: r.nextId, xs: Array.snoc acc.xs r.expr })
    { nextId: id, xs: [] }
    xs

  goPairs :: forall k. Int -> Array (Tuple k GoExpr) -> { nextId :: Int, xs :: Array (Tuple k GoExpr) }
  goPairs id xs = foldl
    (\acc (Tuple k v) ->
      let r = go acc.nextId v
      in { nextId: r.nextId, xs: Array.snoc acc.xs (Tuple k r.expr) })
    { nextId: id, xs: [] }
    xs

  goStmts :: Int -> Array GoExpr -> { nextId :: Int, ss :: Array GoExpr }
  goStmts id ss = foldl
    (\acc stmt ->
      let r = goStmt acc.nextId stmt
      in { nextId: r.nextId, ss: acc.ss <> r.stmts })
    { nextId: id, ss: [] }
    ss

  goStmt :: Int -> GoExpr -> { nextId :: Int, stmts :: Array GoExpr }
  goStmt id stmt = case stmt of
    GoReturn rhs ->
      let rRhs = go id rhs
      in case tryPackRoot rRhs.nextId rRhs.expr of
        Just packed -> { nextId: packed.nextId, stmts: packed.prefix <> [ GoReturn packed.expr ] }
        Nothing -> { nextId: rRhs.nextId, stmts: [ GoReturn rRhs.expr ] }
    GoAssign name rhs ->
      let rRhs = go id rhs
      in case tryPackRoot rRhs.nextId rRhs.expr of
        Just packed -> { nextId: packed.nextId, stmts: packed.prefix <> [ GoAssign name packed.expr ] }
        Nothing -> { nextId: rRhs.nextId, stmts: [ GoAssign name rRhs.expr ] }
    GoMutate name rhs ->
      let rRhs = go id rhs
      in case tryPackRoot rRhs.nextId rRhs.expr of
        Just packed -> { nextId: packed.nextId, stmts: packed.prefix <> [ GoMutate name packed.expr ] }
        Nothing -> { nextId: rRhs.nextId, stmts: [ GoMutate name rRhs.expr ] }
    GoBlock inner ->
      let r = goStmts id inner
      in { nextId: r.nextId, stmts: [ GoBlock r.ss ] }
    GoIfElse c y n ->
      let
        rc = go id c
        ry = goStmts rc.nextId y
        rn = goStmts ry.nextId n
      in { nextId: rn.nextId, stmts: [ GoIfElse rc.expr ry.ss rn.ss ] }
    GoFor lbl inner ->
      let r = goStmts id inner
      in { nextId: r.nextId, stmts: [ GoFor lbl r.ss ] }
    GoForRange hdr inner ->
      let r = goStmts id inner
      in { nextId: r.nextId, stmts: [ GoForRange hdr r.ss ] }
    other ->
      let r = go id other
      in { nextId: r.nextId, stmts: [ r.expr ] }

  go :: Int -> GoExpr -> { nextId :: Int, expr :: GoExpr }
  go id expr = case expr of
    GoBlock ss ->
      let r = goStmts id ss
      in { nextId: r.nextId, expr: GoBlock r.ss }
    GoIfElse c y n ->
      let
        rc = go id c
        ry = goStmts rc.nextId y
        rn = goStmts ry.nextId n
      in { nextId: rn.nextId, expr: GoIfElse rc.expr ry.ss rn.ss }
    GoFor lbl ss ->
      let r = goStmts id ss
      in { nextId: r.nextId, expr: GoFor lbl r.ss }
    GoForRange hdr ss ->
      let r = goStmts id ss
      in { nextId: r.nextId, expr: GoForRange hdr r.ss }
    GoFuncBlock ps ss rt ->
      let r = goStmts id ss
      in { nextId: r.nextId, expr: GoFuncBlock ps r.ss rt }
    GoFuncLit ps ss ret rt ->
      let
        rs = goStmts id (Array.snoc ss (GoReturn ret))
      in
        if rs.nextId == id then
          let
            r1 = goStmts id ss
            r2 = go r1.nextId ret
          in { nextId: r2.nextId, expr: GoFuncLit ps r1.ss r2.expr rt }
        else
          { nextId: rs.nextId, expr: GoFuncBlock ps rs.ss rt }
    GoCall fn args ->
      let
        rf = go id fn
        ra = goMany rf.nextId args
      in { nextId: ra.nextId, expr: GoCall rf.expr ra.xs }
    GoTypeApply fn tys ->
      let r = go id fn
      in { nextId: r.nextId, expr: GoTypeApply r.expr tys }
    GoSelector o f ->
      let r = go id o
      in { nextId: r.nextId, expr: GoSelector r.expr f }
    GoReturn e ->
      let r = go id e
      in { nextId: r.nextId, expr: GoReturn r.expr }
    GoAssign k e ->
      let r = go id e
      in { nextId: r.nextId, expr: GoAssign k r.expr }
    GoMutate k e ->
      let r = go id e
      in { nextId: r.nextId, expr: GoMutate k r.expr }
    GoRecordDict ty fs ->
      let r = goPairs id fs
      in { nextId: r.nextId, expr: GoRecordDict ty r.xs }
    GoRecordUpdateDict b fs ->
      let
        rb = go id b
        rf = goPairs rb.nextId fs
      in { nextId: rf.nextId, expr: GoRecordUpdateDict rb.expr rf.xs }
    GoRecordUpdateStatic b sz u1 u2 ->
      let
        rb = go id b
        r1 = goPairs rb.nextId u1
        r2 = goPairs r1.nextId u2
      in { nextId: r2.nextId, expr: GoRecordUpdateStatic rb.expr sz r1.xs r2.xs }
    GoRecordUpdateNative ty b fs ->
      let
        rb = go id b
        rf = goPairs rb.nextId fs
      in { nextId: rf.nextId, expr: GoRecordUpdateNative ty rb.expr rf.xs }
    GoIIFE k b body ->
      let
        rb = go id b
        rbody = go rb.nextId body
      in { nextId: rbody.nextId, expr: GoIIFE k rb.expr rbody.expr }
    GoLetRec bs body ->
      let
        rbs = goPairs id bs
        rbody = go rbs.nextId body
      in { nextId: rbody.nextId, expr: GoLetRec rbs.xs rbody.expr }
    GoRecordAccess o f ->
      let r = go id o
      in { nextId: r.nextId, expr: GoRecordAccess r.expr f }
    GoStructAccess o f ->
      let r = go id o
      in { nextId: r.nextId, expr: GoStructAccess r.expr f }
    GoRecordFieldAccess o f ->
      let r = go id o
      in { nextId: r.nextId, expr: GoRecordFieldAccess r.expr f }
    GoRecordAccessStatic o sz i ->
      let r = go id o
      in { nextId: r.nextId, expr: GoRecordAccessStatic r.expr sz i }
    GoConstructor tag sym tys args ->
      let r = goMany id args
      in { nextId: r.nextId, expr: GoConstructor tag sym tys r.xs }
    GoConstructorDict tag args ->
      let r = goMany id args
      in { nextId: r.nextId, expr: GoConstructorDict tag r.xs }
    GoConstructorAccess o sym tys i b ->
      let r = go id o
      in { nextId: r.nextId, expr: GoConstructorAccess r.expr sym tys i b }
    GoBranch bs def ->
      let
        rbs = foldl
          (\acc (Tuple c v) ->
            let
              rc = go acc.nextId c
              rv = go rc.nextId v
            in { nextId: rv.nextId, xs: Array.snoc acc.xs (Tuple rc.expr rv.expr) })
          { nextId: id, xs: [] }
          bs
        rdef = go rbs.nextId def
      in { nextId: rdef.nextId, expr: GoBranch rbs.xs rdef.expr }
    GoBinOp op l r ->
      let
        rl = go id l
        rr = go rl.nextId r
      in { nextId: rr.nextId, expr: GoBinOp op rl.expr rr.expr }
    GoPrefixOp op e ->
      let r = go id e
      in { nextId: r.nextId, expr: GoPrefixOp op r.expr }
    GoTypeAssertion e ty ->
      let r = go id e
      in { nextId: r.nextId, expr: GoTypeAssertion r.expr ty }
    GoIndex e i ->
      let
        re = go id e
        ri = go re.nextId i
      in { nextId: ri.nextId, expr: GoIndex re.expr ri.expr }
    GoBoxStructPointer h e ->
      let r = go id e
      in { nextId: r.nextId, expr: GoBoxStructPointer h r.expr }
    GoBoxIntArray e ->
      let r = go id e
      in { nextId: r.nextId, expr: GoBoxIntArray r.expr }
    GoUnboxIntArray e ->
      let r = go id e
      in { nextId: r.nextId, expr: GoUnboxIntArray r.expr }
    GoFreshFilterArray e ->
      let r = go id e
      in { nextId: r.nextId, expr: GoFreshFilterArray r.expr }
    GoStructValue n tys args ->
      let r = goMany id args
      in { nextId: r.nextId, expr: GoStructValue n tys r.xs }
    other ->
      { nextId: id, expr: other }

tryPackRoot :: Int -> GoExpr -> Maybe { nextId :: Int, prefix :: Array GoExpr, expr :: GoExpr }
tryPackRoot id rootExpr
  | not (isEligibleCtorRoot rootExpr) = Nothing
  | otherwise =
      let
        packVar = "__adt_pack_" <> show id
        initAcc = { fields: [], imports: Set.empty, stmts: [] }
        res = packNode packVar initAcc rootExpr
      in
        if Array.length res.acc.fields < 2 then
          Nothing
        else
          let
            structDecl = packVar <> " := new(struct{ " <> String.joinWith "; " res.acc.fields <> " })"
            allocStmt = GoRaw { text: structDecl, imports: Array.fromFoldable res.acc.imports }
          in
            Just
              { nextId: id + 1
              , prefix: Array.cons allocStmt res.acc.stmts
              , expr: res.expr
              }

isEligibleCtor :: String -> GoSymbol -> Array GoType -> Array GoExpr -> Boolean
isEligibleCtor _ _ typeArgs args =
  not (Array.null args) && not (Array.any hasGenericParam typeArgs)

isEligibleCtorRoot :: GoExpr -> Boolean
isEligibleCtorRoot = case _ of
  GoBoxStructPointer _ (GoConstructor tag sym typeArgs args) ->
    isEligibleCtor tag sym typeArgs args
  GoConstructor tag sym typeArgs args ->
    isEligibleCtor tag sym typeArgs args
  _ -> false

-- | Walk a constructor tree in exact left-to-right operand order, assigning
-- | each packed node's `Rc` and `V0..V(k-1)` fields directly into `packVar`.
packNode :: String -> PackAccum -> GoExpr -> { acc :: PackAccum, expr :: GoExpr }
packNode packVar acc expr
  | Array.length acc.fields >= maxCoalesceNodes = { acc, expr }
  | otherwise = case expr of
      GoBoxStructPointer hash (GoConstructor tag sym typeArgs args)
        | isEligibleCtor tag sym typeArgs args ->
            let r = packCtor packVar acc tag sym typeArgs args
            in { acc: r.acc, expr: GoBoxStructPointer hash r.ptrExpr }
      GoConstructor tag sym typeArgs args
        | isEligibleCtor tag sym typeArgs args ->
            let r = packCtor packVar acc tag sym typeArgs args
            in { acc: r.acc, expr: r.ptrExpr }
      _ ->
        { acc, expr }

packCtor
  :: String
  -> PackAccum
  -> String
  -> GoSymbol
  -> Array GoType
  -> Array GoExpr
  -> { acc :: PackAccum, ptrExpr :: GoExpr }
packCtor packVar acc tag sym typeArgs args =
  let
    slotIdx = Array.length acc.fields
    fieldName = "F" <> show slotIdx
    ctorTyStr = structTypeName sym.name typeArgs
    imports1 = foldl (flip collectTypeImports) acc.imports typeArgs
    rcStmt = if tag == "" then [] else [ rawGo (packVar <> "." <> fieldName <> ".Rc = 1") ]
    acc1 =
      { fields: Array.snoc acc.fields (fieldName <> " " <> ctorTyStr)
      , imports: imports1
      , stmts: acc.stmts <> rcStmt
      }
    acc2 = foldl
      (\a (Tuple j arg) ->
        let
          child = packNode packVar a arg
          assignField = GoMutate (packVar <> "." <> fieldName <> ".V" <> show j) child.expr
        in
          child.acc { stmts = Array.snoc child.acc.stmts assignField })
      acc1
      (Array.mapWithIndex Tuple args)
  in
    { acc: acc2
    , ptrExpr: rawGo ("&" <> packVar <> "." <> fieldName)
    }
