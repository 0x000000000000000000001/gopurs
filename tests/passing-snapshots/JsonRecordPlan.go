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
			var __t_and_79 bool = false
			if y_1.Type == 9 && y_1.IntVal == 3711209382 {
				var __t78 bool
				var __t_sw_78_0 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
				if __t_sw_78_0.Type == 9 {
					switch __t_sw_78_0.IntVal {
					case 2887704423:
						var __t_tag_13 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_13
						__t78 = (__t_tag_13.Type == 9 && __t_tag_13.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0))
						goto end_branch_78
					case 2101242581:
						var __t_tag_15 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_15
						var __t_and_17 bool = false
						if __t_tag_15.Type == 9 && __t_tag_15.IntVal == 2101242581 {
							var __t_tag_16 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0)
							_ = __t_tag_16
							__t_and_17 = (uint32(__t_tag_16.IntVal) == 902936544)
						}
						__t78 = __t_and_17
						goto end_branch_78
					case 1044667600:
						var __t_tag_19 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_19
						var __t_and_37 bool = false
						if __t_tag_19.Type == 9 && __t_tag_19.IntVal == 1044667600 {
							var __t_and_36 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t35 bool
								var __t_sw_35_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_35_0.Type == 9 {
									switch __t_sw_35_0.IntVal {
									case 2887704423:
										var __t_tag_24 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_24
										__t35 = (__t_tag_24.Type == 9 && __t_tag_24.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_35
									case 2101242581:
										var __t_tag_26 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_26
										var __t_and_28 bool = false
										if __t_tag_26.Type == 9 && __t_tag_26.IntVal == 2101242581 {
											var __t_tag_27 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_27
											__t_and_28 = (uint32(__t_tag_27.IntVal) == 902936544)
										}
										__t35 = __t_and_28
										goto end_branch_35
									case 1044667600:
										var __t_tag_30 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_30
										__t35 = (__t_tag_30.Type == 9 && __t_tag_30.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_35
									case 1896025177:
										var __t_tag_32 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_32
										__t35 = (__t_tag_32.Type == 9 && __t_tag_32.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_35
									case 2718035288:
										var __t_tag_34 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_34
										__t35 = (__t_tag_34.Type == 9 && __t_tag_34.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_35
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
									__t35 = __t_and_22
								}
							end_branch_35:
								__t_and_36 = __t35
							}
							__t_and_37 = __t_and_36
						}
						__t78 = __t_and_37
						goto end_branch_78
					case 1896025177:
						var __t_tag_39 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_39
						var __t_and_57 bool = false
						if __t_tag_39.Type == 9 && __t_tag_39.IntVal == 1896025177 {
							var __t_and_56 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t55 bool
								var __t_sw_55_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_55_0.Type == 9 {
									switch __t_sw_55_0.IntVal {
									case 2887704423:
										var __t_tag_44 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_44
										__t55 = (__t_tag_44.Type == 9 && __t_tag_44.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_55
									case 2101242581:
										var __t_tag_46 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_46
										var __t_and_48 bool = false
										if __t_tag_46.Type == 9 && __t_tag_46.IntVal == 2101242581 {
											var __t_tag_47 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_47
											__t_and_48 = (uint32(__t_tag_47.IntVal) == 902936544)
										}
										__t55 = __t_and_48
										goto end_branch_55
									case 1044667600:
										var __t_tag_50 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_50
										__t55 = (__t_tag_50.Type == 9 && __t_tag_50.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_55
									case 1896025177:
										var __t_tag_52 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_52
										__t55 = (__t_tag_52.Type == 9 && __t_tag_52.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_55
									case 2718035288:
										var __t_tag_54 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_54
										__t55 = (__t_tag_54.Type == 9 && __t_tag_54.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_55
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
									__t55 = __t_and_42
								}
							end_branch_55:
								__t_and_56 = __t55
							}
							__t_and_57 = __t_and_56
						}
						__t78 = __t_and_57
						goto end_branch_78
					case 2718035288:
						var __t_tag_59 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_59
						var __t_and_77 bool = false
						if __t_tag_59.Type == 9 && __t_tag_59.IntVal == 2718035288 {
							var __t_and_76 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t75 bool
								var __t_sw_75_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_75_0.Type == 9 {
									switch __t_sw_75_0.IntVal {
									case 2887704423:
										var __t_tag_64 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_64
										__t75 = (__t_tag_64.Type == 9 && __t_tag_64.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_75
									case 2101242581:
										var __t_tag_66 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_66
										var __t_and_68 bool = false
										if __t_tag_66.Type == 9 && __t_tag_66.IntVal == 2101242581 {
											var __t_tag_67 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_67
											__t_and_68 = (uint32(__t_tag_67.IntVal) == 902936544)
										}
										__t75 = __t_and_68
										goto end_branch_75
									case 1044667600:
										var __t_tag_70 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_70
										__t75 = (__t_tag_70.Type == 9 && __t_tag_70.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_75
									case 1896025177:
										var __t_tag_72 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_72
										__t75 = (__t_tag_72.Type == 9 && __t_tag_72.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_75
									case 2718035288:
										var __t_tag_74 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_74
										__t75 = (__t_tag_74.Type == 9 && __t_tag_74.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_75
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
									__t75 = __t_and_62
								}
							end_branch_75:
								__t_and_76 = __t75
							}
							__t_and_77 = __t_and_76
						}
						__t78 = __t_and_77
						goto end_branch_78
					}
				}
				{
					var __t_tag_9 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
					_ = __t_tag_9
					var __t_and_11 bool = false
					if __t_tag_9.Type == 9 && __t_tag_9.IntVal == 3199441748 {
						var __t_tag_10 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_10
						__t_and_11 = (__t_tag_10.Type == 9 && __t_tag_10.IntVal == 3199441748)
					}
					__t78 = __t_and_11
				}
			end_branch_78:
				__t_and_79 = __t78
			}
			return __t_and_79
		}
	}
	{
		var __t_and_8 bool = false
		if x_0.Type == 9 && x_0.IntVal == 2465973597 {
			var __t_and_7 bool = false
			if y_1.Type == 9 && y_1.IntVal == 2465973597 {
				var __t_and_6 bool = false
				if (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, "a").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0, "a").IntVal) {
					var __t5 bool
					{
						var __t_tag_3 gopurs_runtime.Value = gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, "b")
						_ = __t_tag_3
						if __t_tag_3.Type == 9 && __t_tag_3.IntVal == 930809136 && __t_tag_3.UnsafePtr == nil {
							var __t_tag_4 gopurs_runtime.Value = gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0, "b")
							_ = __t_tag_4
							__t5 = (__t_tag_4.Type == 9 && __t_tag_4.IntVal == 930809136 && __t_tag_4.UnsafePtr == nil)
							goto end_branch_5
						}
					}
					{
						var __t_tag_0 gopurs_runtime.Value = gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, "b")
						_ = __t_tag_0
						var __t_and_2 bool = false
						if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 930809136 && __t_tag_0.UnsafePtr != nil {
							var __t_tag_1 gopurs_runtime.Value = gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0, "b")
							_ = __t_tag_1
							__t_and_2 = (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 930809136 && __t_tag_1.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, "b").UnsafePtr).V0.IntVal) == ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0, "b").UnsafePtr).V0.IntVal))
						}
						__t5 = __t_and_2
					}
				end_branch_5:
					__t_and_6 = __t5
				}
				__t_and_7 = __t_and_6
			}
			__t_and_8 = __t_and_7
		}
		return __t_and_8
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
						var __t_tag_4 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_4
						__t69 = (__t_tag_4.Type == 9 && __t_tag_4.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0))
						goto end_branch_69
					case 2101242581:
						var __t_tag_6 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_6
						var __t_and_8 bool = false
						if __t_tag_6.Type == 9 && __t_tag_6.IntVal == 2101242581 {
							var __t_tag_7 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0)
							_ = __t_tag_7
							__t_and_8 = (uint32(__t_tag_7.IntVal) == 902936544)
						}
						__t69 = __t_and_8
						goto end_branch_69
					case 1044667600:
						var __t_tag_10 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_10
						var __t_and_28 bool = false
						if __t_tag_10.Type == 9 && __t_tag_10.IntVal == 1044667600 {
							var __t_and_27 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t26 bool
								var __t_sw_26_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_26_0.Type == 9 {
									switch __t_sw_26_0.IntVal {
									case 2887704423:
										var __t_tag_15 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_15
										__t26 = (__t_tag_15.Type == 9 && __t_tag_15.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_26
									case 2101242581:
										var __t_tag_17 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_17
										var __t_and_19 bool = false
										if __t_tag_17.Type == 9 && __t_tag_17.IntVal == 2101242581 {
											var __t_tag_18 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_18
											__t_and_19 = (uint32(__t_tag_18.IntVal) == 902936544)
										}
										__t26 = __t_and_19
										goto end_branch_26
									case 1044667600:
										var __t_tag_21 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_21
										__t26 = (__t_tag_21.Type == 9 && __t_tag_21.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_26
									case 1896025177:
										var __t_tag_23 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_23
										__t26 = (__t_tag_23.Type == 9 && __t_tag_23.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_26
									case 2718035288:
										var __t_tag_25 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_25
										__t26 = (__t_tag_25.Type == 9 && __t_tag_25.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_26
									}
								}
								{
									var __t_tag_11 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_11
									var __t_and_13 bool = false
									if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 3199441748 {
										var __t_tag_12 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_12
										__t_and_13 = (__t_tag_12.Type == 9 && __t_tag_12.IntVal == 3199441748)
									}
									__t26 = __t_and_13
								}
							end_branch_26:
								__t_and_27 = __t26
							}
							__t_and_28 = __t_and_27
						}
						__t69 = __t_and_28
						goto end_branch_69
					case 1896025177:
						var __t_tag_30 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_30
						var __t_and_48 bool = false
						if __t_tag_30.Type == 9 && __t_tag_30.IntVal == 1896025177 {
							var __t_and_47 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t46 bool
								var __t_sw_46_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_46_0.Type == 9 {
									switch __t_sw_46_0.IntVal {
									case 2887704423:
										var __t_tag_35 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_35
										__t46 = (__t_tag_35.Type == 9 && __t_tag_35.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_46
									case 2101242581:
										var __t_tag_37 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_37
										var __t_and_39 bool = false
										if __t_tag_37.Type == 9 && __t_tag_37.IntVal == 2101242581 {
											var __t_tag_38 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_38
											__t_and_39 = (uint32(__t_tag_38.IntVal) == 902936544)
										}
										__t46 = __t_and_39
										goto end_branch_46
									case 1044667600:
										var __t_tag_41 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_41
										__t46 = (__t_tag_41.Type == 9 && __t_tag_41.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_46
									case 1896025177:
										var __t_tag_43 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_43
										__t46 = (__t_tag_43.Type == 9 && __t_tag_43.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_46
									case 2718035288:
										var __t_tag_45 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_45
										__t46 = (__t_tag_45.Type == 9 && __t_tag_45.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_46
									}
								}
								{
									var __t_tag_31 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_31
									var __t_and_33 bool = false
									if __t_tag_31.Type == 9 && __t_tag_31.IntVal == 3199441748 {
										var __t_tag_32 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_32
										__t_and_33 = (__t_tag_32.Type == 9 && __t_tag_32.IntVal == 3199441748)
									}
									__t46 = __t_and_33
								}
							end_branch_46:
								__t_and_47 = __t46
							}
							__t_and_48 = __t_and_47
						}
						__t69 = __t_and_48
						goto end_branch_69
					case 2718035288:
						var __t_tag_50 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_50
						var __t_and_68 bool = false
						if __t_tag_50.Type == 9 && __t_tag_50.IntVal == 2718035288 {
							var __t_and_67 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t66 bool
								var __t_sw_66_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_66_0.Type == 9 {
									switch __t_sw_66_0.IntVal {
									case 2887704423:
										var __t_tag_55 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_55
										__t66 = (__t_tag_55.Type == 9 && __t_tag_55.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_66
									case 2101242581:
										var __t_tag_57 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_57
										var __t_and_59 bool = false
										if __t_tag_57.Type == 9 && __t_tag_57.IntVal == 2101242581 {
											var __t_tag_58 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_58
											__t_and_59 = (uint32(__t_tag_58.IntVal) == 902936544)
										}
										__t66 = __t_and_59
										goto end_branch_66
									case 1044667600:
										var __t_tag_61 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_61
										__t66 = (__t_tag_61.Type == 9 && __t_tag_61.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_66
									case 1896025177:
										var __t_tag_63 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_63
										__t66 = (__t_tag_63.Type == 9 && __t_tag_63.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_66
									case 2718035288:
										var __t_tag_65 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_65
										__t66 = (__t_tag_65.Type == 9 && __t_tag_65.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_66
									}
								}
								{
									var __t_tag_51 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_51
									var __t_and_53 bool = false
									if __t_tag_51.Type == 9 && __t_tag_51.IntVal == 3199441748 {
										var __t_tag_52 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_52
										__t_and_53 = (__t_tag_52.Type == 9 && __t_tag_52.IntVal == 3199441748)
									}
									__t66 = __t_and_53
								}
							end_branch_66:
								__t_and_67 = __t66
							}
							__t_and_68 = __t_and_67
						}
						__t69 = __t_and_68
						goto end_branch_69
					}
				}
				{
					var __t_tag_0 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
					_ = __t_tag_0
					var __t_and_2 bool = false
					if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3199441748 {
						var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_1
						__t_and_2 = (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 3199441748)
					}
					__t69 = __t_and_2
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
						var __t_tag_4 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_4
						__t69 = (__t_tag_4.Type == 9 && __t_tag_4.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0))
						goto end_branch_69
					case 2101242581:
						var __t_tag_6 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_6
						var __t_and_8 bool = false
						if __t_tag_6.Type == 9 && __t_tag_6.IntVal == 2101242581 {
							var __t_tag_7 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0)
							_ = __t_tag_7
							__t_and_8 = (uint32(__t_tag_7.IntVal) == 902936544)
						}
						__t69 = __t_and_8
						goto end_branch_69
					case 1044667600:
						var __t_tag_10 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_10
						var __t_and_28 bool = false
						if __t_tag_10.Type == 9 && __t_tag_10.IntVal == 1044667600 {
							var __t_and_27 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t26 bool
								var __t_sw_26_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_26_0.Type == 9 {
									switch __t_sw_26_0.IntVal {
									case 2887704423:
										var __t_tag_15 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_15
										__t26 = (__t_tag_15.Type == 9 && __t_tag_15.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_26
									case 2101242581:
										var __t_tag_17 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_17
										var __t_and_19 bool = false
										if __t_tag_17.Type == 9 && __t_tag_17.IntVal == 2101242581 {
											var __t_tag_18 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_18
											__t_and_19 = (uint32(__t_tag_18.IntVal) == 902936544)
										}
										__t26 = __t_and_19
										goto end_branch_26
									case 1044667600:
										var __t_tag_21 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_21
										__t26 = (__t_tag_21.Type == 9 && __t_tag_21.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_26
									case 1896025177:
										var __t_tag_23 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_23
										__t26 = (__t_tag_23.Type == 9 && __t_tag_23.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_26
									case 2718035288:
										var __t_tag_25 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_25
										__t26 = (__t_tag_25.Type == 9 && __t_tag_25.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_26
									}
								}
								{
									var __t_tag_11 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_11
									var __t_and_13 bool = false
									if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 3199441748 {
										var __t_tag_12 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_12
										__t_and_13 = (__t_tag_12.Type == 9 && __t_tag_12.IntVal == 3199441748)
									}
									__t26 = __t_and_13
								}
							end_branch_26:
								__t_and_27 = __t26
							}
							__t_and_28 = __t_and_27
						}
						__t69 = __t_and_28
						goto end_branch_69
					case 1896025177:
						var __t_tag_30 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_30
						var __t_and_48 bool = false
						if __t_tag_30.Type == 9 && __t_tag_30.IntVal == 1896025177 {
							var __t_and_47 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t46 bool
								var __t_sw_46_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_46_0.Type == 9 {
									switch __t_sw_46_0.IntVal {
									case 2887704423:
										var __t_tag_35 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_35
										__t46 = (__t_tag_35.Type == 9 && __t_tag_35.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_46
									case 2101242581:
										var __t_tag_37 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_37
										var __t_and_39 bool = false
										if __t_tag_37.Type == 9 && __t_tag_37.IntVal == 2101242581 {
											var __t_tag_38 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_38
											__t_and_39 = (uint32(__t_tag_38.IntVal) == 902936544)
										}
										__t46 = __t_and_39
										goto end_branch_46
									case 1044667600:
										var __t_tag_41 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_41
										__t46 = (__t_tag_41.Type == 9 && __t_tag_41.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_46
									case 1896025177:
										var __t_tag_43 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_43
										__t46 = (__t_tag_43.Type == 9 && __t_tag_43.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_46
									case 2718035288:
										var __t_tag_45 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_45
										__t46 = (__t_tag_45.Type == 9 && __t_tag_45.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_46
									}
								}
								{
									var __t_tag_31 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_31
									var __t_and_33 bool = false
									if __t_tag_31.Type == 9 && __t_tag_31.IntVal == 3199441748 {
										var __t_tag_32 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_32
										__t_and_33 = (__t_tag_32.Type == 9 && __t_tag_32.IntVal == 3199441748)
									}
									__t46 = __t_and_33
								}
							end_branch_46:
								__t_and_47 = __t46
							}
							__t_and_48 = __t_and_47
						}
						__t69 = __t_and_48
						goto end_branch_69
					case 2718035288:
						var __t_tag_50 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_50
						var __t_and_68 bool = false
						if __t_tag_50.Type == 9 && __t_tag_50.IntVal == 2718035288 {
							var __t_and_67 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t66 bool
								var __t_sw_66_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_66_0.Type == 9 {
									switch __t_sw_66_0.IntVal {
									case 2887704423:
										var __t_tag_55 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_55
										__t66 = (__t_tag_55.Type == 9 && __t_tag_55.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_66
									case 2101242581:
										var __t_tag_57 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_57
										var __t_and_59 bool = false
										if __t_tag_57.Type == 9 && __t_tag_57.IntVal == 2101242581 {
											var __t_tag_58 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_58
											__t_and_59 = (uint32(__t_tag_58.IntVal) == 902936544)
										}
										__t66 = __t_and_59
										goto end_branch_66
									case 1044667600:
										var __t_tag_61 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_61
										__t66 = (__t_tag_61.Type == 9 && __t_tag_61.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_66
									case 1896025177:
										var __t_tag_63 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_63
										__t66 = (__t_tag_63.Type == 9 && __t_tag_63.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_66
									case 2718035288:
										var __t_tag_65 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_65
										__t66 = (__t_tag_65.Type == 9 && __t_tag_65.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_66
									}
								}
								{
									var __t_tag_51 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_51
									var __t_and_53 bool = false
									if __t_tag_51.Type == 9 && __t_tag_51.IntVal == 3199441748 {
										var __t_tag_52 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_52
										__t_and_53 = (__t_tag_52.Type == 9 && __t_tag_52.IntVal == 3199441748)
									}
									__t66 = __t_and_53
								}
							end_branch_66:
								__t_and_67 = __t66
							}
							__t_and_68 = __t_and_67
						}
						__t69 = __t_and_68
						goto end_branch_69
					}
				}
				{
					var __t_tag_0 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
					_ = __t_tag_0
					var __t_and_2 bool = false
					if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3199441748 {
						var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_1
						__t_and_2 = (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 3199441748)
					}
					__t69 = __t_and_2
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
						var __t_tag_4 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_4
						__t69 = (__t_tag_4.Type == 9 && __t_tag_4.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0))
						goto end_branch_69
					case 2101242581:
						var __t_tag_6 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_6
						var __t_and_8 bool = false
						if __t_tag_6.Type == 9 && __t_tag_6.IntVal == 2101242581 {
							var __t_tag_7 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0)
							_ = __t_tag_7
							__t_and_8 = (uint32(__t_tag_7.IntVal) == 902936544)
						}
						__t69 = __t_and_8
						goto end_branch_69
					case 1044667600:
						var __t_tag_10 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_10
						var __t_and_28 bool = false
						if __t_tag_10.Type == 9 && __t_tag_10.IntVal == 1044667600 {
							var __t_and_27 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t26 bool
								var __t_sw_26_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_26_0.Type == 9 {
									switch __t_sw_26_0.IntVal {
									case 2887704423:
										var __t_tag_15 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_15
										__t26 = (__t_tag_15.Type == 9 && __t_tag_15.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_26
									case 2101242581:
										var __t_tag_17 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_17
										var __t_and_19 bool = false
										if __t_tag_17.Type == 9 && __t_tag_17.IntVal == 2101242581 {
											var __t_tag_18 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_18
											__t_and_19 = (uint32(__t_tag_18.IntVal) == 902936544)
										}
										__t26 = __t_and_19
										goto end_branch_26
									case 1044667600:
										var __t_tag_21 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_21
										__t26 = (__t_tag_21.Type == 9 && __t_tag_21.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_26
									case 1896025177:
										var __t_tag_23 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_23
										__t26 = (__t_tag_23.Type == 9 && __t_tag_23.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_26
									case 2718035288:
										var __t_tag_25 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_25
										__t26 = (__t_tag_25.Type == 9 && __t_tag_25.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_26
									}
								}
								{
									var __t_tag_11 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_11
									var __t_and_13 bool = false
									if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 3199441748 {
										var __t_tag_12 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_12
										__t_and_13 = (__t_tag_12.Type == 9 && __t_tag_12.IntVal == 3199441748)
									}
									__t26 = __t_and_13
								}
							end_branch_26:
								__t_and_27 = __t26
							}
							__t_and_28 = __t_and_27
						}
						__t69 = __t_and_28
						goto end_branch_69
					case 1896025177:
						var __t_tag_30 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_30
						var __t_and_48 bool = false
						if __t_tag_30.Type == 9 && __t_tag_30.IntVal == 1896025177 {
							var __t_and_47 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t46 bool
								var __t_sw_46_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_46_0.Type == 9 {
									switch __t_sw_46_0.IntVal {
									case 2887704423:
										var __t_tag_35 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_35
										__t46 = (__t_tag_35.Type == 9 && __t_tag_35.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_46
									case 2101242581:
										var __t_tag_37 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_37
										var __t_and_39 bool = false
										if __t_tag_37.Type == 9 && __t_tag_37.IntVal == 2101242581 {
											var __t_tag_38 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_38
											__t_and_39 = (uint32(__t_tag_38.IntVal) == 902936544)
										}
										__t46 = __t_and_39
										goto end_branch_46
									case 1044667600:
										var __t_tag_41 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_41
										__t46 = (__t_tag_41.Type == 9 && __t_tag_41.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_46
									case 1896025177:
										var __t_tag_43 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_43
										__t46 = (__t_tag_43.Type == 9 && __t_tag_43.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_46
									case 2718035288:
										var __t_tag_45 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_45
										__t46 = (__t_tag_45.Type == 9 && __t_tag_45.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_46
									}
								}
								{
									var __t_tag_31 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_31
									var __t_and_33 bool = false
									if __t_tag_31.Type == 9 && __t_tag_31.IntVal == 3199441748 {
										var __t_tag_32 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_32
										__t_and_33 = (__t_tag_32.Type == 9 && __t_tag_32.IntVal == 3199441748)
									}
									__t46 = __t_and_33
								}
							end_branch_46:
								__t_and_47 = __t46
							}
							__t_and_48 = __t_and_47
						}
						__t69 = __t_and_48
						goto end_branch_69
					case 2718035288:
						var __t_tag_50 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_50
						var __t_and_68 bool = false
						if __t_tag_50.Type == 9 && __t_tag_50.IntVal == 2718035288 {
							var __t_and_67 bool = false
							if ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
								var __t66 bool
								var __t_sw_66_0 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
								if __t_sw_66_0.Type == 9 {
									switch __t_sw_66_0.IntVal {
									case 2887704423:
										var __t_tag_55 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_55
										__t66 = (__t_tag_55.Type == 9 && __t_tag_55.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
										goto end_branch_66
									case 2101242581:
										var __t_tag_57 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_57
										var __t_and_59 bool = false
										if __t_tag_57.Type == 9 && __t_tag_57.IntVal == 2101242581 {
											var __t_tag_58 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)
											_ = __t_tag_58
											__t_and_59 = (uint32(__t_tag_58.IntVal) == 902936544)
										}
										__t66 = __t_and_59
										goto end_branch_66
									case 1044667600:
										var __t_tag_61 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_61
										__t66 = (__t_tag_61.Type == 9 && __t_tag_61.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_66
									case 1896025177:
										var __t_tag_63 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_63
										__t66 = (__t_tag_63.Type == 9 && __t_tag_63.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_66
									case 2718035288:
										var __t_tag_65 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_65
										__t66 = (__t_tag_65.Type == 9 && __t_tag_65.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
										goto end_branch_66
									}
								}
								{
									var __t_tag_51 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
									_ = __t_tag_51
									var __t_and_53 bool = false
									if __t_tag_51.Type == 9 && __t_tag_51.IntVal == 3199441748 {
										var __t_tag_52 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
										_ = __t_tag_52
										__t_and_53 = (__t_tag_52.Type == 9 && __t_tag_52.IntVal == 3199441748)
									}
									__t66 = __t_and_53
								}
							end_branch_66:
								__t_and_67 = __t66
							}
							__t_and_68 = __t_and_67
						}
						__t69 = __t_and_68
						goto end_branch_69
					}
				}
				{
					var __t_tag_0 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
					_ = __t_tag_0
					var __t_and_2 bool = false
					if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3199441748 {
						var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
						_ = __t_tag_1
						__t_and_2 = (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 3199441748)
					}
					__t69 = __t_and_2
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

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = func() gopurs_runtime.Value {
			__local_var_0_0 := gopurs_runtime.Apply2(Get_Effect_Ref_write(), gopurs_runtime.IntArray([]int64{}), Get_Main_calls())
			__local_var_1_1 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				_dollar___unused_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
				_ = _dollar___unused_1_2
				__local_var_2_3 := struct {
					V0 gopurs_runtime.Value
					V1 GRec_Main_1914836579
					V2 bool
				}{gopurs_runtime.Value{}, GRec_Main_1914836579{int64(1), int64(2), int64(3)}, true}
				__local_var_3_4 := gopurs_runtime.Apply(Get_Main_decodeTracked(), Call_Main_object([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(3.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(2.0))})}))
				result_4_5 := Call_Main_eqEither4___eq(__local_var_3_4, func() gopurs_runtime.Value {
					_v := __local_var_2_3
					if _v.V2 {
						return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_1914836579(_v.V1)})}
					}
					return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
				}())
				_ = result_4_5
				__local_var_5_6 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_bIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_cIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
				_ = __local_var_5_6
				__local_var_6_7 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_bIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_cIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
				_ = __local_var_6_7
				__local_var_7_8 := __local_var_2_3
				_ = __local_var_7_8
				__local_var_8_9 := __local_var_3_4
				_ = __local_var_8_9
				var __t11 string
				{
					if __local_var_8_9.Type == 9 && __local_var_8_9.IntVal == 3711209382 {
						__t11 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V0).StrVal(), ")")
						goto end_branch_11
					}
				}
				{
					if __local_var_8_9.Type == 9 && __local_var_8_9.IntVal == 2465973597 {
						__t11 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_6_7, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_9.UnsafePtr).V0).StrVal(), ")")
						goto end_branch_11
					}
				}
				{
					__t11 = gopurs_runtime.Fail[string]("Failed pattern match")
				}
			end_branch_11:
				message_9_10 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_5_6, "show"), BoxRec_Main_1914836579(__local_var_7_8.V1)).StrVal(), ")\x0aActual:   ", __t11)
				__local_var_10_12 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_9_10))
				_ = __local_var_10_12
				var __t14 gopurs_runtime.Value
				if (result_4_5) != (true) {
					__t14 = __local_var_10_12
				} else {
					__t14 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						return Get_Data_Unit_unit()
					})
				}
				__local_var_11_13 := __t14
				__local_var_12_15 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					_dollar___unused_12_16 := gopurs_runtime.Apply(__local_var_11_13, gopurs_runtime.Value{})
					_ = _dollar___unused_12_16
					return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_9_10), gopurs_runtime.Bool(result_4_5), gopurs_runtime.Value{})
				}
				__local_var_13_17 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					_dollar___unused_13_18 := __local_var_12_15(gopurs_runtime.Value{})
					_ = _dollar___unused_13_18
					__local_var_14_19 := gopurs_runtime.Apply(Get_Effect_Ref_read(), Get_Main_calls())
					__local_var_15_20 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						actual_15_21 := gopurs_runtime.Apply(__local_var_14_19, gopurs_runtime.Value{})
						__local_var_16_22 := []int64{int64(1), int64(2), int64(3)}
						__local_var_17_23 := actual_15_21
						arrayEq_arg_25 := __local_var_17_23
						_ = arrayEq_arg_25
						arrayEq_arg_26 := __local_var_16_22
						_ = arrayEq_arg_26
						result_18_24 := func() bool {
							arrayEq_leftValue := arrayEq_arg_25
							arrayEq_rightValue := arrayEq_arg_26
							return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
							return true
						}()
						_ = result_18_24
						message_19_27 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_16_22)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_17_23).StrVal())
						__local_var_20_28 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_27))
						_ = __local_var_20_28
						var __t30 gopurs_runtime.Value
						if (result_18_24) != (true) {
							__t30 = gopurs_runtime.Apply(__local_var_20_28, gopurs_runtime.Value{})
						} else {
							__t30 = Get_Data_Unit_unit()
						}
						_dollar___unused_22_29 := __t30
						_ = _dollar___unused_22_29
						return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_19_27), gopurs_runtime.Bool(result_18_24), gopurs_runtime.Value{})
					}
					__local_var_16_31 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						_dollar___unused_16_32 := __local_var_15_20(gopurs_runtime.Value{})
						_ = _dollar___unused_16_32
						__local_var_17_33 := gopurs_runtime.Apply2(Get_Effect_Ref_write(), gopurs_runtime.IntArray([]int64{}), Get_Main_calls())
						__local_var_18_34 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
							_dollar___unused_18_35 := gopurs_runtime.Apply(__local_var_17_33, gopurs_runtime.Value{})
							_ = _dollar___unused_18_35
							__local_var_19_36 := struct {
								V0 gopurs_runtime.Value
								V1 GRec_Main_1914836579
								V2 bool
							}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "b", gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "negative probe"}))}}))}, struct {
								P_a int64
								P_b int64
								P_c int64
							}{}, false}
							__local_var_20_38 := gopurs_runtime.Value{}
							_ = __local_var_20_38
							Semiring0_21_39 := Rebox_Main_2826095630_602713622(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](Get_Data_Semiring_semiringNumber()))
							__local_var_22_40 := 2.0
							__local_var_23_41 := gopurs_runtime.Float(Semiring0_21_39.V3)
							_ = __local_var_23_41
							__local_var_24_42 := __local_var_22_40
							_ = __local_var_24_42
							__local_var_25_43 := -2.0
							_ = __local_var_25_43
							__local_var_20_44 := gopurs_runtime.Value{}
							_ = __local_var_20_44
							Semiring0_21_45 := Rebox_Main_2826095630_602713622(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](Get_Data_Semiring_semiringNumber()))
							__local_var_22_46 := 3.0
							__local_var_23_47 := gopurs_runtime.Float(Semiring0_21_45.V3)
							_ = __local_var_23_47
							__local_var_24_48 := __local_var_22_46
							_ = __local_var_24_48
							__local_var_25_49 := -3.0
							_ = __local_var_25_49
							__local_var_20_37 := gopurs_runtime.Apply(Get_Main_decodeTracked(), Call_Main_object([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(__local_var_25_43))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(__local_var_25_49))})}))
							result_21_50 := Call_Main_eqEither4___eq(__local_var_20_37, func() gopurs_runtime.Value {
								_v := __local_var_19_36
								if _v.V2 {
									return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_1914836579(_v.V1)})}
								}
								return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
							}())
							_ = result_21_50
							__local_var_22_51 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_bIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_cIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
							_ = __local_var_22_51
							__local_var_23_52 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_bIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_cIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
							_ = __local_var_23_52
							__local_var_24_53 := __local_var_19_36
							_ = __local_var_24_53
							__local_var_25_54 := __local_var_20_37
							_ = __local_var_25_54
							var __t56 string
							{
								if __local_var_25_54.Type == 9 && __local_var_25_54.IntVal == 3711209382 {
									__t56 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_25_54.UnsafePtr).V0).StrVal(), ")")
									goto end_branch_56
								}
							}
							{
								if __local_var_25_54.Type == 9 && __local_var_25_54.IntVal == 2465973597 {
									__t56 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_23_52, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_25_54.UnsafePtr).V0).StrVal(), ")")
									goto end_branch_56
								}
							}
							{
								__t56 = gopurs_runtime.Fail[string]("Failed pattern match")
							}
						end_branch_56:
							message_26_55 := gopurs_runtime.ConcatString4("Expected: (Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, __local_var_24_53.V0).StrVal(), ")\x0aActual:   ", __t56)
							__local_var_27_57 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_26_55))
							_ = __local_var_27_57
							var __t59 gopurs_runtime.Value
							if (result_21_50) != (true) {
								__t59 = __local_var_27_57
							} else {
								__t59 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
									return Get_Data_Unit_unit()
								})
							}
							__local_var_28_58 := __t59
							__local_var_29_60 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
								_dollar___unused_29_61 := gopurs_runtime.Apply(__local_var_28_58, gopurs_runtime.Value{})
								_ = _dollar___unused_29_61
								return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_26_55), gopurs_runtime.Bool(result_21_50), gopurs_runtime.Value{})
							}
							__local_var_30_62 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
								_dollar___unused_30_63 := __local_var_29_60(gopurs_runtime.Value{})
								_ = _dollar___unused_30_63
								__local_var_31_64 := gopurs_runtime.Apply(Get_Effect_Ref_read(), Get_Main_calls())
								__local_var_32_65 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
									actual_32_66 := gopurs_runtime.Apply(__local_var_31_64, gopurs_runtime.Value{})
									__local_var_33_68 := gopurs_runtime.Value{}
									_ = __local_var_33_68
									Semiring0_34_69 := Rebox_Main_2826095630_348932501(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](Get_Data_Semiring_semiringInt()))
									__local_var_35_70 := int64(2)
									__local_var_36_71 := gopurs_runtime.Int(Semiring0_34_69.V3)
									_ = __local_var_36_71
									__local_var_37_72 := __local_var_35_70
									_ = __local_var_37_72
									__local_var_38_73 := int64(-2)
									_ = __local_var_38_73
									__local_var_33_67 := []int64{int64(1), __local_var_38_73}
									__local_var_34_74 := actual_32_66
									arrayEq_arg_76 := __local_var_34_74
									_ = arrayEq_arg_76
									arrayEq_arg_77 := __local_var_33_67
									_ = arrayEq_arg_77
									result_35_75 := func() bool {
										arrayEq_leftValue := arrayEq_arg_76
										arrayEq_rightValue := arrayEq_arg_77
										return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
										return true
									}()
									_ = result_35_75
									message_36_78 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_33_67)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_34_74).StrVal())
									__local_var_37_79 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_36_78))
									_ = __local_var_37_79
									var __t81 gopurs_runtime.Value
									if (result_35_75) != (true) {
										__t81 = gopurs_runtime.Apply(__local_var_37_79, gopurs_runtime.Value{})
									} else {
										__t81 = Get_Data_Unit_unit()
									}
									_dollar___unused_39_80 := __t81
									_ = _dollar___unused_39_80
									return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_36_78), gopurs_runtime.Bool(result_35_75), gopurs_runtime.Value{})
								})
								__local_var_33_82 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
									_dollar___unused_33_83 := gopurs_runtime.Apply(__local_var_32_65, gopurs_runtime.Value{})
									_ = _dollar___unused_33_83
									__local_var_34_84 := gopurs_runtime.Apply2(Get_Effect_Ref_write(), gopurs_runtime.IntArray([]int64{}), Get_Main_calls())
									__local_var_35_85 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
										_dollar___unused_35_86 := gopurs_runtime.Apply(__local_var_34_84, gopurs_runtime.Value{})
										_ = _dollar___unused_35_86
										__local_var_36_87 := struct {
											V0 gopurs_runtime.Value
											V1 GRec_Main_1914836579
											V2 bool
										}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "b", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}, struct {
											P_a int64
											P_b int64
											P_c int64
										}{}, false}
										__local_var_37_88 := gopurs_runtime.Apply(Get_Main_decodeTracked(), Call_Main_object([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(3.0))})}))
										result_38_89 := Call_Main_eqEither4___eq(__local_var_37_88, func() gopurs_runtime.Value {
											_v := __local_var_36_87
											if _v.V2 {
												return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_1914836579(_v.V1)})}
											}
											return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
										}())
										_ = result_38_89
										__local_var_39_90 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_bIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_cIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
										_ = __local_var_39_90
										__local_var_40_91 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_bIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_cIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
										_ = __local_var_40_91
										__local_var_41_92 := __local_var_36_87
										_ = __local_var_41_92
										__local_var_42_93 := __local_var_37_88
										_ = __local_var_42_93
										var __t95 string
										{
											if __local_var_42_93.Type == 9 && __local_var_42_93.IntVal == 3711209382 {
												__t95 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_42_93.UnsafePtr).V0).StrVal(), ")")
												goto end_branch_95
											}
										}
										{
											if __local_var_42_93.Type == 9 && __local_var_42_93.IntVal == 2465973597 {
												__t95 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_40_91, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_42_93.UnsafePtr).V0).StrVal(), ")")
												goto end_branch_95
											}
										}
										{
											__t95 = gopurs_runtime.Fail[string]("Failed pattern match")
										}
									end_branch_95:
										message_43_94 := gopurs_runtime.ConcatString4("Expected: (Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, __local_var_41_92.V0).StrVal(), ")\x0aActual:   ", __t95)
										__local_var_44_96 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_43_94))
										_ = __local_var_44_96
										var __t98 gopurs_runtime.Value
										if (result_38_89) != (true) {
											__t98 = __local_var_44_96
										} else {
											__t98 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
												return Get_Data_Unit_unit()
											})
										}
										__local_var_45_97 := __t98
										__local_var_46_99 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
											_dollar___unused_46_100 := gopurs_runtime.Apply(__local_var_45_97, gopurs_runtime.Value{})
											_ = _dollar___unused_46_100
											return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_43_94), gopurs_runtime.Bool(result_38_89), gopurs_runtime.Value{})
										})
										__local_var_47_101 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
											_dollar___unused_47_102 := gopurs_runtime.Apply(__local_var_46_99, gopurs_runtime.Value{})
											_ = _dollar___unused_47_102
											__local_var_48_103 := gopurs_runtime.Apply(Get_Effect_Ref_read(), Get_Main_calls())
											__local_var_49_104 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
												actual_49_105 := gopurs_runtime.Apply(__local_var_48_103, gopurs_runtime.Value{})
												__local_var_50_106 := []int64{int64(1)}
												__local_var_51_107 := actual_49_105
												arrayEq_arg_109 := __local_var_51_107
												_ = arrayEq_arg_109
												arrayEq_arg_110 := __local_var_50_106
												_ = arrayEq_arg_110
												result_52_108 := func() bool {
													arrayEq_leftValue := arrayEq_arg_109
													arrayEq_rightValue := arrayEq_arg_110
													return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
													return true
												}()
												_ = result_52_108
												message_53_111 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_50_106)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_51_107).StrVal())
												__local_var_54_112 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_111))
												_ = __local_var_54_112
												var __t114 gopurs_runtime.Value
												if (result_52_108) != (true) {
													__t114 = gopurs_runtime.Apply(__local_var_54_112, gopurs_runtime.Value{})
												} else {
													__t114 = Get_Data_Unit_unit()
												}
												_dollar___unused_56_113 := __t114
												_ = _dollar___unused_56_113
												return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_53_111), gopurs_runtime.Bool(result_52_108), gopurs_runtime.Value{})
											})
											__local_var_50_115 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
												_dollar___unused_50_116 := gopurs_runtime.Apply(__local_var_49_104, gopurs_runtime.Value{})
												_ = _dollar___unused_50_116
												__local_var_51_117 := struct {
													V0 gopurs_runtime.Value
													V1 GRec_Main_3800375352
													V2 bool
												}{gopurs_runtime.Value{}, GRec_Main_3800375352{int64(7), struct {
													V0 int64
													V1 bool
												}{int64(0), false}}, true}
												__local_var_52_118 := gopurs_runtime.Apply(Get_Main___json_schema_0(), Call_Main_object([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(7.0))})}))
												result_53_119 := Call_Main_eqEither1___eq(__local_var_52_118, func() gopurs_runtime.Value {
													_v := __local_var_51_117
													if _v.V2 {
														return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_3800375352(_v.V1)})}
													}
													return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
												}())
												_ = result_53_119
												__local_var_54_120 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_bIsSymbol(), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func(func(v_54 gopurs_runtime.Value) gopurs_runtime.Value {
													var __t121 gopurs_runtime.Value
													{
														if v_54.Type == 9 && v_54.IntVal == 930809136 && v_54.UnsafePtr != nil {
															__t121 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_54.UnsafePtr).V0.IntVal), ")"))
															goto end_branch_121
														}
													}
													{
														if v_54.Type == 9 && v_54.IntVal == 930809136 && v_54.UnsafePtr == nil {
															__t121 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
															goto end_branch_121
														}
													}
													{
														__t121 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
													}
												end_branch_121:
													return __t121
												}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
												_ = __local_var_54_120
												__local_var_55_122 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_bIsSymbol(), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func(func(v_55 gopurs_runtime.Value) gopurs_runtime.Value {
													var __t123 gopurs_runtime.Value
													{
														if v_55.Type == 9 && v_55.IntVal == 930809136 && v_55.UnsafePtr != nil {
															__t123 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_55.UnsafePtr).V0.IntVal), ")"))
															goto end_branch_123
														}
													}
													{
														if v_55.Type == 9 && v_55.IntVal == 930809136 && v_55.UnsafePtr == nil {
															__t123 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
															goto end_branch_123
														}
													}
													{
														__t123 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
													}
												end_branch_123:
													return __t123
												}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
												_ = __local_var_55_122
												__local_var_56_124 := __local_var_51_117
												_ = __local_var_56_124
												__local_var_57_125 := __local_var_52_118
												_ = __local_var_57_125
												var __t127 string
												{
													if __local_var_57_125.Type == 9 && __local_var_57_125.IntVal == 3711209382 {
														__t127 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_57_125.UnsafePtr).V0).StrVal(), ")")
														goto end_branch_127
													}
												}
												{
													if __local_var_57_125.Type == 9 && __local_var_57_125.IntVal == 2465973597 {
														__t127 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_55_122, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_57_125.UnsafePtr).V0).StrVal(), ")")
														goto end_branch_127
													}
												}
												{
													__t127 = gopurs_runtime.Fail[string]("Failed pattern match")
												}
											end_branch_127:
												message_58_126 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_54_120, "show"), BoxRec_Main_3800375352(__local_var_56_124.V1)).StrVal(), ")\x0aActual:   ", __t127)
												__local_var_59_128 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_58_126))
												_ = __local_var_59_128
												var __t130 gopurs_runtime.Value
												if (result_53_119) != (true) {
													__t130 = __local_var_59_128
												} else {
													__t130 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
														return Get_Data_Unit_unit()
													})
												}
												__local_var_60_129 := __t130
												__local_var_61_131 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
													_dollar___unused_61_132 := gopurs_runtime.Apply(__local_var_60_129, gopurs_runtime.Value{})
													_ = _dollar___unused_61_132
													return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_58_126), gopurs_runtime.Bool(result_53_119), gopurs_runtime.Value{})
												})
												__local_var_62_133 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
													_dollar___unused_62_134 := gopurs_runtime.Apply(__local_var_61_131, gopurs_runtime.Value{})
													_ = _dollar___unused_62_134
													__local_var_63_135 := struct {
														V0 gopurs_runtime.Value
														V1 GRec_Main_3800375352
														V2 bool
													}{gopurs_runtime.Value{}, GRec_Main_3800375352{int64(7), struct {
														V0 int64
														V1 bool
													}{int64(0), false}}, true}
													__local_var_64_136 := gopurs_runtime.Apply(Get_Main___json_schema_1(), Call_Main_object([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(7.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Get_Data_Argonaut_Core_jsonNull()})}))
													result_65_137 := Call_Main_eqEither1___eq(__local_var_64_136, func() gopurs_runtime.Value {
														_v := __local_var_63_135
														if _v.V2 {
															return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_3800375352(_v.V1)})}
														}
														return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
													}())
													_ = result_65_137
													__local_var_66_138 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_bIsSymbol(), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func(func(v_66 gopurs_runtime.Value) gopurs_runtime.Value {
														var __t139 gopurs_runtime.Value
														{
															if v_66.Type == 9 && v_66.IntVal == 930809136 && v_66.UnsafePtr != nil {
																__t139 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_66.UnsafePtr).V0.IntVal), ")"))
																goto end_branch_139
															}
														}
														{
															if v_66.Type == 9 && v_66.IntVal == 930809136 && v_66.UnsafePtr == nil {
																__t139 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
																goto end_branch_139
															}
														}
														{
															__t139 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
														}
													end_branch_139:
														return __t139
													}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
													_ = __local_var_66_138
													__local_var_67_140 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_bIsSymbol(), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func(func(v_67 gopurs_runtime.Value) gopurs_runtime.Value {
														var __t141 gopurs_runtime.Value
														{
															if v_67.Type == 9 && v_67.IntVal == 930809136 && v_67.UnsafePtr != nil {
																__t141 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_67.UnsafePtr).V0.IntVal), ")"))
																goto end_branch_141
															}
														}
														{
															if v_67.Type == 9 && v_67.IntVal == 930809136 && v_67.UnsafePtr == nil {
																__t141 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
																goto end_branch_141
															}
														}
														{
															__t141 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
														}
													end_branch_141:
														return __t141
													}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
													_ = __local_var_67_140
													__local_var_68_142 := __local_var_63_135
													_ = __local_var_68_142
													__local_var_69_143 := __local_var_64_136
													_ = __local_var_69_143
													var __t145 string
													{
														if __local_var_69_143.Type == 9 && __local_var_69_143.IntVal == 3711209382 {
															__t145 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_69_143.UnsafePtr).V0).StrVal(), ")")
															goto end_branch_145
														}
													}
													{
														if __local_var_69_143.Type == 9 && __local_var_69_143.IntVal == 2465973597 {
															__t145 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_67_140, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_69_143.UnsafePtr).V0).StrVal(), ")")
															goto end_branch_145
														}
													}
													{
														__t145 = gopurs_runtime.Fail[string]("Failed pattern match")
													}
												end_branch_145:
													message_70_144 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_66_138, "show"), BoxRec_Main_3800375352(__local_var_68_142.V1)).StrVal(), ")\x0aActual:   ", __t145)
													__local_var_71_146 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_70_144))
													_ = __local_var_71_146
													var __t148 gopurs_runtime.Value
													if (result_65_137) != (true) {
														__t148 = __local_var_71_146
													} else {
														__t148 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
															return Get_Data_Unit_unit()
														})
													}
													__local_var_72_147 := __t148
													__local_var_73_149 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
														_dollar___unused_73_150 := gopurs_runtime.Apply(__local_var_72_147, gopurs_runtime.Value{})
														_ = _dollar___unused_73_150
														return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_70_144), gopurs_runtime.Bool(result_65_137), gopurs_runtime.Value{})
													})
													__local_var_74_151 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
														_dollar___unused_74_152 := gopurs_runtime.Apply(__local_var_73_149, gopurs_runtime.Value{})
														_ = _dollar___unused_74_152
														__local_var_75_153 := struct {
															V0 gopurs_runtime.Value
															V1 struct {
																P_outer struct {
																	P_required int64
																}
															}
															V2 bool
														}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "outer", gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "required", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}}))}, struct {
															P_outer struct {
																P_required int64
															}
														}{}, false}
														__local_var_76_154 := gopurs_runtime.Apply(Get_Main___json_schema_2(), Call_Main_object([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "outer", Call_Main_object([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{})})}))
														result_77_155 := Call_Main_eqEither2___eq(__local_var_76_154, func() gopurs_runtime.Value {
															_v := __local_var_75_153
															if _v.V2 {
																return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
																	orig := _v.V1
																	_ = orig
																	return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_4, func() gopurs_runtime.Value {
																		orig := orig.P_outer
																		_ = orig
																		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_5, gopurs_runtime.Int(orig.P_required))
																	}())
																}()})}
															}
															return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
														}())
														_ = result_77_155
														__local_var_78_156 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_outerIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_requiredIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))
														_ = __local_var_78_156
														__local_var_79_157 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_outerIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_requiredIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))
														_ = __local_var_79_157
														__local_var_80_158 := __local_var_75_153
														_ = __local_var_80_158
														__local_var_81_159 := __local_var_76_154
														_ = __local_var_81_159
														var __t161 string
														{
															if __local_var_81_159.Type == 9 && __local_var_81_159.IntVal == 3711209382 {
																__t161 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_81_159.UnsafePtr).V0).StrVal(), ")")
																goto end_branch_161
															}
														}
														{
															if __local_var_81_159.Type == 9 && __local_var_81_159.IntVal == 2465973597 {
																__t161 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_79_157, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_81_159.UnsafePtr).V0).StrVal(), ")")
																goto end_branch_161
															}
														}
														{
															__t161 = gopurs_runtime.Fail[string]("Failed pattern match")
														}
													end_branch_161:
														message_82_160 := gopurs_runtime.ConcatString4("Expected: (Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, __local_var_80_158.V0).StrVal(), ")\x0aActual:   ", __t161)
														__local_var_83_162 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_82_160))
														_ = __local_var_83_162
														var __t164 gopurs_runtime.Value
														if (result_77_155) != (true) {
															__t164 = __local_var_83_162
														} else {
															__t164 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																return Get_Data_Unit_unit()
															})
														}
														__local_var_84_163 := __t164
														__local_var_85_165 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
															_dollar___unused_85_166 := gopurs_runtime.Apply(__local_var_84_163, gopurs_runtime.Value{})
															_ = _dollar___unused_85_166
															return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_82_160), gopurs_runtime.Bool(result_77_155), gopurs_runtime.Value{})
														})
														__local_var_86_167 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
															_dollar___unused_86_168 := gopurs_runtime.Apply(__local_var_85_165, gopurs_runtime.Value{})
															_ = _dollar___unused_86_168
															__local_var_87_169 := gopurs_runtime.Apply2(Get_Effect_Ref_write(), gopurs_runtime.IntArray([]int64{}), Get_Main_calls())
															__local_var_88_170 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																_dollar___unused_88_171 := gopurs_runtime.Apply(__local_var_87_169, gopurs_runtime.Value{})
																_ = _dollar___unused_88_171
																first_89_172 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
																	_v := Call_Main_decodeCustom(Call_Foreign_Object_singleton__2505508685("head", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))))
																	if _v.V2 {
																		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
																	}
																	return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
																}())
																second_90_173 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
																	_v := Call_Main_decodeCustom(Call_Foreign_Object_singleton__2505508685("head", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(2.0))))
																	if _v.V2 {
																		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
																	}
																	return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
																}())
																__local_var_91_174 := gopurs_runtime.Apply(Get_Effect_Ref_read(), first_89_172)
																__local_var_92_175 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																	actual_92_176 := gopurs_runtime.Apply(__local_var_91_174, gopurs_runtime.Value{})
																	__local_var_93_177 := struct {
																		V0 gopurs_runtime.Value
																		V1 GRec_Main_617181510
																		V2 bool
																	}{gopurs_runtime.Value{}, GRec_Main_617181510{int64(1), int64(41)}, true}
																	__local_var_94_178 := actual_92_176
																	result_95_179 := Call_Main_eqEither3___eq(__local_var_94_178, func() gopurs_runtime.Value {
																		_v := __local_var_93_177
																		if _v.V2 {
																			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
																		}
																		return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
																	}())
																	_ = result_95_179
																	__local_var_96_180 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_headIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
																	_ = __local_var_96_180
																	__local_var_97_181 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_headIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
																	_ = __local_var_97_181
																	__local_var_98_182 := __local_var_93_177
																	_ = __local_var_98_182
																	__local_var_99_183 := __local_var_94_178
																	_ = __local_var_99_183
																	var __t185 string
																	{
																		if __local_var_99_183.Type == 9 && __local_var_99_183.IntVal == 3711209382 {
																			__t185 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_99_183.UnsafePtr).V0).StrVal(), ")")
																			goto end_branch_185
																		}
																	}
																	{
																		if __local_var_99_183.Type == 9 && __local_var_99_183.IntVal == 2465973597 {
																			__t185 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_97_181, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_99_183.UnsafePtr).V0).StrVal(), ")")
																			goto end_branch_185
																		}
																	}
																	{
																		__t185 = gopurs_runtime.Fail[string]("Failed pattern match")
																	}
																end_branch_185:
																	message_100_184 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_96_180, "show"), BoxRec_Main_617181510(__local_var_98_182.V1)).StrVal(), ")\x0aActual:   ", __t185)
																	__local_var_101_186 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_100_184))
																	_ = __local_var_101_186
																	var __t188 gopurs_runtime.Value
																	if (result_95_179) != (true) {
																		__t188 = gopurs_runtime.Apply(__local_var_101_186, gopurs_runtime.Value{})
																	} else {
																		__t188 = Get_Data_Unit_unit()
																	}
																	_dollar___unused_103_187 := __t188
																	_ = _dollar___unused_103_187
																	return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_100_184), gopurs_runtime.Bool(result_95_179), gopurs_runtime.Value{})
																})
																__local_var_93_189 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																	_dollar___unused_93_190 := gopurs_runtime.Apply(__local_var_92_175, gopurs_runtime.Value{})
																	_ = _dollar___unused_93_190
																	__local_var_94_191 := gopurs_runtime.Apply(Get_Effect_Ref_read(), second_90_173)
																	__local_var_95_192 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																		actual_95_193 := gopurs_runtime.Apply(__local_var_94_191, gopurs_runtime.Value{})
																		__local_var_96_194 := struct {
																			V0 gopurs_runtime.Value
																			V1 GRec_Main_617181510
																			V2 bool
																		}{gopurs_runtime.Value{}, GRec_Main_617181510{int64(2), int64(41)}, true}
																		__local_var_97_195 := actual_95_193
																		result_98_196 := Call_Main_eqEither3___eq(__local_var_97_195, func() gopurs_runtime.Value {
																			_v := __local_var_96_194
																			if _v.V2 {
																				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
																			}
																			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
																		}())
																		_ = result_98_196
																		__local_var_99_197 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_headIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
																		_ = __local_var_99_197
																		__local_var_100_198 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_headIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
																		_ = __local_var_100_198
																		__local_var_101_199 := __local_var_96_194
																		_ = __local_var_101_199
																		__local_var_102_200 := __local_var_97_195
																		_ = __local_var_102_200
																		var __t202 string
																		{
																			if __local_var_102_200.Type == 9 && __local_var_102_200.IntVal == 3711209382 {
																				__t202 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_102_200.UnsafePtr).V0).StrVal(), ")")
																				goto end_branch_202
																			}
																		}
																		{
																			if __local_var_102_200.Type == 9 && __local_var_102_200.IntVal == 2465973597 {
																				__t202 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_100_198, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_102_200.UnsafePtr).V0).StrVal(), ")")
																				goto end_branch_202
																			}
																		}
																		{
																			__t202 = gopurs_runtime.Fail[string]("Failed pattern match")
																		}
																	end_branch_202:
																		message_103_201 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_99_197, "show"), BoxRec_Main_617181510(__local_var_101_199.V1)).StrVal(), ")\x0aActual:   ", __t202)
																		__local_var_104_203 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_103_201))
																		_ = __local_var_104_203
																		var __t205 gopurs_runtime.Value
																		if (result_98_196) != (true) {
																			__t205 = gopurs_runtime.Apply(__local_var_104_203, gopurs_runtime.Value{})
																		} else {
																			__t205 = Get_Data_Unit_unit()
																		}
																		_dollar___unused_106_204 := __t205
																		_ = _dollar___unused_106_204
																		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_103_201), gopurs_runtime.Bool(result_98_196), gopurs_runtime.Value{})
																	})
																	__local_var_96_206 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																		_dollar___unused_96_207 := gopurs_runtime.Apply(__local_var_95_192, gopurs_runtime.Value{})
																		_ = _dollar___unused_96_207
																		__local_var_97_208 := GRec_Main_161955699{int64(41)}
																		__local_var_98_209 := func() struct {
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
																		__callback_fn_211 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
																		__callback_arg_212 := __local_var_97_208
																		__callback_fn_213 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
																		__callback_arg_214 := __local_var_98_209
																		message_99_210 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_161955699) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
																			if __native_callback_ok {
																				return __native_callback(__callback_arg_212)
																			}
																			return gopurs_runtime.Apply(__callback_fn_211, func() gopurs_runtime.Value {
																				orig := __callback_arg_212
																				_ = orig
																				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_tail))
																			}())
																		}(gopurs_runtime.FunctionData[func(GRec_Main_161955699) gopurs_runtime.Value](__callback_fn_211)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_161955699) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
																			if __native_callback_ok {
																				return __native_callback(__callback_arg_214)
																			}
																			return gopurs_runtime.Apply(__callback_fn_213, func() gopurs_runtime.Value {
																				orig := __callback_arg_214
																				_ = orig
																				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_tail))
																			}())
																		}(gopurs_runtime.FunctionData[func(GRec_Main_161955699) gopurs_runtime.Value](__callback_fn_213)).StrVal())
																		__local_var_100_215 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																			_dollar___unused_100_216 := Get_Data_Unit_unit()
																			_ = _dollar___unused_100_216
																			return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_99_210), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
																		})
																		__local_var_101_217 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																			_dollar___unused_101_218 := gopurs_runtime.Apply(__local_var_100_215, gopurs_runtime.Value{})
																			_ = _dollar___unused_101_218
																			__local_var_102_219 := false
																			_ = __local_var_102_219
																			__callback_fn_221 := Get_Record_Unsafe_unsafeHas()
																			__callback_arg_222 := "head"
																			__callback_arg_223 := func() struct {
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
																			__local_var_103_220 := (func(__native_callback func(string, GRec_Main_161955699) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
																				if __native_callback_ok {
																					return __native_callback(__callback_arg_222, __callback_arg_223)
																				}
																				return gopurs_runtime.Apply2(__callback_fn_221, gopurs_runtime.Str(__callback_arg_222), func() gopurs_runtime.Value {
																					orig := __callback_arg_223
																					_ = orig
																					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_tail))
																				}())
																			}(gopurs_runtime.FunctionData[func(string, GRec_Main_161955699) gopurs_runtime.Value](__callback_fn_221)).IntVal) != (0)
																			result_104_224 := (__local_var_103_220) != (true)
																			_ = result_104_224
																			var __t226 string
																			{
																				if __local_var_103_220 {
																					__t226 = "\x0aActual:   true"
																					goto end_branch_226
																				}
																			}
																			{
																				__t226 = "\x0aActual:   false"
																			}
																		end_branch_226:
																			message_105_225 := gopurs_runtime.ConcatString("Expected: false", __t226)
																			__local_var_106_227 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_105_225))
																			_ = __local_var_106_227
																			var __t229 gopurs_runtime.Value
																			if (result_104_224) != (true) {
																				__t229 = __local_var_106_227
																			} else {
																				__t229 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																					return Get_Data_Unit_unit()
																				})
																			}
																			__local_var_107_228 := __t229
																			__local_var_108_230 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																				_dollar___unused_108_231 := gopurs_runtime.Apply(__local_var_107_228, gopurs_runtime.Value{})
																				_ = _dollar___unused_108_231
																				return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_105_225), gopurs_runtime.Bool(result_104_224), gopurs_runtime.Value{})
																			})
																			__local_var_109_232 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																				_dollar___unused_109_233 := gopurs_runtime.Apply(__local_var_108_230, gopurs_runtime.Value{})
																				_ = _dollar___unused_109_233
																				__local_var_110_234 := gopurs_runtime.Apply(Get_Effect_Ref_read(), Get_Main_calls())
																				__local_var_111_235 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																					actual_111_236 := gopurs_runtime.Apply(__local_var_110_234, gopurs_runtime.Value{})
																					__local_var_112_237 := []int64{int64(100), int64(100)}
																					__local_var_113_238 := actual_111_236
																					arrayEq_arg_240 := __local_var_113_238
																					_ = arrayEq_arg_240
																					arrayEq_arg_241 := __local_var_112_237
																					_ = arrayEq_arg_241
																					result_114_239 := func() bool {
																						arrayEq_leftValue := arrayEq_arg_240
																						arrayEq_rightValue := arrayEq_arg_241
																						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
																						return true
																					}()
																					_ = result_114_239
																					message_115_242 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_112_237)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_113_238).StrVal())
																					__local_var_116_243 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_115_242))
																					_ = __local_var_116_243
																					var __t245 gopurs_runtime.Value
																					if (result_114_239) != (true) {
																						__t245 = gopurs_runtime.Apply(__local_var_116_243, gopurs_runtime.Value{})
																					} else {
																						__t245 = Get_Data_Unit_unit()
																					}
																					_dollar___unused_118_244 := __t245
																					_ = _dollar___unused_118_244
																					return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_115_242), gopurs_runtime.Bool(result_114_239), gopurs_runtime.Value{})
																				})
																				__local_var_112_246 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																					_dollar___unused_112_247 := gopurs_runtime.Apply(__local_var_111_235, gopurs_runtime.Value{})
																					_ = _dollar___unused_112_247
																					__local_var_113_248 := gopurs_runtime.Apply2(Get_Effect_Ref_write(), gopurs_runtime.IntArray([]int64{}), Get_Main_calls())
																					__local_var_114_249 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																						_dollar___unused_114_250 := gopurs_runtime.Apply(__local_var_113_248, gopurs_runtime.Value{})
																						_ = _dollar___unused_114_250
																						__local_var_115_251 := struct {
																							V0 gopurs_runtime.Value
																							V1 GRec_Main_617181510
																							V2 bool
																						}{gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "head", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}, struct {
																							P_head int64
																							P_tail int64
																						}{}, false}
																						__local_var_116_252 := Call_Main_decodeCustom(Get_Foreign_Object_empty())
																						result_117_253 := Call_Main_eqEither3___eq(func() gopurs_runtime.Value {
																							_v := __local_var_116_252
																							if _v.V2 {
																								return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
																							}
																							return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
																						}(), func() gopurs_runtime.Value {
																							_v := __local_var_115_251
																							if _v.V2 {
																								return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
																							}
																							return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
																						}())
																						_ = result_117_253
																						__local_var_118_254 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_headIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
																						_ = __local_var_118_254
																						__local_var_119_255 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_headIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
																						_ = __local_var_119_255
																						__local_var_120_256 := __local_var_115_251
																						_ = __local_var_120_256
																						__local_var_121_257 := __local_var_116_252
																						_ = __local_var_121_257
																						var __t259 string
																						if !(__local_var_121_257.V2) {
																							__t259 = gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, __local_var_121_257.V0).StrVal(), ")")
																						} else {
																							__t259 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_119_255, "show"), BoxRec_Main_617181510(__local_var_121_257.V1)).StrVal(), ")")
																						}
																						message_122_258 := gopurs_runtime.ConcatString4("Expected: (Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, __local_var_120_256.V0).StrVal(), ")\x0aActual:   ", __t259)
																						__local_var_123_260 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_122_258))
																						_ = __local_var_123_260
																						var __t262 gopurs_runtime.Value
																						if (result_117_253) != (true) {
																							__t262 = __local_var_123_260
																						} else {
																							__t262 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																								return Get_Data_Unit_unit()
																							})
																						}
																						__local_var_124_261 := __t262
																						__local_var_125_263 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																							_dollar___unused_125_264 := gopurs_runtime.Apply(__local_var_124_261, gopurs_runtime.Value{})
																							_ = _dollar___unused_125_264
																							return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_122_258), gopurs_runtime.Bool(result_117_253), gopurs_runtime.Value{})
																						})
																						__local_var_126_265 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																							_dollar___unused_126_266 := gopurs_runtime.Apply(__local_var_125_263, gopurs_runtime.Value{})
																							_ = _dollar___unused_126_266
																							__local_var_127_267 := gopurs_runtime.Apply(Get_Effect_Ref_read(), Get_Main_calls())
																							__local_var_128_268 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																								actual_128_269 := gopurs_runtime.Apply(__local_var_127_267, gopurs_runtime.Value{})
																								__local_var_129_270 := []int64{}
																								__local_var_130_271 := actual_128_269
																								arrayEq_arg_273 := __local_var_130_271
																								_ = arrayEq_arg_273
																								arrayEq_arg_274 := __local_var_129_270
																								_ = arrayEq_arg_274
																								result_131_272 := func() bool {
																									arrayEq_leftValue := arrayEq_arg_273
																									arrayEq_rightValue := arrayEq_arg_274
																									return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
																									return true
																								}()
																								_ = result_131_272
																								message_132_275 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_129_270)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_130_271).StrVal())
																								__local_var_133_276 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_132_275))
																								_ = __local_var_133_276
																								var __t278 gopurs_runtime.Value
																								if (result_131_272) != (true) {
																									__t278 = gopurs_runtime.Apply(__local_var_133_276, gopurs_runtime.Value{})
																								} else {
																									__t278 = Get_Data_Unit_unit()
																								}
																								_dollar___unused_135_277 := __t278
																								_ = _dollar___unused_135_277
																								return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_132_275), gopurs_runtime.Bool(result_131_272), gopurs_runtime.Value{})
																							})
																							__local_var_129_279 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																								_dollar___unused_129_280 := gopurs_runtime.Apply(__local_var_128_268, gopurs_runtime.Value{})
																								_ = _dollar___unused_129_280
																								return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
																							})
																							__local_var_130_281 := __local_var_129_279
																							return gopurs_runtime.Apply(__local_var_130_281, gopurs_runtime.Value{})
																						})
																						__local_var_127_282 := __local_var_126_265
																						return gopurs_runtime.Apply(__local_var_127_282, gopurs_runtime.Value{})
																					})
																					__local_var_115_283 := __local_var_114_249
																					return gopurs_runtime.Apply(__local_var_115_283, gopurs_runtime.Value{})
																				})
																				__local_var_113_284 := __local_var_112_246
																				return gopurs_runtime.Apply(__local_var_113_284, gopurs_runtime.Value{})
																			})
																			__local_var_110_285 := __local_var_109_232
																			return gopurs_runtime.Apply(__local_var_110_285, gopurs_runtime.Value{})
																		})
																		__local_var_102_286 := __local_var_101_217
																		return gopurs_runtime.Apply(__local_var_102_286, gopurs_runtime.Value{})
																	})
																	__local_var_97_287 := __local_var_96_206
																	return gopurs_runtime.Apply(__local_var_97_287, gopurs_runtime.Value{})
																})
																__local_var_94_288 := __local_var_93_189
																return gopurs_runtime.Apply(__local_var_94_288, gopurs_runtime.Value{})
															})
															__local_var_89_289 := __local_var_88_170
															return gopurs_runtime.Apply(__local_var_89_289, gopurs_runtime.Value{})
														})
														__local_var_87_290 := __local_var_86_167
														return gopurs_runtime.Apply(__local_var_87_290, gopurs_runtime.Value{})
													})
													__local_var_75_291 := __local_var_74_151
													return gopurs_runtime.Apply(__local_var_75_291, gopurs_runtime.Value{})
												})
												__local_var_63_292 := __local_var_62_133
												return gopurs_runtime.Apply(__local_var_63_292, gopurs_runtime.Value{})
											})
											__local_var_51_293 := __local_var_50_115
											return gopurs_runtime.Apply(__local_var_51_293, gopurs_runtime.Value{})
										})
										__local_var_48_294 := __local_var_47_101
										return gopurs_runtime.Apply(__local_var_48_294, gopurs_runtime.Value{})
									})
									__local_var_36_295 := __local_var_35_85
									return gopurs_runtime.Apply(__local_var_36_295, gopurs_runtime.Value{})
								})
								__local_var_34_296 := __local_var_33_82
								return gopurs_runtime.Apply(__local_var_34_296, gopurs_runtime.Value{})
							}
							__local_var_31_297 := __local_var_30_62
							return __local_var_31_297(gopurs_runtime.Value{})
						}
						__local_var_19_298 := __local_var_18_34
						return __local_var_19_298(gopurs_runtime.Value{})
					}
					__local_var_17_299 := __local_var_16_31
					return __local_var_17_299(gopurs_runtime.Value{})
				}
				__local_var_14_300 := __local_var_13_17
				return __local_var_14_300(gopurs_runtime.Value{})
			})
			__local_var_2_301 := __local_var_1_1
			return __local_var_2_301
		}()
	})
	return cache_Main_main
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
	return argonautSchemaResult{value: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_6, value1, value0), ok: true}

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
	return argonautSchemaResult{value: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_6, value1, value0), ok: true}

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
	return argonautSchemaResult{value: gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_4, value0), ok: true}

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
	return argonautSchemaResult{value: gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_5, value0), ok: true}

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
							var __t_tag_4 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
							_ = __t_tag_4
							__t15 = (__t_tag_4.Type == 9 && __t_tag_4.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V0))
							goto end_branch_15
						case 2101242581:
							var __t_tag_6 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
							_ = __t_tag_6
							var __t_and_8 bool = false
							if __t_tag_6.Type == 9 && __t_tag_6.IntVal == 2101242581 {
								var __t_tag_7 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V0)
								_ = __t_tag_7
								__t_and_8 = (uint32(__t_tag_7.IntVal) == 902936544)
							}
							__t15 = __t_and_8
							goto end_branch_15
						case 1044667600:
							var __t_tag_10 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
							_ = __t_tag_10
							__t15 = (__t_tag_10.Type == 9 && __t_tag_10.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V1).IntVal) != (0)))
							goto end_branch_15
						case 1896025177:
							var __t_tag_12 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
							_ = __t_tag_12
							__t15 = (__t_tag_12.Type == 9 && __t_tag_12.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V1).IntVal) != (0)))
							goto end_branch_15
						case 2718035288:
							var __t_tag_14 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
							_ = __t_tag_14
							__t15 = (__t_tag_14.Type == 9 && __t_tag_14.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V1).IntVal) != (0)))
							goto end_branch_15
						}
					}
					{
						var __t_tag_0 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0
						_ = __t_tag_0
						var __t_and_2 bool = false
						if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3199441748 {
							var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
							_ = __t_tag_1
							__t_and_2 = (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 3199441748)
						}
						__t15 = __t_and_2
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
	return gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := Get_Main_calls()
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		refMod_st_1.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_1, gopurs_runtime.IntArray([]int64{value_0}))
		refMod_val_1 := gopurs_runtime.Value{}
		_ = refMod_val_1
		refMod_st_1.Mu.Unlock()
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
		}{gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}, struct {
			P_tail int64
		}{}, false}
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

