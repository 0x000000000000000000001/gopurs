// Handwritten FFI for Gopurs.Frontend.MuHost; keep in sync with MuHost.purs.
use purust_core::{Func1, Func2, RawString, Value};
use rustc_hash::FxHashMap;
use serde::{Deserialize, Serialize};
use sha2::{Digest, Sha256};
use std::collections::{BTreeMap, HashMap, HashSet};
use std::io::Write;
use std::path::{Path, PathBuf};
use std::process::{Child, Command};
use std::sync::atomic::{AtomicBool, AtomicUsize, Ordering};
use std::sync::{mpsc, Arc, Condvar, Mutex, OnceLock};
use std::time::{Instant, UNIX_EPOCH};
use unicode_general_category::{get_general_category, GeneralCategory};

pub struct ReadResult {
    pub error: String,
    pub ok: bool,
    pub value: String,
}

pub struct ReadFileItem {
    pub error: String,
    pub ok: bool,
    pub path: String,
    pub value: String,
}

pub struct WriteResult {
    pub error: String,
    pub ok: bool,
}

pub struct WriteOutputItem {
    pub json: String,
    pub modName: String,
}

pub struct WriteFileItem {
    pub content: String,
    pub path: String,
}

pub struct StatItem {
    pub exists: bool,
    pub mtimeNs: String,
    pub path: String,
    pub size: i64,
}

pub struct NumberResult {
    pub ok: bool,
    pub value: f64,
}

pub struct IntResult {
    pub ok: bool,
    pub value: i64,
}

pub struct DagPlan {
    pub depFlat: Vec<i64>,
    pub depOffsets: Vec<i64>,
    pub order: Vec<i64>,
}

pub struct FastSpagoResult {
    pub censorWarnings: Vec<String>,
    pub files: Vec<String>,
    pub goModMatched: bool,
    pub ok: bool,
    pub packageDirs: Vec<String>,
}

fn perf_core_count() -> usize {
    #[cfg(target_os = "macos")]
    {
        unsafe extern "C" {
            fn sysctlbyname(
                name: *const i8,
                oldp: *mut std::ffi::c_void,
                oldlenp: *mut usize,
                newp: *const std::ffi::c_void,
                newlen: usize,
            ) -> i32;
        }
        let mut val: u32 = 0;
        let mut len = std::mem::size_of::<u32>();
        let rc = unsafe {
            sysctlbyname(
                b"hw.perflevel0.physicalcpu\0".as_ptr() as *const i8,
                (&mut val as *mut u32).cast(),
                &mut len,
                std::ptr::null(),
                0,
            )
        };
        if rc == 0 && val > 0 {
            return val as usize;
        }
    }
    std::thread::available_parallelism()
        .map(|p| p.get())
        .unwrap_or(1)
}

struct PoolJob {
    func: *const (dyn Fn(usize) + Sync),
    workers: usize,
    done_lock: *const Mutex<usize>,
    done_cv: *const Condvar,
    panic: *const Mutex<Option<Box<dyn std::any::Any + Send>>>,
}

unsafe impl Send for PoolJob {}

struct PoolState {
    epoch: u64,
    job: Option<PoolJob>,
}

struct MuWorkerPool {
    num_workers: usize,
    dispatch_lock: Mutex<()>,
    state: Arc<(Mutex<PoolState>, Condvar)>,
}

std::thread_local! {
    static IN_MU_POOL: std::cell::Cell<bool> = const { std::cell::Cell::new(false) };
}

static MU_POOL: OnceLock<MuWorkerPool> = OnceLock::new();
static BATCH_IMMORTAL: AtomicBool = AtomicBool::new(false);

pub fn enableBatchMode() {
    let enabled = std::env::var("MU_NO_IMMORTAL").ok().as_deref() != Some("1");
    BATCH_IMMORTAL.store(enabled, Ordering::Relaxed);
}

pub fn releaseProcessArena() {
    if std::env::var_os("PURUST_PHASE_ARENA")
        .map(|v| v != "1")
        .unwrap_or(true)
    {
        perceus_ptr::PhaseArena::exit_process();
    }
}

impl MuWorkerPool {
    fn global() -> &'static Self {
        MU_POOL.get_or_init(|| {
            let num_workers = std::env::var("MU_WORKERS")
                .ok()
                .and_then(|s| s.parse::<usize>().ok())
                .filter(|&n| n >= 1)
                .unwrap_or_else(perf_core_count);
            let state = Arc::new((
                Mutex::new(PoolState { epoch: 0, job: None }),
                Condvar::new(),
            ));
            for wid in 0..num_workers {
                let st = Arc::clone(&state);
                std::thread::Builder::new()
                    .name(format!("gopurs-mu-{wid}"))
                    .stack_size(32 * 1024 * 1024)
                    .spawn(move || {
                        IN_MU_POOL.with(|c| c.set(true));
                        let mut seen_epoch = 0u64;
                        let (lock, cv) = &*st;
                        loop {
                            let job = {
                                let mut g = lock.lock().unwrap();
                                while g.epoch == seen_epoch {
                                    g = cv.wait(g).unwrap();
                                }
                                seen_epoch = g.epoch;
                                match g.job.as_ref() {
                                    Some(j) if wid < j.workers => Some(PoolJob {
                                        func: j.func,
                                        workers: j.workers,
                                        done_lock: j.done_lock,
                                        done_cv: j.done_cv,
                                        panic: j.panic,
                                    }),
                                    _ => None,
                                }
                            };
                            if let Some(j) = job {
                                let res = std::panic::catch_unwind(std::panic::AssertUnwindSafe(
                                    || unsafe { (&*j.func)(wid) },
                                ));
                                if let Err(p) = res {
                                    let mut pg = unsafe { (&*j.panic).lock().unwrap() };
                                    if pg.is_none() {
                                        *pg = Some(p);
                                    }
                                }
                                let mut rem = unsafe { (&*j.done_lock).lock().unwrap() };
                                *rem -= 1;
                                if *rem == 0 {
                                    unsafe { (&*j.done_cv).notify_one() };
                                }
                            }
                        }
                    })
                    .expect("spawn gopurs mu worker");
            }
            MuWorkerPool {
                num_workers,
                dispatch_lock: Mutex::new(()),
                state,
            }
        })
    }

    fn run<F: Fn(usize) + Sync>(&self, workers: usize, f: F) {
        let w = workers.min(self.num_workers);
        if w <= 1 {
            f(0);
            return;
        }
        if IN_MU_POOL.with(|c| c.get()) {
            std::thread::scope(|s| {
                for wid in 0..w {
                    let f_ref = &f;
                    s.spawn(move || f_ref(wid));
                }
            });
            return;
        }
        let _dispatch = self.dispatch_lock.lock().unwrap();
        let f_dyn: &(dyn Fn(usize) + Sync) = &f;
        let f_ptr: *const (dyn Fn(usize) + Sync) = unsafe { std::mem::transmute(f_dyn) };
        let done_lock = Mutex::new(w);
        let done_cv = Condvar::new();
        let panic_slot: Mutex<Option<Box<dyn std::any::Any + Send>>> = Mutex::new(None);
        {
            let (lock, cv) = &*self.state;
            let mut g = lock.lock().unwrap();
            g.job = Some(PoolJob {
                func: f_ptr,
                workers: w,
                done_lock: &done_lock,
                done_cv: &done_cv,
                panic: &panic_slot,
            });
            g.epoch += 1;
            cv.notify_all();
        }
        {
            let mut rem = done_lock.lock().unwrap();
            while *rem > 0 {
                rem = done_cv.wait(rem).unwrap();
            }
        }
        {
            let (lock, _) = &*self.state;
            lock.lock().unwrap().job = None;
        }
        if let Some(p) = panic_slot.into_inner().unwrap() {
            std::panic::resume_unwind(p);
        }
    }
}

fn parallel_for<F: Fn(usize) + Sync>(n: usize, seq_threshold: usize, f: F) {
    if n == 0 {
        return;
    }
    if n <= seq_threshold {
        for i in 0..n {
            f(i);
        }
        return;
    }
    let pool = MuWorkerPool::global();
    let workers = pool.num_workers.min(8).min(n);
    let next = AtomicUsize::new(0);
    pool.run(workers, |_wid| loop {
        let i = next.fetch_add(1, Ordering::Relaxed);
        if i >= n {
            return;
        }
        f(i);
    });
}

pub fn readTextFile(path: &str) -> ReadResult {
    match std::fs::read_to_string(path) {
        Ok(value) => ReadResult { ok: true, value, error: String::new() },
        Err(e) => ReadResult { ok: false, value: String::new(), error: e.to_string() },
    }
}

pub fn lookupEnvImpl(key: &str) -> ReadResult {
    match std::env::var(key) {
        Ok(value) => ReadResult { ok: true, value, error: String::new() },
        Err(_) => ReadResult { ok: false, value: String::new(), error: String::new() },
    }
}

pub fn readTextFilesPar(paths: &[String]) -> Vec<ReadFileItem> {
    let n = paths.len();
    if n == 0 {
        return Vec::new();
    }
    let out: Vec<Mutex<Option<ReadFileItem>>> = (0..n).map(|_| Mutex::new(None)).collect();
    parallel_for(n, 4, |i| {
        let p = &paths[i];
        let item = match std::fs::read_to_string(p) {
            Ok(value) => ReadFileItem { path: p.clone(), ok: true, value, error: String::new() },
            Err(e) => ReadFileItem { path: p.clone(), ok: false, value: String::new(), error: e.to_string() },
        };
        *out[i].lock().unwrap() = Some(item);
    });
    out.into_iter().map(|s| s.into_inner().unwrap().unwrap()).collect()
}

pub fn writeTextFile(path: &str, content: &str) -> WriteResult {
    match std::fs::write(path, content) {
        Ok(()) => WriteResult { ok: true, error: String::new() },
        Err(e) => WriteResult { ok: false, error: e.to_string() },
    }
}

