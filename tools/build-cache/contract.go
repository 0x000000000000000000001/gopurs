package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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
var hexUnitsPattern = regexp.MustCompile(`^([0-9a-f]{4})*$`)
var floatPattern = regexp.MustCompile(`^[0-9a-f]{16}$`)
var integerPattern = regexp.MustCompile(`^(0|-?[1-9][0-9]*)$`)
var tagPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_./-]*$`)

var moduleCodecs = []string{"pbo/backend-v2", "pbo/implementations-v1", "pbo/directives-v1", "gopurs/workers-v4"}

const moduleReadsCodec = "gopurs/reads-owners-v1"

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
		case "gopurs_runtime/runtime.go", "gopurs_runtime/simd_asm.go", "gopurs_runtime/simd_generic.go", "gopurs_runtime/simd_arm64.s", "gopurs_runtime/simd_amd64.s":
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
		case "gopurs_runtime/simd_asm.go", "gopurs_runtime/simd_arm64.s", "gopurs_runtime/simd_amd64.s":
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
			legacyWorkers := i == 3 && (part.Codec == "gopurs/workers-v1" || part.Codec == "gopurs/workers-v2" || part.Codec == "gopurs/workers-v3")
			if (part.Codec != moduleCodecs[i] && !legacyBody && !legacyWorkers) || !validObject(part.Object) {
				return fmt.Errorf("module-codec")
			}
		}
		if mod.Reads != nil && (mod.Reads.Codec != moduleReadsCodec || !validObject(mod.Reads.Object)) {
			return fmt.Errorf("module-reads-codec")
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

// Lossless wire values have explicit, stable tags. Strings are UTF-16 code units
// (including isolated surrogates); Numbers are IEEE-754 bits, preserving -0/NaN.
// Domain codecs must additionally validate their named constructors before use.
// Accepts both compact GW2 binary-ASCII wire artifacts and legacy JSON v1 wire.
func validateWire(data []byte) error {
	if len(data) >= 4 && data[0] == 'G' && data[1] == 'W' && data[2] == '2' && data[3] == '\n' {
		return validateWireV2(data)
	}
	p := wireParser{b: data}
	ok, syntaxErr := p.value(0)
	if syntaxErr {
		return validateWireSlow(data)
	}
	if !ok {
		// Distinguish invalid JSON from valid JSON with bad wire shape.
		if !json.Valid(data) {
			return validateWireSlow(data)
		}
		return fmt.Errorf("wire-shape")
	}
	p.skipWS()
	if p.i != len(p.b) {
		return validateWireSlow(data)
	}
	return nil
}

var gw2DecodeTable = func() [128]int8 {
	var t [128]int8
	for i := range t {
		t[i] = -1
	}
	const alpha = "!#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[]^_`abcdefghijklmnopqrstuvwxyz{|}~"
	for i := 0; i < len(alpha); i++ {
		t[alpha[i]] = int8(i)
	}
	return t
}()

