import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import {
  mkdtempSync,
  mkdirSync,
  rmSync,
  writeFileSync,
  readFileSync,
  readdirSync,
  copyFileSync,
  statSync,
  utimesSync,
} from "node:fs";
import { createHash } from "node:crypto";
import { tmpdir } from "node:os";
import { delimiter, join } from "node:path";
import { fileURLToPath } from "node:url";
import fs from "node:fs";
import { syncBuiltinESMExports } from "node:module";
import test from "node:test";
import { Left } from "../../../output/Data.Either/index.js";
import { Cons, Nil } from "../../../output/Data.List.Types/index.js";
import * as Map from "../../../output/Data.Map/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { unfoldableArray } from "../../../output/Data.Unfoldable/index.js";
import * as Set from "../../../output/Data.Set/index.js";
import * as Applicative from "../../../output/Control.Applicative/index.js";
import * as Aff from "../../../output/Effect.Aff/index.js";
import * as LookupTable from "../../../output/Gopurs.Cache.LookupTable/index.js";
import * as Capsule from "../../../output/Gopurs.Driver.Prepare.ProjectionCapsule/index.js";
import * as Lazy from "../../../output/Data.Lazy/index.js";
import { Right } from "../../../output/Data.Either/index.js";
import * as F from "../../../output/Data.Foldable/index.js";
import { ordString } from "../../../output/Data.Ord/index.js";
import * as Prepare from "../../../output/Gopurs.Driver.Prepare/index.js";
import * as Persistent from "../../../output/Gopurs.Driver.Prepare.Persistent/index.js";
import * as Projection from "../../../output/Gopurs.Driver.Prepare.Projection/index.js";
import * as Wire from "../../../output/Gopurs.Cache.Wire/index.js";
import * as Manifest from "../../../output/Gopurs.Driver.Manifest/index.js";
import { emitTypedCorefn } from "../../harness/test-mu.mjs";
import { corePackages, createWorkspace, prepareFixture } from "../../harness/test-workspace.mjs";

const root = fileURLToPath(new URL("../../../", import.meta.url));
const run = (action) =>
  new Promise((resolve, reject) =>
    Aff.runAff((result) => () => (result instanceof Left ? reject(result.value0) : resolve(result.value0)))(action)(),
  );
const array = (list) => {
  const values = [];
  for (; list instanceof Cons; list = list.value1) values.push(list.value0);
  return values;
};
const wire = (mod) => Wire.write(Wire.codecModule(Wire.codecAnn))(mod)();
const metadataEntries = (metadata) =>
  Object.fromEntries(
    Object.entries(metadata).map(([name, values]) => [
      name,
      Map.toUnfoldable(unfoldableArray)(name === "globalTypes" ? LookupTable.completeOrFail(values) : values).map(
        (pair) => [pair.value0, pair.value1],
      ),
    ]),
  );
function setup(t, sources, devMode = false) {
  const workspace = mkdtempSync(join(tmpdir(), "gopurs-compact-proof-"));
  t.after(() => rmSync(workspace, { recursive: true, force: true }));
  const src = join(workspace, "src"),
    output = join(workspace, "output"),
    stage = join(workspace, "stage");
  mkdirSync(src);
  mkdirSync(join(stage, "prior"), { recursive: true });
  const stamp = () => {
    const digest = Wire.hash(
      Object.keys(sources)
        .sort()
        .map((name) => readFileSync(join(output, name, "corefn.json"), "utf8"))
        .join("\n"),
    );
    writeFileSync(
      join(stage, "session.json"),
      JSON.stringify({ snapshot: { compiler: "compiler-test-v1", inputs: [{ name: "tast", kind: "tast", digest }] } }),
    );
    writeFileSync(
      join(stage, "source-hashes.json"),
      JSON.stringify(
        Object.keys(sources)
          .sort()
          .map((name) => ({ name, hash: Wire.hash(readFileSync(join(output, name, "corefn.json"), "utf8")) })),
      ),
    );
  };
  const compile = (changes) => {
    Object.assign(sources, changes);
    for (const [name, text] of Object.entries(sources)) writeFileSync(join(src, name + ".purs"), text);
    emitTypedCorefn(root, workspace, process.env, {
      sources: Object.keys(sources).map((name) => join("src", name + ".purs")),
      outputDir: "output",
      fetch: false,
    });
    mkdirSync(session.cacheRoot, { recursive: true });
    stamp();
  };
  const session = {
    root: output,
    cacheRoot: devMode ? join(output, ".gopurs-cache", "profiles", "dev") : join(output, ".gopurs-cache"),
    input: output,
    stage,
    context: devMode ? "context-test-dev-v4" : "context-test-v1",
    count: Object.keys(sources).length,
  };
  const prepare = devMode ? Prepare.prepareModulesWithCacheForProfile(true) : Prepare.prepareModulesWithCache;
  const persistent = devMode ? Persistent.preparePersistentForProfile(true) : Persistent.preparePersistent;
  const full = () => run(prepare(output)(session.count)(1)(Nothing.value)(Map.empty));
  const candidate = (jobs = 1) => run(persistent(session)(jobs)(Nothing.value)(Map.empty));
  const publish = async (cache, jobs = 1) => {
    await run(Persistent.publishPersistent(session)(jobs)(cache));
    copyFileSync(join(stage, "session.json"), join(stage, "prior", "manifest.json"));
  };
  return { sources, workspace, output, stage, session, compile, stamp, full, candidate, publish };
}

const poly = "module Poly (ignore) where\nignore :: forall a. a -> Int\nignore _ = 42\n";
const leaf = (text, arg = "1") =>
  `module Leaf (value, number) where\nimport Poly (ignore)\nvalue :: String\nvalue = "${text}"\nnumber :: Int\nnumber = ignore ${arg}\n`;
const main = "module Main (answer) where\nimport Leaf (value)\nanswer :: String\nanswer = value\n";

async function oracle(candidate, expected) {
  const expectedModules = array(expected.prepared.modules);
  assert(candidate.materialize instanceof Just);
  assert.equal(candidate.prepared.metadataUnchanged, true);
  assert.equal(expected.prepared.metadataUnchanged, false);
  assert(candidate.compactSourceDelta instanceof Just, "compact delta is backed by the accepted committed proof");
  assert(expected.compactSourceDelta instanceof Nothing, "full preparation carries no shortcut delta");
  const changed = Map.toUnfoldable(unfoldableArray)(candidate.sourceHashes)
    .map((pair) => pair.value0)
    .filter((name) => !Set.toUnfoldable(unfoldableArray)(candidate.reusable).includes(name));
  assert.deepEqual(changed, [candidate.compactSourceDelta.value0], "the delta identifies the sole changed source");
  assert.deepEqual(
    metadataEntries(candidate.prepared.metadata),
    metadataEntries(expected.prepared.metadata),
    "literal proof preserves every source metadata table",
  );
  const known = Manifest.buildManifestWithInterfaces(candidate.sourceInterfaces)(Nothing.value)("")("ctx")(Map.empty)(
    array(candidate.sourceModules),
  )(candidate.sourceHashes)();
  const complete = Manifest.buildManifest("")("ctx")(Map.empty)(array(expected.sourceModules))(expected.sourceHashes)();
  assert.deepEqual(known, complete, "persisted interfaces remain exact without the optional manifest sidecar");
  for (const mod of expectedModules) {
    const result = await run(candidate.materialize.value0(mod.name));
    assert(result instanceof Just, "payload must materialize: " + mod.name);
    assert.equal(wire(result.value0), wire(mod), "compact materialization equals full: " + mod.name);
  }
}

test("first publication has identical proof, payloads and fragment order with one or eight workers", async (t) => {
  const sources = { Poly: poly, Leaf: leaf("before"), Main: main };
  for (let i = 0; i < 6; i++)
    sources[`Extra${i}`] = `module Extra${i} (label) where\nlabel :: String\nlabel = "${i}"\n`;
  const f = setup(t, sources);
  f.compile({});
  const initial = await f.full();
  assert(initial.proof instanceof Nothing, "the publication must construct a new proof");
  const directory = join(f.output, ".gopurs-cache", "preparation-literals-v1");
  const snapshot = () => {
    const bytes = readFileSync(join(directory, "proof.json"));
    const envelope = JSON.parse(bytes.toString("utf8"));
    assert.equal(Wire.hash(envelope.payload), envelope.hash, "the complete proof envelope is valid");
    const proof = JSON.parse(envelope.payload);
    assert.equal(proof.schema, 9);
    assert.deepEqual(
      proof.modules.map((mod) => mod.name),
      array(initial.sourceModules).map((mod) => mod.name),
      "module proof order follows the original source order",
    );
    assert(proof.payloads.length > 0, "the fixture exercises specialization payloads");
    assert.equal(proof.projection.length, 8, "the fixture exercises every projection fragment");
    assert.equal(new globalThis.Set(proof.projection).size, 8, "projection references are distinct");
    const hashes = [
      ...new globalThis.Set([
        ...proof.payloads.map((entry) => entry.hash),
        ...proof.projection,
        ...(proof.capsule ?? []),
      ]),
    ].sort();
    const objects = hashes.map((hash) => {
      const bytes = readFileSync(join(directory, hash + ".json"));
      assert.equal(Wire.hash(bytes.toString("utf8")), hash, "every referenced object is content-addressed");
      return [hash, bytes];
    });
    assert.deepEqual(
      fs.readdirSync(directory).sort(),
      ["proof.json", ...hashes.map((hash) => hash + ".json")].sort(),
      "first publication contains exactly the referenced objects and proof",
    );
    return { bytes, objects, projection: proof.projection };
  };
  assert.equal(fs.existsSync(directory), false);
  await f.publish(initial, 1);
  const sequential = snapshot();
  // Remove this fixture's entire private proof directory. Reusing a valid
  // previous proof would skip encoding and would not test first publication.
  rmSync(directory, { recursive: true });
  assert.equal(fs.existsSync(directory), false);
  assert(initial.proof instanceof Nothing);
  await f.publish(initial, 8);
  assert.deepEqual(snapshot(), sequential, "worker count preserves every byte and reference order");
  f.compile({ Leaf: leaf("after") });
  await oracle(await f.candidate(8), await f.full());
});

