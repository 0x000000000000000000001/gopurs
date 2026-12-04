package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_pure gopurs_runtime.Value
var once_Main_pure sync.Once

func Get_Main_pure() gopurs_runtime.Value {
	once_Main_pure.Do(func() {
		cache_Main_pure = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1
	})
	return cache_Main_pure
}

//go:noinline
func Get_Main_Y() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 1682951303, UnsafePtr: unsafe.Pointer((&Constructor_Main_Y{1, value0.IntVal, value1.StrVal(), (value2.IntVal) != (0)}))}
			})
		})
	})
}

func Get_Main_X() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_X(x_0_box.IntVal))
	})
}

var cache_Main_Nil gopurs_runtime.Value
var once_Main_Nil sync.Once

func Get_Main_Nil() gopurs_runtime.Value {
	once_Main_Nil.Do(func() {
		cache_Main_Nil = gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(nil))}
	})
	return cache_Main_Nil
}

//go:noinline
func Get_Main_Cons() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, value0, gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](value1)}))}
		})
	})
}

func Get_Main_Cons__41240261() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer(Rebox_Main_2737593216_176455803(Call_Main_Cons__41240261(__eta_norm_1_0_box.IntVal, Rebox_Main_176455803_2737593216(gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](__eta_norm_0_unused_1_box)))))}
	})
}

func Get_Main_Cons__2678532228() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer(Rebox_Main_2737593216_176455803(Call_Main_Cons__2678532228(__eta_norm_1_0_box.IntVal, Rebox_Main_176455803_2737593216(gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](__eta_norm_0_1_box)))))}
	})
}

var cache_Main_patternWithParens gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_patternWithParens() gopurs_runtime.Value {
	return cache_Main_patternWithParens
}

var cache_Main_patternWithNamedBinder gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_patternWithNamedBinder() gopurs_runtime.Value {
	return cache_Main_patternWithNamedBinder
}

var cache_Main_patternSimple gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_patternSimple() gopurs_runtime.Value {
	return cache_Main_patternSimple
}

var cache_Main_patternNewtype gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_patternNewtype() gopurs_runtime.Value {
	return cache_Main_patternNewtype
}

var cache_Main_patternMultipleWithNormal gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_patternMultipleWithNormal() gopurs_runtime.Value {
	return cache_Main_patternMultipleWithNormal
}

var cache_Main_patternMultiple gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_patternMultiple() gopurs_runtime.Value {
	return cache_Main_patternMultiple
}

func Get_Main_patternDoWithParens() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

func Get_Main_patternDoWithNamedBinder() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

func Get_Main_patternDoSimple() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

func Get_Main_patternDoNewtype() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

func Get_Main_patternDoMultipleWithNormal() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

func Get_Main_patternDoMultiple() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

func Get_Main_patternDoDataIgnored() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

func Get_Main_patternDoData() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

func Get_Main_patternDoArray() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

var cache_Main_patternDataIgnored gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_patternDataIgnored() gopurs_runtime.Value {
	return cache_Main_patternDataIgnored
}

var cache_Main_patternData gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_patternData() gopurs_runtime.Value {
	return cache_Main_patternData
}

var cache_Main_patternArray gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_patternArray() gopurs_runtime.Value {
	return cache_Main_patternArray
}

func Get_Main_eqList() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_eqList)
}

var cache_Main_eqList1 gopurs_runtime.Value
var once_Main_eqList1 sync.Once

func Get_Main_eqList1() gopurs_runtime.Value {
	once_Main_eqList1.Do(func() {
		cache_Main_eqList1 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2495748075_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Main_Cons[int64]]{1, gopurs_runtime.Func2(func(xs_0 gopurs_runtime.Value, ys_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main___gopurs_localrec_2(gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](xs_0), gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](ys_1), true))
		})})))}
	})
	return cache_Main_eqList1
}

func Get_Main_patternDoWithInfixOp() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main___gopurs_localrec_4((&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(2)), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(3)), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(4)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)})})}), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(2)), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(3)), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(4)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)})})}), true))
	})
}

