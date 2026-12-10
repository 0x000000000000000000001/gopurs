package gopurs_runtime

import (
	"math"
	"math/rand"
	"strconv"
	"testing"
)

func TestConcatStringsMatchesStrictAppend(t *testing.T) {
	fragments := []string{"", "a", "😀é", "\xed\xa0\x80", "\xed\xaf\xbf", "\xed\xb0\x80", "\xed\xbf\xbf", "\xff", "\xed\xa0", "\xed\xa0\x80\xed\xb0\x80"}
	check := func(seed string, parts []string) {
		t.Helper()
		want := seed
		boxed := make([]Value, len(parts))
		for i, part := range parts {
			want = ConcatString(want, part)
			boxed[i] = Str(part)
		}
		if got := ConcatStrings(seed, parts, func(s string) string { return s }); got != want {
			t.Fatalf("seed %q parts %q: got %q, want %q", seed, parts, got, want)
		}
		if got := ConcatStrings(seed, boxed, Value.StrVal); got != want {
			t.Fatalf("boxed seed %q parts %q: got %q, want %q", seed, parts, got, want)
		}
	}
	for _, seed := range fragments {
		check(seed, nil)
		for _, a := range fragments {
			for _, b := range fragments {
				check(seed, []string{a, "", b})
			}
		}
	}
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 10000; i++ {
		parts := make([]string, rng.Intn(30))
		for j := range parts {
			if rng.Intn(2) == 0 {
				parts[j] = fragments[rng.Intn(len(fragments))]
			} else {
				buf := make([]byte, rng.Intn(20))
				rng.Read(buf)
				parts[j] = string(buf)
			}
		}
		check(fragments[rng.Intn(len(fragments))], parts)
	}
}

func TestSliceASCIIHelpers(t *testing.T) {
	cases := []string{"", "a", "hello", "0123456789"}
	for _, s := range cases {
		for n := int64(-3); n <= int64(len(s)+3); n++ {
			if got, want := SliceTakeASCII(n, s), StringTakeCU(n, s); got != want {
				t.Fatalf("SliceTakeASCII(%d, %q) = %q, want %q", n, s, got, want)
			}
			if got, want := SliceDropASCII(n, s), StringDropCU(n, s); got != want {
				t.Fatalf("SliceDropASCII(%d, %q) = %q, want %q", n, s, got, want)
			}
		}
		for a := int64(-2); a <= int64(len(s)+2); a++ {
			for b := int64(-2); b <= int64(len(s)+2); b++ {
				if got, want := SliceRangeASCII(a, b, s), StringSliceCU(a, b, s); got != want {
					t.Fatalf("SliceRangeASCII(%d, %d, %q) = %q, want %q", a, b, s, got, want)
				}
			}
		}
	}
}

func TestStringBuilderWriteInt(t *testing.T) {
	vals := []int64{
		0, 1, 9, 10, 11, 42, 99, 100, 101, 999, 1000,
		-1, -9, -10, -99, -100,
		math.MinInt32, math.MaxInt32,
		math.MinInt64, math.MaxInt64,
	}
	var sb StringBuilder
	var want string
	for _, v := range vals {
		var single StringBuilder
		single.WriteInt(v)
		w := strconv.FormatInt(v, 10)
		if got := single.Finish(); got != w {
			t.Fatalf("WriteInt(%d) = %q, want %q", v, got, w)
		}
		sb.WriteInt(v)
		sb.WriteByte(',')
		want += w + ","
	}
	if got := sb.Finish(); got != want {
		t.Fatalf("combined WriteInt = %q, want %q", got, want)
	}
}
