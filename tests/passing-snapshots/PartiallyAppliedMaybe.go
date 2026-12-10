package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_3323938798 = struct {
	P_actual   *Constructor_Data_Maybe_Just[int64]
	P_expected *Constructor_Data_Maybe_Just[int64]
}

func Call_Main_eqMaybe___eq(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) bool {
	if x_0.Type == 9 && y_1.Type == 9 && x_0.IntVal == y_1.IntVal && x_0.UnsafePtr == y_1.UnsafePtr {
		return true
	}
	{
		if x_0.Type == 9 && x_0.IntVal == 930809136 && x_0.UnsafePtr == nil {
			return (y_1.Type == 9 && y_1.IntVal == 930809136 && y_1.UnsafePtr == nil)
		}
	}
	{
		return (x_0.Type == 9 && x_0.IntVal == 930809136 && x_0.UnsafePtr != nil) && ((y_1.Type == 9 && y_1.IntVal == 930809136 && y_1.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(x_0.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(y_1.UnsafePtr).V0.IntVal)))
	}
}

var cache_Main_eqMaybe gopurs_runtime.Value
var once_Main_eqMaybe sync.Once

func Get_Main_eqMaybe() gopurs_runtime.Value {
	once_Main_eqMaybe.Do(func() {
		cache_Main_eqMaybe = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqMaybe___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqMaybe
}

var cache_Main_showMaybe gopurs_runtime.Value
var once_Main_showMaybe sync.Once

func Get_Main_showMaybe() gopurs_runtime.Value {
	once_Main_showMaybe.Do(func() {
		cache_Main_showMaybe = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2818770644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if v_0.Type == 9 && v_0.IntVal == 930809136 && v_0.UnsafePtr != nil {
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_0.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_0
				}
			}
			{
				if v_0.Type == 9 && v_0.IntVal == 930809136 && v_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		})})))}
	})
	return cache_Main_showMaybe
}

func Get_Main_addMaybe() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(left_0_box gopurs_runtime.Value, right_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_addMaybe(left_0_box.IntVal, right_1_box.IntVal)
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Get_Main_partialMaybe() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(left_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_partialMaybe(left_0_box.IntVal)
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		seedRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(20)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(seedRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		seed_2_1 := refRd_val_2
		saved_3_3 := gopurs_runtime.NewEffectRef(Call_Main_partialMaybe(seed_2_1.IntVal))
		refRd_st_5 := gopurs_runtime.AsEffectRef(saved_3_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		partial_4_4 := refRd_val_5
		_dollar___unused_5_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1573067846("", GRec_Main_3323938798{Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply(partial_4_4, gopurs_runtime.Int(int64(22))))), (&Constructor_Data_Maybe_Just[int64]{1, int64(42)})}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_6
		_dollar___unused_6_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1573067846("", GRec_Main_3323938798{Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply(partial_4_4, gopurs_runtime.Int(int64(0))))), (&Constructor_Data_Maybe_Just[int64]{1, int64(20)})}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_7
		_dollar___unused_7_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1573067846("", GRec_Main_3323938798{Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply(partial_4_4, gopurs_runtime.Int(int64(-1))))), Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 930809136}))}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_8
		negativeSaved_8_9 := gopurs_runtime.NewEffectRef(Call_Main_partialMaybe(gopurs_runtime.IntNegate(seed_2_1.IntVal)))
		refRd_st_11 := gopurs_runtime.AsEffectRef(negativeSaved_8_9)
		refRd_st_11.Mu.Lock()
		refRd_val_11 := refRd_st_11.Val
		refRd_st_11.Mu.Unlock()
		negativePartial_9_10 := refRd_val_11
		_dollar___unused_10_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1573067846("", GRec_Main_3323938798{Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply(negativePartial_9_10, gopurs_runtime.Int(int64(3))))), (&Constructor_Data_Maybe_Just[int64]{1, int64(23)})}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_12
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_addMaybe(left_0 int64, right_1 int64) struct {
	V0 int64
	V1 bool
} {
	{
		if (right_1) < (int64(0)) {
			return struct {
				V0 int64
				V1 bool
			}{int64(0), false}
		}
	}
	{
		return struct {
			V0 int64
			V1 bool
		}{gopurs_runtime.IntAdd(left_0, right_1), true}
	}
}

func Call_Main_partialMaybe(left_0 int64) gopurs_runtime.Value {
	{
		if (left_0) < (int64(0)) {
			return gopurs_runtime.Apply(Get_Main_addMaybe(), gopurs_runtime.Int(gopurs_runtime.IntNegate(left_0)))
		}
	}
	{
		return gopurs_runtime.Apply(Get_Main_addMaybe(), gopurs_runtime.Int(left_0))
	}
}

func Rebox_Main_2818770644_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3094389156_1170268447(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[int64]{}
	out.V0 = in.V0.IntVal
	return out
}
