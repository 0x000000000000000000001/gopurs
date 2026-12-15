use std::ffi::c_void;

unsafe extern "C" {
    fn gopurs_go_free(ptr: *mut c_void);
    fn gopurs_go_set_args(args_json: *const u8, args_len: usize);
    fn gopurs_bc_freeze_native_compiler(err_ptr: *mut *mut u8, err_len: *mut usize) -> i32;
    fn gopurs_bc_release_compiler_snapshot();
}

pub fn withSnapshot(run: impl Fn()) {
    let args: Vec<String> = std::env::args().collect();
    if let Ok(json) = serde_json::to_vec(&args) {
        unsafe {
            gopurs_go_set_args(json.as_ptr(), json.len());
        }
    }
    let mut err_ptr: *mut u8 = std::ptr::null_mut();
    let mut err_len: usize = 0;
    let rc = unsafe { gopurs_bc_freeze_native_compiler(&mut err_ptr, &mut err_len) };
    if rc != 0 {
        let msg = if !err_ptr.is_null() && err_len > 0 {
            let s = unsafe {
                let bytes = std::slice::from_raw_parts(err_ptr, err_len);
                String::from_utf8_lossy(bytes).into_owned()
            };
            unsafe { gopurs_go_free(err_ptr as *mut c_void) };
            s
        } else {
            "unknown snapshot error".to_owned()
        };
        eprintln!("[gopurs] compiler snapshot: {msg}");
        std::process::exit(1);
    }
    run();
}

pub fn release() {
    unsafe {
        gopurs_bc_release_compiler_snapshot();
    }
}
