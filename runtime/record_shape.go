package gopurs_runtime

import (
	"reflect"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
	"unsafe"
)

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
