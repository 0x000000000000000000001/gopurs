package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_One gopurs_runtime.Value
var once_Main_One sync.Once

func Get_Main_One() gopurs_runtime.Value {
	once_Main_One.Do(func() {
		cache_Main_One = gopurs_runtime.Value{Type: 9, IntVal: 2472542475, UnsafePtr: unsafe.Pointer((*Constructor_Main_More)(nil))}
	})
	return cache_Main_One
}

func Get_Main_More() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2472542475, UnsafePtr: unsafe.Pointer((&Constructor_Main_More{1, gopurs_runtime.CoerceToStruct[Constructor_Main_More](value0)}))}
	})
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Call_Main___gopurs_localrec_3(Call_Main___gopurs_localrec_1(10000.0, (*Constructor_Main_More)(nil)))))
	})
	return cache_Main_main
}

type Constructor_Main_One struct {
	Rc uint32
}

type Constructor_Main_More struct {
	Rc uint32
	V0 *Constructor_Main_More
}

func Call_Main___gopurs_localrec_1(v_1_loop float64, v1_2_loop *Constructor_Main_More) *Constructor_Main_More {
	var __slab_0 []Constructor_Main_More
	var __slab_idx_0 int
	__slab_cap_0 := 1
to_0_0_0:
	for {
		if false {
			continue to_0_0_0
		}
		var v_1 float64 = v_1_loop
		_ = v_1
		var v1_2 *Constructor_Main_More = v1_2_loop
		_ = v1_2
		var __t1 *Constructor_Main_More
		{
			if (v_1) == (0.0) {
				__t1 = v1_2
				goto end_branch_1
			}
		}
		{
			v_1_loop = (v_1) - (1.0)
			var __slab_ptr_0 *Constructor_Main_More
			if (__slab_idx_0) < (len(__slab_0)) {
				__slab_ptr_0 = &__slab_0[__slab_idx_0]
				__slab_idx_0++
			} else {
				if (__slab_cap_0) == (1) {
					__slab_ptr_0 = new(Constructor_Main_More)
					__slab_cap_0 = 4
				} else {
					__slab_0 = make([]Constructor_Main_More, __slab_cap_0)
					__slab_ptr_0 = &__slab_0[0]
					__slab_idx_0 = 1
					if __slab_cap_0 < 4096 {
						__slab_cap_0 <<= 1
					}
				}
			}
			__slab_ptr_0.Rc = 1
			__slab_ptr_0.V0 = v1_2
			v1_2_loop = __slab_ptr_0
			continue to_0_0_0
			__t1 = func() *Constructor_Main_More { panic("unreachable") }()
		}
	end_branch_1:
		return __t1
	}
}

func Call_Main___gopurs_localrec_3(v_2_loop *Constructor_Main_More) string {
from_1_2_2:
	for {
		if false {
			continue from_1_2_2
		}
		var v_2 *Constructor_Main_More = v_2_loop
		_ = v_2
		var __t3 string
		{
			if v_2 == nil {
				__t3 = "Done"
				goto end_branch_3
			}
		}
		{
			if v_2 != nil {
				v_2_loop = (v_2).V0
				continue from_1_2_2
				__t3 = func() string { panic("unreachable") }()
				goto end_branch_3
			}
		}
		{
			__t3 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_3:
		return __t3
	}
}
