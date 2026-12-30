package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

//go:noinline
func Get_Main_Stream() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1020906690, UnsafePtr: unsafe.Pointer((&Constructor_Main_Stream[gopurs_runtime.Value]{1, value0, value1}))}
		})
	})
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = func() gopurs_runtime.Value {
			var dones_0_0_0 *Constructor_Main_Stream[string]
			_ = dones_0_0_0
			var dones_0_0_0_cell **Constructor_Main_Stream[string]
			_ = dones_0_0_0_cell
			// FALLBACK TCO: isLoop=false len=1
			dones_0_0_0 = (&Constructor_Main_Stream[string]{1, "Done", gopurs_runtime.Func(func(_unused2_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 1020906690, UnsafePtr: unsafe.Pointer(Rebox_Main_759323721_356935894((*dones_0_0_0_cell)))}
			})})
			dones_0_0_0_cell = &dones_0_0_0
			return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str((dones_0_0_0).V0))
		}()
	})
	return cache_Main_main
}

type Constructor_Main_Stream[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 gopurs_runtime.Value
}

type Constructor_Main_IsStream[T_el any, T_s any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0049007300530074007200650061006d
func init() {
	gopurs_runtime.RegisterValueDict(668736856, "Constructor_Main_IsStream", "cons", "uncons")
}

func Rebox_Main_759323721_356935894(in *Constructor_Main_Stream[string]) *Constructor_Main_Stream[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Stream[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Str(in.V0)
	out.V1 = in.V1
	return out
}
