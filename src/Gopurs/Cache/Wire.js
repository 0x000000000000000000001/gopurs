// Handwritten FFI for Gopurs.Cache.Wire; keep in sync with the .purs foreign imports.
import { createHash } from "node:crypto";

const KIND_INVALID = 0;
const KIND_UNIT = 1;
const KIND_BOOL = 2;
const KIND_INT = 3;
const KIND_NUMBER = 4;
const KIND_STRING = 5;
const KIND_ARRAY = 6;
const KIND_CTOR = 7;
const KIND_RECORD = 8;

const GW2_ALPHA = "!#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[]^_`abcdefghijklmnopqrstuvwxyz{|}~";
const GW2_DECODE = new Int8Array(128).fill(-1);
for (let i = 0; i < GW2_ALPHA.length; i++) GW2_DECODE[GW2_ALPHA.charCodeAt(i)] = i;

export const hash = text => createHash("sha256").update(text, "utf8").digest("hex");
export const compareStrings = a => b => a < b ? -1 : a > b ? 1 : 0;
export const hex = text => {
  for (let i = 0; i < text.length; i++) {
    const c = text.charCodeAt(i);
    if (!((c >= 48 && c <= 57) || (c >= 97 && c <= 102))) return false;
  }
  return true;
};
export const stringUnits = text => {
  let result = "";
  for (let i = 0; i < text.length; i++) result += text.charCodeAt(i).toString(16).padStart(4, "0");
  return result;
};
export const unitsString = text => {
  let result = "";
  for (let i = 0; i < text.length; i += 4) result += String.fromCharCode(parseInt(text.slice(i, i + 4), 16));
  return result;
};
const f64Buf = Buffer.allocUnsafe(8);
export const numberBits = value => {
  f64Buf.writeDoubleBE(value, 0);
  return f64Buf.toString("hex");
};
export const bitsNumber = text => Buffer.from(text, "hex").readDoubleBE(0);

function isPrintableASCII(s) {
  for (let i = 0; i < s.length; i++) {
    const c = s.charCodeAt(i);
    if (c < 0x20 || c > 0x7e) return false;
  }
  return true;
}

function encodeUVarint(v) {
  v = v >>> 0;
  let out = "";
  while (v >= 46) {
    out += GW2_ALPHA[46 + (v % 46)];
    v = Math.floor(v / 46);
  }
  out += GW2_ALPHA[v];
  return out;
}

function internStr(e, s) {
  let idx = e.strIndex.get(s);
  if (idx !== undefined) return idx;
  idx = e.strings.length;
  e.strings.push(s);
  e.strNodes.push(-1);
  e.strIndex.set(s, idx);
  return idx;
}

export const encCreate = () => ({
  strings: [],
  strIndex: new Map(),
  strNodes: [],
  nodes: [],
  types: [],
  typeIndex: new Map(),
  unitIdx: -1,
  falseIdx: -1,
  trueIdx: -1,
  intIndex: new Map(),
  numIndex: new Map(),
  ctor0Index: new Map(),
  varIndex: new Map(),
});

export const encUnit = e => () => {
  if (e.unitIdx >= 0) return e.unitIdx;
  const idx = e.nodes.length;
  e.nodes.push({ kind: KIND_UNIT });
  e.unitIdx = idx;
  return idx;
};

export const encBool = e => v => () => {
  if (v) {
    if (e.trueIdx >= 0) return e.trueIdx;
    const idx = e.nodes.length;
    e.nodes.push({ kind: KIND_BOOL, boolV: true });
    e.trueIdx = idx;
    return idx;
  }
  if (e.falseIdx >= 0) return e.falseIdx;
  const idx = e.nodes.length;
  e.nodes.push({ kind: KIND_BOOL, boolV: false });
  e.falseIdx = idx;
  return idx;
};

export const encInt = e => v => () => {
  const existing = e.intIndex.get(v);
  if (existing !== undefined) return existing;
  const idx = e.nodes.length;
  e.nodes.push({ kind: KIND_INT, intV: v });
  e.intIndex.set(v, idx);
  return idx;
};

