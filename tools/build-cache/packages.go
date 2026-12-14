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
	"strconv"
	"strings"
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
	const (
		varNone = iota
		varExpectName
		varExpectType
		varInType
		varInInit
	)
	varState := varNone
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

		// Track top-level single-name unexported explicitly-typed var declarations
		// (`var cache_X T = <expr>`) so pure scalar literal edits inside hoisted
		// or constant package caches do not invalidate the Go package plan.
		if atTop && tok == token.VAR && (prevTok == token.SEMICOLON || prevTok == token.RBRACE) {
			varState = varExpectName
		} else if varState == varExpectName {
			if tok == token.IDENT && len(lit) > 0 && !ast.IsExported(lit) {
				varState = varExpectType
			} else {
				varState = varNone
			}
		} else if varState == varExpectType {
			if atTop && (tok == token.ASSIGN || tok == token.COMMA || tok == token.SEMICOLON) {
				varState = varNone
			} else {
				varState = varInType
			}
		} else if varState == varInType {
			if atTop && tok == token.ASSIGN {
				varState = varInInit
			} else if atTop && (tok == token.SEMICOLON || tok == token.COMMA) {
				varState = varNone
			}
		} else if varState == varInInit {
			if atTop && tok == token.SEMICOLON {
				varState = varNone
			} else if tok == token.FUNC {
				varState = varNone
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
			hashLit := lit
			if varState == varInInit && (tok == token.STRING || tok == token.FLOAT || tok == token.IMAG || tok == token.CHAR || (tok == token.INT && bracketDepth == 0)) {
				hashLit = ""
			}
			writeTok(tok, hashLit)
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
			if clone.Tok == token.VAR && clone.Lparen == token.NoPos && len(clone.Specs) == 1 {
				if vs, ok := clone.Specs[0].(*ast.ValueSpec); ok && len(vs.Names) == 1 && !ast.IsExported(vs.Names[0].Name) && vs.Type != nil && len(vs.Values) == 1 {
					normSpec := *vs
					normVals := []ast.Expr{normalizeTypedVarInitAST(vs.Values[0])}
					normSpec.Values = normVals
					clone.Specs = []ast.Spec{&normSpec}
				}
			}
			if err := printer.Fprint(&out, fset, &clone); err != nil {
				return "", err
			}
		}
		out.WriteByte('\n')
	}
	sum := sha256.Sum256(out.Bytes())
	return hex.EncodeToString(sum[:]), nil
}

// normalizeTypedVarInitAST replaces scalar BasicLit values with canonical
// placeholders inside a simple (no FuncLit, no fixed-length ArrayType)
// initializer expression so sourceSignatureAST matches sourceSignatureAndImports.
func normalizeTypedVarInitAST(expr ast.Expr) ast.Expr {
	simple := true
	ast.Inspect(expr, func(n ast.Node) bool {
		if !simple || n == nil {
			return false
		}
		switch node := n.(type) {
		case *ast.FuncLit:
			simple = false
			return false
		case *ast.ArrayType:
			if node.Len != nil {
				simple = false
				return false
			}
		}
		return true
	})
	if !simple {
		return expr
	}
	var rewrite func(ast.Expr) ast.Expr
	rewrite = func(e ast.Expr) ast.Expr {
		if e == nil {
			return nil
		}
		switch v := e.(type) {
		case *ast.BasicLit:
			cp := *v
			switch v.Kind {
			case token.STRING:
				cp.Value = `""`
			case token.CHAR:
				cp.Value = `' '`
			case token.INT, token.FLOAT, token.IMAG:
				cp.Value = "0"
			}
			return &cp
		case *ast.UnaryExpr:
			cp := *v
			cp.X = rewrite(v.X)
			return &cp
		case *ast.BinaryExpr:
			cp := *v
			cp.X = rewrite(v.X)
			cp.Y = rewrite(v.Y)
			return &cp
		case *ast.ParenExpr:
			cp := *v
			cp.X = rewrite(v.X)
			return &cp
		case *ast.CompositeLit:
			cp := *v
			cp.Elts = make([]ast.Expr, len(v.Elts))
			for i, el := range v.Elts {
				cp.Elts[i] = rewrite(el)
			}
			return &cp
		case *ast.KeyValueExpr:
			cp := *v
			cp.Value = rewrite(v.Value)
			return &cp
		case *ast.CallExpr:
			cp := *v
			cp.Fun = rewrite(v.Fun)
			cp.Args = make([]ast.Expr, len(v.Args))
			for i, a := range v.Args {
				cp.Args[i] = rewrite(a)
			}
			return &cp
		default:
			return e
		}
	}
	return rewrite(expr)
}
