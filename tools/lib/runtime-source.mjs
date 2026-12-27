import { copyFileSync, mkdirSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const SIMD_FILES = new Set(["simd_asm.go", "simd_generic.go"]);
const SIMD_ALL_FILES = ["simd_asm.go", "simd_generic.go", "simd_arm64.s", "simd_amd64.s"];

// Preferred lead order keeps foundational Value/primitive definitions near the
// top of the assembled runtime.go while remaining fully deterministic for any
// additional files added later.
const LEAD_ORDER = [
  "value.go",
  "primitives.go",
  "aff_eventloop.go",
  "array.go",
  "array_sort.go",
  "array_nub.go",
  "record_shape.go",
  "record_access.go",
  "record_update.go",
  "constructor.go",
  "function_closure.go",
  "function_apply.go",
  "ffi.go",
  "starray_core.go",
  "starray_peek_poke.go",
  "starray_mutate.go",
  "object.go",
  "string.go",
  "string_builder.go",
  "string_format.go",
  "lazy.go",
  "ordmap_oa_int.go",
  "ordmap_oa_str.go",
  "ordmap_oa_tuple.go",
  "ordmap_strshort.go",
  "ordmap_strtree.go",
  "ordmap_intint_oa.go",
  "ordmap_typed_int.go",
  "ordmap_typed_str_tuple.go",
  "ordmap_bitdense.go",
  "ordmap_strshort_typed.go",
  "ordmap_core.go",
  "ordmap_btree_int.go",
  "ordmap_btree_val.go",
  "ordmap_tx_typed_int.go",
  "ordmap_tx_typed_str_tuple.go",
  "ordmap_tx_int.go",
  "ordmap_tx_str.go",
  "ordmap_tx_tuple.go",
  "ordmap_tx_cmp.go",
  "ordmap_bulk_int.go",
  "ordmap_bulk_str_cmp.go",
  "ordmap_bulk_folds.go",
  "ordmap_collect_eq.go",
  "ordmap_member_minmax.go",
];

const leadRank = new Map(LEAD_ORDER.map((name, index) => [name, index]));

/**
 * List the non-test, non-SIMD Go source files that make up the core runtime,
 * in canonical deterministic order.
 */
export function runtimeCoreFiles(runtimeDir) {
  return readdirSync(runtimeDir)
    .filter((name) => name.endsWith(".go") && !name.endsWith("_test.go") && !SIMD_FILES.has(name))
    .sort((a, b) => {
      const ra = leadRank.get(a) ?? Number.MAX_SAFE_INTEGER;
      const rb = leadRank.get(b) ?? Number.MAX_SAFE_INTEGER;
      return ra !== rb ? ra - rb : a.localeCompare(b);
    });
}

function parseRuntimeUnit(source, filename) {
  const lines = source.split("\n");
  let index = 0;

  while (index < lines.length && (lines[index].trim() === "" || lines[index].trim().startsWith("//"))) {
    index++;
  }
  if (index >= lines.length || !/^package\s+gopurs_runtime\s*$/.test(lines[index].trim())) {
    throw new Error(`${filename}: expected 'package gopurs_runtime' declaration`);
  }
  index++;

  const imports = [];
  while (index < lines.length) {
    const trimmed = lines[index].trim();
    if (trimmed === "") {
      index++;
      continue;
    }
    const single = trimmed.match(/^import\s+((?:[A-Za-z_][A-Za-z0-9_]*\s+)?".+")\s*$/);
    if (single) {
      imports.push(single[1]);
      index++;
      continue;
    }
    if (/^import\s*\(\s*$/.test(trimmed)) {
      index++;
      while (index < lines.length && lines[index].trim() !== ")") {
        const spec = lines[index].trim();
        if (spec !== "" && !spec.startsWith("//")) imports.push(spec);
        index++;
      }
      if (index >= lines.length) throw new Error(`${filename}: unterminated import block`);
      index++;
      continue;
    }
    break;
  }

  while (index < lines.length && lines[index].trim() === "") index++;
  const body = lines.slice(index).join("\n").replace(/\n+$/, "");
  return { imports, body };
}

/**
 * Assemble the modular runtime/*.go files into a single canonical Go source
 * string for embedding in the compiler and single-file runtime pruning.
 */
export function assembleRuntimeSource(runtimeDir) {
  const files = runtimeCoreFiles(runtimeDir);
  if (files.length === 0) {
    throw new Error(`No core Go runtime source files found in ${runtimeDir}`);
  }
  const imports = new Set();
  const sections = [];
  for (const name of files) {
    const raw = readFileSync(join(runtimeDir, name), "utf8");
    const { imports: fileImports, body } = parseRuntimeUnit(raw, name);
    for (const spec of fileImports) imports.add(spec);
    if (body) sections.push(body);
  }
  const sortedImports = [...imports].sort((a, b) => a.localeCompare(b));
  const importBlock =
    sortedImports.length === 0
      ? ""
      : sortedImports.length === 1
        ? `import ${sortedImports[0]}\n\n`
        : `import (\n${sortedImports.map((spec) => `\t${spec}`).join("\n")}\n)\n\n`;
  return `package gopurs_runtime\n\n${importBlock}${sections.join("\n\n")}\n`;
}

/**
 * Assemble the repository's canonical runtime/*.go sources into a single Go file.
 */
export function canonicalRuntimeSource() {
  return assembleRuntimeSource(fileURLToPath(new URL("../../runtime", import.meta.url)));
}

/**
 * Write the assembled canonical runtime.go (and optionally SIMD companion files)
 * into `targetDir` (creating it if needed).
 */
export function writeCanonicalRuntime(targetDir, { includeSimd = false } = {}) {
  mkdirSync(targetDir, { recursive: true });
  writeFileSync(join(targetDir, "runtime.go"), canonicalRuntimeSource());
  if (includeSimd) {
    const rtDir = fileURLToPath(new URL("../../runtime", import.meta.url));
    for (const name of SIMD_ALL_FILES) {
      copyFileSync(join(rtDir, name), join(targetDir, name));
    }
  }
}
