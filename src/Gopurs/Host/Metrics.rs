// Handwritten FFI for Gopurs.Host.Metrics; keep in sync with the .purs foreign imports.
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::OnceLock;
use std::time::Instant;

unsafe extern "C" {
    fn gopurs_go_setenv(k: *const u8, k_len: usize, v: *const u8, v_len: usize);
    fn gopurs_go_unsetenv(k: *const u8, k_len: usize);
}

static METRICS_INIT: OnceLock<(AtomicBool, AtomicBool, Instant)> = OnceLock::new();

fn state() -> &'static (AtomicBool, AtomicBool, Instant) {
    METRICS_INIT.get_or_init(|| {
        let q = std::env::var("GOPURS_QUIET").ok().as_deref() == Some("1");
        let v = std::env::var("GOPURS_VERBOSE").ok().as_deref() == Some("1");
        (AtomicBool::new(q), AtomicBool::new(v), Instant::now())
    })
}

pub fn setMemProfileRate(_rate: i64) {}

pub fn setVerbosity(quiet: bool, verbose: bool) {
    let (q, v, _) = state();
    q.store(quiet, Ordering::SeqCst);
    v.store(verbose, Ordering::SeqCst);
    unsafe {
        if quiet {
            std::env::set_var("GOPURS_QUIET", "1");
            gopurs_go_setenv(b"GOPURS_QUIET".as_ptr(), 12, b"1".as_ptr(), 1);
        } else {
            std::env::remove_var("GOPURS_QUIET");
            gopurs_go_unsetenv(b"GOPURS_QUIET".as_ptr(), 12);
        }
        if verbose {
            std::env::set_var("GOPURS_VERBOSE", "1");
            gopurs_go_setenv(b"GOPURS_VERBOSE".as_ptr(), 14, b"1".as_ptr(), 1);
        } else {
            std::env::remove_var("GOPURS_VERBOSE");
            gopurs_go_unsetenv(b"GOPURS_VERBOSE".as_ptr(), 14);
        }
    }
}

pub fn isQuiet() -> bool {
    state().0.load(Ordering::SeqCst)
}

pub fn isVerbose() -> bool {
    state().1.load(Ordering::SeqCst)
}

pub fn now() -> f64 {
    state().2.elapsed().as_nanos() as f64 / 1e6
}