test("literal edit reuses anchored compact preparation and materializes every reader exactly", async (t) => {
  const f = setup(t, { Poly: poly, Leaf: leaf("before"), Main: main });
  f.compile({});
  const initial = await f.full();
  await f.publish(initial);
  f.compile({ Leaf: leaf("a longer label") });
  const candidate = await f.candidate();
  assert.deepEqual(Set.toUnfoldable(unfoldableArray)(candidate.reusable), ["Main", "Poly"]);
  await oracle(candidate, await f.full());
  await f.publish(candidate);
  const resident = await run(
    Prepare.prepareModulesDelta(f.output)(f.session.count)(1)(Nothing.value)(Map.empty)(candidate),
  );
  assert(
    resident.compactSourceDelta instanceof Nothing,
    "a resident no-change run cannot reuse the previous run delta",
  );
  f.compile({ Leaf: leaf("third") });
  await oracle(await f.candidate(), await f.full());
});

test("Dev generic preparation replays compact proofs and falls back under the same policy", async (t) => {
  const f = setup(t, { Poly: poly, Leaf: leaf("before"), Main: main }, true);
  f.compile({});
  const initial = await f.full();
  assert.equal(initial.devMode, true);
  assert.equal(Map.size(initial.mono.instantiations), 0, "Dev creates no specialization demands");
  assert.equal(Set.size(initial.mono.bodyReads), 0, "generic preparation reads no definition bodies");
  const withoutUsage = (decls) =>
    JSON.parse(JSON.stringify(decls, (key, value) => (key === "sourceUsage" ? undefined : value)));
  for (const mod of array(initial.prepared.modules)) {
    const original = array(initial.sourceModules).find((source) => source.name === mod.name);
    assert.deepEqual(
      withoutUsage(mod.decls),
      withoutUsage(original.decls),
      "typed generic declarations are preserved, apart from invalidated source usage facts",
    );
  }
  await f.publish(initial);
  f.compile({ Leaf: leaf("after") });
  const candidate = await f.candidate();
  assert.equal(candidate.devMode, true, "compact replay retains the preparation policy");
  await oracle(candidate, await f.full());
  await f.publish(candidate);
  const resident = await run(
    Prepare.prepareModulesDeltaForProfile(true)(f.output)(f.session.count)(1)(Nothing.value)(Map.empty)(candidate),
  );
  assert.equal(resident.prepared.modules, candidate.prepared.modules);
  assert(resident.compactSourceDelta instanceof Nothing);
  f.compile({ Leaf: leaf("after", '"hello"') });
  const structural = await f.candidate();
  assert.equal(structural.devMode, true);
  assert(
    structural.materialize instanceof Just,
    "dev structural body edit with unchanged metadata reuses unchanged modules",
  );
  await oracle(structural, await f.full());
  await f.publish(structural);
  f.compile({
    Leaf: `module Leaf (value, number) where\nimport Poly (ignore)\nvalue :: String\nvalue = "after"\nnumber :: String\nnumber = "changed-type"\n`,
  });
  const fallback = await f.candidate();
  assert.equal(fallback.devMode, true);
  assert(
    fallback.materialize instanceof Nothing,
    "a changed exported signature still invalidates the compact metadata proof",
  );
  assert.deepEqual(array(fallback.prepared.modules).map(wire), array((await f.full()).prepared.modules).map(wire));
});

test("Dev generic preparation rejects corrupted and other-policy preparation proofs", async (t) => {
  const f = setup(t, { Poly: poly, Leaf: leaf("before"), Main: main }, true);
  f.compile({});
  await f.publish(await f.full());
  f.compile({ Leaf: leaf("after") });
  const context = f.session.context;
  f.session.context = "context-test-dev-v3";
  const foreignPolicy = await f.candidate();
  assert.equal(foreignPolicy.devMode, true);
  assert(foreignPolicy.materialize instanceof Nothing, "a preceding policy cannot anchor this replay");
  f.session.context = context;
  const path = join(f.session.cacheRoot, "preparation-literals-v1", "proof.json");
  const envelope = JSON.parse(readFileSync(path, "utf8"));
  envelope.payload += " ";
  writeFileSync(path, JSON.stringify(envelope));
  const corrupted = await f.candidate();
  assert.equal(corrupted.devMode, true);
  assert(corrupted.materialize instanceof Nothing);
  assert.deepEqual(array(corrupted.prepared.modules).map(wire), array((await f.full()).prepared.modules).map(wire));
});

test("Dev generic preparation replays a dictionary edit without rewriting other modules", async (t) => {
  const dict = (n) => `module Dict (dict) where\ndict :: { method :: Int -> Int }\ndict = { method: \\_ -> ${n} }\n`;
  const apply =
    "module Apply (apply) where\napply :: forall a. { method :: a -> Int } -> a -> Int\napply d x = d.method x\n";
  const caller =
    "module Caller (answer) where\nimport Dict (dict)\nimport Apply (apply)\nanswer :: Int\nanswer = apply dict 1\n";
  const f = setup(t, { Dict: dict(1), Apply: apply, Caller: caller }, true);
  f.compile({});
  const initial = await f.full();
  assert.equal(Set.size(initial.mono.bodyReads), 0);
  assert.equal(Map.size(initial.mono.instantiations), 0);
  await f.publish(initial);
  f.compile({ Dict: dict(2) });
  const candidate = await f.candidate();
  assert.equal(candidate.devMode, true);
  assert(
    candidate.materialize instanceof Just,
    "without specialization the dictionary body changes only its source module",
  );
  const expected = await f.full();
  await oracle(candidate, expected);
  const provider = (cache) => wire(array(cache.prepared.modules).find((mod) => mod.name === "Apply"));
  assert.equal(
    provider(expected),
    provider(initial),
    "the generic provider does not embed another module’s dictionary body",
  );
});

for (const devMode of [false, true])
  test(`${devMode ? "Dev" : "Release"} literal metadata proof preserves ADT layouts, classes and foreign types`, async (t) => {
    const layout = (
      text,
    ) => `module Layout (Token(..), Chain(..), Wrap(..), class Select, select, foreignValue, label) where
data Token = LeftToken | RightToken
data Chain = End | Next Int Chain
newtype Wrap = Wrap Int
class Select a where
  select :: a -> Int
instance selectInt :: Select Int where
  select x = x
foreign import foreignValue :: Int
label :: String
label = "${text}"
`;
    const f = setup(t, { Poly: poly, Leaf: leaf("unchanged"), Layout: layout("before") }, devMode);
    f.compile({});
    const initial = await f.full();
    assert.equal(initial.prepared.metadataUnchanged, false);
    await f.publish(initial);
    f.compile({ Layout: layout("after") });
    const candidate = await f.candidate();
    assert.equal(candidate.prepared.metadataUnchanged, true);
    assert.deepEqual(metadataEntries(candidate.prepared.metadata), metadataEntries(initial.prepared.metadata));
    await oracle(candidate, await f.full());
  });

test("frozen source hashes require a complete inventory with distinct module names", async (t) => {
  const f = setup(t, { Poly: poly, Leaf: leaf("before"), Main: main });
  f.compile({});
  await f.publish(await f.full());
  f.compile({ Leaf: leaf("after") });
  const entries = Object.keys(f.sources)
    .sort()
    .map((name) => ({ name, hash: Wire.hash(readFileSync(join(f.output, name, "corefn.json"), "utf8")) }));
  const expected = await f.full();
  const path = join(f.stage, "source-hashes.json");
  for (const inventory of [
    entries,
    entries.slice(1),
    entries.map((entry, i) => (i === 0 ? { ...entry, name: "Unknown" } : entry)),
    entries.map((entry, i) => (i === 0 ? { ...entry, name: entries[1].name } : entry)),
  ]) {
    writeFileSync(path, JSON.stringify(inventory));
    const candidate = await f.candidate();
    assert.deepEqual(
      Map.toUnfoldable(unfoldableArray)(candidate.sourceHashes).map((pair) => ({
        name: pair.value0,
        hash: pair.value1,
      })),
      entries,
    );
    if (inventory === entries) await oracle(candidate, expected);
    else {
      assert(candidate.materialize instanceof Nothing, "invalid freeze inventory falls back to full loading");
      assert.deepEqual(array(candidate.prepared.modules).map(wire), array(expected.prepared.modules).map(wire));
    }
  }
});

test("an empty specialization index preserves untyped private bindings and source exports", async (t) => {
  const secret = (text) =>
    `module Secret (public) where\nprivateValue :: String\nprivateValue = "${text}"\npublic :: String\npublic = privateValue\n`;
  const entry = (text) =>
    `module Main (answer, label) where\nimport Secret (public)\nanswer :: String\nanswer = public\nlabel :: String\nlabel = "${text}"\n`;
  const f = setup(t, { Secret: secret("before"), Main: entry("first") });
  const compileUntypedPrivate = (text, changes = {}) => {
    f.compile({ Secret: secret(text), ...changes });
    const path = join(f.output, "Secret", "corefn.json");
    const json = JSON.parse(readFileSync(path, "utf8"));
    for (const name of ["privateValue", "public"]) {
      const binding = json.decls.find((binding) => binding.identifier === name);
      assert(binding, `fixture retains ${name}`);
      binding.annotation.type = null;
      binding.expression.annotation.type = null;
    }
    writeFileSync(path, JSON.stringify(json));
    f.stamp();
  };
  compileUntypedPrivate("before");
  const initial = await f.full();
  assert.equal(Map.size(initial.mono.instantiations), 0);
  const mod = array(initial.prepared.modules).find((mod) => mod.name === "Secret");
  assert.deepEqual(mod.exports, ["public"]);
  const binding = mod.decls.find((decl) => decl.value0.value1 === "privateValue").value0;
  assert(binding.value0.type instanceof Nothing);
  assert(binding.value2.value0.type instanceof Nothing);
  await f.publish(initial);
  compileUntypedPrivate("after");
  const candidate = await f.candidate();
  assert.deepEqual(Set.toUnfoldable(unfoldableArray)(candidate.reusable), ["Main"]);
  await oracle(candidate, await f.full());
  await f.publish(candidate);
  compileUntypedPrivate("after", { Main: entry("second") });
  const next = await f.candidate();
  assert.deepEqual(Set.toUnfoldable(unfoldableArray)(next.reusable), ["Secret"]);
  const header = array(next.prepared.modules).find((mod) => mod.name === "Secret");
  assert.deepEqual(header.exports, [], "inert parallel headers have already filtered exported bindings");
  assert.deepEqual(
    header.decls.map((bind) => bind.value0.value1),
    ["privateValue"],
  );
  assert(header.decls[0].value0.value0.type instanceof Nothing);
  assert(header.decls[0].value0.value2.value0.type instanceof Nothing);
  await oracle(next, await f.full());
});

