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
		cache_Main_main = func() gopurs_runtime.Value {
			var __loop_res_4 string
			{
				var _dollar_clause0_2_loop *Constructor_Main_More = Call_Main___gopurs_localrec_1(10000.0, (*Constructor_Main_More)(nil))
				_ = _dollar_clause0_2_loop
			from_1_2_2:
				for {
					if false {
						continue from_1_2_2
					}
					var _dollar_clause0_2 *Constructor_Main_More = _dollar_clause0_2_loop
					_ = _dollar_clause0_2
					var __t3 string
					if _dollar_clause0_2 == nil {
						__t3 = "Done"
					} else {
						_dollar_clause0_2_loop = (_dollar_clause0_2).V0
						continue from_1_2_2
					}
					__loop_res_4 = __t3
					goto __loop_done_4
				}
			}
		__loop_done_4:
			;
			return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(__loop_res_4))
		}()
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

func Call_Main___gopurs_localrec_1(_dollar_clause0_1_loop float64, _dollar_clause1_2_loop *Constructor_Main_More) *Constructor_Main_More {
	var __slab_0 []Constructor_Main_More
	var __slab_idx_0 int
	__slab_cap_0 := 1
to_0_0_0:
	for {
		if false {
			continue to_0_0_0
		}
		var _dollar_clause0_1 float64 = _dollar_clause0_1_loop
		_ = _dollar_clause0_1
		var _dollar_clause1_2 *Constructor_Main_More = _dollar_clause1_2_loop
		_ = _dollar_clause1_2
		{
			if (_dollar_clause0_1) == (0.0) {
				return _dollar_clause1_2
			}
		}
		{
			_dollar_clause0_1_loop = (_dollar_clause0_1) - (1.0)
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
			__slab_ptr_0.V0 = _dollar_clause1_2
			_dollar_clause1_2_loop = __slab_ptr_0
			continue to_0_0_0
		}
	}
}
