import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';
import { empty as emptyMap, insert } from '../../../output/Data.Map/index.js';
import { Just, Nothing } from '../../../output/Data.Maybe/index.js';
import { ordString } from '../../../output/Data.Ord/index.js';
import { empty as emptySet } from '../../../output/Data.Set/index.js';
import * as Ref from '../../../output/Effect.Ref/index.js';
import { Curried, Uncurried, recognize, emitCurried, emitUncurried } from '../../../output/Gopurs.ArrayIntrinsics/index.js';
import { StmtEmpty, flattenStmts } from '../../../output/Gopurs.ExprContext/index.js';
import * as Go from '../../../output/Gopurs.GoAst/index.js';
import { LocalReference, generated } from '../../../output/Gopurs.GoSymbol/index.js';
import { boxGoExpr } from '../../../output/Gopurs.GoConversions/index.js';
import { printGoExpr } from '../../../output/Gopurs.Printer/index.js';
import { runtimeGoCode } from '../../../output/Gopurs.Runtime.Source/index.js';
import { TcoExpr } from '../../../output/PureScript.Backend.Optimizer.Codegen.Tco/index.js';
import * as C from '../../../output/PureScript.Backend.Optimizer.CoreFn/index.js';
import * as S from '../../../output/PureScript.Backend.Optimizer.Syntax/index.js';
import { withReboxFields } from '../../harness/codegen-metadata.mjs';

const metadata = withReboxFields({
    pointerAdtPaths: emptyMap, pointerAdtNodes: emptySet, pointerAdtLeaves: emptyMap,
    enumAdts: emptySet, enumCtors: emptySet, elidedCtors: emptySet, ctorTypes: emptyMap,
    classDeclsFields: emptyMap, globalTypes: emptyMap, globalFunctions: emptyMap,
});
const context = () => ({
    metadata, codegenStateRef: Ref.new({ declarations: [], globalId: 0, reboxPairs: emptySet })(),
    depth: 2, modNameStr: 'Probe', recVars: [], moduleFunctions: emptyMap, bound: emptyMap,
    tcoIdent: Nothing.value, loopCtx: [], options: { isTail: false, inEffectBlock: false },
    mbExpectedExprType: Nothing.value, mbExpectedGoType: Nothing.value,
});
const ref = (module, name) => new TcoExpr(null, new S.Var(new C.Qualified(new Just(module), name)));
const target = (module, name) => new Just({ mbMod: module === null ? Nothing.value : new Just(module), name });
const typed = (type, expr) => new TcoExpr(null, new S.Typed(type, expr));
const int = value => new TcoExpr(null, new S.Lit(new C.LitInt(value)));
const select = (convention, name, count) => recognize(convention)('Probe')(target('Data.Array', name))(count).value0;

test('map/fold admission and convention-specific filter qualification retain their existing boundaries', () => {
    for (const convention of [Curried.value, Uncurried.value]) {
        for (const [name, arity] of [['arrayMap', 2], ['foldlArray', 3]]) {
            for (const module of [null, 'Data.Array', 'Other']) {
                const admit = count => recognize(convention)('Probe')(target(module, name))(count);
                assert.deepEqual(admit(arity - 1), Nothing.value);
                assert.ok(admit(arity) instanceof Just);
                assert.ok(admit(arity + 1) instanceof Just);
            }
        }
        const name = convention === Curried.value ? 'filter' : 'filterImpl';
        const other = convention === Curried.value ? 'filterImpl' : 'filter';
        const admit = (mod, candidate, count = 2) => recognize(convention)(mod)(candidate)(count);
        assert.ok(admit('Probe', target('Data.Array', name)) instanceof Just);
        assert.ok(admit('Data.Array', target(null, name)) instanceof Just);
        for (const candidate of [Nothing.value, target(null, name), target('Other', name), target('Data.Array', other)]) {
            assert.deepEqual(admit('Probe', candidate), Nothing.value);
        }
        assert.deepEqual(admit('Data_Array', target(null, name)), Nothing.value);
        assert.deepEqual(admit('Probe', target('Data.Array', name), 1), Nothing.value);
    }
});

