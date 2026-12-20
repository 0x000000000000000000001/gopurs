package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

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

func Get_Main_X() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_X(x_0_box.IntVal))
	})
}

func Get_Main_eqList() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_eqList)
}

func Call_Main__dollar_dict_0___eq(xs_0 gopurs_runtime.Value, ys_1 gopurs_runtime.Value) bool {
	return Call_Main___gopurs_localrec_3(gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](xs_0), gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](ys_1), true)
}

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_dict_0___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_dict_0
}

var cache_Main_patternSimple gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_patternSimple() gopurs_runtime.Value {
	return cache_Main_patternSimple
}

func Get_Main_patternDoSimple() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

var cache_Main_patternNewtype gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_patternNewtype() gopurs_runtime.Value {
	return cache_Main_patternNewtype
}

func Get_Main_patternDoNewtype() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

var cache_Main_patternData gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_patternData() gopurs_runtime.Value {
	return cache_Main_patternData
}

var cache_Main_patternDataIgnored gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_patternDataIgnored() gopurs_runtime.Value {
	return cache_Main_patternDataIgnored
}

func Get_Main_patternDoData() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

func Get_Main_patternDoDataIgnored() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

var cache_Main_patternArray gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_patternArray() gopurs_runtime.Value {
	return cache_Main_patternArray
}

func Get_Main_patternDoArray() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

var cache_Main_patternMultiple gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_patternMultiple() gopurs_runtime.Value {
	return cache_Main_patternMultiple
}

func Get_Main_patternDoMultiple() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

var cache_Main_patternMultipleWithNormal gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_patternMultipleWithNormal() gopurs_runtime.Value {
	return cache_Main_patternMultipleWithNormal
}

func Get_Main_patternDoMultipleWithNormal() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

var cache_Main_patternWithParens gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_patternWithParens() gopurs_runtime.Value {
	return cache_Main_patternWithParens
}

func Get_Main_patternDoWithParens() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

var cache_Main_patternWithNamedBinder gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_patternWithNamedBinder() gopurs_runtime.Value {
	return cache_Main_patternWithNamedBinder
}

func Get_Main_patternDoWithNamedBinder() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

var cache_Main_patternWithInfixOp gopurs_runtime.Value
var once_Main_patternWithInfixOp sync.Once

func Get_Main_patternWithInfixOp() gopurs_runtime.Value {
	once_Main_patternWithInfixOp.Do(func() {
		cache_Main_patternWithInfixOp = gopurs_runtime.Bool(Call_Main___gopurs_localrec_5((&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(2)), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(3)), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(4)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)})})}), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(2)), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(3)), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(4)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)})})}), true))
	})
	return cache_Main_patternWithInfixOp
}

func Get_Main_patternDoWithInfixOp() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_1_2 := Call_Main___gopurs_localrec_7((&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(2)), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(3)), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(4)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)})})}), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(2)), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(3)), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(4)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)})})}), true)
		return gopurs_runtime.Bool(__local_var_1_2)
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "simple variable pattern"
		__ffi_effect_arg_2 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_1, __ffi_effect_arg_2)
		__ffi_effect_arg_4 := "simple variable pattern with do"
		__ffi_effect_arg_5 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_4, __ffi_effect_arg_5)
		__ffi_effect_arg_7 := "constructor pattern (newtype)"
		__ffi_effect_arg_8 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_7, __ffi_effect_arg_8)
		__ffi_effect_arg_10 := "constructor pattern (newtype) with do"
		__ffi_effect_arg_11 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_10, __ffi_effect_arg_11)
		__ffi_effect_arg_13 := "constructor pattern (data)"
		__ffi_effect_arg_14 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_13, __ffi_effect_arg_14)
		__ffi_effect_arg_16 := "constructor pattern with ignorances"
		__ffi_effect_arg_17 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_16, __ffi_effect_arg_17)
		__ffi_effect_arg_19 := "constructor pattern (data) with do"
		__ffi_effect_arg_20 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_19, __ffi_effect_arg_20)
		__ffi_effect_arg_22 := "constructor pattern with ignorances and do"
		__ffi_effect_arg_23 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_22, __ffi_effect_arg_23)
		__ffi_effect_arg_25 := "array pattern"
		__ffi_effect_arg_26 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_25, __ffi_effect_arg_26)
		__ffi_effect_arg_28 := "array pattern with do"
		__ffi_effect_arg_29 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_28, __ffi_effect_arg_29)
		__ffi_effect_arg_31 := "multiple patterns"
		__ffi_effect_arg_32 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_31, __ffi_effect_arg_32)
		__ffi_effect_arg_34 := "multiple patterns with do"
		__ffi_effect_arg_35 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_34, __ffi_effect_arg_35)
		__ffi_effect_arg_37 := "multiple patterns with normal let's"
		__ffi_effect_arg_38 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_37, __ffi_effect_arg_38)
		__ffi_effect_arg_40 := "multiple patterns with normal let's and do"
		__ffi_effect_arg_41 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_40, __ffi_effect_arg_41)
		__ffi_effect_arg_43 := "multiple patterns with parens"
		__ffi_effect_arg_44 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_43, __ffi_effect_arg_44)
		__ffi_effect_arg_46 := "multiple patterns with parens and do"
		__ffi_effect_arg_47 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_46, __ffi_effect_arg_47)
		__ffi_effect_arg_49 := "multiple patterns with named binder"
		__ffi_effect_arg_50 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_49, __ffi_effect_arg_50)
		__ffi_effect_arg_52 := "multiple patterns with named binder and do"
		__ffi_effect_arg_53 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_52, __ffi_effect_arg_53)
		__ffi_effect_arg_55 := "pattern with infix operator"
		__ffi_effect_arg_56 := (Get_Main_patternWithInfixOp().IntVal) != (0)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_55, __ffi_effect_arg_56)
		__local_var_20_58 := gopurs_runtime.Apply(Get_Main_patternDoWithInfixOp(), gopurs_runtime.Value{})
		__ffi_effect_arg_60 := "pattern with infix operator and do"
		__ffi_effect_arg_61 := (__local_var_20_58.IntVal) != (0)
		_unused109_20_57 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_60, __ffi_effect_arg_61)
		_ = _unused109_20_57
		__ffi_effect_arg_63 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_63)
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

