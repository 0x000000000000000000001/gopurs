package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1262595258 = struct {
	P_active bool
	P_label  string
	P_score  int64
}

type GRec_Main_1268297902 = struct {
	P_enabled bool
	P_left    GRec_Main_4277396190
	P_payload gopurs_runtime.Value
	P_right   GRec_Main_1262595258
}

type GRec_Main_4277396190 = struct {
	P_active bool
	P_column int64
	P_line   int64
	P_note   gopurs_runtime.Value
}

var cache_Main_Vacant gopurs_runtime.Value
var once_Main_Vacant sync.Once

func Get_Main_Vacant() gopurs_runtime.Value {
	once_Main_Vacant.Do(func() {
		cache_Main_Vacant = gopurs_runtime.Value{Type: 9, IntVal: 834710033, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Main_Vacant
}

func Get_Main_Payload() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1603531984, UnsafePtr: unsafe.Pointer((&Constructor_Main_Payload[gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Main_Payload__2978473649() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Payload__2978473649(__eta_norm_0_0_box.IntVal)
	})
}

//go:noinline
func Get_Main_Tagged() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2502599306, UnsafePtr: unsafe.Pointer((&Constructor_Main_Tagged[gopurs_runtime.Value]{1, value0.StrVal(), value1}))}
		})
	})
}

func Get_Main_Tagged__46254249() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Tagged__46254249(__eta_norm_1_0_box.StrVal(), __eta_norm_0_1_box.IntVal)
	})
}

func Get_Main_score() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(packet_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_score(UnboxRec_Main_1268297902(packet_0_box)))
	})
}

func Get_Main_rareIdentity() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(packet_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1268297902(Call_Main_rareIdentity(UnboxRec_Main_1268297902(packet_0_box)))
	})
}

func Get_Main_makePacket() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(seed_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1268297902(Call_Main_makePacket(seed_0_box.IntVal))
	})
}

func Get_Main_bump() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(amount_0_box gopurs_runtime.Value, packet_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1268297902(Call_Main_bump(amount_0_box.IntVal, UnboxRec_Main_1268297902(packet_1_box)))
	})
}

//go:noinline
func Get_Main_run() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(callback_0_box gopurs_runtime.Value, count_1_box gopurs_runtime.Value, seed_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_run(func(boxedFn gopurs_runtime.Value) func(GRec_Main_1268297902) GRec_Main_1268297902 {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_enabled bool
				P_left    struct {
					P_active bool
					P_column int64
					P_line   int64
					P_note   gopurs_runtime.Value
				}
				P_payload gopurs_runtime.Value
				P_right   struct {
					P_active bool
					P_label  string
					P_score  int64
				}
			}) struct {
				P_enabled bool
				P_left    struct {
					P_active bool
					P_column int64
					P_line   int64
					P_note   gopurs_runtime.Value
				}
				P_payload gopurs_runtime.Value
				P_right   struct {
					P_active bool
					P_label  string
					P_score  int64
				}
			}](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_1268297902) GRec_Main_1268297902 {
				return UnboxRec_Main_1268297902(gopurs_runtime.Apply(boxedFn, BoxRec_Main_1268297902(fnArg0)))
			}
		}(callback_0_box), count_1_box.IntVal, seed_2_box.IntVal))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		seedRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(5)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(seedRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		seed_2_1 := refRd_val_2
		callbackRef_3_3 := gopurs_runtime.NewEffectRef(Get_Main_rareIdentity())
		refRd_st_5 := gopurs_runtime.AsEffectRef(callbackRef_3_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		callback_4_4 := refRd_val_5
		__local_var_5_6 := Call_Main_run(func(boxedFn gopurs_runtime.Value) func(GRec_Main_1268297902) GRec_Main_1268297902 {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_enabled bool
				P_left    struct {
					P_active bool
					P_column int64
					P_line   int64
					P_note   gopurs_runtime.Value
				}
				P_payload gopurs_runtime.Value
				P_right   struct {
					P_active bool
					P_label  string
					P_score  int64
				}
			}) struct {
				P_enabled bool
				P_left    struct {
					P_active bool
					P_column int64
					P_line   int64
					P_note   gopurs_runtime.Value
				}
				P_payload gopurs_runtime.Value
				P_right   struct {
					P_active bool
					P_label  string
					P_score  int64
				}
			}](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_1268297902) GRec_Main_1268297902 {
				return UnboxRec_Main_1268297902(gopurs_runtime.Apply(boxedFn, BoxRec_Main_1268297902(fnArg0)))
			}
		}(callback_4_4), int64(3), seed_2_1.IntVal)
		result_6_7 := (__local_var_5_6) == (int64(109))
		_ = result_6_7
		message_7_8 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(109)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_5_6))
		__local_var_8_9 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_8))
		_ = __local_var_8_9
		var __t12 gopurs_runtime.Value
		if (result_6_7) != (true) {
			__t12 = gopurs_runtime.Apply(__local_var_8_9, gopurs_runtime.Value{})
		} else {
			__t12 = Get_Data_Unit_unit()
		}
		_dollar___unused_9_11 := __t12
		_ = _dollar___unused_9_11
		_dollar___unused_9_10 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_7_8), gopurs_runtime.Bool(result_6_7), gopurs_runtime.Value{})
		_ = _dollar___unused_9_10
		__local_var_10_13 := Call_Main_run(func(boxedFn gopurs_runtime.Value) func(GRec_Main_1268297902) GRec_Main_1268297902 {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_enabled bool
				P_left    struct {
					P_active bool
					P_column int64
					P_line   int64
					P_note   gopurs_runtime.Value
				}
				P_payload gopurs_runtime.Value
				P_right   struct {
					P_active bool
					P_label  string
					P_score  int64
				}
			}) struct {
				P_enabled bool
				P_left    struct {
					P_active bool
					P_column int64
					P_line   int64
					P_note   gopurs_runtime.Value
				}
				P_payload gopurs_runtime.Value
				P_right   struct {
					P_active bool
					P_label  string
					P_score  int64
				}
			}](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_1268297902) GRec_Main_1268297902 {
				return UnboxRec_Main_1268297902(gopurs_runtime.Apply(boxedFn, BoxRec_Main_1268297902(fnArg0)))
			}
		}(callback_4_4), int64(0), seed_2_1.IntVal)
		result_11_14 := (__local_var_10_13) == (int64(0))
		_ = result_11_14
		message_12_15 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_10_13))
		__local_var_13_16 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_15))
		_ = __local_var_13_16
		var __t19 gopurs_runtime.Value
		if (result_11_14) != (true) {
			__t19 = gopurs_runtime.Apply(__local_var_13_16, gopurs_runtime.Value{})
		} else {
			__t19 = Get_Data_Unit_unit()
		}
		_dollar___unused_14_18 := __t19
		_ = _dollar___unused_14_18
		_dollar___unused_14_17 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_12_15), gopurs_runtime.Bool(result_11_14), gopurs_runtime.Value{})
		_ = _dollar___unused_14_17
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_Vacant[T_a any] struct {
	Rc uint32
}

