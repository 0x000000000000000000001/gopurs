package gopurs_runtime

import (
	"os"
	"sync"
)

var (
	processExitMu   sync.Mutex
	processExitSet  bool
	processExitCode int
	processExitHook func(int)
)

// SetProcessExitCode records the process exit status requested by FFI packages
// such as Node.Process.setExitCode so generated entry points exit with that
// status on normal return after EventLoopWait completes.
func SetProcessExitCode(code int) {
	processExitMu.Lock()
	processExitCode = code
	processExitSet = true
	processExitMu.Unlock()
}

// GetProcessExitCode returns the recorded process exit code and whether one has
// been set.
func GetProcessExitCode() (int, bool) {
	processExitMu.Lock()
	defer processExitMu.Unlock()
	return processExitCode, processExitSet
}

// SetProcessExitHook installs an optional callback (such as Node.Process exit
// event emission) invoked before ExitIfProcessExitCodeSet calls os.Exit.
func SetProcessExitHook(fn func(int)) {
	processExitMu.Lock()
	processExitHook = fn
	processExitMu.Unlock()
}

// ExitIfProcessExitCodeSet invokes any registered exit hook and exits with the
// recorded status code when SetProcessExitCode was called.
func ExitIfProcessExitCodeSet() {
	processExitMu.Lock()
	set := processExitSet
	code := processExitCode
	hook := processExitHook
	processExitMu.Unlock()
	if !set {
		return
	}
	if hook != nil {
		hook(code)
	}
	os.Exit(code)
}
