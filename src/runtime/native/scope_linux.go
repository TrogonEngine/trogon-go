// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonnative && !android && (amd64 || arm64)

package native

import (
	"internal/abi"
	"unsafe"
)

type scopeFrame struct {
	entry unsafe.Pointer
	args  [6]uintptr
}

func scopeEntry()

var scopePC = codePointer(abi.FuncPCABI0(scopeEntry))

//go:linkname scopeTransition runtime.cgocall
//go:noescape
func scopeTransition(fn unsafe.Pointer, arg *scopeFrame) int32

// RunScope executes an application-supplied native routine synchronously on
// the calling thread's system stack. Its ABI is int32_t(uintptr_t x 6).
// Each word can hold a scalar, native pointer or native procedure address.
// Keep code and data live until return. No word may contain a Go pointer.
//
// The routine can branch, issue calls immediately, block and call registered
// Go callbacks. Go regains control after the routine returns normally.
// A non-nil error means execution never began. Zero is a valid status.
// This is not an entry for Go closures. Use NewCallback for Go reentry.
func RunScope(entry unsafe.Pointer, args [6]uintptr) (int32, error) {
	if entry == nil {
		return 0, ErrNativeContract
	}
	frame := scopeFrame{entry, args}
	// The assembly reads the frame before jumping. A callback may move
	// this goroutine's stack without invalidating any native registers.
	return scopeTransition(scopePC, &frame), nil
}

// Scope owns a binding, not a loader reference. Each Run holds the
// library open across the entire native routine and any reentrant calls.
type Scope struct {
	owner *module
	entry unsafe.Pointer
}

// BindScope resolves a native routine with the RunScope signature.
func (l Library) BindScope(symbol string) (Scope, error) {
	pc, err := l.Lookup(symbol)
	if err != nil {
		return Scope{}, err
	}
	return Scope{l.m, pc}, nil
}

// Run invokes the bound scope. Close returns ErrBusy until it finishes.
// Calls after close return ErrClosed without touching the native code.
func (s Scope) Run(args [6]uintptr) (int32, error) {
	if !s.owner.acquire() {
		return 0, ErrClosed
	}
	defer s.owner.users.Add(-1)
	return RunScope(s.entry, args)
}
