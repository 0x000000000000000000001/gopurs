package main

import (
	"bytes"
	"encoding/json"
	"go/importer"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func TestPackageSourcesUseFrozenReferencesAndFreshOutput(t *testing.T) {
	stage, state, prior := lazyModuleFixture(t)
	files, err := packageSources(stage, state)
	if err != nil || len(files) != 2 {
		t.Fatalf("source references: %v %v", files, err)
	}
	for i, file := range files {
		if file.SHA256 != prior.modules["Main"].Sources[i].Raw.SHA256 {
			t.Fatalf("source hash did not come from the frozen manifest: %+v", file)
		}
		if _, err := os.Stat(file.Source); !os.IsNotExist(err) {
			t.Fatalf("source reference materialized %s: %v", file.Path, err)
		}
	}
	fresh := "package purescript\nfunc Use() int { return 17 }\n"
	put(t, files[0].Source, fresh)
	files, err = packageSources(stage, state)
	if err != nil || files[0].SHA256 != digest([]byte(fresh)) {
		t.Fatalf("fresh output lost to the prior source: %v", err)
	}
	ffi, err := readPackageSource(stage, state, files[1])
	if err != nil || digest(ffi) != files[1].SHA256 {
		t.Fatalf("FFI materialization: %v", err)
	}
	if _, err := os.Stat(filepath.Join(stage, "prior/Main/module.go")); !os.IsNotExist(err) {
		t.Fatalf("materialized an unrelated module: %v", err)
	}
	put(t, files[0].Source, fresh+"// changed after inventory\n")
	if _, err := readPackageSource(stage, state, files[0]); err == nil {
		t.Fatal("accepted source changed after inventory")
	}
}

func TestPackageSourceReferencesStillRejectCorruptMaterialization(t *testing.T) {
	t.Setenv(packPublication, "0")
	stage, state, prior := lazyModuleFixture(t)
	files, err := packageSources(stage, state)
	if err != nil {
		t.Fatal(err)
	}
	object := prior.modules["Main"].Sources[0].Object
	put(t, filepath.Join(prior.store.cache, "objects", object.SHA256), "corrupt")
	if _, err := readPackageSource(stage, state, files[0]); err == nil {
		t.Fatal("materialized a corrupt referenced source")
	}
	if _, err := os.Stat(files[0].Source); !os.IsNotExist(err) {
		t.Fatalf("corrupt source reached the planner: %v", err)
	}
	state.Modules = append(state.Modules, SourceModule{Name: "Unknown"})
	if _, err := packageSources(stage, state); err == nil {
		t.Fatal("invented a reference for an unknown module")
	}
}

func TestLazyPackagePlannerMaterializesSourcesOnFallback(t *testing.T) {
	stage, state, _ := lazyModuleFixture(t)
	put(t, filepath.Join(stage, "output/gopurs_runtime/runtime.go"), "package gopurs_runtime\n")
	var response SessionResponse
	if err := preparePackageSession(stage, &state, nil, &response); err != nil {
		t.Fatal(err)
	}
	if response.Status != "packages-ready" {
		t.Fatalf("expected ordinary planner fallback, got %s", response.Status)
	}
	request, err := readPackageRequest(response.PackageRequest)
	if err != nil || len(request.Files) != 2 {
		t.Fatalf("planner request: %v", err)
	}
	for _, file := range request.Files {
		data, err := os.ReadFile(file.Source)
		if err != nil || digest(data) != file.SHA256 {
			t.Fatalf("full planner lacks verified source %s: %v", file.Path, err)
		}
	}
}

func TestPackageLayoutSplitMergeRemovalAndMigration(t *testing.T) {
	f := newFixture(t)
	const a = "p_11111111111111111111111111111111"
	const b = "p_22222222222222222222222222222222"
	previous := map[string]bool{}
	var lock os.FileInfo
	for _, step := range []string{"monolithic", "split", "coalesced", "split", "merge", "coalesced", "removed", "monolithic"} {
		f.req.Outputs = nil
		add := func(kind, module, path string) {
			source := filepath.Join("stage", filepath.FromSlash(path))
			put(t, filepath.Join(f.root, source), "// "+step+" "+kind+"\n")
			f.req.Outputs = append(f.req.Outputs, StagedOutput{Path: path, Kind: kind, Module: module, Source: source})
		}
		add("runtime", "", "gopurs_runtime/runtime.go")
		if step == "monolithic" {
			add("module", "Main", "purescript/Main.go")
			add("ffi", "Main", "purescript/Main_ffi.go")
		} else {
			add("package-init", "", "purescript/init_all/init.go")
			add("package-init", "", "purescript/init_external/init.go")
			if step == "coalesced" {
				for _, provider := range []string{a, b} {
					add("package", "", "purescript/"+provider+"/0_gopurs_package.go")
					add("order", "", "purescript/"+provider+"/zz_gopurs_order.go")
				}
			} else if step != "removed" {
				provider := a
				if step == "merge" {
					provider = b
				}
				add("package", "Main", "purescript/"+provider+"/Main.go")
				add("ffi-package", "Main", "purescript/"+b+"/Main_ffi.go")
				add("order", "", "purescript/"+b+"/zz_gopurs_order.go")
				if provider != b {
					add("order", "", "purescript/"+a+"/zz_gopurs_order.go")
				}
			}
		}
		result := publish(t, f)
		lookup(t, f, "hit")
		current := map[string]bool{}
		for _, file := range result.Manifest.Outputs {
			current[file.Path] = true
		}
		for file := range previous {
			if !current[file] {
				if _, err := os.Stat(filepath.Join(f.s.root, file)); !os.IsNotExist(err) {
					t.Fatalf("%s retained %s: %v", step, file, err)
				}
			}
		}
		previous = current
		currentLock, err := os.Stat(filepath.Join(f.s.cache, "write.lock"))
		if err != nil {
			t.Fatal(err)
		}
		if lock == nil {
			lock = currentLock
			put(t, filepath.Join(f.s.root, "go.mod"), "module gopurs/output\n\ngo 1.22\n// external\n")
			put(t, filepath.Join(f.s.root, "go.sum"), "external module sums\n")
			put(t, filepath.Join(f.s.root, "purescript", a, "external.txt"), "external content\n")
		} else if !os.SameFile(lock, currentLock) {
			t.Fatal("layout migration replaced the lock")
		}
		for file, expected := range map[string]string{"go.mod": "module gopurs/output\n\ngo 1.22\n// external\n", "go.sum": "external module sums\n", "purescript/" + a + "/external.txt": "external content\n"} {
			data, err := os.ReadFile(filepath.Join(f.s.root, file))
			if err != nil || string(data) != expected {
				t.Fatalf("external %s: %s %v", file, data, err)
			}
		}
		replayed := publish(t, f)
		if !reflect.DeepEqual(result.Manifest, replayed.Manifest) {
			t.Fatal("identical layout publication changed the manifest")
		}
	}
}

func TestPackageExportsFreezeNativeAndReplacementSources(t *testing.T) {
	t.Setenv("GOCACHE", t.TempDir())
	t.Setenv("GOFLAGS", "")
	spec, response, state := driverFixture(t)
	put(t, filepath.Join(spec.Output, "go.mod"), "module gopurs/output\n\ngo 1.22\nrequire example/offset v0.0.0\nreplace example/offset => ../offset\n")
	put(t, filepath.Join(spec.Workspace, "offset/go.mod"), "module example/offset\n\ngo 1.22\n")
	put(t, filepath.Join(spec.Workspace, "offset/offset.go"), "package offset\nfunc Value() int64 {return 0}\n")
	put(t, filepath.Join(spec.Workspace, "offset/unused/unused.go"), "package unused\nimport _ \"gopurs/output/not-a-dependency\"\n")
	put(t, filepath.Join(spec.Output, "native/native.go"), "package native\nimport \"gopurs/output/transitive\"\nfunc Offset() int64 {return transitive.Value()}\n")
	put(t, filepath.Join(spec.Output, "transitive/value.go"), "package transitive\nimport \"example/offset\"\nfunc Value() int64 {return offset.Value()}\n")
	put(t, filepath.Join(spec.Output, "native/native_test.go"), "package native\nimport _ \"gopurs/output/not-a-test-dependency\"\n")
	state.Spec.Options = append(state.Spec.Options, Setting{"go-layout", packageLayout})
	if err := packageToolchain(&state.Spec); err != nil {
		t.Fatal(err)
	}
	var err error
	state.Snapshot, err = snapshot(state.Spec)
	if err != nil {
		t.Fatal(err)
	}
	if err := planSession(response.Stage, &state, []SourceModule{{Name: "Main", Path: "src/Main.purs"}}, &response); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(response.Output, "gopurs_runtime/runtime.go"), "package gopurs_runtime\n")
	put(t, filepath.Join(response.Output, "purescript/Main.go"), "package purescript\nimport \"gopurs/output/native\"\nfunc Value() int64 {return native.Offset()}\n")
	if err := preparePackageSession(response.Stage, &state, nil, &response); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(response.PackageRequest)
	if err != nil {
		t.Fatal(err)
	}
	var request packageFileRequest
	if err := strictJSON(data, &request); err != nil {
		t.Fatal(err)
	}
	exports := map[string][]byte{}
	for _, export := range request.Exports {
		data, err := os.ReadFile(export.Source)
		if err != nil || digest(data) != export.SHA256 {
			t.Fatalf("unfrozen export: %s %v", export.Path, err)
		}
		exports[export.Path] = data
	}
	read := importer.ForCompiler(token.NewFileSet(), "gc", func(path string) (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(exports[path])), nil
	})
	pkg, err := read.Import("gopurs/output/native")
	if err != nil || pkg.Scope().Lookup("Offset").Type().String() != "func() int64" {
		t.Fatalf("native exports changed: %v", err)
	}
	if strings.Contains(string(data), "func Value()") || len(request.Files) != 1 {
		t.Fatal("Go bodies leaked into the compact host request")
	}
	// A subsequent executable build uses this same GOCACHE. Export-only
	// archives must not masquerade as ordinary compiled packages during linking.
	workspace := filepath.Join(response.Stage, "go-exports")
	put(t, filepath.Join(workspace, "main.go"), "package main\nimport \"gopurs/output/native\"\nfunc main() {if native.Offset() != 0 {panic(\"native result changed\")}}\n")
	if _, err := packageGoCommand(workspace, "run", "-p=1", "./main.go"); err != nil {
		t.Fatalf("normal build after export acquisition: %v", err)
	}
	previous := state.Snapshot.Key
	put(t, filepath.Join(spec.Workspace, "offset/offset.go"), "package offset\nfunc Value() int {return 0}\n")
	next, err := snapshot(state.Spec)
	if err != nil || next.Key == previous {
		t.Fatalf("local replacement edit not observed: %v", err)
	}
	frozen := filepath.Join(response.Stage, "go-replacements", digest([]byte("example/offset")), "offset.go")
	content, err := os.ReadFile(frozen)
	if err != nil || !strings.Contains(string(content), "Value() int64") {
		t.Fatalf("external edit changed consumed bytes: %v", err)
	}
}

