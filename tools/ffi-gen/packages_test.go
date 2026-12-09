package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"
)

func packageEvidence(t *testing.T) string {
	t.Helper()
	if parent := os.Getenv("GOPURS_TEST_EVIDENCE"); parent != "" {
		directory, err := os.MkdirTemp(parent, "packages-")
		if err != nil {
			t.Fatal(err)
		}
		t.Log("package evidence:", directory)
		return directory
	}
	return t.TempDir()
}

func packagePut(t *testing.T, root, path, content string) {
	t.Helper()
	file := filepath.Join(root, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func packageRun(t *testing.T, directory, label string, args ...string) []byte {
	t.Helper()
	command := exec.Command("go", args...)
	command.Dir = directory
	command.Env = append(os.Environ(), "GOWORK=off", "GOMAXPROCS=2")
	output, err := command.CombinedOutput()
	packagePut(t, directory, label+".log", string(output))
	packagePut(t, directory, label+".command.json", identityJSON(args))
	if err != nil {
		t.Fatalf("go %v: %v\n%s", args, err, output)
	}
	return output
}

func packageExports(t *testing.T, directory string, packages ...string) map[string][]byte {
	t.Helper()
	args := append([]string{"list", "-deps", "-export", "-json"}, packages...)
	output := packageRun(t, directory, "exports", args...)
	decoder := json.NewDecoder(bytes.NewReader(output))
	exports := map[string][]byte{}
	for {
		var entry struct{ ImportPath, Export string }
		err := decoder.Decode(&entry)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if entry.Export != "" {
			data, err := os.ReadFile(entry.Export)
			if err != nil {
				t.Fatal(err)
			}
			exports[entry.ImportPath] = data
		}
	}
	return exports
}

func TestPackagesPreserveScopesTypesAndInitialization(t *testing.T) {
	directory := packageEvidence(t)
	packagePut(t, directory, "go.mod", "module example\n\ngo 1.22\n")
	packagePut(t, directory, "events/events.go", `package events
var Trace string
func Add(s string) int { Trace += s; return 1 }
func init() { Trace += "external;" }
`)
	request := PackageRequest{BindRequest: BindRequest{PackagePath: "example/purescript", GoVersion: "go1.22", Arch: "arm64", Files: []SourceInput{
		{Owner: "generated/Model", Module: "Model", Path: "Model.go", Content: `package purescript
import "sync"
type Box[T any] struct { Key T }
func (renamed *Box[T]) Read() T { return renamed.Key }
var cache_Model_value *Box[int]
var once_Model_value sync.Once
var Evaluations int
func Get_Model_value() *Box[int] {
  once_Model_value.Do(func(){ Evaluations++; cache_Model_value = &Box[int]{Key:21} })
  return cache_Model_value
}
func Call_Model_value() *Box[int] { return Get_Model_value() }
type Readable[T any] interface { Read() T }
func Recursive(n int) int { if n==0 {return 1}; return Other(n-1) }
func Other(n int) int { if n==0 {return 1}; return Recursive(n-1) }
`},
		{Owner: "generated/Consumer", Module: "Consumer", Path: "Consumer.go", Content: `package purescript
type Wrapped struct { Box[int] }
type IntMap map[int]int
const Key = 3
func Use() int {
  value := Box[int]{Key: Get_Model_value().Read()}
  entries := IntMap{Key: 10}
  callback := func(Get_Model_value func() *Box[int]) int {return Get_Model_value().Key}
  var boxed any = value
  { Key := 99; _ = Box[int]{Key:Key} }
  return boxed.(Box[int]).Key + entries[Key] + callback(Get_Model_value) - 10
}
func ReadWrapped(value Wrapped) int {return value.Box.Read()}
func ReadBox(value Readable[int]) int {return value.Read()}
func Same() bool {return Get_Model_value() == Call_Model_value()}
func Result() int {return Evaluations}
`},
		{Owner: "ffi/Effects", Module: "Effects", Path: "Effects_ffi.go", Content: `package purescript
import "example/events"
var First = events.Add("A;")
var _ = events.Add("B;")
func init() {events.Add("C;")}
func NeverCalled() int {return First}
`},
		{Owner: "generated/Later", Module: "Later", Path: "Later.go", Initializers: []SourceSymbol{{"generated/Later", "probe/later"}}, Content: `package purescript
import "example/events"
var Later = events.Add("D;")
func init() {events.Add("E;")}
`},
	}}, Entries: []SourceSymbol{{"generated/Consumer", "Use"}, {"generated/Consumer", "Same"}, {"generated/Consumer", "Result"}}}
	request.Exports = packageExports(t, directory, "sync", "example/events")
	for _, source := range request.Files {
		packagePut(t, directory, "mono/"+source.Path, source.Content)
	}
	main := `package main
import("fmt"; "sync"; "example/events"; use %q; same %q; result %q; %s)
func main(){
  var group sync.WaitGroup
  for i:=0;i<64;i++ {group.Add(1);go func(){defer group.Done(); if !same.Same() {panic("distinct cells")}}()}
  group.Wait()
  fmt.Printf("%%d/%%d/%%s",use.Use(),result.Result(),events.Trace)
}
`
	packagePut(t, directory, "before/main.go", fmt.Sprintf(main, "example/mono", "example/mono", "example/mono", ""))
	want := packageRun(t, directory, "before", "run", "-race", "./before")
	if string(want) != "42/1/external;A;B;D;C;E;" {
		t.Fatalf("unexpected independent oracle: %s", want)
	}
	result, err := packageSources(request, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Packages) < 5 {
		t.Fatal("fixture did not exercise package boundaries")
	}
	data, _ := json.Marshal(result)
	packagePut(t, directory, "result.json", string(data))
	for _, file := range result.Files {
		packagePut(t, directory, "purescript/"+file.Path, file.Content)
	}
	packagePut(t, directory, "after/main.go", fmt.Sprintf(main, result.Entries[0].Package, result.Entries[1].Package, result.Entries[2].Package, `_ "example/purescript/init_all"`))
	got := packageRun(t, directory, "after", "run", "-race", "./after")
	if !bytes.Equal(got, want) {
		t.Fatalf("package execution differs: %s != %s", got, want)
	}
	packageRun(t, directory, "dag", "list", "-deps", "-json", "./after")
	for left, right := 0, len(request.Files)-1; left < right; left, right = left+1, right-1 {
		request.Files[left], request.Files[right] = request.Files[right], request.Files[left]
	}
	reordered, err := packageSources(request, 1)
	if err != nil {
		t.Fatal(err)
	}
	other, _ := json.Marshal(reordered)
	if !bytes.Equal(data, other) {
		t.Fatal("source arrival order changed package bytes")
	}
}

func TestPackageSCCMatchesReachability(t *testing.T) {
	random := rand.New(rand.NewSource(2303))
	for trial := 0; trial < 95; trial++ {
		n := 1 + random.Intn(30)
		edges, reach := make([][]int, n), make([][]bool, n)
		for i := 0; i < n; i++ {
			reach[i] = make([]bool, n)
			reach[i][i] = true
			for j := 0; j < n; j++ {
				if random.Intn(n) < 2 {
					edges[i] = append(edges[i], j)
					reach[i][j] = true
				}
			}
		}
		for k := 0; k < n; k++ {
			for i := 0; i < n; i++ {
				for j := 0; j < n; j++ {
					reach[i][j] = reach[i][j] || reach[i][k] && reach[k][j]
				}
			}
		}
		componentOf := make([]int, n)
		for i, component := range stronglyConnected(edges) {
			for _, node := range component {
				componentOf[node] = i
			}
		}
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				if (componentOf[i] == componentOf[j]) != (reach[i][j] && reach[j][i]) {
					t.Fatalf("SCC differs from reachability on trial %d, %d/%d", trial, i, j)
				}
			}
		}
	}
}

