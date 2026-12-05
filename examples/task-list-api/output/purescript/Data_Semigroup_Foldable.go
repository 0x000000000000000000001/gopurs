package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type Constructor_Data_Semigroup_Foldable_FoldRight1[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 T_a
}

type Constructor_Data_Semigroup_Foldable_Foldable1[T_t any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
	V3 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00530065006d006900670072006f00750070005f0046006f006c006400610062006c0065:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00530065006d006900670072006f00750070005f0046006f006c006400610062006c0065005f0046006f006c006400610062006c00650031
func init() {
	gopurs_runtime.RegisterValueDict(2465059545, "Constructor_Data_Semigroup_Foldable_Foldable1", "Foldable0", "foldMap1", "foldl1", "foldr1")
}
