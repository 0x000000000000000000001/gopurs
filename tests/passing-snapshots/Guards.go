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
	return gopurs_runtime.Func2(func(n_0_box gopurs_runtime.Value, m_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_min__1100613830(n_0_box.StrVal(), m_1_box.StrVal()))
	})
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = func() gopurs_runtime.Value {
			var __t2 string
			{
				var __t_tag_1 uint32 = func(ordCmp_x_0 string, ordCmp_y_0 string) uint32 {
					if (ordCmp_x_0) < (ordCmp_y_0) {
						return uint32(1527465420)
					}
					if (ordCmp_x_0) == (ordCmp_y_0) {
						return uint32(902936544)
					}
					return uint32(380165415)
				}("Done", "ZZZZ")
				_ = __t_tag_1
				if uint32(__t_tag_1) == 1527465420 {
					__t2 = "Done"
					goto end_branch_2
				}
			}
			{
				__t2 = "ZZZZ"
			}
		end_branch_2:
			return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(__t2))
		}()
	})
	return cache_Main_main
}

func Call_Main_min(dictOrd_0 *Constructor_Data_Ord_Ord[gopurs_runtime.Value], n_1 gopurs_runtime.Value, m_2 gopurs_runtime.Value) gopurs_runtime.Value {
	var __t1 gopurs_runtime.Value
	{
		var __t_tag_0 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, n_1, m_2)
		_ = __t_tag_0
		if uint32(__t_tag_0.IntVal) == 1527465420 {
			__t1 = n_1
			goto end_branch_1
		}
	}
	{
		__t1 = m_2
	}
end_branch_1:
	return __t1
}

func Call_Main_min__1100613830(n_0 string, m_1 string) string {
	var __t2 string
	{
		var __t_tag_1 uint32 = func(ordCmp_x_0 string, ordCmp_y_0 string) uint32 {
			if (ordCmp_x_0) < (ordCmp_y_0) {
				return uint32(1527465420)
			}
			if (ordCmp_x_0) == (ordCmp_y_0) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(n_0, m_1)
		_ = __t_tag_1
		if uint32(__t_tag_1) == 1527465420 {
			__t2 = n_0
			goto end_branch_2
		}
	}
	{
		__t2 = m_1
	}
end_branch_2:
	return __t2
}
