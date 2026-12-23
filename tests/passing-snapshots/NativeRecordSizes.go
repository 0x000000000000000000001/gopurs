package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1045884608 = struct {
	P_count int64
}

type GRec_Main_1092951475 = struct {
	P_child  GRec_Main_3554445535
	P_count  int64
	P_flag   bool
	P_label  string
	P_number float64
	P_values []int64
}

type GRec_Main_3309132805 = struct {
	P_child   GRec_Main_3554445535
	P_count   int64
	P_flag    bool
	P_label   string
	P_payload gopurs_runtime.Value
}

type GRec_Main_3409544659 = struct {
	P_count  int64
	P_flag   bool
	P_number float64
}

type GRec_Main_3554445535 = struct {
	P_count int64
	P_label string
}

type GRec_Main_742945504 = struct {
	P_child  GRec_Main_3554445535
	P_count  int64
	P_label  string
	P_values []int64
}

var cache_Main__dollar_cse_1 gopurs_runtime.Value
var once_Main__dollar_cse_1 sync.Once

func Get_Main__dollar_cse_1() gopurs_runtime.Value {
	once_Main__dollar_cse_1.Do(func() {
		cache_Main__dollar_cse_1 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1469227923_1386611502((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())})))}
	})
	return cache_Main__dollar_cse_1
}

var cache_Main__dollar_cse_2 gopurs_runtime.Value
var once_Main__dollar_cse_2 sync.Once

func Get_Main__dollar_cse_2() gopurs_runtime.Value {
	once_Main__dollar_cse_2.Do(func() {
		cache_Main__dollar_cse_2 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main__dollar_cse_2
}

var cache_Main__dollar_dict_2 gopurs_runtime.Value
var once_Main__dollar_dict_2 sync.Once

func Get_Main__dollar_dict_2() gopurs_runtime.Value {
	once_Main__dollar_dict_2.Do(func() {
		cache_Main__dollar_dict_2 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1953100407_1386611502((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())})))}
	})
	return cache_Main__dollar_dict_2
}

func Get_Main_shapeZero() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeZero(func() struct {
		} {
			orig := row_0_box
			_ = orig
			clone := struct {
			}{}

			return clone
		}()))
	})
}

func Get_Main_shapeOne() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeOne(func() struct {
			P_count int64
		} {
			orig := row_0_box
			_ = orig
			clone := struct {
				P_count int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "count" {
					clone.P_count = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_count = gopurs_runtime.RecordGet(orig, "count").IntVal
			return clone
		}()))
	})
}

func Get_Main_shapeTwo() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeTwo(UnboxRec_Main_3554445535(row_0_box)))
	})
}

func Get_Main_shapeThree() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeThree(UnboxRec_Main_3409544659(row_0_box)))
	})
}

func Get_Main_shapeFour() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeFour(UnboxRec_Main_742945504(row_0_box)))
	})
}

func Get_Main_shapeFive() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeFive(UnboxRec_Main_3309132805(row_0_box)))
	})
}

func Get_Main_shapeSix() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeSix(UnboxRec_Main_1092951475(row_0_box)))
	})
}

