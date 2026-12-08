package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_genericEqSum gopurs_runtime.Value
var once_Main_genericEqSum sync.Once

func Get_Main_genericEqSum() gopurs_runtime.Value {
	once_Main_genericEqSum.Do(func() {
		cache_Main_genericEqSum = gopurs_runtime.Apply(Get_Data_Eq_Generic_genericEqSum(), Get_Main___cached_dict_0())
	})
	return cache_Main_genericEqSum
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_logShow() gopurs_runtime.Value {
	return Get_Effect_Console_logShow__2082991662()
}

var cache_Main_Y gopurs_runtime.Value
var once_Main_Y sync.Once

func Get_Main_Y() gopurs_runtime.Value {
	once_Main_Y.Do(func() {
		cache_Main_Y = gopurs_runtime.Value{Type: 9, IntVal: 1714575428, UnsafePtr: unsafe.Pointer((*Constructor_Main_Z[gopurs_runtime.Value])(nil))}
	})
	return cache_Main_Y
}

//go:noinline
func Get_Main_Z() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1714575428, UnsafePtr: unsafe.Pointer((&Constructor_Main_Z[gopurs_runtime.Value]{1, value0, gopurs_runtime.CoerceToStruct[Constructor_Main_Z[gopurs_runtime.Value]](value1)}))}
		})
	})
}

func Get_Main_Z__643203383() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1714575428, UnsafePtr: unsafe.Pointer(Rebox_Main_857262859_4105062992(Call_Main_Z__643203383(__eta_norm_1_0_box.IntVal, Rebox_Main_4105062992_857262859(gopurs_runtime.CoerceToStruct[Constructor_Main_Z[gopurs_runtime.Value]](__eta_norm_0_unused_1_box)))))}
	})
}

func Get_Main_X() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

func Get_Main_X__3655787559() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_X__3655787559(__eta_norm_0_0_box.IntVal)
	})
}

var cache_Main_genericZ gopurs_runtime.Value
var once_Main_genericZ sync.Once

func Get_Main_genericZ() gopurs_runtime.Value {
	once_Main_genericZ.Do(func() {
		cache_Main_genericZ = gopurs_runtime.Value{Type: 9, IntVal: 1921946594, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main_genericZ()).V0, x_0)
		}), gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main_genericZ()).V1, x_0)
		})}))}
	})
	return cache_Main_genericZ
}

var cache_Main_genericEq gopurs_runtime.Value
var once_Main_genericEq sync.Once

func Get_Main_genericEq() gopurs_runtime.Value {
	once_Main_genericEq.Do(func() {
		cache_Main_genericEq = gopurs_runtime.Apply2(Get_Data_Eq_Generic_genericEq(), gopurs_runtime.Value{Type: 9, IntVal: 1921946594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main_genericZ()))}, gopurs_runtime.Value{Type: 9, IntVal: 106035173, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Generic_GenericEq[gopurs_runtime.Value]](Get_Data_Eq_Generic_genericEqNoConstructors()))})
	})
	return cache_Main_genericEq
}

var cache_Main_genericY gopurs_runtime.Value
var once_Main_genericY sync.Once

