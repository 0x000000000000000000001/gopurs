package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1761247651 = struct {
	P_retained string
}

type GRec_Main_2694069982 = struct {
	P_active bool
	P_before float64
	P_id     int64
	P_name   string
	P_nested GRec_Main_1761247651
}

type GRec_Main_2767016185 = struct {
	P_active bool
	P_extra  int64
	P_id     int64
	P_name   string
}

type GRec_Main_2892032524 = struct {
	P_active bool
	P_id     int64
	P_name   string
	P_tail   bool
	P_values []int64
	P_z      string
}

var cache_Main_eqRec gopurs_runtime.Value
var once_Main_eqRec sync.Once

func Get_Main_eqRec() gopurs_runtime.Value {
	once_Main_eqRec.Do(func() {
		cache_Main_eqRec = gopurs_runtime.Apply(Get_Data_Eq_eqRec(), gopurs_runtime.Value{})
	})
	return cache_Main_eqRec
}

var cache_Main_eqRowCons gopurs_runtime.Value
var once_Main_eqRowCons sync.Once

func Get_Main_eqRowCons() gopurs_runtime.Value {
	once_Main_eqRowCons.Do(func() {
		cache_Main_eqRowCons = gopurs_runtime.Apply2(Get_Data_Eq_eqRowCons(), Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{})
	})
	return cache_Main_eqRowCons
}

var cache_Main_nameIsSymbol gopurs_runtime.Value
var once_Main_nameIsSymbol sync.Once

func Get_Main_nameIsSymbol() gopurs_runtime.Value {
	once_Main_nameIsSymbol.Do(func() {
		cache_Main_nameIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("name", 4)
		}))
	})
	return cache_Main_nameIsSymbol
}

var cache_Main_idIsSymbol gopurs_runtime.Value
var once_Main_idIsSymbol sync.Once

func Get_Main_idIsSymbol() gopurs_runtime.Value {
	once_Main_idIsSymbol.Do(func() {
		cache_Main_idIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("id", 2)
		}))
	})
	return cache_Main_idIsSymbol
}

var cache_Main_extraIsSymbol gopurs_runtime.Value
var once_Main_extraIsSymbol sync.Once

func Get_Main_extraIsSymbol() gopurs_runtime.Value {
	once_Main_extraIsSymbol.Do(func() {
		cache_Main_extraIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("extra", 5)
		}))
	})
	return cache_Main_extraIsSymbol
}

var cache_Main_activeIsSymbol gopurs_runtime.Value
var once_Main_activeIsSymbol sync.Once

func Get_Main_activeIsSymbol() gopurs_runtime.Value {
	once_Main_activeIsSymbol.Do(func() {
		cache_Main_activeIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("active", 6)
		}))
	})
	return cache_Main_activeIsSymbol
}

func Call_Main_eqRec1___eq(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) bool {
	return (((gopurs_runtime.RecordGet(ra_0, "active").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_1, "active").IntVal) != (0))) && (((gopurs_runtime.RecordGet(ra_0, "extra").IntVal) == (gopurs_runtime.RecordGet(rb_1, "extra").IntVal)) && (((gopurs_runtime.RecordGet(ra_0, "id").IntVal) == (gopurs_runtime.RecordGet(rb_1, "id").IntVal)) && ((gopurs_runtime.RecordGet(ra_0, "name").StrVal()) == (gopurs_runtime.RecordGet(rb_1, "name").StrVal()))))
}

var cache_Main_eqRec1 gopurs_runtime.Value
var once_Main_eqRec1 sync.Once

func Get_Main_eqRec1() gopurs_runtime.Value {
	once_Main_eqRec1.Do(func() {
		cache_Main_eqRec1 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqRec1___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqRec1
}

var cache_Main_showRecord gopurs_runtime.Value
var once_Main_showRecord sync.Once

func Get_Main_showRecord() gopurs_runtime.Value {
	once_Main_showRecord.Do(func() {
		cache_Main_showRecord = gopurs_runtime.Apply2(Get_Data_Show_showRecord(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main_showRecord
}

var cache_Main_showRecordFieldsCons gopurs_runtime.Value
var once_Main_showRecordFieldsCons sync.Once

func Get_Main_showRecordFieldsCons() gopurs_runtime.Value {
	once_Main_showRecordFieldsCons.Do(func() {
		cache_Main_showRecordFieldsCons = gopurs_runtime.Apply(Get_Data_Show_showRecordFieldsCons(), Get_Main_activeIsSymbol())
	})
	return cache_Main_showRecordFieldsCons
}

var cache_Main_showRecordFieldsCons1 gopurs_runtime.Value
var once_Main_showRecordFieldsCons1 sync.Once

func Get_Main_showRecordFieldsCons1() gopurs_runtime.Value {
	once_Main_showRecordFieldsCons1.Do(func() {
		cache_Main_showRecordFieldsCons1 = gopurs_runtime.Apply(Get_Data_Show_showRecordFieldsCons(), Get_Main_idIsSymbol())
	})
	return cache_Main_showRecordFieldsCons1
}

var cache_Main_showRecord1 gopurs_runtime.Value
var once_Main_showRecord1 sync.Once

func Get_Main_showRecord1() gopurs_runtime.Value {
	once_Main_showRecord1.Do(func() {
		cache_Main_showRecord1 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_activeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_extraIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_idIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_nameIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))
	})
	return cache_Main_showRecord1
}

var cache_Main_nestedIsSymbol gopurs_runtime.Value
var once_Main_nestedIsSymbol sync.Once

func Get_Main_nestedIsSymbol() gopurs_runtime.Value {
	once_Main_nestedIsSymbol.Do(func() {
		cache_Main_nestedIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("nested", 6)
		}))
	})
	return cache_Main_nestedIsSymbol
}

var cache_Main_retainedIsSymbol gopurs_runtime.Value
var once_Main_retainedIsSymbol sync.Once

func Get_Main_retainedIsSymbol() gopurs_runtime.Value {
	once_Main_retainedIsSymbol.Do(func() {
		cache_Main_retainedIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("retained", 8)
		}))
	})
	return cache_Main_retainedIsSymbol
}

