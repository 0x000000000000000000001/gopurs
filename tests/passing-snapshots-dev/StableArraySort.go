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

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		var __t4 string
		{
			arrayEq_arg_2 := func() []string {
				arr_val_arrayMap3 := gopurs_runtime.Apply(Get_Main_sortEntries(), gopurs_runtime.Array3(gopurs_runtime.RecordDict2("key", "name", gopurs_runtime.Int(int64(2)), gopurs_runtime.StrWithCodeUnits("new", 3)), gopurs_runtime.RecordDict2("key", "name", gopurs_runtime.Int(int64(2)), gopurs_runtime.StrWithCodeUnits("old", 3)), gopurs_runtime.RecordDict2("key", "name", gopurs_runtime.Int(int64(1)), gopurs_runtime.StrWithCodeUnits("first", 5))))
				_ = arr_val_arrayMap3
				arr_go_arrayMap3 := gopurs_runtime.ArrayValues(arr_val_arrayMap3)
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]string, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					_ = v_arrayMap3
					res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.RecordGet(v_arrayMap3, "name").StrVal()
				}
				return res_go_arrayMap3
			}()
			_ = arrayEq_arg_2
			arrayEq_arg_3 := []string{"first", "new", "old"}
			_ = arrayEq_arg_3
			if func() bool {
				arrayEq_leftValue := arrayEq_arg_2
				arrayEq_rightValue := arrayEq_arg_3
				arrayEq_left_4 := arrayEq_leftValue
				_ = arrayEq_left_4
				arrayEq_right_4 := arrayEq_rightValue
				_ = arrayEq_right_4
				return slices.Equal(arrayEq_left_4, arrayEq_right_4)
				return true
			}() {
				__t4 = "stable duplicate keys"
				goto end_branch_4
			}
		}
		{
			__t4 = "Fail: stable duplicate keys"
		}
	end_branch_4:
		__ffi_effect_arg_5 := __t4
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
		var __t10 string
		{
			arrayEq_arg_8 := func() []string {
				arr_val_arrayMap4 := gopurs_runtime.Array3(gopurs_runtime.RecordDict2("key", "name", gopurs_runtime.Int(int64(2)), gopurs_runtime.StrWithCodeUnits("new", 3)), gopurs_runtime.RecordDict2("key", "name", gopurs_runtime.Int(int64(2)), gopurs_runtime.StrWithCodeUnits("old", 3)), gopurs_runtime.RecordDict2("key", "name", gopurs_runtime.Int(int64(1)), gopurs_runtime.StrWithCodeUnits("first", 5)))
				_ = arr_val_arrayMap4
				arr_go_arrayMap4 := gopurs_runtime.ArrayValues(arr_val_arrayMap4)
				_ = arr_go_arrayMap4
				res_go_arrayMap4 := make([]string, len(arr_go_arrayMap4))
				for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
					_ = v_arrayMap4
					res_go_arrayMap4[i_arrayMap4] = gopurs_runtime.RecordGet(v_arrayMap4, "name").StrVal()
				}
				return res_go_arrayMap4
			}()
			_ = arrayEq_arg_8
			arrayEq_arg_9 := []string{"new", "old", "first"}
			_ = arrayEq_arg_9
			if func() bool {
				arrayEq_leftValue := arrayEq_arg_8
				arrayEq_rightValue := arrayEq_arg_9
				arrayEq_left_10 := arrayEq_leftValue
				_ = arrayEq_left_10
				arrayEq_right_10 := arrayEq_rightValue
				_ = arrayEq_right_10
				return slices.Equal(arrayEq_left_10, arrayEq_right_10)
				return true
			}() {
				__t10 = "persistent input"
				goto end_branch_10
			}
		}
		{
			__t10 = "Fail: persistent input"
		}
	end_branch_10:
		__ffi_effect_arg_11 := __t10
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_11)
		__ffi_effect_arg_13 := "constant record updates"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_13)
		__ffi_effect_arg_15 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_15)
	})
}