fn is_coarse_racily_clean(mtime_ns: i64, ctime_ns: i64, now_ns: i128) -> bool {
    if mtime_ns % 1_000_000 != 0 || ctime_ns % 1_000_000 != 0 {
        return false;
    }
    let cutoff = now_ns - 2_000_000_000i128;
    (ctime_ns as i128) > cutoff || (mtime_ns as i128) > cutoff
}

fn stat_file_token(path: &str, info: &std::fs::Metadata) -> String {
    let hash_content = || -> String {
        match std::fs::read(path) {
            Ok(bytes) => format!("sha256:{}", hex::encode(Sha256::digest(&bytes))),
            Err(_) => String::new(),
        }
    };
    if std::env::var("GOPURS_DISABLE_STAT_CACHE").ok().as_deref() == Some("1") {
        return hash_content();
    }
    #[cfg(unix)]
    {
        use std::os::unix::fs::MetadataExt;
        let mtime_ns = info.mtime().saturating_mul(1_000_000_000).saturating_add(info.mtime_nsec());
        let ctime_ns = info.ctime().saturating_mul(1_000_000_000).saturating_add(info.ctime_nsec());
        // Guard against coarse-granularity filesystems (ms/s ticks) within a 2s window
        // where either ctime or mtime is recent enough that an in-place rewrite
        // (including one preserving an older mtime) could keep timestamps unchanged.
        if let Ok(dur) = std::time::SystemTime::now().duration_since(UNIX_EPOCH) {
            if is_coarse_racily_clean(mtime_ns, ctime_ns, dur.as_nanos() as i128) {
                return hash_content();
            }
        }
        format!("{}:{}:{}:{}", mtime_ns, ctime_ns, info.ino(), info.dev())
    }
    #[cfg(not(unix))]
    {
        hash_content()
    }
}

pub fn statFilesPar(paths: &[String]) -> Vec<StatItem> {
    let n = paths.len();
    if n == 0 {
        return Vec::new();
    }
    let out: Vec<Mutex<Option<StatItem>>> = (0..n).map(|_| Mutex::new(None)).collect();
    parallel_for(n, 8, |i| {
        let p = &paths[i];
        let item = match std::fs::metadata(p) {
            Ok(info) => StatItem {
                path: p.clone(),
                exists: true,
                mtimeNs: stat_file_token(p, &info),
                size: info.len() as i64,
            },
            Err(_) => StatItem {
                path: p.clone(),
                exists: false,
                mtimeNs: String::new(),
                size: 0,
            },
        };
        *out[i].lock().unwrap() = Some(item);
    });
    out.into_iter().map(|s| s.into_inner().unwrap().unwrap()).collect()
}

pub fn writeFilesPar(items: &[WriteFileItem]) -> WriteResult {
    let n = items.len();
    if n == 0 {
        return WriteResult { ok: true, error: String::new() };
    }
    let mut dirs = HashSet::new();
    for it in items {
        if let Some(d) = Path::new(&it.path).parent() {
            if dirs.insert(d.to_path_buf()) {
                if let Err(e) = std::fs::create_dir_all(d) {
                    return WriteResult {
                        ok: false,
                        error: format!("mu: failed to create {}: {e}", d.display()),
                    };
                }
            }
        }
    }
    let errs: Vec<Mutex<Option<String>>> = (0..n).map(|_| Mutex::new(None)).collect();
    parallel_for(n, 4, |i| {
        let it = &items[i];
        if let Err(e) = std::fs::write(&it.path, &it.content) {
            *errs[i].lock().unwrap() = Some(format!("mu: failed to write {}: {e}", it.path));
        }
    });
    for e in errs {
        if let Some(msg) = e.into_inner().unwrap() {
            return WriteResult { ok: false, error: msg };
        }
    }
    WriteResult { ok: true, error: String::new() }
}

pub fn writeOutputsPar(
    output_dir: &str,
    compact_stderr: bool,
    items: &[WriteOutputItem],
) -> WriteResult {
    let n = items.len();
    if n == 0 {
        return WriteResult { ok: true, error: String::new() };
    }
    if let Err(e) = std::fs::create_dir_all(output_dir) {
        return WriteResult {
            ok: false,
            error: format!("mu: failed to create {output_dir}: {e}"),
        };
    }
    let errs: Vec<Mutex<Option<String>>> = (0..n).map(|_| Mutex::new(None)).collect();
    parallel_for(n, 1, |i| {
        let it = &items[i];
        let mod_dir = format!("{output_dir}/{}", it.modName);
        if let Err(e) = std::fs::create_dir_all(&mod_dir) {
            *errs[i].lock().unwrap() = Some(format!("mu: failed to create {mod_dir}: {e}"));
            return;
        }
        let out_path = format!("{mod_dir}/corefn.json");
        if let Err(e) = std::fs::write(&out_path, &it.json) {
            *errs[i].lock().unwrap() = Some(format!("mu: failed to write {out_path}: {e}"));
        }
    });
    for e in errs {
        if let Some(msg) = e.into_inner().unwrap() {
            return WriteResult { ok: false, error: msg };
        }
    }
    let names: Vec<String> = items.iter().map(|it| it.modName.clone()).collect();
    printCompiledSummary(output_dir, compact_stderr, &names);
    WriteResult { ok: true, error: String::new() }
}

pub fn mkdirAll(path: &str) -> WriteResult {
    match std::fs::create_dir_all(path) {
        Ok(()) => WriteResult { ok: true, error: String::new() },
        Err(e) => WriteResult { ok: false, error: e.to_string() },
    }
}

pub fn fileExists(path: &str) -> bool {
    std::fs::metadata(path).is_ok()
}

pub fn hasCorefnOutput(output_dir: &str) -> bool {
    if Path::new(output_dir).join(".mu-cache").exists() {
        return false;
    }
    let Ok(rd) = std::fs::read_dir(output_dir) else { return false; };
    for ent in rd.filter_map(Result::ok) {
        if !ent.file_type().map(|t| t.is_dir()).unwrap_or(false) {
            continue;
        }
        let name = ent.file_name();
        let name_s = name.to_string_lossy();
        if name_s.starts_with('.')
            || name_s == "gopurs_runtime"
            || name_s == "purescript"
            || name_s == "main"
        {
            continue;
        }
        let p = ent.path().join("corefn.json");
        if let Ok(data) = std::fs::read(&p) {
            if let Ok(v) = serde_json::from_slice::<serde_json::Value>(&data) {
                if v.get("dataDecls").is_some_and(|x| x.is_array())
                    || v.get("classDecls").is_some_and(|x| x.is_array())
                    || v.get("typeTable").is_some_and(|x| x.is_array())
                {
                    return true;
                }
            }
        }
    }
    false
}

#[derive(Deserialize)]
struct GoDepsManifest {
    schema: i64,
    require: Option<HashMap<String, String>>,
}

fn parse_go_mod_requires(content: &str) -> HashMap<String, String> {
    let mut reqs = HashMap::new();
    let mut in_block = false;
    for raw_line in content.split('\n') {
        let mut line = raw_line.trim();
        if let Some(idx) = line.find("//") {
            line = line[..idx].trim();
        }
        if line.is_empty() {
            continue;
        }
        if in_block {
            if line == ")" {
                in_block = false;
                continue;
            }
            let fields: Vec<&str> = line.split_whitespace().collect();
            if fields.len() >= 2 {
                reqs.insert(fields[0].to_owned(), fields[1].to_owned());
            }
            continue;
        }
        if line.starts_with("require (") || line == "require(" {
            in_block = true;
            continue;
        }
        if let Some(rest) = line.strip_prefix("require ") {
            let fields: Vec<&str> = rest.split_whitespace().collect();
            if fields.len() >= 2 {
                reqs.insert(fields[0].to_owned(), fields[1].to_owned());
            }
        }
    }
    reqs
}