export const encNumber = e => v => () => {
  const bits = numberBits(v);
  const existing = e.numIndex.get(bits);
  if (existing !== undefined) return existing;
  const idx = e.nodes.length;
  e.nodes.push({ kind: KIND_NUMBER, numBits: bits, numV: v });
  e.numIndex.set(bits, idx);
  return idx;
};

export const encString = e => s => () => {
  const sIdx = internStr(e, s);
  const existing = e.strNodes[sIdx];
  if (existing >= 0) return existing;
  const idx = e.nodes.length;
  e.nodes.push({ kind: KIND_STRING, intV: sIdx });
  e.strNodes[sIdx] = idx;
  return idx;
};

export const encArray = e => elems => () => {
  const key = "A:" + elems.join(",");
  const existing = e.varIndex.get(key);
  if (existing !== undefined) return existing;
  const idx = e.nodes.length;
  e.nodes.push({ kind: KIND_ARRAY, refs: elems.slice() });
  e.varIndex.set(key, idx);
  return idx;
};

export const encCtor0 = e => tag => () => {
  const tIdx = internStr(e, tag);
  const existing = e.ctor0Index.get(tIdx);
  if (existing !== undefined) return existing;
  const idx = e.nodes.length;
  e.nodes.push({ kind: KIND_CTOR, intV: tIdx, refs: [] });
  e.ctor0Index.set(tIdx, idx);
  return idx;
};

function internCtor(e, tag, args) {
  const tIdx = internStr(e, tag);
  if (args.length === 0) {
    const existing = e.ctor0Index.get(tIdx);
    if (existing !== undefined) return existing;
    const idx = e.nodes.length;
    e.nodes.push({ kind: KIND_CTOR, intV: tIdx, refs: [] });
    e.ctor0Index.set(tIdx, idx);
    return idx;
  }
  const key = "C:" + tIdx + ":" + args.join(",");
  const existing = e.varIndex.get(key);
  if (existing !== undefined) return existing;
  const idx = e.nodes.length;
  e.nodes.push({ kind: KIND_CTOR, intV: tIdx, refs: args });
  e.varIndex.set(key, idx);
  return idx;
}

export const encCtor1 = e => tag => a => () => internCtor(e, tag, [a]);
export const encCtor2 = e => tag => a => b => () => internCtor(e, tag, [a, b]);
export const encCtor3 = e => tag => a => b => c => () => internCtor(e, tag, [a, b, c]);
export const encCtor4 = e => tag => a => b => c => d => () => internCtor(e, tag, [a, b, c, d]);
export const encCtor5 = e => tag => a => b => c => d => f => () => internCtor(e, tag, [a, b, c, d, f]);
export const encCtorN = e => tag => args => () => internCtor(e, tag, args.slice());

export const encRecord = e => fields => vals => () => {
  const n = fields.length;
  const pairs = new Array(n * 2);
  let key = "R:" + n;
  for (let i = 0; i < n; i++) {
    const fIdx = internStr(e, fields[i]);
    const vIdx = vals[i];
    pairs[i * 2] = fIdx;
    pairs[i * 2 + 1] = vIdx;
    key += ":" + fIdx + "=" + vIdx;
  }
  const existing = e.varIndex.get(key);
  if (existing !== undefined) return existing;
  const idx = e.nodes.length;
  e.nodes.push({ kind: KIND_RECORD, refs: pairs, count: n });
  e.varIndex.set(key, idx);
  return idx;
};

export const encRecord2 = e => k0 => v0 => k1 => v1 => encRecord(e)([k0, k1])([v0, v1]);
export const encRecord3 = e => k0 => v0 => k1 => v1 => k2 => v2 => encRecord(e)([k0, k1, k2])([v0, v1, v2]);
export const encRecord4 = e => k0 => v0 => k1 => v1 => k2 => v2 => k3 => v3 => encRecord(e)([k0, k1, k2, k3])([v0, v1, v2, v3]);

export const encType = e => nodeId => () => {
  const existing = e.typeIndex.get(nodeId);
  if (existing !== undefined) return existing;
  const idx = e.types.length;
  e.types.push(nodeId);
  e.typeIndex.set(nodeId, idx);
  return idx;
};

