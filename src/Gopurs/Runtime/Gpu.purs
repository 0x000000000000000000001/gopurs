-- | Phase 12.1B: Conditional zero-CGo Go GPU bridge companion files for `gopurs_runtime`.
-- | Emitted ONLY when a program actually contains GPU-eligible WGSL kernels and `--no-gpu`
-- | is not set (0 files, 0 bytes, 0 overhead on CPU-only / Stable projects).
module Gopurs.Runtime.Gpu
  ( runtimeGpuFiles
  , runtimeGpuFileNames
  , setNoGpu
  , isNoGpu
  , resetGpuUsed
  , markGpuUsed
  , isGpuUsed
  ) where

import Prelude

import Effect (Effect)
import Effect.Ref as Ref
import Effect.Unsafe (unsafePerformEffect)

noGpuRef :: Ref.Ref Boolean
noGpuRef = unsafePerformEffect (Ref.new false)

gpuUsedRef :: Ref.Ref Boolean
gpuUsedRef = unsafePerformEffect (Ref.new false)

setNoGpu :: Boolean -> Effect Unit
setNoGpu disabled = Ref.write disabled noGpuRef

isNoGpu :: Unit -> Boolean
isNoGpu _ = unsafePerformEffect (Ref.read noGpuRef)

resetGpuUsed :: Effect Unit
resetGpuUsed = Ref.write false gpuUsedRef

markGpuUsed :: Unit -> Unit
markGpuUsed _ = unsafePerformEffect (Ref.write true gpuUsedRef)

isGpuUsed :: Effect Boolean
isGpuUsed = Ref.read gpuUsedRef

runtimeGpuFileNames :: Array String
runtimeGpuFileNames =
  [ "gpu_darwin.go"
  , "gpu_darwin_arm64.s"
  , "gpu_stub.go"
  ]

runtimeGpuFiles :: Array { name :: String, content :: String }
runtimeGpuFiles =
  [ { name: "gpu_darwin.go", content: gpuDarwinGoCode }
  , { name: "gpu_darwin_arm64.s", content: gpuDarwinArm64AsmCode }
  , { name: "gpu_stub.go", content: gpuStubGoCode }
  ]

gpuDarwinArm64AsmCode :: String
gpuDarwinArm64AsmCode =
  """//go:build darwin && arm64

#include "textflag.h"

TEXT ·dlopenTramp(SB),NOSPLIT,$0-0
	JMP	libc_dlopen(SB)

TEXT ·dlsymTramp(SB),NOSPLIT,$0-0
	JMP	libc_dlsym(SB)
"""

gpuStubGoCode :: String
gpuStubGoCode =
  """//go:build !(darwin && arm64)

package gopurs_runtime

func GpuAvailable() bool { return false }

func GpuTryMapRangeI64(key, wgsl string, wgSize uint32, lo, step int64, length int, params []byte, caps [][]int64, out []int64) bool {
	return false
}

func GpuTryMapRangeWords(key, wgsl string, wgSize, outWords uint32, lo, step int64, length int, params []byte, caps [][]int64) []int32 {
	return nil
}

func GpuTryMapI64(key, wgsl string, wgSize uint32, input []int64, params []byte, caps [][]int64, out []int64) bool {
	return false
}

func GpuTryMapWords(key, wgsl string, wgSize, outWords uint32, input []int64, params []byte, caps [][]int64) []int32 {
	return nil
}

func GpuTryFoldRange(key, wgsl string, wgSize uint32, lo, step int64, length int, params []byte, caps [][]int64, initVals []int64, ops []byte) []int64 {
	return nil
}
"""