var cache_Main_eqRowCons1 gopurs_runtime.Value
var once_Main_eqRowCons1 sync.Once

func Get_Main_eqRowCons1() gopurs_runtime.Value {
	once_Main_eqRowCons1.Do(func() {
		cache_Main_eqRowCons1 = func() gopurs_runtime.Value {
			orig := struct {
				P_eqRecord gopurs_runtime.Value
			}{gopurs_runtime.Func3(func(v_0 gopurs_runtime.Value, ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_1, "retained").StrVal()) == (gopurs_runtime.RecordGet(rb_2, "retained").StrVal()))
			})}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_eqRecord)
		}()
	})
	return cache_Main_eqRowCons1
}

var cache_Main_beforeIsSymbol gopurs_runtime.Value
var once_Main_beforeIsSymbol sync.Once

func Get_Main_beforeIsSymbol() gopurs_runtime.Value {
	once_Main_beforeIsSymbol.Do(func() {
		cache_Main_beforeIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("before", 6)
		}))
	})
	return cache_Main_beforeIsSymbol
}

func Call_Main_eqRec2___eq(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) bool {
	return (((gopurs_runtime.RecordGet(ra_0, "active").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_1, "active").IntVal) != (0))) && (((gopurs_runtime.RecordGet(ra_0, "before").FloatVal()) == (gopurs_runtime.RecordGet(rb_1, "before").FloatVal())) && (((gopurs_runtime.RecordGet(ra_0, "id").IntVal) == (gopurs_runtime.RecordGet(rb_1, "id").IntVal)) && (((gopurs_runtime.RecordGet(ra_0, "name").StrVal()) == (gopurs_runtime.RecordGet(rb_1, "name").StrVal())) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_0, "nested"), "retained").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_1, "nested"), "retained").StrVal())))))
}

var cache_Main_eqRec2 gopurs_runtime.Value
var once_Main_eqRec2 sync.Once

func Get_Main_eqRec2() gopurs_runtime.Value {
	once_Main_eqRec2.Do(func() {
		cache_Main_eqRec2 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqRec2___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqRec2
}

var cache_Main_showRecordFieldsCons2 gopurs_runtime.Value
var once_Main_showRecordFieldsCons2 sync.Once

func Get_Main_showRecordFieldsCons2() gopurs_runtime.Value {
	once_Main_showRecordFieldsCons2.Do(func() {
		cache_Main_showRecordFieldsCons2 = gopurs_runtime.Apply(Get_Data_Show_showRecordFieldsCons(), Get_Main_nameIsSymbol())
	})
	return cache_Main_showRecordFieldsCons2
}

var cache_Main_showRecordFieldsConsNil gopurs_runtime.Value
var once_Main_showRecordFieldsConsNil sync.Once

func Get_Main_showRecordFieldsConsNil() gopurs_runtime.Value {
	once_Main_showRecordFieldsConsNil.Do(func() {
		cache_Main_showRecordFieldsConsNil = Call_Data_Show_showRecordFieldsConsNil(Get_Main_retainedIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})
	})
	return cache_Main_showRecordFieldsConsNil
}

var cache_Main_showRecord2 gopurs_runtime.Value
var once_Main_showRecord2 sync.Once

func Get_Main_showRecord2() gopurs_runtime.Value {
	once_Main_showRecord2.Do(func() {
		cache_Main_showRecord2 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_activeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_beforeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_idIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nameIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_nestedIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_retainedIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))
	})
	return cache_Main_showRecord2
}

var cache_Main_zIsSymbol gopurs_runtime.Value
var once_Main_zIsSymbol sync.Once

func Get_Main_zIsSymbol() gopurs_runtime.Value {
	once_Main_zIsSymbol.Do(func() {
		cache_Main_zIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("z", 1)
		}))
	})
	return cache_Main_zIsSymbol
}

