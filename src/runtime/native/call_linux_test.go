// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !android && !cgo && (amd64 || arm64)

package native_test

import (
	"runtime/native"
	"runtime/native/types"
	"syscall"
	"testing"
	"unsafe"
)

func TestNativeCall(t *testing.T) {
	h, err := native.LoadLibrary("libc.so.6")
	if err != nil {
		t.Fatal(err)
	}
	if err = native.FreeLibrary(h); err != nil {
		t.Fatal(err)
	}
	if h2, err := native.LoadLibrary("libc.so.6"); err != nil || h2 != h {
		t.Fatal(h2, err)
	}
	fn, err := native.GetSymbol(h, "close")
	if err != nil {
		t.Fatal(err)
	}
	if global, err := native.GetSymbol(nil, "close"); err != nil || global == nil {
		t.Fatal(global, err)
	}
	var sig types.CallInterface
	i := types.SInt32TypeDescriptor
	if err := native.Prepare(&sig, types.DefaultCall, i, []*types.TypeDescriptor{i}); err != nil {
		t.Fatal(err)
	}
	var code int32
	fd := int32(-1)
	args := []unsafe.Pointer{unsafe.Pointer(&fd)}
	// Failed preparations must leave the previous signature usable.
	if native.Prepare(&sig, types.DefaultCall, i, []*types.TypeDescriptor{nil}) == nil ||
		native.PrepareVariadic(&sig, types.DefaultCall, 2, i, []*types.TypeDescriptor{i}) == nil {
		t.Fatal("accepted invalid signature")
	}
	errno, err := native.Call(&sig, fn, unsafe.Pointer(&code), args)
	if code != -1 || errno != syscall.EBADF || err != nil {
		t.Fatalf("close(-1) = %d, %v, %v", code, errno, err)
	}
	for _, bad := range [][]unsafe.Pointer{nil, {nil}, {args[0], args[0]}} {
		if _, err := native.Call(&sig, fn, nil, bad); err == nil {
			t.Error("accepted invalid argument list")
		}
	}
	if _, err := native.Call(&sig, nil, nil, args); err == nil {
		t.Error("accepted nil code address")
	}
	sig.ArgTypes[0] = nil
	if _, err := native.Call(&sig, fn, nil, args); err == nil {
		t.Error("accepted missing descriptor")
	}
	if native.CallBatch([]native.BatchCall{{Fn: fn, FixedArgs: -1}}) == nil {
		t.Error("accepted invalid batch")
	}
}