func Get_Main_makeFour() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_742945504(Call_Main_makeFour(count_0_box.IntVal))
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
		oneRef_4_4 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
			orig := struct {
				P_count int64
			}{seed_2_1.IntVal}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_count))
		}())
		twoRef_5_5 := gopurs_runtime.NewEffectRef(BoxRec_Main_3554445535(GRec_Main_3554445535{seed_2_1.IntVal, "alpha"}))
		threeRef_6_6 := gopurs_runtime.NewEffectRef(BoxRec_Main_3409544659(GRec_Main_3409544659{seed_2_1.IntVal, true, -1.25}))
		fourRef_7_7 := gopurs_runtime.NewEffectRef(BoxRec_Main_742945504(Call_Main_makeFour(seed_2_1.IntVal)))
		fiveRef_8_8 := gopurs_runtime.NewEffectRef(BoxRec_Main_3309132805(GRec_Main_3309132805{GRec_Main_3554445535{int64(2), "nested"}, seed_2_1.IntVal, true, "five", payload_3_3}))
		sixRef_9_9 := gopurs_runtime.NewEffectRef(BoxRec_Main_1092951475(GRec_Main_1092951475{GRec_Main_3554445535{int64(2), "nested"}, seed_2_1.IntVal, true, "six", -1.25, []int64{int64(-3), int64(0), int64(7)}}))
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
		_unused63_16_22 := gopurs_runtime.Apply(Call_Main_check("shape 0", "compact0:", Call_Main_shapeZero(struct{}{})), gopurs_runtime.Value{})
		_ = _unused63_16_22
		_unused67_17_23 := gopurs_runtime.Apply(Call_Main_check("shape 1", "compact1:count", Call_Main_shapeOne(func() struct {
			P_count int64
		} {
			orig := one_10_10
			_ = orig
			clone := struct {
				P_count int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "count" {
					clone.P_count = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_count = gopurs_runtime.RecordGet(orig, "count").IntVal
			return clone
		}())), gopurs_runtime.Value{})
		_ = _unused67_17_23
		_unused71_18_24 := gopurs_runtime.Apply(Call_Main_check("shape 2", "compact2:count|label", Call_Main_shapeTwo(UnboxRec_Main_3554445535(two_11_12))), gopurs_runtime.Value{})
		_ = _unused71_18_24
		_unused75_19_25 := gopurs_runtime.Apply(Call_Main_check("shape 3", "compact3:count|flag|number", Call_Main_shapeThree(UnboxRec_Main_3409544659(three_12_14))), gopurs_runtime.Value{})
		_ = _unused75_19_25
		_unused79_20_26 := gopurs_runtime.Apply(Call_Main_check("shape 4", "compact4:child|count|label|values", Call_Main_shapeFour(UnboxRec_Main_742945504(four_13_16))), gopurs_runtime.Value{})
		_ = _unused79_20_26
		_unused83_21_27 := gopurs_runtime.Apply(Call_Main_check("shape 5", "compact5:child|count|flag|label|payload", Call_Main_shapeFive(UnboxRec_Main_3309132805(five_14_18))), gopurs_runtime.Value{})
		_ = _unused83_21_27
		_unused87_22_28 := gopurs_runtime.Apply(Call_Main_check("shape 6", "generic6:child|count|flag|label|number|values", Call_Main_shapeSix(UnboxRec_Main_1092951475(six_15_20))), gopurs_runtime.Value{})
		_ = _unused87_22_28
		_unused92_23_29 := gopurs_runtime.Apply(Call_Main_check("map 0", "{}", gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordDict0()).StrVal()), gopurs_runtime.Value{})
		_ = _unused92_23_29
		__callback_fn_31 := Get_Main_nativeMap()
		__callback_arg_32 := one_10_10
		_unused97_24_30 := gopurs_runtime.Apply(Call_Main_check("map 1", "{count=i:5}", gopurs_runtime.Apply(__callback_fn_31, __callback_arg_32).StrVal()), gopurs_runtime.Value{})
		_ = _unused97_24_30
		__callback_fn_34 := Get_Main_nativeMap()
		__callback_arg_35 := two_11_12
		_unused102_25_33 := gopurs_runtime.Apply(Call_Main_check("map 2", "{count=i:5,label=s:alpha}", gopurs_runtime.Apply(__callback_fn_34, __callback_arg_35).StrVal()), gopurs_runtime.Value{})
		_ = _unused102_25_33
		__callback_fn_37 := Get_Main_nativeMap()
		__callback_arg_38 := three_12_14
		_unused107_26_36 := gopurs_runtime.Apply(Call_Main_check("map 3", "{count=i:5,flag=b:true,number=n:-1.25}", gopurs_runtime.Apply(__callback_fn_37, __callback_arg_38).StrVal()), gopurs_runtime.Value{})
		_ = _unused107_26_36
		__callback_fn_40 := Get_Main_nativeMap()
		__callback_arg_41 := four_13_16
		_unused112_27_39 := gopurs_runtime.Apply(Call_Main_check("map 4", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_40, __callback_arg_41).StrVal()), gopurs_runtime.Value{})
		_ = _unused112_27_39
		__callback_fn_43 := Get_Main_nativeMap()
		__callback_arg_44 := five_14_18
		_unused117_28_42 := gopurs_runtime.Apply(Call_Main_check("map 5", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:five,payload=s:opaque}", gopurs_runtime.Apply(__callback_fn_43, __callback_arg_44).StrVal()), gopurs_runtime.Value{})
		_ = _unused117_28_42
		__callback_fn_46 := Get_Main_nativeMap()
		__callback_arg_47 := six_15_20
		_unused122_29_45 := gopurs_runtime.Apply(Call_Main_check("map 6", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:six,number=n:-1.25,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_46, __callback_arg_47).StrVal()), gopurs_runtime.Value{})
		_ = _unused122_29_45
		__callback_fn_49 := Get_Main_nativeMap()
		__callback_arg_50 := gopurs_runtime.RecordUpdate1(one_10_10, "count", gopurs_runtime.Int(int64(-7)))
		_unused129_30_48 := gopurs_runtime.Apply(Call_Main_check("update 1", "{count=i:-7}", gopurs_runtime.Apply(__callback_fn_49, __callback_arg_50).StrVal()), gopurs_runtime.Value{})
		_ = _unused129_30_48
		__callback_fn_52 := Get_Main_nativeMap()
		__callback_arg_53 := gopurs_runtime.RecordUpdate1(two_11_12, "label", gopurs_runtime.StrWithCodeUnits("", 0))
		_unused136_31_51 := gopurs_runtime.Apply(Call_Main_check("update 2", "{count=i:5,label=s:}", gopurs_runtime.Apply(__callback_fn_52, __callback_arg_53).StrVal()), gopurs_runtime.Value{})
		_ = _unused136_31_51
		__callback_fn_55 := Get_Main_nativeMap()
		__callback_arg_56 := gopurs_runtime.RecordUpdate2(three_12_14, "flag", gopurs_runtime.Bool(false), "number", gopurs_runtime.Float(2.5))
		_unused144_32_54 := gopurs_runtime.Apply(Call_Main_check("update 3", "{count=i:5,flag=b:false,number=n:2.5}", gopurs_runtime.Apply(__callback_fn_55, __callback_arg_56).StrVal()), gopurs_runtime.Value{})
		_ = _unused144_32_54
		__callback_fn_58 := Get_Main_nativeMap()
		__callback_arg_59 := gopurs_runtime.RecordUpdate1(four_13_16, "values", gopurs_runtime.Array(nil))
		_unused152_33_57 := gopurs_runtime.Apply(Call_Main_check("update 4", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[]}", gopurs_runtime.Apply(__callback_fn_58, __callback_arg_59).StrVal()), gopurs_runtime.Value{})
		_ = _unused152_33_57
		__callback_fn_61 := Get_Main_nativeMap()
		__callback_arg_62 := gopurs_runtime.RecordUpdate1(five_14_18, "flag", gopurs_runtime.Bool(false))
		_unused159_34_60 := gopurs_runtime.Apply(Call_Main_check("update 5", "{child={count=i:2,label=s:nested},count=i:5,flag=b:false,label=s:five,payload=s:opaque}", gopurs_runtime.Apply(__callback_fn_61, __callback_arg_62).StrVal()), gopurs_runtime.Value{})
		_ = _unused159_34_60
		__callback_fn_64 := Get_Main_nativeMap()
		__callback_arg_65 := gopurs_runtime.RecordUpdate2(six_15_20, "label", gopurs_runtime.StrWithCodeUnits("", 0), "number", gopurs_runtime.Float(2.5))
		_unused167_35_63 := gopurs_runtime.Apply(Call_Main_check("update 6", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:,number=n:2.5,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_64, __callback_arg_65).StrVal()), gopurs_runtime.Value{})
		_ = _unused167_35_63
		refRd_st_67 := gopurs_runtime.AsEffectRef(oneRef_4_4)
		refRd_st_67.Mu.Lock()
		refRd_val_67 := refRd_st_67.Val
		refRd_st_67.Mu.Unlock()
		savedOne_36_66 := refRd_val_67
		refRd_st_69 := gopurs_runtime.AsEffectRef(twoRef_5_5)
		refRd_st_69.Mu.Lock()
		refRd_val_69 := refRd_st_69.Val
		refRd_st_69.Mu.Unlock()
		savedTwo_37_68 := refRd_val_69
		refRd_st_71 := gopurs_runtime.AsEffectRef(threeRef_6_6)
		refRd_st_71.Mu.Lock()
		refRd_val_71 := refRd_st_71.Val
		refRd_st_71.Mu.Unlock()
		savedThree_38_70 := refRd_val_71
		refRd_st_73 := gopurs_runtime.AsEffectRef(fourRef_7_7)
		refRd_st_73.Mu.Lock()
		refRd_val_73 := refRd_st_73.Val
		refRd_st_73.Mu.Unlock()
		savedFour_39_72 := refRd_val_73
		refRd_st_75 := gopurs_runtime.AsEffectRef(fiveRef_8_8)
		refRd_st_75.Mu.Lock()
		refRd_val_75 := refRd_st_75.Val
		refRd_st_75.Mu.Unlock()
		savedFive_40_74 := refRd_val_75
		refRd_st_77 := gopurs_runtime.AsEffectRef(sixRef_9_9)
		refRd_st_77.Mu.Lock()
		refRd_val_77 := refRd_st_77.Val
		refRd_st_77.Mu.Unlock()
		savedSix_41_76 := refRd_val_77
		__callback_fn_79 := Get_Main_nativeMap()
		__callback_arg_80 := savedOne_36_66
		_unused196_42_78 := gopurs_runtime.Apply(Call_Main_check("retained 1", "{count=i:5}", gopurs_runtime.Apply(__callback_fn_79, __callback_arg_80).StrVal()), gopurs_runtime.Value{})
		_ = _unused196_42_78
		__callback_fn_82 := Get_Main_nativeMap()
		__callback_arg_83 := savedTwo_37_68
		_unused201_43_81 := gopurs_runtime.Apply(Call_Main_check("retained 2", "{count=i:5,label=s:alpha}", gopurs_runtime.Apply(__callback_fn_82, __callback_arg_83).StrVal()), gopurs_runtime.Value{})
		_ = _unused201_43_81
		__callback_fn_85 := Get_Main_nativeMap()
		__callback_arg_86 := savedThree_38_70
		_unused206_44_84 := gopurs_runtime.Apply(Call_Main_check("retained 3", "{count=i:5,flag=b:true,number=n:-1.25}", gopurs_runtime.Apply(__callback_fn_85, __callback_arg_86).StrVal()), gopurs_runtime.Value{})
		_ = _unused206_44_84
		__callback_fn_88 := Get_Main_nativeMap()
		__callback_arg_89 := savedFour_39_72
		_unused211_45_87 := gopurs_runtime.Apply(Call_Main_check("retained 4", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_88, __callback_arg_89).StrVal()), gopurs_runtime.Value{})
		_ = _unused211_45_87
		__callback_fn_91 := Get_Main_nativeMap()
		__callback_arg_92 := savedFive_40_74
		_unused216_46_90 := gopurs_runtime.Apply(Call_Main_check("retained 5", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:five,payload=s:opaque}", gopurs_runtime.Apply(__callback_fn_91, __callback_arg_92).StrVal()), gopurs_runtime.Value{})
		_ = _unused216_46_90
		__callback_fn_94 := Get_Main_nativeMap()
		__callback_arg_95 := savedSix_41_76
		_unused221_47_93 := gopurs_runtime.Apply(Call_Main_check("retained 6", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:six,number=n:-1.25,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_94, __callback_arg_95).StrVal()), gopurs_runtime.Value{})
		_ = _unused221_47_93
		var __t97 string
		{
			if (gopurs_runtime.RecordGet(three_12_14, "flag").IntVal) != (0) {
				__t97 = "true"
				goto end_branch_97
			}
		}
		{
			__t97 = "false"
		}
	end_branch_97:
		_unused249_48_96 := gopurs_runtime.Apply(Call_Main_check("native field access", "5:true:-1.25:nested:[-3,0,7]", gopurs_runtime.ConcatString3(gopurs_runtime.ConcatString4(gopurs_runtime.ConcatString4(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(three_12_14, "count").IntVal), ":", __t97, ":"), Data_Show_ShowNumberImpl(gopurs_runtime.RecordGet(three_12_14, "number").FloatVal()), ":", gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(four_13_16, "child"), "label").StrVal()), ":", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.RecordGet(four_13_16, "values")).StrVal())), gopurs_runtime.Value{})
		_ = _unused249_48_96
		__callback_fn_99 := Get_Main_nativeMap()
		__callback_arg_100 := gopurs_runtime.RecordUpdate1(four_13_16, "child", gopurs_runtime.RecordUpdate1(gopurs_runtime.RecordGet(four_13_16, "child"), "label", gopurs_runtime.StrWithCodeUnits("changed", 7)))
		_unused260_49_98 := gopurs_runtime.Apply(Call_Main_check("nested update", "{child={count=i:2,label=s:changed},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_99, __callback_arg_100).StrVal()), gopurs_runtime.Value{})
		_ = _unused260_49_98
		__callback_fn_102 := Get_Main_nativeMap()
		__callback_arg_103 := four_13_16
		_unused265_50_101 := gopurs_runtime.Apply(Call_Main_check("nested original", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_102, __callback_arg_103).StrVal()), gopurs_runtime.Value{})
		_ = _unused265_50_101
		trace_51_104 := gopurs_runtime.NewEffectRef(gopurs_runtime.StringArray([]string{}))
		refMod_ref_106 := trace_51_104
		refMod_st_106 := gopurs_runtime.AsEffectRef(refMod_ref_106)
		refMod_st_106.Mu.Lock()
		refMod_cur_106 := refMod_st_106.Val
		concatArr_arg_107 := refMod_cur_106
		concatArr_arg_108 := []string{"before"}
		refMod_st_106.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_109 := gopurs_runtime.BorrowStringArray(concatArr_arg_107)
			concatNat_r_109 := concatArr_arg_108
			if len(concatNat_l_109) == 0 {
				return concatNat_r_109
			}
			if len(concatNat_r_109) == 0 {
				return concatNat_l_109
			}
			concatNat_out_109 := make([]string, len(concatNat_l_109)+len(concatNat_r_109))
			copy(concatNat_out_109, concatNat_l_109)
			copy(concatNat_out_109[len(concatNat_l_109):], concatNat_r_109)
			return concatNat_out_109
		}())
		refMod_val_106 := gopurs_runtime.Value{}
		_ = refMod_val_106
		refMod_st_106.Mu.Unlock()
		produced_53_110 := gopurs_runtime.Apply(Call_Main_produceFour(trace_51_104, seed_2_1.IntVal), gopurs_runtime.Value{})
		_ = produced_53_110
		refMod_ref_112 := trace_51_104
		refMod_st_112 := gopurs_runtime.AsEffectRef(refMod_ref_112)
		refMod_st_112.Mu.Lock()
		refMod_cur_112 := refMod_st_112.Val
		concatArr_arg_113 := refMod_cur_112
		concatArr_arg_114 := []string{gopurs_runtime.ConcatString("consume:", Call_Main_shapeFour(UnboxRec_Main_742945504(produced_53_110)))}
		refMod_st_112.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_115 := gopurs_runtime.BorrowStringArray(concatArr_arg_113)
			concatNat_r_115 := concatArr_arg_114
			if len(concatNat_l_115) == 0 {
				return concatNat_r_115
			}
			if len(concatNat_r_115) == 0 {
				return concatNat_l_115
			}
			concatNat_out_115 := make([]string, len(concatNat_l_115)+len(concatNat_r_115))
			copy(concatNat_out_115, concatNat_l_115)
			copy(concatNat_out_115[len(concatNat_l_115):], concatNat_r_115)
			return concatNat_out_115
		}())
		refMod_val_112 := gopurs_runtime.Value{}
		_ = refMod_val_112
		refMod_st_112.Mu.Unlock()
		refMod_ref_117 := trace_51_104
		refMod_st_117 := gopurs_runtime.AsEffectRef(refMod_ref_117)
		refMod_st_117.Mu.Lock()
		refMod_cur_117 := refMod_st_117.Val
		concatArr_arg_118 := refMod_cur_117
		concatArr_arg_119 := []string{"after"}
		refMod_st_117.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_120 := gopurs_runtime.BorrowStringArray(concatArr_arg_118)
			concatNat_r_120 := concatArr_arg_119
			if len(concatNat_l_120) == 0 {
				return concatNat_r_120
			}
			if len(concatNat_r_120) == 0 {
				return concatNat_l_120
			}
			concatNat_out_120 := make([]string, len(concatNat_l_120)+len(concatNat_r_120))
			copy(concatNat_out_120, concatNat_l_120)
			copy(concatNat_out_120[len(concatNat_l_120):], concatNat_r_120)
			return concatNat_out_120
		}())
		refMod_val_117 := gopurs_runtime.Value{}
		_ = refMod_val_117
		refMod_st_117.Mu.Unlock()
		refRd_st_122 := gopurs_runtime.AsEffectRef(trace_51_104)
		refRd_st_122.Mu.Lock()
		refRd_val_122 := refRd_st_122.Val
		refRd_st_122.Mu.Unlock()
		actualTrace_56_121 := refRd_val_122
		__local_var_57_123 := []string{"before", "produce", "consume:compact4:child|count|label|values", "after"}
		message_58_124 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_57_123)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actualTrace_56_121).StrVal())
		arrayEq_arg_126 := actualTrace_56_121
		_ = arrayEq_arg_126
		arrayEq_arg_127 := __local_var_57_123
		_ = arrayEq_arg_127
		result_59_125 := func() bool {
			arrayEq_leftValue := arrayEq_arg_126
			arrayEq_rightValue := arrayEq_arg_127
			return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_59_125
		__local_var_60_128 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_58_124))
		_ = __local_var_60_128
		var __t131 gopurs_runtime.Value
		if (result_59_125) != (true) {
			__t131 = gopurs_runtime.Apply(__local_var_60_128, gopurs_runtime.Value{})
		} else {
			__t131 = Get_Data_Unit_unit()
		}
		_unused21_61_130 := __t131
		_ = _unused21_61_130
		__ffi_effect_arg_133 := message_58_124
		__ffi_effect_arg_134 := result_59_125
		_unused305_61_129 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_133, __ffi_effect_arg_134)
		_ = _unused305_61_129
		__ffi_effect_arg_136 := gopurs_runtime.ConcatString("effect order: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actualTrace_56_121).StrVal())
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_136)
		__ffi_effect_arg_138 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_138)
	})
}

