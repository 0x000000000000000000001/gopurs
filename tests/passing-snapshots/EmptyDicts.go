package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_141284472 = struct {
	P_WithArgEmpty0        gopurs_runtime.Value
	P_withArgHasEmptySuper uint32
}

type GRec_Main_4142378326 = struct {
	P_EmptyClass0   gopurs_runtime.Value
	P_hasEmptySuper uint32
}

type GRec_Main_962474261 = struct {
	P_WithArgEmpty0        gopurs_runtime.Value
	P_withArgHasEmptySuper gopurs_runtime.Value
}

func Get_Main_conj() gopurs_runtime.Value {
	return Get_Data_HeytingAlgebra_boolConj()
}

func Get_Main_WithArgHasEmptySuper_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 785089286, UnsafePtr: unsafe.Pointer(Call_Main_WithArgHasEmptySuper_dollar_Dict(UnboxRec_Main_962474261(x_0_box)))}
	})
}

func Get_Main_WithArgHasEmptySuper_dollar_Dict__2442956343() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 785089286, UnsafePtr: unsafe.Pointer(Rebox_Main_761192255_1292520722(Call_Main_WithArgHasEmptySuper_dollar_Dict__2442956343(UnboxRec_Main_141284472(x_0_box))))}
	})
}

var cache_Main_Check gopurs_runtime.Value
var once_Main_Check sync.Once

func Get_Main_Check() gopurs_runtime.Value {
	once_Main_Check.Do(func() {
		cache_Main_Check = gopurs_runtime.Value{Type: 9, IntVal: int64(60647608), UnsafePtr: nil}
	})
	return cache_Main_Check
}

func Get_Main_HasEmptySuper_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2786347248, UnsafePtr: unsafe.Pointer(Call_Main_HasEmptySuper_dollar_Dict(UnboxRec_Main_4142378326(x_0_box)))}
	})
}

func Get_Main_HasNonEmptySuper_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3506164383, UnsafePtr: unsafe.Pointer(Call_Main_HasNonEmptySuper_dollar_Dict(func() struct {
			P_HasEmptySuper0 gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_HasEmptySuper0 gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "HasEmptySuper0" {
					clone.P_HasEmptySuper0 = recordProjection_data.V0
					return clone
				}
			}
			clone.P_HasEmptySuper0 = gopurs_runtime.RecordGet(orig, "HasEmptySuper0")
			return clone
		}()))}
	})
}

var cache_Main_withArgHasEmptySuperCheck gopurs_runtime.Value
var once_Main_withArgHasEmptySuperCheck sync.Once

func Get_Main_withArgHasEmptySuperCheck() gopurs_runtime.Value {
	once_Main_withArgHasEmptySuperCheck.Do(func() {
		cache_Main_withArgHasEmptySuperCheck = gopurs_runtime.Value{Type: 9, IntVal: 785089286, UnsafePtr: unsafe.Pointer(Rebox_Main_761192255_1292520722((&Constructor_Main_WithArgHasEmptySuper[uint32]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{}
		}), uint32(60647608)})))}
	})
	return cache_Main_withArgHasEmptySuperCheck
}

var cache_Main_whenAccessingSuperDict gopurs_runtime.Value
var once_Main_whenAccessingSuperDict sync.Once

func Get_Main_whenAccessingSuperDict() gopurs_runtime.Value {
	once_Main_whenAccessingSuperDict.Do(func() {
		cache_Main_whenAccessingSuperDict = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(60647608)), UnsafePtr: nil}.IntVal)), UnsafePtr: nil}
	})
	return cache_Main_whenAccessingSuperDict
}

func Get_Main_hasNonEmptySuperInst() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_hasNonEmptySuperInst)
}

func Call_Main_eqCheck___eq(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) bool {
	return true
}

var cache_Main_eqCheck gopurs_runtime.Value
var once_Main_eqCheck sync.Once

func Get_Main_eqCheck() gopurs_runtime.Value {
	once_Main_eqCheck.Do(func() {
		cache_Main_eqCheck = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqCheck___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqCheck
}

func Get_Main_eq() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, y_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_eq(uint32(x_0_box.IntVal), uint32(y_1_box.IntVal)))
	})
}

var cache_Main_hasEmptySuperInst gopurs_runtime.Value
var once_Main_hasEmptySuperInst sync.Once

func Get_Main_hasEmptySuperInst() gopurs_runtime.Value {
	once_Main_hasEmptySuperInst.Do(func() {
		cache_Main_hasEmptySuperInst = gopurs_runtime.Value{Type: 9, IntVal: 2786347248, UnsafePtr: unsafe.Pointer((&Constructor_Main_HasEmptySuper{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{}
		}), uint32(60647608)}))}
	})
	return cache_Main_hasEmptySuperInst
}

