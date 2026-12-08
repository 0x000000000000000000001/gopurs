package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_2571433723 = struct {
	P_inj gopurs_runtime.Value
	P_prj gopurs_runtime.Value
}

func Get_Main_Inject_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 930202529, UnsafePtr: unsafe.Pointer(Call_Main_Inject_dollar_Dict(UnboxRec_Main_2571433723(x_0_box)))}
	})
}

var cache_Main_injectLeft gopurs_runtime.Value
var once_Main_injectLeft sync.Once

func Get_Main_injectLeft() gopurs_runtime.Value {
	once_Main_injectLeft.Do(func() {
		cache_Main_injectLeft = gopurs_runtime.Value{Type: 9, IntVal: 930202529, UnsafePtr: unsafe.Pointer((&Constructor_Main_Inject[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_0}))}
		}), gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if v_0.Type == 9 && v_0.IntVal == 3711209382 {
					__t0 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0}))}
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}
		end_branch_0:
			return __t0
		})}))}
	})
	return cache_Main_injectLeft
}

func Get_Main_inj() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_inj(gopurs_runtime.CoerceToStruct[Constructor_Main_Inject[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_box))
	})
}

var cache_Main_inj1 gopurs_runtime.Value
var once_Main_inj1 sync.Once

func Get_Main_inj1() gopurs_runtime.Value {
	once_Main_inj1.Do(func() {
		cache_Main_inj1 = gopurs_runtime.RecordGet(Get_Main_injectLeft(), "inj")
	})
	return cache_Main_inj1
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

type Constructor_Main_Inject[T_f any, T_g any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0049006e006a006500630074
func init() {
	gopurs_runtime.RegisterValueDict(930202529, "Constructor_Main_Inject", "inj", "prj")
}

func Call_Main_Inject_dollar_Dict(x_0 GRec_Main_2571433723) *Constructor_Main_Inject[gopurs_runtime.Value, gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Inject[gopurs_runtime.Value, gopurs_runtime.Value]](BoxRec_Main_2571433723(x_0))
}

func Call_Main_inj(dict_0 *Constructor_Main_Inject[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("inj", "prj")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

func UnboxRec_Main_2571433723(orig gopurs_runtime.Value) GRec_Main_2571433723 {
	_ = orig
	clone := struct {
		P_inj gopurs_runtime.Value
		P_prj gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_0() || (recordProjection_keys != nil && recordProjection_keys.K0 == "inj" && recordProjection_keys.K1 == "prj") {
			clone.P_inj = recordProjection_value0
			clone.P_prj = recordProjection_value1
			return clone
		}
	}
	clone.P_inj = gopurs_runtime.RecordGet(orig, "inj")
	clone.P_prj = gopurs_runtime.RecordGet(orig, "prj")
	return clone
}

func BoxRec_Main_2571433723(orig GRec_Main_2571433723) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, orig.P_inj, orig.P_prj)
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("inj", "prj")
