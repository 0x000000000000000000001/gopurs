import { withReboxFields } from "../../harness/codegen-metadata.mjs";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { empty as emptyMap, insert } from "../../../output/Data.Map/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { ordString } from "../../../output/Data.Ord/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as CodeGen from "../../../output/Gopurs.Codegen.CodeGen/index.js";
import { optimizeFunctionProducers } from "../../../output/Gopurs.Opt.Fusion.FunctionFusion/index.js";
import { sanitizeName } from "../../../output/Gopurs.Ast.GoAst/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { NeutralExpr } from "../../../output/PureScript.Backend.Optimizer.Semantics/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";

const moduleName = "CountingFixture";
const intType = C.Int.value;
const callbackType = new C.Func([intType], intType);
const iteratorType = new C.Func([callbackType, intType], intType);
const producerType = new C.Func([intType, callbackType, intType], intType);
const expr = (syntax) => new NeutralExpr(syntax);
const typed = (type, value) => expr(new S.Typed(type, value));
const local = (type, level) => typed(type, expr(new S.Local(Nothing.value, level)));
const integer = (value) => typed(intType, expr(new S.Lit(new C.LitInt(value))));
const variable = (name, module = moduleName) =>
  expr(new S.Var(new C.Qualified(module === null ? Nothing.value : new Just(module), name)));
const apply = (type, fn, ...args) => typed(type, expr(new S.App(fn, args)));
const lambda = (type, levels, body) =>
  typed(
    type,
    expr(
      new S.Abs(
        levels.map((level) => new Tuple(Nothing.value, level)),
        body,
      ),
    ),
  );
const binary = (type, operator, left, right) => typed(type, expr(new S.PrimOp(new S.Op2(operator, left, right))));
const identity = () => lambda(iteratorType, [10, 11], local(intType, 11));
const bindings = (source) => source.bindings.flatMap((group) => group.bindings);
const binding = (source, name) => bindings(source).find((pair) => pair.value0 === name).value1;
const strip = (value) =>
  value instanceof S.Typed ? strip(value.value1) : value instanceof S.TypeApp ? strip(value.value0) : value;
const metadata = withReboxFields({
  elidedCtors: emptySet,
  ctorTypes: emptyMap,
  pointerAdtPaths: emptyMap,
  pointerAdtNodes: emptySet,
  pointerAdtLeaves: emptyMap,
  enumAdts: emptySet,
  enumCtors: emptySet,
  globalTypes: emptyMap,
  globalFunctions: emptyMap,
  classDeclsFields: emptyMap,
});

function fixture(options = {}) {
  const {
    name = "repeat",
    base = variable("empty"),
    step = 1,
    reversed = false,
    recursive = true,
    self = variable(name),
    wrap = (value) => value,
    outerType = producerType,
    bodyWrap = (value) => value,
    annotation = true,
  } = options;
  const n = local(intType, 0),
    f = local(callbackType, 2),
    x = local(intType, 3);
  const previous = options.previous ?? apply(intType, local(iteratorType, 1), f, x);
  const body = options.body ?? apply(intType, f, previous);
  const returned = options.returned ?? lambda(iteratorType, [2], lambda(callbackType, [3], body));
  const built = apply(
    iteratorType,
    typed(producerType, self),
    binary(intType, new S.OpIntNum(S.OpSubtract.value), n, integer(step)),
  );
  const condition = binary(
    C.Boolean.value,
    new S.OpIntOrd(S.OpEq.value),
    ...(reversed ? [integer(0), n] : [n, integer(0)]),
  );
  const bodyExpr = bodyWrap(
    typed(
      iteratorType,
      expr(
        new S.Branch(
          [new S.Pair(condition, typed(iteratorType, base))],
          typed(iteratorType, expr(new S.Let(Nothing.value, 1, built, returned))),
        ),
      ),
    ),
  );
  const abstraction = expr(new S.Abs([new Tuple(Nothing.value, 0)], bodyExpr));
  const producer = wrap(annotation ? typed(outerType, abstraction) : abstraction);
  return {
    name: moduleName,
    bindings: [
      { recursive: false, bindings: [new Tuple("empty", options.identity ?? identity())] },
      { recursive, bindings: [new Tuple(name, producer)] },
    ],
    comments: [],
    imports: emptySet,
    exports: emptySet,
    reExports: emptySet,
    dataTypes: emptyMap,
    dataDecls: [],
    classDecls: [],
    foreign: emptyMap,
    implementations: emptyMap,
    directives: emptyMap,
  };
}

function optimized(source) {
  const before = JSON.stringify(source);
  const result = optimizeFunctionProducers(source);
  assert.equal(JSON.stringify(source), before, "the input IR must remain immutable");
  return result;
}

function workerNames(source, result) {
  const originalNames = new Set(bindings(source).map((pair) => pair.value0));
  return bindings(result)
    .map((pair) => pair.value0)
    .filter((name) => !originalNames.has(name));
}

