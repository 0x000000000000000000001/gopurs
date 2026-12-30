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

const phase14Source = `-- @dependencies: arrays console effect foldable-traversable maybe newtype numbers prelude strings
-- @inline Main.mulSmall never
-- @inline Main.idxLitInt never
-- @inline Main.idxLitRec never
-- @inline Main.mapPairsIdx never
-- @inline Main.mapRichIdx never
module Main where

import Prelude
import Data.Array as Array
import Data.Array ((!!))
import Data.Foldable (foldl)
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (class Newtype, unwrap)
import Data.Number as Number
import Effect (Effect)
import Effect.Console (log)

data Tag = TagA Int | TagB

derive instance eqTag :: Eq Tag

newtype Score = Score Int

derive instance newtypeScore :: Newtype Score _

type Pair = { hi :: Int, lo :: Int }
type Rich = { adt :: Tag, flag :: Boolean, label :: String, score :: Number, step :: Int }

-- 1) Guarded IntMul helper (small + large overflow boundaries, no inline IIFE)
mulSmall :: Int -> Int -> Int
mulSmall x y = x * 5 + 3 * y

mulOverflow :: Int -> Int -> Int
mulOverflow x y = x * 100000 + y * (-200000)

-- 2) Stack [N]T literal array indexing across Int, Number (IEEE-754), String, Boolean, Record, ADT, newtype
idxLitInt :: Int -> Int -> Int
idxLitInt k i = fromMaybe (-99) ([ k + 1, k + 2, k + 3, k + 4 ] !! i)

idxLitNum :: Number -> Int -> Number
idxLitNum x i = fromMaybe 42.0 ([ x, Number.nan, (-1.0) * 0.0, Number.infinity, (-Number.infinity) ] !! i)

idxLitStr :: String -> Int -> String
idxLitStr s i = fromMaybe "OOB" ([ s, "mid", "end" ] !! i)

idxLitBool :: Boolean -> Int -> Boolean
idxLitBool b i = fromMaybe false ([ b, not b, true ] !! i)

idxLitRec :: Int -> Int -> Pair
idxLitRec k i = fromMaybe { hi: -1, lo: -1 } ([ { hi: k, lo: k + 1 }, { hi: k + 2, lo: k + 3 } ] !! i)

idxLitAdt :: Int -> Int -> Tag
idxLitAdt k i = fromMaybe TagB ([ TagA k, TagB, TagA (k + 9) ] !! i)

idxLitNewtype :: Int -> Int -> Int
idxLitNewtype k i = unwrap (fromMaybe (Score (-1)) ([ Score k, Score (k + 7) ] !! i))

idxLitEmpty :: Int -> Int
idxLitEmpty i = fromMaybe (-7) (([] :: Array Int) !! i)

idxLitOne :: Int -> Int -> Int
idxLitOne v i = fromMaybe (-8) ([ v ] !! i)

-- 3) preserveErasedNativeArray: Array Record pipelines must stay typed slices without BoxTypedSlice
mapPairsIdx :: Array Pair -> Array Pair
mapPairsIdx xs = Array.mapWithIndex (\\i p -> { hi: p.hi + i, lo: p.lo * 3 + 1 }) xs

mapRichIdx :: Int -> Array Rich -> Array Rich
mapRichIdx d xs = Array.mapWithIndex (\\i r -> r { step = r.step + d + i, score = r.score + 0.5 }) xs

-- 4) Guarded ParForRanges on small vs large arrays
heavyMap :: Array Int -> Array Int
heavyMap xs = map (\\x ->
  let a = x * 3 + 7
      b = a * 5 + x
      c = b * 7 + a
      d = c * 11 + b
      e = d * 13 + c
  in e + d + c + b + a
) xs

f64Tag :: Number -> String
f64Tag x
  | Number.isNaN x = "NaN"
  | x == Number.infinity = "+Inf"
  | x == (-Number.infinity) = "-Inf"
  | x == 0.0 && (1.0 / x) < 0.0 = "-0.0"
  | otherwise = show x

tagStr :: Tag -> String
tagStr (TagA n) = "A" <> show n
tagStr TagB = "B"

main :: Effect Unit
main = do
  -- 1) Guarded IntMul
  log $ "mul=" <> show (mulSmall 7 (-4)) <> "," <> show (mulOverflow 50000 30000) <> "," <> show (mulOverflow 2147483647 (-2147483648))

  -- 2) Stack literal array indexing (in-bounds, negative, OOB, empty, 1-elem, IEEE-754)
  log $ "litInt=" <> show (idxLitInt 10 0) <> "," <> show (idxLitInt 10 3) <> "," <> show (idxLitInt 10 (-1)) <> "," <> show (idxLitInt 10 4)
  log $ "litNum=" <> f64Tag (idxLitNum 1.5 0) <> "," <> f64Tag (idxLitNum 1.5 1) <> "," <> f64Tag (idxLitNum 1.5 2) <> "," <> f64Tag (idxLitNum 1.5 3) <> "," <> f64Tag (idxLitNum 1.5 4) <> "," <> f64Tag (idxLitNum 1.5 9)
  log $ "litStr=" <> idxLitStr "hi" 0 <> "," <> idxLitStr "hi" 2 <> "," <> idxLitStr "hi" (-1) <> "," <> idxLitStr "hi" 5
  log $ "litBool=" <> show (idxLitBool false 0) <> "," <> show (idxLitBool false 1) <> "," <> show (idxLitBool false 2) <> "," <> show (idxLitBool false 9)
  let r0 = idxLitRec 5 0
  let r1 = idxLitRec 5 1
  let rOob = idxLitRec 5 2
  log $ "litRec=" <> show r0.hi <> ":" <> show r0.lo <> "," <> show r1.hi <> ":" <> show r1.lo <> "," <> show rOob.hi <> ":" <> show rOob.lo
  log $ "litAdt=" <> tagStr (idxLitAdt 3 0) <> "," <> tagStr (idxLitAdt 3 1) <> "," <> tagStr (idxLitAdt 3 2) <> "," <> tagStr (idxLitAdt 3 9)
  log $ "litNt=" <> show (idxLitNewtype 4 0) <> "," <> show (idxLitNewtype 4 1) <> "," <> show (idxLitNewtype 4 (-1))
  log $ "litEdge=" <> show (idxLitEmpty 0) <> "," <> show (idxLitOne 55 0) <> "," <> show (idxLitOne 55 1)

  -- 3) preserveErasedNativeArray + immutability on shared Array Record
  let ps = [ { hi: 10, lo: 2 }, { hi: 20, lo: 4 }, { hi: 30, lo: 6 } ]
  let ps2 = mapPairsIdx ps
  log $ "pairs=" <> show (map (\\p -> p.hi * 100 + p.lo) ps2) <> "|orig=" <> show (map (\\p -> p.hi * 100 + p.lo) ps)
  let rs = [ { adt: TagA 1, flag: true, label: "a", score: 1.25, step: 10 }, { adt: TagB, flag: false, label: "b", score: (-1.0) * 0.0, step: 20 } ]
  let rs2 = mapRichIdx 5 rs
  let r2a = fromMaybe { adt: TagB, flag: false, label: "", score: 0.0, step: 0 } (rs2 !! 0)
  let r2b = fromMaybe { adt: TagB, flag: false, label: "", score: 0.0, step: 0 } (rs2 !! 1)
  let rOrig = fromMaybe { adt: TagB, flag: false, label: "", score: 0.0, step: 0 } (rs !! 1)
  log $ "rich=" <> tagStr r2a.adt <> ":" <> r2a.label <> ":" <> show r2a.step <> ":" <> show r2a.score <> "|" <> tagStr r2b.adt <> ":" <> show r2b.step <> ":" <> show r2b.score <> "|orig=" <> show rOrig.step <> ":" <> f64Tag rOrig.score

  -- 4) Guarded ParForRanges small vs large under -race
  let sm = heavyMap (Array.range 0 7)
  let lg = heavyMap (Array.range 0 4095)
  log $ "par=" <> show (foldl (+) 0 sm) <> "," <> show (foldl (+) 0 lg)
`;