func Get_Main_genericY() gopurs_runtime.Value {
	once_Main_genericY.Do(func() {
		cache_Main_genericY = gopurs_runtime.Value{Type: 9, IntVal: 1921946594, UnsafePtr: unsafe.Pointer(Rebox_Main_2045408645_2818661616((&Constructor_Data_Generic_Rep_Generic[*Constructor_Main_Z[gopurs_runtime.Value], gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if x_0.Type == 9 && x_0.IntVal == 1714575428 && x_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.Value{Type: 9, IntVal: 3478632216, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inl[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1454898258)), UnsafePtr: nil}}))}
					goto end_branch_0
				}
			}
			{
				if x_0.Type == 9 && x_0.IntVal == 1714575428 && x_0.UnsafePtr != nil {
					__t0 = gopurs_runtime.Value{Type: 9, IntVal: 492034566, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 1171963320, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Product[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_Z[gopurs_runtime.Value])(x_0.UnsafePtr).V0, gopurs_runtime.Value{Type: 9, IntVal: 1714575428, UnsafePtr: unsafe.Pointer((*Constructor_Main_Z[gopurs_runtime.Value])(x_0.UnsafePtr).V1)}}))}}))}
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		}), gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t1 gopurs_runtime.Value
			{
				if x_0.Type == 9 && x_0.IntVal == 3478632216 {
					__t1 = gopurs_runtime.Value{Type: 9, IntVal: 1714575428, UnsafePtr: unsafe.Pointer((*Constructor_Main_Z[gopurs_runtime.Value])(nil))}
					goto end_branch_1
				}
			}
			{
				if x_0.Type == 9 && x_0.IntVal == 492034566 {
					__t1 = gopurs_runtime.Value{Type: 9, IntVal: 1714575428, UnsafePtr: unsafe.Pointer((&Constructor_Main_Z[gopurs_runtime.Value]{1, (*Constructor_Data_Generic_Rep_Product[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0, gopurs_runtime.CoerceToStruct[Constructor_Main_Z[gopurs_runtime.Value]]((*Constructor_Data_Generic_Rep_Product[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Generic_Rep_Inr[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1)}))}
					goto end_branch_1
				}
			}
			{
				__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_1:
			return __t1
		})})))}
	})
	return cache_Main_genericY
}

var cache_Main_genericEq1 gopurs_runtime.Value
var once_Main_genericEq1 sync.Once

func Get_Main_genericEq1() gopurs_runtime.Value {
	once_Main_genericEq1.Do(func() {
		cache_Main_genericEq1 = gopurs_runtime.Apply(Get_Data_Eq_Generic_genericEq(), Get_Main_genericY())
	})
	return cache_Main_genericEq1
}

var cache_Main_genericX gopurs_runtime.Value
var once_Main_genericX sync.Once

func Get_Main_genericX() gopurs_runtime.Value {
	once_Main_genericX.Do(func() {
		cache_Main_genericX = gopurs_runtime.Value{Type: 9, IntVal: 1921946594, UnsafePtr: unsafe.Pointer((&Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_0
		}), gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_0
		})}))}
	})
	return cache_Main_genericX
}

var cache_Main_genericEq2 gopurs_runtime.Value
var once_Main_genericEq2 sync.Once

func Get_Main_genericEq2() gopurs_runtime.Value {
	once_Main_genericEq2.Do(func() {
		cache_Main_genericEq2 = gopurs_runtime.Apply(Get_Data_Eq_Generic_genericEq(), Get_Main_genericX())
	})
	return cache_Main_genericEq2
}

func Call_Main_eqZ___eq(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) bool {
	return Call_Data_Eq_Generic_genericEq(gopurs_runtime.CoerceToStruct[Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main_genericZ()), gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Generic_GenericEq[gopurs_runtime.Value]](Get_Data_Eq_Generic_genericEqNoConstructors()), x_0, y_1)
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

func Get_Main_eqY() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_eqY)
}

var cache_Main_eq gopurs_runtime.Value
var once_Main_eq sync.Once

func Get_Main_eq() gopurs_runtime.Value {
	once_Main_eq.Do(func() {
		cache_Main_eq = func() gopurs_runtime.Value {
			__pfn_0_0 := Get_Main___cached_dict_1()
			return gopurs_runtime.Func2(func(xs_1 gopurs_runtime.Value, ys_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(Call_Data_Eq_Generic_genericEq(gopurs_runtime.CoerceToStruct[Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main_genericY()), gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Generic_GenericEq[gopurs_runtime.Value]](Call_Data_Eq_Generic_genericEqSum(Get_Main___cached_dict_0(), Call_Data_Eq_Generic_genericEqConstructor(Call_Data_Eq_Generic_genericEqProduct(__pfn_0_0, Get_Main___cached_dict_2())))), xs_1, ys_2))
			})
		}()
	})
	return cache_Main_eq
}

