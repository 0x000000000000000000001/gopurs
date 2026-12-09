import { withReboxFields } from "../../harness/codegen-metadata.mjs";
import assert from "node:assert/strict";
import test from "node:test";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { empty as emptyMap, insert } from "../../../output/Data.Map/index.js";
import { Just } from "../../../output/Data.Maybe/index.js";
import { ordString } from "../../../output/Data.Ord/index.js";
import { empty as emptySet, singleton } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { NeutralExpr } from "../../../output/PureScript.Backend.Optimizer.Semantics/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import * as Ownership from "../../../output/Gopurs.Opt.Linear.Ownership/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as CodeGen from "../../../output/Gopurs.Codegen.CodeGen/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";

// Deliberately unrelated names/layout: acceptance must depend on structure.
const moduleName = "OwnershipFixture";
const tree = new C.ADT(`${moduleName}.Shape`, [moduleName, "Shape"], []);
const fields = [C.Int.value, tree, tree];
const map = (entries) => entries.reduce((result, [key, value]) => insert(ordString)(key)(value)(result), emptyMap);
const metadata = withReboxFields({
  elidedCtors: emptySet,
  ctorTypes: map([
    [`${moduleName}.Cell`, { vars: [], fields }],
    [`${moduleName}.Vacant`, { vars: [], fields: [] }],
  ]),
  pointerAdtPaths: map([[`${moduleName}.Shape`, { ctorName: "Cell", arity: 0 }]]),
  pointerAdtNodes: singleton(`Data_${moduleName}_Cell`),
  pointerAdtLeaves: map([
    [
      `Data_${moduleName}_Vacant`,
      {
        nodeBaseStruct: `Data_${moduleName}_Cell`,
        nodeCtor: "Cell",
      },
    ],
  ]),
  enumAdts: emptySet,
  enumCtors: emptySet,
  globalTypes: emptyMap,
  globalFunctions: emptyMap,
  classDeclsFields: emptyMap,
});
const expr = (syntax) => new NeutralExpr(syntax);
const typed = (type, value) => expr(new S.Typed(type, value));
const local = (level = 0) => typed(tree, expr(new S.Local(new Just("input"), level)));
const literal = (value) => typed(C.Int.value, expr(new S.Lit(new C.LitInt(value))));
const qualified = (name) => new C.Qualified(new Just(moduleName), name);
const constructor = (name, values) =>
  typed(
    tree,
    expr(
      new S.CtorSaturated(
        qualified(name),
        C.SumType.value,
        "Shape",
        name,
        values.map((value, index) => new Tuple(`value${index}`, value)),
      ),
    ),
  );
const empty = () => constructor("Vacant", []);
const cell = (key, left, right) => constructor("Cell", [key, left, right]);
const field = (base, index) =>
  typed(
    fields[index],
    expr(
      new S.Accessor(
        base,
        new S.GetCtorField(qualified("Cell"), C.SumType.value, "Shape", "Cell", `value${index}`, index),
      ),
    ),
  );
const branch = (body) =>
  typed(
    tree,
    expr(
      new S.Branch(
        [
          new S.Pair(
            typed(C.Boolean.value, expr(new S.PrimOp(new S.Op1(new S.OpIsTag(qualified("Cell")), local())))),
            body,
          ),
        ],
        empty(),
      ),
    ),
  );
const functionType = new C.Func([tree], tree);
const call = (name, argument) =>
  typed(tree, expr(new S.App(typed(functionType, expr(new S.Var(qualified(name)))), [argument])));
const lambda = (body) => typed(functionType, expr(new S.Abs([new Tuple(new Just("input"), 0)], body)));
const moduleOf = (bindings) => ({
  name: moduleName,
  bindings: bindings.map(([name, value]) => ({ recursive: false, bindings: [new Tuple(name, value)] })),
  comments: [],
  imports: emptySet,
  exports: emptySet,
  reExports: emptySet,
  dataTypes: emptyMap,
  dataDecls: [
    {
      name: "Shape",
      vars: [],
      constructors: [
        { name: "Vacant", fields: [] },
        { name: "Cell", fields },
      ],
    },
  ],
  classDecls: [],
  foreign: emptyMap,
  implementations: emptyMap,
  directives: emptyMap,
});
const prepare = (bindings) => Ownership.prepare(metadata)(moduleOf(bindings));
const resultBindings = (result) => result.module.bindings.flatMap((group) => group.bindings);
const binding = (result, name) => resultBindings(result).find((pair) => pair.value0 === name).value1;
const change = () => lambda(branch(cell(literal(9), field(local(), 1), field(local(), 2))));
const freshTree = () => cell(literal(1), cell(literal(2), empty(), empty()), empty());
const freshCaller = (body = call("change", freshTree())) =>
  typed(new C.Func([C.Int.value], tree), expr(new S.Abs([new Tuple(new Just("seed"), 0)], body)));
const letTree = (level, value, body, name = "input") =>
  typed(tree, expr(new S.Let(new Just(name), level, value, body)));
const equalInt = (left, right) =>
  typed(C.Boolean.value, expr(new S.PrimOp(new S.Op2(new S.OpIntOrd(S.OpEq.value), left, right))));
const chooseTree = (condition, yes, no) => typed(tree, expr(new S.Branch([new S.Pair(condition, yes)], no)));
const assertCallerUnchanged = (caller, name) => {
  const positiveControl = freshCaller();
  const result = prepare([
    ["change", change()],
    ["freshPositiveControl", positiveControl],
    [name, caller],
  ]);
  assert.ok(result.declarations.length > 0, "the independent fresh caller must enable ownership optimization");
  assert.notDeepEqual(
    binding(result, "freshPositiveControl"),
    positiveControl,
    "the positive control must actually select a consuming worker",
  );
  assert.deepEqual(
    binding(result, name),
    caller,
    "this caller must retain its persistent calls despite available workers",
  );
};

test("owned tree workers accept a different constructor name and scalar field position", () => {
  const caller = freshCaller();
  const result = prepare([
    ["change", change()],
    ["fresh", caller],
  ]);
  assert.ok(result.declarations.length > 0, "a proven worker must be emitted");
  assert.notDeepEqual(binding(result, "fresh"), caller, "the owned call must select the worker");
});

for (const [name, body] of [
  ["duplicate child", () => cell(literal(9), field(local(), 1), field(local(), 1))],
  ["ancestor and descendant", () => cell(literal(9), local(), field(local(), 1))],
  ["unknown call", () => call("unknownForeign", local())],
]) {
  test(`owned tree proof rejects ${name}`, () => {
    const caller = freshCaller();
    const result = prepare([
      ["change", lambda(branch(body()))],
      ["fresh", caller],
    ]);
    assert.equal(result.declarations.length, 0, "unsupported sharing must not emit a destructive worker");
    assert.deepEqual(
      binding(result, "fresh"),
      caller,
      "fresh ownership at the call site cannot excuse sharing within a callee",
    );
  });
}

test("a borrowed parameter cannot select a consuming worker", () => {
  const caller = lambda(call("change", local()));
  assertCallerUnchanged(caller, "borrowed");
});

test("a fresh parent containing a borrowed subtree is not an exclusive tree", () => {
  const caller = lambda(call("change", cell(literal(1), local(), empty())));
  assertCallerUnchanged(caller, "borrowedChild");
});

