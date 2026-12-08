package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_2414624167 = struct {
	P_priority uint32
}

type GRec_Main_4106090606 = struct {
	P_actual   bool
	P_expected bool
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2127306453()
}

var cache_Main_Fast gopurs_runtime.Value
var once_Main_Fast sync.Once

func Get_Main_Fast() gopurs_runtime.Value {
	once_Main_Fast.Do(func() {
		cache_Main_Fast = gopurs_runtime.Value{Type: 9, IntVal: int64(4067170750), UnsafePtr: nil}
	})
	return cache_Main_Fast
}

var cache_Main_Safe gopurs_runtime.Value
var once_Main_Safe sync.Once

func Get_Main_Safe() gopurs_runtime.Value {
	once_Main_Safe.Do(func() {
		cache_Main_Safe = gopurs_runtime.Value{Type: 9, IntVal: int64(1097047119), UnsafePtr: nil}
	})
	return cache_Main_Safe
}

func Get_Main_Protected_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2242194644, UnsafePtr: unsafe.Pointer(Call_Main_Protected_dollar_Dict(func() struct {
			P_priority uint32
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_priority uint32
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "priority" {
					clone.P_priority = uint32(recordProjection_data.V0.IntVal)
					return clone
				}
			}
			clone.P_priority = uint32(gopurs_runtime.RecordGet(orig, "priority").IntVal)
			return clone
		}()))}
	})
}

func Get_Main_Protected_dollar_Dict__3961917678() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2242194644, UnsafePtr: unsafe.Pointer(Rebox_Main_3555759771_48729792(Call_Main_Protected_dollar_Dict__3961917678(func() struct {
			P_priority uint32
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_priority uint32
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "priority" {
					clone.P_priority = uint32(recordProjection_data.V0.IntVal)
					return clone
				}
			}
			clone.P_priority = uint32(gopurs_runtime.RecordGet(orig, "priority").IntVal)
			return clone
		}())))}
	})
}

func Get_Main_Protected_dollar_Dict__62804680() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2242194644, UnsafePtr: unsafe.Pointer(Rebox_Main_2202314751_48729792(Call_Main_Protected_dollar_Dict__62804680(func() struct {
			P_priority uint32
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_priority uint32
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "priority" {
					clone.P_priority = uint32(recordProjection_data.V0.IntVal)
					return clone
				}
			}
			clone.P_priority = uint32(gopurs_runtime.RecordGet(orig, "priority").IntVal)
			return clone
		}())))}
	})
}

func Call_Main_eqPriority___eq(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) bool {
	{
		var __t_tag_3 uint32 = uint32(x_0.IntVal)
		_ = __t_tag_3
		if uint32(__t_tag_3) == 4067170750 {
			var __t_tag_4 uint32 = uint32(y_1.IntVal)
			_ = __t_tag_4
			return (uint32(__t_tag_4) == 4067170750)
		}
	}
	{
		var __t_tag_0 uint32 = uint32(x_0.IntVal)
		_ = __t_tag_0
		var __t_and_2 bool = false
		if uint32(__t_tag_0) == 1097047119 {
			var __t_tag_1 uint32 = uint32(y_1.IntVal)
			_ = __t_tag_1
			__t_and_2 = (uint32(__t_tag_1) == 1097047119)
		}
		return __t_and_2
	}
}

var cache_Main_eqPriority gopurs_runtime.Value
var once_Main_eqPriority sync.Once

func Get_Main_eqPriority() gopurs_runtime.Value {
	once_Main_eqPriority.Do(func() {
		cache_Main_eqPriority = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqPriority___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqPriority
}

func Get_Main_eq() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, y_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_eq(uint32(x_0_box.IntVal), uint32(y_1_box.IntVal)))
	})
}

var cache_Main_protectedString gopurs_runtime.Value
var once_Main_protectedString sync.Once

func Get_Main_protectedString() gopurs_runtime.Value {
	once_Main_protectedString.Do(func() {
		cache_Main_protectedString = gopurs_runtime.Value{Type: 9, IntVal: 2242194644, UnsafePtr: unsafe.Pointer(Rebox_Main_2202314751_48729792((&Constructor_Main_Protected[string]{1, uint32(4067170750)})))}
	})
	return cache_Main_protectedString
}

var cache_Main_protectedInt gopurs_runtime.Value
var once_Main_protectedInt sync.Once

func Get_Main_protectedInt() gopurs_runtime.Value {
	once_Main_protectedInt.Do(func() {
		cache_Main_protectedInt = gopurs_runtime.Value{Type: 9, IntVal: 2242194644, UnsafePtr: unsafe.Pointer(Rebox_Main_3555759771_48729792((&Constructor_Main_Protected[int64]{1, uint32(1097047119)})))}
	})
	return cache_Main_protectedInt
}

func Get_Main_priority() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_priority)
}

func Get_Main_isSafe() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_isSafe)
}

var cache_Main_isSafe__3480060501 gopurs_runtime.Value
var once_Main_isSafe__3480060501 sync.Once

