import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { copyFileSync, existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';
import { canonicalRuntimeSource } from '../../lib/runtime-source.mjs';

const runtimeDir = new URL('../../../runtime/', import.meta.url);
const simdFiles = ['simd_asm.go', 'simd_generic.go', 'simd_arm64.s', 'simd_amd64.s'];

const kernelTestSource = `package gopurs_runtime

import (
	"math"
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"
)

func refSum(xs []int32) int32 {
	var s int32
	for _, x := range xs {
		s += x
	}
	return s
}

func refIndexOf(xs []int32, target int32) int {
	for i, x := range xs {
		if x == target {
			return i
		}
	}
	return -1
}

func refFirstNonASCII(s string) int {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return i
		}
	}
	return len(s)
}

func refCountUTF8(s string) int64 {
	var n int64
	for i := 0; i < len(s); {
		_, w := DecodeStringCodePoint(s[i:])
		n++
		i += w
	}
	return n
}

func refAdvanceUTF8(s string, n int64) (int, bool) {
	if n <= 0 || len(s) == 0 {
		return 0, false
	}
	off := 0
	malformed := false
	for count := int64(0); count < n && off < len(s); count++ {
		r, w := DecodeStringCodePoint(s[off:])
		if r == utf8.RuneError && w == 1 {
			malformed = true
		}
		off += w
	}
	return off, malformed
}

func refIndexByteASCII(s string, c byte) (int, bool) {
	allASCII := true
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			return i, allASCII
		}
		if s[i] >= 0x80 {
			allASCII = false
		}
	}
	return -1, false
}

func TestSumInt32(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for _, n := range []int{0, 1, 2, 3, 4, 5, 7, 8, 15, 16, 17, 31, 32, 33, 63, 64, 65, 127, 128, 1000} {
		xs := make([]int32, n)
		for i := range xs {
			xs[i] = int32(rng.Uint32())
		}
		if got, want := SumInt32(xs), refSum(xs); got != want {
			t.Fatalf("SumInt32 n=%d: got %d, want %d", n, got, want)
		}
	}
}

func TestMonotoneAndIndexOfInt32(t *testing.T) {
	for _, n := range []int{0, 1, 2, 3, 4, 5, 15, 16, 17, 19, 20, 21, 63, 64, 65, 84, 100, 1000} {
		desc := make([]int32, n)
		asc := make([]int32, n)
		for i := 0; i < n; i++ {
			desc[i] = int32(n - i)
			asc[i] = int32(i)
		}
		if !IsNonIncreasingInt32(desc) {
			t.Fatalf("IsNonIncreasingInt32 false on desc n=%d", n)
		}
		if !IsNonDecreasingInt32(asc) {
			t.Fatalf("IsNonDecreasingInt32 false on asc n=%d", n)
		}
		if n >= 2 {
			desc[n/2] = desc[n/2] + 5
			if IsNonIncreasingInt32(desc) {
				t.Fatalf("IsNonIncreasingInt32 missed break n=%d", n)
			}
			asc[n/2] = asc[n/2] - 5
			if IsNonDecreasingInt32(asc) {
				t.Fatalf("IsNonDecreasingInt32 missed break n=%d", n)
			}
		}
		for _, target := range []int32{0, 1, int32(n / 2), int32(n - 1), int32(n + 100), -5} {
			got := IndexOfInt32(asc, target)
			want := refIndexOf(asc, target)
			if got != want {
				t.Fatalf("IndexOfInt32 n=%d target=%d: got %d, want %d", n, target, got, want)
			}
			if ContainsInt32(asc, target) != (want >= 0) {
				t.Fatalf("ContainsInt32 mismatch n=%d target=%d", n, target)
			}
		}
		// Duplicate elements must return the lowest index.
		if n >= 4 {
			dups := make([]int32, n)
			for i := range dups {
				dups[i] = int32(i % 7)
			}
			for _, target := range []int32{0, 3, 6, 9} {
				if got, want := IndexOfInt32(dups, target), refIndexOf(dups, target); got != want {
					t.Fatalf("IndexOfInt32 dups n=%d target=%d: got %d, want %d", n, target, got, want)
				}
			}
		}
	}
}

func TestUTF8ASCIIAndAdvance(t *testing.T) {
	corpus := []string{
		"", "a", "abcdefgh", "abcdefghi",
		strings.Repeat("a", 63), strings.Repeat("a", 64), strings.Repeat("a", 65),
		strings.Repeat("a", 128) + "é",
		"é", "a😀é",
		strings.Repeat("a😀é", 200),
		strings.Repeat("日本語テスト", 300),
		strings.Repeat("hello world! ", 200) + "🎯",
		"\\xed\\xa0\\x80", "\\xed\\xb0\\x80", "\\xed\\xa0\\xbd\\xed\\xb8\\x80",
		"\\xed\\x9f\\xbf",
		"\\xe0\\x9f\\x80", "\\xf0\\x8f\\x80\\x80", "\\xf4\\x90\\x80\\x80",
		"\\xc0\\x80", "\\x80", "\\xff",
		strings.Repeat("a😀é", 30) + "\\xed\\xa0\\xbd\\xed\\xb8\\x80" + strings.Repeat("é", 40),
		strings.Repeat("a😀é", 30) + "\\xff" + strings.Repeat("é", 40),
	}
	for _, s := range corpus {
		if got, want := FirstNonASCII(s), refFirstNonASCII(s); got != want {
			t.Fatalf("FirstNonASCII(%q): got %d, want %d", s, got, want)
		}
		if IsASCII(s) != (refFirstNonASCII(s) == len(s)) {
			t.Fatalf("IsASCII mismatch")
		}
		if got, want := CountUTF8CodePoints(s), refCountUTF8(s); got != want {
			t.Fatalf("CountUTF8CodePoints(%q): got %d, want %d", s, got, want)
		}
		for _, limit := range []int64{-1, 0, 1, 2, 15, 16, 17, 31, 32, 33, 64, 100, 500, 1500, 100000} {
			goff, gmal := AdvanceUTF8CodePoints(s, limit)
			woff, wmal := refAdvanceUTF8(s, limit)
			if goff != woff || gmal != wmal {
				t.Fatalf("AdvanceUTF8CodePoints(len=%d, n=%d): got (%d,%v), want (%d,%v)", len(s), limit, goff, gmal, woff, wmal)
			}
		}
		for _, c := range []byte{'a', '!', 'z', 0, 0x80, 0xff} {
			gi, ga := IndexByteASCII(s, c)
			wi, wa := refIndexByteASCII(s, c)
			if gi != wi || ga != wa {
				t.Fatalf("IndexByteASCII(%q, %d): got (%d,%v), want (%d,%v)", s, c, gi, ga, wi, wa)
			}
		}
	}
	rng := rand.New(rand.NewSource(999))
	validRunes := []rune{'a', 'z', 0x7F, 0x80, 0x7FF, 0x800, 0xD7FF, 0xE000, 0xFFFF, 0x10000, 0x1F600, 0x10FFFF}
	for iter := 0; iter < 1500; iter++ {
		var b strings.Builder
		k := rng.Intn(120)
		for j := 0; j < k; j++ {
			b.WriteRune(validRunes[rng.Intn(len(validRunes))])
		}
		s := b.String()
		if got, want := FirstNonASCII(s), refFirstNonASCII(s); got != want {
			t.Fatalf("valid FirstNonASCII: got %d, want %d", got, want)
		}
		if got, want := CountUTF8CodePoints(s), refCountUTF8(s); got != want {
			t.Fatalf("valid CountUTF8CodePoints: got %d, want %d", got, want)
		}
		n := int64(rng.Intn(k + 5))
		goff, gmal := AdvanceUTF8CodePoints(s, n)
		woff, wmal := refAdvanceUTF8(s, n)
		if goff != woff || gmal != wmal {
			t.Fatalf("valid AdvanceUTF8CodePoints(n=%d): got (%d,%v), want (%d,%v)", n, goff, gmal, woff, wmal)
		}
	}
	for iter := 0; iter < 1500; iter++ {
		buf := make([]byte, rng.Intn(120))
		rng.Read(buf)
		s := string(buf)
		if got, want := FirstNonASCII(s), refFirstNonASCII(s); got != want {
			t.Fatalf("fuzz FirstNonASCII: got %d, want %d", got, want)
		}
		if got, want := CountUTF8CodePoints(s), refCountUTF8(s); got != want {
			t.Fatalf("fuzz CountUTF8CodePoints: got %d, want %d", got, want)
		}
		n := int64(rng.Intn(len(buf) + 5))
		goff, gmal := AdvanceUTF8CodePoints(s, n)
		woff, wmal := refAdvanceUTF8(s, n)
		if goff != woff || gmal != wmal {
			t.Fatalf("fuzz AdvanceUTF8CodePoints: got (%d,%v), want (%d,%v)", goff, gmal, woff, wmal)
		}
		c := byte(rng.Intn(256))
		gi, ga := IndexByteASCII(s, c)
		wi, wa := refIndexByteASCII(s, c)
		if gi != wi || ga != wa {
			t.Fatalf("fuzz IndexByteASCII: got (%d,%v), want (%d,%v)", gi, ga, wi, wa)
		}
	}
}

func TestWave6NumericSimdKernels(t *testing.T) {
	rng := rand.New(rand.NewSource(2026))
	lengths := []int{0, 1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 17, 24, 31, 32, 33, 63, 64, 65, 129}

	// 1. AxpyFloat64: exact bit-level match including NaN/Inf/alias/overlap
	for _, n := range lengths {
		dst := make([]float64, n)
		ref := make([]float64, n)
		src := make([]float64, n)
		for i := 0; i < n; i++ {
			dst[i] = (rng.Float64() - 0.5) * 100.0
			ref[i] = dst[i]
			src[i] = (rng.Float64() - 0.5) * 100.0
		}
		a := (rng.Float64() - 0.5) * 7.25
		AxpyFloat64(dst, src, a)
		for i := 0; i < n; i++ {
			ref[i] += a * src[i]
			if math.Float64bits(dst[i]) != math.Float64bits(ref[i]) {
				t.Fatalf("AxpyFloat64 n=%d i=%d: got %g (%x), want %g (%x)",
					n, i, dst[i], math.Float64bits(dst[i]), ref[i], math.Float64bits(ref[i]))
			}
		}
	}
	// Identical alias (dst == src) and partial overlaps (dst > src and dst < src)
	for _, shift := range []int{0, 1, -1, 2, -2, 3, -3} {
		buf := make([]float64, 40)
		ref := make([]float64, 40)
		for i := range buf {
			buf[i] = float64(i+1) * 0.375
			ref[i] = buf[i]
		}
		var d, s, rd, rs []float64
		if shift >= 0 {
			d, s = buf[shift:shift+25], buf[0:25]
			rd, rs = ref[shift:shift+25], ref[0:25]
		} else {
			d, s = buf[0:25], buf[-shift:-shift+25]
			rd, rs = ref[0:25], ref[-shift:-shift+25]
		}
		AxpyFloat64(d, s, 1.5)
		for i := 0; i < len(rd); i++ {
			rd[i] += 1.5 * rs[i]
		}
		for i := range buf {
			if math.Float64bits(buf[i]) != math.Float64bits(ref[i]) {
				t.Fatalf("AxpyFloat64 overlap shift=%d i=%d: got %g, want %g", shift, i, buf[i], ref[i])
			}
		}
	}

	// 2. SumInt64Wrap32, AddConstInt64Wrap32InPlace, AddConstInt32InPlace, WidenInt32ToInt64
	for _, n := range lengths {
		xs64 := make([]int64, n)
		xs64Copy := make([]int64, n)
		xs32 := make([]int32, n)
		xs32Copy := make([]int32, n)
		var refSum int64
		for i := 0; i < n; i++ {
			v := int64(int32(rng.Uint32()))
			if i%11 == 0 {
				v = int64(rng.Uint64()) // include non-canonical int64s!
			}
			xs64[i] = v
			xs64Copy[i] = v
			refSum += v
			v32 := int32(rng.Uint32())
			xs32[i] = v32
			xs32Copy[i] = v32
		}
		if got, want := SumInt64Wrap32(xs64), int64(int32(refSum)); got != want {
			t.Fatalf("SumInt64Wrap32 n=%d: got %d, want %d", n, got, want)
		}
		delta := int64(int32(rng.Uint32()))
		AddConstInt64Wrap32InPlace(xs64, delta)
		for i := 0; i < n; i++ {
			want := int64(int32(xs64Copy[i] + delta))
			if xs64[i] != want {
				t.Fatalf("AddConstInt64Wrap32InPlace n=%d i=%d: got %d, want %d", n, i, xs64[i], want)
			}
		}
		d32 := int32(rng.Uint32())
		AddConstInt32InPlace(xs32, d32)
		for i := 0; i < n; i++ {
			if xs32[i] != xs32Copy[i]+d32 {
				t.Fatalf("AddConstInt32InPlace n=%d i=%d: got %d, want %d", n, i, xs32[i], xs32Copy[i]+d32)
			}
		}
		widened := make([]int64, n)
		WidenInt32ToInt64(widened, xs32Copy)
		for i := 0; i < n; i++ {
			if widened[i] != int64(xs32Copy[i]) {
				t.Fatalf("WidenInt32ToInt64 n=%d i=%d: got %d, want %d", n, i, widened[i], int64(xs32Copy[i]))
			}
		}
	}

	// 3. AllInt32 & AllInt21 edge cases + fuzz
	for _, n := range lengths {
		s32 := make([]int64, n)
		s21 := make([]int64, n)
		for i := 0; i < n; i++ {
			s32[i] = int64(int32(rng.Uint32()))
			s21[i] = int64(rng.Intn(1<<22) - (1 << 21))
		}
		if !AllInt32(s32) {
			t.Fatalf("AllInt32 false on valid int32s n=%d", n)
		}
		if !AllInt21(s21) {
			t.Fatalf("AllInt21 false on valid int21s n=%d", n)
		}
		if n > 0 {
			for _, pos := range []int{0, n / 2, n - 1} {
				for _, bad := range []int64{math.MaxInt32 + 1, math.MinInt32 - 1, math.MaxInt64, math.MinInt64} {
					orig := s32[pos]
					s32[pos] = bad
					if AllInt32(s32) {
						t.Fatalf("AllInt32 missed %d at pos=%d n=%d", bad, pos, n)
					}
					s32[pos] = orig
				}
				for _, bad := range []int64{1 << 21, -(1 << 21) - 1, math.MaxInt32, math.MinInt32, math.MaxInt64} {
					orig := s21[pos]
					s21[pos] = bad
					if AllInt21(s21) {
						t.Fatalf("AllInt21 missed %d at pos=%d n=%d", bad, pos, n)
					}
					s21[pos] = orig
				}
			}
		}
	}
	// Exact boundary values for AllInt32 & AllInt21
	if !AllInt32([]int64{math.MinInt32, math.MaxInt32, 0, -1, 1}) {
		t.Fatalf("AllInt32 boundary failure")
	}
	if !AllInt21([]int64{-(1 << 21), (1 << 21) - 1, 0, -1, 1}) {
		t.Fatalf("AllInt21 boundary failure")
	}

	// 4. ArgMinDistSq2DFloat64: exact tie-breaking, NaN, Inf, fuzz
	for _, n := range lengths {
		cx := make([]float64, n)
		cy := make([]float64, n)
		for i := 0; i < n; i++ {
			cx[i] = float64(rng.Intn(20)-10) * 0.5
			cy[i] = float64(rng.Intn(20)-10) * 0.5
		}
		px, py := 1.25, -2.75
		bestC0, bestD0 := int64(99), 1e18
		refC, refD := bestC0, bestD0
		for i := 0; i < n; i++ {
			dx := px - cx[i]
			dy := py - cy[i]
			d := dx*dx + dy*dy
			if d < refD {
				refD = d
				refC = int64(i)
			}
		}
		if got := ArgMinDistSq2DFloat64(px, py, cx, cy, bestC0, bestD0); got != refC {
			t.Fatalf("ArgMinDistSq2DFloat64 n=%d: got %d, want %d", n, got, refC)
		}
	}
	// NaN bestD must never update; NaN point must be skipped; exact ties keep lowest index
	cxTie := []float64{1, 1, 1, 1, 0, 0, 1, 1}
	cyTie := []float64{0, 0, 0, 0, 0, 0, 0, 0}
	if got := ArgMinDistSq2DFloat64(0, 0, cxTie, cyTie, 77, math.NaN()); got != 77 {
		t.Fatalf("ArgMinDistSq2DFloat64 NaN bestD: got %d, want 77", got)
	}
	if got := ArgMinDistSq2DFloat64(0, 0, cxTie, cyTie, 77, 1e9); got != 4 {
		t.Fatalf("ArgMinDistSq2DFloat64 tie: got %d, want 4", got)
	}
	// Explicitly exercise 8-byte (non-16-byte) aligned float64 sub-slices for SSE2 MOVUPD safety
	if got := ArgMinDistSq2DFloat64(0, 0, cxTie[1:], cyTie[1:], 77, 1e9); got != 3 {
		t.Fatalf("ArgMinDistSq2DFloat64 unaligned sub-slice tie: got %d, want 3", got)
	}
	cxNaN := []float64{math.NaN(), 5, math.NaN(), 2, math.NaN(), 1, 1}
	cyNaN := []float64{0, 0, 0, 0, 0, 0, 0}
	if got := ArgMinDistSq2DFloat64(0, 0, cxNaN, cyNaN, 77, 1e9); got != 5 {
		t.Fatalf("ArgMinDistSq2DFloat64 NaN elems: got %d, want 5", got)
	}
	if got := ArgMinDistSq2DFloat64(0, 0, cxNaN[1:], cyNaN[1:], 77, 1e9); got != 4 {
		t.Fatalf("ArgMinDistSq2DFloat64 unaligned NaN elems: got %d, want 4", got)
	}

	// 5. FillInt64: lengths around NEON/SSE2 boundaries, negative & full 64-bit values, sentinel preservation
	fillVals := []int64{0, -1, 1, 42, math.MinInt64, math.MaxInt64, 0x123456789abcdef}
	for _, n := range []int{0, 1, 2, 3, 4, 7, 8, 9, 15, 16, 17, 31, 32, 33, 63, 64, 65, 1000} {
		for _, off := range []int{1, 2} {
			for _, v := range fillVals {
				backing := make([]int64, n+4)
				const sentinel = int64(0x5a5a5a5a5a5a5a5a)
				for i := range backing {
					backing[i] = sentinel
				}
				dst := backing[off : off+n]
				FillInt64(dst, v)
				for i := 0; i < off; i++ {
					if backing[i] != sentinel {
						t.Fatalf("FillInt64 clobbered leading sentinel at n=%d off=%d v=%d", n, off, v)
					}
				}
				for i := off + n; i < len(backing); i++ {
					if backing[i] != sentinel {
						t.Fatalf("FillInt64 clobbered trailing sentinel at n=%d off=%d v=%d", n, off, v)
					}
				}
				for i := 0; i < n; i++ {
					if dst[i] != v {
						t.Fatalf("FillInt64 n=%d off=%d v=%d at i=%d: got %d", n, off, v, i, dst[i])
					}
				}
			}
		}
	}
}
`;

test('SIMD (arm64/amd64 Go 1.27+) and generic fallback kernels match scalar oracles, pass vet/race and cross-compile everywhere', t => {
  const dir = mkdtempSync(join(tmpdir(), 'gopurs-simd-kernels-'));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  mkdirSync(join(dir, 'gopurs_runtime'));
  writeFileSync(join(dir, 'go.mod'), 'module gopurs/output\n\ngo 1.22\n');
  writeFileSync(join(dir, 'gopurs_runtime/runtime.go'), canonicalRuntimeSource());
  for (const name of simdFiles) {
    copyFileSync(new URL(name, runtimeDir), join(dir, 'gopurs_runtime', name));
  }
  writeFileSync(join(dir, 'gopurs_runtime/kernels_test.go'), kernelTestSource);

  const canRunAmd64Rosetta =
    process.platform === 'darwin' &&
    process.arch === 'arm64' &&
    existsSync('/Library/Apple/usr/libexec/oah/libRosettaRuntime');
  for (const [label, args, envExtra] of [
    ['go vet', ['vet', './gopurs_runtime'], {}],
    ['go vet (linux/amd64)', ['vet', './gopurs_runtime'], { GOOS: 'linux', GOARCH: 'amd64' }],
    ['go vet (linux/arm64)', ['vet', './gopurs_runtime'], { GOOS: 'linux', GOARCH: 'arm64' }],
    ['go test -race (native)', ['test', '-race', '-count=1', './gopurs_runtime'], {}],
    ...(canRunAmd64Rosetta
      ? [['go test (amd64 via Rosetta)', ['test', '-count=1', './gopurs_runtime'], { GOARCH: 'amd64' }]]
      : []),
    ['cross linux/arm64', ['build', './gopurs_runtime'], { GOOS: 'linux', GOARCH: 'arm64' }],
    ['cross linux/amd64', ['build', './gopurs_runtime'], { GOOS: 'linux', GOARCH: 'amd64' }],
    ['cross linux/riscv64', ['build', './gopurs_runtime'], { GOOS: 'linux', GOARCH: 'riscv64' }],
    ['cross js/wasm', ['build', './gopurs_runtime'], { GOOS: 'js', GOARCH: 'wasm' }],
  ]) {
    const res = spawnSync('go', args, {
      cwd: dir,
      encoding: 'utf8',
      timeout: 60000,
      env: { ...process.env, GOWORK: 'off', ...envExtra },
    });
    assert.equal(res.status, 0, `${label}:\n${res.stdout}\n${res.stderr}`);
  }

  // Also test the pure-Go fallback (simd_generic.go) directly as Go <= 1.26 / non-SIMD targets do.
  const genericDir = mkdtempSync(join(tmpdir(), 'gopurs-simd-generic-'));
  t.after(() => rmSync(genericDir, { recursive: true, force: true }));
  mkdirSync(join(genericDir, 'gopurs_runtime'));
  writeFileSync(join(genericDir, 'go.mod'), 'module gopurs/output\n\ngo 1.22\n');
  writeFileSync(join(genericDir, 'gopurs_runtime/runtime.go'), canonicalRuntimeSource());
  const genericSrc = readFileSync(new URL('simd_generic.go', runtimeDir), 'utf8')
    .replace(/^\/\/go:build .*$/m, '');
  writeFileSync(join(genericDir, 'gopurs_runtime/simd_generic.go'), genericSrc);
  writeFileSync(join(genericDir, 'gopurs_runtime/kernels_test.go'), kernelTestSource);

  const genericRes = spawnSync('go', ['test', '-race', '-count=1', './gopurs_runtime'], {
    cwd: genericDir,
    encoding: 'utf8',
    timeout: 60000,
    env: { ...process.env, GOWORK: 'off' },
  });
  assert.equal(genericRes.status, 0, `pure-Go fallback:\n${genericRes.stdout}\n${genericRes.stderr}`);
});
