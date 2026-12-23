package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main__dollar_dict_2 gopurs_runtime.Value
var once_Main__dollar_dict_2 sync.Once

func Get_Main__dollar_dict_2() gopurs_runtime.Value {
	once_Main__dollar_dict_2.Do(func() {
		cache_Main__dollar_dict_2 = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})
	})
	return cache_Main__dollar_dict_2
}

func Get_Main_shapeZero() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeZero(row_0_box))
	})
}

func Get_Main_shapeOne() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeOne(row_0_box))
	})
}

func Get_Main_shapeTwo() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeTwo(row_0_box))
	})
}

func Get_Main_shapeThree() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeThree(row_0_box))
	})
}

func Get_Main_shapeFour() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeFour(row_0_box))
	})
}

func Get_Main_shapeFive() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeFive(row_0_box))
	})
}

func Get_Main_shapeSix() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeSix(row_0_box))
	})
}

func Get_Main_makeFour() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeFour(count_0_box.IntVal)
	})
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, actual_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(label_0_box.StrVal(), expected_1_box.StrVal(), actual_2_box.StrVal())
	})
}

func Get_Main_produceFour() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(trace_0_box gopurs_runtime.Value, count_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_produceFour(trace_0_box, count_1_box.IntVal)
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		seedRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(5)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(seedRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		seed_2_1 := refRd_val_2
		payload_3_3 := gopurs_runtime.Apply(Get_Main_opaqueValue(), gopurs_runtime.Value{})
		oneRef_4_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict1("count", seed_2_1))
		twoRef_5_5 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict2("count", "label", seed_2_1, gopurs_runtime.StrWithCodeUnits("alpha", 5)))
		threeRef_6_6 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict3("count", "flag", "number", seed_2_1, gopurs_runtime.Bool(true), gopurs_runtime.Float(-1.25)))
		fourRef_7_7 := gopurs_runtime.NewEffectRef(Call_Main_makeFour(seed_2_1.IntVal))
		fiveRef_8_8 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict5("child", "count", "flag", "label", "payload", gopurs_runtime.RecordDict2("count", "label", gopurs_runtime.Int(int64(2)), gopurs_runtime.StrWithCodeUnits("nested", 6)), seed_2_1, gopurs_runtime.Bool(true), gopurs_runtime.StrWithCodeUnits("five", 4), payload_3_3))
		sixRef_9_9 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDictInterned([]string{"child", "count", "flag", "label", "number", "values"}, []gopurs_runtime.Value{gopurs_runtime.RecordDict2("count", "label", gopurs_runtime.Int(int64(2)), gopurs_runtime.StrWithCodeUnits("nested", 6)), seed_2_1, gopurs_runtime.Bool(true), gopurs_runtime.StrWithCodeUnits("six", 3), gopurs_runtime.Float(-1.25), gopurs_runtime.IntArray([]int64{int64(-3), int64(0), int64(7)})}))
		refRd_st_11 := gopurs_runtime.AsEffectRef(oneRef_4_4)
		refRd_st_11.Mu.Lock()
		refRd_val_11 := refRd_st_11.Val
		refRd_st_11.Mu.Unlock()
		one_10_10 := refRd_val_11
		refRd_st_13 := gopurs_runtime.AsEffectRef(twoRef_5_5)
		refRd_st_13.Mu.Lock()
		refRd_val_13 := refRd_st_13.Val
		refRd_st_13.Mu.Unlock()
		two_11_12 := refRd_val_13
		refRd_st_15 := gopurs_runtime.AsEffectRef(threeRef_6_6)
		refRd_st_15.Mu.Lock()
		refRd_val_15 := refRd_st_15.Val
		refRd_st_15.Mu.Unlock()
		three_12_14 := refRd_val_15
		refRd_st_17 := gopurs_runtime.AsEffectRef(fourRef_7_7)
		refRd_st_17.Mu.Lock()
		refRd_val_17 := refRd_st_17.Val
		refRd_st_17.Mu.Unlock()
		four_13_16 := refRd_val_17
		refRd_st_19 := gopurs_runtime.AsEffectRef(fiveRef_8_8)
		refRd_st_19.Mu.Lock()
		refRd_val_19 := refRd_st_19.Val
		refRd_st_19.Mu.Unlock()
		five_14_18 := refRd_val_19
		refRd_st_21 := gopurs_runtime.AsEffectRef(sixRef_9_9)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		six_15_20 := refRd_val_21
		_unused63_16_22 := gopurs_runtime.Apply(Call_Main_check("shape 0", "compact0:", Call_Main_shapeZero(gopurs_runtime.RecordDict0())), gopurs_runtime.Value{})
		_ = _unused63_16_22
		_unused67_17_23 := gopurs_runtime.Apply(Call_Main_check("shape 1", "compact1:count", Call_Main_shapeOne(one_10_10)), gopurs_runtime.Value{})
		_ = _unused67_17_23
		_unused71_18_24 := gopurs_runtime.Apply(Call_Main_check("shape 2", "compact2:count|label", Call_Main_shapeTwo(two_11_12)), gopurs_runtime.Value{})
		_ = _unused71_18_24
		_unused75_19_25 := gopurs_runtime.Apply(Call_Main_check("shape 3", "compact3:count|flag|number", Call_Main_shapeThree(three_12_14)), gopurs_runtime.Value{})
		_ = _unused75_19_25
		_unused79_20_26 := gopurs_runtime.Apply(Call_Main_check("shape 4", "compact4:child|count|label|values", Call_Main_shapeFour(four_13_16)), gopurs_runtime.Value{})
		_ = _unused79_20_26
		_unused83_21_27 := gopurs_runtime.Apply(Call_Main_check("shape 5", "compact5:child|count|flag|label|payload", Call_Main_shapeFive(five_14_18)), gopurs_runtime.Value{})
		_ = _unused83_21_27
		_unused87_22_28 := gopurs_runtime.Apply(Call_Main_check("shape 6", "generic6:child|count|flag|label|number|values", Call_Main_shapeSix(six_15_20)), gopurs_runtime.Value{})
		_ = _unused87_22_28
		_unused92_23_29 := gopurs_runtime.Apply(Call_Main_check("map 0", "{}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordDict0()).StrVal()), gopurs_runtime.Value{})
		_ = _unused92_23_29
		_unused97_24_30 := gopurs_runtime.Apply(Call_Main_check("map 1", "{count=i:5}", gopurs_runtime.Apply(Get_Main_nativeMap(), one_10_10).StrVal()), gopurs_runtime.Value{})
		_ = _unused97_24_30
		_unused102_25_31 := gopurs_runtime.Apply(Call_Main_check("map 2", "{count=i:5,label=s:alpha}", gopurs_runtime.Apply(Get_Main_nativeMap(), two_11_12).StrVal()), gopurs_runtime.Value{})
		_ = _unused102_25_31
		_unused107_26_32 := gopurs_runtime.Apply(Call_Main_check("map 3", "{count=i:5,flag=b:true,number=n:-1.25}", gopurs_runtime.Apply(Get_Main_nativeMap(), three_12_14).StrVal()), gopurs_runtime.Value{})
		_ = _unused107_26_32
		_unused112_27_33 := gopurs_runtime.Apply(Call_Main_check("map 4", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), four_13_16).StrVal()), gopurs_runtime.Value{})
		_ = _unused112_27_33
		_unused117_28_34 := gopurs_runtime.Apply(Call_Main_check("map 5", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:five,payload=s:opaque}", gopurs_runtime.Apply(Get_Main_nativeMap(), five_14_18).StrVal()), gopurs_runtime.Value{})
		_ = _unused117_28_34
		_unused122_29_35 := gopurs_runtime.Apply(Call_Main_check("map 6", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:six,number=n:-1.25,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), six_15_20).StrVal()), gopurs_runtime.Value{})
		_ = _unused122_29_35
		_unused129_30_36 := gopurs_runtime.Apply(Call_Main_check("update 1", "{count=i:-7}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate1(one_10_10, "count", gopurs_runtime.Int(int64(-7)))).StrVal()), gopurs_runtime.Value{})
		_ = _unused129_30_36
		_unused136_31_37 := gopurs_runtime.Apply(Call_Main_check("update 2", "{count=i:5,label=s:}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate1(two_11_12, "label", gopurs_runtime.StrWithCodeUnits("", 0))).StrVal()), gopurs_runtime.Value{})
		_ = _unused136_31_37
		_unused144_32_38 := gopurs_runtime.Apply(Call_Main_check("update 3", "{count=i:5,flag=b:false,number=n:2.5}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate2(three_12_14, "flag", gopurs_runtime.Bool(false), "number", gopurs_runtime.Float(2.5))).StrVal()), gopurs_runtime.Value{})
		_ = _unused144_32_38
		_unused152_33_39 := gopurs_runtime.Apply(Call_Main_check("update 4", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[]}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate1(four_13_16, "values", gopurs_runtime.Array(nil))).StrVal()), gopurs_runtime.Value{})
		_ = _unused152_33_39
		_unused159_34_40 := gopurs_runtime.Apply(Call_Main_check("update 5", "{child={count=i:2,label=s:nested},count=i:5,flag=b:false,label=s:five,payload=s:opaque}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate1(five_14_18, "flag", gopurs_runtime.Bool(false))).StrVal()), gopurs_runtime.Value{})
		_ = _unused159_34_40
		_unused167_35_41 := gopurs_runtime.Apply(Call_Main_check("update 6", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:,number=n:2.5,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate2(six_15_20, "label", gopurs_runtime.StrWithCodeUnits("", 0), "number", gopurs_runtime.Float(2.5))).StrVal()), gopurs_runtime.Value{})
		_ = _unused167_35_41
		refRd_st_43 := gopurs_runtime.AsEffectRef(oneRef_4_4)
		refRd_st_43.Mu.Lock()
		refRd_val_43 := refRd_st_43.Val
		refRd_st_43.Mu.Unlock()
		savedOne_36_42 := refRd_val_43
		refRd_st_45 := gopurs_runtime.AsEffectRef(twoRef_5_5)
		refRd_st_45.Mu.Lock()
		refRd_val_45 := refRd_st_45.Val
		refRd_st_45.Mu.Unlock()
		savedTwo_37_44 := refRd_val_45
		refRd_st_47 := gopurs_runtime.AsEffectRef(threeRef_6_6)
		refRd_st_47.Mu.Lock()
		refRd_val_47 := refRd_st_47.Val
		refRd_st_47.Mu.Unlock()
		savedThree_38_46 := refRd_val_47
		refRd_st_49 := gopurs_runtime.AsEffectRef(fourRef_7_7)
		refRd_st_49.Mu.Lock()
		refRd_val_49 := refRd_st_49.Val
		refRd_st_49.Mu.Unlock()
		savedFour_39_48 := refRd_val_49
		refRd_st_51 := gopurs_runtime.AsEffectRef(fiveRef_8_8)
		refRd_st_51.Mu.Lock()
		refRd_val_51 := refRd_st_51.Val
		refRd_st_51.Mu.Unlock()
		savedFive_40_50 := refRd_val_51
		refRd_st_53 := gopurs_runtime.AsEffectRef(sixRef_9_9)
		refRd_st_53.Mu.Lock()
		refRd_val_53 := refRd_st_53.Val
		refRd_st_53.Mu.Unlock()
		savedSix_41_52 := refRd_val_53
		_unused196_42_54 := gopurs_runtime.Apply(Call_Main_check("retained 1", "{count=i:5}", gopurs_runtime.Apply(Get_Main_nativeMap(), savedOne_36_42).StrVal()), gopurs_runtime.Value{})
		_ = _unused196_42_54
		_unused201_43_55 := gopurs_runtime.Apply(Call_Main_check("retained 2", "{count=i:5,label=s:alpha}", gopurs_runtime.Apply(Get_Main_nativeMap(), savedTwo_37_44).StrVal()), gopurs_runtime.Value{})
		_ = _unused201_43_55
		_unused206_44_56 := gopurs_runtime.Apply(Call_Main_check("retained 3", "{count=i:5,flag=b:true,number=n:-1.25}", gopurs_runtime.Apply(Get_Main_nativeMap(), savedThree_38_46).StrVal()), gopurs_runtime.Value{})
		_ = _unused206_44_56
		_unused211_45_57 := gopurs_runtime.Apply(Call_Main_check("retained 4", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), savedFour_39_48).StrVal()), gopurs_runtime.Value{})
		_ = _unused211_45_57
		_unused216_46_58 := gopurs_runtime.Apply(Call_Main_check("retained 5", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:five,payload=s:opaque}", gopurs_runtime.Apply(Get_Main_nativeMap(), savedFive_40_50).StrVal()), gopurs_runtime.Value{})
		_ = _unused216_46_58
		_unused221_47_59 := gopurs_runtime.Apply(Call_Main_check("retained 6", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:six,number=n:-1.25,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), savedSix_41_52).StrVal()), gopurs_runtime.Value{})
		_ = _unused221_47_59
		var __t61 string
		{
			if (gopurs_runtime.RecordGet(three_12_14, "flag").IntVal) != (0) {
				__t61 = "true"
				goto end_branch_61
			}
		}
		{
			__t61 = "false"
		}
	end_branch_61:
		_unused249_48_60 := gopurs_runtime.Apply(Call_Main_check("native field access", "5:true:-1.25:nested:[-3,0,7]", gopurs_runtime.ConcatString3(gopurs_runtime.ConcatString4(gopurs_runtime.ConcatString4(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(three_12_14, "count").IntVal), ":", __t61, ":"), Data_Show_ShowNumberImpl(gopurs_runtime.RecordGet(three_12_14, "number").FloatVal()), ":", gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(four_13_16, "child"), "label").StrVal()), ":", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), gopurs_runtime.RecordGet(four_13_16, "values")).StrVal())), gopurs_runtime.Value{})
		_ = _unused249_48_60
		_unused260_49_62 := gopurs_runtime.Apply(Call_Main_check("nested update", "{child={count=i:2,label=s:changed},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate1(four_13_16, "child", gopurs_runtime.RecordUpdate1(gopurs_runtime.RecordGet(four_13_16, "child"), "label", gopurs_runtime.StrWithCodeUnits("changed", 7)))).StrVal()), gopurs_runtime.Value{})
		_ = _unused260_49_62
		_unused265_50_63 := gopurs_runtime.Apply(Call_Main_check("nested original", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), four_13_16).StrVal()), gopurs_runtime.Value{})
		_ = _unused265_50_63
		trace_51_64 := gopurs_runtime.NewEffectRef(gopurs_runtime.StringArray([]string{}))
		refMod_ref_66 := trace_51_64
		refMod_st_66 := gopurs_runtime.AsEffectRef(refMod_ref_66)
		refMod_st_66.Mu.Lock()
		refMod_cur_66 := refMod_st_66.Val
		concatArr_arg_67 := refMod_cur_66
		concatArr_arg_68 := []string{"before"}
		refMod_st_66.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_69 := gopurs_runtime.BorrowStringArray(concatArr_arg_67)
			concatNat_r_69 := concatArr_arg_68
			if len(concatNat_l_69) == 0 {
				return concatNat_r_69
			}
			if len(concatNat_r_69) == 0 {
				return concatNat_l_69
			}
			concatNat_out_69 := make([]string, len(concatNat_l_69)+len(concatNat_r_69))
			copy(concatNat_out_69, concatNat_l_69)
			copy(concatNat_out_69[len(concatNat_l_69):], concatNat_r_69)
			return concatNat_out_69
		}())
		refMod_val_66 := gopurs_runtime.Value{}
		_ = refMod_val_66
		refMod_st_66.Mu.Unlock()
		produced_53_70 := gopurs_runtime.Apply(Call_Main_produceFour(trace_51_64, seed_2_1.IntVal), gopurs_runtime.Value{})
		_ = produced_53_70
		refMod_ref_72 := trace_51_64
		refMod_st_72 := gopurs_runtime.AsEffectRef(refMod_ref_72)
		refMod_st_72.Mu.Lock()
		refMod_cur_72 := refMod_st_72.Val
		concatArr_arg_73 := refMod_cur_72
		concatArr_arg_74 := []string{gopurs_runtime.ConcatString("consume:", Call_Main_shapeFour(produced_53_70))}
		refMod_st_72.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_75 := gopurs_runtime.BorrowStringArray(concatArr_arg_73)
			concatNat_r_75 := concatArr_arg_74
			if len(concatNat_l_75) == 0 {
				return concatNat_r_75
			}
			if len(concatNat_r_75) == 0 {
				return concatNat_l_75
			}
			concatNat_out_75 := make([]string, len(concatNat_l_75)+len(concatNat_r_75))
			copy(concatNat_out_75, concatNat_l_75)
			copy(concatNat_out_75[len(concatNat_l_75):], concatNat_r_75)
			return concatNat_out_75
		}())
		refMod_val_72 := gopurs_runtime.Value{}
		_ = refMod_val_72
		refMod_st_72.Mu.Unlock()
		refMod_ref_77 := trace_51_64
		refMod_st_77 := gopurs_runtime.AsEffectRef(refMod_ref_77)
		refMod_st_77.Mu.Lock()
		refMod_cur_77 := refMod_st_77.Val
		concatArr_arg_78 := refMod_cur_77
		concatArr_arg_79 := []string{"after"}
		refMod_st_77.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_80 := gopurs_runtime.BorrowStringArray(concatArr_arg_78)
			concatNat_r_80 := concatArr_arg_79
			if len(concatNat_l_80) == 0 {
				return concatNat_r_80
			}
			if len(concatNat_r_80) == 0 {
				return concatNat_l_80
			}
			concatNat_out_80 := make([]string, len(concatNat_l_80)+len(concatNat_r_80))
			copy(concatNat_out_80, concatNat_l_80)
			copy(concatNat_out_80[len(concatNat_l_80):], concatNat_r_80)
			return concatNat_out_80
		}())
		refMod_val_77 := gopurs_runtime.Value{}
		_ = refMod_val_77
		refMod_st_77.Mu.Unlock()
		refRd_st_82 := gopurs_runtime.AsEffectRef(trace_51_64)
		refRd_st_82.Mu.Lock()
		refRd_val_82 := refRd_st_82.Val
		refRd_st_82.Mu.Unlock()
		actualTrace_56_81 := refRd_val_82
		_unused305_57_83 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_2())), gopurs_runtime.RecordDict2("actual", "expected", actualTrace_56_81, gopurs_runtime.StringArray([]string{"before", "produce", "consume:compact4:child|count|label|values", "after"})), gopurs_runtime.Value{})
		_ = _unused305_57_83
		__ffi_effect_arg_85 := gopurs_runtime.ConcatString("effect order: ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), "show"), actualTrace_56_81).StrVal())
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_85)
		__ffi_effect_arg_87 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_87)
	})
}

