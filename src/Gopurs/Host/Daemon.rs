// Handwritten FFI for Gopurs.Host.Daemon; keep in sync with Daemon.purs.
use purust_core::{Func1, Value};
use serde::{Deserialize, Serialize};
use std::io::Write;
use std::sync::{Condvar, Mutex};

#[cfg(unix)]
use sha2::{Digest, Sha256};
#[cfg(unix)]
use std::io::{BufRead, BufReader, Read};
#[cfg(unix)]
use std::os::unix::fs::PermissionsExt;
#[cfg(unix)]
use std::os::unix::io::{AsRawFd, FromRawFd};
#[cfg(unix)]
use std::os::unix::net::{UnixListener, UnixStream};
#[cfg(unix)]
use std::os::unix::process::CommandExt;
#[cfg(unix)]
use std::path::Path;
#[cfg(unix)]
use std::process::{Command, Stdio};
#[cfg(unix)]
use std::sync::atomic::{AtomicBool, AtomicU64, Ordering};
#[cfg(unix)]
use std::time::{Duration, Instant, UNIX_EPOCH};

pub struct EnvEntry {
    pub key: String,
    pub value: String,
}

pub struct StartResult {
    pub alreadyRunning: bool,
    pub message: String,
    pub ok: bool,
}

pub struct StopResult {
    pub message: String,
    pub ok: bool,
    pub wasRunning: bool,
}

pub struct StatusResult {
    pub message: String,
    pub running: bool,
}

pub struct ClientBuildResult {
    pub exitCode: i64,
    pub fallback: bool,
}

pub struct CaptureResult {
    pub exitCode: i64,
    pub stderr: String,
    pub stdout: String,
}

pub struct LatchResult {
    pub error: String,
    pub ok: bool,
}

pub struct DaemonLatch {
    state: Mutex<Option<(bool, String)>>,
    cv: Condvar,
}

pub struct DaemonServer {
    #[cfg(unix)]
    listener: UnixListener,
    #[cfg(unix)]
    socket_path: String,
    #[cfg(unix)]
    started: Instant,
    #[cfg(unix)]
    requests: AtomicU64,
    #[cfg(unix)]
    idle_timeout: Option<Duration>,
}

pub struct DaemonConn {
    #[cfg(unix)]
    stream: Mutex<Option<UnixStream>>,
}

pub struct BindServerResult {
    pub error: String,
    pub ok: bool,
    pub server: DaemonServer,
}

pub struct DaemonReq {
    pub args: Vec<String>,
    pub conn: DaemonConn,
    pub cwd: String,
    pub env: Vec<EnvEntry>,
    pub kind: String,
}

#[cfg(unix)]
#[repr(C)]
struct PollFd {
    fd: i32,
    events: i16,
    revents: i16,
}

#[cfg(unix)]
const POLLIN: i16 = 0x0001;
#[cfg(unix)]
const DEFAULT_IDLE_TIMEOUT_SECS: u64 = 1800; // 30 minutes
#[cfg(unix)]
const SIGINT: i32 = 2;
#[cfg(unix)]
const SIGTERM: i32 = 15;

// Build-affecting environment variables forwarded from client to daemon.
#[cfg(unix)]
const FORWARDED_ENV_KEYS: &[&str] = &[
    "GOPURS_GO_PACKAGES",
    "GOPURS_GO_PACKAGE_OVERLAY",
    "GOPURS_BUILD_MANIFEST",
    "GOPURS_PREPARE_JOBS",
    "GOPURS_PBO_JOBS",
    "GOPURS_EMIT_JOBS",
    "GOPURS_JOBS",
    "GOPURS_PIPELINE",
    "GOPURS_ALLOC_PROFILE",
    "GOPURS_FORCE_BUILD",
    "GOPURS_NO_PRUNE",
    "GOPURS_NO_POST_PBO_DEMAND",
    "GOPURS_EMIT_PPROF",
    "GOPURS_VERBOSE",
    "GOPURS_QUIET",
    "GOPURS_NO_GPU",
    "GOPURS_WARN_FFI_ANY",
    "GOPURS_VERIFY_HASHES",
];

