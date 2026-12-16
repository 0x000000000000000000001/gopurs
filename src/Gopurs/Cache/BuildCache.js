// Handwritten FFI for Gopurs.Cache.BuildCache; keep in sync with the .purs foreign imports.
import { execFileSync } from "node:child_process";
import { existsSync, readdirSync, readFileSync, realpathSync } from "node:fs";
import { dirname, isAbsolute, join, relative } from "node:path";
import { fileURLToPath } from "node:url";

export const exchange = request => () => {
  const directory = dirname(fileURLToPath(import.meta.url));
  const runner = [
    join(directory, "../tools/build-cache.mjs"),
    join(directory, "../../tools/build-cache.mjs"),
    join(directory, "../../../tools/build-cache.mjs"),
  ].find(existsSync);
  if (!runner) throw new Error(`Cannot locate the build cache runner from ${directory}`);
  return execFileSync(process.execPath, [runner], {
    input: request, encoding: "utf8", maxBuffer: 64 * 1024 * 1024,
    stdio: ["pipe", "pipe", "pipe"],
  }).trimEnd();
};

export const sessionExchange = request => () => {
  const root = process.env.GOPURS_COMPILER_SNAPSHOT;
  if (!root) throw new Error("Compiler snapshot is required");
  const message = JSON.parse(request);
  if (message.operation === "begin") message.options.push({ name: "js-runtime", value: JSON.stringify(process.versions) });
  return execFileSync(join(root, "tools/build-cache-helper"), ["--session"], {
    input: JSON.stringify(message), encoding: "utf8", maxBuffer: 64 * 1024 * 1024,
    stdio: ["pipe", "pipe", "pipe"],
  }).trimEnd();
};

// The helper process cannot call back into this JS runtime. Keep the ordinary
// sequential path; the caller must accept that preload notification is absent.
export const sessionExchangeOnMiss = request => _onMiss => sessionExchange(request);

// JS host stages through the filesystem helper process.
export const writeStagedFile = _stage => _relPath => _content => () => false;
export const hasDirectFrozenInputs = _stage => () => false;
export const readFrozenInput = _stage => _name => () => "";
export const hasSharedInput = _output => _sha => () => false;
export const readSharedInput = _output => _sha => () => "";
export const readSnapshotStamp = _path => () => "";
export const readProofEnvelopeHash = _path => () => "";
function scanFfiModuleRefs(src, goModToPursMod) {
  const deps = [];
  const added = new Set();
  const matchPrefix = rest => {
    for (let idx = rest.length - 1; idx > 0; idx--) {
      if (rest[idx] !== "_") continue;
      const mod = goModToPursMod.get(rest.slice(0, idx));
      if (mod !== undefined) {
        if (!added.has(mod)) {
          added.add(mod);
          deps.push(mod);
        }
        return;
      }
    }
  };
  const isIdent = ch => (ch >= "a" && ch <= "z") || (ch >= "A" && ch <= "Z") || (ch >= "0" && ch <= "9") || ch === "_";
  const n = src.length;
  for (let i = 0; i < n; ) {
    const ch = src[i];
    if (ch === "/" && i + 1 < n && src[i + 1] === "/") {
      i += 2;
      while (i < n && src[i] !== "\n") i++;
      continue;
    }
    if (ch === "/" && i + 1 < n && src[i + 1] === "*") {
      i += 2;
      while (i + 1 < n && !(src[i] === "*" && src[i + 1] === "/")) i++;
      if (i + 1 < n) i += 2;
      continue;
    }
    if (ch === "\"" || ch === "'") {
      const q = ch;
      i++;
      while (i < n && src[i] !== q) i += src[i] === "\\" && i + 1 < n ? 2 : 1;
      if (i < n) i++;
      continue;
    }
    if (ch === "`") {
      i++;
      while (i < n && src[i] !== "`") i++;
      if (i < n) i++;
      continue;
    }
    if ((ch >= "a" && ch <= "z") || (ch >= "A" && ch <= "Z") || ch === "_") {
      const start = i++;
      while (i < n && isIdent(src[i])) i++;
      const tok = src.slice(start, i);
      if (tok.startsWith("Get_")) matchPrefix(tok.slice(4));
      else if (tok.startsWith("Call_")) matchPrefix(tok.slice(5));
      else if (tok.startsWith("New_")) matchPrefix(tok.slice(4));
      else if (tok.startsWith("Is_")) matchPrefix(tok.slice(3));
      else if (tok.startsWith("Value_")) matchPrefix(tok.slice(6));
      else if (tok[0] >= "A" && tok[0] <= "Z" && tok.includes("_")) matchPrefix(tok);
      continue;
    }
    i++;
  }
  return deps;
}

function indexGoFfiDir(root, dir, byName, out) {
  let entries;
  try {
    entries = readdirSync(dir, { withFileTypes: true });
  } catch {
    return;
  }
  for (const entry of entries) {
    const full = join(dir, entry.name);
    if (entry.isDirectory()) indexGoFfiDir(root, full, byName, out);
    else if (entry.name.endsWith(".go")) {
      let rel = relative(root, full).replace(/\\/g, "/").slice(0, -3);
      if (rel.startsWith("src/")) rel = rel.slice(4);
      const modSlash = rel.replace(/\//g, ".");
      if (byName.has(modSlash)) out.set(modSlash, full);
      else if (byName.has(rel)) out.set(rel, full);
    }
  }
}

export const pruneReachableModules = rootModule => ffiDir => names => paths => depsCsvs => () => {
  if (!names.length || !rootModule) return names.join("\n");
  const byName = new Map();
  const goModToPursMod = new Map();
  for (let i = 0; i < names.length; i++) {
    byName.set(names[i], i);
    goModToPursMod.set(names[i].replace(/\./g, "_"), names[i]);
  }
  if (!byName.has(rootModule)) return names.join("\n");
  let workspace = process.cwd();
  try {
    workspace = realpathSync(workspace);
  } catch {}
  const ffiExtraByMod = new Map();
  if (ffiDir) {
    const ffiRoot = isAbsolute(ffiDir) ? ffiDir : join(workspace, ffiDir);
    indexGoFfiDir(ffiRoot, ffiRoot, byName, ffiExtraByMod);
  }
  const seen = new Set([rootModule]);
  const queue = [rootModule];
  for (let head = 0; head < queue.length; head++) {
    const mod = queue[head];
    const idx = byName.get(mod);
    if (idx === undefined) continue;
    const csv = idx < depsCsvs.length ? depsCsvs[idx] : "";
    if (csv) {
      for (const dep of csv.split(",")) {
        if (dep && !seen.has(dep) && byName.has(dep)) {
          seen.add(dep);
          queue.push(dep);
        }
      }
    }
    let ffiText = "";
    const p = idx < paths.length ? paths[idx] : "";
    if (p) {
      const cand = p.endsWith(".purs") ? `${p.slice(0, -5)}.go` : p;
      const full = isAbsolute(cand) ? cand : join(workspace, cand);
      try {
        ffiText = readFileSync(full, "utf8");
      } catch {}
    }
    if (!ffiText) {
      const extra = ffiExtraByMod.get(mod);
      if (extra) {
        try {
          ffiText = readFileSync(extra, "utf8");
        } catch {}
      }
    }
    if (ffiText) {
      for (const dep of scanFfiModuleRefs(ffiText, goModToPursMod)) {
        if (!seen.has(dep)) {
          seen.add(dep);
          queue.push(dep);
        }
      }
    }
  }
  queue.sort();
  return queue.join("\n");
};
