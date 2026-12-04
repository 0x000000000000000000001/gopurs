package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1230294989 = struct {
	P_fn  gopurs_runtime.Value
	P_val gopurs_runtime.Value
}

type GRec_Main_3714484201 = struct {
	P_fn  gopurs_runtime.Value
	P_val bool
}

func Get_Main_Test_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3423238824, UnsafePtr: unsafe.Pointer(Call_Main_Test_dollar_Dict(UnboxRec_Main_1230294989(x_0_box)))}
	})
}

func Get_Main_Test_dollar_Dict__1170844877() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3423238824, UnsafePtr: unsafe.Pointer(Rebox_Main_1531651672_2549914428(Call_Main_Test_dollar_Dict__1170844877(UnboxRec_Main_3714484201(x_0_box))))}
	})
}

func Get_Main_val() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_val)
}

var cache_Main_testBoolean gopurs_runtime.Value
var once_Main_testBoolean sync.Once

func Get_Main_testBoolean() gopurs_runtime.Value {
	once_Main_testBoolean.Do(func() {
		cache_Main_testBoolean = gopurs_runtime.Value{Type: 9, IntVal: 3423238824, UnsafePtr: unsafe.Pointer(Rebox_Main_1531651672_2549914428((&Constructor_Main_Test[bool]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return y_1
		}), true})))}
	})
	return cache_Main_testBoolean
}

func Get_Main_fn() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_fn(gopurs_runtime.CoerceToStruct[Constructor_Main_Test[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Main_fn__911227818() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_fn__911227818((__eta_norm_1_0_box.IntVal) != (0), (__eta_norm_0_unused_1_box.IntVal) != (0)))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("true", 4))
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = __local_var_1_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_Test[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 T_a
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0054006500730074
func init() {
	gopurs_runtime.RegisterValueDict(3423238824, "Constructor_Main_Test", "fn", "val")
}

func Call_Main_Test_dollar_Dict(x_0 GRec_Main_1230294989) *Constructor_Main_Test[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Test[gopurs_runtime.Value]](BoxRec_Main_1230294989(x_0))
}

func Call_Main_Test_dollar_Dict__1170844877(x_0 GRec_Main_3714484201) *Constructor_Main_Test[bool] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Test[bool]](BoxRec_Main_3714484201(x_0))
}

func Call_Main_val(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "val")
}

func Call_Main_fn(dict_0 *Constructor_Main_Test[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Main_fn__911227818(__eta_norm_1_0 bool, __eta_norm_0_unused_1 bool) bool {
	return true
}

func Rebox_Main_1531651672_2549914428(in *Constructor_Main_Test[bool]) *Constructor_Main_Test[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Test[gopurs_runtime.Value]{}
	out.V0 = in.V0
	out.V1 = gopurs_runtime.Bool(in.V1)
	return out
}

func UnboxRec_Main_1230294989(orig gopurs_runtime.Value) GRec_Main_1230294989 {
	_ = orig
	clone := struct {
		P_fn  gopurs_runtime.Value
		P_val gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "fn" && recordProjection_keys.K1 == "val" {
			clone.P_fn = recordProjection_value0
			clone.P_val = recordProjection_value1
			return clone
		}
	}
	clone.P_fn = gopurs_runtime.RecordGet(orig, "fn")
	clone.P_val = gopurs_runtime.RecordGet(orig, "val")
	return clone
}

func UnboxRec_Main_3714484201(orig gopurs_runtime.Value) GRec_Main_3714484201 {
	_ = orig
	clone := struct {
		P_fn  gopurs_runtime.Value
		P_val bool
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "fn" && recordProjection_keys.K1 == "val" {
			clone.P_fn = recordProjection_value0
			clone.P_val = (recordProjection_value1.IntVal) != (0)
			return clone
		}
	}
	clone.P_fn = gopurs_runtime.RecordGet(orig, "fn")
	clone.P_val = (gopurs_runtime.RecordGet(orig, "val").IntVal) != (0)
	return clone
}

func BoxRec_Main_1230294989(orig GRec_Main_1230294989) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, orig.P_fn, orig.P_val)
}

func BoxRec_Main_3714484201(orig GRec_Main_3714484201) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, orig.P_fn, gopurs_runtime.Bool(orig.P_val))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("fn", "val")