test("a type-instantiation edit falls back, including same-interface Generic.ignore Int to String", async (t) => {
  const f = setup(t, { Poly: poly, Leaf: leaf("before"), Main: main });
  f.compile({});
  await f.publish(await f.full());
  f.compile({ Leaf: leaf("before", '"hello"') });
  const candidate = await f.candidate();
  assert.equal(Set.size(candidate.reusable), 0);
  assert(candidate.materialize instanceof Nothing);
  assert.deepEqual(array(candidate.prepared.modules).map(wire), array((await f.full()).prepared.modules).map(wire));
});

test("a dictionary body read blocks literal-only reuse", async (t) => {
  const dict = (n) => `module Dict (dict) where\ndict :: { method :: Int -> Int }\ndict = { method: \\_ -> ${n} }\n`;
  const apply =
    "module Apply (apply) where\napply :: forall a. { method :: a -> Int } -> a -> Int\napply d x = d.method x\n";
  const caller =
    "module Caller (answer) where\nimport Dict (dict)\nimport Apply (apply)\nanswer :: Int\nanswer = apply dict 1\n";
  const f = setup(t, { Dict: dict(1), Apply: apply, Caller: caller });
  f.compile({});
  const initial = await f.full();
  assert(Set.toUnfoldable(unfoldableArray)(initial.mono.bodyReads).includes("Dict.dict"));
  await f.publish(initial);
  f.compile({ Dict: dict(2) });
  const candidate = await f.candidate();
  assert.equal(Set.size(candidate.reusable), 0);
  assert(candidate.materialize instanceof Nothing);
});

test("a dictionary alias records its underlying body and rejects a changed scalar", async (t) => {
  const base = (n) => `module Base (dict) where\ndict :: { method :: Int -> Int }\ndict = { method: \\_ -> ${n} }\n`;
  const alias = "module Alias (dict) where\nimport Base as Base\ndict :: { method :: Int -> Int }\ndict = Base.dict\n";
  const apply =
    "module Apply (apply) where\napply :: forall a. { method :: a -> Int } -> a -> Int\napply d x = d.method x\n";
  const caller =
    "module Caller (answer) where\nimport Alias (dict)\nimport Apply (apply)\nanswer :: Int\nanswer = apply dict 1\n";
  const f = setup(t, { Base: base(1), Alias: alias, Apply: apply, Caller: caller });
  f.compile({});
  const initial = await f.full();
  const reads = Set.toUnfoldable(unfoldableArray)(initial.mono.bodyReads);
  assert(reads.includes("Alias.dict"), "dictionary resolution reads the alias");
  assert(reads.includes("Base.dict"), "dictionary resolution also reads its underlying body");
  await f.publish(initial);
  f.compile({ Base: base(2) });
  const candidate = await f.candidate();
  assert.equal(Set.size(candidate.reusable), 0);
  assert(candidate.materialize instanceof Nothing);
  const expected = await f.full();
  assert.deepEqual(array(candidate.prepared.modules).map(wire), array(expected.prepared.modules).map(wire));
  const provider = (cache) => wire(array(cache.prepared.modules).find((mod) => mod.name === "Apply"));
  assert.notEqual(
    provider(candidate),
    provider(initial),
    "the underlying dictionary scalar changes another module’s prepared specialization",
  );
});

test("a literal edit inside a specialized non-dictionary function reuses compact preparation", async (t) => {
  const dict = "module Dict (dict) where\ndict :: { tag :: String -> String }\ndict = { tag: \\s -> s }\n";
  const util = (msg) =>
    `module Util (formatVal) where\nformatVal :: forall a. { tag :: String -> a } -> String -> a\nformatVal d _ = d.tag "${msg}"\n`;
  const caller =
    'module Caller (answer) where\nimport Dict (dict)\nimport Util (formatVal)\nanswer :: String\nanswer = formatVal dict "x"\n';
  const f = setup(t, { Dict: dict, Util: util("before"), Caller: caller });
  f.compile({});
  const initial = await f.full();
  const reads = Set.toUnfoldable(unfoldableArray)(initial.mono.bodyReads);
  assert(!reads.includes("Util.formatVal"), "own specialized function should not pollute bodyReads");
  assert(reads.includes("Dict.dict"), "unfolded dictionary must still be recorded in bodyReads");
  await f.publish(initial);
  f.compile({ Util: util("after") });
  const candidate = await f.candidate();
  assert.equal(Set.size(candidate.reusable), 2, "Dict and Caller should be reused without full preparation");
  assert(candidate.materialize instanceof Just);
  await oracle(candidate, await f.full());
});

test("proof from a different committed generation is rejected", async (t) => {
  const f = setup(t, { Poly: poly, Leaf: leaf("before"), Main: main });
  f.compile({});
  await f.publish(await f.full());
  writeFileSync(
    join(f.stage, "prior", "manifest.json"),
    JSON.stringify({
      snapshot: { compiler: "compiler-test-v1", inputs: [{ name: "tast", kind: "tast", digest: "wrong-generation" }] },
    }),
  );
  f.compile({ Leaf: leaf("after") });
  assert.equal(Set.size((await f.candidate()).reusable), 0);
});

test("missing or corrupted own payload fails materialization without creating a placeholder hit", async (t) => {
  const f = setup(t, { Poly: poly, Leaf: leaf("before"), Main: main });
  f.compile({});
  await f.publish(await f.full());
  f.compile({ Leaf: leaf("after") });
  const candidate = await f.candidate();
  assert(candidate.materialize instanceof Just);
  const envelope = JSON.parse(
    readFileSync(join(f.output, ".gopurs-cache", "preparation-literals-v1", "proof.json"), "utf8"),
  );
  const proof = JSON.parse(envelope.payload),
    own = proof.payloads.find((value) => value.name === "Poly");
  assert(own);
  writeFileSync(join(f.output, ".gopurs-cache", "preparation-literals-v1", own.hash + ".json"), "{}");
  assert((await run(candidate.materialize.value0("Poly"))) instanceof Nothing);
});

test("literal length changes preserve static-argument source locations in prepared providers", async (t) => {
  const apply = "module Apply (apply) where\napply :: forall a. String -> (Int -> a) -> a\napply _ f = f 1\n";
  const helper = "module Helper (fun) where\nfun :: Int -> Int\nfun _ = 42\n";
  const caller = (text) =>
    `module Caller (answer) where\nimport Apply (apply)\nimport Helper (fun)\nanswer :: Int\nanswer = apply "${text}" fun\n`;
  const f = setup(t, { Apply: apply, Helper: helper, Caller: caller("x") });
  f.compile({});
  await f.publish(await f.full());
  f.compile({ Caller: caller("a much longer literal") });
  const candidate = await f.candidate(),
    expected = await f.full();
  if (candidate.materialize instanceof Just) await oracle(candidate, expected);
  else assert.deepEqual(array(candidate.prepared.modules).map(wire), array(expected.prepared.modules).map(wire));
});

test("a corrupted proof envelope falls back to complete preparation", async (t) => {
  const f = setup(t, { Poly: poly, Leaf: leaf("before"), Main: main });
  f.compile({});
  await f.publish(await f.full());
  const path = join(f.output, ".gopurs-cache", "preparation-literals-v1", "proof.json");
  const envelope = JSON.parse(readFileSync(path, "utf8"));
  envelope.payload = envelope.payload.replace("context-test-v1", "context-test-v2");
  writeFileSync(path, JSON.stringify(envelope));
  f.compile({ Leaf: leaf("after") });
  assert.equal(Set.size((await f.candidate()).reusable), 0);
});

test("an unchanged full build reuses verified proof payloads and repairs corruption", async (t) => {
  const f = setup(t, { Poly: poly, Leaf: leaf("before"), Main: main });
  f.compile({});
  const initial = await f.full();
  await f.publish(initial);
  const proofPath = join(f.output, ".gopurs-cache", "preparation-literals-v1", "proof.json");
  const proof = JSON.parse(JSON.parse(readFileSync(proofPath, "utf8")).payload);
  const own = proof.payloads.find((entry) => entry.name === "Poly");
  assert(own);
  const payload = join(f.output, ".gopurs-cache", "preparation-literals-v1", own.hash + ".json");
  const expected = readFileSync(payload, "utf8");
  utimesSync(payload, new Date(0), new Date(0));
  await f.publish(initial);
  assert.equal(statSync(payload).mtimeMs, 0, "valid unchanged payload is not re-encoded or rewritten");
  writeFileSync(payload, "{}");
  await f.publish(initial);
  assert.equal(readFileSync(payload, "utf8"), expected, "corruption is repaired even when the full TAST is unchanged");
});

