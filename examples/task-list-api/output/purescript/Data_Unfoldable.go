package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type Constructor_Data_Unfoldable_Unfoldable[T_t any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f0055006e0066006f006c006400610062006c0065:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f0055006e0066006f006c006400610062006c0065005f0055006e0066006f006c006400610062006c0065
func init() {
	gopurs_runtime.RegisterValueDict(2670894170, "Constructor_Data_Unfoldable_Unfoldable", "Unfoldable10", "unfoldr")
}

func Get_Data_Unfoldable_unfoldrArrayImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Unfoldable_UnfoldrArrayImpl
}
