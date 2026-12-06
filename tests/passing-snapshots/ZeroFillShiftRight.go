package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

type GRec_Main_4106090606 = struct {
	P_actual   bool
	P_expected bool
}

var cache_Main_bottom gopurs_runtime.Value
var once_Main_bottom sync.Once

func Get_Main_bottom() gopurs_runtime.Value {
	once_Main_bottom.Do(func() {
		cache_Main_bottom = gopurs_runtime.Int(Get_Data_Bounded_bottomInt().IntVal)
	})
	return cache_Main_bottom
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{int64(-8), int64(-8)}), gopurs_runtime.Value{})
		_ = __local_var_0_0
		__local_var_1_1 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{int64(-8), int64(-8)}), gopurs_runtime.Value{})
		_ = __local_var_1_1
		__local_var_2_2 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{int64(-8), int64(-8)}), gopurs_runtime.Value{})
		_ = __local_var_2_2
		__local_var_3_3 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{int64(2147483647), int64(2147483647)}), gopurs_runtime.Value{})
		_ = __local_var_3_3
		__local_var_4_4 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.Zshr(gopurs_runtime.Int(Get_Data_Bounded_bottomInt().IntVal), gopurs_runtime.Int(int64(1))).IntVal, int64(1073741824)}), gopurs_runtime.Value{})
		_ = __local_var_4_4
		__local_var_5_5 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{int64(2147483644), int64(2147483644)}), gopurs_runtime.Value{})
		_ = __local_var_5_5
		__local_var_6_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{int64(1), int64(1)}), gopurs_runtime.Value{})
		_ = __local_var_6_6
		__local_var_7_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{int64(4), int64(4)}), gopurs_runtime.Value{})
		_ = __local_var_7_7
		__local_var_8_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{true, true}), gopurs_runtime.Value{})
		_ = __local_var_8_8
		__local_var_9_9 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(-8)))
		__local_var_10_10 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(0)))
		__local_var_11_11 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(32)))
		__local_var_12_12 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(-32)))
		refRd_st_14 := gopurs_runtime.AsEffectRef(__local_var_9_9)
		refRd_st_14.Mu.Lock()
		refRd_val_14 := refRd_st_14.Val
		refRd_st_14.Mu.Unlock()
		__local_var_13_13 := refRd_val_14
		refRd_st_16 := gopurs_runtime.AsEffectRef(__local_var_10_10)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		__local_var_14_15 := refRd_val_16
		refRd_st_18 := gopurs_runtime.AsEffectRef(__local_var_11_11)
		refRd_st_18.Mu.Lock()
		refRd_val_18 := refRd_st_18.Val
		refRd_st_18.Mu.Unlock()
		__local_var_15_17 := refRd_val_18
		refRd_st_20 := gopurs_runtime.AsEffectRef(__local_var_12_12)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		__local_var_16_19 := refRd_val_20
		__local_var_17_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Zshr(__local_var_13_13, gopurs_runtime.Int(int64(0))).IntVal) == (int64(-8)), true}), gopurs_runtime.Value{})
		_ = __local_var_17_21
		__local_var_18_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Zshr(__local_var_13_13, gopurs_runtime.Int(__local_var_14_15.IntVal)).IntVal) == (int64(-8)), true}), gopurs_runtime.Value{})
		_ = __local_var_18_22
		__local_var_19_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Zshr(__local_var_13_13, gopurs_runtime.Int(__local_var_15_17.IntVal)).IntVal) == (int64(-8)), true}), gopurs_runtime.Value{})
		_ = __local_var_19_23
		__local_var_20_24 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Zshr(__local_var_13_13, gopurs_runtime.Int(__local_var_16_19.IntVal)).IntVal) == (int64(-8)), true}), gopurs_runtime.Value{})
		_ = __local_var_20_24
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}
