package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1632667294 = struct {
	P_active bool
	P_id     int64
	P_name   string
}

type GRec_Main_1761247651 = struct {
	P_retained string
}

type GRec_Main_220637390 = struct {
	P_actual   string
	P_expected string
}

type GRec_Main_2694069982 = struct {
	P_active bool
	P_before float64
	P_id     int64
	P_name   string
	P_nested GRec_Main_1761247651
}

type GRec_Main_2767016185 = struct {
	P_active bool
	P_extra  int64
	P_id     int64
	P_name   string
}

type GRec_Main_2892032524 = struct {
	P_active bool
	P_id     int64
	P_name   string
	P_tail   bool
	P_values []int64
	P_z      string
}

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

type GRec_Main_4106090606 = struct {
	P_actual   bool
	P_expected bool
}

var cache_Main_retainedIsSymbol gopurs_runtime.Value
var once_Main_retainedIsSymbol sync.Once

func Get_Main_retainedIsSymbol() gopurs_runtime.Value {
	once_Main_retainedIsSymbol.Do(func() {
		cache_Main_retainedIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("retained", 8)
		}))
	})
	return cache_Main_retainedIsSymbol
}

var cache_Main_eqRec gopurs_runtime.Value
var once_Main_eqRec sync.Once

func Get_Main_eqRec() gopurs_runtime.Value {
	once_Main_eqRec.Do(func() {
		cache_Main_eqRec = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_252877730_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1761247651]{1, gopurs_runtime.Func2(func(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_0, "retained").StrVal()) == (gopurs_runtime.RecordGet(rb_1, "retained").StrVal()))
		})})))}
	})
	return cache_Main_eqRec
}

var cache_Main_showRecord gopurs_runtime.Value
var once_Main_showRecord sync.Once

func Get_Main_showRecord() gopurs_runtime.Value {
	once_Main_showRecord.Do(func() {
		cache_Main_showRecord = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_retainedIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}))
	})
	return cache_Main_showRecord
}

var cache_Main_eqArray gopurs_runtime.Value
var once_Main_eqArray sync.Once

func Get_Main_eqArray() gopurs_runtime.Value {
	once_Main_eqArray.Do(func() {
		cache_Main_eqArray = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main_eqArray
}

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1469227923_1386611502((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())})))}
	})
	return cache_Main_showArray
}

func Get_Main_makeC() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2892032524(Call_Main_makeC(n_0_box.IntVal))
	})
}

func Get_Main_runC() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runC(n_0_box.IntVal))
	})
}

func Get_Main_makeB() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2694069982(Call_Main_makeB(n_0_box.IntVal))
	})
}

func Get_Main_runB() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runB(n_0_box.IntVal))
	})
}

func Get_Main_makeA() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2767016185(Call_Main_makeA(n_0_box.IntVal))
	})
}

func Get_Main_runA() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runA(n_0_box.IntVal))
	})
}

func Get_Main_firstSummary() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1632667294(Call_Main_firstSummary(n_0_box.IntVal))
	})
}

func Get_Main_callDynamic() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(f_0_box gopurs_runtime.Value, value_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_callDynamic(f_0_box, value_1_box))
	})
}

func Get_Main_callDynamic__1326697050() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(f_unused_0_box gopurs_runtime.Value, value_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_callDynamic__1326697050(f_unused_0_box, UnboxRec_Main_2694069982(value_1_box)))
	})
}