var cache_Main_valuesIsSymbol gopurs_runtime.Value
var once_Main_valuesIsSymbol sync.Once

func Get_Main_valuesIsSymbol() gopurs_runtime.Value {
	once_Main_valuesIsSymbol.Do(func() {
		cache_Main_valuesIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("values", 6)
		}))
	})
	return cache_Main_valuesIsSymbol
}

var cache_Main_tailIsSymbol gopurs_runtime.Value
var once_Main_tailIsSymbol sync.Once

func Get_Main_tailIsSymbol() gopurs_runtime.Value {
	once_Main_tailIsSymbol.Do(func() {
		cache_Main_tailIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("tail", 4)
		}))
	})
	return cache_Main_tailIsSymbol
}

var cache_Main_eqRec3 gopurs_runtime.Value
var once_Main_eqRec3 sync.Once

func Get_Main_eqRec3() gopurs_runtime.Value {
	once_Main_eqRec3.Do(func() {
		cache_Main_eqRec3 = func() gopurs_runtime.Value {
			__local_var_0_0 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2207458605_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_2892032524]{1, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((((gopurs_runtime.RecordGet(ra_1, "active").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_2, "active").IntVal) != (0))) && (((gopurs_runtime.RecordGet(ra_1, "id").IntVal) == (gopurs_runtime.RecordGet(rb_2, "id").IntVal)) && (((gopurs_runtime.RecordGet(ra_1, "name").StrVal()) == (gopurs_runtime.RecordGet(rb_2, "name").StrVal())) && ((((gopurs_runtime.RecordGet(ra_1, "tail").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_2, "tail").IntVal) != (0))) && (((gopurs_runtime.Apply2(__local_var_0_0.V0, gopurs_runtime.RecordGet(ra_1, "values"), gopurs_runtime.RecordGet(rb_2, "values")).IntVal) != (0)) && ((gopurs_runtime.RecordGet(ra_1, "z").StrVal()) == (gopurs_runtime.RecordGet(rb_2, "z").StrVal())))))))
			})})))}
		}()
	})
	return cache_Main_eqRec3
}

var cache_Main_showRecord3 gopurs_runtime.Value
var once_Main_showRecord3 sync.Once

func Get_Main_showRecord3() gopurs_runtime.Value {
	once_Main_showRecord3.Do(func() {
		cache_Main_showRecord3 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_activeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_idIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nameIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_tailIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_valuesIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_zIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))
	})
	return cache_Main_showRecord3
}

func Call_Main_eqRec4___eq(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) bool {
	return (gopurs_runtime.RecordGet(ra_0, "retained").StrVal()) == (gopurs_runtime.RecordGet(rb_1, "retained").StrVal())
}

var cache_Main_eqRec4 gopurs_runtime.Value
var once_Main_eqRec4 sync.Once

func Get_Main_eqRec4() gopurs_runtime.Value {
	once_Main_eqRec4.Do(func() {
		cache_Main_eqRec4 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqRec4___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqRec4
}

var cache_Main_showRecord4 gopurs_runtime.Value
var once_Main_showRecord4 sync.Once

func Get_Main_showRecord4() gopurs_runtime.Value {
	once_Main_showRecord4.Do(func() {
		cache_Main_showRecord4 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_retainedIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}))
	})
	return cache_Main_showRecord4
}

var cache_Main_eqArray gopurs_runtime.Value
var once_Main_eqArray sync.Once

func Get_Main_eqArray() gopurs_runtime.Value {
	once_Main_eqArray.Do(func() {
		cache_Main_eqArray = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main_eqArray
}

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1469227923_1386611502((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())})))}
	})
	return cache_Main_showArray
}

func Get_Main_makeC() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2892032524(Call_Main_makeC(n_0_box.IntVal))
	})
}

func Get_Main_makeB() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2694069982(Call_Main_makeB(n_0_box.IntVal))
	})
}

