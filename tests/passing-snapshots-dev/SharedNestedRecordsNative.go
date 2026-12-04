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

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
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

//go:noinline
func Get_Main_Tagged() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2502599306, UnsafePtr: unsafe.Pointer((&Constructor_Main_Tagged[gopurs_runtime.Value]{1, value0.StrVal(), value1}))}
		})
	})
}

func Get_Main_score() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(packet_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_score(UnboxRec_Main_1268297902(packet_0_box)))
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

func Get_Main_run() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_run(count_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.Int(int64(5)))
		seedRef_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		refRd_st_3 := gopurs_runtime.AsEffectRef(seedRef_1_1)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		seed_2_2 := refRd_val_3
		_dollar___unused_3_4 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_score(Call_Main_makePacket(seed_2_2.IntVal)), int64(35)}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_4
		_dollar___unused_4_5 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_score(Call_Main_makePacket(int64(0))), int64(15)}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_5
		_dollar___unused_5_6 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_run(int64(3), seed_2_2.IntVal), int64(109)}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_6
		_dollar___unused_6_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_run(int64(0), seed_2_2.IntVal), int64(0)}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_7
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
	{
		var __t_tag_3 gopurs_runtime.Value = packet_0.P_payload
		_ = __t_tag_3
		if __t_tag_3.Type == 9 && __t_tag_3.IntVal == 834710033 {
			__t6 = int64(0)
			goto end_branch_6
		}
	}
	{
		var __t_tag_4 gopurs_runtime.Value = packet_0.P_payload
		_ = __t_tag_4
		if __t_tag_4.Type == 9 && __t_tag_4.IntVal == 1603531984 {
			__t6 = (*Constructor_Main_Payload[gopurs_runtime.Value])(packet_0.P_payload.UnsafePtr).V0.IntVal
			goto end_branch_6
		}
	}
	{
		var __t_tag_5 gopurs_runtime.Value = packet_0.P_payload
		_ = __t_tag_5
		if __t_tag_5.Type == 9 && __t_tag_5.IntVal == 2502599306 {
			__t6 = (*Constructor_Main_Tagged[gopurs_runtime.Value])(packet_0.P_payload.UnsafePtr).V1.IntVal
			goto end_branch_6
		}
	}
	{
		__t6 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match").IntVal
	}
end_branch_6:
	return gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(packet_0.P_left.P_column, packet_0.P_left.P_line), packet_0.P_right.P_score), __t0), __t1), __t2), __t6)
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
				__t0 = gopurs_runtime.Value{Type: 9, IntVal: 2502599306, UnsafePtr: unsafe.Pointer((&Constructor_Main_Tagged[gopurs_runtime.Value]{1, "zero", gopurs_runtime.Int(int64(0))}))}
				goto end_branch_0
			}
		}
		{
			__t0 = gopurs_runtime.Value{Type: 9, IntVal: 1603531984, UnsafePtr: unsafe.Pointer((&Constructor_Main_Payload[gopurs_runtime.Value]{1, gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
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
		clone.P_left = func() GRec_Main_4277396190 {
			clone := packet_1.P_left
			clone.P_column = gopurs_runtime.IntAdd(packet_1.P_left.P_column, amount_0)
			return clone
		}()
		clone.P_right = func() GRec_Main_1262595258 {
			clone := packet_1.P_right
			clone.P_score = gopurs_runtime.IntAdd(packet_1.P_right.P_score, amount_0)
			return clone
		}()
		clone.P_enabled = (packet_1.P_enabled) != (true)
		return clone
	}()
}

func Call_Main___gopurs_localrec_1(n_3_loop int64, packet_4_loop GRec_Main_1268297902, total_5_loop int64) int64 {
go__go_2_0_0:
	for {
		if false {
			continue go__go_2_0_0
		}
		var n_3 int64 = n_3_loop
		_ = n_3
		var packet_4 struct {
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
		} = packet_4_loop
		_ = packet_4
		var total_5 int64 = total_5_loop
		_ = total_5
		var __t2 int64
		{
			if (n_3) <= (int64(0)) {
				__t2 = total_5
				goto end_branch_2
			}
		}
		{
			next_6_1 := Call_Main_bump(int64(1), packet_4)
			n_3_loop = gopurs_runtime.IntSub(n_3, int64(1))
			packet_4_loop = next_6_1
			total_5_loop = gopurs_runtime.IntAdd(total_5, Call_Main_score(next_6_1))
			continue go__go_2_0_0
			__t2 = func() int64 { panic("unreachable") }()
		}
	end_branch_2:
		return __t2
	}
}

func Call_Main_run(count_0 int64, seed_1 int64) int64 {
	return Call_Main___gopurs_localrec_1(count_0, Call_Main_makePacket(seed_1), int64(0))
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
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
		if recordProjection_data.RecordKeys3 != nil && recordProjection_data.RecordKeys3.K0 == "active" && recordProjection_data.RecordKeys3.K1 == "label" && recordProjection_data.RecordKeys3.K2 == "score" {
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
		if recordProjection_data.RecordKeys4 != nil && recordProjection_data.RecordKeys4.K0 == "active" && recordProjection_data.RecordKeys4.K1 == "column" && recordProjection_data.RecordKeys4.K2 == "line" && recordProjection_data.RecordKeys4.K3 == "note" {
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
	return gopurs_runtime.RecordDict3("active", "label", "score", gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Str(orig.P_label), gopurs_runtime.Int(orig.P_score))
}

func BoxRec_Main_1268297902(orig GRec_Main_1268297902) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict4("enabled", "left", "payload", "right", gopurs_runtime.Bool(orig.P_enabled), BoxRec_Main_4277396190(orig.P_left), orig.P_payload, BoxRec_Main_1262595258(orig.P_right))
}

func BoxRec_Main_3451133678(orig GRec_Main_3451133678) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(orig.P_actual), gopurs_runtime.Int(orig.P_expected))
}

func BoxRec_Main_4277396190(orig GRec_Main_4277396190) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict4("active", "column", "line", "note", gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Int(orig.P_column), gopurs_runtime.Int(orig.P_line), orig.P_note)
}
