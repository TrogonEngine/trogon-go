// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (linux || darwin || freebsd || netbsd) && (amd64 || arm64) && !(android && amd64)

package native

import (
	"errors"
	"internal/abi"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"
)

//go:linkname scalarTransition runtime.cgocall
//go:noescape
func scalarTransition(fn unsafe.Pointer, arg *scalarArgs) int32

func loader()
func scalar()

var (
	loaderPC = codePointer(abi.FuncPCABI0(loader))
	scalarPC = codePointer(abi.FuncPCABI0(scalar))
)

const (
	openOp = iota
	lookupOp
	closeOp
	errorOp
	procOp
	outputOp
)

type request struct {
	op     int
	target unsafe.Pointer
	handle uintptr
	name   *byte
	result unsafe.Pointer
	value  uint32
}

func (r *request) run() int32 {
	return transition(loaderPC, unsafe.Pointer(r))
}

func cstring(s string) (*byte, error) {
	if len(s) == 0 {
		return nil, errors.New("native: empty name")
	}
	for i := 0; i < len(s); i++ {
		if s[i] == 0 {
			return nil, errors.New("native: embedded NUL")
		}
	}
	buf := make([]byte, len(s)+1)
	copy(buf, s)
	return &buf[0], nil
}

// Keep dlerror and the corresponding operation on the same OS thread.
// Copy the message before that thread can be reused.
func (r *request) checked(action string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	e := request{op: errorOp}
	e.run()
	rc := r.run()
	if r.op == closeOp && rc == 0 || r.op != closeOp && r.result != nil {
		return nil
	}
	e.run()
	if e.result == nil {
		return errors.New("native: " + action + " returned no address")
	}
	n := 0
	for *(*byte)(unsafe.Add(e.result, n)) != 0 {
		n++
	}
	return errors.New("native: " + action + ": " + string(unsafe.Slice((*byte)(e.result), n)))
}

var (
	ErrClosed = errors.New("native: library closed")
	ErrBusy   = errors.New("native: library in use")
)

// Library owns one dlopen reference. Copies share its lifetime.
type Library struct{ m *module }

type module struct {
	handle unsafe.Pointer
	users  atomic.Int64 // -1 while closing or closed
}

// Open loads a shared object with RTLD_NOW and local symbol visibility.
// Use an absolute path for application libraries or a trusted system soname.
func Open(path string) (*Library, error) {
	name, err := cstring(path)
	if err != nil {
		return nil, err
	}
	r := request{op: openOp, name: name, handle: localFlags}
	if err := r.checked("open " + path); err != nil {
		return nil, err
	}
	return &Library{&module{handle: r.result}}, nil
}

func (m *module) acquire() bool {
	if m == nil {
		return false
	}
	for {
		n := m.users.Load()
		if n < 0 {
			return false
		}
		if m.users.CompareAndSwap(n, n+1) {
			return true
		}
	}
}

// Close drops the library reference. It returns ErrBusy during a call,
// including a reentrant close from that call's callback. The caller must
// first stop all native workers and users of borrowed addresses.
func (l Library) Close() error {
	m := l.m
	if m == nil {
		return ErrClosed
	}
	if !m.users.CompareAndSwap(0, -1) {
		if m.users.Load() < 0 {
			return ErrClosed
		}
		return ErrBusy
	}
	r := request{op: closeOp, target: m.handle}
	return r.checked("close")
}

// Lookup returns a borrowed native address. The caller must serialize
// Close against use of the address. Prefer typed bindings where available.
func (l Library) Lookup(symbol string) (unsafe.Pointer, error) {
	if !l.m.acquire() {
		return nil, ErrClosed
	}
	defer l.m.users.Add(-1)
	name, err := cstring(symbol)
	if err != nil {
		return nil, err
	}
	r := request{op: lookupOp, handle: uintptr(l.m.handle), name: name}
	if err := r.checked("lookup " + symbol); err != nil {
		return nil, err
	}
	return r.result, nil
}