pub fn ensureGoDependencies(
    output_dir: &str,
    pkg_dirs: &[String],
    reachable_purs_paths: &[String],
) -> WriteResult {
    let mut reqs: BTreeMap<String, (String, String)> = BTreeMap::new();
    let mut seen_dir: HashSet<PathBuf> = HashSet::with_capacity(pkg_dirs.len());
    let mut load_manifest_from_dir = |raw_dir: &Path| -> Result<bool, WriteResult> {
        let clean = std::fs::canonicalize(raw_dir).unwrap_or_else(|_| raw_dir.to_path_buf());
        if !seen_dir.insert(clean.clone()) {
            return Ok(false);
        }
        let manifest_path = clean.join("go-dependencies.json");
        let Ok(data) = std::fs::read(&manifest_path) else { return Ok(false); };
        let manifest_str = manifest_path.to_string_lossy().into_owned();
        let m: GoDepsManifest = match serde_json::from_slice(&data) {
            Ok(v) => v,
            Err(e) => {
                return Err(WriteResult {
                    ok: false,
                    error: format!("invalid go-dependencies.json {manifest_str}: {e}"),
                });
            }
        };
        let Some(req_map) = m.require else {
            return Err(WriteResult {
                ok: false,
                error: format!("invalid go-dependencies.json schema: {manifest_str}"),
            });
        };
        if m.schema != 1 {
            return Err(WriteResult {
                ok: false,
                error: format!("invalid go-dependencies.json schema: {manifest_str}"),
            });
        }
        for (mod_name, ver) in req_map {
            if let Some((prev_ver, prev_src)) = reqs.get(&mod_name) {
                if prev_ver != &ver {
                    return Err(WriteResult {
                        ok: false,
                        error: format!(
                            "conflicting Go dependency {mod_name}: {prev_ver} ({prev_src}) vs {ver} ({manifest_str})"
                        ),
                    });
                }
            } else {
                reqs.insert(mod_name, (ver, manifest_str.clone()));
            }
        }
        Ok(true)
    };
    for raw_dir in pkg_dirs {
        let dir = if raw_dir.is_empty() { "." } else { raw_dir.as_str() };
        if let Err(err_res) = load_manifest_from_dir(Path::new(dir)) {
            return err_res;
        }
    }
    if !reachable_purs_paths.is_empty() {
        let mut seen_ancestor: HashSet<PathBuf> = HashSet::new();
        for p in reachable_purs_paths {
            let Some(stem) = p.strip_suffix(".purs") else { continue; };
            let go_path = PathBuf::from(format!("{stem}.go"));
            if !go_path.exists() {
                continue;
            }
            let resolved = std::fs::canonicalize(&go_path).unwrap_or(go_path);
            let Some(mut dir) = resolved.parent().map(Path::to_path_buf) else { continue; };
            for _ in 0..8 {
                if !seen_ancestor.insert(dir.clone()) {
                    break;
                }
                match load_manifest_from_dir(&dir) {
                    Ok(true) => break,
                    Ok(false) => {}
                    Err(err_res) => return err_res,
                }
                if dir.join("spago.yaml").exists()
                    || dir.join("go.mod").exists()
                    || dir.join(".git").exists()
                {
                    break;
                }
                let Some(parent) = dir.parent() else { break; };
                if parent == dir {
                    break;
                }
                dir = parent.to_path_buf();
            }
        }
    }
    if reqs.is_empty() {
        return WriteResult { ok: true, error: String::new() };
    }

    let mod_path = Path::new(output_dir).join("go.mod");
    let sum_path = Path::new(output_dir).join("go.sum");
    let orig_mod = std::fs::read(&mod_path).ok();
    let orig_sum = std::fs::read(&sum_path).ok();
    let existing = orig_mod
        .as_ref()
        .map(|b| parse_go_mod_requires(&String::from_utf8_lossy(b)))
        .unwrap_or_default();

    let mut missing_mods: Vec<String> = Vec::new();
    for (mod_name, (ver, src_path)) in &reqs {
        if let Some(cur_ver) = existing.get(mod_name) {
            if cur_ver != ver {
                return WriteResult {
                    ok: false,
                    error: format!(
                        "Go dependency {mod_name}: output/go.mod pins {cur_ver}, but {src_path} requires {ver}"
                    ),
                };
            }
        } else {
            missing_mods.push(mod_name.clone());
        }
    }
    if missing_mods.is_empty() && orig_mod.is_some() {
        return WriteResult { ok: true, error: String::new() };
    }

    if !missing_mods.is_empty() && !reachable_purs_paths.is_empty() {
        let mut needed: HashSet<String> = HashSet::with_capacity(missing_mods.len());
        for p in reachable_purs_paths {
            let Some(stem) = p.strip_suffix(".purs") else { continue; };
            let go_path = format!("{stem}.go");
            let Ok(text) = std::fs::read_to_string(&go_path) else { continue; };
            for mod_name in &missing_mods {
                if !needed.contains(mod_name) && text.contains(&format!("\"{mod_name}")) {
                    needed.insert(mod_name.clone());
                }
            }
            if needed.len() == missing_mods.len() {
                break;
            }
        }
        missing_mods.retain(|m| needed.contains(m));
    }

    let missing: Vec<String> = missing_mods
        .iter()
        .map(|m| format!("{m}@{}", reqs[m].0))
        .collect();
    if missing.is_empty() {
        if orig_mod.is_none() {
            if let Err(e) = std::fs::create_dir_all(output_dir) {
                return WriteResult { ok: false, error: format!("failed to create {output_dir}: {e}") };
            }
            if let Err(e) = std::fs::write(&mod_path, "module gopurs/output\n\ngo 1.24.0\n") {
                return WriteResult { ok: false, error: format!("failed to write {}: {e}", mod_path.display()) };
            }
        }
        return WriteResult { ok: true, error: String::new() };
    }

    if let Err(e) = std::fs::create_dir_all(output_dir) {
        return WriteResult { ok: false, error: format!("failed to create {output_dir}: {e}") };
    }
    let rollback = || {
        match &orig_mod {
            None => { let _ = std::fs::remove_file(&mod_path); }
            Some(b) => { let _ = std::fs::write(&mod_path, b); }
        }
        match &orig_sum {
            None => { let _ = std::fs::remove_file(&sum_path); }
            Some(b) => { let _ = std::fs::write(&sum_path, b); }
        }
    };
    if orig_mod.is_none() {
        if let Err(e) = std::fs::write(&mod_path, "module gopurs/output\n\ngo 1.24.0\n") {
            return WriteResult { ok: false, error: format!("failed to write {}: {e}", mod_path.display()) };
        }
    }
    let mut cmd = Command::new("go");
    cmd.arg("get").args(&missing).current_dir(output_dir);
    cmd.env("GOWORK", "off").env("GOTOOLCHAIN", "local").env("GOFLAGS", "");
    match cmd.output() {
        Ok(out) if out.status.success() => WriteResult { ok: true, error: String::new() },
        Ok(out) => {
            rollback();
            let mut combined = String::from_utf8_lossy(&out.stdout).into_owned();
            combined.push_str(&String::from_utf8_lossy(&out.stderr));
            WriteResult {
                ok: false,
                error: format!("go get {} failed: {}\n{}", missing.join(" "), out.status, combined.trim()),
            }
        }
        Err(e) => {
            rollback();
            WriteResult {
                ok: false,
                error: format!("go get {} failed: {e}", missing.join(" ")),
            }
        }
    }
}

pub fn printLine(message: &str) {
    println!("{message}");
}

pub fn printErrLine(message: &str) {
    eprintln!("{message}");
}

pub fn printCompiledSummary(output_dir: &str, compact_stderr: bool, mod_names: &[String]) {
    let n = mod_names.len();
    if n == 0 {
        return;
    }
    if compact_stderr {
        let mut out = std::io::BufWriter::new(std::io::stderr().lock());
        for (i, m) in mod_names.iter().enumerate() {
            let _ = writeln!(out, "[{} of {}] Compiling {}", i + 1, n, m);
        }
        let _ = out.flush();
    } else {
        let mut out = std::io::BufWriter::new(std::io::stdout().lock());
        for m in mod_names {
            let _ = writeln!(out, "mu: compiled {} -> {}/{}/corefn.json", m, output_dir, m);
        }
        let _ = out.flush();
    }
}

struct PackCache {
    abs_path: PathBuf,
    mtime_ns: u128,
    file_len: u64,
    bytes: Vec<u8>,
    index: Option<FxHashMap<String, (usize, usize)>>,
}

static PACK_CACHE: Mutex<PackCache> = Mutex::new(PackCache {
    abs_path: PathBuf::new(),
    mtime_ns: 0,
    file_len: 0,
    bytes: Vec::new(),
    index: None,
});

fn pack_resolve_abs(p: &str) -> PathBuf {
    let path = Path::new(p);
    if path.is_absolute() {
        path.to_path_buf()
    } else if let Ok(cwd) = std::env::current_dir() {
        cwd.join(path)
    } else {
        path.to_path_buf()
    }
}

fn pack_stat_token(p: &Path) -> Option<(u128, u64)> {
    let meta = std::fs::metadata(p).ok()?;
    let mt = meta
        .modified()
        .ok()
        .and_then(|t| t.duration_since(UNIX_EPOCH).ok())
        .map(|d| d.as_nanos())
        .unwrap_or(0);
    Some((mt, meta.len()))
}

fn pack_invalidate(c: &mut PackCache) {
    c.abs_path.clear();
    c.mtime_ns = 0;
    c.file_len = 0;
    c.bytes.clear();
    c.index = None;
}

fn pack_load_locked(c: &mut PackCache, pack_path: &str) {
    let abs = pack_resolve_abs(pack_path);
    let Some((mt, len)) = pack_stat_token(&abs) else {
        c.abs_path = abs;
        c.mtime_ns = 0;
        c.file_len = 0;
        c.bytes.clear();
        c.index = Some(FxHashMap::default());
        return;
    };
    if c.abs_path == abs && c.mtime_ns == mt && c.file_len == len && c.index.is_some() {
        return;
    }
    let Ok(data) = std::fs::read(&abs) else {
        c.abs_path = abs;
        c.mtime_ns = 0;
        c.file_len = 0;
        c.bytes.clear();
        c.index = Some(FxHashMap::default());
        return;
    };
    let mut idx = FxHashMap::with_capacity_and_hasher(512, Default::default());
    let mut pos = 0usize;
    let n = data.len();
    while pos + 8 <= n {
        let k_len = u32::from_be_bytes(data[pos..pos + 4].try_into().unwrap()) as usize;
        let v_len = u32::from_be_bytes(data[pos + 4..pos + 8].try_into().unwrap()) as usize;
        pos += 8;
        let rem = n - pos;
        if k_len > rem || v_len > rem - k_len {
            break;
        }
        let k_end = pos + k_len;
        let v_end = k_end + v_len;
        let key = String::from_utf8_lossy(&data[pos..k_end]).into_owned();
        idx.insert(key, (k_end, v_end));
        pos = v_end;
    }
    c.abs_path = abs;
    c.mtime_ns = mt;
    c.file_len = len;
    c.bytes = data;
    c.index = Some(idx);
}

fn push_frame(buf: &mut Vec<u8>, k_prefix: &str, k_suffix: &str, val: &str) {
    let k_len = (k_prefix.len() + k_suffix.len()) as u32;
    let v_len = val.len() as u32;
    buf.extend_from_slice(&k_len.to_be_bytes());
    buf.extend_from_slice(&v_len.to_be_bytes());
    buf.extend_from_slice(k_prefix.as_bytes());
    buf.extend_from_slice(k_suffix.as_bytes());
    buf.extend_from_slice(val.as_bytes());
}

pub fn packExistingKeys(pack_path: &str) -> Vec<String> {
    let mut c = PACK_CACHE.lock().unwrap();
    pack_load_locked(&mut c, pack_path);
    c.index.as_ref().unwrap().keys().cloned().collect()
}

