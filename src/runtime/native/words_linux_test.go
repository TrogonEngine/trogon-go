// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonnative && !android && !cgo && (amd64 || arm64)

package native_test

import (
	"runtime/native"
	"testing"
	"unsafe"
)

func TestModeWordCalls(t *testing.T) {
	var short native.RegisterCall
	var wide native.VoidCall
	var eight native.EightCall
	if _, err := short.Invoke(); err != native.ErrNativeContract || wide.Invoke() || eight.Invoke() {
		t.Fatal("accepted missing entry")
	}
	f := openModes(t)
	counter := (*uint64)(f.addr(t, "counter"))
	short.Entry = f.addr(t, "leaf4")
	short.Args = [6]uintptr{uintptr(unsafe.Pointer(counter)), 3, 1}
	eight.Entry = f.addr(t, "record_eight")
	eight.Args = [8]uintptr{1, 2, 3, 4, 5, 6, 7, 8}
	wide.PC = uintptr(f.addr(t, "record_ten"))
	wide.Args = [10]uintptr{1, 2, 3, 4, 5, uintptr(unsafe.Pointer(counter)), 7, uintptr(unsafe.Pointer(counter)), 9, uintptr(unsafe.Pointer(counter))}
	if n := testing.AllocsPerRun(100, func() {
		*counter = 0
		if _, err := short.Invoke(); err != nil || *counter != 4 {
			t.Fatal(*counter, err)
		}
		if !eight.Invoke() || *counter != 204 {
			t.Fatal(*counter)
		}
		*counter = 4
		if !wide.Invoke() || *counter != 1+4+9+16+25+6*4+49+8*4+81+10*4 {
			t.Fatal(*counter)
		}
	}); n != 0 {
		t.Fatal("allocations per three calls", n)
	}
}
