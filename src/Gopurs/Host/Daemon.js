// Handwritten FFI for Gopurs.Host.Daemon (JS host: falls back to local builds).
const isCiEnv = () => {
  const v = (process.env.CI || "").trim();
  return v !== "" && v !== "0" && v.toLowerCase() !== "false";
};

export const isDaemonSupported = false;

export const daemonEnvEnabled = () => false;

export const isInteractiveStderr = () => !isCiEnv() && Boolean(process.stderr && process.stderr.isTTY);

export const exitProcessArena = () => {};

export const currentWorkingDir = () => process.cwd();

export const defaultSocketPath = () => "";

export const daemonStart = (_socketPath) => () => ({
  ok: false,
  alreadyRunning: false,
  message: "persistent daemon mode requires the native gopurs-native binary on Unix",
});

export const daemonStop = (_socketPath) => () => ({
  ok: false,
  wasRunning: false,
  message: "persistent daemon mode requires the native gopurs-native binary on Unix",
});

export const daemonStatus = (_socketPath) => () => ({
  running: false,
  message: "persistent daemon mode requires the native gopurs-native binary on Unix",
});

export const daemonClientBuild = (_socketPath) => (_args) => () => ({
  fallback: true,
  exitCode: 0,
});

export const daemonBind = (_socketPath) => () => ({
  ok: false,
  error: "persistent daemon mode requires the native gopurs-native binary on Unix",
  server: null,
});

export const daemonAccept = (_server) => () => ({
  kind: "eof",
  cwd: "",
  args: [],
  env: [],
  conn: null,
});

export const daemonReplyStatus = (_conn) => (_server) => (_workspaces) => () => {};
export const daemonReplyStop = (_conn) => () => {};
export const daemonReplyBuild = (_conn) => (_exitCode) => (_stdout) => (_stderr) => () => {};
export const daemonCloseServer = (_server) => () => {};
export const setCurrentDir = (_cwd) => () => "";

export const withDirAndEnvImpl = (_cwd) => (_env) => (action) => () => action()();

export const runCapturedInDirImpl = (_cwd) => (_env) => (action) => () => ({
  exitCode: action()(),
  stdout: "",
  stderr: "",
});

export const newLatch = () => ({ ok: true, error: "" });
export const signalLatch = (latch) => (isErr) => (errMsg) => () => {
  latch.ok = !isErr;
  latch.error = errMsg;
};
export const waitLatch = (latch) => () => ({ ok: latch.ok, error: latch.error });

export const exitWithCode = (code) => () => {
  process.exitCode = code;
};
