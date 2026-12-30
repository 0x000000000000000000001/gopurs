import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import * as Foldable from "../../../output/Data.Foldable/index.js";
import * as Map from "../../../output/Data.Map/index.js";
import * as Ord from "../../../output/Data.Ord/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import * as Set from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Ref from "../../../output/Effect.Ref/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as GoSymbol from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl, printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as DeclFeatures from "../../../output/Gopurs.Codegen.DeclFeatures/index.js";
import { StmtEmpty, flattenStmts } from "../../../output/Gopurs.Codegen.ExprContext/index.js";
import * as ListOps from "../../../output/Gopurs.Intrinsics.ListOps/index.js";
import * as StringOps from "../../../output/Gopurs.Intrinsics.StringOps/index.js";
import * as LinearOrdMapOwned from "../../../output/Gopurs.Opt.Linear.LinearOrdMapOwned/index.js";
import * as DominatedChars from "../../../output/Gopurs.Opt.Linear.OwnedListLoops.AsciiVersion.DominatedChars/index.js";
import * as Int32Proof from "../../../output/Gopurs.Opt.Linear.STArrayLoops.Int32Range.Proof/index.js";
import { buildPointerAdtMetadata, buildEnumAdtMetadata } from "../../../output/Gopurs.Metadata.AdtMetadata/index.js";
import {
  buildConstructorTypes,
  collectElidedConstructors,
} from "../../../output/Gopurs.Metadata.ConstructorMetadata/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import { TcoExpr } from "../../../output/PureScript.Backend.Optimizer.Codegen.Tco/index.js";
import * as FreeVars from "../../../output/PureScript.Backend.Optimizer.FreeVars/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";

const ann = (type) => ({ span: C.emptySpan, meta: Nothing.value, sourceUsage: Nothing.value, type: new Just(type) });
const qualified = (mod, name) => new C.Qualified(new Just(mod), name);
const qvar = (mod, name, type = C.Any.value) => new TcoExpr(ann(type), new S.Var(qualified(mod, name)));
const lvar = (name, lvl, type = C.Any.value) => new TcoExpr(ann(type), new S.Local(new Just(name), lvl));
const litInt = (n) => new TcoExpr(ann(C.Int.value), new S.Lit(new C.LitInt(n)));
const litStr = (s) => new TcoExpr(ann(C.String.value), new S.Lit(new C.LitString(s)));
const litArr = (xs, elemTy = C.String.value) => new TcoExpr(ann(new C.Array(elemTy)), new S.Lit(new C.LitArray(xs)));
const app = (fn, args, type = C.Any.value) => new TcoExpr(ann(type), new S.App(fn, args));
const raw = Go.rawGo;
const sym = (name) => GoSymbol.generated("Test_Batch3B")(name);
const ref = (name) => new Go.GoRef(new GoSymbol.SymbolReference(sym(name)));
const lref = (name) => new Go.GoRef(new GoSymbol.LocalReference(name));
const rtCall = (fn, args) => new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), fn), args);
const goCall = (fn, args) => new Go.GoCall(fn, args);

const baseMeta = withReboxFields({
  ctorTypes: buildConstructorTypes([]),
  elidedCtors: collectElidedConstructors([]),
  ...buildPointerAdtMetadata([]),
  ...buildEnumAdtMetadata([]),
  flatSumAdts: Map.empty,
  classDeclsFields: Map.empty,
  globalTypes: Map.empty,
  globalFunctions: Map.empty,
});

const mkContext = (bound = Map.empty, extra = {}) => ({
  metadata: baseMeta,
  backendModule: {
    name: "Test.Batch3B",
    imports: Set.empty,
    exports: Set.empty,
    reExports: Set.empty,
    foreign: Map.empty,
    bindings: [],
    dataTypes: Map.empty,
    dataDecls: [],
    classDecls: [],
    comments: [],
    directives: Map.empty,
    implementations: Map.empty,
  },
  codegenStateRef: Ref.new({
    declarations: [],
    globalId: 0,
    reboxPairs: Set.empty,
    recordUnboxers: Map.empty,
    recordBoxers: Map.empty,
    flatSumAdts: Map.empty,
  })(),
  modNameStr: "Test_Batch3B",
  moduleFunctions: Map.empty,
  bound,
  localExprTypes: Map.empty,
  localConstDicts: Map.empty,
  localEqDicts: Map.empty,
  localOrdKinds: Map.empty,
  localStateIdentityDicts: Map.empty,
  localPureWorkers: Map.empty,
  localAdtCtors: Map.empty,
  directEffects: Map.empty,
  recVars: Set.empty,
  tcoIdent: Nothing.value,
  loopCtx: [],
  depth: 0,
  options: { isTail: false, inEffectBlock: false },
  mbExpectedExprType: Nothing.value,
  mbExpectedGoType: Nothing.value,
  ...extra,
});

const miniTranslate = (ctx) => (nextId) => (tco) => {
  const syn = tco.value1;
  if (syn instanceof S.Local) {
    const key = FreeVars.localId(syn.value0)(syn.value1);
    const entry = Map.lookup(Ord.ordString)(key)(ctx.bound);
    if (entry instanceof Just) {
      return { stmts: StmtEmpty.value, expr: new Go.GoVar(entry.value0.name), exprType: entry.value0.goType, nextId };
    }
    throw new Error(`Unbound local ${key}`);
  }
  if (syn instanceof S.Lit && syn.value0 instanceof C.LitString) {
    return { stmts: StmtEmpty.value, expr: new Go.GoString(syn.value0.value0), exprType: Go.TypeString.value, nextId };
  }
  if (syn instanceof S.Lit && syn.value0 instanceof C.LitInt) {
    return {
      stmts: StmtEmpty.value,
      expr: goCall(new Go.GoVar("int64"), [new Go.GoInt(syn.value0.value0)]),
      exprType: Go.TypeInt64.value,
      nextId,
    };
  }
  if (syn instanceof S.Lit && syn.value0 instanceof C.LitBoolean) {
    return {
      stmts: StmtEmpty.value,
      expr: raw(syn.value0.value0 ? "true" : "false"),
      exprType: Go.TypeBool.value,
      nextId,
    };
  }
  if (syn instanceof S.PrimOp && syn.value0 instanceof S.Op2) {
    const op = syn.value0.value0;
    const l = miniTranslate(ctx)(nextId)(syn.value0.value1);
    const r = miniTranslate(ctx)(l.nextId)(syn.value0.value2);
    if (op instanceof S.OpIntNum && op.value0 instanceof S.OpAdd) {
      return {
        stmts: StmtEmpty.value,
        expr: rtCall("IntAdd", [l.expr, r.expr]),
        exprType: Go.TypeInt64.value,
        nextId: r.nextId,
      };
    }
  }
  if (syn instanceof S.Var) {
    const mod = syn.value0.value0 instanceof Just ? syn.value0.value0.value0 : "";
    const name = syn.value0.value1;
    return {
      stmts: StmtEmpty.value,
      expr: new Go.GoVar(`Get_${mod.replace(/\./g, "_")}_${name}`),
      exprType: Go.TypeValue.value,
      nextId,
    };
  }
  throw new Error(`Unhandled syntax in miniTranslate: ${syn.constructor.name}`);
};

