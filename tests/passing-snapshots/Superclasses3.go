package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_662242230 = struct {
	P_Monad0 gopurs_runtime.Value
	P_tell   gopurs_runtime.Value
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Discard[gopurs_runtime.Value]](Get_Control_Bind_discardUnit()).V0
	})
	return cache_Main_discard
}

var cache_Main_bind gopurs_runtime.Value
var once_Main_bind sync.Once

func Get_Main_bind() gopurs_runtime.Value {
	once_Main_bind.Do(func() {
		cache_Main_bind = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind
}

var cache_Main_compose gopurs_runtime.Value
var once_Main_compose sync.Once

func Get_Main_compose() gopurs_runtime.Value {
	once_Main_compose.Do(func() {
		cache_Main_compose = gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()).V0
	})
	return cache_Main_compose
}

func Get_Main_MTrace() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

func Get_Main_runMTrace() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_runMTrace)
}

var cache_Main_monadMTrace gopurs_runtime.Value
var once_Main_monadMTrace sync.Once

func Get_Main_monadMTrace() gopurs_runtime.Value {
	once_Main_monadMTrace.Do(func() {
		cache_Main_monadMTrace = gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Monad[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Main_applicativeMTrace()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Main_applicativeMTrace()))}
		}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Main_bindMTrace()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Main_bindMTrace()))}
		})}))}
	})
	return cache_Main_monadMTrace
}

var cache_Main_functorMTrace gopurs_runtime.Value
var once_Main_functorMTrace sync.Once

func Get_Main_functorMTrace() gopurs_runtime.Value {
	once_Main_functorMTrace.Do(func() {
		cache_Main_functorMTrace = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Apply(Get_Control_Monad_liftM1(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Main_monadMTrace()))})}))}
	})
	return cache_Main_functorMTrace
}

var cache_Main_bindMTrace gopurs_runtime.Value
var once_Main_bindMTrace sync.Once

func Get_Main_bindMTrace() gopurs_runtime.Value {
	once_Main_bindMTrace.Do(func() {
		cache_Main_bindMTrace = gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer((&Constructor_Control_Bind_Bind[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Main_applyMTrace()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Main_applyMTrace()))}
		}), gopurs_runtime.Func2(func(m_0 gopurs_runtime.Value, f_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				__local_var_2_0 := m_0
				x_3_1 := gopurs_runtime.Apply(__local_var_2_0, gopurs_runtime.Value{})
				return gopurs_runtime.Apply(Call_Main_runMTrace(gopurs_runtime.Apply(f_1, x_3_1)), gopurs_runtime.Value{})
			})
		})}))}
	})
	return cache_Main_bindMTrace
}

var cache_Main_applyMTrace gopurs_runtime.Value
var once_Main_applyMTrace sync.Once

func Get_Main_applyMTrace() gopurs_runtime.Value {
	once_Main_applyMTrace.Do(func() {
		cache_Main_applyMTrace = func() gopurs_runtime.Value {
			var Bind1_0_0 *Constructor_Control_Bind_Bind[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Main_monadMTrace()).V1, gopurs_runtime.Value{}))
			_ = Bind1_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer((&Constructor_Control_Apply_Apply[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_functorMTrace()))}
			}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_functorMTrace()))}
			}), gopurs_runtime.Func2(func(f_1 gopurs_runtime.Value, a_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply2(Bind1_0_0.V1, f_1, gopurs_runtime.Func(func(f_prime__3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply2(Bind1_0_0.V1, a_2, gopurs_runtime.Func(func(a_prime__4 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Main_monadMTrace()).V0, gopurs_runtime.Value{}), "pure"), gopurs_runtime.Apply(f_prime__3, a_prime__4))
					}))
				}))
			})}))}
		}()
	})
	return cache_Main_applyMTrace
}

var cache_Main_applicativeMTrace gopurs_runtime.Value
var once_Main_applicativeMTrace sync.Once

func Get_Main_applicativeMTrace() gopurs_runtime.Value {
	once_Main_applicativeMTrace.Do(func() {
		cache_Main_applicativeMTrace = gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer((&Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Main_applyMTrace()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Main_applyMTrace()))}
		}), gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return x_0
			})
		})}))}
	})
	return cache_Main_applicativeMTrace
}

func Get_Main_discard__4184275036() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_discard__4184275036)
}

func Get_Main_MonadWriter_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2544837208, UnsafePtr: unsafe.Pointer(Call_Main_MonadWriter_dollar_Dict(UnboxRec_Main_662242230(x_0_box)))}
	})
}

func Get_Main_MonadWriter_dollar_Dict__3810907048() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2544837208, UnsafePtr: unsafe.Pointer(Rebox_Main_1480135733_72788106(Call_Main_MonadWriter_dollar_Dict__3810907048(UnboxRec_Main_662242230(x_0_box))))}
	})
}

func Get_Main_MTrace__265713757() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_MTrace__265713757)
}