func Call_Main_shapeZero(row_0 struct{}) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), func() gopurs_runtime.Value {
		orig := row_0
		_ = orig
		return gopurs_runtime.RecordDict0()
	}()).StrVal()
}

func Call_Main_shapeOne(row_0 GRec_Main_1045884608) string {
	__callback_fn_0 := Get_Main_nativeShape()
	__callback_arg_1 := row_0
	return func(__native_callback func(GRec_Main_1045884608) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1)
		}
		return gopurs_runtime.Apply(__callback_fn_0, func() gopurs_runtime.Value {
			orig := __callback_arg_1
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_count))
		}())
	}(gopurs_runtime.FunctionData[func(GRec_Main_1045884608) gopurs_runtime.Value](__callback_fn_0)).StrVal()
}

func Call_Main_shapeTwo(row_0 GRec_Main_3554445535) string {
	__callback_fn_0 := Get_Main_nativeShape()
	__callback_arg_1 := row_0
	return func(__native_callback func(GRec_Main_3554445535) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1)
		}
		return gopurs_runtime.Apply(__callback_fn_0, BoxRec_Main_3554445535(__callback_arg_1))
	}(gopurs_runtime.FunctionData[func(GRec_Main_3554445535) gopurs_runtime.Value](__callback_fn_0)).StrVal()
}

