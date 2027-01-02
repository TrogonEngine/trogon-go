// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (linux || darwin || freebsd || netbsd || windows) && (amd64 || arm64) && !(android && amd64)

package native

import (
	"errors"
	"runtime"
	"runtime/native/types"
	"unsafe"
)

type descriptor = types.TypeDescriptor

var (
	ErrTooManyArguments   = errors.New("native: call exceeds the register and stack budget")
	ErrClosureUnsupported = errors.New("native: typed closures unavailable")
	ErrCallbackLimit      = errors.New("native: no callback slots left")
)

type InvalidCallInterfaceError struct {
	Field, Reason string
	Index         int
}

func (e *InvalidCallInterfaceError) Error() string { return "native: " + e.Field + ": " + e.Reason }

type CallingConventionError struct {
	Convention       int
	Platform, Reason string
}

func (e *CallingConventionError) Error() string { return "native: " + e.Platform + ": " + e.Reason }
func (e *CallingConventionError) Unwrap() error { return types.ErrUnsupportedCallingConvention }

type TypeValidationError struct {
	TypeName string
	Kind     int
	Reason   string
	Index    int
}

func (e *TypeValidationError) Error() string { return "native: " + e.TypeName + ": " + e.Reason }
func (e *TypeValidationError) Unwrap() error { return types.ErrInvalidTypeDefinition }

const (
	arm           = runtime.GOARCH == "arm64"
	windows       = runtime.GOOS == "windows"
	apple         = runtime.GOOS == "darwin" || runtime.GOOS == "ios"
	win64         = windows && !arm
	stackCapacity = 1024
)

// The same byte offsets drive outbound calls and the inverse operation
// on callback entry. The ninth integer slot is AAPCS64's result address.
type registers struct {
	I [9]uintptr
	F [8]uint64
}

const fpBase = unsafe.Offsetof(registers{}.F)
const spillBase = unsafe.Sizeof(registers{})

type transfer struct {
	offset, location, width uintptr
}
type valuePlan struct {
	size             uintptr
	signed, indirect bool
	parts            []transfer
}
type program struct {
	// Consecutive integer words. Fixed void signatures may also use
	// a contiguous suffix on the native stack. A negative width requests sign extension.
	wordResult     bool // scalar result in the first integer register
	wordsOnly      bool
	voidWords      bool // fixed signature that needs no return storage
	widths         [maxVoidWords]int8
	convention     types.CallingConvention
	fixed          int
	result         valuePlan
	in             []valuePlan
	types          []*descriptor
	output         *descriptor
	stack, vectors uintptr
}

func (p *program) matchesHeader(s *types.CallInterface) bool {
	return p != nil && p.fixed == s.FixedArgCount && p.convention == s.Convention &&
		p.output == s.ReturnType && len(p.types) == len(s.ArgTypes)
}

func (p *program) matches(s *types.CallInterface) bool {
	if !p.matchesHeader(s) {
		return false
	}
	for i, t := range p.types {
		if t != s.ArgTypes[i] {
			return false
		}
	}
	return true
}

func round(v, a uintptr) uintptr { return (v + a - 1) & ^(a - 1) }

type shape struct {
	size, align uintptr
	// Each bit marks the first byte of an integer field among the first 16 bytes.
	integer uint16
	// Homogeneous floating aggregates consist of 1..4 identical lanes.
	lane uintptr
}