func TestPackageExportsPreserveExplicitCompilerFlags(t *testing.T) {
	t.Setenv("GOFLAGS", "-gcflags=all=-gopurs-invalid-compiler-flag")
	spec, response, state := driverFixture(t)
	put(t, filepath.Join(spec.Output, "go.mod"), "module gopurs/output\n\ngo 1.22\n")
	state.Spec.Options = append(state.Spec.Options, Setting{"go-layout", packageLayout})
	if err := packageToolchain(&state.Spec); err != nil {
		t.Fatal(err)
	}
	var err error
	state.Snapshot, err = snapshot(state.Spec)
	if err != nil {
		t.Fatal(err)
	}
	if err := planSession(response.Stage, &state, []SourceModule{{Name: "Main", Path: "src/Main.purs"}}, &response); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(response.Output, "gopurs_runtime/runtime.go"), "package gopurs_runtime\nfunc Value() int64 {return 0}\n")
	put(t, filepath.Join(response.Output, "purescript/Main.go"), "package purescript\nimport \"gopurs/output/gopurs_runtime\"\nfunc Value() int64 {return gopurs_runtime.Value()}\n")
	err = preparePackageSession(response.Stage, &state, nil, &response)
	if err == nil || !strings.Contains(err.Error(), "gopurs-invalid-compiler-flag") {
		t.Fatalf("explicit compiler flags were discarded: %v", err)
	}
}

