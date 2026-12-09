package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"gopurs/c1c"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
)

// preparePackageOverlay builds a private package result from the last complete
// publication. It never mutates public output; any missing proof returns an
// empty reason and the caller runs the full planner.
func preparePackageOverlay(stage string, state *buildSession, entries []string, request *packageFileRequest) (*packageOverlayRecord, string, error) {
	return preparePackageOverlaySnapshot(stage, state, entries, request, nil)
}

// preferInPlaceSectionUpdate compares Go's exact recompilation blast radius for
// updating a single-section module in place inside its existing bundle versus
// relocating it into a new overlay package and rewriting its callers.
// In Go, editing package P in place without changing export data recompiles P
// and its direct importers. Relocating a module into a new overlay package
// rewrites every caller package C (changing C's source & contentID), which in
// turn forces all direct importers of every C to recompile. When P is not a
// giant monolithic bundle and the in-place blast radius is strictly smaller
// than the overlay cascade, updating P in place saves both overlay work and Go
// package recompilations.
func preferInPlaceSectionUpdate(previous *packagePlanResult, sources map[string]verifiedPackageFile, packagePath string, sec overlaySectionRef) bool {
	if len(sec.bundle.source) > 512*1024 {
		return false
	}
	origPkg := sec.bundle.packageName
	importers := map[string][]string{}
	for _, pkg := range previous.Packages {
		for _, dep := range pkg.Dependencies {
			importers[dep] = append(importers[dep], pkg.Name)
		}
	}
	directOrig := importers[origPkg]
	if len(directOrig) == 0 {
		return false
	}
	// Quick lower-bound check: if no direct importer of origPkg has its own
	// importers, overlay cannot cause a 2nd-hop cascade.
	anySecondHop := false
	for _, imp := range directOrig {
		if len(importers[imp]) > 0 {
			anySecondHop = true
			break
		}
	}
	if !anySecondHop {
		return false
	}
	exported := exportedNames(sec.section.names)
	if len(exported) == 0 {
		return false
	}
	oldImportPath := packagePath + "/" + origPkg
	bundleByPkg := map[string]verifiedPackageFile{}
	for _, f := range previous.Files {
		if f.Kind == "package" {
			if src, ok := sources[f.Path]; ok {
				pkgName := filepath.Dir(filepath.ToSlash(f.Path))
				bundleByPkg[pkgName] = src
			}
		}
	}
	overlayAffected := map[string]bool{}
	for _, imp := range directOrig {
		src, ok := bundleByPkg[imp]
		if !ok {
			continue
		}
		alias := src.imports[oldImportPath]
		if alias == "" || alias == "_" || alias == "." {
			continue
		}
		callsChanged := false
		for _, sym := range exported {
			if strings.Contains(src.source, alias+"."+sym) {
				callsChanged = true
				break
			}
		}
		if callsChanged {
			overlayAffected[imp] = true
			for _, secondHop := range importers[imp] {
				overlayAffected[secondHop] = true
			}
		}
	}
	if len(overlayAffected) == 0 {
		return false
	}
	inPlaceRecompiles := 1 + len(directOrig)
	overlayRecompiles := 1 + len(overlayAffected)
	return inPlaceRecompiles < overlayRecompiles
}

func preferInPlaceSectionUpdateLazy(output string, previous *packagePlanResult, partialSources map[string]verifiedPackageFile, packagePath string, sec overlaySectionRef) bool {
	if len(sec.bundle.source) > 512*1024 {
		return false
	}
	origPkg := sec.bundle.packageName
	importers := map[string][]string{}
	for _, pkg := range previous.Packages {
		for _, dep := range pkg.Dependencies {
			importers[dep] = append(importers[dep], pkg.Name)
		}
	}
	directOrig := importers[origPkg]
	if len(directOrig) == 0 {
		return false
	}
	anySecondHop := false
	for _, imp := range directOrig {
		if len(importers[imp]) > 0 {
			anySecondHop = true
			break
		}
	}
	if !anySecondHop {
		return false
	}
	if len(exportedNames(sec.section.names)) == 0 {
		return false
	}
	wantPkg := make(map[string]bool, len(directOrig))
	for _, imp := range directOrig {
		wantPkg[imp] = true
	}
	var toRead []packagePlanFile
	for _, f := range previous.Files {
		if f.Kind == "package" {
			pkgName := filepath.Dir(filepath.ToSlash(f.Path))
			if wantPkg[pkgName] {
				if _, already := partialSources[f.Path]; !already {
					toRead = append(toRead, f)
				}
			}
		}
	}
	if len(toRead) > 0 {
		loaded := make([]verifiedPackageFile, len(toRead))
		if err := boundedEach(len(toRead), func(i int) error {
			v, rErr := readSinglePackagePlanFile(output, toRead[i])
			if rErr != nil {
				return rErr
			}
			loaded[i] = v
			return nil
		}); err != nil {
			return false
		}
		for i, f := range toRead {
			partialSources[f.Path] = loaded[i]
		}
	}
	return preferInPlaceSectionUpdate(previous, partialSources, packagePath, sec)
}

