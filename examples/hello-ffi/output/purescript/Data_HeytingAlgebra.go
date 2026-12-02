package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type Constructor_Data_HeytingAlgebra_HeytingAlgebraRecord[T_rowlist any, T_row any, T_subrow any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
	V3 gopurs_runtime.Value
	V4 gopurs_runtime.Value
	V5 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00480065007900740069006e00670041006c00670065006200720061:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00480065007900740069006e00670041006c00670065006200720061005f00480065007900740069006e00670041006c00670065006200720061005200650063006f00720064
func init() {
	gopurs_runtime.RegisterValueDict(3558753879, "Constructor_Data_HeytingAlgebra_HeytingAlgebraRecord", "conjRecord", "disjRecord", "ffRecord", "impliesRecord", "notRecord", "ttRecord")
}

type Constructor_Data_HeytingAlgebra_HeytingAlgebra[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 T_a
	V3 gopurs_runtime.Value
	V4 gopurs_runtime.Value
	V5 T_a
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00480065007900740069006e00670041006c00670065006200720061:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00480065007900740069006e00670041006c00670065006200720061005f00480065007900740069006e00670041006c00670065006200720061
func init() {
	gopurs_runtime.RegisterValueDict(926771738, "Constructor_Data_HeytingAlgebra_HeytingAlgebra", "conj", "disj", "ff", "implies", "not", "tt")
}

func Get_Data_HeytingAlgebra_boolConj() gopurs_runtime.Value {
	return _Gopurs_Data_HeytingAlgebra_BoolConj
}

func Get_Data_HeytingAlgebra_boolDisj() gopurs_runtime.Value {
	return _Gopurs_Data_HeytingAlgebra_BoolDisj
}

func Get_Data_HeytingAlgebra_boolNot() gopurs_runtime.Value {
	return _Gopurs_Data_HeytingAlgebra_BoolNot
}
