package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_161955699 = struct {
	P_tail int64
}

type GRec_Main_1914836579 = struct {
	P_a int64
	P_b int64
	P_c int64
}

type GRec_Main_3800375352 = struct {
	P_a int64
	P_b struct {
		V0 int64
		V1 bool
	}
}

type GRec_Main_617181510 = struct {
	P_head int64
	P_tail int64
}

func Get_Main__dollar_cse_2() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main__dollar_cse_2)
}

var cache_Main__dollar_cse_3 gopurs_runtime.Value
var once_Main__dollar_cse_3 sync.Once

func Get_Main__dollar_cse_3() gopurs_runtime.Value {
	once_Main__dollar_cse_3.Do(func() {
		cache_Main__dollar_cse_3 = gopurs_runtime.Apply(Get_Data_Eq_eqRec(), gopurs_runtime.Value{})
	})
	return cache_Main__dollar_cse_3
}

func Get_Main__dollar_cse_18() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main__dollar_cse_18)
}

var cache_Main__dollar_cse_20 gopurs_runtime.Value
var once_Main__dollar_cse_20 sync.Once

func Get_Main__dollar_cse_20() gopurs_runtime.Value {
	once_Main__dollar_cse_20.Do(func() {
		cache_Main__dollar_cse_20 = gopurs_runtime.Apply2(Get_Data_Show_showRecord(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main__dollar_cse_20
}

func Get_Main_Probe() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_Probe(x_0_box.IntVal))
	})
}

var cache_Main_calls gopurs_runtime.Value
var once_Main_calls sync.Once

func Get_Main_calls() gopurs_runtime.Value {
	once_Main_calls.Do(func() {
		cache_Main_calls = gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.IntArray([]int64{})))
	})
	return cache_Main_calls
}

func Get_Main_observe() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_observe(value_0_box.IntVal))
	})
}

var cache_Main_decodeProbe gopurs_runtime.Value
var once_Main_decodeProbe sync.Once

func Get_Main_decodeProbe() gopurs_runtime.Value {
	once_Main_decodeProbe.Do(func() {
		cache_Main_decodeProbe = gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(Rebox_Main_1405234230_1277236813((&Constructor_Data_Argonaut_Decode_Class_DecodeJson[int64]{1, gopurs_runtime.Func(func(json_0 gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_1_0 := gopurs_runtime.Apply(Rebox_Main_1277236813_1405234230(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt())).V0, json_0)
			_ = __local_var_1_0
			var __t5 gopurs_runtime.Value
			{
				if __local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 3711209382 {
					__local_var_2_1 := (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0
					__t5 = gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: __local_var_2_1}))}
					goto end_branch_5
				}
			}
			{
				if __local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 2465973597 {
					__local_var_2_2 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0.IntVal
					observed_5_3 := Call_Main_observe(__local_var_2_2)
					_ = observed_5_3
					var __t4 gopurs_runtime.Value
					{
						if (observed_5_3) < (int64(0)) {
							__t4 = gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "negative probe"}))}}))}
							goto end_branch_4
						}
					}
					{
						__t4 = gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Int(observed_5_3)}))}
					}
				end_branch_4:
					__t5 = __t4
					goto end_branch_5
				}
			}
			{
				__t5 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_5:
			return __t5
		})})))}
	})
	return cache_Main_decodeProbe
}

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main_decodeProbe()))})
	})
	return cache_Main__dollar_dict_0
}

var cache_Main__dollar_cse_81 gopurs_runtime.Value
var once_Main__dollar_cse_81 sync.Once

func Get_Main__dollar_cse_81() gopurs_runtime.Value {
	once_Main__dollar_cse_81.Do(func() {
		cache_Main__dollar_cse_81 = gopurs_runtime.Apply(Get_Data_Argonaut_Decode_Class_gDecodeJsonCons(), Get_Main___cached_dict_0())
	})
	return cache_Main__dollar_cse_81
}

var cache_Main__dollar_dict_1 gopurs_runtime.Value
var once_Main__dollar_dict_1 sync.Once

func Get_Main__dollar_dict_1() gopurs_runtime.Value {
	once_Main__dollar_dict_1.Do(func() {
		cache_Main__dollar_dict_1 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("c", 1)
		})}))}
	})
	return cache_Main__dollar_dict_1
}

var cache_Main__dollar_dict_3 gopurs_runtime.Value
var once_Main__dollar_dict_3 sync.Once

func Get_Main__dollar_dict_3() gopurs_runtime.Value {
	once_Main__dollar_dict_3.Do(func() {
		cache_Main__dollar_dict_3 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("b", 1)
		})}))}
	})
	return cache_Main__dollar_dict_3
}

var cache_Main__dollar_dict_5 gopurs_runtime.Value
var once_Main__dollar_dict_5 sync.Once

func Get_Main__dollar_dict_5() gopurs_runtime.Value {
	once_Main__dollar_dict_5.Do(func() {
		cache_Main__dollar_dict_5 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("a", 1)
		})}))}
	})
	return cache_Main__dollar_dict_5
}

var cache_Main__dollar_cse_21 gopurs_runtime.Value
var once_Main__dollar_cse_21 sync.Once

func Get_Main__dollar_cse_21() gopurs_runtime.Value {
	once_Main__dollar_cse_21.Do(func() {
		cache_Main__dollar_cse_21 = gopurs_runtime.Apply(Get_Data_Show_showRecordFieldsCons(), gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))})
	})
	return cache_Main__dollar_cse_21
}

var cache_Main__dollar_dict_8 gopurs_runtime.Value
var once_Main__dollar_dict_8 sync.Once

func Get_Main__dollar_dict_8() gopurs_runtime.Value {
	once_Main__dollar_dict_8.Do(func() {
		cache_Main__dollar_dict_8 = Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))})
	})
	return cache_Main__dollar_dict_8
}

var cache_Main__dollar_cse_51 gopurs_runtime.Value
var once_Main__dollar_cse_51 sync.Once

func Get_Main__dollar_cse_51() gopurs_runtime.Value {
	once_Main__dollar_cse_51.Do(func() {
		cache_Main__dollar_cse_51 = gopurs_runtime.Apply(Get_Data_Argonaut_Decode_Class_gDecodeJsonCons(), Get_Main___cached_dict_1())
	})
	return cache_Main__dollar_cse_51
}

var cache_Main__dollar_dict_9 gopurs_runtime.Value
var once_Main__dollar_dict_9 sync.Once

func Get_Main__dollar_dict_9() gopurs_runtime.Value {
	once_Main__dollar_dict_9.Do(func() {
		cache_Main__dollar_dict_9 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("head", 4)
		})}))}
	})
	return cache_Main__dollar_dict_9
}

var cache_Main_sharedTail gopurs_runtime.Value
var once_Main_sharedTail sync.Once

func Get_Main_sharedTail() gopurs_runtime.Value {
	once_Main_sharedTail.Do(func() {
		cache_Main_sharedTail = func() gopurs_runtime.Value {
			orig := struct {
				P_tail int64
			}{int64(41)}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_tail))
		}()
	})
	return cache_Main_sharedTail
}

func Get_Main_tailResult() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_unused0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_tailResult(_unused0_0_box)
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
					orig := _v.V1
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_tail))
				}()})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()
	})
}

var cache_Main_customTailDecoder gopurs_runtime.Value
var once_Main_customTailDecoder sync.Once

func Get_Main_customTailDecoder() gopurs_runtime.Value {
	once_Main_customTailDecoder.Do(func() {
		cache_Main_customTailDecoder = gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(value_0 gopurs_runtime.Value, _unused0_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return func() gopurs_runtime.Value {
				_v := Call_Main_tailResult(gopurs_runtime.Value{})
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
						orig := _v.V1
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_tail))
					}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
		})}))}
	})
	return cache_Main_customTailDecoder
}

var cache_Main__dollar_cse_99 gopurs_runtime.Value
var once_Main__dollar_cse_99 sync.Once

func Get_Main__dollar_cse_99() gopurs_runtime.Value {
	once_Main__dollar_cse_99.Do(func() {
		cache_Main__dollar_cse_99 = Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_2(), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main_customTailDecoder()))}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_9()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main__dollar_cse_99
}

func Call_Main_eqProbe___eq(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) bool {
	return (_dollar_x_0.IntVal) == (_dollar_y_1.IntVal)
}

var cache_Main_eqProbe gopurs_runtime.Value
var once_Main_eqProbe sync.Once

func Get_Main_eqProbe() gopurs_runtime.Value {
	once_Main_eqProbe.Do(func() {
		cache_Main_eqProbe = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqProbe___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqProbe
}

func Call_Main__dollar_dict_15___eq(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) bool {
	{
		if _dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 3711209382 {
			var __t_and_70 bool = false
			if _dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 3711209382 {
				var __t69 bool
				var __t_sw_69_0 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0
				if __t_sw_69_0.Type == 9 {
					switch __t_sw_69_0.IntVal {
					case 2887704423:
						var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_1
						__t69 = (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V0))
						goto end_branch_69
					case 2101242581:
						var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_3
						var __t_and_5 bool = false
						if __t_tag_3.Type == 9 && __t_tag_3.IntVal == 2101242581 {
							var __t_tag_4 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V0)
							_ = __t_tag_4
							__t_and_5 = (uint32(__t_tag_4.IntVal) == 902936544)
						}
						__t69 = __t_and_5
						goto end_branch_69
					case 1044667600:
						var __t_tag_7 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_7
						var __t_and_25 bool = false
						if __t_tag_7.Type == 9 && __t_tag_7.IntVal == 1044667600 {
							var __t_and_24 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t23 bool
								var __t_sw_23_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_23_0.Type == 9 {
									switch __t_sw_23_0.IntVal {
									case 2887704423:
										var __t_tag_9 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_9
										__t23 = (__t_tag_9.Type == 9 && __t_tag_9.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_23
									case 2101242581:
										var __t_tag_11 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_11
										var __t_and_13 bool = false
										if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 2101242581 {
											var __t_tag_12 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_12
											__t_and_13 = (uint32(__t_tag_12.IntVal) == 902936544)
										}
										__t23 = __t_and_13
										goto end_branch_23
									case 1044667600:
										var __t_tag_15 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_15
										__t23 = (__t_tag_15.Type == 9 && __t_tag_15.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									case 1896025177:
										var __t_tag_17 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_17
										__t23 = (__t_tag_17.Type == 9 && __t_tag_17.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									case 2718035288:
										var __t_tag_19 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_19
										__t23 = (__t_tag_19.Type == 9 && __t_tag_19.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									}
								}
								{
									var __t_tag_20 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_20
									var __t_and_22 bool = false
									if __t_tag_20.Type == 9 && __t_tag_20.IntVal == 3199441748 {
										var __t_tag_21 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_21
										__t_and_22 = (__t_tag_21.Type == 9 && __t_tag_21.IntVal == 3199441748)
									}
									__t23 = __t_and_22
								}
							end_branch_23:
								__t_and_24 = __t23
							}
							__t_and_25 = __t_and_24
						}
						__t69 = __t_and_25
						goto end_branch_69
					case 1896025177:
						var __t_tag_27 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_27
						var __t_and_45 bool = false
						if __t_tag_27.Type == 9 && __t_tag_27.IntVal == 1896025177 {
							var __t_and_44 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t43 bool
								var __t_sw_43_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_43_0.Type == 9 {
									switch __t_sw_43_0.IntVal {
									case 2887704423:
										var __t_tag_29 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_29
										__t43 = (__t_tag_29.Type == 9 && __t_tag_29.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_43
									case 2101242581:
										var __t_tag_31 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_31
										var __t_and_33 bool = false
										if __t_tag_31.Type == 9 && __t_tag_31.IntVal == 2101242581 {
											var __t_tag_32 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_32
											__t_and_33 = (uint32(__t_tag_32.IntVal) == 902936544)
										}
										__t43 = __t_and_33
										goto end_branch_43
									case 1044667600:
										var __t_tag_35 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_35
										__t43 = (__t_tag_35.Type == 9 && __t_tag_35.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									case 1896025177:
										var __t_tag_37 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_37
										__t43 = (__t_tag_37.Type == 9 && __t_tag_37.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									case 2718035288:
										var __t_tag_39 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_39
										__t43 = (__t_tag_39.Type == 9 && __t_tag_39.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									}
								}
								{
									var __t_tag_40 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_40
									var __t_and_42 bool = false
									if __t_tag_40.Type == 9 && __t_tag_40.IntVal == 3199441748 {
										var __t_tag_41 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_41
										__t_and_42 = (__t_tag_41.Type == 9 && __t_tag_41.IntVal == 3199441748)
									}
									__t43 = __t_and_42
								}
							end_branch_43:
								__t_and_44 = __t43
							}
							__t_and_45 = __t_and_44
						}
						__t69 = __t_and_45
						goto end_branch_69
					case 2718035288:
						var __t_tag_47 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_47
						var __t_and_65 bool = false
						if __t_tag_47.Type == 9 && __t_tag_47.IntVal == 2718035288 {
							var __t_and_64 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t63 bool
								var __t_sw_63_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_63_0.Type == 9 {
									switch __t_sw_63_0.IntVal {
									case 2887704423:
										var __t_tag_49 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_49
										__t63 = (__t_tag_49.Type == 9 && __t_tag_49.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_63
									case 2101242581:
										var __t_tag_51 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_51
										var __t_and_53 bool = false
										if __t_tag_51.Type == 9 && __t_tag_51.IntVal == 2101242581 {
											var __t_tag_52 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_52
											__t_and_53 = (uint32(__t_tag_52.IntVal) == 902936544)
										}
										__t63 = __t_and_53
										goto end_branch_63
									case 1044667600:
										var __t_tag_55 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_55
										__t63 = (__t_tag_55.Type == 9 && __t_tag_55.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									case 1896025177:
										var __t_tag_57 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_57
										__t63 = (__t_tag_57.Type == 9 && __t_tag_57.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									case 2718035288:
										var __t_tag_59 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_59
										__t63 = (__t_tag_59.Type == 9 && __t_tag_59.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									}
								}
								{
									var __t_tag_60 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_60
									var __t_and_62 bool = false
									if __t_tag_60.Type == 9 && __t_tag_60.IntVal == 3199441748 {
										var __t_tag_61 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_61
										__t_and_62 = (__t_tag_61.Type == 9 && __t_tag_61.IntVal == 3199441748)
									}
									__t63 = __t_and_62
								}
							end_branch_63:
								__t_and_64 = __t63
							}
							__t_and_65 = __t_and_64
						}
						__t69 = __t_and_65
						goto end_branch_69
					}
				}
				{
					var __t_tag_66 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0
					_ = __t_tag_66
					var __t_and_68 bool = false
					if __t_tag_66.Type == 9 && __t_tag_66.IntVal == 3199441748 {
						var __t_tag_67 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_67
						__t_and_68 = (__t_tag_67.Type == 9 && __t_tag_67.IntVal == 3199441748)
					}
					__t69 = __t_and_68
				}
			end_branch_69:
				__t_and_70 = __t69
			}
			return __t_and_70
		}
	}
	{
		return (_dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 2465973597) && ((_dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 2465973597) && (((gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0, "a").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0, "a").IntVal)) && (((gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0, "b").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0, "b").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0, "c").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0, "c").IntVal)))))
	}
}

var cache_Main__dollar_dict_15 gopurs_runtime.Value
var once_Main__dollar_dict_15 sync.Once

func Get_Main__dollar_dict_15() gopurs_runtime.Value {
	once_Main__dollar_dict_15.Do(func() {
		cache_Main__dollar_dict_15 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_dict_15___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_dict_15
}

var cache_Main_showProbe gopurs_runtime.Value
var once_Main_showProbe sync.Once

func Get_Main_showProbe() gopurs_runtime.Value {
	once_Main_showProbe.Do(func() {
		cache_Main_showProbe = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}
	})
	return cache_Main_showProbe
}

var cache_Main__dollar_dict_20 gopurs_runtime.Value
var once_Main__dollar_dict_20 sync.Once

func Get_Main__dollar_dict_20() gopurs_runtime.Value {
	once_Main__dollar_dict_20.Do(func() {
		cache_Main__dollar_dict_20 = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Show_Show[struct {
				P_a int64
				P_b int64
				P_c int64
			}] = Rebox_Main_1386611502_3257278402(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_3()))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_clause0_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if _dollar_clause0_1.Type == 9 && _dollar_clause0_1.IntVal == 3711209382 {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_clause0_1.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_1
					}
				}
				{
					if _dollar_clause0_1.Type == 9 && _dollar_clause0_1.IntVal == 2465973597 {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_0_0.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_clause0_1.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_1
					}
				}
				{
					__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_1:
				return __t1
			})}))}
		}()
	})
	return cache_Main__dollar_dict_20
}

