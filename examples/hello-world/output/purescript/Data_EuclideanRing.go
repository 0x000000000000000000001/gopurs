package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type Constructor_Data_EuclideanRing_EuclideanRing[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
	V3 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f004500750063006c0069006400650061006e00520069006e0067:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f004500750063006c0069006400650061006e00520069006e0067005f004500750063006c0069006400650061006e00520069006e0067
func init() {
	gopurs_runtime.RegisterValueDict(3214993658, "Constructor_Data_EuclideanRing_EuclideanRing", "CommutativeRing0", "degree", "div", "mod")
}

func Get_Data_EuclideanRing_intDegree() gopurs_runtime.Value {
	return _Gopurs_Data_EuclideanRing_IntDegree
}

func Get_Data_EuclideanRing_intDiv() gopurs_runtime.Value {
	return _Gopurs_Data_EuclideanRing_IntDiv
}

func Get_Data_EuclideanRing_intMod() gopurs_runtime.Value {
	return _Gopurs_Data_EuclideanRing_IntMod
}

func Get_Data_EuclideanRing_numDiv() gopurs_runtime.Value {
	return _Gopurs_Data_EuclideanRing_NumDiv
}
