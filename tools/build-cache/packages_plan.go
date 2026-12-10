package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
)

// Missing staged sources belong to modules whose emission was reused. Their
// raw hashes come from the frozen committed manifest, never the public plan
// hint. An overlay needs those references, not thousands of decompressed files.
func packageSources(stage string, state buildSession) ([]packageSource, error) {
	type itemSpec struct {
		module string
		owner  string
		kind   string
		name   string
		file   string
	}
	specs := make([]itemSpec, 0, len(state.Modules)*2)
	for _, module := range state.Modules {
		unit := strings.ReplaceAll(module.Name, ".", "_")
		for _, suffix := range []string{"", "_ffi"} {
			if suffix != "" && !module.HasForeign {
				continue
			}
			name := unit + suffix + ".go"
			file := filepath.Join(stage, "output", "purescript", name)
			owner := "generated/" + unit
			kind := "module"
			if suffix != "" {
				owner = "ffi/" + unit
				kind = "ffi"
			}
			specs = append(specs, itemSpec{module.Name, owner, kind, name, file})
		}
	}
	files := make([]packageSource, len(specs))
	if err := boundedEach(len(specs), func(i int) error {
		sp := specs[i]
		sha := ""
		if _, cachedSHA, ok := lookupMemStagePkgSource(stage, sp.file); ok {
			sha = cachedSHA
		} else {
			data, err := os.ReadFile(sp.file)
			if err == nil {
				sha = digest(data)
				storeMemStagePkgSource(stage, sp.file, data, sha)
			} else if os.IsNotExist(err) && lazyModules(state.Spec) {
				object, err := priorSourceObject(stage, state, sp.module, sp.kind)
				if err != nil {
					return err
				}
				sha = object.SHA256
			} else {
				return err
			}
		}
		files[i] = packageSource{sp.owner, sp.module, sp.name, sp.file, sha, []packageSymbol{}, []any{}}
		return nil
	}); err != nil {
		return nil, err
	}
	return files, nil
}

// Only a missing signature or the full planner requires the original bytes.
// Materialization verifies both the compressed object and its raw digest. Keep
// the ordinary source path in requests so the external planner stays unchanged.
func readPackageSource(stage string, state buildSession, file packageSource) ([]byte, error) {
	if data, sha, ok := lookupMemStagePkgSource(stage, file.Source); ok && sha == file.SHA256 {
		return data, nil
	}
	data, err := os.ReadFile(file.Source)
	if os.IsNotExist(err) && lazyModules(state.Spec) {
		kind := "module"
		if strings.HasPrefix(file.Owner, "ffi/") {
			kind = "ffi"
		}
		if err := materializePrior(stage, state, []string{file.Module}, []string{kind}); err != nil {
			return nil, err
		}
		if err := linkOrCopy(filepath.Join(stage, "prior", file.Module, kind+".go"), file.Source); err != nil {
			return nil, err
		}
		data, err = os.ReadFile(file.Source)
	}
	if err != nil {
		return nil, err
	}
	sha := digest(data)
	if sha != file.SHA256 {
		return nil, fmt.Errorf("Go package source changed during preparation: %s", file.Path)
	}
	storeMemStagePkgSource(stage, file.Source, data, sha)
	return data, nil
}

func preparePackageSession(stage string, state *buildSession, entries []string, response *SessionResponse) error {
	return preparePackageSessionWithForce(stage, state, entries, false, response)
}

