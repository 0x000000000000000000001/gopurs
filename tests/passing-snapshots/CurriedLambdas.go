package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_220637390 = struct {
	P_actual   string
	P_expected string
}

type GRec_Main_2360408558 = struct {
	P_actual   GRec_Main_2487333797
	P_expected GRec_Main_2487333797
}

type GRec_Main_2487333797 = struct {
	P_left  int64
	P_right int64
}

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

func Get_Main_mul() gopurs_runtime.Value {
	return Get_Data_Semiring_intMul()
}

var cache_Main_pure gopurs_runtime.Value
var once_Main_pure sync.Once

func Get_Main_pure() gopurs_runtime.Value {
	once_Main_pure.Do(func() {
		cache_Main_pure = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1
	})
	return cache_Main_pure
}

func Get_Main_sub() gopurs_runtime.Value {
	return Get_Data_Ring_intSub()
}

var cache_Main_bind gopurs_runtime.Value
var once_Main_bind sync.Once

func Get_Main_bind() gopurs_runtime.Value {
	once_Main_bind.Do(func() {
		cache_Main_bind = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind
}

func Get_Main_eq() gopurs_runtime.Value {
	return Get_Data_Eq_eqIntImpl()
}

var cache_Main_bind1 gopurs_runtime.Value
var once_Main_bind1 sync.Once

func Get_Main_bind1() gopurs_runtime.Value {
	once_Main_bind1.Do(func() {
		cache_Main_bind1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind1
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

var cache_Main_pure1 gopurs_runtime.Value
var once_Main_pure1 sync.Once

func Get_Main_pure1() gopurs_runtime.Value {
	once_Main_pure1.Do(func() {
		cache_Main_pure1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1
	})
	return cache_Main_pure1
}

func Get_Main_lessThan() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_lessThan(a1_0_box.IntVal, a2_1_box.IntVal))
	})
}

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2867988789()
}

var cache_Main_discard1 gopurs_runtime.Value
var once_Main_discard1 sync.Once

func Get_Main_discard1() gopurs_runtime.Value {
	once_Main_discard1.Do(func() {
		cache_Main_discard1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard1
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

var cache_Main_discard2 gopurs_runtime.Value
var once_Main_discard2 sync.Once

func Get_Main_discard2() gopurs_runtime.Value {
	once_Main_discard2.Do(func() {
		cache_Main_discard2 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard2
}

func Get_Main_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatString()
}

func Get_Main_show() gopurs_runtime.Value {
	return Get_Data_Show_showIntImpl()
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

func Get_Main_assertEqual1() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__1066131861()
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

var cache_Main_bind16 gopurs_runtime.Value
var once_Main_bind16 sync.Once

func Get_Main_bind16() gopurs_runtime.Value {
	once_Main_bind16.Do(func() {
		cache_Main_bind16 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind16
}

var cache_Main_bind17 gopurs_runtime.Value
var once_Main_bind17 sync.Once

func Get_Main_bind17() gopurs_runtime.Value {
	once_Main_bind17.Do(func() {
		cache_Main_bind17 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind17
}

func Get_Main_negate() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_negate(a_0_box.IntVal))
	})
}

var cache_Main_bind18 gopurs_runtime.Value
var once_Main_bind18 sync.Once

func Get_Main_bind18() gopurs_runtime.Value {
	once_Main_bind18.Do(func() {
		cache_Main_bind18 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind18
}

var cache_Main_bind19 gopurs_runtime.Value
var once_Main_bind19 sync.Once

func Get_Main_bind19() gopurs_runtime.Value {
	once_Main_bind19.Do(func() {
		cache_Main_bind19 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind19
}

var cache_Main_bind20 gopurs_runtime.Value
var once_Main_bind20 sync.Once

func Get_Main_bind20() gopurs_runtime.Value {
	once_Main_bind20.Do(func() {
		cache_Main_bind20 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind20
}

var cache_Main_bind21 gopurs_runtime.Value
var once_Main_bind21 sync.Once

func Get_Main_bind21() gopurs_runtime.Value {
	once_Main_bind21.Do(func() {
		cache_Main_bind21 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind21
}

var cache_Main_bind22 gopurs_runtime.Value
var once_Main_bind22 sync.Once

func Get_Main_bind22() gopurs_runtime.Value {
	once_Main_bind22.Do(func() {
		cache_Main_bind22 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind22
}

var cache_Main_bind23 gopurs_runtime.Value
var once_Main_bind23 sync.Once

func Get_Main_bind23() gopurs_runtime.Value {
	once_Main_bind23.Do(func() {
		cache_Main_bind23 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind23
}

var cache_Main_bind24 gopurs_runtime.Value
var once_Main_bind24 sync.Once

func Get_Main_bind24() gopurs_runtime.Value {
	once_Main_bind24.Do(func() {
		cache_Main_bind24 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind24
}

var cache_Main_bind25 gopurs_runtime.Value
var once_Main_bind25 sync.Once

func Get_Main_bind25() gopurs_runtime.Value {
	once_Main_bind25.Do(func() {
		cache_Main_bind25 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind25
}

var cache_Main_rightIsSymbol gopurs_runtime.Value
var once_Main_rightIsSymbol sync.Once

func Get_Main_rightIsSymbol() gopurs_runtime.Value {
	once_Main_rightIsSymbol.Do(func() {
		cache_Main_rightIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("right", 5)
		}))
	})
	return cache_Main_rightIsSymbol
}

var cache_Main_leftIsSymbol gopurs_runtime.Value
var once_Main_leftIsSymbol sync.Once

func Get_Main_leftIsSymbol() gopurs_runtime.Value {
	once_Main_leftIsSymbol.Do(func() {
		cache_Main_leftIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("left", 4)
		}))
	})
	return cache_Main_leftIsSymbol
}

func Get_Main_assertEqual2() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2073277060()
}

var cache_Main_bind26 gopurs_runtime.Value
var once_Main_bind26 sync.Once

func Get_Main_bind26() gopurs_runtime.Value {
	once_Main_bind26.Do(func() {
		cache_Main_bind26 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind26
}

var cache_Main_bind27 gopurs_runtime.Value
var once_Main_bind27 sync.Once

func Get_Main_bind27() gopurs_runtime.Value {
	once_Main_bind27.Do(func() {
		cache_Main_bind27 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind27
}

var cache_Main_bind28 gopurs_runtime.Value
var once_Main_bind28 sync.Once

func Get_Main_bind28() gopurs_runtime.Value {
	once_Main_bind28.Do(func() {
		cache_Main_bind28 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind28
}

var cache_Main_bind29 gopurs_runtime.Value
var once_Main_bind29 sync.Once

func Get_Main_bind29() gopurs_runtime.Value {
	once_Main_bind29.Do(func() {
		cache_Main_bind29 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind29
}

var cache_Main_bind30 gopurs_runtime.Value
var once_Main_bind30 sync.Once

func Get_Main_bind30() gopurs_runtime.Value {
	once_Main_bind30.Do(func() {
		cache_Main_bind30 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind30
}

var cache_Main_bind31 gopurs_runtime.Value
var once_Main_bind31 sync.Once

func Get_Main_bind31() gopurs_runtime.Value {
	once_Main_bind31.Do(func() {
		cache_Main_bind31 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind31
}

func Get_Main_squarePlusOne() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_squarePlusOne(value_0_box.IntVal))
	})
}

func Get_Main_repeatEffects__gopurs_eta_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, __eta_0_6_box gopurs_runtime.Value, __eta_1_7_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_repeatEffects__gopurs_eta_0(v_0_box.IntVal, __eta_0_6_box, __eta_1_7_box.IntVal)
	})
}

func Get_Main_repeatEffects() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_8_box gopurs_runtime.Value, __eta_0_9_box gopurs_runtime.Value, __eta_1_10_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_repeatEffects(v_8_box.IntVal, __eta_0_9_box, __eta_1_10_box.IntVal)
	})
}

func Get_Main_repeatApply__gopurs_counted_function_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(remaining_0_box gopurs_runtime.Value, callback_1_box gopurs_runtime.Value, result_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_repeatApply__gopurs_counted_function_0(remaining_0_box.IntVal, callback_1_box, result_2_box.IntVal))
	})
}

func Get_Main_repeatApply__gopurs_eta_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, __eta_0_4_box gopurs_runtime.Value, __eta_1_5_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_repeatApply__gopurs_eta_0(v_0_box.IntVal, __eta_0_4_box, __eta_1_5_box.IntVal))
	})
}

func Get_Main_repeatApply() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_6_box gopurs_runtime.Value, __eta_0_7_box gopurs_runtime.Value, __eta_1_8_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_repeatApply(v_6_box.IntVal, __eta_0_7_box, __eta_1_8_box.IntVal))
	})
}

func Get_Main_makeUncurriedBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(count_0_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value, b_3_box gopurs_runtime.Value, c_4_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeUncurriedBoundary(count_0_box.IntVal, a_2_box.IntVal, b_3_box, c_4_box)
	})
}

func Get_Main_makeTypeAppBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeTypeAppBoundary(count_0_box.IntVal, a_2_box.IntVal)
	})
}

