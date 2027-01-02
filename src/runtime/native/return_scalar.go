// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonscalar && (linux || darwin || freebsd || netbsd || windows) && (amd64 || arm64) && !(android && amd64)

package native

import (
	"internal/abi"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

// Fixed integer signatures can use a smaller pooled frame. The adapter
// writes its scalar result over Args[0] and returns the OS error through
// the runtime. The frame must remain off the movable goroutine stack.
type scalarFrame struct {
	Args [8]uintptr
	PC   uintptr
}

func invokeScalar()

var scalarResultPC = codePointer(abi.FuncPCABI0(invokeScalar))
var scalarFrames = sync.Pool{New: func() any { return new(scalarFrame) }}

// Copy into the caller's storage only after a potential callback returns.
func (p *program) callWord(fn, dst unsafe.Pointer, args []unsafe.Pointer) syscall.Errno {
	frame := scalarFrames.Get().(*scalarFrame)
	frame.Args = [8]uintptr{}
	frame.PC = uintptr(fn)
	p.packWords(frame.Args[:], args)
	code := transition(scalarResultPC, unsafe.Pointer(frame))
	if dst != nil {
		if p.result.size == 4 {
			*(*uint32)(dst) = uint32(frame.Args[0])
		} else {
			*(*uintptr)(dst) = frame.Args[0]
		}
	}
	runtime.KeepAlive(fn)
	runtime.KeepAlive(args)
	runtime.KeepAlive(dst)
	scalarFrames.Put(frame)
	return syscall.Errno(uint32(code))
}
