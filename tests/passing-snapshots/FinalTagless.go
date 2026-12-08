package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_879484937 = struct {
	P_add gopurs_runtime.Value
	P_num gopurs_runtime.Value
}

func Get_Main_add1() gopurs_runtime.Value {
	return Get_Data_Semiring_numAdd()
}

func Get_Main_Id() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

func Get_Main_Id__3670367442() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Id__3670367442(__eta_norm_0_0_box.FloatVal())
	})
}

func Get_Main_E_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1955825563, UnsafePtr: unsafe.Pointer(Call_Main_E_dollar_Dict(UnboxRec_Main_879484937(x_0_box)))}
	})
}

func Get_Main_E_dollar_Dict__3879561812() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1955825563, UnsafePtr: unsafe.Pointer(Call_Main_E_dollar_Dict__3879561812(UnboxRec_Main_879484937(x_0_box)))}
	})
}

func Get_Main_runId() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_runId)
}

func Get_Main_num() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_num(gopurs_runtime.CoerceToStruct[Constructor_Main_E[gopurs_runtime.Value]](dict_0_box))
	})
}

var cache_Main_exprId gopurs_runtime.Value
var once_Main_exprId sync.Once

func Get_Main_exprId() gopurs_runtime.Value {
	once_Main_exprId.Do(func() {
		cache_Main_exprId = gopurs_runtime.Value{Type: 9, IntVal: 1955825563, UnsafePtr: unsafe.Pointer((&Constructor_Main_E[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Float((v_0.FloatVal()) + (v1_1.FloatVal()))
		}), Get_Main_Id()}))}
	})
	return cache_Main_exprId
}

func Get_Main_add() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_add(gopurs_runtime.CoerceToStruct[Constructor_Main_E[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Main_three() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_three)
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(Call_Main_runId(Call_Main_three(gopurs_runtime.Value{Type: 9, IntVal: 1955825563, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Main_E[gopurs_runtime.Value]](Get_Main_exprId()))})).FloatVal()))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_Id[T_a any] struct {
	Rc uint32
	V0 T_a
}

type Constructor_Main_E[T_e any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0045
func init() {
	gopurs_runtime.RegisterValueDict(1955825563, "Constructor_Main_E", "add", "num")
}

func Call_Main_Id__3670367442(__eta_norm_0_0 float64) gopurs_runtime.Value {
	return gopurs_runtime.Float(__eta_norm_0_0)
}

func Call_Main_E_dollar_Dict(x_0 GRec_Main_879484937) *Constructor_Main_E[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_E[gopurs_runtime.Value]](BoxRec_Main_879484937(x_0))
}

func Call_Main_E_dollar_Dict__3879561812(x_0 GRec_Main_879484937) *Constructor_Main_E[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_E[gopurs_runtime.Value]](BoxRec_Main_879484937(x_0))
}

func Call_Main_runId(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return v_0
}

func Call_Main_num(dict_0 *Constructor_Main_E[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V1
}

func Call_Main_add(dict_0 *Constructor_Main_E[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Main_three(dictE_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictE_0, "add"), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictE_0, "num"), gopurs_runtime.Float(1.0)), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictE_0, "num"), gopurs_runtime.Float(2.0)))
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("add", "num")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

func Rebox_Main_1386611502_3263178038(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[float64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[float64])(unsafe.Pointer(in))
}

func UnboxRec_Main_879484937(orig gopurs_runtime.Value) GRec_Main_879484937 {
	_ = orig
	clone := struct {
		P_add gopurs_runtime.Value
		P_num gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_0() || (recordProjection_keys != nil && recordProjection_keys.K0 == "add" && recordProjection_keys.K1 == "num") {
			clone.P_add = recordProjection_value0
			clone.P_num = recordProjection_value1
			return clone
		}
	}
	clone.P_add = gopurs_runtime.RecordGet(orig, "add")
	clone.P_num = gopurs_runtime.RecordGet(orig, "num")
	return clone
}

func BoxRec_Main_879484937(orig GRec_Main_879484937) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, orig.P_add, orig.P_num)
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("add", "num")
