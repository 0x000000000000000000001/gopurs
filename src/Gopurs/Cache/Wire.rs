use purust_core::RawString;
use rustc_hash::FxHashMap;
use sha2::{Digest, Sha256};

const WIRE_KIND_INVALID: u8 = 0;
const WIRE_KIND_UNIT: u8 = 1;
const WIRE_KIND_BOOL: u8 = 2;
const WIRE_KIND_INT: u8 = 3;
const WIRE_KIND_NUMBER: u8 = 4;
const WIRE_KIND_STRING: u8 = 5;
const WIRE_KIND_ARRAY: u8 = 6;
const WIRE_KIND_CTOR: u8 = 7;
const WIRE_KIND_RECORD: u8 = 8;

const WIRE_GW2_ALPHA: &[u8; 92] =
    b"!#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[]^_`abcdefghijklmnopqrstuvwxyz{|}~";

const WIRE_GW2_DECODE: [i8; 128] = {
    let mut t = [-1i8; 128];
    let mut i = 0usize;
    while i < 92 {
        t[WIRE_GW2_ALPHA[i] as usize] = i as i8;
        i += 1;
    }
    t
};

fn raw_to_wtf8_bytes(raw: &str) -> Vec<u8> {
    if raw.is_ascii() {
        return raw.as_bytes().to_vec();
    }
    let units: Vec<u16> = raw
        .chars()
        .map(purust_core::purust_char_to_code_unit)
        .collect();
    let mut out = Vec::with_capacity(units.len() * 2);
    let mut i = 0usize;
    let mut tmp = [0u8; 4];
    while i < units.len() {
        let u = units[i];
        if (0xD800..=0xDBFF).contains(&u)
            && i + 1 < units.len()
            && (0xDC00..=0xDFFF).contains(&units[i + 1])
        {
            let hi = (u as u32) - 0xD800;
            let lo = (units[i + 1] as u32) - 0xDC00;
            let cp = 0x10000 + ((hi << 10) | lo);
            if let Some(c) = char::from_u32(cp) {
                out.extend_from_slice(c.encode_utf8(&mut tmp).as_bytes());
            }
            i += 2;
        } else if (0xD800..=0xDFFF).contains(&u) {
            out.push((0xE0 | (u >> 12)) as u8);
            out.push((0x80 | ((u >> 6) & 0x3F)) as u8);
            out.push((0x80 | (u & 0x3F)) as u8);
            i += 1;
        } else if let Some(c) = char::from_u32(u as u32) {
            out.extend_from_slice(c.encode_utf8(&mut tmp).as_bytes());
            i += 1;
        } else {
            i += 1;
        }
    }
    out
}

fn string_units_string(raw: &str) -> String {
    const DIGITS: &[u8; 16] = b"0123456789abcdef";
    let mut out = String::with_capacity(raw.len() * 4);
    if raw.is_ascii() {
        for &b in raw.as_bytes() {
            out.push('0');
            out.push('0');
            out.push(DIGITS[(b >> 4) as usize] as char);
            out.push(DIGITS[(b & 15) as usize] as char);
        }
        return out;
    }
    for c in raw.chars() {
        let v = purust_core::purust_char_to_code_unit(c);
        out.push(DIGITS[((v >> 12) & 15) as usize] as char);
        out.push(DIGITS[((v >> 8) & 15) as usize] as char);
        out.push(DIGITS[((v >> 4) & 15) as usize] as char);
        out.push(DIGITS[(v & 15) as usize] as char);
    }
    out
}

fn units_to_raw(hex_str: &str) -> String {
    let bytes = hex_str.as_bytes();
    let mut out = String::with_capacity(bytes.len() / 4);
    let mut i = 0usize;
    while i + 4 <= bytes.len() {
        let mut v = 0u16;
        for j in 0..4 {
            let b = bytes[i + j];
            let d = match b {
                b'0'..=b'9' => (b - b'0') as u16,
                b'a'..=b'f' => (b - b'a' + 10) as u16,
                b'A'..=b'F' => (b - b'A' + 10) as u16,
                _ => 0,
            };
            v = (v << 4) | d;
        }
        out.push(purust_core::purust_char_from_code_unit(v));
        i += 4;
    }
    out
}

#[inline]
fn is_lower_hex(bytes: &[u8]) -> bool {
    bytes
        .iter()
        .all(|&c| (b'0'..=b'9').contains(&c) || (b'a'..=b'f').contains(&c))
}

#[inline]
fn is_printable_ascii_str(s: &str) -> bool {
    s.as_bytes().iter().all(|&b| (0x20..=0x7e).contains(&b))
}

#[inline]
fn is_printable_ascii_bytes(bytes: &[u8]) -> bool {
    bytes.iter().all(|&b| (0x20..=0x7e).contains(&b))
}

fn append_uvarint(dst: &mut Vec<u8>, mut v: u32) {
    while v >= 46 {
        dst.push(WIRE_GW2_ALPHA[(46 + (v % 46)) as usize]);
        v /= 46;
    }
    dst.push(WIRE_GW2_ALPHA[v as usize]);
}

fn append_hex16(dst: &mut Vec<u8>, mut v: u64) {
    const DIGITS: &[u8; 16] = b"0123456789abcdef";
    let mut tmp = [0u8; 16];
    for i in (0..16).rev() {
        tmp[i] = DIGITS[(v & 15) as usize];
        v >>= 4;
    }
    dst.extend_from_slice(&tmp);
}

