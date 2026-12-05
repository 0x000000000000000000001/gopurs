package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Data_Argonaut_Decode_1341007409 = struct {
	P_completed bool
}

type GRec_Data_Argonaut_Decode_3252125319 = struct {
	P_title string
}

func Get_Data_Argonaut_Decode_fromJsonString() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictDecodeJson_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Argonaut_Decode_fromJsonString(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](dictDecodeJson_0_box))
	})
}

func Get_Data_Argonaut_Decode_fromJsonString__1212469216() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Data_Argonaut_Decode_fromJsonString__1212469216(__eta_norm_0_0_box.StrVal())
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
					orig := _v.V1
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_446174615f4172676f6e6175745f4465636f6465_0, gopurs_runtime.Bool(orig.P_completed))
				}()})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()
	})
}

func Get_Data_Argonaut_Decode_fromJsonString__3395120785() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Data_Argonaut_Decode_fromJsonString__3395120785(__eta_norm_0_0_box.StrVal())
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
					orig := _v.V1
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_446174615f4172676f6e6175745f4465636f6465_1, gopurs_runtime.Str(orig.P_title))
				}()})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()
	})
}

func Call_Data_Argonaut_Decode_fromJsonString(dictDecodeJson_0 *Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]) gopurs_runtime.Value {
	__local_var_1_0 := Call_Data_Argonaut_Decode_Class_decodeJson(dictDecodeJson_0)
	_ = __local_var_1_0
	return gopurs_runtime.Func(func(a_2 gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_1 := Call_Data_Argonaut_Decode_Parser_parseJson(a_2.StrVal())
		_ = __local_var_3_1
		var __t2 gopurs_runtime.Value
		{
			if !__local_var_3_1.V2 {
				__t2 = func() gopurs_runtime.Value {
					_v := __local_var_3_1
					if _v.V2 {
						return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
					}
					return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
				}()
				goto end_branch_2
			}
		}
		{
			if __local_var_3_1.V2 {
				__t2 = gopurs_runtime.Apply(__local_var_1_0, __local_var_3_1.V1)
				goto end_branch_2
			}
		}
		{
			__t2 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_2:
		return __t2
	})
}

func Call_Data_Argonaut_Decode_fromJsonString__1212469216(__eta_norm_0_0 string) struct {
	V0 gopurs_runtime.Value
	V1 GRec_Data_Argonaut_Decode_1341007409
	V2 bool
} {
	__local_var_1_0 := Call_Data_Argonaut_Decode_Parser_parseJson(__eta_norm_0_0)
	_ = __local_var_1_0
	var __t1 struct {
		V0 gopurs_runtime.Value
		V1 struct {
			P_completed bool
		}
		V2 bool
	}
	{
		if !__local_var_1_0.V2 {
			__t1 = func() struct {
				V0 gopurs_runtime.Value
				V1 GRec_Data_Argonaut_Decode_1341007409
				V2 bool
			} { _sv := __local_var_1_0; if _sv.V2 {
				return struct {
					V0 gopurs_runtime.Value
					V1 GRec_Data_Argonaut_Decode_1341007409
					V2 bool
				}{gopurs_runtime.Value{}, func() struct {
					P_completed bool
				} {
					orig := _sv.V1
					_ = orig
					clone := struct {
						P_completed bool
					}{}
					if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
						recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
						if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "completed" {
							clone.P_completed = (recordProjection_data.V0.IntVal) != (0)
							return clone
						}
					}
					clone.P_completed = (gopurs_runtime.RecordGet(orig, "completed").IntVal) != (0)
					return clone
				}(), true}
			}; return struct {
				V0 gopurs_runtime.Value
				V1 GRec_Data_Argonaut_Decode_1341007409
				V2 bool
			}{_sv.V0, struct {
				P_completed bool
			}{}, false} }()
			goto end_branch_1
		}
	}
	{
		if __local_var_1_0.V2 {
			__t1 = func() struct {
				V0 gopurs_runtime.Value
				V1 struct {
					P_completed bool
				}
				V2 bool
			} {
				_v := gopurs_runtime.Apply(Rebox_Data_Argonaut_Decode_1277236813_1067819219(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main_decodeRecord1())).V0, __local_var_1_0.V1)
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct {
						V0 gopurs_runtime.Value
						V1 struct {
							P_completed bool
						}
						V2 bool
					}{V0: gopurs_runtime.Value{}, V1: func() struct {
						P_completed bool
					} {
						orig := (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
						_ = orig
						clone := struct {
							P_completed bool
						}{}
						if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
							recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
							if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "completed" {
								clone.P_completed = (recordProjection_data.V0.IntVal) != (0)
								return clone
							}
						}
						clone.P_completed = (gopurs_runtime.RecordGet(orig, "completed").IntVal) != (0)
						return clone
					}(), V2: true}
				}
				return struct {
					V0 gopurs_runtime.Value
					V1 struct {
						P_completed bool
					}
					V2 bool
				}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: struct {
					P_completed bool
				}{}, V2: false}
			}()
			goto end_branch_1
		}
	}
	{
		__t1 = gopurs_runtime.Fail[struct {
			V0 gopurs_runtime.Value
			V1 struct {
				P_completed bool
			}
			V2 bool
		}]("Failed pattern match")
	}
