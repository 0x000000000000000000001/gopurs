package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_2346983297 = struct {
	P_foo string
}

type GRec_Main_4064043045 = struct {
	P_foo int64
}

var cache_Main_fooIsSymbol gopurs_runtime.Value
var once_Main_fooIsSymbol sync.Once

func Get_Main_fooIsSymbol() gopurs_runtime.Value {
	once_Main_fooIsSymbol.Do(func() {
		cache_Main_fooIsSymbol = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("foo", 3)
		})}))}
	})
	return cache_Main_fooIsSymbol
}

func Get_Main_set() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(dictIsSymbol_0_box gopurs_runtime.Value, _dollar___unused_1_box gopurs_runtime.Value, _dollar___unused_2_box gopurs_runtime.Value, l_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_set(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](dictIsSymbol_0_box), _dollar___unused_1_box, _dollar___unused_2_box, uint32(l_3_box.IntVal))
	})
}

var cache_Main_setFoo gopurs_runtime.Value
var once_Main_setFoo sync.Once

func Get_Main_setFoo() gopurs_runtime.Value {
	once_Main_setFoo.Do(func() {
		cache_Main_setFoo = gopurs_runtime.Apply(Get_Main_unsafeSet(), gopurs_runtime.StrWithCodeUnits("foo", 3))
	})
	return cache_Main_setFoo
}

func Get_Main_setFoo__1386493764() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			orig := Call_Main_setFoo__1386493764(__eta_norm_1_0_box.StrVal(), func() struct {
				P_foo int64
			} {
				orig := __eta_norm_0_1_box
				_ = orig
				clone := struct {
					P_foo int64
				}{}
				if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
					recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
					if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "foo" {
						clone.P_foo = recordProjection_data.V0.IntVal
						return clone
					}
				}
				clone.P_foo = gopurs_runtime.RecordGet(orig, "foo").IntVal
				return clone
			}())
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_foo))
		}()
	})
}

func Get_Main_get() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dictIsSymbol_0_box gopurs_runtime.Value, _dollar___unused_1_box gopurs_runtime.Value, l_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_get(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](dictIsSymbol_0_box), _dollar___unused_1_box, uint32(l_2_box.IntVal))
	})
}

var cache_Main_getFoo gopurs_runtime.Value
var once_Main_getFoo sync.Once

func Get_Main_getFoo() gopurs_runtime.Value {
	once_Main_getFoo.Do(func() {
		cache_Main_getFoo = gopurs_runtime.Apply(Get_Main_unsafeGet(), gopurs_runtime.StrWithCodeUnits("foo", 3))
	})
	return cache_Main_getFoo
}

func Get_Main_getFoo__1715234564() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_getFoo__1715234564(func() struct {
			P_foo string
		} {
			orig := __eta_norm_0_0_box
			_ = orig
			clone := struct {
				P_foo string
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "foo" {
					clone.P_foo = recordProjection_data.V0.StrVal()
					return clone
				}
			}
			clone.P_foo = gopurs_runtime.RecordGet(orig, "foo").StrVal()
			return clone
		}()))
	})
}

func Get_Main_lens() gopurs_runtime.Value {
	return gopurs_runtime.Func7(func(dictIsSymbol_0_box gopurs_runtime.Value, _dollar___unused_1_box gopurs_runtime.Value, _dollar___unused_2_box gopurs_runtime.Value, dictFunctor_3_box gopurs_runtime.Value, l_4_box gopurs_runtime.Value, f_5_box gopurs_runtime.Value, r_6_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_lens(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](dictIsSymbol_0_box), _dollar___unused_1_box, _dollar___unused_2_box, gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_3_box), uint32(l_4_box.IntVal), f_5_box, r_6_box)
	})
}

var cache_Main_lens1 gopurs_runtime.Value
var once_Main_lens1 sync.Once

func Get_Main_lens1() gopurs_runtime.Value {
	once_Main_lens1.Do(func() {
		cache_Main_lens1 = gopurs_runtime.Apply3(Get_Main_lens(), gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main_fooIsSymbol()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main_lens1
}

func Get_Main_lens1__35269959() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta_norm_2_unused_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_lens1__35269959(uint32(__eta_norm_2_unused_0_box.IntVal), __eta_norm_1_unused_1_box, func() struct {
			P_foo int64
		} {
			orig := __eta_norm_0_2_box
			_ = orig
			clone := struct {
				P_foo int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "foo" {
					clone.P_foo = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_foo = gopurs_runtime.RecordGet(orig, "foo").IntVal
			return clone
		}())
	})
}

func Get_Main_fooLens() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictFunctor_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_fooLens(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0_box))
	})
}

