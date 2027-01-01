// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonnative && (amd64 || arm64) && !android

package runtime

import (
	"internal/abi"
	"unsafe"
)

type trogonHandleArgs struct {
	fn, handle    uintptr
	a, b, c, d, e uint32
}

func trogonHandleTrampoline()

// TrogonCallHandle4 invokes a native function with signature
// void(void*, uint32_t, uint32_t, uint32_t, uint32_t).
// The caller must supply a live native code address and an opaque native
// handle. Neither word may contain a Go pointer. The function must return
// normally. It may call back into Go via an initialized callback bridge.
// A missing address or unavailable native runtime returns false without
// making the call. Experimental, available only with the trogonnative tag.
func TrogonCallHandle4(fn, handle uintptr, a, b, c, d uint32) bool {
	// Both supported ABIs ignore unused integer argument registers.
	return trogonCallHandle(fn, handle, a, b, c, d, 0)
}

// TrogonCallHandle5 invokes a native function with signature
// void(void*, uint32_t, uint32_t, uint32_t, int32_t, uint32_t).
// The lifetime and callback requirements are the same as TrogonCallHandle4.
func TrogonCallHandle5(fn, handle uintptr, a, b, c uint32, d int32, e uint32) bool {
	return trogonCallHandle(fn, handle, a, b, c, uint32(d), e)
}

func trogonCallHandle(fn, handle uintptr, a, b, c, d, e uint32) bool {
	if fn == 0 || !iscgo {
		return false
	}
	var args trogonHandleArgs
	args.fn, args.handle = fn, handle
	args.a, args.b, args.c, args.d, args.e = a, b, c, d, e
	// Retain the normal scheduler, stack switch and callback bookkeeping.
	// The trampoline consumes the entire frame before entering native code.
	cgocall(unsafe.Pointer(abi.FuncPCABI0(trogonHandleTrampoline)), unsafe.Pointer(&args))
	return true
}

// TrogonFastHandle is for audited, bounded, nonblocking calls which never
// enter Go. It holds the P and switches to the system stack. Callers own
// the native text and data for the entire call. Prefer runtime/native.
func TrogonFastHandle(fn, handle uintptr, a, b, c, d, e uint32) bool {
	if fn == 0 || !iscgo {
		return false
	}
	args := trogonHandleArgs{fn, handle, a, b, c, d, e}
	asmcgocall(unsafe.Pointer(abi.FuncPCABI0(trogonHandleTrampoline)), unsafe.Pointer(&args))
	return true
}

// TrogonLeaf is an immutable, verified straight-line function. The owner
// must keep the original text mapped and unchanged throughout its use.
type TrogonLeaf struct{ pc uintptr }

// TrogonVerifyLeaf accepts only the platform's small integer instruction
// subset. The caller supplies the exact readable extent through the return.
// Text is trusted native code. This check establishes the calling convention
// restrictions, not memory safety of the caller's native data.
func TrogonVerifyLeaf(fn unsafe.Pointer, size uintptr) (TrogonLeaf, bool) {
	if fn == nil || size == 0 || size > 128 || !iscgo || !trogonLeafCode(unsafe.Slice((*byte)(fn), size)) {
		return TrogonLeaf{}, false
	}
	return TrogonLeaf{uintptr(fn)}, true
}

// Call makes a single register-only jump. The handle must refer to live,
// resident native storage for every memory operand used by the function.
func (l TrogonLeaf) Call(h uintptr, a, b, c, d, e uint32) bool {
	if l.pc == 0 {
		return false
	}
	trogonJumpLeaf(l.pc, h, a, b, c, d, e)
	return true
}

func trogonJumpLeaf(fn, h uintptr, a, b, c, d, e uint32)
