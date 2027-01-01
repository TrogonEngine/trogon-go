// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonshared && linux && arm64 && !cgo

// Package trogonshared supplies the experimental ARM64 shared library
// startup hook and one NativeActivity-shaped entry point. It requires a
// thread and crosscall2 provider. Use only with -buildmode=c-shared.
package trogonshared

import (
	"internal/abi"
	"sync/atomic"
	"syscall"
	"unsafe"
)

// libInit calls this hook before Go can run. A bare clone would start
// rt0_lib_go without the pthread/TLS state required by the SDK.
//
//go:linkname threadStart trogonThreadStart
var threadStart byte

//go:linkname sysThreadCreate _cgo_sys_thread_create
var sysThreadCreate = &threadStart

// Handler receives borrowed native pointers, valid only during the call.
// The Linux probe checks the status. Android's entry returns void.
type Handler func(activity, state unsafe.Pointer, size uintptr) int32

var (
	handler atomic.Pointer[Handler]
	entryPC uintptr
	ready   uint32
)

// Register installs the only handler during package initialization.
// A native call may race the constructor. Do not enter Go until the
// runtime can attach a foreign thread. cgocallbackg then waits for
// remaining package initializers before invoking dispatch.
func Register(h Handler) {
	if h == nil || !handler.CompareAndSwap(nil, &h) {
		panic("trogonshared: missing or duplicate entry handler")
	}
	entryPC = abi.FuncPCABIInternal(dispatch)
	atomic.StoreUint32(&ready, 1)
	const futexWakePrivate = 129
	syscall.RawSyscall6(syscall.SYS_FUTEX, uintptr(unsafe.Pointer(&ready)), futexWakePrivate, 1<<31-1, 0, 0, 0)
}

type frame struct {
	activity unsafe.Pointer
	state    unsafe.Pointer
	size     uintptr
	status   int32
}

func dispatch(p unsafe.Pointer) {
	f := (*frame)(p)
	f.status = -2
	defer func() {
		if recover() != nil {
			println("trogonshared: panic during native entry")
		}
	}()
	f.status = (*handler.Load())(f.activity, f.state, f.size)
}