func Get_Main_callDynamic__1974792538() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(f_unused_0_box gopurs_runtime.Value, value_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_callDynamic__1974792538(f_unused_0_box, UnboxRec_Main_2767016185(value_1_box)))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_runA(int64(5)), int64(25)}), gopurs_runtime.Value{})
		_ = __local_var_0_0
		__local_var_1_1 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_runB(int64(5)), int64(18)}), gopurs_runtime.Value{})
		_ = __local_var_1_1
		__local_var_2_2 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_runC(int64(5)), int64(25)}), gopurs_runtime.Value{})
		_ = __local_var_2_2
		__local_var_3_3 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_runA(int64(-1)), int64(-1)}), gopurs_runtime.Value{})
		_ = __local_var_3_3
		__local_var_4_4 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_runB(int64(-1)), int64(-1)}), gopurs_runtime.Value{})
		_ = __local_var_4_4
		__local_var_5_5 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_runC(int64(-1)), int64(-1)}), gopurs_runtime.Value{})
		_ = __local_var_5_5
		__local_var_6_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_runA(int64(9)), int64(37)}), gopurs_runtime.Value{})
		_ = __local_var_6_6
		__local_var_7_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_runB(int64(5)), int64(18)}), gopurs_runtime.Value{})
		_ = __local_var_7_7
		__local_var_8_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_runC(int64(10)), int64(40)}), gopurs_runtime.Value{})
		_ = __local_var_8_8
		__local_var_9_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{int64(42), int64(42)}), gopurs_runtime.Value{})
		_ = __local_var_9_9
		__local_var_10_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___751555167("", struct {
			P_actual   GRec_Main_1761247651
			P_expected GRec_Main_1761247651
		}{GRec_Main_1761247651{"keep"}, GRec_Main_1761247651{"keep"}}), gopurs_runtime.Value{})
		_ = __local_var_10_10
		__local_var_11_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", struct {
			P_actual   []int64
			P_expected []int64
		}{[]int64{int64(1), int64(2), int64(3)}, []int64{int64(1), int64(2), int64(3)}}), gopurs_runtime.Value{})
		_ = __local_var_11_11
		__local_var_12_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{"alpha", "alpha"}), gopurs_runtime.Value{})
		_ = __local_var_12_12
		__local_var_13_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_callDynamic__1974792538(gopurs_runtime.Value{}, GRec_Main_2767016185{true, int64(42), int64(-3), "alpha"}), "negative"}), gopurs_runtime.Value{})
		_ = __local_var_13_13
		__local_var_14_14 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Main_callDynamic__1326697050(gopurs_runtime.Value{}, GRec_Main_2694069982{false, 1.25, int64(3), "beta", GRec_Main_1761247651{"keep"}}), "beta"}), gopurs_runtime.Value{})
		_ = __local_var_14_14
		__local_var_15_15 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
			_v := Call_Worker_decode(func(record struct {
				P_active bool
				P_extra  int64
				P_id     int64
				P_name   string
			}) struct {
				P_active bool
				P_id     int64
				P_name   string
			} {
				return struct {
					P_active bool
					P_id     int64
					P_name   string
				}{record.P_active, record.P_id, record.P_name}
			}(struct {
				P_active bool
				P_extra  int64
				P_id     int64
				P_name   string
			}{true, int64(42), int64(3), "alpha"}))
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_1632667294(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}())
		refRd_st_17 := gopurs_runtime.AsEffectRef(__local_var_15_15)
		refRd_st_17.Mu.Lock()
		refRd_val_17 := refRd_st_17.Val
		refRd_st_17.Mu.Unlock()
		__local_var_16_16 := refRd_val_17
		_ = __local_var_16_16
		var __t19 string
		{
			if __local_var_16_16.Type == 9 && __local_var_16_16.IntVal == 2465973597 {
				__t19 = gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_16_16.UnsafePtr).V0, "name").StrVal()
				goto end_branch_19
			}
		}
		{
			if __local_var_16_16.Type == 9 && __local_var_16_16.IntVal == 3711209382 {
				__t19 = ""
				goto end_branch_19
			}
		}
		{
			__t19 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_19:
		__local_var_17_18 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{__t19, "alpha"}), gopurs_runtime.Value{})
		_ = __local_var_17_18
		first_18_20 := Call_Main_firstSummary(int64(7))
		__local_var_19_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{first_18_20.P_id, int64(8)}), gopurs_runtime.Value{})
		_ = __local_var_19_21
		__local_var_20_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{first_18_20.P_name, "alpha"}), gopurs_runtime.Value{})
		_ = __local_var_20_22
		__local_var_21_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{first_18_20.P_active, true}), gopurs_runtime.Value{})
		_ = __local_var_21_23
		missing_22_24 := Call_Main_firstSummary(int64(-1))
		__local_var_23_25 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{missing_22_24.P_id, int64(-1)}), gopurs_runtime.Value{})
		_ = __local_var_23_25
		__local_var_24_26 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{missing_22_24.P_active, false}), gopurs_runtime.Value{})
		_ = __local_var_24_26
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_makeC(n_0 int64) GRec_Main_2892032524 {
	return GRec_Main_2892032524{true, n_0, "alpha", false, []int64{int64(1), int64(2), int64(3)}, "last"}
}

