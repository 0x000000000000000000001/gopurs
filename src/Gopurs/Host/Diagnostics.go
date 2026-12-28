// Handwritten FFI for Gopurs.Host.Diagnostics; keep in sync with the .purs foreign imports.
package Gopurs_Host_Diagnostics

import "sync/atomic"

var observed atomic.Bool

func Mark()          { observed.Store(true) }
func Recorded() bool { return observed.Load() }
func Reset()         { observed.Store(false) }
