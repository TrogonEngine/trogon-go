// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (linux || darwin || freebsd || netbsd || windows) && (amd64 || arm64) && !(android && amd64)

package native

import (
	"runtime/native/types"
	"testing"
	"unsafe"
)

// A signature that spills arguments uses writeValue even for register
// arguments. Narrow values must overwrite the entire recycled register.
func TestNarrowRegisterTransfer(t *testing.T) {
	var reg registers
	value := uint32(0xfedcba98)
	for _, tc := range []struct {
		width  uintptr
		signed bool
		want   uintptr
	}{
		{1, false, 0x98}, {2, false, 0xba98}, {3, false, 0xdcba98},
		{4, false, 0xfedcba98}, {1, true, 0xffffffffffffff98},
		{2, true, 0xffffffffffffba98}, {4, true, 0xfffffffffedcba98},
	} {
		v := valuePlan{signed: tc.signed, parts: []transfer{{width: tc.width}}}
		n := testing.AllocsPerRun(100, func() {
			reg.I[0] = ^tc.want
			writeValue(unsafe.Pointer(&reg), v, unsafe.Pointer(&value))
		})
		if reg.I[0] != tc.want || n != 0 {
			t.Errorf("width %d signed %t got %#x, want %#x with zero allocations, got %v allocations", tc.width, tc.signed, reg.I[0], tc.want, n)
		}
	}
}

func TestVoidRegisterPlan(t *testing.T) {
	limit := 6
	if arm {
		limit = 8
	} else if win64 {
		limit = 4
	}
	u, v := types.UInt64TypeDescriptor, types.VoidTypeDescriptor
	words := []*descriptor{u, u, u, u, u, u, u, u, u}
	for _, tc := range []struct {
		name   string
		result *descriptor
		fixed  int
		input  []*descriptor
		want   bool
	}{
		{"empty", v, 0, nil, true},
		{"full", v, 0, words[:limit], true},
		{"spill", v, 0, words[:limit+1], false},
		{"result", u, 0, words[:1], false},
		{"variadic", v, 1, words[:2], false},
		{"float", v, 0, []*descriptor{types.DoubleTypeDescriptor}, false},
		{"narrow", v, 0, []*descriptor{types.UInt16TypeDescriptor}, false},
	} {
		var sig types.CallInterface
		if err := PrepareVariadic(&sig, types.DefaultCall, tc.fixed, tc.result, tc.input); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got := sig.Program.(*program).voidWords; got != tc.want {
			t.Errorf("%s: voidWords = %v, want %v", tc.name, got, tc.want)
		}
	}
}