func Call_Main_runC(n_0 int64) int64 {
	v_1_0 := Call_Worker_decode(func(record GRec_Main_2892032524) GRec_Main_1632667294 {
		return GRec_Main_1632667294{record.P_active, record.P_id, record.P_name}
	}(GRec_Main_2892032524{true, n_0, "alpha", false, []int64{int64(1), int64(2), int64(3)}, "last"}))
	_ = v_1_0
	var __t2 int64
	{
		if !v_1_0.V2 {
			__t2 = int64(-1)
			goto end_branch_2
		}
	}
	{
		if v_1_0.V2 {
			var __t1 int64
			{
				if v_1_0.V1.P_active {
					__t1 = int64(7)
					goto end_branch_1
				}
			}
			{
				__t1 = int64(0)
			}
		end_branch_1:
			__t2 = gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(v_1_0.V1.P_id, int64(3)), __t1)
			goto end_branch_2
		}
	}
	{
		__t2 = gopurs_runtime.Fail[int64]("Failed pattern match")
	}
end_branch_2:
	return __t2
}

func Call_Main_makeB(n_0 int64) GRec_Main_2694069982 {
	return GRec_Main_2694069982{false, 1.25, n_0, "beta", GRec_Main_1761247651{"keep"}}
}

func Call_Main_runB(n_0 int64) int64 {
	v_1_0 := Call_Worker_decode(func(record GRec_Main_2694069982) GRec_Main_1632667294 {
		return GRec_Main_1632667294{record.P_active, record.P_id, record.P_name}
	}(GRec_Main_2694069982{false, 1.25, n_0, "beta", GRec_Main_1761247651{"keep"}}))
	_ = v_1_0
	var __t2 int64
	{
		if !v_1_0.V2 {
			__t2 = int64(-1)
			goto end_branch_2
		}
	}
	{
		if v_1_0.V2 {
			var __t1 int64
			{
				if v_1_0.V1.P_active {
					__t1 = int64(7)
					goto end_branch_1
				}
			}
			{
				__t1 = int64(0)
			}
		end_branch_1:
			__t2 = gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(v_1_0.V1.P_id, int64(3)), __t1)
			goto end_branch_2
		}
	}
	{
		__t2 = gopurs_runtime.Fail[int64]("Failed pattern match")
	}
end_branch_2:
	return __t2
}

func Call_Main_makeA(n_0 int64) GRec_Main_2767016185 {
	return GRec_Main_2767016185{true, int64(42), n_0, "alpha"}
}