func Call_Main_shapeThree(row_0 GRec_Main_3409544659) string {
	__callback_fn_0 := Get_Main_nativeShape()
	__callback_arg_1 := row_0
	return func(__native_callback func(GRec_Main_3409544659) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1)
		}
		return gopurs_runtime.Apply(__callback_fn_0, BoxRec_Main_3409544659(__callback_arg_1))
	}(gopurs_runtime.FunctionData[func(GRec_Main_3409544659) gopurs_runtime.Value](__callback_fn_0)).StrVal()
}

func Call_Main_shapeFour(row_0 GRec_Main_742945504) string {
	__callback_fn_0 := Get_Main_nativeShape()
	__callback_arg_1 := row_0
	return func(__native_callback func(GRec_Main_742945504) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1)
		}
		return gopurs_runtime.Apply(__callback_fn_0, BoxRec_Main_742945504(__callback_arg_1))
	}(gopurs_runtime.FunctionData[func(GRec_Main_742945504) gopurs_runtime.Value](__callback_fn_0)).StrVal()
}

func Call_Main_shapeFive(row_0 GRec_Main_3309132805) string {
	__callback_fn_0 := Get_Main_nativeShape()
	__callback_arg_1 := row_0
	return func(__native_callback func(GRec_Main_3309132805) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1)
		}
		return gopurs_runtime.Apply(__callback_fn_0, BoxRec_Main_3309132805(__callback_arg_1))
	}(gopurs_runtime.FunctionData[func(GRec_Main_3309132805) gopurs_runtime.Value](__callback_fn_0)).StrVal()
}

