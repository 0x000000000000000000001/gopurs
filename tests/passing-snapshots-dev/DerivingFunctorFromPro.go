package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_Test1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Main_Test2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, value0}))}
	})
}

var cache_Main_functorTest gopurs_runtime.Value
var once_Main_functorTest sync.Once

func Get_Main_functorTest() gopurs_runtime.Value {
	once_Main_functorTest.Do(func() {
		cache_Main_functorTest = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(f_0 gopurs_runtime.Value) gopurs_runtime.Value {
			lcmap4_1_0 := Call_Data_Profunctor_lcmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Get_Data_Profunctor_profunctorFn()), Call_Data_Profunctor_lcmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Get_Data_Profunctor_profunctorFn()), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_0)))
			_ = lcmap4_1_0
			return gopurs_runtime.Func(func(m_2 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if m_2.Type == 9 && m_2.IntVal == 3720114489 {
						__t1 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.Apply(lcmap4_1_0, (*Constructor_Main_Test1[gopurs_runtime.Value])(m_2.UnsafePtr).V0)}))}
						goto end_branch_1
					}
				}
				{
					if m_2.Type == 9 && m_2.IntVal == 2375191994 {
						__t1 = gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, gopurs_runtime.RecordUpdate1((*Constructor_Main_Test2[gopurs_runtime.Value])(m_2.UnsafePtr).V0, "f", gopurs_runtime.Apply(Call_Data_Profunctor_lcmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Get_Data_Profunctor_profunctorFn()), Call_Data_Profunctor_lcmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Get_Data_Profunctor_profunctorFn()), gopurs_runtime.Func(func(v1_3 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordUpdate1(v1_3, "a", gopurs_runtime.Apply(f_0, gopurs_runtime.RecordGet(v1_3, "a")))
						}))), gopurs_runtime.RecordGet((*Constructor_Main_Test2[gopurs_runtime.Value])(m_2.UnsafePtr).V0, "f")))}))}
						goto end_branch_1
					}
				}
				{
					__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_1:
				return __t1
			})
		})}))}
	})
	return cache_Main_functorTest
}

var cache_Main_adapt gopurs_runtime.Value
var once_Main_adapt sync.Once

func Get_Main_adapt() gopurs_runtime.Value {
	once_Main_adapt.Do(func() {
		cache_Main_adapt = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_functorTest()).V0, gopurs_runtime.Func(func(n_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(gopurs_runtime.IntAdd(n_0.IntVal, int64(1))))
		}))
	})
	return cache_Main_adapt
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.Int(int64(7)))
		__local_var_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		n_1_1 := gopurs_runtime.Apply2(Get_Effect_Ref_read(), __local_var_1_2, gopurs_runtime.Value{})
		v_2_4 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(consume_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(consume_2, gopurs_runtime.IntArray([]int64{n_1_1.IntVal, gopurs_runtime.IntAdd(n_1_1.IntVal, int64(1))}))
		})}))})
		_dollar___unused_2_3 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - nested function arguments", 31), gopurs_runtime.Bool((v_2_4.Type == 9 && v_2_4.IntVal == 3720114489) && ((gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value])(v_2_4.UnsafePtr).V0, gopurs_runtime.Func(func(xs_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t5 gopurs_runtime.Value
			{
				if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.StrWithCodeUnits("value", 5)
				}))), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))), "eq"), xs_3, gopurs_runtime.Array2(gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(8))), gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(9))))).IntVal) != (0) {
					__t5 = gopurs_runtime.Int(int64(42))
					goto end_branch_5
				}
			}
			{
				__t5 = gopurs_runtime.Int(int64(0))
			}
		end_branch_5:
			return __t5
		})).IntVal) == (int64(42)))), gopurs_runtime.Value{})
		_ = _dollar___unused_2_3
		v_3_7 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("f", gopurs_runtime.Func(func(consume_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(consume_3, gopurs_runtime.RecordDict1("a", n_1_1))
		}))}))})
		_dollar___unused_3_6 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - nested record function arguments", 38), gopurs_runtime.Bool((v_3_7.Type == 9 && v_3_7.IntVal == 2375191994) && ((gopurs_runtime.Apply(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord1 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData1)(_rec.UnsafePtr)
				if (_d.RecordKeys1) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "f")
		}((*Constructor_Main_Test2[gopurs_runtime.Value])(v_3_7.UnsafePtr).V0), gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(x_4, "a"), "value").IntVal, int64(2)))
		})).IntVal) == (int64(16)))), gopurs_runtime.Value{})
		_ = _dollar___unused_3_6
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_Test1[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Test2[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys1 = gopurs_runtime.InternRecordKeys1("f")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys1 {
	return cache___gopurs_record_keys_Main_0
}
