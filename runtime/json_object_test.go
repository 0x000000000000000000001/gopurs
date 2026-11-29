package gopurs_runtime

import "testing"

type testJSONEntry struct {
	key   string
	value any
}
type testJSONObject []testJSONEntry

func (o testJSONObject) JSONLength() int               { return len(o) }
func (o testJSONObject) JSONEntry(i int) (string, any) { return o[i].key, o[i].value }
func (o testJSONObject) JSONLookup(key string) (any, bool) {
	for _, entry := range o {
		if entry.key == key {
			return entry.value, true
		}
	}
	return nil, false
}

func TestJSONObjectOwnedMaterialization(t *testing.T) {
	original := testJSONObject{{"null", nil}, {"number", float64(12)}, {"text", "kept"}}
	boxed := Box(original)
	view, ok := ReadJSONObject(boxed)
	if !ok || view.Length() != 3 {
		t.Fatal("not an object")
	}
	if value, present := view.Lookup("null"); !present || value != nil {
		t.Fatal("lost null field")
	}
	if _, present := view.Lookup("missing"); present {
		t.Fatal("invented missing field")
	}
	first, second := UnboxObject(boxed), UnboxObject(boxed)
	first["text"] = "changed"
	delete(first, "null")
	if second["text"] != "kept" {
		t.Fatal("materializations share a map")
	}
	if value, _ := original.JSONLookup("text"); value != "kept" {
		t.Fatal("materialization mutates input")
	}
	if _, present := original.JSONLookup("null"); !present {
		t.Fatal("delete mutates input")
	}
	if RecordGet(boxed, "number").FloatVal() != 12 {
		t.Fatal("record getter lost value")
	}
	updated := RecordSet(boxed, "text", Str("new"))
	if RecordGet(updated, "text").StrVal() != "new" || RecordGet(boxed, "text").StrVal() != "kept" {
		t.Fatal("record update aliasing")
	}
	copy := RecordToMap(boxed)
	copy["number"] = Float(0)
	if RecordGet(boxed, "number").FloatVal() != 12 {
		t.Fatal("boxed map aliases input")
	}
}

func TestJSONObjectViewsAcceptExistingRepresentations(t *testing.T) {
	for _, raw := range []any{map[string]any{"x": float64(4)}, map[string]Value{"x": Float(4)}, RecordDict1("x", Float(4)), testJSONObject{{"x", float64(4)}}} {
		view, ok := ReadJSONObject(raw)
		if !ok || view.Length() != 1 {
			t.Fatalf("not an object: %T", raw)
		}
		value, present := view.Lookup("x")
		if !present || Box(value).FloatVal() != 4 {
			t.Fatalf("wrong lookup: %T", raw)
		}
		count := 0
		view.Each(func(key string, value any) {
			count++
			if key != "x" || Box(value).FloatVal() != 4 {
				t.Fatal("wrong entry")
			}
		})
		if count != 1 {
			t.Fatal("wrong entry count")
		}
	}
	for _, raw := range []any{nil, true, "string", []any{}, Float(1), Array(nil)} {
		if _, ok := ReadJSONObject(raw); ok {
			t.Fatalf("non-object accepted: %T", raw)
		}
	}
}

