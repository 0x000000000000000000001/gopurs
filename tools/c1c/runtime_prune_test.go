package c1c

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestCollectRuntimeRefs(t *testing.T) {
	src := []byte(`package purescript

import (
	r "gopurs/output/gopurs_runtime"
	"fmt"
)

func f() r.Value {
	fmt.Println(r.Int(1))
	return r.Apply(r.Func(func(x r.Value) r.Value { return x }), r.True)
}
`)
	res, err := CollectRuntimeRefs("f.go", src)
	if err != nil {
		t.Fatal(err)
	}
	if res.Unsafe {
		t.Fatal("unexpected unsafe")
	}
	got := strings.Join(res.Symbols, ",")
	want := "Apply,Func,Int,True,Value"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	dotSrc := []byte("package p\nimport . \"gopurs/output/gopurs_runtime\"\nvar x = Int(1)\n")
	dotRes, err := CollectRuntimeRefs("dot.go", dotSrc)
	if err != nil || !dotRes.Unsafe {
		t.Fatalf("dot import must mark Unsafe: %+v, %v", dotRes, err)
	}

	compSrc := []byte("package p\nimport \"gopurs/output/custom_companion\"\nvar _ = custom_companion.X\n")
	compRes, err := CollectRuntimeRefs("comp.go", compSrc)
	if err != nil || !compRes.Unsafe {
		t.Fatalf("local companion import must mark Unsafe: %+v, %v", compRes, err)
	}
}

func readAssembledRuntime(t *testing.T) []byte {
	t.Helper()
	rtDir := filepath.Join("..", "..", "runtime")
	entries, err := os.ReadDir(rtDir)
	if err != nil {
		t.Fatalf("read runtime dir: %v", err)
	}
	var names []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || name == "simd_asm.go" || name == "simd_generic.go" {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	importSet := map[string]struct{}{}
	var bodies []string
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(rtDir, name))
		if err != nil {
			t.Fatalf("read runtime/%s: %v", name, err)
		}
		lines := strings.Split(string(data), "\n")
		i := 0
		for i < len(lines) && (strings.TrimSpace(lines[i]) == "" || strings.HasPrefix(strings.TrimSpace(lines[i]), "//")) {
			i++
		}
		i++ // skip package gopurs_runtime
		for i < len(lines) {
			trimmed := strings.TrimSpace(lines[i])
			if trimmed == "" {
				i++
				continue
			}
			if strings.HasPrefix(trimmed, "import \"") {
				importSet[strings.TrimPrefix(trimmed, "import ")] = struct{}{}
				i++
				continue
			}
			if trimmed == "import (" {
				i++
				for i < len(lines) && strings.TrimSpace(lines[i]) != ")" {
					spec := strings.TrimSpace(lines[i])
					if spec != "" && !strings.HasPrefix(spec, "//") {
						importSet[spec] = struct{}{}
					}
					i++
				}
				i++
				continue
			}
			break
		}
		bodies = append(bodies, strings.TrimSpace(strings.Join(lines[i:], "\n")))
	}
	var imports []string
	for spec := range importSet {
		imports = append(imports, spec)
	}
	sort.Strings(imports)
	var out strings.Builder
	out.WriteString("package gopurs_runtime\n\nimport (\n")
	for _, spec := range imports {
		out.WriteString("\t" + spec + "\n")
	}
	out.WriteString(")\n\n")
	out.WriteString(strings.Join(bodies, "\n\n"))
	out.WriteByte('\n')
	return []byte(out.String())
}

func TestPruneRealRuntimeCompilesAndDropsUnusedSubsystems(t *testing.T) {
	rtSrc := readAssembledRuntime(t)
	simdSrc, err := os.ReadFile(filepath.Join("..", "..", "runtime", "simd_generic.go"))
	if err != nil {
		t.Fatalf("read simd_generic.go: %v", err)
	}

	// Minimal app using only basic Value/Int/Apply/Func/EventLoopWait: no OrdMap, no Aff, no SIMD, no reflect.
	res, err := PruneRuntime(rtSrc, [][]byte{simdSrc}, []string{"Value", "Int", "Func", "Apply", "EventLoopWait"}, nil, false)
	if err != nil {
		t.Fatalf("PruneRuntime failed: %v", err)
	}
	if res.KeepSimd {
		t.Fatal("expected SIMD files to be pruned for minimal app")
	}
	outStr := string(res.Source)
	if strings.Contains(outStr, `"reflect"`) || strings.Contains(outStr, `"context"`) {
		t.Fatalf("expected unused heavy stdlib imports (reflect/context) to be dropped")
	}
	if strings.Contains(outStr, "OrdMapUnionInt") || strings.Contains(outStr, "AnyVal()") {
		t.Fatalf("expected unused OrdMap/AnyVal subsystem to be pruned")
	}
	if strings.Contains(outStr, "ParForRanges") || strings.Contains(outStr, "ParJoin2") || strings.Contains(outStr, "ParJoinN") || strings.Contains(outStr, "ParAffThunk") {
		t.Fatalf("expected unused auto-par / fork-join runtime helpers to be pruned")
	}
	if len(res.Source) > len(rtSrc)/6 {
		t.Fatalf("expected dramatic size reduction with method pruning: pruned=%d bytes vs full=%d bytes", len(res.Source), len(rtSrc))
	}
	t.Logf("minimal runtime pruned: %d/%d units, %d -> %d bytes (%.1f%% reduction)",
		res.Kept, res.Total, len(rtSrc), len(res.Source), 100.0*(1.0-float64(len(res.Source))/float64(len(rtSrc))))

	// Verify the pruned package actually compiles with `go build`!
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module test/pruned\n\ngo 1.22\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "gopurs_runtime"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "gopurs_runtime", "runtime.go"), res.Source, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "build", "./gopurs_runtime")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("pruned runtime failed go build: %v\n%s", err, string(out))
	}

	// Verify SIMD is retained when a SIMD symbol (or caller) is rooted, AND that
	// runtime symbols referenced by simd_asm.go / simd_generic.go (like DecodeStringCodePoint)
	// are kept so `go build` succeeds with all SIMD companions present.
	simdAsmSrc, err := os.ReadFile(filepath.Join("..", "..", "runtime", "simd_asm.go"))
	if err != nil {
		t.Fatal(err)
	}
	simdRes, err := PruneRuntime(rtSrc, [][]byte{simdAsmSrc, simdSrc}, []string{"Value", "SumInt32"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if !simdRes.KeepSimd {
		t.Fatal("expected KeepSimd=true when SumInt32 is referenced")
	}
	simdDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(simdDir, "go.mod"), []byte("module test/pruned\n\ngo 1.22\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(simdDir, "gopurs_runtime"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(simdDir, "gopurs_runtime", "runtime.go"), simdRes.Source, 0600); err != nil {
		t.Fatal(err)
	}
	for _, extra := range []string{"simd_asm.go", "simd_generic.go", "simd_arm64.s", "simd_amd64.s"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "runtime", extra))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(simdDir, "gopurs_runtime", extra), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	simdCmd := exec.Command("go", "build", "./gopurs_runtime")
	simdCmd.Dir = simdDir
	simdCmd.Env = append(os.Environ(), "GOWORK=off")
	if out, err := simdCmd.CombinedOutput(); err != nil {
		t.Fatalf("pruned runtime with SIMD failed go build: %v\n%s", err, string(out))
	}
}

