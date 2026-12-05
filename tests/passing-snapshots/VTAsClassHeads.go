package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_2081719833 = struct {
	P_multiWithFDs int64
}

type GRec_Main_2247459898 = struct {
	P_multiNoFds int64
}

type GRec_Main_2455582796 = struct {
	P_Superclass0  gopurs_runtime.Value
	P_mainClassInt int64
}

type GRec_Main_2904622015 = struct {
	P_multiWithBidiFDs int64
}

type GRec_Main_4017307400 = struct {
	P_singleton string
}

func Get_Main_Superclass_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3942833201, UnsafePtr: unsafe.Pointer(Call_Main_Superclass_dollar_Dict(func() struct {
			P_superClassValue gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_superClassValue gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "superClassValue" {
					clone.P_superClassValue = recordProjection_data.V0
					return clone
				}
			}
			clone.P_superClassValue = gopurs_runtime.RecordGet(orig, "superClassValue")
			return clone
		}()))}
	})
}

func Get_Main_Superclass_dollar_Dict__1000886470() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3942833201, UnsafePtr: unsafe.Pointer(Rebox_Main_1743531624_470725445(Call_Main_Superclass_dollar_Dict__1000886470(func() struct {
			P_superClassValue uint32
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_superClassValue uint32
			}{}
			clone.P_superClassValue = uint32(gopurs_runtime.RecordGet(orig, "superClassValue").IntVal)
			return clone
		}())))}
	})
}

func Get_Main_Singleton_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3773262993, UnsafePtr: unsafe.Pointer(Call_Main_Singleton_dollar_Dict(func() struct {
			P_singleton string
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_singleton string
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "singleton" {
					clone.P_singleton = recordProjection_data.V0.StrVal()
					return clone
				}
			}
			clone.P_singleton = gopurs_runtime.RecordGet(orig, "singleton").StrVal()
			return clone
		}()))}
	})
}

func Get_Main_Singleton_dollar_Dict__2782663051() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3773262993, UnsafePtr: unsafe.Pointer(Rebox_Main_3423874878_825457317(Call_Main_Singleton_dollar_Dict__2782663051(func() struct {
			P_singleton string
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_singleton string
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "singleton" {
					clone.P_singleton = recordProjection_data.V0.StrVal()
					return clone
				}
			}
			clone.P_singleton = gopurs_runtime.RecordGet(orig, "singleton").StrVal()
			return clone
		}())))}
	})
}

func Get_Main_Singleton_dollar_Dict__2090617069() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3773262993, UnsafePtr: unsafe.Pointer(Rebox_Main_1773804058_825457317(Call_Main_Singleton_dollar_Dict__2090617069(func() struct {
			P_singleton string
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_singleton string
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "singleton" {
					clone.P_singleton = recordProjection_data.V0.StrVal()
					return clone
				}
			}
			clone.P_singleton = gopurs_runtime.RecordGet(orig, "singleton").StrVal()
			return clone
		}())))}
	})
}

func Get_Main_MultiWithFDs_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4172703812, UnsafePtr: unsafe.Pointer(Call_Main_MultiWithFDs_dollar_Dict(func() struct {
			P_multiWithFDs int64
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_multiWithFDs int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "multiWithFDs" {
					clone.P_multiWithFDs = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_multiWithFDs = gopurs_runtime.RecordGet(orig, "multiWithFDs").IntVal
			return clone
		}()))}
	})
}

func Get_Main_MultiWithFDs_dollar_Dict__1625108929() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4172703812, UnsafePtr: unsafe.Pointer(Rebox_Main_625849654_2009327254(Call_Main_MultiWithFDs_dollar_Dict__1625108929(func() struct {
			P_multiWithFDs int64
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_multiWithFDs int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "multiWithFDs" {
					clone.P_multiWithFDs = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_multiWithFDs = gopurs_runtime.RecordGet(orig, "multiWithFDs").IntVal
			return clone
		}())))}
	})
}

func Get_Main_MultiWithFDs_dollar_Dict__2637651943() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4172703812, UnsafePtr: unsafe.Pointer(Rebox_Main_1655796530_2009327254(Call_Main_MultiWithFDs_dollar_Dict__2637651943(func() struct {
			P_multiWithFDs int64
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_multiWithFDs int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "multiWithFDs" {
					clone.P_multiWithFDs = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_multiWithFDs = gopurs_runtime.RecordGet(orig, "multiWithFDs").IntVal
			return clone
		}())))}
	})
}

func Get_Main_MultiWithBidiFDs_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3391744610, UnsafePtr: unsafe.Pointer(Call_Main_MultiWithBidiFDs_dollar_Dict(func() struct {
			P_multiWithBidiFDs int64
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_multiWithBidiFDs int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "multiWithBidiFDs" {
					clone.P_multiWithBidiFDs = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_multiWithBidiFDs = gopurs_runtime.RecordGet(orig, "multiWithBidiFDs").IntVal
			return clone
		}()))}
	})
}