const runGoRaceTest = (testBody) => {
  const dir = mkdtempSync(join(tmpdir(), "gopurs-batch3b-"));
  try {
    writeFileSync(join(dir, "go.mod"), "module batch3b_test\n\ngo 1.24\n");
    writeFileSync(join(dir, "runtime.go"), runtimeGoCode.replace("package gopurs_runtime", "package main"));
    writeFileSync(join(dir, "main_test.go"), testBody);
    const res = spawnSync("go", ["test", "-race", "-count=1", "."], {
      cwd: dir,
      encoding: "utf8",
      env: { ...process.env, GOMAXPROCS: "2" },
    });
    assert.equal(res.status, 0, `go test -race failed:\nSTDOUT:\n${res.stdout}\nSTDERR:\n${res.stderr}`);
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
};

const consPtrTy = (elemTy) => {
  const c = Go.constructorNames("Data_List_Types")("Cons");
  return Go.structPointer({
    baseStructName: c.baseStructName,
    fullName: "Data.List.Types.List",
    structName: c.structName,
    symbol: c.symbol,
  })([elemTy]);
};

test("LinearOrdMapOwned promotes nested FieldPath local recursive groups, respects readOnlySlots, and fails closed on escapes/aliases", () => {
  const innerRecTy = new Go.TypeRecord([
    new Tuple("edges", Go.TypeValue.value),
    new Tuple("nodes", Go.TypeValue.value),
  ]);
  const outerRecTy = new Go.TypeRecord([new Tuple("dag", innerRecTy), new Tuple("met", Go.TypeValue.value)]);

  // Read-only module helper: `lookupEdge(k, edges)` reads OrdMap without mutating.
  const readOnlyHelper = new Go.GoFunctionDecl({
    name: sym("Call_Test_Batch3B_hasEdge"),
    params: [new Tuple("k", Go.TypeString.value), new Tuple("m", Go.TypeValue.value)],
    result: Go.TypeBool.value,
    body: new Go.GoBlock([new Go.GoReturn(rtCall("OrdMapMemberStr", [new Go.GoVar("k"), new Go.GoVar("m")]))]),
  });

  // Positive case: local recursive closure `go` mutates `st.P_dag.P_nodes`, `st.P_dag.P_edges`, `st.P_met`
  // while calling read-only helper `hasEdge` on `st.P_dag.P_edges`.
  const outerFn = new Go.GoFunctionDecl({
    name: sym("Call_Test_Batch3B_buildNested"),
    params: [new Tuple("initSt", outerRecTy), new Tuple("n", Go.TypeInt64.value)],
    result: outerRecTy,
    body: new Go.GoBlock([
      raw(
        "var Call_local_Test_Batch3B_go func(struct{\n\tP_dag struct{\n\tP_edges gopurs_runtime.Value\n\tP_nodes gopurs_runtime.Value\n}\n\tP_met gopurs_runtime.Value\n}, int64) struct{\n\tP_dag struct{\n\tP_edges gopurs_runtime.Value\n\tP_nodes gopurs_runtime.Value\n}\n\tP_met gopurs_runtime.Value\n}",
      ),
      new Go.GoMutate("_", new Go.GoVar("Call_local_Test_Batch3B_go")),
      new Go.GoMutate(
        "Call_local_Test_Batch3B_go",
        new Go.GoFuncBlock(
          [new Tuple("st", outerRecTy), new Tuple("i", Go.TypeInt64.value)],
          [
            new Go.GoIfElse(
              new Go.GoBinOp("<=", new Go.GoVar("i"), new Go.GoInt(0)),
              [new Go.GoReturn(new Go.GoVar("st"))],
              [],
            ),
            new Go.GoAssign(
              "k",
              goCall(new Go.GoSelector(new Go.GoVar("strconv"), "FormatInt"), [new Go.GoVar("i"), new Go.GoInt(10)]),
            ),
            new Go.GoAssign(
              "seen",
              goCall(ref("Call_Test_Batch3B_hasEdge"), [
                new Go.GoVar("k"),
                new Go.GoRecordFieldAccess(new Go.GoRecordFieldAccess(new Go.GoVar("st"), "dag"), "edges"),
              ]),
            ),
            new Go.GoIfElse(new Go.GoVar("seen"), [new Go.GoReturn(new Go.GoVar("st"))], []),
            new Go.GoAssign(
              "nextSt",
              new Go.GoRecordDict(outerRecTy, [
                new Tuple(
                  "dag",
                  new Go.GoRecordDict(innerRecTy, [
                    new Tuple(
                      "edges",
                      rtCall("OrdMapInsertStr", [
                        new Go.GoVar("k"),
                        rtCall("Int", [new Go.GoVar("i")]),
                        new Go.GoRecordFieldAccess(new Go.GoRecordFieldAccess(new Go.GoVar("st"), "dag"), "edges"),
                      ]),
                    ),
                    new Tuple(
                      "nodes",
                      rtCall("OrdMapInsertStr", [
                        new Go.GoVar("k"),
                        rtCall("Int", [new Go.GoBinOp("*", new Go.GoVar("i"), new Go.GoInt(2))]),
                        new Go.GoRecordFieldAccess(new Go.GoRecordFieldAccess(new Go.GoVar("st"), "dag"), "nodes"),
                      ]),
                    ),
                  ]),
                ),
                new Tuple(
                  "met",
                  rtCall("OrdMapInsertStr", [
                    new Go.GoVar("k"),
                    rtCall("Bool", [raw("true")]),
                    new Go.GoRecordFieldAccess(new Go.GoVar("st"), "met"),
                  ]),
                ),
              ]),
            ),
            new Go.GoReturn(
              goCall(lref("Call_local_Test_Batch3B_go"), [
                new Go.GoVar("nextSt"),
                new Go.GoBinOp("-", new Go.GoVar("i"), new Go.GoInt(1)),
              ]),
            ),
          ],
          outerRecTy,
        ),
      ),
      new Go.GoReturn(goCall(lref("Call_local_Test_Batch3B_go"), [new Go.GoVar("initSt"), new Go.GoVar("n")])),
    ]),
  });

  // Negative fail-closed case: local recursive closure escapes via return.
  const escapingFn = new Go.GoFunctionDecl({
    name: sym("Call_Test_Batch3B_escapingLocal"),
    params: [new Tuple("initSt", outerRecTy)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      raw(
        "var Call_local_Test_Batch3B_esc func(struct{\n\tP_dag struct{\n\tP_edges gopurs_runtime.Value\n\tP_nodes gopurs_runtime.Value\n}\n\tP_met gopurs_runtime.Value\n}) struct{\n\tP_dag struct{\n\tP_edges gopurs_runtime.Value\n\tP_nodes gopurs_runtime.Value\n}\n\tP_met gopurs_runtime.Value\n}",
      ),
      new Go.GoMutate(
        "Call_local_Test_Batch3B_esc",
        new Go.GoFuncBlock(
          [new Tuple("st", outerRecTy)],
          [
            new Go.GoReturn(
              new Go.GoRecordDict(outerRecTy, [
                new Tuple("dag", new Go.GoRecordFieldAccess(new Go.GoVar("st"), "dag")),
                new Tuple(
                  "met",
                  rtCall("OrdMapInsertStr", [
                    new Go.GoString("x"),
                    rtCall("Int", [new Go.GoInt(1)]),
                    new Go.GoRecordFieldAccess(new Go.GoVar("st"), "met"),
                  ]),
                ),
              ]),
            ),
          ],
          outerRecTy,
        ),
      ),
      new Go.GoAssign("_tmp", goCall(lref("Call_local_Test_Batch3B_esc"), [new Go.GoVar("initSt")])),
      new Go.GoMutate("_", new Go.GoVar("_tmp")),
      new Go.GoReturn(
        rtCall("Func", [
          new Go.GoFuncBlock(
            [new Tuple("_", Go.TypeValue.value)],
            [
              new Go.GoMutate("_", lref("Call_local_Test_Batch3B_esc")),
              new Go.GoReturn(rtCall("Int", [new Go.GoInt(0)])),
            ],
            Go.TypeValue.value,
          ),
        ]),
      ),
    ]),
  });

  // Negative fail-closed case: post-mutation read of old alias `st.P_met`.
  const aliasReadFn = new Go.GoFunctionDecl({
    name: sym("Call_Test_Batch3B_aliasRead"),
    params: [new Tuple("initSt", outerRecTy)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      raw(
        "var Call_local_Test_Batch3B_al func(struct{\n\tP_dag struct{\n\tP_edges gopurs_runtime.Value\n\tP_nodes gopurs_runtime.Value\n}\n\tP_met gopurs_runtime.Value\n}) int64",
      ),
      new Go.GoMutate(
        "Call_local_Test_Batch3B_al",
        new Go.GoFuncBlock(
          [new Tuple("st", outerRecTy)],
          [
            new Go.GoAssign(
              "m2",
              rtCall("OrdMapInsertStr", [
                new Go.GoString("a"),
                rtCall("Int", [new Go.GoInt(1)]),
                new Go.GoRecordFieldAccess(new Go.GoVar("st"), "met"),
              ]),
            ),
            new Go.GoMutate("_", new Go.GoVar("m2")),
            new Go.GoReturn(rtCall("OrdMapSize", [new Go.GoRecordFieldAccess(new Go.GoVar("st"), "met")])),
          ],
          Go.TypeInt64.value,
        ),
      ),
      new Go.GoReturn(goCall(lref("Call_local_Test_Batch3B_al"), [new Go.GoVar("initSt")])),
    ]),
  });

  const optDecls = LinearOrdMapOwned.optimizeDecls("Test_Batch3B")([readOnlyHelper, outerFn, escapingFn, aliasReadFn]);
  const printedBuild = printGoDecl(optDecls[1]);
  const printedEsc = printGoDecl(optDecls[2]);
  const printedAlias = printGoDecl(optDecls[3]);

  assert.match(printedBuild, /OrdMapEnterOwned/, "nested local recursive group must enter owned mode");
  assert.match(printedBuild, /OrdMapSealOwned/, "nested local recursive group must seal owned maps on exit");
  assert.match(printedBuild, /\.P_dag\.P_edges = gopurs_runtime\.OrdMapEnterOwned/, "depth-2 P_dag.P_edges promoted");
  assert.match(printedBuild, /\.P_dag\.P_nodes = gopurs_runtime\.OrdMapEnterOwned/, "depth-2 P_dag.P_nodes promoted");
  assert.match(printedBuild, /\.P_met = gopurs_runtime\.OrdMapEnterOwned/, "depth-1 P_met promoted");
  assert.doesNotMatch(printedEsc, /OrdMapEnterOwned/, "escaping local closure must fail closed");
  assert.doesNotMatch(printedAlias, /OrdMapEnterOwned/, "post-mutation alias read must fail closed");

  // Compile & run under `go test -race` verifying COW immutability of caller's initial maps!
  const goHelper = printGoDecl(optDecls[0]).replaceAll("gopurs_runtime.", "");
  const goBuild = printedBuild.replaceAll("gopurs_runtime.", "");
  runGoRaceTest(`package main

import (
	"strconv"
	"testing"
)

${goHelper}

${goBuild}

func TestNestedLocalRecOwned(t *testing.T) {
	empty := Value{Type: TypeOrdMap}
	baseEdges := OrdMapInsertStr("0", Int(99), empty)
	baseNodes := empty
	baseMet := empty
	initSt := struct{
		P_dag struct{
			P_edges Value
			P_nodes Value
		}
		P_met Value
	}{
		P_dag: struct{
			P_edges Value
			P_nodes Value
		}{P_edges: baseEdges, P_nodes: baseNodes},
		P_met: baseMet,
	}
	res := Call_Test_Batch3B_buildNested(initSt, 40)
	if OrdMapSize(res.P_dag.P_edges) != 41 || OrdMapSize(res.P_dag.P_nodes) != 40 || OrdMapSize(res.P_met) != 40 {
		t.Fatalf("unexpected sizes: edges=%d nodes=%d met=%d", OrdMapSize(res.P_dag.P_edges), OrdMapSize(res.P_dag.P_nodes), OrdMapSize(res.P_met))
	}
	// Caller's original persistent maps must remain completely unmodified!
	if OrdMapSize(baseEdges) != 1 || OrdMapSize(baseNodes) != 0 || OrdMapSize(baseMet) != 0 {
		t.Fatalf("caller maps mutated! edges=%d nodes=%d met=%d", OrdMapSize(baseEdges), OrdMapSize(baseNodes), OrdMapSize(baseMet))
	}
	v, ok := OrdMapLookupStr("25", res.P_dag.P_nodes)
	if !ok || v.IntVal != 50 {
		t.Fatalf("expected nodes[25]=50, got ok=%v v=%d", ok, v.IntVal)
	}
}
`);
});

