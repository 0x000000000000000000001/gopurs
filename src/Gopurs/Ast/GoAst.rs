// Handwritten FFI for Gopurs.Ast.GoAst; keep in sync with the .purs foreign imports.
use rustc_hash::FxHashMap;
use std::cell::RefCell;

thread_local! {
    static GOAST_NAME_CACHE: RefCell<FxHashMap<((usize, usize), purust_core::PursString), purust_core::PursString>> =
        RefCell::new(FxHashMap::default());
}

pub fn Gopurs_Ast_GoAst_memoizeName(
    sanitize: purust_core::Func1<purust_core::PursString, purust_core::PursString>,
    name: purust_core::PursString,
) -> purust_core::PursString {
    // Func1 is a #[repr(C)] two-word tagged union (static fn ptr / shared fat ptr / adapted node).
    let fn_key: (usize, usize) = unsafe { std::ptr::read(&sanitize as *const _ as *const (usize, usize)) };
    if let Some(hit) = GOAST_NAME_CACHE.with(|c| c.borrow().get(&(fn_key, name.clone())).cloned()) {
        return hit;
    }
    let result = sanitize.invoke(name.clone());
    GOAST_NAME_CACHE.with(|c| {
        c.borrow_mut().insert((fn_key, name), result.clone());
    });
    result
}