pub fn readPackEntries(pack_path: &str, keys: &[String]) -> Vec<ReadFileItem> {
    let mut c = PACK_CACHE.lock().unwrap();
    pack_load_locked(&mut c, pack_path);
    let idx = c.index.as_ref().unwrap();
    keys.iter()
        .map(|k| match idx.get(k) {
            Some(&(s, e)) => ReadFileItem {
                path: k.clone(),
                ok: true,
                value: String::from_utf8_lossy(&c.bytes[s..e]).into_owned(),
                error: String::new(),
            },
            None => ReadFileItem {
                path: k.clone(),
                ok: false,
                value: String::new(),
                error: format!("missing pack entry: {k}"),
            },
        })
        .collect()
}

pub fn writePackEntries(pack_path: &str, reset: bool, items: &[WriteFileItem]) -> WriteResult {
    let mut c = PACK_CACHE.lock().unwrap();
    pack_invalidate(&mut c);
    if items.is_empty() && !reset {
        return WriteResult { ok: true, error: String::new() };
    }
    if let Some(d) = Path::new(pack_path).parent() {
        if let Err(e) = std::fs::create_dir_all(d) {
            return WriteResult {
                ok: false,
                error: format!("mu: failed to create {}: {e}", d.display()),
            };
        }
    }
    let total: usize = items.iter().map(|it| 8 + it.path.len() + it.content.len()).sum();
    let mut buf = Vec::with_capacity(total);
    for it in items {
        push_frame(&mut buf, &it.path, "", &it.content);
    }
    if reset {
        return match std::fs::write(pack_path, &buf) {
            Ok(()) => WriteResult { ok: true, error: String::new() },
            Err(e) => WriteResult { ok: false, error: format!("mu: failed to write {pack_path}: {e}") },
        };
    }
    let res = std::fs::OpenOptions::new()
        .create(true)
        .append(true)
        .open(pack_path)
        .and_then(|mut f| f.write_all(&buf));
    match res {
        Ok(()) => WriteResult { ok: true, error: String::new() },
        Err(e) => WriteResult { ok: false, error: format!("mu: failed to append {pack_path}: {e}") },
    }
}

pub fn writeColdCache(
    pack_path: &str,
    manifest_path: &str,
    mod_keys: &[String],
    iface_strs: &[String],
    insts_strs: &[String],
    manifest_entries: &[String],
) -> WriteResult {
    let n = mod_keys.len();
    if iface_strs.len() != n || insts_strs.len() != n {
        return WriteResult { ok: false, error: "mu: WriteColdCache length mismatch".to_owned() };
    }
    if let Some(d) = Path::new(pack_path).parent() {
        if let Err(e) = std::fs::create_dir_all(d) {
            return WriteResult { ok: false, error: format!("mu: failed to create {}: {e}", d.display()) };
        }
    }
    if let Some(d) = Path::new(manifest_path).parent() {
        if let Err(e) = std::fs::create_dir_all(d) {
            return WriteResult { ok: false, error: format!("mu: failed to create {}: {e}", d.display()) };
        }
    }
    let mut pack_err = String::new();
    let mut man_err = String::new();
    std::thread::scope(|s| {
        let pe = &mut pack_err;
        let me = &mut man_err;
        s.spawn(move || {
            let mut total = 0usize;
            for i in 0..n {
                let k_len = mod_keys[i].len() + 6;
                total += 8 + k_len + iface_strs[i].len();
                if !insts_strs[i].is_empty() {
                    total += 8 + k_len + insts_strs[i].len();
                }
            }
            let mut buf = Vec::with_capacity(total);
            for i in 0..n {
                push_frame(&mut buf, &mod_keys[i], ".iface", &iface_strs[i]);
                if !insts_strs[i].is_empty() {
                    push_frame(&mut buf, &mod_keys[i], ".insts", &insts_strs[i]);
                }
            }
            let mut c = PACK_CACHE.lock().unwrap();
            pack_invalidate(&mut c);
            if let Err(e) = std::fs::write(pack_path, &buf) {
                *pe = format!("mu: failed to write {pack_path}: {e}");
            }
        });
        s.spawn(move || {
            let mut sb = String::with_capacity(32 + manifest_entries.len() * 256);
            sb.push_str("mu-externs-v3\n");
            sb.push_str(&manifest_entries.len().to_string());
            for e in manifest_entries {
                sb.push('\n');
                sb.push_str(e);
            }
            if let Err(e) = std::fs::write(manifest_path, &sb) {
                *me = format!("mu: failed to write {manifest_path}: {e}");
            }
        });
    });
    if !pack_err.is_empty() {
        return WriteResult { ok: false, error: pack_err };
    }
    if !man_err.is_empty() {
        return WriteResult { ok: false, error: man_err };
    }
    WriteResult { ok: true, error: String::new() }
}

struct AsyncWriter {
    tx: Option<mpsc::SyncSender<(String, String)>>,
    handles: Vec<std::thread::JoinHandle<()>>,
    err: Arc<Mutex<Option<String>>>,
}

static ASYNC_WRITER: Mutex<Option<(String, AsyncWriter)>> = Mutex::new(None);

fn write_output_sync(output_dir: &str, mod_name: &str, json_str: &str) -> String {
    let mod_dir = format!("{output_dir}/{mod_name}");
    if let Err(e) = std::fs::create_dir(&mod_dir) {
        if e.kind() != std::io::ErrorKind::AlreadyExists {
            if let Err(e2) = std::fs::create_dir_all(&mod_dir) {
                return format!("mu: failed to create {mod_dir}: {e2}");
            }
        }
    }
    let out_path = format!("{mod_dir}/corefn.json");
    match std::fs::write(&out_path, json_str) {
        Ok(()) => String::new(),
        Err(e) => format!("mu: failed to write {out_path}: {e}"),
    }
}

fn close_writer(mut w: AsyncWriter) -> Option<String> {
    drop(w.tx.take());
    for h in w.handles.drain(..) {
        let _ = h.join();
    }
    w.err.lock().unwrap().clone()
}

pub fn startAsyncOutputWriter(output_dir: &str) -> i64 {
    if let Some((_, prev)) = ASYNC_WRITER.lock().unwrap().take() {
        let _ = close_writer(prev);
    }
    let err_slot = Arc::new(Mutex::new(None));
    if let Err(e) = std::fs::create_dir_all(output_dir) {
        *err_slot.lock().unwrap() = Some(format!("mu: failed to create {output_dir}: {e}"));
    }
    let (tx, rx) = mpsc::sync_channel::<(String, String)>(256);
    let rx = Arc::new(Mutex::new(rx));
    let mut handles = Vec::with_capacity(8);
    for _ in 0..8 {
        let rx_c = rx.clone();
        let dir_c = output_dir.to_owned();
        let err_c = err_slot.clone();
        handles.push(std::thread::spawn(move || loop {
            let job = { rx_c.lock().unwrap().recv() };
            let Ok((m, j)) = job else { return; };
            let e = write_output_sync(&dir_c, &m, &j);
            if !e.is_empty() {
                let mut g = err_c.lock().unwrap();
                if g.is_none() {
                    *g = Some(e);
                }
            }
        }));
    }
    *ASYNC_WRITER.lock().unwrap() = Some((
        output_dir.to_owned(),
        AsyncWriter { tx: Some(tx), handles, err: err_slot },
    ));
    1
}

pub fn enqueueOutputFile(_h: i64, mod_name: &str, json_str: &str) -> String {
    let tx_and_dir = {
        let g = ASYNC_WRITER.lock().unwrap();
        g.as_ref().map(|(d, w)| (d.clone(), w.tx.clone()))
    };
    if let Some((dir, Some(tx))) = tx_and_dir {
        if tx.send((mod_name.to_owned(), json_str.to_owned())).is_ok() {
            return String::new();
        }
        return write_output_sync(&dir, mod_name, json_str);
    }
    String::new()
}

pub fn flushAsyncOutputWriter(_x: Value) -> WriteResult {
    let prev = ASYNC_WRITER.lock().unwrap().take();
    if let Some((_, w)) = prev {
        if let Some(err) = close_writer(w) {
            return WriteResult { ok: false, error: err };
        }
    }
    WriteResult { ok: true, error: String::new() }
}

pub fn sha256Hex(s: &str) -> String {
    hex::encode(Sha256::digest(s.as_bytes()))
}

fn match_wildcard(pat: &str, text: &str) -> bool {
    glob::Pattern::new(pat)
        .map(|p| p.matches(text))
        .unwrap_or(false)
}

fn expand_double_star(pat: &str, idx: usize, add: &mut impl FnMut(String)) {
    let raw_prefix = &pat[..idx];
    let prefix = raw_prefix.trim_end_matches('/');
    let prefix = if prefix.is_empty() {
        if raw_prefix.starts_with('/') { "/" } else { "." }
    } else {
        prefix
    };
    let suffix = pat[idx + 2..].trim_start_matches('/');
    let has_slash = suffix.contains('/');
    let Ok(real_root) = std::fs::canonicalize(prefix) else { return; };
    let mut visited = HashSet::new();
    visited.insert(real_root);
    let mut matched = Vec::new();
    fn walk(
        root: &Path,
        dir: &Path,
        suffix: &str,
        has_slash: bool,
        visited: &mut HashSet<PathBuf>,
        matched: &mut Vec<String>,
    ) {
        let Ok(rd) = std::fs::read_dir(dir) else { return; };
        for ent in rd.filter_map(Result::ok) {
            let full = ent.path();
            let Ok(ft) = ent.file_type() else { continue; };
            if ft.is_dir() {
                walk(root, &full, suffix, has_slash, visited, matched);
                continue;
            }
            if ft.is_symlink() {
                let Ok(meta) = std::fs::metadata(&full) else { continue; };
                if meta.is_dir() {
                    if let Ok(real_dir) = std::fs::canonicalize(&full) {
                        if visited.insert(real_dir) {
                            walk(root, &full, suffix, has_slash, visited, matched);
                        }
                    }
                    continue;
                }
                if !meta.is_file() {
                    continue;
                }
            }
            let rel = full.strip_prefix(root).unwrap_or(&full);
            let rel_s = rel.to_string_lossy().replace('\\', "/");
            let base = ent.file_name().to_string_lossy().into_owned();
            let ok = if suffix.is_empty() {
                true
            } else if !has_slash {
                match_wildcard(suffix, &base)
            } else if match_wildcard(suffix, &rel_s) {
                true
            } else {
                rel_s.match_indices('/').any(|(i, _)| match_wildcard(suffix, &rel_s[i + 1..]))
            };
            if ok {
                matched.push(full.to_string_lossy().into_owned());
            }
        }
    }
    walk(Path::new(prefix), Path::new(prefix), suffix, has_slash, &mut visited, &mut matched);
    matched.sort();
    for m in matched {
        add(m);
    }
}