async function recordTastReads(action) {
  const original = fs.readFile,
    reads = [];
  fs.readFile = function (path, ...args) {
    if (String(path).endsWith("/corefn.json")) reads.push(String(path).split("/").at(-2));
    return original.call(this, path, ...args);
  };
  syncBuiltinESMExports();
  try {
    return { value: await action(), reads };
  } finally {
    fs.readFile = original;
    syncBuiltinESMExports();
  }
}

test("compact loading reads only the changed TAST and materializes other sources on demand", async (t) => {
  const f = setup(t, { Poly: poly, Leaf: leaf("before"), Main: main });
  f.compile({});
  await f.publish(await f.full());
  f.compile({ Leaf: leaf("after") });
  const { value: candidate, reads } = await recordTastReads(f.candidate);
  assert(candidate.materialize instanceof Just);
  assert.deepEqual(reads, ["Leaf"]);
  const second = await recordTastReads(() => run(candidate.materialize.value0("Main")));
  assert(second.value instanceof Just);
  assert.deepEqual(second.reads, ["Main"]);
  const repeated = await recordTastReads(() => run(candidate.materialize.value0("Main")));
  assert(repeated.value instanceof Just);
  assert.deepEqual(repeated.reads, [], "already loaded TAST is shared across materializations");
  await oracle(candidate, await f.full());
});

test("dictionary aliases are resolved by demand replay with exact prepared output", async (t) => {
  const base = "module Base (dict) where\ndict :: { method :: Int -> Int }\ndict = { method: \\_ -> 42 }\n";
  const alias = "module Alias (dict) where\nimport Base as Base\ndict :: { method :: Int -> Int }\ndict = Base.dict\n";
  const apply =
    "module Apply (apply) where\napply :: forall a. { method :: a -> Int } -> a -> Int\napply d x = d.method x\n";
  const caller =
    "module Caller (answer) where\nimport Alias (dict)\nimport Apply (apply)\nanswer :: Int\nanswer = apply dict 1\n";
  const label = (text) => `module Label (label) where\nlabel :: String\nlabel = "${text}"\n`;
  const f = setup(t, { Base: base, Alias: alias, Apply: apply, Caller: caller, Label: label("before") });
  f.compile({});
  await f.publish(await f.full());
  f.compile({ Label: label("after") });
  const { value: candidate, reads } = await recordTastReads(f.candidate);
  assert.deepEqual(reads, ["Label"]);
  assert(candidate.materialize instanceof Just);
  const expected = await f.full();
  const fresh = await recordTastReads(() => run(candidate.materialize.value0("Apply")));
  assert(fresh.value instanceof Just);
  assert.equal(wire(fresh.value.value0), wire(array(expected.prepared.modules).find((mod) => mod.name === "Apply")));
  assert(fresh.reads.includes("Alias"), "missed alias lookup loads its owner");
  assert(fresh.reads.includes("Base"), "replay discovers and loads the underlying dictionary");
  await oracle(candidate, expected);
  const path = join(f.output, ".gopurs-cache", "preparation-literals-v1", "proof.json");
  const proof = JSON.parse(JSON.parse(readFileSync(path, "utf8")).payload);
  proof.bodyReads = proof.bodyReads.filter((name) => name !== "Alias.dict");
  const payload = JSON.stringify(proof);
  writeFileSync(path, JSON.stringify({ hash: Wire.hash(payload), payload }));
  const incomplete = await f.candidate();
  assert(incomplete.materialize instanceof Just);
  assert(
    (await run(incomplete.materialize.value0("Apply"))) instanceof Nothing,
    "a body lookup missing from the committed proof cannot be assumed absent",
  );
});

test("a corrupt projection falls back and a full publication repairs it", async (t) => {
  const f = setup(t, { Poly: poly, Leaf: leaf("before"), Main: main });
  f.compile({});
  const initial = await f.full();
  await f.publish(initial);
  const proofPath = join(f.output, ".gopurs-cache", "preparation-literals-v1", "proof.json");
  const proof = JSON.parse(JSON.parse(readFileSync(proofPath, "utf8")).payload);
  const projection = join(f.output, ".gopurs-cache", "preparation-literals-v1", proof.projection[0] + ".json");
  const exact = readFileSync(projection, "utf8");
  writeFileSync(projection, "{}");
  f.compile({ Leaf: leaf("after") });
  const fallback = await f.candidate();
  assert(fallback.materialize instanceof Nothing);
  f.compile({ Leaf: leaf("before") });
  await f.publish(initial);
  assert.equal(
    readFileSync(projection, "utf8"),
    exact,
    "the full path repairs the projection even with identical TAST",
  );
  f.compile({ Leaf: leaf("final") });
  await oracle(await f.candidate(), await f.full());
});

test("projection fragments reject missing, repeated, reordered, and incompatible manifests", async (t) => {
  const f = setup(t, { Poly: poly, Leaf: leaf("before"), Main: main });
  f.compile({});
  const initial = await f.full();
  await f.publish(initial);
  const directory = join(f.output, ".gopurs-cache", "preparation-literals-v1");
  const path = join(directory, "proof.json");
  const original = readFileSync(path, "utf8");
  const proof = JSON.parse(JSON.parse(original).payload);
  assert.equal(proof.schema, 9);
  assert.equal(proof.projection.length, 3);
  const first = join(directory, proof.projection[0] + ".json");
  const fragment = readFileSync(first, "utf8");
  const save = (value) => {
    const payload = JSON.stringify(value);
    writeFileSync(path, JSON.stringify({ hash: Wire.hash(payload), payload }));
  };
  f.compile({ Leaf: leaf("after") });
  rmSync(first);
  assert((await f.candidate()).materialize instanceof Nothing, "a missing private fragment forces full preparation");
  writeFileSync(first, fragment);
  for (const digests of [
    proof.projection.slice(1),
    [proof.projection[0], ...proof.projection.slice(0, -1)],
    proof.projection.toReversed(),
  ]) {
    save({ ...proof, projection: digests });
    assert(
      (await f.candidate()).materialize instanceof Nothing,
      "the manifest must describe every distinct fragment in original order",
    );
  }
  save({ ...proof, schema: 3 });
  assert((await f.candidate()).materialize instanceof Nothing, "older proof layouts take the full path");
  writeFileSync(path, original);
  await oracle(await f.candidate(), await f.full());
});

test("projection splitting preserves order and every metadata entry, rejecting overlapping tables", async (t) => {
  const sources = { Poly: poly, Leaf: leaf("before"), Main: main };
  for (let i = 0; i < 6; i++)
    sources[`Extra${i}`] = `module Extra${i} (label) where\nlabel :: String\nlabel = "${i}"\n`;
  const f = setup(t, sources);
  f.compile({});
  const initial = await f.full();
  const value = {
    modules: initial.prepared.modules,
    metadata: { ...initial.prepared.metadata, sharedRecords: keysOf(["nested-product-a", "nested-product-b"]) },
    interfaces: initial.sourceInterfaces,
    mainModules: ["Main", "Extra0"],
  };
  const fragments = Projection.split(value);
  assert.equal(fragments.length, 8);
  const merged = Projection.merge(fragments);
  assert(merged instanceof Just);
  assert.deepEqual(
    array(merged.value0.modules).map((mod) => mod.name),
    array(value.modules).map((mod) => mod.name),
  );
  assert.deepEqual(metadataEntries(merged.value0.metadata), metadataEntries(value.metadata));
  assert.deepEqual(merged.value0.mainModules, value.mainModules);
  for (const count of [0, 1, 7, 8, 9]) {
    const modules = array(value.modules)
      .slice(0, count)
      .reduceRight((tail, head) => new Cons(head, tail), Nil.value);
    const parts = Projection.split({ ...value, modules });
    assert.equal(parts.length, Math.max(1, Math.min(8, count)));
    const restored = Projection.merge(parts);
    assert(restored instanceof Just);
    assert.deepEqual(array(restored.value0.modules), array(modules));
    assert.deepEqual(metadataEntries(restored.value0.metadata), metadataEntries(value.metadata));
  }
  for (const field of Object.keys(value.metadata)) {
    const donor = fragments.findIndex(
      (fragment) =>
        Map.size(
          field === "globalTypes"
            ? LookupTable.completeOrFail(fragment.value.metadata[field])
            : fragment.value.metadata[field],
        ) > 0,
    );
    if (donor < 0) continue;
    const recipient = (donor + 1) % fragments.length;
    const overlap = fragments.map((fragment, index) =>
      index !== recipient
        ? fragment
        : {
            ...fragment,
            value: {
              ...fragment.value,
              metadata: { ...fragment.value.metadata, [field]: fragments[donor].value.metadata[field] },
            },
          },
    );
    assert(Projection.merge(overlap) instanceof Nothing, `duplicate ${field} keys cannot disappear during union`);
  }
  const setOverlap = fragments.map((fragment, index) =>
    index > 1
      ? fragment
      : {
          ...fragment,
          value: { ...fragment.value, metadata: { ...fragment.value.metadata, enumAdts: Set.singleton("SharedEnum") } },
        },
  );
  assert(Projection.merge(setOverlap) instanceof Nothing, "overlapping set entries are rejected");
  const interfaceOverlap = fragments.map((fragment, index) =>
    index > 1
      ? fragment
      : { ...fragment, value: { ...fragment.value, interfaces: Map.singleton("Shared")("interface-hash") } },
  );
  assert(Projection.merge(interfaceOverlap) instanceof Nothing, "overlapping source interfaces are rejected");
  await f.publish(initial);
  f.compile({ Leaf: leaf("after") });
  const expected = await f.full();
  for (const jobs of [1, 8]) {
    const candidate = await f.candidate(jobs);
    assert(candidate.materialize instanceof Just);
    await oracle(candidate, expected);
  }
});

