package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_Protected_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2242194644, UnsafePtr: unsafe.Pointer(Call_Main_Protected_dollar_Dict(func() struct {
			P_priority uint32
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_priority uint32
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "priority" {
					clone.P_priority = uint32(recordProjection_data.V0.IntVal)
					return clone
				}
			}
			clone.P_priority = uint32(gopurs_runtime.RecordGet(orig, "priority").IntVal)
			return clone
		}()))}
	})
}

func Get_Main_priority() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_priority)
}

var cache_Main_Fast gopurs_runtime.Value
var once_Main_Fast sync.Once

func Get_Main_Fast() gopurs_runtime.Value {
	once_Main_Fast.Do(func() {
		cache_Main_Fast = gopurs_runtime.Value{Type: 9, IntVal: int64(4067170750), UnsafePtr: nil}
	})
	return cache_Main_Fast
}

var cache_Main_Safe gopurs_runtime.Value
var once_Main_Safe sync.Once

func Get_Main_Safe() gopurs_runtime.Value {
	once_Main_Safe.Do(func() {
		cache_Main_Safe = gopurs_runtime.Value{Type: 9, IntVal: int64(1097047119), UnsafePtr: nil}
	})
	return cache_Main_Safe
}

var cache_Main_protectedInt gopurs_runtime.Value
var once_Main_protectedInt sync.Once

func Get_Main_protectedInt() gopurs_runtime.Value {
	once_Main_protectedInt.Do(func() {
		cache_Main_protectedInt = gopurs_runtime.Value{Type: 9, IntVal: 2242194644, UnsafePtr: unsafe.Pointer(Rebox_Main_3555759771_48729792((&Constructor_Main_Protected[int64]{1, uint32(1097047119)})))}
	})
	return cache_Main_protectedInt
}

var cache_Main_protectedString gopurs_runtime.Value
var once_Main_protectedString sync.Once

func Get_Main_protectedString() gopurs_runtime.Value {
	once_Main_protectedString.Do(func() {
		cache_Main_protectedString = gopurs_runtime.Value{Type: 9, IntVal: 2242194644, UnsafePtr: unsafe.Pointer(Rebox_Main_2202314751_48729792((&Constructor_Main_Protected[string]{1, uint32(4067170750)})))}
	})
	return cache_Main_protectedString
}

func Call_Main_derived_Eq_13___eq(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) bool {
	{
		var __t_tag_0 uint32 = uint32(_dollar_x_0.IntVal)
		_ = __t_tag_0
		if uint32(__t_tag_0) == 4067170750 {
			var __t_tag_1 uint32 = uint32(_dollar_y_1.IntVal)
			_ = __t_tag_1
			return (uint32(__t_tag_1) == 4067170750)
		}
	}
	{
		var __t_tag_2 uint32 = uint32(_dollar_x_0.IntVal)
		_ = __t_tag_2
		var __t_and_4 bool = false
		if uint32(__t_tag_2) == 1097047119 {
			var __t_tag_3 uint32 = uint32(_dollar_y_1.IntVal)
			_ = __t_tag_3
			__t_and_4 = (uint32(__t_tag_3) == 1097047119)
		}
		return __t_and_4
	}
}

var cache_Main_derived_Eq_13 gopurs_runtime.Value
var once_Main_derived_Eq_13 sync.Once

func Get_Main_derived_Eq_13() gopurs_runtime.Value {
	once_Main_derived_Eq_13.Do(func() {
		cache_Main_derived_Eq_13 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_derived_Eq_13___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_derived_Eq_13
}

func Get_Main_isSafe() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_isSafe)
}

var cache_Main_isSafe__620245641 gopurs_runtime.Value
var once_Main_isSafe__620245641 sync.Once

func Get_Main_isSafe__620245641() gopurs_runtime.Value {
	once_Main_isSafe__620245641.Do(func() {
		cache_Main_isSafe__620245641 = func() gopurs_runtime.Value {
			var __t_tag_0 uint32 = uint32(Call_Main_priority(gopurs_runtime.Value{Type: 9, IntVal: 2242194644, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Main_Protected[gopurs_runtime.Value]](Get_Main_protectedInt()))}).IntVal)
			_ = __t_tag_0
			return gopurs_runtime.Bool((uint32(__t_tag_0) == 1097047119))
		}()
	})
	return cache_Main_isSafe__620245641
}

var cache_Main_isSafe__639799945 gopurs_runtime.Value
var once_Main_isSafe__639799945 sync.Once

func Get_Main_isSafe__639799945() gopurs_runtime.Value {
	once_Main_isSafe__639799945.Do(func() {
		cache_Main_isSafe__639799945 = func() gopurs_runtime.Value {
			var __t_tag_0 uint32 = uint32(Call_Main_priority(gopurs_runtime.Value{Type: 9, IntVal: 2242194644, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Main_Protected[gopurs_runtime.Value]](Get_Main_protectedString()))}).IntVal)
			_ = __t_tag_0
			return gopurs_runtime.Bool((uint32(__t_tag_0) == 1097047119))
		}()
	})
	return cache_Main_isSafe__639799945
}

