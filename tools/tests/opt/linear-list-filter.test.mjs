import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";
import { empty as emptyMap, insert } from "../../../output/Data.Map/index.js";
import { Just } from "../../../output/Data.Maybe/index.js";
import { ordString } from "../../../output/Data.Ord/index.js";
import { empty as emptySet, singleton } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as CodeGen from "../../../output/Gopurs.Codegen.CodeGen/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as LinearList from "../../../output/Gopurs.Opt.Linear.LinearList/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { NeutralExpr } from "../../../output/PureScript.Backend.Optimizer.Semantics/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";

const map = (entries) => entries.reduce((acc, [k, v]) => insert(ordString)(k)(v)(acc), emptyMap);
const expr = (syntax) => new NeutralExpr(syntax);
const typed = (ty, value) => expr(new S.Typed(ty, value));
const local = (name, level, ty) => typed(ty, expr(new S.Local(new Just(name), level)));
const integer = (n) => typed(C.Int.value, expr(new S.Lit(new C.LitInt(n))));
const qualified = (module, name) => new C.Qualified(new Just(module), name);
const globalVar = (module, name, ty) => typed(ty, expr(new S.Var(qualified(module, name))));
const apply = (ty, fn, ...args) => typed(ty, expr(new S.App(fn, args)));
const lambda = (ty, args, body) =>
  typed(
    ty,
    expr(
      new S.Abs(
        args.map(([name, level]) => new Tuple(new Just(name), level)),
        body,
      ),
    ),
  );
const bin = (ty, op, l, r) => typed(ty, expr(new S.PrimOp(new S.Op2(op, l, r))));

