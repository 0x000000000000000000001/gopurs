package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_ShowP_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1349270669, UnsafePtr: unsafe.Pointer(Call_Main_ShowP_dollar_Dict(func() struct {
			P_showP gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_showP gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "showP" {
					clone.P_showP = recordProjection_data.V0
					return clone
				}
			}
			clone.P_showP = gopurs_runtime.RecordGet(orig, "showP")
			return clone
		}()))}
	})
}

var cache_Main_Proxy gopurs_runtime.Value
var once_Main_Proxy sync.Once

func Get_Main_Proxy() gopurs_runtime.Value {
	once_Main_Proxy.Do(func() {
		cache_Main_Proxy = gopurs_runtime.Value{Type: 9, IntVal: int64(227768594), UnsafePtr: nil}
	})
	return cache_Main_Proxy
}

var cache_Main_test2 gopurs_runtime.Value
var once_Main_test2 sync.Once

func Get_Main_test2() gopurs_runtime.Value {
	once_Main_test2.Do(func() {
		cache_Main_test2 = gopurs_runtime.Value{Type: 9, IntVal: 1349270669, UnsafePtr: unsafe.Pointer(Rebox_Main_1815506164_4226897273((&Constructor_Main_ShowP[uint32]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("Symbol", 6)
		})})))}
	})
	return cache_Main_test2
}

var cache_Main_test1 gopurs_runtime.Value
var once_Main_test1 sync.Once

func Get_Main_test1() gopurs_runtime.Value {
	once_Main_test1.Do(func() {
		cache_Main_test1 = gopurs_runtime.Value{Type: 9, IntVal: 1349270669, UnsafePtr: unsafe.Pointer(Rebox_Main_1815506164_4226897273((&Constructor_Main_ShowP[uint32]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("Type", 4)
		})})))}
	})
	return cache_Main_test1
}

func Get_Main_showP() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_showP(gopurs_runtime.CoerceToStruct[Constructor_Main_ShowP[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Main_showP__3933937288() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_showP__3933937288(uint32(__eta_norm_0_unused_0_box.IntVal)))
	})
}

func Get_Main_showP__862502891() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_showP__862502891(uint32(__eta_norm_0_unused_0_box.IntVal)))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Test_Assert_assert(), gopurs_runtime.Bool(true))
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = __local_var_1_1
		__local_var_2_2 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_2_2
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_Proxy[T_a any] struct {
	Rc uint32
}

type Constructor_Main_ShowP[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00530068006f00770050
func init() {
	gopurs_runtime.RegisterValueDict(1349270669, "Constructor_Main_ShowP", "showP")
}

func Call_Main_ShowP_dollar_Dict(x_0 struct {
	P_showP gopurs_runtime.Value
}) *Constructor_Main_ShowP[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_ShowP[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_showP)
	}())
}

func Call_Main_showP(dict_0 *Constructor_Main_ShowP[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Main_showP__3933937288(__eta_norm_0_unused_0 uint32) string {
	return "Type"
}

func Call_Main_showP__862502891(__eta_norm_0_unused_0 uint32) string {
	return "Symbol"
}

func Rebox_Main_1815506164_4226897273(in *Constructor_Main_ShowP[uint32]) *Constructor_Main_ShowP[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_ShowP[gopurs_runtime.Value])(unsafe.Pointer(in))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("showP")