test("equal names do not turn an outer borrowed level into an inner owned level", () => {
  // Both locals are called input, but only level 1 is allocated here.
  const caller = lambda(letTree(1, freshTree(), cell(literal(3), call("change", local(0)), local(1))));
  assertCallerUnchanged(caller, "shadowedNames");
});

test("a consuming let cannot overwrite an old root used by the continuation", () => {
  const caller = freshCaller(
    letTree(1, freshTree(), letTree(2, call("change", local(1)), cell(literal(3), local(1), local(2)))),
  );
  assertCallerUnchanged(caller, "retainedRoot");
});

test("an old scalar read in a later branch guard keeps the root observable", () => {
  const caller = freshCaller(
    letTree(
      1,
      freshTree(),
      letTree(2, call("change", local(1)), chooseTree(equalInt(field(local(1), 0), literal(1)), local(2), empty())),
    ),
  );
  assertCallerUnchanged(caller, "guardReadsOldScalar");
});

test("a guard call cannot consume a tree still reachable on its failure path", () => {
  const caller = freshCaller(
    letTree(1, freshTree(), chooseTree(equalInt(field(call("change", local(1)), 0), literal(9)), empty(), local(1))),
  );
  assertCallerUnchanged(caller, "guardFailureKeepsRoot");
});

test("a consumed child remains borrowed while its old parent exposes that path", () => {
  const caller = freshCaller(
    letTree(
      1,
      freshTree(),
      letTree(2, call("change", field(local(1), 1)), cell(literal(3), field(local(1), 1), local(2))),
    ),
  );
  assertCallerUnchanged(caller, "retainedChildPath");
});

test("a newly allocated parent can still duplicate a locally allocated child", () => {
  const caller = freshCaller(letTree(1, freshTree(), call("change", cell(literal(3), local(1), local(1)))));
  assertCallerUnchanged(caller, "aliasedFreshChild");
});

for (const [name, body] of [
  ["root kept after its call", () => letTree(1, call("alter", local()), cell(literal(3), local(), local(1)))],
  [
    "scalar read in a later guard",
    () => letTree(1, call("alter", local()), chooseTree(equalInt(field(local(), 0), literal(1)), local(1), empty())),
  ],
  [
    "child retained through its parent",
    () => letTree(1, call("alter", field(local(), 1)), cell(literal(3), field(local(), 1), local(1))),
  ],
  [
    "child retained through a let alias",
    () =>
      letTree(1, field(local(), 1), letTree(2, call("alter", local(1)), cell(literal(3), field(local(), 1), local(2)))),
  ],
]) {
  test(`an owned callee rejects a consuming let with ${name}`, () => {
    // No local-let entry shortcut can make this rejection pass trivially:
    // the caller passes a constructor tree directly to the candidate.
    const caller = freshCaller();
    const helperCaller = freshCaller(call("alter", freshTree()));
    const result = prepare([
      ["alter", change()],
      ["change", lambda(branch(body()))],
      ["fresh", caller],
      ["helperPositiveControl", helperCaller],
    ]);
    assert.notDeepEqual(
      binding(result, "helperPositiveControl"),
      helperCaller,
      "the mutating dependency must have a usable worker",
    );
    assert.deepEqual(
      binding(result, "fresh"),
      caller,
      "old values observed by the callee continuation prohibit destructive specialization",
    );
  });
}

const referencedLocals = (root) => {
  if (root === null || typeof root !== "object") return [];
  if (root instanceof S.Var && root.value0.value0 instanceof Just && root.value0.value0.value0 === moduleName)
    return [root.value0.value1];
  return Object.values(root).flatMap(referencedLocals);
};
const declarationNames = (result) =>
  result.declarations
    .filter((declaration) => declaration instanceof Go.GoFunctionDecl)
    .map((declaration) => declaration.value0.name.name);
const assertUniqueDeclarations = (result) => {
  const names = declarationNames(result);
  assert.ok(names.length > 0, "workers must exist for this collision fixture");
  assert.equal(new Set(names).size, names.length, "every emitted Go function needs a distinct name");
};

test("a user binding with the discovered worker name is preserved and gets a fresh worker neighbour", () => {
  const first = prepare([
    ["change", change()],
    ["fresh", freshCaller()],
  ]);
  const generatedName = referencedLocals(binding(first, "fresh")).find((name) => name !== "change");
  assert.ok(generatedName, "the fresh caller must identify a generated worker");
  const userFunction = lambda(empty());
  const caller = freshCaller();
  const result = prepare([
    ["change", change()],
    [generatedName, userFunction],
    ["fresh", caller],
  ]);
  assert.deepEqual(binding(result, generatedName), userFunction, "the user binding must be preserved");
  assert.notDeepEqual(binding(result, "fresh"), caller, "a collision must be resolved with a fresh identity");
  const selected = referencedLocals(binding(result, "fresh"));
  assert.ok(selected.length > 0);
  assert.ok(
    selected.every((name) => Go.sanitizeName(name) !== Go.sanitizeName(generatedName)),
    "the rewritten call must not accidentally select the user binding",
  );
  assertUniqueDeclarations(result);
});

test("worker and consume helper names cannot collide between separate source functions", () => {
  const result = prepare([
    ["change", change()],
    ["change_consume", change()],
    ["fresh", freshCaller()],
    ["freshOther", freshCaller(call("change_consume", freshTree()))],
  ]);
  assertUniqueDeclarations(result);
});

test("a distinct user name that sanitizes like a worker forces a fresh worker name", () => {
  const caller = freshCaller(call("change$", freshTree()));
  const first = prepare([
    ["change$", change()],
    ["fresh", caller],
  ]);
  const generatedName = referencedLocals(binding(first, "fresh")).find((name) => name !== "change$");
  assert.ok(generatedName);
  const userName = generatedName.includes("$")
    ? generatedName.replaceAll("$", "_dollar_")
    : generatedName.replace("_dollar_", "$");
  assert.notEqual(userName, generatedName, "the source spellings must be distinct");
  assert.equal(
    Go.sanitizeName(userName),
    Go.sanitizeName(generatedName),
    "the adversarial name must collide in the emitted Go namespace",
  );
  const userFunction = lambda(empty());
  const result = prepare([
    ["change$", change()],
    [userName, userFunction],
    ["fresh", caller],
  ]);
  assert.deepEqual(binding(result, userName), userFunction);
  assert.notDeepEqual(binding(result, "fresh"), caller);
  assert.ok(
    referencedLocals(binding(result, "fresh")).every((name) => Go.sanitizeName(name) !== Go.sanitizeName(userName)),
  );
  assertUniqueDeclarations(result);
});

test("foreign bindings also reserve the generated worker namespace", () => {
  const caller = freshCaller();
  const first = prepare([
    ["change", change()],
    ["fresh", caller],
  ]);
  const generatedName = referencedLocals(binding(first, "fresh")).find((name) => name !== "change");
  assert.ok(generatedName);
  const source = moduleOf([
    ["change", change()],
    ["fresh", caller],
  ]);
  const result = Ownership.prepare(metadata)({
    ...source,
    foreign: map([[generatedName, new Just(functionType)]]),
  });
  assert.notDeepEqual(binding(result, "fresh"), caller);
  assert.ok(
    referencedLocals(binding(result, "fresh")).every(
      (name) => Go.sanitizeName(name) !== Go.sanitizeName(generatedName),
    ),
  );
  assertUniqueDeclarations(result);
});

