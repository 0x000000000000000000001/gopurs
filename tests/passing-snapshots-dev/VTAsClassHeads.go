package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_singleton() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_singleton)
}

func Get_Main_conflictingIdent() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_conflictingIdent(gopurs_runtime.CoerceToStruct[Constructor_Main_ConflictingIdent[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Main_conflictingIdentSynonym() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_conflictingIdentSynonym(gopurs_runtime.CoerceToStruct[Constructor_Main_ConflictingIdentSynonym[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Main_multiNoFds() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_multiNoFds)
}

func Get_Main_multiWithFDs() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_multiWithFDs)
}

func Get_Main_multiWithBidiFDs() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_multiWithBidiFDs)
}

func Get_Main_superClassValue() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_superClassValue)
}

func Get_Main_mainClassInt() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_mainClassInt)
}

var cache_Main_A2 gopurs_runtime.Value
var once_Main_A2 sync.Once

func Get_Main_A2() gopurs_runtime.Value {
	once_Main_A2.Do(func() {
		cache_Main_A2 = gopurs_runtime.Value{Type: 9, IntVal: int64(2540403533), UnsafePtr: nil}
	})
	return cache_Main_A2
}

var cache_Main_inst_Singleton_18 gopurs_runtime.Value
var once_Main_inst_Singleton_18 sync.Once

func Get_Main_inst_Singleton_18() gopurs_runtime.Value {
	once_Main_inst_Singleton_18.Do(func() {
		cache_Main_inst_Singleton_18 = gopurs_runtime.Value{Type: 9, IntVal: 3773262993, UnsafePtr: unsafe.Pointer((&Constructor_Main_Singleton[gopurs_runtime.Value]{1, "int"}))}
	})
	return cache_Main_inst_Singleton_18
}

var cache_Main_inst_Singleton_21 gopurs_runtime.Value
var once_Main_inst_Singleton_21 sync.Once

func Get_Main_inst_Singleton_21() gopurs_runtime.Value {
	once_Main_inst_Singleton_21.Do(func() {
		cache_Main_inst_Singleton_21 = gopurs_runtime.Value{Type: 9, IntVal: 3773262993, UnsafePtr: unsafe.Pointer((&Constructor_Main_Singleton[gopurs_runtime.Value]{1, "string"}))}
	})
	return cache_Main_inst_Singleton_21
}

var cache_Main_inst_ConflictingIdent_40 gopurs_runtime.Value
var once_Main_inst_ConflictingIdent_40 sync.Once

func Get_Main_inst_ConflictingIdent_40() gopurs_runtime.Value {
	once_Main_inst_ConflictingIdent_40.Do(func() {
		cache_Main_inst_ConflictingIdent_40 = gopurs_runtime.Value{Type: 9, IntVal: 1296752506, UnsafePtr: unsafe.Pointer((&Constructor_Main_ConflictingIdent[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_unused0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(int64(2))
		})}))}
	})
	return cache_Main_inst_ConflictingIdent_40
}

var cache_Main_inst_ConflictingIdentSynonym_56 gopurs_runtime.Value
var once_Main_inst_ConflictingIdentSynonym_56 sync.Once

func Get_Main_inst_ConflictingIdentSynonym_56() gopurs_runtime.Value {
	once_Main_inst_ConflictingIdentSynonym_56.Do(func() {
		cache_Main_inst_ConflictingIdentSynonym_56 = gopurs_runtime.Value{Type: 9, IntVal: 3172630699, UnsafePtr: unsafe.Pointer((&Constructor_Main_ConflictingIdentSynonym[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_unused0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(int64(1))
		})}))}
	})
	return cache_Main_inst_ConflictingIdentSynonym_56
}

var cache_Main_inst_MultiNoFDs_69 gopurs_runtime.Value
var once_Main_inst_MultiNoFDs_69 sync.Once

