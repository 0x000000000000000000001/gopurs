package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatArray()
}

func Get_Main_append__2637306142() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_append__2637306142(gopurs_runtime.ArrayValues(__eta_norm_1_0_box), gopurs_runtime.ArrayValues(__eta_norm_0_1_box)))
	})
}

func Get_Main_ArrayBox() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

var cache_Main_nil gopurs_runtime.Value
var once_Main_nil sync.Once

func Get_Main_nil() gopurs_runtime.Value {
	once_Main_nil.Do(func() {
		cache_Main_nil = gopurs_runtime.Array(([]gopurs_runtime.Value)(nil))
	})
	return cache_Main_nil
}

func Get_Main_cons_prime_() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_cons_prime_)
}

func Get_Main_cons_prime___4090481583() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_cons_prime___4090481583)
}

func Get_Main_cons_prime___4056401262() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_cons_prime___4056401262)
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = func() gopurs_runtime.Value {
			__local_var_0_0 := gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}), Get_Main_nil())
			_ = __local_var_0_0
			var __t1 gopurs_runtime.Value
			{
				if ((int64(gopurs_runtime.ArrayLength(__local_var_0_0))) == (int64(3))) && (((gopurs_runtime.ArrayAccess(__local_var_0_0, 0).IntVal) == (int64(1))) && (((gopurs_runtime.ArrayAccess(__local_var_0_0, 1).IntVal) == (int64(2))) && ((gopurs_runtime.ArrayAccess(__local_var_0_0, 2).IntVal) == (int64(3))))) {
					__t1 = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
					goto end_branch_1
				}
			}
			{
				__t1 = gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("Failed", 6), gopurs_runtime.Bool(false))
			}
		end_branch_1:
			return __t1
		}()
	})
	return cache_Main_main
}

type Constructor_Main_ArrayBox[T_n any, T_a any] struct {
	Rc uint32
	V0 []gopurs_runtime.Value
}

func Call_Main_append__2637306142(__eta_norm_1_0 []gopurs_runtime.Value, __eta_norm_0_1 []gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.Array(__eta_norm_1_0), gopurs_runtime.Array(__eta_norm_0_1)))
}

func Call_Main_cons_prime_(x_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Array(gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.Array1(x_0), v_1)))
}

func Call_Main_cons_prime___4090481583(x_0 gopurs_runtime.Value, v_unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Array(gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.Array1(x_0), Get_Main_nil())))
}

func Call_Main_cons_prime___4056401262(x_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Array(gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.Array1(x_0), v_1)))
}
