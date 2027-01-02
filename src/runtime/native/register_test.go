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
	u, v := types.UInt64TypeDescriptor, types.VoidTypeDescriptor
	words := []*descriptor{u, u, u, u, u, u, u, u, u, u, u}
	for _, tc := range []struct {
		name   string
		result *descriptor
		fixed  int
		input  []*descriptor
		want   bool
	}{
		{"empty", v, 0, nil, true},
		{"seven", v, 0, words[:7], true},
		{"eight", v, 0, words[:8], true},
		{"nine", v, 0, words[:9], !(arm && apple)},
		{"ten", v, 0, words[:10], !(arm && apple)},
		{"eleven", v, 0, words, false},
		{"float-tail", v, 0, append(words[:7:7], types.DoubleTypeDescriptor), false},
		// The tenth word's naive offset equals fpBase. Never send a
		// floating-point register argument to the integer stack adapter.
		{"tenth-double", v, 0, append(words[:9:9], types.DoubleTypeDescriptor), false},
		{"tenth-float", v, 0, append(words[:9:9], types.FloatTypeDescriptor), false},
		{"narrow-tail", v, 0, append(words[:7:7], types.UInt16TypeDescriptor), false},
		{"variadic-tail", v, 6, words[:8], false},
		{"result-eight", u, 0, words[:8], false},
		{"result", u, 0, words[:1], false},
		{"variadic", v, 1, words[:2], false},
		{"float", v, 0, []*descriptor{types.DoubleTypeDescriptor}, false},
		{"narrow", v, 0, []*descriptor{types.UInt16TypeDescriptor}, false},
	} {
		var sig types.CallInterface
		if err := PrepareVariadic(&sig, types.DefaultCall, tc.fixed, tc.result, tc.input); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		p := sig.Program.(*program)
		if !p.voidWords && p.wordsOnly && p.stack != 0 {
			t.Errorf("%s: general call would lose stack arguments", tc.name)
		}
		if got := p.voidWords; got != tc.want {
			t.Errorf("%s: voidWords = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestWordResultPlan(t *testing.T) {
	u, i := types.UInt64TypeDescriptor, types.SInt32TypeDescriptor
	pair := []*descriptor{u, u}
	for _, tc := range []struct {
		name   string
		result *descriptor
		fixed  int
		args   []*descriptor
		want   bool
	}{
		{"status", i, 0, pair, true},
		{"wide", u, 0, pair, true},
		{"pointer", types.PointerTypeDescriptor, 0, nil, true},
		{"floating", types.DoubleTypeDescriptor, 0, pair, false},
		{"floating-input", i, 0, []*descriptor{types.FloatTypeDescriptor}, false},
		{"narrow", types.UInt16TypeDescriptor, 0, pair, false},
		{"aggregate", &descriptor{Kind: types.StructType, Members: pair[:1]}, 0, pair, false},
		{"variadic", i, 1, pair, false},
		{"spill", i, 0, []*descriptor{u, u, u, u, u, u, u, u, u}, false},
	} {
		var sig types.CallInterface
		if err := PrepareVariadic(&sig, types.DefaultCall, tc.fixed, tc.result, tc.args); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got := sig.Program.(*program).wordResult; got != tc.want {
			t.Errorf("%s: wordResult = %v, want %v", tc.name, got, tc.want)
		}
	}
}
