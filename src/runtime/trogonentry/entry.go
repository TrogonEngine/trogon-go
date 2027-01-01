// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonentry && linux && !android && !cgo && (amd64 || arm64)

// Package trogonentry provides one experimental native entry point in
// an initialized Go executable. It requires a linked crosscall2 bridge
// (provided by runtime/native in the standalone example). It does not start the runtime.
package trogonentry

import (
	"internal/abi"
	"sync/atomic"
	"unsafe"
)

// The ELF symbol names the assembly stub, never a Go ABI function.
//
//go:cgo_export_dynamic TrogonEntry

const (
	Unavailable int32 = -1 // called before registration
	Panicked    int32 = -2 // the handler panicked
)

// Handler handles int32_t TrogonEntry(void *context, size_t length).
// The caller owns the native memory for the duration of the call. A
// handler must not retain the pointer, call Goexit or assume serialization.
type Handler func(context unsafe.Pointer, length uintptr) int32

var handler atomic.Pointer[Handler]
var entryPC uintptr

// Register publishes the process-wide handler once. Nil and subsequent
// registrations return false. Call from main after initialization.
func Register(h Handler) bool {
	if h == nil || !handler.CompareAndSwap(nil, &h) {
		return false
	}
	// An acquire load of entryPC in the stub pairs with this publication.
	atomic.StoreUintptr(&entryPC, abi.FuncPCABIInternal(dispatch))
	return true
}

// entryFrame resides on the native stack throughout crosscall2.
type entryFrame struct {
	context unsafe.Pointer
	length  uintptr
	status  int32
}

func dispatch(p unsafe.Pointer) {
	frame := (*entryFrame)(p)
	frame.status = Panicked
	defer func() { recover() }()
	frame.status = (*handler.Load())(frame.context, frame.length)
}