test("demand replay preserves proved missing bindings and absent owners", async (t) => {
  for (const owner of ["Base", "Absent"]) {
    const label = (text) => `module Label (label) where\nlabel :: String\nlabel = "${text}"\n`;
    const f = setup(t, {
      Base: "module Base (dict) where\ndict :: { method :: Int -> Int }\ndict = { method: \\_ -> 42 }\n",
      Alias: "module Alias (dict) where\nimport Base as Base\ndict :: { method :: Int -> Int }\ndict = Base.dict\n",
      Apply:
        "module Apply (apply) where\napply :: forall a. { method :: a -> Int } -> a -> Int\napply d x = d.method x\n",
      Caller:
        "module Caller (answer) where\nimport Alias (dict)\nimport Apply (apply)\nanswer :: Int\nanswer = apply dict 1\n",
      Label: label("before"),
    });
    const compileMissing = (text) => {
      f.compile({ Label: label(text) });
      const path = join(f.output, "Alias", "corefn.json");
      const source = JSON.parse(readFileSync(path, "utf8"));
      const target = source.decls.find((binding) => binding.identifier === "dict").expression.value;
      target.moduleName = [owner];
      target.identifier = "missing";
      writeFileSync(path, JSON.stringify(source));
      f.stamp();
    };
    compileMissing("before");
    const initial = await f.full();
    assert(Set.toUnfoldable(unfoldableArray)(initial.mono.bodyReads).includes(`${owner}.missing`));
    await f.publish(initial);
    compileMissing("after");
    const candidate = await f.candidate();
    assert(candidate.materialize instanceof Just);
    const fresh = await recordTastReads(() => run(candidate.materialize.value0("Apply")));
    assert(fresh.value instanceof Just);
    assert.equal(fresh.reads.filter((name) => name === owner).length, owner === "Base" ? 1 : 0);
    await oracle(candidate, await f.full());
  }
});

const keysOf = (keys) => Set.fromFoldable(F.foldableArray)(ordString)(keys);
const readState = (f) =>
  JSON.parse(
    JSON.parse(readFileSync(join(f.output, ".gopurs-cache/preparation-literals-v1/proof.json"), "utf8")).payload,
  );
const globalWire = (table) => Wire.write(LookupTable.codecLookupTable(Wire.codecExprType))(table)();

test("projection capsules are proof-anchored, retain exact metadata and survive an intervening full oracle", async (t) => {
  const f = setup(t, { Poly: poly, Leaf: leaf("first"), Main: main });
  f.compile({});
  await f.publish(await f.full());
  assert.equal(readState(f).capsule, null, "full preparation does not precompute a capsule");
  f.compile({ Leaf: leaf("second") });
  const first = await f.candidate(8);
  assert(first.metadataCoverage instanceof Nothing);
  first.prepared.metadataDemands.value0(keysOf(["Leaf.value", "Known.absent"]))();
  await f.publish(first);
  const primed = readState(f);
  assert.equal(primed.schema, 9);
  assert.equal(primed.capsule.length, primed.projection.length);
  assert.equal(new globalThis.Set(primed.capsule).size, primed.capsule.length);
  const complete = await f.full();
  await f.publish(complete);
  assert.deepEqual(readState(f).capsule, primed.capsule, "full carry preserves already validated capsule references");
  f.compile({ Leaf: leaf("third") });
  const steady = await f.candidate(8),
    expected = await f.full();
  assert(steady.metadataCoverage instanceof Just);
  assert.deepEqual(Set.toUnfoldable(unfoldableArray)(steady.metadataCoverage.value0), ["Known.absent", "Leaf.value"]);
  assert.deepEqual(LookupTable.lookup("Known.absent")(steady.prepared.metadata.globalTypes), Nothing.value);
  assert.deepEqual(
    LookupTable.lookup("Leaf.value")(steady.prepared.metadata.globalTypes),
    LookupTable.lookup("Leaf.value")(expected.prepared.metadata.globalTypes),
  );
  for (const key of ["Poly.ignore", "New.absent"]) {
    assert.deepEqual(
      LookupTable.lookup(key)(steady.prepared.metadata.globalTypes),
      LookupTable.lookup(key)(expected.prepared.metadata.globalTypes),
      "uncovered lookup uses the complete table: " + key,
    );
  }
  assert.equal(
    globalWire(steady.prepared.metadata.globalTypes),
    globalWire(expected.prepared.metadata.globalTypes),
    "opaque encoding forces exact complete types",
  );
  await oracle(steady, expected);
  steady.prepared.metadataDemands.value0(keysOf(["Poly.ignore", "New.absent"]))();
  await f.publish(steady);
  assert.notDeepEqual(readState(f).capsule, primed.capsule, "new demands expand the persisted capsule");
  f.compile({ Leaf: leaf("fourth") });
  const expanded = await f.candidate();
  assert.deepEqual(Set.toUnfoldable(unfoldableArray)(expanded.metadataCoverage.value0), [
    "Known.absent",
    "Leaf.value",
    "New.absent",
    "Poly.ignore",
  ]);
});

test("a capsule remains lazy for covered answers and preserves disjoint fragments and every metadata table", async (t) => {
  const f = setup(t, { Poly: poly, Leaf: leaf("first"), Main: main });
  f.compile({});
  const full = await f.full();
  const projection = {
    modules: full.prepared.modules,
    metadata: { ...full.prepared.metadata, sharedRecords: keysOf(["nested-product-a", "nested-product-b"]) },
    interfaces: Map.empty,
    mainModules: ["Main"],
  };
  const coverage = keysOf(["Leaf.value", "Known.absent"]);
  const fragments = Capsule.create(coverage)(projection);
  let forced = 0;
  const delayed = Lazy.defer((_) => {
    forced++;
    return new Right(LookupTable.completeOrFail(full.prepared.metadata.globalTypes));
  });
  const opened = Capsule.open(fragments)(delayed);
  assert(opened instanceof Just);
  const table = opened.value0.projection.metadata.globalTypes;
  assert(LookupTable.lookup("Leaf.value")(table) instanceof Just);
  assert(LookupTable.lookup("Known.absent")(table) instanceof Nothing);
  assert.equal(forced, 0, "covered presence and absence do not decode complete metadata");
  assert(LookupTable.lookup("Poly.ignore")(table) instanceof Just);
  assert(LookupTable.lookup("Uncovered.absent")(table) instanceof Nothing);
  assert.equal(forced, 1, "all uncovered requests share the complete decoder");
  assert.deepEqual(metadataEntries(opened.value0.projection.metadata), metadataEntries(projection.metadata));
  assert.deepEqual(array(opened.value0.projection.modules), array(projection.modules));
  assert.deepEqual(opened.value0.projection.mainModules, ["Main"]);
  for (const mutation of [
    fragments.slice(1),
    fragments.toReversed(),
    fragments.map((fragment, i) => (i ? fragment : { ...fragment, schema: fragment.schema + 1 })),
  ]) {
    assert(Capsule.open(mutation)(delayed) instanceof Nothing);
  }
  const overlap = fragments.map((fragment, i) => (i > 1 ? fragment : { ...fragment, coverage: keysOf(["same"]) }));
  assert(Capsule.open(overlap)(delayed) instanceof Nothing, "duplicate coverage cannot disappear during union");
  const outside = fragments.map((fragment, i) =>
    i
      ? fragment
      : { ...fragment, values: Map.singleton("Outside.coverage")(LookupTable.lookup("Leaf.value")(table).value0) },
  );
  assert(Capsule.open(outside)(delayed) instanceof Nothing, "values outside coverage are invalid");
});

test("missing or corrupt optional capsules load complete local fragments and are repaired without global TAST loading", async (t) => {
  const f = setup(t, { Poly: poly, Leaf: leaf("first"), Main: main });
  f.compile({});
  await f.publish(await f.full());
  f.compile({ Leaf: leaf("second") });
  const first = await f.candidate();
  first.prepared.metadataDemands.value0(keysOf(["Leaf.value"]))();
  await f.publish(first);
  for (const kind of ["missing", "corrupt"]) {
    const state = readState(f),
      path = join(f.output, ".gopurs-cache/preparation-literals-v1", state.capsule[0] + ".json");
    if (kind === "missing") rmSync(path);
    else writeFileSync(path, "{}");
    f.compile({ Leaf: leaf(kind) });
    const observed = await recordTastReads(() => f.candidate(8));
    const candidate = observed.value;
    assert(candidate.materialize instanceof Just, "capsule failure uses the verified full projection locally");
    assert(candidate.metadataCoverage instanceof Nothing);
    assert.deepEqual(observed.reads, ["Leaf"], "unchanged TAST owners remain unloaded");
    await oracle(candidate, await f.full());
    candidate.prepared.metadataDemands.value0(keysOf(["Leaf.value"]))();
    await f.publish(candidate);
    const repaired = readState(f);
    assert.equal(
      Wire.hash(
        readFileSync(join(f.output, ".gopurs-cache/preparation-literals-v1", repaired.capsule[0] + ".json"), "utf8"),
      ),
      repaired.capsule[0],
    );
  }
});

test("capsule encoders preserve proof references at jobs 1/8 and publish nothing on encoding failure", async (t) => {
  const f = setup(t, { Poly: poly, Leaf: leaf("first"), Main: main });
  f.compile({});
  await f.publish(await f.full());
  const directory = join(f.output, ".gopurs-cache/preparation-literals-v1");
  const proofPath = join(directory, "proof.json");
  const previous = readFileSync(proofPath, "utf8");
  const inventory = () => fs.readdirSync(directory).sort();
  const initialObjects = inventory();
  f.compile({ Leaf: leaf("second") });
  const candidate = await f.candidate(8);
  candidate.prepared.metadataDemands.value0(keysOf(["Leaf.value", "Known.absent"]))();
  const source = candidate.metadataProjection.value0;
  let calls = 0;
  const faulty = {
    ...source,
    modules: array(source.modules)
      .map((mod, i) =>
        i === 1
          ? {
              ...mod,
              get path() {
                calls++;
                throw new Error("injected capsule Wire failure");
              },
            }
          : mod,
      )
      .reduceRight((tail, head) => new Cons(head, tail), Nil.value),
  };
  for (const jobs of [1, 8]) {
    await f.publish({ ...candidate, metadataProjection: new Just(faulty) }, jobs);
    assert.equal(readFileSync(proofPath, "utf8"), previous, "failed encoders cannot publish a new proof");
    assert.deepEqual(inventory(), initialObjects, "no object is written before all encoders join");
  }
  assert.equal(calls, 2, "both configurations exercised Wire failure");
  await f.publish(candidate, 1);
  const sequential = readState(f);
  const bytes = sequential.capsule.map((hash) => readFileSync(join(directory, hash + ".json"), "utf8"));
  writeFileSync(proofPath, previous);
  await f.publish(candidate, 8);
  assert.deepEqual(readState(f), sequential, "worker count does not change proof or reference order");
  assert.deepEqual(
    readState(f).capsule.map((hash) => readFileSync(join(directory, hash + ".json"), "utf8")),
    bytes,
  );
});

