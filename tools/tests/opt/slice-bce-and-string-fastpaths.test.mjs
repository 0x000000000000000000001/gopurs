import assert from "node:assert/strict";
import test from "node:test";
import * as Map from "../../../output/Data.Map/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Ref from "../../../output/Effect.Ref/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { SymbolReference, generated } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl, printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import { StmtEmpty } from "../../../output/Gopurs.Codegen.ExprContext/index.js";
import { modularIntProduct } from "../../../output/Gopurs.Codegen.PrimitiveExprs/index.js";
import * as STArray from "../../../output/Gopurs.Intrinsics.ArrayOps.STArray/index.js";
import * as StringOps from "../../../output/Gopurs.Intrinsics.StringOps/index.js";
import * as StringWriterSpec from "../../../output/Gopurs.Opt.Fusion.StringWriterSpec/index.js";
import * as STArrayLoops from "../../../output/Gopurs.Opt.Linear.STArrayLoops/index.js";
import * as ExprCollapse from "../../../output/Gopurs.Opt.Loops.Int32Loops.ExprCollapse/index.js";
import * as SliceBce from "../../../output/Gopurs.Opt.Loops.SliceBce/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import { TcoExpr } from "../../../output/PureScript.Backend.Optimizer.Codegen.Tco/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { localId } from "../../../output/PureScript.Backend.Optimizer.FreeVars/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";
import { goModule, runGo, writeGoFile } from "../../lib/go.mjs";

const expr = (syntax) => new TcoExpr(null, syntax);
const typed = (type, value) => expr(new S.Typed(type, value));
const integer = (n) => typed(C.Int.value, expr(new S.Lit(new C.LitInt(n))));
const local = (name, level) => typed(C.Int.value, expr(new S.Local(name ? new Just(name) : Nothing.value, level)));
const qualVar = (modName, name) => expr(new S.Var(new C.Qualified(new Just(modName), name)));
const op = (operator, a, b) => typed(C.Int.value, expr(new S.PrimOp(new S.Op2(operator, a, b))));
const rt = (name) => new Go.GoSelector(new Go.GoVar("gopurs_runtime"), name);
const rtCall = (name, args) => new Go.GoCall(rt(name), args);
const symRef = (owner, name) => new Go.GoRef(new SymbolReference(generated(owner)(name)));
const makeFn = (owner, name, params, result, stmts) =>
  new Go.GoFunctionDecl({
    name: generated(owner)(name),
    params,
    result,
    body: new Go.GoBlock(stmts),
  });

const makeCtx = () => ({
  metadata: withReboxFields({
    pointerAdtPaths: Map.empty,
    pointerAdtNodes: emptySet,
    pointerAdtLeaves: emptySet,
    enumAdts: emptySet,
    enumCtors: emptySet,
    elidedCtors: emptySet,
    ctorTypes: Map.empty,
    classDeclsFields: Map.empty,
    globalTypes: Map.empty,
    globalFunctions: Map.empty,
  }),
  codegenStateRef: Ref.new({ declarations: [], globalId: 0, reboxPairs: emptySet })(),
  depth: 0,
  modNameStr: "Wave4Probe",
  recVars: [],
  moduleFunctions: Map.empty,
  liftedLocals: Map.empty,
  inlineLoops: Map.empty,
  directEffects: Map.empty,
  bound: Map.empty,
  localExprTypes: Map.empty,
  tcoIdent: Nothing.value,
  loopCtx: [],
  options: { isTail: false, inEffectBlock: true },
  mbExpectedExprType: Nothing.value,
  mbExpectedGoType: Nothing.value,
});