func Get_Main_makeThree() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(count_0_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value, b_3_box gopurs_runtime.Value, c_4_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_makeThree(count_0_box.IntVal, a_2_box.IntVal, b_3_box.IntVal, c_4_box.IntVal))
	})
}

func Get_Main_makeSix() gopurs_runtime.Value {
	return gopurs_runtime.Func7(func(count_0_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value, b_3_box gopurs_runtime.Value, c_4_box gopurs_runtime.Value, d_5_box gopurs_runtime.Value, e_6_box gopurs_runtime.Value, f_7_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_makeSix(count_0_box.IntVal, a_2_box.IntVal, b_3_box.IntVal, c_4_box.IntVal, d_5_box.IntVal, e_6_box.IntVal, f_7_box.IntVal))
	})
}

func Get_Main_makeRecursiveBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeRecursiveBoundary(count_0_box.IntVal, a_2_box.IntVal)
	})
}

func Get_Main_makeLetBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeLetBoundary(count_0_box.IntVal, a_2_box.IntVal)
	})
}

func Get_Main_makeEffectBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(count_0_box gopurs_runtime.Value, state_1_box gopurs_runtime.Value, a_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeEffectBoundary(count_0_box.IntVal, state_1_box, a_3_box.IntVal)
	})
}

func Get_Main_makeCallBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(count_0_box gopurs_runtime.Value, factory_1_box gopurs_runtime.Value, a_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeCallBoundary(count_0_box.IntVal, factory_1_box, a_3_box.IntVal)
	})
}

func Get_Main_makeBranchBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeBranchBoundary(count_0_box.IntVal, a_2_box.IntVal)
	})
}

//go:noinline
func Get_Main_composeRepeats() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(leftCount_0_box gopurs_runtime.Value, rightCount_1_box gopurs_runtime.Value, step_4_box gopurs_runtime.Value, seed_5_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_composeRepeats(leftCount_0_box.IntVal, rightCount_1_box.IntVal, func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(step_4_box), seed_5_box.IntVal))
	})
}

func Get_Main_checkRepeat() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(count_0_box gopurs_runtime.Value, step_1_box gopurs_runtime.Value, seed_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkRepeat(count_0_box.IntVal, step_1_box.IntVal, seed_2_box.IntVal)
	})
}

func Get_Main_checkPartialApplications() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkPartialApplications(count_0_box.IntVal)
	})
}

func Get_Main_checkEffectOrder() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkEffectOrder(count_0_box.IntVal)
	})
}

func Get_Main_checkEffectBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkEffectBoundary(count_0_box.IntVal)
	})
}

func Get_Main_checkBoundaries() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkBoundaries(count_0_box.IntVal)
	})
}