func Get_Main_MultiWithBidiFDs_dollar_Dict__1781965825() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3391744610, UnsafePtr: unsafe.Pointer(Rebox_Main_787286736_77741296(Call_Main_MultiWithBidiFDs_dollar_Dict__1781965825(func() struct {
			P_multiWithBidiFDs int64
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_multiWithBidiFDs int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "multiWithBidiFDs" {
					clone.P_multiWithBidiFDs = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_multiWithBidiFDs = gopurs_runtime.RecordGet(orig, "multiWithBidiFDs").IntVal
			return clone
		}())))}
	})
}

func Get_Main_MultiWithBidiFDs_dollar_Dict__3120495745() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3391744610, UnsafePtr: unsafe.Pointer(Rebox_Main_4110399984_77741296(Call_Main_MultiWithBidiFDs_dollar_Dict__3120495745(func() struct {
			P_multiWithBidiFDs int64
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_multiWithBidiFDs int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "multiWithBidiFDs" {
					clone.P_multiWithBidiFDs = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_multiWithBidiFDs = gopurs_runtime.RecordGet(orig, "multiWithBidiFDs").IntVal
			return clone
		}())))}
	})
}

func Get_Main_MultiNoFDs_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2354658663, UnsafePtr: unsafe.Pointer(Call_Main_MultiNoFDs_dollar_Dict(func() struct {
			P_multiNoFds int64
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_multiNoFds int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "multiNoFds" {
					clone.P_multiNoFds = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_multiNoFds = gopurs_runtime.RecordGet(orig, "multiNoFds").IntVal
			return clone
		}()))}
	})
}

func Get_Main_MultiNoFDs_dollar_Dict__10327329() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2354658663, UnsafePtr: unsafe.Pointer(Rebox_Main_252480501_2228149845(Call_Main_MultiNoFDs_dollar_Dict__10327329(func() struct {
			P_multiNoFds int64
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_multiNoFds int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "multiNoFds" {
					clone.P_multiNoFds = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_multiNoFds = gopurs_runtime.RecordGet(orig, "multiNoFds").IntVal
			return clone
		}())))}
	})
}

func Get_Main_MultiNoFDs_dollar_Dict__2984540679() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2354658663, UnsafePtr: unsafe.Pointer(Rebox_Main_3635165681_2228149845(Call_Main_MultiNoFDs_dollar_Dict__2984540679(func() struct {
			P_multiNoFds int64
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_multiNoFds int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "multiNoFds" {
					clone.P_multiNoFds = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_multiNoFds = gopurs_runtime.RecordGet(orig, "multiNoFds").IntVal
			return clone
		}())))}
	})
}

func Get_Main_MainClass_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1673006587, UnsafePtr: unsafe.Pointer(Call_Main_MainClass_dollar_Dict(UnboxRec_Main_2455582796(x_0_box)))}
	})
}

func Get_Main_MainClass_dollar_Dict__3946516107() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1673006587, UnsafePtr: unsafe.Pointer(Rebox_Main_3107240322_1441597775(Call_Main_MainClass_dollar_Dict__3946516107(UnboxRec_Main_2455582796(x_0_box))))}
	})
}

func Get_Main_ConflictingIdentSynonym_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3172630699, UnsafePtr: unsafe.Pointer(Call_Main_ConflictingIdentSynonym_dollar_Dict(func() struct {
			P_conflictingIdentSynonym gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_conflictingIdentSynonym gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "conflictingIdentSynonym" {
					clone.P_conflictingIdentSynonym = recordProjection_data.V0
					return clone
				}
			}
			clone.P_conflictingIdentSynonym = gopurs_runtime.RecordGet(orig, "conflictingIdentSynonym")
			return clone
		}()))}
	})
}

func Get_Main_ConflictingIdent_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1296752506, UnsafePtr: unsafe.Pointer(Call_Main_ConflictingIdent_dollar_Dict(func() struct {
			P_conflictingIdent gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_conflictingIdent gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "conflictingIdent" {
					clone.P_conflictingIdent = recordProjection_data.V0
					return clone
				}
			}
			clone.P_conflictingIdent = gopurs_runtime.RecordGet(orig, "conflictingIdent")
			return clone
		}()))}
	})
}

func Get_Main_ConflictingIdent_dollar_Dict__2795380192() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1296752506, UnsafePtr: unsafe.Pointer(Rebox_Main_3638271217_2825386606(Call_Main_ConflictingIdent_dollar_Dict__2795380192(func() struct {
			P_conflictingIdent gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_conflictingIdent gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "conflictingIdent" {
					clone.P_conflictingIdent = recordProjection_data.V0
					return clone
				}
			}
			clone.P_conflictingIdent = gopurs_runtime.RecordGet(orig, "conflictingIdent")
			return clone
		}())))}
	})
}

