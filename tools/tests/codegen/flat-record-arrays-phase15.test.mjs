import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { readFileSync, rmSync, writeFileSync } from "node:fs";
import { delimiter, join } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { corePackages, createWorkspace, prepareFixture } from "../../harness/test-workspace.mjs";
import { emitTypedCorefn } from "../../harness/test-mu.mjs";

const root = fileURLToPath(new URL("../../../", import.meta.url));
const compilerBundle = process.env.GOPURS_TEST_BUNDLE || join(root, "bin/gopurs.js");

const phase15Source =
  `-- @dependencies: arrays console effect foldable-traversable integers maybe newtype numbers prelude strings
-- @inline Main.readConstCafs never
-- @inline Main.concatChainInt never
-- @inline Main.concatChainNum never
-- @inline Main.concatChainStr never
-- @inline Main.concatChainBool never
-- @inline Main.concatChainRec never
-- @inline Main.constBindSmall never
-- @inline Main.pointwiseSmall never
-- @inline Main.mapPartialInt never
-- @inline Main.scaleShift never
-- @inline Main.updateSmall never
-- @inline Main.roundSmall never
-- @inline Main.stencilMid never
-- @inline Main.runTwoSliceStep never
module Main where

import Prelude
import Data.Array as Array
import Data.Array ((!!))
import Data.Foldable (foldl)
import Data.Int (toNumber)
import Data.Int.Bits (xor, (.&.))
import Data.Maybe (fromMaybe)
import Data.Newtype (class Newtype, unwrap)
import Data.Number as Number
import Effect (Effect)
import Effect.Console (log)

data Kind = KAlpha Int | KBeta String | KEmpty

derive instance eqKind :: Eq Kind

showKind :: Kind -> String
showKind = case _ of
  KAlpha n -> "A" <> show n
  KBeta s -> "B:" <> s
  KEmpty -> "E"

newtype Meter = Meter Int

derive instance newtypeMeter :: Newtype Meter _

-- 1..8 field records covering <=16B, 32B, and large mixed records
type SmallRec = { hi :: Int, lo :: Int }
type MidRec = { active :: Boolean, energy :: Number, tag :: Int, weight :: Number }
type BigRec8 =
  { a :: Int
  , b :: Number
  , c :: String
  , d :: Boolean
  , e :: Kind
  , f :: Meter
  , g :: Int
  , h :: Number
  }

-- Constant CAFs across Int, Number, String, Boolean, Record, and non-constant replicate CAF
constInts :: Array Int
constInts = [ 3, 7, 11, 13, 17, 19, 23, 29 ]

constNums :: Array Number
constNums = [ 0.125, -0.0, 0.25, 0.5, 1.0, 2.0, 4.0, 8.0 ]

constStrs :: Array String
constStrs = [ "zero", "one", "two", "three", "four", "five", "six", "seven" ]

constRecs :: Array SmallRec
constRecs =
  [ { hi: 1, lo: 10 }
  , { hi: 2, lo: 20 }
  , { hi: 3, lo: 30 }
  , { hi: 4, lo: 40 }
  ]

zeroSmall :: SmallRec
zeroSmall = { hi: 0, lo: 0 }

zeroMid :: MidRec
zeroMid = { active: false, energy: 0.0, tag: 0, weight: 0.0 }

emptySmallState :: Array SmallRec
emptySmallState = Array.replicate 16 zeroSmall

-- Pass 15A: constant CAF indexing with OOB fallback
readConstCafs :: Int -> String
readConstCafs i =
  let
    ci = fromMaybe (-1) (constInts !! i)
    cn = fromMaybe (-9.0) (constNums !! i)
    cs = fromMaybe "OOB" (constStrs !! i)
    cr = fromMaybe zeroSmall (constRecs !! i)
  in
    show ci <> "|" <> fmtNum cn <> "|" <> cs <> "|" <> show cr.hi <> ":" <> show cr.lo

fmtNum :: Number -> String
fmtNum x
  | Number.isNaN x = "NaN"
  | x == Number.infinity = "+Inf"
  | x == (0.0 - Number.infinity) = "-Inf"
  | x == 0.0 && (1.0 / x) < 0.0 = "-0.0"
  | otherwise = show x

-- Pass 15B: n-ary concatArray chains across Int, Number, String, Boolean, Record
concatChainInt :: Array Int -> Array Int -> Array Int
concatChainInt a b = a <> [ 99 ] <> Array.replicate 3 0 <> b <> [ 100 ]

concatChainNum :: Array Number -> Array Number
concatChainNum xs = xs <> [ -0.0, Number.nan ] <> Array.replicate 2 (-0.0) <> [ Number.infinity, 0.0 - Number.infinity ]

concatChainStr :: Array String -> Array String
concatChainStr xs = [ "head" ] <> xs <> Array.replicate 2 "mid" <> [ "tail" ]

concatChainBool :: Array Boolean -> Array Boolean
concatChainBool xs = [ true ] <> xs <> Array.replicate 2 false <> [ true ]

concatChainRec :: Array SmallRec -> Array SmallRec
concatChainRec xs = [ { hi: 9, lo: 9 } ] <> xs <> Array.replicate 2 { hi: 7, lo: 8 } <> [ zeroSmall ]

-- Pass 15B: partial worker callback for map (top-level recursive so PBO keeps a partial application)
scaleShift :: Int -> Int -> Int -> Int -> Int
scaleShift steps mul add x =
  if steps <= 0 then x + add
  else scaleShift (steps - 1) mul add (x * mul + steps)

mapPartialInt :: Int -> Array Int -> Array Int
mapPartialInt steps xs = map (scaleShift steps 2 1) xs

-- Pass 15C Shape 1: updateAt + fallback tail return (reads xs !! idx + constRecs so PBO keeps worker)
updateSmall :: Int -> SmallRec -> Array SmallRec -> Array SmallRec
updateSmall idx v xs =
  let
    cur = fromMaybe zeroSmall (xs !! idx)
    ref = fromMaybe zeroSmall (constRecs !! (idx .&. 3))
    merged = { hi: (cur.hi ` +
  "`xor`" +
  ` v.hi) + ref.hi, lo: (cur.lo ` +
  "`xor`" +
  ` v.lo) + ref.lo }
  in
    fromMaybe xs (Array.updateAt idx merged xs)

updateNum :: Int -> Number -> Array Number -> Array Number
updateNum idx v xs = fromMaybe xs (Array.updateAt idx v xs)

updateStr :: Int -> String -> Array String -> Array String
updateStr idx v xs = fromMaybe xs (Array.updateAt idx v xs)

updateBool :: Int -> Boolean -> Array Boolean -> Array Boolean
updateBool idx v xs = fromMaybe xs (Array.updateAt idx v xs)

-- Pass 15C Shape 2a: pointwise mapWithIndex over Int, Number, String, Boolean, Record, BigRec8
pointwiseSmall :: Int -> Array SmallRec -> Array SmallRec
pointwiseSmall k xs = Array.mapWithIndex (\\i r ->
  let off = fromMaybe 0 (constInts !! (i .&. 7))
  in { hi: r.hi ` +
  "`xor`" +
  ` (k + off), lo: r.lo + i + 1 }) xs

pointwiseNum :: Array Number -> Array Number
pointwiseNum xs = map (\\x -> if Number.isNaN x then x else x * 1.0) xs

pointwiseStr :: String -> Array String -> Array String
pointwiseStr tag xs = Array.mapWithIndex (\\i s -> s <> tag <> show i) xs

pointwiseBool :: Array Boolean -> Array Boolean
pointwiseBool xs = map not xs

pointwiseBig8 :: Int -> Array BigRec8 -> Array BigRec8
pointwiseBig8 k xs = Array.mapWithIndex (\\i r ->
  r { a = r.a + k + i
    , b = if Number.isNaN r.b then r.b else r.b + 0.5
    , c = r.c <> "!"
    , d = not r.d
    , f = Meter (unwrap r.f + 1)
    }) xs

-- Pass 15C Shape 2b: stencil mapWithIndex (reads neighbor in xs) for both <=64 stack and >64 heap fallback
stencilMid :: Int -> Array MidRec -> Array MidRec
stencilMid step xs =
  let n = Array.length xs
  in Array.mapWithIndex (\\i m ->
    let
      nxt = fromMaybe zeroMid (xs !! ((i + 1) ` +
  "`mod`" +
  ` (if n > 0 then n else 1)))
      w = fromMaybe 0.125 (constNums !! ((i + step) .&. 7))
    in
      { active: m.active /= nxt.active
      , energy: m.energy + nxt.weight + w
      , tag: (m.tag + nxt.tag + step) .&. 1023
      , weight: m.weight - 0.125
      }) xs

-- Pass 15C Shape 3: Let-peeled singleton arrayBind with constant range (K = 16)
constBindSmall :: Int -> Array SmallRec -> Array SmallRec
constBindSmall r xs = do
  i <- Array.range 0 15
  let cur = fromMaybe zeroSmall (xs !! i)
  let prv = fromMaybe zeroSmall (xs !! ((i + 15) ` +
  "`mod`" +
  ` 16))
  let off = fromMaybe 1 (constInts !! ((i + r) .&. 7))
  pure { hi: cur.hi + prv.lo + off, lo: cur.lo ` +
  "`xor`" +
  ` (cur.hi + r) }

-- Pass 15C Shape 4a: composed pipeline chain
roundSmall :: Int -> Array SmallRec -> Array SmallRec
roundSmall r xs =
  updateSmall (r .&. 15) { hi: r * 7, lo: r * 13 } (pointwiseSmall r (constBindSmall r xs))

-- Pass 15C Shape 4c: range-fold loop (must defensively clone caller input so caller alias stays immutable!)
foldRoundsSmall :: Int -> Array SmallRec -> Array SmallRec
foldRoundsSmall n init = foldl (\\st r -> roundSmall r st) init (Array.range 0 (n - 1))

-- Pass 15C Shape 4b + TCO loop with 2 slice fields in a closed record
runTwoSliceStep :: Int -> Array SmallRec -> Array MidRec -> { s :: Array SmallRec, m :: Array MidRec }
runTwoSliceStep r s0 m0 =
  let
    s1 = constBindSmall r s0
    s2 = fromMaybe s1 (Array.updateAt (r .&. 15) { hi: r, lo: r + 1 } s1)
    m1 = stencilMid r m0
    m2 = fromMaybe m1 (Array.updateAt (r .&. 15) { active: true, energy: 1.5, tag: r, weight: 0.25 } m1)
  in
    { s: s2, m: m2 }

runTwoSliceTco :: Int -> Array SmallRec -> Array MidRec -> { s :: Array SmallRec, m :: Array MidRec }
runTwoSliceTco rounds initS initM = go 0 initS initM
  where
  go r s m
    | r >= rounds = { s, m }
    | otherwise =
        let next = runTwoSliceStep r s m
        in go (r + 1) next.s next.m

-- Polymorphic Array a interop (BoxTypedSlice / TryUnboxTypedSlice boundary)
polyLenRev :: forall a. Array a -> Int
polyLenRev xs =
  let
    rev = Array.reverse xs
    sub = Array.slice 1 4 rev
  in
    Array.length rev * 100 + Array.length sub

sumSmall :: Array SmallRec -> Int
sumSmall xs = foldl (\\acc r -> acc * 31 + r.hi * 7 + r.lo) 0 xs

sumMid :: Array MidRec -> Int
sumMid xs = foldl (\\acc m -> acc * 17 + m.tag + (if m.active then 1 else 0)) 0 xs

-- Concurrent ParForRanges worker calling owned pipelines and reading CAFs
heavyBatchItem :: Array SmallRec -> Int
heavyBatchItem xs =
  let out = foldRoundsSmall 8 xs
  in sumSmall out

main :: Effect Unit
main = do
  -- 1) Constant CAFs (in-bounds, negative OOB, high OOB)
  log ("caf0=" <> readConstCafs 0)
  log ("caf1=" <> readConstCafs 1)
  log ("cafNeg=" <> readConstCafs (-1))
  log ("cafHi=" <> readConstCafs 99)

  -- 2) n-ary concatArray + native replicate (including n <= 0 and IEEE-754 edge cases)
  let cInt = concatChainInt [ 1, 2 ] [ 3 ]
  let cNum = concatChainNum [ 0.5 ]
  let cStr = concatChainStr [ "a", "b" ]
  let cBool = concatChainBool [ false ]
  let cRec = concatChainRec [ { hi: 1, lo: 2 } ]
  let repNeg = Array.replicate (-3) 42
  let repZero = Array.replicate 0 { hi: 1, lo: 1 }
  log ("cInt=" <> show (Array.length cInt) <> ":" <> show (foldl (+) 0 cInt))
  log ("cNum=" <> foldl (\\a x -> a <> "," <> fmtNum x) "" cNum)
  log ("cStr=" <> foldl (\\a x -> a <> "|" <> x) "" cStr)
  log ("cBool=" <> show (Array.length cBool) <> ":" <> show (foldl (\\a b -> a * 2 + (if b then 1 else 0)) 0 cBool))
  log ("cRec=" <> show (Array.length cRec) <> ":" <> show (sumSmall cRec))
  log ("repEdge=" <> show (Array.length repNeg) <> ":" <> show (Array.length repZero))

  -- 3) Partial worker map
  let pMapped = mapPartialInt 3 [ 1, 2, 3, 4 ]
  log ("partial=" <> show (foldl (\\a x -> a * 10 + x) 0 pMapped))

  -- 4) Aliasing immutability across ALL owned pipelines (range-fold, TCO, stencil, updateAt, constBind)
  let origSmall = map (\\i -> { hi: i + 1, lo: i * 2 + 3 }) (Array.range 0 15)
  let origSmallBefore = sumSmall origSmall
  let origMid = map (\\i -> { active: (i .&. 1) == 0, energy: toNumber i * 0.25, tag: i * 3, weight: 0.5 }) (Array.range 0 15)
  let origMidBefore = sumMid origMid

  let folded1 = foldRoundsSmall 12 origSmall
  let folded2 = foldRoundsSmall 12 origSmall
  let tcoRes = runTwoSliceTco 10 origSmall origMid
  let updRes = updateSmall 3 { hi: 777, lo: 888 } origSmall
  let updOobNeg = updateSmall (-1) { hi: 1, lo: 1 } origSmall
  let updOobHi = updateSmall 99 { hi: 1, lo: 1 } origSmall
  let updEmpty = updateSmall 0 { hi: 1, lo: 1 } []
  let updOne = updateSmall 0 { hi: 5, lo: 6 } [ { hi: 1, lo: 2 } ]
  log ("aliasSmallOk=" <> show (sumSmall origSmall == origSmallBefore && sumSmall folded1 == sumSmall folded2))
  log ("aliasMidOk=" <> show (sumMid origMid == origMidBefore))
  log ("tcoOut=" <> show (sumSmall tcoRes.s) <> ":" <> show (sumMid tcoRes.m))
  log ("updEdge=" <> show (sumSmall updRes /= origSmallBefore) <> ":" <> show (sumSmall updOobNeg == origSmallBefore) <> ":" <> show (sumSmall updOobHi == origSmallBefore) <> ":" <> show (Array.length updEmpty) <> ":" <> show (sumSmall updOne))

  -- 5) Size mismatch on constBindSmall (len = 0, 1, 5, 30 != K=16) and stencilMid (len = 0, 1, 100 > 64)
  let cb0 = constBindSmall 1 []
  let cb5 = constBindSmall 1 (Array.take 5 origSmall)
  let cb30 = constBindSmall 1 (origSmall <> origSmall)
  let bigMid100 = map (\\i -> { active: (i .&. 1) == 0, energy: 0.5, tag: i, weight: 0.25 }) (Array.range 0 99)
  let st0 = stencilMid 2 []
  let st1 = stencilMid 2 [ zeroMid ]
  let st100 = stencilMid 2 bigMid100
  log ("sizeMismatch=" <> show (Array.length cb0) <> ":" <> show (Array.length cb5) <> ":" <> show (Array.length cb30) <> ":" <> show (Array.length st0) <> ":" <> show (Array.length st1) <> ":" <> show (Array.length st100))

  -- 6) Multi-type pointwise + updateAt on Number (-0.0, NaN, +-Inf), String, Boolean, BigRec8 (ADT + newtype)
  let numsIn = [ Number.nan, -0.0, 0.0, Number.infinity, 0.0 - Number.infinity ]
  let numsOut = updateNum 2 1.25 (pointwiseNum numsIn)
  let strsIn = [ "x", "", "utf8-cafe" ]
  let strsOut = updateStr 1 "ok" (pointwiseStr "-" strsIn)
  let boolsIn = [ true, false, true ]
  let boolsOut = updateBool 1 false (pointwiseBool boolsIn)
  let big8In =
        [ { a: 1, b: -0.0, c: "hi", d: true, e: KAlpha 7, f: Meter 10, g: 2, h: Number.nan }
        , { a: 2, b: 1.5, c: "yo", d: false, e: KBeta "z", f: Meter 20, g: 3, h: Number.infinity }
        ]
  let big8Out = pointwiseBig8 5 big8In
  let b0 = fromMaybe (fromMaybe { a: 0, b: 0.0, c: "", d: false, e: KEmpty, f: Meter 0, g: 0, h: 0.0 } (big8Out !! 0)) (big8Out !! 0)
  log ("numEdge=" <> foldl (\\a x -> a <> "," <> fmtNum x) "" numsOut <> "|orig2=" <> fmtNum (fromMaybe 9.0 (numsIn !! 2)))
  log ("strEdge=" <> foldl (\\a s -> a <> "|" <> s) "" strsOut <> "|orig1=" <> fromMaybe "bad" (strsIn !! 1))
  log ("boolEdge=" <> show (foldl (\\a b -> a * 2 + (if b then 1 else 0)) 0 boolsOut) <> "|orig0=" <> show (fromMaybe false (boolsIn !! 0)))
  log ("big8=" <> show b0.a <> ":" <> fmtNum b0.b <> ":" <> b0.c <> ":" <> show b0.d <> ":" <> showKind b0.e <> ":" <> show (unwrap b0.f) <> ":" <> fmtNum b0.h)

  -- 7) Polymorphic Array a interop
  log ("poly=" <> show (polyLenRev origSmall) <> ":" <> show (polyLenRev origMid) <> ":" <> show (polyLenRev big8In) <> ":" <> show (polyLenRev emptySmallState))

  -- 8) Concurrent ParForRanges batch calling owned pipelines + reading constant CAFs (-race)
  let batch = map (\\m -> map (\\i -> { hi: m + i, lo: m * 3 + i }) (Array.range 0 15)) (Array.range 0 511)
  let batchRes = map heavyBatchItem batch
  log ("batchPar=" <> show (Array.length batchRes) <> ":" <> show (foldl xor 0 batchRes))
`;

