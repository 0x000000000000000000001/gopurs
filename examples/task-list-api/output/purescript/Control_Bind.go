package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Control_Bind_1341007409 = struct {
	P_completed bool
}

type GRec_Control_Bind_3252125319 = struct {
	P_title string
}

type GRec_Control_Bind_997250075 = struct {
	P_Apply0 gopurs_runtime.Value
	P_bind   gopurs_runtime.Value
}

func Get_Control_Bind_Bind_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(Call_Control_Bind_Bind_dollar_Dict(UnboxRec_Control_Bind_997250075(x_0_box)))}
	})
}

func Get_Control_Bind_Discard_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2260728934, UnsafePtr: unsafe.Pointer(Call_Control_Bind_Discard_dollar_Dict(func() struct {
			P_discard gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_discard gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "discard" {
					clone.P_discard = recordProjection_data.V0
					return clone
				}
			}
			clone.P_discard = gopurs_runtime.RecordGet(orig, "discard")
			return clone
		}()))}
	})
}

func Get_Control_Bind_discard() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Bind_discard(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Discard[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Control_Bind_bind() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](dict_0_box))
	})
}

var cache_Control_Bind_discardUnit gopurs_runtime.Value
var once_Control_Bind_discardUnit sync.Once

func Get_Control_Bind_discardUnit() gopurs_runtime.Value {
	once_Control_Bind_discardUnit.Do(func() {
		cache_Control_Bind_discardUnit = gopurs_runtime.Value{Type: 9, IntVal: 2260728934, UnsafePtr: unsafe.Pointer((&Constructor_Control_Bind_Discard[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(dictBind_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordGet(dictBind_0, "bind")
		})}))}
	})
	return cache_Control_Bind_discardUnit
}

func Get_Control_Bind_discard__2784175838() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Bind_discard__2784175838)
}

func Get_Control_Bind_discard__1996532743() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Bind_discard__1996532743)
}

func Get_Control_Bind_discard__1759547399() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Bind_discard__1759547399)
}

func Get_Control_Bind_discard__2191706663() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Bind_discard__2191706663)
}

func Get_Control_Bind_bind__1265085319() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Control_Bind_bind__1265085319(__eta_norm_1_0_box, __eta_norm_0_unused_1_box)
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
					orig := _v.V1
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_436f6e74726f6c5f42696e64_0, gopurs_runtime.Bool(orig.P_completed))
				}()})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()
	})
}

func Get_Control_Bind_bind__1281238806() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Control_Bind_bind__1281238806(__eta_norm_1_0_box, __eta_norm_0_unused_1_box)
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
					orig := _v.V1
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_436f6e74726f6c5f42696e64_1, gopurs_runtime.Str(orig.P_title))
				}()})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()
	})
}

func Get_Control_Bind_bind__2984238339() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Bind_bind__2984238339)
}

func Get_Control_Bind_bind__3987706115() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Bind_bind__3987706115)
}

func Get_Control_Bind_bind__1646111107() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Bind_bind__1646111107)
}

func Get_Control_Bind_bind__4109316707() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Bind_bind__4109316707)
}

func Get_Control_Bind_bind__1532869411() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Bind_bind__1532869411)
}

func Get_Control_Bind_bind__2427622595() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Bind_bind__2427622595)
}

func Get_Control_Bind_bind__3135657434() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Bind_bind__3135657434)
}

func Get_Control_Bind_bind__3628299482() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Bind_bind__3628299482)
}

func Get_Control_Bind_bind__3918566810() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Bind_bind__3918566810)
}

func Get_Control_Bind_bindFlipped() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dictBind_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Bind_bindFlipped(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](dictBind_0_box), b_1_box, a_2_box)
	})
}

func Get_Control_Bind_bindFlipped__2373983747() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Bind_bindFlipped__2373983747)
}

func Get_Control_Bind_bindFlipped__900387395() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Bind_bindFlipped__900387395)
}

func Get_Control_Bind_composeKleisli() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(dictBind_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value, g_2_box gopurs_runtime.Value, a_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Bind_composeKleisli(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](dictBind_0_box), f_1_box, g_2_box, a_3_box)
	})
}

func Get_Control_Bind_composeKleisli__1130792666() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, g_unused_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Control_Bind_composeKleisli__1130792666(f_unused_0_box, g_unused_1_box, a_2_box.StrVal())
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
					orig := _v.V1
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_436f6e74726f6c5f42696e64_0, gopurs_runtime.Bool(orig.P_completed))
				}()})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()
	})
}

