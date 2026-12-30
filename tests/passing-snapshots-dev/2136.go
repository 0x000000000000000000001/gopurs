package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

//go:noinline
func Get_Main_check1() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(label_0_box gopurs_runtime.Value, op_1_box gopurs_runtime.Value, value_2_box gopurs_runtime.Value, expected_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check1(label_0_box.StrVal(), func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(op_1_box), value_2_box.IntVal, expected_3_box.IntVal)
	})
}

func Get_Main_check2() gopurs_runtime.Value {
	return gopurs_runtime.Func5(func(label_0_box gopurs_runtime.Value, op_1_box gopurs_runtime.Value, left_2_box gopurs_runtime.Value, right_3_box gopurs_runtime.Value, expected_4_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check2(label_0_box.StrVal(), op_1_box, left_2_box.IntVal, right_3_box.IntVal, expected_4_box.IntVal)
	})
}

var cache_Main_foldedAdd gopurs_runtime.Value
var once_Main_foldedAdd sync.Once

func Get_Main_foldedAdd() gopurs_runtime.Value {
	once_Main_foldedAdd.Do(func() {
		cache_Main_foldedAdd = gopurs_runtime.Int(gopurs_runtime.IntAdd(int64(2147483647), int64(1)))
	})
	return cache_Main_foldedAdd
}

var cache_Main_foldedMultiply gopurs_runtime.Value
var once_Main_foldedMultiply sync.Once

func Get_Main_foldedMultiply() gopurs_runtime.Value {
	once_Main_foldedMultiply.Do(func() {
		cache_Main_foldedMultiply = gopurs_runtime.Int(gopurs_runtime.IntMul(int64(2147483647), int64(2147483647)))
	})
	return cache_Main_foldedMultiply
}

var cache_Main_foldedSubtract gopurs_runtime.Value
var once_Main_foldedSubtract sync.Once

