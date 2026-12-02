package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Data_Semiring_Semiring_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 134961754, UnsafePtr: unsafe.Pointer(Call_Data_Semiring_Semiring_dollar_Dict(UnboxRec_Data_Semiring_1053001325(x_0_box)))}
	})
}

func Get_Data_Semiring_Semiring_dollar_Dict__3438907593() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 134961754, UnsafePtr: unsafe.Pointer(Rebox_Data_Semiring_348932501_2826095630(Call_Data_Semiring_Semiring_dollar_Dict__3438907593(UnboxRec_Data_Semiring_3266365805(x_0_box))))}
	})
}

func Get_Data_Semiring_zero() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Data_Semiring_zero)
}

var cache_Data_Semiring_semiringInt gopurs_runtime.Value
var once_Data_Semiring_semiringInt sync.Once

func Get_Data_Semiring_semiringInt() gopurs_runtime.Value {
	once_Data_Semiring_semiringInt.Do(func() {
		cache_Data_Semiring_semiringInt = gopurs_runtime.Value{Type: 9, IntVal: 134961754, UnsafePtr: unsafe.Pointer(Rebox_Data_Semiring_348932501_2826095630((&Constructor_Data_Semiring_Semiring[int64]{1, Get_Data_Semiring_intAdd(), Get_Data_Semiring_intMul(), int64(1), int64(0)})))}
	})
	return cache_Data_Semiring_semiringInt
}

func Get_Data_Semiring_add() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Semiring_add(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](dict_0_box))
	})
}

type Constructor_Data_Semiring_SemiringRecord[T_rowlist any, T_row any, T_subrow any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
	V3 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00530065006d006900720069006e0067:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00530065006d006900720069006e0067005f00530065006d006900720069006e0067005200650063006f00720064
func init() {
	gopurs_runtime.RegisterValueDict(3914418263, "Constructor_Data_Semiring_SemiringRecord", "addRecord", "mulRecord", "oneRecord", "zeroRecord")
}

type Constructor_Data_Semiring_Semiring[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 T_a
	V3 T_a
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00530065006d006900720069006e0067:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00530065006d006900720069006e0067005f00530065006d006900720069006e0067
func init() {
	gopurs_runtime.RegisterValueDict(134961754, "Constructor_Data_Semiring_Semiring", "add", "mul", "one", "zero")
}

func Call_Data_Semiring_Semiring_dollar_Dict(x_0 struct {
	P_add  gopurs_runtime.Value
	P_mul  gopurs_runtime.Value
	P_one  gopurs_runtime.Value
	P_zero gopurs_runtime.Value
}) *Constructor_Data_Semiring_Semiring[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](BoxRec_Data_Semiring_1053001325(x_0))
}

func Call_Data_Semiring_Semiring_dollar_Dict__3438907593(x_0 struct {
	P_add  gopurs_runtime.Value
	P_mul  gopurs_runtime.Value
	P_one  int64
	P_zero int64
}) *Constructor_Data_Semiring_Semiring[int64] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[int64]](BoxRec_Data_Semiring_3266365805(x_0))
}

func Call_Data_Semiring_zero(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "zero")
}

func Call_Data_Semiring_add(dict_0 *Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Rebox_Data_Semiring_348932501_2826095630(in *Constructor_Data_Semiring_Semiring[int64]) *Constructor_Data_Semiring_Semiring[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]{}
	out.V0 = in.V0
	out.V1 = in.V1
	out.V2 = gopurs_runtime.Int(in.V2)
	out.V3 = gopurs_runtime.Int(in.V3)
	return out
}