var cache_Main__dollar_cse_2 gopurs_runtime.Value
var once_Main__dollar_cse_2 sync.Once

func Get_Main__dollar_cse_2() gopurs_runtime.Value {
	once_Main__dollar_cse_2.Do(func() {
		cache_Main__dollar_cse_2 = gopurs_runtime.Bool((Get_Main_isSafe__639799945().IntVal) != (0))
	})
	return cache_Main__dollar_cse_2
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		var __t1 string
		{
			if (Get_Main_isSafe__620245641().IntVal) != (0) {
				__t1 = "Expected: true\x0aActual:   true"
				goto end_branch_1
			}
		}
		{
			__t1 = "Expected: true\x0aActual:   false"
		}
	end_branch_1:
		message_0_0 := __t1
		__local_var_1_2 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_0_0))
		_ = __local_var_1_2
		var __t4 gopurs_runtime.Value
		{
			if ((Get_Main_isSafe__620245641().IntVal) != (0)) != (true) {
				__t4 = __local_var_1_2
				goto end_branch_4
			}
		}
		{
			if (Get_Main_isSafe__620245641().IntVal) != (0) {
				__t4 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					return Get_Data_Unit_unit()
				})
				goto end_branch_4
			}
		}
		{
			__t4 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_4:
		__local_var_2_3 := __t4
		_unused21_3_6 := gopurs_runtime.Apply(__local_var_2_3, gopurs_runtime.Value{})
		_ = _unused21_3_6
		__ffi_effect_arg_8 := message_0_0
		__ffi_effect_arg_9 := (Get_Main_isSafe__620245641().IntVal) != (0)
		_unused4_3_5 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_8, __ffi_effect_arg_9)
		_ = _unused4_3_5
		var __t11 string
		{
			if (Get_Main__dollar_cse_2().IntVal) != (0) {
				__t11 = "Expected: false\x0aActual:   true"
				goto end_branch_11
			}
		}
		{
			__t11 = "Expected: false\x0aActual:   false"
		}
	end_branch_11:
		message_4_10 := __t11
		result_5_12 := ((Get_Main__dollar_cse_2().IntVal) != (0)) != (true)
		_ = result_5_12
		__local_var_6_13 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_10))
		_ = __local_var_6_13
		var __t16 gopurs_runtime.Value
		if (result_5_12) != (true) {
			__t16 = gopurs_runtime.Apply(__local_var_6_13, gopurs_runtime.Value{})
		} else {
			__t16 = Get_Data_Unit_unit()
		}
		_unused21_7_15 := __t16
		_ = _unused21_7_15
		__ffi_effect_arg_18 := message_4_10
		__ffi_effect_arg_19 := result_5_12
		_unused9_7_14 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_18, __ffi_effect_arg_19)
		_ = _unused9_7_14
		__ffi_effect_arg_21 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_21)
	})
}

type Constructor_Main_Fast struct {
	Rc uint32
}

type Constructor_Main_Safe struct {
	Rc uint32
}

type Constructor_Main_Protected[T_a any] struct {
	Rc uint32
	V0 uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00500072006f007400650063007400650064
func init() {
	gopurs_runtime.StructGetters[2242194644] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Main_Protected[gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "priority":
			return gopurs_runtime.Value{Type: 9, IntVal: int64(c.V0)}
		default:
			panic("Key not found in dictionary Constructor_Main_Protected: " + key)
		}
	}
}

func Call_Main_Protected_dollar_Dict(x_0 struct {
	P_priority uint32
}) *Constructor_Main_Protected[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Protected[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Value{Type: 9, IntVal: int64(orig.P_priority), UnsafePtr: nil})
	}())
}

func Call_Main_priority(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "priority")
}

func Call_Main_isSafe(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	var __t_tag_0 uint32 = uint32(Call_Main_priority(dict_0_0).IntVal)
	_ = __t_tag_0
	return gopurs_runtime.Bool((uint32(__t_tag_0) == 1097047119))
}

func Rebox_Main_2202314751_48729792(in *Constructor_Main_Protected[string]) *Constructor_Main_Protected[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_Protected[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3555759771_48729792(in *Constructor_Main_Protected[int64]) *Constructor_Main_Protected[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_Protected[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_48729792_2202314751(in *Constructor_Main_Protected[gopurs_runtime.Value]) *Constructor_Main_Protected[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_Protected[string])(unsafe.Pointer(in))
}

func Rebox_Main_48729792_3555759771(in *Constructor_Main_Protected[gopurs_runtime.Value]) *Constructor_Main_Protected[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_Protected[int64])(unsafe.Pointer(in))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("priority")