var cache_Main_A2 gopurs_runtime.Value
var once_Main_A2 sync.Once

func Get_Main_A2() gopurs_runtime.Value {
	once_Main_A2.Do(func() {
		cache_Main_A2 = gopurs_runtime.Value{Type: 9, IntVal: int64(2540403533), UnsafePtr: nil}
	})
	return cache_Main_A2
}

var cache_Main_superclassA2 gopurs_runtime.Value
var once_Main_superclassA2 sync.Once

func Get_Main_superclassA2() gopurs_runtime.Value {
	once_Main_superclassA2.Do(func() {
		cache_Main_superclassA2 = gopurs_runtime.Value{Type: 9, IntVal: 3942833201, UnsafePtr: unsafe.Pointer(Rebox_Main_1743531624_470725445((&Constructor_Main_Superclass[uint32]{1, uint32(2540403533)})))}
	})
	return cache_Main_superclassA2
}

var cache_Main_singletonString gopurs_runtime.Value
var once_Main_singletonString sync.Once

func Get_Main_singletonString() gopurs_runtime.Value {
	once_Main_singletonString.Do(func() {
		cache_Main_singletonString = gopurs_runtime.Value{Type: 9, IntVal: 3773262993, UnsafePtr: unsafe.Pointer(Rebox_Main_1773804058_825457317((&Constructor_Main_Singleton[string]{1, "string"})))}
	})
	return cache_Main_singletonString
}

var cache_Main_singletonInt gopurs_runtime.Value
var once_Main_singletonInt sync.Once

func Get_Main_singletonInt() gopurs_runtime.Value {
	once_Main_singletonInt.Do(func() {
		cache_Main_singletonInt = gopurs_runtime.Value{Type: 9, IntVal: 3773262993, UnsafePtr: unsafe.Pointer(Rebox_Main_3423874878_825457317((&Constructor_Main_Singleton[int64]{1, "int"})))}
	})
	return cache_Main_singletonInt
}

var cache_Main_multiWithFDsStringInt gopurs_runtime.Value
var once_Main_multiWithFDsStringInt sync.Once

func Get_Main_multiWithFDsStringInt() gopurs_runtime.Value {
	once_Main_multiWithFDsStringInt.Do(func() {
		cache_Main_multiWithFDsStringInt = gopurs_runtime.Value{Type: 9, IntVal: 4172703812, UnsafePtr: unsafe.Pointer(Rebox_Main_1655796530_2009327254((&Constructor_Main_MultiWithFDs[string, int64]{1, int64(1)})))}
	})
	return cache_Main_multiWithFDsStringInt
}

var cache_Main_multiWithFDsIntInt gopurs_runtime.Value
var once_Main_multiWithFDsIntInt sync.Once

func Get_Main_multiWithFDsIntInt() gopurs_runtime.Value {
	once_Main_multiWithFDsIntInt.Do(func() {
		cache_Main_multiWithFDsIntInt = gopurs_runtime.Value{Type: 9, IntVal: 4172703812, UnsafePtr: unsafe.Pointer(Rebox_Main_625849654_2009327254((&Constructor_Main_MultiWithFDs[int64, int64]{1, int64(0)})))}
	})
	return cache_Main_multiWithFDsIntInt
}

var cache_Main_multiWithBidiFDsStringStr gopurs_runtime.Value
var once_Main_multiWithBidiFDsStringStr sync.Once

func Get_Main_multiWithBidiFDsStringStr() gopurs_runtime.Value {
	once_Main_multiWithBidiFDsStringStr.Do(func() {
		cache_Main_multiWithBidiFDsStringStr = gopurs_runtime.Value{Type: 9, IntVal: 3391744610, UnsafePtr: unsafe.Pointer(Rebox_Main_4110399984_77741296((&Constructor_Main_MultiWithBidiFDs[string, string]{1, int64(1)})))}
	})
	return cache_Main_multiWithBidiFDsStringStr
}

var cache_Main_multiWithBidiFDsIntInt gopurs_runtime.Value
var once_Main_multiWithBidiFDsIntInt sync.Once

func Get_Main_multiWithBidiFDsIntInt() gopurs_runtime.Value {
	once_Main_multiWithBidiFDsIntInt.Do(func() {
		cache_Main_multiWithBidiFDsIntInt = gopurs_runtime.Value{Type: 9, IntVal: 3391744610, UnsafePtr: unsafe.Pointer(Rebox_Main_787286736_77741296((&Constructor_Main_MultiWithBidiFDs[int64, int64]{1, int64(0)})))}
	})
	return cache_Main_multiWithBidiFDsIntInt
}