func validateWireV2(data []byte) error {
	pos := 4
	n := len(data)
	readUVarint := func() (uint32, bool) {
		var val uint64
		var mult uint64 = 1
		digits := 0
		for {
			if pos >= n {
				return 0, false
			}
			b := data[pos]
			pos++
			if b >= 128 {
				return 0, false
			}
			d := gw2DecodeTable[b]
			if d < 0 {
				return 0, false
			}
			if d < 46 {
				if digits > 0 && d == 0 {
					return 0, false
				}
				val += uint64(d) * mult
				if val > 0xffffffff {
					return 0, false
				}
				return uint32(val), true
			}
			val += uint64(d-46) * mult
			if val > 0xffffffff || digits >= 5 {
				return 0, false
			}
			mult *= 46
			digits++
		}
	}
	readCount := func() (int, bool) {
		v, ok := readUVarint()
		if !ok || v > 0x7fffffff {
			return 0, false
		}
		return int(v), true
	}
	numStrings, ok := readCount()
	if !ok {
		return fmt.Errorf("wire-v2-strings")
	}
	type span struct{ start, end int }
	strSpans := make([]span, numStrings)
	for s := 0; s < numStrings; s++ {
		if pos >= n {
			return fmt.Errorf("wire-v2-string-tag")
		}
		tag := data[pos]
		pos++
		switch tag {
		case 'a':
			length, ok := readCount()
			if !ok || pos+length > n {
				return fmt.Errorf("wire-v2-ascii-len")
			}
			for j := 0; j < length; j++ {
				b := data[pos+j]
				if b < 0x20 || b > 0x7e {
					return fmt.Errorf("wire-v2-ascii-byte")
				}
			}
			strSpans[s] = span{pos, pos + length}
			pos += length
		case 'h':
			units, ok := readCount()
			if !ok || units > (n-pos)/4 {
				return fmt.Errorf("wire-v2-hex-len")
			}
			allPrintableASCII := true
			for j := 0; j < units; j++ {
				var u uint16
				for k := 0; k < 4; k++ {
					b := data[pos+j*4+k]
					var nibble uint16
					switch {
					case b >= '0' && b <= '9':
						nibble = uint16(b - '0')
					case b >= 'a' && b <= 'f':
						nibble = uint16(b-'a') + 10
					default:
						return fmt.Errorf("wire-v2-hex-char")
					}
					u = (u << 4) | nibble
				}
				if u < 0x20 || u > 0x7e {
					allPrintableASCII = false
				}
			}
			if allPrintableASCII {
				return fmt.Errorf("wire-v2-hex-noncanonical")
			}
			strSpans[s] = span{pos, pos + units*4}
			pos += units * 4
		default:
			return fmt.Errorf("wire-v2-string-kind")
		}
	}
	numNodes, ok := readCount()
	if !ok {
		return fmt.Errorf("wire-v2-nodes")
	}
	var recFields []int
	for i := 0; i < numNodes; i++ {
		if pos >= n {
			return fmt.Errorf("wire-v2-node-tag")
		}
		tag := data[pos]
		pos++
		switch tag {
		case 'U', 'F', 'T':
		case 'I':
			if _, ok := readUVarint(); !ok {
				return fmt.Errorf("wire-v2-int")
			}
		case 'N':
			if pos+16 > n {
				return fmt.Errorf("wire-v2-num-len")
			}
			for j := 0; j < 16; j++ {
				b := data[pos+j]
				if !((b >= '0' && b <= '9') || (b >= 'a' && b <= 'f')) {
					return fmt.Errorf("wire-v2-num-hex")
				}
			}
			pos += 16
		case 'S':
			idx, ok := readCount()
			if !ok || idx >= numStrings {
				return fmt.Errorf("wire-v2-str-ref")
			}
		case 'A':
			count, ok := readCount()
			if !ok {
				return fmt.Errorf("wire-v2-arr-len")
			}
			for j := 0; j < count; j++ {
				ref, ok := readCount()
				if !ok || ref >= i {
					return fmt.Errorf("wire-v2-arr-ref")
				}
			}
		case 'C':
			tagIdx, ok := readCount()
			if !ok || tagIdx >= numStrings {
				return fmt.Errorf("wire-v2-ctor-tag")
			}
			if strSpans[tagIdx].start == strSpans[tagIdx].end {
				return fmt.Errorf("wire-v2-ctor-empty-tag")
			}
			count, ok := readCount()
			if !ok {
				return fmt.Errorf("wire-v2-ctor-arity")
			}
			for j := 0; j < count; j++ {
				ref, ok := readCount()
				if !ok || ref >= i {
					return fmt.Errorf("wire-v2-ctor-ref")
				}
			}
		case 'R':
			count, ok := readCount()
			if !ok {
				return fmt.Errorf("wire-v2-rec-len")
			}
			recFields = recFields[:0]
			for j := 0; j < count; j++ {
				fieldIdx, ok := readCount()
				if !ok || fieldIdx >= numStrings {
					return fmt.Errorf("wire-v2-rec-field")
				}
				sp := strSpans[fieldIdx]
				for _, prev := range recFields {
					if prev == fieldIdx || (prev >= 0 && bytes.Equal(data[strSpans[prev].start:strSpans[prev].end], data[sp.start:sp.end])) {
						return fmt.Errorf("wire-v2-rec-dup-field")
					}
				}
				recFields = append(recFields, fieldIdx)
				ref, ok := readCount()
				if !ok || ref >= i {
					return fmt.Errorf("wire-v2-rec-ref")
				}
			}
		default:
			return fmt.Errorf("wire-v2-node-kind")
		}
	}
	numTypes, ok := readCount()
	if !ok {
		return fmt.Errorf("wire-v2-types")
	}
	for t := 0; t < numTypes; t++ {
		ref, ok := readCount()
		if !ok || ref >= numNodes {
			return fmt.Errorf("wire-v2-type-ref")
		}
	}
	rootRef, ok := readCount()
	if !ok || rootRef >= numNodes || pos != n {
		return fmt.Errorf("wire-v2-root")
	}
	return nil
}

