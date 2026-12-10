module Gopurs.Opt.Linear.OwnedListLoops.AsciiHoist
  ( hoistStringIsASCIIWithInfo
  , isAsciiSlicePreservingBody
  , rewriteCallerAsciiSplit
  ) where

import Prelude
import Data.Array as Array
import Data.Char as Char
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as CodeUnits
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)
import Gopurs.Opt.Linear.OwnedListLoops.Common (AsciiHoistResult)

hoistStringIsASCIIWithInfo :: Array (Tuple String GoType) -> GoExpr -> AsciiHoistResult
hoistStringIsASCIIWithInfo params body =
  let
    emptyRes = { hoistParams: [], knownAscii: Map.empty, preamble: [], bodyNoPreamble: body }
    strParams :: Array String
    strParams = Array.mapMaybe
      (\(Tuple p ty) -> case ty of
        TypeString | p /= "_" -> Just p
        _ -> Nothing)
      params
  in
    if Array.null strParams then emptyRes
    else
      let
        mutated :: Set String
        mutated = collectMutatedVars body

        loopAssigns :: Map String (Array GoExpr)
        loopAssigns = collectAllMutateRhs body

        -- Collect all `var x string = src` declarations in the body so both standard
        -- TCO params (`var s_0 string = s_0_loop`) and mutual-TCO SCC params
        -- (`var s_0 string = __scc_p0_loop`) are recognized as loop-invariant when
        -- every copy `x` is immutable and every reassignment of `p` is `p = x` / `p = p`.
        varCopySources :: Map String (Set String)
        varCopySources = collectStringVarCopies body

        aliasesOfParam :: String -> Set String
        aliasesOfParam p =
          let
            direct = Set.filter (\v -> not (Set.member v mutated)) (fromMaybe Set.empty (Map.lookup p varCopySources))
            byName = case String.stripSuffix (Pattern "_loop") p of
              Just baseName | not (Set.member baseName mutated) -> Set.singleton baseName
              _ -> Set.empty
          in Set.union direct byName

        isInvariantParam :: String -> Boolean
        isInvariantParam p =
          if not (Set.member p mutated) then true
          else if String.stripSuffix (Pattern "_loop") p /= Nothing then
            let validAliases = Set.insert p (aliasesOfParam p)
            in Array.all (\rhs -> case rhs of
              GoVar x -> Set.member x validAliases
              _ -> false) (fromMaybe [] (Map.lookup p loopAssigns))
          else false

        immutableParams :: Array String
        immutableParams = Array.filter isInvariantParam strParams
      in
        if Array.null immutableParams then emptyRes
        else
          let
            -- Map each immutable string param (and its invariant loop aliases) to the root param name.
            initAliases :: Map String String
            initAliases = Map.fromFoldable $ Array.concatMap
              (\p ->
                let xs = Array.fromFoldable (aliasesOfParam p)
                in Array.cons (Tuple p p) (map (\a -> Tuple a p) xs))
              immutableParams

            aliasMap :: Map String String
            aliasMap = discoverStringAliases mutated loopAssigns initAliases body

            cuToParam :: Map String String
            cuToParam = collectCuStringVars aliasMap body

            usage :: Map String { count :: Int, inLoop :: Boolean }
            usage = countCachedAsciiUses false cuToParam aliasMap body

            hoistParams :: Array String
            hoistParams = Array.filter
              (\p -> case Map.lookup p usage of
                Just u -> u.inLoop || u.count >= 2
                Nothing -> false)
              immutableParams
          in
            if Array.null hoistParams then emptyRes
            else
              let
                hoistSet = Set.fromFoldable hoistParams
                activeCuMap = Map.filter (\p -> Set.member p hoistSet) cuToParam
                knownAscii = Map.mapMaybe (\rootP -> if Set.member rootP hoistSet then Just ("__ascii_" <> rootP) else Nothing) aliasMap
                preamble = Array.concatMap
                  (\p ->
                    [ rawGo ("__ascii_" <> p <> " := gopurs_runtime.StringIsASCIIFast(" <> p <> ")")
                    , rawGo ("_ = __ascii_" <> p)
                    ])
                  hoistParams
                rewrittenBody = optimizeAsciiCharAtConsumers (rewriteCachedAsciiExpr activeCuMap knownAscii body)
              in
                { hoistParams, knownAscii, preamble, bodyNoPreamble: rewrittenBody }
collectMutatedVars :: GoExpr -> Set String
collectMutatedVars = go Set.empty
  where
  goMany :: Set String -> Array GoExpr -> Set String
  goMany acc xs = foldl go acc xs

  go :: Set String -> GoExpr -> Set String
  go acc = case _ of
    GoMutate dst rhs ->
      let acc1 = if dst /= "_" && String.indexOf (Pattern "var ") dst /= Just 0 then Set.insert dst acc else acc
      in go acc1 rhs
    GoBlock inner -> goMany acc inner
    GoFor _ inner -> goMany acc inner
    GoForRange _ inner -> goMany acc inner
    GoIfElse c y n -> goMany (goMany (go acc c) y) n
    GoAssign _ e -> go acc e
    GoReturn e -> go acc e
    GoCall fn args -> goMany (go acc fn) args
    GoFuncBlock _ inner _ -> goMany acc inner
    GoFuncLit _ inner ret _ -> go (goMany acc inner) ret
    _ -> acc
-- Map each source var `src` to the set of local string vars `x` declared exclusively
-- via `var x string = src` (handles both standard TCO `var s string = s_loop` and
-- mutual-TCO SCC branches `var s string = __scc_p0_loop`).
collectStringVarCopies :: GoExpr -> Map String (Set String)
collectStringVarCopies body =
  let
    -- Map lhs -> Just src (consistent) | Nothing (conflicting non-var or different src)
    record lhs mbSrc m = case Map.lookup lhs m of
      Nothing -> Map.insert lhs mbSrc m
      Just existing -> if existing == mbSrc then m else Map.insert lhs Nothing m
    goMany acc xs = foldl go acc xs
    go acc = case _ of
      GoMutate lhs rhs ->
        let
          acc1 = case String.stripPrefix (Pattern "var ") lhs >>= String.stripSuffix (Pattern " string") of
            Just name -> case rhs of
              GoVar src -> record name (Just src) acc
              _ -> record name Nothing acc
            Nothing -> acc
        in go acc1 rhs
      GoRaw { text } ->
        let
          firstLine = fromMaybe text (Array.head (String.split (Pattern "\n") (String.trim text)))
        in case String.stripPrefix (Pattern "var ") firstLine of
          Just rest -> case String.split (Pattern " string = ") rest of
            [ name, src ] -> record (String.trim name) (Just (String.trim src)) acc
            _ -> acc
          Nothing -> acc
      GoAssign lhs rhs -> go (record lhs Nothing acc) rhs
      GoBlock inner -> goMany acc inner
      GoFor _ inner -> goMany acc inner
      GoForRange _ inner -> goMany acc inner
      GoIfElse c y n -> goMany (goMany (go acc c) y) n
      GoReturn e -> go acc e
      GoCall fn args -> goMany (go acc fn) args
      GoFuncBlock _ inner _ -> goMany acc inner
      GoFuncLit _ inner ret _ -> go (goMany acc inner) ret
      _ -> acc
    byLhs = go Map.empty body
  in
    foldl
      (\m (Tuple lhs mbSrc) -> case mbSrc of
        Just src -> Map.alter (\cur -> Just (Set.insert lhs (fromMaybe Set.empty cur))) src m
        Nothing -> m)
      Map.empty
      (Map.toUnfoldable byLhs :: Array (Tuple String (Maybe String)))
