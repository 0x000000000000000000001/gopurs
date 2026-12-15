// Handwritten FFI for Gopurs.Ast.GoAst; keep in sync with the .purs foreign imports.
use rustc_hash::FxHashMap;
use std::cell::RefCell;

thread_local! {
    static GOAST_NAME_CACHE: RefCell<FxHashMap<(usize, purust_core::PursString), purust_core::PursString>> =
        RefCell::new(FxHashMap::default());
}

pub fn Gopurs_Ast_GoAst_memoizeName(
    sanitize: purust_core::Func1<purust_core::PursString, purust_core::PursString>,
    name: purust_core::PursString,
) -> purust_core::PursString {
    let fn_key = match &sanitize {
        purust_core::Func1::Static(f) => *f as usize,
        purust_core::Func1::Shared(a) => std::sync::Arc::as_ptr(a) as *const () as usize,
    };
    if let Some(hit) = GOAST_NAME_CACHE.with(|c| c.borrow().get(&(fn_key, name.clone())).cloned()) {
        return hit;
    }
    let result = sanitize.invoke(name.clone());
    GOAST_NAME_CACHE.with(|c| {
        c.borrow_mut().insert((fn_key, name), result.clone());
    });
    result
}