func Call_Main_runA(n_0 int64) int64 {
	v_1_0 := Call_Worker_decode(func(record GRec_Main_2767016185) GRec_Main_1632667294 {
		return GRec_Main_1632667294{record.P_active, record.P_id, record.P_name}
	}(GRec_Main_2767016185{true, int64(42), n_0, "alpha"}))
	_ = v_1_0
	var __t2 int64
	{
		if !v_1_0.V2 {
			__t2 = int64(-1)
			goto end_branch_2
		}
	}
	{
		if v_1_0.V2 {
			var __t1 int64
			{
				if v_1_0.V1.P_active {
					__t1 = int64(7)
					goto end_branch_1
				}
			}
			{
				__t1 = int64(0)
			}
		end_branch_1:
			__t2 = gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(v_1_0.V1.P_id, int64(3)), __t1)
			goto end_branch_2
		}
	}
	{
		__t2 = gopurs_runtime.Fail[int64]("Failed pattern match")
	}
end_branch_2:
	return __t2
}

func Call_Main_firstSummary(n_0 int64) GRec_Main_1632667294 {
	v_1_0 := Call_Worker_decode(func(record GRec_Main_2767016185) GRec_Main_1632667294 {
		return GRec_Main_1632667294{record.P_active, record.P_id, record.P_name}
	}(GRec_Main_2767016185{true, int64(42), n_0, "alpha"}))
	_ = v_1_0
	var __t1 struct {
		P_active bool
		P_id     int64
		P_name   string
	}
	{
		if !v_1_0.V2 {
			__t1 = GRec_Main_1632667294{false, int64(-1), ""}
			goto end_branch_1
		}
	}
	{
		if v_1_0.V2 {
			__t1 = v_1_0.V1
			goto end_branch_1
		}
	}
	{
		__t1 = gopurs_runtime.Fail[struct {
			P_active bool
			P_id     int64
			P_name   string
		}]("Failed pattern match")
	}
end_branch_1:
	return __t1
}

func Call_Main_callDynamic(f_0 gopurs_runtime.Value, value_1 gopurs_runtime.Value) string {
	v_2_0 := gopurs_runtime.Apply(f_0, value_1)
	_ = v_2_0
	var __t1 string
	{
		if v_2_0.Type == 9 && v_2_0.IntVal == 3711209382 {
			__t1 = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0.StrVal()
			goto end_branch_1
		}
	}
	{
		if v_2_0.Type == 9 && v_2_0.IntVal == 2465973597 {
			__t1 = gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0, "name").StrVal()
			goto end_branch_1
		}
	}
	{
		__t1 = gopurs_runtime.Fail[string]("Failed pattern match")
	}
end_branch_1:
	return __t1
}

func Call_Main_callDynamic__1326697050(f_unused_0 gopurs_runtime.Value, value_1 GRec_Main_2694069982) string {
	v_2_0 := Call_Worker_decode(func(record GRec_Main_2694069982) GRec_Main_1632667294 {
		return GRec_Main_1632667294{record.P_active, record.P_id, record.P_name}
	}(value_1))
	_ = v_2_0
	var __t1 string
	{
		if !v_2_0.V2 {
			__t1 = v_2_0.V0
			goto end_branch_1
		}
	}
	{
		if v_2_0.V2 {
			__t1 = v_2_0.V1.P_name
			goto end_branch_1
		}
	}
	{
		__t1 = gopurs_runtime.Fail[string]("Failed pattern match")
	}
end_branch_1:
	return __t1
}

func Call_Main_callDynamic__1974792538(f_unused_0 gopurs_runtime.Value, value_1 GRec_Main_2767016185) string {
	v_2_0 := Call_Worker_decode(func(record GRec_Main_2767016185) GRec_Main_1632667294 {
		return GRec_Main_1632667294{record.P_active, record.P_id, record.P_name}
	}(value_1))
	_ = v_2_0
	var __t1 string
	{
		if !v_2_0.V2 {
			__t1 = v_2_0.V0
			goto end_branch_1
		}
	}
	{
		if v_2_0.V2 {
			__t1 = v_2_0.V1.P_name
			goto end_branch_1
		}
	}
	{
		__t1 = gopurs_runtime.Fail[string]("Failed pattern match")
	}
end_branch_1:
	return __t1
}

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
}

