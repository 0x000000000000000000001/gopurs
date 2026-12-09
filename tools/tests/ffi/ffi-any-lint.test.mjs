import assert from 'node:assert/strict';
import test from 'node:test';
import { Just } from '../../../output/Data.Maybe/index.js';
import { Tuple } from '../../../output/Data.Tuple/index.js';
import { ffiAnyWarnings, ffiAnyWarningsWithTypes } from '../../../output/Gopurs.FfiBridge/index.js';
import { prepareFfi } from '../../../output/Gopurs.FfiSupport/index.js';
import * as C from '../../../output/PureScript.Backend.Optimizer.CoreFn/index.js';

const source = { moduleName: 'Test.FfiAny', path: '/project/Test.FfiAny.go' };
const ident = name => name;
const tv = name => new C.TypeVar(name);
const fn = (args, ret) => new C.Func(args, ret);
const forall = (vars, body) => new C.ForAll(vars, body);
const adt = (name, args = []) => new C.ADT(name, name.split('.'), args);

const parse = code => prepareFfi(source)('Test_FfiAny_')(code)().decls;

test('flags any/interface{} and []any/[]interface{} for polymorphic TAST TypeVar positions', () => {
    const decls = parse(`
package ffi
func OrdIntImpl(lt interface{}, eq interface{}, gt interface{}, x int64, y int64) interface{} { return eq }
func MapAny(f func(any) any, xs []any) []any { return xs }
func PeekST(i int64) func() any { return func() any { return nil } }
`);
    const foreigns = [
        new Tuple(ident('ordIntImpl'), new Just(
            forall(['a'], fn([tv('a'), tv('a'), tv('a'), C.Int.value, C.Int.value], tv('a')))
        )),
        new Tuple(ident('mapAny'), new Just(
            forall(['a', 'b'], fn([fn([tv('a')], tv('b')), new C.Array(tv('a'))], new C.Array(tv('b'))))
        )),
        new Tuple(ident('peekST'), new Just(
            forall(['h', 'a'], fn([C.Int.value], adt('Control.Monad.ST.Internal.ST', [tv('h'), tv('a')])))
        )),
    ];

    const warnings = ffiAnyWarnings('Test_FfiAny')(decls)(foreigns);
    assert.equal(warnings.length, 3, warnings.join('\n'));
    assert.match(warnings[0], /ordIntImpl.*argument 1 \((?:any|interface\{\}) for a\).*result \((?:any|interface\{\}) for a\)/);
    assert.match(warnings[1], /mapAny.*argument 1 callback argument 1 \(any for a\).*argument 1 callback result \(any for b\).*argument 2 \(\[\]any for Array a\).*result \(\[\]any for Array b\)/);
    assert.match(warnings[2], /peekST.*result \(any for a\)/);
});

test('stays silent for Go generics [T any], gopurs_runtime.Value, and Foreign.Foreign', () => {
    const decls = parse(`
package ffi
import "gopurs/output/gopurs_runtime"

func OrdIntGeneric[T any](lt T, eq T, gt T, x int64, y int64) T { return eq }
func MapValues(f func(gopurs_runtime.Value) gopurs_runtime.Value, xs []gopurs_runtime.Value) []gopurs_runtime.Value { return xs }
func ReadForeign(x any) any { return x }
func ReadForeignArray(xs []any) []interface{} { return nil }
func UnsafeToForeign(x gopurs_runtime.Value) any { return x }
`);
    const foreignType = adt('Foreign.Foreign');
    const foreigns = [
        new Tuple(ident('ordIntGeneric'), new Just(
            forall(['a'], fn([tv('a'), tv('a'), tv('a'), C.Int.value, C.Int.value], tv('a')))
        )),
        new Tuple(ident('mapValues'), new Just(
            forall(['a', 'b'], fn([fn([tv('a')], tv('b')), new C.Array(tv('a'))], new C.Array(tv('b'))))
        )),
        new Tuple(ident('readForeign'), new Just(fn([foreignType], foreignType))),
        new Tuple(ident('readForeignArray'), new Just(fn([new C.Array(foreignType)], new C.Array(foreignType)))),
        new Tuple(ident('unsafeToForeign'), new Just(forall(['a'], fn([tv('a')], foreignType)))),
    ];

    const warnings = ffiAnyWarningsWithTypes('Test_FfiAny')([])(decls)(foreigns);
    assert.deepEqual(warnings, []);
});

test('resolves newtype wrappers when checking ffiAnyWarningsWithTypes', () => {
    const decls = parse(`
package ffi
func Unwrap(x any) any { return x }
`);
    const dataDecls = [{
        name: 'Test.FfiAny.Box',
        vars: ['a'],
        constructors: [{ name: 'Box', fields: [tv('a')] }],
    }];
    const foreigns = [
        new Tuple(ident('unwrap'), new Just(
            forall(['a'], fn([adt('Test.FfiAny.Box', [tv('a')])], tv('a')))
        )),
    ];
    const warnings = ffiAnyWarningsWithTypes('Test_FfiAny')(dataDecls)(decls)(foreigns);
    assert.equal(warnings.length, 1);
    assert.match(warnings[0], /argument 1 \(any for a\).*result \(any for a\)/);
});
