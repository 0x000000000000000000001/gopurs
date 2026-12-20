package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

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
		cache_Main_protectedInt = gopurs_runtime.Value{Type: 9, IntVal: 2242194644, UnsafePtr: unsafe.Pointer((&Constructor_Main_Protected[gopurs_runtime.Value]{1, uint32(1097047119)}))}
	})
	return cache_Main_protectedInt
}

var cache_Main_protectedString gopurs_runtime.Value
var once_Main_protectedString sync.Once

func Get_Main_protectedString() gopurs_runtime.Value {
	once_Main_protectedString.Do(func() {
		cache_Main_protectedString = gopurs_runtime.Value{Type: 9, IntVal: 2242194644, UnsafePtr: unsafe.Pointer((&Constructor_Main_Protected[gopurs_runtime.Value]{1, uint32(4067170750)}))}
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

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", Call_Main_isSafe(gopurs_runtime.Value{Type: 9, IntVal: 2242194644, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Main_Protected[gopurs_runtime.Value]](Get_Main_protectedInt()))}), gopurs_runtime.Bool(true)))
		_unused4_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused4_1_1
		_unused9_2_2 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", Call_Main_isSafe(gopurs_runtime.Value{Type: 9, IntVal: 2242194644, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Main_Protected[gopurs_runtime.Value]](Get_Main_protectedString()))}), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused9_2_2
		__ffi_effect_arg_4 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_4)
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

func Call_Main_priority(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "priority")
}

func Call_Main_isSafe(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	var __t_tag_0 uint32 = uint32(Call_Main_priority(dict_0_0).IntVal)
	_ = __t_tag_0
	return gopurs_runtime.Bool((uint32(__t_tag_0) == 1097047119))
}