for (const [label, options] of [
  ["an unrelated producer name and reversed zero guard", { name: "assemble", reversed: true }],
  [
    "grouped arrows and a TypeApp wrapper",
    {
      outerType: new C.Func([intType], iteratorType),
      wrap: (value) => expr(new S.TypeApp(value, intType)),
    },
  ],
  ["an unqualified recursive name", { self: variable("repeat", null) }],
  [
    "an inline identity and flattened callback arguments",
    {
      base: identity(),
      returned: lambda(
        iteratorType,
        [2, 3],
        apply(
          intType,
          local(callbackType, 2),
          apply(intType, local(iteratorType, 1), local(callbackType, 2), local(intType, 3)),
        ),
      ),
    },
  ],
  [
    "a polymorphic identity",
    (() => {
      const typeVariable = new C.TypeVar("element");
      const polyType = new C.Func([new C.Func([typeVariable], typeVariable), typeVariable], typeVariable);
      return {
        identity: typed(new C.ForAll(["element"], polyType), lambda(polyType, [10, 11], local(typeVariable, 11))),
      };
    })(),
  ],
  [
    "a tail-order callback composition prev f (f x)",
    {
      body: apply(
        intType,
        local(iteratorType, 1),
        local(callbackType, 2),
        apply(intType, local(callbackType, 2), local(intType, 3)),
      ),
    },
  ],
]) {
  test(`counted function fusion accepts ${label}`, () => {
    const source = fixture(options);
    const result = optimized(source);
    assert.equal(workerNames(source, result).length, 1, "a single loop worker must be introduced");
    assert.notDeepEqual(binding(result, options.name ?? "repeat"), binding(source, options.name ?? "repeat"));
    assert.deepEqual(binding(result, "empty"), binding(source, "empty"));
  });
}

test("the negative counter path retains the original producer body", () => {
  const source = fixture();
  const result = optimized(source);
  const originalBody = strip(binding(source, "repeat")).value1;
  const rewrittenBody = strip(strip(binding(result, "repeat")).value1);
  assert.ok(rewrittenBody instanceof S.Branch);
  assert.equal(rewrittenBody.value0.length, 1);
  assert.deepEqual(
    rewrittenBody.value1,
    originalBody,
    "the divergent negative path must not be replaced with an identity iterator",
  );
  const condition = strip(rewrittenBody.value0[0].value0);
  assert.ok(condition instanceof S.PrimOp);
  assert.ok(condition.value0 instanceof S.Op2);
  assert.deepEqual(condition.value0.value0, new S.OpIntOrd(S.OpGte.value));
  assert.deepEqual(condition.value0.value1, local(intType, 0));
  assert.deepEqual(condition.value0.value2, integer(0));
});

for (const [label, options, mutate = (source) => source] of [
  ["a non-recursive group", { recursive: false }],
  ["an absent producer type", { annotation: false }],
  ["a Number counter", { outerType: new C.Func([C.Number.value, callbackType, intType], intType) }],
  ["a decrement by two", { step: 2 }],
  ["an increment", { step: -1 }],
  ["a call to another function", { self: variable("different") }],
  ["a recursive name in another module", { self: variable("repeat", "OtherModule") }],
  ["an identity name in another module", { base: variable("empty", "OtherModule") }],
  ["an unknown identity name", { base: variable("unknown") }],
  ["a constant base result", { identity: lambda(iteratorType, [10, 11], integer(7)) }],
  [
    "a base that invokes the callback",
    { base: lambda(iteratorType, [10, 11], apply(intType, local(callbackType, 10), local(intType, 11))) },
  ],
  ["a missing recursive application", { body: apply(intType, local(callbackType, 2), local(intType, 3)) }],
  [
    "a counter captured as the seed",
    { previous: apply(intType, local(iteratorType, 1), local(callbackType, 2), local(intType, 0)) },
  ],
  [
    "a modified callback",
    { previous: apply(intType, local(iteratorType, 1), variable("otherCallback"), local(intType, 3)) },
  ],
  [
    "an incompatible nested annotation",
    {
      previous: typed(
        C.Number.value,
        apply(intType, local(iteratorType, 1), local(callbackType, 2), local(intType, 3)),
      ),
    },
  ],
  [
    "extra work while constructing the iterator",
    { bodyWrap: (body) => expr(new S.Let(Nothing.value, 9, apply(intType, variable("opaque"), integer(0)), body)) },
  ],
  [
    "a group with multiple recursive bindings",
    {},
    (source) => ({
      ...source,
      bindings: [
        source.bindings[0],
        { recursive: true, bindings: [...source.bindings[1].bindings, new Tuple("mutual", integer(0))] },
      ],
    }),
  ],
]) {
  test(`counted function fusion rejects ${label}`, () => {
    const source = mutate(fixture(options));
    assert.deepEqual(
      optimized(source),
      source,
      "an unsupported producer must retain its complete original implementation",
    );
  });
}

for (const collision of ["binding", "sanitized binding", "foreign"]) {
  test(`counted function worker avoids a ${collision} collision`, () => {
    const source = fixture(collision === "sanitized binding" ? { name: "repeat$" } : {});
    const [firstWorker] = workerNames(source, optimized(source));
    assert.ok(firstWorker);
    // Go escapes punctuation; this distinct source name deliberately
    // occupies the same generated identifier.
    const reserved = collision === "sanitized binding" ? firstWorker.replaceAll("$", "_dollar_") : firstWorker;
    if (collision === "sanitized binding") assert.notEqual(reserved, firstWorker);
    assert.equal(sanitizeName(reserved), sanitizeName(firstWorker));
    const userValue = integer(42);
    if (collision === "foreign") {
      source.foreign = insert(ordString)(reserved)(intType)(emptyMap);
    } else {
      source.bindings.push({ recursive: false, bindings: [new Tuple(reserved, userValue)] });
    }
    const result = optimized(source);
    const names = workerNames(source, result);
    assert.equal(names.length, 1);
    assert.notEqual(sanitizeName(names[0]), sanitizeName(reserved));
    if (collision === "foreign") assert.deepEqual(result.foreign, source.foreign);
    else assert.deepEqual(binding(result, reserved), userValue);
    const emitted = bindings(result).map((pair) => sanitizeName(pair.value0));
    assert.equal(new Set(emitted).size, emitted.length);
  });
}