test("ListOps emits unboxed nub/nubBy/nubEq across Int, String, Boolean, and Number (NaN/-0.0/Inf), fused nub(mapMaybe worker), and stack Foldl reverse", () => {
  const listStrTy = new C.ADT("Data.List.Types.List", ["Data", "List", "Types", "List"], [C.String.value]);
  const listIntTy = new C.ADT("Data.List.Types.List", ["Data", "List", "Types", "List"], [C.Int.value]);
  const listNumTy = new C.ADT("Data.List.Types.List", ["Data", "List", "Types", "List"], [C.Number.value]);
  const listBoolTy = new C.ADT("Data.List.Types.List", ["Data", "List", "Types", "List"], [C.Boolean.value]);

  const xsBound = (name, goTy) => Map.singleton(FreeVars.localId(new Just(name))(1))({ name, goType: goTy });

  // 1. nubBy (ordStringImpl LT EQ GT) over mapMaybe directWorker xs
  const ordStrImpl = app(qvar("Data.Ord", "ordStringImpl"), [
    qvar("Data.Ordering", "LT"),
    qvar("Data.Ordering", "EQ"),
    qvar("Data.Ordering", "GT"),
  ]);
  const workerInfo = {
    reference: new GoSymbol.SymbolReference(sym("Call_Test_Batch3B_extractStr")),
    fArgs: [Go.TypeInt64.value],
    fRet: new Go.TypeStructValue("Data.Maybe.Maybe", [Go.TypeString.value, Go.TypeBool.value]),
    arity: 1,
    arrayFold: Nothing.value,
    codePointFold: Nothing.value,
    pureWorker: Nothing.value,
  };
  const mmExpr = app(
    qvar("Data.List", "mapMaybe"),
    [qvar("Test.Batch3B", "extractStr"), lvar("xs", 1, listIntTy)],
    listStrTy,
  );
  const nubMMCtx = mkContext(xsBound("xs", consPtrTy(Go.TypeInt64.value)), {
    moduleFunctions: Map.singleton("extractStr")(workerInfo),
  });
  const nubMMFn = qvar("Data.List", "nubBy__540829849");
  const nubMMRes = ListOps.emit(miniTranslate)(nubMMCtx)(1)(app(nubMMFn, [ordStrImpl, mmExpr], listStrTy))(nubMMFn)([
    ordStrImpl,
    mmExpr,
  ]);
  assert.ok(nubMMRes instanceof Just, "nubBy over mapMaybe must lower");
  const nubMMCode = printGoExpr(nubMMRes.value0.expr);
  assert.match(nubMMCode, /Call_Test_Batch3B_extractStr/, "fused nub(mapMaybe) must call direct worker without Apply");
  assert.doesNotMatch(nubMMCode, /gopurs_runtime\.Apply/, "fused nub(mapMaybe) must not use boxed Apply");
  assert.match(nubMMCode, /\[8\]string/, "small-set stack array must be used before map spill");

  // 2. nub on Int, Number, Boolean
  const nubFn = qvar("Data.List", "nub");
  const nubIntRes = ListOps.emit(miniTranslate)(mkContext(xsBound("xsI", consPtrTy(Go.TypeInt64.value))))(10)(
    app(nubFn, [qvar("Data.Ord", "ordInt"), lvar("xsI", 1, listIntTy)], listIntTy),
  )(nubFn)([qvar("Data.Ord", "ordInt"), lvar("xsI", 1, listIntTy)]);
  assert.ok(nubIntRes instanceof Just);
  const nubNumRes = ListOps.emit(miniTranslate)(mkContext(xsBound("xsN", consPtrTy(Go.TypeFloat64.value))))(20)(
    app(nubFn, [qvar("Data.Ord", "ordNumber"), lvar("xsN", 1, listNumTy)], listNumTy),
  )(nubFn)([qvar("Data.Ord", "ordNumber"), lvar("xsN", 1, listNumTy)]);
  assert.ok(nubNumRes instanceof Just);
  const nubBoolRes = ListOps.emit(miniTranslate)(mkContext(xsBound("xsB", consPtrTy(Go.TypeBool.value))))(30)(
    app(nubFn, [qvar("Data.Ord", "ordBoolean"), lvar("xsB", 1, listBoolTy)], listBoolTy),
  )(nubFn)([qvar("Data.Ord", "ordBoolean"), lvar("xsB", 1, listBoolTy)]);
  assert.ok(nubBoolRes instanceof Just);

  // 3. Foldl over reverse uses stack [16]T backing array instead of make(..., 0, 256)
  const foldlFn = qvar("Data.Foldable", "foldl");
  const stepAbs = new TcoExpr(
    ann(C.Any.value),
    new S.Abs(
      [new Tuple(new Just("acc"), 2)],
      new TcoExpr(
        ann(C.Any.value),
        new S.Abs(
          [new Tuple(new Just("el"), 3)],
          new TcoExpr(
            ann(C.Int.value),
            new S.PrimOp(
              new S.Op2(new S.OpIntNum(S.OpAdd.value), lvar("acc", 2, C.Int.value), lvar("el", 3, C.Int.value)),
            ),
          ),
        ),
      ),
    ),
  );
  const revXs = app(qvar("Data.List", "reverse"), [lvar("xsI", 1, listIntTy)], listIntTy);
  const foldRevArgs = [qvar("Data.List.Types", "foldableList"), stepAbs, litInt(0), revXs];
  const foldRevRes = ListOps.emit(miniTranslate)(mkContext(xsBound("xsI", consPtrTy(Go.TypeInt64.value))))(40)(
    app(foldlFn, foldRevArgs, C.Int.value),
  )(foldlFn)(foldRevArgs);
  assert.ok(foldRevRes instanceof Just);
  const foldRevCode = printGoExpr(foldRevRes.value0.expr);
  assert.match(foldRevCode, /\[16\]int64/, "foldl(reverse) must use stack [16]T array");
  assert.doesNotMatch(
    foldRevCode,
    /make\(\[\]int64, 0, 256\)/,
    "foldl(reverse) must not eagerly allocate 256-slot heap slice",
  );

  runGoRaceTest(`package main

import (
	"math"
	"strconv"
	"testing"
)

type Constructor_Data_List_Types_Cons[T any] struct {
	Rc uint32
	V0 T
	V1 *Constructor_Data_List_Types_Cons[T]
}

func mkList[T any](xs []T) *Constructor_Data_List_Types_Cons[T] {
	var head *Constructor_Data_List_Types_Cons[T]
	for i := len(xs) - 1; i >= 0; i-- {
		head = &Constructor_Data_List_Types_Cons[T]{Rc: 1, V0: xs[i], V1: head}
	}
	return head
}

func toSlice[T any](head *Constructor_Data_List_Types_Cons[T]) []T {
	var out []T
	for ; head != nil; head = head.V1 {
		out = append(out, head.V0)
	}
	return out
}

func Call_Test_Batch3B_extractStr(x int64) struct{ V0 string; V1 bool } {
	if x < 0 {
		return struct{ V0 string; V1 bool }{"", false}
	}
	return struct{ V0 string; V1 bool }{strconv.FormatInt(x, 10), true}
}

func runNubMM(xs *Constructor_Data_List_Types_Cons[int64]) *Constructor_Data_List_Types_Cons[string] {
	return ${nubMMCode.replaceAll("gopurs_runtime.", "")}
}

func runNubInt(xsI *Constructor_Data_List_Types_Cons[int64]) *Constructor_Data_List_Types_Cons[int64] {
	return ${printGoExpr(nubIntRes.value0.expr).replaceAll("gopurs_runtime.", "")}
}

func runNubNum(xsN *Constructor_Data_List_Types_Cons[float64]) *Constructor_Data_List_Types_Cons[float64] {
	return ${printGoExpr(nubNumRes.value0.expr).replaceAll("gopurs_runtime.", "")}
}

func runNubBool(xsB *Constructor_Data_List_Types_Cons[bool]) *Constructor_Data_List_Types_Cons[bool] {
	return ${printGoExpr(nubBoolRes.value0.expr).replaceAll("gopurs_runtime.", "")}
}

func runFoldRev(xsI *Constructor_Data_List_Types_Cons[int64]) int64 {
	return ${foldRevCode.replaceAll("gopurs_runtime.", "")}
}

func TestListOpsBatch3B(t *testing.T) {
	// Fused nubBy(mapMaybe): tests <= 8 stack path AND > 8 map spill path + order preservation
	in := []int64{3, -1, 1, 3, 2, -5, 4, 5, 6, 7, 8, 9, 10, 2, 10, 11, 1}
	gotS := toSlice(runNubMM(mkList(in)))
	wantS := []string{"3", "1", "2", "4", "5", "6", "7", "8", "9", "10", "11"}
	if len(gotS) != len(wantS) {
		t.Fatalf("nubMM len=%d want=%d (%v)", len(gotS), len(wantS), gotS)
	}
	for i := range wantS {
		if gotS[i] != wantS[i] {
			t.Fatalf("nubMM[%d]=%q want=%q", i, gotS[i], wantS[i])
		}
	}

	// Int nub (empty, singleton zero-alloc, small, large spill)
	if runNubInt(nil) != nil {
		t.Fatal("empty nubInt should be nil")
	}
	single := mkList([]int64{42})
	if runNubInt(single) != single {
		t.Fatal("singleton nubInt should short-circuit without allocation")
	}
	gotI := toSlice(runNubInt(mkList([]int64{5, 2, 5, 1, 2, 9, 8, 7, 6, 4, 3, 0, 9})))
	if len(gotI) != 10 || gotI[0] != 5 || gotI[9] != 0 {
		t.Fatalf("unexpected nubInt: %v", gotI)
	}

	// Number nub: preserves NaN occurrences, deduplicates -0.0/+0.0 preserving first-occurrence sign, handles +/-Inf
	negZero := math.Copysign(0, -1)
	nan := math.NaN()
	posInf := math.Inf(1)
	negInf := math.Inf(-1)
	gotN := toSlice(runNubNum(mkList([]float64{negZero, 0.0, nan, 1.5, posInf, nan, 1.5, negInf, posInf})))
	if len(gotN) != 6 {
		t.Fatalf("expected 6 floats, got %d: %v", len(gotN), gotN)
	}
	if !math.Signbit(gotN[0]) || gotN[0] != 0 {
		t.Fatalf("first zero must preserve -0.0 sign, got %v (signbit=%v)", gotN[0], math.Signbit(gotN[0]))
	}
	if !math.IsNaN(gotN[1]) || gotN[2] != 1.5 || !math.IsInf(gotN[3], 1) || !math.IsNaN(gotN[4]) || !math.IsInf(gotN[5], -1) {
		t.Fatalf("unexpected float nub sequence: %v", gotN)
	}

	// Boolean nub
	gotB := toSlice(runNubBool(mkList([]bool{true, true, false, true, false})))
	if len(gotB) != 2 || !gotB[0] || gotB[1] {
		t.Fatalf("unexpected bool nub: %v", gotB)
	}

	// Foldl reverse: small (<= 16) and spill (> 16)
	small := make([]int64, 10)
	for i := range small { small[i] = int64(i + 1) }
	if s := runFoldRev(mkList(small)); s != 55 {
		t.Fatalf("small foldRev=%d want=55", s)
	}
	big := make([]int64, 50)
	for i := range big { big[i] = int64(i + 1) }
	if s := runFoldRev(mkList(big)); s != 1275 {
		t.Fatalf("big foldRev=%d want=1275", s)
	}
}
`);
});

