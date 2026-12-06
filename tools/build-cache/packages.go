package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/scanner"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"syscall"
)

const packageLayout = "gopurs/go-packages-v1"
const packageFilesFormat = "gopurs/go-package-files-v1"

func usesGoPackages(spec Spec) bool {
	for _, setting := range spec.Options {
		if setting.Name == "go-layout" {
			return setting.Value == packageLayout
		}
	}
	return false
}

func parseGoModSimple(data []byte) (modPath, goVersion string, hasReplace bool) {
	inBlock := false
	for _, rawLine := range strings.Split(string(data), "\n") {
		line := rawLine
		if idx := strings.Index(line, "//"); idx >= 0 {
			line = line[:idx]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if inBlock {
			if strings.HasPrefix(line, ")") {
				inBlock = false
			}
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		switch fields[0] {
		case "module":
			if len(fields) == 2 {
				modPath = strings.Trim(fields[1], "\"")
			}
		case "go":
			if len(fields) == 2 {
				goVersion = fields[1]
			}
		case "replace":
			hasReplace = true
			if strings.Contains(line, "(") && !strings.Contains(line, ")") {
				inBlock = true
			}
		default:
			if strings.Contains(line, "(") && !strings.Contains(line, ")") {
				inBlock = true
			}
		}
	}
	return modPath, goVersion, hasReplace
}

func readGoModVersionFast(outputDir string) (string, error) {
	if data, err := os.ReadFile(filepath.Join(outputDir, "go.mod")); err == nil {
		modPath, ver, _ := parseGoModSimple(data)
		if modPath != "" && ver != "" {
			return ver, nil
		}
	}
	versionData, err := packageGoCommand(outputDir, "mod", "edit", "-json")
	if err != nil {
		return "", err
	}
	var version struct{ Go string }
	if err := json.Unmarshal(versionData, &version); err != nil {
		return "", err
	}
	return version.Go, nil
}

type cachedGoExportEntry struct {
	ImportPath string `json:"importPath"`
	SHA256     string `json:"sha256"`
}

func tryLoadCachedGoExports(cacheRoot, cacheKey, workspace string) ([]packageExport, bool) {
	base := filepath.Join(cacheRoot, "go-exports-v1")
	indexPath := filepath.Join(base, "keys", cacheKey+".json")
	raw, err := os.ReadFile(indexPath)
	if err != nil {
		return nil, false
	}
	var entries []cachedGoExportEntry
	if json.Unmarshal(raw, &entries) != nil {
		return nil, false
	}
	exports := make([]packageExport, 0, len(entries))
	for _, item := range entries {
		if !digestPattern.MatchString(item.SHA256) || item.ImportPath == "" {
			return nil, false
		}
		objPath := filepath.Join(base, "objects", item.SHA256+".a")
		info, err := os.Stat(objPath)
		if err != nil || !info.Mode().IsRegular() {
			return nil, false
		}
		dest := filepath.Join(workspace, item.SHA256+".a")
		if _, err := os.Stat(dest); err != nil {
			if err := linkOrCopy(objPath, dest); err != nil {
				return nil, false
			}
		}
		exports = append(exports, packageExport{item.ImportPath, dest, item.SHA256})
	}
	return exports, true
}

func saveCachedGoExports(cacheRoot, cacheKey string, exports []packageExport) {
	base := filepath.Join(cacheRoot, "go-exports-v1")
	objDir := filepath.Join(base, "objects")
	keyDir := filepath.Join(base, "keys")
	if os.MkdirAll(objDir, 0700) != nil || os.MkdirAll(keyDir, 0700) != nil {
		return
	}
	entries := make([]cachedGoExportEntry, 0, len(exports))
	for _, exp := range exports {
		dest := filepath.Join(objDir, exp.SHA256+".a")
		if _, err := os.Stat(dest); err != nil {
			if data, err := os.ReadFile(exp.Source); err == nil {
				_ = atomicReplaceFileFast(dest, data, 0400)
			} else {
				return
			}
		}
		entries = append(entries, cachedGoExportEntry{ImportPath: exp.Path, SHA256: exp.SHA256})
	}
	if encoded, err := json.Marshal(entries); err == nil {
		_ = atomicReplaceFileFast(filepath.Join(keyDir, cacheKey+".json"), encoded, 0600)
	}
}

func packageGoCommand(directory string, args ...string) ([]byte, error) {
	command := exec.Command("go", args...)
	command.Dir = directory
	command.Env = append(os.Environ(), "GOWORK=off")
	output, err := command.Output()
	if failure, ok := err.(*exec.ExitError); ok {
		return nil, fmt.Errorf("go %s: %w\n%s", strings.Join(args, " "), err, failure.Stderr)
	}
	return output, err
}

var packageGoEnvVars = []string{
	"GOOS", "GOARCH", "GOAMD64", "GOARM64", "GOARM", "GOMIPS", "GOMIPS64",
	"GOPPC64", "GORISCV64", "GOWASM", "GOEXPERIMENT", "CGO_ENABLED", "GOFLAGS",
	"GOVERSION", "GOROOT", "GOPATH", "GOMODCACHE", "CC", "CXX",
	"CGO_CFLAGS", "CGO_CPPFLAGS", "CGO_CXXFLAGS", "CGO_LDFLAGS",
}

type cachedGoEnv struct {
	Schema int    `json:"schema"`
	Key    string `json:"key"`
	Data   string `json:"data"`
}

func goEnvCacheKey(outputDir string) (string, bool) {
	goPath, err := exec.LookPath("go")
	if err != nil {
		return "", false
	}
	resolvedGo, err := filepath.EvalSymlinks(goPath)
	if err != nil {
		return "", false
	}
	goInfo, err := os.Stat(resolvedGo)
	if err != nil || !goInfo.Mode().IsRegular() {
		return "", false
	}
	dev, ino, ok := statDevIno(goInfo)
	if !ok {
		return "", false
	}
	parts := []string{
		resolvedGo,
		strconv.FormatUint(dev, 16),
		strconv.FormatUint(ino, 16),
		strconv.FormatInt(goInfo.Size(), 10),
		strconv.FormatInt(goInfo.ModTime().UnixNano(), 10),
	}
	// Small scripts (e.g. test shims) are hashed directly so same-tick overwrites always miss.
	if goInfo.Size() < 1<<20 {
		if raw, err := os.ReadFile(resolvedGo); err == nil {
			parts = append(parts, digest(raw))
		} else {
			return "", false
		}
	}
	goEnvFile := os.Getenv("GOENV")
	if goEnvFile == "" {
		if cfgDir, err := os.UserConfigDir(); err == nil {
			goEnvFile = filepath.Join(cfgDir, "go", "env")
		}
	}
	if goEnvFile != "" && goEnvFile != "off" {
		if raw, err := os.ReadFile(goEnvFile); err == nil {
			parts = append(parts, "goenv:"+goEnvFile+":"+digest(raw))
		} else {
			parts = append(parts, "goenv-missing:"+goEnvFile)
		}
	}
	if modData, err := os.ReadFile(filepath.Join(outputDir, "go.mod")); err == nil {
		for _, line := range strings.Split(string(modData), "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "toolchain ") || strings.HasPrefix(trimmed, "go ") {
				parts = append(parts, "gomod:"+trimmed)
			}
		}
	}
	extraVars := []string{"GOENV", "GOTOOLCHAIN", "HOME", "XDG_CONFIG_HOME", "APPDATA", "TMPDIR"}
	for _, name := range append(append([]string{}, packageGoEnvVars...), extraVars...) {
		val, present := os.LookupEnv(name)
		if present {
			parts = append(parts, name+"="+val)
		} else {
			parts = append(parts, name+"!")
		}
	}
	return Key("go-env-v1", parts...), true
}

// Select and fingerprint the Go environment before a whole-build cache hit.
// GOCACHE is an implementation detail, not part of the generated program.
func packageToolchain(spec *Spec) error {
	cacheKey, cacheable := goEnvCacheKey(spec.Output)
	cachePath := filepath.Join(spec.Output, ".gopurs-cache", "go-env-v1.json")
	var data []byte
	if cacheable {
		if globalData, ok := lookupGlobalGoEnv(cacheKey); ok {
			data = []byte(globalData)
		} else if raw, err := os.ReadFile(cachePath); err == nil {
			var cached cachedGoEnv
			if json.Unmarshal(raw, &cached) == nil && cached.Schema == 1 && cached.Key == cacheKey && cached.Data != "" {
				data = []byte(cached.Data)
				storeGlobalGoEnv(cacheKey, cached.Data)
			}
		}
	}
	if len(data) == 0 {
		args := append([]string{"env", "-json"}, packageGoEnvVars...)
		var err error
		data, err = packageGoCommand(spec.Output, args...)
		if err != nil {
			return err
		}
		if cacheable {
			storeGlobalGoEnv(cacheKey, string(data))
			if encoded, err := json.Marshal(cachedGoEnv{Schema: 1, Key: cacheKey, Data: string(data)}); err == nil {
				_ = os.MkdirAll(filepath.Dir(cachePath), 0700)
				_ = atomicReplaceFileFast(cachePath, encoded, 0600)
			}
		}
	}
	var environment map[string]string
	if err := json.Unmarshal(data, &environment); err != nil {
		return err
	}
	spec.Options = append(spec.Options, Setting{"go-environment", string(data)})
	spec.Compiler = append(spec.Compiler, Input{Name: "go-toolchain", Kind: "file", Path: filepath.Join(environment["GOROOT"], "bin", "go")})
	return nil
}

type packageSymbol struct {
	Owner string `json:"owner"`
	Name  string `json:"name"`
}

type packageSource struct {
	Owner        string          `json:"owner"`
	Module       string          `json:"moduleName"`
	Path         string          `json:"path"`
	Source       string          `json:"source"`
	SHA256       string          `json:"sha256"`
	Initializers []packageSymbol `json:"initializers"`
	Records      []any           `json:"records"`
}

type packageExport struct {
	Path   string `json:"path"`
	Source string `json:"source"`
	SHA256 string `json:"sha256"`
}

type packageFileRequest struct {
	Format      string            `json:"format"`
	PackagePath string            `json:"packagePath"`
	GoVersion   string            `json:"goVersion"`
	Arch        string            `json:"arch"`
	Files       []packageSource   `json:"files"`
	Exports     []packageExport   `json:"exports"`
	Entries     []packageSymbol   `json:"entries"`
	Signatures  map[string]string `json:"signatures,omitempty"`
	Output      string            `json:"output"`
	PruneDead   bool              `json:"pruneDead,omitempty"`
}

func sourceImportsAndFastCheck(name string, data []byte) ([]string, bool, error) {
	file, err := parser.ParseFile(token.NewFileSet(), name, data, parser.ImportsOnly)
	if err != nil {
		return nil, false, err
	}
	fastOK := !bytes.Contains(data, []byte("/*gopurs:record-"))
	out := make([]string, 0, len(file.Imports))
	for _, spec := range file.Imports {
		p, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, false, err
		}
		out = append(out, p)
		if spec.Name != nil {
			if spec.Name.Name == "." {
				fastOK = false
			}
		} else {
			if !isValidFastImportIdent(defaultFastImportName(p)) {
				fastOK = false
			}
		}
	}
	return out, fastOK, nil
}