var cache_Main__dollar_dict_21 gopurs_runtime.Value
var once_Main__dollar_dict_21 sync.Once

func Get_Main__dollar_dict_21() gopurs_runtime.Value {
	once_Main__dollar_dict_21.Do(func() {
		cache_Main__dollar_dict_21 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main__dollar_dict_21
}

var cache_Main__dollar_dict_22 gopurs_runtime.Value
var once_Main__dollar_dict_22 sync.Once

func Get_Main__dollar_dict_22() gopurs_runtime.Value {
	once_Main__dollar_dict_22.Do(func() {
		cache_Main__dollar_dict_22 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1469227923_1386611502((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())})))}
	})
	return cache_Main__dollar_dict_22
}

func Call_Main__dollar_dict_27___eq(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) bool {
	{
		if _dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 3711209382 {
			var __t_and_70 bool = false
			if _dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 3711209382 {
				var __t69 bool
				var __t_sw_69_0 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0
				if __t_sw_69_0.Type == 9 {
					switch __t_sw_69_0.IntVal {
					case 2887704423:
						var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_1
						__t69 = (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V0))
						goto end_branch_69
					case 2101242581:
						var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_3
						var __t_and_5 bool = false
						if __t_tag_3.Type == 9 && __t_tag_3.IntVal == 2101242581 {
							var __t_tag_4 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V0)
							_ = __t_tag_4
							__t_and_5 = (uint32(__t_tag_4.IntVal) == 902936544)
						}
						__t69 = __t_and_5
						goto end_branch_69
					case 1044667600:
						var __t_tag_7 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_7
						var __t_and_25 bool = false
						if __t_tag_7.Type == 9 && __t_tag_7.IntVal == 1044667600 {
							var __t_and_24 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t23 bool
								var __t_sw_23_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_23_0.Type == 9 {
									switch __t_sw_23_0.IntVal {
									case 2887704423:
										var __t_tag_9 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_9
										__t23 = (__t_tag_9.Type == 9 && __t_tag_9.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_23
									case 2101242581:
										var __t_tag_11 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_11
										var __t_and_13 bool = false
										if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 2101242581 {
											var __t_tag_12 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_12
											__t_and_13 = (uint32(__t_tag_12.IntVal) == 902936544)
										}
										__t23 = __t_and_13
										goto end_branch_23
									case 1044667600:
										var __t_tag_15 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_15
										__t23 = (__t_tag_15.Type == 9 && __t_tag_15.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									case 1896025177:
										var __t_tag_17 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_17
										__t23 = (__t_tag_17.Type == 9 && __t_tag_17.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									case 2718035288:
										var __t_tag_19 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_19
										__t23 = (__t_tag_19.Type == 9 && __t_tag_19.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									}
								}
								{
									var __t_tag_20 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_20
									var __t_and_22 bool = false
									if __t_tag_20.Type == 9 && __t_tag_20.IntVal == 3199441748 {
										var __t_tag_21 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_21
										__t_and_22 = (__t_tag_21.Type == 9 && __t_tag_21.IntVal == 3199441748)
									}
									__t23 = __t_and_22
								}
							end_branch_23:
								__t_and_24 = __t23
							}
							__t_and_25 = __t_and_24
						}
						__t69 = __t_and_25
						goto end_branch_69
					case 1896025177:
						var __t_tag_27 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_27
						var __t_and_45 bool = false
						if __t_tag_27.Type == 9 && __t_tag_27.IntVal == 1896025177 {
							var __t_and_44 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t43 bool
								var __t_sw_43_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_43_0.Type == 9 {
									switch __t_sw_43_0.IntVal {
									case 2887704423:
										var __t_tag_29 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_29
										__t43 = (__t_tag_29.Type == 9 && __t_tag_29.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_43
									case 2101242581:
										var __t_tag_31 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_31
										var __t_and_33 bool = false
										if __t_tag_31.Type == 9 && __t_tag_31.IntVal == 2101242581 {
											var __t_tag_32 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_32
											__t_and_33 = (uint32(__t_tag_32.IntVal) == 902936544)
										}
										__t43 = __t_and_33
										goto end_branch_43
									case 1044667600:
										var __t_tag_35 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_35
										__t43 = (__t_tag_35.Type == 9 && __t_tag_35.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									case 1896025177:
										var __t_tag_37 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_37
										__t43 = (__t_tag_37.Type == 9 && __t_tag_37.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									case 2718035288:
										var __t_tag_39 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_39
										__t43 = (__t_tag_39.Type == 9 && __t_tag_39.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									}
								}
								{
									var __t_tag_40 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_40
									var __t_and_42 bool = false
									if __t_tag_40.Type == 9 && __t_tag_40.IntVal == 3199441748 {
										var __t_tag_41 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_41
										__t_and_42 = (__t_tag_41.Type == 9 && __t_tag_41.IntVal == 3199441748)
									}
									__t43 = __t_and_42
								}
							end_branch_43:
								__t_and_44 = __t43
							}
							__t_and_45 = __t_and_44
						}
						__t69 = __t_and_45
						goto end_branch_69
					case 2718035288:
						var __t_tag_47 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_47
						var __t_and_65 bool = false
						if __t_tag_47.Type == 9 && __t_tag_47.IntVal == 2718035288 {
							var __t_and_64 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t63 bool
								var __t_sw_63_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_63_0.Type == 9 {
									switch __t_sw_63_0.IntVal {
									case 2887704423:
										var __t_tag_49 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_49
										__t63 = (__t_tag_49.Type == 9 && __t_tag_49.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_63
									case 2101242581:
										var __t_tag_51 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_51
										var __t_and_53 bool = false
										if __t_tag_51.Type == 9 && __t_tag_51.IntVal == 2101242581 {
											var __t_tag_52 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_52
											__t_and_53 = (uint32(__t_tag_52.IntVal) == 902936544)
										}
										__t63 = __t_and_53
										goto end_branch_63
									case 1044667600:
										var __t_tag_55 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_55
										__t63 = (__t_tag_55.Type == 9 && __t_tag_55.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									case 1896025177:
										var __t_tag_57 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_57
										__t63 = (__t_tag_57.Type == 9 && __t_tag_57.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									case 2718035288:
										var __t_tag_59 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_59
										__t63 = (__t_tag_59.Type == 9 && __t_tag_59.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									}
								}
								{
									var __t_tag_60 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_60
									var __t_and_62 bool = false
									if __t_tag_60.Type == 9 && __t_tag_60.IntVal == 3199441748 {
										var __t_tag_61 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_61
										__t_and_62 = (__t_tag_61.Type == 9 && __t_tag_61.IntVal == 3199441748)
									}
									__t63 = __t_and_62
								}
							end_branch_63:
								__t_and_64 = __t63
							}
							__t_and_65 = __t_and_64
						}
						__t69 = __t_and_65
						goto end_branch_69
					}
				}
				{
					var __t_tag_66 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0
					_ = __t_tag_66
					var __t_and_68 bool = false
					if __t_tag_66.Type == 9 && __t_tag_66.IntVal == 3199441748 {
						var __t_tag_67 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_67
						__t_and_68 = (__t_tag_67.Type == 9 && __t_tag_67.IntVal == 3199441748)
					}
					__t69 = __t_and_68
				}
			end_branch_69:
				__t_and_70 = __t69
			}
			return __t_and_70
		}
	}
	{
		var __t_and_79 bool = false
		if _dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 2465973597 {
			var __t_and_78 bool = false
			if _dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 2465973597 {
				var __t_and_77 bool = false
				if (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0, "a").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0, "a").IntVal) {
					var __t76 bool
					{
						var __t_tag_71 gopurs_runtime.Value = gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0, "b")
						_ = __t_tag_71
						if __t_tag_71.Type == 9 && __t_tag_71.IntVal == 930809136 && __t_tag_71.UnsafePtr == nil {
							var __t_tag_72 gopurs_runtime.Value = gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0, "b")
							_ = __t_tag_72
							__t76 = (__t_tag_72.Type == 9 && __t_tag_72.IntVal == 930809136 && __t_tag_72.UnsafePtr == nil)
							goto end_branch_76
						}
					}
					{
						var __t_tag_73 gopurs_runtime.Value = gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0, "b")
						_ = __t_tag_73
						var __t_and_75 bool = false
						if __t_tag_73.Type == 9 && __t_tag_73.IntVal == 930809136 && __t_tag_73.UnsafePtr != nil {
							var __t_tag_74 gopurs_runtime.Value = gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0, "b")
							_ = __t_tag_74
							__t_and_75 = (__t_tag_74.Type == 9 && __t_tag_74.IntVal == 930809136 && __t_tag_74.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0, "b").UnsafePtr).V0.IntVal) == ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0, "b").UnsafePtr).V0.IntVal))
						}
						__t76 = __t_and_75
					}
				end_branch_76:
					__t_and_77 = __t76
				}
				__t_and_78 = __t_and_77
			}
			__t_and_79 = __t_and_78
		}
		return __t_and_79
	}
}

var cache_Main__dollar_dict_27 gopurs_runtime.Value
var once_Main__dollar_dict_27 sync.Once

func Get_Main__dollar_dict_27() gopurs_runtime.Value {
	once_Main__dollar_dict_27.Do(func() {
		cache_Main__dollar_dict_27 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_dict_27___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_dict_27
}

var cache_Main__dollar_dict_32 gopurs_runtime.Value
var once_Main__dollar_dict_32 sync.Once

func Get_Main__dollar_dict_32() gopurs_runtime.Value {
	once_Main__dollar_dict_32.Do(func() {
		cache_Main__dollar_dict_32 = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Show_Show[struct {
				P_a int64
				P_b struct {
					V0 int64
					V1 bool
				}
			}] = Rebox_Main_1386611502_2099633881(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_4()))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_clause0_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if _dollar_clause0_1.Type == 9 && _dollar_clause0_1.IntVal == 3711209382 {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_clause0_1.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_1
					}
				}
				{
					if _dollar_clause0_1.Type == 9 && _dollar_clause0_1.IntVal == 2465973597 {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_0_0.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_clause0_1.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_1
					}
				}
				{
					__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_1:
				return __t1
			})}))}
		}()
	})
	return cache_Main__dollar_dict_32
}

var cache_Main__dollar_dict_36 gopurs_runtime.Value
var once_Main__dollar_dict_36 sync.Once

func Get_Main__dollar_dict_36() gopurs_runtime.Value {
	once_Main__dollar_dict_36.Do(func() {
		cache_Main__dollar_dict_36 = Call_Data_Argonaut_Decode_Class_decodeRecord(Get_Main___cached_dict_5(), gopurs_runtime.Value{})
	})
	return cache_Main__dollar_dict_36
}

var cache_Main__dollar_dict_37 gopurs_runtime.Value
var once_Main__dollar_dict_37 sync.Once

func Get_Main__dollar_dict_37() gopurs_runtime.Value {
	once_Main__dollar_dict_37.Do(func() {
		cache_Main__dollar_dict_37 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("outer", 5)
		})}))}
	})
	return cache_Main__dollar_dict_37
}

