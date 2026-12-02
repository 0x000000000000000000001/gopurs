package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type Constructor_Data_Monoid_MonoidRecord[T_rowlist any, T_row any, T_subrow any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f004d006f006e006f00690064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f004d006f006e006f00690064005f004d006f006e006f00690064005200650063006f00720064
func init() {
	gopurs_runtime.RegisterValueDict(2415148183, "Constructor_Data_Monoid_MonoidRecord", "SemigroupRecord0", "memptyRecord")
}

type Constructor_Data_Monoid_Monoid[T_m any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 T_m
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f004d006f006e006f00690064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f004d006f006e006f00690064005f004d006f006e006f00690064
func init() {
	gopurs_runtime.RegisterValueDict(1722653594, "Constructor_Data_Monoid_Monoid", "Semigroup0", "mempty")
}
