package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_2053638815 = struct {
	P_x float64
	P_y float64
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_composeFlipped() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(f_0_box gopurs_runtime.Value, g_1_box gopurs_runtime.Value, x_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_composeFlipped(f_0_box, g_1_box, func() struct {
			P_x struct {
				P_y string
			}
		} {
			orig := x_2_box
			_ = orig
			clone := struct {
				P_x struct {
					P_y string
				}
			}{}
			clone.P_x = func() struct {
				P_y string
			} {
				orig := gopurs_runtime.RecordGet(orig, "x")
				_ = orig
				clone := struct {
					P_y string
				}{}
				if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
					recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
					if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "y" {
						clone.P_y = recordProjection_data.V0.StrVal()
						return clone
					}
				}
				clone.P_y = gopurs_runtime.RecordGet(orig, "y").StrVal()
				return clone
			}()
			return clone
		}()))
	})
}

var cache_Main_point gopurs_runtime.Value
var once_Main_point sync.Once

func Get_Main_point() gopurs_runtime.Value {
	once_Main_point.Do(func() {
		cache_Main_point = BoxRec_Main_2053638815(GRec_Main_2053638815{1.0, 0.0})
	})
	return cache_Main_point
}

func Get_Main_getX() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_getX)
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(1.0))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("OK", 2), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Nested", 6), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_composeFlipped(f_0 gopurs_runtime.Value, g_1 gopurs_runtime.Value, x_2 struct {
	P_x struct {
		P_y string
	}
}) string {
	return gopurs_runtime.Apply(g_1, gopurs_runtime.Apply(f_0, func() gopurs_runtime.Value {
		orig := x_2
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, func() gopurs_runtime.Value {
			orig := orig.P_x
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Str(orig.P_y))
		}())
	}())).StrVal()
}

func Call_Main_getX(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(v_0, "x")
}

func Rebox_Main_1386611502_3263178038(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[float64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[float64])(unsafe.Pointer(in))
}

func BoxRec_Main_2053638815(orig GRec_Main_2053638815) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Float(orig.P_x), gopurs_runtime.Float(orig.P_y))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("x")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("y")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys2("x", "y")
