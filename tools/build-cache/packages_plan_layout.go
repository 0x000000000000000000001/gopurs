package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

type packagePlanPackage struct {
	Name         string   `json:"name"`
	Dependencies []string `json:"dependencies"`
	Declarations int      `json:"declarations"`
}

type packagePlanFile struct {
	Path           string `json:"path"`
	Kind           string `json:"kind"`
	Module         string `json:"moduleName"`
	SHA256         string `json:"sha256"`
	Bytes          int64  `json:"bytes"`
	ReusePublished bool   `json:"reusePublished,omitempty"`
}

type packagePlanEntry struct {
	Symbol  packageSymbol `json:"symbol"`
	Package string        `json:"package"`
}

type packagePlanResult struct {
	Format   string               `json:"format"`
	PlanHash string               `json:"planHash"`
	Packages []packagePlanPackage `json:"packages"`
	Files    []packagePlanFile    `json:"files"`
	Entries  []packagePlanEntry   `json:"entries"`
}

func readPackagePlan(path string) (*packagePlanResult, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var result packagePlanResult
	if err := strictJSON(data, &result); err != nil {
		return nil, err
	}
	if result.Format != packageFilesFormat || !digestPattern.MatchString(result.PlanHash) || len(result.Packages) == 0 {
		return nil, fmt.Errorf("invalid emitted Go package plan")
	}
	for _, file := range result.Files {
		if !outputPath(file.Kind, file.Module, "purescript/"+file.Path) {
			return nil, fmt.Errorf("invalid emitted Go package path: %s", file.Path)
		}
	}
	return &result, nil
}

// Retain the exact verified bytes for the overlay. Parsing and proof consume
// this private snapshot; staged links are independently checked before commit.
type packagePlanSnapshot struct {
	request *packageFileRequest
	result  *packagePlanResult
	sources map[string]verifiedPackageFile
}

type verifiedPackageFile struct {
	source           string
	imports, aliases map[string]string
	importError      error
}

func readSinglePackagePlanFile(output string, file packagePlanFile) (verifiedPackageFile, error) {
	path := filepath.Join(output, "purescript", filepath.FromSlash(file.Path))
	info, err := os.Lstat(path)
	if !outputPath(file.Kind, file.Module, "purescript/"+file.Path) || err != nil || !info.Mode().IsRegular() || info.Size() != file.Bytes {
		return verifiedPackageFile{}, fmt.Errorf("published Go package file changed: %s", file.Path)
	}
	data, err := os.ReadFile(path)
	if err != nil || int64(len(data)) != file.Bytes || digest(data) != file.SHA256 {
		return verifiedPackageFile{}, fmt.Errorf("published Go package file changed: %s", file.Path)
	}
	var res verifiedPackageFile
	if file.Kind == "package" || file.Kind == "ffi-package" {
		pkg, _, _ := strings.Cut(file.Path, "/")
		res.imports, res.aliases, res.importError = parseBundleImports(data, pkg)
	}
	res.source = string(data)
	return res, nil
}

func readPackagePlanFiles(output string, result *packagePlanResult) (map[string]verifiedPackageFile, error) {
	return readPackagePlanFilesWithMode(output, result, true)
}

