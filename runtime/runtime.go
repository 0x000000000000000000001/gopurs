package gopurs_runtime

import (
	"bytes"
	"context"
	"encoding/binary"
	"math"
	"math/bits"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"
	"unsafe"
)

func rtItoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var buf [24]byte
	i := len(buf)
	neg := n < 0
	var u uint64
	if neg {
		u = uint64(-n)
	} else {
		u = uint64(n)
	}
	for u > 0 {
		i--
		buf[i] = byte('0' + u%10)
		u /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

var EventLoop sync.WaitGroup

// Keep the published *any reference envelope. A private payload lets new
// writes replace Value fields without allocating another boxed interface.
// Legacy writes may replace the payload; the next new write promotes it again.
type stValueCell struct{ value Value }

func NewSTRef(value Value) Value {
	var cell any = &stValueCell{value}
	return Any(&cell)
}

func ReadSTRef(ref Value) Value {
	return AnyToValue(*ref.PtrVal().(*any))
}

func WriteSTRef(ref, value Value) Value {
	slot := ref.PtrVal().(*any)
	if cell, ok := (*slot).(*stValueCell); ok {
		cell.value = value
	} else {
		*slot = &stValueCell{value}
	}
	return value
}

func Retain() {
	EventLoop.Add(1)
}

func Release() {
	EventLoop.Done()
}

func EventLoopWait() {
	EventLoop.Wait()
}

// FFIContext lets generated wrappers name the standard context type without
// introducing an import that could collide with imports in handwritten Go.
type FFIContext = context.Context

// EffectFnAff is the compiler's adapter for ordinary Go operations. Constructing
// the value does not start work. Each installation starts a fresh operation and
// returns its canceler without waiting for a blocking call to finish.
//
// Cancellation stops delivery and cancels the operation's context. An operation
// that ignores its context may continue running. It owns any resources it does
// not deliver; the adapter never guesses a destructor for a late result. Use an
// acquisition/release bracket when ownership must survive cancellation.
//
// Only error results enter the failure callback. A typed nil error retains Go's
// non-nil interface semantics. Panics are deliberately not recovered here.
func EffectFnAff(run func(context.Context) (Value, error)) Value {
	return EffectFnAffAcquire(func(ctx context.Context) (Value, func(), error) {
		value, err := run(ctx)
		return value, nil, err
	})
}

// EffectFnAffAcquire adds an explicit release function for acquired results.
// A non-nil release is called once on error or when cancellation wins before
// delivery. Successful delivery transfers ownership to the caller and does not
// call release; an application's normal bracket/close remains responsible.
// Release runs in the worker after the operation returns, even when the caller
// has already stopped waiting. Its panics retain ordinary Go panic semantics.
func EffectFnAffAcquire(run func(context.Context) (Value, func(), error)) Value {
	return Func2(func(onError, onSuccess Value) Value {
		operation := newFFIAffOperation(onError, onSuccess)
		go operation.runAcquire(run)
		return Func3(func(reason, _ Value, onCanceled Value) Value {
			delivered := operation.stop(reason)
			if delivered == nil {
				Apply(onCanceled, Value{})
			} else {
				select {
				case <-delivered:
					Apply(onCanceled, Value{})
				default:
					// A callback may invoke its own canceler. Return from the
					// call immediately, but acknowledge only after publication.
					go func() { <-delivered; Apply(onCanceled, Value{}) }()
				}
			}
			return Value{}
		})
	})
}

// pending -> completed or canceled is the single arbitration point. Callback
// delivery belongs to the winning completion, including when cancellation is
// requested while that callback is already executing.
type ffiAffOperation struct {
	state     atomic.Uint32
	ctx       context.Context
	cancel    context.CancelCauseFunc
	delivered chan struct{}
	onError   Value
	onSuccess Value
}

func newFFIAffOperation(onError, onSuccess Value) *ffiAffOperation {
	ctx, cancel := context.WithCancelCause(context.Background())
	return &ffiAffOperation{ctx: ctx, cancel: cancel, delivered: make(chan struct{}), onError: onError, onSuccess: onSuccess}
}

func (operation *ffiAffOperation) run(run func(context.Context) (Value, error)) {
	operation.runAcquire(func(ctx context.Context) (Value, func(), error) {
		value, err := run(ctx)
		return value, nil, err
	})
}

func (operation *ffiAffOperation) runAcquire(run func(context.Context) (Value, func(), error)) {
	defer func() {
		operation.cancel(nil)
		close(operation.delivered)
	}()
	if operation.state.Load() != 0 {
		return
	}
	value, release, err := run(operation.ctx)
	if err != nil && release != nil {
		release()
		release = nil
	}
	if !operation.state.CompareAndSwap(0, 1) {
		if release != nil {
			release()
		}
		return
	}
	if err != nil {
		Apply(operation.onError, Box(err))
	} else {
		Apply(operation.onSuccess, value)
	}
}

func (operation *ffiAffOperation) stop(reason Value) <-chan struct{} {
	if operation.state.CompareAndSwap(0, 2) {
		var cause error
		if reason.Type != 0 {
			cause = Unbox[error](reason)
		}
		operation.cancel(cause)
	} else if operation.state.Load() == 1 {
		// Completion already owns the result. Acknowledge cancellation only
		// after its callback has published it, so Aff cannot abandon ownership
		// between this adapter's arbitration and its own callback boundary.
		return operation.delivered
	}
	return nil
}

var StructGetters = map[int64]func(unsafe.Pointer, string) Value{}

type valueDictLayout struct {
	Rc uint32
	V0 Value
}

const (
	valueDictBaseOffset  = unsafe.Offsetof(valueDictLayout{}.V0)
	valueDictFieldStride = unsafe.Sizeof(Value{})
)

type valueDictMeta struct {
	name   string
	fields []string
}

var StructValueDicts = map[int64]valueDictMeta{}

func BoxStructPtrSlice[T any](arr []*T, tag int64) Value {
	boxed := make([]Value, len(arr))
	for i, v := range arr {
		boxed[i] = Value{Type: TypeConstructor, IntVal: tag, UnsafePtr: unsafe.Pointer(v)}
	}
	return Array(boxed)
}

func UnboxStructPtrSlice[T any](v Value) []*T {
	arr := ArrayValues(v)
	out := make([]*T, len(arr))
	for i, elem := range arr {
		out[i] = CoerceToStruct[T](elem)
	}
	return out
}

func BoxReboxedStructPtrSlice[Src any, Dst any](arr []*Src, tag int64, rebox func(*Src) *Dst) Value {
	boxed := make([]Value, len(arr))
	for i, v := range arr {
		boxed[i] = Value{Type: TypeConstructor, IntVal: tag, UnsafePtr: unsafe.Pointer(rebox(v))}
	}
	return Array(boxed)
}

func UnboxReboxedStructPtrSlice[Src any, Dst any](v Value, rebox func(*Src) *Dst) []*Dst {
	arr := ArrayValues(v)
	out := make([]*Dst, len(arr))
	for i, elem := range arr {
		out[i] = rebox(CoerceToStruct[Src](elem))
	}
	return out
}

func MapBoxSlice[T any](arr []T, fn func(T) Value) Value {
	boxed := make([]Value, len(arr))
	for i, v := range arr {
		boxed[i] = fn(v)
	}
	return Array(boxed)
}

// ArraySnocVal appends an already-boxed Value to a boxed array Value without
// unboxing or re-boxing the existing elements.
func ArraySnocVal(arrVal Value, elem Value) Value {
	src := ArrayValues(arrVal)
	n := len(src)
	out := make([]Value, n+1)
	copy(out, src)
	out[n] = elem
	return Array(out)
}

type typedArrayOps interface {
	get(i int) Value
	vals() []Value
	sliceCap(n int) Value
	ptr() unsafe.Pointer
}

type typedArrayBox[T any] struct {
	ops        typedArrayOps
	xs         []T
	boxElem    func(T) Value
	cachedVals atomic.Pointer[[]Value]
}

func (b *typedArrayBox[T]) get(i int) Value {
	return b.boxElem(b.xs[i])
}

func (b *typedArrayBox[T]) vals() []Value {
	if p := b.cachedVals.Load(); p != nil {
		return *p
	}
	out := make([]Value, len(b.xs))
	for i, v := range b.xs {
		out[i] = b.boxElem(v)
	}
	b.cachedVals.Store(&out)
	return out
}

func (b *typedArrayBox[T]) sliceCap(n int) Value {
	if n <= 0 {
		return Value{Type: TypeArray, UnsafePtr: unsafe.Pointer(&emptyValueSlice)}
	}
	if n >= len(b.xs) {
		return Value{Type: TypeTypedArray, IntVal: int64(len(b.xs)), UnsafePtr: unsafe.Pointer(&b.ops)}
	}
	return BoxTypedSlice(b.xs[:n:n], b.boxElem)
}

func (b *typedArrayBox[T]) ptr() unsafe.Pointer {
	return unsafe.Pointer(unsafe.SliceData(b.xs))
}

func BoxTypedSlice[T any](xs []T, boxElem func(T) Value) Value {
	if len(xs) == 0 {
		return Value{Type: TypeArray, UnsafePtr: unsafe.Pointer(&emptyValueSlice)}
	}
	clipped := xs[:len(xs):len(xs)]
	b := &typedArrayBox[T]{xs: clipped, boxElem: boxElem}
	b.ops = b
	return Value{Type: TypeTypedArray, IntVal: int64(len(clipped)), UnsafePtr: unsafe.Pointer(&b.ops)}
}

func TryUnboxTypedSlice[T any](v Value) ([]T, bool) {
	if v.Type == TypeTypedArray && v.UnsafePtr != nil {
		if b, ok := (*(*typedArrayOps)(v.UnsafePtr)).(*typedArrayBox[T]); ok {
			return b.xs, true
		}
	}
	if v.Type == TypeArray && (v.UnsafePtr == nil || len(*(*[]Value)(v.UnsafePtr)) == 0) {
		return make([]T, 0), true
	}
	return nil, false
}

// BorrowTypedSlice returns a zero-copy []T view when v carries a TypeTypedArray
// of T, falling back to unboxing v's boxed []Value elements otherwise.
func BorrowTypedSlice[T any](v Value, unbox func(Value) T) []T {
	if s, ok := TryUnboxTypedSlice[T](v); ok {
		return s
	}
	arr := ArrayValues(v)
	if len(arr) == 0 {
		return nil
	}
	out := make([]T, len(arr))
	for i, elem := range arr {
		out[i] = unbox(elem)
	}
	return out
}

func ArraySnocTyped[T any](arrVal Value, elem T, boxElem func(T) Value) Value {
	if arrVal.Type == TypeTypedArray && arrVal.UnsafePtr != nil {
		if b, ok := (*(*typedArrayOps)(arrVal.UnsafePtr)).(*typedArrayBox[T]); ok {
			n := len(b.xs)
			out := make([]T, n+1)
			copy(out, b.xs)
			out[n] = elem
			return BoxTypedSlice(out, boxElem)
		}
	}
	if arrVal.Type == TypeArray && (arrVal.UnsafePtr == nil || len(*(*[]Value)(arrVal.UnsafePtr)) == 0) {
		return BoxTypedSlice([]T{elem}, boxElem)
	}
	return ArraySnocVal(arrVal, boxElem(elem))
}

func RegisterValueDict(tag int64, name string, fields ...string) {
	StructValueDicts[tag] = valueDictMeta{name: name, fields: fields}
}

func readValueDictField(ptr unsafe.Pointer, name string, fields []string, key string) Value {
	for i, f := range fields {
		if f == key {
			return *(*Value)(unsafe.Add(ptr, valueDictBaseOffset+uintptr(i)*valueDictFieldStride))
		}
	}
	panic("Key not found in dictionary " + name + ": " + key)
}

type structGetterSlot struct {
	tag    int64
	fn     func(unsafe.Pointer, string) Value
	name   string
	fields []string
}

var structGetterFast [2048]atomic.Pointer[structGetterSlot]

const (
	TypeFunc         = 1
	TypeFunc2        = 2
	TypeFunc3        = 3
	TypeFunc4        = 4
	TypeFunc5        = 5
	TypeInt          = 6
	TypeString       = 7
	TypeRecord       = 8
	TypeConstructor  = 9
	TypeFloat        = 10
	TypeBool         = 11
	TypeArray        = 12
	TypeAny          = 13
	TypeFunc6        = 14
	TypeFunc7        = 15
	TypeFunc8        = 16
	TypeFunc9        = 17
	TypeFunc10       = 18
	TypeRecord0      = 19
	TypeRecord1      = 20
	TypeRecord2      = 21
	TypeRecord3      = 22
	TypeRecord4      = 23
	TypeRecord5      = 24
	TypeRecordData   = 25
	TypeFunc11       = 26
	TypeFunctionData = 27
	TypeIntArray       = 28
	TypeInt32Array     = 29
	TypeStringArray    = 30
	TypeCountedIntIter = 31
	TypeIntAddFunc     = 32
	TypeFloatArray     = 33
	TypeSTArray        = 34
	TypeObject         = 35
	TypeOrdMap         = 36
	TypeLazy           = 37
	TypeLazyInt        = 38
	TypeLazyFloat      = 39
	TypeLazyBool       = 40
	TypeLazyString     = 41
	TypeObjectTable    = 42
	TypeLazyStep       = 43
	TypeRecord2Int32   = 44
	TypeIntFnChain     = 45
	TypeTypedArray     = 46
	TypeFuncCapInt     = 47
)

// We do not add FloatVal or BoolVal fields to keep the struct size minimal.
// Floats are packed into IntVal using math.Float64bits, and Bools are mapped to 1/0 in IntVal.
// Adding more fields would increase the struct size and reduce pass-by-value performance.
type Value struct {
	Type      int
	IntVal    int64
	UnsafePtr unsafe.Pointer
}

// IncRef increments the Rc field if the value is a pointer ADT.
// It assumes that all pointer ADTs have `Rc uint32` as their very first field.
func IncRef(v Value) Value {
	if v.Type == TypeConstructor {
		ptr := (*struct{ Rc uint32 })(v.UnsafePtr)
		if ptr != nil {
			ptr.Rc++
		}
	}
	return v
}

func (v Value) FloatVal() float64 {
	return math.Float64frombits(uint64(v.IntVal))
}

// StrValue reads a TypeString payload.
//
// Strings are packed into the Value: a nonnegative IntVal holds the byte
// length. A negative IntVal encodes optional immutable UTF-16 and byte lengths
// as -1 - ((byteLength << 31) | codeUnits). UnsafePtr holds the immutable
// string data (unsafe.StringData). The referenced bytes must never be mutated
// for the whole lifetime of the Value, as
// required by unsafe.String. A substring keeps its whole backing alive.
func StrValue(v Value) string {
	if v.UnsafePtr == nil {
		return ""
	}
	if v.IntVal >= 0 {
		return unsafe.String((*byte)(v.UnsafePtr), int(v.IntVal))
	}
	return unsafe.String((*byte)(v.UnsafePtr), int(uint64(^v.IntVal)>>31))
}

func Str(v string) Value {
	if len(v) == 0 {
		return Value{Type: TypeString}
	}
	return Value{Type: TypeString, IntVal: int64(len(v)), UnsafePtr: unsafe.Pointer(unsafe.StringData(v))}
}

func (v Value) StrVal() string {
	return StrValue(v)
}

const stringCodeUnitsMask int64 = 1<<31 - 1

// packStringCodeUnits accepts only representable lengths. Its separate length
// arguments let boundary tests cover large strings without allocating them.
func packStringCodeUnits(bytes, units int) (int64, bool) {
	if bytes < 0 || int64(bytes) > stringCodeUnitsMask || units < 0 || units > bytes {
		return 0, false
	}
	return -1 - ((int64(bytes) << 31) | int64(units)), true
}

// StrWithCodeUnits attaches an already computed UTF-16 length to an immutable
// string. Callers must supply the exact CodeUnits length of these bytes,
// including WTF-8 surrogates and one unit per malformed UTF-8 byte. It never
// computes the length itself. Unrepresentable lengths keep the ordinary string
// representation and use the decoder when length is requested.
func StrWithCodeUnits(s string, units int) Value {
	value := Str(s)
	if len(s) == 0 {
		return value
	}
	if packed, ok := packStringCodeUnits(len(s), units); ok {
		value.IntVal = packed
	}
	return value
}

// NormalizeStringValue replaces an identity String unbox/rebox without losing
// optional immutable length metadata. Other values retain the previous path.
func NormalizeStringValue(value Value) Value {
	if value.Type == TypeString {
		return value
	}
	return Str(value.StrVal())
}

// CachedStringCodeUnits returns a known UTF-16 length, if present. The ordinary
// empty-string representation also has a known zero length without metadata.
// Unknown strings are left to the caller's normal decoder.
func CachedStringCodeUnits(value Value) (int, bool) {
	if value.Type != TypeString {
		return 0, false
	}
	if value.IntVal == 0 {
		return 0, true
	}
	if value.IntVal < 0 {
		return int((-1 - value.IntVal) & stringCodeUnitsMask), true
	}
	return 0, false
}

// StringCodeUnitsLength returns the UTF-16 length, using metadata when a
// producer already knows it. Ordinary strings use the same scan as the FFI.
func StringCodeUnitsLength(value Value) int {
	if value.Type == TypeString && value.IntVal < 0 {
		return int(^value.IntVal & stringCodeUnitsMask)
	}
	return int(StringCodeUnitsLengthSlow(value))
}

// StringCodeUnitsLengthSlow handles empty, uncached and non-string values
// out-of-line so the metadata fast path inlines into hot callers.
//
//go:noinline
func StringCodeUnitsLengthSlow(value Value) int64 {
	if value.Type == TypeString && value.IntVal == 0 {
		return 0
	}
	return int64(CountStringCodeUnits(value.StrVal()))
}

// StringCodeUnitsLengthsEqual compares UTF-16 lengths without scanning identical
// immutable string views. Other views retain their optional length metadata.
func StringCodeUnitsLengthsEqual(left, right Value) bool {
	l, r := left.StrVal(), right.StrVal()
	if len(l) == len(r) && unsafe.StringData(l) == unsafe.StringData(r) {
		return true
	}
	return StringCodeUnitsLength(left) == StringCodeUnitsLength(right)
}

// Zero entries are invalid leading bytes. Surrogate encodings use width 3,
// because native strings also preserve isolated UTF-16 units as WTF-8.
var stringUnitSequenceWidth = [256]byte{
	0xc2: 2, 0xc3: 2, 0xc4: 2, 0xc5: 2, 0xc6: 2, 0xc7: 2,
	0xc8: 2, 0xc9: 2, 0xca: 2, 0xcb: 2, 0xcc: 2, 0xcd: 2, 0xce: 2, 0xcf: 2,
	0xd0: 2, 0xd1: 2, 0xd2: 2, 0xd3: 2, 0xd4: 2, 0xd5: 2, 0xd6: 2, 0xd7: 2,
	0xd8: 2, 0xd9: 2, 0xda: 2, 0xdb: 2, 0xdc: 2, 0xdd: 2, 0xde: 2, 0xdf: 2,
	0xe0: 3, 0xe1: 3, 0xe2: 3, 0xe3: 3, 0xe4: 3, 0xe5: 3, 0xe6: 3, 0xe7: 3,
	0xe8: 3, 0xe9: 3, 0xea: 3, 0xeb: 3, 0xec: 3, 0xed: 3, 0xee: 3, 0xef: 3,
	0xf0: 4, 0xf1: 4, 0xf2: 4, 0xf3: 4, 0xf4: 4,
}

func stringASCIIUnitPrefix(s string) int {
	i := 0
	// Keep short ASCII runs on the small scan. Reading a wide block before
	// proving a long run adds work to strings alternating ASCII and Unicode.
	for i < 128 && i+32 <= len(s) {
		b := []byte(s[i : i+32])
		word := binary.LittleEndian.Uint64(b) | binary.LittleEndian.Uint64(b[8:]) |
			binary.LittleEndian.Uint64(b[16:]) | binary.LittleEndian.Uint64(b[24:])
		if word&0x8080808080808080 != 0 {
			goto tail
		}
		i += 32
	}
	for i+128 <= len(s) {
		b := []byte(s[i : i+128])
		first := binary.LittleEndian.Uint64(b) | binary.LittleEndian.Uint64(b[8:]) |
			binary.LittleEndian.Uint64(b[16:]) | binary.LittleEndian.Uint64(b[24:])
		second := binary.LittleEndian.Uint64(b[32:]) | binary.LittleEndian.Uint64(b[40:]) |
			binary.LittleEndian.Uint64(b[48:]) | binary.LittleEndian.Uint64(b[56:])
		third := binary.LittleEndian.Uint64(b[64:]) | binary.LittleEndian.Uint64(b[72:]) |
			binary.LittleEndian.Uint64(b[80:]) | binary.LittleEndian.Uint64(b[88:])
		fourth := binary.LittleEndian.Uint64(b[96:]) | binary.LittleEndian.Uint64(b[104:]) |
			binary.LittleEndian.Uint64(b[112:]) | binary.LittleEndian.Uint64(b[120:])
		if (first|second|third|fourth)&0x8080808080808080 != 0 {
			break
		}
		i += 128
	}
	for i+32 <= len(s) {
		b := []byte(s[i : i+32])
		word := binary.LittleEndian.Uint64(b) | binary.LittleEndian.Uint64(b[8:]) |
			binary.LittleEndian.Uint64(b[16:]) | binary.LittleEndian.Uint64(b[24:])
		if word&0x8080808080808080 != 0 {
			break
		}
		i += 32
	}
tail:
	for i+8 <= len(s) {
		if binary.LittleEndian.Uint64([]byte(s[i:i+8]))&0x8080808080808080 != 0 {
			break
		}
		i += 8
	}
	for i < len(s) && s[i] < utf8.RuneSelf {
		i++
	}
	return i
}

// DecodeStringCodePoint reads one PureScript code point from native UTF-8/WTF-8.
// Adjacent high/low surrogate encodings represent one supplementary code point;
// isolated surrogates retain their value. Other malformed bytes consume one
// byte and yield RuneError, matching Data.String.CodePoints.toCodePointArray.
// The empty input follows utf8.DecodeRuneInString: RuneError with width zero.
func DecodeStringCodePoint(s string) (rune, int) {
	if len(s) == 0 {
		return utf8.RuneError, 0
	}
	b0 := s[0]
	if b0 < utf8.RuneSelf {
		return rune(b0), 1
	}
	if b0 < 0xC2 {
		return utf8.RuneError, 1
	}
	if b0 < 0xE0 {
		if len(s) >= 2 && s[1]&0xC0 == 0x80 {
			return rune(b0&0x1F)<<6 | rune(s[1]&0x3F), 2
		}
		return utf8.RuneError, 1
	}
	if b0 < 0xF0 {
		if len(s) >= 3 && s[1]&0xC0 == 0x80 && s[2]&0xC0 == 0x80 && (b0 != 0xE0 || s[1] >= 0xA0) {
			r := rune(b0&0x0F)<<12 | rune(s[1]&0x3F)<<6 | rune(s[2]&0x3F)
			if b0 == 0xED && s[1] >= 0xA0 && s[1] <= 0xAF &&
				len(s) >= 6 && s[3] == 0xED && s[4] >= 0xB0 && s[4] <= 0xBF && s[5]&0xC0 == 0x80 {
				low := rune(s[3]&0x0F)<<12 | rune(s[4]&0x3F)<<6 | rune(s[5]&0x3F)
				return 0x10000 + (r-0xD800)*0x400 + low - 0xDC00, 6
			}
			return r, 3
		}
		return utf8.RuneError, 1
	}
	if b0 <= 0xF4 {
		if len(s) >= 4 && s[1]&0xC0 == 0x80 && s[2]&0xC0 == 0x80 && s[3]&0xC0 == 0x80 &&
			(b0 != 0xF0 || s[1] >= 0x90) && (b0 != 0xF4 || s[1] <= 0x8F) {
			return rune(b0&0x07)<<18 | rune(s[1]&0x3F)<<12 | rune(s[2]&0x3F)<<6 | rune(s[3]&0x3F), 4
		}
	}
	return utf8.RuneError, 1
}

// CountStringCodeUnits scans a native string using PureScript UTF-16 semantics.
func CountStringCodeUnits(s string) int {
	// Count ASCII runs a word at a time. The width table avoids trying every
	// UTF-8 sequence width for each non-ASCII character. Invalid sequences
	// still consume one byte, matching the UTF-8/WTF-8 decoder.
	units := 0
	for len(s) > 0 {
		b := s[0]
		if b < utf8.RuneSelf {
			s = s[1:]
			units++
			if len(s) == 0 {
				break
			}
			b = s[0]
			if b < utf8.RuneSelf {
				n := stringASCIIUnitPrefix(s)
				units += n
				s = s[n:]
				if len(s) == 0 {
					break
				}
				b = s[0]
			}
		}
		units++
		switch stringUnitSequenceWidth[b] {
		case 2:
			if len(s) >= 2 && s[1]&0xc0 == 0x80 {
				s = s[2:]
				continue
			}
		case 3:
			if len(s) >= 3 && s[1]&0xc0 == 0x80 && s[2]&0xc0 == 0x80 && (b != 0xe0 || s[1] >= 0xa0) {
				s = s[3:]
				continue
			}
		case 4:
			if len(s) >= 4 && s[1]&0xc0 == 0x80 && s[2]&0xc0 == 0x80 && s[3]&0xc0 == 0x80 && (b != 0xf0 || s[1] >= 0x90) && (b != 0xf4 || s[1] <= 0x8f) {
				units++
				s = s[4:]
				continue
			}
		}
		s = s[1:]
	}
	return units
}

// ConcatString concatenates PureScript UTF-16 strings in their canonical WTF-8
// representation. Each operand already combines its valid surrogate pairs;
// only a trailing high surrogate and a leading low surrogate can form a new
// pair at the join. Preserve all other bytes, including isolated surrogates.
func hasTrailingHighSurrogate(s string) bool {
	n := len(s)
	return n >= 3 && s[n-3] == 0xed && s[n-2]&0xf0 == 0xa0 && s[n-1]&0xc0 == 0x80
}

func ConcatString(left, right string) string {
	n := len(left)
	if n >= 3 && len(right) >= 3 &&
		left[n-3] == 0xed && left[n-2]&0xf0 == 0xa0 && left[n-1]&0xc0 == 0x80 &&
		right[0] == 0xed && right[1]&0xf0 == 0xb0 && right[2]&0xc0 == 0x80 {
		high := rune(left[n-2]&0x0f)<<6 | rune(left[n-1]&0x3f)
		low := rune(right[1]&0x0f)<<6 | rune(right[2]&0x3f)
		return left[:n-3] + string(0x10000+(high<<10)+low) + right[3:]
	}
	return left + right
}

func ConcatString3(a, b, c string) string {
	if !hasTrailingHighSurrogate(a) && !hasTrailingHighSurrogate(b) {
		return a + b + c
	}
	return ConcatString(ConcatString(a, b), c)
}

func ConcatString4(a, b, c, d string) string {
	if !hasTrailingHighSurrogate(a) && !hasTrailingHighSurrogate(b) && !hasTrailingHighSurrogate(c) {
		return a + b + c + d
	}
	return ConcatString(ConcatString(ConcatString(a, b), c), d)
}

// ConcatStrings implements a strict fold of the canonical string append. The
// projection is compiler-generated (identity or Value.StrVal), never a user
// callback. Holding a trailing high surrogate preserves ConcatString's boundary
// normalization, including when empty fragments separate a surrogate pair.
func ConcatStrings[T any](initial string, parts []T, text func(T) string) string {
	if len(parts) == 0 {
		return initial
	}
	total := len(initial)
	for _, part := range parts {
		total += len(text(part))
	}
	var b strings.Builder
	b.Grow(total)
	// Keep the last three bytes, including partial/malformed UTF-8. An append
	// may complete a high surrogate from bytes split across previous fragments.
	var tail [3]byte
	n := 0
	appendRaw := func(s string) {
		if n+len(s) <= len(tail) {
			copy(tail[n:], s)
			n += len(s)
			return
		}
		flush := n + len(s) - len(tail)
		if flush < n {
			b.Write(tail[:flush])
			copy(tail[:], tail[flush:n])
			copy(tail[n-flush:], s)
		} else {
			b.Write(tail[:n])
			cut := flush - n
			b.WriteString(s[:cut])
			copy(tail[:], s[cut:])
		}
		n = len(tail)
	}
	appendRaw(initial)
	for _, part := range parts {
		s := text(part)
		if n == 3 && len(s) >= 3 &&
			tail[0] == 0xed && tail[1]&0xf0 == 0xa0 && tail[2]&0xc0 == 0x80 &&
			s[0] == 0xed && s[1]&0xf0 == 0xb0 && s[2]&0xc0 == 0x80 {
			high := rune(tail[1]&0x0f)<<6 | rune(tail[2]&0x3f)
			low := rune(s[1]&0x0f)<<6 | rune(s[2]&0x3f)
			n = 0
			appendRaw(string(0x10000 + (high << 10) + low))
			s = s[3:]
		}
		appendRaw(s)
	}
	b.Write(tail[:n])
	return b.String()
}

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
	if uint64(a|b) < 1<<26 {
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

func IntBitNot(a int64) int64    { return int64(^int32(a)) }
func IntBitAnd(a, b int64) int64 { return int64(int32(a) & int32(b)) }
func IntBitOr(a, b int64) int64  { return int64(int32(a) | int32(b)) }
func IntBitXor(a, b int64) int64 { return int64(int32(a) ^ int32(b)) }
func IntShl(a, b int64) int64    { return int64(int32(a) << (uint32(b) & 31)) }
func IntShr(a, b int64) int64    { return int64(int32(a) >> (uint32(b) & 31)) }
func IntZshr(a, b int64) int64   { return int64(int32(uint32(a) >> (uint32(b) & 31))) }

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
// (0 < b <= 0x7fffffff). For non-negative inputs in [0, 4*b) — the common
// modular accumulation range (acc + x, 2*acc + x, 3*acc + x) — two branchless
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

type arrayBox1 struct {
	hdr   []Value
	elems [1]Value
}

type arrayBox2 struct {
	hdr   []Value
	elems [2]Value
}

type arrayBox3 struct {
	hdr   []Value
	elems [3]Value
}

type arrayBox4 struct {
	hdr   []Value
	elems [4]Value
}

func Array1(a Value) Value {
	box := new(arrayBox1)
	box.elems[0] = a
	box.hdr = box.elems[:]
	return Value{Type: TypeArray, UnsafePtr: unsafe.Pointer(&box.hdr)}
}

func Array2(a, b Value) Value {
	box := new(arrayBox2)
	box.elems[0] = a
	box.elems[1] = b
	box.hdr = box.elems[:]
	return Value{Type: TypeArray, UnsafePtr: unsafe.Pointer(&box.hdr)}
}

func Array3(a, b, c Value) Value {
	box := new(arrayBox3)
	box.elems[0] = a
	box.elems[1] = b
	box.elems[2] = c
	box.hdr = box.elems[:]
	return Value{Type: TypeArray, UnsafePtr: unsafe.Pointer(&box.hdr)}
}

func Array4(a, b, c, d Value) Value {
	box := new(arrayBox4)
	box.elems[0] = a
	box.elems[1] = b
	box.elems[2] = c
	box.elems[3] = d
	box.hdr = box.elems[:]
	return Value{Type: TypeArray, UnsafePtr: unsafe.Pointer(&box.hdr)}
}

func Array(v []Value) Value {
	if len(v) == 0 {
		return Value{Type: TypeArray, UnsafePtr: unsafe.Pointer(&emptyValueSlice)}
	}
	ptr := new([]Value)
	*ptr = v
	return Value{Type: TypeArray, UnsafePtr: unsafe.Pointer(ptr)}
}

func Int32Array(v []int32) Value {
	if len(v) == 0 {
		return Value{Type: TypeInt32Array, IntVal: 0, UnsafePtr: unsafe.Pointer(&emptyInt32Slice)}
	}
	return Value{Type: TypeInt32Array, IntVal: int64(len(v)), UnsafePtr: unsafe.Pointer(unsafe.SliceData(v))}
}

func StringArray(v []string) Value {
	if len(v) == 0 {
		return Value{Type: TypeStringArray, IntVal: 0, UnsafePtr: unsafe.Pointer(&emptyStringSlice)}
	}
	return Value{Type: TypeStringArray, IntVal: int64(len(v)), UnsafePtr: unsafe.Pointer(unsafe.SliceData(v))}
}

func FloatArray(v []float64) Value {
	if len(v) == 0 {
		return Value{Type: TypeFloatArray, IntVal: 0, UnsafePtr: unsafe.Pointer(&emptyFloat64Slice)}
	}
	return Value{Type: TypeFloatArray, IntVal: int64(len(v)), UnsafePtr: unsafe.Pointer(unsafe.SliceData(v))}
}

// IntArrayRaw boxes an owned []int64 slice directly as TypeIntArray in O(1)
// without scanning or reallocating to int32.
func IntArrayRaw(v []int64) Value {
	if len(v) == 0 {
		return Value{Type: TypeInt32Array, IntVal: 0, UnsafePtr: unsafe.Pointer(&emptyInt32Slice)}
	}
	return Value{Type: TypeIntArray, IntVal: int64(len(v)), UnsafePtr: unsafe.Pointer(unsafe.SliceData(v))}
}

func UnaryFunc(v Value) (func(Value) Value, bool) {
	if v.Type == TypeFunc {
		return *(*func(Value) Value)(unsafe.Pointer(&v.UnsafePtr)), true
	}
	return nil, false
}

func IntArray(v []int64) Value {
	if len(v) == 0 {
		return Value{Type: TypeInt32Array, IntVal: 0, UnsafePtr: unsafe.Pointer(&emptyInt32Slice)}
	}
	if len(v) <= 16 {
		return Value{Type: TypeIntArray, IntVal: int64(len(v)), UnsafePtr: unsafe.Pointer(unsafe.SliceData(v))}
	}
	compact := make([]int32, len(v))
	for i, x := range v {
		n := int32(x)
		if int64(n) != x {
			return Value{Type: TypeIntArray, IntVal: int64(len(v)), UnsafePtr: unsafe.Pointer(unsafe.SliceData(v))}
		}
		compact[i] = n
	}
	return Value{Type: TypeInt32Array, IntVal: int64(len(compact)), UnsafePtr: unsafe.Pointer(unsafe.SliceData(compact))}
}

func EqualInt32Array(a, b []int32) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 {
		return true
	}
	return bytes.Equal(
		unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(a))), len(a)*4),
		unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(b))), len(b)*4),
	)
}

func EqualIntArray(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 {
		return true
	}
	return bytes.Equal(
		unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(a))), len(a)*8),
		unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(b))), len(b)*8),
	)
}

func EqualIntArrayWithValue(native []int64, boxed Value) bool {
	switch boxed.Type {
	case TypeInt32Array:
		rhs := Int32Slice(boxed)
		if len(native) != len(rhs) {
			return false
		}
		for i, v := range rhs {
			if native[i] != int64(v) {
				return false
			}
		}
		return true
	case TypeIntArray:
		return EqualIntArray(native, Int64Slice(boxed))
	default:
		rhs := ValueSlice(boxed)
		if len(native) != len(rhs) {
			return false
		}
		for i, v := range rhs {
			if native[i] != v.IntVal {
				return false
			}
		}
		return true
	}
}

func EqualIntArrayValues(left, right Value) bool {
	switch left.Type {
	case TypeInt32Array:
		lhs := Int32Slice(left)
		switch right.Type {
		case TypeInt32Array:
			return EqualInt32Array(lhs, Int32Slice(right))
		case TypeIntArray:
			rhs := Int64Slice(right)
			if len(lhs) != len(rhs) {
				return false
			}
			for i, v := range lhs {
				if int64(v) != rhs[i] {
					return false
				}
			}
			return true
		default:
			rhs := ValueSlice(right)
			if len(lhs) != len(rhs) {
				return false
			}
			for i, v := range lhs {
				if int64(v) != rhs[i].IntVal {
					return false
				}
			}
			return true
		}
	case TypeIntArray:
		return EqualIntArrayWithValue(Int64Slice(left), right)
	default:
		lhs := ValueSlice(left)
		switch right.Type {
		case TypeInt32Array:
			rhs := Int32Slice(right)
			if len(lhs) != len(rhs) {
				return false
			}
			for i, v := range rhs {
				if lhs[i].IntVal != int64(v) {
					return false
				}
			}
			return true
		case TypeIntArray:
			rhs := Int64Slice(right)
			if len(lhs) != len(rhs) {
				return false
			}
			for i, v := range rhs {
				if lhs[i].IntVal != v {
					return false
				}
			}
			return true
		default:
			rhs := ValueSlice(right)
			if len(lhs) != len(rhs) {
				return false
			}
			for i := range lhs {
				if lhs[i].IntVal != rhs[i].IntVal {
					return false
				}
			}
			return true
		}
	}
}

func ArrayValues(arr Value) []Value {
	if arr.Type == TypeArray {
		if arr.UnsafePtr == nil {
			return nil
		}
		return *(*[]Value)(arr.UnsafePtr)
	}
	return arrayValuesSlow(arr)
}

//go:noinline
func arrayValuesSlow(arr Value) []Value {
	if arr.UnsafePtr == nil {
		return nil
	}
	if arr.Type == TypeTypedArray {
		return (*(*typedArrayOps)(arr.UnsafePtr)).vals()
	}
	if arr.Type == TypeInt32Array {
		src := Int32Slice(arr)
		out := make([]Value, len(src))
		for i, v := range src {
			out[i] = Int(int64(v))
		}
		return out
	}
	if arr.Type == TypeStringArray {
		src := StringSlice(arr)
		out := make([]Value, len(src))
		for i, v := range src {
			out[i] = Str(v)
		}
		return out
	}
	if arr.Type == TypeFloatArray {
		src := Float64Slice(arr)
		out := make([]Value, len(src))
		for i, v := range src {
			out[i] = Float(v)
		}
		return out
	}
	if arr.Type == TypeIntArray {
		src := Int64Slice(arr)
		out := make([]Value, len(src))
		for i, v := range src {
			out[i] = Int(v)
		}
		return out
	}
	return *(*[]Value)(arr.UnsafePtr)
}

func UnboxFloatArray(arr Value) []float64 {
	if arr.Type == TypeFloatArray {
		if arr.UnsafePtr == nil {
			return make([]float64, 0)
		}
		src := Float64Slice(arr)
		out := make([]float64, len(src))
		copy(out, src)
		return out
	}
	src := ArrayValues(arr)
	out := make([]float64, len(src))
	for i, v := range src {
		out[i] = v.FloatVal()
	}
	return out
}

func UnboxStringArray(arr Value) []string {
	if arr.Type == TypeStringArray {
		if arr.UnsafePtr == nil {
			return make([]string, 0)
		}
		src := StringSlice(arr)
		out := make([]string, len(src))
		copy(out, src)
		return out
	}
	src := ArrayValues(arr)
	out := make([]string, len(src))
	for i, v := range src {
		out[i] = StrValue(v)
	}
	return out
}

var widenInt32ToInt64Hook func(dst []int64, src []int32)
var fillInt64Hook func(dst []int64, val int64)

func fillInt64Runtime(dst []int64, val int64) {
	if fillInt64Hook != nil && len(dst) >= 16 {
		fillInt64Hook(dst, val)
		return
	}
	if len(dst) == 0 {
		return
	}
	dst[0] = val
	for bp := 1; bp < len(dst); bp *= 2 {
		copy(dst[bp:], dst[:bp])
	}
}

func widenInt32ToInt64Runtime(dst []int64, src []int32) {
	if widenInt32ToInt64Hook != nil && len(src) >= 16 {
		widenInt32ToInt64Hook(dst, src)
		return
	}
	for i, v := range src {
		dst[i] = int64(v)
	}
}

func UnboxIntArray(arr Value) []int64 {
	if arr.Type == TypeInt32Array {
		if arr.UnsafePtr == nil {
			return make([]int64, 0)
		}
		src := Int32Slice(arr)
		out := make([]int64, len(src))
		widenInt32ToInt64Runtime(out, src)
		return out
	}
	if arr.Type == TypeIntArray {
		if arr.UnsafePtr == nil {
			return make([]int64, 0)
		}
		src := Int64Slice(arr)
		out := make([]int64, len(src))
		copy(out, src)
		return out
	}
	src := ValueSlice(arr)
	out := make([]int64, len(src))
	for i, v := range src {
		out[i] = v.IntVal
	}
	return out
}

// BorrowIntArray returns a read-only []int64 view for pure PureScript workers
// without copying when the boxed value already holds a []int64 backing slice.
func BorrowIntArray(arr Value) []int64 {
	if arr.Type == TypeIntArray && arr.UnsafePtr != nil {
		return unsafe.Slice((*int64)(arr.UnsafePtr), int(arr.IntVal))
	}
	return UnboxIntArray(arr)
}

func BorrowInt32Slice(arr Value) ([]int32, bool) {
	if arr.Type == TypeInt32Array {
		if arr.IntVal <= 0 || arr.UnsafePtr == nil {
			return nil, true
		}
		return unsafe.Slice((*int32)(arr.UnsafePtr), int(arr.IntVal)), true
	}
	return nil, false
}

func BorrowInt64Slice(arr Value) ([]int64, bool) {
	if arr.Type == TypeIntArray {
		if arr.IntVal <= 0 || arr.UnsafePtr == nil {
			return nil, true
		}
		return unsafe.Slice((*int64)(arr.UnsafePtr), int(arr.IntVal)), true
	}
	return nil, false
}

func (v Value) PtrVal() any {
	return *(*any)(v.UnsafePtr)
}

func (v Value) BoolVal() bool {
	return v.IntVal != 0
}

func (v Value) AnyVal() any {
	switch v.Type {
	case TypeInt:
		return v.IntVal
	case TypeFloat:
		return math.Float64frombits(uint64(v.IntVal))
	case TypeString:
		return StrValue(v)
	case TypeBool:
		return v.IntVal != 0
	case TypeArray:
		return ValueSlice(v)
	case TypeIntArray, TypeInt32Array, TypeStringArray, TypeFloatArray, TypeTypedArray:
		return ArrayValues(v)
	case TypeRecord:
		return *(*map[string]Value)(v.UnsafePtr)
	case TypeAny:
		return v.PtrVal()
	case TypeSTArray:
		return (*STArray)(v.UnsafePtr)
	case TypeObject:
		if v.UnsafePtr == nil {
			return map[string]Value{}
		}
		return *(*map[string]Value)(v.UnsafePtr)
	case TypeObjectTable:
		return AsObjectMap(v)
	case TypeOrdMap:
		return AsOrdMap(v)
	case TypeLazy:
		return (*LazyCell)(v.UnsafePtr)
	case TypeLazyStep:
		return (*LazyStepCell)(v.UnsafePtr)
	case TypeLazyInt, TypeLazyFloat, TypeLazyBool, TypeLazyString:
		return v
	case TypeConstructor:
		return v
	default:
		if (v.Type >= TypeRecord0 && v.Type <= TypeRecordData) || v.Type == TypeRecord2Int32 {
			return RecordToMap(v)
		}
		if (v.Type >= TypeFunc && v.Type <= TypeFunc5) || (v.Type >= TypeFunc6 && v.Type <= TypeFunc11) || v.Type == TypeCountedIntIter || v.Type == TypeIntAddFunc || v.Type == TypeIntFnChain || v.Type == TypeFuncCapInt {
			return v
		}
		if v.UnsafePtr != nil {
			return v
		}
		return nil
	}
}

// RecordFieldName is the exported field ABI for native PureScript records.
// Native Go structs keep their own field contract; callers select this mapping
// explicitly when reflecting on a PureScript record.
func RecordFieldName(label string) string {
	ascii := len(label) != 0
	for i := 0; i < len(label); i++ {
		c := label[i]
		letter := c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
		ascii = ascii && (letter || i > 0 && c >= '0' && c <= '9')
	}
	if ascii {
		return "P_" + label
	}
	const hex = "0123456789abcdef"
	var result strings.Builder
	result.WriteString("PX_")
	unit := func(value rune) {
		for shift := 12; shift >= 0; shift -= 4 {
			result.WriteByte(hex[(value>>shift)&15])
		}
	}
	for i := 0; i < len(label); {
		var char rune
		var width int
		if i+2 < len(label) && label[i] == 0xed && label[i+1] >= 0xa0 && label[i+1] <= 0xbf && label[i+2]&0xc0 == 0x80 {
			char, width = rune(label[i]&15)<<12|rune(label[i+1]&63)<<6|rune(label[i+2]&63), 3
		} else {
			char, width = utf8.DecodeRuneInString(label[i:])
		}
		i += width
		if char > 0xffff {
			char -= 0x10000
			unit(0xd800 + char>>10)
			unit(0xdc00 + char&0x3ff)
		} else {
			unit(char)
		}
	}
	return result.String()
}

// RecordFieldLabel reverses only canonical PureScript record field names.
// Preserve isolated surrogates as WTF-8, just like boxed record keys.
func RecordFieldLabel(name string) (string, bool) {
	if strings.HasPrefix(name, "P_") {
		label := name[2:]
		return label, RecordFieldName(label) == name
	}
	if !strings.HasPrefix(name, "PX_") || (len(name)-3)%4 != 0 {
		return "", false
	}
	units := make([]rune, 0, (len(name)-3)/4)
	for i := 3; i < len(name); i += 4 {
		var unit rune
		for _, digit := range name[i : i+4] {
			value := strings.IndexRune("0123456789abcdef", digit)
			if value < 0 {
				return "", false
			}
			unit = unit<<4 | rune(value)
		}
		units = append(units, unit)
	}
	var label strings.Builder
	for i := 0; i < len(units); i++ {
		unit := units[i]
		if unit >= 0xd800 && unit <= 0xdbff && i+1 < len(units) && units[i+1] >= 0xdc00 && units[i+1] <= 0xdfff {
			label.WriteRune(0x10000 + (unit-0xd800)<<10 + units[i+1] - 0xdc00)
			i++
		} else if unit >= 0xd800 && unit <= 0xdfff {
			label.WriteByte(0xe0 | byte(unit>>12))
			label.WriteByte(0x80 | byte(unit>>6&63))
			label.WriteByte(0x80 | byte(unit&63))
		} else {
			label.WriteRune(unit)
		}
	}
	text := label.String()
	return text, RecordFieldName(text) == name
}

// RecordShape is canonical immutable key-order metadata for >5-field records.
// Only compiler-generated shapes and updates preserving immutable Keys carry
// it; hand-constructed RecordDict records leave Shape nil so caller mutations
// to Keys are always caught by fallback key comparisons.
type RecordShape struct {
	Keys []string
}

var recordShapeCache sync.Map // string -> *RecordShape

func InternRecordShape(keys ...string) *RecordShape {
	var stack [256]byte
	buf := stack[:0]
	for _, k := range keys {
		buf = strconv.AppendInt(buf, int64(len(k)), 10)
		buf = append(buf, ':')
		buf = append(buf, k...)
	}
	cacheKey := string(buf)
	if existing, ok := recordShapeCache.Load(cacheKey); ok {
		return existing.(*RecordShape)
	}
	copied := make([]string, len(keys))
	copy(copied, keys)
	shape := &RecordShape{Keys: copied}
	actual, _ := recordShapeCache.LoadOrStore(cacheKey, shape)
	return actual.(*RecordShape)
}

type RecordData struct {
	Keys    []string
	Vals    []Value
	Shape   *RecordShape
	IntVals []int64
}

type recordDataInline6 struct {
	d   RecordData
	buf [6]Value
}

type recordDataInline7 struct {
	d   RecordData
	buf [7]Value
}

type recordDataInline8 struct {
	d   RecordData
	buf [8]Value
}

// JSONObject is an immutable, compact JSON object supplied by the parser.
// Accessors borrow it; APIs needing a mutable foreign map materialise their own
// container. The object and every string it contains own their storage.
type JSONObject interface {
	JSONLookup(string) (any, bool)
	JSONLength() int
	JSONEntry(int) (string, any)
}

type JSONObjectView struct {
	raw     map[string]any
	boxed   map[string]Value
	compact JSONObject
}

func ReadJSONObject(raw any) (JSONObjectView, bool) {
	switch value := raw.(type) {
	case map[string]any:
		return JSONObjectView{raw: value}, true
	case map[string]Value:
		return JSONObjectView{boxed: value}, true
	case JSONObject:
		return JSONObjectView{compact: value}, true
	case Value:
		return ReadJSONObjectValue(value)
	}
	return JSONObjectView{}, false
}

// Value-level FFI callers avoid allocating an interface box for a Value merely
// to unwrap its TypeAny payload again.
func ReadJSONObjectValue(value Value) (JSONObjectView, bool) {
	if value.Type == TypeObject && value.UnsafePtr != nil {
		return JSONObjectView{boxed: *(*map[string]Value)(value.UnsafePtr)}, true
	}
	if value.Type == TypeObjectTable && value.UnsafePtr != nil {
		return JSONObjectView{boxed: AsObjectMap(value)}, true
	}
	if value.Type == TypeAny && value.UnsafePtr != nil {
		return ReadJSONObject(value.PtrVal())
	}
	if value.Type == TypeRecord || (value.Type >= TypeRecord0 && value.Type <= TypeRecordData) || value.Type == TypeRecord2Int32 {
		return JSONObjectView{boxed: RecordToMap(value)}, true
	}
	return JSONObjectView{}, false
}

func (object JSONObjectView) Lookup(key string) (any, bool) {
	if object.compact != nil {
		return object.compact.JSONLookup(key)
	}
	if object.boxed != nil {
		v, ok := object.boxed[key]
		return v, ok
	}
	v, ok := object.raw[key]
	return v, ok
}

func (object JSONObjectView) Length() int {
	if object.compact != nil {
		return object.compact.JSONLength()
	}
	return len(object.raw) + len(object.boxed)
}

func (object JSONObjectView) Each(visit func(string, any)) {
	if object.compact != nil {
		for i := 0; i < object.compact.JSONLength(); i++ {
			key, value := object.compact.JSONEntry(i)
			visit(key, value)
		}
		return
	}
	for key, value := range object.raw {
		visit(key, value)
	}
	for key, value := range object.boxed {
		visit(key, value)
	}
}

func (object JSONObjectView) Keys() []string {
	keys := make([]string, 0, object.Length())
	object.Each(func(key string, _ any) { keys = append(keys, key) })
	return keys
}

func RecordDict(keys []string, vals []Value) Value {
	r := &RecordData{Keys: keys, Vals: vals}
	return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(r)}
}

func RecordDictWithShape(shape *RecordShape, vals []Value) Value {
	var intVals []int64
	if len(vals) > 0 && len(vals) == len(shape.Keys) {
		allInts := true
		for i := range vals {
			if vals[i].Type != TypeInt {
				allInts = false
				break
			}
		}
		if allInts {
			intVals = make([]int64, len(vals))
			for i := range vals {
				intVals[i] = vals[i].IntVal
			}
		}
	}
	r := &RecordData{Keys: shape.Keys, Vals: vals, Shape: shape, IntVals: intVals}
	return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(r)}
}

func RecordDictInterned(keys []string, vals []Value) Value {
	return RecordDictWithShape(InternRecordShape(keys...), vals)
}

var (
	recordKeys1Cache sync.Map
	recordKeys2Cache sync.Map
	recordKeys3Cache sync.Map
	recordKeys4Cache sync.Map
	recordKeys5Cache sync.Map
)

func recordKeysCacheKey(keys ...string) string {
	var sb strings.Builder
	for _, k := range keys {
		sb.WriteString(rtItoa(int64(len(k))))
		sb.WriteByte(':')
		sb.WriteString(k)
	}
	return sb.String()
}

func InternRecordKeys1(k0 string) *RecordKeys1 {
	key := recordKeysCacheKey(k0)
	if existing, ok := recordKeys1Cache.Load(key); ok {
		return existing.(*RecordKeys1)
	}
	actual, _ := recordKeys1Cache.LoadOrStore(key, &RecordKeys1{K0: k0})
	return actual.(*RecordKeys1)
}

func InternRecordKeys2(k0, k1 string) *RecordKeys2 {
	key := recordKeysCacheKey(k0, k1)
	if existing, ok := recordKeys2Cache.Load(key); ok {
		return existing.(*RecordKeys2)
	}
	actual, _ := recordKeys2Cache.LoadOrStore(key, &RecordKeys2{K0: k0, K1: k1})
	return actual.(*RecordKeys2)
}

func InternRecordKeys3(k0, k1, k2 string) *RecordKeys3 {
	key := recordKeysCacheKey(k0, k1, k2)
	if existing, ok := recordKeys3Cache.Load(key); ok {
		return existing.(*RecordKeys3)
	}
	actual, _ := recordKeys3Cache.LoadOrStore(key, &RecordKeys3{K0: k0, K1: k1, K2: k2})
	return actual.(*RecordKeys3)
}

func InternRecordKeys4(k0, k1, k2, k3 string) *RecordKeys4 {
	key := recordKeysCacheKey(k0, k1, k2, k3)
	if existing, ok := recordKeys4Cache.Load(key); ok {
		return existing.(*RecordKeys4)
	}
	actual, _ := recordKeys4Cache.LoadOrStore(key, &RecordKeys4{K0: k0, K1: k1, K2: k2, K3: k3})
	return actual.(*RecordKeys4)
}

func InternRecordKeys5(k0, k1, k2, k3, k4 string) *RecordKeys5 {
	key := recordKeysCacheKey(k0, k1, k2, k3, k4)
	if existing, ok := recordKeys5Cache.Load(key); ok {
		return existing.(*RecordKeys5)
	}
	actual, _ := recordKeys5Cache.LoadOrStore(key, &RecordKeys5{K0: k0, K1: k1, K2: k2, K3: k3, K4: k4})
	return actual.(*RecordKeys5)
}

type RecordData0 struct{}

func RecordDict0() Value { return Value{Type: TypeRecord0, UnsafePtr: unsafe.Pointer(&RecordData0{})} }

// RecordKeys1 is shape metadata. Callers must not mutate it after use.
type RecordKeys1 struct {
	K0 string
}

type RecordData1 struct {
	*RecordKeys1
	V0 Value
}

func RecordShape1(keys *RecordKeys1, v0 Value) Value {
	return Value{Type: TypeRecord1, UnsafePtr: unsafe.Pointer(&RecordData1{keys, v0})}
}

func RecordDict1(k0 string, v0 Value) Value {
	return RecordShape1(&RecordKeys1{k0}, v0)
}

// RecordKeys2 is shape metadata. Callers must not mutate it after use.
type RecordKeys2 struct {
	K0, K1 string
}

type RecordData2 struct {
	*RecordKeys2
	V0, V1 Value
}

// TypeRecord2 uses IntVal only as a representation discriminator:
// zero is RecordData2, one is RecordData2Int. The public record type is unchanged.
// Every payload access must go through RecordFields2; keys remain immutable.
const record2IntLayout int64 = 1

type RecordData2Int struct {
	*RecordKeys2
	V0, V1 int64
}

func RecordShape2(keys *RecordKeys2, v0, v1 Value) Value {
	if v0.Type == TypeInt && v1.Type == TypeInt {
		i0, i1 := int32(v0.IntVal), int32(v1.IntVal)
		if int64(i0) == v0.IntVal && int64(i1) == v1.IntVal {
			packed := int64(uint64(uint32(i0)) | (uint64(uint32(i1)) << 32))
			return Value{Type: TypeRecord2Int32, IntVal: packed, UnsafePtr: unsafe.Pointer(keys)}
		}
		return Value{Type: TypeRecord2, IntVal: record2IntLayout, UnsafePtr: unsafe.Pointer(&RecordData2Int{keys, v0.IntVal, v1.IntVal})}
	}
	return Value{Type: TypeRecord2, UnsafePtr: unsafe.Pointer(&RecordData2{keys, v0, v1})}
}

// RecordFields2 reads any two-field payload layout without exposing a cast.
func RecordFields2(record Value) (*RecordKeys2, Value, Value) {
	if record.Type == TypeRecord2Int32 {
		u := uint64(record.IntVal)
		return (*RecordKeys2)(record.UnsafePtr), Int(int64(int32(u))), Int(int64(int32(u >> 32)))
	}
	if record.IntVal == record2IntLayout {
		r := (*RecordData2Int)(record.UnsafePtr)
		return r.RecordKeys2, Int(r.V0), Int(r.V1)
	}
	r := (*RecordData2)(record.UnsafePtr)
	return r.RecordKeys2, r.V0, r.V1
}

// RecordIntFields2 reads both IntVal payloads directly without boxing values.
func RecordIntFields2(record Value) (*RecordKeys2, int64, int64) {
	if record.Type == TypeRecord2Int32 {
		u := uint64(record.IntVal)
		return (*RecordKeys2)(record.UnsafePtr), int64(int32(u)), int64(int32(u >> 32))
	}
	if record.IntVal == record2IntLayout {
		r := (*RecordData2Int)(record.UnsafePtr)
		return r.RecordKeys2, r.V0, r.V1
	}
	r := (*RecordData2)(record.UnsafePtr)
	return r.RecordKeys2, r.V0.IntVal, r.V1.IntVal
}

// RecordAt2 is the indexed access used when the compiler proves field order.
func RecordAt2(record Value, index int) Value {
	_, v0, v1 := RecordFields2(record)
	switch index {
	case 0:
		return v0
	case 1:
		return v1
	default:
		panic("two-field record index out of range")
	}
}

func RecordDict2(k0, k1 string, v0, v1 Value) Value {
	return RecordShape2(&RecordKeys2{k0, k1}, v0, v1)
}

// RecordKeys3 is shape metadata. Callers must not mutate it after use.
type RecordKeys3 struct {
	K0, K1, K2 string
}

type RecordData3 struct {
	*RecordKeys3
	V0, V1, V2 Value
}

func RecordShape3(keys *RecordKeys3, v0, v1, v2 Value) Value {
	return Value{Type: TypeRecord3, UnsafePtr: unsafe.Pointer(&RecordData3{keys, v0, v1, v2})}
}

func RecordDict3(k0, k1, k2 string, v0, v1, v2 Value) Value {
	return RecordShape3(&RecordKeys3{k0, k1, k2}, v0, v1, v2)
}

// RecordKeys4 is shape metadata. Callers must not mutate it after use.
type RecordKeys4 struct {
	K0, K1, K2, K3 string
}

type RecordData4 struct {
	*RecordKeys4
	V0, V1, V2, V3 Value
}

func RecordShape4(keys *RecordKeys4, v0, v1, v2, v3 Value) Value {
	return Value{Type: TypeRecord4, UnsafePtr: unsafe.Pointer(&RecordData4{keys, v0, v1, v2, v3})}
}

func RecordDict4(k0, k1, k2, k3 string, v0, v1, v2, v3 Value) Value {
	return RecordShape4(&RecordKeys4{k0, k1, k2, k3}, v0, v1, v2, v3)
}

// RecordKeys5 is shape metadata. Callers must not mutate it after use.
type RecordKeys5 struct {
	K0, K1, K2, K3, K4 string
}

type RecordData5 struct {
	*RecordKeys5
	V0, V1, V2, V3, V4 Value
}

func RecordShape5(keys *RecordKeys5, v0, v1, v2, v3, v4 Value) Value {
	return Value{Type: TypeRecord5, UnsafePtr: unsafe.Pointer(&RecordData5{keys, v0, v1, v2, v3, v4})}
}

func RecordDict5(k0, k1, k2, k3, k4 string, v0, v1, v2, v3, v4 Value) Value {
	return RecordShape5(&RecordKeys5{k0, k1, k2, k3, k4}, v0, v1, v2, v3, v4)
}

func UnboxObject(v Value) map[string]any {
	if v.Type == TypeAny {
		val := v.PtrVal()
		if m, ok := val.(map[string]any); ok {
			return m
		}
		if object, ok := val.(JSONObject); ok {
			result := make(map[string]any, object.JSONLength())
			for i := 0; i < object.JSONLength(); i++ {
				key, value := object.JSONEntry(i)
				result[key] = value
			}
			return result
		}
	}
	m := RecordToMap(v)
	res := make(map[string]any, len(m))
	for k, v2 := range m {
		res[k] = v2
	}
	return res
}

func RecordToMap(obj Value) map[string]Value {
	if obj.Type == TypeRecord {
		m := *(*map[string]Value)(obj.UnsafePtr)
		res := make(map[string]Value, len(m))
		for k, v := range m {
			res[k] = v
		}
		return res
	}
	if obj.Type == TypeObject && obj.UnsafePtr != nil {
		m := *(*map[string]Value)(obj.UnsafePtr)
		res := make(map[string]Value, len(m))
		for k, v := range m {
			res[k] = v
		}
		return res
	}
	if obj.Type == TypeObjectTable && obj.UnsafePtr != nil {
		return (*ObjectTable)(obj.UnsafePtr).ToMap()
	}
	if obj.Type == TypeAny {
		v := obj.PtrVal()
		if m, ok := v.(map[string]any); ok {
			res := make(map[string]Value, len(m))
			for k, v2 := range m {
				res[k] = Box(v2)
			}
			return res
		}
		if m, ok := v.(map[string]Value); ok {
			return m
		}
		if object, ok := v.(JSONObject); ok {
			result := make(map[string]Value, object.JSONLength())
			for i := 0; i < object.JSONLength(); i++ {
				key, value := object.JSONEntry(i)
				result[key] = Box(value)
			}
			return result
		}
	}
	res := make(map[string]Value)
	switch obj.Type {
	case TypeRecord0:
	case TypeRecord1:
		r := (*RecordData1)(obj.UnsafePtr)
		res[r.K0] = r.V0
	case TypeRecord2, TypeRecord2Int32:
		keys, v0, v1 := RecordFields2(obj)
		res[keys.K0] = v0
		res[keys.K1] = v1
	case TypeRecord3:
		r := (*RecordData3)(obj.UnsafePtr)
		res[r.K0] = r.V0
		res[r.K1] = r.V1
		res[r.K2] = r.V2
	case TypeRecord4:
		r := (*RecordData4)(obj.UnsafePtr)
		res[r.K0] = r.V0
		res[r.K1] = r.V1
		res[r.K2] = r.V2
		res[r.K3] = r.V3
	case TypeRecord5:
		r := (*RecordData5)(obj.UnsafePtr)
		res[r.K0] = r.V0
		res[r.K1] = r.V1
		res[r.K2] = r.V2
		res[r.K3] = r.V3
		res[r.K4] = r.V4
	case TypeRecordData:
		r := (*RecordData)(obj.UnsafePtr)
		for i, k := range r.Keys {
			res[k] = r.Vals[i]
		}
	}
	return res
}

var valueReflectType = reflect.TypeOf(Value{})

func CoerceToStruct[T any](val Value) *T {
	if val.Type == TypeConstructor {
		return (*T)(val.UnsafePtr)
	}
	res := new(T)
	// Empty records need neither a map nor key sorting.
	if val.Type == TypeRecord0 {
		return res
	}
	coerceRecordIntoTypedStruct(res, val)
	return res
}

func coerceRecordField(fv reflect.Value, val Value) {
	if fv.Type() == valueReflectType {
		fv.Set(reflect.ValueOf(val))
		return
	}
	switch fv.Kind() {
	case reflect.Int64, reflect.Int32, reflect.Int:
		fv.SetInt(val.IntVal)
	case reflect.Uint64, reflect.Uint32, reflect.Uint:
		fv.SetUint(uint64(val.IntVal))
	case reflect.Float64, reflect.Float32:
		fv.SetFloat(val.FloatVal())
	case reflect.Bool:
		fv.SetBool(val.IntVal != 0)
	case reflect.String:
		fv.SetString(val.StrVal())
	case reflect.Pointer:
		if val.Type == TypeConstructor {
			if val.UnsafePtr != nil {
				fv.Set(reflect.NewAt(fv.Type().Elem(), val.UnsafePtr))
			}
			return
		}
		if val.Type == TypeRecord || val.Type == TypeRecord2Int32 || (val.Type >= TypeRecord0 && val.Type <= TypeRecordData) {
			sub := reflect.New(fv.Type().Elem())
			if val.Type != TypeRecord0 {
				coerceRecordIntoTypedStruct(sub.Interface(), val)
			}
			fv.Set(sub)
			return
		}
	default:
		if raw := ValueToAny(val); raw != nil {
			rv := reflect.ValueOf(raw)
			if rv.Type().AssignableTo(fv.Type()) {
				fv.Set(rv)
			} else if rv.Type().ConvertibleTo(fv.Type()) {
				fv.Set(rv.Convert(fv.Type()))
			}
		}
	}
}

func coerceRecordIntoTypedStruct(res any, val Value) {
	rv := reflect.ValueOf(res).Elem()
	// Constructor/dictionary structs always have field 0 = Rc uint32, followed by V0..Vn.
	// Single-field records need neither a map nor key sorting.
	if val.Type == TypeRecord1 {
		if rv.NumField() < 2 {
			panic("CoerceToStruct: target struct too small for 1-field record")
		}
		coerceRecordField(rv.Field(1), (*RecordData1)(val.UnsafePtr).V0)
		return
	}
	m := RecordToMap(val)
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	for i := 1; i < len(keys); i++ {
		v := keys[i]
		j := i - 1
		for j >= 0 && keys[j] > v {
			keys[j+1] = keys[j]
			j--
		}
		keys[j+1] = v
	}
	if 1+len(keys) > rv.NumField() {
		panic("CoerceToStruct: target struct too small for record")
	}
	for i, k := range keys {
		coerceRecordField(rv.Field(1+i), m[k])
	}
}

func Record(m map[string]Value) Value {
	ptr := new(map[string]Value)
	*ptr = m
	return Value{Type: TypeRecord, UnsafePtr: unsafe.Pointer(ptr)}
}

func RecordGet(obj Value, key string) Value {
	if obj.Type == 0 {
		panic("Attempt to read property '" + key + "' on uninitialized value")
	}
	if obj.Type == TypeAny {
		v := obj.PtrVal()
		if m, ok := v.(map[string]any); ok {
			return Box(m[key])
		}
		if m, ok := v.(map[string]Value); ok {
			return m[key]
		}
		if object, ok := v.(JSONObject); ok {
			value, _ := object.JSONLookup(key)
			return Box(value)
		}
	}
	switch obj.Type {
	case TypeRecord:
		return (*(*map[string]Value)(obj.UnsafePtr))[key]
	case TypeRecord1:
		r := (*RecordData1)(obj.UnsafePtr)
		if r.K0 == key {
			return r.V0
		}
	case TypeRecord2, TypeRecord2Int32:
		keys, v0, v1 := RecordFields2(obj)
		if keys.K0 == key {
			return v0
		}
		if keys.K1 == key {
			return v1
		}
	case TypeRecord3:
		r := (*RecordData3)(obj.UnsafePtr)
		if r.K0 == key {
			return r.V0
		}
		if r.K1 == key {
			return r.V1
		}
		if r.K2 == key {
			return r.V2
		}
	case TypeRecord4:
		r := (*RecordData4)(obj.UnsafePtr)
		if r.K0 == key {
			return r.V0
		}
		if r.K1 == key {
			return r.V1
		}
		if r.K2 == key {
			return r.V2
		}
		if r.K3 == key {
			return r.V3
		}
	case TypeRecord5:
		r := (*RecordData5)(obj.UnsafePtr)
		if r.K0 == key {
			return r.V0
		}
		if r.K1 == key {
			return r.V1
		}
		if r.K2 == key {
			return r.V2
		}
		if r.K3 == key {
			return r.V3
		}
		if r.K4 == key {
			return r.V4
		}
	case TypeRecordData:
		r := (*RecordData)(obj.UnsafePtr)
		for i, k := range r.Keys {
			if k == key {
				return r.Vals[i]
			}
		}
	case TypeConstructor:
		slotIdx := uint64(obj.IntVal) & 2047
		if slot := structGetterFast[slotIdx].Load(); slot != nil && slot.tag == obj.IntVal {
			if slot.fn != nil {
				return slot.fn(obj.UnsafePtr, key)
			}
			return readValueDictField(obj.UnsafePtr, slot.name, slot.fields, key)
		}
		if getter, ok := StructGetters[obj.IntVal]; ok {
			structGetterFast[slotIdx].Store(&structGetterSlot{tag: obj.IntVal, fn: getter})
			return getter(obj.UnsafePtr, key)
		}
		if meta, ok := StructValueDicts[obj.IntVal]; ok {
			structGetterFast[slotIdx].Store(&structGetterSlot{tag: obj.IntVal, name: meta.name, fields: meta.fields})
			return readValueDictField(obj.UnsafePtr, meta.name, meta.fields, key)
		}
	}
	strVal := ""
	if obj.Type == TypeString && obj.UnsafePtr != nil {
		strVal = StrValue(obj)
	}
	panic("Key '" + key + "' not found in record. Object type: " + rtItoa(int64(obj.Type)) + ", String value: '" + strVal + "'\n")
}

// RecordSet inserts or replaces a field without modifying the original record.
// Unlike RecordUpdateDict, it supports extending compact records with new keys.
func RecordSet(orig Value, key string, value Value) Value {
	switch orig.Type {
	case TypeRecord0:
		return RecordDict1(key, value)
	case TypeRecord1:
		r := (*RecordData1)(orig.UnsafePtr)
		if key == r.K0 {
			return RecordShape1(r.RecordKeys1, value)
		}
		return RecordDict2(r.K0, key, r.V0, value)
	case TypeRecord2, TypeRecord2Int32:
		keys, v0, v1 := RecordFields2(orig)
		switch key {
		case keys.K0:
			return RecordShape2(keys, value, v1)
		case keys.K1:
			return RecordShape2(keys, v0, value)
		}
		return RecordDict3(keys.K0, keys.K1, key, v0, v1, value)
	case TypeRecord3:
		r := (*RecordData3)(orig.UnsafePtr)
		switch key {
		case r.K0:
			return RecordShape3(r.RecordKeys3, value, r.V1, r.V2)
		case r.K1:
			return RecordShape3(r.RecordKeys3, r.V0, value, r.V2)
		case r.K2:
			return RecordShape3(r.RecordKeys3, r.V0, r.V1, value)
		}
		return RecordDict4(r.K0, r.K1, r.K2, key, r.V0, r.V1, r.V2, value)
	case TypeRecord4:
		r := (*RecordData4)(orig.UnsafePtr)
		switch key {
		case r.K0:
			return RecordShape4(r.RecordKeys4, value, r.V1, r.V2, r.V3)
		case r.K1:
			return RecordShape4(r.RecordKeys4, r.V0, value, r.V2, r.V3)
		case r.K2:
			return RecordShape4(r.RecordKeys4, r.V0, r.V1, value, r.V3)
		case r.K3:
			return RecordShape4(r.RecordKeys4, r.V0, r.V1, r.V2, value)
		}
		return RecordDict5(r.K0, r.K1, r.K2, r.K3, key, r.V0, r.V1, r.V2, r.V3, value)
	case TypeRecord5:
		r := (*RecordData5)(orig.UnsafePtr)
		switch key {
		case r.K0:
			return RecordShape5(r.RecordKeys5, value, r.V1, r.V2, r.V3, r.V4)
		case r.K1:
			return RecordShape5(r.RecordKeys5, r.V0, value, r.V2, r.V3, r.V4)
		case r.K2:
			return RecordShape5(r.RecordKeys5, r.V0, r.V1, value, r.V3, r.V4)
		case r.K3:
			return RecordShape5(r.RecordKeys5, r.V0, r.V1, r.V2, value, r.V4)
		case r.K4:
			return RecordShape5(r.RecordKeys5, r.V0, r.V1, r.V2, r.V3, value)
		}
		return RecordDict([]string{r.K0, r.K1, r.K2, r.K3, r.K4, key}, []Value{r.V0, r.V1, r.V2, r.V3, r.V4, value})
	case TypeRecordData:
		r := (*RecordData)(orig.UnsafePtr)
		for i, field := range r.Keys {
			if field == key {
				vals := append([]Value(nil), r.Vals...)
				vals[i] = value
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&RecordData{Keys: r.Keys, Vals: vals, Shape: r.Shape})}
			}
		}
		keys := make([]string, len(r.Keys)+1)
		copy(keys, r.Keys)
		keys[len(r.Keys)] = key
		vals := make([]Value, len(r.Vals)+1)
		copy(vals, r.Vals)
		vals[len(r.Vals)] = value
		return RecordDict(keys, vals)
	case TypeRecord:
		return recordMapSet(*(*map[string]Value)(orig.UnsafePtr), key, value)
	case TypeAny:
		switch m := orig.PtrVal().(type) {
		case map[string]Value:
			return recordMapSet(m, key, value)
		case map[string]any:
			result := make(map[string]Value, len(m)+1)
			for k, v := range m {
				result[k] = Box(v)
			}
			result[key] = value
			return Record(result)
		}
	}
	return recordMapSet(RecordToMap(orig), key, value)
}

func recordMapSet(orig map[string]Value, key string, value Value) Value {
	result := make(map[string]Value, len(orig)+1)
	for k, v := range orig {
		result[k] = v
	}
	result[key] = value
	return Record(result)
}

func RecordUpdateDict(orig Value, keys []string, vals []Value) Value {
	switch orig.Type {
	case TypeRecord1:
		clone := *(*RecordData1)(orig.UnsafePtr)
		for i, k := range keys {
			if clone.K0 == k {
				clone.V0 = vals[i]
			}
		}
		return Value{Type: TypeRecord1, UnsafePtr: unsafe.Pointer(&clone)}
	case TypeRecord2, TypeRecord2Int32:
		shape, v0, v1 := RecordFields2(orig)
		for i, k := range keys {
			if shape.K0 == k {
				v0 = vals[i]
			} else if shape.K1 == k {
				v1 = vals[i]
			}
		}
		return RecordShape2(shape, v0, v1)
	case TypeRecord3:
		clone := *(*RecordData3)(orig.UnsafePtr)
		for i, k := range keys {
			if clone.K0 == k {
				clone.V0 = vals[i]
			} else if clone.K1 == k {
				clone.V1 = vals[i]
			} else if clone.K2 == k {
				clone.V2 = vals[i]
			}
		}
		return Value{Type: TypeRecord3, UnsafePtr: unsafe.Pointer(&clone)}
	case TypeRecord4:
		clone := *(*RecordData4)(orig.UnsafePtr)
		for i, k := range keys {
			if clone.K0 == k {
				clone.V0 = vals[i]
			} else if clone.K1 == k {
				clone.V1 = vals[i]
			} else if clone.K2 == k {
				clone.V2 = vals[i]
			} else if clone.K3 == k {
				clone.V3 = vals[i]
			}
		}
		return Value{Type: TypeRecord4, UnsafePtr: unsafe.Pointer(&clone)}
	case TypeRecord5:
		clone := *(*RecordData5)(orig.UnsafePtr)
		for i, k := range keys {
			if clone.K0 == k {
				clone.V0 = vals[i]
			} else if clone.K1 == k {
				clone.V1 = vals[i]
			} else if clone.K2 == k {
				clone.V2 = vals[i]
			} else if clone.K3 == k {
				clone.V3 = vals[i]
			} else if clone.K4 == k {
				clone.V4 = vals[i]
			}
		}
		return Value{Type: TypeRecord5, UnsafePtr: unsafe.Pointer(&clone)}
	case TypeRecordData:
		r := (*RecordData)(orig.UnsafePtr)
		newVals := make([]Value, len(r.Vals))
		copy(newVals, r.Vals)
		for i, k := range keys {
			for j, rk := range r.Keys {
				if rk == k {
					newVals[j] = vals[i]
					break
				}
			}
		}
		newR := RecordData{Keys: r.Keys, Vals: newVals, Shape: r.Shape}
		return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&newR)}
	}
	m := RecordToMap(orig)
	for i, k := range keys {
		m[k] = vals[i]
	}
	return Record(m)
}

// RecordSetDict applies BackendSyntax.Update (including Record.Unsafe.unsafeSet),
// updating existing fields on compact shapes in-place or extending when new keys appear.
func RecordSetDict(orig Value, keys []string, vals []Value) Value {
	switch orig.Type {
	case TypeRecord1:
		clone := *(*RecordData1)(orig.UnsafePtr)
		allFound := true
		for i, k := range keys {
			if clone.K0 == k {
				clone.V0 = vals[i]
			} else {
				allFound = false
				break
			}
		}
		if allFound {
			return Value{Type: TypeRecord1, UnsafePtr: unsafe.Pointer(&clone)}
		}
	case TypeRecord2, TypeRecord2Int32:
		shape, v0, v1 := RecordFields2(orig)
		allFound := true
		for i, k := range keys {
			if shape.K0 == k {
				v0 = vals[i]
			} else if shape.K1 == k {
				v1 = vals[i]
			} else {
				allFound = false
				break
			}
		}
		if allFound {
			return RecordShape2(shape, v0, v1)
		}
	case TypeRecord3:
		clone := *(*RecordData3)(orig.UnsafePtr)
		allFound := true
		for i, k := range keys {
			if clone.K0 == k {
				clone.V0 = vals[i]
			} else if clone.K1 == k {
				clone.V1 = vals[i]
			} else if clone.K2 == k {
				clone.V2 = vals[i]
			} else {
				allFound = false
				break
			}
		}
		if allFound {
			return Value{Type: TypeRecord3, UnsafePtr: unsafe.Pointer(&clone)}
		}
	case TypeRecord4:
		clone := *(*RecordData4)(orig.UnsafePtr)
		allFound := true
		for i, k := range keys {
			if clone.K0 == k {
				clone.V0 = vals[i]
			} else if clone.K1 == k {
				clone.V1 = vals[i]
			} else if clone.K2 == k {
				clone.V2 = vals[i]
			} else if clone.K3 == k {
				clone.V3 = vals[i]
			} else {
				allFound = false
				break
			}
		}
		if allFound {
			return Value{Type: TypeRecord4, UnsafePtr: unsafe.Pointer(&clone)}
		}
	case TypeRecord5:
		clone := *(*RecordData5)(orig.UnsafePtr)
		allFound := true
		for i, k := range keys {
			if clone.K0 == k {
				clone.V0 = vals[i]
			} else if clone.K1 == k {
				clone.V1 = vals[i]
			} else if clone.K2 == k {
				clone.V2 = vals[i]
			} else if clone.K3 == k {
				clone.V3 = vals[i]
			} else if clone.K4 == k {
				clone.V4 = vals[i]
			} else {
				allFound = false
				break
			}
		}
		if allFound {
			return Value{Type: TypeRecord5, UnsafePtr: unsafe.Pointer(&clone)}
		}
	case TypeRecordData:
		r := (*RecordData)(orig.UnsafePtr)
		newVals := make([]Value, len(r.Vals))
		copy(newVals, r.Vals)
		allFound := true
		for i, k := range keys {
			found := false
			for j, rk := range r.Keys {
				if rk == k {
					newVals[j] = vals[i]
					found = true
					break
				}
			}
			if !found {
				allFound = false
				break
			}
		}
		if allFound {
			newR := RecordData{Keys: r.Keys, Vals: newVals, Shape: r.Shape}
			return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&newR)}
		}
	}
	cur := orig
	for i, k := range keys {
		cur = RecordSet(cur, k, vals[i])
	}
	return cur
}

func RecordUpdate1(orig Value, k1 string, v1 Value) Value {
	switch orig.Type {
	case TypeRecord1:
		src := (*RecordData1)(orig.UnsafePtr)
		if src.K0 == k1 {
			if src.V0 == v1 {
				return orig
			}
			out := *src
			out.V0 = v1
			return Value{Type: TypeRecord1, UnsafePtr: unsafe.Pointer(&out)}
		}
		return RecordDict2(src.K0, k1, src.V0, v1)
	case TypeRecord2, TypeRecord2Int32:
		shape, f0, f1 := RecordFields2(orig)
		if shape.K0 == k1 {
			if f0 == v1 {
				return orig
			}
			f0 = v1
		} else if shape.K1 == k1 {
			if f1 == v1 {
				return orig
			}
			f1 = v1
		} else {
			return RecordDict3(shape.K0, shape.K1, k1, f0, f1, v1)
		}
		return RecordShape2(shape, f0, f1)
	case TypeRecord3:
		src := (*RecordData3)(orig.UnsafePtr)
		if src.K0 == k1 {
			if src.V0 == v1 {
				return orig
			}
			out := *src
			out.V0 = v1
			return Value{Type: TypeRecord3, UnsafePtr: unsafe.Pointer(&out)}
		} else if src.K1 == k1 {
			if src.V1 == v1 {
				return orig
			}
			out := *src
			out.V1 = v1
			return Value{Type: TypeRecord3, UnsafePtr: unsafe.Pointer(&out)}
		} else if src.K2 == k1 {
			if src.V2 == v1 {
				return orig
			}
			out := *src
			out.V2 = v1
			return Value{Type: TypeRecord3, UnsafePtr: unsafe.Pointer(&out)}
		}
		return RecordDict4(src.K0, src.K1, src.K2, k1, src.V0, src.V1, src.V2, v1)
	case TypeRecord4:
		src := (*RecordData4)(orig.UnsafePtr)
		if src.K0 == k1 {
			if src.V0 == v1 {
				return orig
			}
			out := *src
			out.V0 = v1
			return Value{Type: TypeRecord4, UnsafePtr: unsafe.Pointer(&out)}
		} else if src.K1 == k1 {
			if src.V1 == v1 {
				return orig
			}
			out := *src
			out.V1 = v1
			return Value{Type: TypeRecord4, UnsafePtr: unsafe.Pointer(&out)}
		} else if src.K2 == k1 {
			if src.V2 == v1 {
				return orig
			}
			out := *src
			out.V2 = v1
			return Value{Type: TypeRecord4, UnsafePtr: unsafe.Pointer(&out)}
		} else if src.K3 == k1 {
			if src.V3 == v1 {
				return orig
			}
			out := *src
			out.V3 = v1
			return Value{Type: TypeRecord4, UnsafePtr: unsafe.Pointer(&out)}
		}
		return RecordDict5(src.K0, src.K1, src.K2, src.K3, k1, src.V0, src.V1, src.V2, src.V3, v1)
	case TypeRecord5:
		src := (*RecordData5)(orig.UnsafePtr)
		if src.K0 == k1 {
			if src.V0 == v1 {
				return orig
			}
			out := *src
			out.V0 = v1
			return Value{Type: TypeRecord5, UnsafePtr: unsafe.Pointer(&out)}
		} else if src.K1 == k1 {
			if src.V1 == v1 {
				return orig
			}
			out := *src
			out.V1 = v1
			return Value{Type: TypeRecord5, UnsafePtr: unsafe.Pointer(&out)}
		} else if src.K2 == k1 {
			if src.V2 == v1 {
				return orig
			}
			out := *src
			out.V2 = v1
			return Value{Type: TypeRecord5, UnsafePtr: unsafe.Pointer(&out)}
		} else if src.K3 == k1 {
			if src.V3 == v1 {
				return orig
			}
			out := *src
			out.V3 = v1
			return Value{Type: TypeRecord5, UnsafePtr: unsafe.Pointer(&out)}
		} else if src.K4 == k1 {
			if src.V4 == v1 {
				return orig
			}
			out := *src
			out.V4 = v1
			return Value{Type: TypeRecord5, UnsafePtr: unsafe.Pointer(&out)}
		}
		return RecordSet(orig, k1, v1)
	case TypeRecordData:
		r := (*RecordData)(orig.UnsafePtr)
		idx := -1
		for j, rk := range r.Keys {
			if rk == k1 {
				idx = j
				break
			}
		}
		if idx < 0 {
			return RecordSet(orig, k1, v1)
		}
		if r.Vals[idx] == v1 {
			return orig
		}
		switch len(r.Vals) {
		case 6:
			box := new(recordDataInline6)
			copy(box.buf[:], r.Vals)
			box.buf[idx] = v1
			box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
			return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
		case 7:
			box := new(recordDataInline7)
			copy(box.buf[:], r.Vals)
			box.buf[idx] = v1
			box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
			return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
		case 8:
			box := new(recordDataInline8)
			copy(box.buf[:], r.Vals)
			box.buf[idx] = v1
			box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
			return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
		default:
			newVals := make([]Value, len(r.Vals))
			copy(newVals, r.Vals)
			newVals[idx] = v1
			newR := RecordData{Keys: r.Keys, Vals: newVals, Shape: r.Shape}
			return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&newR)}
		}
	}
	return RecordSet(orig, k1, v1)
}

func RecordUpdate2(orig Value, k1 string, v1 Value, k2 string, v2 Value) Value {
	switch orig.Type {
	case TypeRecord2, TypeRecord2Int32:
		shape, f0, f1 := RecordFields2(orig)
		m1, m2 := true, true
		if shape.K0 == k1 {
			f0 = v1
		} else if shape.K1 == k1 {
			f1 = v1
		} else {
			m1 = false
		}
		if shape.K0 == k2 {
			f0 = v2
		} else if shape.K1 == k2 {
			f1 = v2
		} else {
			m2 = false
		}
		if m1 && m2 {
			return RecordShape2(shape, f0, f1)
		}
	case TypeRecord3:
		clone := *(*RecordData3)(orig.UnsafePtr)
		m1, m2 := true, true
		if clone.K0 == k1 {
			clone.V0 = v1
		} else if clone.K1 == k1 {
			clone.V1 = v1
		} else if clone.K2 == k1 {
			clone.V2 = v1
		} else {
			m1 = false
		}
		if clone.K0 == k2 {
			clone.V0 = v2
		} else if clone.K1 == k2 {
			clone.V1 = v2
		} else if clone.K2 == k2 {
			clone.V2 = v2
		} else {
			m2 = false
		}
		if m1 && m2 {
			return Value{Type: TypeRecord3, UnsafePtr: unsafe.Pointer(&clone)}
		}
	case TypeRecord4:
		clone := *(*RecordData4)(orig.UnsafePtr)
		m1, m2 := true, true
		if clone.K0 == k1 {
			clone.V0 = v1
		} else if clone.K1 == k1 {
			clone.V1 = v1
		} else if clone.K2 == k1 {
			clone.V2 = v1
		} else if clone.K3 == k1 {
			clone.V3 = v1
		} else {
			m1 = false
		}
		if clone.K0 == k2 {
			clone.V0 = v2
		} else if clone.K1 == k2 {
			clone.V1 = v2
		} else if clone.K2 == k2 {
			clone.V2 = v2
		} else if clone.K3 == k2 {
			clone.V3 = v2
		} else {
			m2 = false
		}
		if m1 && m2 {
			return Value{Type: TypeRecord4, UnsafePtr: unsafe.Pointer(&clone)}
		}
	case TypeRecord5:
		clone := *(*RecordData5)(orig.UnsafePtr)
		m1, m2 := true, true
		if clone.K0 == k1 {
			clone.V0 = v1
		} else if clone.K1 == k1 {
			clone.V1 = v1
		} else if clone.K2 == k1 {
			clone.V2 = v1
		} else if clone.K3 == k1 {
			clone.V3 = v1
		} else if clone.K4 == k1 {
			clone.V4 = v1
		} else {
			m1 = false
		}
		if clone.K0 == k2 {
			clone.V0 = v2
		} else if clone.K1 == k2 {
			clone.V1 = v2
		} else if clone.K2 == k2 {
			clone.V2 = v2
		} else if clone.K3 == k2 {
			clone.V3 = v2
		} else if clone.K4 == k2 {
			clone.V4 = v2
		} else {
			m2 = false
		}
		if m1 && m2 {
			return Value{Type: TypeRecord5, UnsafePtr: unsafe.Pointer(&clone)}
		}
	case TypeRecordData:
		r := (*RecordData)(orig.UnsafePtr)
		idx1, idx2 := -1, -1
		for j, rk := range r.Keys {
			if rk == k1 {
				idx1 = j
			}
			if rk == k2 {
				idx2 = j
			}
		}
		if idx1 >= 0 && idx2 >= 0 {
			switch len(r.Vals) {
			case 6:
				box := new(recordDataInline6)
				copy(box.buf[:], r.Vals)
				box.buf[idx1] = v1
				box.buf[idx2] = v2
				box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
			case 7:
				box := new(recordDataInline7)
				copy(box.buf[:], r.Vals)
				box.buf[idx1] = v1
				box.buf[idx2] = v2
				box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
			case 8:
				box := new(recordDataInline8)
				copy(box.buf[:], r.Vals)
				box.buf[idx1] = v1
				box.buf[idx2] = v2
				box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
			default:
				newVals := make([]Value, len(r.Vals))
				copy(newVals, r.Vals)
				newVals[idx1] = v1
				newVals[idx2] = v2
				newR := RecordData{Keys: r.Keys, Vals: newVals, Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&newR)}
			}
		}
	}
	return RecordSetDict(orig, []string{k1, k2}, []Value{v1, v2})
}

func RecordUpdateShape1(orig Value, shape *RecordShape, idx int, k1 string, v1 Value) Value {
	if orig.Type == TypeRecordData && orig.UnsafePtr != nil {
		r := (*RecordData)(orig.UnsafePtr)
		if r.Shape == shape && uint(idx) < uint(len(r.Vals)) {
			if r.Vals[idx] == v1 {
				return orig
			}
			switch len(r.Vals) {
			case 6:
				box := new(recordDataInline6)
				copy(box.buf[:], r.Vals)
				box.buf[idx] = v1
				box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
			case 7:
				box := new(recordDataInline7)
				copy(box.buf[:], r.Vals)
				box.buf[idx] = v1
				box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
			case 8:
				box := new(recordDataInline8)
				copy(box.buf[:], r.Vals)
				box.buf[idx] = v1
				box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
			default:
				newVals := make([]Value, len(r.Vals))
				copy(newVals, r.Vals)
				newVals[idx] = v1
				newR := RecordData{Keys: r.Keys, Vals: newVals, Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&newR)}
			}
		}
	}
	return RecordUpdate1(orig, k1, v1)
}

func RecordUpdateShape2(orig Value, shape *RecordShape, idx1 int, k1 string, v1 Value, idx2 int, k2 string, v2 Value) Value {
	if orig.Type == TypeRecordData && orig.UnsafePtr != nil {
		r := (*RecordData)(orig.UnsafePtr)
		if r.Shape == shape && uint(idx1) < uint(len(r.Vals)) && uint(idx2) < uint(len(r.Vals)) {
			switch len(r.Vals) {
			case 6:
				box := new(recordDataInline6)
				copy(box.buf[:], r.Vals)
				box.buf[idx1] = v1
				box.buf[idx2] = v2
				box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
			case 7:
				box := new(recordDataInline7)
				copy(box.buf[:], r.Vals)
				box.buf[idx1] = v1
				box.buf[idx2] = v2
				box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
			case 8:
				box := new(recordDataInline8)
				copy(box.buf[:], r.Vals)
				box.buf[idx1] = v1
				box.buf[idx2] = v2
				box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
			default:
				newVals := make([]Value, len(r.Vals))
				copy(newVals, r.Vals)
				newVals[idx1] = v1
				newVals[idx2] = v2
				newR := RecordData{Keys: r.Keys, Vals: newVals, Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&newR)}
			}
		}
	}
	return RecordUpdate2(orig, k1, v1, k2, v2)
}

func RecordUpdate3(orig Value, k1 string, v1 Value, k2 string, v2 Value, k3 string, v3 Value) Value {
	switch orig.Type {
	case TypeRecord3:
		clone := *(*RecordData3)(orig.UnsafePtr)
		m1, m2, m3 := true, true, true
		if clone.K0 == k1 {
			clone.V0 = v1
		} else if clone.K1 == k1 {
			clone.V1 = v1
		} else if clone.K2 == k1 {
			clone.V2 = v1
		} else {
			m1 = false
		}
		if clone.K0 == k2 {
			clone.V0 = v2
		} else if clone.K1 == k2 {
			clone.V1 = v2
		} else if clone.K2 == k2 {
			clone.V2 = v2
		} else {
			m2 = false
		}
		if clone.K0 == k3 {
			clone.V0 = v3
		} else if clone.K1 == k3 {
			clone.V1 = v3
		} else if clone.K2 == k3 {
			clone.V2 = v3
		} else {
			m3 = false
		}
		if m1 && m2 && m3 {
			return Value{Type: TypeRecord3, UnsafePtr: unsafe.Pointer(&clone)}
		}
	case TypeRecord4:
		clone := *(*RecordData4)(orig.UnsafePtr)
		m1, m2, m3 := true, true, true
		if clone.K0 == k1 {
			clone.V0 = v1
		} else if clone.K1 == k1 {
			clone.V1 = v1
		} else if clone.K2 == k1 {
			clone.V2 = v1
		} else if clone.K3 == k1 {
			clone.V3 = v1
		} else {
			m1 = false
		}
		if clone.K0 == k2 {
			clone.V0 = v2
		} else if clone.K1 == k2 {
			clone.V1 = v2
		} else if clone.K2 == k2 {
			clone.V2 = v2
		} else if clone.K3 == k2 {
			clone.V3 = v2
		} else {
			m2 = false
		}
		if clone.K0 == k3 {
			clone.V0 = v3
		} else if clone.K1 == k3 {
			clone.V1 = v3
		} else if clone.K2 == k3 {
			clone.V2 = v3
		} else if clone.K3 == k3 {
			clone.V3 = v3
		} else {
			m3 = false
		}
		if m1 && m2 && m3 {
			return Value{Type: TypeRecord4, UnsafePtr: unsafe.Pointer(&clone)}
		}
	case TypeRecord5:
		clone := *(*RecordData5)(orig.UnsafePtr)
		m1, m2, m3 := true, true, true
		if clone.K0 == k1 {
			clone.V0 = v1
		} else if clone.K1 == k1 {
			clone.V1 = v1
		} else if clone.K2 == k1 {
			clone.V2 = v1
		} else if clone.K3 == k1 {
			clone.V3 = v1
		} else if clone.K4 == k1 {
			clone.V4 = v1
		} else {
			m1 = false
		}
		if clone.K0 == k2 {
			clone.V0 = v2
		} else if clone.K1 == k2 {
			clone.V1 = v2
		} else if clone.K2 == k2 {
			clone.V2 = v2
		} else if clone.K3 == k2 {
			clone.V3 = v2
		} else if clone.K4 == k2 {
			clone.V4 = v2
		} else {
			m2 = false
		}
		if clone.K0 == k3 {
			clone.V0 = v3
		} else if clone.K1 == k3 {
			clone.V1 = v3
		} else if clone.K2 == k3 {
			clone.V2 = v3
		} else if clone.K3 == k3 {
			clone.V3 = v3
		} else if clone.K4 == k3 {
			clone.V4 = v3
		} else {
			m3 = false
		}
		if m1 && m2 && m3 {
			return Value{Type: TypeRecord5, UnsafePtr: unsafe.Pointer(&clone)}
		}
	case TypeRecordData:
		r := (*RecordData)(orig.UnsafePtr)
		newVals := make([]Value, len(r.Vals))
		copy(newVals, r.Vals)
		m1, m2, m3 := false, false, false
		for j, rk := range r.Keys {
			if rk == k1 {
				newVals[j] = v1
				m1 = true
			}
			if rk == k2 {
				newVals[j] = v2
				m2 = true
			}
			if rk == k3 {
				newVals[j] = v3
				m3 = true
			}
		}
		if m1 && m2 && m3 {
			newR := RecordData{Keys: r.Keys, Vals: newVals, Shape: r.Shape}
			return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&newR)}
		}
	}
	return RecordSetDict(orig, []string{k1, k2, k3}, []Value{v1, v2, v3})
}

func RecordUpdate(orig Value, updates map[string]Value) Value {
	keys := make([]string, 0, len(updates))
	vals := make([]Value, 0, len(updates))
	for k, v := range updates {
		keys = append(keys, k)
		vals = append(vals, v)
	}
	return RecordUpdateDict(orig, keys, vals)
}

type ConstructorData []Value

func Constructor(tag string, args []Value) Value {
	ptr := unsafe.Pointer(nil)
	if len(args) > 0 {
		ptr = unsafe.Pointer(&args[0])
	}
	return Value{Type: TypeConstructor, UnsafePtr: ptr}
}

type ConstructorData0 struct{}

func Constructor0(tag string) Value {
	return Value{Type: TypeConstructor, UnsafePtr: unsafe.Pointer(&ConstructorData0{})}
}

type ConstructorData1 struct{ V0 Value }

func Constructor1(tag string, v0 Value) Value {
	return Value{Type: TypeConstructor, UnsafePtr: unsafe.Pointer(&ConstructorData1{v0})}
}

type ConstructorData2 struct{ V0, V1 Value }

func Constructor2(tag string, v0, v1 Value) Value {
	return Value{Type: TypeConstructor, UnsafePtr: unsafe.Pointer(&ConstructorData2{v0, v1})}
}

type ConstructorData3 struct{ V0, V1, V2 Value }

func Constructor3(tag string, v0, v1, v2 Value) Value {
	return Value{Type: TypeConstructor, UnsafePtr: unsafe.Pointer(&ConstructorData3{v0, v1, v2})}
}

type ConstructorData4 struct{ V0, V1, V2, V3 Value }

func Constructor4(tag string, v0, v1, v2, v3 Value) Value {
	return Value{Type: TypeConstructor, UnsafePtr: unsafe.Pointer(&ConstructorData4{v0, v1, v2, v3})}
}

type ConstructorData5 struct{ V0, V1, V2, V3, V4 Value }

func Constructor5(tag string, v0, v1, v2, v3, v4 Value) Value {
	return Value{Type: TypeConstructor, UnsafePtr: unsafe.Pointer(&ConstructorData5{v0, v1, v2, v3, v4})}
}

var EscapeSink any
var escapeAlwaysFalse bool

func forceEscape(f any) {
	// As in Go's internal/abi.Escape, a variable (not a constant) keeps the
	// global store visible to escape analysis without executing it. Never set
	// escapeAlwaysFalse: closures must escape without a shared write or lock.
	if escapeAlwaysFalse {
		EscapeSink = f
	}
}

// Function with 1 arg (curried)
func Func(f func(Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}

// FuncCapInt constructs a 1-arg Value function carrying one int64 capture in
// Value.IntVal. When passed a non-capturing top-level Go function, this
// allocates zero heap memory.
func FuncCapInt(f func(int64, Value) Value, cap int64) Value {
	forceEscape(f)
	return Value{Type: TypeFuncCapInt, IntVal: cap, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}

// FuncCapIntPtr returns the stable Go funcval pointer for a top-level
// scalar-capture function so interpreter loops can directly dispatch known
// targets via `k.Type == TypeFuncCapInt && k.UnsafePtr == ptr` with an exact
// `Apply` fallback for any external or dynamic closure.
func FuncCapIntPtr(f func(int64, Value) Value) unsafe.Pointer {
	forceEscape(f)
	return *(*unsafe.Pointer)(unsafe.Pointer(&f))
}

// FuncPtr returns the stable Go funcval pointer for a unary Value function.
func FuncPtr(f func(Value) Value) unsafe.Pointer {
	forceEscape(f)
	return *(*unsafe.Pointer)(unsafe.Pointer(&f))
}

// FuncCapInt2 constructs a 1-arg Value function carrying two int64 captures.
// When both values fit in signed int32 (all canonical PureScript Ints), they
// are packed into Value.IntVal with zero heap allocations; wider 64-bit values
// fall back to an ordinary Go closure invoking wide(c1, c2, arg).
func FuncCapInt2(packed func(int64, Value) Value, wide func(int64, int64, Value) Value, c1, c2 int64) Value {
	if (uint64(c1+(1<<31))|uint64(c2+(1<<31)))>>32 == 0 {
		forceEscape(packed)
		return Value{
			Type:      TypeFuncCapInt,
			IntVal:    int64(uint64(uint32(c1)) | (uint64(uint32(c2)) << 32)),
			UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&packed)),
		}
	}
	return funcCapInt2Slow(wide, c1, c2)
}

//go:noinline
func funcCapInt2Slow(wide func(int64, int64, Value) Value, c1, c2 int64) Value {
	return Func(func(arg Value) Value { return wide(c1, c2, arg) })
}

// Function constructors
func Func2(f func(Value, Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc2, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}
func Func3(f func(Value, Value, Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc3, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}
func Func4(f func(Value, Value, Value, Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc4, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}
func Func5(f func(Value, Value, Value, Value, Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc5, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}
func Func6(f func(Value, Value, Value, Value, Value, Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc6, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}
func Func7(f func(Value, Value, Value, Value, Value, Value, Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc7, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}
func Func8(f func(Value, Value, Value, Value, Value, Value, Value, Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc8, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}
func Func9(f func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc9, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}
func Func10(f func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc10, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}
func Func11(f func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc11, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}

func FuncAny(f any) Value {
	ptr := new(any)
	*ptr = f
	return Value{Type: TypeFunc, UnsafePtr: unsafe.Pointer(ptr)}
}

// Function data is immutable metadata owned by the callback, not a global
// registry. The ordinary entry remains callable through every Apply variant.
// Keeping a separate tag avoids depending on Go's closure memory layout.
type functionData struct {
	function Value
	data     any
}

func WithFunctionData(function Value, data any) Value {
	if function.Type == TypeFunctionData {
		function = (*functionData)(function.UnsafePtr).function
	}
	switch function.Type {
	case TypeFunc, TypeFunc2, TypeFunc3, TypeFunc4, TypeFunc5,
		TypeFunc6, TypeFunc7, TypeFunc8, TypeFunc9, TypeFunc10, TypeFunc11,
		TypeCountedIntIter, TypeIntAddFunc, TypeIntFnChain, TypeFuncCapInt:
	default:
		panic("WithFunctionData requires a function")
	}
	return Value{Type: TypeFunctionData, UnsafePtr: unsafe.Pointer(&functionData{function, data})}
}

// MemoSuperclassThunk caches the result of a 1-arg superclass dictionary thunk
// (`\_ -> superclassDict`) after its first invocation. Uses an atomic pointer
// so concurrent readers are race-free and re-entrant initialization cannot deadlock.
func MemoSuperclassThunk(fn Value) Value {
	var cached atomic.Pointer[Value]
	return Func(func(arg Value) Value {
		if p := cached.Load(); p != nil {
			return *p
		}
		v := Apply(fn, arg)
		p := new(Value)
		*p = v
		cached.CompareAndSwap(nil, p)
		return v
	})
}

// Only an exact metadata type is recognized. Partial application returns the
// ordinary partial callback: metadata describing the full call no longer fits.
func FunctionData[T any](function Value) (T, bool) {
	if function.Type == TypeFunctionData && function.UnsafePtr != nil {
		data, ok := (*functionData)(function.UnsafePtr).data.(T)
		return data, ok
	}
	if function.Type == TypeIntFnChain && function.UnsafePtr != nil {
		buf := (*intFnChainBuf)(function.UnsafePtr)
		n := int(function.IntVal)
		var fn any = func(x int64) int64 {
			fns := buf.fns[:n]
			for _, f := range fns {
				x = f(x)
			}
			return x
		}
		if data, ok := fn.(T); ok {
			return data, true
		}
	}
	var zero T
	return zero, false
}

// Persistent copy-on-write flat buffer for composed Int -> Int function chains.
// Value{Type: TypeIntFnChain, IntVal: n, UnsafePtr: buf} owns the immutable
// prefix buf.fns[:n]. A linear append claims slot n via CAS(owner, n, n+1);
// any forked/shared append copies into a fresh buffer, keeping persistence and
// concurrent reads 100% race-free with O(log N) slice allocations.
type intFnChainBuf struct {
	fns   []func(int64) int64
	owner atomic.Int32
}

func ExtractIntFn(v Value) func(int64) int64 {
	return extractIntFn(v)
}

func extractIntFn(v Value) func(int64) int64 {
	if v.Type == TypeIntAddFunc {
		d := v.IntVal
		return func(x int64) int64 { return IntAdd(x, d) }
	}
	if fn, ok := FunctionData[func(int64) int64](v); ok {
		return fn
	}
	return func(x int64) int64 { return Apply(v, Int(x)).IntVal }
}

// ComposeIntFn composes two Int -> Int functions (outer(inner(x))) into a flat
// persistent copy-on-write chain so arbitrarily deep compositions execute in a
// tight loop without nested closures or per-stage Value boxing.
func ComposeIntFn(outer, inner Value) Value {
	if inner.Type == TypeIntFnChain && inner.UnsafePtr != nil {
		inBuf := (*intFnChainBuf)(inner.UnsafePtr)
		inN := int(inner.IntVal)
		if outer.Type == TypeIntFnChain && outer.UnsafePtr != nil {
			outBuf := (*intFnChainBuf)(outer.UnsafePtr)
			outN := int(outer.IntVal)
			total := inN + outN
			if total <= len(inBuf.fns) && inBuf.owner.CompareAndSwap(int32(inN), int32(total)) {
				copy(inBuf.fns[inN:total], outBuf.fns[:outN])
				return Value{Type: TypeIntFnChain, IntVal: int64(total), UnsafePtr: unsafe.Pointer(inBuf)}
			}
			newCap := total
			if newCap < 8 {
				newCap = 8
			}
			fns := make([]func(int64) int64, newCap)
			copy(fns[:inN], inBuf.fns[:inN])
			copy(fns[inN:total], outBuf.fns[:outN])
			nb := &intFnChainBuf{fns: fns}
			nb.owner.Store(int32(total))
			return Value{Type: TypeIntFnChain, IntVal: int64(total), UnsafePtr: unsafe.Pointer(nb)}
		}
		fo := extractIntFn(outer)
		if inN < len(inBuf.fns) && inBuf.owner.CompareAndSwap(int32(inN), int32(inN+1)) {
			inBuf.fns[inN] = fo
			return Value{Type: TypeIntFnChain, IntVal: int64(inN + 1), UnsafePtr: unsafe.Pointer(inBuf)}
		}
		newCap := inN * 2
		if newCap < 8 {
			newCap = 8
		}
		fns := make([]func(int64) int64, newCap)
		copy(fns[:inN], inBuf.fns[:inN])
		fns[inN] = fo
		nb := &intFnChainBuf{fns: fns}
		nb.owner.Store(int32(inN + 1))
		return Value{Type: TypeIntFnChain, IntVal: int64(inN + 1), UnsafePtr: unsafe.Pointer(nb)}
	}
	fi := extractIntFn(inner)
	if outer.Type == TypeIntFnChain && outer.UnsafePtr != nil {
		outBuf := (*intFnChainBuf)(outer.UnsafePtr)
		outN := int(outer.IntVal)
		total := 1 + outN
		newCap := total * 2
		if newCap < 8 {
			newCap = 8
		}
		fns := make([]func(int64) int64, newCap)
		fns[0] = fi
		copy(fns[1:total], outBuf.fns[:outN])
		nb := &intFnChainBuf{fns: fns}
		nb.owner.Store(int32(total))
		return Value{Type: TypeIntFnChain, IntVal: int64(total), UnsafePtr: unsafe.Pointer(nb)}
	}
	fo := extractIntFn(outer)
	fns := make([]func(int64) int64, 8)
	fns[0] = fi
	fns[1] = fo
	nb := &intFnChainBuf{fns: fns}
	nb.owner.Store(2)
	return Value{Type: TypeIntFnChain, IntVal: 2, UnsafePtr: unsafe.Pointer(nb)}
}

// MakeIntFnChain wraps a prebuilt slice of Int -> Int stages as an immutable
// TypeIntFnChain Value. When seed is non-nil (non-identity), seed runs first.
func MakeIntFnChain(seed *Value, fns []func(int64) int64) Value {
	if seed == nil {
		nb := &intFnChainBuf{fns: fns}
		nb.owner.Store(int32(len(fns)))
		return Value{Type: TypeIntFnChain, IntVal: int64(len(fns)), UnsafePtr: unsafe.Pointer(nb)}
	}
	if seed.Type == TypeIntFnChain && seed.UnsafePtr != nil {
		inBuf := (*intFnChainBuf)(seed.UnsafePtr)
		inN := int(seed.IntVal)
		total := inN + len(fns)
		all := make([]func(int64) int64, total)
		copy(all[:inN], inBuf.fns[:inN])
		copy(all[inN:], fns)
		nb := &intFnChainBuf{fns: all}
		nb.owner.Store(int32(total))
		return Value{Type: TypeIntFnChain, IntVal: int64(total), UnsafePtr: unsafe.Pointer(nb)}
	}
	all := make([]func(int64) int64, len(fns)+1)
	all[0] = extractIntFn(*seed)
	copy(all[1:], fns)
	nb := &intFnChainBuf{fns: all}
	nb.owner.Store(int32(len(all)))
	return Value{Type: TypeIntFnChain, IntVal: int64(len(all)), UnsafePtr: unsafe.Pointer(nb)}
}

// IntActionFromInt64 exposes a zero-argument func() int64 action as func() int
// without a per-call trampoline closure on 64-bit targets, where int and int64
// share identical width and register ABI. 32-bit targets adapt cleanly.
func IntActionFromInt64(fn func() int64) func() int {
	if ^uint(0)>>63 == 1 {
		return *(*func() int)(unsafe.Pointer(&fn))
	}
	return func() int { return int(fn()) }
}

// CountedIntIterator attaches nonnegative repetition metadata to a two-argument
// iterator function of the form (f, x) -> f^count(x). Negative counts keep the
// ordinary function unchanged so their divergence/error path stays intact.
type countedIntIter struct {
	count int64
}

type countedIntPartial struct {
	count int64
	inner Value
}

func CountedIntIteratorValue(count int64) Value {
	return Value{Type: TypeCountedIntIter, IntVal: count}
}

func IntAddFunc(delta int64) Value {
	return Value{Type: TypeIntAddFunc, IntVal: delta}
}

func CountedIntIterator(count int64, fn Value) Value {
	if count < 0 {
		return fn
	}
	return Value{Type: TypeCountedIntIter, IntVal: count}
}

// TryComposeCountedIntIterators composes two nonnegative counted iterators
// (\f x -> m (n f) x) by (f^b)^a = f^(a*b) with zero heap allocation whenever
// a*b fits in int64. Returns Value{} (Type == 0) otherwise.
func TryComposeCountedIntIterators(m, n Value) Value {
	if m.Type == TypeCountedIntIter && n.Type == TypeCountedIntIter {
		mc, nc := m.IntVal, n.IntVal
		if mc == 0 || nc == 0 {
			return Value{Type: TypeCountedIntIter, IntVal: 0}
		}
		if nc <= math.MaxInt64/mc {
			return Value{Type: TypeCountedIntIter, IntVal: mc * nc}
		}
	}
	return Value{}
}

// TryAddCountedIntIterators combines two nonnegative counted iterators
// (\f x -> m f (n f x)) by f^a(f^b(x)) = f^(a+b)(x) with zero heap allocation
// whenever a+b fits in int64. Returns Value{} (Type == 0) otherwise.
func TryAddCountedIntIterators(m, n Value) Value {
	if m.Type == TypeCountedIntIter && n.Type == TypeCountedIntIter {
		mc, nc := m.IntVal, n.IntVal
		if nc <= math.MaxInt64-mc {
			return Value{Type: TypeCountedIntIter, IntVal: mc + nc}
		}
	}
	return Value{}
}

//go:noinline
func ComposeCountedIntIteratorsSlow(m, n Value) Value {
	if c := TryComposeCountedIntIterators(m, n); c.Type != 0 {
		return c
	}
	return Func2(func(f, x Value) Value {
		return Apply2(m, Apply(n, f), x)
	})
}

// ComposeCountedIntIteratorsFast composes two iterators (\f x -> m (n f) x)
// with a zero-allocation fast path when both operands are nonnegative 31-bit
// counted iterators (so m*n < 2^62 cannot overflow int64).
func ComposeCountedIntIteratorsFast(m, n Value) Value {
	if m.Type == TypeCountedIntIter && n.Type == TypeCountedIntIter && uint64(m.IntVal|n.IntVal) < (1<<31) {
		return Value{Type: TypeCountedIntIter, IntVal: m.IntVal * n.IntVal}
	}
	return ComposeCountedIntIteratorsSlow(m, n)
}

//go:noinline
func AddCountedIntIteratorsSlow(m, n Value) Value {
	if c := TryAddCountedIntIterators(m, n); c.Type != 0 {
		return c
	}
	return Func2(func(f, x Value) Value {
		return Apply2(m, f, Apply2(n, f, x))
	})
}

// AddCountedIntIteratorsFast adds two iterators (\f x -> m f (n f x)) with a
// zero-allocation fast path when both operands are nonnegative 62-bit counted
// iterators (so m+n cannot overflow int64).
func AddCountedIntIteratorsFast(m, n Value) Value {
	if m.Type == TypeCountedIntIter && n.Type == TypeCountedIntIter && uint64(m.IntVal|n.IntVal) < (1<<62) {
		return Value{Type: TypeCountedIntIter, IntVal: m.IntVal + n.IntVal}
	}
	return AddCountedIntIteratorsSlow(m, n)
}

//go:noinline
func SuccCountedIterOuterSlow(n Value) Value {
	if n.Type == TypeCountedIntIter && n.IntVal < math.MaxInt64 {
		return Value{Type: TypeCountedIntIter, IntVal: n.IntVal + 1}
	}
	return Func2(func(f, x Value) Value {
		return Apply(f, Apply2(n, f, x))
	})
}

//go:noinline
func SuccCountedIterInnerSlow(n Value) Value {
	if n.Type == TypeCountedIntIter && n.IntVal < math.MaxInt64 {
		return Value{Type: TypeCountedIntIter, IntVal: n.IntVal + 1}
	}
	return Func2(func(f, x Value) Value {
		return Apply2(n, f, Apply(f, x))
	})
}

// ComposeCountedIntIterators preserves exact counted-iteration metadata across
// higher-order iterator composition (\f x -> m (n f) x) by (f^b)^a = f^(a*b)
// whenever both operands are proven nonnegative counted iterators and a*b fits
// in int64. Any non-counted operand or overflow retains fallback untouched.
func ComposeCountedIntIterators(m, n, fallback Value) Value {
	if c := TryComposeCountedIntIterators(m, n); c.Type != 0 {
		return c
	}
	return fallback
}

func makeCountedIntPartial(count int64, fn Value) Value {
	if count > 0 {
		if inner, ok := FunctionData[countedIntPartial](fn); ok && inner.count >= 0 {
			if inner.count == 0 {
				count = 0
				fn = inner.inner
			} else if inner.count <= math.MaxInt64/count {
				count *= inner.count
				fn = inner.inner
			}
		}
	}
	if count > 0 && fn.Type == TypeIntAddFunc {
		return Value{Type: TypeIntAddFunc, IntVal: int64(int32(uint32(count) * uint32(fn.IntVal)))}
	}
	return WithFunctionData(
		Func(func(x Value) Value { return CountedIterApply(count, fn, x) }),
		countedIntPartial{count: count, inner: fn},
	)
}

// CountedIterApply evaluates callback^remaining(result) for remaining >= 0 on
// any Value type. Nested counted-iterator partial applications flatten by
// (g^m)^n(x) = g^(n*m)(x) when n*m fits in int64, preserving invocation order,
// side effects and panic points identically. Pure additive Int32 endomorphisms
// (TypeIntAddFunc) collapse in O(1) modulo-2^32 two's-complement arithmetic.
func CountedIterApply(remaining int64, callback Value, result Value) Value {
	if remaining == 0 {
		return result
	}
	for remaining > 0 {
		partial, ok := FunctionData[countedIntPartial](callback)
		if !ok || partial.count < 0 {
			break
		}
		if partial.count == 0 {
			return result
		}
		if partial.count > math.MaxInt64/remaining {
			break
		}
		remaining *= partial.count
		callback = partial.inner
	}
	if callback.Type == TypeIntAddFunc {
		return Int(int64(int32(uint32(result.IntVal) + uint32(remaining)*uint32(callback.IntVal))))
	}
	if native, ok := FunctionData[func(int64) int64](callback); ok {
		v := result.IntVal
		for ; remaining > 0; remaining-- {
			v = native(v)
		}
		return Int(v)
	}
	if callback.Type == TypeFunctionData && callback.UnsafePtr != nil {
		callback = (*functionData)(callback.UnsafePtr).function
	}
	if callback.Type == TypeFunc && callback.UnsafePtr != nil {
		fn := *(*func(Value) Value)(unsafe.Pointer(&callback.UnsafePtr))
		for ; remaining > 0; remaining-- {
			result = fn(result)
		}
		return result
	}
	if callback.Type == TypeFuncCapInt && callback.UnsafePtr != nil {
		fn := *(*func(int64, Value) Value)(unsafe.Pointer(&callback.UnsafePtr))
		capVal := callback.IntVal
		for ; remaining > 0; remaining-- {
			result = fn(capVal, result)
		}
		return result
	}
	for ; remaining > 0; remaining-- {
		result = Apply(callback, result)
	}
	return result
}

// CountedIntApply evaluates callback^remaining(result) for remaining >= 0.
// Nested counted-iterator partial applications flatten by (g^m)^n(x) = g^(n*m)(x)
// when n >= 0, m >= 0 and n*m fits in int64, preserving invocation order,
// side effects and panic points identically. Pure additive Int32 endomorphisms
// (TypeIntAddFunc) collapse exactly in modulo-2^32 two's-complement arithmetic.
func CountedIntApply(remaining int64, callback Value, result int64) int64 {
	if remaining == 0 {
		return result
	}
	for remaining > 0 {
		partial, ok := FunctionData[countedIntPartial](callback)
		if !ok || partial.count < 0 {
			break
		}
		if partial.count == 0 {
			return result
		}
		if partial.count > math.MaxInt64/remaining {
			break
		}
		remaining *= partial.count
		callback = partial.inner
	}
	if callback.Type == TypeIntAddFunc {
		return int64(int32(uint32(result) + uint32(remaining)*uint32(callback.IntVal)))
	}
	if native, ok := FunctionData[func(int64) int64](callback); ok {
		for ; remaining > 0; remaining-- {
			result = native(result)
		}
		return result
	}
	if callback.Type == TypeFunctionData && callback.UnsafePtr != nil {
		callback = (*functionData)(callback.UnsafePtr).function
	}
	if callback.Type == TypeFunc && callback.UnsafePtr != nil {
		fn := *(*func(Value) Value)(unsafe.Pointer(&callback.UnsafePtr))
		for ; remaining > 0; remaining-- {
			result = fn(Int(result)).IntVal
		}
		return result
	}
	if callback.Type == TypeFuncCapInt && callback.UnsafePtr != nil {
		fn := *(*func(int64, Value) Value)(unsafe.Pointer(&callback.UnsafePtr))
		capVal := callback.IntVal
		for ; remaining > 0; remaining-- {
			result = fn(capVal, Int(result)).IntVal
		}
		return result
	}
	for ; remaining > 0; remaining-- {
		result = Apply(callback, Int(result)).IntVal
	}
	return result
}

func Apply(f Value, arg Value) Value {
	if f.Type == TypeFunc && f.UnsafePtr != nil {
		return (*(*func(Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg)
	}
	if f.Type == TypeFuncCapInt && f.UnsafePtr != nil {
		return (*(*func(int64, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(f.IntVal, arg)
	}
	return applySlow(f, arg)
}

//go:noinline
func applySlow(f Value, arg Value) Value {
	switch f.Type {
	case TypeIntAddFunc:
		return Int(IntAdd(arg.IntVal, f.IntVal))
	case TypeIntFnChain:
		buf := (*intFnChainBuf)(f.UnsafePtr)
		x := arg.IntVal
		for _, fn := range buf.fns[:f.IntVal] {
			x = fn(x)
		}
		return Int(x)
	case TypeCountedIntIter:
		return makeCountedIntPartial(f.IntVal, arg)
	}
	if f.UnsafePtr == nil {
		panic("PANIC in Apply: f.Type = " + rtItoa(int64(f.Type)) + ", f.UnsafePtr is nil")
	}
	switch f.Type {
	case TypeFunctionData:
		fd := (*functionData)(f.UnsafePtr)
		if iter, ok := fd.data.(countedIntIter); ok && iter.count >= 0 {
			return makeCountedIntPartial(iter.count, arg)
		}
		f = fd.function
		if f.Type == TypeFuncCapInt && f.UnsafePtr != nil {
			return (*(*func(int64, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(f.IntVal, arg)
		}
		if f.Type != TypeFunc || f.UnsafePtr == nil {
			return Apply(f, arg)
		}
		fallthrough
	case TypeFunc:
		return (*(*func(Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg)
	case TypeFuncCapInt:
		return (*(*func(int64, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(f.IntVal, arg)
	case TypeFunc2:
		fn := *(*func(Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg, a) })
	case TypeFunc3:
		fn := *(*func(Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg, a, b) })
	case TypeFunc4:
		fn := *(*func(Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func3(func(a, b, c Value) Value { return fn(arg, a, b, c) })
	case TypeFunc5:
		fn := *(*func(Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func4(func(a, b, c, d Value) Value { return fn(arg, a, b, c, d) })
	case TypeFunc6:
		fn := *(*func(Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func5(func(a, b, c, d, e Value) Value { return fn(arg, a, b, c, d, e) })
	case TypeFunc7:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func6(func(a, b, c, d, e, f Value) Value { return fn(arg, a, b, c, d, e, f) })
	case TypeFunc8:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func7(func(a, b, c, d, e, f, g Value) Value { return fn(arg, a, b, c, d, e, f, g) })
	case TypeFunc9:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func8(func(a, b, c, d, e, f, g, h Value) Value { return fn(arg, a, b, c, d, e, f, g, h) })
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func9(func(a, b, c, d, e, f, g, h, i Value) Value { return fn(arg, a, b, c, d, e, f, g, h, i) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func10(func(a, b, c, d, e, f, g, h, i, j Value) Value { return fn(arg, a, b, c, d, e, f, g, h, i, j) })
	case TypeLazy, TypeLazyStep, TypeLazyInt, TypeLazyFloat, TypeLazyBool, TypeLazyString:
		return LazyForce(f)
	default:
		panic("Attempted to apply a non-function")
	}
}

// ApplyN invokes saturated functions directly and captures partial arguments once.
// A smaller arity falls back to sequential application so curried functions and
// overapplication keep their evaluation order.
func Apply2(f Value, arg1, arg2 Value) Value {
	if f.Type == TypeFunc2 && f.UnsafePtr != nil {
		return (*(*func(Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2)
	}
	return apply2Slow(f, arg1, arg2)
}

//go:noinline
func apply2Slow(f Value, arg1, arg2 Value) Value {
	switch f.Type {
	case TypeCountedIntIter:
		if f.IntVal == 0 {
			return arg2
		}
		if arg1.Type == TypeIntAddFunc {
			return Int(int64(int32(uint32(arg2.IntVal) + uint32(f.IntVal)*uint32(arg1.IntVal))))
		}
		return CountedIterApply(f.IntVal, arg1, arg2)
	case TypeFunctionData:
		fd := (*functionData)(f.UnsafePtr)
		if iter, ok := fd.data.(countedIntIter); ok && iter.count >= 0 {
			return CountedIterApply(iter.count, arg1, arg2)
		}
		return Apply2(fd.function, arg1, arg2)
	case TypeFunc2:
		return (*(*func(Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2)
	case TypeFunc3:
		fn := *(*func(Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, a) })
	case TypeFunc4:
		fn := *(*func(Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg1, arg2, a, b) })
	case TypeFunc5:
		fn := *(*func(Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func3(func(a, b, c Value) Value { return fn(arg1, arg2, a, b, c) })
	case TypeFunc6:
		fn := *(*func(Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func4(func(a, b, c, d Value) Value { return fn(arg1, arg2, a, b, c, d) })
	case TypeFunc7:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func5(func(a, b, c, d, e Value) Value { return fn(arg1, arg2, a, b, c, d, e) })
	case TypeFunc8:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func6(func(a, b, c, d, e, f Value) Value { return fn(arg1, arg2, a, b, c, d, e, f) })
	case TypeFunc9:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func7(func(a, b, c, d, e, f, g Value) Value { return fn(arg1, arg2, a, b, c, d, e, f, g) })
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func8(func(a, b, c, d, e, f, g, h Value) Value { return fn(arg1, arg2, a, b, c, d, e, f, g, h) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func9(func(a, b, c, d, e, f, g, h, i Value) Value { return fn(arg1, arg2, a, b, c, d, e, f, g, h, i) })
	}
	return Apply(Apply(f, arg1), arg2)
}

func Apply3(f Value, arg1, arg2, arg3 Value) Value {
	if f.Type == TypeFunc3 && f.UnsafePtr != nil {
		return (*(*func(Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3)
	}
	return apply3Slow(f, arg1, arg2, arg3)
}

//go:noinline
func apply3Slow(f Value, arg1, arg2, arg3 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply3((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3)
	case TypeFunc3:
		return (*(*func(Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3)
	case TypeFunc4:
		fn := *(*func(Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, a) })
	case TypeFunc5:
		fn := *(*func(Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg1, arg2, arg3, a, b) })
	case TypeFunc6:
		fn := *(*func(Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func3(func(a, b, c Value) Value { return fn(arg1, arg2, arg3, a, b, c) })
	case TypeFunc7:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func4(func(a, b, c, d Value) Value { return fn(arg1, arg2, arg3, a, b, c, d) })
	case TypeFunc8:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func5(func(a, b, c, d, e Value) Value { return fn(arg1, arg2, arg3, a, b, c, d, e) })
	case TypeFunc9:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func6(func(a, b, c, d, e, f Value) Value { return fn(arg1, arg2, arg3, a, b, c, d, e, f) })
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func7(func(a, b, c, d, e, f, g Value) Value { return fn(arg1, arg2, arg3, a, b, c, d, e, f, g) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func8(func(a, b, c, d, e, f, g, h Value) Value { return fn(arg1, arg2, arg3, a, b, c, d, e, f, g, h) })
	}
	return Apply(Apply2(f, arg1, arg2), arg3)
}

func Apply4(f Value, arg1, arg2, arg3, arg4 Value) Value {
	if f.Type == TypeFunc4 && f.UnsafePtr != nil {
		return (*(*func(Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4)
	}
	return apply4Slow(f, arg1, arg2, arg3, arg4)
}

//go:noinline
func apply4Slow(f Value, arg1, arg2, arg3, arg4 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply4((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3, arg4)
	case TypeFunc4:
		return (*(*func(Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4)
	case TypeFunc5:
		fn := *(*func(Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, arg4, a) })
	case TypeFunc6:
		fn := *(*func(Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg1, arg2, arg3, arg4, a, b) })
	case TypeFunc7:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func3(func(a, b, c Value) Value { return fn(arg1, arg2, arg3, arg4, a, b, c) })
	case TypeFunc8:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func4(func(a, b, c, d Value) Value { return fn(arg1, arg2, arg3, arg4, a, b, c, d) })
	case TypeFunc9:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func5(func(a, b, c, d, e Value) Value { return fn(arg1, arg2, arg3, arg4, a, b, c, d, e) })
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func6(func(a, b, c, d, e, f Value) Value { return fn(arg1, arg2, arg3, arg4, a, b, c, d, e, f) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func7(func(a, b, c, d, e, f, g Value) Value { return fn(arg1, arg2, arg3, arg4, a, b, c, d, e, f, g) })
	}
	return Apply(Apply3(f, arg1, arg2, arg3), arg4)
}

func Apply5(f Value, arg1, arg2, arg3, arg4, arg5 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply5((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3, arg4, arg5)
	case TypeFunc5:
		return (*(*func(Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4, arg5)
	case TypeFunc6:
		fn := *(*func(Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, a) })
	case TypeFunc7:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, a, b) })
	case TypeFunc8:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func3(func(a, b, c Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, a, b, c) })
	case TypeFunc9:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func4(func(a, b, c, d Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, a, b, c, d) })
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func5(func(a, b, c, d, e Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, a, b, c, d, e) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func6(func(a, b, c, d, e, f Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, a, b, c, d, e, f) })
	}
	return Apply(Apply4(f, arg1, arg2, arg3, arg4), arg5)
}

func ArrayAccess(arr Value, index int) Value {
	if arr.Type == TypeArray {
		return ValueSlice(arr)[index]
	}
	if arr.Type == TypeInt32Array {
		return Int(int64(Int32Slice(arr)[index]))
	}
	if arr.Type == TypeIntArray {
		return Int(Int64Slice(arr)[index])
	}
	if arr.Type == TypeStringArray {
		return Str(StringSlice(arr)[index])
	}
	if arr.Type == TypeFloatArray {
		return Float(Float64Slice(arr)[index])
	}
	if arr.Type == TypeTypedArray {
		return (*(*typedArrayOps)(arr.UnsafePtr)).get(index)
	}
	return ValueSlice(arr)[index]
}

func ArrayLength(arr Value) int {
	if arr.Type == TypeArray {
		if arr.UnsafePtr == nil {
			return 0
		}
		return len(*(*[]Value)(arr.UnsafePtr))
	}
	return int(arr.IntVal)
}

//go:noinline
func SumIntArraySlow(input Value, result int64) int64 {
	if input.Type == TypeIntArray {
		items := Int64Slice(input)
		if len(items) < 8 {
			for _, v := range items {
				result = IntAdd(result, v)
			}
			return result
		}
		var a0, a1, a2, a3, a4, a5, a6, a7 int64
		i := 0
		for ; i <= len(items)-8; i += 8 {
			c := items[i : i+8]
			a0 += c[0]
			a1 += c[1]
			a2 += c[2]
			a3 += c[3]
			a4 += c[4]
			a5 += c[5]
			a6 += c[6]
			a7 += c[7]
		}
		for ; i < len(items); i++ {
			a0 += items[i]
		}
		return int64(int32((((result + a0) + (a1 + a2)) + ((a3 + a4) + (a5 + a6))) + a7))
	}
	items := ValueSlice(input)
	if len(items) < 8 {
		for _, v := range items {
			result = IntAdd(result, v.IntVal)
		}
		return result
	}
	var a0, a1, a2, a3, a4, a5, a6, a7 int64
	i := 0
	for ; i <= len(items)-8; i += 8 {
		c := items[i : i+8]
		a0 += c[0].IntVal
		a1 += c[1].IntVal
		a2 += c[2].IntVal
		a3 += c[3].IntVal
		a4 += c[4].IntVal
		a5 += c[5].IntVal
		a6 += c[6].IntVal
		a7 += c[7].IntVal
	}
	for ; i < len(items); i++ {
		a0 += items[i].IntVal
	}
	return int64(int32((((result + a0) + (a1 + a2)) + ((a3 + a4) + (a5 + a6))) + a7))
}

func Any(v any) Value {
	switch val := v.(type) {
	case Value:
		return val
	case foreignUndefined:
		return Value{}
	}
	ptr := new(any)
	*ptr = v
	return Value{Type: TypeAny, UnsafePtr: unsafe.Pointer(ptr)}
}

func UncurriedApp2(fn Value, a, b Value) Value {
	if fn.Type == TypeFunc2 {
		return (*(*func(Value, Value) Value)(unsafe.Pointer(&fn.UnsafePtr)))(a, b)
	}
	return uncurriedApp2Slow(fn, a, b)
}

//go:noinline
func uncurriedApp2Slow(fn Value, a, b Value) Value {
	if fn.Type == TypeFunctionData || fn.Type == TypeCountedIntIter {
		return Apply2(fn, a, b)
	}
	return Apply(Apply(fn, a), b)
}

func UncurriedApp3(fn Value, a, b, c Value) Value {
	if fn.Type == TypeFunc3 {
		return (*(*func(Value, Value, Value) Value)(unsafe.Pointer(&fn.UnsafePtr)))(a, b, c)
	}
	return uncurriedApp3Slow(fn, a, b, c)
}

//go:noinline
func uncurriedApp3Slow(fn Value, a, b, c Value) Value {
	if fn.Type == TypeFunctionData {
		return Apply3(fn, a, b, c)
	}
	return Apply(Apply(Apply(fn, a), b), c)
}

func UncurriedApp4(fn Value, a, b, c, d Value) Value {
	if fn.Type == TypeFunc4 {
		return (*(*func(Value, Value, Value, Value) Value)(unsafe.Pointer(&fn.UnsafePtr)))(a, b, c, d)
	}
	return uncurriedApp4Slow(fn, a, b, c, d)
}

//go:noinline
func uncurriedApp4Slow(fn Value, a, b, c, d Value) Value {
	if fn.Type == TypeFunctionData {
		return Apply4(fn, a, b, c, d)
	}
	return Apply(Apply(Apply(Apply(fn, a), b), c), d)
}

func UncurriedApp5(fn Value, a, b, c, d, e Value) Value {
	if fn.Type == TypeFunc5 {
		return (*(*func(Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&fn.UnsafePtr)))(a, b, c, d, e)
	}
	return uncurriedApp5Slow(fn, a, b, c, d, e)
}

//go:noinline
func uncurriedApp5Slow(fn Value, a, b, c, d, e Value) Value {
	if fn.Type == TypeFunctionData {
		return Apply5(fn, a, b, c, d, e)
	}
	return Apply(Apply(Apply(Apply(Apply(fn, a), b), c), d), e)
}

func UncurriedApp6(fn Value, a, b, c, d, e, f Value) Value {
	return Apply6(fn, a, b, c, d, e, f)
}

func UncurriedApp7(fn Value, a, b, c, d, e, f, g Value) Value {
	return Apply7(fn, a, b, c, d, e, f, g)
}

func UncurriedApp8(fn Value, a, b, c, d, e, f, g, h Value) Value {
	return Apply8(fn, a, b, c, d, e, f, g, h)
}

func UncurriedApp9(fn Value, a, b, c, d, e, f, g, h, i Value) Value {
	return Apply9(fn, a, b, c, d, e, f, g, h, i)
}

func UncurriedApp10(fn Value, a, b, c, d, e, f, g, h, i, j Value) Value {
	return Apply10(fn, a, b, c, d, e, f, g, h, i, j)
}

func UncurriedApp(fn Value, args ...Value) Value {
	// Zero-argument closures use the same ignored-Unit wrapper as Box and Wrap0.
	if len(args) == 0 {
		return Apply(fn, Value{})
	}
	res := fn
	for _, arg := range args {
		res = Apply(res, arg)
	}
	return res
}

func Unbox[T any](v any) T {
	if res, ok := v.(T); ok {
		return res
	}

	val, isValue := v.(Value)
	if !isValue {
		var t any = *new(T)
		// If T is any, we can just return v
		switch t.(type) {
		case any:
			return any(v).(T)
		}
		panic("Cannot unbox non-Value into T")
	}

	var t any = *new(T)
	switch t.(type) {
	case int32:
		if val.Type == TypeAny && val.UnsafePtr != nil {
			if value, ok := (*(*any)(val.UnsafePtr)).(int32); ok {
				return any(value).(T)
			}
		}
		return any(int32(Unbox[int64](val))).(T)
	case int64:
		if val.Type == TypeFloat {
			return any(int64(math.Float64frombits(uint64(val.IntVal)))).(T)
		}
		if val.Type == TypeAny {
			if ptr := val.UnsafePtr; ptr != nil {
				v := *(*any)(ptr)
				if f, ok := v.(float64); ok {
					return any(int64(f)).(T)
				}
				if i, ok := v.(int); ok {
					return any(int64(i)).(T)
				}
				if i, ok := v.(int64); ok {
					return any(i).(T)
				}
			}
			return any(int64(0)).(T)
		}
		return any(val.IntVal).(T)
	case int:
		if val.Type == TypeFloat {
			return any(int(math.Float64frombits(uint64(val.IntVal)))).(T)
		}
		if val.Type == TypeAny {
			if ptr := val.UnsafePtr; ptr != nil {
				v := *(*any)(ptr)
				if f, ok := v.(float64); ok {
					return any(int(f)).(T)
				}
				if i, ok := v.(int); ok {
					return any(i).(T)
				}
				if i, ok := v.(int64); ok {
					return any(int(i)).(T)
				}
			}
			return any(0).(T)
		}
		return any(int(val.IntVal)).(T)
	case string:
		return any(StrValue(val)).(T)
	case float64:
		if val.Type == TypeInt {
			return any(float64(val.IntVal)).(T)
		}
		if val.Type == TypeAny {
			if ptr := val.UnsafePtr; ptr != nil {
				v := *(*any)(ptr)
				if f, ok := v.(float64); ok {
					return any(f).(T)
				}
				if i, ok := v.(int); ok {
					return any(float64(i)).(T)
				}
				if i, ok := v.(int64); ok {
					return any(float64(i)).(T)
				}
			}
			return any(float64(0)).(T)
		}
		return any(math.Float64frombits(uint64(val.IntVal))).(T)
	case bool:
		return any(val.IntVal == 1).(T)
	case Value:
		return any(val).(T)
	case map[string]any, []Value, []int64, []float64, []string, []any, func(any) any:
		return unboxCompositeSlow(val, t).(T)
	default:
		if val.Type == TypeAny {
			return (*(*any)(val.UnsafePtr)).(T)
		}
		return *(*T)(val.UnsafePtr)
	}
}

func unboxCompositeSlow(val Value, zero any) any {
	switch zero.(type) {
	case map[string]any:
		m := RecordToMap(val)
		res := make(map[string]any, len(m))
		for k, v2 := range m {
			res[k] = v2
		}
		return res
	case []Value:
		return ArrayValues(val)
	case []int64:
		return UnboxIntArray(val)
	case []float64:
		return UnboxFloatArray(val)
	case []string:
		return UnboxStringArray(val)
	case []any:
		if val.Type == TypeInt32Array {
			var src []int32
			if val.UnsafePtr != nil {
				src = Int32Slice(val)
			}
			res := make([]any, len(src))
			for i, v2 := range src {
				res[i] = Int(int64(v2))
			}
			return res
		}
		if val.Type == TypeIntArray {
			var src []int64
			if val.UnsafePtr != nil {
				src = Int64Slice(val)
			}
			res := make([]any, len(src))
			for i, v2 := range src {
				res[i] = Int(v2)
			}
			return res
		}
		if val.Type == TypeStringArray {
			var src []string
			if val.UnsafePtr != nil {
				src = StringSlice(val)
			}
			res := make([]any, len(src))
			for i, v2 := range src {
				res[i] = Str(v2)
			}
			return res
		}
		if val.Type == TypeFloatArray {
			var src []float64
			if val.UnsafePtr != nil {
				src = Float64Slice(val)
			}
			res := make([]any, len(src))
			for i, v2 := range src {
				res[i] = Float(v2)
			}
			return res
		}
		if val.Type == TypeTypedArray {
			var src []Value
			if val.UnsafePtr != nil {
				src = (*(*typedArrayOps)(val.UnsafePtr)).vals()
			}
			res := make([]any, len(src))
			for i, v2 := range src {
				res[i] = v2
			}
			return res
		}
		arr := ValueSlice(val)
		res := make([]any, len(arr))
		for i, v2 := range arr {
			res[i] = v2
		}
		return res
	case func(any) any:
		return func(arg any) any { return Apply(val, Box(arg)) }
	}
	panic("unboxCompositeSlow: unexpected type")
}

func Box[T any](val T) Value {
	if v, ok := any(val).(Value); ok {
		return v
	}
	return boxSlow(any(val))
}

// Keep Value identity small enough to inline at generated FFI boundaries.
// All other representations retain the same conversion and closure behavior.
func boxSlow(val any) Value {
	switch v := val.(type) {
	case int32:
		return Int(int64(v))
	case int64:
		return Int(v)
	case int:
		return Int(int64(v))
	case string:
		return Str(v)
	case float64:
		return Value{Type: TypeFloat, IntVal: int64(math.Float64bits(v))}
	case bool:
		if v {
			return Value{Type: TypeBool, IntVal: 1}
		}
		return Value{Type: TypeBool, IntVal: 0}
	case func():
		return Func(func(_ Value) Value { v(); return Value{} })
	case func() bool:
		return Func(func(_ Value) Value {
			if v() {
				return Value{Type: TypeBool, IntVal: 1}
			}
			return Value{Type: TypeBool, IntVal: 0}
		})
	case func() int:
		return Func(func(_ Value) Value { return Int(int64(v())) })
	case func() int64:
		return Func(func(_ Value) Value { return Int(v()) })
	case func() string:
		return Func(func(_ Value) Value { return Str(v()) })
	case func() float64:
		return Func(func(_ Value) Value { return Value{Type: TypeFloat, IntVal: int64(math.Float64bits(v()))} })
	case func() Value:
		return Func(func(_ Value) Value { return v() })
	case func(Value) Value:
		return Func(v)
	case func(any) func(any) func(any) any:
		return Func(func(arg Value) Value { return Box(v(arg)) })
	case func(any) func(any) any:
		return Func(func(arg Value) Value { return Box(v(arg)) })
	case func(any) any:
		return Func(func(arg Value) Value { return Box(v(arg)) })
	case []any:
		arr := make([]Value, len(v))
		for i, val := range v {
			arr[i] = Box(val)
		}
		return Array(arr)
	case []Value:
		return Array(v)
	case []string:
		return StringArray(v)
	case []float64:
		return FloatArray(v)
	case *OrdMap:
		return OrdMapVal(v)
	case *LazyCell:
		return Value{Type: TypeLazy, UnsafePtr: unsafe.Pointer(v)}
	case *LazyStepCell:
		return Value{Type: TypeLazyStep, UnsafePtr: unsafe.Pointer(v)}

	case Value:
		return v
	default:
		return Any(v)
	}
}

func Wrap0[R any](f func() R) Value {
	return Func(func(_ Value) Value {
		return Box(f())
	})
}

func Wrap1[A, R any](f func(A) R) Value {
	return Func(func(a Value) Value {
		return Box(f(Unbox[A](a)))
	})
}

func Wrap2[A, B, R any](f func(A, B) R) Value {
	return Func2(func(a, b Value) Value {
		return Box(f(Unbox[A](a), Unbox[B](b)))
	})
}

func Wrap3[A, B, C, R any](f func(A, B, C) R) Value {
	return Func3(func(a, b, c Value) Value {
		return Box(f(Unbox[A](a), Unbox[B](b), Unbox[C](c)))
	})
}

func Wrap4[A, B, C, D, R any](f func(A, B, C, D) R) Value {
	return Func4(func(a, b, c, d Value) Value {
		return Box(f(Unbox[A](a), Unbox[B](b), Unbox[C](c), Unbox[D](d)))
	})
}

func Wrap5[A, B, C, D, E, R any](f func(A, B, C, D, E) R) Value {
	return Func5(func(a, b, c, d, e Value) Value {
		return Box(f(Unbox[A](a), Unbox[B](b), Unbox[C](c), Unbox[D](d), Unbox[E](e)))
	})
}

func Apply6(f Value, arg1, arg2, arg3, arg4, arg5, arg6 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply6((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3, arg4, arg5, arg6)
	case TypeFunc6:
		return (*(*func(Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4, arg5, arg6)
	case TypeFunc7:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, a) })
	case TypeFunc8:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, a, b) })
	case TypeFunc9:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func3(func(a, b, c Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, a, b, c) })
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func4(func(a, b, c, d Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, a, b, c, d) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func5(func(a, b, c, d, e Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, a, b, c, d, e) })
	}
	return Apply(Apply5(f, arg1, arg2, arg3, arg4, arg5), arg6)
}

func Apply7(f Value, arg1, arg2, arg3, arg4, arg5, arg6, arg7 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply7((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3, arg4, arg5, arg6, arg7)
	case TypeFunc7:
		return (*(*func(Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4, arg5, arg6, arg7)
	case TypeFunc8:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, a) })
	case TypeFunc9:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, a, b) })
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func3(func(a, b, c Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, a, b, c) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func4(func(a, b, c, d Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, a, b, c, d) })
	}
	return Apply(Apply6(f, arg1, arg2, arg3, arg4, arg5, arg6), arg7)
}

func AnyToValue(val any) Value {
	// The old ST FFI reads the reference envelope through this bridge too.
	// Return a Value copy so subsequent writes cannot change read snapshots.
	if cell, ok := val.(*stValueCell); ok {
		return cell.value
	}
	if val == nil {
		return Value{}
	}
	return Box(val)
}

func ValueToAny(val Value) any {
	switch val.Type {
	case TypeInt:
		return val.IntVal
	case TypeFloat:
		return val.FloatVal()
	case TypeString:
		return StrValue(val)
	case TypeBool:
		return val.IntVal != 0
	}
	return val
}

func Apply8(f Value, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply8((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8)
	case TypeFunc8:
		return (*(*func(Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8)
	case TypeFunc9:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, a) })
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, a, b) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func3(func(a, b, c Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, a, b, c) })
	}
	return Apply(Apply7(f, arg1, arg2, arg3, arg4, arg5, arg6, arg7), arg8)
}

func Apply9(f Value, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply9((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9)
	case TypeFunc9:
		return (*(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9)
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, a) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, a, b) })
	}
	return Apply(Apply8(f, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8), arg9)
}

func Apply10(f Value, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply10((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10)
	case TypeFunc10:
		return (*(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10)
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, a) })
	}
	return Apply(Apply9(f, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9), arg10)
}

func ExtractVariant(variant interface{}) (string, interface{}, bool) {
	if val, ok := variant.(Value); ok {
		if val.Type == TypeRecord {
			m := *(*map[string]Value)(val.UnsafePtr)
			if typVal, ok := m["type"]; ok {
				if typVal.Type == TypeString {
					str := StrValue(typVal)
					valVal, hasVal := m["value"]
					if hasVal {
						return str, valVal, true
					}
					return str, nil, true
				}
			}
		} else if val.Type == TypeRecord2 || val.Type == TypeRecord2Int32 {
			keys, v0, v1 := RecordFields2(val)
			var str string
			var valVal interface{}
			hasVal := false
			if keys.K0 == "type" && v0.Type == TypeString {
				str = StrValue(v0)
			} else if keys.K1 == "type" && v1.Type == TypeString {
				str = StrValue(v1)
			} else {
				return "", nil, false
			}

			if keys.K0 == "value" {
				valVal = v0
				hasVal = true
			} else if keys.K1 == "value" {
				valVal = v1
				hasVal = true
			}

			if hasVal {
				return str, valVal, true
			}
			return str, nil, true
		} else if val.Type == TypeRecord3 {
			rec := (*RecordData3)(val.UnsafePtr)
			var str string
			var valVal interface{}
			hasVal := false

			if rec.K0 == "type" && rec.V0.Type == TypeString {
				str = StrValue(rec.V0)
			} else if rec.K1 == "type" && rec.V1.Type == TypeString {
				str = StrValue(rec.V1)
			} else if rec.K2 == "type" && rec.V2.Type == TypeString {
				str = StrValue(rec.V2)
			} else {
				return "", nil, false
			}

			if rec.K0 == "value" {
				valVal = rec.V0
				hasVal = true
			} else if rec.K1 == "value" {
				valVal = rec.V1
				hasVal = true
			} else if rec.K2 == "value" {
				valVal = rec.V2
				hasVal = true
			}

			if hasVal {
				return str, valVal, true
			}
			return str, nil, true
		} else if val.Type == TypeString {
			str := StrValue(val)
			return str, nil, true
		}
	}
	return "", nil, false
}

func ReboxStruct[Src any, Dest any](srcVal *Src) *Dest {
	if srcVal == nil {
		return nil
	}

	src := reflect.ValueOf(srcVal).Elem()
	destPtr := reflect.New(reflect.TypeOf(*new(Dest)))
	dest := destPtr.Elem()

	for i := 0; i < src.NumField(); i++ {
		srcField := src.Field(i)
		destField := dest.Field(i)
		destField.Set(copyReflectField(srcField, destField.Type()))
	}

	return destPtr.Interface().(*Dest)
}

func copyReflectField(src reflect.Value, destType reflect.Type) reflect.Value {
	if src.Type() == destType {
		return src
	}

	valueType := reflect.TypeOf(Value{})

	if src.Type() == valueType {
		val := src.Interface().(Value)

		switch destType.Kind() {
		case reflect.Int64:
			if val.Type == TypeFloat {
				return reflect.ValueOf(int64(math.Float64frombits(uint64(val.IntVal))))
			}
			return reflect.ValueOf(val.IntVal)
		case reflect.Int:
			if val.Type == TypeFloat {
				return reflect.ValueOf(int(math.Float64frombits(uint64(val.IntVal))))
			}
			return reflect.ValueOf(int(val.IntVal))
		case reflect.String:
			if val.UnsafePtr != nil {
				return reflect.ValueOf(StrValue(val))
			}
			return reflect.ValueOf("")
		case reflect.Bool:
			return reflect.ValueOf(val.IntVal != 0)
		case reflect.Float64:
			return reflect.ValueOf(math.Float64frombits(uint64(val.IntVal)))
		}
	}

	if destType == valueType {
		return reflect.ValueOf(AnyToValue(src.Interface()))
	}

	if src.Kind() == reflect.Ptr && destType.Kind() == reflect.Ptr {
		if src.IsNil() {
			return reflect.Zero(destType)
		}
		srcElem := src.Elem()
		destElemPtr := reflect.New(destType.Elem())
		destElem := destElemPtr.Elem()

		for i := 0; i < srcElem.NumField(); i++ {
			destElem.Field(i).Set(copyReflectField(srcElem.Field(i), destElem.Field(i).Type()))
		}
		return destElemPtr
	}

	if src.Type().ConvertibleTo(destType) {
		return src.Convert(destType)
	}
	return reflect.Zero(destType)
}

// Undefined has no Go scalar equivalent. This opaque native marker keeps it
// distinct from null and an absent property until an explicit serializer runs.
type foreignUndefined struct{}

// IsForeignUndefined lets specialized Foreign serializers recognize the native
// marker without exposing the boxed PureScript representation to ordinary FFI.
func IsForeignUndefined(value any) bool {
	_, undefined := value.(foreignUndefined)
	return undefined
}

// ForeignValue crosses a dynamic-data boundary, not a serialization boundary.
// Native data keeps its types and identity. Legacy native containers that still
// contain boxed Values are copied only along paths requiring conversion. The
// graph walk preserves cycles and shared children without inspecting opaque
// structs or changing application-level serialization policy.
func ForeignValue(value Value) any {
	graph := foreignDataGraph{}
	graph.scan(value, nil)
	for i := 0; i < len(graph.changed); i++ {
		for _, parent := range graph.changed[i].parents {
			graph.mark(parent)
		}
	}
	return graph.convert(value)
}

type foreignDataKey struct {
	kind    int
	pointer unsafe.Pointer
	length  int
}

type foreignDataNode struct {
	source    any
	parents   []*foreignDataNode
	changed   bool
	converted bool
	result    any
}

type foreignDataGraph struct {
	nodes   map[foreignDataKey]*foreignDataNode
	changed []*foreignDataNode
}

func foreignDataContainerKey(input any) (foreignDataKey, bool) {
	switch value := input.(type) {
	case map[string]any:
		return foreignDataKey{kind: 1, pointer: reflect.ValueOf(value).UnsafePointer()}, value != nil
	case []any:
		return foreignDataKey{kind: 2, pointer: unsafe.Pointer(unsafe.SliceData(value)), length: len(value)}, value != nil
	case map[string]Value:
		return foreignDataKey{kind: 3, pointer: reflect.ValueOf(value).UnsafePointer()}, true
	case []Value:
		return foreignDataKey{kind: 4, pointer: unsafe.Pointer(unsafe.SliceData(value)), length: len(value)}, true
	case Value:
		switch value.Type {
		case TypeArray:
			var values []Value
			if value.UnsafePtr != nil {
				values = ValueSlice(value)
			}
			return foreignDataContainerKey(values)
		case TypeIntArray:
			var ints []int64
			if value.UnsafePtr != nil {
				ints = Int64Slice(value)
			}
			return foreignDataKey{kind: 5, pointer: unsafe.Pointer(unsafe.SliceData(ints)), length: len(ints)}, true
		case TypeInt32Array:
			var ints []int32
			if value.UnsafePtr != nil {
				ints = Int32Slice(value)
			}
			return foreignDataKey{kind: 6, pointer: unsafe.Pointer(unsafe.SliceData(ints)), length: len(ints)}, true
		case TypeStringArray:
			var strs []string
			if value.UnsafePtr != nil {
				strs = StringSlice(value)
			}
			return foreignDataKey{kind: 7, pointer: unsafe.Pointer(unsafe.SliceData(strs)), length: len(strs)}, true
		case TypeFloatArray:
			var floats []float64
			if value.UnsafePtr != nil {
				floats = Float64Slice(value)
			}
			return foreignDataKey{kind: 8, pointer: unsafe.Pointer(unsafe.SliceData(floats)), length: len(floats)}, true
		case TypeTypedArray:
			if value.UnsafePtr != nil {
				ops := *(*typedArrayOps)(value.UnsafePtr)
				return foreignDataKey{kind: 9, pointer: ops.ptr(), length: int(value.IntVal)}, true
			}
			return foreignDataKey{kind: 9}, true
		case TypeObject, TypeObjectTable, TypeRecord, TypeRecord1, TypeRecord2, TypeRecord3, TypeRecord4, TypeRecord5, TypeRecordData:
			return foreignDataKey{kind: value.Type + 100, pointer: value.UnsafePtr}, true
		}
	}
	return foreignDataKey{}, false
}

func (graph *foreignDataGraph) mark(node *foreignDataNode) {
	if node != nil && !node.changed {
		node.changed = true
		graph.changed = append(graph.changed, node)
	}
}

func (graph *foreignDataGraph) scan(input any, parent *foreignDataNode) {
	if value, boxed := input.(Value); boxed {
		graph.mark(parent)
		if value.Type == TypeAny {
			if value.UnsafePtr != nil {
				graph.scan(*(*any)(value.UnsafePtr), parent)
			}
			return
		}
	}
	key, container := foreignDataContainerKey(input)
	if !container {
		return
	}
	if node := graph.nodes[key]; node != nil {
		if parent != nil {
			node.parents = append(node.parents, parent)
		}
		return
	}
	if graph.nodes == nil {
		graph.nodes = make(map[foreignDataKey]*foreignDataNode)
	}
	node := &foreignDataNode{source: input}
	graph.nodes[key] = node
	if parent != nil {
		node.parents = append(node.parents, parent)
	}
	if value, boxed := input.(Value); boxed {
		graph.mark(node)
		if value.Type == TypeArray {
			var values []Value
			if value.UnsafePtr != nil {
				values = ValueSlice(value)
			}
			node.source = values
		} else if value.Type == TypeIntArray || value.Type == TypeInt32Array || value.Type == TypeStringArray || value.Type == TypeFloatArray || value.Type == TypeTypedArray {
			node.source = ArrayValues(value)
		} else if value.Type == TypeObject || value.Type == TypeObjectTable {
			node.source = AsObjectMap(value)
		} else {
			node.source = RecordToMap(value)
		}
	}
	switch source := node.source.(type) {
	case map[string]any:
		for _, child := range source {
			graph.scan(child, node)
		}
	case []any:
		for _, child := range source {
			graph.scan(child, node)
		}
	case map[string]Value:
		graph.mark(node)
		for _, child := range source {
			graph.scan(child, node)
		}
	case []Value:
		graph.mark(node)
		for _, child := range source {
			graph.scan(child, node)
		}
	}
}

func (graph *foreignDataGraph) convert(input any) any {
	if value, boxed := input.(Value); boxed {
		switch value.Type {
		case 0:
			return foreignUndefined{}
		case TypeInt:
			return value.IntVal
		case TypeFloat:
			return value.FloatVal()
		case TypeString:
			return StrValue(value)
		case TypeBool:
			return value.IntVal != 0
		case TypeAny:
			if value.UnsafePtr == nil {
				return nil
			}
			return graph.convert(*(*any)(value.UnsafePtr))
		case TypeRecord0:
			return map[string]any{}
		case TypeArray, TypeIntArray, TypeInt32Array, TypeStringArray, TypeFloatArray, TypeTypedArray, TypeObject, TypeObjectTable, TypeRecord, TypeRecord1, TypeRecord2, TypeRecord2Int32, TypeRecord3, TypeRecord4, TypeRecord5, TypeRecordData:
			// Containers use the graph below, including their cycles.
		default:
			panic("FFI Foreign: functions and algebraic constructors require an explicit PureScript conversion to native data")
		}
	}
	key, container := foreignDataContainerKey(input)
	if !container {
		return input
	}
	node := graph.nodes[key]
	if !node.changed {
		return input
	}
	if node.converted {
		return node.result
	}
	node.converted = true
	// Publish the destination before filling it, so a back-edge refers to the
	// converted container instead of retaining an edge into the old graph.
	switch source := node.source.(type) {
	case map[string]any:
		out := make(map[string]any, len(source))
		node.result = out
		for key, child := range source {
			out[key] = graph.convert(child)
		}
	case []any:
		out := make([]any, len(source))
		node.result = out
		for i, child := range source {
			out[i] = graph.convert(child)
		}
	case map[string]Value:
		var out map[string]any
		if source != nil {
			out = make(map[string]any, len(source))
		}
		node.result = out
		for key, child := range source {
			out[key] = graph.convert(child)
		}
	case []Value:
		var out []any
		if source != nil {
			out = make([]any, len(source))
		}
		node.result = out
		for i, child := range source {
			out[i] = graph.convert(child)
		}
	}
	return node.result
}

// ---- Typed STArray runtime (zero interface{} boxing for Data.Array.ST) ----

const (
	stArrayEmpty  uint8 = 0
	stArrayInts   uint8 = 1
	stArrayStrs   uint8 = 2
	stArrayFloats uint8 = 3
	stArrayVals   uint8 = 4
	stArrayInt32s uint8 = 5
	stArrayBools  uint8 = 6
	stArrayTyped  uint8 = 7

	STArrayEmptyKind  uint8 = stArrayEmpty
	STArrayIntsKind   uint8 = stArrayInts
	STArrayInt32sKind uint8 = stArrayInt32s
)

type stArrayTypedOps struct {
	lenFn   func() int
	getFn   func(int) Value
	valsFn  func() []Value
	cloneFn func() Value
	popFn   func() (Value, bool)
	shiftFn func() (Value, bool)
}

type STArray struct {
	Kind      uint8
	Ints32    []int32
	Ints      []int64
	Strs      []string
	Floats    []float64
	Bools     []bool
	Vals      []Value
	TypedData any
	TypedOps  *stArrayTypedOps
}

func asSTArray(v Value) *STArray {
	if v.Type == TypeSTArray && v.UnsafePtr != nil {
		return (*STArray)(v.UnsafePtr)
	}
	if v.Type == TypeAny && v.UnsafePtr != nil {
		if st, ok := (*(*any)(v.UnsafePtr)).(*STArray); ok {
			return st
		}
	}
	return &STArray{}
}

func wrapSTArray(st *STArray) Value {
	return Value{Type: TypeSTArray, UnsafePtr: unsafe.Pointer(st)}
}

func (st *STArray) Len() int {
	switch st.Kind {
	case stArrayInt32s:
		return len(st.Ints32)
	case stArrayInts:
		return len(st.Ints)
	case stArrayStrs:
		return len(st.Strs)
	case stArrayFloats:
		return len(st.Floats)
	case stArrayBools:
		return len(st.Bools)
	case stArrayTyped:
		return st.TypedOps.lenFn()
	case stArrayVals:
		return len(st.Vals)
	default:
		return 0
	}
}

func (st *STArray) promoteInt32ToInt64() {
	if st.Kind != stArrayInt32s {
		return
	}
	ints := make([]int64, len(st.Ints32), cap(st.Ints32))
	for i, x := range st.Ints32 {
		ints[i] = int64(x)
	}
	st.Ints32 = nil
	st.Ints = ints
	st.Kind = stArrayInts
}

func (st *STArray) promoteToVals() {
	switch st.Kind {
	case stArrayVals:
		return
	case stArrayInt32s:
		vals := make([]Value, len(st.Ints32))
		for i, x := range st.Ints32 {
			vals[i] = Int(int64(x))
		}
		st.Ints32 = nil
		st.Vals = vals
	case stArrayInts:
		vals := make([]Value, len(st.Ints))
		for i, x := range st.Ints {
			vals[i] = Int(x)
		}
		st.Ints = nil
		st.Vals = vals
	case stArrayStrs:
		vals := make([]Value, len(st.Strs))
		for i, s := range st.Strs {
			vals[i] = Str(s)
		}
		st.Strs = nil
		st.Vals = vals
	case stArrayFloats:
		vals := make([]Value, len(st.Floats))
		for i, f := range st.Floats {
			vals[i] = Float(f)
		}
		st.Floats = nil
		st.Vals = vals
	case stArrayBools:
		vals := make([]Value, len(st.Bools))
		for i, b := range st.Bools {
			vals[i] = Bool(b)
		}
		st.Bools = nil
		st.Vals = vals
	case stArrayTyped:
		st.Vals = st.TypedOps.valsFn()
		st.TypedData = nil
		st.TypedOps = nil
	default:
		st.Vals = make([]Value, 0)
	}
	st.Kind = stArrayVals
}

func STArrayNew() Value {
	return wrapSTArray(&STArray{})
}

func STArrayReplicateInt(count int64, x int64) Value {
	if count < 1 {
		return wrapSTArray(&STArray{})
	}
	buf := make([]int64, count)
	if x != 0 {
		fillInt64Runtime(buf, x)
	}
	return wrapSTArray(&STArray{Kind: stArrayInts, Ints: buf})
}

func STArrayThawInts(xs []int64) Value {
	if len(xs) == 0 {
		return wrapSTArray(&STArray{})
	}
	buf := make([]int64, len(xs))
	copy(buf, xs)
	return wrapSTArray(&STArray{Kind: stArrayInts, Ints: buf})
}

func STArrayThawFloats(xs []float64) Value {
	if len(xs) == 0 {
		return wrapSTArray(&STArray{})
	}
	buf := make([]float64, len(xs))
	copy(buf, xs)
	return wrapSTArray(&STArray{Kind: stArrayFloats, Floats: buf})
}

func STArrayThawBools(xs []bool) Value {
	if len(xs) == 0 {
		return wrapSTArray(&STArray{})
	}
	buf := make([]bool, len(xs))
	copy(buf, xs)
	return wrapSTArray(&STArray{Kind: stArrayBools, Bools: buf})
}

func STArrayRangeInt(start int64, end int64) Value {
	step := int64(1)
	if start > end {
		step = -1
	}
	size := (end-start)*step + 1
	buf := make([]int64, size)
	i := start
	for n := range buf {
		buf[n] = i
		i += step
	}
	return wrapSTArray(&STArray{Kind: stArrayInts, Ints: buf})
}

func STArrayReplicateBool(count int64, x bool) Value {
	if count < 1 {
		return wrapSTArray(&STArray{})
	}
	buf := make([]bool, count)
	if x {
		buf[0] = true
		for bp := 1; bp < len(buf); bp *= 2 {
			copy(buf[bp:], buf[:bp])
		}
	}
	return wrapSTArray(&STArray{Kind: stArrayBools, Bools: buf})
}

func makeTypedSTArray[T any](buf []T, boxElem func(T) Value) Value {
	holder := new([]T)
	*holder = buf
	ops := &stArrayTypedOps{
		lenFn: func() int { return len(*holder) },
		getFn: func(i int) Value {
			s := *holder
			return boxElem(s[i])
		},
		valsFn: func() []Value {
			s := *holder
			out := make([]Value, len(s))
			for i := range s {
				out[i] = boxElem(s[i])
			}
			return out
		},
		cloneFn: func() Value {
			s := *holder
			cp := make([]T, len(s))
			copy(cp, s)
			return makeTypedSTArray(cp, boxElem)
		},
		popFn: func() (Value, bool) {
			s := *holder
			if n := len(s); n > 0 {
				v := s[n-1]
				*holder = s[:n-1]
				return boxElem(v), true
			}
			return Value{}, false
		},
		shiftFn: func() (Value, bool) {
			s := *holder
			if len(s) > 0 {
				v := s[0]
				*holder = s[1:]
				return boxElem(v), true
			}
			return Value{}, false
		},
	}
	return wrapSTArray(&STArray{Kind: stArrayTyped, TypedData: holder, TypedOps: ops})
}

func STArrayThawTyped[T any](xs []T, boxElem func(T) Value) Value {
	buf := make([]T, len(xs))
	copy(buf, xs)
	return makeTypedSTArray(buf, boxElem)
}

func STArrayReplicateTyped[T any](count int64, x T, boxElem func(T) Value) Value {
	if count < 1 {
		return makeTypedSTArray([]T(nil), boxElem)
	}
	buf := make([]T, count)
	for i := range buf {
		buf[i] = x
	}
	return makeTypedSTArray(buf, boxElem)
}

func STArrayInts(arr Value) []int64 {
	if arr.Type == TypeSTArray {
		return (*STArray)(arr.UnsafePtr).Ints
	}
	return nil
}

func STArrayInt32s(arr Value) []int32 {
	if arr.Type == TypeSTArray {
		return (*STArray)(arr.UnsafePtr).Ints32
	}
	return nil
}

func STArrayFloats(arr Value) []float64 {
	if arr.Type == TypeSTArray {
		return (*STArray)(arr.UnsafePtr).Floats
	}
	return nil
}

func STArrayBools(arr Value) []bool {
	if arr.Type == TypeSTArray {
		return (*STArray)(arr.UnsafePtr).Bools
	}
	return nil
}

func STArrayTyped[T any](arr Value) []T {
	if arr.Type == TypeSTArray {
		if p, ok := (*STArray)(arr.UnsafePtr).TypedData.(*[]T); ok {
			return *p
		}
	}
	return nil
}

func STArrayVals(arr Value) []Value {
	if arr.Type == TypeSTArray {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayVals {
			return st.Vals
		}
	}
	return nil
}

//go:noinline
func STArrayPeekValueMaybeSlow(arr Value, i int64) struct {
	V0 Value
	V1 bool
} {
	return STArrayPeekValueMaybe(arr, i)
}

//go:noinline
func STArrayPokeValueSlow(arr Value, i int64, x Value) bool {
	return STArrayPoke(arr, i, x)
}

//go:noinline
func STArrayPeekIntMaybeSlow(arr Value, i int64) struct {
	V0 int64
	V1 bool
} {
	v, ok := stArrayPeekIntSlow(arr, i)
	return struct {
		V0 int64
		V1 bool
	}{v, ok}
}

//go:noinline
func STArrayPeekFloatMaybeSlow(arr Value, i int64) struct {
	V0 float64
	V1 bool
} {
	v, ok := stArrayPeekFloatSlow(arr, i)
	return struct {
		V0 float64
		V1 bool
	}{v, ok}
}

//go:noinline
func STArrayPeekBoolMaybeSlow(arr Value, i int64) struct {
	V0 bool
	V1 bool
} {
	st := asSTArray(arr)
	if st.Kind == stArrayBools {
		if uint64(i) < uint64(len(st.Bools)) {
			return struct {
				V0 bool
				V1 bool
			}{st.Bools[i], true}
		}
		return struct {
			V0 bool
			V1 bool
		}{}
	}
	if st.Kind == stArrayVals && uint64(i) < uint64(len(st.Vals)) {
		return struct {
			V0 bool
			V1 bool
		}{st.Vals[i].IntVal != 0, true}
	}
	return struct {
		V0 bool
		V1 bool
	}{}
}

//go:noinline
func STArrayPeekTypedMaybeSlow[T any](arr Value, i int64, unbox func(Value) T) struct {
	V0 T
	V1 bool
} {
	v, ok := STArrayPeek(arr, i)
	if !ok {
		var zero T
		return struct {
			V0 T
			V1 bool
		}{zero, false}
	}
	return struct {
		V0 T
		V1 bool
	}{unbox(v), true}
}

//go:noinline
func STArrayPokeIntSlow(arr Value, i int64, x int64) bool {
	return stArrayPokeIntSlow(arr, i, x)
}

//go:noinline
func STArrayPokeFloatSlow(arr Value, i int64, x float64) bool {
	return stArrayPokeFloatSlow(arr, i, x)
}

//go:noinline
func STArrayPokeBoolSlow(arr Value, i int64, x bool) bool {
	st := asSTArray(arr)
	if st.Kind == stArrayBools {
		if uint64(i) < uint64(len(st.Bools)) {
			st.Bools[i] = x
			return true
		}
		return false
	}
	if uint64(i) < uint64(st.Len()) {
		st.promoteToVals()
		st.Vals[i] = Bool(x)
		return true
	}
	return false
}

//go:noinline
func STArrayPokeTypedSlow[T any](arr Value, i int64, x T, box func(T) Value) bool {
	st := asSTArray(arr)
	if st.Kind == stArrayTyped {
		if p, ok := st.TypedData.(*[]T); ok {
			s := *p
			if uint64(i) < uint64(len(s)) {
				s[i] = x
				return true
			}
			return false
		}
	}
	if uint64(i) < uint64(st.Len()) {
		st.promoteToVals()
		st.Vals[i] = box(x)
		return true
	}
	return false
}

func STArrayPushBool(arr Value, x bool) int64 {
	st := asSTArray(arr)
	if st.Kind == stArrayBools {
		st.Bools = append(st.Bools, x)
		return int64(len(st.Bools))
	}
	if st.Kind == stArrayEmpty {
		st.Kind = stArrayBools
		st.Bools = make([]bool, 1, 16)
		st.Bools[0] = x
		return 1
	}
	st.promoteToVals()
	st.Vals = append(st.Vals, Bool(x))
	return int64(len(st.Vals))
}

func STArrayPushTyped[T any](arr Value, x T, boxElem func(T) Value) int64 {
	st := asSTArray(arr)
	if st.Kind == stArrayTyped {
		if p, ok := st.TypedData.(*[]T); ok {
			*p = append(*p, x)
			return int64(len(*p))
		}
	}
	if st.Kind == stArrayEmpty {
		tmp := makeTypedSTArray([]T{x}, boxElem)
		*st = *(*STArray)(tmp.UnsafePtr)
		return 1
	}
	st.promoteToVals()
	st.Vals = append(st.Vals, boxElem(x))
	return int64(len(st.Vals))
}

func STArrayReplicateFloat(count int64, x float64) Value {
	if count < 1 {
		return wrapSTArray(&STArray{})
	}
	buf := make([]float64, count)
	if math.Float64bits(x) != 0 {
		buf[0] = x
		for bp := 1; bp < len(buf); bp *= 2 {
			copy(buf[bp:], buf[:bp])
		}
	}
	return wrapSTArray(&STArray{Kind: stArrayFloats, Floats: buf})
}

func STArrayReplicate(count int64, x Value) Value {
	if count < 1 {
		return wrapSTArray(&STArray{})
	}
	switch x.Type {
	case TypeInt:
		return STArrayReplicateInt(count, x.IntVal)
	case TypeFloat:
		return STArrayReplicateFloat(count, x.FloatVal())
	case TypeString:
		s := StrValue(x)
		buf := make([]string, count)
		if s != "" {
			for i := range buf {
				buf[i] = s
			}
		}
		return wrapSTArray(&STArray{Kind: stArrayStrs, Strs: buf})
	default:
		buf := make([]Value, count)
		for i := range buf {
			buf[i] = x
		}
		return wrapSTArray(&STArray{Kind: stArrayVals, Vals: buf})
	}
}

func STArrayThaw(xs Value) Value {
	switch xs.Type {
	case TypeInt32Array:
		if xs.UnsafePtr == nil {
			return wrapSTArray(&STArray{Kind: stArrayInts})
		}
		src := Int32Slice(xs)
		buf := make([]int64, len(src))
		widenInt32ToInt64Runtime(buf, src)
		return wrapSTArray(&STArray{Kind: stArrayInts, Ints: buf})
	case TypeIntArray:
		if xs.UnsafePtr == nil {
			return wrapSTArray(&STArray{Kind: stArrayInts})
		}
		src := Int64Slice(xs)
		buf := make([]int64, len(src))
		copy(buf, src)
		return wrapSTArray(&STArray{Kind: stArrayInts, Ints: buf})
	case TypeStringArray:
		if xs.UnsafePtr == nil {
			return wrapSTArray(&STArray{Kind: stArrayStrs})
		}
		src := StringSlice(xs)
		buf := make([]string, len(src))
		copy(buf, src)
		return wrapSTArray(&STArray{Kind: stArrayStrs, Strs: buf})
	case TypeFloatArray:
		if xs.UnsafePtr == nil {
			return wrapSTArray(&STArray{Kind: stArrayFloats})
		}
		src := Float64Slice(xs)
		buf := make([]float64, len(src))
		copy(buf, src)
		return wrapSTArray(&STArray{Kind: stArrayFloats, Floats: buf})
	default:
		src := ArrayValues(xs)
		buf := make([]Value, len(src))
		copy(buf, src)
		return wrapSTArray(&STArray{Kind: stArrayVals, Vals: buf})
	}
}

func STArrayUnsafeThaw(xs Value) Value {
	switch xs.Type {
	case TypeInt32Array:
		if xs.UnsafePtr == nil {
			return wrapSTArray(&STArray{Kind: stArrayInt32s})
		}
		return wrapSTArray(&STArray{Kind: stArrayInt32s, Ints32: Int32Slice(xs)})
	case TypeIntArray:
		if xs.UnsafePtr == nil {
			return wrapSTArray(&STArray{Kind: stArrayInts})
		}
		return wrapSTArray(&STArray{Kind: stArrayInts, Ints: Int64Slice(xs)})
	case TypeStringArray:
		if xs.UnsafePtr == nil {
			return wrapSTArray(&STArray{Kind: stArrayStrs})
		}
		return wrapSTArray(&STArray{Kind: stArrayStrs, Strs: StringSlice(xs)})
	case TypeFloatArray:
		if xs.UnsafePtr == nil {
			return wrapSTArray(&STArray{Kind: stArrayFloats})
		}
		return wrapSTArray(&STArray{Kind: stArrayFloats, Floats: Float64Slice(xs)})
	case TypeArray:
		s := ValueSlice(xs)
		if len(s) == 0 {
			return wrapSTArray(&STArray{})
		}
		return wrapSTArray(&STArray{Kind: stArrayVals, Vals: s[:len(s):len(s)]})
	default:
		return STArrayThaw(xs)
	}
}

func STArrayUnsafeFreeze(arr Value) Value {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayInt32s:
		return Int32Array(st.Ints32)
	case stArrayInts:
		return IntArrayRaw(st.Ints)
	case stArrayStrs:
		return StringArray(st.Strs)
	case stArrayFloats:
		return FloatArray(st.Floats)
	case stArrayBools:
		vals := make([]Value, len(st.Bools))
		for i, b := range st.Bools {
			vals[i] = Bool(b)
		}
		return Array(vals)
	case stArrayTyped:
		return Array(st.TypedOps.valsFn())
	case stArrayVals:
		return Array(st.Vals)
	default:
		return Array(nil)
	}
}

func STArrayFreeze(arr Value) Value {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayInt32s:
		buf := make([]int32, len(st.Ints32))
		copy(buf, st.Ints32)
		return Int32Array(buf)
	case stArrayInts:
		buf := make([]int64, len(st.Ints))
		copy(buf, st.Ints)
		return IntArrayRaw(buf)
	case stArrayStrs:
		buf := make([]string, len(st.Strs))
		copy(buf, st.Strs)
		return StringArray(buf)
	case stArrayFloats:
		buf := make([]float64, len(st.Floats))
		copy(buf, st.Floats)
		return FloatArray(buf)
	case stArrayBools:
		vals := make([]Value, len(st.Bools))
		for i, b := range st.Bools {
			vals[i] = Bool(b)
		}
		return Array(vals)
	case stArrayTyped:
		return Array(st.TypedOps.valsFn())
	case stArrayVals:
		buf := make([]Value, len(st.Vals))
		copy(buf, st.Vals)
		return Array(buf)
	default:
		return Array(nil)
	}
}

func STArrayClone(arr Value) Value {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayInt32s:
		buf := make([]int32, len(st.Ints32))
		copy(buf, st.Ints32)
		return wrapSTArray(&STArray{Kind: stArrayInt32s, Ints32: buf})
	case stArrayInts:
		buf := make([]int64, len(st.Ints))
		copy(buf, st.Ints)
		return wrapSTArray(&STArray{Kind: stArrayInts, Ints: buf})
	case stArrayStrs:
		buf := make([]string, len(st.Strs))
		copy(buf, st.Strs)
		return wrapSTArray(&STArray{Kind: stArrayStrs, Strs: buf})
	case stArrayFloats:
		buf := make([]float64, len(st.Floats))
		copy(buf, st.Floats)
		return wrapSTArray(&STArray{Kind: stArrayFloats, Floats: buf})
	case stArrayBools:
		buf := make([]bool, len(st.Bools))
		copy(buf, st.Bools)
		return wrapSTArray(&STArray{Kind: stArrayBools, Bools: buf})
	case stArrayTyped:
		return st.TypedOps.cloneFn()
	case stArrayVals:
		buf := make([]Value, len(st.Vals))
		copy(buf, st.Vals)
		return wrapSTArray(&STArray{Kind: stArrayVals, Vals: buf})
	default:
		return wrapSTArray(&STArray{})
	}
}

func STArrayLength(arr Value) int64 {
	return int64(asSTArray(arr).Len())
}

func STArrayPushIntFast(arr Value, x int64) (int64, bool) {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayInt32s && len(st.Ints32) < cap(st.Ints32) && int64(int32(x)) == x {
			n := len(st.Ints32)
			st.Ints32 = st.Ints32[:n+1]
			st.Ints32[n] = int32(x)
			return int64(n + 1), true
		}
		if st.Kind == stArrayInts && len(st.Ints) < cap(st.Ints) {
			n := len(st.Ints)
			st.Ints = st.Ints[:n+1]
			st.Ints[n] = x
			return int64(n + 1), true
		}
	}
	return 0, false
}

func STArrayPeekIntFast(arr Value, i int64) (int64, bool) {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayInt32s && uint64(i) < uint64(len(st.Ints32)) {
			return int64(st.Ints32[i]), true
		}
		if st.Kind == stArrayInts && uint64(i) < uint64(len(st.Ints)) {
			return st.Ints[i], true
		}
	}
	return 0, false
}

func STArrayPokeIntFast(arr Value, i int64, x int64) bool {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayInt32s && uint64(i) < uint64(len(st.Ints32)) && int64(int32(x)) == x {
			st.Ints32[i] = int32(x)
			return true
		}
		if st.Kind == stArrayInts && uint64(i) < uint64(len(st.Ints)) {
			st.Ints[i] = x
			return true
		}
	}
	return false
}

func STArrayPushFloat(arr Value, x float64) int64 {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayFloats {
			st.Floats = append(st.Floats, x)
			return int64(len(st.Floats))
		}
	}
	return stArrayPushFloatSlow(arr, x)
}

//go:noinline
func stArrayPushFloatSlow(arr Value, x float64) int64 {
	st := asSTArray(arr)
	if st.Kind == stArrayFloats {
		st.Floats = append(st.Floats, x)
		return int64(len(st.Floats))
	}
	if st.Kind == stArrayEmpty {
		st.Kind = stArrayFloats
		st.Floats = make([]float64, 1, 16)
		st.Floats[0] = x
		return 1
	}
	st.promoteToVals()
	st.Vals = append(st.Vals, Float(x))
	return int64(len(st.Vals))
}

func STArrayPeekFloat(arr Value, i int64) (float64, bool) {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayFloats && uint64(i) < uint64(len(st.Floats)) {
			return st.Floats[i], true
		}
	}
	return stArrayPeekFloatSlow(arr, i)
}

//go:noinline
func stArrayPeekFloatSlow(arr Value, i int64) (float64, bool) {
	st := asSTArray(arr)
	if st.Kind == stArrayFloats {
		if uint64(i) < uint64(len(st.Floats)) {
			return st.Floats[i], true
		}
		return 0, false
	}
	if st.Kind == stArrayVals {
		if uint64(i) < uint64(len(st.Vals)) {
			return st.Vals[i].FloatVal(), true
		}
	}
	return 0, false
}

func STArrayPokeFloat(arr Value, i int64, x float64) bool {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayFloats && uint64(i) < uint64(len(st.Floats)) {
			st.Floats[i] = x
			return true
		}
	}
	return stArrayPokeFloatSlow(arr, i, x)
}

//go:noinline
func stArrayPokeFloatSlow(arr Value, i int64, x float64) bool {
	st := asSTArray(arr)
	if st.Kind == stArrayFloats {
		if uint64(i) < uint64(len(st.Floats)) {
			st.Floats[i] = x
			return true
		}
		return false
	}
	if uint64(i) < uint64(st.Len()) {
		st.promoteToVals()
		st.Vals[i] = Float(x)
		return true
	}
	return false
}

func STArrayPeekIntMaybe(arr Value, i int64) struct {
	V0 int64
	V1 bool
} {
	v, ok := STArrayPeekInt(arr, i)
	return struct {
		V0 int64
		V1 bool
	}{v, ok}
}

func STArrayPeekFloatMaybe(arr Value, i int64) struct {
	V0 float64
	V1 bool
} {
	v, ok := STArrayPeekFloat(arr, i)
	return struct {
		V0 float64
		V1 bool
	}{v, ok}
}

func STArrayPeekValueMaybe(arr Value, i int64) struct {
	V0 Value
	V1 bool
} {
	v, ok := STArrayPeek(arr, i)
	return struct {
		V0 Value
		V1 bool
	}{v, ok}
}

func STArrayPushInt(arr Value, x int64) int64 {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayInts {
			st.Ints = append(st.Ints, x)
			return int64(len(st.Ints))
		}
		if st.Kind == stArrayInt32s && int64(int32(x)) == x {
			st.Ints32 = append(st.Ints32, int32(x))
			return int64(len(st.Ints32))
		}
	}
	return stArrayPushIntSlow(arr, x)
}

//go:noinline
func stArrayPushIntSlow(arr Value, x int64) int64 {
	st := asSTArray(arr)
	if st.Kind == stArrayInts {
		st.Ints = append(st.Ints, x)
		return int64(len(st.Ints))
	}
	if st.Kind == stArrayInt32s {
		if int64(int32(x)) == x {
			st.Ints32 = append(st.Ints32, int32(x))
			return int64(len(st.Ints32))
		}
		st.promoteInt32ToInt64()
		st.Ints = append(st.Ints, x)
		return int64(len(st.Ints))
	}
	if st.Kind == stArrayEmpty {
		st.Kind = stArrayInts
		st.Ints = make([]int64, 1, 64)
		st.Ints[0] = x
		return 1
	}
	st.promoteToVals()
	st.Vals = append(st.Vals, Int(x))
	return int64(len(st.Vals))
}

func STArrayPush(arr Value, x Value) int64 {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayEmpty:
		switch x.Type {
		case TypeInt:
			st.Kind = stArrayInts
			st.Ints = make([]int64, 1, 16)
			st.Ints[0] = x.IntVal
			return 1
		case TypeString:
			st.Kind = stArrayStrs
			st.Strs = []string{StrValue(x)}
			return 1
		case TypeFloat:
			st.Kind = stArrayFloats
			st.Floats = []float64{x.FloatVal()}
			return 1
		default:
			st.Kind = stArrayVals
			st.Vals = []Value{x}
			return 1
		}
	case stArrayInt32s:
		if x.Type == TypeInt {
			if int64(int32(x.IntVal)) == x.IntVal {
				st.Ints32 = append(st.Ints32, int32(x.IntVal))
				return int64(len(st.Ints32))
			}
			st.promoteInt32ToInt64()
			st.Ints = append(st.Ints, x.IntVal)
			return int64(len(st.Ints))
		}
	case stArrayInts:
		if x.Type == TypeInt {
			st.Ints = append(st.Ints, x.IntVal)
			return int64(len(st.Ints))
		}
	case stArrayStrs:
		if x.Type == TypeString {
			st.Strs = append(st.Strs, StrValue(x))
			return int64(len(st.Strs))
		}
	case stArrayFloats:
		if x.Type == TypeFloat {
			st.Floats = append(st.Floats, x.FloatVal())
			return int64(len(st.Floats))
		}
	case stArrayVals:
		st.Vals = append(st.Vals, x)
		return int64(len(st.Vals))
	}
	st.promoteToVals()
	st.Vals = append(st.Vals, x)
	return int64(len(st.Vals))
}

func STArrayPushAll(xs Value, arr Value) int64 {
	st := asSTArray(arr)
	switch xs.Type {
	case TypeInt32Array:
		if xs.UnsafePtr != nil {
			src := Int32Slice(xs)
			if len(src) == 0 {
				return int64(st.Len())
			}
			if st.Kind == stArrayEmpty {
				st.Kind = stArrayInts
			}
			if st.Kind == stArrayInt32s {
				st.Ints32 = append(st.Ints32, src...)
				return int64(len(st.Ints32))
			}
			if st.Kind == stArrayInts {
				base := len(st.Ints)
				st.Ints = append(st.Ints, make([]int64, len(src))...)
				for i, v := range src {
					st.Ints[base+i] = int64(v)
				}
				return int64(len(st.Ints))
			}
		}
	case TypeIntArray:
		if xs.UnsafePtr != nil {
			src := Int64Slice(xs)
			if len(src) == 0 {
				return int64(st.Len())
			}
			if st.Kind == stArrayEmpty {
				st.Kind = stArrayInts
			} else if st.Kind == stArrayInt32s {
				st.promoteInt32ToInt64()
			}
			if st.Kind == stArrayInts {
				st.Ints = append(st.Ints, src...)
				return int64(len(st.Ints))
			}
		}
	case TypeStringArray:
		if xs.UnsafePtr != nil {
			src := StringSlice(xs)
			if len(src) == 0 {
				return int64(st.Len())
			}
			if st.Kind == stArrayEmpty {
				st.Kind = stArrayStrs
			}
			if st.Kind == stArrayStrs {
				st.Strs = append(st.Strs, src...)
				return int64(len(st.Strs))
			}
		}
	case TypeFloatArray:
		if xs.UnsafePtr != nil {
			src := Float64Slice(xs)
			if len(src) == 0 {
				return int64(st.Len())
			}
			if st.Kind == stArrayEmpty {
				st.Kind = stArrayFloats
			}
			if st.Kind == stArrayFloats {
				st.Floats = append(st.Floats, src...)
				return int64(len(st.Floats))
			}
		}
	}
	vals := ArrayValues(xs)
	if len(vals) == 0 {
		return int64(st.Len())
	}
	st.promoteToVals()
	st.Vals = append(st.Vals, vals...)
	return int64(len(st.Vals))
}

func STArrayPeekInt(arr Value, i int64) (int64, bool) {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayInt32s && uint64(i) < uint64(len(st.Ints32)) {
			return int64(st.Ints32[i]), true
		}
		if st.Kind == stArrayInts && uint64(i) < uint64(len(st.Ints)) {
			return st.Ints[i], true
		}
	}
	return stArrayPeekIntSlow(arr, i)
}

//go:noinline
func stArrayPeekIntSlow(arr Value, i int64) (int64, bool) {
	st := asSTArray(arr)
	if st.Kind == stArrayInt32s {
		if uint64(i) < uint64(len(st.Ints32)) {
			return int64(st.Ints32[i]), true
		}
		return 0, false
	}
	if st.Kind == stArrayInts {
		if uint64(i) < uint64(len(st.Ints)) {
			return st.Ints[i], true
		}
		return 0, false
	}
	if st.Kind == stArrayVals {
		if uint64(i) < uint64(len(st.Vals)) {
			return st.Vals[i].IntVal, true
		}
	}
	return 0, false
}

func STArrayPeek(arr Value, i int64) (Value, bool) {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayInt32s && uint64(i) < uint64(len(st.Ints32)) {
			return Value{Type: TypeInt, IntVal: int64(st.Ints32[i])}, true
		}
		if st.Kind == stArrayInts && uint64(i) < uint64(len(st.Ints)) {
			return Value{Type: TypeInt, IntVal: st.Ints[i]}, true
		}
	}
	return stArrayPeekSlow(arr, i)
}

//go:noinline
func stArrayPeekSlow(arr Value, i int64) (Value, bool) {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayInt32s:
		if uint64(i) < uint64(len(st.Ints32)) {
			return Int(int64(st.Ints32[i])), true
		}
	case stArrayInts:
		if uint64(i) < uint64(len(st.Ints)) {
			return Int(st.Ints[i]), true
		}
	case stArrayStrs:
		if uint64(i) < uint64(len(st.Strs)) {
			return Str(st.Strs[i]), true
		}
	case stArrayFloats:
		if uint64(i) < uint64(len(st.Floats)) {
			return Float(st.Floats[i]), true
		}
	case stArrayBools:
		if uint64(i) < uint64(len(st.Bools)) {
			return Bool(st.Bools[i]), true
		}
	case stArrayTyped:
		if uint64(i) < uint64(st.TypedOps.lenFn()) {
			return st.TypedOps.getFn(int(i)), true
		}
	case stArrayVals:
		if uint64(i) < uint64(len(st.Vals)) {
			return st.Vals[i], true
		}
	}
	return Value{}, false
}

func STArrayPartialPeek(i int64, arr Value) Value {
	v, _ := STArrayPeek(arr, i)
	return v
}

func STArrayPokeInt(arr Value, i int64, x int64) bool {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayInt32s && uint64(i) < uint64(len(st.Ints32)) && int64(int32(x)) == x {
			st.Ints32[i] = int32(x)
			return true
		}
		if st.Kind == stArrayInts && uint64(i) < uint64(len(st.Ints)) {
			st.Ints[i] = x
			return true
		}
	}
	return stArrayPokeIntSlow(arr, i, x)
}

//go:noinline
func stArrayPokeIntSlow(arr Value, i int64, x int64) bool {
	st := asSTArray(arr)
	if st.Kind == stArrayInt32s {
		if uint64(i) < uint64(len(st.Ints32)) {
			if int64(int32(x)) == x {
				st.Ints32[i] = int32(x)
				return true
			}
			st.promoteInt32ToInt64()
			st.Ints[i] = x
			return true
		}
		return false
	}
	if st.Kind == stArrayInts {
		if uint64(i) < uint64(len(st.Ints)) {
			st.Ints[i] = x
			return true
		}
		return false
	}
	if uint64(i) < uint64(st.Len()) {
		st.promoteToVals()
		st.Vals[i] = Int(x)
		return true
	}
	return false
}

func STArrayPoke(arr Value, i int64, x Value) bool {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayInt32s:
		if uint64(i) >= uint64(len(st.Ints32)) {
			return false
		}
		if x.Type == TypeInt {
			if int64(int32(x.IntVal)) == x.IntVal {
				st.Ints32[i] = int32(x.IntVal)
				return true
			}
			st.promoteInt32ToInt64()
			st.Ints[i] = x.IntVal
			return true
		}
	case stArrayInts:
		if uint64(i) >= uint64(len(st.Ints)) {
			return false
		}
		if x.Type == TypeInt {
			st.Ints[i] = x.IntVal
			return true
		}
	case stArrayStrs:
		if uint64(i) >= uint64(len(st.Strs)) {
			return false
		}
		if x.Type == TypeString {
			st.Strs[i] = StrValue(x)
			return true
		}
	case stArrayFloats:
		if uint64(i) >= uint64(len(st.Floats)) {
			return false
		}
		if x.Type == TypeFloat {
			st.Floats[i] = x.FloatVal()
			return true
		}
	case stArrayBools:
		if uint64(i) >= uint64(len(st.Bools)) {
			return false
		}
		if x.Type == TypeBool {
			st.Bools[i] = x.IntVal != 0
			return true
		}
	case stArrayTyped:
		if uint64(i) >= uint64(st.TypedOps.lenFn()) {
			return false
		}
	case stArrayVals:
		if uint64(i) >= uint64(len(st.Vals)) {
			return false
		}
		st.Vals[i] = x
		return true
	default:
		return false
	}
	st.promoteToVals()
	st.Vals[i] = x
	return true
}

func STArrayPop(arr Value) (Value, bool) {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayInt32s:
		if n := len(st.Ints32); n > 0 {
			v := st.Ints32[n-1]
			st.Ints32 = st.Ints32[:n-1]
			return Int(int64(v)), true
		}
	case stArrayInts:
		if n := len(st.Ints); n > 0 {
			v := st.Ints[n-1]
			st.Ints = st.Ints[:n-1]
			return Int(v), true
		}
	case stArrayStrs:
		if n := len(st.Strs); n > 0 {
			v := st.Strs[n-1]
			st.Strs = st.Strs[:n-1]
			return Str(v), true
		}
	case stArrayFloats:
		if n := len(st.Floats); n > 0 {
			v := st.Floats[n-1]
			st.Floats = st.Floats[:n-1]
			return Float(v), true
		}
	case stArrayBools:
		if n := len(st.Bools); n > 0 {
			v := st.Bools[n-1]
			st.Bools = st.Bools[:n-1]
			return Bool(v), true
		}
	case stArrayTyped:
		return st.TypedOps.popFn()
	case stArrayVals:
		if n := len(st.Vals); n > 0 {
			v := st.Vals[n-1]
			st.Vals = st.Vals[:n-1]
			return v, true
		}
	}
	return Value{}, false
}

func STArrayPopIntMaybe(arr Value) struct {
	V0 int64
	V1 bool
} {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayInt32s {
			if n := len(st.Ints32); n > 0 {
				v := int64(st.Ints32[n-1])
				st.Ints32 = st.Ints32[:n-1]
				return struct {
					V0 int64
					V1 bool
				}{v, true}
			}
			return struct {
				V0 int64
				V1 bool
			}{0, false}
		}
		if st.Kind == stArrayInts {
			if n := len(st.Ints); n > 0 {
				v := st.Ints[n-1]
				st.Ints = st.Ints[:n-1]
				return struct {
					V0 int64
					V1 bool
				}{v, true}
			}
			return struct {
				V0 int64
				V1 bool
			}{0, false}
		}
	}
	v, ok := STArrayPop(arr)
	if !ok {
		return struct {
			V0 int64
			V1 bool
		}{0, false}
	}
	return struct {
		V0 int64
		V1 bool
	}{v.IntVal, true}
}

func STArrayPopFloatMaybe(arr Value) struct {
	V0 float64
	V1 bool
} {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayFloats {
			if n := len(st.Floats); n > 0 {
				v := st.Floats[n-1]
				st.Floats = st.Floats[:n-1]
				return struct {
					V0 float64
					V1 bool
				}{v, true}
			}
			return struct {
				V0 float64
				V1 bool
			}{0, false}
		}
	}
	v, ok := STArrayPop(arr)
	if !ok {
		return struct {
			V0 float64
			V1 bool
		}{0, false}
	}
	return struct {
		V0 float64
		V1 bool
	}{v.FloatVal(), true}
}

func STArrayPopValueMaybe(arr Value) struct {
	V0 Value
	V1 bool
} {
	v, ok := STArrayPop(arr)
	return struct {
		V0 Value
		V1 bool
	}{v, ok}
}

func STArrayShift(arr Value) (Value, bool) {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayInt32s:
		if len(st.Ints32) > 0 {
			v := st.Ints32[0]
			st.Ints32 = st.Ints32[1:]
			return Int(int64(v)), true
		}
	case stArrayInts:
		if len(st.Ints) > 0 {
			v := st.Ints[0]
			st.Ints = st.Ints[1:]
			return Int(v), true
		}
	case stArrayStrs:
		if len(st.Strs) > 0 {
			v := st.Strs[0]
			st.Strs = st.Strs[1:]
			return Str(v), true
		}
	case stArrayFloats:
		if len(st.Floats) > 0 {
			v := st.Floats[0]
			st.Floats = st.Floats[1:]
			return Float(v), true
		}
	case stArrayBools:
		if len(st.Bools) > 0 {
			v := st.Bools[0]
			st.Bools = st.Bools[1:]
			return Bool(v), true
		}
	case stArrayTyped:
		return st.TypedOps.shiftFn()
	case stArrayVals:
		if len(st.Vals) > 0 {
			v := st.Vals[0]
			st.Vals = st.Vals[1:]
			return v, true
		}
	}
	return Value{}, false
}

func STArrayUnshift(arr Value, x Value) int64 {
	st := asSTArray(arr)
	if st.Kind == stArrayEmpty {
		return STArrayPush(arr, x)
	}
	st.promoteToVals()
	st.Vals = append([]Value{x}, st.Vals...)
	return int64(len(st.Vals))
}

func STArrayUnshiftAll(xs Value, arr Value) int64 {
	st := asSTArray(arr)
	vals := ArrayValues(xs)
	if len(vals) == 0 {
		return int64(st.Len())
	}
	st.promoteToVals()
	out := make([]Value, 0, len(vals)+len(st.Vals))
	out = append(out, vals...)
	out = append(out, st.Vals...)
	st.Vals = out
	return int64(len(st.Vals))
}

func STArraySplice(start int64, count int64, xs Value, arr Value) Value {
	st := asSTArray(arr)
	clamp := func(n int64) (int64, int64) {
		s := start
		if s < 0 {
			s = n + s
			if s < 0 {
				s = 0
			}
		} else if s > n {
			s = n
		}
		c := count
		if c < 0 {
			c = 0
		}
		if s+c > n {
			c = n - s
		}
		return s, c
	}
	// Keep integer STArrays unboxed when inserting integer arrays or empty arrays.
	if st.Kind == stArrayInt32s || st.Kind == stArrayInts {
		xsEmpty := ArrayLength(xs) == 0
		if xsEmpty || xs.Type == TypeInt32Array || xs.Type == TypeIntArray {
			if st.Kind == stArrayInt32s {
				canStay32 := xsEmpty || xs.Type == TypeInt32Array
				var ins64 []int64
				if !canStay32 && xs.Type == TypeIntArray {
					ins64 = Int64Slice(xs)
					canStay32 = true
					for _, v := range ins64 {
						if int64(int32(v)) != v {
							canStay32 = false
							break
						}
					}
				}
				if canStay32 {
					n := int64(len(st.Ints32))
					s, c := clamp(n)
					removed := make([]int32, c)
					copy(removed, st.Ints32[s:s+c])
					var insLen int
					var ins32 []int32
					if xs.Type == TypeInt32Array {
						ins32 = Int32Slice(xs)
						insLen = len(ins32)
					} else if xs.Type == TypeIntArray {
						insLen = len(ins64)
					}
					newLen := int(n-c) + insLen
					if newLen <= cap(st.Ints32) {
						tailLen := int(n - s - c)
						st.Ints32 = st.Ints32[:newLen]
						if tailLen > 0 && int(s)+insLen != int(s+c) {
							copy(st.Ints32[int(s)+insLen:], st.Ints32[int(s+c):int(n)])
						}
						if xs.Type == TypeInt32Array {
							copy(st.Ints32[s:], ins32)
						} else {
							for i, v := range ins64 {
								st.Ints32[int(s)+i] = int32(v)
							}
						}
					} else {
						newCap := cap(st.Ints32) * 2
						if newCap < newLen {
							newCap = newLen
						}
						newArr := make([]int32, newLen, newCap)
						copy(newArr, st.Ints32[:s])
						if xs.Type == TypeInt32Array {
							copy(newArr[s:], ins32)
						} else {
							for i, v := range ins64 {
								newArr[int(s)+i] = int32(v)
							}
						}
						copy(newArr[int(s)+insLen:], st.Ints32[s+c:])
						st.Ints32 = newArr
					}
					return Int32Array(removed)
				}
				st.promoteInt32ToInt64()
			}
			// st.Kind == stArrayInts
			n := int64(len(st.Ints))
			s, c := clamp(n)
			removed := make([]int64, c)
			copy(removed, st.Ints[s:s+c])
			var ins64 []int64
			var ins32 []int32
			var insLen int
			if xs.Type == TypeIntArray {
				ins64 = Int64Slice(xs)
				insLen = len(ins64)
			} else if xs.Type == TypeInt32Array {
				ins32 = Int32Slice(xs)
				insLen = len(ins32)
			}
			newLen := int(n-c) + insLen
			if newLen <= cap(st.Ints) {
				tailLen := int(n - s - c)
				st.Ints = st.Ints[:newLen]
				if tailLen > 0 && int(s)+insLen != int(s+c) {
					copy(st.Ints[int(s)+insLen:], st.Ints[int(s+c):int(n)])
				}
				if xs.Type == TypeIntArray {
					copy(st.Ints[s:], ins64)
				} else {
					for i, v := range ins32 {
						st.Ints[int(s)+i] = int64(v)
					}
				}
			} else {
				newCap := cap(st.Ints) * 2
				if newCap < newLen {
					newCap = newLen
				}
				newArr := make([]int64, newLen, newCap)
				copy(newArr, st.Ints[:s])
				if xs.Type == TypeIntArray {
					copy(newArr[s:], ins64)
				} else {
					for i, v := range ins32 {
						newArr[int(s)+i] = int64(v)
					}
				}
				copy(newArr[int(s)+insLen:], st.Ints[s+c:])
				st.Ints = newArr
			}
			return IntArray(removed)
		}
	}
	st.promoteToVals()
	n := int64(len(st.Vals))
	s, c := clamp(n)
	removed := make([]Value, c)
	copy(removed, st.Vals[s:s+c])
	ins := ArrayValues(xs)
	newArr := make([]Value, 0, int(n-c)+len(ins))
	newArr = append(newArr, st.Vals[:s]...)
	newArr = append(newArr, ins...)
	newArr = append(newArr, st.Vals[s+c:]...)
	st.Vals = newArr
	return Array(removed)
}

type stValSortSlice struct {
	xs      []Value
	compare func(Value, Value) Value
	toInt   func(Value) int64
}

func (s stValSortSlice) Len() int           { return len(s.xs) }
func (s stValSortSlice) Less(i, j int) bool { return s.toInt(s.compare(s.xs[i], s.xs[j])) < 0 }
func (s stValSortSlice) Swap(i, j int)      { s.xs[i], s.xs[j] = s.xs[j], s.xs[i] }

func STArraySortBy(compare func(Value, Value) Value, toInt func(Value) int64, arr Value) Value {
	st := asSTArray(arr)
	st.promoteToVals()
	sort.Stable(stValSortSlice{xs: st.Vals, compare: compare, toInt: toInt})
	return arr
}

func STArraySortInt(arr Value) Value {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayEmpty:
		return arr
	case stArrayInt32s:
		if len(st.Ints32) >= 2 {
			slices.Sort(st.Ints32)
		}
		return arr
	case stArrayInts:
		if len(st.Ints) >= 2 {
			slices.Sort(st.Ints)
		}
		return arr
	default:
		if len(st.Vals) >= 2 {
			slices.SortStableFunc(st.Vals, func(a, b Value) int {
				if a.IntVal < b.IntVal {
					return -1
				}
				if a.IntVal > b.IntVal {
					return 1
				}
				return 0
			})
		}
		return arr
	}
}

func STArraySortString(arr Value) Value {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayEmpty:
		return arr
	case stArrayStrs:
		if len(st.Strs) >= 2 {
			slices.Sort(st.Strs)
		}
		return arr
	default:
		if len(st.Vals) >= 2 {
			slices.SortStableFunc(st.Vals, func(a, b Value) int {
				sa, sb := a.StrVal(), b.StrVal()
				if sa < sb {
					return -1
				}
				if sa > sb {
					return 1
				}
				return 0
			})
		}
		return arr
	}
}

func STArraySortFloat(arr Value) Value {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayEmpty:
		return arr
	case stArrayFloats:
		if len(st.Floats) >= 2 {
			slices.Sort(st.Floats)
		}
		return arr
	default:
		if len(st.Vals) >= 2 {
			slices.SortStableFunc(st.Vals, func(a, b Value) int {
				fa, fb := a.FloatVal(), b.FloatVal()
				if fa < fb {
					return -1
				}
				if fa > fb {
					return 1
				}
				return 0
			})
		}
		return arr
	}
}

func STArrayToAssocArray(arr Value) Value {
	st := asSTArray(arr)
	n := st.Len()
	res := make([]Value, n)
	for i := 0; i < n; i++ {
		v, _ := STArrayPeek(arr, int64(i))
		res[i] = RecordDict2("index", "value", Int(int64(i)), v)
	}
	return Array(res)
}

// ---- Homogeneous typed ConcatArrays ----

func ConcatArrays(xss []Value) Value {
	if len(xss) == 0 {
		return Array(nil)
	}
	total := 0
	allInt32 := true
	allInt := true
	allStr := true
	allFloat := true
	for _, v := range xss {
		switch v.Type {
		case TypeInt32Array:
			if v.UnsafePtr != nil {
				n := len(Int32Slice(v))
				if n > 0 {
					total += n
					allStr = false
					allFloat = false
				}
			}
		case TypeIntArray:
			if v.UnsafePtr != nil {
				n := len(Int64Slice(v))
				if n > 0 {
					total += n
					allInt32 = false
					allStr = false
					allFloat = false
				}
			}
		case TypeStringArray:
			if v.UnsafePtr != nil {
				n := len(StringSlice(v))
				if n > 0 {
					total += n
					allInt32 = false
					allInt = false
					allFloat = false
				}
			}
		case TypeFloatArray:
			if v.UnsafePtr != nil {
				n := len(Float64Slice(v))
				if n > 0 {
					total += n
					allInt32 = false
					allInt = false
					allStr = false
				}
			}
		case TypeArray:
			if v.UnsafePtr != nil {
				n := len(ValueSlice(v))
				if n > 0 {
					total += n
					allInt32 = false
					allInt = false
					allStr = false
					allFloat = false
				}
			}
		case TypeTypedArray:
			if v.UnsafePtr != nil {
				n := int(v.IntVal)
				if n > 0 {
					total += n
					allInt32 = false
					allInt = false
					allStr = false
					allFloat = false
				}
			}
		default:
			vs := ArrayValues(v)
			if len(vs) > 0 {
				total += len(vs)
				allInt32 = false
				allInt = false
				allStr = false
				allFloat = false
			}
		}
	}
	if total == 0 {
		return Array(nil)
	}
	if allInt32 {
		out := make([]int32, total)
		off := 0
		for _, v := range xss {
			if v.Type == TypeInt32Array && v.UnsafePtr != nil {
				off += copy(out[off:], Int32Slice(v))
			}
		}
		return Int32Array(out)
	}
	if allInt {
		out := make([]int64, total)
		off := 0
		for _, v := range xss {
			if v.UnsafePtr == nil {
				continue
			}
			if v.Type == TypeIntArray {
				off += copy(out[off:], Int64Slice(v))
			} else if v.Type == TypeInt32Array {
				for _, x := range Int32Slice(v) {
					out[off] = int64(x)
					off++
				}
			}
		}
		return IntArrayRaw(out)
	}
	if allStr {
		out := make([]string, total)
		off := 0
		for _, v := range xss {
			if v.Type == TypeStringArray && v.UnsafePtr != nil {
				off += copy(out[off:], StringSlice(v))
			}
		}
		return StringArray(out)
	}
	if allFloat {
		out := make([]float64, total)
		off := 0
		for _, v := range xss {
			if v.Type == TypeFloatArray && v.UnsafePtr != nil {
				off += copy(out[off:], Float64Slice(v))
			}
		}
		return FloatArray(out)
	}
	out := make([]Value, 0, total)
	for _, v := range xss {
		out = append(out, ArrayValues(v)...)
	}
	return Array(out)
}

// ---- Order-preserving O(n) typed Nub helpers ----

//go:noinline
func nubInt32Tier64(xs []int32, dst []int32) int {
	var keys [64]int32
	var used uint64
	outLen := 0
	for _, v := range xs {
		h := uint32(v) * 2654435761
		idx := (h ^ (h >> 16)) & 63
		for (used & (uint64(1) << idx)) != 0 {
			if keys[idx] == v {
				goto next64
			}
			idx = (idx + 1) & 63
		}
		used |= uint64(1) << idx
		keys[idx] = v
		dst[outLen] = v
		outLen++
	next64:
	}
	return outLen
}

//go:noinline
func nubInt32Tier256(xs []int32, dst []int32) int {
	var keys [256]int32
	var used [4]uint64
	outLen := 0
	for _, v := range xs {
		h := uint32(v) * 2654435761
		idx := (h ^ (h >> 16)) & 255
		for (used[idx>>6] & (uint64(1) << (idx & 63))) != 0 {
			if keys[idx] == v {
				goto next256
			}
			idx = (idx + 1) & 255
		}
		used[idx>>6] |= uint64(1) << (idx & 63)
		keys[idx] = v
		dst[outLen] = v
		outLen++
	next256:
	}
	return outLen
}

//go:noinline
func nubInt32Tier1024(xs []int32, dst []int32) int {
	var keys [1024]int32
	var used [16]uint64
	outLen := 0
	for _, v := range xs {
		h := uint32(v) * 2654435761
		idx := (h ^ (h >> 16)) & 1023
		for (used[idx>>6] & (uint64(1) << (idx & 63))) != 0 {
			if keys[idx] == v {
				goto next1024
			}
			idx = (idx + 1) & 1023
		}
		used[idx>>6] |= uint64(1) << (idx & 63)
		keys[idx] = v
		dst[outLen] = v
		outLen++
	next1024:
	}
	return outLen
}

//go:noinline
func nubInt32Tier2048(xs []int32, dst []int32) int {
	var keys [2048]int32
	var used [32]uint64
	outLen := 0
	for _, v := range xs {
		h := uint32(v) * 2654435761
		idx := (h ^ (h >> 16)) & 2047
		for (used[idx>>6] & (uint64(1) << (idx & 63))) != 0 {
			if keys[idx] == v {
				goto next2048
			}
			idx = (idx + 1) & 2047
		}
		used[idx>>6] |= uint64(1) << (idx & 63)
		keys[idx] = v
		dst[outLen] = v
		outLen++
	next2048:
	}
	return outLen
}

//go:noinline
func nubInt32Tier4096(xs []int32, dst []int32) int {
	var keys [4096]int32
	var used [64]uint64
	outLen := 0
	for _, v := range xs {
		h := uint32(v) * 2654435761
		idx := (h ^ (h >> 16)) & 4095
		for (used[idx>>6] & (uint64(1) << (idx & 63))) != 0 {
			if keys[idx] == v {
				goto next4096
			}
			idx = (idx + 1) & 4095
		}
		used[idx>>6] |= uint64(1) << (idx & 63)
		keys[idx] = v
		dst[outLen] = v
		outLen++
	next4096:
	}
	return outLen
}

// NubInt32DedupInto deduplicates xs into dst (which must have len(dst) >= len(xs))
// and returns the count of unique elements written, without escaping dst.
func NubInt32DedupInto(xs []int32, dst []int32) int {
	n := len(xs)
	if n == 0 {
		return 0
	}
	if n == 1 {
		dst[0] = xs[0]
		return 1
	}
	if n <= 32 {
		return nubInt32Tier64(xs, dst)
	}
	if n <= 128 {
		return nubInt32Tier256(xs, dst)
	}
	if n <= 512 {
		return nubInt32Tier1024(xs, dst)
	}
	if n <= 1024 {
		return nubInt32Tier2048(xs, dst)
	}
	if n <= 2048 {
		return nubInt32Tier4096(xs, dst)
	}
	capSize := 8192
	for capSize < n*2 {
		capSize <<= 1
	}
	mask := uint32(capSize - 1)
	keys := make([]int32, capSize)
	used := make([]uint64, capSize>>6)
	outLen := 0
	for _, v := range xs {
		h := uint32(v) * 2654435761
		idx := (h ^ (h >> 16)) & mask
		for (used[idx>>6] & (uint64(1) << (idx & 63))) != 0 {
			if keys[idx] == v {
				goto nextHeap32
			}
			idx = (idx + 1) & mask
		}
		used[idx>>6] |= uint64(1) << (idx & 63)
		keys[idx] = v
		dst[outLen] = v
		outLen++
	nextHeap32:
	}
	return outLen
}

//go:noinline
func nubInt64Tier64(xs []int64, dst []int64) int {
	var keys [64]int64
	var used uint64
	outLen := 0
	for _, v := range xs {
		idx := ((uint64(v) * 11400714819323198485) >> 58) & 63
		for (used & (uint64(1) << idx)) != 0 {
			if keys[idx] == v {
				goto next64
			}
			idx = (idx + 1) & 63
		}
		used |= uint64(1) << idx
		keys[idx] = v
		dst[outLen] = v
		outLen++
	next64:
	}
	return outLen
}

//go:noinline
func nubInt64Tier256(xs []int64, dst []int64) int {
	var keys [256]int64
	var used [4]uint64
	outLen := 0
	for _, v := range xs {
		idx := ((uint64(v) * 11400714819323198485) >> 56) & 255
		for (used[idx>>6] & (uint64(1) << (idx & 63))) != 0 {
			if keys[idx] == v {
				goto next256
			}
			idx = (idx + 1) & 255
		}
		used[idx>>6] |= uint64(1) << (idx & 63)
		keys[idx] = v
		dst[outLen] = v
		outLen++
	next256:
	}
	return outLen
}

//go:noinline
func nubInt64Tier1024(xs []int64, dst []int64) int {
	var keys [1024]int64
	var used [16]uint64
	outLen := 0
	for _, v := range xs {
		idx := ((uint64(v) * 11400714819323198485) >> 54) & 1023
		for (used[idx>>6] & (uint64(1) << (idx & 63))) != 0 {
			if keys[idx] == v {
				goto next1024
			}
			idx = (idx + 1) & 1023
		}
		used[idx>>6] |= uint64(1) << (idx & 63)
		keys[idx] = v
		dst[outLen] = v
		outLen++
	next1024:
	}
	return outLen
}

//go:noinline
func nubInt64Tier2048(xs []int64, dst []int64) int {
	var keys [2048]int64
	var used [32]uint64
	outLen := 0
	for _, v := range xs {
		idx := ((uint64(v) * 11400714819323198485) >> 53) & 2047
		for (used[idx>>6] & (uint64(1) << (idx & 63))) != 0 {
			if keys[idx] == v {
				goto next2048
			}
			idx = (idx + 1) & 2047
		}
		used[idx>>6] |= uint64(1) << (idx & 63)
		keys[idx] = v
		dst[outLen] = v
		outLen++
	next2048:
	}
	return outLen
}

//go:noinline
func nubInt64Tier4096(xs []int64, dst []int64) int {
	var keys [4096]int64
	var used [64]uint64
	outLen := 0
	for _, v := range xs {
		idx := ((uint64(v) * 11400714819323198485) >> 52) & 4095
		for (used[idx>>6] & (uint64(1) << (idx & 63))) != 0 {
			if keys[idx] == v {
				goto next4096
			}
			idx = (idx + 1) & 4095
		}
		used[idx>>6] |= uint64(1) << (idx & 63)
		keys[idx] = v
		dst[outLen] = v
		outLen++
	next4096:
	}
	return outLen
}

// NubInt64DedupInto deduplicates xs into dst (which must have len(dst) >= len(xs))
// and returns the count of unique elements written, without escaping dst.
func NubInt64DedupInto(xs []int64, dst []int64) int {
	n := len(xs)
	if n == 0 {
		return 0
	}
	if n == 1 {
		dst[0] = xs[0]
		return 1
	}
	if n <= 32 {
		return nubInt64Tier64(xs, dst)
	}
	if n <= 128 {
		return nubInt64Tier256(xs, dst)
	}
	if n <= 512 {
		return nubInt64Tier1024(xs, dst)
	}
	if n <= 1024 {
		return nubInt64Tier2048(xs, dst)
	}
	if n <= 2048 {
		return nubInt64Tier4096(xs, dst)
	}
	capSize := 8192
	for capSize < n*2 {
		capSize <<= 1
	}
	mask := uint64(capSize - 1)
	keys := make([]int64, capSize)
	used := make([]uint64, capSize>>6)
	outLen := 0
	for _, v := range xs {
		idx := (uint64(v) * 11400714819323198485) & mask
		for (used[idx>>6] & (uint64(1) << (idx & 63))) != 0 {
			if keys[idx] == v {
				goto nextHeap64
			}
			idx = (idx + 1) & mask
		}
		used[idx>>6] |= uint64(1) << (idx & 63)
		keys[idx] = v
		dst[outLen] = v
		outLen++
	nextHeap64:
	}
	return outLen
}

func NubIntArray(xs []int64) []int64 {
	n := len(xs)
	if n <= 1 {
		out := make([]int64, n)
		copy(out, xs)
		return out
	}
	out := make([]int64, n)
	m := NubInt64DedupInto(xs, out)
	return out[:m]
}

// SliceArrayCap returns a capacity-capped prefix view of length n preserving
// the array's compact backing representation without copying elements.
func SliceArrayCap(arr Value, n int) Value {
	if arr.UnsafePtr == nil {
		return arr
	}
	switch arr.Type {
	case TypeInt32Array:
		s := Int32Slice(arr)
		if n <= 0 {
			return Value{Type: TypeInt32Array, UnsafePtr: unsafe.Pointer(&emptyInt32Slice)}
		}
		if n >= len(s) {
			if cap(s) == len(s) {
				return arr
			}
			n = len(s)
		}
		return Int32Array(s[:n:n])
	case TypeIntArray:
		s := Int64Slice(arr)
		if n <= 0 {
			return Value{Type: TypeInt32Array, UnsafePtr: unsafe.Pointer(&emptyInt32Slice)}
		}
		if n >= len(s) {
			if cap(s) == len(s) {
				return arr
			}
			n = len(s)
		}
		return IntArrayRaw(s[:n:n])
	case TypeStringArray:
		s := StringSlice(arr)
		if n <= 0 {
			return Value{Type: TypeStringArray, UnsafePtr: unsafe.Pointer(&emptyStringSlice)}
		}
		if n >= len(s) {
			if cap(s) == len(s) {
				return arr
			}
			n = len(s)
		}
		return StringArray(s[:n:n])
	case TypeFloatArray:
		s := Float64Slice(arr)
		if n <= 0 {
			return Value{Type: TypeFloatArray, UnsafePtr: unsafe.Pointer(&emptyFloat64Slice)}
		}
		if n >= len(s) {
			if cap(s) == len(s) {
				return arr
			}
			n = len(s)
		}
		return FloatArray(s[:n:n])
	case TypeTypedArray:
		if arr.UnsafePtr == nil || n <= 0 {
			return Value{Type: TypeArray, UnsafePtr: unsafe.Pointer(&emptyValueSlice)}
		}
		return (*(*typedArrayOps)(arr.UnsafePtr)).sliceCap(n)
	default:
		s := ArrayValues(arr)
		if n <= 0 {
			return Value{Type: TypeArray, UnsafePtr: unsafe.Pointer(&emptyValueSlice)}
		}
		if n >= len(s) {
			if arr.Type == TypeArray && cap(s) == len(s) {
				return arr
			}
			n = len(s)
		}
		return Array(s[:n:n])
	}
}

func EnumFromToIntArray(from, to int64) []int64 {
	if from == to {
		return []int64{from}
	}
	if from < to {
		n := to - from + 1
		out := make([]int64, n)
		for i := int64(0); i < n; i++ {
			out[i] = from + i
		}
		return out
	}
	n := from - to + 1
	out := make([]int64, n)
	for i := int64(0); i < n; i++ {
		out[i] = from - i
	}
	return out
}

func NubStringArray(xs []string) []string {
	n := len(xs)
	if n <= 1 {
		out := make([]string, n)
		copy(out, xs)
		return out
	}
	seen := make(map[string]struct{}, n)
	out := make([]string, 0, n)
	for _, s := range xs {
		if _, ok := seen[s]; !ok {
			seen[s] = struct{}{}
			out = append(out, s)
		}
	}
	return out
}

func NubFloatArray(xs []float64) []float64 {
	n := len(xs)
	if n <= 1 {
		out := make([]float64, n)
		copy(out, xs)
		return out
	}
	seen := make(map[float64]struct{}, n)
	seenNaN := false
	out := make([]float64, 0, n)
	for _, f := range xs {
		if math.IsNaN(f) {
			if !seenNaN {
				seenNaN = true
				out = append(out, f)
			}
			continue
		}
		if _, ok := seen[f]; !ok {
			seen[f] = struct{}{}
			out = append(out, f)
		}
	}
	return out
}

// ---- Thread-safe Effect.Ref runtime representation ----

type EffectRef struct {
	Mu  sync.Mutex
	Val Value
}

func NewEffectRef(val Value) Value {
	return Any(&EffectRef{Val: val})
}

func AsEffectRef(ref Value) *EffectRef {
	return ref.AnyVal().(*EffectRef)
}

// ---- Native map[string]Value & Compact Open-Addressing ObjectTable for Foreign.Object ----

type ObjectTable struct {
	Keys    []string
	Hashes  []uint32
	IntVals []int32
	Vals    []Value
	Index   []int32
	Mask    uint32
	IsInt32 bool
}

var emptyObjectTable = ObjectTable{Index: make([]int32, 8), Mask: 7, IsInt32: true}

func hashObjectKey(s string) uint32 {
	n := len(s)
	if n == 0 {
		return 0x9e3779b1
	}
	p := unsafe.Pointer(unsafe.StringData(s))
	var x uint64
	if n <= 8 {
		if n >= 4 {
			lo := uint64(*(*uint32)(p))
			hi := uint64(*(*uint32)(unsafe.Add(p, n-4)))
			x = (lo | (hi << 32)) ^ (uint64(n) * 0x9e3779b97f4a7c15)
		} else if n >= 2 {
			x = uint64(*(*uint16)(p)) | (uint64(*(*byte)(unsafe.Add(p, n-1))) << 16) | (uint64(n) << 24)
		} else {
			x = uint64(*(*byte)(p)) | (1 << 24)
		}
	} else {
		x = uint64(n) * 0x9e3779b97f4a7c15
		for i := 0; i <= n-8; i += 8 {
			x = (x ^ *(*uint64)(unsafe.Add(p, i))) * 0x9e3779b97f4a7c15
		}
		x = (x ^ *(*uint64)(unsafe.Add(p, n-8))) * 0x9e3779b97f4a7c15
	}
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	return uint32(x ^ (x >> 32))
}

func objectTableCap(n int) int {
	need := (n*3)/2 + 1
	c := 8
	for c < need {
		c <<= 1
	}
	return c
}

func NewObjectTable(capHint int, int32Mode bool) *ObjectTable {
	idxCap := objectTableCap(capHint)
	t := &ObjectTable{
		Keys:    make([]string, 0, capHint),
		Hashes:  make([]uint32, 0, capHint),
		Index:   make([]int32, idxCap),
		Mask:    uint32(idxCap - 1),
		IsInt32: int32Mode,
	}
	if int32Mode {
		t.IntVals = make([]int32, 0, capHint)
	} else {
		t.Vals = make([]Value, 0, capHint)
	}
	return t
}

func ObjectTableVal(t *ObjectTable) Value {
	if t == nil || len(t.Keys) == 0 {
		return Value{Type: TypeObjectTable, UnsafePtr: unsafe.Pointer(&emptyObjectTable)}
	}
	return Value{Type: TypeObjectTable, UnsafePtr: unsafe.Pointer(t)}
}

func (t *ObjectTable) promoteToVals() {
	if !t.IsInt32 {
		return
	}
	vals := make([]Value, len(t.IntVals), cap(t.IntVals))
	for i, v := range t.IntVals {
		vals[i] = Value{Type: TypeInt, IntVal: int64(v)}
	}
	t.IntVals = nil
	t.Vals = vals
	t.IsInt32 = false
}

func (t *ObjectTable) growIndex() {
	newCap := len(t.Index) << 1
	if newCap < 8 {
		newCap = 8
	}
	idx := make([]int32, newCap)
	mask := uint32(newCap - 1)
	for i, h := range t.Hashes {
		slot := h & mask
		for idx[slot] != 0 {
			slot = (slot + 1) & mask
		}
		idx[slot] = int32(i + 1)
	}
	t.Index = idx
	t.Mask = mask
}

func (t *ObjectTable) valAt(i int) Value {
	if t.IsInt32 {
		return Value{Type: TypeInt, IntVal: int64(t.IntVals[i])}
	}
	return t.Vals[i]
}

func (t *ObjectTable) Set(k string, v Value) {
	h := hashObjectKey(k)
	mask := t.Mask
	slot := h & mask
	for {
		idx := t.Index[slot]
		if idx == 0 {
			if (len(t.Keys)+1)*3 > len(t.Index)*2 {
				t.growIndex()
				mask = t.Mask
				slot = h & mask
				for t.Index[slot] != 0 {
					slot = (slot + 1) & mask
				}
			}
			t.Keys = append(t.Keys, k)
			t.Hashes = append(t.Hashes, h)
			if t.IsInt32 {
				if v.Type == TypeInt && int64(int32(v.IntVal)) == v.IntVal {
					t.IntVals = append(t.IntVals, int32(v.IntVal))
				} else {
					t.promoteToVals()
					t.Vals = append(t.Vals, v)
				}
			} else {
				t.Vals = append(t.Vals, v)
			}
			t.Index[slot] = int32(len(t.Keys))
			return
		}
		pos := idx - 1
		if t.Hashes[pos] == h && t.Keys[pos] == k {
			if t.IsInt32 {
				if v.Type == TypeInt && int64(int32(v.IntVal)) == v.IntVal {
					t.IntVals[pos] = int32(v.IntVal)
				} else {
					t.promoteToVals()
					t.Vals[pos] = v
				}
			} else {
				t.Vals[pos] = v
			}
			return
		}
		slot = (slot + 1) & mask
	}
}

func (t *ObjectTable) SetInt(k string, v int64) {
	h := hashObjectKey(k)
	mask := t.Mask
	slot := h & mask
	for {
		idx := t.Index[slot]
		if idx == 0 {
			if (len(t.Keys)+1)*3 > len(t.Index)*2 {
				t.growIndex()
				mask = t.Mask
				slot = h & mask
				for t.Index[slot] != 0 {
					slot = (slot + 1) & mask
				}
			}
			t.Keys = append(t.Keys, k)
			t.Hashes = append(t.Hashes, h)
			if t.IsInt32 {
				if int64(int32(v)) == v {
					t.IntVals = append(t.IntVals, int32(v))
				} else {
					t.promoteToVals()
					t.Vals = append(t.Vals, Value{Type: TypeInt, IntVal: v})
				}
			} else {
				t.Vals = append(t.Vals, Value{Type: TypeInt, IntVal: v})
			}
			t.Index[slot] = int32(len(t.Keys))
			return
		}
		pos := idx - 1
		if t.Hashes[pos] == h && t.Keys[pos] == k {
			if t.IsInt32 {
				if int64(int32(v)) == v {
					t.IntVals[pos] = int32(v)
				} else {
					t.promoteToVals()
					t.Vals[pos] = Value{Type: TypeInt, IntVal: v}
				}
			} else {
				t.Vals[pos] = Value{Type: TypeInt, IntVal: v}
			}
			return
		}
		slot = (slot + 1) & mask
	}
}

func (t *ObjectTable) AddUniqueInt32(k string, h uint32, v int32) {
	if (len(t.Keys)+1)*3 > len(t.Index)*2 {
		t.growIndex()
	}
	mask := t.Mask
	slot := h & mask
	for t.Index[slot] != 0 {
		slot = (slot + 1) & mask
	}
	t.Keys = append(t.Keys, k)
	t.Hashes = append(t.Hashes, h)
	if t.IsInt32 {
		t.IntVals = append(t.IntVals, v)
	} else {
		t.Vals = append(t.Vals, Value{Type: TypeInt, IntVal: int64(v)})
	}
	t.Index[slot] = int32(len(t.Keys))
}

func (t *ObjectTable) AddUniqueInt(k string, h uint32, v int64) {
	if (len(t.Keys)+1)*3 > len(t.Index)*2 {
		t.growIndex()
	}
	mask := t.Mask
	slot := h & mask
	for t.Index[slot] != 0 {
		slot = (slot + 1) & mask
	}
	t.Keys = append(t.Keys, k)
	t.Hashes = append(t.Hashes, h)
	if t.IsInt32 {
		if int64(int32(v)) == v {
			t.IntVals = append(t.IntVals, int32(v))
		} else {
			t.promoteToVals()
			t.Vals = append(t.Vals, Value{Type: TypeInt, IntVal: v})
		}
	} else {
		t.Vals = append(t.Vals, Value{Type: TypeInt, IntVal: v})
	}
	t.Index[slot] = int32(len(t.Keys))
}

func (t *ObjectTable) Lookup(k string) (Value, bool) {
	if len(t.Keys) == 0 {
		return Value{}, false
	}
	h := hashObjectKey(k)
	mask := t.Mask
	index := t.Index
	hashes := t.Hashes
	keys := t.Keys
	slot := h & mask
	for {
		idx := index[slot]
		if idx == 0 {
			return Value{}, false
		}
		pos := idx - 1
		if hashes[pos] == h && keys[pos] == k {
			if t.IsInt32 {
				return Value{Type: TypeInt, IntVal: int64(t.IntVals[pos])}, true
			}
			return t.Vals[pos], true
		}
		slot = (slot + 1) & mask
	}
}

func ObjectTableSortedKeys(t *ObjectTable) []string {
	keys := make([]string, len(t.Keys))
	copy(keys, t.Keys)
	sort.Strings(keys)
	return keys
}

func (t *ObjectTable) AddUniqueVal(k string, h uint32, v Value) {
	if (len(t.Keys)+1)*3 > len(t.Index)*2 {
		t.growIndex()
	}
	mask := t.Mask
	slot := h & mask
	for t.Index[slot] != 0 {
		slot = (slot + 1) & mask
	}
	t.Keys = append(t.Keys, k)
	t.Hashes = append(t.Hashes, h)
	if t.IsInt32 {
		if v.Type == TypeInt && int64(int32(v.IntVal)) == v.IntVal {
			t.IntVals = append(t.IntVals, int32(v.IntVal))
		} else {
			t.promoteToVals()
			t.Vals = append(t.Vals, v)
		}
	} else {
		t.Vals = append(t.Vals, v)
	}
	t.Index[slot] = int32(len(t.Keys))
}

func (t *ObjectTable) ToMap() map[string]Value {
	out := make(map[string]Value, len(t.Keys))
	if t.IsInt32 {
		for i, k := range t.Keys {
			out[k] = Value{Type: TypeInt, IntVal: int64(t.IntVals[i])}
		}
	} else {
		for i, k := range t.Keys {
			out[k] = t.Vals[i]
		}
	}
	return out
}

func ObjectMap(m map[string]Value) Value {
	if m == nil {
		m = make(map[string]Value)
	}
	ptr := new(map[string]Value)
	*ptr = m
	return Value{Type: TypeObject, UnsafePtr: unsafe.Pointer(ptr)}
}

func AsObjectMap(v Value) map[string]Value {
	if v.Type == TypeObject && v.UnsafePtr != nil {
		return *(*map[string]Value)(v.UnsafePtr)
	}
	if v.Type == TypeObjectTable && v.UnsafePtr != nil {
		return (*ObjectTable)(v.UnsafePtr).ToMap()
	}
	if v.Type == TypeAny && v.UnsafePtr != nil {
		raw := v.PtrVal()
		switch m := raw.(type) {
		case map[string]Value:
			return m
		case map[string]any:
			out := make(map[string]Value, len(m))
			for k, x := range m {
				out[k] = AnyToValue(x)
			}
			return out
		case JSONObject:
			n := m.JSONLength()
			out := make(map[string]Value, n)
			for i := 0; i < n; i++ {
				k, x := m.JSONEntry(i)
				out[k] = AnyToValue(x)
			}
			return out
		}
	}
	if v.Type == TypeRecord || (v.Type >= TypeRecord0 && v.Type <= TypeRecordData) || v.Type == TypeRecord2Int32 {
		return RecordToMap(v)
	}
	return nil
}

func ObjectLookup(m Value, k string) (Value, bool) {
	if m.Type == TypeObjectTable && m.UnsafePtr != nil {
		t := (*ObjectTable)(m.UnsafePtr)
		if len(t.Keys) == 0 {
			return Value{}, false
		}
		h := hashObjectKey(k)
		mask := t.Mask
		index := t.Index
		hashes := t.Hashes
		keys := t.Keys
		slot := h & mask
		for {
			idx := index[slot]
			if idx == 0 {
				return Value{}, false
			}
			pos := idx - 1
			if hashes[pos] == h && keys[pos] == k {
				if t.IsInt32 {
					return Value{Type: TypeInt, IntVal: int64(t.IntVals[pos])}, true
				}
				return t.Vals[pos], true
			}
			slot = (slot + 1) & mask
		}
	}
	return objectLookupSlow(m, k)
}

//go:noinline
func objectLookupSlow(m Value, k string) (Value, bool) {
	if m.Type == TypeObject && m.UnsafePtr != nil {
		val, ok := (*(*map[string]Value)(m.UnsafePtr))[k]
		return val, ok
	}
	if obj, ok := ReadJSONObjectValue(m); ok {
		if raw, found := obj.Lookup(k); found {
			return AnyToValue(raw), true
		}
	}
	return Value{}, false
}

func ObjectSize(m Value) int64 {
	if m.Type == TypeObjectTable && m.UnsafePtr != nil {
		return int64(len((*ObjectTable)(m.UnsafePtr).Keys))
	}
	if m.Type == TypeObject && m.UnsafePtr != nil {
		return int64(len(*(*map[string]Value)(m.UnsafePtr)))
	}
	if obj, ok := ReadJSONObjectValue(m); ok {
		return int64(obj.Length())
	}
	return 0
}

func ObjectCopy(m Value) Value {
	if m.Type == TypeObjectTable && m.UnsafePtr != nil {
		src := (*ObjectTable)(m.UnsafePtr)
		return ObjectMap(src.ToMap())
	}
	src := AsObjectMap(m)
	dst := make(map[string]Value, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return ObjectMap(dst)
}

func ObjectUnion(m1 Value, m2 Value) Value {
	if m1.Type == TypeObjectTable && m2.Type == TypeObjectTable && m1.UnsafePtr != nil && m2.UnsafePtr != nil {
		a := (*ObjectTable)(m1.UnsafePtr)
		b := (*ObjectTable)(m2.UnsafePtr)
		na := len(a.Keys)
		nb := len(b.Keys)
		if na == 0 {
			return m2
		}
		if nb == 0 {
			return m1
		}
		total := na + nb
		idxCap := objectTableCap(total)
		index := make([]int32, idxCap)
		mask := uint32(idxCap - 1)
		keys := make([]string, na, total)
		copy(keys, a.Keys)
		hashes := make([]uint32, na, total)
		copy(hashes, a.Hashes)
		for i, h := range a.Hashes {
			slot := h & mask
			for index[slot] != 0 {
				slot = (slot + 1) & mask
			}
			index[slot] = int32(i + 1)
		}
		if a.IsInt32 && b.IsInt32 {
			intVals := make([]int32, na, total)
			copy(intVals, a.IntVals)
			bKeys := b.Keys
			bVals := b.IntVals
			for i, h := range b.Hashes {
				bk := bKeys[i]
				slot := h & mask
				for {
					idx := index[slot]
					if idx == 0 {
						pos := len(keys)
						keys = append(keys, bk)
						hashes = append(hashes, h)
						intVals = append(intVals, bVals[i])
						index[slot] = int32(pos + 1)
						break
					}
					if hashes[idx-1] == h && keys[idx-1] == bk {
						break
					}
					slot = (slot + 1) & mask
				}
			}
			return ObjectTableVal(&ObjectTable{
				Keys:    keys,
				Hashes:  hashes,
				IntVals: intVals,
				Index:   index,
				Mask:    mask,
				IsInt32: true,
			})
		}
		vals := make([]Value, na, total)
		if a.IsInt32 {
			for i, v := range a.IntVals {
				vals[i] = Value{Type: TypeInt, IntVal: int64(v)}
			}
		} else {
			copy(vals, a.Vals)
		}
		bKeys := b.Keys
		for i, h := range b.Hashes {
			bk := bKeys[i]
			slot := h & mask
			for {
				idx := index[slot]
				if idx == 0 {
					pos := len(keys)
					keys = append(keys, bk)
					hashes = append(hashes, h)
					vals = append(vals, b.valAt(i))
					index[slot] = int32(pos + 1)
					break
				}
				if hashes[idx-1] == h && keys[idx-1] == bk {
					break
				}
				slot = (slot + 1) & mask
			}
		}
		return ObjectTableVal(&ObjectTable{
			Keys:    keys,
			Hashes:  hashes,
			Vals:    vals,
			Index:   index,
			Mask:    mask,
			IsInt32: false,
		})
	}
	a := AsObjectMap(m1)
	b := AsObjectMap(m2)
	capHint := len(a) + len(b)
	dst := make(map[string]Value, capHint)
	for k, v := range b {
		dst[k] = v
	}
	for k, v := range a {
		dst[k] = v
	}
	return ObjectMap(dst)
}

func ObjectSortedKeys(m map[string]Value) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// ---- Fast ASCII-first String/Char helpers ----

func CharCode(c string) int64 {
	if len(c) == 1 && c[0] < 0x80 {
		return int64(c[0])
	}
	return charCodeSlow(c)
}

func ShowIntLength(n int64) int64 {
	var u uint64
	l := int64(1)
	if n < 0 {
		l = 2
		u = uint64(-n)
	} else {
		u = uint64(n)
	}
	for u >= 10000 {
		u /= 10000
		l += 4
	}
	if u >= 100 {
		u /= 100
		l += 2
	}
	if u >= 10 {
		l++
	}
	return l
}

func ShowNumberLength(n float64) int64 {
	if n == 0 {
		return 3
	}
	if math.IsNaN(n) {
		return 3
	}
	if math.IsInf(n, 1) {
		return 8
	}
	if math.IsInf(n, -1) {
		return 9
	}
	absN := math.Abs(n)
	if absN < 1e14 {
		q := absN * 4
		if math.Trunc(q) == q {
			qi := uint64(q)
			whole := qi >> 2
			frac := qi & 3
			l := int64(2)
			if frac == 1 || frac == 3 {
				l = 3
			}
			if n < 0 {
				l++
			}
			if whole < 10 {
				return l + 1
			}
			if whole < 100 {
				return l + 2
			}
			if whole < 1000 {
				return l + 3
			}
			return l + ShowIntLength(int64(whole))
		}
	}
	return showNumberLengthSlow(n, absN)
}

//go:noinline
func showNumberLengthSlow(n, absN float64) int64 {
	var buf [32]byte
	if absN >= 1e21 || absN < 1e-6 {
		b := strconv.AppendFloat(buf[:0], n, 'e', -1, 64)
		expIdx := bytes.IndexByte(b, 'e')
		j := expIdx + 2
		for j < len(b) && b[j] == '0' {
			j++
		}
		return int64(expIdx + 2 + (len(b) - j))
	}
	b := strconv.AppendFloat(buf[:0], n, 'f', -1, 64)
	if bytes.IndexByte(b, '.') < 0 {
		return int64(len(b) + 2)
	}
	return int64(len(b))
}

//go:noinline
func charCodeSlow(c string) int64 {
	if len(c) == 0 {
		return 0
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

func firstNonASCIIPrefix(s string) int {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return i
		}
	}
	return len(s)
}

func stringUnitBoundaryCU(s string, index int64) (int, bool) {
	if index <= 0 {
		return 0, false
	}
	limit := int(index)
	if limit > len(s) {
		limit = len(s)
	}
	ascii := firstNonASCIIPrefix(s[:limit])
	if ascii >= int(index) {
		return int(index), false
	}
	for i, unit := ascii, int64(ascii); i < len(s); {
		if unit == index {
			return i, false
		}
		var r rune
		var size int
		if len(s)-i >= 3 && s[i] == 0xed && s[i+1] >= 0xa0 && s[i+1] <= 0xbf && s[i+2]&0xc0 == 0x80 {
			r, size = rune(s[i]&0x0f)<<12|rune(s[i+1]&0x3f)<<6|rune(s[i+2]&0x3f), 3
		} else {
			r, size = utf8.DecodeRuneInString(s[i:])
		}
		if r > 0xffff {
			if unit+1 == index {
				return i, true
			}
			unit++
		}
		unit++
		i += size
	}
	return len(s), false
}

func StringTakeCU(idx int64, s string) string {
	if idx <= 0 {
		return ""
	}
	if idx <= int64(len(s)) {
		n := int(idx)
		for i := 0; i < n; i++ {
			if s[i] >= 0x80 {
				return stringTakeCUSlow(idx, s)
			}
		}
		return s[:n]
	}
	return stringTakeCUSlow(idx, s)
}

//go:noinline
func stringTakeCUSlow(idx int64, s string) string {
	end, split := stringUnitBoundaryCU(s, idx)
	if end >= len(s) {
		return s
	}
	if !split {
		return s[:end]
	}
	r, _ := utf8.DecodeRuneInString(s[end:])
	hi := uint16(0xD800 + ((r - 0x10000) >> 10))
	return s[:end] + string([]byte{0xed, 0x80 | byte(hi>>6&0x3f), 0x80 | byte(hi&0x3f)})
}

func StringDropCU(idx int64, s string) string {
	if idx <= 0 {
		return s
	}
	if idx <= int64(len(s)) {
		n := int(idx)
		for i := 0; i < n; i++ {
			if s[i] >= 0x80 {
				return stringDropCUSlow(idx, s)
			}
		}
		return s[n:]
	}
	return stringDropCUSlow(idx, s)
}

//go:noinline
func stringDropCUSlow(idx int64, s string) string {
	begin, split := stringUnitBoundaryCU(s, idx)
	if begin >= len(s) {
		return ""
	}
	if !split {
		return s[begin:]
	}
	r, size := utf8.DecodeRuneInString(s[begin:])
	lo := uint16(0xDC00 + ((r - 0x10000) & 0x3FF))
	return string([]byte{0xed, 0x80 | byte(lo>>6&0x3f), 0x80 | byte(lo&0x3f)}) + s[begin+size:]
}

var singleByteStrings = func() [256]string {
	var t [256]string
	for i := 0; i < 256; i++ {
		t[i] = string([]byte{byte(i)})
	}
	return t
}()

// StringBuilder accumulates linear strings in loops using a reusable []byte
// scratch buffer whose WriteString/Reset/String/Finish methods all inline cleanly.
// Reset keeps allocated capacity for subsequent fields; String returns a safe
// copy when the buffer may be reused; Finish transfers ownership with zero copy.
type StringBuilder struct {
	buf []byte
}

func AppendStr(b []byte, s string) []byte {
	return append(b, s...)
}

func AppendGrow[T any](s []T, x T) []T {
	if cap(s) == 0 && unsafe.Sizeof(x) <= 16 {
		s = make([]T, 0, 4)
	}
	return append(s, x)
}

func StringIndex(s, sep string) int {
	return strings.Index(s, sep)
}

func SpanOrBytesToString(src string, lo, hi int, b []byte) string {
	if lo >= 0 {
		return src[lo:hi]
	}
	if lo == -1 || len(b) == 0 {
		return ""
	}
	if len(b) == 1 {
		return singleByteStrings[b[0]]
	}
	return string(b)
}

func SpanOrBytesLen(lo, hi int, b []byte) int {
	if lo >= 0 {
		return hi - lo
	}
	if lo == -1 {
		return 0
	}
	return len(b)
}

func BytesToString(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	if len(b) == 1 {
		return singleByteStrings[b[0]]
	}
	return string(b)
}

func (b *StringBuilder) Len() int {
	return len(b.buf)
}

func (b *StringBuilder) Reset() {
	b.buf = b.buf[:0]
}

func (b *StringBuilder) WriteString(s string) (int, error) {
	b.buf = append(b.buf, s...)
	return len(s), nil
}

func (b *StringBuilder) WriteByte(c byte) error {
	b.buf = append(b.buf, c)
	return nil
}

func (b *StringBuilder) Write(p []byte) (int, error) {
	b.buf = append(b.buf, p...)
	return len(p), nil
}

func (b *StringBuilder) Grow(n int) {
	if n < 0 {
		panic("gopurs_runtime.StringBuilder.Grow: negative count")
	}
	if cap(b.buf)-len(b.buf) < n {
		buf := make([]byte, len(b.buf), 2*cap(b.buf)+n)
		copy(buf, b.buf)
		b.buf = buf
	}
}

func (b *StringBuilder) String() string {
	if len(b.buf) == 0 {
		return ""
	}
	if len(b.buf) == 1 {
		return singleByteStrings[b.buf[0]]
	}
	return string(b.buf)
}

func (b *StringBuilder) Finish() string {
	if len(b.buf) == 0 {
		return ""
	}
	s := unsafe.String(unsafe.SliceData(b.buf), len(b.buf))
	b.buf = nil
	return s
}

func StringSliceCU(start, end int64, s string) string {
	if start >= 0 && end >= 0 {
		if start >= end {
			return ""
		}
		n := int64(len(s))
		if end <= n && (StringIsCachedASCII(s) || isASCIIPrefix(s, int(end))) {
			return s[start:end]
		}
	}
	return stringSliceCUSlow(start, end, s)
}

//go:noinline
func stringSliceCUSlow(start, end int64, s string) string {
	length := int64(CountStringCodeUnits(s))
	if start < 0 {
		start += length
	}
	if end < 0 {
		end += length
	}
	if start < 0 {
		start = 0
	}
	if end < 0 {
		end = 0
	}
	if start > length {
		start = length
	}
	if end > length {
		end = length
	}
	if start >= end {
		return ""
	}
	begin, splitBegin := stringUnitBoundaryCU(s, start)
	finish, splitEnd := stringUnitBoundaryCU(s, end)
	if !splitBegin && !splitEnd {
		return s[begin:finish]
	}
	var b strings.Builder
	if splitBegin {
		r, size := utf8.DecodeRuneInString(s[begin:])
		lo := uint16(0xDC00 + ((r - 0x10000) & 0x3FF))
		b.Write([]byte{0xed, 0x80 | byte(lo>>6&0x3f), 0x80 | byte(lo&0x3f)})
		begin += size
	}
	b.WriteString(s[begin:finish])
	if splitEnd {
		r, _ := utf8.DecodeRuneInString(s[finish:])
		hi := uint16(0xD800 + ((r - 0x10000) >> 10))
		b.Write([]byte{0xed, 0x80 | byte(hi>>6&0x3f), 0x80 | byte(hi&0x3f)})
	}
	return b.String()
}

var lastDocASCII atomic.Pointer[string]
var lastRecentASCII atomic.Pointer[string]

func isASCIIPrefix(s string, limit int) bool {
	if limit <= 0 {
		return true
	}
	p := unsafe.Pointer(unsafe.StringData(s))
	if limit >= 8 {
		end := limit - 8
		for i := 0; i < end; i += 8 {
			if *(*uint64)(unsafe.Add(p, i))&0x8080808080808080 != 0 {
				return false
			}
		}
		return *(*uint64)(unsafe.Add(p, end))&0x8080808080808080 == 0
	}
	for i := 0; i < limit; i++ {
		if *(*byte)(unsafe.Add(p, i)) >= 0x80 {
			return false
		}
	}
	return true
}

// StringIsCachedASCII reports whether s is one of the most recently validated
// pure-ASCII strings (exact backing pointer and length match).
func StringIsCachedASCII(s string) bool {
	if c := lastRecentASCII.Load(); c != nil && len(*c) == len(s) && unsafe.StringData(*c) == unsafe.StringData(s) {
		return true
	}
	if c := lastDocASCII.Load(); c != nil && len(*c) == len(s) && unsafe.StringData(*c) == unsafe.StringData(s) {
		return true
	}
	return false
}

func stringInCachedASCII(s string) bool {
	n := len(s)
	if n == 0 {
		return true
	}
	if n <= 8 {
		var acc byte
		for i := 0; i < n; i++ {
			acc |= s[i]
		}
		return acc < 0x80
	}
	p := uintptr(unsafe.Pointer(unsafe.StringData(s)))
	if c := lastRecentASCII.Load(); c != nil && n <= len(*c) && p-uintptr(unsafe.Pointer(unsafe.StringData(*c))) <= uintptr(len(*c)-n) {
		return true
	}
	if c := lastDocASCII.Load(); c != nil && n <= len(*c) && p-uintptr(unsafe.Pointer(unsafe.StringData(*c))) <= uintptr(len(*c)-n) {
		return true
	}
	return false
}

func cacheASCIIString(s string) {
	n := len(s)
	if n >= 256 && n <= 1<<20 {
		cp := s
		lastDocASCII.Store(&cp)
	} else if n >= 128 && n < 256 {
		cp := s
		lastRecentASCII.Store(&cp)
	}
}

// StringIsASCIIFast reports whether s is pure ASCII (< 0x80) using inline
// <=8-byte scan and O(1) 2-slot substring cache before scanning longer strings.
func StringIsASCIIFast(s string) bool {
	if stringInCachedASCII(s) {
		return true
	}
	if len(s) < 128 {
		return isASCIIPrefix(s, len(s))
	}
	return StringIsASCIISlow(s)
}

// StringIsASCII reports whether s is pure ASCII (< 0x80).
// Checks the 2-slot ASCII cache first and scans/caches on miss.
func StringIsASCII(s string) bool {
	if stringInCachedASCII(s) {
		return true
	}
	return StringIsASCIISlow(s)
}

//go:noinline
func StringIsASCIISlow(s string) bool {
	if stringInCachedASCII(s) {
		return true
	}
	if !isASCIIPrefix(s, len(s)) {
		return false
	}
	cacheASCIIString(s)
	return true
}

func StringCharAtCU(idx int64, s string) (string, bool) {
	if uint64(idx) >= uint64(len(s)) {
		return "", false
	}
	n := int(idx)
	if n == 0 && s[0] < 0x80 {
		return s[:1], true
	}
	if stringInCachedASCII(s) {
		return s[n : n+1], true
	}
	return stringCharAtCUCacheMiss(n, s)
}

//go:noinline
func stringCharAtCUCacheMiss(n int, s string) (string, bool) {
	if n > 0 && len(s) >= 32 && len(s) <= 1<<20 && isASCIIPrefix(s, len(s)) {
		cacheASCIIString(s)
		return s[n : n+1], true
	}
	if isASCIIPrefix(s, n+1) {
		return s[n : n+1], true
	}
	return stringCharAtCUSlow(int64(n), s)
}

//go:noinline
func stringCharAtCUSlow(idx int64, s string) (string, bool) {
	offset, split := stringUnitBoundaryCU(s, idx)
	if offset >= len(s) {
		return "", false
	}
	var r rune
	var size int
	if len(s)-offset >= 3 && s[offset] == 0xed && s[offset+1] >= 0xa0 && s[offset+1] <= 0xbf && s[offset+2]&0xc0 == 0x80 {
		r, size = rune(s[offset]&0x0f)<<12|rune(s[offset+1]&0x3f)<<6|rune(s[offset+2]&0x3f), 3
	} else {
		r, size = utf8.DecodeRuneInString(s[offset:])
	}
	if r > 0xffff {
		u := r - 0x10000
		if split {
			lo := uint16(0xDC00 + (u & 0x3FF))
			return string([]byte{0xed, 0x80 | byte(lo>>6&0x3f), 0x80 | byte(lo&0x3f)}), true
		}
		hi := uint16(0xD800 + (u >> 10))
		return string([]byte{0xed, 0x80 | byte(hi>>6&0x3f), 0x80 | byte(hi&0x3f)}), true
	}
	return s[offset : offset+size], true
}

func StringUnconsCU(s string) (string, string, bool) {
	if len(s) == 0 {
		return "", "", false
	}
	if s[0] < 0x80 {
		return s[:1], s[1:], true
	}
	return stringUnconsCUSlow(s)
}

//go:noinline
func stringUnconsCUSlow(s string) (string, string, bool) {
	if len(s) >= 3 && s[0] == 0xed && s[1] >= 0xa0 && s[1] <= 0xbf && s[2]&0xc0 == 0x80 {
		return s[:3], s[3:], true
	}
	r, size := utf8.DecodeRuneInString(s)
	if r > 0xffff {
		u := r - 0x10000
		hi := uint16(0xD800 + (u >> 10))
		lo := uint16(0xDC00 + (u & 0x3FF))
		hStr := string([]byte{0xed, 0x80 | byte(hi>>6&0x3f), 0x80 | byte(hi&0x3f)})
		lStr := string([]byte{0xed, 0x80 | byte(lo>>6&0x3f), 0x80 | byte(lo&0x3f)})
		return hStr, lStr + s[size:], true
	}
	return s[:size], s[size:], true
}

// showASCIIWeight maps each byte to its code-point sum contribution under
// Data.Show.showStringImpl, or -1 for control/non-ASCII bytes that require
// strconv.Quote fallback.
var showASCIIWeight = func() [256]int16 {
	var t [256]int16
	for i := range t {
		t[i] = -1
	}
	for c := 0x20; c < 0x7f; c++ {
		t[c] = int16(c)
	}
	t['"'] = '\\' + '"'
	t['\\'] = '\\' + '\\'
	t['\n'] = '\\' + 'n'
	t['\r'] = '\\' + 'r'
	t['\t'] = '\\' + 't'
	return t
}()

// SumShowStringASCII returns the exact sum of Unicode code points of
// Data.Show.showStringImpl(s) for strings whose bytes all use the ASCII/standard
// escape fast path (\n, \r, \t, \\, \"). Returns (0, false) otherwise.
func SumShowStringASCII(s string) (int64, bool) {
	var s0, s1, s2, s3 int64
	s0 = '"' + '"'
	i := 0
	n := len(s)
	for ; i <= n-4; i += 4 {
		w0 := showASCIIWeight[s[i]]
		w1 := showASCIIWeight[s[i+1]]
		w2 := showASCIIWeight[s[i+2]]
		w3 := showASCIIWeight[s[i+3]]
		if (w0 | w1 | w2 | w3) < 0 {
			return 0, false
		}
		s0 += int64(w0)
		s1 += int64(w1)
		s2 += int64(w2)
		s3 += int64(w3)
	}
	sum := (s0 + s1) + (s2 + s3)
	for ; i < n; i++ {
		w := showASCIIWeight[s[i]]
		if w < 0 {
			return 0, false
		}
		sum += int64(w)
	}
	return sum, true
}

// Fail panics with msg out-of-line so pattern-match failure branches do not
// inflate callers' Go inline budgets with closure literals.
//
//go:noinline
func Fail[T any](msg string) T {
	panic(msg)
}

// WholeMatcher is implemented by native regex handles to return whole-match
// text without boxing arguments or allocating intermediate record/array values.
type WholeMatcher interface {
	MatchWhole(s string) (string, bool)
}

func RegexMatchWhole(re Value, s string) (string, bool, bool) {
	if re.Type == TypeAny && re.UnsafePtr != nil {
		if m, ok := (*(*any)(re.UnsafePtr)).(WholeMatcher); ok {
			t, matched := m.MatchWhole(s)
			return t, matched, true
		}
	}
	return "", false, false
}

// RegexReplacer is implemented by native regex handles to replace without
// boxing strings or indirect curried calls.
type RegexReplacer interface {
	ReplaceFast(replacement, s string) string
}

func RegexReplace(re Value, replacement, s string) (string, bool) {
	if re.Type == TypeAny && re.UnsafePtr != nil {
		if m, ok := (*(*any)(re.UnsafePtr)).(RegexReplacer); ok {
			return m.ReplaceFast(replacement, s), true
		}
	}
	return "", false
}

// RegexTester is implemented by native regex handles to test match existence
// without boxing strings or indirect curried calls.
type RegexTester interface {
	TestFast(s string) bool
}

func RegexTest(re Value, s string) (bool, bool) {
	if re.Type == TypeAny && re.UnsafePtr != nil {
		if m, ok := (*(*any)(re.UnsafePtr)).(RegexTester); ok {
			return m.TestFast(s), true
		}
	}
	return false, false
}

// RegexSpanReplacer is implemented by native regex handles to replace matches
// via a callback receiving the source string and submatch byte spans without
// bridging through []any or func(any) any.
type RegexSpanReplacer interface {
	ReplaceBySpan(s string, cb func(s string, spans []int) string) (string, bool)
}

func RegexReplaceBySpan(re Value, cb func(s string, spans []int) string, s string) (string, bool) {
	if re.Type == TypeAny && re.UnsafePtr != nil {
		if m, ok := (*(*any)(re.UnsafePtr)).(RegexSpanReplacer); ok {
			return m.ReplaceBySpan(s, cb)
		}
	}
	return "", false
}

var latin1CharStrings = func() [256]string {
	var t [256]string
	for i := 0; i < 128; i++ {
		t[i] = string([]byte{byte(i)})
	}
	for i := 128; i < 256; i++ {
		t[i] = string([]byte{0xc0 | byte(i>>6), 0x80 | byte(i&0x3f)})
	}
	return t
}()

var latin1CharValues = func() [256]Value {
	var t [256]Value
	for i := 0; i < 256; i++ {
		t[i] = StrWithCodeUnits(latin1CharStrings[i], 1)
	}
	return t
}()

// FromCharCode converts a UTF-16 code unit (0..65535) to a canonical UTF-8 /
// WTF-8 single-code-unit string matching JS String.fromCharCode.
func FromCharCode(c int64) string {
	u := uint16(c)
	if u < 256 {
		return latin1CharStrings[u]
	}
	if u < 0x800 {
		return string([]byte{0xc0 | byte(u>>6), 0x80 | byte(u&0x3f)})
	}
	return string([]byte{0xe0 | byte(u>>12), 0x80 | byte((u>>6)&0x3f), 0x80 | byte(u&0x3f)})
}

//go:noinline
func charToEnumValueSlow(n int64) (Value, bool) {
	if uint64(n) <= 65535 {
		return StrWithCodeUnits(FromCharCode(n), 1), true
	}
	return Value{}, false
}

// CharToEnumValue implements Data.Enum.charToEnum directly without sync.Once
// bounds lookups or UTF-16 length scanning.
func CharToEnumValue(n int64) (Value, bool) {
	if uint64(n) < 256 {
		return latin1CharValues[n], true
	}
	return charToEnumValueSlow(n)
}

// DecodeCodeUnit decodes the next UTF-8/WTF-8 sequence in s into one (BMP or
// isolated surrogate) or two (supplementary plane surrogate pair) 1-code-unit
// strings, returning (c1, c2, byteLen, hasSecond).
func DecodeCodeUnit(s string) (string, string, int, bool) {
	if len(s) >= 3 && s[0] == 0xed && s[1] >= 0xa0 && s[1] <= 0xbf && s[2]&0xc0 == 0x80 {
		return s[:3], "", 3, false
	}
	r, size := utf8.DecodeRuneInString(s)
	if r > 0xffff {
		u := r - 0x10000
		hi := uint16(0xd800 + (u >> 10))
		lo := uint16(0xdc00 + (u & 0x3ff))
		return FromCharCode(int64(hi)), FromCharCode(int64(lo)), size, true
	}
	return s[:size], "", size, false
}

// DecodeCodeUnitInt decodes the next UTF-8/WTF-8 sequence in s into one (BMP or
// isolated surrogate) or two (supplementary plane surrogate pair) UTF-16 code
// unit integers, returning (u1, u2, byteLen, hasSecond) with zero allocations.
func DecodeCodeUnitInt(s string) (int64, int64, int, bool) {
	if len(s) >= 2 && s[0] >= 0xc2 && s[0] <= 0xdf && s[1]&0xc0 == 0x80 {
		return int64(s[0]&0x1f)<<6 | int64(s[1]&0x3f), 0, 2, false
	}
	return decodeCodeUnitIntSlow(s)
}

//go:noinline
func decodeCodeUnitIntSlow(s string) (int64, int64, int, bool) {
	if len(s) >= 3 && s[0] == 0xed && s[1] >= 0xa0 && s[1] <= 0xbf && s[2]&0xc0 == 0x80 {
		r := int64(s[0]&0x0f)<<12 | int64(s[1]&0x3f)<<6 | int64(s[2]&0x3f)
		return r, 0, 3, false
	}
	r, size := utf8.DecodeRuneInString(s)
	if r > 0xffff {
		u := r - 0x10000
		return int64(0xd800 + (u >> 10)), int64(0xdc00 + (u & 0x3ff)), size, true
	}
	return int64(r), 0, size, false
}

// HasIsolatedSurrogateWTF8 reports whether s contains a 3-byte WTF-8 encoded
// UTF-16 surrogate (0xD800..0xDFFF).
func HasIsolatedSurrogateWTF8(s string) bool {
	for i := 0; i+2 < len(s); i++ {
		if s[i] == 0xed && s[i+1] >= 0xa0 && s[i+1] <= 0xbf && s[i+2]&0xc0 == 0x80 {
			return true
		}
	}
	return false
}

// JoinCodeUnitSurrogates combines any adjacent high+low WTF-8 surrogates into
// canonical 4-byte UTF-8, preserving exact Data.String.CodeUnits.fromCharArray semantics.
func JoinCodeUnitSurrogates(s string) string {
	var units []uint16
	for i := 0; i < len(s); {
		if s[i] < 0x80 {
			units = append(units, uint16(s[i]))
			i++
			continue
		}
		if i+2 < len(s) && s[i] == 0xed && s[i+1] >= 0xa0 && s[i+1] <= 0xbf && s[i+2]&0xc0 == 0x80 {
			r := uint16(rune(s[i]&0x0f)<<12 | rune(s[i+1]&0x3f)<<6 | rune(s[i+2]&0x3f))
			units = append(units, r)
			i += 3
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r > 0xffff {
			u := r - 0x10000
			units = append(units, uint16(0xd800+(u>>10)), uint16(0xdc00+(u&0x3ff)))
		} else {
			units = append(units, uint16(r))
		}
		i += size
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(units); i++ {
		c := units[i]
		if c >= 0xd800 && c <= 0xdbff && i+1 < len(units) && units[i+1] >= 0xdc00 && units[i+1] <= 0xdfff {
			r := 0x10000 + ((rune(c) - 0xd800) << 10) + (rune(units[i+1]) - 0xdc00)
			b.WriteRune(r)
			i++
		} else {
			b.WriteString(FromCharCode(int64(c)))
		}
	}
	return b.String()
}

// StringSplitLength computes len(strings.Split(s, sep)) without allocating the
// intermediate []string slice.
func StringSplitLength(sep, s string) int64 {
	if len(sep) == 0 {
		return int64(utf8.RuneCountInString(s))
	}
	return int64(strings.Count(s, sep) + 1)
}

// StringTakeCPFast returns the first n code points of s without allocating a
// clone when the prefix is well-formed UTF-8 and does not pin a huge backing buffer.
func StringTakeCPFast(n int64, s string) (string, bool) {
	if n <= 0 || len(s) == 0 {
		return "", true
	}
	if n <= int64(len(s)) {
		k := int(n)
		ascii := true
		for i := 0; i < k; i++ {
			if s[i] >= 0x80 {
				ascii = false
				break
			}
		}
		if ascii {
			if len(s) > 256 && k*4 < len(s) {
				return strings.Clone(s[:k]), true
			}
			return s[:k], true
		}
	}
	offset := 0
	for rem := n; rem > 0 && offset < len(s); rem-- {
		if s[offset] < 0x80 {
			offset++
			continue
		}
		r, sz := utf8.DecodeRuneInString(s[offset:])
		if (r == utf8.RuneError && sz == 1) || (r >= 0xD800 && r <= 0xDFFF) {
			return "", false
		}
		offset += sz
	}
	if offset == len(s) {
		return s, true
	}
	if len(s) > 256 && offset*4 < len(s) {
		return strings.Clone(s[:offset]), true
	}
	return s[:offset], true
}

func StringCountPrefixAndDropCU(p func(string) bool, str string, base int64) struct {
	V0 int64
	V1 string
} {
	c := StringCountPrefixCU(p, str)
	return struct {
		V0 int64
		V1 string
	}{base + c, StringDropCU(c, str)}
}

func StringCountPrefixCU(p func(string) bool, str string) int64 {
	count := int64(0)
	for i := 0; i < len(str); {
		if str[i] < 0x80 {
			if !p(str[i : i+1]) {
				return count
			}
			count++
			i++
			continue
		}
		var r rune
		var size int
		if len(str)-i >= 3 && str[i] == 0xed && str[i+1] >= 0xa0 && str[i+1] <= 0xbf && str[i+2]&0xc0 == 0x80 {
			r, size = rune(str[i]&0x0f)<<12|rune(str[i+1]&0x3f)<<6|rune(str[i+2]&0x3f), 3
		} else {
			r, size = utf8.DecodeRuneInString(str[i:])
		}
		if r > 0xffff {
			u := r - 0x10000
			hi := uint16(0xD800 + (u >> 10))
			lo := uint16(0xDC00 + (u & 0x3FF))
			if !p(string([]byte{0xed, 0x80 | byte(hi>>6&0x3f), 0x80 | byte(hi&0x3f)})) {
				return count
			}
			count++
			if !p(string([]byte{0xed, 0x80 | byte(lo>>6&0x3f), 0x80 | byte(lo&0x3f)})) {
				return count
			}
		} else if !p(str[i : i+size]) {
			return count
		}
		count++
		i += size
	}
	return count
}


// ============================================================================
// Persistent Ordered Map (B-Tree with Inline Arrays & Transient COW Ownership)
// ============================================================================

const (
	ordMaxItems = 11
	ordMinItems = 5
	ordSplitMid = (ordMaxItems + 1) / 2 // 6: left=6, promoted=1, right=5
)

var ordMapTxSeq atomic.Uint64

func nextOrdMapTx() uint64 {
	return ordMapTxSeq.Add(1)
}

type ordIntNode struct {
	keys     [ordMaxItems + 1]int64
	vals     [ordMaxItems + 1]Value
	children [ordMaxItems + 2]*ordIntNode
	owner    uint64
	n        uint8
	leaf     bool
}

type OrdMapItem struct {
	Key Value
	Val Value
}

type ordValNode struct {
	items    [ordMaxItems + 1]OrdMapItem
	children [ordMaxItems + 2]*ordValNode
	owner    uint64
	n        uint8
	leaf     bool
}

type ordIntFlat struct {
	bits  []uint64 // non-nil when dense 64-aligned bitset (setOnly)
	keys  []int64  // non-nil when sorted flat int slice
	vals  []Value  // nil when setOnly
	base  int64
	dense bool // true iff keys != nil && keys[i] == base+int64(i) for all i
}

// ordStrHash32_4to8 hashes 4..8 byte buffers inline (leaf, Go inline cost < 80).
func ordStrHash32_4to8(b []byte) uint32 {
	n := len(b)
	w := uint64(binary.LittleEndian.Uint32(b)) | uint64(binary.LittleEndian.Uint32(b[n-4:]))<<32
	h := ((uint64(0x9e3779b97f4a7c15) ^ uint64(n)) ^ w) * 0x9e3779b185ebca87
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	if r := uint32(h ^ (h >> 33)); r != 0 {
		return r
	}
	return 1
}

// ordStrHash32_1to3 hashes 1..3 byte buffers inline (leaf, Go inline cost < 80).
func ordStrHash32_1to3(b []byte) uint32 {
	n := len(b)
	w := uint64(b[0]) | uint64(b[n>>1])<<8 | uint64(b[n-1])<<16
	h := ((uint64(0x9e3779b97f4a7c15) ^ uint64(n)) ^ w) * 0x9e3779b185ebca87
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	if r := uint32(h ^ (h >> 33)); r != 0 {
		return r
	}
	return 1
}

const ordStrHash32Empty uint32 = 0x3702a9e6 // ordStrHash32("")

// ordStrEq4to8 compares a string against a 4..8 byte buffer inline without
// calling runtime.memequal (checkptr/race-clean via binary.LittleEndian).
func ordStrEq4to8(a string, b []byte) bool {
	n := len(b)
	if len(a) != n {
		return false
	}
	ba := unsafe.Slice(unsafe.StringData(a), n)
	return binary.LittleEndian.Uint32(ba) == binary.LittleEndian.Uint32(b) &&
		binary.LittleEndian.Uint32(ba[n-4:]) == binary.LittleEndian.Uint32(b[n-4:])
}

// ordStrEq1to3 compares a string against a 1..3 byte buffer inline.
func ordStrEq1to3(a string, b []byte) bool {
	n := len(b)
	if len(a) != n {
		return false
	}
	return a[0] == b[0] && a[n>>1] == b[n>>1] && a[n-1] == b[n-1]
}

//go:noinline
func ordStrHash32Long(s string) uint32 {
	n := len(s)
	h := uint64(0x9e3779b97f4a7c15) ^ uint64(n)
	b := unsafe.Slice(unsafe.StringData(s), n)
	i := 0
	for ; i+8 <= n; i += 8 {
		h = (h ^ binary.LittleEndian.Uint64(b[i:])) * 0x9e3779b185ebca87
	}
	if i < n {
		h = (h ^ binary.LittleEndian.Uint64(b[n-8:])) * 0x9e3779b185ebca87
	}
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	h ^= h >> 33
	r := uint32(h)
	if r == 0 {
		return 1
	}
	return r
}

func ordStrHash32(s string) uint32 {
	n := len(s)
	if n >= 4 && n <= 8 {
		return ordStrHash32_4to8(unsafe.Slice(unsafe.StringData(s), n))
	}
	if n > 0 && n < 4 {
		return ordStrHash32_1to3(unsafe.Slice(unsafe.StringData(s), n))
	}
	if n == 0 {
		return ordStrHash32Empty
	}
	return ordStrHash32Long(s)
}

func ordStrPrefix8(s string) uint64 {
	n := len(s)
	if n == 0 {
		return 0
	}
	b := unsafe.Slice(unsafe.StringData(s), n)
	if n >= 8 {
		return binary.BigEndian.Uint64(b)
	}
	if n >= 4 {
		p := uint64(binary.BigEndian.Uint32(b)) << 32
		if n >= 6 {
			p |= uint64(binary.BigEndian.Uint16(b[4:])) << 16
			if n == 7 {
				p |= uint64(b[6]) << 8
			}
		} else if n == 5 {
			p |= uint64(b[4]) << 24
		}
		return p
	}
	var p uint64
	for i := 0; i < n; i++ {
		p |= uint64(b[i]) << uint(56-i*8)
	}
	return p
}

func ordTupleISHash32(k0 int64, k1 string) uint32 {
	h := uint64(k0)*0x9e3779b97f4a7c15 ^ uint64(ordStrHash32(k1))*0x100000001b3
	h ^= h >> 33
	r := uint32(h)
	if r == 0 {
		r = 1
	}
	return r
}

func ordPow2Slots(capHint int) int {
	sz := 16
	target := capHint * 2
	for sz < target {
		sz <<= 1
	}
	return sz
}

// Compact AoS Open-Addressed IndexMap for String keys (immutable once published;
// entries[i].hash == 0 marks a deleted tombstone). Each slot packs
// (uint64(hash)<<32 | uint64(entryIdx+1)) so hash mismatches avoid touching
// entries, while hits read key and val in a single cache line.
// Lazy sortedIdx is race-safe via sync.Once.
type ordStrEntry struct {
	hash uint32
	key  string
	val  Value
}

type ordStrOAMap struct {
	entries []ordStrEntry
	slots   []uint64 // 0 = empty, else (uint64(hash)<<32 | uint64(idx+1))
	mask    uint32
	size    int
	sorted  atomic.Pointer[[]uint32]
}

func newOrdStrOAMap(capHint int) *ordStrOAMap {
	if capHint < 4 {
		capHint = 4
	}
	sz := ordPow2Slots(capHint)
	return &ordStrOAMap{
		entries: make([]ordStrEntry, 0, capHint),
		slots:   make([]uint64, sz),
		mask:    uint32(sz - 1),
	}
}

func ordStrBuildFromEntries(entries []ordStrEntry) *ordStrOAMap {
	sz := ordPow2Slots(len(entries))
	slots := make([]uint64, sz)
	mask := uint32(sz - 1)
	for i := range entries {
		h := entries[i].hash
		idx := h & mask
		for slots[idx] != 0 {
			idx = (idx + 1) & mask
		}
		slots[idx] = uint64(h)<<32 | uint64(i+1)
	}
	return &ordStrOAMap{
		entries: entries,
		slots:   slots,
		mask:    mask,
		size:    len(entries),
	}
}

func (m *ordStrOAMap) clone() *ordStrOAMap {
	if m.slots == nil {
		return ordStrBuildFromEntries(append([]ordStrEntry(nil), m.entries...))
	}
	return &ordStrOAMap{
		entries: append([]ordStrEntry(nil), m.entries...),
		slots:   append([]uint64(nil), m.slots...),
		mask:    m.mask,
		size:    m.size,
	}
}

func (m *ordStrOAMap) cloneForOwned() *ordStrOAMap {
	if m.slots == nil {
		capEnt := 16
		if len(m.entries) > capEnt {
			capEnt = len(m.entries)
		}
		entries := make([]ordStrEntry, len(m.entries), capEnt)
		copy(entries, m.entries)
		sz := ordPow2Slots(capEnt)
		slots := make([]uint64, sz)
		mask := uint32(sz - 1)
		for i := range entries {
			h := entries[i].hash
			idx := h & mask
			for slots[idx] != 0 {
				idx = (idx + 1) & mask
			}
			slots[idx] = uint64(h)<<32 | uint64(i+1)
		}
		return &ordStrOAMap{
			entries: entries,
			slots:   slots,
			mask:    mask,
			size:    len(entries),
		}
	}
	entries := make([]ordStrEntry, len(m.entries), cap(m.entries))
	copy(entries, m.entries)
	slots := make([]uint64, len(m.slots))
	copy(slots, m.slots)
	return &ordStrOAMap{
		entries: entries,
		slots:   slots,
		mask:    m.mask,
		size:    m.size,
	}
}

func (m *ordStrOAMap) grow() {
	nsz := len(m.slots)
	if m.size*2 >= nsz {
		nsz <<= 1
		if nsz < 16 {
			nsz = 16
		}
	}
	// Compact tombstones and grow entries capacity in lockstep with slots
	// so append does not trigger extra intermediate slice reallocations.
	wantCap := nsz >> 1
	if wantCap < m.size+8 {
		wantCap = m.size + 8
	}
	if m.size < len(m.entries) {
		ne := make([]ordStrEntry, 0, wantCap)
		for i := range m.entries {
			if m.entries[i].hash != 0 {
				ne = append(ne, m.entries[i])
			}
		}
		m.entries = ne
	} else if cap(m.entries) < wantCap {
		ne := make([]ordStrEntry, len(m.entries), wantCap)
		copy(ne, m.entries)
		m.entries = ne
	}
	slots := make([]uint64, nsz)
	mask := uint32(nsz - 1)
	for i := range m.entries {
		h := m.entries[i].hash
		idx := h & mask
		for slots[idx] != 0 {
			idx = (idx + 1) & mask
		}
		slots[idx] = uint64(h)<<32 | uint64(i+1)
	}
	m.slots = slots
	m.mask = mask
}

func (m *ordStrOAMap) lookup(k string) (Value, bool) {
	if m.slots == nil {
		for i := range m.entries {
			if m.entries[i].hash != 0 && m.entries[i].key == k {
				return m.entries[i].val, true
			}
		}
		return Value{}, false
	}
	n := len(k)
	var h uint32
	if n >= 4 && n <= 8 {
		kb := unsafe.Slice(unsafe.StringData(k), n)
		h = ordStrHash32_4to8(kb)
		htag := uint64(h) << 32
		slots := m.slots
		mask := m.mask
		entries := m.entries
		idx := h & mask
		for {
			sl := slots[idx]
			if sl == 0 {
				return Value{}, false
			}
			if (sl & 0xffffffff00000000) == htag {
				e := &entries[uint32(sl)-1]
				if ordStrEq4to8(e.key, kb) {
					return e.val, true
				}
			}
			idx = (idx + 1) & mask
		}
	}
	h = ordStrHash32(k)
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	entries := m.entries
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			return Value{}, false
		}
		if (sl & 0xffffffff00000000) == htag {
			e := &entries[uint32(sl)-1]
			if e.key == k {
				return e.val, true
			}
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrOAMap) putRaw(k string, v Value, h uint32) {
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	entries := m.entries
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			if len(entries)*2 >= len(slots) {
				m.grow()
				slots = m.slots
				mask = m.mask
				entries = m.entries
				idx = h & mask
				for slots[idx] != 0 {
					idx = (idx + 1) & mask
				}
			}
			m.entries = append(entries, ordStrEntry{hash: h, key: k, val: v})
			slots[idx] = htag | uint64(len(m.entries))
			m.size++
			return
		}
		if (sl & 0xffffffff00000000) == htag {
			e := &entries[uint32(sl)-1]
			if e.key == k {
				if e.val.UnsafePtr == nil && v.UnsafePtr == nil {
					e.val.Type = v.Type
					e.val.IntVal = v.IntVal
				} else {
					e.val = v
				}
				return
			}
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrOAMap) putIfAbsent(k string, v Value) bool {
	if m.slots == nil {
		m.grow()
	}
	n := len(k)
	var h uint32
	if n >= 4 && n <= 8 {
		kb := unsafe.Slice(unsafe.StringData(k), n)
		h = ordStrHash32_4to8(kb)
		htag := uint64(h) << 32
		slots := m.slots
		mask := m.mask
		entries := m.entries
		idx := h & mask
		for {
			sl := slots[idx]
			if sl == 0 {
				if len(entries)*2 >= len(slots) {
					m.grow()
					slots = m.slots
					mask = m.mask
					entries = m.entries
					idx = h & mask
					for slots[idx] != 0 {
						idx = (idx + 1) & mask
					}
				}
				m.entries = append(entries, ordStrEntry{hash: h, key: k, val: v})
				slots[idx] = htag | uint64(len(m.entries))
				m.size++
				return true
			}
			if (sl & 0xffffffff00000000) == htag {
				if ordStrEq4to8(entries[uint32(sl)-1].key, kb) {
					return false
				}
			}
			idx = (idx + 1) & mask
		}
	}
	h = ordStrHash32(k)
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	entries := m.entries
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			if len(entries)*2 >= len(slots) {
				m.grow()
				slots = m.slots
				mask = m.mask
				entries = m.entries
				idx = h & mask
				for slots[idx] != 0 {
					idx = (idx + 1) & mask
				}
			}
			m.entries = append(entries, ordStrEntry{hash: h, key: k, val: v})
			slots[idx] = htag | uint64(len(m.entries))
			m.size++
			return true
		}
		if (sl & 0xffffffff00000000) == htag {
			if entries[uint32(sl)-1].key == k {
				return false
			}
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrOAMap) putCombine(k string, v Value, h uint32, combine func(Value, Value) Value, newFirst bool) {
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	entries := m.entries
	kn := len(k)
	kp := unsafe.StringData(k)
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			if len(entries)*2 >= len(slots) {
				m.grow()
				slots = m.slots
				mask = m.mask
				entries = m.entries
				idx = h & mask
				for slots[idx] != 0 {
					idx = (idx + 1) & mask
				}
			}
			m.entries = append(entries, ordStrEntry{hash: h, key: k, val: v})
			slots[idx] = htag | uint64(len(m.entries))
			m.size++
			return
		}
		if (sl & 0xffffffff00000000) == htag {
			e := &entries[uint32(sl)-1]
			ek := e.key
			eq := len(ek) == kn
			if eq && kn > 0 {
				ep := unsafe.StringData(ek)
				if ep != kp {
					if kn <= 8 {
						if kn >= 4 {
							p1, p2 := unsafe.Pointer(ep), unsafe.Pointer(kp)
							off := uintptr(kn - 4)
							eq = *(*uint32)(p1) == *(*uint32)(p2) &&
								*(*uint32)(unsafe.Add(p1, off)) == *(*uint32)(unsafe.Add(p2, off))
						} else {
							ba := unsafe.Slice(ep, kn)
							bb := unsafe.Slice(kp, kn)
							eq = ba[0] == bb[0] && ba[kn>>1] == bb[kn>>1] && ba[kn-1] == bb[kn-1]
						}
					} else {
						eq = ek == k
					}
				}
			}
			if eq {
				var nv Value
				if combine == nil {
					if !newFirst {
						return
					}
					nv = v
				} else if newFirst {
					nv = combine(v, e.val)
				} else {
					nv = combine(e.val, v)
				}
				if e.val.UnsafePtr == nil && nv.UnsafePtr == nil {
					e.val.Type = nv.Type
					e.val.IntVal = nv.IntVal
				} else {
					e.val = nv
				}
				return
			}
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrOAMap) putCombineIntAdd(k string, v Value, h uint32) {
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	entries := m.entries
	kn := len(k)
	kp := unsafe.StringData(k)
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			if len(entries)*2 >= len(slots) {
				m.grow()
				slots = m.slots
				mask = m.mask
				entries = m.entries
				idx = h & mask
				for slots[idx] != 0 {
					idx = (idx + 1) & mask
				}
			}
			m.entries = append(entries, ordStrEntry{hash: h, key: k, val: v})
			slots[idx] = htag | uint64(len(m.entries))
			m.size++
			return
		}
		if (sl & 0xffffffff00000000) == htag {
			e := &entries[uint32(sl)-1]
			ek := e.key
			eq := len(ek) == kn
			if eq && kn > 0 {
				ep := unsafe.StringData(ek)
				if ep != kp {
					if kn <= 8 {
						if kn >= 4 {
							p1, p2 := unsafe.Pointer(ep), unsafe.Pointer(kp)
							off := uintptr(kn - 4)
							eq = *(*uint32)(p1) == *(*uint32)(p2) &&
								*(*uint32)(unsafe.Add(p1, off)) == *(*uint32)(unsafe.Add(p2, off))
						} else {
							ba := unsafe.Slice(ep, kn)
							bb := unsafe.Slice(kp, kn)
							eq = ba[0] == bb[0] && ba[kn>>1] == bb[kn>>1] && ba[kn-1] == bb[kn-1]
						}
					} else {
						eq = ek == k
					}
				}
			}
			if eq {
				e.val.Type = TypeInt
				e.val.IntVal = int64(int32(e.val.IntVal + v.IntVal))
				e.val.UnsafePtr = nil
				return
			}
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrOAMap) deleteKey(k string) bool {
	if m.size == 0 {
		return false
	}
	h := ordStrHash32(k)
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	entries := m.entries
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			return false
		}
		if (sl & 0xffffffff00000000) == htag {
			e := &entries[uint32(sl)-1]
			if e.key == k {
				e.hash = 0
				e.val = Value{}
				slots[idx] = uint64(uint32(sl)) // clear high hash tag so deleted slot never matches htag
				m.size--
				return true
			}
		}
		idx = (idx + 1) & mask
	}
}

type ordStrPKey struct {
	p uint64
	i uint32
}

func ordStrSortPKeys(pks []ordStrPKey, entries []ordStrEntry, depth int) {
	for len(pks) > 16 {
		if depth <= 0 {
			slices.SortFunc(pks, func(a, b ordStrPKey) int {
				if a.p < b.p {
					return -1
				}
				if a.p > b.p {
					return 1
				}
				ka, kb := entries[a.i].key, entries[b.i].key
				if ka < kb {
					return -1
				}
				if ka > kb {
					return 1
				}
				return 0
			})
			return
		}
		depth--
		mid := len(pks) >> 1
		last := len(pks) - 1
		if pks[mid].p < pks[0].p {
			pks[0], pks[mid] = pks[mid], pks[0]
		}
		if pks[last].p < pks[0].p {
			pks[0], pks[last] = pks[last], pks[0]
		}
		if pks[last].p < pks[mid].p {
			pks[mid], pks[last] = pks[last], pks[mid]
		}
		piv := pks[mid]
		pivKey := entries[piv.i].key
		i, j := 0, last
		for {
			for pks[i].p < piv.p || (pks[i].p == piv.p && entries[pks[i].i].key < pivKey) {
				i++
			}
			for piv.p < pks[j].p || (piv.p == pks[j].p && pivKey < entries[pks[j].i].key) {
				j--
			}
			if i >= j {
				break
			}
			pks[i], pks[j] = pks[j], pks[i]
			i++
			j--
		}
		left := pks[:j+1]
		right := pks[j+1:]
		if len(left) < len(right) {
			ordStrSortPKeys(left, entries, depth)
			pks = right
		} else {
			ordStrSortPKeys(right, entries, depth)
			pks = left
		}
	}
	for i := 1; i < len(pks); i++ {
		cur := pks[i]
		j := i - 1
		for j >= 0 && (cur.p < pks[j].p || (cur.p == pks[j].p && entries[cur.i].key < entries[pks[j].i].key)) {
			pks[j+1] = pks[j]
			j--
		}
		pks[j+1] = cur
	}
}

func (m *ordStrOAMap) ensureSorted() []uint32 {
	if p := m.sorted.Load(); p != nil {
		return *p
	}
	entries := m.entries
	pks := make([]ordStrPKey, 0, m.size)
	for i := range entries {
		if entries[i].hash != 0 {
			pks = append(pks, ordStrPKey{p: ordStrPrefix8(entries[i].key), i: uint32(i)})
		}
	}
	ordStrSortPKeys(pks, entries, 2*bits.Len(uint(len(pks))+1))
	idx := make([]uint32, len(pks))
	for i, pk := range pks {
		idx[i] = pk.i
	}
	m.sorted.Store(&idx)
	return idx
}

// Compact SoA Open-Addressed IndexMap for canonical (Tuple Int String) keys.
type ordTupleISOAMap struct {
	hashes     []uint32
	k0s        []int64
	k1s        []string
	origKeys   []Value
	vals       []Value
	slots      []uint32
	mask       uint32
	size       int
	sortedOnce sync.Once
	sortedIdx  []uint32
}

func newOrdTupleISOAMap(capHint int) *ordTupleISOAMap {
	if capHint < 4 {
		capHint = 4
	}
	sz := ordPow2Slots(capHint)
	return &ordTupleISOAMap{
		hashes:   make([]uint32, 0, capHint),
		k0s:      make([]int64, 0, capHint),
		k1s:      make([]string, 0, capHint),
		origKeys: make([]Value, 0, capHint),
		vals:     make([]Value, 0, capHint),
		slots:    make([]uint32, sz),
		mask:     uint32(sz - 1),
	}
}

func (m *ordTupleISOAMap) clone() *ordTupleISOAMap {
	return &ordTupleISOAMap{
		hashes:   append([]uint32(nil), m.hashes...),
		k0s:      append([]int64(nil), m.k0s...),
		k1s:      append([]string(nil), m.k1s...),
		origKeys: append([]Value(nil), m.origKeys...),
		vals:     append([]Value(nil), m.vals...),
		slots:    append([]uint32(nil), m.slots...),
		mask:     m.mask,
		size:     m.size,
	}
}

func (m *ordTupleISOAMap) grow() {
	nsz := len(m.slots)
	if m.size*2 >= nsz {
		nsz <<= 1
		if nsz < 16 {
			nsz = 16
		}
	}
	if m.size < len(m.hashes) {
		nh := make([]uint32, 0, m.size+8)
		n0 := make([]int64, 0, m.size+8)
		n1 := make([]string, 0, m.size+8)
		nk := make([]Value, 0, m.size+8)
		nv := make([]Value, 0, m.size+8)
		for i, h := range m.hashes {
			if h != 0 {
				nh = append(nh, h)
				n0 = append(n0, m.k0s[i])
				n1 = append(n1, m.k1s[i])
				nk = append(nk, m.origKeys[i])
				nv = append(nv, m.vals[i])
			}
		}
		m.hashes = nh
		m.k0s = n0
		m.k1s = n1
		m.origKeys = nk
		m.vals = nv
	}
	slots := make([]uint32, nsz)
	mask := uint32(nsz - 1)
	for i, h := range m.hashes {
		idx := h & mask
		for slots[idx] != 0 {
			idx = (idx + 1) & mask
		}
		slots[idx] = uint32(i + 1)
	}
	m.slots = slots
	m.mask = mask
}

func (m *ordTupleISOAMap) lookup(k0 int64, k1 string) (Value, bool) {
	h := ordTupleISHash32(k0, k1)
	idx := h & m.mask
	for {
		sl := m.slots[idx]
		if sl == 0 {
			return Value{}, false
		}
		ei := sl - 1
		if m.hashes[ei] == h && m.k0s[ei] == k0 && m.k1s[ei] == k1 {
			return m.vals[ei], true
		}
		idx = (idx + 1) & m.mask
	}
}

func (m *ordTupleISOAMap) put(k0 int64, k1 string, keyVal, v Value) {
	if len(m.hashes)*2 >= len(m.slots) {
		m.grow()
	}
	h := ordTupleISHash32(k0, k1)
	idx := h & m.mask
	for {
		sl := m.slots[idx]
		if sl == 0 {
			m.hashes = append(m.hashes, h)
			m.k0s = append(m.k0s, k0)
			m.k1s = append(m.k1s, k1)
			m.origKeys = append(m.origKeys, keyVal)
			m.vals = append(m.vals, v)
			m.slots[idx] = uint32(len(m.hashes))
			m.size++
			return
		}
		ei := sl - 1
		if m.hashes[ei] == h && m.k0s[ei] == k0 && m.k1s[ei] == k1 {
			m.vals[ei] = v
			return
		}
		idx = (idx + 1) & m.mask
	}
}

func (m *ordTupleISOAMap) deleteKey(k0 int64, k1 string) bool {
	if m.size == 0 {
		return false
	}
	h := ordTupleISHash32(k0, k1)
	idx := h & m.mask
	for {
		sl := m.slots[idx]
		if sl == 0 {
			return false
		}
		ei := sl - 1
		if m.hashes[ei] == h && m.k0s[ei] == k0 && m.k1s[ei] == k1 {
			m.hashes[ei] = 0
			m.origKeys[ei] = Value{}
			m.vals[ei] = Value{}
			m.size--
			return true
		}
		idx = (idx + 1) & m.mask
	}
}

func (m *ordTupleISOAMap) alter(k0 int64, k1 string, keyVal Value, f func(Value, bool) (Value, bool)) {
	if len(m.hashes)*2 >= len(m.slots) {
		m.grow()
	}
	h := ordTupleISHash32(k0, k1)
	idx := h & m.mask
	for {
		sl := m.slots[idx]
		if sl == 0 {
			nv, keep := f(Value{}, false)
			if keep {
				m.hashes = append(m.hashes, h)
				m.k0s = append(m.k0s, k0)
				m.k1s = append(m.k1s, k1)
				m.origKeys = append(m.origKeys, keyVal)
				m.vals = append(m.vals, nv)
				m.slots[idx] = uint32(len(m.hashes))
				m.size++
			}
			return
		}
		ei := sl - 1
		if m.hashes[ei] == h && m.k0s[ei] == k0 && m.k1s[ei] == k1 {
			nv, keep := f(m.vals[ei], true)
			if keep {
				m.vals[ei] = nv
			} else {
				m.hashes[ei] = 0
				m.origKeys[ei] = Value{}
				m.vals[ei] = Value{}
				m.size--
			}
			return
		}
		idx = (idx + 1) & m.mask
	}
}

func (m *ordTupleISOAMap) ensureSorted() []uint32 {
	m.sortedOnce.Do(func() {
		n := m.size
		if n == 0 {
			return
		}
		if n == 1 {
			for i, h := range m.hashes {
				if h != 0 {
					m.sortedIdx = []uint32{uint32(i)}
					return
				}
			}
			return
		}
		k0s := m.k0s
		k1s := m.k1s
		minK0 := int64(math.MaxInt64)
		maxK0 := int64(math.MinInt64)
		for i, h := range m.hashes {
			if h != 0 {
				k0 := k0s[i]
				if k0 < minK0 {
					minK0 = k0
				}
				if k0 > maxK0 {
					maxK0 = k0
				}
			}
		}
		// General bounded-range counting/bucket sort on primary integer key k0:
		// avoids O(n log n) comparisons when k0 spans a compact range.
		if minK0 > math.MinInt64+64 && maxK0 < math.MaxInt64-64 {
			span := uint64(maxK0) - uint64(minK0)
			if span <= 4096 && span <= uint64(n)*8 {
				nb := int(span) + 1
				counts := make([]uint32, nb)
				for i, h := range m.hashes {
					if h != 0 {
						counts[uint64(k0s[i])-uint64(minK0)]++
					}
				}
				offsets := make([]uint32, nb+1)
				var sum uint32
				for b, c := range counts {
					offsets[b] = sum
					sum += c
				}
				offsets[nb] = sum
				idx := make([]uint32, sum)
				copy(counts, offsets[:nb])
				for i, h := range m.hashes {
					if h != 0 {
						b := uint64(k0s[i]) - uint64(minK0)
						pos := counts[b]
						idx[pos] = uint32(i)
						counts[b] = pos + 1
					}
				}
				type pkey struct {
					p uint64
					i uint32
				}
				var pks []pkey
				for b := 0; b < nb; b++ {
					lo, hi := offsets[b], offsets[b+1]
					blen := hi - lo
					if blen <= 1 {
						continue
					}
					if blen == 2 {
						ia, ib := idx[lo], idx[lo+1]
						if k1s[ib] < k1s[ia] {
							idx[lo], idx[lo+1] = ib, ia
						}
						continue
					}
					if blen <= 8 {
						for j := lo + 1; j < hi; j++ {
							cur := idx[j]
							curS := k1s[cur]
							p := j
							for p > lo && curS < k1s[idx[p-1]] {
								idx[p] = idx[p-1]
								p--
							}
							idx[p] = cur
						}
						continue
					}
					if uint32(cap(pks)) < blen {
						pks = make([]pkey, blen)
					} else {
						pks = pks[:blen]
					}
					for j := uint32(0); j < blen; j++ {
						ei := idx[lo+j]
						pks[j] = pkey{p: ordStrPrefix8(k1s[ei]), i: ei}
					}
					slices.SortFunc(pks, func(a, b pkey) int {
						if a.p < b.p {
							return -1
						}
						if a.p > b.p {
							return 1
						}
						ka, kb := k1s[a.i], k1s[b.i]
						if ka < kb {
							return -1
						}
						if ka > kb {
							return 1
						}
						return 0
					})
					for j, pk := range pks {
						idx[lo+uint32(j)] = pk.i
					}
				}
				m.sortedIdx = idx
				return
			}
		}
		type skey struct {
			k0 int64
			p1 uint64
			i  uint32
		}
		sks := make([]skey, 0, n)
		for i, h := range m.hashes {
			if h != 0 {
				sks = append(sks, skey{k0: k0s[i], p1: ordStrPrefix8(k1s[i]), i: uint32(i)})
			}
		}
		slices.SortFunc(sks, func(a, b skey) int {
			if a.k0 < b.k0 {
				return -1
			}
			if a.k0 > b.k0 {
				return 1
			}
			if a.p1 < b.p1 {
				return -1
			}
			if a.p1 > b.p1 {
				return 1
			}
			ka, kb := k1s[a.i], k1s[b.i]
			if ka < kb {
				return -1
			}
			if ka > kb {
				return 1
			}
			return 0
		})
		idx := make([]uint32, len(sks))
		for i, sk := range sks {
			idx[i] = sk.i
		}
		m.sortedIdx = idx
	})
	return m.sortedIdx
}

type ordTupleIIKey struct {
	k0 int64
	k1 int64
}

type ordTupleIINode struct {
	keys     [ordMaxItems + 1]ordTupleIIKey
	origKeys [ordMaxItems + 1]Value
	vals     [ordMaxItems + 1]Value
	children [ordMaxItems + 2]*ordTupleIINode
	owner    uint64
	n        uint8
	leaf     bool
}

type ordIntOASlot struct {
	key  int64
	val  Value
	used uint8 // 0 = empty, 1 = occupied
}

type ordIntOAMap struct {
	slots      []ordIntOASlot
	mask       uint64
	shift      uint8
	size       int
	sortedOnce sync.Once
	sortedIdx  []uint32
}

func newOrdIntOAMap(capPow2 int) *ordIntOAMap {
	n := 16
	for n < capPow2 {
		n <<= 1
	}
	return &ordIntOAMap{
		slots: make([]ordIntOASlot, n),
		mask:  uint64(n - 1),
		shift: uint8(64 - bits.TrailingZeros(uint(n))),
	}
}

func (m *ordIntOAMap) clone() *ordIntOAMap {
	cp := make([]ordIntOASlot, len(m.slots))
	copy(cp, m.slots)
	return &ordIntOAMap{
		slots: cp,
		mask:  m.mask,
		shift: m.shift,
		size:  m.size,
	}
}

func (m *ordIntOAMap) rehash(newCap int) {
	slots := make([]ordIntOASlot, newCap)
	mask := uint64(newCap - 1)
	shift := uint8(64 - bits.TrailingZeros(uint(newCap)))
	for i := range m.slots {
		s := &m.slots[i]
		if s.used == 1 {
			idx := (uint64(s.key) * 0x9e3779b97f4a7c15) >> shift
			for slots[idx].used == 1 {
				idx = (idx + 1) & mask
			}
			slots[idx] = *s
		}
	}
	m.slots = slots
	m.mask = mask
	m.shift = shift
	if m.sortedIdx != nil {
		m.sortedIdx = nil
		m.sortedOnce = sync.Once{}
	}
}

func (m *ordIntOAMap) lookup(k int64) (Value, bool) {
	slots := m.slots
	mask := m.mask
	idx := (uint64(k) * 0x9e3779b97f4a7c15) >> m.shift
	for {
		s := &slots[idx]
		if s.used == 0 {
			return Value{}, false
		}
		if s.key == k {
			return s.val, true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordIntOAMap) insert(k int64, v Value) bool {
	slots := m.slots
	mask := m.mask
	idx := (uint64(k) * 0x9e3779b97f4a7c15) >> m.shift
	for {
		s := &slots[idx]
		if s.used == 0 {
			if (m.size+1)*2 > len(slots) {
				m.rehash(len(slots) << 1)
				slots = m.slots
				mask = m.mask
				idx = (uint64(k) * 0x9e3779b97f4a7c15) >> m.shift
				for slots[idx].used == 1 {
					idx = (idx + 1) & mask
				}
				s = &slots[idx]
			}
			s.key = k
			s.val = v
			s.used = 1
			m.size++
			if m.sortedIdx != nil {
				m.sortedIdx = nil
				m.sortedOnce = sync.Once{}
			}
			return true
		}
		if s.key == k {
			s.val = v
			return false
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordIntOAMap) del(k int64) bool {
	slots := m.slots
	mask := m.mask
	shift := m.shift
	idx := (uint64(k) * 0x9e3779b97f4a7c15) >> shift
	for {
		s := &slots[idx]
		if s.used == 0 {
			return false
		}
		if s.key == k {
			// Knuth Algorithm R backward-shift deletion: zero tombstones,
			// preserving linear-probing invariants and keeping steady-state
			// delete+insert maps from ever rehashing or growing unboundedly.
			hole := idx
			next := (hole + 1) & mask
			for slots[next].used == 1 {
				home := (uint64(slots[next].key) * 0x9e3779b97f4a7c15) >> shift
				if ((hole - home) & mask) < ((next - home) & mask) {
					slots[hole] = slots[next]
					hole = next
				}
				next = (next + 1) & mask
			}
			slots[hole] = ordIntOASlot{}
			m.size--
			if m.sortedIdx != nil {
				m.sortedIdx = nil
				m.sortedOnce = sync.Once{}
			}
			return true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordIntOAMap) ensureSorted() []uint32 {
	m.sortedOnce.Do(func() {
		idx := make([]uint32, 0, m.size)
		slots := m.slots
		for i := range slots {
			if slots[i].used == 1 {
				idx = append(idx, uint32(i))
			}
		}
		slices.SortFunc(idx, func(a, b uint32) int {
			ka, kb := slots[a].key, slots[b].key
			if ka < kb {
				return -1
			}
			if ka > kb {
				return 1
			}
			return 0
		})
		m.sortedIdx = idx
	})
	return m.sortedIdx
}

type ordTupleIIOASlot struct {
	k0      int64
	k1      int64
	origKey Value
	val     Value
	used    uint8 // 0 = empty, 1 = occupied
}

type ordTupleIIOAMap struct {
	slots      []ordTupleIIOASlot
	mask       uint64
	shift      uint8
	size       int
	sortedOnce sync.Once
	sortedIdx  []uint32
}

func newOrdTupleIIOAMap(capPow2 int) *ordTupleIIOAMap {
	n := 16
	for n < capPow2 {
		n <<= 1
	}
	return &ordTupleIIOAMap{
		slots: make([]ordTupleIIOASlot, n),
		mask:  uint64(n - 1),
		shift: uint8(64 - bits.TrailingZeros(uint(n))),
	}
}

func (m *ordTupleIIOAMap) clone() *ordTupleIIOAMap {
	cp := make([]ordTupleIIOASlot, len(m.slots))
	copy(cp, m.slots)
	return &ordTupleIIOAMap{
		slots: cp,
		mask:  m.mask,
		shift: m.shift,
		size:  m.size,
	}
}

func ordTupleIIHash(k0, k1 int64) uint64 {
	return (uint64(k0) * 0x9e3779b97f4a7c15) ^ (uint64(k1) * 0xbf58476d1ce4e5b9)
}

func (m *ordTupleIIOAMap) rehash(newCap int) {
	slots := make([]ordTupleIIOASlot, newCap)
	mask := uint64(newCap - 1)
	shift := uint8(64 - bits.TrailingZeros(uint(newCap)))
	for i := range m.slots {
		s := &m.slots[i]
		if s.used == 1 {
			idx := ordTupleIIHash(s.k0, s.k1) >> shift
			for slots[idx].used == 1 {
				idx = (idx + 1) & mask
			}
			slots[idx] = *s
		}
	}
	m.slots = slots
	m.mask = mask
	m.shift = shift
	if m.sortedIdx != nil {
		m.sortedIdx = nil
		m.sortedOnce = sync.Once{}
	}
}

func (m *ordTupleIIOAMap) lookup(k0, k1 int64) (Value, bool) {
	slots := m.slots
	mask := m.mask
	idx := ordTupleIIHash(k0, k1) >> m.shift
	for {
		s := &slots[idx]
		if s.used == 0 {
			return Value{}, false
		}
		if s.k0 == k0 && s.k1 == k1 {
			return s.val, true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordTupleIIOAMap) insert(k0, k1 int64, origKey, v Value) bool {
	slots := m.slots
	mask := m.mask
	idx := ordTupleIIHash(k0, k1) >> m.shift
	for {
		s := &slots[idx]
		if s.used == 0 {
			if (m.size+1)*2 > len(slots) {
				m.rehash(len(slots) << 1)
				slots = m.slots
				mask = m.mask
				idx = ordTupleIIHash(k0, k1) >> m.shift
				for slots[idx].used == 1 {
					idx = (idx + 1) & mask
				}
				s = &slots[idx]
			}
			s.k0 = k0
			s.k1 = k1
			s.origKey = origKey
			s.val = v
			s.used = 1
			m.size++
			if m.sortedIdx != nil {
				m.sortedIdx = nil
				m.sortedOnce = sync.Once{}
			}
			return true
		}
		if s.k0 == k0 && s.k1 == k1 {
			if origKey.Type != 0 {
				s.origKey = origKey
			}
			s.val = v
			return false
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordTupleIIOAMap) del(k0, k1 int64) bool {
	slots := m.slots
	mask := m.mask
	shift := m.shift
	idx := ordTupleIIHash(k0, k1) >> shift
	for {
		s := &slots[idx]
		if s.used == 0 {
			return false
		}
		if s.k0 == k0 && s.k1 == k1 {
			hole := idx
			next := (hole + 1) & mask
			for slots[next].used == 1 {
				home := ordTupleIIHash(slots[next].k0, slots[next].k1) >> shift
				if ((hole - home) & mask) < ((next - home) & mask) {
					slots[hole] = slots[next]
					hole = next
				}
				next = (next + 1) & mask
			}
			slots[hole] = ordTupleIIOASlot{}
			m.size--
			if m.sortedIdx != nil {
				m.sortedIdx = nil
				m.sortedOnce = sync.Once{}
			}
			return true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordTupleIIOAMap) ensureSorted() []uint32 {
	m.sortedOnce.Do(func() {
		idx := make([]uint32, 0, m.size)
		slots := m.slots
		for i := range slots {
			if slots[i].used == 1 {
				idx = append(idx, uint32(i))
			}
		}
		slices.SortFunc(idx, func(a, b uint32) int {
			sa, sb := &slots[a], &slots[b]
			if sa.k0 < sb.k0 {
				return -1
			}
			if sa.k0 > sb.k0 {
				return 1
			}
			if sa.k1 < sb.k1 {
				return -1
			}
			if sa.k1 > sb.k1 {
				return 1
			}
			return 0
		})
		m.sortedIdx = idx
	})
	return m.sortedIdx
}

type typedOAOps interface {
	clone() typedOAOps
	lookupInt(k int64) (Value, bool)
	memberInt(k int64) bool
	delInt(k int64) bool
	lookupStr(k string) (Value, bool)
	memberStr(k string) bool
	delStr(k string) bool
	lookupTupleII(k0, k1 int64) (Value, bool)
	memberTupleII(k0, k1 int64) bool
	delTupleII(k0, k1 int64) bool
	materializeInto(om *OrdMap)
	boxedOrdMap() *OrdMap
	sealOwned()
}

type OrdIntTypedSlot[V any] struct {
	Key  int64
	Val  V
	Used uint8
}

type ordIntTypedOA[V any] struct {
	slots     []OrdIntTypedSlot[V]
	mask      uint64
	shift     uint8
	findCount uint8
	minSlot   int32
	maxSlot   int32
	size      int
	boxV      func(V) Value
	boxedOnce sync.Once
	boxedMap  *OrdMap
}

func newOrdIntTypedOA[V any](capPow2 int, boxV func(V) Value) *ordIntTypedOA[V] {
	n := 16
	for n < capPow2 {
		n <<= 1
	}
	return &ordIntTypedOA[V]{
		slots:   make([]OrdIntTypedSlot[V], n),
		mask:    uint64(n - 1),
		shift:   uint8(64 - bits.TrailingZeros(uint(n))),
		minSlot: -1,
		maxSlot: -1,
		boxV:    boxV,
	}
}

func (m *ordIntTypedOA[V]) cloneTyped() *ordIntTypedOA[V] {
	cp := make([]OrdIntTypedSlot[V], len(m.slots))
	copy(cp, m.slots)
	return &ordIntTypedOA[V]{
		slots:   cp,
		mask:    m.mask,
		shift:   m.shift,
		minSlot: m.minSlot,
		maxSlot: m.maxSlot,
		size:    m.size,
		boxV:    m.boxV,
	}
}

func (m *ordIntTypedOA[V]) clone() typedOAOps {
	return m.cloneTyped()
}

func (m *ordIntTypedOA[V]) rehash(newCap int) {
	slots := make([]OrdIntTypedSlot[V], newCap)
	mask := uint64(newCap - 1)
	shift := uint8(64 - bits.TrailingZeros(uint(newCap)))
	for i := range m.slots {
		s := &m.slots[i]
		if s.Used == 1 {
			idx := (uint64(s.Key) * 0x9e3779b97f4a7c15) >> shift
			for slots[idx].Used == 1 {
				idx = (idx + 1) & mask
			}
			slots[idx] = *s
		}
	}
	m.slots = slots
	m.mask = mask
	m.shift = shift
	m.minSlot = -1
	m.maxSlot = -1
}

func (m *ordIntTypedOA[V]) lookupTyped(k int64) (V, bool) {
	slots := m.slots
	mask := m.mask
	idx := (uint64(k) * 0x9e3779b97f4a7c15) >> m.shift
	for {
		s := &slots[idx]
		if s.Used == 0 {
			var z V
			return z, false
		}
		if s.Key == k {
			return s.Val, true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordIntTypedOA[V]) lookupSlotTyped(k int64) (*V, V, bool) {
	slots := m.slots
	mask := m.mask
	idx := (uint64(k) * 0x9e3779b97f4a7c15) >> m.shift
	for {
		s := &slots[idx]
		if s.Used == 0 {
			var z V
			return nil, z, false
		}
		if s.Key == k {
			return &s.Val, s.Val, true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordIntTypedOA[V]) insertTyped(k int64, v V) bool {
	slots := m.slots
	mask := m.mask
	idx := (uint64(k) * 0x9e3779b97f4a7c15) >> m.shift
	for {
		s := &slots[idx]
		if s.Used == 0 {
			if (m.size+1)*2 > len(slots) {
				m.rehash(len(slots) * 2)
				slots = m.slots
				mask = m.mask
				idx = (uint64(k) * 0x9e3779b97f4a7c15) >> m.shift
				for slots[idx].Used == 1 {
					idx = (idx + 1) & mask
				}
				s = &slots[idx]
			}
			s.Key = k
			s.Val = v
			s.Used = 1
			m.size++
			if m.size == 1 {
				m.minSlot = int32(idx)
				m.maxSlot = int32(idx)
			} else {
				if m.minSlot >= 0 && k < slots[m.minSlot].Key {
					m.minSlot = int32(idx)
				}
				if m.maxSlot >= 0 && k > slots[m.maxSlot].Key {
					m.maxSlot = int32(idx)
				}
			}
			return true
		}
		if s.Key == k {
			s.Val = v
			return false
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordIntTypedOA[V]) delInt(k int64) bool {
	slots := m.slots
	mask := m.mask
	shift := m.shift
	idx := (uint64(k) * 0x9e3779b97f4a7c15) >> shift
	for {
		s := &slots[idx]
		if s.Used == 0 {
			return false
		}
		if s.Key == k {
			if int32(idx) == m.minSlot {
				m.minSlot = -1
			}
			if int32(idx) == m.maxSlot {
				m.maxSlot = -1
			}
			hole := idx
			next := (hole + 1) & mask
			for slots[next].Used == 1 {
				home := (uint64(slots[next].Key) * 0x9e3779b97f4a7c15) >> shift
				if ((hole - home) & mask) < ((next - home) & mask) {
					slots[hole] = slots[next]
					if int32(next) == m.minSlot {
						m.minSlot = int32(hole)
					}
					if int32(next) == m.maxSlot {
						m.maxSlot = int32(hole)
					}
					hole = next
				}
				next = (next + 1) & mask
			}
			slots[hole] = OrdIntTypedSlot[V]{}
			m.size--
			if m.size == 0 {
				m.minSlot = -1
				m.maxSlot = -1
			}
			return true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordIntTypedOA[V]) lookupInt(k int64) (Value, bool) {
	v, ok := m.lookupTyped(k)
	if !ok {
		return Value{}, false
	}
	return m.boxV(v), true
}

func (m *ordIntTypedOA[V]) memberInt(k int64) bool {
	_, ok := m.lookupTyped(k)
	return ok
}

func (m *ordIntTypedOA[V]) lookupStr(string) (Value, bool)               { return Value{}, false }
func (m *ordIntTypedOA[V]) memberStr(string) bool                        { return false }
func (m *ordIntTypedOA[V]) delStr(string) bool                           { return false }
func (m *ordIntTypedOA[V]) lookupTupleII(int64, int64) (Value, bool)     { return Value{}, false }
func (m *ordIntTypedOA[V]) memberTupleII(int64, int64) bool              { return false }
func (m *ordIntTypedOA[V]) delTupleII(int64, int64) bool                 { return false }

func (m *ordIntTypedOA[V]) toBoxedIntOA() *ordIntOAMap {
	oa := newOrdIntOAMap(len(m.slots))
	for i := range m.slots {
		s := &m.slots[i]
		if s.Used == 1 {
			oa.insert(s.Key, m.boxV(s.Val))
		}
	}
	return oa
}

func (m *ordIntTypedOA[V]) materializeInto(om *OrdMap) {
	om.intOA = m.toBoxedIntOA()
	om.size = m.size
	om.setOnly = false
}

func (m *ordIntTypedOA[V]) boxedOrdMap() *OrdMap {
	m.boxedOnce.Do(func() {
		if m.size == 0 {
			m.boxedMap = &ordMapEmptyInstance
			return
		}
		m.boxedMap = &OrdMap{intOA: m.toBoxedIntOA(), size: m.size}
	})
	return m.boxedMap
}

func (m *ordIntTypedOA[V]) sealOwned() {}

func (m *ordIntTypedOA[V]) promoteToBTree() *ordIntTypedBTree[V] {
	bt := newOrdIntTypedBTree[V](m.boxV)
	for i := range m.slots {
		s := &m.slots[i]
		if s.Used == 1 {
			bt.insertTyped(s.Key, s.Val)
		}
	}
	return bt
}

const (
	ordTypedBTMin = 7
	ordTypedBTMax = 2*ordTypedBTMin + 1 // 15
)

type ordIntTypedBTNode[V any] struct {
	keys     [ordTypedBTMax]int64
	vals     [ordTypedBTMax]V
	children [ordTypedBTMax + 1]*ordIntTypedBTNode[V]
	nextFree *ordIntTypedBTNode[V]
	n        uint8
	leaf     bool
}

type ordIntTypedBTree[V any] struct {
	root      *ordIntTypedBTNode[V]
	free      *ordIntTypedBTNode[V]
	size      int
	boxV      func(V) Value
	boxedOnce sync.Once
	boxedMap  *OrdMap
}

func newOrdIntTypedBTree[V any](boxV func(V) Value) *ordIntTypedBTree[V] {
	return &ordIntTypedBTree[V]{boxV: boxV}
}

func (t *ordIntTypedBTree[V]) allocNode(leaf bool) *ordIntTypedBTNode[V] {
	if n := t.free; n != nil {
		t.free = n.nextFree
		n.nextFree = nil
		n.n = 0
		n.leaf = leaf
		return n
	}
	return &ordIntTypedBTNode[V]{leaf: leaf}
}

func (t *ordIntTypedBTree[V]) releaseNode(x *ordIntTypedBTNode[V]) {
	*x = ordIntTypedBTNode[V]{nextFree: t.free}
	t.free = x
}

func (t *ordIntTypedBTree[V]) sealOwned() {
	t.free = nil
}

func cloneOrdIntTypedBTNode[V any](n *ordIntTypedBTNode[V]) *ordIntTypedBTNode[V] {
	if n == nil {
		return nil
	}
	cp := &ordIntTypedBTNode[V]{
		n:    n.n,
		leaf: n.leaf,
	}
	copy(cp.keys[:n.n], n.keys[:n.n])
	copy(cp.vals[:n.n], n.vals[:n.n])
	if !n.leaf {
		for i := 0; i <= int(n.n); i++ {
			cp.children[i] = cloneOrdIntTypedBTNode(n.children[i])
		}
	}
	return cp
}

func (t *ordIntTypedBTree[V]) cloneTyped() *ordIntTypedBTree[V] {
	return &ordIntTypedBTree[V]{
		root: cloneOrdIntTypedBTNode(t.root),
		size: t.size,
		boxV: t.boxV,
	}
}

func (t *ordIntTypedBTree[V]) clone() typedOAOps {
	return t.cloneTyped()
}

func (t *ordIntTypedBTree[V]) findMin() (int64, V, bool) {
	n := t.root
	if n == nil || n.n == 0 {
		var z V
		return 0, z, false
	}
	for !n.leaf {
		n = n.children[0]
	}
	return n.keys[0], n.vals[0], true
}

func (t *ordIntTypedBTree[V]) findMax() (int64, V, bool) {
	n := t.root
	if n == nil || n.n == 0 {
		var z V
		return 0, z, false
	}
	for !n.leaf {
		n = n.children[n.n]
	}
	last := int(n.n) - 1
	return n.keys[last], n.vals[last], true
}

func (t *ordIntTypedBTree[V]) lookupTyped(k int64) (V, bool) {
	n := t.root
	for n != nil {
		lo, hi := 0, int(n.n)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			if n.keys[mid] < k {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < int(n.n) && n.keys[lo] == k {
			return n.vals[lo], true
		}
		if n.leaf {
			var z V
			return z, false
		}
		n = n.children[lo]
	}
	var z V
	return z, false
}

func (t *ordIntTypedBTree[V]) lookupSlotTyped(k int64) (*V, V, bool) {
	n := t.root
	for n != nil {
		lo, hi := 0, int(n.n)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			if n.keys[mid] < k {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < int(n.n) && n.keys[lo] == k {
			return &n.vals[lo], n.vals[lo], true
		}
		if n.leaf {
			var z V
			return nil, z, false
		}
		n = n.children[lo]
	}
	var z V
	return nil, z, false
}

func (t *ordIntTypedBTree[V]) splitChild(parent *ordIntTypedBTNode[V], i int) {
	y := parent.children[i]
	z := t.allocNode(y.leaf)
	z.n = ordTypedBTMin
	copy(z.keys[:ordTypedBTMin], y.keys[ordTypedBTMin+1:ordTypedBTMax])
	copy(z.vals[:ordTypedBTMin], y.vals[ordTypedBTMin+1:ordTypedBTMax])
	var zeroV V
	if !y.leaf {
		copy(z.children[:ordTypedBTMin+1], y.children[ordTypedBTMin+1:ordTypedBTMax+1])
		for j := ordTypedBTMin + 1; j <= ordTypedBTMax; j++ {
			y.children[j] = nil
		}
	}
	upK, upV := y.keys[ordTypedBTMin], y.vals[ordTypedBTMin]
	for j := ordTypedBTMin; j < ordTypedBTMax; j++ {
		y.vals[j] = zeroV
	}
	y.n = ordTypedBTMin
	copy(parent.children[i+2:parent.n+2], parent.children[i+1:parent.n+1])
	parent.children[i+1] = z
	copy(parent.keys[i+1:parent.n+1], parent.keys[i:parent.n])
	copy(parent.vals[i+1:parent.n+1], parent.vals[i:parent.n])
	parent.keys[i], parent.vals[i] = upK, upV
	parent.n++
}

func (t *ordIntTypedBTree[V]) insertTyped(k int64, v V) bool {
	if t.root == nil {
		r := t.allocNode(true)
		r.n = 1
		r.keys[0], r.vals[0] = k, v
		t.root = r
		t.size = 1
		return true
	}
	if t.root.n == ordTypedBTMax {
		nr := t.allocNode(false)
		nr.children[0] = t.root
		t.splitChild(nr, 0)
		t.root = nr
	}
	x := t.root
	for {
		lo, hi := 0, int(x.n)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			if x.keys[mid] < k {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < int(x.n) && x.keys[lo] == k {
			x.vals[lo] = v
			return false
		}
		if x.leaf {
			copy(x.keys[lo+1:x.n+1], x.keys[lo:x.n])
			copy(x.vals[lo+1:x.n+1], x.vals[lo:x.n])
			x.keys[lo], x.vals[lo] = k, v
			x.n++
			t.size++
			return true
		}
		if x.children[lo].n == ordTypedBTMax {
			t.splitChild(x, lo)
			if k == x.keys[lo] {
				x.vals[lo] = v
				return false
			}
			if k > x.keys[lo] {
				lo++
			}
		}
		x = x.children[lo]
	}
}

func (t *ordIntTypedBTree[V]) mergeChildren(x *ordIntTypedBTNode[V], i int) {
	c0, c1 := x.children[i], x.children[i+1]
	c0.keys[ordTypedBTMin], c0.vals[ordTypedBTMin] = x.keys[i], x.vals[i]
	copy(c0.keys[ordTypedBTMin+1:ordTypedBTMax], c1.keys[:ordTypedBTMin])
	copy(c0.vals[ordTypedBTMin+1:ordTypedBTMax], c1.vals[:ordTypedBTMin])
	if !c0.leaf {
		copy(c0.children[ordTypedBTMin+1:ordTypedBTMax+1], c1.children[:ordTypedBTMin+1])
	}
	c0.n = ordTypedBTMax
	copy(x.keys[i:x.n-1], x.keys[i+1:x.n])
	copy(x.vals[i:x.n-1], x.vals[i+1:x.n])
	copy(x.children[i+1:x.n], x.children[i+2:x.n+1])
	var zeroV V
	x.n--
	x.vals[x.n] = zeroV
	x.children[x.n+1] = nil
	t.releaseNode(c1)
}

func (t *ordIntTypedBTree[V]) fillChild(x *ordIntTypedBTNode[V], i int) int {
	var zeroV V
	if i > 0 && x.children[i-1].n > ordTypedBTMin {
		c, prev := x.children[i], x.children[i-1]
		copy(c.keys[1:c.n+1], c.keys[0:c.n])
		copy(c.vals[1:c.n+1], c.vals[0:c.n])
		if !c.leaf {
			copy(c.children[1:c.n+2], c.children[0:c.n+1])
			c.children[0] = prev.children[prev.n]
			prev.children[prev.n] = nil
		}
		c.keys[0], c.vals[0] = x.keys[i-1], x.vals[i-1]
		c.n++
		x.keys[i-1], x.vals[i-1] = prev.keys[prev.n-1], prev.vals[prev.n-1]
		prev.n--
		prev.vals[prev.n] = zeroV
		return i
	}
	if i < int(x.n) && x.children[i+1].n > ordTypedBTMin {
		c, next := x.children[i], x.children[i+1]
		c.keys[c.n], c.vals[c.n] = x.keys[i], x.vals[i]
		if !c.leaf {
			c.children[c.n+1] = next.children[0]
		}
		c.n++
		x.keys[i], x.vals[i] = next.keys[0], next.vals[0]
		copy(next.keys[0:next.n-1], next.keys[1:next.n])
		copy(next.vals[0:next.n-1], next.vals[1:next.n])
		if !next.leaf {
			copy(next.children[0:next.n], next.children[1:next.n+1])
			next.children[next.n] = nil
		}
		next.n--
		next.vals[next.n] = zeroV
		return i
	}
	if i < int(x.n) {
		t.mergeChildren(x, i)
		return i
	}
	t.mergeChildren(x, i-1)
	return i - 1
}

func (t *ordIntTypedBTree[V]) deleteMinNode(x *ordIntTypedBTNode[V]) (int64, V) {
	if x.leaf {
		k, v := x.keys[0], x.vals[0]
		copy(x.keys[0:x.n-1], x.keys[1:x.n])
		copy(x.vals[0:x.n-1], x.vals[1:x.n])
		var zeroV V
		x.n--
		x.vals[x.n] = zeroV
		return k, v
	}
	if x.children[0].n == ordTypedBTMin {
		t.fillChild(x, 0)
	}
	return t.deleteMinNode(x.children[0])
}

func (t *ordIntTypedBTree[V]) deleteMaxNode(x *ordIntTypedBTNode[V]) (int64, V) {
	if x.leaf {
		last := int(x.n) - 1
		k, v := x.keys[last], x.vals[last]
		var zeroV V
		x.n--
		x.vals[last] = zeroV
		return k, v
	}
	last := int(x.n)
	if x.children[last].n == ordTypedBTMin {
		last = t.fillChild(x, last)
	}
	return t.deleteMaxNode(x.children[last])
}

func (t *ordIntTypedBTree[V]) deleteNode(x *ordIntTypedBTNode[V], k int64) bool {
	lo, hi := 0, int(x.n)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if x.keys[mid] < k {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < int(x.n) && x.keys[lo] == k {
		if x.leaf {
			copy(x.keys[lo:x.n-1], x.keys[lo+1:x.n])
			copy(x.vals[lo:x.n-1], x.vals[lo+1:x.n])
			var zeroV V
			x.n--
			x.vals[x.n] = zeroV
			return true
		}
		if x.children[lo+1].n > ordTypedBTMin {
			sk, sv := t.deleteMinNode(x.children[lo+1])
			x.keys[lo], x.vals[lo] = sk, sv
			return true
		}
		if x.children[lo].n > ordTypedBTMin {
			pk, pv := t.deleteMaxNode(x.children[lo])
			x.keys[lo], x.vals[lo] = pk, pv
			return true
		}
		t.mergeChildren(x, lo)
		return t.deleteNode(x.children[lo], k)
	}
	if x.leaf {
		return false
	}
	if x.children[lo].n == ordTypedBTMin {
		lo = t.fillChild(x, lo)
	}
	return t.deleteNode(x.children[lo], k)
}

func (t *ordIntTypedBTree[V]) delInt(k int64) bool {
	if t.root == nil {
		return false
	}
	deleted := t.deleteNode(t.root, k)
	if t.root.n == 0 {
		old := t.root
		if old.leaf {
			t.root = nil
		} else {
			t.root = old.children[0]
		}
		t.releaseNode(old)
	}
	if !deleted {
		return false
	}
	t.size--
	return true
}

func (t *ordIntTypedBTree[V]) lookupInt(k int64) (Value, bool) {
	v, ok := t.lookupTyped(k)
	if !ok {
		return Value{}, false
	}
	return t.boxV(v), true
}

func (t *ordIntTypedBTree[V]) memberInt(k int64) bool {
	_, ok := t.lookupTyped(k)
	return ok
}

func (t *ordIntTypedBTree[V]) lookupStr(string) (Value, bool)            { return Value{}, false }
func (t *ordIntTypedBTree[V]) memberStr(string) bool                     { return false }
func (t *ordIntTypedBTree[V]) delStr(string) bool                        { return false }
func (t *ordIntTypedBTree[V]) lookupTupleII(int64, int64) (Value, bool) { return Value{}, false }
func (t *ordIntTypedBTree[V]) memberTupleII(int64, int64) bool          { return false }
func (t *ordIntTypedBTree[V]) delTupleII(int64, int64) bool             { return false }

func appendOrdIntTypedBTItems[V any](n *ordIntTypedBTNode[V], out []OrdMapTypedIntItem[V]) []OrdMapTypedIntItem[V] {
	if n == nil {
		return out
	}
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			out = append(out, OrdMapTypedIntItem[V]{Key: n.keys[i], Val: n.vals[i]})
		}
		return out
	}
	for i := 0; i < int(n.n); i++ {
		out = appendOrdIntTypedBTItems(n.children[i], out)
		out = append(out, OrdMapTypedIntItem[V]{Key: n.keys[i], Val: n.vals[i]})
	}
	return appendOrdIntTypedBTItems(n.children[n.n], out)
}

func appendOrdIntTypedBTValues[V any](n *ordIntTypedBTNode[V], out []V) []V {
	if n == nil {
		return out
	}
	if n.leaf {
		return append(out, n.vals[:n.n]...)
	}
	for i := 0; i < int(n.n); i++ {
		out = appendOrdIntTypedBTValues(n.children[i], out)
		out = append(out, n.vals[i])
	}
	return appendOrdIntTypedBTValues(n.children[n.n], out)
}

func mapOrdIntTypedBTValues[V any](n *ordIntTypedBTNode[V], fn func(V) V) {
	if n == nil {
		return
	}
	for i := 0; i < int(n.n); i++ {
		if !n.leaf {
			mapOrdIntTypedBTValues(n.children[i], fn)
		}
		n.vals[i] = fn(n.vals[i])
	}
	if !n.leaf {
		mapOrdIntTypedBTValues(n.children[n.n], fn)
	}
}

func (t *ordIntTypedBTree[V]) toBoxedIntRoot() *ordIntNode {
	if t.size == 0 {
		return nil
	}
	items := appendOrdIntTypedBTItems(t.root, make([]OrdMapTypedIntItem[V], 0, t.size))
	keys := make([]int64, len(items))
	vals := make([]Value, len(items))
	for i, it := range items {
		keys[i] = it.Key
		vals[i] = t.boxV(it.Val)
	}
	return ordIntBulkLoad(keys, vals).intRoot
}

func (t *ordIntTypedBTree[V]) materializeInto(om *OrdMap) {
	om.intRoot = t.toBoxedIntRoot()
	om.size = t.size
	om.setOnly = false
	om.orderedUsed = true
}

func (t *ordIntTypedBTree[V]) boxedOrdMap() *OrdMap {
	t.boxedOnce.Do(func() {
		if t.size == 0 {
			t.boxedMap = &ordMapEmptyInstance
			return
		}
		t.boxedMap = &OrdMap{intRoot: t.toBoxedIntRoot(), size: t.size, orderedUsed: true}
	})
	return t.boxedMap
}

type OrdStrTypedSlot[V any] struct {
	Key  string
	Val  V
	Hash uint32 // 0 = empty
}

type ordStrTypedOA[V any] struct {
	slots     []OrdStrTypedSlot[V]
	mask      uint32
	size      int
	boxV      func(V) Value
	boxedOnce sync.Once
	boxedMap  *OrdMap
}

func newOrdStrTypedOA[V any](capPow2 int, boxV func(V) Value) *ordStrTypedOA[V] {
	n := 16
	for n < capPow2 {
		n <<= 1
	}
	return &ordStrTypedOA[V]{
		slots: make([]OrdStrTypedSlot[V], n),
		mask:  uint32(n - 1),
		boxV:  boxV,
	}
}

func (m *ordStrTypedOA[V]) cloneTyped() *ordStrTypedOA[V] {
	cp := make([]OrdStrTypedSlot[V], len(m.slots))
	copy(cp, m.slots)
	return &ordStrTypedOA[V]{
		slots: cp,
		mask:  m.mask,
		size:  m.size,
		boxV:  m.boxV,
	}
}

func (m *ordStrTypedOA[V]) clone() typedOAOps {
	return m.cloneTyped()
}

func (m *ordStrTypedOA[V]) rehash(newCap int) {
	slots := make([]OrdStrTypedSlot[V], newCap)
	mask := uint32(newCap - 1)
	for i := range m.slots {
		s := &m.slots[i]
		if s.Hash != 0 {
			idx := s.Hash & mask
			for slots[idx].Hash != 0 {
				idx = (idx + 1) & mask
			}
			slots[idx] = *s
		}
	}
	m.slots = slots
	m.mask = mask
}

func (m *ordStrTypedOA[V]) lookupTyped(k string) (V, bool) {
	slots := m.slots
	mask := m.mask
	var h uint32
	if n := len(k); n >= 4 && n <= 8 {
		h = ordStrHash32_4to8(unsafe.Slice(unsafe.StringData(k), n))
	} else {
		h = ordStrHash32(k)
	}
	idx := h & mask
	for {
		s := &slots[idx]
		if s.Hash == 0 {
			var z V
			return z, false
		}
		if s.Hash == h && s.Key == k {
			return s.Val, true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrTypedOA[V]) lookupSlotTyped(k string) (*V, V, bool) {
	slots := m.slots
	mask := m.mask
	var h uint32
	if n := len(k); n >= 4 && n <= 8 {
		h = ordStrHash32_4to8(unsafe.Slice(unsafe.StringData(k), n))
	} else {
		h = ordStrHash32(k)
	}
	idx := h & mask
	for {
		s := &slots[idx]
		if s.Hash == 0 {
			var z V
			return nil, z, false
		}
		if s.Hash == h && s.Key == k {
			return &s.Val, s.Val, true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrTypedOA[V]) insertTyped(k string, v V) bool {
	slots := m.slots
	mask := m.mask
	var h uint32
	if n := len(k); n >= 4 && n <= 8 {
		h = ordStrHash32_4to8(unsafe.Slice(unsafe.StringData(k), n))
	} else {
		h = ordStrHash32(k)
	}
	idx := h & mask
	for {
		s := &slots[idx]
		if s.Hash == 0 {
			if (m.size+1)*2 > len(slots) {
				m.rehash(len(slots) * 2)
				slots = m.slots
				mask = m.mask
				idx = h & mask
				for slots[idx].Hash != 0 {
					idx = (idx + 1) & mask
				}
				s = &slots[idx]
			}
			s.Key = k
			s.Val = v
			s.Hash = h
			m.size++
			return true
		}
		if s.Hash == h && s.Key == k {
			s.Val = v
			return false
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrTypedOA[V]) delStr(k string) bool {
	slots := m.slots
	mask := m.mask
	h := ordStrHash32(k)
	idx := h & mask
	for {
		s := &slots[idx]
		if s.Hash == 0 {
			return false
		}
		if s.Hash == h && s.Key == k {
			hole := idx
			next := (hole + 1) & mask
			for slots[next].Hash != 0 {
				home := slots[next].Hash & mask
				if ((hole - home) & mask) < ((next - home) & mask) {
					slots[hole] = slots[next]
					hole = next
				}
				next = (next + 1) & mask
			}
			slots[hole] = OrdStrTypedSlot[V]{}
			m.size--
			return true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrTypedOA[V]) lookupStr(k string) (Value, bool) {
	v, ok := m.lookupTyped(k)
	if !ok {
		return Value{}, false
	}
	return m.boxV(v), true
}

func (m *ordStrTypedOA[V]) memberStr(k string) bool {
	_, ok := m.lookupTyped(k)
	return ok
}

func (m *ordStrTypedOA[V]) lookupInt(int64) (Value, bool)            { return Value{}, false }
func (m *ordStrTypedOA[V]) memberInt(int64) bool                     { return false }
func (m *ordStrTypedOA[V]) delInt(int64) bool                        { return false }
func (m *ordStrTypedOA[V]) lookupTupleII(int64, int64) (Value, bool) { return Value{}, false }
func (m *ordStrTypedOA[V]) memberTupleII(int64, int64) bool          { return false }
func (m *ordStrTypedOA[V]) delTupleII(int64, int64) bool             { return false }

func (m *ordStrTypedOA[V]) toBoxedStrOA() *ordStrOAMap {
	oa := newOrdStrOAMap(m.size)
	for i := range m.slots {
		s := &m.slots[i]
		if s.Hash != 0 {
			oa.putRaw(s.Key, m.boxV(s.Val), s.Hash)
		}
	}
	return oa
}

func (m *ordStrTypedOA[V]) materializeInto(om *OrdMap) {
	om.strOA = m.toBoxedStrOA()
	om.size = m.size
	om.setOnly = false
}

func (m *ordStrTypedOA[V]) boxedOrdMap() *OrdMap {
	m.boxedOnce.Do(func() {
		if m.size == 0 {
			m.boxedMap = &ordMapEmptyInstance
			return
		}
		m.boxedMap = &OrdMap{strOA: m.toBoxedStrOA(), size: m.size}
	})
	return m.boxedMap
}

func (m *ordStrTypedOA[V]) sealOwned() {}

type ordTupleIITypedSlot[V any] struct {
	k0   int64
	k1   int64
	val  V
	used uint8
}

type ordTupleIITypedOA[V any] struct {
	slots     []ordTupleIITypedSlot[V]
	mask      uint64
	shift     uint8
	size      int
	boxKey    func(int64, int64) Value
	boxV      func(V) Value
	boxedOnce sync.Once
	boxedMap  *OrdMap
}

func newOrdTupleIITypedOA[V any](capPow2 int, boxKey func(int64, int64) Value, boxV func(V) Value) *ordTupleIITypedOA[V] {
	n := 16
	for n < capPow2 {
		n <<= 1
	}
	return &ordTupleIITypedOA[V]{
		slots:  make([]ordTupleIITypedSlot[V], n),
		mask:   uint64(n - 1),
		shift:  uint8(64 - bits.TrailingZeros(uint(n))),
		boxKey: boxKey,
		boxV:   boxV,
	}
}

func (m *ordTupleIITypedOA[V]) cloneTyped() *ordTupleIITypedOA[V] {
	cp := make([]ordTupleIITypedSlot[V], len(m.slots))
	copy(cp, m.slots)
	return &ordTupleIITypedOA[V]{
		slots:  cp,
		mask:   m.mask,
		shift:  m.shift,
		size:   m.size,
		boxKey: m.boxKey,
		boxV:   m.boxV,
	}
}

func (m *ordTupleIITypedOA[V]) clone() typedOAOps {
	return m.cloneTyped()
}

func (m *ordTupleIITypedOA[V]) rehash(newCap int) {
	slots := make([]ordTupleIITypedSlot[V], newCap)
	mask := uint64(newCap - 1)
	shift := uint8(64 - bits.TrailingZeros(uint(newCap)))
	for i := range m.slots {
		s := &m.slots[i]
		if s.used == 1 {
			idx := ordTupleIIHash(s.k0, s.k1) >> shift
			for slots[idx].used == 1 {
				idx = (idx + 1) & mask
			}
			slots[idx] = *s
		}
	}
	m.slots = slots
	m.mask = mask
	m.shift = shift
}

func (m *ordTupleIITypedOA[V]) lookupTyped(k0, k1 int64) (V, bool) {
	slots := m.slots
	mask := m.mask
	idx := ordTupleIIHash(k0, k1) >> m.shift
	for {
		s := &slots[idx]
		if s.used == 0 {
			var z V
			return z, false
		}
		if s.k0 == k0 && s.k1 == k1 {
			return s.val, true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordTupleIITypedOA[V]) lookupSlotTyped(k0, k1 int64) (*V, V, bool) {
	slots := m.slots
	mask := m.mask
	idx := ordTupleIIHash(k0, k1) >> m.shift
	for {
		s := &slots[idx]
		if s.used == 0 {
			var z V
			return nil, z, false
		}
		if s.k0 == k0 && s.k1 == k1 {
			return &s.val, s.val, true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordTupleIITypedOA[V]) insertTyped(k0, k1 int64, v V) bool {
	slots := m.slots
	mask := m.mask
	idx := ordTupleIIHash(k0, k1) >> m.shift
	for {
		s := &slots[idx]
		if s.used == 0 {
			if (m.size+1)*2 > len(slots) {
				m.rehash(len(slots) * 2)
				slots = m.slots
				mask = m.mask
				idx = ordTupleIIHash(k0, k1) >> m.shift
				for slots[idx].used == 1 {
					idx = (idx + 1) & mask
				}
				s = &slots[idx]
			}
			s.k0 = k0
			s.k1 = k1
			s.val = v
			s.used = 1
			m.size++
			return true
		}
		if s.k0 == k0 && s.k1 == k1 {
			s.val = v
			return false
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordTupleIITypedOA[V]) delTupleII(k0, k1 int64) bool {
	slots := m.slots
	mask := m.mask
	shift := m.shift
	idx := ordTupleIIHash(k0, k1) >> shift
	for {
		s := &slots[idx]
		if s.used == 0 {
			return false
		}
		if s.k0 == k0 && s.k1 == k1 {
			hole := idx
			next := (hole + 1) & mask
			for slots[next].used == 1 {
				home := ordTupleIIHash(slots[next].k0, slots[next].k1) >> shift
				if ((hole - home) & mask) < ((next - home) & mask) {
					slots[hole] = slots[next]
					hole = next
				}
				next = (next + 1) & mask
			}
			slots[hole] = ordTupleIITypedSlot[V]{}
			m.size--
			return true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordTupleIITypedOA[V]) lookupTupleII(k0, k1 int64) (Value, bool) {
	v, ok := m.lookupTyped(k0, k1)
	if !ok {
		return Value{}, false
	}
	return m.boxV(v), true
}

func (m *ordTupleIITypedOA[V]) memberTupleII(k0, k1 int64) bool {
	_, ok := m.lookupTyped(k0, k1)
	return ok
}

func (m *ordTupleIITypedOA[V]) lookupInt(int64) (Value, bool)  { return Value{}, false }
func (m *ordTupleIITypedOA[V]) memberInt(int64) bool           { return false }
func (m *ordTupleIITypedOA[V]) delInt(int64) bool              { return false }
func (m *ordTupleIITypedOA[V]) lookupStr(string) (Value, bool) { return Value{}, false }
func (m *ordTupleIITypedOA[V]) memberStr(string) bool          { return false }
func (m *ordTupleIITypedOA[V]) delStr(string) bool             { return false }

func (m *ordTupleIITypedOA[V]) toBoxedTupleIIOA() *ordTupleIIOAMap {
	oa := newOrdTupleIIOAMap(len(m.slots))
	for i := range m.slots {
		s := &m.slots[i]
		if s.used == 1 {
			oa.insert(s.k0, s.k1, Value{}, m.boxV(s.val))
		}
	}
	return oa
}

func (m *ordTupleIITypedOA[V]) materializeInto(om *OrdMap) {
	om.tupleIIOA = m.toBoxedTupleIIOA()
	om.boxTupleII = m.boxKey
	om.size = m.size
	om.setOnly = false
}

func (m *ordTupleIITypedOA[V]) boxedOrdMap() *OrdMap {
	m.boxedOnce.Do(func() {
		if m.size == 0 {
			m.boxedMap = &ordMapEmptyInstance
			return
		}
		m.boxedMap = &OrdMap{tupleIIOA: m.toBoxedTupleIIOA(), boxTupleII: m.boxKey, size: m.size}
	})
	return m.boxedMap
}

func (m *ordTupleIITypedOA[V]) sealOwned() {}

type OrdMap struct {
	intRoot     *ordIntNode
	valRoot     *ordValNode
	tupleIIRoot *ordTupleIINode
	intFlat     *ordIntFlat
	intOA       *ordIntOAMap
	tupleIIOA   *ordTupleIIOAMap
	strOA       *ordStrOAMap
	tupleIS     *ordTupleISOAMap
	typedOA     typedOAOps
	boxTupleII  func(int64, int64) Value
	tx          uint64
	size        int
	setOnly     bool
	orderedUsed bool
	freshOnly   bool
}

func (m *OrdMap) promoteIntOAToBTree() {
	if m.intOA == nil {
		return
	}
	idx := m.intOA.ensureSorted()
	slots := m.intOA.slots
	var root *ordIntNode
	sz := 0
	for _, si := range idx {
		s := &slots[si]
		root, sz = ordIntRootInsert(root, sz, s.key, s.val, m.tx)
	}
	m.intRoot = root
	m.size = sz
	m.intOA = nil
	m.orderedUsed = true
}

func (m *OrdMap) promoteTupleIIOAToBTree() {
	if m.tupleIIOA == nil {
		return
	}
	idx := m.tupleIIOA.ensureSorted()
	slots := m.tupleIIOA.slots
	var root *ordTupleIINode
	sz := 0
	for _, si := range idx {
		s := &slots[si]
		root, sz = ordTupleIIRootInsert(root, sz, ordTupleIIKey{s.k0, s.k1}, s.origKey, s.val, m.tx)
	}
	m.tupleIIRoot = root
	m.size = sz
	m.tupleIIOA = nil
	m.orderedUsed = true
}

func ordTupleIIKeyVal(orig Value, k ordTupleIIKey, box func(int64, int64) Value) Value {
	if orig.Type != 0 {
		return orig
	}
	if box != nil {
		return box(k.k0, k.k1)
	}
	return orig
}

// OrdMapEnterOwned starts a linear owned mutation session on a fresh OrdMap
// header with a unique tx token. The caller's original OrdMap is never mutated;
// shared B-tree nodes copy on first write (COW) and mutate in place afterward,
// while string OA maps clone once on entry and mutate in O(1) in place.
func OrdMapEnterOwned(m Value) Value {
	om := rawOrdMap(m)
	tx := nextOrdMapTx()
	if om.size == 0 {
		return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&OrdMap{tx: tx, freshOnly: true})}
	}
	cp := *om
	cp.tx = tx
	cp.freshOnly = false
	if cp.typedOA != nil {
		cp.typedOA = cp.typedOA.clone()
	}
	if cp.intOA != nil {
		cp.intOA = cp.intOA.clone()
	}
	if cp.tupleIIOA != nil {
		cp.tupleIIOA = cp.tupleIIOA.clone()
	}
	if cp.strOA != nil {
		cp.strOA = cp.strOA.cloneForOwned()
	}
	return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&cp)}
}

// OrdMapIsFreshOwned reports whether m is an owned transaction that started
// from an empty map (so no slot value can share backing storage with an older
// persistent map snapshot).
func OrdMapIsFreshOwned(m Value) bool {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		return om.tx != 0 && om.freshOnly
	}
	return false
}

// OrdMapSealOwned seals a linear owned OrdMap back into a persistent immutable
// OrdMap in O(1) time. Future transactions receive a strictly newer tx token,
// so existing nodes automatically become persistent without any tree traversal.
func OrdMapSealOwned(m Value) Value {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 {
			om.tx = 0
			om.freshOnly = false
			if om.typedOA != nil {
				om.typedOA.sealOwned()
			}
			if om.size == 0 {
				return OrdMapEmptyVal
			}
		}
	}
	return m
}

func (f *ordIntFlat) lookup(k int64, size int) (Value, bool) {
	if f.bits != nil {
		if k >= f.base {
			off := uint64(k) - uint64(f.base)
			wi := off >> 6
			if wi < uint64(len(f.bits)) && (f.bits[wi]>>(off&63))&1 != 0 {
				return Value{}, true
			}
		}
		return Value{}, false
	}
	if f.dense {
		if k >= f.base {
			idx := uint64(k) - uint64(f.base)
			if idx < uint64(size) {
				if f.vals == nil {
					return Value{}, true
				}
				return f.vals[idx], true
			}
		}
		return Value{}, false
	}
	ks := f.keys
	lo, hi := 0, len(ks)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if ks[mid] < k {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(ks) && ks[lo] == k {
		if f.vals == nil {
			return Value{}, true
		}
		return f.vals[lo], true
	}
	return Value{}, false
}

func ordIntFlatFromSorted(keys []int64, vals []Value) *OrdMap {
	n := len(keys)
	if n == 0 {
		return &ordMapEmptyInstance
	}
	base := keys[0]
	dense := uint64(keys[n-1])-uint64(base) == uint64(n-1)
	return &OrdMap{
		intFlat: &ordIntFlat{keys: keys, vals: vals, base: base, dense: dense},
		size:    n,
		setOnly: vals == nil,
	}
}

func (m *OrdMap) materializeIntRoot(tx uint64) *ordIntNode {
	if m == nil || m.size == 0 {
		return nil
	}
	if m.intRoot != nil {
		return m.intRoot
	}
	ks, vs := collectOrdMapInts(m)
	if len(ks) == 0 {
		return nil
	}
	r := ordIntBulkLoad(ks, vs).intRoot
	if tx != 0 {
		// Nodes from bulk load have owner=0 (shared-safe); COW will copy on write.
	}
	return r
}

func (m *OrdMap) materializeValRoot() *ordValNode {
	if m == nil || m.size == 0 {
		return nil
	}
	if m.valRoot != nil {
		return m.valRoot
	}
	items := collectOrdMapItems(m)
	if len(items) == 0 {
		return nil
	}
	return ordValBulkLoad(items).valRoot
}

var ordMapEmptyInstance = OrdMap{}

var OrdMapEmptyVal = Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&ordMapEmptyInstance)}

func OrdMapVal(m *OrdMap) Value {
	if m == nil || (m.size == 0 && m.tx == 0) {
		return OrdMapEmptyVal
	}
	return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(m)}
}

func rawOrdMap(v Value) *OrdMap {
	if v.Type == TypeOrdMap && v.UnsafePtr != nil {
		return (*OrdMap)(v.UnsafePtr)
	}
	if v.Type == TypeAny {
		if m, ok := v.PtrVal().(*OrdMap); ok && m != nil {
			return m
		}
	}
	return &ordMapEmptyInstance
}

func AsOrdMap(v Value) *OrdMap {
	om := rawOrdMap(v)
	if om.typedOA != nil {
		if om.tx != 0 {
			om.typedOA.materializeInto(om)
			om.typedOA = nil
			return om
		}
		return om.typedOA.boxedOrdMap()
	}
	return om
}

func OrdMapSize(v Value) int64 {
	if v.Type == TypeOrdMap && v.UnsafePtr != nil {
		return int64((*OrdMap)(v.UnsafePtr).size)
	}
	return int64(rawOrdMap(v).size)
}

func OrdMapIsEmpty(v Value) bool {
	if v.Type == TypeOrdMap && v.UnsafePtr != nil {
		return (*OrdMap)(v.UnsafePtr).size == 0
	}
	return rawOrdMap(v).size == 0
}

func OrdMapSingleton(k, v Value) Value {
	if k.Type == TypeInt {
		root := &ordIntNode{n: 1, leaf: true}
		root.keys[0] = k.IntVal
		root.vals[0] = v
		return OrdMapVal(&OrdMap{intRoot: root, size: 1})
	}
	root := &ordValNode{n: 1, leaf: true}
	root.items[0] = OrdMapItem{Key: k, Val: v}
	return OrdMapVal(&OrdMap{valRoot: root, size: 1})
}

func OrdMapSingletonVal(k, v Value) Value {
	root := &ordValNode{n: 1, leaf: true}
	root.items[0] = OrdMapItem{Key: k, Val: v}
	return OrdMapVal(&OrdMap{valRoot: root, size: 1})
}

// --- ordIntNode methods ---

func (n *ordIntNode) writable(tx uint64) *ordIntNode {
	if tx != 0 && n.owner == tx {
		return n
	}
	c := *n
	c.owner = tx
	return &c
}

func (n *ordIntNode) find(k int64) (int, bool) {
	lo, hi := 0, int(n.n)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if n.keys[mid] < k {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < int(n.n) && n.keys[lo] == k {
		return lo, true
	}
	return lo, false
}

func (n *ordIntNode) lookup(k int64) (Value, bool) {
	cur := n
	for cur != nil {
		lo, hi := 0, int(cur.n)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			if cur.keys[mid] < k {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < int(cur.n) && cur.keys[lo] == k {
			return cur.vals[lo], true
		}
		if cur.leaf {
			return Value{}, false
		}
		cur = cur.children[lo]
	}
	return Value{}, false
}

func (n *ordIntNode) insert(k int64, v Value, tx uint64) (*ordIntNode, int64, Value, *ordIntNode, bool) {
	i, found := n.find(k)
	nn := n.writable(tx)
	if found {
		nn.vals[i] = v
		return nn, 0, Value{}, nil, true
	}
	var replaced bool
	var splitK int64
	var splitV Value
	var rightChild *ordIntNode
	if nn.leaf {
		copy(nn.keys[i+1:nn.n+1], nn.keys[i:nn.n])
		copy(nn.vals[i+1:nn.n+1], nn.vals[i:nn.n])
		nn.keys[i] = k
		nn.vals[i] = v
		nn.n++
	} else {
		var childNew *ordIntNode
		childNew, splitK, splitV, rightChild, replaced = nn.children[i].insert(k, v, tx)
		nn.children[i] = childNew
		if rightChild != nil {
			copy(nn.keys[i+1:nn.n+1], nn.keys[i:nn.n])
			copy(nn.vals[i+1:nn.n+1], nn.vals[i:nn.n])
			copy(nn.children[i+2:nn.n+2], nn.children[i+1:nn.n+1])
			nn.keys[i] = splitK
			nn.vals[i] = splitV
			nn.children[i+1] = rightChild
			nn.n++
		}
	}
	if int(nn.n) > ordMaxItems {
		upK := nn.keys[ordSplitMid]
		upV := nn.vals[ordSplitMid]
		rn := nn.n - ordSplitMid - 1
		right := &ordIntNode{owner: tx, n: rn, leaf: nn.leaf}
		copy(right.keys[:rn], nn.keys[ordSplitMid+1:nn.n])
		copy(right.vals[:rn], nn.vals[ordSplitMid+1:nn.n])
		for j := ordSplitMid; j < int(nn.n); j++ {
			nn.vals[j] = Value{}
		}
		if !nn.leaf {
			copy(right.children[:rn+1], nn.children[ordSplitMid+1:nn.n+1])
			for j := ordSplitMid + 1; j <= int(nn.n); j++ {
				nn.children[j] = nil
			}
		}
		nn.n = ordSplitMid
		return nn, upK, upV, right, replaced
	}
	return nn, 0, Value{}, nil, replaced
}

func (n *ordIntNode) delete(k int64, tx uint64) (*ordIntNode, bool) {
	i, found := n.find(k)
	if n.leaf {
		if !found {
			return n, false
		}
		nn := n.writable(tx)
		copy(nn.keys[i:nn.n-1], nn.keys[i+1:nn.n])
		copy(nn.vals[i:nn.n-1], nn.vals[i+1:nn.n])
		nn.n--
		nn.vals[nn.n] = Value{}
		return nn, true
	}
	if found {
		nn := n.writable(tx)
		predChild, predK, predV := nn.children[i].deleteMax(tx)
		nn.keys[i] = predK
		nn.vals[i] = predV
		nn.children[i] = predChild
		nn.rebalanceChild(i, tx)
		return nn, true
	}
	childNew, deleted := n.children[i].delete(k, tx)
	if !deleted {
		return n, false
	}
	nn := n.writable(tx)
	nn.children[i] = childNew
	nn.rebalanceChild(i, tx)
	return nn, true
}

func (n *ordIntNode) deleteMax(tx uint64) (*ordIntNode, int64, Value) {
	nn := n.writable(tx)
	if nn.leaf {
		last := int(nn.n) - 1
		k, v := nn.keys[last], nn.vals[last]
		nn.vals[last] = Value{}
		nn.n--
		return nn, k, v
	}
	lastChild := int(nn.n)
	childNew, k, v := nn.children[lastChild].deleteMax(tx)
	nn.children[lastChild] = childNew
	nn.rebalanceChild(lastChild, tx)
	return nn, k, v
}

func (n *ordIntNode) rebalanceChild(i int, tx uint64) {
	child := n.children[i]
	if int(child.n) >= ordMinItems {
		return
	}
	if i > 0 && int(n.children[i-1].n) > ordMinItems {
		left := n.children[i-1].writable(tx)
		c := child.writable(tx)
		copy(c.keys[1:c.n+1], c.keys[:c.n])
		copy(c.vals[1:c.n+1], c.vals[:c.n])
		c.keys[0] = n.keys[i-1]
		c.vals[0] = n.vals[i-1]
		if !left.leaf {
			copy(c.children[1:c.n+2], c.children[:c.n+1])
			c.children[0] = left.children[left.n]
			left.children[left.n] = nil
		}
		c.n++
		leftLast := int(left.n) - 1
		n.keys[i-1] = left.keys[leftLast]
		n.vals[i-1] = left.vals[leftLast]
		left.vals[leftLast] = Value{}
		left.n--
		n.children[i-1] = left
		n.children[i] = c
		return
	}
	if i < int(n.n) && int(n.children[i+1].n) > ordMinItems {
		right := n.children[i+1].writable(tx)
		c := child.writable(tx)
		c.keys[c.n] = n.keys[i]
		c.vals[c.n] = n.vals[i]
		if !right.leaf {
			c.children[c.n+1] = right.children[0]
			copy(right.children[:right.n], right.children[1:right.n+1])
			right.children[right.n] = nil
		}
		c.n++
		n.keys[i] = right.keys[0]
		n.vals[i] = right.vals[0]
		copy(right.keys[:right.n-1], right.keys[1:right.n])
		copy(right.vals[:right.n-1], right.vals[1:right.n])
		right.n--
		right.vals[right.n] = Value{}
		n.children[i] = c
		n.children[i+1] = right
		return
	}
	if i > 0 {
		left := n.children[i-1].writable(tx)
		ln := int(left.n)
		left.keys[ln] = n.keys[i-1]
		left.vals[ln] = n.vals[i-1]
		copy(left.keys[ln+1:ln+1+int(child.n)], child.keys[:child.n])
		copy(left.vals[ln+1:ln+1+int(child.n)], child.vals[:child.n])
		if !child.leaf {
			copy(left.children[ln+1:ln+1+int(child.n)+1], child.children[:child.n+1])
		}
		left.n = uint8(ln + 1 + int(child.n))
		copy(n.keys[i-1:n.n-1], n.keys[i:n.n])
		copy(n.vals[i-1:n.n-1], n.vals[i:n.n])
		copy(n.children[i:n.n], n.children[i+1:n.n+1])
		n.vals[n.n-1] = Value{}
		n.children[n.n] = nil
		n.n--
		n.children[i-1] = left
	} else {
		c := child.writable(tx)
		right := n.children[1]
		cn := int(c.n)
		c.keys[cn] = n.keys[0]
		c.vals[cn] = n.vals[0]
		copy(c.keys[cn+1:cn+1+int(right.n)], right.keys[:right.n])
		copy(c.vals[cn+1:cn+1+int(right.n)], right.vals[:right.n])
		if !right.leaf {
			copy(c.children[cn+1:cn+1+int(right.n)+1], right.children[:right.n+1])
		}
		c.n = uint8(cn + 1 + int(right.n))
		copy(n.keys[0:n.n-1], n.keys[1:n.n])
		copy(n.vals[0:n.n-1], n.vals[1:n.n])
		copy(n.children[1:n.n], n.children[2:n.n+1])
		n.vals[n.n-1] = Value{}
		n.children[n.n] = nil
		n.n--
		n.children[0] = c
	}
}

func (n *ordIntNode) foldlInt(acc int64, f func(int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, n.vals[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlInt(acc, f)
		acc = f(acc, n.vals[i])
	}
	return n.children[n.n].foldlInt(acc, f)
}

func (n *ordIntNode) foldlKeysInt(acc int64, f func(int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, Int(n.keys[i]))
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlKeysInt(acc, f)
		acc = f(acc, Int(n.keys[i]))
	}
	return n.children[n.n].foldlKeysInt(acc, f)
}

func (n *ordIntNode) foldlIntKeysRaw(acc int64, f func(int64, int64) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, n.keys[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlIntKeysRaw(acc, f)
		acc = f(acc, n.keys[i])
	}
	return n.children[n.n].foldlIntKeysRaw(acc, f)
}

func (n *ordIntNode) foldlWithKeyInt(acc int64, f func(Value, int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(Int(n.keys[i]), acc, n.vals[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlWithKeyInt(acc, f)
		acc = f(Int(n.keys[i]), acc, n.vals[i])
	}
	return n.children[n.n].foldlWithKeyInt(acc, f)
}

func (n *ordIntNode) foldlWithKey(acc Value, f func(Value, Value, Value) Value) Value {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, Int(n.keys[i]), n.vals[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlWithKey(acc, f)
		acc = f(acc, Int(n.keys[i]), n.vals[i])
	}
	return n.children[n.n].foldlWithKey(acc, f)
}

func (n *ordIntNode) foldrWithKey(acc Value, f func(Value, Value, Value) Value) Value {
	if n.leaf {
		for i := int(n.n) - 1; i >= 0; i-- {
			acc = f(acc, Int(n.keys[i]), n.vals[i])
		}
		return acc
	}
	acc = n.children[n.n].foldrWithKey(acc, f)
	for i := int(n.n) - 1; i >= 0; i-- {
		acc = f(acc, Int(n.keys[i]), n.vals[i])
		acc = n.children[i].foldrWithKey(acc, f)
	}
	return acc
}

func (n *ordIntNode) mapValues(f func(Value) Value) *ordIntNode {
	if n == nil {
		return nil
	}
	nn := &ordIntNode{n: n.n, leaf: n.leaf}
	copy(nn.keys[:n.n], n.keys[:n.n])
	for i := 0; i < int(n.n); i++ {
		nn.vals[i] = f(n.vals[i])
	}
	if !n.leaf {
		for i := 0; i <= int(n.n); i++ {
			nn.children[i] = n.children[i].mapValues(f)
		}
	}
	return nn
}

// --- ordTupleIINode methods (32-way COW B-tree for Tuple Int Int keys) ---

func ordTupleIICmp(a, b ordTupleIIKey) int {
	if a.k0 < b.k0 {
		return -1
	}
	if a.k0 > b.k0 {
		return 1
	}
	if a.k1 < b.k1 {
		return -1
	}
	if a.k1 > b.k1 {
		return 1
	}
	return 0
}

func (n *ordTupleIINode) writable(tx uint64) *ordTupleIINode {
	if tx != 0 && n.owner == tx {
		return n
	}
	c := *n
	c.owner = tx
	return &c
}

func (n *ordTupleIINode) find(k ordTupleIIKey) (int, bool) {
	lo, hi := 0, int(n.n)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		mk := n.keys[mid]
		if mk.k0 < k.k0 || (mk.k0 == k.k0 && mk.k1 < k.k1) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < int(n.n) && n.keys[lo] == k {
		return lo, true
	}
	return lo, false
}

func (n *ordTupleIINode) lookup(k ordTupleIIKey) (Value, bool) {
	cur := n
	for cur != nil {
		lo, hi := 0, int(cur.n)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			mk := cur.keys[mid]
			if mk.k0 < k.k0 || (mk.k0 == k.k0 && mk.k1 < k.k1) {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < int(cur.n) && cur.keys[lo] == k {
			return cur.vals[lo], true
		}
		if cur.leaf {
			return Value{}, false
		}
		cur = cur.children[lo]
	}
	return Value{}, false
}

func (n *ordTupleIINode) insert(k ordTupleIIKey, origKey, v Value, tx uint64) (*ordTupleIINode, ordTupleIIKey, Value, Value, *ordTupleIINode, bool) {
	i, found := n.find(k)
	nn := n.writable(tx)
	if found {
		if origKey.Type != 0 {
			nn.origKeys[i] = origKey
		}
		nn.vals[i] = v
		return nn, ordTupleIIKey{}, Value{}, Value{}, nil, true
	}
	var replaced bool
	var splitK ordTupleIIKey
	var splitOrig, splitV Value
	var rightChild *ordTupleIINode
	if nn.leaf {
		copy(nn.keys[i+1:nn.n+1], nn.keys[i:nn.n])
		copy(nn.origKeys[i+1:nn.n+1], nn.origKeys[i:nn.n])
		copy(nn.vals[i+1:nn.n+1], nn.vals[i:nn.n])
		nn.keys[i] = k
		nn.origKeys[i] = origKey
		nn.vals[i] = v
		nn.n++
	} else {
		var childNew *ordTupleIINode
		childNew, splitK, splitOrig, splitV, rightChild, replaced = nn.children[i].insert(k, origKey, v, tx)
		nn.children[i] = childNew
		if rightChild != nil {
			copy(nn.keys[i+1:nn.n+1], nn.keys[i:nn.n])
			copy(nn.origKeys[i+1:nn.n+1], nn.origKeys[i:nn.n])
			copy(nn.vals[i+1:nn.n+1], nn.vals[i:nn.n])
			copy(nn.children[i+2:nn.n+2], nn.children[i+1:nn.n+1])
			nn.keys[i] = splitK
			nn.origKeys[i] = splitOrig
			nn.vals[i] = splitV
			nn.children[i+1] = rightChild
			nn.n++
		}
	}
	if int(nn.n) > ordMaxItems {
		upK := nn.keys[ordSplitMid]
		upOrig := nn.origKeys[ordSplitMid]
		upV := nn.vals[ordSplitMid]
		rn := nn.n - ordSplitMid - 1
		right := &ordTupleIINode{owner: tx, n: rn, leaf: nn.leaf}
		copy(right.keys[:rn], nn.keys[ordSplitMid+1:nn.n])
		copy(right.origKeys[:rn], nn.origKeys[ordSplitMid+1:nn.n])
		copy(right.vals[:rn], nn.vals[ordSplitMid+1:nn.n])
		for j := ordSplitMid; j < int(nn.n); j++ {
			nn.origKeys[j] = Value{}
			nn.vals[j] = Value{}
		}
		if !nn.leaf {
			copy(right.children[:rn+1], nn.children[ordSplitMid+1:nn.n+1])
			for j := ordSplitMid + 1; j <= int(nn.n); j++ {
				nn.children[j] = nil
			}
		}
		nn.n = ordSplitMid
		return nn, upK, upOrig, upV, right, replaced
	}
	return nn, ordTupleIIKey{}, Value{}, Value{}, nil, replaced
}

func (n *ordTupleIINode) delete(k ordTupleIIKey, tx uint64) (*ordTupleIINode, bool) {
	i, found := n.find(k)
	if n.leaf {
		if !found {
			return n, false
		}
		nn := n.writable(tx)
		copy(nn.keys[i:nn.n-1], nn.keys[i+1:nn.n])
		copy(nn.origKeys[i:nn.n-1], nn.origKeys[i+1:nn.n])
		copy(nn.vals[i:nn.n-1], nn.vals[i+1:nn.n])
		nn.n--
		nn.origKeys[nn.n] = Value{}
		nn.vals[nn.n] = Value{}
		return nn, true
	}
	if found {
		nn := n.writable(tx)
		predChild, predK, predOrig, predV := nn.children[i].deleteMax(tx)
		nn.keys[i] = predK
		nn.origKeys[i] = predOrig
		nn.vals[i] = predV
		nn.children[i] = predChild
		nn.rebalanceChild(i, tx)
		return nn, true
	}
	childNew, deleted := n.children[i].delete(k, tx)
	if !deleted {
		return n, false
	}
	nn := n.writable(tx)
	nn.children[i] = childNew
	nn.rebalanceChild(i, tx)
	return nn, true
}

func (n *ordTupleIINode) deleteMax(tx uint64) (*ordTupleIINode, ordTupleIIKey, Value, Value) {
	nn := n.writable(tx)
	if nn.leaf {
		last := int(nn.n) - 1
		k, orig, v := nn.keys[last], nn.origKeys[last], nn.vals[last]
		nn.origKeys[last] = Value{}
		nn.vals[last] = Value{}
		nn.n--
		return nn, k, orig, v
	}
	lastChild := int(nn.n)
	childNew, k, orig, v := nn.children[lastChild].deleteMax(tx)
	nn.children[lastChild] = childNew
	nn.rebalanceChild(lastChild, tx)
	return nn, k, orig, v
}

func (n *ordTupleIINode) rebalanceChild(i int, tx uint64) {
	child := n.children[i]
	if int(child.n) >= ordMinItems {
		return
	}
	if i > 0 && int(n.children[i-1].n) > ordMinItems {
		left := n.children[i-1].writable(tx)
		c := child.writable(tx)
		copy(c.keys[1:c.n+1], c.keys[:c.n])
		copy(c.origKeys[1:c.n+1], c.origKeys[:c.n])
		copy(c.vals[1:c.n+1], c.vals[:c.n])
		c.keys[0] = n.keys[i-1]
		c.origKeys[0] = n.origKeys[i-1]
		c.vals[0] = n.vals[i-1]
		if !left.leaf {
			copy(c.children[1:c.n+2], c.children[:c.n+1])
			c.children[0] = left.children[left.n]
			left.children[left.n] = nil
		}
		c.n++
		leftLast := int(left.n) - 1
		n.keys[i-1] = left.keys[leftLast]
		n.origKeys[i-1] = left.origKeys[leftLast]
		n.vals[i-1] = left.vals[leftLast]
		left.origKeys[leftLast] = Value{}
		left.vals[leftLast] = Value{}
		left.n--
		n.children[i-1] = left
		n.children[i] = c
		return
	}
	if i < int(n.n) && int(n.children[i+1].n) > ordMinItems {
		right := n.children[i+1].writable(tx)
		c := child.writable(tx)
		c.keys[c.n] = n.keys[i]
		c.origKeys[c.n] = n.origKeys[i]
		c.vals[c.n] = n.vals[i]
		if !right.leaf {
			c.children[c.n+1] = right.children[0]
			copy(right.children[:right.n], right.children[1:right.n+1])
			right.children[right.n] = nil
		}
		c.n++
		n.keys[i] = right.keys[0]
		n.origKeys[i] = right.origKeys[0]
		n.vals[i] = right.vals[0]
		copy(right.keys[:right.n-1], right.keys[1:right.n])
		copy(right.origKeys[:right.n-1], right.origKeys[1:right.n])
		copy(right.vals[:right.n-1], right.vals[1:right.n])
		right.n--
		right.origKeys[right.n] = Value{}
		right.vals[right.n] = Value{}
		n.children[i] = c
		n.children[i+1] = right
		return
	}
	if i > 0 {
		left := n.children[i-1].writable(tx)
		ln := int(left.n)
		left.keys[ln] = n.keys[i-1]
		left.origKeys[ln] = n.origKeys[i-1]
		left.vals[ln] = n.vals[i-1]
		copy(left.keys[ln+1:ln+1+int(child.n)], child.keys[:child.n])
		copy(left.origKeys[ln+1:ln+1+int(child.n)], child.origKeys[:child.n])
		copy(left.vals[ln+1:ln+1+int(child.n)], child.vals[:child.n])
		if !child.leaf {
			copy(left.children[ln+1:ln+1+int(child.n)+1], child.children[:child.n+1])
		}
		left.n = uint8(ln + 1 + int(child.n))
		copy(n.keys[i-1:n.n-1], n.keys[i:n.n])
		copy(n.origKeys[i-1:n.n-1], n.origKeys[i:n.n])
		copy(n.vals[i-1:n.n-1], n.vals[i:n.n])
		copy(n.children[i:n.n], n.children[i+1:n.n+1])
		n.origKeys[n.n-1] = Value{}
		n.vals[n.n-1] = Value{}
		n.children[n.n] = nil
		n.n--
		n.children[i-1] = left
	} else {
		c := child.writable(tx)
		right := n.children[1]
		cn := int(c.n)
		c.keys[cn] = n.keys[0]
		c.origKeys[cn] = n.origKeys[0]
		c.vals[cn] = n.vals[0]
		copy(c.keys[cn+1:cn+1+int(right.n)], right.keys[:right.n])
		copy(c.origKeys[cn+1:cn+1+int(right.n)], right.origKeys[:right.n])
		copy(c.vals[cn+1:cn+1+int(right.n)], right.vals[:right.n])
		if !right.leaf {
			copy(c.children[cn+1:cn+1+int(right.n)+1], right.children[:right.n+1])
		}
		c.n = uint8(cn + 1 + int(right.n))
		copy(n.keys[0:n.n-1], n.keys[1:n.n])
		copy(n.origKeys[0:n.n-1], n.origKeys[1:n.n])
		copy(n.vals[0:n.n-1], n.vals[1:n.n])
		copy(n.children[1:n.n], n.children[2:n.n+1])
		n.origKeys[n.n-1] = Value{}
		n.vals[n.n-1] = Value{}
		n.children[n.n] = nil
		n.n--
		n.children[0] = c
	}
}

func ordTupleIIRootInsert(root *ordTupleIINode, size int, k ordTupleIIKey, origKey, v Value, tx uint64) (*ordTupleIINode, int) {
	if root == nil {
		r := &ordTupleIINode{owner: tx, n: 1, leaf: true}
		r.keys[0] = k
		r.origKeys[0] = origKey
		r.vals[0] = v
		return r, 1
	}
	newRoot, splitK, splitOrig, splitV, rightNode, replaced := root.insert(k, origKey, v, tx)
	if !replaced {
		size++
	}
	if rightNode != nil {
		nr := &ordTupleIINode{owner: tx, n: 1, leaf: false}
		nr.keys[0] = splitK
		nr.origKeys[0] = splitOrig
		nr.vals[0] = splitV
		nr.children[0] = newRoot
		nr.children[1] = rightNode
		return nr, size
	}
	return newRoot, size
}

func ordTupleIIRootDelete(root *ordTupleIINode, size int, k ordTupleIIKey, tx uint64) (*ordTupleIINode, int, bool) {
	if root == nil {
		return nil, 0, false
	}
	newRoot, deleted := root.delete(k, tx)
	if !deleted {
		return root, size, false
	}
	if newRoot.n == 0 {
		if !newRoot.leaf {
			newRoot = newRoot.children[0]
		} else {
			newRoot = nil
		}
	}
	return newRoot, size - 1, true
}

func (n *ordTupleIINode) foldlInt(acc int64, f func(int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, n.vals[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlInt(acc, f)
		acc = f(acc, n.vals[i])
	}
	return n.children[n.n].foldlInt(acc, f)
}

func (n *ordTupleIINode) foldlKeysInt(acc int64, box func(int64, int64) Value, f func(int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box))
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlKeysInt(acc, box, f)
		acc = f(acc, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box))
	}
	return n.children[n.n].foldlKeysInt(acc, box, f)
}

func (n *ordTupleIINode) foldlWithKeyInt(acc int64, box func(int64, int64) Value, f func(Value, int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), acc, n.vals[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlWithKeyInt(acc, box, f)
		acc = f(ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), acc, n.vals[i])
	}
	return n.children[n.n].foldlWithKeyInt(acc, box, f)
}

func (n *ordTupleIINode) foldlWithKey(acc Value, box func(int64, int64) Value, f func(Value, Value, Value) Value) Value {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), n.vals[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlWithKey(acc, box, f)
		acc = f(acc, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), n.vals[i])
	}
	return n.children[n.n].foldlWithKey(acc, box, f)
}

func (n *ordTupleIINode) foldrWithKey(acc Value, box func(int64, int64) Value, f func(Value, Value, Value) Value) Value {
	if n.leaf {
		for i := int(n.n) - 1; i >= 0; i-- {
			acc = f(acc, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), n.vals[i])
		}
		return acc
	}
	acc = n.children[n.n].foldrWithKey(acc, box, f)
	for i := int(n.n) - 1; i >= 0; i-- {
		acc = f(acc, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), n.vals[i])
		acc = n.children[i].foldrWithKey(acc, box, f)
	}
	return acc
}

func (n *ordTupleIINode) mapValues(f func(Value) Value) *ordTupleIINode {
	if n == nil {
		return nil
	}
	nn := &ordTupleIINode{n: n.n, leaf: n.leaf}
	copy(nn.keys[:n.n], n.keys[:n.n])
	copy(nn.origKeys[:n.n], n.origKeys[:n.n])
	for i := 0; i < int(n.n); i++ {
		nn.vals[i] = f(n.vals[i])
	}
	if !n.leaf {
		for i := 0; i <= int(n.n); i++ {
			nn.children[i] = n.children[i].mapValues(f)
		}
	}
	return nn
}

func collectOrdTupleIIItems(n *ordTupleIINode, box func(int64, int64) Value, items *[]OrdMapItem) {
	if n == nil {
		return
	}
	cnt := int(n.n)
	if n.leaf {
		for i := 0; i < cnt; i++ {
			*items = append(*items, OrdMapItem{Key: ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), Val: n.vals[i]})
		}
		return
	}
	for i := 0; i < cnt; i++ {
		collectOrdTupleIIItems(n.children[i], box, items)
		*items = append(*items, OrdMapItem{Key: ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), Val: n.vals[i]})
	}
	collectOrdTupleIIItems(n.children[cnt], box, items)
}

func collectOrdTupleIIValues(n *ordTupleIINode, out *[]Value) {
	if n == nil {
		return
	}
	cnt := int(n.n)
	if n.leaf {
		*out = append(*out, n.vals[:cnt]...)
		return
	}
	for i := 0; i < cnt; i++ {
		collectOrdTupleIIValues(n.children[i], out)
		*out = append(*out, n.vals[i])
	}
	collectOrdTupleIIValues(n.children[cnt], out)
}

func collectOrdTupleIIKeys(n *ordTupleIINode, box func(int64, int64) Value, out *[]Value) {
	if n == nil {
		return
	}
	cnt := int(n.n)
	if n.leaf {
		for i := 0; i < cnt; i++ {
			*out = append(*out, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box))
		}
		return
	}
	for i := 0; i < cnt; i++ {
		collectOrdTupleIIKeys(n.children[i], box, out)
		*out = append(*out, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box))
	}
	collectOrdTupleIIKeys(n.children[cnt], box, out)
}

// --- ordValNode methods ---

func (n *ordValNode) writable(tx uint64) *ordValNode {
	if tx != 0 && n.owner == tx {
		return n
	}
	c := *n
	c.owner = tx
	return &c
}

func (n *ordValNode) findCmp(k Value, cmp func(Value, Value) int) (int, bool) {
	lo, hi := 0, int(n.n)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		c := cmp(k, n.items[mid].Key)
		if c > 0 {
			lo = mid + 1
		} else if c < 0 {
			hi = mid
		} else {
			return mid, true
		}
	}
	return lo, false
}

func (n *ordValNode) findStr(k string) (int, bool) {
	lo, hi := 0, int(n.n)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		mk := StrValue(n.items[mid].Key)
		if mk < k {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < int(n.n) && StrValue(n.items[lo].Key) == k {
		return lo, true
	}
	return lo, false
}

func (n *ordValNode) lookupCmp(k Value, cmp func(Value, Value) int) (Value, bool) {
	cur := n
	for cur != nil {
		i, found := cur.findCmp(k, cmp)
		if found {
			return cur.items[i].Val, true
		}
		if cur.leaf {
			return Value{}, false
		}
		cur = cur.children[i]
	}
	return Value{}, false
}

func (n *ordValNode) lookupStr(k string) (Value, bool) {
	cur := n
	for cur != nil {
		i, found := cur.findStr(k)
		if found {
			return cur.items[i].Val, true
		}
		if cur.leaf {
			return Value{}, false
		}
		cur = cur.children[i]
	}
	return Value{}, false
}

func (n *ordValNode) insertCmp(k, v Value, cmp func(Value, Value) int, replaceKey bool, tx uint64) (*ordValNode, OrdMapItem, *ordValNode, bool) {
	i, found := n.findCmp(k, cmp)
	nn := n.writable(tx)
	if found {
		if replaceKey {
			nn.items[i].Key = k
		}
		nn.items[i].Val = v
		return nn, OrdMapItem{}, nil, true
	}
	var replaced bool
	var splitItem OrdMapItem
	var rightChild *ordValNode
	if nn.leaf {
		copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
		nn.items[i] = OrdMapItem{Key: k, Val: v}
		nn.n++
	} else {
		var childNew *ordValNode
		childNew, splitItem, rightChild, replaced = nn.children[i].insertCmp(k, v, cmp, replaceKey, tx)
		nn.children[i] = childNew
		if rightChild != nil {
			copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
			copy(nn.children[i+2:nn.n+2], nn.children[i+1:nn.n+1])
			nn.items[i] = splitItem
			nn.children[i+1] = rightChild
			nn.n++
		}
	}
	if int(nn.n) > ordMaxItems {
		up := nn.items[ordSplitMid]
		rn := nn.n - ordSplitMid - 1
		right := &ordValNode{owner: tx, n: rn, leaf: nn.leaf}
		copy(right.items[:rn], nn.items[ordSplitMid+1:nn.n])
		for j := ordSplitMid; j < int(nn.n); j++ {
			nn.items[j] = OrdMapItem{}
		}
		if !nn.leaf {
			copy(right.children[:rn+1], nn.children[ordSplitMid+1:nn.n+1])
			for j := ordSplitMid + 1; j <= int(nn.n); j++ {
				nn.children[j] = nil
			}
		}
		nn.n = ordSplitMid
		return nn, up, right, replaced
	}
	return nn, OrdMapItem{}, nil, replaced
}

func (n *ordValNode) insertStr(k string, kv, v Value, tx uint64) (*ordValNode, OrdMapItem, *ordValNode, bool) {
	i, found := n.findStr(k)
	nn := n.writable(tx)
	if found {
		nn.items[i].Val = v
		return nn, OrdMapItem{}, nil, true
	}
	var replaced bool
	var splitItem OrdMapItem
	var rightChild *ordValNode
	if nn.leaf {
		copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
		nn.items[i] = OrdMapItem{Key: kv, Val: v}
		nn.n++
	} else {
		var childNew *ordValNode
		childNew, splitItem, rightChild, replaced = nn.children[i].insertStr(k, kv, v, tx)
		nn.children[i] = childNew
		if rightChild != nil {
			copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
			copy(nn.children[i+2:nn.n+2], nn.children[i+1:nn.n+1])
			nn.items[i] = splitItem
			nn.children[i+1] = rightChild
			nn.n++
		}
	}
	if int(nn.n) > ordMaxItems {
		up := nn.items[ordSplitMid]
		rn := nn.n - ordSplitMid - 1
		right := &ordValNode{owner: tx, n: rn, leaf: nn.leaf}
		copy(right.items[:rn], nn.items[ordSplitMid+1:nn.n])
		for j := ordSplitMid; j < int(nn.n); j++ {
			nn.items[j] = OrdMapItem{}
		}
		if !nn.leaf {
			copy(right.children[:rn+1], nn.children[ordSplitMid+1:nn.n+1])
			for j := ordSplitMid + 1; j <= int(nn.n); j++ {
				nn.children[j] = nil
			}
		}
		nn.n = ordSplitMid
		return nn, up, right, replaced
	}
	return nn, OrdMapItem{}, nil, replaced
}

func (n *ordValNode) deleteCmp(k Value, cmp func(Value, Value) int, tx uint64) (*ordValNode, bool) {
	i, found := n.findCmp(k, cmp)
	if n.leaf {
		if !found {
			return n, false
		}
		nn := n.writable(tx)
		copy(nn.items[i:nn.n-1], nn.items[i+1:nn.n])
		nn.n--
		nn.items[nn.n] = OrdMapItem{}
		return nn, true
	}
	if found {
		nn := n.writable(tx)
		predChild, predItem := nn.children[i].deleteMax(tx)
		nn.items[i] = predItem
		nn.children[i] = predChild
		nn.rebalanceChild(i, tx)
		return nn, true
	}
	childNew, deleted := n.children[i].deleteCmp(k, cmp, tx)
	if !deleted {
		return n, false
	}
	nn := n.writable(tx)
	nn.children[i] = childNew
	nn.rebalanceChild(i, tx)
	return nn, true
}

func (n *ordValNode) deleteStr(k string, tx uint64) (*ordValNode, bool) {
	i, found := n.findStr(k)
	if n.leaf {
		if !found {
			return n, false
		}
		nn := n.writable(tx)
		copy(nn.items[i:nn.n-1], nn.items[i+1:nn.n])
		nn.n--
		nn.items[nn.n] = OrdMapItem{}
		return nn, true
	}
	if found {
		nn := n.writable(tx)
		predChild, predItem := nn.children[i].deleteMax(tx)
		nn.items[i] = predItem
		nn.children[i] = predChild
		nn.rebalanceChild(i, tx)
		return nn, true
	}
	childNew, deleted := n.children[i].deleteStr(k, tx)
	if !deleted {
		return n, false
	}
	nn := n.writable(tx)
	nn.children[i] = childNew
	nn.rebalanceChild(i, tx)
	return nn, true
}

func (n *ordValNode) deleteMax(tx uint64) (*ordValNode, OrdMapItem) {
	nn := n.writable(tx)
	if nn.leaf {
		last := int(nn.n) - 1
		item := nn.items[last]
		nn.items[last] = OrdMapItem{}
		nn.n--
		return nn, item
	}
	lastChild := int(nn.n)
	childNew, item := nn.children[lastChild].deleteMax(tx)
	nn.children[lastChild] = childNew
	nn.rebalanceChild(lastChild, tx)
	return nn, item
}

func (n *ordValNode) rebalanceChild(i int, tx uint64) {
	child := n.children[i]
	if int(child.n) >= ordMinItems {
		return
	}
	if i > 0 && int(n.children[i-1].n) > ordMinItems {
		left := n.children[i-1].writable(tx)
		c := child.writable(tx)
		copy(c.items[1:c.n+1], c.items[:c.n])
		c.items[0] = n.items[i-1]
		if !left.leaf {
			copy(c.children[1:c.n+2], c.children[:c.n+1])
			c.children[0] = left.children[left.n]
			left.children[left.n] = nil
		}
		c.n++
		leftLast := int(left.n) - 1
		n.items[i-1] = left.items[leftLast]
		left.items[leftLast] = OrdMapItem{}
		left.n--
		n.children[i-1] = left
		n.children[i] = c
		return
	}
	if i < int(n.n) && int(n.children[i+1].n) > ordMinItems {
		right := n.children[i+1].writable(tx)
		c := child.writable(tx)
		c.items[c.n] = n.items[i]
		if !right.leaf {
			c.children[c.n+1] = right.children[0]
			copy(right.children[:right.n], right.children[1:right.n+1])
			right.children[right.n] = nil
		}
		c.n++
		n.items[i] = right.items[0]
		copy(right.items[:right.n-1], right.items[1:right.n])
		right.n--
		right.items[right.n] = OrdMapItem{}
		n.children[i] = c
		n.children[i+1] = right
		return
	}
	if i > 0 {
		left := n.children[i-1].writable(tx)
		ln := int(left.n)
		left.items[ln] = n.items[i-1]
		copy(left.items[ln+1:ln+1+int(child.n)], child.items[:child.n])
		if !child.leaf {
			copy(left.children[ln+1:ln+1+int(child.n)+1], child.children[:child.n+1])
		}
		left.n = uint8(ln + 1 + int(child.n))
		copy(n.items[i-1:n.n-1], n.items[i:n.n])
		copy(n.children[i:n.n], n.children[i+1:n.n+1])
		n.items[n.n-1] = OrdMapItem{}
		n.children[n.n] = nil
		n.n--
		n.children[i-1] = left
	} else {
		c := child.writable(tx)
		right := n.children[1]
		cn := int(c.n)
		c.items[cn] = n.items[0]
		copy(c.items[cn+1:cn+1+int(right.n)], right.items[:right.n])
		if !right.leaf {
			copy(c.children[cn+1:cn+1+int(right.n)+1], right.children[:right.n+1])
		}
		c.n = uint8(cn + 1 + int(right.n))
		copy(n.items[0:n.n-1], n.items[1:n.n])
		copy(n.children[1:n.n], n.children[2:n.n+1])
		n.items[n.n-1] = OrdMapItem{}
		n.children[n.n] = nil
		n.n--
		n.children[0] = c
	}
}

func (n *ordValNode) foldlInt(acc int64, f func(int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, n.items[i].Val)
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlInt(acc, f)
		acc = f(acc, n.items[i].Val)
	}
	return n.children[n.n].foldlInt(acc, f)
}

func (n *ordValNode) foldlKeysInt(acc int64, f func(int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, n.items[i].Key)
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlKeysInt(acc, f)
		acc = f(acc, n.items[i].Key)
	}
	return n.children[n.n].foldlKeysInt(acc, f)
}

func (n *ordValNode) foldlWithKeyInt(acc int64, f func(Value, int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(n.items[i].Key, acc, n.items[i].Val)
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlWithKeyInt(acc, f)
		acc = f(n.items[i].Key, acc, n.items[i].Val)
	}
	return n.children[n.n].foldlWithKeyInt(acc, f)
}

func (n *ordValNode) foldlWithKey(acc Value, f func(Value, Value, Value) Value) Value {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, n.items[i].Key, n.items[i].Val)
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlWithKey(acc, f)
		acc = f(acc, n.items[i].Key, n.items[i].Val)
	}
	return n.children[n.n].foldlWithKey(acc, f)
}

func (n *ordValNode) foldrWithKey(acc Value, f func(Value, Value, Value) Value) Value {
	if n.leaf {
		for i := int(n.n) - 1; i >= 0; i-- {
			acc = f(acc, n.items[i].Key, n.items[i].Val)
		}
		return acc
	}
	acc = n.children[n.n].foldrWithKey(acc, f)
	for i := int(n.n) - 1; i >= 0; i-- {
		acc = f(acc, n.items[i].Key, n.items[i].Val)
		acc = n.children[i].foldrWithKey(acc, f)
	}
	return acc
}

func (n *ordValNode) mapValues(f func(Value) Value) *ordValNode {
	if n == nil {
		return nil
	}
	nn := &ordValNode{n: n.n, leaf: n.leaf}
	for i := 0; i < int(n.n); i++ {
		nn.items[i] = OrdMapItem{Key: n.items[i].Key, Val: f(n.items[i].Val)}
	}
	if !n.leaf {
		for i := 0; i <= int(n.n); i++ {
			nn.children[i] = n.children[i].mapValues(f)
		}
	}
	return nn
}

// --- Conversions between intRoot and valRoot (cold polymorphic fallback) ---

func ordIntNodeToVal(n *ordIntNode, tx uint64) *ordValNode {
	if n == nil {
		return nil
	}
	vn := &ordValNode{owner: tx, n: n.n, leaf: n.leaf}
	for i := 0; i < int(n.n); i++ {
		vn.items[i] = OrdMapItem{Key: Int(n.keys[i]), Val: n.vals[i]}
	}
	if !n.leaf {
		for i := 0; i <= int(n.n); i++ {
			vn.children[i] = ordIntNodeToVal(n.children[i], tx)
		}
	}
	return vn
}

func ordIntCmp(a, b Value) int {
	if a.IntVal < b.IntVal {
		return -1
	}
	if a.IntVal > b.IntVal {
		return 1
	}
	return 0
}

func ordFloatCmp(a, b Value) int {
	fa, fb := a.FloatVal(), b.FloatVal()
	if fa < fb {
		return -1
	}
	if fa > fb {
		return 1
	}
	return 0
}

// --- High-level persistent & transient OrdMap operations ---

func ordIntRootInsert(root *ordIntNode, size int, k int64, v Value, tx uint64) (*ordIntNode, int) {
	if root == nil {
		r := &ordIntNode{owner: tx, n: 1, leaf: true}
		r.keys[0] = k
		r.vals[0] = v
		return r, 1
	}
	newRoot, splitK, splitV, rightNode, replaced := root.insert(k, v, tx)
	if !replaced {
		size++
	}
	if rightNode != nil {
		nr := &ordIntNode{owner: tx, n: 1, leaf: false}
		nr.keys[0] = splitK
		nr.vals[0] = splitV
		nr.children[0] = newRoot
		nr.children[1] = rightNode
		return nr, size
	}
	return newRoot, size
}

func ordIntRootDelete(root *ordIntNode, size int, k int64, tx uint64) (*ordIntNode, int, bool) {
	if root == nil {
		return nil, 0, false
	}
	newRoot, deleted := root.delete(k, tx)
	if !deleted {
		return root, size, false
	}
	if newRoot.n == 0 {
		if !newRoot.leaf {
			newRoot = newRoot.children[0]
		} else {
			newRoot = nil
		}
	}
	return newRoot, size - 1, true
}

func ordValRootInsertCmp(root *ordValNode, size int, k, v Value, cmp func(Value, Value) int, replaceKey bool, tx uint64) (*ordValNode, int) {
	if root == nil {
		r := &ordValNode{owner: tx, n: 1, leaf: true}
		r.items[0] = OrdMapItem{Key: k, Val: v}
		return r, 1
	}
	newRoot, splitItem, rightNode, replaced := root.insertCmp(k, v, cmp, replaceKey, tx)
	if !replaced {
		size++
	}
	if rightNode != nil {
		nr := &ordValNode{owner: tx, n: 1, leaf: false}
		nr.items[0] = splitItem
		nr.children[0] = newRoot
		nr.children[1] = rightNode
		return nr, size
	}
	return newRoot, size
}

func ordValRootInsertStr(root *ordValNode, size int, k string, kv, v Value, tx uint64) (*ordValNode, int) {
	if root == nil {
		r := &ordValNode{owner: tx, n: 1, leaf: true}
		r.items[0] = OrdMapItem{Key: kv, Val: v}
		return r, 1
	}
	newRoot, splitItem, rightNode, replaced := root.insertStr(k, kv, v, tx)
	if !replaced {
		size++
	}
	if rightNode != nil {
		nr := &ordValNode{owner: tx, n: 1, leaf: false}
		nr.items[0] = splitItem
		nr.children[0] = newRoot
		nr.children[1] = rightNode
		return nr, size
	}
	return newRoot, size
}

func visitOrdValNode(n *ordValNode, f func(OrdMapItem)) {
	if n == nil {
		return
	}
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			f(n.items[i])
		}
		return
	}
	for i := 0; i < int(n.n); i++ {
		visitOrdValNode(n.children[i], f)
		f(n.items[i])
	}
	visitOrdValNode(n.children[n.n], f)
}

func (n *ordValNode) insertWithStr(k string, kv, v Value, combine func(Value, Value) Value, swapCombine, replaceOnFound bool, tx uint64) (*ordValNode, OrdMapItem, *ordValNode, bool) {
	i, found := n.findStr(k)
	if found {
		if combine == nil && !replaceOnFound {
			return n, OrdMapItem{}, nil, true
		}
		nn := n.writable(tx)
		if combine != nil {
			if swapCombine {
				nn.items[i].Val = combine(v, nn.items[i].Val)
			} else {
				nn.items[i].Val = combine(nn.items[i].Val, v)
			}
		} else {
			nn.items[i].Val = v
		}
		return nn, OrdMapItem{}, nil, true
	}
	var nn *ordValNode
	var replaced bool
	var splitItem OrdMapItem
	var rightChild *ordValNode
	if n.leaf {
		nn = n.writable(tx)
		copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
		nn.items[i] = OrdMapItem{Key: kv, Val: v}
		nn.n++
	} else {
		var childNew *ordValNode
		childNew, splitItem, rightChild, replaced = n.children[i].insertWithStr(k, kv, v, combine, swapCombine, replaceOnFound, tx)
		if childNew == n.children[i] && rightChild == nil {
			return n, OrdMapItem{}, nil, replaced
		}
		nn = n.writable(tx)
		nn.children[i] = childNew
		if rightChild != nil {
			copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
			copy(nn.children[i+2:nn.n+2], nn.children[i+1:nn.n+1])
			nn.items[i] = splitItem
			nn.children[i+1] = rightChild
			nn.n++
		}
	}
	if int(nn.n) > ordMaxItems {
		up := nn.items[ordSplitMid]
		rn := nn.n - ordSplitMid - 1
		right := &ordValNode{owner: tx, n: rn, leaf: nn.leaf}
		copy(right.items[:rn], nn.items[ordSplitMid+1:nn.n])
		for j := ordSplitMid; j < int(nn.n); j++ {
			nn.items[j] = OrdMapItem{}
		}
		if !nn.leaf {
			copy(right.children[:rn+1], nn.children[ordSplitMid+1:nn.n+1])
			for j := ordSplitMid + 1; j <= int(nn.n); j++ {
				nn.children[j] = nil
			}
		}
		nn.n = ordSplitMid
		return nn, up, right, replaced
	}
	return nn, OrdMapItem{}, nil, replaced
}

func ordValRootInsertWithStr(root *ordValNode, size int, k string, kv, v Value, combine func(Value, Value) Value, swapCombine, replaceOnFound bool, tx uint64) (*ordValNode, int) {
	if root == nil {
		r := &ordValNode{owner: tx, n: 1, leaf: true}
		r.items[0] = OrdMapItem{Key: kv, Val: v}
		return r, 1
	}
	newRoot, splitItem, rightNode, replaced := root.insertWithStr(k, kv, v, combine, swapCombine, replaceOnFound, tx)
	if !replaced {
		size++
	}
	if rightNode != nil {
		nr := &ordValNode{owner: tx, n: 1, leaf: false}
		nr.items[0] = splitItem
		nr.children[0] = newRoot
		nr.children[1] = rightNode
		return nr, size
	}
	return newRoot, size
}

func (n *ordValNode) insertWithCmp(k, v Value, cmp func(Value, Value) int, combine func(Value, Value) Value, swapCombine, replaceKey bool, tx uint64) (*ordValNode, OrdMapItem, *ordValNode, bool) {
	i, found := n.findCmp(k, cmp)
	if found {
		nn := n.writable(tx)
		if replaceKey {
			nn.items[i].Key = k
		}
		if swapCombine {
			nn.items[i].Val = combine(v, nn.items[i].Val)
		} else {
			nn.items[i].Val = combine(nn.items[i].Val, v)
		}
		return nn, OrdMapItem{}, nil, true
	}
	var nn *ordValNode
	var replaced bool
	var splitItem OrdMapItem
	var rightChild *ordValNode
	if n.leaf {
		nn = n.writable(tx)
		copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
		nn.items[i] = OrdMapItem{Key: k, Val: v}
		nn.n++
	} else {
		var childNew *ordValNode
		childNew, splitItem, rightChild, replaced = n.children[i].insertWithCmp(k, v, cmp, combine, swapCombine, replaceKey, tx)
		nn = n.writable(tx)
		nn.children[i] = childNew
		if rightChild != nil {
			copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
			copy(nn.children[i+2:nn.n+2], nn.children[i+1:nn.n+1])
			nn.items[i] = splitItem
			nn.children[i+1] = rightChild
			nn.n++
		}
	}
	if int(nn.n) > ordMaxItems {
		up := nn.items[ordSplitMid]
		rn := nn.n - ordSplitMid - 1
		right := &ordValNode{owner: tx, n: rn, leaf: nn.leaf}
		copy(right.items[:rn], nn.items[ordSplitMid+1:nn.n])
		for j := ordSplitMid; j < int(nn.n); j++ {
			nn.items[j] = OrdMapItem{}
		}
		if !nn.leaf {
			copy(right.children[:rn+1], nn.children[ordSplitMid+1:nn.n+1])
			for j := ordSplitMid + 1; j <= int(nn.n); j++ {
				nn.children[j] = nil
			}
		}
		nn.n = ordSplitMid
		return nn, up, right, replaced
	}
	return nn, OrdMapItem{}, nil, replaced
}

func ordValRootInsertWithCmp(root *ordValNode, size int, k, v Value, cmp func(Value, Value) int, combine func(Value, Value) Value, swapCombine, replaceKey bool, tx uint64) (*ordValNode, int) {
	if root == nil {
		r := &ordValNode{owner: tx, n: 1, leaf: true}
		r.items[0] = OrdMapItem{Key: k, Val: v}
		return r, 1
	}
	newRoot, splitItem, rightNode, replaced := root.insertWithCmp(k, v, cmp, combine, swapCombine, replaceKey, tx)
	if !replaced {
		size++
	}
	if rightNode != nil {
		nr := &ordValNode{owner: tx, n: 1, leaf: false}
		nr.items[0] = splitItem
		nr.children[0] = newRoot
		nr.children[1] = rightNode
		return nr, size
	}
	return newRoot, size
}

func ordValRootDeleteCmp(root *ordValNode, size int, k Value, cmp func(Value, Value) int, tx uint64) (*ordValNode, int, bool) {
	if root == nil {
		return nil, 0, false
	}
	newRoot, deleted := root.deleteCmp(k, cmp, tx)
	if !deleted {
		return root, size, false
	}
	if newRoot.n == 0 {
		if !newRoot.leaf {
			newRoot = newRoot.children[0]
		} else {
			newRoot = nil
		}
	}
	return newRoot, size - 1, true
}

func ordValRootDeleteStr(root *ordValNode, size int, k string, tx uint64) (*ordValNode, int, bool) {
	if root == nil {
		return nil, 0, false
	}
	newRoot, deleted := root.deleteStr(k, tx)
	if !deleted {
		return root, size, false
	}
	if newRoot.n == 0 {
		if !newRoot.leaf {
			newRoot = newRoot.children[0]
		} else {
			newRoot = nil
		}
	}
	return newRoot, size - 1, true
}

// --- Public Int-keyed OrdMap API ---

func OrdMapLookupInt(k int64, m Value) (Value, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedOA != nil {
			return om.typedOA.lookupInt(k)
		}
	}
	om := AsOrdMap(m)
	if om.intOA != nil {
		return om.intOA.lookup(k)
	}
	if om.intFlat != nil {
		return om.intFlat.lookup(k, om.size)
	}
	if om.intRoot != nil {
		return om.intRoot.lookup(k)
	}
	if om.valRoot != nil {
		return om.valRoot.lookupCmp(Int(k), ordIntCmp)
	}
	return Value{}, false
}

func OrdMapLookupIntFast(k int64, m Value) (Value, bool, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		if f := (*OrdMap)(m.UnsafePtr).intFlat; f != nil && f.dense && f.vals != nil {
			if i := uint64(k - f.base); i < uint64(len(f.vals)) {
				return f.vals[i], true, true
			}
			return Value{}, false, true
		}
	}
	return Value{}, false, false
}

func OrdMapLookupIntTyped[V any](k int64, m Value, unboxV func(Value) V) (V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedOA != nil {
			if oa, ok := om.typedOA.(*ordIntTypedOA[V]); ok {
				return oa.lookupTyped(k)
			}
			if bt, ok := om.typedOA.(*ordIntTypedBTree[V]); ok {
				return bt.lookupTyped(k)
			}
		}
	}
	v, ok := OrdMapLookupInt(k, m)
	if !ok {
		var z V
		return z, false
	}
	return unboxV(v), true
}

func OrdMapLookupSlotIntTyped[V any](k int64, m Value, unboxV func(Value) V) (*V, V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if oa, ok := om.typedOA.(*ordIntTypedOA[V]); ok {
			if om.tx != 0 {
				return oa.lookupSlotTyped(k)
			}
			v, found := oa.lookupTyped(k)
			return nil, v, found
		}
	}
	return ordMapLookupSlotIntTypedSlow(k, m, unboxV)
}

//go:noinline
func ordMapLookupSlotIntTypedSlow[V any](k int64, m Value, unboxV func(Value) V) (*V, V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if bt, ok := om.typedOA.(*ordIntTypedBTree[V]); ok {
			if om.tx != 0 {
				return bt.lookupSlotTyped(k)
			}
			v, found := bt.lookupTyped(k)
			return nil, v, found
		}
	}
	v, ok := OrdMapLookupInt(k, m)
	if !ok {
		var z V
		return nil, z, false
	}
	return nil, unboxV(v), true
}

func OrdMapInsertIntTyped[V any](k int64, v V, m Value, boxV func(V) Value) Value {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 {
			if om.typedOA != nil {
				if oa, ok := om.typedOA.(*ordIntTypedOA[V]); ok {
					if oa.insertTyped(k, v) {
						om.size++
					}
					om.setOnly = false
					return m
				}
				if bt, ok := om.typedOA.(*ordIntTypedBTree[V]); ok {
					if bt.insertTyped(k, v) {
						om.size++
					}
					om.setOnly = false
					return m
				}
			} else if om.size == 0 && om.intOA == nil && om.intRoot == nil && om.valRoot == nil {
				if om.orderedUsed {
					bt := newOrdIntTypedBTree[V](boxV)
					bt.insertTyped(k, v)
					om.typedOA = bt
				} else {
					oa := newOrdIntTypedOA[V](16, boxV)
					oa.insertTyped(k, v)
					om.typedOA = oa
				}
				om.size = 1
				om.setOnly = false
				return m
			}
		}
	}
	return OrdMapInsertInt(k, boxV(v), m)
}

type OrdMapIntTypedTx[V any] struct {
	oa       *ordIntTypedOA[V]
	fallback *OrdMapIntTx
	boxV     func(V) Value
}

func OrdMapBeginIntTyped[V any](m Value, capHint int, boxV func(V) Value) OrdMapIntTypedTx[V] {
	om := rawOrdMap(m)
	if om.size == 0 {
		if capHint < 16 {
			capHint = 16
		}
		if capHint > 1024 {
			capHint = 1024
		}
		return OrdMapIntTypedTx[V]{oa: newOrdIntTypedOA[V](capHint*2, boxV), boxV: boxV}
	}
	if om.typedOA != nil {
		if oa, ok := om.typedOA.(*ordIntTypedOA[V]); ok {
			return OrdMapIntTypedTx[V]{oa: oa.cloneTyped(), boxV: boxV}
		}
	}
	fb := OrdMapBeginInt(m)
	return OrdMapIntTypedTx[V]{fallback: &fb, boxV: boxV}
}

func (b *OrdMapIntTypedTx[V]) Insert(k int64, v V) {
	if b.oa != nil {
		b.oa.insertTyped(k, v)
		return
	}
	b.fallback.Insert(k, b.boxV(v))
}

func (b *OrdMapIntTypedTx[V]) Finish() Value {
	if b.oa != nil {
		if b.oa.size == 0 {
			return OrdMapEmptyVal
		}
		return OrdMapVal(&OrdMap{typedOA: b.oa, size: b.oa.size})
	}
	return b.fallback.Finish()
}

func OrdMapFindMinIntTyped[V any](m Value, unboxV func(Value) V) (int64, V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedOA != nil {
			switch oa := om.typedOA.(type) {
			case *ordIntTypedBTree[V]:
				return oa.findMin()
			case *ordIntTypedOA[V]:
				if oa.size == 0 {
					var z V
					return 0, z, false
				}
				if oa.minSlot >= 0 {
					s := &oa.slots[oa.minSlot]
					return s.Key, s.Val, true
				}
				if om.tx != 0 && len(oa.slots) > 256 {
					bt := oa.promoteToBTree()
					om.typedOA = bt
					om.orderedUsed = true
					return bt.findMin()
				}
				if len(oa.slots) <= 256 {
					slots := oa.slots
					bestIdx := -1
					var bestKey int64
					for i := range slots {
						if slots[i].Used == 1 && (bestIdx < 0 || slots[i].Key < bestKey) {
							bestIdx = i
							bestKey = slots[i].Key
						}
					}
					if bestIdx < 0 {
						var z V
						return 0, z, false
					}
					if om.tx != 0 {
						oa.minSlot = int32(bestIdx)
					}
					return bestKey, slots[bestIdx].Val, true
				}
			}
		}
	}
	k, v, ok := OrdMapFindMinInt(m)
	if !ok {
		var z V
		return 0, z, false
	}
	return k, unboxV(v), true
}

func OrdMapFindMaxIntTyped[V any](m Value, unboxV func(Value) V) (int64, V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedOA != nil {
			switch oa := om.typedOA.(type) {
			case *ordIntTypedBTree[V]:
				return oa.findMax()
			case *ordIntTypedOA[V]:
				if oa.size == 0 {
					var z V
					return 0, z, false
				}
				if oa.maxSlot >= 0 {
					s := &oa.slots[oa.maxSlot]
					return s.Key, s.Val, true
				}
				if om.tx != 0 && len(oa.slots) > 256 {
					bt := oa.promoteToBTree()
					om.typedOA = bt
					om.orderedUsed = true
					return bt.findMax()
				}
				if len(oa.slots) <= 256 {
					slots := oa.slots
					bestIdx := -1
					var bestKey int64
					for i := range slots {
						if slots[i].Used == 1 && (bestIdx < 0 || slots[i].Key > bestKey) {
							bestIdx = i
							bestKey = slots[i].Key
						}
					}
					if bestIdx < 0 {
						var z V
						return 0, z, false
					}
					if om.tx != 0 {
						oa.maxSlot = int32(bestIdx)
					}
					return bestKey, slots[bestIdx].Val, true
				}
			}
		}
	}
	k, v, ok := OrdMapFindMaxInt(m)
	if !ok {
		var z V
		return 0, z, false
	}
	return k, unboxV(v), true
}

func OrdMapLookupStrTyped[V any](k string, m Value, unboxV func(Value) V) (V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedOA != nil {
			if oa, ok := om.typedOA.(*ordStrTypedOA[V]); ok {
				return oa.lookupTyped(k)
			}
		}
	}
	v, ok := OrdMapLookupStr(k, m)
	if !ok {
		var z V
		return z, false
	}
	return unboxV(v), true
}

func OrdMapLookupSlotStrTyped[V any](k string, m Value, unboxV func(Value) V) (*V, V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedOA != nil {
			if oa, ok := om.typedOA.(*ordStrTypedOA[V]); ok {
				if om.tx != 0 {
					return oa.lookupSlotTyped(k)
				}
				v, found := oa.lookupTyped(k)
				return nil, v, found
			}
		}
	}
	v, ok := OrdMapLookupStr(k, m)
	if !ok {
		var z V
		return nil, z, false
	}
	return nil, unboxV(v), true
}

func OrdMapInsertStrTyped[V any](k string, v V, m Value, boxV func(V) Value) Value {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 {
			if om.typedOA != nil {
				if oa, ok := om.typedOA.(*ordStrTypedOA[V]); ok {
					if oa.insertTyped(k, v) {
						om.size++
					}
					om.setOnly = false
					return m
				}
			} else if om.size == 0 && om.strOA == nil && om.valRoot == nil && !om.orderedUsed {
				oa := newOrdStrTypedOA[V](16, boxV)
				oa.insertTyped(k, v)
				om.typedOA = oa
				om.size = 1
				om.setOnly = false
				return m
			}
		}
	}
	return OrdMapInsertStr(k, boxV(v), m)
}

type OrdMapStrTypedTx[V any] struct {
	oa       *ordStrTypedOA[V]
	fallback *OrdMapStrTx
	boxV     func(V) Value
}

func OrdMapBeginStrTyped[V any](m Value, capHint int, take bool, boxV func(V) Value) OrdMapStrTypedTx[V] {
	om := rawOrdMap(m)
	if om.size == 0 {
		if capHint < 16 {
			capHint = 16
		}
		if capHint > 1024 {
			capHint = 1024
		}
		return OrdMapStrTypedTx[V]{oa: newOrdStrTypedOA[V](capHint*2, boxV), boxV: boxV}
	}
	if om.typedOA != nil {
		if oa, ok := om.typedOA.(*ordStrTypedOA[V]); ok {
			if take {
				oa.boxedOnce = sync.Once{}
				oa.boxedMap = nil
				return OrdMapStrTypedTx[V]{oa: oa, boxV: boxV}
			}
			return OrdMapStrTypedTx[V]{oa: oa.cloneTyped(), boxV: boxV}
		}
	}
	fb := OrdMapBeginStrCap(m, capHint, take)
	return OrdMapStrTypedTx[V]{fallback: &fb, boxV: boxV}
}

func (b *OrdMapStrTypedTx[V]) Insert(k string, v V) {
	if b.oa != nil {
		b.oa.insertTyped(k, v)
		return
	}
	b.fallback.Insert(k, b.boxV(v))
}

func (b *OrdMapStrTypedTx[V]) Finish() Value {
	if b.oa != nil {
		if b.oa.size == 0 {
			return OrdMapEmptyVal
		}
		return OrdMapVal(&OrdMap{typedOA: b.oa, size: b.oa.size})
	}
	return b.fallback.Finish()
}

func OrdMapLookupTupleIntIntTyped[V any](k0, k1 int64, m Value, extract func(Value) (int64, int64), unboxV func(Value) V) (V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedOA != nil {
			if oa, ok := om.typedOA.(*ordTupleIITypedOA[V]); ok {
				return oa.lookupTyped(k0, k1)
			}
		}
	}
	v, ok := OrdMapLookupTupleIntInt(k0, k1, m, extract)
	if !ok {
		var z V
		return z, false
	}
	return unboxV(v), true
}

func OrdMapLookupSlotTupleIntIntTyped[V any](k0, k1 int64, m Value, extract func(Value) (int64, int64), unboxV func(Value) V) (*V, V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedOA != nil {
			if oa, ok := om.typedOA.(*ordTupleIITypedOA[V]); ok {
				ptr, v, found := oa.lookupSlotTyped(k0, k1)
				if !found {
					var z V
					return nil, z, false
				}
				if om.tx != 0 {
					return ptr, v, true
				}
				return nil, v, true
			}
		}
	}
	v, ok := OrdMapLookupTupleIntInt(k0, k1, m, extract)
	if !ok {
		var z V
		return nil, z, false
	}
	return nil, unboxV(v), true
}

func OrdMapInsertTupleIntIntTyped[V any](k0, k1 int64, v V, m Value, boxKey func(int64, int64) Value, extract func(Value) (int64, int64), boxV func(V) Value) Value {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 {
			if om.typedOA != nil {
				if oa, ok := om.typedOA.(*ordTupleIITypedOA[V]); ok {
					if oa.insertTyped(k0, k1, v) {
						om.size++
					}
					om.setOnly = false
					return m
				}
			} else if om.size == 0 && om.tupleIIOA == nil && om.tupleIIRoot == nil && om.valRoot == nil && !om.orderedUsed {
				oa := newOrdTupleIITypedOA[V](16, boxKey, boxV)
				oa.insertTyped(k0, k1, v)
				om.typedOA = oa
				om.boxTupleII = boxKey
				om.size = 1
				om.setOnly = false
				return m
			}
		}
	}
	return OrdMapInsertTupleIntIntLazy(k0, k1, boxV(v), m, boxKey, extract)
}

func OrdMapMapValuesTyped[V any](fn func(V) V, m Value, boxV func(V) Value, unboxV func(Value) V) Value {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.size == 0 {
			return m
		}
		if om.typedOA != nil {
			switch oa := om.typedOA.(type) {
			case *ordIntTypedBTree[V]:
				if om.tx != 0 {
					mapOrdIntTypedBTValues(oa.root, fn)
					return m
				}
				cp := oa.cloneTyped()
				mapOrdIntTypedBTValues(cp.root, fn)
				return OrdMapVal(&OrdMap{typedOA: cp, size: om.size, orderedUsed: true})
			case *ordIntTypedOA[V]:
				if om.tx != 0 {
					for i := range oa.slots {
						if oa.slots[i].Used == 1 {
							oa.slots[i].Val = fn(oa.slots[i].Val)
						}
					}
					return m
				}
				cp := oa.cloneTyped()
				for i := range cp.slots {
					if cp.slots[i].Used == 1 {
						cp.slots[i].Val = fn(cp.slots[i].Val)
					}
				}
				return OrdMapVal(&OrdMap{typedOA: cp, size: om.size})
			case *ordStrTypedOA[V]:
				if om.tx != 0 {
					for i := range oa.slots {
						if oa.slots[i].Hash != 0 {
							oa.slots[i].Val = fn(oa.slots[i].Val)
						}
					}
					return m
				}
				cp := oa.cloneTyped()
				for i := range cp.slots {
					if cp.slots[i].Hash != 0 {
						cp.slots[i].Val = fn(cp.slots[i].Val)
					}
				}
				return OrdMapVal(&OrdMap{typedOA: cp, size: om.size})
			case *ordTupleIITypedOA[V]:
				if om.tx != 0 {
					for i := range oa.slots {
						if oa.slots[i].used == 1 {
							oa.slots[i].val = fn(oa.slots[i].val)
						}
					}
					return m
				}
				cp := oa.cloneTyped()
				for i := range cp.slots {
					if cp.slots[i].used == 1 {
						cp.slots[i].val = fn(cp.slots[i].val)
					}
				}
				return OrdMapVal(&OrdMap{typedOA: cp, boxTupleII: om.boxTupleII, size: om.size})
			}
		}
	}
	return OrdMapMapValues(func(v Value) Value { return boxV(fn(unboxV(v))) }, m)
}

func OrdMapOwnedIntTypedSlots[V any](m Value) ([]OrdIntTypedSlot[V], bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 && om.typedOA != nil {
			if oa, ok := om.typedOA.(*ordIntTypedOA[V]); ok {
				return oa.slots, true
			}
		}
	}
	return nil, false
}

func OrdMapOwnedStrTypedSlots[V any](m Value) ([]OrdStrTypedSlot[V], bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 && om.typedOA != nil {
			if oa, ok := om.typedOA.(*ordStrTypedOA[V]); ok {
				return oa.slots, true
			}
		}
	}
	return nil, false
}

type OrdMapTypedIntItem[V any] struct {
	Key int64
	Val V
}

type OrdMapTypedStrItem[V any] struct {
	Key string
	Val V
}

func OrdMapItemsIntTyped[V any](m Value, unboxV func(Value) V) []OrdMapTypedIntItem[V] {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.size == 0 {
			return nil
		}
		if om.typedOA != nil {
			switch oa := om.typedOA.(type) {
			case *ordIntTypedBTree[V]:
				if oa.size == 0 {
					return nil
				}
				return appendOrdIntTypedBTItems(oa.root, make([]OrdMapTypedIntItem[V], 0, oa.size))
			case *ordIntTypedOA[V]:
				n := oa.size
				if n == 0 {
					return nil
				}
				type ki struct {
					k int64
					i uint32
				}
				var stackBuf [128]ki
				var order []ki
				if n <= len(stackBuf) {
					order = stackBuf[:0]
				} else {
					order = make([]ki, 0, n)
				}
				slots := oa.slots
				for i := range slots {
					if slots[i].Used == 1 {
						order = append(order, ki{k: slots[i].Key, i: uint32(i)})
					}
				}
				slices.SortFunc(order, func(a, b ki) int {
					if a.k < b.k {
						return -1
					}
					if a.k > b.k {
						return 1
					}
					return 0
				})
				out := make([]OrdMapTypedIntItem[V], len(order))
				for j, entry := range order {
					s := &slots[entry.i]
					out[j] = OrdMapTypedIntItem[V]{Key: s.Key, Val: s.Val}
				}
				return out
			}
		}
	}
	raw := OrdMapItems(m)
	out := make([]OrdMapTypedIntItem[V], len(raw))
	for i, it := range raw {
		out[i] = OrdMapTypedIntItem[V]{Key: it.Key.IntVal, Val: unboxV(it.Val)}
	}
	return out
}

func OrdMapItemsStrTyped[V any](m Value, unboxV func(Value) V) []OrdMapTypedStrItem[V] {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.size == 0 {
			return nil
		}
		if om.typedOA != nil {
			if oa, ok := om.typedOA.(*ordStrTypedOA[V]); ok {
				n := oa.size
				if n == 0 {
					return nil
				}
				type pk struct {
					p uint64
					i uint32
				}
				var stackBuf [128]pk
				var order []pk
				if n <= len(stackBuf) {
					order = stackBuf[:0]
				} else {
					order = make([]pk, 0, n)
				}
				slots := oa.slots
				for i := range slots {
					if slots[i].Hash != 0 {
						order = append(order, pk{p: ordStrPrefix8(slots[i].Key), i: uint32(i)})
					}
				}
				slices.SortFunc(order, func(a, b pk) int {
					if a.p < b.p {
						return -1
					}
					if a.p > b.p {
						return 1
					}
					ka, kb := slots[a.i].Key, slots[b.i].Key
					if ka < kb {
						return -1
					}
					if ka > kb {
						return 1
					}
					return 0
				})
				out := make([]OrdMapTypedStrItem[V], len(order))
				for j, entry := range order {
					s := &slots[entry.i]
					out[j] = OrdMapTypedStrItem[V]{Key: s.Key, Val: s.Val}
				}
				return out
			}
		}
	}
	raw := OrdMapItems(m)
	out := make([]OrdMapTypedStrItem[V], len(raw))
	for i, it := range raw {
		out[i] = OrdMapTypedStrItem[V]{Key: it.Key.StrVal(), Val: unboxV(it.Val)}
	}
	return out
}

func OrdMapValuesTyped[V any](m Value, unboxV func(Value) V) []V {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.size == 0 {
			return []V{}
		}
		if om.typedOA != nil {
			switch oa := om.typedOA.(type) {
			case *ordIntTypedBTree[V]:
				if oa.size == 0 {
					return []V{}
				}
				return appendOrdIntTypedBTValues(oa.root, make([]V, 0, oa.size))
			case *ordIntTypedOA[V]:
				n := oa.size
				if n == 0 {
					return []V{}
				}
				type ki struct {
					k int64
					i uint32
				}
				var stackBuf [128]ki
				var order []ki
				if n <= len(stackBuf) {
					order = stackBuf[:0]
				} else {
					order = make([]ki, 0, n)
				}
				slots := oa.slots
				for i := range slots {
					if slots[i].Used == 1 {
						order = append(order, ki{k: slots[i].Key, i: uint32(i)})
					}
				}
				slices.SortFunc(order, func(a, b ki) int {
					if a.k < b.k {
						return -1
					}
					if a.k > b.k {
						return 1
					}
					return 0
				})
				out := make([]V, len(order))
				for j, entry := range order {
					out[j] = slots[entry.i].Val
				}
				return out
			case *ordStrTypedOA[V]:
				n := oa.size
				if n == 0 {
					return []V{}
				}
				type pk struct {
					p uint64
					i uint32
				}
				var stackBuf [128]pk
				var order []pk
				if n <= len(stackBuf) {
					order = stackBuf[:0]
				} else {
					order = make([]pk, 0, n)
				}
				slots := oa.slots
				for i := range slots {
					if slots[i].Hash != 0 {
						order = append(order, pk{p: ordStrPrefix8(slots[i].Key), i: uint32(i)})
					}
				}
				slices.SortFunc(order, func(a, b pk) int {
					if a.p < b.p {
						return -1
					}
					if a.p > b.p {
						return 1
					}
					ka, kb := slots[a.i].Key, slots[b.i].Key
					if ka < kb {
						return -1
					}
					if ka > kb {
						return 1
					}
					return 0
				})
				out := make([]V, len(order))
				for j, entry := range order {
					out[j] = slots[entry.i].Val
				}
				return out
			case *ordTupleIITypedOA[V]:
				n := oa.size
				if n == 0 {
					return []V{}
				}
				type tki struct {
					k0 int64
					k1 int64
					i  uint32
				}
				var stackBuf [128]tki
				var order []tki
				if n <= len(stackBuf) {
					order = stackBuf[:0]
				} else {
					order = make([]tki, 0, n)
				}
				slots := oa.slots
				for i := range slots {
					if slots[i].used == 1 {
						order = append(order, tki{k0: slots[i].k0, k1: slots[i].k1, i: uint32(i)})
					}
				}
				slices.SortFunc(order, func(a, b tki) int {
					if a.k0 < b.k0 {
						return -1
					}
					if a.k0 > b.k0 {
						return 1
					}
					if a.k1 < b.k1 {
						return -1
					}
					if a.k1 > b.k1 {
						return 1
					}
					return 0
				})
				out := make([]V, len(order))
				for j, entry := range order {
					out[j] = slots[entry.i].val
				}
				return out
			}
		}
	}
	raw := OrdMapValues(m)
	out := make([]V, len(raw))
	for i, v := range raw {
		out[i] = unboxV(v)
	}
	return out
}

// OrdMapDenseSlice returns the backing slice and base key when m is a dense
// flat Int-keyed OrdMap, allowing read-only loops to hoist the slice once.
func OrdMapDenseSlice(m Value) ([]Value, int64) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		if f := (*OrdMap)(m.UnsafePtr).intFlat; f != nil && f.dense && f.vals != nil {
			return f.vals, f.base
		}
	}
	return nil, 0
}

func OrdMapInsertInt(k int64, v Value, m Value) Value {
	om := AsOrdMap(m)
	if om.tx != 0 {
		if om.intOA != nil {
			if om.intOA.insert(k, v) {
				om.size++
			}
			om.setOnly = false
			return m
		}
		if om.size == 0 {
			if !om.orderedUsed {
				oa := newOrdIntOAMap(16)
				oa.insert(k, v)
				om.intOA = oa
				om.intRoot = nil
				om.valRoot = nil
				om.tupleIIRoot = nil
				om.tupleIIOA = nil
				om.intFlat = nil
				om.strOA = nil
				om.tupleIS = nil
				om.size = 1
				om.setOnly = false
				return m
			}
			root := &ordIntNode{n: 1, leaf: true, owner: om.tx}
			root.keys[0] = k
			root.vals[0] = v
			om.intRoot = root
			om.valRoot = nil
			om.tupleIIRoot = nil
			om.tupleIIOA = nil
			om.intFlat = nil
			om.strOA = nil
			om.tupleIS = nil
			om.size = 1
			om.setOnly = false
			return m
		}
		if om.intRoot != nil {
			om.intRoot, om.size = ordIntRootInsert(om.intRoot, om.size, k, v, om.tx)
			om.setOnly = false
			return m
		}
		if om.intFlat != nil {
			root := om.materializeIntRoot(om.tx)
			om.intRoot, om.size = ordIntRootInsert(root, om.size, k, v, om.tx)
			om.intFlat = nil
			om.setOnly = false
			return m
		}
		if om.valRoot != nil {
			if om.size == 1 && om.valRoot.leaf {
				if !om.orderedUsed {
					oa := newOrdIntOAMap(16)
					oa.insert(om.valRoot.items[0].Key.IntVal, om.valRoot.items[0].Val)
					oa.insert(k, v)
					om.intOA = oa
					om.valRoot = nil
					om.size = oa.size
					om.setOnly = false
					return m
				}
				root := &ordIntNode{n: 1, leaf: true, owner: om.tx}
				root.keys[0] = om.valRoot.items[0].Key.IntVal
				root.vals[0] = om.valRoot.items[0].Val
				om.intRoot, om.size = ordIntRootInsert(root, 1, k, v, om.tx)
				om.valRoot = nil
				om.setOnly = false
				return m
			}
			om.valRoot, om.size = ordValRootInsertCmp(om.valRoot, om.size, Int(k), v, ordIntCmp, false, om.tx)
			om.setOnly = false
			return m
		}
		om.intRoot, om.size = ordIntRootInsert(nil, 0, k, v, om.tx)
		om.setOnly = false
		return m
	}
	if om.size == 0 {
		root := &ordIntNode{n: 1, leaf: true}
		root.keys[0] = k
		root.vals[0] = v
		return OrdMapVal(&OrdMap{intRoot: root, size: 1})
	}
	if om.intOA != nil {
		root := om.materializeIntRoot(0)
		nr, ns := ordIntRootInsert(root, om.size, k, v, 0)
		return OrdMapVal(&OrdMap{intRoot: nr, size: ns})
	}
	if om.intRoot != nil {
		nr, ns := ordIntRootInsert(om.intRoot, om.size, k, v, 0)
		return OrdMapVal(&OrdMap{intRoot: nr, size: ns})
	}
	if om.intFlat != nil {
		root := om.materializeIntRoot(0)
		nr, ns := ordIntRootInsert(root, om.size, k, v, 0)
		return OrdMapVal(&OrdMap{intRoot: nr, size: ns})
	}
	if om.valRoot != nil {
		// Promote a 1-element generic singleton (from Map.singleton / Set.singleton)
		// to an unboxed intRoot: a single entry has no ordering invariant yet.
		if om.size == 1 && om.valRoot.leaf {
			root := &ordIntNode{n: 1, leaf: true}
			root.keys[0] = om.valRoot.items[0].Key.IntVal
			root.vals[0] = om.valRoot.items[0].Val
			nr, ns := ordIntRootInsert(root, 1, k, v, 0)
			return OrdMapVal(&OrdMap{intRoot: nr, size: ns})
		}
		nr, ns := ordValRootInsertCmp(om.valRoot, om.size, Int(k), v, ordIntCmp, false, 0)
		return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
	}
	nr, ns := ordIntRootInsert(nil, 0, k, v, 0)
	return OrdMapVal(&OrdMap{intRoot: nr, size: ns})
}

func OrdMapDeleteInt(k int64, m Value) Value {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 && om.typedOA != nil {
			if om.typedOA.delInt(k) {
				om.size--
			}
			return m
		}
	}
	om := AsOrdMap(m)
	if om.size == 0 {
		return m
	}
	if om.tx != 0 {
		if om.intOA != nil {
			if om.intOA.del(k) {
				om.size--
			}
			return m
		}
		if om.intRoot != nil {
			nr, ns, del := ordIntRootDelete(om.intRoot, om.size, k, om.tx)
			if del {
				om.intRoot = nr
				om.size = ns
			}
			return m
		}
		if om.intFlat != nil {
			if _, ok := OrdMapLookupInt(k, m); !ok {
				return m
			}
			root := om.materializeIntRoot(om.tx)
			nr, ns, del := ordIntRootDelete(root, om.size, k, om.tx)
			if del {
				om.intRoot = nr
				om.size = ns
				om.intFlat = nil
				om.setOnly = false
			}
			return m
		}
		if om.valRoot != nil {
			nr, ns, del := ordValRootDeleteCmp(om.valRoot, om.size, Int(k), ordIntCmp, om.tx)
			if del {
				om.valRoot = nr
				om.size = ns
			}
			return m
		}
		return m
	}
	if om.intOA != nil {
		if _, ok := om.intOA.lookup(k); !ok {
			return m
		}
		root := om.materializeIntRoot(0)
		nr, ns, del := ordIntRootDelete(root, om.size, k, 0)
		if !del {
			return m
		}
		return OrdMapVal(&OrdMap{intRoot: nr, size: ns})
	}
	if om.intRoot != nil {
		nr, ns, del := ordIntRootDelete(om.intRoot, om.size, k, 0)
		if !del {
			return m
		}
		return OrdMapVal(&OrdMap{intRoot: nr, size: ns})
	}
	if om.intFlat != nil {
		if _, ok := OrdMapLookupInt(k, m); !ok {
			return m
		}
		root := om.materializeIntRoot(0)
		nr, ns, del := ordIntRootDelete(root, om.size, k, 0)
		if !del {
			return m
		}
		return OrdMapVal(&OrdMap{intRoot: nr, size: ns})
	}
	if om.valRoot != nil {
		nr, ns, del := ordValRootDeleteCmp(om.valRoot, om.size, Int(k), ordIntCmp, 0)
		if !del {
			return m
		}
		return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
	}
	return m
}

const (
	ordIntTxEmpty     uint8 = 0
	ordIntTxSmallBits uint8 = 1 // setOnly keys in [0, 1024), inline stack bitset
	ordIntTxAsc       uint8 = 2 // strictly ascending keys in ascKeys/ascVals
	ordIntTxTree      uint8 = 3 // persistent COW B-tree
	ordIntTxDense     uint8 = 4 // contiguous keys [denseBase, denseBase+len(ascVals)), owned ascVals
	ordIntTxFlat      uint8 = 5 // sorted immutable ascKeys + owned ascVals (in-place updates)
)

func isOrdUnitVal(v Value) bool {
	return v == (Value{}) || (v.Type == TypeAny && v.UnsafePtr != nil && *(*any)(v.UnsafePtr) == nil)
}

// OrdMapIntTx is a single-goroutine transient builder for Int-keyed Maps/Sets.
// Starts in zero-alloc inline bitset mode for small Int sets [0..1023],
// flat ascending slice mode for sorted bulk loads, or COW B-tree for arbitrary keys.
type OrdMapIntTx struct {
	smallBits [16]uint64
	unitVal   Value
	ascKeys   []int64
	ascVals   []Value
	intRoot   *ordIntNode
	valRoot   *ordValNode
	denseBase int64
	size      int
	tx        uint64
	mode      uint8
}

func OrdMapBeginIntSingleton(k int64, v Value) OrdMapIntTx {
	if isOrdUnitVal(v) && uint64(k) < 1024 {
		var b OrdMapIntTx
		b.mode = ordIntTxSmallBits
		b.unitVal = v
		b.smallBits[uint64(k)>>6] = uint64(1) << (uint64(k) & 63)
		b.size = 1
		return b
	}
	return OrdMapIntTx{
		mode:    ordIntTxAsc,
		ascKeys: []int64{k},
		ascVals: []Value{v},
		size:    1,
	}
}

func OrdMapBeginInt(m Value) OrdMapIntTx {
	om := AsOrdMap(m)
	if om.size == 0 {
		return OrdMapIntTx{mode: ordIntTxEmpty}
	}
	if om.size == 1 {
		var k int64
		var v Value
		ok := false
		if om.intFlat != nil {
			if om.intFlat.bits != nil {
				for wi, w := range om.intFlat.bits {
					if w != 0 {
						k = om.intFlat.base + int64(wi<<6) + int64(bits.TrailingZeros64(w))
						ok = true
						break
					}
				}
			} else if len(om.intFlat.keys) == 1 {
				k = om.intFlat.keys[0]
				if om.intFlat.vals != nil {
					v = om.intFlat.vals[0]
				}
				ok = true
			}
		} else if om.intOA != nil {
			for i := range om.intOA.slots {
				if om.intOA.slots[i].used == 1 {
					k, v, ok = om.intOA.slots[i].key, om.intOA.slots[i].val, true
					break
				}
			}
		} else if om.intRoot != nil && om.intRoot.leaf {
			k, v, ok = om.intRoot.keys[0], om.intRoot.vals[0], true
		} else if om.valRoot != nil && om.valRoot.leaf && om.valRoot.items[0].Key.Type == TypeInt {
			k, v, ok = om.valRoot.items[0].Key.IntVal, om.valRoot.items[0].Val, true
		}
		if ok {
			if isOrdUnitVal(v) && uint64(k) < 1024 {
				var b OrdMapIntTx
				b.mode = ordIntTxSmallBits
				b.unitVal = v
				b.smallBits[uint64(k)>>6] = uint64(1) << (uint64(k) & 63)
				b.size = 1
				return b
			}
			return OrdMapIntTx{
				mode:    ordIntTxAsc,
				ascKeys: []int64{k},
				ascVals: []Value{v},
				size:    1,
			}
		}
	}
	if om.intFlat != nil {
		if om.intFlat.bits != nil && om.intFlat.base == 0 && len(om.intFlat.bits) <= 16 {
			var b OrdMapIntTx
			b.mode = ordIntTxSmallBits
			copy(b.smallBits[:], om.intFlat.bits)
			b.size = om.size
			return b
		}
		if om.intFlat.vals != nil && len(om.intFlat.keys) > 0 && len(om.intFlat.keys) == len(om.intFlat.vals) {
			vals := make([]Value, len(om.intFlat.vals))
			copy(vals, om.intFlat.vals)
			if om.intFlat.dense {
				return OrdMapIntTx{
					mode:      ordIntTxDense,
					denseBase: om.intFlat.base,
					ascKeys:   om.intFlat.keys,
					ascVals:   vals,
					size:      om.size,
				}
			}
			return OrdMapIntTx{
				mode:    ordIntTxFlat,
				ascKeys: om.intFlat.keys,
				ascVals: vals,
				size:    om.size,
			}
		}
		tx := nextOrdMapTx()
		return OrdMapIntTx{
			mode:    ordIntTxTree,
			intRoot: om.materializeIntRoot(tx),
			size:    om.size,
			tx:      tx,
		}
	}
	if om.intOA != nil {
		tx := nextOrdMapTx()
		return OrdMapIntTx{
			mode:    ordIntTxTree,
			intRoot: om.materializeIntRoot(tx),
			size:    om.size,
			tx:      tx,
		}
	}
	return OrdMapIntTx{
		mode:    ordIntTxTree,
		intRoot: om.intRoot,
		valRoot: om.valRoot,
		size:    om.size,
		tx:      nextOrdMapTx(),
	}
}

func (b *OrdMapIntTx) Size() int {
	return b.size
}

func (b *OrdMapIntTx) spillToTree() {
	tx := nextOrdMapTx()
	var root *ordIntNode
	sz := 0
	switch b.mode {
	case ordIntTxSmallBits:
		ks := make([]int64, 0, b.size)
		for wi, w := range b.smallBits {
			base := int64(wi) << 6
			for w != 0 {
				tz := bits.TrailingZeros64(w)
				ks = append(ks, base+int64(tz))
				w &= w - 1
			}
		}
		if len(ks) > 0 {
			var vs []Value
			if b.unitVal != (Value{}) {
				vs = make([]Value, len(ks))
				for i := range vs {
					vs[i] = b.unitVal
				}
			}
			root = ordIntBulkLoad(ks, vs).intRoot
			sz = len(ks)
		}
		b.smallBits = [16]uint64{}
	case ordIntTxAsc, ordIntTxFlat:
		if len(b.ascKeys) > 0 {
			root = ordIntBulkLoad(b.ascKeys, b.ascVals).intRoot
			sz = len(b.ascKeys)
		}
		b.ascKeys = nil
		b.ascVals = nil
	case ordIntTxDense:
		n := len(b.ascVals)
		if n > 0 {
			ks := b.ascKeys
			if len(ks) != n {
				ks = make([]int64, n)
				for i := range ks {
					ks[i] = b.denseBase + int64(i)
				}
			}
			root = ordIntBulkLoad(ks, b.ascVals).intRoot
			sz = n
		}
		b.ascKeys = nil
		b.ascVals = nil
	}
	b.intRoot = root
	b.size = sz
	b.tx = tx
	b.mode = ordIntTxTree
}

func (b *OrdMapIntTx) LookupFast(k int64) (Value, bool, bool) {
	if b.mode == ordIntTxDense {
		if i := uint64(k - b.denseBase); i < uint64(len(b.ascVals)) {
			return b.ascVals[i], true, true
		}
		return Value{}, false, true
	}
	return Value{}, false, false
}

func (b *OrdMapIntTx) Lookup(k int64) (Value, bool) {
	if i := uint64(k - b.denseBase); b.mode == ordIntTxDense && i < uint64(len(b.ascVals)) {
		return b.ascVals[i], true
	}
	return b.lookupSlow(k)
}

//go:noinline
func (b *OrdMapIntTx) lookupSlow(k int64) (Value, bool) {
	if b.size == 0 || b.mode == ordIntTxDense {
		return Value{}, false
	}
	switch b.mode {
	case ordIntTxSmallBits:
		if uint64(k) < 1024 {
			if (b.smallBits[uint64(k)>>6]>>(uint64(k)&63))&1 != 0 {
				return b.unitVal, true
			}
		}
		return Value{}, false
	case ordIntTxAsc, ordIntTxFlat:
		ks := b.ascKeys
		lo, hi := 0, len(ks)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			if ks[mid] < k {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < len(ks) && ks[lo] == k {
			return b.ascVals[lo], true
		}
		return Value{}, false
	default:
		if b.valRoot != nil {
			return b.valRoot.lookupCmp(Int(k), ordIntCmp)
		}
		if b.intRoot != nil {
			return b.intRoot.lookup(k)
		}
		return Value{}, false
	}
}

func (b *OrdMapIntTx) MemberFast(k int64) (bool, bool) {
	if b.mode == ordIntTxSmallBits && uint64(k) < 1024 {
		return (b.smallBits[uint64(k)>>6]>>(uint64(k)&63))&1 != 0, true
	}
	return false, false
}

func (b *OrdMapIntTx) Member(k int64) bool {
	if u := uint64(k); b.mode == ordIntTxSmallBits {
		return u < 1024 && (b.smallBits[u>>6]>>(u&63))&1 != 0
	}
	return b.memberSlow(k)
}

//go:noinline
func (b *OrdMapIntTx) memberSlow(k int64) bool {
	_, ok := b.Lookup(k)
	return ok
}

func (b *OrdMapIntTx) InsertDenseFast(k int64, v Value) bool {
	if i := uint64(k - b.denseBase); b.mode == ordIntTxDense && i < uint64(len(b.ascVals)) {
		b.ascVals[i] = v
		return true
	}
	return false
}

func (b *OrdMapIntTx) InsertSmallBitsFast(k int64, v Value) bool {
	if u := uint64(k); b.mode == ordIntTxSmallBits && u < 1024 && v == b.unitVal {
		w := b.smallBits[u>>6]
		b.size += int((^w >> (u & 63)) & 1)
		b.smallBits[u>>6] = w | (uint64(1) << (u & 63))
		return true
	}
	return false
}

func (b *OrdMapIntTx) Insert(k int64, v Value) {
	switch b.mode {
	case ordIntTxEmpty:
		if isOrdUnitVal(v) && uint64(k) < 1024 {
			b.mode = ordIntTxSmallBits
			b.unitVal = v
			b.smallBits[uint64(k)>>6] = uint64(1) << (uint64(k) & 63)
			b.size = 1
			return
		}
		b.mode = ordIntTxAsc
		b.ascKeys = append(b.ascKeys, k)
		b.ascVals = append(b.ascVals, v)
		b.size = 1
	case ordIntTxSmallBits:
		if uint64(k) < 1024 && (v == b.unitVal || isOrdUnitVal(v)) {
			wi := uint64(k) >> 6
			bit := uint64(1) << (uint64(k) & 63)
			if b.smallBits[wi]&bit == 0 {
				b.smallBits[wi] |= bit
				b.size++
			}
			return
		}
		b.spillToTree()
		b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, v, b.tx)
	case ordIntTxAsc:
		last := len(b.ascKeys) - 1
		if k > b.ascKeys[last] {
			b.ascKeys = append(b.ascKeys, k)
			b.ascVals = append(b.ascVals, v)
			b.size++
			return
		}
		if k == b.ascKeys[last] {
			b.ascVals[last] = v
			return
		}
		b.spillToTree()
		b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, v, b.tx)
	case ordIntTxDense:
		idx := uint64(k) - uint64(b.denseBase)
		if idx < uint64(len(b.ascVals)) {
			b.ascVals[idx] = v
			return
		}
		n := len(b.ascVals)
		if idx == uint64(n) && n > 0 && k > b.denseBase+int64(n-1) {
			b.ascVals = append(b.ascVals, v)
			b.ascKeys = nil
			b.size++
			return
		}
		b.spillToTree()
		b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, v, b.tx)
	case ordIntTxFlat:
		ks := b.ascKeys
		lo, hi := 0, len(ks)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			if ks[mid] < k {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < len(ks) && ks[lo] == k {
			b.ascVals[lo] = v
			return
		}
		b.spillToTree()
		b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, v, b.tx)
	default:
		if b.valRoot != nil {
			b.valRoot, b.size = ordValRootInsertCmp(b.valRoot, b.size, Int(k), v, ordIntCmp, false, b.tx)
			return
		}
		b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, v, b.tx)
	}
}

func (b *OrdMapIntTx) Delete(k int64) {
	if b.size == 0 {
		return
	}
	switch b.mode {
	case ordIntTxSmallBits:
		if uint64(k) < 1024 {
			wi := uint64(k) >> 6
			bit := uint64(1) << (uint64(k) & 63)
			if b.smallBits[wi]&bit != 0 {
				b.smallBits[wi] &^= bit
				b.size--
			}
		}
	case ordIntTxDense:
		if uint64(k)-uint64(b.denseBase) >= uint64(len(b.ascVals)) {
			return
		}
		b.spillToTree()
		b.intRoot, b.size, _ = ordIntRootDelete(b.intRoot, b.size, k, b.tx)
	case ordIntTxAsc, ordIntTxFlat:
		b.spillToTree()
		b.intRoot, b.size, _ = ordIntRootDelete(b.intRoot, b.size, k, b.tx)
	default:
		if b.valRoot != nil {
			b.valRoot, b.size, _ = ordValRootDeleteCmp(b.valRoot, b.size, Int(k), ordIntCmp, b.tx)
			return
		}
		b.intRoot, b.size, _ = ordIntRootDelete(b.intRoot, b.size, k, b.tx)
	}
}

func (b *OrdMapIntTx) Alter(k int64, f func(Value, bool) (Value, bool)) {
	if b.mode == ordIntTxTree && b.intRoot != nil && b.valRoot == nil {
		cur := b.intRoot
		for cur != nil {
			i, found := cur.find(k)
			if found {
				nv, keep := f(cur.vals[i], true)
				if keep {
					if cur.owner == b.tx {
						cur.vals[i] = nv
					} else {
						b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, nv, b.tx)
					}
				} else {
					b.intRoot, b.size, _ = ordIntRootDelete(b.intRoot, b.size, k, b.tx)
				}
				return
			}
			if cur.leaf {
				break
			}
			cur = cur.children[i]
		}
		nv, keep := f(Value{}, false)
		if keep {
			b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, nv, b.tx)
		}
		return
	}
	oldV, ok := b.Lookup(k)
	nv, keep := f(oldV, ok)
	if keep {
		b.Insert(k, nv)
	} else if ok {
		b.Delete(k)
	}
}

func (b *OrdMapIntTx) Finish() Value {
	if b.size == 0 {
		return OrdMapEmptyVal
	}
	switch b.mode {
	case ordIntTxSmallBits:
		hi := 15
		for hi > 0 && b.smallBits[hi] == 0 {
			hi--
		}
		words := make([]uint64, hi+1)
		copy(words, b.smallBits[:hi+1])
		return OrdMapVal(&OrdMap{
			intFlat: &ordIntFlat{bits: words, base: 0},
			size:    b.size,
			setOnly: true,
		})
	case ordIntTxDense:
		n := len(b.ascVals)
		ks := b.ascKeys
		if len(ks) != n {
			ks = make([]int64, n)
			for i := range ks {
				ks[i] = b.denseBase + int64(i)
			}
		}
		return OrdMapVal(&OrdMap{
			intFlat: &ordIntFlat{keys: ks, vals: b.ascVals, base: b.denseBase, dense: true},
			size:    n,
		})
	case ordIntTxAsc, ordIntTxFlat:
		return OrdMapVal(ordIntFlatFromSorted(b.ascKeys, b.ascVals))
	default:
		return OrdMapVal(&OrdMap{intRoot: b.intRoot, valRoot: b.valRoot, size: b.size})
	}
}

func OrdMapAlterInt(k int64, m Value, f func(Value, bool) (Value, bool)) Value {
	oldV, ok := OrdMapLookupInt(k, m)
	nv, keep := f(oldV, ok)
	if keep {
		return OrdMapInsertInt(k, nv, m)
	}
	if ok {
		return OrdMapDeleteInt(k, m)
	}
	return m
}

// --- Public String-keyed OrdMap API ---

func OrdMapLookupStr(k string, m Value) (Value, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.strOA != nil {
			return om.strOA.lookup(k)
		}
		if om.typedOA != nil {
			return om.typedOA.lookupStr(k)
		}
		if om.size == 0 {
			return Value{}, false
		}
		if om.valRoot != nil {
			return om.valRoot.lookupStr(k)
		}
		return Value{}, false
	}
	return ordMapLookupStrSlow(k, m)
}

//go:noinline
func ordMapLookupStrSlow(k string, m Value) (Value, bool) {
	om := AsOrdMap(m)
	if om.size == 0 {
		return Value{}, false
	}
	if om.strOA != nil {
		return om.strOA.lookup(k)
	}
	if om.valRoot != nil {
		return om.valRoot.lookupStr(k)
	}
	return Value{}, false
}

type ordMapSmallStr1 struct {
	m       OrdMap
	oa      ordStrOAMap
	entries [1]ordStrEntry
}

type ordMapSmallStr2 struct {
	m       OrdMap
	oa      ordStrOAMap
	entries [2]ordStrEntry
}

type ordMapSmallStr4 struct {
	m       OrdMap
	oa      ordStrOAMap
	entries [4]ordStrEntry
}

func makeOrdMapSmallStr(entries []ordStrEntry) Value {
	n := len(entries)
	switch n {
	case 1:
		box := new(ordMapSmallStr1)
		box.entries[0] = entries[0]
		box.oa.entries = box.entries[:1]
		box.oa.size = 1
		box.m.strOA = &box.oa
		box.m.size = 1
		return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&box.m)}
	case 2:
		box := new(ordMapSmallStr2)
		box.entries[0] = entries[0]
		box.entries[1] = entries[1]
		box.oa.entries = box.entries[:2]
		box.oa.size = 2
		box.m.strOA = &box.oa
		box.m.size = 2
		return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&box.m)}
	default:
		box := new(ordMapSmallStr4)
		copy(box.entries[:n], entries)
		box.oa.entries = box.entries[:n]
		box.oa.size = n
		box.m.strOA = &box.oa
		box.m.size = n
		return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&box.m)}
	}
}

func OrdMapInsertStrIfAbsent(k string, v Value, m Value) (Value, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 {
			if om.strOA != nil {
				if om.strOA.putIfAbsent(k, v) {
					if om.strOA.sorted.Load() != nil {
						om.strOA.sorted.Store(nil)
					}
					om.size = om.strOA.size
					om.setOnly = false
					return m, true
				}
				return m, false
			}
			if om.size == 0 && om.typedOA == nil {
				oa := newOrdStrOAMap(16)
				oa.putIfAbsent(k, v)
				om.strOA = oa
				om.intRoot = nil
				om.valRoot = nil
				om.tupleIIRoot = nil
				om.intFlat = nil
				om.intOA = nil
				om.tupleIIOA = nil
				om.tupleIS = nil
				om.size = oa.size
				om.setOnly = false
				return m, true
			}
		}
	}
	if OrdMapMemberStr(k, m) {
		return m, false
	}
	return OrdMapInsertStr(k, v, m), true
}

func OrdMapInsertStr(k string, v Value, m Value) Value {
	om := AsOrdMap(m)
	if om.tx != 0 {
		if om.strOA != nil {
			if om.strOA.slots == nil {
				om.strOA.grow()
			}
			if om.strOA.sorted.Load() != nil {
				om.strOA.sorted.Store(nil)
			}
			om.strOA.putRaw(k, v, ordStrHash32(k))
			om.size = om.strOA.size
			om.setOnly = false
			return m
		}
		if om.size == 0 {
			oa := newOrdStrOAMap(16)
			oa.putRaw(k, v, ordStrHash32(k))
			om.strOA = oa
			om.intRoot = nil
			om.valRoot = nil
			om.tupleIIRoot = nil
			om.intFlat = nil
			om.intOA = nil
			om.tupleIIOA = nil
			om.tupleIS = nil
			om.size = oa.size
			om.setOnly = false
			return m
		}
		if om.valRoot != nil {
			om.valRoot, om.size = ordValRootInsertStr(om.valRoot, om.size, k, Str(k), v, om.tx)
			om.setOnly = false
			return m
		}
		oa := newOrdStrOAMap(16)
		oa.putRaw(k, v, ordStrHash32(k))
		om.strOA = oa
		om.size = oa.size
		om.setOnly = false
		return m
	}
	if om.size == 0 {
		box := new(ordMapSmallStr1)
		box.entries[0] = ordStrEntry{hash: ordStrHash32(k), key: k, val: v}
		box.oa.entries = box.entries[:1]
		box.oa.size = 1
		box.m.strOA = &box.oa
		box.m.size = 1
		return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&box.m)}
	}
	if om.strOA != nil {
		if om.strOA.slots == nil && om.size < 4 {
			src := om.strOA.entries
			var tmp [4]ordStrEntry
			copy(tmp[:], src)
			for i := range src {
				if src[i].key == k {
					tmp[i].val = v
					return makeOrdMapSmallStr(tmp[:len(src)])
				}
			}
			tmp[len(src)] = ordStrEntry{hash: ordStrHash32(k), key: k, val: v}
			return makeOrdMapSmallStr(tmp[:len(src)+1])
		}
		root := om.materializeValRoot()
		nr, ns := ordValRootInsertStr(root, om.size, k, Str(k), v, 0)
		return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
	}
	if om.valRoot != nil && om.valRoot.leaf && int(om.valRoot.n) < 4 {
		vr := om.valRoot
		cnt := int(vr.n)
		allStr := true
		for i := 0; i < cnt; i++ {
			if vr.items[i].Key.Type != TypeString {
				allStr = false
				break
			}
		}
		if allStr {
			var tmp [4]ordStrEntry
			n := 0
			replaced := false
			for i := 0; i < cnt; i++ {
				ik := ordValStrKey(vr.items[i].Key)
				if ik == k {
					tmp[n] = ordStrEntry{hash: ordStrHash32(ik), key: ik, val: v}
					replaced = true
				} else {
					tmp[n] = ordStrEntry{hash: ordStrHash32(ik), key: ik, val: vr.items[i].Val}
				}
				n++
			}
			if !replaced {
				tmp[n] = ordStrEntry{hash: ordStrHash32(k), key: k, val: v}
				n++
			}
			return makeOrdMapSmallStr(tmp[:n])
		}
	}
	nr, ns := ordValRootInsertStr(om.valRoot, om.size, k, Str(k), v, 0)
	return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
}

func OrdMapDeleteStr(k string, m Value) Value {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 && om.typedOA != nil {
			if om.typedOA.delStr(k) {
				om.size--
			}
			return m
		}
	}
	om := AsOrdMap(m)
	if om.size == 0 {
		return m
	}
	if om.tx != 0 {
		if om.strOA != nil {
			if om.strOA.slots == nil {
				om.strOA.grow()
			}
			if om.strOA.sorted.Load() != nil {
				om.strOA.sorted.Store(nil)
			}
			om.strOA.deleteKey(k)
			om.size = om.strOA.size
			return m
		}
		if om.valRoot != nil {
			nr, ns, del := ordValRootDeleteStr(om.valRoot, om.size, k, om.tx)
			if del {
				om.valRoot = nr
				om.size = ns
			}
			return m
		}
		return m
	}
	if om.strOA != nil {
		if _, ok := om.strOA.lookup(k); !ok {
			return m
		}
		root := om.materializeValRoot()
		nr, ns, del := ordValRootDeleteStr(root, om.size, k, 0)
		if !del {
			return m
		}
		return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
	}
	if om.valRoot == nil {
		return m
	}
	nr, ns, del := ordValRootDeleteStr(om.valRoot, om.size, k, 0)
	if !del {
		return m
	}
	return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
}

type OrdMapStrTx struct {
	oa   *ordStrOAMap
	root *ordValNode
	size int
	tx   uint64
}

func OrdMapBeginStr(m Value) OrdMapStrTx {
	return OrdMapBeginStrCap(m, 16, false)
}

func OrdMapBeginStrCap(m Value, capHint int, take bool) OrdMapStrTx {
	om := AsOrdMap(m)
	if om.size == 0 {
		if capHint > 512 {
			capHint = 512
		}
		return OrdMapStrTx{oa: newOrdStrOAMap(capHint)}
	}
	if om.strOA != nil {
		if take {
			if om.strOA.slots == nil {
				om.strOA.grow()
			}
			om.strOA.sorted.Store(nil)
			return OrdMapStrTx{oa: om.strOA, size: om.size}
		}
		return OrdMapStrTx{oa: om.strOA.clone(), size: om.size}
	}
	return OrdMapStrTx{root: om.valRoot, size: om.size, tx: nextOrdMapTx()}
}

func (b *OrdMapStrTx) Lookup(k string) (Value, bool) {
	if b.size == 0 {
		return Value{}, false
	}
	if b.oa != nil {
		return b.oa.lookup(k)
	}
	if b.root == nil {
		return Value{}, false
	}
	return b.root.lookupStr(k)
}

func (b *OrdMapStrTx) Insert(k string, v Value) {
	if b.oa != nil {
		b.oa.putRaw(k, v, ordStrHash32(k))
		b.size = b.oa.size
		return
	}
	b.root, b.size = ordValRootInsertStr(b.root, b.size, k, Str(k), v, b.tx)
}

func (b *OrdMapStrTx) Delete(k string) {
	if b.size == 0 {
		return
	}
	if b.oa != nil {
		b.oa.deleteKey(k)
		b.size = b.oa.size
		return
	}
	b.root, b.size, _ = ordValRootDeleteStr(b.root, b.size, k, b.tx)
}

func (b *OrdMapStrTx) Alter(k string, f func(Value, bool) (Value, bool)) {
	if b.oa != nil {
		oldV, ok := b.oa.lookup(k)
		nv, keep := f(oldV, ok)
		if keep {
			b.oa.putRaw(k, nv, ordStrHash32(k))
		} else if ok {
			b.oa.deleteKey(k)
		}
		b.size = b.oa.size
		return
	}
	cur := b.root
	for cur != nil {
		i, found := cur.findStr(k)
		if found {
			nv, keep := f(cur.items[i].Val, true)
			if keep {
				if cur.owner == b.tx {
					cur.items[i].Val = nv
				} else {
					b.root, b.size = ordValRootInsertStr(b.root, b.size, k, Str(k), nv, b.tx)
				}
			} else {
				b.root, b.size, _ = ordValRootDeleteStr(b.root, b.size, k, b.tx)
			}
			return
		}
		if cur.leaf {
			break
		}
		cur = cur.children[i]
	}
	nv, keep := f(Value{}, false)
	if keep {
		b.root, b.size = ordValRootInsertStr(b.root, b.size, k, Str(k), nv, b.tx)
	}
}

func (b *OrdMapStrTx) Finish() Value {
	if b.size == 0 {
		return OrdMapEmptyVal
	}
	if b.oa != nil {
		return OrdMapVal(&OrdMap{strOA: b.oa, size: b.size})
	}
	return OrdMapVal(&OrdMap{valRoot: b.root, size: b.size})
}

func ordValStrKey(v Value) string {
	if v.Type == TypeString && v.UnsafePtr != nil {
		return unsafe.String((*byte)(v.UnsafePtr), int(v.IntVal))
	}
	return v.StrVal()
}

func (m *ordStrOAMap) putValNodeCombine(n *ordValNode, combine func(Value, Value) Value) {
	cnt := int(n.n)
	if n.leaf {
		for i := 0; i < cnt; i++ {
			it := &n.items[i]
			k := ordValStrKey(it.Key)
			m.putCombine(k, it.Val, ordStrHash32(k), combine, false)
		}
		return
	}
	for i := 0; i < cnt; i++ {
		m.putValNodeCombine(n.children[i], combine)
		it := &n.items[i]
		k := ordValStrKey(it.Key)
		m.putCombine(k, it.Val, ordStrHash32(k), combine, false)
	}
	m.putValNodeCombine(n.children[cnt], combine)
}

func (b *OrdMapStrTx) UnionStr(otherVal Value) {
	if otherVal.Type != TypeOrdMap || otherVal.UnsafePtr == nil {
		return
	}
	other := (*OrdMap)(otherVal.UnsafePtr)
	if other.size == 0 {
		return
	}
	if oa := b.oa; oa != nil {
		if vr := other.valRoot; vr != nil && vr.leaf {
			cnt := int(vr.n)
			for i := 0; i < cnt; i++ {
				it := &vr.items[i]
				k := ordValStrKey(it.Key)
				oa.putCombine(k, it.Val, ordStrHash32(k), nil, false)
			}
			b.size = oa.size
			return
		}
		if other.strOA != nil {
			entries := other.strOA.entries
			for i := range entries {
				if h := entries[i].hash; h != 0 {
					oa.putCombine(entries[i].key, entries[i].val, h, nil, false)
				}
			}
		} else if other.valRoot != nil {
			oa.putValNodeCombine(other.valRoot, nil)
		}
		b.size = oa.size
		return
	}
	b.root, b.size = ordValRootInsertOrdMapStr(b.root, b.size, other, nil, false, false, b.tx)
}

func (b *OrdMapStrTx) UnionWithStr(otherVal Value, combine func(Value, Value) Value) {
	if otherVal.Type != TypeOrdMap || otherVal.UnsafePtr == nil {
		return
	}
	other := (*OrdMap)(otherVal.UnsafePtr)
	if other.size == 0 {
		return
	}
	if oa := b.oa; oa != nil {
		if vr := other.valRoot; vr != nil && vr.leaf {
			cnt := int(vr.n)
			for i := 0; i < cnt; i++ {
				it := &vr.items[i]
				k := ordValStrKey(it.Key)
				oa.putCombine(k, it.Val, ordStrHash32(k), combine, false)
			}
			b.size = oa.size
			return
		}
		if other.strOA != nil {
			entries := other.strOA.entries
			for i := range entries {
				if h := entries[i].hash; h != 0 {
					oa.putCombine(entries[i].key, entries[i].val, h, combine, false)
				}
			}
		} else if other.valRoot != nil {
			oa.putValNodeCombine(other.valRoot, combine)
		}
		b.size = oa.size
		return
	}
	b.root, b.size = ordValRootInsertOrdMapStr(b.root, b.size, other, combine, false, true, b.tx)
}

func (b *OrdMapStrTx) UnionWithStrIntAdd(otherVal Value) {
	if otherVal.Type != TypeOrdMap || otherVal.UnsafePtr == nil {
		return
	}
	other := (*OrdMap)(otherVal.UnsafePtr)
	if other.size == 0 {
		return
	}
	if oa := b.oa; oa != nil {
		if other.strOA != nil {
			src := other.strOA.entries
			slots := oa.slots
			mask := oa.mask
			entries := oa.entries
			for i := range src {
				h := src[i].hash
				if h == 0 {
					continue
				}
				k := src[i].key
				v := src[i].val
				htag := uint64(h) << 32
				kn := len(k)
				kp := unsafe.StringData(k)
				idx := h & mask
				for {
					sl := slots[idx]
					if sl == 0 {
						if len(entries)*2 >= len(slots) {
							oa.grow()
							slots = oa.slots
							mask = oa.mask
							entries = oa.entries
							idx = h & mask
							for slots[idx] != 0 {
								idx = (idx + 1) & mask
							}
						}
						entries = append(entries, ordStrEntry{hash: h, key: k, val: v})
						oa.entries = entries
						slots[idx] = htag | uint64(len(entries))
						oa.size++
						break
					}
					if (sl & 0xffffffff00000000) == htag {
						e := &entries[uint32(sl)-1]
						ek := e.key
						eq := len(ek) == kn
						if eq && kn > 0 {
							ep := unsafe.StringData(ek)
							if ep != kp {
								if kn <= 8 {
									if kn >= 4 {
										p1, p2 := unsafe.Pointer(ep), unsafe.Pointer(kp)
										off := uintptr(kn - 4)
										eq = *(*uint32)(p1) == *(*uint32)(p2) &&
											*(*uint32)(unsafe.Add(p1, off)) == *(*uint32)(unsafe.Add(p2, off))
									} else {
										ba := unsafe.Slice(ep, kn)
										bb := unsafe.Slice(kp, kn)
										eq = ba[0] == bb[0] && ba[kn>>1] == bb[kn>>1] && ba[kn-1] == bb[kn-1]
									}
								} else {
									eq = ek == k
								}
							}
						}
						if eq {
							e.val.Type = TypeInt
							e.val.IntVal = int64(int32(e.val.IntVal + v.IntVal))
							e.val.UnsafePtr = nil
							break
						}
					}
					idx = (idx + 1) & mask
				}
			}
			b.size = oa.size
			return
		}
		if vr := other.valRoot; vr != nil && vr.leaf {
			cnt := int(vr.n)
			for i := 0; i < cnt; i++ {
				it := &vr.items[i]
				k := ordValStrKey(it.Key)
				oa.putCombineIntAdd(k, it.Val, ordStrHash32(k))
			}
			b.size = oa.size
			return
		}
		if other.valRoot != nil {
			oa.putValNodeCombine(other.valRoot, func(a, b Value) Value {
				return Int(IntAdd(a.IntVal, b.IntVal))
			})
		}
		b.size = oa.size
		return
	}
	b.root, b.size = ordValRootInsertOrdMapStr(b.root, b.size, other, func(a, b Value) Value {
		return Int(IntAdd(a.IntVal, b.IntVal))
	}, false, true, b.tx)
}

func OrdMapAlterStr(k string, m Value, f func(Value, bool) (Value, bool)) Value {
	oldV, ok := OrdMapLookupStr(k, m)
	nv, keep := f(oldV, ok)
	if keep {
		return OrdMapInsertStr(k, nv, m)
	}
	if ok {
		return OrdMapDeleteStr(k, m)
	}
	return m
}

// --- Public Tuple (Int, String)-keyed OrdMap API (canonical ordTuple ordInt ordString) ---

func ordTupleIntStrCmp(a, b Value, extract func(Value) (int64, string)) int {
	a0, a1 := extract(a)
	b0, b1 := extract(b)
	if a0 < b0 {
		return -1
	}
	if a0 > b0 {
		return 1
	}
	if a1 < b1 {
		return -1
	}
	if a1 > b1 {
		return 1
	}
	return 0
}

func (m *OrdMap) lookupTupleIntStrSlow(k0 int64, k1 string, extract func(Value) (int64, string)) (Value, bool) {
	if m.valRoot == nil {
		return Value{}, false
	}
	cur := m.valRoot
	for cur != nil {
		lo, hi := 0, int(cur.n)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			m0, m1 := extract(cur.items[mid].Key)
			if k0 > m0 || (k0 == m0 && k1 > m1) {
				lo = mid + 1
			} else if k0 < m0 || k1 < m1 {
				hi = mid
			} else {
				return cur.items[mid].Val, true
			}
		}
		if cur.leaf {
			return Value{}, false
		}
		cur = cur.children[lo]
	}
	return Value{}, false
}

func OrdMapLookupTupleIntStr(k0 int64, k1 string, m Value, extract func(Value) (int64, string)) (Value, bool) {
	om := AsOrdMap(m)
	if om.size == 0 {
		return Value{}, false
	}
	if om.tupleIS != nil {
		return om.tupleIS.lookup(k0, k1)
	}
	return om.lookupTupleIntStrSlow(k0, k1, extract)
}

func OrdMapMemberTupleIntStr(k0 int64, k1 string, m Value, extract func(Value) (int64, string)) bool {
	_, ok := OrdMapLookupTupleIntStr(k0, k1, m, extract)
	return ok
}

func OrdMapInsertTupleIntStr(k0 int64, k1 string, keyVal, v, m Value, extract func(Value) (int64, string)) Value {
	om := AsOrdMap(m)
	if om.size == 0 {
		oa := newOrdTupleISOAMap(8)
		oa.put(k0, k1, keyVal, v)
		return OrdMapVal(&OrdMap{tupleIS: oa, size: 1})
	}
	if om.tupleIS != nil && om.size <= 32 {
		oa := om.tupleIS.clone()
		oa.put(k0, k1, keyVal, v)
		return OrdMapVal(&OrdMap{tupleIS: oa, size: oa.size})
	}
	root := om.materializeValRoot()
	cmp := func(a, b Value) int { return ordTupleIntStrCmp(a, b, extract) }
	nr, ns := ordValRootInsertCmp(root, om.size, keyVal, v, cmp, false, 0)
	return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
}

func OrdMapDeleteTupleIntStr(k0 int64, k1 string, keyVal, m Value, extract func(Value) (int64, string)) Value {
	om := AsOrdMap(m)
	if om.size == 0 {
		return m
	}
	if om.tupleIS != nil {
		if _, ok := om.tupleIS.lookup(k0, k1); !ok {
			return m
		}
		if om.size <= 32 {
			oa := om.tupleIS.clone()
			oa.deleteKey(k0, k1)
			return OrdMapVal(&OrdMap{tupleIS: oa, size: oa.size})
		}
	}
	root := om.materializeValRoot()
	cmp := func(a, b Value) int { return ordTupleIntStrCmp(a, b, extract) }
	nr, ns, del := ordValRootDeleteCmp(root, om.size, keyVal, cmp, 0)
	if !del {
		return m
	}
	return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
}

func OrdMapAlterTupleIntStr(k0 int64, k1 string, keyVal, m Value, extract func(Value) (int64, string), f func(Value, bool) (Value, bool)) Value {
	oldV, ok := OrdMapLookupTupleIntStr(k0, k1, m, extract)
	nv, keep := f(oldV, ok)
	if keep {
		return OrdMapInsertTupleIntStr(k0, k1, keyVal, nv, m, extract)
	}
	if ok {
		return OrdMapDeleteTupleIntStr(k0, k1, keyVal, m, extract)
	}
	return m
}

type OrdMapTupleIntStrTx struct {
	oa *ordTupleISOAMap
}

func OrdMapBeginTupleIntStr(m Value, extract func(Value) (int64, string)) OrdMapTupleIntStrTx {
	return OrdMapBeginTupleIntStrCap(m, 16, false, extract)
}

func OrdMapBeginTupleIntStrCap(m Value, capHint int, take bool, extract func(Value) (int64, string)) OrdMapTupleIntStrTx {
	om := AsOrdMap(m)
	if om.size == 0 {
		return OrdMapTupleIntStrTx{oa: newOrdTupleISOAMap(capHint)}
	}
	if om.tupleIS != nil {
		if take {
			om.tupleIS.sortedOnce = sync.Once{}
			om.tupleIS.sortedIdx = nil
			return OrdMapTupleIntStrTx{oa: om.tupleIS}
		}
		return OrdMapTupleIntStrTx{oa: om.tupleIS.clone()}
	}
	items := collectOrdMapItems(om)
	hint := len(items)
	if capHint > hint {
		hint = capHint
	}
	oa := newOrdTupleISOAMap(hint)
	for _, it := range items {
		k0, k1 := extract(it.Key)
		oa.put(k0, k1, it.Key, it.Val)
	}
	return OrdMapTupleIntStrTx{oa: oa}
}

func (b *OrdMapTupleIntStrTx) Lookup(k0 int64, k1 string) (Value, bool) {
	if b.oa == nil || b.oa.size == 0 {
		return Value{}, false
	}
	return b.oa.lookup(k0, k1)
}

func (b *OrdMapTupleIntStrTx) Insert(k0 int64, k1 string, keyVal, v Value) {
	b.oa.put(k0, k1, keyVal, v)
}

func (b *OrdMapTupleIntStrTx) Delete(k0 int64, k1 string) {
	if b.oa == nil || b.oa.size == 0 {
		return
	}
	b.oa.deleteKey(k0, k1)
}

func (b *OrdMapTupleIntStrTx) Alter(k0 int64, k1 string, keyVal Value, f func(Value, bool) (Value, bool)) {
	b.oa.alter(k0, k1, keyVal, f)
}

func (b *OrdMapTupleIntStrTx) Finish() Value {
	if b.oa == nil || b.oa.size == 0 {
		return OrdMapEmptyVal
	}
	return OrdMapVal(&OrdMap{tupleIS: b.oa, size: b.oa.size})
}

// --- Public Tuple(Int, Int)-keyed OrdMap API (32-way COW B-tree) ---

func OrdMapLookupTupleIntInt(k0, k1 int64, m Value, extract func(Value) (int64, int64)) (Value, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedOA != nil {
			return om.typedOA.lookupTupleII(k0, k1)
		}
	}
	om := AsOrdMap(m)
	if om.size == 0 {
		return Value{}, false
	}
	if om.tupleIIOA != nil {
		return om.tupleIIOA.lookup(k0, k1)
	}
	if om.tupleIIRoot != nil {
		return om.tupleIIRoot.lookup(ordTupleIIKey{k0, k1})
	}
	if om.valRoot != nil {
		target := ordTupleIIKey{k0, k1}
		cur := om.valRoot
		for cur != nil {
			lo, hi := 0, int(cur.n)
			for lo < hi {
				mid := int(uint(lo+hi) >> 1)
				a0, a1 := extract(cur.items[mid].Key)
				if a0 < target.k0 || (a0 == target.k0 && a1 < target.k1) {
					lo = mid + 1
				} else {
					hi = mid
				}
			}
			if lo < int(cur.n) {
				a0, a1 := extract(cur.items[lo].Key)
				if a0 == target.k0 && a1 == target.k1 {
					return cur.items[lo].Val, true
				}
			}
			if cur.leaf {
				return Value{}, false
			}
			cur = cur.children[lo]
		}
	}
	return Value{}, false
}

func OrdMapMemberTupleIntInt(k0, k1 int64, m Value, extract func(Value) (int64, int64)) bool {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedOA != nil {
			return om.typedOA.memberTupleII(k0, k1)
		}
	}
	_, ok := OrdMapLookupTupleIntInt(k0, k1, m, extract)
	return ok
}

func ordMapInsertTupleIntInt(k0, k1 int64, keyVal, v, m Value, boxKey func(int64, int64) Value, extract func(Value) (int64, int64)) Value {
	om := AsOrdMap(m)
	k := ordTupleIIKey{k0, k1}
	box := boxKey
	if box == nil {
		box = om.boxTupleII
	}
	if om.tx != 0 {
		if box != nil {
			om.boxTupleII = box
		}
		if om.tupleIIOA != nil {
			if om.tupleIIOA.insert(k0, k1, keyVal, v) {
				om.size++
			}
			om.setOnly = false
			return m
		}
		if om.size == 0 {
			if !om.orderedUsed {
				oa := newOrdTupleIIOAMap(16)
				oa.insert(k0, k1, keyVal, v)
				om.tupleIIOA = oa
				om.tupleIIRoot = nil
				om.intRoot = nil
				om.valRoot = nil
				om.intFlat = nil
				om.intOA = nil
				om.strOA = nil
				om.tupleIS = nil
				om.size = 1
				om.setOnly = false
				return m
			}
			root := &ordTupleIINode{n: 1, leaf: true, owner: om.tx}
			root.keys[0] = k
			root.origKeys[0] = keyVal
			root.vals[0] = v
			om.tupleIIRoot = root
			om.intRoot = nil
			om.valRoot = nil
			om.intFlat = nil
			om.intOA = nil
			om.strOA = nil
			om.tupleIS = nil
			om.size = 1
			om.setOnly = false
			return m
		}
		if om.tupleIIRoot != nil {
			om.tupleIIRoot, om.size = ordTupleIIRootInsert(om.tupleIIRoot, om.size, k, keyVal, v, om.tx)
			om.setOnly = false
			return m
		}
		items := collectOrdMapItems(om)
		var root *ordTupleIINode
		sz := 0
		for _, it := range items {
			a0, a1 := extract(it.Key)
			root, sz = ordTupleIIRootInsert(root, sz, ordTupleIIKey{a0, a1}, it.Key, it.Val, om.tx)
		}
		root, sz = ordTupleIIRootInsert(root, sz, k, keyVal, v, om.tx)
		om.tupleIIRoot = root
		om.intRoot = nil
		om.valRoot = nil
		om.intFlat = nil
		om.intOA = nil
		om.tupleIIOA = nil
		om.strOA = nil
		om.tupleIS = nil
		om.size = sz
		om.setOnly = false
		return m
	}
	if om.size == 0 {
		root := &ordTupleIINode{n: 1, leaf: true}
		root.keys[0] = k
		root.origKeys[0] = keyVal
		root.vals[0] = v
		return OrdMapVal(&OrdMap{tupleIIRoot: root, boxTupleII: box, size: 1})
	}
	if om.tupleIIRoot != nil {
		nr, ns := ordTupleIIRootInsert(om.tupleIIRoot, om.size, k, keyVal, v, 0)
		return OrdMapVal(&OrdMap{tupleIIRoot: nr, boxTupleII: box, size: ns})
	}
	items := collectOrdMapItems(om)
	var root *ordTupleIINode
	sz := 0
	tx := nextOrdMapTx()
	for _, it := range items {
		a0, a1 := extract(it.Key)
		root, sz = ordTupleIIRootInsert(root, sz, ordTupleIIKey{a0, a1}, it.Key, it.Val, tx)
	}
	root, sz = ordTupleIIRootInsert(root, sz, k, keyVal, v, tx)
	return OrdMapVal(&OrdMap{tupleIIRoot: root, boxTupleII: box, size: sz})
}

func OrdMapInsertTupleIntInt(k0, k1 int64, keyVal, v, m Value, extract func(Value) (int64, int64)) Value {
	return ordMapInsertTupleIntInt(k0, k1, keyVal, v, m, nil, extract)
}

func OrdMapInsertTupleIntIntLazy(k0, k1 int64, v, m Value, boxKey func(int64, int64) Value, extract func(Value) (int64, int64)) Value {
	return ordMapInsertTupleIntInt(k0, k1, Value{}, v, m, boxKey, extract)
}

func OrdMapDeleteTupleIntInt(k0, k1 int64, m Value, extract func(Value) (int64, int64)) Value {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 && om.typedOA != nil {
			if om.typedOA.delTupleII(k0, k1) {
				om.size--
			}
			return m
		}
	}
	om := AsOrdMap(m)
	if om.size == 0 {
		return m
	}
	k := ordTupleIIKey{k0, k1}
	if om.tx != 0 {
		if om.tupleIIOA != nil {
			if om.tupleIIOA.del(k0, k1) {
				om.size--
			}
			return m
		}
		if om.tupleIIRoot != nil {
			nr, ns, del := ordTupleIIRootDelete(om.tupleIIRoot, om.size, k, om.tx)
			if del {
				om.tupleIIRoot = nr
				om.size = ns
			}
			return m
		}
		if _, ok := OrdMapLookupTupleIntInt(k0, k1, m, extract); !ok {
			return m
		}
		items := collectOrdMapItems(om)
		var root *ordTupleIINode
		sz := 0
		for _, it := range items {
			a0, a1 := extract(it.Key)
			if a0 == k0 && a1 == k1 {
				continue
			}
			root, sz = ordTupleIIRootInsert(root, sz, ordTupleIIKey{a0, a1}, it.Key, it.Val, om.tx)
		}
		om.tupleIIRoot = root
		om.intRoot = nil
		om.valRoot = nil
		om.intFlat = nil
		om.intOA = nil
		om.tupleIIOA = nil
		om.strOA = nil
		om.tupleIS = nil
		om.size = sz
		om.setOnly = false
		return m
	}
	if om.tupleIIRoot != nil {
		nr, ns, del := ordTupleIIRootDelete(om.tupleIIRoot, om.size, k, 0)
		if !del {
			return m
		}
		return OrdMapVal(&OrdMap{tupleIIRoot: nr, boxTupleII: om.boxTupleII, size: ns})
	}
	if _, ok := OrdMapLookupTupleIntInt(k0, k1, m, extract); !ok {
		return m
	}
	items := collectOrdMapItems(om)
	var root *ordTupleIINode
	sz := 0
	tx := nextOrdMapTx()
	for _, it := range items {
		a0, a1 := extract(it.Key)
		if a0 == k0 && a1 == k1 {
			continue
		}
		root, sz = ordTupleIIRootInsert(root, sz, ordTupleIIKey{a0, a1}, it.Key, it.Val, tx)
	}
	return OrdMapVal(&OrdMap{tupleIIRoot: root, boxTupleII: om.boxTupleII, size: sz})
}

func OrdMapAlterTupleIntInt(k0, k1 int64, keyVal, m Value, extract func(Value) (int64, int64), f func(Value, bool) (Value, bool)) Value {
	oldV, ok := OrdMapLookupTupleIntInt(k0, k1, m, extract)
	nv, keep := f(oldV, ok)
	if keep {
		return OrdMapInsertTupleIntInt(k0, k1, keyVal, nv, m, extract)
	}
	if ok {
		return OrdMapDeleteTupleIntInt(k0, k1, m, extract)
	}
	return m
}

type OrdMapTupleIntIntTx struct {
	root       *ordTupleIINode
	boxTupleII func(int64, int64) Value
	size       int
	tx         uint64
}

func OrdMapBeginTupleIntInt(m Value, extract func(Value) (int64, int64)) OrdMapTupleIntIntTx {
	om := AsOrdMap(m)
	tx := nextOrdMapTx()
	if om.size == 0 {
		return OrdMapTupleIntIntTx{tx: tx}
	}
	if om.tupleIIRoot != nil {
		return OrdMapTupleIntIntTx{root: om.tupleIIRoot, boxTupleII: om.boxTupleII, size: om.size, tx: tx}
	}
	items := collectOrdMapItems(om)
	var root *ordTupleIINode
	sz := 0
	for _, it := range items {
		a0, a1 := extract(it.Key)
		root, sz = ordTupleIIRootInsert(root, sz, ordTupleIIKey{a0, a1}, it.Key, it.Val, tx)
	}
	return OrdMapTupleIntIntTx{root: root, boxTupleII: om.boxTupleII, size: sz, tx: tx}
}

func (b *OrdMapTupleIntIntTx) Lookup(k0, k1 int64) (Value, bool) {
	if b.size == 0 || b.root == nil {
		return Value{}, false
	}
	return b.root.lookup(ordTupleIIKey{k0, k1})
}

func (b *OrdMapTupleIntIntTx) Insert(k0, k1 int64, keyVal, v Value) {
	b.root, b.size = ordTupleIIRootInsert(b.root, b.size, ordTupleIIKey{k0, k1}, keyVal, v, b.tx)
}

func (b *OrdMapTupleIntIntTx) Delete(k0, k1 int64) {
	if b.size == 0 {
		return
	}
	b.root, b.size, _ = ordTupleIIRootDelete(b.root, b.size, ordTupleIIKey{k0, k1}, b.tx)
}

func (b *OrdMapTupleIntIntTx) Alter(k0, k1 int64, keyVal Value, f func(Value, bool) (Value, bool)) {
	k := ordTupleIIKey{k0, k1}
	cur := b.root
	for cur != nil {
		i, found := cur.find(k)
		if found {
			nv, keep := f(cur.vals[i], true)
			if keep {
				if cur.owner == b.tx {
					cur.origKeys[i] = keyVal
					cur.vals[i] = nv
				} else {
					b.root, b.size = ordTupleIIRootInsert(b.root, b.size, k, keyVal, nv, b.tx)
				}
			} else {
				b.root, b.size, _ = ordTupleIIRootDelete(b.root, b.size, k, b.tx)
			}
			return
		}
		if cur.leaf {
			break
		}
		cur = cur.children[i]
	}
	nv, keep := f(Value{}, false)
	if keep {
		b.root, b.size = ordTupleIIRootInsert(b.root, b.size, k, keyVal, nv, b.tx)
	}
}

func (b *OrdMapTupleIntIntTx) Finish() Value {
	if b.size == 0 {
		return OrdMapEmptyVal
	}
	return OrdMapVal(&OrdMap{tupleIIRoot: b.root, boxTupleII: b.boxTupleII, size: b.size})
}

// --- Public Float64-keyed OrdMap API ---

func OrdMapLookupNum(k float64, m Value) (Value, bool) {
	om := AsOrdMap(m)
	if om.valRoot != nil {
		return om.valRoot.lookupCmp(Float(k), ordFloatCmp)
	}
	return Value{}, false
}

func OrdMapInsertNum(k float64, v Value, m Value) Value {
	om := AsOrdMap(m)
	if om.tx != 0 {
		om.valRoot, om.size = ordValRootInsertCmp(om.valRoot, om.size, Float(k), v, ordFloatCmp, false, om.tx)
		om.intRoot = nil
		om.tupleIIRoot = nil
		om.intFlat = nil
		om.intOA = nil
		om.tupleIIOA = nil
		om.strOA = nil
		om.tupleIS = nil
		om.setOnly = false
		return m
	}
	nr, ns := ordValRootInsertCmp(om.valRoot, om.size, Float(k), v, ordFloatCmp, false, 0)
	return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
}

func OrdMapDeleteNum(k float64, m Value) Value {
	om := AsOrdMap(m)
	if om.valRoot == nil {
		return m
	}
	if om.tx != 0 {
		nr, ns, del := ordValRootDeleteCmp(om.valRoot, om.size, Float(k), ordFloatCmp, om.tx)
		if del {
			om.valRoot = nr
			om.size = ns
		}
		return m
	}
	nr, ns, del := ordValRootDeleteCmp(om.valRoot, om.size, Float(k), ordFloatCmp, 0)
	if !del {
		return m
	}
	return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
}

// --- Public Generic Comparator OrdMap API ---

func (m *OrdMap) LookupCmp(k Value, cmp func(Value, Value) int) (Value, bool) {
	if m == nil || m.size == 0 {
		return Value{}, false
	}
	if m.valRoot != nil {
		return m.valRoot.lookupCmp(k, cmp)
	}
	if m.intOA != nil {
		idx := m.intOA.ensureSorted()
		slots := m.intOA.slots
		lo, hi := 0, len(idx)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			s := &slots[idx[mid]]
			c := cmp(k, Int(s.key))
			if c > 0 {
				lo = mid + 1
			} else if c < 0 {
				hi = mid
			} else {
				return s.val, true
			}
		}
		return Value{}, false
	}
	if m.tupleIIOA != nil {
		idx := m.tupleIIOA.ensureSorted()
		slots := m.tupleIIOA.slots
		lo, hi := 0, len(idx)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			s := &slots[idx[mid]]
			c := cmp(k, ordTupleIIKeyVal(s.origKey, ordTupleIIKey{s.k0, s.k1}, m.boxTupleII))
			if c > 0 {
				lo = mid + 1
			} else if c < 0 {
				hi = mid
			} else {
				return s.val, true
			}
		}
		return Value{}, false
	}
	if m.strOA != nil {
		idx := m.strOA.ensureSorted()
		entries := m.strOA.entries
		lo, hi := 0, len(idx)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			ei := idx[mid]
			c := cmp(k, Str(entries[ei].key))
			if c > 0 {
				lo = mid + 1
			} else if c < 0 {
				hi = mid
			} else {
				return entries[ei].val, true
			}
		}
		return Value{}, false
	}
	if m.tupleIIRoot != nil {
		cur := m.tupleIIRoot
		for cur != nil {
			lo, hi := 0, int(cur.n)
			for lo < hi {
				mid := int(uint(lo+hi) >> 1)
				c := cmp(k, ordTupleIIKeyVal(cur.origKeys[mid], cur.keys[mid], m.boxTupleII))
				if c > 0 {
					lo = mid + 1
				} else if c < 0 {
					hi = mid
				} else {
					return cur.vals[mid], true
				}
			}
			if cur.leaf {
				return Value{}, false
			}
			cur = cur.children[lo]
		}
		return Value{}, false
	}
	if m.tupleIS != nil {
		idx := m.tupleIS.ensureSorted()
		lo, hi := 0, len(idx)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			ei := idx[mid]
			c := cmp(k, m.tupleIS.origKeys[ei])
			if c > 0 {
				lo = mid + 1
			} else if c < 0 {
				hi = mid
			} else {
				return m.tupleIS.vals[ei], true
			}
		}
		return Value{}, false
	}
	if m.intFlat != nil {
		ks, vs := collectOrdMapInts(m)
		lo, hi := 0, len(ks)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			c := cmp(k, Int(ks[mid]))
			if c > 0 {
				lo = mid + 1
			} else if c < 0 {
				hi = mid
			} else {
				if vs == nil {
					return Value{}, true
				}
				return vs[mid], true
			}
		}
		return Value{}, false
	}
	// Polymorphic comparator on an Int-optimized tree: walk intRoot without allocating.
	cur := m.intRoot
	for cur != nil {
		lo, hi := 0, int(cur.n)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			c := cmp(k, Int(cur.keys[mid]))
			if c > 0 {
				lo = mid + 1
			} else if c < 0 {
				hi = mid
			} else {
				return cur.vals[mid], true
			}
		}
		if cur.leaf {
			return Value{}, false
		}
		cur = cur.children[lo]
	}
	return Value{}, false
}

func (m *OrdMap) InsertCmp(k, v Value, cmp func(Value, Value) int) *OrdMap {
	if m != nil && m.tx != 0 {
		root := m.materializeValRoot()
		m.valRoot, m.size = ordValRootInsertCmp(root, m.size, k, v, cmp, false, m.tx)
		m.intRoot = nil
		m.tupleIIRoot = nil
		m.intFlat = nil
		m.intOA = nil
		m.tupleIIOA = nil
		m.strOA = nil
		m.tupleIS = nil
		m.setOnly = false
		return m
	}
	if m == nil || m.size == 0 {
		nr, ns := ordValRootInsertCmp(nil, 0, k, v, cmp, false, 0)
		return &OrdMap{valRoot: nr, size: ns}
	}
	root := m.materializeValRoot()
	nr, ns := ordValRootInsertCmp(root, m.size, k, v, cmp, false, 0)
	return &OrdMap{valRoot: nr, size: ns}
}

func (m *OrdMap) DeleteCmp(k Value, cmp func(Value, Value) int) *OrdMap {
	if m == nil || m.size == 0 {
		return m
	}
	if m.tx != 0 {
		root := m.materializeValRoot()
		nr, ns, del := ordValRootDeleteCmp(root, m.size, k, cmp, m.tx)
		if del {
			m.valRoot = nr
			m.size = ns
			m.intRoot = nil
			m.tupleIIRoot = nil
			m.intFlat = nil
			m.intOA = nil
			m.tupleIIOA = nil
			m.strOA = nil
			m.tupleIS = nil
			m.setOnly = false
		}
		return m
	}
	root := m.materializeValRoot()
	nr, ns, del := ordValRootDeleteCmp(root, m.size, k, cmp, 0)
	if !del {
		return m
	}
	return &OrdMap{valRoot: nr, size: ns}
}

func (m *OrdMap) AlterCmp(k Value, cmp func(Value, Value) int, f func(Value, bool) (Value, bool)) *OrdMap {
	oldV, ok := m.LookupCmp(k, cmp)
	nv, keep := f(oldV, ok)
	if keep {
		return m.InsertCmp(k, nv, cmp)
	}
	if ok {
		return m.DeleteCmp(k, cmp)
	}
	if m == nil {
		return &ordMapEmptyInstance
	}
	return m
}

type OrdMapCmpTx struct {
	root *ordValNode
	size int
	tx   uint64
	cmp  func(Value, Value) int
}

func OrdMapBeginCmp(m Value, cmp func(Value, Value) int) OrdMapCmpTx {
	om := AsOrdMap(m)
	tx := nextOrdMapTx()
	root := om.materializeValRoot()
	return OrdMapCmpTx{root: root, size: om.size, tx: tx, cmp: cmp}
}

func (b *OrdMapCmpTx) Lookup(k Value) (Value, bool) {
	if b.size == 0 || b.root == nil {
		return Value{}, false
	}
	return b.root.lookupCmp(k, b.cmp)
}

func (b *OrdMapCmpTx) Insert(k, v Value) {
	b.root, b.size = ordValRootInsertCmp(b.root, b.size, k, v, b.cmp, false, b.tx)
}

func (b *OrdMapCmpTx) Delete(k Value) {
	if b.size == 0 {
		return
	}
	b.root, b.size, _ = ordValRootDeleteCmp(b.root, b.size, k, b.cmp, b.tx)
}

func (b *OrdMapCmpTx) Alter(k Value, f func(Value, bool) (Value, bool)) {
	cur := b.root
	for cur != nil {
		i, found := cur.findCmp(k, b.cmp)
		if found {
			nv, keep := f(cur.items[i].Val, true)
			if keep {
				if cur.owner == b.tx {
					cur.items[i].Val = nv
				} else {
					b.root, b.size = ordValRootInsertCmp(b.root, b.size, k, nv, b.cmp, false, b.tx)
				}
			} else {
				b.root, b.size, _ = ordValRootDeleteCmp(b.root, b.size, k, b.cmp, b.tx)
			}
			return
		}
		if cur.leaf {
			break
		}
		cur = cur.children[i]
	}
	nv, keep := f(Value{}, false)
	if keep {
		b.root, b.size = ordValRootInsertCmp(b.root, b.size, k, nv, b.cmp, false, b.tx)
	}
}

func (b *OrdMapCmpTx) Finish() Value {
	if b.size == 0 {
		return OrdMapEmptyVal
	}
	return OrdMapVal(&OrdMap{valRoot: b.root, size: b.size})
}

func (m *OrdMap) Size() int {
	if m == nil {
		return 0
	}
	return m.size
}

func (m *OrdMap) FoldlWithKey(z Value, f func(Value, Value, Value) Value) Value {
	if m == nil || m.size == 0 {
		return z
	}
	if m.intFlat != nil {
		acc := z
		if m.intFlat.bits != nil {
			for wi, w := range m.intFlat.bits {
				base := m.intFlat.base + int64(wi<<6)
				for w != 0 {
					tz := bits.TrailingZeros64(w)
					acc = f(acc, Int(base+int64(tz)), Value{})
					w &= w - 1
				}
			}
			return acc
		}
		if m.intFlat.vals == nil {
			for _, k := range m.intFlat.keys {
				acc = f(acc, Int(k), Value{})
			}
		} else {
			for i, k := range m.intFlat.keys {
				acc = f(acc, Int(k), m.intFlat.vals[i])
			}
		}
		return acc
	}
	if m.intOA != nil {
		acc := z
		slots := m.intOA.slots
		for _, si := range m.intOA.ensureSorted() {
			acc = f(acc, Int(slots[si].key), slots[si].val)
		}
		return acc
	}
	if m.tupleIIOA != nil {
		acc := z
		slots := m.tupleIIOA.slots
		for _, si := range m.tupleIIOA.ensureSorted() {
			s := &slots[si]
			acc = f(acc, ordTupleIIKeyVal(s.origKey, ordTupleIIKey{s.k0, s.k1}, m.boxTupleII), s.val)
		}
		return acc
	}
	if m.strOA != nil {
		acc := z
		entries := m.strOA.entries
		for _, ei := range m.strOA.ensureSorted() {
			acc = f(acc, Str(entries[ei].key), entries[ei].val)
		}
		return acc
	}
	if m.tupleIS != nil {
		acc := z
		for _, ei := range m.tupleIS.ensureSorted() {
			acc = f(acc, m.tupleIS.origKeys[ei], m.tupleIS.vals[ei])
		}
		return acc
	}
	if m.tupleIIRoot != nil {
		return m.tupleIIRoot.foldlWithKey(z, m.boxTupleII, f)
	}
	if m.intRoot != nil {
		return m.intRoot.foldlWithKey(z, f)
	}
	return m.valRoot.foldlWithKey(z, f)
}

func (m *OrdMap) FoldrWithKey(z Value, f func(Value, Value, Value) Value) Value {
	if m == nil || m.size == 0 {
		return z
	}
	if m.intFlat != nil {
		acc := z
		if m.intFlat.bits != nil {
			for wi := len(m.intFlat.bits) - 1; wi >= 0; wi-- {
				w := m.intFlat.bits[wi]
				base := m.intFlat.base + int64(wi<<6)
				for w != 0 {
					pos := 63 - bits.LeadingZeros64(w)
					acc = f(acc, Int(base+int64(pos)), Value{})
					w &^= uint64(1) << pos
				}
			}
			return acc
		}
		if m.intFlat.vals == nil {
			for i := len(m.intFlat.keys) - 1; i >= 0; i-- {
				acc = f(acc, Int(m.intFlat.keys[i]), Value{})
			}
		} else {
			for i := len(m.intFlat.keys) - 1; i >= 0; i-- {
				acc = f(acc, Int(m.intFlat.keys[i]), m.intFlat.vals[i])
			}
		}
		return acc
	}
	if m.intOA != nil {
		idx := m.intOA.ensureSorted()
		slots := m.intOA.slots
		acc := z
		for i := len(idx) - 1; i >= 0; i-- {
			s := &slots[idx[i]]
			acc = f(acc, Int(s.key), s.val)
		}
		return acc
	}
	if m.tupleIIOA != nil {
		idx := m.tupleIIOA.ensureSorted()
		slots := m.tupleIIOA.slots
		acc := z
		for i := len(idx) - 1; i >= 0; i-- {
			s := &slots[idx[i]]
			acc = f(acc, ordTupleIIKeyVal(s.origKey, ordTupleIIKey{s.k0, s.k1}, m.boxTupleII), s.val)
		}
		return acc
	}
	if m.strOA != nil {
		idx := m.strOA.ensureSorted()
		entries := m.strOA.entries
		acc := z
		for i := len(idx) - 1; i >= 0; i-- {
			ei := idx[i]
			acc = f(acc, Str(entries[ei].key), entries[ei].val)
		}
		return acc
	}
	if m.tupleIS != nil {
		idx := m.tupleIS.ensureSorted()
		acc := z
		for i := len(idx) - 1; i >= 0; i-- {
			ei := idx[i]
			acc = f(acc, m.tupleIS.origKeys[ei], m.tupleIS.vals[ei])
		}
		return acc
	}
	if m.tupleIIRoot != nil {
		return m.tupleIIRoot.foldrWithKey(z, m.boxTupleII, f)
	}
	if m.intRoot != nil {
		return m.intRoot.foldrWithKey(z, f)
	}
	return m.valRoot.foldrWithKey(z, f)
}

func (n *ordIntNode) mapValuesTx(f func(Value) Value, tx uint64) *ordIntNode {
	if n == nil {
		return nil
	}
	w := n.writable(tx)
	cnt := int(w.n)
	if w.leaf {
		for i := 0; i < cnt; i++ {
			w.vals[i] = f(w.vals[i])
		}
		return w
	}
	for i := 0; i < cnt; i++ {
		w.children[i] = w.children[i].mapValuesTx(f, tx)
		w.vals[i] = f(w.vals[i])
	}
	w.children[cnt] = w.children[cnt].mapValuesTx(f, tx)
	return w
}

func (n *ordValNode) mapValuesTx(f func(Value) Value, tx uint64) *ordValNode {
	if n == nil {
		return nil
	}
	w := n.writable(tx)
	cnt := int(w.n)
	if w.leaf {
		for i := 0; i < cnt; i++ {
			w.items[i].Val = f(w.items[i].Val)
		}
		return w
	}
	for i := 0; i < cnt; i++ {
		w.children[i] = w.children[i].mapValuesTx(f, tx)
		w.items[i].Val = f(w.items[i].Val)
	}
	w.children[cnt] = w.children[cnt].mapValuesTx(f, tx)
	return w
}

func (n *ordTupleIINode) mapValuesTx(f func(Value) Value, tx uint64) *ordTupleIINode {
	if n == nil {
		return nil
	}
	w := n.writable(tx)
	cnt := int(w.n)
	if w.leaf {
		for i := 0; i < cnt; i++ {
			w.vals[i] = f(w.vals[i])
		}
		return w
	}
	for i := 0; i < cnt; i++ {
		w.children[i] = w.children[i].mapValuesTx(f, tx)
		w.vals[i] = f(w.vals[i])
	}
	w.children[cnt] = w.children[cnt].mapValuesTx(f, tx)
	return w
}

func (m *OrdMap) MapValues(f func(Value) Value) *OrdMap {
	if m == nil {
		return &ordMapEmptyInstance
	}
	if m.tx != 0 {
		if m.size == 0 {
			return m
		}
		if m.intOA != nil {
			slots := m.intOA.slots
			for i := range slots {
				if slots[i].used == 1 {
					slots[i].val = f(slots[i].val)
				}
			}
			m.setOnly = false
			return m
		}
		if m.tupleIIOA != nil {
			slots := m.tupleIIOA.slots
			for i := range slots {
				if slots[i].used == 1 {
					slots[i].val = f(slots[i].val)
				}
			}
			m.setOnly = false
			return m
		}
		if m.intRoot != nil {
			m.intRoot = m.intRoot.mapValuesTx(f, m.tx)
			m.setOnly = false
			return m
		}
		if m.strOA != nil {
			for i := range m.strOA.entries {
				if m.strOA.entries[i].hash != 0 {
					m.strOA.entries[i].val = f(m.strOA.entries[i].val)
				}
			}
			m.setOnly = false
			return m
		}
		if m.tupleIIRoot != nil {
			m.tupleIIRoot = m.tupleIIRoot.mapValuesTx(f, m.tx)
			m.setOnly = false
			return m
		}
		if m.valRoot != nil {
			m.valRoot = m.valRoot.mapValuesTx(f, m.tx)
			m.setOnly = false
			return m
		}
		if m.intFlat != nil {
			ks, vs := collectOrdMapInts(m)
			nvs := make([]Value, len(ks))
			for i := range ks {
				var ov Value
				if vs != nil {
					ov = vs[i]
				}
				nvs[i] = f(ov)
			}
			nm := ordIntFlatFromSorted(ks, nvs)
			nm.tx = m.tx
			return nm
		}
		if m.tupleIS != nil {
			oa := m.tupleIS.clone()
			for i, h := range oa.hashes {
				if h != 0 {
					oa.vals[i] = f(oa.vals[i])
				}
			}
			m.tupleIS = oa
			m.setOnly = false
			return m
		}
		return m
	}
	if m.size == 0 {
		return &ordMapEmptyInstance
	}
	if m.intFlat != nil {
		ks, vs := collectOrdMapInts(m)
		nvs := make([]Value, len(ks))
		for i := range ks {
			var ov Value
			if vs != nil {
				ov = vs[i]
			}
			nvs[i] = f(ov)
		}
		return ordIntFlatFromSorted(ks, nvs)
	}
	if m.intOA != nil {
		oa := m.intOA.clone()
		for i := range oa.slots {
			if oa.slots[i].used == 1 {
				oa.slots[i].val = f(oa.slots[i].val)
			}
		}
		return &OrdMap{intOA: oa, size: m.size}
	}
	if m.tupleIIOA != nil {
		oa := m.tupleIIOA.clone()
		for i := range oa.slots {
			if oa.slots[i].used == 1 {
				oa.slots[i].val = f(oa.slots[i].val)
			}
		}
		return &OrdMap{tupleIIOA: oa, boxTupleII: m.boxTupleII, size: m.size}
	}
	if m.strOA != nil {
		oa := m.strOA.clone()
		for i := range oa.entries {
			if oa.entries[i].hash != 0 {
				oa.entries[i].val = f(oa.entries[i].val)
			}
		}
		return &OrdMap{strOA: oa, size: m.size}
	}
	if m.tupleIS != nil {
		oa := m.tupleIS.clone()
		for i, h := range oa.hashes {
			if h != 0 {
				oa.vals[i] = f(oa.vals[i])
			}
		}
		return &OrdMap{tupleIS: oa, size: m.size}
	}
	if m.tupleIIRoot != nil {
		return &OrdMap{tupleIIRoot: m.tupleIIRoot.mapValues(f), boxTupleII: m.boxTupleII, size: m.size}
	}
	if m.intRoot != nil {
		return &OrdMap{intRoot: m.intRoot.mapValues(f), size: m.size}
	}
	return &OrdMap{valRoot: m.valRoot.mapValues(f), size: m.size}
}

func OrdMapMapValues(f func(Value) Value, m Value) Value {
	om := AsOrdMap(m)
	res := om.MapValues(f)
	if res == om && m.Type == TypeOrdMap {
		return m
	}
	return OrdMapVal(res)
}

// ---- Linear O(N) OrdMap collectors, bottom-up B-tree bulk loaders, and O(N+M) merges ----

func collectOrdInt(n *ordIntNode, keys *[]int64, vals *[]Value) {
	if n == nil {
		return
	}
	cnt := int(n.n)
	if n.leaf {
		*keys = append(*keys, n.keys[:cnt]...)
		*vals = append(*vals, n.vals[:cnt]...)
		return
	}
	for i := 0; i < cnt; i++ {
		collectOrdInt(n.children[i], keys, vals)
		*keys = append(*keys, n.keys[i])
		*vals = append(*vals, n.vals[i])
	}
	collectOrdInt(n.children[cnt], keys, vals)
}

func collectOrdVal(n *ordValNode, items *[]OrdMapItem) {
	if n == nil {
		return
	}
	cnt := int(n.n)
	if n.leaf {
		*items = append(*items, n.items[:cnt]...)
		return
	}
	for i := 0; i < cnt; i++ {
		collectOrdVal(n.children[i], items)
		*items = append(*items, n.items[i])
	}
	collectOrdVal(n.children[cnt], items)
}

func collectOrdMapItems(m *OrdMap) []OrdMapItem {
	if m == nil || m.size == 0 {
		return nil
	}
	return collectOrdMapItemsInto(m, make([]OrdMapItem, 0, m.size))
}

func collectOrdMapItemsInto(m *OrdMap, out []OrdMapItem) []OrdMapItem {
	if m == nil || m.size == 0 {
		return out
	}
	if m.intFlat != nil {
		if m.intFlat.bits != nil {
			for wi, w := range m.intFlat.bits {
				base := m.intFlat.base + int64(wi<<6)
				for w != 0 {
					tz := bits.TrailingZeros64(w)
					out = append(out, OrdMapItem{Key: Int(base + int64(tz))})
					w &= w - 1
				}
			}
			return out
		}
		if m.intFlat.vals == nil {
			for _, k := range m.intFlat.keys {
				out = append(out, OrdMapItem{Key: Int(k)})
			}
		} else {
			for i, k := range m.intFlat.keys {
				out = append(out, OrdMapItem{Key: Int(k), Val: m.intFlat.vals[i]})
			}
		}
		return out
	}
	if m.intOA != nil {
		slots := m.intOA.slots
		if m.tx != 0 && m.intOA.size <= 16 {
			start := len(out)
			for i := range slots {
				if slots[i].used == 1 {
					out = append(out, OrdMapItem{Key: Int(slots[i].key), Val: slots[i].val})
				}
			}
			for i := start + 1; i < len(out); i++ {
				cur := out[i]
				j := i - 1
				for j >= start && out[j].Key.IntVal > cur.Key.IntVal {
					out[j+1] = out[j]
					j--
				}
				out[j+1] = cur
			}
			return out
		}
		for _, si := range m.intOA.ensureSorted() {
			out = append(out, OrdMapItem{Key: Int(slots[si].key), Val: slots[si].val})
		}
		return out
	}
	if m.tupleIIOA != nil {
		slots := m.tupleIIOA.slots
		for _, si := range m.tupleIIOA.ensureSorted() {
			s := &slots[si]
			out = append(out, OrdMapItem{Key: ordTupleIIKeyVal(s.origKey, ordTupleIIKey{s.k0, s.k1}, m.boxTupleII), Val: s.val})
		}
		return out
	}
	if m.strOA != nil {
		entries := m.strOA.entries
		if m.tx != 0 && m.strOA.size <= 16 {
			start := len(out)
			for i := range entries {
				if entries[i].hash != 0 {
					out = append(out, OrdMapItem{Key: Str(entries[i].key), Val: entries[i].val})
				}
			}
			for i := start + 1; i < len(out); i++ {
				cur := out[i]
				j := i - 1
				for j >= start && out[j].Key.StrVal() > cur.Key.StrVal() {
					out[j+1] = out[j]
					j--
				}
				out[j+1] = cur
			}
			return out
		}
		for _, ei := range m.strOA.ensureSorted() {
			out = append(out, OrdMapItem{Key: Str(entries[ei].key), Val: entries[ei].val})
		}
		return out
	}
	if m.tupleIS != nil {
		for _, ei := range m.tupleIS.ensureSorted() {
			out = append(out, OrdMapItem{Key: m.tupleIS.origKeys[ei], Val: m.tupleIS.vals[ei]})
		}
		return out
	}
	if m.tupleIIRoot != nil {
		collectOrdTupleIIItems(m.tupleIIRoot, m.boxTupleII, &out)
		return out
	}
	if m.valRoot != nil {
		collectOrdVal(m.valRoot, &out)
		return out
	}
	if m.intRoot != nil {
		collectOrdIntItems(m.intRoot, &out)
	}
	return out
}

func collectOrdIntItems(n *ordIntNode, out *[]OrdMapItem) {
	if n == nil {
		return
	}
	cnt := int(n.n)
	if n.leaf {
		for i := 0; i < cnt; i++ {
			*out = append(*out, OrdMapItem{Key: Int(n.keys[i]), Val: n.vals[i]})
		}
		return
	}
	for i := 0; i < cnt; i++ {
		collectOrdIntItems(n.children[i], out)
		*out = append(*out, OrdMapItem{Key: Int(n.keys[i]), Val: n.vals[i]})
	}
	collectOrdIntItems(n.children[cnt], out)
}

func ordMapEqValue(eqV, a, b Value) bool {
	return Apply2(eqV, a, b).IntVal != 0
}

func OrdMapEq(eqK, eqV, m1Val, m2Val Value) bool {
	a := AsOrdMap(m1Val)
	b := AsOrdMap(m2Val)
	if a.size != b.size {
		return false
	}
	if a.size == 0 {
		return true
	}
	var ia, ib []OrdMapItem
	if a.size <= 16 {
		var bufA, bufB [16]OrdMapItem
		ia = collectOrdMapItemsInto(a, bufA[:0])
		ib = collectOrdMapItemsInto(b, bufB[:0])
	} else {
		ia = collectOrdMapItems(a)
		ib = collectOrdMapItems(b)
	}
	if len(ia) != len(ib) {
		return false
	}
	for i := range ia {
		if Apply2(eqK, ia[i].Key, ib[i].Key).IntVal == 0 {
			return false
		}
	}
	for i := range ia {
		if !ordMapEqValue(eqV, ia[i].Val, ib[i].Val) {
			return false
		}
	}
	return true
}

func OrdMapEqStr(eqV, m1Val, m2Val Value) bool {
	a := AsOrdMap(m1Val)
	b := AsOrdMap(m2Val)
	if a.size != b.size {
		return false
	}
	if a.size == 0 {
		return true
	}
	if a.strOA != nil && b.strOA != nil {
		entries := a.strOA.entries
		for i := range entries {
			bv, ok := b.strOA.lookup(entries[i].key)
			if !ok || !ordMapEqValue(eqV, entries[i].val, bv) {
				return false
			}
		}
		return true
	}
	if a.strOA != nil && b.valRoot != nil {
		entries := a.strOA.entries
		for i := range entries {
			bv, ok := b.valRoot.lookupStr(entries[i].key)
			if !ok || !ordMapEqValue(eqV, entries[i].val, bv) {
				return false
			}
		}
		return true
	}
	if b.strOA != nil && a.valRoot != nil {
		entries := b.strOA.entries
		for i := range entries {
			av, ok := a.valRoot.lookupStr(entries[i].key)
			if !ok || !ordMapEqValue(eqV, av, entries[i].val) {
				return false
			}
		}
		return true
	}
	var ia, ib []OrdMapItem
	if a.size <= 16 {
		var bufA, bufB [16]OrdMapItem
		ia = collectOrdMapItemsInto(a, bufA[:0])
		ib = collectOrdMapItemsInto(b, bufB[:0])
	} else {
		ia = collectOrdMapItems(a)
		ib = collectOrdMapItems(b)
	}
	if len(ia) != len(ib) {
		return false
	}
	for i := range ia {
		if ia[i].Key.StrVal() != ib[i].Key.StrVal() {
			return false
		}
	}
	for i := range ia {
		if !ordMapEqValue(eqV, ia[i].Val, ib[i].Val) {
			return false
		}
	}
	return true
}

func OrdMapEqInt(eqV, m1Val, m2Val Value) bool {
	a := AsOrdMap(m1Val)
	b := AsOrdMap(m2Val)
	if a.size != b.size {
		return false
	}
	if a.size == 0 {
		return true
	}
	if a.intOA != nil {
		slots := a.intOA.slots
		for i := range slots {
			if slots[i].used == 1 {
				bv, ok := OrdMapLookupInt(slots[i].key, m2Val)
				if !ok || !ordMapEqValue(eqV, slots[i].val, bv) {
					return false
				}
			}
		}
		return true
	}
	if b.intOA != nil {
		slots := b.intOA.slots
		for i := range slots {
			if slots[i].used == 1 {
				av, ok := OrdMapLookupInt(slots[i].key, m1Val)
				if !ok || !ordMapEqValue(eqV, av, slots[i].val) {
					return false
				}
			}
		}
		return true
	}
	var ia, ib []OrdMapItem
	if a.size <= 16 {
		var bufA, bufB [16]OrdMapItem
		ia = collectOrdMapItemsInto(a, bufA[:0])
		ib = collectOrdMapItemsInto(b, bufB[:0])
	} else {
		ia = collectOrdMapItems(a)
		ib = collectOrdMapItems(b)
	}
	if len(ia) != len(ib) {
		return false
	}
	for i := range ia {
		if ia[i].Key.IntVal != ib[i].Key.IntVal {
			return false
		}
	}
	for i := range ia {
		if !ordMapEqValue(eqV, ia[i].Val, ib[i].Val) {
			return false
		}
	}
	return true
}

func collectOrdIntKeys(n *ordIntNode, ks *[]int64) {
	if n == nil {
		return
	}
	if n.leaf {
		*ks = append(*ks, n.keys[:n.n]...)
		return
	}
	for i := 0; i < int(n.n); i++ {
		collectOrdIntKeys(n.children[i], ks)
		*ks = append(*ks, n.keys[i])
	}
	collectOrdIntKeys(n.children[n.n], ks)
}

func collectOrdMapIntKeys(m *OrdMap) []int64 {
	if m == nil || m.size == 0 {
		return nil
	}
	if m.intFlat != nil {
		if m.intFlat.keys != nil {
			return m.intFlat.keys
		}
		ks := make([]int64, 0, m.size)
		for wi, w := range m.intFlat.bits {
			base := m.intFlat.base + int64(wi<<6)
			for w != 0 {
				tz := bits.TrailingZeros64(w)
				ks = append(ks, base+int64(tz))
				w &= w - 1
			}
		}
		return ks
	}
	ks := make([]int64, 0, m.size)
	if m.intOA != nil {
		slots := m.intOA.slots
		for _, si := range m.intOA.ensureSorted() {
			ks = append(ks, slots[si].key)
		}
		return ks
	}
	if m.intRoot != nil {
		collectOrdIntKeys(m.intRoot, &ks)
		return ks
	}
	if m.valRoot != nil {
		items := make([]OrdMapItem, 0, m.size)
		collectOrdVal(m.valRoot, &items)
		for _, it := range items {
			ks = append(ks, it.Key.IntVal)
		}
	}
	return ks
}

func collectOrdMapInts(m *OrdMap) ([]int64, []Value) {
	if m == nil || m.size == 0 {
		return nil, nil
	}
	if m.intFlat != nil {
		if m.intFlat.keys != nil {
			if m.intFlat.vals != nil {
				return m.intFlat.keys, m.intFlat.vals
			}
			return m.intFlat.keys, make([]Value, len(m.intFlat.keys))
		}
		ks := make([]int64, 0, m.size)
		for wi, w := range m.intFlat.bits {
			base := m.intFlat.base + int64(wi<<6)
			for w != 0 {
				tz := bits.TrailingZeros64(w)
				ks = append(ks, base+int64(tz))
				w &= w - 1
			}
		}
		return ks, make([]Value, len(ks))
	}
	ks := make([]int64, 0, m.size)
	vs := make([]Value, 0, m.size)
	if m.intOA != nil {
		slots := m.intOA.slots
		for _, si := range m.intOA.ensureSorted() {
			ks = append(ks, slots[si].key)
			vs = append(vs, slots[si].val)
		}
		return ks, vs
	}
	if m.intRoot != nil {
		collectOrdInt(m.intRoot, &ks, &vs)
		return ks, vs
	}
	if m.valRoot != nil {
		items := make([]OrdMapItem, 0, m.size)
		collectOrdVal(m.valRoot, &items)
		for _, it := range items {
			ks = append(ks, it.Key.IntVal)
			vs = append(vs, it.Val)
		}
	}
	return ks, vs
}

func ordBulkTotalNodes(n int) int {
	total := 0
	rem := n
	for rem > ordMaxItems {
		k := (rem + ordMaxItems + 1) / (ordMaxItems + 1)
		total += k
		rem = k - 1
	}
	return total + 1
}

func ordIntBulkLoad(keys []int64, vals []Value) *OrdMap {
	n := len(keys)
	if n == 0 {
		return &ordMapEmptyInstance
	}
	if n <= ordMaxItems {
		root := &ordIntNode{n: uint8(n), leaf: true}
		copy(root.keys[:n], keys)
		if vals != nil {
			copy(root.vals[:n], vals)
		}
		return &OrdMap{intRoot: root, size: n, setOnly: vals == nil}
	}
	// Allocate all B-tree nodes from a single contiguous cache-friendly slab.
	slab := make([]ordIntNode, ordBulkTotalNodes(n))
	slabPos := 0
	// Partition n sorted items into k leaves (5 <= leafLen <= 11) + (k-1) separators.
	k := (n + ordMaxItems + 1) / (ordMaxItems + 1)
	totalLeaf := n - (k - 1)
	base := totalLeaf / k
	rem := totalLeaf % k
	nodes := make([]*ordIntNode, k)
	sepKeys := make([]int64, k-1)
	var sepVals []Value
	if vals != nil {
		sepVals = make([]Value, k-1)
	}
	pos := 0
	for i := 0; i < k; i++ {
		sz := base
		if i < rem {
			sz++
		}
		leaf := &slab[slabPos]
		slabPos++
		leaf.n = uint8(sz)
		leaf.leaf = true
		copy(leaf.keys[:sz], keys[pos:pos+sz])
		if vals != nil {
			copy(leaf.vals[:sz], vals[pos:pos+sz])
		}
		nodes[i] = leaf
		pos += sz
		if i < k-1 {
			sepKeys[i] = keys[pos]
			if vals != nil {
				sepVals[i] = vals[pos]
			}
			pos++
		}
	}
	for len(sepKeys) > ordMaxItems {
		m := len(sepKeys)
		p := (m + ordMaxItems + 1) / (ordMaxItems + 1)
		totalKeys := m - (p - 1)
		pBase := totalKeys / p
		pRem := totalKeys % p
		nextNodes := make([]*ordIntNode, p)
		nextSepKeys := make([]int64, p-1)
		var nextSepVals []Value
		if vals != nil {
			nextSepVals = make([]Value, p-1)
		}
		kPos := 0
		cPos := 0
		for i := 0; i < p; i++ {
			sz := pBase
			if i < pRem {
				sz++
			}
			parent := &slab[slabPos]
			slabPos++
			parent.n = uint8(sz)
			copy(parent.keys[:sz], sepKeys[kPos:kPos+sz])
			if vals != nil {
				copy(parent.vals[:sz], sepVals[kPos:kPos+sz])
			}
			copy(parent.children[:sz+1], nodes[cPos:cPos+sz+1])
			nextNodes[i] = parent
			kPos += sz
			cPos += sz + 1
			if i < p-1 {
				nextSepKeys[i] = sepKeys[kPos]
				if vals != nil {
					nextSepVals[i] = sepVals[kPos]
				}
				kPos++
			}
		}
		nodes = nextNodes
		sepKeys = nextSepKeys
		sepVals = nextSepVals
	}
	root := &slab[slabPos]
	root.n = uint8(len(sepKeys))
	copy(root.keys[:len(sepKeys)], sepKeys)
	if vals != nil {
		copy(root.vals[:len(sepVals)], sepVals)
	}
	copy(root.children[:len(nodes)], nodes)
	return &OrdMap{intRoot: root, size: n, setOnly: vals == nil}
}

func ordValBulkLoad(items []OrdMapItem) *OrdMap {
	n := len(items)
	if n == 0 {
		return &ordMapEmptyInstance
	}
	if n <= ordMaxItems {
		root := &ordValNode{n: uint8(n), leaf: true}
		copy(root.items[:n], items)
		return &OrdMap{valRoot: root, size: n}
	}
	slab := make([]ordValNode, ordBulkTotalNodes(n))
	slabPos := 0
	k := (n + ordMaxItems + 1) / (ordMaxItems + 1)
	totalLeaf := n - (k - 1)
	base := totalLeaf / k
	rem := totalLeaf % k
	nodes := make([]*ordValNode, k)
	seps := make([]OrdMapItem, k-1)
	pos := 0
	for i := 0; i < k; i++ {
		sz := base
		if i < rem {
			sz++
		}
		leaf := &slab[slabPos]
		slabPos++
		leaf.n = uint8(sz)
		leaf.leaf = true
		copy(leaf.items[:sz], items[pos:pos+sz])
		nodes[i] = leaf
		pos += sz
		if i < k-1 {
			seps[i] = items[pos]
			pos++
		}
	}
	for len(seps) > ordMaxItems {
		m := len(seps)
		p := (m + ordMaxItems + 1) / (ordMaxItems + 1)
		totalKeys := m - (p - 1)
		pBase := totalKeys / p
		pRem := totalKeys % p
		nextNodes := make([]*ordValNode, p)
		nextSeps := make([]OrdMapItem, p-1)
		kPos := 0
		cPos := 0
		for i := 0; i < p; i++ {
			sz := pBase
			if i < pRem {
				sz++
			}
			parent := &slab[slabPos]
			slabPos++
			parent.n = uint8(sz)
			copy(parent.items[:sz], seps[kPos:kPos+sz])
			copy(parent.children[:sz+1], nodes[cPos:cPos+sz+1])
			nextNodes[i] = parent
			kPos += sz
			cPos += sz + 1
			if i < p-1 {
				nextSeps[i] = seps[kPos]
				kPos++
			}
		}
		nodes = nextNodes
		seps = nextSeps
	}
	root := &slab[slabPos]
	root.n = uint8(len(seps))
	copy(root.items[:len(seps)], seps)
	copy(root.children[:len(nodes)], nodes)
	return &OrdMap{valRoot: root, size: n}
}

func OrdMapMemberInt(k int64, m Value) bool {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedOA != nil {
			return om.typedOA.memberInt(k)
		}
	}
	_, ok := OrdMapLookupInt(k, m)
	return ok
}

func (m *ordStrOAMap) lookupKey(k string) (string, bool) {
	entries := m.entries
	if m.slots == nil {
		for i := range entries {
			if entries[i].hash != 0 && entries[i].key == k {
				return entries[i].key, true
			}
		}
		return "", false
	}
	n := len(k)
	if n >= 4 && n <= 8 {
		kb := unsafe.Slice(unsafe.StringData(k), n)
		h := ordStrHash32_4to8(kb)
		htag := uint64(h) << 32
		slots := m.slots
		mask := m.mask
		idx := h & mask
		for {
			sl := slots[idx]
			if sl == 0 {
				return "", false
			}
			if (sl & 0xffffffff00000000) == htag {
				ek := entries[uint32(sl)-1].key
				if ordStrEq4to8(ek, kb) {
					return ek, true
				}
			}
			idx = (idx + 1) & mask
		}
	}
	h := ordStrHash32(k)
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			return "", false
		}
		if (sl & 0xffffffff00000000) == htag {
			ek := entries[uint32(sl)-1].key
			if ek == k {
				return ek, true
			}
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrOAMap) has(k string) bool {
	entries := m.entries
	if m.slots == nil {
		for i := range entries {
			if entries[i].hash != 0 && entries[i].key == k {
				return true
			}
		}
		return false
	}
	n := len(k)
	if n >= 4 && n <= 8 {
		kb := unsafe.Slice(unsafe.StringData(k), n)
		h := ordStrHash32_4to8(kb)
		htag := uint64(h) << 32
		slots := m.slots
		mask := m.mask
		idx := h & mask
		for {
			sl := slots[idx]
			if sl == 0 {
				return false
			}
			if (sl & 0xffffffff00000000) == htag {
				if ordStrEq4to8(entries[uint32(sl)-1].key, kb) {
					return true
				}
			}
			idx = (idx + 1) & mask
		}
	}
	h := ordStrHash32(k)
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			return false
		}
		if (sl & 0xffffffff00000000) == htag {
			if entries[uint32(sl)-1].key == k {
				return true
			}
		}
		idx = (idx + 1) & mask
	}
}

func OrdMapMemberStr(k string, m Value) bool {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.strOA != nil {
			return om.strOA.has(k)
		}
		if om.typedOA != nil {
			return om.typedOA.memberStr(k)
		}
	}
	_, ok := OrdMapLookupStr(k, m)
	return ok
}

func OrdMapMemberStr2Key(a, b string, m Value) (string, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if oa := om.strOA; oa != nil {
			la, lb := len(a), len(b)
			n := la + lb
			if n >= 4 && n <= 8 && oa.slots != nil {
				var buf [8]byte
				p := 0
				for i := 0; i < la; i++ {
					buf[p] = a[i]
					p++
				}
				for i := 0; i < lb; i++ {
					buf[p] = b[i]
					p++
				}
				bs := buf[:n]
				h := ordStrHash32_4to8(bs)
				htag := uint64(h) << 32
				slots := oa.slots
				mask := oa.mask
				entries := oa.entries
				idx := h & mask
				for {
					sl := slots[idx]
					if sl == 0 {
						return "", false
					}
					if (sl & 0xffffffff00000000) == htag {
						k := entries[uint32(sl)-1].key
						if ordStrEq4to8(k, bs) {
							return k, true
						}
					}
					idx = (idx + 1) & mask
				}
			}
			if n <= 64 {
				if n == 0 {
					return oa.lookupKey("")
				}
				var buf [64]byte
				p := copy(buf[:], a)
				copy(buf[p:], b)
				return oa.lookupKey(unsafe.String(&buf[0], n))
			}
		}
	}
	return ordMapMemberStr2KeySlow(a, b, m)
}

//go:noinline
func ordMapMemberStr2KeySlow(a, b string, m Value) (string, bool) {
	om := AsOrdMap(m)
	if om.size == 0 {
		return "", false
	}
	s := ConcatString(a, b)
	if OrdMapMemberStr(s, m) {
		return s, true
	}
	return "", false
}

func OrdMapMemberStr3Key(a, b, c string, m Value) (string, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if oa := om.strOA; oa != nil {
			la, lb, lc := len(a), len(b), len(c)
			n := la + lb + lc
			if n >= 4 && n <= 8 && oa.slots != nil {
				var buf [8]byte
				p := 0
				for i := 0; i < la; i++ {
					buf[p] = a[i]
					p++
				}
				for i := 0; i < lb; i++ {
					buf[p] = b[i]
					p++
				}
				for i := 0; i < lc; i++ {
					buf[p] = c[i]
					p++
				}
				bs := buf[:n]
				h := ordStrHash32_4to8(bs)
				htag := uint64(h) << 32
				slots := oa.slots
				mask := oa.mask
				entries := oa.entries
				idx := h & mask
				for {
					sl := slots[idx]
					if sl == 0 {
						return "", false
					}
					if (sl & 0xffffffff00000000) == htag {
						k := entries[uint32(sl)-1].key
						if ordStrEq4to8(k, bs) {
							return k, true
						}
					}
					idx = (idx + 1) & mask
				}
			}
			if n <= 64 {
				if n == 0 {
					return oa.lookupKey("")
				}
				var buf [64]byte
				p := copy(buf[:], a)
				p += copy(buf[p:], b)
				copy(buf[p:], c)
				return oa.lookupKey(unsafe.String(&buf[0], n))
			}
		}
	}
	return ordMapMemberStr3KeySlow(a, b, c, m)
}

//go:noinline
func ordMapMemberStr3KeySlow(a, b, c string, m Value) (string, bool) {
	om := AsOrdMap(m)
	if om.size == 0 {
		return "", false
	}
	s := ConcatString3(a, b, c)
	if OrdMapMemberStr(s, m) {
		return s, true
	}
	return "", false
}

func OrdMapMemberNum(k float64, m Value) bool {
	_, ok := OrdMapLookupNum(k, m)
	return ok
}

func OrdMapFromIntArraySet(xs []int64) Value {
	n := len(xs)
	if n == 0 {
		return OrdMapEmptyVal
	}
	minV, maxV := xs[0], xs[0]
	for i := 1; i < n; i++ {
		v := xs[i]
		if v < minV {
			minV = v
		} else if v > maxV {
			maxV = v
		}
	}
	if minV > math.MinInt64+64 && maxV < math.MaxInt64-64 {
		base := minV &^ 63
		span := uint64(maxV) - uint64(base)
		if span <= 16384 && span <= uint64(n)*8+128 {
			words := make([]uint64, int(span>>6)+1)
			for _, x := range xs {
				off := uint64(x) - uint64(base)
				words[off>>6] |= uint64(1) << (off & 63)
			}
			cnt := 0
			for _, w := range words {
				cnt += bits.OnesCount64(w)
			}
			return OrdMapVal(&OrdMap{
				intFlat: &ordIntFlat{bits: words, base: base},
				size:    cnt,
				setOnly: true,
			})
		}
	}
	sorted := make([]int64, n)
	copy(sorted, xs)
	slices.Sort(sorted)
	w := 1
	for i := 1; i < n; i++ {
		if sorted[i] != sorted[w-1] {
			sorted[w] = sorted[i]
			w++
		}
	}
	return OrdMapVal(ordIntFlatFromSorted(sorted[:w], nil))
}

func OrdMapFromStrArraySet(xs []string) Value {
	n := len(xs)
	if n == 0 {
		return OrdMapEmptyVal
	}
	sz := ordPow2Slots(n)
	entries := make([]ordStrEntry, 0, n)
	slots := make([]uint64, sz)
	mask := uint32(sz - 1)
	for _, s := range xs {
		ls := len(s)
		var h uint32
		if ls >= 4 && ls <= 8 {
			kb := unsafe.Slice(unsafe.StringData(s), ls)
			h = ordStrHash32_4to8(kb)
			htag := uint64(h) << 32
			idx := h & mask
			for {
				sl := slots[idx]
				if sl == 0 {
					entries = append(entries, ordStrEntry{hash: h, key: s})
					slots[idx] = htag | uint64(len(entries))
					break
				}
				if (sl&0xffffffff00000000) == htag && ordStrEq4to8(entries[uint32(sl)-1].key, kb) {
					break
				}
				idx = (idx + 1) & mask
			}
			continue
		}
		h = ordStrHash32(s)
		htag := uint64(h) << 32
		idx := h & mask
		for {
			sl := slots[idx]
			if sl == 0 {
				entries = append(entries, ordStrEntry{hash: h, key: s})
				slots[idx] = htag | uint64(len(entries))
				break
			}
			if (sl&0xffffffff00000000) == htag && entries[uint32(sl)-1].key == s {
				break
			}
			idx = (idx + 1) & mask
		}
	}
	oa := &ordStrOAMap{entries: entries, slots: slots, mask: mask, size: len(entries)}
	return OrdMapVal(&OrdMap{strOA: oa, size: oa.size, setOnly: true})
}

func OrdMapUnionInt(aVal, bVal Value) Value {
	a, b := AsOrdMap(aVal), AsOrdMap(bVal)
	if a.size == 0 {
		return bVal
	}
	if b.size == 0 {
		return aVal
	}
	if a.setOnly && b.setOnly {
		if a.intFlat != nil && a.intFlat.bits != nil && b.intFlat != nil && b.intFlat.bits != nil {
			ab, bb := a.intFlat.base, b.intFlat.base
			aw, bw := a.intFlat.bits, b.intFlat.bits
			aEnd := ab + int64(len(aw))<<6
			bEnd := bb + int64(len(bw))<<6
			lo := ab
			if bb < lo {
				lo = bb
			}
			hi := aEnd
			if bEnd > hi {
				hi = bEnd
			}
			totalWords := (uint64(hi) - uint64(lo)) >> 6
			if totalWords <= 258 {
				out := make([]uint64, int(totalWords))
				aOff := int((uint64(ab) - uint64(lo)) >> 6)
				copy(out[aOff:], aw)
				bOff := int((uint64(bb) - uint64(lo)) >> 6)
				for i, w := range bw {
					out[bOff+i] |= w
				}
				cnt := 0
				for _, w := range out {
					cnt += bits.OnesCount64(w)
				}
				return OrdMapVal(&OrdMap{
					intFlat: &ordIntFlat{bits: out, base: lo},
					size:    cnt,
					setOnly: true,
				})
			}
		}
		ka := collectOrdMapIntKeys(a)
		kb := collectOrdMapIntKeys(b)
		rk := make([]int64, 0, len(ka)+len(kb))
		i, j := 0, 0
		for i < len(ka) && j < len(kb) {
			if ka[i] < kb[j] {
				rk = append(rk, ka[i])
				i++
			} else if ka[i] > kb[j] {
				rk = append(rk, kb[j])
				j++
			} else {
				rk = append(rk, ka[i])
				i++
				j++
			}
		}
		rk = append(rk, ka[i:]...)
		rk = append(rk, kb[j:]...)
		return OrdMapVal(ordIntFlatFromSorted(rk, nil))
	}
	ka, va := collectOrdMapInts(a)
	kb, vb := collectOrdMapInts(b)
	rk := make([]int64, 0, len(ka)+len(kb))
	rv := make([]Value, 0, len(ka)+len(kb))
	i, j := 0, 0
	for i < len(ka) && j < len(kb) {
		if ka[i] < kb[j] {
			rk = append(rk, ka[i])
			rv = append(rv, va[i])
			i++
		} else if ka[i] > kb[j] {
			rk = append(rk, kb[j])
			rv = append(rv, vb[j])
			j++
		} else {
			rk = append(rk, ka[i])
			rv = append(rv, va[i])
			i++
			j++
		}
	}
	rk = append(rk, ka[i:]...)
	rv = append(rv, va[i:]...)
	rk = append(rk, kb[j:]...)
	rv = append(rv, vb[j:]...)
	return OrdMapVal(ordIntFlatFromSorted(rk, rv))
}

func OrdMapUnionWithInt(aVal, bVal Value, combine func(Value, Value) Value) Value {
	a, b := AsOrdMap(aVal), AsOrdMap(bVal)
	if a.size == 0 {
		return bVal
	}
	if b.size == 0 {
		return aVal
	}
	ka, va := collectOrdMapInts(a)
	kb, vb := collectOrdMapInts(b)
	rk := make([]int64, 0, len(ka)+len(kb))
	rv := make([]Value, 0, len(ka)+len(kb))
	i, j := 0, 0
	for i < len(ka) && j < len(kb) {
		if ka[i] < kb[j] {
			rk = append(rk, ka[i])
			rv = append(rv, va[i])
			i++
		} else if ka[i] > kb[j] {
			rk = append(rk, kb[j])
			rv = append(rv, vb[j])
			j++
		} else {
			rk = append(rk, ka[i])
			rv = append(rv, combine(va[i], vb[j]))
			i++
			j++
		}
	}
	rk = append(rk, ka[i:]...)
	rv = append(rv, va[i:]...)
	rk = append(rk, kb[j:]...)
	rv = append(rv, vb[j:]...)
	return OrdMapVal(ordIntFlatFromSorted(rk, rv))
}

func OrdMapIntersectionInt(aVal, bVal Value) Value {
	a, b := AsOrdMap(aVal), AsOrdMap(bVal)
	if a.size == 0 || b.size == 0 {
		return OrdMapEmptyVal
	}
	if a.setOnly && b.setOnly {
		if a.intFlat != nil && a.intFlat.bits != nil && b.intFlat != nil && b.intFlat.bits != nil {
			ab, bb := a.intFlat.base, b.intFlat.base
			aw, bw := a.intFlat.bits, b.intFlat.bits
			aEnd := ab + int64(len(aw))<<6
			bEnd := bb + int64(len(bw))<<6
			lo := ab
			if bb > lo {
				lo = bb
			}
			hi := aEnd
			if bEnd < hi {
				hi = bEnd
			}
			if lo >= hi {
				return OrdMapEmptyVal
			}
			nWords := int((uint64(hi) - uint64(lo)) >> 6)
			aOff := int((uint64(lo) - uint64(ab)) >> 6)
			bOff := int((uint64(lo) - uint64(bb)) >> 6)
			out := make([]uint64, nWords)
			cnt := 0
			for i := 0; i < nWords; i++ {
				w := aw[aOff+i] & bw[bOff+i]
				out[i] = w
				cnt += bits.OnesCount64(w)
			}
			if cnt == 0 {
				return OrdMapEmptyVal
			}
			return OrdMapVal(&OrdMap{
				intFlat: &ordIntFlat{bits: out, base: lo},
				size:    cnt,
				setOnly: true,
			})
		}
		ka := collectOrdMapIntKeys(a)
		kb := collectOrdMapIntKeys(b)
		capHint := len(ka)
		if len(kb) < capHint {
			capHint = len(kb)
		}
		rk := make([]int64, 0, capHint)
		i, j := 0, 0
		for i < len(ka) && j < len(kb) {
			if ka[i] < kb[j] {
				i++
			} else if ka[i] > kb[j] {
				j++
			} else {
				rk = append(rk, ka[i])
				i++
				j++
			}
		}
		return OrdMapVal(ordIntFlatFromSorted(rk, nil))
	}
	ka, va := collectOrdMapInts(a)
	kb, _ := collectOrdMapInts(b)
	capHint := len(ka)
	if len(kb) < capHint {
		capHint = len(kb)
	}
	rk := make([]int64, 0, capHint)
	rv := make([]Value, 0, capHint)
	i, j := 0, 0
	for i < len(ka) && j < len(kb) {
		if ka[i] < kb[j] {
			i++
		} else if ka[i] > kb[j] {
			j++
		} else {
			rk = append(rk, ka[i])
			rv = append(rv, va[i])
			i++
			j++
		}
	}
	return OrdMapVal(ordIntFlatFromSorted(rk, rv))
}

func OrdMapIntersectionWithInt(aVal, bVal Value, combine func(Value, Value) Value) Value {
	a, b := AsOrdMap(aVal), AsOrdMap(bVal)
	if a.size == 0 || b.size == 0 {
		return OrdMapEmptyVal
	}
	ka, va := collectOrdMapInts(a)
	kb, vb := collectOrdMapInts(b)
	capHint := len(ka)
	if len(kb) < capHint {
		capHint = len(kb)
	}
	rk := make([]int64, 0, capHint)
	rv := make([]Value, 0, capHint)
	i, j := 0, 0
	for i < len(ka) && j < len(kb) {
		if ka[i] < kb[j] {
			i++
		} else if ka[i] > kb[j] {
			j++
		} else {
			rk = append(rk, ka[i])
			rv = append(rv, combine(va[i], vb[j]))
			i++
			j++
		}
	}
	return OrdMapVal(ordIntFlatFromSorted(rk, rv))
}

func OrdMapDifferenceInt(aVal, bVal Value) Value {
	a, b := AsOrdMap(aVal), AsOrdMap(bVal)
	if a.size == 0 || b.size == 0 {
		return aVal
	}
	if a.setOnly && b.setOnly {
		if a.intFlat != nil && a.intFlat.bits != nil && b.intFlat != nil && b.intFlat.bits != nil {
			ab, bb := a.intFlat.base, b.intFlat.base
			aw, bw := a.intFlat.bits, b.intFlat.bits
			aEnd := ab + int64(len(aw))<<6
			bEnd := bb + int64(len(bw))<<6
			out := make([]uint64, len(aw))
			copy(out, aw)
			lo := ab
			if bb > lo {
				lo = bb
			}
			hi := aEnd
			if bEnd < hi {
				hi = bEnd
			}
			if lo < hi {
				nWords := int((uint64(hi) - uint64(lo)) >> 6)
				aOff := int((uint64(lo) - uint64(ab)) >> 6)
				bOff := int((uint64(lo) - uint64(bb)) >> 6)
				for i := 0; i < nWords; i++ {
					out[aOff+i] &^= bw[bOff+i]
				}
			}
			cnt := 0
			for _, w := range out {
				cnt += bits.OnesCount64(w)
			}
			if cnt == 0 {
				return OrdMapEmptyVal
			}
			return OrdMapVal(&OrdMap{
				intFlat: &ordIntFlat{bits: out, base: ab},
				size:    cnt,
				setOnly: true,
			})
		}
		ka := collectOrdMapIntKeys(a)
		kb := collectOrdMapIntKeys(b)
		rk := make([]int64, 0, len(ka))
		i, j := 0, 0
		for i < len(ka) && j < len(kb) {
			if ka[i] < kb[j] {
				rk = append(rk, ka[i])
				i++
			} else if ka[i] > kb[j] {
				j++
			} else {
				i++
				j++
			}
		}
		rk = append(rk, ka[i:]...)
		return OrdMapVal(ordIntFlatFromSorted(rk, nil))
	}
	ka, va := collectOrdMapInts(a)
	kb, _ := collectOrdMapInts(b)
	rk := make([]int64, 0, len(ka))
	rv := make([]Value, 0, len(ka))
	i, j := 0, 0
	for i < len(ka) && j < len(kb) {
		if ka[i] < kb[j] {
			rk = append(rk, ka[i])
			rv = append(rv, va[i])
			i++
		} else if ka[i] > kb[j] {
			j++
		} else {
			i++
			j++
		}
	}
	rk = append(rk, ka[i:]...)
	rv = append(rv, va[i:]...)
	return OrdMapVal(ordIntFlatFromSorted(rk, rv))
}

func ordValRootInsertOrdMapStr(root *ordValNode, size int, src *OrdMap, combine func(Value, Value) Value, swapCombine, replaceOnFound bool, tx uint64) (*ordValNode, int) {
	if src.strOA != nil {
		entries := src.strOA.entries
		for i := range entries {
			if entries[i].hash != 0 {
				k := entries[i].key
				root, size = ordValRootInsertWithStr(root, size, k, Str(k), entries[i].val, combine, swapCombine, replaceOnFound, tx)
			}
		}
		return root, size
	}
	if src.valRoot != nil {
		visitOrdValNode(src.valRoot, func(it OrdMapItem) {
			root, size = ordValRootInsertWithStr(root, size, it.Key.StrVal(), it.Key, it.Val, combine, swapCombine, replaceOnFound, tx)
		})
	}
	return root, size
}

func OrdMapUnionStr(aVal, bVal Value) Value {
	a, b := AsOrdMap(aVal), AsOrdMap(bVal)
	if a.size == 0 {
		return bVal
	}
	if b.size == 0 {
		return aVal
	}
	// Asymmetric fast path: insert the smaller map into a persistent B-tree
	// so repeated folds of tiny maps into a growing map stay O(K log N) instead
	// of copying the entire open-addressing table (O(N^2)).
	if (b.size <= 4 || b.size*4 <= a.size) && (a.valRoot != nil || (a.strOA != nil && a.size >= 32)) {
		root := a.valRoot
		if root == nil {
			root = a.materializeValRoot()
		}
		tx := nextOrdMapTx()
		newRoot, size := ordValRootInsertOrdMapStr(root, a.size, b, nil, false, false, tx)
		if a.valRoot != nil && newRoot == a.valRoot && size == a.size {
			return aVal
		}
		return OrdMapVal(&OrdMap{valRoot: newRoot, size: size, setOnly: a.setOnly && b.setOnly})
	}
	if (a.size <= 4 || a.size*4 <= b.size) && (b.valRoot != nil || (b.strOA != nil && b.size >= 32)) {
		root := b.valRoot
		if root == nil {
			root = b.materializeValRoot()
		}
		tx := nextOrdMapTx()
		newRoot, size := ordValRootInsertOrdMapStr(root, b.size, a, nil, false, true, tx)
		return OrdMapVal(&OrdMap{valRoot: newRoot, size: size, setOnly: a.setOnly && b.setOnly})
	}
	if a.strOA != nil && b.strOA != nil && b.strOA.slots != nil {
		out := newOrdStrOAMap(a.size + b.size)
		ae := a.strOA.entries
		if a.strOA.size == len(ae) {
			out.entries = append(out.entries, ae...)
			out.size = a.strOA.size
			for i := range out.entries {
				h := out.entries[i].hash
				idx := h & out.mask
				for out.slots[idx] != 0 {
					idx = (idx + 1) & out.mask
				}
				out.slots[idx] = uint64(h)<<32 | uint64(i+1)
			}
		} else {
			for i := range ae {
				if h := ae[i].hash; h != 0 {
					out.putRaw(ae[i].key, ae[i].val, h)
				}
			}
		}
		be := b.strOA.entries
		for i := range be {
			if h := be[i].hash; h != 0 {
				out.putCombine(be[i].key, be[i].val, h, nil, false)
			}
		}
		return OrdMapVal(&OrdMap{strOA: out, size: out.size, setOnly: a.setOnly && b.setOnly})
	}
	ia, ib := collectOrdMapItems(a), collectOrdMapItems(b)
	out := make([]OrdMapItem, 0, len(ia)+len(ib))
	i, j := 0, 0
	for i < len(ia) && j < len(ib) {
		sa, sb := ia[i].Key.StrVal(), ib[j].Key.StrVal()
		if sa < sb {
			out = append(out, ia[i])
			i++
		} else if sa > sb {
			out = append(out, ib[j])
			j++
		} else {
			out = append(out, ia[i])
			i++
			j++
		}
	}
	out = append(out, ia[i:]...)
	out = append(out, ib[j:]...)
	return OrdMapVal(ordValBulkLoad(out))
}

func OrdMapUnionWithStr(aVal, bVal Value, combine func(Value, Value) Value) Value {
	a, b := AsOrdMap(aVal), AsOrdMap(bVal)
	if a.size == 0 {
		return bVal
	}
	if b.size == 0 {
		return aVal
	}
	if (b.size <= 4 || b.size*4 <= a.size) && (a.valRoot != nil || (a.strOA != nil && a.size >= 32)) {
		root := a.valRoot
		if root == nil {
			root = a.materializeValRoot()
		}
		tx := nextOrdMapTx()
		newRoot, size := ordValRootInsertOrdMapStr(root, a.size, b, combine, false, true, tx)
		return OrdMapVal(&OrdMap{valRoot: newRoot, size: size})
	}
	if (a.size <= 4 || a.size*4 <= b.size) && (b.valRoot != nil || (b.strOA != nil && b.size >= 32)) {
		root := b.valRoot
		if root == nil {
			root = b.materializeValRoot()
		}
		tx := nextOrdMapTx()
		newRoot, size := ordValRootInsertOrdMapStr(root, b.size, a, combine, true, true, tx)
		return OrdMapVal(&OrdMap{valRoot: newRoot, size: size})
	}
	if a.strOA != nil && b.strOA != nil && b.strOA.slots != nil {
		out := newOrdStrOAMap(a.size + b.size)
		ae := a.strOA.entries
		if a.strOA.size == len(ae) {
			out.entries = append(out.entries, ae...)
			out.size = a.strOA.size
			for i := range out.entries {
				h := out.entries[i].hash
				idx := h & out.mask
				for out.slots[idx] != 0 {
					idx = (idx + 1) & out.mask
				}
				out.slots[idx] = uint64(h)<<32 | uint64(i+1)
			}
		} else {
			for i := range ae {
				if h := ae[i].hash; h != 0 {
					out.putRaw(ae[i].key, ae[i].val, h)
				}
			}
		}
		be := b.strOA.entries
		for i := range be {
			if h := be[i].hash; h != 0 {
				out.putCombine(be[i].key, be[i].val, h, combine, false)
			}
		}
		return OrdMapVal(&OrdMap{strOA: out, size: out.size})
	}
	ia, ib := collectOrdMapItems(a), collectOrdMapItems(b)
	out := make([]OrdMapItem, 0, len(ia)+len(ib))
	i, j := 0, 0
	for i < len(ia) && j < len(ib) {
		sa, sb := ia[i].Key.StrVal(), ib[j].Key.StrVal()
		if sa < sb {
			out = append(out, ia[i])
			i++
		} else if sa > sb {
			out = append(out, ib[j])
			j++
		} else {
			out = append(out, OrdMapItem{Key: ia[i].Key, Val: combine(ia[i].Val, ib[j].Val)})
			i++
			j++
		}
	}
	out = append(out, ia[i:]...)
	out = append(out, ib[j:]...)
	return OrdMapVal(ordValBulkLoad(out))
}

func OrdMapIntersectionStr(aVal, bVal Value) Value {
	a, b := AsOrdMap(aVal), AsOrdMap(bVal)
	if a.size == 0 || b.size == 0 {
		return OrdMapEmptyVal
	}
	if a.strOA != nil && b.strOA != nil && b.strOA.slots != nil {
		capHint := min(a.size, b.size)
		fe := make([]ordStrEntry, 0, capHint)
		ao, bo := a.strOA, b.strOA
		for i := range ao.entries {
			h := ao.entries[i].hash
			if h == 0 {
				continue
			}
			k := ao.entries[i].key
			htag := uint64(h) << 32
			idx := h & bo.mask
			for {
				sl := bo.slots[idx]
				if sl == 0 {
					break
				}
				if (sl&0xffffffff00000000) == htag && bo.entries[uint32(sl)-1].key == k {
					fe = append(fe, ao.entries[i])
					break
				}
				idx = (idx + 1) & bo.mask
			}
		}
		if len(fe) == 0 {
			return OrdMapEmptyVal
		}
		return OrdMapVal(&OrdMap{
			strOA:   ordStrBuildFromEntries(fe),
			size:    len(fe),
			setOnly: a.setOnly && b.setOnly,
		})
	}
	ia, ib := collectOrdMapItems(a), collectOrdMapItems(b)
	out := make([]OrdMapItem, 0, min(len(ia), len(ib)))
	i, j := 0, 0
	for i < len(ia) && j < len(ib) {
		sa, sb := ia[i].Key.StrVal(), ib[j].Key.StrVal()
		if sa < sb {
			i++
		} else if sa > sb {
			j++
		} else {
			out = append(out, ia[i])
			i++
			j++
		}
	}
	return OrdMapVal(ordValBulkLoad(out))
}

func OrdMapIntersectionWithStr(aVal, bVal Value, combine func(Value, Value) Value) Value {
	a, b := AsOrdMap(aVal), AsOrdMap(bVal)
	if a.size == 0 || b.size == 0 {
		return OrdMapEmptyVal
	}
	if a.strOA != nil && b.strOA != nil && b.strOA.slots != nil {
		capHint := min(a.size, b.size)
		fe := make([]ordStrEntry, 0, capHint)
		ao, bo := a.strOA, b.strOA
		for i := range ao.entries {
			h := ao.entries[i].hash
			if h == 0 {
				continue
			}
			k := ao.entries[i].key
			htag := uint64(h) << 32
			idx := h & bo.mask
			for {
				sl := bo.slots[idx]
				if sl == 0 {
					break
				}
				if (sl & 0xffffffff00000000) == htag {
					ei := uint32(sl) - 1
					if bo.entries[ei].key == k {
						fe = append(fe, ordStrEntry{hash: h, key: k, val: combine(ao.entries[i].val, bo.entries[ei].val)})
						break
					}
				}
				idx = (idx + 1) & bo.mask
			}
		}
		if len(fe) == 0 {
			return OrdMapEmptyVal
		}
		return OrdMapVal(&OrdMap{
			strOA: ordStrBuildFromEntries(fe),
			size:  len(fe),
		})
	}
	ia, ib := collectOrdMapItems(a), collectOrdMapItems(b)
	out := make([]OrdMapItem, 0, min(len(ia), len(ib)))
	i, j := 0, 0
	for i < len(ia) && j < len(ib) {
		sa, sb := ia[i].Key.StrVal(), ib[j].Key.StrVal()
		if sa < sb {
			i++
		} else if sa > sb {
			j++
		} else {
			out = append(out, OrdMapItem{Key: ia[i].Key, Val: combine(ia[i].Val, ib[j].Val)})
			i++
			j++
		}
	}
	return OrdMapVal(ordValBulkLoad(out))
}

func OrdMapDifferenceStr(aVal, bVal Value) Value {
	a, b := AsOrdMap(aVal), AsOrdMap(bVal)
	if a.size == 0 || b.size == 0 {
		return aVal
	}
	if a.strOA != nil && b.strOA != nil && b.strOA.slots != nil {
		fe := make([]ordStrEntry, 0, a.size)
		ao, bo := a.strOA, b.strOA
		for i := range ao.entries {
			h := ao.entries[i].hash
			if h == 0 {
				continue
			}
			k := ao.entries[i].key
			htag := uint64(h) << 32
			found := false
			idx := h & bo.mask
			for {
				sl := bo.slots[idx]
				if sl == 0 {
					break
				}
				if (sl&0xffffffff00000000) == htag && bo.entries[uint32(sl)-1].key == k {
					found = true
					break
				}
				idx = (idx + 1) & bo.mask
			}
			if !found {
				fe = append(fe, ao.entries[i])
			}
		}
		if len(fe) == 0 {
			return OrdMapEmptyVal
		}
		return OrdMapVal(&OrdMap{
			strOA:   ordStrBuildFromEntries(fe),
			size:    len(fe),
			setOnly: a.setOnly,
		})
	}
	ia, ib := collectOrdMapItems(a), collectOrdMapItems(b)
	out := make([]OrdMapItem, 0, len(ia))
	i, j := 0, 0
	for i < len(ia) && j < len(ib) {
		sa, sb := ia[i].Key.StrVal(), ib[j].Key.StrVal()
		if sa < sb {
			out = append(out, ia[i])
			i++
		} else if sa > sb {
			j++
		} else {
			i++
			j++
		}
	}
	out = append(out, ia[i:]...)
	return OrdMapVal(ordValBulkLoad(out))
}

func OrdMapFilterWithKeyStr(m Value, pred func(string, Value) bool) Value {
	om := AsOrdMap(m)
	if om.size == 0 {
		return OrdMapEmptyVal
	}
	if om.strOA != nil {
		oa := om.strOA
		fe := make([]ordStrEntry, 0, oa.size)
		for i := range oa.entries {
			if oa.entries[i].hash == 0 {
				continue
			}
			if pred(oa.entries[i].key, oa.entries[i].val) {
				fe = append(fe, oa.entries[i])
			}
		}
		if len(fe) == 0 {
			return OrdMapEmptyVal
		}
		return OrdMapVal(&OrdMap{
			strOA:   ordStrBuildFromEntries(fe),
			size:    len(fe),
			setOnly: om.setOnly,
		})
	}
	items := collectOrdMapItems(om)
	out := make([]OrdMapItem, 0, len(items))
	for _, it := range items {
		if pred(it.Key.StrVal(), it.Val) {
			out = append(out, it)
		}
	}
	return OrdMapVal(ordValBulkLoad(out))
}

func OrdMapFilterWithKey(m Value, pred func(Value, Value) bool) Value {
	om := AsOrdMap(m)
	if om.size == 0 {
		return OrdMapEmptyVal
	}
	if om.strOA != nil {
		oa := om.strOA
		fe := make([]ordStrEntry, 0, oa.size)
		for i := range oa.entries {
			if oa.entries[i].hash == 0 {
				continue
			}
			if pred(Str(oa.entries[i].key), oa.entries[i].val) {
				fe = append(fe, oa.entries[i])
			}
		}
		if len(fe) == 0 {
			return OrdMapEmptyVal
		}
		return OrdMapVal(&OrdMap{
			strOA:   ordStrBuildFromEntries(fe),
			size:    len(fe),
			setOnly: om.setOnly,
		})
	}
	if om.tupleIS != nil {
		oa := om.tupleIS
		fh := make([]uint32, 0, oa.size)
		f0 := make([]int64, 0, oa.size)
		f1 := make([]string, 0, oa.size)
		fk := make([]Value, 0, oa.size)
		fv := make([]Value, 0, oa.size)
		for i, h := range oa.hashes {
			if h == 0 {
				continue
			}
			if pred(oa.origKeys[i], oa.vals[i]) {
				fh = append(fh, h)
				f0 = append(f0, oa.k0s[i])
				f1 = append(f1, oa.k1s[i])
				fk = append(fk, oa.origKeys[i])
				fv = append(fv, oa.vals[i])
			}
		}
		if len(fh) == 0 {
			return OrdMapEmptyVal
		}
		sz := ordPow2Slots(len(fh))
		slots := make([]uint32, sz)
		mask := uint32(sz - 1)
		for i, h := range fh {
			idx := h & mask
			for slots[idx] != 0 {
				idx = (idx + 1) & mask
			}
			slots[idx] = uint32(i + 1)
		}
		return OrdMapVal(&OrdMap{
			tupleIS: &ordTupleISOAMap{hashes: fh, k0s: f0, k1s: f1, origKeys: fk, vals: fv, slots: slots, mask: mask, size: len(fh)},
			size:    len(fh),
		})
	}
	if om.intFlat != nil || om.intRoot != nil || om.intOA != nil {
		ks, vs := collectOrdMapInts(om)
		rk := make([]int64, 0, len(ks))
		rv := make([]Value, 0, len(ks))
		for i := range ks {
			if pred(Int(ks[i]), vs[i]) {
				rk = append(rk, ks[i])
				rv = append(rv, vs[i])
			}
		}
		return OrdMapVal(ordIntFlatFromSorted(rk, rv))
	}
	items := collectOrdMapItems(om)
	out := make([]OrdMapItem, 0, len(items))
	for _, it := range items {
		if pred(it.Key, it.Val) {
			out = append(out, it)
		}
	}
	return OrdMapVal(ordValBulkLoad(out))
}

func (m *OrdMap) UnionWithCmp(other *OrdMap, cmp func(Value, Value) int, combine func(Value, Value) Value, sameOrdering bool) *OrdMap {
	if m == nil || m.size == 0 {
		if other == nil {
			return &ordMapEmptyInstance
		}
		return other
	}
	if other == nil || other.size == 0 {
		return m
	}
	if sameOrdering {
		if m.valRoot != nil && other.valRoot != nil {
			if other.size <= 4 || other.size*4 <= m.size {
				tx := nextOrdMapTx()
				root, size := m.valRoot, m.size
				visitOrdValNode(other.valRoot, func(it OrdMapItem) {
					root, size = ordValRootInsertWithCmp(root, size, it.Key, it.Val, cmp, combine, false, false, tx)
				})
				return &OrdMap{valRoot: root, size: size}
			}
			if m.size <= 4 || m.size*4 <= other.size {
				tx := nextOrdMapTx()
				root, size := other.valRoot, other.size
				visitOrdValNode(m.valRoot, func(it OrdMapItem) {
					root, size = ordValRootInsertWithCmp(root, size, it.Key, it.Val, cmp, combine, true, true, tx)
				})
				return &OrdMap{valRoot: root, size: size}
			}
		}
		ia, ib := collectOrdMapItems(m), collectOrdMapItems(other)
		out := make([]OrdMapItem, 0, len(ia)+len(ib))
		i, j := 0, 0
		for i < len(ia) && j < len(ib) {
			c := cmp(ia[i].Key, ib[j].Key)
			if c < 0 {
				out = append(out, ia[i])
				i++
			} else if c > 0 {
				out = append(out, ib[j])
				j++
			} else {
				out = append(out, OrdMapItem{Key: ia[i].Key, Val: combine(ia[i].Val, ib[j].Val)})
				i++
				j++
			}
		}
		out = append(out, ia[i:]...)
		out = append(out, ib[j:]...)
		return ordValBulkLoad(out)
	}
	tx := nextOrdMapTx()
	root := m.materializeValRoot()
	size := m.size
	other.FoldlWithKey(Value{}, func(_, k, v Value) Value {
		if existing, ok := root.lookupCmp(k, cmp); ok {
			root, size = ordValRootInsertCmp(root, size, k, combine(existing, v), cmp, false, tx)
		} else {
			root, size = ordValRootInsertCmp(root, size, k, v, cmp, false, tx)
		}
		return Value{}
	})
	return &OrdMap{valRoot: root, size: size}
}

func (m *OrdMap) IntersectionWithCmp(other *OrdMap, cmp func(Value, Value) int, combine func(Value, Value) Value) *OrdMap {
	if m == nil || m.size == 0 || other == nil || other.size == 0 {
		return &ordMapEmptyInstance
	}
	ia, ib := collectOrdMapItems(m), collectOrdMapItems(other)
	out := make([]OrdMapItem, 0, min(len(ia), len(ib)))
	i, j := 0, 0
	for i < len(ia) && j < len(ib) {
		c := cmp(ia[i].Key, ib[j].Key)
		if c < 0 {
			i++
		} else if c > 0 {
			j++
		} else {
			out = append(out, OrdMapItem{Key: ia[i].Key, Val: combine(ia[i].Val, ib[j].Val)})
			i++
			j++
		}
	}
	return ordValBulkLoad(out)
}

func (m *OrdMap) DifferenceCmp(other *OrdMap, cmp func(Value, Value) int) *OrdMap {
	if m == nil || m.size == 0 || other == nil || other.size == 0 {
		return m
	}
	ia, ib := collectOrdMapItems(m), collectOrdMapItems(other)
	out := make([]OrdMapItem, 0, len(ia))
	i, j := 0, 0
	for i < len(ia) && j < len(ib) {
		c := cmp(ia[i].Key, ib[j].Key)
		if c < 0 {
			out = append(out, ia[i])
			i++
		} else if c > 0 {
			j++
		} else {
			i++
			j++
		}
	}
	out = append(out, ia[i:]...)
	return ordValBulkLoad(out)
}

func OrdMapFoldlInt(m Value, z int64, f func(int64, Value) int64) int64 {
	om := AsOrdMap(m)
	if om.size == 0 {
		return z
	}
	if om.intFlat != nil {
		acc := z
		if om.intFlat.bits != nil {
			for i := 0; i < om.size; i++ {
				acc = f(acc, Value{})
			}
			return acc
		}
		if om.intFlat.vals == nil {
			for range om.intFlat.keys {
				acc = f(acc, Value{})
			}
		} else {
			for _, v := range om.intFlat.vals {
				acc = f(acc, v)
			}
		}
		return acc
	}
	if om.intOA != nil {
		acc := z
		slots := om.intOA.slots
		for _, si := range om.intOA.ensureSorted() {
			acc = f(acc, slots[si].val)
		}
		return acc
	}
	if om.tupleIIOA != nil {
		acc := z
		slots := om.tupleIIOA.slots
		for _, si := range om.tupleIIOA.ensureSorted() {
			acc = f(acc, slots[si].val)
		}
		return acc
	}
	if om.strOA != nil {
		acc := z
		entries := om.strOA.entries
		for _, ei := range om.strOA.ensureSorted() {
			acc = f(acc, entries[ei].val)
		}
		return acc
	}
	if om.tupleIS != nil {
		acc := z
		for _, ei := range om.tupleIS.ensureSorted() {
			acc = f(acc, om.tupleIS.vals[ei])
		}
		return acc
	}
	if om.tupleIIRoot != nil {
		return om.tupleIIRoot.foldlInt(z, f)
	}
	if om.intRoot != nil {
		return om.intRoot.foldlInt(z, f)
	}
	return om.valRoot.foldlInt(z, f)
}

func OrdMapFoldlVal(m Value, z Value, f func(Value, Value) Value) Value {
	om := AsOrdMap(m)
	if om.size == 0 {
		return z
	}
	return om.FoldlWithKey(z, func(acc, _, v Value) Value { return f(acc, v) })
}

func OrdMapFoldlWithKeyVal(m Value, z Value, f func(Value, Value, Value) Value) Value {
	return AsOrdMap(m).FoldlWithKey(z, f)
}

func OrdMapFoldlKeysInt(m Value, z int64, f func(int64, Value) int64) int64 {
	om := AsOrdMap(m)
	if om.size == 0 {
		return z
	}
	if om.intFlat != nil {
		acc := z
		if om.intFlat.bits != nil {
			for wi, w := range om.intFlat.bits {
				base := om.intFlat.base + int64(wi<<6)
				for w != 0 {
					tz := bits.TrailingZeros64(w)
					acc = f(acc, Int(base+int64(tz)))
					w &= w - 1
				}
			}
			return acc
		}
		for _, k := range om.intFlat.keys {
			acc = f(acc, Int(k))
		}
		return acc
	}
	if om.intOA != nil {
		acc := z
		slots := om.intOA.slots
		for _, si := range om.intOA.ensureSorted() {
			acc = f(acc, Int(slots[si].key))
		}
		return acc
	}
	if om.tupleIIOA != nil {
		acc := z
		slots := om.tupleIIOA.slots
		for _, si := range om.tupleIIOA.ensureSorted() {
			s := &slots[si]
			acc = f(acc, ordTupleIIKeyVal(s.origKey, ordTupleIIKey{s.k0, s.k1}, om.boxTupleII))
		}
		return acc
	}
	if om.strOA != nil {
		acc := z
		entries := om.strOA.entries
		for _, ei := range om.strOA.ensureSorted() {
			acc = f(acc, Str(entries[ei].key))
		}
		return acc
	}
	if om.tupleIS != nil {
		acc := z
		for _, ei := range om.tupleIS.ensureSorted() {
			acc = f(acc, om.tupleIS.origKeys[ei])
		}
		return acc
	}
	if om.tupleIIRoot != nil {
		return om.tupleIIRoot.foldlKeysInt(z, om.boxTupleII, f)
	}
	if om.intRoot != nil {
		return om.intRoot.foldlKeysInt(z, f)
	}
	return om.valRoot.foldlKeysInt(z, f)
}

func OrdMapFoldlIntKeys(m Value, z int64, f func(int64, int64) int64) int64 {
	om := AsOrdMap(m)
	if om.size == 0 {
		return z
	}
	if om.intFlat != nil {
		acc := z
		if om.intFlat.bits != nil {
			for wi, w := range om.intFlat.bits {
				base := om.intFlat.base + int64(wi<<6)
				for w != 0 {
					tz := bits.TrailingZeros64(w)
					acc = f(acc, base+int64(tz))
					w &= w - 1
				}
			}
			return acc
		}
		for _, k := range om.intFlat.keys {
			acc = f(acc, k)
		}
		return acc
	}
	if om.intOA != nil {
		acc := z
		slots := om.intOA.slots
		for _, si := range om.intOA.ensureSorted() {
			acc = f(acc, slots[si].key)
		}
		return acc
	}
	if om.intRoot != nil {
		return om.intRoot.foldlIntKeysRaw(z, f)
	}
	return om.valRoot.foldlKeysInt(z, func(acc int64, k Value) int64 { return f(acc, k.IntVal) })
}

func OrdMapFoldlKeysVal(m Value, z Value, f func(Value, Value) Value) Value {
	om := AsOrdMap(m)
	if om.size == 0 {
		return z
	}
	return om.FoldlWithKey(z, func(acc, k, _ Value) Value { return f(acc, k) })
}

func OrdMapFoldlWithKeyInt(m Value, z int64, f func(Value, int64, Value) int64) int64 {
	om := AsOrdMap(m)
	if om.size == 0 {
		return z
	}
	if om.intFlat != nil {
		acc := z
		if om.intFlat.bits != nil {
			for wi, w := range om.intFlat.bits {
				base := om.intFlat.base + int64(wi<<6)
				for w != 0 {
					tz := bits.TrailingZeros64(w)
					acc = f(Int(base+int64(tz)), acc, Value{})
					w &= w - 1
				}
			}
			return acc
		}
		if om.intFlat.vals == nil {
			for _, k := range om.intFlat.keys {
				acc = f(Int(k), acc, Value{})
			}
		} else {
			for i, k := range om.intFlat.keys {
				acc = f(Int(k), acc, om.intFlat.vals[i])
			}
		}
		return acc
	}
	if om.intOA != nil {
		acc := z
		slots := om.intOA.slots
		for _, si := range om.intOA.ensureSorted() {
			acc = f(Int(slots[si].key), acc, slots[si].val)
		}
		return acc
	}
	if om.tupleIIOA != nil {
		acc := z
		slots := om.tupleIIOA.slots
		for _, si := range om.tupleIIOA.ensureSorted() {
			s := &slots[si]
			acc = f(ordTupleIIKeyVal(s.origKey, ordTupleIIKey{s.k0, s.k1}, om.boxTupleII), acc, s.val)
		}
		return acc
	}
	if om.strOA != nil {
		acc := z
		entries := om.strOA.entries
		for _, ei := range om.strOA.ensureSorted() {
			acc = f(Str(entries[ei].key), acc, entries[ei].val)
		}
		return acc
	}
	if om.tupleIS != nil {
		acc := z
		for _, ei := range om.tupleIS.ensureSorted() {
			acc = f(om.tupleIS.origKeys[ei], acc, om.tupleIS.vals[ei])
		}
		return acc
	}
	if om.tupleIIRoot != nil {
		return om.tupleIIRoot.foldlWithKeyInt(z, om.boxTupleII, f)
	}
	if om.intRoot != nil {
		return om.intRoot.foldlWithKeyInt(z, f)
	}
	return om.valRoot.foldlWithKeyInt(z, f)
}

func OrdMapFoldlWithKeyStrInt(m Value, z int64, f func(string, int64, Value) int64) int64 {
	om := AsOrdMap(m)
	if om.size == 0 {
		return z
	}
	if om.strOA != nil {
		acc := z
		entries := om.strOA.entries
		for _, ei := range om.strOA.ensureSorted() {
			acc = f(entries[ei].key, acc, entries[ei].val)
		}
		return acc
	}
	if om.valRoot != nil {
		return om.valRoot.foldlWithKeyInt(z, func(k Value, acc int64, v Value) int64 {
			return f(k.StrVal(), acc, v)
		})
	}
	return z
}

func OrdMapFoldlWithKeyTupleIntStrInt(m Value, z int64, extract func(Value) (int64, string), f func(int64, string, int64, Value) int64) int64 {
	om := AsOrdMap(m)
	if om.size == 0 {
		return z
	}
	if om.tupleIS != nil {
		acc := z
		for _, ei := range om.tupleIS.ensureSorted() {
			acc = f(om.tupleIS.k0s[ei], om.tupleIS.k1s[ei], acc, om.tupleIS.vals[ei])
		}
		return acc
	}
	if om.valRoot != nil {
		return om.valRoot.foldlWithKeyInt(z, func(k Value, acc int64, v Value) int64 {
			k0, k1 := extract(k)
			return f(k0, k1, acc, v)
		})
	}
	return z
}

// OrdMapFromPairsIntWith builds an Int-keyed OrdMap from n (k, v) pairs via
// index-tiebroken sort + linear dedup into a flat sorted slice.
func OrdMapFromPairsIntWith(n int, get func(int) (int64, Value), combine func(Value, Value) Value) Value {
	if n == 0 {
		return OrdMapEmptyVal
	}
	type pair struct {
		k   int64
		idx int
		v   Value
	}
	ps := make([]pair, n)
	for i := 0; i < n; i++ {
		ps[i].k, ps[i].v = get(i)
		ps[i].idx = i
	}
	slices.SortFunc(ps, func(a, b pair) int {
		if a.k < b.k {
			return -1
		}
		if a.k > b.k {
			return 1
		}
		if a.idx < b.idx {
			return -1
		}
		if a.idx > b.idx {
			return 1
		}
		return 0
	})
	ks := make([]int64, 0, n)
	vs := make([]Value, 0, n)
	ks = append(ks, ps[0].k)
	vs = append(vs, ps[0].v)
	for i := 1; i < n; i++ {
		last := len(ks) - 1
		if ps[i].k == ks[last] {
			if combine != nil {
				vs[last] = combine(ps[i].v, vs[last])
			} else {
				vs[last] = ps[i].v
			}
		} else {
			ks = append(ks, ps[i].k)
			vs = append(vs, ps[i].v)
		}
	}
	return OrdMapVal(ordIntFlatFromSorted(ks, vs))
}

// OrdMapFromPairsStrWith builds a String-keyed OrdMap from n (k, v) pairs in O(N)
// into a compact SoA open-addressed IndexMap (lazily sorted on ordered folds).
func OrdMapFromPairsStrWith(n int, get func(int) (string, Value), combine func(Value, Value) Value) Value {
	if n == 0 {
		return OrdMapEmptyVal
	}
	oa := newOrdStrOAMap(n)
	for i := 0; i < n; i++ {
		k, v := get(i)
		oa.putCombine(k, v, ordStrHash32(k), combine, true)
	}
	return OrdMapVal(&OrdMap{strOA: oa, size: oa.size})
}

// ============================================================================
// Native LazyCell & Zero-Allocation Immediate Lazy Values
// ============================================================================

type LazyCell struct {
	fn   func() Value
	val  Value
	mu   sync.Mutex
	done atomic.Uint32
}

//go:noinline
func (c *LazyCell) forceSlow() Value {
	c.mu.Lock()
	if c.done.Load() == 0 {
		fn := c.fn
		c.val = fn()
		c.fn = nil
		c.done.Store(1)
	}
	v := c.val
	c.mu.Unlock()
	return v
}

func LazyDefer(fn func() Value) Value {
	return Value{Type: TypeLazy, UnsafePtr: unsafe.Pointer(&LazyCell{fn: fn})}
}

func LazyDeferFunc(thunk Value) Value {
	return LazyDefer(func() Value {
		return Apply(thunk, Value{})
	})
}

func LazyInt(v int64) Value {
	return Value{Type: TypeLazyInt, IntVal: v}
}

func LazyFloat(v float64) Value {
	return Value{Type: TypeLazyFloat, IntVal: int64(math.Float64bits(v))}
}

func LazyBool(v bool) Value {
	if v {
		return Value{Type: TypeLazyBool, IntVal: 1}
	}
	return Value{Type: TypeLazyBool, IntVal: 0}
}

func LazyString(v string) Value {
	s := Str(v)
	s.Type = TypeLazyString
	return s
}

func LazyVal(v Value) Value {
	switch v.Type {
	case TypeInt:
		return Value{Type: TypeLazyInt, IntVal: v.IntVal}
	case TypeFloat:
		return Value{Type: TypeLazyFloat, IntVal: v.IntVal}
	case TypeBool:
		return Value{Type: TypeLazyBool, IntVal: v.IntVal}
	case TypeString:
		v.Type = TypeLazyString
		return v
	default:
		c := &LazyCell{val: v}
		c.done.Store(1)
		return Value{Type: TypeLazy, UnsafePtr: unsafe.Pointer(c)}
	}
}

type LazyStepCell struct {
	prev  *LazyStepCell
	fn    func(Value, int64) Value
	val   Value // before force: val.IntVal holds arg; after force: memoized result
	state atomic.Uint32 // 0=unforced, 1=computing, 2=done
}

func LazyDeferStep(prev Value, arg int64, fn func(Value, int64) Value) Value {
	if prev.Type == TypeLazyStep && prev.UnsafePtr != nil {
		return Value{
			Type:      TypeLazyStep,
			UnsafePtr: unsafe.Pointer(&LazyStepCell{prev: (*LazyStepCell)(prev.UnsafePtr), fn: fn, val: Value{IntVal: arg}}),
		}
	}
	if prev.Type >= TypeLazyInt && prev.Type <= TypeLazyString {
		base := &LazyStepCell{val: LazyForce(prev)}
		base.state.Store(2)
		return Value{
			Type:      TypeLazyStep,
			UnsafePtr: unsafe.Pointer(&LazyStepCell{prev: base, fn: fn, val: Value{IntVal: arg}}),
		}
	}
	return LazyDefer(func() Value {
		return fn(LazyForce(prev), arg)
	})
}

//go:noinline
func forceLazyStep(root *LazyStepCell) Value {
	var stackBuf [128]*LazyStepCell
	stack := stackBuf[:0]
	completed := false
	defer func() {
		if !completed {
			for _, c := range stack {
				if c.state.Load() == 1 {
					c.state.Store(0)
				}
			}
		}
	}()
	cur := root
	var v Value
	for {
		st := cur.state.Load()
		if st == 2 {
			v = cur.val
			break
		}
		if st == 1 {
			runtime.Gosched()
			continue
		}
		if !cur.state.CompareAndSwap(0, 1) {
			continue
		}
		stack = append(stack, cur)
		cur = cur.prev
	}
	for i := len(stack) - 1; i >= 0; i-- {
		c := stack[i]
		v = c.fn(v, c.val.IntVal)
		c.val = v
		c.prev = nil
		c.fn = nil
		c.state.Store(2)
	}
	completed = true
	return v
}

func LazyForceInt(v Value) int64 {
	switch v.Type {
	case TypeLazyStep:
		c := (*LazyStepCell)(v.UnsafePtr)
		if c.state.Load() == 2 {
			return c.val.IntVal
		}
		return forceLazyStep(c).IntVal
	case TypeLazyInt:
		return v.IntVal
	default:
		return LazyForce(v).IntVal
	}
}

func LazyForce(v Value) Value {
	switch v.Type {
	case TypeLazyStep:
		c := (*LazyStepCell)(v.UnsafePtr)
		if c.state.Load() == 2 {
			return c.val
		}
		return forceLazyStep(c)
	case TypeLazy:
		c := (*LazyCell)(v.UnsafePtr)
		if c.done.Load() != 0 {
			return c.val
		}
		return c.forceSlow()
	case TypeLazyInt:
		return Value{Type: TypeInt, IntVal: v.IntVal}
	case TypeLazyFloat:
		return Value{Type: TypeFloat, IntVal: v.IntVal}
	case TypeLazyBool:
		return Value{Type: TypeBool, IntVal: v.IntVal}
	case TypeLazyString:
		v.Type = TypeString
		return v
	default:
		return Apply(v, Value{})
	}
}

func OrdMapFilterKeys(m Value, pred func(Value) bool) Value {
	return OrdMapFilterWithKey(m, func(k, _ Value) bool { return pred(k) })
}

func OrdMapFindMin(m Value) (Value, Value, bool) {
	om := AsOrdMap(m)
	if om.size == 0 {
		return Value{}, Value{}, false
	}
	if om.intOA != nil {
		if om.tx != 0 {
			om.promoteIntOAToBTree()
		} else {
			idx := om.intOA.ensureSorted()
			if len(idx) == 0 {
				return Value{}, Value{}, false
			}
			s := &om.intOA.slots[idx[0]]
			return Int(s.key), s.val, true
		}
	}
	if om.tupleIIOA != nil {
		if om.tx != 0 {
			om.promoteTupleIIOAToBTree()
		} else {
			idx := om.tupleIIOA.ensureSorted()
			if len(idx) == 0 {
				return Value{}, Value{}, false
			}
			s := &om.tupleIIOA.slots[idx[0]]
			return ordTupleIIKeyVal(s.origKey, ordTupleIIKey{s.k0, s.k1}, om.boxTupleII), s.val, true
		}
	}
	if om.intRoot != nil {
		n := om.intRoot
		for !n.leaf {
			n = n.children[0]
		}
		return Int(n.keys[0]), n.vals[0], true
	}
	if om.tupleIIRoot != nil {
		n := om.tupleIIRoot
		for !n.leaf {
			n = n.children[0]
		}
		return ordTupleIIKeyVal(n.origKeys[0], n.keys[0], om.boxTupleII), n.vals[0], true
	}
	if om.intFlat != nil {
		if om.intFlat.bits != nil {
			for wi, w := range om.intFlat.bits {
				if w != 0 {
					return Int(om.intFlat.base + int64(wi<<6) + int64(bits.TrailingZeros64(w))), Value{}, true
				}
			}
			return Value{}, Value{}, false
		}
		if len(om.intFlat.keys) == 0 {
			return Value{}, Value{}, false
		}
		var v Value
		if om.intFlat.vals != nil {
			v = om.intFlat.vals[0]
		}
		return Int(om.intFlat.keys[0]), v, true
	}
	if om.valRoot != nil {
		n := om.valRoot
		for !n.leaf {
			n = n.children[0]
		}
		return n.items[0].Key, n.items[0].Val, true
	}
	if om.strOA != nil {
		idx := om.strOA.ensureSorted()
		if len(idx) == 0 {
			return Value{}, Value{}, false
		}
		e := &om.strOA.entries[idx[0]]
		return Str(e.key), e.val, true
	}
	if om.tupleIS != nil {
		idx := om.tupleIS.ensureSorted()
		if len(idx) == 0 {
			return Value{}, Value{}, false
		}
		ei := idx[0]
		return om.tupleIS.origKeys[ei], om.tupleIS.vals[ei], true
	}
	return Value{}, Value{}, false
}

func OrdMapFindMax(m Value) (Value, Value, bool) {
	om := AsOrdMap(m)
	if om.size == 0 {
		return Value{}, Value{}, false
	}
	if om.intOA != nil {
		if om.tx != 0 {
			om.promoteIntOAToBTree()
		} else {
			idx := om.intOA.ensureSorted()
			if len(idx) == 0 {
				return Value{}, Value{}, false
			}
			s := &om.intOA.slots[idx[len(idx)-1]]
			return Int(s.key), s.val, true
		}
	}
	if om.tupleIIOA != nil {
		if om.tx != 0 {
			om.promoteTupleIIOAToBTree()
		} else {
			idx := om.tupleIIOA.ensureSorted()
			if len(idx) == 0 {
				return Value{}, Value{}, false
			}
			s := &om.tupleIIOA.slots[idx[len(idx)-1]]
			return ordTupleIIKeyVal(s.origKey, ordTupleIIKey{s.k0, s.k1}, om.boxTupleII), s.val, true
		}
	}
	if om.intRoot != nil {
		n := om.intRoot
		for !n.leaf {
			n = n.children[n.n]
		}
		last := int(n.n) - 1
		return Int(n.keys[last]), n.vals[last], true
	}
	if om.tupleIIRoot != nil {
		n := om.tupleIIRoot
		for !n.leaf {
			n = n.children[n.n]
		}
		last := int(n.n) - 1
		return ordTupleIIKeyVal(n.origKeys[last], n.keys[last], om.boxTupleII), n.vals[last], true
	}
	if om.intFlat != nil {
		if om.intFlat.bits != nil {
			for wi := len(om.intFlat.bits) - 1; wi >= 0; wi-- {
				if w := om.intFlat.bits[wi]; w != 0 {
					pos := 63 - bits.LeadingZeros64(w)
					return Int(om.intFlat.base + int64(wi<<6) + int64(pos)), Value{}, true
				}
			}
			return Value{}, Value{}, false
		}
		last := len(om.intFlat.keys) - 1
		if last < 0 {
			return Value{}, Value{}, false
		}
		var v Value
		if om.intFlat.vals != nil {
			v = om.intFlat.vals[last]
		}
		return Int(om.intFlat.keys[last]), v, true
	}
	if om.valRoot != nil {
		n := om.valRoot
		for !n.leaf {
			n = n.children[n.n]
		}
		last := int(n.n) - 1
		return n.items[last].Key, n.items[last].Val, true
	}
	if om.strOA != nil {
		idx := om.strOA.ensureSorted()
		if len(idx) == 0 {
			return Value{}, Value{}, false
		}
		e := &om.strOA.entries[idx[len(idx)-1]]
		return Str(e.key), e.val, true
	}
	if om.tupleIS != nil {
		idx := om.tupleIS.ensureSorted()
		if len(idx) == 0 {
			return Value{}, Value{}, false
		}
		ei := idx[len(idx)-1]
		return om.tupleIS.origKeys[ei], om.tupleIS.vals[ei], true
	}
	return Value{}, Value{}, false
}

func OrdMapFindMinInt(m Value) (int64, Value, bool) {
	om := AsOrdMap(m)
	if om.size == 0 {
		return 0, Value{}, false
	}
	if om.intOA != nil {
		if om.tx != 0 {
			om.promoteIntOAToBTree()
		} else {
			idx := om.intOA.ensureSorted()
			if len(idx) == 0 {
				return 0, Value{}, false
			}
			s := &om.intOA.slots[idx[0]]
			return s.key, s.val, true
		}
	}
	if om.intRoot != nil {
		n := om.intRoot
		for !n.leaf {
			n = n.children[0]
		}
		return n.keys[0], n.vals[0], true
	}
	if om.intFlat != nil {
		if om.intFlat.bits != nil {
			for wi, w := range om.intFlat.bits {
				if w != 0 {
					return om.intFlat.base + int64(wi<<6) + int64(bits.TrailingZeros64(w)), Value{}, true
				}
			}
			return 0, Value{}, false
		}
		if len(om.intFlat.keys) == 0 {
			return 0, Value{}, false
		}
		var v Value
		if om.intFlat.vals != nil {
			v = om.intFlat.vals[0]
		}
		return om.intFlat.keys[0], v, true
	}
	k, v, ok := OrdMapFindMin(m)
	return k.IntVal, v, ok
}

func OrdMapFindMaxInt(m Value) (int64, Value, bool) {
	om := AsOrdMap(m)
	if om.size == 0 {
		return 0, Value{}, false
	}
	if om.intOA != nil {
		if om.tx != 0 {
			om.promoteIntOAToBTree()
		} else {
			idx := om.intOA.ensureSorted()
			if len(idx) == 0 {
				return 0, Value{}, false
			}
			s := &om.intOA.slots[idx[len(idx)-1]]
			return s.key, s.val, true
		}
	}
	if om.intRoot != nil {
		n := om.intRoot
		for !n.leaf {
			n = n.children[n.n]
		}
		last := int(n.n) - 1
		return n.keys[last], n.vals[last], true
	}
	if om.intFlat != nil {
		if om.intFlat.bits != nil {
			for wi := len(om.intFlat.bits) - 1; wi >= 0; wi-- {
				if w := om.intFlat.bits[wi]; w != 0 {
					pos := 63 - bits.LeadingZeros64(w)
					return om.intFlat.base + int64(wi<<6) + int64(pos), Value{}, true
				}
			}
			return 0, Value{}, false
		}
		last := len(om.intFlat.keys) - 1
		if last < 0 {
			return 0, Value{}, false
		}
		var v Value
		if om.intFlat.vals != nil {
			v = om.intFlat.vals[last]
		}
		return om.intFlat.keys[last], v, true
	}
	k, v, ok := OrdMapFindMax(m)
	return k.IntVal, v, ok
}

func collectOrdIntValues(n *ordIntNode, out *[]Value) {
	if n == nil {
		return
	}
	cnt := int(n.n)
	if n.leaf {
		*out = append(*out, n.vals[:cnt]...)
		return
	}
	for i := 0; i < cnt; i++ {
		collectOrdIntValues(n.children[i], out)
		*out = append(*out, n.vals[i])
	}
	collectOrdIntValues(n.children[cnt], out)
}

func collectOrdValValues(n *ordValNode, out *[]Value) {
	if n == nil {
		return
	}
	cnt := int(n.n)
	if n.leaf {
		for i := 0; i < cnt; i++ {
			*out = append(*out, n.items[i].Val)
		}
		return
	}
	for i := 0; i < cnt; i++ {
		collectOrdValValues(n.children[i], out)
		*out = append(*out, n.items[i].Val)
	}
	collectOrdValValues(n.children[cnt], out)
}

func OrdMapItems(m Value) []OrdMapItem {
	return collectOrdMapItems(AsOrdMap(m))
}

// OrdMapItemsFill writes all entries of m in sorted key order into dst without
// letting dst escape to the heap. Returns the count written (>= 0), or -1 if
// len(dst) is too small or m uses a representation that needs OrdMapItems(m).
func OrdMapItemsFill(m Value, dst []OrdMapItem) int {
	if m.Type != TypeOrdMap || m.UnsafePtr == nil {
		return -1
	}
	om := (*OrdMap)(m.UnsafePtr)
	if om.size == 0 {
		return 0
	}
	if om.size > len(dst) {
		return -1
	}
	if om.strOA != nil {
		entries := om.strOA.entries
		if om.tx != 0 {
			n := 0
			for i := range entries {
				if entries[i].hash != 0 {
					dst[n] = OrdMapItem{Key: Str(entries[i].key), Val: entries[i].val}
					n++
				}
			}
			for i := 1; i < n; i++ {
				cur := dst[i]
				curK := cur.Key.StrVal()
				j := i - 1
				for j >= 0 && dst[j].Key.StrVal() > curK {
					dst[j+1] = dst[j]
					j--
				}
				dst[j+1] = cur
			}
			return n
		}
		sorted := om.strOA.ensureSorted()
		if len(sorted) > len(dst) {
			return -1
		}
		for i, ei := range sorted {
			dst[i] = OrdMapItem{Key: Str(entries[ei].key), Val: entries[ei].val}
		}
		return len(sorted)
	}
	if om.intOA != nil {
		slots := om.intOA.slots
		if om.tx != 0 {
			n := 0
			for i := range slots {
				if slots[i].used == 1 {
					dst[n] = OrdMapItem{Key: Int(slots[i].key), Val: slots[i].val}
					n++
				}
			}
			for i := 1; i < n; i++ {
				cur := dst[i]
				j := i - 1
				for j >= 0 && dst[j].Key.IntVal > cur.Key.IntVal {
					dst[j+1] = dst[j]
					j--
				}
				dst[j+1] = cur
			}
			return n
		}
		sorted := om.intOA.ensureSorted()
		if len(sorted) > len(dst) {
			return -1
		}
		for i, si := range sorted {
			dst[i] = OrdMapItem{Key: Int(slots[si].key), Val: slots[si].val}
		}
		return len(sorted)
	}
	if om.intRoot != nil && om.intRoot.leaf {
		cnt := int(om.intRoot.n)
		if cnt > len(dst) {
			return -1
		}
		for i := 0; i < cnt; i++ {
			dst[i] = OrdMapItem{Key: Int(om.intRoot.keys[i]), Val: om.intRoot.vals[i]}
		}
		return cnt
	}
	if om.valRoot != nil && om.valRoot.leaf {
		cnt := int(om.valRoot.n)
		if cnt > len(dst) {
			return -1
		}
		copy(dst[:cnt], om.valRoot.items[:cnt])
		return cnt
	}
	return -1
}

// OrdMapItemsStrValFill writes string-keyed entries (Key string, Val Value) into
// caller stack storage dst without heap-escaping dst or boxing string keys.
func OrdMapItemsStrValFill(m Value, dst []OrdMapTypedStrItem[Value]) int {
	if m.Type != TypeOrdMap || m.UnsafePtr == nil {
		return -1
	}
	om := (*OrdMap)(m.UnsafePtr)
	if om.size == 0 {
		return 0
	}
	if om.size > len(dst) {
		return -1
	}
	if om.strOA != nil {
		entries := om.strOA.entries
		if om.tx != 0 {
			n := 0
			for i := range entries {
				if entries[i].hash != 0 {
					dst[n] = OrdMapTypedStrItem[Value]{Key: entries[i].key, Val: entries[i].val}
					n++
				}
			}
			for i := 1; i < n; i++ {
				cur := dst[i]
				j := i - 1
				for j >= 0 && dst[j].Key > cur.Key {
					dst[j+1] = dst[j]
					j--
				}
				dst[j+1] = cur
			}
			return n
		}
		sorted := om.strOA.ensureSorted()
		if len(sorted) > len(dst) {
			return -1
		}
		for i, ei := range sorted {
			dst[i] = OrdMapTypedStrItem[Value]{Key: entries[ei].key, Val: entries[ei].val}
		}
		return len(sorted)
	}
	if om.valRoot != nil && om.valRoot.leaf {
		cnt := int(om.valRoot.n)
		if cnt > len(dst) {
			return -1
		}
		for i := 0; i < cnt; i++ {
			dst[i] = OrdMapTypedStrItem[Value]{Key: om.valRoot.items[i].Key.StrVal(), Val: om.valRoot.items[i].Val}
		}
		return cnt
	}
	return -1
}

func OrdMapItemsStrVal(m Value) []OrdMapTypedStrItem[Value] {
	raw := OrdMapItems(m)
	out := make([]OrdMapTypedStrItem[Value], len(raw))
	for i, it := range raw {
		out[i] = OrdMapTypedStrItem[Value]{Key: it.Key.StrVal(), Val: it.Val}
	}
	return out
}

func OrdMapItemsIntTypedFill[V any](m Value, dst []OrdMapTypedIntItem[V]) int {
	if m.Type != TypeOrdMap || m.UnsafePtr == nil {
		return -1
	}
	om := (*OrdMap)(m.UnsafePtr)
	if om.size == 0 {
		return 0
	}
	if om.size > len(dst) {
		return -1
	}
	if om.typedOA != nil {
		if oa, ok := om.typedOA.(*ordIntTypedOA[V]); ok {
			slots := oa.slots
			n := 0
			for i := range slots {
				if slots[i].Used == 1 {
					if n >= len(dst) {
						return -1
					}
					dst[n] = OrdMapTypedIntItem[V]{Key: slots[i].Key, Val: slots[i].Val}
					n++
				}
			}
			for i := 1; i < n; i++ {
				cur := dst[i]
				j := i - 1
				for j >= 0 && dst[j].Key > cur.Key {
					dst[j+1] = dst[j]
					j--
				}
				dst[j+1] = cur
			}
			return n
		}
	}
	return -1
}

func OrdMapItemsStrTypedFill[V any](m Value, dst []OrdMapTypedStrItem[V]) int {
	if m.Type != TypeOrdMap || m.UnsafePtr == nil {
		return -1
	}
	om := (*OrdMap)(m.UnsafePtr)
	if om.size == 0 {
		return 0
	}
	if om.size > len(dst) {
		return -1
	}
	if om.typedOA != nil {
		if oa, ok := om.typedOA.(*ordStrTypedOA[V]); ok {
			slots := oa.slots
			n := 0
			for i := range slots {
				if slots[i].Hash != 0 {
					if n >= len(dst) {
						return -1
					}
					dst[n] = OrdMapTypedStrItem[V]{Key: slots[i].Key, Val: slots[i].Val}
					n++
				}
			}
			for i := 1; i < n; i++ {
				cur := dst[i]
				j := i - 1
				for j >= 0 && dst[j].Key > cur.Key {
					dst[j+1] = dst[j]
					j--
				}
				dst[j+1] = cur
			}
			return n
		}
	}
	return -1
}

func OrdMapKeys(m Value) []Value {
	om := AsOrdMap(m)
	if om.size == 0 {
		return []Value{}
	}
	res := make([]Value, 0, om.size)
	if om.tupleIIRoot != nil {
		collectOrdTupleIIKeys(om.tupleIIRoot, om.boxTupleII, &res)
		return res
	}
	om.FoldlWithKey(Value{}, func(_, k, _ Value) Value {
		res = append(res, k)
		return Value{}
	})
	return res
}

func OrdMapValues(m Value) []Value {
	om := AsOrdMap(m)
	if om.size == 0 {
		return []Value{}
	}
	res := make([]Value, 0, om.size)
	if om.intOA != nil {
		slots := om.intOA.slots
		for _, si := range om.intOA.ensureSorted() {
			res = append(res, slots[si].val)
		}
		return res
	}
	if om.tupleIIOA != nil {
		slots := om.tupleIIOA.slots
		for _, si := range om.tupleIIOA.ensureSorted() {
			res = append(res, slots[si].val)
		}
		return res
	}
	if om.intRoot != nil {
		collectOrdIntValues(om.intRoot, &res)
		return res
	}
	if om.tupleIIRoot != nil {
		collectOrdTupleIIValues(om.tupleIIRoot, &res)
		return res
	}
	if om.valRoot != nil {
		collectOrdValValues(om.valRoot, &res)
		return res
	}
	if om.intFlat != nil {
		if om.intFlat.vals != nil {
			res = append(res, om.intFlat.vals...)
		} else {
			res = make([]Value, om.size)
		}
		return res
	}
	if om.strOA != nil {
		entries := om.strOA.entries
		for _, ei := range om.strOA.ensureSorted() {
			res = append(res, entries[ei].val)
		}
		return res
	}
	if om.tupleIS != nil {
		for _, ei := range om.tupleIS.ensureSorted() {
			res = append(res, om.tupleIS.vals[ei])
		}
		return res
	}
	return res
}

// ============================================================================
// Direct Builder Formatters for Closed-Record Show & ASCII-Fast CU Length
// ============================================================================

func AppendShowInt(b *strings.Builder, n int64) {
	var buf [24]byte
	b.Write(strconv.AppendInt(buf[:0], n, 10))
}

func AppendShowBool(b *strings.Builder, v bool) {
	if v {
		b.WriteString("true")
	} else {
		b.WriteString("false")
	}
}

func AppendShowChar(b *strings.Builder, c string) {
	b.WriteByte('\'')
	b.WriteString(c)
	b.WriteByte('\'')
}

func AppendShowNumber(b *strings.Builder, n float64) {
	if n == 0 {
		b.WriteString("0.0")
		return
	}
	if math.IsNaN(n) {
		b.WriteString("NaN")
		return
	}
	if math.IsInf(n, 1) {
		b.WriteString("Infinity")
		return
	}
	if math.IsInf(n, -1) {
		b.WriteString("-Infinity")
		return
	}
	absN := math.Abs(n)
	var buf [32]byte
	if absN >= 1e21 || absN < 1e-6 {
		out := strconv.AppendFloat(buf[:0], n, 'e', -1, 64)
		idx := -1
		for i, c := range out {
			if c == 'e' {
				idx = i
				break
			}
		}
		b.Write(out[:idx+2])
		exp := out[idx+2:]
		for len(exp) > 0 && exp[0] == '0' {
			exp = exp[1:]
		}
		b.Write(exp)
		return
	}
	out := strconv.AppendFloat(buf[:0], n, 'f', -1, 64)
	hasDot := false
	for _, c := range out {
		if c == '.' {
			hasDot = true
			break
		}
	}
	b.Write(out)
	if !hasDot {
		b.WriteString(".0")
	}
}

func AppendShowString(b *strings.Builder, s string) {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= 0x20 && c < 0x7f) || c == '\n' || c == '\r' || c == '\t') {
			b.WriteString(strconv.Quote(s))
			return
		}
	}
	b.WriteByte('"')
	start := 0
	for i := 0; i < len(s); i++ {
		var esc byte
		switch s[i] {
		case '"':
			esc = '"'
		case '\\':
			esc = '\\'
		case '\n':
			esc = 'n'
		case '\r':
			esc = 'r'
		case '\t':
			esc = 't'
		default:
			continue
		}
		if i > start {
			b.WriteString(s[start:i])
		}
		b.WriteByte('\\')
		b.WriteByte(esc)
		start = i + 1
	}
	if start < len(s) {
		b.WriteString(s[start:])
	}
	b.WriteByte('"')
}

func StringLengthCU(s string) int64 {
	if stringInCachedASCII(s) || firstNonASCIIPrefix(s) == len(s) {
		return int64(len(s))
	}
	return stringLengthCUSlow(s)
}

//go:noinline
func stringLengthCUSlow(s string) int64 {
	units := int64(0)
	for i := 0; i < len(s); {
		if s[i] < 0x80 {
			units++
			i++
			continue
		}
		if len(s)-i >= 3 && s[i] == 0xed && s[i+1] >= 0xa0 && s[i+1] <= 0xbf && s[i+2]&0xc0 == 0x80 {
			units++
			i += 3
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r > 0xffff {
			units += 2
		} else {
			units++
		}
		i += size
	}
	return units
}

// ============================================================================
// Zero-Copy Borrowed String/Float Arrays & Fast Exact Int/Number Parsers
// ============================================================================

func BorrowStringArray(arr Value) []string {
	if arr.Type == TypeStringArray {
		if arr.UnsafePtr == nil {
			return make([]string, 0)
		}
		return StringSlice(arr)
	}
	return UnboxStringArray(arr)
}

func BorrowFloatArray(arr Value) []float64 {
	if arr.Type == TypeFloatArray {
		if arr.UnsafePtr == nil {
			return make([]float64, 0)
		}
		return Float64Slice(arr)
	}
	return UnboxFloatArray(arr)
}

func ParseInt32(s string) (int64, bool) {
	n := len(s)
	if n == 0 {
		return 0, false
	}
	i := 0
	neg := false
	if s[0] == '-' {
		neg = true
		i = 1
	} else if s[0] == '+' {
		i = 1
	}
	if i >= n {
		return 0, false
	}
	var acc uint64
	for ; i < n; i++ {
		d := s[i] - '0'
		if d > 9 {
			return 0, false
		}
		acc = acc*10 + uint64(d)
		if acc > 2147483648 {
			return 0, false
		}
	}
	if neg {
		if acc > 2147483648 {
			return 0, false
		}
		return -int64(acc), true
	}
	if acc > 2147483647 {
		return 0, false
	}
	return int64(acc), true
}

func ParseInt32Radix(radix int64, s string) (int64, bool) {
	if radix == 10 {
		return ParseInt32(s)
	}
	if radix < 2 || radix > 36 || len(s) == 0 {
		return 0, false
	}
	v, err := strconv.ParseInt(s, int(radix), 32)
	if err != nil {
		return 0, false
	}
	return v, true
}

var pow10Exact = [23]float64{
	1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10,
	1e11, 1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18, 1e19, 1e20, 1e21, 1e22,
}

func ParseNumber(s string) (float64, bool) {
	n := len(s)
	if n == 0 {
		return 0, false
	}
	i := 0
	neg := false
	if s[0] == '-' {
		neg = true
		i = 1
	} else if s[0] == '+' {
		i = 1
	}
	if i >= n {
		return 0, false
	}
	// Quick invalid first character rejection (avoids strconv.NumError heap alloc)
	c0 := s[i]
	if (c0 < '0' || c0 > '9') && c0 != '.' {
		return 0, false
	}

	var mant uint64
	sigDigits := 0
	totalDigits := 0
	fracDigits := 0
	seenDot := false
	exact := true

	for i < n {
		c := s[i]
		if c >= '0' && c <= '9' {
			totalDigits++
			d := uint64(c - '0')
			if sigDigits > 0 || d != 0 {
				sigDigits++
				if sigDigits <= 15 {
					mant = mant*10 + d
				} else {
					exact = false
				}
			}
			if seenDot {
				if sigDigits <= 15 {
					fracDigits++
				} else {
					exact = false
				}
			}
			i++
		} else if c == '.' && !seenDot {
			seenDot = true
			i++
		} else {
			break
		}
	}

	if totalDigits == 0 {
		return 0, false
	}

	expVal := 0
	if i < n && (s[i] == 'e' || s[i] == 'E') {
		i++
		expNeg := false
		if i < n && (s[i] == '-' || s[i] == '+') {
			expNeg = s[i] == '-'
			i++
		}
		if i >= n || s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		for i < n && s[i] >= '0' && s[i] <= '9' {
			if expVal < 10000 {
				expVal = expVal*10 + int(s[i]-'0')
			}
			i++
		}
		if expNeg {
			expVal = -expVal
		}
	}

	if i != n {
		return 0, false
	}

	if exact {
		if mant == 0 {
			if neg {
				return math.Copysign(0, -1), true
			}
			return 0, true
		}
		exp10 := expVal - fracDigits
		if exp10 >= 0 && exp10 <= 22 {
			v := float64(mant) * pow10Exact[exp10]
			if neg {
				v = -v
			}
			return v, true
		}
		if exp10 < 0 && exp10 >= -22 {
			v := float64(mant) / pow10Exact[-exp10]
			if neg {
				v = -v
			}
			return v, true
		}
	}

	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}

func intClampFloat(v float64) int64 {
	if math.IsNaN(v) {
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
type ComparingKeyInt struct{ Project Value }
type ComparingKeyString struct{ Project Value }
type ComparingKeyFloat struct{ Project Value }

type SortKeyInt struct {
	K int64
	I int
}

type SortKeyString struct {
	K string
	I int
}

type SortKeyFloat struct {
	K float64
	I int
}

// StableSortSlice performs an O(N log N) stable bottom-up merge sort with
// 24-element insertion-sort runs and a single auxiliary buffer. Avoids
// slices.SortStableFunc's O(N log^2 N) in-place symMerge rotations.
func StableSortSlice[T any](s []T, cmp func(T, T) int) {
	n := len(s)
	if n < 2 {
		return
	}
	const run = 24
	if n <= run {
		for i := 1; i < n; i++ {
			v := s[i]
			j := i - 1
			for j >= 0 && cmp(s[j], v) > 0 {
				s[j+1] = s[j]
				j--
			}
			s[j+1] = v
		}
		return
	}
	buf := make([]T, n)
	for start := 0; start < n; start += run {
		end := start + run
		if end > n {
			end = n
		}
		for i := start + 1; i < end; i++ {
			v := s[i]
			j := i - 1
			for j >= start && cmp(s[j], v) > 0 {
				s[j+1] = s[j]
				j--
			}
			s[j+1] = v
		}
	}
	src, dst := s, buf
	for width := run; width < n; width <<= 1 {
		for left := 0; left < n; left += width << 1 {
			mid := left + width
			if mid >= n {
				copy(dst[left:n], src[left:n])
				break
			}
			right := mid + width
			if right > n {
				right = n
			}
			if cmp(src[mid-1], src[mid]) <= 0 {
				copy(dst[left:right], src[left:right])
				continue
			}
			i, j, k := left, mid, left
			for i < mid && j < right {
				if cmp(src[i], src[j]) <= 0 {
					dst[k] = src[i]
					i++
				} else {
					dst[k] = src[j]
					j++
				}
				k++
			}
			if i < mid {
				copy(dst[k:right], src[i:mid])
			} else if j < right {
				copy(dst[k:right], src[j:right])
			}
		}
		src, dst = dst, src
	}
	if &src[0] != &s[0] {
		copy(s, src)
	}
}

// SortStableIntKeys performs an O(N log N) stable bottom-up merge sort with
// 16-element insertion-sort runs and a single auxiliary buffer.
func SortStableIntKeys(keys []SortKeyInt) {
	n := len(keys)
	if n < 2 {
		return
	}
	const run = 16
	for start := 0; start < n; start += run {
		end := start + run
		if end > n {
			end = n
		}
		for i := start + 1; i < end; i++ {
			v := keys[i]
			j := i - 1
			for j >= start && keys[j].K > v.K {
				keys[j+1] = keys[j]
				j--
			}
			keys[j+1] = v
		}
	}
	if n <= run {
		return
	}
	aux := make([]SortKeyInt, n)
	src, dst := keys, aux
	for width := run; width < n; width <<= 1 {
		for left := 0; left < n; left += width << 1 {
			mid := left + width
			if mid >= n {
				copy(dst[left:n], src[left:n])
				break
			}
			right := mid + width
			if right > n {
				right = n
			}
			if src[mid-1].K <= src[mid].K {
				copy(dst[left:right], src[left:right])
				continue
			}
			i, j, k := left, mid, left
			for i < mid && j < right {
				if src[i].K <= src[j].K {
					dst[k] = src[i]
					i++
				} else {
					dst[k] = src[j]
					j++
				}
				k++
			}
			if i < mid {
				copy(dst[k:right], src[i:mid])
			} else if j < right {
				copy(dst[k:right], src[j:right])
			}
		}
		src, dst = dst, src
	}
	if &src[0] != &keys[0] {
		copy(keys, src)
	}
}

func SortStableStringKeys(keys []SortKeyString) {
	n := len(keys)
	if n < 2 {
		return
	}
	const run = 16
	for start := 0; start < n; start += run {
		end := start + run
		if end > n {
			end = n
		}
		for i := start + 1; i < end; i++ {
			v := keys[i]
			j := i - 1
			for j >= start && keys[j].K > v.K {
				keys[j+1] = keys[j]
				j--
			}
			keys[j+1] = v
		}
	}
	if n <= run {
		return
	}
	aux := make([]SortKeyString, n)
	src, dst := keys, aux
	for width := run; width < n; width <<= 1 {
		for left := 0; left < n; left += width << 1 {
			mid := left + width
			if mid >= n {
				copy(dst[left:n], src[left:n])
				break
			}
			right := mid + width
			if right > n {
				right = n
			}
			if src[mid-1].K <= src[mid].K {
				copy(dst[left:right], src[left:right])
				continue
			}
			i, j, k := left, mid, left
			for i < mid && j < right {
				if src[i].K <= src[j].K {
					dst[k] = src[i]
					i++
				} else {
					dst[k] = src[j]
					j++
				}
				k++
			}
			if i < mid {
				copy(dst[k:right], src[i:mid])
			} else if j < right {
				copy(dst[k:right], src[j:right])
			}
		}
		src, dst = dst, src
	}
	if &src[0] != &keys[0] {
		copy(keys, src)
	}
}

func SortStableFloatKeys(keys []SortKeyFloat) {
	n := len(keys)
	if n < 2 {
		return
	}
	const run = 16
	for start := 0; start < n; start += run {
		end := start + run
		if end > n {
			end = n
		}
		for i := start + 1; i < end; i++ {
			v := keys[i]
			j := i - 1
			for j >= start && keys[j].K > v.K {
				keys[j+1] = keys[j]
				j--
			}
			keys[j+1] = v
		}
	}
	if n <= run {
		return
	}
	aux := make([]SortKeyFloat, n)
	src, dst := keys, aux
	for width := run; width < n; width <<= 1 {
		for left := 0; left < n; left += width << 1 {
			mid := left + width
			if mid >= n {
				copy(dst[left:n], src[left:n])
				break
			}
			right := mid + width
			if right > n {
				right = n
			}
			if !(src[mid-1].K > src[mid].K) {
				copy(dst[left:right], src[left:right])
				continue
			}
			i, j, k := left, mid, left
			for i < mid && j < right {
				if !(src[i].K > src[j].K) {
					dst[k] = src[i]
					i++
				} else {
					dst[k] = src[j]
					j++
				}
				k++
			}
			if i < mid {
				copy(dst[k:right], src[i:mid])
			} else if j < right {
				copy(dst[k:right], src[j:right])
			}
		}
		src, dst = dst, src
	}
	if &src[0] != &keys[0] {
		copy(keys, src)
	}
}

func IntFloor(n float64) int64 {
	return intClampFloat(math.Floor(n))
}

func IntCeil(n float64) int64 {
	return intClampFloat(math.Ceil(n))
}

func IntRound(n float64) int64 {
	return intClampFloat(math.Round(n))
}