function buildV2String(e, root) {
  const parts = ["GW2\n", encodeUVarint(e.strings.length)];
  for (let i = 0; i < e.strings.length; i++) {
    const s = e.strings[i];
    if (isPrintableASCII(s)) {
      parts.push("a", encodeUVarint(s.length), s);
    } else {
      const units = stringUnits(s);
      parts.push("h", encodeUVarint(units.length / 4), units);
    }
  }
  parts.push(encodeUVarint(e.nodes.length));
  for (let i = 0; i < e.nodes.length; i++) {
    const node = e.nodes[i];
    switch (node.kind) {
      case KIND_UNIT:
        parts.push("U");
        break;
      case KIND_BOOL:
        parts.push(node.boolV ? "T" : "F");
        break;
      case KIND_INT: {
        const v = node.intV | 0;
        const zz = ((v << 1) ^ (v >> 31)) >>> 0;
        parts.push("I", encodeUVarint(zz));
        break;
      }
      case KIND_NUMBER:
        parts.push("N", node.numBits);
        break;
      case KIND_STRING:
        parts.push("S", encodeUVarint(node.intV));
        break;
      case KIND_ARRAY:
        parts.push("A", encodeUVarint(node.refs.length));
        for (let j = 0; j < node.refs.length; j++) parts.push(encodeUVarint(node.refs[j]));
        break;
      case KIND_CTOR:
        parts.push("C", encodeUVarint(node.intV), encodeUVarint(node.refs.length));
        for (let j = 0; j < node.refs.length; j++) parts.push(encodeUVarint(node.refs[j]));
        break;
      case KIND_RECORD:
        parts.push("R", encodeUVarint(node.count));
        for (let j = 0; j < node.refs.length; j++) parts.push(encodeUVarint(node.refs[j]));
        break;
    }
  }
  parts.push(encodeUVarint(e.types.length));
  for (let i = 0; i < e.types.length; i++) parts.push(encodeUVarint(e.types[i]));
  parts.push(encodeUVarint(root));
  return parts.join("");
}

export const encFinishV2 = e => root => () => buildV2String(e, root);
export const encHashV2 = e => root => () => hash(buildV2String(e, root));

const v1Ref = id => '["int","' + id + '"]';

export const encFinishV1 = e => root => () => {
  const renderedNodes = new Array(e.nodes.length);
  for (let i = 0; i < e.nodes.length; i++) {
    const node = e.nodes[i];
    switch (node.kind) {
      case KIND_UNIT:
        renderedNodes[i] = '["unit"]';
        break;
      case KIND_BOOL:
        renderedNodes[i] = node.boolV ? '["boolean",true]' : '["boolean",false]';
        break;
      case KIND_INT:
        renderedNodes[i] = '["int","' + node.intV + '"]';
        break;
      case KIND_NUMBER:
        renderedNodes[i] = '["number","' + node.numBits + '"]';
        break;
      case KIND_STRING:
        renderedNodes[i] = '["string","' + stringUnits(e.strings[node.intV]) + '"]';
        break;
      case KIND_ARRAY:
        renderedNodes[i] = '["array",[' + node.refs.map(v1Ref).join(",") + ']]';
        break;
      case KIND_CTOR:
        renderedNodes[i] = '["ctor","' + e.strings[node.intV] + '",[' + node.refs.map(v1Ref).join(",") + ']]';
        break;
      case KIND_RECORD: {
        const fs = new Array(node.count);
        for (let j = 0; j < node.count; j++) {
          fs[j] = '["' + stringUnits(e.strings[node.refs[j * 2]]) + '",' + v1Ref(node.refs[j * 2 + 1]) + ']';
        }
        renderedNodes[i] = '["record",[' + fs.join(",") + ']]';
        break;
      }
    }
  }
  const renderedTypes = e.types.map(v1Ref).join(",");
  return '["ctor","WithGraph",[["array",[' + renderedNodes.join(",") + ']],["ctor","WithTypes",[["array",[' + renderedTypes + ']],' + v1Ref(root) + ']]]]';
};

const INVALID_DECODER = { ok: false, strings: [], nodes: [], types: [], root: -1 };