#[cfg(unix)]
unsafe extern "C" {
    fn getuid() -> u32;
    fn isatty(fd: i32) -> i32;
    fn setsid() -> i32;
    fn pipe(fds: *mut i32) -> i32;
    fn dup(oldfd: i32) -> i32;
    fn dup2(oldfd: i32, newfd: i32) -> i32;
    fn close(fd: i32) -> i32;
    fn poll(fds: *mut PollFd, nfds: u32, timeout: i32) -> i32;
    fn unlink(path: *const i8) -> i32;
    fn signal(sig: i32, handler: extern "C" fn(i32)) -> usize;
    fn _exit(status: i32) -> !;
    fn gopurs_go_setenv(k: *const u8, k_len: usize, v: *const u8, v_len: usize);
    fn gopurs_go_unsetenv(k: *const u8, k_len: usize);
}

#[cfg(unix)]
fn set_env_synced(key: &str, value: &str) {
    unsafe {
        std::env::set_var(key, value);
        gopurs_go_setenv(key.as_ptr(), key.len(), value.as_ptr(), value.len());
    }
}

#[cfg(unix)]
fn unset_env_synced(key: &str) {
    unsafe {
        std::env::remove_var(key);
        gopurs_go_unsetenv(key.as_ptr(), key.len());
    }
}

#[cfg(unix)]
fn is_ci_env() -> bool {
    match std::env::var("CI") {
        Ok(v) => {
            let t = v.trim();
            !t.is_empty() && t != "0" && !t.eq_ignore_ascii_case("false")
        }
        Err(_) => false,
    }
}

#[cfg(unix)]
fn configured_idle_timeout() -> Option<Duration> {
    let secs = std::env::var("GOPURS_DAEMON_IDLE_SECS")
        .ok()
        .and_then(|v| v.trim().parse::<u64>().ok())
        .unwrap_or(DEFAULT_IDLE_TIMEOUT_SECS);
    if secs == 0 {
        None
    } else {
        Some(Duration::from_secs(secs))
    }
}

#[cfg(unix)]
static SIG_SOCKET_READY: AtomicBool = AtomicBool::new(false);
#[cfg(unix)]
static mut SIG_SOCKET_BYTES: [u8; 512] = [0u8; 512];

#[cfg(unix)]
extern "C" fn handle_shutdown_signal(_sig: i32) {
    if SIG_SOCKET_READY.load(Ordering::Acquire) {
        unsafe {
            let ptr = std::ptr::addr_of!(SIG_SOCKET_BYTES) as *const i8;
            unlink(ptr);
        }
    }
    unsafe {
        _exit(0);
    }
}

#[cfg(unix)]
fn register_signal_cleanup(socket_path: &str) {
    let bytes = socket_path.as_bytes();
    if bytes.len() + 1 <= 512 {
        unsafe {
            let dst = std::ptr::addr_of_mut!(SIG_SOCKET_BYTES) as *mut u8;
            std::ptr::copy_nonoverlapping(bytes.as_ptr(), dst, bytes.len());
            *dst.add(bytes.len()) = 0;
        }
        SIG_SOCKET_READY.store(true, Ordering::Release);
        unsafe {
            signal(SIGINT, handle_shutdown_signal);
            signal(SIGTERM, handle_shutdown_signal);
        }
    }
}

#[cfg(unix)]
#[derive(Serialize, Deserialize)]
struct WireEnv {
    key: String,
    value: String,
}

#[cfg(unix)]
#[derive(Serialize, Deserialize)]
struct WireRequest {
    cmd: String,
    #[serde(default)]
    cwd: String,
    #[serde(default)]
    args: Vec<String>,
    #[serde(default)]
    env: Vec<WireEnv>,
}

#[cfg(unix)]
#[derive(Serialize, Deserialize)]
struct WireStatus {
    pid: u32,
    uptime_ms: u64,
    requests: u64,
    workspaces: i64,
    socket: String,
}

#[cfg(unix)]
fn collect_client_env() -> Vec<WireEnv> {
    let mut out = Vec::new();
    for &k in FORWARDED_ENV_KEYS {
        if let Ok(v) = std::env::var(k) {
            out.push(WireEnv {
                key: k.to_owned(),
                value: v,
            });
        }
    }
    out
}

#[cfg(unix)]
fn send_json_line(stream: &mut UnixStream, req: &WireRequest) -> std::io::Result<()> {
    let mut line = serde_json::to_vec(req)
        .map_err(|e| std::io::Error::new(std::io::ErrorKind::InvalidData, e))?;
    line.push(b'\n');
    stream.write_all(&line)?;
    stream.flush()
}

