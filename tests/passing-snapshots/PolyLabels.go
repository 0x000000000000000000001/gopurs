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

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("foo", 3)
		})}))}
	})
	return cache_Main__dollar_dict_0
}

func Get_Main_get() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dict_0_0_box gopurs_runtime.Value, dict_1_1_box gopurs_runtime.Value, l_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_get(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](dict_0_0_box), dict_1_1_box, uint32(l_2_box.IntVal))
	})
}

func Get_Main_get__1675489457() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(l_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_get__1675489457(uint32(l_unused_0_box.IntVal), func() struct {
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
		}()))
	})
}

func Get_Main_get__3616853911() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(l_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_get__3616853911(uint32(l_unused_0_box.IntVal), func() struct {
			P_foo string
		} {
			orig := __eta_norm_0_1_box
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

func Get_Main_set() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(dict_0_0_box gopurs_runtime.Value, dict_1_1_box gopurs_runtime.Value, dict_2_2_box gopurs_runtime.Value, l_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_set(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](dict_0_0_box), dict_1_1_box, dict_2_2_box, uint32(l_3_box.IntVal))
	})
}

func Get_Main_set__1738041048() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(l_unused_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			orig := Call_Main_set__1738041048(uint32(l_unused_0_box.IntVal), __eta_norm_1_1_box, func() struct {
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
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_foo)
		}()
	})
}

func Get_Main_set__3079263386() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(l_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_set__3079263386(uint32(l_unused_0_box.IntVal))
	})
}

func Get_Main_set__3430744555() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(l_unused_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			orig := Call_Main_set__3430744555(uint32(l_unused_0_box.IntVal), __eta_norm_1_1_box.StrVal(), func() struct {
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
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_foo))
		}()
	})
}

func Get_Main_lens() gopurs_runtime.Value {
	return gopurs_runtime.Func7(func(dict_0_0_box gopurs_runtime.Value, dict_1_1_box gopurs_runtime.Value, dict_2_2_box gopurs_runtime.Value, dict_3_3_box gopurs_runtime.Value, l_4_box gopurs_runtime.Value, f_5_box gopurs_runtime.Value, r_6_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_lens(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](dict_0_0_box), dict_1_1_box, dict_2_2_box, gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dict_3_3_box), uint32(l_4_box.IntVal), f_5_box, r_6_box)
	})
}

func Get_Main_lens__4165775191() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(l_unused_0_box gopurs_runtime.Value, f_unused_1_box gopurs_runtime.Value, r_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_lens__4165775191(uint32(l_unused_0_box.IntVal), f_unused_1_box, func() struct {
			P_foo int64
		} {
			orig := r_2_box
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

func Get_Main_fooLens() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dict_0_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value, r_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_fooLens(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dict_0_0_box), f_1_box, r_2_box)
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
		__local_var_0_0 := GRec_Main_4064043045{int64(1)}
		__local_var_1_1 := gopurs_runtime.Apply(Get_Main_unsafeSet(), gopurs_runtime.StrWithCodeUnits("foo", 3))
		__local_var_2_2 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(a_2 gopurs_runtime.Value) gopurs_runtime.Value {
				__callback_fn_3 := __local_var_1_1
				__callback_arg_4 := a_2
				__callback_arg_5 := __local_var_0_0
				return func(__native_callback func(gopurs_runtime.Value, GRec_Main_4064043045) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_4, __callback_arg_5)
					}
					return gopurs_runtime.Apply2(__callback_fn_3, __callback_arg_4, func() gopurs_runtime.Value {
						orig := __callback_arg_5
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_foo))
					}())
				}(gopurs_runtime.FunctionData[func(gopurs_runtime.Value, GRec_Main_4064043045) gopurs_runtime.Value](__callback_fn_3))
			})
		}
		__callback_fn_7 := Get_Main_unsafeGet()
		__callback_arg_8 := "foo"
		__callback_arg_9 := __local_var_0_0
		__local_var_3_6 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(func(__native_callback func(string, GRec_Main_4064043045) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_8, __callback_arg_9)
			}
			return gopurs_runtime.Apply2(__callback_fn_7, gopurs_runtime.Str(__callback_arg_8), func() gopurs_runtime.Value {
				orig := __callback_arg_9
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_foo))
			}())
		}(gopurs_runtime.FunctionData[func(string, GRec_Main_4064043045) gopurs_runtime.Value](__callback_fn_7)).IntVal)))
		f_prime__4_11 := __local_var_2_2(gopurs_runtime.Value{})
		a_prime__5_12 := gopurs_runtime.Apply(__local_var_3_6, gopurs_runtime.Value{})
		_unused8_4_10 := gopurs_runtime.Apply(f_prime__4_11, a_prime__5_12)
		_ = _unused8_4_10
		__callback_fn_14 := Get_Main_unsafeGet()
		__callback_arg_15 := "foo"
		__callback_fn_16 := Get_Main_unsafeSet()
		__callback_arg_17 := "foo"
		__callback_arg_18 := "Done"
		__callback_arg_19 := GRec_Main_4064043045{int64(1)}
		__callback_arg_20 := func(__native_callback func(string, string, GRec_Main_4064043045) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_17, __callback_arg_18, __callback_arg_19)
			}
			return gopurs_runtime.Apply3(__callback_fn_16, gopurs_runtime.Str(__callback_arg_17), gopurs_runtime.Str(__callback_arg_18), func() gopurs_runtime.Value {
				orig := __callback_arg_19
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_foo))
			}())
		}(gopurs_runtime.FunctionData[func(string, string, GRec_Main_4064043045) gopurs_runtime.Value](__callback_fn_16))
		__ffi_effect_arg_21 := gopurs_runtime.Apply2(__callback_fn_14, gopurs_runtime.Str(__callback_arg_15), __callback_arg_20).StrVal()
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_21)
	})
}

