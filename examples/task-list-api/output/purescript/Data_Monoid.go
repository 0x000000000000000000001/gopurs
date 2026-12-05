package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Data_Monoid_1240972027 = struct {
	P_Semigroup0 gopurs_runtime.Value
	P_mempty     gopurs_runtime.Value
}

type GRec_Data_Monoid_2149679108 = struct {
	P_Semigroup0 gopurs_runtime.Value
	P_mempty     string
}

func Get_Data_Monoid_Monoid_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(Call_Data_Monoid_Monoid_dollar_Dict(UnboxRec_Data_Monoid_1240972027(x_0_box)))}
	})
}

func Get_Data_Monoid_Monoid_dollar_Dict__3607938411() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(Rebox_Data_Monoid_1950344881_1201789390(Call_Data_Monoid_Monoid_dollar_Dict__3607938411(UnboxRec_Data_Monoid_2149679108(x_0_box))))}
	})
}

var cache_Data_Monoid_monoidString gopurs_runtime.Value
var once_Data_Monoid_monoidString sync.Once

func Get_Data_Monoid_monoidString() gopurs_runtime.Value {
	once_Data_Monoid_monoidString.Do(func() {
		cache_Data_Monoid_monoidString = gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(Rebox_Data_Monoid_1950344881_1201789390((&Constructor_Data_Monoid_Monoid[string]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](Get_Data_Semigroup_semigroupString()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](Get_Data_Semigroup_semigroupString()))}
		}), ""})))}
	})
	return cache_Data_Monoid_monoidString
}

func Get_Data_Monoid_mempty() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Data_Monoid_mempty)
}

type Constructor_Data_Monoid_MonoidRecord[T_rowlist any, T_row any, T_subrow any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f004d006f006e006f00690064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f004d006f006e006f00690064005f004d006f006e006f00690064005200650063006f00720064
func init() {
	gopurs_runtime.RegisterValueDict(2415148183, "Constructor_Data_Monoid_MonoidRecord", "SemigroupRecord0", "memptyRecord")
}

type Constructor_Data_Monoid_Monoid[T_m any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 T_m
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f004d006f006e006f00690064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f004d006f006e006f00690064005f004d006f006e006f00690064
func init() {
	gopurs_runtime.RegisterValueDict(1722653594, "Constructor_Data_Monoid_Monoid", "Semigroup0", "mempty")
}

func Call_Data_Monoid_Monoid_dollar_Dict(x_0 GRec_Data_Monoid_1240972027) *Constructor_Data_Monoid_Monoid[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](BoxRec_Data_Monoid_1240972027(x_0))
}

func Call_Data_Monoid_Monoid_dollar_Dict__3607938411(x_0 GRec_Data_Monoid_2149679108) *Constructor_Data_Monoid_Monoid[string] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[string]](BoxRec_Data_Monoid_2149679108(x_0))
}

func Call_Data_Monoid_mempty(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "mempty")
}

func Rebox_Data_Monoid_1950344881_1201789390(in *Constructor_Data_Monoid_Monoid[string]) *Constructor_Data_Monoid_Monoid[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]{}
	out.V0 = in.V0
	out.V1 = gopurs_runtime.Str(in.V1)
	return out
}

func Rebox_Data_Monoid_4179793454_443971153(in *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]) *Constructor_Data_Semigroup_Semigroup[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Semigroup_Semigroup[string])(unsafe.Pointer(in))
}

func UnboxRec_Data_Monoid_1240972027(orig gopurs_runtime.Value) GRec_Data_Monoid_1240972027 {
	_ = orig
	clone := struct {
		P_Semigroup0 gopurs_runtime.Value
		P_mempty     gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "Semigroup0" && recordProjection_keys.K1 == "mempty" {
			clone.P_Semigroup0 = recordProjection_value0
			clone.P_mempty = recordProjection_value1
			return clone
		}
	}
	clone.P_Semigroup0 = gopurs_runtime.RecordGet(orig, "Semigroup0")
	clone.P_mempty = gopurs_runtime.RecordGet(orig, "mempty")
	return clone
}

func UnboxRec_Data_Monoid_2149679108(orig gopurs_runtime.Value) GRec_Data_Monoid_2149679108 {
	_ = orig
	clone := struct {
		P_Semigroup0 gopurs_runtime.Value
		P_mempty     string
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "Semigroup0" && recordProjection_keys.K1 == "mempty" {
			clone.P_Semigroup0 = recordProjection_value0
			clone.P_mempty = recordProjection_value1.StrVal()
			return clone
		}
	}
	clone.P_Semigroup0 = gopurs_runtime.RecordGet(orig, "Semigroup0")
	clone.P_mempty = gopurs_runtime.RecordGet(orig, "mempty").StrVal()
	return clone
}

func BoxRec_Data_Monoid_1240972027(orig GRec_Data_Monoid_1240972027) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4d6f6e6f6964_0, orig.P_Semigroup0, orig.P_mempty)
}

func BoxRec_Data_Monoid_2149679108(orig GRec_Data_Monoid_2149679108) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f4d6f6e6f6964_0, orig.P_Semigroup0, gopurs_runtime.Str(orig.P_mempty))
}

var GopursRecordKeys_446174615f4d6f6e6f6964_0 = gopurs_runtime.InternRecordKeys2("Semigroup0", "mempty")