function runGenerated(t, body) {
  const source = fixture();
  const names = workerNames(source, optimized(source));
  assert.equal(names.length, 1, "the runtime checks must exercise the optimized producer");
  const code = CodeGen.translate(metadata)(source);
  assert.ok(
    code.includes(`func Call_${moduleName}_${sanitizeName(names[0])}(`),
    "the actual code generator must include the recognized loop worker",
  );
  const directory = mkdtempSync(join(tmpdir(), "gopurs-counted-functions-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  mkdirSync(join(directory, "purescript"));
  mkdirSync(join(directory, "gopurs_runtime"));
  writeFileSync(join(directory, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(directory, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(join(directory, `purescript/${moduleName}.go`), code);
  writeFileSync(
    join(directory, "main.go"),
    `package main
import (
    "fmt"
    "reflect"
    "gopurs/output/gopurs_runtime"
    "gopurs/output/purescript"
)
func check(got, want int64) {
    if got != want { panic(fmt.Sprintf("got %d; want %d", got, want)) }
}
func main() {
    _ = reflect.DeepEqual
${body}
    fmt.Println("counted iterator verified")
}
`,
  );
  const result = spawnSync("go", ["run", "."], {
    cwd: directory,
    encoding: "utf8",
    timeout: 30_000,
    env: {
      ...process.env,
      GOWORK: "off",
      GOCACHE: process.env.GOCACHE ?? join(tmpdir(), "gopurs-counted-tests-go-cache"),
    },
  });
  assert.ifError(result.error);
  assert.equal(result.status, 0, result.stdout + result.stderr);
  assert.equal(result.stdout, "counted iterator verified\n");
}

test("generated iterators preserve zero, saved values, partial applications and callback order", (t) => {
  runGenerated(
    t,
    `
    for n := int64(0); n <= 12; n++ {
        saved := purescript.Call_CountingFixture_repeat(n)
        var observed []int64
        callback := gopurs_runtime.Func(func(value gopurs_runtime.Value) gopurs_runtime.Value {
            observed = append(observed, value.IntVal)
            return gopurs_runtime.Int(value.IntVal * 2 + 1)
        })
        partial := gopurs_runtime.Apply(saved, callback)
        if len(observed) != 0 { panic("a partial application evaluated its callback") }
        for _, seed := range []int64{2, -3, 7} {
            observed = nil
            var expected []int64
            want := seed
            for count := int64(0); count < n; count++ {
                expected = append(expected, want)
                want = want * 2 + 1
            }
            check(gopurs_runtime.Apply(partial, gopurs_runtime.Int(seed)).IntVal, want)
            if !reflect.DeepEqual(observed, expected) { panic("partial callback order changed") }
            observed = nil
            check(gopurs_runtime.Apply2(saved, callback, gopurs_runtime.Int(seed)).IntVal, want)
            if !reflect.DeepEqual(observed, expected) { panic("saved callback order changed") }
        }
        other := gopurs_runtime.Func(func(value gopurs_runtime.Value) gopurs_runtime.Value {
            return gopurs_runtime.Int(value.IntVal - 3)
        })
        check(gopurs_runtime.Apply2(saved, other, gopurs_runtime.Int(20)).IntVal, 20 - 3*n)
        // Compositions retain their higher-order meaning when both iterators
        // are reusable values, with the callback partially applied to one.
        inner := purescript.Call_CountingFixture_repeat(3)
        composed := gopurs_runtime.Apply(inner, other)
        check(gopurs_runtime.Apply2(saved, composed, gopurs_runtime.Int(20)).IntVal, 20 - 9*n)
    }
    never := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
        panic("zero must not call the callback")
    })
    zero := purescript.Call_CountingFixture_repeat(0)
    check(gopurs_runtime.Apply2(zero, never, gopurs_runtime.Int(37)).IntVal, 37)
`,
  );
});

test("generated iterators defer callback failure until the same invocation", (t) => {
  runGenerated(
    t,
    `
    calls := int64(0)
    callback := gopurs_runtime.Func(func(value gopurs_runtime.Value) gopurs_runtime.Value {
        calls++
        if calls == 3 { panic("third callback") }
        return gopurs_runtime.Int(value.IntVal + 4)
    })
    saved := purescript.Call_CountingFixture_repeat(5)
    partial := gopurs_runtime.Apply(saved, callback)
    check(calls, 0)
    func() {
        defer func() {
            if got := recover(); got != "third callback" { panic(fmt.Sprintf("unexpected panic: %v", got)) }
        }()
        gopurs_runtime.Apply(partial, gopurs_runtime.Int(10))
        panic("the callback failure disappeared")
    }()
    check(calls, 3)
    check(gopurs_runtime.Apply(partial, gopurs_runtime.Int(10)).IntVal, 30)
    check(calls, 8)
`,
  );
});

test("CountedIntIterator, ComposeCountedIntIterators, overflow guard and native int64 callback dispatch", (t) => {
  runGenerated(
    t,
    `
    var observed []int64
    nativeInc := gopurs_runtime.WithFunctionData(
        gopurs_runtime.Func(func(v gopurs_runtime.Value) gopurs_runtime.Value {
            observed = append(observed, v.IntVal)
            return gopurs_runtime.Int(v.IntVal + 1)
        }),
        func(x int64) int64 {
            observed = append(observed, x)
            return x + 1
        },
    )
    c3 := purescript.Call_CountingFixture_repeat(3)
    c4 := purescript.Call_CountingFixture_repeat(4)
    c0 := purescript.Call_CountingFixture_repeat(0)
    fallbackCalled := false
    fallback := gopurs_runtime.Func2(func(f, x gopurs_runtime.Value) gopurs_runtime.Value {
        fallbackCalled = true
        return gopurs_runtime.Apply2(c3, gopurs_runtime.Apply(c4, f), x)
    })

    // Flattened composition: (c3 o c4)(nativeInc)(10) == 22 in exact order
    comp := gopurs_runtime.ComposeCountedIntIterators(c3, c4, fallback)
    check(gopurs_runtime.Apply2(comp, nativeInc, gopurs_runtime.Int(10)).IntVal, 22)
    if fallbackCalled { panic("expected flattened composition without fallback") }
    if len(observed) != 12 || observed[0] != 10 || observed[11] != 21 {
        panic(fmt.Sprintf("unexpected callback trace: %v", observed))
    }

    // Nested composition: ((c3 o c4) o c3)(nativeInc)(0) == 36
    observed = nil
    comp2 := gopurs_runtime.ComposeCountedIntIterators(comp, c3, fallback)
    check(gopurs_runtime.Apply2(comp2, nativeInc, gopurs_runtime.Int(0)).IntVal, 36)
    if len(observed) != 36 { panic(fmt.Sprintf("expected 36 calls, got %d", len(observed))) }

    // Zero composition (0 * 4 and 4 * 0) must not invoke callback
    never := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
        panic("zero composition must not invoke callback")
    })
    check(gopurs_runtime.Apply2(gopurs_runtime.ComposeCountedIntIterators(c0, c4, fallback), never, gopurs_runtime.Int(99)).IntVal, 99)
    check(gopurs_runtime.Apply2(gopurs_runtime.ComposeCountedIntIterators(c4, c0, fallback), never, gopurs_runtime.Int(77)).IntVal, 77)

    // Non-counted operand falls back cleanly
    nonCounted := gopurs_runtime.Func2(func(f, x gopurs_runtime.Value) gopurs_runtime.Value {
        return gopurs_runtime.Apply(f, gopurs_runtime.Apply(f, x))
    })
    fbHit := false
    fb := gopurs_runtime.Func2(func(f, x gopurs_runtime.Value) gopurs_runtime.Value {
        fbHit = true
        return gopurs_runtime.Int(1234)
    })
    check(gopurs_runtime.Apply2(gopurs_runtime.ComposeCountedIntIterators(nonCounted, c3, fb), never, gopurs_runtime.Int(0)).IntVal, 1234)
    if !fbHit { panic("non-counted composition must use fallback") }

    // Overflow guard: (1<<40) * (1<<40) overflows int64 and must delegate to fallback
    hugeA := gopurs_runtime.CountedIntIterator(1<<40, fallback)
    hugeB := gopurs_runtime.CountedIntIterator(1<<40, fallback)
    overflowHit := false
    overflowFb := gopurs_runtime.Func2(func(f, x gopurs_runtime.Value) gopurs_runtime.Value {
        overflowHit = true
        return gopurs_runtime.Int(5678)
    })
    check(gopurs_runtime.Apply2(gopurs_runtime.ComposeCountedIntIterators(hugeA, hugeB, overflowFb), never, gopurs_runtime.Int(0)).IntVal, 5678)
    if !overflowHit { panic("int64 product overflow must use fallback") }

    // Negative count must not attach counted metadata
    negHit := false
    negRaw := gopurs_runtime.Func2(func(f, x gopurs_runtime.Value) gopurs_runtime.Value {
        negHit = true
        return gopurs_runtime.Int(-1)
    })
    negIter := gopurs_runtime.CountedIntIterator(-5, negRaw)
    negFbHit := false
    negFb := gopurs_runtime.Func2(func(f, x gopurs_runtime.Value) gopurs_runtime.Value {
        negFbHit = true
        return gopurs_runtime.Int(-2)
    })
    check(gopurs_runtime.Apply2(gopurs_runtime.ComposeCountedIntIterators(negIter, c3, negFb), never, gopurs_runtime.Int(0)).IntVal, -2)
    if !negFbHit || negHit { panic("negative count must not attach counted metadata") }

    // IntAddFunc exact modulo-2^32 arithmetic (positive, negative, MinInt32, 0 iterations, partial apply)
    inc1 := gopurs_runtime.IntAddFunc(1)
    dec3 := gopurs_runtime.IntAddFunc(-3)
    minVal := int32(-2147483648)
    minDelta := gopurs_runtime.IntAddFunc(int64(-minVal))
    check(gopurs_runtime.Apply(inc1, gopurs_runtime.Int(41)).IntVal, 42)
    check(gopurs_runtime.Apply(inc1, gopurs_runtime.Int(2147483647)).IntVal, -2147483648)
    check(gopurs_runtime.Apply(dec3, gopurs_runtime.Int(10)).IntVal, 7)
    check(gopurs_runtime.Apply(minDelta, gopurs_runtime.Int(5)).IntVal, int64(int32(5)-minVal))

    // Zero iterations must preserve exact wide int64 seed without int32 narrowing
    check(gopurs_runtime.Apply2(c0, inc1, gopurs_runtime.Int(int64(1)<<40)).IntVal, int64(1)<<40)
    // Partial application on IntAddFunc collapses without allocation
    p12 := gopurs_runtime.Apply(comp, inc1)
    check(gopurs_runtime.Apply(p12, gopurs_runtime.Int(100)).IntVal, 112)
    check(gopurs_runtime.Apply(gopurs_runtime.Apply(c3, p12), gopurs_runtime.Int(0)).IntVal, 36)

    // ComposeCountedIntIteratorsFast & AddCountedIntIteratorsFast:
    // - fast 31-bit path, wide 64-bit non-overflowing path, overflowing fallback, non-counted fallback
    f10 := purescript.Call_CountingFixture_repeat(10)
    f100 := gopurs_runtime.ComposeCountedIntIteratorsFast(f10, f10)
    f10k := gopurs_runtime.ComposeCountedIntIteratorsFast(f100, f100)
    f100k := gopurs_runtime.ComposeCountedIntIteratorsFast(f10k, f10)
    check(gopurs_runtime.Apply2(f100k, inc1, gopurs_runtime.Int(0)).IntVal, 100000)
    check(gopurs_runtime.Apply2(f100k, dec3, gopurs_runtime.Int(0)).IntVal, -300000)
    // Wide non-overflowing product (> 2^31): (1<<32) * 3 fits in int64 and wraps modulo 2^32 cleanly
    wideA := gopurs_runtime.CountedIntIteratorValue(1 << 32)
    wideB := gopurs_runtime.CountedIntIteratorValue(3)
    wideProd := gopurs_runtime.ComposeCountedIntIteratorsFast(wideA, wideB)
    check(gopurs_runtime.Apply2(wideProd, inc1, gopurs_runtime.Int(7)).IntVal, 7)
    // Overflowing product delegates to slow closure (verified via 0-step/small callback or custom fn)
    check(gopurs_runtime.Apply2(gopurs_runtime.ComposeCountedIntIteratorsFast(nonCounted, c3), inc1, gopurs_runtime.Int(0)).IntVal, 6)
    // Addition fast path + non-counted fallback + overflow guard
    added := gopurs_runtime.AddCountedIntIteratorsFast(c3, c4)
    check(gopurs_runtime.Apply2(added, inc1, gopurs_runtime.Int(10)).IntVal, 17)
    check(gopurs_runtime.Apply2(gopurs_runtime.AddCountedIntIteratorsFast(nonCounted, c3), inc1, gopurs_runtime.Int(0)).IntVal, 5)
    nearMax := gopurs_runtime.CountedIntIteratorValue(1 << 62)
    check(gopurs_runtime.Apply2(gopurs_runtime.AddCountedIntIteratorsFast(nearMax, nearMax), inc1, gopurs_runtime.Int(9)).IntVal, 9)

    // Polymorphic CountedIterApply on String values (not just Int!)
    appendBang := gopurs_runtime.Func(func(v gopurs_runtime.Value) gopurs_runtime.Value {
        return gopurs_runtime.Str(v.StrVal() + "!")
    })
    c5 := gopurs_runtime.CountedIntIteratorValue(5)
    gotStr := gopurs_runtime.Apply2(c5, appendBang, gopurs_runtime.Str("go")).StrVal()
    if gotStr != "go!!!!!" { panic("polymorphic string iteration got: " + gotStr) }
    partialStr := gopurs_runtime.Apply(c5, appendBang)
    if gopurs_runtime.Apply(partialStr, gopurs_runtime.Str("ok")).StrVal() != "ok!!!!!" {
        panic("polymorphic partial string iteration failed")
    }
    // SuccCountedIterOuterSlow & SuccCountedIterInnerSlow (counted + non-counted order)
    s4 := gopurs_runtime.SuccCountedIterOuterSlow(c3)
    check(gopurs_runtime.Apply2(s4, inc1, gopurs_runtime.Int(10)).IntVal, 14)
    s4b := gopurs_runtime.SuccCountedIterInnerSlow(c3)
    check(gopurs_runtime.Apply2(s4b, inc1, gopurs_runtime.Int(10)).IntVal, 14)
    var trace []string
    recF := gopurs_runtime.Func(func(v gopurs_runtime.Value) gopurs_runtime.Value {
        trace = append(trace, "f("+v.StrVal()+")")
        return gopurs_runtime.Str(v.StrVal() + "a")
    })
    customN := gopurs_runtime.Func2(func(f, x gopurs_runtime.Value) gopurs_runtime.Value {
        trace = append(trace, "n("+x.StrVal()+")")
        return gopurs_runtime.Str(x.StrVal() + "N")
    })
    trace = nil
    outOuter := gopurs_runtime.Apply2(gopurs_runtime.SuccCountedIterOuterSlow(customN), recF, gopurs_runtime.Str("x")).StrVal()
    if outOuter != "xNa" || !reflect.DeepEqual(trace, []string{"n(x)", "f(xN)"}) {
        panic(fmt.Sprintf("outer order mismatch: %q %v", outOuter, trace))
    }
    trace = nil
    outInner := gopurs_runtime.Apply2(gopurs_runtime.SuccCountedIterInnerSlow(customN), recF, gopurs_runtime.Str("x")).StrVal()
    if outInner != "xaN" || !reflect.DeepEqual(trace, []string{"f(x)", "n(xa)"}) {
        panic(fmt.Sprintf("inner order mismatch: %q %v", outInner, trace))
    }
`,
  );
});

test("polymorphic forall a producer, n <= 0 guard, zeroC/oneC/succC and TAST false-positive rejection", (t) => {
  const tvA = new C.TypeVar("a");
  const tvM = new C.TypeVar("m");
  const listA = new C.ADT("Data.List.List", ["Data", "List", "List"], [tvA]);
  const polyCb = new C.Func([tvA], tvA);
  const polyIter = new C.Func([polyCb, tvA], tvA);
  const polyProd = new C.ForAll(["a"], new C.Func([intType, polyCb, tvA], tvA));
  const polyIterForAll = new C.ForAll(["a"], polyIter);
  const n0 = local(intType, 0),
    f2 = local(polyCb, 2),
    x3 = local(tvA, 3);
  const prevApp = apply(tvA, local(polyIter, 1), f2, x3);
  const built = apply(
    polyIter,
    typed(polyProd, variable("repeatPoly")),
    binary(intType, new S.OpIntNum(S.OpSubtract.value), n0, integer(1)),
  );
  const condLte = binary(C.Boolean.value, new S.OpIntOrd(S.OpLte.value), n0, integer(0));
  const polyZero = typed(polyIterForAll, lambda(polyIter, [10, 11], local(tvA, 11)));
  const polyOne = typed(polyIterForAll, lambda(polyIter, [12, 13], apply(tvA, local(polyCb, 12), local(tvA, 13))));
  const polyProdExpr = typed(
    polyProd,
    expr(
      new S.Abs(
        [new Tuple(Nothing.value, 0)],
        typed(
          polyIter,
          expr(
            new S.Branch(
              [new S.Pair(condLte, typed(polyIter, variable("zeroPoly")))],
              typed(
                polyIter,
                expr(new S.Let(Nothing.value, 1, built, lambda(polyIter, [2, 3], apply(tvA, f2, prevApp)))),
              ),
            ),
          ),
        ),
      ),
    ),
  );

  // Non-endo polymorphic HOF with shape `\f x -> m (n f) x` (like foldMap / over):
  // must NOT emit ComposeCountedIntIteratorsSlow!
  const nonEndoInner = new C.Func([new C.Func([tvA], tvM), listA], tvM);
  const nonEndoType = new C.ForAll(
    ["a", "m"],
    new C.Func(
      [new C.Func([new C.Func([tvA], tvM), listA], tvM), new C.Func([new C.Func([tvA], tvM)], new C.Func([tvA], tvM))],
      nonEndoInner,
    ),
  );
  const nonEndoExpr = typed(
    nonEndoType,
    lambda(
      nonEndoType,
      [20, 21],
      lambda(
        nonEndoInner,
        [22, 23],
        apply(
          tvM,
          local(new C.Func([new C.Func([tvA], tvM), listA], tvM), 20),
          apply(
            new C.Func([tvA], tvM),
            local(new C.Func([new C.Func([tvA], tvM)], new C.Func([tvA], tvM)), 21),
            local(new C.Func([tvA], tvM), 22),
          ),
          local(listA, 23),
        ),
      ),
    ),
  );

  // Real endo succC combinator `\n f x -> f (n f x)` (top-level 3-arg)
  // and inner 2-arg lambda after a let binding (`let c = repeatPoly k in \f x -> f (c f x)`)
  const succType = new C.ForAll(["a"], new C.Func([polyIter, polyCb, tvA], tvA));
  const succExpr = typed(
    succType,
    lambda(
      succType,
      [30, 31, 32],
      apply(tvA, local(polyCb, 31), apply(tvA, local(polyIter, 30), local(polyCb, 31), local(tvA, 32))),
    ),
  );
  const succLetType = new C.ForAll(["a"], new C.Func([intType], polyIter));
  const succLetExpr = typed(
    succLetType,
    expr(
      new S.Abs(
        [new Tuple(Nothing.value, 40)],
        typed(
          polyIter,
          expr(
            new S.Let(
              Nothing.value,
              41,
              apply(polyIter, typed(polyProd, variable("repeatPoly")), local(intType, 40)),
              lambda(
                polyIter,
                [42, 43],
                apply(tvA, local(polyCb, 42), apply(tvA, local(polyIter, 41), local(polyCb, 42), local(tvA, 43))),
              ),
            ),
          ),
        ),
      ),
    ),
  );

  const mod = {
    name: moduleName,
    bindings: [
      { recursive: false, bindings: [new Tuple("zeroPoly", polyZero), new Tuple("onePoly", polyOne)] },
      { recursive: true, bindings: [new Tuple("repeatPoly", polyProdExpr)] },
      {
        recursive: false,
        bindings: [
          new Tuple("nonEndoCompose", nonEndoExpr),
          new Tuple("succPoly", succExpr),
          new Tuple("succLet", succLetExpr),
        ],
      },
    ],
    comments: [],
    imports: emptySet,
    exports: emptySet,
    reExports: emptySet,
    dataTypes: emptyMap,
    dataDecls: [],
    classDecls: [],
    foreign: emptyMap,
    implementations: emptyMap,
    directives: emptyMap,
  };

  const opt = optimized(mod);
  assert.equal(workerNames(mod, opt).length, 1, "polymorphic n<=0 producer must be fused");
  const code = CodeGen.translate(metadata)(mod);
  assert.ok(code.includes("CountedIterApply("), "polymorphic worker must dispatch through CountedIterApply");
  assert.ok(
    !code.includes("ComposeCountedIntIteratorsSlow"),
    "non-endo polymorphic HOF must NOT emit counted-iterator checks",
  );
  assert.ok(code.includes("SuccCountedIterOuterSlow"), "endo succC combinator must emit fast counted successor");

  const directory = mkdtempSync(join(tmpdir(), "gopurs-counted-poly-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  mkdirSync(join(directory, "purescript"));
  mkdirSync(join(directory, "gopurs_runtime"));
  writeFileSync(join(directory, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(directory, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(join(directory, `purescript/${moduleName}.go`), code);
  writeFileSync(
    join(directory, "main.go"),
    `package main
import (
    "fmt"
    "gopurs/output/gopurs_runtime"
    "gopurs/output/purescript"
)
func main() {
    z := purescript.Get_${moduleName}_zeroPoly()
    o := purescript.Get_${moduleName}_onePoly()
    if z.Type != gopurs_runtime.TypeCountedIntIter || z.IntVal != 0 { panic("zeroPoly not counted 0") }
    if o.Type != gopurs_runtime.TypeCountedIntIter || o.IntVal != 1 { panic("onePoly not counted 1") }
    s2 := gopurs_runtime.Apply(purescript.Get_${moduleName}_succPoly(), o)
    if s2.Type != gopurs_runtime.TypeCountedIntIter || s2.IntVal != 2 { panic("succPoly(onePoly) not counted 2") }
    s5 := purescript.Call_${moduleName}_succLet(4)
    if s5.Type != gopurs_runtime.TypeCountedIntIter || s5.IntVal != 5 { panic("succLet(4) not counted 5") }
    neg := purescript.Call_${moduleName}_repeatPoly(-5)
    if neg.Type != gopurs_runtime.TypeCountedIntIter || neg.IntVal != 0 { panic("n<=0 negative not counted 0") }
    r4 := purescript.Call_${moduleName}_repeatPoly(4)
    addExcl := gopurs_runtime.Func(func(v gopurs_runtime.Value) gopurs_runtime.Value {
        return gopurs_runtime.Str(v.StrVal() + "!")
    })
    if got := gopurs_runtime.Apply2(r4, addExcl, gopurs_runtime.Str("ps")).StrVal(); got != "ps!!!!" {
        panic("unexpected string result: " + got)
    }
    if got := gopurs_runtime.Apply2(r4, gopurs_runtime.IntAddFunc(7), gopurs_runtime.Int(10)).IntVal; got != 38 {
        panic(fmt.Sprintf("unexpected int result: %d", got))
    }
    fmt.Println("poly ok")
}
`,
  );
  const result = spawnSync("go", ["run", "."], {
    cwd: directory,
    encoding: "utf8",
    timeout: 30_000,
    env: {
      ...process.env,
      GOWORK: "off",
      GOCACHE: process.env.GOCACHE ?? join(tmpdir(), "gopurs-counted-tests-go-cache"),
    },
  });
  assert.ifError(result.error);
  assert.equal(result.status, 0, result.stdout + result.stderr);
  assert.equal(result.stdout, "poly ok\n");
});

test("counted-iterator DAG combinators fuse arbitrary helper networks with CSE, clamping, and overflow guards", (t) => {
  const metadata = withReboxFields({
    pointerAdtPaths: emptyMap,
    pointerAdtNodes: emptySet,
    pointerAdtLeaves: emptyMap,
    enumAdts: emptySet,
    enumCtors: emptySet,
    elidedCtors: emptySet,
    ctorTypes: emptyMap,
    classDeclsFields: emptyMap,
    globalTypes: emptyMap,
    globalFunctions: emptyMap,
  });
  const tvA = new C.TypeVar("a");
  const polyCb = new C.Func([tvA], tvA);
  const polyIter = new C.Func([polyCb, tvA], tvA);
  const polyProd = new C.Func([intType, polyCb, tvA], tvA);
  const twoParamIter = new C.Func([intType, intType, polyCb, tvA], tvA);
  const binCombTy = new C.Func([polyIter, polyIter, polyCb, tvA], tvA);

  const zero = lambda(polyIter, [1, 2], local(tvA, 2));
  // ZeroOrLess producer: n <= 0 -> zero else \f x -> f (prod (n-1) f x)
  const clampedProd = lambda(
    polyProd,
    [10],
    typed(
      polyIter,
      expr(
        new S.Branch(
          [
            new S.Pair(
              binary(C.Boolean.value, new S.OpIntOrd(S.OpLte.value), local(intType, 10), integer(0)),
              typed(polyIter, variable("zeroDag")),
            ),
          ],
          typed(
            polyIter,
            expr(
              new S.Let(
                Nothing.value,
                11,
                apply(
                  polyIter,
                  typed(polyProd, variable("clamped")),
                  binary(intType, new S.OpIntNum(S.OpSubtract.value), local(intType, 10), integer(1)),
                ),
                lambda(
                  polyIter,
                  [12, 13],
                  apply(tvA, local(polyCb, 12), apply(tvA, local(polyIter, 11), local(polyCb, 12), local(tvA, 13))),
                ),
              ),
            ),
          ),
        ),
      ),
    ),
  );
  // ZeroExact producer: n == 0 -> zero else \f x -> f (exact (n-1) f x)
  const exactProd = lambda(
    polyProd,
    [20],
    typed(
      polyIter,
      expr(
        new S.Branch(
          [
            new S.Pair(
              binary(C.Boolean.value, new S.OpIntOrd(S.OpEq.value), local(intType, 20), integer(0)),
              typed(polyIter, variable("zeroDag")),
            ),
          ],
          typed(
            polyIter,
            expr(
              new S.Let(
                Nothing.value,
                21,
                apply(
                  polyIter,
                  typed(polyProd, variable("exact")),
                  binary(intType, new S.OpIntNum(S.OpSubtract.value), local(intType, 20), integer(1)),
                ),
                lambda(
                  polyIter,
                  [22, 23],
                  apply(tvA, local(polyCb, 22), apply(tvA, local(polyIter, 21), local(polyCb, 22), local(tvA, 23))),
                ),
              ),
            ),
          ),
        ),
      ),
    ),
  );
  // Un-inlined mul and add combinators
  const mulComb = lambda(
    binCombTy,
    [30, 31, 32, 33],
    apply(tvA, local(polyIter, 30), apply(polyCb, local(polyIter, 31), local(polyCb, 32)), local(tvA, 33)),
  );
  const addComb = lambda(
    binCombTy,
    [34, 35, 36, 37],
    apply(
      tvA,
      local(polyIter, 34),
      local(polyCb, 36),
      apply(tvA, local(polyIter, 35), local(polyCb, 36), local(tvA, 37)),
    ),
  );
  // Helper 1 (ZeroOrLess + curried Abs): sqClamp n = let a = clamped n; b = clamped n in \f -> \x -> a (b f) x
  const sqClamp = lambda(
    polyProd,
    [40],
    typed(
      polyIter,
      expr(
        new S.Let(
          Nothing.value,
          41,
          apply(polyIter, typed(polyProd, variable("clamped")), local(intType, 40)),
          typed(
            polyIter,
            expr(
              new S.Let(
                Nothing.value,
                42,
                apply(polyIter, typed(polyProd, variable("clamped")), local(intType, 40)),
                lambda(
                  polyIter,
                  [43],
                  lambda(
                    new C.Func([tvA], tvA),
                    [44],
                    apply(
                      tvA,
                      local(polyIter, 41),
                      apply(polyCb, local(polyIter, 42), local(polyCb, 43)),
                      local(tvA, 44),
                    ),
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    ),
  );
  // Helper 2 (2 Int params + un-inlined mul/add): linComb a b = addComb (mulComb (exact a) (exact b)) (clamped a)
  const linComb = lambda(
    twoParamIter,
    [50, 51],
    apply(
      polyIter,
      typed(binCombTy, variable("addDag")),
      apply(
        polyIter,
        typed(binCombTy, variable("mulDag")),
        apply(polyIter, typed(polyProd, variable("exact")), local(intType, 50)),
        apply(polyIter, typed(polyProd, variable("exact")), local(intType, 51)),
      ),
      apply(polyIter, typed(polyProd, variable("clamped")), local(intType, 50)),
    ),
  );
  // Helper 3 (CSE chain): pow5Exact n = let q = mulDag (exact n) (exact n) in mulDag (mulDag q q) (exact n)
  const pow5Exact = lambda(
    polyProd,
    [60],
    typed(
      polyIter,
      expr(
        new S.Let(
          Nothing.value,
          61,
          apply(
            polyIter,
            typed(binCombTy, variable("mulDag")),
            apply(polyIter, typed(polyProd, variable("exact")), local(intType, 60)),
            apply(polyIter, typed(polyProd, variable("exact")), local(intType, 60)),
          ),
          apply(
            polyIter,
            typed(binCombTy, variable("mulDag")),
            apply(polyIter, typed(binCombTy, variable("mulDag")), local(polyIter, 61), local(polyIter, 61)),
            apply(polyIter, typed(polyProd, variable("exact")), local(intType, 60)),
          ),
        ),
      ),
    ),
  );

  const mod = {
    name: moduleName,
    bindings: [
      { recursive: false, bindings: [new Tuple("zeroDag", zero)] },
      { recursive: true, bindings: [new Tuple("clamped", clampedProd)] },
      { recursive: true, bindings: [new Tuple("exact", exactProd)] },
      {
        recursive: false,
        bindings: [
          new Tuple("mulDag", mulComb),
          new Tuple("addDag", addComb),
          new Tuple("sqClamp", sqClamp),
          new Tuple("linComb", linComb),
          new Tuple("pow5Exact", pow5Exact),
        ],
      },
    ],
    comments: [],
    imports: emptySet,
    exports: emptySet,
    reExports: emptySet,
    dataTypes: emptyMap,
    dataDecls: [],
    classDecls: [],
    foreign: emptyMap,
    implementations: emptyMap,
    directives: emptyMap,
  };

  const code = CodeGen.translate(metadata)(mod);
  assert.ok(code.includes(`Call_${moduleName}___gopurs_cold_counted_sqClamp`), "sqClamp must emit hot/cold DAG split");
  assert.ok(code.includes(`Call_${moduleName}___gopurs_cold_counted_linComb`), "linComb must emit hot/cold DAG split");
  assert.ok(
    code.includes(`Call_${moduleName}___gopurs_cold_counted_pow5Exact`),
    "pow5Exact must emit hot/cold DAG split",
  );

  const directory = mkdtempSync(join(tmpdir(), "gopurs-counted-dag-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  mkdirSync(join(directory, "purescript"));
  mkdirSync(join(directory, "gopurs_runtime"));
  writeFileSync(join(directory, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(directory, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(join(directory, `purescript/${moduleName}.go`), code);
  writeFileSync(
    join(directory, "main.go"),
    `package main
import (
    "fmt"
    "gopurs/output/gopurs_runtime"
    "gopurs/output/purescript"
)
func main() {
    if v := purescript.Call_${moduleName}_sqClamp(7); v.Type != gopurs_runtime.TypeCountedIntIter || v.IntVal != 49 {
        panic(fmt.Sprintf("sqClamp(7) = %+v", v))
    }
    if v := purescript.Call_${moduleName}_sqClamp(-5); v.Type != gopurs_runtime.TypeCountedIntIter || v.IntVal != 0 {
        panic(fmt.Sprintf("sqClamp(-5) = %+v", v))
    }
    if v := purescript.Call_${moduleName}_linComb(6, 7); v.Type != gopurs_runtime.TypeCountedIntIter || v.IntVal != 48 {
        panic(fmt.Sprintf("linComb(6,7) = %+v", v))
    }
    if v := purescript.Call_${moduleName}_pow5Exact(10); v.Type != gopurs_runtime.TypeCountedIntIter || v.IntVal != 100000 {
        panic(fmt.Sprintf("pow5Exact(10) = %+v", v))
    }
    // Overflow guard: 50000^2 >= 2^31 must fall back to cold without int64 wrap
    ov := purescript.Call_${moduleName}_sqClamp(50000)
    big := uint32(50000)
    expectedOv := int64(int32(big * big))
    if got := gopurs_runtime.Apply2(ov, gopurs_runtime.IntAddFunc(1), gopurs_runtime.Int(0)).IntVal; got != expectedOv {
        panic(fmt.Sprintf("sqClamp(50000) apply = %d, want %d", got, expectedOv))
    }
    fmt.Println("dag ok")
}
`,
  );
  const result = spawnSync("go", ["run", "-race", "."], {
    cwd: directory,
    encoding: "utf8",
    timeout: 30_000,
    env: {
      ...process.env,
      GOWORK: "off",
      GOCACHE: process.env.GOCACHE ?? join(tmpdir(), "gopurs-counted-tests-go-cache"),
    },
  });
  assert.ifError(result.error);
  assert.equal(result.status, 0, result.stdout + result.stderr);
  assert.equal(result.stdout, "dag ok\n");
});