pub fn expandGlobs(patterns: &[String]) -> Vec<String> {
    let mut seen = HashSet::with_capacity(patterns.len() * 4);
    let mut out = Vec::with_capacity(patterns.len() * 4);
    let mut add = |p: String| {
        if seen.insert(p.clone()) {
            out.push(p);
        }
    };
    for pat in patterns {
        if !pat.contains(['*', '?', '[']) {
            add(pat.clone());
            continue;
        }
        if let Some(idx) = pat.find("**") {
            expand_double_star(pat, idx, &mut add);
            continue;
        }
        if let Ok(paths) = glob::glob(pat) {
            let mut ms: Vec<String> = paths
                .filter_map(Result::ok)
                .map(|p| p.to_string_lossy().into_owned())
                .collect();
            ms.sort();
            for m in ms {
                add(m);
            }
        }
    }
    out
}

pub fn parMap(f: Func1<Value, Value>, xs: &[Value]) -> Vec<Value> {
    let n = xs.len();
    if n == 0 {
        return Vec::new();
    }
    if n == 1 {
        return vec![f(xs[0].clone())];
    }
    let pool = MuWorkerPool::global();
    let workers = pool.num_workers.min(n);
    let next = AtomicUsize::new(0);
    let buckets: Vec<Mutex<Vec<(usize, Value)>>> = (0..workers)
        .map(|_| Mutex::new(Vec::with_capacity(n / workers + 8)))
        .collect();
    pool.run(workers, |wid| {
        let mut local = Vec::with_capacity(n / workers + 8);
        loop {
            let i = next.fetch_add(1, Ordering::Relaxed);
            if i >= n {
                break;
            }
            local.push((i, f(xs[i].clone())));
        }
        *buckets[wid].lock().unwrap() = local;
    });
    let mut slots: Vec<Option<Value>> = (0..n).map(|_| None).collect();
    for b in buckets {
        for (i, val) in b.into_inner().unwrap() {
            slots[i] = Some(val);
        }
    }
    slots.into_iter().map(|s| s.unwrap()).collect()
}

fn alloc_reverse_csr(rev_count: &[i32]) -> (Vec<i32>, Vec<i32>, Vec<i32>) {
    let n = rev_count.len();
    let mut rev_offs = vec![0i32; n + 1];
    for i in 0..n {
        rev_offs[i + 1] = rev_offs[i] + rev_count[i];
    }
    let rev_flat = vec![0i32; rev_offs[n] as usize];
    let cursor = rev_offs[..n].to_vec();
    (rev_offs, rev_flat, cursor)
}

fn build_reverse_from_64(
    n: usize,
    dep_offsets: &[i64],
    dep_flat: &[i64],
) -> (Vec<i32>, Vec<i32>, Vec<i32>) {
    let mut indegree = vec![0i32; n];
    let mut rev_count = vec![0i32; n];
    for i in 0..n {
        let start = dep_offsets[i] as usize;
        let end = dep_offsets[i + 1] as usize;
        indegree[i] = (end - start) as i32;
        for &d in &dep_flat[start..end] {
            rev_count[d as usize] += 1;
        }
    }
    let (rev_offs, mut rev_flat, mut cursor) = alloc_reverse_csr(&rev_count);
    for i in 0..n {
        let start = dep_offsets[i] as usize;
        let end = dep_offsets[i + 1] as usize;
        for &d in &dep_flat[start..end] {
            let du = d as usize;
            rev_flat[cursor[du] as usize] = i as i32;
            cursor[du] += 1;
        }
    }
    (indegree, rev_offs, rev_flat)
}

fn heap_push<F: Fn(usize, usize) -> bool>(heap: &mut Vec<usize>, node: usize, better: &F) {
    heap.push(node);
    let mut i = heap.len() - 1;
    while i > 0 {
        let p = (i - 1) >> 1;
        if !better(heap[i], heap[p]) {
            break;
        }
        heap.swap(p, i);
        i = p;
    }
}

fn heap_pop<F: Fn(usize, usize) -> bool>(heap: &mut Vec<usize>, better: &F) -> usize {
    let top = heap[0];
    let last = heap.pop().unwrap();
    if !heap.is_empty() {
        heap[0] = last;
        let mut i = 0;
        let sz = heap.len();
        loop {
            let l = 2 * i + 1;
            if l >= sz {
                break;
            }
            let mut best = l;
            let r = l + 1;
            if r < sz && better(heap[r], heap[l]) {
                best = r;
            }
            if !better(heap[best], heap[i]) {
                break;
            }
            heap.swap(i, best);
            i = best;
        }
    }
    top
}

pub fn runDag(
    _jobs: i64,
    dep_offsets: &[i64],
    dep_flat: &[i64],
    priorities: &[i64],
    init_env: Value,
    worker_fn: Func2<Value, i64, Value>,
    commit_fn: Func2<Value, Value, Value>,
    is_err_fn: Func1<Value, bool>,
) -> Vec<Value> {
    let n = priorities.len();
    if n == 0 {
        return Vec::new();
    }
    let (indegree, rev_offs, rev_flat) = build_reverse_from_64(n, dep_offsets, dep_flat);
    let mut cp_weight = vec![0i64; n];
    for i in (0..n).rev() {
        let mut max_w = 0i64;
        for k in rev_offs[i]..rev_offs[i + 1] {
            let w = cp_weight[rev_flat[k as usize] as usize];
            if w > max_w {
                max_w = w;
            }
        }
        cp_weight[i] = priorities[i].max(256) + max_w;
    }
    let higher = |a: usize, b: usize| cp_weight[a] > cp_weight[b];
    let mut ready = Vec::with_capacity(n);
    for i in 0..n {
        if indegree[i] == 0 {
            heap_push(&mut ready, i, &higher);
        }
    }
    let immortal = BATCH_IMMORTAL.load(Ordering::Relaxed);
    if immortal {
        purust_core::freeze_immortal(&init_env);
    }
    struct State {
        ready: Vec<usize>,
        indegree: Vec<i32>,
        shared_env: Value,
        results: Vec<Option<Value>>,
        remaining: usize,
        had_err: bool,
        first_err: Option<Value>,
    }
    let state = Mutex::new(State {
        ready,
        indegree,
        shared_env: init_env,
        results: (0..n).map(|_| None).collect(),
        remaining: n,
        had_err: false,
        first_err: None,
    });
    let cond = Condvar::new();
    let pool = MuWorkerPool::global();
    let workers = pool.num_workers.min(n);

    pool.run(workers, |_wid| {
        let higher_w = |a: usize, b: usize| cp_weight[a] > cp_weight[b];
        loop {
            let (node, snap) = {
                let mut g = state.lock().unwrap();
                while g.ready.is_empty() && g.remaining > 0 && !g.had_err {
                    g = cond.wait(g).unwrap();
                }
                if g.had_err || g.remaining == 0 {
                    return;
                }
                let node = heap_pop(&mut g.ready, &higher_w);
                let snap = g.shared_env.clone();
                (node, snap)
            };
            let res = worker_fn(snap, node as i64);
            let is_err = is_err_fn(res.clone());
            let mut g = state.lock().unwrap();
            if is_err {
                if !g.had_err {
                    g.had_err = true;
                    g.first_err = Some(res);
                }
                cond.notify_all();
                return;
            }
            g.results[node] = Some(res.clone());
            let prev_env = std::mem::replace(&mut g.shared_env, Value::Unit);
            g.shared_env = commit_fn(res, prev_env);
            if immortal {
                purust_core::freeze_immortal(&g.shared_env);
            }
            g.remaining -= 1;
            let mut pushed = 0usize;
            for k in rev_offs[node]..rev_offs[node + 1] {
                let dep = rev_flat[k as usize] as usize;
                g.indegree[dep] -= 1;
                if g.indegree[dep] == 0 {
                    heap_push(&mut g.ready, dep, &higher_w);
                    pushed += 1;
                }
            }
            if g.remaining == 0 || pushed > 1 {
                cond.notify_all();
            } else if pushed == 1 {
                cond.notify_one();
            }
        }
    });

    let st = state.into_inner().unwrap();
    if st.had_err {
        return vec![st.first_err.unwrap()];
    }
    st.results.into_iter().map(|v| v.unwrap()).collect()
}

