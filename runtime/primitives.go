package gopurs_runtime

import (
	"math"
	"unsafe"
)

func Int(v int64) Value {
	return Value{Type: TypeInt, IntVal: v}
}

// Int storage also carries the unsigned result of >>> and the boundary
// quotient bottom / -1. Coerce at the same operations as the JS Prelude,
// rather than narrowing every stored value.
func IntNegate(a int64) int64 { return int64(-int32(a)) }

func IntAdd(a, b int64) int64 { return int64(int32(a + b)) }

func IntSub(a, b int64) int64 { return int64(int32(a - b)) }

func IntMul(a, b int64) int64 {
	if uint64((a+(1<<26))|(b+(1<<26))) < 1<<27 {
		return int64(int32(a * b))
	}
	return IntMulSlow(a, b)
}

// IntMulExact32 computes PureScript Int.mul when callers have already proved
// both operands lie in [-2^31, 2^31]. Then a*b never overflows int64 and is
// exact in IEEE-754 float64 whenever |a*b| <= 2^53.
func IntMulExact32(a, b int64) int64 {
	if uint64(a*b+(1<<53)) <= 2<<53 {
		return int64(int32(a * b))
	}
	return IntMulSlow(a, b)
}

// IntMulGuardedLeft computes PureScript Int.mul when b has a small known
// magnitude so the fast path only checks a against [-limit, limit].
// Using a plain helper instead of an inline Go func literal keeps callers inlineable.
func IntMulGuardedLeft(a, b, limit int64) int64 {
	if uint64(a+limit) <= uint64(limit)<<1 {
		return int64(int32(a * b))
	}
	return IntMulSlow(a, b)
}

// IntMulGuardedRight computes PureScript Int.mul when a has a small known
// magnitude so the fast path only checks b against [-limit, limit].
func IntMulGuardedRight(a, b, limit int64) int64 {
	if uint64(b+limit) <= uint64(limit)<<1 {
		return int64(int32(a * b))
	}
	return IntMulSlow(a, b)
}

func intMulSlow(a, b int64) int64 {
	return IntMulSlow(a, b)
}

//go:noinline
func IntMulSlow(a, b int64) int64 {
	if int64(int32(a)) == a && int64(int32(b)) == b {
		p := a * b
		if uint64(p+(1<<53)) <= (2 << 53) {
			return int64(int32(p))
		}
	}
	// The reference Prelude uses (a * b) | 0: Number multiplication rounds
	// before ToInt32. An exact integer product (or Math.imul) differs near
	// the bounds. Extract trunc(float64(a)*float64(b)) mod 2^32 directly from
	// IEEE-754 bits instead of calling math.Mod.
	f := float64(a) * float64(b)
	bits := math.Float64bits(f)
	exp := int((bits>>52)&0x7ff) - 1023
	if exp < 0 || exp >= 84 {
		return 0
	}
	mant := (bits & ((1 << 52) - 1)) | (1 << 52)
	var mag uint32
	if exp <= 52 {
		mag = uint32(mant >> uint(52-exp))
	} else {
		mag = uint32(mant << uint(exp-52))
	}
	if (bits >> 63) != 0 {
		mag = -mag
	}
	return int64(int32(mag))
}

func IntBitNot(a int64) int64 { return int64(^int32(a)) }

func IntBitAnd(a, b int64) int64 { return int64(int32(a) & int32(b)) }

func IntBitOr(a, b int64) int64 { return int64(int32(a) | int32(b)) }

func IntBitXor(a, b int64) int64 { return int64(int32(a) ^ int32(b)) }

func IntShl(a, b int64) int64 { return int64(int32(a) << (uint32(b) & 31)) }

func IntShr(a, b int64) int64 { return int64(int32(a) >> (uint32(b) & 31)) }

func IntZshr(a, b int64) int64 { return int64(int32(uint32(a) >> (uint32(b) & 31))) }

// PureScript uses Euclidean division: a non-negative remainder, and zero
// for both division and modulo by zero. Go instead truncates toward zero.
func IntDiv(a, b int64) int64 {
	if b == 0 {
		return 0
	}
	q := a / b
	if a%b < 0 {
		if b > 0 {
			q--
		} else {
			q++
		}
	}
	return q
}

func IntMod(a, b int64) int64 {
	if b == 0 {
		return 0
	}
	r := a % b
	if r < 0 {
		if b > 0 {
			r += b
		} else {
			r -= b
		}
	}
	return r
}

