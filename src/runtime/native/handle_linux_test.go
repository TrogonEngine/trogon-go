// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonnative && !android && !cgo && (amd64 || arm64)

package native_test

import (
	"debug/elf"
	"os"
	"runtime"
	"runtime/native"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"unsafe"
)

type fixture struct {
	lib     *native.Library
	symbols map[string]uintptr
}

func openModes(t testing.TB) fixture {
	t.Helper()
	path := os.Getenv("TROGON_MODES_LIBRARY")
	if path == "" {
		t.Skip("run trogon/verify-modes for the separate native fixture")
	}
	file, err := elf.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	symbols, err := file.DynamicSymbols()
	if err != nil {
		t.Fatal(err)
	}
	lib, err := native.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := lib.Close(); err != nil && err != native.ErrClosed {
			t.Error(err)
		}
	})
	f := fixture{lib, make(map[string]uintptr)}
	for _, s := range symbols {
		f.symbols[s.Name] = uintptr(s.Size)
	}
	return f
}

func (f fixture) addr(t testing.TB, name string) unsafe.Pointer {
	t.Helper()
	p, err := f.lib.Lookup(name)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func (f fixture) bind(t testing.TB, m native.Mode) (native.Handle4, native.Handle5) {
	t.Helper()
	var n4, n5 uintptr
	if m == native.Direct {
		n4, n5 = f.symbols["leaf4"], f.symbols["leaf5"]
	}
	a, err := native.BindHandle4(f.addr(t, "leaf4"), m, n4)
	if err != nil {
		t.Fatalf("leaf4 mode %v: %v", m, err)
	}
	b, err := native.BindHandle5(f.addr(t, "leaf5"), m, n5)
	if err != nil {
		t.Fatalf("leaf5 mode %v: %v", m, err)
	}
	return a, b
}

func TestModeContracts(t *testing.T) {
	var zero4 native.Handle4
	var zero5 native.Handle5
	if zero4.Call(0, 0, 0, 0, 0) || zero5.Call(0, 0, 0, 0, 0, 0) {
		t.Fatal("zero handle ran")
	}
	if _, err := native.RunScope(nil, [6]uintptr{}); err == nil {
		t.Fatal("nil scope")
	}
	if _, err := native.BindHandle4(nil, native.Safe, 0); err == nil {
		t.Fatal("nil target")
	}
	cb := native.NewCallback(func(h, a, b, c, d uintptr) uintptr { return 0 })
	p := *(*unsafe.Pointer)(unsafe.Pointer(&cb))
	for _, mode := range []native.Mode{native.Fast, native.Direct, 255} {
		if _, err := native.BindHandle4(p, mode, 0); err == nil {
			t.Errorf("accepted callback in mode %d", mode)
		}
	}
	// Reject every possible single byte in place of a return except RET.
	var storage [40]uint32
	bad := unsafe.Pointer(&storage[0])
	for i := 0; i < 256; i++ {
		storage[0] = uint32(i)
		_, err := native.BindHandle4(bad, native.Direct, 1)
		if err == nil && !(runtime.GOARCH == "amd64" && i == 0xc3) {
			t.Fatalf("accepted byte %#x", i)
		}
	}
	for _, n := range []uintptr{0, 129, ^uintptr(0)} {
		if _, err := native.BindHandle4(bad, native.Direct, n); err == nil {
			t.Fatalf("invalid size %d", n)
		}
	}
	if runtime.GOARCH == "amd64" {
		for _, seq := range [][]byte{
			{0xff, 0xd0, 0xc3}, {0x48, 0x89, 0xc4, 0xc3}, {0x49, 0x89, 0xc6, 0xc3},
			{0x48, 0x89, 0xc7, 0xc3}, {0x48, 0x89, 0x04, 0x24, 0xc3}, {0xeb, 0xfe, 0xc3},
			{0x41, 0x89, 0x07, 0xc3}, {0x40, 0x40, 0xc3}, {0x89, 0x47, 0xc3}, {0xc3, 0xc3},
		} {
			if _, err := native.BindHandle5(unsafe.Pointer(&seq[0]), native.Direct, uintptr(len(seq))); err == nil {
				t.Errorf("accepted %x", seq)
			}
		}
	} else {
		for _, ins := range []uint32{0xd63f0200, 0x14000000, 0xf90003e1, 0x8b02003c, 0x8b020020, 0x910003ff, 0xd4000001, 0xd65f03c0} {
			seq := [2]uint32{ins, 0xd65f03c0}
			if _, err := native.BindHandle5(unsafe.Pointer(&seq[0]), native.Direct, 8); err == nil {
				t.Errorf("accepted %#x", ins)
			}
		}
	}
}

func TestModeArguments(t *testing.T) {
	f := openModes(t)
	p := (*uint64)(f.addr(t, "counter"))
	h := uintptr(unsafe.Pointer(p))
	for _, m := range []native.Mode{native.Safe, native.Fast, native.Direct} {
		four, five := f.bind(t, m)
		*p = 0
		if !four.Call(h, 0xffffffff, 2, 3, 4) || *p != 8 {
			t.Fatalf("mode %d, args4 = %d", m, *p)
		}
		if !five.Call(h, 1, 2, 3, -7, 0x80000000) || *p != 8+0x7fffffff {
			t.Fatalf("mode %d, args5 = %d", m, *p)
		}
		if n := testing.AllocsPerRun(1000, func() { four.Call(h, 1, 2, 3, 4); five.Call(h, 1, 2, 3, -4, 5) }); n != 0 {
			t.Errorf("mode %d allocated %g", m, n)
		}
	}
	pc := f.addr(t, "stack4")
	if _, err := native.BindHandle4(pc, native.Direct, f.symbols["stack4"]); err == nil {
		t.Fatal("accepted native frame on Go stack")
	}
	fast, err := native.BindHandle4(pc, native.Fast, 0)
	if err != nil || !fast.Call(h, 1, 2, 3, 4) || *p != 10 {
		t.Fatal(err, *p)
	}
	if _, err := native.BindHandle4(pc, native.Safe, 1); err == nil {
		t.Fatal("accepted unexpected extent")
	}
}

func TestModeRegisterOrder(t *testing.T) {
	f := openModes(t)
	p := (*uint32)(f.addr(t, "counter"))
	values := [...]uint32{0xf0000001, 2, 0xc0000003, 0xfffffffc, 5}
	for _, mode := range []native.Mode{native.Safe, native.Fast, native.Direct} {
		for i, suffix := range "abcde" {
			symbol := "slot_" + string(suffix)
			var size uintptr
			if mode == native.Direct {
				size = f.symbols[symbol]
			}
			fn, err := f.lib.BindHandle5(symbol, mode, size)
			if err != nil {
				t.Fatal(err)
			}
			*p = 0
			if !fn.Call(uintptr(unsafe.Pointer(p)), values[0], values[1], values[2], int32(values[3]), values[4]) || *p != values[i] {
				t.Fatalf("mode %d %s got %#x, want %#x", mode, symbol, *p, values[i])
			}
		}
	}
}

func TestModeScopeReentry(t *testing.T) {
	f := openModes(t)
	p := (*uint64)(f.addr(t, "counter"))
	*p = 0
	entry, err := f.lib.BindScope("render")
	if err != nil {
		t.Fatal(err)
	}
	args := [6]uintptr{0, uintptr(unsafe.Pointer(p)), uintptr(f.addr(t, "ordered4")), uintptr(f.addr(t, "ordered5")), 8, 2}
	// Each callback observes the preceding operation before deciding whether
	// to continue. Stop after three draws, with a nested native scope and GC.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	tid := syscall.Gettid()
	var n uintptr
	var failed bool
	args[0] = native.NewCallback(func(i uintptr) uintptr {
		if i != n || i >= 4 || *p != [4]uint64{0, 4, 45, 454}[i] || syscall.Gettid() != tid {
			failed = true
			return 0
		}
		n++
		if status, err := entry.Run([6]uintptr{}); err != nil || status != -17 {
			failed = true
		}
		if modeGrow(80) != 3240 || f.lib.Close() != native.ErrBusy {
			failed = true
		}
		if i == 3 {
			return 0
		}
		return 1
	})
	status, err := entry.Run(args)
	if err != nil || status != -23 || failed || n != 4 || *p != 454 || syscall.Gettid() != tid {
		t.Fatalf("status=%d err=%v failed=%t callbacks=%d value=%d", status, err, failed, n, *p)
	}
}

//go:noinline
func modeGrow(n int) int {
	var pad [1024]byte
	pad[n] = byte(n)
	if n == 0 {
		runtime.GC()
		return 0
	}
	return modeGrow(n-1) + int(pad[n])
}

// A competing close must fail even when a callback parks the calling
// goroutine and lets another goroutine run GC on the only processor.
func TestModeConcurrentClose(t *testing.T) {
	f := openModes(t)
	scope, err := f.lib.BindScope("render")
	if err != nil {
		t.Fatal(err)
	}
	entered, resume := make(chan struct{}), make(chan struct{})
	callback := native.NewCallback(func(i uintptr) uintptr {
		close(entered)
		<-resume
		return 1
	})
	p := (*uint64)(f.addr(t, "counter"))
	*p = 0
	args := [6]uintptr{callback, uintptr(unsafe.Pointer(p)), uintptr(f.addr(t, "ordered4")), 0, 1, 0}
	closed := make(chan error, 1)
	go func() {
		<-entered
		runtime.GC()
		closed <- f.lib.Close()
		close(resume)
	}()
	status, err := scope.Run(args)
	if err != nil || status != 37 || *p != 4 {
		t.Fatal(status, err, *p)
	}
	if err := <-closed; err != native.ErrBusy {
		t.Fatal(err)
	}
	if err := f.lib.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestModeConcurrentGC(t *testing.T) {
	f := openModes(t)
	counters := (*[32]uint64)(f.addr(t, "counters"))
	const workers = 12
	const iterations = 20000
	var wg sync.WaitGroup
	var failed atomic.Bool
	start := make(chan struct{})
	for i := range workers {
		four, five := f.bind(t, native.Mode(i%3))
		wg.Go(func() {
			h := uintptr(unsafe.Pointer(&counters[i]))
			counters[i] = 0
			<-start
			for j := range iterations {
				if !four.Call(h, 1, 2, 3, 4) || !five.Call(h, 1, 2, 3, -1, 5) {
					failed.Store(true)
				}
				if j%1024 == 0 {
					runtime.Gosched()
				}
			}
		})
	}
	close(start)
	for range 8 {
		runtime.GC()
	}
	wg.Wait()
	if failed.Load() {
		t.Fatal("dispatch failed")
	}
	for i := range workers {
		if counters[i] != iterations*20 {
			t.Errorf("worker %d got %d", i, counters[i])
		}
	}
}

func BenchmarkHandleModes(b *testing.B) {
	f := openModes(b)
	p := (*uint64)(f.addr(b, "counter"))
	h := uintptr(unsafe.Pointer(p))
	raw, err := f.lib.BindScope("baseline")
	if err != nil {
		b.Fatal(err)
	}
	pc := uintptr(f.addr(b, "leaf4"))
	b.Run("raw", func(b *testing.B) {
		*p = 0
		b.ReportAllocs()
		b.ResetTimer()
		status, err := raw.Run([6]uintptr{pc, h, uintptr(b.N)})
		b.StopTimer()
		if err != nil || status != 0 || *p != 4*uint64(b.N) {
			b.Fatal(err, status, *p)
		}
	})
	leaf, ok := runtime.TrogonVerifyLeaf(f.addr(b, "leaf4"), f.symbols["leaf4"])
	if !ok {
		b.Fatal("unverified leaf")
	}
	b.Run("leaf", func(b *testing.B) {
		*p = 0
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			if !leaf.Call(h, 3, 1, 0, 0, 0) {
				b.Fatal("leaf call failed")
			}
		}
		b.StopTimer()
		if *p != 4*uint64(b.N) {
			b.Fatal(*p)
		}
	})
	for m, name := range []string{"safe", "fast", "direct"} {
		four, _ := f.bind(b, native.Mode(m))
		b.Run(name, func(b *testing.B) {
			*p = 0
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				if !four.Call(h, 3, 1, 0, 0) {
					b.Fatal("call failed")
				}
			}
			b.StopTimer()
			if *p != 4*uint64(b.N) {
				b.Fatal(*p)
			}
		})
	}
}

func TestModeOwnedLifetime(t *testing.T) {
	f := openModes(t)
	scope, err := f.lib.BindScope("render")
	if err != nil {
		t.Fatal(err)
	}
	direct, err := f.lib.BindHandle4("leaf4", native.Direct, f.symbols["leaf4"])
	if err != nil {
		t.Fatal(err)
	}
	fast, err := f.lib.BindHandle5("leaf5", native.Fast, 0)
	if err != nil {
		t.Fatal(err)
	}
	p := (*uint64)(f.addr(t, "counter"))
	*p = 0
	h := uintptr(unsafe.Pointer(p))
	if !direct.Call(h, 1, 2, 3, 4) || !fast.Call(h, 1, 2, 3, -1, 5) || *p != 20 {
		t.Fatal("owned handles")
	}
	if err := f.lib.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := scope.Run([6]uintptr{}); err != native.ErrClosed {
		t.Fatal(err)
	}
	if direct.Call(h, 1, 2, 3, 4) || fast.Call(h, 1, 2, 3, -1, 5) {
		t.Fatal("called stale handle")
	}
	if _, err := f.lib.BindScope("render"); err != native.ErrClosed {
		t.Fatal(err)
	}
}