func TestPackagePublicationRetiresUnreachableObjects(t *testing.T) {
	spec, result, state, sources := packageModuleFixture(t)
	s := store{root: spec.Output, cache: filepath.Join(spec.Output, ".gopurs-cache")}
	before, why := s.readManifest()
	if before == nil {
		t.Fatal(why)
	}
	lock, err := os.Stat(filepath.Join(s.cache, "write.lock"))
	if err != nil {
		t.Fatal(err)
	}
	orphan, err := s.putObject([]byte("obsolete generated object"))
	if err != nil {
		t.Fatal(err)
	}
	// Another build has already frozen its inputs before this publication.
	frozen := t.TempDir()
	if err := os.Mkdir(filepath.Join(frozen, "prior"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := freezeModuleCache(frozen, state, false, &result); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(s.cache, "objects", "external-note.txt"), "retained note")
	put(t, filepath.Join(result.Output, "purescript/Main.go"), sources["module"]+"// next generation\n")
	if err := publishSession(result.Stage, state, SessionRequest{ModuleCache: true}, &result); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(s.cache, "objects", orphan.SHA256)); !os.IsNotExist(err) {
		t.Fatalf("obsolete object survived successful package publication: %v", err)
	}
	for _, source := range before.Modules[0].Sources {
		if source.Kind == "module" {
			if _, err := os.Stat(filepath.Join(s.cache, "objects", source.Object.SHA256)); !os.IsNotExist(err) {
				t.Fatalf("old source object retained: %v", err)
			}
		}
	}
	for kind, want := range sources {
		data, err := os.ReadFile(filepath.Join(frozen, "prior/Main", kind+".go"))
		if err != nil || string(data) != want {
			t.Fatalf("active build's private %s changed: %s %v", kind, data, err)
		}
	}
	request := Request{Schema: Schema, Operation: "lookup", Spec: state.Spec}
	call(t, request, "hit")
	after, why := s.readManifest()
	if after == nil {
		t.Fatal(why)
	}
	for _, source := range after.Modules[0].Sources {
		if _, err := s.readModuleSource(source); err != nil {
			t.Fatalf("live source object removed: %v", err)
		}
	}
	currentLock, err := os.Stat(filepath.Join(s.cache, "write.lock"))
	if err != nil || !os.SameFile(lock, currentLock) {
		t.Fatalf("lock inode changed: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(s.cache, "objects", "external-note.txt")); err != nil || string(data) != "retained note" {
		t.Fatalf("unrelated file removed: %s %v", data, err)
	}
	// The previously frozen build may still publish: its private source bytes
	// recreate an object that maintenance just removed from the shared cache.
	frozenSource, err := os.ReadFile(filepath.Join(frozen, "prior/Main/module.go"))
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(result.Output, "purescript/Main.go"), string(frozenSource))
	if err := publishSession(result.Stage, state, SessionRequest{ModuleCache: true, Diagnostics: true}, &result); err != nil {
		t.Fatal(err)
	}
	after, why = s.readManifest()
	if after == nil || after.Diagnostics == nil {
		t.Fatalf("diagnostics lost: %s", why)
	}
	for _, artifact := range artifacts(*after) {
		if _, err := s.readObject(artifact.Object); err != nil {
			t.Fatalf("live business/diagnostic object removed: %v", err)
		}
	}
	for _, source := range after.Modules[0].Sources {
		data, err := s.readModuleSource(source)
		if err != nil || string(data) != sources[source.Kind] {
			t.Fatalf("frozen source did not republish: %s %v", data, err)
		}
	}
}