discoverStringAliases :: Set String -> Map String (Array GoExpr) -> Map String String -> GoExpr -> Map String String
discoverStringAliases mutated loopAssigns initAliases body =
  let
    -- Collect `var x_loop string = src` and `var x string = x_loop` pairs,
    -- and keep only loop pairs where `x_loop` is solely reassigned `x_loop = x`.
    loopInits = collectStringLoopInits body
    validLoopAlias m { varName, loopName, initSrc } =
      case Map.lookup initSrc m of
        Nothing -> m
        Just rootParam ->
          let
            rhsList = fromMaybe [] (Map.lookup loopName loopAssigns)
            allSelf = Array.all (\rhs -> case rhs of
              GoVar x -> x == varName || x == loopName || x == initSrc
              _ -> false) rhsList
            varMutated = Set.member varName mutated
          in
            if allSelf && not varMutated then
              Map.insert varName rootParam (Map.insert loopName rootParam m)
            else m
  in
    foldl validLoopAlias initAliases loopInits
type StringLoopInit = { varName :: String, loopName :: String, initSrc :: String }
collectStringLoopInits :: GoExpr -> Array StringLoopInit
collectStringLoopInits = go
  where
  go :: GoExpr -> Array StringLoopInit
  go = case _ of
    GoMutate lhs (GoVar initSrc) ->
      case String.stripPrefix (Pattern "var ") lhs >>= String.stripSuffix (Pattern " string") of
        Just loopName -> case String.stripSuffix (Pattern "_loop") loopName of
          Just varName -> [ { varName, loopName, initSrc } ]
          Nothing -> []
        Nothing -> []
    GoBlock inner -> Array.concatMap go inner
    GoFor _ inner -> Array.concatMap go inner
    GoForRange _ inner -> Array.concatMap go inner
    GoIfElse c y n -> go c <> Array.concatMap go y <> Array.concatMap go n
    GoAssign _ e -> go e
    GoReturn e -> go e
    GoCall fn args -> go fn <> Array.concatMap go args
    GoFuncBlock _ inner _ -> Array.concatMap go inner
    GoFuncLit _ inner ret _ -> Array.concatMap go inner <> go ret
    _ -> []
collectAllMutateRhs :: GoExpr -> Map String (Array GoExpr)
collectAllMutateRhs = go Map.empty
  where
  goMany :: Map String (Array GoExpr) -> Array GoExpr -> Map String (Array GoExpr)
  goMany acc xs = foldl go acc xs

  go :: Map String (Array GoExpr) -> GoExpr -> Map String (Array GoExpr)
  go acc = case _ of
    GoMutate dst rhs ->
      let
        acc1 =
          if dst /= "_" && String.indexOf (Pattern "var ") dst /= Just 0 then
            Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) rhs)) dst acc
          else acc
      in go acc1 rhs
    GoBlock inner -> goMany acc inner
    GoFor _ inner -> goMany acc inner
    GoForRange _ inner -> goMany acc inner
    GoIfElse c y n -> goMany (goMany (go acc c) y) n
    GoAssign _ e -> go acc e
    GoReturn e -> go acc e
    GoCall fn args -> goMany (go acc fn) args
    GoFuncBlock _ inner _ -> goMany acc inner
    GoFuncLit _ inner ret _ -> go (goMany acc inner) ret
    _ -> acc
collectCuStringVars :: Map String String -> GoExpr -> Map String String
collectCuStringVars aliasMap = go Map.empty
  where
  goMany :: Map String String -> Array GoExpr -> Map String String
  goMany acc xs = foldl go acc xs

  go :: Map String String -> GoExpr -> Map String String
  go acc = case _ of
    GoAssign dst (GoVar src) | String.indexOf (Pattern "__cu_s_") dst == Just 0 ->
      case Map.lookup src aliasMap of
        Just rootParam -> Map.insert dst rootParam acc
        Nothing -> acc
    GoBlock inner -> goMany acc inner
    GoFor _ inner -> goMany acc inner
    GoForRange _ inner -> goMany acc inner
    GoIfElse c y n -> goMany (goMany (go acc c) y) n
    GoAssign _ e -> go acc e
    GoMutate _ e -> go acc e
    GoReturn e -> go acc e
    GoCall fn args -> goMany (go acc fn) args
    GoFuncBlock _ inner _ -> goMany acc inner
    GoFuncLit _ inner ret _ -> go (goMany acc inner) ret
    _ -> acc
parseCuCachedAsciiVar :: String -> Maybe String
parseCuCachedAsciiVar text = do
  let prefix = "gopurs_runtime.StringIsCachedASCII("
  idx <- String.indexOf (Pattern prefix) text
  let rest = String.drop (idx + String.length prefix) text
  closeIdx <- String.indexOf (Pattern ")") rest
  Just (String.take closeIdx rest)
