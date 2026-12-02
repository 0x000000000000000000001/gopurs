package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"runtime/pprof"
	"syscall"
	"unsafe"
)

const compilerSnapshotEnv = "GOPURS_COMPILER_SNAPSHOT"

type compilerSnapshot struct {
	Schema    int     `json:"schema"`
	Host      string  `json:"host"`
	Resources []Input `json:"resources"`
}

func readCompilerSnapshot() (string, compilerSnapshot, error) {
	root := os.Getenv(compilerSnapshotEnv)
	var manifest compilerSnapshot
	if root == "" || !filepath.IsAbs(root) {
		return "", manifest, fmt.Errorf("compiler snapshot is required")
	}
	data, err := os.ReadFile(filepath.Join(root, "compiler.json"))
	if err != nil {
		return "", manifest, err
	}
	if err := strictJSON(data, &manifest); err != nil {
		return "", manifest, err
	}
	if manifest.Schema != 1 || (manifest.Host != "go" && manifest.Host != "js" && manifest.Host != "rust") {
		return "", manifest, fmt.Errorf("compiler snapshot version/host")
	}
	for _, input := range manifest.Resources {
		if input.Kind != "file" || filepath.IsAbs(input.Path) || filepath.Clean(input.Path) != input.Path || input.Path == ".." || len(input.Path) >= 3 && input.Path[:3] == "../" {
			return "", manifest, fmt.Errorf("invalid compiler resource")
		}
	}
	return root, manifest, nil
}

func CompilerInputs() ([]Input, error) {
	root, manifest, err := readCompilerSnapshot()
	if err != nil {
		return nil, err
	}
	inputs := append([]Input{}, manifest.Resources...)
	for i := range inputs {
		inputs[i].Path = filepath.Join(root, inputs[i].Path)
	}
	return inputs, nil
}

// Re-exec BEFORE any cache decision. Even when the installation was replaced
// after this process loaded, the next process executes exactly the copied bytes.
func FreezeNativeCompiler() error {
	return FreezeCompiler("go")
}

func statDevIno(info os.FileInfo) (uint64, uint64, bool) {
	if info == nil {
		return 0, 0, false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st == nil {
		return 0, 0, false
	}
	return uint64(st.Dev), uint64(st.Ino), true
}

// selfExecutableDevIno asks the OS kernel for the (device, inode) of the binary
// image actually mapped into this running process, independent of whether the
// filesystem path returned by os.Executable() was later replaced via rename.
func selfExecutableDevIno() (uint64, uint64, bool) {
	switch runtime.GOOS {
	case "darwin":
		// XNU proc_info(PROC_INFO_CALL_PIDINFO=2, pid, PROC_PIDREGIONPATHINFO=8, addr, buf, sizeof(proc_regionwithpathinfo)=1272).
		// Offsets in struct proc_regionwithpathinfo: vst_dev at 96 (uint32), vst_ino at 104 (uint64).
		var buf [1272]byte
		addr := reflect.ValueOf(selfExecutableDevIno).Pointer()
		r1, _, errno := syscall.Syscall6(
			336, // SYS_PROC_INFO
			2,   // PROC_INFO_CALL_PIDINFO
			uintptr(os.Getpid()),
			8, // PROC_PIDREGIONPATHINFO
			addr,
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)),
		)
		if errno != 0 || r1 == 0 {
			return 0, 0, false
		}
		dev := *(*uint32)(unsafe.Pointer(&buf[96]))
		ino := *(*uint64)(unsafe.Pointer(&buf[104]))
		if ino == 0 {
			return 0, 0, false
		}
		return uint64(dev), ino, true
	case "linux":
		info, err := os.Stat("/proc/self/exe")
		if err != nil {
			return 0, 0, false
		}
		return statDevIno(info)
	default:
		return 0, 0, false
	}
}

func sameRunningBinary(path string) bool {
	selfDev, selfIno, okSelf := selfExecutableDevIno()
	if !okSelf {
		return false
	}
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	dev, ino, okTarget := statDevIno(info)
	return okTarget && selfDev == dev && selfIno == ino
}