func TestPackageMaintenancePreservesIncompletePublications(t *testing.T) {
	for _, mode := range []string{"pending-outputs", "absent-journal", "corrupt-journal", "corrupt-pointer", "corrupt-manifest"} {
		t.Run(mode, func(t *testing.T) {
			spec, _, _, _ := packageModuleFixture(t)
			s := store{root: spec.Output, cache: filepath.Join(spec.Output, ".gopurs-cache")}
			orphan, err := s.putObject([]byte("pending transaction object"))
			if err != nil {
				t.Fatal(err)
			}
			manifest, why := s.readManifest()
			if manifest == nil {
				t.Fatal(why)
			}
			switch mode {
			case "pending-outputs":
				pending := append(append([]OwnedOutput{}, manifest.Outputs...), OwnedOutput{"purescript/p_root/Pending.go", "package", "", orphan})
				if err := s.writeOwnership(pending); err != nil {
					t.Fatal(err)
				}
			case "absent-journal":
				if err := os.Remove(filepath.Join(s.root, ".gopurs-ownership.json")); err != nil {
					t.Fatal(err)
				}
			case "corrupt-journal":
				put(t, filepath.Join(s.root, ".gopurs-ownership.json"), "corrupt")
			case "corrupt-pointer":
				put(t, filepath.Join(s.cache, "current.json"), "corrupt")
			case "corrupt-manifest":
				data, err := os.ReadFile(filepath.Join(s.cache, "current.json"))
				var current pointer
				if err != nil || strictJSON(data, &current) != nil {
					t.Fatal("invalid fixture pointer")
				}
				put(t, filepath.Join(s.cache, "objects", current.Manifest.SHA256), "corrupt")
			}
			_ = s.retirePackageObjects()
			if _, err := s.readObject(orphan); err != nil {
				t.Fatalf("incomplete publication's object removed: %v", err)
			}
		})
	}
}