var cache_Main_patternWithInfixOp gopurs_runtime.Value
var once_Main_patternWithInfixOp sync.Once

func Get_Main_patternWithInfixOp() gopurs_runtime.Value {
	once_Main_patternWithInfixOp.Do(func() {
		cache_Main_patternWithInfixOp = gopurs_runtime.Bool(Call_Main___gopurs_localrec_6((&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(2)), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(3)), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(4)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)})})}), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(2)), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(3)), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(4)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)})})}), true))
	})
	return cache_Main_patternWithInfixOp
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("simple variable pattern", 23), gopurs_runtime.Bool(true))
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = __local_var_1_1
		__local_var_2_2 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("simple variable pattern with do", 31), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_2_2
		__local_var_3_3 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("constructor pattern (newtype)", 29), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_3_3
		__local_var_4_4 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("constructor pattern (newtype) with do", 37), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_4_4
		__local_var_5_5 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("constructor pattern (data)", 26), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_5_5
		__local_var_6_6 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("constructor pattern with ignorances", 35), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_6_6
		__local_var_7_7 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("constructor pattern (data) with do", 34), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_7_7
		__local_var_8_8 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("constructor pattern with ignorances and do", 42), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_8_8
		__local_var_9_9 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("array pattern", 13), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_9_9
		__local_var_10_10 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("array pattern with do", 21), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_10_10
		__local_var_11_11 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("multiple patterns", 17), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_11_11
		__local_var_12_12 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("multiple patterns with do", 25), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_12_12
		__local_var_13_13 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("multiple patterns with normal let's", 35), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_13_13
		__local_var_14_14 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("multiple patterns with normal let's and do", 42), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_14_14
		__local_var_15_15 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("multiple patterns with parens", 29), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_15_15
		__local_var_16_16 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("multiple patterns with parens and do", 36), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_16_16
		__local_var_17_17 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("multiple patterns with named binder", 35), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_17_17
		__local_var_18_18 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("multiple patterns with named binder and do", 42), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_18_18
		__local_var_19_19 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("pattern with infix operator", 27), gopurs_runtime.Bool((Get_Main_patternWithInfixOp().IntVal) != (0)), gopurs_runtime.Value{})
		_ = __local_var_19_19
		__local_var_20_21 := gopurs_runtime.Apply(Get_Main_patternDoWithInfixOp(), gopurs_runtime.Value{})
		__local_var_20_20 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("pattern with infix operator and do", 34), __local_var_20_21, gopurs_runtime.Value{})
		_ = __local_var_20_20
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_Y struct {
	Rc uint32
	V0 int64
	V1 string
	V2 bool
}

type Constructor_Main_Nil[T_a any] struct {
	Rc uint32
}

type Constructor_Main_Cons[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 *Constructor_Main_Cons[T_a]
}

func Call_Main_X(x_0 int64) int64 {
	return x_0
}

func Call_Main_Cons__41240261(__eta_norm_1_0 int64, __eta_norm_0_unused_1 *Constructor_Main_Cons[int64]) *Constructor_Main_Cons[int64] {
	return (&Constructor_Main_Cons[int64]{1, __eta_norm_1_0, (*Constructor_Main_Cons[int64])(nil)})
}

func Call_Main_Cons__2678532228(__eta_norm_1_0 int64, __eta_norm_0_1 *Constructor_Main_Cons[int64]) *Constructor_Main_Cons[int64] {
	return (&Constructor_Main_Cons[int64]{1, __eta_norm_1_0, __eta_norm_0_1})
}