var cache_Main_whenHasEmptySuper gopurs_runtime.Value
var once_Main_whenHasEmptySuper sync.Once

func Get_Main_whenHasEmptySuper() gopurs_runtime.Value {
	once_Main_whenHasEmptySuper.Do(func() {
		cache_Main_whenHasEmptySuper = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(60647608)), UnsafePtr: nil}
	})
	return cache_Main_whenHasEmptySuper
}

var cache_Main_whenHasNonEmptySuper gopurs_runtime.Value
var once_Main_whenHasNonEmptySuper sync.Once

func Get_Main_whenHasNonEmptySuper() gopurs_runtime.Value {
	once_Main_whenHasNonEmptySuper.Do(func() {
		cache_Main_whenHasNonEmptySuper = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(60647608)), UnsafePtr: nil}
	})
	return cache_Main_whenHasNonEmptySuper
}

var cache_Main_whenEmpty gopurs_runtime.Value
var once_Main_whenEmpty sync.Once

func Get_Main_whenEmpty() gopurs_runtime.Value {
	once_Main_whenEmpty.Do(func() {
		cache_Main_whenEmpty = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(60647608)), UnsafePtr: nil}
	})
	return cache_Main_whenEmpty
}

var cache_Main_whenAliasEmptyClass gopurs_runtime.Value
var once_Main_whenAliasEmptyClass sync.Once

func Get_Main_whenAliasEmptyClass() gopurs_runtime.Value {
	once_Main_whenAliasEmptyClass.Do(func() {
		cache_Main_whenAliasEmptyClass = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(60647608)), UnsafePtr: nil}
	})
	return cache_Main_whenAliasEmptyClass
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

type Constructor_Main_Check struct {
	Rc uint32
}

type Constructor_Main_WithArgEmpty[T_t any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00570069007400680041007200670045006d007000740079
func init() {
	gopurs_runtime.RegisterValueDict(207373949, "Constructor_Main_WithArgEmpty")
}

type Constructor_Main_WithArgHasEmptySuper[T_t any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 T_t
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00570069007400680041007200670048006100730045006d00700074007900530075007000650072
func init() {
	gopurs_runtime.RegisterValueDict(785089286, "Constructor_Main_WithArgHasEmptySuper", "WithArgEmpty0", "withArgHasEmptySuper")
}

type Constructor_Main_EmptyClass struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0045006d0070007400790043006c006100730073
func init() {
	gopurs_runtime.RegisterValueDict(394228773, "Constructor_Main_EmptyClass")
}

type Constructor_Main_HasEmptySuper struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0048006100730045006d00700074007900530075007000650072
func init() {
	gopurs_runtime.StructGetters[2786347248] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Main_HasEmptySuper)(ptr)
		_ = c
		switch key {
		case "EmptyClass0":
			return c.V0
		case "hasEmptySuper":
			return gopurs_runtime.Value{Type: 9, IntVal: int64(c.V1)}
		default:
			panic("Key not found in dictionary Constructor_Main_HasEmptySuper: " + key)
		}
	}
}

type Constructor_Main_HasNonEmptySuper struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004800610073004e006f006e0045006d00700074007900530075007000650072
func init() {
	gopurs_runtime.RegisterValueDict(3506164383, "Constructor_Main_HasNonEmptySuper", "HasEmptySuper0")
}

type Constructor_Main_AliasEmptyClass struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0041006c0069006100730045006d0070007400790043006c006100730073
func init() {
	gopurs_runtime.RegisterValueDict(4080323731, "Constructor_Main_AliasEmptyClass", "EmptyClass0")
}

func Call_Main_WithArgHasEmptySuper_dollar_Dict(x_0 GRec_Main_962474261) *Constructor_Main_WithArgHasEmptySuper[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_WithArgHasEmptySuper[gopurs_runtime.Value]](BoxRec_Main_962474261(x_0))
}

func Call_Main_WithArgHasEmptySuper_dollar_Dict__2442956343(x_0 GRec_Main_141284472) *Constructor_Main_WithArgHasEmptySuper[uint32] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_WithArgHasEmptySuper[uint32]](BoxRec_Main_141284472(x_0))
}

func Call_Main_HasEmptySuper_dollar_Dict(x_0 GRec_Main_4142378326) *Constructor_Main_HasEmptySuper {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_HasEmptySuper](BoxRec_Main_4142378326(x_0))
}

func Call_Main_HasNonEmptySuper_dollar_Dict(x_0 struct {
	P_HasEmptySuper0 gopurs_runtime.Value
}) *Constructor_Main_HasNonEmptySuper {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_HasNonEmptySuper](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_HasEmptySuper0)
	}())
}

