//go:build !darwin && !linux

package main

import "os"

func statCtimeNano(info os.FileInfo) (int64, bool) {
	return 0, false
}