test("SliceBce optimizes counted GoForRange across Int, Number (NaN/-0/Inf), String, Bool, Record, ADT, negative base, and aliasing", (t) => {
  // 1. Int stride-4 with negative base (dst[base + i*4 + k] = src[i*4 + k])
  const copyInt4 = makeFn(
    "W4",
    "copyInt4",
    [
      new Tuple("src", new Go.TypeNativeArray(Go.TypeInt64.value)),
      new Tuple("dst", new Go.TypeNativeArray(Go.TypeInt64.value)),
      new Tuple("base", Go.TypeInt64.value),
      new Tuple("lo", Go.TypeInt64.value),
      new Tuple("hi", Go.TypeInt64.value),
    ],
    Go.TypeInt64.value,
    [
      new Go.GoForRange("i := lo; i < hi; i++", [
        new Go.GoAssign("sIdx", rtCall("IntShl", [new Go.GoVar("i"), new Go.GoInt(2)])),
        new Go.GoAssign("dIdx", rtCall("IntAdd", [new Go.GoVar("base"), new Go.GoVar("sIdx")])),
        new Go.GoMutate("dst[dIdx]", new Go.GoIndex(new Go.GoVar("src"), new Go.GoVar("sIdx"))),
        new Go.GoMutate(
          "dst[gopurs_runtime.IntAdd(dIdx, 1)]",
          new Go.GoIndex(new Go.GoVar("src"), rtCall("IntAdd", [new Go.GoVar("sIdx"), new Go.GoInt(1)])),
        ),
        new Go.GoMutate(
          "dst[gopurs_runtime.IntAdd(dIdx, 2)]",
          new Go.GoIndex(new Go.GoVar("src"), rtCall("IntAdd", [new Go.GoVar("sIdx"), new Go.GoInt(2)])),
        ),
        new Go.GoMutate(
          "dst[gopurs_runtime.IntAdd(dIdx, 3)]",
          new Go.GoIndex(new Go.GoVar("src"), rtCall("IntAdd", [new Go.GoVar("sIdx"), new Go.GoInt(3)])),
        ),
      ]),
      new Go.GoReturn(new Go.GoInt(1)),
    ],
  );

  // 2. Number (float64) stencil with negative and positive offsets (preserving NaN, -0.0, +/-Inf)
  const floatStencil = makeFn(
    "W4",
    "floatStencil",
    [
      new Tuple("xs", new Go.TypeNativeArray(Go.TypeFloat64.value)),
      new Tuple("out", new Go.TypeNativeArray(Go.TypeFloat64.value)),
      new Tuple("lo", Go.TypeInt64.value),
      new Tuple("hi", Go.TypeInt64.value),
    ],
    Go.TypeInt64.value,
    [
      new Go.GoForRange("i := lo; i < hi; i++", [
        new Go.GoAssign(
          "a",
          new Go.GoIndex(new Go.GoVar("xs"), rtCall("IntSub", [new Go.GoVar("i"), new Go.GoInt(1)])),
        ),
        new Go.GoAssign("b", new Go.GoIndex(new Go.GoVar("xs"), new Go.GoVar("i"))),
        new Go.GoAssign(
          "c",
          new Go.GoIndex(new Go.GoVar("xs"), rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)])),
        ),
        Go.rawGo("out[i] = (a + b) + c"),
      ]),
      new Go.GoReturn(new Go.GoInt(1)),
    ],
  );

  // 3. String, Bool, and Value (ADT) stride-2 reads
  const countStrBoolVal = makeFn(
    "W4",
    "countStrBoolVal",
    [
      new Tuple("ss", new Go.TypeNativeArray(Go.TypeString.value)),
      new Tuple("bs", new Go.TypeNativeArray(Go.TypeBool.value)),
      new Tuple("vs", new Go.TypeNativeArray(Go.TypeValue.value)),
      new Tuple("n", Go.TypeInt64.value),
    ],
    Go.TypeInt64.value,
    [
      new Go.GoAssign("acc", new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(0)])),
      new Go.GoForRange("i := int64(0); i < n; i++", [
        new Go.GoAssign("j", rtCall("IntShl", [new Go.GoVar("i"), new Go.GoInt(1)])),
        new Go.GoAssign("s0", new Go.GoIndex(new Go.GoVar("ss"), new Go.GoVar("j"))),
        new Go.GoAssign(
          "s1",
          new Go.GoIndex(new Go.GoVar("ss"), rtCall("IntAdd", [new Go.GoVar("j"), new Go.GoInt(1)])),
        ),
        new Go.GoAssign("b0", new Go.GoIndex(new Go.GoVar("bs"), new Go.GoVar("j"))),
        new Go.GoAssign(
          "v1",
          new Go.GoIndex(new Go.GoVar("vs"), rtCall("IntAdd", [new Go.GoVar("j"), new Go.GoInt(1)])),
        ),
        Go.rawGo("if b0 { acc += int64(len(s0) + len(s1)) + v1.IntVal }"),
      ]),
      new Go.GoReturn(new Go.GoVar("acc")),
    ],
  );

  // 4. TCO stride-4 loop with lockstep IVs, raw brace guard, negative offset, and +1 tail
  const tcoMatch4 = makeFn(
    "W4",
    "tcoMatch4",
    [
      new Tuple("buf_loop", new Go.TypeNativeArray(Go.TypeInt64.value)),
      new Tuple("i_loop", Go.TypeInt64.value),
      new Tuple("j_loop", Go.TypeInt64.value),
      new Tuple("lim_loop", Go.TypeInt64.value),
    ],
    Go.TypeInt64.value,
    [
      new Go.GoFor("tcoMatch4", [
        Go.rawGo("var buf []int64 = buf_loop"),
        new Go.GoMutate("_", new Go.GoVar("buf")),
        Go.rawGo("var i int64 = i_loop"),
        new Go.GoMutate("_", new Go.GoVar("i")),
        Go.rawGo("var j int64 = j_loop"),
        new Go.GoMutate("_", new Go.GoVar("j")),
        Go.rawGo("var lim int64 = lim_loop"),
        new Go.GoMutate("_", new Go.GoVar("lim")),
        Go.rawGo("{"),
        new Go.GoIfElse(
          new Go.GoBinOp("<=", rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(4)]), new Go.GoVar("lim")),
          [
            new Go.GoIfElse(
              new Go.GoBinOp(
                "!=",
                new Go.GoIndex(new Go.GoVar("buf"), new Go.GoVar("i")),
                new Go.GoIndex(new Go.GoVar("buf"), new Go.GoVar("j")),
              ),
              [new Go.GoReturn(new Go.GoVar("i"))],
              [],
            ),
            new Go.GoIfElse(
              new Go.GoBinOp(
                "!=",
                new Go.GoIndex(new Go.GoVar("buf"), rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)])),
                new Go.GoIndex(new Go.GoVar("buf"), rtCall("IntAdd", [new Go.GoVar("j"), new Go.GoInt(1)])),
              ),
              [new Go.GoReturn(rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)]))],
              [],
            ),
            new Go.GoIfElse(
              new Go.GoBinOp(
                "!=",
                new Go.GoIndex(new Go.GoVar("buf"), rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(2)])),
                new Go.GoIndex(new Go.GoVar("buf"), rtCall("IntAdd", [new Go.GoVar("j"), new Go.GoInt(2)])),
              ),
              [new Go.GoReturn(rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(2)]))],
              [],
            ),
            new Go.GoIfElse(
              new Go.GoBinOp(
                "!=",
                new Go.GoIndex(new Go.GoVar("buf"), rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(3)])),
                new Go.GoIndex(new Go.GoVar("buf"), rtCall("IntAdd", [new Go.GoVar("j"), new Go.GoInt(3)])),
              ),
              [new Go.GoReturn(rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(3)]))],
              [],
            ),
            new Go.GoMutate("buf_loop", new Go.GoVar("buf")),
            new Go.GoMutate("i_loop", rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(4)])),
            new Go.GoMutate("j_loop", rtCall("IntAdd", [new Go.GoVar("j"), new Go.GoInt(4)])),
            new Go.GoMutate("lim_loop", new Go.GoVar("lim")),
            new Go.GoContinue("tcoMatch4"),
          ],
          [],
        ),
        Go.rawGo("}"),
        new Go.GoIfElse(
          new Go.GoBinOp(
            "&&",
            new Go.GoBinOp("<", new Go.GoVar("i"), new Go.GoVar("lim")),
            new Go.GoBinOp(
              "==",
              new Go.GoIndex(new Go.GoVar("buf"), new Go.GoVar("i")),
              new Go.GoIndex(new Go.GoVar("buf"), new Go.GoVar("j")),
            ),
          ),
          [
            new Go.GoMutate("buf_loop", new Go.GoVar("buf")),
            new Go.GoMutate("i_loop", rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)])),
            new Go.GoMutate("j_loop", rtCall("IntAdd", [new Go.GoVar("j"), new Go.GoInt(1)])),
            new Go.GoMutate("lim_loop", new Go.GoVar("lim")),
            new Go.GoContinue("tcoMatch4"),
          ],
          [],
        ),
        new Go.GoReturn(new Go.GoVar("i")),
      ]),
    ],
  );

  // 5. Top-level ST.while with scalarized STRef IV, masked table, exiting tail branches, and short-buffer fallback
  const whileScan2 = makeFn(
    "W4",
    "whileScan2",
    [
      new Tuple("inp", new Go.TypeNativeArray(Go.TypeInt64.value)),
      new Tuple("flags", new Go.TypeNativeArray(Go.TypeInt64.value)),
      new Tuple("out", new Go.TypeNativeArray(Go.TypeInt64.value)),
      new Tuple("startP", Go.TypeInt64.value),
      new Tuple("lim", Go.TypeInt64.value),
      new Tuple("off", Go.TypeInt64.value),
    ],
    Go.TypeInt64.value,
    [
      new Go.GoAssign("kRef", new Go.GoCall(new Go.GoVar("int64"), [new Go.GoVar("startP")])),
      new Go.GoFor("", [
        new Go.GoAssign("k", new Go.GoCall(new Go.GoVar("int64"), [new Go.GoVar("kRef")])),
        new Go.GoMutate("_", new Go.GoVar("k")),
        Go.rawGo("var __t0 bool"),
        Go.rawGo("{"),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("k"), new Go.GoVar("lim")),
          [new Go.GoMutate("__t0", new Go.GoVar("false")), Go.rawGo("goto end_branch_0")],
          [],
        ),
        Go.rawGo("}"),
        Go.rawGo("{"),
        new Go.GoAssign(
          "c0",
          new Go.GoBinOp("&", new Go.GoIndex(new Go.GoVar("inp"), new Go.GoVar("k")), new Go.GoInt(255)),
        ),
        new Go.GoAssign(
          "c1",
          new Go.GoBinOp(
            "&",
            new Go.GoIndex(new Go.GoVar("inp"), rtCall("IntAdd", [new Go.GoVar("k"), new Go.GoInt(1)])),
            new Go.GoInt(255),
          ),
        ),
        new Go.GoAssign("f0", new Go.GoIndex(new Go.GoVar("flags"), new Go.GoVar("c0"))),
        new Go.GoAssign("f1", new Go.GoIndex(new Go.GoVar("flags"), new Go.GoVar("c1"))),
        new Go.GoAssign("w", rtCall("IntAdd", [new Go.GoVar("off"), new Go.GoVar("k")])),
        Go.rawGo("var __t1 bool"),
        Go.rawGo("{"),
        new Go.GoIfElse(
          new Go.GoBinOp("==", new Go.GoBinOp("|", new Go.GoVar("f0"), new Go.GoVar("f1")), new Go.GoInt(0)),
          [
            Go.rawGo("if uint64(w) < uint64(len(out)) { out[w] = c0 }"),
            new Go.GoAssign("w1", rtCall("IntAdd", [new Go.GoVar("w"), new Go.GoInt(1)])),
            Go.rawGo("if uint64(w1) < uint64(len(out)) { out[w1] = c1 }"),
            new Go.GoMutate("kRef", rtCall("IntAdd", [new Go.GoVar("k"), new Go.GoInt(2)])),
            new Go.GoMutate("__t1", Go.rawGo("true")),
            Go.rawGo("goto end_branch_1"),
          ],
          [],
        ),
        Go.rawGo("}"),
        Go.rawGo("{"),
        new Go.GoIfElse(
          new Go.GoBinOp("==", new Go.GoVar("f0"), new Go.GoInt(0)),
          [
            Go.rawGo("if uint64(w) < uint64(len(out)) { out[w] = c0 }"),
            new Go.GoMutate("kRef", rtCall("IntAdd", [new Go.GoVar("k"), new Go.GoInt(1)])),
          ],
          [],
        ),
        new Go.GoMutate("__t1", new Go.GoVar("false")),
        Go.rawGo("}"),
        Go.rawGo("end_branch_1:"),
        new Go.GoMutate("__t0", new Go.GoVar("__t1")),
        Go.rawGo("}"),
        Go.rawGo("end_branch_0:"),
        new Go.GoIfElse(new Go.GoPrefixOp("!", new Go.GoVar("__t0")), [Go.rawGo("break")], []),
      ]),
      new Go.GoReturn(new Go.GoVar("kRef")),
    ],
  );

  // 6. Negative discipline tests: cold fallback with STArrayPokeIntSlow & nested GoFor "" must NOT be duplicated.
  const coldFallback = makeFn(
    "W4",
    "coldFallback",
    [
      new Tuple("src", new Go.TypeNativeArray(Go.TypeInt64.value)),
      new Tuple("arr", Go.TypeValue.value),
      new Tuple("n", Go.TypeInt64.value),
    ],
    Go.TypeInt64.value,
    [
      new Go.GoForRange("i := int64(0); i < n; i++", [
        new Go.GoAssign("v", new Go.GoIndex(new Go.GoVar("src"), new Go.GoVar("i"))),
        new Go.GoMutate("_", rtCall("STArrayPokeIntSlow", [new Go.GoVar("arr"), new Go.GoVar("i"), new Go.GoVar("v")])),
      ]),
      new Go.GoReturn(new Go.GoInt(0)),
    ],
  );

  const nestedWhile = makeFn(
    "W4",
    "nestedWhile",
    [new Tuple("tbl", new Go.TypeNativeArray(Go.TypeInt64.value)), new Tuple("n", Go.TypeInt64.value)],
    Go.TypeInt64.value,
    [
      new Go.GoAssign("sum", new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(0)])),
      new Go.GoForRange("outer := int64(0); outer < n; outer++", [
        new Go.GoAssign("k", new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(0)])),
        new Go.GoFor("", [
          new Go.GoIfElse(new Go.GoBinOp(">=", new Go.GoVar("k"), new Go.GoInt(2)), [Go.rawGo("break")], []),
          new Go.GoAssign("idx", new Go.GoBinOp("&", new Go.GoVar("k"), new Go.GoInt(15))),
          new Go.GoMutate(
            "sum",
            rtCall("IntAdd", [new Go.GoVar("sum"), new Go.GoIndex(new Go.GoVar("tbl"), new Go.GoVar("idx"))]),
          ),
          new Go.GoMutate("k", rtCall("IntAdd", [new Go.GoVar("k"), new Go.GoInt(1)])),
        ]),
      ]),
      new Go.GoReturn(new Go.GoVar("sum")),
    ],
  );

  const decls = SliceBce.optimizeDecls([
    copyInt4,
    floatStencil,
    countStrBoolVal,
    tcoMatch4,
    whileScan2,
    coldFallback,
    nestedWhile,
  ]);
  const [dCopy, dFloat, dMixed, dTco, dWhile, dCold, dNested] = decls.map(printGoDecl);

  assert.match(dCopy, /__bce_w_/);
  assert.match(dFloat, /__bce_w_/);
  assert.match(dMixed, /__bce_w_/);
  assert.match(dTco, /__bce_w_0 := buf_loop\[i_loop:\]/);
  assert.match(dTco, /__bce_w_1 := buf_loop\[j_loop:\]/);
  assert.match(dWhile, /__bce_w_/);
  assert.match(dWhile, /__bce_t_.*:= flags\[:256\]/);
  assert.doesNotMatch(dCold, /__bce_/);
  assert.doesNotMatch(dNested, /__bce_/);

  const dir = goModule(t, "gopurs-wave4-slicebce-", { runtime: runtimeGoCode });
  writeGoFile(
    dir,
    "main_test.go",
    `package main
import (
  "math"
  "testing"
  "gopurs/output/gopurs_runtime"
)
${decls.map(printGoDecl).join("\n\n")}

func TestSliceBceMultiTypeAndEdgeCases(t *testing.T) {
  // 1. Negative base invariant + in-place aliasing on copyInt4
  src := make([]int64, 20)
  for i := range src { src[i] = int64(i * 3 + 1) }
  dst := make([]int64, 12)
  // lo=2, hi=5 => sIdx=8..19; base=-8 => dIdx=0..11
  copyInt4(src, dst, -8, 2, 5)
  for i := 0; i < 12; i++ {
    if dst[i] != src[i+8] { t.Fatalf("neg base copy[%d]=%d want %d", i, dst[i], src[i+8]) }
  }
  // Empty loop lo >= hi must be a no-op even with negative base
  copyInt4(src, dst, -100, 5, 5)
  // Self-aliasing: dst[i*4+4..7] = dst[i*4..3] (overlapping!)
  aliased := []int64{10, 20, 30, 40, 0, 0, 0, 0, 0, 0, 0, 0}
  copyInt4(aliased, aliased, 4, 0, 2)
  wantAliased := []int64{10, 20, 30, 40, 10, 20, 30, 40, 10, 20, 30, 40}
  for i := range wantAliased {
    if aliased[i] != wantAliased[i] { t.Fatalf("aliased[%d]=%d want %d", i, aliased[i], wantAliased[i]) }
  }

  // 2. Float64 NaN, -0.0, +Inf, -Inf, non-associativity
  negZero := math.Copysign(0, -1)
  xs := []float64{negZero, negZero, 1.0, math.Inf(1), math.NaN(), 2.5, math.Inf(-1)}
  outF := make([]float64, len(xs))
  floatStencil(xs, outF, 1, int64(len(xs)-1))
  if !math.Signbit(outF[1]-1.0) && outF[1] != 1.0 { t.Fatalf("floatStencil[1]=%v", outF[1]) }
  // Preserve exact -0.0 when all three inputs are -0.0
  zs := []float64{negZero, negZero, negZero}
  outZ := make([]float64, 3)
  floatStencil(zs, outZ, 1, 2)
  if !math.Signbit(outZ[1]) || outZ[1] != 0 { t.Fatalf("lost -0.0: %v", outZ[1]) }
  if !math.IsInf(outF[2], 1) { t.Fatalf("expected +Inf at [2], got %v", outF[2]) }
  if !math.IsNaN(outF[3]) || !math.IsNaN(outF[4]) || !math.IsNaN(outF[5]) { t.Fatalf("expected NaN propagation, got %v", outF) }

  // 3. String, Bool, Value (ADT)
  gotMixed := countStrBoolVal(
    []string{"hi", "go", "skip", "me", "ok", "!"},
    []bool{true, false, false, true, true, false},
    []gopurs_runtime.Value{gopurs_runtime.Int(1), gopurs_runtime.Int(10), gopurs_runtime.Int(2), gopurs_runtime.Int(20), gopurs_runtime.Int(3), gopurs_runtime.Int(30)},
    3,
  )
  // i=0: b0=true -> (2+2)+10 = 14; i=1: b0=false -> 0; i=2: b0=true -> (2+1)+30 = 33 => 47
  if gotMixed != 47 { t.Fatalf("countStrBoolVal=%d want 47", gotMixed) }

  // 4. TCO stride-4 lockstep IVs + tail + early mismatch + break-to-fallback when j nears end
  buf := []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 99}
  if got := tcoMatch4(buf, 0, 10, 10); got != 9 { t.Fatalf("tcoMatch4=%d want 9", got) }
  // Mismatch on lane 2
  buf[12] = 77
  if got := tcoMatch4(buf, 0, 10, 10); got != 2 { t.Fatalf("tcoMatch4 lane2=%d want 2", got) }
  // Exact full match including +1 tail
  buf2 := []int64{5, 6, 7, 8, 9, 5, 6, 7, 8, 9}
  if got := tcoMatch4(buf2, 0, 5, 5); got != 5 { t.Fatalf("tcoMatch4 full=%d want 5", got) }

  // 5. Top-level ST.while with masked table, negative off, exiting +1 tail, and short output buffer
  flags := make([]int64, 256)
  flags[','] = 1
  inp := []int64{'a', 'b', 'c', 'd', 'e', ',', 'x', 'y'}
  outW := make([]int64, 16)
  endK := whileScan2(inp, flags, outW, 0, 7, 0)
  if endK != 5 { t.Fatalf("whileScan2 endK=%d want 5", endK) }
  for i, ch := range []int64{'a', 'b', 'c', 'd', 'e'} {
    if outW[i] != ch { t.Fatalf("outW[%d]=%d want %d", i, outW[i], ch) }
  }
  // Negative offset (startP=2, off=-2 => writes starting at outW2[0])
  outW2 := make([]int64, 8)
  endK2 := whileScan2(inp, flags, outW2, 2, 7, -2)
  if endK2 != 5 || outW2[0] != 'c' || outW2[1] != 'd' || outW2[2] != 'e' {
    t.Fatalf("whileScan2 negOff endK=%d out=%v", endK2, outW2[:4])
  }
  // Short output buffer triggers __bce_fb fallback cleanly without panic
  outShort := make([]int64, 2)
  endK3 := whileScan2(inp, flags, outShort, 0, 7, 0)
  if endK3 != 5 || outShort[0] != 'a' || outShort[1] != 'b' {
    t.Fatalf("whileScan2 shortOut endK=%d out=%v", endK3, outShort)
  }
}
`,
  );
  runGo(dir, ["test", "-race", "-count=1", "./..."]);
});

