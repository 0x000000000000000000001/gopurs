package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type Constructor_Data_Eq_EqRecord[T_rowlist any, T_row any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00450071:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00450071005f00450071005200650063006f00720064
func init() {
	gopurs_runtime.RegisterValueDict(1311326743, "Constructor_Data_Eq_EqRecord", "eqRecord")
}

type Constructor_Data_Eq_Eq[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00450071:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00450071005f00450071
func init() {
	gopurs_runtime.RegisterValueDict(1012063514, "Constructor_Data_Eq_Eq", "eq")
}

type Constructor_Data_Eq_Eq1[T_f any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00450071:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00450071005f004500710031
func init() {
	gopurs_runtime.RegisterValueDict(1715248107, "Constructor_Data_Eq_Eq1", "eq1")
}

func Get_Data_Eq_eqArrayImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Eq_EqArrayImpl
}

func Get_Data_Eq_eqBooleanImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Eq_EqBooleanImpl
}

func Get_Data_Eq_eqCharImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Eq_EqCharImpl
}

func Get_Data_Eq_eqIntImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Eq_EqIntImpl
}

func Get_Data_Eq_eqNumberImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Eq_EqNumberImpl
}

func Get_Data_Eq_eqStringImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Eq_EqStringImpl
}
