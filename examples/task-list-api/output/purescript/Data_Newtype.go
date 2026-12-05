package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Data_Newtype_coerce1 gopurs_runtime.Value
var once_Data_Newtype_coerce1 sync.Once

func Get_Data_Newtype_coerce1() gopurs_runtime.Value {
	once_Data_Newtype_coerce1.Do(func() {
		cache_Data_Newtype_coerce1 = Call_Safe_Coerce_coerce(gopurs_runtime.Value{})
	})
	return cache_Data_Newtype_coerce1
}

func Get_Data_Newtype_unwrap() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar___unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Newtype_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](_dollar___unused_0_box))
	})
}

type Constructor_Data_Newtype_Newtype[T_t any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f004e006500770074007900700065:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f004e006500770074007900700065005f004e006500770074007900700065
func init() {
	gopurs_runtime.RegisterValueDict(3322196858, "Constructor_Data_Newtype_Newtype", "Coercible0")
}

func Call_Data_Newtype_unwrap(_dollar___unused_0 *Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return Call_Safe_Coerce_coerce(gopurs_runtime.Value{})
}