test("speculative projection requires the exact accepted proof envelope and session identity", async (t) => {
  const f = setup(t, { Poly: poly, Leaf: leaf("before"), Main: main });
  f.compile({});
  await f.publish(await f.full());
  const directory = join(f.output, ".gopurs-cache/preparation-literals-v1");
  const proofPath = join(directory, "proof.json");
  const envelope = JSON.parse(readFileSync(proofPath, "utf8"));
  const proof = JSON.parse(envelope.payload);
  const pending = await run(
    Persistent.preloadProjection(8)(Map.empty)(
      JSON.stringify({ root: f.session.root, cacheRoot: f.session.cacheRoot, context: f.session.context }),
    ),
  );
  assert(pending instanceof Just);
  f.compile({ Leaf: leaf("after") });
  const candidate = (preload) =>
    run(Persistent.preparePersistentWithProjection(preload)(f.session)(8)(Nothing.value)(Map.empty));
  const expected = await f.full();
  // Removing a fragment establishes whether the decoded projection was reused.
  const path = join(directory, proof.projection[0] + ".json");
  const bytes = readFileSync(path);
  rmSync(path);
  await oracle(await candidate(pending), expected);
  for (const altered of [
    { ...pending.value0, root: pending.value0.root + "/other" },
    { ...pending.value0, cacheRoot: pending.value0.cacheRoot + "/other" },
    { ...pending.value0, context: "another-context" },
    { ...pending.value0, count: pending.value0.count + 1 },
  ])
    assert.equal(Set.size((await candidate(new Just(altered))).reusable), 0);
  const payload = JSON.stringify(proof, null, 1);
  assert.notEqual(Wire.hash(payload), envelope.hash);
  writeFileSync(proofPath, JSON.stringify({ hash: Wire.hash(payload), payload }));
  assert.equal(
    Set.size((await candidate(pending)).reusable),
    0,
    "equivalent JSON with a new envelope hash rejects the old decoded result",
  );
  writeFileSync(path, bytes);
  await oracle(await candidate(pending), expected);
  assert((await run(Persistent.preloadProjection(8)(Map.empty)("not json"))) instanceof Nothing);
  assert(
    (await run(
      Persistent.preloadProjection(8)(Map.empty)(
        JSON.stringify({ root: f.session.root, cacheRoot: f.session.cacheRoot, context: "wrong" }),
      ),
    )) instanceof Nothing,
  );
});

test("Release structural edit (Case 4A: private helper without new specializations) reuses unchanged modules across back-to-back edits", async (t) => {
  const f = setup(t, { Poly: poly, Leaf: leaf("before"), Main: main });
  f.compile({});
  await f.publish(await f.full());
  const withPrivate = (text, helperVal) => `module Leaf (value, number) where
import Poly (ignore)
privateHelper :: Int -> Int
privateHelper _ = ${helperVal}
value :: String
value = "${text}"
number :: Int
number = ignore (privateHelper 1)
`;
  f.compile({ Leaf: withPrivate("edit1", 10) });
  const first = await f.candidate();
  assert(first.materialize instanceof Just, "structural private decl hits Case 4A");
  assert.deepEqual(Set.toUnfoldable(unfoldableArray)(first.reusable).sort(), ["Main", "Poly"]);
  await oracle(first, await f.full());
  await f.publish(first);
  f.compile({ Leaf: withPrivate("edit2", 20) });
  const second = await f.candidate();
  assert(second.materialize instanceof Just, "second consecutive structural edit stays on compact preparation");
  assert.deepEqual(Set.toUnfoldable(unfoldableArray)(second.reusable).sort(), ["Main", "Poly"]);
  await oracle(second, await f.full());
});

test("Release delta monomorphization (Case 4B: new polymorphic call) specializes only affected owners and keeps unrelated modules reusable", async (t) => {
  const polyPair = "module Poly (ignore) where\nignore :: forall a. a -> Int\nignore _ = 1\n";
  const leafBase =
    'module Leaf (value, number) where\nimport Poly (ignore)\nvalue :: String\nvalue = "a"\nnumber :: Int\nnumber = ignore 1\n';
  const leafWithNewSpec = `module Leaf (value, number) where
import Poly (ignore)
extraSpec :: Int
extraSpec = ignore "new-string-specialization"
value :: String
value = "a"
number :: Int
number = ignore 1
`;
  const unrelated = 'module Unrelated (tag) where\ntag :: String\ntag = "steady"\n';
  const f = setup(t, { Poly: polyPair, Leaf: leafBase, Main: main, Unrelated: unrelated });
  f.compile({});
  await f.publish(await f.full());
  f.compile({ Leaf: leafWithNewSpec });
  const delta = await f.candidate();
  assert(delta.materialize instanceof Just, "adding a brand-new specialization uses delta monomorphization");
  assert.deepEqual(Set.toUnfoldable(unfoldableArray)(delta.reusable).sort(), ["Main", "Unrelated"]);
  const expected = await f.full();
  assert.equal(delta.prepared.metadataUnchanged, true);
  assert.deepEqual(metadataEntries(delta.prepared.metadata), metadataEntries(expected.prepared.metadata));
  for (const mod of array(expected.prepared.modules)) {
    const result = await run(delta.materialize.value0(mod.name));
    assert(result instanceof Just, "delta materialization must succeed: " + mod.name);
    assert.equal(wire(result.value0), wire(mod), "delta prepared module equals full: " + mod.name);
  }
  await f.publish(delta);
  // A subsequent edit to Unrelated still sees Poly's updated payload and reuses Leaf + Poly + Main.
  f.compile({
    Unrelated: 'module Unrelated (tag) where\nhelper :: String\nhelper = "v2"\ntag :: String\ntag = helper\n',
  });
  const next = await f.candidate();
  assert(next.materialize instanceof Just, "subsequent edit after Case 4B reuses updated proof/payloads");
  assert.deepEqual(Set.toUnfoldable(unfoldableArray)(next.reusable).sort(), ["Leaf", "Main", "Poly"]);
  await oracle(next, await f.full());
});

for (const devMode of [false, true])
  test(`${devMode ? "Dev" : "Release"} unimported leaf export and import addition stays on compact preparation while imported export change falls back`, async (t) => {
    const polyBase = "module Poly (ignore) where\nignore :: forall a. a -> Int\nignore _ = 1\n";
    const helperBase = "module Helper (bump) where\nbump :: Int -> Int\nbump x = x\n";
    const leafBase =
      'module Leaf (value, count) where\nimport Poly (ignore)\nvalue :: String\nvalue = "v1"\ncount :: Int\ncount = ignore 1\n';
    const mainBase = "module Main where\nimport Leaf (value)\nmain :: String\nmain = value\n";
    const mainWithExtraExportAndImport =
      "module Main where\nimport Helper (bump)\nimport Leaf (value)\nmain :: String\nmain = value\nextraProbe :: Int -> Int\nextraProbe x = bump x\n";
    const f = setup(t, { Poly: polyBase, Helper: helperBase, Leaf: leafBase, Main: mainBase }, devMode);
    f.compile({});
    await f.publish(await f.full());
    f.compile({ Main: mainWithExtraExportAndImport });
    const delta = await f.candidate();
    assert(
      delta.materialize instanceof Just,
      "adding an export + earlier import to unimported Main uses compact structural delta",
    );
    assert.deepEqual(Set.toUnfoldable(unfoldableArray)(delta.reusable).sort(), ["Helper", "Leaf", "Poly"]);
    await oracle(delta, await f.full());
    await f.publish(delta);
    // Adding an export to imported Leaf must still reject compact preparation.
    f.compile({
      Leaf: 'module Leaf (value, count, extra) where\nimport Poly (ignore)\nvalue :: String\nvalue = "v1"\ncount :: Int\ncount = ignore 1\nextra :: Int\nextra = 1\n',
    });
    const fallback = await f.candidate();
    assert(fallback.materialize instanceof Nothing, "export change on imported Leaf must still fall back");
  });

