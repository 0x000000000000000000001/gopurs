// Handwritten FFI for Gopurs.Ast.Printer; keep in sync with the .purs foreign imports.
pub fn Gopurs_Ast_Printer_escapeGoStringImpl(
    value: purust_core::PursString,
) -> purust_core::PursString {
    const HEX: &[u8; 16] = b"0123456789abcdef";
    let raw = value.as_str();
    if value.is_ascii_fast() {
        let bytes = raw.as_bytes();
        let mut needs = false;
        for &b in bytes {
            if b == b'"' || b == b'\\' || b < 32 || b == 127 {
                needs = true;
                break;
            }
        }
        if !needs {
            return value;
        }
        let mut out = String::with_capacity(bytes.len() + 8);
        for &b in bytes {
            if b == b'"' || b == b'\\' {
                out.push('\\');
                out.push(b as char);
            } else if b < 32 || b == 127 {
                out.push_str("\\x");
                out.push(HEX[(b >> 4) as usize] as char);
                out.push(HEX[(b & 15) as usize] as char);
            } else {
                out.push(b as char);
            }
        }
        return purust_core::PursString::from_std_string(out);
    }
    let units: Vec<u16> = raw.chars().map(purust_core::purust_char_to_code_unit).collect();
    let mut out = String::with_capacity(raw.len() + 16);
    let mut write_hex = |out: &mut String, b: u8| {
        out.push_str("\\x");
        out.push(HEX[(b >> 4) as usize] as char);
        out.push(HEX[(b & 15) as usize] as char);
    };
    let mut i = 0usize;
    while i < units.len() {
        let u = units[i];
        if u == b'"' as u16 || u == b'\\' as u16 {
            out.push('\\');
            out.push(u as u8 as char);
            i += 1;
        } else if u < 32 || u == 127 {
            write_hex(&mut out, u as u8);
            i += 1;
        } else if u == 0xFEFF {
            out.push_str("\\ufeff");
            i += 1;
        } else if (0xD800..=0xDBFF).contains(&u) {
            if i + 1 < units.len() && (0xDC00..=0xDFFF).contains(&units[i + 1]) {
                out.push(purust_core::purust_char_from_code_unit(u));
                out.push(purust_core::purust_char_from_code_unit(units[i + 1]));
                i += 2;
            } else {
                write_hex(&mut out, (0xE0 | (u >> 12)) as u8);
                write_hex(&mut out, (0x80 | ((u >> 6) & 0x3F)) as u8);
                write_hex(&mut out, (0x80 | (u & 0x3F)) as u8);
                i += 1;
            }
        } else if (0xDC00..=0xDFFF).contains(&u) {
            write_hex(&mut out, (0xE0 | (u >> 12)) as u8);
            write_hex(&mut out, (0x80 | ((u >> 6) & 0x3F)) as u8);
            write_hex(&mut out, (0x80 | (u & 0x3F)) as u8);
            i += 1;
        } else {
            out.push(purust_core::purust_char_from_code_unit(u));
            i += 1;
        }
    }
    purust_core::PursString::from_std_string(out)
}