test("modularIntProduct (>>> 16, negative constants, commuted, acc+lo+hi) and ExprCollapse match JS Int32 across boundaries", (t) => {
  const ctx = makeCtx();
  const mul = new S.OpIntNum(S.OpMultiply.value);
  const add = new S.OpIntNum(S.OpAdd.value);
  const lo16 = (x) => op(S.OpIntBitAnd.value, x, integer(65535));
  const zshr16 = (x) => op(S.OpIntBitZeroFillShiftRight.value, x, integer(16));
  const shl16 = (x) => op(S.OpIntBitShiftLeft.value, x, integer(16));

  const xVar = local("x", 0);
  const accVar = local("acc", 1);
  // Prime P = -2048144777 (0x85EBCA77): low 16 = 51831, high 16 = 34283 (or -31253)
  const P = -2048144777;
  const loP = P & 65535;
  const hiTerm = shl16(op(mul, zshr16(xVar), integer(loP)));
  const loTerm = op(mul, lo16(xVar), integer(P));
  const shapes = [
    // (x & 65535) * P + ((x >>> 16) * loP << 16)
    op(add, loTerm, hiTerm),
    // Commuted: ((x >>> 16) * loP << 16) + (x & 65535) * P
    op(add, hiTerm, loTerm),
    // Left-associated accumulator: (acc + loTerm) + hiTerm
    op(add, op(add, accVar, loTerm), hiTerm),
  ];

  const translate = () => (nextId) => (node) => {
    const syn = node.value1;
    if (syn instanceof S.Typed) return translate()(nextId)(syn.value1);
    if (syn instanceof S.Local) {
      return { stmts: StmtEmpty.value, expr: new Go.GoVar(syn.value0.value0), exprType: Go.TypeInt64.value, nextId };
    }
    if (syn instanceof S.Lit && syn.value0 instanceof C.LitInt) {
      return { stmts: StmtEmpty.value, expr: new Go.GoInt(syn.value0.value0), exprType: Go.TypeInt64.value, nextId };
    }
    throw new Error("unexpected node in modularIntProduct test");
  };

  const emitted = shapes.map((s) => {
    const syn = s.value1.value1.value1; // unwrap TcoExpr -> Typed -> TcoExpr -> PrimOp(Op2)
    const op2 = syn.value0;
    const res = modularIntProduct(translate)(ctx)(0)(op2.value0)(op2.value1)(op2.value2);
    assert.ok(res instanceof Just, "expected modularIntProduct match");
    return printGoExpr(res.value0.expr);
  });

  // Also test ExprCollapse on constant masks, positive zshr, k=0 preservation, and fused int32 mul-add.
  const collapseDecl = makeFn(
    "W4",
    "collapseProbe",
    [new Tuple("a", Go.TypeInt64.value), new Tuple("b", Go.TypeInt64.value)],
    Go.TypeInt64.value,
    [
      new Go.GoAssign("m", rtCall("IntBitAnd", [new Go.GoVar("a"), new Go.GoInt(255)])),
      new Go.GoAssign("z16", rtCall("IntZshr", [new Go.GoVar("a"), new Go.GoInt(16)])),
      new Go.GoAssign("z0", rtCall("IntZshr", [new Go.GoVar("a"), new Go.GoInt(0)])),
      new Go.GoAssign(
        "rot",
        rtCall("IntBitOr", [
          rtCall("IntShl", [new Go.GoVar("a"), new Go.GoInt(13)]),
          rtCall("IntZshr", [new Go.GoVar("a"), new Go.GoInt(19)]),
        ]),
      ),
      new Go.GoAssign(
        "madd",
        rtCall("IntAdd", [
          new Go.GoVar("b"),
          new Go.GoCall(new Go.GoVar("int64"), [
            new Go.GoBinOp(
              "*",
              new Go.GoCall(new Go.GoVar("int32"), [new Go.GoVar("a")]),
              new Go.GoCall(new Go.GoVar("int32"), [new Go.GoInt(P)]),
            ),
          ]),
        ]),
      ),
      new Go.GoReturn(
        rtCall("IntBitXor", [
          rtCall("IntBitXor", [rtCall("IntAdd", [new Go.GoVar("m"), new Go.GoVar("z16")]), new Go.GoVar("z0")]),
          rtCall("IntAdd", [new Go.GoVar("rot"), new Go.GoVar("madd")]),
        ]),
      ),
    ],
  );
  const collapsed = printGoDecl(ExprCollapse.collapseDecls([collapseDecl])[0]);
  assert.match(collapsed, /\(a\) & \(int64\(255\)\)/);
  assert.match(collapsed, /int64\(\(uint32\(a\)\) >> \(16\)\)/);
  // IntZshr(_, 0) must keep signed int32 wrapping (never bare uint32(a) >> 0)
  assert.match(collapsed, /gopurs_runtime\.IntZshr\(a, (?:int64\()?0\)?\)/);
  assert.match(collapsed, /int32\(a\)\) << \(13\)/);
  assert.match(collapsed, /\(int32\(b\)\) \+ \(\(int32\(a\)\) \* \(int32\(/);

  const dir = goModule(t, "gopurs-wave4-int32-", { runtime: runtimeGoCode });
  writeGoFile(
    dir,
    "main_test.go",
    `package main
import (
  "testing"
  "gopurs/output/gopurs_runtime"
)
func mod0(x int64) int64 { return ${emitted[0]} }
func mod1(x int64) int64 { return ${emitted[1]} }
func mod2(acc, x int64) int64 { return ${emitted[2]} }
${collapsed}

func TestModularProductAndCollapseParity(t *testing.T) {
  vals := []int64{-2147483648, -2147483647, -65536, -1, 0, 1, 65535, 65536, 123456789, 2147483647, 4294967296}
  p := int64(${P})
  for _, x := range vals {
    want := int64(int32(x) * int32(p))
    if got := mod0(x); got != want { t.Fatalf("mod0(%d)=%d want %d", x, got, want) }
    if got := mod1(x); got != want { t.Fatalf("mod1(%d)=%d want %d", x, got, want) }
    for _, acc := range vals {
      wantAcc := int64(int32(acc) + int32(x)*int32(p))
      if got := mod2(acc, x); got != wantAcc { t.Fatalf("mod2(%d,%d)=%d want %d", acc, x, got, wantAcc) }
      // Oracle for collapseProbe
      m := gopurs_runtime.IntBitAnd(x, 255)
      z16 := gopurs_runtime.IntZshr(x, 16)
      z0 := gopurs_runtime.IntZshr(x, 0)
      rot := gopurs_runtime.IntBitOr(gopurs_runtime.IntShl(x, 13), gopurs_runtime.IntZshr(x, 19))
      madd := gopurs_runtime.IntAdd(acc, int64(int32(x)*int32(p)))
      wantC := gopurs_runtime.IntBitXor(gopurs_runtime.IntBitXor(gopurs_runtime.IntAdd(m, z16), z0), gopurs_runtime.IntAdd(rot, madd))
      if got := collapseProbe(x, acc); got != wantC {
        t.Fatalf("collapseProbe(%d,%d)=%d want %d", x, acc, got, wantC)
      }
    }
  }
}
`,
  );
  runGo(dir, ["test", "-race", "-count=1", "./..."]);
});

test("STArrayLoops keeps GoForRange and int32-returning helper pokes in []int32 without STArrayEnsureInt64s, and unsafeThaw fuses replicate/range", (t) => {
  // 1. unsafeThaw(replicate n v) and unsafeThaw(range lo hi)
  const ctx = makeCtx();
  const tr = () => (nextId) => (node) => {
    const syn = node.value1;
    if (syn instanceof S.Typed) return tr()(nextId)(syn.value1);
    if (syn instanceof S.Lit && syn.value0 instanceof C.LitInt) {
      return { stmts: StmtEmpty.value, expr: new Go.GoInt(syn.value0.value0), exprType: Go.TypeInt64.value, nextId };
    }
    return { stmts: StmtEmpty.value, expr: new Go.GoVar("v"), exprType: Go.TypeInt64.value, nextId };
  };
  const repCall = expr(new S.UncurriedApp(qualVar("Data.Array", "replicateImpl"), [integer(4097), integer(-1)]));
  const rngCall = expr(new S.UncurriedApp(qualVar("Data.Array", "rangeImpl"), [integer(0), integer(99)]));
  const uThaw = qualVar("Data.Array.ST", "unsafeThawImpl");
  const rRep = STArray.emitEffectST(tr)(ctx)(0)(uThaw)([repCall]);
  const rRng = STArray.emitEffectST(tr)(ctx)(0)(uThaw)([rngCall]);
  assert.ok(rRep instanceof Just);
  assert.ok(rRng instanceof Just);
  assert.match(printGoExpr(rRep.value0.expr), /STArrayReplicateInt\(4097, -1\)/);
  assert.match(printGoExpr(rRng.value0.expr), /STArrayRangeInt\(0, 99\)/);

  // 2. Interprocedural int32 return proof + GoForRange counter proof keep STArray in []int32
  const helperDecl = makeFn(
    "W4",
    "Call_W4_stepHelper",
    [new Tuple("fi_loop", Go.TypeInt64.value), new Tuple("lim_loop", Go.TypeInt64.value)],
    Go.TypeInt64.value,
    [
      new Go.GoFor("stepHelper", [
        Go.rawGo("var fi int64 = fi_loop"),
        new Go.GoIfElse(
          new Go.GoBinOp("<", new Go.GoVar("fi"), new Go.GoVar("lim_loop")),
          [
            new Go.GoMutate("fi_loop", rtCall("IntAdd", [new Go.GoVar("fi"), new Go.GoInt(1)])),
            new Go.GoContinue("stepHelper"),
          ],
          [],
        ),
        new Go.GoReturn(new Go.GoVar("fi")),
      ]),
    ],
  );

  const callerDecl = makeFn(
    "W4",
    "Exec_W4_fillInt32",
    [new Tuple("tbl", Go.TypeValue.value), new Tuple("lo", Go.TypeInt64.value), new Tuple("hi", Go.TypeInt64.value)],
    Go.TypeInt64.value,
    [
      new Go.GoForRange("i := lo; i < hi; i++", [
        new Go.GoAssign(
          "v",
          new Go.GoCall(symRef("W4", "Call_W4_stepHelper"), [new Go.GoVar("i"), new Go.GoVar("hi")]),
        ),
        new Go.GoAssign("__stPoIdx_1", new Go.GoVar("i")),
        new Go.GoAssign("__stPoVal_1", new Go.GoVar("v")),
        new Go.GoAssign("__stPoArr_1", new Go.GoVar("tbl")),
        Go.rawGo("var __stPoOk_1 bool"),
        new Go.GoIfElse(
          Go.rawGo(
            "__stPoSl_1 := gopurs_runtime.STArrayInt32s(__stPoArr_1); uint64(__stPoIdx_1) < uint64(len(__stPoSl_1)) && int64(int32(__stPoVal_1)) == __stPoVal_1",
          ),
          [
            new Go.GoMutate(
              "__stPoSl_1[__stPoIdx_1]",
              new Go.GoCall(new Go.GoVar("int32"), [new Go.GoVar("__stPoVal_1")]),
            ),
            new Go.GoMutate("__stPoOk_1", Go.rawGo("true")),
          ],
          [
            new Go.GoIfElse(
              Go.rawGo(
                "__stPoSl64_1 := gopurs_runtime.STArrayInts(__stPoArr_1); uint64(__stPoIdx_1) < uint64(len(__stPoSl64_1))",
              ),
              [
                new Go.GoMutate("__stPoSl64_1[__stPoIdx_1]", new Go.GoVar("__stPoVal_1")),
                new Go.GoMutate("__stPoOk_1", Go.rawGo("true")),
              ],
              [
                new Go.GoMutate(
                  "__stPoOk_1",
                  rtCall("STArrayPokeIntSlow", [
                    new Go.GoVar("__stPoArr_1"),
                    new Go.GoVar("__stPoIdx_1"),
                    new Go.GoVar("__stPoVal_1"),
                  ]),
                ),
              ],
            ),
          ],
        ),
        new Go.GoMutate("_", new Go.GoVar("__stPoOk_1")),
      ]),
      new Go.GoReturn(new Go.GoInt(0)),
    ],
  );

  const optDecls = STArrayLoops.optimizeDecls("W4")([helperDecl, callerDecl]);
  const callerText = printGoDecl(optDecls[1]);
  assert.doesNotMatch(callerText, /STArrayEnsureInt64s/);
  assert.match(callerText, /int64\(int32\(hi\)\) == hi/);
  assert.match(callerText, /int64\(int32\(lo\)\) == lo/);

  const dir = goModule(t, "gopurs-wave4-starray-", { runtime: runtimeGoCode });
  writeGoFile(
    dir,
    "main_test.go",
    `package main
import (
  "testing"
  "gopurs/output/gopurs_runtime"
)
${optDecls.map(printGoDecl).join("\n\n")}

func TestFillInt32StaysCompact(t *testing.T) {
  tbl := gopurs_runtime.STArrayReplicateInt(2048, -1)
  if len(gopurs_runtime.STArrayInt32s(tbl)) != 2048 {
    t.Fatalf("expected compact int32 backing")
  }
  Exec_W4_fillInt32(tbl, 0, 100)
  sl := gopurs_runtime.STArrayInt32s(tbl)
  if len(sl) != 2048 {
    t.Fatalf("STArray was unexpectedly promoted from int32")
  }
  for i := 0; i < 100; i++ {
    if sl[i] != 100 { t.Fatalf("sl[%d]=%d want 100", i, sl[i]) }
  }
}
`,
  );
  runGo(dir, ["test", "-race", "-count=1", "./..."]);
});

test("StringOps.emitFromCodePointArray and StringWriterSpec unboxed JoinWith preserve metadata and strings.Builder safety", () => {
  const ctx = makeCtx();
  const cpFn = qualVar("Data.String.CodePoints", "fromCodePointArray");
  const trNative = () => (nextId) => () => ({
    stmts: StmtEmpty.value,
    expr: new Go.GoVar("cps"),
    exprType: new Go.TypeNativeArray(Go.TypeInt64.value),
    nextId,
  });
  const trVal = () => (nextId) => () => ({
    stmts: StmtEmpty.value,
    expr: new Go.GoVar("v"),
    exprType: Go.TypeValue.value,
    nextId,
  });
  const rNat = StringOps.emit(trNative)(ctx)(0)(cpFn)(cpFn)([local("cps", 0)]);
  const rVal = StringOps.emit(trVal)(ctx)(0)(cpFn)(cpFn)([local("v", 0)]);
  assert.ok(rNat instanceof Just);
  assert.ok(rVal instanceof Just);
  assert.equal(printGoExpr(rNat.value0.expr), "gopurs_runtime.StringFromCodePointArray(cps)");
  assert.equal(printGoExpr(rVal.value0.expr), "gopurs_runtime.StringFromCodePointArrayValue(v)");

  // StringWriterSpec unboxed JoinWith rewrites
  const joinVal = (arrExpr) =>
    new Go.GoCall(new Go.GoVar("Data_String_Common_JoinWith"), [new Go.GoString(","), arrExpr]);
  const joinStr = (arrExpr) => new Go.GoCall(new Go.GoSelector(joinVal(arrExpr), "StrVal"), []);

  const decl = makeFn(
    "W4",
    "joinProbe",
    [new Tuple("xs", new Go.TypeNativeArray(Go.TypeString.value)), new Tuple("v", Go.TypeValue.value)],
    Go.TypeValue.value,
    [
      Go.rawGo("var __wsb gopurs_runtime.StringBuilder"),
      Go.rawGo("var stdSb strings.Builder"),
      // 1. __wsb.WriteString(JoinWith(sep, xs).StrVal()) -> __wsb.WriteJoinWith(sep, xs)
      new Go.GoCall(new Go.GoSelector(new Go.GoVar("__wsb"), "WriteString"), [joinStr(new Go.GoVar("xs"))]),
      // 2. __wsb.WriteString(JoinWith(sep, BorrowStringArray(v)).StrVal()) -> __wsb.WriteJoinWithValue(sep, v)
      new Go.GoCall(new Go.GoSelector(new Go.GoVar("__wsb"), "WriteString"), [
        joinStr(rtCall("BorrowStringArray", [new Go.GoVar("v")])),
      ]),
      // 3. stdSb.WriteString(JoinWith(sep, xs).StrVal()) -> stdSb.WriteString(StringJoinWith(sep, xs)) (NEVER stdSb.WriteJoinWith!)
      new Go.GoCall(new Go.GoSelector(new Go.GoVar("stdSb"), "WriteString"), [joinStr(new Go.GoVar("xs"))]),
      // 4. Standalone JoinWith(sep, BorrowStringArray(v)).StrVal() -> StringJoinWithValue(sep, v)
      new Go.GoAssign("s", joinStr(rtCall("BorrowStringArray", [new Go.GoVar("v")]))),
      new Go.GoMutate("_", new Go.GoVar("s")),
      // 5. Boxed JoinWith WITHOUT .StrVal() must stay Data_String_Common_JoinWith (keeps StrWithCodeUnits metadata!)
      new Go.GoReturn(joinVal(new Go.GoVar("xs"))),
    ],
  );

  const out = StringWriterSpec.optimizeDecls("W4")([decl]).map(printGoDecl).join("\n");
  assert.match(out, /__wsb\.WriteJoinWith\(",", xs\)/);
  assert.match(out, /__wsb\.WriteJoinWithValue\(",", v\)/);
  assert.match(out, /stdSb\.WriteString\(gopurs_runtime\.StringJoinWith\(",", xs\)\)/);
  assert.doesNotMatch(out, /stdSb\.WriteJoinWith/);
  assert.match(out, /s := gopurs_runtime\.StringJoinWithValue\(",", v\)/);
  assert.match(out, /return Data_String_Common_JoinWith\(",", xs\)/);
});

test("Wave 6F-4: SliceBce optimizes variable-step ST.while loops (incl. GoFuncBlock IIFE ref writes) across Int/Float64/String/Bool and fails closed on double-write or read-after-write", (t) => {
  const mkVarStepWhile = (name, elemTy, readExpr, branches) =>
    makeFn(
      "W6F4",
      name,
      [
        new Tuple("xs", new Go.TypeNativeArray(elemTy)),
        new Tuple("startP", Go.TypeInt64.value),
        new Tuple("lim", Go.TypeInt64.value),
      ],
      Go.TypeInt64.value,
      [
        new Go.GoAssign("pRef", new Go.GoCall(new Go.GoVar("int64"), [new Go.GoVar("startP")])),
        new Go.GoAssign("acc", new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(0)])),
        new Go.GoFor("", [
          new Go.GoAssign("p", new Go.GoCall(new Go.GoVar("int64"), [new Go.GoVar("pRef")])),
          new Go.GoMutate("_", new Go.GoVar("p")),
          Go.rawGo("var __t0 bool"),
          Go.rawGo("{"),
          new Go.GoIfElse(
            new Go.GoBinOp(">=", new Go.GoVar("p"), new Go.GoVar("lim")),
            [new Go.GoMutate("__t0", Go.rawGo("false")), Go.rawGo("goto end_0")],
            [],
          ),
          Go.rawGo("}"),
          Go.rawGo("{"),
          ...readExpr,
          ...branches,
          Go.rawGo("}"),
          Go.rawGo("end_0:"),
          new Go.GoIfElse(new Go.GoPrefixOp("!", new Go.GoVar("__t0")), [Go.rawGo("break")], []),
        ]),
        new Go.GoReturn(new Go.GoVar("acc")),
      ],
    );

  const iifeStep = (dst, k) =>
    new Go.GoMutate(
      dst,
      new Go.GoSelector(
        new Go.GoCall(
          new Go.GoFuncBlock(
            [],
            [
              new Go.GoMutate("pRef", rtCall("IntAdd", [new Go.GoVar("p"), new Go.GoInt(k)])),
              new Go.GoReturn(rtCall("Int", [new Go.GoVar("pRef")])),
            ],
            Go.TypeValue.value,
          ),
          [],
        ),
        "IntVal",
      ),
    );

  // 1. Int64 variable step (+4 via IIFE, +2 via IIFE, +1 direct)
  const varInt = mkVarStepWhile(
    "varStepInt",
    Go.TypeInt64.value,
    [
      new Go.GoAssign("c0", new Go.GoIndex(new Go.GoVar("xs"), new Go.GoVar("p"))),
      new Go.GoAssign("c1", new Go.GoIndex(new Go.GoVar("xs"), rtCall("IntAdd", [new Go.GoVar("p"), new Go.GoInt(1)]))),
      new Go.GoAssign("c2", new Go.GoIndex(new Go.GoVar("xs"), rtCall("IntAdd", [new Go.GoVar("p"), new Go.GoInt(2)]))),
      new Go.GoAssign("c3", new Go.GoIndex(new Go.GoVar("xs"), rtCall("IntAdd", [new Go.GoVar("p"), new Go.GoInt(3)]))),
    ],
    [
      Go.rawGo("var __tmp int64"),
      Go.rawGo("_ = __tmp"),
      new Go.GoIfElse(
        new Go.GoBinOp("==", new Go.GoVar("c0"), new Go.GoInt(0)),
        [
          Go.rawGo("acc += c1 + c2 + c3"),
          iifeStep("__tmp", 4),
          new Go.GoMutate("__t0", Go.rawGo("true")),
          Go.rawGo("goto end_0"),
        ],
        [
          new Go.GoIfElse(
            new Go.GoBinOp("==", new Go.GoVar("c0"), new Go.GoInt(1)),
            [
              Go.rawGo("acc += c0 + c1"),
              iifeStep("__tmp", 2),
              new Go.GoMutate("__t0", Go.rawGo("true")),
              Go.rawGo("goto end_0"),
            ],
            [
              Go.rawGo("acc += c0"),
              new Go.GoMutate("pRef", rtCall("IntAdd", [new Go.GoVar("p"), new Go.GoInt(1)])),
              new Go.GoMutate("__t0", Go.rawGo("true")),
            ],
          ),
        ],
      ),
    ],
  );

  // 2. Float64 variable step (+2 / +1, preserving NaN / -0.0 / +/-Inf)
  const varFloat = mkVarStepWhile(
    "varStepFloat",
    Go.TypeFloat64.value,
    [
      new Go.GoAssign("f0", new Go.GoIndex(new Go.GoVar("xs"), new Go.GoVar("p"))),
      new Go.GoAssign("f1", new Go.GoIndex(new Go.GoVar("xs"), rtCall("IntAdd", [new Go.GoVar("p"), new Go.GoInt(1)]))),
    ],
    [
      new Go.GoIfElse(
        new Go.GoBinOp("==", new Go.GoVar("f0"), new Go.GoVar("f0")),
        [
          Go.rawGo("if f0 > 0 { acc += 1 }"),
          Go.rawGo("if f1 > 0 { acc += 1 }"),
          new Go.GoMutate("pRef", rtCall("IntAdd", [new Go.GoVar("p"), new Go.GoInt(2)])),
          new Go.GoMutate("__t0", Go.rawGo("true")),
        ],
        [
          Go.rawGo("acc += 100"),
          new Go.GoMutate("pRef", rtCall("IntAdd", [new Go.GoVar("p"), new Go.GoInt(1)])),
          new Go.GoMutate("__t0", Go.rawGo("true")),
        ],
      ),
    ],
  );

  // 3. String variable step (+2 / +1)
  const varStr = mkVarStepWhile(
    "varStepStr",
    Go.TypeString.value,
    [
      new Go.GoAssign("s0", new Go.GoIndex(new Go.GoVar("xs"), new Go.GoVar("p"))),
      new Go.GoAssign("s1", new Go.GoIndex(new Go.GoVar("xs"), rtCall("IntAdd", [new Go.GoVar("p"), new Go.GoInt(1)]))),
    ],
    [
      new Go.GoIfElse(
        Go.rawGo("len(s0) > 1"),
        [
          Go.rawGo("acc += int64(len(s0) + len(s1))"),
          new Go.GoMutate("pRef", rtCall("IntAdd", [new Go.GoVar("p"), new Go.GoInt(2)])),
          new Go.GoMutate("__t0", Go.rawGo("true")),
        ],
        [
          Go.rawGo("acc += int64(len(s0))"),
          new Go.GoMutate("pRef", rtCall("IntAdd", [new Go.GoVar("p"), new Go.GoInt(1)])),
          new Go.GoMutate("__t0", Go.rawGo("true")),
        ],
      ),
    ],
  );

  // 4. Negative: double write to pRef on same path must fail closed
  const negDoubleWrite = mkVarStepWhile(
    "negDoubleWrite",
    Go.TypeInt64.value,
    [
      new Go.GoAssign("c0", new Go.GoIndex(new Go.GoVar("xs"), new Go.GoVar("p"))),
      new Go.GoAssign("c1", new Go.GoIndex(new Go.GoVar("xs"), rtCall("IntAdd", [new Go.GoVar("p"), new Go.GoInt(1)]))),
    ],
    [
      Go.rawGo("acc += c0 + c1"),
      new Go.GoMutate("pRef", rtCall("IntAdd", [new Go.GoVar("p"), new Go.GoInt(1)])),
      new Go.GoMutate("pRef", rtCall("IntAdd", [new Go.GoVar("p"), new Go.GoInt(2)])),
      new Go.GoMutate("__t0", Go.rawGo("true")),
    ],
  );

  // 5. Negative: slice read using `p` AFTER writing `pRef` must fail closed
  const negReadAfterWrite = mkVarStepWhile(
    "negReadAfterWrite",
    Go.TypeInt64.value,
    [new Go.GoAssign("c0", new Go.GoIndex(new Go.GoVar("xs"), new Go.GoVar("p")))],
    [
      new Go.GoMutate("pRef", rtCall("IntAdd", [new Go.GoVar("p"), new Go.GoInt(2)])),
      new Go.GoAssign("c1", new Go.GoIndex(new Go.GoVar("xs"), rtCall("IntAdd", [new Go.GoVar("p"), new Go.GoInt(1)]))),
      Go.rawGo("acc += c0 + c1"),
      new Go.GoMutate("__t0", Go.rawGo("true")),
    ],
  );

  const optDecls = SliceBce.optimizeDecls([varInt, varFloat, varStr, negDoubleWrite, negReadAfterWrite]);
  const intText = printGoDecl(optDecls[0]);
  const floatText = printGoDecl(optDecls[1]);
  const strText = printGoDecl(optDecls[2]);
  const dblText = printGoDecl(optDecls[3]);
  const rawText = printGoDecl(optDecls[4]);

  assert.match(intText, /__bce_w_0 := xs\[pRef:\]/, "varStepInt must get sliding window");
  assert.match(intText, /__bce_w_0 = __bce_w_0\[4:\]/, "varStepInt must advance by 4 after IIFE write");
  assert.match(intText, /__bce_w_0 = __bce_w_0\[2:\]/, "varStepInt must advance by 2 after IIFE write");
  assert.match(intText, /__bce_w_0 = __bce_w_0\[1:\]/, "varStepInt must advance by 1 after direct write");
  assert.match(floatText, /__bce_w_0 := xs\[pRef:\]/, "varStepFloat must get sliding window");
  assert.match(strText, /__bce_w_0 := xs\[pRef:\]/, "varStepStr must get sliding window");
  assert.doesNotMatch(dblText, /__bce_w_/, "double write on same path must fail closed");
  assert.doesNotMatch(rawText, /__bce_w_/, "index read after ref write must fail closed");

  // Live Go -race test verifying exact equivalence incl. fallback when lim > len(xs)-maxOff and float NaN/-0/+Inf
  const dir = goModule(t, "w6f4bce");
  writeGoFile(dir, "gopurs_runtime/runtime.go", runtimeGoCode);
  writeGoFile(
    dir,
    "main_test.go",
    `package main
import (
  "math"
  "testing"
  "gopurs/output/gopurs_runtime"
)
${optDecls.map(printGoDecl).join("\n\n")}

func TestVarStepWhileBce(t *testing.T) {
  // Fast path: 0 triggers +4 (adds 10+20+30=60), 1 triggers +2 (adds 1+5=6), 9 triggers +1 (adds 9)
  xs := []int64{0, 10, 20, 30, 1, 5, 9, 0, 1, 2, 3, 7, 7, 7}
  if got := varStepInt(xs, 0, int64(len(xs)-3)); got != 60+6+9+6 {
    t.Fatalf("varStepInt fast path=%d want %d", got, 60+6+9+6)
  }
  // Fallback path: lim reaches end of slice (len(w) < 4 switches cleanly to fallback without panicking)
  xsShort := []int64{9, 9, 9, 9}
  if got := varStepInt(xsShort, 0, 1); got != 9 {
    t.Fatalf("varStepInt short=%d want 9", got)
  }
  // Float64: NaN triggers +1 (+100), -0.0 and +Inf trigger +2 (+1 for +Inf)
  fs := []float64{math.NaN(), math.Copysign(0, -1), math.Inf(1), math.Inf(-1), 2.5, 0.0}
  if got := varStepFloat(fs, 0, int64(len(fs)-1)); got != 100+1+1 {
    t.Fatalf("varStepFloat=%d want 102", got)
  }
  // String: "hi" (+2 -> len 2+3=5), "a" (+1 -> len 1), "xyz" (+2 -> len 3+2=5)
  ss := []string{"hi", "abc", "a", "xyz", "ok", "z"}
  if got := varStepStr(ss, 0, int64(len(ss)-1)); got != 11 {
    t.Fatalf("varStepStr=%d want 11", got)
  }
  // Negative tests still run correctly
  if got := negDoubleWrite([]int64{1, 2, 3, 4}, 0, 2); got != 3 {
    t.Fatalf("negDoubleWrite=%d want 3", got)
  }
  if got := negReadAfterWrite([]int64{10, 20, 30, 40}, 0, 2); got != 30 {
    t.Fatalf("negReadAfterWrite=%d want 30", got)
  }
}
`,
  );
  runGo(dir, ["test", "-race", "-count=1", "./..."]);
});
