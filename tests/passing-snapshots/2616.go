package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1516408859 = struct {
	P_x string
	P_y int64
}

func Get_Main_F() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_F)
}

func Get_Main_F__153731162() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1516408859(Call_Main_F__153731162(UnboxRec_Main_1516408859(x_0_box)))
	})
}

func Get_Main_unF() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_unF)
}

func Get_Main_unF__153731162() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1516408859(Call_Main_unF__153731162(UnboxRec_Main_1516408859(v_0_box)))
	})
}

var cache_Main_functorF gopurs_runtime.Value
var once_Main_functorF sync.Once

func Get_Main_functorF() gopurs_runtime.Value {
	once_Main_functorF.Do(func() {
		cache_Main_functorF = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordUpdate1(m_1, "x", gopurs_runtime.Apply(f_0, gopurs_runtime.RecordGet(m_1, "x")))
		})}))}
	})
	return cache_Main_functorF
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

func Call_Main_F(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_F__153731162(x_0 GRec_Main_1516408859) GRec_Main_1516408859 {
	return x_0
}

func Call_Main_unF(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return v_0
}

func Call_Main_unF__153731162(v_0 GRec_Main_1516408859) GRec_Main_1516408859 {
	return v_0
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("x", "y")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

func UnboxRec_Main_1516408859(orig gopurs_runtime.Value) GRec_Main_1516408859 {
	_ = orig
	clone := struct {
		P_x string
		P_y int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_0() || (recordProjection_keys != nil && recordProjection_keys.K0 == "x" && recordProjection_keys.K1 == "y") {
			clone.P_x = recordProjection_value0.StrVal()
			clone.P_y = recordProjection_value1.IntVal
			return clone
		}
	}
	clone.P_x = gopurs_runtime.RecordGet(orig, "x").StrVal()
	clone.P_y = gopurs_runtime.RecordGet(orig, "y").IntVal
	return clone
}

func BoxRec_Main_1516408859(orig GRec_Main_1516408859) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_x), gopurs_runtime.Int(orig.P_y))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("x", "y")
