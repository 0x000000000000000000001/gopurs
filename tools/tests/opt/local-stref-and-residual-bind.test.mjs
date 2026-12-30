import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import * as Map from "../../../output/Data.Map/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { ordString } from "../../../output/Data.Ord/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Ref from "../../../output/Effect.Ref/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { SymbolReference, generated } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl, printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import { StmtEmpty, StmtLeaf, flattenStmts } from "../../../output/Gopurs.Codegen.ExprContext/index.js";
import * as STArray from "../../../output/Gopurs.Intrinsics.ArrayOps.STArray/index.js";
import { emit as emitBranch } from "../../../output/Gopurs.Opt.Effects.ImmediateEffectBranches/index.js";
import * as ResidualEffectBind from "../../../output/Gopurs.Opt.Effects.ResidualEffectBind/index.js";
import * as LocalSTRefs from "../../../output/Gopurs.Opt.Linear.LocalSTRefs/index.js";
import * as PrivateSTRegions from "../../../output/Gopurs.Opt.Linear.PrivateSTRegions/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import { TcoExpr } from "../../../output/PureScript.Backend.Optimizer.Codegen.Tco/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { localId } from "../../../output/PureScript.Backend.Optimizer.FreeVars/index.js";
import { NeutralExpr } from "../../../output/PureScript.Backend.Optimizer.Semantics/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";

const rtCall = (fn, args) => new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), fn), args);
const symRef = (name) => new Go.GoRef(new SymbolReference(generated("Test")(name)));
const fnDecl = (name, params, result, stmts) =>
  new Go.GoFunctionDecl({
    name: generated("Test")(name),
    params,
    result,
    body: new Go.GoBlock(stmts),
  });

