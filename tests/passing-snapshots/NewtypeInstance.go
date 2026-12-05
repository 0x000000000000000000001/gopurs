package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_show() gopurs_runtime.Value {
	return Get_Data_Show_showIntImpl()
}

func Get_Main_Singleton_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3773262993, UnsafePtr: unsafe.Pointer(Call_Main_Singleton_dollar_Dict(func() struct {
			P_singleton gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_singleton gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "singleton" {
					clone.P_singleton = recordProjection_data.V0
					return clone
				}
			}
			clone.P_singleton = gopurs_runtime.RecordGet(orig, "singleton")
			return clone
		}()))}
	})
}

func Get_Main_X() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_X(x_0_box.StrVal()))
	})
}

func Get_Main_MyArray() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_MyArray(gopurs_runtime.ArrayValues(x_0_box)))
	})
}

func Get_Main_MyArray__4020493786() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.IntArray(Call_Main_MyArray__4020493786(gopurs_runtime.UnboxIntArray(x_0_box)))
	})
}

var cache_Main_singletonArray gopurs_runtime.Value
var once_Main_singletonArray sync.Once

func Get_Main_singletonArray() gopurs_runtime.Value {
	once_Main_singletonArray.Do(func() {
		cache_Main_singletonArray = gopurs_runtime.Value{Type: 9, IntVal: 3773262993, UnsafePtr: unsafe.Pointer(Rebox_Main_2655323845_2269342371((&Constructor_Main_Singleton[gopurs_runtime.Value, []gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Array1(x_0)
		})})))}
	})
	return cache_Main_singletonArray
}

func Get_Main_singletonY() gopurs_runtime.Value {
	return Get_Main_singletonArray()
}

func Get_Main_singleton() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_singleton(gopurs_runtime.CoerceToStruct[Constructor_Main_Singleton[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Main_singleton__1047566281() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.StringArray(Call_Main_singleton__1047566281(__eta_norm_0_0_box.StrVal()))
	})
}

var cache_Main_showY gopurs_runtime.Value
var once_Main_showY sync.Once

func Get_Main_showY() gopurs_runtime.Value {
	once_Main_showY.Do(func() {
		cache_Main_showY = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1953100407_1386611502((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())})))}
	})
	return cache_Main_showY
}

var cache_Main_showX gopurs_runtime.Value
var once_Main_showX sync.Once

func Get_Main_showX() gopurs_runtime.Value {
	once_Main_showX.Do(func() {
		cache_Main_showX = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}
	})
	return cache_Main_showX
}

func Get_Main_showMyArray() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_showMyArray)
}

var cache_Main_showMyArray1 gopurs_runtime.Value
var once_Main_showMyArray1 sync.Once

func Get_Main_showMyArray1() gopurs_runtime.Value {
	once_Main_showMyArray1.Do(func() {
		cache_Main_showMyArray1 = Call_Main_showMyArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})
	})
	return cache_Main_showMyArray1
}

var cache_Main_functorMyArray gopurs_runtime.Value
var once_Main_functorMyArray sync.Once

func Get_Main_functorMyArray() gopurs_runtime.Value {
	once_Main_functorMyArray.Do(func() {
		cache_Main_functorMyArray = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}
	})
	return cache_Main_functorMyArray
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowStringImpl("test")))
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = __local_var_1_1
		__local_var_2_2 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.Apply(gopurs_runtime.RecordGet(Get_Main_singletonY(), "singleton"), gopurs_runtime.StrWithCodeUnits("test", 4)))), gopurs_runtime.Value{})
		_ = __local_var_2_2
		arrayIntrinsic_arg_4 := Get_Data_Show_showIntImpl()
		_ = arrayIntrinsic_arg_4
		arrayIntrinsic_arg_5 := []int64{int64(1), int64(2), int64(3)}
		_ = arrayIntrinsic_arg_5
		__local_var_3_3 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, gopurs_runtime.StringArray(func() []string {
			arr_val_arrayMap6 := arrayIntrinsic_arg_5
			_ = arr_val_arrayMap6
			arr_go_arrayMap6 := arr_val_arrayMap6
			_ = arr_go_arrayMap6
			res_go_arrayMap6 := make([]string, len(arr_go_arrayMap6))
			for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
				res_go_arrayMap6[i_arrayMap6] = Data_Show_ShowIntImpl(v_arrayMap6)
			}
			return res_go_arrayMap6
		}()))), gopurs_runtime.Value{})
		_ = __local_var_3_3
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Main_showMyArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})
	})
	return cache_Main___cached_dict_0
}

type Constructor_Main_Proxy2[T_a any, T_b any] struct {
	Rc uint32
}

type Constructor_Main_Singleton[T_a any, T_b any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00530069006e0067006c00650074006f006e
func init() {
	gopurs_runtime.RegisterValueDict(3773262993, "Constructor_Main_Singleton", "singleton")
}

type Constructor_Main_MonadWriter[T_w any, T_m any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004d006f006e00610064005700720069007400650072
func init() {
	gopurs_runtime.RegisterValueDict(2544837208, "Constructor_Main_MonadWriter", "Monad0", "Monoid1", "tell")
}

func Call_Main_Singleton_dollar_Dict(x_0 struct {
	P_singleton gopurs_runtime.Value
}) *Constructor_Main_Singleton[gopurs_runtime.Value, gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Singleton[gopurs_runtime.Value, gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_singleton)
	}())
}

func Call_Main_X(x_0 string) string {
	return x_0
}

func Call_Main_MyArray(x_0 []gopurs_runtime.Value) []gopurs_runtime.Value {
	return x_0
}

func Call_Main_MyArray__4020493786(x_0 []int64) []int64 {
	return x_0
}

func Call_Main_singleton(dict_0 *Constructor_Main_Singleton[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Main_singleton__1047566281(__eta_norm_0_0 string) []string {
	return gopurs_runtime.BorrowStringArray(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Get_Main_singletonY(), "singleton"), gopurs_runtime.Str(__eta_norm_0_0)))
}

func Call_Main_showMyArray(dictShow_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1356436936_1386611502((&Constructor_Data_Show_Show[[]gopurs_runtime.Value]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Call_Data_Show_show(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](dictShow_0)))})))}
}

func Rebox_Main_1356436936_1386611502(in *Constructor_Data_Show_Show[[]gopurs_runtime.Value]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
}

func Rebox_Main_1953100407_1386611502(in *Constructor_Data_Show_Show[[]string]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2655323845_2269342371(in *Constructor_Main_Singleton[gopurs_runtime.Value, []gopurs_runtime.Value]) *Constructor_Main_Singleton[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_Singleton[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("singleton")