pub fn hash(text: &RawString) -> String {
    let bytes = raw_to_wtf8_bytes(text.as_str());
    let digest = Sha256::digest(&bytes);
    hex::encode(digest)
}

pub fn hex(text: &RawString) -> bool {
    let raw = text.as_str();
    raw.is_ascii() && is_lower_hex(raw.as_bytes())
}

pub fn compareStrings(a: &RawString, b: &RawString) -> i64 {
    let ra = a.as_str();
    let rb = b.as_str();
    if ra.is_ascii() && rb.is_ascii() {
        return match ra.cmp(rb) {
            std::cmp::Ordering::Less => -1,
            std::cmp::Ordering::Equal => 0,
            std::cmp::Ordering::Greater => 1,
        };
    }
    let mut ia = ra.chars().map(purust_core::purust_char_to_code_unit);
    let mut ib = rb.chars().map(purust_core::purust_char_to_code_unit);
    loop {
        match (ia.next(), ib.next()) {
            (None, None) => return 0,
            (None, Some(_)) => return -1,
            (Some(_), None) => return 1,
            (Some(x), Some(y)) if x != y => return if x < y { -1 } else { 1 },
            _ => {}
        }
    }
}

pub fn stringUnits(text: &RawString) -> String {
    string_units_string(text.as_str())
}

pub fn unitsString(text: &str) -> RawString {
    RawString::new(units_to_raw(text))
}

pub fn numberBits(value: f64) -> String {
    format!("{:016x}", value.to_bits())
}

pub fn bitsNumber(text: &str) -> f64 {
    let bits = u64::from_str_radix(text, 16).unwrap_or(0);
    f64::from_bits(bits)
}

#[derive(Clone, Copy)]
struct WireNode {
    kind: u8,
    bool_v: bool,
    int_v: i64,
    num_v: u64,
    start: i32,
    count: i32,
}

impl Default for WireNode {
    fn default() -> Self {
        Self {
            kind: WIRE_KIND_INVALID,
            bool_v: false,
            int_v: 0,
            num_v: 0,
            start: 0,
            count: 0,
        }
    }
}

#[derive(Hash, Eq, PartialEq, Clone, Copy)]
struct WireKey3(i32, i32, i32);

#[derive(Hash, Eq, PartialEq, Clone, Copy)]
struct WireKey4(i32, i32, i32, i32);

pub struct Encoder {
    strings: Vec<String>,
    str_index: FxHashMap<String, i32>,
    str_nodes: Vec<i32>,
    nodes: Vec<WireNode>,
    refs: Vec<i32>,
    types: Vec<i32>,
    type_index: FxHashMap<i32, i32>,

    unit_idx: i32,
    false_idx: i32,
    true_idx: i32,
    int_index: FxHashMap<i64, i32>,
    num_index: FxHashMap<u64, i32>,
    ctor0_index: FxHashMap<i32, i32>,
    ctor1_index: FxHashMap<u64, i32>,
    ctor2_index: FxHashMap<WireKey3, i32>,
    ctor3_index: FxHashMap<WireKey4, i32>,
    var_index: FxHashMap<Vec<u8>, i32>,
    key_buf: Vec<u8>,
}

impl Encoder {
    fn intern_str(&mut self, s: &str) -> i32 {
        if let Some(&idx) = self.str_index.get(s) {
            return idx;
        }
        let idx = self.strings.len() as i32;
        let owned = s.to_owned();
        self.strings.push(owned.clone());
        self.str_nodes.push(-1);
        self.str_index.insert(owned, idx);
        idx
    }

    fn intern_ctor_var(&mut self, tag: &str, args: &[i32]) -> i64 {
        let t_idx = self.intern_str(tag);
        self.key_buf.clear();
        self.key_buf.push(WIRE_KIND_CTOR);
        self.key_buf.extend_from_slice(&(t_idx as u32).to_le_bytes());
        self.key_buf
            .extend_from_slice(&(args.len() as u32).to_le_bytes());
        for &id in args {
            self.key_buf.extend_from_slice(&(id as u32).to_le_bytes());
        }
        if let Some(&idx) = self.var_index.get(&self.key_buf) {
            return idx as i64;
        }
        let start = self.refs.len() as i32;
        self.refs.extend_from_slice(args);
        let idx = self.nodes.len() as i32;
        self.nodes.push(WireNode {
            kind: WIRE_KIND_CTOR,
            int_v: t_idx as i64,
            start,
            count: args.len() as i32,
            ..Default::default()
        });
        let key = self.key_buf.clone();
        self.var_index.insert(key, idx);
        idx as i64
    }

    fn enc_record_strs(&mut self, fields: &[&str], vals: &[i64]) -> i64 {
        self.key_buf.clear();
        self.key_buf.push(WIRE_KIND_RECORD);
        self.key_buf
            .extend_from_slice(&(fields.len() as u32).to_le_bytes());
        let start = self.refs.len() as i32;
        for (i, f) in fields.iter().enumerate() {
            let f_idx = self.intern_str(f);
            let v_idx = vals[i] as i32;
            self.key_buf.extend_from_slice(&(f_idx as u32).to_le_bytes());
            self.key_buf.extend_from_slice(&(v_idx as u32).to_le_bytes());
            self.refs.push(f_idx);
            self.refs.push(v_idx);
        }
        if let Some(&idx) = self.var_index.get(&self.key_buf) {
            self.refs.truncate(start as usize);
            return idx as i64;
        }
        let idx = self.nodes.len() as i32;
        self.nodes.push(WireNode {
            kind: WIRE_KIND_RECORD,
            start,
            count: fields.len() as i32,
            ..Default::default()
        });
        let key = self.key_buf.clone();
        self.var_index.insert(key, idx);
        idx as i64
    }

