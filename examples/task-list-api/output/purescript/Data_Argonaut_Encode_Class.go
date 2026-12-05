package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Data_Argonaut_Encode_Class_404940582 = struct {
	P_encodeJson gopurs_runtime.Value
}

func Get_Data_Argonaut_Encode_Class_GEncodeJson_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1109317022, UnsafePtr: unsafe.Pointer(Call_Data_Argonaut_Encode_Class_GEncodeJson_dollar_Dict(func() struct {
			P_gEncodeJson gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_gEncodeJson gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "gEncodeJson" {
					clone.P_gEncodeJson = recordProjection_data.V0
					return clone
				}
			}
			clone.P_gEncodeJson = gopurs_runtime.RecordGet(orig, "gEncodeJson")
			return clone
		}()))}
	})
}

func Get_Data_Argonaut_Encode_Class_EncodeJson_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3228574649, UnsafePtr: unsafe.Pointer(Call_Data_Argonaut_Encode_Class_EncodeJson_dollar_Dict(func() struct {
			P_encodeJson gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_encodeJson gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "encodeJson" {
					clone.P_encodeJson = recordProjection_data.V0
					return clone
				}
			}
			clone.P_encodeJson = gopurs_runtime.RecordGet(orig, "encodeJson")
			return clone
		}()))}
	})
}

func Get_Data_Argonaut_Encode_Class_EncodeJson_dollar_Dict__690707485() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3228574649, UnsafePtr: unsafe.Pointer(Rebox_Data_Argonaut_Encode_Class_946498665_2831479053(Call_Data_Argonaut_Encode_Class_EncodeJson_dollar_Dict__690707485(func() struct {
			P_encodeJson gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_encodeJson gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "encodeJson" {
					clone.P_encodeJson = recordProjection_data.V0
					return clone
				}
			}
			clone.P_encodeJson = gopurs_runtime.RecordGet(orig, "encodeJson")
			return clone
		}())))}
	})
}

func Get_Data_Argonaut_Encode_Class_EncodeJson_dollar_Dict__284649693() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3228574649, UnsafePtr: unsafe.Pointer(Rebox_Data_Argonaut_Encode_Class_2086421970_2831479053(Call_Data_Argonaut_Encode_Class_EncodeJson_dollar_Dict__284649693(func() struct {
			P_encodeJson gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_encodeJson gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "encodeJson" {
					clone.P_encodeJson = recordProjection_data.V0
					return clone
				}
			}
			clone.P_encodeJson = gopurs_runtime.RecordGet(orig, "encodeJson")
			return clone
		}())))}
	})
}

var cache_Data_Argonaut_Encode_Class_gEncodeJsonNil gopurs_runtime.Value
var once_Data_Argonaut_Encode_Class_gEncodeJsonNil sync.Once

func Get_Data_Argonaut_Encode_Class_gEncodeJsonNil() gopurs_runtime.Value {
	once_Data_Argonaut_Encode_Class_gEncodeJsonNil.Do(func() {
		cache_Data_Argonaut_Encode_Class_gEncodeJsonNil = gopurs_runtime.Value{Type: 9, IntVal: 1109317022, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Encode_Class_GEncodeJson[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Foreign_Object_empty()
		})}))}
	})
	return cache_Data_Argonaut_Encode_Class_gEncodeJsonNil
}

func Get_Data_Argonaut_Encode_Class_gEncodeJson() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Argonaut_Encode_Class_gEncodeJson(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_GEncodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Data_Argonaut_Encode_Class_encodeRecord() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Data_Argonaut_Encode_Class_encodeRecord)
}

var cache_Data_Argonaut_Encode_Class_encodeJsonJString gopurs_runtime.Value
var once_Data_Argonaut_Encode_Class_encodeJsonJString sync.Once

func Get_Data_Argonaut_Encode_Class_encodeJsonJString() gopurs_runtime.Value {
	once_Data_Argonaut_Encode_Class_encodeJsonJString.Do(func() {
		cache_Data_Argonaut_Encode_Class_encodeJsonJString = gopurs_runtime.Value{Type: 9, IntVal: 3228574649, UnsafePtr: unsafe.Pointer(Rebox_Data_Argonaut_Encode_Class_2086421970_2831479053((&Constructor_Data_Argonaut_Encode_Class_EncodeJson[string]{1, Get_Data_Argonaut_Core_fromString()})))}
	})
	return cache_Data_Argonaut_Encode_Class_encodeJsonJString
}

var cache_Data_Argonaut_Encode_Class_encodeJsonJBoolean gopurs_runtime.Value
var once_Data_Argonaut_Encode_Class_encodeJsonJBoolean sync.Once

func Get_Data_Argonaut_Encode_Class_encodeJsonJBoolean() gopurs_runtime.Value {
	once_Data_Argonaut_Encode_Class_encodeJsonJBoolean.Do(func() {
		cache_Data_Argonaut_Encode_Class_encodeJsonJBoolean = gopurs_runtime.Value{Type: 9, IntVal: 3228574649, UnsafePtr: unsafe.Pointer(Rebox_Data_Argonaut_Encode_Class_946498665_2831479053((&Constructor_Data_Argonaut_Encode_Class_EncodeJson[bool]{1, Get_Data_Argonaut_Core_fromBoolean()})))}
	})
	return cache_Data_Argonaut_Encode_Class_encodeJsonJBoolean
}

func Get_Data_Argonaut_Encode_Class_encodeJson() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Argonaut_Encode_Class_encodeJson(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Data_Argonaut_Encode_Class_encodeJsonArray() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Data_Argonaut_Encode_Class_encodeJsonArray)
}

