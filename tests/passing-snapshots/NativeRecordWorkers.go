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
		__ffi_effect_arg_20 := message_11_14
		__ffi_effect_arg_21 := result_10_13
		_dollar___unused_13_16 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_20, __ffi_effect_arg_21)
		_ = _dollar___unused_13_16
		__local_var_14_22 := Call_Worker_score(UnboxRec_Main_1632667294(b_7_8))
		result_15_23 := (__local_var_14_22) == (int64(-195))
		_ = result_15_23
		message_16_24 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-195)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_14_22))
		__local_var_17_25 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_16_24))
		_ = __local_var_17_25
		var __t28 gopurs_runtime.Value
		if (result_15_23) != (true) {
			__t28 = gopurs_runtime.Apply(__local_var_17_25, gopurs_runtime.Value{})
		} else {
			__t28 = Get_Data_Unit_unit()
		}
		_dollar___unused_18_27 := __t28
		_ = _dollar___unused_18_27
		__ffi_effect_arg_30 := message_16_24
		__ffi_effect_arg_31 := result_15_23
		_dollar___unused_18_26 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_30, __ffi_effect_arg_31)
		_ = _dollar___unused_18_26
		__local_var_19_32 := Call_Worker_score(UnboxRec_Main_1632667294(c_8_10))
		result_20_33 := (__local_var_19_32) == (int64(2851))
		_ = result_20_33
		message_21_34 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2851)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_19_32))
		__local_var_22_35 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_34))
		_ = __local_var_22_35
		var __t38 gopurs_runtime.Value
		if (result_20_33) != (true) {
			__t38 = gopurs_runtime.Apply(__local_var_22_35, gopurs_runtime.Value{})
		} else {
			__t38 = Get_Data_Unit_unit()
		}
		_dollar___unused_23_37 := __t38
		_ = _dollar___unused_23_37
		__ffi_effect_arg_40 := message_21_34
		__ffi_effect_arg_41 := result_20_33
		_dollar___unused_23_36 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_40, __ffi_effect_arg_41)
		_ = _dollar___unused_23_36
		a2_24_42 := gopurs_runtime.RecordUpdate1(a_6_6, "id", gopurs_runtime.Int(int64(9)))
		b2_25_43 := gopurs_runtime.RecordUpdate1(b_7_8, "name", gopurs_runtime.StrWithCodeUnits("alpha", 5))
		_ = b2_25_43
		c2_26_44 := gopurs_runtime.RecordUpdate1(c_8_10, "active", gopurs_runtime.Bool(false))
		_ = c2_26_44
		__local_var_27_45 := Call_Worker_score(UnboxRec_Main_1632667294(a2_24_42))
		result_28_46 := (__local_var_27_45) == (int64(4435))
		_ = result_28_46
		message_29_47 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(4435)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_27_45))
		__local_var_30_48 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_47))
		_ = __local_var_30_48
		var __t51 gopurs_runtime.Value
		if (result_28_46) != (true) {
			__t51 = gopurs_runtime.Apply(__local_var_30_48, gopurs_runtime.Value{})
		} else {
			__t51 = Get_Data_Unit_unit()
		}
		_dollar___unused_31_50 := __t51
		_ = _dollar___unused_31_50
		__ffi_effect_arg_53 := message_29_47
		__ffi_effect_arg_54 := result_28_46
		_dollar___unused_31_49 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_53, __ffi_effect_arg_54)
		_ = _dollar___unused_31_49
		__local_var_32_55 := Call_Worker_score(UnboxRec_Main_1632667294(b2_25_43))
		result_33_56 := (__local_var_32_55) == (int64(1057))
		_ = result_33_56
		message_34_57 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1057)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_32_55))
		__local_var_35_58 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_34_57))
		_ = __local_var_35_58
		var __t61 gopurs_runtime.Value
		if (result_33_56) != (true) {
			__t61 = gopurs_runtime.Apply(__local_var_35_58, gopurs_runtime.Value{})
		} else {
			__t61 = Get_Data_Unit_unit()
		}
		_dollar___unused_36_60 := __t61
		_ = _dollar___unused_36_60
		__ffi_effect_arg_63 := message_34_57
		__ffi_effect_arg_64 := result_33_56
		_dollar___unused_36_59 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_63, __ffi_effect_arg_64)
		_ = _dollar___unused_36_59
		__local_var_37_65 := Call_Worker_score(UnboxRec_Main_1632667294(c2_26_44))
		result_38_66 := (__local_var_37_65) == (int64(1057))
		_ = result_38_66
		message_39_67 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1057)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_37_65))
		__local_var_40_68 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_39_67))
		_ = __local_var_40_68
		var __t71 gopurs_runtime.Value
		if (result_38_66) != (true) {
			__t71 = gopurs_runtime.Apply(__local_var_40_68, gopurs_runtime.Value{})
		} else {
			__t71 = Get_Data_Unit_unit()
		}
		_dollar___unused_41_70 := __t71
		_ = _dollar___unused_41_70
		__ffi_effect_arg_73 := message_39_67
		__ffi_effect_arg_74 := result_38_66
		_dollar___unused_41_69 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_73, __ffi_effect_arg_74)
		_ = _dollar___unused_41_69
		refRd_st_76 := gopurs_runtime.AsEffectRef(aRef_3_3)
		refRd_st_76.Mu.Lock()
		refRd_val_76 := refRd_st_76.Val
		refRd_st_76.Mu.Unlock()
		savedA_42_75 := refRd_val_76
		refRd_st_78 := gopurs_runtime.AsEffectRef(bRef_4_4)
		refRd_st_78.Mu.Lock()
		refRd_val_78 := refRd_st_78.Val
		refRd_st_78.Mu.Unlock()
		savedB_43_77 := refRd_val_78
		_ = savedB_43_77
		refRd_st_80 := gopurs_runtime.AsEffectRef(cRef_5_5)
		refRd_st_80.Mu.Lock()
		refRd_val_80 := refRd_st_80.Val
		refRd_st_80.Mu.Unlock()
		savedC_44_79 := refRd_val_80
		_ = savedC_44_79
		result_45_81 := (((gopurs_runtime.RecordGet(savedA_42_75, "active").IntVal) != (0)) == ((gopurs_runtime.RecordGet(a_6_6, "active").IntVal) != (0))) && (((gopurs_runtime.RecordGet(savedA_42_75, "extra").IntVal) == (gopurs_runtime.RecordGet(a_6_6, "extra").IntVal)) && (((gopurs_runtime.RecordGet(savedA_42_75, "id").IntVal) == (gopurs_runtime.RecordGet(a_6_6, "id").IntVal)) && ((gopurs_runtime.RecordGet(savedA_42_75, "name").StrVal()) == (gopurs_runtime.RecordGet(a_6_6, "name").StrVal()))))
		_ = result_45_81
		__callback_fn_83 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_activeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_extraIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_idIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_nameIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_84 := a_6_6
		__callback_fn_85 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_activeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_extraIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_idIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_nameIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_86 := savedA_42_75
		message_46_82 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply(__callback_fn_83, __callback_arg_84).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_85, __callback_arg_86).StrVal())
		__local_var_47_87 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_46_82))
		_ = __local_var_47_87
		var __t90 gopurs_runtime.Value
		if (result_45_81) != (true) {
			__t90 = gopurs_runtime.Apply(__local_var_47_87, gopurs_runtime.Value{})
		} else {
			__t90 = Get_Data_Unit_unit()
		}
		_dollar___unused_48_89 := __t90
		_ = _dollar___unused_48_89
		__ffi_effect_arg_92 := message_46_82
		__ffi_effect_arg_93 := result_45_81
		_dollar___unused_48_88 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_92, __ffi_effect_arg_93)
		_ = _dollar___unused_48_88
		result_49_94 := (((gopurs_runtime.RecordGet(savedB_43_77, "active").IntVal) != (0)) == ((gopurs_runtime.RecordGet(b_7_8, "active").IntVal) != (0))) && (((gopurs_runtime.RecordGet(savedB_43_77, "before").FloatVal()) == (gopurs_runtime.RecordGet(b_7_8, "before").FloatVal())) && (((gopurs_runtime.RecordGet(savedB_43_77, "id").IntVal) == (gopurs_runtime.RecordGet(b_7_8, "id").IntVal)) && (((gopurs_runtime.RecordGet(savedB_43_77, "name").StrVal()) == (gopurs_runtime.RecordGet(b_7_8, "name").StrVal())) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(savedB_43_77, "nested"), "retained").StrVal()) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(b_7_8, "nested"), "retained").StrVal())))))
		_ = result_49_94
		__callback_fn_96 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_activeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_beforeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_idIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nameIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_nestedIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_retainedIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_97 := b_7_8
		__callback_fn_98 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_activeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_beforeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_idIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nameIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_nestedIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_retainedIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_99 := savedB_43_77
		message_50_95 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply(__callback_fn_96, __callback_arg_97).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_98, __callback_arg_99).StrVal())
		__local_var_51_100 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_50_95))
		_ = __local_var_51_100
		var __t103 gopurs_runtime.Value
		if (result_49_94) != (true) {
			__t103 = gopurs_runtime.Apply(__local_var_51_100, gopurs_runtime.Value{})
		} else {
			__t103 = Get_Data_Unit_unit()
		}
		_dollar___unused_52_102 := __t103
		_ = _dollar___unused_52_102
		__ffi_effect_arg_105 := message_50_95
		__ffi_effect_arg_106 := result_49_94
		_dollar___unused_52_101 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_105, __ffi_effect_arg_106)
		_ = _dollar___unused_52_101
		var __t_and_113 bool = false
		if ((gopurs_runtime.RecordGet(savedC_44_79, "active").IntVal) != (0)) == ((gopurs_runtime.RecordGet(c_8_10, "active").IntVal) != (0)) {
			var __t_and_112 bool = false
			if (gopurs_runtime.RecordGet(savedC_44_79, "id").IntVal) == (gopurs_runtime.RecordGet(c_8_10, "id").IntVal) {
				var __t_and_111 bool = false
				if (gopurs_runtime.RecordGet(savedC_44_79, "name").StrVal()) == (gopurs_runtime.RecordGet(c_8_10, "name").StrVal()) {
					var __t_and_110 bool = false
					if ((gopurs_runtime.RecordGet(savedC_44_79, "tail").IntVal) != (0)) == ((gopurs_runtime.RecordGet(c_8_10, "tail").IntVal) != (0)) {
						arrayEq_arg_108 := gopurs_runtime.RecordGet(savedC_44_79, "values")
						_ = arrayEq_arg_108
						arrayEq_arg_109 := gopurs_runtime.RecordGet(c_8_10, "values")
						_ = arrayEq_arg_109
						__t_and_110 = (func() bool {
							arrayEq_leftValue := arrayEq_arg_108
							arrayEq_rightValue := arrayEq_arg_109
							if arrayEq_leftValue.Type == gopurs_runtime.TypeInt32Array && arrayEq_rightValue.Type == gopurs_runtime.TypeInt32Array {
								return gopurs_runtime.EqualInt32Array(gopurs_runtime.Int32Slice(arrayEq_leftValue), gopurs_runtime.Int32Slice(arrayEq_rightValue))
							} else {
								return gopurs_runtime.EqualIntArrayValues(arrayEq_leftValue, arrayEq_rightValue)
							}
							return true
						}()) && ((gopurs_runtime.RecordGet(savedC_44_79, "z").StrVal()) == (gopurs_runtime.RecordGet(c_8_10, "z").StrVal()))
					}
					__t_and_111 = __t_and_110
				}
				__t_and_112 = __t_and_111
			}
			__t_and_113 = __t_and_112
		}
		result_53_107 := __t_and_113
		_ = result_53_107
		__callback_fn_115 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_activeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_idIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nameIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_tailIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_valuesIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_zIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_116 := c_8_10
		__callback_fn_117 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_activeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_idIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nameIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_tailIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_valuesIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_zIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_118 := savedC_44_79
		message_54_114 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply(__callback_fn_115, __callback_arg_116).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_117, __callback_arg_118).StrVal())
		__local_var_55_119 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_54_114))
		_ = __local_var_55_119
		var __t122 gopurs_runtime.Value
		if (result_53_107) != (true) {
			__t122 = gopurs_runtime.Apply(__local_var_55_119, gopurs_runtime.Value{})
		} else {
			__t122 = Get_Data_Unit_unit()
		}
		_dollar___unused_56_121 := __t122
		_ = _dollar___unused_56_121
		__ffi_effect_arg_124 := message_54_114
		__ffi_effect_arg_125 := result_53_107
		_dollar___unused_56_120 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_124, __ffi_effect_arg_125)
		_ = _dollar___unused_56_120
		result_57_126 := (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "extra")
		}(a2_24_42).IntVal) == (int64(42))
		_ = result_57_126
		message_58_127 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(42)), "\x0aActual:   ", Data_Show_ShowIntImpl(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
				if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "extra")
		}(a2_24_42).IntVal))
		__local_var_59_128 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_58_127))
		_ = __local_var_59_128
		var __t131 gopurs_runtime.Value
		if (result_57_126) != (true) {
			__t131 = gopurs_runtime.Apply(__local_var_59_128, gopurs_runtime.Value{})
		} else {
			__t131 = Get_Data_Unit_unit()
		}
		_dollar___unused_60_130 := __t131
		_ = _dollar___unused_60_130
		__ffi_effect_arg_133 := message_58_127
		__ffi_effect_arg_134 := result_57_126
		_dollar___unused_60_129 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_133, __ffi_effect_arg_134)
		_ = _dollar___unused_60_129
		__local_var_61_135 := GRec_Main_1761247651{"keep"}
		result_62_136 := (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord5 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData5)(_rec.UnsafePtr)
				if (_d.RecordKeys5) == (Get___gopurs_record_keys_Main_1()) {
					return _d.V4
				}
			}
			return gopurs_runtime.RecordGet(_rec, "nested")
		}(b2_25_43), "retained").StrVal()) == (__local_var_61_135.P_retained)
		_ = result_62_136
		__callback_fn_138 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_retainedIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show")
		__callback_arg_139 := __local_var_61_135
		__callback_fn_140 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_retainedIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show")
		__callback_arg_141 := func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord5 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData5)(_rec.UnsafePtr)
				if (_d.RecordKeys5) == (Get___gopurs_record_keys_Main_1()) {
					return _d.V4
				}
			}
			return gopurs_runtime.RecordGet(_rec, "nested")
		}(b2_25_43)
		message_63_137 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1761247651) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_139)
			}
			return gopurs_runtime.Apply(__callback_fn_138, func() gopurs_runtime.Value {
				orig := __callback_arg_139
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, gopurs_runtime.Str(orig.P_retained))
			}())
		}(gopurs_runtime.FunctionData[func(GRec_Main_1761247651) gopurs_runtime.Value](__callback_fn_138)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_140, __callback_arg_141).StrVal())
		__local_var_64_142 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_63_137))
		_ = __local_var_64_142
		var __t145 gopurs_runtime.Value
		if (result_62_136) != (true) {
			__t145 = gopurs_runtime.Apply(__local_var_64_142, gopurs_runtime.Value{})
		} else {
			__t145 = Get_Data_Unit_unit()
		}
		_dollar___unused_65_144 := __t145
		_ = _dollar___unused_65_144
		__ffi_effect_arg_147 := message_63_137
		__ffi_effect_arg_148 := result_62_136
		_dollar___unused_65_143 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_147, __ffi_effect_arg_148)
		_ = _dollar___unused_65_143
		__local_var_66_149 := []int64{int64(1), int64(2), int64(3)}
		arrayEq_arg_151 := func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecordData && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData)(_rec.UnsafePtr)
				if ((_d.Shape) == (Get___gopurs_record_shape_Main_2())) && (4 < len(_d.Vals)) {
					return (_d.Vals)[4]
				}
			}
			return gopurs_runtime.RecordGet(_rec, "values")
		}(c2_26_44)
		_ = arrayEq_arg_151
		arrayEq_arg_152 := __local_var_66_149
		_ = arrayEq_arg_152
		result_67_150 := func() bool {
			arrayEq_leftValue := arrayEq_arg_151
			arrayEq_rightValue := arrayEq_arg_152
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_67_150
		message_68_153 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_66_149)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecordData && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData)(_rec.UnsafePtr)
				if ((_d.Shape) == (Get___gopurs_record_shape_Main_2())) && (4 < len(_d.Vals)) {
					return (_d.Vals)[4]
				}
			}
			return gopurs_runtime.RecordGet(_rec, "values")
		}(c2_26_44)).StrVal())
		__local_var_69_154 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_68_153))
		_ = __local_var_69_154
		var __t157 gopurs_runtime.Value
		if (result_67_150) != (true) {
			__t157 = gopurs_runtime.Apply(__local_var_69_154, gopurs_runtime.Value{})
		} else {
			__t157 = Get_Data_Unit_unit()
		}
		_dollar___unused_70_156 := __t157
		_ = _dollar___unused_70_156
		__ffi_effect_arg_159 := message_68_153
		__ffi_effect_arg_160 := result_67_150
		_dollar___unused_70_155 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_159, __ffi_effect_arg_160)
		_ = _dollar___unused_70_155
		result_71_161 := ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecordData && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData)(_rec.UnsafePtr)
				if ((_d.Shape) == (Get___gopurs_record_shape_Main_2())) && (3 < len(_d.Vals)) {
					return (_d.Vals)[3]
				}
			}
			return gopurs_runtime.RecordGet(_rec, "tail")
		}(c2_26_44).IntVal) != (0)) != (true)
		_ = result_71_161
		var __t163 string
		{
			if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecordData && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData)(_rec.UnsafePtr)
					if ((_d.Shape) == (Get___gopurs_record_shape_Main_2())) && (3 < len(_d.Vals)) {
						return (_d.Vals)[3]
					}
				}
				return gopurs_runtime.RecordGet(_rec, "tail")
			}(c2_26_44).IntVal) != (0) {
				__t163 = "Expected: false\x0aActual:   true"
				goto end_branch_163
			}
		}
		{
			__t163 = "Expected: false\x0aActual:   false"
		}
	end_branch_163:
		message_72_162 := __t163
		__local_var_73_164 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_72_162))
		_ = __local_var_73_164
		var __t167 gopurs_runtime.Value
		if (result_71_161) != (true) {
			__t167 = gopurs_runtime.Apply(__local_var_73_164, gopurs_runtime.Value{})
		} else {
			__t167 = Get_Data_Unit_unit()
		}
		_dollar___unused_74_166 := __t167
		_ = _dollar___unused_74_166
		__ffi_effect_arg_169 := message_72_162
		__ffi_effect_arg_170 := result_71_161
		_dollar___unused_74_165 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_169, __ffi_effect_arg_170)
		_ = _dollar___unused_74_165
		result_75_171 := (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecordData && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData)(_rec.UnsafePtr)
				if ((_d.Shape) == (Get___gopurs_record_shape_Main_2())) && (5 < len(_d.Vals)) {
					return (_d.Vals)[5]
				}
			}
			return gopurs_runtime.RecordGet(_rec, "z")
		}(c2_26_44).StrVal()) == ("last")
		_ = result_75_171
		message_76_172 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("last"), "\x0aActual:   ", Data_Show_ShowStringImpl(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecordData && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData)(_rec.UnsafePtr)
				if ((_d.Shape) == (Get___gopurs_record_shape_Main_2())) && (5 < len(_d.Vals)) {
					return (_d.Vals)[5]
				}
			}
			return gopurs_runtime.RecordGet(_rec, "z")
		}(c2_26_44).StrVal()))
		__local_var_77_173 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_76_172))
		_ = __local_var_77_173
		var __t176 gopurs_runtime.Value
		if (result_75_171) != (true) {
			__t176 = gopurs_runtime.Apply(__local_var_77_173, gopurs_runtime.Value{})
		} else {
			__t176 = Get_Data_Unit_unit()
		}
		_dollar___unused_78_175 := __t176
		_ = _dollar___unused_78_175
		__ffi_effect_arg_178 := message_76_172
		__ffi_effect_arg_179 := result_75_171
		_dollar___unused_78_174 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_178, __ffi_effect_arg_179)
		_ = _dollar___unused_78_174
		__ffi_effect_arg_181 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_181)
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
