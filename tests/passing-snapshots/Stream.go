package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_3710458725 = struct {
	P_cons   gopurs_runtime.Value
	P_uncons gopurs_runtime.Value
}

func Get_Main_IsStream_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 668736856, UnsafePtr: unsafe.Pointer(Call_Main_IsStream_dollar_Dict(UnboxRec_Main_3710458725(x_0_box)))}
	})
}

func Get_Main_cons() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_cons(gopurs_runtime.CoerceToStruct[Constructor_Main_IsStream[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Main_uncons() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_uncons(gopurs_runtime.CoerceToStruct[Constructor_Main_IsStream[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_box))
	})
}

//go:noinline
func Get_Main_Stream() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1020906690, UnsafePtr: unsafe.Pointer((&Constructor_Main_Stream[gopurs_runtime.Value]{1, value0, value1}))}
		})
	})
}

var cache_Main_streamIsStream gopurs_runtime.Value
var once_Main_streamIsStream sync.Once

func Get_Main_streamIsStream() gopurs_runtime.Value {
	once_Main_streamIsStream.Do(func() {
		cache_Main_streamIsStream = gopurs_runtime.Value{Type: 9, IntVal: 668736856, UnsafePtr: unsafe.Pointer(Rebox_Main_506827641_2356788234((&Constructor_Main_IsStream[gopurs_runtime.Value, *Constructor_Main_Stream[gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, xs_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1020906690, UnsafePtr: unsafe.Pointer((&Constructor_Main_Stream[gopurs_runtime.Value]{1, x_0, xs_1}))}
		}), gopurs_runtime.Func(func(_arg0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, (*Constructor_Main_Stream[gopurs_runtime.Value])(_arg0_0.UnsafePtr).V0, gopurs_runtime.Apply((*Constructor_Main_Stream[gopurs_runtime.Value])(_arg0_0.UnsafePtr).V1, Get_Data_Unit_unit()))
		})})))}
	})
	return cache_Main_streamIsStream
}

func Get_Main_test() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dict_0_0_box gopurs_runtime.Value, s_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_test(gopurs_runtime.CoerceToStruct[Constructor_Main_IsStream[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_0_box), s_1_box)
	})
}

func Get_Main_test__2098801013() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1020906690, UnsafePtr: unsafe.Pointer(Rebox_Main_759323721_356935894(Call_Main_test__2098801013(Rebox_Main_356935894_759323721(gopurs_runtime.CoerceToStruct[Constructor_Main_Stream[gopurs_runtime.Value]](s_0_box)))))}
	})
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = func() gopurs_runtime.Value {
			var dones_0_0_1 *Constructor_Main_Stream[string]
			_ = dones_0_0_1
			var dones_0_0_1_cell **Constructor_Main_Stream[string]
			_ = dones_0_0_1_cell
			// FALLBACK TCO: isLoop=false len=1
			dones_0_0_1 = (&Constructor_Main_Stream[string]{1, "Done", gopurs_runtime.Func(func(_unused2_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 1020906690, UnsafePtr: unsafe.Pointer(Rebox_Main_759323721_356935894((*dones_0_0_1_cell)))}
			})})
			dones_0_0_1_cell = &dones_0_0_1
			return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str((dones_0_0_1).V0))
		}()
	})
	return cache_Main_main
}

type Constructor_Main_Stream[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 gopurs_runtime.Value
}

type Constructor_Main_IsStream[T_el any, T_s any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0049007300530074007200650061006d
func init() {
	gopurs_runtime.RegisterValueDict(668736856, "Constructor_Main_IsStream", "cons", "uncons")
}

func Call_Main_IsStream_dollar_Dict(x_0 GRec_Main_3710458725) *Constructor_Main_IsStream[gopurs_runtime.Value, gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_IsStream[gopurs_runtime.Value, gopurs_runtime.Value]](BoxRec_Main_3710458725(x_0))
}

func Call_Main_cons(dict_0 *Constructor_Main_IsStream[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Main_uncons(dict_0 *Constructor_Main_IsStream[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V1
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("head", "tail")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

func Call_Main_test(dict_0_0 *Constructor_Main_IsStream[gopurs_runtime.Value, gopurs_runtime.Value], s_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := gopurs_runtime.Apply(dict_0_0.V1, s_1)
	__local_var_3_1 := func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
		if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
			_k, _, _v := gopurs_runtime.RecordFields2(_rec)
			if (_k) == (Get___gopurs_record_keys_Main_0()) {
				return _v
			}
		}
		return gopurs_runtime.RecordGet(_rec, "tail")
	}(__local_var_2_0)
	return gopurs_runtime.Apply2(dict_0_0.V0, func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
		if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
			_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
			if (_k) == (Get___gopurs_record_keys_Main_0()) {
				return _v
			}
		}
		return gopurs_runtime.RecordGet(_rec, "head")
	}(__local_var_2_0), gopurs_runtime.Func(func(_unused8_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return __local_var_3_1
	}))
}

func Call_Main_test__2098801013(s_0 *Constructor_Main_Stream[string]) *Constructor_Main_Stream[string] {
	__local_var_1_0 := gopurs_runtime.Apply((s_0).V1, Get_Data_Unit_unit())
	return (&Constructor_Main_Stream[string]{1, (s_0).V0, gopurs_runtime.Func(func(_unused8_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return __local_var_1_0
	})})
}

var cache___gopurs_record_keys_Main_2 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("cons", "uncons")

func Get___gopurs_record_keys_Main_2() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_2
}

func Rebox_Main_356935894_759323721(in *Constructor_Main_Stream[gopurs_runtime.Value]) *Constructor_Main_Stream[string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Stream[string]{}
	out.V0 = in.V0.StrVal()
	out.V1 = in.V1
	return out
}

func Rebox_Main_506827641_2356788234(in *Constructor_Main_IsStream[gopurs_runtime.Value, *Constructor_Main_Stream[gopurs_runtime.Value]]) *Constructor_Main_IsStream[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_IsStream[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_759323721_356935894(in *Constructor_Main_Stream[string]) *Constructor_Main_Stream[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Stream[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Str(in.V0)
	out.V1 = in.V1
	return out
}

func UnboxRec_Main_3710458725(orig gopurs_runtime.Value) GRec_Main_3710458725 {
	_ = orig
	clone := struct {
		P_cons   gopurs_runtime.Value
		P_uncons gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_2() || (recordProjection_keys != nil && recordProjection_keys.K0 == "cons" && recordProjection_keys.K1 == "uncons") {
			clone.P_cons = recordProjection_value0
			clone.P_uncons = recordProjection_value1
			return clone
		}
	}
	clone.P_cons = gopurs_runtime.RecordGet(orig, "cons")
	clone.P_uncons = gopurs_runtime.RecordGet(orig, "uncons")
	return clone
}

func BoxRec_Main_3710458725(orig GRec_Main_3710458725) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, orig.P_cons, orig.P_uncons)
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("head", "tail")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys2("cons", "uncons")