func TestPackageAliasesAndBodyStability(t *testing.T) {
	paths := []string{"example/a", "example/b"}
	reserved := map[string]bool{"g" + sourceHash(paths[0])[:6]: true, "g" + sourceHash(paths[0])[:7]: true}
	aliases, err := packageAliases(paths, reserved)
	if err != nil || len(aliases[paths[0]]) != 9 {
		t.Fatalf("alias shadow not avoided: %v %v", aliases, err)
	}
	reordered, err := packageAliases([]string{paths[1], paths[0]}, reserved)
	if err != nil || !reflect.DeepEqual(aliases, reordered) {
		t.Fatal("order-dependent aliases")
	}
	fixture := bindingFixture()
	for i := range fixture.Files {
		_, module, _ := strings.Cut(fixture.Files[i].Owner, "/")
		fixture.Files[i].Module = module
	}
	before, err := packageSources(PackageRequest{BindRequest: fixture}, 1)
	if err != nil {
		t.Fatal(err)
	}
	fixture.Files[0].Content = strings.ReplaceAll(fixture.Files[0].Content, "return 21", "return 22")
	after, err := packageSources(PackageRequest{BindRequest: fixture}, 1)
	if err != nil || before.PlanHash != after.PlanHash {
		t.Fatalf("body-only edit changed placement: %v", err)
	}
}

func TestRuntimeImportAliasPreservesShadowing(t *testing.T) {
	directory := packageEvidence(t)
	packagePut(t, directory, "go.mod", "module gopurs/output\n\ngo 1.22\n")
	packagePut(t, directory, "gopurs_runtime/runtime.go", "package gopurs_runtime\ntype Value int\nfunc Int(n int) Value {return Value(n)}\n")
	const header = `package purescript
import "gopurs/output/gopurs_runtime"
const r = 1
func Probe() int {
  r_ := 2
  value := gopurs_runtime.Int(0)
`
	const footer = `
  { gopurs_runtime := struct{Value gopurs_runtime.Value}{3}; value += gopurs_runtime.Value }
  if "gopurs_runtime.Value" != "gopurs_runtime.Value" { panic("literal changed") }
  return int(value)+r+r_
}
`
	content := header + strings.Repeat("  value += gopurs_runtime.Value(gopurs_runtime.Int(1))\n", 32) + footer
	request := PackageRequest{BindRequest: BindRequest{PackagePath: "gopurs/output/purescript", GoVersion: "go1.22", Arch: "arm64",
		Files: []SourceInput{{Owner: "ffi/Main", Module: "Main", Path: "Main_ffi.go", Content: content}}},
		Entries: []SourceSymbol{{"ffi/Main", "Probe"}}}
	request.Exports = packageExports(t, directory, "gopurs/output/gopurs_runtime")
	packagePut(t, directory, "mono/Main.go", content)
	main := "package main\nimport(\"fmt\"; probe %q)\nfunc main(){fmt.Println(probe.Probe())}\n"
	packagePut(t, directory, "before/main.go", fmt.Sprintf(main, "gopurs/output/mono"))
	want := packageRun(t, directory, "before", "run", "./before")
	if string(want) != "38\n" {
		t.Fatalf("independent oracle: %s", want)
	}
	result, err := packageSources(request, 1)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(result)
	packagePut(t, directory, "result.json", string(data))
	for _, file := range result.Files {
		packagePut(t, directory, "purescript/"+file.Path, file.Content)
		if (strings.HasSuffix(file.Path, "/Main_ffi.go") || strings.HasSuffix(file.Path, "/"+packageBundleName)) && len(file.Content) >= len(content)-500 {
			t.Fatalf("runtime qualifiers still dominate fragment storage: %d -> %d", len(content), len(file.Content))
		}
	}
	packagePut(t, directory, "after/main.go", fmt.Sprintf(main, result.Entries[0].Package))
	if got := packageRun(t, directory, "after", "run", "./after"); !bytes.Equal(got, want) {
		t.Fatalf("alias changed shadowing semantics: %s != %s", got, want)
	}
}