func Call_Main_shapeSix(row_0 GRec_Main_1092951475) string {
	__callback_fn_0 := Get_Main_nativeShape()
	__callback_arg_1 := row_0
	return func(__native_callback func(GRec_Main_1092951475) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1)
		}
		return gopurs_runtime.Apply(__callback_fn_0, BoxRec_Main_1092951475(__callback_arg_1))
	}(gopurs_runtime.FunctionData[func(GRec_Main_1092951475) gopurs_runtime.Value](__callback_fn_0)).StrVal()
}

func Call_Main_makeFour(count_0 int64) GRec_Main_742945504 {
	return GRec_Main_742945504{GRec_Main_3554445535{int64(2), "nested"}, count_0, "four", []int64{int64(-3), int64(0), int64(7)}}
}

//go:noinline
func Call_Main_check(label_0 string, expected_1 string, actual_2 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		message_3_0 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(expected_1), "\x0aActual:   ", Data_Show_ShowStringImpl(actual_2))
		result_4_1 := (actual_2) == (expected_1)
		_ = result_4_1
		__local_var_5_2 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_0))
		_ = __local_var_5_2
		var __t4 gopurs_runtime.Value
		if (result_4_1) != (true) {
			__t4 = __local_var_5_2
		} else {
			__t4 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_3 := __t4
		_unused21_7_6 := gopurs_runtime.Apply(__local_var_6_3, gopurs_runtime.Value{})
		_ = _unused21_7_6
		__ffi_effect_arg_8 := message_3_0
		__ffi_effect_arg_9 := result_4_1
		_unused4_7_5 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_8, __ffi_effect_arg_9)
		_ = _unused4_7_5
		__ffi_effect_arg_11 := gopurs_runtime.ConcatString3(label_0, ": ", actual_2)
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_11)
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
		return BoxRec_Main_742945504(Call_Main_makeFour(count_1))
	})
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys5 = gopurs_runtime.InternRecordKeys5("child", "count", "flag", "label", "payload")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys5 {
	return cache___gopurs_record_keys_Main_0
}