func Call_Main_shapeZero(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_shapeOne(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_shapeTwo(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_shapeThree(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_shapeFour(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_shapeFive(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_shapeSix(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_makeFour(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.RecordDict4("child", "count", "label", "values", gopurs_runtime.RecordDict2("count", "label", gopurs_runtime.Int(int64(2)), gopurs_runtime.StrWithCodeUnits("nested", 6)), gopurs_runtime.Int(count_0), gopurs_runtime.StrWithCodeUnits("four", 4), gopurs_runtime.IntArray([]int64{int64(-3), int64(0), int64(7)}))
}

func Call_Main_check(label_0 string, expected_1 string, actual_2 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(actual_2), gopurs_runtime.Str(expected_1)))
		_unused4_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		_ = _unused4_4_1
		__ffi_effect_arg_3 := gopurs_runtime.ConcatString3(label_0, ": ", actual_2)
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

//go:noinline
func Call_Main_produceFour(trace_0 gopurs_runtime.Value, count_1 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := trace_0
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		concatArr_arg_2 := refMod_cur_1
		concatArr_arg_3 := []string{"produce"}
		refMod_st_1.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_4 := gopurs_runtime.BorrowStringArray(concatArr_arg_2)
			concatNat_r_4 := concatArr_arg_3
			if len(concatNat_l_4) == 0 {
				return concatNat_r_4
			}
			if len(concatNat_r_4) == 0 {
				return concatNat_l_4
			}
			concatNat_out_4 := make([]string, len(concatNat_l_4)+len(concatNat_r_4))
			copy(concatNat_out_4, concatNat_l_4)
			copy(concatNat_out_4[len(concatNat_l_4):], concatNat_r_4)
			return concatNat_out_4
		}())
		refMod_val_1 := gopurs_runtime.Value{}
		_ = refMod_val_1
		refMod_st_1.Mu.Unlock()
		return Call_Main_makeFour(count_1)
	})
}

func Get_Main_nativeMap() gopurs_runtime.Value {
	return _Gopurs_Main_NativeMap
}

func Get_Main_nativeShape() gopurs_runtime.Value {
	return _Gopurs_Main_NativeShape
}

func Get_Main_opaqueValue() gopurs_runtime.Value {
	return _Gopurs_Main_OpaqueValue
}
