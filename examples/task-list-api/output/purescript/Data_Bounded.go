package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type Constructor_Data_Bounded_BoundedRecord[T_rowlist any, T_row any, T_subrow any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f0042006f0075006e006400650064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f0042006f0075006e006400650064005f0042006f0075006e006400650064005200650063006f00720064
func init() {
	gopurs_runtime.RegisterValueDict(4260658871, "Constructor_Data_Bounded_BoundedRecord", "OrdRecord0", "bottomRecord", "topRecord")
}

type Constructor_Data_Bounded_Bounded[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 T_a
	V2 T_a
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f0042006f0075006e006400650064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f0042006f0075006e006400650064005f0042006f0075006e006400650064
func init() {
	gopurs_runtime.RegisterValueDict(3510799738, "Constructor_Data_Bounded_Bounded", "Ord0", "bottom", "top")
}

func Get_Data_Bounded_bottomChar() gopurs_runtime.Value {
	return _Gopurs_Data_Bounded_BottomChar
}

func Get_Data_Bounded_bottomInt() gopurs_runtime.Value {
	return _Gopurs_Data_Bounded_BottomInt
}

func Get_Data_Bounded_bottomNumber() gopurs_runtime.Value {
	return _Gopurs_Data_Bounded_BottomNumber
}

func Get_Data_Bounded_topChar() gopurs_runtime.Value {
	return _Gopurs_Data_Bounded_TopChar
}

func Get_Data_Bounded_topInt() gopurs_runtime.Value {
	return _Gopurs_Data_Bounded_TopInt
}

func Get_Data_Bounded_topNumber() gopurs_runtime.Value {
	return _Gopurs_Data_Bounded_TopNumber
}
