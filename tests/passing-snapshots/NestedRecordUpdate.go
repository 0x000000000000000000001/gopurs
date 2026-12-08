package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

type GRec_Main_1002279808 = struct {
	P_lhs int64
	P_rhs int64
}

type GRec_Main_264675791 = struct {
	P_baz int64
	P_qux GRec_Main_1002279808
}

type GRec_Main_3556008242 = struct {
	P_bar GRec_Main_264675791
	P_foo int64
}

func Get_Main_conj() gopurs_runtime.Value {
	return Get_Data_HeytingAlgebra_boolConj()
}

var cache_Main_go__init gopurs_runtime.Value
var once_Main_go__init sync.Once

func Get_Main_go__init() gopurs_runtime.Value {
	once_Main_go__init.Do(func() {
		cache_Main_go__init = BoxRec_Main_3556008242(GRec_Main_3556008242{GRec_Main_264675791{int64(2), GRec_Main_1002279808{int64(3), int64(4)}}, int64(1)})
	})
	return cache_Main_go__init
}

var cache_Main_updated gopurs_runtime.Value
var once_Main_updated sync.Once

func Get_Main_updated() gopurs_runtime.Value {
	once_Main_updated.Do(func() {
		cache_Main_updated = BoxRec_Main_3556008242(func() GRec_Main_3556008242 {
			clone := UnboxRec_Main_3556008242(Get_Main_go__init())
			clone.P_foo = int64(10)
			clone.P_bar = func() GRec_Main_264675791 {
				clone := UnboxRec_Main_3556008242(Get_Main_go__init()).P_bar
				clone.P_baz = int64(20)
				clone.P_qux = func() GRec_Main_1002279808 {
					clone := UnboxRec_Main_3556008242(Get_Main_go__init()).P_bar.P_qux
					clone.P_lhs = int64(30)
					clone.P_rhs = int64(40)
					return clone
				}()
				return clone
			}()
			return clone
		}())
	})
	return cache_Main_updated
}

var cache_Main_expected gopurs_runtime.Value
var once_Main_expected sync.Once

func Get_Main_expected() gopurs_runtime.Value {
	once_Main_expected.Do(func() {
		cache_Main_expected = BoxRec_Main_3556008242(GRec_Main_3556008242{GRec_Main_264675791{int64(20), GRec_Main_1002279808{int64(30), int64(40)}}, int64(10)})
	})
	return cache_Main_expected
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func6(func(dictEq_0_box gopurs_runtime.Value, dictEq1_1_box gopurs_runtime.Value, dictEq2_2_box gopurs_runtime.Value, dictEq3_3_box gopurs_runtime.Value, l_4_box gopurs_runtime.Value, r_5_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_check(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq_0_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq1_1_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq2_2_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq3_3_box), l_4_box, r_5_box))
	})
}

func Get_Main_check__1859319239() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_unused_0_box gopurs_runtime.Value, __eta_norm_0_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_check__1859319239(UnboxRec_Main_3556008242(__eta_norm_1_unused_0_box), UnboxRec_Main_3556008242(__eta_norm_0_unused_1_box)))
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
				if Call_Main_check__1859319239(struct {
					P_bar struct {
						P_baz int64
						P_qux struct {
							P_lhs int64
							P_rhs int64
						}
					}
					P_foo int64
				}{}, struct {
					P_bar struct {
						P_baz int64
						P_qux struct {
							P_lhs int64
							P_rhs int64
						}
					}
					P_foo int64
				}{}) {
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

func Call_Main_check(dictEq_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value], dictEq1_1 *Constructor_Data_Eq_Eq[gopurs_runtime.Value], dictEq2_2 *Constructor_Data_Eq_Eq[gopurs_runtime.Value], dictEq3_3 *Constructor_Data_Eq_Eq[gopurs_runtime.Value], l_4 gopurs_runtime.Value, r_5 gopurs_runtime.Value) bool {
	return ((gopurs_runtime.Apply2(dictEq_0.V0, gopurs_runtime.RecordGet(l_4, "foo"), gopurs_runtime.RecordGet(r_5, "foo")).IntVal) != (0)) && (((gopurs_runtime.Apply2(dictEq1_1.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(l_4, "bar"), "baz"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(r_5, "bar"), "baz")).IntVal) != (0)) && (((gopurs_runtime.Apply2(dictEq2_2.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(l_4, "bar"), "qux"), "lhs"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(r_5, "bar"), "qux"), "lhs")).IntVal) != (0)) && ((gopurs_runtime.Apply2(dictEq3_3.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(l_4, "bar"), "qux"), "rhs"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(r_5, "bar"), "qux"), "rhs")).IntVal) != (0))))
}