function parseGW2(text) {
  let pos = 4;
  const n = text.length;
  function readUVarint() {
    let val = 0;
    let mult = 1;
    let digits = 0;
    for (;;) {
      if (pos >= n) return -1;
      const b = text.charCodeAt(pos++);
      if (b >= 128) return -1;
      const d = GW2_DECODE[b];
      if (d < 0) return -1;
      if (d < 46) {
        if (digits > 0 && d === 0) return -1;
        val += d * mult;
        if (val > 0xffffffff) return -1;
        return val;
      }
      val += (d - 46) * mult;
      if (val > 0xffffffff || digits >= 5) return -1;
      mult *= 46;
      digits++;
    }
  }
  function readCount() {
    const v = readUVarint();
    return v < 0 || v > 0x7fffffff ? -1 : v;
  }
  const numStrings = readCount();
  if (numStrings < 0) return INVALID_DECODER;
  const strings = new Array(numStrings);
  for (let s = 0; s < numStrings; s++) {
    if (pos >= n) return INVALID_DECODER;
    const tag = text.charCodeAt(pos++);
    if (tag === 97) { // 'a'
      const len = readCount();
      if (len < 0 || pos + len > n) return INVALID_DECODER;
      const sub = text.slice(pos, pos + len);
      if (!isPrintableASCII(sub)) return INVALID_DECODER;
      strings[s] = sub;
      pos += len;
    } else if (tag === 104) { // 'h'
      const units = readCount();
      if (units < 0 || units > Math.floor((n - pos) / 4)) return INVALID_DECODER;
      const hexStr = text.slice(pos, pos + units * 4);
      if (!hex(hexStr)) return INVALID_DECODER;
      const decoded = unitsString(hexStr);
      if (isPrintableASCII(decoded)) return INVALID_DECODER;
      strings[s] = decoded;
      pos += units * 4;
    } else {
      return INVALID_DECODER;
    }
  }
  const numNodes = readCount();
  if (numNodes < 0) return INVALID_DECODER;
  const nodes = new Array(numNodes);
  for (let i = 0; i < numNodes; i++) {
    if (pos >= n) return INVALID_DECODER;
    const tag = text.charCodeAt(pos++);
    switch (tag) {
      case 85: // 'U'
        nodes[i] = { kind: KIND_UNIT };
        break;
      case 70: // 'F'
        nodes[i] = { kind: KIND_BOOL, boolV: false };
        break;
      case 84: // 'T'
        nodes[i] = { kind: KIND_BOOL, boolV: true };
        break;
      case 73: { // 'I'
        const u = readUVarint();
        if (u < 0) return INVALID_DECODER;
        const v = ((u >>> 1) ^ -(u & 1)) | 0;
        nodes[i] = { kind: KIND_INT, intV: v };
        break;
      }
      case 78: { // 'N'
        if (pos + 16 > n) return INVALID_DECODER;
        const hexStr = text.slice(pos, pos + 16);
        if (!hex(hexStr)) return INVALID_DECODER;
        nodes[i] = { kind: KIND_NUMBER, numV: bitsNumber(hexStr) };
        pos += 16;
        break;
      }
      case 83: { // 'S'
        const idx = readCount();
        if (idx < 0 || idx >= numStrings) return INVALID_DECODER;
        nodes[i] = { kind: KIND_STRING, intV: idx };
        break;
      }
      case 65: { // 'A'
        const count = readCount();
        if (count < 0) return INVALID_DECODER;
        const refs = new Array(count);
        for (let j = 0; j < count; j++) {
          const ref = readCount();
          if (ref < 0 || ref >= i) return INVALID_DECODER;
          refs[j] = ref;
        }
        nodes[i] = { kind: KIND_ARRAY, refs };
        break;
      }
      case 67: { // 'C'
        const tagIdx = readCount();
        if (tagIdx < 0 || tagIdx >= numStrings || strings[tagIdx] === "") return INVALID_DECODER;
        const count = readCount();
        if (count < 0) return INVALID_DECODER;
        const refs = new Array(count);
        for (let j = 0; j < count; j++) {
          const ref = readCount();
          if (ref < 0 || ref >= i) return INVALID_DECODER;
          refs[j] = ref;
        }
        nodes[i] = { kind: KIND_CTOR, intV: tagIdx, refs };
        break;
      }
      case 82: { // 'R'
        const count = readCount();
        if (count < 0) return INVALID_DECODER;
        const refs = new Array(count * 2);
        for (let j = 0; j < count; j++) {
          const fIdx = readCount();
          if (fIdx < 0 || fIdx >= numStrings) return INVALID_DECODER;
          const ref = readCount();
          if (ref < 0 || ref >= i) return INVALID_DECODER;
          refs[j * 2] = fIdx;
          refs[j * 2 + 1] = ref;
        }
        nodes[i] = { kind: KIND_RECORD, refs, count };
        break;
      }
      default:
        return INVALID_DECODER;
    }
  }
  const numTypes = readCount();
  if (numTypes < 0) return INVALID_DECODER;
  const types = new Array(numTypes);
  for (let t = 0; t < numTypes; t++) {
    const ref = readCount();
    if (ref < 0 || ref >= numNodes) return INVALID_DECODER;
    types[t] = ref;
  }
  const root = readCount();
  if (root < 0 || root >= numNodes || pos !== n) return INVALID_DECODER;
  return { ok: true, strings, nodes, types, root };
}