var cache_Main__dollar_dict_38 gopurs_runtime.Value
var once_Main__dollar_dict_38 sync.Once

func Get_Main__dollar_dict_38() gopurs_runtime.Value {
	once_Main__dollar_dict_38.Do(func() {
		cache_Main__dollar_dict_38 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("required", 8)
		})}))}
	})
	return cache_Main__dollar_dict_38
}

func Call_Main__dollar_cse_110___eq(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) bool {
	{
		if _dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 3711209382 {
			var __t_and_70 bool = false
			if _dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 3711209382 {
				var __t69 bool
				var __t_sw_69_0 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0
				if __t_sw_69_0.Type == 9 {
					switch __t_sw_69_0.IntVal {
					case 2887704423:
						var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_1
						__t69 = (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V0))
						goto end_branch_69
					case 2101242581:
						var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_3
						var __t_and_5 bool = false
						if __t_tag_3.Type == 9 && __t_tag_3.IntVal == 2101242581 {
							var __t_tag_4 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V0)
							_ = __t_tag_4
							__t_and_5 = (uint32(__t_tag_4.IntVal) == 902936544)
						}
						__t69 = __t_and_5
						goto end_branch_69
					case 1044667600:
						var __t_tag_7 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_7
						var __t_and_25 bool = false
						if __t_tag_7.Type == 9 && __t_tag_7.IntVal == 1044667600 {
							var __t_and_24 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t23 bool
								var __t_sw_23_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_23_0.Type == 9 {
									switch __t_sw_23_0.IntVal {
									case 2887704423:
										var __t_tag_9 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_9
										__t23 = (__t_tag_9.Type == 9 && __t_tag_9.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_23
									case 2101242581:
										var __t_tag_11 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_11
										var __t_and_13 bool = false
										if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 2101242581 {
											var __t_tag_12 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_12
											__t_and_13 = (uint32(__t_tag_12.IntVal) == 902936544)
										}
										__t23 = __t_and_13
										goto end_branch_23
									case 1044667600:
										var __t_tag_15 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_15
										__t23 = (__t_tag_15.Type == 9 && __t_tag_15.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									case 1896025177:
										var __t_tag_17 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_17
										__t23 = (__t_tag_17.Type == 9 && __t_tag_17.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									case 2718035288:
										var __t_tag_19 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_19
										__t23 = (__t_tag_19.Type == 9 && __t_tag_19.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									}
								}
								{
									var __t_tag_20 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_20
									var __t_and_22 bool = false
									if __t_tag_20.Type == 9 && __t_tag_20.IntVal == 3199441748 {
										var __t_tag_21 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_21
										__t_and_22 = (__t_tag_21.Type == 9 && __t_tag_21.IntVal == 3199441748)
									}
									__t23 = __t_and_22
								}
							end_branch_23:
								__t_and_24 = __t23
							}
							__t_and_25 = __t_and_24
						}
						__t69 = __t_and_25
						goto end_branch_69
					case 1896025177:
						var __t_tag_27 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_27
						var __t_and_45 bool = false
						if __t_tag_27.Type == 9 && __t_tag_27.IntVal == 1896025177 {
							var __t_and_44 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t43 bool
								var __t_sw_43_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_43_0.Type == 9 {
									switch __t_sw_43_0.IntVal {
									case 2887704423:
										var __t_tag_29 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_29
										__t43 = (__t_tag_29.Type == 9 && __t_tag_29.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_43
									case 2101242581:
										var __t_tag_31 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_31
										var __t_and_33 bool = false
										if __t_tag_31.Type == 9 && __t_tag_31.IntVal == 2101242581 {
											var __t_tag_32 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_32
											__t_and_33 = (uint32(__t_tag_32.IntVal) == 902936544)
										}
										__t43 = __t_and_33
										goto end_branch_43
									case 1044667600:
										var __t_tag_35 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_35
										__t43 = (__t_tag_35.Type == 9 && __t_tag_35.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									case 1896025177:
										var __t_tag_37 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_37
										__t43 = (__t_tag_37.Type == 9 && __t_tag_37.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									case 2718035288:
										var __t_tag_39 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_39
										__t43 = (__t_tag_39.Type == 9 && __t_tag_39.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									}
								}
								{
									var __t_tag_40 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_40
									var __t_and_42 bool = false
									if __t_tag_40.Type == 9 && __t_tag_40.IntVal == 3199441748 {
										var __t_tag_41 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_41
										__t_and_42 = (__t_tag_41.Type == 9 && __t_tag_41.IntVal == 3199441748)
									}
									__t43 = __t_and_42
								}
							end_branch_43:
								__t_and_44 = __t43
							}
							__t_and_45 = __t_and_44
						}
						__t69 = __t_and_45
						goto end_branch_69
					case 2718035288:
						var __t_tag_47 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_47
						var __t_and_65 bool = false
						if __t_tag_47.Type == 9 && __t_tag_47.IntVal == 2718035288 {
							var __t_and_64 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t63 bool
								var __t_sw_63_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_63_0.Type == 9 {
									switch __t_sw_63_0.IntVal {
									case 2887704423:
										var __t_tag_49 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_49
										__t63 = (__t_tag_49.Type == 9 && __t_tag_49.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_63
									case 2101242581:
										var __t_tag_51 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_51
										var __t_and_53 bool = false
										if __t_tag_51.Type == 9 && __t_tag_51.IntVal == 2101242581 {
											var __t_tag_52 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_52
											__t_and_53 = (uint32(__t_tag_52.IntVal) == 902936544)
										}
										__t63 = __t_and_53
										goto end_branch_63
									case 1044667600:
										var __t_tag_55 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_55
										__t63 = (__t_tag_55.Type == 9 && __t_tag_55.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									case 1896025177:
										var __t_tag_57 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_57
										__t63 = (__t_tag_57.Type == 9 && __t_tag_57.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									case 2718035288:
										var __t_tag_59 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_59
										__t63 = (__t_tag_59.Type == 9 && __t_tag_59.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									}
								}
								{
									var __t_tag_60 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_60
									var __t_and_62 bool = false
									if __t_tag_60.Type == 9 && __t_tag_60.IntVal == 3199441748 {
										var __t_tag_61 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_61
										__t_and_62 = (__t_tag_61.Type == 9 && __t_tag_61.IntVal == 3199441748)
									}
									__t63 = __t_and_62
								}
							end_branch_63:
								__t_and_64 = __t63
							}
							__t_and_65 = __t_and_64
						}
						__t69 = __t_and_65
						goto end_branch_69
					}
				}
				{
					var __t_tag_66 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0
					_ = __t_tag_66
					var __t_and_68 bool = false
					if __t_tag_66.Type == 9 && __t_tag_66.IntVal == 3199441748 {
						var __t_tag_67 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_67
						__t_and_68 = (__t_tag_67.Type == 9 && __t_tag_67.IntVal == 3199441748)
					}
					__t69 = __t_and_68
				}
			end_branch_69:
				__t_and_70 = __t69
			}
			return __t_and_70
		}
	}
	{
		return (_dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 2465973597) && ((_dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 2465973597) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0, "outer"), "required").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0, "outer"), "required").IntVal)))
	}
}

var cache_Main__dollar_cse_110 gopurs_runtime.Value
var once_Main__dollar_cse_110 sync.Once

func Get_Main__dollar_cse_110() gopurs_runtime.Value {
	once_Main__dollar_cse_110.Do(func() {
		cache_Main__dollar_cse_110 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_cse_110___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_cse_110
}

var cache_Main__dollar_cse_117 gopurs_runtime.Value
var once_Main__dollar_cse_117 sync.Once

func Get_Main__dollar_cse_117() gopurs_runtime.Value {
	once_Main__dollar_cse_117.Do(func() {
		cache_Main__dollar_cse_117 = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Show_Show[struct {
				P_outer struct {
					P_required int64
				}
			}] = Rebox_Main_1386611502_2331713093(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_6()))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_clause0_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if _dollar_clause0_1.Type == 9 && _dollar_clause0_1.IntVal == 3711209382 {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_clause0_1.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_1
					}
				}
				{
					if _dollar_clause0_1.Type == 9 && _dollar_clause0_1.IntVal == 2465973597 {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_0_0.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_clause0_1.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_1
					}
				}
				{
					__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_1:
				return __t1
			})}))}
		}()
	})
	return cache_Main__dollar_cse_117
}

var cache_Main__dollar_cse_131 gopurs_runtime.Value
var once_Main__dollar_cse_131 sync.Once

func Get_Main__dollar_cse_131() gopurs_runtime.Value {
	once_Main__dollar_cse_131.Do(func() {
		cache_Main__dollar_cse_131 = Call_Data_Argonaut_Decode_Class_decodeRecord(Get_Main___cached_dict_7(), gopurs_runtime.Value{})
	})
	return cache_Main__dollar_cse_131
}

var cache_Main__dollar_dict_54 gopurs_runtime.Value
var once_Main__dollar_dict_54 sync.Once

func Get_Main__dollar_dict_54() gopurs_runtime.Value {
	once_Main__dollar_dict_54.Do(func() {
		cache_Main__dollar_dict_54 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("tail", 4)
		})}))}
	})
	return cache_Main__dollar_dict_54
}

var cache_Main__dollar_cse_75 gopurs_runtime.Value
var once_Main__dollar_cse_75 sync.Once

func Get_Main__dollar_cse_75() gopurs_runtime.Value {
	once_Main__dollar_cse_75.Do(func() {
		cache_Main__dollar_cse_75 = gopurs_runtime.Apply(Get_Data_Show_showRecordFieldsConsNil(), gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_54()))})
	})
	return cache_Main__dollar_cse_75
}

func Call_Main__dollar_cse_136___eq(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) bool {
	return (gopurs_runtime.RecordGet(ra_0, "tail").IntVal) == (gopurs_runtime.RecordGet(rb_1, "tail").IntVal)
}

var cache_Main__dollar_cse_136 gopurs_runtime.Value
var once_Main__dollar_cse_136 sync.Once