func Get_Main_foldedSubtract() gopurs_runtime.Value {
	once_Main_foldedSubtract.Do(func() {
		cache_Main_foldedSubtract = gopurs_runtime.Int(gopurs_runtime.IntSub(int64(-2147483648), int64(1)))
	})
	return cache_Main_foldedSubtract
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("2136: negating bottom does not exceed top", 41), gopurs_runtime.Bool(((gopurs_runtime.IntNegate(Get_Data_Bounded_bottomInt().IntVal)) > (Get_Data_Bounded_topInt().IntVal)) != (true)))
		_unused9_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused9_1_1
		_unused15_2_2 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("folded negation wraps", 21), gopurs_runtime.Bool((int64(-2147483648)) == (Get_Data_Bounded_bottomInt().IntVal)), gopurs_runtime.Value{})
		_ = _unused15_2_2
		_unused21_3_3 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("folded addition wraps", 21), gopurs_runtime.Bool((Get_Main_foldedAdd().IntVal) == (Get_Data_Bounded_bottomInt().IntVal)), gopurs_runtime.Value{})
		_ = _unused21_3_3
		_unused27_4_4 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("folded subtraction wraps", 24), gopurs_runtime.Bool((Get_Main_foldedSubtract().IntVal) == (Get_Data_Bounded_topInt().IntVal)), gopurs_runtime.Value{})
		_ = _unused27_4_4
		_unused32_5_5 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("multiplication follows the JS Number then Int conversion", 56), gopurs_runtime.Bool((Get_Main_foldedMultiply().IntVal) == (int64(0))), gopurs_runtime.Value{})
		_ = _unused32_5_5
		_unused37_6_6 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("folded shift masks the count", 28), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused37_6_6
		ref_7_8 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(Get_Data_Bounded_bottomInt().IntVal))
		refRd_st_10 := gopurs_runtime.AsEffectRef(ref_7_8)
		refRd_st_10.Mu.Lock()
		refRd_val_10 := refRd_st_10.Val
		refRd_st_10.Mu.Unlock()
		a_8_9 := refRd_val_10
		_unused44_7_7 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("runtime negation of bottom", 26), gopurs_runtime.Bool((gopurs_runtime.IntNegate(a_8_9.IntVal)) == (Get_Data_Bounded_bottomInt().IntVal)), gopurs_runtime.Value{})
		_ = _unused44_7_7
		ref_8_12 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(Get_Data_Bounded_topInt().IntVal))
		refRd_st_14 := gopurs_runtime.AsEffectRef(ref_8_12)
		refRd_st_14.Mu.Lock()
		refRd_val_14 := refRd_st_14.Val
		refRd_st_14.Mu.Unlock()
		a_9_13 := refRd_val_14
		_unused50_8_11 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("runtime negation of top", 23), gopurs_runtime.Bool((gopurs_runtime.IntNegate(a_9_13.IntVal)) == (int64(-2147483647))), gopurs_runtime.Value{})
		_ = _unused50_8_11
		__inlEff_label_0_16 := "runtime complement"
		__inlEff_op_1_17 := func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(Get_Data_Int_Bits_complement())
		__inlEff_value_2_18 := Get_Data_Bounded_bottomInt().IntVal
		__inlEff_expected_3_19 := Get_Data_Bounded_topInt().IntVal
		ref_5_20 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_value_2_18))
		refRd_st_22 := gopurs_runtime.AsEffectRef(ref_5_20)
		refRd_st_22.Mu.Lock()
		refRd_val_22 := refRd_st_22.Val
		refRd_st_22.Mu.Unlock()
		a_6_21 := refRd_val_22
		_unused56_9_15 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(__inlEff_label_0_16), gopurs_runtime.Bool((__inlEff_op_1_17(a_6_21.IntVal)) == (__inlEff_expected_3_19)), gopurs_runtime.Value{})
		_ = _unused56_9_15
		__inlEff_label_0_24 := "runtime addition"
		__inlEff_op_1_25 := Get_Data_Semiring_intAdd()
		__inlEff_left_2_26 := Get_Data_Bounded_topInt().IntVal
		__inlEff_right_3_27 := int64(1)
		__inlEff_expected_4_28 := Get_Data_Bounded_bottomInt().IntVal
		leftRef_6_29 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_26))
		rightRef_7_30 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_27))
		refRd_st_32 := gopurs_runtime.AsEffectRef(leftRef_6_29)
		refRd_st_32.Mu.Lock()
		refRd_val_32 := refRd_st_32.Val
		refRd_st_32.Mu.Unlock()
		a_8_31 := refRd_val_32
		refRd_st_34 := gopurs_runtime.AsEffectRef(rightRef_7_30)
		refRd_st_34.Mu.Lock()
		refRd_val_34 := refRd_st_34.Val
		refRd_st_34.Mu.Unlock()
		b_9_33 := refRd_val_34
		_unused63_10_23 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(__inlEff_label_0_24), gopurs_runtime.Bool((gopurs_runtime.Apply2(__inlEff_op_1_25, gopurs_runtime.Int(a_8_31.IntVal), gopurs_runtime.Int(b_9_33.IntVal)).IntVal) == (__inlEff_expected_4_28)), gopurs_runtime.Value{})
		_ = _unused63_10_23
		__inlEff_label_0_36 := "runtime subtraction"
		__inlEff_op_1_37 := Get_Data_Ring_intSub()
		__inlEff_left_2_38 := Get_Data_Bounded_bottomInt().IntVal
		__inlEff_right_3_39 := int64(1)
		__inlEff_expected_4_40 := Get_Data_Bounded_topInt().IntVal
		leftRef_6_41 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_38))
		rightRef_7_42 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_39))
		refRd_st_44 := gopurs_runtime.AsEffectRef(leftRef_6_41)
		refRd_st_44.Mu.Lock()
		refRd_val_44 := refRd_st_44.Val
		refRd_st_44.Mu.Unlock()
		a_8_43 := refRd_val_44
		refRd_st_46 := gopurs_runtime.AsEffectRef(rightRef_7_42)
		refRd_st_46.Mu.Lock()
		refRd_val_46 := refRd_st_46.Val
		refRd_st_46.Mu.Unlock()
		b_9_45 := refRd_val_46
		_unused70_11_35 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(__inlEff_label_0_36), gopurs_runtime.Bool((gopurs_runtime.Apply2(__inlEff_op_1_37, gopurs_runtime.Int(a_8_43.IntVal), gopurs_runtime.Int(b_9_45.IntVal)).IntVal) == (__inlEff_expected_4_40)), gopurs_runtime.Value{})
		_ = _unused70_11_35
		__inlEff_label_0_48 := "runtime multiplication"
		__inlEff_op_1_49 := Get_Data_Semiring_intMul()
		__inlEff_left_2_50 := Get_Data_Bounded_topInt().IntVal
		__inlEff_right_3_51 := int64(2)
		__inlEff_expected_4_52 := int64(-2)
		leftRef_6_53 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_50))
		rightRef_7_54 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_51))
		refRd_st_56 := gopurs_runtime.AsEffectRef(leftRef_6_53)
		refRd_st_56.Mu.Lock()
		refRd_val_56 := refRd_st_56.Val
		refRd_st_56.Mu.Unlock()
		a_8_55 := refRd_val_56
		refRd_st_58 := gopurs_runtime.AsEffectRef(rightRef_7_54)
		refRd_st_58.Mu.Lock()
		refRd_val_58 := refRd_st_58.Val
		refRd_st_58.Mu.Unlock()
		b_9_57 := refRd_val_58
		_unused76_12_47 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(__inlEff_label_0_48), gopurs_runtime.Bool((gopurs_runtime.Apply2(__inlEff_op_1_49, gopurs_runtime.Int(a_8_55.IntVal), gopurs_runtime.Int(b_9_57.IntVal)).IntVal) == (__inlEff_expected_4_52)), gopurs_runtime.Value{})
		_ = _unused76_12_47
		__inlEff_label_0_60 := "runtime multiplication with Number rounding"
		__inlEff_op_1_61 := Get_Data_Semiring_intMul()
		__inlEff_left_2_62 := Get_Data_Bounded_topInt().IntVal
		__inlEff_right_3_63 := Get_Data_Bounded_topInt().IntVal
		__inlEff_expected_4_64 := int64(0)
		leftRef_6_65 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_62))
		rightRef_7_66 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_63))
		refRd_st_68 := gopurs_runtime.AsEffectRef(leftRef_6_65)
		refRd_st_68.Mu.Lock()
		refRd_val_68 := refRd_st_68.Val
		refRd_st_68.Mu.Unlock()
		a_8_67 := refRd_val_68
		refRd_st_70 := gopurs_runtime.AsEffectRef(rightRef_7_66)
		refRd_st_70.Mu.Lock()
		refRd_val_70 := refRd_st_70.Val
		refRd_st_70.Mu.Unlock()
		b_9_69 := refRd_val_70
		_unused83_13_59 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(__inlEff_label_0_60), gopurs_runtime.Bool((gopurs_runtime.Apply2(__inlEff_op_1_61, gopurs_runtime.Int(a_8_67.IntVal), gopurs_runtime.Int(b_9_69.IntVal)).IntVal) == (__inlEff_expected_4_64)), gopurs_runtime.Value{})
		_ = _unused83_13_59
		__inlEff_label_0_72 := "runtime shift overflow"
		__inlEff_op_1_73 := Get_Data_Int_Bits_shl()
		__inlEff_left_2_74 := int64(1)
		__inlEff_right_3_75 := int64(31)
		__inlEff_expected_4_76 := Get_Data_Bounded_bottomInt().IntVal
		leftRef_6_77 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_74))
		rightRef_7_78 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_75))
		refRd_st_80 := gopurs_runtime.AsEffectRef(leftRef_6_77)
		refRd_st_80.Mu.Lock()
		refRd_val_80 := refRd_st_80.Val
		refRd_st_80.Mu.Unlock()
		a_8_79 := refRd_val_80
		refRd_st_82 := gopurs_runtime.AsEffectRef(rightRef_7_78)
		refRd_st_82.Mu.Lock()
		refRd_val_82 := refRd_st_82.Val
		refRd_st_82.Mu.Unlock()
		b_9_81 := refRd_val_82
		_unused88_14_71 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(__inlEff_label_0_72), gopurs_runtime.Bool((gopurs_runtime.Apply2(__inlEff_op_1_73, gopurs_runtime.Int(a_8_79.IntVal), gopurs_runtime.Int(b_9_81.IntVal)).IntVal) == (__inlEff_expected_4_76)), gopurs_runtime.Value{})
		_ = _unused88_14_71
		__inlEff_label_0_84 := "runtime shift count 32"
		__inlEff_op_1_85 := Get_Data_Int_Bits_shl()
		__inlEff_left_2_86 := int64(1)
		__inlEff_right_3_87 := int64(32)
		__inlEff_expected_4_88 := int64(1)
		leftRef_6_89 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_86))
		rightRef_7_90 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_87))
		refRd_st_92 := gopurs_runtime.AsEffectRef(leftRef_6_89)
		refRd_st_92.Mu.Lock()
		refRd_val_92 := refRd_st_92.Val
		refRd_st_92.Mu.Unlock()
		a_8_91 := refRd_val_92
		refRd_st_94 := gopurs_runtime.AsEffectRef(rightRef_7_90)
		refRd_st_94.Mu.Lock()
		refRd_val_94 := refRd_st_94.Val
		refRd_st_94.Mu.Unlock()
		b_9_93 := refRd_val_94
		_unused92_15_83 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(__inlEff_label_0_84), gopurs_runtime.Bool((gopurs_runtime.Apply2(__inlEff_op_1_85, gopurs_runtime.Int(a_8_91.IntVal), gopurs_runtime.Int(b_9_93.IntVal)).IntVal) == (__inlEff_expected_4_88)), gopurs_runtime.Value{})
		_ = _unused92_15_83
		__inlEff_label_0_96 := "runtime negative shift count"
		__inlEff_op_1_97 := Get_Data_Int_Bits_shl()
		__inlEff_left_2_98 := int64(1)
		__inlEff_right_3_99 := int64(-1)
		__inlEff_expected_4_100 := Get_Data_Bounded_bottomInt().IntVal
		leftRef_6_101 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_98))
		rightRef_7_102 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_99))
		refRd_st_104 := gopurs_runtime.AsEffectRef(leftRef_6_101)
		refRd_st_104.Mu.Lock()
		refRd_val_104 := refRd_st_104.Val
		refRd_st_104.Mu.Unlock()
		a_8_103 := refRd_val_104
		refRd_st_106 := gopurs_runtime.AsEffectRef(rightRef_7_102)
		refRd_st_106.Mu.Lock()
		refRd_val_106 := refRd_st_106.Val
		refRd_st_106.Mu.Unlock()
		b_9_105 := refRd_val_106
		_unused97_16_95 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(__inlEff_label_0_96), gopurs_runtime.Bool((gopurs_runtime.Apply2(__inlEff_op_1_97, gopurs_runtime.Int(a_8_103.IntVal), gopurs_runtime.Int(b_9_105.IntVal)).IntVal) == (__inlEff_expected_4_100)), gopurs_runtime.Value{})
		_ = _unused97_16_95
		__inlEff_label_0_108 := "runtime arithmetic shift"
		__inlEff_op_1_109 := Get_Data_Int_Bits_shr()
		__inlEff_left_2_110 := Get_Data_Bounded_bottomInt().IntVal
		__inlEff_right_3_111 := int64(32)
		__inlEff_expected_4_112 := Get_Data_Bounded_bottomInt().IntVal
		leftRef_6_113 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_110))
		rightRef_7_114 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_111))
		refRd_st_116 := gopurs_runtime.AsEffectRef(leftRef_6_113)
		refRd_st_116.Mu.Lock()
		refRd_val_116 := refRd_st_116.Val
		refRd_st_116.Mu.Unlock()
		a_8_115 := refRd_val_116
		refRd_st_118 := gopurs_runtime.AsEffectRef(rightRef_7_114)
		refRd_st_118.Mu.Lock()
		refRd_val_118 := refRd_st_118.Val
		refRd_st_118.Mu.Unlock()
		b_9_117 := refRd_val_118
		_unused103_17_107 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(__inlEff_label_0_108), gopurs_runtime.Bool((gopurs_runtime.Apply2(__inlEff_op_1_109, gopurs_runtime.Int(a_8_115.IntVal), gopurs_runtime.Int(b_9_117.IntVal)).IntVal) == (__inlEff_expected_4_112)), gopurs_runtime.Value{})
		_ = _unused103_17_107
		__inlEff_label_0_120 := "runtime unsigned shift"
		__inlEff_op_1_121 := Get_Data_Int_Bits_zshr()
		__inlEff_left_2_122 := Get_Data_Bounded_bottomInt().IntVal
		__inlEff_right_3_123 := int64(1)
		__inlEff_expected_4_124 := int64(1073741824)
		leftRef_6_125 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_122))
		rightRef_7_126 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_123))
		refRd_st_128 := gopurs_runtime.AsEffectRef(leftRef_6_125)
		refRd_st_128.Mu.Lock()
		refRd_val_128 := refRd_st_128.Val
		refRd_st_128.Mu.Unlock()
		a_8_127 := refRd_val_128
		refRd_st_130 := gopurs_runtime.AsEffectRef(rightRef_7_126)
		refRd_st_130.Mu.Lock()
		refRd_val_130 := refRd_st_130.Val
		refRd_st_130.Mu.Unlock()
		b_9_129 := refRd_val_130
		_unused108_18_119 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(__inlEff_label_0_120), gopurs_runtime.Bool((gopurs_runtime.Apply2(__inlEff_op_1_121, gopurs_runtime.Int(a_8_127.IntVal), gopurs_runtime.Int(b_9_129.IntVal)).IntVal) == (__inlEff_expected_4_124)), gopurs_runtime.Value{})
		_ = _unused108_18_119
		__inlEff_label_0_132 := "runtime unsigned shift with count 0"
		__inlEff_op_1_133 := Get_Data_Int_Bits_zshr()
		__inlEff_left_2_134 := int64(-8)
		__inlEff_right_3_135 := int64(0)
		__inlEff_expected_4_136 := int64(-8)
		leftRef_6_137 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_134))
		rightRef_7_138 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_135))
		refRd_st_140 := gopurs_runtime.AsEffectRef(leftRef_6_137)
		refRd_st_140.Mu.Lock()
		refRd_val_140 := refRd_st_140.Val
		refRd_st_140.Mu.Unlock()
		a_8_139 := refRd_val_140
		refRd_st_142 := gopurs_runtime.AsEffectRef(rightRef_7_138)
		refRd_st_142.Mu.Lock()
		refRd_val_142 := refRd_st_142.Val
		refRd_st_142.Mu.Unlock()
		b_9_141 := refRd_val_142
		_unused112_19_131 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(__inlEff_label_0_132), gopurs_runtime.Bool((gopurs_runtime.Apply2(__inlEff_op_1_133, gopurs_runtime.Int(a_8_139.IntVal), gopurs_runtime.Int(b_9_141.IntVal)).IntVal) == (__inlEff_expected_4_136)), gopurs_runtime.Value{})
		_ = _unused112_19_131
		__inlEff_label_0_144 := "runtime unsigned shift with count 32"
		__inlEff_op_1_145 := Get_Data_Int_Bits_zshr()
		__inlEff_left_2_146 := Get_Data_Bounded_bottomInt().IntVal
		__inlEff_right_3_147 := int64(32)
		__inlEff_expected_4_148 := Get_Data_Bounded_bottomInt().IntVal
		leftRef_6_149 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_146))
		rightRef_7_150 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_147))
		refRd_st_152 := gopurs_runtime.AsEffectRef(leftRef_6_149)
		refRd_st_152.Mu.Lock()
		refRd_val_152 := refRd_st_152.Val
		refRd_st_152.Mu.Unlock()
		a_8_151 := refRd_val_152
		refRd_st_154 := gopurs_runtime.AsEffectRef(rightRef_7_150)
		refRd_st_154.Mu.Lock()
		refRd_val_154 := refRd_st_154.Val
		refRd_st_154.Mu.Unlock()
		b_9_153 := refRd_val_154
		_unused118_20_143 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(__inlEff_label_0_144), gopurs_runtime.Bool((gopurs_runtime.Apply2(__inlEff_op_1_145, gopurs_runtime.Int(a_8_151.IntVal), gopurs_runtime.Int(b_9_153.IntVal)).IntVal) == (__inlEff_expected_4_148)), gopurs_runtime.Value{})
		_ = _unused118_20_143
		__inlEff_label_0_156 := "runtime unsigned shift with count -32"
		__inlEff_op_1_157 := Get_Data_Int_Bits_zshr()
		__inlEff_left_2_158 := int64(-8)
		__inlEff_right_3_159 := int64(-32)
		__inlEff_expected_4_160 := int64(-8)
		leftRef_6_161 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_158))
		rightRef_7_162 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_159))
		refRd_st_164 := gopurs_runtime.AsEffectRef(leftRef_6_161)
		refRd_st_164.Mu.Lock()
		refRd_val_164 := refRd_st_164.Val
		refRd_st_164.Mu.Unlock()
		a_8_163 := refRd_val_164
		refRd_st_166 := gopurs_runtime.AsEffectRef(rightRef_7_162)
		refRd_st_166.Mu.Lock()
		refRd_val_166 := refRd_st_166.Val
		refRd_st_166.Mu.Unlock()
		b_9_165 := refRd_val_166
		_unused122_21_155 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(__inlEff_label_0_156), gopurs_runtime.Bool((gopurs_runtime.Apply2(__inlEff_op_1_157, gopurs_runtime.Int(a_8_163.IntVal), gopurs_runtime.Int(b_9_165.IntVal)).IntVal) == (__inlEff_expected_4_160)), gopurs_runtime.Value{})
		_ = _unused122_21_155
		divLeftRef_22_167 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(Get_Data_Bounded_bottomInt().IntVal))
		divRightRef_23_168 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(-1)))
		refRd_st_170 := gopurs_runtime.AsEffectRef(divLeftRef_22_167)
		refRd_st_170.Mu.Lock()
		refRd_val_170 := refRd_st_170.Val
		refRd_st_170.Mu.Unlock()
		divLeft_24_169 := refRd_val_170
		refRd_st_172 := gopurs_runtime.AsEffectRef(divRightRef_23_168)
		refRd_st_172.Mu.Lock()
		refRd_val_172 := refRd_st_172.Val
		refRd_st_172.Mu.Unlock()
		divRight_25_171 := refRd_val_172
		_unused146_26_173 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("runtime Euclidean division boundary", 35), gopurs_runtime.Bool((Data_Show_ShowIntImpl(gopurs_runtime.IntDiv(divLeft_24_169.IntVal, divRight_25_171.IntVal))) == ("2147483648")), gopurs_runtime.Value{})
		_ = _unused146_26_173
		__inlEff_label_0_175 := "runtime modulo boundary"
		__inlEff_op_1_176 := Get_Data_EuclideanRing_intMod()
		__inlEff_left_2_177 := Get_Data_Bounded_bottomInt().IntVal
		__inlEff_right_3_178 := Get_Data_Bounded_topInt().IntVal
		__inlEff_expected_4_179 := int64(2147483646)
		leftRef_6_180 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_177))
		rightRef_7_181 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_178))
		refRd_st_183 := gopurs_runtime.AsEffectRef(leftRef_6_180)
		refRd_st_183.Mu.Lock()
		refRd_val_183 := refRd_st_183.Val
		refRd_st_183.Mu.Unlock()
		a_8_182 := refRd_val_183
		refRd_st_185 := gopurs_runtime.AsEffectRef(rightRef_7_181)
		refRd_st_185.Mu.Lock()
		refRd_val_185 := refRd_st_185.Val
		refRd_st_185.Mu.Unlock()
		b_9_184 := refRd_val_185
		_unused153_27_174 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(__inlEff_label_0_175), gopurs_runtime.Bool((gopurs_runtime.Apply2(__inlEff_op_1_176, gopurs_runtime.Int(a_8_182.IntVal), gopurs_runtime.Int(b_9_184.IntVal)).IntVal) == (__inlEff_expected_4_179)), gopurs_runtime.Value{})
		_ = _unused153_27_174
		__ffi_effect_arg_187 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_187)
	})
}