func preparePackageOverlaySnapshot(stage string, state *buildSession, entries []string, request *packageFileRequest, snapshot *packagePlanSnapshot) (*packageOverlayRecord, string, error) {
	return preparePackageOverlaySnapshotMode(stage, state, entries, request, snapshot, true)
}

func preparePackageOverlaySnapshotMode(stage string, state *buildSession, entries []string, request *packageFileRequest, snapshot *packagePlanSnapshot, stageUnchanged bool) (*packageOverlayRecord, string, error) {
	if snapshot == nil {
		planDir := filepath.Join(cacheDirectory(state.Spec), "go-packages", "plan-v1")
		previous, err := readPackageRequest(filepath.Join(planDir, "request.json"))
		if err != nil {
			return nil, "missing previous request", nil
		}
		result, err := readPackagePlan(filepath.Join(planDir, "result.json"))
		if err != nil {
			return nil, "missing previous result", nil
		}
		if _, err := readPackagePlanFilesWithMode(state.Spec.Output, result, false); err != nil {
			return nil, "published plan is stale", nil
		}
		snapshot = &packagePlanSnapshot{request: previous, result: result, sources: nil}
	}
	previous, previousResult := snapshot.request, snapshot.result
	ensureAllSources := func() error {
		if snapshot.sources != nil {
			return nil
		}
		sources, err := readPackagePlanFilesWithMode(state.Spec.Output, previousResult, true)
		if err != nil {
			return err
		}
		snapshot.sources = sources
		return nil
	}
	changed, reason := changedPackageSource(previous, request)
	if reason != "" {
		return nil, reason, nil
	}
	if !strings.HasPrefix(changed.Owner, "generated/") || changed.Module == "" {
		return nil, "changed source is not a generated module", nil
	}
	module := changed.Module
	overlay := readOverlayRecord(cacheDirectory(state.Spec))
	if overlay != nil {
		if overlay.Module != module || overlay.SourcePath != changed.Path || overlay.PlanHash != previousResult.PlanHash {
			return nil, "previous overlay does not cover this edit", nil
		}
	}
	overlayPackage := overlayPackageName(module)
	if overlay != nil {
		overlayPackage = overlay.Package
	}
	if overlay == nil && committedPackageFiles(stage, *state, previousResult) {
		source, readErr := os.ReadFile(changed.Source)
		if readErr == nil && digest(source) == changed.SHA256 {
			literals := packageLiteralChanges(stage, state, previous, changed, source)
			if literals != nil {
				marker := sourceMarker + hex.EncodeToString([]byte(changed.Path)) + "\n"
				if snapshot.sources == nil {
					if bundleMap := loadSourceBundlesCache(cacheDirectory(state.Spec), previousResult); bundleMap != nil {
						if bundlePaths := bundleMap[changed.Path]; len(bundlePaths) >= 1 {
							byPath := make(map[string]packagePlanFile, len(previousResult.Files))
							for _, f := range previousResult.Files {
								byPath[f.Path] = f
							}
							partialSources := make(map[string]verifiedPackageFile, len(bundlePaths))
							loadOK := true
							for _, bp := range bundlePaths {
								f, okF := byPath[bp]
								if !okF {
									loadOK = false
									break
								}
								v, rErr := readSinglePackagePlanFile(state.Spec.Output, f)
								if rErr != nil {
									loadOK = false
									break
								}
								partialSources[bp] = v
							}
							if loadOK {
								count := 0
								for _, file := range partialSources {
									count += strings.Count(file.source, marker)
								}
								if count >= 1 {
									index, indexErr := loadOverlayIndexForSource(previousResult, partialSources, overlayPackage, changed.Path)
									if indexErr == nil {
										secs := index.sections[changed.Path]
										if len(secs) > 1 || (len(secs) == 1 && (len(secs[0].bundle.sections) == 1 || preferInPlaceSectionUpdateLazy(state.Spec.Output, previousResult, partialSources, request.PackagePath, secs[0]))) {
											return preparePackageSectionsProvenMode(stage, state, entries, request, previous, previousResult, index, changed, literals, stageUnchanged)
										}
									}
								}
							}
						}
					}
				}
				if err := ensureAllSources(); err != nil {
					return nil, "published plan is stale", nil
				}
				count := 0
				for _, file := range snapshot.sources {
					count += strings.Count(file.source, marker)
				}
				if count >= 1 {
					index, indexErr := loadOverlayIndexForSource(previousResult, snapshot.sources, overlayPackage, changed.Path)
					if indexErr != nil {
						return nil, "published bundles are not reusable", nil
					}
					secs := index.sections[changed.Path]
					if len(secs) > 1 || (len(secs) == 1 && (len(secs[0].bundle.sections) == 1 || preferInPlaceSectionUpdate(previousResult, snapshot.sources, request.PackagePath, secs[0]))) {
						return preparePackageSectionsProvenMode(stage, state, entries, request, previous, previousResult, index, changed, literals, stageUnchanged)
					}
				}
			}
		}
	}
	if err := ensureAllSources(); err != nil {
		return nil, "published plan is stale", nil
	}
	index, err := loadOverlayIndexCached(cacheDirectory(state.Spec), previousResult, snapshot.sources, overlayPackage, "")
	if err != nil {
		return nil, "published bundles are not reusable", nil
	}
	if overlay == nil {
		secs := index.sections[changed.Path]
		if len(secs) > 1 || (len(secs) == 1 && (len(secs[0].bundle.sections) == 1 || preferInPlaceSectionUpdate(previousResult, snapshot.sources, request.PackagePath, secs[0]))) {
			return preparePackageSections(stage, state, entries, request, previous, previousResult, index, changed)
		}
	}
	reference, originalPackage, err := index.activeSection(changed.Path, previousResult, overlay, entries)
	if err != nil {
		return nil, err.Error(), nil
	}
	oldSource := sectionSource(reference)
	oldDecls, err := inspectModuleSource(oldSource, index.symbolLookup(reference.bundle.packageName), reference.bundle.aliases, externalAliases(reference.bundle.imports))
	if err != nil {
		return nil, "previous module source is not reusable", nil
	}
	for _, alias := range reference.bundle.imports {
		if alias == "." {
			return nil, "published package uses a dot import", nil
		}
	}
	newSourceBytes, err := os.ReadFile(changed.Source)
	if err != nil {
		return nil, "", err
	}
	newSource := string(newSourceBytes)
	if digest(newSourceBytes) != changed.SHA256 {
		return nil, "generated source changed during preparation", nil
	}
	newImports, newAliases, err := parseBundleImports(newSourceBytes, "purescript")
	if err != nil {
		return nil, "", err
	}
	for _, alias := range newImports {
		if alias == "." || alias == "_" {
			return nil, "new module source uses a dot or blank import", nil
		}
	}
	newDecls, err := inspectModuleSource(newSource, index.symbolLookup(reference.bundle.packageName), newAliases, externalAliases(newImports))
	if err != nil {
		return nil, "new module source is not parseable", nil
	}
	if request.PruneDead && len(newDecls.names) > len(oldDecls.names) {
		if prunedSource, prunedDecls, ok := pruneOverlaySourceToPublished(newSource, oldDecls, newDecls, index.symbolLookup(reference.bundle.packageName), newAliases, externalAliases(newImports)); ok {
			newSource = prunedSource
			newDecls = prunedDecls
		}
	}
	if reason, ok := compareDeclarations(oldDecls, newDecls); !ok {
		return nil, reason, nil
	}
	for _, declaration := range []*moduleDecls{oldDecls, newDecls} {
		switch {
		case declaration.hasType:
			return nil, "module declares a type", nil
		case declaration.hasMethod:
			return nil, "module declares a method", nil
		case declaration.hasInit:
			return nil, "module declares init", nil
		case declaration.hasVarValue:
			return nil, "module has an initialized package variable", nil
		}
	}
	for declaration, references := range oldDecls.references {
		for reference := range references {
			pkg, symbol, _ := strings.Cut(reference, "\x00")
			if pkg == originalPackage && !ast.IsExported(symbol) && !oldDecls.names[symbol] {
				return nil, "module references a private symbol of its package: " + declaration, nil
			}
			if pkg != originalPackage && !ast.IsExported(symbol) {
				return nil, "module references a private symbol of another package: " + symbol, nil
			}
		}
	}
	// A package that keeps the old bundle cannot call the overlay (that would
	// be an import cycle). Any intra-package use of the edited module is a
	// fallback, not a silently stale call site. A textual search over the
	// other sections is conservative and avoids re-parsing a 28 MB bundle.
	if overlay == nil {
		var otherSections strings.Builder
		for _, candidate := range reference.bundle.sections {
			if candidate.path == changed.Path {
				continue
			}
			otherSections.WriteString(candidate.source)
			otherSections.WriteByte('\n')
		}
		others := otherSections.String()
		wanted := map[string]bool{}
		for name := range oldDecls.names {
			if name != "init" && name != "_" {
				wanted[name] = true
			}
		}
		if anyIdentifier(others, wanted) {
			return nil, "another module in the same package calls the edited module", nil
		}
	}
	if overlay == nil && overlayPackage == originalPackage {
		return nil, "overlay package collides with its source package", nil
	}
	overlaySource, dependencies, err := c1c.BuildOverlaySource(overlayPackage, newSource, index.exported, func(pkg string) string {
		return request.PackagePath + "/" + pkg
	})
	if err != nil {
		return nil, "overlay source generation failed", nil
	}
	if err := c1c.CompileCheck(overlayPackage, overlaySource); err != nil {
		return nil, "overlay source does not parse", nil
	}
	dependencyNames := []string{}
	for _, dependency := range dependencies {
		if dependency.Package == overlayPackage {
			return nil, "overlay imports itself", nil
		}
		dependencyNames = append(dependencyNames, dependency.Package)
	}
	sort.Strings(dependencyNames)

	symbols := exportedNames(oldDecls.names)
	if len(symbols) == 0 {
		return nil, "edited module has no exported symbols to redirect", nil
	}

	packages := append([]packagePlanPackage{}, previousResult.Packages...)
	packageByName := map[string]*packagePlanPackage{}
	for i := range packages {
		packageByName[packages[i].Name] = &packages[i]
	}
	existingOverlay := packageByName[overlayPackage]
	if overlay == nil && existingOverlay != nil {
		return nil, "overlay package already exists without a record", nil
	}
	newBundlePath := overlayPackage + "/" + packageBundleName
	newOrderPath := overlayPackage + "/zz_gopurs_order.go"
	replacements := map[string]string{}
	rewritten := map[string]bool{}
	for _, file := range previousResult.Files {
		if overlay != nil {
			break
		}
		bundle := index.bundles[file.Path]
		if bundle == nil {
			continue
		}
		if bundle.packageName == overlayPackage {
			continue
		}
		oldPath := request.PackagePath + "/" + originalPackage
		alias, ok := bundle.imports[oldPath]
		if !ok {
			continue
		}
		if alias == "." {
			return nil, "dependent package uses a dot import", nil
		}
		if alias == "_" {
			continue
		}
		needs := false
		for _, symbol := range symbols {
			if strings.Contains(bundle.source, alias+"."+symbol) {
				needs = true
				break
			}
		}
		if !needs {
			continue
		}
		rewrittenSource, changedSource, err := c1c.RewritePackageReferencesAs(bundle.source, oldPath, request.PackagePath+"/"+overlayPackage,
			freeRewriteAlias(bundle.source), symbols)
		if err != nil {
			return nil, "dependent package rewrite failed", nil
		}
		if !changedSource {
			return nil, "dependent package references the edited module without a rewrite", nil
		}
		for _, symbol := range symbols {
			if strings.Contains(rewrittenSource, alias+"."+symbol) {
				return nil, "dependent package kept a stale reference", nil
			}
		}
		replacements[file.Path] = rewrittenSource
		rewritten[bundle.packageName] = true
	}
	if overlay == nil {
		declarations := 0
		for name := range newDecls.names {
			if name != "init" && name != "_" {
				declarations++
			}
		}
		if declarations == 0 {
			return nil, "overlay module has no declarations", nil
		}
		dependencySet := map[string]bool{}
		for _, name := range dependencyNames {
			if _, ok := packageByName[name]; !ok {
				return nil, "overlay dependency is not in the published plan", nil
			}
			dependencySet[name] = true
		}
		dependencies := make([]string, 0, len(dependencySet))
		for name := range dependencySet {
			dependencies = append(dependencies, name)
		}
		sort.Strings(dependencies)
		packages = append(packages, packagePlanPackage{Name: overlayPackage, Dependencies: dependencies, Declarations: declarations})
		packageByName[overlayPackage] = &packages[len(packages)-1]
	} else {
		if existingOverlay == nil {
			return nil, "overlay package disappeared from the plan", nil
		}
		if !reflect.DeepEqual(existingOverlay.Dependencies, dependencyNames) {
			return nil, "overlay package dependencies changed", nil
		}
	}
	// Appending the overlay may reallocate the package slice; refresh pointers
	// before rewriting dependent dependency sets.
	packageByName = map[string]*packagePlanPackage{}
	for i := range packages {
		packageByName[packages[i].Name] = &packages[i]
	}
	for name := range rewritten {
		pkg := packageByName[name]
		if pkg == nil {
			return nil, "rewritten package is missing from the plan", nil
		}
		found := false
		for _, dependency := range pkg.Dependencies {
			if dependency == overlayPackage {
				found = true
			}
		}
		if !found {
			pkg.Dependencies = append(pkg.Dependencies, overlayPackage)
			sort.Strings(pkg.Dependencies)
		}
	}
	ordered, err := topologicalPackages(packages)
	if err != nil {
		return nil, "overlay package graph is not reusable", nil
	}
	packages = ordered

	// Stage every published package file, replacing only proven objects.
	directory := filepath.Join(stage, "packages")
	complete := false
	defer func() {
		if !complete {
			os.RemoveAll(directory)
		}
	}()
	files := append([]packagePlanFile{}, previousResult.Files...)
	seenBundle := false
	seenOrder := false
	skipClone := make(map[string]bool, len(replacements)+1)
	skipClone[newBundlePath] = true
	for p := range replacements {
		skipClone[p] = true
	}
	for i := range files {
		if files[i].Path == newBundlePath {
			seenBundle = true
		}
		if files[i].Path == newOrderPath {
			seenOrder = true
		}
	}
	if !stageUnchanged {
		if err := os.Mkdir(directory, 0700); err != nil {
			return nil, "", err
		}
		for i := range files {
			file := &files[i]
			if replacement, ok := replacements[file.Path]; ok {
				data := []byte(replacement)
				file.SHA256, file.Bytes, file.ReusePublished = digest(data), int64(len(data)), false
				if err := writePackagesFile(filepath.Join(directory, filepath.FromSlash(file.Path)), replacement); err != nil {
					return nil, "", err
				}
			} else if file.Path != newBundlePath {
				file.ReusePublished = true
			}
		}
	} else {
		clonedTree := clonePublishedPackagesTree(filepath.Join(state.Spec.Output, "purescript"), directory, files, skipClone)
		if clonedTree {
			for i := range files {
				file := &files[i]
				file.ReusePublished = false
				if replacement, ok := replacements[file.Path]; ok {
					data := []byte(replacement)
					file.SHA256, file.Bytes = digest(data), int64(len(data))
					if err := writePackagesFile(filepath.Join(directory, filepath.FromSlash(file.Path)), replacement); err != nil {
						return nil, "", err
					}
				}
			}
		} else {
			if err := os.Mkdir(directory, 0700); err != nil {
				return nil, "", err
			}
			dirs := map[string]bool{}
			for i := range files {
				if files[i].Path == newBundlePath {
					continue
				}
				dir := filepath.Dir(filepath.Join(directory, filepath.FromSlash(files[i].Path)))
				if !dirs[dir] {
					dirs[dir] = true
					if err := os.MkdirAll(dir, 0700); err != nil {
						return nil, "", err
					}
				}
			}
			if err := boundedEach(len(files), func(i int) error {
				file := &files[i]
				file.ReusePublished = false
				if file.Path == newBundlePath {
					return nil
				}
				destination := filepath.Join(directory, filepath.FromSlash(file.Path))
				if replacement, ok := replacements[file.Path]; ok {
					data := []byte(replacement)
					file.SHA256, file.Bytes = digest(data), int64(len(data))
					return os.WriteFile(destination, data, 0600)
				}
				return linkOrCopy(filepath.Join(state.Spec.Output, "purescript", filepath.FromSlash(file.Path)), destination)
			}); err != nil {
				return nil, "", err
			}
		}
	}
	overlayBytes := []byte(overlaySource)
	if seenBundle {
		for i := range files {
			if files[i].Path == newBundlePath {
				files[i].SHA256, files[i].Bytes, files[i].ReusePublished = digest(overlayBytes), int64(len(overlayBytes)), false
			}
		}
	} else {
		files = append(files, packagePlanFile{Path: newBundlePath, Kind: "package", SHA256: digest(overlayBytes), Bytes: int64(len(overlayBytes))})
	}
	if err := writePackagesFile(filepath.Join(directory, filepath.FromSlash(newBundlePath)), overlaySource); err != nil {
		return nil, "", err
	}
	orderPath := filepath.Join(directory, filepath.FromSlash(newOrderPath))
	if !seenOrder {
		var order strings.Builder
		fmt.Fprintf(&order, "package %s\n", overlayPackage)
		if len(dependencyNames) > 0 {
			order.WriteString("\nimport (\n")
			for _, name := range dependencyNames {
				fmt.Fprintf(&order, "\t_ %q\n", request.PackagePath+"/"+name)
			}
			order.WriteString(")\n")
		}
		content := order.String()
		if err := writePackagesFile(orderPath, content); err != nil {
			return nil, "", err
		}
		files = append(files, packagePlanFile{Path: newOrderPath, Kind: "order", SHA256: digest([]byte(content)), Bytes: int64(len(content))})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })

	placements := append([]packagePlanEntry{}, previousResult.Entries...)
	unit := strings.TrimSuffix(changed.Path, ".go")
	for i := range placements {
		if placements[i].Symbol.Owner == "generated/"+unit && placements[i].Symbol.Name == "Get_"+unit+"_main" {
			placements[i].Package = request.PackagePath + "/" + overlayPackage
		}
	}
	hashParts := []string{previousResult.PlanHash, module, changed.Path, digest(overlayBytes)}
	hashParts = append(hashParts, symbols...)
	hashParts = append(hashParts, dependencyNames...)
	result := packagePlanResult{Format: packageFilesFormat, PlanHash: Key("go-package-overlay", hashParts...),
		Packages: packages, Files: files, Entries: placements}
	encoded, err := json.Marshal(result)
	if err != nil {
		return nil, "", err
	}
	if err := os.WriteFile(filepath.Join(stage, "package-result.json"), encoded, 0400); err != nil {
		return nil, "", err
	}
	if _, err := packageOutputsInOutput(stage, state.Spec.Output, state.Modules, entries); err != nil {
		os.Remove(filepath.Join(stage, "package-result.json"))
		return nil, "overlay result does not satisfy the package contract", nil
	}
	record := &packageOverlayRecord{Format: packageOverlayFormat, PlanHash: result.PlanHash, Module: module,
		SourcePath: changed.Path, Package: overlayPackage, OriginalPackage: originalPackage, Symbols: symbols}
	recordData, err := json.Marshal(record)
	if err != nil {
		return nil, "", err
	}
	if err := os.WriteFile(filepath.Join(stage, "package-overlay.json"), recordData, 0400); err != nil {
		return nil, "", err
	}
	complete = true
	return record, "", nil
}
