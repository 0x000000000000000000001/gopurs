package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_Convert_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3639075177, UnsafePtr: unsafe.Pointer(Call_Main_Convert_dollar_Dict(func() struct {
			P_convert gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_convert gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "convert" {
					clone.P_convert = recordProjection_data.V0
					return clone
				}
			}
			clone.P_convert = gopurs_runtime.RecordGet(orig, "convert")
			return clone
		}()))}
	})
}

func Get_Main_Convert_dollar_Dict__1108481452() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3639075177, UnsafePtr: unsafe.Pointer(Rebox_Main_1758696223_1198875995(Call_Main_Convert_dollar_Dict__1108481452(func() struct {
			P_convert gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_convert gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "convert" {
					clone.P_convert = recordProjection_data.V0
					return clone
				}
			}
			clone.P_convert = gopurs_runtime.RecordGet(orig, "convert")
			return clone
		}())))}
	})
}

var cache_Main_convertSB gopurs_runtime.Value
var once_Main_convertSB sync.Once

func Get_Main_convertSB() gopurs_runtime.Value {
	once_Main_convertSB.Do(func() {
		cache_Main_convertSB = gopurs_runtime.Value{Type: 9, IntVal: 3639075177, UnsafePtr: unsafe.Pointer(Rebox_Main_1758696223_1198875995((&Constructor_Main_Convert[int64, string]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if (v_0.IntVal) == (int64(0)) {
					__t0 = gopurs_runtime.StrWithCodeUnits("Nope", 4)
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.StrWithCodeUnits("Done", 4)
			}
		end_branch_0:
			return __t0
		})})))}
	})
	return cache_Main_convertSB
}

func Get_Main_convert() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_convert(gopurs_runtime.CoerceToStruct[Constructor_Main_Convert[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Main_convert__1356198049() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_convert__1356198049(__eta_norm_0_0_box.IntVal))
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

type Constructor_Main_Convert[T_a any, T_b any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0043006f006e0076006500720074
func init() {
	gopurs_runtime.RegisterValueDict(3639075177, "Constructor_Main_Convert", "convert")
}

func Call_Main_Convert_dollar_Dict(x_0 struct {
	P_convert gopurs_runtime.Value
}) *Constructor_Main_Convert[gopurs_runtime.Value, gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Convert[gopurs_runtime.Value, gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_convert)
	}())
}

func Call_Main_Convert_dollar_Dict__1108481452(x_0 struct {
	P_convert gopurs_runtime.Value
}) *Constructor_Main_Convert[int64, string] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Convert[int64, string]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_convert)
	}())
}

func Call_Main_convert(dict_0 *Constructor_Main_Convert[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Main_convert__1356198049(__eta_norm_0_0 int64) string {
	var __t0 string
	{
		if (__eta_norm_0_0) == (int64(0)) {
			__t0 = "Nope"
			goto end_branch_0
		}
	}
	{
		__t0 = "Done"
	}
end_branch_0:
	return __t0
}

func Rebox_Main_1758696223_1198875995(in *Constructor_Main_Convert[int64, string]) *Constructor_Main_Convert[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_Convert[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("convert")