func Get_Main_fooLens__1149046356() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_fooLens__1149046356(__eta_norm_1_unused_0_box, func() struct {
			P_foo int64
		} {
			orig := __eta_norm_0_1_box
			_ = orig
			clone := struct {
				P_foo int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "foo" {
					clone.P_foo = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_foo = gopurs_runtime.RecordGet(orig, "foo").IntVal
			return clone
		}())
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_0_0 := gopurs_runtime.Apply(Call_Main_lens(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main_fooIsSymbol()), gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Effect_functorEffect()), uint32(513803634), gopurs_runtime.Apply(Get_Effect_Console_logShow(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(int64(1)))), gopurs_runtime.Value{})
		_ = _dollar___unused_0_0
		__callback_fn_1 := Get_Main_unsafeGet()
		__callback_arg_2 := "foo"
		__callback_fn_3 := Get_Main_unsafeSet()
		__callback_arg_4 := "foo"
		__callback_arg_5 := "Done"
		__callback_arg_6 := GRec_Main_4064043045{int64(1)}
		__callback_arg_7 := func(__native_callback func(string, string, GRec_Main_4064043045) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_4, __callback_arg_5, __callback_arg_6)
			}
			return gopurs_runtime.Apply3(__callback_fn_3, gopurs_runtime.Str(__callback_arg_4), gopurs_runtime.Str(__callback_arg_5), func() gopurs_runtime.Value {
				orig := __callback_arg_6
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_foo))
			}())
		}(gopurs_runtime.FunctionData[func(string, string, GRec_Main_4064043045) gopurs_runtime.Value](__callback_fn_3))
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply2(__callback_fn_1, gopurs_runtime.Str(__callback_arg_2), __callback_arg_7)), gopurs_runtime.Value{})
	})
}

func Call_Main_set(dictIsSymbol_0 *Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value], _dollar___unused_1 gopurs_runtime.Value, _dollar___unused_2 gopurs_runtime.Value, l_3 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Main_unsafeSet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(dictIsSymbol_0.V0, gopurs_runtime.Value{Type: 9, IntVal: int64(l_3), UnsafePtr: nil})))
}

func Call_Main_setFoo__1386493764(__eta_norm_1_0 string, __eta_norm_0_1 GRec_Main_4064043045) GRec_Main_2346983297 {
	__callback_fn_0 := Get_Main_unsafeSet()
	_ = __callback_fn_0
	__callback_arg_1 := "foo"
	_ = __callback_arg_1
	__callback_arg_2 := __eta_norm_1_0
	_ = __callback_arg_2
	__callback_arg_3 := __eta_norm_0_1
	_ = __callback_arg_3
	return func() struct {
		P_foo string
	} {
		orig := func(__native_callback func(string, string, struct {
			P_foo int64
		}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_1, __callback_arg_2, __callback_arg_3)
			}
			return gopurs_runtime.Apply3(__callback_fn_0, gopurs_runtime.Str(__callback_arg_1), gopurs_runtime.Str(__callback_arg_2), func() gopurs_runtime.Value {
				orig := __callback_arg_3
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_foo))
			}())
		}(gopurs_runtime.FunctionData[func(string, string, struct {
			P_foo int64
		}) gopurs_runtime.Value](__callback_fn_0))
		_ = orig
		clone := struct {
			P_foo string
		}{}
		if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
			recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
			if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "foo" {
				clone.P_foo = recordProjection_data.V0.StrVal()
				return clone
			}
		}
		clone.P_foo = gopurs_runtime.RecordGet(orig, "foo").StrVal()
		return clone
	}()
}

func Call_Main_get(dictIsSymbol_0 *Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value], _dollar___unused_1 gopurs_runtime.Value, l_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Main_unsafeGet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(dictIsSymbol_0.V0, gopurs_runtime.Value{Type: 9, IntVal: int64(l_2), UnsafePtr: nil})))
}

