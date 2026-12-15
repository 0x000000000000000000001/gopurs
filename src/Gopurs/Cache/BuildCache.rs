// Handwritten FFI for Gopurs.Cache.BuildCache; keep in sync with the .purs foreign imports.
use serde::Serialize;
use std::ffi::c_void;

type OnMissCb = unsafe extern "C" fn(ctx: *mut c_void, data: *const u8, len: usize);

unsafe extern "C" {
    fn gopurs_go_free(ptr: *mut c_void);
    fn gopurs_bc_exchange(
        req: *const u8,
        req_len: usize,
        out_ptr: *mut *mut u8,
        out_len: *mut usize,
    );
    fn gopurs_bc_session_exchange(
        req: *const u8,
        req_len: usize,
        out_ptr: *mut *mut u8,
        out_len: *mut usize,
    );
    fn gopurs_bc_session_exchange_on_miss(
        req: *const u8,
        req_len: usize,
        cb: OnMissCb,
        ctx: *mut c_void,
        out_ptr: *mut *mut u8,
        out_len: *mut usize,
    );
    fn gopurs_bc_write_staged_file(
        stage: *const u8,
        stage_len: usize,
        rel: *const u8,
        rel_len: usize,
        content: *const u8,
        content_len: usize,
    ) -> i32;
    fn gopurs_bc_has_direct_frozen_inputs(stage: *const u8, stage_len: usize) -> i32;
    fn gopurs_bc_read_frozen_input(
        stage: *const u8,
        stage_len: usize,
        name: *const u8,
        name_len: usize,
        out_ptr: *mut *mut u8,
        out_len: *mut usize,
    );
    fn gopurs_bc_has_shared_input(
        output: *const u8,
        output_len: usize,
        sha: *const u8,
        sha_len: usize,
    ) -> i32;
    fn gopurs_bc_read_shared_input(
        output: *const u8,
        output_len: usize,
        sha: *const u8,
        sha_len: usize,
        out_ptr: *mut *mut u8,
        out_len: *mut usize,
    );
    fn gopurs_bc_read_snapshot_stamp(
        path: *const u8,
        path_len: usize,
        out_ptr: *mut *mut u8,
        out_len: *mut usize,
    );
    fn gopurs_bc_read_proof_envelope_hash(
        path: *const u8,
        path_len: usize,
        out_ptr: *mut *mut u8,
        out_len: *mut usize,
    );
    fn gopurs_bc_prune_reachable_modules(
        payload: *const u8,
        payload_len: usize,
        out_ptr: *mut *mut u8,
        out_len: *mut usize,
    );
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

pub fn exchange(request: &str) -> String {
    let mut out_ptr: *mut u8 = std::ptr::null_mut();
    let mut out_len: usize = 0;
    unsafe {
        gopurs_bc_exchange(request.as_ptr(), request.len(), &mut out_ptr, &mut out_len);
        take_go_string(out_ptr, out_len)
    }
}

pub fn sessionExchange(request: &str) -> String {
    let mut out_ptr: *mut u8 = std::ptr::null_mut();
    let mut out_len: usize = 0;
    unsafe {
        gopurs_bc_session_exchange(request.as_ptr(), request.len(), &mut out_ptr, &mut out_len);
        take_go_string(out_ptr, out_len)
    }
}

unsafe extern "C" fn on_miss_trampoline(ctx: *mut c_void, data: *const u8, len: usize) {
    let cb = unsafe { &mut *(ctx as *mut &mut dyn FnMut(String)) };
    let msg = if data.is_null() || len == 0 {
        String::new()
    } else {
        let slice = unsafe { std::slice::from_raw_parts(data, len) };
        String::from_utf8_lossy(slice).into_owned()
    };
    cb(msg);
}

pub fn sessionExchangeOnMiss(request: &str, mut on_miss: impl FnMut(String)) -> String {
    let mut out_ptr: *mut u8 = std::ptr::null_mut();
    let mut out_len: usize = 0;
    let mut fat: &mut dyn FnMut(String) = &mut on_miss;
    let ctx = (&mut fat as *mut &mut dyn FnMut(String)) as *mut c_void;
    unsafe {
        gopurs_bc_session_exchange_on_miss(
            request.as_ptr(),
            request.len(),
            on_miss_trampoline,
            ctx,
            &mut out_ptr,
            &mut out_len,
        );
        take_go_string(out_ptr, out_len)
    }
}

pub fn writeStagedFile(stage: &str, rel_path: &str, content: &str) -> bool {
    unsafe {
        gopurs_bc_write_staged_file(
            stage.as_ptr(),
            stage.len(),
            rel_path.as_ptr(),
            rel_path.len(),
            content.as_ptr(),
            content.len(),
        ) != 0
    }
}

pub fn hasDirectFrozenInputs(stage: &str) -> bool {
    unsafe { gopurs_bc_has_direct_frozen_inputs(stage.as_ptr(), stage.len()) != 0 }
}

pub fn readFrozenInput(stage: &str, name: &str) -> String {
    let mut out_ptr: *mut u8 = std::ptr::null_mut();
    let mut out_len: usize = 0;
    unsafe {
        gopurs_bc_read_frozen_input(
            stage.as_ptr(),
            stage.len(),
            name.as_ptr(),
            name.len(),
            &mut out_ptr,
            &mut out_len,
        );
        take_go_string(out_ptr, out_len)
    }
}

pub fn hasSharedInput(output: &str, sha: &str) -> bool {
    unsafe {
        gopurs_bc_has_shared_input(output.as_ptr(), output.len(), sha.as_ptr(), sha.len()) != 0
    }
}

pub fn readSharedInput(output: &str, sha: &str) -> String {
    let mut out_ptr: *mut u8 = std::ptr::null_mut();
    let mut out_len: usize = 0;
    unsafe {
        gopurs_bc_read_shared_input(
            output.as_ptr(),
            output.len(),
            sha.as_ptr(),
            sha.len(),
            &mut out_ptr,
            &mut out_len,
        );
        take_go_string(out_ptr, out_len)
    }
}

pub fn readSnapshotStamp(path: &str) -> String {
    let mut out_ptr: *mut u8 = std::ptr::null_mut();
    let mut out_len: usize = 0;
    unsafe {
        gopurs_bc_read_snapshot_stamp(path.as_ptr(), path.len(), &mut out_ptr, &mut out_len);
        take_go_string(out_ptr, out_len)
    }
}

pub fn readProofEnvelopeHash(path: &str) -> String {
    let mut out_ptr: *mut u8 = std::ptr::null_mut();
    let mut out_len: usize = 0;
    unsafe {
        gopurs_bc_read_proof_envelope_hash(path.as_ptr(), path.len(), &mut out_ptr, &mut out_len);
        take_go_string(out_ptr, out_len)
    }
}

#[derive(Serialize)]
struct PrunePayload<'a> {
    root: &'a str,
    ffi_dir: &'a str,
    names: &'a [String],
    paths: &'a [String],
    deps_csvs: &'a [String],
}

pub fn pruneReachableModules(
    root_module: &str,
    ffi_dir: &str,
    names: &[String],
    paths: &[String],
    deps_csvs: &[String],
) -> String {
    let payload = serde_json::to_vec(&PrunePayload {
        root: root_module,
        ffi_dir,
        names,
        paths,
        deps_csvs,
    })
    .unwrap_or_default();
    let mut out_ptr: *mut u8 = std::ptr::null_mut();
    let mut out_len: usize = 0;
    unsafe {
        gopurs_bc_prune_reachable_modules(
            payload.as_ptr(),
            payload.len(),
            &mut out_ptr,
            &mut out_len,
        );
        take_go_string(out_ptr, out_len)
    }
}
