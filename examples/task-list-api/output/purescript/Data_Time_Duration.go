package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type Constructor_Data_Time_Duration_Duration[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00540069006d0065005f004400750072006100740069006f006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00540069006d0065005f004400750072006100740069006f006e005f004400750072006100740069006f006e
func init() {
	gopurs_runtime.RegisterValueDict(487663984, "Constructor_Data_Time_Duration_Duration", "fromDuration", "toDuration")
}
