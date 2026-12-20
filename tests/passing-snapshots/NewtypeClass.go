package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_Newtype_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1443761658, UnsafePtr: unsafe.Pointer(Call_Main_Newtype_dollar_Dict(func() struct {
			P_Coercible0 gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_Coercible0 gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "Coercible0" {
					clone.P_Coercible0 = recordProjection_data.V0
					return clone
				}
			}
			clone.P_Coercible0 = gopurs_runtime.RecordGet(orig, "Coercible0")
			return clone
		}()))}
	})
}

//go:noinline
func Get_Main_Pair() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 893478516, UnsafePtr: unsafe.Pointer((&Constructor_Main_Pair[gopurs_runtime.Value]{1, value0, value1}))}
		})
	})
}

func Get_Main_Multiplicative() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Multiplicative)
}

func Get_Main_semiringMultiplicative() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_semiringMultiplicative)
}

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer(Rebox_Main_129692277_4179793454((&Constructor_Data_Semigroup_Semigroup[int64]{1, gopurs_runtime.Func2(func(_arg0_0 gopurs_runtime.Value, _arg2_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntMul(_arg0_0.IntVal, _arg2_1.IntVal))
		})})))}
	})
	return cache_Main__dollar_dict_0
}

var cache_Main_newtypeMultiplicative gopurs_runtime.Value
var once_Main_newtypeMultiplicative sync.Once

func Get_Main_newtypeMultiplicative() gopurs_runtime.Value {
	once_Main_newtypeMultiplicative.Do(func() {
		cache_Main_newtypeMultiplicative = gopurs_runtime.Value{Type: 9, IntVal: 1443761658, UnsafePtr: unsafe.Pointer((&Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{}
		})}))}
	})
	return cache_Main_newtypeMultiplicative
}

func Get_Main_wrap() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_wrap(gopurs_runtime.CoerceToStruct[Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_0_box))
	})
}

func Get_Main_wrap__3177369884() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_wrap__3177369884(__eta0_0_box.IntVal))
	})
}

func Get_Main_wrap__3387407744() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_wrap__3387407744(__eta_norm_0_0_box.IntVal))
	})
}

func Get_Main_unwrap() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_0_box))
	})
}

func Get_Main_unwrap__3177369884() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_unwrap__3177369884(__eta0_0_box.IntVal))
	})
}

func Get_Main_foldPair() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dict_0_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value, _arg0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_foldPair(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](dict_0_0_box), f_1_box, gopurs_runtime.CoerceToStruct[Constructor_Main_Pair[gopurs_runtime.Value]](_arg0_2_box))
	})
}

//go:noinline
func Get_Main_foldPair__957953083() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(f_0_box gopurs_runtime.Value, _arg0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_foldPair__957953083(func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(f_0_box), Rebox_Main_791404512_1557125915(gopurs_runtime.CoerceToStruct[Constructor_Main_Pair[gopurs_runtime.Value]](_arg0_1_box))))
	})
}

//go:noinline
func Get_Main_foldPair__3395032962() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(f_unused_0_box gopurs_runtime.Value, _arg0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_foldPair__3395032962(func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(f_unused_0_box), Rebox_Main_791404512_1557125915(gopurs_runtime.CoerceToStruct[Constructor_Main_Pair[gopurs_runtime.Value]](_arg0_1_box))))
	})
}

//go:noinline
func Get_Main_foldPair__1092619699() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(f_unused_0_box gopurs_runtime.Value, _arg0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_foldPair__1092619699(func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(f_unused_0_box), Rebox_Main_791404512_1557125915(gopurs_runtime.CoerceToStruct[Constructor_Main_Pair[gopurs_runtime.Value]](_arg0_1_box))))
	})
}

func Get_Main_ala() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(dict_0_0_box gopurs_runtime.Value, dict_1_1_box gopurs_runtime.Value, _unused0_2_box gopurs_runtime.Value, f_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_ala(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dict_0_0_box), gopurs_runtime.CoerceToStruct[Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](dict_1_1_box), _unused0_2_box, f_3_box)
	})
}

//go:noinline
func Get_Main_ala__1268670757() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_unused0_unused_0_box gopurs_runtime.Value, f_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_ala__1268670757(func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(_unused0_unused_0_box), f_unused_1_box, Rebox_Main_791404512_1557125915(gopurs_runtime.CoerceToStruct[Constructor_Main_Pair[gopurs_runtime.Value]](__eta_norm_0_2_box))))
	})
}

//go:noinline
func Get_Main_ala__3213542244() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_unused0_unused_0_box gopurs_runtime.Value, f_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_ala__3213542244(func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(_unused0_unused_0_box), f_unused_1_box, Rebox_Main_791404512_1557125915(gopurs_runtime.CoerceToStruct[Constructor_Main_Pair[gopurs_runtime.Value]](__eta_norm_0_2_box))))
	})
}

