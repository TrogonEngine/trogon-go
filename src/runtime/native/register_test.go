// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (linux || darwin || freebsd || netbsd || windows) && (amd64 || arm64) && !(android && amd64)

package native

import (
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
