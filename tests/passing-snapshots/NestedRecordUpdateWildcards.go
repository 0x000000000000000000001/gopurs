package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

type GRec_Main_4283557083 = struct {
	P_baz int64
	P_qux int64
}

type GRec_Main_612891430 = struct {
	P_bar GRec_Main_4283557083
	P_foo int64
}

func Get_Main_update() gopurs_runtime.Value {
	return gopurs_runtime.Func4(Call_Main_update)
}

var cache_Main_go__init gopurs_runtime.Value
var once_Main_go__init sync.Once

func Get_Main_go__init() gopurs_runtime.Value {
	once_Main_go__init.Do(func() {
		cache_Main_go__init = BoxRec_Main_612891430(GRec_Main_612891430{GRec_Main_4283557083{int64(2), int64(3)}, int64(1)})
	})
	return cache_Main_go__init
}

func Get_Main_update__2934218642() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(_dollar_w0_unused_0_box gopurs_runtime.Value, _dollar_w1_1_box gopurs_runtime.Value, _dollar_w2_2_box gopurs_runtime.Value, _dollar_w3_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_612891430(Call_Main_update__2934218642(UnboxRec_Main_612891430(_dollar_w0_unused_0_box), _dollar_w1_1_box.IntVal, _dollar_w2_2_box.IntVal, _dollar_w3_3_box.IntVal))
	})
}

var cache_Main_after gopurs_runtime.Value
var once_Main_after sync.Once

func Get_Main_after() gopurs_runtime.Value {
	once_Main_after.Do(func() {
		cache_Main_after = BoxRec_Main_612891430(func() GRec_Main_612891430 {
			clone := UnboxRec_Main_612891430(Get_Main_go__init())
			clone.P_foo = int64(10)
			clone.P_bar = GRec_Main_4283557083{int64(20), int64(30)}
			return clone
		}())
	})
	return cache_Main_after
}

var cache_Main_expected gopurs_runtime.Value
var once_Main_expected sync.Once

func Get_Main_expected() gopurs_runtime.Value {
	once_Main_expected.Do(func() {
		cache_Main_expected = BoxRec_Main_612891430(GRec_Main_612891430{GRec_Main_4283557083{int64(20), int64(30)}, int64(10)})
	})
	return cache_Main_expected
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func5(func(dict_0_0_box gopurs_runtime.Value, dict_1_1_box gopurs_runtime.Value, dict_2_2_box gopurs_runtime.Value, l_3_box gopurs_runtime.Value, r_4_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_check(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dict_0_0_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dict_1_1_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dict_2_2_box), l_3_box, r_4_box))
	})
}

func Get_Main_check__754877583() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(l_unused_0_box gopurs_runtime.Value, r_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_check__754877583(UnboxRec_Main_612891430(l_unused_0_box), UnboxRec_Main_612891430(r_unused_1_box)))
	})
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = func() gopurs_runtime.Value {
			__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
			_ = __local_var_0_0
			var __t1 gopurs_runtime.Value
			{
				if Call_Main_check__754877583(GRec_Main_612891430{}, GRec_Main_612891430{}) {
					__t1 = __local_var_0_0
					goto end_branch_1
				}
			}
			{
				__t1 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					return Get_Data_Unit_unit()
				})
			}
		end_branch_1:
			return __t1
		}()
	})
	return cache_Main_main
}

func Call_Main_update(_dollar_w0_0 gopurs_runtime.Value, _dollar_w1_1 gopurs_runtime.Value, _dollar_w2_2 gopurs_runtime.Value, _dollar_w3_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordUpdate2(_dollar_w0_0, "foo", _dollar_w1_1, "bar", gopurs_runtime.RecordUpdate2(gopurs_runtime.RecordGet(_dollar_w0_0, "bar"), "baz", _dollar_w2_2, "qux", _dollar_w3_3))
}

func Call_Main_update__2934218642(_dollar_w0_unused_0 GRec_Main_612891430, _dollar_w1_1 int64, _dollar_w2_2 int64, _dollar_w3_3 int64) GRec_Main_612891430 {
	return func() GRec_Main_612891430 {
		clone := UnboxRec_Main_612891430(Get_Main_go__init())
		clone.P_foo = _dollar_w1_1
		clone.P_bar = GRec_Main_4283557083{_dollar_w2_2, _dollar_w3_3}
		return clone
	}()
}

func Call_Main_check(dict_0_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value], dict_1_1 *Constructor_Data_Eq_Eq[gopurs_runtime.Value], dict_2_2 *Constructor_Data_Eq_Eq[gopurs_runtime.Value], l_3 gopurs_runtime.Value, r_4 gopurs_runtime.Value) bool {
	return ((gopurs_runtime.Apply2(dict_0_0.V0, gopurs_runtime.RecordGet(l_3, "foo"), gopurs_runtime.RecordGet(r_4, "foo")).IntVal) != (0)) && (((gopurs_runtime.Apply2(dict_1_1.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(l_3, "bar"), "baz"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(r_4, "bar"), "baz")).IntVal) != (0)) && ((gopurs_runtime.Apply2(dict_2_2.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(l_3, "bar"), "qux"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(r_4, "bar"), "qux")).IntVal) != (0)))
}

func Call_Main_check__754877583(l_unused_0 GRec_Main_612891430, r_unused_1 GRec_Main_612891430) bool {
	return ((UnboxRec_Main_612891430(Get_Main_after()).P_foo) == (int64(10))) && (((UnboxRec_Main_612891430(Get_Main_after()).P_bar.P_baz) == (int64(20))) && ((UnboxRec_Main_612891430(Get_Main_after()).P_bar.P_qux) == (int64(30))))
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("bar", "foo")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

var cache___gopurs_record_keys_Main_1 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("baz", "qux")

func Get___gopurs_record_keys_Main_1() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_1
}

func UnboxRec_Main_4283557083(orig gopurs_runtime.Value) GRec_Main_4283557083 {
	_ = orig
	clone := struct {
		P_baz int64
		P_qux int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_1() || (recordProjection_keys != nil && recordProjection_keys.K0 == "baz" && recordProjection_keys.K1 == "qux") {
			clone.P_baz = recordProjection_value0
			clone.P_qux = recordProjection_value1
			return clone
		}
	}
	clone.P_baz = gopurs_runtime.RecordGet(orig, "baz").IntVal
	clone.P_qux = gopurs_runtime.RecordGet(orig, "qux").IntVal
	return clone
}

func UnboxRec_Main_612891430(orig gopurs_runtime.Value) GRec_Main_612891430 {
	_ = orig
	clone := struct {
		P_bar struct {
			P_baz int64
			P_qux int64
		}
		P_foo int64
	}{}
	clone.P_bar = UnboxRec_Main_4283557083(gopurs_runtime.RecordGet(orig, "bar"))
	clone.P_foo = gopurs_runtime.RecordGet(orig, "foo").IntVal
	return clone
}

func BoxRec_Main_4283557083(orig GRec_Main_4283557083) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_baz), gopurs_runtime.Int(orig.P_qux))
}

func BoxRec_Main_612891430(orig GRec_Main_612891430) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, BoxRec_Main_4283557083(orig.P_bar), gopurs_runtime.Int(orig.P_foo))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("baz", "qux")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys2("bar", "foo")