func Get_Main_checkArities() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkArities(count_0_box.IntVal)
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		depthRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(5)))
		seedRef_2_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(7)))
		stepRef_3_2 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(-3)))
		refRd_st_4 := gopurs_runtime.AsEffectRef(depthRef_1_0)
		refRd_st_4.Mu.Lock()
		refRd_val_4 := refRd_st_4.Val
		refRd_st_4.Mu.Unlock()
		depth_4_3 := refRd_val_4
		refRd_st_6 := gopurs_runtime.AsEffectRef(seedRef_2_1)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		seed_5_5 := refRd_val_6
		refRd_st_8 := gopurs_runtime.AsEffectRef(stepRef_3_2)
		refRd_st_8.Mu.Lock()
		refRd_val_8 := refRd_st_8.Val
		refRd_st_8.Mu.Unlock()
		step_6_7 := refRd_val_8
		_dollar___unused_7_9 := gopurs_runtime.Apply(Call_Main_checkRepeat(int64(0), step_6_7.IntVal, seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_7_9
		_dollar___unused_8_10 := gopurs_runtime.Apply(Call_Main_checkRepeat(int64(1), step_6_7.IntVal, seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_8_10
		_dollar___unused_9_11 := gopurs_runtime.Apply(Call_Main_checkRepeat(int64(2), step_6_7.IntVal, seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_9_11
		_dollar___unused_10_12 := gopurs_runtime.Apply(Call_Main_checkRepeat(depth_4_3.IntVal, step_6_7.IntVal, seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_10_12
		_dollar___unused_11_13 := gopurs_runtime.Apply(Call_Main_checkRepeat(depth_4_3.IntVal, int64(0), seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_11_13
		_dollar___unused_12_14 := gopurs_runtime.Apply(Call_Main_checkRepeat(depth_4_3.IntVal, int64(2), int64(0)), gopurs_runtime.Value{})
		_ = _dollar___unused_12_14
		_dollar___unused_13_15 := gopurs_runtime.Apply(Call_Main_checkRepeat(int64(3), int64(2), int64(-4)), gopurs_runtime.Value{})
		_ = _dollar___unused_13_15
		_dollar___unused_14_16 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_composeRepeats(depth_4_3.IntVal, int64(2), func(value_14 int64) int64 {
			return gopurs_runtime.IntAdd(value_14, step_6_7.IntVal)
		}, seed_5_5.IntVal), gopurs_runtime.IntAdd(seed_5_5.IntVal, gopurs_runtime.IntMul(gopurs_runtime.IntAdd(depth_4_3.IntVal, int64(2)), step_6_7.IntVal))}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_16
		_dollar___unused_15_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_composeRepeats(int64(0), int64(0), func(value_15 int64) int64 {
			return gopurs_runtime.IntAdd(value_15, step_6_7.IntVal)
		}, seed_5_5.IntVal), seed_5_5.IntVal}), gopurs_runtime.Value{})
		_ = _dollar___unused_15_17
		smallDepthRef_16_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(3)))
		refRd_st_20 := gopurs_runtime.AsEffectRef(smallDepthRef_16_18)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		smallDepth_17_19 := refRd_val_20
		_dollar___unused_18_21 := gopurs_runtime.Apply(Call_Main_checkPartialApplications(smallDepth_17_19.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_18_21
		_dollar___unused_19_22 := gopurs_runtime.Apply(Call_Main_checkEffectOrder(smallDepth_17_19.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_19_22
		_dollar___unused_20_23 := gopurs_runtime.Apply(Call_Main_checkArities(smallDepth_17_19.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_20_23
		_dollar___unused_21_24 := gopurs_runtime.Apply(Call_Main_checkBoundaries(smallDepth_17_19.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_21_24
		_dollar___unused_22_25 := gopurs_runtime.Apply(Call_Main_checkEffectBoundary(smallDepth_17_19.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_22_25
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_lessThan(a1_0 int64, a2_1 int64) bool {
	return (a1_0) < (a2_1)
}

func Call_Main_negate(a_0 int64) int64 {
	return gopurs_runtime.IntNegate(a_0)
}

func Call_Main_squarePlusOne(value_0 int64) int64 {
	return gopurs_runtime.IntAdd(gopurs_runtime.IntMul(value_0, value_0), int64(1))
}

func Exec_Main_repeatEffects__gopurs_eta_0(v_0 int64, __eta_0_6 gopurs_runtime.Value, __eta_1_7 int64) int64 {
	{
		if (v_0) == (int64(0)) {
			return __eta_1_7
		}
	}
	{
		__pfn_0_0 := gopurs_runtime.IntSub(v_0, int64(1))
		__local_var_4_1 := Call_Main_repeatEffects(__pfn_0_0, __eta_0_6, __eta_1_7)
		__local_var_5_2 := gopurs_runtime.Apply(__local_var_4_1, gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_0_6, __local_var_5_2, gopurs_runtime.Value{}).IntVal
	}
}

func Call_Main_repeatEffects__gopurs_eta_0(v_0 int64, __eta_0_6 gopurs_runtime.Value, __eta_1_7 int64) gopurs_runtime.Value {
	{
		if (v_0) == (int64(0)) {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__eta_1_7)
			})
		}
	}
	{
		return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			__pfn_0_0 := gopurs_runtime.IntSub(v_0, int64(1))
			__local_var_4_1 := Call_Main_repeatEffects(__pfn_0_0, __eta_0_6, __eta_1_7)
			__local_var_5_2 := gopurs_runtime.Apply(__local_var_4_1, gopurs_runtime.Value{})
			return gopurs_runtime.Apply2(__eta_0_6, __local_var_5_2, gopurs_runtime.Value{})
		})
	}
}

func Call_Main_repeatEffects(v_8 int64, __eta_0_9 gopurs_runtime.Value, __eta_1_10 int64) gopurs_runtime.Value {
	return Call_Main_repeatEffects__gopurs_eta_0(v_8, __eta_0_9, __eta_1_10)
}

func Call_Main_repeatApply__gopurs_counted_function_0(remaining_0_loop int64, callback_1_loop gopurs_runtime.Value, result_2_loop int64) int64 {
	if (remaining_0_loop) >= (int64(0)) {
		return gopurs_runtime.CountedIntApply(remaining_0_loop, callback_1_loop, result_2_loop)
	}
	if (remaining_0_loop) == (int64(int32(remaining_0_loop))) {
		return func() int64 {
			remaining_0_loop := int32(remaining_0_loop)
		repeatApply__gopurs_counted_function_0:
			for {
				if false {
					continue repeatApply__gopurs_counted_function_0
				}
				remaining_0 := remaining_0_loop
				_ = remaining_0
				var callback_1 gopurs_runtime.Value = callback_1_loop
				_ = callback_1
				var result_2 int64 = result_2_loop
				_ = result_2
				{
					if (remaining_0) == (int32(0)) {
						return result_2
					}
				}
				{
					remaining_0_loop = (remaining_0) - (int32(1))
					callback_1_loop = callback_1
					result_2_loop = gopurs_runtime.Apply(callback_1, gopurs_runtime.Int(result_2)).IntVal
					continue repeatApply__gopurs_counted_function_0
				}
			}
		}()
	}
repeatApply__gopurs_counted_function_0:
	for {
		if false {
			continue repeatApply__gopurs_counted_function_0
		}
		var remaining_0 int64 = remaining_0_loop
		_ = remaining_0
		var callback_1 gopurs_runtime.Value = callback_1_loop
		_ = callback_1
		var result_2 int64 = result_2_loop
		_ = result_2
		{
			if (remaining_0) == (int64(0)) {
				return result_2
			}
		}
		{
			remaining_0_loop = gopurs_runtime.IntSub(remaining_0, int64(1))
			callback_1_loop = callback_1
			result_2_loop = gopurs_runtime.Apply(callback_1, gopurs_runtime.Int(result_2)).IntVal
			continue repeatApply__gopurs_counted_function_0
		}
	}
}

func Call_Main_repeatApply__gopurs_eta_0(v_0 int64, __eta_0_4 gopurs_runtime.Value, __eta_1_5 int64) int64 {
	{
		if (v_0) >= (int64(0)) {
			return Call_Main_repeatApply__gopurs_counted_function_0(v_0, __eta_0_4, __eta_1_5)
		}
	}
	{
		{
			if (v_0) == (int64(0)) {
				return __eta_1_5
			}
		}
		{
			__pfn_0_0 := gopurs_runtime.IntSub(v_0, int64(1))
			return gopurs_runtime.Apply(__eta_0_4, gopurs_runtime.Int(Call_Main_repeatApply(__pfn_0_0, __eta_0_4, __eta_1_5))).IntVal
		}
	}
}

func Call_Main_repeatApply(v_6 int64, __eta_0_7 gopurs_runtime.Value, __eta_1_8 int64) int64 {
	return Call_Main_repeatApply__gopurs_eta_0(v_6, __eta_0_7, __eta_1_8)
}

func Call_Main_makeUncurriedBoundary(count_0 int64, a_2 int64, b_3 gopurs_runtime.Value, c_4 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(a_2, func(guardedLeft int64, guardedRight int64) int64 {
		if (uint64((guardedRight) + ((int64(1)) << (49)))) <= ((uint64(2)) << (49)) {
			return int64(int32((guardedLeft) * (guardedRight)))
		}
		return gopurs_runtime.IntMul(guardedLeft, guardedRight)
	}(int64(10), b_3.IntVal)), func(guardedLeft int64, guardedRight int64) int64 {
		if (uint64((guardedRight) + ((int64(1)) << (46)))) <= ((uint64(2)) << (46)) {
			return int64(int32((guardedLeft) * (guardedRight)))
		}
		return gopurs_runtime.IntMul(guardedLeft, guardedRight)
	}(int64(100), c_4.IntVal))))
}

func Call_Main_makeTypeAppBoundary(count_0 int64, a_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(b_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), a_2)), b_3)
	})
}

func Call_Main_makeThree(count_0 int64, a_2 int64, b_3 int64, c_4 int64) int64 {
	return Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(a_2, func(guardedLeft int64, guardedRight int64) int64 {
		if (uint64((guardedRight) + ((int64(1)) << (49)))) <= ((uint64(2)) << (49)) {
			return int64(int32((guardedLeft) * (guardedRight)))
		}
		return gopurs_runtime.IntMul(guardedLeft, guardedRight)
	}(int64(10), b_3)), func(guardedLeft int64, guardedRight int64) int64 {
		if (uint64((guardedRight) + ((int64(1)) << (46)))) <= ((uint64(2)) << (46)) {
			return int64(int32((guardedLeft) * (guardedRight)))
		}
		return gopurs_runtime.IntMul(guardedLeft, guardedRight)
	}(int64(100), c_4)))
}

