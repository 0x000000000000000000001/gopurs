package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Data_Either_Left() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Data_Either_Right() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

var cache_Data_Either_functorEither gopurs_runtime.Value
var once_Data_Either_functorEither sync.Once

func Get_Data_Either_functorEither() gopurs_runtime.Value {
	once_Data_Either_functorEither.Do(func() {
		cache_Data_Either_functorEither = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if m_1.Type == 9 && m_1.IntVal == 3711209382 {
					__t0 = m_1
					goto end_branch_0
				}
			}
			{
				if m_1.Type == 9 && m_1.IntVal == 2465973597 {
					__t0 = gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Apply(f_0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(m_1.UnsafePtr).V0)})}
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		})}))}
	})
	return cache_Data_Either_functorEither
}

func Get_Data_Either_either() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Data_Either_either)
}

func Get_Data_Either_either__878214054() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Data_Either_either__878214054(v_0_box, v1_1_box, v2_2_box)
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Int(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()
	})
}

func Get_Data_Either_isRight() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v2_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Data_Either_isRight(v2_0_box))
	})
}

var cache_Data_Either_applyEither gopurs_runtime.Value
var once_Data_Either_applyEither sync.Once

func Get_Data_Either_applyEither() gopurs_runtime.Value {
	once_Data_Either_applyEither.Do(func() {
		cache_Data_Either_applyEither = gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer((&Constructor_Control_Apply_Apply[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Either_functorEither()
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return Get_Data_Either_functorEither()
		}), gopurs_runtime.Func2(func(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t1 gopurs_runtime.Value
			{
				if v_0.Type == 9 && v_0.IntVal == 3711209382 {
					__t1 = v_0
					goto end_branch_1
				}
			}
			{
				if v_0.Type == 9 && v_0.IntVal == 2465973597 {
					var __t0 gopurs_runtime.Value
					{
						if v1_1.Type == 9 && v1_1.IntVal == 3711209382 {
							__t0 = v1_1
							goto end_branch_0
						}
					}
					{
						if v1_1.Type == 9 && v1_1.IntVal == 2465973597 {
							__t0 = gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Apply((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_1.UnsafePtr).V0)})}
							goto end_branch_0
						}
					}
					{
						__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
					}
				end_branch_0:
					__t1 = __t0
					goto end_branch_1
				}
			}
			{
				__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_1:
			return __t1
		})}))}
	})
	return cache_Data_Either_applyEither
}

var cache_Data_Either_bindEither gopurs_runtime.Value
var once_Data_Either_bindEither sync.Once

func Get_Data_Either_bindEither() gopurs_runtime.Value {
	once_Data_Either_bindEither.Do(func() {
		cache_Data_Either_bindEither = gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer((&Constructor_Control_Bind_Bind[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Either_applyEither()
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return Get_Data_Either_applyEither()
		}), gopurs_runtime.Func(func(v2_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t2 gopurs_runtime.Value
			{
				if v2_0.Type == 9 && v2_0.IntVal == 3711209382 {
					__local_var_1_0 := (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v2_0.UnsafePtr).V0
					_ = __local_var_1_0
					__t2 = gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: __local_var_1_0})}
					})
					goto end_branch_2
				}
			}
			{
				if v2_0.Type == 9 && v2_0.IntVal == 2465973597 {
					__local_var_1_1 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v2_0.UnsafePtr).V0
					__t2 = gopurs_runtime.Func(func(f_2 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply(f_2, __local_var_1_1)
					})
					goto end_branch_2
				}
			}
			{
				__t2 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_2:
			return __t2
		})}))}
	})
	return cache_Data_Either_bindEither
}

var cache_Data_Either_applicativeEither gopurs_runtime.Value
var once_Data_Either_applicativeEither sync.Once

func Get_Data_Either_applicativeEither() gopurs_runtime.Value {
	once_Data_Either_applicativeEither.Do(func() {
		cache_Data_Either_applicativeEither = gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer((&Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Either_applyEither()
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return Get_Data_Either_applyEither()
		}), Get_Data_Either_Right()}))}
	})
	return cache_Data_Either_applicativeEither
}

type Constructor_Data_Either_Left[T_a any, T_b any] struct {
	Rc uint32
	V0 T_a
}

type Constructor_Data_Either_Right[T_a any, T_b any] struct {
	Rc uint32
	V0 T_b
}

func Call_Data_Either_either(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
	var __t0 gopurs_runtime.Value
	{
		if v2_2.Type == 9 && v2_2.IntVal == 3711209382 {
			__t0 = gopurs_runtime.Apply(v_0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v2_2.UnsafePtr).V0)
			goto end_branch_0
		}
	}
	{
		if v2_2.Type == 9 && v2_2.IntVal == 2465973597 {
			__t0 = gopurs_runtime.Apply(v1_1, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v2_2.UnsafePtr).V0)
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_0:
	return __t0
}

func Call_Data_Either_either__878214054(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value, v2_2 gopurs_runtime.Value) struct {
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
		if v2_2.Type == 9 && v2_2.IntVal == 3711209382 {
			__t0 = func() struct {
				V0 gopurs_runtime.Value
				V1 int64
				V2 bool
			} { _v := gopurs_runtime.Apply(v_0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v2_2.UnsafePtr).V0); if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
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
		if v2_2.Type == 9 && v2_2.IntVal == 2465973597 {
			__t0 = func() struct {
				V0 gopurs_runtime.Value
				V1 int64
				V2 bool
			} { _v := gopurs_runtime.Apply(v1_1, gopurs_runtime.Float((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v2_2.UnsafePtr).V0.FloatVal())); if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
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

func Call_Data_Either_isRight(v2_0 gopurs_runtime.Value) bool {
	var __t0 bool
	{
		if v2_0.Type == 9 && v2_0.IntVal == 3711209382 {
			__t0 = false
			goto end_branch_0
		}
	}
	{
		if v2_0.Type == 9 && v2_0.IntVal == 2465973597 {
			__t0 = true
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[bool]("Failed pattern match")
	}
end_branch_0:
	return __t0
}
