package gopurs_runtime

import (
	"math"
	"testing"
)

func TestValueToAnyScalarsAndFloats(t *testing.T) {
	if got, ok := ValueToAny(Int(42)).(int64); !ok || got != 42 {
		t.Fatalf("Int: got %#v", got)
	}
	if got, ok := ValueToAny(Float(3.25)).(float64); !ok || got != 3.25 {
		t.Fatalf("Float(3.25): got %#v", got)
	}
	negZero, ok := ValueToAny(Float(NegativeZero())).(float64)
	if !ok || negZero != 0 || !math.Signbit(negZero) {
		t.Fatalf("Float(-0.0): got %#v", negZero)
	}
	nanVal, ok := ValueToAny(Float(math.NaN())).(float64)
	if !ok || !math.IsNaN(nanVal) {
		t.Fatalf("Float(NaN): got %#v", nanVal)
	}
	if got, ok := ValueToAny(Float(math.Inf(-1))).(float64); !ok || !math.IsInf(got, -1) {
		t.Fatalf("Float(-Inf): got %#v", got)
	}
	if got, ok := ValueToAny(Str("hello")).(string); !ok || got != "hello" {
		t.Fatalf("Str: got %#v", got)
	}
	if got, ok := ValueToAny(Bool(true)).(bool); !ok || !got {
		t.Fatalf("Bool(true): got %#v", got)
	}
	if got, ok := ValueToAny(Bool(false)).(bool); !ok || got {
		t.Fatalf("Bool(false): got %#v", got)
	}
}

func TestCharCodeWTF8AndSupplementary(t *testing.T) {
	if got := CharCode(""); got != 0 {
		t.Fatalf("empty: got %d, want 0", got)
	}
	if got := CharCode("A"); got != 65 {
		t.Fatalf("ASCII: got %d, want 65", got)
	}
	if got := CharCode("é"); got != 0x00e9 {
		t.Fatalf("BMP 2-byte: got %#x, want 0xe9", got)
	}
	if got := CharCode("雪"); got != 0x96ea {
		t.Fatalf("BMP 3-byte: got %#x, want 0x96ea", got)
	}
	hiSurrogate := string([]byte{0xed, 0xa0, 0x80}) // U+D800
	if got := CharCode(hiSurrogate); got != 0xd800 {
		t.Fatalf("high surrogate U+D800: got %d (%#x), want 55296 (0xd800)", got, got)
	}
	loSurrogate := string([]byte{0xed, 0xbf, 0xbf}) // U+DFFF
	if got := CharCode(loSurrogate); got != 0xdfff {
		t.Fatalf("low surrogate U+DFFF: got %d (%#x), want 57343 (0xdfff)", got, got)
	}
	// U+1F600 (😀) has UTF-16 high surrogate 0xD83D (matching JS charCodeAt(0)).
	if got := CharCode("😀"); got != 0xd83d {
		t.Fatalf("supplementary high surrogate: got %#x, want 0xd83d", got)
	}
}
