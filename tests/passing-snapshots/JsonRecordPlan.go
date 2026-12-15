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

var cache_Main_cIsSymbol gopurs_runtime.Value
var once_Main_cIsSymbol sync.Once

func Get_Main_cIsSymbol() gopurs_runtime.Value {
	once_Main_cIsSymbol.Do(func() {
		cache_Main_cIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("c", 1)
		}))
	})
	return cache_Main_cIsSymbol
}

var cache_Main_bIsSymbol gopurs_runtime.Value
var once_Main_bIsSymbol sync.Once

func Get_Main_bIsSymbol() gopurs_runtime.Value {
	once_Main_bIsSymbol.Do(func() {
		cache_Main_bIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("b", 1)
		}))
	})
	return cache_Main_bIsSymbol
}

var cache_Main_aIsSymbol gopurs_runtime.Value
var once_Main_aIsSymbol sync.Once

func Get_Main_aIsSymbol() gopurs_runtime.Value {
	once_Main_aIsSymbol.Do(func() {
		cache_Main_aIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("a", 1)
		}))
	})
	return cache_Main_aIsSymbol
}

var cache_Main_gDecodeJsonCons gopurs_runtime.Value
var once_Main_gDecodeJsonCons sync.Once

func Get_Main_gDecodeJsonCons() gopurs_runtime.Value {
	once_Main_gDecodeJsonCons.Do(func() {
		cache_Main_gDecodeJsonCons = Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_0())
	})
	return cache_Main_gDecodeJsonCons
}

var cache_Main_headIsSymbol gopurs_runtime.Value
var once_Main_headIsSymbol sync.Once

func Get_Main_headIsSymbol() gopurs_runtime.Value {
	once_Main_headIsSymbol.Do(func() {
		cache_Main_headIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("head", 4)
		}))
	})
	return cache_Main_headIsSymbol
}

func Get_Main_eqEither() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_eqEither)
}

var cache_Main_eqRec gopurs_runtime.Value
var once_Main_eqRec sync.Once

func Get_Main_eqRec() gopurs_runtime.Value {
	once_Main_eqRec.Do(func() {
		cache_Main_eqRec = gopurs_runtime.Apply(Get_Data_Eq_eqRec(), gopurs_runtime.Value{})
	})
	return cache_Main_eqRec
}

var cache_Main_eqRowCons gopurs_runtime.Value
var once_Main_eqRowCons sync.Once

func Get_Main_eqRowCons() gopurs_runtime.Value {
	once_Main_eqRowCons.Do(func() {
		cache_Main_eqRowCons = gopurs_runtime.Apply2(Get_Data_Eq_eqRowCons(), Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{})
	})
	return cache_Main_eqRowCons
}

func Get_Main_showEither() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_showEither)
}

var cache_Main_showRecord gopurs_runtime.Value
var once_Main_showRecord sync.Once

func Get_Main_showRecord() gopurs_runtime.Value {
	once_Main_showRecord.Do(func() {
		cache_Main_showRecord = gopurs_runtime.Apply2(Get_Data_Show_showRecord(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main_showRecord
}

var cache_Main_showRecordFieldsCons gopurs_runtime.Value
var once_Main_showRecordFieldsCons sync.Once

func Get_Main_showRecordFieldsCons() gopurs_runtime.Value {
	once_Main_showRecordFieldsCons.Do(func() {
		cache_Main_showRecordFieldsCons = gopurs_runtime.Apply(Get_Data_Show_showRecordFieldsCons(), Get_Main_aIsSymbol())
	})
	return cache_Main_showRecordFieldsCons
}

var cache_Main_eqArray gopurs_runtime.Value
var once_Main_eqArray sync.Once

func Get_Main_eqArray() gopurs_runtime.Value {
	once_Main_eqArray.Do(func() {
		cache_Main_eqArray = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main_eqArray
}

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1469227923_1386611502((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())})))}
	})
	return cache_Main_showArray
}