test("StringOps folds pure ASCII toCharArray literals as pure constants and uses stack fast path for fromCharArray literals", () => {
  const toCharFn = qvar("Data.String.CodeUnits", "toCharArray");
  const asciiRes = StringOps.emit(miniTranslate)(mkContext())(1)(app(toCharFn, [litStr('AB"\\\n\t-_')]))(toCharFn)([
    litStr('AB"\\\n\t-_'),
  ]);
  assert.ok(asciiRes instanceof Just, "pure ASCII toCharArray literal must fold");
  assert.equal(
    Go.isPureTopLevelConstantExpr(asciiRes.value0.expr),
    true,
    "folded []string literal must be a pure top-level constant (no sync.Once)",
  );

  // Non-ASCII / emoji must fail closed to runtime FFI
  const nonAsciiRes = StringOps.emit(miniTranslate)(mkContext())(1)(app(toCharFn, [litStr("héllo🎉")]))(toCharFn)([
    litStr("héllo🎉"),
  ]);
  assert.ok(nonAsciiRes instanceof Nothing, "non-ASCII toCharArray literal must fail closed");

  // fromCharArray on literal array
  const fromCharFn = qvar("Data.String.CodeUnits", "fromCharArray");
  const emptyRes = StringOps.emit(miniTranslate)(mkContext())(1)(app(fromCharFn, [litArr([])]))(fromCharFn)([
    litArr([]),
  ]);
  assert.ok(emptyRes instanceof Just);
  assert.equal(printGoExpr(emptyRes.value0.expr), '""');

  const bound = Map.insert(Ord.ordString)(FreeVars.localId(new Just("c0"))(1))({
    name: "c0",
    goType: Go.TypeString.value,
  })(Map.singleton(FreeVars.localId(new Just("c1"))(2))({ name: "c1", goType: Go.TypeString.value }));
  const lit3 = litArr([lvar("c0", 1, C.String.value), litStr("-"), lvar("c1", 2, C.String.value)]);
  const fcaRes = StringOps.emit(miniTranslate)(mkContext(bound))(5)(app(fromCharFn, [lit3]))(fromCharFn)([lit3]);
  assert.ok(fcaRes instanceof Just);
  const fcaStmts = flattenStmts(fcaRes.value0.stmts).map(printGoExpr).join("\n");
  assert.match(fcaStmts, /var _fca_s_5 \[3\]string/, "fromCharArray literal must use stack [N]string");
  assert.match(fcaStmts, /var _fca_b_5 \[3\]byte/, "fromCharArray literal must use stack [N]byte ASCII fast path");

  runGoRaceTest(`package main

import "testing"

func runFromChar(c0, c1 string) string {
${fcaStmts.replaceAll("gopurs_runtime.", "")}
	return ${printGoExpr(fcaRes.value0.expr)}
}

func TestStringOpsBatch3B(t *testing.T) {
	chars := ${printGoExpr(asciiRes.value0.expr)}
	want := []string{"A", "B", "\\"", "\\\\", "\\n", "\\t", "-", "_"}
	if len(chars) != len(want) {
		t.Fatalf("len=%d want=%d", len(chars), len(want))
	}
	for i := range want {
		if chars[i] != want[i] {
			t.Fatalf("chars[%d]=%q want=%q", i, chars[i], want[i])
		}
	}
	if got := runFromChar("x", "y"); got != "x-y" {
		t.Fatalf("ASCII fromCharArray got=%q want=x-y", got)
	}
	if got := runFromChar("é", "Ω"); got != "é-Ω" {
		t.Fatalf("UTF-8 fallback fromCharArray got=%q want=é-Ω", got)
	}
}
`);
});

