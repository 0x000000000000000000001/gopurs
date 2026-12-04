package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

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

var cache_Main_showY gopurs_runtime.Value
var once_Main_showY sync.Once

func Get_Main_showY() gopurs_runtime.Value {
	once_Main_showY.Do(func() {
		cache_Main_showY = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})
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
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()), gopurs_runtime.StrWithCodeUnits("test", 4))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showY()), gopurs_runtime.Apply(gopurs_runtime.RecordGet(Get_Main_singletonY(), "singleton"), gopurs_runtime.StrWithCodeUnits("test", 4))), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		arrayIntrinsic_arg_4 := Get_Data_Show_showIntImpl()
		_ = arrayIntrinsic_arg_4
		arrayIntrinsic_arg_5 := []int64{int64(1), int64(2), int64(3)}
		_ = arrayIntrinsic_arg_5
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Main_showMyArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), gopurs_runtime.StringArray(gopurs_runtime.UnboxStringArray(gopurs_runtime.StringArray(func() []string {
			arr_val_arrayMap5 := arrayIntrinsic_arg_5
			_ = arr_val_arrayMap5
			arr_go_arrayMap5 := arr_val_arrayMap5
			_ = arr_go_arrayMap5
			res_go_arrayMap5 := make([]string, len(arr_go_arrayMap5))
			for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
				res_go_arrayMap5[i_arrayMap5] = Data_Show_ShowIntImpl(v_arrayMap5)
			}
			return res_go_arrayMap5
		}())))), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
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

func Call_Main_X(x_0 string) string {
	return x_0
}

func Call_Main_MyArray(x_0 []gopurs_runtime.Value) []gopurs_runtime.Value {
	return x_0
}

func Call_Main_singleton(dict_0 *Constructor_Main_Singleton[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Main_showMyArray(dictShow_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Data_Show_showArray(dictShow_0)
}

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_1953100407(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[[]string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[[]string])(unsafe.Pointer(in))
}

func Rebox_Main_2655323845_2269342371(in *Constructor_Main_Singleton[gopurs_runtime.Value, []gopurs_runtime.Value]) *Constructor_Main_Singleton[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_Singleton[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}