func Get_Main_test() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dict_0_0_box gopurs_runtime.Value, _arg0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_test(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](dict_0_0_box), gopurs_runtime.CoerceToStruct[Constructor_Main_Pair[gopurs_runtime.Value]](_arg0_1_box))
	})
}

func Get_Main_test__3063969894() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_test__3063969894(Rebox_Main_791404512_1557125915(gopurs_runtime.CoerceToStruct[Constructor_Main_Pair[gopurs_runtime.Value]](__eta_norm_0_0_box))))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := Data_Show_ShowIntImpl(int64(6))
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

type Constructor_Main_Pair[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 T_a
}

type Constructor_Main_Newtype[T_t any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004e006500770074007900700065
func init() {
	gopurs_runtime.RegisterValueDict(1443761658, "Constructor_Main_Newtype", "Coercible0")
}

func Call_Main_Newtype_dollar_Dict(x_0 struct {
	P_Coercible0 gopurs_runtime.Value
}) *Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_Coercible0)
	}())
}

func Call_Main_Multiplicative(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_semiringMultiplicative(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer((&Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_arg0_1 gopurs_runtime.Value, _arg2_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "mul"), _arg0_1, _arg2_2)
	})}))}
}

func Call_Main_wrap(dict_0_0 *Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return Get_Unsafe_Coerce_unsafeCoerce()
}

func Call_Main_wrap__3177369884(__eta0_0 int64) int64 {
	return __eta0_0
}

func Call_Main_wrap__3387407744(__eta_norm_0_0 int64) int64 {
	return __eta_norm_0_0
}

func Call_Main_unwrap(dict_0_0 *Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return Get_Unsafe_Coerce_unsafeCoerce()
}

func Call_Main_unwrap__3177369884(__eta0_0 int64) int64 {
	return __eta0_0
}

func Call_Main_foldPair(dict_0_0 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value], f_1 gopurs_runtime.Value, _arg0_2 *Constructor_Main_Pair[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dict_0_0.V0, gopurs_runtime.Apply(f_1, (_arg0_2).V0), gopurs_runtime.Apply(f_1, (_arg0_2).V1))
}

func Call_Main_foldPair__957953083(f_0 func(int64) int64, _arg0_1 *Constructor_Main_Pair[int64]) int64 {
	return gopurs_runtime.IntMul(f_0((_arg0_1).V0), f_0((_arg0_1).V1))
}

func Call_Main_foldPair__3395032962(f_unused_0 func(int64) int64, _arg0_1 *Constructor_Main_Pair[int64]) int64 {
	return gopurs_runtime.IntMul((_arg0_1).V0, (_arg0_1).V1)
}

func Call_Main_foldPair__1092619699(f_unused_0 func(int64) int64, _arg0_1 *Constructor_Main_Pair[int64]) int64 {
	return gopurs_runtime.IntMul((_arg0_1).V0, (_arg0_1).V1)
}

func Call_Main_ala(dict_0_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], dict_1_1 *Constructor_Main_Newtype[gopurs_runtime.Value, gopurs_runtime.Value], _unused0_2 gopurs_runtime.Value, f_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dict_0_0.V0, Get_Unsafe_Coerce_unsafeCoerce(), gopurs_runtime.Apply(f_3, Get_Unsafe_Coerce_unsafeCoerce()))
}

func Call_Main_ala__1268670757(_unused0_unused_0 func(int64) int64, f_unused_1 gopurs_runtime.Value, __eta_norm_0_2 *Constructor_Main_Pair[int64]) int64 {
	return gopurs_runtime.IntMul((__eta_norm_0_2).V0, (__eta_norm_0_2).V1)
}

func Call_Main_ala__3213542244(_unused0_unused_0 func(int64) int64, f_unused_1 gopurs_runtime.Value, __eta_norm_0_2 *Constructor_Main_Pair[int64]) int64 {
	return gopurs_runtime.IntMul((__eta_norm_0_2).V0, (__eta_norm_0_2).V1)
}

func Call_Main_test(dict_0_0 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value], _arg0_1 *Constructor_Main_Pair[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dict_0_0.V0, (_arg0_1).V0, (_arg0_1).V1)
}

func Call_Main_test__3063969894(__eta_norm_0_0 *Constructor_Main_Pair[int64]) int64 {
	return gopurs_runtime.IntMul((__eta_norm_0_0).V0, (__eta_norm_0_0).V1)
}

func Rebox_Main_129692277_4179793454(in *Constructor_Data_Semigroup_Semigroup[int64]) *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_791404512_1557125915(in *Constructor_Main_Pair[gopurs_runtime.Value]) *Constructor_Main_Pair[int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Pair[int64]{}
	out.V0 = in.V0.IntVal
	out.V1 = in.V1.IntVal
	return out
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("Coercible0")
