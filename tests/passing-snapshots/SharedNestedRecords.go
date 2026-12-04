package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Main_220637390 = struct {
	P_actual   string
	P_expected string
}

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

type GRec_Main_4106090606 = struct {
	P_actual   bool
	P_expected bool
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.Int(int64(5)))
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		refRd_st_3 := gopurs_runtime.AsEffectRef(__local_var_1_1)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		__local_var_2_2 := refRd_val_3
		original_3_4 := Call_Worker_makePacket(__local_var_2_2.IntVal)
		__local_var_4_5 := gopurs_runtime.NewEffectRef(original_3_4)
		_ = __local_var_4_5
		__local_var_5_6 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_advance(), gopurs_runtime.Int(int64(3))))
		refRd_st_8 := gopurs_runtime.AsEffectRef(__local_var_5_6)
		refRd_st_8.Mu.Lock()
		refRd_val_8 := refRd_st_8.Val
		refRd_st_8.Mu.Unlock()
		__local_var_6_7 := refRd_val_8
		changed_7_9 := Call_Worker_invoke(__local_var_6_7, original_3_4)
		__local_var_8_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Worker_score(original_3_4), int64(35)}), gopurs_runtime.Value{})
		_ = __local_var_8_10
		__local_var_9_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Worker_score(Call_Worker_makePacket(int64(0))), int64(15)}), gopurs_runtime.Value{})
		_ = __local_var_9_11
		__local_var_10_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Worker_score(changed_7_9), int64(49)}), gopurs_runtime.Value{})
		_ = __local_var_10_12
		__local_var_11_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(original_3_4, "left"), "column").IntVal, int64(5)}), gopurs_runtime.Value{})
		_ = __local_var_11_13
		__local_var_12_14 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(original_3_4, "right"), "score").IntVal, int64(12)}), gopurs_runtime.Value{})
		_ = __local_var_12_14
		__local_var_13_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.RecordGet(original_3_4, "enabled").IntVal) != (0), true}), gopurs_runtime.Value{})
		_ = __local_var_13_15
		__local_var_14_16 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(changed_7_9, "left"), "column").IntVal, int64(8)}), gopurs_runtime.Value{})
		_ = __local_var_14_16
		__local_var_15_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(changed_7_9, "right"), "score").IntVal, int64(24)}), gopurs_runtime.Value{})
		_ = __local_var_15_17
		__local_var_16_18 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.RecordGet(changed_7_9, "enabled").IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = __local_var_16_18
		__local_var_17_19 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(changed_7_9, "right"), "label").StrVal(), "keep"}), gopurs_runtime.Value{})
		_ = __local_var_17_19
		__local_var_18_20 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(v_18 gopurs_runtime.Value) gopurs_runtime.Value {
			return changed_7_9
		}))
		refRd_st_22 := gopurs_runtime.AsEffectRef(__local_var_18_20)
		refRd_st_22.Mu.Lock()
		refRd_val_22 := refRd_st_22.Val
		refRd_st_22.Mu.Unlock()
		__local_var_19_21 := refRd_val_22
		echoed_20_23 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Apply(__local_var_19_21, Get_Data_Unit_unit()))
		__local_var_21_24 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Worker_score(echoed_20_23), int64(49)}), gopurs_runtime.Value{})
		_ = __local_var_21_24
		__local_var_22_25 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(echoed_20_23, "left"), "column").IntVal, int64(8)}), gopurs_runtime.Value{})
		_ = __local_var_22_25
		__local_var_23_26 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(echoed_20_23, "left"), "active").IntVal) != (0), true}), gopurs_runtime.Value{})
		_ = __local_var_23_26
		__local_var_24_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(echoed_20_23, "right"), "active").IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = __local_var_24_27
		var __t30 gopurs_runtime.Value
		{
			var __t_tag_29 gopurs_runtime.Value = gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(echoed_20_23, "left"), "note")
			_ = __t_tag_29
			if __t_tag_29.Type == 9 && __t_tag_29.IntVal == 4153609677 {
				__t30 = Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{(*Constructor_Worker_Payload[gopurs_runtime.Value])(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(echoed_20_23, "left"), "note").UnsafePtr).V0.IntVal, int64(6)})
				goto end_branch_30
			}
		}
		{
			__t30 = Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{false, true})
		}
	end_branch_30:
		__local_var_25_28 := gopurs_runtime.Apply(__t30, gopurs_runtime.Value{})
		_ = __local_var_25_28
		other_26_31 := Call_Worker_invoke(gopurs_runtime.Apply(Get_Worker_advance(), gopurs_runtime.Int(int64(-2))), original_3_4)
		__local_var_27_32 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Worker_score(other_26_31), int64(39)}), gopurs_runtime.Value{})
		_ = __local_var_27_32
		__local_var_28_33 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Worker_score(changed_7_9), int64(49)}), gopurs_runtime.Value{})
		_ = __local_var_28_33
		refRd_st_35 := gopurs_runtime.AsEffectRef(__local_var_4_5)
		refRd_st_35.Mu.Lock()
		refRd_val_35 := refRd_st_35.Val
		refRd_st_35.Mu.Unlock()
		__local_var_29_34 := refRd_val_35
		__local_var_30_36 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Worker_score(__local_var_29_34), int64(35)}), gopurs_runtime.Value{})
		_ = __local_var_30_36
		__local_var_31_37 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(other_26_31, "left"), "column").IntVal, int64(3)}), gopurs_runtime.Value{})
		_ = __local_var_31_37
		__local_var_32_38 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(7)))
		__local_var_33_39 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(v_33 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_0, gopurs_runtime.RecordGet(original_3_4, "enabled"), gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_1, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(original_3_4, "left"), "active"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(original_3_4, "left"), "column"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(original_3_4, "left"), "line"), gopurs_runtime.Value{Type: 9, IntVal: 4153609677, UnsafePtr: unsafe.Pointer((&Constructor_Worker_Payload[gopurs_runtime.Value]{1, __local_var_32_38}))}), gopurs_runtime.Value{Type: 9, IntVal: 4153609677, UnsafePtr: unsafe.Pointer((&Constructor_Worker_Payload[gopurs_runtime.Value]{1, __local_var_32_38}))}, gopurs_runtime.RecordGet(original_3_4, "right"))
		}))
		refRd_st_41 := gopurs_runtime.AsEffectRef(__local_var_33_39)
		refRd_st_41.Mu.Lock()
		refRd_val_41 := refRd_st_41.Val
		refRd_st_41.Mu.Unlock()
		__local_var_34_40 := refRd_val_41
		returned_35_42 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Apply(__local_var_34_40, Get_Data_Unit_unit()))
		_ = returned_35_42
		var __t45 gopurs_runtime.Value
		{
			var __t_tag_44 gopurs_runtime.Value = gopurs_runtime.RecordGet(returned_35_42, "payload")
			_ = __t_tag_44
			if __t_tag_44.Type == 9 && __t_tag_44.IntVal == 4153609677 {
				__t45 = gopurs_runtime.Apply2(Get_Effect_Ref_write(), gopurs_runtime.Int(int64(23)), (*Constructor_Worker_Payload[gopurs_runtime.Value])(gopurs_runtime.RecordGet(returned_35_42, "payload").UnsafePtr).V0)
				goto end_branch_45
			}
		}
		{
			__t45 = Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{false, true})
		}
	end_branch_45:
		__local_var_36_43 := gopurs_runtime.Apply(__t45, gopurs_runtime.Value{})
		_ = __local_var_36_43
		var __t50 gopurs_runtime.Value
		{
			var __t_tag_47 gopurs_runtime.Value = gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(returned_35_42, "left"), "note")
			_ = __t_tag_47
			if __t_tag_47.Type == 9 && __t_tag_47.IntVal == 4153609677 {
				refRd_st_49 := gopurs_runtime.AsEffectRef((*Constructor_Worker_Payload[gopurs_runtime.Value])(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(returned_35_42, "left"), "note").UnsafePtr).V0)
				refRd_st_49.Mu.Lock()
				refRd_val_49 := refRd_st_49.Val
				refRd_st_49.Mu.Unlock()
				__local_var_37_48 := refRd_val_49
				__t50 = gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{__local_var_37_48.IntVal, int64(23)}), gopurs_runtime.Value{})
				goto end_branch_50
			}
		}
		{
			__t50 = gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{false, true}), gopurs_runtime.Value{})
		}
	end_branch_50:
		__local_var_37_46 := __t50
		_ = __local_var_37_46
		refRd_st_52 := gopurs_runtime.AsEffectRef(__local_var_32_38)
		refRd_st_52.Mu.Lock()
		refRd_val_52 := refRd_st_52.Val
		refRd_st_52.Mu.Unlock()
		__local_var_38_51 := refRd_val_52
		__local_var_39_53 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{__local_var_38_51.IntVal, int64(23)}), gopurs_runtime.Value{})
		_ = __local_var_39_53
		__local_var_40_54 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(x_40 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_40
		}))
		refRd_st_56 := gopurs_runtime.AsEffectRef(__local_var_40_54)
		refRd_st_56.Mu.Lock()
		refRd_val_56 := refRd_st_56.Val
		refRd_st_56.Mu.Unlock()
		__local_var_41_55 := refRd_val_56
		roundtrip_42_57 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Apply(__local_var_41_55, gopurs_runtime.RecordShape5(GopursRecordKeys_4d61696e_2, gopurs_runtime.RecordGet(original_3_4, "enabled"), gopurs_runtime.StrWithCodeUnits("retained", 8), gopurs_runtime.RecordGet(original_3_4, "left"), gopurs_runtime.RecordGet(original_3_4, "payload"), gopurs_runtime.RecordGet(original_3_4, "right"))))
		__local_var_43_58 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(roundtrip_42_57, "left"), "column").IntVal, int64(5)}), gopurs_runtime.Value{})
		_ = __local_var_43_58
		__local_var_44_59 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{gopurs_runtime.RecordGet(roundtrip_42_57, "extra").StrVal(), "retained"}), gopurs_runtime.Value{})
		_ = __local_var_44_59
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Get_Main_echoPayload() gopurs_runtime.Value {
	return _Gopurs_Main_EchoPayload
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys4("enabled", "left", "payload", "right")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys4("active", "column", "line", "note")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys5("enabled", "extra", "left", "payload", "right")
