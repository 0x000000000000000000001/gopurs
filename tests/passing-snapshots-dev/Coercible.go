package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_NTString1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_NTString1(x_0_box.StrVal()))
	})
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

type Constructor_Main_RoleNotReserved[T_role any] struct {
	Rc uint32
	V0 T_role
}

type Constructor_Main_Rec3[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Rec2[T_a any, T_b any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Rec1[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_RankN4[T_z any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_RankN3[T_c any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_RankN2[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Phantom[T_a any] struct {
	Rc uint32
}

type Constructor_Main_MyMap[T_k any, T_v any] struct {
	Rc uint32
	V0 T_k
	V1 T_v
}

type Constructor_Main_MutuallyRecursiveRepresentational1[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 gopurs_runtime.Value
}

type Constructor_Main_MutuallyRecursiveRepresentational2[T_a any] struct {
	Rc uint32
	V0 *Constructor_Main_MutuallyRecursiveRepresentational1[gopurs_runtime.Value]
}

type Constructor_Main_MutuallyRecursivePhantom1[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_MutuallyRecursivePhantom2[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_D[T_a any, T_b any] struct {
	Rc uint32
	V0 T_a
}

type Constructor_Main_Constrained2[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 gopurs_runtime.Value
}

type Constructor_Main_Constrained1[T_a any, T_b any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Arr1[T_a any, T_b any] struct {
	Rc uint32
	V0 []gopurs_runtime.Value
	V1 []gopurs_runtime.Value
}

type Constructor_Main_Unary[T_a any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0055006e006100720079
func init() {
	gopurs_runtime.RegisterValueDict(2271101711, "Constructor_Main_Unary")
}

func Call_Main_NTString1(x_0 string) string {
	return x_0
}