test("rejecting a worker invalidates its transitive callers while an independent family remains usable", () => {
  const bad = lambda(branch(cell(literal(9), field(local(), 1), field(local(), 1))));
  const callers = ["bad", "middle", "outer"].map((name) => [`use_${name}`, freshCaller(call(name, freshTree()))]);
  const goodCaller = freshCaller(call("independent", freshTree()));
  const result = prepare([
    ["bad", bad],
    ["middle", lambda(call("bad", local()))],
    ["outer", lambda(call("middle", local()))],
    ["independent", change()],
    ...callers,
    ["good", goodCaller],
  ]);
  for (const [name, caller] of callers) assert.deepEqual(binding(result, name), caller);
  assert.notDeepEqual(binding(result, "good"), goodCaller);
  assert.equal(declarationNames(result).length, 2, "only the independent wrapper and consume worker survive");
});

test("a rejected dependency invalidates a mutually recursive family to a fixed point", () => {
  const caller = freshCaller(call("cycleA", freshTree()));
  const goodCaller = freshCaller(call("independent", freshTree()));
  const result = prepare([
    ["cycleA", lambda(branch(call("cycleB", local())))],
    ["cycleB", lambda(branch(cell(literal(9), call("cycleA", field(local(), 1)), call("bad", field(local(), 2)))))],
    ["bad", lambda(branch(cell(literal(9), field(local(), 1), field(local(), 1))))],
    ["independent", change()],
    ["fresh", caller],
    ["good", goodCaller],
  ]);
  assert.deepEqual(binding(result, "fresh"), caller);
  assert.notDeepEqual(binding(result, "good"), goodCaller);
  assert.equal(declarationNames(result).length, 2, "no partial declarations from the rejected cycle escape");
});

test("a foreign consume-helper name reserves the whole worker/helper pair", () => {
  const caller = freshCaller();
  const first = prepare([
    ["change", change()],
    ["fresh", caller],
  ]);
  const worker = referencedLocals(binding(first, "fresh")).find((name) => name !== "change");
  assert.ok(worker);
  const source = moduleOf([
    ["change", change()],
    ["fresh", caller],
  ]);
  const result = Ownership.prepare(metadata)({
    ...source,
    foreign: map([[`${worker}_consume`, new Just(functionType)]]),
  });
  assert.notDeepEqual(binding(result, "fresh"), caller);
  assert.ok(
    !referencedLocals(binding(result, "fresh")).includes(worker),
    "a collision on the helper must also rename the entry worker",
  );
  assertUniqueDeclarations(result);
});

