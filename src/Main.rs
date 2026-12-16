// Handwritten FFI for Main; keep in sync with the .purs foreign imports.
unsafe extern "C" {
    fn gopurs_go_setenv(k: *const u8, k_len: usize, v: *const u8, v_len: usize);
    #[cfg(target_os = "macos")]
    fn sysctlbyname(
        name: *const std::ffi::c_char,
        oldp: *mut std::ffi::c_void,
        oldlenp: *mut usize,
        newp: *mut std::ffi::c_void,
        newlen: usize,
    ) -> std::ffi::c_int;
}

fn set_env_synced(key: &str, value: &str) {
    unsafe {
        std::env::set_var(key, value);
        gopurs_go_setenv(key.as_ptr(), key.len(), value.as_ptr(), value.len());
    }
}

pub fn exitFailure() {
    use std::io::Write as _;
    let _ = std::io::stdout().flush();
    let _ = std::io::stderr().flush();
    std::process::exit(1);
}

pub fn exitSuccess() {
    use std::io::Write as _;
    let _ = std::io::stdout().flush();
    let _ = std::io::stderr().flush();
    std::process::exit(0);
}

pub fn cliArgs() -> Vec<String> {
    std::env::args().skip(1).collect()
}

fn detect_total_memory_bytes() -> i64 {
    #[cfg(target_os = "macos")]
    {
        let mut mem: u64 = 0;
        let mut size = std::mem::size_of::<u64>();
        let rc = unsafe {
            sysctlbyname(
                b"hw.memsize\0".as_ptr() as *const std::ffi::c_char,
                (&mut mem as *mut u64).cast(),
                &mut size,
                std::ptr::null_mut(),
                0,
            )
        };
        if rc == 0 && mem > 0 {
            return mem as i64;
        }
        0
    }
    #[cfg(not(target_os = "macos"))]
    {
        if let Ok(text) = std::fs::read_to_string("/proc/meminfo") {
            for line in text.lines() {
                if let Some(rest) = line.strip_prefix("MemTotal:") {
                    if let Some(kb_str) = rest.split_whitespace().next() {
                        if let Ok(kb) = kb_str.parse::<i64>() {
                            if kb > 0 {
                                return kb * 1024;
                            }
                        }
                    }
                    break;
                }
            }
        }
        0
    }
}

pub fn initNativeDefaults() {
    let set_if_unset = |key: &str, value: &str| {
        if std::env::var_os(key).is_none() {
            set_env_synced(key, value);
        }
    };
    set_if_unset("GOPURS_GO_PACKAGES", "1");
    set_if_unset("GOPURS_GO_PACKAGE_OVERLAY", "1");
    set_if_unset("GOPURS_BUILD_MANIFEST", "1");

    let has_prepare = std::env::var_os("GOPURS_PREPARE_JOBS").is_some();
    let has_pbo = std::env::var_os("GOPURS_PBO_JOBS").is_some();
    if has_prepare && has_pbo {
        return;
    }

    const GIB: i64 = 1i64 << 30;
    let mem_bytes = detect_total_memory_bytes();
    if mem_bytes >= 32 * GIB {
        if !has_prepare {
            set_env_synced("GOPURS_PREPARE_JOBS", "8");
        }
        if !has_pbo {
            set_env_synced("GOPURS_PBO_JOBS", "8");
        }
        return;
    }

    let cpus = std::thread::available_parallelism()
        .map(|p| p.get())
        .unwrap_or(2)
        .clamp(2, 4);
    let jobs = cpus.to_string();
    if !has_prepare {
        set_env_synced("GOPURS_PREPARE_JOBS", &jobs);
    }
    if !has_pbo {
        set_env_synced("GOPURS_PBO_JOBS", &jobs);
    }
}
