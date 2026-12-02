package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Data_Ordering_LT gopurs_runtime.Value
var once_Data_Ordering_LT sync.Once

func Get_Data_Ordering_LT() gopurs_runtime.Value {
	once_Data_Ordering_LT.Do(func() {
		cache_Data_Ordering_LT = gopurs_runtime.Value{Type: 9, IntVal: int64(1527465420), UnsafePtr: nil}
	})
	return cache_Data_Ordering_LT
}

var cache_Data_Ordering_GT gopurs_runtime.Value
var once_Data_Ordering_GT sync.Once

func Get_Data_Ordering_GT() gopurs_runtime.Value {
	once_Data_Ordering_GT.Do(func() {
		cache_Data_Ordering_GT = gopurs_runtime.Value{Type: 9, IntVal: int64(380165415), UnsafePtr: nil}
	})
	return cache_Data_Ordering_GT
}

var cache_Data_Ordering_EQ gopurs_runtime.Value
var once_Data_Ordering_EQ sync.Once

func Get_Data_Ordering_EQ() gopurs_runtime.Value {
	once_Data_Ordering_EQ.Do(func() {
		cache_Data_Ordering_EQ = gopurs_runtime.Value{Type: 9, IntVal: int64(902936544), UnsafePtr: nil}
	})
	return cache_Data_Ordering_EQ
}

type Constructor_Data_Ordering_LT struct {
	Rc uint32
}

type Constructor_Data_Ordering_GT struct {
	Rc uint32
}

type Constructor_Data_Ordering_EQ struct {
	Rc uint32
}
