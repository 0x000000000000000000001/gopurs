#!/usr/bin/env node
// Randomized seeded incremental cache invalidation fuzzer for gopurs.
//
// Generates multi-module PureScript projects (diamond dependencies, re-exports,
// typeclasses, orphan instances, polymorphic specialization chains, native Go
// FFI, records, ADTs, newtypes, and dynamic modules) and applies deterministic
// sequences of edits while asserting strict bit-for-bit SHA-256 output identity
// and identical runtime stdout between incremental and fresh clean builds.
import { createHash } from "node:crypto";
import { spawnSync } from "node:child_process";
import {
  cpSync,
  existsSync,
  lstatSync,
  mkdirSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  readlinkSync,
  rmSync,
  statSync,
  unlinkSync,
  utimesSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { basename, dirname, join, relative, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";

const ROOT = fileURLToPath(new URL("../../", import.meta.url));
const IDENTITY_CHECKER = join(ROOT, "tools/checks/check-output-identity.mjs");
const CORE_LIBS = ["gopurs-prelude", "gopurs-effect", "gopurs-console"];

const IGNORED_PREFIXES = [".gopurs-cache/", ".mu-cache/"];
const IGNORED_EXACT = new Set([".gopurs-ownership.json", "go.sum"]);

function usage() {
  console.error(`Usage: node tools/tests/cache-fuzz.mjs [options]

Randomized deterministic incremental cache invalidation fuzzer for gopurs.
After every edit step, asserts strict bit-for-bit SHA-256 identity and
identical runtime stdout between the incremental build and a fresh clean build.

Options:
  --seed <n>            Starting PRNG seed (default: 1)
  --seeds <n>           Number of consecutive seeds to run (default: 1)
  --steps <n>           Edit steps per seed (default: 40)
  --compiler <path>     Compiler binary or launcher (auto-detected if omitted)
  --lib-root <dir>      Directory containing gopurs-{prelude,effect,console}
  --host <native|js>    Compiler host mode (default: native)
  --jobs <n>            Worker parallelism for prepare/pbo/emit (default: 2)
  --profile-mode <mode> Initial mode: mixed | release | dev | mono (default: mixed)
  --entry-name <Mod>    Primary entry module name (default: Main)
  --no-overlay          Keep GOPURS_GO_PACKAGE_OVERLAY=0 so every step requires 0-diff SHA-256
  --no-minimize         Skip automatic delta-minimization on failure
  --no-clean-exec       Skip executing clean output (still executes incremental)
  --keep-workspace      Retain temporary workspace even on success
  --report <file>       Write JSON campaign report to <file>
  --quiet               Print only summary and failures
  -h, --help            Show this help`);
}

function createRng(seed) {
  let state = seed >>> 0;
  const nextUint32 = () => {
    state = (state + 0x6d2b79f5) >>> 0;
    let t = state;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return (t ^ (t >>> 14)) >>> 0;
  };
  return {
    int(maxExclusive) {
      return maxExclusive <= 1 ? 0 : nextUint32() % maxExclusive;
    },
    bool(prob = 0.5) {
      return nextUint32() / 0x100000000 < prob;
    },
    pick(list) {
      return list[this.int(list.length)];
    },
    pickDifferent(list, current) {
      const options = list.filter((item) => item !== current);
      return options.length > 0 ? this.pick(options) : current;
    },
  };
}

function resolveLibraryRoot(explicit) {
  const candidates = [explicit, process.env.GOPURS_LIBRARY_ROOT, dirname(ROOT), resolve(ROOT, "../../gopurs")].filter(
    Boolean,
  );
  for (const candidate of candidates) {
    const dir = resolve(candidate);
    if (CORE_LIBS.every((lib) => existsSync(join(dir, lib, "src")))) {
      return dir;
    }
  }
  throw new Error(
    `Could not locate core gopurs libraries (${CORE_LIBS.join(", ")}). Pass --lib-root <dir> or set GOPURS_LIBRARY_ROOT.`,
  );
}

function resolveCompiler(explicit, host) {
  if (explicit) return resolve(explicit);
  if (process.env.GOPURS_TEST_COMPILER) return resolve(process.env.GOPURS_TEST_COMPILER);
  const localNative = join(ROOT, "bin/gopurs-native");
  const localJs = join(ROOT, "bin/gopurs.js");
  if (host === "js" && existsSync(localJs)) return join(ROOT, "bin/gopurs");
  if (host !== "js" && existsSync(localNative)) return join(ROOT, "bin/gopurs");
  const siblingBase = resolve(ROOT, "../../gopurs/gopurs/bin");
  if (host === "js" && existsSync(join(siblingBase, "gopurs.js"))) {
    return join(siblingBase, "gopurs");
  }
  if (existsSync(join(siblingBase, "gopurs-native"))) {
    return join(siblingBase, "gopurs-native");
  }
  if (existsSync(localJs)) return join(ROOT, "bin/gopurs");
  throw new Error("Could not find gopurs compiler binary. Pass --compiler <path> or build gopurs first.");
}

// ============================================================================
// Parametric Multi-Module PureScript Project Model
// ============================================================================

function cloneState(state) {
  return JSON.parse(JSON.stringify(state));
}

function initialProjectState(seed, profileMode = "mixed", entryName = "Main", allowOverlay = true) {
  const startDev = profileMode === "dev";
  const startPackages = profileMode === "mono" ? false : true;
  return {
    rev: 0,
    entryName,
    comments: {
      Types: `initial seed ${seed}`,
      Classes: "metric class definitions",
      Orphan: "orphan instance module",
      Poly: "polymorphic core",
      Relay: "polymorphic relay",
      Foreign: "native go ffi bridge",
      Left: "diamond left arm",
      Right: "diamond right arm",
      Facade: "re-export hub",
      Main: "primary entry point",
      AltMain: "alternate entry point",
    },
    // Private and exported function arithmetic constants
    typesPrivateBias: 3,
    typesExportedMul: 2,
    typesInlineDirective: "none", // none | always | never
    leftPrivateAdd: 5,
    leftExportedBias: 1,
    leftInlineDirective: "none", // none | always | never
    rightPrivateAdd: 7,
    rightExportedBias: 2,
    facadeOffset: 11,
    // Exported type signatures that change arity / parameter types
    leftSig: "int1", // int1 | int2 | num1 | packet1
    rightSig: "int1", // int1 | int2 | str1 | shape1
    // ADT layout variants (constructors added/renamed/reordered/field-changed)
    shapeVariant: 0, // 0..3
    // Record layout variants (2, 4, 5, 6, 7 fields crossing compact-record threshold, field renames & retypes)
    packetVariant: 0, // 0..4
    // Newtype underlying type variants (Int | Number | String | Record)
    tagVariant: 0, // 0..3
    // Typeclass method + instance mutations
    classHasBonus: false,
    intInstanceBias: 1,
    tagInstanceScale: 2,
    orphanInstanceBias: 4,
    // Polymorphic demand set (alters specialization of Poly & Relay without changing their TAST!)
    polyDemands: ["int", "bool"], // subset of ["int", "bool", "str", "num", "shape", "packet"]
    // Foreign FFI variants (body constant, typed vs boxed Go return ABI, co-located vs --ffi dir)
    ffiMul: 3,
    ffiAdd: 1,
    ffiLabelPrefix: "fx:",
    ffiBoxedReturn: false, // false -> int64, true -> any
    ffiLocation: "src", // src | ffiDir
    // Re-export style in Facade
    facadeWildcardReexport: true,
    // Dynamic modules (added, edited, renamed, removed)
    nextDynId: 1,
    dynModules: [{ id: 1, name: "DynA", bias: 13, comment: "initial dyn", hasFfi: false, ffiAdd: 2 }],
    // Compiler flags and cache mode toggles
    flags: {
      profile: startDev ? "dev" : "release", // release | dev
      goPackages: startPackages, // true | false
      goPackageOverlay: startPackages && allowOverlay, // true | false
      mainEntry: entryName, // entryName | "AltMain" | null (no --main)
      rewriteLimit: 10000, // 10000 | 250
      force: false,
    },
    // Metadata for same-mtime edit test on the most recently edited file
    preserveMtimeFiles: [],
  };
}

function shapeSpec(variant) {
  switch (variant) {
    case 0:
      return {
        decl: "data Shape = Circle Int | Box Int Int",
        mkA: "(Circle (n + 1))",
        mkB: "(Box n (n + 2))",
        scoreCase: ["  Circle r -> r * 2", "  Box w h -> w + h"],
        orphanCase: ["  Circle r -> r + BIAS", "  Box w h -> w * 2 + h + BIAS"],
      };
    case 1:
      return {
        decl: "data Shape = Circle Int String | Box Int Int | Empty",
        mkA: '(Circle (n + 1) "arc")',
        mkB: "(Box n (n + 3))",
        scoreCase: [
          '  Circle r tag -> if tag == "arc" then r * 3 + 1 else r',
          "  Box w h -> w + h + 2",
          "  Empty -> 0",
        ],
        orphanCase: [
          '  Circle r tag -> r + BIAS + (if tag == "arc" then 3 else 0)',
          "  Box w h -> w + h + BIAS",
          "  Empty -> BIAS",
        ],
      };
    case 2:
      return {
        decl: "data Shape = Disc Int Number | Rect Int Int Boolean | Dot",
        mkA: "(Disc (n + 2) 1.5)",
        mkB: "(Rect n (n + 4) true)",
        scoreCase: [
          "  Disc r w -> r + truncNum (w * 4.0)",
          "  Rect a b ok -> if ok then a + b + 5 else a - b",
          "  Dot -> 9",
        ],
        orphanCase: [
          "  Disc r w -> r + truncNum (w * 2.0) + BIAS",
          "  Rect a b ok -> (if ok then a * 2 + b else b) + BIAS",
          "  Dot -> BIAS + 1",
        ],
      };
    default:
      return {
        decl: "data Shape = Ring Int | Slab Int Int Int | Labelled String Int | ZeroShape",
        mkA: "(Ring (n + 3))",
        mkB: '(Labelled "ok" (n + 5))',
        scoreCase: [
          "  Ring r -> r * 4",
          "  Slab a b c -> a + b + c",
          '  Labelled s k -> if s == "ok" then k + 7 else k',
          "  ZeroShape -> 1",
        ],
        orphanCase: [
          "  Ring r -> r + BIAS",
          "  Slab a b c -> a + b + c + BIAS",
          '  Labelled s k -> k + (if s == "ok" then 2 else 1) + BIAS',
          "  ZeroShape -> BIAS",
        ],
      };
  }
}

function packetSpec(variant) {
  switch (variant) {
    case 0:
      // 2 fields (compact Record2)
      return {
        decl: "type Packet = { left :: Int, right :: Int }",
        mk: "{ left: n + 1, right: n * 2 + 3 }",
        score: "p.left + p.right",
        projLeft: "p.left",
      };
    case 1:
      // 4 fields (compact Record4, mixed types)
      return {
        decl: "type Packet = { active :: Boolean, left :: Int, right :: Int, scale :: Number }",
        mk: "{ active: true, left: n + 2, right: n + 5, scale: 1.25 }",
        score: "(if p.active then p.left + p.right else p.left) + truncNum (p.scale * 4.0)",
        projLeft: "p.left",
      };
    case 2:
      // 5 fields (compact Record5 boundary)
      return {
        decl: "type Packet = { alpha :: Int, beta :: Boolean, label :: String, left :: Int, right :: Int }",
        mk: '{ alpha: n, beta: false, label: "p5", left: n + 3, right: n + 4 }',
        score: 'p.alpha + p.left + p.right + (if p.beta then 10 else 1) + (if p.label == "p5" then 2 else 0)',
        projLeft: "p.left",
      };
    case 3:
      // 6 fields (crosses >5 compact threshold into RecordShape!)
      return {
        decl: "type Packet = { alpha :: Int, beta :: Boolean, gamma :: Number, label :: String, left :: Int, right :: Int }",
        mk: '{ alpha: n + 1, beta: true, gamma: 2.5, label: "p6", left: n + 2, right: n + 6 }',
        score:
          'p.alpha + p.left + p.right + (if p.beta then 3 else 0) + truncNum (p.gamma * 2.0) + (if p.label == "p6" then 4 else 0)',
        projLeft: "p.left",
      };
    default:
      // 7 fields with renamed fields (no alpha/beta, nested record!)
      return {
        decl: "type Packet = { delta :: Int, extra :: { hi :: Int, lo :: Int }, flag :: Boolean, left :: Int, note :: String, ratio :: Number, right :: Int }",
        mk: '{ delta: n + 2, extra: { hi: n + 9, lo: 1 }, flag: true, left: n + 4, note: "p7", ratio: 0.5, right: n + 8 }',
        score:
          'p.delta + p.extra.hi + p.extra.lo + p.left + p.right + (if p.flag then 5 else 0) + truncNum (p.ratio * 4.0) + (if p.note == "p7" then 6 else 0)',
        projLeft: "p.left + p.extra.lo",
      };
  }
}

function tagSpec(variant) {
  switch (variant) {
    case 0:
      return {
        decl: "newtype Tag = Tag Int",
        mk: "Tag (n + 1)",
        un: "case t of\n  Tag x -> x",
      };
    case 1:
      return {
        decl: "newtype Tag = Tag Number",
        mk: "Tag (intToNum n + 0.5)",
        un: "case t of\n  Tag x -> truncNum (x * 2.0)",
      };
    case 2:
      return {
        decl: "newtype Tag = Tag String",
        mk: 'Tag (if n > 5 then "hi" else "lo")',
        un: 'case t of\n  Tag s -> if s == "hi" then 17 else 9',
      };
    default:
      return {
        decl: "newtype Tag = Tag { code :: Int, flag :: Boolean }",
        mk: "Tag { code: n + 3, flag: n > 0 }",
        un: "case t of\n  Tag r -> if r.flag then r.code * 2 else r.code",
      };
  }
}

function inlineComment(directive, name) {
  if (directive === "always") return `-- @inline export ${name} always\n`;
  if (directive === "never") return `-- @inline export ${name} never\n`;
  return "";
}

function renderProject(state) {
  const shape = shapeSpec(state.shapeVariant);
  const packet = packetSpec(state.packetVariant);
  const tag = tagSpec(state.tagVariant);

  const srcFiles = {};
  const ffiDirFiles = {};

  // 1. Fuzz.Foreign (with Go & JS companions)
  srcFiles["Fuzz/Foreign.purs"] = [
    `-- ${state.comments.Foreign}`,
    "module Fuzz.Foreign",
    "  ( mixNative",
    "  , labelNative",
    "  , truncNum",
    "  , intToNum",
    "  ) where",
    "",
    "foreign import mixNative :: Int -> Int -> Int",
    "foreign import labelNative :: String -> String",
    "foreign import truncNum :: Number -> Int",
    "foreign import intToNum :: Int -> Number",
    "",
  ].join("\n");

  const mixGoSig = state.ffiBoxedReturn
    ? `func MixNative(a int64, b int64) any {\n\treturn int64(a*${state.ffiMul} + b + ${state.ffiAdd})\n}`
    : `func MixNative(a int64, b int64) int64 {\n\treturn a*${state.ffiMul} + b + ${state.ffiAdd}\n}`;
  const foreignGo = [
    `// ${state.comments.Foreign}`,
    mixGoSig,
    `func LabelNative(s string) string {`,
    `\treturn ${JSON.stringify(state.ffiLabelPrefix)} + s`,
    `}`,
    `func TruncNum(x float64) int64 {`,
    `\treturn int64(x)`,
    `}`,
    `func IntToNum(x int64) float64 {`,
    `\treturn float64(x)`,
    `}`,
    "",
  ].join("\n");

  const foreignJs = [
    `export const mixNative = (a) => (b) => (a * ${state.ffiMul} + b + ${state.ffiAdd}) | 0;`,
    `export const labelNative = (s) => ${JSON.stringify(state.ffiLabelPrefix)} + s;`,
    `export const truncNum = (x) => x | 0;`,
    `export const intToNum = (x) => x;`,
    "",
  ].join("\n");

  if (state.ffiLocation === "ffiDir") {
    ffiDirFiles["Fuzz.Foreign.go"] = foreignGo;
  } else {
    srcFiles["Fuzz/Foreign.go"] = foreignGo;
  }
  srcFiles["Fuzz/Foreign.js"] = foreignJs;

  // 2. Fuzz.Types
  srcFiles["Fuzz/Types.purs"] = [
    `-- ${state.comments.Types}`,
    "module Fuzz.Types",
    "  ( Shape(..)",
    "  , Packet",
    "  , Tag(..)",
    "  , mkShapeA",
    "  , mkShapeB",
    "  , shapeScore",
    "  , mkPacket",
    "  , scorePacket",
    "  , packetLeft",
    "  , mkTag",
    "  , unTag",
    "  ) where",
    "",
    "import Prelude",
    "import Fuzz.Foreign (intToNum, truncNum)",
    "",
    shape.decl,
    "",
    packet.decl,
    "",
    tag.decl,
    "",
    "privateBias :: Int -> Int",
    `privateBias n = n + ${state.typesPrivateBias}`,
    "",
    "mkShapeA :: Int -> Shape",
    `mkShapeA n = ${shape.mkA}`,
    "",
    "mkShapeB :: Int -> Shape",
    `mkShapeB n = ${shape.mkB}`,
    "",
    "shapeScore :: Shape -> Int",
    "shapeScore s = case s of",
    ...shape.scoreCase,
    "",
    "mkPacket :: Int -> Packet",
    `mkPacket n = ${packet.mk}`,
    "",
    `${inlineComment(state.typesInlineDirective, "scorePacket")}scorePacket :: Packet -> Int`,
    `scorePacket p = (${packet.score}) * ${state.typesExportedMul} + privateBias 0`,
    "",
    "packetLeft :: Packet -> Int",
    `packetLeft p = ${packet.projLeft}`,
    "",
    "mkTag :: Int -> Tag",
    `mkTag n = ${tag.mk}`,
    "",
    "unTag :: Tag -> Int",
    `unTag t = ${tag.un}`,
    "",
  ].join("\n");

  // 3. Fuzz.Classes
  const classMethods = state.classHasBonus ? ["  metric :: a -> Int", "  bonus :: a -> Int"] : ["  metric :: a -> Int"];
  const intInstMethods = state.classHasBonus
    ? [`  metric n = n + ${state.intInstanceBias}`, `  bonus n = n * 2 + ${state.intInstanceBias}`]
    : [`  metric n = n + ${state.intInstanceBias}`];
  const tagInstMethods = state.classHasBonus
    ? [`  metric t = unTag t * ${state.tagInstanceScale}`, `  bonus t = unTag t + ${state.tagInstanceScale}`]
    : [`  metric t = unTag t * ${state.tagInstanceScale}`];

  srcFiles["Fuzz/Classes.purs"] = [
    `-- ${state.comments.Classes}`,
    "module Fuzz.Classes",
    "  ( class Metric",
    "  , metric",
    ...(state.classHasBonus ? ["  , bonus"] : []),
    "  , totalMetric",
    "  ) where",
    "",
    "import Prelude",
    "import Fuzz.Types (Tag, unTag)",
    "",
    "class Metric a where",
    ...classMethods,
    "",
    "instance metricInt :: Metric Int where",
    ...intInstMethods,
    "",
    "instance metricTag :: Metric Tag where",
    ...tagInstMethods,
    "",
    "totalMetric :: forall a. Metric a => a -> Int",
    state.classHasBonus ? "totalMetric x = metric x + bonus x" : "totalMetric x = metric x",
    "",
  ].join("\n");

  // 4. Fuzz.Orphan (orphan instance for Metric Shape)
  const orphanMetricLines = shape.orphanCase.map(
    (line) => "  " + line.replaceAll("BIAS", String(state.orphanInstanceBias)),
  );
  srcFiles["Fuzz/Orphan.purs"] = [
    `-- ${state.comments.Orphan}`,
    "module Fuzz.Orphan where",
    "",
    "import Prelude",
    "import Fuzz.Types (Shape(..))",
    "import Fuzz.Foreign (truncNum)",
    "import Fuzz.Classes (class Metric)",
    "",
    "instance metricShape :: Metric Shape where",
    "  metric s = case s of",
    ...orphanMetricLines,
    ...(state.classHasBonus ? [`  bonus _ = ${state.orphanInstanceBias + 3}`] : []),
    "",
  ].join("\n");

  // 5. Fuzz.Poly (NEVER edited by poly_demand_edit; TAST stays identical while specializations change!)
  srcFiles["Fuzz/Poly.purs"] = [
    `-- ${state.comments.Poly}`,
    "module Fuzz.Poly",
    "  ( polyId",
    "  , polyPairFirst",
    "  , polyMetric",
    "  ) where",
    "",
    "import Prelude",
    "import Fuzz.Classes (class Metric, totalMetric)",
    "",
    "polyId :: forall a. a -> a",
    "polyId x = x",
    "",
    "polyPairFirst :: forall a b. a -> b -> a",
    "polyPairFirst a _ = a",
    "",
    "polyMetric :: forall a. Metric a => a -> Int",
    "polyMetric x = totalMetric x + 1",
    "",
  ].join("\n");

  // 6. Fuzz.Relay (transitive specialization relay)
  srcFiles["Fuzz/Relay.purs"] = [
    `-- ${state.comments.Relay}`,
    "module Fuzz.Relay",
    "  ( relayId",
    "  , relayPairFirst",
    "  , relayMetric",
    "  ) where",
    "",
    "import Fuzz.Classes (class Metric)",
    "import Fuzz.Poly (polyId, polyMetric, polyPairFirst)",
    "",
    "relayId :: forall a. a -> a",
    "relayId x = polyId x",
    "",
    "relayPairFirst :: forall a b. a -> b -> a",
    "relayPairFirst a b = polyPairFirst a b",
    "",
    "relayMetric :: forall a. Metric a => a -> Int",
    "relayMetric x = polyMetric x",
    "",
  ].join("\n");

  // 7. Fuzz.Left (diamond left arm with mutable exported type signature!)
  let leftSigDecl, leftDef, leftCallFromFacade;
  switch (state.leftSig) {
    case "int2":
      leftSigDecl = "leftEval :: Int -> Int -> Int";
      leftDef = `leftEval n m = mixNative (privateLeft n) m + scorePacket (mkPacket n) + ${state.leftExportedBias}`;
      leftCallFromFacade = "leftEval n (n + 1)";
      break;
    case "num1":
      leftSigDecl = "leftEval :: Number -> Int";
      leftDef = `leftEval x = let k = truncNum (x * 4.0) in mixNative (privateLeft k) (unTag (mkTag k)) + ${state.leftExportedBias}`;
      leftCallFromFacade = "leftEval (intToNum n + 0.25)";
      break;
    case "packet1":
      leftSigDecl = "leftEval :: Packet -> Int";
      leftDef = `leftEval p = mixNative (privateLeft (packetLeft p)) (scorePacket p) + ${state.leftExportedBias}`;
      leftCallFromFacade = "leftEval (mkPacket n)";
      break;
    default:
      leftSigDecl = "leftEval :: Int -> Int";
      leftDef = `leftEval n = mixNative (privateLeft n) (shapeScore (mkShapeA n)) + ${state.leftExportedBias}`;
      leftCallFromFacade = "leftEval n";
      break;
  }

  srcFiles["Fuzz/Left.purs"] = [
    `-- ${state.comments.Left}`,
    "module Fuzz.Left",
    "  ( leftEval",
    "  , leftTagScore",
    "  ) where",
    "",
    "import Prelude",
    "import Fuzz.Types (Packet, mkPacket, mkShapeA, mkTag, packetLeft, scorePacket, shapeScore, unTag)",
    "import Fuzz.Classes (totalMetric)",
    "import Fuzz.Foreign (mixNative, truncNum)",
    "import Fuzz.Relay (relayId)",
    "",
    "privateLeft :: Int -> Int",
    `privateLeft x = relayId (x + ${state.leftPrivateAdd})`,
    "",
    `${inlineComment(state.leftInlineDirective, "leftEval")}${leftSigDecl}`,
    leftDef,
    "",
    "leftTagScore :: Int -> Int",
    "leftTagScore n = totalMetric (mkTag n) + packetLeft (mkPacket n)",
    "",
  ].join("\n");

  // 8. Fuzz.Right (diamond right arm with mutable exported type signature!)
  let rightSigDecl, rightDef, rightCallFromFacade;
  switch (state.rightSig) {
    case "int2":
      rightSigDecl = "rightEval :: Int -> Int -> Int";
      rightDef = `rightEval a b = privateRight a + shapeScore (mkShapeB b) + ${state.rightExportedBias}`;
      rightCallFromFacade = "rightEval n (n + 2)";
      break;
    case "str1":
      rightSigDecl = "rightEval :: String -> Int";
      rightDef = `rightEval s = if labelNative s == labelNative "go" then privateRight 4 + ${state.rightExportedBias} else privateRight 1`;
      rightCallFromFacade = 'rightEval "go"';
      break;
    case "shape1":
      rightSigDecl = "rightEval :: Shape -> Int";
      rightDef = `rightEval sh = privateRight (shapeScore sh) + totalMetric sh + ${state.rightExportedBias}`;
      rightCallFromFacade = "rightEval (mkShapeB n)";
      break;
    default:
      rightSigDecl = "rightEval :: Int -> Int";
      rightDef = `rightEval n = privateRight n + scorePacket (mkPacket n) + totalMetric (mkShapeA n) + ${state.rightExportedBias}`;
      rightCallFromFacade = "rightEval n";
      break;
  }

  srcFiles["Fuzz/Right.purs"] = [
    `-- ${state.comments.Right}`,
    "module Fuzz.Right",
    "  ( rightEval",
    "  , rightLabel",
    "  ) where",
    "",
    "import Prelude",
    "import Fuzz.Types (Shape, mkPacket, mkShapeA, mkShapeB, scorePacket, shapeScore)",
    "import Fuzz.Classes (totalMetric)",
    "import Fuzz.Orphan",
    "import Fuzz.Foreign (labelNative)",
    "import Fuzz.Relay (relayMetric)",
    "",
    "privateRight :: Int -> Int",
    `privateRight x = relayMetric (x + ${state.rightPrivateAdd})`,
    "",
    rightSigDecl,
    rightDef,
    "",
    "rightLabel :: String -> String",
    "rightLabel s = labelNative s",
    "",
  ].join("\n");

  // 9. Fuzz.Facade (re-export hub, toggling wildcard vs aliased selective re-exports)
  const facadeBody = state.facadeWildcardReexport
    ? [
        `-- ${state.comments.Facade}`,
        "module Fuzz.Facade",
        "  ( module Fuzz.Types",
        "  , module Fuzz.Left",
        "  , module Fuzz.Right",
        "  , facadeSummary",
        "  ) where",
        "",
        "import Prelude",
        "import Fuzz.Types (Shape(..), Packet, Tag(..), mkPacket, mkShapeA, mkShapeB, mkTag, scorePacket, unTag)",
        "import Fuzz.Foreign (intToNum)",
        "import Fuzz.Left (leftEval, leftTagScore)",
        "import Fuzz.Right (rightEval, rightLabel)",
        "",
        "facadeSummary :: Int -> Int",
        `facadeSummary n = (${leftCallFromFacade}) + (${rightCallFromFacade}) + leftTagScore n + ${state.facadeOffset}`,
        "",
      ]
    : [
        `-- ${state.comments.Facade}`,
        "module Fuzz.Facade",
        "  ( module ReTypes",
        "  , module ReLeft",
        "  , module ReRight",
        "  , facadeSummary",
        "  ) where",
        "",
        "import Prelude",
        "import Fuzz.Types (Shape(..), Packet, Tag(..), mkPacket, mkShapeA, mkShapeB, mkTag, scorePacket, unTag) as ReTypes",
        "import Fuzz.Foreign (intToNum)",
        "import Fuzz.Left (leftEval, leftTagScore) as ReLeft",
        "import Fuzz.Right (rightEval, rightLabel) as ReRight",
        "",
        "facadeSummary :: Int -> Int",
        `facadeSummary n = (${leftCallFromFacade.replace("leftEval", "ReLeft.leftEval").replace("mkPacket", "ReTypes.mkPacket")}) + (${rightCallFromFacade.replace("rightEval", "ReRight.rightEval").replace("mkShapeB", "ReTypes.mkShapeB")}) + ReLeft.leftTagScore n + ${state.facadeOffset}`,
        "",
      ];

  srcFiles["Fuzz/Facade.purs"] = facadeBody.join("\n");

  // 10. Dynamic modules Fuzz.<DynName>
  for (const dyn of state.dynModules) {
    const ffiImport = dyn.hasFfi ? [`foreign import dynNative :: Int -> Int`, ""] : [];
    const dynBody = dyn.hasFfi
      ? `dynValue n = dynNative (n + ${dyn.bias}) + scorePacket (mkPacket n)`
      : `dynValue n = (n + ${dyn.bias}) * 2 + scorePacket (mkPacket n)`;
    srcFiles[`Fuzz/${dyn.name}.purs`] = [
      `-- ${dyn.comment}`,
      `module Fuzz.${dyn.name} (dynValue) where`,
      "",
      "import Prelude",
      "import Fuzz.Types (mkPacket, scorePacket)",
      "",
      ...ffiImport,
      "dynValue :: Int -> Int",
      dynBody,
      "",
    ].join("\n");

    if (dyn.hasFfi) {
      const goFile = `func DynNative(x int64) int64 {\n\treturn x + ${dyn.ffiAdd}\n}\n`;
      const jsFile = `export const dynNative = (x) => (x + ${dyn.ffiAdd}) | 0;\n`;
      srcFiles[`Fuzz/${dyn.name}.go`] = goFile;
      srcFiles[`Fuzz/${dyn.name}.js`] = jsFile;
    }
  }

  // 11. AltMain (alternate entry module for --main pruning tests)
  srcFiles["AltMain.purs"] = [
    `-- ${state.comments.AltMain}`,
    "module AltMain (main) where",
    "",
    "import Prelude",
    "import Effect (Effect)",
    "import Effect.Console (log, logShow)",
    "import Fuzz.Types (mkPacket, mkShapeA, mkTag, scorePacket, shapeScore, unTag)",
    "import Fuzz.Foreign (labelNative, mixNative)",
    "",
    "main :: Effect Unit",
    "main = do",
    '  log (labelNative "alt")',
    "  logShow (mixNative (scorePacket (mkPacket 4)) (shapeScore (mkShapeA 4)))",
    "  logShow (unTag (mkTag 4))",
    "",
  ].join("\n");

  // 12. Main (exercises every module + polymorphic specialization demands)
  const polyExprs = [];
  if (state.polyDemands.includes("int")) {
    polyExprs.push("relayId 10");
  }
  if (state.polyDemands.includes("bool")) {
    polyExprs.push("(if relayId true then 20 else 0)");
  }
  if (state.polyDemands.includes("str")) {
    polyExprs.push('(if relayId "poly" == "poly" then 30 else 0)');
  }
  if (state.polyDemands.includes("num")) {
    polyExprs.push("truncNum (relayId 2.5 * 4.0)");
  }
  if (state.polyDemands.includes("shape")) {
    polyExprs.push("relayMetric (relayId (mkShapeB 3))");
  }
  if (state.polyDemands.includes("packet")) {
    polyExprs.push("scorePacket (relayPairFirst (mkPacket 3) true)");
  }
  const polySum = polyExprs.length > 0 ? polyExprs.join(" + ") : "0";

  const dynImports = state.dynModules.map((d) => `import Fuzz.${d.name} as ${d.name}`);
  const dynSum =
    state.dynModules.length > 0 ? state.dynModules.map((d, idx) => `${d.name}.dynValue ${idx + 2}`).join(" + ") : "0";

  const entryName = state.entryName ?? "Main";
  srcFiles[`${entryName}.purs`] = [
    `-- ${state.comments.Main}`,
    `module ${entryName} (main) where`,
    "",
    "import Prelude",
    "import Effect (Effect)",
    "import Effect.Console (log, logShow)",
    "import Fuzz.Facade (facadeSummary, mkPacket, mkShapeA, mkShapeB, mkTag, rightLabel, scorePacket, unTag)",
    "import Fuzz.Orphan",
    "import Fuzz.Foreign (truncNum)",
    "import Fuzz.Relay (relayId, relayMetric, relayPairFirst)",
    ...dynImports,
    "",
    "main :: Effect Unit",
    "main = do",
    '  log (rightLabel "main")',
    "  logShow (facadeSummary 5)",
    "  logShow (relayMetric (mkShapeA 5) + relayMetric (mkTag 5))",
    `  logShow (${polySum})`,
    `  logShow (${dynSum})`,
    "  logShow (unTag (mkTag 7))",
    "",
  ].join("\n");

  return { srcFiles, ffiDirFiles };
}

// ============================================================================
// Randomized Edit Operators
// ============================================================================

const ALL_POLY_DEMANDS = ["int", "bool", "str", "num", "shape", "packet"];

const EDIT_OPERATORS = [
  "noop_rebuild",
  "comment_only",
  "comment_only_same_mtime",
  "private_body",
  "exported_body",
  "exported_body_same_mtime",
  "inline_directive",
  "signature_change",
  "adt_edit",
  "record_edit",
  "newtype_edit",
  "typeclass_method_edit",
  "typeclass_instance_edit",
  "orphan_instance_edit",
  "poly_demand_edit",
  "ffi_body_edit",
  "ffi_abi_edit",
  "ffi_relocate",
  "reexport_mode_edit",
  "module_add",
  "module_rename",
  "module_remove",
  "profile_toggle",
  "packages_toggle",
  "overlay_toggle",
  "main_entry_toggle",
  "rewrite_limit_toggle",
  "force_toggle",
  "revert_checkpoint",
];

function applyEdit(state, rng, checkpoints, profileMode = "mixed", allowOverlay = true) {
  state.rev += 1;
  state.preserveMtimeFiles = [];
  state.flags.force = false;

  // Weighted selection so structural, semantic, module-graph, and flag edits all occur densely.
  const candidates = [
    "noop_rebuild",
    "comment_only",
    "comment_only_same_mtime",
    "private_body",
    "private_body",
    "exported_body",
    "exported_body",
    "exported_body_same_mtime",
    "inline_directive",
    "signature_change",
    "signature_change",
    "adt_edit",
    "adt_edit",
    "record_edit",
    "record_edit",
    "newtype_edit",
    "typeclass_method_edit",
    "typeclass_instance_edit",
    "orphan_instance_edit",
    "poly_demand_edit",
    "poly_demand_edit",
    "ffi_body_edit",
    "ffi_abi_edit",
    "ffi_relocate",
    "reexport_mode_edit",
    ...(state.dynModules.length < 3 ? ["module_add"] : []),
    ...(state.dynModules.length > 0 ? ["module_rename"] : []),
    ...(state.dynModules.length > 1 ? ["module_remove"] : []),
    ...(profileMode === "mixed"
      ? [
          "profile_toggle",
          "profile_toggle",
          "packages_toggle",
          ...(allowOverlay ? ["overlay_toggle"] : []),
          "main_entry_toggle",
          "rewrite_limit_toggle",
          "force_toggle",
        ]
      : []),
    ...(checkpoints.length >= 2 ? ["revert_checkpoint"] : []),
  ];

  const op = rng.pick(candidates);
  let detail = "";

  switch (op) {
    case "noop_rebuild": {
      detail = "identical-inputs";
      break;
    }
    case "comment_only":
    case "comment_only_same_mtime": {
      const target = rng.pick(Object.keys(state.comments));
      state.comments[target] = `comment rev=${state.rev} r=${rng.int(10000)}`;
      const entryName = state.entryName ?? "Main";
      const file =
        target === "Main" ? `${entryName}.purs` : target === "AltMain" ? "AltMain.purs" : `Fuzz/${target}.purs`;
      if (op === "comment_only_same_mtime") state.preserveMtimeFiles.push(file);
      detail = target;
      break;
    }
    case "private_body": {
      const target = rng.pick(["Types", "Left", "Right"]);
      if (target === "Types") state.typesPrivateBias = 1 + rng.int(20);
      else if (target === "Left") state.leftPrivateAdd = 1 + rng.int(20);
      else state.rightPrivateAdd = 1 + rng.int(20);
      detail = target;
      break;
    }
    case "exported_body":
    case "exported_body_same_mtime": {
      const targets = ["Types", "Left", "Right", "Facade", ...state.dynModules.map((d) => `Dyn:${d.name}`)];
      const target = rng.pick(targets);
      if (target === "Types") {
        state.typesExportedMul = 1 + rng.int(5);
        if (op === "exported_body_same_mtime") state.preserveMtimeFiles.push("Fuzz/Types.purs");
      } else if (target === "Left") {
        state.leftExportedBias = 1 + rng.int(25);
        if (op === "exported_body_same_mtime") state.preserveMtimeFiles.push("Fuzz/Left.purs");
      } else if (target === "Right") {
        state.rightExportedBias = 1 + rng.int(25);
        if (op === "exported_body_same_mtime") state.preserveMtimeFiles.push("Fuzz/Right.purs");
      } else if (target === "Facade") {
        state.facadeOffset = 1 + rng.int(30);
        if (op === "exported_body_same_mtime") state.preserveMtimeFiles.push("Fuzz/Facade.purs");
      } else {
        const name = target.slice(4);
        const dyn = state.dynModules.find((d) => d.name === name);
        dyn.bias = 1 + rng.int(40);
        if (op === "exported_body_same_mtime") state.preserveMtimeFiles.push(`Fuzz/${dyn.name}.purs`);
      }
      detail = target;
      break;
    }
    case "inline_directive": {
      const modes = ["none", "always", "never"];
      if (rng.bool()) {
        state.typesInlineDirective = rng.pickDifferent(modes, state.typesInlineDirective);
        detail = `Types.scorePacket=${state.typesInlineDirective}`;
      } else {
        state.leftInlineDirective = rng.pickDifferent(modes, state.leftInlineDirective);
        detail = `Left.leftEval=${state.leftInlineDirective}`;
      }
      break;
    }
    case "signature_change": {
      if (rng.bool()) {
        state.leftSig = rng.pickDifferent(["int1", "int2", "num1", "packet1"], state.leftSig);
        detail = `Left.leftEval->${state.leftSig}`;
      } else {
        state.rightSig = rng.pickDifferent(["int1", "int2", "str1", "shape1"], state.rightSig);
        detail = `Right.rightEval->${state.rightSig}`;
      }
      break;
    }
    case "adt_edit": {
      state.shapeVariant = rng.pickDifferent([0, 1, 2, 3], state.shapeVariant);
      detail = `Shape=v${state.shapeVariant}`;
      break;
    }
    case "record_edit": {
      state.packetVariant = rng.pickDifferent([0, 1, 2, 3, 4], state.packetVariant);
      detail = `Packet=v${state.packetVariant}`;
      break;
    }
    case "newtype_edit": {
      state.tagVariant = rng.pickDifferent([0, 1, 2, 3], state.tagVariant);
      detail = `Tag=v${state.tagVariant}`;
      break;
    }
    case "typeclass_method_edit": {
      state.classHasBonus = !state.classHasBonus;
      detail = `Metric.bonus=${state.classHasBonus}`;
      break;
    }
    case "typeclass_instance_edit": {
      if (rng.bool()) {
        state.intInstanceBias = 1 + rng.int(15);
        detail = `Metric Int bias=${state.intInstanceBias}`;
      } else {
        state.tagInstanceScale = 1 + rng.int(6);
        detail = `Metric Tag scale=${state.tagInstanceScale}`;
      }
      break;
    }
    case "orphan_instance_edit": {
      state.orphanInstanceBias = 1 + rng.int(20);
      detail = `Metric Shape bias=${state.orphanInstanceBias}`;
      break;
    }
    case "poly_demand_edit": {
      const next = new Set(state.polyDemands);
      const item = rng.pick(ALL_POLY_DEMANDS);
      if (next.has(item) && next.size > 1) next.delete(item);
      else next.add(item);
      state.polyDemands = [...next].sort();
      detail = `demands=[${state.polyDemands.join(",")}]`;
      break;
    }
    case "ffi_body_edit": {
      state.ffiMul = 1 + rng.int(6);
      state.ffiAdd = rng.int(20);
      state.ffiLabelPrefix = `fx${state.rev}:`;
      const preserve = rng.bool(0.4);
      if (preserve) {
        state.preserveMtimeFiles.push(state.ffiLocation === "ffiDir" ? "ffi:Fuzz.Foreign.go" : "Fuzz/Foreign.go");
      }
      detail = `mul=${state.ffiMul},add=${state.ffiAdd}${preserve ? ",same-mtime" : ""}`;
      break;
    }
    case "ffi_abi_edit": {
      state.ffiBoxedReturn = !state.ffiBoxedReturn;
      detail = `MixNative->${state.ffiBoxedReturn ? "any" : "int64"}`;
      break;
    }
    case "ffi_relocate": {
      state.ffiLocation = state.ffiLocation === "src" ? "ffiDir" : "src";
      detail = `Foreign.go->${state.ffiLocation}`;
      break;
    }
    case "reexport_mode_edit": {
      state.facadeWildcardReexport = !state.facadeWildcardReexport;
      detail = `wildcard=${state.facadeWildcardReexport}`;
      break;
    }
    case "module_add": {
      state.nextDynId += 1;
      const id = state.nextDynId;
      const hasFfi = rng.bool(0.5);
      const name = `DynM${id}`;
      state.dynModules.push({
        id,
        name,
        bias: 1 + rng.int(30),
        comment: `added rev=${state.rev}`,
        hasFfi,
        ffiAdd: 1 + rng.int(10),
      });
      detail = `add Fuzz.${name}${hasFfi ? "+ffi" : ""}`;
      break;
    }
    case "module_rename": {
      const idx = rng.int(state.dynModules.length);
      const oldName = state.dynModules[idx].name;
      state.nextDynId += 1;
      const newName = `DynR${state.nextDynId}`;
      state.dynModules[idx].name = newName;
      state.dynModules[idx].comment = `renamed from ${oldName} rev=${state.rev}`;
      detail = `Fuzz.${oldName}->Fuzz.${newName}`;
      break;
    }
    case "module_remove": {
      const idx = rng.int(state.dynModules.length);
      const [removed] = state.dynModules.splice(idx, 1);
      detail = `remove Fuzz.${removed.name}`;
      break;
    }
    case "profile_toggle": {
      state.flags.profile = state.flags.profile === "release" ? "dev" : "release";
      detail = `profile=${state.flags.profile}`;
      break;
    }
    case "packages_toggle": {
      state.flags.goPackages = !state.flags.goPackages;
      if (!state.flags.goPackages) state.flags.goPackageOverlay = false;
      detail = `goPackages=${state.flags.goPackages}`;
      break;
    }
    case "overlay_toggle": {
      if (!state.flags.goPackages) state.flags.goPackages = true;
      state.flags.goPackageOverlay = !state.flags.goPackageOverlay;
      detail = `goPackageOverlay=${state.flags.goPackageOverlay}`;
      break;
    }
    case "main_entry_toggle": {
      const entryName = state.entryName ?? "Main";
      state.flags.mainEntry = rng.pickDifferent([entryName, "AltMain", null], state.flags.mainEntry);
      detail = `main=${state.flags.mainEntry ?? "all"}`;
      break;
    }
    case "rewrite_limit_toggle": {
      state.flags.rewriteLimit = state.flags.rewriteLimit === 10000 ? 250 : 10000;
      detail = `rewriteLimit=${state.flags.rewriteLimit}`;
      break;
    }
    case "force_toggle": {
      state.flags.force = true;
      detail = "force=true";
      break;
    }
    case "revert_checkpoint": {
      const snap = cloneState(rng.pick(checkpoints));
      const rev = state.rev;
      const currentFlags = cloneState(state.flags);
      Object.assign(state, snap);
      state.rev = rev;
      state.preserveMtimeFiles = [];
      // Preserve current flags half the time to test restoring old sources under a new profile.
      if (rng.bool()) state.flags = currentFlags;
      if (!allowOverlay) state.flags.goPackageOverlay = false;
      detail = `checkpoint->rev${snap.rev}`;
      break;
    }
  }

  return { op, detail, snapshot: cloneState(state) };
}

// ============================================================================
// Filesystem Sync, SHA-256 Tree Identity & Compilation Oracles
// ============================================================================

function syncDirectoryFiles(targetDir, desiredFiles, preserveMtimeSet = new Set()) {
  mkdirSync(targetDir, { recursive: true });
  const existing = new Set();
  const walkExisting = (dir, prefix = "") => {
    for (const entry of readdirSync(dir, { withFileTypes: true })) {
      const rel = prefix ? `${prefix}/${entry.name}` : entry.name;
      const abs = join(dir, entry.name);
      if (entry.isDirectory()) walkExisting(abs, rel);
      else existing.add(rel);
    }
  };
  walkExisting(targetDir);

  for (const rel of existing) {
    if (!(rel in desiredFiles)) {
      unlinkSync(join(targetDir, rel));
    }
  }

  for (const [rel, content] of Object.entries(desiredFiles)) {
    const abs = join(targetDir, rel);
    mkdirSync(dirname(abs), { recursive: true });
    if (existsSync(abs)) {
      const prev = readFileSync(abs, "utf8");
      if (prev === content) continue;
      const oldStat = preserveMtimeSet.has(rel) ? statSync(abs) : null;
      writeFileSync(abs, content, "utf8");
      if (oldStat) {
        utimesSync(abs, oldStat.atime, oldStat.mtime);
      }
    } else {
      writeFileSync(abs, content, "utf8");
    }
  }
}

function sha256File(path) {
  return createHash("sha256").update(readFileSync(path)).digest("hex");
}

function isIgnoredOutput(rel) {
  if (IGNORED_EXACT.has(rel)) return true;
  return IGNORED_PREFIXES.some((prefix) => rel.startsWith(prefix));
}

function snapshotOutputTree(rootDir) {
  const entries = new Map();
  const visit = (dir) => {
    for (const name of readdirSync(dir).sort()) {
      const abs = join(dir, name);
      const rel = relative(rootDir, abs).split(sep).join("/");
      if (isIgnoredOutput(rel)) continue;
      const stats = lstatSync(abs);
      if (stats.isSymbolicLink()) {
        entries.set(rel, `symlink:${readlinkSync(abs)}`);
      } else if (stats.isDirectory()) {
        visit(abs);
      } else if (stats.isFile()) {
        entries.set(rel, `sha256:${sha256File(abs)}`);
      }
    }
  };
  if (existsSync(rootDir)) visit(rootDir);
  return entries;
}

function diffOutputTrees(cleanTree, incTree) {
  const diffs = [];
  for (const [path, value] of cleanTree) {
    if (!incTree.has(path)) diffs.push({ kind: "missing", path });
    else if (incTree.get(path) !== value) diffs.push({ kind: "changed", path, clean: value, inc: incTree.get(path) });
  }
  for (const path of incTree.keys()) {
    if (!cleanTree.has(path)) diffs.push({ kind: "extra", path });
  }
  diffs.sort((a, b) => a.path.localeCompare(b.path) || a.kind.localeCompare(b.kind));
  return diffs;
}

function runIdentityCli(cleanDir, incDir) {
  const res = spawnSync(
    process.execPath,
    [
      IDENTITY_CHECKER,
      "diff",
      cleanDir,
      incDir,
      "--ignore",
      ".gopurs-cache/**",
      "--ignore",
      ".mu-cache/**",
      "--ignore",
      ".gopurs-ownership.json",
      "--ignore",
      "go.sum",
    ],
    { encoding: "utf8", timeout: 30_000 },
  );
  return { status: res.status, output: (res.stdout ?? "") + (res.stderr ?? "") };
}

function buildStep(compiler, libRoot, projectDir, outDir, state, opts) {
  const args = [
    "--sources",
    join(projectDir, "src/**/*.purs"),
    ...CORE_LIBS.flatMap((lib) => ["--sources", join(libRoot, lib, "src/**/*.purs")]),
    state.flags.profile === "dev" ? "--dev" : "--release",
    "--rewrite-limit",
    String(state.flags.rewriteLimit),
    "--output",
    outDir,
  ];
  if (state.flags.mainEntry) {
    args.push("--main", state.flags.mainEntry);
  }
  if (state.ffiLocation === "ffiDir") {
    args.push("--ffi", "ffi");
  }
  if (state.flags.force) {
    args.push("--force");
  }

  const env = {
    ...process.env,
    GOWORK: "off",
    GOTOOLCHAIN: process.env.GOTOOLCHAIN ?? "auto",
    GOMAXPROCS: String(opts.jobs),
    GOPURS_DAEMON: "0",
    GOPURS_RESIDENT: "0",
    GOPURS_RUST: "0",
    GOPURS_JS: opts.host === "js" ? "1" : "0",
    GOPURS_GO_PACKAGES: state.flags.goPackages ? "1" : "0",
    GOPURS_GO_PACKAGE_OVERLAY: state.flags.goPackageOverlay ? "1" : "0",
    GOPURS_BUILD_MANIFEST: "1",
    GOPURS_PREPARE_JOBS: String(opts.jobs),
    GOPURS_PBO_JOBS: String(opts.jobs),
    GOPURS_EMIT_JOBS: String(opts.jobs),
    GOPURS_PIPELINE: opts.jobs > 1 ? "1" : "0",
    GOGC: "200",
    GOMEMLIMIT: "4GiB",
  };
  for (const key of ["GOPURS_ALLOC_PROFILE", "GOPURS_FORCE_BUILD", "GOPURS_COMPILER_SNAPSHOT", "PPROF"]) {
    delete env[key];
  }

  const result = spawnSync(compiler, args, {
    cwd: projectDir,
    env,
    encoding: "utf8",
    timeout: 120_000,
    maxBuffer: 16 * 1024 * 1024,
  });
  if (result.error) throw result.error;
  return {
    status: result.status,
    stdout: result.stdout ?? "",
    stderr: result.stderr ?? "",
    args,
  };
}

function executeGeneratedGo(outDir, mainEntry, defaultEntry, opts) {
  const entryName = mainEntry ?? defaultEntry ?? "Main";
  const candidateFiles = [join(outDir, entryName, "main", "main.go"), join(outDir, "main", "main.go")];
  const entryFile = candidateFiles.find((p) => existsSync(p));
  if (!entryFile) {
    throw new Error(`No generated Go entry point found in ${outDir} for ${entryName}`);
  }
  const relEntry = "./" + relative(outDir, entryFile).split(sep).join("/");
  const env = {
    ...process.env,
    GOWORK: "off",
    GOTOOLCHAIN: process.env.GOTOOLCHAIN ?? "auto",
    GOMAXPROCS: String(opts.jobs),
  };
  if (opts.goCache) env.GOCACHE = opts.goCache;
  const result = spawnSync("go", ["run", "-trimpath", relEntry], {
    cwd: outDir,
    env,
    encoding: "utf8",
    timeout: 120_000,
    maxBuffer: 4 * 1024 * 1024,
  });
  if (result.error) throw result.error;
  if (result.status !== 0) {
    throw new Error(`go run ${relEntry} failed (${result.status}):\n${result.stdout}\n${result.stderr}`);
  }
  return result.stdout;
}

function summarizeFileDiff(cleanPath, incPath) {
  if (!existsSync(cleanPath) || !existsSync(incPath)) return "";
  const cleanLines = readFileSync(cleanPath, "utf8").split("\n");
  const incLines = readFileSync(incPath, "utf8").split("\n");
  const max = Math.max(cleanLines.length, incLines.length);
  const out = [];
  for (let i = 0; i < max; i += 1) {
    if (cleanLines[i] !== incLines[i]) {
      out.push(`  line ${i + 1}:`);
      out.push(`    clean: ${JSON.stringify(cleanLines[i] ?? "<EOF>")}`);
      out.push(`    inc:   ${JSON.stringify(incLines[i] ?? "<EOF>")}`);
      if (out.length >= 18) {
        out.push("  ... (truncated)");
        break;
      }
    }
  }
  return out.join("\n");
}

function replaySequence(compiler, libRoot, states, opts) {
  const workspace = mkdtempSync(join(tmpdir(), "gopurs-cache-fuzz-replay-"));
  try {
    const projectDir = join(workspace, "project");
    const srcDir = join(projectDir, "src");
    const ffiDir = join(projectDir, "ffi");
    const incOut = join(workspace, "out-inc");
    const cleanOut = join(workspace, "out-clean");
    mkdirSync(srcDir, { recursive: true });
    mkdirSync(ffiDir, { recursive: true });

    for (let i = 0; i < states.length; i += 1) {
      const state = states[i];
      const { srcFiles, ffiDirFiles } = renderProject(state);
      const srcPreserve = new Set(state.preserveMtimeFiles.filter((f) => !f.startsWith("ffi:")));
      const ffiPreserve = new Set(state.preserveMtimeFiles.filter((f) => f.startsWith("ffi:")).map((f) => f.slice(4)));
      syncDirectoryFiles(srcDir, srcFiles, srcPreserve);
      syncDirectoryFiles(ffiDir, ffiDirFiles, ffiPreserve);

      const incRes = buildStep(compiler, libRoot, projectDir, incOut, state, opts);
      if (incRes.status !== 0) {
        return { failed: true, stepIndex: i, reason: `incremental build failed (${incRes.status})`, incRes };
      }

      // Only run the expensive clean comparison on the final state during minimization.
      if (i === states.length - 1) {
        rmSync(cleanOut, { recursive: true, force: true });
        const cleanRes = buildStep(compiler, libRoot, projectDir, cleanOut, state, opts);
        if (cleanRes.status !== 0) {
          return { failed: true, stepIndex: i, reason: `clean build failed (${cleanRes.status})`, cleanRes };
        }
        const diffs = diffOutputTrees(snapshotOutputTree(cleanOut), snapshotOutputTree(incOut));
        if (diffs.length > 0) {
          return { failed: true, stepIndex: i, reason: "sha256-mismatch", diffs };
        }
        const incStdout = executeGeneratedGo(incOut, state.flags.mainEntry, state.entryName, opts);
        const cleanStdout = executeGeneratedGo(cleanOut, state.flags.mainEntry, state.entryName, opts);
        if (incStdout !== cleanStdout) {
          return { failed: true, stepIndex: i, reason: "runtime-mismatch", incStdout, cleanStdout };
        }
      }
    }
    return { failed: false };
  } finally {
    rmSync(workspace, { recursive: true, force: true });
  }
}

function minimizeFailure(compiler, libRoot, history, opts) {
  // Always keep the last (failing) state; greedily drop earlier states to find
  // the shortest failing incremental transition sequence (typically 2-3 states).
  let current = history.map((entry) => entry);
  // First try just [prev, failing] (2-state minimal transition) directly.
  if (current.length > 2) {
    const pair = [current[current.length - 2], current[current.length - 1]];
    if (
      replaySequence(
        compiler,
        libRoot,
        pair.map((e) => e.state),
        opts,
      ).failed
    ) {
      current = pair;
    }
  }
  // Then try single-state [failing] in case of non-determinism on clean build itself.
  if (current.length > 1) {
    const single = [current[current.length - 1]];
    if (
      replaySequence(
        compiler,
        libRoot,
        single.map((e) => e.state),
        opts,
      ).failed
    ) {
      return single;
    }
  }
  // Otherwise greedy backward elimination on intermediate states.
  let changed = true;
  while (changed && current.length > 2) {
    changed = false;
    for (let idx = 0; idx < current.length - 1; idx += 1) {
      const candidate = current.filter((_, i) => i !== idx);
      if (
        replaySequence(
          compiler,
          libRoot,
          candidate.map((e) => e.state),
          opts,
        ).failed
      ) {
        current = candidate;
        changed = true;
        break;
      }
    }
  }
  return current;
}

function readCommittedManifest(outDir, profile) {
  const cacheDir = profile === "dev" ? join(outDir, ".gopurs-cache/profiles/dev") : join(outDir, ".gopurs-cache");
  const pointerPath = join(cacheDir, "current.json");
  if (!existsSync(pointerPath)) return null;
  const pointer = JSON.parse(readFileSync(pointerPath, "utf8"));
  const objPath = join(cacheDir, "objects", pointer.manifest.sha256);
  if (!existsSync(objPath)) return null;
  return JSON.parse(readFileSync(objPath, "utf8"));
}

function readActiveOverlay(outDir, profile) {
  const cacheDir = profile === "dev" ? join(outDir, ".gopurs-cache/profiles/dev") : join(outDir, ".gopurs-cache");
  const overlayPath = join(cacheDir, "go-packages/plan-v1/overlay.json");
  if (!existsSync(overlayPath)) return null;
  return JSON.parse(readFileSync(overlayPath, "utf8"));
}

function verifyOverlayStep(cleanOut, incOut, diffs, state) {
  if (!state.flags.goPackageOverlay) return null;
  const overlay = readActiveOverlay(incOut, state.flags.profile);
  if (!overlay || overlay.format !== "gopurs/go-package-overlay-v1" || !overlay.package) return null;

  // 1. No missing files; any extra file must belong solely to the active overlay package.
  const overlayPrefix = `purescript/${overlay.package}/`;
  for (const d of diffs) {
    if (d.kind === "missing") {
      return `overlay active (${overlay.moduleName} -> ${overlay.package}) but output is missing ${d.path}`;
    }
    if (d.kind === "extra" && !d.path.startsWith(overlayPrefix)) {
      return `overlay active (${overlay.moduleName} -> ${overlay.package}) but leaked unrelated extra file ${d.path}`;
    }
    if (d.kind === "changed") {
      const allowedChanged =
        d.path.startsWith("purescript/") || d.path.endsWith("/main/main.go") || d.path === "main/main.go";
      if (!allowedChanged) {
        return `overlay active (${overlay.moduleName} -> ${overlay.package}) but non-package file changed: ${d.path}`;
      }
    }
  }

  // 2. Every compiled module's prepared key, caller demands, PBO parts, and unqualified Go
  // sources in the build-cache manifest must still match the clean build bit-for-bit.
  const cleanManifest = readCommittedManifest(cleanOut, state.flags.profile);
  const incManifest = readCommittedManifest(incOut, state.flags.profile);
  if (!cleanManifest || !incManifest) {
    return "overlay active but committed build-cache manifest missing";
  }
  const digestModule = (m) =>
    JSON.stringify({
      name: m.name,
      prepared: m.prepared,
      callerDemands: m.callerDemands,
      parts: (m.parts ?? []).map((p) => [p.codec, p.object.sha256]),
      sources: (m.sources ?? []).map((s) => [s.kind, s.raw?.sha256 ?? s.object.sha256]),
    });
  const cleanMods = Object.fromEntries(cleanManifest.modules.map((m) => [m.name, digestModule(m)]));
  const incMods = Object.fromEntries(incManifest.modules.map((m) => [m.name, digestModule(m)]));
  const allNames = [...new Set([...Object.keys(cleanMods), ...Object.keys(incMods)])].sort();
  for (const name of allNames) {
    if (cleanMods[name] !== incMods[name]) {
      return `overlay active (${overlay.moduleName}) but compiled module artifact diverged for ${name}`;
    }
  }
  return { ok: true, overlay };
}

export function runSeededSession(seed, opts) {
  const compiler = resolveCompiler(opts.compiler, opts.host);
  const libRoot = resolveLibraryRoot(opts.libRoot);
  const workspace = mkdtempSync(join(tmpdir(), `gopurs-cache-fuzz-s${seed}-`));
  const projectDir = join(workspace, "project");
  const srcDir = join(projectDir, "src");
  const ffiDir = join(projectDir, "ffi");
  const incOut = join(workspace, "out-inc");
  const cleanOut = join(workspace, "out-clean");
  mkdirSync(srcDir, { recursive: true });
  mkdirSync(ffiDir, { recursive: true });

  const rng = createRng(seed);
  const allowOverlay = !opts.noOverlay;
  const state = initialProjectState(seed, opts.profileMode, opts.entryName, allowOverlay);
  const checkpoints = [cloneState(state)];
  const history = [];
  const opCounts = {};
  let cacheHits = 0;
  let cacheMisses = 0;
  let overlaySteps = 0;
  let modulesOptimized = 0;
  let modulesReused = 0;
  let modulesEmitted = 0;
  let modulesRestored = 0;
  let passed = false;

  try {
    for (let step = 0; step <= opts.steps; step += 1) {
      let op = "initial";
      let detail = `seed=${seed}`;
      if (step > 0) {
        const applied = applyEdit(state, rng, checkpoints, opts.profileMode, allowOverlay);
        op = applied.op;
        detail = applied.detail;
        opCounts[op] = (opCounts[op] ?? 0) + 1;
        if (step % 5 === 0) {
          checkpoints.push(cloneState(state));
          if (checkpoints.length > 6) checkpoints.shift();
        }
      }

      history.push({ step, op, detail, state: cloneState(state) });

      const { srcFiles, ffiDirFiles } = renderProject(state);
      const srcPreserve = new Set(state.preserveMtimeFiles.filter((f) => !f.startsWith("ffi:")));
      const ffiPreserve = new Set(state.preserveMtimeFiles.filter((f) => f.startsWith("ffi:")).map((f) => f.slice(4)));
      syncDirectoryFiles(srcDir, srcFiles, srcPreserve);
      syncDirectoryFiles(ffiDir, ffiDirFiles, ffiPreserve);

      // 1. Incremental build
      const incRes = buildStep(compiler, libRoot, projectDir, incOut, state, opts);
      if (incRes.status !== 0) {
        throw new Error(
          `[seed=${seed} step=${step} ${op}(${detail})] incremental build failed (${incRes.status}):\n${incRes.stdout}\n${incRes.stderr}`,
        );
      }
      if (/cache hit:/.test(incRes.stderr)) cacheHits += 1;
      else {
        cacheMisses += 1;
        const m = incRes.stderr.match(/module cache: optimized=(\d+), reused=(\d+), emitted=(\d+), restored=(\d+)/);
        if (m) {
          modulesOptimized += Number(m[1]);
          modulesReused += Number(m[2]);
          modulesEmitted += Number(m[3]);
          modulesRestored += Number(m[4]);
        }
      }

      // 2. Fresh clean build from empty output directory
      rmSync(cleanOut, { recursive: true, force: true });
      const cleanRes = buildStep(compiler, libRoot, projectDir, cleanOut, state, opts);
      if (cleanRes.status !== 0) {
        throw new Error(
          `[seed=${seed} step=${step} ${op}(${detail})] clean build failed (${cleanRes.status}):\n${cleanRes.stdout}\n${cleanRes.stderr}`,
        );
      }

      // 3. Strict bit-for-bit SHA-256 identity check (or overlay manifest+runtime contract when c1c_overlay is active)
      const cleanTree = snapshotOutputTree(cleanOut);
      const incTree = snapshotOutputTree(incOut);
      const diffs = diffOutputTrees(cleanTree, incTree);
      let activeOverlayStep = false;
      if (diffs.length > 0) {
        const overlayCheck = verifyOverlayStep(cleanOut, incOut, diffs, state);
        if (overlayCheck && typeof overlayCheck === "object" && overlayCheck.ok) {
          activeOverlayStep = true;
          overlaySteps += 1;
        } else {
          const overlayNote = typeof overlayCheck === "string" ? `\nOverlay check: ${overlayCheck}` : "";
          const cliCheck = runIdentityCli(cleanOut, incOut);
          const samples = diffs
            .slice(0, 5)
            .map((d) => {
              const detailDiff =
                d.kind === "changed" ? "\n" + summarizeFileDiff(join(cleanOut, d.path), join(incOut, d.path)) : "";
              return `  ${d.kind.padEnd(7)} ${d.path}${detailDiff}`;
            })
            .join("\n");
          let minSummary = "";
          if (opts.minimize) {
            const minimized = minimizeFailure(compiler, libRoot, history, opts);
            minSummary =
              `\nMinimized sequence (${minimized.length} state(s)):\n` +
              minimized.map((e) => `  step=${e.step} ${e.op} (${e.detail})`).join("\n");
          }
          throw new Error(
            `[seed=${seed} step=${step} ${op}(${detail})] SHA-256 MISMATCH (${diffs.length} file(s)):\n${samples}${overlayNote}\n` +
              `check-output-identity.mjs (status=${cliCheck.status}):\n${cliCheck.output.trim()}${minSummary}\n` +
              `Workspace retained at: ${workspace}`,
          );
        }
      }

      // Cross-check with tools/checks/check-output-identity.mjs on final step of every seed (when not overlaid).
      if (step === opts.steps && !activeOverlayStep) {
        const cliCheck = runIdentityCli(cleanOut, incOut);
        if (cliCheck.status !== 0) {
          throw new Error(
            `[seed=${seed} step=${step}] check-output-identity.mjs reported mismatch:\n${cliCheck.output}`,
          );
        }
      }

      // 4. Runtime execution parity check (incremental vs clean)
      const incStdout = executeGeneratedGo(incOut, state.flags.mainEntry, state.entryName, opts);
      if (incStdout.trim().length === 0) {
        throw new Error(`[seed=${seed} step=${step} ${op}] empty incremental stdout`);
      }
      if (opts.runCleanExec) {
        const cleanStdout = executeGeneratedGo(cleanOut, state.flags.mainEntry, state.entryName, opts);
        if (incStdout !== cleanStdout) {
          throw new Error(
            `[seed=${seed} step=${step} ${op}(${detail})] RUNTIME STDOUT MISMATCH:\n` +
              `clean:\n${cleanStdout}\ninc:\n${incStdout}\nWorkspace retained at: ${workspace}`,
          );
        }
      }
      rmSync(cleanOut, { recursive: true, force: true });

      if (!opts.quiet && (step === 0 || step === opts.steps || step % 10 === 0)) {
        console.log(
          `[cache-fuzz] seed=${seed} step=${step}/${opts.steps} op=${op}(${detail}) files=${cleanTree.size} ok`,
        );
      }
    }

    passed = true;
    return {
      seed,
      steps: opts.steps,
      passed: true,
      cacheHits,
      cacheMisses,
      overlaySteps,
      modulesOptimized,
      modulesReused,
      modulesEmitted,
      modulesRestored,
      opCounts,
      workspace: opts.keepWorkspace ? workspace : null,
    };
  } finally {
    if (passed && !opts.keepWorkspace) {
      rmSync(workspace, { recursive: true, force: true });
    }
  }
}

export function runFuzzCampaign(rawOpts = {}) {
  const opts = {
    seed: rawOpts.seed ?? 1,
    seeds: rawOpts.seeds ?? 1,
    steps: rawOpts.steps ?? 40,
    compiler: rawOpts.compiler ?? null,
    libRoot: rawOpts.libRoot ?? null,
    host: rawOpts.host ?? "native",
    jobs: rawOpts.jobs ?? 2,
    profileMode: rawOpts.profileMode ?? "mixed",
    entryName: rawOpts.entryName ?? "Main",
    noOverlay: rawOpts.noOverlay ?? false,
    minimize: rawOpts.minimize ?? true,
    runCleanExec: rawOpts.runCleanExec ?? true,
    keepWorkspace: rawOpts.keepWorkspace ?? false,
    quiet: rawOpts.quiet ?? false,
    report: rawOpts.report ?? null,
  };
  const started = Date.now();
  const sessions = [];
  const totalOpCounts = {};
  let totalSteps = 0;

  for (let i = 0; i < opts.seeds; i += 1) {
    const seed = opts.seed + i;
    const result = runSeededSession(seed, opts);
    sessions.push(result);
    totalSteps += result.steps;
    for (const [k, v] of Object.entries(result.opCounts)) {
      totalOpCounts[k] = (totalOpCounts[k] ?? 0) + v;
    }
  }
  const summary = {
    schema: 1,
    compiler: resolveCompiler(opts.compiler, opts.host),
    host: opts.host,
    profileMode: opts.profileMode,
    seeds: opts.seeds,
    startSeed: opts.seed,
    stepsPerSeed: opts.steps,
    totalEditSteps: totalSteps,
    totalBuildsVerified: totalSteps + opts.seeds,
    elapsedMs: Date.now() - started,
    opCounts: Object.fromEntries(Object.entries(totalOpCounts).sort(([a], [b]) => a.localeCompare(b))),
    sessions,
  };
  if (opts.report) {
    mkdirSync(dirname(resolve(opts.report)), { recursive: true });
    writeFileSync(opts.report, JSON.stringify(summary, null, 2) + "\n");
  }
  return summary;
}

function parseCli(argv) {
  const opts = {};
  for (let i = 0; i < argv.length; i += 1) {
    const arg = argv[i];
    if (arg === "-h" || arg === "--help") {
      usage();
      process.exit(0);
    } else if (arg === "--seed") {
      opts.seed = Number(argv[++i]);
    } else if (arg === "--seeds") {
      opts.seeds = Number(argv[++i]);
    } else if (arg === "--steps") {
      opts.steps = Number(argv[++i]);
    } else if (arg === "--compiler") {
      opts.compiler = argv[++i];
    } else if (arg === "--lib-root") {
      opts.libRoot = argv[++i];
    } else if (arg === "--host") {
      opts.host = argv[++i];
    } else if (arg === "--jobs") {
      opts.jobs = Number(argv[++i]);
    } else if (arg === "--profile-mode") {
      opts.profileMode = argv[++i];
    } else if (arg === "--entry-name") {
      opts.entryName = argv[++i];
    } else if (arg === "--no-overlay") {
      opts.noOverlay = true;
    } else if (arg === "--no-minimize") {
      opts.minimize = false;
    } else if (arg === "--no-clean-exec") {
      opts.runCleanExec = false;
    } else if (arg === "--keep-workspace") {
      opts.keepWorkspace = true;
    } else if (arg === "--report") {
      opts.report = argv[++i];
    } else if (arg === "--quiet") {
      opts.quiet = true;
    } else {
      throw new Error(`Unknown option: ${arg}`);
    }
  }
  return opts;
}

if (process.argv[1] && resolve(process.argv[1]) === resolve(fileURLToPath(import.meta.url))) {
  try {
    const opts = parseCli(process.argv.slice(2));
    const summary = runFuzzCampaign(opts);
    console.log(
      `[cache-fuzz] PASS: ${summary.seeds} seed(s), ${summary.totalEditSteps} edit steps ` +
        `(${summary.totalBuildsVerified} incremental vs clean SHA-256 + runtime checks, ` +
        `${Object.keys(summary.opCounts).length} distinct edit operators) in ${(summary.elapsedMs / 1000).toFixed(1)}s`,
    );
  } catch (error) {
    console.error(`[cache-fuzz] FAIL: ${error.message}`);
    process.exit(1);
  }
}