test("LocalSTRefs scalarizes Int, Number (IEEE-754), String, Boolean, Record, and Value refs while failing closed on escapes and aliases", (t) => {
  // 1. Int ref with snapshot before overwrite, self-write, Bool(cond).IntVal != 0 loop, and STArrayPush -> STArrayPushInt
  const intLoopDecl = fnDecl(
    "IntLoopAndPush",
    [new Tuple("n", Go.TypeInt64.value), new Tuple("out", Go.TypeValue.value)],
    Go.TypeInt64.value,
    [
      new Go.GoAssign("iRef", rtCall("NewSTRef", [rtCall("Int", [new Go.GoInt(0)])])),
      new Go.GoAssign("accRef", rtCall("NewSTRef", [rtCall("Int", [new Go.GoInt(0)])])),
      new Go.GoFor("", [
        new Go.GoAssign("curI", new Go.GoSelector(rtCall("ReadSTRef", [new Go.GoVar("iRef")]), "IntVal")),
        new Go.GoIfElse(
          new Go.GoPrefixOp(
            "!",
            new Go.GoBinOp(
              "!=",
              new Go.GoSelector(
                rtCall("Bool", [new Go.GoBinOp("<", new Go.GoVar("curI"), new Go.GoVar("n"))]),
                "IntVal",
              ),
              new Go.GoInt(0),
            ),
          ),
          [Go.rawGo("break")],
          [],
        ),
        new Go.GoAssign("snap", rtCall("ReadSTRef", [new Go.GoVar("accRef")])),
        new Go.GoMutate(
          "_",
          rtCall("WriteSTRef", [
            new Go.GoVar("accRef"),
            rtCall("Int", [
              rtCall("IntAdd", [new Go.GoSelector(new Go.GoVar("snap"), "IntVal"), new Go.GoVar("curI")]),
            ]),
          ]),
        ),
        // Read snap AFTER write to verify snapshot isolation!
        new Go.GoMutate(
          "_",
          rtCall("STArrayPush", [new Go.GoVar("out"), rtCall("ReadSTRef", [new Go.GoVar("accRef")])]),
        ),
        new Go.GoMutate(
          "_",
          rtCall("WriteSTRef", [
            new Go.GoVar("iRef"),
            rtCall("Int", [rtCall("IntAdd", [new Go.GoVar("curI"), new Go.GoInt(1)])]),
          ]),
        ),
      ]),
      new Go.GoReturn(new Go.GoSelector(rtCall("ReadSTRef", [new Go.GoVar("accRef")]), "IntVal")),
    ],
  );

  // 2. Float64 ref preserving IEEE-754 NaN, -0.0, +/-Inf, and non-associativity
  const floatDecl = fnDecl(
    "FloatRef",
    [new Tuple("a", Go.TypeFloat64.value), new Tuple("b", Go.TypeFloat64.value), new Tuple("c", Go.TypeFloat64.value)],
    Go.TypeFloat64.value,
    [
      new Go.GoAssign("fRef", rtCall("NewSTRef", [rtCall("Float", [new Go.GoVar("a")])])),
      new Go.GoAssign(
        "v1",
        new Go.GoCall(new Go.GoSelector(rtCall("ReadSTRef", [new Go.GoVar("fRef")]), "FloatVal"), []),
      ),
      new Go.GoMutate(
        "_",
        rtCall("WriteSTRef", [
          new Go.GoVar("fRef"),
          rtCall("Float", [new Go.GoBinOp("+", new Go.GoVar("v1"), new Go.GoVar("b"))]),
        ]),
      ),
      new Go.GoAssign(
        "v2",
        new Go.GoCall(new Go.GoSelector(rtCall("ReadSTRef", [new Go.GoVar("fRef")]), "FloatVal"), []),
      ),
      new Go.GoMutate(
        "_",
        rtCall("WriteSTRef", [
          new Go.GoVar("fRef"),
          rtCall("Float", [new Go.GoBinOp("+", new Go.GoVar("v2"), new Go.GoVar("c"))]),
        ]),
      ),
      new Go.GoReturn(new Go.GoCall(new Go.GoSelector(rtCall("ReadSTRef", [new Go.GoVar("fRef")]), "FloatVal"), [])),
    ],
  );

  // 3. String + Bool refs + ref-to-ref init + STArrayPushString/Bool upgrades
  const strBoolDecl = fnDecl(
    "StrBoolRef",
    [
      new Tuple("s0", Go.TypeString.value),
      new Tuple("b0", Go.TypeBool.value),
      new Tuple("outS", Go.TypeValue.value),
      new Tuple("outB", Go.TypeValue.value),
    ],
    Go.TypeString.value,
    [
      new Go.GoAssign("sRef", rtCall("NewSTRef", [rtCall("Str", [new Go.GoVar("s0")])])),
      new Go.GoAssign("sCopy", rtCall("NewSTRef", [rtCall("ReadSTRef", [new Go.GoVar("sRef")])])),
      new Go.GoAssign("bRef", rtCall("NewSTRef", [rtCall("Bool", [new Go.GoVar("b0")])])),
      new Go.GoMutate("_", rtCall("WriteSTRef", [new Go.GoVar("sRef"), rtCall("Str", [new Go.GoString("mutated")])])),
      new Go.GoMutate("_", rtCall("STArrayPush", [new Go.GoVar("outS"), rtCall("ReadSTRef", [new Go.GoVar("sCopy")])])),
      new Go.GoMutate("_", rtCall("STArrayPush", [new Go.GoVar("outB"), rtCall("ReadSTRef", [new Go.GoVar("bRef")])])),
      new Go.GoReturn(new Go.GoCall(new Go.GoSelector(rtCall("ReadSTRef", [new Go.GoVar("sRef")]), "StrVal"), [])),
    ],
  );

  // 4. Record ref with matching BoxRec_Pair / UnboxRec_Pair
  const pairRecType = new Go.TypeNamed(generated("Test")("PairRec"));
  const recDecl = fnDecl("RecRef", [new Tuple("p0", pairRecType)], pairRecType, [
    new Go.GoAssign("rRef", rtCall("NewSTRef", [new Go.GoCall(symRef("BoxRec_Pair"), [new Go.GoVar("p0")])])),
    new Go.GoAssign("cur", new Go.GoCall(symRef("UnboxRec_Pair"), [rtCall("ReadSTRef", [new Go.GoVar("rRef")])])),
    new Go.GoMutate(
      "_",
      rtCall("WriteSTRef", [
        new Go.GoVar("rRef"),
        new Go.GoCall(symRef("BoxRec_Pair"), [Go.rawGo('PairRec{A: cur.A + 1, B: cur.B + "!"}')]),
      ]),
    ),
    new Go.GoReturn(new Go.GoCall(symRef("UnboxRec_Pair"), [rtCall("ReadSTRef", [new Go.GoVar("rRef")])])),
  ]);

  // 5. Heterogeneous Value ref (Int then Str -> demotes safely to stack Value, zero NewSTRef!)
  const heteroDecl = fnDecl("HeteroValueRef", [new Tuple("flag", Go.TypeBool.value)], Go.TypeValue.value, [
    new Go.GoAssign("vRef", rtCall("NewSTRef", [rtCall("Int", [new Go.GoInt(7)])])),
    new Go.GoIfElse(
      new Go.GoVar("flag"),
      [new Go.GoMutate("_", rtCall("WriteSTRef", [new Go.GoVar("vRef"), rtCall("Str", [new Go.GoString("changed")])]))],
      [],
    ),
    new Go.GoReturn(rtCall("ReadSTRef", [new Go.GoVar("vRef")])),
  ]);

  // 6. NEGATIVE: Aliased ref (`alias := ref`) MUST NOT scalarize (fail-closed)
  const aliasedDecl = fnDecl("AliasedRefFailClosed", [], Go.TypeInt64.value, [
    new Go.GoAssign("orig", rtCall("NewSTRef", [rtCall("Int", [new Go.GoInt(1)])])),
    new Go.GoAssign("alias", new Go.GoVar("orig")),
    new Go.GoMutate("_", rtCall("WriteSTRef", [new Go.GoVar("alias"), rtCall("Int", [new Go.GoInt(99)])])),
    new Go.GoReturn(new Go.GoSelector(rtCall("ReadSTRef", [new Go.GoVar("orig")]), "IntVal")),
  ]);

  // 7. NEGATIVE: Escaping ref passed to external helper MUST NOT scalarize
  const escapingDecl = fnDecl("EscapingRefFailClosed", [], Go.TypeInt64.value, [
    new Go.GoAssign("esc", rtCall("NewSTRef", [rtCall("Int", [new Go.GoInt(5)])])),
    new Go.GoMutate("_", new Go.GoCall(new Go.GoVar("bumpExternalRef"), [new Go.GoVar("esc")])),
    new Go.GoReturn(new Go.GoSelector(rtCall("ReadSTRef", [new Go.GoVar("esc")]), "IntVal")),
  ]);

  // 8. NEGATIVE: Returning ref directly MUST NOT scalarize
  const returningDecl = fnDecl("ReturningRefFailClosed", [], Go.TypeValue.value, [
    new Go.GoAssign("ret", rtCall("NewSTRef", [rtCall("Int", [new Go.GoInt(12)])])),
    new Go.GoReturn(new Go.GoVar("ret")),
  ]);

  // 9. NEGATIVE: Mention in GoRaw MUST NOT scalarize
  const rawDecl = fnDecl("RawMentionFailClosed", [], Go.TypeInt64.value, [
    new Go.GoAssign("rawRef", rtCall("NewSTRef", [rtCall("Int", [new Go.GoInt(3)])])),
    Go.rawGo("bumpExternalRef(rawRef)"),
    new Go.GoReturn(new Go.GoSelector(rtCall("ReadSTRef", [new Go.GoVar("rawRef")]), "IntVal")),
  ]);

  const optimized = LocalSTRefs.optimizeDecls([
    intLoopDecl,
    floatDecl,
    strBoolDecl,
    recDecl,
    heteroDecl,
    aliasedDecl,
    escapingDecl,
    returningDecl,
    rawDecl,
  ]);
  const printed = optimized.map(printGoDecl);
  const [intGo, floatGo, strBoolGo, recGo, heteroGo, aliasedGo, escapingGo, returningGo, rawGo] = printed;

  // Positive assertions
  assert.doesNotMatch(intGo, /NewSTRef|ReadSTRef|WriteSTRef/, "IntLoopAndPush should eliminate all STRef calls");
  assert.match(intGo, /STArrayPushInt\(/, "IntLoopAndPush should upgrade STArrayPush to STArrayPushInt");
  assert.doesNotMatch(
    intGo,
    /gopurs_runtime\.Bool\(/,
    "IntLoopAndPush should eliminate redundant Bool(cond).IntVal != 0",
  );

  assert.doesNotMatch(floatGo, /NewSTRef|ReadSTRef|WriteSTRef/, "FloatRef should eliminate all STRef calls");
  assert.doesNotMatch(strBoolGo, /NewSTRef|ReadSTRef|WriteSTRef/, "StrBoolRef should eliminate all STRef calls");
  assert.match(strBoolGo, /STArrayPushString\(/, "StrBoolRef should upgrade STArrayPush to STArrayPushString");
  assert.match(strBoolGo, /STArrayPushBool\(/, "StrBoolRef should upgrade STArrayPush to STArrayPushBool");
  assert.doesNotMatch(
    recGo,
    /NewSTRef|ReadSTRef|WriteSTRef|BoxRec_Pair|UnboxRec_Pair/,
    "RecRef should scalarize record ref without boxing",
  );
  assert.doesNotMatch(heteroGo, /NewSTRef|ReadSTRef|WriteSTRef/, "HeteroValueRef should stack-allocate Value ref");

  // Negative fail-closed assertions
  assert.match(aliasedGo, /NewSTRef/, "AliasedRefFailClosed must keep NewSTRef");
  assert.match(escapingGo, /NewSTRef/, "EscapingRefFailClosed must keep NewSTRef");
  assert.match(returningGo, /NewSTRef/, "ReturningRefFailClosed must keep NewSTRef");
  assert.match(rawGo, /NewSTRef/, "RawMentionFailClosed must keep NewSTRef");

  // Execute all 9 functions in Go with -race!
  const dir = mkdtempSync(join(tmpdir(), "gopurs-local-stref-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  mkdirSync(join(dir, "runtime"), { recursive: true });
  writeFileSync(join(dir, "go.mod"), "module localstreftest\n\ngo 1.23\n");
  writeFileSync(join(dir, "runtime", "runtime.go"), runtimeGoCode);
  writeFileSync(
    join(dir, "local_stref_test.go"),
    `package main

import (
	"math"
	"testing"
	gopurs_runtime "localstreftest/runtime"
)

type PairRec struct {
	A int64
	B string
}

func BoxRec_Pair(p PairRec) gopurs_runtime.Value {
	return gopurs_runtime.RecordDict2("A", "B", gopurs_runtime.Int(p.A), gopurs_runtime.Str(p.B))
}

func UnboxRec_Pair(v gopurs_runtime.Value) PairRec {
	return PairRec{A: gopurs_runtime.RecordGet(v, "A").IntVal, B: gopurs_runtime.RecordGet(v, "B").StrVal()}
}

func bumpExternalRef(r gopurs_runtime.Value) gopurs_runtime.Value {
	cur := gopurs_runtime.ReadSTRef(r).IntVal
	return gopurs_runtime.WriteSTRef(r, gopurs_runtime.Int(cur+7))
}

${printed.join("\n\n")}

func TestLocalSTRefsExecution(t *testing.T) {
	outI := gopurs_runtime.STArrayNew()
	if got := IntLoopAndPush(5, outI); got != 10 {
		t.Fatalf("IntLoopAndPush(5) = %d, want 10", got)
	}
	bytes := gopurs_runtime.STArrayBytes(outI)
	if len(bytes) != 5 || bytes[0] != 0 || bytes[1] != 1 || bytes[2] != 3 || bytes[3] != 6 || bytes[4] != 10 {
		t.Fatalf("unexpected pushed bytes: %v", bytes)
	}

	// IEEE-754 non-associativity: (1e16 + (-1e16)) + 1.0 == 1.0, whereas 1e16 + (-1e16 + 1.0) == 0.0
	if got := FloatRef(1e16, -1e16, 1.0); got != 1.0 {
		t.Fatalf("FloatRef non-associativity got %v, want 1.0", got)
	}
	negZero := math.Copysign(0, -1)
	if got := FloatRef(negZero, negZero, negZero); got != 0 || !math.Signbit(got) {
		t.Fatalf("FloatRef -0.0 got %v", got)
	}
	if got := FloatRef(math.NaN(), 1.0, 2.0); !math.IsNaN(got) {
		t.Fatalf("FloatRef NaN got %v", got)
	}
	if got := FloatRef(math.Inf(1), -1.0, 0.0); !math.IsInf(got, 1) {
		t.Fatalf("FloatRef +Inf got %v", got)
	}

	outS := gopurs_runtime.STArrayNew()
	outB := gopurs_runtime.STArrayNew()
	if got := StrBoolRef("initial", true, outS, outB); got != "mutated" {
		t.Fatalf("StrBoolRef = %q, want mutated", got)
	}
	if ss := gopurs_runtime.STArrayStrs(outS); len(ss) != 1 || ss[0] != "initial" {
		t.Fatalf("sCopy snapshot failed: %v", ss)
	}
	if bs := gopurs_runtime.STArrayBools(outB); len(bs) != 1 || !bs[0] {
		t.Fatalf("bRef push failed: %v", bs)
	}

	if got := RecRef(PairRec{A: 10, B: "ok"}); got.A != 11 || got.B != "ok!" {
		t.Fatalf("RecRef = %+v", got)
	}

	if got := HeteroValueRef(false); got.IntVal != 7 {
		t.Fatalf("HeteroValueRef(false) = %+v", got)
	}
	if got := HeteroValueRef(true); got.StrVal() != "changed" {
		t.Fatalf("HeteroValueRef(true) = %+v", got)
	}

	// Negative fail-closed tests must preserve aliasing and mutation visibility!
	if got := AliasedRefFailClosed(); got != 99 {
		t.Fatalf("AliasedRefFailClosed = %d, want 99", got)
	}
	if got := EscapingRefFailClosed(); got != 12 {
		t.Fatalf("EscapingRefFailClosed = %d, want 12", got)
	}
	ret := ReturningRefFailClosed()
	if gopurs_runtime.ReadSTRef(ret).IntVal != 12 {
		t.Fatalf("ReturningRefFailClosed read = %+v", gopurs_runtime.ReadSTRef(ret))
	}
	if got := RawMentionFailClosed(); got != 10 {
		t.Fatalf("RawMentionFailClosed = %d, want 10", got)
	}
}
`,
  );

  const goRes = spawnSync("go", ["test", "-race", "-count=1", "-v", "."], {
    cwd: dir,
    encoding: "utf8",
    env: { ...process.env, GOWORK: "off" },
    timeout: 120000,
  });
  assert.ifError(goRes.error);
  assert.equal(goRes.status, 0, goRes.stdout + goRes.stderr);
});

test("PrivateSTRegions admits ST.for, STArray length/peek/poke/Partial peek/poke and falls back on non-private arrays", () => {
  const te = (syn) => new TcoExpr(null, syn);
  const tqvar = (m, n) => te(new S.Var(new C.Qualified(new Just(m), n)));
  const tloc = (lvl, n = "v") => te(new S.Local(new Just(n), lvl));
  const tapp = (fn, ...args) => te(new S.App(fn, args));
  const teffApp = (m, n, ...args) => te(new S.UncurriedEffectApp(tqvar(m, n), args));
  const tbind = (lvl, act, body, n = "v") => te(new S.EffectBind(new Just(n), lvl, act, body));
  const tpure = (v) => te(new S.EffectPure(v));
  const tint = (n) => te(new S.Lit(new C.LitInt(n)));
  const trun = (body) => tapp(tqvar("Control.Monad.ST.Internal", "run"), body);

  // Private array with ST.for, pushImpl, lengthImpl, peekImpl, pokeImpl, Partial.peekImpl, Partial.pokeImpl
  const loopBody = te(
    new S.Abs(
      [new Tuple(new Just("i"), 10)],
      te(
        new S.EffectDefer(
          tbind(
            11,
            teffApp("Data.Array.ST", "pushImpl", tloc(10, "i"), tloc(0, "arr")),
            tbind(
              12,
              teffApp("Data.Array.ST", "lengthImpl", tloc(0, "arr")),
              tbind(
                13,
                teffApp("Data.Array.ST.Partial", "peekImpl", tint(0), tloc(0, "arr")),
                teffApp("Data.Array.ST.Partial", "pokeImpl", tint(0), tloc(12, "len"), tloc(0, "arr")),
              ),
            ),
          ),
        ),
      ),
    ),
  );
  const privFor = trun(
    tbind(
      0,
      tqvar("Data.Array.ST", "new"),
      tbind(
        1,
        tapp(tqvar("Control.Monad.ST.Internal", "for"), tint(0), tint(4), loopBody),
        tbind(
          2,
          teffApp("Data.Array.ST", "pokeImpl", tint(1), tint(77), tloc(0, "arr")),
          teffApp("Data.Array.ST", "unsafeFreezeImpl", tloc(0, "arr")),
        ),
      ),
    ),
  );
  assert.equal(
    PrivateSTRegions.admit(privFor),
    true,
    "private ST region should admit ST.for + STArray length/Partial.peek/poke/pokeImpl",
  );

  // Non-private external array (level 99) called with lengthImpl / peekImpl must still be admitted via opaque fallback
  const nonPrivLen = trun(
    tbind(
      0,
      tqvar("Data.Array.ST", "new"),
      tbind(1, teffApp("Data.Array.ST", "lengthImpl", tloc(99, "extArr")), tpure(tloc(1, "n"))),
    ),
  );
  assert.equal(
    PrivateSTRegions.admit(nonPrivLen),
    true,
    "independent non-private STArray.lengthImpl should fall back safely",
  );
});

test("ST.while pure Let-peeling preserves strict evaluation order (0 iterations vs multiple iterations)", (t) => {
  const te = (syn) => new TcoExpr(null, syn);
  const tqvar = (m, n) => te(new S.Var(new C.Qualified(new Just(m), n)));
  const tapp = (fn, args) => te(new S.App(fn, args));
  const tstr = (s) => te(new S.Lit(new C.LitString(s)));
  const tdefer = (inner) => te(new S.EffectDefer(inner));
  const tloc = (n, lvl) => te(new S.Local(new Just(n), lvl));

  const ctx = () => ({
    modNameStr: "WhilePeelTest",
    metadata: { globalFunctions: Map.empty, ffiFunctions: Map.empty },
    depth: 0,
    bound: Map.empty,
    localExprTypes: Map.empty,
    directEffects: Map.empty,
    tcoIdent: Nothing.value,
    loopCtx: [],
    options: { isTail: false, inEffectBlock: true },
    mbExpectedExprType: Nothing.value,
    mbExpectedGoType: Nothing.value,
    codegenStateRef: { value: { declarations: [], globalId: 0, reboxPairs: emptySet } },
  });

  const translate = (c) => (id) => (node) => {
    const syn = node.value1;
    if (syn instanceof S.Lit && syn.value0 instanceof C.LitString) {
      const label = syn.value0.value0;
      if (label.startsWith("prep:")) {
        const tag = label.slice(5);
        return {
          stmts: new StmtLeaf(Go.rawGo(`trace = append(trace, "prep:${tag}")`)),
          expr: Go.rawGo(`int64(1)`),
          exprType: Go.TypeInt64.value,
          nextId: id + 1,
        };
      }
      if (label.startsWith("cond:")) {
        return {
          stmts: new StmtLeaf(Go.rawGo(`trace = append(trace, "cond")`)),
          expr: Go.rawGo(`nextCond()`),
          exprType: Go.TypeBool.value,
          nextId: id + 1,
        };
      }
      if (label.startsWith("body:")) {
        return {
          stmts: new StmtLeaf(Go.rawGo(`trace = append(trace, "body")`)),
          expr: Go.rawGo(`gopurs_runtime.Value{}`),
          exprType: Go.TypeValue.value,
          nextId: id + 1,
        };
      }
    }
    if (syn instanceof S.EffectPure) {
      return translate(c)(id)(syn.value0);
    }
    if (syn instanceof S.UncurriedEffectApp) {
      return translate(c)(id)(syn.value0);
    }
    if (syn instanceof S.Local) {
      return { stmts: StmtEmpty.value, expr: Go.rawGo("int64(1)"), exprType: Go.TypeInt64.value, nextId: id + 1 };
    }
    throw new Error(`Unexpected node: ${syn.constructor.name}`);
  };

  // Let-wrapped EffectDefer in both cond and body: prep runs ONCE before loop (even when 0 iterations!), no stWhile_c/stWhile_b closures!
  const condArg = te(new S.Let(new Just("cPrep"), 1, tstr("prep:c"), tdefer(te(new S.EffectPure(tstr("cond:1"))))));
  const bodyArg = te(
    new S.Let(new Just("bPrep"), 2, tstr("prep:b"), tdefer(te(new S.UncurriedEffectApp(tstr("body:1"), [])))),
  );
  const res = emitBranch(translate)(ctx())(0)(tapp(tqvar("Control.Monad.ST.Internal", "while"), [condArg, bodyArg]));
  assert.ok(res instanceof Just);
  const bodyCode = flattenStmts(res.value0.stmts).map(printGoExpr).join("\n");
  assert.doesNotMatch(
    bodyCode,
    /stWhile_c|stWhile_b|gopurs_runtime\.Func/,
    "peeled Let-EffectDefer while must not allocate loop closures",
  );

  const dir = mkdtempSync(join(tmpdir(), "gopurs-while-peel-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  mkdirSync(join(dir, "runtime"), { recursive: true });
  writeFileSync(join(dir, "go.mod"), "module whilepeel\n\ngo 1.23\n");
  writeFileSync(join(dir, "runtime", "runtime.go"), runtimeGoCode);
  writeFileSync(
    join(dir, "while_peel_test.go"),
    `package main

import (
	"reflect"
	"testing"
	gopurs_runtime "whilepeel/runtime"
)

func runCase(iters int) []string {
	var trace []string
	rem := iters
	nextCond := func() bool {
		if rem > 0 {
			rem--
			return true
		}
		return false
	}
	_ = gopurs_runtime.Value{}
	${bodyCode}
	return trace
}

func TestWhilePureLetPeelingOrder(t *testing.T) {
	// 0 iterations: both prep:c and prep:b STILL execute once strictly before loop!
	if got := runCase(0); !reflect.DeepEqual(got, []string{"prep:c", "prep:b", "cond"}) {
		t.Fatalf("0-iter trace = %v", got)
	}
	// 2 iterations: prep runs once each, loop runs cond/body cleanly!
	if got := runCase(2); !reflect.DeepEqual(got, []string{"prep:c", "prep:b", "cond", "body", "cond", "body", "cond"}) {
		t.Fatalf("2-iter trace = %v", got)
	}
}
`,
  );
  const goRes = spawnSync("go", ["test", "-race", "-count=1", "-v", "."], {
    cwd: dir,
    encoding: "utf8",
    env: { ...process.env, GOWORK: "off" },
    timeout: 120000,
  });
  assert.ifError(goRes.error);
  assert.equal(goRes.status, 0, goRes.stdout + goRes.stderr);
});

test("ResidualEffectBind lowers residual bind_/pure_/bindST/_unsafePartial/EffectWrap while never dropping ST.run", () => {
  const ne = (syn) => new NeutralExpr(syn);
  const qv = (m, n) => ne(new S.Var(new C.Qualified(new Just(m), n)));
  const loc = (n, lvl) => ne(new S.Local(new Just(n), lvl));
  const napp = (fn, ...args) => ne(new S.App(fn, args));
  const nlet = (n, lvl, rhs, body) => ne(new S.Let(new Just(n), lvl, rhs, body));
  const nabs = (n, lvl, body) => ne(new S.Abs([new Tuple(new Just(n), lvl)], body));

  // 1. Residual bind_ + pure_ + _unsafePartial + single-use void-like EffectWrap
  const residualExpr = nlet(
    "bAlias",
    1,
    napp(qv("Control.Bind", "bind"), qv("Control.Monad.ST.Internal", "bindST")),
    nlet(
      "pAlias",
      2,
      napp(qv("Control.Applicative", "pure"), qv("Control.Monad.ST.Internal", "applicativeST")),
      nlet(
        "partialThunk",
        3,
        nabs("_", 4, ne(new S.Lit(new C.LitInt(42)))),
        nlet(
          "voidWrap",
          5,
          nabs(
            "act",
            6,
            ne(
              new S.EffectDefer(
                ne(
                  new S.EffectBind(
                    new Just("_u"),
                    7,
                    loc("act", 6),
                    ne(new S.EffectPure(ne(new S.Lit(new C.LitInt(0))))),
                  ),
                ),
              ),
            ),
          ),
          napp(
            loc("voidWrap", 5),
            napp(
              loc("bAlias", 1),
              napp(loc("pAlias", 2), napp(qv("Partial.Unsafe", "_unsafePartial"), loc("partialThunk", 3))),
              nabs("x", 8, napp(loc("pAlias", 2), loc("x", 8))),
            ),
          ),
        ),
      ),
    ),
  );

  // 2. Soundness: unused `let deadRun = ST.run action in 7` must NOT be dropped!
  const nonDropRun = nlet(
    "deadRun",
    1,
    napp(
      qv("Control.Monad.ST.Internal", "run"),
      ne(new S.EffectDefer(ne(new S.EffectPure(ne(new S.Lit(new C.LitInt(1))))))),
    ),
    napp(qv("Control.Monad.ST.Internal", "pure_"), ne(new S.Lit(new C.LitInt(7)))),
  );

  const mod = {
    name: "ResidualTest",
    path: "ResidualTest.purs",
    comments: [],
    imports: emptySet,
    exports: emptySet,
    reExports: emptySet,
    dataTypes: Map.empty,
    dataDecls: [],
    classDecls: [],
    foreign: Map.empty,
    implementations: Map.empty,
    directives: Map.empty,
    bindings: [
      {
        recursive: false,
        bindings: [new Tuple("lowered", residualExpr), new Tuple("keepRun", nonDropRun)],
      },
    ],
  };

  const out = ResidualEffectBind.optimize(mod);
  const loweredOut = out.bindings[0].bindings[0].value1;
  const keepRunOut = out.bindings[0].bindings[1].value1;

  // Unwrap any unused outer dict Lets to inspect the lowered action body.
  let innerBody = loweredOut;
  while (innerBody instanceof S.Let) innerBody = innerBody.value3;
  const dump = (x) => JSON.stringify(x);
  assert.doesNotMatch(
    dump(innerBody),
    /bindST|applicativeST|_unsafePartial|bind_|pure_/,
    "residual monadic primitives and _unsafePartial must be lowered",
  );
  assert.match(dump(innerBody), /"value0":"_u"/, "voidWrap EffectBind must be inlined cleanly");
  assert.match(dump(innerBody), /"value0":"x"/, "bindST EffectBind must be lowered cleanly");
  assert.doesNotMatch(dump(loweredOut), /_unsafePartial/, "_unsafePartial thunk must be eliminated");
  assert.match(dump(keepRunOut), /"run"/, "ST.run must NEVER be dropped as a dead pure dict");
});

test("STArray resolves record-field STArray element types across peek, Partial.peek, and pop without BoxRec/UnboxRec", () => {
  const te = (syn) => new TcoExpr(null, syn);
  const tqvar = (m, n) => te(new S.Var(new C.Qualified(new Just(m), n)));
  const tloc = (n, lvl) => te(new S.Local(new Just(n), lvl));

  const nodeRecTy = new C.Record(
    new C.Row([new Tuple("id", C.Int.value), new Tuple("tag", C.String.value)], Nothing.value),
  );
  const arenaTy = new C.Record(
    new C.Row(
      [
        new Tuple("nodes", new C.ADT("Data.Array.ST.STArray", [], [C.Any.value, nodeRecTy])),
        new Tuple("flags", new C.ADT("Data.Array.ST.STArray", [], [C.Any.value, C.Boolean.value])),
      ],
      Nothing.value,
    ),
  );
  const stKey = localId(new Just("st"))(1);
  const idxKey = localId(new Just("i"))(2);
  const localExprTypes = Map.insert(ordString)(stKey)(arenaTy)(Map.empty);
  const bound = Map.insert(ordString)(stKey)({ name: "st_1", goType: Go.TypeValue.value })(
    Map.insert(ordString)(idxKey)({ name: "i_2", goType: Go.TypeInt64.value })(Map.empty),
  );
  const ctx = {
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
      ffiFunctions: Map.empty,
    }),
    codegenStateRef: Ref.new({
      declarations: [],
      globalId: 0,
      reboxPairs: emptySet,
      recordUnboxers: Map.empty,
      recordBoxers: Map.empty,
    })(),
    depth: 0,
    modNameStr: "ArenaProbe",
    recVars: [],
    moduleFunctions: Map.empty,
    liftedLocals: Map.empty,
    inlineLoops: Map.empty,
    directEffects: Map.empty,
    bound,
    localExprTypes,
    tcoIdent: Nothing.value,
    loopCtx: [],
    options: { isTail: false, inEffectBlock: true },
    mbExpectedExprType: Nothing.value,
    mbExpectedGoType: Nothing.value,
  };
  const tr = (_c) => (nextId) => (node) => {
    const syn = node.value1;
    if (syn instanceof S.Accessor && syn.value1 instanceof S.GetProp) {
      return {
        stmts: StmtEmpty.value,
        expr: Go.rawGo(`st_1.P_${syn.value1.value0}`),
        exprType: Go.TypeValue.value,
        nextId,
      };
    }
    if (syn instanceof S.Local) {
      return { stmts: StmtEmpty.value, expr: new Go.GoVar("i_2"), exprType: Go.TypeInt64.value, nextId };
    }
    return { stmts: StmtEmpty.value, expr: new Go.GoInt(0), exprType: Go.TypeInt64.value, nextId };
  };

  // 1. Record-field `st.nodes` Partial.peek -> STArrayTyped (typed record slice!)
  const nodesAcc = te(new S.Accessor(tloc("st", 1), new S.GetProp("nodes")));
  const peekNode = STArray.emitEffectST(tr)(ctx)(10)(tqvar("Data.Array.ST.Partial", "peekImpl"))([
    tloc("i", 2),
    nodesAcc,
  ]);
  assert.ok(peekNode instanceof Just, "Partial.peekImpl on record-field STArray should lower");
  const peekCode =
    flattenStmts(peekNode.value0.stmts).map(printGoExpr).join("\n") + "\n" + printGoExpr(peekNode.value0.expr);
  assert.match(peekCode, /STArrayTyped/, "record-field typed STArray Partial.peek should use STArrayTyped");

  // 2. Record-field `st.nodes` pop -> STArrayPopTypedMaybe
  const popNode = STArray.emitEffectST(tr)(ctx)(20)(tqvar("Data.Array.ST", "popImpl"))([
    tqvar("Data.Maybe", "Just"),
    tqvar("Data.Maybe", "Nothing"),
    nodesAcc,
  ]);
  assert.ok(popNode instanceof Just, "popImpl on record-field typed STArray should lower");
  const popNodeCode =
    flattenStmts(popNode.value0.stmts).map(printGoExpr).join("\n") + "\n" + printGoExpr(popNode.value0.expr);
  assert.match(popNodeCode, /STArrayPopTypedMaybe/, "record-field typed STArray pop should use STArrayPopTypedMaybe");

  // 3. Record-field `st.flags` pop -> STArrayPopBoolMaybe
  const flagsAcc = te(new S.Accessor(tloc("st", 1), new S.GetProp("flags")));
  const popFlag = STArray.emitEffectST(tr)(ctx)(30)(tqvar("Data.Array.ST", "popImpl"))([
    tqvar("Data.Maybe", "Just"),
    tqvar("Data.Maybe", "Nothing"),
    flagsAcc,
  ]);
  assert.ok(popFlag instanceof Just, "popImpl on record-field Boolean STArray should lower");
  const popFlagCode =
    flattenStmts(popFlag.value0.stmts).map(printGoExpr).join("\n") + "\n" + printGoExpr(popFlag.value0.expr);
  assert.match(popFlagCode, /STArrayPopBoolMaybe/, "record-field Boolean STArray pop should use STArrayPopBoolMaybe");
});

test("Wave 6A: ResidualEffectBind collapses identity Let, inert PrimEffect/EffectDefer bindings, and ST.while binds while preserving Effect (Effect a) deferral", () => {
  const mk = (s) => NeutralExpr(s);
  const loc = (name, lvl) => mk(new S.Local(name ? new Just(name) : Nothing.value, lvl));
  const qvar = (mod, name) => mk(new S.Var(new C.Qualified(new Just(mod), name)));
  const app = (fn, args) => mk(new S.App(fn, args));
  const runMod = (body) =>
    ResidualEffectBind.optimize({
      name: "Wave6AProbe",
      bindings: [{ recursive: false, bindings: [new Tuple("probe", body)] }],
    }).bindings[0].bindings[0].value1;

  // 1. Identity Let (Let x = rhs in x) + PrimEffect EffectRefRead inside EffectBind + ST.while
  const refVar = loc("ref", 1);
  const condBind = mk(
    new S.EffectDefer(mk(new S.EffectBind(new Just("p"), 20, loc(null, 10), mk(new S.EffectPure(loc("p", 20)))))),
  );
  const bodyRead = mk(new S.PrimEffect(new S.EffectRefRead(refVar)));
  const bodyBind = mk(
    new S.EffectDefer(mk(new S.EffectBind(new Just("x"), 21, loc(null, 11), mk(new S.EffectPure(loc("x", 21)))))),
  );
  const whileCall = app(qvar("Control.Monad.ST.Internal", "while"), [loc(null, 12), loc(null, 13)]);
  const afterWhile = mk(
    new S.EffectDefer(
      mk(new S.EffectBind(Nothing.value, 22, loc(null, 14), mk(new S.EffectPure(mk(new S.Lit(new C.LitInt(7))))))),
    ),
  );
  const expr1 = mk(
    new S.Let(
      Nothing.value,
      10,
      mk(new S.PrimEffect(new S.EffectRefRead(refVar))),
      mk(
        new S.Let(
          Nothing.value,
          11,
          bodyRead,
          mk(
            new S.Let(
              Nothing.value,
              12,
              condBind,
              mk(
                new S.Let(
                  Nothing.value,
                  13,
                  bodyBind,
                  mk(
                    new S.Let(
                      Nothing.value,
                      14,
                      whileCall,
                      mk(new S.Let(Nothing.value, 15, afterWhile, loc(null, 15))),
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
  const out1 = runMod(expr1);
  assert.ok(out1 instanceof S.EffectDefer, "expected outer EffectDefer after collapsing identity Let");
  assert.ok(out1.value0 instanceof S.EffectBind, "expected ST.while collapsed directly into EffectBind");
  const whileAct = out1.value0.value2;
  assert.ok(whileAct instanceof S.App, "expected ST.while directly as EffectBind action");
  const condArg = whileAct.value1[0];
  assert.ok(condArg instanceof S.EffectDefer, "while cond should be direct EffectDefer");
  assert.ok(condArg.value0 instanceof S.EffectBind, "while cond inner should be EffectBind");
  assert.ok(
    condArg.value0.value2 instanceof S.PrimEffect,
    "while cond read ref should be collapsed directly into EffectBind action without Let closure",
  );

  // 2. Effect (Effect Int): returning a deferred inner action via EffectPure(EffectDefer ...) must NOT unwrap the inner EffectDefer
  const innerAction = mk(new S.EffectDefer(mk(new S.PrimEffect(new S.EffectRefRead(refVar)))));
  const nestedEff = mk(new S.EffectDefer(mk(new S.EffectPure(innerAction))));
  const out2 = runMod(nestedEff);
  assert.ok(out2 instanceof S.EffectDefer, "outer EffectDefer preserved");
  assert.ok(out2.value0 instanceof S.EffectPure, "EffectPure preserved");
  assert.ok(out2.value0.value0 instanceof S.EffectDefer, "inner deferred action inside EffectPure must stay deferred");

  // 3. Non-inert operand in EffectRefWrite must NOT sink inside EffectDefer (preserves strict evaluation order)
  const impureCall = app(qvar("External", "compute"), [mk(new S.Lit(new C.LitInt(1)))]);
  const writeNonInert = mk(
    new S.Let(
      Nothing.value,
      30,
      mk(new S.PrimEffect(new S.EffectRefWrite(refVar, impureCall))),
      mk(
        new S.EffectDefer(
          mk(new S.EffectBind(Nothing.value, 31, loc(null, 30), mk(new S.EffectPure(mk(new S.Lit(new C.LitInt(0))))))),
        ),
      ),
    ),
  );
  const out3 = runMod(writeNonInert);
  assert.ok(
    out3 instanceof S.Let,
    "non-inert write operand must remain bound outside EffectDefer to preserve strict evaluation order",
  );
});

test("Wave 6F-5: ResidualEffectBind inlines single-use EffectDefer let into Branch arms under bind_ while failing closed on multi-use", () => {
  const nqvar = (m, n) => new S.Var(new C.Qualified(new Just(m), n));
  const nloc = (lvl, n = "v") => new S.Local(new Just(n), lvl);
  const nint = (k) => new S.Lit(new C.LitInt(k));
  const napp = (fn, ...args) => new S.App(fn, args);
  const neffApp = (m, n, ...args) => new S.UncurriedEffectApp(nqvar(m, n), args);

  const clauseDefer = new S.EffectDefer(neffApp("Data.Array.ST", "pushImpl", nint(1), nloc(0, "arr")));
  const actSingle = new S.Let(
    new Just("$clause1"),
    10,
    clauseDefer,
    new S.Branch([new S.Pair(nloc(1, "cond"), nloc(10, "$clause1"))], new S.EffectDefer(new S.EffectPure(nint(0)))),
  );
  const bindSingle = napp(
    nqvar("Control.Monad.ST.Internal", "bind_"),
    actSingle,
    new S.Abs([new Tuple(new Just("_u"), 11)], napp(nqvar("Control.Monad.ST.Internal", "pure_"), nint(42))),
  );

  const actMulti = new S.Let(
    new Just("$clause1"),
    20,
    clauseDefer,
    new S.Branch([new S.Pair(nloc(1, "cond"), nloc(20, "$clause1"))], nloc(20, "$clause1")),
  );
  const bindMulti = napp(
    nqvar("Control.Monad.ST.Internal", "bind_"),
    actMulti,
    new S.Abs([new Tuple(new Just("_u"), 21)], napp(nqvar("Control.Monad.ST.Internal", "pure_"), nint(42))),
  );

  const mod = ResidualEffectBind.optimize({
    name: "Wave6F5Probe",
    bindings: [
      {
        recursive: false,
        bindings: [new Tuple("singleBranch", bindSingle), new Tuple("multiBranch", bindMulti)],
      },
    ],
  });

  const hasLetNamed = (target, expr) => {
    if (!expr || typeof expr !== "object") return false;
    if (expr instanceof S.Let && expr.value0 instanceof Just && expr.value0.value0 === target) return true;
    return Object.values(expr).some((v) =>
      Array.isArray(v) ? v.some((x) => hasLetNamed(target, x)) : hasLetNamed(target, v),
    );
  };

  const singleOut = mod.bindings[0].bindings[0].value1;
  const multiOut = mod.bindings[0].bindings[1].value1;
  assert.equal(
    hasLetNamed("$clause1", singleOut),
    false,
    "single-use $clause1 EffectDefer must inline into Branch arm",
  );
  assert.equal(
    hasLetNamed("$clause1", multiOut),
    true,
    "multi-use $clause1 EffectDefer must fail closed without duplicating code",
  );
});