#[cfg(unix)]
fn query_status_raw(socket_path: &str) -> std::io::Result<WireStatus> {
    let mut stream = UnixStream::connect(socket_path)?;
    let _ = stream.set_read_timeout(Some(Duration::from_secs(5)));
    let _ = stream.set_write_timeout(Some(Duration::from_secs(5)));
    send_json_line(
        &mut stream,
        &WireRequest {
            cmd: "status".to_owned(),
            cwd: String::new(),
            args: Vec::new(),
            env: Vec::new(),
        },
    )?;
    let mut reader = BufReader::new(stream);
    let mut line = String::new();
    reader.read_line(&mut line)?;
    serde_json::from_str::<WireStatus>(line.trim())
        .map_err(|e| std::io::Error::new(std::io::ErrorKind::InvalidData, e))
}

#[cfg(unix)]
fn spawn_detached_daemon(socket_path: &str) -> std::io::Result<()> {
    let exe = std::env::current_exe()?;
    let mut cmd = Command::new(exe);
    for &k in FORWARDED_ENV_KEYS {
        cmd.env_remove(k);
    }
    cmd.arg("daemon")
        .arg("serve")
        .arg("--socket")
        .arg(socket_path)
        .stdin(Stdio::null())
        .stdout(Stdio::null())
        .stderr(Stdio::null());
    unsafe {
        cmd.pre_exec(|| {
            setsid();
            Ok(())
        });
    }
    cmd.spawn()?;
    Ok(())
}

#[cfg(unix)]
fn wait_for_daemon_ready(socket_path: &str, max_wait: Duration) -> Option<WireStatus> {
    let start = Instant::now();
    let mut sleep_ms = 1u64;
    while start.elapsed() < max_wait {
        if let Ok(st) = query_status_raw(socket_path) {
            return Some(st);
        }
        std::thread::sleep(Duration::from_millis(sleep_ms));
        if sleep_ms < 10 {
            sleep_ms = (sleep_ms * 2).min(10);
        }
    }
    None
}

#[cfg(unix)]
fn connect_or_autostart(socket_path: &str) -> std::io::Result<UnixStream> {
    if let Ok(stream) = UnixStream::connect(socket_path) {
        return Ok(stream);
    }
    if Path::new(socket_path).exists() {
        let _ = std::fs::remove_file(socket_path);
    }
    spawn_detached_daemon(socket_path)?;
    let start = Instant::now();
    let mut sleep_ms = 1u64;
    while start.elapsed() < Duration::from_secs(5) {
        if let Ok(stream) = UnixStream::connect(socket_path) {
            return Ok(stream);
        }
        std::thread::sleep(Duration::from_millis(sleep_ms));
        if sleep_ms < 10 {
            sleep_ms = (sleep_ms * 2).min(10);
        }
    }
    Err(std::io::Error::new(
        std::io::ErrorKind::TimedOut,
        "timed out waiting for gopurs daemon",
    ))
}

#[cfg(unix)]
fn read_exact_u32(r: &mut impl Read) -> std::io::Result<usize> {
    let mut buf = [0u8; 4];
    r.read_exact(&mut buf)?;
    Ok(u32::from_be_bytes(buf) as usize)
}

