package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_numAdd()
}

func Get_Main_mul() gopurs_runtime.Value {
	return Get_Data_Semiring_numMul()
}

func Get_Main_negate() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__local_var_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_negate(__local_var_0_box.FloatVal()))
	})
}

func Get_Main_negate1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_negate1(a_0_box.FloatVal()))
	})
}

func Get_Main_lessThan() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_lessThan(a1_0_box.FloatVal(), a2_1_box.FloatVal()))
	})
}

func Get_Main_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatString()
}

var cache_Main_test3 gopurs_runtime.Value = gopurs_runtime.Float(7.0)

func Get_Main_test3() gopurs_runtime.Value {
	return cache_Main_test3
}

var cache_Main_test2 gopurs_runtime.Value = gopurs_runtime.Float(1.0)

func Get_Main_test2() gopurs_runtime.Value {
	return cache_Main_test2
}

var cache_Main_test19 gopurs_runtime.Value = gopurs_runtime.Float(-1.0)

func Get_Main_test19() gopurs_runtime.Value {
	return cache_Main_test19
}

var cache_Main_test18 gopurs_runtime.Value = gopurs_runtime.Float(1.0)

func Get_Main_test18() gopurs_runtime.Value {
	return cache_Main_test18
}

var cache_Main_test17 gopurs_runtime.Value = gopurs_runtime.Float(1.0)

func Get_Main_test17() gopurs_runtime.Value {
	return cache_Main_test17
}

func Get_Main_test14() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_test14(a_0_box.FloatVal(), b_1_box.FloatVal()))
	})
}

func Get_Main_test15() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, b_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_test15(a_0_box.FloatVal(), b_1_box.FloatVal()))
	})
}

var cache_Main_test10 gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("Hello", 5)

func Get_Main_test10() gopurs_runtime.Value {
	return cache_Main_test10
}

func Get_Main_test1() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(dictSemiring_0_box gopurs_runtime.Value, x_1_box gopurs_runtime.Value, y_2_box gopurs_runtime.Value, z_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_test1(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](dictSemiring_0_box), x_1_box, y_2_box, z_3_box)
	})
}

func Get_Main_test1__3842060573() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta_norm_2_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_test1__3842060573(__eta_norm_2_0_box.FloatVal(), __eta_norm_1_1_box.FloatVal(), __eta_norm_0_2_box))
	})
}

func Get_Main_op5() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(as_0_box gopurs_runtime.Value, bs_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_op5(gopurs_runtime.ArrayValues(as_0_box), gopurs_runtime.ArrayValues(bs_1_box)))
	})
}

func Get_Main_op5__3153226578() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(as_0_box gopurs_runtime.Value, bs_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.FloatArray(Call_Main_op5__3153226578(gopurs_runtime.BorrowFloatArray(as_0_box), gopurs_runtime.BorrowFloatArray(bs_1_box)))
	})
}

var cache_Main_test11 gopurs_runtime.Value
var once_Main_test11 sync.Once

func Get_Main_test11() gopurs_runtime.Value {
	once_Main_test11.Do(func() {
		cache_Main_test11 = gopurs_runtime.FloatArray([]float64{1.0, 2.0, 0.0})
	})
	return cache_Main_test11
}

func Get_Main_op4() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_op4)
}

var cache_Main_op4__3695739690 gopurs_runtime.Value
var once_Main_op4__3695739690 sync.Once

func Get_Main_op4__3695739690() gopurs_runtime.Value {
	once_Main_op4__3695739690.Do(func() {
		cache_Main_op4__3695739690 = gopurs_runtime.CountedIntIteratorValue(int64(0))
	})
	return cache_Main_op4__3695739690
}

var cache_Main_test8 gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("Hello World", 11)

func Get_Main_test8() gopurs_runtime.Value {
	return cache_Main_test8
}

var cache_Main_test9 gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("Hello World", 11)

func Get_Main_test9() gopurs_runtime.Value {
	return cache_Main_test9
}

func Get_Main_op3() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(s1_0_box gopurs_runtime.Value, s2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_op3(s1_0_box.StrVal(), s2_1_box.StrVal()))
	})
}

var cache_Main_test7 gopurs_runtime.Value
var once_Main_test7 sync.Once

func Get_Main_test7() gopurs_runtime.Value {
	once_Main_test7.Do(func() {
		cache_Main_test7 = gopurs_runtime.Str(gopurs_runtime.ConcatString("Hello", "World!"))
	})
	return cache_Main_test7
}

func Get_Main_op2() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, y_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_op2(x_0_box.FloatVal(), y_1_box.FloatVal()))
	})
}

var cache_Main_test5 gopurs_runtime.Value = gopurs_runtime.Float(15.0)

func Get_Main_test5() gopurs_runtime.Value {
	return cache_Main_test5
}

func Get_Main_k() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_k)
}

var cache_Main_test4 gopurs_runtime.Value = gopurs_runtime.Int(int64(1))

func Get_Main_test4() gopurs_runtime.Value {
	return cache_Main_test4
}

var cache_Main_test6 gopurs_runtime.Value
var once_Main_test6 sync.Once

func Get_Main_test6() gopurs_runtime.Value {
	once_Main_test6.Do(func() {
		cache_Main_test6 = gopurs_runtime.Float(gopurs_runtime.Apply(Call_Main_k(gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_0
		}), gopurs_runtime.Value{}), gopurs_runtime.Float(3.0)).FloatVal())
	})
	return cache_Main_test6
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

func Call_Main_negate(__local_var_0 float64) float64 {
	return -(__local_var_0)
}

func Call_Main_negate1(a_0 float64) float64 {
	return -(a_0)
}

func Call_Main_lessThan(a1_0 float64, a2_1 float64) bool {
	return (a1_0) < (a2_1)
}

func Call_Main_test14(a_0 float64, b_1 float64) bool {
	return (a_0) < (b_1)
}

func Call_Main_test15(a_0 float64, b_1 float64) bool {
	return false
}

func Call_Main_test1(dictSemiring_0 *Constructor_Data_Semiring_Semiring[gopurs_runtime.Value], x_1 gopurs_runtime.Value, y_2 gopurs_runtime.Value, z_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dictSemiring_0.V0, gopurs_runtime.Apply2(dictSemiring_0.V1, x_1, y_2), gopurs_runtime.Apply2(z_3, x_1, y_2))
}

func Call_Main_test1__3842060573(__eta_norm_2_0 float64, __eta_norm_1_1 float64, __eta_norm_0_2 gopurs_runtime.Value) float64 {
	return ((__eta_norm_2_0) * (__eta_norm_1_1)) + (gopurs_runtime.Apply2(__eta_norm_0_2, gopurs_runtime.Float(__eta_norm_2_0), gopurs_runtime.Float(__eta_norm_1_1)).FloatVal())
}

func Call_Main_op5(as_0 []gopurs_runtime.Value, bs_1 []gopurs_runtime.Value) []gopurs_runtime.Value {
	return as_0
}

func Call_Main_op5__3153226578(as_0 []float64, bs_1 []float64) []float64 {
	return as_0
}

func Call_Main_op4(f_0 gopurs_runtime.Value, x_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(f_0, x_1)
}

func Call_Main_op4__3695739690(f_unused_0 func(string) string, x_1 string) string {
	return x_1
}

func Call_Main_op3(s1_0 string, s2_1 string) string {
	return gopurs_runtime.ConcatString(s1_0, s2_1)
}

func Call_Main_op2(x_0 float64, y_1 float64) float64 {
	return ((x_0) * (y_1)) + (y_1)
}

func Call_Main_k(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}
