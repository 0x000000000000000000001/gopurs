//go:build darwin

package main

import (
	"os"
	"syscall"
)

func statCtimeNano(info os.FileInfo) (int64, bool) {
	if info == nil {
		return 0, false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st == nil {
		return 0, false
	}
	return st.Ctimespec.Nano(), true
}
