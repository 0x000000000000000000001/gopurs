package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_2271310997 = struct {
	P_coerce     gopurs_runtime.Value
	P_coerceBack gopurs_runtime.Value
}

type GRec_Main_3373686271 = struct {
	P_x string
}

type GRec_Main_4109856933 = struct {
	P_unwrap gopurs_runtime.Value
	P_wrap   gopurs_runtime.Value
}

func Get_Main_identity() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_identity)
}

var cache_Main_compose gopurs_runtime.Value
var once_Main_compose sync.Once

func Get_Main_compose() gopurs_runtime.Value {
	once_Main_compose.Do(func() {
		cache_Main_compose = gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()).V0
	})
	return cache_Main_compose
}

func Get_Main_TypeEquals_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2698051417, UnsafePtr: unsafe.Pointer(Call_Main_TypeEquals_dollar_Dict(UnboxRec_Main_2271310997(x_0_box)))}
	})
}

func Get_Main_RecordNewtype() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			orig := Call_Main_RecordNewtype(func() struct {
				P_x string
			} {
				orig := x_0_box
				_ = orig
				clone := struct {
					P_x string
				}{}
				if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
					recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
					if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "x" {
						clone.P_x = recordProjection_data.V0.StrVal()
						return clone
					}
				}
				clone.P_x = gopurs_runtime.RecordGet(orig, "x").StrVal()
				return clone
			}())
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_x))
		}()
	})
}

func Get_Main_OldStyleNewtype_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 847837002, UnsafePtr: unsafe.Pointer(Call_Main_OldStyleNewtype_dollar_Dict(UnboxRec_Main_4109856933(x_0_box)))}
	})
}

func Get_Main_unwrap() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Main_OldStyleNewtype[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_box))
	})
}

var cache_Main_refl gopurs_runtime.Value
var once_Main_refl sync.Once

func Get_Main_refl() gopurs_runtime.Value {
	once_Main_refl.Do(func() {
		cache_Main_refl = gopurs_runtime.Value{Type: 9, IntVal: 2698051417, UnsafePtr: unsafe.Pointer((&Constructor_Main_TypeEquals[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_0
		}), gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_0
		})}))}
	})
	return cache_Main_refl
}

func Get_Main_coerceBack() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_coerceBack(gopurs_runtime.CoerceToStruct[Constructor_Main_TypeEquals[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Main_coerce() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_coerce(gopurs_runtime.CoerceToStruct[Constructor_Main_TypeEquals[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Main_newtypeRecordNewtype() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_newtypeRecordNewtype)
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

type Constructor_Main_TypeEquals[T_a any, T_b any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00540079007000650045007100750061006c0073
func init() {
	gopurs_runtime.RegisterValueDict(2698051417, "Constructor_Main_TypeEquals", "coerce", "coerceBack")
}

type Constructor_Main_OldStyleNewtype[T_t any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004f006c0064005300740079006c0065004e006500770074007900700065
func init() {
	gopurs_runtime.RegisterValueDict(847837002, "Constructor_Main_OldStyleNewtype", "unwrap", "wrap")
}

func Call_Main_identity(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_TypeEquals_dollar_Dict(x_0 GRec_Main_2271310997) *Constructor_Main_TypeEquals[gopurs_runtime.Value, gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_TypeEquals[gopurs_runtime.Value, gopurs_runtime.Value]](BoxRec_Main_2271310997(x_0))
}

func Call_Main_RecordNewtype(x_0 GRec_Main_3373686271) GRec_Main_3373686271 {
	return x_0
}

func Call_Main_OldStyleNewtype_dollar_Dict(x_0 GRec_Main_4109856933) *Constructor_Main_OldStyleNewtype[gopurs_runtime.Value, gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_OldStyleNewtype[gopurs_runtime.Value, gopurs_runtime.Value]](BoxRec_Main_4109856933(x_0))
}

func Call_Main_unwrap(dict_0 *Constructor_Main_OldStyleNewtype[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Main_coerceBack(dict_0 *Constructor_Main_TypeEquals[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V1
}

func Call_Main_coerce(dict_0 *Constructor_Main_TypeEquals[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Main_newtypeRecordNewtype(dictTypeEquals_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 847837002, UnsafePtr: unsafe.Pointer(Rebox_Main_726192520_2559642264((&Constructor_Main_OldStyleNewtype[GRec_Main_3373686271, gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
		__callback_fn_0 := gopurs_runtime.RecordGet(dictTypeEquals_0, "coerceBack")
		__callback_arg_1 := v_1
		return gopurs_runtime.Apply(__callback_fn_0, __callback_arg_1)
	}), func(v_1 GRec_Main_3373686271) gopurs_runtime.Value {
		__callback_fn_2 := gopurs_runtime.RecordGet(dictTypeEquals_0, "coerceBack")
		__callback_arg_3 := v_1
		return func(__native_callback func(GRec_Main_3373686271) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_3)
			}
			return gopurs_runtime.Apply(__callback_fn_2, func() gopurs_runtime.Value {
				orig := __callback_arg_3
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_x))
			}())
		}(gopurs_runtime.FunctionData[func(GRec_Main_3373686271) gopurs_runtime.Value](__callback_fn_2))
	}), Call_Main_coerce(gopurs_runtime.CoerceToStruct[Constructor_Main_TypeEquals[gopurs_runtime.Value, gopurs_runtime.Value]](dictTypeEquals_0))})))}
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("coerce", "coerceBack")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

var cache___gopurs_record_keys_Main_1 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("unwrap", "wrap")

func Get___gopurs_record_keys_Main_1() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_1
}

func Rebox_Main_726192520_2559642264(in *Constructor_Main_OldStyleNewtype[GRec_Main_3373686271, gopurs_runtime.Value]) *Constructor_Main_OldStyleNewtype[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_OldStyleNewtype[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func UnboxRec_Main_2271310997(orig gopurs_runtime.Value) GRec_Main_2271310997 {
	_ = orig
	clone := struct {
		P_coerce     gopurs_runtime.Value
		P_coerceBack gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_0() || (recordProjection_keys != nil && recordProjection_keys.K0 == "coerce" && recordProjection_keys.K1 == "coerceBack") {
			clone.P_coerce = recordProjection_value0
			clone.P_coerceBack = recordProjection_value1
			return clone
		}
	}
	clone.P_coerce = gopurs_runtime.RecordGet(orig, "coerce")
	clone.P_coerceBack = gopurs_runtime.RecordGet(orig, "coerceBack")
	return clone
}

func UnboxRec_Main_4109856933(orig gopurs_runtime.Value) GRec_Main_4109856933 {
	_ = orig
	clone := struct {
		P_unwrap gopurs_runtime.Value
		P_wrap   gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_1() || (recordProjection_keys != nil && recordProjection_keys.K0 == "unwrap" && recordProjection_keys.K1 == "wrap") {
			clone.P_unwrap = recordProjection_value0
			clone.P_wrap = recordProjection_value1
			return clone
		}
	}
	clone.P_unwrap = gopurs_runtime.RecordGet(orig, "unwrap")
	clone.P_wrap = gopurs_runtime.RecordGet(orig, "wrap")
	return clone
}

func BoxRec_Main_2271310997(orig GRec_Main_2271310997) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, orig.P_coerce, orig.P_coerceBack)
}

func BoxRec_Main_4109856933(orig GRec_Main_4109856933) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, orig.P_unwrap, orig.P_wrap)
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("x")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys2("coerce", "coerceBack")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys2("unwrap", "wrap")