var cache_Main_multiNoFDsStringInt gopurs_runtime.Value
var once_Main_multiNoFDsStringInt sync.Once

func Get_Main_multiNoFDsStringInt() gopurs_runtime.Value {
	once_Main_multiNoFDsStringInt.Do(func() {
		cache_Main_multiNoFDsStringInt = gopurs_runtime.Value{Type: 9, IntVal: 2354658663, UnsafePtr: unsafe.Pointer(Rebox_Main_3635165681_2228149845((&Constructor_Main_MultiNoFDs[string, int64]{1, int64(1)})))}
	})
	return cache_Main_multiNoFDsStringInt
}

var cache_Main_multiNoFDsIntInt gopurs_runtime.Value
var once_Main_multiNoFDsIntInt sync.Once

func Get_Main_multiNoFDsIntInt() gopurs_runtime.Value {
	once_Main_multiNoFDsIntInt.Do(func() {
		cache_Main_multiNoFDsIntInt = gopurs_runtime.Value{Type: 9, IntVal: 2354658663, UnsafePtr: unsafe.Pointer(Rebox_Main_252480501_2228149845((&Constructor_Main_MultiNoFDs[int64, int64]{1, int64(0)})))}
	})
	return cache_Main_multiNoFDsIntInt
}

var cache_Main_mainClassA2 gopurs_runtime.Value
var once_Main_mainClassA2 sync.Once

func Get_Main_mainClassA2() gopurs_runtime.Value {
	once_Main_mainClassA2.Do(func() {
		cache_Main_mainClassA2 = gopurs_runtime.Value{Type: 9, IntVal: 1673006587, UnsafePtr: unsafe.Pointer(Rebox_Main_3107240322_1441597775((&Constructor_Main_MainClass[uint32]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3942833201, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Main_Superclass[gopurs_runtime.Value]](Get_Main_superclassA2()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3942833201, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Main_Superclass[gopurs_runtime.Value]](Get_Main_superclassA2()))}
		}), int64(0)})))}
	})
	return cache_Main_mainClassA2
}

var cache_Main_eqA2 gopurs_runtime.Value
var once_Main_eqA2 sync.Once

func Get_Main_eqA2() gopurs_runtime.Value {
	once_Main_eqA2.Do(func() {
		cache_Main_eqA2 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3768443459_3790796878((&Constructor_Data_Eq_Eq[uint32]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		})})))}
	})
	return cache_Main_eqA2
}

var cache_Main_conflictingIdentSynonymSt gopurs_runtime.Value
var once_Main_conflictingIdentSynonymSt sync.Once

func Get_Main_conflictingIdentSynonymSt() gopurs_runtime.Value {
	once_Main_conflictingIdentSynonymSt.Do(func() {
		cache_Main_conflictingIdentSynonymSt = gopurs_runtime.Value{Type: 9, IntVal: 3172630699, UnsafePtr: unsafe.Pointer(Rebox_Main_2443084704_894194143((&Constructor_Main_ConflictingIdentSynonym[string]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(int64(1))
		})})))}
	})
	return cache_Main_conflictingIdentSynonymSt
}

var cache_Main_conflictingIdentString gopurs_runtime.Value
var once_Main_conflictingIdentString sync.Once

func Get_Main_conflictingIdentString() gopurs_runtime.Value {
	once_Main_conflictingIdentString.Do(func() {
		cache_Main_conflictingIdentString = gopurs_runtime.Value{Type: 9, IntVal: 1296752506, UnsafePtr: unsafe.Pointer(Rebox_Main_3638271217_2825386606((&Constructor_Main_ConflictingIdent[string]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(int64(1))
		})})))}
	})
	return cache_Main_conflictingIdentString
}

func Get_Main_superClassValue() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_superClassValue)
}

func Get_Main_singleton() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_singleton)
}

var cache_Main_singleton__801441668 gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("int", 3)

func Get_Main_singleton__801441668() gopurs_runtime.Value {
	return cache_Main_singleton__801441668
}

var cache_Main_singleton__2709102498 gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("string", 6)

func Get_Main_singleton__2709102498() gopurs_runtime.Value {
	return cache_Main_singleton__2709102498
}

func Get_Main_singletonWorks() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		var __t1 gopurs_runtime.Value
		{
			if ((gopurs_runtime.StrWithCodeUnits("int", 3).StrVal()) == (gopurs_runtime.StrWithCodeUnits("string", 6).StrVal())) != (true) {
				__t1 = gopurs_runtime.Value{Type: 9, IntVal: 930809136}
				goto end_branch_1
			}
		}
		{
			__t1 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.StrWithCodeUnits("Singleton failed", 16)})}
		}
	end_branch_1:
		__local_var_0_0 := __t1
		return __local_var_0_0
	})
}