func Rebox_Main_2826095630_348932501(in *Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]) *Constructor_Data_Semiring_Semiring[int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Semiring_Semiring[int64]{}
	out.V0 = in.V0
	out.V1 = in.V1
	out.V2 = in.V2.IntVal
	out.V3 = in.V3.IntVal
	return out
}

func Rebox_Main_2826095630_602713622(in *Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]) *Constructor_Data_Semiring_Semiring[float64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Semiring_Semiring[float64]{}
	out.V0 = in.V0
	out.V1 = in.V1
	out.V2 = in.V2.FloatVal()
	out.V3 = in.V3.FloatVal()
	return out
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

var GopursRecordKeys_4d61696e_4 = gopurs_runtime.InternRecordKeys1("outer")

var GopursRecordKeys_4d61696e_5 = gopurs_runtime.InternRecordKeys1("required")

var GopursRecordKeys_4d61696e_6 = gopurs_runtime.InternRecordKeys2("b", "a")

var GopursRecordKeys_4d61696e_7 = gopurs_runtime.InternRecordKeys3("a", "b", "c")

var GopursRecordKeys_4d61696e_8 = gopurs_runtime.InternRecordKeys2("a", "b")

var GopursRecordKeys_4d61696e_9 = gopurs_runtime.InternRecordKeys2("head", "tail")
