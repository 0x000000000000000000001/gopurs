package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopurs/c1c"
)

func TestSessionFFIValidationUsesSelectedEntries(t *testing.T) {
	for _, layout := range []string{"gopurs/monolithic-v1", packageLayout} {
		t.Run(layout, func(t *testing.T) {
			_, result, state := driverFixture(t)
			state.Spec.Options = append(state.Spec.Options, Setting{Name: "go-layout", Value: layout})
			var err error
			state.Snapshot, err = snapshot(state.Spec)
			if err != nil {
				t.Fatal(err)
			}
			modules := []SourceModule{{Name: "App.Main", Path: "src/App/Main.purs", HasForeign: true}}
			if err := planSession(result.Stage, &state, modules, &result); err != nil {
				t.Fatal(err)
			}
			put(t, filepath.Join(result.Output, "purescript/App_Main.go"), `package purescript
func Get_App_Main_main() { Missing() }
func Get_App_Main_unused() {}
`)
			put(t, filepath.Join(result.Output, "purescript/App_Main_ffi.go"), `package purescript
import "example.invalid/native-dependency"
`+c1c.MissingFFIMarker+`{"binding":"Missing","module":"App.Main","symbol":"missing","path":"src/App/Main.go"}
var Missing = func() { panic("FFI not implemented: missing") }
`)
			err = validateSessionFFI(result.Stage, state, []string{"App.Main"})
			if err == nil || !strings.Contains(err.Error(), "App.Main") || !strings.Contains(err.Error(), "missing") {
				t.Fatalf("reachable missing FFI accepted: %v", err)
			}
			if strings.Contains(err.Error(), "incremental cache:") {
				t.Fatalf("source error classified as a cache failure: %v", err)
			}
			if err := validateSessionFFI(result.Stage, state, nil); err != nil {
				t.Fatalf("missing FFI blocked a build without an explicit entry: %v", err)
			}
			put(t, filepath.Join(result.Output, "purescript/App_Main.go"), `package purescript
func Get_App_Main_main() {}
func Unreachable() { Missing() }
`)
			if err := validateSessionFFI(result.Stage, state, []string{"App.Main"}); err != nil {
				t.Fatalf("unused FFI or unavailable native import blocked the build: %v", err)
			}
		})
	}
}