var cache___gopurs_record_keys_Main_1 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("count", "flag", "number")

func Get___gopurs_record_keys_Main_1() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_1
}

var cache___gopurs_record_keys_Main_2 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("count", "label")

func Get___gopurs_record_keys_Main_2() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_2
}

var cache___gopurs_record_keys_Main_3 *gopurs_runtime.RecordKeys4 = gopurs_runtime.InternRecordKeys4("child", "count", "label", "values")

func Get___gopurs_record_keys_Main_3() *gopurs_runtime.RecordKeys4 {
	return cache___gopurs_record_keys_Main_3
}

func Rebox_Main_1469227923_1386611502(in *Constructor_Data_Show_Show[[]int64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_1953100407_1386611502(in *Constructor_Data_Show_Show[[]string]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1140313009(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[string])(unsafe.Pointer(in))
}

func UnboxRec_Main_1092951475(orig gopurs_runtime.Value) GRec_Main_1092951475 {
	_ = orig
	clone := struct {
		P_child struct {
			P_count int64
			P_label string
		}
		P_count  int64
		P_flag   bool
		P_label  string
		P_number float64
		P_values []int64
	}{}
	clone.P_child = UnboxRec_Main_3554445535(gopurs_runtime.RecordGet(orig, "child"))
	clone.P_count = gopurs_runtime.RecordGet(orig, "count").IntVal
	clone.P_flag = (gopurs_runtime.RecordGet(orig, "flag").IntVal) != (0)
	clone.P_label = gopurs_runtime.RecordGet(orig, "label").StrVal()
	clone.P_number = gopurs_runtime.RecordGet(orig, "number").FloatVal()
	clone.P_values = gopurs_runtime.BorrowIntArray(gopurs_runtime.RecordGet(orig, "values"))
	return clone
}

func UnboxRec_Main_3309132805(orig gopurs_runtime.Value) GRec_Main_3309132805 {
	_ = orig
	clone := struct {
		P_child struct {
			P_count int64
			P_label string
		}
		P_count   int64
		P_flag    bool
		P_label   string
		P_payload gopurs_runtime.Value
	}{}
	clone.P_child = UnboxRec_Main_3554445535(gopurs_runtime.RecordGet(orig, "child"))
	clone.P_count = gopurs_runtime.RecordGet(orig, "count").IntVal
	clone.P_flag = (gopurs_runtime.RecordGet(orig, "flag").IntVal) != (0)
	clone.P_label = gopurs_runtime.RecordGet(orig, "label").StrVal()
	clone.P_payload = gopurs_runtime.RecordGet(orig, "payload")
	return clone
}

func UnboxRec_Main_3409544659(orig gopurs_runtime.Value) GRec_Main_3409544659 {
	_ = orig
	clone := struct {
		P_count  int64
		P_flag   bool
		P_number float64
	}{}
	if orig.Type == gopurs_runtime.TypeRecord3 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData3)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys3 == Get___gopurs_record_keys_Main_1() || (recordProjection_data.RecordKeys3 != nil && recordProjection_data.RecordKeys3.K0 == "count" && recordProjection_data.RecordKeys3.K1 == "flag" && recordProjection_data.RecordKeys3.K2 == "number") {
			clone.P_count = recordProjection_data.V0.IntVal
			clone.P_flag = (recordProjection_data.V1.IntVal) != (0)
			clone.P_number = recordProjection_data.V2.FloatVal()
			return clone
		}
	}
	clone.P_count = gopurs_runtime.RecordGet(orig, "count").IntVal
	clone.P_flag = (gopurs_runtime.RecordGet(orig, "flag").IntVal) != (0)
	clone.P_number = gopurs_runtime.RecordGet(orig, "number").FloatVal()
	return clone
}

