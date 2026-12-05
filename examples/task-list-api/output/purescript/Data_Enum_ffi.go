package purescript

import "gopurs/output/gopurs_runtime"

import "unicode/utf8"

var latin1CharTable = func() [256]string {
	var t [256]string
	for i := 0; i < 128; i++ {
		t[i] = string([]byte{byte(i)})
	}
	for i := 128; i < 256; i++ {
		t[i] = string([]byte{0xc0 | byte(i>>6), 0x80 | byte(i&0x3f)})
	}
	return t
}()

func Data_Enum_FromCharCode(c int64) string {
	u := uint16(c)
	if u < 256 {
		return latin1CharTable[u]
	}
	if u < 0x800 {
		return string([]byte{0xc0 | byte(u>>6), 0x80 | byte(u&0x3f)})
	}
	// Encode all 3-byte BMP code units, including isolated UTF-16 surrogates
	// (0xD800..0xDFFF), as WTF-8 to match JS String.fromCharCode and CodeUnits.
	return string([]byte{0xe0 | byte(u>>12), 0x80 | byte((u>>6)&0x3f), 0x80 | byte(u&0x3f)})
}

func Data_Enum_ToCharCode(c string) int64 {
	if len(c) == 0 {
		return 0
	}
	if c[0] < 0x80 {
		return int64(c[0])
	}
	if len(c) >= 3 && c[0] == 0xed && c[1] >= 0xa0 && c[1] <= 0xbf && c[2]&0xc0 == 0x80 {
		return int64(rune(c[0]&0x0f)<<12 | rune(c[1]&0x3f)<<6 | rune(c[2]&0x3f))
	}
	r, _ := utf8.DecodeRuneInString(c)
	if r > 0xffff {
		return int64(0xd800 + ((r - 0x10000) >> 10))
	}
	return int64(r)
}

// --- Auto-generated FFI wrappers ---
var _Gopurs_Data_Enum_FromCharCode = // TAST: (Func [Int] Char)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[int64](arg0)
	go_res := Data_Enum_FromCharCode(go_arg0)
	return gopurs_runtime.Str(go_res)
})
var _Gopurs_Data_Enum_ToCharCode = // TAST: (Func [Char] Int)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_res := Data_Enum_ToCharCode(go_arg0)
	return gopurs_runtime.Int(go_res)
})