pub fn buildDagPlan(names: &[String], dep_csvs: &[String]) -> DagPlan {
    let n = names.len();
    if n == 0 {
        return DagPlan { order: Vec::new(), depOffsets: vec![0], depFlat: Vec::new() };
    }
    let mut name_to_idx: FxHashMap<&str, usize> =
        FxHashMap::with_capacity_and_hasher(n, Default::default());
    for (i, name) in names.iter().enumerate() {
        name_to_idx.insert(name.as_str(), i);
    }
    let mut indegree = vec![0i32; n];
    let mut rev_count = vec![0i32; n];
    let mut seen = vec![0i32; n];
    let mut local_deps = Vec::with_capacity(n * 8);
    let mut local_offs = vec![0i32; n + 1];
    for i in 0..n {
        let stamp = (i + 1) as i32;
        seen[i] = stamp;
        for dep_name in dep_csvs[i].split(',') {
            if !dep_name.is_empty() {
                if let Some(&d_idx) = name_to_idx.get(dep_name) {
                    if seen[d_idx] != stamp {
                        seen[d_idx] = stamp;
                        local_deps.push(d_idx as i32);
                        indegree[i] += 1;
                        rev_count[d_idx] += 1;
                    }
                }
            }
        }
        local_offs[i + 1] = local_deps.len() as i32;
    }
    let (rev_offs, mut rev_flat, mut cursor) = alloc_reverse_csr(&rev_count);
    for i in 0..n {
        for k in local_offs[i]..local_offs[i + 1] {
            let d = local_deps[k as usize] as usize;
            rev_flat[cursor[d] as usize] = i as i32;
            cursor[d] += 1;
        }
    }
    let earlier = |a: usize, b: usize| names[a] < names[b];
    let mut ready = Vec::with_capacity(n);
    for i in 0..n {
        if indegree[i] == 0 {
            heap_push(&mut ready, i, &earlier);
        }
    }
    let mut order = Vec::with_capacity(n);
    let mut pos_in_order = vec![0i64; n];
    while !ready.is_empty() {
        let u = heap_pop(&mut ready, &earlier);
        pos_in_order[u] = order.len() as i64;
        order.push(u as i64);
        for k in rev_offs[u]..rev_offs[u + 1] {
            let v = rev_flat[k as usize] as usize;
            indegree[v] -= 1;
            if indegree[v] == 0 {
                heap_push(&mut ready, v, &earlier);
            }
        }
    }
    if order.len() < n {
        return DagPlan { order: vec![-1], depOffsets: vec![0], depFlat: Vec::new() };
    }
    let mut dag_offs = vec![0i64; n + 1];
    let mut dag_flat = Vec::with_capacity(local_deps.len());
    for new_idx in 0..n {
        let orig_idx = order[new_idx] as usize;
        for k in local_offs[orig_idx]..local_offs[orig_idx + 1] {
            dag_flat.push(pos_in_order[local_deps[k as usize] as usize]);
        }
        dag_offs[new_idx + 1] = dag_flat.len() as i64;
    }
    DagPlan { order, depOffsets: dag_offs, depFlat: dag_flat }
}

pub fn computeAncestors(dep_offsets: &[i64], dep_flat: &[i64], seeds: &[i64]) -> Vec<bool> {
    let n = dep_offsets.len().saturating_sub(1);
    if n == 0 {
        return Vec::new();
    }
    let mut visited = vec![false; n];
    let mut stack = Vec::with_capacity(seeds.len() * 2 + 16);
    for &s in seeds {
        if s >= 0 && (s as usize) < n && !visited[s as usize] {
            visited[s as usize] = true;
            stack.push(s as usize);
        }
    }
    while let Some(u) = stack.pop() {
        let start = dep_offsets[u] as usize;
        let end = dep_offsets[u + 1] as usize;
        for &d in &dep_flat[start..end] {
            if d >= 0 && (d as usize) < n && !visited[d as usize] {
                visited[d as usize] = true;
                stack.push(d as usize);
            }
        }
    }
    visited
}

struct PtrMemoInner {
    small: Vec<(usize, Value, Value)>,
    map: Option<FxHashMap<usize, (Value, Value)>>,
}

pub struct NativePtrMemo {
    inner: Mutex<PtrMemoInner>,
}

pub fn newNativePtrMemo(_cap: i64) -> NativePtrMemo {
    NativePtrMemo {
        inner: Mutex::new(PtrMemoInner { small: Vec::with_capacity(4), map: None }),
    }
}

pub fn nativePtrMemoApply(m: &NativePtrMemo, f: Func1<Value, Value>, v: Value) -> Value {
    let Some(id) = v.ptr_identity() else {
        return f(v);
    };
    {
        let st = m.inner.lock().unwrap();
        if let Some(ref mp) = st.map {
            if let Some((_, val)) = mp.get(&id) {
                return val.clone();
            }
        } else {
            for (k, _, val) in &st.small {
                if *k == id {
                    return val.clone();
                }
            }
        }
    }
    let res = f(v.clone());
    let mut st = m.inner.lock().unwrap();
    if let Some(ref mut mp) = st.map {
        mp.insert(id, (v, res.clone()));
        return res;
    }
    for (k, _, val) in &mut st.small {
        if *k == id {
            *val = res.clone();
            return res;
        }
    }
    if st.small.len() < 4 {
        st.small.push((id, v, res.clone()));
        return res;
    }
    let mut mp = FxHashMap::with_capacity_and_hasher(8, Default::default());
    for (k, kv, vv) in st.small.drain(..) {
        mp.insert(k, (kv, vv));
    }
    mp.insert(id, (v, res.clone()));
    st.map = Some(mp);
    res
}

pub struct NativeStrInterner {
    by_str: Mutex<FxHashMap<String, String>>,
}

pub fn newNativeStrInterner(cap_hint: i64) -> NativeStrInterner {
    let cap = (cap_hint.max(16)) as usize;
    NativeStrInterner {
        by_str: Mutex::new(FxHashMap::with_capacity_and_hasher(cap, Default::default())),
    }
}

pub fn nativeStrIntern(m: &NativeStrInterner, s: &str) -> String {
    let mut map = m.by_str.lock().unwrap();
    if let Some(id) = map.get(s) {
        return id.clone();
    }
    let id = format!("#{}", map.len());
    map.insert(s.to_owned(), id.clone());
    id
}

pub fn joinStrings(sep: &str, xs: &[String]) -> String {
    xs.join(sep)
}

pub fn joinInts(sep: &str, xs: &[i64]) -> String {
    if xs.is_empty() {
        return String::new();
    }
    let mut out = String::with_capacity(xs.len() * 4);
    use std::fmt::Write;
    let _ = write!(out, "{}", xs[0]);
    for &x in &xs[1..] {
        out.push_str(sep);
        let _ = write!(out, "{}", x);
    }
    out
}

pub fn escapeJsonString(s: &RawString) -> String {
    let raw = s.as_str();
    let bytes = raw.as_bytes();
    if raw.is_ascii() && !bytes.iter().any(|&c| c < 0x20 || c == b'"' || c == b'\\') {
        return raw.to_owned();
    }
    const HEX: &[u8; 16] = b"0123456789abcdef";
    let units: Vec<u16> = raw.chars().map(purust_core::purust_char_to_code_unit).collect();
    let mut out = String::with_capacity(raw.len() + 8);
    let mut i = 0;
    while i < units.len() {
        let u = units[i];
        match u {
            0x22 => out.push_str("\\\""),
            0x5c => out.push_str("\\\\"),
            0x0a => out.push_str("\\n"),
            0x0d => out.push_str("\\r"),
            0x09 => out.push_str("\\t"),
            0x00..=0x1f => {
                out.push_str("\\u00");
                out.push(HEX[((u >> 4) & 0xf) as usize] as char);
                out.push(HEX[(u & 0xf) as usize] as char);
            }
            0xd800..=0xdbff => {
                if i + 1 < units.len() && (0xdc00..=0xdfff).contains(&units[i + 1]) {
                    let lo = units[i + 1];
                    let cp = 0x10000 + (((u as u32) - 0xd800) << 10) + ((lo as u32) - 0xdc00);
                    if let Some(ch) = char::from_u32(cp) {
                        out.push(ch);
                    }
                    i += 2;
                    continue;
                }
                out.push_str("\\u");
                out.push(HEX[((u >> 12) & 0xf) as usize] as char);
                out.push(HEX[((u >> 8) & 0xf) as usize] as char);
                out.push(HEX[((u >> 4) & 0xf) as usize] as char);
                out.push(HEX[(u & 0xf) as usize] as char);
            }
            0xdc00..=0xdfff => {
                out.push_str("\\u");
                out.push(HEX[((u >> 12) & 0xf) as usize] as char);
                out.push(HEX[((u >> 8) & 0xf) as usize] as char);
                out.push(HEX[((u >> 4) & 0xf) as usize] as char);
                out.push(HEX[(u & 0xf) as usize] as char);
            }
            _ => {
                if let Some(ch) = char::from_u32(u as u32) {
                    out.push(ch);
                }
            }
        }
        i += 1;
    }
    out
}

pub fn escapeLine(s: &str) -> String {
    if !s.bytes().any(|c| matches!(c, b'\\' | b'\n' | b'\r' | b'\t')) {
        return s.to_owned();
    }
    let mut out = String::with_capacity(s.len() + 8);
    for ch in s.chars() {
        match ch {
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            c => out.push(c),
        }
    }
    out
}

pub fn unescapeLine(s: &str) -> String {
    if !s.contains('\\') {
        return s.to_owned();
    }
    let mut out = String::with_capacity(s.len());
    let mut chars = s.chars();
    while let Some(c) = chars.next() {
        if c == '\\' {
            if let Some(n) = chars.next() {
                match n {
                    'n' => out.push('\n'),
                    'r' => out.push('\r'),
                    't' => out.push('\t'),
                    '\\' => out.push('\\'),
                    other => {
                        out.push('\\');
                        out.push(other);
                    }
                }
            } else {
                out.push('\\');
            }
        } else {
            out.push(c);
        }
    }
    out
}

pub fn splitLines(s: &str) -> Vec<String> {
    s.split('\n').map(|p| p.to_owned()).collect()
}

pub fn parseNumberImpl(s: &str) -> NumberResult {
    match s.parse::<f64>() {
        Ok(v) if v.is_finite() => NumberResult { ok: true, value: v },
        _ => NumberResult { ok: false, value: 0.0 },
    }
}

pub fn parseHexIntImpl(s: &str) -> IntResult {
    match i64::from_str_radix(s, 16) {
        Ok(v) => IntResult { ok: true, value: v },
        Err(_) => IntResult { ok: false, value: 0 },
    }
}

pub fn charFromCode(code: i64) -> char {
    purust_core::purust_char_from_code_unit((code & 0xFFFF) as u16)
}

pub struct NativeCodePoints {
    ascii: Option<String>,
    cps: Vec<u32>,
}