var cache_Main_eq1 gopurs_runtime.Value
var once_Main_eq1 sync.Once

func Get_Main_eq1() gopurs_runtime.Value {
	once_Main_eq1.Do(func() {
		cache_Main_eq1 = func() gopurs_runtime.Value {
			__pfn_0_0 := Get_Main___cached_dict_3()
			return gopurs_runtime.Func2(func(xs_1 gopurs_runtime.Value, ys_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(Call_Data_Eq_Generic_genericEq(gopurs_runtime.CoerceToStruct[Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main_genericY()), gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Generic_GenericEq[gopurs_runtime.Value]](Call_Data_Eq_Generic_genericEqSum(Get_Main___cached_dict_0(), Call_Data_Eq_Generic_genericEqConstructor(Call_Data_Eq_Generic_genericEqProduct(__pfn_0_0, Get_Main___cached_dict_4())))), xs_1, ys_2))
			})
		}()
	})
	return cache_Main_eq1
}

func Get_Main_eqX() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_eqX)
}

var cache_Main_eq2 gopurs_runtime.Value
var once_Main_eq2 sync.Once

func Get_Main_eq2() gopurs_runtime.Value {
	once_Main_eq2.Do(func() {
		cache_Main_eq2 = func() gopurs_runtime.Value {
			__pfn_0_0 := Get_Main_genericX()
			__pfn_0_1 := Get_Main___cached_dict_5()
			return gopurs_runtime.Func2(func(xs_1 gopurs_runtime.Value, ys_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(Call_Data_Eq_Generic_genericEq(gopurs_runtime.CoerceToStruct[Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]](__pfn_0_0), gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Generic_GenericEq[gopurs_runtime.Value]](__pfn_0_1), xs_1, ys_2))
			})
		}()
	})
	return cache_Main_eq2
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		var __t1 string
		{
			if Call_Data_Eq_Generic_genericEq(gopurs_runtime.CoerceToStruct[Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main_genericX()), gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Generic_GenericEq[gopurs_runtime.Value]](Get_Main___cached_dict_5()), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int(int64(1))) {
				__t1 = "true"
				goto end_branch_1
			}
		}
		{
			__t1 = "false"
		}
	end_branch_1:
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(__t1))
		_dollar___unused_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_2
		var __t4 string
		{
			if Call_Data_Eq_Generic_genericEq(gopurs_runtime.CoerceToStruct[Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main_genericX()), gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Generic_GenericEq[gopurs_runtime.Value]](Get_Main___cached_dict_5()), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(1))) {
				__t4 = "true"
				goto end_branch_4
			}
		}
		{
			__t4 = "false"
		}
	end_branch_4:
		_dollar___unused_2_3 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(__t4), gopurs_runtime.Value{})
		_ = _dollar___unused_2_3
		var __t7 string
		{
			if (func(gx_10 gopurs_runtime.Value, gy_11 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t6 gopurs_runtime.Value
				{
					if (gx_10.Type == 9 && gx_10.IntVal == 1714575428 && gx_10.UnsafePtr == nil) && (gy_11.Type == 9 && gy_11.IntVal == 1714575428 && gy_11.UnsafePtr == nil) {
						__t6 = gopurs_runtime.Bool(true)
						goto end_branch_6
					}
				}
				{
					if (gx_10.Type == 9 && gx_10.IntVal == 1714575428 && gx_10.UnsafePtr != nil) && (gy_11.Type == 9 && gy_11.IntVal == 1714575428 && gy_11.UnsafePtr != nil) {
						__t6 = gopurs_runtime.Bool((((*Constructor_Main_Z[gopurs_runtime.Value])(gx_10.UnsafePtr).V0.IntVal) == ((*Constructor_Main_Z[gopurs_runtime.Value])(gy_11.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_6()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1714575428, UnsafePtr: unsafe.Pointer((*Constructor_Main_Z[gopurs_runtime.Value])(gx_10.UnsafePtr).V1)}, gopurs_runtime.Value{Type: 9, IntVal: 1714575428, UnsafePtr: unsafe.Pointer((*Constructor_Main_Z[gopurs_runtime.Value])(gy_11.UnsafePtr).V1)}).IntVal) != (0)))
						goto end_branch_6
					}
				}
				{
					__t6 = gopurs_runtime.Bool(false)
				}
			end_branch_6:
				return __t6
			}(gopurs_runtime.Value{Type: 9, IntVal: 1714575428, UnsafePtr: unsafe.Pointer((&Constructor_Main_Z[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(1)), (*Constructor_Main_Z[gopurs_runtime.Value])(nil)}))}, gopurs_runtime.Value{Type: 9, IntVal: 1714575428, UnsafePtr: unsafe.Pointer((&Constructor_Main_Z[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(1)), (*Constructor_Main_Z[gopurs_runtime.Value])(nil)}))}).IntVal) != (0) {
				__t7 = "true"
				goto end_branch_7
			}
		}
		{
			__t7 = "false"
		}
	end_branch_7:
		_dollar___unused_3_5 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(__t7), gopurs_runtime.Value{})
		_ = _dollar___unused_3_5
		var __t10 string
		{
			if (func(gx_10 gopurs_runtime.Value, gy_11 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t9 gopurs_runtime.Value
				{
					if (gx_10.Type == 9 && gx_10.IntVal == 1714575428 && gx_10.UnsafePtr == nil) && (gy_11.Type == 9 && gy_11.IntVal == 1714575428 && gy_11.UnsafePtr == nil) {
						__t9 = gopurs_runtime.Bool(true)
						goto end_branch_9
					}
				}
				{
					if (gx_10.Type == 9 && gx_10.IntVal == 1714575428 && gx_10.UnsafePtr != nil) && (gy_11.Type == 9 && gy_11.IntVal == 1714575428 && gy_11.UnsafePtr != nil) {
						__t9 = gopurs_runtime.Bool((((*Constructor_Main_Z[gopurs_runtime.Value])(gx_10.UnsafePtr).V0.IntVal) == ((*Constructor_Main_Z[gopurs_runtime.Value])(gy_11.UnsafePtr).V0.IntVal)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_6()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1714575428, UnsafePtr: unsafe.Pointer((*Constructor_Main_Z[gopurs_runtime.Value])(gx_10.UnsafePtr).V1)}, gopurs_runtime.Value{Type: 9, IntVal: 1714575428, UnsafePtr: unsafe.Pointer((*Constructor_Main_Z[gopurs_runtime.Value])(gy_11.UnsafePtr).V1)}).IntVal) != (0)))
						goto end_branch_9
					}
				}
				{
					__t9 = gopurs_runtime.Bool(false)
				}
			end_branch_9:
				return __t9
			}(gopurs_runtime.Value{Type: 9, IntVal: 1714575428, UnsafePtr: unsafe.Pointer((&Constructor_Main_Z[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(1)), (*Constructor_Main_Z[gopurs_runtime.Value])(nil)}))}, gopurs_runtime.Value{Type: 9, IntVal: 1714575428, UnsafePtr: unsafe.Pointer((*Constructor_Main_Z[gopurs_runtime.Value])(nil))}).IntVal) != (0) {
				__t10 = "true"
				goto end_branch_10
			}
		}
		{
			__t10 = "false"
		}
	end_branch_10:
		_dollar___unused_4_8 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(__t10), gopurs_runtime.Value{})
		_ = _dollar___unused_4_8
		var __t13 string
		{
			if (func(gx_11 gopurs_runtime.Value, gy_12 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t12 gopurs_runtime.Value
				{
					if (gx_11.Type == 9 && gx_11.IntVal == 1714575428 && gx_11.UnsafePtr == nil) && (gy_12.Type == 9 && gy_12.IntVal == 1714575428 && gy_12.UnsafePtr == nil) {
						__t12 = gopurs_runtime.Bool(true)
						goto end_branch_12
					}
				}
				{
					if (gx_11.Type == 9 && gx_11.IntVal == 1714575428 && gx_11.UnsafePtr != nil) && (gy_12.Type == 9 && gy_12.IntVal == 1714575428 && gy_12.UnsafePtr != nil) {
						__t12 = gopurs_runtime.Bool(((gopurs_runtime.Apply2((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Bool(Call_Data_Eq_Generic_genericEq(gopurs_runtime.CoerceToStruct[Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main_genericZ()), gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Generic_GenericEq[gopurs_runtime.Value]](Get_Data_Eq_Generic_genericEqNoConstructors()), x_0, y_1))
						})}).V0, (*Constructor_Main_Z[gopurs_runtime.Value])(gx_11.UnsafePtr).V0, (*Constructor_Main_Z[gopurs_runtime.Value])(gy_12.UnsafePtr).V0).IntVal) != (0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_7()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1714575428, UnsafePtr: unsafe.Pointer((*Constructor_Main_Z[gopurs_runtime.Value])(gx_11.UnsafePtr).V1)}, gopurs_runtime.Value{Type: 9, IntVal: 1714575428, UnsafePtr: unsafe.Pointer((*Constructor_Main_Z[gopurs_runtime.Value])(gy_12.UnsafePtr).V1)}).IntVal) != (0)))
						goto end_branch_12
					}
				}
				{
					__t12 = gopurs_runtime.Bool(false)
				}
			end_branch_12:
				return __t12
			}(gopurs_runtime.Value{Type: 9, IntVal: 1714575428, UnsafePtr: unsafe.Pointer((*Constructor_Main_Z[gopurs_runtime.Value])(nil))}, gopurs_runtime.Value{Type: 9, IntVal: 1714575428, UnsafePtr: unsafe.Pointer((*Constructor_Main_Z[gopurs_runtime.Value])(nil))}).IntVal) != (0) {
				__t13 = "true"
				goto end_branch_13
			}
		}
		{
			__t13 = "false"
		}
	end_branch_13:
		_dollar___unused_5_11 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(__t13), gopurs_runtime.Value{})
		_ = _dollar___unused_5_11
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Eq_Generic_genericEqConstructor(gopurs_runtime.Value{Type: 9, IntVal: 106035173, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Generic_GenericEq[gopurs_runtime.Value]](Get_Data_Eq_Generic_genericEqNoArguments()))})
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Eq_Generic_genericEqArgument(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Eq_Generic_genericEqArgument(Call_Main_eqY(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = Call_Data_Eq_Generic_genericEqArgument(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqZ()))})
	})
	return cache_Main___cached_dict_3
}

