import { withReboxFields } from "../../harness/codegen-metadata.mjs";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { empty as emptyMap, insert as mapInsert } from "../../../output/Data.Map/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { ordString } from "../../../output/Data.Ord/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as CodeGen from "../../../output/Gopurs.Codegen.CodeGen/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { NeutralExpr } from "../../../output/PureScript.Backend.Optimizer.Semantics/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";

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

const e = (s) => new NeutralExpr(s);
const typed = (t, x) => e(new S.Typed(t, x));
const local = (n, l, t) => typed(t, e(new S.Local(new Just(n), l)));
const intT = C.Int.value;
const numT = C.Number.value;
const strT = C.String.value;
const boolT = C.Boolean.value;
const unitT = new C.ADT("Data.Unit.Unit", ["Data.Unit", "Unit"], []);
const effT = (t) => new C.ADT("Effect.Effect", ["Effect", "Effect"], [t]);
const stT = (t) => new C.ADT("Control.Monad.ST.Internal.ST", ["Control.Monad.ST.Internal", "ST"], [C.Any.value, t]);
const litInt = (n) => typed(intT, e(new S.Lit(new C.LitInt(n))));
const addInt = (a, b) => typed(intT, e(new S.PrimOp(new S.Op2(new S.OpIntNum(S.OpAdd.value), a, b))));
const letIn = (n, l, rhs, body) => e(new S.Let(new Just(n), l, rhs, body));
const lam = (params, body) =>
  e(
    new S.Abs(
      params.map(([n, l]) => new Tuple(new Just(n), l)),
      body,
    ),
  );
const app = (fn, ...args) => e(new S.App(fn, args));
const qualVar = (mod, name, t) => typed(t, e(new S.Var(new C.Qualified(new Just(mod), name))));
const foreignFn = (name, t) => qualVar("DirectEffLet", name, t);

const payloadRow = new C.Record(
  new C.Row([new Tuple("n", intT), new Tuple("x", numT), new Tuple("s", strT), new Tuple("b", boolT)], Nothing.value),
);

