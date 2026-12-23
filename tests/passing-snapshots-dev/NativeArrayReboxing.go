package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main__dollar_cse_1 gopurs_runtime.Value
var once_Main__dollar_cse_1 sync.Once

func Get_Main__dollar_cse_1() gopurs_runtime.Value {
	once_Main__dollar_cse_1.Do(func() {
		cache_Main__dollar_cse_1 = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})
	})
	return cache_Main__dollar_cse_1
}

//go:noinline
func Get_Main_Binding() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3177043775, UnsafePtr: unsafe.Pointer((&Constructor_Main_Binding[gopurs_runtime.Value]{1, value0, value1.StrVal()}))}
		})
	})
}

func Get_Main_NonRec() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3480592549, UnsafePtr: unsafe.Pointer((&Constructor_Main_NonRec[gopurs_runtime.Value]{1, gopurs_runtime.CoerceToStruct[Constructor_Main_Binding[gopurs_runtime.Value]](value0)}))}
	})
}

func Get_Main_Rec() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4196596074, UnsafePtr: unsafe.Pointer((&Constructor_Main_Rec[gopurs_runtime.Value]{1, gopurs_runtime.UnboxStructPtrSlice[Constructor_Main_Binding[gopurs_runtime.Value]](value0)}))}
	})
}

func Get_Main_flatten() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_case_arg_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.BoxStructPtrSlice(Call_Main_flatten(_dollar_case_arg_0_0_box), 3177043775)
	})
}

func Get_Main_describe() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_arg0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_describe(gopurs_runtime.CoerceToStruct[Constructor_Main_Binding[gopurs_runtime.Value]](_arg0_0_box)))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		input_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 3480592549, UnsafePtr: unsafe.Pointer((&Constructor_Main_NonRec[gopurs_runtime.Value]{1, (&Constructor_Main_Binding[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("label", "line", gopurs_runtime.StrWithCodeUnits("typed", 5), gopurs_runtime.Int(int64(42))), "x"})}))})
		refRd_st_2 := gopurs_runtime.AsEffectRef(input_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		value_2_1 := refRd_val_2
		arrayIntrinsic_arg_4 := Get_Main_describe()
		_ = arrayIntrinsic_arg_4
		arrayIntrinsic_arg_5 := Call_Main_flatten(value_2_1)
		_ = arrayIntrinsic_arg_5
		_unused18_3_3 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_cse_1())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.StringArray(func() []string {
			arr_val_arrayMap5 := arrayIntrinsic_arg_5
			_ = arr_val_arrayMap5
			arr_go_arrayMap5 := arr_val_arrayMap5
			res_go_arrayMap5 := make([]string, len(arr_go_arrayMap5))
			if (len(arr_go_arrayMap5)) >= (6896) {
				gopurs_runtime.ParForRanges(len(arr_go_arrayMap5), 6896, "map", func(__par_lo_6 int64, __par_hi_6 int64) int64 {
					for i_arrayMap5 := __par_lo_6; i_arrayMap5 < __par_hi_6; i_arrayMap5++ {
						v_arrayMap5 := (arr_go_arrayMap5)[i_arrayMap5]
						_ = v_arrayMap5
						res_go_arrayMap5[i_arrayMap5] = Call_Main_describe(v_arrayMap5)
					}
					return 0
				})
			} else {
				for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
					res_go_arrayMap5[i_arrayMap5] = Call_Main_describe(v_arrayMap5)
				}
			}
			return res_go_arrayMap5
		}()), gopurs_runtime.StringArray([]string{"x:typed:42"})), gopurs_runtime.Value{})
		_ = _unused18_3_3
		_unused26_4_6 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(int64(len(Call_Main_flatten(gopurs_runtime.Value{Type: 9, IntVal: 4196596074, UnsafePtr: unsafe.Pointer((&Constructor_Main_Rec[gopurs_runtime.Value]{1, []*Constructor_Main_Binding[gopurs_runtime.Value]{}}))})))), gopurs_runtime.Int(int64(0))), gopurs_runtime.Value{})
		_ = _unused26_4_6
		__ffi_effect_arg_8 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_8)
	})
}

type Constructor_Main_Binding[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 string
}

type Constructor_Main_NonRec[T_a any] struct {
	Rc uint32
	V0 *Constructor_Main_Binding[gopurs_runtime.Value]
}

type Constructor_Main_Rec[T_a any] struct {
	Rc uint32
	V0 []*Constructor_Main_Binding[gopurs_runtime.Value]
}

func Call_Main_flatten(_dollar_case_arg_0_0 gopurs_runtime.Value) []*Constructor_Main_Binding[gopurs_runtime.Value] {
	{
		if _dollar_case_arg_0_0.Type == 9 && _dollar_case_arg_0_0.IntVal == 3480592549 {
			return []*Constructor_Main_Binding[gopurs_runtime.Value]{(*Constructor_Main_NonRec[gopurs_runtime.Value])(_dollar_case_arg_0_0.UnsafePtr).V0}
		}
	}
	{
		if _dollar_case_arg_0_0.Type == 9 && _dollar_case_arg_0_0.IntVal == 4196596074 {
			return (*Constructor_Main_Rec[gopurs_runtime.Value])(_dollar_case_arg_0_0.UnsafePtr).V0
		}
	}
	{
		return gopurs_runtime.Fail[[]*Constructor_Main_Binding[gopurs_runtime.Value]]("Failed pattern match")
	}
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("label", "line")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

func Call_Main_describe(_arg0_0 *Constructor_Main_Binding[gopurs_runtime.Value]) string {
	return gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4((_arg0_0).V1, ":", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
		if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
			_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
			if (_k) == (Get___gopurs_record_keys_Main_0()) {
				return _v
			}
		}
		return gopurs_runtime.RecordGet(_rec, "label")
	}((_arg0_0).V0).StrVal(), ":"), Data_Show_ShowIntImpl(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
		if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
			_k, _, _v := gopurs_runtime.RecordFields2(_rec)
			if (_k) == (Get___gopurs_record_keys_Main_0()) {
				return _v
			}
		}
		return gopurs_runtime.RecordGet(_rec, "line")
	}((_arg0_0).V0).IntVal))
}