func Get_Main_multiWithFDs() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_multiWithFDs)
}

func Get_Main_multiWithFdsWorks() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
	})
}

func Get_Main_multiWithBidiFDs() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_multiWithBidiFDs)
}

func Get_Main_multiWithBidiFDsLeftWorks() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
	})
}

func Get_Main_multiWithBidiFDsRightWorks() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		var __t1 gopurs_runtime.Value
		{
			if ((int64(0)) == (int64(1))) != (true) {
				__t1 = gopurs_runtime.Value{Type: 9, IntVal: 930809136}
				goto end_branch_1
			}
		}
		{
			__t1 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.StrWithCodeUnits("MultiWithFds failed", 19)})}
		}
	end_branch_1:
		__local_var_0_0 := __t1
		return __local_var_0_0
	})
}

func Get_Main_multiNoFds() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_multiNoFds)
}

var cache_Main_multiNoFds__1994189633 gopurs_runtime.Value = gopurs_runtime.Int(int64(0))

func Get_Main_multiNoFds__1994189633() gopurs_runtime.Value {
	return cache_Main_multiNoFds__1994189633
}

var cache_Main_multiNoFds__1610202247 gopurs_runtime.Value = gopurs_runtime.Int(int64(1))

func Get_Main_multiNoFds__1610202247() gopurs_runtime.Value {
	return cache_Main_multiNoFds__1610202247
}

func Get_Main_multiNoFdsWorks() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		var __t1 gopurs_runtime.Value
		{
			if ((int64(0)) == (int64(1))) != (true) {
				__t1 = gopurs_runtime.Value{Type: 9, IntVal: 930809136}
				goto end_branch_1
			}
		}
		{
			__t1 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.StrWithCodeUnits("MultiNoFDs failed", 17)})}
		}
	end_branch_1:
		__local_var_0_0 := __t1
		return __local_var_0_0
	})
}

func Get_Main_mainClassInt() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_mainClassInt)
}

func Get_Main_mainClassWorks() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		var __t1 gopurs_runtime.Value
		{
			if (int64(0)) == (int64(0)) {
				__t1 = gopurs_runtime.Value{Type: 9, IntVal: 930809136}
				goto end_branch_1
			}
		}
		{
			__t1 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.StrWithCodeUnits("MainClass failed", 16)})}
		}
	end_branch_1:
		__local_var_0_0 := __t1
		return __local_var_0_0
	})
}

func Get_Main_conflictingIdentSynonym() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_conflictingIdentSynonym(gopurs_runtime.CoerceToStruct[Constructor_Main_ConflictingIdentSynonym[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Main_conflictingIdentSynonym__1479890525() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_conflictingIdentSynonym__1479890525(__eta_norm_0_0_box.IntVal))
	})
}

func Get_Main_conflictingIdentSynonymWorks() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		var __t1 gopurs_runtime.Value
		{
			if (int64(1)) == (int64(1)) {
				__t1 = gopurs_runtime.Value{Type: 9, IntVal: 930809136}
				goto end_branch_1
			}
		}
		{
			__t1 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.StrWithCodeUnits("ConflictingIdentSynonym failed", 30)})}
		}
	end_branch_1:
		__local_var_0_0 := __t1
		return __local_var_0_0
	})
}

func Get_Main_conflictingIdent() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_conflictingIdent(gopurs_runtime.CoerceToStruct[Constructor_Main_ConflictingIdent[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Main_conflictingIdent__739984303() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_conflictingIdent__739984303(__eta_norm_0_0_box.IntVal))
	})
}

func Get_Main_conflictingIdentWorks() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Call_Data_Traversable_sequenceDefault(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()), gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect())), gopurs_runtime.Array([]gopurs_runtime.Value{Get_Main_singletonWorks(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}), Get_Main_conflictingIdentSynonymWorks(), Get_Main_multiNoFdsWorks(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}), Get_Main_multiWithBidiFDsRightWorks(), Get_Main_mainClassWorks()}), gopurs_runtime.Value{})
		__local_var_1_1 := Call_Data_Array_mapMaybe__2990902083(gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_1
		}), gopurs_runtime.UnboxReboxedStructPtrSlice(__local_var_0_0, Rebox_Main_3094389156_742090555))
		_ = __local_var_1_1
		var __t2 gopurs_runtime.Value
		{
			if (int64(len(__local_var_1_1))) > (int64(0)) {
				__t2 = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString("Errors...", gopurs_runtime.Apply2(Call_Data_Foldable_intercalate(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString())), gopurs_runtime.StrWithCodeUnits("\x0a", 1), gopurs_runtime.StringArray(__local_var_1_1)).StrVal())))
				goto end_branch_2
			}
		}
		{
			__t2 = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
		}
	end_branch_2:
		return gopurs_runtime.Apply(__t2, gopurs_runtime.Value{})
	})
}

