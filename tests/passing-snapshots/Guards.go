package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_min() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dictOrd_0_box gopurs_runtime.Value, n_1_box gopurs_runtime.Value, m_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_min(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](dictOrd_0_box), n_1_box, m_2_box)
	})
}

func Get_Main_min__1100613830() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_min__1100613830(__eta_norm_1_0_box.StrVal(), __eta_norm_0_1_box.StrVal()))
	})
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

func Call_Main_min(dictOrd_0 *Constructor_Data_Ord_Ord[gopurs_runtime.Value], n_1 gopurs_runtime.Value, m_2 gopurs_runtime.Value) gopurs_runtime.Value {
	{
		var __t_tag_0 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, n_1, m_2)
		_ = __t_tag_0
		if uint32(__t_tag_0.IntVal) == 1527465420 {
			return n_1
		}
	}
	{
		return m_2
	}
}

func Call_Main_min__1100613830(__eta_norm_1_0 string, __eta_norm_0_1 string) string {
	{
		if (__eta_norm_1_0) < (__eta_norm_0_1) {
			return __eta_norm_1_0
		}
	}
	{
		return __eta_norm_0_1
	}
}