func Get_Control_Bind_composeKleisli__1949695915() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(f_unused_0_box gopurs_runtime.Value, g_unused_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Control_Bind_composeKleisli__1949695915(f_unused_0_box, g_unused_1_box, a_2_box.StrVal())
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
					orig := _v.V1
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_436f6e74726f6c5f42696e64_1, gopurs_runtime.Str(orig.P_title))
				}()})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()
	})
}

type Constructor_Control_Bind_Bind[T_m any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f00420069006e0064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f00420069006e0064005f00420069006e0064
func init() {
	gopurs_runtime.RegisterValueDict(4032919565, "Constructor_Control_Bind_Bind", "Apply0", "bind")
}

type Constructor_Control_Bind_Discard[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f00420069006e0064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f00420069006e0064005f0044006900730063006100720064
func init() {
	gopurs_runtime.RegisterValueDict(2260728934, "Constructor_Control_Bind_Discard", "discard")
}

func Call_Control_Bind_Bind_dollar_Dict(x_0 GRec_Control_Bind_997250075) *Constructor_Control_Bind_Bind[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](BoxRec_Control_Bind_997250075(x_0))
}

func Call_Control_Bind_Discard_dollar_Dict(x_0 struct {
	P_discard gopurs_runtime.Value
}) *Constructor_Control_Bind_Discard[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Discard[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_436f6e74726f6c5f42696e64_2, orig.P_discard)
	}())
}

func Call_Control_Bind_discard(dict_0 *Constructor_Control_Bind_Discard[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Control_Bind_bind(dict_0 *Constructor_Control_Bind_Bind[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V1
}

func Call_Control_Bind_discard__2784175838(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_Aff_bindAff()).V1, __eta_norm_1_0, __eta_norm_0_1)
}

func Call_Control_Bind_discard__1996532743(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1, __eta_norm_1_0, __eta_norm_0_1)
}

func Call_Control_Bind_discard__1759547399(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1, __eta_norm_1_0, __eta_norm_0_1)
}

func Call_Control_Bind_discard__2191706663(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1, __eta_norm_1_0, __eta_norm_0_1)
}

func Call_Control_Bind_bind__1265085319(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_unused_1 gopurs_runtime.Value) struct {
	V0 gopurs_runtime.Value
	V1 GRec_Control_Bind_1341007409
	V2 bool
} {
	return func() struct {
		V0 gopurs_runtime.Value
		V1 struct {
			P_completed bool
		}
		V2 bool
	} {
		_v := gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Get_Data_Either_bindEither(), "bind"), __eta_norm_1_0, gopurs_runtime.Apply(Get_Data_Argonaut_Decode_Class_decodeJson(), gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main_decodeRecord1()))}))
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
}

func Call_Control_Bind_bind__1281238806(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_unused_1 gopurs_runtime.Value) struct {
	V0 gopurs_runtime.Value
	V1 GRec_Control_Bind_3252125319
	V2 bool
} {
	return func() struct {
		V0 gopurs_runtime.Value
		V1 struct {
			P_title string
		}
		V2 bool
	} {
		_v := gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Get_Data_Either_bindEither(), "bind"), __eta_norm_1_0, gopurs_runtime.Apply(Get_Data_Argonaut_Decode_Class_decodeJson(), gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main_decodeRecord()))}))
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
}

func Call_Control_Bind_bind__2984238339(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_Aff_bindAff()).V1, __eta_norm_1_0, __eta_norm_0_1)
}

func Call_Control_Bind_bind__3987706115(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_Aff_bindAff()).V1, __eta_norm_1_0, __eta_norm_0_1)
}

func Call_Control_Bind_bind__1646111107(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_Aff_bindAff()).V1, __eta_norm_1_0, __eta_norm_0_1)
}

func Call_Control_Bind_bind__4109316707(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_Aff_bindAff()).V1, __eta_norm_1_0, __eta_norm_0_1)
}

func Call_Control_Bind_bind__1532869411(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_Aff_bindAff()).V1, __eta_norm_1_0, __eta_norm_0_1)
}

func Call_Control_Bind_bind__2427622595(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_Aff_bindAff()).V1, __eta_norm_1_0, __eta_norm_0_1)
}

func Call_Control_Bind_bind__3135657434(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1, __eta_norm_1_0, __eta_norm_0_1)
}

func Call_Control_Bind_bind__3628299482(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1, __eta_norm_1_0, __eta_norm_0_1)
}

func Call_Control_Bind_bind__3918566810(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1, __eta_norm_1_0, __eta_norm_0_1)
}