func Get_Main__dollar_cse_136() gopurs_runtime.Value {
	once_Main__dollar_cse_136.Do(func() {
		cache_Main__dollar_cse_136 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_cse_136___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_cse_136
}

var cache_Main__dollar_cse_138 gopurs_runtime.Value
var once_Main__dollar_cse_138 sync.Once

func Get_Main__dollar_cse_138() gopurs_runtime.Value {
	once_Main__dollar_cse_138.Do(func() {
		cache_Main__dollar_cse_138 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Get_Main___cached_dict_8())
	})
	return cache_Main__dollar_cse_138
}

func Call_Main__dollar_dict_58___eq(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) bool {
	{
		if _dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 3711209382 {
			var __t_and_70 bool = false
			if _dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 3711209382 {
				var __t69 bool
				var __t_sw_69_0 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0
				if __t_sw_69_0.Type == 9 {
					switch __t_sw_69_0.IntVal {
					case 2887704423:
						var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_1
						__t69 = (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V0))
						goto end_branch_69
					case 2101242581:
						var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_3
						var __t_and_5 bool = false
						if __t_tag_3.Type == 9 && __t_tag_3.IntVal == 2101242581 {
							var __t_tag_4 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V0)
							_ = __t_tag_4
							__t_and_5 = (uint32(__t_tag_4.IntVal) == 902936544)
						}
						__t69 = __t_and_5
						goto end_branch_69
					case 1044667600:
						var __t_tag_7 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_7
						var __t_and_25 bool = false
						if __t_tag_7.Type == 9 && __t_tag_7.IntVal == 1044667600 {
							var __t_and_24 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t23 bool
								var __t_sw_23_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_23_0.Type == 9 {
									switch __t_sw_23_0.IntVal {
									case 2887704423:
										var __t_tag_9 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_9
										__t23 = (__t_tag_9.Type == 9 && __t_tag_9.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_23
									case 2101242581:
										var __t_tag_11 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_11
										var __t_and_13 bool = false
										if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 2101242581 {
											var __t_tag_12 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_12
											__t_and_13 = (uint32(__t_tag_12.IntVal) == 902936544)
										}
										__t23 = __t_and_13
										goto end_branch_23
									case 1044667600:
										var __t_tag_15 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_15
										__t23 = (__t_tag_15.Type == 9 && __t_tag_15.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									case 1896025177:
										var __t_tag_17 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_17
										__t23 = (__t_tag_17.Type == 9 && __t_tag_17.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									case 2718035288:
										var __t_tag_19 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_19
										__t23 = (__t_tag_19.Type == 9 && __t_tag_19.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									}
								}
								{
									var __t_tag_20 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_20
									var __t_and_22 bool = false
									if __t_tag_20.Type == 9 && __t_tag_20.IntVal == 3199441748 {
										var __t_tag_21 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_21
										__t_and_22 = (__t_tag_21.Type == 9 && __t_tag_21.IntVal == 3199441748)
									}
									__t23 = __t_and_22
								}
							end_branch_23:
								__t_and_24 = __t23
							}
							__t_and_25 = __t_and_24
						}
						__t69 = __t_and_25
						goto end_branch_69
					case 1896025177:
						var __t_tag_27 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_27
						var __t_and_45 bool = false
						if __t_tag_27.Type == 9 && __t_tag_27.IntVal == 1896025177 {
							var __t_and_44 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t43 bool
								var __t_sw_43_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_43_0.Type == 9 {
									switch __t_sw_43_0.IntVal {
									case 2887704423:
										var __t_tag_29 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_29
										__t43 = (__t_tag_29.Type == 9 && __t_tag_29.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_43
									case 2101242581:
										var __t_tag_31 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_31
										var __t_and_33 bool = false
										if __t_tag_31.Type == 9 && __t_tag_31.IntVal == 2101242581 {
											var __t_tag_32 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_32
											__t_and_33 = (uint32(__t_tag_32.IntVal) == 902936544)
										}
										__t43 = __t_and_33
										goto end_branch_43
									case 1044667600:
										var __t_tag_35 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_35
										__t43 = (__t_tag_35.Type == 9 && __t_tag_35.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									case 1896025177:
										var __t_tag_37 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_37
										__t43 = (__t_tag_37.Type == 9 && __t_tag_37.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									case 2718035288:
										var __t_tag_39 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_39
										__t43 = (__t_tag_39.Type == 9 && __t_tag_39.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									}
								}
								{
									var __t_tag_40 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_40
									var __t_and_42 bool = false
									if __t_tag_40.Type == 9 && __t_tag_40.IntVal == 3199441748 {
										var __t_tag_41 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_41
										__t_and_42 = (__t_tag_41.Type == 9 && __t_tag_41.IntVal == 3199441748)
									}
									__t43 = __t_and_42
								}
							end_branch_43:
								__t_and_44 = __t43
							}
							__t_and_45 = __t_and_44
						}
						__t69 = __t_and_45
						goto end_branch_69
					case 2718035288:
						var __t_tag_47 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_47
						var __t_and_65 bool = false
						if __t_tag_47.Type == 9 && __t_tag_47.IntVal == 2718035288 {
							var __t_and_64 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t63 bool
								var __t_sw_63_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_63_0.Type == 9 {
									switch __t_sw_63_0.IntVal {
									case 2887704423:
										var __t_tag_49 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_49
										__t63 = (__t_tag_49.Type == 9 && __t_tag_49.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_63
									case 2101242581:
										var __t_tag_51 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_51
										var __t_and_53 bool = false
										if __t_tag_51.Type == 9 && __t_tag_51.IntVal == 2101242581 {
											var __t_tag_52 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_52
											__t_and_53 = (uint32(__t_tag_52.IntVal) == 902936544)
										}
										__t63 = __t_and_53
										goto end_branch_63
									case 1044667600:
										var __t_tag_55 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_55
										__t63 = (__t_tag_55.Type == 9 && __t_tag_55.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									case 1896025177:
										var __t_tag_57 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_57
										__t63 = (__t_tag_57.Type == 9 && __t_tag_57.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									case 2718035288:
										var __t_tag_59 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_59
										__t63 = (__t_tag_59.Type == 9 && __t_tag_59.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									}
								}
								{
									var __t_tag_60 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_60
									var __t_and_62 bool = false
									if __t_tag_60.Type == 9 && __t_tag_60.IntVal == 3199441748 {
										var __t_tag_61 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_61
										__t_and_62 = (__t_tag_61.Type == 9 && __t_tag_61.IntVal == 3199441748)
									}
									__t63 = __t_and_62
								}
							end_branch_63:
								__t_and_64 = __t63
							}
							__t_and_65 = __t_and_64
						}
						__t69 = __t_and_65
						goto end_branch_69
					}
				}
				{
					var __t_tag_66 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0
					_ = __t_tag_66
					var __t_and_68 bool = false
					if __t_tag_66.Type == 9 && __t_tag_66.IntVal == 3199441748 {
						var __t_tag_67 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0
						_ = __t_tag_67
						__t_and_68 = (__t_tag_67.Type == 9 && __t_tag_67.IntVal == 3199441748)
					}
					__t69 = __t_and_68
				}
			end_branch_69:
				__t_and_70 = __t69
			}
			return __t_and_70
		}
	}
	{
		return (_dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 2465973597) && ((_dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 2465973597) && (((gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0, "head").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0, "head").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0, "tail").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0, "tail").IntVal))))
	}
}

var cache_Main__dollar_dict_58 gopurs_runtime.Value
var once_Main__dollar_dict_58 sync.Once

func Get_Main__dollar_dict_58() gopurs_runtime.Value {
	once_Main__dollar_dict_58.Do(func() {
		cache_Main__dollar_dict_58 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_dict_58___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_dict_58
}

var cache_Main__dollar_dict_62 gopurs_runtime.Value
var once_Main__dollar_dict_62 sync.Once

func Get_Main__dollar_dict_62() gopurs_runtime.Value {
	once_Main__dollar_dict_62.Do(func() {
		cache_Main__dollar_dict_62 = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Show_Show[struct {
				P_head int64
				P_tail int64
			}] = Rebox_Main_1386611502_3418038055(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_9()))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_clause0_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if _dollar_clause0_1.Type == 9 && _dollar_clause0_1.IntVal == 3711209382 {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_clause0_1.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_1
					}
				}
				{
					if _dollar_clause0_1.Type == 9 && _dollar_clause0_1.IntVal == 2465973597 {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_0_0.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_clause0_1.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_1
					}
				}
				{
					__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_1:
				return __t1
			})}))}
		}()
	})
	return cache_Main__dollar_dict_62
}

var cache_Main_decodeTracked gopurs_runtime.Value
var once_Main_decodeTracked sync.Once

func Get_Main_decodeTracked() gopurs_runtime.Value {
	once_Main_decodeTracked.Do(func() {
		cache_Main_decodeTracked = gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main___cached_dict_10()).V0
	})
	return cache_Main_decodeTracked
}

func Get_Main_object() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_object(gopurs_runtime.UnboxReboxedStructPtrSlice(x_0_box, Rebox_Main_138441832_3103076375))
	})
}

