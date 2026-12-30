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

const multiTypeSource = `-- @dependencies: arrays console effect foldable-traversable maybe numbers prelude strings
-- @inline Main.readLut never
-- @inline Main.sliceInts never
-- @inline Main.sliceNums never
-- @inline Main.sliceStrs never
-- @inline Main.sliceRecs never
-- @inline Main.updateInt never
-- @inline Main.updateRec never
-- @inline Main.updateStr never
-- @inline Main.nestedGrid never
module Main where

import Prelude
import Data.Array as Array
import Data.Array ((!!))
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Number as Number
import Effect (Effect)
import Effect.Console (log)

type Pair = { a :: Int, b :: Int }

lut :: Array Int
lut = [ 10, 20, 30, 40, 50, 60, 70, 80, 90, 100, 110, 120, 130, 140, 150, 160, 170, 180 ]

readLut :: Int -> Int
readLut i = fromMaybe (-1) (lut !! i)

sliceInts :: Int -> Int -> Array Int -> Array Int
sliceInts s e xs = Array.slice s e xs

sliceNums :: Int -> Int -> Array Number -> Array Number
sliceNums s e xs = Array.slice s e xs

sliceStrs :: Int -> Int -> Array String -> Array String
sliceStrs s e xs = Array.slice s e xs

sliceRecs :: Int -> Int -> Array Pair -> Array Pair
sliceRecs s e xs = Array.slice s e xs

updateInt :: Int -> Int -> Array Int -> Maybe (Array Int)
updateInt i v xs = Array.updateAt i v xs

updateRec :: Int -> Pair -> Array Pair -> Maybe (Array Pair)
updateRec i v xs = Array.updateAt i v xs

updateStr :: Int -> String -> Array String -> Maybe (Array String)
updateStr i v xs = Array.updateAt i v xs

nestedGrid :: Int -> Array Pair
nestedGrid bias = do
  y <- Array.range 0 3
  x <- Array.range 2 0
  pure { a: y + bias, b: x * 10 }

f64Tag :: Number -> String
f64Tag x
  | Number.isNaN x = "NaN"
  | x == Number.infinity = "+Inf"
  | x == (-Number.infinity) = "-Inf"
  | x == 0.0 && (1.0 / x) < 0.0 = "-0.0"
  | otherwise = show x

maybeTag :: forall a. Maybe a -> String
maybeTag Nothing = "Nothing"
maybeTag (Just _) = "Just"

main :: Effect Unit
main = do
  -- 1) O(1) CAF Array Int index
  log $ "lut=" <> show (readLut 0) <> "," <> show (readLut 17) <> "," <> show (readLut 99) <> "," <> show (readLut (-1))

  -- 2) Native slice across Int, Number (NaN/-0.0/+-Inf), String, Record + negative/OOB bounds + immutability
  let xs = [ 1, 2, 3, 4, 5 ]
  log $ "slInt=" <> show (sliceInts 1 4 xs) <> "|" <> show (sliceInts (-3) (-1) xs) <> "|" <> show (sliceInts (-100) (-50) xs) <> "|" <> show (sliceInts 4 2 xs) <> "|" <> show (sliceInts 0 99 xs) <> "|orig=" <> show xs
  let negZero = (-1.0) * 0.0
  let ns = [ Number.nan, negZero, Number.infinity, (-Number.infinity), 2.5 ]
  let nSl = sliceNums 0 4 ns
  log $ "slNum=" <> show (Array.length nSl) <> ":" <> f64Tag (fromMaybe 9.0 (nSl !! 0)) <> "," <> f64Tag (fromMaybe 9.0 (nSl !! 1)) <> "," <> f64Tag (fromMaybe 9.0 (nSl !! 2)) <> "," <> f64Tag (fromMaybe 9.0 (nSl !! 3))
  let ss = [ "aa", "bb", "cc", "dd" ]
  log $ "slStr=" <> show (sliceStrs 1 3 ss) <> "|" <> show (sliceStrs (-2) 10 ss)
  let rs = [ { a: 1, b: 10 }, { a: 2, b: 20 }, { a: 3, b: 30 } ]
  log $ "slRec=" <> show (map (\\r -> r.a + r.b) (sliceRecs 1 3 rs))

  -- 3) Native updateAt across Int, Record, String + OOB + immutability
  let uIntOk = fromMaybe [] (updateInt 2 99 xs)
  let uIntNeg = updateInt (-1) 99 xs
  let uIntOob = updateInt 5 99 xs
  log $ "updInt=" <> show uIntOk <> "|orig=" <> show xs <> "|neg=" <> maybeTag uIntNeg <> "|oob=" <> maybeTag uIntOob
  let uRecOk = fromMaybe [] (updateRec 1 { a: 7, b: 70 } rs)
  log $ "updRec=" <> show (map (\\r -> r.a + r.b) uRecOk) <> "|orig=" <> show (map (\\r -> r.a + r.b) rs)
  let uStrOk = fromMaybe [] (updateStr 0 "ZZ" ss)
  log $ "updStr=" <> show uStrOk <> "|orig=" <> show ss

  -- 4) Nested ascending + descending range Array.bind
  let g = nestedGrid 5
  log $ "grid=" <> show (Array.length g) <> ":" <> show (map (\\r -> r.a * 100 + r.b) g)
`;

