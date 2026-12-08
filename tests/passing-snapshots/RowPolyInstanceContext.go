package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatString()
}

func Get_Main_T_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 990467018, UnsafePtr: unsafe.Pointer(Call_Main_T_dollar_Dict(func() struct {
			P_state gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_state gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "state" {
					clone.P_state = recordProjection_data.V0
					return clone
				}
			}
			clone.P_state = gopurs_runtime.RecordGet(orig, "state")
			return clone
		}()))}
	})
}

func Get_Main_S() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

func Get_Main_state() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_state(gopurs_runtime.CoerceToStruct[Constructor_Main_T[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Main_test2() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_test2)
}

var cache_Main_st gopurs_runtime.Value
var once_Main_st sync.Once

func Get_Main_st() gopurs_runtime.Value {
	once_Main_st.Do(func() {
		cache_Main_st = gopurs_runtime.Value{Type: 9, IntVal: 990467018, UnsafePtr: unsafe.Pointer((&Constructor_Main_T[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(f_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(s_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Apply(f_0, s_1), Get_Data_Unit_unit())
			})
		})}))}
	})
	return cache_Main_st
}

func Get_Main_test1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(s_0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.RecordUpdate1(s_0, "foo", gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.RecordGet(s_0, "foo").StrVal(), "!"))), Get_Data_Unit_unit())
	})
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

type Constructor_Main_S[T_s any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_T[T_s any, T_m any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0054
func init() {
	gopurs_runtime.RegisterValueDict(990467018, "Constructor_Main_T", "state")
}

func Call_Main_T_dollar_Dict(x_0 struct {
	P_state gopurs_runtime.Value
}) *Constructor_Main_T[gopurs_runtime.Value, gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_T[gopurs_runtime.Value, gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_state)
	}())
}

func Call_Main_state(dict_0 *Constructor_Main_T[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Main_test2(dictT_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Call_Main_state(gopurs_runtime.CoerceToStruct[Constructor_Main_T[gopurs_runtime.Value, gopurs_runtime.Value]](dictT_0)), gopurs_runtime.Func(func(o_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.RecordUpdate1(o_1, "foo", gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.RecordGet(o_1, "foo").StrVal(), "!")))
	}))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("new", "ret")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("state")
