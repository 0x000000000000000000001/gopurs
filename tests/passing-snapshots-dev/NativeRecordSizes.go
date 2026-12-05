package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_showArray1 gopurs_runtime.Value
var once_Main_showArray1 sync.Once

func Get_Main_showArray1() gopurs_runtime.Value {
	once_Main_showArray1.Do(func() {
		cache_Main_showArray1 = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})
	})
	return cache_Main_showArray1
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
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.Int(int64(5)))
		seedRef_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		refRd_st_3 := gopurs_runtime.AsEffectRef(seedRef_1_1)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		seed_2_2 := refRd_val_3
		payload_3_4 := gopurs_runtime.Apply(Get_Main_opaqueValue(), gopurs_runtime.Value{})
		oneRef_4_5 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict1("count", seed_2_2))
		twoRef_5_6 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict2("count", "label", seed_2_2, gopurs_runtime.StrWithCodeUnits("alpha", 5)))
		threeRef_6_7 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict3("count", "flag", "number", seed_2_2, gopurs_runtime.Bool(true), gopurs_runtime.Float(-1.25)))
		fourRef_7_8 := gopurs_runtime.NewEffectRef(Call_Main_makeFour(seed_2_2.IntVal))
		fiveRef_8_9 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict5("child", "count", "flag", "label", "payload", gopurs_runtime.RecordDict2("count", "label", gopurs_runtime.Int(int64(2)), gopurs_runtime.StrWithCodeUnits("nested", 6)), seed_2_2, gopurs_runtime.Bool(true), gopurs_runtime.StrWithCodeUnits("five", 4), payload_3_4))
		sixRef_9_10 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDictInterned([]string{"child", "count", "flag", "label", "number", "values"}, []gopurs_runtime.Value{gopurs_runtime.RecordDict2("count", "label", gopurs_runtime.Int(int64(2)), gopurs_runtime.StrWithCodeUnits("nested", 6)), seed_2_2, gopurs_runtime.Bool(true), gopurs_runtime.StrWithCodeUnits("six", 3), gopurs_runtime.Float(-1.25), gopurs_runtime.IntArray([]int64{int64(-3), int64(0), int64(7)})}))
		refRd_st_12 := gopurs_runtime.AsEffectRef(oneRef_4_5)
		refRd_st_12.Mu.Lock()
		refRd_val_12 := refRd_st_12.Val
		refRd_st_12.Mu.Unlock()
		one_10_11 := refRd_val_12
		refRd_st_14 := gopurs_runtime.AsEffectRef(twoRef_5_6)
		refRd_st_14.Mu.Lock()
		refRd_val_14 := refRd_st_14.Val
		refRd_st_14.Mu.Unlock()
		two_11_13 := refRd_val_14
		refRd_st_16 := gopurs_runtime.AsEffectRef(threeRef_6_7)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		three_12_15 := refRd_val_16
		refRd_st_18 := gopurs_runtime.AsEffectRef(fourRef_7_8)
		refRd_st_18.Mu.Lock()
		refRd_val_18 := refRd_st_18.Val
		refRd_st_18.Mu.Unlock()
		four_13_17 := refRd_val_18
		refRd_st_20 := gopurs_runtime.AsEffectRef(fiveRef_8_9)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		five_14_19 := refRd_val_20
		refRd_st_22 := gopurs_runtime.AsEffectRef(sixRef_9_10)
		refRd_st_22.Mu.Lock()
		refRd_val_22 := refRd_st_22.Val
		refRd_st_22.Mu.Unlock()
		six_15_21 := refRd_val_22
		_dollar___unused_16_23 := gopurs_runtime.Apply(Call_Main_check("shape 0", "compact0:", Call_Main_shapeZero(gopurs_runtime.RecordDict0())), gopurs_runtime.Value{})
		_ = _dollar___unused_16_23
		_dollar___unused_17_24 := gopurs_runtime.Apply(Call_Main_check("shape 1", "compact1:count", Call_Main_shapeOne(one_10_11)), gopurs_runtime.Value{})
		_ = _dollar___unused_17_24
		_dollar___unused_18_25 := gopurs_runtime.Apply(Call_Main_check("shape 2", "compact2:count|label", Call_Main_shapeTwo(two_11_13)), gopurs_runtime.Value{})
		_ = _dollar___unused_18_25
		_dollar___unused_19_26 := gopurs_runtime.Apply(Call_Main_check("shape 3", "compact3:count|flag|number", Call_Main_shapeThree(three_12_15)), gopurs_runtime.Value{})
		_ = _dollar___unused_19_26
		_dollar___unused_20_27 := gopurs_runtime.Apply(Call_Main_check("shape 4", "compact4:child|count|label|values", Call_Main_shapeFour(four_13_17)), gopurs_runtime.Value{})
		_ = _dollar___unused_20_27
		_dollar___unused_21_28 := gopurs_runtime.Apply(Call_Main_check("shape 5", "compact5:child|count|flag|label|payload", Call_Main_shapeFive(five_14_19)), gopurs_runtime.Value{})
		_ = _dollar___unused_21_28
		_dollar___unused_22_29 := gopurs_runtime.Apply(Call_Main_check("shape 6", "generic6:child|count|flag|label|number|values", Call_Main_shapeSix(six_15_21)), gopurs_runtime.Value{})
		_ = _dollar___unused_22_29
		_dollar___unused_23_30 := gopurs_runtime.Apply(Call_Main_check("map 0", "{}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordDict0()).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_23_30
		_dollar___unused_24_31 := gopurs_runtime.Apply(Call_Main_check("map 1", "{count=i:5}", gopurs_runtime.Apply(Get_Main_nativeMap(), one_10_11).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_24_31
		_dollar___unused_25_32 := gopurs_runtime.Apply(Call_Main_check("map 2", "{count=i:5,label=s:alpha}", gopurs_runtime.Apply(Get_Main_nativeMap(), two_11_13).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_25_32
		_dollar___unused_26_33 := gopurs_runtime.Apply(Call_Main_check("map 3", "{count=i:5,flag=b:true,number=n:-1.25}", gopurs_runtime.Apply(Get_Main_nativeMap(), three_12_15).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_26_33
		_dollar___unused_27_34 := gopurs_runtime.Apply(Call_Main_check("map 4", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), four_13_17).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_27_34
		_dollar___unused_28_35 := gopurs_runtime.Apply(Call_Main_check("map 5", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:five,payload=s:opaque}", gopurs_runtime.Apply(Get_Main_nativeMap(), five_14_19).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_28_35
		_dollar___unused_29_36 := gopurs_runtime.Apply(Call_Main_check("map 6", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:six,number=n:-1.25,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), six_15_21).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_29_36
		_dollar___unused_30_37 := gopurs_runtime.Apply(Call_Main_check("update 1", "{count=i:-7}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate1(one_10_11, "count", gopurs_runtime.Int(int64(-7)))).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_30_37
		_dollar___unused_31_38 := gopurs_runtime.Apply(Call_Main_check("update 2", "{count=i:5,label=s:}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate1(two_11_13, "label", gopurs_runtime.StrWithCodeUnits("", 0))).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_31_38
		_dollar___unused_32_39 := gopurs_runtime.Apply(Call_Main_check("update 3", "{count=i:5,flag=b:false,number=n:2.5}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate2(three_12_15, "flag", gopurs_runtime.Bool(false), "number", gopurs_runtime.Float(2.5))).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_32_39
		_dollar___unused_33_40 := gopurs_runtime.Apply(Call_Main_check("update 4", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[]}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate1(four_13_17, "values", gopurs_runtime.Array(nil))).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_33_40
		_dollar___unused_34_41 := gopurs_runtime.Apply(Call_Main_check("update 5", "{child={count=i:2,label=s:nested},count=i:5,flag=b:false,label=s:five,payload=s:opaque}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate1(five_14_19, "flag", gopurs_runtime.Bool(false))).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_34_41
		_dollar___unused_35_42 := gopurs_runtime.Apply(Call_Main_check("update 6", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:,number=n:2.5,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate2(six_15_21, "label", gopurs_runtime.StrWithCodeUnits("", 0), "number", gopurs_runtime.Float(2.5))).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_35_42
		refRd_st_44 := gopurs_runtime.AsEffectRef(oneRef_4_5)
		refRd_st_44.Mu.Lock()
		refRd_val_44 := refRd_st_44.Val
		refRd_st_44.Mu.Unlock()
		savedOne_36_43 := refRd_val_44
		refRd_st_46 := gopurs_runtime.AsEffectRef(twoRef_5_6)
		refRd_st_46.Mu.Lock()
		refRd_val_46 := refRd_st_46.Val
		refRd_st_46.Mu.Unlock()
		savedTwo_37_45 := refRd_val_46
		refRd_st_48 := gopurs_runtime.AsEffectRef(threeRef_6_7)
		refRd_st_48.Mu.Lock()
		refRd_val_48 := refRd_st_48.Val
		refRd_st_48.Mu.Unlock()
		savedThree_38_47 := refRd_val_48
		refRd_st_50 := gopurs_runtime.AsEffectRef(fourRef_7_8)
		refRd_st_50.Mu.Lock()
		refRd_val_50 := refRd_st_50.Val
		refRd_st_50.Mu.Unlock()
		savedFour_39_49 := refRd_val_50
		refRd_st_52 := gopurs_runtime.AsEffectRef(fiveRef_8_9)
		refRd_st_52.Mu.Lock()
		refRd_val_52 := refRd_st_52.Val
		refRd_st_52.Mu.Unlock()
		savedFive_40_51 := refRd_val_52
		refRd_st_54 := gopurs_runtime.AsEffectRef(sixRef_9_10)
		refRd_st_54.Mu.Lock()
		refRd_val_54 := refRd_st_54.Val
		refRd_st_54.Mu.Unlock()
		savedSix_41_53 := refRd_val_54
		_dollar___unused_42_55 := gopurs_runtime.Apply(Call_Main_check("retained 1", "{count=i:5}", gopurs_runtime.Apply(Get_Main_nativeMap(), savedOne_36_43).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_42_55
		_dollar___unused_43_56 := gopurs_runtime.Apply(Call_Main_check("retained 2", "{count=i:5,label=s:alpha}", gopurs_runtime.Apply(Get_Main_nativeMap(), savedTwo_37_45).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_43_56
		_dollar___unused_44_57 := gopurs_runtime.Apply(Call_Main_check("retained 3", "{count=i:5,flag=b:true,number=n:-1.25}", gopurs_runtime.Apply(Get_Main_nativeMap(), savedThree_38_47).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_44_57
		_dollar___unused_45_58 := gopurs_runtime.Apply(Call_Main_check("retained 4", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), savedFour_39_49).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_45_58
		_dollar___unused_46_59 := gopurs_runtime.Apply(Call_Main_check("retained 5", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:five,payload=s:opaque}", gopurs_runtime.Apply(Get_Main_nativeMap(), savedFive_40_51).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_46_59
		_dollar___unused_47_60 := gopurs_runtime.Apply(Call_Main_check("retained 6", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:six,number=n:-1.25,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), savedSix_41_53).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_47_60
		var __t62 string
		{
			if (gopurs_runtime.RecordGet(three_12_15, "flag").IntVal) != (0) {
				__t62 = "true"
				goto end_branch_62
			}
		}
		{
			__t62 = "false"
		}
	end_branch_62:
		_dollar___unused_48_61 := gopurs_runtime.Apply(Call_Main_check("native field access", "5:true:-1.25:nested:[-3,0,7]", gopurs_runtime.ConcatString3(gopurs_runtime.ConcatString4(gopurs_runtime.ConcatString4(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(three_12_15, "count").IntVal), ":", __t62, ":"), Data_Show_ShowNumberImpl(gopurs_runtime.RecordGet(three_12_15, "number").FloatVal()), ":", gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(four_13_17, "child"), "label").StrVal()), ":", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), gopurs_runtime.RecordGet(four_13_17, "values")).StrVal())), gopurs_runtime.Value{})
		_ = _dollar___unused_48_61
		_dollar___unused_49_63 := gopurs_runtime.Apply(Call_Main_check("nested update", "{child={count=i:2,label=s:changed},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate1(four_13_17, "child", gopurs_runtime.RecordUpdate1(gopurs_runtime.RecordGet(four_13_17, "child"), "label", gopurs_runtime.StrWithCodeUnits("changed", 7)))).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_49_63
		_dollar___unused_50_64 := gopurs_runtime.Apply(Call_Main_check("nested original", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(Get_Main_nativeMap(), four_13_17).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_50_64
		trace_51_65 := gopurs_runtime.NewEffectRef(gopurs_runtime.StringArray([]string{}))
		refMod_ref_67 := trace_51_65
		refMod_st_67 := gopurs_runtime.AsEffectRef(refMod_ref_67)
		refMod_st_67.Mu.Lock()
		refMod_cur_67 := refMod_st_67.Val
		refMod_st_67.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_67, gopurs_runtime.StringArray([]string{"before"}))
		refMod_val_67 := gopurs_runtime.Value{}
		_ = refMod_val_67
		refMod_st_67.Mu.Unlock()
		produced_53_68 := gopurs_runtime.Apply(Call_Main_produceFour(trace_51_65, seed_2_2.IntVal), gopurs_runtime.Value{})
		_ = produced_53_68
		refMod_ref_70 := trace_51_65
		refMod_st_70 := gopurs_runtime.AsEffectRef(refMod_ref_70)
		refMod_st_70.Mu.Lock()
		refMod_cur_70 := refMod_st_70.Val
		refMod_st_70.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_70, gopurs_runtime.StringArray([]string{gopurs_runtime.ConcatString("consume:", Call_Main_shapeFour(produced_53_68))}))
		refMod_val_70 := gopurs_runtime.Value{}
		_ = refMod_val_70
		refMod_st_70.Mu.Unlock()
		refMod_ref_72 := trace_51_65
		refMod_st_72 := gopurs_runtime.AsEffectRef(refMod_ref_72)
		refMod_st_72.Mu.Lock()
		refMod_cur_72 := refMod_st_72.Val
		refMod_st_72.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_72, gopurs_runtime.StringArray([]string{"after"}))
		refMod_val_72 := gopurs_runtime.Value{}
		_ = refMod_val_72
		refMod_st_72.Mu.Unlock()
		refRd_st_74 := gopurs_runtime.AsEffectRef(trace_51_65)
		refRd_st_74.Mu.Lock()
		refRd_val_74 := refRd_st_74.Val
		refRd_st_74.Mu.Unlock()
		actualTrace_56_73 := refRd_val_74
		_dollar___unused_57_75 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray1())), gopurs_runtime.RecordDict2("actual", "expected", actualTrace_56_73, gopurs_runtime.StringArray([]string{"before", "produce", "consume:compact4:child|count|label|values", "after"})), gopurs_runtime.Value{})
		_ = _dollar___unused_57_75
		_dollar___unused_58_76 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString("effect order: ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), "show"), actualTrace_56_73).StrVal())), gopurs_runtime.Value{})
		_ = _dollar___unused_58_76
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
