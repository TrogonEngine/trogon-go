//go:build trogonshared && linux && !android && arm64 && !cgo

// Shared library loaded from a native host. See ../verify-shared.
package main

import (
	"runtime"
	_ "runtime/native"
	"runtime/trogonshared"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var initialized atomic.Bool
var calls atomic.Int32

func init() {
	// Exercise both the native wait and the runtime's package init barrier.
	time.Sleep(100 * time.Millisecond)
	trogonshared.Register(handle)
	time.Sleep(100 * time.Millisecond)
	initialized.Store(true)
}

func handle(activity, state unsafe.Pointer, length uintptr) int32 {
	if !initialized.Load() {
		return -10
	}
	if activity == nil {
		panic("test panic")
	}
	id := *(*int32)(activity)
	if id == 0 {
		return calls.Load()
	}
	if state == nil || length != 1<<33+4 || *(*int32)(state) != int32(syscall.Gettid()) {
		return -11
	}
	if calls.Add(1) <= 8 {
		runtime.GC()
	}
	return -id
}

func main() { panic("the loader must not invoke main") }
