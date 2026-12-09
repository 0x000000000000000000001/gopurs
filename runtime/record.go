package gopurs_runtime

import (
	"reflect"
	"strconv"
	"strings"
	"sync"
	"unsafe"
)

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
