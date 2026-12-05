package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Data_Argonaut_Encode_3274860764 = struct {
	P_completed bool
	P_id        string
	P_title     string
}

func Get_Data_Argonaut_Encode_toJsonString() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictEncodeJson_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Argonaut_Encode_toJsonString(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](dictEncodeJson_0_box))
	})
}

func Get_Data_Argonaut_Encode_toJsonString__1566076282() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Data_Argonaut_Encode_toJsonString__1566076282(func() []struct {
			P_completed bool
			P_id        string
			P_title     string
		} {
			arr := gopurs_runtime.ArrayValues(__eta_norm_0_0_box)
			unboxed := make([]struct {
				P_completed bool
				P_id        string
				P_title     string
			}, len(arr))
			if len(arr) > 0 && arr[0].Type == gopurs_runtime.TypeRecord3 && arr[0].UnsafePtr != nil {
				_keys0 := (*gopurs_runtime.RecordData3)(arr[0].UnsafePtr).RecordKeys3
				if _keys0 != nil && _keys0.K0 == "completed" && _keys0.K1 == "id" && _keys0.K2 == "title" {
					for i, v := range arr {
						if v.Type == gopurs_runtime.TypeRecord3 && v.UnsafePtr != nil {
							_d := (*gopurs_runtime.RecordData3)(v.UnsafePtr)
							if _d.RecordKeys3 == _keys0 {
								unboxed[i] = struct {
									P_completed bool
									P_id        string
									P_title     string
								}{(_d.V0.IntVal) != (0), _d.V1.StrVal(), _d.V2.StrVal()}
								continue
							}
						}
						unboxed[i] = UnboxRec_Data_Argonaut_Encode_3274860764(v)
					}
					return unboxed
				}
			}
			for i, v := range arr {
				unboxed[i] = UnboxRec_Data_Argonaut_Encode_3274860764(v)
			}
			return unboxed
		}()))
	})
}

func Get_Data_Argonaut_Encode_toJsonString__3007840150() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Data_Argonaut_Encode_toJsonString__3007840150(func() struct {
			P_error string
		} {
			orig := __eta_norm_0_0_box
			_ = orig
			clone := struct {
				P_error string
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "error" {
					clone.P_error = recordProjection_data.V0.StrVal()
					return clone
				}
			}
			clone.P_error = gopurs_runtime.RecordGet(orig, "error").StrVal()
			return clone
		}()))
	})
}

func Get_Data_Argonaut_Encode_toJsonString__1261238468() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Data_Argonaut_Encode_toJsonString__1261238468(UnboxRec_Data_Argonaut_Encode_3274860764(__eta_norm_0_0_box)))
	})
}

func Get_Data_Argonaut_Encode_toJsonString__3005027909() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Data_Argonaut_Encode_toJsonString__3005027909(func() struct {
			P_status string
		} {
			orig := __eta_norm_0_0_box
			_ = orig
			clone := struct {
				P_status string
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "status" {
					clone.P_status = recordProjection_data.V0.StrVal()
					return clone
				}
			}
			clone.P_status = gopurs_runtime.RecordGet(orig, "status").StrVal()
			return clone
		}()))
	})
}

func Call_Data_Argonaut_Encode_toJsonString(dictEncodeJson_0 *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]) gopurs_runtime.Value {
	__local_var_1_0 := Call_Data_Argonaut_Encode_Class_encodeJson(dictEncodeJson_0)
	return gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Data_Argonaut_Core_Stringify(gopurs_runtime.Apply(__local_var_1_0, x_2)))
	})
}

func Call_Data_Argonaut_Encode_toJsonString__1566076282(__eta_norm_0_0 []GRec_Data_Argonaut_Encode_3274860764) string {
	return Data_Argonaut_Core_Stringify(gopurs_runtime.Apply(Rebox_Data_Argonaut_Encode_2831479053_2587460280(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](Get_Main_encodeJsonArray())).V0, gopurs_runtime.MapBoxSlice(__eta_norm_0_0, BoxRec_Data_Argonaut_Encode_3274860764)))
}

func Call_Data_Argonaut_Encode_toJsonString__3007840150(__eta_norm_0_0 struct {
	P_error string
}) string {
	return Data_Argonaut_Core_Stringify(gopurs_runtime.Apply(Rebox_Data_Argonaut_Encode_2831479053_1714085053(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](Get_Main_encodeRecord())).V0, func() gopurs_runtime.Value {
		orig := __eta_norm_0_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_446174615f4172676f6e6175745f456e636f6465_0, gopurs_runtime.Str(orig.P_error))
	}()))
}

