package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type Constructor_Data_Ord_OrdRecord[T_rowlist any, T_row any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f004f00720064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f004f00720064005f004f00720064005200650063006f00720064
func init() {
	gopurs_runtime.RegisterValueDict(4162894775, "Constructor_Data_Ord_OrdRecord", "EqRecord0", "compareRecord")
}

type Constructor_Data_Ord_Ord[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f004f00720064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f004f00720064005f004f00720064
func init() {
	gopurs_runtime.RegisterValueDict(1435789946, "Constructor_Data_Ord_Ord", "Eq0", "compare")
}

type Constructor_Data_Ord_Ord1[T_f any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f004f00720064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f004f00720064005f004f007200640031
func init() {
	gopurs_runtime.RegisterValueDict(1632188299, "Constructor_Data_Ord_Ord1", "Eq10", "compare1")
}

func Get_Data_Ord_ordArrayImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Ord_OrdArrayImpl
}

func Get_Data_Ord_ordBooleanImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Ord_OrdBooleanImpl
}

func Get_Data_Ord_ordCharImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Ord_OrdCharImpl
}

func Get_Data_Ord_ordIntImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Ord_OrdIntImpl
}

func Get_Data_Ord_ordNumberImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Ord_OrdNumberImpl
}

func Get_Data_Ord_ordStringImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Ord_OrdStringImpl
}