func readPackagePlanFilesWithMode(output string, result *packagePlanResult, parseImports bool) (map[string]verifiedPackageFile, error) {
	statCacheDir := ""
	if output != "" {
		statCacheDir = filepath.Join(output, ".gopurs-cache")
		loadStatDigestCache(statCacheDir)
	}
	files := make([]verifiedPackageFile, len(result.Files))
	if err := boundedEach(len(result.Files), func(i int) error {
		file := result.Files[i]
		path := filepath.Join(output, "purescript", filepath.FromSlash(file.Path))
		info, err := os.Lstat(path)
		if !outputPath(file.Kind, file.Module, "purescript/"+file.Path) || err != nil || !info.Mode().IsRegular() || info.Size() != file.Bytes {
			return fmt.Errorf("published Go package file changed: %s", file.Path)
		}
		if !parseImports {
			if cachedSHA, _, hit := lookupStatDigest(path, info); hit {
				if cachedSHA != file.SHA256 {
					return fmt.Errorf("published Go package file changed: %s", file.Path)
				}
				return nil
			}
		}
		data, err := os.ReadFile(path)
		if err != nil || int64(len(data)) != file.Bytes || digest(data) != file.SHA256 {
			return fmt.Errorf("published Go package file changed: %s", file.Path)
		}
		if statCacheDir != "" {
			if stamp, okS := fileStampFromInfo(info); okS {
				storeStatDigest(path, stamp, file.SHA256, statCacheDir)
			}
		}
		if parseImports && (file.Kind == "package" || file.Kind == "ffi-package") {
			pkg, _, _ := strings.Cut(file.Path, "/")
			// Parse the verified bytes before retaining a string snapshot, so
			// go/parser does not copy the complete bundle for ImportsOnly.
			// Keep parse failures for the overlay's existing refusal path.
			files[i].imports, files[i].aliases, files[i].importError = parseBundleImports(data, pkg)
		}
		if parseImports {
			files[i].source = string(data)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	if !parseImports {
		return nil, nil
	}
	sources := make(map[string]verifiedPackageFile, len(result.Files))
	for i, file := range result.Files {
		sources[file.Path] = files[i]
	}
	return sources, nil
}

func planCacheStatus(output string, request *packageFileRequest) string {
	previous, _ := readPackageRequest(filepath.Join(output, ".gopurs-cache", "go-packages", "plan-v1", "request.json"))
	status, _ := inspectPackagePlan(output, request, previous)
	return status
}

func inspectPackagePlan(output string, request, previous *packageFileRequest) (string, *packagePlanSnapshot) {
	return inspectPackagePlanInCache(output, filepath.Join(output, ".gopurs-cache"), request, previous)
}

func inspectPackagePlanInCache(output, cache string, request, previous *packageFileRequest) (string, *packagePlanSnapshot) {
	if previous == nil {
		return "miss", nil
	}
	dir := filepath.Join(cache, "go-packages", "plan-v1")
	if previous.Format != request.Format || previous.PackagePath != request.PackagePath || previous.GoVersion != request.GoVersion || previous.Arch != request.Arch || previous.PruneDead != request.PruneDead {
		return "miss-options", nil
	}
	previousFiles := map[string]string{}
	for _, file := range previous.Files {
		previousFiles[file.Path] = file.Owner + ":" + file.Module + ":" + file.SHA256
	}
	if len(previousFiles) != len(request.Files) {
		return "miss-sources", nil
	}
	sourceChanged := false
	for _, file := range request.Files {
		previous, ok := previousFiles[file.Path]
		if !ok {
			return "miss-sources", nil
		}
		if previous != file.Owner+":"+file.Module+":"+file.SHA256 {
			sourceChanged = true
		}
	}
	previousEntries := map[string]bool{}
	for _, entry := range previous.Entries {
		previousEntries[entry.Owner+"\x00"+entry.Name] = true
	}
	if len(previousEntries) != len(request.Entries) {
		return "miss-entries", nil
	}
	for _, entry := range request.Entries {
		if !previousEntries[entry.Owner+"\x00"+entry.Name] {
			return "miss-entries", nil
		}
	}
	if len(previous.Signatures) != len(request.Signatures) {
		return "miss-signatures", nil
	}
	signatureChanged := false
	for path, signature := range request.Signatures {
		if previous.Signatures[path] != signature {
			signatureChanged = true
		}
	}
	if signatureChanged {
		return "miss-signatures", nil
	}
	result, err := readPackagePlan(filepath.Join(dir, "result.json"))
	if err != nil {
		return "miss-result", nil
	}
	if _, err := readPackagePlanFilesWithMode(output, result, false); err != nil {
		return "miss-output", nil
	}
	snapshot := &packagePlanSnapshot{request: previous, result: result, sources: nil}
	if sourceChanged {
		return "eligible-body", snapshot
	}
	return "validated", snapshot
}

func prepareValidatedPackageSnapshot(stage string, state *buildSession, entries []string, previous *packagePlanResult) error {
	complete := false
	defer func() {
		if !complete {
			os.Remove(filepath.Join(stage, "package-result.json"))
			os.Remove(filepath.Join(stage, "package-overlay.json"))
		}
	}()
	files := make([]packagePlanFile, len(previous.Files))
	copy(files, previous.Files)
	for i := range files {
		files[i].ReusePublished = true
	}
	reused := *previous
	reused.Files = files
	encoded, err := json.Marshal(&reused)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(stage, "package-result.json"), encoded, 0400); err != nil {
		return err
	}
	if _, err := packageOutputsInOutput(stage, state.Spec.Output, state.Modules, entries); err != nil {
		return err
	}
	if overlayData, err := os.ReadFile(filepath.Join(cacheDirectory(state.Spec), "go-packages", "plan-v1", "overlay.json")); err == nil {
		if err := os.WriteFile(filepath.Join(stage, "package-overlay.json"), overlayData, 0400); err != nil {
			return err
		}
	}
	complete = true
	return nil
}

func packageOutputs(stage string, modules []SourceModule, entries []string) ([]StagedOutput, error) {
	return packageOutputsInOutput(stage, "", modules, entries)
}

func packageOutputsInOutput(stage, outputDir string, modules []SourceModule, entries []string) ([]StagedOutput, error) {
	files, expected, err := packageOutputPlanInOutput(stage, outputDir, modules, entries)
	if err != nil {
		return nil, err
	}
	if err := boundedEach(len(files), func(i int) error {
		file := files[i]
		if !fileMatches(file.Source, expected[file.Path]) {
			return fmt.Errorf("emitted Go file changed before publication: %s", strings.TrimPrefix(file.Path, "purescript/"))
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return files, nil
}

// Export preparation checks these files immediately. Publication carries their
// expected identities into stage, which checks the actual bytes it will store.
func packageOutputPlan(stage string, modules []SourceModule, entries []string) ([]StagedOutput, map[string]Object, error) {
	return packageOutputPlanInOutput(stage, "", modules, entries)
}

func packageOutputPlanInOutput(stage, outputDir string, modules []SourceModule, entries []string) ([]StagedOutput, map[string]Object, error) {
	result, err := readPackagePlan(filepath.Join(stage, "package-result.json"))
	if err != nil {
		return nil, nil, err
	}
	if len(result.Packages) == 0 {
		return nil, nil, fmt.Errorf("invalid emitted Go package plan")
	}
	packages := map[string]bool{}
	for _, pkg := range result.Packages {
		if !goPackagePattern.MatchString(pkg.Name) || packages[pkg.Name] || pkg.Declarations < 1 {
			return nil, nil, fmt.Errorf("invalid emitted Go package: %s", pkg.Name)
		}
		for _, dependency := range pkg.Dependencies {
			if !packages[dependency] {
				return nil, nil, fmt.Errorf("non-topological emitted Go packages")
			}
		}
		packages[pkg.Name] = true
	}
	if len(result.Entries) != len(entries) {
		return nil, nil, fmt.Errorf("emitted Go entry inventory changed")
	}
	for i, entry := range result.Entries {
		unit := strings.ReplaceAll(entries[i], ".", "_")
		pkg, ok := strings.CutPrefix(entry.Package, "gopurs/output/purescript/")
		if !ok || !packages[pkg] || entry.Symbol != (packageSymbol{"generated/" + unit, "Get_" + unit + "_main"}) {
			return nil, nil, fmt.Errorf("emitted Go entry changed: %s", entries[i])
		}
	}
	owners := map[string]bool{}
	for _, module := range modules {
		owners[module.Name] = true
	}
	files := []StagedOutput{}
	expected := map[string]Object{}
	seen := map[string]bool{}
	for _, file := range result.Files {
		public := "purescript/" + file.Path
		pkg, _, _ := strings.Cut(file.Path, "/")
		if seen[public] || !outputPath(file.Kind, file.Module, public) ||
			(file.Kind != "package-init" && !packages[pkg]) || (file.Module != "" && !owners[file.Module]) {
			return nil, nil, fmt.Errorf("unowned emitted Go file: %s", file.Path)
		}
		seen[public] = true
		source := filepath.Join(stage, "packages", filepath.FromSlash(file.Path))
		if file.ReusePublished && outputDir != "" {
			source = filepath.Join(outputDir, "purescript", filepath.FromSlash(file.Path))
		}
		object := Object{file.SHA256, file.Bytes}
		if !validObject(object) {
			return nil, nil, fmt.Errorf("invalid expected emitted Go object: %s", file.Path)
		}
		expected[public] = object
		files = append(files, StagedOutput{public, file.Kind, file.Module, source})
	}
	if !seen["purescript/init_all/init.go"] || !seen["purescript/init_external/init.go"] {
		return nil, nil, fmt.Errorf("missing Go initialization packages")
	}
	for pkg := range packages {
		if !seen["purescript/"+pkg+"/zz_gopurs_order.go"] {
			return nil, nil, fmt.Errorf("missing Go package order file: %s", pkg)
		}
	}
	return files, expected, nil
}

// Grouped sources can replace tens of megabytes for a one-line edit. Once a
// package publication commits, retain only the current manifest's objects.
// Readers freeze their module inputs under this same lock into private stages;
// publishers put every object before committing, including reused inputs.
func (s store) retirePackageObjects() error {
	lockPath := publicLockPath(s.root)
	if info, err := os.Lstat(lockPath); err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("cache lock is not a regular file")
	}
	lock, err := os.OpenFile(lockPath, os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	if err := s.ensurePacks(); err != nil {
		return err
	}
	// Another publisher may have run since this session committed. Read its
	// current roots under the lock, and leave incomplete transactions alone.
	manifest, _ := s.readManifest()
	if manifest == nil || manifest.Snapshot.Output != s.root {
		return nil
	}
	owned, err := s.readOwnership()
	if err != nil {
		return err
	}
	if !sameOwnership(owned, manifest.Outputs) {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(s.cache, "current.json"))
	if err != nil {
		return err
	}
	var current pointer
	if err := strictJSON(data, &current); err != nil {
		return err
	}
	return s.retirePackageObjectsLocked(manifest, current.Manifest.SHA256)
}

func (s *store) retirePackageObjectsLocked(manifest *Manifest, manifestSHA string) error {
	retained := map[string]bool{manifestSHA: true}
	for _, output := range manifest.Outputs {
		retained[output.Object.SHA256] = true
	}
	for _, artifact := range retainedArtifacts(*manifest) {
		retained[artifact.Object.SHA256] = true
	}
	for _, module := range manifest.Modules {
		for _, source := range module.Sources {
			retained[source.Object.SHA256] = true
		}
	}
	directory := filepath.Join(s.cache, "objects")
	info, err := os.Lstat(directory)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("cache directory is not a real directory: %s", directory)
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.Type().IsRegular() && digestPattern.MatchString(entry.Name()) && !retained[entry.Name()] {
			if err := os.Remove(filepath.Join(directory, entry.Name())); err != nil {
				return err
			}
		}
	}
	return s.retirePackObjects(manifest)
}