func UnboxRec_Data_Semiring_1053001325(orig gopurs_runtime.Value) struct {
	P_add  gopurs_runtime.Value
	P_mul  gopurs_runtime.Value
	P_one  gopurs_runtime.Value
	P_zero gopurs_runtime.Value
} {
	_ = orig
	clone := struct {
		P_add  gopurs_runtime.Value
		P_mul  gopurs_runtime.Value
		P_one  gopurs_runtime.Value
		P_zero gopurs_runtime.Value
	}{}
	if orig.Type == gopurs_runtime.TypeRecord4 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData4)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys4 != nil && recordProjection_data.RecordKeys4.K0 == "add" && recordProjection_data.RecordKeys4.K1 == "mul" && recordProjection_data.RecordKeys4.K2 == "one" && recordProjection_data.RecordKeys4.K3 == "zero" {
			clone.P_add = recordProjection_data.V0
			clone.P_mul = recordProjection_data.V1
			clone.P_one = recordProjection_data.V2
			clone.P_zero = recordProjection_data.V3
			return clone
		}
	}
	clone.P_add = gopurs_runtime.RecordGet(orig, "add")
	clone.P_mul = gopurs_runtime.RecordGet(orig, "mul")
	clone.P_one = gopurs_runtime.RecordGet(orig, "one")
	clone.P_zero = gopurs_runtime.RecordGet(orig, "zero")
	return clone
}

func UnboxRec_Data_Semiring_3266365805(orig gopurs_runtime.Value) struct {
	P_add  gopurs_runtime.Value
	P_mul  gopurs_runtime.Value
	P_one  int64
	P_zero int64
} {
	_ = orig
	clone := struct {
		P_add  gopurs_runtime.Value
		P_mul  gopurs_runtime.Value
		P_one  int64
		P_zero int64
	}{}
	if orig.Type == gopurs_runtime.TypeRecord4 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData4)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys4 != nil && recordProjection_data.RecordKeys4.K0 == "add" && recordProjection_data.RecordKeys4.K1 == "mul" && recordProjection_data.RecordKeys4.K2 == "one" && recordProjection_data.RecordKeys4.K3 == "zero" {
			clone.P_add = recordProjection_data.V0
			clone.P_mul = recordProjection_data.V1
			clone.P_one = recordProjection_data.V2.IntVal
			clone.P_zero = recordProjection_data.V3.IntVal
			return clone
		}
	}
	clone.P_add = gopurs_runtime.RecordGet(orig, "add")
	clone.P_mul = gopurs_runtime.RecordGet(orig, "mul")
	clone.P_one = gopurs_runtime.RecordGet(orig, "one").IntVal
	clone.P_zero = gopurs_runtime.RecordGet(orig, "zero").IntVal
	return clone
}

func BoxRec_Data_Semiring_1053001325(orig struct {
	P_add  gopurs_runtime.Value
	P_mul  gopurs_runtime.Value
	P_one  gopurs_runtime.Value
	P_zero gopurs_runtime.Value
}) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f53656d6972696e67_0, orig.P_add, orig.P_mul, orig.P_one, orig.P_zero)
}

func BoxRec_Data_Semiring_3266365805(orig struct {
	P_add  gopurs_runtime.Value
	P_mul  gopurs_runtime.Value
	P_one  int64
	P_zero int64
}) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f53656d6972696e67_0, orig.P_add, orig.P_mul, gopurs_runtime.Int(orig.P_one), gopurs_runtime.Int(orig.P_zero))
}

func Get_Data_Semiring_intAdd() gopurs_runtime.Value {
	return _Gopurs_Data_Semiring_IntAdd
}

func Get_Data_Semiring_intMul() gopurs_runtime.Value {
	return _Gopurs_Data_Semiring_IntMul
}

func Get_Data_Semiring_numAdd() gopurs_runtime.Value {
	return _Gopurs_Data_Semiring_NumAdd
}

func Get_Data_Semiring_numMul() gopurs_runtime.Value {
	return _Gopurs_Data_Semiring_NumMul
}

var GopursRecordKeys_446174615f53656d6972696e67_0 = gopurs_runtime.InternRecordKeys4("add", "mul", "one", "zero")