// ProcAddress invokes a Vulkan-style void *(*)(void *, const char *) resolver.
// fn must belong to this library or its driver. The opaque native handle
// may be zero. The returned address is borrowed and may be nil when the
// driver does not support the name. No Go pointer may be retained.
func (l Library) ProcAddress(fn unsafe.Pointer, handle uintptr, symbol string) (unsafe.Pointer, error) {
	if !l.m.acquire() {
		return nil, ErrClosed
	}
	defer l.m.users.Add(-1)
	if fn == nil {
		return nil, errors.New("native: nil resolver")
	}
	name, err := cstring(symbol)
	if err != nil {
		return nil, err
	}
	r := request{op: procOp, target: fn, handle: handle, name: name}
	r.run()
	return r.result, nil
}

// CallUint32Out calls int32_t f(uint32_t *out), returning the output and
// signed status separately. fn must be a live native function with this
// signature from the library or its driver. The zero-initialized output
// lives on the native stack and the callee must not retain its address.
func (l Library) CallUint32Out(fn unsafe.Pointer) (value uint32, status int32, err error) {
	if !l.m.acquire() {
		return 0, 0, ErrClosed
	}
	defer l.m.users.Add(-1)
	if fn == nil {
		return 0, 0, errors.New("native: nil function")
	}
	r := request{op: outputOp, target: fn}
	status = r.run()
	return r.value, status, nil
}

// The scalar trampoline consumes the whole frame before the tail jump.
// A callback may relocate the caller's stack without leaving a stale
// result pointer. The native int32 result returns in the ABI result register.
type scalarArgs struct {
	fn  unsafe.Pointer
	arg int32
}

func (m *module) call(fn unsafe.Pointer, arg int32) (int32, error) {
	if !m.acquire() {
		return 0, ErrClosed
	}
	defer m.users.Add(-1)
	a := scalarArgs{fn, arg}
	return scalarTransition(scalarPC, &a), nil
}

// BindInt32 binds int32_t f(void). Both ABIs ignore unused argument registers.
func (l Library) BindInt32(symbol string) (func() (int32, error), error) {
	fn, err := l.Lookup(symbol)
	if err != nil {
		return nil, err
	}
	return func() (int32, error) { return l.m.call(fn, 0) }, nil
}

// BindInt32Arg binds int32_t f(int32_t). The caller verifies the signature.
func (l Library) BindInt32Arg(symbol string) (func(int32) (int32, error), error) {
	fn, err := l.Lookup(symbol)
	if err != nil {
		return nil, err
	}
	return func(arg int32) (int32, error) { return l.m.call(fn, arg) }, nil
}

// Each SDK provider owns one dlopen reference per name. Never hold a lock
// across dlopen, which can re-enter Go through a library constructor.
var providers sync.Map // string -> unsafe.Pointer

// LoadLibrary opens a process-lifetime provider for SDK dispatch tables.
// On Unix drivers may retain callbacks and use cached procedure addresses
// after a subsystem shuts down. Use Open for a closeable library instead.
func LoadLibrary(path string) (unsafe.Pointer, error) {
	if h, ok := providers.Load(path); ok {
		return h.(unsafe.Pointer), nil
	}
	name, err := cstring(path)
	if err != nil {
		return nil, err
	}
	r := request{op: openOp, handle: providerFlags, name: name}
	if err := r.checked("load " + path); err != nil {
		return nil, err
	}
	actual, loaded := providers.LoadOrStore(path, r.result)
	if loaded {
		// Drop the extra reference acquired by a concurrent opener.
		release := request{op: closeOp, target: r.result}
		if err := release.checked("close duplicate provider"); err != nil {
			return nil, err
		}
	}
	return actual.(unsafe.Pointer), nil
}

// GetSymbol resolves a native address. A nil handle selects the default
// process search scope, which has different encodings on ELF and Darwin.
func GetSymbol(handle unsafe.Pointer, symbol string) (unsafe.Pointer, error) {
	name, err := cstring(symbol)
	if err != nil {
		return nil, err
	}
	h := uintptr(handle)
	if h == 0 {
		h = defaultScope
	}
	r := request{op: lookupOp, handle: h, name: name}
	if err := r.checked("lookup " + symbol); err != nil {
		return nil, err
	}
	return r.result, nil
}

// FreeLibrary leaves Unix SDK providers loaded for process lifetime.
func FreeLibrary(unsafe.Pointer) error { return nil }
