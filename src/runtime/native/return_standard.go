// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !trogonscalar && (linux || darwin || freebsd || netbsd || windows) && (amd64 || arm64) && !(android && amd64)

package native

import (
	"runtime"
	"syscall"
	"unsafe"
)

// The return register and OS error need separate storage. Keep the
// pooled frame stable through callbacks and copy the scalar into dst
// only after returning to Go, when the caller's stack may have moved.
func (p *program) callWord(fn, dst unsafe.Pointer, args []unsafe.Pointer) syscall.Errno {
	frame := frames.Get().(*outbound)
	frame.Reg = registers{}
	frame.PC, frame.Count, frame.Vectors = uintptr(fn), 0, 0
	p.packWords(frame.Reg.I[:], args)
	transition(invokePC, unsafe.Pointer(frame))
	if dst != nil {
		if p.result.size == 4 {
			*(*uint32)(dst) = uint32(frame.Reg.I[0])
		} else {
			*(*uintptr)(dst) = frame.Reg.I[0]
		}
	}
	code := syscall.Errno(frame.Error)
	runtime.KeepAlive(fn)
	runtime.KeepAlive(args)
	runtime.KeepAlive(dst)
	frames.Put(frame)
	return code
}
