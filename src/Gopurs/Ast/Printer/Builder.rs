// Handwritten FFI for Gopurs.Ast.Printer.Builder; keep in sync with the .purs foreign imports.
use std::sync::{Arc, Mutex};

struct GoCodeBuilder {
    buf: Mutex<String>,
}

pub fn Gopurs_Ast_Printer_Builder_newBuilderImpl() -> purust_core::Value {
    purust_core::Value::Func1(purust_core::Func1::Shared(Arc::new(|_u| {
        purust_core::Value::box_shared(Arc::new(GoCodeBuilder {
            buf: Mutex::new(String::with_capacity(256)),
        }))
    })))
}

pub fn Gopurs_Ast_Printer_Builder_pushImpl(
    builder: purust_core::Value,
    chunk: purust_core::PursString,
) -> purust_core::Value {
    let b = builder.unwrap_class::<GoCodeBuilder>();
    b.buf.lock().unwrap().push_str(chunk.as_str());
    builder
}

pub fn Gopurs_Ast_Printer_Builder_toStringImpl(
    builder: purust_core::Value,
) -> purust_core::PursString {
    let b = builder.unwrap_class::<GoCodeBuilder>();
    let s = b.buf.lock().unwrap().clone();
    purust_core::PursString::from_std_string(s)
}
