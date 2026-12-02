package c1c

import (
	"os"
	"os/exec"
	"path/filepath"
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

func TestPruneRealRuntimeCompilesAndDropsUnusedSubsystems(t *testing.T) {
	rtPath := filepath.Join("..", "..", "runtime", "runtime.go")
	rtSrc, err := os.ReadFile(rtPath)
	if err != nil {
		t.Fatalf("read runtime.go: %v", err)
	}
	simdSrc, err := os.ReadFile(filepath.Join("..", "..", "runtime", "simd_generic.go"))
	if err != nil {
		t.Fatalf("read simd_generic.go: %v", err)
	}

	// Minimal app using only basic Value/Int/Apply/Func/EventLoopWait — no OrdMap, no Aff, no SIMD, no reflect.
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