func Call_Main_makeSix(count_0 int64, a_2 int64, b_3 int64, c_4 int64, d_5 int64, e_6 int64, f_7 int64) int64 {
	return Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(a_2, func(guardedLeft int64, guardedRight int64) int64 {
		if (uint64((guardedRight) + ((int64(1)) << (49)))) <= ((uint64(2)) << (49)) {
			return int64(int32((guardedLeft) * (guardedRight)))
		}
		return gopurs_runtime.IntMul(guardedLeft, guardedRight)
	}(int64(10), b_3)), func(guardedLeft int64, guardedRight int64) int64 {
		if (uint64((guardedRight) + ((int64(1)) << (46)))) <= ((uint64(2)) << (46)) {
			return int64(int32((guardedLeft) * (guardedRight)))
		}
		return gopurs_runtime.IntMul(guardedLeft, guardedRight)
	}(int64(100), c_4)), func(guardedLeft int64, guardedRight int64) int64 {
		if (uint64((guardedRight) + ((int64(1)) << (43)))) <= ((uint64(2)) << (43)) {
			return int64(int32((guardedLeft) * (guardedRight)))
		}
		return gopurs_runtime.IntMul(guardedLeft, guardedRight)
	}(int64(1000), d_5)), func(guardedLeft int64, guardedRight int64) int64 {
		if (uint64((guardedRight) + ((int64(1)) << (39)))) <= ((uint64(2)) << (39)) {
			return int64(int32((guardedLeft) * (guardedRight)))
		}
		return gopurs_runtime.IntMul(guardedLeft, guardedRight)
	}(int64(10000), e_6)), func(guardedLeft int64, guardedRight int64) int64 {
		if (uint64((guardedRight) + ((int64(1)) << (36)))) <= ((uint64(2)) << (36)) {
			return int64(int32((guardedLeft) * (guardedRight)))
		}
		return gopurs_runtime.IntMul(guardedLeft, guardedRight)
	}(int64(100000), f_7)))
}