function fnSnippet(code, fnName) {
  const idx = code.indexOf(`func ${fnName}(`);
  assert.ok(idx >= 0, `expected generated function ${fnName}`);
  const end = code.indexOf("\nfunc ", idx + 1);
  return code.slice(idx, end >= 0 ? end : undefined);
}

test("gopurs Phase 13.1 general passes: native slice, native updateAt, O(1) CAF index, and fused nested range bind", (t) => {
  const ws = createWorkspace();
  t.after(() => rmSync(ws, { recursive: true, force: true }));
  const env = {
    ...process.env,
    PATH: join(root, "node_modules/.bin") + delimiter + process.env.PATH,
    GOWORK: "off",
    GOPURS_GO_PACKAGES: "0",
  };

  const srcPath = join(ws, "MultiTypeSliceUpdateBind.purs");
  writeFileSync(srcPath, multiTypeSource);
  const fx = prepareFixture(root, ws, srcPath, 0, corePackages(root));
  emitTypedCorefn(root, fx.directory, env);

  const compile = spawnSync("node", [compilerBundle, "--main", "Main"], {
    cwd: fx.directory,
    env,
    encoding: "utf8",
  });
  assert.equal(compile.status, 0, `gopurs failed:\n${compile.stdout}\n${compile.stderr}`);

  const goCode = readFileSync(join(fx.directory, "output/purescript/Main.go"), "utf8");

  // 1) CAF Array Int index must NOT call UnboxIntArray (uses eager native CAF slice or O(1) ArrayAccess)
  const lutBody = fnSnippet(goCode, "Call_Main_readLut");
  assert.doesNotMatch(lutBody, /UnboxIntArray/, "readLut must not copy Array Int via UnboxIntArray");
  assert.match(
    lutBody,
    /Get_Main_lut___nat\(\)|ArrayAccess/,
    "readLut should use direct native CAF slice or O(1) ArrayAccess",
  );

  // 2) Native slice must NOT call Get_Data_Array_sliceImpl on native slices
  for (const fn of ["Call_Main_sliceInts", "Call_Main_sliceNums", "Call_Main_sliceStrs", "Call_Main_sliceRecs"]) {
    const body = fnSnippet(goCode, fn);
    assert.doesNotMatch(body, /Get_Data_Array_sliceImpl/, `${fn} must lower natively without sliceImpl`);
    assert.match(body, /sliceNat_out_/, `${fn} should emit native slice copy`);
  }

  // 3) Native updateAt must NOT call Get_Data_Array__updateAt on native slices
  for (const fn of ["Call_Main_updateInt", "Call_Main_updateRec", "Call_Main_updateStr"]) {
    const body = fnSnippet(goCode, fn);
    assert.doesNotMatch(body, /Get_Data_Array__updateAt/, `${fn} must lower natively without _updateAt FFI`);
    assert.match(body, /updNat_out_/, `${fn} should emit native updateAt copy`);
  }

  // 4) Nested range Array.bind must NOT call Data_Array_rangeImpl and must pre-allocate capacity
  const gridBody = fnSnippet(goCode, "Call_Main_nestedGrid");
  assert.doesNotMatch(
    gridBody,
    /Data_Array_rangeImpl|Get_Data_Array_rangeImpl/,
    "nestedGrid must eliminate Array.range allocations",
  );
  assert.match(gridBody, /\(int\(ab_len_\d+\)\) \* \(3\)/, "nestedGrid should pre-allocate outerLen * 3 capacity");

  const binPath = join(fx.directory, "app");
  const goBuild = spawnSync("go", ["build", "-race", "-o", binPath, "./main"], {
    cwd: join(fx.directory, "output"),
    env,
    encoding: "utf8",
  });
  assert.equal(goBuild.status, 0, `go build -race failed:\n${goBuild.stdout}\n${goBuild.stderr}`);

  const run = spawnSync(binPath, [], { env, encoding: "utf8" });
  assert.equal(run.status, 0, `run failed:\n${run.stderr}`);

  const expected = [
    "lut=10,180,-1,-1",
    "slInt=[2,3,4]|[3,4]|[]|[]|[1,2,3,4,5]|orig=[1,2,3,4,5]",
    "slNum=4:NaN,-0.0,+Inf,-Inf",
    'slStr=["bb","cc"]|["cc","dd"]',
    "slRec=[22,33]",
    "updInt=[1,2,99,4,5]|orig=[1,2,3,4,5]|neg=Nothing|oob=Nothing",
    "updRec=[11,77,33]|orig=[11,22,33]",
    'updStr=["ZZ","bb","cc","dd"]|orig=["aa","bb","cc","dd"]',
    "grid=12:[520,510,500,620,610,600,720,710,700,820,810,800]",
  ].join("\n");
  assert.equal(run.stdout.trim(), expected);
});