// Constant positive divisor fast paths (0 < b <= 0x7fffffff). Using uint32 for
// non-negative int32 inputs lets Go emit 32-bit UMULL/LSR magic-constant
// division without a zero-divisor check or signed Euclidean adjustment.
func IntModPos32(a, b int32) int32 {
	if a >= 0 {
		return int32(uint32(a) % uint32(b))
	}
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

// IntModPos64 computes Euclidean a mod b for a positive int32 constant b
// (0 < b <= 0x7fffffff). For non-negative inputs in [0, 4*b), the common
// modular accumulation range (acc + x, 2*acc + x, 3*acc + x), two branchless
// CSEL subtractions avoid division latency and branch mispredictions.
func IntModPos64(a, b int64) int64 {
	if uint64(a) < uint64(b)<<2 {
		b2 := b << 1
		if a >= b2 {
			a -= b2
		}
		if a >= b {
			a -= b
		}
		return a
	}
	if uint64(a) <= 0x7fffffff {
		return int64(uint32(a) % uint32(b))
	}
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}

func IntDivPos32(a, b int32) int32 {
	if a >= 0 {
		return int32(uint32(a) / uint32(b))
	}
	q := a / b
	if a%b < 0 {
		q--
	}
	return q
}

func IntDivPos64(a, b int64) int64 {
	if uint64(a) <= 0x7fffffff {
		return int64(uint32(a) / uint32(b))
	}
	q := a / b
	if a%b < 0 {
		q--
	}
	return q
}

// IntModZero reports whether IntMod(a, b) == 0. For any b != 0, Euclidean
// remainder adjustment can never turn a non-zero truncated remainder into 0.
func IntModZero(a, b int64) bool {
	return b == 0 || a%b == 0
}

// Divisor32 precomputes the Lemire (2019) reciprocal for a loop-invariant
// signed 32-bit divisor so repeated exact divisibility tests (x mod d == 0)
// replace hardware division with one 64-bit multiply and compare. Exact for
// every int32 pair (x, d), including MinInt32, negative values, and d == 0.
type Divisor32 struct {
	c       uint64
	special uint8 // 0: |d| >= 2, 1: d in {-1, 0, 1}, 2: d == MinInt32
}

func NewDivisor32(d int32) Divisor32 {
	if d >= -1 && d <= 1 {
		return Divisor32{special: 1}
	}
	if d == -2147483648 {
		return Divisor32{special: 2}
	}
	u := uint64(d)
	if d < 0 {
		u = uint64(-d)
	}
	return Divisor32{c: ^uint64(0)/u + 1}
}

func (d Divisor32) Divides(x int32) bool {
	if d.special != 0 {
		if d.special == 1 {
			return true
		}
		return x == 0 || x == -2147483648
	}
	m := x >> 31
	u := uint64(uint32((x ^ m) - m))
	return u*d.c < d.c
}

func Float(v float64) Value {
	return Value{Type: TypeFloat, IntVal: int64(math.Float64bits(v))}
}

func NegativeZero() float64 {
	return math.Copysign(0, -1)
}

func Bool(v bool) Value {
	var i int64 = 0
	if v {
		i = 1
	}
	return Value{Type: TypeBool, IntVal: i}
}

func FloatAdd(a, b Value) Value {
	return Float(math.Float64frombits(uint64(a.IntVal)) + math.Float64frombits(uint64(b.IntVal)))
}

func FloatSub(a, b Value) Value {
	return Float(math.Float64frombits(uint64(a.IntVal)) - math.Float64frombits(uint64(b.IntVal)))
}

func FloatMul(a, b Value) Value {
	return Float(math.Float64frombits(uint64(a.IntVal)) * math.Float64frombits(uint64(b.IntVal)))
}

func FloatDiv(a, b Value) Value {
	return Float(math.Float64frombits(uint64(a.IntVal)) / math.Float64frombits(uint64(b.IntVal)))
}

func FloatNeg(a Value) Value { return Float(-math.Float64frombits(uint64(a.IntVal))) }

func FloatEq(a, b Value) Value {
	return Bool(math.Float64frombits(uint64(a.IntVal)) == math.Float64frombits(uint64(b.IntVal)))
}

func FloatNeq(a, b Value) Value {
	return Bool(math.Float64frombits(uint64(a.IntVal)) != math.Float64frombits(uint64(b.IntVal)))
}

func FloatLt(a, b Value) Value {
	return Bool(math.Float64frombits(uint64(a.IntVal)) < math.Float64frombits(uint64(b.IntVal)))
}

func FloatLte(a, b Value) Value {
	return Bool(math.Float64frombits(uint64(a.IntVal)) <= math.Float64frombits(uint64(b.IntVal)))
}

func FloatGt(a, b Value) Value {
	return Bool(math.Float64frombits(uint64(a.IntVal)) > math.Float64frombits(uint64(b.IntVal)))
}

func FloatGte(a, b Value) Value {
	return Bool(math.Float64frombits(uint64(a.IntVal)) >= math.Float64frombits(uint64(b.IntVal)))
}

func Zshr(a Value, b Value) Value {
	return Int(IntZshr(a.IntVal, b.IntVal))
}

func Shl(a Value, b Value) Value {
	return Int(IntShl(a.IntVal, b.IntVal))
}

func Shr(a Value, b Value) Value {
	return Int(IntShr(a.IntVal, b.IntVal))
}

func BitAnd(a Value, b Value) Value {
	return Int(IntBitAnd(a.IntVal, b.IntVal))
}

func BitOr(a Value, b Value) Value {
	return Int(IntBitOr(a.IntVal, b.IntVal))
}

func BitXor(a Value, b Value) Value {
	return Int(IntBitXor(a.IntVal, b.IntVal))
}

var (
	emptyValueSlice   = []Value{}
	emptyByteSlice    = []byte{}
	emptyInt32Slice   = []int32{}
	emptyInt64Slice   = []int64{}
	emptyStringSlice  = []string{}
	emptyFloat64Slice = []float64{}
)

func ValueSlice(v Value) []Value {
	if v.UnsafePtr == nil {
		return emptyValueSlice
	}
	if v.Type == TypeTypedArray {
		return arrayValuesSlow(v)
	}
	return *(*[]Value)(v.UnsafePtr)
}

func ByteSlice(v Value) []byte {
	if v.IntVal <= 0 || v.UnsafePtr == nil {
		return emptyByteSlice
	}
	return unsafe.Slice((*byte)(v.UnsafePtr), int(v.IntVal))
}

func Int32Slice(v Value) []int32 {
	if v.IntVal <= 0 || v.UnsafePtr == nil {
		return emptyInt32Slice
	}
	return unsafe.Slice((*int32)(v.UnsafePtr), int(v.IntVal))
}

func Int64Slice(v Value) []int64 {
	if v.IntVal <= 0 || v.UnsafePtr == nil {
		return emptyInt64Slice
	}
	return unsafe.Slice((*int64)(v.UnsafePtr), int(v.IntVal))
}

func StringSlice(v Value) []string {
	if v.IntVal <= 0 || v.UnsafePtr == nil {
		return emptyStringSlice
	}
	return unsafe.Slice((*string)(v.UnsafePtr), int(v.IntVal))
}

func Float64Slice(v Value) []float64 {
	if v.IntVal <= 0 || v.UnsafePtr == nil {
		return emptyFloat64Slice
	}
	return unsafe.Slice((*float64)(v.UnsafePtr), int(v.IntVal))
}

// intClampFloat implements PureScript Data.Int.unsafeClamp semantics:
// non-finite values (NaN, +Inf, -Inf) return 0, while finite values outside
// the int32 range still clamp to 2147483647 / -2147483648.
func intClampFloat(v float64) int64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	if v >= 2147483647.0 {
		return 2147483647
	}
	if v <= -2147483648.0 {
		return -2147483648
	}
	return int64(int32(v))
}