func TestCollectRuntimeRefsScannerMatchesAST(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{
			name: "selectors-methods-interfaces-chained",
			src: `package p
import (
	r "gopurs/output/gopurs_runtime"
	"fmt"
	s "strings"
)
type Iface interface {
	ExportedMethod(int) r.Value
	unexported(string)
	Nested(struct{ X int })
}
type Box struct { r struct{ Exported int } }
func f(b Box, x r.Value) any {
	_ = fmt.Sprintf("r.FakeInString %v", ` + "`r.FakeInRaw`" + `)
	// r.FakeInComment
	_ = s.Contains("a", "b")
	_ = b.r.Exported
	_ = x.AnyVal()
	_ = func() r.Value { return r.Int(1) }().AsInt()
	return r.Apply(r.Func(func(v r.Value) r.Value { return v }), r.True)
}
`,
		},
		{
			name: "reflect-all-methods",
			src: `package p
import (
	"reflect"
	"gopurs/output/gopurs_runtime"
)
func g(x gopurs_runtime.Value) any { return reflect.TypeOf(x.AnyVal()) }
`,
		},
		{
			name: "dot-import-unsafe",
			src:  "package p\nimport . \"gopurs/output/gopurs_runtime\"\nvar x = Int(1)\n",
		},
		{
			name: "companion-unsafe",
			src:  "package p\nimport \"gopurs/output/custom\"\nvar x = custom.Y\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, gotErr := CollectRuntimeRefs(tc.name+".go", []byte(tc.src))
			want, wantErr := collectRuntimeRefsAST(tc.name+".go", []byte(tc.src))
			if (gotErr != nil) != (wantErr != nil) {
				t.Fatalf("err mismatch: got %v, want %v", gotErr, wantErr)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("scanner vs AST mismatch:\ngot:  %+v\nwant: %+v", got, want)
			}
		})
	}
}

func TestRuntimeIndexDiskCacheParity(t *testing.T) {
	rtSrc := readAssembledRuntime(t)
	simdSrc, err := os.ReadFile(filepath.Join("..", "..", "runtime", "simd_generic.go"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOPURS_DISABLE_STAT_CACHE", "1")
	runtimeIndexMu.Lock()
	runtimeIndexCache = map[string]*runtimeIndex{}
	runtimeIndexMu.Unlock()
	fresh, err := PruneRuntime(rtSrc, [][]byte{simdSrc}, []string{"Value", "Int", "Func", "Apply"}, []string{"AnyVal"}, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOPURS_DISABLE_STAT_CACHE", "")
	runtimeIndexMu.Lock()
	runtimeIndexCache = map[string]*runtimeIndex{}
	runtimeIndexMu.Unlock()
	if _, err := PruneRuntime(rtSrc, [][]byte{simdSrc}, []string{"Value", "Int", "Func", "Apply"}, []string{"AnyVal"}, false); err != nil {
		t.Fatal(err)
	}
	// Clear in-memory cache so the second call loads strictly from disk cache.
	runtimeIndexMu.Lock()
	runtimeIndexCache = map[string]*runtimeIndex{}
	runtimeIndexMu.Unlock()
	cached, err := PruneRuntime(rtSrc, [][]byte{simdSrc}, []string{"Value", "Int", "Func", "Apply"}, []string{"AnyVal"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if string(fresh.Source) != string(cached.Source) || fresh.KeepSimd != cached.KeepSimd || fresh.Kept != cached.Kept || fresh.Total != cached.Total {
		t.Fatalf("disk-cached runtime index diverged from fresh parse: fresh=(%d/%d, simd=%v, len=%d) cached=(%d/%d, simd=%v, len=%d)",
			fresh.Kept, fresh.Total, fresh.KeepSimd, len(fresh.Source), cached.Kept, cached.Total, cached.KeepSimd, len(cached.Source))
	}
}
