package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const Schema = 1
const Format = "gopurs-build-cache"

// Keys use byte-length framing, not a host's JSON serialization or ADT layout.
// Every component is UTF-8; sorted sets are ordered by UTF-8 bytes.
func Key(domain string, parts ...string) string {
	h := sha256.New()
	for _, part := range append([]string{Format, strconv.Itoa(Schema), domain}, parts...) {
		fmt.Fprintf(h, "%d:", len(part))
		h.Write([]byte(part))
	}
	return hex.EncodeToString(h.Sum(nil))
}

type Setting struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// file includes absence and symlink resolution. directory observes immediate
// entries (for the FFI resolver's search-root inventory). tast observes exactly
// the immediate <module>/corefn.json files, without decoding them.
type Input struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	Path string `json:"path"`
}

type Spec struct {
	Workspace string    `json:"workspace"`
	Output    string    `json:"output"`
	Compiler  []Input   `json:"compiler"`
	Options   []Setting `json:"options"`
	Inputs    []Input   `json:"inputs"`
}

type Fingerprint struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Path     string `json:"path"`
	Resolved string `json:"resolved"`
	State    string `json:"state"`
	Digest   string `json:"digest"`
}

type Snapshot struct {
	Workspace string        `json:"workspace"`
	Output    string        `json:"output"`
	Compiler  string        `json:"compiler"`
	Key       string        `json:"key"`
	Inputs    []Fingerprint `json:"inputs"`
}

type Object struct {
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

type OwnedOutput struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	Module string `json:"module"`
	Object Object `json:"object"`
}

type StagedOutput struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	Module string `json:"module"`
	Source string `json:"source"`
}

type Artifact struct {
	Codec  string `json:"codec"`
	Object Object `json:"object"`
}

type StagedArtifact struct {
	Codec  string `json:"codec"`
	Source string `json:"source"`
	data   []byte
}

// The package resolver consumes the unqualified module/FFI source again after
// an edit. Its compressed object is private, never a compiler-owned Go output.
type ModuleSource struct {
	Kind   string `json:"kind"`
	Codec  string `json:"codec"`
	Object Object `json:"object"`
	Raw    Object `json:"raw"`
}

type StagedModuleSource struct {
	Kind   string `json:"kind"`
	Source string `json:"source"`
}

// A module memo is all-or-nothing. These are independent semantic environments,
// not merely an import/signature hash. Their producer must include absent reads,
// inlined bodies, ABI/layouts and transitive caller specialization demands.
type ModuleMemo struct {
	Name                 string         `json:"name"`
	Prepared             string         `json:"prepared"`
	OptimizerEnvironment string         `json:"optimizerEnvironment"`
	EmitterEnvironment   string         `json:"emitterEnvironment"`
	CallerDemands        string         `json:"callerDemands"`
	Metadata             string         `json:"metadata,omitempty"`
	FFIDigest            string         `json:"ffiDigest,omitempty"`
	Parts                []Artifact     `json:"parts"`
	Reads                *Artifact      `json:"reads,omitempty"`
	Capsule              *Artifact      `json:"capsule,omitempty"`
	PostPbo              *Artifact      `json:"postPbo,omitempty"`
	Sources              []ModuleSource `json:"sources,omitempty"`
}

type StagedModule struct {
	Inherited            bool                 `json:"inherited,omitempty"`
	Name                 string               `json:"name"`
	Prepared             string               `json:"prepared"`
	OptimizerEnvironment string               `json:"optimizerEnvironment"`
	EmitterEnvironment   string               `json:"emitterEnvironment"`
	CallerDemands        string               `json:"callerDemands"`
	Metadata             string               `json:"metadata,omitempty"`
	FFIDigest            string               `json:"ffiDigest,omitempty"`
	Parts                []StagedArtifact     `json:"parts"`
	Reads                *StagedArtifact      `json:"reads,omitempty"`
	Capsule              *StagedArtifact      `json:"capsule,omitempty"`
	PostPbo              *StagedArtifact      `json:"postPbo,omitempty"`
	Sources              []StagedModuleSource `json:"sources,omitempty"`
}

type Manifest struct {
	Format   string        `json:"format"`
	Schema   int           `json:"schema"`
	Snapshot Snapshot      `json:"snapshot"`
	Outputs  []OwnedOutput `json:"outputs"`
	// Module order is the producer's canonical dependency order, never map order.
	Modules     []ModuleMemo `json:"modules"`
	Diagnostics *Artifact    `json:"diagnostics"`
	GoMod       string       `json:"goMod"`
	GoSum       string       `json:"goSum"`
}

