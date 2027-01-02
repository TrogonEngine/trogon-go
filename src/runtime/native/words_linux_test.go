// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonnative && !android && !cgo && (amd64 || arm64)

package native_test

import (
	"runtime/native"
	"runtime/native/types"
	"sync"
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

// BenchmarkWordReturn checks the result and OS error on every native call.
func BenchmarkWordReturn(b *testing.B) {
	f := openModes(b)
	addr := f.addr(b, "status64")
	slot, err := native.GetSymbol(nil, "__errno_location")
	if err != nil {
		b.Fatal(err)
	}
	var cif types.CallInterface
	u := types.UInt64TypeDescriptor
	if err := native.Prepare(&cif, types.DefaultCall, u, []*types.TypeDescriptor{types.PointerTypeDescriptor, u}); err != nil {
		b.Fatal(err)
	}
	var result uint64
	value := uint64(1<<52) + 5
	args := []unsafe.Pointer{unsafe.Pointer(&slot), unsafe.Pointer(&value)}
	b.ReportAllocs()
	for b.Loop() {
		if code, err := native.Call(&cif, addr, unsafe.Pointer(&result), args); err != nil || code != 654 || result != value+1 {
			b.Fatal(result, code, err)
		}
	}
}

// Several goroutines can have in-flight return values at the same time.
// The shared prepared signature is immutable. Each call owns its result.
func TestModeScalarConcurrency(t *testing.T) {
	f := openModes(t)
	fn := f.addr(t, "status64")
	slot, err := native.GetSymbol(nil, "__errno_location")
	if err != nil {
		t.Fatal(err)
	}
	var sig types.CallInterface
	u := types.UInt64TypeDescriptor
	if err := native.Prepare(&sig, types.DefaultCall, u, []*types.TypeDescriptor{types.PointerTypeDescriptor, u}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	start := make(chan struct{})
	for id := range 8 {
		wg.Go(func() {
			<-start
			var in, out uint64
			args := []unsafe.Pointer{unsafe.Pointer(&slot), unsafe.Pointer(&in)}
			for n := range 500 {
				in = uint64(id+1)<<55 | uint64(n)
				if code, err := native.Call(&sig, fn, unsafe.Pointer(&out), args); err != nil || code != 654 || out != in+1 {
					t.Errorf("worker %d call %d got %#x, errno %d, err %v", id, n, out, code, err)
					return
				}
			}
		})
	}
	close(start)
	wg.Wait()
}