func Call_Data_Argonaut_Encode_toJsonString__1261238468(__eta_norm_0_0 GRec_Data_Argonaut_Encode_3274860764) string {
	return Data_Argonaut_Core_Stringify(gopurs_runtime.Apply(Rebox_Data_Argonaut_Encode_2831479053_2665385182(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](Get_Main_encodeRecord2())).V0, BoxRec_Data_Argonaut_Encode_3274860764(__eta_norm_0_0)))
}

func Call_Data_Argonaut_Encode_toJsonString__3005027909(__eta_norm_0_0 struct {
	P_status string
}) string {
	return Data_Argonaut_Core_Stringify(gopurs_runtime.Apply(Rebox_Data_Argonaut_Encode_2831479053_3689939537(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](Get_Main_encodeRecord3())).V0, func() gopurs_runtime.Value {
		orig := __eta_norm_0_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_446174615f4172676f6e6175745f456e636f6465_1, gopurs_runtime.Str(orig.P_status))
	}()))
}

func Rebox_Data_Argonaut_Encode_2831479053_1714085053(in *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]) *Constructor_Data_Argonaut_Encode_Class_EncodeJson[struct {
	P_error string
}] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Encode_Class_EncodeJson[struct {
		P_error string
	}])(unsafe.Pointer(in))
}

func Rebox_Data_Argonaut_Encode_2831479053_2587460280(in *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]) *Constructor_Data_Argonaut_Encode_Class_EncodeJson[[]GRec_Data_Argonaut_Encode_3274860764] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Encode_Class_EncodeJson[[]struct {
		P_completed bool
		P_id        string
		P_title     string
	}])(unsafe.Pointer(in))
}

func Rebox_Data_Argonaut_Encode_2831479053_2665385182(in *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]) *Constructor_Data_Argonaut_Encode_Class_EncodeJson[GRec_Data_Argonaut_Encode_3274860764] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Encode_Class_EncodeJson[struct {
		P_completed bool
		P_id        string
		P_title     string
	}])(unsafe.Pointer(in))
}

func Rebox_Data_Argonaut_Encode_2831479053_3689939537(in *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]) *Constructor_Data_Argonaut_Encode_Class_EncodeJson[struct {
	P_status string
}] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Encode_Class_EncodeJson[struct {
		P_status string
	}])(unsafe.Pointer(in))
}

func UnboxRec_Data_Argonaut_Encode_3274860764(orig gopurs_runtime.Value) GRec_Data_Argonaut_Encode_3274860764 {
	_ = orig
	clone := struct {
		P_completed bool
		P_id        string
		P_title     string
	}{}
	if orig.Type == gopurs_runtime.TypeRecord3 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData3)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys3 != nil && recordProjection_data.RecordKeys3.K0 == "completed" && recordProjection_data.RecordKeys3.K1 == "id" && recordProjection_data.RecordKeys3.K2 == "title" {
			clone.P_completed = (recordProjection_data.V0.IntVal) != (0)
			clone.P_id = recordProjection_data.V1.StrVal()
			clone.P_title = recordProjection_data.V2.StrVal()
			return clone
		}
	}
	clone.P_completed = (gopurs_runtime.RecordGet(orig, "completed").IntVal) != (0)
	clone.P_id = gopurs_runtime.RecordGet(orig, "id").StrVal()
	clone.P_title = gopurs_runtime.RecordGet(orig, "title").StrVal()
	return clone
}

func BoxRec_Data_Argonaut_Encode_3274860764(orig GRec_Data_Argonaut_Encode_3274860764) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f4172676f6e6175745f456e636f6465_2, gopurs_runtime.Bool(orig.P_completed), gopurs_runtime.Str(orig.P_id), gopurs_runtime.Str(orig.P_title))
}

var GopursRecordKeys_446174615f4172676f6e6175745f456e636f6465_0 = gopurs_runtime.InternRecordKeys1("error")

var GopursRecordKeys_446174615f4172676f6e6175745f456e636f6465_1 = gopurs_runtime.InternRecordKeys1("status")

var GopursRecordKeys_446174615f4172676f6e6175745f456e636f6465_2 = gopurs_runtime.InternRecordKeys3("completed", "id", "title")
