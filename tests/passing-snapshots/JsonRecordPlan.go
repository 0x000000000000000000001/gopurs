package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_161955699 = struct {
	P_tail int64
}

type GRec_Main_29701614 = struct {
	P_actual   gopurs_runtime.Value
	P_expected gopurs_runtime.Value
}

type GRec_Main_617181510 = struct {
	P_head int64
	P_tail int64
}

type GRec_Main_885756974 = struct {
	P_actual   []int64
	P_expected []int64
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

var cache_Main_eqEither1 gopurs_runtime.Value
var once_Main_eqEither1 sync.Once

func Get_Main_eqEither1() gopurs_runtime.Value {
	once_Main_eqEither1.Do(func() {
		cache_Main_eqEither1 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t80 gopurs_runtime.Value
			{
				if x_0.Type == 9 && x_0.IntVal == 3711209382 {
					var __t_and_79 bool = false
					if y_1.Type == 9 && y_1.IntVal == 3711209382 {
						var __t78 bool
						{
							var __t_tag_12 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
							_ = __t_tag_12
							if __t_tag_12.Type == 9 && __t_tag_12.IntVal == 2887704423 {
								var __t_tag_13 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
								_ = __t_tag_13
								__t78 = (__t_tag_13.Type == 9 && __t_tag_13.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0))
								goto end_branch_78
							}
						}
						{
							var __t_tag_14 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
							_ = __t_tag_14
							if __t_tag_14.Type == 9 && __t_tag_14.IntVal == 2101242581 {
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
							}
						}
						{
							var __t_tag_18 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
							_ = __t_tag_18
							if __t_tag_18.Type == 9 && __t_tag_18.IntVal == 1044667600 {
								var __t_tag_19 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
								_ = __t_tag_19
								var __t_and_37 bool = false
								if __t_tag_19.Type == 9 && __t_tag_19.IntVal == 1044667600 {
									var __t_and_36 bool = false
									if ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
										var __t35 bool
										{
											var __t_tag_23 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_23
											if __t_tag_23.Type == 9 && __t_tag_23.IntVal == 2887704423 {
												var __t_tag_24 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_24
												__t35 = (__t_tag_24.Type == 9 && __t_tag_24.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
												goto end_branch_35
											}
										}
										{
											var __t_tag_25 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_25
											if __t_tag_25.Type == 9 && __t_tag_25.IntVal == 2101242581 {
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
											}
										}
										{
											var __t_tag_29 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_29
											if __t_tag_29.Type == 9 && __t_tag_29.IntVal == 1044667600 {
												var __t_tag_30 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_30
												__t35 = (__t_tag_30.Type == 9 && __t_tag_30.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_35
											}
										}
										{
											var __t_tag_31 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_31
											if __t_tag_31.Type == 9 && __t_tag_31.IntVal == 1896025177 {
												var __t_tag_32 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_32
												__t35 = (__t_tag_32.Type == 9 && __t_tag_32.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_35
											}
										}
										{
											var __t_tag_33 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_33
											if __t_tag_33.Type == 9 && __t_tag_33.IntVal == 2718035288 {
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
							}
						}
						{
							var __t_tag_38 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
							_ = __t_tag_38
							if __t_tag_38.Type == 9 && __t_tag_38.IntVal == 1896025177 {
								var __t_tag_39 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
								_ = __t_tag_39
								var __t_and_57 bool = false
								if __t_tag_39.Type == 9 && __t_tag_39.IntVal == 1896025177 {
									var __t_and_56 bool = false
									if ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
										var __t55 bool
										{
											var __t_tag_43 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_43
											if __t_tag_43.Type == 9 && __t_tag_43.IntVal == 2887704423 {
												var __t_tag_44 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_44
												__t55 = (__t_tag_44.Type == 9 && __t_tag_44.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
												goto end_branch_55
											}
										}
										{
											var __t_tag_45 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_45
											if __t_tag_45.Type == 9 && __t_tag_45.IntVal == 2101242581 {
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
											}
										}
										{
											var __t_tag_49 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_49
											if __t_tag_49.Type == 9 && __t_tag_49.IntVal == 1044667600 {
												var __t_tag_50 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_50
												__t55 = (__t_tag_50.Type == 9 && __t_tag_50.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_55
											}
										}
										{
											var __t_tag_51 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_51
											if __t_tag_51.Type == 9 && __t_tag_51.IntVal == 1896025177 {
												var __t_tag_52 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_52
												__t55 = (__t_tag_52.Type == 9 && __t_tag_52.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_55
											}
										}
										{
											var __t_tag_53 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_53
											if __t_tag_53.Type == 9 && __t_tag_53.IntVal == 2718035288 {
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
							}
						}
						{
							var __t_tag_58 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
							_ = __t_tag_58
							if __t_tag_58.Type == 9 && __t_tag_58.IntVal == 2718035288 {
								var __t_tag_59 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
								_ = __t_tag_59
								var __t_and_77 bool = false
								if __t_tag_59.Type == 9 && __t_tag_59.IntVal == 2718035288 {
									var __t_and_76 bool = false
									if ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
										var __t75 bool
										{
											var __t_tag_63 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_63
											if __t_tag_63.Type == 9 && __t_tag_63.IntVal == 2887704423 {
												var __t_tag_64 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_64
												__t75 = (__t_tag_64.Type == 9 && __t_tag_64.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
												goto end_branch_75
											}
										}
										{
											var __t_tag_65 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_65
											if __t_tag_65.Type == 9 && __t_tag_65.IntVal == 2101242581 {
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
											}
										}
										{
											var __t_tag_69 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_69
											if __t_tag_69.Type == 9 && __t_tag_69.IntVal == 1044667600 {
												var __t_tag_70 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_70
												__t75 = (__t_tag_70.Type == 9 && __t_tag_70.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_75
											}
										}
										{
											var __t_tag_71 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_71
											if __t_tag_71.Type == 9 && __t_tag_71.IntVal == 1896025177 {
												var __t_tag_72 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_72
												__t75 = (__t_tag_72.Type == 9 && __t_tag_72.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_75
											}
										}
										{
											var __t_tag_73 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_73
											if __t_tag_73.Type == 9 && __t_tag_73.IntVal == 2718035288 {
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
					__t80 = gopurs_runtime.Bool(__t_and_79)
					goto end_branch_80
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
				__t80 = gopurs_runtime.Bool(__t_and_8)
			}
		end_branch_80:
			return __t80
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

var cache_Main_eqEither2 gopurs_runtime.Value
var once_Main_eqEither2 sync.Once

func Get_Main_eqEither2() gopurs_runtime.Value {
	once_Main_eqEither2.Do(func() {
		cache_Main_eqEither2 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t71 gopurs_runtime.Value
			{
				if x_0.Type == 9 && x_0.IntVal == 3711209382 {
					var __t_and_70 bool = false
					if y_1.Type == 9 && y_1.IntVal == 3711209382 {
						var __t69 bool
						{
							var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
							_ = __t_tag_3
							if __t_tag_3.Type == 9 && __t_tag_3.IntVal == 2887704423 {
								var __t_tag_4 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
								_ = __t_tag_4
								__t69 = (__t_tag_4.Type == 9 && __t_tag_4.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0))
								goto end_branch_69
							}
						}
						{
							var __t_tag_5 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
							_ = __t_tag_5
							if __t_tag_5.Type == 9 && __t_tag_5.IntVal == 2101242581 {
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
							}
						}
						{
							var __t_tag_9 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
							_ = __t_tag_9
							if __t_tag_9.Type == 9 && __t_tag_9.IntVal == 1044667600 {
								var __t_tag_10 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
								_ = __t_tag_10
								var __t_and_28 bool = false
								if __t_tag_10.Type == 9 && __t_tag_10.IntVal == 1044667600 {
									var __t_and_27 bool = false
									if ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
										var __t26 bool
										{
											var __t_tag_14 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_14
											if __t_tag_14.Type == 9 && __t_tag_14.IntVal == 2887704423 {
												var __t_tag_15 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_15
												__t26 = (__t_tag_15.Type == 9 && __t_tag_15.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
												goto end_branch_26
											}
										}
										{
											var __t_tag_16 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_16
											if __t_tag_16.Type == 9 && __t_tag_16.IntVal == 2101242581 {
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
											}
										}
										{
											var __t_tag_20 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_20
											if __t_tag_20.Type == 9 && __t_tag_20.IntVal == 1044667600 {
												var __t_tag_21 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_21
												__t26 = (__t_tag_21.Type == 9 && __t_tag_21.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_26
											}
										}
										{
											var __t_tag_22 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_22
											if __t_tag_22.Type == 9 && __t_tag_22.IntVal == 1896025177 {
												var __t_tag_23 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_23
												__t26 = (__t_tag_23.Type == 9 && __t_tag_23.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_26
											}
										}
										{
											var __t_tag_24 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_24
											if __t_tag_24.Type == 9 && __t_tag_24.IntVal == 2718035288 {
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
							}
						}
						{
							var __t_tag_29 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
							_ = __t_tag_29
							if __t_tag_29.Type == 9 && __t_tag_29.IntVal == 1896025177 {
								var __t_tag_30 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
								_ = __t_tag_30
								var __t_and_48 bool = false
								if __t_tag_30.Type == 9 && __t_tag_30.IntVal == 1896025177 {
									var __t_and_47 bool = false
									if ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
										var __t46 bool
										{
											var __t_tag_34 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_34
											if __t_tag_34.Type == 9 && __t_tag_34.IntVal == 2887704423 {
												var __t_tag_35 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_35
												__t46 = (__t_tag_35.Type == 9 && __t_tag_35.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
												goto end_branch_46
											}
										}
										{
											var __t_tag_36 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_36
											if __t_tag_36.Type == 9 && __t_tag_36.IntVal == 2101242581 {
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
											}
										}
										{
											var __t_tag_40 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_40
											if __t_tag_40.Type == 9 && __t_tag_40.IntVal == 1044667600 {
												var __t_tag_41 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_41
												__t46 = (__t_tag_41.Type == 9 && __t_tag_41.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_46
											}
										}
										{
											var __t_tag_42 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_42
											if __t_tag_42.Type == 9 && __t_tag_42.IntVal == 1896025177 {
												var __t_tag_43 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_43
												__t46 = (__t_tag_43.Type == 9 && __t_tag_43.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_46
											}
										}
										{
											var __t_tag_44 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_44
											if __t_tag_44.Type == 9 && __t_tag_44.IntVal == 2718035288 {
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
							}
						}
						{
							var __t_tag_49 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
							_ = __t_tag_49
							if __t_tag_49.Type == 9 && __t_tag_49.IntVal == 2718035288 {
								var __t_tag_50 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
								_ = __t_tag_50
								var __t_and_68 bool = false
								if __t_tag_50.Type == 9 && __t_tag_50.IntVal == 2718035288 {
									var __t_and_67 bool = false
									if ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
										var __t66 bool
										{
											var __t_tag_54 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_54
											if __t_tag_54.Type == 9 && __t_tag_54.IntVal == 2887704423 {
												var __t_tag_55 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_55
												__t66 = (__t_tag_55.Type == 9 && __t_tag_55.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
												goto end_branch_66
											}
										}
										{
											var __t_tag_56 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_56
											if __t_tag_56.Type == 9 && __t_tag_56.IntVal == 2101242581 {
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
											}
										}
										{
											var __t_tag_60 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_60
											if __t_tag_60.Type == 9 && __t_tag_60.IntVal == 1044667600 {
												var __t_tag_61 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_61
												__t66 = (__t_tag_61.Type == 9 && __t_tag_61.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_66
											}
										}
										{
											var __t_tag_62 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_62
											if __t_tag_62.Type == 9 && __t_tag_62.IntVal == 1896025177 {
												var __t_tag_63 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_63
												__t66 = (__t_tag_63.Type == 9 && __t_tag_63.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_66
											}
										}
										{
											var __t_tag_64 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_64
											if __t_tag_64.Type == 9 && __t_tag_64.IntVal == 2718035288 {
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
					__t71 = gopurs_runtime.Bool(__t_and_70)
					goto end_branch_71
				}
			}
			{
				__t71 = gopurs_runtime.Bool((x_0.Type == 9 && x_0.IntVal == 2465973597) && ((y_1.Type == 9 && y_1.IntVal == 2465973597) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, "outer"), "required").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0, "outer"), "required").IntVal))))
			}
		end_branch_71:
			return __t71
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

var cache_Main_eqEither3 gopurs_runtime.Value
var once_Main_eqEither3 sync.Once

func Get_Main_eqEither3() gopurs_runtime.Value {
	once_Main_eqEither3.Do(func() {
		cache_Main_eqEither3 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t71 gopurs_runtime.Value
			{
				if x_0.Type == 9 && x_0.IntVal == 3711209382 {
					var __t_and_70 bool = false
					if y_1.Type == 9 && y_1.IntVal == 3711209382 {
						var __t69 bool
						{
							var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
							_ = __t_tag_3
							if __t_tag_3.Type == 9 && __t_tag_3.IntVal == 2887704423 {
								var __t_tag_4 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
								_ = __t_tag_4
								__t69 = (__t_tag_4.Type == 9 && __t_tag_4.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0))
								goto end_branch_69
							}
						}
						{
							var __t_tag_5 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
							_ = __t_tag_5
							if __t_tag_5.Type == 9 && __t_tag_5.IntVal == 2101242581 {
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
							}
						}
						{
							var __t_tag_9 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
							_ = __t_tag_9
							if __t_tag_9.Type == 9 && __t_tag_9.IntVal == 1044667600 {
								var __t_tag_10 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
								_ = __t_tag_10
								var __t_and_28 bool = false
								if __t_tag_10.Type == 9 && __t_tag_10.IntVal == 1044667600 {
									var __t_and_27 bool = false
									if ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
										var __t26 bool
										{
											var __t_tag_14 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_14
											if __t_tag_14.Type == 9 && __t_tag_14.IntVal == 2887704423 {
												var __t_tag_15 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_15
												__t26 = (__t_tag_15.Type == 9 && __t_tag_15.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
												goto end_branch_26
											}
										}
										{
											var __t_tag_16 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_16
											if __t_tag_16.Type == 9 && __t_tag_16.IntVal == 2101242581 {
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
											}
										}
										{
											var __t_tag_20 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_20
											if __t_tag_20.Type == 9 && __t_tag_20.IntVal == 1044667600 {
												var __t_tag_21 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_21
												__t26 = (__t_tag_21.Type == 9 && __t_tag_21.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_26
											}
										}
										{
											var __t_tag_22 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_22
											if __t_tag_22.Type == 9 && __t_tag_22.IntVal == 1896025177 {
												var __t_tag_23 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_23
												__t26 = (__t_tag_23.Type == 9 && __t_tag_23.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_26
											}
										}
										{
											var __t_tag_24 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_24
											if __t_tag_24.Type == 9 && __t_tag_24.IntVal == 2718035288 {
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
							}
						}
						{
							var __t_tag_29 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
							_ = __t_tag_29
							if __t_tag_29.Type == 9 && __t_tag_29.IntVal == 1896025177 {
								var __t_tag_30 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
								_ = __t_tag_30
								var __t_and_48 bool = false
								if __t_tag_30.Type == 9 && __t_tag_30.IntVal == 1896025177 {
									var __t_and_47 bool = false
									if ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
										var __t46 bool
										{
											var __t_tag_34 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_34
											if __t_tag_34.Type == 9 && __t_tag_34.IntVal == 2887704423 {
												var __t_tag_35 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_35
												__t46 = (__t_tag_35.Type == 9 && __t_tag_35.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
												goto end_branch_46
											}
										}
										{
											var __t_tag_36 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_36
											if __t_tag_36.Type == 9 && __t_tag_36.IntVal == 2101242581 {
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
											}
										}
										{
											var __t_tag_40 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_40
											if __t_tag_40.Type == 9 && __t_tag_40.IntVal == 1044667600 {
												var __t_tag_41 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_41
												__t46 = (__t_tag_41.Type == 9 && __t_tag_41.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_46
											}
										}
										{
											var __t_tag_42 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_42
											if __t_tag_42.Type == 9 && __t_tag_42.IntVal == 1896025177 {
												var __t_tag_43 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_43
												__t46 = (__t_tag_43.Type == 9 && __t_tag_43.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_46
											}
										}
										{
											var __t_tag_44 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_44
											if __t_tag_44.Type == 9 && __t_tag_44.IntVal == 2718035288 {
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
							}
						}
						{
							var __t_tag_49 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
							_ = __t_tag_49
							if __t_tag_49.Type == 9 && __t_tag_49.IntVal == 2718035288 {
								var __t_tag_50 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
								_ = __t_tag_50
								var __t_and_68 bool = false
								if __t_tag_50.Type == 9 && __t_tag_50.IntVal == 2718035288 {
									var __t_and_67 bool = false
									if ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
										var __t66 bool
										{
											var __t_tag_54 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_54
											if __t_tag_54.Type == 9 && __t_tag_54.IntVal == 2887704423 {
												var __t_tag_55 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_55
												__t66 = (__t_tag_55.Type == 9 && __t_tag_55.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
												goto end_branch_66
											}
										}
										{
											var __t_tag_56 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_56
											if __t_tag_56.Type == 9 && __t_tag_56.IntVal == 2101242581 {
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
											}
										}
										{
											var __t_tag_60 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_60
											if __t_tag_60.Type == 9 && __t_tag_60.IntVal == 1044667600 {
												var __t_tag_61 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_61
												__t66 = (__t_tag_61.Type == 9 && __t_tag_61.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_66
											}
										}
										{
											var __t_tag_62 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_62
											if __t_tag_62.Type == 9 && __t_tag_62.IntVal == 1896025177 {
												var __t_tag_63 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_63
												__t66 = (__t_tag_63.Type == 9 && __t_tag_63.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_66
											}
										}
										{
											var __t_tag_64 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_64
											if __t_tag_64.Type == 9 && __t_tag_64.IntVal == 2718035288 {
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
					__t71 = gopurs_runtime.Bool(__t_and_70)
					goto end_branch_71
				}
			}
			{
				__t71 = gopurs_runtime.Bool((x_0.Type == 9 && x_0.IntVal == 2465973597) && ((y_1.Type == 9 && y_1.IntVal == 2465973597) && (((gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, "head").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0, "head").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, "tail").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0, "tail").IntVal)))))
			}
		end_branch_71:
			return __t71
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

var cache_Main_eqRec1 gopurs_runtime.Value
var once_Main_eqRec1 sync.Once

func Get_Main_eqRec1() gopurs_runtime.Value {
	once_Main_eqRec1.Do(func() {
		cache_Main_eqRec1 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2051655826_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_161955699]{1, gopurs_runtime.Func2(func(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_0, "tail").IntVal) == (gopurs_runtime.RecordGet(rb_1, "tail").IntVal))
		})})))}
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

var cache_Main_eqProbe gopurs_runtime.Value
var once_Main_eqProbe sync.Once

func Get_Main_eqProbe() gopurs_runtime.Value {
	once_Main_eqProbe.Do(func() {
		cache_Main_eqProbe = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1053099733_3790796878((&Constructor_Data_Eq_Eq[int64]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((x_0.IntVal) == (y_1.IntVal))
		})})))}
	})
	return cache_Main_eqProbe
}

var cache_Main_eqEither4 gopurs_runtime.Value
var once_Main_eqEither4 sync.Once

func Get_Main_eqEither4() gopurs_runtime.Value {
	once_Main_eqEither4.Do(func() {
		cache_Main_eqEither4 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t71 gopurs_runtime.Value
			{
				if x_0.Type == 9 && x_0.IntVal == 3711209382 {
					var __t_and_70 bool = false
					if y_1.Type == 9 && y_1.IntVal == 3711209382 {
						var __t69 bool
						{
							var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
							_ = __t_tag_3
							if __t_tag_3.Type == 9 && __t_tag_3.IntVal == 2887704423 {
								var __t_tag_4 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
								_ = __t_tag_4
								__t69 = (__t_tag_4.Type == 9 && __t_tag_4.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0))
								goto end_branch_69
							}
						}
						{
							var __t_tag_5 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
							_ = __t_tag_5
							if __t_tag_5.Type == 9 && __t_tag_5.IntVal == 2101242581 {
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
							}
						}
						{
							var __t_tag_9 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
							_ = __t_tag_9
							if __t_tag_9.Type == 9 && __t_tag_9.IntVal == 1044667600 {
								var __t_tag_10 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
								_ = __t_tag_10
								var __t_and_28 bool = false
								if __t_tag_10.Type == 9 && __t_tag_10.IntVal == 1044667600 {
									var __t_and_27 bool = false
									if ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
										var __t26 bool
										{
											var __t_tag_14 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_14
											if __t_tag_14.Type == 9 && __t_tag_14.IntVal == 2887704423 {
												var __t_tag_15 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_15
												__t26 = (__t_tag_15.Type == 9 && __t_tag_15.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
												goto end_branch_26
											}
										}
										{
											var __t_tag_16 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_16
											if __t_tag_16.Type == 9 && __t_tag_16.IntVal == 2101242581 {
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
											}
										}
										{
											var __t_tag_20 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_20
											if __t_tag_20.Type == 9 && __t_tag_20.IntVal == 1044667600 {
												var __t_tag_21 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_21
												__t26 = (__t_tag_21.Type == 9 && __t_tag_21.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_26
											}
										}
										{
											var __t_tag_22 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_22
											if __t_tag_22.Type == 9 && __t_tag_22.IntVal == 1896025177 {
												var __t_tag_23 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_23
												__t26 = (__t_tag_23.Type == 9 && __t_tag_23.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_26
											}
										}
										{
											var __t_tag_24 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_24
											if __t_tag_24.Type == 9 && __t_tag_24.IntVal == 2718035288 {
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
							}
						}
						{
							var __t_tag_29 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
							_ = __t_tag_29
							if __t_tag_29.Type == 9 && __t_tag_29.IntVal == 1896025177 {
								var __t_tag_30 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
								_ = __t_tag_30
								var __t_and_48 bool = false
								if __t_tag_30.Type == 9 && __t_tag_30.IntVal == 1896025177 {
									var __t_and_47 bool = false
									if ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
										var __t46 bool
										{
											var __t_tag_34 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_34
											if __t_tag_34.Type == 9 && __t_tag_34.IntVal == 2887704423 {
												var __t_tag_35 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_35
												__t46 = (__t_tag_35.Type == 9 && __t_tag_35.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
												goto end_branch_46
											}
										}
										{
											var __t_tag_36 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_36
											if __t_tag_36.Type == 9 && __t_tag_36.IntVal == 2101242581 {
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
											}
										}
										{
											var __t_tag_40 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_40
											if __t_tag_40.Type == 9 && __t_tag_40.IntVal == 1044667600 {
												var __t_tag_41 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_41
												__t46 = (__t_tag_41.Type == 9 && __t_tag_41.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_46
											}
										}
										{
											var __t_tag_42 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_42
											if __t_tag_42.Type == 9 && __t_tag_42.IntVal == 1896025177 {
												var __t_tag_43 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_43
												__t46 = (__t_tag_43.Type == 9 && __t_tag_43.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_46
											}
										}
										{
											var __t_tag_44 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_44
											if __t_tag_44.Type == 9 && __t_tag_44.IntVal == 2718035288 {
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
							}
						}
						{
							var __t_tag_49 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0
							_ = __t_tag_49
							if __t_tag_49.Type == 9 && __t_tag_49.IntVal == 2718035288 {
								var __t_tag_50 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0
								_ = __t_tag_50
								var __t_and_68 bool = false
								if __t_tag_50.Type == 9 && __t_tag_50.IntVal == 2718035288 {
									var __t_and_67 bool = false
									if ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V0) {
										var __t66 bool
										{
											var __t_tag_54 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_54
											if __t_tag_54.Type == 9 && __t_tag_54.IntVal == 2887704423 {
												var __t_tag_55 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_55
												__t66 = (__t_tag_55.Type == 9 && __t_tag_55.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0))
												goto end_branch_66
											}
										}
										{
											var __t_tag_56 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_56
											if __t_tag_56.Type == 9 && __t_tag_56.IntVal == 2101242581 {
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
											}
										}
										{
											var __t_tag_60 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_60
											if __t_tag_60.Type == 9 && __t_tag_60.IntVal == 1044667600 {
												var __t_tag_61 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_61
												__t66 = (__t_tag_61.Type == 9 && __t_tag_61.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_66
											}
										}
										{
											var __t_tag_62 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_62
											if __t_tag_62.Type == 9 && __t_tag_62.IntVal == 1896025177 {
												var __t_tag_63 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1
												_ = __t_tag_63
												__t66 = (__t_tag_63.Type == 9 && __t_tag_63.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.UnsafePtr).V1.UnsafePtr).V1).IntVal) != (0)))
												goto end_branch_66
											}
										}
										{
											var __t_tag_64 gopurs_runtime.Value = (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.UnsafePtr).V1
											_ = __t_tag_64
											if __t_tag_64.Type == 9 && __t_tag_64.IntVal == 2718035288 {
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
					__t71 = gopurs_runtime.Bool(__t_and_70)
					goto end_branch_71
				}
			}
			{
				__t71 = gopurs_runtime.Bool((x_0.Type == 9 && x_0.IntVal == 2465973597) && ((y_1.Type == 9 && y_1.IntVal == 2465973597) && (((gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, "a").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0, "a").IntVal)) && (((gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, "b").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0, "b").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0, "c").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0, "c").IntVal))))))
			}
		end_branch_71:
			return __t71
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
			var __t3 gopurs_runtime.Value
			{
				if __local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 3711209382 {
					__t3 = __local_var_1_0
					goto end_branch_3
				}
			}
			{
				if __local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 2465973597 {
					observed_2_1 := Call_Main_observe((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0.IntVal)
					_ = observed_2_1
					var __t2 gopurs_runtime.Value
					{
						if (observed_2_1) < (int64(0)) {
							__t2 = gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "negative probe"}))}})}
							goto end_branch_2
						}
					}
					{
						__t2 = gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Int(observed_2_1)})}
					}
				end_branch_2:
					__t3 = __t2
					goto end_branch_3
				}
			}
			{
				__t3 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_3:
			return __t3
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
		cache_Main_decodeTracked = Call_Data_Argonaut_Decode_Class_decodeJson(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_2()), gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_2()), gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_2()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_cIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), Get_Main_bIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), Get_Main_aIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{})))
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
		__local_var_2_2 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2694870214("", GRec_Main_29701614{gopurs_runtime.Apply(Get_Main_decodeTracked(), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_3 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(3.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(2.0))})}
			objFromArr_dst_3 := gopurs_runtime.NewObjectTable(len(objFromArr_src_3), true)
			for _, objFromArr_item_3 := range objFromArr_src_3 {
				objFromArr_dst_3.Set(objFromArr_item_3.V0, objFromArr_item_3.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_3)
		}())), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_4, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3)))})}}), gopurs_runtime.Value{})
		_ = __local_var_2_2
		refRd_st_6 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		__local_var_3_5 := refRd_val_6
		__local_var_3_4 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(__local_var_3_5), []int64{int64(1), int64(2), int64(3)}}), gopurs_runtime.Value{})
		_ = __local_var_3_4
		refWr_st_8 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_8.Mu.Lock()
		refWr_st_8.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_8.Mu.Unlock()
		__local_var_5_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2694870214("", GRec_Main_29701614{gopurs_runtime.Apply(Get_Main_decodeTracked(), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_10 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(-2.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(-3.0))})}
			objFromArr_dst_10 := gopurs_runtime.NewObjectTable(len(objFromArr_src_10), true)
			for _, objFromArr_item_10 := range objFromArr_src_10 {
				objFromArr_dst_10.Set(objFromArr_item_10.V0, objFromArr_item_10.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_10)
		}())), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "b", gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "negative probe"}))}}))}})}}), gopurs_runtime.Value{})
		_ = __local_var_5_9
		refRd_st_13 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_13.Mu.Lock()
		refRd_val_13 := refRd_st_13.Val
		refRd_st_13.Mu.Unlock()
		__local_var_6_12 := refRd_val_13
		__local_var_6_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(__local_var_6_12), []int64{int64(1), int64(-2)}}), gopurs_runtime.Value{})
		_ = __local_var_6_11
		refWr_st_15 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_15.Mu.Lock()
		refWr_st_15.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_15.Mu.Unlock()
		__local_var_8_16 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2694870214("", GRec_Main_29701614{gopurs_runtime.Apply(Get_Main_decodeTracked(), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_17 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(3.0))})}
			objFromArr_dst_17 := gopurs_runtime.NewObjectTable(len(objFromArr_src_17), true)
			for _, objFromArr_item_17 := range objFromArr_src_17 {
				objFromArr_dst_17.Set(objFromArr_item_17.V0, objFromArr_item_17.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_17)
		}())), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "b", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}})}}), gopurs_runtime.Value{})
		_ = __local_var_8_16
		refRd_st_20 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		__local_var_9_19 := refRd_val_20
		__local_var_9_18 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(__local_var_9_19), []int64{int64(1)}}), gopurs_runtime.Value{})
		_ = __local_var_9_18
		__local_var_10_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2028422918("", GRec_Main_29701614{gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_0()), gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_1()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_bIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), Get_Main_aIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}), "decodeJson"), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_22 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(7.0))})}
			objFromArr_dst_22 := gopurs_runtime.NewObjectTable(len(objFromArr_src_22), true)
			for _, objFromArr_item_22 := range objFromArr_src_22 {
				objFromArr_dst_22.Set(objFromArr_item_22.V0, objFromArr_item_22.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_22)
		}())), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_5, gopurs_runtime.Int(int64(7)), gopurs_runtime.Value{Type: 9, IntVal: 930809136})})}}), gopurs_runtime.Value{})
		_ = __local_var_10_21
		__local_var_11_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2028422918("", GRec_Main_29701614{gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_0()), gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_1()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_bIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), Get_Main_aIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}), "decodeJson"), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_24 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(7.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Get_Data_Argonaut_Core_jsonNull()})}
			objFromArr_dst_24 := gopurs_runtime.NewObjectTable(len(objFromArr_src_24), true)
			for _, objFromArr_item_24 := range objFromArr_src_24 {
				objFromArr_dst_24.Set(objFromArr_item_24.V0, objFromArr_item_24.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_24)
		}())), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_5, gopurs_runtime.Int(int64(7)), gopurs_runtime.Value{Type: 9, IntVal: 930809136})})}}), gopurs_runtime.Value{})
		_ = __local_var_11_23
		__local_var_12_25 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2880664902("", GRec_Main_29701614{gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_0()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_requiredIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}))), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_outerIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}), "decodeJson"), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_27 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "outer", Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
				objFromArr_src_26 := gopurs_runtime.ArrayValues(gopurs_runtime.Array(nil))
				objFromArr_dst_26 := gopurs_runtime.NewObjectTable(len(objFromArr_src_26), true)
				for _, objFromArr_item_26 := range objFromArr_src_26 {
					objFromArr_tup_26 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(objFromArr_item_26.UnsafePtr)
					_ = objFromArr_tup_26
					objFromArr_dst_26.Set(objFromArr_tup_26.V0.StrVal(), objFromArr_tup_26.V1)
				}
				return gopurs_runtime.ObjectTableVal(objFromArr_dst_26)
			}())})}
			objFromArr_dst_27 := gopurs_runtime.NewObjectTable(len(objFromArr_src_27), true)
			for _, objFromArr_item_27 := range objFromArr_src_27 {
				objFromArr_dst_27.Set(objFromArr_item_27.V0, objFromArr_item_27.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_27)
		}())), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "outer", gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "required", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}}))}})}}), gopurs_runtime.Value{})
		_ = __local_var_12_25
		refWr_st_29 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_29.Mu.Lock()
		refWr_st_29.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_29.Mu.Unlock()
		__local_var_14_30 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
			_v := Call_Main_decodeCustom(Call_Foreign_Object_singleton__2505508685("head", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))))
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}())
		__local_var_15_31 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
			_v := Call_Main_decodeCustom(Call_Foreign_Object_singleton__2505508685("head", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(2.0))))
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}())
		refRd_st_34 := gopurs_runtime.AsEffectRef(__local_var_14_30)
		refRd_st_34.Mu.Lock()
		refRd_val_34 := refRd_st_34.Val
		refRd_st_34.Mu.Unlock()
		__local_var_16_33 := refRd_val_34
		__local_var_16_32 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3439544070("", GRec_Main_29701614{__local_var_16_33, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_6, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(41)))})}}), gopurs_runtime.Value{})
		_ = __local_var_16_32
		refRd_st_37 := gopurs_runtime.AsEffectRef(__local_var_15_31)
		refRd_st_37.Mu.Lock()
		refRd_val_37 := refRd_st_37.Val
		refRd_st_37.Mu.Unlock()
		__local_var_17_36 := refRd_val_37
		__local_var_17_35 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3439544070("", GRec_Main_29701614{__local_var_17_36, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_6, gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(41)))})}}), gopurs_runtime.Value{})
		_ = __local_var_17_35
		__local_var_18_38 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1291839807("", struct {
			P_actual   GRec_Main_161955699
			P_expected GRec_Main_161955699
		}{func() struct {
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
		}(), GRec_Main_161955699{int64(41)}}), gopurs_runtime.Value{})
		_ = __local_var_18_38
		__callback_fn_40 := Get_Record_Unsafe_unsafeHas()
		__callback_arg_41 := "head"
		__callback_arg_42 := func() struct {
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
		__local_var_19_39 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", struct {
			P_actual   bool
			P_expected bool
		}{(func(__native_callback func(string, GRec_Main_161955699) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_41, __callback_arg_42)
			}
			return gopurs_runtime.Apply2(__callback_fn_40, gopurs_runtime.Str(__callback_arg_41), func() gopurs_runtime.Value {
				orig := __callback_arg_42
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_tail))
			}())
		}(gopurs_runtime.FunctionData[func(string, GRec_Main_161955699) gopurs_runtime.Value](__callback_fn_40)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = __local_var_19_39
		refRd_st_45 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_45.Mu.Lock()
		refRd_val_45 := refRd_st_45.Val
		refRd_st_45.Mu.Unlock()
		__local_var_20_44 := refRd_val_45
		__local_var_20_43 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(__local_var_20_44), []int64{int64(100), int64(100)}}), gopurs_runtime.Value{})
		_ = __local_var_20_43
		refWr_st_47 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_47.Mu.Lock()
		refWr_st_47.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_47.Mu.Unlock()
		__local_var_22_48 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3439544070("", GRec_Main_29701614{func() gopurs_runtime.Value {
			_v := Call_Main_decodeCustom(Get_Foreign_Object_empty())
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "head", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}})}}), gopurs_runtime.Value{})
		_ = __local_var_22_48
		refRd_st_51 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_51.Mu.Lock()
		refRd_val_51 := refRd_st_51.Val
		refRd_st_51.Mu.Unlock()
		__local_var_23_50 := refRd_val_51
		__local_var_23_49 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(__local_var_23_50), []int64{}}), gopurs_runtime.Value{})
		_ = __local_var_23_49
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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