func Call_Main_makeRecursiveBoundary(count_0 int64, a_2 int64) gopurs_runtime.Value {
	var Call_local_Main_visit_3_0_0 func(int64) int64
	_ = Call_local_Main_visit_3_0_0
	Call_local_Main_visit_3_0_0 = func(n_4 int64) int64 {
		{
			if (n_4) == (int64(0)) {
				return Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), a_2)
			}
		}
		{
			return gopurs_runtime.IntAdd(Call_local_Main_visit_3_0_0(gopurs_runtime.IntSub(n_4, int64(1))), int64(1))
		}
	}
	return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(b_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(gopurs_runtime.IntAdd(Call_local_Main_visit_3_0_0(b_4.IntVal), Call_local_Main_visit_3_0_0(gopurs_runtime.IntAdd(b_4.IntVal, int64(1)))))
	}), func(b_4 int64) int64 {
		return gopurs_runtime.IntAdd(Call_local_Main_visit_3_0_0(b_4), Call_local_Main_visit_3_0_0(gopurs_runtime.IntAdd(b_4, int64(1))))
	})
}

func Call_Main_makeLetBoundary(count_0 int64, a_2 int64) gopurs_runtime.Value {
	cached_3_0 := Call_Main_repeatApply__gopurs_eta_0(count_0, Get_Main_squarePlusOne(), a_2)
	return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(b_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(cached_3_0, cached_3_0), b_4.IntVal))
	}), func(b_4 int64) int64 {
		return gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(cached_3_0, cached_3_0), b_4)
	})
}

//go:noinline
func Call_Main_makeEffectBoundary(count_0 int64, state_1 gopurs_runtime.Value, a_3 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refRd_st_1 := gopurs_runtime.AsEffectRef(state_1)
		refRd_st_1.Mu.Lock()
		refRd_val_1 := refRd_st_1.Val
		refRd_st_1.Mu.Unlock()
		offset_5_0 := refRd_val_1
		refWr_st_3 := gopurs_runtime.AsEffectRef(state_1)
		refWr_st_3.Mu.Lock()
		refWr_st_3.Val = gopurs_runtime.Int(gopurs_runtime.IntAdd(offset_5_0.IntVal, int64(1)))
		refWr_st_3.Mu.Unlock()
		return gopurs_runtime.Func(func(b_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntAdd(a_3, offset_5_0.IntVal)), b_7.IntVal))
		})
	})
}

func Call_Main_makeCallBoundary(count_0 int64, factory_1 gopurs_runtime.Value, a_3 int64) gopurs_runtime.Value {
	return gopurs_runtime.Apply(factory_1, gopurs_runtime.Int(Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), a_3)))
}

func Call_Main_makeBranchBoundary(count_0 int64, a_2 int64) gopurs_runtime.Value {
	{
		if (a_2) < (int64(0)) {
			return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(b_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntSub(a_2, b_3.IntVal)))
			}), func(b_3 int64) int64 {
				return Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntSub(a_2, b_3))
			})
		}
	}
	{
		return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(b_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntAdd(a_2, func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(int64(2), b_3.IntVal))))
		}), func(b_3 int64) int64 {
			return Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntAdd(a_2, func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(int64(2), b_3)))
		})
	}
}

func Call_Main_composeRepeats(leftCount_0 int64, rightCount_1 int64, step_4 func(int64) int64, seed_5 int64) int64 {
	return Call_Main_repeatApply__gopurs_eta_0(leftCount_0, func(nativeFn func(int64) int64) gopurs_runtime.Value {
		return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(boxFnArg0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(nativeFn(boxFnArg0.IntVal))
		}), nativeFn)
	}(step_4), Call_Main_repeatApply__gopurs_eta_0(rightCount_1, func(nativeFn func(int64) int64) gopurs_runtime.Value {
		return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(boxFnArg0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(nativeFn(boxFnArg0.IntVal))
		}), nativeFn)
	}(step_4), seed_5))
}

func Call_Main_checkRepeat(count_0 int64, step_1 int64, seed_2 int64) gopurs_runtime.Value {
	return Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(step_1), seed_2), gopurs_runtime.IntAdd(seed_2, gopurs_runtime.IntMul(count_0, step_1))})
}