end_branch_1:
	return __t1
}

func Call_Data_Argonaut_Decode_fromJsonString__3395120785(__eta_norm_0_0 string) struct {
	V0 gopurs_runtime.Value
	V1 GRec_Data_Argonaut_Decode_3252125319
	V2 bool
} {
	__local_var_1_0 := Call_Data_Argonaut_Decode_Parser_parseJson(__eta_norm_0_0)
	_ = __local_var_1_0
	var __t1 struct {
		V0 gopurs_runtime.Value
		V1 struct {
			P_title string
		}
		V2 bool
	}
	{
		if !__local_var_1_0.V2 {
			__t1 = func() struct {
				V0 gopurs_runtime.Value
				V1 GRec_Data_Argonaut_Decode_3252125319
				V2 bool
			} { _sv := __local_var_1_0; if _sv.V2 {
				return struct {
					V0 gopurs_runtime.Value
					V1 GRec_Data_Argonaut_Decode_3252125319
					V2 bool
				}{gopurs_runtime.Value{}, func() struct {
					P_title string
				} {
					orig := _sv.V1
					_ = orig
					clone := struct {
						P_title string
					}{}
					if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
						recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
						if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "title" {
							clone.P_title = recordProjection_data.V0.StrVal()
							return clone
						}
					}
					clone.P_title = gopurs_runtime.RecordGet(orig, "title").StrVal()
					return clone
				}(), true}
			}; return struct {
				V0 gopurs_runtime.Value
				V1 GRec_Data_Argonaut_Decode_3252125319
				V2 bool
			}{_sv.V0, struct {
				P_title string
			}{}, false} }()
			goto end_branch_1
		}
	}
	{
		if __local_var_1_0.V2 {
			__t1 = func() struct {
				V0 gopurs_runtime.Value
				V1 struct {
					P_title string
				}
				V2 bool
			} {
				_v := gopurs_runtime.Apply(Rebox_Data_Argonaut_Decode_1277236813_3300325925(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main_decodeRecord())).V0, __local_var_1_0.V1)
				if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
					return struct {
						V0 gopurs_runtime.Value
						V1 struct {
							P_title string
						}
						V2 bool
					}{V0: gopurs_runtime.Value{}, V1: func() struct {
						P_title string
					} {
						orig := (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0
						_ = orig
						clone := struct {
							P_title string
						}{}
						if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
							recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
							if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "title" {
								clone.P_title = recordProjection_data.V0.StrVal()
								return clone
							}
						}
						clone.P_title = gopurs_runtime.RecordGet(orig, "title").StrVal()
						return clone
					}(), V2: true}
				}
				return struct {
					V0 gopurs_runtime.Value
					V1 struct {
						P_title string
					}
					V2 bool
				}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: struct {
					P_title string
				}{}, V2: false}
			}()
			goto end_branch_1
		}
	}
	{
		__t1 = gopurs_runtime.Fail[struct {
			V0 gopurs_runtime.Value
			V1 struct {
				P_title string
			}
			V2 bool
		}]("Failed pattern match")
	}
end_branch_1:
	return __t1
}

func Rebox_Data_Argonaut_Decode_1277236813_1067819219(in *Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]) *Constructor_Data_Argonaut_Decode_Class_DecodeJson[GRec_Data_Argonaut_Decode_1341007409] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Decode_Class_DecodeJson[struct {
		P_completed bool
	}])(unsafe.Pointer(in))
}

func Rebox_Data_Argonaut_Decode_1277236813_3300325925(in *Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]) *Constructor_Data_Argonaut_Decode_Class_DecodeJson[GRec_Data_Argonaut_Decode_3252125319] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Decode_Class_DecodeJson[struct {
		P_title string
	}])(unsafe.Pointer(in))
}

var GopursRecordKeys_446174615f4172676f6e6175745f4465636f6465_0 = gopurs_runtime.InternRecordKeys1("completed")

var GopursRecordKeys_446174615f4172676f6e6175745f4465636f6465_1 = gopurs_runtime.InternRecordKeys1("title")