// ComparingKeyInt / ComparingKeyString / ComparingKeyFloat tag a canonical
// Data.Ord.comparing comparator (`comparing f` specialized on ordInt / ordString /
// ordNumber) so Array.sortBy / sortWith can perform an O(N)-projection
// Schwarzian decorate-sort-undecorate without re-evaluating f on every comparison.

// NumberPow implements ECMAScript Math.pow semantics (IEEE-754 except
// pow(1, NaN) == NaN and pow(+/-1, +/-Inf) == NaN, matching PureScript/JS).
func NumberPow(a, b float64) float64 {
	if math.IsNaN(b) {
		return math.NaN()
	}
	if (a == 1 || a == -1) && math.IsInf(b, 0) {
		return math.NaN()
	}
	return math.Pow(a, b)
}

// NumberRound implements ECMAScript Math.round semantics (round half toward
// +Inf, preserving -0.0 on [-0.5, -0.0], exact at 0.5 - 2^-54 and |x| >= 2^52).
func NumberRound(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) || x == 0 {
		return x
	}
	if x >= -0.5 && x < 0 {
		return math.Copysign(0, -1)
	}
	const two52 = 4503599627370496.0
	if x >= two52 || x <= -two52 {
		return x
	}
	f := math.Floor(x)
	if x-f >= 0.5 {
		return f + 1
	}
	return f
}

func IntFloor(n float64) int64 {
	return intClampFloat(math.Floor(n))
}

func IntCeil(n float64) int64 {
	return intClampFloat(math.Ceil(n))
}

func IntRound(n float64) int64 {
	return intClampFloat(NumberRound(n))
}