    fn build_v2_bytes(&self, root: i64) -> Vec<u8> {
        let est = 16
            + self.strings.len() * 12
            + self.nodes.len() * 6
            + self.refs.len() * 2
            + self.types.len() * 2;
        let mut out = Vec::with_capacity(est);
        out.extend_from_slice(b"GW2\n");
        append_uvarint(&mut out, self.strings.len() as u32);
        for s in &self.strings {
            if is_printable_ascii_str(s) {
                let b = s.as_bytes();
                out.push(b'a');
                append_uvarint(&mut out, b.len() as u32);
                out.extend_from_slice(b);
            } else {
                let units = string_units_string(s);
                out.push(b'h');
                append_uvarint(&mut out, (units.len() / 4) as u32);
                out.extend_from_slice(units.as_bytes());
            }
        }
        append_uvarint(&mut out, self.nodes.len() as u32);
        for node in &self.nodes {
            match node.kind {
                WIRE_KIND_UNIT => out.push(b'U'),
                WIRE_KIND_BOOL => out.push(if node.bool_v { b'T' } else { b'F' }),
                WIRE_KIND_INT => {
                    out.push(b'I');
                    let v32 = node.int_v as i32;
                    let zz = ((v32 << 1) ^ (v32 >> 31)) as u32;
                    append_uvarint(&mut out, zz);
                }
                WIRE_KIND_NUMBER => {
                    out.push(b'N');
                    append_hex16(&mut out, node.num_v);
                }
                WIRE_KIND_STRING => {
                    out.push(b'S');
                    append_uvarint(&mut out, node.int_v as u32);
                }
                WIRE_KIND_ARRAY => {
                    out.push(b'A');
                    append_uvarint(&mut out, node.count as u32);
                    for j in 0..node.count {
                        append_uvarint(&mut out, self.refs[(node.start + j) as usize] as u32);
                    }
                }
                WIRE_KIND_CTOR => {
                    out.push(b'C');
                    append_uvarint(&mut out, node.int_v as u32);
                    append_uvarint(&mut out, node.count as u32);
                    for j in 0..node.count {
                        append_uvarint(&mut out, self.refs[(node.start + j) as usize] as u32);
                    }
                }
                WIRE_KIND_RECORD => {
                    out.push(b'R');
                    append_uvarint(&mut out, node.count as u32);
                    for j in 0..node.count {
                        append_uvarint(&mut out, self.refs[(node.start + j * 2) as usize] as u32);
                        append_uvarint(
                            &mut out,
                            self.refs[(node.start + j * 2 + 1) as usize] as u32,
                        );
                    }
                }
                _ => {}
            }
        }
        append_uvarint(&mut out, self.types.len() as u32);
        for &tid in &self.types {
            append_uvarint(&mut out, tid as u32);
        }
        append_uvarint(&mut out, root as u32);
        out
    }