func Call_Main_eqEither1___eq(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) bool {
	{
		if x_0.Type == 9 && x_0.IntVal == 3711209382 {
			var __t_and_70 bool = false
			if y_1.Type == 9 && y_1.IntVal == 3711209382 {
				var __t69 bool
				var __t_sw_69_0 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
				if __t_sw_69_0.Type == 9 {
					switch __t_sw_69_0.IntVal {
					case 2887704423:
						var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_1
						__t69 = (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0))
						goto end_branch_69
					case 2101242581:
						var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_3
						var __t_and_5 bool = false
						if __t_tag_3.Type == 9 && __t_tag_3.IntVal == 2101242581 {
							var __t_tag_4 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0)
							_ = __t_tag_4
							__t_and_5 = (uint32(__t_tag_4.IntVal) == 902936544)
						}
						__t69 = __t_and_5
						goto end_branch_69
					case 1044667600:
						var __t_tag_7 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_7
						var __t_and_25 bool = false
						if __t_tag_7.Type == 9 && __t_tag_7.IntVal == 1044667600 {
							var __t_and_24 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t23 bool
								var __t_sw_23_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_23_0.Type == 9 {
									switch __t_sw_23_0.IntVal {
									case 2887704423:
										var __t_tag_9 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_9
										__t23 = (__t_tag_9.Type == 9 && __t_tag_9.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_23
									case 2101242581:
										var __t_tag_11 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_11
										var __t_and_13 bool = false
										if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 2101242581 {
											var __t_tag_12 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_12
											__t_and_13 = (uint32(__t_tag_12.IntVal) == 902936544)
										}
										__t23 = __t_and_13
										goto end_branch_23
									case 1044667600:
										var __t_tag_15 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_15
										__t23 = (__t_tag_15.Type == 9 && __t_tag_15.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									case 1896025177:
										var __t_tag_17 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_17
										__t23 = (__t_tag_17.Type == 9 && __t_tag_17.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									case 2718035288:
										var __t_tag_19 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_19
										__t23 = (__t_tag_19.Type == 9 && __t_tag_19.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									}
								}
								{
									var __t_tag_20 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_20
									var __t_and_22 bool = false
									if __t_tag_20.Type == 9 && __t_tag_20.IntVal == 3199441748 {
										var __t_tag_21 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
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
						var __t_tag_27 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_27
						var __t_and_45 bool = false
						if __t_tag_27.Type == 9 && __t_tag_27.IntVal == 1896025177 {
							var __t_and_44 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t43 bool
								var __t_sw_43_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_43_0.Type == 9 {
									switch __t_sw_43_0.IntVal {
									case 2887704423:
										var __t_tag_29 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_29
										__t43 = (__t_tag_29.Type == 9 && __t_tag_29.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_43
									case 2101242581:
										var __t_tag_31 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_31
										var __t_and_33 bool = false
										if __t_tag_31.Type == 9 && __t_tag_31.IntVal == 2101242581 {
											var __t_tag_32 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_32
											__t_and_33 = (uint32(__t_tag_32.IntVal) == 902936544)
										}
										__t43 = __t_and_33
										goto end_branch_43
									case 1044667600:
										var __t_tag_35 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_35
										__t43 = (__t_tag_35.Type == 9 && __t_tag_35.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									case 1896025177:
										var __t_tag_37 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_37
										__t43 = (__t_tag_37.Type == 9 && __t_tag_37.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									case 2718035288:
										var __t_tag_39 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_39
										__t43 = (__t_tag_39.Type == 9 && __t_tag_39.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									}
								}
								{
									var __t_tag_40 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_40
									var __t_and_42 bool = false
									if __t_tag_40.Type == 9 && __t_tag_40.IntVal == 3199441748 {
										var __t_tag_41 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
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
						var __t_tag_47 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_47
						var __t_and_65 bool = false
						if __t_tag_47.Type == 9 && __t_tag_47.IntVal == 2718035288 {
							var __t_and_64 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t63 bool
								var __t_sw_63_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_63_0.Type == 9 {
									switch __t_sw_63_0.IntVal {
									case 2887704423:
										var __t_tag_49 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_49
										__t63 = (__t_tag_49.Type == 9 && __t_tag_49.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_63
									case 2101242581:
										var __t_tag_51 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_51
										var __t_and_53 bool = false
										if __t_tag_51.Type == 9 && __t_tag_51.IntVal == 2101242581 {
											var __t_tag_52 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_52
											__t_and_53 = (uint32(__t_tag_52.IntVal) == 902936544)
										}
										__t63 = __t_and_53
										goto end_branch_63
									case 1044667600:
										var __t_tag_55 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_55
										__t63 = (__t_tag_55.Type == 9 && __t_tag_55.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									case 1896025177:
										var __t_tag_57 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_57
										__t63 = (__t_tag_57.Type == 9 && __t_tag_57.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									case 2718035288:
										var __t_tag_59 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_59
										__t63 = (__t_tag_59.Type == 9 && __t_tag_59.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									}
								}
								{
									var __t_tag_60 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_60
									var __t_and_62 bool = false
									if __t_tag_60.Type == 9 && __t_tag_60.IntVal == 3199441748 {
										var __t_tag_61 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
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
					var __t_tag_66 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
					_ = __t_tag_66
					var __t_and_68 bool = false
					if __t_tag_66.Type == 9 && __t_tag_66.IntVal == 3199441748 {
						var __t_tag_67 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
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
		if x_0.Type == 9 && x_0.IntVal == 2465973597 {
			var __t_and_78 bool = false
			if y_1.Type == 9 && y_1.IntVal == 2465973597 {
				var __t_and_77 bool = false
				if (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, "a").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0, "a").IntVal) {
					var __t76 bool
					{
						var __t_tag_71 gopurs_runtime.Value = gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, "b")
						_ = __t_tag_71
						if __t_tag_71.Type == 9 && __t_tag_71.IntVal == 930809136 && __t_tag_71.UnsafePtr == nil {
							var __t_tag_72 gopurs_runtime.Value = gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0, "b")
							_ = __t_tag_72
							__t76 = (__t_tag_72.Type == 9 && __t_tag_72.IntVal == 930809136 && __t_tag_72.UnsafePtr == nil)
							goto end_branch_76
						}
					}
					{
						var __t_tag_73 gopurs_runtime.Value = gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, "b")
						_ = __t_tag_73
						var __t_and_75 bool = false
						if __t_tag_73.Type == 9 && __t_tag_73.IntVal == 930809136 && __t_tag_73.UnsafePtr != nil {
							var __t_tag_74 gopurs_runtime.Value = gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0, "b")
							_ = __t_tag_74
							__t_and_75 = (__t_tag_74.Type == 9 && __t_tag_74.IntVal == 930809136 && __t_tag_74.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, "b").UnsafePtr).V0.IntVal) == ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0, "b").UnsafePtr).V0.IntVal))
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

var cache_Main_eqEither1 gopurs_runtime.Value
var once_Main_eqEither1 sync.Once

func Get_Main_eqEither1() gopurs_runtime.Value {
	once_Main_eqEither1.Do(func() {
		cache_Main_eqEither1 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqEither1___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqEither1
}

var cache_Main_showEither1 gopurs_runtime.Value
var once_Main_showEither1 sync.Once

func Get_Main_showEither1() gopurs_runtime.Value {
	once_Main_showEither1.Do(func() {
		cache_Main_showEither1 = func() gopurs_runtime.Value {
			__local_var_0_0 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_bIsSymbol(), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if v_0.Type == 9 && v_0.IntVal == 930809136 && v_0.UnsafePtr != nil {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_0.UnsafePtr).V0.IntVal), ")"))
						goto end_branch_1
					}
				}
				{
					if v_0.Type == 9 && v_0.IntVal == 930809136 && v_0.UnsafePtr == nil {
						__t1 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
						goto end_branch_1
					}
				}
				{
					__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_1:
				return __t1
			}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t2 gopurs_runtime.Value
				{
					if v_1.Type == 9 && v_1.IntVal == 3711209382 {
						__t2 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_2
					}
				}
				{
					if v_1.Type == 9 && v_1.IntVal == 2465973597 {
						__t2 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_0_0, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_2
					}
				}
				{
					__t2 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_2:
				return __t2
			})}))}
		}()
	})
	return cache_Main_showEither1
}

var cache_Main_decodeRecord gopurs_runtime.Value
var once_Main_decodeRecord sync.Once

func Get_Main_decodeRecord() gopurs_runtime.Value {
	once_Main_decodeRecord.Do(func() {
		cache_Main_decodeRecord = gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_0()), gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_1()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_bIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), Get_Main_aIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{})
	})
	return cache_Main_decodeRecord
}

var cache_Main_outerIsSymbol gopurs_runtime.Value
var once_Main_outerIsSymbol sync.Once

func Get_Main_outerIsSymbol() gopurs_runtime.Value {
	once_Main_outerIsSymbol.Do(func() {
		cache_Main_outerIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("outer", 5)
		}))
	})
	return cache_Main_outerIsSymbol
}

var cache_Main_requiredIsSymbol gopurs_runtime.Value
var once_Main_requiredIsSymbol sync.Once

func Get_Main_requiredIsSymbol() gopurs_runtime.Value {
	once_Main_requiredIsSymbol.Do(func() {
		cache_Main_requiredIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("required", 8)
		}))
	})
	return cache_Main_requiredIsSymbol
}

func Call_Main_eqEither2___eq(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) bool {
	{
		if x_0.Type == 9 && x_0.IntVal == 3711209382 {
			var __t_and_70 bool = false
			if y_1.Type == 9 && y_1.IntVal == 3711209382 {
				var __t69 bool
				var __t_sw_69_0 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
				if __t_sw_69_0.Type == 9 {
					switch __t_sw_69_0.IntVal {
					case 2887704423:
						var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_1
						__t69 = (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0))
						goto end_branch_69
					case 2101242581:
						var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_3
						var __t_and_5 bool = false
						if __t_tag_3.Type == 9 && __t_tag_3.IntVal == 2101242581 {
							var __t_tag_4 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0)
							_ = __t_tag_4
							__t_and_5 = (uint32(__t_tag_4.IntVal) == 902936544)
						}
						__t69 = __t_and_5
						goto end_branch_69
					case 1044667600:
						var __t_tag_7 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_7
						var __t_and_25 bool = false
						if __t_tag_7.Type == 9 && __t_tag_7.IntVal == 1044667600 {
							var __t_and_24 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t23 bool
								var __t_sw_23_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_23_0.Type == 9 {
									switch __t_sw_23_0.IntVal {
									case 2887704423:
										var __t_tag_9 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_9
										__t23 = (__t_tag_9.Type == 9 && __t_tag_9.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_23
									case 2101242581:
										var __t_tag_11 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_11
										var __t_and_13 bool = false
										if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 2101242581 {
											var __t_tag_12 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_12
											__t_and_13 = (uint32(__t_tag_12.IntVal) == 902936544)
										}
										__t23 = __t_and_13
										goto end_branch_23
									case 1044667600:
										var __t_tag_15 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_15
										__t23 = (__t_tag_15.Type == 9 && __t_tag_15.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									case 1896025177:
										var __t_tag_17 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_17
										__t23 = (__t_tag_17.Type == 9 && __t_tag_17.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									case 2718035288:
										var __t_tag_19 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_19
										__t23 = (__t_tag_19.Type == 9 && __t_tag_19.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									}
								}
								{
									var __t_tag_20 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_20
									var __t_and_22 bool = false
									if __t_tag_20.Type == 9 && __t_tag_20.IntVal == 3199441748 {
										var __t_tag_21 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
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
						var __t_tag_27 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_27
						var __t_and_45 bool = false
						if __t_tag_27.Type == 9 && __t_tag_27.IntVal == 1896025177 {
							var __t_and_44 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t43 bool
								var __t_sw_43_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_43_0.Type == 9 {
									switch __t_sw_43_0.IntVal {
									case 2887704423:
										var __t_tag_29 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_29
										__t43 = (__t_tag_29.Type == 9 && __t_tag_29.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_43
									case 2101242581:
										var __t_tag_31 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_31
										var __t_and_33 bool = false
										if __t_tag_31.Type == 9 && __t_tag_31.IntVal == 2101242581 {
											var __t_tag_32 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_32
											__t_and_33 = (uint32(__t_tag_32.IntVal) == 902936544)
										}
										__t43 = __t_and_33
										goto end_branch_43
									case 1044667600:
										var __t_tag_35 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_35
										__t43 = (__t_tag_35.Type == 9 && __t_tag_35.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									case 1896025177:
										var __t_tag_37 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_37
										__t43 = (__t_tag_37.Type == 9 && __t_tag_37.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									case 2718035288:
										var __t_tag_39 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_39
										__t43 = (__t_tag_39.Type == 9 && __t_tag_39.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									}
								}
								{
									var __t_tag_40 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_40
									var __t_and_42 bool = false
									if __t_tag_40.Type == 9 && __t_tag_40.IntVal == 3199441748 {
										var __t_tag_41 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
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
						var __t_tag_47 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_47
						var __t_and_65 bool = false
						if __t_tag_47.Type == 9 && __t_tag_47.IntVal == 2718035288 {
							var __t_and_64 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t63 bool
								var __t_sw_63_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_63_0.Type == 9 {
									switch __t_sw_63_0.IntVal {
									case 2887704423:
										var __t_tag_49 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_49
										__t63 = (__t_tag_49.Type == 9 && __t_tag_49.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_63
									case 2101242581:
										var __t_tag_51 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_51
										var __t_and_53 bool = false
										if __t_tag_51.Type == 9 && __t_tag_51.IntVal == 2101242581 {
											var __t_tag_52 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_52
											__t_and_53 = (uint32(__t_tag_52.IntVal) == 902936544)
										}
										__t63 = __t_and_53
										goto end_branch_63
									case 1044667600:
										var __t_tag_55 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_55
										__t63 = (__t_tag_55.Type == 9 && __t_tag_55.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									case 1896025177:
										var __t_tag_57 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_57
										__t63 = (__t_tag_57.Type == 9 && __t_tag_57.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									case 2718035288:
										var __t_tag_59 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_59
										__t63 = (__t_tag_59.Type == 9 && __t_tag_59.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									}
								}
								{
									var __t_tag_60 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_60
									var __t_and_62 bool = false
									if __t_tag_60.Type == 9 && __t_tag_60.IntVal == 3199441748 {
										var __t_tag_61 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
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
					var __t_tag_66 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
					_ = __t_tag_66
					var __t_and_68 bool = false
					if __t_tag_66.Type == 9 && __t_tag_66.IntVal == 3199441748 {
						var __t_tag_67 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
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
		return (x_0.Type == 9 && x_0.IntVal == 2465973597) && ((y_1.Type == 9 && y_1.IntVal == 2465973597) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, "outer"), "required").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0, "outer"), "required").IntVal)))
	}
}

var cache_Main_eqEither2 gopurs_runtime.Value
var once_Main_eqEither2 sync.Once

func Get_Main_eqEither2() gopurs_runtime.Value {
	once_Main_eqEither2.Do(func() {
		cache_Main_eqEither2 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqEither2___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqEither2
}

var cache_Main_showEither2 gopurs_runtime.Value
var once_Main_showEither2 sync.Once

func Get_Main_showEither2() gopurs_runtime.Value {
	once_Main_showEither2.Do(func() {
		cache_Main_showEither2 = func() gopurs_runtime.Value {
			__local_var_0_0 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_outerIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_requiredIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if v_1.Type == 9 && v_1.IntVal == 3711209382 {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_1
					}
				}
				{
					if v_1.Type == 9 && v_1.IntVal == 2465973597 {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_0_0, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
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
	return cache_Main_showEither2
}

var cache_Main_decodeRecord1 gopurs_runtime.Value
var once_Main_decodeRecord1 sync.Once

func Get_Main_decodeRecord1() gopurs_runtime.Value {
	once_Main_decodeRecord1.Do(func() {
		cache_Main_decodeRecord1 = gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_0()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_requiredIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}))), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_outerIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{})
	})
	return cache_Main_decodeRecord1
}

var cache_Main_tailIsSymbol gopurs_runtime.Value
var once_Main_tailIsSymbol sync.Once

func Get_Main_tailIsSymbol() gopurs_runtime.Value {
	once_Main_tailIsSymbol.Do(func() {
		cache_Main_tailIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("tail", 4)
		}))
	})
	return cache_Main_tailIsSymbol
}

var cache_Main_eqRowCons1 gopurs_runtime.Value
var once_Main_eqRowCons1 sync.Once

func Get_Main_eqRowCons1() gopurs_runtime.Value {
	once_Main_eqRowCons1.Do(func() {
		cache_Main_eqRowCons1 = func() gopurs_runtime.Value {
			orig := struct {
				P_eqRecord gopurs_runtime.Value
			}{gopurs_runtime.Func3(func(v_0 gopurs_runtime.Value, ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_1, "tail").IntVal) == (gopurs_runtime.RecordGet(rb_2, "tail").IntVal))
			})}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, orig.P_eqRecord)
		}()
	})
	return cache_Main_eqRowCons1
}

func Call_Main_eqEither3___eq(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) bool {
	{
		if x_0.Type == 9 && x_0.IntVal == 3711209382 {
			var __t_and_70 bool = false
			if y_1.Type == 9 && y_1.IntVal == 3711209382 {
				var __t69 bool
				var __t_sw_69_0 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
				if __t_sw_69_0.Type == 9 {
					switch __t_sw_69_0.IntVal {
					case 2887704423:
						var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_1
						__t69 = (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0))
						goto end_branch_69
					case 2101242581:
						var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_3
						var __t_and_5 bool = false
						if __t_tag_3.Type == 9 && __t_tag_3.IntVal == 2101242581 {
							var __t_tag_4 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0)
							_ = __t_tag_4
							__t_and_5 = (uint32(__t_tag_4.IntVal) == 902936544)
						}
						__t69 = __t_and_5
						goto end_branch_69
					case 1044667600:
						var __t_tag_7 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_7
						var __t_and_25 bool = false
						if __t_tag_7.Type == 9 && __t_tag_7.IntVal == 1044667600 {
							var __t_and_24 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t23 bool
								var __t_sw_23_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_23_0.Type == 9 {
									switch __t_sw_23_0.IntVal {
									case 2887704423:
										var __t_tag_9 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_9
										__t23 = (__t_tag_9.Type == 9 && __t_tag_9.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_23
									case 2101242581:
										var __t_tag_11 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_11
										var __t_and_13 bool = false
										if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 2101242581 {
											var __t_tag_12 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_12
											__t_and_13 = (uint32(__t_tag_12.IntVal) == 902936544)
										}
										__t23 = __t_and_13
										goto end_branch_23
									case 1044667600:
										var __t_tag_15 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_15
										__t23 = (__t_tag_15.Type == 9 && __t_tag_15.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									case 1896025177:
										var __t_tag_17 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_17
										__t23 = (__t_tag_17.Type == 9 && __t_tag_17.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									case 2718035288:
										var __t_tag_19 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_19
										__t23 = (__t_tag_19.Type == 9 && __t_tag_19.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									}
								}
								{
									var __t_tag_20 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_20
									var __t_and_22 bool = false
									if __t_tag_20.Type == 9 && __t_tag_20.IntVal == 3199441748 {
										var __t_tag_21 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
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
						var __t_tag_27 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_27
						var __t_and_45 bool = false
						if __t_tag_27.Type == 9 && __t_tag_27.IntVal == 1896025177 {
							var __t_and_44 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t43 bool
								var __t_sw_43_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_43_0.Type == 9 {
									switch __t_sw_43_0.IntVal {
									case 2887704423:
										var __t_tag_29 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_29
										__t43 = (__t_tag_29.Type == 9 && __t_tag_29.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_43
									case 2101242581:
										var __t_tag_31 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_31
										var __t_and_33 bool = false
										if __t_tag_31.Type == 9 && __t_tag_31.IntVal == 2101242581 {
											var __t_tag_32 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_32
											__t_and_33 = (uint32(__t_tag_32.IntVal) == 902936544)
										}
										__t43 = __t_and_33
										goto end_branch_43
									case 1044667600:
										var __t_tag_35 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_35
										__t43 = (__t_tag_35.Type == 9 && __t_tag_35.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									case 1896025177:
										var __t_tag_37 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_37
										__t43 = (__t_tag_37.Type == 9 && __t_tag_37.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									case 2718035288:
										var __t_tag_39 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_39
										__t43 = (__t_tag_39.Type == 9 && __t_tag_39.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									}
								}
								{
									var __t_tag_40 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_40
									var __t_and_42 bool = false
									if __t_tag_40.Type == 9 && __t_tag_40.IntVal == 3199441748 {
										var __t_tag_41 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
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
						var __t_tag_47 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_47
						var __t_and_65 bool = false
						if __t_tag_47.Type == 9 && __t_tag_47.IntVal == 2718035288 {
							var __t_and_64 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t63 bool
								var __t_sw_63_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_63_0.Type == 9 {
									switch __t_sw_63_0.IntVal {
									case 2887704423:
										var __t_tag_49 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_49
										__t63 = (__t_tag_49.Type == 9 && __t_tag_49.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_63
									case 2101242581:
										var __t_tag_51 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_51
										var __t_and_53 bool = false
										if __t_tag_51.Type == 9 && __t_tag_51.IntVal == 2101242581 {
											var __t_tag_52 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_52
											__t_and_53 = (uint32(__t_tag_52.IntVal) == 902936544)
										}
										__t63 = __t_and_53
										goto end_branch_63
									case 1044667600:
										var __t_tag_55 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_55
										__t63 = (__t_tag_55.Type == 9 && __t_tag_55.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									case 1896025177:
										var __t_tag_57 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_57
										__t63 = (__t_tag_57.Type == 9 && __t_tag_57.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									case 2718035288:
										var __t_tag_59 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_59
										__t63 = (__t_tag_59.Type == 9 && __t_tag_59.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									}
								}
								{
									var __t_tag_60 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_60
									var __t_and_62 bool = false
									if __t_tag_60.Type == 9 && __t_tag_60.IntVal == 3199441748 {
										var __t_tag_61 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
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
					var __t_tag_66 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
					_ = __t_tag_66
					var __t_and_68 bool = false
					if __t_tag_66.Type == 9 && __t_tag_66.IntVal == 3199441748 {
						var __t_tag_67 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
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
		return (x_0.Type == 9 && x_0.IntVal == 2465973597) && ((y_1.Type == 9 && y_1.IntVal == 2465973597) && (((gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, "head").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0, "head").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, "tail").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0, "tail").IntVal))))
	}
}

var cache_Main_eqEither3 gopurs_runtime.Value
var once_Main_eqEither3 sync.Once

func Get_Main_eqEither3() gopurs_runtime.Value {
	once_Main_eqEither3.Do(func() {
		cache_Main_eqEither3 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqEither3___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqEither3
}

var cache_Main_showRecordFieldsConsNil gopurs_runtime.Value
var once_Main_showRecordFieldsConsNil sync.Once

func Get_Main_showRecordFieldsConsNil() gopurs_runtime.Value {
	once_Main_showRecordFieldsConsNil.Do(func() {
		cache_Main_showRecordFieldsConsNil = Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main_showRecordFieldsConsNil
}

var cache_Main_showEither3 gopurs_runtime.Value
var once_Main_showEither3 sync.Once

func Get_Main_showEither3() gopurs_runtime.Value {
	once_Main_showEither3.Do(func() {
		cache_Main_showEither3 = func() gopurs_runtime.Value {
			__local_var_0_0 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_headIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if v_1.Type == 9 && v_1.IntVal == 3711209382 {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_1
					}
				}
				{
					if v_1.Type == 9 && v_1.IntVal == 2465973597 {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_0_0, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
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
	return cache_Main_showEither3
}

func Call_Main_eqRec1___eq(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) bool {
	return (gopurs_runtime.RecordGet(ra_0, "tail").IntVal) == (gopurs_runtime.RecordGet(rb_1, "tail").IntVal)
}

var cache_Main_eqRec1 gopurs_runtime.Value
var once_Main_eqRec1 sync.Once

func Get_Main_eqRec1() gopurs_runtime.Value {
	once_Main_eqRec1.Do(func() {
		cache_Main_eqRec1 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqRec1___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqRec1
}

var cache_Main_showRecord1 gopurs_runtime.Value
var once_Main_showRecord1 sync.Once

func Get_Main_showRecord1() gopurs_runtime.Value {
	once_Main_showRecord1.Do(func() {
		cache_Main_showRecord1 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main_showRecord1
}

func Get_Main_Probe() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_Probe(x_0_box.IntVal))
	})
}

var cache_Main_showProbe gopurs_runtime.Value
var once_Main_showProbe sync.Once

func Get_Main_showProbe() gopurs_runtime.Value {
	once_Main_showProbe.Do(func() {
		cache_Main_showProbe = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}
	})
	return cache_Main_showProbe
}

var cache_Main_showEither4 gopurs_runtime.Value
var once_Main_showEither4 sync.Once

func Get_Main_showEither4() gopurs_runtime.Value {
	once_Main_showEither4.Do(func() {
		cache_Main_showEither4 = func() gopurs_runtime.Value {
			__local_var_0_0 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_bIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_cIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if v_1.Type == 9 && v_1.IntVal == 3711209382 {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_1
					}
				}
				{
					if v_1.Type == 9 && v_1.IntVal == 2465973597 {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_0_0, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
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
	return cache_Main_showEither4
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
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_tail))
		}()
	})
	return cache_Main_sharedTail
}

func Get_Main_object() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_object(gopurs_runtime.UnboxReboxedStructPtrSlice(x_0_box, Rebox_Main_138441832_3103076375))
	})
}

func Call_Main_eqProbe___eq(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) bool {
	return (x_0.IntVal) == (y_1.IntVal)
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

func Call_Main_eqEither4___eq(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) bool {
	{
		if x_0.Type == 9 && x_0.IntVal == 3711209382 {
			var __t_and_70 bool = false
			if y_1.Type == 9 && y_1.IntVal == 3711209382 {
				var __t69 bool
				var __t_sw_69_0 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
				if __t_sw_69_0.Type == 9 {
					switch __t_sw_69_0.IntVal {
					case 2887704423:
						var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_1
						__t69 = (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0))
						goto end_branch_69
					case 2101242581:
						var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_3
						var __t_and_5 bool = false
						if __t_tag_3.Type == 9 && __t_tag_3.IntVal == 2101242581 {
							var __t_tag_4 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0)
							_ = __t_tag_4
							__t_and_5 = (uint32(__t_tag_4.IntVal) == 902936544)
						}
						__t69 = __t_and_5
						goto end_branch_69
					case 1044667600:
						var __t_tag_7 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_7
						var __t_and_25 bool = false
						if __t_tag_7.Type == 9 && __t_tag_7.IntVal == 1044667600 {
							var __t_and_24 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t23 bool
								var __t_sw_23_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_23_0.Type == 9 {
									switch __t_sw_23_0.IntVal {
									case 2887704423:
										var __t_tag_9 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_9
										__t23 = (__t_tag_9.Type == 9 && __t_tag_9.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_23
									case 2101242581:
										var __t_tag_11 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_11
										var __t_and_13 bool = false
										if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 2101242581 {
											var __t_tag_12 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_12
											__t_and_13 = (uint32(__t_tag_12.IntVal) == 902936544)
										}
										__t23 = __t_and_13
										goto end_branch_23
									case 1044667600:
										var __t_tag_15 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_15
										__t23 = (__t_tag_15.Type == 9 && __t_tag_15.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									case 1896025177:
										var __t_tag_17 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_17
										__t23 = (__t_tag_17.Type == 9 && __t_tag_17.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									case 2718035288:
										var __t_tag_19 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_19
										__t23 = (__t_tag_19.Type == 9 && __t_tag_19.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_23
									}
								}
								{
									var __t_tag_20 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_20
									var __t_and_22 bool = false
									if __t_tag_20.Type == 9 && __t_tag_20.IntVal == 3199441748 {
										var __t_tag_21 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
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
						var __t_tag_27 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_27
						var __t_and_45 bool = false
						if __t_tag_27.Type == 9 && __t_tag_27.IntVal == 1896025177 {
							var __t_and_44 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t43 bool
								var __t_sw_43_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_43_0.Type == 9 {
									switch __t_sw_43_0.IntVal {
									case 2887704423:
										var __t_tag_29 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_29
										__t43 = (__t_tag_29.Type == 9 && __t_tag_29.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_43
									case 2101242581:
										var __t_tag_31 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_31
										var __t_and_33 bool = false
										if __t_tag_31.Type == 9 && __t_tag_31.IntVal == 2101242581 {
											var __t_tag_32 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_32
											__t_and_33 = (uint32(__t_tag_32.IntVal) == 902936544)
										}
										__t43 = __t_and_33
										goto end_branch_43
									case 1044667600:
										var __t_tag_35 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_35
										__t43 = (__t_tag_35.Type == 9 && __t_tag_35.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									case 1896025177:
										var __t_tag_37 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_37
										__t43 = (__t_tag_37.Type == 9 && __t_tag_37.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									case 2718035288:
										var __t_tag_39 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_39
										__t43 = (__t_tag_39.Type == 9 && __t_tag_39.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_43
									}
								}
								{
									var __t_tag_40 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_40
									var __t_and_42 bool = false
									if __t_tag_40.Type == 9 && __t_tag_40.IntVal == 3199441748 {
										var __t_tag_41 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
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
						var __t_tag_47 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_47
						var __t_and_65 bool = false
						if __t_tag_47.Type == 9 && __t_tag_47.IntVal == 2718035288 {
							var __t_and_64 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t63 bool
								var __t_sw_63_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_63_0.Type == 9 {
									switch __t_sw_63_0.IntVal {
									case 2887704423:
										var __t_tag_49 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_49
										__t63 = (__t_tag_49.Type == 9 && __t_tag_49.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_63
									case 2101242581:
										var __t_tag_51 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_51
										var __t_and_53 bool = false
										if __t_tag_51.Type == 9 && __t_tag_51.IntVal == 2101242581 {
											var __t_tag_52 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_52
											__t_and_53 = (uint32(__t_tag_52.IntVal) == 902936544)
										}
										__t63 = __t_and_53
										goto end_branch_63
									case 1044667600:
										var __t_tag_55 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_55
										__t63 = (__t_tag_55.Type == 9 && __t_tag_55.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									case 1896025177:
										var __t_tag_57 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_57
										__t63 = (__t_tag_57.Type == 9 && __t_tag_57.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									case 2718035288:
										var __t_tag_59 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_59
										__t63 = (__t_tag_59.Type == 9 && __t_tag_59.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_63
									}
								}
								{
									var __t_tag_60 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_60
									var __t_and_62 bool = false
									if __t_tag_60.Type == 9 && __t_tag_60.IntVal == 3199441748 {
										var __t_tag_61 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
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
					var __t_tag_66 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
					_ = __t_tag_66
					var __t_and_68 bool = false
					if __t_tag_66.Type == 9 && __t_tag_66.IntVal == 3199441748 {
						var __t_tag_67 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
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
		return (x_0.Type == 9 && x_0.IntVal == 2465973597) && ((y_1.Type == 9 && y_1.IntVal == 2465973597) && (((gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, "a").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0, "a").IntVal)) && (((gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, "b").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0, "b").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, "c").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0, "c").IntVal)))))
	}
}

var cache_Main_eqEither4 gopurs_runtime.Value
var once_Main_eqEither4 sync.Once

func Get_Main_eqEither4() gopurs_runtime.Value {
	once_Main_eqEither4.Do(func() {
		cache_Main_eqEither4 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqEither4___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqEither4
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
					__local_var_2_2 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0
					observed_5_3 := Call_Main_observe(__local_var_2_2.IntVal)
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

var cache_Main_gDecodeJsonCons1 gopurs_runtime.Value
var once_Main_gDecodeJsonCons1 sync.Once

func Get_Main_gDecodeJsonCons1() gopurs_runtime.Value {
	once_Main_gDecodeJsonCons1.Do(func() {
		cache_Main_gDecodeJsonCons1 = Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_2())
	})
	return cache_Main_gDecodeJsonCons1
}

var cache_Main_decodeTracked gopurs_runtime.Value
var once_Main_decodeTracked sync.Once

func Get_Main_decodeTracked() gopurs_runtime.Value {
	once_Main_decodeTracked.Do(func() {
		cache_Main_decodeTracked = gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_2()), gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_2()), gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_2()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_cIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), Get_Main_bIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), Get_Main_aIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}), "decodeJson")
	})
	return cache_Main_decodeTracked
}

func Get_Main_tailResult() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_tailResult(v_0_box)
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
					orig := _v.V1
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_tail))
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
		cache_Main_customTailDecoder = gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(value_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return func() gopurs_runtime.Value {
				_v := Call_Main_tailResult(gopurs_runtime.Value{})
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
						orig := _v.V1
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_tail))
					}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
		})}))}
	})
	return cache_Main_customTailDecoder
}

var cache_Main_gDecodeJsonCons2 gopurs_runtime.Value
var once_Main_gDecodeJsonCons2 sync.Once

func Get_Main_gDecodeJsonCons2() gopurs_runtime.Value {
	once_Main_gDecodeJsonCons2.Do(func() {
		cache_Main_gDecodeJsonCons2 = gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_0()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main_customTailDecoder()))}, Get_Main_headIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main_gDecodeJsonCons2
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
		__local_var_3_3 := gopurs_runtime.Apply(Get_Main_decodeTracked(), Call_Main_object([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(3.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(2.0))})}))
		result_4_4 := Call_Main_eqEither4___eq(__local_var_3_3, func() gopurs_runtime.Value {
			_v := __local_var_2_2
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_1914836579(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}())
		_ = result_4_4
		__local_var_5_5 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_bIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_cIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_5_5
		var __t7 string
		{
			if __local_var_3_3.Type == 9 && __local_var_3_3.IntVal == 3711209382 {
				__t7 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_3.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_7
			}
		}
		{
			if __local_var_3_3.Type == 9 && __local_var_3_3.IntVal == 2465973597 {
				__t7 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_5_5, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_3.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_7
			}
		}
		{
			__t7 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_7:
		message_6_6 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_bIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_cIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), BoxRec_Main_1914836579(__local_var_2_2.V1)).StrVal(), ")\x0aActual:   ", __t7)
		__local_var_7_8 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_6_6))
		_ = __local_var_7_8
		var __t11 gopurs_runtime.Value
		if (result_4_4) != (true) {
			__t11 = gopurs_runtime.Apply(__local_var_7_8, gopurs_runtime.Value{})
		} else {
			__t11 = Get_Data_Unit_unit()
		}
		_dollar___unused_8_10 := __t11
		_ = _dollar___unused_8_10
		__ffi_effect_arg_13 := message_6_6
		__ffi_effect_arg_14 := result_4_4
		_dollar___unused_8_9 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_13, __ffi_effect_arg_14)
		_ = _dollar___unused_8_9
		refRd_st_17 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_17.Mu.Lock()
		refRd_val_17 := refRd_st_17.Val
		refRd_st_17.Mu.Unlock()
		actual_9_16 := refRd_val_17
		__local_var_10_18 := []int64{int64(1), int64(2), int64(3)}
		arrayEq_arg_20 := actual_9_16
		_ = arrayEq_arg_20
		arrayEq_arg_21 := __local_var_10_18
		_ = arrayEq_arg_21
		result_11_19 := func() bool {
			arrayEq_leftValue := arrayEq_arg_20
			arrayEq_rightValue := arrayEq_arg_21
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_11_19
		message_12_22 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_10_18)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_9_16).StrVal())
		__local_var_13_23 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_22))
		_ = __local_var_13_23
		var __t25 gopurs_runtime.Value
		if (result_11_19) != (true) {
			__t25 = gopurs_runtime.Apply(__local_var_13_23, gopurs_runtime.Value{})
		} else {
			__t25 = Get_Data_Unit_unit()
		}
		_dollar___unused_14_24 := __t25
		_ = _dollar___unused_14_24
		__ffi_effect_arg_27 := message_12_22
		__ffi_effect_arg_28 := result_11_19
		_dollar___unused_9_15 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_27, __ffi_effect_arg_28)
		_ = _dollar___unused_9_15
		refWr_st_30 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_30.Mu.Lock()
		refWr_st_30.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_30.Mu.Unlock()
		__local_var_11_31 := gopurs_runtime.Apply(Get_Main_decodeTracked(), Call_Main_object([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(-2.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(-3.0))})}))
		result_12_32 := Call_Main_eqEither4___eq(__local_var_11_31, gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "b", gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "negative probe"}))}}))}}))})
		_ = result_12_32
		__local_var_13_33 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_bIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_cIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_13_33
		var __t35 string
		{
			if __local_var_11_31.Type == 9 && __local_var_11_31.IntVal == 3711209382 {
				__t35 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_31.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_35
			}
		}
		{
			if __local_var_11_31.Type == 9 && __local_var_11_31.IntVal == 2465973597 {
				__t35 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_13_33, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_11_31.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_35
			}
		}
		{
			__t35 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_35:
		message_14_34 := gopurs_runtime.ConcatString4("Expected: (Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "b", gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "negative probe"}))}}))}).StrVal(), ")\x0aActual:   ", __t35)
		__local_var_15_36 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_34))
		_ = __local_var_15_36
		var __t39 gopurs_runtime.Value
		if (result_12_32) != (true) {
			__t39 = gopurs_runtime.Apply(__local_var_15_36, gopurs_runtime.Value{})
		} else {
			__t39 = Get_Data_Unit_unit()
		}
		_dollar___unused_16_38 := __t39
		_ = _dollar___unused_16_38
		__ffi_effect_arg_41 := message_14_34
		__ffi_effect_arg_42 := result_12_32
		_dollar___unused_16_37 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_41, __ffi_effect_arg_42)
		_ = _dollar___unused_16_37
		refRd_st_45 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_45.Mu.Lock()
		refRd_val_45 := refRd_st_45.Val
		refRd_st_45.Mu.Unlock()
		actual_17_44 := refRd_val_45
		__local_var_18_46 := []int64{int64(1), int64(-2)}
		arrayEq_arg_48 := actual_17_44
		_ = arrayEq_arg_48
		arrayEq_arg_49 := __local_var_18_46
		_ = arrayEq_arg_49
		result_19_47 := func() bool {
			arrayEq_leftValue := arrayEq_arg_48
			arrayEq_rightValue := arrayEq_arg_49
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_19_47
		message_20_50 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_18_46)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_17_44).StrVal())
		__local_var_21_51 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_50))
		_ = __local_var_21_51
		var __t53 gopurs_runtime.Value
		if (result_19_47) != (true) {
			__t53 = gopurs_runtime.Apply(__local_var_21_51, gopurs_runtime.Value{})
		} else {
			__t53 = Get_Data_Unit_unit()
		}
		_dollar___unused_22_52 := __t53
		_ = _dollar___unused_22_52
		__ffi_effect_arg_55 := message_20_50
		__ffi_effect_arg_56 := result_19_47
		_dollar___unused_17_43 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_55, __ffi_effect_arg_56)
		_ = _dollar___unused_17_43
		refWr_st_58 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_58.Mu.Lock()
		refWr_st_58.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_58.Mu.Unlock()
		__local_var_19_59 := gopurs_runtime.Apply(Get_Main_decodeTracked(), Call_Main_object([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(3.0))})}))
		result_20_60 := Call_Main_eqEither4___eq(__local_var_19_59, gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "b", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}}))})
		_ = result_20_60
		__local_var_21_61 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_bIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_cIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_21_61
		var __t63 string
		{
			if __local_var_19_59.Type == 9 && __local_var_19_59.IntVal == 3711209382 {
				__t63 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_59.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_63
			}
		}
		{
			if __local_var_19_59.Type == 9 && __local_var_19_59.IntVal == 2465973597 {
				__t63 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_21_61, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_19_59.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_63
			}
		}
		{
			__t63 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_63:
		message_22_62 := gopurs_runtime.ConcatString4("Expected: (Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "b", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}).StrVal(), ")\x0aActual:   ", __t63)
		__local_var_23_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_62))
		_ = __local_var_23_64
		var __t67 gopurs_runtime.Value
		if (result_20_60) != (true) {
			__t67 = gopurs_runtime.Apply(__local_var_23_64, gopurs_runtime.Value{})
		} else {
			__t67 = Get_Data_Unit_unit()
		}
		_dollar___unused_24_66 := __t67
		_ = _dollar___unused_24_66
		__ffi_effect_arg_69 := message_22_62
		__ffi_effect_arg_70 := result_20_60
		_dollar___unused_24_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
		_ = _dollar___unused_24_65
		refRd_st_73 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_73.Mu.Lock()
		refRd_val_73 := refRd_st_73.Val
		refRd_st_73.Mu.Unlock()
		actual_25_72 := refRd_val_73
		__local_var_26_74 := []int64{int64(1)}
		arrayEq_arg_76 := actual_25_72
		_ = arrayEq_arg_76
		arrayEq_arg_77 := __local_var_26_74
		_ = arrayEq_arg_77
		result_27_75 := func() bool {
			arrayEq_leftValue := arrayEq_arg_76
			arrayEq_rightValue := arrayEq_arg_77
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_27_75
		message_28_78 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_26_74)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_25_72).StrVal())
		__local_var_29_79 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_78))
		_ = __local_var_29_79
		var __t81 gopurs_runtime.Value
		if (result_27_75) != (true) {
			__t81 = gopurs_runtime.Apply(__local_var_29_79, gopurs_runtime.Value{})
		} else {
			__t81 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_80 := __t81
		_ = _dollar___unused_30_80
		__ffi_effect_arg_83 := message_28_78
		__ffi_effect_arg_84 := result_27_75
		_dollar___unused_25_71 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_83, __ffi_effect_arg_84)
		_ = _dollar___unused_25_71
		__local_var_26_85 := struct {
			V0 gopurs_runtime.Value
			V1 GRec_Main_3800375352
			V2 bool
		}{gopurs_runtime.Value{}, GRec_Main_3800375352{int64(7), struct {
			V0 int64
			V1 bool
		}{int64(0), false}}, true}
		_ = __local_var_26_85
		__local_var_27_86 := gopurs_runtime.Apply(Get_Main___json_schema_0(), Call_Main_object([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(7.0))})}))
		result_28_87 := Call_Main_eqEither1___eq(__local_var_27_86, func() gopurs_runtime.Value {
			_v := __local_var_26_85
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_3800375352(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}())
		_ = result_28_87
		__local_var_29_88 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_bIsSymbol(), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func(func(v_29 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t89 gopurs_runtime.Value
			{
				if v_29.Type == 9 && v_29.IntVal == 930809136 && v_29.UnsafePtr != nil {
					__t89 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_29.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_89
				}
			}
			{
				if v_29.Type == 9 && v_29.IntVal == 930809136 && v_29.UnsafePtr == nil {
					__t89 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_89
				}
			}
			{
				__t89 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_89:
			return __t89
		}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_29_88
		var __t92 string
		{
			if __local_var_27_86.Type == 9 && __local_var_27_86.IntVal == 3711209382 {
				__t92 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_27_86.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_92
			}
		}
		{
			if __local_var_27_86.Type == 9 && __local_var_27_86.IntVal == 2465973597 {
				__t92 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_29_88, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_27_86.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_92
			}
		}
		{
			__t92 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_92:
		message_30_90 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_bIsSymbol(), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func(func(v_30 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t91 gopurs_runtime.Value
			{
				if v_30.Type == 9 && v_30.IntVal == 930809136 && v_30.UnsafePtr != nil {
					__t91 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_30.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_91
				}
			}
			{
				if v_30.Type == 9 && v_30.IntVal == 930809136 && v_30.UnsafePtr == nil {
					__t91 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_91
				}
			}
			{
				__t91 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_91:
			return __t91
		}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), BoxRec_Main_3800375352(__local_var_26_85.V1)).StrVal(), ")\x0aActual:   ", __t92)
		__local_var_31_93 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_90))
		_ = __local_var_31_93
		var __t96 gopurs_runtime.Value
		if (result_28_87) != (true) {
			__t96 = gopurs_runtime.Apply(__local_var_31_93, gopurs_runtime.Value{})
		} else {
			__t96 = Get_Data_Unit_unit()
		}
		_dollar___unused_32_95 := __t96
		_ = _dollar___unused_32_95
		__ffi_effect_arg_98 := message_30_90
		__ffi_effect_arg_99 := result_28_87
		_dollar___unused_32_94 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_98, __ffi_effect_arg_99)
		_ = _dollar___unused_32_94
		__local_var_33_100 := struct {
			V0 gopurs_runtime.Value
			V1 GRec_Main_3800375352
			V2 bool
		}{gopurs_runtime.Value{}, GRec_Main_3800375352{int64(7), struct {
			V0 int64
			V1 bool
		}{int64(0), false}}, true}
		_ = __local_var_33_100
		__local_var_34_101 := gopurs_runtime.Apply(Get_Main___json_schema_1(), Call_Main_object([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(7.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Get_Data_Argonaut_Core_jsonNull()})}))
		result_35_102 := Call_Main_eqEither1___eq(__local_var_34_101, func() gopurs_runtime.Value {
			_v := __local_var_33_100
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_3800375352(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}())
		_ = result_35_102
		__local_var_36_103 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_bIsSymbol(), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func(func(v_36 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t104 gopurs_runtime.Value
			{
				if v_36.Type == 9 && v_36.IntVal == 930809136 && v_36.UnsafePtr != nil {
					__t104 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_36.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_104
				}
			}
			{
				if v_36.Type == 9 && v_36.IntVal == 930809136 && v_36.UnsafePtr == nil {
					__t104 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_104
				}
			}
			{
				__t104 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_104:
			return __t104
		}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_36_103
		var __t107 string
		{
			if __local_var_34_101.Type == 9 && __local_var_34_101.IntVal == 3711209382 {
				__t107 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_34_101.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_107
			}
		}
		{
			if __local_var_34_101.Type == 9 && __local_var_34_101.IntVal == 2465973597 {
				__t107 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_36_103, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_34_101.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_107
			}
		}
		{
			__t107 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_107:
		message_37_105 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_bIsSymbol(), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func(func(v_37 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t106 gopurs_runtime.Value
			{
				if v_37.Type == 9 && v_37.IntVal == 930809136 && v_37.UnsafePtr != nil {
					__t106 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_37.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_106
				}
			}
			{
				if v_37.Type == 9 && v_37.IntVal == 930809136 && v_37.UnsafePtr == nil {
					__t106 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_106
				}
			}
			{
				__t106 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_106:
			return __t106
		}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), BoxRec_Main_3800375352(__local_var_33_100.V1)).StrVal(), ")\x0aActual:   ", __t107)
		__local_var_38_108 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_37_105))
		_ = __local_var_38_108
		var __t111 gopurs_runtime.Value
		if (result_35_102) != (true) {
			__t111 = gopurs_runtime.Apply(__local_var_38_108, gopurs_runtime.Value{})
		} else {
			__t111 = Get_Data_Unit_unit()
		}
		_dollar___unused_39_110 := __t111
		_ = _dollar___unused_39_110
		__ffi_effect_arg_113 := message_37_105
		__ffi_effect_arg_114 := result_35_102
		_dollar___unused_39_109 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_113, __ffi_effect_arg_114)
		_ = _dollar___unused_39_109
		__local_var_40_115 := gopurs_runtime.Apply(Get_Main___json_schema_2(), Call_Main_object([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "outer", Call_Main_object([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{})})}))
		result_41_116 := Call_Main_eqEither2___eq(__local_var_40_115, gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "outer", gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "required", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}}))}}))})
		_ = result_41_116
		__local_var_42_117 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_outerIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_requiredIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))
		_ = __local_var_42_117
		var __t119 string
		{
			if __local_var_40_115.Type == 9 && __local_var_40_115.IntVal == 3711209382 {
				__t119 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_40_115.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_119
			}
		}
		{
			if __local_var_40_115.Type == 9 && __local_var_40_115.IntVal == 2465973597 {
				__t119 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_42_117, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_40_115.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_119
			}
		}
		{
			__t119 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_119:
		message_43_118 := gopurs_runtime.ConcatString4("Expected: (Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "outer", gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "required", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}}))}).StrVal(), ")\x0aActual:   ", __t119)
		__local_var_44_120 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_43_118))
		_ = __local_var_44_120
		var __t123 gopurs_runtime.Value
		if (result_41_116) != (true) {
			__t123 = gopurs_runtime.Apply(__local_var_44_120, gopurs_runtime.Value{})
		} else {
			__t123 = Get_Data_Unit_unit()
		}
		_dollar___unused_45_122 := __t123
		_ = _dollar___unused_45_122
		__ffi_effect_arg_125 := message_43_118
		__ffi_effect_arg_126 := result_41_116
		_dollar___unused_45_121 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_125, __ffi_effect_arg_126)
		_ = _dollar___unused_45_121
		refWr_st_128 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_128.Mu.Lock()
		refWr_st_128.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_128.Mu.Unlock()
		first_47_129 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
			_v := Call_Main_decodeCustom(Call_Foreign_Object_singleton__2505508685("head", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))))
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}())
		second_48_130 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
			_v := Call_Main_decodeCustom(Call_Foreign_Object_singleton__2505508685("head", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(2.0))))
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}())
		_ = second_48_130
		refRd_st_133 := gopurs_runtime.AsEffectRef(first_47_129)
		refRd_st_133.Mu.Lock()
		refRd_val_133 := refRd_st_133.Val
		refRd_st_133.Mu.Unlock()
		actual_49_132 := refRd_val_133
		__local_var_50_134 := struct {
			V0 gopurs_runtime.Value
			V1 GRec_Main_617181510
			V2 bool
		}{gopurs_runtime.Value{}, GRec_Main_617181510{int64(1), int64(41)}, true}
		_ = __local_var_50_134
		result_51_135 := Call_Main_eqEither3___eq(actual_49_132, func() gopurs_runtime.Value {
			_v := __local_var_50_134
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}())
		_ = result_51_135
		__local_var_52_136 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_headIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_52_136
		var __t138 string
		{
			if actual_49_132.Type == 9 && actual_49_132.IntVal == 3711209382 {
				__t138 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(actual_49_132.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_138
			}
		}
		{
			if actual_49_132.Type == 9 && actual_49_132.IntVal == 2465973597 {
				__t138 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_52_136, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(actual_49_132.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_138
			}
		}
		{
			__t138 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_138:
		message_53_137 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_headIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), BoxRec_Main_617181510(__local_var_50_134.V1)).StrVal(), ")\x0aActual:   ", __t138)
		__local_var_54_139 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_137))
		_ = __local_var_54_139
		var __t141 gopurs_runtime.Value
		if (result_51_135) != (true) {
			__t141 = gopurs_runtime.Apply(__local_var_54_139, gopurs_runtime.Value{})
		} else {
			__t141 = Get_Data_Unit_unit()
		}
		_dollar___unused_55_140 := __t141
		_ = _dollar___unused_55_140
		__ffi_effect_arg_143 := message_53_137
		__ffi_effect_arg_144 := result_51_135
		_dollar___unused_49_131 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_143, __ffi_effect_arg_144)
		_ = _dollar___unused_49_131
		refRd_st_147 := gopurs_runtime.AsEffectRef(second_48_130)
		refRd_st_147.Mu.Lock()
		refRd_val_147 := refRd_st_147.Val
		refRd_st_147.Mu.Unlock()
		actual_50_146 := refRd_val_147
		__local_var_51_148 := struct {
			V0 gopurs_runtime.Value
			V1 GRec_Main_617181510
			V2 bool
		}{gopurs_runtime.Value{}, GRec_Main_617181510{int64(2), int64(41)}, true}
		_ = __local_var_51_148
		result_52_149 := Call_Main_eqEither3___eq(actual_50_146, func() gopurs_runtime.Value {
			_v := __local_var_51_148
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}())
		_ = result_52_149
		__local_var_53_150 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_headIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_53_150
		var __t152 string
		{
			if actual_50_146.Type == 9 && actual_50_146.IntVal == 3711209382 {
				__t152 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(actual_50_146.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_152
			}
		}
		{
			if actual_50_146.Type == 9 && actual_50_146.IntVal == 2465973597 {
				__t152 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_53_150, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(actual_50_146.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_152
			}
		}
		{
			__t152 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_152:
		message_54_151 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_headIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), BoxRec_Main_617181510(__local_var_51_148.V1)).StrVal(), ")\x0aActual:   ", __t152)
		__local_var_55_153 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_54_151))
		_ = __local_var_55_153
		var __t155 gopurs_runtime.Value
		if (result_52_149) != (true) {
			__t155 = gopurs_runtime.Apply(__local_var_55_153, gopurs_runtime.Value{})
		} else {
			__t155 = Get_Data_Unit_unit()
		}
		_dollar___unused_56_154 := __t155
		_ = _dollar___unused_56_154
		__ffi_effect_arg_157 := message_54_151
		__ffi_effect_arg_158 := result_52_149
		_dollar___unused_50_145 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_157, __ffi_effect_arg_158)
		_ = _dollar___unused_50_145
		__callback_fn_160 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
		__callback_arg_161 := GRec_Main_161955699{int64(41)}
		__callback_fn_162 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
		__callback_arg_163 := func() struct {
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
		__ffi_effect_arg_164 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_161955699) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_161)
			}
			return gopurs_runtime.Apply(__callback_fn_160, func() gopurs_runtime.Value {
				orig := __callback_arg_161
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_tail))
			}())
		}(gopurs_runtime.FunctionData[func(GRec_Main_161955699) gopurs_runtime.Value](__callback_fn_160)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_161955699) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_163)
			}
			return gopurs_runtime.Apply(__callback_fn_162, func() gopurs_runtime.Value {
				orig := __callback_arg_163
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_tail))
			}())
		}(gopurs_runtime.FunctionData[func(GRec_Main_161955699) gopurs_runtime.Value](__callback_fn_162)).StrVal())
		__ffi_effect_arg_165 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_164, __ffi_effect_arg_165)
		__callback_fn_167 := Get_Record_Unsafe_unsafeHas()
		__callback_arg_168 := "head"
		__callback_arg_169 := func() struct {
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
		__local_var_52_166 := (func(__native_callback func(string, GRec_Main_161955699) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_168, __callback_arg_169)
			}
			return gopurs_runtime.Apply2(__callback_fn_167, gopurs_runtime.Str(__callback_arg_168), func() gopurs_runtime.Value {
				orig := __callback_arg_169
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_tail))
			}())
		}(gopurs_runtime.FunctionData[func(string, GRec_Main_161955699) gopurs_runtime.Value](__callback_fn_167)).IntVal) != (0)
		result_53_170 := (__local_var_52_166) != (true)
		_ = result_53_170
		var __t172 string
		{
			if __local_var_52_166 {
				__t172 = "Expected: false\x0aActual:   true"
				goto end_branch_172
			}
		}
		{
			__t172 = "Expected: false\x0aActual:   false"
		}
	end_branch_172:
		message_54_171 := __t172
		__local_var_55_173 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_54_171))
		_ = __local_var_55_173
		var __t176 gopurs_runtime.Value
		if (result_53_170) != (true) {
			__t176 = gopurs_runtime.Apply(__local_var_55_173, gopurs_runtime.Value{})
		} else {
			__t176 = Get_Data_Unit_unit()
		}
		_dollar___unused_56_175 := __t176
		_ = _dollar___unused_56_175
		__ffi_effect_arg_178 := message_54_171
		__ffi_effect_arg_179 := result_53_170
		_dollar___unused_56_174 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_178, __ffi_effect_arg_179)
		_ = _dollar___unused_56_174
		refRd_st_182 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_182.Mu.Lock()
		refRd_val_182 := refRd_st_182.Val
		refRd_st_182.Mu.Unlock()
		actual_57_181 := refRd_val_182
		__local_var_58_183 := []int64{int64(100), int64(100)}
		arrayEq_arg_185 := actual_57_181
		_ = arrayEq_arg_185
		arrayEq_arg_186 := __local_var_58_183
		_ = arrayEq_arg_186
		result_59_184 := func() bool {
			arrayEq_leftValue := arrayEq_arg_185
			arrayEq_rightValue := arrayEq_arg_186
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_59_184
		message_60_187 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_58_183)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_57_181).StrVal())
		__local_var_61_188 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_60_187))
		_ = __local_var_61_188
		var __t190 gopurs_runtime.Value
		if (result_59_184) != (true) {
			__t190 = gopurs_runtime.Apply(__local_var_61_188, gopurs_runtime.Value{})
		} else {
			__t190 = Get_Data_Unit_unit()
		}
		_dollar___unused_62_189 := __t190
		_ = _dollar___unused_62_189
		__ffi_effect_arg_192 := message_60_187
		__ffi_effect_arg_193 := result_59_184
		_dollar___unused_57_180 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_192, __ffi_effect_arg_193)
		_ = _dollar___unused_57_180
		refWr_st_195 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_195.Mu.Lock()
		refWr_st_195.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_195.Mu.Unlock()
		__local_var_59_196 := Call_Main_decodeCustom(Get_Foreign_Object_empty())
		_ = __local_var_59_196
		result_60_197 := Call_Main_eqEither3___eq(func() gopurs_runtime.Value {
			_v := __local_var_59_196
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "head", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}}))})
		_ = result_60_197
		__local_var_61_198 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_headIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_61_198
		var __t200 string
		if !(__local_var_59_196.V2) {
			__t200 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, __local_var_59_196.V0).StrVal(), ")")
		} else {
			__t200 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_61_198, "show"), BoxRec_Main_617181510(__local_var_59_196.V1)).StrVal(), ")")
		}
		message_62_199 := gopurs_runtime.ConcatString4("Expected: (Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "head", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}).StrVal(), ")\x0aActual:   ", __t200)
		__local_var_63_201 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_62_199))
		_ = __local_var_63_201
		var __t204 gopurs_runtime.Value
		if (result_60_197) != (true) {
			__t204 = gopurs_runtime.Apply(__local_var_63_201, gopurs_runtime.Value{})
		} else {
			__t204 = Get_Data_Unit_unit()
		}
		_dollar___unused_64_203 := __t204
		_ = _dollar___unused_64_203
		__ffi_effect_arg_206 := message_62_199
		__ffi_effect_arg_207 := result_60_197
		_dollar___unused_64_202 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_206, __ffi_effect_arg_207)
		_ = _dollar___unused_64_202
		refRd_st_210 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_210.Mu.Lock()
		refRd_val_210 := refRd_st_210.Val
		refRd_st_210.Mu.Unlock()
		actual_65_209 := refRd_val_210
		arrayEq_arg_212 := actual_65_209
		_ = arrayEq_arg_212
		arrayEq_arg_213 := []int64{}
		_ = arrayEq_arg_213
		result_66_211 := func() bool {
			arrayEq_leftValue := arrayEq_arg_212
			arrayEq_rightValue := arrayEq_arg_213
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_66_211
		message_67_214 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_65_209).StrVal())
		__local_var_68_215 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_67_214))
		_ = __local_var_68_215
		var __t217 gopurs_runtime.Value
		if (result_66_211) != (true) {
			__t217 = gopurs_runtime.Apply(__local_var_68_215, gopurs_runtime.Value{})
		} else {
			__t217 = Get_Data_Unit_unit()
		}
		_dollar___unused_69_216 := __t217
		_ = _dollar___unused_69_216
		__ffi_effect_arg_219 := message_67_214
		__ffi_effect_arg_220 := result_66_211
		_dollar___unused_65_208 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_219, __ffi_effect_arg_220)
		_ = _dollar___unused_65_208
		__ffi_effect_arg_222 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_222)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))})
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Argonaut_Decode_Class_decodeFieldMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))})
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main_decodeProbe()))})
	})
	return cache_Main___cached_dict_2
}