var cache_Main___cached_dict_4 gopurs_runtime.Value
var once_Main___cached_dict_4 sync.Once

func Get_Main___cached_dict_4() gopurs_runtime.Value {
	once_Main___cached_dict_4.Do(func() {
		cache_Main___cached_dict_4 = Call_Data_Eq_Generic_genericEqArgument(Call_Main_eqY(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqZ()))}))
	})
	return cache_Main___cached_dict_4
}

var cache_Main___cached_dict_5 gopurs_runtime.Value
var once_Main___cached_dict_5 sync.Once

func Get_Main___cached_dict_5() gopurs_runtime.Value {
	once_Main___cached_dict_5.Do(func() {
		cache_Main___cached_dict_5 = Call_Data_Eq_Generic_genericEqConstructor(Call_Data_Eq_Generic_genericEqArgument(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))
	})
	return cache_Main___cached_dict_5
}

var cache_Main___cached_dict_6 gopurs_runtime.Value
var once_Main___cached_dict_6 sync.Once

func Get_Main___cached_dict_6() gopurs_runtime.Value {
	once_Main___cached_dict_6.Do(func() {
		cache_Main___cached_dict_6 = Call_Main_eqY(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_6
}

var cache_Main___cached_dict_7 gopurs_runtime.Value
var once_Main___cached_dict_7 sync.Once

func Get_Main___cached_dict_7() gopurs_runtime.Value {
	once_Main___cached_dict_7.Do(func() {
		cache_Main___cached_dict_7 = Call_Main_eqY(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqZ()))})
	})
	return cache_Main___cached_dict_7
}

