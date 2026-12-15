pub fn referencedImportsImpl(
    _fallback: impl Fn(&str) -> Vec<String>,
    text: &str,
) -> Vec<String> {
    let bytes = text.as_bytes();
    let size = bytes.len();
    let mut imports: Vec<&'static str> = Vec::with_capacity(4);
    let mut index = 0usize;
    while index < size {
        let ch = bytes[index];
        if ch == b'"' || ch == b'\'' || ch == b'`' {
            index = skip_quoted(bytes, ch, index + 1);
        } else if ch == b'/' && index + 1 < size && bytes[index + 1] == b'/' {
            index = skip_line(bytes, index + 2);
        } else if ch == b'/' && index + 1 < size && bytes[index + 1] == b'*' {
            index = skip_comment(bytes, index + 2);
        } else if is_ident_byte(ch) {
            let end = skip_ident(bytes, index + 1);
            if end < size && bytes[end] == b'.' {
                if let Some(path) = known_package(&bytes[index..end]) {
                    if !imports.contains(&path) {
                        imports.push(path);
                    }
                }
            }
            index = end;
        } else {
            index += 1;
        }
    }
    imports.sort_unstable();
    imports.into_iter().map(str::to_owned).collect()
}

#[inline]
fn is_ident_byte(ch: u8) -> bool {
    ch.is_ascii_alphanumeric() || ch == b'_' || ch > 127
}

#[inline]
fn skip_ident(bytes: &[u8], mut index: usize) -> usize {
    while index < bytes.len() && is_ident_byte(bytes[index]) {
        index += 1;
    }
    index
}

#[inline]
fn skip_quoted(bytes: &[u8], quote: u8, mut index: usize) -> usize {
    while index < bytes.len() {
        let ch = bytes[index];
        if ch == quote {
            return index + 1;
        }
        if quote != b'`' && ch == b'\\' {
            index += 2;
            continue;
        }
        index += 1;
    }
    bytes.len()
}

#[inline]
fn skip_line(bytes: &[u8], mut index: usize) -> usize {
    while index < bytes.len() && bytes[index] != b'\n' {
        index += 1;
    }
    index
}

#[inline]
fn skip_comment(bytes: &[u8], mut index: usize) -> usize {
    while index < bytes.len() {
        if bytes[index] == b'*' && index + 1 < bytes.len() && bytes[index + 1] == b'/' {
            return index + 2;
        }
        index += 1;
    }
    bytes.len()
}

#[inline]
fn known_package(name: &[u8]) -> Option<&'static str> {
    match name {
        b"gopurs_runtime" => Some("gopurs/output/gopurs_runtime"),
        b"math" => Some("math"),
        b"slices" => Some("slices"),
        b"strings" => Some("strings"),
        b"sync" => Some("sync"),
        b"unsafe" => Some("unsafe"),
        b"utf8" => Some("unicode/utf8"),
        _ => None,
    }
}