func Call_Main_check__1859319239(__eta_norm_1_unused_0 GRec_Main_3556008242, __eta_norm_0_unused_1 GRec_Main_3556008242) bool {
	return ((UnboxRec_Main_3556008242(Get_Main_updated()).P_foo) == (int64(10))) && (((UnboxRec_Main_3556008242(Get_Main_updated()).P_bar.P_baz) == (UnboxRec_Main_3556008242(Get_Main_expected()).P_bar.P_baz)) && (((UnboxRec_Main_3556008242(Get_Main_updated()).P_bar.P_qux.P_lhs) == (UnboxRec_Main_3556008242(Get_Main_expected()).P_bar.P_qux.P_lhs)) && ((UnboxRec_Main_3556008242(Get_Main_updated()).P_bar.P_qux.P_rhs) == (UnboxRec_Main_3556008242(Get_Main_expected()).P_bar.P_qux.P_rhs))))
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("bar", "foo")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

var cache___gopurs_record_keys_Main_1 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("baz", "qux")

func Get___gopurs_record_keys_Main_1() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_1
}

var cache___gopurs_record_keys_Main_2 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("lhs", "rhs")

func Get___gopurs_record_keys_Main_2() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_2
}

func UnboxRec_Main_1002279808(orig gopurs_runtime.Value) GRec_Main_1002279808 {
	_ = orig
	clone := struct {
		P_lhs int64
		P_rhs int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_2() || (recordProjection_keys != nil && recordProjection_keys.K0 == "lhs" && recordProjection_keys.K1 == "rhs") {
			clone.P_lhs = recordProjection_value0
			clone.P_rhs = recordProjection_value1
			return clone
		}
	}
	clone.P_lhs = gopurs_runtime.RecordGet(orig, "lhs").IntVal
	clone.P_rhs = gopurs_runtime.RecordGet(orig, "rhs").IntVal
	return clone
}

func UnboxRec_Main_264675791(orig gopurs_runtime.Value) GRec_Main_264675791 {
	_ = orig
	clone := struct {
		P_baz int64
		P_qux struct {
			P_lhs int64
			P_rhs int64
		}
	}{}
	clone.P_baz = gopurs_runtime.RecordGet(orig, "baz").IntVal
	clone.P_qux = UnboxRec_Main_1002279808(gopurs_runtime.RecordGet(orig, "qux"))
	return clone
}

func UnboxRec_Main_3556008242(orig gopurs_runtime.Value) GRec_Main_3556008242 {
	_ = orig
	clone := struct {
		P_bar struct {
			P_baz int64
			P_qux struct {
				P_lhs int64
				P_rhs int64
			}
		}
		P_foo int64
	}{}
	clone.P_bar = UnboxRec_Main_264675791(gopurs_runtime.RecordGet(orig, "bar"))
	clone.P_foo = gopurs_runtime.RecordGet(orig, "foo").IntVal
	return clone
}

func BoxRec_Main_1002279808(orig GRec_Main_1002279808) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_lhs), gopurs_runtime.Int(orig.P_rhs))
}

func BoxRec_Main_264675791(orig GRec_Main_264675791) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_baz), BoxRec_Main_1002279808(orig.P_qux))
}

func BoxRec_Main_3556008242(orig GRec_Main_3556008242) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, BoxRec_Main_264675791(orig.P_bar), gopurs_runtime.Int(orig.P_foo))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("lhs", "rhs")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys2("baz", "qux")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys2("bar", "foo")