func Exec_Main_check1(label_0 string, op_1 func(int64) int64, value_2 int64, expected_3 int64) gopurs_runtime.Value {
	ref_5_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(value_2))
	refRd_st_2 := gopurs_runtime.AsEffectRef(ref_5_0)
	refRd_st_2.Mu.Lock()
	refRd_val_2 := refRd_st_2.Val
	refRd_st_2.Mu.Unlock()
	a_6_1 := refRd_val_2
	return gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(label_0), gopurs_runtime.Bool((op_1(a_6_1.IntVal)) == (expected_3)), gopurs_runtime.Value{})
}

func Call_Main_check1(label_0 string, op_1 func(int64) int64, value_2 int64, expected_3 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_check1(label_0, op_1, value_2, expected_3)
	})
}

func Exec_Main_check2(label_0 string, op_1 gopurs_runtime.Value, left_2 int64, right_3 int64, expected_4 int64) gopurs_runtime.Value {
	leftRef_6_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(left_2))
	rightRef_7_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(right_3))
	refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_6_0)
	refRd_st_3.Mu.Lock()
	refRd_val_3 := refRd_st_3.Val
	refRd_st_3.Mu.Unlock()
	a_8_2 := refRd_val_3
	refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_7_1)
	refRd_st_5.Mu.Lock()
	refRd_val_5 := refRd_st_5.Val
	refRd_st_5.Mu.Unlock()
	b_9_4 := refRd_val_5
	return gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(label_0), gopurs_runtime.Bool((gopurs_runtime.Apply2(op_1, gopurs_runtime.Int(a_8_2.IntVal), gopurs_runtime.Int(b_9_4.IntVal)).IntVal) == (expected_4)), gopurs_runtime.Value{})
}

func Call_Main_check2(label_0 string, op_1 gopurs_runtime.Value, left_2 int64, right_3 int64, expected_4 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_check2(label_0, op_1, left_2, right_3, expected_4)
	})
}
