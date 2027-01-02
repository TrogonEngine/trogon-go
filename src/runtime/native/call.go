// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (linux || darwin || windows || freebsd || netbsd) && (amd64 || arm64) && !(android && amd64)

// Package native binds native shared libraries and calls their entry points
// using the platform ABI. The caller must verify native type signatures,
// keep borrowed data alive and pin Go memory retained by native code.
package native

import (
	"errors"
	"runtime"
	"runtime/native/types"
	"syscall"
	"unsafe"
)

// Prepare validates a fixed signature. The descriptors must remain immutable
// for the lifetime of the prepared signature.
func Prepare(dst *types.CallInterface, abi types.CallingConvention, result *types.TypeDescriptor, args []*types.TypeDescriptor) error {
	return PrepareVariadic(dst, abi, 0, result, args)
}

// PrepareVariadic includes all argument types, with fixed leading parameters.
// Apple ARM64 passes the remaining arguments on the stack.
func PrepareVariadic(dst *types.CallInterface, abi types.CallingConvention, fixed int, result *types.TypeDescriptor, args []*types.TypeDescriptor) error {
	if dst == nil || result == nil || fixed < 0 || fixed > len(args) {
		return errors.New("native: invalid signature or fixed argument count")
	}
	return compile(dst, abi, fixed, result, args)
}

// Call reads a pointer to storage for each argument (including pointer
// arguments) and writes the result into dst. The OS error is meaningful
// only on native failure. A non-nil Go error signals a binding failure.
func Call(sig *types.CallInterface, fn, dst unsafe.Pointer, args []unsafe.Pointer) (syscall.Errno, error) {
	if sig == nil || fn == nil || len(args) != len(sig.ArgTypes) || sig.ArgCount != len(args) || uint(sig.FixedArgCount) > uint(len(args)) {
		return 0, errors.New("native: invalid call target or argument count")
	}
	p, ok := sig.Program.(*program)
	if !ok || !p.matchesHeader(sig) {
		return 0, errors.New("native: unprepared or modified signature")
	}
	for i, ptr := range args {
		if ptr == nil || sig.ArgTypes[i] == nil {
			return 0, errors.New("native: missing argument type or storage")
		}
		if sig.ArgTypes[i] != p.types[i] {
			return 0, errors.New("native: unprepared or modified signature")
		}
	}
	if p.voidWords {
		return runVoid(p, fn, args), nil
	}
	return run(p, fn, dst, args)
}

// BatchCall is an 80-byte replay record. Only integer and opaque pointer
// arguments are supported. FixedArgs is zero for non-variadic commands.
type BatchCall struct {
	Fn        unsafe.Pointer
	Args      [8]uintptr
	FixedArgs int
}

// CallBatch replays the list in order during one system stack transition.
// The caller owns all native resources and pointers in Args through return.
func CallBatch(calls []BatchCall) error {
	if len(calls) == 0 {
		return nil
	}
	for i := range calls {
		if calls[i].Fn == nil || uint(calls[i].FixedArgs) > 8 {
			return errors.New("native: invalid replay command")
		}
	}
	var pin runtime.Pinner
	pin.Pin(&calls[0])
	replay(&calls[0], len(calls))
	pin.Unpin()
	runtime.KeepAlive(calls)
	return nil
}