type wireParser struct {
	b []byte
	i int
}

func (p *wireParser) skipWS() {
	for p.i < len(p.b) {
		switch p.b[p.i] {
		case ' ', '\t', '\n', '\r':
			p.i++
		default:
			return
		}
	}
}

// readSimpleString reads a JSON string without escapes as a zero-copy byte slice.
// Returns (slice, ok, hasEscapeOrSyntaxErr).
func (p *wireParser) readSimpleString() ([]byte, bool, bool) {
	p.skipWS()
	if p.i >= len(p.b) || p.b[p.i] != '"' {
		return nil, false, false
	}
	p.i++
	start := p.i
	for p.i < len(p.b) {
		c := p.b[p.i]
		if c == '"' {
			s := p.b[start:p.i]
			p.i++
			return s, true, false
		}
		if c == '\\' || c < 0x20 || c >= 0x80 {
			return nil, false, true
		}
		p.i++
	}
	return nil, false, true
}

func isLowerHexBytes(s []byte) bool {
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func isHexUnitsBytes(s []byte) bool {
	return len(s)%4 == 0 && isLowerHexBytes(s)
}

func isIntegerBytes(s []byte) bool {
	if len(s) == 0 {
		return false
	}
	if len(s) == 1 && s[0] == '0' {
		return true
	}
	i := 0
	if s[0] == '-' {
		i = 1
		if len(s) < 2 {
			return false
		}
	}
	if s[i] < '1' || s[i] > '9' {
		return false
	}
	for j := i + 1; j < len(s); j++ {
		if s[j] < '0' || s[j] > '9' {
			return false
		}
	}
	_, err := strconv.ParseInt(string(s), 10, 64)
	return err == nil
}

func isTagBytes(s []byte) bool {
	if len(s) == 0 {
		return false
	}
	c0 := s[0]
	if !((c0 >= 'A' && c0 <= 'Z') || (c0 >= 'a' && c0 <= 'z')) {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '.' || c == '/' || c == '-') {
			return false
		}
	}
	return true
}

func (p *wireParser) expectByte(ch byte) bool {
	p.skipWS()
	if p.i < len(p.b) && p.b[p.i] == ch {
		p.i++
		return true
	}
	return false
}

