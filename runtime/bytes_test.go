package gopurs_runtime

import (
	"bytes"
	"testing"
)

func TestBytesBoxingAndUnboxing(t *testing.T) {
	// Empty and nil slices stay non-nil empty []byte{} with TypeBytes.
	for _, empty := range [][]byte{nil, {}} {
		v := Bytes(empty)
		if v.Type != TypeBytes {
			t.Fatalf("Bytes(%#v).Type = %d, want %d", empty, v.Type, TypeBytes)
		}
		got := BytesValue(v)
		if got == nil || len(got) != 0 {
			t.Fatalf("BytesValue(%#v) = %#v, want empty non-nil []byte{}", empty, got)
		}
		if got2 := Unbox[[]byte](v); got2 == nil || len(got2) != 0 {
			t.Fatalf("Unbox[[]byte](empty) = %#v, want empty non-nil []byte{}", got2)
		}
	}

	// Null bytes (\x00) and arbitrary octets round-trip without truncation or UTF-8 corruption.
	payload := []byte{0x00, 0x01, 0x00, 0xfe, 0xff, 0x00, 0x42}
	boxed := Bytes(payload)
	if boxed.Type != TypeBytes || boxed.IntVal != int64(len(payload)) {
		t.Fatalf("Bytes(payload) = %+v, want TypeBytes len %d", boxed, len(payload))
	}
	if !bytes.Equal(boxed.BytesVal(), payload) {
		t.Fatalf("BytesVal = %x, want %x", boxed.BytesVal(), payload)
	}
	if !bytes.Equal(Unbox[[]byte](boxed), payload) {
		t.Fatalf("Unbox[[]byte] = %x, want %x", Unbox[[]byte](boxed), payload)
	}
	if anyVal, ok := boxed.AnyVal().([]byte); !ok || !bytes.Equal(anyVal, payload) {
		t.Fatalf("Bytes.AnyVal() = %#v, want %x", boxed.AnyVal(), payload)
	}
	if anyVal, ok := ValueToAny(boxed).([]byte); !ok || !bytes.Equal(anyVal, payload) {
		t.Fatalf("ValueToAny(Bytes) = %#v, want %x", ValueToAny(boxed), payload)
	}
	if foreignVal, ok := ForeignValue(boxed).([]byte); !ok || !bytes.Equal(foreignVal, payload) {
		t.Fatalf("ForeignValue(Bytes) = %#v, want %x", ForeignValue(boxed), payload)
	}
	if roundTrip := Box(boxed); roundTrip.Type != TypeBytes || !bytes.Equal(BytesValue(roundTrip), payload) {
		t.Fatalf("Box(Bytes) = %+v, want TypeBytes(%x)", roundTrip, payload)
	}
	// Box([]byte) keeps TypeAny([]byte) so opaque Node.Buffer / Node.Stream FFI stays
	// compatible, while BytesValue / Unbox / ForeignValue still extract []byte.
	if gotBox := Box(payload); gotBox.Type != TypeAny || !bytes.Equal(BytesValue(gotBox), payload) || !bytes.Equal(Unbox[[]byte](gotBox), payload) {
		t.Fatalf("Box([]byte) = %+v, want TypeAny(%x)", gotBox, payload)
	} else if foreignAny, ok := ForeignValue(gotBox).([]byte); !ok || !bytes.Equal(foreignAny, payload) {
		t.Fatalf("ForeignValue(Box([]byte)) = %#v, want %x", ForeignValue(gotBox), payload)
	}

	// Legacy TypeAny([]byte) envelopes unbox cleanly through BytesValue and Unbox[[]byte].
	legacy := Any([]byte{0x00, 0xaa, 0x00})
	if !bytes.Equal(BytesValue(legacy), []byte{0x00, 0xaa, 0x00}) {
		t.Fatalf("BytesValue(Any([]byte)) = %x", BytesValue(legacy))
	}
	if !bytes.Equal(Unbox[[]byte](legacy), []byte{0x00, 0xaa, 0x00}) {
		t.Fatalf("Unbox[[]byte](Any([]byte)) = %x", Unbox[[]byte](legacy))
	}

	// Zero-allocation fast path for Bytes / BytesValue.
	var sink Value
	var sliceSink []byte
	allocs := testing.AllocsPerRun(100, func() {
		sink = Bytes(payload)
		sliceSink = BytesValue(sink)
	})
	if allocs != 0 {
		t.Fatalf("Bytes + BytesValue allocs = %v, want 0", allocs)
	}
	if len(sliceSink) != len(payload) {
		t.Fatalf("unexpected sliceSink len %d", len(sliceSink))
	}
}