func Call_Main_getFoo__1715234564(__eta_norm_0_0 GRec_Main_2346983297) string {
	__callback_fn_0 := Get_Main_unsafeGet()
	__callback_arg_1 := "foo"
	__callback_arg_2 := __eta_norm_0_0
	return func(__native_callback func(string, GRec_Main_2346983297) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1, __callback_arg_2)
		}
		return gopurs_runtime.Apply2(__callback_fn_0, gopurs_runtime.Str(__callback_arg_1), func() gopurs_runtime.Value {
			orig := __callback_arg_2
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_foo))
		}())
	}(gopurs_runtime.FunctionData[func(string, GRec_Main_2346983297) gopurs_runtime.Value](__callback_fn_0)).StrVal()
}

func Call_Main_lens(dictIsSymbol_0 *Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value], _dollar___unused_1 gopurs_runtime.Value, _dollar___unused_2 gopurs_runtime.Value, dictFunctor_3 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], l_4 uint32, f_5 gopurs_runtime.Value, r_6 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dictFunctor_3.V0, gopurs_runtime.Func(func(a_7 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply3(Get_Main_unsafeSet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(dictIsSymbol_0.V0, gopurs_runtime.Value{Type: 9, IntVal: int64(l_4), UnsafePtr: nil})), a_7, r_6)
	}), gopurs_runtime.Apply(f_5, gopurs_runtime.Apply2(Get_Main_unsafeGet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(dictIsSymbol_0.V0, gopurs_runtime.Value{Type: 9, IntVal: int64(l_4), UnsafePtr: nil})), r_6)))
}

func Exec_Main_lens1__35269959(__eta_norm_2_unused_0 uint32, __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 GRec_Main_4064043045) struct {
	P_foo gopurs_runtime.Value
} {
	return func() struct {
		P_foo gopurs_runtime.Value
	} {
		orig := gopurs_runtime.Apply(Call_Main_lens(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main_fooIsSymbol()), gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Effect_functorEffect()), uint32(513803634), gopurs_runtime.Apply(Get_Effect_Console_logShow(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), func() gopurs_runtime.Value {
			orig := __eta_norm_0_2
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_foo))
		}()), gopurs_runtime.Value{})
		_ = orig
		clone := struct {
			P_foo gopurs_runtime.Value
		}{}
		if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
			recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
			if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "foo" {
				clone.P_foo = recordProjection_data.V0
				return clone
			}
		}
		clone.P_foo = gopurs_runtime.RecordGet(orig, "foo")
		return clone
	}()
}

func Call_Main_lens1__35269959(__eta_norm_2_unused_0 uint32, __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 GRec_Main_4064043045) gopurs_runtime.Value {
	return Call_Main_lens(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main_fooIsSymbol()), gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Effect_functorEffect()), uint32(513803634), gopurs_runtime.Apply(Get_Effect_Console_logShow(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), func() gopurs_runtime.Value {
		orig := __eta_norm_0_2
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_foo))
	}())
}

func Call_Main_fooLens(dictFunctor_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply5(Get_Main_lens(), gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main_fooIsSymbol()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(dictFunctor_0)}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil})
}

func Exec_Main_fooLens__1149046356(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_1 GRec_Main_4064043045) struct {
	P_foo gopurs_runtime.Value
} {
	return func() struct {
		P_foo gopurs_runtime.Value
	} {
		orig := gopurs_runtime.Apply(Call_Main_lens(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main_fooIsSymbol()), gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Effect_functorEffect()), uint32(513803634), gopurs_runtime.Apply(Get_Effect_Console_logShow(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), func() gopurs_runtime.Value {
			orig := __eta_norm_0_1
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_foo))
		}()), gopurs_runtime.Value{})
		_ = orig
		clone := struct {
			P_foo gopurs_runtime.Value
		}{}
		if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
			recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
			if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "foo" {
				clone.P_foo = recordProjection_data.V0
				return clone
			}
		}
		clone.P_foo = gopurs_runtime.RecordGet(orig, "foo")
		return clone
	}()
}

func Call_Main_fooLens__1149046356(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_1 GRec_Main_4064043045) gopurs_runtime.Value {
	return Call_Main_lens(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main_fooIsSymbol()), gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Effect_functorEffect()), uint32(513803634), gopurs_runtime.Apply(Get_Effect_Console_logShow(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), func() gopurs_runtime.Value {
		orig := __eta_norm_0_1
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_foo))
	}())
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Get_Main_unsafeGet() gopurs_runtime.Value {
	return _Gopurs_Main_UnsafeGet
}

func Get_Main_unsafeSet() gopurs_runtime.Value {
	return _Gopurs_Main_UnsafeSet
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("foo")