func Get_Main_isSafe__3480060501() gopurs_runtime.Value {
	once_Main_isSafe__3480060501.Do(func() {
		cache_Main_isSafe__3480060501 = func() gopurs_runtime.Value {
			var __t_tag_0 uint32 = uint32(Call_Main_priority(gopurs_runtime.Value{Type: 9, IntVal: 2242194644, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Main_Protected[gopurs_runtime.Value]](Get_Main_protectedInt()))}).IntVal)
			_ = __t_tag_0
			return gopurs_runtime.Bool((uint32(__t_tag_0) == 1097047119))
		}()
	})
	return cache_Main_isSafe__3480060501
}

var cache_Main_isSafe__4226065267 gopurs_runtime.Value
var once_Main_isSafe__4226065267 sync.Once

func Get_Main_isSafe__4226065267() gopurs_runtime.Value {
	once_Main_isSafe__4226065267.Do(func() {
		cache_Main_isSafe__4226065267 = func() gopurs_runtime.Value {
			var __t_tag_0 uint32 = uint32(Call_Main_priority(gopurs_runtime.Value{Type: 9, IntVal: 2242194644, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Main_Protected[gopurs_runtime.Value]](Get_Main_protectedString()))}).IntVal)
			_ = __t_tag_0
			return gopurs_runtime.Bool((uint32(__t_tag_0) == 1097047119))
		}()
	})
	return cache_Main_isSafe__4226065267
}

var cache_Main_isSafe1 gopurs_runtime.Value
var once_Main_isSafe1 sync.Once

func Get_Main_isSafe1() gopurs_runtime.Value {
	once_Main_isSafe1.Do(func() {
		cache_Main_isSafe1 = gopurs_runtime.Bool((Call_Main_isSafe(gopurs_runtime.Value{Type: 9, IntVal: 2242194644, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Main_Protected[gopurs_runtime.Value]](Get_Main_protectedString()))}).IntVal) != (0))
	})
	return cache_Main_isSafe1
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_0_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(Call_Main_isSafe(gopurs_runtime.Value{Type: 9, IntVal: 2242194644, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Main_Protected[gopurs_runtime.Value]](Get_Main_protectedInt()))}).IntVal) != (0), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_0_0
		_dollar___unused_1_1 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(Call_Main_isSafe(gopurs_runtime.Value{Type: 9, IntVal: 2242194644, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Main_Protected[gopurs_runtime.Value]](Get_Main_protectedString()))}).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_Fast struct {
	Rc uint32
}

type Constructor_Main_Safe struct {
	Rc uint32
}

type Constructor_Main_Protected[T_a any] struct {
	Rc uint32
	V0 uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00500072006f007400650063007400650064
func init() {
	gopurs_runtime.StructGetters[2242194644] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Main_Protected[gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "priority":
			return gopurs_runtime.Value{Type: 9, IntVal: int64(c.V0)}
		default:
			panic("Key not found in dictionary Constructor_Main_Protected: " + key)
		}
	}
}

func Call_Main_Protected_dollar_Dict(x_0 GRec_Main_2414624167) *Constructor_Main_Protected[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Protected[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Value{Type: 9, IntVal: int64(orig.P_priority), UnsafePtr: nil})
	}())
}

func Call_Main_Protected_dollar_Dict__3961917678(x_0 GRec_Main_2414624167) *Constructor_Main_Protected[int64] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Protected[int64]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Value{Type: 9, IntVal: int64(orig.P_priority), UnsafePtr: nil})
	}())
}

func Call_Main_Protected_dollar_Dict__62804680(x_0 GRec_Main_2414624167) *Constructor_Main_Protected[string] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Protected[string]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Value{Type: 9, IntVal: int64(orig.P_priority), UnsafePtr: nil})
	}())
}

func Call_Main_eq(x_0 uint32, y_1 uint32) bool {
	{
		if x_0 == 4067170750 {
			return (y_1 == 4067170750)
		}
	}
	{
		return (x_0 == 1097047119) && (y_1 == 1097047119)
	}
}

func Call_Main_priority(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "priority")
}

func Call_Main_isSafe(dictProtected_0 gopurs_runtime.Value) gopurs_runtime.Value {
	var __t_tag_0 uint32 = uint32(Call_Main_priority(dictProtected_0).IntVal)
	_ = __t_tag_0
	return gopurs_runtime.Bool((uint32(__t_tag_0) == 1097047119))
}

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func Rebox_Main_2202314751_48729792(in *Constructor_Main_Protected[string]) *Constructor_Main_Protected[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_Protected[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3555759771_48729792(in *Constructor_Main_Protected[int64]) *Constructor_Main_Protected[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_Protected[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_48729792_2202314751(in *Constructor_Main_Protected[gopurs_runtime.Value]) *Constructor_Main_Protected[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_Protected[string])(unsafe.Pointer(in))
}

func Rebox_Main_48729792_3555759771(in *Constructor_Main_Protected[gopurs_runtime.Value]) *Constructor_Main_Protected[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_Protected[int64])(unsafe.Pointer(in))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("priority")