var cache_Main___json_schema_0_source gopurs_runtime.Value
var once_Main___json_schema_0_source sync.Once

func Get_Main___json_schema_0_source() gopurs_runtime.Value {
	once_Main___json_schema_0_source.Do(func() {
		cache_Main___json_schema_0_source = gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_0()), gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_1()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_bIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), Get_Main_aIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}), "decodeJson")
	})
	return cache_Main___json_schema_0_source
}

var cache_Main___json_schema_1_source gopurs_runtime.Value
var once_Main___json_schema_1_source sync.Once

func Get_Main___json_schema_1_source() gopurs_runtime.Value {
	once_Main___json_schema_1_source.Do(func() {
		cache_Main___json_schema_1_source = gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_0()), gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_1()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_bIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), Get_Main_aIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}), "decodeJson")
	})
	return cache_Main___json_schema_1_source
}

var cache_Main___json_schema_2_source gopurs_runtime.Value
var once_Main___json_schema_2_source sync.Once

func Get_Main___json_schema_2_source() gopurs_runtime.Value {
	once_Main___json_schema_2_source.Do(func() {
		cache_Main___json_schema_2_source = gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_0()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_requiredIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}))), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_outerIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}), "decodeJson")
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

func Call_Main_eqEither(dictEq1_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_1 gopurs_runtime.Value, y_2 gopurs_runtime.Value) gopurs_runtime.Value {
		{
			if x_1.Type == 9 && x_1.IntVal == 3711209382 {
				var __t_and_16 bool = false
				if y_2.Type == 9 && y_2.IntVal == 3711209382 {
					var __t15 bool
					var __t_sw_15_0 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0
					if __t_sw_15_0.Type == 9 {
						switch __t_sw_15_0.IntVal {
						case 2887704423:
							var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
							_ = __t_tag_1
							__t15 = (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V0))
							goto end_branch_15
						case 2101242581:
							var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
							_ = __t_tag_3
							var __t_and_5 bool = false
							if __t_tag_3.Type == 9 && __t_tag_3.IntVal == 2101242581 {
								var __t_tag_4 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V0)
								_ = __t_tag_4
								__t_and_5 = (uint32(__t_tag_4.IntVal) == 902936544)
							}
							__t15 = __t_and_5
							goto end_branch_15
						case 1044667600:
							var __t_tag_7 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
							_ = __t_tag_7
							__t15 = (__t_tag_7.Type == 9 && __t_tag_7.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V1).IntVal) != (0)))
							goto end_branch_15
						case 1896025177:
							var __t_tag_9 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
							_ = __t_tag_9
							__t15 = (__t_tag_9.Type == 9 && __t_tag_9.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V1).IntVal) != (0)))
							goto end_branch_15
						case 2718035288:
							var __t_tag_11 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
							_ = __t_tag_11
							__t15 = (__t_tag_11.Type == 9 && __t_tag_11.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V1).IntVal) != (0)))
							goto end_branch_15
						}
					}
					{
						var __t_tag_12 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0
						_ = __t_tag_12
						var __t_and_14 bool = false
						if __t_tag_12.Type == 9 && __t_tag_12.IntVal == 3199441748 {
							var __t_tag_13 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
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
			return gopurs_runtime.Bool((x_1.Type == 9 && x_1.IntVal == 2465973597) && ((y_2.Type == 9 && y_2.IntVal == 2465973597) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq1_0, "eq"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0).IntVal) != (0))))
		}
	})}))}
}

