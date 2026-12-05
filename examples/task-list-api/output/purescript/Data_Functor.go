package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Data_Functor_Functor_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(Call_Data_Functor_Functor_dollar_Dict(func() struct {
			P_map gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_map gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "map" {
					clone.P_map = recordProjection_data.V0
					return clone
				}
			}
			clone.P_map = gopurs_runtime.RecordGet(orig, "map")
			return clone
		}()))}
	})
}

func Get_Data_Functor_go__map() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Data_Functor_map__3993377412() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Data_Functor_map__3993377412)
}

func Get_Data_Functor_map__659300932() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Data_Functor_map__659300932)
}

func Get_Data_Functor_map__892226419() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dict_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Functor_map__892226419(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dict_0_box), __eta_norm_1_unused_1_box, __eta_norm_0_2_box)
	})
}

func Get_Data_Functor_map__1992357939() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dict_0_box gopurs_runtime.Value, __eta_norm_1_unused_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Functor_map__1992357939(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dict_0_box), __eta_norm_1_unused_1_box, __eta_norm_0_2_box)
	})
}

func Get_Data_Functor_map__1571501525() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Data_Functor_map__1571501525)
}

func Get_Data_Functor_map__1965692679() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Data_Functor_map__1965692679)
}

func Get_Data_Functor_map__1593645064() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Data_Functor_map__1593645064)
}

func Get_Data_Functor_void() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictFunctor_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Functor_void(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0_box))
	})
}

var cache_Data_Functor_functorArray gopurs_runtime.Value
var once_Data_Functor_functorArray sync.Once

func Get_Data_Functor_functorArray() gopurs_runtime.Value {
	once_Data_Functor_functorArray.Do(func() {
		cache_Data_Functor_functorArray = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, Get_Data_Functor_arrayMap()}))}
	})
	return cache_Data_Functor_functorArray
}

type Constructor_Data_Functor_Functor[T_f any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00460075006e00630074006f0072:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00460075006e00630074006f0072005f00460075006e00630074006f0072
func init() {
	gopurs_runtime.RegisterValueDict(929368378, "Constructor_Data_Functor_Functor", "map")
}

func Call_Data_Functor_Functor_dollar_Dict(x_0 struct {
	P_map gopurs_runtime.Value
}) *Constructor_Data_Functor_Functor[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_446174615f46756e63746f72_0, orig.P_map)
	}())
}

func Call_Data_Functor_go__map(dict_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Data_Functor_map__3993377412(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Effect_Aff_functorAff()).V0, __eta_norm_1_0, __eta_norm_0_1)
}

func Call_Data_Functor_map__659300932(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Effect_Aff_functorAff()).V0, __eta_norm_1_0, __eta_norm_0_1)
}

func Call_Data_Functor_map__892226419(dict_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dict_0.V0, Get_Data_Either_Right(), __eta_norm_0_2)
}

func Call_Data_Functor_map__1992357939(dict_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dict_0.V0, Get_Data_Either_Right(), __eta_norm_0_2)
}

func Call_Data_Functor_map__1571501525(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Effect_functorEffect()).V0, __eta_norm_1_0, __eta_norm_0_1)
}

func Call_Data_Functor_map__1965692679(__eta_norm_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Effect_functorEffect()).V0, __eta_norm_0_0)
}

func Call_Data_Functor_map__1593645064(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Effect_applyEffect()).V0, gopurs_runtime.Value{}), "map"), __eta_norm_1_0, __eta_norm_0_1)
}

func Call_Data_Functor_void(dictFunctor_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply(dictFunctor_0.V0, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return Get_Data_Unit_unit()
	}))
}

func Get_Data_Functor_arrayMap() gopurs_runtime.Value {
	return _Gopurs_Data_Functor_ArrayMap
}

var GopursRecordKeys_446174615f46756e63746f72_0 = gopurs_runtime.InternRecordKeys1("map")