func Call_Main_get(dict_0_0 *Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value], dict_1_1 gopurs_runtime.Value, l_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Main_unsafeGet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(dict_0_0.V0, gopurs_runtime.Value{Type: 9, IntVal: int64(l_2), UnsafePtr: nil})))
}

func Call_Main_get__1675489457(l_unused_0 uint32, __eta_norm_0_1 GRec_Main_4064043045) int64 {
	__callback_fn_0 := Get_Main_unsafeGet()
	__callback_arg_1 := "foo"
	__callback_arg_2 := __eta_norm_0_1
	return func(__native_callback func(string, GRec_Main_4064043045) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1, __callback_arg_2)
		}
		return gopurs_runtime.Apply2(__callback_fn_0, gopurs_runtime.Str(__callback_arg_1), func() gopurs_runtime.Value {
			orig := __callback_arg_2
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_foo))
		}())
	}(gopurs_runtime.FunctionData[func(string, GRec_Main_4064043045) gopurs_runtime.Value](__callback_fn_0)).IntVal
}

func Call_Main_get__3616853911(l_unused_0 uint32, __eta_norm_0_1 GRec_Main_2346983297) string {
	__callback_fn_0 := Get_Main_unsafeGet()
	__callback_arg_1 := "foo"
	__callback_arg_2 := __eta_norm_0_1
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

func Call_Main_set(dict_0_0 *Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value], dict_1_1 gopurs_runtime.Value, dict_2_2 gopurs_runtime.Value, l_3 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Main_unsafeSet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(dict_0_0.V0, gopurs_runtime.Value{Type: 9, IntVal: int64(l_3), UnsafePtr: nil})))
}

func Call_Main_set__1738041048(l_unused_0 uint32, __eta_norm_1_1 gopurs_runtime.Value, __eta_norm_0_2 GRec_Main_4064043045) struct {
	P_foo gopurs_runtime.Value
} {
	__callback_fn_0 := Get_Main_unsafeSet()
	_ = __callback_fn_0
	__callback_arg_1 := "foo"
	_ = __callback_arg_1
	__callback_arg_2 := __eta_norm_1_1
	_ = __callback_arg_2
	__callback_arg_3 := __eta_norm_0_2
	_ = __callback_arg_3
	return func() struct {
		P_foo gopurs_runtime.Value
	} {
		orig := func(__native_callback func(string, gopurs_runtime.Value, struct {
			P_foo int64
		}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_1, __callback_arg_2, __callback_arg_3)
			}
			return gopurs_runtime.Apply3(__callback_fn_0, gopurs_runtime.Str(__callback_arg_1), __callback_arg_2, func() gopurs_runtime.Value {
				orig := __callback_arg_3
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_foo))
			}())
		}(gopurs_runtime.FunctionData[func(string, gopurs_runtime.Value, struct {
			P_foo int64
		}) gopurs_runtime.Value](__callback_fn_0))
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

func Call_Main_set__3079263386(l_unused_0 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Main_unsafeSet(), gopurs_runtime.StrWithCodeUnits("foo", 3))
}