func Call_Main_showEither(dictShow1_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
		{
			if v_1.Type == 9 && v_1.IntVal == 3711209382 {
				return gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
			}
		}
		{
			if v_1.Type == 9 && v_1.IntVal == 2465973597 {
				return gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictShow1_0, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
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

func Call_Main_object(x_0 []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) gopurs_runtime.Value {
	return Data_Argonaut_Core_FromObject_nativeWorker(gopurs_runtime.Apply(Get_Foreign_Object_runST(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		s_1_0 := gopurs_runtime.Apply(Get_Foreign_Object_ST_go__new(), gopurs_runtime.Value{})
		_dollar___unused_2_1 := gopurs_runtime.Apply3(Get_Control_Monad_ST_Internal_foreach(), gopurs_runtime.UncurriedApp2(Get_Data_Array_fromFoldableImpl(), Get_Data_Foldable_foldrArray(), gopurs_runtime.BoxReboxedStructPtrSlice(x_0, 2339352186, Rebox_Main_3103076375_138441832)), gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				__local_var_3_2 := gopurs_runtime.Apply3(Get_Foreign_Object_ST_poke(), gopurs_runtime.NormalizeStringValue((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_2.UnsafePtr).V0), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_2.UnsafePtr).V1, s_1_0)
				__local_var_4_3 := gopurs_runtime.Apply(__local_var_3_2, gopurs_runtime.Value{})
				_ = __local_var_4_3
				return Get_Data_Unit_unit()
			})
		}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_1
		return s_1_0
	})))
}