type Constructor_Main_B2 struct {
	Rc uint32
}

type Constructor_Main_A2 struct {
	Rc uint32
}

type Constructor_Main_Superclass[T_a any] struct {
	Rc uint32
	V0 T_a
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f005300750070006500720063006c006100730073
func init() {
	gopurs_runtime.RegisterValueDict(3942833201, "Constructor_Main_Superclass", "superClassValue")
}

type Constructor_Main_Singleton[T_x any] struct {
	Rc uint32
	V0 string
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00530069006e0067006c00650074006f006e
func init() {
	gopurs_runtime.StructGetters[3773262993] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Main_Singleton[gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "singleton":
			return gopurs_runtime.Str(c.V0)
		default:
			panic("Key not found in dictionary Constructor_Main_Singleton: " + key)
		}
	}
}

type Constructor_Main_MultiWithFDs[T_a any, T_b any] struct {
	Rc uint32
	V0 int64
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004d0075006c007400690057006900740068004600440073
func init() {
	gopurs_runtime.StructGetters[4172703812] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Main_MultiWithFDs[gopurs_runtime.Value, gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "multiWithFDs":
			return gopurs_runtime.Int(c.V0)
		default:
			panic("Key not found in dictionary Constructor_Main_MultiWithFDs: " + key)
		}
	}
}

type Constructor_Main_MultiWithBidiFDs[T_a any, T_b any] struct {
	Rc uint32
	V0 int64
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004d0075006c0074006900570069007400680042006900640069004600440073
func init() {
	gopurs_runtime.StructGetters[3391744610] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Main_MultiWithBidiFDs[gopurs_runtime.Value, gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "multiWithBidiFDs":
			return gopurs_runtime.Int(c.V0)
		default:
			panic("Key not found in dictionary Constructor_Main_MultiWithBidiFDs: " + key)
		}
	}
}

type Constructor_Main_MultiNoFDs[T_a any, T_b any] struct {
	Rc uint32
	V0 int64
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004d0075006c00740069004e006f004600440073
func init() {
	gopurs_runtime.StructGetters[2354658663] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Main_MultiNoFDs[gopurs_runtime.Value, gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "multiNoFds":
			return gopurs_runtime.Int(c.V0)
		default:
			panic("Key not found in dictionary Constructor_Main_MultiNoFDs: " + key)
		}
	}
}

type Constructor_Main_MultiCoveringSets[T_a any, T_b any, T_c any, T_d any, T_e any, T_f any] struct {
	Rc uint32
	V0 int64
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004d0075006c007400690043006f0076006500720069006e00670053006500740073
func init() {
	gopurs_runtime.StructGetters[2410351339] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Main_MultiCoveringSets[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "noneOfSets":
			return gopurs_runtime.Int(c.V0)
		case "partialOfABSet":
			return c.V1
		case "partialOfFESet":
			return c.V2
		default:
			panic("Key not found in dictionary Constructor_Main_MultiCoveringSets: " + key)
		}
	}
}

type Constructor_Main_MainClass[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 int64
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004d00610069006e0043006c006100730073
func init() {
	gopurs_runtime.StructGetters[1673006587] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Main_MainClass[gopurs_runtime.Value])(ptr)
		_ = c
		switch key {
		case "Superclass0":
			return c.V0
		case "mainClassInt":
			return gopurs_runtime.Int(c.V1)
		default:
			panic("Key not found in dictionary Constructor_Main_MainClass: " + key)
		}
	}
}

type Constructor_Main_ConflictingIdentSynonym[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0043006f006e0066006c0069006300740069006e0067004900640065006e007400530079006e006f006e0079006d
func init() {
	gopurs_runtime.RegisterValueDict(3172630699, "Constructor_Main_ConflictingIdentSynonym", "conflictingIdentSynonym")
}

type Constructor_Main_ConflictingIdent[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0043006f006e0066006c0069006300740069006e0067004900640065006e0074
func init() {
	gopurs_runtime.RegisterValueDict(1296752506, "Constructor_Main_ConflictingIdent", "conflictingIdent")
}

func Call_Main_Superclass_dollar_Dict(x_0 struct {
	P_superClassValue gopurs_runtime.Value
}) *Constructor_Main_Superclass[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Superclass[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_superClassValue)
	}())
}

func Call_Main_Superclass_dollar_Dict__1000886470(x_0 struct {
	P_superClassValue uint32
}) *Constructor_Main_Superclass[uint32] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Superclass[uint32]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Value{Type: 9, IntVal: int64(orig.P_superClassValue), UnsafePtr: nil})
	}())
}

func Call_Main_Singleton_dollar_Dict(x_0 GRec_Main_4017307400) *Constructor_Main_Singleton[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Singleton[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Str(orig.P_singleton))
	}())
}