func Get_Main_decodeCustom() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_decodeCustom(value_0_box)
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refWr_st_1 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_1.Mu.Lock()
		refWr_st_1.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_1.Mu.Unlock()
		__local_var_2_2 := struct {
			V0 gopurs_runtime.Value
			V1 GRec_Main_1914836579
			V2 bool
		}{gopurs_runtime.Value{}, GRec_Main_1914836579{int64(1), int64(2), int64(3)}, true}
		_ = __local_var_2_2
		__local_var_3_3 := gopurs_runtime.Apply(Get_Main_decodeTracked(), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_4 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(3.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(2.0))})}
			objFromArr_dst_4 := gopurs_runtime.NewObjectTable(len(objFromArr_src_4), true)
			for _, objFromArr_item_4 := range objFromArr_src_4 {
				objFromArr_dst_4.Set(objFromArr_item_4.V0, objFromArr_item_4.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_4)
		}()))
		_ = __local_var_3_3
		var __local_var_4_5 *Constructor_Data_Show_Show[struct {
			P_a int64
			P_b int64
			P_c int64
		}] = Rebox_Main_1386611502_3257278402(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_12()))
		_ = __local_var_4_5
		var __t7 string
		{
			if __local_var_3_3.Type == 9 && __local_var_3_3.IntVal == 3711209382 {
				__t7 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_3.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_7
			}
		}
		{
			if __local_var_3_3.Type == 9 && __local_var_3_3.IntVal == 2465973597 {
				__t7 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_4_5.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_3.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_7
			}
		}
		{
			__t7 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_7:
		message_5_6 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), BoxRec_Main_1914836579(__local_var_2_2.V1)).StrVal(), ")\x0aActual:   ", __t7)
		result_6_8 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_15()).V0, __local_var_3_3, func() gopurs_runtime.Value {
			_v := __local_var_2_2
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_1914836579(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()).IntVal) != (0)
		_ = result_6_8
		__local_var_7_9 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_6))
		_ = __local_var_7_9
		var __t12 gopurs_runtime.Value
		if (result_6_8) != (true) {
			__t12 = gopurs_runtime.Apply(__local_var_7_9, gopurs_runtime.Value{})
		} else {
			__t12 = Get_Data_Unit_unit()
		}
		_unused21_8_11 := __t12
		_ = _unused21_8_11
		__ffi_effect_arg_14 := message_5_6
		__ffi_effect_arg_15 := result_6_8
		_unused19_8_10 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_14, __ffi_effect_arg_15)
		_ = _unused19_8_10
		refRd_st_18 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_18.Mu.Lock()
		refRd_val_18 := refRd_st_18.Val
		refRd_st_18.Mu.Unlock()
		actual_9_17 := refRd_val_18
		__local_var_10_19 := []int64{int64(1), int64(2), int64(3)}
		message_11_20 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_10_19)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_9_17).StrVal())
		arrayEq_arg_22 := actual_9_17
		_ = arrayEq_arg_22
		arrayEq_arg_23 := __local_var_10_19
		_ = arrayEq_arg_23
		result_12_21 := func() bool {
			arrayEq_leftValue := arrayEq_arg_22
			arrayEq_rightValue := arrayEq_arg_23
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_12_21
		__local_var_13_24 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_20))
		_ = __local_var_13_24
		var __t26 gopurs_runtime.Value
		if (result_12_21) != (true) {
			__t26 = gopurs_runtime.Apply(__local_var_13_24, gopurs_runtime.Value{})
		} else {
			__t26 = Get_Data_Unit_unit()
		}
		_unused21_14_25 := __t26
		_ = _unused21_14_25
		__ffi_effect_arg_28 := message_11_20
		__ffi_effect_arg_29 := result_12_21
		_unused29_9_16 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_28, __ffi_effect_arg_29)
		_ = _unused29_9_16
		refWr_st_31 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_31.Mu.Lock()
		refWr_st_31.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_31.Mu.Unlock()
		__local_var_11_32 := gopurs_runtime.Apply(Get_Main_decodeTracked(), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_33 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(-2.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(-3.0))})}
			objFromArr_dst_33 := gopurs_runtime.NewObjectTable(len(objFromArr_src_33), true)
			for _, objFromArr_item_33 := range objFromArr_src_33 {
				objFromArr_dst_33.Set(objFromArr_item_33.V0, objFromArr_item_33.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_33)
		}()))
		_ = __local_var_11_32
		var __local_var_12_34 *Constructor_Data_Show_Show[struct {
			P_a int64
			P_b int64
			P_c int64
		}] = Rebox_Main_1386611502_3257278402(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_13()))
		_ = __local_var_12_34
		var __t36 string
		{
			if __local_var_11_32.Type == 9 && __local_var_11_32.IntVal == 3711209382 {
				__t36 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_32.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_36
			}
		}
		{
			if __local_var_11_32.Type == 9 && __local_var_11_32.IntVal == 2465973597 {
				__t36 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_12_34.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_32.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_36
			}
		}
		{
			__t36 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_36:
		message_13_35 := gopurs_runtime.ConcatString4("Expected: (Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "b", gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "negative probe"}))}}))}).StrVal(), ")\x0aActual:   ", __t36)
		result_14_37 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_15()).V0, __local_var_11_32, gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "b", gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "negative probe"}))}}))}}))}).IntVal) != (0)
		_ = result_14_37
		__local_var_15_38 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_35))
		_ = __local_var_15_38
		var __t41 gopurs_runtime.Value
		if (result_14_37) != (true) {
			__t41 = gopurs_runtime.Apply(__local_var_15_38, gopurs_runtime.Value{})
		} else {
			__t41 = Get_Data_Unit_unit()
		}
		_unused21_16_40 := __t41
		_ = _unused21_16_40
		__ffi_effect_arg_43 := message_13_35
		__ffi_effect_arg_44 := result_14_37
		_unused49_16_39 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_43, __ffi_effect_arg_44)
		_ = _unused49_16_39
		refRd_st_47 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_47.Mu.Lock()
		refRd_val_47 := refRd_st_47.Val
		refRd_st_47.Mu.Unlock()
		actual_17_46 := refRd_val_47
		__local_var_18_48 := []int64{int64(1), int64(-2)}
		message_19_49 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_18_48)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_17_46).StrVal())
		arrayEq_arg_51 := actual_17_46
		_ = arrayEq_arg_51
		arrayEq_arg_52 := __local_var_18_48
		_ = arrayEq_arg_52
		result_20_50 := func() bool {
			arrayEq_leftValue := arrayEq_arg_51
			arrayEq_rightValue := arrayEq_arg_52
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_20_50
		__local_var_21_53 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_49))
		_ = __local_var_21_53
		var __t55 gopurs_runtime.Value
		if (result_20_50) != (true) {
			__t55 = gopurs_runtime.Apply(__local_var_21_53, gopurs_runtime.Value{})
		} else {
			__t55 = Get_Data_Unit_unit()
		}
		_unused21_22_54 := __t55
		_ = _unused21_22_54
		__ffi_effect_arg_57 := message_19_49
		__ffi_effect_arg_58 := result_20_50
		_unused59_17_45 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_57, __ffi_effect_arg_58)
		_ = _unused59_17_45
		refWr_st_60 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_60.Mu.Lock()
		refWr_st_60.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_60.Mu.Unlock()
		__local_var_19_61 := gopurs_runtime.Apply(Get_Main_decodeTracked(), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_62 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(3.0))})}
			objFromArr_dst_62 := gopurs_runtime.NewObjectTable(len(objFromArr_src_62), true)
			for _, objFromArr_item_62 := range objFromArr_src_62 {
				objFromArr_dst_62.Set(objFromArr_item_62.V0, objFromArr_item_62.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_62)
		}()))
		_ = __local_var_19_61
		var __local_var_20_63 *Constructor_Data_Show_Show[struct {
			P_a int64
			P_b int64
			P_c int64
		}] = Rebox_Main_1386611502_3257278402(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_14()))
		_ = __local_var_20_63
		var __t65 string
		{
			if __local_var_19_61.Type == 9 && __local_var_19_61.IntVal == 3711209382 {
				__t65 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_61.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_65
			}
		}
		{
			if __local_var_19_61.Type == 9 && __local_var_19_61.IntVal == 2465973597 {
				__t65 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_20_63.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_61.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_65
			}
		}
		{
			__t65 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_65:
		message_21_64 := gopurs_runtime.ConcatString4("Expected: (Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "b", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}).StrVal(), ")\x0aActual:   ", __t65)
		result_22_66 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_15()).V0, __local_var_19_61, gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "b", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}}))}).IntVal) != (0)
		_ = result_22_66
		__local_var_23_67 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_64))
		_ = __local_var_23_67
		var __t70 gopurs_runtime.Value
		if (result_22_66) != (true) {
			__t70 = gopurs_runtime.Apply(__local_var_23_67, gopurs_runtime.Value{})
		} else {
			__t70 = Get_Data_Unit_unit()
		}
		_unused21_24_69 := __t70
		_ = _unused21_24_69
		__ffi_effect_arg_72 := message_21_64
		__ffi_effect_arg_73 := result_22_66
		_unused77_24_68 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_72, __ffi_effect_arg_73)
		_ = _unused77_24_68
		refRd_st_76 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_76.Mu.Lock()
		refRd_val_76 := refRd_st_76.Val
		refRd_st_76.Mu.Unlock()
		actual_25_75 := refRd_val_76
		__local_var_26_77 := []int64{int64(1)}
		message_27_78 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_26_77)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_25_75).StrVal())
		arrayEq_arg_80 := actual_25_75
		_ = arrayEq_arg_80
		arrayEq_arg_81 := __local_var_26_77
		_ = arrayEq_arg_81
		result_28_79 := func() bool {
			arrayEq_leftValue := arrayEq_arg_80
			arrayEq_rightValue := arrayEq_arg_81
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_28_79
		__local_var_29_82 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_78))
		_ = __local_var_29_82
		var __t84 gopurs_runtime.Value
		if (result_28_79) != (true) {
			__t84 = gopurs_runtime.Apply(__local_var_29_82, gopurs_runtime.Value{})
		} else {
			__t84 = Get_Data_Unit_unit()
		}
		_unused21_30_83 := __t84
		_ = _unused21_30_83
		__ffi_effect_arg_86 := message_27_78
		__ffi_effect_arg_87 := result_28_79
		_unused87_25_74 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_86, __ffi_effect_arg_87)
		_ = _unused87_25_74
		__local_var_26_88 := struct {
			V0 gopurs_runtime.Value
			V1 GRec_Main_3800375352
			V2 bool
		}{gopurs_runtime.Value{}, GRec_Main_3800375352{int64(7), struct {
			V0 int64
			V1 bool
		}{int64(0), false}}, true}
		_ = __local_var_26_88
		__local_var_27_89 := gopurs_runtime.Apply(Get_Main___json_schema_0(), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_90 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(7.0))})}
			objFromArr_dst_90 := gopurs_runtime.NewObjectTable(len(objFromArr_src_90), true)
			for _, objFromArr_item_90 := range objFromArr_src_90 {
				objFromArr_dst_90.Set(objFromArr_item_90.V0, objFromArr_item_90.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_90)
		}()))
		_ = __local_var_27_89
		var __local_var_28_91 *Constructor_Data_Show_Show[struct {
			P_a int64
			P_b struct {
				V0 int64
				V1 bool
			}
		}] = Rebox_Main_1386611502_2099633881(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_16()))
		_ = __local_var_28_91
		var __t94 string
		{
			if __local_var_27_89.Type == 9 && __local_var_27_89.IntVal == 3711209382 {
				__t94 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_27_89.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_94
			}
		}
		{
			if __local_var_27_89.Type == 9 && __local_var_27_89.IntVal == 2465973597 {
				__t94 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_28_91.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_27_89.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_94
			}
		}
		{
			__t94 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_94:
		message_29_92 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2818770644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func(func(_dollar_clause0_29 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t93 gopurs_runtime.Value
			{
				if _dollar_clause0_29.Type == 9 && _dollar_clause0_29.IntVal == 930809136 && _dollar_clause0_29.UnsafePtr != nil {
					__t93 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_clause0_29.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_93
				}
			}
			{
				if _dollar_clause0_29.Type == 9 && _dollar_clause0_29.IntVal == 930809136 && _dollar_clause0_29.UnsafePtr == nil {
					__t93 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_93
				}
			}
			{
				__t93 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_93:
			return __t93
		})})))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), BoxRec_Main_3800375352(__local_var_26_88.V1)).StrVal(), ")\x0aActual:   ", __t94)
		result_30_95 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_27()).V0, __local_var_27_89, func() gopurs_runtime.Value {
			_v := __local_var_26_88
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_3800375352(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()).IntVal) != (0)
		_ = result_30_95
		__local_var_31_96 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_92))
		_ = __local_var_31_96
		var __t99 gopurs_runtime.Value
		if (result_30_95) != (true) {
			__t99 = gopurs_runtime.Apply(__local_var_31_96, gopurs_runtime.Value{})
		} else {
			__t99 = Get_Data_Unit_unit()
		}
		_unused21_32_98 := __t99
		_ = _unused21_32_98
		__ffi_effect_arg_101 := message_29_92
		__ffi_effect_arg_102 := result_30_95
		_unused99_32_97 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_101, __ffi_effect_arg_102)
		_ = _unused99_32_97
		__local_var_33_103 := struct {
			V0 gopurs_runtime.Value
			V1 GRec_Main_3800375352
			V2 bool
		}{gopurs_runtime.Value{}, GRec_Main_3800375352{int64(7), struct {
			V0 int64
			V1 bool
		}{int64(0), false}}, true}
		_ = __local_var_33_103
		__local_var_34_104 := gopurs_runtime.Apply(Get_Main___json_schema_1(), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_105 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(7.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Get_Data_Argonaut_Core_jsonNull()})}
			objFromArr_dst_105 := gopurs_runtime.NewObjectTable(len(objFromArr_src_105), true)
			for _, objFromArr_item_105 := range objFromArr_src_105 {
				objFromArr_dst_105.Set(objFromArr_item_105.V0, objFromArr_item_105.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_105)
		}()))
		_ = __local_var_34_104
		var __local_var_35_106 *Constructor_Data_Show_Show[struct {
			P_a int64
			P_b struct {
				V0 int64
				V1 bool
			}
		}] = Rebox_Main_1386611502_2099633881(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_18()))
		_ = __local_var_35_106
		var __t109 string
		{
			if __local_var_34_104.Type == 9 && __local_var_34_104.IntVal == 3711209382 {
				__t109 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_34_104.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_109
			}
		}
		{
			if __local_var_34_104.Type == 9 && __local_var_34_104.IntVal == 2465973597 {
				__t109 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_35_106.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_34_104.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_109
			}
		}
		{
			__t109 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_109:
		message_36_107 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2818770644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func(func(_dollar_clause0_36 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t108 gopurs_runtime.Value
			{
				if _dollar_clause0_36.Type == 9 && _dollar_clause0_36.IntVal == 930809136 && _dollar_clause0_36.UnsafePtr != nil {
					__t108 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_clause0_36.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_108
				}
			}
			{
				if _dollar_clause0_36.Type == 9 && _dollar_clause0_36.IntVal == 930809136 && _dollar_clause0_36.UnsafePtr == nil {
					__t108 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_108
				}
			}
			{
				__t108 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_108:
			return __t108
		})})))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), BoxRec_Main_3800375352(__local_var_33_103.V1)).StrVal(), ")\x0aActual:   ", __t109)
		result_37_110 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_27()).V0, __local_var_34_104, func() gopurs_runtime.Value {
			_v := __local_var_33_103
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_3800375352(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()).IntVal) != (0)
		_ = result_37_110
		__local_var_38_111 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_36_107))
		_ = __local_var_38_111
		var __t114 gopurs_runtime.Value
		if (result_37_110) != (true) {
			__t114 = gopurs_runtime.Apply(__local_var_38_111, gopurs_runtime.Value{})
		} else {
			__t114 = Get_Data_Unit_unit()
		}
		_unused21_39_113 := __t114
		_ = _unused21_39_113
		__ffi_effect_arg_116 := message_36_107
		__ffi_effect_arg_117 := result_37_110
		_unused113_39_112 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_116, __ffi_effect_arg_117)
		_ = _unused113_39_112
		__local_var_40_118 := gopurs_runtime.Apply(Get_Main___json_schema_2(), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_120 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "outer", Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
				objFromArr_src_119 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{}
				objFromArr_dst_119 := gopurs_runtime.NewObjectTable(len(objFromArr_src_119), true)
				for _, objFromArr_item_119 := range objFromArr_src_119 {
					objFromArr_dst_119.Set(objFromArr_item_119.V0, objFromArr_item_119.V1)
				}
				return gopurs_runtime.ObjectTableVal(objFromArr_dst_119)
			}())})}
			objFromArr_dst_120 := gopurs_runtime.NewObjectTable(len(objFromArr_src_120), true)
			for _, objFromArr_item_120 := range objFromArr_src_120 {
				objFromArr_dst_120.Set(objFromArr_item_120.V0, objFromArr_item_120.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_120)
		}()))
		_ = __local_var_40_118
		var __local_var_41_121 *Constructor_Data_Show_Show[struct {
			P_outer struct {
				P_required int64
			}
		}] = Rebox_Main_1386611502_2331713093(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_20()))
		_ = __local_var_41_121
		var __t123 string
		{
			if __local_var_40_118.Type == 9 && __local_var_40_118.IntVal == 3711209382 {
				__t123 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_40_118.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_123
			}
		}
		{
			if __local_var_40_118.Type == 9 && __local_var_40_118.IntVal == 2465973597 {
				__t123 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_41_121.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_40_118.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_123
			}
		}
		{
			__t123 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_123:
		message_42_122 := gopurs_runtime.ConcatString4("Expected: (Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "outer", gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "required", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}}))}).StrVal(), ")\x0aActual:   ", __t123)
		result_43_124 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_cse_110()).V0, __local_var_40_118, gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "outer", gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "required", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}}))}}))}).IntVal) != (0)
		_ = result_43_124
		__local_var_44_125 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_42_122))
		_ = __local_var_44_125
		var __t128 gopurs_runtime.Value
		if (result_43_124) != (true) {
			__t128 = gopurs_runtime.Apply(__local_var_44_125, gopurs_runtime.Value{})
		} else {
			__t128 = Get_Data_Unit_unit()
		}
		_unused21_45_127 := __t128
		_ = _unused21_45_127
		__ffi_effect_arg_130 := message_42_122
		__ffi_effect_arg_131 := result_43_124
		_unused125_45_126 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_130, __ffi_effect_arg_131)
		_ = _unused125_45_126
		refWr_st_133 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_133.Mu.Lock()
		refWr_st_133.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_133.Mu.Unlock()
		first_47_134 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
			_v := Call_Main_decodeCustom(Call_Foreign_Object_singleton__2505508685("head", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))))
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}())
		second_48_135 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
			_v := Call_Main_decodeCustom(Call_Foreign_Object_singleton__2505508685("head", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(2.0))))
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}())
		_ = second_48_135
		refRd_st_138 := gopurs_runtime.AsEffectRef(first_47_134)
		refRd_st_138.Mu.Lock()
		refRd_val_138 := refRd_st_138.Val
		refRd_st_138.Mu.Unlock()
		actual_49_137 := refRd_val_138
		_ = actual_49_137
		__local_var_50_139 := struct {
			V0 gopurs_runtime.Value
			V1 GRec_Main_617181510
			V2 bool
		}{gopurs_runtime.Value{}, GRec_Main_617181510{int64(1), int64(41)}, true}
		_ = __local_var_50_139
		var __local_var_51_140 *Constructor_Data_Show_Show[struct {
			P_head int64
			P_tail int64
		}] = Rebox_Main_1386611502_3418038055(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_21()))
		_ = __local_var_51_140
		var __t142 string
		{
			if actual_49_137.Type == 9 && actual_49_137.IntVal == 3711209382 {
				__t142 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(actual_49_137.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_142
			}
		}
		{
			if actual_49_137.Type == 9 && actual_49_137.IntVal == 2465973597 {
				__t142 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_51_140.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(actual_49_137.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_142
			}
		}
		{
			__t142 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_142:
		message_52_141 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_9()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_54()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), BoxRec_Main_617181510(__local_var_50_139.V1)).StrVal(), ")\x0aActual:   ", __t142)
		result_53_143 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_58()).V0, actual_49_137, func() gopurs_runtime.Value {
			_v := __local_var_50_139
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()).IntVal) != (0)
		_ = result_53_143
		__local_var_54_144 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_52_141))
		_ = __local_var_54_144
		var __t146 gopurs_runtime.Value
		if (result_53_143) != (true) {
			__t146 = gopurs_runtime.Apply(__local_var_54_144, gopurs_runtime.Value{})
		} else {
			__t146 = Get_Data_Unit_unit()
		}
		_unused21_55_145 := __t146
		_ = _unused21_55_145
		__ffi_effect_arg_148 := message_52_141
		__ffi_effect_arg_149 := result_53_143
		_unused152_49_136 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_148, __ffi_effect_arg_149)
		_ = _unused152_49_136
		refRd_st_152 := gopurs_runtime.AsEffectRef(second_48_135)
		refRd_st_152.Mu.Lock()
		refRd_val_152 := refRd_st_152.Val
		refRd_st_152.Mu.Unlock()
		actual_50_151 := refRd_val_152
		_ = actual_50_151
		__local_var_51_153 := struct {
			V0 gopurs_runtime.Value
			V1 GRec_Main_617181510
			V2 bool
		}{gopurs_runtime.Value{}, GRec_Main_617181510{int64(2), int64(41)}, true}
		_ = __local_var_51_153
		var __local_var_52_154 *Constructor_Data_Show_Show[struct {
			P_head int64
			P_tail int64
		}] = Rebox_Main_1386611502_3418038055(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_22()))
		_ = __local_var_52_154
		var __t156 string
		{
			if actual_50_151.Type == 9 && actual_50_151.IntVal == 3711209382 {
				__t156 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(actual_50_151.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_156
			}
		}
		{
			if actual_50_151.Type == 9 && actual_50_151.IntVal == 2465973597 {
				__t156 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_52_154.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(actual_50_151.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_156
			}
		}
		{
			__t156 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_156:
		message_53_155 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_9()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_54()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), BoxRec_Main_617181510(__local_var_51_153.V1)).StrVal(), ")\x0aActual:   ", __t156)
		result_54_157 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_58()).V0, actual_50_151, func() gopurs_runtime.Value {
			_v := __local_var_51_153
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()).IntVal) != (0)
		_ = result_54_157
		__local_var_55_158 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_155))
		_ = __local_var_55_158
		var __t160 gopurs_runtime.Value
		if (result_54_157) != (true) {
			__t160 = gopurs_runtime.Apply(__local_var_55_158, gopurs_runtime.Value{})
		} else {
			__t160 = Get_Data_Unit_unit()
		}
		_unused21_56_159 := __t160
		_ = _unused21_56_159
		__ffi_effect_arg_162 := message_53_155
		__ffi_effect_arg_163 := result_54_157
		_unused163_50_150 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_162, __ffi_effect_arg_163)
		_ = _unused163_50_150
		__callback_fn_165 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_54()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
		__callback_arg_166 := GRec_Main_161955699{int64(41)}
		__callback_fn_167 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_54()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
		__callback_arg_168 := func() struct {
			P_tail int64
		} {
			orig := Get_Main_sharedTail()
			_ = orig
			clone := struct {
				P_tail int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "tail" {
					clone.P_tail = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_tail = gopurs_runtime.RecordGet(orig, "tail").IntVal
			return clone
		}()
		__ffi_effect_arg_169 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_161955699) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_166)
			}
			return gopurs_runtime.Apply(__callback_fn_165, func() gopurs_runtime.Value {
				orig := __callback_arg_166
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_tail))
			}())
		}(gopurs_runtime.FunctionData[func(GRec_Main_161955699) gopurs_runtime.Value](__callback_fn_165)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_161955699) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_168)
			}
			return gopurs_runtime.Apply(__callback_fn_167, func() gopurs_runtime.Value {
				orig := __callback_arg_168
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_tail))
			}())
		}(gopurs_runtime.FunctionData[func(GRec_Main_161955699) gopurs_runtime.Value](__callback_fn_167)).StrVal())
		__ffi_effect_arg_170 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_169, __ffi_effect_arg_170)
		__callback_fn_172 := Get_Record_Unsafe_unsafeHas()
		__callback_arg_173 := "head"
		__callback_arg_174 := func() struct {
			P_tail int64
		} {
			orig := Get_Main_sharedTail()
			_ = orig
			clone := struct {
				P_tail int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "tail" {
					clone.P_tail = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_tail = gopurs_runtime.RecordGet(orig, "tail").IntVal
			return clone
		}()
		__local_var_52_171 := (func(__native_callback func(string, GRec_Main_161955699) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_173, __callback_arg_174)
			}
			return gopurs_runtime.Apply2(__callback_fn_172, gopurs_runtime.Str(__callback_arg_173), func() gopurs_runtime.Value {
				orig := __callback_arg_174
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_tail))
			}())
		}(gopurs_runtime.FunctionData[func(string, GRec_Main_161955699) gopurs_runtime.Value](__callback_fn_172)).IntVal) != (0)
		_ = __local_var_52_171
		var __t176 string
		{
			if __local_var_52_171 {
				__t176 = "Expected: false\x0aActual:   true"
				goto end_branch_176
			}
		}
		{
			__t176 = "Expected: false\x0aActual:   false"
		}
	end_branch_176:
		message_53_175 := __t176
		result_54_177 := (__local_var_52_171) != (true)
		_ = result_54_177
		__local_var_55_178 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_175))
		_ = __local_var_55_178
		var __t181 gopurs_runtime.Value
		if (result_54_177) != (true) {
			__t181 = gopurs_runtime.Apply(__local_var_55_178, gopurs_runtime.Value{})
		} else {
			__t181 = Get_Data_Unit_unit()
		}
		_unused21_56_180 := __t181
		_ = _unused21_56_180
		__ffi_effect_arg_183 := message_53_175
		__ffi_effect_arg_184 := result_54_177
		_unused174_56_179 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_183, __ffi_effect_arg_184)
		_ = _unused174_56_179
		refRd_st_187 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_187.Mu.Lock()
		refRd_val_187 := refRd_st_187.Val
		refRd_st_187.Mu.Unlock()
		actual_57_186 := refRd_val_187
		__local_var_58_188 := []int64{int64(100), int64(100)}
		message_59_189 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_58_188)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_57_186).StrVal())
		arrayEq_arg_191 := actual_57_186
		_ = arrayEq_arg_191
		arrayEq_arg_192 := __local_var_58_188
		_ = arrayEq_arg_192
		result_60_190 := func() bool {
			arrayEq_leftValue := arrayEq_arg_191
			arrayEq_rightValue := arrayEq_arg_192
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_60_190
		__local_var_61_193 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_59_189))
		_ = __local_var_61_193
		var __t195 gopurs_runtime.Value
		if (result_60_190) != (true) {
			__t195 = gopurs_runtime.Apply(__local_var_61_193, gopurs_runtime.Value{})
		} else {
			__t195 = Get_Data_Unit_unit()
		}
		_unused21_62_194 := __t195
		_ = _unused21_62_194
		__ffi_effect_arg_197 := message_59_189
		__ffi_effect_arg_198 := result_60_190
		_unused184_57_185 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_197, __ffi_effect_arg_198)
		_ = _unused184_57_185
		refWr_st_200 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_200.Mu.Lock()
		refWr_st_200.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_200.Mu.Unlock()
		__local_var_59_201 := Call_Main_decodeCustom(Get_Foreign_Object_empty())
		_ = __local_var_59_201
		var __local_var_60_202 *Constructor_Data_Show_Show[struct {
			P_head int64
			P_tail int64
		}] = Rebox_Main_1386611502_3418038055(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_23()))
		_ = __local_var_60_202
		var __t204 string
		if !(__local_var_59_201.V2) {
			__t204 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, __local_var_59_201.V0).StrVal(), ")")
		} else {
			__t204 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_60_202.V0, BoxRec_Main_617181510(__local_var_59_201.V1)).StrVal(), ")")
		}
		message_61_203 := gopurs_runtime.ConcatString4("Expected: (Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "head", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}).StrVal(), ")\x0aActual:   ", __t204)
		result_62_205 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_58()).V0, func() gopurs_runtime.Value {
			_v := __local_var_59_201
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "head", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}}))}).IntVal) != (0)
		_ = result_62_205
		__local_var_63_206 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_61_203))
		_ = __local_var_63_206
		var __t209 gopurs_runtime.Value
		if (result_62_205) != (true) {
			__t209 = gopurs_runtime.Apply(__local_var_63_206, gopurs_runtime.Value{})
		} else {
			__t209 = Get_Data_Unit_unit()
		}
		_unused21_64_208 := __t209
		_ = _unused21_64_208
		__ffi_effect_arg_211 := message_61_203
		__ffi_effect_arg_212 := result_62_205
		_unused198_64_207 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_211, __ffi_effect_arg_212)
		_ = _unused198_64_207
		refRd_st_215 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_215.Mu.Lock()
		refRd_val_215 := refRd_st_215.Val
		refRd_st_215.Mu.Unlock()
		actual_65_214 := refRd_val_215
		message_66_216 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_65_214).StrVal())
		arrayEq_arg_218 := actual_65_214
		_ = arrayEq_arg_218
		arrayEq_arg_219 := []int64{}
		_ = arrayEq_arg_219
		result_67_217 := func() bool {
			arrayEq_leftValue := arrayEq_arg_218
			arrayEq_rightValue := arrayEq_arg_219
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_67_217
		__local_var_68_220 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_66_216))
		_ = __local_var_68_220
		var __t222 gopurs_runtime.Value
		if (result_67_217) != (true) {
			__t222 = gopurs_runtime.Apply(__local_var_68_220, gopurs_runtime.Value{})
		} else {
			__t222 = Get_Data_Unit_unit()
		}
		_unused21_69_221 := __t222
		_ = _unused21_69_221
		__ffi_effect_arg_224 := message_66_216
		__ffi_effect_arg_225 := result_67_217
		_unused208_65_213 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_224, __ffi_effect_arg_225)
		_ = _unused208_65_213
		__ffi_effect_arg_227 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_227)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main_decodeProbe()))})
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))})
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))})
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_3
}

