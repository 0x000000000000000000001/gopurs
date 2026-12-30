package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_161955699 = struct {
	P_tail int64
}

type GRec_Main_617181510 = struct {
	P_head int64
	P_tail int64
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

var cache_Main_decodeTracked gopurs_runtime.Value
var once_Main_decodeTracked sync.Once

func Get_Main_decodeTracked() gopurs_runtime.Value {
	once_Main_decodeTracked.Do(func() {
		cache_Main_decodeTracked = gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0
	})
	return cache_Main_decodeTracked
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
		__local_var_2_2 := gopurs_runtime.Apply(Get_Main_decodeTracked(), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_3 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(3.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(2.0))})}
			objFromArr_dst_3 := gopurs_runtime.NewObjectTable(len(objFromArr_src_3), true)
			for _, objFromArr_item_3 := range objFromArr_src_3 {
				objFromArr_dst_3.Set(objFromArr_item_3.V0, objFromArr_item_3.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_3)
		}()))
		_ = __local_var_2_2
		var __local_var_3_4 *Constructor_Data_Show_Show[struct {
			P_a int64
			P_b int64
			P_c int64
		}] = Rebox_Main_1386611502_3257278402(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = __local_var_3_4
		var __t6 string
		{
			if __local_var_2_2.Type == 9 && __local_var_2_2.IntVal == 3711209382 {
				__t6 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_2_2.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_6
			}
		}
		{
			if __local_var_2_2.Type == 9 && __local_var_2_2.IntVal == 2465973597 {
				__t6 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_3_4.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_2_2.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_6
			}
		}
		{
			__t6 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_6:
		message_4_5 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3)))).StrVal(), ")\x0aActual:   ", __t6)
		result_5_7 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_15()).V0, __local_var_2_2, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3)))}))}).IntVal) != (0)
		_ = result_5_7
		__local_var_6_8 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_5))
		_ = __local_var_6_8
		var __t11 gopurs_runtime.Value
		if (result_5_7) != (true) {
			__t11 = gopurs_runtime.Apply(__local_var_6_8, gopurs_runtime.Value{})
		} else {
			__t11 = Get_Data_Unit_unit()
		}
		_unused21_7_10 := __t11
		_ = _unused21_7_10
		__ffi_effect_arg_13 := message_4_5
		__ffi_effect_arg_14 := result_5_7
		_unused19_7_9 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_13, __ffi_effect_arg_14)
		_ = _unused19_7_9
		refRd_st_16 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		actual_8_15 := refRd_val_16
		message_9_17 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_8_15).StrVal())
		arrayEq_arg_19 := actual_8_15
		_ = arrayEq_arg_19
		arrayEq_arg_20 := []int64{int64(1), int64(2), int64(3)}
		_ = arrayEq_arg_20
		result_10_18 := func() bool {
			arrayEq_leftValue := arrayEq_arg_19
			arrayEq_rightValue := arrayEq_arg_20
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_10_18
		__local_var_11_21 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_9_17))
		_ = __local_var_11_21
		var __t24 gopurs_runtime.Value
		if (result_10_18) != (true) {
			__t24 = gopurs_runtime.Apply(__local_var_11_21, gopurs_runtime.Value{})
		} else {
			__t24 = Get_Data_Unit_unit()
		}
		_unused21_12_23 := __t24
		_ = _unused21_12_23
		__ffi_effect_arg_26 := message_9_17
		__ffi_effect_arg_27 := result_10_18
		_unused29_12_22 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_26, __ffi_effect_arg_27)
		_ = _unused29_12_22
		refWr_st_29 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_29.Mu.Lock()
		refWr_st_29.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_29.Mu.Unlock()
		__local_var_14_30 := gopurs_runtime.Apply(Get_Main_decodeTracked(), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_31 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(-2.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(-3.0))})}
			objFromArr_dst_31 := gopurs_runtime.NewObjectTable(len(objFromArr_src_31), true)
			for _, objFromArr_item_31 := range objFromArr_src_31 {
				objFromArr_dst_31.Set(objFromArr_item_31.V0, objFromArr_item_31.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_31)
		}()))
		_ = __local_var_14_30
		var __local_var_15_32 *Constructor_Data_Show_Show[struct {
			P_a int64
			P_b int64
			P_c int64
		}] = Rebox_Main_1386611502_3257278402(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_3()))
		_ = __local_var_15_32
		var __t34 string
		{
			if __local_var_14_30.Type == 9 && __local_var_14_30.IntVal == 3711209382 {
				__t34 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_14_30.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_34
			}
		}
		{
			if __local_var_14_30.Type == 9 && __local_var_14_30.IntVal == 2465973597 {
				__t34 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_15_32.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_14_30.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_34
			}
		}
		{
			__t34 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_34:
		message_16_33 := gopurs_runtime.ConcatString4("Expected: (Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "b", gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "negative probe"}))}}))}).StrVal(), ")\x0aActual:   ", __t34)
		result_17_35 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_15()).V0, __local_var_14_30, gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "b", gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "negative probe"}))}}))}}))}).IntVal) != (0)
		_ = result_17_35
		__local_var_18_36 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_16_33))
		_ = __local_var_18_36
		var __t39 gopurs_runtime.Value
		if (result_17_35) != (true) {
			__t39 = gopurs_runtime.Apply(__local_var_18_36, gopurs_runtime.Value{})
		} else {
			__t39 = Get_Data_Unit_unit()
		}
		_unused21_19_38 := __t39
		_ = _unused21_19_38
		__ffi_effect_arg_41 := message_16_33
		__ffi_effect_arg_42 := result_17_35
		_unused49_19_37 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_41, __ffi_effect_arg_42)
		_ = _unused49_19_37
		refRd_st_44 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_44.Mu.Lock()
		refRd_val_44 := refRd_st_44.Val
		refRd_st_44.Mu.Unlock()
		actual_20_43 := refRd_val_44
		message_21_45 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(1), int64(-2)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_20_43).StrVal())
		arrayEq_arg_47 := actual_20_43
		_ = arrayEq_arg_47
		arrayEq_arg_48 := []int64{int64(1), int64(-2)}
		_ = arrayEq_arg_48
		result_22_46 := func() bool {
			arrayEq_leftValue := arrayEq_arg_47
			arrayEq_rightValue := arrayEq_arg_48
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_22_46
		__local_var_23_49 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_45))
		_ = __local_var_23_49
		var __t52 gopurs_runtime.Value
		if (result_22_46) != (true) {
			__t52 = gopurs_runtime.Apply(__local_var_23_49, gopurs_runtime.Value{})
		} else {
			__t52 = Get_Data_Unit_unit()
		}
		_unused21_24_51 := __t52
		_ = _unused21_24_51
		__ffi_effect_arg_54 := message_21_45
		__ffi_effect_arg_55 := result_22_46
		_unused59_24_50 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_54, __ffi_effect_arg_55)
		_ = _unused59_24_50
		refWr_st_57 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_57.Mu.Lock()
		refWr_st_57.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_57.Mu.Unlock()
		__local_var_26_58 := gopurs_runtime.Apply(Get_Main_decodeTracked(), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_59 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(3.0))})}
			objFromArr_dst_59 := gopurs_runtime.NewObjectTable(len(objFromArr_src_59), true)
			for _, objFromArr_item_59 := range objFromArr_src_59 {
				objFromArr_dst_59.Set(objFromArr_item_59.V0, objFromArr_item_59.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_59)
		}()))
		_ = __local_var_26_58
		var __local_var_27_60 *Constructor_Data_Show_Show[struct {
			P_a int64
			P_b int64
			P_c int64
		}] = Rebox_Main_1386611502_3257278402(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_4()))
		_ = __local_var_27_60
		var __t62 string
		{
			if __local_var_26_58.Type == 9 && __local_var_26_58.IntVal == 3711209382 {
				__t62 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_26_58.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_62
			}
		}
		{
			if __local_var_26_58.Type == 9 && __local_var_26_58.IntVal == 2465973597 {
				__t62 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_27_60.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_26_58.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_62
			}
		}
		{
			__t62 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_62:
		message_28_61 := gopurs_runtime.ConcatString4("Expected: (Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "b", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}).StrVal(), ")\x0aActual:   ", __t62)
		result_29_63 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_15()).V0, __local_var_26_58, gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "b", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}}))}).IntVal) != (0)
		_ = result_29_63
		__local_var_30_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_61))
		_ = __local_var_30_64
		var __t67 gopurs_runtime.Value
		if (result_29_63) != (true) {
			__t67 = gopurs_runtime.Apply(__local_var_30_64, gopurs_runtime.Value{})
		} else {
			__t67 = Get_Data_Unit_unit()
		}
		_unused21_31_66 := __t67
		_ = _unused21_31_66
		__ffi_effect_arg_69 := message_28_61
		__ffi_effect_arg_70 := result_29_63
		_unused77_31_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
		_ = _unused77_31_65
		refRd_st_72 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_72.Mu.Lock()
		refRd_val_72 := refRd_st_72.Val
		refRd_st_72.Mu.Unlock()
		actual_32_71 := refRd_val_72
		message_33_73 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(1)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_32_71).StrVal())
		arrayEq_arg_75 := actual_32_71
		_ = arrayEq_arg_75
		arrayEq_arg_76 := []int64{int64(1)}
		_ = arrayEq_arg_76
		result_34_74 := func() bool {
			arrayEq_leftValue := arrayEq_arg_75
			arrayEq_rightValue := arrayEq_arg_76
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_34_74
		__local_var_35_77 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_73))
		_ = __local_var_35_77
		var __t80 gopurs_runtime.Value
		if (result_34_74) != (true) {
			__t80 = gopurs_runtime.Apply(__local_var_35_77, gopurs_runtime.Value{})
		} else {
			__t80 = Get_Data_Unit_unit()
		}
		_unused21_36_79 := __t80
		_ = _unused21_36_79
		__ffi_effect_arg_82 := message_33_73
		__ffi_effect_arg_83 := result_34_74
		_unused87_36_78 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_82, __ffi_effect_arg_83)
		_ = _unused87_36_78
		__local_var_37_84 := gopurs_runtime.Apply(Get_Main___json_schema_0(), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_85 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(7.0))})}
			objFromArr_dst_85 := gopurs_runtime.NewObjectTable(len(objFromArr_src_85), true)
			for _, objFromArr_item_85 := range objFromArr_src_85 {
				objFromArr_dst_85.Set(objFromArr_item_85.V0, objFromArr_item_85.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_85)
		}()))
		_ = __local_var_37_84
		var __local_var_38_86 *Constructor_Data_Show_Show[struct {
			P_a int64
			P_b struct {
				V0 int64
				V1 bool
			}
		}] = Rebox_Main_1386611502_2099633881(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_6()))
		_ = __local_var_38_86
		var __t89 string
		{
			if __local_var_37_84.Type == 9 && __local_var_37_84.IntVal == 3711209382 {
				__t89 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_37_84.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_89
			}
		}
		{
			if __local_var_37_84.Type == 9 && __local_var_37_84.IntVal == 2465973597 {
				__t89 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_38_86.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_37_84.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_89
			}
		}
		{
			__t89 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_89:
		message_39_87 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2818770644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func(func(_dollar_clause0_39 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t88 gopurs_runtime.Value
			{
				if _dollar_clause0_39.Type == 9 && _dollar_clause0_39.IntVal == 930809136 && _dollar_clause0_39.UnsafePtr != nil {
					__t88 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_clause0_39.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_88
				}
			}
			{
				if _dollar_clause0_39.Type == 9 && _dollar_clause0_39.IntVal == 930809136 && _dollar_clause0_39.UnsafePtr == nil {
					__t88 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_88
				}
			}
			{
				__t88 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_88:
			return __t88
		})})))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(int64(7)), gopurs_runtime.Value{Type: 9, IntVal: 930809136})).StrVal(), ")\x0aActual:   ", __t89)
		result_40_90 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_27()).V0, __local_var_37_84, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(int64(7)), gopurs_runtime.Value{Type: 9, IntVal: 930809136})}))}).IntVal) != (0)
		_ = result_40_90
		__local_var_41_91 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_39_87))
		_ = __local_var_41_91
		var __t94 gopurs_runtime.Value
		if (result_40_90) != (true) {
			__t94 = gopurs_runtime.Apply(__local_var_41_91, gopurs_runtime.Value{})
		} else {
			__t94 = Get_Data_Unit_unit()
		}
		_unused21_42_93 := __t94
		_ = _unused21_42_93
		__ffi_effect_arg_96 := message_39_87
		__ffi_effect_arg_97 := result_40_90
		_unused99_42_92 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_96, __ffi_effect_arg_97)
		_ = _unused99_42_92
		__local_var_43_98 := gopurs_runtime.Apply(Get_Main___json_schema_1(), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_99 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(7.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Get_Data_Argonaut_Core_jsonNull()})}
			objFromArr_dst_99 := gopurs_runtime.NewObjectTable(len(objFromArr_src_99), true)
			for _, objFromArr_item_99 := range objFromArr_src_99 {
				objFromArr_dst_99.Set(objFromArr_item_99.V0, objFromArr_item_99.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_99)
		}()))
		_ = __local_var_43_98
		var __local_var_44_100 *Constructor_Data_Show_Show[struct {
			P_a int64
			P_b struct {
				V0 int64
				V1 bool
			}
		}] = Rebox_Main_1386611502_2099633881(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_8()))
		_ = __local_var_44_100
		var __t103 string
		{
			if __local_var_43_98.Type == 9 && __local_var_43_98.IntVal == 3711209382 {
				__t103 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_43_98.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_103
			}
		}
		{
			if __local_var_43_98.Type == 9 && __local_var_43_98.IntVal == 2465973597 {
				__t103 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_44_100.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_43_98.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_103
			}
		}
		{
			__t103 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_103:
		message_45_101 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2818770644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func(func(_dollar_clause0_45 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t102 gopurs_runtime.Value
			{
				if _dollar_clause0_45.Type == 9 && _dollar_clause0_45.IntVal == 930809136 && _dollar_clause0_45.UnsafePtr != nil {
					__t102 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_clause0_45.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_102
				}
			}
			{
				if _dollar_clause0_45.Type == 9 && _dollar_clause0_45.IntVal == 930809136 && _dollar_clause0_45.UnsafePtr == nil {
					__t102 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_102
				}
			}
			{
				__t102 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_102:
			return __t102
		})})))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(int64(7)), gopurs_runtime.Value{Type: 9, IntVal: 930809136})).StrVal(), ")\x0aActual:   ", __t103)
		result_46_104 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_27()).V0, __local_var_43_98, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(int64(7)), gopurs_runtime.Value{Type: 9, IntVal: 930809136})}))}).IntVal) != (0)
		_ = result_46_104
		__local_var_47_105 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_45_101))
		_ = __local_var_47_105
		var __t108 gopurs_runtime.Value
		if (result_46_104) != (true) {
			__t108 = gopurs_runtime.Apply(__local_var_47_105, gopurs_runtime.Value{})
		} else {
			__t108 = Get_Data_Unit_unit()
		}
		_unused21_48_107 := __t108
		_ = _unused21_48_107
		__ffi_effect_arg_110 := message_45_101
		__ffi_effect_arg_111 := result_46_104
		_unused113_48_106 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_110, __ffi_effect_arg_111)
		_ = _unused113_48_106
		__local_var_49_112 := gopurs_runtime.Apply(Get_Main___json_schema_2(), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_114 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "outer", Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
				objFromArr_src_113 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{}
				objFromArr_dst_113 := gopurs_runtime.NewObjectTable(len(objFromArr_src_113), true)
				for _, objFromArr_item_113 := range objFromArr_src_113 {
					objFromArr_dst_113.Set(objFromArr_item_113.V0, objFromArr_item_113.V1)
				}
				return gopurs_runtime.ObjectTableVal(objFromArr_dst_113)
			}())})}
			objFromArr_dst_114 := gopurs_runtime.NewObjectTable(len(objFromArr_src_114), true)
			for _, objFromArr_item_114 := range objFromArr_src_114 {
				objFromArr_dst_114.Set(objFromArr_item_114.V0, objFromArr_item_114.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_114)
		}()))
		_ = __local_var_49_112
		var __local_var_50_115 *Constructor_Data_Show_Show[struct {
			P_outer struct {
				P_required int64
			}
		}] = Rebox_Main_1386611502_2331713093(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_10()))
		_ = __local_var_50_115
		var __t117 string
		{
			if __local_var_49_112.Type == 9 && __local_var_49_112.IntVal == 3711209382 {
				__t117 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_49_112.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_117
			}
		}
		{
			if __local_var_49_112.Type == 9 && __local_var_49_112.IntVal == 2465973597 {
				__t117 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_50_115.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_49_112.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_117
			}
		}
		{
			__t117 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_117:
		message_51_116 := gopurs_runtime.ConcatString4("Expected: (Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "outer", gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "required", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}}))}).StrVal(), ")\x0aActual:   ", __t117)
		result_52_118 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_cse_110()).V0, __local_var_49_112, gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "outer", gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "required", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}}))}}))}).IntVal) != (0)
		_ = result_52_118
		__local_var_53_119 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_51_116))
		_ = __local_var_53_119
		var __t122 gopurs_runtime.Value
		if (result_52_118) != (true) {
			__t122 = gopurs_runtime.Apply(__local_var_53_119, gopurs_runtime.Value{})
		} else {
			__t122 = Get_Data_Unit_unit()
		}
		_unused21_54_121 := __t122
		_ = _unused21_54_121
		__ffi_effect_arg_124 := message_51_116
		__ffi_effect_arg_125 := result_52_118
		_unused125_54_120 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_124, __ffi_effect_arg_125)
		_ = _unused125_54_120
		refWr_st_127 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_127.Mu.Lock()
		refWr_st_127.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_127.Mu.Unlock()
		first_56_128 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
			_v := Call_Main_decodeCustom(Call_Foreign_Object_singleton__2505508685("head", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))))
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}())
		second_57_129 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
			_v := Call_Main_decodeCustom(Call_Foreign_Object_singleton__2505508685("head", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(2.0))))
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}())
		_ = second_57_129
		refRd_st_131 := gopurs_runtime.AsEffectRef(first_56_128)
		refRd_st_131.Mu.Lock()
		refRd_val_131 := refRd_st_131.Val
		refRd_st_131.Mu.Unlock()
		actual_58_130 := refRd_val_131
		_ = actual_58_130
		var __local_var_59_132 *Constructor_Data_Show_Show[struct {
			P_head int64
			P_tail int64
		}] = Rebox_Main_1386611502_3418038055(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_11()))
		_ = __local_var_59_132
		var __t134 string
		{
			if actual_58_130.Type == 9 && actual_58_130.IntVal == 3711209382 {
				__t134 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(actual_58_130.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_134
			}
		}
		{
			if actual_58_130.Type == 9 && actual_58_130.IntVal == 2465973597 {
				__t134 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_59_132.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(actual_58_130.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_134
			}
		}
		{
			__t134 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_134:
		message_60_133 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_9()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_54()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(41)))).StrVal(), ")\x0aActual:   ", __t134)
		result_61_135 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_58()).V0, actual_58_130, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(41)))}))}).IntVal) != (0)
		_ = result_61_135
		__local_var_62_136 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_60_133))
		_ = __local_var_62_136
		var __t139 gopurs_runtime.Value
		if (result_61_135) != (true) {
			__t139 = gopurs_runtime.Apply(__local_var_62_136, gopurs_runtime.Value{})
		} else {
			__t139 = Get_Data_Unit_unit()
		}
		_unused21_63_138 := __t139
		_ = _unused21_63_138
		__ffi_effect_arg_141 := message_60_133
		__ffi_effect_arg_142 := result_61_135
		_unused152_63_137 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_141, __ffi_effect_arg_142)
		_ = _unused152_63_137
		refRd_st_144 := gopurs_runtime.AsEffectRef(second_57_129)
		refRd_st_144.Mu.Lock()
		refRd_val_144 := refRd_st_144.Val
		refRd_st_144.Mu.Unlock()
		actual_64_143 := refRd_val_144
		_ = actual_64_143
		var __local_var_65_145 *Constructor_Data_Show_Show[struct {
			P_head int64
			P_tail int64
		}] = Rebox_Main_1386611502_3418038055(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_12()))
		_ = __local_var_65_145
		var __t147 string
		{
			if actual_64_143.Type == 9 && actual_64_143.IntVal == 3711209382 {
				__t147 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(actual_64_143.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_147
			}
		}
		{
			if actual_64_143.Type == 9 && actual_64_143.IntVal == 2465973597 {
				__t147 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_65_145.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(actual_64_143.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_147
			}
		}
		{
			__t147 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_147:
		message_66_146 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_9()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_54()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(41)))).StrVal(), ")\x0aActual:   ", __t147)
		result_67_148 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_58()).V0, actual_64_143, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(41)))}))}).IntVal) != (0)
		_ = result_67_148
		__local_var_68_149 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_66_146))
		_ = __local_var_68_149
		var __t152 gopurs_runtime.Value
		if (result_67_148) != (true) {
			__t152 = gopurs_runtime.Apply(__local_var_68_149, gopurs_runtime.Value{})
		} else {
			__t152 = Get_Data_Unit_unit()
		}
		_unused21_69_151 := __t152
		_ = _unused21_69_151
		__ffi_effect_arg_154 := message_66_146
		__ffi_effect_arg_155 := result_67_148
		_unused163_69_150 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_154, __ffi_effect_arg_155)
		_ = _unused163_69_150
		__callback_fn_157 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_54()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
		__callback_arg_158 := GRec_Main_161955699{int64(41)}
		__callback_fn_159 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_54()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
		__callback_arg_160 := func() struct {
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
		__ffi_effect_arg_161 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_161955699) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_158)
			}
			return gopurs_runtime.Apply(__callback_fn_157, func() gopurs_runtime.Value {
				orig := __callback_arg_158
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_tail))
			}())
		}(gopurs_runtime.FunctionData[func(GRec_Main_161955699) gopurs_runtime.Value](__callback_fn_157)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_161955699) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_160)
			}
			return gopurs_runtime.Apply(__callback_fn_159, func() gopurs_runtime.Value {
				orig := __callback_arg_160
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_tail))
			}())
		}(gopurs_runtime.FunctionData[func(GRec_Main_161955699) gopurs_runtime.Value](__callback_fn_159)).StrVal())
		__ffi_effect_arg_162 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_161, __ffi_effect_arg_162)
		__callback_fn_164 := Get_Record_Unsafe_unsafeHas()
		__callback_arg_165 := "head"
		__callback_arg_166 := func() struct {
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
		__local_var_71_163 := (func(__native_callback func(string, GRec_Main_161955699) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_165, __callback_arg_166)
			}
			return gopurs_runtime.Apply2(__callback_fn_164, gopurs_runtime.Str(__callback_arg_165), func() gopurs_runtime.Value {
				orig := __callback_arg_166
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_tail))
			}())
		}(gopurs_runtime.FunctionData[func(string, GRec_Main_161955699) gopurs_runtime.Value](__callback_fn_164)).IntVal) != (0)
		_ = __local_var_71_163
		var __t168 string
		{
			if __local_var_71_163 {
				__t168 = "Expected: false\x0aActual:   true"
				goto end_branch_168
			}
		}
		{
			__t168 = "Expected: false\x0aActual:   false"
		}
	end_branch_168:
		message_72_167 := __t168
		result_73_169 := (__local_var_71_163) != (true)
		_ = result_73_169
		__local_var_74_170 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_72_167))
		_ = __local_var_74_170
		var __t173 gopurs_runtime.Value
		if (result_73_169) != (true) {
			__t173 = gopurs_runtime.Apply(__local_var_74_170, gopurs_runtime.Value{})
		} else {
			__t173 = Get_Data_Unit_unit()
		}
		_unused21_75_172 := __t173
		_ = _unused21_75_172
		__ffi_effect_arg_175 := message_72_167
		__ffi_effect_arg_176 := result_73_169
		_unused174_75_171 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_175, __ffi_effect_arg_176)
		_ = _unused174_75_171
		refRd_st_178 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_178.Mu.Lock()
		refRd_val_178 := refRd_st_178.Val
		refRd_st_178.Mu.Unlock()
		actual_76_177 := refRd_val_178
		message_77_179 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(100), int64(100)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_76_177).StrVal())
		arrayEq_arg_181 := actual_76_177
		_ = arrayEq_arg_181
		arrayEq_arg_182 := []int64{int64(100), int64(100)}
		_ = arrayEq_arg_182
		result_78_180 := func() bool {
			arrayEq_leftValue := arrayEq_arg_181
			arrayEq_rightValue := arrayEq_arg_182
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_78_180
		__local_var_79_183 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_77_179))
		_ = __local_var_79_183
		var __t186 gopurs_runtime.Value
		if (result_78_180) != (true) {
			__t186 = gopurs_runtime.Apply(__local_var_79_183, gopurs_runtime.Value{})
		} else {
			__t186 = Get_Data_Unit_unit()
		}
		_unused21_80_185 := __t186
		_ = _unused21_80_185
		__ffi_effect_arg_188 := message_77_179
		__ffi_effect_arg_189 := result_78_180
		_unused184_80_184 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_188, __ffi_effect_arg_189)
		_ = _unused184_80_184
		refWr_st_191 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_191.Mu.Lock()
		refWr_st_191.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_191.Mu.Unlock()
		__local_var_82_192 := Call_Main_decodeCustom(Get_Foreign_Object_empty())
		_ = __local_var_82_192
		var __local_var_83_193 *Constructor_Data_Show_Show[struct {
			P_head int64
			P_tail int64
		}] = Rebox_Main_1386611502_3418038055(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_13()))
		_ = __local_var_83_193
		var __t195 string
		if !(__local_var_82_192.V2) {
			__t195 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, __local_var_82_192.V0).StrVal(), ")")
		} else {
			__t195 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_83_193.V0, BoxRec_Main_617181510(__local_var_82_192.V1)).StrVal(), ")")
		}
		message_84_194 := gopurs_runtime.ConcatString4("Expected: (Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "head", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}).StrVal(), ")\x0aActual:   ", __t195)
		result_85_196 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_58()).V0, func() gopurs_runtime.Value {
			_v := __local_var_82_192
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "head", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}}))}).IntVal) != (0)
		_ = result_85_196
		__local_var_86_197 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_84_194))
		_ = __local_var_86_197
		var __t200 gopurs_runtime.Value
		if (result_85_196) != (true) {
			__t200 = gopurs_runtime.Apply(__local_var_86_197, gopurs_runtime.Value{})
		} else {
			__t200 = Get_Data_Unit_unit()
		}
		_unused21_87_199 := __t200
		_ = _unused21_87_199
		__ffi_effect_arg_202 := message_84_194
		__ffi_effect_arg_203 := result_85_196
		_unused198_87_198 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_202, __ffi_effect_arg_203)
		_ = _unused198_87_198
		refRd_st_205 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_205.Mu.Lock()
		refRd_val_205 := refRd_st_205.Val
		refRd_st_205.Mu.Unlock()
		actual_88_204 := refRd_val_205
		message_89_206 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_88_204).StrVal())
		arrayEq_arg_208 := actual_88_204
		_ = arrayEq_arg_208
		arrayEq_arg_209 := []int64{}
		_ = arrayEq_arg_209
		result_90_207 := func() bool {
			arrayEq_leftValue := arrayEq_arg_208
			arrayEq_rightValue := arrayEq_arg_209
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_90_207
		__local_var_91_210 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_89_206))
		_ = __local_var_91_210
		var __t213 gopurs_runtime.Value
		if (result_90_207) != (true) {
			__t213 = gopurs_runtime.Apply(__local_var_91_210, gopurs_runtime.Value{})
		} else {
			__t213 = Get_Data_Unit_unit()
		}
		_unused21_92_212 := __t213
		_ = _unused21_92_212
		__ffi_effect_arg_215 := message_89_206
		__ffi_effect_arg_216 := result_90_207
		_unused208_92_211 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_215, __ffi_effect_arg_216)
		_ = _unused208_92_211
		__ffi_effect_arg_218 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_218)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Argonaut_Decode_Class_decodeRecord(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main_decodeProbe()))}), Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main_decodeProbe()))}), Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main_decodeProbe()))}), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}), gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}), gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}), gopurs_runtime.Value{})
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main_customTailDecoder()))}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_9()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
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
		cache_Main___cached_dict_4 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_4
}