func Get_Main_makeA() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2767016185(Call_Main_makeA(n_0_box.IntVal))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		seedRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(5)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(seedRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		seed_2_1 := refRd_val_2
		aRef_3_3 := gopurs_runtime.NewEffectRef(BoxRec_Main_2767016185(Call_Main_makeA(seed_2_1.IntVal)))
		bRef_4_4 := gopurs_runtime.NewEffectRef(BoxRec_Main_2694069982(Call_Main_makeB(seed_2_1.IntVal)))
		cRef_5_5 := gopurs_runtime.NewEffectRef(BoxRec_Main_2892032524(Call_Main_makeC(seed_2_1.IntVal)))
		refRd_st_7 := gopurs_runtime.AsEffectRef(aRef_3_3)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		a_6_6 := refRd_val_7
		refRd_st_9 := gopurs_runtime.AsEffectRef(bRef_4_4)
		refRd_st_9.Mu.Lock()
		refRd_val_9 := refRd_st_9.Val
		refRd_st_9.Mu.Unlock()
		b_7_8 := refRd_val_9
		_ = b_7_8
		refRd_st_11 := gopurs_runtime.AsEffectRef(cRef_5_5)
		refRd_st_11.Mu.Lock()
		refRd_val_11 := refRd_st_11.Val
		refRd_st_11.Mu.Unlock()
		c_8_10 := refRd_val_11
		_ = c_8_10
		__local_var_9_12 := Call_Worker_score(UnboxRec_Main_1632667294(a_6_6))
		result_10_13 := (__local_var_9_12) == (int64(2851))
		_ = result_10_13
		message_11_14 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2851)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_9_12))
		__local_var_12_15 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_14))
		_ = __local_var_12_15
		var __t18 gopurs_runtime.Value
		if (result_10_13) != (true) {
			__t18 = gopurs_runtime.Apply(__local_var_12_15, gopurs_runtime.Value{})
		} else {
			__t18 = Get_Data_Unit_unit()
		}
		_dollar___unused_13_17 := __t18
		_ = _dollar___unused_13_17
		_dollar___unused_13_16 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_11_14), gopurs_runtime.Bool(result_10_13), gopurs_runtime.Value{})
		_ = _dollar___unused_13_16
		__local_var_14_19 := Call_Worker_score(UnboxRec_Main_1632667294(b_7_8))
		result_15_20 := (__local_var_14_19) == (int64(-195))
		_ = result_15_20
		message_16_21 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-195)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_14_19))
		__local_var_17_22 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_16_21))
		_ = __local_var_17_22
		var __t25 gopurs_runtime.Value
		if (result_15_20) != (true) {
			__t25 = gopurs_runtime.Apply(__local_var_17_22, gopurs_runtime.Value{})
		} else {
			__t25 = Get_Data_Unit_unit()
		}
		_dollar___unused_18_24 := __t25
		_ = _dollar___unused_18_24
		_dollar___unused_18_23 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_16_21), gopurs_runtime.Bool(result_15_20), gopurs_runtime.Value{})
		_ = _dollar___unused_18_23
		__local_var_19_26 := Call_Worker_score(UnboxRec_Main_1632667294(c_8_10))
		result_20_27 := (__local_var_19_26) == (int64(2851))
		_ = result_20_27
		message_21_28 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2851)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_19_26))
		__local_var_22_29 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_28))
		_ = __local_var_22_29
		var __t32 gopurs_runtime.Value
		if (result_20_27) != (true) {
			__t32 = gopurs_runtime.Apply(__local_var_22_29, gopurs_runtime.Value{})
		} else {
			__t32 = Get_Data_Unit_unit()
		}
		_dollar___unused_23_31 := __t32
		_ = _dollar___unused_23_31
		_dollar___unused_23_30 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_21_28), gopurs_runtime.Bool(result_20_27), gopurs_runtime.Value{})
		_ = _dollar___unused_23_30
		a2_24_33 := gopurs_runtime.RecordUpdate1(a_6_6, "id", gopurs_runtime.Int(int64(9)))
		b2_25_34 := gopurs_runtime.RecordUpdate1(b_7_8, "name", gopurs_runtime.StrWithCodeUnits("alpha", 5))
		_ = b2_25_34
		c2_26_35 := gopurs_runtime.RecordUpdate1(c_8_10, "active", gopurs_runtime.Bool(false))
		_ = c2_26_35
		__local_var_27_36 := Call_Worker_score(UnboxRec_Main_1632667294(a2_24_33))
		result_28_37 := (__local_var_27_36) == (int64(4435))
		_ = result_28_37
		message_29_38 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(4435)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_27_36))
		__local_var_30_39 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_38))
		_ = __local_var_30_39
		var __t42 gopurs_runtime.Value
		if (result_28_37) != (true) {
			__t42 = gopurs_runtime.Apply(__local_var_30_39, gopurs_runtime.Value{})
		} else {
			__t42 = Get_Data_Unit_unit()
		}
		_dollar___unused_31_41 := __t42
		_ = _dollar___unused_31_41
		_dollar___unused_31_40 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_29_38), gopurs_runtime.Bool(result_28_37), gopurs_runtime.Value{})
		_ = _dollar___unused_31_40
		__local_var_32_43 := Call_Worker_score(UnboxRec_Main_1632667294(b2_25_34))
		result_33_44 := (__local_var_32_43) == (int64(1057))
		_ = result_33_44
		message_34_45 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1057)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_32_43))
		__local_var_35_46 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_34_45))
		_ = __local_var_35_46
		var __t49 gopurs_runtime.Value
		if (result_33_44) != (true) {
			__t49 = gopurs_runtime.Apply(__local_var_35_46, gopurs_runtime.Value{})
		} else {
			__t49 = Get_Data_Unit_unit()
		}
		_dollar___unused_36_48 := __t49
		_ = _dollar___unused_36_48
		_dollar___unused_36_47 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_34_45), gopurs_runtime.Bool(result_33_44), gopurs_runtime.Value{})
		_ = _dollar___unused_36_47
		__local_var_37_50 := Call_Worker_score(UnboxRec_Main_1632667294(c2_26_35))
		result_38_51 := (__local_var_37_50) == (int64(1057))
		_ = result_38_51
		message_39_52 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1057)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_37_50))
		__local_var_40_53 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_39_52))
		_ = __local_var_40_53
		var __t56 gopurs_runtime.Value
		if (result_38_51) != (true) {
			__t56 = gopurs_runtime.Apply(__local_var_40_53, gopurs_runtime.Value{})
		} else {
			__t56 = Get_Data_Unit_unit()
		}
		_dollar___unused_41_55 := __t56
		_ = _dollar___unused_41_55
		_dollar___unused_41_54 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_39_52), gopurs_runtime.Bool(result_38_51), gopurs_runtime.Value{})
		_ = _dollar___unused_41_54
		refRd_st_58 := gopurs_runtime.AsEffectRef(aRef_3_3)
		refRd_st_58.Mu.Lock()
		refRd_val_58 := refRd_st_58.Val
		refRd_st_58.Mu.Unlock()
		savedA_42_57 := refRd_val_58
		refRd_st_60 := gopurs_runtime.AsEffectRef(bRef_4_4)
		refRd_st_60.Mu.Lock()
		refRd_val_60 := refRd_st_60.Val
		refRd_st_60.Mu.Unlock()
		savedB_43_59 := refRd_val_60
		_ = savedB_43_59
		refRd_st_62 := gopurs_runtime.AsEffectRef(cRef_5_5)
		refRd_st_62.Mu.Lock()
		refRd_val_62 := refRd_st_62.Val
		refRd_st_62.Mu.Unlock()
		savedC_44_61 := refRd_val_62
		_ = savedC_44_61
		result_45_63 := (((gopurs_runtime.RecordGet(savedA_42_57, "active").IntVal) != (0)) == ((gopurs_runtime.RecordGet(a_6_6, "active").IntVal) != (0))) && (((gopurs_runtime.RecordGet(savedA_42_57, "extra").IntVal) == (gopurs_runtime.RecordGet(a_6_6, "extra").IntVal)) && (((gopurs_runtime.RecordGet(savedA_42_57, "id").IntVal) == (gopurs_runtime.RecordGet(a_6_6, "id").IntVal)) && ((gopurs_runtime.RecordGet(savedA_42_57, "name").StrVal()) == (gopurs_runtime.RecordGet(a_6_6, "name").StrVal()))))
		_ = result_45_63
		__callback_fn_65 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_activeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_extraIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_idIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_nameIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_66 := a_6_6
		__callback_fn_67 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_activeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_extraIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_idIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_nameIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_68 := savedA_42_57
		message_46_64 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply(__callback_fn_65, __callback_arg_66).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_67, __callback_arg_68).StrVal())
		__local_var_47_69 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_46_64))
		_ = __local_var_47_69
		var __t72 gopurs_runtime.Value
		if (result_45_63) != (true) {
			__t72 = gopurs_runtime.Apply(__local_var_47_69, gopurs_runtime.Value{})
		} else {
			__t72 = Get_Data_Unit_unit()
		}
		_dollar___unused_48_71 := __t72
		_ = _dollar___unused_48_71
		_dollar___unused_48_70 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_46_64), gopurs_runtime.Bool(result_45_63), gopurs_runtime.Value{})
		_ = _dollar___unused_48_70
		result_49_73 := (((gopurs_runtime.RecordGet(savedB_43_59, "active").IntVal) != (0)) == ((gopurs_runtime.RecordGet(b_7_8, "active").IntVal) != (0))) && (((gopurs_runtime.RecordGet(savedB_43_59, "before").FloatVal()) == (gopurs_runtime.RecordGet(b_7_8, "before").FloatVal())) && (((gopurs_runtime.RecordGet(savedB_43_59, "id").IntVal) == (gopurs_runtime.RecordGet(b_7_8, "id").IntVal)) && (((gopurs_runtime.RecordGet(savedB_43_59, "name").StrVal()) == (gopurs_runtime.RecordGet(b_7_8, "name").StrVal())) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(savedB_43_59, "nested"), "retained").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(b_7_8, "nested"), "retained").StrVal())))))
		_ = result_49_73
		__callback_fn_75 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_activeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_beforeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_idIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nameIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_nestedIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_retainedIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_76 := b_7_8
		__callback_fn_77 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_activeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_beforeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_idIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nameIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_nestedIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_retainedIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_78 := savedB_43_59
		message_50_74 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply(__callback_fn_75, __callback_arg_76).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_77, __callback_arg_78).StrVal())
		__local_var_51_79 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_50_74))
		_ = __local_var_51_79
		var __t82 gopurs_runtime.Value
		if (result_49_73) != (true) {
			__t82 = gopurs_runtime.Apply(__local_var_51_79, gopurs_runtime.Value{})
		} else {
			__t82 = Get_Data_Unit_unit()
		}
		_dollar___unused_52_81 := __t82
		_ = _dollar___unused_52_81
		_dollar___unused_52_80 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_50_74), gopurs_runtime.Bool(result_49_73), gopurs_runtime.Value{})
		_ = _dollar___unused_52_80
		var __t_and_89 bool = false
		if ((gopurs_runtime.RecordGet(savedC_44_61, "active").IntVal) != (0)) == ((gopurs_runtime.RecordGet(c_8_10, "active").IntVal) != (0)) {
			var __t_and_88 bool = false
			if (gopurs_runtime.RecordGet(savedC_44_61, "id").IntVal) == (gopurs_runtime.RecordGet(c_8_10, "id").IntVal) {
				var __t_and_87 bool = false
				if (gopurs_runtime.RecordGet(savedC_44_61, "name").StrVal()) == (gopurs_runtime.RecordGet(c_8_10, "name").StrVal()) {
					var __t_and_86 bool = false
					if ((gopurs_runtime.RecordGet(savedC_44_61, "tail").IntVal) != (0)) == ((gopurs_runtime.RecordGet(c_8_10, "tail").IntVal) != (0)) {
						arrayEq_arg_84 := gopurs_runtime.RecordGet(savedC_44_61, "values")
						_ = arrayEq_arg_84
						arrayEq_arg_85 := gopurs_runtime.RecordGet(c_8_10, "values")
						_ = arrayEq_arg_85
						__t_and_86 = (func() bool {
							arrayEq_leftValue := arrayEq_arg_84
							arrayEq_rightValue := arrayEq_arg_85
							if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
								return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
							} else {
								return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							}
							return true
						}()) && ((gopurs_runtime.RecordGet(savedC_44_61, "z").StrVal()) == (gopurs_runtime.RecordGet(c_8_10, "z").StrVal()))
					}
					__t_and_87 = __t_and_86
				}
				__t_and_88 = __t_and_87
			}
			__t_and_89 = __t_and_88
		}
		result_53_83 := __t_and_89
		_ = result_53_83
		__callback_fn_91 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_activeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_idIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nameIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_tailIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_valuesIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_zIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_92 := c_8_10
		__callback_fn_93 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_activeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_idIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nameIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_tailIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_valuesIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_zIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_94 := savedC_44_61
		message_54_90 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply(__callback_fn_91, __callback_arg_92).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_93, __callback_arg_94).StrVal())
		__local_var_55_95 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_54_90))
		_ = __local_var_55_95
		var __t98 gopurs_runtime.Value
		if (result_53_83) != (true) {
			__t98 = gopurs_runtime.Apply(__local_var_55_95, gopurs_runtime.Value{})
		} else {
			__t98 = Get_Data_Unit_unit()
		}
		_dollar___unused_56_97 := __t98
		_ = _dollar___unused_56_97
		_dollar___unused_56_96 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_54_90), gopurs_runtime.Bool(result_53_83), gopurs_runtime.Value{})
		_ = _dollar___unused_56_96
		result_57_99 := (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "extra")
		}(a2_24_33).IntVal) == (int64(42))
		_ = result_57_99
		message_58_100 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(42)), "\x0aActual:   ", Data_Show_ShowIntImpl(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "extra")
		}(a2_24_33).IntVal))
		__local_var_59_101 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_58_100))
		_ = __local_var_59_101
		var __t104 gopurs_runtime.Value
		if (result_57_99) != (true) {
			__t104 = gopurs_runtime.Apply(__local_var_59_101, gopurs_runtime.Value{})
		} else {
			__t104 = Get_Data_Unit_unit()
		}
		_dollar___unused_60_103 := __t104
		_ = _dollar___unused_60_103
		_dollar___unused_60_102 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_58_100), gopurs_runtime.Bool(result_57_99), gopurs_runtime.Value{})
		_ = _dollar___unused_60_102
		__local_var_61_105 := GRec_Main_1761247651{"keep"}
		result_62_106 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord5 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData5)(_rec.UnsafePtr)
				if (_d.RecordKeys5) == (Get___gopurs_record_keys_Main_1()) {
					return _d.V4
				}
			}
			return gopurs_runtime.RecordGet(_rec, "nested")
		}(b2_25_34), "retained").StrVal()) == (__local_var_61_105.P_retained)
		_ = result_62_106
		__callback_fn_108 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_retainedIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show")
		__callback_arg_109 := __local_var_61_105
		__callback_fn_110 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_retainedIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show")
		__callback_arg_111 := func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord5 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData5)(_rec.UnsafePtr)
				if (_d.RecordKeys5) == (Get___gopurs_record_keys_Main_1()) {
					return _d.V4
				}
			}
			return gopurs_runtime.RecordGet(_rec, "nested")
		}(b2_25_34)
		message_63_107 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1761247651) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_109)
			}
			return gopurs_runtime.Apply(__callback_fn_108, func() gopurs_runtime.Value {
				orig := __callback_arg_109
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, gopurs_runtime.Str(orig.P_retained))
			}())
		}(gopurs_runtime.FunctionData[func(GRec_Main_1761247651) gopurs_runtime.Value](__callback_fn_108)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_110, __callback_arg_111).StrVal())
		__local_var_64_112 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_63_107))
		_ = __local_var_64_112
		var __t115 gopurs_runtime.Value
		if (result_62_106) != (true) {
			__t115 = gopurs_runtime.Apply(__local_var_64_112, gopurs_runtime.Value{})
		} else {
			__t115 = Get_Data_Unit_unit()
		}
		_dollar___unused_65_114 := __t115
		_ = _dollar___unused_65_114
		_dollar___unused_65_113 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_63_107), gopurs_runtime.Bool(result_62_106), gopurs_runtime.Value{})
		_ = _dollar___unused_65_113
		__local_var_66_116 := []int64{int64(1), int64(2), int64(3)}
		arrayEq_arg_118 := func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecordData && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData)(_rec.UnsafePtr)
				if ((_d.Shape) == (Get___gopurs_record_shape_Main_2())) && (4 < len(_d.Vals)) {
					return (_d.Vals)[4]
				}
			}
			return gopurs_runtime.RecordGet(_rec, "values")
		}(c2_26_35)
		_ = arrayEq_arg_118
		arrayEq_arg_119 := __local_var_66_116
		_ = arrayEq_arg_119
		result_67_117 := func() bool {
			arrayEq_leftValue := arrayEq_arg_118
			arrayEq_rightValue := arrayEq_arg_119
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_67_117
		message_68_120 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_66_116)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecordData && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData)(_rec.UnsafePtr)
				if ((_d.Shape) == (Get___gopurs_record_shape_Main_2())) && (4 < len(_d.Vals)) {
					return (_d.Vals)[4]
				}
			}
			return gopurs_runtime.RecordGet(_rec, "values")
		}(c2_26_35)).StrVal())
		__local_var_69_121 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_68_120))
		_ = __local_var_69_121
		var __t124 gopurs_runtime.Value
		if (result_67_117) != (true) {
			__t124 = gopurs_runtime.Apply(__local_var_69_121, gopurs_runtime.Value{})
		} else {
			__t124 = Get_Data_Unit_unit()
		}
		_dollar___unused_70_123 := __t124
		_ = _dollar___unused_70_123
		_dollar___unused_70_122 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_68_120), gopurs_runtime.Bool(result_67_117), gopurs_runtime.Value{})
		_ = _dollar___unused_70_122
		result_71_125 := ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecordData && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData)(_rec.UnsafePtr)
				if ((_d.Shape) == (Get___gopurs_record_shape_Main_2())) && (3 < len(_d.Vals)) {
					return (_d.Vals)[3]
				}
			}
			return gopurs_runtime.RecordGet(_rec, "tail")
		}(c2_26_35).IntVal) != (0)) != (true)
		_ = result_71_125
		var __t127 string
		{
			if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecordData && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData)(_rec.UnsafePtr)
					if ((_d.Shape) == (Get___gopurs_record_shape_Main_2())) && (3 < len(_d.Vals)) {
						return (_d.Vals)[3]
					}
				}
				return gopurs_runtime.RecordGet(_rec, "tail")
			}(c2_26_35).IntVal) != (0) {
				__t127 = "Expected: false\x0aActual:   true"
				goto end_branch_127
			}
		}
		{
			__t127 = "Expected: false\x0aActual:   false"
		}
	end_branch_127:
		message_72_126 := __t127
		__local_var_73_128 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_72_126))
		_ = __local_var_73_128
		var __t131 gopurs_runtime.Value
		if (result_71_125) != (true) {
			__t131 = gopurs_runtime.Apply(__local_var_73_128, gopurs_runtime.Value{})
		} else {
			__t131 = Get_Data_Unit_unit()
		}
		_dollar___unused_74_130 := __t131
		_ = _dollar___unused_74_130
		_dollar___unused_74_129 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_72_126), gopurs_runtime.Bool(result_71_125), gopurs_runtime.Value{})
		_ = _dollar___unused_74_129
		result_75_132 := (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecordData && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData)(_rec.UnsafePtr)
				if ((_d.Shape) == (Get___gopurs_record_shape_Main_2())) && (5 < len(_d.Vals)) {
					return (_d.Vals)[5]
				}
			}
			return gopurs_runtime.RecordGet(_rec, "z")
		}(c2_26_35).StrVal()) == ("last")
		_ = result_75_132
		message_76_133 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("last"), "\x0aActual:   ", Data_Show_ShowStringImpl(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecordData && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData)(_rec.UnsafePtr)
				if ((_d.Shape) == (Get___gopurs_record_shape_Main_2())) && (5 < len(_d.Vals)) {
					return (_d.Vals)[5]
				}
			}
			return gopurs_runtime.RecordGet(_rec, "z")
		}(c2_26_35).StrVal()))
		__local_var_77_134 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_76_133))
		_ = __local_var_77_134
		var __t137 gopurs_runtime.Value
		if (result_75_132) != (true) {
			__t137 = gopurs_runtime.Apply(__local_var_77_134, gopurs_runtime.Value{})
		} else {
			__t137 = Get_Data_Unit_unit()
		}
		_dollar___unused_78_136 := __t137
		_ = _dollar___unused_78_136
		_dollar___unused_78_135 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_76_133), gopurs_runtime.Bool(result_75_132), gopurs_runtime.Value{})
		_ = _dollar___unused_78_135
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_makeC(n_0 int64) GRec_Main_2892032524 {
	return GRec_Main_2892032524{true, n_0, "alpha", false, []int64{int64(1), int64(2), int64(3)}, "last"}
}