test("LinearList recognizes imported Data.List.Types.List and standalone consuming filter", (t) => {
  const intType = C.Int.value;
  const boolType = C.Boolean.value;
  const owner = "Data.List.Types";
  const ownerUnit = "Data_List_Types";
  const modName = "ImportedListProbe";
  const typeVarA = new C.TypeVar("a");
  const listType = new C.ADT(`${owner}.List`, ["Data", "List", "Types", "List"], [intType]);
  const declListType = new C.ADT(`${owner}.List`, ["Data", "List", "Types", "List"], [typeVarA]);
  const ctorNames = Go.constructorNames(ownerUnit)("Cons");
  const leafNames = Go.constructorNames(ownerUnit)("Nil");
  const ctor = (name, ...vals) =>
    typed(
      listType,
      expr(
        new S.CtorSaturated(
          qualified(owner, name),
          C.SumType.value,
          "List",
          name,
          vals.map((v, i) => new Tuple(`value${i}`, v)),
        ),
      ),
    );
  const field = (v, idx) =>
    typed(
      idx === 0 ? intType : listType,
      expr(
        new S.Accessor(
          v,
          new S.GetCtorField(qualified(owner, "Cons"), C.SumType.value, "List", "Cons", `value${idx}`, idx),
        ),
      ),
    );
  const tag = (name, v) => typed(boolType, expr(new S.PrimOp(new S.Op1(new S.OpIsTag(qualified(owner, name)), v))));
  const cases = (retTy, scrut, onNil, onCons) =>
    typed(
      retTy,
      expr(
        new S.Branch(
          [new S.Pair(tag("Nil", scrut), onNil), new S.Pair(tag("Cons", scrut), onCons)],
          expr(new S.Fail("exhausted")),
        ),
      ),
    );

  const transformType = new C.Func([listType], listType);
  const rangeType = new C.Func([intType, intType], listType);
  const rangeLoopType = new C.Func([intType, listType], listType);

  // Standalone direct-recursive filter: keepEvens Nil = Nil; keepEvens (Cons h t) = if h `mod` 2 == 0 then Cons h (keepEvens t) else keepEvens t
  const xs = local("xs", 0, listType);
  const isEven = bin(
    boolType,
    new S.OpIntOrd(S.OpEq.value),
    bin(intType, new S.OpIntNum(S.OpMod.value), field(xs, 0), integer(2)),
    integer(0),
  );
  const recTail = apply(listType, globalVar(modName, "keepEvens", transformType), field(xs, 1));
  const keepEvensFn = lambda(
    transformType,
    [["xs", 0]],
    cases(
      listType,
      xs,
      ctor("Nil"),
      typed(listType, expr(new S.Branch([new S.Pair(isEven, ctor("Cons", field(xs, 0), recTail))], recTail))),
    ),
  );

  // Range builder using imported Data.List.Types.Cons/Nil
  const rLo = local("lo", 0, intType),
    rHi = local("hi", 1, intType);
  const rGo = local("go", 2, rangeLoopType),
    rCurr = local("curr", 3, intType),
    rAcc = local("acc", 4, listType);
  const rLoop = lambda(
    rangeLoopType,
    [
      ["curr", 3],
      ["acc", 4],
    ],
    typed(
      listType,
      expr(
        new S.Branch(
          [new S.Pair(bin(boolType, new S.OpIntOrd(S.OpLt.value), rCurr, rLo), rAcc)],
          apply(
            listType,
            rGo,
            bin(intType, new S.OpIntNum(S.OpSubtract.value), rCurr, integer(1)),
            ctor("Cons", rCurr, rAcc),
          ),
        ),
      ),
    ),
  );
  const mkRangeFn = lambda(
    rangeType,
    [
      ["lo", 0],
      ["hi", 1],
    ],
    typed(listType, expr(new S.LetRec(2, [new Tuple("go", rLoop)], apply(listType, rGo, rHi, ctor("Nil"))))),
  );

  const freshFilterFn = lambda(
    rangeType,
    [
      ["lo", 0],
      ["hi", 1],
    ],
    apply(
      listType,
      globalVar(modName, "keepEvens", transformType),
      apply(listType, globalVar(modName, "mkRange", rangeType), local("lo", 0, intType), local("hi", 1, intType)),
    ),
  );

  const mod = {
    name: modName,
    bindings: [
      { recursive: true, bindings: [new Tuple("keepEvens", keepEvensFn)] },
      { recursive: false, bindings: [new Tuple("mkRange", mkRangeFn)] },
      { recursive: false, bindings: [new Tuple("freshEvens", freshFilterFn)] },
    ],
    comments: [],
    imports: emptySet,
    exports: emptySet,
    reExports: emptySet,
    dataTypes: emptyMap,
    dataDecls: [], // <-- EMPTY! List is imported, NOT local!
    classDecls: [],
    foreign: emptyMap,
    implementations: emptyMap,
    directives: emptyMap,
  };
  const metadata = withReboxFields({
    elidedCtors: emptySet,
    ctorTypes: map([
      [`${ownerUnit}.Cons`, { vars: ["a"], fields: [typeVarA, declListType] }],
      [`${ownerUnit}.Nil`, { vars: ["a"], fields: [] }],
    ]),
    pointerAdtPaths: map([[`${owner}.List`, { ctorName: "Cons", arity: 1, sharedPairs: [] }]]),
    pointerAdtNodes: singleton(ctorNames.baseStructName),
    pointerAdtLeaves: map([[leafNames.baseStructName, { nodeBaseStruct: ctorNames.baseStructName, nodeCtor: "Cons" }]]),
    enumAdts: emptySet,
    enumCtors: emptySet,
    globalTypes: emptyMap,
    globalFunctions: emptyMap,
    classDeclsFields: emptyMap,
  });

  const prepared = LinearList.prepare(metadata)(mod);
  assert.equal(
    prepared.declarations.length,
    1,
    "imported Data.List.Types.List standalone filter must emit a consuming worker",
  );
  const code = CodeGen.translate(metadata)(mod);
  assert.ok(
    code.includes("Call_ImportedListProbe_keepEvens__gopurs_linear_0("),
    "fresh call must dispatch to consuming filter worker",
  );
  assert.ok(code.includes("__prev.V1 = __cur"), "standalone filter must relink Cons cells in place");

  const dir = mkdtempSync(join(tmpdir(), "gopurs-imported-list-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  mkdirSync(join(dir, "purescript"));
  mkdirSync(join(dir, "gopurs_runtime"));
  writeFileSync(join(dir, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(dir, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(
    join(dir, "purescript/imported_types.go"),
    `package purescript
type Constructor_Data_List_Types_Cons[T0 any] struct {
    Rc int32
    V0 T0
    V1 *Constructor_Data_List_Types_Cons[T0]
}
`,
  );
  writeFileSync(join(dir, `purescript/${modName}.go`), code);
  writeFileSync(
    join(dir, "purescript/imported_test.go"),
    `package purescript
import ("reflect"; "testing")
func toSlice(xs *Constructor_Data_List_Types_Cons[int64]) []int64 {
    var out []int64
    for cur := xs; cur != nil; cur = cur.V1 { out = append(out, cur.V0) }
    return out
}
func TestImportedStandaloneFilter(t *testing.T) {
    got := toSlice(Call_${modName}_freshEvens(1, 10))
    want := []int64{2, 4, 6, 8, 10}
    if !reflect.DeepEqual(got, want) { t.Fatalf("got=%v want=%v", got, want) }
    if gotEmpty := toSlice(Call_${modName}_freshEvens(1, 1)); len(gotEmpty) != 0 {
        t.Fatalf("expected empty, got %v", gotEmpty)
    }
    // Verify consuming filter worker itself performs 0 allocations on an existing chain
    n1 := &Constructor_Data_List_Types_Cons[int64]{V0: 1}
    n2 := &Constructor_Data_List_Types_Cons[int64]{V0: 2}
    n3 := &Constructor_Data_List_Types_Cons[int64]{V0: 3}
    n4 := &Constructor_Data_List_Types_Cons[int64]{V0: 4}
    allocs := testing.AllocsPerRun(20, func() {
        n1.V1, n2.V1, n3.V1, n4.V1 = n2, n3, n4, nil
        res := Call_${modName}_keepEvens__gopurs_linear_0(n1)
        if res != n2 || res.V1 != n4 || res.V1.V1 != nil { panic("unexpected relink") }
    })
    if allocs != 0 { t.Fatalf("expected 0 allocs for in-place consuming filter, got %v", allocs) }
}
`,
  );
  const res = spawnSync("go", ["test", "-count=1", "-v", "./purescript"], {
    cwd: dir,
    encoding: "utf8",
    timeout: 60_000,
    env: { ...process.env, GOWORK: "off" },
  });
  assert.equal(res.status, 0, res.stdout + res.stderr);
});

test("LinearList recognizes inlined LetRec reverse-accumulating filter loops (hoisted and nested)", (t) => {
  const modName = "InlineFilterProbe";
  const intType = C.Int.value;
  const boolType = C.Boolean.value;
  const listType = new C.ADT("Data.List.Types.List", ["Data", "List", "Types", "List"], [intType]);
  const ctor = (name, ...vals) =>
    typed(
      listType,
      expr(
        new S.CtorSaturated(
          qualified("Data.List.Types", name),
          C.SumType.value,
          "List",
          name,
          vals.map((v, i) => new Tuple(`value${i}`, v)),
        ),
      ),
    );
  const field = (v, idx) =>
    typed(
      idx === 0 ? intType : listType,
      expr(
        new S.Accessor(
          v,
          new S.GetCtorField(qualified("Data.List.Types", "Cons"), C.SumType.value, "List", "Cons", `value${idx}`, idx),
        ),
      ),
    );
  const tag = (name, v) =>
    typed(boolType, expr(new S.PrimOp(new S.Op1(new S.OpIsTag(qualified("Data.List.Types", name)), v))));
  const cases = (retTy, scrut, onNil, onCons) =>
    typed(
      retTy,
      expr(
        new S.Branch(
          [new S.Pair(tag("Nil", scrut), onNil), new S.Pair(tag("Cons", scrut), onCons)],
          expr(new S.Fail("exhausted")),
        ),
      ),
    );

  const listFnTy = new C.Func([listType], listType);
  const goFnTy = new C.Func([listType, listType], listType);
  const rangeType = new C.Func([intType, intType], listType);
  const rangeLoopType = new C.Func([intType, listType], listType);
  const revRef = globalVar("Data.List", "reverse", listFnTy);

  // Build an inlined sieve-like recursive function with hoisted LetRec reverse-accumulating filter:
  //   prune xs = case xs of
  //     Nil -> Nil
  //     Cons h t ->
  //       let rec go ys acc = case ys of
  //         Nil -> let rec rev rs ra = case rs of Nil -> ra; Cons r rs' -> rev rs' (Cons r ra) in rev acc Nil
  //         Cons y ys' -> if y `mod` h /= 0 then go ys' (Cons y acc) else go ys' acc
  //       in Cons h (prune (go t Nil))
  const xs = local("xs", 0, listType);
  const go = local("go", 1, goFnTy);
  const ys = local("ys", 2, listType);
  const acc = local("acc", 3, listType);
  const rev = local("rev", 4, goFnTy);
  const rs = local("rs", 5, listType);
  const ra = local("ra", 6, listType);
  const revLam = lambda(
    goFnTy,
    [
      ["rs", 5],
      ["ra", 6],
    ],
    cases(listType, rs, ra, apply(listType, rev, field(rs, 1), ctor("Cons", field(rs, 0), ra))),
  );
  const inlineRevAcc = typed(
    listType,
    expr(new S.LetRec(4, [new Tuple("rev", revLam)], apply(listType, rev, acc, ctor("Nil")))),
  );
  const pred = bin(
    boolType,
    new S.OpIntOrd(S.OpNotEq.value),
    bin(intType, new S.OpIntNum(S.OpMod.value), field(ys, 0), field(xs, 0)),
    integer(0),
  );
  const goLam = lambda(
    goFnTy,
    [
      ["ys", 2],
      ["acc", 3],
    ],
    cases(
      listType,
      ys,
      inlineRevAcc,
      typed(
        listType,
        expr(
          new S.Branch(
            [new S.Pair(pred, apply(listType, go, field(ys, 1), ctor("Cons", field(ys, 0), acc)))],
            apply(listType, go, field(ys, 1), acc),
          ),
        ),
      ),
    ),
  );
  const hoistedBody = typed(
    listType,
    expr(
      new S.LetRec(
        1,
        [new Tuple("go", goLam)],
        ctor(
          "Cons",
          field(xs, 0),
          apply(listType, globalVar(modName, "pruneHoisted", listFnTy), apply(listType, go, field(xs, 1), ctor("Nil"))),
        ),
      ),
    ),
  );
  const pruneHoisted = lambda(listFnTy, [["xs", 0]], cases(listType, xs, ctor("Nil"), hoistedBody));

  // Nested variant: Cons h (pruneNested (let rec go ... in go t Nil))
  const nestedFilter = typed(
    listType,
    expr(new S.LetRec(1, [new Tuple("go", goLam)], apply(listType, go, field(xs, 1), ctor("Nil")))),
  );
  const pruneNested = lambda(
    listFnTy,
    [["xs", 0]],
    cases(
      listType,
      xs,
      ctor("Nil"),
      ctor("Cons", field(xs, 0), apply(listType, globalVar(modName, "pruneNested", listFnTy), nestedFilter)),
    ),
  );

  // Negative case: accumulator transforms element (y + 1) instead of preserving y -> must NOT be matched
  const badGoLam = lambda(
    goFnTy,
    [
      ["ys", 2],
      ["acc", 3],
    ],
    cases(
      listType,
      ys,
      inlineRevAcc,
      apply(
        listType,
        go,
        field(ys, 1),
        ctor("Cons", bin(intType, new S.OpIntNum(S.OpAdd.value), field(ys, 0), integer(1)), acc),
      ),
    ),
  );
  const badFilter = typed(
    listType,
    expr(new S.LetRec(1, [new Tuple("go", badGoLam)], apply(listType, go, field(xs, 1), ctor("Nil")))),
  );
  void revRef;
  const pruneBad = lambda(
    listFnTy,
    [["xs", 0]],
    cases(
      listType,
      xs,
      ctor("Nil"),
      ctor("Cons", field(xs, 0), apply(listType, globalVar(modName, "pruneBad", listFnTy), badFilter)),
    ),
  );

  // Fresh producer and callers so LinearList emits consuming workers
  const rLo = local("lo", 0, intType),
    rHi = local("hi", 1, intType);
  const rGo = local("go", 2, rangeLoopType),
    rCurr = local("curr", 3, intType),
    rAcc = local("acc", 4, listType);
  const rLoop = lambda(
    rangeLoopType,
    [
      ["curr", 3],
      ["acc", 4],
    ],
    typed(
      listType,
      expr(
        new S.Branch(
          [new S.Pair(bin(boolType, new S.OpIntOrd(S.OpLt.value), rCurr, rLo), rAcc)],
          apply(
            listType,
            rGo,
            bin(intType, new S.OpIntNum(S.OpSubtract.value), rCurr, integer(1)),
            ctor("Cons", rCurr, rAcc),
          ),
        ),
      ),
    ),
  );
  const mkRange = lambda(
    rangeType,
    [
      ["lo", 0],
      ["hi", 1],
    ],
    typed(listType, expr(new S.LetRec(2, [new Tuple("go", rLoop)], apply(listType, rGo, rHi, ctor("Nil"))))),
  );
  const freshCall = (target) =>
    lambda(
      rangeType,
      [
        ["lo", 0],
        ["hi", 1],
      ],
      apply(
        listType,
        globalVar(modName, target, listFnTy),
        apply(listType, globalVar(modName, "mkRange", rangeType), local("lo", 0, intType), local("hi", 1, intType)),
      ),
    );

  const owner = "Data.List.Types";
  const ownerUnit = "Data_List_Types";
  const consName = Go.constructorNames(ownerUnit)("Cons");
  const nilName = Go.constructorNames(ownerUnit)("Nil");
  const typeVarA = new C.TypeVar("a");
  const declList = new C.ADT(`${owner}.List`, ["Data", "List", "Types", "List"], [typeVarA]);
  const metadata = withReboxFields({
    elidedCtors: emptySet,
    ctorTypes: map([
      [`${ownerUnit}.Nil`, { vars: ["a"], fields: [] }],
      [`${ownerUnit}.Cons`, { vars: ["a"], fields: [typeVarA, declList] }],
    ]),
    pointerAdtPaths: map([[`${owner}.List`, { ctorName: "Cons", arity: 1, sharedPairs: [] }]]),
    pointerAdtNodes: singleton(consName.baseStructName),
    pointerAdtLeaves: map([[nilName.baseStructName, { nodeBaseStruct: consName.baseStructName, nodeCtor: "Cons" }]]),
    enumAdts: emptySet,
    enumCtors: emptySet,
    globalTypes: emptyMap,
    globalFunctions: emptyMap,
    classDeclsFields: emptyMap,
  });
  const mod = {
    name: modName,
    bindings: [
      { recursive: true, bindings: [new Tuple("pruneHoisted", pruneHoisted)] },
      { recursive: true, bindings: [new Tuple("pruneNested", pruneNested)] },
      { recursive: true, bindings: [new Tuple("pruneBad", pruneBad)] },
      { recursive: false, bindings: [new Tuple("mkRange", mkRange)] },
      { recursive: false, bindings: [new Tuple("freshHoisted", freshCall("pruneHoisted"))] },
      { recursive: false, bindings: [new Tuple("freshNested", freshCall("pruneNested"))] },
      { recursive: false, bindings: [new Tuple("freshBad", freshCall("pruneBad"))] },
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

  const prepared = LinearList.prepare(metadata)(mod);
  assert.equal(
    prepared.declarations.length,
    2,
    `both hoisted and nested inlined LetRec filters must be recognized (and bad rejected), got: ${prepared.declarations.length}`,
  );
  const code = CodeGen.translate(metadata)(mod);
  assert.ok(
    code.includes("Call_InlineFilterProbe_pruneHoisted__gopurs_linear_0("),
    "hoisted filter must dispatch to consuming worker",
  );
  assert.ok(
    code.includes("Call_InlineFilterProbe_pruneNested__gopurs_linear_0("),
    "nested filter must dispatch to consuming worker",
  );
  assert.ok(!code.includes("pruneBad__gopurs_linear"), "non-filter loop must not be rewritten");

  const dir = mkdtempSync(join(tmpdir(), "gopurs-inline-filter-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  mkdirSync(join(dir, "purescript"));
  mkdirSync(join(dir, "gopurs_runtime"));
  writeFileSync(join(dir, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(dir, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(
    join(dir, "purescript/imported_types.go"),
    `package purescript
type Constructor_Data_List_Types_Cons[T0 any] struct {
    Rc int32
    V0 T0
    V1 *Constructor_Data_List_Types_Cons[T0]
}
`,
  );
  writeFileSync(join(dir, `purescript/${modName}.go`), code);
  writeFileSync(
    join(dir, "purescript/inline_filter_test.go"),
    `package purescript
import ("reflect"; "testing")
func toSlice(xs *Constructor_Data_List_Types_Cons[int64]) []int64 {
    var out []int64
    for cur := xs; cur != nil; cur = cur.V1 { out = append(out, cur.V0) }
    return out
}
func TestInlinedFilterWorkers(t *testing.T) {
    want := []int64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29}
    if got := toSlice(Call_${modName}_freshHoisted(2, 30)); !reflect.DeepEqual(got, want) {
        t.Fatalf("hoisted got=%v want=%v", got, want)
    }
    if got := toSlice(Call_${modName}_freshNested(2, 30)); !reflect.DeepEqual(got, want) {
        t.Fatalf("nested got=%v want=%v", got, want)
    }
}
`,
  );
  const res = spawnSync("go", ["test", "-race", "-count=1", "-v", "./purescript"], {
    cwd: dir,
    encoding: "utf8",
    timeout: 60_000,
    env: { ...process.env, GOWORK: "off" },
  });
  assert.equal(res.status, 0, res.stdout + res.stderr);
});
