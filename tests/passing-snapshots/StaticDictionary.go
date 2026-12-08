package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

func Get_Main_negate() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_negate(a_0_box.IntVal))
	})
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2867988789()
}

func Get_Main_assertEqual1() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__1066131861()
}

func Get_Main_callUse() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_callUse(n_0_box.IntVal))
	})
}

func Get_Main_callRun() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_callRun(n_0_box.IntVal))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_0_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_callRun(int64(7)), int64(8)}), gopurs_runtime.Value{})
		_ = _dollar___unused_0_0
		_dollar___unused_1_1 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_callUse(int64(7)), int64(9)}), gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		v_2_3 := Call_Worker_runSummary(int64(7))
		_ = v_2_3
		var __t4 string
		if v_2_3.V2 {
			__t4 = v_2_3.V1.P_name
		} else {
			__t4 = ""
		}
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___895398247(Rebox_Main_1386611502_1514099793(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), "", struct {
			P_actual   string
			P_expected string
		}{__t4, "alpha"}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_5 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_callRun(int64(-1)), int64(-1)}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_5
		_dollar___unused_4_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_callUse(int64(-1)), int64(-1)}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_6
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_negate(a_0 int64) int64 {
	return gopurs_runtime.IntNegate(a_0)
}

func Call_Main_callUse(n_0 int64) int64 {
	v_1_0 := Call_Worker_useSummary(n_0)
	if !v_1_0.V2 {
		return int64(-1)
	} else {
		return v_1_0.V1.P_id
	}
}

func Call_Main_callRun(n_0 int64) int64 {
	v_1_0 := Call_Worker_runSummary(n_0)
	if !v_1_0.V2 {
		return int64(-1)
	} else {
		return v_1_0.V1.P_id
	}
}

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func BoxRec_Main_1632667294(orig struct {
	P_active bool
	P_id     int64
	P_name   string
}) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Int(orig.P_id), gopurs_runtime.Str(orig.P_name))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys3("active", "id", "name")
