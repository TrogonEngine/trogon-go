// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonnative && !android && (amd64 || arm64)

package native

import (
	"errors"
	"runtime"
	"unsafe"
)

// Mode selects the contract of a fixed, void-returning handle call.
type Mode uint8

const (
	// Safe supports blocking, stack growth on callbacks, and reentry.
	Safe Mode = iota
	// Fast uses the system stack while retaining the Go processor. Only
	// select it for audited short, nonblocking code that cannot call Go,
	// including through libraries, hooks, locks or instrumentation.
	Fast
	// Direct jumps on the goroutine stack. Binding rejects code outside
	// the small platform-specific leaf instruction set.
	Direct
)

var ErrNativeContract = errors.New("native: unsupported target or call contract")

type target struct {
	owner *module
	pc    uintptr
	mode  Mode
	leaf  runtime.TrogonLeaf
}

// Handle4 calls void f(void*, uint32_t, uint32_t, uint32_t, uint32_t).
type Handle4 struct{ t target }

// Handle5 calls void f(void*, uint32_t, uint32_t, uint32_t, int32_t, uint32_t).
type Handle5 struct{ t target }

// BindHandle4 binds a borrowed immutable code address. Keep its library open
// and its code unchanged. For Direct, textSize is the exact readable byte
// count through the return instruction. For other modes it must be zero.
// Never select Fast or Direct for an opaque driver or callback.
func BindHandle4(fn unsafe.Pointer, mode Mode, textSize uintptr) (Handle4, error) {
	t, err := bindHandle(fn, mode, textSize)
	return Handle4{t}, err
}

// BindHandle5 uses the same contracts as BindHandle4.
func BindHandle5(fn unsafe.Pointer, mode Mode, textSize uintptr) (Handle5, error) {
	t, err := bindHandle(fn, mode, textSize)
	return Handle5{t}, err
}

func bindHandle(fn unsafe.Pointer, mode Mode, size uintptr) (target, error) {
	pc := uintptr(fn)
	if pc == 0 || mode > Direct || mode != Direct && size != 0 ||
		mode != Safe && pc >= trampolineEntryAddr(0) && pc < trampolineEntryAddr(maxCallbacks) {
		return target{}, ErrNativeContract
	}
	t := target{pc: pc, mode: mode}
	if mode == Direct {
		var ok bool
		t.leaf, ok = runtime.TrogonVerifyLeaf(fn, size)
		if !ok {
			return target{}, ErrNativeContract
		}
	}
	return t, nil
}

// Call executes immediately. h is an opaque native handle, never a Go
// pointer. The zero binding returns false without entering native code.
func (f Handle4) Call(h uintptr, a, b, c, d uint32) bool {
	return f.t.call(h, a, b, c, d, 0)
}

// Call executes immediately under the same contract as Handle4.Call.
func (f Handle5) Call(h uintptr, a, b, c uint32, d int32, e uint32) bool {
	return f.t.call(h, a, b, c, uint32(d), e)
}

func (t target) callOwned(h uintptr, a, b, c, d, e uint32) bool {
	if !t.owner.acquire() {
		return false
	}
	defer t.owner.users.Add(-1)
	t.owner = nil
	return t.call(h, a, b, c, d, e)
}

func (t target) call(h uintptr, a, b, c, d, e uint32) bool {
	if t.owner != nil {
		return t.callOwned(h, a, b, c, d, e)
	}
	switch t.mode {
	case Direct:
		return t.leaf.Call(h, a, b, c, d, e)
	case Fast:
		return runtime.TrogonFastHandle(t.pc, h, a, b, c, d, e)
	default:
		return runtime.TrogonCallHandle5(t.pc, h, a, b, c, int32(d), e)
	}
}

// BindHandle4 resolves a library-owned target. Calls protect against Close
// and return false if the library is closed. See BindHandle4 for modes.
func (l Library) BindHandle4(name string, mode Mode, textSize uintptr) (Handle4, error) {
	t, err := l.bindTarget(name, mode, textSize)
	return Handle4{t}, err
}

// BindHandle5 is the indexed-signature equivalent of Library.BindHandle4.
func (l Library) BindHandle5(name string, mode Mode, textSize uintptr) (Handle5, error) {
	t, err := l.bindTarget(name, mode, textSize)
	return Handle5{t}, err
}

func (l Library) bindTarget(name string, mode Mode, size uintptr) (target, error) {
	pc, err := l.Lookup(name)
	if err != nil {
		return target{}, err
	}
	// Close may have won after lookup. Reacquire before reading code bytes.
	if !l.m.acquire() {
		return target{}, ErrClosed
	}
	defer l.m.users.Add(-1)
	t, err := bindHandle(pc, mode, size)
	if err != nil {
		return target{}, err
	}
	t.owner = l.m
	return t, nil
}