test("DeclFeatures detects IntMul/IntMulGuarded* and Proof narrows int26 IntMul + guards inductive GoFuncBlock loops (failing closed on >= 2^26)", () => {
  // 1. DeclFeatures must set bitGuardedMul on IntMul and IntMulGuardedLeft
  const mulDecl = new Go.GoFunctionDecl({
    name: sym("Call_Test_Batch3B_mul26"),
    params: [new Tuple("x", Go.TypeInt64.value), new Tuple("y", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "a",
        rtCall("IntBitAnd", [new Go.GoVar("x"), goCall(new Go.GoVar("int64"), [new Go.GoInt(65535)])]),
      ),
      new Go.GoAssign("b", rtCall("IntZshr", [new Go.GoVar("y"), goCall(new Go.GoVar("int64"), [new Go.GoInt(16)])])),
      new Go.GoReturn(rtCall("IntMul", [new Go.GoVar("a"), new Go.GoVar("b")])),
    ]),
  });
  const feats = DeclFeatures.scanDecls([mulDecl]);
  assert.equal(
    DeclFeatures.hasFeature(feats)(DeclFeatures.bitGuardedMul),
    true,
    "DeclFeatures must set bitGuardedMul for IntMul",
  );

  const xySet = Set.fromFoldable(Foldable.foldableArray)(Ord.ordString)(["x", "y"]);
  const mulSimp = Int32Proof.simplifyProvenInt32Muls(xySet)(Set.empty)(Set.empty)(mulDecl.value0.body);
  const mulCode = printGoExpr(mulSimp);
  assert.doesNotMatch(
    mulCode,
    /gopurs_runtime\.IntMul\(/,
    "int26 operands (& 65535 and >> 16) must narrow IntMul to int64(int32(a * b))",
  );
  assert.match(mulCode, /int64\(int32\(\(a\) \* \(b\)\)\)/);

  // 2. Fail-closed: |operand| >= 2^26 (e.g. & 0x3fffffff) MUST keep gopurs_runtime.IntMul!
  const wideMulBody = new Go.GoBlock([
    new Go.GoAssign(
      "a",
      rtCall("IntBitAnd", [new Go.GoVar("x"), goCall(new Go.GoVar("int64"), [new Go.GoInt(0x3fffffff)])]),
    ),
    new Go.GoAssign(
      "b",
      rtCall("IntBitAnd", [new Go.GoVar("y"), goCall(new Go.GoVar("int64"), [new Go.GoInt(0x3fffffff)])]),
    ),
    new Go.GoReturn(rtCall("IntMul", [new Go.GoVar("a"), new Go.GoVar("b")])),
  ]);
  const wideSimp = Int32Proof.simplifyProvenInt32Muls(xySet)(Set.empty)(Set.empty)(wideMulBody);
  assert.match(printGoExpr(wideSimp), /gopurs_runtime\.IntMul\(/, "operands >= 2^26 must NOT bypass IEEE-754 IntMul");

  // 3. GoFuncBlock inductive loop entry guard
  const loopFn = new Go.GoFuncBlock(
    [new Tuple("n_loop", Go.TypeInt64.value), new Tuple("h_loop", Go.TypeInt64.value)],
    [
      new Go.GoFor("lbl_hash", [
        raw("var n int64 = n_loop"),
        raw("var h int64 = h_loop"),
        new Go.GoIfElse(
          new Go.GoBinOp("<=", new Go.GoVar("n"), new Go.GoInt(0)),
          [new Go.GoReturn(new Go.GoVar("h"))],
          [],
        ),
        new Go.GoAssign(
          "t",
          rtCall("IntMulGuardedLeft", [
            new Go.GoVar("h"),
            goCall(new Go.GoVar("int64"), [new Go.GoInt(435)]),
            new Go.GoBinOp("<<", goCall(new Go.GoVar("int64"), [new Go.GoInt(1)]), new Go.GoInt(44)),
          ]),
        ),
        new Go.GoMutate(
          "n_loop",
          rtCall("IntSub", [new Go.GoVar("n"), goCall(new Go.GoVar("int64"), [new Go.GoInt(1)])]),
        ),
        new Go.GoMutate(
          "h_loop",
          new Go.GoBinOp("&", new Go.GoVar("t"), goCall(new Go.GoVar("int64"), [new Go.GoInt(65535)])),
        ),
        new Go.GoContinue("lbl_hash"),
      ]),
    ],
    Go.TypeInt64.value,
  );
  const loopSimp = Int32Proof.simplifyProvenInt32Muls(Set.empty)(Set.empty)(Set.empty)(loopFn);
  const loopCode = printGoExpr(loopSimp);
  assert.match(loopCode, /int64\(int32\(h_loop\)\)/, "GoFuncBlock loop must guard entry on inductive int32 params");
  assert.match(loopCode, /int64\(int32\(\(h\) \* \(int64\(435\)\)\)\)/, "fast branch must eliminate IntMulGuardedLeft");
  assert.match(loopCode, /lbl_hash__mfb:/, "fallback branch must preserve suffixed label for out-of-range int64 entry");

  runGoRaceTest(`package main

import "testing"

func runMul26(x, y int64) int64 {
${mulCode.replaceAll("gopurs_runtime.", "")}
}

var runLoop = ${loopCode.replaceAll("gopurs_runtime.", "")}

func refLoop(n, h int64) int64 {
	for n > 0 {
		t := IntMulGuardedLeft(h, 435, int64(1)<<44)
		n = IntSub(n, 1)
		h = t & 65535
	}
	return h
}

func TestIntMulProofBatch3B(t *testing.T) {
	cases := [][2]int64{{0, 0}, {65535, 65535 << 16}, {-1, -1}, {123456789, 987654321}}
	for _, tc := range cases {
		got := runMul26(tc[0], tc[1])
		want := IntMul(IntBitAnd(tc[0], 65535), IntZshr(tc[1], 16))
		if got != want {
			t.Fatalf("mul26(%d,%d)=%d want=%d", tc[0], tc[1], got, want)
		}
	}
	// Verify IEEE-754 discrepancy on 0x3fffffff * 0x3fffffff (why int26 cap is strictly required!)
	wide := int64(0x3fffffff)
	if IntMul(wide, wide) == int64(int32(wide*wide)) {
		t.Fatal("expected IEEE-754 rounding difference at 0x3fffffff*0x3fffffff")
	}
	// Verify inductive loop fast path (in-range int32) AND fallback path (out-of-range int64 > 2^44)
	for _, h0 := range []int64{0, 8997, -12345, int64(1) << 46, -(int64(1) << 46)} {
		if got, want := runLoop(5, h0), refLoop(5, h0); got != want {
			t.Fatalf("loop(5, %d)=%d want=%d", h0, got, want)
		}
	}
}
`);
});

test("DominatedChars simplifies proven-ASCII byte bounds, preserves raw braces, strips dead closures/vars/labels, and inlines single-call closures", () => {
  // Positive: ASCII loop with dead UTF-8 branch, unused var __dead, unused label end_branch_9,
  // dead helper closure `deadHelper`, and single-call non-rec closure `goLoop`.
  const body = new Go.GoBlock([
    raw("var deadHelper func(int64) int64"),
    new Go.GoMutate("_", new Go.GoVar("deadHelper")),
    raw("var goLoop func(int64) int64"),
    new Go.GoMutate("_", new Go.GoVar("goLoop")),
    new Go.GoMutate(
      "deadHelper",
      new Go.GoFuncBlock(
        [new Tuple("x", Go.TypeInt64.value)],
        [new Go.GoReturn(goCall(lref("goLoop"), [new Go.GoVar("x")]))],
        Go.TypeInt64.value,
      ),
    ),
    new Go.GoMutate(
      "goLoop",
      new Go.GoFuncBlock(
        [new Tuple("i_loop", Go.TypeInt64.value)],
        [
          new Go.GoFor("loop_lbl", [
            raw("var i int64 = i_loop"),
            new Go.GoIfElse(
              new Go.GoBinOp(
                ">=",
                new Go.GoVar("i"),
                goCall(new Go.GoVar("int64"), [goCall(new Go.GoVar("len"), [new Go.GoVar("s")])]),
              ),
              [new Go.GoReturn(new Go.GoVar("i"))],
              [],
            ),
            raw("var __cu_c byte"),
            raw("var __cu_ok bool"),
            raw("if uint64(i) < uint64(len(s)) { __cu_c = s[i]; __cu_ok = true }"),
            new Go.GoIfElse(
              new Go.GoPrefixOp("!", new Go.GoVar("__cu_ok")),
              [new Go.GoReturn(new Go.GoInt(0))],
              [
                new Go.GoAssign("c", goCall(new Go.GoVar("int64"), [new Go.GoVar("__cu_c")])),
                raw("var __dead int64"),
                raw("{"),
                new Go.GoIfElse(
                  new Go.GoBinOp("<", new Go.GoVar("c"), goCall(new Go.GoVar("int64"), [new Go.GoInt(128)])),
                  [
                    new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
                    new Go.GoContinue("loop_lbl"),
                  ],
                  [],
                ),
                raw("}"),
                raw("{"),
                new Go.GoIfElse(
                  new Go.GoBinOp("<", new Go.GoVar("c"), goCall(new Go.GoVar("int64"), [new Go.GoInt(2048)])),
                  [new Go.GoReturn(goCall(lref("deadHelper"), [new Go.GoVar("c")]))],
                  [],
                ),
                raw("}"),
                new Go.GoReturn(new Go.GoVar("__dead")),
              ],
            ),
          ]),
        ],
        Go.TypeInt64.value,
      ),
    ),
    new Go.GoReturn(goCall(lref("goLoop"), [new Go.GoInt(0)])),
  ]);

  const simp = DominatedChars.simplifyAsciiTrue(Map.empty)(Set.empty)(body);
  const printed = printGoExpr(simp);
  assert.doesNotMatch(printed, /deadHelper/, "unreachable UTF-8 helper closure must be dead-stripped");
  assert.doesNotMatch(printed, /__dead/, "unused local var declaration must be dead-stripped");
  assert.doesNotMatch(printed, /var goLoop/, "single-call non-rec local closure must be inlined");
  assert.doesNotMatch(printed, /2048/, "unreachable multi-byte UTF-8 branch must be truncated");

  // Also test unused raw label stripping when a dead `if c >= 128 { goto end_branch_9 }` folds to false:
  const labelBody = new Go.GoBlock([
    raw("var __cu_c byte"),
    raw("var __cu_ok bool"),
    raw("if uint64(0) < uint64(len(s)) { __cu_c = s[0]; __cu_ok = true }"),
    new Go.GoAssign("c", goCall(new Go.GoVar("int64"), [new Go.GoVar("__cu_c")])),
    new Go.GoIfElse(
      new Go.GoBinOp(">=", new Go.GoVar("c"), goCall(new Go.GoVar("int64"), [new Go.GoInt(128)])),
      [raw("goto end_branch_9")],
      [],
    ),
    raw("end_branch_9:"),
    new Go.GoReturn(new Go.GoVar("c")),
  ]);
  const labelPrinted = printGoExpr(DominatedChars.simplifyAsciiTrue(Map.empty)(Set.empty)(labelBody));
  assert.doesNotMatch(labelPrinted, /end_branch_9/, "unused raw goto label after false-branch fold must be stripped");

  // Negative fail-closed: mutated `c` must NOT fold `c < 128`!
  const mutatedBody = new Go.GoBlock([
    raw("var __cu_c byte"),
    raw("var __cu_ok bool"),
    raw("if uint64(0) < uint64(len(s)) { __cu_c = s[0]; __cu_ok = true }"),
    new Go.GoAssign("c", goCall(new Go.GoVar("int64"), [new Go.GoVar("__cu_c")])),
    new Go.GoMutate("c", new Go.GoInt(500)),
    new Go.GoIfElse(
      new Go.GoBinOp("<", new Go.GoVar("c"), goCall(new Go.GoVar("int64"), [new Go.GoInt(128)])),
      [new Go.GoReturn(new Go.GoInt(1))],
      [new Go.GoReturn(new Go.GoInt(2))],
    ),
  ]);
  const mutPrinted = printGoExpr(DominatedChars.simplifyAsciiTrue(Map.empty)(Set.empty)(mutatedBody));
  assert.match(mutPrinted, /128/, "mutated code variable must NOT fold c < 128");

  runGoRaceTest(`package main

import "testing"

func countAscii(s string) int64 {
${printed}
}

func TestDominatedCharsBatch3B(t *testing.T) {
	if got := countAscii("hello_world"); got != 11 {
		t.Fatalf("countAscii got=%d want=11", got)
	}
	if got := countAscii(""); got != 0 {
		t.Fatalf("countAscii empty got=%d want=0", got)
	}
}
`);
});
