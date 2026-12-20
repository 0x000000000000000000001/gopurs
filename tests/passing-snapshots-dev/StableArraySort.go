package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	slices "slices"
	sync "sync"
)

var cache_Main_sortEntries gopurs_runtime.Value
var once_Main_sortEntries sync.Once

func Get_Main_sortEntries() gopurs_runtime.Value {
	once_Main_sortEntries.Do(func() {
		cache_Main_sortEntries = gopurs_runtime.Apply(Get_Data_Array_sortBy(), gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: int64(func(ordCmp_x_0 int64, ordCmp_y_0 int64) uint32 {
				if (ordCmp_x_0) < (ordCmp_y_0) {
					return uint32(1527465420)
				}
				if (ordCmp_x_0) == (ordCmp_y_0) {
					return uint32(902936544)
				}
				return uint32(380165415)
			}(gopurs_runtime.RecordGet(x_0, "key").IntVal, gopurs_runtime.RecordGet(y_1, "key").IntVal)), UnsafePtr: nil}
		}))
	})
	return cache_Main_sortEntries
}

var cache_Main_defaultContext gopurs_runtime.Value
var once_Main_defaultContext sync.Once

func Get_Main_defaultContext() gopurs_runtime.Value {
	once_Main_defaultContext.Do(func() {
		cache_Main_defaultContext = gopurs_runtime.RecordDict4("bound", "depth", "options", "tcoIdent", gopurs_runtime.Int(int64(0)), gopurs_runtime.Int(int64(0)), gopurs_runtime.RecordDict1("isTail", gopurs_runtime.Bool(false)), gopurs_runtime.Bool(false))
	})
	return cache_Main_defaultContext
}

func Get_Main_updateContext() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_updateContext(value_0_box.IntVal)
	})
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(name_0_box gopurs_runtime.Value, condition_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(name_0_box.StrVal(), (condition_1_box.IntVal) != (0))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		input_0_0 := gopurs_runtime.Array3(gopurs_runtime.RecordDict2("key", "name", gopurs_runtime.Int(int64(2)), gopurs_runtime.StrWithCodeUnits("new", 3)), gopurs_runtime.RecordDict2("key", "name", gopurs_runtime.Int(int64(2)), gopurs_runtime.StrWithCodeUnits("old", 3)), gopurs_runtime.RecordDict2("key", "name", gopurs_runtime.Int(int64(1)), gopurs_runtime.StrWithCodeUnits("first", 5)))
		_ = input_0_0
		var __t6 string
		{
			arrayIntrinsic_arg_2 := func(_dollar_w0_1 gopurs_runtime.Value) string {
				return gopurs_runtime.RecordGet(_dollar_w0_1, "name").StrVal()
			}
			_ = arrayIntrinsic_arg_2
			arrayIntrinsic_arg_3 := gopurs_runtime.Apply(Get_Main_sortEntries(), input_0_0)
			_ = arrayIntrinsic_arg_3
			arrayEq_arg_4 := func() []string {
				arr_val_arrayMap4 := arrayIntrinsic_arg_3
				_ = arr_val_arrayMap4
				arr_go_arrayMap4 := gopurs_runtime.ArrayValues(arr_val_arrayMap4)
				_ = arr_go_arrayMap4
				res_go_arrayMap4 := make([]string, len(arr_go_arrayMap4))
				for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
					res_go_arrayMap4[i_arrayMap4] = arrayIntrinsic_arg_2(v_arrayMap4)
				}
				return res_go_arrayMap4
			}()
			_ = arrayEq_arg_4
			arrayEq_arg_5 := []string{"first", "new", "old"}
			_ = arrayEq_arg_5
			if func() bool {
				arrayEq_leftValue := arrayEq_arg_4
				arrayEq_rightValue := arrayEq_arg_5
				arrayEq_left_6 := arrayEq_leftValue
				_ = arrayEq_left_6
				arrayEq_right_6 := arrayEq_rightValue
				_ = arrayEq_right_6
				return slices.Equal(arrayEq_left_6, arrayEq_right_6)
				return true
			}() {
				__t6 = "stable duplicate keys"
				goto end_branch_6
			}
		}
		{
			__t6 = "Fail: stable duplicate keys"
		}
	end_branch_6:
		__ffi_effect_arg_7 := __t6
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
		var __t13 string
		{
			arrayIntrinsic_arg_9 := func(_dollar_w0_3 gopurs_runtime.Value) string {
				return gopurs_runtime.RecordGet(_dollar_w0_3, "name").StrVal()
			}
			_ = arrayIntrinsic_arg_9
			arrayIntrinsic_arg_10 := input_0_0
			_ = arrayIntrinsic_arg_10
			arrayEq_arg_11 := func() []string {
				arr_val_arrayMap5 := arrayIntrinsic_arg_10
				_ = arr_val_arrayMap5
				arr_go_arrayMap5 := gopurs_runtime.ArrayValues(arr_val_arrayMap5)
				_ = arr_go_arrayMap5
				res_go_arrayMap5 := make([]string, len(arr_go_arrayMap5))
				for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
					res_go_arrayMap5[i_arrayMap5] = arrayIntrinsic_arg_9(v_arrayMap5)
				}
				return res_go_arrayMap5
			}()
			_ = arrayEq_arg_11
			arrayEq_arg_12 := []string{"new", "old", "first"}
			_ = arrayEq_arg_12
			if func() bool {
				arrayEq_leftValue := arrayEq_arg_11
				arrayEq_rightValue := arrayEq_arg_12
				arrayEq_left_13 := arrayEq_leftValue
				_ = arrayEq_left_13
				arrayEq_right_13 := arrayEq_rightValue
				_ = arrayEq_right_13
				return slices.Equal(arrayEq_left_13, arrayEq_right_13)
				return true
			}() {
				__t13 = "persistent input"
				goto end_branch_13
			}
		}
		{
			__t13 = "Fail: persistent input"
		}
	end_branch_13:
		__ffi_effect_arg_14 := __t13
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_14)
		__ffi_effect_arg_16 := "constant record updates"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_16)
		__ffi_effect_arg_18 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_18)
	})
}

func Call_Main_updateContext(value_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.RecordUpdate3(Get_Main_defaultContext(), "tcoIdent", gopurs_runtime.Bool(true), "options", gopurs_runtime.RecordDict1("isTail", gopurs_runtime.Bool(true)), "bound", gopurs_runtime.Int(value_0))
}

func Call_Main_check(name_0 string, condition_1 bool) gopurs_runtime.Value {
	var __t0 string
	{
		if condition_1 {
			__t0 = name_0
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.ConcatString("Fail: ", name_0)
	}
end_branch_0:
	return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(__t0))
}
