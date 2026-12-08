package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})
	})
	return cache_Main_showArray
}

func Get_Main_shapeZero() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeZero(row_0_box))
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

func Get_Main_shapeSix() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeSix(row_0_box))
	})
}

func Get_Main_shapeOne() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeOne(row_0_box))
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

func Get_Main_makeFour() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeFour(count_0_box.IntVal)
	})
}

func Get_Main_produceFour() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(trace_0_box gopurs_runtime.Value, count_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_produceFour(trace_0_box, count_1_box.IntVal)
	})
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, actual_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(label_0_box.StrVal(), expected_1_box.StrVal(), actual_2_box.StrVal())
	})
}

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
		_dollar___unused_16_22 := gopurs_runtime.Apply(Call_Main_check("shape 0", "compact0:", Call_Main_shapeZero(gopurs_runtime.RecordDict0())), gopurs_runtime.Value{})
		_ = _dollar___unused_16_22
		_dollar___unused_17_23 := gopurs_runtime.Apply(Call_Main_check("shape 1", "compact1:count", Call_Main_shapeOne(one_10_10)), gopurs_runtime.Value{})
		_ = _dollar___unused_17_23
		_dollar___unused_18_24 := gopurs_runtime.Apply(Call_Main_check("shape 2", "compact2:count|label", Call_Main_shapeTwo(two_11_12)), gopurs_runtime.Value{})
		_ = _dollar___unused_18_24
		_dollar___unused_19_25 := gopurs_runtime.Apply(Call_Main_check("shape 3", "compact3:count|flag|number", Call_Main_shapeThree(three_12_14)), gopurs_runtime.Value{})
		_ = _dollar___unused_19_25
		_dollar___unused_20_26 := gopurs_runtime.Apply(Call_Main_check("shape 4", "compact4:child|count|label|values", Call_Main_shapeFour(four_13_16)), gopurs_runtime.Value{})
		_ = _dollar___unused_20_26
		_dollar___unused_21_27 := gopurs_runtime.Apply(Call_Main_check("shape 5", "compact5:child|count|flag|label|payload", Call_Main_shapeFive(five_14_18)), gopurs_runtime.Value{})
		_ = _dollar___unused_21_27
		_dollar___unused_22_28 := gopurs_runtime.Apply(Call_Main_check("shape 6", "generic6:child|count|flag|label|number|values", Call_Main_shapeSix(six_15_20)), gopurs_runtime.Value{})
		_ = _dollar___unused_22_28
		_dollar___unused_23_29 := gopurs_runtime.Apply(Call_Main_check("map 0", "{}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordDict0()).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_23_29
		_dollar___unused_24_30 := gopurs_runtime.Apply(Call_Main_check("map 1", "{count=i:5}", gopurs_runtime.Apply(Get_Main_nativeMap(), one_10_10).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_24_30
		_dollar___unused_25_31 := gopurs_runtime.Apply(Call_Main_check("map 2", "{count=i:5,label=s:alpha}", gopurs_runtime.Apply(Get_Main_nativeMap(), two_11_12).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_25_31
		_dollar___unused_26_32 := gopurs_runtime.Apply(Call_Main_check("map 3", "{count=i:5,flag=b:true,number=n:-1.25}", gopurs_runtime.Apply(Get_Main_nativeMap(), three_12_14).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_26_32
		_dollar___unused_27_33 := gopurs_runtime.Apply(Call_Main_check("map 4", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), four_13_16).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_27_33
		_dollar___unused_28_34 := gopurs_runtime.Apply(Call_Main_check("map 5", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:five,payload=s:opaque}", gopurs_runtime.Apply(Get_Main_nativeMap(), five_14_18).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_28_34
		_dollar___unused_29_35 := gopurs_runtime.Apply(Call_Main_check("map 6", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:six,number=n:-1.25,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), six_15_20).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_29_35
		_dollar___unused_30_36 := gopurs_runtime.Apply(Call_Main_check("update 1", "{count=i:-7}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate1(one_10_10, "count", gopurs_runtime.Int(int64(-7)))).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_30_36
		_dollar___unused_31_37 := gopurs_runtime.Apply(Call_Main_check("update 2", "{count=i:5,label=s:}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate1(two_11_12, "label", gopurs_runtime.StrWithCodeUnits("", 0))).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_31_37
		_dollar___unused_32_38 := gopurs_runtime.Apply(Call_Main_check("update 3", "{count=i:5,flag=b:false,number=n:2.5}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate2(three_12_14, "flag", gopurs_runtime.Bool(false), "number", gopurs_runtime.Float(2.5))).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_32_38
		_dollar___unused_33_39 := gopurs_runtime.Apply(Call_Main_check("update 4", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[]}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate1(four_13_16, "values", gopurs_runtime.Array(nil))).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_33_39
		_dollar___unused_34_40 := gopurs_runtime.Apply(Call_Main_check("update 5", "{child={count=i:2,label=s:nested},count=i:5,flag=b:false,label=s:five,payload=s:opaque}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate1(five_14_18, "flag", gopurs_runtime.Bool(false))).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_34_40
		_dollar___unused_35_41 := gopurs_runtime.Apply(Call_Main_check("update 6", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:,number=n:2.5,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate2(six_15_20, "label", gopurs_runtime.StrWithCodeUnits("", 0), "number", gopurs_runtime.Float(2.5))).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_35_41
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
		_dollar___unused_42_54 := gopurs_runtime.Apply(Call_Main_check("retained 1", "{count=i:5}", gopurs_runtime.Apply(Get_Main_nativeMap(), savedOne_36_42).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_42_54
		_dollar___unused_43_55 := gopurs_runtime.Apply(Call_Main_check("retained 2", "{count=i:5,label=s:alpha}", gopurs_runtime.Apply(Get_Main_nativeMap(), savedTwo_37_44).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_43_55
		_dollar___unused_44_56 := gopurs_runtime.Apply(Call_Main_check("retained 3", "{count=i:5,flag=b:true,number=n:-1.25}", gopurs_runtime.Apply(Get_Main_nativeMap(), savedThree_38_46).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_44_56
		_dollar___unused_45_57 := gopurs_runtime.Apply(Call_Main_check("retained 4", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), savedFour_39_48).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_45_57
		_dollar___unused_46_58 := gopurs_runtime.Apply(Call_Main_check("retained 5", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:five,payload=s:opaque}", gopurs_runtime.Apply(Get_Main_nativeMap(), savedFive_40_50).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_46_58
		_dollar___unused_47_59 := gopurs_runtime.Apply(Call_Main_check("retained 6", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:six,number=n:-1.25,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), savedSix_41_52).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_47_59
		var __t61 string
		{
			if (gopurs_runtime.RecordGet(three_12_14, "flag").IntVal) != (0) {
				__t61 = gopurs_runtime.ConcatString3(gopurs_runtime.ConcatString4("true:", Data_Show_ShowNumberImpl(gopurs_runtime.RecordGet(three_12_14, "number").FloatVal()), ":", gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(four_13_16, "child"), "label").StrVal()), ":", gopurs_runtime.Apply(Call_Data_Show_show(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.RecordGet(four_13_16, "values")).StrVal())
				goto end_branch_61
			}
		}
		{
			__t61 = gopurs_runtime.ConcatString3(gopurs_runtime.ConcatString4("false:", Data_Show_ShowNumberImpl(gopurs_runtime.RecordGet(three_12_14, "number").FloatVal()), ":", gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(four_13_16, "child"), "label").StrVal()), ":", gopurs_runtime.Apply(Call_Data_Show_show(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.RecordGet(four_13_16, "values")).StrVal())
		}
	end_branch_61:
		_dollar___unused_48_60 := gopurs_runtime.Apply(Call_Main_check("native field access", "5:true:-1.25:nested:[-3,0,7]", gopurs_runtime.ConcatString3(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(three_12_14, "count").IntVal), ":", __t61)), gopurs_runtime.Value{})
		_ = _dollar___unused_48_60
		_dollar___unused_49_62 := gopurs_runtime.Apply(Call_Main_check("nested update", "{child={count=i:2,label=s:changed},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate1(four_13_16, "child", gopurs_runtime.RecordUpdate1(gopurs_runtime.RecordGet(four_13_16, "child"), "label", gopurs_runtime.StrWithCodeUnits("changed", 7)))).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_49_62
		_dollar___unused_50_63 := gopurs_runtime.Apply(Call_Main_check("nested original", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), four_13_16).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_50_63
		trace_51_64 := gopurs_runtime.NewEffectRef(gopurs_runtime.StringArray([]string{}))
		refMod_ref_66 := trace_51_64
		refMod_st_66 := gopurs_runtime.AsEffectRef(refMod_ref_66)
		refMod_st_66.Mu.Lock()
		refMod_cur_66 := refMod_st_66.Val
		refMod_st_66.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_66, gopurs_runtime.StringArray([]string{"before"}))
		refMod_val_66 := gopurs_runtime.Value{}
		_ = refMod_val_66
		refMod_st_66.Mu.Unlock()
		produced_53_67 := gopurs_runtime.Apply(Call_Main_produceFour(trace_51_64, seed_2_1.IntVal), gopurs_runtime.Value{})
		_ = produced_53_67
		refMod_ref_69 := trace_51_64
		refMod_st_69 := gopurs_runtime.AsEffectRef(refMod_ref_69)
		refMod_st_69.Mu.Lock()
		refMod_cur_69 := refMod_st_69.Val
		refMod_st_69.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_69, gopurs_runtime.StringArray([]string{gopurs_runtime.ConcatString("consume:", Call_Main_shapeFour(produced_53_67))}))
		refMod_val_69 := gopurs_runtime.Value{}
		_ = refMod_val_69
		refMod_st_69.Mu.Unlock()
		refMod_ref_71 := trace_51_64
		refMod_st_71 := gopurs_runtime.AsEffectRef(refMod_ref_71)
		refMod_st_71.Mu.Lock()
		refMod_cur_71 := refMod_st_71.Val
		refMod_st_71.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_71, gopurs_runtime.StringArray([]string{"after"}))
		refMod_val_71 := gopurs_runtime.Value{}
		_ = refMod_val_71
		refMod_st_71.Mu.Unlock()
		refRd_st_73 := gopurs_runtime.AsEffectRef(trace_51_64)
		refRd_st_73.Mu.Lock()
		refRd_val_73 := refRd_st_73.Val
		refRd_st_73.Mu.Unlock()
		actualTrace_56_72 := refRd_val_73
		_dollar___unused_57_74 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), gopurs_runtime.RecordDict2("actual", "expected", actualTrace_56_72, gopurs_runtime.StringArray([]string{"before", "produce", "consume:compact4:child|count|label|values", "after"})), gopurs_runtime.Value{})
		_ = _dollar___unused_57_74
		_dollar___unused_58_75 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString("effect order: ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), "show"), actualTrace_56_72).StrVal())), gopurs_runtime.Value{})
		_ = _dollar___unused_58_75
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_shapeZero(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_shapeTwo(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_shapeThree(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_shapeSix(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_shapeOne(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_shapeFour(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_shapeFive(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_makeFour(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.RecordDict4("child", "count", "label", "values", gopurs_runtime.RecordDict2("count", "label", gopurs_runtime.Int(int64(2)), gopurs_runtime.StrWithCodeUnits("nested", 6)), gopurs_runtime.Int(count_0), gopurs_runtime.StrWithCodeUnits("four", 4), gopurs_runtime.IntArray([]int64{int64(-3), int64(0), int64(7)}))
}

func Call_Main_produceFour(trace_0 gopurs_runtime.Value, count_1 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := trace_0
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		refMod_st_1.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_1, gopurs_runtime.StringArray([]string{"produce"}))
		refMod_val_1 := gopurs_runtime.Value{}
		_ = refMod_val_1
		refMod_st_1.Mu.Unlock()
		return Call_Main_makeFour(count_1)
	})
}

func Call_Main_check(label_0 string, expected_1 string, actual_2 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(actual_2), gopurs_runtime.Str(expected_1)))
		_dollar___unused_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		_ = _dollar___unused_4_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString3(label_0, ": ", actual_2)), gopurs_runtime.Value{})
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
