package c1c

import (
	"strings"
	"testing"
)

func TestBodyLiteralsKeepPublishedFieldABI(t *testing.T) {
	previous := `package purescript
func First(x struct { value string /*gopurs:record-v1:00760061006c00750065*/ }) string { return x.value + "old" }
func Second() int { return 12 }
`
	current := strings.Replace(strings.Replace(previous, `"old"`, `"new\nvalue"`, 1), "return 12", "return 42", 1)
	changes, err := CompareBodyLiterals(previous, current)
	if err != nil {
		t.Fatal(err)
	}
	for published, expected := range map[string]string{
		`package p_one
func First(x struct { P_value string }) string { return x.P_value + "old" }
`: `package p_one
func First(x struct { P_value string }) string { return x.P_value + "new\nvalue" }
`,
		"package p_two\nfunc Second() int { return 12 }\n": "package p_two\nfunc Second() int { return 42 }\n",
	} {
		actual, err := changes.Apply(published)
		if err != nil || actual != expected {
			t.Fatalf("literal patch=%q want=%q error=%v", actual, expected, err)
		}
	}
}

func TestBodyLiteralsRejectGraphTypesMetadataAndStalePlan(t *testing.T) {
	previous := "package purescript\n// producer metadata\nconst K = 1\nfunc Main(x int) string { return Other(x) + \"old\" }\n"
	for _, current := range []string{
		strings.Replace(previous, "Other(x)", "Changed(x)", 1),
		strings.Replace(previous, "x int", "x int64", 1),
		strings.Replace(previous, "K = 1", "K = 2", 1),
		strings.Replace(previous, "producer metadata", "different record metadata", 1),
	} {
		if _, err := CompareBodyLiterals(previous, current); err == nil {
			t.Fatalf("accepted nonliteral edit: %s", current)
		}
	}
	changes, err := CompareBodyLiterals(previous, strings.Replace(previous, `"old"`, `"new"`, 1))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := changes.Apply(strings.Replace(previous, `"old"`, `"stale"`, 1)); err == nil {
		t.Fatal("accepted stale published literal")
	}
}

func TestBodyLiteralsAllowTypedUnexportedVarLiteralEdits(t *testing.T) {
	previous := `package purescript
var cache_Mod___const_adt_0 r.Value = r.Value{Type: 9, IntVal: 123, UnsafePtr: unsafe.Pointer((&Constructor_Err{V0: "old msg"}))}
func Get_Mod___const_adt_0() r.Value { return cache_Mod___const_adt_0 }
`
	current := strings.Replace(previous, `"old msg"`, `"new msg"`, 1)
	changes, err := CompareBodyLiterals(previous, current)
	if err != nil {
		t.Fatal(err)
	}
	published := `package p_one
var cache_Mod___const_adt_0 r.Value = r.Value{Type: 9, IntVal: 123, UnsafePtr: unsafe.Pointer((&g123.Constructor_Err{V0: "old msg"}))}
func Get_Mod___const_adt_0() r.Value { return cache_Mod___const_adt_0 }
`
	want := strings.Replace(published, `"old msg"`, `"new msg"`, 1)
	actual, err := changes.Apply(published)
	if err != nil || actual != want {
		t.Fatalf("typed unexported var literal patch=%q want=%q error=%v", actual, want, err)
	}
	// Exported or untyped vars must still be rejected.
	exportedPrev := "package purescript\nvar Exported string = \"old\"\n"
	if _, err := CompareBodyLiterals(exportedPrev, strings.Replace(exportedPrev, `"old"`, `"new"`, 1)); err == nil {
		t.Fatal("accepted literal edit in exported var")
	}
	untypedPrev := "package purescript\nvar unexported = \"old\"\n"
	if _, err := CompareBodyLiterals(untypedPrev, strings.Replace(untypedPrev, `"old"`, `"new"`, 1)); err == nil {
		t.Fatal("accepted literal edit in untyped var")
	}
}