#[cfg(unix)]
struct EnvGuard {
    saved: Vec<(&'static str, Option<String>)>,
    saved_pwd: Option<String>,
}

#[cfg(unix)]
impl EnvGuard {
    fn enter(cwd: &str, overrides: &[EnvEntry]) -> Self {
        let saved: Vec<(&'static str, Option<String>)> = FORWARDED_ENV_KEYS
            .iter()
            .map(|&k| (k, std::env::var(k).ok()))
            .collect();
        let saved_pwd = std::env::var("PWD").ok();
        for entry in overrides {
            if FORWARDED_ENV_KEYS.contains(&entry.key.as_str()) {
                set_env_synced(&entry.key, &entry.value);
            }
        }
        set_env_synced("PWD", cwd);
        EnvGuard { saved, saved_pwd }
    }
}

#[cfg(unix)]
impl Drop for EnvGuard {
    fn drop(&mut self) {
        for (k, prev) in &self.saved {
            match prev {
                Some(v) => set_env_synced(k, v),
                None => unset_env_synced(k),
            }
        }
        match &self.saved_pwd {
            Some(v) => set_env_synced("PWD", v),
            None => unset_env_synced("PWD"),
        }
    }
}

pub fn isDaemonSupported() -> bool {
    #[cfg(unix)]
    {
        true
    }
    #[cfg(not(unix))]
    {
        false
    }
}

pub fn daemonEnvEnabled() -> bool {
    #[cfg(unix)]
    {
        if is_ci_env() {
            return false;
        }
        match std::env::var("GOPURS_DAEMON") {
            Ok(v) => {
                let t = v.trim();
                t == "1" || t.eq_ignore_ascii_case("true")
            }
            Err(_) => false,
        }
    }
    #[cfg(not(unix))]
    {
        false
    }
}

pub fn isInteractiveStderr() -> bool {
    #[cfg(unix)]
    {
        !is_ci_env() && unsafe { isatty(2) != 0 }
    }
    #[cfg(not(unix))]
    {
        false
    }
}

pub fn exitProcessArena() {
    perceus_ptr::PhaseArena::exit_process();
}

pub fn currentWorkingDir() -> String {
    std::env::current_dir()
        .and_then(|p| std::fs::canonicalize(&p).or(Ok(p)))
        .map(|p| p.to_string_lossy().into_owned())
        .unwrap_or_else(|_| ".".to_owned())
}

pub fn defaultSocketPath() -> String {
    #[cfg(unix)]
    {
        if let Ok(env_sock) = std::env::var("GOPURS_DAEMON_SOCKET") {
            let trimmed = env_sock.trim();
            if !trimmed.is_empty() {
                return trimmed.to_owned();
            }
        }
        let uid = unsafe { getuid() };
        let exe_key = match std::env::current_exe() {
            Ok(p) => {
                let canon = std::fs::canonicalize(&p).unwrap_or(p);
                let (len, mt) = std::fs::metadata(&canon)
                    .map(|m| {
                        let ns = m
                            .modified()
                            .ok()
                            .and_then(|t| t.duration_since(UNIX_EPOCH).ok())
                            .map(|d| d.as_nanos())
                            .unwrap_or(0);
                        (m.len(), ns)
                    })
                    .unwrap_or((0, 0));
                format!("{}:{}:{}", canon.display(), len, mt)
            }
            Err(_) => "gopurs".to_owned(),
        };
        let digest = Sha256::digest(exe_key.as_bytes());
        let tag = hex::encode(&digest[..6]);
        format!("/tmp/gopurs-daemon-{uid}-{tag}.sock")
    }
    #[cfg(not(unix))]
    {
        String::new()
    }
}

pub fn daemonStart(socket_path: &str) -> StartResult {
    #[cfg(unix)]
    {
        if let Ok(st) = query_status_raw(socket_path) {
            return StartResult {
                ok: true,
                alreadyRunning: true,
                message: format!(
                    "gopurs daemon already running (pid={}, socket={})",
                    st.pid, socket_path
                ),
            };
        }
        if Path::new(socket_path).exists() {
            let _ = std::fs::remove_file(socket_path);
        }
        if let Err(e) = spawn_detached_daemon(socket_path) {
            return StartResult {
                ok: false,
                alreadyRunning: false,
                message: format!("failed to spawn gopurs daemon: {e}"),
            };
        }
        match wait_for_daemon_ready(socket_path, Duration::from_secs(5)) {
            Some(st) => StartResult {
                ok: true,
                alreadyRunning: false,
                message: format!(
                    "gopurs daemon started (pid={}, socket={})",
                    st.pid, socket_path
                ),
            },
            None => StartResult {
                ok: false,
                alreadyRunning: false,
                message: format!("gopurs daemon failed to become ready at {socket_path}"),
            },
        }
    }
    #[cfg(not(unix))]
    {
        let _ = socket_path;
        StartResult {
            ok: false,
            alreadyRunning: false,
            message: "gopurs daemon requires Unix domain sockets".to_owned(),
        }
    }
}

pub fn daemonStop(socket_path: &str) -> StopResult {
    #[cfg(unix)]
    {
        let Ok(mut stream) = UnixStream::connect(socket_path) else {
            if Path::new(socket_path).exists() {
                let _ = std::fs::remove_file(socket_path);
            }
            return StopResult {
                ok: true,
                wasRunning: false,
                message: format!("gopurs daemon not running ({socket_path})"),
            };
        };
        let _ = stream.set_read_timeout(Some(Duration::from_secs(5)));
        let _ = stream.set_write_timeout(Some(Duration::from_secs(5)));
        let _ = send_json_line(
            &mut stream,
            &WireRequest {
                cmd: "stop".to_owned(),
                cwd: String::new(),
                args: Vec::new(),
                env: Vec::new(),
            },
        );
        let mut ack = [0u8; 16];
        let _ = stream.read(&mut ack);
        drop(stream);
        let start = Instant::now();
        while start.elapsed() < Duration::from_secs(2) && Path::new(socket_path).exists() {
            if UnixStream::connect(socket_path).is_err() {
                break;
            }
            std::thread::sleep(Duration::from_millis(5));
        }
        StopResult {
            ok: true,
            wasRunning: true,
            message: format!("gopurs daemon stopped ({socket_path})"),
        }
    }
    #[cfg(not(unix))]
    {
        let _ = socket_path;
        StopResult {
            ok: false,
            wasRunning: false,
            message: "gopurs daemon requires Unix domain sockets".to_owned(),
        }
    }
}

pub fn daemonStatus(socket_path: &str) -> StatusResult {
    #[cfg(unix)]
    {
        match query_status_raw(socket_path) {
            Ok(st) => StatusResult {
                running: true,
                message: format!(
                    "gopurs daemon running (pid={}, uptime={}ms, requests={}, workspaces={}, socket={})",
                    st.pid, st.uptime_ms, st.requests, st.workspaces, st.socket
                ),
            },
            Err(_) => StatusResult {
                running: false,
                message: format!("gopurs daemon not running ({socket_path})"),
            },
        }
    }
    #[cfg(not(unix))]
    {
        let _ = socket_path;
        StatusResult {
            running: false,
            message: "gopurs daemon requires Unix domain sockets".to_owned(),
        }
    }
}

pub fn daemonClientBuild(socket_path: &str, args: Vec<String>) -> ClientBuildResult {
    #[cfg(unix)]
    {
        let Ok(mut stream) = connect_or_autostart(socket_path) else {
            return ClientBuildResult {
                fallback: true,
                exitCode: 0,
            };
        };
        let cwd = currentWorkingDir();
        let env = collect_client_env();
        if send_json_line(
            &mut stream,
            &WireRequest {
                cmd: "build".to_owned(),
                cwd,
                args,
                env,
            },
        )
        .is_err()
        {
            return ClientBuildResult {
                fallback: true,
                exitCode: 0,
            };
        }
        let mut exit_buf = [0u8; 1];
        if stream.read_exact(&mut exit_buf).is_err() {
            return ClientBuildResult {
                fallback: true,
                exitCode: 0,
            };
        }
        let Ok(out_len) = read_exact_u32(&mut stream) else {
            return ClientBuildResult {
                fallback: true,
                exitCode: 0,
            };
        };
        if out_len > 0 {
            let mut out_bytes = vec![0u8; out_len];
            if stream.read_exact(&mut out_bytes).is_err() {
                return ClientBuildResult {
                    fallback: true,
                    exitCode: 0,
                };
            }
            let mut out = std::io::stdout().lock();
            let _ = out.write_all(&out_bytes);
            let _ = out.flush();
        }
        let Ok(err_len) = read_exact_u32(&mut stream) else {
            return ClientBuildResult {
                fallback: true,
                exitCode: 0,
            };
        };
        if err_len > 0 {
            let mut err_bytes = vec![0u8; err_len];
            if stream.read_exact(&mut err_bytes).is_err() {
                return ClientBuildResult {
                    fallback: true,
                    exitCode: 0,
                };
            }
            let mut err = std::io::stderr().lock();
            let _ = err.write_all(&err_bytes);
            let _ = err.flush();
        }
        ClientBuildResult {
            fallback: false,
            exitCode: exit_buf[0] as i64,
        }
    }
    #[cfg(not(unix))]
    {
        let _ = (socket_path, args);
        ClientBuildResult {
            fallback: true,
            exitCode: 0,
        }
    }
}

pub fn daemonBind(socket_path: &str) -> BindServerResult {
    #[cfg(unix)]
    {
        perceus_ptr::PhaseArena::exit_process();
        if Path::new(socket_path).exists() {
            if UnixStream::connect(socket_path).is_ok() {
                let dummy_path = format!("/tmp/gopurs-dummy-{}.sock", std::process::id());
                let _ = std::fs::remove_file(&dummy_path);
                if let Ok(listener) = UnixListener::bind(&dummy_path) {
                    let _ = std::fs::remove_file(&dummy_path);
                    return BindServerResult {
                        ok: false,
                        error: format!("gopurs daemon already running at {socket_path}"),
                        server: DaemonServer {
                            listener,
                            socket_path: String::new(),
                            started: Instant::now(),
                            requests: AtomicU64::new(0),
                            idle_timeout: None,
                        },
                    };
                }
            }
            let _ = std::fs::remove_file(socket_path);
        }
        if let Some(parent) = Path::new(socket_path).parent() {
            let _ = std::fs::create_dir_all(parent);
        }
        match UnixListener::bind(socket_path) {
            Ok(listener) => {
                let _ = std::fs::set_permissions(
                    socket_path,
                    std::fs::Permissions::from_mode(0o600),
                );
                register_signal_cleanup(socket_path);
                BindServerResult {
                    ok: true,
                    error: String::new(),
                    server: DaemonServer {
                        listener,
                        socket_path: socket_path.to_owned(),
                        started: Instant::now(),
                        requests: AtomicU64::new(0),
                        idle_timeout: configured_idle_timeout(),
                    },
                }
            }
            Err(e) => {
                let fallback_path = format!("/tmp/gopurs-bindfail-{}.sock", std::process::id());
                let _ = std::fs::remove_file(&fallback_path);
                let listener = UnixListener::bind(&fallback_path).expect("fallback unix bind");
                let _ = std::fs::remove_file(&fallback_path);
                BindServerResult {
                    ok: false,
                    error: format!("failed to bind daemon socket {socket_path}: {e}"),
                    server: DaemonServer {
                        listener,
                        socket_path: String::new(),
                        started: Instant::now(),
                        requests: AtomicU64::new(0),
                        idle_timeout: None,
                    },
                }
            }
        }
    }
    #[cfg(not(unix))]
    {
        let _ = socket_path;
        BindServerResult {
            ok: false,
            error: "gopurs daemon requires Unix domain sockets".to_owned(),
            server: DaemonServer {},
        }
    }
}

pub fn daemonAccept(server: &DaemonServer) -> DaemonReq {
    #[cfg(unix)]
    {
        let wait_start = Instant::now();
        loop {
            if let Some(limit) = server.idle_timeout {
                let elapsed = wait_start.elapsed();
                if elapsed >= limit {
                    return DaemonReq {
                        kind: "eof".to_owned(),
                        cwd: String::new(),
                        args: Vec::new(),
                        env: Vec::new(),
                        conn: DaemonConn {
                            stream: Mutex::new(None),
                        },
                    };
                }
                let rem_ms = limit
                    .saturating_sub(elapsed)
                    .as_millis()
                    .min(i32::MAX as u128) as i32;
                let mut pfd = PollFd {
                    fd: server.listener.as_raw_fd(),
                    events: POLLIN,
                    revents: 0,
                };
                let rc = unsafe { poll(&mut pfd as *mut PollFd, 1, rem_ms.max(1)) };
                if rc == 0 {
                    return DaemonReq {
                        kind: "eof".to_owned(),
                        cwd: String::new(),
                        args: Vec::new(),
                        env: Vec::new(),
                        conn: DaemonConn {
                            stream: Mutex::new(None),
                        },
                    };
                }
                if rc < 0 {
                    continue;
                }
            }
            let Ok((stream, _)) = server.listener.accept() else {
                return DaemonReq {
                    kind: "eof".to_owned(),
                    cwd: String::new(),
                    args: Vec::new(),
                    env: Vec::new(),
                    conn: DaemonConn {
                        stream: Mutex::new(None),
                    },
                };
            };
            let _ = stream.set_read_timeout(Some(Duration::from_secs(30)));
            let mut reader = BufReader::new(stream);
            let mut line = String::new();
            let Ok(n) = reader.read_line(&mut line) else {
                continue;
            };
            if n == 0 {
                continue;
            }
            let Ok(req) = serde_json::from_str::<WireRequest>(line.trim()) else {
                continue;
            };
            let stream = reader.into_inner();
            let _ = stream.set_read_timeout(None);
            if req.cmd == "build" {
                server.requests.fetch_add(1, Ordering::Relaxed);
            }
            let env = req
                .env
                .into_iter()
                .map(|e| EnvEntry {
                    key: e.key,
                    value: e.value,
                })
                .collect();
            return DaemonReq {
                kind: req.cmd,
                cwd: req.cwd,
                args: req.args,
                env,
                conn: DaemonConn {
                    stream: Mutex::new(Some(stream)),
                },
            };
        }
    }
    #[cfg(not(unix))]
    {
        let _ = server;
        DaemonReq {
            kind: "eof".to_owned(),
            cwd: String::new(),
            args: Vec::new(),
            env: Vec::new(),
            conn: DaemonConn {},
        }
    }
}

pub fn daemonReplyStatus(conn: &DaemonConn, server: &DaemonServer, workspaces: i64) {
    #[cfg(unix)]
    {
        if let Some(mut stream) = conn.stream.lock().unwrap().take() {
            let st = WireStatus {
                pid: std::process::id(),
                uptime_ms: server.started.elapsed().as_millis() as u64,
                requests: server.requests.load(Ordering::Relaxed),
                workspaces,
                socket: server.socket_path.clone(),
            };
            if let Ok(mut bytes) = serde_json::to_vec(&st) {
                bytes.push(b'\n');
                let _ = stream.write_all(&bytes);
                let _ = stream.flush();
            }
        }
    }
    #[cfg(not(unix))]
    {
        let _ = (conn, server, workspaces);
    }
}

pub fn daemonReplyStop(conn: &DaemonConn) {
    #[cfg(unix)]
    {
        if let Some(mut stream) = conn.stream.lock().unwrap().take() {
            let _ = stream.write_all(b"ok\n");
            let _ = stream.flush();
        }
    }
    #[cfg(not(unix))]
    {
        let _ = conn;
    }
}

pub fn daemonReplyBuild(conn: &DaemonConn, exit_code: i64, stdout: &str, stderr: &str) {
    #[cfg(unix)]
    {
        if let Some(mut stream) = conn.stream.lock().unwrap().take() {
            let out_b = stdout.as_bytes();
            let err_b = stderr.as_bytes();
            let code = exit_code.clamp(0, 255) as u8;
            let mut frame = Vec::with_capacity(1 + 4 + out_b.len() + 4 + err_b.len());
            frame.push(code);
            frame.extend_from_slice(&(out_b.len() as u32).to_be_bytes());
            frame.extend_from_slice(out_b);
            frame.extend_from_slice(&(err_b.len() as u32).to_be_bytes());
            frame.extend_from_slice(err_b);
            let _ = stream.write_all(&frame);
            let _ = stream.flush();
        }
    }
    #[cfg(not(unix))]
    {
        let _ = (conn, exit_code, stdout, stderr);
    }
}

pub fn daemonCloseServer(server: &DaemonServer) {
    #[cfg(unix)]
    {
        SIG_SOCKET_READY.store(false, Ordering::Release);
        if !server.socket_path.is_empty() {
            let _ = std::fs::remove_file(&server.socket_path);
        }
    }
    #[cfg(not(unix))]
    {
        let _ = server;
    }
}

pub fn setCurrentDir(cwd: &str) -> String {
    #[cfg(unix)]
    {
        match std::env::set_current_dir(cwd) {
            Ok(()) => {
                set_env_synced("PWD", cwd);
                String::new()
            }
            Err(e) => e.to_string(),
        }
    }
    #[cfg(not(unix))]
    {
        let _ = cwd;
        String::new()
    }
}

pub fn withDirAndEnvImpl(cwd: &str, env: &[EnvEntry], action: Func1<(), Value>) -> Value {
    #[cfg(unix)]
    {
        let _guard = EnvGuard::enter(cwd, env);
        let _ = std::env::set_current_dir(cwd);
        action(()).call_effect_ref()
    }
    #[cfg(not(unix))]
    {
        let _ = (cwd, env);
        action(()).call_effect_ref()
    }
}

pub fn runCapturedInDirImpl(
    cwd: &str,
    env: &[EnvEntry],
    action: Func1<(), Value>,
) -> CaptureResult {
    #[cfg(unix)]
    {
        if let Err(e) = std::env::set_current_dir(cwd) {
            return CaptureResult {
                exitCode: 1,
                stdout: String::new(),
                stderr: format!("[gopurs] error: failed to chdir to {cwd}: {e}\n"),
            };
        }
        let _guard = EnvGuard::enter(cwd, env);
        let _ = std::io::stdout().flush();
        let _ = std::io::stderr().flush();

        let mut out_fds = [-1i32; 2];
        let mut err_fds = [-1i32; 2];
        if unsafe { pipe(out_fds.as_mut_ptr()) } != 0 {
            return CaptureResult {
                exitCode: 1,
                stdout: String::new(),
                stderr: "[gopurs] error: failed to create stdout pipe\n".to_owned(),
            };
        }
        if unsafe { pipe(err_fds.as_mut_ptr()) } != 0 {
            unsafe {
                close(out_fds[0]);
                close(out_fds[1]);
            }
            return CaptureResult {
                exitCode: 1,
                stdout: String::new(),
                stderr: "[gopurs] error: failed to create stderr pipe\n".to_owned(),
            };
        }

        let saved_out = unsafe { dup(1) };
        let saved_err = unsafe { dup(2) };
        unsafe {
            dup2(out_fds[1], 1);
            dup2(err_fds[1], 2);
            close(out_fds[1]);
            close(err_fds[1]);
        }

        let out_reader_fd = out_fds[0];
        let err_reader_fd = err_fds[0];
        let out_thread = std::thread::spawn(move || {
            let mut f = unsafe { std::fs::File::from_raw_fd(out_reader_fd) };
            let mut buf = Vec::new();
            let _ = f.read_to_end(&mut buf);
            buf
        });
        let err_thread = std::thread::spawn(move || {
            let mut f = unsafe { std::fs::File::from_raw_fd(err_reader_fd) };
            let mut buf = Vec::new();
            let _ = f.read_to_end(&mut buf);
            buf
        });

        let res = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
            action(()).call_effect_ref().unwrap_int()
        }));

