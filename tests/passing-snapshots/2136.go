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

var cache_Main_foldedAdd gopurs_runtime.Value = gopurs_runtime.Int(int64(-2147483648))

func Get_Main_foldedAdd() gopurs_runtime.Value {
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

var cache_Main_foldedSubtract gopurs_runtime.Value = gopurs_runtime.Int(int64(2147483647))

func Get_Main_foldedSubtract() gopurs_runtime.Value {
	return cache_Main_foldedSubtract
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "2136: negating bottom does not exceed top"
		__ffi_effect_arg_2 := ((gopurs_runtime.IntNegate(Get_Data_Bounded_bottomInt().IntVal)) > (Get_Data_Bounded_topInt().IntVal)) != (true)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_1, __ffi_effect_arg_2)
		__ffi_effect_arg_4 := "folded negation wraps"
		__ffi_effect_arg_5 := (int64(-2147483648)) == (Get_Data_Bounded_bottomInt().IntVal)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_4, __ffi_effect_arg_5)
		__ffi_effect_arg_7 := "folded addition wraps"
		__ffi_effect_arg_8 := (Get_Main_foldedAdd().IntVal) == (Get_Data_Bounded_bottomInt().IntVal)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_7, __ffi_effect_arg_8)
		__ffi_effect_arg_10 := "folded subtraction wraps"
		__ffi_effect_arg_11 := (Get_Main_foldedSubtract().IntVal) == (Get_Data_Bounded_topInt().IntVal)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_10, __ffi_effect_arg_11)
		__ffi_effect_arg_13 := "multiplication follows the JS Number then Int conversion"
		__ffi_effect_arg_14 := (Get_Main_foldedMultiply().IntVal) == (int64(0))
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_13, __ffi_effect_arg_14)
		__ffi_effect_arg_16 := "folded shift masks the count"
		__ffi_effect_arg_17 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_16, __ffi_effect_arg_17)
		ref_7_19 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(Get_Data_Bounded_bottomInt().IntVal))
		refRd_st_21 := gopurs_runtime.AsEffectRef(ref_7_19)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		a_8_20 := refRd_val_21
		__ffi_effect_arg_23 := "runtime negation of bottom"
		__ffi_effect_arg_24 := (gopurs_runtime.IntNegate(a_8_20.IntVal)) == (Get_Data_Bounded_bottomInt().IntVal)
		_unused44_7_18 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_23, __ffi_effect_arg_24)
		_ = _unused44_7_18
		ref_8_26 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(Get_Data_Bounded_topInt().IntVal))
		refRd_st_28 := gopurs_runtime.AsEffectRef(ref_8_26)
		refRd_st_28.Mu.Lock()
		refRd_val_28 := refRd_st_28.Val
		refRd_st_28.Mu.Unlock()
		a_9_27 := refRd_val_28
		__ffi_effect_arg_30 := "runtime negation of top"
		__ffi_effect_arg_31 := (gopurs_runtime.IntNegate(a_9_27.IntVal)) == (int64(-2147483647))
		_unused50_8_25 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_30, __ffi_effect_arg_31)
		_ = _unused50_8_25
		__inlEff_label_0_33 := "runtime complement"
		__inlEff_op_1_34 := func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(Get_Data_Int_Bits_complement())
		__inlEff_value_2_35 := Get_Data_Bounded_bottomInt().IntVal
		__inlEff_expected_3_36 := Get_Data_Bounded_topInt().IntVal
		ref_5_37 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_value_2_35))
		refRd_st_39 := gopurs_runtime.AsEffectRef(ref_5_37)
		refRd_st_39.Mu.Lock()
		refRd_val_39 := refRd_st_39.Val
		refRd_st_39.Mu.Unlock()
		a_6_38 := refRd_val_39
		__ffi_effect_arg_41 := __inlEff_label_0_33
		__ffi_effect_arg_42 := (__inlEff_op_1_34(a_6_38.IntVal)) == (__inlEff_expected_3_36)
		_unused56_9_32 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_41, __ffi_effect_arg_42)
		_ = _unused56_9_32
		__inlEff_label_0_44 := "runtime addition"
		__inlEff_op_1_45 := Get_Data_Semiring_intAdd()
		__inlEff_left_2_46 := Get_Data_Bounded_topInt().IntVal
		__inlEff_right_3_47 := int64(1)
		__inlEff_expected_4_48 := Get_Data_Bounded_bottomInt().IntVal
		leftRef_6_49 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_46))
		rightRef_7_50 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_47))
		refRd_st_52 := gopurs_runtime.AsEffectRef(leftRef_6_49)
		refRd_st_52.Mu.Lock()
		refRd_val_52 := refRd_st_52.Val
		refRd_st_52.Mu.Unlock()
		a_8_51 := refRd_val_52
		refRd_st_54 := gopurs_runtime.AsEffectRef(rightRef_7_50)
		refRd_st_54.Mu.Lock()
		refRd_val_54 := refRd_st_54.Val
		refRd_st_54.Mu.Unlock()
		b_9_53 := refRd_val_54
		__ffi_effect_arg_56 := __inlEff_label_0_44
		__ffi_effect_arg_57 := (gopurs_runtime.Apply2(__inlEff_op_1_45, gopurs_runtime.Int(a_8_51.IntVal), gopurs_runtime.Int(b_9_53.IntVal)).IntVal) == (__inlEff_expected_4_48)
		_unused63_10_43 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_56, __ffi_effect_arg_57)
		_ = _unused63_10_43
		__inlEff_label_0_59 := "runtime subtraction"
		__inlEff_op_1_60 := Get_Data_Ring_intSub()
		__inlEff_left_2_61 := Get_Data_Bounded_bottomInt().IntVal
		__inlEff_right_3_62 := int64(1)
		__inlEff_expected_4_63 := Get_Data_Bounded_topInt().IntVal
		leftRef_6_64 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_61))
		rightRef_7_65 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_62))
		refRd_st_67 := gopurs_runtime.AsEffectRef(leftRef_6_64)
		refRd_st_67.Mu.Lock()
		refRd_val_67 := refRd_st_67.Val
		refRd_st_67.Mu.Unlock()
		a_8_66 := refRd_val_67
		refRd_st_69 := gopurs_runtime.AsEffectRef(rightRef_7_65)
		refRd_st_69.Mu.Lock()
		refRd_val_69 := refRd_st_69.Val
		refRd_st_69.Mu.Unlock()
		b_9_68 := refRd_val_69
		__ffi_effect_arg_71 := __inlEff_label_0_59
		__ffi_effect_arg_72 := (gopurs_runtime.Apply2(__inlEff_op_1_60, gopurs_runtime.Int(a_8_66.IntVal), gopurs_runtime.Int(b_9_68.IntVal)).IntVal) == (__inlEff_expected_4_63)
		_unused70_11_58 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_71, __ffi_effect_arg_72)
		_ = _unused70_11_58
		__inlEff_label_0_74 := "runtime multiplication"
		__inlEff_op_1_75 := Get_Data_Semiring_intMul()
		__inlEff_left_2_76 := Get_Data_Bounded_topInt().IntVal
		__inlEff_right_3_77 := int64(2)
		__inlEff_expected_4_78 := int64(-2)
		leftRef_6_79 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_76))
		rightRef_7_80 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_77))
		refRd_st_82 := gopurs_runtime.AsEffectRef(leftRef_6_79)
		refRd_st_82.Mu.Lock()
		refRd_val_82 := refRd_st_82.Val
		refRd_st_82.Mu.Unlock()
		a_8_81 := refRd_val_82
		refRd_st_84 := gopurs_runtime.AsEffectRef(rightRef_7_80)
		refRd_st_84.Mu.Lock()
		refRd_val_84 := refRd_st_84.Val
		refRd_st_84.Mu.Unlock()
		b_9_83 := refRd_val_84
		__ffi_effect_arg_86 := __inlEff_label_0_74
		__ffi_effect_arg_87 := (gopurs_runtime.Apply2(__inlEff_op_1_75, gopurs_runtime.Int(a_8_81.IntVal), gopurs_runtime.Int(b_9_83.IntVal)).IntVal) == (__inlEff_expected_4_78)
		_unused76_12_73 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_86, __ffi_effect_arg_87)
		_ = _unused76_12_73
		__inlEff_label_0_89 := "runtime multiplication with Number rounding"
		__inlEff_op_1_90 := Get_Data_Semiring_intMul()
		__inlEff_left_2_91 := Get_Data_Bounded_topInt().IntVal
		__inlEff_right_3_92 := Get_Data_Bounded_topInt().IntVal
		__inlEff_expected_4_93 := int64(0)
		leftRef_6_94 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_91))
		rightRef_7_95 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_92))
		refRd_st_97 := gopurs_runtime.AsEffectRef(leftRef_6_94)
		refRd_st_97.Mu.Lock()
		refRd_val_97 := refRd_st_97.Val
		refRd_st_97.Mu.Unlock()
		a_8_96 := refRd_val_97
		refRd_st_99 := gopurs_runtime.AsEffectRef(rightRef_7_95)
		refRd_st_99.Mu.Lock()
		refRd_val_99 := refRd_st_99.Val
		refRd_st_99.Mu.Unlock()
		b_9_98 := refRd_val_99
		__ffi_effect_arg_101 := __inlEff_label_0_89
		__ffi_effect_arg_102 := (gopurs_runtime.Apply2(__inlEff_op_1_90, gopurs_runtime.Int(a_8_96.IntVal), gopurs_runtime.Int(b_9_98.IntVal)).IntVal) == (__inlEff_expected_4_93)
		_unused83_13_88 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_101, __ffi_effect_arg_102)
		_ = _unused83_13_88
		__inlEff_label_0_104 := "runtime shift overflow"
		__inlEff_op_1_105 := Get_Data_Int_Bits_shl()
		__inlEff_left_2_106 := int64(1)
		__inlEff_right_3_107 := int64(31)
		__inlEff_expected_4_108 := Get_Data_Bounded_bottomInt().IntVal
		leftRef_6_109 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_106))
		rightRef_7_110 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_107))
		refRd_st_112 := gopurs_runtime.AsEffectRef(leftRef_6_109)
		refRd_st_112.Mu.Lock()
		refRd_val_112 := refRd_st_112.Val
		refRd_st_112.Mu.Unlock()
		a_8_111 := refRd_val_112
		refRd_st_114 := gopurs_runtime.AsEffectRef(rightRef_7_110)
		refRd_st_114.Mu.Lock()
		refRd_val_114 := refRd_st_114.Val
		refRd_st_114.Mu.Unlock()
		b_9_113 := refRd_val_114
		__ffi_effect_arg_116 := __inlEff_label_0_104
		__ffi_effect_arg_117 := (gopurs_runtime.Apply2(__inlEff_op_1_105, gopurs_runtime.Int(a_8_111.IntVal), gopurs_runtime.Int(b_9_113.IntVal)).IntVal) == (__inlEff_expected_4_108)
		_unused88_14_103 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_116, __ffi_effect_arg_117)
		_ = _unused88_14_103
		__inlEff_label_0_119 := "runtime shift count 32"
		__inlEff_op_1_120 := Get_Data_Int_Bits_shl()
		__inlEff_left_2_121 := int64(1)
		__inlEff_right_3_122 := int64(32)
		__inlEff_expected_4_123 := int64(1)
		leftRef_6_124 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_121))
		rightRef_7_125 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_122))
		refRd_st_127 := gopurs_runtime.AsEffectRef(leftRef_6_124)
		refRd_st_127.Mu.Lock()
		refRd_val_127 := refRd_st_127.Val
		refRd_st_127.Mu.Unlock()
		a_8_126 := refRd_val_127
		refRd_st_129 := gopurs_runtime.AsEffectRef(rightRef_7_125)
		refRd_st_129.Mu.Lock()
		refRd_val_129 := refRd_st_129.Val
		refRd_st_129.Mu.Unlock()
		b_9_128 := refRd_val_129
		__ffi_effect_arg_131 := __inlEff_label_0_119
		__ffi_effect_arg_132 := (gopurs_runtime.Apply2(__inlEff_op_1_120, gopurs_runtime.Int(a_8_126.IntVal), gopurs_runtime.Int(b_9_128.IntVal)).IntVal) == (__inlEff_expected_4_123)
		_unused92_15_118 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_131, __ffi_effect_arg_132)
		_ = _unused92_15_118
		__inlEff_label_0_134 := "runtime negative shift count"
		__inlEff_op_1_135 := Get_Data_Int_Bits_shl()
		__inlEff_left_2_136 := int64(1)
		__inlEff_right_3_137 := int64(-1)
		__inlEff_expected_4_138 := Get_Data_Bounded_bottomInt().IntVal
		leftRef_6_139 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_136))
		rightRef_7_140 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_137))
		refRd_st_142 := gopurs_runtime.AsEffectRef(leftRef_6_139)
		refRd_st_142.Mu.Lock()
		refRd_val_142 := refRd_st_142.Val
		refRd_st_142.Mu.Unlock()
		a_8_141 := refRd_val_142
		refRd_st_144 := gopurs_runtime.AsEffectRef(rightRef_7_140)
		refRd_st_144.Mu.Lock()
		refRd_val_144 := refRd_st_144.Val
		refRd_st_144.Mu.Unlock()
		b_9_143 := refRd_val_144
		__ffi_effect_arg_146 := __inlEff_label_0_134
		__ffi_effect_arg_147 := (gopurs_runtime.Apply2(__inlEff_op_1_135, gopurs_runtime.Int(a_8_141.IntVal), gopurs_runtime.Int(b_9_143.IntVal)).IntVal) == (__inlEff_expected_4_138)
		_unused97_16_133 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_146, __ffi_effect_arg_147)
		_ = _unused97_16_133
		__inlEff_label_0_149 := "runtime arithmetic shift"
		__inlEff_op_1_150 := Get_Data_Int_Bits_shr()
		__inlEff_left_2_151 := Get_Data_Bounded_bottomInt().IntVal
		__inlEff_right_3_152 := int64(32)
		__inlEff_expected_4_153 := Get_Data_Bounded_bottomInt().IntVal
		leftRef_6_154 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_151))
		rightRef_7_155 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_152))
		refRd_st_157 := gopurs_runtime.AsEffectRef(leftRef_6_154)
		refRd_st_157.Mu.Lock()
		refRd_val_157 := refRd_st_157.Val
		refRd_st_157.Mu.Unlock()
		a_8_156 := refRd_val_157
		refRd_st_159 := gopurs_runtime.AsEffectRef(rightRef_7_155)
		refRd_st_159.Mu.Lock()
		refRd_val_159 := refRd_st_159.Val
		refRd_st_159.Mu.Unlock()
		b_9_158 := refRd_val_159
		__ffi_effect_arg_161 := __inlEff_label_0_149
		__ffi_effect_arg_162 := (gopurs_runtime.Apply2(__inlEff_op_1_150, gopurs_runtime.Int(a_8_156.IntVal), gopurs_runtime.Int(b_9_158.IntVal)).IntVal) == (__inlEff_expected_4_153)
		_unused103_17_148 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_161, __ffi_effect_arg_162)
		_ = _unused103_17_148
		__inlEff_label_0_164 := "runtime unsigned shift"
		__inlEff_op_1_165 := Get_Data_Int_Bits_zshr()
		__inlEff_left_2_166 := Get_Data_Bounded_bottomInt().IntVal
		__inlEff_right_3_167 := int64(1)
		__inlEff_expected_4_168 := int64(1073741824)
		leftRef_6_169 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_166))
		rightRef_7_170 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_167))
		refRd_st_172 := gopurs_runtime.AsEffectRef(leftRef_6_169)
		refRd_st_172.Mu.Lock()
		refRd_val_172 := refRd_st_172.Val
		refRd_st_172.Mu.Unlock()
		a_8_171 := refRd_val_172
		refRd_st_174 := gopurs_runtime.AsEffectRef(rightRef_7_170)
		refRd_st_174.Mu.Lock()
		refRd_val_174 := refRd_st_174.Val
		refRd_st_174.Mu.Unlock()
		b_9_173 := refRd_val_174
		__ffi_effect_arg_176 := __inlEff_label_0_164
		__ffi_effect_arg_177 := (gopurs_runtime.Apply2(__inlEff_op_1_165, gopurs_runtime.Int(a_8_171.IntVal), gopurs_runtime.Int(b_9_173.IntVal)).IntVal) == (__inlEff_expected_4_168)
		_unused108_18_163 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_176, __ffi_effect_arg_177)
		_ = _unused108_18_163
		__inlEff_label_0_179 := "runtime unsigned shift with count 0"
		__inlEff_op_1_180 := Get_Data_Int_Bits_zshr()
		__inlEff_left_2_181 := int64(-8)
		__inlEff_right_3_182 := int64(0)
		__inlEff_expected_4_183 := int64(-8)
		leftRef_6_184 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_181))
		rightRef_7_185 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_182))
		refRd_st_187 := gopurs_runtime.AsEffectRef(leftRef_6_184)
		refRd_st_187.Mu.Lock()
		refRd_val_187 := refRd_st_187.Val
		refRd_st_187.Mu.Unlock()
		a_8_186 := refRd_val_187
		refRd_st_189 := gopurs_runtime.AsEffectRef(rightRef_7_185)
		refRd_st_189.Mu.Lock()
		refRd_val_189 := refRd_st_189.Val
		refRd_st_189.Mu.Unlock()
		b_9_188 := refRd_val_189
		__ffi_effect_arg_191 := __inlEff_label_0_179
		__ffi_effect_arg_192 := (gopurs_runtime.Apply2(__inlEff_op_1_180, gopurs_runtime.Int(a_8_186.IntVal), gopurs_runtime.Int(b_9_188.IntVal)).IntVal) == (__inlEff_expected_4_183)
		_unused112_19_178 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_191, __ffi_effect_arg_192)
		_ = _unused112_19_178
		__inlEff_label_0_194 := "runtime unsigned shift with count 32"
		__inlEff_op_1_195 := Get_Data_Int_Bits_zshr()
		__inlEff_left_2_196 := Get_Data_Bounded_bottomInt().IntVal
		__inlEff_right_3_197 := int64(32)
		__inlEff_expected_4_198 := Get_Data_Bounded_bottomInt().IntVal
		leftRef_6_199 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_196))
		rightRef_7_200 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_197))
		refRd_st_202 := gopurs_runtime.AsEffectRef(leftRef_6_199)
		refRd_st_202.Mu.Lock()
		refRd_val_202 := refRd_st_202.Val
		refRd_st_202.Mu.Unlock()
		a_8_201 := refRd_val_202
		refRd_st_204 := gopurs_runtime.AsEffectRef(rightRef_7_200)
		refRd_st_204.Mu.Lock()
		refRd_val_204 := refRd_st_204.Val
		refRd_st_204.Mu.Unlock()
		b_9_203 := refRd_val_204
		__ffi_effect_arg_206 := __inlEff_label_0_194
		__ffi_effect_arg_207 := (gopurs_runtime.Apply2(__inlEff_op_1_195, gopurs_runtime.Int(a_8_201.IntVal), gopurs_runtime.Int(b_9_203.IntVal)).IntVal) == (__inlEff_expected_4_198)
		_unused118_20_193 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_206, __ffi_effect_arg_207)
		_ = _unused118_20_193
		__inlEff_label_0_209 := "runtime unsigned shift with count -32"
		__inlEff_op_1_210 := Get_Data_Int_Bits_zshr()
		__inlEff_left_2_211 := int64(-8)
		__inlEff_right_3_212 := int64(-32)
		__inlEff_expected_4_213 := int64(-8)
		leftRef_6_214 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_211))
		rightRef_7_215 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_212))
		refRd_st_217 := gopurs_runtime.AsEffectRef(leftRef_6_214)
		refRd_st_217.Mu.Lock()
		refRd_val_217 := refRd_st_217.Val
		refRd_st_217.Mu.Unlock()
		a_8_216 := refRd_val_217
		refRd_st_219 := gopurs_runtime.AsEffectRef(rightRef_7_215)
		refRd_st_219.Mu.Lock()
		refRd_val_219 := refRd_st_219.Val
		refRd_st_219.Mu.Unlock()
		b_9_218 := refRd_val_219
		__ffi_effect_arg_221 := __inlEff_label_0_209
		__ffi_effect_arg_222 := (gopurs_runtime.Apply2(__inlEff_op_1_210, gopurs_runtime.Int(a_8_216.IntVal), gopurs_runtime.Int(b_9_218.IntVal)).IntVal) == (__inlEff_expected_4_213)
		_unused122_21_208 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_221, __ffi_effect_arg_222)
		_ = _unused122_21_208
		divLeftRef_22_223 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(Get_Data_Bounded_bottomInt().IntVal))
		divRightRef_23_224 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(-1)))
		refRd_st_226 := gopurs_runtime.AsEffectRef(divLeftRef_22_223)
		refRd_st_226.Mu.Lock()
		refRd_val_226 := refRd_st_226.Val
		refRd_st_226.Mu.Unlock()
		divLeft_24_225 := refRd_val_226
		refRd_st_228 := gopurs_runtime.AsEffectRef(divRightRef_23_224)
		refRd_st_228.Mu.Lock()
		refRd_val_228 := refRd_st_228.Val
		refRd_st_228.Mu.Unlock()
		divRight_25_227 := refRd_val_228
		__ffi_effect_arg_230 := "runtime Euclidean division boundary"
		__ffi_effect_arg_231 := (Data_Show_ShowIntImpl(gopurs_runtime.IntDiv(divLeft_24_225.IntVal, divRight_25_227.IntVal))) == ("2147483648")
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_230, __ffi_effect_arg_231)
		__inlEff_label_0_233 := "runtime modulo boundary"
		__inlEff_op_1_234 := Get_Data_EuclideanRing_intMod()
		__inlEff_left_2_235 := Get_Data_Bounded_bottomInt().IntVal
		__inlEff_right_3_236 := Get_Data_Bounded_topInt().IntVal
		__inlEff_expected_4_237 := int64(2147483646)
		leftRef_6_238 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_left_2_235))
		rightRef_7_239 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_right_3_236))
		refRd_st_241 := gopurs_runtime.AsEffectRef(leftRef_6_238)
		refRd_st_241.Mu.Lock()
		refRd_val_241 := refRd_st_241.Val
		refRd_st_241.Mu.Unlock()
		a_8_240 := refRd_val_241
		refRd_st_243 := gopurs_runtime.AsEffectRef(rightRef_7_239)
		refRd_st_243.Mu.Lock()
		refRd_val_243 := refRd_st_243.Val
		refRd_st_243.Mu.Unlock()
		b_9_242 := refRd_val_243
		__ffi_effect_arg_245 := __inlEff_label_0_233
		__ffi_effect_arg_246 := (gopurs_runtime.Apply2(__inlEff_op_1_234, gopurs_runtime.Int(a_8_240.IntVal), gopurs_runtime.Int(b_9_242.IntVal)).IntVal) == (__inlEff_expected_4_237)
		_unused153_27_232 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_245, __ffi_effect_arg_246)
		_ = _unused153_27_232
		__ffi_effect_arg_248 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_248)
	})
}

func Exec_Main_check1(label_0 string, op_1 func(int64) int64, value_2 int64, expected_3 int64) gopurs_runtime.Value {
	ref_5_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(value_2))
	refRd_st_2 := gopurs_runtime.AsEffectRef(ref_5_0)
	refRd_st_2.Mu.Lock()
	refRd_val_2 := refRd_st_2.Val
	refRd_st_2.Mu.Unlock()
	a_6_1 := refRd_val_2
	__ffi_effect_arg_4 := label_0
	__ffi_effect_arg_5 := (op_1(a_6_1.IntVal)) == (expected_3)
	return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_4, __ffi_effect_arg_5)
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
	__ffi_effect_arg_7 := label_0
	__ffi_effect_arg_8 := (gopurs_runtime.Apply2(op_1, gopurs_runtime.Int(a_8_2.IntVal), gopurs_runtime.Int(b_9_4.IntVal)).IntVal) == (expected_4)
	return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_7, __ffi_effect_arg_8)
}

func Call_Main_check2(label_0 string, op_1 gopurs_runtime.Value, left_2 int64, right_3 int64, expected_4 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_check2(label_0, op_1, left_2, right_3, expected_4)
	})
}
