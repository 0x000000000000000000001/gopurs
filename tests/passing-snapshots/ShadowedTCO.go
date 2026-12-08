package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_add1() gopurs_runtime.Value {
	return Get_Data_Semiring_numAdd()
}

func Get_Main_zero_prime_() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_zero_prime_)
}

func Get_Main_succ() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_succ)
}

func Get_Main_runNat() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_runNat)
}

var cache_Main_one_prime_ gopurs_runtime.Value
var once_Main_one_prime_ sync.Once

func Get_Main_one_prime_() gopurs_runtime.Value {
	once_Main_one_prime_.Do(func() {
		cache_Main_one_prime_ = gopurs_runtime.Apply(Get_Main_succ(), Get_Main_zero_prime_())
	})
	return cache_Main_one_prime_
}

var cache_Main_two gopurs_runtime.Value
var once_Main_two sync.Once

func Get_Main_two() gopurs_runtime.Value {
	once_Main_two.Do(func() {
		cache_Main_two = gopurs_runtime.Apply(Get_Main_succ(), gopurs_runtime.Apply(Get_Main_succ(), Get_Main_zero_prime_()))
	})
	return cache_Main_two
}

func Get_Main_add() gopurs_runtime.Value {
	return gopurs_runtime.Func4(Call_Main_add)
}

var cache_Main_four gopurs_runtime.Value
var once_Main_four sync.Once

func Get_Main_four() gopurs_runtime.Value {
	once_Main_four.Do(func() {
		cache_Main_four = gopurs_runtime.Apply2(Get_Main_add(), gopurs_runtime.Apply(Get_Main_succ(), gopurs_runtime.Apply(Get_Main_succ(), Get_Main_zero_prime_())), gopurs_runtime.Apply(Get_Main_succ(), gopurs_runtime.Apply(Get_Main_succ(), Get_Main_zero_prime_())))
	})
	return cache_Main_four
}

var cache_Main_fourNumber gopurs_runtime.Value
var once_Main_fourNumber sync.Once

func Get_Main_fourNumber() gopurs_runtime.Value {
	once_Main_fourNumber.Do(func() {
		cache_Main_fourNumber = gopurs_runtime.Float(Call_Main_runNat(Get_Main_four()).FloatVal())
	})
	return cache_Main_fourNumber
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(Get_Main_fourNumber().FloatVal())))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_zero_prime_(z_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return z_0
}

func Call_Main_succ(f_0 gopurs_runtime.Value, zero_prime_1_1 gopurs_runtime.Value, succ1_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(succ1_2, gopurs_runtime.Apply2(f_0, zero_prime_1_1, succ1_2))
}

func Call_Main_runNat(f_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(f_0, gopurs_runtime.Float(0.0), gopurs_runtime.Func(func(n_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float((n_1.FloatVal()) + (1.0))
	}))
}

func Call_Main_add(f_0 gopurs_runtime.Value, g_1 gopurs_runtime.Value, zero_prime_1_2 gopurs_runtime.Value, succ1_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(g_1, gopurs_runtime.Apply2(f_0, zero_prime_1_2, succ1_3), succ1_3)
}
