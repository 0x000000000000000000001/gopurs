package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type Constructor_Control_Monad_Rec_Class_Loop[T_a any, T_b any] struct {
	Rc uint32
	V0 T_a
}

type Constructor_Control_Monad_Rec_Class_Done[T_a any, T_b any] struct {
	Rc uint32
	V0 T_b
}

type Constructor_Control_Monad_Rec_Class_MonadRec[T_m any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f004d006f006e00610064005f005200650063005f0043006c006100730073:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f004d006f006e00610064005f005200650063005f0043006c006100730073005f004d006f006e00610064005200650063
func init() {
	gopurs_runtime.RegisterValueDict(3709389635, "Constructor_Control_Monad_Rec_Class_MonadRec", "Monad0", "tailRecM")
}