pub fn newNativeCodePoints(s: &purust_core::RawString) -> NativeCodePoints {
    let raw = s.as_str();
    if raw.is_ascii() {
        return NativeCodePoints { ascii: Some(raw.to_owned()), cps: Vec::new() };
    }
    let units: Vec<u16> = raw.chars().map(purust_core::purust_char_to_code_unit).collect();
    let mut cps = Vec::with_capacity(units.len());
    let mut i = 0;
    while i < units.len() {
        let u = units[i] as u32;
        if (0xD800..=0xDBFF).contains(&u) && i + 1 < units.len() {
            let lo = units[i + 1] as u32;
            if (0xDC00..=0xDFFF).contains(&lo) {
                cps.push(0x10000 + ((u - 0xD800) << 10) + (lo - 0xDC00));
                i += 2;
                continue;
            }
        }
        cps.push(u);
        i += 1;
    }
    NativeCodePoints { ascii: None, cps }
}

pub fn nativeCodePointsArray(ncp: &NativeCodePoints) -> Vec<i64> {
    if let Some(ref s) = ncp.ascii {
        s.as_bytes().iter().map(|&b| b as i64).collect()
    } else {
        ncp.cps.iter().map(|&c| c as i64).collect()
    }
}

fn encode_cps_to_raw(cps: &[u32]) -> purust_core::RawString {
    let mut out = String::with_capacity(cps.len() * 2);
    for &cp in cps {
        if cp <= 0xFFFF {
            out.push(purust_core::purust_char_from_code_unit(cp as u16));
        } else if let Some(ch) = char::from_u32(cp) {
            let mut buf = [0u16; 2];
            for &mut u in ch.encode_utf16(&mut buf) {
                out.push(purust_core::purust_char_from_code_unit(u));
            }
        }
    }
    purust_core::RawString::from(out)
}

pub fn nativeCodePointsSlice(
    ncp: &NativeCodePoints,
    start: i64,
    end: i64,
) -> purust_core::RawString {
    let n = if let Some(ref s) = ncp.ascii {
        s.len() as i64
    } else {
        ncp.cps.len() as i64
    };
    let st = start.max(0) as usize;
    let en = end.min(n) as usize;
    if st >= en {
        return purust_core::RawString::from(String::new());
    }
    if let Some(ref s) = ncp.ascii {
        purust_core::RawString::from(s[st..en].to_owned())
    } else {
        encode_cps_to_raw(&ncp.cps[st..en])
    }
}

pub fn codePointsToString(cps: &[i64]) -> purust_core::RawString {
    if cps.is_empty() {
        return purust_core::RawString::from(String::new());
    }
    if cps.iter().all(|&cp| (0..0x80).contains(&cp)) {
        let bytes: Vec<u8> = cps.iter().map(|&cp| cp as u8).collect();
        return purust_core::RawString::from(unsafe { String::from_utf8_unchecked(bytes) });
    }
    let u32s: Vec<u32> = cps.iter().map(|&cp| cp.max(0) as u32).collect();
    encode_cps_to_raw(&u32s)
}

pub fn isUnicodeLower(cp: i64) -> bool {
    let Some(ch) = char::from_u32(cp as u32) else { return false; };
    matches!(
        get_general_category(ch),
        GeneralCategory::LowercaseLetter
            | GeneralCategory::ModifierLetter
            | GeneralCategory::OtherLetter
    )
}

pub fn isUnicodeUpper(cp: i64) -> bool {
    let Some(ch) = char::from_u32(cp as u32) else { return false; };
    matches!(
        get_general_category(ch),
        GeneralCategory::UppercaseLetter | GeneralCategory::TitlecaseLetter
    )
}

pub fn isUnicodeOp(cp: i64) -> bool {
    let Some(ch) = char::from_u32(cp as u32) else { return false; };
    matches!(
        get_general_category(ch),
        GeneralCategory::MathSymbol
            | GeneralCategory::CurrencySymbol
            | GeneralCategory::ModifierSymbol
            | GeneralCategory::OtherSymbol
            | GeneralCategory::ConnectorPunctuation
            | GeneralCategory::DashPunctuation
            | GeneralCategory::OpenPunctuation
            | GeneralCategory::ClosePunctuation
            | GeneralCategory::InitialPunctuation
            | GeneralCategory::FinalPunctuation
            | GeneralCategory::OtherPunctuation
    )
}

// --- Go build / prewarm / fast spago scope helpers ---

const RUNTIME_CORE_STD_PKGS: &[&str] = &[
    "bytes", "context", "encoding/binary", "fmt", "io", "math", "math/bits",
    "os", "reflect", "runtime", "slices", "sort", "strconv",
    "strings", "sync", "sync/atomic", "time", "unicode/utf8",
];

static GO_PREWARM: OnceLock<Mutex<(i64, HashMap<i64, Child>)>> = OnceLock::new();

fn go_prewarm_map() -> &'static Mutex<(i64, HashMap<i64, Child>)> {
    GO_PREWARM.get_or_init(|| Mutex::new((1, HashMap::new())))
}

fn scan_go_file_imports(path: &Path, out: &mut HashSet<String>) {
    let Ok(data) = std::fs::read_to_string(path) else { return; };
    let lines: Vec<&str> = data.split('\n').collect();
    for raw in &lines {
        let t = raw.trim();
        if t.is_empty() {
            continue;
        }
        if t == "//go:build ignore" || t == "// +build ignore" {
            return;
        }
        if !t.starts_with("//") {
            break;
        }
    }
    let mut in_block = false;
    for raw in &lines {
        let mut line = raw.trim();
        if let Some(idx) = line.find("//") {
            line = line[..idx].trim();
        }
        if line.is_empty() {
            continue;
        }
        if line.starts_with("import (") {
            in_block = true;
            continue;
        }
        if in_block && line == ")" {
            in_block = false;
            continue;
        }
        if !in_block && !line.starts_with("import ") {
            continue;
        }
        let Some(q1) = line.find('"') else { continue; };
        let rest = &line[q1 + 1..];
        let Some(q2) = rest.find('"') else { continue; };
        if q2 > 0 {
            out.insert(rest[..q2].to_owned());
        }
    }
}

fn scan_go_dir_imports(dir: &Path, skip_abs: Option<&Path>, out: &mut HashSet<String>) {
    let Ok(rd) = std::fs::read_dir(dir) else { return; };
    for ent in rd.filter_map(Result::ok) {
        let p = ent.path();
        let Ok(ft) = ent.file_type() else { continue; };
        if ft.is_dir() {
            let name = ent.file_name();
            let ns = name.to_string_lossy();
            if ns == ".git" || ns == "output" || ns == "node_modules" {
                continue;
            }
            if let Some(skip) = skip_abs {
                if let Ok(abs_p) = std::fs::canonicalize(&p) {
                    if abs_p == skip {
                        continue;
                    }
                }
            }
            scan_go_dir_imports(&p, skip_abs, out);
        } else if ft.is_file() {
            let name = ent.file_name();
            let ns = name.to_string_lossy();
            if ns.ends_with(".go") && !ns.ends_with("_test.go") {
                scan_go_file_imports(&p, out);
            }
        }
    }
}

fn discover_local_spago_package_dirs() -> Vec<PathBuf> {
    let Ok(data) = std::fs::read_to_string("spago.yaml") else { return Vec::new(); };
    let mut dirs = Vec::new();
    for raw in data.split('\n') {
        let line = raw.trim();
        if let Some(rest) = line.strip_prefix("path:") {
            let val = rest.trim().trim_matches(|c| c == '"' || c == '\'');
            if !val.is_empty() {
                dirs.push(Path::new(val).join("src"));
            }
        }
    }
    dirs
}

fn is_allowed_prewarm_pkg(imp: &str, allowed_mods: &HashMap<String, String>, allow_std: bool) -> bool {
    if imp.is_empty()
        || imp == "C"
        || imp == "unsafe"
        || imp.starts_with("gopurs/")
        || imp.starts_with('.')
    {
        return false;
    }
    let first_seg = imp.split('/').next().unwrap_or(imp);
    if !first_seg.contains('.') {
        return allow_std && !imp.starts_with("internal/") && !imp.starts_with("vendor/");
    }
    allowed_mods
        .keys()
        .any(|m| imp == m || imp.starts_with(&format!("{m}/")))
}

pub fn startGoDepsPrewarm(output_dir: &str, ffi_dir: &str, dev_mode: bool) -> i64 {
    if Path::new(output_dir).join("main").join("main.go").exists() {
        return 0;
    }
    let Ok(mod_str) = std::fs::read_to_string(Path::new(output_dir).join("go.mod")) else {
        return 0;
    };
    let allowed_mods = parse_go_mod_requires(&mod_str);
    let mut direct_imps: HashSet<String> = RUNTIME_CORE_STD_PKGS
        .iter()
        .map(|s| (*s).to_owned())
        .collect();
    let skip_abs = std::fs::canonicalize(output_dir).ok();
    if !ffi_dir.is_empty() {
        scan_go_dir_imports(Path::new(ffi_dir), skip_abs.as_deref(), &mut direct_imps);
    }
    scan_go_dir_imports(Path::new("src"), skip_abs.as_deref(), &mut direct_imps);
    scan_go_dir_imports(Path::new("test"), skip_abs.as_deref(), &mut direct_imps);

    let mut pkg_set: HashSet<String> = HashSet::with_capacity(direct_imps.len() + 32);
    for imp in direct_imps {
        if is_allowed_prewarm_pkg(&imp, &allowed_mods, true) {
            pkg_set.insert(imp);
        }
    }
    if !allowed_mods.is_empty() {
        let mut dep_imps = HashSet::with_capacity(64);
        for src_dir in discover_local_spago_package_dirs() {
            scan_go_dir_imports(&src_dir, skip_abs.as_deref(), &mut dep_imps);
        }
        for imp in dep_imps {
            if is_allowed_prewarm_pkg(&imp, &allowed_mods, false) {
                pkg_set.insert(imp);
            }
        }
    }
    if pkg_set.is_empty() {
        return 0;
    }
    let mut pkgs: Vec<String> = pkg_set.into_iter().collect();
    pkgs.sort();
    let p_workers = if pkgs.len() > 24 { "4" } else { "8" };
    let mut cmd = Command::new("go");
    cmd.args(["build", "-buildvcs=false", "-pgo=off"])
        .arg(format!("-p={p_workers}"));
    if dev_mode {
        cmd.arg("-gcflags=all=-N -l");
    }
    cmd.args(&pkgs)
        .current_dir(output_dir)
        .stdout(std::process::Stdio::null())
        .stderr(std::process::Stdio::null());
    let Ok(child) = cmd.spawn() else { return 0; };
    let mut guard = go_prewarm_map().lock().unwrap();
    let tok = guard.0;
    guard.0 += 1;
    guard.1.insert(tok, child);
    tok
}