func TestPackageCoalescingPreservesImportScopesAndInitOrder(t *testing.T) {
	directory := packageEvidence(t)
	packagePut(t, directory, "go.mod", "module example\n\ngo 1.22\n")
	packagePut(t, directory, "events/events.go", "package events\nvar Trace string\n")
	request := PackageRequest{BindRequest: BindRequest{PackagePath: "example/purescript", GoVersion: "go1.22", Arch: "arm64",
		Files: []SourceInput{
			{Owner: "ffi/A", Module: "A", Path: "A_ffi.go", Content: `package purescript
import(shared "fmt"; e "example/events")
func A(n int) string { if n == 0 { return shared.Sprint("a") }; return B(n-1) }
func init() { e.Trace += "A" }
`},
			{Owner: "ffi/B", Module: "B", Path: "B_ffi.go", Content: `package purescript
import(shared "strings"; . "math"; m "math"; e "example/events")
func B(n int) string { shared := func(s string) string {return s}; if n == 0 {return shared("b")}; return A(n-1) }
func Probe() string { if !IsNaN(m.NaN()) || Pi < 3 {panic("dot import")}; return e.Trace + shared.ToUpper(A(2)) }
func init() { e.Trace += "B" }
`},
		}}, Entries: []SourceSymbol{{"ffi/B", "Probe"}}}
	request.Exports = packageExports(t, directory, "fmt", "strings", "math", "example/events")
	for _, source := range request.Files {
		packagePut(t, directory, "mono/"+source.Path, source.Content)
	}
	main := "package main\nimport(\"fmt\"; probe %q)\nfunc main(){fmt.Println(probe.Probe())}\n"
	packagePut(t, directory, "before/main.go", fmt.Sprintf(main, "example/mono"))
	want := packageRun(t, directory, "before", "run", "./before")
	if string(want) != "ABA\n" {
		t.Fatalf("independent oracle: %s", want)
	}
	result, err := packageSources(request, 1)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(result)
	packagePut(t, directory, "result.json", string(data))
	for _, file := range result.Files {
		packagePut(t, directory, "purescript/"+file.Path, file.Content)
	}
	packagePut(t, directory, "after/main.go", fmt.Sprintf(main, result.Entries[0].Package))
	if got := packageRun(t, directory, "after", "run", "./after"); !bytes.Equal(got, want) {
		t.Fatalf("coalesced scopes/order: %s != %s", got, want)
	}
	if len(result.Packages) != 1 || len(result.Files) != 4 {
		t.Fatalf("source fragmentation retained: %d packages, %d files", len(result.Packages), len(result.Files))
	}
	request.PackagePath = "example/directives"
	request.Files[0].Content = "//go:build darwin || linux\n\n" + request.Files[0].Content
	constrained, err := packageSources(request, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range constrained.Files {
		if strings.HasSuffix(file.Path, "/"+packageBundleName) {
			t.Fatal("file directive was coalesced")
		}
		packagePut(t, directory, "directives/"+file.Path, file.Content)
	}
	packagePut(t, directory, "constrained/main.go", fmt.Sprintf(main, constrained.Entries[0].Package))
	if got := packageRun(t, directory, "constrained", "run", "./constrained"); !bytes.Equal(got, want) {
		t.Fatalf("file directive changed execution: %s", got)
	}
}

func TestRecordABIChangesOnlyBoundFields(t *testing.T) {
	directory := packageEvidence(t)
	packagePut(t, directory, "go.mod", "module example\n\ngo 1.22\n")
	recordType := "struct{value int64; go__type string; gopurs_field_55296 int}"
	request := PackageRequest{BindRequest: BindRequest{PackagePath: "example/split", GoVersion: "go1.22", Arch: "arm64", Files: []SourceInput{
		{Owner: "generated/Provider", Module: "Provider", Path: "Provider.go", Content: `package purescript
func Make() ` + recordType + ` {return ` + recordType + `{value:21, go__type:"record", gopurs_field_55296:7}}
func Identity[T any](v T) T {return v}
`},
		{Owner: "generated/Consumer", Module: "Consumer", Path: "Consumer.go", Content: `package purescript
func Accept(v ` + recordType + `) int64 {return v.value}
func Use() int64 { v := Identity(Make()); return Accept(v) + ReadForeign(v) }
func Tuple() struct{V0 int} {return struct{V0 int}{V0:8}}
`},
		{Owner: "ffi/Foreign", Module: "Foreign", Path: "Foreign_ffi.go", Content: `package purescript
func ReadForeign(v any) int64 { r := v.(struct { value int64; go__type string; gopurs_field_55296 int }); if r.go__type!="record" || r.gopurs_field_55296!=7 {panic("labels/layout")}; return r.value }
type Native struct{value string}
func (v Native) Read() string {return v.value}
`},
	}}, Entries: []SourceSymbol{{"generated/Consumer", "Use"}}}
	for _, source := range request.Files {
		packagePut(t, directory, "mono/"+source.Path, source.Content)
	}
	packagePut(t, directory, "before/main.go", "package main\nimport(\"fmt\"; mono \"example/mono\")\nfunc main(){fmt.Print(mono.Use())}\n")
	want := packageRun(t, directory, "before", "run", "./before")
	naive, err := packageSources(request, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range naive.Files {
		packagePut(t, directory, "split/"+file.Path, file.Content)
	}
	packagePut(t, directory, "rejected/main.go", "package main\nimport p "+strconv.Quote(naive.Entries[0].Package)+"\nfunc main(){p.Use()}\n")
	command := exec.Command("go", "build", "-o", filepath.Join(directory, "rejected-bin"), "./rejected")
	command.Dir, command.Env = directory, append(os.Environ(), "GOWORK=off")
	output, err := command.CombinedOutput()
	packagePut(t, directory, "rejected.log", string(output))
	if err == nil || !bytes.Contains(output, []byte("cannot use")) {
		t.Fatalf("unadapted private-record ABI must fail: %v\n%s", err, output)
	}
	request.PackagePath = "example/records"
	request.Files[0].Records = []SourceRecord{{recordType, []string{"00760061006c00750065", "0074007900700065", "d800"}}}
	request.Files[1].Records = request.Files[0].Records
	request.Files[2].Records = []SourceRecord{{"struct { value int64; go__type string; gopurs_field_55296 int }", request.Files[0].Records[0].Labels}}
	result, err := packageSources(request, 1)
	if err != nil {
		t.Fatal(err)
	}
	var all strings.Builder
	for _, file := range result.Files {
		packagePut(t, directory, "records/"+file.Path, file.Content)
		all.WriteString(file.Content)
	}
	for _, expected := range []string{"P_value", "P_type", "PX_d800", "type Native struct{value string}", "struct{V0 int}"} {
		if !strings.Contains(all.String(), expected) {
			t.Fatalf("lost field distinction: %s", expected)
		}
	}
	packagePut(t, directory, "after/main.go", "package main\nimport(\"fmt\"; p "+strconv.Quote(result.Entries[0].Package)+"; _ \"example/records/init_all\")\nfunc main(){fmt.Print(p.Use())}\n")
	got := packageRun(t, directory, "after", "run", "./after")
	if !bytes.Equal(got, want) || string(got) != "42" {
		t.Fatalf("record layout/boxing changed: %s != %s", got, want)
	}
	annotated := request
	annotated.Files = append([]SourceInput(nil), request.Files...)
	annotated.PackagePath = "example/annotated"
	annotated.Files[0].Records = nil
	annotated.Files[0].Content = strings.ReplaceAll(annotated.Files[0].Content, recordType,
		strings.TrimSuffix(recordType, "}")+"\n/*gopurs:record-v1:3:00760061006c00750065,0074007900700065,d800*/\n}")
	marked, err := packageSources(annotated, 1)
	if err != nil {
		t.Fatal(err)
	}
	if marked.PlanHash != result.PlanHash {
		t.Fatal("producer annotations changed logical placement")
	}
	for _, file := range marked.Files {
		if strings.Contains(file.Content, "/*gopurs:record-") {
			t.Fatal("private record annotation leaked into package output")
		}
		packagePut(t, directory, "annotated/"+file.Path, file.Content)
	}
	packagePut(t, directory, "annotations/main.go", "package main\nimport(\"fmt\"; p "+strconv.Quote(marked.Entries[0].Package)+"; _ \"example/annotated/init_all\")\nfunc main(){fmt.Print(p.Use())}\n")
	if got := packageRun(t, directory, "annotations", "run", "./annotations"); !bytes.Equal(got, want) {
		t.Fatalf("annotated record changed output: %s", got)
	}
	request.Files[1].Records = append([]SourceRecord{request.Files[1].Records[0]}, SourceRecord{recordType, []string{"00760061006c00750065", "0067006f005f005f0074007900700065", "d800"}})
	if _, err := packageSources(request, 1); err == nil || !strings.Contains(err.Error(), "ambiguous record labels") {
		t.Fatalf("ambiguous legacy record spellings were accepted: %v", err)
	}
}

func TestExportedRecordLabelsAreInjectiveUTF16(t *testing.T) {
	labels := []string{"", "_", "type", "go__type", "a-b", "a_minus_b", "P_value", "PX_", "1", "a1", "é", "💡", "*/"}
	seen := map[string]bool{}
	for _, label := range labels {
		var encoded strings.Builder
		for _, unit := range utf16.Encode([]rune(label)) {
			fmt.Fprintf(&encoded, "%04x", unit)
		}
		name, err := exportedRecordField(encoded.String())
		if err != nil || seen[name] || !strings.HasPrefix(name, "P") {
			t.Fatalf("invalid record label mapping: %q -> %q, %v", label, name, err)
		}
		seen[name] = true
	}
	for input, expected := range map[string]string{"d800": "PX_d800", "d801": "PX_d801", "d83ddca1": "PX_d83ddca1", "0074007900700065": "P_type"} {
		got, err := exportedRecordField(input)
		if err != nil || got != expected || seen[got] && input != "0074007900700065" && input != "d83ddca1" {
			t.Fatalf("UTF-16 identity changed: %s -> %s, %v", input, got, err)
		}
	}
	for _, input := range []string{"d80", "D800", "zzzz"} {
		if _, err := exportedRecordField(input); err == nil {
			t.Fatalf("invalid UTF-16 label accepted: %q", input)
		}
	}
}

func TestRecordAnnotationsDoNotClaimEqualTupleOrNativeLayouts(t *testing.T) {
	request := PackageRequest{BindRequest: BindRequest{PackagePath: "example/purescript", GoVersion: "go1.22", Arch: "arm64", Files: []SourceInput{
		{Owner: "generated/Record", Module: "Record", Path: "Record.go", Content: `package purescript
func MakeRecord() struct{V0 int64
/*gopurs:record-v1:1:00560030*/
} { return struct{V0 int64
/*gopurs:record-v1:1:00560030*/
}{V0:42} }
`},
		{Owner: "generated/Tuple", Module: "Tuple", Path: "Tuple.go", Content: `package purescript
func Tuple() struct{V0 int64} {return struct{V0 int64}{V0:42}}
`},
		{Owner: "ffi/Native", Module: "Native", Path: "Native_ffi.go", Content: `package purescript
type Native struct{V0 int64}
func MakeNative() Native {return Native{V0:42}}
`},
	}}, Entries: []SourceSymbol{{"generated/Tuple", "Tuple"}, {"ffi/Native", "MakeNative"}}}
	result, err := packageSources(request, 1)
	if err != nil {
		t.Fatal(err)
	}
	directory := packageEvidence(t)
	packagePut(t, directory, "go.mod", "module example\n\ngo 1.22\n")
	for _, file := range result.Files {
		packagePut(t, directory, "purescript/"+file.Path, file.Content)
	}
	packagePut(t, directory, "main.go", fmt.Sprintf(`package main
import("fmt"; tuples %q; native %q)
func main(){fmt.Print(tuples.Tuple().V0 + native.MakeNative().V0)}
`, result.Entries[0].Package, result.Entries[1].Package))
	if got := packageRun(t, directory, "unrelated-ABI", "run", "."); string(got) != "84" {
		t.Fatalf("unrelated layouts changed: %s", got)
	}
}

func TestPackagesParallelizePureVarsAndRegisterInits(t *testing.T) {
	directory := packageEvidence(t)
	packagePut(t, directory, "go.mod", "module gopurs/output\n\ngo 1.22\n")
	packagePut(t, directory, "gopurs_runtime/runtime.go", `package gopurs_runtime
import "unsafe"
type Value struct{ IntVal int64 }
type RecordShape struct{ Keys []string }
var StructGetters = map[uint64]func(unsafe.Pointer, string) Value{}
func Int(n int64) Value { return Value{IntVal: n} }
func InternRecordShape(keys []string) *RecordShape { return &RecordShape{Keys: keys} }
`)
	request := PackageRequest{
		BindRequest: BindRequest{
			PackagePath: "gopurs/output/purescript",
			GoVersion:   "go1.22",
			Arch:        "arm64",
			Files: []SourceInput{
				{
					Owner: "generated/ModA", Module: "ModA", Path: "ModA.go",
					Initializers: []SourceSymbol{{"generated/ModA", "register/Constructor_ModA_Box"}},
					Content: `package purescript
import (
	"unsafe"
	"gopurs/output/gopurs_runtime"
)
type Constructor_ModA_Box struct{ V0 int64 }
func init() {
	gopurs_runtime.StructGetters[1] = func(p unsafe.Pointer, k string) gopurs_runtime.Value {
		return gopurs_runtime.Int((*Constructor_ModA_Box)(p).V0)
	}
}
var ShapeA = gopurs_runtime.InternRecordShape([]string{"a"})
var ValA = gopurs_runtime.Int(10)
func GetA() int64 { _ = ShapeA; return ValA.IntVal }
`,
				},
				{
					Owner: "generated/ModB", Module: "ModB", Path: "ModB.go",
					Initializers: []SourceSymbol{{"generated/ModB", "register/Constructor_ModB_Box"}},
					Content: `package purescript
import (
	"unsafe"
	"gopurs/output/gopurs_runtime"
)
type Constructor_ModB_Box struct{ V0 int64 }
func init() {
	gopurs_runtime.StructGetters[2] = func(p unsafe.Pointer, k string) gopurs_runtime.Value {
		return gopurs_runtime.Int((*Constructor_ModB_Box)(p).V0)
	}
}
var ShapeB = gopurs_runtime.InternRecordShape([]string{"b"})
var ValB = gopurs_runtime.Int(32)
func GetB() int64 { _ = ShapeB; return ValB.IntVal }
`,
				},
			},
		},
		Entries: []SourceSymbol{{"generated/ModA", "GetA"}, {"generated/ModB", "GetB"}},
	}
	request.Exports = packageExports(t, directory, "unsafe", "gopurs/output/gopurs_runtime")
	result, err := packageSources(request, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Packages) < 2 {
		t.Fatalf("expected >= 2 independent packages, got %d: %+v", len(result.Packages), result.Packages)
	}
	pkgByName := map[string]GoPackage{}
	for _, pkg := range result.Packages {
		pkgByName[pkg.Name] = pkg
	}
	entryA := filepath.Base(result.Entries[0].Package)
	entryB := filepath.Base(result.Entries[1].Package)
	if entryA == entryB {
		t.Fatalf("expected ModA and ModB in distinct packages, both in %s", entryA)
	}
	// Neither module's entry package may depend on the other's.
	for _, dep := range pkgByName[entryA].Dependencies {
		if dep == entryB {
			t.Fatalf("ModA (%s) artificially depends on ModB (%s)", entryA, entryB)
		}
	}
	for _, dep := range pkgByName[entryB].Dependencies {
		if dep == entryA {
			t.Fatalf("ModB (%s) artificially depends on ModA (%s)", entryB, entryA)
		}
	}
	for _, file := range result.Files {
		packagePut(t, directory, "purescript/"+file.Path, file.Content)
	}
	packagePut(t, directory, "main.go", fmt.Sprintf(`package main
import (
	"fmt"
	"gopurs/output/gopurs_runtime"
	_ "gopurs/output/purescript/init_all"
	a %q
	b %q
)
func main() {
	fmt.Printf("%%d/%%d", a.GetA()+b.GetB(), len(gopurs_runtime.StructGetters))
}
`, result.Entries[0].Package, result.Entries[1].Package))
	if got := packageRun(t, directory, "parallel-init", "run", "."); string(got) != "42/2" {
		t.Fatalf("unexpected output: %s", got)
	}
}

func TestFastPackageSourcesMatchesTyped(t *testing.T) {
	directory := packageEvidence(t)
	packagePut(t, directory, "go.mod", "module gopurs/output\n\ngo 1.22\n")
	packagePut(t, directory, "gopurs_runtime/runtime.go", `package gopurs_runtime
import "unsafe"
type Value struct{ IntVal int64 }
type RecordShape struct{ Keys []string }
var StructGetters = map[uint64]func(unsafe.Pointer, string) Value{}
func Int(n int64) Value { return Value{IntVal: n} }
func InternRecordShape(keys []string) *RecordShape { return &RecordShape{Keys: keys} }
`)
	request := PackageRequest{
		BindRequest: BindRequest{
			PackagePath: "gopurs/output/purescript",
			GoVersion:   "go1.22",
			Arch:        "arm64",
			Files: []SourceInput{
				{
					Owner: "generated/ModA", Module: "ModA", Path: "ModA.go",
					Initializers: []SourceSymbol{{"generated/ModA", "register/Constructor_ModA_Box"}},
					Content: `package purescript
import (
	"fmt"
	"sync"
	"unsafe"
	"gopurs/output/gopurs_runtime"
)
type Constructor_ModA_Box[T any] struct{ V0 T }
func (b *Constructor_ModA_Box[T]) Peek() T { return b.V0 }
func init() {
	gopurs_runtime.StructGetters[1] = func(p unsafe.Pointer, k string) gopurs_runtime.Value {
		return gopurs_runtime.Int(1)
	}
}
var ShapeA = gopurs_runtime.InternRecordShape([]string{"a"})
var cache_ModA_val gopurs_runtime.Value
var once_ModA_val sync.Once
func Get_ModA_val() gopurs_runtime.Value {
	once_ModA_val.Do(func() { cache_ModA_val = gopurs_runtime.Int(helperA(10)) })
	return cache_ModA_val
}
func helperA(r int64) int64 {
	rec := struct{ P_x int64; P_type string }{P_x: r, P_type: fmt.Sprintf("%d", r)}
	return rec.P_x + 1
}
`,
				},
				{
					Owner: "generated/ModB", Module: "ModB", Path: "ModB.go",
					Content: `package purescript
import (
	"gopurs/output/gopurs_runtime"
)
func Call_ModB_use(x any) int64 {
	switch v := x.(type) {
	case *Constructor_ModA_Box[int64]:
		return v.Peek() + Get_ModA_val().IntVal
	default:
		_ = v
		return gopurs_runtime.Int(0).IntVal
	}
}
func Get_ModB_main() gopurs_runtime.Value {
	b := &Constructor_ModA_Box[int64]{V0: 31}
	return gopurs_runtime.Int(Call_ModB_use(b))
}
`,
				},
				{
					Owner: "ffi/ModFfi", Module: "ModFfi", Path: "ModFfi_ffi.go",
					Content: `package purescript
import "gopurs/output/gopurs_runtime"
type localHelper struct{ secret int64 }
func (h localHelper) read() int64 { return h.secret }
var FfiInit = initSideEffect()
func initSideEffect() int64 { return (localHelper{secret: 7}).read() }
func FfiUse() gopurs_runtime.Value { return gopurs_runtime.Int(FfiInit + Get_ModB_main().IntVal) }
`,
				},
			},
		},
		Entries: []SourceSymbol{{"generated/ModB", "Get_ModB_main"}},
	}

	// Fast path must succeed with ZERO Exports supplied!
	fast, ok, err := tryPackageSourcesFast(request, 1)
	if err != nil {
		t.Fatalf("tryPackageSourcesFast error: %v", err)
	}
	if !ok {
		t.Fatalf("expected tryPackageSourcesFast to succeed without go/types fallback")
	}

	// Typed path with real Go exports must produce byte-identical output!
	typedReq := request
	typedReq.Exports = packageExports(t, directory, "fmt", "sync", "unsafe", "gopurs/output/gopurs_runtime")
	typed, err := packageSourcesTyped(typedReq, 1)
	if err != nil {
		t.Fatalf("packageSourcesTyped error: %v", err)
	}
	if fast.PlanHash != typed.PlanHash {
		t.Fatalf("PlanHash mismatch: fast=%s typed=%s", fast.PlanHash, typed.PlanHash)
	}
	if len(fast.Files) != len(typed.Files) {
		t.Fatalf("file count mismatch: fast=%d typed=%d", len(fast.Files), len(typed.Files))
	}
	for i := range fast.Files {
		if fast.Files[i].Path != typed.Files[i].Path || fast.Files[i].Content != typed.Files[i].Content {
			t.Fatalf("file %d (%s vs %s) mismatch:\n--- FAST ---\n%s\n--- TYPED ---\n%s",
				i, fast.Files[i].Path, typed.Files[i].Path, fast.Files[i].Content, typed.Files[i].Content)
		}
	}
}

func TestPackageSourcesPruneDeadFastMatchesTyped(t *testing.T) {
	req := PackageRequest{
		BindRequest: BindRequest{
			PackagePath: "gopurs/output/purescript",
			GoVersion:   "go1.22",
			Arch:        "arm64",
			Files: []SourceInput{
				{
					Owner:  "generated/Lib",
					Module: "Lib",
					Path:   "Lib.go",
					Initializers: []SourceSymbol{
						{Owner: "generated/Lib", Name: "register/LiveType"},
						{Owner: "generated/Lib", Name: "register/DeadType"},
					},
					Content: `package purescript
type LiveType struct { V int }
func (x LiveType) Tag() int { return x.V }
func init() { _ = LiveType{} }
type DeadType struct { V int }
func (x DeadType) DeadTag() int { return x.V }
func init() { _ = DeadType{} }
func Call_Lib_used(x int) int { return LiveType{V: x}.V + FFI_used(x) }
var cache_Lib_used any
var once_Lib_used bool
func Get_Lib_used() any { if !once_Lib_used { once_Lib_used = true; cache_Lib_used = Call_Lib_used(1) }; return cache_Lib_used }
func Call_Lib_unused(x int) int { return DeadType{V: x}.V }
`,
				},
				{
					Owner:  "ffi/Lib",
					Module: "Lib",
					Path:   "Lib_ffi.go",
					Content: `package purescript
func ffiHelper(x int) int { return x + 1 }
func FFI_used(x int) int { return ffiHelper(x) }
func FFI_unused(x int) int { return x * 2 }
`,
				},
				{
					Owner:  "generated/Main",
					Module: "Main",
					Path:   "Main.go",
					Content: `package purescript
func Get_Main_main() any { return Call_Lib_used(41) }
`,
				},
			},
		},
		Entries:   []SourceSymbol{{Owner: "generated/Main", Name: "Get_Main_main"}},
		PruneDead: true,
	}
	fast, ok, err := tryPackageSourcesFast(req, 96)
	if err != nil || !ok {
		t.Fatalf("tryPackageSourcesFast failed: ok=%v err=%v", ok, err)
	}
	typed, err := packageSourcesTyped(req, 96)
	if err != nil {
		t.Fatalf("packageSourcesTyped failed: %v", err)
	}
	if fast.PlanHash != typed.PlanHash {
		t.Fatalf("PlanHash mismatch: fast=%s typed=%s", fast.PlanHash, typed.PlanHash)
	}
	var all strings.Builder
	for _, f := range fast.Files {
		all.WriteString(f.Content)
	}
	text := all.String()
	for _, want := range []string{"Get_Main_main", "Call_Lib_used", "LiveType", "func (x LiveType) Tag", "FFI_used", "ffiHelper"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing live symbol %q in pruned output:\n%s", want, text)
		}
	}
	for _, dead := range []string{"Get_Lib_used", "cache_Lib_used", "once_Lib_used", "Call_Lib_unused", "DeadType", "DeadTag", "FFI_unused"} {
		if strings.Contains(text, dead) {
			t.Fatalf("dead symbol %q survived pruning:\n%s", dead, text)
		}
	}
}

func TestEntryModuleIsolatedAndByteCapEnforcedAcrossSeenModules(t *testing.T) {
	// Main has an early helper (Rebox_Main) that runs before BigLib and marks
	// seenModules["Main"] = true, and Get_Main_main that depends on BigLib.
	// BigLib itself also has an early helper plus a >100KB body so both the
	// entry-module boundary and the byte cap must trigger even when
	// seenModules[mod] is already true.
	bigBody := strings.Repeat("\tx = x + 1\n", 12000) // ~120 KB
	req := PackageRequest{
		BindRequest: BindRequest{
			PackagePath: "example/purescript",
			GoVersion:   "go1.22",
			Arch:        "arm64",
			Files: []SourceInput{
				{
					Owner:  "generated/Main",
					Module: "Main",
					Path:   "Main.go",
					Content: `package purescript
func Rebox_Main_early(x int) int { return x }
func Get_Main_main() int { return Call_BigLib_heavy(Rebox_Main_early(1)) + Call_Other_leaf(2) }
`,
				},
				{
					Owner:   "generated/BigLib",
					Module:  "BigLib",
					Path:    "BigLib.go",
					Content: "package purescript\nfunc Rebox_BigLib_early(x int) int { return x }\nfunc Call_BigLib_heavy(x int) int {\n" + bigBody + "return x + Rebox_BigLib_early(1)\n}\n",
				},
				{
					Owner:  "generated/Other",
					Module: "Other",
					Path:   "Other.go",
					Content: `package purescript
func Rebox_Other_early(x int) int { return x }
func Call_Other_leaf(x int) int { return Call_BigLib_heavy(x) + Rebox_Other_early(1) }
`,
				},
			},
		},
		Entries:   []SourceSymbol{{Owner: "generated/Main", Name: "Get_Main_main"}},
		PruneDead: true,
	}
	res, err := PackageSources(req)
	if err != nil {
		t.Fatalf("PackageSources failed: %v", err)
	}
	entryPkg := ""
	for _, e := range res.Entries {
		if e.Symbol.Name == "Get_Main_main" {
			entryPkg = e.Package
		}
	}
	if entryPkg == "" {
		t.Fatal("missing entry placement for Get_Main_main")
	}
	bigPkg := ""
	otherPkg := ""
	for _, f := range res.Files {
		pkg := strings.SplitN(f.Path, "/", 2)[0]
		if strings.Contains(f.Content, "func Get_Main_main()") && strings.Contains(f.Content, "func Call_BigLib_heavy(") {
			t.Fatalf("entry Get_Main_main was merged with BigLib in package %s", pkg)
		}
		if strings.Contains(f.Content, "func Call_BigLib_heavy(") {
			bigPkg = pkg
		}
		if strings.Contains(f.Content, "func Call_Other_leaf(") {
			otherPkg = pkg
		}
	}
	if bigPkg == "" || otherPkg == "" || bigPkg == otherPkg {
		t.Fatalf("byte cap failed to split >100KB BigLib from Other: bigPkg=%q otherPkg=%q", bigPkg, otherPkg)
	}
}

func TestLargeProjectFanoutBucketsPreventFragmentation(t *testing.T) {
	// Build a synthetic >320-module project where alphabetical module names
	// alternate between high-fanout (>12 callers), mid-shared (6 callers), and
	// leaf (0 callers) modules. Fanout-bucket scheduling must keep high-fanout
	// and leaf modules coalesced instead of fragmenting on every alternation,
	// while still isolating mid-shared utilities from high-fanout packages.
	var files []SourceInput
	var mainCalls []string
	// 40 interleaved pairs: M_00_a (high-fanout, 20 callers), M_00_b (mid-shared, 6 callers)
	for i := 0; i < 40; i++ {
		hiMod := fmt.Sprintf("M_%02d_a", i)
		midMod := fmt.Sprintf("M_%02d_b", i)
		files = append(files,
			SourceInput{
				Owner:   "generated/" + hiMod,
				Module:  hiMod,
				Path:    hiMod + ".go",
				Content: fmt.Sprintf("package purescript\nfunc Call_%s_fn(x int) int { return x + %d }\n", hiMod, i),
			},
			SourceInput{
				Owner:   "generated/" + midMod,
				Module:  midMod,
				Path:    midMod + ".go",
				Content: fmt.Sprintf("package purescript\nfunc Call_%s_fn(x int) int { return x + %d }\n", midMod, i+100),
			},
		)
	}
	// 260 leaf modules calling the high-fanout and mid-shared modules
	for i := 0; i < 260; i++ {
		leafMod := fmt.Sprintf("M_%03d_z", i)
		hiIdx := i % 20 // each of first 20 hi mods gets 13 callers (>12); also call i%40
		hiIdx2 := (i + 20) % 40
		midIdx := i % 40 // 260/40 = 6..7 callers (mid-shared 4..12)
		files = append(files, SourceInput{
			Owner:  "generated/" + leafMod,
			Module: leafMod,
			Path:   leafMod + ".go",
			Content: fmt.Sprintf("package purescript\nfunc Call_%s_fn(x int) int { return Call_M_%02d_a_fn(x) + Call_M_%02d_a_fn(x) + Call_M_%02d_b_fn(x) }\n",
				leafMod, hiIdx, hiIdx2, midIdx),
		})
		mainCalls = append(mainCalls, fmt.Sprintf("Call_%s_fn(1)", leafMod))
	}
	files = append(files, SourceInput{
		Owner:   "generated/Main",
		Module:  "Main",
		Path:    "Main.go",
		Content: "package purescript\nfunc Get_Main_main() int { return " + strings.Join(mainCalls, " + ") + " }\n",
	})
	req := PackageRequest{
		BindRequest: BindRequest{
			PackagePath: "gopurs/output/purescript",
			GoVersion:   "go1.22",
			Arch:        "amd64",
			Files:       files,
		},
		Entries: []SourceSymbol{{Owner: "generated/Main", Name: "Get_Main_main"}},
	}
	res, err := PackageSources(req)
	if err != nil {
		t.Fatalf("PackageSources failed: %v", err)
	}
	// Without fanout-bucket scheduling, 40 alternating high/mid pairs + 260 leaves
	// shatter into 80+ micro-packages. With buckets, high-fanout coalesces into
	// ~1 package, leaves into ~1 package, and 40 mid-shared into ~20 packages.
	if len(res.Packages) > 35 {
		t.Fatalf("expected compact package count (<= 35), got %d packages for %d modules", len(res.Packages), len(files))
	}
	// Verify a mid-shared module is NOT merged into the same package as a high-fanout module.
	midPkg := ""
	hiPkg := ""
	for _, f := range res.Files {
		pkg := strings.SplitN(f.Path, "/", 2)[0]
		if strings.Contains(f.Content, "func Call_M_00_b_fn(") {
			midPkg = pkg
		}
		if strings.Contains(f.Content, "func Call_M_00_a_fn(") {
			hiPkg = pkg
		}
	}
	if midPkg == "" || hiPkg == "" || midPkg == hiPkg {
		t.Fatalf("expected mid-shared M_00_b isolated from high-fanout M_00_a: midPkg=%q hiPkg=%q", midPkg, hiPkg)
	}
}