function fnSnippet(code, fnName) {
  const idx = code.indexOf(`func ${fnName}(`);
  assert.ok(idx >= 0, `expected generated function ${fnName}`);
  const end = code.indexOf("\nfunc ", idx + 1);
  return code.slice(idx, end >= 0 ? end : undefined);
}

test("gopurs Phase 14.2 general passes: IntMulGuarded helpers, stack [N]T lit indexing, preserveErasedNativeArray, guarded ParForRanges (-race)", (t) => {
  const ws = createWorkspace();
  t.after(() => rmSync(ws, { recursive: true, force: true }));
  const env = {
    ...process.env,
    PATH: join(root, "node_modules/.bin") + delimiter + process.env.PATH,
    GOWORK: "off",
    GOPURS_GO_PACKAGES: "0",
  };

  const srcPath = join(ws, "Phase14MultiType.purs");
  writeFileSync(srcPath, phase14Source);
  const fx = prepareFixture(root, ws, srcPath, 0, corePackages(root));
  emitTypedCorefn(root, fx.directory, env);

  const compile = spawnSync("node", [compilerBundle, "--main", "Main"], {
    cwd: fx.directory,
    env,
    encoding: "utf8",
  });
  assert.equal(compile.status, 0, `gopurs failed:\n${compile.stdout}\n${compile.stderr}`);

  const goCode = readFileSync(join(fx.directory, "output/purescript/Main.go"), "utf8");

  // 1) Guarded IntMul emits IntMulGuardedLeft/Right without inline func() int IIFE
  const mulSmallBody = fnSnippet(goCode, "Call_Main_mulSmall");
  assert.match(mulSmallBody, /IntMulGuardedLeft|IntMulGuardedRight/, "mulSmall should use IntMulGuarded helper");
  assert.doesNotMatch(mulSmallBody, /func\(\) int \{/, "mulSmall must not emit inline func() int IIFE");

  // 2) Stack [N]T literal array indexing emits fixed-size Go array without heap slice alloc
  const litIntBody = fnSnippet(goCode, "Call_Main_idxLitInt");
  assert.match(litIntBody, /\[4\]int64\{/, "idxLitInt should promote literal array to stack [4]int64");
  const litRecBody = fnSnippet(goCode, "Call_Main_idxLitRec");
  assert.match(litRecBody, /\[2\]/, "idxLitRec should promote literal record array to stack [2]T");

  // 3) preserveErasedNativeArray: mapWithIndex over Array Record must NOT spuriously BoxTypedSlice
  const mapPairsBody = fnSnippet(goCode, "Call_Main_mapPairsIdx");
  assert.doesNotMatch(
    mapPairsBody,
    /BoxTypedSlice/,
    "mapPairsIdx must preserve typed record slice without BoxTypedSlice",
  );
  const mapRichBody = fnSnippet(goCode, "Call_Main_mapRichIdx");
  assert.doesNotMatch(
    mapRichBody,
    /BoxTypedSlice/,
    "mapRichIdx must preserve typed record slice without BoxTypedSlice",
  );

  // 4) Build and execute with -race detector
  const binPath = join(fx.directory, "app");
  const goBuild = spawnSync("go", ["build", "-race", "-o", binPath, "./main"], {
    cwd: join(fx.directory, "output"),
    env,
    encoding: "utf8",
  });
  assert.equal(goBuild.status, 0, `go build -race failed:\n${goBuild.stdout}\n${goBuild.stderr}`);

  const run = spawnSync(binPath, [], { env, encoding: "utf8" });
  assert.equal(run.status, 0, `run failed:\n${run.stderr}`);

  // Compute exact expected 32-bit Int sums for mulOverflow and heavyMap in JS using Math.imul and |0
  const i32 = (n) => n | 0;
  const mulOvf1 = i32(Math.imul(50000, 100000) + Math.imul(30000, -200000));
  const mulOvf2 = i32(Math.imul(2147483647, 100000) + Math.imul(-2147483648, -200000));
  const heavy = (x) => {
    const a = i32(Math.imul(x, 3) + 7);
    const b = i32(Math.imul(a, 5) + x);
    const c = i32(Math.imul(b, 7) + a);
    const d = i32(Math.imul(c, 11) + b);
    const e = i32(Math.imul(d, 13) + c);
    return i32(i32(i32(i32(e + d) + c) + b) + a);
  };
  let smSum = 0;
  for (let i = 0; i <= 7; i++) smSum = i32(smSum + heavy(i));
  let lgSum = 0;
  for (let i = 0; i <= 4095; i++) lgSum = i32(lgSum + heavy(i));

  const expected = [
    `mul=23,${mulOvf1},${mulOvf2}`,
    "litInt=11,14,-99,-99",
    "litNum=1.5,NaN,-0.0,+Inf,-Inf,42.0",
    "litStr=hi,end,OOB,OOB",
    "litBool=false,true,true,false",
    "litRec=5:6,7:8,-1:-1",
    "litAdt=A3,B,A12,B",
    "litNt=4,11,-1",
    "litEdge=-7,55,-8",
    "pairs=[1007,2113,3219]|orig=[1002,2004,3006]",
    "rich=A1:a:15:1.75|B:26:0.5|orig=20:-0.0",
    `par=${smSum},${lgSum}`,
  ].join("\n");
  assert.equal(run.stdout.trim(), expected);
});