var cache_Main___cached_dict_4 gopurs_runtime.Value
var once_Main___cached_dict_4 sync.Once

func Get_Main___cached_dict_4() gopurs_runtime.Value {
	once_Main___cached_dict_4.Do(func() {
		cache_Main___cached_dict_4 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2818770644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func(func(_dollar_clause0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if _dollar_clause0_0.Type == 9 && _dollar_clause0_0.IntVal == 930809136 && _dollar_clause0_0.UnsafePtr != nil {
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_clause0_0.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_0
				}
			}
			{
				if _dollar_clause0_0.Type == 9 && _dollar_clause0_0.IntVal == 930809136 && _dollar_clause0_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		})})))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_4
}

var cache_Main___cached_dict_5 gopurs_runtime.Value
var once_Main___cached_dict_5 sync.Once

func Get_Main___cached_dict_5() gopurs_runtime.Value {
	once_Main___cached_dict_5.Do(func() {
		cache_Main___cached_dict_5 = Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))}), Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}), gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main___cached_dict_5
}

var cache_Main___cached_dict_6 gopurs_runtime.Value
var once_Main___cached_dict_6 sync.Once

func Get_Main___cached_dict_6() gopurs_runtime.Value {
	once_Main___cached_dict_6.Do(func() {
		cache_Main___cached_dict_6 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_37()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_38()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))
	})
	return cache_Main___cached_dict_6
}

var cache_Main___cached_dict_7 gopurs_runtime.Value
var once_Main___cached_dict_7 sync.Once

func Get_Main___cached_dict_7() gopurs_runtime.Value {
	once_Main___cached_dict_7.Do(func() {
		cache_Main___cached_dict_7 = Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(Call_Data_Argonaut_Decode_Class_decodeRecord(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_38()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}), gopurs_runtime.Value{})), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_37()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main___cached_dict_7
}

var cache_Main___cached_dict_8 gopurs_runtime.Value
var once_Main___cached_dict_8 sync.Once

func Get_Main___cached_dict_8() gopurs_runtime.Value {
	once_Main___cached_dict_8.Do(func() {
		cache_Main___cached_dict_8 = Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_54()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main___cached_dict_8
}

var cache_Main___cached_dict_9 gopurs_runtime.Value
var once_Main___cached_dict_9 sync.Once

func Get_Main___cached_dict_9() gopurs_runtime.Value {
	once_Main___cached_dict_9.Do(func() {
		cache_Main___cached_dict_9 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_9()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_54()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_9
}

var cache_Main___cached_dict_10 gopurs_runtime.Value
var once_Main___cached_dict_10 sync.Once

func Get_Main___cached_dict_10() gopurs_runtime.Value {
	once_Main___cached_dict_10.Do(func() {
		cache_Main___cached_dict_10 = Call_Data_Argonaut_Decode_Class_decodeRecord(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main_decodeProbe()))}), Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main_decodeProbe()))}), Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main_decodeProbe()))}), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}), gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}), gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}), gopurs_runtime.Value{})
	})
	return cache_Main___cached_dict_10
}

var cache_Main___cached_dict_11 gopurs_runtime.Value
var once_Main___cached_dict_11 sync.Once

func Get_Main___cached_dict_11() gopurs_runtime.Value {
	once_Main___cached_dict_11.Do(func() {
		cache_Main___cached_dict_11 = Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main_customTailDecoder()))}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_9()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main___cached_dict_11
}

var cache_Main___cached_dict_12 gopurs_runtime.Value
var once_Main___cached_dict_12 sync.Once

func Get_Main___cached_dict_12() gopurs_runtime.Value {
	once_Main___cached_dict_12.Do(func() {
		cache_Main___cached_dict_12 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_12
}

var cache_Main___cached_dict_13 gopurs_runtime.Value
var once_Main___cached_dict_13 sync.Once

func Get_Main___cached_dict_13() gopurs_runtime.Value {
	once_Main___cached_dict_13.Do(func() {
		cache_Main___cached_dict_13 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_13
}

var cache_Main___cached_dict_14 gopurs_runtime.Value
var once_Main___cached_dict_14 sync.Once

func Get_Main___cached_dict_14() gopurs_runtime.Value {
	once_Main___cached_dict_14.Do(func() {
		cache_Main___cached_dict_14 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_14
}

var cache_Main___cached_dict_15 gopurs_runtime.Value
var once_Main___cached_dict_15 sync.Once

func Get_Main___cached_dict_15() gopurs_runtime.Value {
	once_Main___cached_dict_15.Do(func() {
		cache_Main___cached_dict_15 = Call_Data_Argonaut_Decode_Class_decodeRecord(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))}), Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}), gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}), gopurs_runtime.Value{})
	})
	return cache_Main___cached_dict_15
}

var cache_Main___cached_dict_16 gopurs_runtime.Value
var once_Main___cached_dict_16 sync.Once

func Get_Main___cached_dict_16() gopurs_runtime.Value {
	once_Main___cached_dict_16.Do(func() {
		cache_Main___cached_dict_16 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2818770644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func(func(_dollar_clause0_28 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if _dollar_clause0_28.Type == 9 && _dollar_clause0_28.IntVal == 930809136 && _dollar_clause0_28.UnsafePtr != nil {
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_clause0_28.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_0
				}
			}
			{
				if _dollar_clause0_28.Type == 9 && _dollar_clause0_28.IntVal == 930809136 && _dollar_clause0_28.UnsafePtr == nil {
					__t0 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		})})))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_16
}

var cache_Main___cached_dict_17 gopurs_runtime.Value
var once_Main___cached_dict_17 sync.Once

