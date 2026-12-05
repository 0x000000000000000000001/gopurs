package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_update() gopurs_runtime.Value {
	return gopurs_runtime.Func4(Call_Main_update)
}

var cache_Main_go__init gopurs_runtime.Value
var once_Main_go__init sync.Once

func Get_Main_go__init() gopurs_runtime.Value {
	once_Main_go__init.Do(func() {
		cache_Main_go__init = gopurs_runtime.RecordDict2("bar", "foo", gopurs_runtime.RecordDict2("baz", "qux", gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3))), gopurs_runtime.Int(int64(1)))
	})
	return cache_Main_go__init
}

var cache_Main_expected gopurs_runtime.Value
var once_Main_expected sync.Once

func Get_Main_expected() gopurs_runtime.Value {
	once_Main_expected.Do(func() {
		cache_Main_expected = gopurs_runtime.RecordDict2("bar", "foo", gopurs_runtime.RecordDict2("baz", "qux", gopurs_runtime.Int(int64(20)), gopurs_runtime.Int(int64(30))), gopurs_runtime.Int(int64(10)))
	})
	return cache_Main_expected
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func5(func(dictEq_0_box gopurs_runtime.Value, dictEq1_1_box gopurs_runtime.Value, dictEq2_2_box gopurs_runtime.Value, l_3_box gopurs_runtime.Value, r_4_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_check(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq_0_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq1_1_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](dictEq2_2_box), l_3_box, r_4_box))
	})
}

var cache_Main_after gopurs_runtime.Value
var once_Main_after sync.Once

func Get_Main_after() gopurs_runtime.Value {
	once_Main_after.Do(func() {
		cache_Main_after = Call_Main_update(Get_Main_go__init(), gopurs_runtime.Int(int64(10)), gopurs_runtime.Int(int64(20)), gopurs_runtime.Int(int64(30)))
	})
	return cache_Main_after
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
				if ((gopurs_runtime.RecordGet(Get_Main_after(), "foo").IntVal) == (int64(10))) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(Get_Main_after(), "bar"), "baz").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(Get_Main_expected(), "bar"), "baz").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(Get_Main_after(), "bar"), "qux").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(Get_Main_expected(), "bar"), "qux").IntVal))) {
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

func Call_Main_update(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value, v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordUpdate2(v_0, "foo", v1_1, "bar", gopurs_runtime.RecordUpdate2(gopurs_runtime.RecordGet(v_0, "bar"), "baz", v2_2, "qux", v3_3))
}

func Call_Main_check(dictEq_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value], dictEq1_1 *Constructor_Data_Eq_Eq[gopurs_runtime.Value], dictEq2_2 *Constructor_Data_Eq_Eq[gopurs_runtime.Value], l_3 gopurs_runtime.Value, r_4 gopurs_runtime.Value) bool {
	return ((gopurs_runtime.Apply2(dictEq_0.V0, gopurs_runtime.RecordGet(l_3, "foo"), gopurs_runtime.RecordGet(r_4, "foo")).IntVal) != (0)) && (((gopurs_runtime.Apply2(dictEq1_1.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(l_3, "bar"), "baz"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(r_4, "bar"), "baz")).IntVal) != (0)) && ((gopurs_runtime.Apply2(dictEq2_2.V0, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(l_3, "bar"), "qux"), gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(r_4, "bar"), "qux")).IntVal) != (0)))
}
