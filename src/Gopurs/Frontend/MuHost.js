// Handwritten FFI for Gopurs.Frontend.MuHost (Node.js host fallback).
import fs from "node:fs";
import path from "node:path";
import crypto from "node:crypto";
import { execFileSync } from "node:child_process";

export const readTextFile = (p) => () => {
  try {
    return { ok: true, value: fs.readFileSync(p, "utf8"), error: "" };
  } catch (err) {
    return { ok: false, value: "", error: String(err?.message ?? err) };
  }
};

export const lookupEnvImpl = (key) => () =>
  Object.prototype.hasOwnProperty.call(process.env, key)
    ? { ok: true, value: String(process.env[key]), error: "" }
    : { ok: false, value: "", error: "" };

export const readTextFilesPar = (paths) => () =>
  paths.map((p) => {
    try {
      return { path: p, ok: true, value: fs.readFileSync(p, "utf8"), error: "" };
    } catch (err) {
      return { path: p, ok: false, value: "", error: String(err?.message ?? err) };
    }
  });

function isCoarseRacilyClean(mtimeNs, ctimeNs, nowNs) {
  if (mtimeNs % 1000000n !== 0n || ctimeNs % 1000000n !== 0n) return false;
  const cutoff = nowNs - 2000000000n;
  return ctimeNs > cutoff || mtimeNs > cutoff;
}

function statFileToken(p, st) {
  const hashContent = () => {
    try {
      return "sha256:" + crypto.createHash("sha256").update(fs.readFileSync(p)).digest("hex");
    } catch {
      return "";
    }
  };
  if (process.env.GOPURS_DISABLE_STAT_CACHE === "1") return hashContent();
  const mtimeNs = st.mtimeNs;
  const ctimeNs = st.ctimeNs;
  // Guard against coarse-granularity filesystems (ms/s ticks) within a 2s window
  // where either ctime or mtime is recent enough that an in-place rewrite
  // (including one preserving an older mtime) could keep timestamps unchanged.
  if (isCoarseRacilyClean(mtimeNs, ctimeNs, BigInt(Date.now()) * 1000000n)) {
    return hashContent();
  }
  return `${mtimeNs}:${ctimeNs}:${st.ino}:${st.dev}`;
}

export const statFilesPar = (paths) => () =>
  paths.map((p) => {
    try {
      const st = fs.statSync(p, { bigint: true });
      return { path: p, exists: true, mtimeNs: statFileToken(p, st), size: Number(st.size) };
    } catch {
      return { path: p, exists: false, mtimeNs: "", size: 0 };
    }
  });

export const writeTextFile = (p) => (content) => () => {
  try {
    fs.writeFileSync(p, content, "utf8");
    return { ok: true, error: "" };
  } catch (err) {
    return { ok: false, error: String(err?.message ?? err) };
  }
};

export const writeFilesPar = (items) => () => {
  try {
    for (const it of items) {
      fs.mkdirSync(path.dirname(it.path), { recursive: true });
      fs.writeFileSync(it.path, it.content, "utf8");
    }
    return { ok: true, error: "" };
  } catch (err) {
    return { ok: false, error: String(err?.message ?? err) };
  }
};

export const writeOutputsPar = (outputDir) => (quiet) => (items) => () => {
  try {
    fs.mkdirSync(outputDir, { recursive: true });
    for (const it of items) {
      const modDir = path.join(outputDir, it.modName);
      fs.mkdirSync(modDir, { recursive: true });
      fs.writeFileSync(path.join(modDir, "corefn.json"), it.json, "utf8");
    }
    printCompiledSummary(outputDir)(quiet)(items.map((it) => it.modName))();
    return { ok: true, error: "" };
  } catch (err) {
    return { ok: false, error: String(err?.message ?? err) };
  }
};

export const mkdirAll = (p) => () => {
  try {
    fs.mkdirSync(p, { recursive: true });
    return { ok: true, error: "" };
  } catch (err) {
    return { ok: false, error: String(err?.message ?? err) };
  }
};

export const fileExists = (p) => () => fs.existsSync(p);

