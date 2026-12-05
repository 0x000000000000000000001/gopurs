package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Data_Semigroup_Semigroup_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer(Call_Data_Semigroup_Semigroup_dollar_Dict(func() struct {
			P_append gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_append gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "append" {
					clone.P_append = recordProjection_data.V0
					return clone
				}
			}
			clone.P_append = gopurs_runtime.RecordGet(orig, "append")
			return clone
		}()))}
	})
}

func Get_Data_Semigroup_Semigroup_dollar_Dict__309322854() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer(Rebox_Data_Semigroup_443971153_4179793454(Call_Data_Semigroup_Semigroup_dollar_Dict__309322854(func() struct {
			P_append gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_append gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "append" {
					clone.P_append = recordProjection_data.V0
					return clone
				}
			}
			clone.P_append = gopurs_runtime.RecordGet(orig, "append")
			return clone
		}())))}
	})
}

var cache_Data_Semigroup_semigroupString gopurs_runtime.Value
var once_Data_Semigroup_semigroupString sync.Once

func Get_Data_Semigroup_semigroupString() gopurs_runtime.Value {
	once_Data_Semigroup_semigroupString.Do(func() {
		cache_Data_Semigroup_semigroupString = gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer(Rebox_Data_Semigroup_443971153_4179793454((&Constructor_Data_Semigroup_Semigroup[string]{1, Get_Data_Semigroup_concatString()})))}
	})
	return cache_Data_Semigroup_semigroupString
}

var cache_Data_Semigroup_semigroupArray gopurs_runtime.Value
var once_Data_Semigroup_semigroupArray sync.Once

func Get_Data_Semigroup_semigroupArray() gopurs_runtime.Value {
	once_Data_Semigroup_semigroupArray.Do(func() {
		cache_Data_Semigroup_semigroupArray = gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer(Rebox_Data_Semigroup_986430664_4179793454((&Constructor_Data_Semigroup_Semigroup[[]gopurs_runtime.Value]{1, Get_Data_Semigroup_concatArray()})))}
	})
	return cache_Data_Semigroup_semigroupArray
}

func Get_Data_Semigroup_go__append() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Semigroup_go__append(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Data_Semigroup_append__1378821858() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Data_Semigroup_append__1378821858(__eta_norm_1_0_box.StrVal(), __eta_norm_0_1_box.StrVal()))
	})
}

func Get_Data_Semigroup_append__918918810() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_unused_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Data_Semigroup_append__918918810(__eta_norm_1_unused_0_box.StrVal(), __eta_norm_0_1_box.StrVal()))
	})
}

func Get_Data_Semigroup_append__3000920326() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Data_Semigroup_append__3000920326(__eta_norm_1_0_box.StrVal(), __eta_norm_0_1_box.StrVal()))
	})
}

type Constructor_Data_Semigroup_SemigroupRecord[T_rowlist any, T_row any, T_subrow any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00530065006d006900670072006f00750070:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00530065006d006900670072006f00750070005f00530065006d006900670072006f00750070005200650063006f00720064
func init() {
	gopurs_runtime.RegisterValueDict(3847494007, "Constructor_Data_Semigroup_SemigroupRecord", "appendRecord")
}

type Constructor_Data_Semigroup_Semigroup[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00530065006d006900670072006f00750070:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00530065006d006900670072006f00750070005f00530065006d006900670072006f00750070
func init() {
	gopurs_runtime.RegisterValueDict(2053112122, "Constructor_Data_Semigroup_Semigroup", "append")
}

func Call_Data_Semigroup_Semigroup_dollar_Dict(x_0 struct {
	P_append gopurs_runtime.Value
}) *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_446174615f53656d6967726f7570_0, orig.P_append)
	}())
}

func Call_Data_Semigroup_Semigroup_dollar_Dict__309322854(x_0 struct {
	P_append gopurs_runtime.Value
}) *Constructor_Data_Semigroup_Semigroup[string] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[string]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_446174615f53656d6967726f7570_0, orig.P_append)
	}())
}

func Call_Data_Semigroup_go__append(dict_0 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Data_Semigroup_append__1378821858(__eta_norm_1_0 string, __eta_norm_0_1 string) string {
	return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(Rebox_Data_Semigroup_1201789390_1950344881(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString())).V0, gopurs_runtime.Value{}), "append"), gopurs_runtime.Str(__eta_norm_1_0), gopurs_runtime.Str(__eta_norm_0_1)).StrVal()
}

func Call_Data_Semigroup_append__918918810(__eta_norm_1_unused_0 string, __eta_norm_0_1 string) string {
	return gopurs_runtime.ConcatString(Get_Main_selectTasks().StrVal(), __eta_norm_0_1)
}

func Call_Data_Semigroup_append__3000920326(__eta_norm_1_0 string, __eta_norm_0_1 string) string {
	return gopurs_runtime.ConcatString(__eta_norm_1_0, __eta_norm_0_1)
}

func Rebox_Data_Semigroup_1201789390_1950344881(in *Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]) *Constructor_Data_Monoid_Monoid[string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Monoid_Monoid[string]{}
	out.V0 = in.V0
	out.V1 = in.V1.StrVal()
	return out
}

func Rebox_Data_Semigroup_443971153_4179793454(in *Constructor_Data_Semigroup_Semigroup[string]) *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_Semigroup_986430664_4179793454(in *Constructor_Data_Semigroup_Semigroup[[]gopurs_runtime.Value]) *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Get_Data_Semigroup_concatArray() gopurs_runtime.Value {
	return _Gopurs_Data_Semigroup_ConcatArray
}

func Get_Data_Semigroup_concatString() gopurs_runtime.Value {
	return _Gopurs_Data_Semigroup_ConcatString
}

var GopursRecordKeys_446174615f53656d6967726f7570_0 = gopurs_runtime.InternRecordKeys1("append")