func Call_Main_Singleton_dollar_Dict__2782663051(x_0 GRec_Main_4017307400) *Constructor_Main_Singleton[int64] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Singleton[int64]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Str(orig.P_singleton))
	}())
}

func Call_Main_Singleton_dollar_Dict__2090617069(x_0 GRec_Main_4017307400) *Constructor_Main_Singleton[string] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Singleton[string]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Str(orig.P_singleton))
	}())
}

func Call_Main_MultiWithFDs_dollar_Dict(x_0 GRec_Main_2081719833) *Constructor_Main_MultiWithFDs[gopurs_runtime.Value, gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_MultiWithFDs[gopurs_runtime.Value, gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(orig.P_multiWithFDs))
	}())
}

func Call_Main_MultiWithFDs_dollar_Dict__1625108929(x_0 GRec_Main_2081719833) *Constructor_Main_MultiWithFDs[int64, int64] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_MultiWithFDs[int64, int64]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(orig.P_multiWithFDs))
	}())
}

func Call_Main_MultiWithFDs_dollar_Dict__2637651943(x_0 GRec_Main_2081719833) *Constructor_Main_MultiWithFDs[string, int64] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_MultiWithFDs[string, int64]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(orig.P_multiWithFDs))
	}())
}

func Call_Main_MultiWithBidiFDs_dollar_Dict(x_0 GRec_Main_2904622015) *Constructor_Main_MultiWithBidiFDs[gopurs_runtime.Value, gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_MultiWithBidiFDs[gopurs_runtime.Value, gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_multiWithBidiFDs))
	}())
}

func Call_Main_MultiWithBidiFDs_dollar_Dict__1781965825(x_0 GRec_Main_2904622015) *Constructor_Main_MultiWithBidiFDs[int64, int64] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_MultiWithBidiFDs[int64, int64]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_multiWithBidiFDs))
	}())
}

func Call_Main_MultiWithBidiFDs_dollar_Dict__3120495745(x_0 GRec_Main_2904622015) *Constructor_Main_MultiWithBidiFDs[string, string] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_MultiWithBidiFDs[string, string]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_multiWithBidiFDs))
	}())
}

func Call_Main_MultiNoFDs_dollar_Dict(x_0 GRec_Main_2247459898) *Constructor_Main_MultiNoFDs[gopurs_runtime.Value, gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_MultiNoFDs[gopurs_runtime.Value, gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_4, gopurs_runtime.Int(orig.P_multiNoFds))
	}())
}

func Call_Main_MultiNoFDs_dollar_Dict__10327329(x_0 GRec_Main_2247459898) *Constructor_Main_MultiNoFDs[int64, int64] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_MultiNoFDs[int64, int64]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_4, gopurs_runtime.Int(orig.P_multiNoFds))
	}())
}

func Call_Main_MultiNoFDs_dollar_Dict__2984540679(x_0 GRec_Main_2247459898) *Constructor_Main_MultiNoFDs[string, int64] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_MultiNoFDs[string, int64]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_4, gopurs_runtime.Int(orig.P_multiNoFds))
	}())
}

func Call_Main_MainClass_dollar_Dict(x_0 GRec_Main_2455582796) *Constructor_Main_MainClass[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_MainClass[gopurs_runtime.Value]](BoxRec_Main_2455582796(x_0))
}

func Call_Main_MainClass_dollar_Dict__3946516107(x_0 GRec_Main_2455582796) *Constructor_Main_MainClass[uint32] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_MainClass[uint32]](BoxRec_Main_2455582796(x_0))
}

func Call_Main_ConflictingIdentSynonym_dollar_Dict(x_0 struct {
	P_conflictingIdentSynonym gopurs_runtime.Value
}) *Constructor_Main_ConflictingIdentSynonym[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_ConflictingIdentSynonym[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_5, orig.P_conflictingIdentSynonym)
	}())
}

func Call_Main_ConflictingIdent_dollar_Dict(x_0 struct {
	P_conflictingIdent gopurs_runtime.Value
}) *Constructor_Main_ConflictingIdent[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_ConflictingIdent[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_6, orig.P_conflictingIdent)
	}())
}

func Call_Main_ConflictingIdent_dollar_Dict__2795380192(x_0 struct {
	P_conflictingIdent gopurs_runtime.Value
}) *Constructor_Main_ConflictingIdent[string] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_ConflictingIdent[string]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_6, orig.P_conflictingIdent)
	}())
}

func Call_Main_superClassValue(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "superClassValue")
}

func Call_Main_singleton(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "singleton")
}

func Call_Main_multiWithFDs(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "multiWithFDs")
}

func Call_Main_multiWithBidiFDs(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "multiWithBidiFDs")
}

