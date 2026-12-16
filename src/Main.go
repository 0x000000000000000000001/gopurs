// Handwritten FFI for Main; keep in sync with the .purs foreign imports.
package Main

import (
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
)

// Main calls this after compilation cleanup and the synchronous Go diagnostic.
// The native entry point does not read Node.Process's stored exit code.
func ExitFailure() {
	os.Exit(1)
}

func ExitSuccess() {
	os.Exit(0)
}

// CliArgs returns command-line arguments without the executable name,
// matching Node.js process.argv.slice(2).
func CliArgs() []string {
	if len(os.Args) <= 1 {
		return []string{}
	}
	return os.Args[1:]
}

func detectTotalMemoryBytes() int64 {
	if runtime.GOOS == "darwin" {
		out, err := exec.Command("/usr/sbin/sysctl", "-n", "hw.memsize").Output()
		if err == nil {
			if n, perr := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64); perr == nil && n > 0 {
				return n
			}
		}
		return 0
	}
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "MemTotal:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				if kb, perr := strconv.ParseInt(fields[1], 10, 64); perr == nil && kb > 0 {
					return kb * 1024
				}
			}
			break
		}
	}
	return 0
}

// InitNativeDefaults applies the same incremental layout, worker parallelism,
// and Go GC defaults as bin/gopurs when the standalone native binary is invoked
// directly. Any explicit caller environment variable (including "0") is preserved.
func InitNativeDefaults() {
	setIfUnset := func(key, value string) {
		if _, ok := os.LookupEnv(key); !ok {
			_ = os.Setenv(key, value)
		}
	}
	setIfUnset("GOPURS_GO_PACKAGES", "1")
	setIfUnset("GOPURS_GO_PACKAGE_OVERLAY", "1")
	setIfUnset("GOPURS_BUILD_MANIFEST", "1")

	_, hasPrepare := os.LookupEnv("GOPURS_PREPARE_JOBS")
	_, hasPbo := os.LookupEnv("GOPURS_PBO_JOBS")
	_, hasGogc := os.LookupEnv("GOGC")
	_, hasMemLimit := os.LookupEnv("GOMEMLIMIT")
	needGC := !hasGogc && !hasMemLimit
	if hasPrepare && hasPbo && !needGC {
		return
	}

	const gib = int64(1) << 30
	memBytes := detectTotalMemoryBytes()
	if memBytes >= 32*gib {
		if !hasPrepare {
			_ = os.Setenv("GOPURS_PREPARE_JOBS", "8")
		}
		if !hasPbo {
			_ = os.Setenv("GOPURS_PBO_JOBS", "8")
		}
		if needGC {
			debug.SetGCPercent(800)
			if memBytes >= 48*gib {
				debug.SetMemoryLimit(16 * gib)
			} else {
				debug.SetMemoryLimit(10 * gib)
			}
		}
		return
	}

	cpus := runtime.NumCPU()
	if cpus < 2 {
		cpus = 2
	}
	if cpus > 4 {
		cpus = 4
	}
	jobs := strconv.Itoa(cpus)
	if !hasPrepare {
		_ = os.Setenv("GOPURS_PREPARE_JOBS", jobs)
	}
	if !hasPbo {
		_ = os.Setenv("GOPURS_PBO_JOBS", jobs)
	}
}