pub fn waitGoDepsPrewarm(tok: i64) {
    if tok <= 0 {
        return;
    }
    let child = { go_prewarm_map().lock().unwrap().1.remove(&tok) };
    if let Some(mut c) = child {
        let _ = c.wait();
    }
}

#[derive(Serialize, Deserialize)]
struct GoBuildStamp {
    k: String,
    o: String,
    s: i64,
    #[serde(default)]
    t: String,
}

fn compute_go_build_key(output_dir: &str, abs_out: &str, dev_mode: bool) -> String {
    let digest_path = if dev_mode {
        Path::new(output_dir)
            .join(".gopurs-cache")
            .join("profiles")
            .join("dev")
            .join("outputs-digest-v1")
    } else {
        Path::new(output_dir)
            .join(".gopurs-cache")
            .join("outputs-digest-v1")
    };
    let Ok(out_digest) = std::fs::read_to_string(&digest_path) else {
        return String::new();
    };
    let trimmed = out_digest.trim();
    if trimmed.len() != 64 {
        return String::new();
    }
    let Ok(go_mod) = std::fs::read(Path::new(output_dir).join("go.mod")) else {
        return String::new();
    };
    let go_sum = std::fs::read(Path::new(output_dir).join("go.sum")).unwrap_or_default();
    let mut h = Sha256::new();
    h.update(b"go-build-v1\0");
    h.update(trimmed.as_bytes());
    h.update([0]);
    h.update(if dev_mode { b"dev\0".as_slice() } else { b"rel\0".as_slice() });
    h.update(abs_out.as_bytes());
    h.update([0]);
    h.update(&go_mod);
    h.update([0]);
    h.update(&go_sum);
    hex::encode(h.finalize())
}

static GO_BUILD_P_FLAG: OnceLock<String> = OnceLock::new();

fn go_build_parallel_flag() -> &'static str {
    GO_BUILD_P_FLAG.get_or_init(|| {
        #[cfg(target_os = "macos")]
        {
            if let Ok(out) = Command::new("/usr/sbin/sysctl")
                .args(["-n", "hw.perflevel0.logicalcpu"])
                .output()
            {
                if let Ok(s) = std::str::from_utf8(&out.stdout) {
                    if let Ok(p_cores) = s.trim().parse::<usize>() {
                        let total = std::thread::available_parallelism()
                            .map(|p| p.get())
                            .unwrap_or(0);
                        if p_cores > 0 && p_cores < total {
                            return format!("-p={p_cores}");
                        }
                    }
                }
            }
        }
        String::new()
    })
}

pub fn runGoBuild(output_dir: &str, out_bin: &str, dev_mode: bool) -> WriteResult {
    let abs_out_path = if Path::new(out_bin).is_absolute() {
        PathBuf::from(out_bin)
    } else {
        match std::env::current_dir() {
            Ok(cwd) => cwd.join(out_bin),
            Err(e) => return WriteResult { ok: false, error: format!("invalid output binary path: {e}") },
        }
    };
    let abs_out = abs_out_path.to_string_lossy().into_owned();
    if let Some(parent) = abs_out_path.parent() {
        if let Err(e) = std::fs::create_dir_all(parent) {
            return WriteResult {
                ok: false,
                error: format!("failed to create output binary directory: {e}"),
            };
        }
    }
    let stamp_path = Path::new(output_dir)
        .join(".gopurs-cache")
        .join("go-build-stamp-v1.json");
    let build_key = compute_go_build_key(output_dir, &abs_out, dev_mode);
    let quiet = std::env::var("GOPURS_QUIET").ok().as_deref() == Some("1");
    if !build_key.is_empty() {
        if let Ok(raw) = std::fs::read(&stamp_path) {
            if let Ok(prev) = serde_json::from_slice::<GoBuildStamp>(&raw) {
                if prev.k == build_key && prev.o == abs_out && !prev.t.is_empty() {
                    if let Ok(info) = std::fs::metadata(&abs_out_path) {
                        if info.is_file()
                            && info.len() as i64 == prev.s
                            && stat_file_token(&abs_out, &info) == prev.t
                        {
                            if !quiet {
                                eprintln!("[gopurs] go build: 0 ms (cached binary)");
                            }
                            return WriteResult { ok: true, error: String::new() };
                        }
                    }
                }
            }
        }
    }
    let mut cmd = Command::new("go");
    cmd.args(["build", "-buildvcs=false", "-pgo=off"]);
    let p_flag = go_build_parallel_flag();
    if !p_flag.is_empty() {
        cmd.arg(p_flag);
    }
    if dev_mode {
        cmd.args(["-gcflags=all=-N -l", "-ldflags=-s -w"]);
    }
    cmd.args(["-o", &abs_out, "./main"]).current_dir(output_dir);
    let t0 = Instant::now();
    let res = cmd.output();
    if !quiet {
        eprintln!("[gopurs] go build: {} ms", t0.elapsed().as_millis());
    }
    match res {
        Ok(out) if out.status.success() => {
            if !build_key.is_empty() {
                if let Ok(info) = std::fs::metadata(&abs_out_path) {
                    if info.is_file() {
                        let tok = stat_file_token(&abs_out, &info);
                        if !tok.is_empty() {
                            if let Ok(raw) = serde_json::to_vec(&GoBuildStamp {
                                k: build_key,
                                o: abs_out,
                                s: info.len() as i64,
                                t: tok,
                            }) {
                                let _ = std::fs::write(&stamp_path, raw);
                            }
                        }
                    }
                }
            }
            WriteResult { ok: true, error: String::new() }
        }
        Ok(out) => {
            let mut msg = String::from_utf8_lossy(&out.stdout).into_owned();
            msg.push_str(&String::from_utf8_lossy(&out.stderr));
            let trimmed = msg.trim();
            WriteResult {
                ok: false,
                error: format!(
                    "go build failed:\n{}",
                    if trimmed.is_empty() { out.status.to_string() } else { trimmed.to_owned() }
                ),
            }
        }
        Err(e) => WriteResult { ok: false, error: format!("go build failed:\n{e}") },
    }
}

#[derive(Serialize, Deserialize)]
struct FastSpagoDisk {
    s: i64,
    k: String,
    t: bool,
    p: String,
    y: String,
    l: String,
    g: String,
    d: Vec<String>,
    c: Vec<String>,
    f: Vec<String>,
}

fn file_stamp_token(p: &str) -> String {
    match std::fs::metadata(p) {
        Ok(m) if m.is_file() => {
            let tok = stat_file_token(p, &m);
            if tok.is_empty() {
                String::new()
            } else {
                format!("{}:{}", m.len(), tok)
            }
        }
        _ => String::new(),
    }
}

pub fn tryFastSpagoScope(
    cache_path: &str,
    scope_path: &str,
    scope_key: &str,
    spago_yaml: &str,
    spago_lock: &str,
    go_mod_path: &str,
    include_tests: bool,
    pkg_name: &str,
) -> FastSpagoResult {
    let empty = FastSpagoResult {
        censorWarnings: Vec::new(),
        files: Vec::new(),
        goModMatched: false,
        ok: false,
        packageDirs: Vec::new(),
    };
    if scope_key.is_empty() {
        return empty;
    }
    if std::fs::read_to_string(scope_path).ok().as_deref() != Some(scope_key) {
        return empty;
    }
    let Ok(raw) = std::fs::read(cache_path) else { return empty; };
    let Ok(disk) = serde_json::from_slice::<FastSpagoDisk>(&raw) else { return empty; };
    if disk.s != 1
        || disk.k != scope_key
        || disk.t != include_tests
        || disk.p != pkg_name
        || disk.f.is_empty()
    {
        return empty;
    }
    let y = file_stamp_token(spago_yaml);
    let l = file_stamp_token(spago_lock);
    if y.is_empty() || l.is_empty() || y != disk.y || l != disk.l {
        return empty;
    }
    let go_mod_matched = !disk.g.is_empty() && file_stamp_token(go_mod_path) == disk.g;
    FastSpagoResult {
        censorWarnings: disk.c,
        files: disk.f,
        goModMatched: go_mod_matched,
        ok: true,
        packageDirs: disk.d,
    }
}

pub fn saveFastSpagoScope(
    cache_path: &str,
    scope_key: &str,
    spago_yaml: &str,
    spago_lock: &str,
    go_mod_path: &str,
    include_tests: bool,
    pkg_name: &str,
    package_dirs: Vec<String>,
    censor_warnings: Vec<String>,
    files: Vec<String>,
) -> WriteResult {
    if scope_key.is_empty() || files.is_empty() {
        return WriteResult { ok: true, error: String::new() };
    }
    let y = file_stamp_token(spago_yaml);
    let l = file_stamp_token(spago_lock);
    if y.is_empty() || l.is_empty() {
        return WriteResult { ok: true, error: String::new() };
    }
    let disk = FastSpagoDisk {
        s: 1,
        k: scope_key.to_owned(),
        t: include_tests,
        p: pkg_name.to_owned(),
        y,
        l,
        g: file_stamp_token(go_mod_path),
        d: package_dirs,
        c: censor_warnings,
        f: files,
    };
    let raw = match serde_json::to_vec(&disk) {
        Ok(b) => b,
        Err(e) => return WriteResult { ok: false, error: e.to_string() },
    };
    if let Some(d) = Path::new(cache_path).parent() {
        let _ = std::fs::create_dir_all(d);
    }
    match std::fs::write(cache_path, raw) {
        Ok(()) => WriteResult { ok: true, error: String::new() },
        Err(e) => WriteResult { ok: false, error: e.to_string() },
    }
}