function fnSnippet(code, fnName) {
  const idx = code.indexOf(`func ${fnName}(`);
  assert.ok(idx >= 0, `expected generated function ${fnName}`);
  const end = code.indexOf("\nfunc ", idx + 1);
  return code.slice(idx, end >= 0 ? end : undefined);
}

test("Phase 15 gopurs: constant CAFs, native concat/replicate, inline map/bind, owned slice pipelines, aliasing & -race", (t) => {
  const ws = createWorkspace();
  t.after(() => rmSync(ws, { recursive: true, force: true }));
  const baseEnv = {
    ...process.env,
    PATH: join(root, "node_modules/.bin") + delimiter + process.env.PATH,
    GOWORK: "off",
  };

  // 1) Monolithic mode: inspect generated Go code AND run under -race (par vs seq parity)
  const srcPath = join(ws, "Phase15FlatRecordArrays.purs");
  writeFileSync(srcPath, phase15Source);
  const fx = prepareFixture(root, ws, srcPath, 0, corePackages(root));
  emitTypedCorefn(root, fx.directory, baseEnv);

  const monoEnv = { ...baseEnv, GOPURS_GO_PACKAGES: "0" };
  const compileMono = spawnSync("node", [compilerBundle, "--main", "Main"], {
    cwd: fx.directory,
    env: monoEnv,
    encoding: "utf8",
  });
  assert.equal(compileMono.status, 0, `gopurs mono failed:\n${compileMono.stdout}\n${compileMono.stderr}`);

  const goCode = readFileSync(join(fx.directory, "output/purescript/Main.go"), "utf8");

  // 15A: Pure constant array CAFs must be eager vars (zero sync.Once) and emit ___nat companions
  for (const caf of ["Main_constInts", "Main_constNums", "Main_constStrs", "Main_constRecs"]) {
    assert.doesNotMatch(goCode, new RegExp(`once_${caf}\\b`), `${caf} must not use sync.Once`);
    assert.match(goCode, new RegExp(`func Get_${caf}___nat\\(\\)`), `${caf} should emit native companion`);
  }
  const cafBody = fnSnippet(goCode, "Call_Main_readConstCafs");
  assert.doesNotMatch(
    cafBody,
    /ArrayAccess|BorrowFloatArray|BorrowStringArray|TryUnboxTypedSlice|UnboxRec_/,
    "readConstCafs should index native CAF slices directly without runtime unboxing",
  );

  // 15B: n-ary concatArray stays native, Let-peeled arrayBind avoids 1-elem slice, inline map avoids closure var, partialWorker avoids r.Apply
  for (const fn of [
    "Call_Main_concatChainInt",
    "Call_Main_concatChainNum",
    "Call_Main_concatChainStr",
    "Call_Main_concatChainBool",
    "Call_Main_concatChainRec",
  ]) {
    const body = fnSnippet(goCode, fn);
    assert.doesNotMatch(body, /ConcatArrayPair/, `${fn} must stay native without ConcatArrayPair`);
    assert.match(body, /concatNat_out_/, `${fn} should use single native concat output slice`);
  }
  assert.doesNotMatch(
    fnSnippet(goCode, "Call_Main_constBindSmall"),
    /inner_val_ab_/,
    "constBindSmall must peel Let bindings around singleton pure without 1-element slice alloc",
  );
  assert.doesNotMatch(
    fnSnippet(goCode, "Call_Main_pointwiseSmall"),
    /arrayIntrinsic_arg_\d+ := func\(/,
    "pointwiseSmall must inline direct mapWithIndex lambda without closure var",
  );
  const partialBody = fnSnippet(goCode, "Call_Main_mapPartialInt");
  assert.match(partialBody, /Call_Main_scaleShift\(/, "mapPartialInt should call scaleShift directly");
  assert.doesNotMatch(partialBody, /gopurs_runtime\.Apply\(/, "mapPartialInt must not use boxed Apply");

  // 15C: Owned slice companions emitted and wired into range-fold & TCO loops
  for (const ownFn of [
    "Call_Main_updateSmall__own",
    "Call_Main_pointwiseSmall__own",
    "Call_Main_constBindSmall__own",
    "Call_Main_roundSmall__own",
    "Call_Main_stencilMid__own",
    "Call_Main_runTwoSliceStep__own",
  ]) {
    assert.match(goCode, new RegExp(`func ${ownFn}\\(`), `expected owned companion ${ownFn}`);
  }
  assert.match(
    fnSnippet(goCode, "Call_Main_foldRoundsSmall"),
    /Call_Main_roundSmall__own\(/,
    "foldRoundsSmall should invoke roundSmall__own after defensive clone",
  );
  assert.match(
    fnSnippet(goCode, "Call_Main_runTwoSliceTco"),
    /Call_Main_runTwoSliceStep__own\(/,
    "runTwoSliceTco should invoke runTwoSliceStep__own after defensive clone",
  );

  // Build and run monolithic binary with -race (both parallel and GOPURS_NO_AUTO_PAR=1)
  const binMono = join(fx.directory, "app_mono_race");
  const goBuildMono = spawnSync("go", ["build", "-race", "-o", binMono, "./main"], {
    cwd: join(fx.directory, "output"),
    env: monoEnv,
    encoding: "utf8",
  });
  assert.equal(goBuildMono.status, 0, `go build -race (mono) failed:\n${goBuildMono.stdout}\n${goBuildMono.stderr}`);

  const runPar = spawnSync(binMono, [], { env: monoEnv, encoding: "utf8" });
  assert.equal(runPar.status, 0, `mono -race par run failed:\n${runPar.stderr}`);
  const runSeq = spawnSync(binMono, [], { env: { ...monoEnv, GOPURS_NO_AUTO_PAR: "1" }, encoding: "utf8" });
  assert.equal(runSeq.status, 0, `mono -race seq run failed:\n${runSeq.stderr}`);

  assert.equal(runPar.stdout, runSeq.stdout, "parallel and sequential outputs must match bit-for-bit");
  assert.match(runPar.stdout, /caf0=3\|0\.125\|zero\|1:10/);
  assert.match(runPar.stdout, /caf1=7\|-0\.0\|one\|2:20/);
  assert.match(runPar.stdout, /cafNeg=-1\|-9\.0\|OOB\|0:0/);
  assert.match(runPar.stdout, /cafHi=-1\|-9\.0\|OOB\|0:0/);
  assert.match(runPar.stdout, /cInt=8:205/);
  assert.match(runPar.stdout, /cNum=,0\.5,-0\.0,NaN,-0\.0,-0\.0,\+Inf,-Inf/);
  assert.match(runPar.stdout, /cStr=\|head\|a\|b\|mid\|mid\|tail/);
  assert.match(runPar.stdout, /cBool=5:17/);
  assert.match(runPar.stdout, /repEdge=0:0/);
  assert.match(runPar.stdout, /partial=29870/);
  assert.match(runPar.stdout, /aliasSmallOk=true/);
  assert.match(runPar.stdout, /aliasMidOk=true/);
  assert.match(runPar.stdout, /updEdge=true:true:true:0:49/);
  assert.match(runPar.stdout, /sizeMismatch=16:16:16:0:1:100/);
  assert.match(runPar.stdout, /numEdge=,NaN,-0\.0,1\.25,\+Inf,-Inf\|orig2=0\.0/);
  assert.match(runPar.stdout, /strEdge=\|x-0\|ok\|utf8-cafe-2\|orig1=\n/);
  assert.match(runPar.stdout, /boolEdge=0\|orig0=true/);
  assert.match(runPar.stdout, /big8=6:0\.5:hi!:false:A7:11:NaN/);
  assert.match(runPar.stdout, /poly=1603:1603:201:1603/);
  assert.match(runPar.stdout, /batchPar=512:-?\d+/);

  // 2) Split Go packages mode (GOPURS_GO_PACKAGES=1) under -race must produce identical output
  const splitEnv = { ...baseEnv, GOPURS_GO_PACKAGES: "1" };
  const compileSplit = spawnSync("node", [compilerBundle, "--main", "Main", "--force"], {
    cwd: fx.directory,
    env: splitEnv,
    encoding: "utf8",
  });
  assert.equal(compileSplit.status, 0, `gopurs split failed:\n${compileSplit.stdout}\n${compileSplit.stderr}`);

  const binSplit = join(fx.directory, "app_split_race");
  const goBuildSplit = spawnSync("go", ["build", "-race", "-o", binSplit, "./main"], {
    cwd: join(fx.directory, "output"),
    env: splitEnv,
    encoding: "utf8",
  });
  assert.equal(
    goBuildSplit.status,
    0,
    `go build -race (split) failed:\n${goBuildSplit.stdout}\n${goBuildSplit.stderr}`,
  );

  const runSplit = spawnSync(binSplit, [], { env: splitEnv, encoding: "utf8" });
  assert.equal(runSplit.status, 0, `split -race run failed:\n${runSplit.stderr}`);
  assert.equal(runSplit.stdout, runPar.stdout, "split-package -race output must match monolithic output bit-for-bit");
});
