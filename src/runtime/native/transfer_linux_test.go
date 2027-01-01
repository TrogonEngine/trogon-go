// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonnative && !android && !cgo && (amd64 || arm64)

package native_test

import (
	"runtime"
	"runtime/native"
	"runtime/native/types"
	"testing"
	"unsafe"
)

func TestModeAggregateTransfer(t *testing.T) {
	f := openModes(t)
	type wide struct{ X, Y, Z uint64 }
	type vector struct{ A, B, C, D float64 }
	type split struct {
		A float64
		B uint64
	}
	type desc = types.TypeDescriptor
	u, d, ptr := types.UInt64TypeDescriptor, types.DoubleTypeDescriptor, types.PointerTypeDescriptor
	record := func(fields ...*desc) *desc { return &desc{Kind: types.StructType, Members: fields} }
	w, v, s := record(u, u, u), record(d, d, d, d), record(d, u)
	var sig types.CallInterface
	prepare := func(out *desc, in ...*desc) {
		t.Helper()
		if err := native.Prepare(&sig, types.DefaultCall, out, in); err != nil {
			t.Fatal(err)
		}
	}
	invoke := func(name string, out unsafe.Pointer, args ...unsafe.Pointer) {
		t.Helper()
		if _, err := native.Call(&sig, f.addr(t, name), out, args); err != nil {
			t.Fatal(err)
		}
	}
	var result vector
	values := vector{1.5, 2.5, 3.5, 4.5}
	prepare(v, v)
	invoke("rotate", unsafe.Pointer(&result), unsafe.Pointer(&values))
	if result != (vector{2.5, 3.5, 4.5, 1.5}) {
		t.Fatal(result)
	}
	// All three aggregates cross both ways. The callback causes stack
	// movement before writing the result supplied by the C caller.
	input := wide{100, 200, 300}
	tag := uint64(13)
	valid := false
	callback := native.NewCallback(func(first uint64, x wide, y vector, last uint64) wide {
		valid = first == 19 && x == (wide{100, 213, 300}) && y == values && last == 14 && modeGrow(100) == 5050
		return wide{x.Z, x.Y, last}
	})
	prepare(w, ptr, w, v, u)
	var mapped wide
	invoke("map_wide", unsafe.Pointer(&mapped), unsafe.Pointer(&callback), unsafe.Pointer(&input), unsafe.Pointer(&values), unsafe.Pointer(&tag))
	if !valid || input != (wide{100, 200, 300}) || mapped != (wide{300, 213, 14}) {
		t.Fatal(valid, input, mapped)
	}
	// If an aggregate cannot fit, System V releases its partially
	// allocated registers. The next double must still land in XMM0.
	prepare(s, u, u, u, u, u, u, u, s, d, u)
	words := [8]uint64{1, 2, 3, 4, 5, 6, 7, 8}
	var args []unsafe.Pointer
	for i := range 7 {
		args = append(args, unsafe.Pointer(&words[i]))
	}
	m, n := split{3.5, 1 << 45}, 2.75
	args = append(args, unsafe.Pointer(&m), unsafe.Pointer(&n), unsafe.Pointer(&words[7]))
	var mixed split
	invoke("pressure", unsafe.Pointer(&mixed), args...)
	if mixed != (split{6.25, 1<<45 + 204}) {
		t.Fatal(mixed)
	}
	prepare(u, u, u, u, u, u, u, u, u, u, u)
	closure, err := native.NewClosure(&sig, func(out unsafe.Pointer, argv []unsafe.Pointer) {
		runtime.GC()
		var total uint64
		for i, p := range argv {
			total += uint64(i+1) * *(*uint64)(p)
		}
		*(*uint64)(out) = total
	})
	if err != nil {
		t.Fatal(err)
	}
	prepare(u, ptr)
	var answer uint64
	invoke("apply_many", unsafe.Pointer(&answer), unsafe.Pointer(&closure))
	if answer != 385 {
		t.Fatal(answer)
	}
	count := int32(10)
	inputs := []*desc{types.SInt32TypeDescriptor}
	args = []unsafe.Pointer{unsafe.Pointer(&count)}
	floats := [10]float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	for i := range floats {
		args = append(args, unsafe.Pointer(&floats[i]))
		inputs = append(inputs, d)
	}
	if err := native.PrepareVariadic(&sig, types.DefaultCall, 1, d, inputs); err != nil {
		t.Fatal(err)
	}
	var sum float64
	invoke("variadic_doubles", unsafe.Pointer(&sum), args...)
	if sum != 385 {
		t.Fatal(sum)
	}
}

func TestModeFrameAllocations(t *testing.T) {
	f := openModes(t)
	scope, err := f.lib.BindScope("render")
	if err != nil {
		t.Fatal(err)
	}
	counter := (*uint64)(f.addr(t, "counter"))
	args := [6]uintptr{0, uintptr(unsafe.Pointer(counter)), uintptr(f.addr(t, "ordered4")), 0, 1, 0}
	if n := testing.AllocsPerRun(1000, func() {
		*counter = 0
		if status, err := scope.Run(args); err != nil || status != 37 || *counter != 4 {
			t.Fatalf("scope returned %d, %v, counter %d", status, err, *counter)
		}
	}); n != 0 {
		t.Fatalf("got %v allocations per scope", n)
	}

	batch := []native.BatchCall{{Fn: f.addr(t, "record_eight"), Args: [8]uintptr{1, 2, 3, 4, 5, 6, 7, 8}}}
	if n := testing.AllocsPerRun(1000, func() {
		*counter = 0
		if err := native.CallBatch(batch); err != nil || *counter != 204 {
			t.Fatalf("batch returned %v, counter %d", err, *counter)
		}
	}); n != 0 {
		t.Fatalf("got %v allocations per replay", n)
	}
}

func TestModeSignatureBounds(t *testing.T) {
	var sig types.CallInterface
	cycle := &types.TypeDescriptor{Kind: types.StructType}
	cycle.Members = []*types.TypeDescriptor{cycle}
	for _, invalid := range []*types.TypeDescriptor{
		cycle, {Kind: types.StructType}, {Kind: types.DoubleType, Size: 2, Alignment: 2},
		{Kind: types.StructType, Size: 3, Members: []*types.TypeDescriptor{types.UInt64TypeDescriptor}},
	} {
		if native.Prepare(&sig, types.DefaultCall, invalid, nil) == nil {
			t.Fatal("accepted invalid result")
		}
	}
	if native.Prepare(&sig, types.DefaultCall, types.VoidTypeDescriptor, make([]*types.TypeDescriptor, 1025)) != native.ErrTooManyArguments {
		t.Fatal("oversized call")
	}
}