function buildModule() {
  const recEff = foreignFn("recordStep", new C.Func([intT, payloadRow], effT(payloadRow)));
  const stFor = qualVar(
    "Control.Monad.ST.Internal",
    "for",
    new C.Func([intT, intT, new C.Func([intT], stT(unitT))], stT(unitT)),
  );
  const stStep = foreignFn("recordStStep", new C.Func([intT, C.Any.value], stT(unitT)));

  // 1. Direct-effect function with Branch arms containing:
  //    - true arm: Let followed by an opaque Effect call (must execute the returned Effect thunk!)
  //    - false arm: nested Let ending in EffectPure (must return the pure record directly!)
  const letThenOpaque = typed(
    new C.Func([boolT, intT, payloadRow], effT(payloadRow)),
    lam(
      [
        ["runOpaque", 0],
        ["base", 1],
        ["payload", 2],
      ],
      typed(
        effT(payloadRow),
        e(
          new S.Branch(
            [
              new S.Pair(
                local("runOpaque", 0, boolT),
                letIn(
                  "shifted",
                  3,
                  addInt(local("base", 1, intT), litInt(10)),
                  typed(effT(payloadRow), app(recEff, local("shifted", 3, intT), local("payload", 2, payloadRow))),
                ),
              ),
            ],
            letIn(
              "unusedShift",
              4,
              addInt(local("base", 1, intT), litInt(5)),
              letIn(
                "kept",
                5,
                local("payload", 2, payloadRow),
                typed(effT(payloadRow), e(new S.EffectPure(local("kept", 5, payloadRow)))),
              ),
            ),
          ),
        ),
      ),
    ),
  );

  // 2. Direct-effect ST function with Let followed by ST.for (exact shape that broke purs-salmon / black / symfony-yaml).
  const letThenStFor = typed(
    new C.Func([intT, C.Any.value], stT(unitT)),
    lam(
      [
        ["count", 0],
        ["box", 1],
      ],
      letIn(
        "limit",
        2,
        addInt(local("count", 0, intT), litInt(1)),
        typed(
          stT(unitT),
          app(
            stFor,
            litInt(0),
            local("limit", 2, intT),
            typed(
              new C.Func([intT], stT(unitT)),
              lam([["idx", 3]], typed(stT(unitT), app(stStep, local("idx", 3, intT), local("box", 1, C.Any.value)))),
            ),
          ),
        ),
      ),
    ),
  );

  // 3. Nested Effect (Effect a) must keep inner thunk deferred without premature execution.
  const letThenPureThunk = typed(
    new C.Func([intT, payloadRow], effT(effT(payloadRow))),
    lam(
      [
        ["base", 0],
        ["payload", 1],
      ],
      typed(
        effT(effT(payloadRow)),
        e(
          new S.EffectDefer(
            letIn(
              "shifted",
              2,
              addInt(local("base", 0, intT), litInt(5)),
              letIn(
                "thunk",
                3,
                typed(effT(payloadRow), app(recEff, local("shifted", 2, intT), local("payload", 1, payloadRow))),
                typed(effT(effT(payloadRow)), e(new S.EffectPure(local("thunk", 3, effT(payloadRow))))),
              ),
            ),
          ),
        ),
      ),
    ),
  );

  // 4. Direct-effect function with EffectBind followed by Let -> EffectPure returning boxed ADT/newtype Value.
  const letThenPureVal = typed(
    new C.Func([C.Any.value], effT(C.Any.value)),
    lam(
      [["v", 0]],
      typed(
        effT(C.Any.value),
        e(
          new S.EffectBind(
            new Just("ignored"),
            1,
            typed(
              effT(unitT),
              e(new S.EffectPure(typed(unitT, e(new S.Var(new C.Qualified(new Just("Data.Unit"), "unit")))))),
            ),
            letIn(
              "kept",
              2,
              local("v", 0, C.Any.value),
              typed(effT(C.Any.value), e(new S.EffectPure(local("kept", 2, C.Any.value)))),
            ),
          ),
        ),
      ),
    ),
  );

  return CodeGen.translate(metadata)({
    name: "DirectEffLet",
    bindings: [
      ["letThenOpaque", letThenOpaque],
      ["letThenStFor", letThenStFor],
      ["letThenPureThunk", letThenPureThunk],
      ["letThenPureVal", letThenPureVal],
    ].map(([name, value]) => ({ recursive: false, bindings: [new Tuple(name, value)] })),
    comments: [],
    imports: emptySet,
    exports: emptySet,
    reExports: emptySet,
    dataTypes: emptyMap,
    dataDecls: [],
    classDecls: [],
    foreign: mapInsert(ordString)("recordStep")(new C.Func([intT, payloadRow], effT(payloadRow)))(
      mapInsert(ordString)("recordStStep")(new C.Func([intT, C.Any.value], stT(unitT)))(emptyMap),
    ),
    implementations: emptyMap,
    directives: emptyMap,
  });
}