func TestPackageMaintenanceConcurrentPublishersAndReaders(t *testing.T) {
	spec, result, state, sources := packageModuleFixture(t)
	s := store{root: spec.Output, cache: filepath.Join(spec.Output, ".gopurs-cache")}
	other := t.TempDir()
	if err := filepath.Walk(result.Stage, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(result.Stage, path)
		if err != nil {
			return err
		}
		target := filepath.Join(other, relative)
		if info.IsDir() {
			return os.MkdirAll(target, 0700)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0600)
	}); err != nil {
		t.Fatal(err)
	}
	alternate := sources["module"] + "// concurrent version\n"
	put(t, filepath.Join(other, "output/purescript/Main.go"), alternate)
	readers := t.TempDir()
	var workers sync.WaitGroup
	for _, stage := range []string{result.Stage, other} {
		stage := stage
		workers.Add(1)
		go func() {
			defer workers.Done()
			for i := 0; i < 4; i++ {
				var response SessionResponse
				if err := publishSession(stage, state, SessionRequest{ModuleCache: true}, &response); err != nil {
					t.Errorf("concurrent publication: %v", err)
					return
				}
			}
		}()
	}
	workers.Add(2)
	go func() {
		defer workers.Done()
		for i := 0; i < 8; i++ {
			if err := s.retirePackageObjects(); err != nil {
				t.Errorf("concurrent maintenance: %v", err)
				return
			}
		}
	}()
	go func() {
		defer workers.Done()
		for i := 0; i < 8; i++ {
			directory, err := os.MkdirTemp(readers, "frozen-")
			if err == nil {
				err = os.Mkdir(filepath.Join(directory, "prior"), 0700)
			}
			if err != nil {
				t.Errorf("reader staging: %v", err)
				return
			}
			var response SessionResponse
			if err := freezeModuleCache(directory, state, false, &response); err != nil {
				t.Errorf("concurrent freeze: %v", err)
				return
			}
			data, err := os.ReadFile(filepath.Join(directory, "prior/Main/module.go"))
			if err != nil || string(data) != sources["module"] && string(data) != alternate {
				t.Errorf("concurrent reader lost its source: %s %v", data, err)
				return
			}
		}
	}()
	workers.Wait()
	call(t, Request{Schema: Schema, Operation: "lookup", Spec: state.Spec}, "hit")
}