func Call_Main_makeB(n_0 int64) GRec_Main_2694069982 {
	return GRec_Main_2694069982{false, 1.25, n_0, "beta", GRec_Main_1761247651{"keep"}}
}

func Call_Main_makeA(n_0 int64) GRec_Main_2767016185 {
	return GRec_Main_2767016185{true, int64(42), n_0, "alpha"}
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys4 = gopurs_runtime.InternRecordKeys4("active", "extra", "id", "name")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys4 {
	return cache___gopurs_record_keys_Main_0
}

var cache___gopurs_record_keys_Main_1 *gopurs_runtime.RecordKeys5 = gopurs_runtime.InternRecordKeys5("active", "before", "id", "name", "nested")

func Get___gopurs_record_keys_Main_1() *gopurs_runtime.RecordKeys5 {
	return cache___gopurs_record_keys_Main_1
}

var cache___gopurs_record_shape_Main_2 *gopurs_runtime.RecordShape = gopurs_runtime.InternRecordShape("active", "id", "name", "tail", "values", "z")

func Get___gopurs_record_shape_Main_2() *gopurs_runtime.RecordShape {
	return cache___gopurs_record_shape_Main_2
}

var cache___gopurs_record_keys_Main_3 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("active", "id", "name")

func Get___gopurs_record_keys_Main_3() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_3
}

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_3263178038(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[float64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[float64])(unsafe.Pointer(in))
}