test('fresh integer normalization requires a resolved scalar fold, literal seed and immediate fresh filter', () => {
    const fn = ref('Data.Foldable', 'foldlArray');
    const callback = typed(new C.Func([C.Int.value, C.Int.value], C.Int.value), ref('Probe', 'fold'));
    const source = new Go.GoFreshFilterArray(Go.rawGo('freshFilter()'));
    const runtimeArray = value => new Go.GoCall(new Go.GoSelector(new Go.GoVar('gopurs_runtime'), 'Array'), [value]);
    const roundtrip = value => new Go.GoBoxIntArray(new Go.GoUnboxIntArray(runtimeArray(value)));
    const render = (callee, args, arrayExpr) => {
        const translate = _context => nextId => argument => ({
            stmts: StmtEmpty.value,
            expr: [Go.rawGo('callback'), Go.rawGo('seed'), arrayExpr][args.indexOf(argument)] ?? Go.rawGo('surplus'),
            exprType: Go.TypeValue.value, nextId,
        });
        const result = emitCurried(translate)(context())(7)(callee)(args)
            (select(Curried.value, 'foldlArray', 3));
        // Fresh-array normalization occurs before the argument is captured.
        return [...flattenStmts(result.stmts), result.expr].map(printGoExpr).join('\n');
    };
    const filterExpr = new TcoExpr(null, new S.App(ref('Data.Array', 'filter'), [ref('Probe', 'pred'), ref('Probe', 'array')]));
    const args = [callback, int(0), filterExpr];
    assert.match(render(fn, args, roundtrip(source)), /source_int_array_/);
    for (const [callee, supplied, value] of [
        [ref('Other', 'foldlArray'), args, roundtrip(source)],
        [fn, [ref('Probe', 'unknown'), ...args.slice(1)], roundtrip(source)],
        [fn, [callback, typed(C.Int.value, ref('Probe', 'seed')), args[2]], roundtrip(source)],
        [fn, [callback, int(0), ref('Probe', 'array')], roundtrip(source)],
        [fn, [...args, int(1)], roundtrip(source)],
        [fn, args, roundtrip(Go.rawGo('storedFilter'))],
        [fn, args, Go.rawGo('opaqueArray()')],
    ]) assert.doesNotMatch(render(callee, supplied, value), /source_int_array_/);
});

