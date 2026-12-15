// Handwritten FFI for Gopurs.Host.Watch; keep in sync with the .purs foreign imports.
use std::sync::atomic::{AtomicBool, Ordering};
use std::time::{Duration, UNIX_EPOCH};

static WATCH_STOPPED: AtomicBool = AtomicBool::new(false);

extern "C" fn watch_signal_handler(_sig: i32) {
    WATCH_STOPPED.store(true, Ordering::SeqCst);
}

unsafe extern "C" {
    fn signal(sig: i32, handler: usize) -> usize;
}

const SIGINT: i32 = 2;
const SIGTERM: i32 = 15;

pub fn waitForSourceChange(paths: &[String], poll_ms: i64) -> bool {
    let poll = Duration::from_millis(poll_ms.max(50) as u64);
    let stamp_of = |p: &str| -> (bool, u128, u64) {
        match std::fs::metadata(p) {
            Ok(m) => {
                let mt = m
                    .modified()
                    .ok()
                    .and_then(|t| t.duration_since(UNIX_EPOCH).ok())
                    .map(|d| d.as_nanos())
                    .unwrap_or(0);
                (true, mt, m.len())
            }
            Err(_) => (false, 0, 0),
        }
    };
    let base: Vec<_> = paths.iter().map(|p| stamp_of(p)).collect();
    WATCH_STOPPED.store(false, Ordering::SeqCst);
    let handler_addr = watch_signal_handler as *const () as usize;
    let prev_int = unsafe { signal(SIGINT, handler_addr) };
    let prev_term = unsafe { signal(SIGTERM, handler_addr) };
    let changed = loop {
        if WATCH_STOPPED.load(Ordering::SeqCst) {
            break false;
        }
        std::thread::sleep(poll);
        if WATCH_STOPPED.load(Ordering::SeqCst) {
            break false;
        }
        if paths.iter().enumerate().any(|(i, p)| stamp_of(p) != base[i]) {
            break true;
        }
    };
    unsafe {
        signal(SIGINT, prev_int);
        signal(SIGTERM, prev_term);
    }
    changed
}