func Rebox_Main_1469227923_1386611502(in *Constructor_Data_Show_Show[[]int64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2207458605_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_2892032524]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_378698611(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]int64])(unsafe.Pointer(in))
}

func UnboxRec_Main_1632667294(orig gopurs_runtime.Value) struct {
	P_active bool
	P_id     int64
	P_name   string
} {
	_ = orig
	clone := struct {
		P_active bool
		P_id     int64
		P_name   string
	}{}
	if orig.Type == gopurs_runtime.TypeRecord3 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData3)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys3 == Get___gopurs_record_keys_Main_3() || (recordProjection_data.RecordKeys3 != nil && recordProjection_data.RecordKeys3.K0 == "active" && recordProjection_data.RecordKeys3.K1 == "id" && recordProjection_data.RecordKeys3.K2 == "name") {
			clone.P_active = (recordProjection_data.V0.IntVal) != (0)
			clone.P_id = recordProjection_data.V1.IntVal
			clone.P_name = recordProjection_data.V2.StrVal()
			return clone
		}
	}
	clone.P_active = (gopurs_runtime.RecordGet(orig, "active").IntVal) != (0)
	clone.P_id = gopurs_runtime.RecordGet(orig, "id").IntVal
	clone.P_name = gopurs_runtime.RecordGet(orig, "name").StrVal()
	return clone
}

