package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Data_Ord_1910479069 = struct {
	P_Eq0     gopurs_runtime.Value
	P_compare gopurs_runtime.Value
}

func Get_Data_Ord_Ord_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Call_Data_Ord_Ord_dollar_Dict(UnboxRec_Data_Ord_1910479069(x_0_box)))}
	})
}

func Get_Data_Ord_Ord_dollar_Dict__4108678119() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_Data_Ord_2406510097_4177771502(Call_Data_Ord_Ord_dollar_Dict__4108678119(UnboxRec_Data_Ord_1910479069(x_0_box))))}
	})
}

func Get_Data_Ord_Ord_dollar_Dict__2468619815() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_Data_Ord_3308271157_4177771502(Call_Data_Ord_Ord_dollar_Dict__2468619815(UnboxRec_Data_Ord_1910479069(x_0_box))))}
	})
}

var cache_Data_Ord_ordInt gopurs_runtime.Value
var once_Data_Ord_ordInt sync.Once

func Get_Data_Ord_ordInt() gopurs_runtime.Value {
	once_Data_Ord_ordInt.Do(func() {
		cache_Data_Ord_ordInt = gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_Data_Ord_3308271157_4177771502((&Constructor_Data_Ord_Ord[int64]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}
		}), gopurs_runtime.Apply3(Get_Data_Ord_ordIntImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil})})))}
	})
	return cache_Data_Ord_ordInt
}

var cache_Data_Ord_ordChar gopurs_runtime.Value
var once_Data_Ord_ordChar sync.Once

func Get_Data_Ord_ordChar() gopurs_runtime.Value {
	once_Data_Ord_ordChar.Do(func() {
		cache_Data_Ord_ordChar = gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_Data_Ord_2406510097_4177771502((&Constructor_Data_Ord_Ord[string]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqChar()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqChar()))}
		}), gopurs_runtime.Apply3(Get_Data_Ord_ordCharImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil})})))}
	})
	return cache_Data_Ord_ordChar
}

func Get_Data_Ord_compare() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Ord_compare(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Data_Ord_greaterThan() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dictOrd_0_box gopurs_runtime.Value, a1_1_box gopurs_runtime.Value, a2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Data_Ord_greaterThan(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](dictOrd_0_box), a1_1_box, a2_2_box))
	})
}

func Get_Data_Ord_greaterThanOrEq() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dictOrd_0_box gopurs_runtime.Value, a1_1_box gopurs_runtime.Value, a2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Data_Ord_greaterThanOrEq(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](dictOrd_0_box), a1_1_box, a2_2_box))
	})
}

func Get_Data_Ord_lessThanOrEq() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dictOrd_0_box gopurs_runtime.Value, a1_1_box gopurs_runtime.Value, a2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Data_Ord_lessThanOrEq(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](dictOrd_0_box), a1_1_box, a2_2_box))
	})
}

type Constructor_Data_Ord_OrdRecord[T_rowlist any, T_row any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f004f00720064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f004f00720064005f004f00720064005200650063006f00720064
func init() {
	gopurs_runtime.RegisterValueDict(4162894775, "Constructor_Data_Ord_OrdRecord", "EqRecord0", "compareRecord")
}

type Constructor_Data_Ord_Ord[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f004f00720064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f004f00720064005f004f00720064
func init() {
	gopurs_runtime.RegisterValueDict(1435789946, "Constructor_Data_Ord_Ord", "Eq0", "compare")
}

type Constructor_Data_Ord_Ord1[T_f any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f004f00720064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f004f00720064005f004f007200640031
func init() {
	gopurs_runtime.RegisterValueDict(1632188299, "Constructor_Data_Ord_Ord1", "Eq10", "compare1")
}

func Call_Data_Ord_Ord_dollar_Dict(x_0 GRec_Data_Ord_1910479069) *Constructor_Data_Ord_Ord[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](BoxRec_Data_Ord_1910479069(x_0))
}

func Call_Data_Ord_Ord_dollar_Dict__4108678119(x_0 GRec_Data_Ord_1910479069) *Constructor_Data_Ord_Ord[string] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[string]](BoxRec_Data_Ord_1910479069(x_0))
}