function parseV1Ref(raw, limit) {
  if (!Array.isArray(raw) || raw.length !== 2 || raw[0] !== "int" || typeof raw[1] !== "string") return -1;
  const s = raw[1];
  if (s.length === 0) return -1;
  const v = Number(s);
  if (!Number.isInteger(v) || v < 0 || v > 0x7fffffff || String(v) !== s || v >= limit) return -1;
  return v;
}

function parseJsonV1(text) {
  let top;
  try {
    top = JSON.parse(text);
  } catch {
    return INVALID_DECODER;
  }
  const rawCtor = (v, name) =>
    Array.isArray(v) && v.length === 3 && v[0] === "ctor" && v[1] === name && Array.isArray(v[2]) ? v[2] : null;
  const rawArr = v =>
    Array.isArray(v) && v.length === 2 && v[0] === "array" && Array.isArray(v[1]) ? v[1] : null;
  const graphArgs = rawCtor(top, "WithGraph");
  if (!graphArgs || graphArgs.length !== 2) return INVALID_DECODER;
  const rawNodes = rawArr(graphArgs[0]);
  if (!rawNodes) return INVALID_DECODER;
  const typeArgs = rawCtor(graphArgs[1], "WithTypes");
  if (!typeArgs || typeArgs.length !== 2) return INVALID_DECODER;
  const rawTypes = rawArr(typeArgs[0]);
  if (!rawTypes) return INVALID_DECODER;

  const numNodes = rawNodes.length;
  const nodes = new Array(numNodes);
  const strings = [];
  const addStr = s => {
    const idx = strings.length;
    strings.push(s);
    return idx;
  };
  for (let i = 0; i < numNodes; i++) {
    const arr = rawNodes[i];
    if (!Array.isArray(arr) || arr.length === 0 || typeof arr[0] !== "string") return INVALID_DECODER;
    switch (arr[0]) {
      case "unit":
        if (arr.length !== 1) return INVALID_DECODER;
        nodes[i] = { kind: KIND_UNIT };
        break;
      case "boolean":
        if (arr.length !== 2 || typeof arr[1] !== "boolean") return INVALID_DECODER;
        nodes[i] = { kind: KIND_BOOL, boolV: arr[1] };
        break;
      case "int": {
        if (arr.length !== 2 || typeof arr[1] !== "string") return INVALID_DECODER;
        const s = arr[1];
        const v = Number(s);
        if (!Number.isInteger(v) || v < -2147483648 || v > 2147483647 || String(v) !== s) return INVALID_DECODER;
        nodes[i] = { kind: KIND_INT, intV: v | 0 };
        break;
      }
      case "number": {
        if (arr.length !== 2 || typeof arr[1] !== "string") return INVALID_DECODER;
        const s = arr[1];
        if (s.length !== 16 || !hex(s)) return INVALID_DECODER;
        const v = bitsNumber(s);
        if (numberBits(v) !== s) return INVALID_DECODER;
        nodes[i] = { kind: KIND_NUMBER, numV: v };
        break;
      }
      case "string": {
        if (arr.length !== 2 || typeof arr[1] !== "string") return INVALID_DECODER;
        const s = arr[1];
        if (s.length % 4 !== 0 || !hex(s)) return INVALID_DECODER;
        const decoded = unitsString(s);
        if (stringUnits(decoded) !== s) return INVALID_DECODER;
        nodes[i] = { kind: KIND_STRING, intV: addStr(decoded) };
        break;
      }
      case "array": {
        if (arr.length !== 2 || !Array.isArray(arr[1])) return INVALID_DECODER;
        const elems = arr[1];
        const refs = new Array(elems.length);
        for (let j = 0; j < elems.length; j++) {
          const ref = parseV1Ref(elems[j], i);
          if (ref < 0) return INVALID_DECODER;
          refs[j] = ref;
        }
        nodes[i] = { kind: KIND_ARRAY, refs };
        break;
      }
      case "ctor": {
        if (arr.length !== 3 || typeof arr[1] !== "string" || !Array.isArray(arr[2])) return INVALID_DECODER;
        const args = arr[2];
        const refs = new Array(args.length);
        for (let j = 0; j < args.length; j++) {
          const ref = parseV1Ref(args[j], i);
          if (ref < 0) return INVALID_DECODER;
          refs[j] = ref;
        }
        nodes[i] = { kind: KIND_CTOR, intV: addStr(arr[1]), refs };
        break;
      }
      case "record": {
        if (arr.length !== 2 || !Array.isArray(arr[1])) return INVALID_DECODER;
        const fields = arr[1];
        const refs = new Array(fields.length * 2);
        for (let j = 0; j < fields.length; j++) {
          const pair = fields[j];
          if (!Array.isArray(pair) || pair.length !== 2 || typeof pair[0] !== "string") return INVALID_DECODER;
          const fHex = pair[0];
          if (fHex.length % 4 !== 0 || !hex(fHex)) return INVALID_DECODER;
          const fName = unitsString(fHex);
          if (stringUnits(fName) !== fHex) return INVALID_DECODER;
          const ref = parseV1Ref(pair[1], i);
          if (ref < 0) return INVALID_DECODER;
          refs[j * 2] = addStr(fName);
          refs[j * 2 + 1] = ref;
        }
        nodes[i] = { kind: KIND_RECORD, refs, count: fields.length };
        break;
      }
      default:
        return INVALID_DECODER;
    }
  }
  const types = new Array(rawTypes.length);
  for (let t = 0; t < rawTypes.length; t++) {
    const ref = parseV1Ref(rawTypes[t], numNodes);
    if (ref < 0) return INVALID_DECODER;
    types[t] = ref;
  }
  const root = parseV1Ref(typeArgs[1], numNodes);
  if (root < 0) return INVALID_DECODER;
  return { ok: true, strings, nodes, types, root };
}