test("a dead root donated through a computed let cannot be recycled again as its own parent", (t) => {
  const caller = freshCaller();
  const source = moduleOf([
    // The creator ignores its tree argument, so the caller may supply its
    // otherwise-dead root as the allocation donor for this new leaf.
    ["create", lambda(cell(literal(1), empty(), empty()))],
    ["change", lambda(letTree(1, call("create", empty()), cell(literal(0), local(1), empty())))],
    ["fresh", caller],
  ]);
  const prepared = Ownership.prepare(metadata)(source);
  assert.notDeepEqual(
    binding(prepared, "fresh"),
    caller,
    "this positive donation case must actually use the consuming implementation",
  );
  const code = CodeGen.translate(metadata)(source);
  const directory = mkdtempSync(join(tmpdir(), "gopurs-owned-donor-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  mkdirSync(join(directory, "purescript"));
  mkdirSync(join(directory, "gopurs_runtime"));
  writeFileSync(join(directory, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(directory, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(join(directory, "purescript/OwnershipFixture.go"), code);
  writeFileSync(
    join(directory, "main.go"),
    `package main
import (
    "fmt"
    "gopurs/output/purescript"
)
type tree = purescript.Constructor_OwnershipFixture_Cell
func render(node *tree, seen map[*tree]bool) string {
    if node == nil { return "E" }
    if seen[node] { panic("a donor cell was used twice: aliased or cyclic result") }
    seen[node] = true
    return fmt.Sprintf("%d(%s)(%s)", node.V0, render(node.V1, seen), render(node.V2, seen))
}
func main() {
    for i := int64(0); i < 10; i++ {
        result := purescript.Call_OwnershipFixture_fresh(i)
        got := render(result, map[*tree]bool{})
        if got != "0(1(E)(E))(E)" { panic(got) }
    }
    fmt.Println("acyclic owned result")
}
`,
  );
  const result = spawnSync("go", ["run", "."], {
    cwd: directory,
    encoding: "utf8",
    timeout: 30_000,
    env: { ...process.env, GOWORK: "off", GOCACHE: join(tmpdir(), "gopurs-owned-tests-go-cache") },
  });
  assert.ifError(result.error);
  assert.equal(result.status, 0, result.stderr);
  assert.equal(result.stdout, "acyclic owned result\n");
});

const cellPoolIsCell = (value) =>
  typed(C.Boolean.value, expr(new S.PrimOp(new S.Op1(new S.OpIsTag(qualified("Cell")), value))));
const cellPoolNative = (prepared) => {
  const worker = referencedLocals(binding(prepared, "fresh")).find((name) => name.startsWith("__gopurs_owned_"));
  assert.ok(worker, "the fresh caller must select a consuming worker");
  const native = `Call_${moduleName}_${Go.sanitizeName(worker)}`;
  assert.ok(declarationNames(prepared).includes(native));
  return native;
};
const runCellPoolFixture = (t, bindings, goBody, recursiveNames = []) => {
  const source = moduleOf(bindings);
  source.bindings = source.bindings.map((group) => ({
    ...group,
    recursive: group.bindings.some((pair) => recursiveNames.includes(pair.value0)),
  }));
  const prepared = Ownership.prepare(metadata)(source);
  assert.notDeepEqual(
    binding(prepared, "fresh"),
    bindings.find(([name]) => name === "fresh")[1],
    "this test must exercise the owned implementation",
  );
  const native = cellPoolNative(prepared);
  const directory = mkdtempSync(join(tmpdir(), "gopurs-owned-static-pool-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  mkdirSync(join(directory, "purescript"));
  mkdirSync(join(directory, "gopurs_runtime"));
  writeFileSync(join(directory, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(directory, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(join(directory, "purescript/OwnershipFixture.go"), CodeGen.translate(metadata)(source));
  writeFileSync(
    join(directory, "main.go"),
    `package main
import (
    "fmt"
    "gopurs/output/purescript"
)
type tree = purescript.Constructor_OwnershipFixture_Cell
func renderCellTree(node *tree, seen, original map[*tree]bool) string {
    if node == nil { return "E" }
    if seen[node] { panic("a cell was consumed twice: alias or cycle") }
    if original != nil && !original[node] { panic("a reusable input cell was replaced by an allocation") }
    seen[node] = true
    return fmt.Sprintf("%d(%s)(%s)", node.V0,
        renderCellTree(node.V1, seen, original), renderCellTree(node.V2, seen, original))
}
func inputCellSet(node *tree) map[*tree]bool {
    original := map[*tree]bool{}
    renderCellTree(node, original, nil)
    return original
}
func checkCellTree(node *tree, want string, original map[*tree]bool) {
    seen := map[*tree]bool{}
    got := renderCellTree(node, seen, original)
    if got != want { panic(fmt.Sprintf("got %s; want %s", got, want)) }
    if original != nil && len(seen) != len(original) { panic("input cell lost") }
}
func main() {
${goBody(native, `${native}_consume`)}
    fmt.Println("owned cell pool verified")
}
`,
  );
  const result = spawnSync("go", ["run", "."], {
    cwd: directory,
    encoding: "utf8",
    timeout: 30_000,
    env: { ...process.env, GOWORK: "off", GOCACHE: join(tmpdir(), "gopurs-owned-tests-go-cache") },
  });
  assert.ifError(result.error);
  assert.equal(result.status, 0, result.stderr);
  assert.equal(result.stdout, "owned cell pool verified\n");
};

// The input parent is available before its child in the pool. Reusing it for
// the nested result changes the paths used later for the sibling and child
// cell; every original path/value must already have been snapshotted.
test("known cells preserve deep values when a parent is recycled before its child", (t) => {
  const input = local();
  const left = field(input, 1);
  const rebuild = cell(field(input, 0), cell(field(left, 0), field(left, 2), field(left, 1)), field(input, 2));
  const changeBody = branch(chooseTree(cellPoolIsCell(left), rebuild, empty()));
  const sourceTree = () =>
    cell(
      literal(10),
      cell(literal(20), cell(literal(30), empty(), empty()), empty()),
      cell(literal(40), empty(), empty()),
    );
  runCellPoolFixture(
    t,
    [
      ["change", lambda(changeBody)],
      ["fresh", freshCaller(call("change", sourceTree()))],
    ],
    (native) => `
    input := &tree{Rc: 1, V0: 10,
        V1: &tree{Rc: 1, V0: 20, V1: &tree{Rc: 1, V0: 30}},
        V2: &tree{Rc: 1, V0: 40}}
    original := inputCellSet(input)
    result := purescript.${native}(input)
    checkCellTree(result, "10(20(E)(30(E)(E)))(40(E)(E))", original)
`,
  );
});

// Both nested constructor arguments consume from the same static pool. The
// enclosing call may only donate the cell left over after those arguments.
test("known cells are consumed once across sibling arguments and the outer call donor", (t) => {
  const joinType = new C.Func([tree, tree], tree);
  const joinBody = typed(
    joinType,
    expr(
      new S.Abs(
        [new Tuple(new Just("input"), 0), new Tuple(new Just("input"), 1)],
        cell(literal(99), local(0), local(1)),
      ),
    ),
  );
  const left = field(local(), 1);
  const right = field(local(), 2);
  const result = typed(
    tree,
    expr(
      new S.App(typed(joinType, expr(new S.Var(qualified("joinChildren")))), [
        cell(field(left, 0), field(left, 1), field(left, 2)),
        cell(field(right, 0), field(right, 2), field(right, 1)),
      ]),
    ),
  );
  const body = branch(chooseTree(cellPoolIsCell(left), chooseTree(cellPoolIsCell(right), result, empty()), empty()));
  const leaf = (n) => cell(literal(n), empty(), empty());
  runCellPoolFixture(
    t,
    [
      ["joinChildren", joinBody],
      ["change", lambda(body)],
      [
        "fresh",
        freshCaller(
          call("change", cell(literal(5), cell(literal(7), leaf(11), leaf(13)), cell(literal(17), leaf(19), leaf(23)))),
        ),
      ],
    ],
    (native) => `
    input := &tree{Rc: 1, V0: 5,
        V1: &tree{Rc: 1, V0: 7, V1: &tree{Rc: 1, V0: 11}, V2: &tree{Rc: 1, V0: 13}},
        V2: &tree{Rc: 1, V0: 17, V1: &tree{Rc: 1, V0: 19}, V2: &tree{Rc: 1, V0: 23}}}
    original := inputCellSet(input)
    result := purescript.${native}(input)
    checkCellTree(result, "99(7(11(E)(E))(13(E)(E)))(17(23(E)(E))(19(E)(E)))", original)
`,
  );
});

// No Keep path here proves a nonnil prefix: the dynamic fallback must still
// allocate on nil, recycle a nonnil root, and accept an optional external donor.
test("nullable pools retain nil allocation and nonnil root or donor reuse", (t) => {
  runCellPoolFixture(
    t,
    [
      ["create", lambda(cell(literal(100), empty(), empty()))],
      ["fresh", freshCaller(call("create", empty()))],
    ],
    (native, consume) => `
    checkCellTree(purescript.${native}(nil), "100(E)(E)", nil)
    checkCellTree(purescript.${consume}(nil, nil), "100(E)(E)", nil)
    root := &tree{Rc: 1, V0: -1}
    rootResult := purescript.${native}(root)
    if rootResult != root { panic("nonnil root was not recycled") }
    checkCellTree(rootResult, "100(E)(E)", map[*tree]bool{root: true})
    donor := &tree{Rc: 1, V0: -2}
    donorResult := purescript.${consume}(nil, donor)
    if donorResult != donor { panic("nonnil donor was not recycled") }
    checkCellTree(donorResult, "100(E)(E)", map[*tree]bool{donor: true})
`,
  );
});

// The nested/outer constructors exhaust the known cells before the tail-call
// donor is selected. The base case adds a fresh outer node: a stale tail donor
// aliased with the argument would create a cycle instead of allocating it.
test("tail calls do not donate known cells already used by their constructed argument", (t) => {
  const loopType = new C.Func([C.Int.value, tree], tree);
  const remaining = typed(C.Int.value, expr(new S.Local(new Just("remaining"), 0)));
  const input = local(1);
  const left = field(input, 1);
  const loopCall = (count, argument) =>
    typed(tree, expr(new S.App(typed(loopType, expr(new S.Var(qualified("repeatSwap")))), [count, argument])));
  const next = typed(
    C.Int.value,
    expr(new S.PrimOp(new S.Op2(new S.OpIntNum(S.OpSubtract.value), remaining, literal(1)))),
  );
  const rebuilt = cell(field(input, 0), cell(field(left, 0), field(left, 2), field(left, 1)), field(input, 2));
  const body = chooseTree(
    equalInt(remaining, literal(0)),
    cell(literal(777), input, empty()),
    chooseTree(cellPoolIsCell(input), chooseTree(cellPoolIsCell(left), loopCall(next, rebuilt), input), input),
  );
  const loop = typed(
    loopType,
    expr(new S.Abs([new Tuple(new Just("remaining"), 0), new Tuple(new Just("input"), 1)], body)),
  );
  const sourceTree = cell(
    literal(10),
    cell(literal(20), cell(literal(30), empty(), empty()), empty()),
    cell(literal(40), empty(), empty()),
  );
  runCellPoolFixture(
    t,
    [
      ["repeatSwap", loop],
      ["fresh", freshCaller(loopCall(literal(3), sourceTree))],
    ],
    (native) => `
    for count := int64(2); count <= 3; count++ {
        input := &tree{Rc: 1, V0: 10,
            V1: &tree{Rc: 1, V0: 20, V1: &tree{Rc: 1, V0: 30}},
            V2: &tree{Rc: 1, V0: 40}}
        original := inputCellSet(input)
        result := purescript.${native}(count, input)
        want := "10(20(30(E)(E))(E))(40(E)(E))"
        if count == 3 { want = "10(20(E)(30(E)(E)))(40(E)(E))" }
        if result == nil || result.V0 != 777 || result.V2 != nil { panic("missing base-case wrapper") }
        if original[result] { panic("a tail donor still belongs to the returned argument") }
        checkCellTree(result.V1, want, original)
        renderCellTree(result, map[*tree]bool{}, nil)
    }
`,
    ["repeatSwap"],
  );
});

test("mutually recursive consuming workers retain the selected subtree and terminate on the leaf case", (t) => {
  const walk = (peer) =>
    lambda(branch(chooseTree(cellPoolIsCell(field(local(), 1)), call(peer, field(local(), 1)), local())));
  runCellPoolFixture(
    t,
    [
      ["walkA", walk("walkB")],
      ["walkB", walk("walkA")],
      ["fresh", freshCaller(call("walkA", freshTree()))],
    ],
    (native) => `
    leaf := &tree{Rc: 1, V0: 30}
    input := &tree{Rc: 1, V0: 10, V1: &tree{Rc: 1, V0: 20, V1: leaf}}
    result := purescript.${native}(input)
    if result != leaf { panic("the mutual workers did not retain the original subtree") }
    checkCellTree(result, "30(E)(E)", nil)
    if purescript.${native}(nil) != nil { panic("the empty mutual traversal must stay empty") }
`,
    ["walkA", "walkB"],
  );
});

test("shared consuming continuations preserve branch results, snapshots and donor selection", (t) => {
  const retain = cell(literal(9), field(local(), 1), field(local(), 2));
  const swap = cell(literal(13), field(local(), 2), field(local(), 1));
  let decisions = retain;
  for (let key = 7; key >= 0; key--) {
    decisions = chooseTree(equalInt(field(local(), 0), literal(key)), key % 2 ? swap : retain, decisions);
  }
  const bindings = [
    ["dispatch", lambda(branch(decisions))],
    ["fresh", freshCaller(call("dispatch", freshTree()))],
  ];
  const generated = CodeGen.translate(metadata)(moduleOf(bindings));
  assert.match(generated, /goto __owned_continuation_/);
  assert.equal(
    (generated.match(/__owned_continuation_\d+: \{/g) ?? []).length,
    3,
    "two reconstruction bodies and the empty branch must remain distinct",
  );
  runCellPoolFixture(
    t,
    bindings,
    (native, consume) => `
    for key := int64(-2); key <= 10; key++ {
        for mode := 0; mode < 2; mode++ {
            left, right := &tree{Rc: 1, V0: 11}, &tree{Rc: 1, V0: 22}
            input := &tree{Rc: 1, V0: key, V1: left, V2: right}
            original := inputCellSet(input)
            var donor *tree
            if mode != 0 { donor = &tree{Rc: 1, V0: -777} }
            result := purescript.${consume}(input, donor)
            want := "9(11(E)(E))(22(E)(E))"
            if key >= 0 && key <= 7 && key % 2 != 0 { want = "13(22(E)(E))(11(E)(E))" }
            checkCellTree(result, want, original)
            if result != input { panic("shared continuation changed known-cell priority") }
            if donor != nil && donor.V0 != -777 { panic("unused donor changed") }
        }
    }
    if purescript.${native}(nil) != nil { panic("empty branch changed") }
`,
  );
});

test("shared tail continuations re-enter the owned loop without leaking scoped temporaries", (t) => {
  const loopType = new C.Func([C.Int.value, tree], tree);
  const remaining = typed(C.Int.value, expr(new S.Local(new Just("remaining"), 0)));
  const input = local(1);
  const loopCall = (count, value) =>
    typed(tree, expr(new S.App(typed(loopType, expr(new S.Var(qualified("repeatKeep")))), [count, value])));
  const next = typed(
    C.Int.value,
    expr(new S.PrimOp(new S.Op2(new S.OpIntNum(S.OpSubtract.value), remaining, literal(1)))),
  );
  const repeat = loopCall(next, input);
  let decisions = repeat;
  for (let count = 8; count >= 1; count--) {
    decisions = chooseTree(equalInt(remaining, literal(count)), repeat, decisions);
  }
  const loop = typed(
    loopType,
    expr(
      new S.Abs(
        [new Tuple(new Just("remaining"), 0), new Tuple(new Just("input"), 1)],
        chooseTree(equalInt(remaining, literal(0)), input, decisions),
      ),
    ),
  );
  const bindings = [
    ["repeatKeep", loop],
    ["fresh", freshCaller(loopCall(literal(3), freshTree()))],
  ];
  assert.match(CodeGen.translate(metadata)(moduleOf(bindings)), /goto __owned_continuation_/);
  runCellPoolFixture(
    t,
    bindings,
    (native, consume) => `
    for count := int64(0); count <= 12; count++ {
        input := &tree{Rc: 1, V0: 10, V1: &tree{Rc: 1, V0: 20}}
        donor := &tree{Rc: 1, V0: -777}
        result := purescript.${consume}(count, input, donor)
        if result != input || donor.V0 != -777 { panic("tail continuation changed root/donor") }
        checkCellTree(result, "10(20(E)(E))(E)", inputCellSet(input))
        if purescript.${native}(count, nil) != nil { panic("nil tail input changed") }
    }
`,
    ["repeatKeep"],
  );
});

test("an intervening scalar binding remains a lexical boundary for continuation sharing", () => {
  const scalar = typed(C.Int.value, expr(new S.Local(new Just("value"), 1)));
  const rebuilt = cell(scalar, field(local(), 1), field(local(), 2));
  let decisions = rebuilt;
  for (let key = 7; key >= 0; key--) {
    decisions = chooseTree(equalInt(scalar, literal(key)), rebuilt, decisions);
  }
  const body = branch(typed(tree, expr(new S.Let(new Just("value"), 1, field(local(), 0), decisions))));
  const generated = CodeGen.translate(metadata)(
    moduleOf([
      ["change", lambda(body)],
      ["fresh", freshCaller(call("change", freshTree()))],
    ]),
  );
  assert.doesNotMatch(generated, /goto __owned_continuation_/);
});

test("constructor-shaped leaf workers inline into callers with affinity reuse and handle argument swaps soundly", (t) => {
  const rebalanceType = new C.Func(fields, tree);
  const key = typed(C.Int.value, expr(new S.Local(new Just("k"), 0)));
  const left = local(1);
  const right = local(2);
  const rebalanceBody = chooseTree(
    equalInt(key, literal(0)),
    chooseTree(
      cellPoolIsCell(left),
      cell(field(left, 0), field(left, 1), cell(key, field(left, 2), right)),
      cell(key, left, right),
    ),
    cell(key, left, right),
  );
  const rebalance = typed(
    rebalanceType,
    expr(
      new S.Abs(
        [new Tuple(new Just("k"), 0), new Tuple(new Just("input"), 1), new Tuple(new Just("input"), 2)],
        rebalanceBody,
      ),
    ),
  );
  const callRebalance = (k, l, r) =>
    typed(tree, expr(new S.App(typed(rebalanceType, expr(new S.Var(qualified("rebalance")))), [k, l, r])));
  const updateType = new C.Func([C.Int.value, tree], tree);
  const mode = typed(C.Int.value, expr(new S.Local(new Just("mode"), 0)));
  const node = local(1);
  const updateBody = chooseTree(
    cellPoolIsCell(node),
    chooseTree(
      equalInt(mode, literal(0)),
      callRebalance(field(node, 0), call("step", field(node, 1)), field(node, 2)),
      // Swap left and right while keeping key unchanged: must snapshot before writing!
      callRebalance(field(node, 0), field(node, 2), field(node, 1)),
    ),
    empty(),
  );
  const update = typed(
    updateType,
    expr(new S.Abs([new Tuple(new Just("mode"), 0), new Tuple(new Just("input"), 1)], updateBody)),
  );
  const step = lambda(
    chooseTree(cellPoolIsCell(local()), cell(literal(0), field(local(), 1), field(local(), 2)), empty()),
  );
  const callUpdate = (m, n) =>
    typed(tree, expr(new S.App(typed(updateType, expr(new S.Var(qualified("update")))), [m, n])));
  const bindings = [
    ["rebalance", rebalance],
    ["step", step],
    ["update", update],
    ["fresh", freshCaller(callUpdate(literal(0), freshTree()))],
  ];
  const generated = CodeGen.translate(metadata)(moduleOf(bindings));
  assert.match(generated, /goto __owned_inline_rebalance/);
  runCellPoolFixture(
    t,
    bindings,
    () => `
    // Mode 0: left child updated by step, then rotated by inlined rebalance when root key == 0.
    input0 := &tree{Rc: 1, V0: 0,
        V1: &tree{Rc: 1, V0: 10, V1: &tree{Rc: 1, V0: 20}, V2: &tree{Rc: 1, V0: 30}},
        V2: &tree{Rc: 1, V0: 40}}
    orig0 := inputCellSet(input0)
    res0 := purescript.Call_OwnershipFixture___gopurs_owned_update_0(0, input0)
    checkCellTree(res0, "0(20(E)(E))(0(30(E)(E))(40(E)(E)))", orig0)

    // Mode 0 without rotation (root key != 0): fast no-write path returns root cell.
    input1 := &tree{Rc: 1, V0: 5,
        V1: &tree{Rc: 1, V0: 10},
        V2: &tree{Rc: 1, V0: 40}}
    orig1 := inputCellSet(input1)
    res1 := purescript.Call_OwnershipFixture___gopurs_owned_update_0(0, input1)
    if res1 != input1 { panic("no-rotation inline path must return same root") }
    checkCellTree(res1, "5(0(E)(E))(40(E)(E))", orig1)

    // Mode 1: swaps left and right before entering inlined rebalance.
    input2 := &tree{Rc: 1, V0: 7,
        V1: &tree{Rc: 1, V0: 11},
        V2: &tree{Rc: 1, V0: 22}}
    orig2 := inputCellSet(input2)
    res2 := purescript.Call_OwnershipFixture___gopurs_owned_update_0(1, input2)
    checkCellTree(res2, "7(22(E)(E))(11(E)(E))", orig2)
`,
  );
});

test("balanced 2-color tree builders starting from Empty lower to iterative slab workers matching persistent trees exactly", (t) => {
  const mod = "BalancedFixture";
  const shadeTy = new C.ADT(`${mod}.Shade`, [mod, "Shade"], []);
  const treeTy = new C.ADT(`${mod}.BTree`, [mod, "BTree"], []);
  // Deliberately non-standard field order: [key, left, shade, right] (tagIdx=2, leftIdx=1, rightIdx=3)
  const bFields = [C.Int.value, treeTy, shadeTy, treeTy];
  const bMeta = withReboxFields({
    elidedCtors: emptySet,
    ctorTypes: map([
      [`${mod}.Hot`, { vars: [], fields: [] }],
      [`${mod}.Cool`, { vars: [], fields: [] }],
      [`${mod}.Node`, { vars: [], fields: bFields }],
      [`${mod}.Void`, { vars: [], fields: [] }],
    ]),
    pointerAdtPaths: map([[`${mod}.BTree`, { ctorName: "Node", arity: 0 }]]),
    pointerAdtNodes: singleton(`Data_${mod}_Node`),
    pointerAdtLeaves: map([[`Data_${mod}_Void`, { nodeBaseStruct: `Data_${mod}_Node`, nodeCtor: "Node" }]]),
    enumAdts: singleton(`${mod}.Shade`),
    enumCtors: map([
      [`Data_${mod}_Hot`, true],
      [`Data_${mod}_Cool`, true],
    ]).value0
      ? new Set()
      : singleton(`Data_${mod}_Hot`),
    globalTypes: emptyMap,
    globalFunctions: emptyMap,
    classDeclsFields: emptyMap,
  });
  // Build enumCtors PureScript Set properly via insert
  const enumSet = insert(ordString)(`Data_${mod}_Hot`)()(insert(ordString)(`Data_${mod}_Cool`)()(emptyMap));
  bMeta.enumCtors = enumSet;

  const q = (name) => new C.Qualified(new Just(mod), name);
  const eHot = () => typed(shadeTy, expr(new S.CtorSaturated(q("Hot"), C.SumType.value, "Shade", "Hot", [])));
  const eCool = () => typed(shadeTy, expr(new S.CtorSaturated(q("Cool"), C.SumType.value, "Shade", "Cool", [])));
  const eVoid = () => typed(treeTy, expr(new S.CtorSaturated(q("Void"), C.SumType.value, "BTree", "Void", [])));
  const eNode = (k, l, c, r) =>
    typed(
      treeTy,
      expr(
        new S.CtorSaturated(
          q("Node"),
          C.SumType.value,
          "BTree",
          "Node",
          [k, l, c, r].map((v, i) => new Tuple(`value${i}`, v)),
        ),
      ),
    );
  const bf = (base, i) =>
    typed(
      bFields[i],
      expr(new S.Accessor(base, new S.GetCtorField(q("Node"), C.SumType.value, "BTree", "Node", `value${i}`, i))),
    );
  const isTag = (name, v) => typed(C.Boolean.value, expr(new S.PrimOp(new S.Op1(new S.OpIsTag(q(name)), v))));
  const ord2 = (op, a, b) => typed(C.Boolean.value, expr(new S.PrimOp(new S.Op2(new S.OpIntOrd(op), a, b))));
  const sub1 = (a) =>
    typed(C.Int.value, expr(new S.PrimOp(new S.Op2(new S.OpIntNum(S.OpSubtract.value), a, literal(1)))));
  const loc = (ty, name, lvl) => typed(ty, expr(new S.Local(new Just(name), lvl)));
  const bCall = (name, ty, args) => typed(treeTy, expr(new S.App(typed(ty, expr(new S.Var(q(name)))), args)));
  const bAbs = (ty, params, body) =>
    typed(
      ty,
      expr(
        new S.Abs(
          params.map(([n, l]) => new Tuple(new Just(n), l)),
          body,
        ),
      ),
    );

  const balTy = new C.Func(bFields, treeTy);
  const insTy = new C.Func([C.Int.value, treeTy], treeTy);
  const bk = loc(C.Int.value, "k", 0),
    bl = loc(treeTy, "l", 1),
    bc = loc(shadeTy, "c", 2),
    br = loc(treeTy, "r", 3);
  const idNode = eNode(bk, bl, bc, br);
  const rotLL = eNode(
    bf(bl, 0),
    eNode(bf(bf(bl, 1), 0), bf(bf(bl, 1), 1), eCool(), bf(bf(bl, 1), 3)),
    eHot(),
    eNode(bk, bf(bl, 3), eCool(), br),
  );
  const rotLR = eNode(
    bf(bf(bl, 3), 0),
    eNode(bf(bl, 0), bf(bl, 1), eCool(), bf(bf(bl, 3), 1)),
    eHot(),
    eNode(bk, bf(bf(bl, 3), 3), eCool(), br),
  );
  const rotRL = eNode(
    bf(bf(br, 1), 0),
    eNode(bk, bl, eCool(), bf(bf(br, 1), 1)),
    eHot(),
    eNode(bf(br, 0), bf(bf(br, 1), 3), eCool(), bf(br, 3)),
  );
  const rotRR = eNode(
    bf(br, 0),
    eNode(bk, bl, eCool(), bf(br, 1)),
    eHot(),
    eNode(bf(bf(br, 3), 0), bf(bf(br, 3), 1), eCool(), bf(bf(br, 3), 3)),
  );

  const checkRight = chooseTree(
    isTag("Node", br),
    chooseTree(
      isTag("Hot", bf(br, 2)),
      chooseTree(
        isTag("Node", bf(br, 1)),
        chooseTree(
          isTag("Hot", bf(bf(br, 1), 2)),
          rotRL,
          chooseTree(isTag("Node", bf(br, 3)), chooseTree(isTag("Hot", bf(bf(br, 3), 2)), rotRR, idNode), idNode),
        ),
        chooseTree(isTag("Node", bf(br, 3)), chooseTree(isTag("Hot", bf(bf(br, 3), 2)), rotRR, idNode), idNode),
      ),
      idNode,
    ),
    idNode,
  );
  const balBody = chooseTree(
    isTag("Cool", bc),
    chooseTree(
      isTag("Node", bl),
      chooseTree(
        isTag("Hot", bf(bl, 2)),
        chooseTree(
          isTag("Node", bf(bl, 1)),
          chooseTree(
            isTag("Hot", bf(bf(bl, 1), 2)),
            rotLL,
            chooseTree(
              isTag("Node", bf(bl, 3)),
              chooseTree(isTag("Hot", bf(bf(bl, 3), 2)), rotLR, checkRight),
              checkRight,
            ),
          ),
          chooseTree(
            isTag("Node", bf(bl, 3)),
            chooseTree(isTag("Hot", bf(bf(bl, 3), 2)), rotLR, checkRight),
            checkRight,
          ),
        ),
        checkRight,
      ),
      checkRight,
    ),
    idNode,
  );

  const ix = loc(C.Int.value, "x", 0),
    it = loc(treeTy, "t", 1);
  // Use identity Construct on duplicate key (matching PureScript `otherwise = T c a y b`).
  const insBody = chooseTree(
    isTag("Void", it),
    eNode(ix, eVoid(), eHot(), eVoid()),
    chooseTree(
      ord2(S.OpLt.value, ix, bf(it, 0)),
      bCall("fixup", balTy, [bf(it, 0), bCall("putRec", insTy, [ix, bf(it, 1)]), bf(it, 2), bf(it, 3)]),
      chooseTree(
        ord2(S.OpGt.value, ix, bf(it, 0)),
        bCall("fixup", balTy, [bf(it, 0), bf(it, 1), bf(it, 2), bCall("putRec", insTy, [ix, bf(it, 3)])]),
        eNode(bf(it, 0), bf(it, 1), bf(it, 2), bf(it, 3)),
      ),
    ),
  );

  const putBody = typed(
    treeTy,
    expr(
      new S.Let(
        new Just("res"),
        2,
        bCall("putRec", insTy, [ix, it]),
        chooseTree(
          isTag("Node", loc(treeTy, "res", 2)),
          eNode(bf(loc(treeTy, "res", 2), 0), bf(loc(treeTy, "res", 2), 1), eCool(), bf(loc(treeTy, "res", 2), 3)),
          eVoid(),
        ),
      ),
    ),
  );

  const bn = loc(C.Int.value, "n", 0),
    bt = loc(treeTy, "acc", 1);
  const buildBody = chooseTree(
    ord2(S.OpEq.value, bn, literal(0)),
    bt,
    bCall("grow", insTy, [sub1(bn), bCall("put", insTy, [bn, bt])]),
  );

  const entryEmpty = bAbs(
    new C.Func([C.Int.value], treeTy),
    [["n", 0]],
    bCall("grow", insTy, [loc(C.Int.value, "n", 0), eVoid()]),
  );
  const entryNonEmpty = bAbs(
    new C.Func([C.Int.value], treeTy),
    [["n", 0]],
    bCall("grow", insTy, [loc(C.Int.value, "n", 0), eNode(literal(999), eVoid(), eHot(), eVoid())]),
  );

  const htTy = new C.Func([treeTy], C.Int.value);
  const htT = loc(treeTy, "t", 0);
  const htL = loc(C.Int.value, "hl", 1),
    htR = loc(C.Int.value, "hr", 2);
  const htCall = (arg) =>
    typed(C.Int.value, expr(new S.App(typed(htTy, expr(new S.Var(new C.Qualified(new Just(mod), "height")))), [arg])));
  const htMax = typed(C.Int.value, expr(new S.Branch([new S.Pair(ord2(S.OpGt.value, htL, htR), htL)], htR)));
  const htAdd = typed(C.Int.value, expr(new S.PrimOp(new S.Op2(new S.OpIntNum(S.OpAdd.value), literal(1), htMax))));
  const htLetR = typed(C.Int.value, expr(new S.Let(new Just("hr"), 2, htCall(bf(htT, 3)), htAdd)));
  const htLetL = typed(C.Int.value, expr(new S.Let(new Just("hl"), 1, htCall(bf(htT, 1)), htLetR)));
  const htBody = typed(
    C.Int.value,
    expr(
      new S.Branch(
        [new S.Pair(isTag("Void", htT), literal(0)), new S.Pair(isTag("Node", htT), htLetL)],
        expr(new S.Fail("exhausted")),
      ),
    ),
  );

  const srcMod = {
    name: mod,
    bindings: [
      {
        recursive: false,
        bindings: [
          new Tuple(
            "fixup",
            bAbs(
              balTy,
              [
                ["k", 0],
                ["l", 1],
                ["c", 2],
                ["r", 3],
              ],
              balBody,
            ),
          ),
        ],
      },
      {
        recursive: true,
        bindings: [
          new Tuple(
            "putRec",
            bAbs(
              insTy,
              [
                ["x", 0],
                ["t", 1],
              ],
              insBody,
            ),
          ),
        ],
      },
      {
        recursive: false,
        bindings: [
          new Tuple(
            "put",
            bAbs(
              insTy,
              [
                ["x", 0],
                ["t", 1],
              ],
              putBody,
            ),
          ),
        ],
      },
      {
        recursive: true,
        bindings: [
          new Tuple(
            "grow",
            bAbs(
              insTy,
              [
                ["n", 0],
                ["acc", 1],
              ],
              buildBody,
            ),
          ),
        ],
      },
      { recursive: true, bindings: [new Tuple("height", bAbs(htTy, [["t", 0]], htBody))] },
      { recursive: false, bindings: [new Tuple("runEmpty", entryEmpty), new Tuple("runSeeded", entryNonEmpty)] },
    ],
    comments: [],
    imports: emptySet,
    exports: emptySet,
    reExports: emptySet,
    dataTypes: emptyMap,
    dataDecls: [
      {
        name: "Shade",
        vars: [],
        constructors: [
          { name: "Hot", fields: [] },
          { name: "Cool", fields: [] },
        ],
      },
      {
        name: "BTree",
        vars: [],
        constructors: [
          { name: "Void", fields: [] },
          { name: "Node", fields: bFields },
        ],
      },
    ],
    classDecls: [],
    foreign: emptyMap,
    implementations: emptyMap,
    directives: emptyMap,
  };
  const generated = CodeGen.translate(bMeta)(srcMod);
  assert.match(generated, /___gopurs_owned_grow_0_fast/);
  assert.match(generated, /___gopurs_owned_putRec_0_fast/);
  assert.match(generated, /___gopurs_owned_putRec_0_fast_overflow/);
  assert.match(generated, /__dirMask/);
  const heightFn = generated.slice(
    generated.indexOf("func Call_BalancedFixture_height("),
    generated.indexOf("func Call_BalancedFixture_height(") + 900,
  );
  assert.match(heightFn, /__nc_/, "nullable pointer ADT self-recursion should nil-guard pure child calls");
  // Empty caller selects _fast; non-Empty fresh caller stays on general owned worker!
  const runEmptyFn = generated.slice(
    generated.indexOf("func Call_BalancedFixture_runEmpty("),
    generated.indexOf("func Call_BalancedFixture_runSeeded("),
  );
  const runSeededFn = generated.slice(generated.indexOf("func Call_BalancedFixture_runSeeded("));
  assert.match(runEmptyFn, /___gopurs_owned_grow_0_fast/);
  assert.doesNotMatch(runSeededFn.slice(0, 300), /___gopurs_owned_grow_0_fast/);

  const directory = mkdtempSync(join(tmpdir(), "gopurs-balanced-loop-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  mkdirSync(join(directory, "purescript"));
  mkdirSync(join(directory, "gopurs_runtime"));
  writeFileSync(join(directory, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(directory, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(join(directory, "purescript/BalancedFixture.go"), generated);
  writeFileSync(
    join(directory, "main.go"),
    `package main
import (
    "fmt"
    p "gopurs/output/purescript"
)
type node = p.Constructor_BalancedFixture_Node
func eqTree(a, b *node) bool {
    if a == nil || b == nil { return a == b }
    return a.V0 == b.V0 && a.V2 == b.V2 && eqTree(a.V1, b.V1) && eqTree(a.V3, b.V3)
}
func refHeight(t *node) int64 {
    if t == nil { return 0 }
    l, r := refHeight(t.V1), refHeight(t.V3)
    if l > r { return l + 1 }
    return r + 1
}
func main() {
    hot := p.Call_BalancedFixture_putRec(1, nil).V2
    cool := p.Call_BalancedFixture_put(1, nil).V2
    for _, n := range []int64{0, 1, 2, 3, 4, 5, 7, 15, 31, 64, 200, 1025} {
        fast := p.Call_BalancedFixture_runEmpty(n)
        slow := p.Call_BalancedFixture_grow(n, nil)
        if !eqTree(fast, slow) { panic(fmt.Sprintf("mismatch at n=%d", n)) }
        if got, want := p.Call_BalancedFixture_height(fast), refHeight(fast); got != want {
            panic(fmt.Sprintf("height mismatch at n=%d: got %d want %d", n, got, want))
        }
        seededFast := p.Call_BalancedFixture_runSeeded(n)
        seededSlow := p.Call_BalancedFixture_grow(n, &node{Rc: 1, V0: 999, V2: hot})
        if !eqTree(seededFast, seededSlow) { panic(fmt.Sprintf("seeded mismatch at n=%d", n)) }
    }
    // Also exercise ascending, random and duplicate keys directly through putRec_fast vs persistent put
    var slab []node
    var pos int
    var fast, slow *node
    keys := []int64{1,2,3,4,5,6,7,8,9,10,5,3,100,-5,42,42,17,-99,0,88,77,66,55,44,33,22,11}
    for i := int64(0); i < 600; i++ { keys = append(keys, (i*37 + 13) % 251) }
    for _, k := range keys {
        fast = p.Call_BalancedFixture___gopurs_owned_putRec_0_fast(k, fast, &slab, &pos)
        if fast != nil { fast.V2 = cool }
        slow = p.Call_BalancedFixture_put(k, slow)
        if !eqTree(fast, slow) { panic(fmt.Sprintf("key=%d mismatch", k)) }
    }
    fmt.Println("balanced loop verified")
}
`,
  );
  const res = spawnSync("go", ["run", "."], {
    cwd: directory,
    encoding: "utf8",
    timeout: 30_000,
    env: { ...process.env, GOWORK: "off" },
  });
  assert.ifError(res.error);
  assert.equal(res.status, 0, res.stdout + res.stderr);
  assert.equal(res.stdout, "balanced loop verified\n");

  // Negative check: a shadowed balancer where a Hot left sibling returns idNode
  // instead of falling through to checkRight must be rejected by verifySideIndependent.
  const shadowedBalBody = chooseTree(
    isTag("Cool", bc),
    chooseTree(
      isTag("Node", bl),
      chooseTree(
        isTag("Hot", bf(bl, 2)),
        chooseTree(
          isTag("Node", bf(bl, 1)),
          chooseTree(
            isTag("Hot", bf(bf(bl, 1), 2)),
            rotLL,
            chooseTree(isTag("Node", bf(bl, 3)), chooseTree(isTag("Hot", bf(bf(bl, 3), 2)), rotLR, idNode), idNode),
          ),
          chooseTree(isTag("Node", bf(bl, 3)), chooseTree(isTag("Hot", bf(bf(bl, 3), 2)), rotLR, idNode), idNode),
        ),
        checkRight,
      ),
      checkRight,
    ),
    idNode,
  );
  const shadowedMod = {
    ...srcMod,
    bindings: [
      {
        recursive: false,
        bindings: [
          new Tuple(
            "fixup",
            bAbs(
              balTy,
              [
                ["k", 0],
                ["l", 1],
                ["c", 2],
                ["r", 3],
              ],
              shadowedBalBody,
            ),
          ),
        ],
      },
      ...srcMod.bindings.slice(1),
    ],
  };
  const shadowedGenerated = CodeGen.translate(bMeta)(shadowedMod);
  assert.doesNotMatch(shadowedGenerated, /___gopurs_owned_grow_0_fast/);
});