type Request struct {
	Schema            int             `json:"schema"`
	Operation         string          `json:"operation"`
	Spec              Spec            `json:"spec"`
	ExpectedKey       string          `json:"expectedKey"`
	Outputs           []StagedOutput  `json:"outputs"`
	Modules           []StagedModule  `json:"modules"`
	Diagnostics       *StagedArtifact `json:"diagnostics"`
	checkLegacy       bool
	retireAfterCommit bool
	inherited         *Manifest // private session snapshot; never accepted over JSON
	inheritedStore    *store
	expectedOutputs   map[string]Object // internal package references; never accepted over JSON
	observedTast      map[string]tastObservedModule
	tastDirStamp      fileStatStamp
	hasTastDir        bool
	expectedSnap      *Snapshot
}

type Response struct {
	Schema       int                           `json:"schema"`
	Status       string                        `json:"status"`
	Reason       string                        `json:"reason,omitempty"`
	Snapshot     *Snapshot                     `json:"snapshot,omitempty"`
	Manifest     *Manifest                     `json:"manifest,omitempty"`
	observedTast map[string]tastObservedModule // internal reuse between lookup and freeze
	tastDirStamp fileStatStamp
	hasTastDir   bool
}

var digestPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
var goPackagePattern = regexp.MustCompile(`^p_(root|[0-9a-f]{32})$`)

var moduleCodecs = []string{"pbo/backend-v2", "pbo/implementations-v1", "pbo/directives-v1", "gopurs/workers-v5"}

const moduleReadsCodec = "gopurs/reads-owners-v1"
const modulePostPboCodec = "gopurs/post-pbo-v1"

func validModule(name string) bool {
	if name == "" || strings.ContainsAny(name, "/\\\x00") {
		return false
	}
	for _, part := range strings.Split(name, ".") {
		if part == "" {
			return false
		}
	}
	return true
}

func outputPath(kind, module, path string) bool {
	if filepath.IsAbs(path) || strings.ContainsAny(path, "\\\x00") || filepath.ToSlash(filepath.Clean(path)) != path {
		return false
	}
	goName := strings.ReplaceAll(module, ".", "_")
	switch kind {
	case "module":
		return validModule(module) && path == "purescript/"+goName+".go"
	case "ffi":
		return validModule(module) && path == "purescript/"+goName+"_ffi.go"
	case "runtime":
		if module != "" {
			return false
		}
		switch path {
		case "gopurs_runtime/runtime.go", "gopurs_runtime/simd_asm.go", "gopurs_runtime/simd_generic.go", "gopurs_runtime/simd_arm64.s", "gopurs_runtime/simd_amd64.s", "gopurs_runtime/gpu_darwin.go", "gopurs_runtime/gpu_darwin_arm64.s", "gopurs_runtime/gpu_stub.go":
			return true
		}
		return false
	case "entry":
		return validModule(module) && (path == "main/main.go" || path == module+"/main/main.go")
	case "package", "ffi-package", "order", "package-init":
		parts := strings.Split(path, "/")
		if len(parts) != 3 || parts[0] != "purescript" {
			return false
		}
		if kind == "package-init" {
			return module == "" && (parts[1] == "init_all" || parts[1] == "init_external") && parts[2] == "init.go"
		}
		if !goPackagePattern.MatchString(parts[1]) {
			return false
		}
		if kind == "order" {
			return module == "" && parts[2] == "zz_gopurs_order.go"
		}
		if kind == "package" && module == "" {
			return parts[2] == "0_gopurs_package.go"
		}
		suffix := ".go"
		if kind == "ffi-package" {
			suffix = "_ffi.go"
		}
		return validModule(module) && parts[2] == goName+suffix
	}
	return false
}

// Legacy runtime assembly files removed in newer compilers remain valid in prior
// ownership journals and manifests so incremental builds delete them cleanly.
func legacyOwnedOutputPath(kind, module, path string) bool {
	if outputPath(kind, module, path) {
		return true
	}
	if kind == "runtime" && module == "" {
		switch path {
		case "gopurs_runtime/simd_asm.go", "gopurs_runtime/simd_arm64.s", "gopurs_runtime/simd_amd64.s", "gopurs_runtime/gpu_darwin.go", "gopurs_runtime/gpu_darwin_arm64.s", "gopurs_runtime/gpu_stub.go":
			return true
		}
	}
	return false
}