func Call_Data_Ord_Ord_dollar_Dict__2468619815(x_0 GRec_Data_Ord_1910479069) *Constructor_Data_Ord_Ord[int64] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[int64]](BoxRec_Data_Ord_1910479069(x_0))
}

func Call_Data_Ord_compare(dict_0 *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V1
}

func Call_Data_Ord_greaterThan(dictOrd_0 *Constructor_Data_Ord_Ord[gopurs_runtime.Value], a1_1 gopurs_runtime.Value, a2_2 gopurs_runtime.Value) bool {
	var __t_tag_0 uint32 = uint32(gopurs_runtime.Apply2(dictOrd_0.V1, a1_1, a2_2).IntVal)
	_ = __t_tag_0
	return (uint32(__t_tag_0) == 380165415)
}

func Call_Data_Ord_greaterThanOrEq(dictOrd_0 *Constructor_Data_Ord_Ord[gopurs_runtime.Value], a1_1 gopurs_runtime.Value, a2_2 gopurs_runtime.Value) bool {
	var __t_tag_0 uint32 = uint32(gopurs_runtime.Apply2(dictOrd_0.V1, a1_1, a2_2).IntVal)
	_ = __t_tag_0
	return (uint32(__t_tag_0) == 1527465420) != (true)
}

func Call_Data_Ord_lessThanOrEq(dictOrd_0 *Constructor_Data_Ord_Ord[gopurs_runtime.Value], a1_1 gopurs_runtime.Value, a2_2 gopurs_runtime.Value) bool {
	var __t_tag_0 uint32 = uint32(gopurs_runtime.Apply2(dictOrd_0.V1, a1_1, a2_2).IntVal)
	_ = __t_tag_0
	return (uint32(__t_tag_0) == 380165415) != (true)
}

func Rebox_Data_Ord_2406510097_4177771502(in *Constructor_Data_Ord_Ord[string]) *Constructor_Data_Ord_Ord[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Ord_Ord[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_Ord_3308271157_4177771502(in *Constructor_Data_Ord_Ord[int64]) *Constructor_Data_Ord_Ord[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Ord_Ord[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_Ord_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func Rebox_Data_Ord_3790796878_1140313009(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[string])(unsafe.Pointer(in))
}

func UnboxRec_Data_Ord_1910479069(orig gopurs_runtime.Value) GRec_Data_Ord_1910479069 {
	_ = orig
	clone := struct {
		P_Eq0     gopurs_runtime.Value
		P_compare gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "Eq0" && recordProjection_keys.K1 == "compare" {
			clone.P_Eq0 = recordProjection_value0
			clone.P_compare = recordProjection_value1
			return clone
		}
	}
	clone.P_Eq0 = gopurs_runtime.RecordGet(orig, "Eq0")
	clone.P_compare = gopurs_runtime.RecordGet(orig, "compare")
	return clone
}

func BoxRec_Data_Ord_1910479069(orig GRec_Data_Ord_1910479069) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4f7264_0, orig.P_Eq0, orig.P_compare)
}

func Get_Data_Ord_ordArrayImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Ord_OrdArrayImpl
}

func Get_Data_Ord_ordBooleanImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Ord_OrdBooleanImpl
}

func Get_Data_Ord_ordCharImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Ord_OrdCharImpl
}

func Get_Data_Ord_ordIntImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Ord_OrdIntImpl
}

func Get_Data_Ord_ordNumberImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Ord_OrdNumberImpl
}

func Get_Data_Ord_ordStringImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Ord_OrdStringImpl
}

var GopursRecordKeys_446174615f4f7264_0 = gopurs_runtime.InternRecordKeys2("Eq0", "compare")
