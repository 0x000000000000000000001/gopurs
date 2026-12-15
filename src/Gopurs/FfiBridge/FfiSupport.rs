// Handwritten FFI for Gopurs.FfiBridge.FfiSupport; keep in sync with the .purs foreign imports.
use std::ffi::c_void;

unsafe extern "C" {
    fn gopurs_go_free(ptr: *mut c_void);
    fn gopurs_ffi_extract(
        content: *const u8,
        content_len: usize,
        out_ptr: *mut *mut u8,
        out_len: *mut usize,
    ) -> i32;
    fn gopurs_ffi_prepare(
        prefix: *const u8,
        prefix_len: usize,
        content: *const u8,
        content_len: usize,
        out_ptr: *mut *mut u8,
        out_len: *mut usize,
    ) -> i32;
    fn gopurs_ffi_bind(
        content: *const u8,
        content_len: usize,
        out_ptr: *mut *mut u8,
        out_len: *mut usize,
    ) -> i32;
    fn gopurs_ffi_packages(
        content: *const u8,
        content_len: usize,
        out_ptr: *mut *mut u8,
        out_len: *mut usize,
    ) -> i32;
    fn gopurs_ffi_package_files(
        content: *const u8,
        content_len: usize,
        out_ptr: *mut *mut u8,
        out_len: *mut usize,
    ) -> i32;
    fn gopurs_ffi_share_record_shapes(
        prefix: *const u8,
        prefix_len: usize,
        content: *const u8,
        content_len: usize,
        out_ptr: *mut *mut u8,
        out_len: *mut usize,
    ) -> i32;
    fn gopurs_ffi_optimize_generated_source(
        prefix: *const u8,
        prefix_len: usize,
        content: *const u8,
        content_len: usize,
        out_ptr: *mut *mut u8,
        out_len: *mut usize,
    ) -> i32;
}

unsafe fn take_go_string(ptr: *mut u8, len: usize) -> String {
    if ptr.is_null() || len == 0 {
        if !ptr.is_null() {
            unsafe { gopurs_go_free(ptr as *mut c_void) };
        }
        return String::new();
    }
    let s = unsafe {
        let slice = std::slice::from_raw_parts(ptr, len);
        String::from_utf8_lossy(slice).into_owned()
    };
    unsafe { gopurs_go_free(ptr as *mut c_void) };
    s
}

fn call1(
    f: unsafe extern "C" fn(*const u8, usize, *mut *mut u8, *mut usize) -> i32,
    content: &str,
    err_prefix: &str,
) -> Result<String, String> {
    let mut out_ptr: *mut u8 = std::ptr::null_mut();
    let mut out_len: usize = 0;
    let rc = unsafe { f(content.as_ptr(), content.len(), &mut out_ptr, &mut out_len) };
    let text = unsafe { take_go_string(out_ptr, out_len) };
    if rc != 0 {
        return Err(format!("{err_prefix}: {text}"));
    }
    Ok(text)
}

fn call2(
    f: unsafe extern "C" fn(*const u8, usize, *const u8, usize, *mut *mut u8, *mut usize) -> i32,
    prefix: &str,
    content: &str,
    err_prefix: &str,
) -> Result<String, String> {
    let mut out_ptr: *mut u8 = std::ptr::null_mut();
    let mut out_len: usize = 0;
    let rc = unsafe {
        f(
            prefix.as_ptr(),
            prefix.len(),
            content.as_ptr(),
            content.len(),
            &mut out_ptr,
            &mut out_len,
        )
    };
    let text = unsafe { take_go_string(out_ptr, out_len) };
    if rc != 0 {
        return Err(format!("{err_prefix}: {text}"));
    }
    Ok(text)
}

pub fn extractFfiAstImpl(content: &str) -> Result<String, String> {
    call1(gopurs_ffi_extract, content, "Go FFI parse failed")
}

pub fn prepareFfiAstImpl(prefix: &str, content: &str) -> Result<String, String> {
    call2(gopurs_ffi_prepare, prefix, content, "Go FFI parse failed")
}

pub fn bindGoSourceImpl(content: &str) -> Result<String, String> {
    call1(gopurs_ffi_bind, content, "Go FFI parse failed")
}

pub fn packageGoSourceImpl(content: &str) -> Result<String, String> {
    call1(gopurs_ffi_packages, content, "Go FFI parse failed")
}

pub fn packageGoFilesImpl(content: &str) -> Result<String, String> {
    call1(gopurs_ffi_package_files, content, "Go package emission failed")
}

pub fn shareRecordShapesImpl(prefix: &str, content: &str) -> Result<String, String> {
    call2(
        gopurs_ffi_share_record_shapes,
        prefix,
        content,
        "Go record shape emission failed",
    )
}

pub fn optimizeGeneratedSourceImpl(prefix: &str, content: &str) -> Result<String, String> {
    call2(
        gopurs_ffi_optimize_generated_source,
        prefix,
        content,
        "Go generated source optimization failed",
    )
}
