pub fn concatStringArrays(arrays: &[Vec<String>]) -> Vec<String> {
    let total: usize = arrays.iter().map(Vec::len).sum();
    let mut out = Vec::with_capacity(total);
    for inner in arrays {
        out.extend(inner.iter().cloned());
    }
    out
}