var cache_Main___cached_dict_5 gopurs_runtime.Value
var once_Main___cached_dict_5 sync.Once

func Get_Main___cached_dict_5() gopurs_runtime.Value {
	once_Main___cached_dict_5.Do(func() {
		cache_Main___cached_dict_5 = Call_Data_Argonaut_Decode_Class_decodeRecord(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))}), Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}), gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}), gopurs_runtime.Value{})
	})
	return cache_Main___cached_dict_5
}

var cache_Main___cached_dict_6 gopurs_runtime.Value
var once_Main___cached_dict_6 sync.Once

func Get_Main___cached_dict_6() gopurs_runtime.Value {
	once_Main___cached_dict_6.Do(func() {
		cache_Main___cached_dict_6 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2818770644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func(func(_dollar_clause0_38 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if _dollar_clause0_38.Type == 9 && _dollar_clause0_38.IntVal == 930809136 && _dollar_clause0_38.UnsafePtr != nil {
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_clause0_38.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_0
				}
			}
			{
				if _dollar_clause0_38.Type == 9 && _dollar_clause0_38.IntVal == 930809136 && _dollar_clause0_38.UnsafePtr == nil {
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
	return cache_Main___cached_dict_6
}

var cache_Main___cached_dict_7 gopurs_runtime.Value
var once_Main___cached_dict_7 sync.Once

func Get_Main___cached_dict_7() gopurs_runtime.Value {
	once_Main___cached_dict_7.Do(func() {
		cache_Main___cached_dict_7 = Call_Data_Argonaut_Decode_Class_decodeRecord(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))}), Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}), gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}), gopurs_runtime.Value{})
	})
	return cache_Main___cached_dict_7
}