function isTastCorefnFile(filePath) {
  try {
    const raw = fs.readFileSync(filePath, "utf8");
    if (!raw.includes('"dataDecls"') && !raw.includes('"classDecls"') && !raw.includes('"typeTable"')) {
      return false;
    }
    const parsed = JSON.parse(raw);
    return Boolean(
      parsed &&
      (Array.isArray(parsed.dataDecls) || Array.isArray(parsed.classDecls) || Array.isArray(parsed.typeTable))
    );
  } catch {
    return false;
  }
}

export const hasCorefnOutput = (outputDir) => () => {
  try {
    if (fs.existsSync(path.join(outputDir, ".mu-cache"))) return false;
    for (const ent of fs.readdirSync(outputDir, { withFileTypes: true })) {
      if (!ent.isDirectory()) continue;
      if (ent.name.startsWith(".") || ent.name === "gopurs_runtime" || ent.name === "purescript" || ent.name === "main") continue;
      if (isTastCorefnFile(path.join(outputDir, ent.name, "corefn.json"))) return true;
    }
    return false;
  } catch {
    return false;
  }
};

export const ensureGoDependencies = (outputDir) => (pkgDirs) => (reachablePursPaths) => () => {
  const reqs = new Map();
  const seenDir = new Set();
  const loadManifestFromDir = (rawDir) => {
    const dir = path.resolve(rawDir || ".");
    if (seenDir.has(dir)) return { ok: true, found: false, error: "" };
    seenDir.add(dir);
    const mp = path.join(dir, "go-dependencies.json");
    if (!fs.existsSync(mp)) return { ok: true, found: false, error: "" };
    let m;
    try {
      m = JSON.parse(fs.readFileSync(mp, "utf8"));
    } catch (err) {
      return { ok: false, found: true, error: `invalid go-dependencies.json ${mp}: ${err.message}` };
    }
    if (m?.schema !== 1 || !m.require || typeof m.require !== "object") {
      return { ok: false, found: true, error: `invalid go-dependencies.json schema: ${mp}` };
    }
    for (const [mod, ver] of Object.entries(m.require)) {
      const prev = reqs.get(mod);
      if (prev && prev.version !== ver) {
        return { ok: false, found: true, error: `conflicting Go dependency ${mod}: ${prev.version} vs ${ver}` };
      }
      reqs.set(mod, { version: ver, srcPath: mp });
    }
    return { ok: true, found: true, error: "" };
  };
  for (const rawDir of pkgDirs) {
    const res = loadManifestFromDir(rawDir);
    if (!res.ok) return { ok: false, error: res.error };
  }
  if (Array.isArray(reachablePursPaths) && reachablePursPaths.length > 0) {
    const seenAncestor = new Set();
    for (const p of reachablePursPaths) {
      if (!p.endsWith(".purs")) continue;
      const goPath = p.slice(0, -5) + ".go";
      if (!fs.existsSync(goPath)) continue;
      let resolvedGoPath;
      try {
        resolvedGoPath = fs.realpathSync(goPath);
      } catch {
        resolvedGoPath = path.resolve(goPath);
      }
      let dir = path.dirname(resolvedGoPath);
      for (let depth = 0; depth < 8; depth++) {
        if (seenAncestor.has(dir)) break;
        seenAncestor.add(dir);
        const res = loadManifestFromDir(dir);
        if (!res.ok) return { ok: false, error: res.error };
        if (res.found) break;
        if (
          fs.existsSync(path.join(dir, "spago.yaml")) ||
          fs.existsSync(path.join(dir, "go.mod")) ||
          fs.existsSync(path.join(dir, ".git"))
        ) {
          break;
        }
        const parent = path.dirname(dir);
        if (parent === dir) break;
        dir = parent;
      }
    }
  }
  if (reqs.size === 0) return { ok: true, error: "" };
  const modPath = path.join(outputDir, "go.mod");
  const modExists = fs.existsSync(modPath);
  const existing = new Map();
  if (modExists) {
    let inBlock = false;
    for (const raw of fs.readFileSync(modPath, "utf8").split("\n")) {
      const line = raw.replace(/\/\/.*$/, "").trim();
      if (!line) continue;
      if (inBlock) {
        if (line === ")") inBlock = false;
        else {
          const [m, v] = line.split(/\s+/);
          if (m && v) existing.set(m, v);
        }
      } else if (line.startsWith("require (") || line === "require(") {
        inBlock = true;
      } else if (line.startsWith("require ")) {
        const [m, v] = line.slice(8).trim().split(/\s+/);
        if (m && v) existing.set(m, v);
      }
    }
  }
  let missingMods = [];
  for (const [mod, { version, srcPath }] of [...reqs].sort(([a], [b]) => a.localeCompare(b))) {
    if (existing.has(mod)) {
      if (existing.get(mod) !== version) {
        return { ok: false, error: `Go dependency ${mod}: output/go.mod pins ${existing.get(mod)}, but ${srcPath} requires ${version}` };
      }
    } else {
      missingMods.push(mod);
    }
  }
  if (missingMods.length === 0 && modExists) return { ok: true, error: "" };
  if (missingMods.length > 0 && Array.isArray(reachablePursPaths) && reachablePursPaths.length > 0) {
    const needed = new Set();
    for (const p of reachablePursPaths) {
      if (!p.endsWith(".purs")) continue;
      const goPath = p.slice(0, -5) + ".go";
      let text;
      try {
        text = fs.readFileSync(goPath, "utf8");
      } catch {
        continue;
      }
      for (const mod of missingMods) {
        if (!needed.has(mod) && text.includes('"' + mod)) needed.add(mod);
      }
      if (needed.size === missingMods.length) break;
    }
    missingMods = missingMods.filter((m) => needed.has(m));
  }
  const missing = missingMods.map((m) => `${m}@${reqs.get(m).version}`);
  if (missing.length === 0) {
    if (!modExists) {
      fs.mkdirSync(outputDir, { recursive: true });
      fs.writeFileSync(modPath, "module gopurs/output\n\ngo 1.24.0\n", "utf8");
    }
    return { ok: true, error: "" };
  }
  try {
    fs.mkdirSync(outputDir, { recursive: true });
    if (!modExists) fs.writeFileSync(modPath, "module gopurs/output\n\ngo 1.24.0\n", "utf8");
    const env = { ...process.env, GOWORK: "off", GOTOOLCHAIN: "local", GOFLAGS: "" };
    execFileSync("go", ["get", ...missing], { cwd: outputDir, env, encoding: "utf8" });
    return { ok: true, error: "" };
  } catch (err) {
    return { ok: false, error: `go get ${missing.join(" ")} failed: ${String(err?.message ?? err)}` };
  }
};