func Get_Main_inst_MultiNoFDs_69() gopurs_runtime.Value {
	once_Main_inst_MultiNoFDs_69.Do(func() {
		cache_Main_inst_MultiNoFDs_69 = gopurs_runtime.Value{Type: 9, IntVal: 2354658663, UnsafePtr: unsafe.Pointer((&Constructor_Main_MultiNoFDs[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}
	})
	return cache_Main_inst_MultiNoFDs_69
}

var cache_Main_inst_MultiNoFDs_72 gopurs_runtime.Value
var once_Main_inst_MultiNoFDs_72 sync.Once

func Get_Main_inst_MultiNoFDs_72() gopurs_runtime.Value {
	once_Main_inst_MultiNoFDs_72.Do(func() {
		cache_Main_inst_MultiNoFDs_72 = gopurs_runtime.Value{Type: 9, IntVal: 2354658663, UnsafePtr: unsafe.Pointer((&Constructor_Main_MultiNoFDs[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(1)}))}
	})
	return cache_Main_inst_MultiNoFDs_72
}

var cache_Main_inst_MultiWithFDs_85 gopurs_runtime.Value
var once_Main_inst_MultiWithFDs_85 sync.Once

func Get_Main_inst_MultiWithFDs_85() gopurs_runtime.Value {
	once_Main_inst_MultiWithFDs_85.Do(func() {
		cache_Main_inst_MultiWithFDs_85 = gopurs_runtime.Value{Type: 9, IntVal: 4172703812, UnsafePtr: unsafe.Pointer((&Constructor_Main_MultiWithFDs[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}
	})
	return cache_Main_inst_MultiWithFDs_85
}

var cache_Main_inst_MultiWithFDs_88 gopurs_runtime.Value
var once_Main_inst_MultiWithFDs_88 sync.Once

func Get_Main_inst_MultiWithFDs_88() gopurs_runtime.Value {
	once_Main_inst_MultiWithFDs_88.Do(func() {
		cache_Main_inst_MultiWithFDs_88 = gopurs_runtime.Value{Type: 9, IntVal: 4172703812, UnsafePtr: unsafe.Pointer((&Constructor_Main_MultiWithFDs[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(1)}))}
	})
	return cache_Main_inst_MultiWithFDs_88
}

var cache_Main_inst_MultiWithBidiFDs_101 gopurs_runtime.Value
var once_Main_inst_MultiWithBidiFDs_101 sync.Once

func Get_Main_inst_MultiWithBidiFDs_101() gopurs_runtime.Value {
	once_Main_inst_MultiWithBidiFDs_101.Do(func() {
		cache_Main_inst_MultiWithBidiFDs_101 = gopurs_runtime.Value{Type: 9, IntVal: 3391744610, UnsafePtr: unsafe.Pointer((&Constructor_Main_MultiWithBidiFDs[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(0)}))}
	})
	return cache_Main_inst_MultiWithBidiFDs_101
}

var cache_Main_inst_MultiWithBidiFDs_104 gopurs_runtime.Value
var once_Main_inst_MultiWithBidiFDs_104 sync.Once

func Get_Main_inst_MultiWithBidiFDs_104() gopurs_runtime.Value {
	once_Main_inst_MultiWithBidiFDs_104.Do(func() {
		cache_Main_inst_MultiWithBidiFDs_104 = gopurs_runtime.Value{Type: 9, IntVal: 3391744610, UnsafePtr: unsafe.Pointer((&Constructor_Main_MultiWithBidiFDs[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(1)}))}
	})
	return cache_Main_inst_MultiWithBidiFDs_104
}

var cache_Main_inst_Superclass_131 gopurs_runtime.Value
var once_Main_inst_Superclass_131 sync.Once

func Get_Main_inst_Superclass_131() gopurs_runtime.Value {
	once_Main_inst_Superclass_131.Do(func() {
		cache_Main_inst_Superclass_131 = gopurs_runtime.Value{Type: 9, IntVal: 3942833201, UnsafePtr: unsafe.Pointer((&Constructor_Main_Superclass[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2540403533)), UnsafePtr: nil}}))}
	})
	return cache_Main_inst_Superclass_131
}

var cache_Main_inst_MainClass_134 gopurs_runtime.Value
var once_Main_inst_MainClass_134 sync.Once

func Get_Main_inst_MainClass_134() gopurs_runtime.Value {
	once_Main_inst_MainClass_134.Do(func() {
		cache_Main_inst_MainClass_134 = gopurs_runtime.Value{Type: 9, IntVal: 1673006587, UnsafePtr: unsafe.Pointer((&Constructor_Main_MainClass[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3942833201, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Main_Superclass[gopurs_runtime.Value]](Get_Main_inst_Superclass_131()))}
		}), int64(0)}))}
	})
	return cache_Main_inst_MainClass_134
}

func Call_Main_derived_Eq_129___eq(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) bool {
	return true
}

var cache_Main_derived_Eq_129 gopurs_runtime.Value
var once_Main_derived_Eq_129 sync.Once

func Get_Main_derived_Eq_129() gopurs_runtime.Value {
	once_Main_derived_Eq_129.Do(func() {
		cache_Main_derived_Eq_129 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_derived_Eq_129___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_derived_Eq_129
}

func Get_Main_singletonWorks() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
	})
}

func Get_Main_conflictingIdentWorks() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.StrWithCodeUnits("ConflictingIdent failed", 23)}))}
	})
}

func Get_Main_conflictingIdentSynonymWorks() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
	})
}

func Get_Main_multiNoFdsWorks() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
	})
}

func Get_Main_multiWithFdsWorks() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
	})
}

func Get_Main_multiWithBidiFDsLeftWorks() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
	})
}

func Get_Main_multiWithBidiFDsRightWorks() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
	})
}

func Get_Main_mainClassWorks() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V2, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()))}, gopurs_runtime.Array([]gopurs_runtime.Value{gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.StrWithCodeUnits("ConflictingIdent failed", 23)}))}
		}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		})}))
		arr_prime__1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		__local_var_2_2 := Call_Data_Array_NonEmpty_fromArray(gopurs_runtime.ArrayValues(gopurs_runtime.Apply(Get_Data_Array_catMaybes(), arr_prime__1_1)))
		_ = __local_var_2_2
		var __t7 gopurs_runtime.Value
		if __local_var_2_2.V1 {
			__ffi_effect_arg_4 := gopurs_runtime.ConcatString("Errors...", gopurs_runtime.Apply2(Call_Data_Array_intercalate(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString())), gopurs_runtime.StrWithCodeUnits("\x0a", 1), __local_var_2_2.V0).StrVal())
			__t7 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_4)
		} else {
			__ffi_effect_arg_6 := "Done"
			__t7 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_6)
		}
		return __t7
	})
}