func Call_Main___gopurs_localrec_1(__cap_0 gopurs_runtime.Value, _dollar_clause0_4 *Constructor_Main_Cons[gopurs_runtime.Value], _dollar_clause1_5 *Constructor_Main_Cons[gopurs_runtime.Value], _dollar_clause2_6 bool) bool {
	{
		if (_dollar_clause2_6) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_4 == nil {
			return (_dollar_clause1_5 == nil) && (_dollar_clause2_6)
		}
	}
	{
		return (_dollar_clause0_4 != nil) && ((_dollar_clause1_5 != nil) && (Call_Main___gopurs_localrec_1(__cap_0, (_dollar_clause0_4).V1, (_dollar_clause1_5).V1, (_dollar_clause2_6) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__cap_0, "eq"), (_dollar_clause1_5).V0, (_dollar_clause0_4).V0).IntVal) != (0)))))
	}
}

func Call_Main_eqList(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2465999344_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Main_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(xs_1 gopurs_runtime.Value, ys_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main___gopurs_localrec_1(dict_0_0, gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](xs_1), gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](ys_2), true))
	})})))}
}

func Call_Main___gopurs_localrec_3(_dollar_clause0_3 *Constructor_Main_Cons[gopurs_runtime.Value], _dollar_clause1_4 *Constructor_Main_Cons[gopurs_runtime.Value], _dollar_clause2_5 bool) bool {
	{
		if (_dollar_clause2_5) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_3 == nil {
			return (_dollar_clause1_4 == nil) && (_dollar_clause2_5)
		}
	}
	{
		return (_dollar_clause0_3 != nil) && ((_dollar_clause1_4 != nil) && (Call_Main___gopurs_localrec_3((_dollar_clause0_3).V1, (_dollar_clause1_4).V1, (_dollar_clause2_5) && (((_dollar_clause1_4).V0.IntVal) == ((_dollar_clause0_3).V0.IntVal)))))
	}
}

func Call_Main___gopurs_localrec_5(_dollar_clause0_1 *Constructor_Main_Cons[gopurs_runtime.Value], _dollar_clause1_2 *Constructor_Main_Cons[gopurs_runtime.Value], _dollar_clause2_3 bool) bool {
	{
		if (_dollar_clause2_3) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_1 == nil {
			return (_dollar_clause1_2 == nil) && (_dollar_clause2_3)
		}
	}
	{
		return (_dollar_clause0_1 != nil) && ((_dollar_clause1_2 != nil) && (Call_Main___gopurs_localrec_5((_dollar_clause0_1).V1, (_dollar_clause1_2).V1, (_dollar_clause2_3) && (((_dollar_clause1_2).V0.IntVal) == ((_dollar_clause0_1).V0.IntVal)))))
	}
}

func Call_Main___gopurs_localrec_7(_dollar_clause0_1 *Constructor_Main_Cons[gopurs_runtime.Value], _dollar_clause1_2 *Constructor_Main_Cons[gopurs_runtime.Value], _dollar_clause2_3 bool) bool {
	{
		if (_dollar_clause2_3) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_1 == nil {
			return (_dollar_clause1_2 == nil) && (_dollar_clause2_3)
		}
	}
	{
		return (_dollar_clause0_1 != nil) && ((_dollar_clause1_2 != nil) && (Call_Main___gopurs_localrec_7((_dollar_clause0_1).V1, (_dollar_clause1_2).V1, (_dollar_clause2_3) && (((_dollar_clause1_2).V0.IntVal) == ((_dollar_clause0_1).V0.IntVal)))))
	}
}

func Rebox_Main_2465999344_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Main_Cons[gopurs_runtime.Value]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}