export const printLine = (s) => () => {
  process.stdout.write(s + "\n");
};

export const printErrLine = (s) => () => {
  process.stderr.write(s + "\n");
};

export const printCompiledSummary = (outputDir) => (quiet) => (modNames) => () => {
  const n = modNames.length;
  for (let i = 0; i < n; i++) {
    if (quiet) process.stderr.write(`[${i + 1} of ${n}] Compiling ${modNames[i]}\n`);
    else process.stdout.write(`mu: compiled ${modNames[i]} -> ${outputDir}/${modNames[i]}/corefn.json\n`);
  }
};

let packCachePath = "";
let packCacheBuf = null;
let packCacheIndex = null;

function loadPack(packPath) {
  if (packCachePath === packPath && packCacheIndex !== null) return;
  let data;
  try {
    data = fs.readFileSync(packPath);
  } catch {
    packCachePath = packPath;
    packCacheBuf = null;
    packCacheIndex = new Map();
    return;
  }
  const idx = new Map();
  let pos = 0;
  while (pos + 8 <= data.length) {
    const kLen = data.readUInt32BE(pos);
    const vLen = data.readUInt32BE(pos + 4);
    pos += 8;
    if (pos + kLen + vLen > data.length) break;
    const k = data.subarray(pos, pos + kLen).toString("utf8");
    const vStart = pos + kLen;
    const vEnd = vStart + vLen;
    idx.set(k, [vStart, vEnd]);
    pos = vEnd;
  }
  packCachePath = packPath;
  packCacheBuf = data;
  packCacheIndex = idx;
}