for (const devMode of [false, true])
  test(`${devMode ? "Dev" : "Release"} structural delta publishes projectionDeltas without rewriting base fragments or capsule and rejects tampered deltas`, async (t) => {
    const f = setup(t, { Poly: poly, Leaf: leaf("v1"), Main: main }, devMode);
    const readProofState = () =>
      JSON.parse(
        JSON.parse(readFileSync(join(f.session.cacheRoot, "preparation-literals-v1/proof.json"), "utf8")).payload,
      );
    f.compile({});
    await f.publish(await f.full());
    const baseState = readProofState();
    assert.deepEqual(baseState.projectionDeltas, []);
    // Prime capsule with a literal edit
    f.compile({ Leaf: leaf("v2") });
    const lit = await f.candidate(8);
    lit.prepared.metadataDemands.value0(keysOf(["Leaf.value"]))();
    await f.publish(lit);
    const primed = readProofState();
    assert(Array.isArray(primed.capsule) && primed.capsule.length > 0, "capsule primed");

    // Structural edit on unimported Main adds an export without touching base fragments or capsule
    f.compile({ Main: main + "\nextraDelta :: Int -> Int\nextraDelta x = x\n" });
    const struct1 = await f.candidate(8);
    assert(struct1.materialize instanceof Just);
    struct1.prepared.metadataDemands.value0(keysOf(["Main.extraDelta"]))();
    await f.publish(struct1);
    const afterStruct1 = readProofState();
    assert.deepEqual(afterStruct1.projection, primed.projection, "base projection fragments are untouched");
    assert.deepEqual(
      afterStruct1.capsule,
      primed.capsule,
      "base capsule is untouched when only delta owner is demanded",
    );
    assert.equal(afterStruct1.projectionDeltas.length, 1);
    assert.equal(afterStruct1.projectionDeltas[0].name, "Main");

    // Back-to-back structural edit on Main replaces its delta entry in place (stays length 1)
    f.compile({
      Main: main + "\nextraDelta :: Int -> Int\nextraDelta x = x\nextraDelta2 :: Int -> Int\nextraDelta2 x = x\n",
    });
    const struct2 = await f.candidate(8);
    assert(struct2.materialize instanceof Just);
    await oracle(struct2, await f.full());
    await f.publish(struct2);
    const afterStruct2 = readProofState();
    assert.deepEqual(afterStruct2.projection, primed.projection);
    assert.equal(afterStruct2.projectionDeltas.length, 1);

    // Tampering with the delta object must force fallback to full preparation
    const deltaPath = join(
      f.session.cacheRoot,
      "preparation-literals-v1",
      afterStruct2.projectionDeltas[0].hash + ".json",
    );
    const savedDelta = readFileSync(deltaPath, "utf8");
    writeFileSync(deltaPath, "{}");
    f.compile({
      Main: main + "\nextraDelta :: Int -> Int\nextraDelta x = x\nextraDelta3 :: Int -> Int\nextraDelta3 x = x\n",
    });
    assert((await f.candidate(8)).materialize instanceof Nothing, "corrupt projection delta forces full preparation");
    writeFileSync(deltaPath, savedDelta);
    const recovered = await f.candidate(8);
    assert(recovered.materialize instanceof Just);
    await oracle(recovered, await f.full());
  });

test("Release --main with post-mono Purlog pruning keeps structural entry edits (including back-edge callbacks) on compact preparation and falls back soundly", async (t) => {
  const polyMod = `module Poly (ignore, applyCb) where
ignore :: forall a. a -> Int
ignore _ = 42
applyCb :: forall a b. (a -> b) -> a -> b
applyCb f x = f x
`;
  const unusedMod = `module Unused (deadExport) where
deadExport :: Int
deadExport = 999
`;
  const leafMod = `module Leaf (usedVal, unusedExport) where
import Poly (ignore)
usedVal :: Int
usedVal = ignore 1
unusedExport :: Int
unusedExport = 7
`;
  const mainWith = (extra = "", body = "applyCb localCb usedVal") => `module Main where
import Leaf (usedVal)
import Poly (applyCb)
localCb :: Int -> Int
localCb n = n
main :: Int
main = ${body}
${extra}`;
  const f = setup(t, { Poly: polyMod, Unused: unusedMod, Leaf: leafMod, Main: mainWith() }, false);
  const declDce = new Just({
    mainModule: "Main",
    planFfi: () => Applicative.pure(Aff.applicativeAff)([]),
  });
  const fullPruned = () =>
    run(
      Prepare.prepareModulesWithOptionsForProfile(false)(declDce)(Nothing.value)(f.output)(f.session.count)(2)(
        new Just("Main"),
      )(Map.empty),
    );
  const candidatePruned = (jobs = 2) =>
    run(
      Persistent.preparePersistentWithResidentForProfile(false)(declDce)(Nothing.value)(Nothing.value)(f.session)(jobs)(
        new Just("Main"),
      )(Map.empty),
    );

  f.compile({});
  const initial = await fullPruned();
  assert(initial.postMonoLiveDecls instanceof Just, "polymorphic --main build runs post-mono Purlog pruning");
  assert(initial.postMonoEntryRoots instanceof Just);
  await f.publish(initial, 2);

  // Appending an unused exported top-level binding to Main must stay on the
  // projected fast path and match full preparation byte-for-byte.
  f.compile({ Main: mainWith("benchMarker :: Int\nbenchMarker = 1\n") });
  const struct1 = await candidatePruned(2);
  assert(struct1.materialize instanceof Just, "unused exported decl in --main stays on compact structural path");
  assert(struct1.postMonoLiveDecls instanceof Just, "compact structural path preserves postMonoLiveDecls");
  assert.deepEqual(Set.toUnfoldable(unfoldableArray)(struct1.reusable).sort(), ["Leaf", "Poly", "Unused"]);
  await oracle(struct1, await fullPruned());
  await f.publish(struct1, 2);

  // Back-to-back unused exported decl edit stays on the compact projected path.
  f.compile({
    Main: mainWith('benchMarker :: Int\nbenchMarker = 1\nbenchMarker2 :: String\nbenchMarker2 = "ok"\n'),
  });
  const struct2 = await candidatePruned(2);
  assert(struct2.materialize instanceof Just, "second consecutive unused export stays on compact structural path");
  assert.deepEqual(Set.toUnfoldable(unfoldableArray)(struct2.reusable).sort(), ["Leaf", "Poly", "Unused"]);
  await oracle(struct2, await fullPruned());
  await f.publish(struct2, 2);

  // Soundness: introducing a brand-new polymorphic specialization (Case 4B
  // under post-mono pruning) must fall back to full preparation cleanly.
  f.compile({
    Main: `module Main where
import Leaf (usedVal)
import Poly (applyCb, ignore)
localCb :: Int -> Int
localCb n = n
main :: Int
main = applyCb localCb (ignore "new-spec")
`,
  });
  const fallbackSpec = await candidatePruned(2);
  assert(fallbackSpec.materialize instanceof Nothing, "new specialization under post-mono pruning falls back");
  assert.deepEqual(
    array(fallbackSpec.prepared.modules).map(wire),
    array((await fullPruned()).prepared.modules).map(wire),
  );
  await f.publish(fallbackSpec, 2);

  // Soundness: newly calling a previously-pruned external declaration must
  // also fall back and match full preparation byte-for-byte.
  f.compile({
    Main: `module Main where
import Leaf (unusedExport, usedVal)
import Poly (applyCb)
localCb :: Int -> Int
localCb n = n
main :: Int
main = applyCb localCb unusedExport
`,
  });
  const fallbackRevived = await candidatePruned(2);
  assert(fallbackRevived.materialize instanceof Nothing, "reviving a pruned external decl falls back");
  assert.deepEqual(
    array(fallbackRevived.prepared.modules).map(wire),
    array((await fullPruned()).prepared.modules).map(wire),
  );
});