type Constructor_Main_Payload[T_a any] struct {
	Rc uint32
	V0 T_a
}

type Constructor_Main_Tagged[T_a any] struct {
	Rc uint32
	V0 string
	V1 T_a
}

func Call_Main_Payload__2978473649(__eta_norm_0_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1603531984, UnsafePtr: unsafe.Pointer((&Constructor_Main_Payload[gopurs_runtime.Value]{1, gopurs_runtime.Int(__eta_norm_0_0)}))}
}

func Call_Main_Tagged__46254249(__eta_norm_1_0 string, __eta_norm_0_1 int64) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2502599306, UnsafePtr: unsafe.Pointer((&Constructor_Main_Tagged[gopurs_runtime.Value]{1, __eta_norm_1_0, gopurs_runtime.Int(__eta_norm_0_1)}))}
}

func Call_Main_score(packet_0 GRec_Main_1268297902) int64 {
	var __t0 int64
	{
		if packet_0.P_left.P_active {
			__t0 = int64(1)
			goto end_branch_0
		}
	}
	{
		__t0 = int64(0)
	}
end_branch_0:
	var __t1 int64
	{
		if packet_0.P_right.P_active {
			__t1 = int64(2)
			goto end_branch_1
		}
	}
	{
		__t1 = int64(0)
	}
end_branch_1:
	var __t2 int64
	{
		if packet_0.P_enabled {
			__t2 = int64(4)
			goto end_branch_2
		}
	}
	{
		__t2 = int64(0)
	}
end_branch_2:
	var __t6 int64
	var __t_sw_6_0 gopurs_runtime.Value = packet_0.P_payload
	if __t_sw_6_0.Type == 9 {
		switch __t_sw_6_0.IntVal {
		case 834710033:
			__t6 = int64(0)
			goto end_branch_6
		case 1603531984:
			__t6 = (*Constructor_Main_Payload[gopurs_runtime.Value])(packet_0.P_payload.UnsafePtr).V0.IntVal
			goto end_branch_6
		case 2502599306:
			__t6 = (*Constructor_Main_Tagged[gopurs_runtime.Value])(packet_0.P_payload.UnsafePtr).V1.IntVal
			goto end_branch_6
		}
	}
	{
		__t6 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match").IntVal
	}
end_branch_6:
	return int64(((((((int32(packet_0.P_left.P_column)) + (int32(packet_0.P_left.P_line))) + (int32(packet_0.P_right.P_score))) + (int32(__t0))) + (int32(__t1))) + (int32(__t2))) + (int32(__t6)))
}