var cache_Main___cached_dict_8 gopurs_runtime.Value
var once_Main___cached_dict_8 sync.Once

func Get_Main___cached_dict_8() gopurs_runtime.Value {
	once_Main___cached_dict_8.Do(func() {
		cache_Main___cached_dict_8 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2818770644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func(func(_dollar_clause0_44 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if _dollar_clause0_44.Type == 9 && _dollar_clause0_44.IntVal == 930809136 && _dollar_clause0_44.UnsafePtr != nil {
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_clause0_44.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_0
				}
			}
			{
				if _dollar_clause0_44.Type == 9 && _dollar_clause0_44.IntVal == 930809136 && _dollar_clause0_44.UnsafePtr == nil {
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
	return cache_Main___cached_dict_8
}

var cache_Main___cached_dict_9 gopurs_runtime.Value
var once_Main___cached_dict_9 sync.Once

func Get_Main___cached_dict_9() gopurs_runtime.Value {
	once_Main___cached_dict_9.Do(func() {
		cache_Main___cached_dict_9 = Call_Data_Argonaut_Decode_Class_decodeRecord(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(Call_Data_Argonaut_Decode_Class_decodeRecord(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_38()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}), gopurs_runtime.Value{})), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_37()))}, gopurs_runtime.Value{}, gopurs_runtime.Value{}), gopurs_runtime.Value{})
	})
	return cache_Main___cached_dict_9
}