func Call_Main_eqEither(dictEq1_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_1 gopurs_runtime.Value, y_2 gopurs_runtime.Value) gopurs_runtime.Value {
		var __t17 gopurs_runtime.Value
		{
			if x_1.Type == 9 && x_1.IntVal == 3711209382 {
				var __t_and_16 bool = false
				if y_2.Type == 9 && y_2.IntVal == 3711209382 {
					var __t15 bool
					{
						var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0
						_ = __t_tag_3
						if __t_tag_3.Type == 9 && __t_tag_3.IntVal == 2887704423 {
							var __t_tag_4 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
							_ = __t_tag_4
							__t15 = (__t_tag_4.Type == 9 && __t_tag_4.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V0))
							goto end_branch_15
						}
					}
					{
						var __t_tag_5 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0
						_ = __t_tag_5
						if __t_tag_5.Type == 9 && __t_tag_5.IntVal == 2101242581 {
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
						}
					}
					{
						var __t_tag_9 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0
						_ = __t_tag_9
						if __t_tag_9.Type == 9 && __t_tag_9.IntVal == 1044667600 {
							var __t_tag_10 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
							_ = __t_tag_10
							__t15 = (__t_tag_10.Type == 9 && __t_tag_10.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V1).IntVal) != (0)))
							goto end_branch_15
						}
					}
					{
						var __t_tag_11 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0
						_ = __t_tag_11
						if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 1896025177 {
							var __t_tag_12 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
							_ = __t_tag_12
							__t15 = (__t_tag_12.Type == 9 && __t_tag_12.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V1).IntVal) != (0)))
							goto end_branch_15
						}
					}
					{
						var __t_tag_13 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0
						_ = __t_tag_13
						if __t_tag_13.Type == 9 && __t_tag_13.IntVal == 2718035288 {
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
				__t17 = gopurs_runtime.Bool(__t_and_16)
				goto end_branch_17
			}
		}
		{
			__t17 = gopurs_runtime.Bool((x_1.Type == 9 && x_1.IntVal == 2465973597) && ((y_2.Type == 9 && y_2.IntVal == 2465973597) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq1_0, "eq"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0).IntVal) != (0))))
		}
	end_branch_17:
		return __t17
	})}))}
}