func (p *wireParser) value(depth int) (bool, bool) {
	if depth > 4096 {
		return false, false
	}
	if !p.expectByte('[') {
		return false, false
	}
	tag, ok, esc := p.readSimpleString()
	if esc {
		return false, true
	}
	if !ok {
		return false, false
	}
	switch string(tag) {
	case "unit":
		return p.expectByte(']'), false
	case "boolean":
		if !p.expectByte(',') {
			return false, false
		}
		p.skipWS()
		if p.i+4 <= len(p.b) && string(p.b[p.i:p.i+4]) == "true" {
			p.i += 4
		} else if p.i+5 <= len(p.b) && string(p.b[p.i:p.i+5]) == "false" {
			p.i += 5
		} else {
			return false, false
		}
		return p.expectByte(']'), false
	case "int":
		if !p.expectByte(',') {
			return false, false
		}
		s, ok, esc := p.readSimpleString()
		if esc {
			return false, true
		}
		if !ok || !isIntegerBytes(s) {
			return false, false
		}
		return p.expectByte(']'), false
	case "number":
		if !p.expectByte(',') {
			return false, false
		}
		s, ok, esc := p.readSimpleString()
		if esc {
			return false, true
		}
		if !ok || len(s) != 16 || !isLowerHexBytes(s) {
			return false, false
		}
		return p.expectByte(']'), false
	case "string":
		if !p.expectByte(',') {
			return false, false
		}
		s, ok, esc := p.readSimpleString()
		if esc {
			return false, true
		}
		if !ok || !isHexUnitsBytes(s) {
			return false, false
		}
		return p.expectByte(']'), false
	case "array", "ctor":
		if !p.expectByte(',') {
			return false, false
		}
		if string(tag) == "ctor" {
			name, ok, esc := p.readSimpleString()
			if esc {
				return false, true
			}
			if !ok || !isTagBytes(name) || !p.expectByte(',') {
				return false, false
			}
		}
		if !p.expectByte('[') {
			return false, false
		}
		p.skipWS()
		if p.i < len(p.b) && p.b[p.i] == ']' {
			p.i++
			return p.expectByte(']'), false
		}
		for {
			itemOk, itemEsc := p.value(depth + 1)
			if itemEsc {
				return false, true
			}
			if !itemOk {
				return false, false
			}
			p.skipWS()
			if p.i >= len(p.b) {
				return false, false
			}
			if p.b[p.i] == ',' {
				p.i++
				continue
			}
			if p.b[p.i] == ']' {
				p.i++
				break
			}
			return false, false
		}
		return p.expectByte(']'), false
	case "record":
		if !p.expectByte(',') || !p.expectByte('[') {
			return false, false
		}
		p.skipWS()
		if p.i < len(p.b) && p.b[p.i] == ']' {
			p.i++
			return p.expectByte(']'), false
		}
		var last []byte
		first := true
		for {
			if !p.expectByte('[') {
				return false, false
			}
			key, ok, esc := p.readSimpleString()
			if esc {
				return false, true
			}
			if !ok || !isHexUnitsBytes(key) || (!first && string(key) <= string(last)) || !p.expectByte(',') {
				return false, false
			}
			valOk, valEsc := p.value(depth + 1)
			if valEsc {
				return false, true
			}
			if !valOk || !p.expectByte(']') {
				return false, false
			}
			first = false
			last = key
			p.skipWS()
			if p.i >= len(p.b) {
				return false, false
			}
			if p.b[p.i] == ',' {
				p.i++
				continue
			}
			if p.b[p.i] == ']' {
				p.i++
				break
			}
			return false, false
		}
		return p.expectByte(']'), false
	}
	return false, false
}

func validateWireSlow(data []byte) error {
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return fmt.Errorf("wire-json: %w", err)
	}
	var check func(any, int) bool
	check = func(v any, depth int) bool {
		if depth > 4096 {
			return false
		}
		a, ok := v.([]any)
		if !ok || len(a) == 0 {
			return false
		}
		tag, ok := a[0].(string)
		if !ok {
			return false
		}
		str := func(i int) string { s, _ := a[i].(string); return s }
		switch tag {
		case "unit":
			return len(a) == 1
		case "boolean":
			if len(a) != 2 {
				return false
			}
			_, ok := a[1].(bool)
			return ok
		case "int":
			if len(a) != 2 || !integerPattern.MatchString(str(1)) {
				return false
			}
			_, err := strconv.ParseInt(str(1), 10, 64)
			return err == nil
		case "number":
			return len(a) == 2 && floatPattern.MatchString(str(1))
		case "string":
			if len(a) != 2 {
				return false
			}
			s, ok := a[1].(string)
			return ok && hexUnitsPattern.MatchString(s)
		case "array", "ctor":
			i := 1
			if tag == "ctor" {
				if len(a) != 3 || !tagPattern.MatchString(str(1)) {
					return false
				}
				i = 2
			} else if len(a) != 2 {
				return false
			}
			items, ok := a[i].([]any)
			if !ok {
				return false
			}
			for _, item := range items {
				if !check(item, depth+1) {
					return false
				}
			}
			return true
		case "record":
			if len(a) != 2 {
				return false
			}
			items, ok := a[1].([]any)
			if !ok {
				return false
			}
			last := ""
			first := true
			for _, item := range items {
				pair, ok := item.([]any)
				if !ok || len(pair) != 2 {
					return false
				}
				key, ok := pair[0].(string)
				if !ok || !hexUnitsPattern.MatchString(key) || (!first && key <= last) || !check(pair[1], depth+1) {
					return false
				}
				first = false
				last = key
			}
			return true
		}
		return false
	}
	if !check(value, 0) {
		return fmt.Errorf("wire-shape")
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
