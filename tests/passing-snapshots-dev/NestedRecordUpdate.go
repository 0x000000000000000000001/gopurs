package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_go__init gopurs_runtime.Value
var once_Main_go__init sync.Once

func Get_Main_go__init() gopurs_runtime.Value {
	once_Main_go__init.Do(func() {
		cache_Main_go__init = gopurs_runtime.RecordDict2("bar", "foo", gopurs_runtime.RecordDict2("baz", "qux", gopurs_runtime.Int(int64(2)), gopurs_runtime.RecordDict2("lhs", "rhs", gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(4)))), gopurs_runtime.Int(int64(1)))
	})
	return cache_Main_go__init
}

var cache_Main_updated gopurs_runtime.Value
var once_Main_updated sync.Once

func Get_Main_updated() gopurs_runtime.Value {
	once_Main_updated.Do(func() {
		cache_Main_updated = gopurs_runtime.RecordUpdate2(Get_Main_go__init(), "foo", gopurs_runtime.Int(int64(10)), "bar", gopurs_runtime.RecordUpdate2(gopurs_runtime.RecordGet(Get_Main_go__init(), "bar"), "baz", gopurs_runtime.Int(int64(20)), "qux", gopurs_runtime.RecordUpdate2(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(Get_Main_go__init(), "bar"), "qux"), "lhs", gopurs_runtime.Int(int64(30)), "rhs", gopurs_runtime.Int(int64(40)))))
	})
	return cache_Main_updated
}

var cache_Main_expected gopurs_runtime.Value
var once_Main_expected sync.Once

func Get_Main_expected() gopurs_runtime.Value {
	once_Main_expected.Do(func() {
		cache_Main_expected = gopurs_runtime.RecordDict2("bar", "foo", gopurs_runtime.RecordDict2("baz", "qux", gopurs_runtime.Int(int64(20)), gopurs_runtime.RecordDict2("lhs", "rhs", gopurs_runtime.Int(int64(30)), gopurs_runtime.Int(int64(40)))), gopurs_runtime.Int(int64(10)))
	})
	return cache_Main_expected
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func6(func(dictEq_0_box gopurs_runtime.Value, dictEq1_1_box gopurs_runtime.Value, dictEq2_2_box gopurs_runtime.Value, dictEq3_3_box gopurs_runtime.Value, l_4_box gopurs_runtime.Value, r_5_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_check(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq_0_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq1_1_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq2_2_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq3_3_box), l_4_box, r_5_box))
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
				if ((gopurs_runtime.RecordGet(Get_Main_updated(), "foo").IntVal) == (int64(10))) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(Get_Main_updated(), "bar"), "baz").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(Get_Main_expected(), "bar"), "baz").IntVal)) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(Get_Main_updated(), "bar"), "qux"), "lhs").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(Get_Main_expected(), "bar"), "qux"), "lhs").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(Get_Main_updated(), "bar"), "qux"), "rhs").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(Get_Main_expected(), "bar"), "qux"), "rhs").IntVal)))) {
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