func Call_Main_showEither(dictShow1_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
		var __t0 gopurs_runtime.Value
		{
			if v_1.Type == 9 && v_1.IntVal == 3711209382 {
				__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
				goto end_branch_0
			}
		}
		{
			if v_1.Type == 9 && v_1.IntVal == 2465973597 {
				__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictShow1_0, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
				goto end_branch_0
			}
		}
		{
			__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_0:
		return __t0
	})}))}
}

func Call_Main_Probe(x_0 int64) int64 {
	return x_0
}

func Call_Main_object(x_0 []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) gopurs_runtime.Value {
	return Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
		objFromArr_src_0 := x_0
		objFromArr_dst_0 := gopurs_runtime.NewObjectTable(len(objFromArr_src_0), true)
		for _, objFromArr_item_0 := range objFromArr_src_0 {
			objFromArr_dst_0.Set(objFromArr_item_0.V0, objFromArr_item_0.V1)
		}
		return gopurs_runtime.ObjectTableVal(objFromArr_dst_0)
	}())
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
	var __t0 struct {
		V0 gopurs_runtime.Value
		V1 struct {
			P_tail int64
		}
		V2 bool
	}
	{
		if (Call_Main_observe(int64(100))) == (int64(100)) {
			__t0 = struct {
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
			goto end_branch_0
		}
	}
	{
		__t0 = struct {
			V0 gopurs_runtime.Value
			V1 GRec_Main_161955699
			V2 bool
		}{gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}, struct {
			P_tail int64
		}{}, false}
	}
end_branch_0:
	return __t0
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

func Rebox_Main_1053099733_3790796878(in *Constructor_Data_Eq_Eq[int64]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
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

func Rebox_Main_2051655826_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_161955699]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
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
		if recordProjection_keys != nil && recordProjection_keys.K0 == "head" && recordProjection_keys.K1 == "tail" {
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
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_6, gopurs_runtime.Int(orig.P_head), gopurs_runtime.Int(orig.P_tail))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("show")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys1("eqRecord")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys1("tail")

var GopursRecordKeys_4d61696e_4 = gopurs_runtime.InternRecordKeys3("a", "b", "c")

var GopursRecordKeys_4d61696e_5 = gopurs_runtime.InternRecordKeys2("a", "b")

var GopursRecordKeys_4d61696e_6 = gopurs_runtime.InternRecordKeys2("head", "tail")
