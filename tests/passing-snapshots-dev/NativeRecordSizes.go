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

type GRec_Main_1325180814 = struct {
	P_actual   []string
	P_expected []string
}

type GRec_Main_220637390 = struct {
	P_actual   string
	P_expected string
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

func Get_Main_shapeSix() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeSix(UnboxRec_Main_1092951475(row_0_box)))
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

func Get_Main_makeFour() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_742945504(Call_Main_makeFour(count_0_box.IntVal))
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

//go:noinline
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
		oneRef_4_5 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
			orig := struct {
				P_count int64
			}{seed_2_2.IntVal}
			_ = orig
			return gopurs_runtime.RecordDict1("count", gopurs_runtime.Int(orig.P_count))
		}())
		twoRef_5_6 := gopurs_runtime.NewEffectRef(BoxRec_Main_3554445535(GRec_Main_3554445535{seed_2_2.IntVal, "alpha"}))
		threeRef_6_7 := gopurs_runtime.NewEffectRef(BoxRec_Main_3409544659(GRec_Main_3409544659{seed_2_2.IntVal, true, -1.25}))
		fourRef_7_8 := gopurs_runtime.NewEffectRef(BoxRec_Main_742945504(Call_Main_makeFour(seed_2_2.IntVal)))
		fiveRef_8_9 := gopurs_runtime.NewEffectRef(BoxRec_Main_3309132805(GRec_Main_3309132805{GRec_Main_3554445535{int64(2), "nested"}, seed_2_2.IntVal, true, "five", payload_3_4}))
		sixRef_9_10 := gopurs_runtime.NewEffectRef(BoxRec_Main_1092951475(GRec_Main_1092951475{GRec_Main_3554445535{int64(2), "nested"}, seed_2_2.IntVal, true, "six", -1.25, []int64{int64(-3), int64(0), int64(7)}}))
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
		_dollar___unused_16_23 := gopurs_runtime.Apply(Call_Main_check("shape 0", "compact0:", Call_Main_shapeZero(struct{}{})), gopurs_runtime.Value{})
		_ = _dollar___unused_16_23
		_dollar___unused_17_24 := gopurs_runtime.Apply(Call_Main_check("shape 1", "compact1:count", Call_Main_shapeOne(func() struct {
			P_count int64
		} {
			orig := one_10_11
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
		_ = _dollar___unused_17_24
		_dollar___unused_18_25 := gopurs_runtime.Apply(Call_Main_check("shape 2", "compact2:count|label", Call_Main_shapeTwo(UnboxRec_Main_3554445535(two_11_13))), gopurs_runtime.Value{})
		_ = _dollar___unused_18_25
		_dollar___unused_19_26 := gopurs_runtime.Apply(Call_Main_check("shape 3", "compact3:count|flag|number", Call_Main_shapeThree(UnboxRec_Main_3409544659(three_12_15))), gopurs_runtime.Value{})
		_ = _dollar___unused_19_26
		_dollar___unused_20_27 := gopurs_runtime.Apply(Call_Main_check("shape 4", "compact4:child|count|label|values", Call_Main_shapeFour(UnboxRec_Main_742945504(four_13_17))), gopurs_runtime.Value{})
		_ = _dollar___unused_20_27
		_dollar___unused_21_28 := gopurs_runtime.Apply(Call_Main_check("shape 5", "compact5:child|count|flag|label|payload", Call_Main_shapeFive(UnboxRec_Main_3309132805(five_14_19))), gopurs_runtime.Value{})
		_ = _dollar___unused_21_28
		_dollar___unused_22_29 := gopurs_runtime.Apply(Call_Main_check("shape 6", "generic6:child|count|flag|label|number|values", Call_Main_shapeSix(UnboxRec_Main_1092951475(six_15_21))), gopurs_runtime.Value{})
		_ = _dollar___unused_22_29
		__callback_fn_31 := Get_Main_nativeMap()
		__callback_arg_32 := struct{}{}
		_dollar___unused_23_30 := gopurs_runtime.Apply(Call_Main_check("map 0", "{}", func(__native_callback func(struct{}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_32)
			}
			return gopurs_runtime.Apply(__callback_fn_31, func() gopurs_runtime.Value {
				orig := __callback_arg_32
				_ = orig
				return gopurs_runtime.RecordDict0()
			}())
		}(gopurs_runtime.FunctionData[func(struct{}) gopurs_runtime.Value](__callback_fn_31)).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_23_30
		__callback_fn_34 := Get_Main_nativeMap()
		__callback_arg_35 := one_10_11
		_dollar___unused_24_33 := gopurs_runtime.Apply(Call_Main_check("map 1", "{count=i:5}", gopurs_runtime.Apply(__callback_fn_34, __callback_arg_35).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_24_33
		__callback_fn_37 := Get_Main_nativeMap()
		__callback_arg_38 := two_11_13
		_dollar___unused_25_36 := gopurs_runtime.Apply(Call_Main_check("map 2", "{count=i:5,label=s:alpha}", gopurs_runtime.Apply(__callback_fn_37, __callback_arg_38).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_25_36
		__callback_fn_40 := Get_Main_nativeMap()
		__callback_arg_41 := three_12_15
		_dollar___unused_26_39 := gopurs_runtime.Apply(Call_Main_check("map 3", "{count=i:5,flag=b:true,number=n:-1.25}", gopurs_runtime.Apply(__callback_fn_40, __callback_arg_41).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_26_39
		__callback_fn_43 := Get_Main_nativeMap()
		__callback_arg_44 := four_13_17
		_dollar___unused_27_42 := gopurs_runtime.Apply(Call_Main_check("map 4", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_43, __callback_arg_44).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_27_42
		__callback_fn_46 := Get_Main_nativeMap()
		__callback_arg_47 := five_14_19
		_dollar___unused_28_45 := gopurs_runtime.Apply(Call_Main_check("map 5", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:five,payload=s:opaque}", gopurs_runtime.Apply(__callback_fn_46, __callback_arg_47).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_28_45
		__callback_fn_49 := Get_Main_nativeMap()
		__callback_arg_50 := six_15_21
		_dollar___unused_29_48 := gopurs_runtime.Apply(Call_Main_check("map 6", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:six,number=n:-1.25,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_49, __callback_arg_50).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_29_48
		__callback_fn_52 := Get_Main_nativeMap()
		__callback_arg_53 := gopurs_runtime.RecordUpdate1(one_10_11, "count", gopurs_runtime.Int(int64(-7)))
		_dollar___unused_30_51 := gopurs_runtime.Apply(Call_Main_check("update 1", "{count=i:-7}", gopurs_runtime.Apply(__callback_fn_52, __callback_arg_53).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_30_51
		__callback_fn_55 := Get_Main_nativeMap()
		__callback_arg_56 := gopurs_runtime.RecordUpdate1(two_11_13, "label", gopurs_runtime.StrWithCodeUnits("", 0))
		_dollar___unused_31_54 := gopurs_runtime.Apply(Call_Main_check("update 2", "{count=i:5,label=s:}", gopurs_runtime.Apply(__callback_fn_55, __callback_arg_56).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_31_54
		__callback_fn_58 := Get_Main_nativeMap()
		__callback_arg_59 := gopurs_runtime.RecordUpdate2(three_12_15, "flag", gopurs_runtime.Bool(false), "number", gopurs_runtime.Float(2.5))
		_dollar___unused_32_57 := gopurs_runtime.Apply(Call_Main_check("update 3", "{count=i:5,flag=b:false,number=n:2.5}", gopurs_runtime.Apply(__callback_fn_58, __callback_arg_59).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_32_57
		__callback_fn_61 := Get_Main_nativeMap()
		__callback_arg_62 := gopurs_runtime.RecordUpdate1(four_13_17, "values", gopurs_runtime.Array(nil))
		_dollar___unused_33_60 := gopurs_runtime.Apply(Call_Main_check("update 4", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[]}", gopurs_runtime.Apply(__callback_fn_61, __callback_arg_62).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_33_60
		__callback_fn_64 := Get_Main_nativeMap()
		__callback_arg_65 := gopurs_runtime.RecordUpdate1(five_14_19, "flag", gopurs_runtime.Bool(false))
		_dollar___unused_34_63 := gopurs_runtime.Apply(Call_Main_check("update 5", "{child={count=i:2,label=s:nested},count=i:5,flag=b:false,label=s:five,payload=s:opaque}", gopurs_runtime.Apply(__callback_fn_64, __callback_arg_65).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_34_63
		__callback_fn_67 := Get_Main_nativeMap()
		__callback_arg_68 := gopurs_runtime.RecordUpdate2(six_15_21, "label", gopurs_runtime.StrWithCodeUnits("", 0), "number", gopurs_runtime.Float(2.5))
		_dollar___unused_35_66 := gopurs_runtime.Apply(Call_Main_check("update 6", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:,number=n:2.5,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_67, __callback_arg_68).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_35_66
		refRd_st_70 := gopurs_runtime.AsEffectRef(oneRef_4_5)
		refRd_st_70.Mu.Lock()
		refRd_val_70 := refRd_st_70.Val
		refRd_st_70.Mu.Unlock()
		savedOne_36_69 := refRd_val_70
		refRd_st_72 := gopurs_runtime.AsEffectRef(twoRef_5_6)
		refRd_st_72.Mu.Lock()
		refRd_val_72 := refRd_st_72.Val
		refRd_st_72.Mu.Unlock()
		savedTwo_37_71 := refRd_val_72
		refRd_st_74 := gopurs_runtime.AsEffectRef(threeRef_6_7)
		refRd_st_74.Mu.Lock()
		refRd_val_74 := refRd_st_74.Val
		refRd_st_74.Mu.Unlock()
		savedThree_38_73 := refRd_val_74
		refRd_st_76 := gopurs_runtime.AsEffectRef(fourRef_7_8)
		refRd_st_76.Mu.Lock()
		refRd_val_76 := refRd_st_76.Val
		refRd_st_76.Mu.Unlock()
		savedFour_39_75 := refRd_val_76
		refRd_st_78 := gopurs_runtime.AsEffectRef(fiveRef_8_9)
		refRd_st_78.Mu.Lock()
		refRd_val_78 := refRd_st_78.Val
		refRd_st_78.Mu.Unlock()
		savedFive_40_77 := refRd_val_78
		refRd_st_80 := gopurs_runtime.AsEffectRef(sixRef_9_10)
		refRd_st_80.Mu.Lock()
		refRd_val_80 := refRd_st_80.Val
		refRd_st_80.Mu.Unlock()
		savedSix_41_79 := refRd_val_80
		__callback_fn_82 := Get_Main_nativeMap()
		__callback_arg_83 := savedOne_36_69
		_dollar___unused_42_81 := gopurs_runtime.Apply(Call_Main_check("retained 1", "{count=i:5}", gopurs_runtime.Apply(__callback_fn_82, __callback_arg_83).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_42_81
		__callback_fn_85 := Get_Main_nativeMap()
		__callback_arg_86 := savedTwo_37_71
		_dollar___unused_43_84 := gopurs_runtime.Apply(Call_Main_check("retained 2", "{count=i:5,label=s:alpha}", gopurs_runtime.Apply(__callback_fn_85, __callback_arg_86).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_43_84
		__callback_fn_88 := Get_Main_nativeMap()
		__callback_arg_89 := savedThree_38_73
		_dollar___unused_44_87 := gopurs_runtime.Apply(Call_Main_check("retained 3", "{count=i:5,flag=b:true,number=n:-1.25}", gopurs_runtime.Apply(__callback_fn_88, __callback_arg_89).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_44_87
		__callback_fn_91 := Get_Main_nativeMap()
		__callback_arg_92 := savedFour_39_75
		_dollar___unused_45_90 := gopurs_runtime.Apply(Call_Main_check("retained 4", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_91, __callback_arg_92).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_45_90
		__callback_fn_94 := Get_Main_nativeMap()
		__callback_arg_95 := savedFive_40_77
		_dollar___unused_46_93 := gopurs_runtime.Apply(Call_Main_check("retained 5", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:five,payload=s:opaque}", gopurs_runtime.Apply(__callback_fn_94, __callback_arg_95).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_46_93
		__callback_fn_97 := Get_Main_nativeMap()
		__callback_arg_98 := savedSix_41_79
		_dollar___unused_47_96 := gopurs_runtime.Apply(Call_Main_check("retained 6", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:six,number=n:-1.25,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_97, __callback_arg_98).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_47_96
		var __t100 string
		{
			if (gopurs_runtime.RecordGet(three_12_15, "flag").IntVal) != (0) {
				__t100 = "true"
				goto end_branch_100
			}
		}
		{
			__t100 = "false"
		}
	end_branch_100:
		_dollar___unused_48_99 := gopurs_runtime.Apply(Call_Main_check("native field access", "5:true:-1.25:nested:[-3,0,7]", gopurs_runtime.ConcatString3(gopurs_runtime.ConcatString4(gopurs_runtime.ConcatString4(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(three_12_15, "count").IntVal), ":", __t100, ":"), Data_Show_ShowNumberImpl(gopurs_runtime.RecordGet(three_12_15, "number").FloatVal()), ":", gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(four_13_17, "child"), "label").StrVal()), ":", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), gopurs_runtime.RecordGet(four_13_17, "values")).StrVal())), gopurs_runtime.Value{})
		_ = _dollar___unused_48_99
		__callback_fn_102 := Get_Main_nativeMap()
		__callback_arg_103 := gopurs_runtime.RecordUpdate1(four_13_17, "child", gopurs_runtime.RecordUpdate1(gopurs_runtime.RecordGet(four_13_17, "child"), "label", gopurs_runtime.StrWithCodeUnits("changed", 7)))
		_dollar___unused_49_101 := gopurs_runtime.Apply(Call_Main_check("nested update", "{child={count=i:2,label=s:changed},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_102, __callback_arg_103).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_49_101
		__callback_fn_105 := Get_Main_nativeMap()
		__callback_arg_106 := four_13_17
		_dollar___unused_50_104 := gopurs_runtime.Apply(Call_Main_check("nested original", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_105, __callback_arg_106).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_50_104
		trace_51_107 := gopurs_runtime.NewEffectRef(gopurs_runtime.StringArray([]string{}))
		refMod_ref_109 := trace_51_107
		refMod_st_109 := gopurs_runtime.AsEffectRef(refMod_ref_109)
		refMod_st_109.Mu.Lock()
		refMod_cur_109 := refMod_st_109.Val
		refMod_st_109.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_109, gopurs_runtime.StringArray([]string{"before"}))
		refMod_val_109 := gopurs_runtime.Value{}
		_ = refMod_val_109
		refMod_st_109.Mu.Unlock()
		produced_53_110 := gopurs_runtime.Apply(Call_Main_produceFour(trace_51_107, seed_2_2.IntVal), gopurs_runtime.Value{})
		_ = produced_53_110
		refMod_ref_112 := trace_51_107
		refMod_st_112 := gopurs_runtime.AsEffectRef(refMod_ref_112)
		refMod_st_112.Mu.Lock()
		refMod_cur_112 := refMod_st_112.Val
		refMod_st_112.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_112, gopurs_runtime.StringArray([]string{gopurs_runtime.ConcatString("consume:", Call_Main_shapeFour(UnboxRec_Main_742945504(produced_53_110)))}))
		refMod_val_112 := gopurs_runtime.Value{}
		_ = refMod_val_112
		refMod_st_112.Mu.Unlock()
		refMod_ref_114 := trace_51_107
		refMod_st_114 := gopurs_runtime.AsEffectRef(refMod_ref_114)
		refMod_st_114.Mu.Lock()
		refMod_cur_114 := refMod_st_114.Val
		refMod_st_114.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_114, gopurs_runtime.StringArray([]string{"after"}))
		refMod_val_114 := gopurs_runtime.Value{}
		_ = refMod_val_114
		refMod_st_114.Mu.Unlock()
		refRd_st_116 := gopurs_runtime.AsEffectRef(trace_51_107)
		refRd_st_116.Mu.Lock()
		refRd_val_116 := refRd_st_116.Val
		refRd_st_116.Mu.Unlock()
		actualTrace_56_115 := refRd_val_116
		_dollar___unused_57_117 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray1())), BoxRec_Main_1325180814(GRec_Main_1325180814{gopurs_runtime.UnboxStringArray(actualTrace_56_115), []string{"before", "produce", "consume:compact4:child|count|label|values", "after"}}), gopurs_runtime.Value{})
		_ = _dollar___unused_57_117
		_dollar___unused_58_118 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString("effect order: ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), "show"), actualTrace_56_115).StrVal())), gopurs_runtime.Value{})
		_ = _dollar___unused_58_118
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_shapeZero(row_0 struct{}) string {
	__callback_fn_0 := Get_Main_nativeShape()
	__callback_arg_1 := row_0
	return func(__native_callback func(struct{}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1)
		}
		return gopurs_runtime.Apply(__callback_fn_0, func() gopurs_runtime.Value {
			orig := __callback_arg_1
			_ = orig
			return gopurs_runtime.RecordDict0()
		}())
	}(gopurs_runtime.FunctionData[func(struct{}) gopurs_runtime.Value](__callback_fn_0)).StrVal()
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
			return gopurs_runtime.RecordDict1("count", gopurs_runtime.Int(orig.P_count))
		}())
	}(gopurs_runtime.FunctionData[func(GRec_Main_1045884608) gopurs_runtime.Value](__callback_fn_0)).StrVal()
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

func Call_Main_makeFour(count_0 int64) GRec_Main_742945504 {
	return GRec_Main_742945504{GRec_Main_3554445535{int64(2), "nested"}, count_0, "four", []int64{int64(-3), int64(0), int64(7)}}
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
		return BoxRec_Main_742945504(Call_Main_makeFour(count_1))
	})
}

func Call_Main_check(label_0 string, expected_1 string, actual_2 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), BoxRec_Main_220637390(GRec_Main_220637390{actual_2, expected_1}))
		_dollar___unused_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		_ = _dollar___unused_4_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString3(label_0, ": ", actual_2)), gopurs_runtime.Value{})
	})
}

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_1953100407(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[[]string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[[]string])(unsafe.Pointer(in))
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
	clone.P_values = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "values"))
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
		if recordProjection_data.RecordKeys3 != nil && recordProjection_data.RecordKeys3.K0 == "count" && recordProjection_data.RecordKeys3.K1 == "flag" && recordProjection_data.RecordKeys3.K2 == "number" {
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
		if recordProjection_keys != nil && recordProjection_keys.K0 == "count" && recordProjection_keys.K1 == "label" {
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
	clone.P_values = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "values"))
	return clone
}

func BoxRec_Main_1092951475(orig GRec_Main_1092951475) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictInterned([]string{"child", "count", "flag", "label", "number", "values"}, []gopurs_runtime.Value{BoxRec_Main_3554445535(orig.P_child), gopurs_runtime.Int(orig.P_count), gopurs_runtime.Bool(orig.P_flag), gopurs_runtime.Str(orig.P_label), gopurs_runtime.Float(orig.P_number), gopurs_runtime.IntArray(orig.P_values)})
}

func BoxRec_Main_1325180814(orig GRec_Main_1325180814) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.StringArray(orig.P_actual), gopurs_runtime.StringArray(orig.P_expected))
}

func BoxRec_Main_220637390(orig GRec_Main_220637390) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(orig.P_actual), gopurs_runtime.Str(orig.P_expected))
}

func BoxRec_Main_3309132805(orig GRec_Main_3309132805) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict5("child", "count", "flag", "label", "payload", BoxRec_Main_3554445535(orig.P_child), gopurs_runtime.Int(orig.P_count), gopurs_runtime.Bool(orig.P_flag), gopurs_runtime.Str(orig.P_label), orig.P_payload)
}

func BoxRec_Main_3409544659(orig GRec_Main_3409544659) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict3("count", "flag", "number", gopurs_runtime.Int(orig.P_count), gopurs_runtime.Bool(orig.P_flag), gopurs_runtime.Float(orig.P_number))
}

func BoxRec_Main_3554445535(orig GRec_Main_3554445535) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("count", "label", gopurs_runtime.Int(orig.P_count), gopurs_runtime.Str(orig.P_label))
}

func BoxRec_Main_742945504(orig GRec_Main_742945504) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict4("child", "count", "label", "values", BoxRec_Main_3554445535(orig.P_child), gopurs_runtime.Int(orig.P_count), gopurs_runtime.Str(orig.P_label), gopurs_runtime.IntArray(orig.P_values))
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