type Constructor_Main_A2 struct {
	Rc uint32
}

type Constructor_Main_B2 struct {
	Rc uint32
}

type Constructor_Main_Singleton[T_x any] struct {
	Rc uint32
	V0 string
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00530069006e0067006c00650074006f006e
func init() {
	gopurs_runtime.StructGetters[3773262993] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Main_Singleton[gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "singleton":
			return gopurs_runtime.Str(c.V0)
		default:
			panic("Key not found in dictionary Constructor_Main_Singleton: " + key)
		}
	}
}

type Constructor_Main_ConflictingIdent[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0043006f006e0066006c0069006300740069006e0067004900640065006e0074
func init() {
	gopurs_runtime.RegisterValueDict(1296752506, "Constructor_Main_ConflictingIdent", "conflictingIdent")
}

type Constructor_Main_ConflictingIdentSynonym[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0043006f006e0066006c0069006300740069006e0067004900640065006e007400530079006e006f006e0079006d
func init() {
	gopurs_runtime.RegisterValueDict(3172630699, "Constructor_Main_ConflictingIdentSynonym", "conflictingIdentSynonym")
}

type Constructor_Main_MultiNoFDs[T_a any, T_b any] struct {
	Rc uint32
	V0 int64
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004d0075006c00740069004e006f004600440073
func init() {
	gopurs_runtime.StructGetters[2354658663] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Main_MultiNoFDs[gopurs_runtime.Value, gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "multiNoFds":
			return gopurs_runtime.Int(c.V0)
		default:
			panic("Key not found in dictionary Constructor_Main_MultiNoFDs: " + key)
		}
	}
}

type Constructor_Main_MultiWithFDs[T_a any, T_b any] struct {
	Rc uint32
	V0 int64
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004d0075006c007400690057006900740068004600440073
func init() {
	gopurs_runtime.StructGetters[4172703812] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Main_MultiWithFDs[gopurs_runtime.Value, gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "multiWithFDs":
			return gopurs_runtime.Int(c.V0)
		default:
			panic("Key not found in dictionary Constructor_Main_MultiWithFDs: " + key)
		}
	}
}

type Constructor_Main_MultiWithBidiFDs[T_a any, T_b any] struct {
	Rc uint32
	V0 int64
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004d0075006c0074006900570069007400680042006900640069004600440073
func init() {
	gopurs_runtime.StructGetters[3391744610] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Main_MultiWithBidiFDs[gopurs_runtime.Value, gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "multiWithBidiFDs":
			return gopurs_runtime.Int(c.V0)
		default:
			panic("Key not found in dictionary Constructor_Main_MultiWithBidiFDs: " + key)
		}
	}
}

type Constructor_Main_Superclass[T_a any] struct {
	Rc uint32
	V0 T_a
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f005300750070006500720063006c006100730073
func init() {
	gopurs_runtime.RegisterValueDict(3942833201, "Constructor_Main_Superclass", "superClassValue")
}

type Constructor_Main_MainClass[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 int64
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004d00610069006e0043006c006100730073
func init() {
	gopurs_runtime.StructGetters[1673006587] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Main_MainClass[gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "Superclass0":
			return c.V0
		case "mainClassInt":
			return gopurs_runtime.Int(c.V1)
		default:
			panic("Key not found in dictionary Constructor_Main_MainClass: " + key)
		}
	}
}

type Constructor_Main_MultiCoveringSets[T_a any, T_b any, T_c any, T_d any, T_e any, T_f any] struct {
	Rc uint32
	V0 int64
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004d0075006c007400690043006f0076006500720069006e00670053006500740073
func init() {
	gopurs_runtime.StructGetters[2410351339] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Main_MultiCoveringSets[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "noneOfSets":
			return gopurs_runtime.Int(c.V0)
		case "partialOfABSet":
			return c.V1
		case "partialOfFESet":
			return c.V2
		default:
			panic("Key not found in dictionary Constructor_Main_MultiCoveringSets: " + key)
		}
	}
}

func Call_Main_singleton(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "singleton")
}

func Call_Main_conflictingIdent(dict_0 *Constructor_Main_ConflictingIdent[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Main_conflictingIdentSynonym(dict_0 *Constructor_Main_ConflictingIdentSynonym[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Main_multiNoFds(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "multiNoFds")
}

func Call_Main_multiWithFDs(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "multiWithFDs")
}

func Call_Main_multiWithBidiFDs(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "multiWithBidiFDs")
}

func Call_Main_superClassValue(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "superClassValue")
}

func Call_Main_mainClassInt(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "mainClassInt")
}
