package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Data_Maybe_identity1() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Data_Maybe_identity1)
}

var cache_Data_Maybe_Nothing gopurs_runtime.Value
var once_Data_Maybe_Nothing sync.Once

func Get_Data_Maybe_Nothing() gopurs_runtime.Value {
	once_Data_Maybe_Nothing.Do(func() {
		cache_Data_Maybe_Nothing = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))}
	})
	return cache_Data_Maybe_Nothing
}

func Get_Data_Maybe_Just() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Data_Maybe_maybe() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Maybe_maybe(v_0_box, v1_1_box, gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v2_2_box))
	})
}

func Get_Data_Maybe_maybe__565733802() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_unused_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Data_Maybe_maybe__565733802(v_0_box, v1_unused_1_box, Rebox_Data_Maybe_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v2_2_box)))
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Int(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()
	})
}

//go:noinline
func Get_Data_Maybe_maybe__2346346760() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_unused_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Data_Maybe_maybe__2346346760(v_0_box.StrVal(), func(boxedFn gopurs_runtime.Value) func(string) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(string) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 string) string {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Str(fnArg0)).StrVal()
			}
		}(v1_unused_1_box), Rebox_Data_Maybe_3094389156_742090555(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v2_2_box))))
	})
}

var cache_Data_Maybe_functorMaybe gopurs_runtime.Value
var once_Data_Maybe_functorMaybe sync.Once

func Get_Data_Maybe_functorMaybe() gopurs_runtime.Value {
	once_Data_Maybe_functorMaybe.Do(func() {
		cache_Data_Maybe_functorMaybe = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(Rebox_Data_Maybe_3689823567_2812149806((&Constructor_Data_Functor_Functor[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if v1_1.Type == 9 && v1_1.IntVal == 930809136 && v1_1.UnsafePtr != nil {
					__t0 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Apply(v_0, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v1_1.UnsafePtr).V0)})}
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}
		end_branch_0:
			return __t0
		})})))}
	})
	return cache_Data_Maybe_functorMaybe
}

func Get_Data_Maybe_fromMaybe() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Maybe_fromMaybe(a_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v2_1_box))
	})
}

func Get_Data_Maybe_fromMaybe__3233389617() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a_0_box gopurs_runtime.Value, v2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Data_Maybe_fromMaybe__3233389617(a_0_box.StrVal(), Rebox_Data_Maybe_3094389156_742090555(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v2_1_box))))
	})
}

func Get_Data_Maybe_fromJust() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar___unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Maybe_fromJust(_dollar___unused_0_box, gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v_1_box))
	})
}

type Constructor_Data_Maybe_Nothing[T_a any] struct {
	Rc uint32
}

type Constructor_Data_Maybe_Just[T_a any] struct {
	Rc uint32
	V0 T_a
}

func Call_Data_Maybe_identity1(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Data_Maybe_maybe(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value, v2_2 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) gopurs_runtime.Value {
	var __t0 gopurs_runtime.Value
	{
		if v2_2 == nil {
			__t0 = v_0
			goto end_branch_0
		}
	}
	{
		if v2_2 != nil {
			__t0 = gopurs_runtime.Apply(v1_1, (v2_2).V0)
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_0:
	return __t0
}

func Call_Data_Maybe_maybe__565733802(v_0 gopurs_runtime.Value, v1_unused_1 gopurs_runtime.Value, v2_2 *Constructor_Data_Maybe_Just[int64]) struct {
	V0 gopurs_runtime.Value
	V1 int64
	V2 bool
} {
	var __t0 struct {
		V0 gopurs_runtime.Value
		V1 int64
		V2 bool
	}
	{
		if v2_2 == nil {
			__t0 = func() struct {
				V0 gopurs_runtime.Value
				V1 int64
				V2 bool
			} { _v := v_0; if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
				return struct {
					V0 gopurs_runtime.Value
					V1 int64
					V2 bool
				}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0.IntVal, V2: true}
			}; return struct {
				V0 gopurs_runtime.Value
				V1 int64
				V2 bool
			}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: int64(0), V2: false} }()
			goto end_branch_0
		}
	}
	{
		if v2_2 != nil {
			__t0 = func() struct {
				V0 gopurs_runtime.Value
				V1 int64
				V2 bool
			} { _v := gopurs_runtime.Apply(Get_Foreign_pure(), gopurs_runtime.Int((v2_2).V0)); if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
				return struct {
					V0 gopurs_runtime.Value
					V1 int64
					V2 bool
				}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0.IntVal, V2: true}
			}; return struct {
				V0 gopurs_runtime.Value
				V1 int64
				V2 bool
			}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: int64(0), V2: false} }()
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[struct {
			V0 gopurs_runtime.Value
			V1 int64
			V2 bool
		}]("Failed pattern match")
	}
end_branch_0:
	return __t0
}

func Call_Data_Maybe_maybe__2346346760(v_0 string, v1_unused_1 func(string) string, v2_2 *Constructor_Data_Maybe_Just[string]) string {
	var __t0 string
	{
		if v2_2 == nil {
			__t0 = v_0
			goto end_branch_0
		}
	}
	{
		if v2_2 != nil {
			__t0 = (v2_2).V0
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[string]("Failed pattern match")
	}
end_branch_0:
	return __t0
}

func Call_Data_Maybe_fromMaybe(a_0 gopurs_runtime.Value, v2_1 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) gopurs_runtime.Value {
	var __t0 gopurs_runtime.Value
	{
		if v2_1 == nil {
			__t0 = a_0
			goto end_branch_0
		}
	}
	{
		if v2_1 != nil {
			__t0 = (v2_1).V0
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_0:
	return __t0
}

func Call_Data_Maybe_fromMaybe__3233389617(a_0 string, v2_1 *Constructor_Data_Maybe_Just[string]) string {
	var __t0 string
	{
		if v2_1 == nil {
			__t0 = a_0
			goto end_branch_0
		}
	}
	{
		if v2_1 != nil {
			__t0 = (v2_1).V0
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[string]("Failed pattern match")
	}
end_branch_0:
	return __t0
}

func Call_Data_Maybe_fromJust(_dollar___unused_0 gopurs_runtime.Value, v_1 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) gopurs_runtime.Value {
	var __t0 gopurs_runtime.Value
	{
		if v_1 != nil {
			__t0 = (v_1).V0
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_0:
	return __t0
}

func Rebox_Data_Maybe_3094389156_1170268447(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[int64]{}
	out.V0 = in.V0.IntVal
	return out
}

func Rebox_Data_Maybe_3094389156_742090555(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[string]{}
	out.V0 = in.V0.StrVal()
	return out
}

func Rebox_Data_Maybe_3689823567_2812149806(in *Constructor_Data_Functor_Functor[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]]) *Constructor_Data_Functor_Functor[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Functor_Functor[gopurs_runtime.Value])(unsafe.Pointer(in))
}