test("CLI --release --main early-cutoff preserves zero downstream re-optimization on compact path and full-prepare fallback with identical Go output and runtime", async (t) => {
  const workspace = createWorkspace();
  t.after(() => rmSync(workspace, { recursive: true, force: true }));
  const srcRoot = join(workspace, "fixture-src");
  mkdirSync(srcRoot, { recursive: true });
  const mainSource = (extra = "") => `module Main where

import Prelude
import Effect (Effect)
import Effect.Console (log)
import PolyHelper (applyTwice, pickFirst)
import UtilWorker (computeScore)

localBump :: Int -> Int
localBump n = n + 1

main :: Effect Unit
main = do
  let a = computeScore 10
  let b = applyTwice localBump a
  let c = pickFirst b "ignored"
  log (show c)
${extra}`;
  const polyHelper = `module PolyHelper (applyTwice, pickFirst, deadPoly) where

applyTwice :: forall a. (a -> a) -> a -> a
applyTwice f x = f (f x)

pickFirst :: forall a b. a -> b -> a
pickFirst x _ = x

deadPoly :: forall a. a -> a
deadPoly x = x
`;
  const utilWorker = `module UtilWorker (computeScore, unusedWorker) where

import Prelude
import PolyHelper (pickFirst)

computeScore :: Int -> Int
computeScore n = pickFirst (n * 3 + 5) 0

unusedWorker :: Int -> Int
unusedWorker x = x + 100
`;
  writeFileSync(join(srcRoot, "Main.purs"), mainSource());
  const fixture = prepareFixture(root, workspace, join(srcRoot, "Main.purs"), 0, corePackages(root));
  const dir = fixture.directory;
  const output = join(dir, "output");
  writeFileSync(join(dir, "src", "PolyHelper.purs"), polyHelper);
  writeFileSync(join(dir, "src", "UtilWorker.purs"), utilWorker);

  const env = {
    ...process.env,
    GOWORK: "off",
    GOPURS_JS: "1",
    GOPURS_DAEMON: "0",
    GOPURS_BUILD_MANIFEST: "1",
    GOPURS_GO_PACKAGES: "0",
    GOPURS_PREPARE_JOBS: "2",
    GOPURS_PBO_JOBS: "2",
    GOPURS_EMIT_JOBS: "2",
    GOPURS_VERBOSE: "1",
    PATH: join(root, "node_modules/.bin") + delimiter + process.env.PATH,
  };
  for (const key of ["GOPURS_ALLOC_PROFILE", "GOPURS_FORCE_BUILD", "GOPURS_COMPILER_SNAPSHOT", "PPROF"])
    delete env[key];

  const compiler = join(root, "bin/gopurs");
  const runCompile = (extraArgs = [], extraEnv = {}) => {
    const res = spawnSync(compiler, ["--release", "--main", "Main", ...extraArgs], {
      cwd: dir,
      env: { ...env, ...extraEnv },
      encoding: "utf8",
      timeout: 120000,
      maxBuffer: 32 * 1024 * 1024,
    });
    assert.ifError(res.error);
    assert.equal(res.status, 0, `${res.stdout}\n${res.stderr}`);
    return res;
  };
  const hashGoTree = (outDir) => {
    const files = {};
    const visit = (cur, prefix = "") => {
      for (const entry of readdirSync(cur, { withFileTypes: true })) {
        if (entry.name.startsWith(".")) continue;
        const p = join(cur, entry.name);
        const rel = prefix + entry.name;
        if (entry.isDirectory()) visit(p, rel + "/");
        else if (rel.endsWith(".go") || rel.endsWith(".s")) {
          files[rel] = createHash("sha256").update(readFileSync(p)).digest("hex");
        }
      }
    };
    visit(outDir);
    return files;
  };
  const buildAndRunGo = (outDir, binName) => {
    const bin = join(workspace, binName);
    const b = spawnSync("go", ["build", "-trimpath", "-o", bin, "./Main/main/main.go"], {
      cwd: outDir,
      env,
      encoding: "utf8",
      timeout: 120000,
    });
    assert.ifError(b.error);
    assert.equal(b.status, 0, `${b.stdout}\n${b.stderr}`);
    const r = spawnSync(bin, [], { cwd: outDir, env, encoding: "utf8", timeout: 30000 });
    assert.ifError(r.error);
    assert.equal(r.status, 0, `${r.stdout}\n${r.stderr}`);
    return r.stdout.trim();
  };

  // 1. Cold --release --main Main build (must exercise post-mono tree-shake).
  emitTypedCorefn(root, dir, env, { fetch: true });
  const cold = runCompile();
  assert.match(cold.stderr, /post-mono tree-shake \(purlog\):/, "cold build exercises post-mono Purlog pruning");
  const coldOut = buildAndRunGo(output, "app-cold");
  assert.equal(coldOut, "37");

  // 2. Append unused exported binding to Main.purs -> must hit compact projected
  //    fast path with zero tree-shake/post-mono rerun and only 1 optimized module.
  writeFileSync(join(dir, "src", "Main.purs"), mainSource("\nbenchMarker :: Int\nbenchMarker = 1\n"));
  emitTypedCorefn(root, dir, env, { fetch: false });
  const incCompact = runCompile();
  assert.match(incCompact.stderr, /compact preparation: \d+ modules proven reusable/, "hits compact projected path");
  assert.doesNotMatch(incCompact.stderr, /tree-shake \(purlog\):/, "skips full pre-mono tree-shake");
  assert.doesNotMatch(incCompact.stderr, /post-mono tree-shake \(purlog\):/, "skips full post-mono tree-shake");
  const compactStats = incCompact.stderr.match(
    /module cache: optimized=(\d+), reused=(\d+), emitted=(\d+), restored=(\d+)/,
  );
  assert(compactStats, `expected module cache stats in stderr:\n${incCompact.stderr}`);
  assert.equal(Number(compactStats[1]), 1, "only Main is re-optimized on compact structural path");
  assert(Number(compactStats[2]) > 0, "all unchanged downstream modules are reused");
  assert(
    Number(compactStats[3]) <= 1,
    "at most Main is re-emitted on compact structural path (0 with PBO early-cutoff)",
  );
  const compactGo = hashGoTree(output);
  assert.equal(buildAndRunGo(output, "app-compact"), "37");

  // 3. Delete preparation proof to force FULL prepare fallback on another
  //    unused export edit -> unchanged downstream modules must STILL keep cache hits!
  rmSync(join(output, ".gopurs-cache", "preparation-literals-v1", "proof.json"));
  writeFileSync(
    join(dir, "src", "Main.purs"),
    mainSource("\nbenchMarker :: Int\nbenchMarker = 1\nbenchMarker2 :: Int\nbenchMarker2 = 2\n"),
  );
  emitTypedCorefn(root, dir, env, { fetch: false });
  const incFallback = runCompile();
  assert.match(incFallback.stderr, /post-mono tree-shake \(purlog\):/, "full prepare fallback ran");
  const fallbackStats = incFallback.stderr.match(
    /module cache: optimized=(\d+), reused=(\d+), emitted=(\d+), restored=(\d+)/,
  );
  assert(fallbackStats, `expected module cache stats in stderr:\n${incFallback.stderr}`);
  assert.equal(Number(fallbackStats[1]), 1, "only Main is re-optimized even on full prepare fallback");
  assert.equal(Number(fallbackStats[2]), Number(compactStats[2]), "all non-Main modules keep PBO cache hits");
  assert(Number(fallbackStats[3]) <= 1, "at most Main is re-emitted even on full prepare fallback");
  assert.equal(Number(fallbackStats[4]), Number(compactStats[4]), "all non-Main modules keep Go emit cache hits");
  const fallbackGo = hashGoTree(output);
  assert.equal(buildAndRunGo(output, "app-fallback"), "37");

  // 4. Verify byte-identical Go output against a fresh --force build.
  runCompile(["--force"]);
  const freshGo = hashGoTree(output);
  assert.deepEqual(fallbackGo, freshGo, "incremental fallback Go output is byte-identical to fresh --force build");
  assert.deepEqual(compactGo, freshGo, "compact projected Go output is byte-identical to fresh --force build");
});

test("phantom-row static specialization arguments preserve exact Wire.hashV2 parity across Projected.materialize and structural deltas", async (t) => {
  const effectRowSource = `module EffectRow where

newtype FakeRun (r :: Row Type) a = FakeRun a

class TagRow (r :: Row Type) where
  tagRow :: FakeRun r Int -> Int

instance tagRowCache :: TagRow ( cache :: Int, log :: String ) where
  tagRow (FakeRun n) = n

instance tagRowAlt :: TagRow ( alt :: Boolean, log :: String ) where
  tagRow (FakeRun n) = n

extractCache :: FakeRun ( cache :: Int, log :: String ) Int -> Int
extractCache (FakeRun n) = n

extractAlt :: FakeRun ( alt :: Boolean, log :: String ) Int -> Int
extractAlt (FakeRun n) = n

applyRun :: forall r a. (FakeRun r a -> Int) -> FakeRun r a -> Int
applyRun f x = f x

execRow :: forall r. TagRow r => FakeRun r Int -> Int
execRow x = tagRow x
`;

  const callerSource = (extra = "") => `module Caller (Pair(..), result) where

import EffectRow (FakeRun(..), applyRun, execRow, extractCache, extractAlt)

data Pair = Pair Int Int

cacheVal :: FakeRun ( cache :: Int, log :: String ) Int
cacheVal = FakeRun 7

altVal :: FakeRun ( alt :: Boolean, log :: String ) Int
altVal = FakeRun 5

result :: Pair
result = Pair (applyRun extractCache cacheVal) (execRow cacheVal)${extra}
`;

  const leafSource = (n) => `module Leaf where

import Caller (Pair(..), result)

answer :: Int
answer = case result of
  Pair a _ -> case ${n} of
    0 -> a
    _ -> a
`;

  const env = setup(t, {
    EffectRow: effectRowSource,
    Caller: callerSource(),
    Leaf: leafSource(1),
  });
  env.compile({});

  const cold = await env.full();
  await env.publish(cold, 2);

  const hashModule = (cache, modName) => {
    const mod = array(cache.prepared.modules).find((m) => m.name === modName);
    assert.ok(mod, `expected module ${modName} in prepared.modules`);
    return Wire.hashV2(Wire.codecModule(Wire.codecAnn))(mod)();
  };
  const coldEffectRowHash = hashModule(cold, "EffectRow");

  // 1. Literal edit on Leaf -> compact projected path -> materialize("EffectRow")
  //    must match Cold build's Wire.hashV2 exactly (zero phantom-row mismatch).
  env.compile({ Leaf: leafSource(2) });
  const litCand = await env.candidate(2);
  assert.ok(litCand.materialize instanceof Just, "literal edit stays on compact projected path");
  const matEffectRow1 = await run(litCand.materialize.value0("EffectRow"));
  assert.ok(matEffectRow1 instanceof Just, "EffectRow materializes cleanly from normalized payload");
  const matHash1 = Wire.hashV2(Wire.codecModule(Wire.codecAnn))(matEffectRow1.value0)();
  assert.equal(
    matHash1,
    coldEffectRowHash,
    "materialized EffectRow Wire.hashV2 matches cold build identically (phantom rows normalized)",
  );
  await env.publish(litCand, 2);

  // 2. Structural edit on Caller adding a second phantom-row specialization
  //    (extractAlt + tagRowAlt) -> publish -> subsequent materialize("EffectRow")
  //    must match a fresh full() build's Wire.hashV2 identically.
  env.compile({
    Caller: callerSource("\n\naltResult :: Pair\naltResult = Pair (applyRun extractAlt altVal) (execRow altVal)\n"),
  });
  const structCand = await env.candidate(2);
  assert.ok(structCand.materialize instanceof Just, "structural delta stays on compact projected path");
  const structFull = await env.full();
  const expectedEffectRowHash2 = hashModule(structFull, "EffectRow");
  assert.equal(
    hashModule(structCand, "EffectRow"),
    expectedEffectRowHash2,
    "structural delta EffectRow matches full() Wire.hashV2",
  );
  await env.publish(structCand, 2);

  // 3. Another literal edit on Leaf forces materialize("EffectRow") from the
  //    persisted structural-delta payload.
  env.compile({ Leaf: leafSource(3) });
  const litCand2 = await env.candidate(2);
  assert.ok(litCand2.materialize instanceof Just, "post-delta literal edit stays on compact projected path");
  const matEffectRow2 = await run(litCand2.materialize.value0("EffectRow"));
  assert.ok(matEffectRow2 instanceof Just, "EffectRow materializes cleanly after structural delta");
  const matHash2 = Wire.hashV2(Wire.codecModule(Wire.codecAnn))(matEffectRow2.value0)();
  assert.equal(
    matHash2,
    expectedEffectRowHash2,
    "post-delta materialized EffectRow Wire.hashV2 matches full() identically",
  );
});
