package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type Constructor_Data_FoldableWithIndex_FoldableWithIndex[T_i any, T_f any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
	V3 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f0046006f006c006400610062006c006500570069007400680049006e006400650078:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f0046006f006c006400610062006c006500570069007400680049006e006400650078005f0046006f006c006400610062006c006500570069007400680049006e006400650078
func init() {
	gopurs_runtime.RegisterValueDict(74250362, "Constructor_Data_FoldableWithIndex_FoldableWithIndex", "Foldable0", "foldMapWithIndex", "foldlWithIndex", "foldrWithIndex")
}

func Get_Data_FoldableWithIndex_foldlWithIndexImpl() gopurs_runtime.Value {
	return _Gopurs_Data_FoldableWithIndex_FoldlWithIndexImpl
}

func Get_Data_FoldableWithIndex_foldrWithIndexImpl() gopurs_runtime.Value {
	return _Gopurs_Data_FoldableWithIndex_FoldrWithIndexImpl
}