func Get_Main___cached_dict_17() gopurs_runtime.Value {
	once_Main___cached_dict_17.Do(func() {
		cache_Main___cached_dict_17 = Call_Data_Argonaut_Decode_Class_decodeRecord(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))}), Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}), gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}), gopurs_runtime.Value{})
	})
	return cache_Main___cached_dict_17
}

var cache_Main___cached_dict_18 gopurs_runtime.Value
var once_Main___cached_dict_18 sync.Once

func Get_Main___cached_dict_18() gopurs_runtime.Value {
	once_Main___cached_dict_18.Do(func() {
		cache_Main___cached_dict_18 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2818770644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func(func(_dollar_clause0_35 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if _dollar_clause0_35.Type == 9 && _dollar_clause0_35.IntVal == 930809136 && _dollar_clause0_35.UnsafePtr != nil {
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_clause0_35.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_0
				}
			}
			{
				if _dollar_clause0_35.Type == 9 && _dollar_clause0_35.IntVal == 930809136 && _dollar_clause0_35.UnsafePtr == nil {
					__t0 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		})})))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_18
}

var cache_Main___cached_dict_19 gopurs_runtime.Value
var once_Main___cached_dict_19 sync.Once

func Get_Main___cached_dict_19() gopurs_runtime.Value {
	once_Main___cached_dict_19.Do(func() {
		cache_Main___cached_dict_19 = Call_Data_Argonaut_Decode_Class_decodeRecord(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(Call_Data_Argonaut_Decode_Class_decodeRecord(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_38()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}), gopurs_runtime.Value{})), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_37()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}), gopurs_runtime.Value{})
	})
	return cache_Main___cached_dict_19
}

var cache_Main___cached_dict_20 gopurs_runtime.Value
var once_Main___cached_dict_20 sync.Once

func Get_Main___cached_dict_20() gopurs_runtime.Value {
	once_Main___cached_dict_20.Do(func() {
		cache_Main___cached_dict_20 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_37()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_38()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))
	})
	return cache_Main___cached_dict_20
}

var cache_Main___cached_dict_21 gopurs_runtime.Value
var once_Main___cached_dict_21 sync.Once

func Get_Main___cached_dict_21() gopurs_runtime.Value {
	once_Main___cached_dict_21.Do(func() {
		cache_Main___cached_dict_21 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_9()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_54()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_21
}

var cache_Main___cached_dict_22 gopurs_runtime.Value
var once_Main___cached_dict_22 sync.Once

func Get_Main___cached_dict_22() gopurs_runtime.Value {
	once_Main___cached_dict_22.Do(func() {
		cache_Main___cached_dict_22 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_9()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_54()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_22
}

var cache_Main___cached_dict_23 gopurs_runtime.Value
var once_Main___cached_dict_23 sync.Once

func Get_Main___cached_dict_23() gopurs_runtime.Value {
	once_Main___cached_dict_23.Do(func() {
		cache_Main___cached_dict_23 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_9()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_54()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_23
}

var cache_Main___json_schema_0_source gopurs_runtime.Value
var once_Main___json_schema_0_source sync.Once

func Get_Main___json_schema_0_source() gopurs_runtime.Value {
	once_Main___json_schema_0_source.Do(func() {
		cache_Main___json_schema_0_source = gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main___cached_dict_15()).V0
	})
	return cache_Main___json_schema_0_source
}

var cache_Main___json_schema_1_source gopurs_runtime.Value
var once_Main___json_schema_1_source sync.Once

func Get_Main___json_schema_1_source() gopurs_runtime.Value {
	once_Main___json_schema_1_source.Do(func() {
		cache_Main___json_schema_1_source = gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main___cached_dict_17()).V0
	})
	return cache_Main___json_schema_1_source
}

var cache_Main___json_schema_2_source gopurs_runtime.Value
var once_Main___json_schema_2_source sync.Once

func Get_Main___json_schema_2_source() gopurs_runtime.Value {
	once_Main___json_schema_2_source.Do(func() {
		cache_Main___json_schema_2_source = gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main___cached_dict_19()).V0
	})
	return cache_Main___json_schema_2_source
}

func Main___json_schema_0_decode(plan *recordDecodePlan, kind *fieldKind, raw any) argonautSchemaResult {
	plan = kind.plan
	object, ok := domObject(raw)
	if !ok {
		return argonautSchemaResult{err: plan.mkTypeMismatch("Object")}
	}
	_ = object
	var boxed gopurs_runtime.Value
	_ = boxed
	var value0 gopurs_runtime.Value
	if plan.fields[0].kind == nil {
		if boxed.Type == 0 {
			boxed = gopurs_runtime.Box(raw)
		}
		result := argonautSchemaField(plan, 0, boxed, "a")
		if !result.ok {
			return result
		}
		value0 = result.value
	} else {
		input, present := object.Lookup("a")
		if !present {
			return argonautSchemaResult{err: plan.mkAtKey("a", plan.missingValue)}
		} else {
			result := Main___json_schema_0_decode_field0(plan, plan.fields[0].kind, input)
			if !result.ok {
				return argonautSchemaResult{err: plan.mkAtKey("a", result.err)}
			}
			value0 = result.value
		}
	}
	_ = value0

	var value1 gopurs_runtime.Value
	if plan.fields[1].kind == nil {
		if boxed.Type == 0 {
			boxed = gopurs_runtime.Box(raw)
		}
		result := argonautSchemaField(plan, 1, boxed, "b")
		if !result.ok {
			return result
		}
		value1 = result.value
	} else {
		input, present := object.Lookup("b")
		if !present {
			value1 = plan.mkNothing()
		} else {
			result := Main___json_schema_0_decode_field1(plan, plan.fields[1].kind, input)
			if !result.ok {
				return argonautSchemaResult{err: plan.mkAtKey("b", result.err)}
			}
			value1 = result.value
		}
	}
	_ = value1
	return argonautSchemaResult{value: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, value1, value0), ok: true}

}

func Main___json_schema_0_decode_accepts(kind *fieldKind) bool {
	return kind != nil && kind.tag == kindRecord && kind.plan != nil && len(kind.plan.fields) == 2 && (kind.plan.fields[0].kind == nil || Main___json_schema_0_decode_field0_accepts(kind.plan.fields[0].kind)) && (kind.plan.fields[1].kind == nil || Main___json_schema_0_decode_field1_accepts(kind.plan.fields[1].kind))
}

func Main___json_schema_0_decode_field0(plan *recordDecodePlan, kind *fieldKind, raw any) argonautSchemaResult {
	number, ok := domNumber(raw)
	if !ok {
		return argonautSchemaResult{err: plan.mkTypeMismatch("Number")}
	}
	value, ok := intFromNumber(number)
	if !ok {
		return argonautSchemaResult{err: plan.mkTypeMismatch("Integer")}
	}
	return argonautSchemaResult{value: gopurs_runtime.Int(value), ok: true}

}

func Main___json_schema_0_decode_field0_accepts(kind *fieldKind) bool {
	return kind != nil && kind.tag == "Int"
}

func Main___json_schema_0_decode_field1(plan *recordDecodePlan, kind *fieldKind, raw any) argonautSchemaResult {
	if domNull(raw) {
		return argonautSchemaResult{value: plan.mkNothing(), ok: true}
	}
	var result argonautSchemaResult
	if kind.inner == nil {
		result = argonautSchemaElement(plan, kind, raw)
	} else {
		result = Main___json_schema_0_decode_field1_item(plan, kind.inner, raw)
	}
	if !result.ok {
		return result
	}
	return argonautSchemaResult{value: plan.mkJust(result.value), ok: true}

}

func Main___json_schema_0_decode_field1_accepts(kind *fieldKind) bool {
	return kind != nil && kind.tag == "Maybe" && (kind.inner == nil || Main___json_schema_0_decode_field1_item_accepts(kind.inner))
}

func Main___json_schema_0_decode_field1_item(plan *recordDecodePlan, kind *fieldKind, raw any) argonautSchemaResult {
	number, ok := domNumber(raw)
	if !ok {
		return argonautSchemaResult{err: plan.mkTypeMismatch("Number")}
	}
	value, ok := intFromNumber(number)
	if !ok {
		return argonautSchemaResult{err: plan.mkTypeMismatch("Integer")}
	}
	return argonautSchemaResult{value: gopurs_runtime.Int(value), ok: true}

}

func Main___json_schema_0_decode_field1_item_accepts(kind *fieldKind) bool {
	return kind != nil && kind.tag == "Int"
}

var cache_Main___json_schema_0 gopurs_runtime.Value
var once_Main___json_schema_0 sync.Once

func Get_Main___json_schema_0() gopurs_runtime.Value {
	once_Main___json_schema_0.Do(func() {
		cache_Main___json_schema_0 = argonautCompileSchema(Get_Main___json_schema_0_source(), Main___json_schema_0_decode, Main___json_schema_0_decode_accepts)
	})
	return cache_Main___json_schema_0
}

func Main___json_schema_1_decode(plan *recordDecodePlan, kind *fieldKind, raw any) argonautSchemaResult {
	plan = kind.plan
	object, ok := domObject(raw)
	if !ok {
		return argonautSchemaResult{err: plan.mkTypeMismatch("Object")}
	}
	_ = object
	var boxed gopurs_runtime.Value
	_ = boxed
	var value0 gopurs_runtime.Value
	if plan.fields[0].kind == nil {
		if boxed.Type == 0 {
			boxed = gopurs_runtime.Box(raw)
		}
		result := argonautSchemaField(plan, 0, boxed, "a")
		if !result.ok {
			return result
		}
		value0 = result.value
	} else {
		input, present := object.Lookup("a")
		if !present {
			return argonautSchemaResult{err: plan.mkAtKey("a", plan.missingValue)}
		} else {
			result := Main___json_schema_1_decode_field0(plan, plan.fields[0].kind, input)
			if !result.ok {
				return argonautSchemaResult{err: plan.mkAtKey("a", result.err)}
			}
			value0 = result.value
		}
	}
	_ = value0

	var value1 gopurs_runtime.Value
	if plan.fields[1].kind == nil {
		if boxed.Type == 0 {
			boxed = gopurs_runtime.Box(raw)
		}
		result := argonautSchemaField(plan, 1, boxed, "b")
		if !result.ok {
			return result
		}
		value1 = result.value
	} else {
		input, present := object.Lookup("b")
		if !present {
			value1 = plan.mkNothing()
		} else {
			result := Main___json_schema_1_decode_field1(plan, plan.fields[1].kind, input)
			if !result.ok {
				return argonautSchemaResult{err: plan.mkAtKey("b", result.err)}
			}
			value1 = result.value
		}
	}
	_ = value1
	return argonautSchemaResult{value: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, value1, value0), ok: true}

}

func Main___json_schema_1_decode_accepts(kind *fieldKind) bool {
	return kind != nil && kind.tag == kindRecord && kind.plan != nil && len(kind.plan.fields) == 2 && (kind.plan.fields[0].kind == nil || Main___json_schema_1_decode_field0_accepts(kind.plan.fields[0].kind)) && (kind.plan.fields[1].kind == nil || Main___json_schema_1_decode_field1_accepts(kind.plan.fields[1].kind))
}

func Main___json_schema_1_decode_field0(plan *recordDecodePlan, kind *fieldKind, raw any) argonautSchemaResult {
	number, ok := domNumber(raw)
	if !ok {
		return argonautSchemaResult{err: plan.mkTypeMismatch("Number")}
	}
	value, ok := intFromNumber(number)
	if !ok {
		return argonautSchemaResult{err: plan.mkTypeMismatch("Integer")}
	}
	return argonautSchemaResult{value: gopurs_runtime.Int(value), ok: true}

}

func Main___json_schema_1_decode_field0_accepts(kind *fieldKind) bool {
	return kind != nil && kind.tag == "Int"
}

func Main___json_schema_1_decode_field1(plan *recordDecodePlan, kind *fieldKind, raw any) argonautSchemaResult {
	if domNull(raw) {
		return argonautSchemaResult{value: plan.mkNothing(), ok: true}
	}
	var result argonautSchemaResult
	if kind.inner == nil {
		result = argonautSchemaElement(plan, kind, raw)
	} else {
		result = Main___json_schema_1_decode_field1_item(plan, kind.inner, raw)
	}
	if !result.ok {
		return result
	}
	return argonautSchemaResult{value: plan.mkJust(result.value), ok: true}

}

func Main___json_schema_1_decode_field1_accepts(kind *fieldKind) bool {
	return kind != nil && kind.tag == "Maybe" && (kind.inner == nil || Main___json_schema_1_decode_field1_item_accepts(kind.inner))
}

func Main___json_schema_1_decode_field1_item(plan *recordDecodePlan, kind *fieldKind, raw any) argonautSchemaResult {
	number, ok := domNumber(raw)
	if !ok {
		return argonautSchemaResult{err: plan.mkTypeMismatch("Number")}
	}
	value, ok := intFromNumber(number)
	if !ok {
		return argonautSchemaResult{err: plan.mkTypeMismatch("Integer")}
	}
	return argonautSchemaResult{value: gopurs_runtime.Int(value), ok: true}

}

func Main___json_schema_1_decode_field1_item_accepts(kind *fieldKind) bool {
	return kind != nil && kind.tag == "Int"
}

var cache_Main___json_schema_1 gopurs_runtime.Value
var once_Main___json_schema_1 sync.Once

func Get_Main___json_schema_1() gopurs_runtime.Value {
	once_Main___json_schema_1.Do(func() {
		cache_Main___json_schema_1 = argonautCompileSchema(Get_Main___json_schema_1_source(), Main___json_schema_1_decode, Main___json_schema_1_decode_accepts)
	})
	return cache_Main___json_schema_1
}

func Main___json_schema_2_decode(plan *recordDecodePlan, kind *fieldKind, raw any) argonautSchemaResult {
	plan = kind.plan
	object, ok := domObject(raw)
	if !ok {
		return argonautSchemaResult{err: plan.mkTypeMismatch("Object")}
	}
	_ = object
	var boxed gopurs_runtime.Value
	_ = boxed
	var value0 gopurs_runtime.Value
	if plan.fields[0].kind == nil {
		if boxed.Type == 0 {
			boxed = gopurs_runtime.Box(raw)
		}
		result := argonautSchemaField(plan, 0, boxed, "outer")
		if !result.ok {
			return result
		}
		value0 = result.value
	} else {
		input, present := object.Lookup("outer")
		if !present {
			return argonautSchemaResult{err: plan.mkAtKey("outer", plan.missingValue)}
		} else {
			result := Main___json_schema_2_decode_field0(plan, plan.fields[0].kind, input)
			if !result.ok {
				return argonautSchemaResult{err: plan.mkAtKey("outer", result.err)}
			}
			value0 = result.value
		}
	}
	_ = value0
	return argonautSchemaResult{value: gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, value0), ok: true}

}

