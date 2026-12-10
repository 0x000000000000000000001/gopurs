import assert from "node:assert/strict";
import test from "node:test";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as Fuse from "../../../output/Gopurs.Opt.Linear.LinearOrdMapOwned.Fuse/index.js";
import { printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";

function rtCall(name, args) {
  return new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), name), args);
}

test("fuseLookupInsertExpr fuses member+insert with pure Int value into OrdMapInsertStrIntIfAbsent", () => {
  const expr = new Go.GoBlock([
    new Go.GoIfElse(
      rtCall("OrdMapMemberStr", [new Go.GoVar("k"), new Go.GoVar("m")]),
      [new Go.GoMutate("res", new Go.GoVar("m"))],
      [
        new Go.GoMutate(
          "res",
          rtCall("OrdMapInsertStr", [
            new Go.GoVar("k"),
            rtCall("Int", [rtCall("IntAdd", [new Go.GoVar("d"), new Go.GoInt(1)])]),
            new Go.GoVar("m"),
          ]),
        ),
      ],
    ),
  ]);
  const out = printGoExpr(Fuse.fuseLookupInsertExpr(false)(expr));
  assert.match(out, /gopurs_runtime\.OrdMapInsertStrIntIfAbsent\(k, gopurs_runtime\.IntAdd\(d, 1\), m\)/);
  assert.doesNotMatch(out, /OrdMapMemberStr/);
  assert.doesNotMatch(out, /OrdMapInsertStr\(/);
});

test("fuseLookupInsertExpr fuses member+insert with pure String value into OrdMapInsertStrIfAbsent", () => {
  const expr = new Go.GoBlock([
    new Go.GoIfElse(
      rtCall("OrdMapMemberStr", [new Go.GoVar("k"), new Go.GoVar("m")]),
      [new Go.GoMutate("res", new Go.GoVar("m"))],
      [
        new Go.GoMutate(
          "res",
          rtCall("OrdMapInsertStr", [new Go.GoVar("k"), rtCall("Str", [new Go.GoVar("v")]), new Go.GoVar("m")]),
        ),
      ],
    ),
  ]);
  const out = printGoExpr(Fuse.fuseLookupInsertExpr(false)(expr));
  assert.match(out, /gopurs_runtime\.OrdMapInsertStrIfAbsent\(k, gopurs_runtime\.Str\(v\), m\)/);
  assert.doesNotMatch(out, /OrdMapMemberStr/);
});

test("fuseLookupInsertExpr fuses 2-arm goto branch group shape", () => {
  const expr = new Go.GoBlock([
    Go.rawGo("{"),
    new Go.GoIfElse(
      rtCall("OrdMapMemberStr", [new Go.GoVar("k"), new Go.GoRecordFieldAccess(new Go.GoVar("acc"), "dists")]),
      [new Go.GoMutate("__t", new Go.GoVar("acc")), Go.rawGo("goto end_branch_1")],
      [],
    ),
    Go.rawGo("}"),
    Go.rawGo("{"),
    new Go.GoMutate(
      "__t",
      new Go.GoStructValue(
        "Acc",
        [],
        [
          rtCall("OrdMapInsertStr", [
            new Go.GoVar("k"),
            rtCall("Int", [new Go.GoVar("d")]),
            new Go.GoRecordFieldAccess(new Go.GoVar("acc"), "dists"),
          ]),
        ],
      ),
    ),
    Go.rawGo("}"),
    Go.rawGo("end_branch_1:"),
  ]);
  const out = printGoExpr(Fuse.fuseLookupInsertExpr(false)(expr));
  assert.match(out, /gopurs_runtime\.OrdMapInsertStrIntIfAbsent\(k, d, acc\.P_dists\)/);
  assert.doesNotMatch(out, /OrdMapMemberStr/);
  assert.match(out, /end_branch_1:/);
});

test("fuseLookupInsertExpr refuses fusion when inserted value may divide/panic or call unknown fn", () => {
  const divExpr = new Go.GoBlock([
    new Go.GoIfElse(
      rtCall("OrdMapMemberStr", [new Go.GoVar("k"), new Go.GoVar("m")]),
      [new Go.GoMutate("res", new Go.GoVar("m"))],
      [
        new Go.GoMutate(
          "res",
          rtCall("OrdMapInsertStr", [
            new Go.GoVar("k"),
            rtCall("Int", [new Go.GoBinOp("/", new Go.GoInt(10), new Go.GoVar("d"))]),
            new Go.GoVar("m"),
          ]),
        ),
      ],
    ),
  ]);
  const outDiv = printGoExpr(Fuse.fuseLookupInsertExpr(false)(divExpr));
  assert.doesNotMatch(outDiv, /OrdMapInsertStr.*IfAbsent/);
  assert.match(outDiv, /OrdMapMemberStr/);

  const callExpr = new Go.GoBlock([
    new Go.GoIfElse(
      rtCall("OrdMapMemberStr", [new Go.GoVar("k"), new Go.GoVar("m")]),
      [new Go.GoMutate("res", new Go.GoVar("m"))],
      [
        new Go.GoMutate(
          "res",
          rtCall("OrdMapInsertStr", [
            new Go.GoVar("k"),
            new Go.GoCall(new Go.GoVar("sideEffect"), []),
            new Go.GoVar("m"),
          ]),
        ),
      ],
    ),
  ]);
  const outCall = printGoExpr(Fuse.fuseLookupInsertExpr(false)(callExpr));
  assert.doesNotMatch(outCall, /OrdMapInsertStr.*IfAbsent/);
});

test("fuseLookupInsertExpr refuses fusion when present branch mutates map", () => {
  const expr = new Go.GoBlock([
    new Go.GoIfElse(
      rtCall("OrdMapMemberStr", [new Go.GoVar("k"), new Go.GoVar("m")]),
      [new Go.GoMutate("res", rtCall("OrdMapDeleteStr", [new Go.GoVar("k"), new Go.GoVar("m")]))],
      [
        new Go.GoMutate(
          "res",
          rtCall("OrdMapInsertStr", [new Go.GoVar("k"), rtCall("Int", [new Go.GoVar("d")]), new Go.GoVar("m")]),
        ),
      ],
    ),
  ]);
  const out = printGoExpr(Fuse.fuseLookupInsertExpr(false)(expr));
  assert.doesNotMatch(out, /OrdMapInsertStr.*IfAbsent/);
});
