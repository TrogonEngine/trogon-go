// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonnative && !android && (amd64 || arm64)

package native

import (
	"internal/abi"
	"unsafe"
)

// EightCall is an unchecked frame for fixed void functions with up to
// eight integer or pointer words. Follow the lifetime rules of VoidCall.
// The entry must not require errno or variadic argument handling.
type EightCall struct {
	Entry unsafe.Pointer
	Args  [8]uintptr
}

func eightEntry()

var eightPC = codePointer(abi.FuncPCABI0(eightEntry))

//go:linkname eightTransition runtime.cgocall
//go:noescape
func eightTransition(fn unsafe.Pointer, frame *EightCall) int32

// Invoke performs one scheduler-aware call, returning false for a nil entry.
func (c *EightCall) Invoke() bool {
	if c.Entry == nil {
		return false
	}
	eightTransition(eightPC, c)
	return true
}