func Call_Main_rareIdentity(packet_0 GRec_Main_1268297902) GRec_Main_1268297902 {
	return packet_0
}

func Call_Main_makePacket(seed_0 int64) GRec_Main_1268297902 {
	var __t1 gopurs_runtime.Value
	{
		if (seed_0) < (int64(0)) {
			__t1 = gopurs_runtime.Value{Type: 9, IntVal: 834710033, UnsafePtr: unsafe.Pointer(nil)}
			goto end_branch_1
		}
	}
	{
		var __t0 gopurs_runtime.Value
		{
			if (seed_0) == (int64(0)) {
				__t0 = Get_Main___const_adt_0()
				goto end_branch_0
			}
		}
		{
			__t0 = gopurs_runtime.Value{Type: 9, IntVal: 1603531984, UnsafePtr: unsafe.Pointer((&Constructor_Main_Payload[gopurs_runtime.Value]{1, gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
			}(seed_0, int64(2)))}))}
		}
	end_branch_0:
		__t1 = __t0
	}
end_branch_1:
	return GRec_Main_1268297902{true, GRec_Main_4277396190{true, seed_0, int64(3), gopurs_runtime.Value{Type: 9, IntVal: 1603531984, UnsafePtr: unsafe.Pointer((&Constructor_Main_Payload[gopurs_runtime.Value]{1, gopurs_runtime.Int(gopurs_runtime.IntAdd(seed_0, int64(1)))}))}}, __t1, GRec_Main_1262595258{false, "keep", gopurs_runtime.IntAdd(seed_0, int64(7))}}
}

func Call_Main_bump(amount_0 int64, packet_1 GRec_Main_1268297902) GRec_Main_1268297902 {
	return func() GRec_Main_1268297902 {
		clone := packet_1
		clone.P_left.P_column = gopurs_runtime.IntAdd(packet_1.P_left.P_column, amount_0)
		clone.P_right.P_score = gopurs_runtime.IntAdd(packet_1.P_right.P_score, amount_0)
		clone.P_enabled = (packet_1.P_enabled) != (true)
		return clone
	}()
}

func Call_Main_run(callback_0 func(GRec_Main_1268297902) GRec_Main_1268297902, count_1 int64, seed_2 int64) int64 {
	{
		var n_4_loop int64 = count_1
		_ = n_4_loop
		var packet_5_loop struct {
			P_enabled bool
			P_left    struct {
				P_active bool
				P_column int64
				P_line   int64
				P_note   gopurs_runtime.Value
			}
			P_payload gopurs_runtime.Value
			P_right   struct {
				P_active bool
				P_label  string
				P_score  int64
			}
		} = callback_0(Call_Main_makePacket(seed_2))
		_ = packet_5_loop
		var total_6_loop int64 = int64(0)
		_ = total_6_loop
	go__go_3_0_0:
		for {
			if false {
				continue go__go_3_0_0
			}
			var n_4 int64 = n_4_loop
			_ = n_4
			var packet_5 struct {
				P_enabled bool
				P_left    struct {
					P_active bool
					P_column int64
					P_line   int64
					P_note   gopurs_runtime.Value
				}
				P_payload gopurs_runtime.Value
				P_right   struct {
					P_active bool
					P_label  string
					P_score  int64
				}
			} = packet_5_loop
			_ = packet_5
			var total_6 int64 = total_6_loop
			_ = total_6
			{
				if (n_4) <= (int64(0)) {
					return total_6
				}
			}
			{
				next_7_1 := Call_Main_bump(int64(1), packet_5)
				n_4_loop = gopurs_runtime.IntSub(n_4, int64(1))
				packet_5_loop = next_7_1
				total_6_loop = gopurs_runtime.IntAdd(total_6, Call_Main_score(next_7_1))
				continue go__go_3_0_0
			}
		}
	}
}

var cache_Main___const_adt_0 gopurs_runtime.Value = gopurs_runtime.Value{Type: 9, IntVal: 2502599306, UnsafePtr: unsafe.Pointer((&Constructor_Main_Tagged[gopurs_runtime.Value]{V0: "zero", V1: gopurs_runtime.Int(int64(0))}))}

func Get_Main___const_adt_0() gopurs_runtime.Value {
	return cache_Main___const_adt_0
}

var cache___gopurs_record_keys_Main_1 *gopurs_runtime.RecordKeys4 = gopurs_runtime.InternRecordKeys4("enabled", "left", "payload", "right")

