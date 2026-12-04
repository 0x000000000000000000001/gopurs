// Handwritten FFI for Main; keep in sync with the .purs foreign imports.
pub fn Main_exitFailure() -> purust_core::Value {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(|_| std::process::exit(1))))
}

pub fn Main_cliArgs() -> purust_core::Value {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(|_| {
        let args: Vec<purust_core::Value> = std::env::args()
            .skip(1)
            .map(purust_core::Value::from)
            .collect();
        purust_core::Value::Array(std::rc::Rc::new(args))
    })))
}

pub fn Main_initNativeDefaults() -> purust_core::Value {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(|_| purust_core::Value::Unit)))
}