func Call_Main_multiNoFds(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "multiNoFds")
}

func Call_Main_mainClassInt(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "mainClassInt")
}

func Call_Main_conflictingIdentSynonym(dict_0 *Constructor_Main_ConflictingIdentSynonym[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Main_conflictingIdentSynonym__1479890525(__eta_norm_0_0 int64) int64 {
	return int64(1)
}

func Call_Main_conflictingIdent(dict_0 *Constructor_Main_ConflictingIdent[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Main_conflictingIdent__739984303(__eta_norm_0_0 int64) int64 {
	return int64(1)
}

func Rebox_Main_1201789390_1950344881(in *Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]) *Constructor_Data_Monoid_Monoid[string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Monoid_Monoid[string]{}
	out.V0 = in.V0
	out.V1 = in.V1.StrVal()
	return out
}

func Rebox_Main_1655796530_2009327254(in *Constructor_Main_MultiWithFDs[string, int64]) *Constructor_Main_MultiWithFDs[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_MultiWithFDs[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_1743531624_470725445(in *Constructor_Main_Superclass[uint32]) *Constructor_Main_Superclass[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Superclass[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Value{Type: 9, IntVal: int64(in.V0), UnsafePtr: nil}
	return out
}

func Rebox_Main_1773804058_825457317(in *Constructor_Main_Singleton[string]) *Constructor_Main_Singleton[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_Singleton[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2443084704_894194143(in *Constructor_Main_ConflictingIdentSynonym[string]) *Constructor_Main_ConflictingIdentSynonym[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_ConflictingIdentSynonym[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_252480501_2228149845(in *Constructor_Main_MultiNoFDs[int64, int64]) *Constructor_Main_MultiNoFDs[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_MultiNoFDs[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3094389156_742090555(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[string]{}
	out.V0 = in.V0.StrVal()
	return out
}

func Rebox_Main_3107240322_1441597775(in *Constructor_Main_MainClass[uint32]) *Constructor_Main_MainClass[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_MainClass[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3423874878_825457317(in *Constructor_Main_Singleton[int64]) *Constructor_Main_Singleton[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_Singleton[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3635165681_2228149845(in *Constructor_Main_MultiNoFDs[string, int64]) *Constructor_Main_MultiNoFDs[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_MultiNoFDs[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3638271217_2825386606(in *Constructor_Main_ConflictingIdent[string]) *Constructor_Main_ConflictingIdent[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_ConflictingIdent[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3768443459_3790796878(in *Constructor_Data_Eq_Eq[uint32]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_4110399984_77741296(in *Constructor_Main_MultiWithBidiFDs[string, string]) *Constructor_Main_MultiWithBidiFDs[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_MultiWithBidiFDs[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_470725445_1743531624(in *Constructor_Main_Superclass[gopurs_runtime.Value]) *Constructor_Main_Superclass[uint32] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Superclass[uint32]{}
	out.V0 = uint32(in.V0.IntVal)
	return out
}

func Rebox_Main_625849654_2009327254(in *Constructor_Main_MultiWithFDs[int64, int64]) *Constructor_Main_MultiWithFDs[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_MultiWithFDs[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_787286736_77741296(in *Constructor_Main_MultiWithBidiFDs[int64, int64]) *Constructor_Main_MultiWithBidiFDs[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_MultiWithBidiFDs[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func UnboxRec_Main_2455582796(orig gopurs_runtime.Value) GRec_Main_2455582796 {
	_ = orig
	clone := struct {
		P_Superclass0  gopurs_runtime.Value
		P_mainClassInt int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "Superclass0" && recordProjection_keys.K1 == "mainClassInt" {
			clone.P_Superclass0 = recordProjection_value0
			clone.P_mainClassInt = recordProjection_value1.IntVal
			return clone
		}
	}
	clone.P_Superclass0 = gopurs_runtime.RecordGet(orig, "Superclass0")
	clone.P_mainClassInt = gopurs_runtime.RecordGet(orig, "mainClassInt").IntVal
	return clone
}

func BoxRec_Main_2455582796(orig GRec_Main_2455582796) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_7, orig.P_Superclass0, gopurs_runtime.Int(orig.P_mainClassInt))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("superClassValue")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("singleton")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys1("multiWithFDs")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys1("multiWithBidiFDs")

var GopursRecordKeys_4d61696e_4 = gopurs_runtime.InternRecordKeys1("multiNoFds")

var GopursRecordKeys_4d61696e_5 = gopurs_runtime.InternRecordKeys1("conflictingIdentSynonym")

var GopursRecordKeys_4d61696e_6 = gopurs_runtime.InternRecordKeys1("conflictingIdent")

var GopursRecordKeys_4d61696e_7 = gopurs_runtime.InternRecordKeys2("Superclass0", "mainClassInt")