func Call_Main_checkPartialApplications(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_1_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_repeatApply__gopurs_eta_0(count_0, Get_Main_squarePlusOne(), int64(1)), int64(26)}), gopurs_runtime.Value{})
		_ = _dollar___unused_1_0
		_dollar___unused_2_1 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_repeatApply__gopurs_eta_0(count_0, Get_Main_squarePlusOne(), int64(2)), int64(677)}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_1
		partialRef_3_2 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(Get_Main_repeatApply(), gopurs_runtime.Int(count_0), Get_Main_squarePlusOne()))
		refRd_st_4 := gopurs_runtime.AsEffectRef(partialRef_3_2)
		refRd_st_4.Mu.Lock()
		refRd_val_4 := refRd_st_4.Val
		refRd_st_4.Mu.Unlock()
		partial_4_3 := refRd_val_4
		_dollar___unused_5_5 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(partial_4_3, gopurs_runtime.Int(int64(1))).IntVal, int64(26)}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(partial_4_3, gopurs_runtime.Int(int64(2))).IntVal, int64(677)}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(partial_4_3, gopurs_runtime.Int(int64(0))).IntVal, int64(5)}), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main_checkEffectOrder(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		trace_2_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.StrWithCodeUnits("", 0))
		var Call_local_Main_step_3_1 func(gopurs_runtime.Value) gopurs_runtime.Value = func(value_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_ref_3 := trace_2_0
				refMod_st_3 := gopurs_runtime.AsEffectRef(refMod_ref_3)
				refMod_st_3.Mu.Lock()
				refMod_cur_3 := refMod_st_3.Val
				refMod_st_3.Val = gopurs_runtime.Str(gopurs_runtime.ConcatString3(refMod_cur_3.StrVal(), Data_Show_ShowIntImpl(value_3.IntVal), ","))
				refMod_val_3 := gopurs_runtime.Value{}
				_ = refMod_val_3
				refMod_st_3.Mu.Unlock()
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntMul(value_3.IntVal, value_3.IntVal), int64(1)))
			})
		}
		_ = Call_local_Main_step_3_1
		var step_3_1 gopurs_runtime.Value
		_ = step_3_1
		step_3_1 = gopurs_runtime.Func(func(value_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_local_Main_step_3_1(value_3_loop_val)
		})
		saturated_4_4 := Exec_Main_repeatEffects__gopurs_eta_0(count_0, step_3_1, int64(1))
		refRd_st_6 := gopurs_runtime.AsEffectRef(trace_2_0)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		saturatedTrace_5_5 := refRd_val_6
		_dollar___unused_6_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{saturated_4_4, int64(26)}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_7
		_dollar___unused_7_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___895398247(Rebox_Main_1386611502_1514099793(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), "", GRec_Main_220637390{saturatedTrace_5_5.StrVal(), "1,2,5,"}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_8
		refWr_st_10 := gopurs_runtime.AsEffectRef(trace_2_0)
		refWr_st_10.Mu.Lock()
		refWr_st_10.Val = gopurs_runtime.StrWithCodeUnits("", 0)
		refWr_st_10.Mu.Unlock()
		partialRef_9_11 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(Get_Main_repeatEffects(), gopurs_runtime.Int(count_0), step_3_1))
		refRd_st_13 := gopurs_runtime.AsEffectRef(partialRef_9_11)
		refRd_st_13.Mu.Lock()
		refRd_val_13 := refRd_st_13.Val
		refRd_st_13.Mu.Unlock()
		partial_10_12 := refRd_val_13
		refRd_st_15 := gopurs_runtime.AsEffectRef(trace_2_0)
		refRd_st_15.Mu.Lock()
		refRd_val_15 := refRd_st_15.Val
		refRd_st_15.Mu.Unlock()
		before_11_14 := refRd_val_15
		_dollar___unused_12_16 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___895398247(Rebox_Main_1386611502_1514099793(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), "", GRec_Main_220637390{before_11_14.StrVal(), ""}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_16
		pendingRef_13_17 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(partial_10_12, gopurs_runtime.Int(int64(1))))
		refRd_st_19 := gopurs_runtime.AsEffectRef(pendingRef_13_17)
		refRd_st_19.Mu.Lock()
		refRd_val_19 := refRd_st_19.Val
		refRd_st_19.Mu.Unlock()
		pending_14_18 := refRd_val_19
		refRd_st_21 := gopurs_runtime.AsEffectRef(trace_2_0)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		beforeRun_15_20 := refRd_val_21
		_dollar___unused_16_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___895398247(Rebox_Main_1386611502_1514099793(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), "", GRec_Main_220637390{beforeRun_15_20.StrVal(), ""}), gopurs_runtime.Value{})
		_ = _dollar___unused_16_22
		first_17_23 := gopurs_runtime.Apply(pending_14_18, gopurs_runtime.Value{})
		refRd_st_25 := gopurs_runtime.AsEffectRef(trace_2_0)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		firstTrace_18_24 := refRd_val_25
		_dollar___unused_19_26 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{first_17_23.IntVal, int64(26)}), gopurs_runtime.Value{})
		_ = _dollar___unused_19_26
		_dollar___unused_20_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___895398247(Rebox_Main_1386611502_1514099793(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), "", GRec_Main_220637390{firstTrace_18_24.StrVal(), "1,2,5,"}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_27
		second_21_28 := gopurs_runtime.Apply2(partial_10_12, gopurs_runtime.Int(int64(2)), gopurs_runtime.Value{})
		refRd_st_30 := gopurs_runtime.AsEffectRef(trace_2_0)
		refRd_st_30.Mu.Lock()
		refRd_val_30 := refRd_st_30.Val
		refRd_st_30.Mu.Unlock()
		secondTrace_22_29 := refRd_val_30
		_dollar___unused_23_31 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{second_21_28.IntVal, int64(677)}), gopurs_runtime.Value{})
		_ = _dollar___unused_23_31
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___895398247(Rebox_Main_1386611502_1514099793(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), "", GRec_Main_220637390{secondTrace_22_29.StrVal(), "1,2,5,2,5,26,"}), gopurs_runtime.Value{})
	})
}