func Call_Main_observe(value_0 int64) int64 {
	refMod_ref_1 := Get_Main_calls()
	__local_var_1_0 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		refMod_st_1.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_1, gopurs_runtime.IntArray([]int64{value_0}))
		refMod_val_1 := gopurs_runtime.Value{}
		refMod_st_1.Mu.Unlock()
		return refMod_val_1
	}
	return gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_2_2 := __local_var_1_0(gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		return gopurs_runtime.Int(value_0)
	})).IntVal
}

func Call_Main_tailResult(v_0 gopurs_runtime.Value) struct {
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
		_v := gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_0()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main_customTailDecoder()))}, Get_Main_headIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), "gDecodeJson"), value_0, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil})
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

func Rebox_Main_3103076375_138441832(in *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Str(in.V0)
	out.V1 = in.V1
	return out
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
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_7, gopurs_runtime.Int(orig.P_a), gopurs_runtime.Int(orig.P_b), gopurs_runtime.Int(orig.P_c))
}

func BoxRec_Main_3800375352(orig GRec_Main_3800375352) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_8, gopurs_runtime.Int(orig.P_a), func() gopurs_runtime.Value {
		_v := orig.P_b
		if _v.V1 {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)})}
		}
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
	}())
}

func BoxRec_Main_617181510(orig GRec_Main_617181510) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_9, gopurs_runtime.Int(orig.P_head), gopurs_runtime.Int(orig.P_tail))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("show")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys1("eqRecord")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys1("tail")

var GopursRecordKeys_4d61696e_4 = gopurs_runtime.InternRecordKeys2("b", "a")

var GopursRecordKeys_4d61696e_5 = gopurs_runtime.InternRecordKeys1("outer")

var GopursRecordKeys_4d61696e_6 = gopurs_runtime.InternRecordKeys1("required")

var GopursRecordKeys_4d61696e_7 = gopurs_runtime.InternRecordKeys3("a", "b", "c")

var GopursRecordKeys_4d61696e_8 = gopurs_runtime.InternRecordKeys2("a", "b")

var GopursRecordKeys_4d61696e_9 = gopurs_runtime.InternRecordKeys2("head", "tail")
