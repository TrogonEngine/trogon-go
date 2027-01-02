// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (linux || darwin || freebsd || netbsd || windows) && (amd64 || arm64) && !(android && amd64)

package native

import (
	"internal/abi"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

// Frames live off the goroutine stack. A reentrant callback can grow or
// shrink that stack while the driver still holds the address of the frame.
// Only the used prefix of Stack is transferred to the foreign stack.
type outbound struct {
	Reg                       registers
	Stack                     [stackCapacity]byte
	PC, Count, Vectors, Error uintptr
}

var frames = sync.Pool{New: func() any { return new(outbound) }}

func moveBytes(to, from unsafe.Pointer, n uintptr) {
	copy(unsafe.Slice((*byte)(to), n), unsafe.Slice((*byte)(from), n))
}
func writeValue(base unsafe.Pointer, v valuePlan, ptr unsafe.Pointer) {
	for _, part := range v.parts {
		dest := unsafe.Add(base, part.location)
		if v.indirect {
			*(*uintptr)(dest) = uintptr(ptr)
			continue
		}
		from := unsafe.Add(ptr, part.offset)
		if part.location < fpBase && part.width < 8 {
			// Write directly into the frame. Taking the address of a
			// temporary word allocates under strict checkptr instrumentation.
			word := (*uintptr)(dest)
			switch {
			case v.signed && part.width == 1:
				*word = uintptr(*(*int8)(from))
			case v.signed && part.width == 2:
				*word = uintptr(*(*int16)(from))
			case v.signed && part.width == 4:
				*word = uintptr(*(*int32)(from))
			default:
				*word = 0
				moveBytes(dest, from, part.width)
			}
		} else {
			moveBytes(dest, from, part.width)
		}
	}
}
func readValue(to unsafe.Pointer, v valuePlan, reg *registers, stack unsafe.Pointer) {
	for _, part := range v.parts {
		var src unsafe.Pointer
		if part.location >= spillBase {
			src = unsafe.Add(stack, part.location-spillBase)
		} else {
			src = unsafe.Add(unsafe.Pointer(reg), part.location)
		}
		if v.indirect {
			moveBytes(to, *(*unsafe.Pointer)(src), v.size)
		} else {
			moveBytes(unsafe.Add(to, part.offset), src, part.width)
		}
	}
}

func invokeVoid()
func invoke()
func playback()

var (
	voidPC     = codePointer(abi.FuncPCABI0(invokeVoid))
	invokePC   = codePointer(abi.FuncPCABI0(invoke))
	playbackPC = codePointer(abi.FuncPCABI0(playback))
)

// codePointer reinterprets a static assembly entry for runtime.cgocall.
// pc must be an ABI0 text address, never a Go data address.
func codePointer(pc uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&pc))
}

// Keep loader and outbound frames on the heap. Native code may still
// access them after a callback moves the goroutine stack.
//
//go:linkname transition runtime.cgocall
func transition(fn, arg unsafe.Pointer) int32

// The scalar, scope and playback trampolines consume their entire input
// before calling foreign code. Typed frame pointers keep these synchronous
// calls allocation-free even with strict pointer instrumentation.
//
//go:linkname playbackTransition runtime.cgocall
//go:noescape
func playbackTransition(fn unsafe.Pointer, arg *sequence) int32

// Keep the capacity in sync with invokeVoid on both architectures.
const maxVoidWords = 10

// A fixed void call using at most ten integer words needs no result storage.
// The trampoline reads this entire frame before the foreign call and
// returns the thread error through the transition's 32-bit result. It must
// never access the frame after a callback could have moved the Go stack.
type voidFrame struct {
	PC   uintptr
	Args [maxVoidWords]uintptr
}

//go:linkname voidTransition runtime.cgocall
//go:noescape
func voidTransition(fn unsafe.Pointer, arg *voidFrame) int32

func (p *program) packWords(words []uintptr, args []unsafe.Pointer) {
	for i, ptr := range args {
		switch p.widths[i] {
		case 4:
			words[i] = uintptr(*(*uint32)(ptr))
		case -4:
			words[i] = uintptr(*(*int32)(ptr))
		default:
			words[i] = *(*uintptr)(ptr)
		}
	}
}

func (p *program) callVoid(fn unsafe.Pointer, args []unsafe.Pointer) syscall.Errno {
	f := voidFrame{PC: uintptr(fn)}
	p.packWords(f.Args[:], args)
	code := voidTransition(voidPC, &f)
	runtime.KeepAlive(fn)
	runtime.KeepAlive(args)
	return syscall.Errno(uint32(code))
}

// Keep user storage reachable even though native registers are untyped.
// Passing through these variables ensures addresses supplied by ordinary
// callers escape before any pointer values are copied into the frame.
var run = invokeProgram
var runVoid = (*program).callVoid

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

func invokeProgram(p *program, fn, dst unsafe.Pointer, args []unsafe.Pointer) (syscall.Errno, error) {
	if p.wordResult {
		return p.callWord(fn, dst, args), nil
	}
	frame := frames.Get().(*outbound)
	frame.Reg = registers{}
	clear(frame.Stack[:p.stack])
	frame.PC, frame.Count, frame.Vectors = uintptr(fn), p.stack, p.vectors
	if p.result.indirect {
		if dst == nil {
			dst = unsafe.Pointer(unsafe.SliceData(make([]byte, p.result.size)))
		}
		writeValue(unsafe.Pointer(frame), p.result, dst)
	}
	var copies [][]byte
	if p.wordsOnly {
		p.packWords(frame.Reg.I[:], args)
	} else {
		for i, v := range p.in {
			ptr := args[i]
			if v.indirect {
				// A by-value argument passed by address may be modified by the callee.
				buf := make([]byte, v.size)
				copies = append(copies, buf)
				moveBytes(unsafe.Pointer(&buf[0]), ptr, v.size)
				ptr = unsafe.Pointer(&buf[0])
			}
			writeValue(unsafe.Pointer(frame), v, ptr)
		}
	}
	transition(invokePC, unsafe.Pointer(frame))
	if dst != nil && !p.result.indirect {
		readValue(dst, p.result, &frame.Reg, nil)
	}
	code := syscall.Errno(frame.Error)
	runtime.KeepAlive(copies)
	runtime.KeepAlive(fn)
	runtime.KeepAlive(args)
	runtime.KeepAlive(dst)
	frames.Put(frame)
	return code, nil
}

type sequence struct {
	First *BatchCall
	N     int
}

func replay(first *BatchCall, n int) {
	seq := sequence{first, n}
	// playback consumes both fields before executing the first command.
	playbackTransition(playbackPC, &seq)
}

// ClosureFunc sees one pointer to storage per argument. The result pointer
// is nil for void. None of the storage may be retained after returning.
type ClosureFunc func(unsafe.Pointer, []unsafe.Pointer)