func Call_Main_checkEffectBoundary(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		state_2_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(10)))
		makerRef_3_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(Get_Main_makeEffectBoundary(), gopurs_runtime.Int(count_0), state_2_0))
		refRd_st_3 := gopurs_runtime.AsEffectRef(makerRef_3_1)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		maker_4_2 := refRd_val_3
		pendingRef_5_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(maker_4_2, gopurs_runtime.Int(int64(1))))
		refRd_st_6 := gopurs_runtime.AsEffectRef(pendingRef_5_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		pending_6_5 := refRd_val_6
		refRd_st_8 := gopurs_runtime.AsEffectRef(state_2_0)
		refRd_st_8.Mu.Lock()
		refRd_val_8 := refRd_st_8.Val
		refRd_st_8.Mu.Unlock()
		beforeRun_7_7 := refRd_val_8
		_dollar___unused_8_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{beforeRun_7_7.IntVal, int64(10)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_9
		refWr_st_11 := gopurs_runtime.AsEffectRef(state_2_0)
		refWr_st_11.Mu.Lock()
		refWr_st_11.Val = gopurs_runtime.Int(int64(20))
		refWr_st_11.Mu.Unlock()
		first_10_12 := gopurs_runtime.Apply(pending_6_5, gopurs_runtime.Value{})
		refRd_st_14 := gopurs_runtime.AsEffectRef(state_2_0)
		refRd_st_14.Mu.Lock()
		refRd_val_14 := refRd_st_14.Val
		refRd_st_14.Mu.Unlock()
		afterRun_11_13 := refRd_val_14
		_dollar___unused_12_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{afterRun_11_13.IntVal, int64(21)}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_15
		refWr_st_17 := gopurs_runtime.AsEffectRef(state_2_0)
		refWr_st_17.Mu.Lock()
		refWr_st_17.Val = gopurs_runtime.Int(int64(100))
		refWr_st_17.Mu.Unlock()
		_dollar___unused_14_18 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(first_10_12, gopurs_runtime.Int(int64(2))).IntVal, int64(26)}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_18
		_dollar___unused_15_19 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(first_10_12, gopurs_runtime.Int(int64(5))).IntVal, int64(29)}), gopurs_runtime.Value{})
		_ = _dollar___unused_15_19
		refRd_st_21 := gopurs_runtime.AsEffectRef(state_2_0)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		afterCalls_16_20 := refRd_val_21
		_dollar___unused_17_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{afterCalls_16_20.IntVal, int64(100)}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_22
		second_18_23 := gopurs_runtime.Apply(pending_6_5, gopurs_runtime.Value{})
		refRd_st_25 := gopurs_runtime.AsEffectRef(state_2_0)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		afterSecondRun_19_24 := refRd_val_25
		_dollar___unused_20_26 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{afterSecondRun_19_24.IntVal, int64(101)}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_26
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(second_18_23, gopurs_runtime.Int(int64(2))).IntVal, int64(106)}), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main_checkBoundaries(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		letRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeLetBoundary(), gopurs_runtime.Int(count_0)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(letRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		withLet_2_1 := refRd_val_2
		cachedRef_3_3 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(withLet_2_1, gopurs_runtime.Int(int64(1))))
		refRd_st_5 := gopurs_runtime.AsEffectRef(cachedRef_3_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		cached_4_4 := refRd_val_5
		_dollar___unused_5_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(cached_4_4, gopurs_runtime.Int(int64(2))).IntVal, int64(54)}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_6
		_dollar___unused_6_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(cached_4_4, gopurs_runtime.Int(int64(7))).IntVal, int64(59)}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_7
		_dollar___unused_7_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply2(withLet_2_1, gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(-1))).IntVal, int64(1353)}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_8
		branchRef_8_9 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeBranchBoundary(), gopurs_runtime.Int(count_0)))
		refRd_st_11 := gopurs_runtime.AsEffectRef(branchRef_8_9)
		refRd_st_11.Mu.Lock()
		refRd_val_11 := refRd_st_11.Val
		refRd_st_11.Mu.Unlock()
		branch_9_10 := refRd_val_11
		negativeRef_10_12 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(branch_9_10, gopurs_runtime.Int(int64(-2))))
		refRd_st_14 := gopurs_runtime.AsEffectRef(negativeRef_10_12)
		refRd_st_14.Mu.Lock()
		refRd_val_14 := refRd_st_14.Val
		refRd_st_14.Mu.Unlock()
		negative_11_13 := refRd_val_14
		_dollar___unused_12_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(negative_11_13, gopurs_runtime.Int(int64(5))).IntVal, int64(-4)}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_15
		_dollar___unused_13_16 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(negative_11_13, gopurs_runtime.Int(int64(0))).IntVal, int64(1)}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_16
		_dollar___unused_14_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply2(branch_9_10, gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(5))).IntVal, int64(15)}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_17
		recursiveRef_15_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeRecursiveBoundary(), gopurs_runtime.Int(count_0)))
		refRd_st_20 := gopurs_runtime.AsEffectRef(recursiveRef_15_18)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		recursive_16_19 := refRd_val_20
		visitRef_17_21 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(recursive_16_19, gopurs_runtime.Int(int64(7))))
		refRd_st_23 := gopurs_runtime.AsEffectRef(visitRef_17_21)
		refRd_st_23.Mu.Lock()
		refRd_val_23 := refRd_st_23.Val
		refRd_st_23.Mu.Unlock()
		visit_18_22 := refRd_val_23
		_dollar___unused_19_24 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(visit_18_22, gopurs_runtime.Int(int64(2))).IntVal, int64(25)}), gopurs_runtime.Value{})
		_ = _dollar___unused_19_24
		_dollar___unused_20_25 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(visit_18_22, gopurs_runtime.Int(int64(0))).IntVal, int64(21)}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_25
		factoryRef_21_26 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func2(func(a_21 gopurs_runtime.Value, b_22 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedRight) + ((int64(1)) << (46)))) <= ((uint64(2)) << (46)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(int64(100), a_21.IntVal), b_22.IntVal))
		}))
		refRd_st_28 := gopurs_runtime.AsEffectRef(factoryRef_21_26)
		refRd_st_28.Mu.Lock()
		refRd_val_28 := refRd_st_28.Val
		refRd_st_28.Mu.Unlock()
		factory_22_27 := refRd_val_28
		callRef_23_29 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(Get_Main_makeCallBoundary(), gopurs_runtime.Int(count_0), factory_22_27))
		refRd_st_31 := gopurs_runtime.AsEffectRef(callRef_23_29)
		refRd_st_31.Mu.Lock()
		refRd_val_31 := refRd_st_31.Val
		refRd_st_31.Mu.Unlock()
		call_24_30 := refRd_val_31
		calledRef_25_32 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(call_24_30, gopurs_runtime.Int(int64(2))))
		refRd_st_34 := gopurs_runtime.AsEffectRef(calledRef_25_32)
		refRd_st_34.Mu.Lock()
		refRd_val_34 := refRd_st_34.Val
		refRd_st_34.Mu.Unlock()
		called_26_33 := refRd_val_34
		_dollar___unused_27_35 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(called_26_33, gopurs_runtime.Int(int64(7))).IntVal, int64(507)}), gopurs_runtime.Value{})
		_ = _dollar___unused_27_35
		_dollar___unused_28_36 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(called_26_33, gopurs_runtime.Int(int64(-1))).IntVal, int64(499)}), gopurs_runtime.Value{})
		_ = _dollar___unused_28_36
		uncurriedRef_29_37 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeUncurriedBoundary(), gopurs_runtime.Int(count_0)))
		refRd_st_39 := gopurs_runtime.AsEffectRef(uncurriedRef_29_37)
		refRd_st_39.Mu.Lock()
		refRd_val_39 := refRd_st_39.Val
		refRd_st_39.Mu.Unlock()
		uncurried_30_38 := refRd_val_39
		pairRef_31_40 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(uncurried_30_38, gopurs_runtime.Int(int64(1))))
		refRd_st_42 := gopurs_runtime.AsEffectRef(pairRef_31_40)
		refRd_st_42.Mu.Lock()
		refRd_val_42 := refRd_st_42.Val
		refRd_st_42.Mu.Unlock()
		pair_32_41 := refRd_val_42
		_dollar___unused_33_43 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.UncurriedApp2(pair_32_41, gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3))).IntVal, int64(324)}), gopurs_runtime.Value{})
		_ = _dollar___unused_33_43
		_dollar___unused_34_44 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.UncurriedApp2(pair_32_41, gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(2))).IntVal, int64(234)}), gopurs_runtime.Value{})
		_ = _dollar___unused_34_44
		_dollar___unused_35_45 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.UncurriedApp2(gopurs_runtime.Apply(uncurried_30_38, gopurs_runtime.Int(int64(1))), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(-2))).IntVal, int64(-176)}), gopurs_runtime.Value{})
		_ = _dollar___unused_35_45
		typeAppRef_36_46 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeTypeAppBoundary(), gopurs_runtime.Int(count_0)))
		refRd_st_48 := gopurs_runtime.AsEffectRef(typeAppRef_36_46)
		refRd_st_48.Mu.Lock()
		refRd_val_48 := refRd_st_48.Val
		refRd_st_48.Mu.Unlock()
		typeApp_37_47 := refRd_val_48
		recordRef_38_49 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(typeApp_37_47, gopurs_runtime.Int(int64(7))))
		refRd_st_51 := gopurs_runtime.AsEffectRef(recordRef_38_49)
		refRd_st_51.Mu.Lock()
		refRd_val_51 := refRd_st_51.Val
		refRd_st_51.Mu.Unlock()
		record_39_50 := refRd_val_51
		_dollar___unused_40_52 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__2073277060(GRec_Main_2360408558{UnboxRec_Main_2487333797(gopurs_runtime.Apply(record_39_50, gopurs_runtime.Int(int64(2)))), GRec_Main_2487333797{int64(10), int64(2)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_40_52
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual__2073277060(GRec_Main_2360408558{UnboxRec_Main_2487333797(gopurs_runtime.Apply(record_39_50, gopurs_runtime.Int(int64(-5)))), GRec_Main_2487333797{int64(10), int64(-5)}}), gopurs_runtime.Value{})
	})
}