    fn build_v1_string(&self, root: i64) -> String {
        use std::fmt::Write;
        let mut out = String::with_capacity(64 + self.nodes.len() * 24);
        out.push_str(r#"["ctor","WithGraph",[["array",["#);
        for (i, node) in self.nodes.iter().enumerate() {
            if i > 0 {
                out.push(',');
            }
            match node.kind {
                WIRE_KIND_UNIT => out.push_str(r#"["unit"]"#),
                WIRE_KIND_BOOL => {
                    if node.bool_v {
                        out.push_str(r#"["boolean",true]"#);
                    } else {
                        out.push_str(r#"["boolean",false]"#);
                    }
                }
                WIRE_KIND_INT => {
                    let _ = write!(out, r#"["int","{}"]"#, node.int_v);
                }
                WIRE_KIND_NUMBER => {
                    let _ = write!(out, r#"["number","{:016x}"]"#, node.num_v);
                }
                WIRE_KIND_STRING => {
                    out.push_str(r#"["string",""#);
                    out.push_str(&string_units_string(&self.strings[node.int_v as usize]));
                    out.push_str(r#""]"#);
                }
                WIRE_KIND_ARRAY => {
                    out.push_str(r#"["array",["#);
                    for j in 0..node.count {
                        if j > 0 {
                            out.push(',');
                        }
                        let _ = write!(out, r#"["int","{}"]"#, self.refs[(node.start + j) as usize]);
                    }
                    out.push_str("]]");
                }
                WIRE_KIND_CTOR => {
                    out.push_str(r#"["ctor",""#);
                    out.push_str(&self.strings[node.int_v as usize]);
                    out.push_str(r#"",["#);
                    for j in 0..node.count {
                        if j > 0 {
                            out.push(',');
                        }
                        let _ = write!(out, r#"["int","{}"]"#, self.refs[(node.start + j) as usize]);
                    }
                    out.push_str("]]");
                }
                WIRE_KIND_RECORD => {
                    out.push_str(r#"["record",["#);
                    for j in 0..node.count {
                        if j > 0 {
                            out.push(',');
                        }
                        let f_idx = self.refs[(node.start + j * 2) as usize] as usize;
                        let v_idx = self.refs[(node.start + j * 2 + 1) as usize];
                        out.push_str(r#"["#);
                        out.push('"');
                        out.push_str(&string_units_string(&self.strings[f_idx]));
                        let _ = write!(out, r#"",["int","{}"]]"#, v_idx);
                    }
                    out.push_str("]]");
                }
                _ => {}
            }
        }
        out.push_str(r#"]],["ctor","WithTypes",[["array",["#);
        for (i, &tid) in self.types.iter().enumerate() {
            if i > 0 {
                out.push(',');
            }
            let _ = write!(out, r#"["int","{}"]"#, tid);
        }
        let _ = write!(out, r#"]],["int","{}"]]]]"#, root as i32);
        out
    }
}

pub fn encCreate() -> Encoder {
    Encoder {
        strings: Vec::with_capacity(64),
        str_index: FxHashMap::with_capacity_and_hasher(64, Default::default()),
        str_nodes: Vec::with_capacity(64),
        nodes: Vec::with_capacity(128),
        refs: Vec::with_capacity(256),
        types: Vec::with_capacity(32),
        type_index: FxHashMap::with_capacity_and_hasher(32, Default::default()),
        unit_idx: -1,
        false_idx: -1,
        true_idx: -1,
        int_index: FxHashMap::with_capacity_and_hasher(32, Default::default()),
        num_index: FxHashMap::with_capacity_and_hasher(8, Default::default()),
        ctor0_index: FxHashMap::with_capacity_and_hasher(32, Default::default()),
        ctor1_index: FxHashMap::with_capacity_and_hasher(64, Default::default()),
        ctor2_index: FxHashMap::with_capacity_and_hasher(64, Default::default()),
        ctor3_index: FxHashMap::with_capacity_and_hasher(32, Default::default()),
        var_index: FxHashMap::with_capacity_and_hasher(64, Default::default()),
        key_buf: Vec::with_capacity(64),
    }
}

pub fn encUnit(e: &mut Encoder) -> i64 {
    if e.unit_idx >= 0 {
        return e.unit_idx as i64;
    }
    let idx = e.nodes.len() as i32;
    e.nodes.push(WireNode {
        kind: WIRE_KIND_UNIT,
        ..Default::default()
    });
    e.unit_idx = idx;
    idx as i64
}

pub fn encBool(e: &mut Encoder, v: bool) -> i64 {
    if v {
        if e.true_idx >= 0 {
            return e.true_idx as i64;
        }
        let idx = e.nodes.len() as i32;
        e.nodes.push(WireNode {
            kind: WIRE_KIND_BOOL,
            bool_v: true,
            ..Default::default()
        });
        e.true_idx = idx;
        idx as i64
    } else {
        if e.false_idx >= 0 {
            return e.false_idx as i64;
        }
        let idx = e.nodes.len() as i32;
        e.nodes.push(WireNode {
            kind: WIRE_KIND_BOOL,
            bool_v: false,
            ..Default::default()
        });
        e.false_idx = idx;
        idx as i64
    }
}

pub fn encInt(e: &mut Encoder, v: i64) -> i64 {
    if let Some(&idx) = e.int_index.get(&v) {
        return idx as i64;
    }
    let idx = e.nodes.len() as i32;
    e.nodes.push(WireNode {
        kind: WIRE_KIND_INT,
        int_v: v,
        ..Default::default()
    });
    e.int_index.insert(v, idx);
    idx as i64
}

pub fn encNumber(e: &mut Encoder, v: f64) -> i64 {
    let bits = v.to_bits();
    if let Some(&idx) = e.num_index.get(&bits) {
        return idx as i64;
    }
    let idx = e.nodes.len() as i32;
    e.nodes.push(WireNode {
        kind: WIRE_KIND_NUMBER,
        num_v: bits,
        ..Default::default()
    });
    e.num_index.insert(bits, idx);
    idx as i64
}

pub fn encString(e: &mut Encoder, s: &RawString) -> i64 {
    let s_idx = e.intern_str(s.as_str());
    if e.str_nodes[s_idx as usize] >= 0 {
        return e.str_nodes[s_idx as usize] as i64;
    }
    let idx = e.nodes.len() as i32;
    e.nodes.push(WireNode {
        kind: WIRE_KIND_STRING,
        int_v: s_idx as i64,
        ..Default::default()
    });
    e.str_nodes[s_idx as usize] = idx;
    idx as i64
}

pub fn encArray(e: &mut Encoder, elems: &[i64]) -> i64 {
    e.key_buf.clear();
    e.key_buf.push(WIRE_KIND_ARRAY);
    e.key_buf
        .extend_from_slice(&(elems.len() as u32).to_le_bytes());
    for &id in elems {
        e.key_buf.extend_from_slice(&(id as u32).to_le_bytes());
    }
    if let Some(&idx) = e.var_index.get(&e.key_buf) {
        return idx as i64;
    }
    let start = e.refs.len() as i32;
    for &id in elems {
        e.refs.push(id as i32);
    }
    let idx = e.nodes.len() as i32;
    e.nodes.push(WireNode {
        kind: WIRE_KIND_ARRAY,
        start,
        count: elems.len() as i32,
        ..Default::default()
    });
    let key = e.key_buf.clone();
    e.var_index.insert(key, idx);
    idx as i64
}

pub fn encCtor0(e: &mut Encoder, tag: &RawString) -> i64 {
    let t_idx = e.intern_str(tag.as_str());
    if let Some(&idx) = e.ctor0_index.get(&t_idx) {
        return idx as i64;
    }
    let idx = e.nodes.len() as i32;
    e.nodes.push(WireNode {
        kind: WIRE_KIND_CTOR,
        int_v: t_idx as i64,
        start: 0,
        count: 0,
        ..Default::default()
    });
    e.ctor0_index.insert(t_idx, idx);
    idx as i64
}

pub fn encCtor1(e: &mut Encoder, tag: &RawString, a: i64) -> i64 {
    let t_idx = e.intern_str(tag.as_str());
    let k = ((t_idx as u32 as u64) << 32) | (a as u32 as u64);
    if let Some(&idx) = e.ctor1_index.get(&k) {
        return idx as i64;
    }
    let start = e.refs.len() as i32;
    e.refs.push(a as i32);
    let idx = e.nodes.len() as i32;
    e.nodes.push(WireNode {
        kind: WIRE_KIND_CTOR,
        int_v: t_idx as i64,
        start,
        count: 1,
        ..Default::default()
    });
    e.ctor1_index.insert(k, idx);
    idx as i64
}

pub fn encCtor2(e: &mut Encoder, tag: &RawString, a: i64, b: i64) -> i64 {
    let t_idx = e.intern_str(tag.as_str());
    let k = WireKey3(t_idx, a as i32, b as i32);
    if let Some(&idx) = e.ctor2_index.get(&k) {
        return idx as i64;
    }
    let start = e.refs.len() as i32;
    e.refs.push(a as i32);
    e.refs.push(b as i32);
    let idx = e.nodes.len() as i32;
    e.nodes.push(WireNode {
        kind: WIRE_KIND_CTOR,
        int_v: t_idx as i64,
        start,
        count: 2,
        ..Default::default()
    });
    e.ctor2_index.insert(k, idx);
    idx as i64
}

pub fn encCtor3(e: &mut Encoder, tag: &RawString, a: i64, b: i64, c: i64) -> i64 {
    let t_idx = e.intern_str(tag.as_str());
    let k = WireKey4(t_idx, a as i32, b as i32, c as i32);
    if let Some(&idx) = e.ctor3_index.get(&k) {
        return idx as i64;
    }
    let start = e.refs.len() as i32;
    e.refs.push(a as i32);
    e.refs.push(b as i32);
    e.refs.push(c as i32);
    let idx = e.nodes.len() as i32;
    e.nodes.push(WireNode {
        kind: WIRE_KIND_CTOR,
        int_v: t_idx as i64,
        start,
        count: 3,
        ..Default::default()
    });
    e.ctor3_index.insert(k, idx);
    idx as i64
}

pub fn encCtor4(e: &mut Encoder, tag: &RawString, a: i64, b: i64, c: i64, d: i64) -> i64 {
    e.intern_ctor_var(tag.as_str(), &[a as i32, b as i32, c as i32, d as i32])
}

pub fn encCtor5(
    e: &mut Encoder,
    tag: &RawString,
    a: i64,
    b: i64,
    c: i64,
    d: i64,
    f: i64,
) -> i64 {
    e.intern_ctor_var(
        tag.as_str(),
        &[a as i32, b as i32, c as i32, d as i32, f as i32],
    )
}

pub fn encCtorN(e: &mut Encoder, tag: &RawString, args: &[i64]) -> i64 {
    match args.len() {
        0 => encCtor0(e, tag),
        1 => encCtor1(e, tag, args[0]),
        2 => encCtor2(e, tag, args[0], args[1]),
        3 => encCtor3(e, tag, args[0], args[1], args[2]),
        _ => {
            let tmp: Vec<i32> = args.iter().map(|&v| v as i32).collect();
            e.intern_ctor_var(tag.as_str(), &tmp)
        }
    }
}

pub fn encRecord(e: &mut Encoder, fields: &[RawString], vals: &[i64]) -> i64 {
    let strs: Vec<&str> = fields.iter().map(RawString::as_str).collect();
    e.enc_record_strs(&strs, vals)
}

pub fn encRecord2(
    e: &mut Encoder,
    k0: &RawString,
    v0: i64,
    k1: &RawString,
    v1: i64,
) -> i64 {
    e.enc_record_strs(&[k0.as_str(), k1.as_str()], &[v0, v1])
}

pub fn encRecord3(
    e: &mut Encoder,
    k0: &RawString,
    v0: i64,
    k1: &RawString,
    v1: i64,
    k2: &RawString,
    v2: i64,
) -> i64 {
    e.enc_record_strs(&[k0.as_str(), k1.as_str(), k2.as_str()], &[v0, v1, v2])
}

pub fn encRecord4(
    e: &mut Encoder,
    k0: &RawString,
    v0: i64,
    k1: &RawString,
    v1: i64,
    k2: &RawString,
    v2: i64,
    k3: &RawString,
    v3: i64,
) -> i64 {
    e.enc_record_strs(
        &[k0.as_str(), k1.as_str(), k2.as_str(), k3.as_str()],
        &[v0, v1, v2, v3],
    )
}

pub fn encType(e: &mut Encoder, node_id: i64) -> i64 {
    let nid = node_id as i32;
    if let Some(&idx) = e.type_index.get(&nid) {
        return idx as i64;
    }
    let idx = e.types.len() as i32;
    e.types.push(nid);
    e.type_index.insert(nid, idx);
    idx as i64
}

pub fn encFinishV2(e: &Encoder, root: i64) -> String {
    let bytes = e.build_v2_bytes(root);
    // GW2 output is pure ASCII.
    unsafe { String::from_utf8_unchecked(bytes) }
}

pub fn encHashV2(e: &Encoder, root: i64) -> String {
    let bytes = e.build_v2_bytes(root);
    let digest = Sha256::digest(&bytes);
    hex::encode(digest)
}

pub fn encFinishV1(e: &Encoder, root: i64) -> String {
    e.build_v1_string(root)
}

pub struct Decoder {
    ok: bool,
    strings: Vec<String>,
    nodes: Vec<WireNode>,
    refs: Vec<i32>,
    types: Vec<i32>,
    root: i32,
}

fn invalid_decoder() -> Decoder {
    Decoder {
        ok: false,
        strings: Vec::new(),
        nodes: Vec::new(),
        refs: Vec::new(),
        types: Vec::new(),
        root: 0,
    }
}

fn parse_gw2(text: &str) -> Option<Decoder> {
    let bytes = text.as_bytes();
    let n = bytes.len();
    let mut pos = 4usize;

    let read_uvarint = |pos: &mut usize| -> Option<u32> {
        let mut val: u64 = 0;
        let mut mult: u64 = 1;
        let mut digits = 0usize;
        loop {
            if *pos >= n {
                return None;
            }
            let b = bytes[*pos];
            *pos += 1;
            if b >= 128 {
                return None;
            }
            let d = WIRE_GW2_DECODE[b as usize];
            if d < 0 {
                return None;
            }
            if d < 46 {
                if digits > 0 && d == 0 {
                    return None;
                }
                val += (d as u64) * mult;
                if val > 0xffff_ffff {
                    return None;
                }
                return Some(val as u32);
            }
            val += ((d - 46) as u64) * mult;
            if val > 0xffff_ffff || digits >= 5 {
                return None;
            }
            mult *= 46;
            digits += 1;
        }
    };
    let read_count = |pos: &mut usize| -> Option<usize> {
        let v = read_uvarint(pos)?;
        if v > 0x7fff_ffff {
            return None;
        }
        Some(v as usize)
    };

    let num_strings = read_count(&mut pos)?;
    let mut strs = Vec::with_capacity(num_strings);
    for _ in 0..num_strings {
        if pos >= n {
            return None;
        }
        let tag = bytes[pos];
        pos += 1;
        match tag {
            b'a' => {
                let len = read_count(&mut pos)?;
                if pos + len > n {
                    return None;
                }
                let sub = &bytes[pos..pos + len];
                if !is_printable_ascii_bytes(sub) {
                    return None;
                }
                let s = unsafe { std::str::from_utf8_unchecked(sub) };
                strs.push(s.to_owned());
                pos += len;
            }
            b'h' => {
                let units = read_count(&mut pos)?;
                if units > (n - pos) / 4 {
                    return None;
                }
                let hex_bytes = &bytes[pos..pos + units * 4];
                if !is_lower_hex(hex_bytes) {
                    return None;
                }
                let hex_str = unsafe { std::str::from_utf8_unchecked(hex_bytes) };
                let decoded = units_to_raw(hex_str);
                if is_printable_ascii_str(&decoded) {
                    return None;
                }
                strs.push(decoded);
                pos += units * 4;
            }
            _ => return None,
        }
    }

    let num_nodes = read_count(&mut pos)?;
    let mut nodes = Vec::with_capacity(num_nodes);
    let mut refs = Vec::with_capacity(num_nodes * 2);
    for i in 0..num_nodes {
        if pos >= n {
            return None;
        }
        let tag = bytes[pos];
        pos += 1;
        match tag {
            b'U' => nodes.push(WireNode {
                kind: WIRE_KIND_UNIT,
                ..Default::default()
            }),
            b'F' => nodes.push(WireNode {
                kind: WIRE_KIND_BOOL,
                bool_v: false,
                ..Default::default()
            }),
            b'T' => nodes.push(WireNode {
                kind: WIRE_KIND_BOOL,
                bool_v: true,
                ..Default::default()
            }),
            b'I' => {
                let u = read_uvarint(&mut pos)?;
                let v = ((u >> 1) ^ (0u32.wrapping_sub(u & 1))) as i32;
                nodes.push(WireNode {
                    kind: WIRE_KIND_INT,
                    int_v: v as i64,
                    ..Default::default()
                });
            }
            b'N' => {
                if pos + 16 > n {
                    return None;
                }
                let hb = &bytes[pos..pos + 16];
                if !is_lower_hex(hb) {
                    return None;
                }
                let hs = unsafe { std::str::from_utf8_unchecked(hb) };
                let bits = u64::from_str_radix(hs, 16).ok()?;
                nodes.push(WireNode {
                    kind: WIRE_KIND_NUMBER,
                    num_v: bits,
                    ..Default::default()
                });
                pos += 16;
            }
            b'S' => {
                let idx = read_count(&mut pos)?;
                if idx >= num_strings {
                    return None;
                }
                nodes.push(WireNode {
                    kind: WIRE_KIND_STRING,
                    int_v: idx as i64,
                    ..Default::default()
                });
            }
            b'A' => {
                let count = read_count(&mut pos)?;
                let start = refs.len() as i32;
                for _ in 0..count {
                    let r = read_count(&mut pos)?;
                    if r >= i {
                        return None;
                    }
                    refs.push(r as i32);
                }
                nodes.push(WireNode {
                    kind: WIRE_KIND_ARRAY,
                    start,
                    count: count as i32,
                    ..Default::default()
                });
            }
            b'C' => {
                let tag_idx = read_count(&mut pos)?;
                if tag_idx >= num_strings || strs[tag_idx].is_empty() {
                    return None;
                }
                let count = read_count(&mut pos)?;
                let start = refs.len() as i32;
                for _ in 0..count {
                    let r = read_count(&mut pos)?;
                    if r >= i {
                        return None;
                    }
                    refs.push(r as i32);
                }
                nodes.push(WireNode {
                    kind: WIRE_KIND_CTOR,
                    int_v: tag_idx as i64,
                    start,
                    count: count as i32,
                    ..Default::default()
                });
            }
            b'R' => {
                let count = read_count(&mut pos)?;
                let start = refs.len() as i32;
                for _ in 0..count {
                    let field_idx = read_count(&mut pos)?;
                    if field_idx >= num_strings {
                        return None;
                    }
                    let r = read_count(&mut pos)?;
                    if r >= i {
                        return None;
                    }
                    refs.push(field_idx as i32);
                    refs.push(r as i32);
                }
                nodes.push(WireNode {
                    kind: WIRE_KIND_RECORD,
                    start,
                    count: count as i32,
                    ..Default::default()
                });
            }
            _ => return None,
        }
    }

    let num_types = read_count(&mut pos)?;
    let mut types = Vec::with_capacity(num_types);
    for _ in 0..num_types {
        let r = read_count(&mut pos)?;
        if r >= num_nodes {
            return None;
        }
        types.push(r as i32);
    }
    let root_ref = read_count(&mut pos)?;
    if root_ref >= num_nodes || pos != n {
        return None;
    }
    Some(Decoder {
        ok: true,
        strings: strs,
        nodes,
        refs,
        types,
        root: root_ref as i32,
    })
}

fn parse_v1_ref(raw: &serde_json::Value, limit: usize) -> Option<i32> {
    let arr = raw.as_array()?;
    if arr.len() != 2 || arr[0].as_str()? != "int" {
        return None;
    }
    let s = arr[1].as_str()?;
    if s.is_empty() {
        return None;
    }
    let v: i64 = s.parse().ok()?;
    if v < 0 || v > 0x7fff_ffff || v.to_string() != s || (v as usize) >= limit {
        return None;
    }
    Some(v as i32)
}

fn parse_json_v1(text: &str) -> Option<Decoder> {
    let top: serde_json::Value = serde_json::from_str(text).ok()?;
    fn raw_ctor<'a>(v: &'a serde_json::Value, name: &str) -> Option<&'a [serde_json::Value]> {
        let arr = v.as_array()?;
        if arr.len() != 3 || arr[0].as_str()? != "ctor" || arr[1].as_str()? != name {
            return None;
        }
        Some(arr[2].as_array()?.as_slice())
    }
    fn raw_arr<'a>(v: &'a serde_json::Value) -> Option<&'a [serde_json::Value]> {
        let arr = v.as_array()?;
        if arr.len() != 2 || arr[0].as_str()? != "array" {
            return None;
        }
        Some(arr[1].as_array()?.as_slice())
    }
    let graph_args = raw_ctor(&top, "WithGraph")?;
    if graph_args.len() != 2 {
        return None;
    }
    let raw_nodes = raw_arr(&graph_args[0])?;
    let type_args = raw_ctor(&graph_args[1], "WithTypes")?;
    if type_args.len() != 2 {
        return None;
    }
    let raw_types = raw_arr(&type_args[0])?;

    let num_nodes = raw_nodes.len();
    let mut nodes = Vec::with_capacity(num_nodes);
    let mut strs: Vec<String> = Vec::new();
    let mut refs: Vec<i32> = Vec::new();

    for (i, rn) in raw_nodes.iter().enumerate() {
        let arr = rn.as_array()?;
        let tag = arr.first()?.as_str()?;
        match tag {
            "unit" => {
                if arr.len() != 1 {
                    return None;
                }
                nodes.push(WireNode {
                    kind: WIRE_KIND_UNIT,
                    ..Default::default()
                });
            }
            "boolean" => {
                if arr.len() != 2 {
                    return None;
                }
                let b = arr[1].as_bool()?;
                nodes.push(WireNode {
                    kind: WIRE_KIND_BOOL,
                    bool_v: b,
                    ..Default::default()
                });
            }
            "int" => {
                if arr.len() != 2 {
                    return None;
                }
                let s = arr[1].as_str()?;
                let v: i32 = s.parse().ok()?;
                if v.to_string() != s {
                    return None;
                }
                nodes.push(WireNode {
                    kind: WIRE_KIND_INT,
                    int_v: v as i64,
                    ..Default::default()
                });
            }
            "number" => {
                if arr.len() != 2 {
                    return None;
                }
                let s = arr[1].as_str()?;
                if s.len() != 16 || !is_lower_hex(s.as_bytes()) {
                    return None;
                }
                let bits = u64::from_str_radix(s, 16).ok()?;
                nodes.push(WireNode {
                    kind: WIRE_KIND_NUMBER,
                    num_v: bits,
                    ..Default::default()
                });
            }
            "string" => {
                if arr.len() != 2 {
                    return None;
                }
                let s = arr[1].as_str()?;
                if s.len() % 4 != 0 || !is_lower_hex(s.as_bytes()) {
                    return None;
                }
                let decoded = units_to_raw(s);
                if string_units_string(&decoded) != s {
                    return None;
                }
                let s_idx = strs.len() as i32;
                strs.push(decoded);
                nodes.push(WireNode {
                    kind: WIRE_KIND_STRING,
                    int_v: s_idx as i64,
                    ..Default::default()
                });
            }
            "array" => {
                if arr.len() != 2 {
                    return None;
                }
                let elems = arr[1].as_array()?;
                let start = refs.len() as i32;
                for elem in elems {
                    refs.push(parse_v1_ref(elem, i)?);
                }
                nodes.push(WireNode {
                    kind: WIRE_KIND_ARRAY,
                    start,
                    count: elems.len() as i32,
                    ..Default::default()
                });
            }
            "ctor" => {
                if arr.len() != 3 {
                    return None;
                }
                let name = arr[1].as_str()?;
                let args = arr[2].as_array()?;
                let t_idx = strs.len() as i32;
                strs.push(purust_core::purust_string_from_utf8(name));
                let start = refs.len() as i32;
                for arg in args {
                    refs.push(parse_v1_ref(arg, i)?);
                }
                nodes.push(WireNode {
                    kind: WIRE_KIND_CTOR,
                    int_v: t_idx as i64,
                    start,
                    count: args.len() as i32,
                    ..Default::default()
                });
            }
            "record" => {
                if arr.len() != 2 {
                    return None;
                }
                let fields = arr[1].as_array()?;
                let start = refs.len() as i32;
                for field in fields {
                    let pair = field.as_array()?;
                    if pair.len() != 2 {
                        return None;
                    }
                    let f_hex = pair[0].as_str()?;
                    if f_hex.len() % 4 != 0 || !is_lower_hex(f_hex.as_bytes()) {
                        return None;
                    }
                    let f_name = units_to_raw(f_hex);
                    if string_units_string(&f_name) != f_hex {
                        return None;
                    }
                    let r = parse_v1_ref(&pair[1], i)?;
                    let f_idx = strs.len() as i32;
                    strs.push(f_name);
                    refs.push(f_idx);
                    refs.push(r);
                }
                nodes.push(WireNode {
                    kind: WIRE_KIND_RECORD,
                    start,
                    count: fields.len() as i32,
                    ..Default::default()
                });
            }
            _ => return None,
        }
    }

    let mut types = Vec::with_capacity(raw_types.len());
    for rt in raw_types {
        types.push(parse_v1_ref(rt, num_nodes)?);
    }
    let root_ref = parse_v1_ref(&type_args[1], num_nodes)?;
    Some(Decoder {
        ok: true,
        strings: strs,
        nodes,
        refs,
        types,
        root: root_ref,
    })
}

pub fn decParse(text: &RawString) -> Decoder {
    let raw = text.as_str();
    let parsed = if raw.starts_with("GW2\n") {
        parse_gw2(raw)
    } else {
        let utf8 = text.to_utf8_lossy();
        parse_json_v1(&utf8)
    };
    parsed.unwrap_or_else(invalid_decoder)
}

pub fn decOk(d: &Decoder) -> bool {
    d.ok
}

pub fn decRoot(d: &Decoder) -> i64 {
    d.root as i64
}

pub fn decTypeCount(d: &Decoder) -> i64 {
    d.types.len() as i64
}

pub fn decTypeNode(d: &Decoder, i: i64) -> i64 {
    d.types[i as usize] as i64
}

pub fn decNodeCount(d: &Decoder) -> i64 {
    d.nodes.len() as i64
}

pub fn decKind(d: &Decoder, id: i64) -> i64 {
    if id < 0 || (id as usize) >= d.nodes.len() {
        return 0;
    }
    d.nodes[id as usize].kind as i64
}

pub fn decBoolVal(d: &Decoder, id: i64) -> bool {
    d.nodes[id as usize].bool_v
}

pub fn decIntVal(d: &Decoder, id: i64) -> i64 {
    d.nodes[id as usize].int_v
}

pub fn decNumberVal(d: &Decoder, id: i64) -> f64 {
    f64::from_bits(d.nodes[id as usize].num_v)
}

pub fn decStringVal(d: &Decoder, id: i64) -> RawString {
    RawString::new(d.strings[d.nodes[id as usize].int_v as usize].clone())
}

pub fn decArrayLen(d: &Decoder, id: i64) -> i64 {
    d.nodes[id as usize].count as i64
}

pub fn decArrayElem(d: &Decoder, id: i64, i: i64) -> i64 {
    let node = &d.nodes[id as usize];
    d.refs[(node.start + i as i32) as usize] as i64
}

pub fn decCtorTag(d: &Decoder, id: i64) -> RawString {
    RawString::new(d.strings[d.nodes[id as usize].int_v as usize].clone())
}

pub fn decCtorArity(d: &Decoder, id: i64) -> i64 {
    d.nodes[id as usize].count as i64
}

pub fn decCtorArg(d: &Decoder, id: i64, i: i64) -> i64 {
    let node = &d.nodes[id as usize];
    d.refs[(node.start + i as i32) as usize] as i64
}

pub fn decRecordLen(d: &Decoder, id: i64) -> i64 {
    d.nodes[id as usize].count as i64
}

pub fn decRecordField(d: &Decoder, id: i64, i: i64) -> RawString {
    let node = &d.nodes[id as usize];
    RawString::new(d.strings[d.refs[(node.start + (i as i32) * 2) as usize] as usize].clone())
}

pub fn decRecordVal(d: &Decoder, id: i64, i: i64) -> i64 {
    let node = &d.nodes[id as usize];
    d.refs[(node.start + (i as i32) * 2 + 1) as usize] as i64
}
