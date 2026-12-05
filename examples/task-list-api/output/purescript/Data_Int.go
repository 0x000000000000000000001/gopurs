package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Data_Int_fromNumber gopurs_runtime.Value
var once_Data_Int_fromNumber sync.Once

func Get_Data_Int_fromNumber() gopurs_runtime.Value {
	once_Data_Int_fromNumber.Do(func() {
		cache_Data_Int_fromNumber = gopurs_runtime.Apply2(Get_Data_Int_fromNumberImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136})
	})
	return cache_Data_Int_fromNumber
}

type Constructor_Data_Int_Even struct {
	Rc uint32
}

type Constructor_Data_Int_Odd struct {
	Rc uint32
}

func Get_Data_Int_fromNumberImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Int_FromNumberImpl
}

func Get_Data_Int_fromStringAsImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Int_FromStringAsImpl
}

func Get_Data_Int_pow() gopurs_runtime.Value {
	return _Gopurs_Data_Int_Pow
}

func Get_Data_Int_quot() gopurs_runtime.Value {
	return _Gopurs_Data_Int_Quot
}

func Get_Data_Int_rem() gopurs_runtime.Value {
	return _Gopurs_Data_Int_Rem
}

func Get_Data_Int_toNumber() gopurs_runtime.Value {
	return _Gopurs_Data_Int_ToNumber
}

func Get_Data_Int_toStringAs() gopurs_runtime.Value {
	return _Gopurs_Data_Int_ToStringAs
}
