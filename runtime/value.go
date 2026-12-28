package gopurs_runtime

import (
	"encoding/binary"
	"math"
	"strings"
	"sync/atomic"
	"unicode/utf8"
	"unsafe"
)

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
	TypeFunc             = 1
	TypeFunc2            = 2
	TypeFunc3            = 3
	TypeFunc4            = 4
	TypeFunc5            = 5
	TypeInt              = 6
	TypeString           = 7
	TypeRecord           = 8
	TypeConstructor      = 9
	TypeFloat            = 10
	TypeBool             = 11
	TypeArray            = 12
	TypeAny              = 13
	TypeFunc6            = 14
	TypeFunc7            = 15
	TypeFunc8            = 16
	TypeFunc9            = 17
	TypeFunc10           = 18
	TypeRecord0          = 19
	TypeRecord1          = 20
	TypeRecord2          = 21
	TypeRecord3          = 22
	TypeRecord4          = 23
	TypeRecord5          = 24
	TypeRecordData       = 25
	TypeFunc11           = 26
	TypeFunctionData     = 27
	TypeIntArray         = 28
	TypeInt32Array       = 29
	TypeStringArray      = 30
	TypeCountedIntIter   = 31
	TypeIntAddFunc       = 32
	TypeFloatArray       = 33
	TypeSTArray          = 34
	TypeObject           = 35
	TypeOrdMap           = 36
	TypeLazy             = 37
	TypeLazyInt          = 38
	TypeLazyFloat        = 39
	TypeLazyBool         = 40
	TypeLazyString       = 41
	TypeObjectTable      = 42
	TypeLazyStep         = 43
	TypeRecord2Int32     = 44
	TypeIntFnChain       = 45
	TypeTypedArray       = 46
	TypeFuncCapInt       = 47
	TypeOrdMapTinyStrInt = 48
	TypeByteArray        = 49
	TypeOrdMapStrTree    = 50
	TypeBytes            = 51
)

// We do not add FloatVal or BoolVal fields to keep the struct size minimal.
// Floats are packed into IntVal using math.Float64bits, and Bools are mapped to 1/0 in IntVal.
// Adding more fields would increase the struct size and reduce pass-by-value performance.
type Value struct {
	Type      int
	IntVal    int64
	UnsafePtr unsafe.Pointer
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

// Bytes packs a Go []byte into a Value with zero heap allocation (storing
// its length in IntVal and backing array pointer in UnsafePtr).
func Bytes(v []byte) Value {
	if len(v) == 0 {
		return Value{Type: TypeBytes, IntVal: 0, UnsafePtr: unsafe.Pointer(&emptyByteSlice)}
	}
	return Value{Type: TypeBytes, IntVal: int64(len(v)), UnsafePtr: unsafe.Pointer(unsafe.SliceData(v))}
}

// BytesValue extracts a []byte from a TypeBytes Value or a legacy TypeAny([]byte)
// envelope. Empty and non-byte values return an empty non-nil []byte{}.
func BytesValue(v Value) []byte {
	if v.Type == TypeBytes {
		if v.IntVal <= 0 || v.UnsafePtr == nil {
			return emptyByteSlice
		}
		return unsafe.Slice((*byte)(v.UnsafePtr), int(v.IntVal))
	}
	if v.Type == TypeAny && v.UnsafePtr != nil {
		if b, ok := (*(*any)(v.UnsafePtr)).([]byte); ok {
			return b
		}
	}
	return emptyByteSlice
}

func (v Value) BytesVal() []byte {
	return BytesValue(v)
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
	if len(s) >= cuIndexMinBytes {
		if stringInCachedASCII(s) {
			return len(s)
		}
		if idx := lookupCUIndex(s); idx != nil {
			return int(idx.cuLen)
		}
	}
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