func preparePackageSessionWithForce(stage string, state *buildSession, entries []string, forceExports bool, response *SessionResponse) error {
	if !state.Planned || !usesGoPackages(state.Spec) {
		return fmt.Errorf("Go package inputs require a planned package-layout build")
	}
	files, err := packageSources(stage, *state)
	if err != nil {
		return err
	}
	request := packageFileRequest{Format: packageFilesFormat, PackagePath: "gopurs/output/purescript",
		Files: files, Exports: []packageExport{}, Entries: []packageSymbol{}, Output: filepath.Join(stage, "packages"),
		PruneDead: pruneMainOption(state.Spec) != "" && len(entries) > 0}
	request.Signatures = make(map[string]string, len(request.Files))
	type cachedSignature struct{ owner, module, sha, signature string }
	previousRequest, _ := readPackageRequest(filepath.Join(cacheDirectory(state.Spec), "go-packages", "plan-v1", "request.json"))
	previousSignatures := map[string]cachedSignature{}
	if previousRequest != nil {
		for _, file := range previousRequest.Files {
			if signature, ok := previousRequest.Signatures[file.Path]; ok {
				previousSignatures[file.Path] = cachedSignature{file.Owner, file.Module, file.SHA256, signature}
			}
		}
	}
	sigs := make([]string, len(request.Files))
	fileImportLists := make([][]string, len(request.Files))
	fileFastOK := make([]bool, len(request.Files))
	fileScanned := make([]bool, len(request.Files))
	if err := boundedEach(len(request.Files), func(i int) error {
		file := request.Files[i]
		if previous, ok := previousSignatures[file.Path]; ok &&
			previous.owner == file.Owner && previous.module == file.Module && previous.sha == file.SHA256 {
			sigs[i] = previous.signature
			return nil
		}
		data, err := readPackageSource(stage, *state, file)
		if err != nil {
			return err
		}
		signature, imps, fastOK, err := sourceSignatureAndImports(file.Path, data)
		if err != nil {
			return err
		}
		sigs[i] = signature
		if !forceExports {
			fileImportLists[i] = imps
			fileFastOK[i] = fastOK
			fileScanned[i] = true
		}
		return nil
	}); err != nil {
		return err
	}
	for i, file := range request.Files {
		request.Signatures[file.Path] = sigs[i]
	}
	for _, module := range entries {
		unit := strings.ReplaceAll(module, ".", "_")
		request.Entries = append(request.Entries, packageSymbol{"generated/" + unit, "Get_" + unit + "_main"})
	}
	var environment map[string]string
	var goEnvRaw string
	for _, option := range state.Spec.Options {
		if option.Name == "go-environment" {
			goEnvRaw = option.Value
			if err := json.Unmarshal([]byte(option.Value), &environment); err != nil {
				return err
			}
		}
	}
	request.Arch = environment["GOARCH"]
	goVersion, err := readGoModVersionFast(state.Spec.Output)
	if err != nil {
		return err
	}
	request.GoVersion = "go" + goVersion
	status, plan := inspectPackagePlanInCache(state.Spec.Output, cacheDirectory(state.Spec), &request, previousRequest)
	if os.Getenv("GOPURS_VERBOSE") == "1" && os.Getenv("GOPURS_QUIET") != "1" {
		fmt.Fprintf(os.Stderr, "[gopurs] Go plan cache: %s\n", status)
	}
	encoded, err := json.Marshal(request)
	if err != nil {
		return err
	}
	response.PackageRequest = filepath.Join(stage, "package-request.json")
	if err := os.WriteFile(response.PackageRequest, encoded, 0600); err != nil {
		return err
	}
	// When every generated and FFI Go file is byte-identical to the committed
	// generation and the published package outputs are verified, hardlink the
	// existing package bundles straight into stage without materializing
	// thousands of unchanged module sources or re-running the planner.
	if !forceExports && status == "validated" && plan != nil && committedPackageFiles(stage, *state, plan.result) {
		if err := prepareValidatedPackageSnapshot(stage, state, entries, plan.result); err == nil {
			response.PackageResult = filepath.Join(stage, "package-result.json")
			response.Status = "packages-overlay"
			return nil
		}
	}
	// The overlay only consumes generated sources and the published plan. Try
	// it before freezing Go exports so a proven body edit does not pay for the
	// full dependency type-check.
	if !forceExports && status == "eligible-body" && packageOverlayEnabled() {
		record, reason, err := preparePackageOverlaySnapshotMode(stage, state, entries, &request, plan, false)
		if err != nil {
			return err
		}
		if record != nil {
			response.PackageResult = filepath.Join(stage, "package-result.json")
			response.Status = "packages-overlay"
			if os.Getenv("GOPURS_VERBOSE") == "1" && os.Getenv("GOPURS_QUIET") != "1" {
				fmt.Fprintf(os.Stderr, "[gopurs] Go overlay: module=%s package=%s source=%s\n", record.Module, record.Package, record.OriginalPackage)
			}
			return nil
		}
		if os.Getenv("GOPURS_VERBOSE") == "1" && os.Getenv("GOPURS_QUIET") != "1" {
			fmt.Fprintf(os.Stderr, "[gopurs] Go overlay fallback: %s\n", reason)
		}
	}
	// Batch-materialize any missing lazy prior sources in parallel before
	// scanning imports so thousands of files decompress concurrently.
	if lazyModules(state.Spec) {
		var missingModules, missingFFI []string
		for i, file := range request.Files {
			if fileScanned[i] {
				continue
			}
			if _, err := os.Stat(file.Source); os.IsNotExist(err) {
				if strings.HasPrefix(file.Owner, "ffi/") {
					missingFFI = append(missingFFI, file.Module)
				} else {
					missingModules = append(missingModules, file.Module)
				}
			}
		}
		if len(missingModules) > 0 {
			if err := materializePrior(stage, *state, missingModules, []string{"module"}); err != nil {
				return err
			}
		}
		if len(missingFFI) > 0 {
			if err := materializePrior(stage, *state, missingFFI, []string{"ffi"}); err != nil {
				return err
			}
		}
	}
	// Scan imports & fast-package eligibility in parallel for any files not already scanned above.
	if err := boundedEach(len(request.Files), func(i int) error {
		if fileScanned[i] {
			return nil
		}
		file := request.Files[i]
		data, err := readPackageSource(stage, *state, file)
		if err != nil {
			return err
		}
		imps, fastOK, err := sourceImportsAndFastCheck(file.Source, data)
		if err != nil {
			return err
		}
		fileImportLists[i] = imps
		fileFastOK[i] = fastOK
		return nil
	}); err != nil {
		return err
	}
	imports := map[string]bool{}
	fastEligible := true
	for i := range request.Files {
		if !fileFastOK[i] {
			fastEligible = false
		}
		for _, imp := range fileImportLists[i] {
			imports[imp] = true
		}
	}
	workspace := filepath.Join(stage, "go-exports")
	_ = os.RemoveAll(workspace)
	if err := os.Mkdir(workspace, 0700); err != nil {
		return err
	}
	resolver := ffiResolver{workspace: state.Spec.Workspace, observed: map[string]observation{}}
	var goModBytes, goSumBytes []byte
	for _, name := range []string{"go.mod", "go.sum"} {
		file, err := resolver.observe("file", filepath.Join(state.Spec.Output, name))
		if err != nil {
			return err
		}
		data := file.bytes
		if file.fingerprint.State == "missing" {
			if name == "go.sum" {
				continue
			}
			data = []byte("module gopurs/output\n\ngo 1.22\n")
		}
		if name == "go.mod" {
			goModBytes = data
		} else {
			goSumBytes = data
		}
		if err := os.WriteFile(filepath.Join(workspace, name), data, 0600); err != nil {
			return err
		}
	}
	var module struct {
		Module  struct{ Path string }
		Go      string
		Replace []struct {
			Old, New struct{ Path, Version string }
		}
	}
	if mp, gv, hasRep := parseGoModSimple(goModBytes); mp != "" && gv != "" && !hasRep {
		module.Module.Path = mp
		module.Go = gv
	} else {
		data, err := packageGoCommand(workspace, "mod", "edit", "-json")
		if err != nil {
			return err
		}
		if err := json.Unmarshal(data, &module); err != nil {
			return err
		}
	}
	if module.Module.Path != "gopurs/output" {
		return fmt.Errorf("generated Go module must be gopurs/output, found %s", module.Module.Path)
	}
	request.GoVersion = "go" + module.Go
	for _, replacement := range module.Replace {
		if replacement.New.Version != "" {
			continue
		}
		original := absolute(state.Spec.Output, replacement.New.Path)
		frozen := filepath.Join(stage, "go-replacements", digest([]byte(replacement.Old.Path)))
		if err := resolver.freezeGoTree(original, frozen, map[string]bool{}); err != nil {
			return err
		}
		old := replacement.Old.Path
		if replacement.Old.Version != "" {
			old += "@" + replacement.Old.Version
		}
		if _, err := packageGoCommand(workspace, "mod", "edit", "-replace", old+"="+frozen); err != nil {
			return err
		}
	}
	// Runtime is a producer output, not an external input. Native companion
	// packages are frozen from the public module before collecting their exports.
	// Skip copying and hashing runtime files when fastEligible bypasses go list.
	skipExports := !forceExports && fastEligible && len(module.Replace) == 0 && environment["GOFLAGS"] == "" && os.Getenv("GOPURS_FORCE_GO_EXPORTS") != "1"
	var runtimeDigests []string
	copied := map[string]bool{"gopurs_runtime": true}
	if !skipExports {
		runtimeDir := filepath.Join(stage, "output", "gopurs_runtime")
		runtimeEntries, err := os.ReadDir(runtimeDir)
		if err != nil {
			return err
		}
		if err := os.Mkdir(filepath.Join(workspace, "gopurs_runtime"), 0700); err != nil {
			return err
		}
		runtimeDigests = make([]string, 0, len(runtimeEntries))
		for _, entry := range runtimeEntries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			if !strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, ".s") {
				continue
			}
			data, err := os.ReadFile(filepath.Join(runtimeDir, name))
			if err != nil {
				return err
			}
			runtimeDigests = append(runtimeDigests, name+"="+digest(data))
			if err := os.WriteFile(filepath.Join(workspace, "gopurs_runtime", name), data, 0600); err != nil {
				return err
			}
		}
		sort.Strings(runtimeDigests)
	}
	paths := make([]string, 0, len(imports))
	hasLocalCompanionImport := false
	for path := range imports {
		if path != "unsafe" {
			paths = append(paths, path)
			if local, ok := strings.CutPrefix(path, "gopurs/output/"); ok {
				name, _, _ := strings.Cut(local, "/")
				if name != "gopurs_runtime" {
					hasLocalCompanionImport = true
				}
			}
		}
	}
	sort.Strings(paths)
	exportCacheable := !skipExports && len(paths) > 0 && len(module.Replace) == 0 && !hasLocalCompanionImport
	exportCacheKey := ""
	exportCacheHit := skipExports
	if exportCacheable {
		keyParts := make([]string, 0, 5+len(runtimeDigests)+len(paths))
		keyParts = append(keyParts, goEnvRaw, digest(goModBytes), digest(goSumBytes), strings.Join(runtimeDigests, ";"), strings.Join(paths, "\n"))
		exportCacheKey = Key("go-exports-v1", keyParts...)
		if cachedExports, ok := tryLoadCachedGoExports(cacheDirectory(state.Spec), exportCacheKey, workspace); ok {
			request.Exports = append(request.Exports, cachedExports...)
			exportCacheHit = true
		}
	}
	if !exportCacheHit {
		for len(paths) > 0 {
			// Go selects files by target/build tags and excludes tests. Resolve
			// missing local roots until the complete native import closure exists.
			args := append([]string{"list", "-deps", "-e", "-json", "-mod=readonly"}, paths...)
			data, err := packageGoCommand(workspace, args...)
			if err != nil {
				return err
			}
			decoder := json.NewDecoder(bytes.NewReader(data))
			pending := map[string]bool{}
			for {
				var pkg struct{ ImportPath string }
				if err := decoder.Decode(&pkg); err == io.EOF {
					break
				} else if err != nil {
					return err
				}
				if local, ok := strings.CutPrefix(pkg.ImportPath, "gopurs/output/"); ok {
					name, _, _ := strings.Cut(local, "/")
					if name == "purescript" || name == "main" || name == "" || strings.ContainsAny(name, ".\\") {
						return fmt.Errorf("invalid native Go package dependency: %s", pkg.ImportPath)
					}
					if !copied[name] {
						pending[name] = true
					}
				}
			}
			if len(pending) == 0 {
				break
			}
			exportCacheable = false
			names := make([]string, 0, len(pending))
			for name := range pending {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				if err := resolver.freezeGoTree(filepath.Join(state.Spec.Output, name), filepath.Join(workspace, name), map[string]bool{}); err != nil {
					return err
				}
				copied[name] = true
			}
		}
		if len(paths) > 0 {
			args := []string{"list", "-deps", "-export", "-json", "-mod=readonly"}
			if environment["GOFLAGS"] == "" {
				// The binder consumes types, not inline bodies or machine code.
				// Split linker objects out of these archives and discard them; Go's
				// action keys include the flags, so ordinary builds have distinct
				// cache entries. Local source paths are irrelevant to binding, too.
				// Explicit caller flags retain their existing policy.
				// Independent type-only dependency builds use a small process cap;
				// the driver's selected Go runtime limits are inherited by each one.
				args = append(args, "-p=8", "-trimpath", "-gcflags=all=-N -l -linkobj="+os.DevNull)
			} else {
				args = append(args, "-p=1")
			}
			args = append(args, paths...)
			data, err := packageGoCommand(workspace, args...)
			if err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(stage, "go-exports.json"), data, 0600); err != nil {
				return err
			}
			decoder := json.NewDecoder(bytes.NewReader(data))
			for {
				var pkg struct{ ImportPath, Export string }
				if err := decoder.Decode(&pkg); err == io.EOF {
					break
				} else if err != nil {
					return err
				}
				if pkg.Export == "" {
					continue
				}
				data, err := goExportData(pkg.Export)
				if err != nil {
					return err
				}
				sha := digest(data)
				file := filepath.Join(workspace, sha+".a")
				if err := os.WriteFile(file, data, 0400); err != nil {
					return err
				}
				request.Exports = append(request.Exports, packageExport{pkg.ImportPath, file, sha})
			}
			if exportCacheable && exportCacheKey != "" {
				saveCachedGoExports(cacheDirectory(state.Spec), exportCacheKey, request.Exports)
			}
		}
	}
	existingInputNames := make(map[string]bool, len(state.Spec.Inputs))
	for _, inp := range state.Spec.Inputs {
		existingInputNames[inp.Name] = true
	}
	expected := append([]Fingerprint{}, state.Snapshot.Inputs...)
	for _, value := range resolver.observed {
		if existingInputNames[value.input.Name] {
			continue
		}
		existingInputNames[value.input.Name] = true
		state.Spec.Inputs = append(state.Spec.Inputs, value.input)
		expected = append(expected, value.fingerprint)
	}
	sort.Slice(expected, func(i, j int) bool { return expected[i].Name < expected[j].Name })
	expectedSnap := state.Snapshot
	expectedSnap.Inputs = expected
	obsTast, tastDirSt, hasTastDir := lookupMemStageSnap(stage)
	current, err := verifySnapshotUnchanged(state.Spec, expectedSnap, obsTast, tastDirSt, hasTastDir)
	if err != nil {
		return err
	}
	if current.Compiler != state.Snapshot.Compiler || !reflect.DeepEqual(current.Inputs, expected) {
		return fmt.Errorf("inputs changed while freezing Go package dependencies; retry the build")
	}
	state.Snapshot = current
	if err := saveSession(stage, *state); err != nil {
		return err
	}
	encoded, err = json.Marshal(request)
	if err != nil {
		return err
	}
	if err := os.WriteFile(response.PackageRequest, encoded, 0400); err != nil {
		return err
	}
	response.Status = "packages-ready"
	return nil
}