func defaultFastImportName(importPath string) string {
	idx := strings.LastIndexByte(importPath, '/')
	last := importPath
	if idx >= 0 {
		last = importPath[idx+1:]
	}
	if len(last) >= 2 && last[0] == 'v' && last[1] != '0' && !(len(last) == 2 && last[1] < '2') {
		allDigits := true
		for i := 1; i < len(last); i++ {
			if last[i] < '0' || last[i] > '9' {
				allDigits = false
				break
			}
		}
		if allDigits && idx > 0 {
			prefix := importPath[:idx]
			if prevIdx := strings.LastIndexByte(prefix, '/'); prevIdx >= 0 {
				return prefix[prevIdx+1:]
			}
			return prefix
		}
	}
	return last
}

func isValidFastImportIdent(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		letter := c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		digit := c >= '0' && c <= '9'
		if i == 0 && !letter {
			return false
		}
		if i > 0 && !letter && !digit {
			return false
		}
	}
	return true
}

func (resolver *ffiResolver) freezeGoTree(source, destination string, ancestors map[string]bool) error {
	entry, err := resolver.observe("directory", source)
	if err != nil {
		return err
	}
	if entry.fingerprint.State != "directory" {
		return fmt.Errorf("native Go dependency is not a directory: %s", source)
	}
	if ancestors[entry.fingerprint.Resolved] {
		return fmt.Errorf("cyclic native Go dependency directory: %s", source)
	}
	ancestors[entry.fingerprint.Resolved] = true
	defer delete(ancestors, entry.fingerprint.Resolved)
	if err := os.MkdirAll(destination, 0700); err != nil {
		return err
	}
	for _, child := range entry.entries {
		if child.Name() == ".git" {
			continue
		}
		from, to := filepath.Join(source, child.Name()), filepath.Join(destination, child.Name())
		info, err := os.Stat(from)
		if err != nil {
			return err
		}
		if info.IsDir() {
			if err := resolver.freezeGoTree(from, to, ancestors); err != nil {
				return err
			}
			continue
		}
		file, err := resolver.observe("file", from)
		if err != nil {
			return err
		}
		if err := os.WriteFile(to, file.bytes, 0600); err != nil {
			return err
		}
	}
	return nil
}