func TestSessionFFIValidationKeepsUnneededSourcesLazy(t *testing.T) {
	stage, state, _ := lazyModuleFixture(t)
	if err := validateSessionFFI(stage, state, []string{"Main"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(stage, "output/purescript/Main.go")); !os.IsNotExist(err) {
		t.Fatalf("validation without missing FFI materialized generated source: %v", err)
	}
	if _, err := os.Stat(filepath.Join(stage, "output/purescript/Main_ffi.go")); err != nil {
		t.Fatalf("cached FFI source was not inspected: %v", err)
	}
}

func TestSessionFFIValidationTraversesRestoredSources(t *testing.T) {
	stage, state, _ := lazyModuleFixture(t)
	state.Modules = append(state.Modules, SourceModule{Name: "Entry", Path: "src/Entry.purs"})
	put(t, filepath.Join(stage, "output/purescript/Entry.go"), `package purescript
func Get_Entry_main() { Use() }
`)
	// The cached Main module calls Foreign. Only the entry and missing stub
	// are fresh, so validation must read the restored declaration to connect them.
	put(t, filepath.Join(stage, "output/purescript/Main_ffi.go"), `package purescript
`+c1c.MissingFFIMarker+`{"binding":"Foreign","module":"Main","symbol":"foreign","path":"src/Main.go"}
var Foreign = func() int { panic("FFI not implemented: foreign") }
`)
	err := validateSessionFFI(stage, state, []string{"Entry"})
	if err == nil || !strings.Contains(err.Error(), "Main") || !strings.Contains(err.Error(), "foreign") {
		t.Fatalf("restored call to missing FFI escaped validation: %v", err)
	}
	if _, err := os.Stat(filepath.Join(stage, "output/purescript/Main.go")); err != nil {
		t.Fatalf("cached generated source was not inspected: %v", err)
	}
}

func TestSessionFFIValidationFastPathDelta(t *testing.T) {
	_, result, state := driverFixture(t)
	state.Spec.Options = append(state.Spec.Options, Setting{Name: "go-layout", Value: packageLayout})
	var err error
	state.Snapshot, err = snapshot(state.Spec)
	if err != nil {
		t.Fatal(err)
	}
	modules := []SourceModule{
		{Name: "App.Main", Path: "src/App/Main.purs", HasForeign: false},
		{Name: "Lib.Stub", Path: "src/Lib/Stub.purs", HasForeign: true},
	}
	state.Count = len(modules)
	if err := planSession(result.Stage, &state, modules, &result); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(result.Output, "purescript/App_Main.go"), `package purescript
func Get_App_Main_main() int { return 1 }
`)
	put(t, filepath.Join(result.Output, "purescript/Lib_Stub.go"), `package purescript
func Lib_Helper() { Missing() }
`)
	put(t, filepath.Join(result.Output, "purescript/Lib_Stub_ffi.go"), `package purescript
`+c1c.MissingFFIMarker+`{"binding":"Missing","module":"Lib.Stub","symbol":"missing","path":"src/Lib/Stub.go"}
var Missing = func() { panic("FFI not implemented: missing") }
`)
	if err := validateSessionFFI(result.Stage, state, []string{"App.Main"}); err != nil {
		t.Fatalf("initial validation failed: %v", err)
	}
	cacheRoot := cacheDirectory(state.Spec)
	if _, err := os.Stat(filepath.Join(cacheRoot, "ffi-valid-v1.json")); err != nil {
		t.Fatalf("expected ffi-valid-v1.json to be written: %v", err)
	}
	// Clean 1-file edit on App.Main: must succeed via fast path even if ffi-reach-v2.json is absent.
	_ = os.Remove(filepath.Join(cacheRoot, "ffi-reach-v2.json"))
	put(t, filepath.Join(result.Output, "purescript/App_Main.go"), `package purescript
func Get_App_Main_main() int { return 2 }
func ExtraSafe() int { return 3 }
`)
	if err := validateSessionFFI(result.Stage, state, []string{"App.Main"}); err != nil {
		t.Fatalf("clean delta edit failed fast validation: %v", err)
	}
	if _, err := os.Stat(filepath.Join(cacheRoot, "ffi-reach-v2.json")); !os.IsNotExist(err) {
		t.Fatalf("clean delta edit should not have re-written ffi-reach-v2.json")
	}
	// Transitive call to unsafe Lib_Helper must fall back and catch the missing stub!
	put(t, filepath.Join(result.Output, "purescript/App_Main.go"), `package purescript
func Get_App_Main_main() { Lib_Helper() }
`)
	err = validateSessionFFI(result.Stage, state, []string{"App.Main"})
	if err == nil || !strings.Contains(err.Error(), "Lib.Stub") || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("transitive missing FFI escaped fast validation: %v", err)
	}
	// Removing the entry function must fall back and report missing entry.
	put(t, filepath.Join(result.Output, "purescript/App_Main.go"), `package purescript
func Other() int { return 0 }
`)
	err = validateSessionFFI(result.Stage, state, []string{"App.Main"})
	if err == nil || !strings.Contains(err.Error(), "missing Go entry") {
		t.Fatalf("removed entry escaped fast validation: %v", err)
	}
}

func TestFFIResolverAbsoluteDirAndNestedModulePath(t *testing.T) {
	workspace := t.TempDir()
	absFfiDir := t.TempDir()
	ffiBody := "package ffi\nfunc MixNative(a, b int64) int64 { return a + b }\n"
	put(t, filepath.Join(absFfiDir, "Fuzz/Foreign.go"), ffiBody)

	resolver := ffiResolver{
		workspace: workspace,
		observed:  map[string]observation{},
	}
	found, exists, err := resolver.resolve(SourceModule{Name: "Fuzz.Foreign", Path: "src/Fuzz/Foreign.purs", HasForeign: true}, absFfiDir)
	if err != nil {
		t.Fatalf("resolve with absolute ffiDir failed: %v", err)
	}
	if !exists || found.fingerprint.State != "file" {
		t.Fatalf("expected absolute --ffi nested path Fuzz/Foreign.go to resolve, got exists=%v state=%s", exists, found.fingerprint.State)
	}

	roots := collectPruneFFIRoots(workspace, absFfiDir)
	data := readPruneFFI(workspace, "Fuzz.Foreign", "src/Fuzz/Foreign.purs", roots)
	if string(data) != ffiBody {
		t.Fatalf("readPruneFFI with absolute ffiDir failed: got %q", string(data))
	}
}