func TestObjectTableOperations(t *testing.T) {
	// Keys spanning lengths 0..20 to exercise every hashObjectKey branch.
	keys := []string{
		"", "a", "ab", "abc", "abcd", "abcde", "abcdef", "abcdefg", "abcdefgh",
		"abcdefghi", "abcdefghijklmno", "abcdefghijklmnop", "abcdefghijklmnopq",
		"key_000", "key_001", "key_002", "key_003", "key_004", "key_005", "key_006",
	}
	tbl := NewObjectTable(4, true)
	for i, k := range keys {
		tbl.SetInt(k, int64(i*10+1))
	}
	// Overwrite an existing key
	tbl.SetInt("abcd", 999)
	v := ObjectTableVal(tbl)
	if got := ObjectSize(v); got != int64(len(keys)) {
		t.Fatalf("ObjectSize = %d, want %d", got, len(keys))
	}
	if got, ok := ObjectLookup(v, "abcd"); !ok || got.IntVal != 999 {
		t.Fatalf("ObjectLookup(abcd) = (%v, %v), want (999, true)", got, ok)
	}
	if _, ok := ObjectLookup(v, "missing"); ok {
		t.Fatal("ObjectLookup(missing) unexpectedly succeeded")
	}
	for i, k := range keys {
		want := int64(i*10 + 1)
		if k == "abcd" {
			want = 999
		}
		got, ok := ObjectLookup(v, k)
		if !ok || got.Type != TypeInt || got.IntVal != want {
			t.Fatalf("ObjectLookup(%q) = (%v, %v), want (%d, true)", k, got, ok, want)
		}
	}
	if !tbl.IsInt32 {
		t.Fatal("expected IsInt32=true for int32 values")
	}

	// ReadJSONObjectValue & AsObjectMap & ObjectCopy
	view, ok := ReadJSONObjectValue(v)
	if !ok || view.Length() != len(keys) {
		t.Fatalf("ReadJSONObjectValue failed: ok=%v len=%d", ok, view.Length())
	}
	if raw, found := view.Lookup("abcd"); !found || Box(raw).IntVal != 999 {
		t.Fatalf("view.Lookup(abcd) = (%v, %v)", raw, found)
	}
	copied := ObjectCopy(v)
	if copied.Type != TypeObject {
		t.Fatalf("ObjectCopy should return mutable TypeObject, got %d", copied.Type)
	}
	copiedMap := AsObjectMap(copied)
	copiedMap["abcd"] = Int(12345)
	if orig, _ := ObjectLookup(v, "abcd"); orig.IntVal != 999 {
		t.Fatal("ObjectCopy aliased original ObjectTable")
	}

	// Union: left-biased (a wins over b)
	tblB := NewObjectTable(8, true)
	tblB.SetInt("abcd", -1)       // overlaps with tbl (must lose to 999)
	tblB.SetInt("only_in_b", 777) // new key
	u := ObjectUnion(v, ObjectTableVal(tblB))
	if got := ObjectSize(u); got != int64(len(keys)+1) {
		t.Fatalf("ObjectUnion size = %d, want %d", got, len(keys)+1)
	}
	if got, ok := ObjectLookup(u, "abcd"); !ok || got.IntVal != 999 {
		t.Fatalf("ObjectUnion left-bias failed: (%v, %v)", got, ok)
	}
	if got, ok := ObjectLookup(u, "only_in_b"); !ok || got.IntVal != 777 {
		t.Fatalf("ObjectUnion right key missing: (%v, %v)", got, ok)
	}

	// Int64 overflow promotion and heterogeneous value promotion
	tblPromo := NewObjectTable(4, true)
	tblPromo.SetInt("small", 42)
	tblPromo.SetInt("big", 1<<40)
	if tblPromo.IsInt32 {
		t.Fatal("expected promotion after 1<<40")
	}
	if got, ok := tblPromo.Lookup("big"); !ok || got.IntVal != 1<<40 {
		t.Fatalf("Lookup(big) = (%v, %v)", got, ok)
	}
	tblStr := NewObjectTable(4, true)
	tblStr.Set("n", Int(5))
	tblStr.Set("s", Str("hello"))
	if tblStr.IsInt32 {
		t.Fatal("expected promotion after Str")
	}
	if got, ok := tblStr.Lookup("s"); !ok || got.StrVal() != "hello" {
		t.Fatalf("Lookup(s) = (%v, %v)", got, ok)
	}
	// Union of int32 table with non-int32 table
	uMix := ObjectUnion(v, ObjectTableVal(tblStr))
	if got, ok := ObjectLookup(uMix, "s"); !ok || got.StrVal() != "hello" {
		t.Fatalf("ObjectUnion mixed lookup(s) = (%v, %v)", got, ok)
	}
	if got, ok := ObjectLookup(uMix, "abcd"); !ok || got.IntVal != 999 {
		t.Fatalf("ObjectUnion mixed lookup(abcd) = (%v, %v)", got, ok)
	}

	// AddUniqueInt overflow promotion + sorted keys
	tblUniq := NewObjectTable(4, true)
	tblUniq.AddUniqueInt("z", hashObjectKey("z"), 1)
	tblUniq.AddUniqueInt("a", hashObjectKey("a"), 1<<42)
	sk := ObjectTableSortedKeys(tblUniq)
	if len(sk) != 2 || sk[0] != "a" || sk[1] != "z" {
		t.Fatalf("ObjectTableSortedKeys = %v", sk)
	}
	if got, ok := tblUniq.Lookup("a"); !ok || got.IntVal != 1<<42 {
		t.Fatalf("AddUniqueInt big = (%v, %v)", got, ok)
	}
}
