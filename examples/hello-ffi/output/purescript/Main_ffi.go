package purescript

import "gopurs/output/gopurs_runtime"

import "fmt"

func Main_Greet(name string) string {
	return "Hello from " + name
}

func Main_AddInts(a, b int64) int64 {
	return a + b
}

func Main_PrintLine(message string) {
	fmt.Println(message)
}

// --- Auto-generated FFI wrappers ---
var _Gopurs_Main_AddInts = // TAST: (Func [Int, Int] Int)
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[int64](arg0)
	go_arg1 := gopurs_runtime.Unbox[int64](arg1)
	go_res := Main_AddInts(go_arg0, go_arg1)
	return gopurs_runtime.Int(go_res)
})
var _Gopurs_Main_Greet = // TAST: (Func [String] String)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_res := Main_Greet(go_arg0)
	return gopurs_runtime.Str(go_res)
})
var _Gopurs_Main_PrintLine = gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		go_arg0 := gopurs_runtime.Unbox[string](arg0)
		Main_PrintLine(go_arg0)
		return gopurs_runtime.Value{}
	})
})