gpuDarwinGoCode :: String
gpuDarwinGoCode =
  """//go:build darwin && arm64

package gopurs_runtime

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"unsafe"
)

//go:cgo_import_dynamic libc_dlopen dlopen "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic libc_dlsym dlsym "/usr/lib/libSystem.B.dylib"

//go:linkname gpuSyscall syscall.syscall
func gpuSyscall(fn, a1, a2, a3 uintptr) (r1, r2, err uintptr)

func dlopenTramp()
func dlsymTramp()

func gpuAbiAddr(fn func()) uintptr {
	return **(**uintptr)(unsafe.Pointer(&fn))
}

func gpuCString(s string) []byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return b
}

func gpuDlopen(path string) uintptr {
	cb := gpuCString(path)
	h, _, _ := gpuSyscall(gpuAbiAddr(dlopenTramp), uintptr(unsafe.Pointer(&cb[0])), 0x5, 0)
	runtime.KeepAlive(cb)
	return h
}

func gpuDlsym(handle uintptr, sym string) uintptr {
	cb := gpuCString(sym)
	p, _, _ := gpuSyscall(gpuAbiAddr(dlsymTramp), handle, uintptr(unsafe.Pointer(&cb[0])), 0)
	runtime.KeepAlive(cb)
	return p
}

type gpuMapRangeReq struct {
	keyPtr    *byte
	keyLen    uintptr
	wgslPtr   *byte
	wgslLen   uintptr
	wgSize    uint32
	outWords  uint32
	lo        int64
	step      int64
	length    uintptr
	paramsPtr *byte
	paramsLen uintptr
	capPtrs   **int64
	capLens   *uintptr
	capCount  uintptr
	outI64Ptr *int64
	outI32Ptr *int32
}

type gpuMapI32Req struct {
	keyPtr    *byte
	keyLen    uintptr
	wgslPtr   *byte
	wgslLen   uintptr
	wgSize    uint32
	outWords  uint32
	inPtr     *int64
	length    uintptr
	paramsPtr *byte
	paramsLen uintptr
	capPtrs   **int64
	capLens   *uintptr
	capCount  uintptr
	outI64Ptr *int64
	outI32Ptr *int32
}

type gpuFoldRangeReq struct {
	keyPtr    *byte
	keyLen    uintptr
	wgslPtr   *byte
	wgslLen   uintptr
	wgSize    uint32
	k         uint32
	lo        int64
	step      int64
	length    uintptr
	paramsPtr *byte
	paramsLen uintptr
	capPtrs   **int64
	capLens   *uintptr
	capCount  uintptr
	initPtr   *int64
	opsPtr    *byte
	outPtr    *int64
}

var (
	gpuLoadOnce    sync.Once
	gpuAvailable   bool
	fnGpuAvailable uintptr
	fnGpuMapRange  uintptr
	fnGpuMapI32    uintptr
	fnGpuFoldRange uintptr
)

func gpuDisabledByEnv() bool {
	v := os.Getenv("GOPURS_NO_GPU")
	return v == "1" || v == "true" || v == "yes"
}

func initGpuBridge() {
	if gpuDisabledByEnv() {
		return
	}
	candidates := make([]string, 0, 6)
	if envPath := os.Getenv("GOPURS_GPU_LIB"); envPath != "" {
		candidates = append(candidates, envPath)
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates, filepath.Join(dir, "libgopurs_gpu.dylib"))
	}
	candidates = append(candidates,
		"/opt/homebrew/lib/libgopurs_gpu.dylib",
		"/usr/local/lib/libgopurs_gpu.dylib",
		"libgopurs_gpu.dylib",
	)
	var handle uintptr
	for _, p := range candidates {
		if h := gpuDlopen(p); h != 0 {
			handle = h
			break
		}
	}
	if handle == 0 {
		return
	}
	fnGpuAvailable = gpuDlsym(handle, "gopurs_gpu_available")
	fnGpuMapRange = gpuDlsym(handle, "gopurs_gpu_map_range")
	fnGpuMapI32 = gpuDlsym(handle, "gopurs_gpu_map_i32")
	fnGpuFoldRange = gpuDlsym(handle, "gopurs_gpu_fold_range")
	if fnGpuAvailable == 0 || fnGpuMapRange == 0 || fnGpuMapI32 == 0 || fnGpuFoldRange == 0 {
		return
	}
	r1, _, _ := gpuSyscall(fnGpuAvailable, 0, 0, 0)
	gpuAvailable = (r1 != 0)
}

func GpuAvailable() bool {
	if gpuDisabledByEnv() {
		return false
	}
	gpuLoadOnce.Do(initGpuBridge)
	return gpuAvailable
}

func gpuPackCaps(caps [][]int64) ([4]*int64, [4]uintptr, **int64, *uintptr, bool) {
	var capPtrs [4]*int64
	var capLens [4]uintptr
	if len(caps) > 4 {
		return capPtrs, capLens, nil, nil, false
	}
	for i, c := range caps {
		capLens[i] = uintptr(len(c))
		if len(c) > 0 {
			capPtrs[i] = &c[0]
		}
	}
	if len(caps) == 0 {
		return capPtrs, capLens, nil, nil, true
	}
	return capPtrs, capLens, &capPtrs[0], &capLens[0], true
}

func GpuTryMapRangeI64(key, wgsl string, wgSize uint32, lo, step int64, length int, params []byte, caps [][]int64, out []int64) bool {
	if length <= 0 || len(out) < length || !GpuAvailable() {
		return false
	}
	capPtrs, capLens, cPtrs, cLens, ok := gpuPackCaps(caps)
	if !ok {
		return false
	}
	var pPtr *byte
	if len(params) > 0 {
		pPtr = &params[0]
	}
	req := gpuMapRangeReq{
		keyPtr:    unsafe.StringData(key),
		keyLen:    uintptr(len(key)),
		wgslPtr:   unsafe.StringData(wgsl),
		wgslLen:   uintptr(len(wgsl)),
		wgSize:    wgSize,
		outWords:  1,
		lo:        lo,
		step:      step,
		length:    uintptr(length),
		paramsPtr: pPtr,
		paramsLen: uintptr(len(params)),
		capPtrs:   cPtrs,
		capLens:   cLens,
		capCount:  uintptr(len(caps)),
		outI64Ptr: &out[0],
	}
	r1, _, _ := gpuSyscall(fnGpuMapRange, uintptr(unsafe.Pointer(&req)), 0, 0)
	runtime.KeepAlive(key)
	runtime.KeepAlive(wgsl)
	runtime.KeepAlive(params)
	runtime.KeepAlive(caps)
	runtime.KeepAlive(&capPtrs)
	runtime.KeepAlive(&capLens)
	runtime.KeepAlive(out)
	runtime.KeepAlive(&req)
	return r1 != 0
}

func GpuTryMapRangeWords(key, wgsl string, wgSize, outWords uint32, lo, step int64, length int, params []byte, caps [][]int64) []int32 {
	if length <= 0 || outWords == 0 || outWords > 16 || !GpuAvailable() {
		return nil
	}
	capPtrs, capLens, cPtrs, cLens, ok := gpuPackCaps(caps)
	if !ok {
		return nil
	}
	out := make([]int32, length*int(outWords))
	var pPtr *byte
	if len(params) > 0 {
		pPtr = &params[0]
	}
	req := gpuMapRangeReq{
		keyPtr:    unsafe.StringData(key),
		keyLen:    uintptr(len(key)),
		wgslPtr:   unsafe.StringData(wgsl),
		wgslLen:   uintptr(len(wgsl)),
		wgSize:    wgSize,
		outWords:  outWords,
		lo:        lo,
		step:      step,
		length:    uintptr(length),
		paramsPtr: pPtr,
		paramsLen: uintptr(len(params)),
		capPtrs:   cPtrs,
		capLens:   cLens,
		capCount:  uintptr(len(caps)),
		outI32Ptr: &out[0],
	}
	r1, _, _ := gpuSyscall(fnGpuMapRange, uintptr(unsafe.Pointer(&req)), 0, 0)
	runtime.KeepAlive(key)
	runtime.KeepAlive(wgsl)
	runtime.KeepAlive(params)
	runtime.KeepAlive(caps)
	runtime.KeepAlive(&capPtrs)
	runtime.KeepAlive(&capLens)
	runtime.KeepAlive(out)
	runtime.KeepAlive(&req)
	if r1 == 0 {
		return nil
	}
	return out
}

func GpuTryMapI64(key, wgsl string, wgSize uint32, input []int64, params []byte, caps [][]int64, out []int64) bool {
	length := len(input)
	if length <= 0 || len(out) < length || !GpuAvailable() {
		return false
	}
	capPtrs, capLens, cPtrs, cLens, ok := gpuPackCaps(caps)
	if !ok {
		return false
	}
	var pPtr *byte
	if len(params) > 0 {
		pPtr = &params[0]
	}
	req := gpuMapI32Req{
		keyPtr:    unsafe.StringData(key),
		keyLen:    uintptr(len(key)),
		wgslPtr:   unsafe.StringData(wgsl),
		wgslLen:   uintptr(len(wgsl)),
		wgSize:    wgSize,
		outWords:  1,
		inPtr:     &input[0],
		length:    uintptr(length),
		paramsPtr: pPtr,
		paramsLen: uintptr(len(params)),
		capPtrs:   cPtrs,
		capLens:   cLens,
		capCount:  uintptr(len(caps)),
		outI64Ptr: &out[0],
	}
	r1, _, _ := gpuSyscall(fnGpuMapI32, uintptr(unsafe.Pointer(&req)), 0, 0)
	runtime.KeepAlive(key)
	runtime.KeepAlive(wgsl)
	runtime.KeepAlive(input)
	runtime.KeepAlive(params)
	runtime.KeepAlive(caps)
	runtime.KeepAlive(&capPtrs)
	runtime.KeepAlive(&capLens)
	runtime.KeepAlive(out)
	runtime.KeepAlive(&req)
	return r1 != 0
}

func GpuTryMapWords(key, wgsl string, wgSize, outWords uint32, input []int64, params []byte, caps [][]int64) []int32 {
	length := len(input)
	if length <= 0 || outWords == 0 || outWords > 16 || !GpuAvailable() {
		return nil
	}
	capPtrs, capLens, cPtrs, cLens, ok := gpuPackCaps(caps)
	if !ok {
		return nil
	}
	out := make([]int32, length*int(outWords))
	var pPtr *byte
	if len(params) > 0 {
		pPtr = &params[0]
	}
	req := gpuMapI32Req{
		keyPtr:    unsafe.StringData(key),
		keyLen:    uintptr(len(key)),
		wgslPtr:   unsafe.StringData(wgsl),
		wgslLen:   uintptr(len(wgsl)),
		wgSize:    wgSize,
		outWords:  outWords,
		inPtr:     &input[0],
		length:    uintptr(length),
		paramsPtr: pPtr,
		paramsLen: uintptr(len(params)),
		capPtrs:   cPtrs,
		capLens:   cLens,
		capCount:  uintptr(len(caps)),
		outI32Ptr: &out[0],
	}
	r1, _, _ := gpuSyscall(fnGpuMapI32, uintptr(unsafe.Pointer(&req)), 0, 0)
	runtime.KeepAlive(key)
	runtime.KeepAlive(wgsl)
	runtime.KeepAlive(input)
	runtime.KeepAlive(params)
	runtime.KeepAlive(caps)
	runtime.KeepAlive(&capPtrs)
	runtime.KeepAlive(&capLens)
	runtime.KeepAlive(out)
	runtime.KeepAlive(&req)
	if r1 == 0 {
		return nil
	}
	return out
}

func GpuTryFoldRange(key, wgsl string, wgSize uint32, lo, step int64, length int, params []byte, caps [][]int64, initVals []int64, ops []byte) []int64 {
	k := len(initVals)
	if length <= 0 || k == 0 || k > 16 || len(ops) != k || !GpuAvailable() {
		return nil
	}
	capPtrs, capLens, cPtrs, cLens, ok := gpuPackCaps(caps)
	if !ok {
		return nil
	}
	out := make([]int64, k)
	var pPtr *byte
	if len(params) > 0 {
		pPtr = &params[0]
	}
	req := gpuFoldRangeReq{
		keyPtr:    unsafe.StringData(key),
		keyLen:    uintptr(len(key)),
		wgslPtr:   unsafe.StringData(wgsl),
		wgslLen:   uintptr(len(wgsl)),
		wgSize:    wgSize,
		k:         uint32(k),
		lo:        lo,
		step:      step,
		length:    uintptr(length),
		paramsPtr: pPtr,
		paramsLen: uintptr(len(params)),
		capPtrs:   cPtrs,
		capLens:   cLens,
		capCount:  uintptr(len(caps)),
		initPtr:   &initVals[0],
		opsPtr:    &ops[0],
		outPtr:    &out[0],
	}
	r1, _, _ := gpuSyscall(fnGpuFoldRange, uintptr(unsafe.Pointer(&req)), 0, 0)
	runtime.KeepAlive(key)
	runtime.KeepAlive(wgsl)
	runtime.KeepAlive(params)
	runtime.KeepAlive(caps)
	runtime.KeepAlive(&capPtrs)
	runtime.KeepAlive(&capLens)
	runtime.KeepAlive(initVals)
	runtime.KeepAlive(ops)
	runtime.KeepAlive(out)
	runtime.KeepAlive(&req)
	if r1 == 0 {
		return nil
	}
	return out
}
"""
