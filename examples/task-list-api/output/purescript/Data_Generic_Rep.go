package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type Constructor_Data_Generic_Rep_Inl[T_a any, T_b any] struct {
	Rc uint32
	V0 T_a
}

type Constructor_Data_Generic_Rep_Inr[T_a any, T_b any] struct {
	Rc uint32
	V0 T_b
}

type Constructor_Data_Generic_Rep_Product[T_a any, T_b any] struct {
	Rc uint32
	V0 T_a
	V1 T_b
}

type Constructor_Data_Generic_Rep_NoArguments struct {
	Rc uint32
}

type Constructor_Data_Generic_Rep_Generic[T_a any, T_rep any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00470065006e0065007200690063005f005200650070:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00470065006e0065007200690063005f005200650070005f00470065006e0065007200690063
func init() {
	gopurs_runtime.RegisterValueDict(1921946594, "Constructor_Data_Generic_Rep_Generic", "from", "to")
}