func Get_Data_Argonaut_Encode_Class_gEncodeJsonCons() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Data_Argonaut_Encode_Class_gEncodeJsonCons)
}

type Constructor_Data_Argonaut_Encode_Class_GEncodeJson[T_row any, T_list any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f004100720067006f006e006100750074005f0045006e0063006f00640065005f0043006c006100730073:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f004100720067006f006e006100750074005f0045006e0063006f00640065005f0043006c006100730073005f00470045006e0063006f00640065004a0073006f006e
func init() {
	gopurs_runtime.RegisterValueDict(1109317022, "Constructor_Data_Argonaut_Encode_Class_GEncodeJson", "gEncodeJson")
}

type Constructor_Data_Argonaut_Encode_Class_EncodeJson[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f004100720067006f006e006100750074005f0045006e0063006f00640065005f0043006c006100730073:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f004100720067006f006e006100750074005f0045006e0063006f00640065005f0043006c006100730073005f0045006e0063006f00640065004a0073006f006e
func init() {
	gopurs_runtime.RegisterValueDict(3228574649, "Constructor_Data_Argonaut_Encode_Class_EncodeJson", "encodeJson")
}

func Call_Data_Argonaut_Encode_Class_GEncodeJson_dollar_Dict(x_0 struct {
	P_gEncodeJson gopurs_runtime.Value
}) *Constructor_Data_Argonaut_Encode_Class_GEncodeJson[gopurs_runtime.Value, gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_GEncodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_446174615f4172676f6e6175745f456e636f64655f436c617373_0, orig.P_gEncodeJson)
	}())
}

func Call_Data_Argonaut_Encode_Class_EncodeJson_dollar_Dict(x_0 GRec_Data_Argonaut_Encode_Class_404940582) *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_446174615f4172676f6e6175745f456e636f64655f436c617373_1, orig.P_encodeJson)
	}())
}

func Call_Data_Argonaut_Encode_Class_EncodeJson_dollar_Dict__690707485(x_0 GRec_Data_Argonaut_Encode_Class_404940582) *Constructor_Data_Argonaut_Encode_Class_EncodeJson[bool] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[bool]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_446174615f4172676f6e6175745f456e636f64655f436c617373_1, orig.P_encodeJson)
	}())
}

func Call_Data_Argonaut_Encode_Class_EncodeJson_dollar_Dict__284649693(x_0 GRec_Data_Argonaut_Encode_Class_404940582) *Constructor_Data_Argonaut_Encode_Class_EncodeJson[string] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[string]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_446174615f4172676f6e6175745f456e636f64655f436c617373_1, orig.P_encodeJson)
	}())
}

func Call_Data_Argonaut_Encode_Class_gEncodeJson(dict_0 *Constructor_Data_Argonaut_Encode_Class_GEncodeJson[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Data_Argonaut_Encode_Class_encodeRecord(dictGEncodeJson_0 gopurs_runtime.Value, _dollar___unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3228574649, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(rec_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return Data_Argonaut_Core_FromObject_nativeWorker(gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictGEncodeJson_0, "gEncodeJson"), rec_2, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil}))
	})}))}
}

func Call_Data_Argonaut_Encode_Class_encodeJson(dict_0 *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Data_Argonaut_Encode_Class_encodeJsonArray(dictEncodeJson_0 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_1_0 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Call_Data_Argonaut_Encode_Class_encodeJson(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](dictEncodeJson_0)))
	return gopurs_runtime.Value{Type: 9, IntVal: 3228574649, UnsafePtr: unsafe.Pointer(Rebox_Data_Argonaut_Encode_Class_1578693355_2831479053((&Constructor_Data_Argonaut_Encode_Class_EncodeJson[[]gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Apply(__local_var_1_0, x_2))
	})})))}
}

func Call_Data_Argonaut_Encode_Class_gEncodeJsonCons(dictEncodeJson_0 gopurs_runtime.Value) gopurs_runtime.Value {
	encodeJson1_1_0 := Call_Data_Argonaut_Encode_Class_encodeJson(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](dictEncodeJson_0))
	return gopurs_runtime.Func3(func(dictGEncodeJson_2 gopurs_runtime.Value, dictIsSymbol_3 gopurs_runtime.Value, _dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1109317022, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Encode_Class_GEncodeJson[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(row_5 gopurs_runtime.Value, v_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictIsSymbol_3, "reflectSymbol"), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil})), gopurs_runtime.Apply(encodeJson1_1_0, gopurs_runtime.Apply2(Get_Record_Unsafe_unsafeGet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictIsSymbol_3, "reflectSymbol"), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil})), row_5))), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictGEncodeJson_2, "gEncodeJson"), row_5, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil}))
		})}))}
	})
}

func Rebox_Data_Argonaut_Encode_Class_1578693355_2831479053(in *Constructor_Data_Argonaut_Encode_Class_EncodeJson[[]gopurs_runtime.Value]) *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_Argonaut_Encode_Class_2086421970_2831479053(in *Constructor_Data_Argonaut_Encode_Class_EncodeJson[string]) *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_Argonaut_Encode_Class_946498665_2831479053(in *Constructor_Data_Argonaut_Encode_Class_EncodeJson[bool]) *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value])(unsafe.Pointer(in))
}

var GopursRecordKeys_446174615f4172676f6e6175745f456e636f64655f436c617373_0 = gopurs_runtime.InternRecordKeys1("gEncodeJson")

var GopursRecordKeys_446174615f4172676f6e6175745f456e636f64655f436c617373_1 = gopurs_runtime.InternRecordKeys1("encodeJson")