test('generated map/filter/fold loops preserve callbacks, left-fold order, native workers and fresh arrays', t => {
    const declarations = [];
    const kinds = [['map', 'arrayMap'], ['filter', 'filter'], ['fold', 'foldlArray']];
    for (const mode of ['curried', 'boxed', 'native', 'worker']) {
        for (const [kind, intrinsicName] of kinds) {
            const ctx = context();
            const native = mode === 'native' || mode === 'worker';
            const worker = mode === 'worker';
            const arity = kind === 'fold' ? 2 : 1;
            const resultType = kind === 'filter' ? Go.TypeBool.value : Go.TypeInt64.value;
            if (worker) ctx.moduleFunctions = insert(ordString)(kind)({
                reference: new LocalReference(`Call_Probe_${kind}`),
                arity, fArgs: Array(arity).fill(Go.TypeInt64.value), fRet: resultType,
            })(emptyMap);
            const callbackType = worker ? new Go.TypeFunc(Array(arity).fill(Go.TypeInt64.value), resultType) : Go.TypeValue.value;
            const arrayType = native ? new Go.TypeNativeArray(Go.TypeInt64.value) : Go.TypeValue.value;
            // The fold IIFE returns Value; direct workers adapt its boxed accumulator.
            const seedType = Go.TypeValue.value;
            const seed = Go.rawGo('gopurs_runtime.Int(1)');
            const args = [ref('Probe', kind), ...(kind === 'fold' ? [int(1)] : []), ref('Probe', 'values')];
            const translated = { stmts: StmtEmpty.value, nextId: 0,
                exprs: [Go.rawGo(`callback_${kind}`), ...(kind === 'fold' ? [seed] : []), Go.rawGo('values')],
                exprTypes: [callbackType, ...(kind === 'fold' ? [seedType] : []), arrayType] };
            const convention = mode === 'curried' ? Curried.value : Uncurried.value;
            const name = kind === 'filter' && mode !== 'curried' ? 'filterImpl' : intrinsicName;
            const intrinsic = select(convention, name, args.length);
            const translate = _context => nextId => argument => {
                const index = args.indexOf(argument);
                assert.ok(index >= 0, 'intrinsic translated an unexpected expression');
                return { stmts: StmtEmpty.value, expr: translated.exprs[index],
                    exprType: translated.exprTypes[index], nextId };
            };
            const result = mode === 'curried'
                ? emitCurried(translate)(ctx)(0)(ref('Data.Array', name))(args)(intrinsic)
                : emitUncurried(translate)(ctx)(0)(args)(intrinsic);
            const boxed = boxGoExpr(ctx.codegenStateRef)('Probe')(result.expr)(result.exprType);
            const body = [...flattenStmts(result.stmts), new Go.GoReturn(boxed)].map(printGoExpr).join('\n');
            declarations.push(`func ${mode}_${kind}(values ${native ? '[]int64' : 'gopurs_runtime.Value'}) gopurs_runtime.Value {\n${body}\n}`);
        }
    }
    const directory = mkdtempSync(join(tmpdir(), 'gopurs-array-intrinsics-'));
    t.after(() => rmSync(directory, { recursive: true, force: true }));
    mkdirSync(join(directory, 'gopurs_runtime'));
    writeFileSync(join(directory, 'go.mod'), 'module gopurs/output\n\ngo 1.22\n');
    writeFileSync(join(directory, 'gopurs_runtime/runtime.go'), runtimeGoCode);
    writeFileSync(join(directory, 'main.go'), `package main
import ("fmt"; "slices"; "gopurs/output/gopurs_runtime")
var trace []int64
func Call_Probe_map(v int64) int64 { trace=append(trace,v); return v*2 }
func Call_Probe_filter(v int64) bool { trace=append(trace,v); return v%2==0 }
func Call_Probe_fold(a,v int64) int64 { trace=append(trace,v); return a*10+v }
var callback_map = gopurs_runtime.Func(func(v gopurs_runtime.Value) gopurs_runtime.Value {return gopurs_runtime.Int(Call_Probe_map(v.IntVal))})
var callback_filter = gopurs_runtime.Func(func(v gopurs_runtime.Value) gopurs_runtime.Value {return gopurs_runtime.Bool(Call_Probe_filter(v.IntVal))})
var callback_fold = gopurs_runtime.Func2(func(a,v gopurs_runtime.Value) gopurs_runtime.Value {return gopurs_runtime.Int(Call_Probe_fold(a.IntVal,v.IntVal))})
func values(v gopurs_runtime.Value) []int64 { return gopurs_runtime.UnboxIntArray(v) }
${declarations.join('\n')}
func main() {
    for _,input:=range [][]int64{nil,{-1,0,2,3}} {
        boxed:=make([]gopurs_runtime.Value,len(input));for i,v:=range input{boxed[i]=gopurs_runtime.Int(v)}
        array:=gopurs_runtime.Array(boxed)
        for _,kind:=range []string{"map","filter","fold"} {
            var expected []int64;fold:=int64(1)
            for _,v:=range input{if kind=="map"{expected=append(expected,v*2)};if kind=="filter"&&v%2==0{expected=append(expected,v)};fold=fold*10+v}
            probes:=map[string][]func()gopurs_runtime.Value{
                ${kinds.map(([kind]) => `"${kind}":{func()gopurs_runtime.Value{return curried_${kind}(array)},func()gopurs_runtime.Value{return boxed_${kind}(array)},func()gopurs_runtime.Value{return native_${kind}(input)},func()gopurs_runtime.Value{return worker_${kind}(input)}}`).join(',\n')},
            }
            for mode,probe:=range probes[kind]{
                trace=nil;result:=probe();if !slices.Equal(trace,input){panic(fmt.Sprintf("%s/%d callback order: %v",kind,mode,trace))}
                if kind=="fold"{if result.IntVal!=fold{panic("left fold")};continue}
                if !slices.Equal(values(result),expected){panic(fmt.Sprintf("%s/%d values: %v",kind,mode,values(result)))}
                repeated:=probe();if len(expected)>0{if result.Type==gopurs_runtime.TypeInt32Array{gopurs_runtime.Int32Slice(result)[0]=99}else if result.Type==gopurs_runtime.TypeIntArray{gopurs_runtime.Int64Slice(result)[0]=99}else{gopurs_runtime.ValueSlice(result)[0]=gopurs_runtime.Int(99)}}
                if !slices.Equal(values(repeated),expected)||!slices.Equal(values(array),input){panic("array alias")}
            }
        }
    }
    fmt.Println("map, filter, left fold, callback order and fresh arrays: ok")
}
`);
    const result = spawnSync('go', ['run', '.'], { cwd: directory, encoding: 'utf8', timeout: 30_000,
        env: { ...process.env, GOWORK: 'off' } });
    assert.ifError(result.error);
    assert.equal(result.status, 0, result.stdout + result.stderr);
    assert.match(result.stdout, /callback order and fresh arrays: ok/);
});

