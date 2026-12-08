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

func Get_Main_negate() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_negate(a_0_box.IntVal))
	})
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatArray()
}

var cache_Main_pure gopurs_runtime.Value
var once_Main_pure sync.Once

func Get_Main_pure() gopurs_runtime.Value {
	once_Main_pure.Do(func() {
		cache_Main_pure = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1
	})
	return cache_Main_pure
}

var cache_Main_discard1 gopurs_runtime.Value
var once_Main_discard1 sync.Once

func Get_Main_discard1() gopurs_runtime.Value {
	once_Main_discard1.Do(func() {
		cache_Main_discard1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard1
}

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__1066131861()
}

func Get_Main_append1() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatString()
}

var cache_Main_bind gopurs_runtime.Value
var once_Main_bind sync.Once

func Get_Main_bind() gopurs_runtime.Value {
	once_Main_bind.Do(func() {
		cache_Main_bind = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind
}

var cache_Main_bind1 gopurs_runtime.Value
var once_Main_bind1 sync.Once

func Get_Main_bind1() gopurs_runtime.Value {
	once_Main_bind1.Do(func() {
		cache_Main_bind1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind1
}

var cache_Main_bind2 gopurs_runtime.Value
var once_Main_bind2 sync.Once

func Get_Main_bind2() gopurs_runtime.Value {
	once_Main_bind2.Do(func() {
		cache_Main_bind2 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind2
}

var cache_Main_bind3 gopurs_runtime.Value
var once_Main_bind3 sync.Once

func Get_Main_bind3() gopurs_runtime.Value {
	once_Main_bind3.Do(func() {
		cache_Main_bind3 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind3
}

var cache_Main_bind4 gopurs_runtime.Value
var once_Main_bind4 sync.Once

func Get_Main_bind4() gopurs_runtime.Value {
	once_Main_bind4.Do(func() {
		cache_Main_bind4 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind4
}

func Get_Main_negate1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_negate1(a_0_box.FloatVal()))
	})
}

var cache_Main_bind5 gopurs_runtime.Value
var once_Main_bind5 sync.Once

func Get_Main_bind5() gopurs_runtime.Value {
	once_Main_bind5.Do(func() {
		cache_Main_bind5 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind5
}

var cache_Main_bind6 gopurs_runtime.Value
var once_Main_bind6 sync.Once

func Get_Main_bind6() gopurs_runtime.Value {
	once_Main_bind6.Do(func() {
		cache_Main_bind6 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind6
}

var cache_Main_bind7 gopurs_runtime.Value
var once_Main_bind7 sync.Once

func Get_Main_bind7() gopurs_runtime.Value {
	once_Main_bind7.Do(func() {
		cache_Main_bind7 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind7
}

var cache_Main_bind8 gopurs_runtime.Value
var once_Main_bind8 sync.Once

func Get_Main_bind8() gopurs_runtime.Value {
	once_Main_bind8.Do(func() {
		cache_Main_bind8 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind8
}

var cache_Main_bind9 gopurs_runtime.Value
var once_Main_bind9 sync.Once

func Get_Main_bind9() gopurs_runtime.Value {
	once_Main_bind9.Do(func() {
		cache_Main_bind9 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind9
}

var cache_Main_bind10 gopurs_runtime.Value
var once_Main_bind10 sync.Once

func Get_Main_bind10() gopurs_runtime.Value {
	once_Main_bind10.Do(func() {
		cache_Main_bind10 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind10
}

var cache_Main_bind11 gopurs_runtime.Value
var once_Main_bind11 sync.Once

func Get_Main_bind11() gopurs_runtime.Value {
	once_Main_bind11.Do(func() {
		cache_Main_bind11 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind11
}

var cache_Main_bind12 gopurs_runtime.Value
var once_Main_bind12 sync.Once

func Get_Main_bind12() gopurs_runtime.Value {
	once_Main_bind12.Do(func() {
		cache_Main_bind12 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind12
}

var cache_Main_bind13 gopurs_runtime.Value
var once_Main_bind13 sync.Once

func Get_Main_bind13() gopurs_runtime.Value {
	once_Main_bind13.Do(func() {
		cache_Main_bind13 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind13
}

func Get_Main_show() gopurs_runtime.Value {
	return Get_Data_Show_showIntImpl()
}

var cache_Main_show1 gopurs_runtime.Value
var once_Main_show1 sync.Once

func Get_Main_show1() gopurs_runtime.Value {
	once_Main_show1.Do(func() {
		cache_Main_show1 = Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())).V0
	})
	return cache_Main_show1
}

func Get_Main_show2() gopurs_runtime.Value {
	return Get_Data_Show_showNumberImpl()
}

var cache_Main_show3 gopurs_runtime.Value
var once_Main_show3 sync.Once

func Get_Main_show3() gopurs_runtime.Value {
	once_Main_show3.Do(func() {
		cache_Main_show3 = gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())
	})
	return cache_Main_show3
}

var cache_Main_bind14 gopurs_runtime.Value
var once_Main_bind14 sync.Once

func Get_Main_bind14() gopurs_runtime.Value {
	once_Main_bind14.Do(func() {
		cache_Main_bind14 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind14
}

var cache_Main_bind15 gopurs_runtime.Value
var once_Main_bind15 sync.Once

func Get_Main_bind15() gopurs_runtime.Value {
	once_Main_bind15.Do(func() {
		cache_Main_bind15 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind15
}

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1953100407_1386611502((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())})))}
	})
	return cache_Main_showArray
}

func Get_Main_assertEqual1() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__921217196()
}

var cache_Main_show4 gopurs_runtime.Value
var once_Main_show4 sync.Once

func Get_Main_show4() gopurs_runtime.Value {
	once_Main_show4.Do(func() {
		cache_Main_show4 = gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())
	})
	return cache_Main_show4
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
		_dollar___unused_16_22 := gopurs_runtime.Apply(Call_Main_check("shape 0", "compact0:", Call_Main_shapeZero(struct{}{})), gopurs_runtime.Value{})
		_ = _dollar___unused_16_22
		_dollar___unused_17_23 := gopurs_runtime.Apply(Call_Main_check("shape 1", "compact1:count", Call_Main_shapeOne(func() struct {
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
		_ = _dollar___unused_17_23
		_dollar___unused_18_24 := gopurs_runtime.Apply(Call_Main_check("shape 2", "compact2:count|label", Call_Main_shapeTwo(UnboxRec_Main_3554445535(two_11_12))), gopurs_runtime.Value{})
		_ = _dollar___unused_18_24
		_dollar___unused_19_25 := gopurs_runtime.Apply(Call_Main_check("shape 3", "compact3:count|flag|number", Call_Main_shapeThree(UnboxRec_Main_3409544659(three_12_14))), gopurs_runtime.Value{})
		_ = _dollar___unused_19_25
		_dollar___unused_20_26 := gopurs_runtime.Apply(Call_Main_check("shape 4", "compact4:child|count|label|values", Call_Main_shapeFour(UnboxRec_Main_742945504(four_13_16))), gopurs_runtime.Value{})
		_ = _dollar___unused_20_26
		_dollar___unused_21_27 := gopurs_runtime.Apply(Call_Main_check("shape 5", "compact5:child|count|flag|label|payload", Call_Main_shapeFive(UnboxRec_Main_3309132805(five_14_18))), gopurs_runtime.Value{})
		_ = _dollar___unused_21_27
		_dollar___unused_22_28 := gopurs_runtime.Apply(Call_Main_check("shape 6", "generic6:child|count|flag|label|number|values", Call_Main_shapeSix(UnboxRec_Main_1092951475(six_15_20))), gopurs_runtime.Value{})
		_ = _dollar___unused_22_28
		__callback_fn_30 := Get_Main_nativeMap()
		__callback_arg_31 := struct{}{}
		_dollar___unused_23_29 := gopurs_runtime.Apply(Call_Main_check("map 0", "{}", func(__native_callback func(struct{}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_31)
			}
			return gopurs_runtime.Apply(__callback_fn_30, func() gopurs_runtime.Value {
				orig := __callback_arg_31
				_ = orig
				return gopurs_runtime.RecordDict0()
			}())
		}(gopurs_runtime.FunctionData[func(struct{}) gopurs_runtime.Value](__callback_fn_30)).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_23_29
		__callback_fn_33 := Get_Main_nativeMap()
		__callback_arg_34 := one_10_10
		_dollar___unused_24_32 := gopurs_runtime.Apply(Call_Main_check("map 1", "{count=i:5}", gopurs_runtime.Apply(__callback_fn_33, __callback_arg_34).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_24_32
		__callback_fn_36 := Get_Main_nativeMap()
		__callback_arg_37 := two_11_12
		_dollar___unused_25_35 := gopurs_runtime.Apply(Call_Main_check("map 2", "{count=i:5,label=s:alpha}", gopurs_runtime.Apply(__callback_fn_36, __callback_arg_37).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_25_35
		__callback_fn_39 := Get_Main_nativeMap()
		__callback_arg_40 := three_12_14
		_dollar___unused_26_38 := gopurs_runtime.Apply(Call_Main_check("map 3", "{count=i:5,flag=b:true,number=n:-1.25}", gopurs_runtime.Apply(__callback_fn_39, __callback_arg_40).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_26_38
		__callback_fn_42 := Get_Main_nativeMap()
		__callback_arg_43 := four_13_16
		_dollar___unused_27_41 := gopurs_runtime.Apply(Call_Main_check("map 4", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_42, __callback_arg_43).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_27_41
		__callback_fn_45 := Get_Main_nativeMap()
		__callback_arg_46 := five_14_18
		_dollar___unused_28_44 := gopurs_runtime.Apply(Call_Main_check("map 5", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:five,payload=s:opaque}", gopurs_runtime.Apply(__callback_fn_45, __callback_arg_46).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_28_44
		__callback_fn_48 := Get_Main_nativeMap()
		__callback_arg_49 := six_15_20
		_dollar___unused_29_47 := gopurs_runtime.Apply(Call_Main_check("map 6", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:six,number=n:-1.25,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_48, __callback_arg_49).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_29_47
		__callback_fn_51 := Get_Main_nativeMap()
		__callback_arg_52 := gopurs_runtime.RecordUpdate1(one_10_10, "count", gopurs_runtime.Int(int64(-7)))
		_dollar___unused_30_50 := gopurs_runtime.Apply(Call_Main_check("update 1", "{count=i:-7}", gopurs_runtime.Apply(__callback_fn_51, __callback_arg_52).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_30_50
		__callback_fn_54 := Get_Main_nativeMap()
		__callback_arg_55 := gopurs_runtime.RecordUpdate1(two_11_12, "label", gopurs_runtime.StrWithCodeUnits("", 0))
		_dollar___unused_31_53 := gopurs_runtime.Apply(Call_Main_check("update 2", "{count=i:5,label=s:}", gopurs_runtime.Apply(__callback_fn_54, __callback_arg_55).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_31_53
		__callback_fn_57 := Get_Main_nativeMap()
		__callback_arg_58 := gopurs_runtime.RecordUpdate2(three_12_14, "flag", gopurs_runtime.Bool(false), "number", gopurs_runtime.Float(2.5))
		_dollar___unused_32_56 := gopurs_runtime.Apply(Call_Main_check("update 3", "{count=i:5,flag=b:false,number=n:2.5}", gopurs_runtime.Apply(__callback_fn_57, __callback_arg_58).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_32_56
		__callback_fn_60 := Get_Main_nativeMap()
		__callback_arg_61 := gopurs_runtime.RecordUpdate1(four_13_16, "values", gopurs_runtime.Array(nil))
		_dollar___unused_33_59 := gopurs_runtime.Apply(Call_Main_check("update 4", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[]}", gopurs_runtime.Apply(__callback_fn_60, __callback_arg_61).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_33_59
		__callback_fn_63 := Get_Main_nativeMap()
		__callback_arg_64 := gopurs_runtime.RecordUpdate1(five_14_18, "flag", gopurs_runtime.Bool(false))
		_dollar___unused_34_62 := gopurs_runtime.Apply(Call_Main_check("update 5", "{child={count=i:2,label=s:nested},count=i:5,flag=b:false,label=s:five,payload=s:opaque}", gopurs_runtime.Apply(__callback_fn_63, __callback_arg_64).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_34_62
		__callback_fn_66 := Get_Main_nativeMap()
		__callback_arg_67 := gopurs_runtime.RecordUpdate2(six_15_20, "label", gopurs_runtime.StrWithCodeUnits("", 0), "number", gopurs_runtime.Float(2.5))
		_dollar___unused_35_65 := gopurs_runtime.Apply(Call_Main_check("update 6", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:,number=n:2.5,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_66, __callback_arg_67).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_35_65
		refRd_st_69 := gopurs_runtime.AsEffectRef(oneRef_4_4)
		refRd_st_69.Mu.Lock()
		refRd_val_69 := refRd_st_69.Val
		refRd_st_69.Mu.Unlock()
		savedOne_36_68 := refRd_val_69
		refRd_st_71 := gopurs_runtime.AsEffectRef(twoRef_5_5)
		refRd_st_71.Mu.Lock()
		refRd_val_71 := refRd_st_71.Val
		refRd_st_71.Mu.Unlock()
		savedTwo_37_70 := refRd_val_71
		refRd_st_73 := gopurs_runtime.AsEffectRef(threeRef_6_6)
		refRd_st_73.Mu.Lock()
		refRd_val_73 := refRd_st_73.Val
		refRd_st_73.Mu.Unlock()
		savedThree_38_72 := refRd_val_73
		refRd_st_75 := gopurs_runtime.AsEffectRef(fourRef_7_7)
		refRd_st_75.Mu.Lock()
		refRd_val_75 := refRd_st_75.Val
		refRd_st_75.Mu.Unlock()
		savedFour_39_74 := refRd_val_75
		refRd_st_77 := gopurs_runtime.AsEffectRef(fiveRef_8_8)
		refRd_st_77.Mu.Lock()
		refRd_val_77 := refRd_st_77.Val
		refRd_st_77.Mu.Unlock()
		savedFive_40_76 := refRd_val_77
		refRd_st_79 := gopurs_runtime.AsEffectRef(sixRef_9_9)
		refRd_st_79.Mu.Lock()
		refRd_val_79 := refRd_st_79.Val
		refRd_st_79.Mu.Unlock()
		savedSix_41_78 := refRd_val_79
		__callback_fn_81 := Get_Main_nativeMap()
		__callback_arg_82 := savedOne_36_68
		_dollar___unused_42_80 := gopurs_runtime.Apply(Call_Main_check("retained 1", "{count=i:5}", gopurs_runtime.Apply(__callback_fn_81, __callback_arg_82).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_42_80
		__callback_fn_84 := Get_Main_nativeMap()
		__callback_arg_85 := savedTwo_37_70
		_dollar___unused_43_83 := gopurs_runtime.Apply(Call_Main_check("retained 2", "{count=i:5,label=s:alpha}", gopurs_runtime.Apply(__callback_fn_84, __callback_arg_85).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_43_83
		__callback_fn_87 := Get_Main_nativeMap()
		__callback_arg_88 := savedThree_38_72
		_dollar___unused_44_86 := gopurs_runtime.Apply(Call_Main_check("retained 3", "{count=i:5,flag=b:true,number=n:-1.25}", gopurs_runtime.Apply(__callback_fn_87, __callback_arg_88).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_44_86
		__callback_fn_90 := Get_Main_nativeMap()
		__callback_arg_91 := savedFour_39_74
		_dollar___unused_45_89 := gopurs_runtime.Apply(Call_Main_check("retained 4", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_90, __callback_arg_91).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_45_89
		__callback_fn_93 := Get_Main_nativeMap()
		__callback_arg_94 := savedFive_40_76
		_dollar___unused_46_92 := gopurs_runtime.Apply(Call_Main_check("retained 5", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:five,payload=s:opaque}", gopurs_runtime.Apply(__callback_fn_93, __callback_arg_94).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_46_92
		__callback_fn_96 := Get_Main_nativeMap()
		__callback_arg_97 := savedSix_41_78
		_dollar___unused_47_95 := gopurs_runtime.Apply(Call_Main_check("retained 6", "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:six,number=n:-1.25,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_96, __callback_arg_97).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_47_95
		var __t99 string
		{
			if (gopurs_runtime.RecordGet(three_12_14, "flag").IntVal) != (0) {
				__t99 = gopurs_runtime.ConcatString3(gopurs_runtime.ConcatString4("true:", Data_Show_ShowNumberImpl(gopurs_runtime.RecordGet(three_12_14, "number").FloatVal()), ":", gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(four_13_16, "child"), "label").StrVal()), ":", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.RecordGet(four_13_16, "values")).StrVal())
				goto end_branch_99
			}
		}
		{
			__t99 = gopurs_runtime.ConcatString3(gopurs_runtime.ConcatString4("false:", Data_Show_ShowNumberImpl(gopurs_runtime.RecordGet(three_12_14, "number").FloatVal()), ":", gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(four_13_16, "child"), "label").StrVal()), ":", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.RecordGet(four_13_16, "values")).StrVal())
		}
	end_branch_99:
		_dollar___unused_48_98 := gopurs_runtime.Apply(Call_Main_check("native field access", "5:true:-1.25:nested:[-3,0,7]", gopurs_runtime.ConcatString3(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(three_12_14, "count").IntVal), ":", __t99)), gopurs_runtime.Value{})
		_ = _dollar___unused_48_98
		__callback_fn_101 := Get_Main_nativeMap()
		__callback_arg_102 := gopurs_runtime.RecordUpdate1(four_13_16, "child", gopurs_runtime.RecordUpdate1(gopurs_runtime.RecordGet(four_13_16, "child"), "label", gopurs_runtime.StrWithCodeUnits("changed", 7)))
		_dollar___unused_49_100 := gopurs_runtime.Apply(Call_Main_check("nested update", "{child={count=i:2,label=s:changed},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_101, __callback_arg_102).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_49_100
		__callback_fn_104 := Get_Main_nativeMap()
		__callback_arg_105 := four_13_16
		_dollar___unused_50_103 := gopurs_runtime.Apply(Call_Main_check("nested original", "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}", gopurs_runtime.Apply(__callback_fn_104, __callback_arg_105).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_50_103
		trace_51_106 := gopurs_runtime.NewEffectRef(gopurs_runtime.StringArray([]string{}))
		refMod_ref_108 := trace_51_106
		refMod_st_108 := gopurs_runtime.AsEffectRef(refMod_ref_108)
		refMod_st_108.Mu.Lock()
		refMod_cur_108 := refMod_st_108.Val
		refMod_st_108.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_108, gopurs_runtime.StringArray([]string{"before"}))
		refMod_val_108 := gopurs_runtime.Value{}
		_ = refMod_val_108
		refMod_st_108.Mu.Unlock()
		produced_53_109 := gopurs_runtime.Apply(Call_Main_produceFour(trace_51_106, seed_2_1.IntVal), gopurs_runtime.Value{})
		_ = produced_53_109
		refMod_ref_111 := trace_51_106
		refMod_st_111 := gopurs_runtime.AsEffectRef(refMod_ref_111)
		refMod_st_111.Mu.Lock()
		refMod_cur_111 := refMod_st_111.Val
		refMod_st_111.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_111, gopurs_runtime.StringArray([]string{gopurs_runtime.ConcatString("consume:", Call_Main_shapeFour(UnboxRec_Main_742945504(produced_53_109)))}))
		refMod_val_111 := gopurs_runtime.Value{}
		_ = refMod_val_111
		refMod_st_111.Mu.Unlock()
		refMod_ref_113 := trace_51_106
		refMod_st_113 := gopurs_runtime.AsEffectRef(refMod_ref_113)
		refMod_st_113.Mu.Lock()
		refMod_cur_113 := refMod_st_113.Val
		refMod_st_113.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_113, gopurs_runtime.StringArray([]string{"after"}))
		refMod_val_113 := gopurs_runtime.Value{}
		_ = refMod_val_113
		refMod_st_113.Mu.Unlock()
		refRd_st_115 := gopurs_runtime.AsEffectRef(trace_51_106)
		refRd_st_115.Mu.Lock()
		refRd_val_115 := refRd_st_115.Val
		refRd_st_115.Mu.Unlock()
		actualTrace_56_114 := refRd_val_115
		_dollar___unused_57_116 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1268761764(Rebox_Main_1386611502_1953100407(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), "", struct {
			P_actual   []string
			P_expected []string
		}{gopurs_runtime.BorrowStringArray(actualTrace_56_114), []string{"before", "produce", "consume:compact4:child|count|label|values", "after"}}), gopurs_runtime.Value{})
		_ = _dollar___unused_57_116
		_dollar___unused_58_117 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString("effect order: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actualTrace_56_114).StrVal())), gopurs_runtime.Value{})
		_ = _dollar___unused_58_117
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_negate(a_0 int64) int64 {
	return gopurs_runtime.IntNegate(a_0)
}

func Call_Main_negate1(a_0 float64) float64 {
	return -(a_0)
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
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_count))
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
		_dollar___unused_3_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___895398247(Rebox_Main_1386611502_1514099793(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), "", struct {
			P_actual   string
			P_expected string
		}{actual_2, expected_1}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_0
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString3(label_0, ": ", actual_2)), gopurs_runtime.Value{})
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

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_1953100407(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[[]string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[[]string])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func Rebox_Main_1953100407_1386611502(in *Constructor_Data_Show_Show[[]string]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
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
