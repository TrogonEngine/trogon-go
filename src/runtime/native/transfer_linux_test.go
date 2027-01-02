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

func TestModeVoidRegisters(t *testing.T) {
	f := openModes(t)
	counter := (*uint64)(f.addr(t, "counter"))
	var sig types.CallInterface
	type desc = types.TypeDescriptor
	prepare := func(in ...*desc) {
		t.Helper()
		if err := native.Prepare(&sig, types.DefaultCall, types.VoidTypeDescriptor, in); err != nil {
			t.Fatal(err)
		}
	}
	// Eight words spill on amd64 but fit in registers on arm64.
	u := types.UInt64TypeDescriptor
	prepare(u, u, u, u, u, u, u, u)
	words := [8]uint64{1, 2, 3, 4, 5, 6, 7, 8}
	var args [8]unsafe.Pointer
	for i := range words {
		args[i] = unsafe.Pointer(&words[i])
	}
	if _, err := native.Call(&sig, f.addr(t, "record_eight"), nil, args[:]); err != nil || *counter != 204 {
		t.Fatal(*counter, err)
	}
	prepare(u, u, u, u, u, u, u)
	if _, err := native.Call(&sig, f.addr(t, "record_seven"), nil, args[:7]); err != nil || *counter != 140 {
		t.Fatal(*counter, err)
	}
	prepare()
	reset := f.addr(t, "reset_counter")
	if n := testing.AllocsPerRun(100, func() {
		if _, err := native.Call(&sig, reset, nil, nil); err != nil {
			t.Fatal(err)
		}
	}); n != 0 || *counter != 0 {
		t.Fatalf("reset allocated %v times, counter = %d", n, *counter)
	}
	ptr, i, j := types.PointerTypeDescriptor, types.SInt32TypeDescriptor, types.UInt32TypeDescriptor
	prepare(ptr, ptr, j, i, u, j)
	slot, err := native.GetSymbol(nil, "__errno_location")
	if err != nil {
		t.Fatal(err)
	}
	cb := native.NewCallback(func(x uintptr) uintptr {
		grown := modeGrow(100)
		runtime.GC()
		return x + uintptr(grown)
	})
	a, b, c, d := uint32(0xfedcba98), int32(-101), uint64(1<<52), uint32(0x87654321)
	fn := f.addr(t, "record_void")
	mixed := []unsafe.Pointer{unsafe.Pointer(&cb), unsafe.Pointer(&slot), unsafe.Pointer(&a),
		unsafe.Pointer(&b), unsafe.Pointer(&c), unsafe.Pointer(&d)}
	want := c + 5050 + uint64(a) - 303 + 5*uint64(d)
	if code, err := native.Call(&sig, fn, nil, mixed); err != nil || code != 123 || *counter != want {
		t.Fatalf("got %d, errno %d, err %v, want %d and errno 123", *counter, code, err, want)
	}
	sig.ArgTypes[5] = i
	if _, err := native.Call(&sig, fn, nil, mixed); err == nil {
		t.Fatal("accepted modified argument descriptor")
	}

	// On SysV the signed word and data pointer cross on the native stack.
	// The C fixture dereferences the pointer after the callback grows the
	// Go stack and collects garbage, then sets errno on the calling thread.
	prepare(ptr, ptr, j, i, u, j, i, ptr)
	offset := int32(-127)
	last := &words[7]
	mixed = append(mixed, unsafe.Pointer(&offset), unsafe.Pointer(&last))
	fn = f.addr(t, "record_tail")
	want = want - 7*127 + 11*words[7]
	if code, err := native.Call(&sig, fn, nil, mixed); err != nil || code != 456 || *counter != want {
		t.Fatalf("got %d, errno %d, err %v, want %d and errno 456", *counter, code, err, want)
	}

	// The fixed eight-word adapter must preserve both trailing values
	// across callback stack growth on SysV and AAPCS64.
	var pinned runtime.Pinner
	pinned.Pin(last)
	defer pinned.Unpin()
	*counter = 0
	fixed := native.EightCall{Entry: fn, Args: [8]uintptr{
		cb, uintptr(slot), uintptr(a), uintptr(b), uintptr(c), uintptr(d),
		uintptr(offset), uintptr(unsafe.Pointer(last)),
	}}
	if !fixed.Invoke() || *counter != want {
		t.Fatalf("eight-word callback got %d, want %d", *counter, want)
	}

	// Match vkCmdPipelineBarrier's ten argument slots. The last two
	// cross the native stack boundary even on ARM64.
	prepare(u, j, j, j, j, ptr, j, ptr, j, ptr)
	tail := uint32(0x80000009)
	six, eight, ten := &words[5], &words[7], &c
	tenArgs := []unsafe.Pointer{args[0], args[1], args[2], args[3], args[4],
		unsafe.Pointer(&six), args[6], unsafe.Pointer(&eight), unsafe.Pointer(&tail), unsafe.Pointer(&ten)}
	fn = f.addr(t, "record_ten")
	want = 204 + 9*uint64(tail) + 10*c
	if _, err := native.Call(&sig, fn, nil, tenArgs); err != nil || *counter != want {
		t.Fatal(*counter, want, err)
	}
	// Nine integer arguments exhaust the integer registers, but the
	// tenth argument still goes in the first floating-point register.
	prepare(u, u, u, u, u, u, u, u, u, types.DoubleTypeDescriptor)
	ninth, tenth := uint64(9), 10.5
	fpArgs := append(args[:], unsafe.Pointer(&ninth), unsafe.Pointer(&tenth))
	fn = f.addr(t, "record_tenth_double")
	if _, err := native.Call(&sig, fn, nil, fpArgs); err != nil || *counter != 66 {
		t.Fatal(*counter, err)
	}

	// A nested callback may move the Go stack. Preserve the error and
	// write only the declared result width after reentering Go.
	if err := native.Prepare(&sig, types.DefaultCall, i, []*desc{ptr, ptr}); err != nil {
		t.Fatal(err)
	}
	result := [2]int32{0, 9876}
	fn = f.addr(t, "status32")
	if code, err := native.Call(&sig, fn, unsafe.Pointer(&result[0]), mixed[:2]); err != nil || code != 789 || result != [2]int32{-5069, 9876} {
		t.Fatal(result, code, err)
	}
	if err := native.Prepare(&sig, types.DefaultCall, u, []*desc{ptr, u}); err != nil {
		t.Fatal(err)
	}
	var wide uint64
	fn = f.addr(t, "status64")
	in := []unsafe.Pointer{unsafe.Pointer(&slot), unsafe.Pointer(&c)}
	if code, err := native.Call(&sig, fn, unsafe.Pointer(&wide), in); err != nil || code != 654 || wide != c+1 {
		t.Fatal(wide, code, err)
	}
	if code, err := native.Call(&sig, fn, nil, in); err != nil || code != 654 {
		t.Fatal(code, err)
	}
}