matchTakeOrDropCUCall :: GoExpr -> Maybe { isTake :: Boolean, nExpr :: GoExpr, sVar :: String }
matchTakeOrDropCUCall = case _ of
  GoCall (GoFuncBlock [ Tuple "_n" TypeInt64, Tuple "_s" TypeString ] stmts TypeString) [ nExpr, GoVar sVar ] ->
    case Array.last stmts of
      Just (GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringTakeCU") [ GoVar "_n", GoVar "_s" ])) ->
        Just { isTake: true, nExpr, sVar }
      Just (GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringDropCU") [ GoVar "_n", GoVar "_s" ])) ->
        Just { isTake: false, nExpr, sVar }
      _ -> Nothing
  _ -> Nothing
countCachedAsciiUses :: Boolean -> Map String String -> Map String String -> GoExpr -> Map String { count :: Int, inLoop :: Boolean }
countCachedAsciiUses inLoop0 cuMap0 aliasMap = go Map.empty inLoop0 cuMap0
  where
  addUse :: Boolean -> String -> Map String { count :: Int, inLoop :: Boolean } -> Map String { count :: Int, inLoop :: Boolean }
  addUse inLoop p m =
    Map.alter
      (\cur -> case cur of
        Nothing -> Just { count: 1, inLoop }
        Just u -> Just { count: u.count + 1, inLoop: u.inLoop || inLoop })
      p
      m

  goMany :: Map String { count :: Int, inLoop :: Boolean } -> Boolean -> Map String String -> Array GoExpr -> Map String { count :: Int, inLoop :: Boolean }
  goMany acc inLoop cuMap xs = foldl (\m s -> go m inLoop cuMap s) acc xs

  go :: Map String { count :: Int, inLoop :: Boolean } -> Boolean -> Map String String -> GoExpr -> Map String { count :: Int, inLoop :: Boolean }
  go acc inLoop cuMap expr = case matchTakeOrDropCUCall expr of
    Just { nExpr, sVar } ->
      let
        acc1 = case Map.lookup sVar aliasMap of
          Just p -> addUse inLoop p acc
          Nothing -> acc
      in go acc1 inLoop cuMap nExpr
    Nothing -> case expr of
      GoRaw { text } ->
        case parseCuCachedAsciiVar text >>= (\v -> Map.lookup v cuMap) of
          Just p -> addUse inLoop p acc
          Nothing -> acc
      GoBlock inner -> goMany acc inLoop cuMap inner
      GoFor _ inner -> goMany acc true cuMap inner
      GoForRange _ inner -> goMany acc true cuMap inner
      GoIfElse c y n -> goMany (goMany (go acc inLoop cuMap c) inLoop cuMap y) inLoop cuMap n
      GoAssign _ e -> go acc inLoop cuMap e
      GoMutate _ e -> go acc inLoop cuMap e
      GoReturn e -> go acc inLoop cuMap e
      GoCall (GoSelector (GoVar "gopurs_runtime") "StringLengthCU") [ GoVar sVar ] ->
        case Map.lookup sVar aliasMap of
          Just p -> addUse inLoop p acc
          Nothing -> acc
      GoCall (GoSelector (GoVar "gopurs_runtime") "StringSliceCU") [ aExpr, bExpr, GoVar sVar ] ->
        let
          acc1 = case Map.lookup sVar aliasMap of
            Just p -> addUse inLoop p acc
            Nothing -> acc
        in go (go acc1 inLoop cuMap aExpr) inLoop cuMap bExpr
      GoCall fn args -> goMany (go acc inLoop cuMap fn) inLoop cuMap args
      GoBinOp _ l r -> go (go acc inLoop cuMap l) inLoop cuMap r
      GoPrefixOp _ e -> go acc inLoop cuMap e
      GoStructValue _ _ args -> goMany acc inLoop cuMap args
      GoConstructor _ _ _ args -> goMany acc inLoop cuMap args
      GoBoxStructPointer _ e -> go acc inLoop cuMap e
      GoRecordDict _ ps -> foldl (\a (Tuple _ e) -> go a inLoop cuMap e) acc ps
      GoRecordUpdateNative _ o ps -> foldl (\a (Tuple _ e) -> go a inLoop cuMap e) (go acc inLoop cuMap o) ps
      GoIIFE _ b e -> go (go acc inLoop cuMap b) inLoop cuMap e
      GoFuncBlock _ inner _ -> goMany acc inLoop cuMap inner
      GoFuncLit _ inner ret _ -> go (goMany acc inLoop cuMap inner) inLoop cuMap ret
      _ -> acc
rewriteCachedAsciiExpr :: Map String String -> Map String String -> GoExpr -> GoExpr
rewriteCachedAsciiExpr cuMap knownAscii = go
  where
  go :: GoExpr -> GoExpr
  go expr = case matchTakeOrDropCUCall expr of
    Just { isTake, nExpr, sVar }
      | Just asciiVar <- Map.lookup sVar knownAscii ->
          let
            fastBody =
              if isTake then
                [ GoIfElse (GoVar asciiVar)
                    [ GoIfElse (rawGo "_n <= 0") [ GoReturn (GoString "") ] []
                    , GoIfElse (rawGo "_n < int64(len(_s))") [ GoReturn (rawGo "_s[:int(_n)]") ] []
                    , GoReturn (GoVar "_s")
                    ] []
                , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringTakeCU") [ GoVar "_n", GoVar "_s" ])
                ]
              else
                [ GoIfElse (GoVar asciiVar)
                    [ GoIfElse (rawGo "_n <= 0") [ GoReturn (GoVar "_s") ] []
                    , GoIfElse (rawGo "_n < int64(len(_s))") [ GoReturn (rawGo "_s[int(_n):]") ] []
                    , GoReturn (GoString "")
                    ] []
                , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringDropCU") [ GoVar "_n", GoVar "_s" ])
                ]
          in
            GoCall (GoFuncBlock [ Tuple "_n" TypeInt64, Tuple "_s" TypeString ] fastBody TypeString) [ go nExpr, GoVar sVar ]
    _ -> case expr of
      GoCall (GoSelector (GoVar "gopurs_runtime") "StringLengthCU") [ GoVar sVar ]
        | Just asciiVar <- Map.lookup sVar knownAscii ->
            let
              fastBody =
                [ GoIfElse (GoVar asciiVar)
                    [ GoReturn (rawGo "int64(len(_s))") ] []
                , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringLengthCU") [ GoVar "_s" ])
                ]
            in
              GoCall (GoFuncBlock [ Tuple "_s" TypeString ] fastBody TypeInt64) [ GoVar sVar ]
      GoCall (GoSelector (GoVar "gopurs_runtime") "StringSliceCU") [ aExpr, bExpr, GoVar sVar ]
        | Just asciiVar <- Map.lookup sVar knownAscii ->
            let
              fastBody =
                [ GoIfElse (GoVar asciiVar)
                    [ GoIfElse (rawGo "_a >= 0 && _b >= _a && _b <= int64(len(_s))")
                        [ GoReturn (rawGo "_s[_a:_b]") ] []
                    ] []
                , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringSliceCU") [ GoVar "_a", GoVar "_b", GoVar "_s" ])
                ]
            in
              GoCall (GoFuncBlock [ Tuple "_a" TypeInt64, Tuple "_b" TypeInt64, Tuple "_s" TypeString ] fastBody TypeString) [ go aExpr, go bExpr, GoVar sVar ]
      GoRaw rec ->
        case parseCuCachedAsciiVar rec.text of
          Just v -> case Map.lookup v cuMap of
            Just p ->
              let
                oldCall = "gopurs_runtime.StringIsCachedASCII(" <> v <> ")"
                newVar = "__ascii_" <> p
              in
                GoRaw (rec { text = String.replaceAll (Pattern oldCall) (Replacement newVar) rec.text })
            Nothing -> GoRaw rec
          Nothing -> GoRaw rec
      GoBlock inner -> GoBlock (map go inner)
      GoFor lbl inner -> GoFor lbl (map go inner)
      GoForRange hdr inner -> GoForRange hdr (map go inner)
      GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
      GoAssign k e -> GoAssign k (go e)
      GoMutate k e -> GoMutate k (go e)
      GoReturn e -> GoReturn (go e)
      GoCall fn args -> GoCall (go fn) (map go args)
      GoBinOp op l r -> GoBinOp op (go l) (go r)
      GoPrefixOp op e -> GoPrefixOp op (go e)
      GoStructValue n tys args -> GoStructValue n tys (map go args)
      GoConstructor tag sym tys args -> GoConstructor tag sym tys (map go args)
      GoBoxStructPointer h e -> GoBoxStructPointer h (go e)
      GoRecordDict ty ps -> GoRecordDict ty (map (\(Tuple k e) -> Tuple k (go e)) ps)
      GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (go o) (map (\(Tuple k e) -> Tuple k (go e)) ps)
      GoIIFE k b e -> GoIIFE k (go b) (go e)
      GoFuncBlock ps inner rt -> GoFuncBlock ps (map go inner) rt
      GoFuncLit ps inner ret rt -> GoFuncLit ps (map go inner) (go ret) rt
      other -> other
optimizeAsciiCharAtConsumers :: GoExpr -> GoExpr
optimizeAsciiCharAtConsumers = goExpr
  where
  goExpr :: GoExpr -> GoExpr
  goExpr = case _ of
    GoBlock stmts -> GoBlock (goStmts stmts)
    GoFor lbl inner -> GoFor lbl (goStmts inner)
    GoForRange hdr inner -> GoForRange hdr (goStmts inner)
    GoIfElse c y n -> GoIfElse (goExpr c) (goStmts y) (goStmts n)
    GoAssign k e -> GoAssign k (goExpr e)
    GoMutate k e -> GoMutate k (goExpr e)
    GoReturn e -> GoReturn (goExpr e)
    GoCall fn args -> GoCall (goExpr fn) (map goExpr args)
    GoTypeApply fn tys -> GoTypeApply (goExpr fn) tys
    GoSelector e f -> GoSelector (goExpr e) f
    GoFuncBlock ps inner rt -> GoFuncBlock ps (goStmts inner) rt
    GoFuncLit ps inner ret rt -> GoFuncLit ps (goStmts inner) (goExpr ret) rt
    GoConstructor tag sym tys args -> GoConstructor tag sym tys (map goExpr args)
    GoConstructorDict tag args -> GoConstructorDict tag (map goExpr args)
    GoConstructorAccess e sym tys i b -> GoConstructorAccess (goExpr e) sym tys i b
    GoBoxStructPointer h e -> GoBoxStructPointer h (goExpr e)
    GoBoxIntArray e -> GoBoxIntArray (goExpr e)
    GoUnboxIntArray e -> GoUnboxIntArray (goExpr e)
    GoFreshFilterArray e -> GoFreshFilterArray (goExpr e)
    GoStructValue n tys args -> GoStructValue n tys (map goExpr args)
    GoRecordDict ty props -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (goExpr v)) props)
    GoRecordUpdateNative ty o props -> GoRecordUpdateNative ty (goExpr o) (map (\(Tuple k v) -> Tuple k (goExpr v)) props)
    GoRecordUpdateDict o props -> GoRecordUpdateDict (goExpr o) (map (\(Tuple k v) -> Tuple k (goExpr v)) props)
    GoRecordUpdateStatic o sz u1 u2 ->
      GoRecordUpdateStatic (goExpr o) sz (map (\(Tuple k v) -> Tuple k (goExpr v)) u1) (map (\(Tuple k v) -> Tuple k (goExpr v)) u2)
    GoRecordAccess e f -> GoRecordAccess (goExpr e) f
    GoStructAccess e f -> GoStructAccess (goExpr e) f
    GoRecordFieldAccess e f -> GoRecordFieldAccess (goExpr e) f
    GoRecordAccessStatic e sz idx -> GoRecordAccessStatic (goExpr e) sz idx
    GoBinOp op l r -> GoBinOp op (goExpr l) (goExpr r)
    GoPrefixOp op e -> GoPrefixOp op (goExpr e)
    GoTypeAssertion e ty -> GoTypeAssertion (goExpr e) ty
    GoIndex e i -> GoIndex (goExpr e) (goExpr i)
    GoIIFE k b body -> GoIIFE k (goExpr b) (goExpr body)
    GoLetRec binds body -> GoLetRec (map (\(Tuple k v) -> Tuple k (goExpr v)) binds) (goExpr body)
    GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (goExpr c) (goExpr v)) bs) (goExpr d)
    GoRaw rec -> GoRaw (rec { text = rewriteGenericAsciiBounds rec.text })
    other -> other

  -- Avoid calling StringCharAtCU on out-of-bounds indices when __ascii_P is already true.
  rewriteGenericAsciiBounds :: String -> String
  rewriteGenericAsciiBounds text =
    case parseHoistedCuRaw text of
      Just { iVar, sVar, cVar, okVar, asciiVar } ->
        "if " <> asciiVar <> " { if uint64(" <> iVar <> ") < uint64(len(" <> sVar <> ")) { "
          <> cVar <> " = " <> sVar <> "[" <> iVar <> ":" <> iVar <> "+1]; " <> okVar <> " = true } } else { "
          <> cVar <> ", " <> okVar <> " = gopurs_runtime.StringCharAtCU(" <> iVar <> ", " <> sVar <> ") }"
      Nothing -> text

  goStmts :: Array GoExpr -> Array GoExpr
  goStmts rawStmts = step 0 []
    where
    stmts = Array.concatMap (\s -> case s of
      GoBlock inner -> inner
      other -> [ other ]) rawStmts
    n = Array.length stmts
    step i acc
      | i >= n = acc
      | otherwise = case tryFuseAt stmts i of
          Just { emitted, nextIdx } -> step nextIdx (acc <> emitted)
          Nothing -> case Array.index stmts i of
            Just s -> step (i + 1) (Array.snoc acc (goExpr s))
            Nothing -> acc

  tryFuseAt :: Array GoExpr -> Int -> Maybe { emitted :: Array GoExpr, nextIdx :: Int }
  tryFuseAt stmts i = do
    Tuple iVar iExpr <- case Array.index stmts i of
      Just (GoAssign v e) -> Just (Tuple v e)
      _ -> Nothing
    cuId <- String.stripPrefix (Pattern "__cu_i_") iVar
    Tuple sVar sExpr <- case Array.index stmts (i + 1) of
      Just (GoAssign v e) -> Just (Tuple v e)
      _ -> Nothing
    let cVar = "__cu_c_" <> cuId
    let okVar = "__cu_ok_" <> cuId
    if sVar /= "__cu_s_" <> cuId then Nothing else pure unit
    cDecl <- case Array.index stmts (i + 2) of
      Just (GoRaw { text }) -> Just text
      _ -> Nothing
    okDecl <- case Array.index stmts (i + 3) of
      Just (GoRaw { text }) -> Just text
      _ -> Nothing
    cuRaw <- case Array.index stmts (i + 4) of
      Just (GoRaw { text }) -> Just text
      _ -> Nothing
    if String.trim cDecl /= "var " <> cVar <> " string" || String.trim okDecl /= "var " <> okVar <> " bool" then
      Nothing
    else pure unit
    parsed <- parseHoistedCuRaw cuRaw
    if parsed.iVar /= iVar || parsed.sVar /= sVar || parsed.cVar /= cVar || parsed.okVar /= okVar then
      Nothing
    else pure unit
    vVar <- case Array.index stmts (i + 5) of
      Just (GoAssign v (GoStructValue "Data.Maybe.Maybe" [ TypeString, TypeBool ] [ GoVar cUse, GoVar okUse ]))
        | cUse == cVar && okUse == okVar -> Just v
      _ -> Nothing
    let
      collectBridge idx acc = case Array.index stmts idx of
        Just (GoMutate "_" (GoVar v)) | v == vVar -> collectBridge (idx + 1) acc
        Just (GoRaw { text: t }) | String.trim t == "_ = " <> vVar -> collectBridge (idx + 1) acc
        Just s@(GoRaw { text: t })
          | String.stripPrefix (Pattern "var ") (String.trim t) /= Nothing
          , not (String.contains (Pattern vVar) t) ->
              collectBridge (idx + 1) (Array.snoc acc s)
        _ -> { consumerIdx: idx, bridgeStmts: acc }
      { consumerIdx, bridgeStmts } = collectBridge (i + 6) []
    case tryMatchAsciiEq stmts consumerIdx bridgeStmts cuId iVar iExpr sVar sExpr cVar okVar parsed.asciiVar vVar of
      Just res -> Just res
      Nothing -> tryMatchCharCode stmts consumerIdx bridgeStmts cuId iVar iExpr sVar sExpr cVar okVar parsed.asciiVar vVar

  tryMatchAsciiEq
    :: Array GoExpr -> Int -> Array GoExpr -> String -> String -> GoExpr -> String -> GoExpr
    -> String -> String -> String -> String
    -> Maybe { emitted :: Array GoExpr, nextIdx :: Int }
  tryMatchAsciiEq stmts consumerIdx bridgeStmts _ iVar iExpr sVar sExpr cVar okVar asciiVar vVar = do
    { cond, yes, afterIdx, braced } <- case Array.index stmts consumerIdx, Array.index stmts (consumerIdx + 1), Array.index stmts (consumerIdx + 2) of
      Just (GoRaw { text: "{" }), Just (GoIfElse cond yes []), Just (GoRaw { text: "}" }) ->
        Just { cond, yes, afterIdx: consumerIdx + 3, braced: true }
      Just (GoIfElse cond yes []), _, _ ->
        Just { cond, yes, afterIdx: consumerIdx + 1, braced: false }
      _, _, _ -> Nothing
    { lit, byteCode } <- matchAsciiEqCond vVar cond
    if stmtsMentionVar vVar (Array.drop afterIdx stmts) then Nothing else pure unit
    yesSubst <- substMatchedCharStmts vVar lit yes
    let
      ifStmt = GoIfElse (GoVar okVar) (goStmts yesSubst) []
      wrappedIf = if braced then [ rawGo "{", ifStmt, rawGo "}" ] else [ ifStmt ]
      emitted =
        [ GoAssign iVar (goExpr iExpr)
        , GoAssign sVar (goExpr sExpr)
        , rawGo ("var " <> okVar <> " bool")
        , GoIfElse (GoVar asciiVar)
            [ GoIfElse
                (GoBinOp "<" (GoCall (GoVar "uint64") [ GoVar iVar ]) (GoCall (GoVar "uint64") [ GoCall (GoVar "len") [ GoVar sVar ] ]))
                [ GoMutate okVar (GoBinOp "==" (GoIndex (GoVar sVar) (GoVar iVar)) (GoCall (GoVar "byte") [ GoInt byteCode ])) ]
                []
            ]
            [ rawGo ("var " <> cVar <> " string")
            , rawGo (cVar <> ", " <> okVar <> " = gopurs_runtime.StringCharAtCU(" <> iVar <> ", " <> sVar <> ")")
            , GoMutate okVar (GoBinOp "&&" (GoVar okVar) (GoBinOp "==" (GoVar cVar) (GoString lit)))
            ]
        ]
        <> bridgeStmts
        <> wrappedIf
    Just { emitted, nextIdx: afterIdx }

  tryMatchCharCode
    :: Array GoExpr -> Int -> Array GoExpr -> String -> String -> GoExpr -> String -> GoExpr
    -> String -> String -> String -> String
    -> Maybe { emitted :: Array GoExpr, nextIdx :: Int }
  tryMatchCharCode stmts consumerIdx bridgeStmts cuId iVar iExpr sVar sExpr cVar okVar asciiVar vVar = do
    { cond, yes, no, afterIdx, braced } <- case Array.index stmts consumerIdx, Array.index stmts (consumerIdx + 1), Array.index stmts (consumerIdx + 2) of
      Just (GoRaw { text: "{" }), Just (GoIfElse cond yes no), Just (GoRaw { text: "}" }) ->
        Just { cond, yes, no, afterIdx: consumerIdx + 3, braced: true }
      Just (GoIfElse cond yes no), _, _ ->
        Just { cond, yes, no, afterIdx: consumerIdx + 1, braced: false }
      _, _, _ -> Nothing
    if not (isJustCond vVar cond) then Nothing else pure unit
    { head: firstYes, tail: restYes } <- Array.uncons yes
    codeVar <- case firstYes of
      GoAssign cv (GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode") [ GoSelector (GoVar vUse) "V0" ])
        | vUse == vVar -> Just cv
      _ -> Nothing
    if stmtsMentionVar vVar restYes || stmtsMentionVar vVar no || stmtsMentionVar vVar (Array.drop afterIdx stmts) then
      Nothing
    else pure unit
    let
      codeTmp = "__cu_code_" <> cuId
      ifStmt = GoIfElse (GoVar okVar)
        (Array.cons (GoAssign codeVar (GoVar codeTmp)) (goStmts restYes))
        (goStmts no)
      wrappedIf = if braced then [ rawGo "{", ifStmt, rawGo "}" ] else [ ifStmt ]
      emitted =
        [ GoAssign iVar (goExpr iExpr)
        , GoAssign sVar (goExpr sExpr)
        , rawGo ("var " <> codeTmp <> " int64")
        , rawGo ("var " <> okVar <> " bool")
        , GoIfElse (GoVar asciiVar)
            [ GoIfElse
                (GoBinOp "<" (GoCall (GoVar "uint64") [ GoVar iVar ]) (GoCall (GoVar "uint64") [ GoCall (GoVar "len") [ GoVar sVar ] ]))
                [ GoMutate codeTmp (GoCall (GoVar "int64") [ GoIndex (GoVar sVar) (GoVar iVar) ])
                , GoMutate okVar (rawGo "true")
                ]
                []
            ]
            [ rawGo ("var " <> cVar <> " string")
            , rawGo (cVar <> ", " <> okVar <> " = gopurs_runtime.StringCharAtCU(" <> iVar <> ", " <> sVar <> ")")
            , GoIfElse (GoVar okVar)
                [ GoMutate codeTmp (GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode") [ GoVar cVar ]) ]
                []
            ]
        ]
        <> bridgeStmts
        <> wrappedIf
    Just { emitted, nextIdx: afterIdx }
parseHoistedCuRaw :: String -> Maybe { iVar :: String, sVar :: String, cVar :: String, okVar :: String, asciiVar :: String }
parseHoistedCuRaw rawText = do
  rest1 <- String.stripPrefix (Pattern "if uint64(") (String.trim rawText)
  idx1 <- String.indexOf (Pattern ") < uint64(len(") rest1
  let iVar = String.take idx1 rest1
  let rest2 = String.drop (idx1 + String.length ") < uint64(len(") rest1
  idx2 <- String.indexOf (Pattern ")) && ") rest2
  let sVar = String.take idx2 rest2
  let rest3 = String.drop (idx2 + String.length ")) && ") rest2
  idx3 <- String.indexOf (Pattern " { ") rest3
  let asciiVar = String.take idx3 rest3
  if String.stripPrefix (Pattern "__ascii_") asciiVar == Nothing then Nothing else pure unit
  let rest4 = String.drop (idx3 + String.length " { ") rest3
  idx4 <- String.indexOf (Pattern " = ") rest4
  let cVar = String.take idx4 rest4
  let expectedRest = cVar <> " = " <> sVar <> "[" <> iVar <> ":" <> iVar <> "+1]; "
  rest5 <- String.stripPrefix (Pattern expectedRest) rest4
  idx5 <- String.indexOf (Pattern " = true } else { ") rest5
  let okVar = String.take idx5 rest5
  let expectedTail = okVar <> " = true } else { " <> cVar <> ", " <> okVar <> " = gopurs_runtime.StringCharAtCU(" <> iVar <> ", " <> sVar <> ") }"
  if rest5 == expectedTail then Just { iVar, sVar, cVar, okVar, asciiVar } else Nothing
isJustCond :: String -> GoExpr -> Boolean
isJustCond vVar = case _ of
  GoSelector (GoVar v) "V1" -> v == vVar
  GoRaw { text } -> String.trim text == vVar <> ".V1"
  _ -> false
matchAsciiEqCond :: String -> GoExpr -> Maybe { lit :: String, byteCode :: Int }
matchAsciiEqCond vVar = case _ of
  GoBinOp "&&" l r
    | isJustCond vVar l -> matchEq r
    | isJustCond vVar r -> matchEq l
  _ -> Nothing
  where
  matchEq = case _ of
    GoBinOp "==" (GoSelector (GoVar v) "V0") (GoString lit) | v == vVar -> asciiByte lit
    GoBinOp "==" (GoString lit) (GoSelector (GoVar v) "V0") | v == vVar -> asciiByte lit
    _ -> Nothing
  asciiByte lit =
    if CodeUnits.length lit == 1 then
      case CodeUnits.charAt 0 lit of
        Just ch ->
          let code = Char.toCharCode ch
          in if code >= 0 && code < 128 then Just { lit, byteCode: code } else Nothing
        Nothing -> Nothing
    else Nothing
stmtsMentionVar :: String -> Array GoExpr -> Boolean
stmtsMentionVar vVar = Array.any (exprMentionsVar vVar)
exprMentionsVar :: String -> GoExpr -> Boolean
exprMentionsVar vVar = go
  where
  pat = Pattern vVar
  go = case _ of
    GoVar v -> v == vVar
    GoRef (LocalReference v) -> v == vVar
    GoRaw { text } -> String.contains pat text
    GoBlock inner -> Array.any go inner
    GoFor _ inner -> Array.any go inner
    GoForRange h inner -> String.contains pat h || Array.any go inner
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoAssign k e -> k == vVar || go e
    GoMutate k e -> String.contains pat k || go e
    GoReturn e -> go e
    GoCall fn args -> go fn || Array.any go args
    GoTypeApply fn _ -> go fn
    GoSelector e _ -> go e
    GoFuncBlock _ inner _ -> Array.any go inner
    GoFuncLit _ inner ret _ -> Array.any go inner || go ret
    GoConstructor _ _ _ args -> Array.any go args
    GoConstructorDict _ args -> Array.any go args
    GoConstructorAccess e _ _ _ _ -> go e
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoStructValue _ _ args -> Array.any go args
    GoRecordDict _ props -> Array.any (go <<< snd) props
    GoRecordUpdateNative _ o props -> go o || Array.any (go <<< snd) props
    GoRecordUpdateDict o props -> go o || Array.any (go <<< snd) props
    GoRecordUpdateStatic o _ u1 u2 -> go o || Array.any (go <<< snd) u1 || Array.any (go <<< snd) u2
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ e -> go e
    GoTypeAssertion e _ -> go e
    GoIndex e i -> go e || go i
    GoIIFE k b body -> k == vVar || go b || go body
    GoLetRec binds body -> Array.any (go <<< snd) binds || go body
    GoBranch bs d -> Array.any (\(Tuple c v) -> go c || go v) bs || go d
    _ -> false
substMatchedCharStmts :: String -> String -> Array GoExpr -> Maybe (Array GoExpr)
substMatchedCharStmts vVar lit stmts =
  Array.concat <$> traverse substStmt stmts
  where
  pat = Pattern vVar
  substStmt = case _ of
    GoMutate "_" (GoVar v) | v == vVar -> Just []
    GoRaw { text } | String.trim text == "_ = " <> vVar -> Just []
    other -> (\e -> [ e ]) <$> go other

  go = case _ of
    GoSelector (GoVar v) "V0" | v == vVar -> Just (GoString lit)
    GoSelector (GoVar v) "V1" | v == vVar -> Just (rawGo "true")
    GoRaw { text } | String.trim text == vVar <> ".V1" -> Just (rawGo "true")
    GoVar v | v == vVar -> Nothing
    GoRef (LocalReference v) | v == vVar -> Nothing
    GoRaw { text } | String.contains pat text -> Nothing
    GoBlock inner -> GoBlock <$> substMatchedCharStmts vVar lit inner
    GoFor lbl inner -> GoFor lbl <$> substMatchedCharStmts vVar lit inner
    GoForRange h inner ->
      if String.contains pat h then Nothing
      else GoForRange h <$> substMatchedCharStmts vVar lit inner
    GoIfElse c y n -> GoIfElse <$> go c <*> substMatchedCharStmts vVar lit y <*> substMatchedCharStmts vVar lit n
    GoAssign k e ->
      if k == vVar then Nothing else GoAssign k <$> go e
    GoMutate k e ->
      if String.contains pat k then Nothing else GoMutate k <$> go e
    GoReturn e -> GoReturn <$> go e
    GoCall fn args -> GoCall <$> go fn <*> traverse go args
    GoTypeApply fn tys -> (\f -> GoTypeApply f tys) <$> go fn
    GoSelector e f -> (\e' -> GoSelector e' f) <$> go e
    GoFuncBlock ps inner rt ->
      if Array.any (\(Tuple p _) -> p == vVar) ps then Just (GoFuncBlock ps inner rt)
      else (\inner' -> GoFuncBlock ps inner' rt) <$> substMatchedCharStmts vVar lit inner
    GoFuncLit ps inner ret rt ->
      if Array.any (\(Tuple p _) -> p == vVar) ps then Just (GoFuncLit ps inner ret rt)
      else (\inner' ret' -> GoFuncLit ps inner' ret' rt) <$> substMatchedCharStmts vVar lit inner <*> go ret
    GoConstructor tag sym tys args -> GoConstructor tag sym tys <$> traverse go args
    GoConstructorDict tag args -> GoConstructorDict tag <$> traverse go args
    GoConstructorAccess e sym tys i b -> (\e' -> GoConstructorAccess e' sym tys i b) <$> go e
    GoBoxStructPointer h e -> GoBoxStructPointer h <$> go e
    GoBoxIntArray e -> GoBoxIntArray <$> go e
    GoUnboxIntArray e -> GoUnboxIntArray <$> go e
    GoFreshFilterArray e -> GoFreshFilterArray <$> go e
    GoStructValue n tys args -> GoStructValue n tys <$> traverse go args
    GoRecordDict ty props -> GoRecordDict ty <$> traverse (\(Tuple k v) -> Tuple k <$> go v) props
    GoRecordUpdateNative ty o props -> GoRecordUpdateNative ty <$> go o <*> traverse (\(Tuple k v) -> Tuple k <$> go v) props
    GoRecordUpdateDict o props -> GoRecordUpdateDict <$> go o <*> traverse (\(Tuple k v) -> Tuple k <$> go v) props
    GoRecordUpdateStatic o sz u1 u2 ->
      GoRecordUpdateStatic <$> go o <*> pure sz <*> traverse (\(Tuple k v) -> Tuple k <$> go v) u1 <*> traverse (\(Tuple k v) -> Tuple k <$> go v) u2
    GoRecordAccess e f -> (\e' -> GoRecordAccess e' f) <$> go e
    GoStructAccess e f -> (\e' -> GoStructAccess e' f) <$> go e
    GoRecordFieldAccess e f -> (\e' -> GoRecordFieldAccess e' f) <$> go e
    GoRecordAccessStatic e sz idx -> (\e' -> GoRecordAccessStatic e' sz idx) <$> go e
    GoBinOp op l r -> GoBinOp op <$> go l <*> go r
    GoPrefixOp op e -> GoPrefixOp op <$> go e
    GoTypeAssertion e ty -> (\e' -> GoTypeAssertion e' ty) <$> go e
    GoIndex e i -> GoIndex <$> go e <*> go i
    GoIIFE k b body ->
      if k == vVar then GoIIFE k <$> go b <*> pure body
      else GoIIFE k <$> go b <*> go body
    GoLetRec binds body -> GoLetRec <$> traverse (\(Tuple k v) -> Tuple k <$> go v) binds <*> go body
    GoBranch bs d -> GoBranch <$> traverse (\(Tuple c v) -> Tuple <$> go c <*> go v) bs <*> go d
    other -> Just other

-- ============================================================================
-- Cross-Function ASCII Propagation for String-Splitting Drivers
-- ============================================================================

isAsciiStringLit :: String -> Boolean
isAsciiStringLit s = Array.all (\ch -> Char.toCharCode ch < 128) (CodeUnits.toCharArray s)

-- | Conservatively prove that a `[]string`-returning ASCII companion can only
-- | produce ASCII strings whenever its hoisted string parameters are ASCII
-- | (and any `[]string` scratch buffer parameter starts empty).
isAsciiSlicePreservingBody
  :: Array (Tuple String GoType)
  -> Array String
  -> GoType
  -> GoExpr
  -> Boolean
isAsciiSlicePreservingBody params hoistParams result body
  | result /= TypeNativeArray TypeString = false
  | otherwise =
      let
        hoistSet = Set.fromFoldable hoistParams
        sliceParams = Set.fromFoldable $ Array.mapMaybe
          (\(Tuple p ty) -> if ty == TypeNativeArray TypeString then Just p else Nothing)
          params
        paramsOk = Array.all
          (\(Tuple p ty) -> case ty of
            TypeString -> Set.member p hoistSet
            TypeNativeArray TypeString -> true
            TypeInt64 -> true
            TypeBool -> true
            TypeFloat64 -> true
            _ -> false)
          params
      in paramsOk && checkExpr sliceParams body
  where
  allowedRtFn = case _ of
    "AppendGrow" -> true
    "ArraySnoc" -> true
    "ArraySnocString" -> true
    "ArraySnocTyped" -> true
    "ConcatString" -> true
    "SpanOrBytesToString" -> true
    "AppendStr" -> true
    "SliceTakeASCII" -> true
    "SliceDropASCII" -> true
    "SliceRangeASCII" -> true
    "StringTakeCU" -> true
    "StringDropCU" -> true
    "StringSliceCU" -> true
    "StringLengthCU" -> true
    "IntAdd" -> true
    "IntSub" -> true
    "IntMul" -> true
    "IntDiv" -> true
    "IntMod" -> true
    "IntModPos64" -> true
    "IntNegate" -> true
    _ -> false

  allowedBuiltin = case _ of
    "append" -> true
    "len" -> true
    "byte" -> true
    "int" -> true
    "int64" -> true
    "int32" -> true
    "uint64" -> true
    _ -> false

  rawSafe text =
    isAsciiStringLit text
      && not (String.contains (Pattern "StringCharAtCU") text)
      && not (String.contains (Pattern "StringFromCharCode") text)
      && not (String.contains (Pattern "BytesToString") text)

  checkExpr sliceParams = go
    where
    go = case _ of
      GoString lit -> isAsciiStringLit lit
      GoRaw { text } -> rawSafe text
      GoIndex (GoVar arr) _ | Set.member arr sliceParams -> false
      GoIndex e i -> go e && go i
      GoCall (GoSelector (GoVar "gopurs_runtime") fn) args ->
        allowedRtFn fn && Array.all go args
      GoCall (GoRef (SymbolReference sym)) args
        | sym.name == "Call_Data_Array_snoc" || String.indexOf (Pattern "Call_Data_Array_snoc__") sym.name == Just 0 ->
            Array.all go args
      GoCall (GoVar fn) args ->
        allowedBuiltin fn && Array.all go args
      GoCall _ _ -> false
      GoBlock ss -> Array.all go ss
      GoFor _ ss -> Array.all go ss
      GoForRange h ss -> rawSafe h && Array.all go ss
      GoIfElse c y n -> go c && Array.all go y && Array.all go n
      GoAssign _ e -> go e
      GoMutate _ e -> go e
      GoReturn e -> go e
      GoBinOp _ l r -> go l && go r
      GoPrefixOp _ e -> go e
      GoSelector e _ -> go e
      GoStructAccess e _ -> go e
      GoStructValue _ _ args -> Array.all go args
      GoTypeAssertion e _ -> go e
      GoFuncBlock _ ss _ -> Array.all go ss
      GoFuncLit _ ss r _ -> Array.all go ss && go r
      GoIIFE _ b e -> go b && go e
      GoBranch bs d -> Array.all (\(Tuple c v) -> go c && go v) bs && go d
      _ -> true

type CallerAsciiTarget =
  { asciiSym :: GoSymbol
  , arity :: Int
  , hoistParamIndices :: Array Int
  , hoistParams :: Array String
  }

type CallerAsciiState =
  { knownStrs :: Set String
  , knownSlices :: Set String
  , knownMaybes :: Set String
  , used :: Set String
  }

-- | For a function with an immutable `string` parameter that splits/iterates
-- | it and passes derived substrings (or elements of ASCII-slice-preserving
-- | helpers) into `asciiTargets`, rewrite those calls to `___gopurs_ascii`
-- | companions under a single entry `StringIsASCIIFast(param)` check.
rewriteCallerAsciiSplit
  :: Map String CallerAsciiTarget
  -> Set String
  -> Array (Tuple String GoType)
  -> GoExpr
  -> Maybe { param :: String, fastBody :: GoExpr, used :: Set String }
rewriteCallerAsciiSplit targets asciiSliceTargets params body =
  let
    mutated = collectMutatedVars body
    immStrParams = Array.mapMaybe
      (\(Tuple p ty) -> case ty of
        TypeString | p /= "_" && not (Set.member p mutated) -> Just p
        _ -> Nothing)
      params
    allMutates = collectAllMutateRhs body
  in
    Array.findMap (tryParam allMutates) immStrParams
  where
  tryParam allMutates param =
    let
      initSt =
        { knownStrs: Set.singleton param
        , knownSlices: Set.empty
        , knownMaybes: Set.empty
        , used: Set.empty
        }
      res = rwExpr allMutates initSt body
    in
      if Set.isEmpty res.st.used then Nothing
      else Just { param, fastBody: res.expr, used: res.st.used }

  isFreshEmptySliceArg = case _ of
    GoRaw { text } ->
      let t = String.trim text
      in String.stripSuffix (Pattern "[:0]") t /= Nothing || t == "[]string{}"
    _ -> false

  isSplitRemStep remVar = case _ of
    GoRaw { text } ->
      let t = String.trim text
      in String.indexOf (Pattern (remVar <> "[")) t == Just 0
        && String.stripSuffix (Pattern ":]") t /= Nothing
    _ -> false

  isSplitElemAssign remVar = case _ of
    GoVar v -> v == remVar
    GoRaw { text } ->
      let t = String.trim text
      in String.indexOf (Pattern (remVar <> "[:")) t == Just 0
        && String.stripSuffix (Pattern "]") t /= Nothing
    _ -> false

  isAsciiZeroExpr :: GoExpr -> Boolean
  isAsciiZeroExpr = case _ of
    GoString lit -> isAsciiStringLit lit
    GoRaw { text } -> String.trim text == "\"\""
    _ -> false

  isAsciiValueExpr :: CallerAsciiState -> GoExpr -> Boolean
  isAsciiValueExpr st = case _ of
    GoString lit -> isAsciiStringLit lit
    GoRaw { text } | String.trim text == "\"\"" -> true
    GoVar v -> Set.member v st.knownStrs
    GoIndex (GoVar arr) _ -> Set.member arr st.knownSlices
    GoSelector (GoVar m) "V0" -> Set.member m st.knownMaybes
    GoStructAccess (GoVar m) "V0" -> Set.member m st.knownMaybes
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ _, sExpr ]
      | fn == "SliceTakeASCII" || fn == "SliceDropASCII" || fn == "StringTakeCU" || fn == "StringDropCU" ->
          isAsciiValueExpr st sExpr
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ _, _, sExpr ]
      | fn == "SliceRangeASCII" || fn == "StringSliceCU" ->
          isAsciiValueExpr st sExpr
    _ -> false

  allWritesAscii :: Map String (Array GoExpr) -> CallerAsciiState -> String -> Boolean
  allWritesAscii allMutates st v =
    case Map.lookup v allMutates of
      Just ws | not (Array.null ws) -> Array.all (isAsciiValueExpr st) ws
      _ -> false

  matchWarmup remSet = case _ of
    GoIfElse (GoRaw { text: condTxt }) [ GoMutate "_" (GoCall (GoSelector (GoVar "gopurs_runtime") "StringIsASCII") [ GoVar rVar ]) ] []
      | Set.member rVar remSet && String.trim condTxt == ("len(" <> rVar <> ") >= 256") -> true
    _ -> false

  matchSplitHeader st stmts = case Array.index stmts 0, Array.index stmts 1 of
    Just (GoRaw { text: declTxt }),
    Just (GoIfElse (GoRaw { text: condTxt })
      [ GoMutate e1 rhs1, GoMutate r1 rhsRem ]
      [ GoMutate e2 rhs2, GoMutate _ (GoRaw { text: "false" }) ])
      | Just elemVar <- String.stripPrefix (Pattern "var ") (String.trim declTxt) >>= String.stripSuffix (Pattern " string")
      , e1 == elemVar && e2 == elemVar
      , Set.member r1 st.knownStrs
      , String.contains (Pattern ("StringIndex(" <> r1 <> ", ")) condTxt
      , isSplitElemAssign r1 rhs1
      , isSplitElemAssign r1 rhs2
      , isSplitRemStep r1 rhsRem ->
          Just { elemVar, remVar: r1 }
    _, _ -> Nothing

  -- Ensure a split loop's elemVar/remVar are only mutated in the recognized split header.
  splitVarsClean allMutates elemVar remVar =
    let
      elemOk = case Map.lookup elemVar allMutates of
        Just ws -> Array.all (isSplitElemAssign remVar) ws
        Nothing -> false
      remOk = case Map.lookup remVar allMutates of
        Just ws -> Array.all (isSplitRemStep remVar) ws
        Nothing -> false
    in elemOk && remOk

  rwStmts allMutates st0 ss =
    foldl
      (\acc stmt ->
        if matchWarmup acc.st.knownStrs stmt then acc
        else
          let
            r = rwExpr allMutates acc.st stmt
            st1 = advanceStmt allMutates r.st r.expr
          in { st: st1, stmts: Array.snoc acc.stmts r.expr })
      { st: st0, stmts: [] }
      ss

  advanceStmt allMutates st stmt = case stmt of
    GoAssign k (GoVar src) ->
      let
        ks = if Set.member src st.knownStrs && not (Map.member k allMutates && not (allWritesSplitRem allMutates k)) then Set.insert k st.knownStrs else Set.delete k st.knownStrs
        ksl = if Set.member src st.knownSlices && not (Map.member k allMutates) then Set.insert k st.knownSlices else Set.delete k st.knownSlices
        km = if Set.member src st.knownMaybes && not (Map.member k allMutates) then Set.insert k st.knownMaybes else Set.delete k st.knownMaybes
      in st { knownStrs = ks, knownSlices = ksl, knownMaybes = km }
    GoAssign k (GoCall (GoRef (SymbolReference sym)) args) ->
      let
        isAsciiSplit =
          sym.name == "Data_String_Common_Split"
            && not (Map.member k allMutates)
            && case args of
              [ _, srcExpr ] -> isAsciiValueExpr st srcExpr
              _ -> false
        origName = fromMaybe sym.name (String.stripSuffix (Pattern "___gopurs_ascii") sym.name)
        isAsciiSliceCall =
          String.stripSuffix (Pattern "___gopurs_ascii") sym.name /= Nothing
            && Set.member origName asciiSliceTargets
            && not (Map.member k allMutates)
            && Array.all (\a -> case a of
                GoRaw { text } | String.contains (Pattern "[:") text -> isFreshEmptySliceArg a
                _ -> true) args
      in
        if isAsciiSplit || isAsciiSliceCall then
          st { knownSlices = Set.insert k st.knownSlices, knownStrs = Set.delete k st.knownStrs, knownMaybes = Set.delete k st.knownMaybes }
        else
          st { knownStrs = Set.delete k st.knownStrs, knownSlices = Set.delete k st.knownSlices, knownMaybes = Set.delete k st.knownMaybes }
    GoAssign k (GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ GoVar src ])
      | Set.member src st.knownSlices && not (Map.member k allMutates) ->
          st { knownSlices = Set.insert k st.knownSlices }
    GoAssign res (GoStructValue "Data.Maybe.Maybe" [ TypeString, TypeBool ] [ zeroExpr, GoRaw { text: "false" } ])
      | isAsciiZeroExpr zeroExpr ->
          let
            maybesOk = case Map.lookup res allMutates of
              Nothing -> true
              Just ws -> Array.all (\w -> case w of
                GoStructValue "Data.Maybe.Maybe" [ TypeString, TypeBool ] [ GoIndex (GoVar arr) _, GoRaw { text: "true" } ] ->
                  Set.member arr st.knownSlices
                _ -> false) ws
          in if maybesOk then st { knownMaybes = Set.insert res st.knownMaybes } else st
    GoAssign k _ ->
      st { knownStrs = Set.delete k st.knownStrs, knownSlices = Set.delete k st.knownSlices, knownMaybes = Set.delete k st.knownMaybes }
    GoRaw { text } ->
      case String.stripPrefix (Pattern "var ") (String.trim text) >>= String.stripSuffix (Pattern " string") of
        Just v | not (String.contains (Pattern " ") v) && allWritesAscii allMutates st v ->
          st { knownStrs = Set.insert v st.knownStrs }
        _ -> st
    _ -> st

  allWritesSplitRem allMutates remVar =
    case Map.lookup remVar allMutates of
      Just ws -> Array.all (isSplitRemStep remVar) ws
      Nothing -> true

  rwExprs allMutates st0 exprs =
    foldl
      (\acc e ->
        let r = rwExpr allMutates acc.st e
        in { st: r.st, exprs: Array.snoc acc.exprs r.expr })
      { st: st0, exprs: [] }
      exprs

  rwExpr allMutates st expr = case expr of
    GoCall (GoRef (SymbolReference sym)) args ->
      let ra = rwExprs allMutates st args
      in case Map.lookup sym.name targets of
        Just tgt | Array.length ra.exprs == tgt.arity ->
          let
            allOk = Array.all
              (\idx -> case Array.index ra.exprs idx of
                Just arg -> isAsciiValueExpr ra.st arg
                Nothing -> false)
              tgt.hoistParamIndices
          in if allOk then
              { st: ra.st { used = Set.insert sym.name ra.st.used }
              , expr: GoCall (GoRef (SymbolReference tgt.asciiSym)) ra.exprs
              }
            else
              { st: ra.st, expr: GoCall (GoRef (SymbolReference sym)) ra.exprs }
        _ -> { st: ra.st, expr: GoCall (GoRef (SymbolReference sym)) ra.exprs }
    GoForRange hdr ss ->
      let
        rangeElem = case String.split (Pattern " := range ") (String.trim hdr) of
          [ lhsPart, arrPart ] | Set.member (String.trim arrPart) st.knownSlices ->
            case String.split (Pattern ",") lhsPart of
              [ _, elemPart ] ->
                let ev = String.trim elemPart
                in if ev /= "" && ev /= "_" && not (Map.member ev allMutates) then Just ev else Nothing
              _ -> Nothing
          _ -> Nothing
        stIn0 = case rangeElem of
          Just ev -> st { knownStrs = Set.insert ev st.knownStrs }
          Nothing -> st
        stIn = case matchSplitHeader stIn0 ss of
          Just { elemVar, remVar } | splitVarsClean allMutates elemVar remVar ->
            stIn0 { knownStrs = Set.insert elemVar stIn0.knownStrs }
          _ -> stIn0
        r = rwStmts allMutates stIn ss
      in { st: st { used = Set.union st.used r.st.used }, expr: GoForRange hdr r.stmts }
    GoFor lbl ss ->
      let r = rwStmts allMutates st ss
      in { st: st { used = Set.union st.used r.st.used }, expr: GoFor lbl r.stmts }
    GoBlock ss ->
      let r = rwStmts allMutates st ss
      in { st: r.st, expr: GoBlock r.stmts }
    GoIfElse c y n ->
      let
        rc = rwExpr allMutates st c
        ry = rwStmts allMutates rc.st y
        rn = rwStmts allMutates rc.st n
      in { st: rc.st { used = Set.union ry.st.used rn.st.used }, expr: GoIfElse rc.expr ry.stmts rn.stmts }
    GoAssign k e ->
      let r = rwExpr allMutates st e
      in { st: r.st, expr: GoAssign k r.expr }
    GoMutate k e ->
      let r = rwExpr allMutates st e
      in { st: r.st, expr: GoMutate k r.expr }
    GoReturn e ->
      let r = rwExpr allMutates st e
      in { st: r.st, expr: GoReturn r.expr }
    GoCall fn args ->
      let
        rf = rwExpr allMutates st fn
        ra = rwExprs allMutates rf.st args
      in { st: ra.st, expr: GoCall rf.expr ra.exprs }
    GoTypeApply fn tys ->
      let r = rwExpr allMutates st fn
      in { st: r.st, expr: GoTypeApply r.expr tys }
    GoSelector e f ->
      let r = rwExpr allMutates st e
      in { st: r.st, expr: GoSelector r.expr f }
    GoFuncBlock ps ss rt ->
      let
        st' = foldl (\s (Tuple p _) -> s { knownStrs = Set.delete p s.knownStrs, knownSlices = Set.delete p s.knownSlices, knownMaybes = Set.delete p s.knownMaybes }) st ps
        r = rwStmts allMutates st' ss
      in { st: st { used = Set.union st.used r.st.used }, expr: GoFuncBlock ps r.stmts rt }
    GoFuncLit ps ss ret rt ->
      let
        st' = foldl (\s (Tuple p _) -> s { knownStrs = Set.delete p s.knownStrs, knownSlices = Set.delete p s.knownSlices, knownMaybes = Set.delete p s.knownMaybes }) st ps
        rb = rwStmts allMutates st' ss
        rr = rwExpr allMutates rb.st ret
      in { st: st { used = Set.union st.used rr.st.used }, expr: GoFuncLit ps rb.stmts rr.expr rt }
    GoBinOp op l r ->
      let
        rl = rwExpr allMutates st l
        rr = rwExpr allMutates rl.st r
      in { st: rr.st, expr: GoBinOp op rl.expr rr.expr }
    GoPrefixOp op e ->
      let r = rwExpr allMutates st e
      in { st: r.st, expr: GoPrefixOp op r.expr }
    GoStructValue n tys args ->
      let r = rwExprs allMutates st args
      in { st: r.st, expr: GoStructValue n tys r.exprs }
    GoConstructor t s tys args ->
      let r = rwExprs allMutates st args
      in { st: r.st, expr: GoConstructor t s tys r.exprs }
    GoBoxStructPointer h e ->
      let r = rwExpr allMutates st e
      in { st: r.st, expr: GoBoxStructPointer h r.expr }
    GoRecordDict ty ps ->
      let r = foldl (\acc (Tuple k v) -> let rv = rwExpr allMutates acc.st v in { st: rv.st, ps: Array.snoc acc.ps (Tuple k rv.expr) }) { st, ps: [] } ps
      in { st: r.st, expr: GoRecordDict ty r.ps }
    GoRecordUpdateNative ty o ps ->
      let
        ro = rwExpr allMutates st o
        rp = foldl (\acc (Tuple k v) -> let rv = rwExpr allMutates acc.st v in { st: rv.st, ps: Array.snoc acc.ps (Tuple k rv.expr) }) { st: ro.st, ps: [] } ps
      in { st: rp.st, expr: GoRecordUpdateNative ty ro.expr rp.ps }
    GoIndex e i ->
      let
        re = rwExpr allMutates st e
        ri = rwExpr allMutates re.st i
      in { st: ri.st, expr: GoIndex re.expr ri.expr }
    other -> { st, expr: other }
