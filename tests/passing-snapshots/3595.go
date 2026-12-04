package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_4292199072 = struct {
	P_Show0 gopurs_runtime.Value
	P_id    gopurs_runtime.Value
}

func Get_Main_Show_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3143145725, UnsafePtr: unsafe.Pointer(Call_Main_Show_dollar_Dict(UnboxRec_Main_4292199072(x_0_box)))}
	})
}

func Get_Main_Show_dollar_Dict__1998906268() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3143145725, UnsafePtr: unsafe.Pointer(Rebox_Main_2177390102_590014985(Call_Main_Show_dollar_Dict__1998906268(UnboxRec_Main_4292199072(x_0_box))))}
	})
}

var cache_Main_showString gopurs_runtime.Value
var once_Main_showString sync.Once

func Get_Main_showString() gopurs_runtime.Value {
	once_Main_showString.Do(func() {
		cache_Main_showString = gopurs_runtime.Value{Type: 9, IntVal: 3143145725, UnsafePtr: unsafe.Pointer(Rebox_Main_2177390102_590014985((&Constructor_Main_Show[string]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}
		}), gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_0
		})})))}
	})
	return cache_Main_showString
}

func Get_Main_id() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_id(gopurs_runtime.CoerceToStruct[Constructor_Main_Show[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Main_id__3974671055() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_id__3974671055(__eta_norm_0_0_box.StrVal()))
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

type Constructor_Main_Show[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00530068006f0077
func init() {
	gopurs_runtime.RegisterValueDict(3143145725, "Constructor_Main_Show", "Show0", "id")
}

func Call_Main_Show_dollar_Dict(x_0 GRec_Main_4292199072) *Constructor_Main_Show[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Show[gopurs_runtime.Value]](BoxRec_Main_4292199072(x_0))
}

func Call_Main_Show_dollar_Dict__1998906268(x_0 GRec_Main_4292199072) *Constructor_Main_Show[string] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Show[string]](BoxRec_Main_4292199072(x_0))
}

func Call_Main_id(dict_0 *Constructor_Main_Show[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V1
}

func Call_Main_id__3974671055(__eta_norm_0_0 string) string {
	return __eta_norm_0_0
}

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
}

func Rebox_Main_2177390102_590014985(in *Constructor_Main_Show[string]) *Constructor_Main_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func UnboxRec_Main_4292199072(orig gopurs_runtime.Value) GRec_Main_4292199072 {
	_ = orig
	clone := struct {
		P_Show0 gopurs_runtime.Value
		P_id    gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "Show0" && recordProjection_keys.K1 == "id" {
			clone.P_Show0 = recordProjection_value0
			clone.P_id = recordProjection_value1
			return clone
		}
	}
	clone.P_Show0 = gopurs_runtime.RecordGet(orig, "Show0")
	clone.P_id = gopurs_runtime.RecordGet(orig, "id")
	return clone
}

func BoxRec_Main_4292199072(orig GRec_Main_4292199072) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, orig.P_Show0, orig.P_id)
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("Show0", "id")