export const packExistingKeys = (packPath) => () => {
  loadPack(packPath);
  return Array.from(packCacheIndex.keys());
};

export const readPackEntries = (packPath) => (keys) => () => {
  loadPack(packPath);
  return keys.map((k) => {
    const span = packCacheIndex.get(k);
    if (!span) return { path: k, ok: false, value: "", error: `missing pack entry: ${k}` };
    return { path: k, ok: true, value: packCacheBuf.subarray(span[0], span[1]).toString("utf8"), error: "" };
  });
};

export const writePackEntries = (packPath) => (reset) => (items) => () => {
  packCachePath = "";
  packCacheBuf = null;
  packCacheIndex = null;
  if (items.length === 0 && !reset) return { ok: true, error: "" };
  try {
    fs.mkdirSync(path.dirname(packPath), { recursive: true });
    const chunks = [];
    for (const it of items) {
      const kb = Buffer.from(it.path, "utf8");
      const vb = Buffer.from(it.content, "utf8");
      const hdr = Buffer.allocUnsafe(8);
      hdr.writeUInt32BE(kb.length, 0);
      hdr.writeUInt32BE(vb.length, 4);
      chunks.push(hdr, kb, vb);
    }
    const buf = Buffer.concat(chunks);
    if (reset) fs.writeFileSync(packPath, buf);
    else fs.appendFileSync(packPath, buf);
    return { ok: true, error: "" };
  } catch (err) {
    return { ok: false, error: String(err?.message ?? err) };
  }
};

export const writeColdCache = (packPath) => (manifestPath) => (modKeys) => (ifaceStrs) => (instsStrs) => (manifestEntries) => () => {
  const items = [];
  for (let i = 0; i < modKeys.length; i++) {
    items.push({ path: modKeys[i] + ".iface", content: ifaceStrs[i] });
    if (instsStrs[i].length > 0) items.push({ path: modKeys[i] + ".insts", content: instsStrs[i] });
  }
  const wr1 = writePackEntries(packPath)(true)(items)();
  if (!wr1.ok) return wr1;
  const manContent =
    "mu-externs-v3\n" +
    String(manifestEntries.length) +
    (manifestEntries.length > 0 ? "\n" + manifestEntries.join("\n") : "");
  return writeTextFile(manifestPath)(manContent)();
};

export const startAsyncOutputWriter = (_outputDir) => () => 0;
export const enqueueOutputFile = (_tok) => (_modName) => (_jsonStr) => "";
export const flushAsyncOutputWriter = (_res) => () => ({ ok: true, error: "" });

export const sha256Hex = (s) => crypto.createHash("sha256").update(s, "utf8").digest("hex");

function matchSimpleGlob(pattern, name) {
  const re = new RegExp(
    "^" + pattern.replace(/[.+^${}()|[\]\\]/g, "\\$&").replace(/\*/g, "[^/]*").replace(/\?/g, "[^/]") + "$"
  );
  return re.test(name);
}

