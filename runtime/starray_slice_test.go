package gopurs_runtime

import (
	"math"
	"testing"
)

func TestMakeAndCloneSlices(t *testing.T) {
	if s := MakeSliceInt32(0, 7); len(s) != 0 {
		t.Fatalf("expected empty slice for count=0, got %v", s)
	}
	if s := MakeSliceInt32(-5, 7); len(s) != 0 {
		t.Fatalf("expected empty slice for count=-5, got %v", s)
	}
	s32 := MakeSliceInt32(5, -1)
	if len(s32) != 5 || s32[0] != -1 || s32[4] != -1 {
		t.Fatalf("unexpected MakeSliceInt32: %v", s32)
	}
	big := int64(1) << 40
	s64 := MakeSliceInt64(4, big)
	if len(s64) != 4 || s64[0] != big || s64[3] != big {
		t.Fatalf("unexpected MakeSliceInt64: %v", s64)
	}
	negZero := math.Copysign(0, -1)
	sf := MakeSliceFloat64(3, negZero)
	if len(sf) != 3 || !math.Signbit(sf[0]) || !math.Signbit(sf[2]) {
		t.Fatalf("expected -0.0 preservation, got %v", sf)
	}
	sb := MakeSliceBool(5, true)
	if len(sb) != 5 || !sb[0] || !sb[4] {
		t.Fatalf("unexpected MakeSliceBool(true): %v", sb)
	}
	if sb0 := MakeSliceBool(3, false); len(sb0) != 3 || sb0[0] || sb0[2] {
		t.Fatalf("unexpected MakeSliceBool(false): %v", sb0)
	}

	orig := []int64{10, 20, 30}
	cp := CloneSliceInt64(orig)
	cp[1] = 99
	if orig[1] != 20 {
		t.Fatalf("CloneSliceInt64 aliased source slice")
	}
	if cpEmpty := CloneSliceInt64(nil); len(cpEmpty) != 0 {
		t.Fatalf("expected nil/empty for empty clone")
	}

	rAsc := MakeRangeSliceInt32(2, 5)
	if len(rAsc) != 4 || rAsc[0] != 2 || rAsc[3] != 5 {
		t.Fatalf("unexpected MakeRangeSliceInt32 asc: %v", rAsc)
	}
	rDesc := MakeRangeSliceInt64(5, 2)
	if len(rDesc) != 4 || rDesc[0] != 5 || rDesc[3] != 2 {
		t.Fatalf("unexpected MakeRangeSliceInt64 desc: %v", rDesc)
	}
}