func layout(t *descriptor, depth int, budget *int) (shape, bool) {
	if t == nil || depth > 256 || *budget <= 0 {
		return shape{}, false
	}
	*budget--
	if t.Kind != types.StructType {
		var n uintptr
		switch t.Kind {
		case types.UInt8Type, types.SInt8Type:
			n = 1
		case types.UInt16Type, types.SInt16Type:
			n = 2
		case types.IntType, types.UInt32Type, types.SInt32Type, types.FloatType:
			n = 4
		case types.UInt64Type, types.SInt64Type, types.DoubleType, types.PointerType:
			n = 8
		default:
			return shape{}, false
		}
		v := shape{size: n, align: n, integer: 1}
		if t.Kind == types.FloatType || t.Kind == types.DoubleType {
			v.integer = 0
			v.lane = n
		}
		return v, t.Size == n && t.Alignment == n && len(t.Members) == 0
	}
	if len(t.Members) == 0 {
		return shape{}, false
	}
	var v shape
	for i, m := range t.Members {
		child, ok := layout(m, depth+1, budget)
		if !ok {
			return shape{}, false
		}
		start := round(v.size, child.align)
		v.size = start + child.size
		if v.size > 1<<30 {
			return shape{}, false
		}
		v.align = max(v.align, child.align)
		if i == 0 {
			v.lane = child.lane
		} else if child.lane != v.lane {
			v.lane = 0
		}
		if start < 16 {
			v.integer |= child.integer << start
		}
	}
	v.size = round(v.size, v.align)
	if v.lane != 0 && v.size/v.lane > 4 {
		v.lane = 0
	}
	return v, (t.Alignment == 0 || t.Alignment == v.align) && (t.Size == 0 || t.Size == v.size)
}

func wordRegisters() int {
	if arm {
		return 8
	}
	if win64 {
		return 4
	}
	return 6
}

type cursor struct{ i, f, stack uintptr }

func (c *cursor) place(t *descriptor, s shape, result, variadic, tail bool) valuePlan {
	v := valuePlan{size: s.size, signed: t.Kind == types.SInt8Type || t.Kind == types.SInt16Type || t.Kind == types.SInt32Type || t.Kind == types.IntType}
	add := func(off, loc, n uintptr) { v.parts = append(v.parts, transfer{off, loc, n}) }
	n, a := s.size, s.align
	// System V copies a MEMORY-class argument onto the caller's stack.
	// Its result uses a hidden pointer. Windows x64 and ARM64 also use
	// caller-owned temporaries for certain by-value arguments.
	hfa := arm && s.lane != 0 && !(windows && variadic)
	byAddress := (arm || result) && n > 16 && !hfa
	if win64 {
		byAddress = n != 1 && n != 2 && n != 4 && n != 8
	}
	if byAddress {
		v.indirect = true
		if result {
			if arm {
				add(0, 64, 8)
			} else {
				add(0, 0, 8)
			}
			return v
		}
		n, a = 8, 8
		s.integer, s.lane = 1, 0
	}
	spill := func() {
		space := n
		if !arm || !apple || tail {
			a = max(8, a)
			space = round(n, 8)
		}
		c.stack = round(c.stack, a)
		add(0, spillBase+c.stack, n)
		c.stack += space
	}
	switch {
	case win64:
		if c.i >= 4 {
			spill()
			break
		}
		slot := 8 * c.i
		c.i++
		if s.lane != 0 && t.Kind != types.StructType {
			add(0, fpBase+slot, n)
			if variadic {
				add(0, slot, n)
			}
		} else {
			add(0, slot, n)
		}
	case !arm && n > 16:
		spill()
	case arm && apple && tail:
		spill()
	case hfa:
		lanes := n / s.lane
		if c.f+lanes > 8 {
			c.f = 8
			spill()
			break
		}
		for j := uintptr(0); j < lanes; j++ {
			add(j*s.lane, fpBase+8*c.f, s.lane)
			c.f++
		}
	case arm:
		count := (n + 7) / 8
		if c.i+count > 8 {
			c.i = 8
			spill()
			break
		}
		add(0, 8*c.i, n)
		c.i += count
	default:
		// System V requires the whole aggregate to fit or the allocation
		// is rolled back and the entire value goes in the outgoing stack.
		trial := *c
		for off := uintptr(0); off < n; off += 8 {
			loc := 8 * trial.i
			if byte(s.integer>>off) == 0 {
				loc = fpBase + 8*trial.f
				trial.f++
			} else {
				trial.i++
			}
			add(off, loc, min(8, n-off))
		}
		if trial.i > 6 || trial.f > 8 {
			v.parts = nil
			spill()
		} else {
			*c = trial
		}
	}
	return v
}

