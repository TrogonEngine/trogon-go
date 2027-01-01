//go:build trogonentry && linux && !android && !cgo && (amd64 || arm64)

// Exercise the exported entry in an initialized, cgo-disabled executable.
// The native caller is linked separately. See ../verify-entry.
package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/native"
	"runtime/native/types"
	"runtime/trogonentry"
	"sync/atomic"
	"syscall"
	"unsafe"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

//go:noinline
func grow(n int) int {
	var pad [1024]byte
	pad[n] = byte(n)
	if n == 0 {
		runtime.GC()
		return 0
	}
	return grow(n-1) + int(pad[n])
}

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	mainThread := syscall.Gettid()
	lib, err := native.Open(os.Args[1])
	check(err)
	verifyABI(lib)
	probe, err := lib.BindInt32Arg("exercise")
	check(err)
	resolver, err := lib.Lookup("resolve")
	check(err)
	want, err := lib.Lookup("exercise")
	check(err)
	got, err := lib.ProcAddress(resolver, 0x123456789abcdef0, "x")
	check(err)
	if got != want {
		panic("resolver lost handle or symbol")
	}
	if got, err := lib.ProcAddress(resolver, 0, "x"); err != nil || got != nil {
		panic("expected unsupported command")
	}
	env, err := lib.BindInt32("environment")
	check(err)
	check(os.Setenv("TROGON_NATIVE_TEST", "Y"))
	if got, err := env(); err != nil || got != 'Y' {
		panic("setenv hook failed")
	}
	check(os.Unsetenv("TROGON_NATIVE_TEST"))
	if got, err := env(); err != nil || got != -1 {
		panic("unsetenv hook failed")
	}
	libc, err := native.Open("libc.so.6")
	check(err)
	defer libc.Close()
	getpid, err := libc.BindInt32("getpid")
	check(err)
	exercise := func(ready, want int32) {
		result, err := probe(ready)
		check(err)
		if result != want {
			panic(fmt.Sprintf("exercise(%d) returned %d, want %d", ready, result, want))
		}
	}
	exercise(0, trogonentry.Unavailable)
	var counts [9]atomic.Int32
	handler := func(context unsafe.Pointer, length uintptr) int32 {
		if context == nil {
			panic("test panic containment")
		}
		if length == 1<<33 {
			return -3
		}
		if length != 8 {
			return -4
		}
		req := *(*[2]int32)(context)
		id := req[0]
		thread := syscall.Gettid()
		if id < 0 || id >= int32(len(counts)) || (id == 0) != (thread == mainThread) {
			return -5
		}
		if counts[id].Add(1) == 1 && grow(128) != 128*129/2 {
			return -6
		}
		if lib.Close() != native.ErrBusy {
			return -8
		}
		pid, err := getpid()
		if err != nil || int(pid) != os.Getpid() || syscall.Gettid() != thread {
			return -7
		}
		return id*2 + req[1]
	}
	if trogonentry.Register(nil) || !trogonentry.Register(handler) || trogonentry.Register(handler) {
		panic("registration must succeed exactly once")
	}
	exercise(1, 0)
	out, err := lib.Lookup("output")
	check(err)
	if value, status, err := lib.CallUint32Out(out); err != nil || value != 0xfedcba98 || status != -123 {
		panic("incorrect native output or status")
	}
	for i := range counts {
		want := int32(8)
		if i == 0 {
			want = 2
		}
		if got := counts[i].Load(); got != want {
			panic(fmt.Sprintf("input %d received %d times, want %d", i, got, want))
		}
	}
	check(lib.Close())
	if _, err := probe(1); err != native.ErrClosed {
		panic("called a released symbol")
	}
	fmt.Println("PASS", runtime.GOARCH, "two direct entries, 64 entries from eight pthreads, nested calls, GC, stack growth and panic containment")
}

// Exercise prepared calls against separately compiled C declarations.
func verifyABI(lib *native.Library) {
	lookup := func(name string) unsafe.Pointer {
		p, err := lib.Lookup(name)
		check(err)
		return p
	}
	u, d := types.UInt64TypeDescriptor, types.DoubleTypeDescriptor
	aggregate := func(fields ...*types.TypeDescriptor) *types.TypeDescriptor {
		return &types.TypeDescriptor{Kind: types.StructType, Members: fields}
	}
	var sig types.CallInterface
	call := func(name string, out unsafe.Pointer, args ...unsafe.Pointer) {
		_, err := native.Call(&sig, lookup(name), out, args)
		check(err)
	}
	type pair struct {
		A uint64
		B float64
	}
	shape := aggregate(u, d)
	check(native.Prepare(&sig, types.DefaultCall, shape, []*types.TypeDescriptor{shape, d, u}))
	in, scale, n := pair{1 << 40, 3.5}, 2.5, uint64(13)
	var got pair
	call("mixed", unsafe.Pointer(&got), unsafe.Pointer(&in), unsafe.Pointer(&scale), unsafe.Pointer(&n))
	if got != (pair{1<<40 + 13, 8.75}) {
		panic(fmt.Sprintf("mixed returned %+v", got))
	}
	check(native.Prepare(&sig, types.DefaultCall, aggregate(u, u, u), []*types.TypeDescriptor{u}))
	var triple [3]uint64
	call("large", unsafe.Pointer(&triple), unsafe.Pointer(&n))
	if triple != [3]uint64{13, 14, 15} {
		panic("indirect result")
	}
	call("large", nil, unsafe.Pointer(&n))

	values := [11]uint64{10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	var desc []*types.TypeDescriptor
	var args []unsafe.Pointer
	for i := range values {
		desc = append(desc, u)
		args = append(args, unsafe.Pointer(&values[i]))
	}
	check(native.PrepareVariadic(&sig, types.DefaultCall, 1, u, desc))
	var result uint64
	call("weighted", unsafe.Pointer(&result), args...)
	if result != 385 {
		panic(fmt.Sprintf("variadic returned %d", result))
	}

	check(native.Prepare(&sig, types.DefaultCall, u, []*types.TypeDescriptor{types.PointerTypeDescriptor, u}))
	for i := uint64(0); i < 2000; i++ {
		fn := native.NewCallback(func(v uint64) uint64 { return (i << 32) + v })
		call("invoke", unsafe.Pointer(&result), unsafe.Pointer(&fn), unsafe.Pointer(&n))
		if result != (i<<32)+n {
			panic(fmt.Sprintf("callback %d returned %d", i, result))
		}
	}
	record := lookup("record")
	cmds := []native.BatchCall{{Fn: record, Args: [8]uintptr{1}}, {Fn: record, Args: [8]uintptr{2}}, {Fn: record, Args: [8]uintptr{3}}}
	if native.CallBatch(append(cmds, native.BatchCall{})) == nil {
		panic("accepted nil command")
	}
	check(native.CallBatch(cmds))
	check(native.Prepare(&sig, types.DefaultCall, u, nil))
	call("recorded", unsafe.Pointer(&result))
	if result != 123 {
		panic(fmt.Sprintf("batch produced %d", result))
	}
	fmt.Println("PASS mixed registers, indirect return, variadic stack, 2000 callbacks and ordered batch")
}