func Call_Main_set__3430744555(l_unused_0 uint32, __eta_norm_1_1 string, __eta_norm_0_2 GRec_Main_4064043045) GRec_Main_2346983297 {
	__callback_fn_0 := Get_Main_unsafeSet()
	_ = __callback_fn_0
	__callback_arg_1 := "foo"
	_ = __callback_arg_1
	__callback_arg_2 := __eta_norm_1_1
	_ = __callback_arg_2
	__callback_arg_3 := __eta_norm_0_2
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

func Call_Main_lens(dict_0_0 *Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value], dict_1_1 gopurs_runtime.Value, dict_2_2 gopurs_runtime.Value, dict_3_3 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], l_4 uint32, f_5 gopurs_runtime.Value, r_6 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_7_0 := gopurs_runtime.Apply(Get_Main_unsafeSet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(dict_0_0.V0, gopurs_runtime.Value{Type: 9, IntVal: int64(l_4), UnsafePtr: nil})))
	return gopurs_runtime.Apply2(dict_3_3.V0, gopurs_runtime.Func(func(a_8 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(__local_var_7_0, a_8, r_6)
	}), gopurs_runtime.Apply(f_5, gopurs_runtime.Apply2(Get_Main_unsafeGet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(dict_0_0.V0, gopurs_runtime.Value{Type: 9, IntVal: int64(l_4), UnsafePtr: nil})), r_6)))
}

//go:noinline
func Call_Main_lens__4165775191(l_unused_0 uint32, f_unused_1 gopurs_runtime.Value, r_2 GRec_Main_4064043045) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Get_Main_unsafeSet(), gopurs_runtime.StrWithCodeUnits("foo", 3))
		__local_var_4_1 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(a_4 gopurs_runtime.Value) gopurs_runtime.Value {
				__callback_fn_2 := __local_var_3_0
				__callback_arg_3 := a_4
				__callback_arg_4 := r_2
				return func(__native_callback func(gopurs_runtime.Value, GRec_Main_4064043045) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_3, __callback_arg_4)
					}
					return gopurs_runtime.Apply2(__callback_fn_2, __callback_arg_3, func() gopurs_runtime.Value {
						orig := __callback_arg_4
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_foo))
					}())
				}(gopurs_runtime.FunctionData[func(gopurs_runtime.Value, GRec_Main_4064043045) gopurs_runtime.Value](__callback_fn_2))
			})
		}
		__callback_fn_6 := Get_Main_unsafeGet()
		__callback_arg_7 := "foo"
		__callback_arg_8 := r_2
		__local_var_5_5 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(func(__native_callback func(string, GRec_Main_4064043045) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_7, __callback_arg_8)
			}
			return gopurs_runtime.Apply2(__callback_fn_6, gopurs_runtime.Str(__callback_arg_7), func() gopurs_runtime.Value {
				orig := __callback_arg_8
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_foo))
			}())
		}(gopurs_runtime.FunctionData[func(string, GRec_Main_4064043045) gopurs_runtime.Value](__callback_fn_6)).IntVal)))
		f_prime__6_9 := __local_var_4_1(gopurs_runtime.Value{})
		a_prime__7_10 := gopurs_runtime.Apply(__local_var_5_5, gopurs_runtime.Value{})
		return gopurs_runtime.Apply(f_prime__6_9, a_prime__7_10)
	})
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

func Call_Main_fooLens(dict_0_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], f_1 gopurs_runtime.Value, r_2 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_3_0 := gopurs_runtime.Apply(Get_Main_unsafeSet(), gopurs_runtime.StrWithCodeUnits("foo", 3))
	return gopurs_runtime.Apply2(dict_0_0.V0, gopurs_runtime.Func(func(a_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(__local_var_3_0, a_4, r_2)
	}), gopurs_runtime.Apply(f_1, gopurs_runtime.Apply2(Get_Main_unsafeGet(), gopurs_runtime.StrWithCodeUnits("foo", 3), r_2)))
}

func Call_Main_fooLens__1149046356(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_1 GRec_Main_4064043045) gopurs_runtime.Value {
	return Call_Main_lens__4165775191(uint32(513803634), gopurs_runtime.Value{}, __eta_norm_0_1)
}

func Get_Main_unsafeGet() gopurs_runtime.Value {
	return _Gopurs_Main_UnsafeGet
}

func Get_Main_unsafeSet() gopurs_runtime.Value {
	return _Gopurs_Main_UnsafeSet
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("foo")