var cache_Main___cached_dict_10 gopurs_runtime.Value
var once_Main___cached_dict_10 sync.Once

func Get_Main___cached_dict_10() gopurs_runtime.Value {
	once_Main___cached_dict_10.Do(func() {
		cache_Main___cached_dict_10 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_37()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_38()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))
	})
	return cache_Main___cached_dict_10
}

var cache_Main___cached_dict_11 gopurs_runtime.Value
var once_Main___cached_dict_11 sync.Once

func Get_Main___cached_dict_11() gopurs_runtime.Value {
	once_Main___cached_dict_11.Do(func() {
		cache_Main___cached_dict_11 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_9()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_54()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_11
}

var cache_Main___cached_dict_12 gopurs_runtime.Value
var once_Main___cached_dict_12 sync.Once

func Get_Main___cached_dict_12() gopurs_runtime.Value {
	once_Main___cached_dict_12.Do(func() {
		cache_Main___cached_dict_12 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_9()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_54()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_12
}

var cache_Main___cached_dict_13 gopurs_runtime.Value
var once_Main___cached_dict_13 sync.Once

func Get_Main___cached_dict_13() gopurs_runtime.Value {
	once_Main___cached_dict_13.Do(func() {
		cache_Main___cached_dict_13 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_9()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_54()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_13
}

var cache_Main___json_schema_0_source gopurs_runtime.Value
var once_Main___json_schema_0_source sync.Once

func Get_Main___json_schema_0_source() gopurs_runtime.Value {
	once_Main___json_schema_0_source.Do(func() {
		cache_Main___json_schema_0_source = gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main___cached_dict_5()).V0
	})
	return cache_Main___json_schema_0_source
}

var cache_Main___json_schema_1_source gopurs_runtime.Value
var once_Main___json_schema_1_source sync.Once

func Get_Main___json_schema_1_source() gopurs_runtime.Value {
	once_Main___json_schema_1_source.Do(func() {
		cache_Main___json_schema_1_source = gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main___cached_dict_7()).V0
	})
	return cache_Main___json_schema_1_source
}

var cache_Main___json_schema_2_source gopurs_runtime.Value
var once_Main___json_schema_2_source sync.Once

func Get_Main___json_schema_2_source() gopurs_runtime.Value {
	once_Main___json_schema_2_source.Do(func() {
		cache_Main___json_schema_2_source = gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main___cached_dict_9()).V0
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
	return argonautSchemaResult{value: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_4, value1, value0), ok: true}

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
	return argonautSchemaResult{value: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_4, value1, value0), ok: true}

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
	return argonautSchemaResult{value: gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_5, value0), ok: true}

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
	return argonautSchemaResult{value: gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_6, value0), ok: true}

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
		_v := gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main___cached_dict_1()).V0, value_0, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil})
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

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_2099633881(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[struct {
	P_a int64
	P_b struct {
		V0 int64
		V1 bool
	}
}] {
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

func Rebox_Main_1386611502_3257278402(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[struct {
	P_a int64
	P_b int64
	P_c int64
}] {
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

func Rebox_Main_2818770644_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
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

func BoxRec_Main_617181510(orig GRec_Main_617181510) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_head), gopurs_runtime.Int(orig.P_tail))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("tail")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys3("a", "b", "c")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys2("a", "b")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys2("head", "tail")

var GopursRecordKeys_4d61696e_4 = gopurs_runtime.InternRecordKeys2("b", "a")

var GopursRecordKeys_4d61696e_5 = gopurs_runtime.InternRecordKeys1("outer")

var GopursRecordKeys_4d61696e_6 = gopurs_runtime.InternRecordKeys1("required")