type Constructor_Main_Y[T_a any] struct {
	Rc uint32
}

type Constructor_Main_Z[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 *Constructor_Main_Z[T_a]
}

type Constructor_Main_X[T_a any] struct {
	Rc uint32
	V0 T_a
}

func Call_Main_Z__643203383(__eta_norm_1_0 int64, __eta_norm_0_unused_1 *Constructor_Main_Z[int64]) *Constructor_Main_Z[int64] {
	return (&Constructor_Main_Z[int64]{1, __eta_norm_1_0, (*Constructor_Main_Z[int64])(nil)})
}

func Call_Main_X__3655787559(__eta_norm_0_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Int(__eta_norm_0_0)
}

func Call_Main_eqY(dictEq_0 gopurs_runtime.Value) gopurs_runtime.Value {
	__pfn_0_0 := Call_Data_Eq_Generic_genericEqArgument(dictEq_0)
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3989972411_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Main_Z[gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(xs_2 gopurs_runtime.Value, ys_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Data_Eq_Generic_genericEq(gopurs_runtime.CoerceToStruct[Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main_genericY()), gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Generic_GenericEq[gopurs_runtime.Value]](Call_Data_Eq_Generic_genericEqSum(Get_Main___cached_dict_0(), Call_Data_Eq_Generic_genericEqConstructor(Call_Data_Eq_Generic_genericEqProduct(__pfn_0_0, Call_Data_Eq_Generic_genericEqArgument(Call_Main_eqY(dictEq_0)))))), xs_2, ys_3))
	})})))}
}