func resultFlags(t *descriptor, v valuePlan) int {
	if v.indirect {
		return types.ReturnViaPointer
	}
	if t.Kind == types.StructType {
		if arm && v.parts[0].location == fpBase && len(v.parts) > 1 {
			return types.ReturnHFA2 << (len(v.parts) - 2)
		}
		if len(v.parts) == 2 {
			flag := types.ReturnStRaxRdx
			if v.parts[0].location >= fpBase {
				flag += 2
			}
			if v.parts[1].location >= fpBase {
				flag++
			}
			return flag
		}
		if v.parts[0].location >= fpBase {
			if v.parts[0].width == 4 {
				return types.ReturnInXMM32
			}
			return types.ReturnInXMM64
		}
		return types.ReturnInt64
	}
	return [...]int{types.ReturnVoid, types.ReturnSInt32, types.ReturnInXMM32, types.ReturnInXMM64, types.ReturnUInt8, types.ReturnSInt8, types.ReturnUInt16, types.ReturnSInt16, types.ReturnUInt32, types.ReturnSInt32, types.ReturnInt64, types.ReturnInt64, 0, types.ReturnInt64}[t.Kind]
}

func compile(dst *types.CallInterface, cc types.CallingConvention, fixed int, out *descriptor, args []*descriptor) error {
	if cc == types.DefaultCall {
		cc = types.DefaultConvention()
	}
	if cc != types.DefaultConvention() && !(windows && cc == types.GnuWindowsCallingConvention) {
		return &CallingConventionError{int(cc), runtime.GOOS + "/" + runtime.GOARCH, "unsupported calling convention"}
	}
	if len(args) > stackCapacity/8+16 {
		return ErrTooManyArguments
	}
	p := &program{fixed: fixed, convention: cc, output: out, types: append([]*descriptor(nil), args...)}
	var cur cursor
	budget := 65536
	if out.Kind != types.VoidType {
		s, ok := layout(out, 0, &budget)
		if !ok {
			return &TypeValidationError{"result", int(out.Kind), "invalid layout", -1}
		}
		p.result = (&cursor{}).place(out, s, true, false, false)
		if p.result.indirect && !arm {
			cur.i++
		}
	} else if len(out.Members) != 0 {
		return types.ErrInvalidTypeDefinition
	}
	fixedVoid := fixed == 0 && out.Kind == types.VoidType
	p.wordsOnly = !p.result.indirect && len(args) <= len(p.widths)
	for i, t := range args {
		if t == nil {
			return &InvalidCallInterfaceError{"args", "nil type", i}
		}
		s, ok := layout(t, 0, &budget)
		if !ok {
			return &TypeValidationError{"argument", int(t.Kind), "invalid layout", i}
		}
		tail := fixed > 0 && i >= fixed
		if tail && (t.Kind == types.FloatType || t.Kind != types.StructType && s.size < 4) {
			return &TypeValidationError{"argument", int(t.Kind), "variadic values require C promotion", i}
		}
		v := cur.place(t, s, false, fixed > 0, tail)
		if cur.stack > stackCapacity {
			return ErrTooManyArguments
		}
		// Reject non-word tails before computing offsets. An unchecked
		// integer index can alias the first floating-point register.
		// Apple ARM64 packs stack arguments at their natural alignment.
		if i >= wordRegisters() && (!fixedVoid || arm && apple || s.integer == 0 || t.Kind == types.StructType) {
			p.wordsOnly = false
		}
		if p.wordsOnly {
			want := uintptr(i) * 8
			if i >= wordRegisters() {
				want = spillBase + uintptr(i-wordRegisters())*8
			}
			if v.indirect || len(v.parts) != 1 || v.parts[0].location != want || v.size != 4 && v.size != 8 {
				p.wordsOnly = false
			} else {
				p.widths[i] = int8(v.size)
				if v.size == 4 && v.signed {
					p.widths[i] = -4
				}
			}
		}
		p.in = append(p.in, v)
	}
	p.stack = round(cur.stack, 8)
	p.voidWords = p.wordsOnly && fixedVoid
	p.wordResult = p.wordsOnly && fixed == 0 && out.Kind != types.StructType &&
		len(p.result.parts) == 1 && p.result.parts[0].location == 0 &&
		(p.result.size == 4 || p.result.size == 8)
	p.vectors = cur.f
	*dst = types.CallInterface{Convention: cc, ArgCount: len(args), ArgTypes: append([]*descriptor(nil), args...), ReturnType: out, Flags: resultFlags(out, p.result), StackBytes: p.stack, FixedArgCount: fixed, Program: p}
	return nil
}
