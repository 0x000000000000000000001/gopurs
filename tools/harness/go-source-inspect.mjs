import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";

function skipGoBlock(source, openBracePos) {
  let depth = 0;
  let inString = false;
  let inRawString = false;
  let inRune = false;
  let inLineComment = false;
  let inBlockComment = false;

  for (let j = openBracePos; j < source.length; j++) {
    const ch = source[j];
    const next = source[j + 1];

    if (inLineComment) {
      if (ch === "\n") inLineComment = false;
      continue;
    }
    if (inBlockComment) {
      if (ch === "*" && next === "/") {
        inBlockComment = false;
        j++;
      }
      continue;
    }
    if (inString) {
      if (ch === "\\") {
        j++;
        continue;
      }
      if (ch === '"') inString = false;
      continue;
    }
    if (inRawString) {
      if (ch === "`") inRawString = false;
      continue;
    }
    if (inRune) {
      if (ch === "\\") {
        j++;
        continue;
      }
      if (ch === "'") inRune = false;
      continue;
    }
    if (ch === "/" && next === "/") {
      inLineComment = true;
      j++;
      continue;
    }
    if (ch === "/" && next === "*") {
      inBlockComment = true;
      j++;
      continue;
    }
    if (ch === '"') {
      inString = true;
      continue;
    }
    if (ch === "`") {
      inRawString = true;
      continue;
    }
    if (ch === "'") {
      inRune = true;
      continue;
    }
    if (ch === "{") {
      depth++;
    } else if (ch === "}") {
      depth--;
      if (depth === 0) return j + 1;
    }
  }
  return source.length;
}

/**
 * Extract the full Go source text of top-level function `func <name>(...) { ... }`,
 * properly handling struct/interface return types and nested string/comment braces.
 */
export function sliceGoFunc(source, name) {
  const escaped = name.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  const match = new RegExp(`(?:^|\\n)(func ${escaped}\\()`).exec(source);
  if (!match) return "";
  const start = match.index + (match[0].startsWith("\n") ? 1 : 0);

  let i = start + match[1].length - 1;
  let parens = 0;
  for (; i < source.length; i++) {
    if (source[i] === "(") parens++;
    else if (source[i] === ")") {
      parens--;
      if (parens === 0) {
        i++;
        break;
      }
    }
  }

  while (i < source.length) {
    if (source[i] === "{") {
      if (/(?:struct|interface)\s*$/.test(source.slice(start, i))) {
        i = skipGoBlock(source, i);
        continue;
      }
      return source.slice(start, skipGoBlock(source, i));
    }
    i++;
  }
  return "";
}

/**
 * Recursively find and return the emitted Go source of `func <name>(...)`
 * inside a compiler output directory (skipping `.gopurs-cache`).
 */
export function emittedWorker(directory, name) {
  for (const entry of readdirSync(directory, { withFileTypes: true })) {
    if (entry.name === ".gopurs-cache") continue;
    const fullPath = join(directory, entry.name);
    const found = entry.isDirectory()
      ? emittedWorker(fullPath, name)
      : entry.name.endsWith(".go")
        ? sliceGoFunc(readFileSync(fullPath, "utf8"), name)
        : "";
    if (found) return found;
  }
  return "";
}