func Call_Main_eqX(dictEq_0 gopurs_runtime.Value) gopurs_runtime.Value {
	__pfn_0_0 := Get_Main_genericX()
	__pfn_0_1 := Call_Data_Eq_Generic_genericEqConstructor(Call_Data_Eq_Generic_genericEqArgument(dictEq_0))
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(xs_2 gopurs_runtime.Value, ys_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Data_Eq_Generic_genericEq(gopurs_runtime.CoerceToStruct[Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value]](__pfn_0_0), gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Generic_GenericEq[gopurs_runtime.Value]](__pfn_0_1), xs_2, ys_3))
	})}))}
}

func Rebox_Main_1498596945_4167548092(in *Constructor_Data_Eq_Generic_GenericEq[gopurs_runtime.Value]) *Constructor_Data_Eq_Generic_GenericEq[uint32] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Generic_GenericEq[uint32])(unsafe.Pointer(in))
}

func Rebox_Main_2045408645_2818661616(in *Constructor_Data_Generic_Rep_Generic[*Constructor_Main_Z[gopurs_runtime.Value], gopurs_runtime.Value]) *Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Generic_Rep_Generic[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3989972411_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Main_Z[gopurs_runtime.Value]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_4105062992_857262859(in *Constructor_Main_Z[gopurs_runtime.Value]) *Constructor_Main_Z[int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Z[int64]{}
	out.V0 = in.V0.IntVal
	out.V1 = Rebox_Main_4105062992_857262859(in.V1)
	return out
}

func Rebox_Main_857262859_4105062992(in *Constructor_Main_Z[int64]) *Constructor_Main_Z[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Z[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	out.V1 = Rebox_Main_857262859_4105062992(in.V1)
	return out
}
