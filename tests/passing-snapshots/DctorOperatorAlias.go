package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_get3() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_get3(v_0_box, gopurs_runtime.CoerceToStruct[Constructor_List_Cons[gopurs_runtime.Value]](v1_1_box))
	})
}

func Get_Main_get3__1718674842() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_get3__1718674842(v_0_box.FloatVal(), Rebox_Main_2855836466_3211731498(gopurs_runtime.CoerceToStruct[Constructor_List_Cons[gopurs_runtime.Value]](v1_1_box))))
	})
}

func Get_Main_get2() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_get2(v_0_box, gopurs_runtime.CoerceToStruct[Constructor_List_Cons[gopurs_runtime.Value]](v1_1_box))
	})
}

func Get_Main_get2__2795389194() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_get2__2795389194(v_0_box.IntVal, Rebox_Main_2855836466_3483143753(gopurs_runtime.CoerceToStruct[Constructor_List_Cons[gopurs_runtime.Value]](v1_1_box))))
	})
}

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

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("Incorrect result!", 17), gopurs_runtime.Bool(true))
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = __local_var_1_1
		__local_var_2_2 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("Incorrect result!", 17), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_2_2
		__local_var_3_3 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("Incorrect result!", 17), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_3_3
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_get3(v_0 gopurs_runtime.Value, v1_1 *Constructor_List_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
	var __t2 gopurs_runtime.Value
	{
		var __t_and_1 bool = false
		if v1_1 != nil {
			var __t_tag_0 *Constructor_List_Cons[gopurs_runtime.Value] = (v1_1).V1
			_ = __t_tag_0
			__t_and_1 = (__t_tag_0 != nil)
		}
		if __t_and_1 {
			__t2 = ((v1_1).V1).V0
			goto end_branch_2
		}
	}
	{
		__t2 = v_0
	}
end_branch_2:
	return __t2
}

func Call_Main_get3__1718674842(v_0 float64, v1_1 *Constructor_List_Cons[float64]) float64 {
	var __t2 float64
	{
		var __t_and_1 bool = false
		if v1_1 != nil {
			var __t_tag_0 *Constructor_List_Cons[float64] = (v1_1).V1
			_ = __t_tag_0
			__t_and_1 = (__t_tag_0 != nil)
		}
		if __t_and_1 {
			__t2 = ((v1_1).V1).V0
			goto end_branch_2
		}
	}
	{
		__t2 = v_0
	}
end_branch_2:
	return __t2
}

func Call_Main_get2(v_0 gopurs_runtime.Value, v1_1 *Constructor_List_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
	var __t2 gopurs_runtime.Value
	{
		var __t_and_1 bool = false
		if v1_1 != nil {
			var __t_tag_0 *Constructor_List_Cons[gopurs_runtime.Value] = (v1_1).V1
			_ = __t_tag_0
			__t_and_1 = (__t_tag_0 != nil)
		}
		if __t_and_1 {
			__t2 = ((v1_1).V1).V0
			goto end_branch_2
		}
	}
	{
		__t2 = v_0
	}
end_branch_2:
	return __t2
}

func Call_Main_get2__2795389194(v_0 int64, v1_1 *Constructor_List_Cons[int64]) int64 {
	var __t2 int64
	{
		var __t_and_1 bool = false
		if v1_1 != nil {
			var __t_tag_0 *Constructor_List_Cons[int64] = (v1_1).V1
			_ = __t_tag_0
			__t_and_1 = (__t_tag_0 != nil)
		}
		if __t_and_1 {
			__t2 = ((v1_1).V1).V0
			goto end_branch_2
		}
	}
	{
		__t2 = v_0
	}
end_branch_2:
	return __t2
}

func Call_Main_get1(y_0 gopurs_runtime.Value, xs_1 *Constructor_List_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
	var __t2 gopurs_runtime.Value
	{
		var __t_and_1 bool = false
		if xs_1 != nil {
			var __t_tag_0 *Constructor_List_Cons[gopurs_runtime.Value] = (xs_1).V1
			_ = __t_tag_0
			__t_and_1 = (__t_tag_0 != nil)
		}
		if __t_and_1 {
			__t2 = ((xs_1).V1).V0
			goto end_branch_2
		}
	}
	{
		__t2 = y_0
	}
end_branch_2:
	return __t2
}

func Call_Main_get1__2795389194(y_0 int64, xs_1 *Constructor_List_Cons[int64]) int64 {
	var __t2 int64
	{
		var __t_and_1 bool = false
		if xs_1 != nil {
			var __t_tag_0 *Constructor_List_Cons[int64] = (xs_1).V1
			_ = __t_tag_0
			__t_and_1 = (__t_tag_0 != nil)
		}
		if __t_and_1 {
			__t2 = ((xs_1).V1).V0
			goto end_branch_2
		}
	}
	{
		__t2 = y_0
	}
end_branch_2:
	return __t2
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