test('inline foldr/foldl boxes multi-ctor sum seeds instead of coercing to one variant, while unboxing whole pointer ADTs', () => {
    const parseStateTy = new C.ADT('Probe.ParseState', ['Probe', 'ParseState'], []);
    const tnilPtr = Go.structPointer({
        baseStructName: 'Data_Probe_TNil',
        fullName: 'Probe.TNil',
        structName: 'Constructor_Probe_TNil',
        symbol: new LocalReference('Constructor_Probe_TNil'),
    })([]);
    const listTy = new C.ADT('Data.List.Types.List', ['Data', 'List', 'Types', 'List'], [C.Int.value]);
    const consPtr = Go.structPointer({
        baseStructName: 'Data_Data_List_Types_Cons',
        fullName: 'Data.List.Types.List',
        structName: 'Constructor_Data_List_Types_Cons',
        symbol: generated('Data_List_Types')('Constructor_Data_List_Types_Cons'),
    })([Go.TypeInt64.value]);
    const listPtrPaths = insert(ordString)('Data.List.Types.List')({
        ctorName: 'Cons',
        arity: 1,
        sharedPairs: [],
    })(emptyMap);
    const listCtorTypes = insert(ordString)('Data_List_Types.Nil')({ vars: ['a'], fields: [] })(emptyMap);
    const mkLambda = (p1, p2, body) => new TcoExpr(null, new S.UncurriedAbs([
        { value0: new Just(p1), value1: 1 },
        { value0: new Just(p2), value1: 2 },
    ], body));

    for (const [intrinsicName, fnArgs] of [
        ['foldrArray', [C.String.value, parseStateTy]],
        ['foldlArray', [parseStateTy, C.String.value]],
    ]) {
        const cbBody = new TcoExpr(null, new S.Lit(new C.LitInt(0)));
        const cb = typed(new C.Func(fnArgs, parseStateTy), mkLambda('p1', 'p2', cbBody));
        const seed = typed(parseStateTy, new TcoExpr(null, new S.CtorSaturated(
            new C.Qualified(new Just('Probe'), 'TNil'),
            C.SumType.value,
            'TNil',
            'TNil',
            [],
        )));
        const arr = typed(new C.Array(C.String.value), ref('Probe', 'tokens'));
        const observedBodyExpected = [];
        const translate = innerCtx => nextId => expr => {
            if (expr === seed) {
                return { stmts: StmtEmpty.value, expr: Go.rawGo('&Constructor_Probe_TNil{1, 0}'), exprType: tnilPtr, nextId };
            }
            if (expr === arr) {
                return { stmts: StmtEmpty.value, expr: Go.rawGo('tokens'), exprType: new Go.TypeNativeArray(Go.TypeString.value), nextId };
            }
            if (expr === cbBody) {
                observedBodyExpected.push(innerCtx.mbExpectedGoType);
                return { stmts: StmtEmpty.value, expr: Go.rawGo('nextState'), exprType: Go.TypeValue.value, nextId };
            }
            throw new Error('unexpected expr in multi-ctor fold test');
        };
        const res = emitUncurried(translate)(context())(10)([cb, seed, arr])(select(Uncurried.value, intrinsicName, 3));
        const rendered = [...flattenStmts(res.stmts), res.expr].map(printGoExpr).join('\n');
        assert.deepEqual(res.exprType, Go.TypeValue.value, `${intrinsicName} must keep multi-ctor sum accumulator boxed`);
        assert.deepEqual(observedBodyExpected, [Nothing.value], `${intrinsicName} must not propagate single-variant mbExpectedGoType`);
        assert.doesNotMatch(rendered, /CoerceToStruct\[Constructor_Probe_TNil\]/);
    }

    // Whole pointer ADT (List Int) stays unboxed as *Constructor_Data_List_Types_Cons[int64].
    const listCtx = {
        ...context(),
        metadata: withReboxFields({
            pointerAdtPaths: listPtrPaths, pointerAdtNodes: emptySet, pointerAdtLeaves: emptyMap,
            enumAdts: emptySet, enumCtors: emptySet, elidedCtors: emptySet, ctorTypes: listCtorTypes,
            classDeclsFields: emptyMap, globalTypes: emptyMap, globalFunctions: emptyMap,
        }),
    };
    const listBody = new TcoExpr(null, new S.Lit(new C.LitInt(0)));
    const listCb = typed(new C.Func([C.Int.value, listTy], listTy), mkLambda('elem', 'acc', listBody));
    const nilSeed = typed(listTy, ref('Data.List.Types', 'Nil'));
    const intArr = typed(new C.Array(C.Int.value), ref('Probe', 'nums'));
    const listBodyExpected = [];
    const listTranslate = innerCtx => nextId => expr => {
        if (expr === nilSeed) {
            return { stmts: StmtEmpty.value, expr: Go.rawGo('Get_Data_List_Types_Nil()'), exprType: Go.TypeValue.value, nextId };
        }
        if (expr === intArr) {
            return { stmts: StmtEmpty.value, expr: Go.rawGo('nums'), exprType: new Go.TypeNativeArray(Go.TypeInt64.value), nextId };
        }
        if (expr === listBody) {
            listBodyExpected.push(innerCtx.mbExpectedGoType);
            return { stmts: StmtEmpty.value, expr: Go.rawGo('&Constructor_Data_List_Types_Cons[int64]{1, elem, acc}'), exprType: consPtr, nextId };
        }
        throw new Error('unexpected expr in pointer-ADT foldr test');
    };
    const listRes = emitUncurried(listTranslate)(listCtx)(20)([listCb, nilSeed, intArr])(select(Uncurried.value, 'foldrArray', 3));
    assert.deepEqual(listRes.exprType, consPtr);
    assert.deepEqual(listBodyExpected, [new Just(consPtr)]);
});