func Call_Main_hasNonEmptySuperInst(dictHasEmptySuper_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3506164383, UnsafePtr: unsafe.Pointer((&Constructor_Main_HasNonEmptySuper{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return dictHasEmptySuper_0
	}), func(_dollar___unused_1 struct{}) gopurs_runtime.Value {
		return dictHasEmptySuper_0
	})}))}
}

func Call_Main_eq(x_0 uint32, y_1 uint32) bool {
	return true
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("WithArgEmpty0", "withArgHasEmptySuper")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

var cache___gopurs_record_keys_Main_1 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("EmptyClass0", "hasEmptySuper")

func Get___gopurs_record_keys_Main_1() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_1
}

func Rebox_Main_761192255_1292520722(in *Constructor_Main_WithArgHasEmptySuper[uint32]) *Constructor_Main_WithArgHasEmptySuper[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_WithArgHasEmptySuper[gopurs_runtime.Value]{}
	out.V0 = in.V0
	out.V1 = gopurs_runtime.Value{Type: 9, IntVal: int64(in.V1), UnsafePtr: nil}
	return out
}

func UnboxRec_Main_141284472(orig gopurs_runtime.Value) GRec_Main_141284472 {
	_ = orig
	clone := struct {
		P_WithArgEmpty0        gopurs_runtime.Value
		P_withArgHasEmptySuper uint32
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_0() || (recordProjection_keys != nil && recordProjection_keys.K0 == "WithArgEmpty0" && recordProjection_keys.K1 == "withArgHasEmptySuper") {
			clone.P_WithArgEmpty0 = recordProjection_value0
			clone.P_withArgHasEmptySuper = uint32(recordProjection_value1.IntVal)
			return clone
		}
	}
	clone.P_WithArgEmpty0 = gopurs_runtime.RecordGet(orig, "WithArgEmpty0")
	clone.P_withArgHasEmptySuper = uint32(gopurs_runtime.RecordGet(orig, "withArgHasEmptySuper").IntVal)
	return clone
}

func UnboxRec_Main_4142378326(orig gopurs_runtime.Value) GRec_Main_4142378326 {
	_ = orig
	clone := struct {
		P_EmptyClass0   gopurs_runtime.Value
		P_hasEmptySuper uint32
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_1() || (recordProjection_keys != nil && recordProjection_keys.K0 == "EmptyClass0" && recordProjection_keys.K1 == "hasEmptySuper") {
			clone.P_EmptyClass0 = recordProjection_value0
			clone.P_hasEmptySuper = uint32(recordProjection_value1.IntVal)
			return clone
		}
	}
	clone.P_EmptyClass0 = gopurs_runtime.RecordGet(orig, "EmptyClass0")
	clone.P_hasEmptySuper = uint32(gopurs_runtime.RecordGet(orig, "hasEmptySuper").IntVal)
	return clone
}

func UnboxRec_Main_962474261(orig gopurs_runtime.Value) GRec_Main_962474261 {
	_ = orig
	clone := struct {
		P_WithArgEmpty0        gopurs_runtime.Value
		P_withArgHasEmptySuper gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_0() || (recordProjection_keys != nil && recordProjection_keys.K0 == "WithArgEmpty0" && recordProjection_keys.K1 == "withArgHasEmptySuper") {
			clone.P_WithArgEmpty0 = recordProjection_value0
			clone.P_withArgHasEmptySuper = recordProjection_value1
			return clone
		}
	}
	clone.P_WithArgEmpty0 = gopurs_runtime.RecordGet(orig, "WithArgEmpty0")
	clone.P_withArgHasEmptySuper = gopurs_runtime.RecordGet(orig, "withArgHasEmptySuper")
	return clone
}

func BoxRec_Main_141284472(orig GRec_Main_141284472) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, orig.P_WithArgEmpty0, gopurs_runtime.Value{Type: 9, IntVal: int64(orig.P_withArgHasEmptySuper), UnsafePtr: nil})
}

func BoxRec_Main_4142378326(orig GRec_Main_4142378326) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, orig.P_EmptyClass0, gopurs_runtime.Value{Type: 9, IntVal: int64(orig.P_hasEmptySuper), UnsafePtr: nil})
}

func BoxRec_Main_962474261(orig GRec_Main_962474261) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, orig.P_WithArgEmpty0, orig.P_withArgHasEmptySuper)
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("HasEmptySuper0")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys2("WithArgEmpty0", "withArgHasEmptySuper")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys2("EmptyClass0", "hasEmptySuper")
