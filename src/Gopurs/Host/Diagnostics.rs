// Handwritten FFI for Gopurs.Host.Diagnostics; keep in sync with the .purs foreign imports.
use std::sync::atomic::{AtomicBool, Ordering};

static DIAGNOSTIC_OBSERVED: AtomicBool = AtomicBool::new(false);

pub fn mark() {
    DIAGNOSTIC_OBSERVED.store(true, Ordering::SeqCst);
}

pub fn recorded() -> bool {
    DIAGNOSTIC_OBSERVED.load(Ordering::SeqCst)
}

pub fn reset() {
    DIAGNOSTIC_OBSERVED.store(false, Ordering::SeqCst);
}