test("direct-effect workers execute Let-prefixed ST.for and opaque effects while keeping EffectPure deferred", (t) => {
  const generated = buildModule();
  assert.match(generated, /func Exec_DirectEffLet_letThenOpaque\(/);
  assert.match(generated, /func Exec_DirectEffLet_letThenStFor\(/);
  assert.match(generated, /func Call_DirectEffLet_letThenPureThunk\(/);
  assert.match(generated, /func Call_DirectEffLet_letThenPureVal\(/);

  const dir = mkdtempSync(join(tmpdir(), "gopurs-direct-eff-let-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  mkdirSync(join(dir, "gopurs_runtime"), { recursive: true });
  mkdirSync(join(dir, "purescript"), { recursive: true });
  writeFileSync(join(dir, "go.mod"), "module gopurs/output\n\ngo 1.24.0\n");
  writeFileSync(join(dir, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(join(dir, "purescript/DirectEffLet.go"), generated);
  writeFileSync(
    join(dir, "purescript/DirectEffLet_ffi.go"),
    `package purescript

import (
\t"gopurs/output/gopurs_runtime"
)

var (
\topaqueCalls int64
\tstVisited   []int64
\tstPayloads  []gopurs_runtime.Value
)

func Get_Data_Unit_unit() gopurs_runtime.Value {
\treturn gopurs_runtime.Value{}
}

func Get_Control_Monad_ST_Internal_go__for() gopurs_runtime.Value {
\treturn gopurs_runtime.Func3(func(lo, hi, f gopurs_runtime.Value) gopurs_runtime.Value {
\t\treturn gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
\t\t\tfor i := lo.IntVal; i < hi.IntVal; i++ {
\t\t\t\t_ = gopurs_runtime.Apply(gopurs_runtime.Apply(f, gopurs_runtime.Int(i)), gopurs_runtime.Value{})
\t\t\t}
\t\t\treturn gopurs_runtime.Value{}
\t\t})
\t})
}

var _Gopurs_DirectEffLet_RecordStep = gopurs_runtime.Func(DirectEffLet_recordStep)
var _Gopurs_DirectEffLet_RecordStStep = gopurs_runtime.Func(DirectEffLet_recordStStep)

func DirectEffLet_recordStep(shifted gopurs_runtime.Value) gopurs_runtime.Value {
\treturn gopurs_runtime.Func(func(payload gopurs_runtime.Value) gopurs_runtime.Value {
\t\treturn gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
\t\t\topaqueCalls++
\t\t\treturn gopurs_runtime.Record(map[string]gopurs_runtime.Value{
\t\t\t\t"b": gopurs_runtime.RecordGet(payload, "b"),
\t\t\t\t"n": gopurs_runtime.Int(gopurs_runtime.RecordGet(payload, "n").IntVal + shifted.IntVal),
\t\t\t\t"s": gopurs_runtime.RecordGet(payload, "s"),
\t\t\t\t"x": gopurs_runtime.RecordGet(payload, "x"),
\t\t\t})
\t\t})
\t})
}

func DirectEffLet_recordStStep(idx gopurs_runtime.Value) gopurs_runtime.Value {
\treturn gopurs_runtime.Func(func(box gopurs_runtime.Value) gopurs_runtime.Value {
\t\treturn gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
\t\t\tstVisited = append(stVisited, idx.IntVal)
\t\t\tstPayloads = append(stPayloads, box)
\t\t\treturn gopurs_runtime.Value{}
\t\t})
\t})
}
`,
  );
  writeFileSync(
    join(dir, "purescript/direct_eff_let_test.go"),
    `package purescript

import (
\t"math"
\t"testing"
\t"gopurs/output/gopurs_runtime"
)

func TestDirectEffectLetExecution(t *testing.T) {
\t// Multi-type payloads including IEEE-754 special numbers (NaN, -0.0, +Inf, -Inf), String, Boolean, Record, ADT/newtype.
\tfloats := []float64{0.0, math.Copysign(0, -1), math.NaN(), math.Inf(1), math.Inf(-1), 3.25}
\tfor i, f := range floats {
\t\topaqueCalls = 0
\t\trec := struct {
\t\t\tP_b bool
\t\t\tP_n int64
\t\t\tP_s string
\t\t\tP_x float64
\t\t}{P_b: i%2 == 0, P_n: int64(i), P_s: "item", P_x: f}
\t\tout := Exec_DirectEffLet_letThenOpaque(true, int64(7), rec)
\t\tif opaqueCalls != 1 {
\t\t\tt.Fatalf("case %d: expected opaque effect to execute once, got %d", i, opaqueCalls)
\t\t}
\t\tif out.P_n != int64(i)+17 || out.P_s != "item" || out.P_b != (i%2 == 0) {
\t\t\tt.Fatalf("case %d: unexpected record fields: %+v", i, out)
\t\t}
\t\tif math.IsNaN(f) {
\t\t\tif !math.IsNaN(out.P_x) {
\t\t\t\tt.Fatalf("case %d: expected NaN preservation, got %v", i, out.P_x)
\t\t\t}
\t\t} else if math.Float64bits(out.P_x) != math.Float64bits(f) {
\t\t\tt.Fatalf("case %d: expected exact IEEE-754 bits %x, got %x", i, math.Float64bits(f), math.Float64bits(out.P_x))
\t\t}

\t\t// False branch: nested Let ending in EffectPure returns record directly without invoking opaque effect.
\t\topaqueCalls = 0
\t\tpureOut := Exec_DirectEffLet_letThenOpaque(false, int64(7), rec)
\t\tif opaqueCalls != 0 || pureOut.P_n != int64(i) || pureOut.P_s != "item" {
\t\t\tt.Fatalf("case %d: pure branch failed: calls=%d out=%+v", i, opaqueCalls, pureOut)
\t\t}
\t}

\t// Let followed by ST.for must run all count+1 iterations across ADT/newtype/Value payloads.
\tstVisited = nil
\tstPayloads = nil
\tadtTag := gopurs_runtime.Record(map[string]gopurs_runtime.Value{
\t\t"tag":     gopurs_runtime.Str("Wrapped"),
\t\t"newtype": gopurs_runtime.Int(42),
\t})
\t_ = Exec_DirectEffLet_letThenStFor(4, adtTag)
\tif len(stVisited) != 5 {
\t\tt.Fatalf("expected ST.for to execute 5 iterations (0..4), got %d (%v)", len(stVisited), stVisited)
\t}
\tfor i := 0; i < 5; i++ {
\t\tif stVisited[i] != int64(i) {
\t\t\tt.Fatalf("expected iteration %d, got %d", i, stVisited[i])
\t\t}
\t\tif gopurs_runtime.RecordGet(stPayloads[i], "tag").StrVal() != "Wrapped" || gopurs_runtime.RecordGet(stPayloads[i], "newtype").IntVal != 42 {
\t\t\tt.Fatalf("unexpected ADT/newtype payload at iteration %d", i)
\t\t}
\t}

\t// Nested Let ending in EffectPure must return the inner Effect thunk WITHOUT executing it prematurely.
\topaqueCalls = 0
\trec := struct {
\t\tP_b bool
\t\tP_n int64
\t\tP_s string
\t\tP_x float64
\t}{P_b: true, P_n: 3, P_s: "deferred", P_x: -0.0}
\tthunk := gopurs_runtime.Apply(Call_DirectEffLet_letThenPureThunk(10, rec), gopurs_runtime.Value{})
\tif opaqueCalls != 0 {
\t\tt.Fatalf("EffectPure thunk must stay unexecuted, got %d calls", opaqueCalls)
\t}
\tforced := gopurs_runtime.Apply(thunk, gopurs_runtime.Value{})
\tif opaqueCalls != 1 || gopurs_runtime.RecordGet(forced, "n").IntVal != 18 {
\t\tt.Fatalf("forcing deferred thunk failed: calls=%d n=%d", opaqueCalls, gopurs_runtime.RecordGet(forced, "n").IntVal)
\t}

\t// Pure Value passthrough after Let preserves boxed payloads unchanged.
\tgot := gopurs_runtime.Apply(Call_DirectEffLet_letThenPureVal(adtTag), gopurs_runtime.Value{})
\tif gopurs_runtime.RecordGet(got, "tag").StrVal() != "Wrapped" || gopurs_runtime.RecordGet(got, "newtype").IntVal != 42 {
\t\tt.Fatalf("unexpected pure passthrough value: %+v", got)
\t}
}
`,
  );

  const run = spawnSync("go", ["test", "-v", "./purescript"], {
    cwd: dir,
    encoding: "utf8",
    env: { ...process.env, GOWORK: "off", GOTOOLCHAIN: "local", GOFLAGS: "" },
  });
  assert.equal(run.status, 0, `go test failed:\n${run.stdout}\n${run.stderr}`);
});