func Get___gopurs_record_keys_Main_1() *gopurs_runtime.RecordKeys4 {
	return cache___gopurs_record_keys_Main_1
}

var cache___gopurs_record_keys_Main_2 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("active", "label", "score")

func Get___gopurs_record_keys_Main_2() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_2
}

var cache___gopurs_record_keys_Main_3 *gopurs_runtime.RecordKeys4 = gopurs_runtime.InternRecordKeys4("active", "column", "line", "note")

func Get___gopurs_record_keys_Main_3() *gopurs_runtime.RecordKeys4 {
	return cache___gopurs_record_keys_Main_3
}

func UnboxRec_Main_1262595258(orig gopurs_runtime.Value) GRec_Main_1262595258 {
	_ = orig
	clone := struct {
		P_active bool
		P_label  string
		P_score  int64
	}{}
	if orig.Type == gopurs_runtime.TypeRecord3 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData3)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys3 == Get___gopurs_record_keys_Main_2() || (recordProjection_data.RecordKeys3 != nil && recordProjection_data.RecordKeys3.K0 == "active" && recordProjection_data.RecordKeys3.K1 == "label" && recordProjection_data.RecordKeys3.K2 == "score") {
			clone.P_active = (recordProjection_data.V0.IntVal) != (0)
			clone.P_label = recordProjection_data.V1.StrVal()
			clone.P_score = recordProjection_data.V2.IntVal
			return clone
		}
	}
	clone.P_active = (gopurs_runtime.RecordGet(orig, "active").IntVal) != (0)
	clone.P_label = gopurs_runtime.RecordGet(orig, "label").StrVal()
	clone.P_score = gopurs_runtime.RecordGet(orig, "score").IntVal
	return clone
}

func UnboxRec_Main_1268297902(orig gopurs_runtime.Value) GRec_Main_1268297902 {
	_ = orig
	clone := struct {
		P_enabled bool
		P_left    struct {
			P_active bool
			P_column int64
			P_line   int64
			P_note   gopurs_runtime.Value
		}
		P_payload gopurs_runtime.Value
		P_right   struct {
			P_active bool
			P_label  string
			P_score  int64
		}
	}{}
	clone.P_enabled = (gopurs_runtime.RecordGet(orig, "enabled").IntVal) != (0)
	clone.P_left = UnboxRec_Main_4277396190(gopurs_runtime.RecordGet(orig, "left"))
	clone.P_payload = gopurs_runtime.RecordGet(orig, "payload")
	clone.P_right = UnboxRec_Main_1262595258(gopurs_runtime.RecordGet(orig, "right"))
	return clone
}

func UnboxRec_Main_4277396190(orig gopurs_runtime.Value) GRec_Main_4277396190 {
	_ = orig
	clone := struct {
		P_active bool
		P_column int64
		P_line   int64
		P_note   gopurs_runtime.Value
	}{}
	if orig.Type == gopurs_runtime.TypeRecord4 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData4)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys4 == Get___gopurs_record_keys_Main_3() || (recordProjection_data.RecordKeys4 != nil && recordProjection_data.RecordKeys4.K0 == "active" && recordProjection_data.RecordKeys4.K1 == "column" && recordProjection_data.RecordKeys4.K2 == "line" && recordProjection_data.RecordKeys4.K3 == "note") {
			clone.P_active = (recordProjection_data.V0.IntVal) != (0)
			clone.P_column = recordProjection_data.V1.IntVal
			clone.P_line = recordProjection_data.V2.IntVal
			clone.P_note = recordProjection_data.V3
			return clone
		}
	}
	clone.P_active = (gopurs_runtime.RecordGet(orig, "active").IntVal) != (0)
	clone.P_column = gopurs_runtime.RecordGet(orig, "column").IntVal
	clone.P_line = gopurs_runtime.RecordGet(orig, "line").IntVal
	clone.P_note = gopurs_runtime.RecordGet(orig, "note")
	return clone
}

func BoxRec_Main_1262595258(orig GRec_Main_1262595258) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Str(orig.P_label), gopurs_runtime.Int(orig.P_score))
}

func BoxRec_Main_1268297902(orig GRec_Main_1268297902) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_1, gopurs_runtime.Bool(orig.P_enabled), BoxRec_Main_4277396190(orig.P_left), orig.P_payload, BoxRec_Main_1262595258(orig.P_right))
}

func BoxRec_Main_4277396190(orig GRec_Main_4277396190) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Int(orig.P_column), gopurs_runtime.Int(orig.P_line), orig.P_note)
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys3("active", "label", "score")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys4("enabled", "left", "payload", "right")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys4("active", "column", "line", "note")
