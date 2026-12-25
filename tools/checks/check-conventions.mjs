#!/usr/bin/env node
// Repository maintainability and structural convention guardrails for gopurs.
//
// Enforces:
//   1. Zero symlinks cluttering tools/
//   2. Zero ephemeral wave-numbered filenames (wave<N>*) under src/, tools/, tests/
//   3. Module size ceilings (default <= 800 lines; accepted debt pinned in
//      tools/checks/conventions-baseline.json and ratcheted down over time)
//   4. Top-level function size ceilings (default <= 120 lines; accepted debt
//      pinned in tools/checks/conventions-baseline.json)
//   5. 3-way host FFI companion parity (.purs <-> .js, .go, .rs) under src/
//   6. Compiler layer import boundaries (lower layers never import Driver/Frontend/Main)
//   7. Zero em-dashes (U+2014) in source code, core runtime, tools, and docs
import { existsSync, lstatSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { basename, join, relative, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";

const DEFAULT_ROOT = fileURLToPath(new URL("../../", import.meta.url));
const DEFAULT_MAX_MODULE_LINES = 800;
const DEFAULT_MAX_FUNCTION_LINES = 120;
const GENERATED_FFI_STEMS = new Set(["src/Gopurs/Runtime/Source"]);
const IGNORED_DIRS = new Set(["node_modules", ".spago", "output", "output-test", ".git", "target", ".gopurs-cache"]);

const SKIP_KEYWORDS = new Set([
  "module",
  "import",
  "type",
  "data",
  "newtype",
  "class",
  "instance",
  "derive",
  "foreign",
  "infix",
  "infixl",
  "infixr",
]);

const LAYER_RULES = [
  {
    from: /^Gopurs\./,
    to: /^Main(?:\.|$)/,
    message: "compiler modules must not depend on the Main CLI layer",
  },
  {
    from: /^Gopurs\.Runtime(?:\.|$)/,
    to: /^(?:Gopurs|Main)(?:\.|$)/,
    message: "Gopurs.Runtime leaf modules must not depend on other compiler modules",
  },
  {
    from: /^Gopurs\.(?:Ast|Codegen|DecoderSchemas|FfiBridge|Intrinsics|Metadata|Opt)(?:\.|$)/,
    to: /^Gopurs\.(?:Driver|Frontend)(?:\.|$)/,
    message: "core compiler layers must not depend on Driver or Frontend orchestration",
  },
];

function usage() {
  console.error(`Usage: node tools/checks/check-conventions.mjs [options]

Checks structural maintainability conventions for gopurs:
  - module and function line-count ceilings (with debt baseline ratcheting)
  - 3-way host FFI companion parity (.purs <-> .js, .go, .rs) under src/
  - compiler layer import boundaries
  - zero symlinks under tools/ and zero wave<N>* filenames
  - zero em-dashes (U+2014) across source, runtime, tools, and documentation

Options:
  --root <dir>        Repository root to inspect (default: this checkout)
  --update-baseline   Rewrite tools/checks/conventions-baseline.json from current debt
  --source-only       Allow generated src/Gopurs/Runtime/Source.{js,go,rs} to be absent
  --quiet             Print only failures
  -h, --help          Show this help`);
}

const toPosix = (p) => p.split(sep).join("/");

function walk(dir, { extensions = null, skipDirs = IGNORED_DIRS } = {}, out = []) {
  if (!existsSync(dir)) return out;
  for (const entry of readdirSync(dir, { withFileTypes: true }).sort((a, b) => a.name.localeCompare(b.name))) {
    const full = join(dir, entry.name);
    if (entry.isSymbolicLink()) {
      out.push(full);
      continue;
    }
    if (entry.isDirectory()) {
      if (skipDirs.has(entry.name)) continue;
      walk(full, { extensions, skipDirs }, out);
    } else if (entry.isFile()) {
      if (!extensions || extensions.some((ext) => entry.name.endsWith(ext))) {
        out.push(full);
      }
    }
  }
  return out;
}

function lineCount(source) {
  const lines = source.split("\n");
  return source.endsWith("\n") ? lines.length - 1 : lines.length;
}

function moduleNameOf(source) {
  return source.match(/^module\s+([\w.]+)/m)?.[1] ?? "<unknown>";
}

function importsOf(source) {
  return [...source.matchAll(/^import\s+([\w.]+)/gm)].map((match) => ({
    name: match[1],
    line: source.slice(0, match.index).split("\n").length,
  }));
}

function hasForeignImport(source) {
  return /^foreign\s+import\s+(?!data\b)/m.test(source);
}

function declarationsOf(source) {
  const lines = source.split("\n");
  const found = [];
  let current = null;
  let blockComment = false;

  const close = () => {
    if (current === null) return;
    found.push({
      name: current.name,
      line: current.line,
      length: current.lastContent - current.line + 1,
    });
    current = null;
  };

  for (let index = 0; index < lines.length; index += 1) {
    const line = lines[index];
    const trimmed = line.trim();

    if (blockComment) {
      if (line.includes("-}")) blockComment = false;
      continue;
    }
    if (trimmed === "") continue;
    if (line.trimStart().startsWith("{-") && !line.includes("-}")) {
      blockComment = true;
      if (!/^\s/.test(line)) close();
      continue;
    }
    if (/^\s/.test(line)) {
      if (current !== null) current.lastContent = index + 1;
      continue;
    }
    if (line.startsWith("--") || line.startsWith("|")) {
      close();
      continue;
    }

    const keyword = line.match(/^([a-z]+)/)?.[1];
    if (keyword && SKIP_KEYWORDS.has(keyword)) {
      close();
      continue;
    }

    const nameMatch = line.match(/^([A-Za-z_][\w']*|\([^)]*\))/);
    if (!nameMatch) {
      close();
      continue;
    }
    const name = nameMatch[1];
    if (current !== null && current.name === name) {
      current.lastContent = index + 1;
      continue;
    }
    close();
    current = { name, line: index + 1, lastContent: index + 1 };
  }
  close();
  return found;
}

function emDashLinesOf(source) {
  const hits = [];
  const lines = source.split("\n");
  for (let i = 0; i < lines.length; i += 1) {
    if (lines[i].includes("\u2014")) hits.push(i + 1);
  }
  return hits;
}

function sortObject(obj) {
  return Object.fromEntries(Object.entries(obj).sort(([a], [b]) => a.localeCompare(b)));
}

export function checkConventions({ root = DEFAULT_ROOT, updateBaseline = false, sourceOnly = false } = {}) {
  const repoRoot = resolve(root);
  const srcRoot = join(repoRoot, "src");
  const toolsRoot = join(repoRoot, "tools");
  const baselinePath = join(repoRoot, "tools/checks/conventions-baseline.json");
  const rel = (abs) => toPosix(relative(repoRoot, abs));

  const errors = [];
  const warnings = [];
  const reportError = (file, line, rule, message) => errors.push({ file, line, rule, message });
  const reportWarning = (file, line, rule, message) => warnings.push({ file, line, rule, message });

  let baseline = {
    schema: 1,
    module_limit: DEFAULT_MAX_MODULE_LINES,
    function_limit: DEFAULT_MAX_FUNCTION_LINES,
    modules: {},
    functions: {},
  };
  if (existsSync(baselinePath)) {
    baseline = JSON.parse(readFileSync(baselinePath, "utf8"));
  } else if (!updateBaseline) {
    reportError(
      "tools/checks/conventions-baseline.json",
      1,
      "baseline",
      "missing baseline file (run with --update-baseline to initialize)",
    );
  }

  const moduleLimit = baseline.module_limit ?? DEFAULT_MAX_MODULE_LINES;
  const functionLimit = baseline.function_limit ?? DEFAULT_MAX_FUNCTION_LINES;
  const baselineModules = baseline.modules ?? {};
  const baselineFunctions = baseline.functions ?? {};

  // 1. Zero symlinks under tools/
  if (existsSync(toolsRoot)) {
    for (const file of walk(toolsRoot)) {
      if (lstatSync(file).isSymbolicLink()) {
        reportError(rel(file), 1, "symlink", "symlinks are not allowed under tools/");
      }
    }
  }

  // 2. Zero ephemeral wave-numbered filenames under src/, tools/, tests/
  for (const dir of ["src", "tools", "tests"]) {
    const absDir = join(repoRoot, dir);
    if (!existsSync(absDir)) continue;
    for (const file of walk(absDir)) {
      if (lstatSync(file).isSymbolicLink()) continue;
      if (/^wave\d+/i.test(basename(file))) {
        reportError(rel(file), 1, "filename", "wave-numbered filenames are forbidden; name files after the feature");
      }
    }
  }

  // 3 & 4 & 6. PureScript module sizes, function sizes, and layer boundaries
  const pursFiles = existsSync(srcRoot)
    ? walk(srcRoot, { extensions: [".purs"] }).filter((f) => !lstatSync(f).isSymbolicLink())
    : [];
  const modules = [];
  const acceptedModules = {};
  const acceptedFunctions = {};
  const measuredFunctions = new Map();

  for (const file of pursFiles) {
    const source = readFileSync(file, "utf8");
    const relPath = rel(file);
    const modName = moduleNameOf(source);
    const size = lineCount(source);
    const decls = declarationsOf(source);
    const imports = importsOf(source);
    modules.push({ rel: relPath, source, modName, size, decls, imports });

    if (size > moduleLimit) {
      const allowed = baselineModules[relPath];
      if (updateBaseline || (typeof allowed === "number" && size <= allowed)) {
        acceptedModules[relPath] = size;
      } else if (typeof allowed === "number") {
        reportError(
          relPath,
          1,
          "module-size",
          `module grew from baseline ${allowed} to ${size} lines (limit ${moduleLimit})`,
        );
      } else {
        reportError(
          relPath,
          1,
          "module-size",
          `module has ${size} lines (limit ${moduleLimit}); split the module or record justified debt`,
        );
      }
    }

    for (const decl of decls) {
      const key = `${relPath}::${decl.name}`;
      measuredFunctions.set(key, decl.length);
      if (decl.length <= functionLimit) continue;
      const allowed = baselineFunctions[key];
      if (updateBaseline || (typeof allowed === "number" && decl.length <= allowed)) {
        acceptedFunctions[key] = decl.length;
      } else if (typeof allowed === "number") {
        reportError(
          relPath,
          decl.line,
          "function-size",
          `${decl.name} grew from baseline ${allowed} to ${decl.length} lines (limit ${functionLimit})`,
        );
      } else {
        reportError(
          relPath,
          decl.line,
          "function-size",
          `${decl.name} has ${decl.length} lines (limit ${functionLimit})`,
        );
      }
    }

    for (const imp of imports) {
      if (!/^(?:Gopurs|Main)(?:\.|$)/.test(imp.name)) continue;
      for (const rule of LAYER_RULES) {
        if (rule.from.test(modName) && rule.to.test(imp.name)) {
          reportError(relPath, imp.line, "layer-import", `${rule.message}: ${imp.name}`);
        }
      }
    }
  }

  // 5. 3-way FFI companion parity (.purs <-> .js, .go, .rs) under src/
  const companions = {
    js: new Set(walk(srcRoot, { extensions: [".js"] }).map(rel)),
    go: new Set(walk(srcRoot, { extensions: [".go"] }).map(rel)),
    rs: new Set(walk(srcRoot, { extensions: [".rs"] }).map(rel)),
  };
  const foreignStems = new Set();
  for (const mod of modules) {
    if (!hasForeignImport(mod.source)) continue;
    const stem = mod.rel.slice(0, -".purs".length);
    foreignStems.add(stem);
    if (sourceOnly && GENERATED_FFI_STEMS.has(stem)) continue;
    for (const ext of ["js", "go", "rs"]) {
      if (!companions[ext].has(`${stem}.${ext}`)) {
        reportError(mod.rel, 1, "ffi-parity", `missing ${ext.toUpperCase()} host companion ${stem}.${ext}`);
      }
    }
  }
  for (const ext of ["js", "go", "rs"]) {
    for (const fileRel of companions[ext]) {
      const stem = fileRel.slice(0, -(ext.length + 1));
      if (!foreignStems.has(stem)) {
        reportError(
          fileRel,
          1,
          "ffi-parity",
          `orphaned ${ext.toUpperCase()} companion without foreign import in ${stem}.purs`,
        );
      }
    }
  }

  // 7. Zero em-dashes in source code, core runtime, non-test tools, and docs
  const emDashFiles = [
    ...walk(srcRoot, { extensions: [".purs", ".js", ".go", ".rs"] }),
    ...walk(join(repoRoot, "runtime"), { extensions: [".go"] }).filter((f) => !f.endsWith("_test.go")),
    ...walk(toolsRoot, { extensions: [".mjs", ".go", ".sh", ".md"] }).filter((f) => !rel(f).startsWith("tools/tests/")),
    ...walk(join(repoRoot, "docs"), { extensions: [".md"] }),
    ...["README.md", "CHANGELOG.md", "CONTRIBUTING.md", "CODE_OF_CONDUCT.md", "SECURITY.md"]
      .map((name) => join(repoRoot, name))
      .filter(existsSync),
  ].filter((f) => !lstatSync(f).isSymbolicLink());

  for (const file of emDashFiles) {
    const source = readFileSync(file, "utf8");
    for (const line of emDashLinesOf(source)) {
      reportError(rel(file), line, "em-dash", "em-dash (U+2014) is forbidden; use standard punctuation");
    }
  }

  // Flag repaid debt so the baseline ratchets down over time.
  const modulesByPath = new Map(modules.map((m) => [m.rel, m]));
  for (const [relPath, allowed] of Object.entries(baselineModules)) {
    const mod = modulesByPath.get(relPath);
    if (!mod) reportWarning(relPath, 1, "module-size", "deleted module in baseline; remove it");
    else if (mod.size <= moduleLimit)
      reportWarning(
        relPath,
        1,
        "module-size",
        `module shrank to ${mod.size} lines (<= ${moduleLimit}); remove from baseline`,
      );
    else if (mod.size < allowed - 25)
      reportWarning(relPath, 1, "module-size", `module shrank from ${allowed} to ${mod.size}; tighten baseline`);
  }
  for (const [key, allowed] of Object.entries(baselineFunctions)) {
    const actual = measuredFunctions.get(key);
    const file = key.split("::")[0];
    if (actual === undefined) reportWarning(file, 1, "function-size", `${key} no longer exists; remove from baseline`);
    else if (actual <= functionLimit)
      reportWarning(
        file,
        1,
        "function-size",
        `${key} shrank to ${actual} lines (<= ${functionLimit}); remove from baseline`,
      );
    else if (actual < allowed - 15)
      reportWarning(file, 1, "function-size", `${key} shrank from ${allowed} to ${actual}; tighten baseline`);
  }

  if (updateBaseline) {
    const payload = {
      schema: 1,
      reviewed: new Date().toISOString().slice(0, 10),
      note: "Accepted maintainability debt for gopurs. Ratchet down: remove entries once modules/functions drop under default limits.",
      module_limit: moduleLimit,
      function_limit: functionLimit,
      modules: sortObject(acceptedModules),
      functions: sortObject(acceptedFunctions),
    };
    writeFileSync(baselinePath, JSON.stringify(payload, null, 2) + "\n");
  }

  return {
    modulesChecked: modules.length,
    ffiModules: foreignStems.size,
    acceptedModules: Object.keys(acceptedModules).length,
    acceptedFunctions: Object.keys(acceptedFunctions).length,
    errors,
    warnings,
    baselinePath,
  };
}

function parseCli(argv) {
  const opts = { root: DEFAULT_ROOT, updateBaseline: false, sourceOnly: false, quiet: false };
  for (let i = 0; i < argv.length; i += 1) {
    const arg = argv[i];
    if (arg === "-h" || arg === "--help") {
      usage();
      process.exit(0);
    } else if (arg === "--root") {
      opts.root = argv[++i];
    } else if (arg === "--update-baseline") {
      opts.updateBaseline = true;
    } else if (arg === "--source-only") {
      opts.sourceOnly = true;
    } else if (arg === "--quiet") {
      opts.quiet = true;
    } else {
      throw new Error(`Unknown option: ${arg}`);
    }
  }
  return opts;
}

if (process.argv[1] && resolve(process.argv[1]) === resolve(fileURLToPath(import.meta.url))) {
  try {
    const opts = parseCli(process.argv.slice(2));
    const result = checkConventions(opts);
    if (opts.updateBaseline) {
      console.log(
        `[conventions] updated baseline: ${result.acceptedModules} module(s), ${result.acceptedFunctions} function(s) recorded.`,
      );
      process.exit(0);
    }
    for (const err of result.errors) {
      console.error(`${err.file}:${err.line}: ${err.rule}: ${err.message}`);
    }
    if (!opts.quiet) {
      for (const warn of result.warnings) {
        console.warn(`${warn.file}:${warn.line}: warning: ${warn.rule}: ${warn.message}`);
      }
      console.log(
        `[conventions] ${result.modulesChecked} PureScript modules checked ` +
          `(${result.ffiModules} FFI modules with 3-way host parity): ` +
          `${result.errors.length} error(s), ${result.warnings.length} warning(s), ` +
          `debt=${result.acceptedModules} modules / ${result.acceptedFunctions} functions.`,
      );
    }
    if (result.errors.length > 0) process.exit(1);
  } catch (error) {
    console.error(`[conventions] ${error.message}`);
    process.exit(2);
  }
}
