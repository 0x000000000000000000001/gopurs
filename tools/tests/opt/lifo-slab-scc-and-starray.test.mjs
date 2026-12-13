import assert from "node:assert/strict";
import test from "node:test";
import * as DataMap from "../../../output/Data.Map.Internal/index.js";
import * as DataSet from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { generated, SymbolReference } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import * as OwnedListLoops from "../../../output/Gopurs.Opt.Linear.OwnedListLoops/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as STArrayLoops from "../../../output/Gopurs.Opt.Linear.STArrayLoops/index.js";
import * as SlabLoops from "../../../output/Gopurs.Opt.Linear.SlabLoops/index.js";

const rt = (m) => new Go.GoSelector(new Go.GoVar("gopurs_runtime"), m);
const printAll = (decls) => decls.map(printGoDecl).join("\n");

const emptyMeta = {
  elidedCtors: DataSet.empty,
  ctorTypes: DataMap.empty,
  globalTypes: DataMap.empty,
  globalFunctions: DataMap.empty,
  ffiFunctions: DataMap.empty,
  classDeclsFields: DataMap.empty,
  reboxFields: DataMap.empty,
  pointerAdtPaths: DataMap.empty,
  pointerAdtNodes: DataMap.empty,
  enumAdts: DataSet.empty,
  enumCtors: DataSet.empty,
  flatSumAdts: DataMap.empty,
  sharedRecords: DataSet.empty,
};