func BoxRec_Main_2694069982(orig GRec_Main_2694069982) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape5(GopursRecordKeys_4d61696e_4, gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Float(orig.P_before), gopurs_runtime.Int(orig.P_id), gopurs_runtime.Str(orig.P_name), func() gopurs_runtime.Value {
		orig := orig.P_nested
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, gopurs_runtime.Str(orig.P_retained))
	}())
}

func BoxRec_Main_2767016185(orig GRec_Main_2767016185) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_5, gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Int(orig.P_extra), gopurs_runtime.Int(orig.P_id), gopurs_runtime.Str(orig.P_name))
}

func BoxRec_Main_2892032524(orig GRec_Main_2892032524) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Int(orig.P_id), gopurs_runtime.Str(orig.P_name), gopurs_runtime.Bool(orig.P_tail), gopurs_runtime.IntArray(orig.P_values), gopurs_runtime.Str(orig.P_z)})
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("eqRecord")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys1("show")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys1("retained")

var GopursRecordKeys_4d61696e_4 = gopurs_runtime.InternRecordKeys5("active", "before", "id", "name", "nested")

var GopursRecordKeys_4d61696e_5 = gopurs_runtime.InternRecordKeys4("active", "extra", "id", "name")

var GopursRecordShape_4d61696e_0 = gopurs_runtime.InternRecordShape("active", "id", "name", "tail", "values", "z")
