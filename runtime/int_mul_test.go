package gopurs_runtime

import (
	"math"
	"math/rand"
	"testing"
)

func intMulRef(a, b int64) int64 {
	return int64(int32(int64(math.Mod(float64(a)*float64(b), 4294967296))))
}

func TestIntMulSlowBitExtraction(t *testing.T) {
	edges := []int64{
		0, 1, -1, 2, -2, 3, -3, 16777619, -1640531535, -2128831035,
		(1 << 26) - 1, 1 << 26, (1 << 26) + 1,
		(1 << 27) - 1, 1 << 27, (1 << 27) + 1,
		math.MaxInt32, math.MinInt32,
		math.MaxInt32 - 1, math.MinInt32 + 1,
		1 << 32, -(1 << 32), (1 << 32) - 1,
		(1 << 52) - 1, 1 << 52, (1 << 52) + 1,
		(1 << 53) - 1, 1 << 53, (1 << 53) + 1,
		-(1 << 53), -((1 << 53) + 1),
		math.MaxInt64, math.MinInt64,
	}
	for _, a := range edges {
		for _, b := range edges {
			want := intMulRef(a, b)
			if got := IntMul(a, b); got != want {
				t.Fatalf("IntMul(%d, %d) = %d, want %d", a, b, got, want)
			}
			if got := intMulSlow(a, b); got != want {
				t.Fatalf("intMulSlow(%d, %d) = %d, want %d", a, b, got, want)
			}
		}
	}
	rng := rand.New(rand.NewSource(42))
	for i := 0; i < 200000; i++ {
		a := int64(int32(rng.Uint32()))
		b := int64(int32(rng.Uint32()))
		if i&3 == 0 {
			a = rng.Int63() - (1 << 62)
			b = rng.Int63() - (1 << 62)
		}
		want := intMulRef(a, b)
		if got := IntMul(a, b); got != want {
			t.Fatalf("IntMul(%d, %d) = %d, want %d", a, b, got, want)
		}
		if got := intMulSlow(a, b); got != want {
			t.Fatalf("intMulSlow(%d, %d) = %d, want %d", a, b, got, want)
		}
	}
}