        let (exit_code, panic_msg) = match res {
            Ok(code) => (code, None),
            Err(payload) => {
                let msg = if let Some(s) = payload.downcast_ref::<&'static str>() {
                    (*s).to_owned()
                } else if let Some(s) = payload.downcast_ref::<String>() {
                    s.clone()
                } else {
                    "internal compiler panic".to_owned()
                };
                (1, Some(format!("[gopurs] error: {msg}\n")))
            }
        };

        let _ = std::io::stdout().flush();
        let _ = std::io::stderr().flush();
        unsafe {
            dup2(saved_out, 1);
            dup2(saved_err, 2);
            close(saved_out);
            close(saved_err);
        }

        let out_bytes = out_thread.join().unwrap_or_default();
        let mut err_bytes = err_thread.join().unwrap_or_default();
        if let Some(msg) = panic_msg {
            err_bytes.extend_from_slice(msg.as_bytes());
        }

        CaptureResult {
            exitCode: exit_code,
            stdout: String::from_utf8_lossy(&out_bytes).into_owned(),
            stderr: String::from_utf8_lossy(&err_bytes).into_owned(),
        }
    }
    #[cfg(not(unix))]
    {
        let _ = (cwd, env);
        let code = action(()).call_effect_ref().unwrap_int();
        CaptureResult {
            exitCode: code,
            stdout: String::new(),
            stderr: String::new(),
        }
    }
}

pub fn newLatch() -> DaemonLatch {
    DaemonLatch {
        state: Mutex::new(None),
        cv: Condvar::new(),
    }
}

pub fn signalLatch(latch: &DaemonLatch, is_err: bool, err_msg: &str) {
    let mut g = latch.state.lock().unwrap();
    *g = Some((!is_err, err_msg.to_owned()));
    latch.cv.notify_all();
}

pub fn waitLatch(latch: &DaemonLatch) -> LatchResult {
    let mut g = latch.state.lock().unwrap();
    while g.is_none() {
        g = latch.cv.wait(g).unwrap();
    }
    let (ok, error) = g.take().unwrap();
    LatchResult { ok, error }
}

pub fn exitWithCode(code: i64) {
    let _ = std::io::stdout().flush();
    let _ = std::io::stderr().flush();
    std::process::exit(code.clamp(0, 255) as i32);
}