// Archives include machine code that the type checker never reads. Preserve a
// valid ar header and just __.PKGDEF, rather than copying each full object file.
func goExportData(file string) ([]byte, error) {
	input, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer input.Close()
	header := make([]byte, 68)
	if _, err := io.ReadFull(input, header); err != nil {
		return nil, err
	}
	if string(header[:8]) != "!<arch>\n" || strings.TrimSpace(string(header[8:24])) != "__.PKGDEF" || string(header[66:68]) != "`\n" {
		return nil, fmt.Errorf("Go export archive has no leading __.PKGDEF: %s", file)
	}
	size, err := strconv.ParseInt(strings.TrimSpace(string(header[56:66])), 10, 64)
	if err != nil || size < 0 {
		return nil, fmt.Errorf("invalid Go export archive size: %s", file)
	}
	data, err := io.ReadAll(io.LimitReader(input, size+size%2))
	if err != nil || int64(len(data)) != size+size%2 {
		return nil, fmt.Errorf("incomplete Go export archive: %s", file)
	}
	return append(header, data...), nil
}

func sourceSignature(path string, data []byte) (string, error) {
	sig, _, _, err := sourceSignatureAndImports(path, data)
	return sig, err
}

// sourceSignatureAndImports computes the body-stripped declaration signature
// and import/fast-path metadata in a single zero-AST go/scanner pass.
// Falls back to go/parser on any scanner or balance error so syntax diagnostics
// remain exact.
func sourceSignatureAndImports(path string, data []byte) (string, []string, bool, error) {
	fset := token.NewFileSet()
	tokFile := fset.AddFile(path, fset.Base(), len(data))
	var s scanner.Scanner
	scanErr := false
	s.Init(tokFile, data, func(token.Position, string) { scanErr = true }, 0)

	h := sha256.New()
	var tokBuf [4]byte
	writeTok := func(tok token.Token, lit string) {
		tokBuf[0] = byte(tok)
		tokBuf[1] = byte(tok >> 8)
		tokBuf[2] = 0
		h.Write(tokBuf[:3])
		if lit != "" {
			h.Write([]byte(lit))
			h.Write(tokBuf[2:3])
		}
	}

	fastOK := !bytes.Contains(data, []byte("/*gopurs:record-"))
	var imports []string

	// Parse mandatory `package <ident>;` header without hashing it (matching
	// sourceSignatureAST which hashes only file.Decls so cross-package section
	// comparisons remain package-name agnostic).
	_, tok, lit := s.Scan()
	if tok != token.PACKAGE {
		return sourceSignatureAndImportsAST(path, data)
	}
	_, tok, lit = s.Scan()
	if tok != token.IDENT {
		return sourceSignatureAndImportsAST(path, data)
	}
	_, tok, lit = s.Scan()
	if tok != token.SEMICOLON {
		return sourceSignatureAndImportsAST(path, data)
	}

	braceDepth := 0
	parenDepth := 0
	bracketDepth := 0
	inFuncHeader := false
	skipFuncBody := false
	inImportDecl := false
	inImportGroup := false
	prevTok := token.SEMICOLON
	prevLit := ""

	for {
		_, tok, lit = s.Scan()
		if tok == token.EOF {
			break
		}
		if skipFuncBody {
			if tok == token.LBRACE {
				braceDepth++
			} else if tok == token.RBRACE {
				braceDepth--
				if braceDepth == 0 {
					skipFuncBody = false
					prevTok = token.RBRACE
					prevLit = ""
				}
			}
			continue
		}

		atTop := braceDepth == 0 && parenDepth == 0 && bracketDepth == 0

		// Track top-level import declarations to extract import paths & fastOK.
		if atTop && tok == token.IMPORT && (prevTok == token.SEMICOLON || prevTok == token.RBRACE) {
			inImportDecl = true
			inImportGroup = false
		} else if inImportDecl {
			if tok == token.LPAREN && prevTok == token.IMPORT {
				inImportGroup = true
			} else if inImportGroup && tok == token.RPAREN && parenDepth == 1 {
				inImportGroup = false
				inImportDecl = false
			} else if !inImportGroup && tok == token.SEMICOLON && parenDepth == 0 {
				inImportDecl = false
			} else if tok == token.STRING {
				p, err := strconv.Unquote(lit)
				if err != nil {
					return sourceSignatureAndImportsAST(path, data)
				}
				imports = append(imports, p)
				if prevTok == token.PERIOD {
					fastOK = false
				} else if prevTok == token.IDENT {
					// Named or blank alias (`_`).
				} else {
					if !isValidFastImportIdent(defaultFastImportName(p)) {
						fastOK = false
					}
				}
			}
		}

		// Detect top-level func declaration header and skip its body block.
		if atTop && tok == token.FUNC && (prevTok == token.SEMICOLON || prevTok == token.RBRACE) {
			inFuncHeader = true
		} else if inFuncHeader {
			if tok == token.LBRACE && atTop && prevTok != token.STRUCT && prevTok != token.INTERFACE {
				inFuncHeader = false
				skipFuncBody = true
				braceDepth = 1
				// Do not hash body braces or tokens.
				continue
			}
			if tok == token.SEMICOLON && atTop {
				inFuncHeader = false
			}
		}

		switch tok {
		case token.LBRACE:
			braceDepth++
		case token.RBRACE:
			if braceDepth == 0 {
				return sourceSignatureAndImportsAST(path, data)
			}
			braceDepth--
		case token.LPAREN:
			parenDepth++
		case token.RPAREN:
			if parenDepth == 0 {
				return sourceSignatureAndImportsAST(path, data)
			}
			parenDepth--
		case token.LBRACK:
			bracketDepth++
		case token.RBRACK:
			if bracketDepth == 0 {
				return sourceSignatureAndImportsAST(path, data)
			}
			bracketDepth--
		}

		// Skip automatic/explicit semicolons at top level right after a skipped
		// func body or between decls so formatting doesn't drift.
		if !(tok == token.SEMICOLON && atTop && (prevTok == token.RBRACE || prevTok == token.SEMICOLON)) {
			writeTok(tok, lit)
		}
		prevTok = tok
		prevLit = lit
	}
	_ = prevLit
	if scanErr || skipFuncBody || braceDepth != 0 || parenDepth != 0 || bracketDepth != 0 {
		return sourceSignatureAndImportsAST(path, data)
	}
	return hex.EncodeToString(h.Sum(nil)), imports, fastOK, nil
}

func sourceSignatureAndImportsAST(path string, data []byte) (string, []string, bool, error) {
	sig, err := sourceSignatureAST(path, data)
	if err != nil {
		return "", nil, false, err
	}
	imps, fastOK, err := sourceImportsAndFastCheck(path, data)
	if err != nil {
		return "", nil, false, err
	}
	return sig, imps, fastOK, nil
}

func sourceSignatureAST(path string, data []byte) (string, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, data, parser.SkipObjectResolution)
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	for _, declaration := range file.Decls {
		switch value := declaration.(type) {
		case *ast.FuncDecl:
			clone := *value
			clone.Doc = nil
			clone.Body = nil
			if err := printer.Fprint(&out, fset, &clone); err != nil {
				return "", err
			}
		case *ast.GenDecl:
			clone := *value
			clone.Doc = nil
			if err := printer.Fprint(&out, fset, &clone); err != nil {
				return "", err
			}
		}
		out.WriteByte('\n')
	}
	sum := sha256.Sum256(out.Bytes())
	return hex.EncodeToString(sum[:]), nil
}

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