func Main___json_schema_2_decode_accepts(kind *fieldKind) bool {
	return kind != nil && kind.tag == kindRecord && kind.plan != nil && len(kind.plan.fields) == 1 && (kind.plan.fields[0].kind == nil || Main___json_schema_2_decode_field0_accepts(kind.plan.fields[0].kind))
}

func Main___json_schema_2_decode_field0(plan *recordDecodePlan, kind *fieldKind, raw any) argonautSchemaResult {
	plan = kind.plan
	object, ok := domObject(raw)
	if !ok {
		return argonautSchemaResult{err: plan.mkTypeMismatch("Object")}
	}
	_ = object
	var boxed gopurs_runtime.Value
	_ = boxed
	var value0 gopurs_runtime.Value
	if plan.fields[0].kind == nil {
		if boxed.Type == 0 {
			boxed = gopurs_runtime.Box(raw)
		}
		result := argonautSchemaField(plan, 0, boxed, "required")
		if !result.ok {
			return result
		}
		value0 = result.value
	} else {
		input, present := object.Lookup("required")
		if !present {
			return argonautSchemaResult{err: plan.mkAtKey("required", plan.missingValue)}
		} else {
			result := Main___json_schema_2_decode_field0_field0(plan, plan.fields[0].kind, input)
			if !result.ok {
				return argonautSchemaResult{err: plan.mkAtKey("required", result.err)}
			}
			value0 = result.value
		}
	}
	_ = value0
	return argonautSchemaResult{value: gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, value0), ok: true}

}

func Main___json_schema_2_decode_field0_accepts(kind *fieldKind) bool {
	return kind != nil && kind.tag == kindRecord && kind.plan != nil && len(kind.plan.fields) == 1 && (kind.plan.fields[0].kind == nil || Main___json_schema_2_decode_field0_field0_accepts(kind.plan.fields[0].kind))
}

func Main___json_schema_2_decode_field0_field0(plan *recordDecodePlan, kind *fieldKind, raw any) argonautSchemaResult {
	number, ok := domNumber(raw)
	if !ok {
		return argonautSchemaResult{err: plan.mkTypeMismatch("Number")}
	}
	value, ok := intFromNumber(number)
	if !ok {
		return argonautSchemaResult{err: plan.mkTypeMismatch("Integer")}
	}
	return argonautSchemaResult{value: gopurs_runtime.Int(value), ok: true}

}

func Main___json_schema_2_decode_field0_field0_accepts(kind *fieldKind) bool {
	return kind != nil && kind.tag == "Int"
}

var cache_Main___json_schema_2 gopurs_runtime.Value
var once_Main___json_schema_2 sync.Once

func Get_Main___json_schema_2() gopurs_runtime.Value {
	once_Main___json_schema_2.Do(func() {
		cache_Main___json_schema_2 = argonautCompileSchema(Get_Main___json_schema_2_source(), Main___json_schema_2_decode, Main___json_schema_2_decode_accepts)
	})
	return cache_Main___json_schema_2
}

func Call_Main__dollar_cse_2(dict_1_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_1 gopurs_runtime.Value, _dollar_y_2 gopurs_runtime.Value) gopurs_runtime.Value {
		{
			if _dollar_x_1.Type == 9 && _dollar_x_1.IntVal == 3711209382 {
				var __t_and_16 bool = false
				if _dollar_y_2.Type == 9 && _dollar_y_2.IntVal == 3711209382 {
					var __t15 bool
					var __t_sw_15_0 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0
					if __t_sw_15_0.Type == 9 {
						switch __t_sw_15_0.IntVal {
						case 2887704423:
							var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0
							_ = __t_tag_1
							__t15 = (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0.UnsafePtr).V0))
							goto end_branch_15
						case 2101242581:
							var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0
							_ = __t_tag_3
							var __t_and_5 bool = false
							if __t_tag_3.Type == 9 && __t_tag_3.IntVal == 2101242581 {
								var __t_tag_4 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0.UnsafePtr).V0)
								_ = __t_tag_4
								__t_and_5 = (uint32(__t_tag_4.IntVal) == 902936544)
							}
							__t15 = __t_and_5
							goto end_branch_15
						case 1044667600:
							var __t_tag_7 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0
							_ = __t_tag_7
							__t15 = (__t_tag_7.Type == 9 && __t_tag_7.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0.UnsafePtr).V1).IntVal) != (0)))
							goto end_branch_15
						case 1896025177:
							var __t_tag_9 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0
							_ = __t_tag_9
							__t15 = (__t_tag_9.Type == 9 && __t_tag_9.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0.UnsafePtr).V1).IntVal) != (0)))
							goto end_branch_15
						case 2718035288:
							var __t_tag_11 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0
							_ = __t_tag_11
							__t15 = (__t_tag_11.Type == 9 && __t_tag_11.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0.UnsafePtr).V1).IntVal) != (0)))
							goto end_branch_15
						}
					}
					{
						var __t_tag_12 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0
						_ = __t_tag_12
						var __t_and_14 bool = false
						if __t_tag_12.Type == 9 && __t_tag_12.IntVal == 3199441748 {
							var __t_tag_13 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0
							_ = __t_tag_13
							__t_and_14 = (__t_tag_13.Type == 9 && __t_tag_13.IntVal == 3199441748)
						}
						__t15 = __t_and_14
					}
				end_branch_15:
					__t_and_16 = __t15
				}
				return gopurs_runtime.Bool(__t_and_16)
			}
		}
		{
			return gopurs_runtime.Bool((_dollar_x_1.Type == 9 && _dollar_x_1.IntVal == 2465973597) && ((_dollar_y_2.Type == 9 && _dollar_y_2.IntVal == 2465973597) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_1_0, "eq"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0).IntVal) != (0))))
		}
	})}))}
}

func Call_Main__dollar_cse_18(dict_1_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_clause0_1 gopurs_runtime.Value) gopurs_runtime.Value {
		{
			if _dollar_clause0_1.Type == 9 && _dollar_clause0_1.IntVal == 3711209382 {
				return gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_clause0_1.UnsafePtr).V0).StrVal(), ")"))
			}
		}
		{
			if _dollar_clause0_1.Type == 9 && _dollar_clause0_1.IntVal == 2465973597 {
				return gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(dict_1_0, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_clause0_1.UnsafePtr).V0).StrVal(), ")"))
			}
		}
		{
			return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	})}))}
}

func Call_Main_Probe(x_0 int64) int64 {
	return x_0
}

func Call_Main_observe(value_0 int64) int64 {
	return gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := Get_Main_calls()
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		concatArr_arg_2 := refMod_cur_1
		concatArr_arg_3 := []int64{value_0}
		refMod_st_1.Val = gopurs_runtime.IntArray(func() []int64 {
			concatNat_l_4 := gopurs_runtime.BorrowIntArray(concatArr_arg_2)
			concatNat_r_4 := concatArr_arg_3
			if len(concatNat_l_4) == 0 {
				return concatNat_r_4
			}
			if len(concatNat_r_4) == 0 {
				return concatNat_l_4
			}
			concatNat_out_4 := make([]int64, len(concatNat_l_4)+len(concatNat_r_4))
			copy(concatNat_out_4, concatNat_l_4)
			copy(concatNat_out_4[len(concatNat_l_4):], concatNat_r_4)
			return concatNat_out_4
		}())
		refMod_val_1 := gopurs_runtime.Value{}
		_ = refMod_val_1
		refMod_st_1.Mu.Unlock()
		return gopurs_runtime.Int(value_0)
	})).IntVal
}

func Call_Main_tailResult(_unused0_0 gopurs_runtime.Value) struct {
	V0 gopurs_runtime.Value
	V1 GRec_Main_161955699
	V2 bool
} {
	{
		if (Call_Main_observe(int64(100))) == (int64(100)) {
			return struct {
				V0 gopurs_runtime.Value
				V1 GRec_Main_161955699
				V2 bool
			}{gopurs_runtime.Value{}, func() struct {
				P_tail int64
			} {
				orig := Get_Main_sharedTail()
				_ = orig
				clone := struct {
					P_tail int64
				}{}
				if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
					recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
					if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "tail" {
						clone.P_tail = recordProjection_data.V0.IntVal
						return clone
					}
				}
				clone.P_tail = gopurs_runtime.RecordGet(orig, "tail").IntVal
				return clone
			}(), true}
		}
	}
	{
		return struct {
			V0 gopurs_runtime.Value
			V1 GRec_Main_161955699
			V2 bool
		}{gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}, GRec_Main_161955699{}, false}
	}
}

func Call_Main_object(x_0 []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) gopurs_runtime.Value {
	objFromArr_src_0 := x_0
	objFromArr_dst_0 := gopurs_runtime.NewObjectTable(len(objFromArr_src_0), true)
	for _, objFromArr_item_0 := range objFromArr_src_0 {
		objFromArr_dst_0.Set(objFromArr_item_0.V0, objFromArr_item_0.V1)
	}
	return Data_Argonaut_Core_FromObject_nativeWorker(gopurs_runtime.ObjectTableVal(objFromArr_dst_0))
}

func Call_Main_decodeCustom(value_0 gopurs_runtime.Value) struct {
	V0 gopurs_runtime.Value
	V1 GRec_Main_617181510
	V2 bool
} {
	return func() struct {
		V0 gopurs_runtime.Value
		V1 struct {
			P_head int64
			P_tail int64
		}
		V2 bool
	} {
		_v := gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main___cached_dict_11()).V0, value_0, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil})
		if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
			return struct {
				V0 gopurs_runtime.Value
				V1 struct {
					P_head int64
					P_tail int64
				}
				V2 bool
			}{V0: gopurs_runtime.Value{}, V1: UnboxRec_Main_617181510((*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0), V2: true}
		}
		if _v.UnsafePtr == nil {
			return struct {
				V0 gopurs_runtime.Value
				V1 struct {
					P_head int64
					P_tail int64
				}
				V2 bool
			}{}
		}
		return struct {
			V0 gopurs_runtime.Value
			V1 struct {
				P_head int64
				P_tail int64
			}
			V2 bool
		}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: struct {
			P_head int64
			P_tail int64
		}{}, V2: false}
	}()
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("head", "tail")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

func Rebox_Main_1277236813_1405234230(in *Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]) *Constructor_Data_Argonaut_Decode_Class_DecodeJson[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Decode_Class_DecodeJson[int64])(unsafe.Pointer(in))
}

func Rebox_Main_138441832_3103076375(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{}
	out.V0 = in.V0.StrVal()
	out.V1 = in.V1
	return out
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_2099633881(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[GRec_Main_3800375352] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[struct {
		P_a int64
		P_b struct {
			V0 int64
			V1 bool
		}
	}])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_2331713093(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[struct {
	P_outer struct {
		P_required int64
	}
}] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[struct {
		P_outer struct {
			P_required int64
		}
	}])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_3257278402(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[GRec_Main_1914836579] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[struct {
		P_a int64
		P_b int64
		P_c int64
	}])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_3418038055(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[GRec_Main_617181510] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[struct {
		P_head int64
		P_tail int64
	}])(unsafe.Pointer(in))
}

func Rebox_Main_1405234230_1277236813(in *Constructor_Data_Argonaut_Decode_Class_DecodeJson[int64]) *Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_1469227923_1386611502(in *Constructor_Data_Show_Show[[]int64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2818770644_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func UnboxRec_Main_617181510(orig gopurs_runtime.Value) GRec_Main_617181510 {
	_ = orig
	clone := struct {
		P_head int64
		P_tail int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_0() || (recordProjection_keys != nil && recordProjection_keys.K0 == "head" && recordProjection_keys.K1 == "tail") {
			clone.P_head = recordProjection_value0
			clone.P_tail = recordProjection_value1
			return clone
		}
	}
	clone.P_head = gopurs_runtime.RecordGet(orig, "head").IntVal
	clone.P_tail = gopurs_runtime.RecordGet(orig, "tail").IntVal
	return clone
}

func BoxRec_Main_1914836579(orig GRec_Main_1914836579) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_4, gopurs_runtime.Int(orig.P_a), gopurs_runtime.Int(orig.P_b), gopurs_runtime.Int(orig.P_c))
}

func BoxRec_Main_3800375352(orig GRec_Main_3800375352) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_5, gopurs_runtime.Int(orig.P_a), func() gopurs_runtime.Value {
		_v := orig.P_b
		if _v.V1 {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)})}
		}
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
	}())
}

func BoxRec_Main_617181510(orig GRec_Main_617181510) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_6, gopurs_runtime.Int(orig.P_head), gopurs_runtime.Int(orig.P_tail))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("tail")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys2("b", "a")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys1("outer")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys1("required")

var GopursRecordKeys_4d61696e_4 = gopurs_runtime.InternRecordKeys3("a", "b", "c")

var GopursRecordKeys_4d61696e_5 = gopurs_runtime.InternRecordKeys2("a", "b")

var GopursRecordKeys_4d61696e_6 = gopurs_runtime.InternRecordKeys2("head", "tail")