func TestPlanCacheStatus(t *testing.T) {
	output := t.TempDir()
	dir := filepath.Join(output, ".gopurs-cache", "go-packages", "plan-v1")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	source := "package p_root\nfunc Get_A_main() {}\n"
	put(t, filepath.Join(output, "purescript/p_root/0_gopurs_package.go"), source)
	request := packageFileRequest{
		Format: packageFilesFormat, PackagePath: "gopurs/output/purescript", GoVersion: "go1.26", Arch: "arm64",
		Files:      []packageSource{{Owner: "generated/A", Module: "A", Path: "A.go", SHA256: "a"}},
		Entries:    []packageSymbol{{Owner: "generated/A", Name: "Get_A_main"}},
		Signatures: map[string]string{"A.go": "sig-a"},
	}
	data, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "request.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	plan := packagePlanResult{Format: packageFilesFormat, PlanHash: digest([]byte("plan")),
		Packages: []packagePlanPackage{{Name: "p_root", Declarations: 1}},
		Entries:  []packagePlanEntry{{Symbol: packageSymbol{"generated/A", "Get_A_main"}, Package: "gopurs/output/purescript/p_root"}},
	}
	writePlan := func() {
		plan.Files = []packagePlanFile{{Path: "p_root/0_gopurs_package.go", Kind: "package", SHA256: digest([]byte(source)), Bytes: int64(len(source))}}
		encoded, _ := json.Marshal(plan)
		if err := os.WriteFile(filepath.Join(dir, "result.json"), encoded, 0600); err != nil {
			t.Fatal(err)
		}
	}
	writePlan()
	if got := planCacheStatus(output, &request); got != "validated" {
		t.Fatalf("valid cache: %s", got)
	}
	changed := request
	changed.Files = []packageSource{{Owner: "generated/A", Module: "A", Path: "A.go", SHA256: "b"}}
	if got := planCacheStatus(output, &changed); got != "eligible-body" {
		t.Fatalf("changed body: %s", got)
	}
	changed.Signatures = map[string]string{"A.go": "sig-b"}
	if got := planCacheStatus(output, &changed); got != "miss-signatures" {
		t.Fatalf("changed signature: %s", got)
	}
	put(t, filepath.Join(output, "purescript/p_root/0_gopurs_package.go"), "corrupt")
	if got := planCacheStatus(output, &request); got != "miss-output" {
		t.Fatalf("changed output: %s", got)
	}
	put(t, filepath.Join(output, "purescript/p_root/0_gopurs_package.go"), source)
	if err := os.WriteFile(filepath.Join(dir, "result.json"), []byte(`{`), 0600); err != nil {
		t.Fatal(err)
	}
	if got := planCacheStatus(output, &request); got != "miss-result" {
		t.Fatalf("corrupt result: %s", got)
	}
}

func TestSourceSignatureAndImportsParity(t *testing.T) {
	base := `package purescript

import (
	"fmt"
	r "gopurs/output/gopurs_runtime"
	_ "embed"
)

type Box struct { X int }

var V = func() int { return 1 }()

func F(a struct{ K int }) interface{ M() } {
	fmt.Println(r.Int(1))
	return nil
}
`
	bodyEdit := `package p_other

import (
	"fmt"
	r "gopurs/output/gopurs_runtime"
	_ "embed"
)

type Box struct { X int }

var V = func() int { return 1 }()

// extra comment
func F(a struct{ K int }) interface{ M() } {
	fmt.Println(r.Int(999))
	return struct{}{}
}
`
	varEdit := strings.Replace(base, "return 1", "return 2", 1)
	headerEdit := strings.Replace(base, "K int", "K int64", 1)
	dotImport := "package p\nimport . \"fmt\"\nfunc F() { Println() }\n"

	sigBase, impsBase, fastBase, err := sourceSignatureAndImports("a.go", []byte(base))
	if err != nil {
		t.Fatal(err)
	}
	wantImps, wantFast, err := sourceImportsAndFastCheck("a.go", []byte(base))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(impsBase, wantImps) || fastBase != wantFast {
		t.Fatalf("imports/fastOK mismatch: got (%v, %v), want (%v, %v)", impsBase, fastBase, wantImps, wantFast)
	}
	sigBody, _, _, err := sourceSignatureAndImports("a.go", []byte(bodyEdit))
	if err != nil {
		t.Fatal(err)
	}
	if sigBase != sigBody {
		t.Fatalf("body + package-name + comment edit changed signature: %s vs %s", sigBase, sigBody)
	}
	sigVar, _, _, err := sourceSignatureAndImports("a.go", []byte(varEdit))
	if err != nil || sigVar == sigBase {
		t.Fatalf("var initializer edit must change signature: err=%v same=%v", err, sigVar == sigBase)
	}
	sigHdr, _, _, err := sourceSignatureAndImports("a.go", []byte(headerEdit))
	if err != nil || sigHdr == sigBase {
		t.Fatalf("func signature edit must change signature: err=%v same=%v", err, sigHdr == sigBase)
	}
	_, dotImps, dotFast, err := sourceSignatureAndImports("dot.go", []byte(dotImport))
	if err != nil || dotFast || !reflect.DeepEqual(dotImps, []string{"fmt"}) {
		t.Fatalf("dot import mismatch: imps=%v fast=%v err=%v", dotImps, dotFast, err)
	}
	if _, _, _, err := sourceSignatureAndImports("bad.go", []byte("not Go")); err == nil {
		t.Fatal("expected parse error for invalid Go")
	}
}