export const expandGlobs = (patterns) => () => {
  const seen = new Set();
  const out = [];
  const add = (p) => {
    if (!seen.has(p)) {
      seen.add(p);
      out.push(p);
    }
  };
  for (const pat of patterns) {
    if (!/[*?\[]/.test(pat)) {
      add(pat);
      continue;
    }
    const idx = pat.indexOf("**");
    if (idx >= 0) {
      const prefix = pat.slice(0, idx).replace(/\/$/, "") || ".";
      const suffix = pat.slice(idx + 2).replace(/^\//, "");
      const matched = [];
      const walk = (dir) => {
        let entries;
        try {
          entries = fs.readdirSync(dir, { withFileTypes: true });
        } catch {
          return;
        }
        for (const ent of entries) {
          const full = path.join(dir, ent.name);
          if (ent.isDirectory()) walk(full);
          else if (ent.isFile() || ent.isSymbolicLink()) {
            if (!suffix || matchSimpleGlob(suffix, ent.name)) matched.push(full);
          }
        }
      };
      walk(prefix);
      matched.sort();
      for (const m of matched) add(m);
    } else {
      const dir = path.dirname(pat);
      const base = path.basename(pat);
      try {
        const entries = fs.readdirSync(dir).filter((f) => matchSimpleGlob(base, f)).sort();
        for (const f of entries) add(dir === "." ? f : path.join(dir, f));
      } catch {
        // ignore missing dir
      }
    }
  }
  return out;
};

export const parMap = (f) => (xs) => xs.map(f);

export const runDag = (_tok) => (_depOffsets) => (_depFlat) => (priorities) => (initEnv) => (worker) => (commit) => (isErr) => {
  const n = priorities.length;
  const results = new Array(n);
  let env = initEnv;
  for (let i = 0; i < n; i++) {
    const res = worker(env)(i);
    if (isErr(res)) return [res];
    results[i] = res;
    env = commit(res)(env);
  }
  return results;
};

export const newNativePtrMemo = (_cap) => new Map();
export const nativePtrMemoApply = (m) => (f) => (v) => {
  if (m.has(v)) return m.get(v);
  const r = f(v);
  m.set(v, r);
  return r;
};

export const newNativeStrInterner = (_cap) => new Map();
export const nativeStrIntern = (m) => (s) => {
  const hit = m.get(s);
  if (hit !== undefined) return hit;
  const id = "#" + m.size;
  m.set(s, id);
  return id;
};

export const joinStrings = (sep) => (xs) => xs.join(sep);
export const joinInts = (sep) => (xs) => xs.join(sep);
export const escapeJsonString = (s) => JSON.stringify(s).slice(1, -1);
export const escapeLine = (s) =>
  s.replace(/\\/g, "\\\\").replace(/\n/g, "\\n").replace(/\r/g, "\\r").replace(/\t/g, "\\t");
export const unescapeLine = (s) => {
  let out = "";
  for (let i = 0; i < s.length; i++) {
    if (s[i] === "\\" && i + 1 < s.length) {
      i++;
      const c = s[i];
      if (c === "n") out += "\n";
      else if (c === "r") out += "\r";
      else if (c === "t") out += "\t";
      else out += c;
    } else {
      out += s[i];
    }
  }
  return out;
};
export const splitLines = (s) => s.split("\n");
export const parseNumberImpl = (s) => {
  const v = Number(s);
  return Number.isFinite(v) ? { ok: true, value: v } : { ok: false, value: 0 };
};
export const parseHexIntImpl = (s) => {
  const v = Number.parseInt(s, 16);
  return Number.isSafeInteger(v) ? { ok: true, value: v } : { ok: false, value: 0 };
};
export const charFromCode = (c) => String.fromCodePoint(c);
export const newNativeCodePoints = (s) => {
  const cps = Array.from(s, (ch) => ch.codePointAt(0));
  return { s, cps, isBmp: s.length === cps.length };
};
export const nativeCodePointsArray = (ncp) => ncp.cps;
export const nativeCodePointsSlice = (ncp) => (start) => (end) => {
  const s = Math.max(0, start);
  const e = Math.min(ncp.cps.length, end);
  if (s >= e) return "";
  if (ncp.isBmp) return ncp.s.slice(s, e);
  let out = "";
  for (let i = s; i < e; i++) out += String.fromCodePoint(ncp.cps[i]);
  return out;
};
export const codePointsToString = (cps) => String.fromCodePoint(...cps);
export const isUnicodeLower = (cp) => /\p{Ll}|\p{Lm}|\p{Lo}/u.test(String.fromCodePoint(cp));
export const isUnicodeUpper = (cp) => /\p{Lu}|\p{Lt}/u.test(String.fromCodePoint(cp));
export const isUnicodeOp = (cp) => /\p{S}|\p{P}/u.test(String.fromCodePoint(cp));

export const buildDagPlan = (names) => (depCsvs) => {
  const n = names.length;
  if (n === 0) return { order: [], depOffsets: [0], depFlat: [] };
  const nameToIdx = new Map();
  for (let i = 0; i < n; i++) nameToIdx.set(names[i], i);
  const indegree = new Int32Array(n);
  const localDeps = Array.from({ length: n }, () => []);
  const rev = Array.from({ length: n }, () => []);
  for (let i = 0; i < n; i++) {
    const seen = new Set([i]);
    if (depCsvs[i].length > 0) {
      for (const depName of depCsvs[i].split(",")) {
        const d = nameToIdx.get(depName);
        if (d !== undefined && !seen.has(d)) {
          seen.add(d);
          localDeps[i].push(d);
          indegree[i]++;
          rev[d].push(i);
        }
      }
    }
  }
  const ready = [];
  for (let i = 0; i < n; i++) if (indegree[i] === 0) ready.push(i);
  ready.sort((a, b) => (names[a] < names[b] ? -1 : names[a] > names[b] ? 1 : 0));
  const order = [];
  const posInOrder = new Int32Array(n);
  while (ready.length > 0) {
    const u = ready.shift();
    posInOrder[u] = order.length;
    order.push(u);
    let added = false;
    for (const v of rev[u]) {
      indegree[v]--;
      if (indegree[v] === 0) {
        ready.push(v);
        added = true;
      }
    }
    if (added) ready.sort((a, b) => (names[a] < names[b] ? -1 : names[a] > names[b] ? 1 : 0));
  }
  if (order.length < n) return { order: [-1], depOffsets: [0], depFlat: [] };
  const depOffsets = [0];
  const depFlat = [];
  for (let ni = 0; ni < n; ni++) {
    const orig = order[ni];
    for (const d of localDeps[orig]) depFlat.push(posInOrder[d]);
    depOffsets.push(depFlat.length);
  }
  return { order, depOffsets, depFlat };
};

export const computeAncestors = (depOffsets) => (depFlat) => (seeds) => {
  const n = depOffsets.length - 1;
  if (n <= 0) return [];
  const visited = new Array(n).fill(false);
  const stack = [];
  for (const s of seeds) {
    if (s >= 0 && s < n && !visited[s]) {
      visited[s] = true;
      stack.push(s);
    }
  }
  while (stack.length > 0) {
    const u = stack.pop();
    const start = depOffsets[u];
    const end = depOffsets[u + 1];
    for (let k = start; k < end; k++) {
      const d = depFlat[k];
      if (d >= 0 && d < n && !visited[d]) {
        visited[d] = true;
        stack.push(d);
      }
    }
  }
  return visited;
};

export const startGoDepsPrewarm = () => () => () => () => 0;

export const waitGoDepsPrewarm = () => () => {};

export const runGoBuild = (outputDir) => (outBin) => (devMode) => () => {
  try {
    const absOut = path.resolve(outBin);
    fs.mkdirSync(path.dirname(absOut), { recursive: true });
    const args = ["build", "-buildvcs=false", "-pgo=off"];
    if (devMode) args.push("-gcflags=all=-N -l", "-ldflags=-w");
    args.push("-o", absOut, "./main");
    const t0 = Date.now();
    execFileSync("go", args, { cwd: outputDir, stdio: ["ignore", "pipe", "pipe"] });
    if (process.env.GOPURS_QUIET !== "1") {
      process.stderr.write(`[gopurs] go build: ${Date.now() - t0} ms\n`);
    }
    return { ok: true, error: "" };
  } catch (err) {
    const detail = (err?.stderr ? String(err.stderr) : String(err?.message ?? err)).trim();
    return { ok: false, error: "go build failed:\n" + detail };
  }
};

export const tryFastSpagoScope = () => () => () => () => () => () => () => () => () => ({
  ok: false,
  files: [],
  packageDirs: [],
  censorWarnings: [],
  goModMatched: false,
});

export const saveFastSpagoScope = () => () => () => () => () => () => () => () => () => () => () => ({
  ok: true,
  error: "",
});

export const enableBatchMode = () => {};

export const releaseProcessArena = () => {};
