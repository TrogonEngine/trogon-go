// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build amd64 || arm64

package native_test

import (
	"runtime/native"
	"runtime/native/types"
	"testing"
	"unsafe"
)

func TestVoidLastError(t *testing.T) {
	lib, err := native.LoadLibrary("kernel32.dll")
	if err != nil {
		t.Fatal(err)
	}
	defer native.FreeLibrary(lib)
	fn, err := native.GetSymbol(lib, "SetLastError")
	if err != nil {
		t.Fatal(err)
	}
	var sig types.CallInterface
	if err := native.Prepare(&sig, types.DefaultCall, types.VoidTypeDescriptor, []*types.TypeDescriptor{types.UInt32TypeDescriptor}); err != nil {
		t.Fatal(err)
	}
	// The runtime transition returns int32. Preserve all 32 bits of DWORD
	// without sign-extending them into the upper half of syscall.Errno.
	for _, code := range []uint32{0x81234567, 0, 87} {
		got, err := native.Call(&sig, fn, nil, []unsafe.Pointer{unsafe.Pointer(&code)})
		if err != nil || uintptr(got) != uintptr(code) {
			t.Fatalf("SetLastError(%#x) returned %#x, %v", code, uintptr(got), err)
		}
	}
}

func TestVoidStackWords(t *testing.T) {
	var got [10]uintptr
	cb := native.NewCallback(func(a, b, c, d, e, f, g, h, i, j uintptr) {
		got = [10]uintptr{a, b, c, d, e, f, g, h, i, j}
	})
	fn := *(*unsafe.Pointer)(unsafe.Pointer(&cb))
	var sig types.CallInterface
	u := types.UInt64TypeDescriptor
	if err := native.Prepare(&sig, types.DefaultCall, types.VoidTypeDescriptor, []*types.TypeDescriptor{u, u, u, u, u, u, u, u, u, u}); err != nil {
		t.Fatal(err)
	}
	want := [10]uintptr{1, 2, 3, 4, 1<<38 + 5, 6, 1<<47 + 7, 8, 9, 1<<54 + 10}
	var args [10]unsafe.Pointer
	for i := range want {
		args[i] = unsafe.Pointer(&want[i])
	}
	if _, err := native.Call(&sig, fn, nil, args[:]); err != nil || got != want {
		t.Fatal(got, err)
	}
}