func TestNonFuncDeclsUnchangedGuardsInPlaceOverlay(t *testing.T) {
	base := `package p_test
import r "gopurs/output/gopurs_runtime"
type Alias = struct{ A int64 }
var GopursRecordKeys_1 = r.InternRecordKeys1("a")
func Get_Test_Main_main() string { return "hello" }
`
	bodyEdit := strings.Replace(base, `"hello"`, `"world"`, 1)
	if !nonFuncDeclsUnchanged(base, bodyEdit) {
		t.Fatal("expected pure function body edit with unchanged var/type to be accepted")
	}
	varEdit := strings.Replace(base, `"a"`, `"b"`, 1)
	if nonFuncDeclsUnchanged(base, varEdit) {
		t.Fatal("expected initialized var edit to be rejected")
	}
	typeEdit := strings.Replace(base, "int64", "string", 1)
	if nonFuncDeclsUnchanged(base, typeEdit) {
		t.Fatal("expected type alias edit to be rejected")
	}
	withInit := base + "func init() { _ = 1 }\n"
	withInitEdit := base + "func init() { _ = 2 }\n"
	if nonFuncDeclsUnchanged(withInit, withInitEdit) {
		t.Fatal("expected init body edit to be rejected")
	}

	// Single-name unexported explicitly-typed cache var scalar literal edits are
	// allowed in place (and keep sourceSignature stable), while structural or
	// type changes inside the same var remain rejected.
	withCache := base + "var cache_Mod___const_adt_0 r.Value = r.Value{Type: 9, IntVal: 42, UnsafePtr: unsafe.Pointer((&Err{V0: \"old\"}))}\n"
	withCacheLitEdit := strings.Replace(withCache, `"old"`, `"new"`, 1)
	withCacheTypeEdit := strings.Replace(withCache, "r.Value =", "r.Other =", 1)
	withCacheSymEdit := strings.Replace(withCache, "&Err{", "&OtherErr{", 1)
	if !nonFuncDeclsUnchanged(withCache, withCacheLitEdit) {
		t.Fatal("expected scalar literal edit inside typed unexported var to be accepted")
	}
	if nonFuncDeclsUnchanged(withCache, withCacheTypeEdit) {
		t.Fatal("expected explicit type edit on unexported var to be rejected")
	}
	if nonFuncDeclsUnchanged(withCache, withCacheSymEdit) {
		t.Fatal("expected symbol reference edit inside unexported var to be rejected")
	}
	sigCache, _, _, err := sourceSignatureAndImports("c.go", []byte(withCache))
	if err != nil {
		t.Fatal(err)
	}
	sigCacheLit, _, _, err := sourceSignatureAndImports("c.go", []byte(withCacheLitEdit))
	if err != nil || sigCache != sigCacheLit {
		t.Fatalf("typed unexported var scalar literal edit changed signature: err=%v %s vs %s", err, sigCache, sigCacheLit)
	}
	sigCacheSym, _, _, err := sourceSignatureAndImports("c.go", []byte(withCacheSymEdit))
	if err != nil || sigCache == sigCacheSym {
		t.Fatalf("typed unexported var symbol edit must change signature: err=%v same=%v", err, sigCache == sigCacheSym)
	}
}
