package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_Const() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Const)
}

func Get_Main_runConst() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_runConst)
}

var cache_Main_functorConst gopurs_runtime.Value
var once_Main_functorConst sync.Once

func Get_Main_functorConst() gopurs_runtime.Value {
	once_Main_functorConst.Do(func() {
		cache_Main_functorConst = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return v1_1
		})}))}
	})
	return cache_Main_functorConst
}

var cache_Main_example1 gopurs_runtime.Value
var once_Main_example1 sync.Once

func Get_Main_example1() gopurs_runtime.Value {
	once_Main_example1.Do(func() {
		cache_Main_example1 = gopurs_runtime.Str(gopurs_runtime.ConcatString("Do notation", " for Semigroup"))
	})
	return cache_Main_example1
}

func Get_Main_applySecond() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictApply_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_applySecond(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](dictApply_0_box))
	})
}

func Get_Main_applyConst() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_applyConst)
}

var cache_Main_applyConst1 gopurs_runtime.Value
var once_Main_applyConst1 sync.Once

func Get_Main_applyConst1() gopurs_runtime.Value {
	once_Main_applyConst1.Do(func() {
		cache_Main_applyConst1 = Call_Main_applyConst(gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](Get_Data_Semigroup_semigroupString()))})
	})
	return cache_Main_applyConst1
}

var cache_Main_example2 gopurs_runtime.Value
var once_Main_example2 sync.Once

func Get_Main_example2() gopurs_runtime.Value {
	once_Main_example2.Do(func() {
		cache_Main_example2 = gopurs_runtime.Apply2(Call_Main_applySecond(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Main_applyConst1())), gopurs_runtime.StrWithCodeUnits("Do", 2), gopurs_runtime.Apply2(Call_Main_applySecond(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Main_applyConst1())), gopurs_runtime.StrWithCodeUnits(" notation", 9), gopurs_runtime.Apply2(Call_Main_applySecond(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Main_applyConst1())), gopurs_runtime.StrWithCodeUnits(" for", 4), gopurs_runtime.StrWithCodeUnits(" Apply", 6))))
	})
	return cache_Main_example2
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(Get_Main_example1()))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(Get_Main_example2()), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_Const(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_runConst(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return v_0
}

func Call_Main_applySecond(dictApply_0 *Constructor_Control_Apply_Apply[gopurs_runtime.Value]) gopurs_runtime.Value {
	var Functor0_1_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(dictApply_0.V0, gopurs_runtime.Value{}))
	_ = Functor0_1_0
	return gopurs_runtime.Func2(func(fa_2 gopurs_runtime.Value, fb_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(Call_Control_Apply_apply(dictApply_0), gopurs_runtime.Apply2(Call_Data_Functor_go__map(Functor0_1_0), gopurs_runtime.Func2(func(v_4 gopurs_runtime.Value, x_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_5
		}), fa_2), fb_3)
	})
}

func Call_Main_applyConst(dictSemigroup_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer((&Constructor_Control_Apply_Apply[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return Get_Main_functorConst()
	}), func(_dollar___unused_1 struct{}) gopurs_runtime.Value {
		return Get_Main_functorConst()
	}), gopurs_runtime.Func2(func(v_1 gopurs_runtime.Value, v1_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(Call_Data_Semigroup_go__append(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](dictSemigroup_0)), v_1, v1_2)
	})}))}
}

func Rebox_Main_4179793454_443971153(in *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]) *Constructor_Data_Semigroup_Semigroup[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Semigroup_Semigroup[string])(unsafe.Pointer(in))
}
