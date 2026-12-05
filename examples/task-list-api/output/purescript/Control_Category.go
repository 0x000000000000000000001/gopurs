package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Control_Category_2035439735 = struct {
	P_Semigroupoid0 gopurs_runtime.Value
	P_identity      gopurs_runtime.Value
}

func Get_Control_Category_Category_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 784524589, UnsafePtr: unsafe.Pointer(Call_Control_Category_Category_dollar_Dict(UnboxRec_Control_Category_2035439735(x_0_box)))}
	})
}

func Get_Control_Category_identity() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Control_Category_identity)
}

var cache_Control_Category_categoryFn gopurs_runtime.Value
var once_Control_Category_categoryFn sync.Once

func Get_Control_Category_categoryFn() gopurs_runtime.Value {
	once_Control_Category_categoryFn.Do(func() {
		cache_Control_Category_categoryFn = gopurs_runtime.Value{Type: 9, IntVal: 784524589, UnsafePtr: unsafe.Pointer((&Constructor_Control_Category_Category[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 350442445, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 350442445, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()))}
		}), gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_0
		})}))}
	})
	return cache_Control_Category_categoryFn
}

func Get_Control_Category_identity__1909583636() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Control_Category_identity__1909583636)
}

type Constructor_Control_Category_Category[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f00430061007400650067006f00720079:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f00430061007400650067006f00720079005f00430061007400650067006f00720079
func init() {
	gopurs_runtime.RegisterValueDict(784524589, "Constructor_Control_Category_Category", "Semigroupoid0", "identity")
}

func Call_Control_Category_Category_dollar_Dict(x_0 GRec_Control_Category_2035439735) *Constructor_Control_Category_Category[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Control_Category_Category[gopurs_runtime.Value]](BoxRec_Control_Category_2035439735(x_0))
}

func Call_Control_Category_identity(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "identity")
}

func Call_Control_Category_identity__1909583636(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func UnboxRec_Control_Category_2035439735(orig gopurs_runtime.Value) GRec_Control_Category_2035439735 {
	_ = orig
	clone := struct {
		P_Semigroupoid0 gopurs_runtime.Value
		P_identity      gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "Semigroupoid0" && recordProjection_keys.K1 == "identity" {
			clone.P_Semigroupoid0 = recordProjection_value0
			clone.P_identity = recordProjection_value1
			return clone
		}
	}
	clone.P_Semigroupoid0 = gopurs_runtime.RecordGet(orig, "Semigroupoid0")
	clone.P_identity = gopurs_runtime.RecordGet(orig, "identity")
	return clone
}

func BoxRec_Control_Category_2035439735(orig GRec_Control_Category_2035439735) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f43617465676f7279_0, orig.P_Semigroupoid0, orig.P_identity)
}

var GopursRecordKeys_436f6e74726f6c5f43617465676f7279_0 = gopurs_runtime.InternRecordKeys2("Semigroupoid0", "identity")