func Get_Main_tell() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_tell(gopurs_runtime.CoerceToStruct[Constructor_Main_MonadWriter[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Main_test() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictMonad_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_test(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](dictMonad_0_box))
	})
}

var cache_Main_writerMTrace gopurs_runtime.Value
var once_Main_writerMTrace sync.Once

func Get_Main_writerMTrace() gopurs_runtime.Value {
	once_Main_writerMTrace.Do(func() {
		cache_Main_writerMTrace = gopurs_runtime.Value{Type: 9, IntVal: 2544837208, UnsafePtr: unsafe.Pointer(Rebox_Main_1480135733_72788106((&Constructor_Main_MonadWriter[string, gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Main_monadMTrace()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Main_monadMTrace()))}
		}), gopurs_runtime.Func(func(s_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(s_0))
		})})))}
	})
	return cache_Main_writerMTrace
}

func Get_Main_test__4038528480() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_test__4038528480(__eta_norm_0_0_box.StrVal())
	})
}

func Get_Main_runMTrace__1016380029() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_runMTrace__1016380029)
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = Call_Main_test__4038528480("Done")
	})
	return cache_Main_main
}

type Constructor_Main_MTrace[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_MonadWriter[T_w any, T_m any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004d006f006e00610064005700720069007400650072
func init() {
	gopurs_runtime.RegisterValueDict(2544837208, "Constructor_Main_MonadWriter", "Monad0", "tell")
}

func Call_Main_runMTrace(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return v_0
}

func Call_Main_discard__4184275036(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := __eta_norm_1_0
		x_3_1 := gopurs_runtime.Apply(__local_var_2_0, gopurs_runtime.Value{})
		return gopurs_runtime.Apply(Call_Main_runMTrace(gopurs_runtime.Apply(__eta_norm_0_1, x_3_1)), gopurs_runtime.Value{})
	})
}

func Call_Main_MonadWriter_dollar_Dict(x_0 GRec_Main_662242230) *Constructor_Main_MonadWriter[gopurs_runtime.Value, gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_MonadWriter[gopurs_runtime.Value, gopurs_runtime.Value]](BoxRec_Main_662242230(x_0))
}

func Call_Main_MonadWriter_dollar_Dict__3810907048(x_0 GRec_Main_662242230) *Constructor_Main_MonadWriter[string, gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_MonadWriter[string, gopurs_runtime.Value]](BoxRec_Main_662242230(x_0))
}

func Call_Main_MTrace__265713757(__eta_norm_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return __eta_norm_0_0
}

func Call_Main_tell(dict_0 *Constructor_Main_MonadWriter[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V1
}

func Call_Main_test(dictMonad_0 *Constructor_Control_Monad_Monad[gopurs_runtime.Value]) gopurs_runtime.Value {
	__local_var_1_0 := gopurs_runtime.Apply(dictMonad_0.V1, gopurs_runtime.Value{})
	return gopurs_runtime.Func2(func(dictMonadWriter_2 gopurs_runtime.Value, w_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_1_0, "bind"), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonadWriter_2, "tell"), w_3), gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_1_0, "bind"), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonadWriter_2, "tell"), w_3), gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonadWriter_2, "tell"), w_3)
			}))
		}))
	})
}

//go:noinline
func Call_Main_test__4038528480(__eta_norm_0_0 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_1_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(__eta_norm_0_0))
		x_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
		_ = x_2_1
		return gopurs_runtime.Apply(Call_Main_runMTrace(gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_3_2 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(__eta_norm_0_0))
			x_4_3 := gopurs_runtime.Apply(__local_var_3_2, gopurs_runtime.Value{})
			_ = x_4_3
			return gopurs_runtime.Apply(Call_Main_runMTrace(gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(__eta_norm_0_0))), gopurs_runtime.Value{})
		})), gopurs_runtime.Value{})
	})
}

func Exec_Main_runMTrace__1016380029(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(v_0, gopurs_runtime.Value{})
}

func Call_Main_runMTrace__1016380029(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return v_0
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("Monad0", "tell")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

func Rebox_Main_1480135733_72788106(in *Constructor_Main_MonadWriter[string, gopurs_runtime.Value]) *Constructor_Main_MonadWriter[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_MonadWriter[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func UnboxRec_Main_662242230(orig gopurs_runtime.Value) GRec_Main_662242230 {
	_ = orig
	clone := struct {
		P_Monad0 gopurs_runtime.Value
		P_tell   gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_0() || (recordProjection_keys != nil && recordProjection_keys.K0 == "Monad0" && recordProjection_keys.K1 == "tell") {
			clone.P_Monad0 = recordProjection_value0
			clone.P_tell = recordProjection_value1
			return clone
		}
	}
	clone.P_Monad0 = gopurs_runtime.RecordGet(orig, "Monad0")
	clone.P_tell = gopurs_runtime.RecordGet(orig, "tell")
	return clone
}

func BoxRec_Main_662242230(orig GRec_Main_662242230) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, orig.P_Monad0, orig.P_tell)
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("Monad0", "tell")
