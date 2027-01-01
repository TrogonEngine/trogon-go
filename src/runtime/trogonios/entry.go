// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonios && ios && arm64 && !cgo

// Package trogonios provides the native launcher for ARM64 iOS archives.
// The Objective-C main calls TrogonMain on the process's main thread.
package trogonios

import (
	"internal/abi"
	"runtime"
	"sync/atomic"
	"unsafe"
)

//go:cgo_import_dynamic trogon_pthread_create pthread_create "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic trogon_pthread_detach pthread_detach "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic trogon_abort abort "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic trogon_usleep usleep "/usr/lib/libSystem.B.dylib"
//go:cgo_export_static TrogonMain

//go:linkname threadStart trogonThreadStart
var threadStart byte

//go:linkname sysThreadCreate _cgo_sys_thread_create
var sysThreadCreate = &threadStart

type Handler func(argc int32, argv unsafe.Pointer) int32

var handler atomic.Pointer[Handler]
var entryPC uintptr

// Register publishes the sole application handler during initialization.
// The crosscall2 bridge waits for all remaining package initializers.
func Register(h Handler) {
	if h == nil || !handler.CompareAndSwap(nil, &h) {
		panic("trogonios: missing or duplicate application handler")
	}
	atomic.StoreUintptr(&entryPC, abi.FuncPCABIInternal(dispatch))
}

type frame struct {
	argc   int32
	argv   unsafe.Pointer
	status int32
}

func dispatch(p unsafe.Pointer) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	f := (*frame)(p)
	f.status = 1
	defer func() {
		if recover() != nil {
			println("trogonios: panic during application startup")
		}
	}()
	f.status = (*handler.Load())(f.argc, f.argv)
}