func UnboxRec_Main_3554445535(orig gopurs_runtime.Value) GRec_Main_3554445535 {
	_ = orig
	clone := struct {
		P_count int64
		P_label string
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_2() || (recordProjection_keys != nil && recordProjection_keys.K0 == "count" && recordProjection_keys.K1 == "label") {
			clone.P_count = recordProjection_value0.IntVal
			clone.P_label = recordProjection_value1.StrVal()
			return clone
		}
	}
	clone.P_count = gopurs_runtime.RecordGet(orig, "count").IntVal
	clone.P_label = gopurs_runtime.RecordGet(orig, "label").StrVal()
	return clone
}

func UnboxRec_Main_742945504(orig gopurs_runtime.Value) GRec_Main_742945504 {
	_ = orig
	clone := struct {
		P_child struct {
			P_count int64
			P_label string
		}
		P_count  int64
		P_label  string
		P_values []int64
	}{}
	clone.P_child = UnboxRec_Main_3554445535(gopurs_runtime.RecordGet(orig, "child"))
	clone.P_count = gopurs_runtime.RecordGet(orig, "count").IntVal
	clone.P_label = gopurs_runtime.RecordGet(orig, "label").StrVal()
	clone.P_values = gopurs_runtime.BorrowIntArray(gopurs_runtime.RecordGet(orig, "values"))
	return clone
}

