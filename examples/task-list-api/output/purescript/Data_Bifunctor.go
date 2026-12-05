package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Data_Bifunctor_identity() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Data_Bifunctor_identity)
}

func Get_Data_Bifunctor_Bifunctor_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4141114362, UnsafePtr: unsafe.Pointer(Call_Data_Bifunctor_Bifunctor_dollar_Dict(func() struct {
			P_bimap gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_bimap gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "bimap" {
					clone.P_bimap = recordProjection_data.V0
					return clone
				}
			}
			clone.P_bimap = gopurs_runtime.RecordGet(orig, "bimap")
			return clone
		}()))}
	})
}

func Get_Data_Bifunctor_bimap() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Bifunctor_bimap(gopurs_runtime.CoerceToStruct[Constructor_Data_Bifunctor_Bifunctor[gopurs_runtime.Value]](dict_0_box))
	})
}

var cache_Data_Bifunctor_bifunctorEither gopurs_runtime.Value
var once_Data_Bifunctor_bifunctorEither sync.Once

func Get_Data_Bifunctor_bifunctorEither() gopurs_runtime.Value {
	once_Data_Bifunctor_bifunctorEither.Do(func() {
		cache_Data_Bifunctor_bifunctorEither = gopurs_runtime.Value{Type: 9, IntVal: 4141114362, UnsafePtr: unsafe.Pointer((&Constructor_Data_Bifunctor_Bifunctor[gopurs_runtime.Value]{1, gopurs_runtime.Func3(func(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if v2_2.Type == 9 && v2_2.IntVal == 3711209382 {
					__t0 = gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Apply(v_0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v2_2.UnsafePtr).V0)})}
					goto end_branch_0
				}
			}
			{
				if v2_2.Type == 9 && v2_2.IntVal == 2465973597 {
					__t0 = gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Apply(v1_1, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v2_2.UnsafePtr).V0)})}
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		})}))}
	})
	return cache_Data_Bifunctor_bifunctorEither
}

func Get_Data_Bifunctor_bimap__369656896() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_unused_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Data_Bifunctor_bimap__369656896(__eta_norm_1_0_box, __eta_norm_0_unused_1_box, v2_2_box)
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()
	})
}

func Get_Data_Bifunctor_lmap() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dictBifunctor_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Bifunctor_lmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Bifunctor_Bifunctor[gopurs_runtime.Value]](dictBifunctor_0_box), f_1_box)
	})
}

func Get_Data_Bifunctor_lmap__1770606886() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(f_0_box gopurs_runtime.Value, v2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Data_Bifunctor_lmap__1770606886(f_0_box, v2_1_box)
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()
	})
}

type Constructor_Data_Bifunctor_Bifunctor[T_f any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f0042006900660075006e00630074006f0072:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f0042006900660075006e00630074006f0072005f0042006900660075006e00630074006f0072
func init() {
	gopurs_runtime.RegisterValueDict(4141114362, "Constructor_Data_Bifunctor_Bifunctor", "bimap")
}

func Call_Data_Bifunctor_identity(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Data_Bifunctor_Bifunctor_dollar_Dict(x_0 struct {
	P_bimap gopurs_runtime.Value
}) *Constructor_Data_Bifunctor_Bifunctor[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Bifunctor_Bifunctor[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_446174615f426966756e63746f72_0, orig.P_bimap)
	}())
}

func Call_Data_Bifunctor_bimap(dict_0 *Constructor_Data_Bifunctor_Bifunctor[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Data_Bifunctor_bimap__369656896(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_unused_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value) struct {
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 bool
} {
	var __t0 struct {
		V0 gopurs_runtime.Value
		V1 gopurs_runtime.Value
		V2 bool
	}
	{
		if v2_2.Type == 9 && v2_2.IntVal == 3711209382 {
			__t0 = struct {
				V0 gopurs_runtime.Value
				V1 gopurs_runtime.Value
				V2 bool
			}{gopurs_runtime.Apply(__eta_norm_1_0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v2_2.UnsafePtr).V0), gopurs_runtime.Value{}, false}
			goto end_branch_0
		}
	}
	{
		if v2_2.Type == 9 && v2_2.IntVal == 2465973597 {
			__t0 = func() struct {
				V0 gopurs_runtime.Value
				V1 gopurs_runtime.Value
				V2 bool
			} { _v := v2_2; if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
				return struct {
					V0 gopurs_runtime.Value
					V1 gopurs_runtime.Value
					V2 bool
				}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
			}; return struct {
				V0 gopurs_runtime.Value
				V1 gopurs_runtime.Value
				V2 bool
			}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false} }()
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[struct {
			V0 gopurs_runtime.Value
			V1 gopurs_runtime.Value
			V2 bool
		}]("Failed pattern match")
	}
end_branch_0:
	return __t0
}

func Call_Data_Bifunctor_lmap(dictBifunctor_0 *Constructor_Data_Bifunctor_Bifunctor[gopurs_runtime.Value], f_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dictBifunctor_0.V0, f_1, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_2
	}))
}

func Call_Data_Bifunctor_lmap__1770606886(f_0 gopurs_runtime.Value, v2_1 gopurs_runtime.Value) struct {
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 bool
} {
	var __t0 struct {
		V0 gopurs_runtime.Value
		V1 gopurs_runtime.Value
		V2 bool
	}
	{
		if v2_1.Type == 9 && v2_1.IntVal == 3711209382 {
			__t0 = struct {
				V0 gopurs_runtime.Value
				V1 gopurs_runtime.Value
				V2 bool
			}{gopurs_runtime.Apply(f_0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v2_1.UnsafePtr).V0), gopurs_runtime.Value{}, false}
			goto end_branch_0
		}
	}
	{
		if v2_1.Type == 9 && v2_1.IntVal == 2465973597 {
			__t0 = func() struct {
				V0 gopurs_runtime.Value
				V1 gopurs_runtime.Value
				V2 bool
			} { _v := v2_1; if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
				return struct {
					V0 gopurs_runtime.Value
					V1 gopurs_runtime.Value
					V2 bool
				}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
			}; return struct {
				V0 gopurs_runtime.Value
				V1 gopurs_runtime.Value
				V2 bool
			}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false} }()
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[struct {
			V0 gopurs_runtime.Value
			V1 gopurs_runtime.Value
			V2 bool
		}]("Failed pattern match")
	}
end_branch_0:
	return __t0
}

var GopursRecordKeys_446174615f426966756e63746f72_0 = gopurs_runtime.InternRecordKeys1("bimap")
