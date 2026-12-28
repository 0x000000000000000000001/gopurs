// Handwritten FFI for Gopurs.Host.Daemon (self-hosted Go fallback stubs).
package Gopurs_Host_Daemon

import "os"

type DaemonServer struct{}
type DaemonConn struct{}
type DaemonLatch struct {
	ok  bool
	err string
}

var IsDaemonSupported = false

func DaemonEnvEnabled() bool    { return false }
func IsInteractiveStderr() bool { return false }
func ExitProcessArena()         {}

func CurrentWorkingDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return "."
	}
	return dir
}

func DefaultSocketPath() string { return "" }

func DaemonStart(_ string) map[string]any {
	return map[string]any{
		"ok":             false,
		"alreadyRunning": false,
		"message":        "persistent daemon mode requires the native gopurs-native binary on Unix",
	}
}

func DaemonStop(_ string) map[string]any {
	return map[string]any{
		"ok":         false,
		"wasRunning": false,
		"message":    "persistent daemon mode requires the native gopurs-native binary on Unix",
	}
}

func DaemonStatus(_ string) map[string]any {
	return map[string]any{
		"running": false,
		"message": "persistent daemon mode requires the native gopurs-native binary on Unix",
	}
}

func DaemonClientBuild(_ string, _ []string) map[string]any {
	return map[string]any{"fallback": true, "exitCode": int64(0)}
}

func DaemonBind(_ string) map[string]any {
	return map[string]any{
		"ok":     false,
		"error":  "persistent daemon mode requires the native gopurs-native binary on Unix",
		"server": &DaemonServer{},
	}
}

func DaemonAccept(_ *DaemonServer) map[string]any {
	return map[string]any{
		"kind": "eof",
		"cwd":  "",
		"args": []string{},
		"env":  []any{},
		"conn": &DaemonConn{},
	}
}

func DaemonReplyStatus(_ *DaemonConn, _ *DaemonServer, _ int64) {}
func DaemonReplyStop(_ *DaemonConn)                             {}
func DaemonReplyBuild(_ *DaemonConn, _ int64, _, _ string)      {}
func DaemonCloseServer(_ *DaemonServer)                         {}
func SetCurrentDir(_ string) string                             { return "" }

func WithDirAndEnvImpl(_ string, _ any, action func(any) any) any {
	return action(nil)
}

func RunCapturedInDirImpl(_ string, _ any, action func(any) any) map[string]any {
	_ = action(nil)
	return map[string]any{"exitCode": int64(0), "stdout": "", "stderr": ""}
}

func NewLatch() *DaemonLatch { return &DaemonLatch{ok: true} }
func SignalLatch(l *DaemonLatch, isErr bool, errMsg string) {
	l.ok = !isErr
	l.err = errMsg
}
func WaitLatch(l *DaemonLatch) map[string]any {
	return map[string]any{"ok": l.ok, "error": l.err}
}

func ExitWithCode(code int64) {
	os.Exit(int(code))
}
