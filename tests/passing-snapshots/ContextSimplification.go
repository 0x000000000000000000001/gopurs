package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_compose gopurs_runtime.Value
var once_Main_compose sync.Once

func Get_Main_compose() gopurs_runtime.Value {
	once_Main_compose.Do(func() {
		cache_Main_compose = gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()).V0
	})
	return cache_Main_compose
}

var cache_Main_compose1 gopurs_runtime.Value
var once_Main_compose1 sync.Once

func Get_Main_compose1() gopurs_runtime.Value {
	once_Main_compose1.Do(func() {
		cache_Main_compose1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()).V0
	})
	return cache_Main_compose1
}

func Get_Main_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatString()
}

func Get_Main_shout() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictShow_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_shout(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](dictShow_0_box))
	})
}

func Get_Main_usesShowTwice() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictShow_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_usesShowTwice(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](dictShow_0_box))
	})
}

func Get_Main_usesShowTwice__1840873002() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_usesShowTwice__1840873002((__eta_norm_1_0_box.IntVal) != (0), __eta_norm_0_1_box.StrVal())
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_1_0 := Exec_Main_usesShowTwice__1840873002(true, "Test")
		_ = _dollar___unused_1_0
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_shout(dictShow_0 *Constructor_Data_Show_Show[gopurs_runtime.Value]) gopurs_runtime.Value {
	__local_var_1_0 := Call_Data_Show_show(dictShow_0)
	return gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.Apply(__local_var_1_0, x_2).StrVal(), "!")))
	})
}

//go:noinline
func Call_Main___gopurs_cold_branch_0(cold_arg_0 *Constructor_Data_Show_Show[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Console_logShow(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(cold_arg_0)})
}

func Call_Main_usesShowTwice(dictShow_0 *Constructor_Data_Show_Show[gopurs_runtime.Value]) gopurs_runtime.Value {
	shout1_1_0 := Call_Main_shout(dictShow_0)
	_ = shout1_1_0
	return gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
		{
			if (v_2.IntVal) != (0) {
				return shout1_1_0
			}
		}
		return Call_Main___gopurs_cold_branch_0(dictShow_0)
	})
}

func Exec_Main_usesShowTwice__1840873002(__eta_norm_1_0 bool, __eta_norm_0_1 string) gopurs_runtime.Value {
	if __eta_norm_1_0 {
		return gopurs_runtime.Apply2(Call_Main_shout(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.Str(__eta_norm_0_1), gopurs_runtime.Value{})
	} else {
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowStringImpl(__eta_norm_0_1)), gopurs_runtime.Value{})
	}
}

func Call_Main_usesShowTwice__1840873002(__eta_norm_1_0 bool, __eta_norm_0_1 string) gopurs_runtime.Value {
	if __eta_norm_1_0 {
		return gopurs_runtime.Apply(Call_Main_shout(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.Str(__eta_norm_0_1))
	} else {
		return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowStringImpl(__eta_norm_0_1)))
	}
}

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
}
