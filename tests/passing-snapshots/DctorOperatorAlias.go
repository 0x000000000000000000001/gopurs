package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_get1() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(y_0_box gopurs_runtime.Value, xs_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_get1(y_0_box, gopurs_runtime.CoerceToStruct[Constructor_List_Cons[gopurs_runtime.Value]](xs_1_box))
	})
}

func Get_Main_get1__2795389194() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(y_0_box gopurs_runtime.Value, xs_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_get1__2795389194(y_0_box.IntVal, Rebox_Main_2855836466_3483143753(gopurs_runtime.CoerceToStruct[Constructor_List_Cons[gopurs_runtime.Value]](xs_1_box))))
	})
}

func Get_Main_get2() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_get2(_dollar_clause0_0_box, gopurs_runtime.CoerceToStruct[Constructor_List_Cons[gopurs_runtime.Value]](_dollar_clause1_1_box))
	})
}

func Get_Main_get2__2795389194() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_get2__2795389194(_dollar_clause0_0_box.IntVal, Rebox_Main_2855836466_3483143753(gopurs_runtime.CoerceToStruct[Constructor_List_Cons[gopurs_runtime.Value]](_dollar_clause1_1_box))))
	})
}

func Get_Main_get3() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_get3(_dollar_clause0_0_box, gopurs_runtime.CoerceToStruct[Constructor_List_Cons[gopurs_runtime.Value]](_dollar_clause1_1_box))
	})
}

func Get_Main_get3__1718674842() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_get3__1718674842(_dollar_clause0_0_box.FloatVal(), Rebox_Main_2855836466_3211731498(gopurs_runtime.CoerceToStruct[Constructor_List_Cons[gopurs_runtime.Value]](_dollar_clause1_1_box))))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "Incorrect result!"
		__ffi_effect_arg_2 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_1, __ffi_effect_arg_2)
		__ffi_effect_arg_4 := "Incorrect result!"
		__ffi_effect_arg_5 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_4, __ffi_effect_arg_5)
		__ffi_effect_arg_7 := "Incorrect result!"
		__ffi_effect_arg_8 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_7, __ffi_effect_arg_8)
		__ffi_effect_arg_10 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_10)
	})
}

func Call_Main_get1(y_0 gopurs_runtime.Value, xs_1 *Constructor_List_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
	{
		var __t_and_1 bool = false
		if xs_1 != nil {
			var __t_tag_0 *Constructor_List_Cons[gopurs_runtime.Value] = (xs_1).V1
			_ = __t_tag_0
			__t_and_1 = (__t_tag_0 != nil)
		}
		if __t_and_1 {
			return ((xs_1).V1).V0
		}
	}
	{
		return y_0
	}
}

func Call_Main_get1__2795389194(y_0 int64, xs_1 *Constructor_List_Cons[int64]) int64 {
	{
		var __t_and_1 bool = false
		if xs_1 != nil {
			var __t_tag_0 *Constructor_List_Cons[int64] = (xs_1).V1
			_ = __t_tag_0
			__t_and_1 = (__t_tag_0 != nil)
		}
		if __t_and_1 {
			return ((xs_1).V1).V0
		}
	}
	{
		return y_0
	}
}

func Call_Main_get2(_dollar_clause0_0 gopurs_runtime.Value, _dollar_clause1_1 *Constructor_List_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
	{
		var __t_and_1 bool = false
		if _dollar_clause1_1 != nil {
			var __t_tag_0 *Constructor_List_Cons[gopurs_runtime.Value] = (_dollar_clause1_1).V1
			_ = __t_tag_0
			__t_and_1 = (__t_tag_0 != nil)
		}
		if __t_and_1 {
			return ((_dollar_clause1_1).V1).V0
		}
	}
	{
		return _dollar_clause0_0
	}
}

func Call_Main_get2__2795389194(_dollar_clause0_0 int64, _dollar_clause1_1 *Constructor_List_Cons[int64]) int64 {
	{
		var __t_and_1 bool = false
		if _dollar_clause1_1 != nil {
			var __t_tag_0 *Constructor_List_Cons[int64] = (_dollar_clause1_1).V1
			_ = __t_tag_0
			__t_and_1 = (__t_tag_0 != nil)
		}
		if __t_and_1 {
			return ((_dollar_clause1_1).V1).V0
		}
	}
	{
		return _dollar_clause0_0
	}
}

func Call_Main_get3(_dollar_clause0_0 gopurs_runtime.Value, _dollar_clause1_1 *Constructor_List_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
	{
		var __t_and_1 bool = false
		if _dollar_clause1_1 != nil {
			var __t_tag_0 *Constructor_List_Cons[gopurs_runtime.Value] = (_dollar_clause1_1).V1
			_ = __t_tag_0
			__t_and_1 = (__t_tag_0 != nil)
		}
		if __t_and_1 {
			return ((_dollar_clause1_1).V1).V0
		}
	}
	{
		return _dollar_clause0_0
	}
}

func Call_Main_get3__1718674842(_dollar_clause0_0 float64, _dollar_clause1_1 *Constructor_List_Cons[float64]) float64 {
	{
		var __t_and_1 bool = false
		if _dollar_clause1_1 != nil {
			var __t_tag_0 *Constructor_List_Cons[float64] = (_dollar_clause1_1).V1
			_ = __t_tag_0
			__t_and_1 = (__t_tag_0 != nil)
		}
		if __t_and_1 {
			return ((_dollar_clause1_1).V1).V0
		}
	}
	{
		return _dollar_clause0_0
	}
}

func Rebox_Main_2855836466_3211731498(in *Constructor_List_Cons[gopurs_runtime.Value]) *Constructor_List_Cons[float64] {
	if in == nil {
		return nil
	}
	out := &Constructor_List_Cons[float64]{}
	out.V0 = in.V0.FloatVal()
	out.V1 = Rebox_Main_2855836466_3211731498(in.V1)
	return out
}

func Rebox_Main_2855836466_3483143753(in *Constructor_List_Cons[gopurs_runtime.Value]) *Constructor_List_Cons[int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_List_Cons[int64]{}
	out.V0 = in.V0.IntVal
	out.V1 = Rebox_Main_2855836466_3483143753(in.V1)
	return out
}
