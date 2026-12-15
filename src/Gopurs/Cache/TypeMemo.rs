// Handwritten FFI for Gopurs.Cache.TypeMemo; keep in sync with the .purs foreign imports.
use rustc_hash::FxHashMap;
use std::sync::{Arc, Mutex};

struct TypeMemoInner {
    indices: FxHashMap<usize, i64>,
    keep_alive: Vec<Arc<Purs_PureScript_Backend_Optimizer_CoreFn::ExprType>>,
}

struct TypeMemoHandle {
    inner: Mutex<TypeMemoInner>,
}

pub fn Gopurs_Cache_TypeMemo_create() -> purust_core::Value {
    purust_core::Value::Func1(purust_core::Func1::Shared(Arc::new(|_u| {
        purust_core::Value::box_shared(Arc::new(TypeMemoHandle {
            inner: Mutex::new(TypeMemoInner {
                indices: FxHashMap::with_capacity_and_hasher(64, Default::default()),
                keep_alive: Vec::with_capacity(64),
            }),
        }))
    })))
}

pub fn Gopurs_Cache_TypeMemo_lookup(
    handle: purust_core::Value,
    value: Arc<Purs_PureScript_Backend_Optimizer_CoreFn::ExprType>,
) -> purust_core::Value {
    purust_core::Value::Func1(purust_core::Func1::Shared(Arc::new(move |_u| {
        let ptr = Arc::as_ptr(&value) as usize;
        let memo = handle.unwrap_class::<TypeMemoHandle>();
        let guard = memo.inner.lock().unwrap();
        purust_core::Value::Int(guard.indices.get(&ptr).copied().unwrap_or(-1))
    })))
}

pub fn Gopurs_Cache_TypeMemo_insert(
    handle: purust_core::Value,
    value: Arc<Purs_PureScript_Backend_Optimizer_CoreFn::ExprType>,
    index: i64,
) -> purust_core::Value {
    purust_core::Value::Func1(purust_core::Func1::Shared(Arc::new(move |_u| {
        let ptr = Arc::as_ptr(&value) as usize;
        let memo = handle.unwrap_class::<TypeMemoHandle>();
        let mut guard = memo.inner.lock().unwrap();
        if guard.indices.insert(ptr, index).is_none() {
            guard.keep_alive.push(value.clone());
        }
        purust_core::Value::Unit
    })))
}

pub fn Gopurs_Cache_TypeMemo_markBit(
    handle: purust_core::Value,
    value: Arc<Purs_PureScript_Backend_Optimizer_CoreFn::ExprType>,
    bit: i64,
) -> bool {
    let ptr = Arc::as_ptr(&value) as usize;
    let memo = handle.unwrap_class::<TypeMemoHandle>();
    let mut guard = memo.inner.lock().unwrap();
    if let Some(prev) = guard.indices.get_mut(&ptr) {
        if (*prev & bit) != 0 {
            return true;
        }
        *prev |= bit;
        return false;
    }
    guard.indices.insert(ptr, bit);
    guard.keep_alive.push(value);
    false
}