func Call_Control_Bind_bindFlipped(dictBind_0 *Constructor_Control_Bind_Bind[gopurs_runtime.Value], b_1 gopurs_runtime.Value, a_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dictBind_0.V1, a_2, b_1)
}

func Call_Control_Bind_bindFlipped__2373983747(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_Aff_bindAff()).V1, __eta_norm_0_1, __eta_norm_1_0)
}

func Call_Control_Bind_bindFlipped__900387395(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_Aff_bindAff()).V1, __eta_norm_0_1, __eta_norm_1_0)
}

func Call_Control_Bind_composeKleisli(dictBind_0 *Constructor_Control_Bind_Bind[gopurs_runtime.Value], f_1 gopurs_runtime.Value, g_2 gopurs_runtime.Value, a_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dictBind_0.V1, gopurs_runtime.Apply(f_1, a_3), g_2)
}

func Call_Control_Bind_composeKleisli__1130792666(f_unused_0 gopurs_runtime.Value, g_unused_1 gopurs_runtime.Value, a_2 string) struct {
	V0 gopurs_runtime.Value
	V1 GRec_Control_Bind_1341007409
	V2 bool
} {
	return func() struct {
		V0 gopurs_runtime.Value
		V1 struct {
			P_completed bool
		}
		V2 bool
	} {
		_v := gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Get_Data_Either_bindEither(), "bind"), gopurs_runtime.Apply(Get_Data_Argonaut_Decode_Parser_parseJson(), gopurs_runtime.Str(a_2)), gopurs_runtime.Apply(Get_Data_Argonaut_Decode_Class_decodeJson(), gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main_decodeRecord1()))}))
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
}

func Call_Control_Bind_composeKleisli__1949695915(f_unused_0 gopurs_runtime.Value, g_unused_1 gopurs_runtime.Value, a_2 string) struct {
	V0 gopurs_runtime.Value
	V1 GRec_Control_Bind_3252125319
	V2 bool
} {
	return func() struct {
		V0 gopurs_runtime.Value
		V1 struct {
			P_title string
		}
		V2 bool
	} {
		_v := gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Get_Data_Either_bindEither(), "bind"), gopurs_runtime.Apply(Get_Data_Argonaut_Decode_Parser_parseJson(), gopurs_runtime.Str(a_2)), gopurs_runtime.Apply(Get_Data_Argonaut_Decode_Class_decodeJson(), gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main_decodeRecord()))}))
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
}

func Rebox_Control_Bind_1277236813_1067819219(in *Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]) *Constructor_Data_Argonaut_Decode_Class_DecodeJson[GRec_Control_Bind_1341007409] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Decode_Class_DecodeJson[struct {
		P_completed bool
	}])(unsafe.Pointer(in))
}

func Rebox_Control_Bind_1277236813_3300325925(in *Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]) *Constructor_Data_Argonaut_Decode_Class_DecodeJson[GRec_Control_Bind_3252125319] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Decode_Class_DecodeJson[struct {
		P_title string
	}])(unsafe.Pointer(in))
}

func UnboxRec_Control_Bind_997250075(orig gopurs_runtime.Value) GRec_Control_Bind_997250075 {
	_ = orig
	clone := struct {
		P_Apply0 gopurs_runtime.Value
		P_bind   gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "Apply0" && recordProjection_keys.K1 == "bind" {
			clone.P_Apply0 = recordProjection_value0
			clone.P_bind = recordProjection_value1
			return clone
		}
	}
	clone.P_Apply0 = gopurs_runtime.RecordGet(orig, "Apply0")
	clone.P_bind = gopurs_runtime.RecordGet(orig, "bind")
	return clone
}

func BoxRec_Control_Bind_997250075(orig GRec_Control_Bind_997250075) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f42696e64_3, orig.P_Apply0, orig.P_bind)
}

func Get_Control_Bind_arrayBind() gopurs_runtime.Value {
	return _Gopurs_Control_Bind_ArrayBind
}

var GopursRecordKeys_436f6e74726f6c5f42696e64_0 = gopurs_runtime.InternRecordKeys1("completed")

var GopursRecordKeys_436f6e74726f6c5f42696e64_1 = gopurs_runtime.InternRecordKeys1("title")

var GopursRecordKeys_436f6e74726f6c5f42696e64_2 = gopurs_runtime.InternRecordKeys1("discard")

var GopursRecordKeys_436f6e74726f6c5f42696e64_3 = gopurs_runtime.InternRecordKeys2("Apply0", "bind")