func BoxRec_Main_1092951475(orig GRec_Main_1092951475) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{BoxRec_Main_3554445535(orig.P_child), gopurs_runtime.Int(orig.P_count), gopurs_runtime.Bool(orig.P_flag), gopurs_runtime.Str(orig.P_label), gopurs_runtime.Float(orig.P_number), gopurs_runtime.IntArray(orig.P_values)})
}

func BoxRec_Main_3309132805(orig GRec_Main_3309132805) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape5(GopursRecordKeys_4d61696e_1, BoxRec_Main_3554445535(orig.P_child), gopurs_runtime.Int(orig.P_count), gopurs_runtime.Bool(orig.P_flag), gopurs_runtime.Str(orig.P_label), orig.P_payload)
}

func BoxRec_Main_3409544659(orig GRec_Main_3409544659) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(orig.P_count), gopurs_runtime.Bool(orig.P_flag), gopurs_runtime.Float(orig.P_number))
}

func BoxRec_Main_3554445535(orig GRec_Main_3554445535) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_count), gopurs_runtime.Str(orig.P_label))
}

func BoxRec_Main_742945504(orig GRec_Main_742945504) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_4, BoxRec_Main_3554445535(orig.P_child), gopurs_runtime.Int(orig.P_count), gopurs_runtime.Str(orig.P_label), gopurs_runtime.IntArray(orig.P_values))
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

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("count")

var GopursRecordShape_4d61696e_0 = gopurs_runtime.InternRecordShape("child", "count", "flag", "label", "number", "values")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys5("child", "count", "flag", "label", "payload")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys3("count", "flag", "number")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys2("count", "label")

var GopursRecordKeys_4d61696e_4 = gopurs_runtime.InternRecordKeys4("child", "count", "label", "values")
