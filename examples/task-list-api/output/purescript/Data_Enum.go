package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type Constructor_Data_Enum_Enum[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f0045006e0075006d:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f0045006e0075006d005f0045006e0075006d
func init() {
	gopurs_runtime.RegisterValueDict(4075786298, "Constructor_Data_Enum_Enum", "Ord0", "pred", "succ")
}

type Constructor_Data_Enum_BoundedEnum[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 int64
	V3 gopurs_runtime.Value
	V4 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f0045006e0075006d:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f0045006e0075006d005f0042006f0075006e0064006500640045006e0075006d
func init() {
	gopurs_runtime.StructGetters[287434377] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Data_Enum_BoundedEnum[gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "Bounded0":
			return c.V0
		case "Enum1":
			return c.V1
		case "cardinality":
			return gopurs_runtime.Int(c.V2)
		case "fromEnum":
			return c.V3
		case "toEnum":
			return c.V4
		default:
			panic("Key not found in dictionary Constructor_Data_Enum_BoundedEnum: " + key)
		}
	}
}

func Get_Data_Enum_fromCharCode() gopurs_runtime.Value {
	return _Gopurs_Data_Enum_FromCharCode
}

func Get_Data_Enum_toCharCode() gopurs_runtime.Value {
	return _Gopurs_Data_Enum_ToCharCode
}