// cloneFileDarwin creates an APFS copy-on-write snapshot without touching the
// source binary's link count or ctime (preserving macOS AMFI signature cache).
func cloneFileDarwin(src, dst string) error {
	if runtime.GOOS != "darwin" {
		return syscall.ENOSYS
	}
	srcPtr, err := syscall.BytePtrFromString(src)
	if err != nil {
		return err
	}
	dstPtr, err := syscall.BytePtrFromString(dst)
	if err != nil {
		return err
	}
	const atFdCwd = ^uintptr(1) // AT_FDCWD (-2) on darwin
	_, _, errno := syscall.Syscall6(
		462, // SYS_CLONEFILEAT
		atFdCwd,
		uintptr(unsafe.Pointer(srcPtr)),
		atFdCwd,
		uintptr(unsafe.Pointer(dstPtr)),
		0,
		0,
	)
	if errno != 0 {
		return errno
	}
	return nil
}

var frozenInProcessRoot string

// FreezeCompiler binds the running compiler binary to an immutable snapshot
// directory BEFORE any cache decision. When the executable on disk still points
// to the exact kernel-verified inode mapped into this process, a copy-on-write
// clone (macOS APFS) or hardlink (Linux) captures an immutable snapshot with
// zero 45 MB copy, zero ctime mutation on macOS, and zero re-exec; if the
// installation was replaced after load, it re-execs the captured image so the
// running process matches the frozen bytes.
func FreezeCompiler(host string) error {
	name := "gopurs-native"
	if host == "rust" {
		name = "gopurs-rust"
	} else if host != "go" {
		return fmt.Errorf("unknown native compiler host")
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	executable, err = filepath.EvalSymlinks(executable)
	if err != nil {
		return err
	}
	if os.Getenv(compilerSnapshotEnv) != "" {
		root, manifest, err := readCompilerSnapshot()
		if err != nil {
			return err
		}
		target := filepath.Join(root, name)
		inProcessValid := frozenInProcessRoot != "" && frozenInProcessRoot == root && sameRunningBinary(executable)
		if manifest.Host != host || (executable != target && !inProcessValid && !sameRunningBinary(target)) {
			return fmt.Errorf("compiler is not executing its frozen artifact")
		}
		return nil
	}
	root, err := os.MkdirTemp("", "gopurs-compiler-")
	if err != nil {
		return err
	}
	canonical, err := filepath.EvalSymlinks(root)
	if err != nil {
		os.RemoveAll(root)
		return err
	}
	root = canonical
	target := filepath.Join(root, name)
	sameBefore := sameRunningBinary(executable)
	cloned := false
	linked := false
	if runtime.GOOS == "darwin" && cloneFileDarwin(executable, target) == nil {
		cloned = true
	} else if runtime.GOOS != "darwin" && os.Link(executable, target) == nil {
		linked = true
	} else {
		bytes, err := os.ReadFile(executable)
		if err != nil {
			os.RemoveAll(root)
			return err
		}
		if err := os.WriteFile(target, bytes, 0500); err != nil {
			os.RemoveAll(root)
			return err
		}
	}
	manifest, _ := json.Marshal(compilerSnapshot{Schema: 1, Host: host, Resources: []Input{{Name: "compiler", Kind: "file", Path: name}}})
	if err := os.WriteFile(filepath.Join(root, "compiler.json"), manifest, 0400); err != nil {
		os.RemoveAll(root)
		return err
	}
	canSkipExec := (cloned && sameBefore && sameRunningBinary(executable)) || (linked && sameRunningBinary(target))
	if canSkipExec {
		frozenInProcessRoot = root
		if err := os.Setenv(compilerSnapshotEnv, root); err != nil {
			frozenInProcessRoot = ""
			os.RemoveAll(root)
			return err
		}
		startBackgroundBinaryDigest(target)
		return nil
	}
	// The generated entry point may start PPROF before reaching Main. Its
	// interval timer survives exec while signal handlers do not; a pending
	// SIGPROF can therefore kill the new image before the Go runtime starts.
	// The frozen entry point starts its own profile after this timer is stopped.
	pprof.StopCPUProfile()
	err = syscall.Exec(target, append([]string{target}, os.Args[1:]...), append(os.Environ(), compilerSnapshotEnv+"="+root))
	os.RemoveAll(root)
	return err
}

func ReleaseCompilerSnapshot() {
	root, _, err := readCompilerSnapshot()
	if err == nil {
		if frozenInProcessRoot == root {
			frozenInProcessRoot = ""
		}
		os.RemoveAll(root)
	}
}