func Rebox_Main_1469227923_1386611502(in *Constructor_Data_Show_Show[[]int64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_252877730_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_1761247651]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func UnboxRec_Main_2694069982(orig gopurs_runtime.Value) GRec_Main_2694069982 {
	_ = orig
	clone := struct {
		P_active bool
		P_before float64
		P_id     int64
		P_name   string
		P_nested struct {
			P_retained string
		}
	}{}
	clone.P_active = (gopurs_runtime.RecordGet(orig, "active").IntVal) != (0)
	clone.P_before = gopurs_runtime.RecordGet(orig, "before").FloatVal()
	clone.P_id = gopurs_runtime.RecordGet(orig, "id").IntVal
	clone.P_name = gopurs_runtime.RecordGet(orig, "name").StrVal()
	clone.P_nested = func() struct {
		P_retained string
	} {
		orig := gopurs_runtime.RecordGet(orig, "nested")
		_ = orig
		clone := struct {
			P_retained string
		}{}
		if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
			recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
			if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "retained" {
				clone.P_retained = recordProjection_data.V0.StrVal()
				return clone
			}
		}
		clone.P_retained = gopurs_runtime.RecordGet(orig, "retained").StrVal()
		return clone
	}()
	return clone
}

func UnboxRec_Main_2767016185(orig gopurs_runtime.Value) GRec_Main_2767016185 {
	_ = orig
	clone := struct {
		P_active bool
		P_extra  int64
		P_id     int64
		P_name   string
	}{}
	if orig.Type == gopurs_runtime.TypeRecord4 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData4)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys4 != nil && recordProjection_data.RecordKeys4.K0 == "active" && recordProjection_data.RecordKeys4.K1 == "extra" && recordProjection_data.RecordKeys4.K2 == "id" && recordProjection_data.RecordKeys4.K3 == "name" {
			clone.P_active = (recordProjection_data.V0.IntVal) != (0)
			clone.P_extra = recordProjection_data.V1.IntVal
			clone.P_id = recordProjection_data.V2.IntVal
			clone.P_name = recordProjection_data.V3.StrVal()
			return clone
		}
	}
	clone.P_active = (gopurs_runtime.RecordGet(orig, "active").IntVal) != (0)
	clone.P_extra = gopurs_runtime.RecordGet(orig, "extra").IntVal
	clone.P_id = gopurs_runtime.RecordGet(orig, "id").IntVal
	clone.P_name = gopurs_runtime.RecordGet(orig, "name").StrVal()
	return clone
}

func BoxRec_Main_1632667294(orig GRec_Main_1632667294) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_1, gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Int(orig.P_id), gopurs_runtime.Str(orig.P_name))
}

func BoxRec_Main_2694069982(orig GRec_Main_2694069982) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape5(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Float(orig.P_before), gopurs_runtime.Int(orig.P_id), gopurs_runtime.Str(orig.P_name), func() gopurs_runtime.Value {
		orig := orig.P_nested
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, gopurs_runtime.Str(orig.P_retained))
	}())
}

func BoxRec_Main_2767016185(orig GRec_Main_2767016185) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_4, gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Int(orig.P_extra), gopurs_runtime.Int(orig.P_id), gopurs_runtime.Str(orig.P_name))
}

func BoxRec_Main_2892032524(orig GRec_Main_2892032524) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Int(orig.P_id), gopurs_runtime.Str(orig.P_name), gopurs_runtime.Bool(orig.P_tail), gopurs_runtime.IntArray(orig.P_values), gopurs_runtime.Str(orig.P_z)})
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys3("active", "id", "name")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys5("active", "before", "id", "name", "nested")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys1("retained")

var GopursRecordKeys_4d61696e_4 = gopurs_runtime.InternRecordKeys4("active", "extra", "id", "name")

var GopursRecordShape_4d61696e_0 = gopurs_runtime.InternRecordShape("active", "id", "name", "tail", "values", "z")