export const decParse = text => text.startsWith("GW2\n") ? parseGW2(text) : parseJsonV1(text);
export const decOk = d => Boolean(d && d.ok);
export const decRoot = d => d.root;
export const decTypeCount = d => d.types.length;
export const decTypeNode = d => i => d.types[i];
export const decNodeCount = d => d.nodes.length;
export const decKind = d => id => (id < 0 || id >= d.nodes.length) ? KIND_INVALID : d.nodes[id].kind;
export const decBoolVal = d => id => d.nodes[id].boolV;
export const decIntVal = d => id => d.nodes[id].intV;
export const decNumberVal = d => id => d.nodes[id].numV;
export const decStringVal = d => id => d.strings[d.nodes[id].intV];
export const decArrayLen = d => id => d.nodes[id].refs.length;
export const decArrayElem = d => id => i => d.nodes[id].refs[i];
export const decCtorTag = d => id => d.strings[d.nodes[id].intV];
export const decCtorArity = d => id => d.nodes[id].refs.length;
export const decCtorArg = d => id => i => d.nodes[id].refs[i];
export const decRecordLen = d => id => d.nodes[id].count;
export const decRecordField = d => id => i => d.strings[d.nodes[id].refs[i * 2]];
export const decRecordVal = d => id => i => d.nodes[id].refs[i * 2 + 1];
