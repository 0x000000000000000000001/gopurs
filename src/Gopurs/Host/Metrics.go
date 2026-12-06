// Handwritten FFI for Gopurs.Host.Metrics; keep in sync with the .purs foreign imports.
package Gopurs_Host_Metrics

import (
	"os"
	"runtime"
	"sync/atomic"
	"time"
)

var (
	metricsQuiet   atomic.Bool
	metricsVerbose atomic.Bool
)

func init() {
	metricsQuiet.Store(os.Getenv("GOPURS_QUIET") == "1")
	metricsVerbose.Store(os.Getenv("GOPURS_VERBOSE") == "1")
}

func SetMemProfileRate(rate int64, _ any) {
	runtime.MemProfileRate = int(rate)
}

func SetVerbosity(quiet bool, verbose bool) {
	metricsQuiet.Store(quiet)
	metricsVerbose.Store(verbose)
	if quiet {
		_ = os.Setenv("GOPURS_QUIET", "1")
	} else {
		_ = os.Unsetenv("GOPURS_QUIET")
	}
	if verbose {
		_ = os.Setenv("GOPURS_VERBOSE", "1")
	} else {
		_ = os.Unsetenv("GOPURS_VERBOSE")
	}
}

func IsQuiet() bool {
	return metricsQuiet.Load()
}

func IsVerbose() bool {
	return metricsVerbose.Load()
}

var metricsEpoch = time.Now()

func Now() float64 {
	return float64(time.Since(metricsEpoch).Nanoseconds()) / 1e6
}
