package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Effect_Aff_Compat_pure gopurs_runtime.Value
var once_Effect_Aff_Compat_pure sync.Once

func Get_Effect_Aff_Compat_pure() gopurs_runtime.Value {
	once_Effect_Aff_Compat_pure.Do(func() {
		cache_Effect_Aff_Compat_pure = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1
	})
	return cache_Effect_Aff_Compat_pure
}

func Get_Effect_Aff_Compat_EffectFnCanceler() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Effect_Aff_Compat_EffectFnCanceler)
}

func Get_Effect_Aff_Compat_EffectFnAff() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Effect_Aff_Compat_EffectFnAff)
}

func Get_Effect_Aff_Compat_fromEffectFnAff() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Effect_Aff_Compat_fromEffectFnAff)
}

func Get_Effect_Aff_Compat_fromEffectFnAff__2688986814() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Effect_Aff_Compat_fromEffectFnAff__2688986814)
}

func Get_Effect_Aff_Compat_fromEffectFnAff__560502078() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Effect_Aff_Compat_fromEffectFnAff__560502078)
}

func Get_Effect_Aff_Compat_fromEffectFnAff__2546930558() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Effect_Aff_Compat_fromEffectFnAff__2546930558)
}

func Call_Effect_Aff_Compat_EffectFnCanceler(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Effect_Aff_Compat_EffectFnAff(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Effect_Aff_Compat_fromEffectFnAff(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Effect_Aff_makeAff(gopurs_runtime.Func(func(k_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_2_0 := gopurs_runtime.UncurriedApp2(v_0, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(gopurs_runtime.Apply(k_1, gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_2})}), gopurs_runtime.Value{})
			}), gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(gopurs_runtime.Apply(k_1, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_2})}), gopurs_runtime.Value{})
			}))
			return gopurs_runtime.Func(func(e_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return Call_Effect_Aff_makeAff__925755130(gopurs_runtime.Func(func(k2_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						__local_var_5_1 := gopurs_runtime.UncurriedApp3(__local_var_2_0, e_3, gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply(gopurs_runtime.Apply(k2_4, gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_5})}), gopurs_runtime.Value{})
						}), gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply(gopurs_runtime.Apply(k2_4, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_5})}), gopurs_runtime.Value{})
						}))
						_ = __local_var_5_1
						return gopurs_runtime.Apply(Get_Data_Function_const__107693560(), gopurs_runtime.Apply(Get_Effect_Aff__pure(), Get_Data_Unit_unit()))
					})
				}))
			})
		})
	}))
}

func Call_Effect_Aff_Compat_fromEffectFnAff__2688986814(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Effect_Aff_makeAff__1714332378(gopurs_runtime.Func(func(k_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_2_0 := gopurs_runtime.UncurriedApp2(v_0, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(gopurs_runtime.Apply(k_1, gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_2})}), gopurs_runtime.Value{})
			}), gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(gopurs_runtime.Apply(k_1, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_2})}), gopurs_runtime.Value{})
			}))
			return gopurs_runtime.Func(func(e_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return Call_Effect_Aff_makeAff__925755130(gopurs_runtime.Func(func(k2_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						__local_var_5_1 := gopurs_runtime.UncurriedApp3(__local_var_2_0, e_3, gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply(gopurs_runtime.Apply(k2_4, gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_5})}), gopurs_runtime.Value{})
						}), gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply(gopurs_runtime.Apply(k2_4, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_5})}), gopurs_runtime.Value{})
						}))
						_ = __local_var_5_1
						return gopurs_runtime.Apply(Get_Data_Function_const__107693560(), gopurs_runtime.Apply(Get_Effect_Aff__pure(), Get_Data_Unit_unit()))
					})
				}))
			})
		})
	}))
}

func Call_Effect_Aff_Compat_fromEffectFnAff__560502078(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Effect_Aff_makeAff__2246750170(gopurs_runtime.Func(func(k_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_2_0 := gopurs_runtime.UncurriedApp2(v_0, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(gopurs_runtime.Apply(k_1, gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_2})}), gopurs_runtime.Value{})
			}), gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(gopurs_runtime.Apply(k_1, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_2})}), gopurs_runtime.Value{})
			}))
			return gopurs_runtime.Func(func(e_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return Call_Effect_Aff_makeAff__925755130(gopurs_runtime.Func(func(k2_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						__local_var_5_1 := gopurs_runtime.UncurriedApp3(__local_var_2_0, e_3, gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply(gopurs_runtime.Apply(k2_4, gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_5})}), gopurs_runtime.Value{})
						}), gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply(gopurs_runtime.Apply(k2_4, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_5})}), gopurs_runtime.Value{})
						}))
						_ = __local_var_5_1
						return gopurs_runtime.Apply(Get_Data_Function_const__107693560(), gopurs_runtime.Apply(Get_Effect_Aff__pure(), Get_Data_Unit_unit()))
					})
				}))
			})
		})
	}))
}

func Call_Effect_Aff_Compat_fromEffectFnAff__2546930558(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Effect_Aff_makeAff__158558778(gopurs_runtime.Func(func(k_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_2_0 := gopurs_runtime.UncurriedApp2(v_0, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(gopurs_runtime.Apply(k_1, gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_2})}), gopurs_runtime.Value{})
			}), gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(gopurs_runtime.Apply(k_1, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_2})}), gopurs_runtime.Value{})
			}))
			return gopurs_runtime.Func(func(e_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return Call_Effect_Aff_makeAff__925755130(gopurs_runtime.Func(func(k2_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						__local_var_5_1 := gopurs_runtime.UncurriedApp3(__local_var_2_0, e_3, gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply(gopurs_runtime.Apply(k2_4, gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_5})}), gopurs_runtime.Value{})
						}), gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply(gopurs_runtime.Apply(k2_4, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_5})}), gopurs_runtime.Value{})
						}))
						_ = __local_var_5_1
						return gopurs_runtime.Apply(Get_Data_Function_const__107693560(), gopurs_runtime.Apply(Get_Effect_Aff__pure(), Get_Data_Unit_unit()))
					})
				}))
			})
		})
	}))
}