test("OwnedListLoops generalizes LIFO stack overlay to custom 2-field self-pointer ADTs and fails closed on escape", () => {
  const pushSym = generated("M")("Constructor_M_PushK");
  const pushPtrTy = new Go.TypeStructPointer({
    fullName: "M.PushK",
    fullPath: "Constructor_M_PushK",
    structName: "Constructor_M_PushK",
    baseStructName: "Data_M_PushK",
    typeArgs: [],
  });
  const structDecl = new Go.GoStructDecl({
    name: pushSym,
    typeParams: [],
    fields: [new Tuple("Rc", Go.TypeUint32.value), new Tuple("V0", Go.TypeInt64.value), new Tuple("V1", pushPtrTy)],
  });

  const makeLoopFn = (fnName, escapeAtEnd) =>
    new Go.GoFunctionDecl({
      name: generated("M")(fnName),
      params: [new Tuple("n", Go.TypeInt64.value)],
      result: escapeAtEnd ? pushPtrTy : Go.TypeInt64.value,
      body: new Go.GoBlock([
        new Go.GoMutate("var i_loop int64", new Go.GoVar("n")),
        new Go.GoMutate("var acc_loop int64", new Go.GoInt(0)),
        new Go.GoMutate("var stk_loop *Constructor_M_PushK", Go.rawGo("(*Constructor_M_PushK)(nil)")),
        new Go.GoFor("loop", [
          Go.rawGo("var i int64 = i_loop"),
          Go.rawGo("_ = i"),
          Go.rawGo("var acc int64 = acc_loop"),
          Go.rawGo("_ = acc"),
          Go.rawGo("var stk *Constructor_M_PushK = stk_loop"),
          Go.rawGo("_ = stk"),
          new Go.GoIfElse(
            new Go.GoBinOp(">", new Go.GoVar("i"), new Go.GoInt(0)),
            [
              new Go.GoMutate("i_loop", new Go.GoBinOp("-", new Go.GoVar("i"), new Go.GoInt(1))),
              new Go.GoMutate("acc_loop", new Go.GoVar("acc")),
              new Go.GoMutate(
                "stk_loop",
                new Go.GoConstructor("1", pushSym, [], [new Go.GoVar("i"), new Go.GoVar("stk")]),
              ),
              new Go.GoContinue("loop"),
            ],
            [
              new Go.GoIfElse(
                Go.rawGo("(stk == nil)"),
                [new Go.GoReturn(escapeAtEnd ? new Go.GoVar("stk") : new Go.GoVar("acc"))],
                [
                  new Go.GoMutate("i_loop", new Go.GoInt(0)),
                  new Go.GoMutate(
                    "acc_loop",
                    new Go.GoBinOp(
                      "+",
                      new Go.GoVar("acc"),
                      new Go.GoConstructorAccess(new Go.GoVar("stk"), pushSym, [], 0, true),
                    ),
                  ),
                  new Go.GoMutate("stk_loop", new Go.GoConstructorAccess(new Go.GoVar("stk"), pushSym, [], 1, true)),
                  new Go.GoContinue("loop"),
                ],
              ),
            ],
          ),
        ]),
      ]),
    });

  const outPos = printAll(OwnedListLoops.optimizeDecls(emptyMeta)([structDecl, makeLoopFn("Call_M_run", false)]));
  assert.match(
    outPos,
    /var __ov_buf_stk \[\d+\]int64/,
    "custom 2-field self-pointer ADT must lower to stack-buffered LIFO overlay",
  );
  assert.doesNotMatch(
    outPos,
    /&Constructor_M_PushK\{/,
    "overlay must eliminate PushK heap node construction inside loop",
  );

  const outNeg = printAll(OwnedListLoops.optimizeDecls(emptyMeta)([structDecl, makeLoopFn("Call_M_escape", true)]));
  assert.doesNotMatch(outNeg, /__ov_buf_stk/, "escaping custom self-pointer stack must fail closed");
});

test("SlabLoops merges directly-called allocating helpers and sub-SCCs into one shared rslab and hoists self-slab callers without resetting", () => {
  const nodeSym = generated("M")("Constructor_M_Node");
  const nodePtrTy = new Go.TypeStructPointer({
    fullName: "M.Node",
    fullPath: "Constructor_M_Node",
    structName: "Constructor_M_Node",
    baseStructName: "Data_M_Node",
    typeArgs: [],
  });
  const helperSym = generated("M")("Call_M_mkNode");
  const subRecSym = generated("M")("Call_M_appendNode");
  const topRecSym = generated("M")("Call_M_rebuild");
  const loopCallerSym = generated("M")("Call_M_driver");

  // Non-recursive allocating helper
  const helperDecl = new Go.GoFunctionDecl({
    name: helperSym,
    params: [new Tuple("k", Go.TypeInt64.value), new Tuple("t", nodePtrTy)],
    result: nodePtrTy,
    body: new Go.GoBlock([
      new Go.GoReturn(new Go.GoConstructor("1", nodeSym, [], [new Go.GoVar("k"), new Go.GoVar("t")])),
    ]),
  });

  // Directly-called recursive sub-SCC calling helper
  const subRecDecl = new Go.GoFunctionDecl({
    name: subRecSym,
    params: [new Tuple("n", Go.TypeInt64.value), new Tuple("t", nodePtrTy)],
    result: nodePtrTy,
    body: new Go.GoBlock([
      new Go.GoIfElse(
        new Go.GoBinOp("<=", new Go.GoVar("n"), new Go.GoInt(0)),
        [
          new Go.GoReturn(
            new Go.GoCall(new Go.GoRef(new SymbolReference(helperSym)), [new Go.GoVar("n"), new Go.GoVar("t")]),
          ),
        ],
        [],
      ),
      new Go.GoReturn(
        new Go.GoCall(new Go.GoRef(new SymbolReference(subRecSym)), [
          new Go.GoBinOp("-", new Go.GoVar("n"), new Go.GoInt(1)),
          new Go.GoCall(new Go.GoRef(new SymbolReference(helperSym)), [new Go.GoVar("n"), new Go.GoVar("t")]),
        ]),
      ),
    ]),
  });

  // Top recursive SCC allocating 0 nodes directly, delegating to subRecSym
  const topRecDecl = new Go.GoFunctionDecl({
    name: topRecSym,
    params: [new Tuple("d", Go.TypeInt64.value), new Tuple("t", nodePtrTy)],
    result: nodePtrTy,
    body: new Go.GoBlock([
      new Go.GoIfElse(
        new Go.GoBinOp("<=", new Go.GoVar("d"), new Go.GoInt(0)),
        [new Go.GoReturn(new Go.GoVar("t"))],
        [],
      ),
      new Go.GoReturn(
        new Go.GoCall(new Go.GoRef(new SymbolReference(subRecSym)), [
          new Go.GoVar("d"),
          new Go.GoCall(new Go.GoRef(new SymbolReference(topRecSym)), [
            new Go.GoBinOp("-", new Go.GoVar("d"), new Go.GoInt(1)),
            new Go.GoVar("t"),
          ]),
        ]),
      ),
    ]),
  });

  // Loop caller threading live *Node across iterations
  const loopCallerDecl = new Go.GoFunctionDecl({
    name: loopCallerSym,
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: nodePtrTy,
    body: new Go.GoBlock([
      new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
      new Go.GoMutate("var t_loop *Constructor_M_Node", Go.rawGo("(*Constructor_M_Node)(nil)")),
      new Go.GoFor("drv", [
        Go.rawGo("var i int64 = i_loop"),
        Go.rawGo("var t *Constructor_M_Node = t_loop"),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
          [new Go.GoReturn(new Go.GoVar("t"))],
          [],
        ),
        new Go.GoMutate(
          "t_loop",
          new Go.GoCall(new Go.GoRef(new SymbolReference(topRecSym)), [new Go.GoVar("i"), new Go.GoVar("t")]),
        ),
        new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
        new Go.GoContinue("drv"),
      ]),
    ]),
  });

  const out = printAll(SlabLoops.optimizeDecls("M")([helperDecl, subRecDecl, topRecDecl, loopCallerDecl]));
  assert.match(
    out,
    /func Call_M_mkNode___gopurs_rslab\(/,
    "non-recursive allocating helper must join caller rslab group",
  );
  assert.match(out, /func Call_M_appendNode___gopurs_rslab\(/, "called sub-SCC must join caller rslab group");
  assert.match(out, /func Call_M_rebuild___gopurs_rslab\(/, "outer recursive SCC must receive shared rslab");
  assert.match(out, /__rslab_h_0 := struct\{/, "loop caller must hoist rslab across iterations");
  assert.match(out, /Call_M_rebuild___gopurs_rslab\(i, t, &__rslab_h_0\)/, "loop caller must pass hoisted rslab");
  assert.doesNotMatch(
    out,
    /__rslab_h_0\.I0 = 0/,
    "self-slab param function must NEVER reset hoisted rslab per iteration",
  );
});

test("STArrayLoops recognizes IntNegate as resize-free while still failing closed on resizing ops", () => {
  const makeFn = (name, extraStmt) =>
    new Go.GoFunctionDecl({
      name: generated("M")(name),
      params: [new Tuple("arr", Go.TypeValue.value), new Tuple("n", Go.TypeInt64.value)],
      result: Go.TypeInt64.value,
      body: new Go.GoBlock([
        new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
        new Go.GoMutate("var acc_loop int64", new Go.GoInt(0)),
        new Go.GoFor("loop", [
          Go.rawGo("var i int64 = i_loop"),
          Go.rawGo("var acc int64 = acc_loop"),
          new Go.GoIfElse(
            new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
            [new Go.GoReturn(new Go.GoVar("acc"))],
            [],
          ),
          new Go.GoAssign("__idx", new Go.GoVar("i")),
          new Go.GoAssign("__arr", new Go.GoVar("arr")),
          Go.rawGo("var __val int64"),
          new Go.GoIfElse(
            Go.rawGo("__sl := gopurs_runtime.STArrayInts(__arr); uint64(__idx) < uint64(len(__sl))"),
            [new Go.GoMutate("__val", Go.rawGo("__sl[__idx]"))],
            [new Go.GoMutate("__val", new Go.GoInt(0))],
          ),
          extraStmt,
          new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
          new Go.GoContinue("loop"),
        ]),
      ]),
    });

  const posOut = printAll(
    STArrayLoops.optimizeDecls("M")([
      makeFn(
        "Call_M_negSum",
        new Go.GoMutate(
          "acc_loop",
          new Go.GoCall(rt("IntAdd"), [new Go.GoVar("acc"), new Go.GoCall(rt("IntNegate"), [new Go.GoVar("__val")])]),
        ),
      ),
    ]),
  );
  assert.match(
    posOut,
    /__st_sl_loop_0 := gopurs_runtime\.STArrayInts\(arr\)/,
    "IntNegate must be treated as resize-free so STArrayInts hoists",
  );

  const negOut = printAll(
    STArrayLoops.optimizeDecls("M")([
      makeFn(
        "Call_M_pushSum",
        new Go.GoMutate("acc_loop", new Go.GoCall(rt("STArrayPushInt"), [new Go.GoVar("arr"), new Go.GoVar("__val")])),
      ),
    ]),
  );
  assert.doesNotMatch(negOut, /__st_sl_loop_0/, "STArrayPushInt must fail closed and prevent hoisting");
});