func Call_Main_eqList(dictEq_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2465999344_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Main_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(xs_1 gopurs_runtime.Value, ys_2 gopurs_runtime.Value) gopurs_runtime.Value {
		var Call_local_Main_go__go_3_0_0 func(*Constructor_Main_Cons[gopurs_runtime.Value], *Constructor_Main_Cons[gopurs_runtime.Value], bool) bool
		_ = Call_local_Main_go__go_3_0_0
		Call_local_Main_go__go_3_0_0 = func(v_4 *Constructor_Main_Cons[gopurs_runtime.Value], v1_5 *Constructor_Main_Cons[gopurs_runtime.Value], v2_6 bool) bool {
			var __t1 bool
			{
				if (v2_6) != (true) {
					__t1 = false
					goto end_branch_1
				}
			}
			{
				if v_4 == nil {
					__t1 = (v1_5 == nil) && (v2_6)
					goto end_branch_1
				}
			}
			{
				__t1 = (v_4 != nil) && ((v1_5 != nil) && (Call_local_Main_go__go_3_0_0((v_4).V1, (v1_5).V1, (v2_6) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_0, "eq"), (v1_5).V0, (v_4).V0).IntVal) != (0)))))
			}
		end_branch_1:
			return __t1
		}
		return gopurs_runtime.Bool(Call_local_Main_go__go_3_0_0(gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](xs_1), gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](ys_2), true))
	})})))}
}

func Call_Main___gopurs_localrec_2(v_3 *Constructor_Main_Cons[gopurs_runtime.Value], v1_4 *Constructor_Main_Cons[gopurs_runtime.Value], v2_5 bool) bool {
	var __t1 bool
	{
		if (v2_5) != (true) {
			__t1 = false
			goto end_branch_1
		}
	}
	{
		if v_3 == nil {
			__t1 = (v1_4 == nil) && (v2_5)
			goto end_branch_1
		}
	}
	{
		__t1 = (v_3 != nil) && ((v1_4 != nil) && (Call_Main___gopurs_localrec_2((v_3).V1, (v1_4).V1, (v2_5) && (((v1_4).V0.IntVal) == ((v_3).V0.IntVal)))))
	}
end_branch_1:
	return __t1
}

func Call_Main___gopurs_localrec_4(v_1 *Constructor_Main_Cons[gopurs_runtime.Value], v1_2 *Constructor_Main_Cons[gopurs_runtime.Value], v2_3 bool) bool {
	var __t1 bool
	{
		if (v2_3) != (true) {
			__t1 = false
			goto end_branch_1
		}
	}
	{
		if v_1 == nil {
			__t1 = (v1_2 == nil) && (v2_3)
			goto end_branch_1
		}
	}
	{
		__t1 = (v_1 != nil) && ((v1_2 != nil) && (Call_Main___gopurs_localrec_4((v_1).V1, (v1_2).V1, (v2_3) && (((v1_2).V0.IntVal) == ((v_1).V0.IntVal)))))
	}
end_branch_1:
	return __t1
}

func Call_Main___gopurs_localrec_6(v_1 *Constructor_Main_Cons[gopurs_runtime.Value], v1_2 *Constructor_Main_Cons[gopurs_runtime.Value], v2_3 bool) bool {
	var __t1 bool
	{
		if (v2_3) != (true) {
			__t1 = false
			goto end_branch_1
		}
	}
	{
		if v_1 == nil {
			__t1 = (v1_2 == nil) && (v2_3)
			goto end_branch_1
		}
	}
	{
		__t1 = (v_1 != nil) && ((v1_2 != nil) && (Call_Main___gopurs_localrec_6((v_1).V1, (v1_2).V1, (v2_3) && (((v1_2).V0.IntVal) == ((v_1).V0.IntVal)))))
	}
end_branch_1:
	return __t1
}

func Rebox_Main_176455803_2737593216(in *Constructor_Main_Cons[gopurs_runtime.Value]) *Constructor_Main_Cons[int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Cons[int64]{}
	out.V0 = in.V0.IntVal
	out.V1 = Rebox_Main_176455803_2737593216(in.V1)
	return out
}

func Rebox_Main_2465999344_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Main_Cons[gopurs_runtime.Value]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2495748075_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Main_Cons[int64]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2737593216_176455803(in *Constructor_Main_Cons[int64]) *Constructor_Main_Cons[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Cons[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	out.V1 = Rebox_Main_2737593216_176455803(in.V1)
	return out
}