func Call_Main_checkArities(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		threeRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeThree(), gopurs_runtime.Int(count_0)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(threeRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		three_2_1 := refRd_val_2
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply3(three_2_1, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3))).IntVal, gopurs_runtime.IntAdd(count_0, int64(321))}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		threePartialRef_4_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(three_2_1, gopurs_runtime.Int(int64(4))))
		refRd_st_6 := gopurs_runtime.AsEffectRef(threePartialRef_4_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		threePartial_5_5 := refRd_val_6
		_dollar___unused_6_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply2(threePartial_5_5, gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(6))).IntVal, gopurs_runtime.IntAdd(count_0, int64(654))}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_7
		_dollar___unused_7_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply2(threePartial_5_5, gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(0))).IntVal, gopurs_runtime.IntAdd(count_0, int64(34))}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_8
		sixRef_8_9 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeSix(), gopurs_runtime.Int(count_0)))
		refRd_st_11 := gopurs_runtime.AsEffectRef(sixRef_8_9)
		refRd_st_11.Mu.Lock()
		refRd_val_11 := refRd_st_11.Val
		refRd_st_11.Mu.Unlock()
		six_9_10 := refRd_val_11
		_dollar___unused_10_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply6(six_9_10, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(6))).IntVal, gopurs_runtime.IntAdd(count_0, int64(654321))}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_12
		twoRef_11_13 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(six_9_10, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2))))
		refRd_st_15 := gopurs_runtime.AsEffectRef(twoRef_11_13)
		refRd_st_15.Mu.Lock()
		refRd_val_15 := refRd_st_15.Val
		refRd_st_15.Mu.Unlock()
		two_12_14 := refRd_val_15
		_dollar___unused_13_16 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply4(two_12_14, gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(6))).IntVal, gopurs_runtime.IntAdd(count_0, int64(654321))}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_16
		_dollar___unused_14_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply4(two_12_14, gopurs_runtime.Int(int64(6)), gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(3))).IntVal, gopurs_runtime.IntAdd(count_0, int64(345621))}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_17
		fiveRef_15_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply5(six_9_10, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(5))))
		refRd_st_20 := gopurs_runtime.AsEffectRef(fiveRef_15_18)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		five_16_19 := refRd_val_20
		_dollar___unused_17_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(five_16_19, gopurs_runtime.Int(int64(6))).IntVal, gopurs_runtime.IntAdd(count_0, int64(654321))}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_21
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(five_16_19, gopurs_runtime.Int(int64(9))).IntVal, gopurs_runtime.IntAdd(count_0, int64(954321))}), gopurs_runtime.Value{})
	})
}

var cache___gopurs_record_keys_Main_1 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("left", "right")

func Get___gopurs_record_keys_Main_1() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_1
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

func UnboxRec_Main_2487333797(orig gopurs_runtime.Value) GRec_Main_2487333797 {
	_ = orig
	clone := struct {
		P_left  int64
		P_right int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_1() || (recordProjection_keys != nil && recordProjection_keys.K0 == "left" && recordProjection_keys.K1 == "right") {
			clone.P_left = recordProjection_value0
			clone.P_right = recordProjection_value1
			return clone
		}
	}
	clone.P_left = gopurs_runtime.RecordGet(orig, "left").IntVal
	clone.P_right = gopurs_runtime.RecordGet(orig, "right").IntVal
	return clone
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys2("left", "right")