func validObject(obj Object) bool {
	return digestPattern.MatchString(obj.SHA256) && obj.Bytes >= 0 && obj.Bytes <= 9007199254740991
}

func validateManifest(m Manifest) error {
	if m.Format != Format || m.Schema != Schema {
		return fmt.Errorf("manifest-version")
	}
	if !digestPattern.MatchString(m.Snapshot.Key) || !digestPattern.MatchString(m.Snapshot.Compiler) {
		return fmt.Errorf("manifest-key")
	}
	if m.GoMod != "create-if-absent" || m.GoSum != "external" {
		return fmt.Errorf("module-ownership")
	}
	seen := map[string]bool{}
	previous := ""
	for _, out := range m.Outputs {
		if !legacyOwnedOutputPath(out.Kind, out.Module, out.Path) || !validObject(out.Object) || seen[out.Path] || out.Path < previous {
			return fmt.Errorf("output-inventory")
		}
		seen[out.Path] = true
		previous = out.Path
	}
	seen = map[string]bool{}
	for _, mod := range m.Modules {
		if !validModule(mod.Name) || seen[mod.Name] {
			return fmt.Errorf("module-inventory")
		}
		seen[mod.Name] = true
		for _, key := range []string{mod.Prepared, mod.OptimizerEnvironment, mod.EmitterEnvironment, mod.CallerDemands} {
			if !digestPattern.MatchString(key) {
				return fmt.Errorf("module-environment")
			}
		}
		if len(mod.Parts) != len(moduleCodecs) {
			return fmt.Errorf("module-parts")
		}
		for i, part := range mod.Parts {
			// Keep legacy manifests readable for ownership and recovery. The typed
			// producer only reuses a backend whose business codec it understands.
			legacyBody := i == 0 && part.Codec == "pbo/backend-v1"
			legacyWorkers := i == 3 && (part.Codec == "gopurs/workers-v1" || part.Codec == "gopurs/workers-v2" || part.Codec == "gopurs/workers-v3" || part.Codec == "gopurs/workers-v4")
			if (part.Codec != moduleCodecs[i] && !legacyBody && !legacyWorkers) || !validObject(part.Object) {
				return fmt.Errorf("module-codec")
			}
		}
		if mod.Reads != nil && (mod.Reads.Codec != moduleReadsCodec || !validObject(mod.Reads.Object)) {
			return fmt.Errorf("module-reads-codec")
		}
		if mod.PostPbo != nil && (mod.PostPbo.Codec != modulePostPboCodec || !validObject(mod.PostPbo.Object)) {
			return fmt.Errorf("module-post-pbo-codec")
		}
		if len(mod.Sources) > 2 {
			return fmt.Errorf("module-source-inventory")
		}
		for i, source := range mod.Sources {
			if source.Kind != []string{"module", "ffi"}[i] || source.Codec != moduleSourceCodec || !validObject(source.Object) || !validObject(source.Raw) {
				return fmt.Errorf("module-source-codec")
			}
		}
	}
	if m.Diagnostics != nil && (m.Diagnostics.Codec != "gopurs/diagnostics-v1" || !validObject(m.Diagnostics.Object)) {
		return fmt.Errorf("diagnostic-codec")
	}
	return nil
}

// The driver records PBO read owners as newline-delimited module names.
// Empty input proves no reads; an absent artifact provides no such proof.
func validateReadOwners(data []byte) error {
	for _, owner := range strings.Split(string(data), "\n") {
		if owner != "" && (!validModule(owner) || strings.ContainsAny(owner, " \t\r")) {
			return fmt.Errorf("module-reads-owner")
		}
	}
	return nil
}

func sortedSettings(settings []Setting) ([]string, error) {
	copy := append([]Setting{}, settings...)
	sort.Slice(copy, func(i, j int) bool { return copy[i].Name < copy[j].Name })
	parts := []string{}
	for i, setting := range copy {
		if setting.Name == "" || (i > 0 && setting.Name == copy[i-1].Name) {
			return nil, fmt.Errorf("duplicate/empty setting")
		}
		parts = append(parts, setting.Name, setting.Value)
	}
	return parts, nil
}
