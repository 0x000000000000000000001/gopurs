package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_X() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1409933510, UnsafePtr: unsafe.Pointer((&Constructor_Main_X{1, value0.IntVal}))}
	})
}

func Get_Main_Y() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1682951303, UnsafePtr: unsafe.Pointer((&Constructor_Main_Y{1, value0.StrVal()}))}
	})
}

func Get_Main_Z() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Z)
}

func Call_Main_eqX___eq(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) bool {
	{
		if _dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 1409933510 {
			return (_dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 1409933510) && (((*Constructor_Main_X)(_dollar_x_0.UnsafePtr).V0) == ((*Constructor_Main_X)(_dollar_y_1.UnsafePtr).V0))
		}
	}
	{
		return (_dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 1682951303) && ((_dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 1682951303) && (((*Constructor_Main_Y)(_dollar_x_0.UnsafePtr).V0) == ((*Constructor_Main_Y)(_dollar_y_1.UnsafePtr).V0)))
	}
}

var cache_Main_eqX gopurs_runtime.Value
var once_Main_eqX sync.Once

func Get_Main_eqX() gopurs_runtime.Value {
	once_Main_eqX.Do(func() {
		cache_Main_eqX = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqX___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqX
}

var cache_Main_ordX gopurs_runtime.Value
var once_Main_ordX sync.Once

func Get_Main_ordX() gopurs_runtime.Value {
	once_Main_ordX.Do(func() {
		cache_Main_ordX = gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer((&Constructor_Data_Ord_Ord[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqX()))}
		}), gopurs_runtime.Func2(func(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t7 gopurs_runtime.Value
			{
				if _dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 1409933510 {
					var __t3 gopurs_runtime.Value
					{
						if _dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 1409933510 {
							__local_var_2_0 := func(ordCmp_x_1 int64, ordCmp_y_1 int64) uint32 {
								if (ordCmp_x_1) < (ordCmp_y_1) {
									return uint32(1527465420)
								}
								if (ordCmp_x_1) == (ordCmp_y_1) {
									return uint32(902936544)
								}
								return uint32(380165415)
							}((*Constructor_Main_X)(_dollar_x_0.UnsafePtr).V0, (*Constructor_Main_X)(_dollar_y_1.UnsafePtr).V0)
							_ = __local_var_2_0
							var __t2 gopurs_runtime.Value
							{
								if __local_var_2_0 == 902936544 {
									__t2 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}
									goto end_branch_2
								}
							}
							{
								__t2 = gopurs_runtime.Value{Type: 9, IntVal: int64(__local_var_2_0), UnsafePtr: nil}
							}
						end_branch_2:
							__t3 = __t2
							goto end_branch_3
						}
					}
					{
						__t3 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}
					}
				end_branch_3:
					__t7 = __t3
					goto end_branch_7
				}
			}
			{
				if _dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 1409933510 {
					__t7 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}
					goto end_branch_7
				}
			}
			{
				if (_dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 1682951303) && (_dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 1682951303) {
					__local_var_2_4 := func(ordCmp_x_5 string, ordCmp_y_5 string) uint32 {
						if (ordCmp_x_5) < (ordCmp_y_5) {
							return uint32(1527465420)
						}
						if (ordCmp_x_5) == (ordCmp_y_5) {
							return uint32(902936544)
						}
						return uint32(380165415)
					}((*Constructor_Main_Y)(_dollar_x_0.UnsafePtr).V0, (*Constructor_Main_Y)(_dollar_y_1.UnsafePtr).V0)
					_ = __local_var_2_4
					var __t6 gopurs_runtime.Value
					{
						if __local_var_2_4 == 902936544 {
							__t6 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}
							goto end_branch_6
						}
					}
					{
						__t6 = gopurs_runtime.Value{Type: 9, IntVal: int64(__local_var_2_4), UnsafePtr: nil}
					}
				end_branch_6:
					__t7 = __t6
					goto end_branch_7
				}
			}
			{
				__t7 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_7:
			return __t7
		})}))}
	})
	return cache_Main_ordX
}

func Call_Main_eqZ___eq(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) bool {
	return (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.StrWithCodeUnits("right", 5)
	})}))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqX()))}), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.StrWithCodeUnits("left", 4)
	})}))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqX()))})), "eq"), _dollar_x_0, _dollar_y_1).IntVal) != (0)
}

var cache_Main_eqZ gopurs_runtime.Value
var once_Main_eqZ sync.Once

func Get_Main_eqZ() gopurs_runtime.Value {
	once_Main_eqZ.Do(func() {
		cache_Main_eqZ = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqZ___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqZ
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		z_0_0 := gopurs_runtime.RecordDict2("left", "right", gopurs_runtime.Value{Type: 9, IntVal: 1409933510, UnsafePtr: unsafe.Pointer((&Constructor_Main_X{1, int64(0)}))}, gopurs_runtime.Value{Type: 9, IntVal: 1682951303, UnsafePtr: unsafe.Pointer((&Constructor_Main_Y{1, "Foo"}))})
		__local_var_1_1 := gopurs_runtime.Apply(Get_Test_Assert_assert(), gopurs_runtime.Bool(true))
		_unused8_2_2 := gopurs_runtime.Apply(__local_var_1_1, gopurs_runtime.Value{})
		_ = _unused8_2_2
		_unused15_3_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused15_3_3
		_unused22_4_4 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused22_4_4
		_unused29_5_5 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused29_5_5
		_unused36_6_6 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused36_6_6
		_unused43_7_7 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused43_7_7
		_unused50_8_8 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused50_8_8
		_unused57_9_9 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_9 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("right", 5)
		})}))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqX()))}), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_9 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("left", 4)
		})}))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqX()))})), "eq"), z_0_0, z_0_0).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _unused57_9_9
		__ffi_effect_arg_11 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_11)
	})
}

type Constructor_Main_X struct {
	Rc uint32
	V0 int64
}

type Constructor_Main_Y struct {
	Rc uint32
	V0 string
}

func Call_Main_Z(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}
