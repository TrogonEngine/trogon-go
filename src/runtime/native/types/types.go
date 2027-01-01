// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package types describes native values independently of Go's memory layout.
// Prepare computes a host-specific transfer program from these declarations.
package types

import (
	"errors"
	"runtime"
)

type CallingConvention int

const (
	DefaultCall CallingConvention = iota
	UnixCallingConvention
	WindowsCallingConvention
	GnuWindowsCallingConvention
	CDecl   = UnixCallingConvention
	StdCall = WindowsCallingConvention
)

func RuntimeEnvironment() (string, string) { return runtime.GOOS, runtime.GOARCH }
func DefaultConvention() CallingConvention {
	if runtime.GOOS == "windows" {
		return WindowsCallingConvention
	}
	return UnixCallingConvention
}

type TypeKind int

const (
	VoidType TypeKind = iota
	IntType
	FloatType
	DoubleType
	UInt8Type
	SInt8Type
	UInt16Type
	SInt16Type
	UInt32Type
	SInt32Type
	UInt64Type
	SInt64Type
	StructType
	PointerType
)

// Members lists fields in declaration order. Leave the size and alignment
// zero to request the natural layout of a C struct.
type TypeDescriptor struct {
	Size, Alignment uintptr
	Kind            TypeKind
	Members         []*TypeDescriptor
}

func scalar(k TypeKind, n uintptr) *TypeDescriptor {
	return &TypeDescriptor{Kind: k, Size: n, Alignment: n}
}

var (
	PointerTypeDescriptor = scalar(PointerType, 8)
	VoidTypeDescriptor    = scalar(VoidType, 1)
	FloatTypeDescriptor   = scalar(FloatType, 4)
	DoubleTypeDescriptor  = scalar(DoubleType, 8)
	IntTypeDescriptor     = scalar(IntType, 4)
	SInt8TypeDescriptor   = scalar(SInt8Type, 1)
	SInt16TypeDescriptor  = scalar(SInt16Type, 2)
	SInt32TypeDescriptor  = scalar(SInt32Type, 4)
	SInt64TypeDescriptor  = scalar(SInt64Type, 8)
	UInt8TypeDescriptor   = scalar(UInt8Type, 1)
	UInt16TypeDescriptor  = scalar(UInt16Type, 2)
	UInt32TypeDescriptor  = scalar(UInt32Type, 4)
	UInt64TypeDescriptor  = scalar(UInt64Type, 8)
)

// A CallInterface is immutable after successful preparation. Program is
// opaque to callers. Copies of a prepared interface share its program.
type CallInterface struct {
	Convention    CallingConvention
	ArgCount      int
	ArgTypes      []*TypeDescriptor
	ReturnType    *TypeDescriptor
	Flags         int
	StackBytes    uintptr
	FixedArgCount int
	Program       any
}

const (
	ReturnVoid = iota
	ReturnUInt8
	ReturnUInt16
	ReturnUInt32
	ReturnSInt8
	ReturnSInt16
	ReturnSInt32
	ReturnInt64
	ReturnInXMM32
	ReturnInXMM64
	ReturnStRaxRdx
	ReturnStRaxXmm0
	ReturnStXmm0Rax
	ReturnStXmm0Xmm1
	ReturnViaPointer = 1024
	ReturnHFA2       = 2048
	ReturnHFA3       = 4096
	ReturnHFA4       = 8192
)

var (
	ErrUnsupportedArchitecture      = errors.New("native: unknown CPU")
	ErrUnsupportedCallingConvention = errors.New("native: convention unavailable on this host")
	ErrInvalidTypeDefinition        = errors.New("native: invalid value layout")
	ErrUnsupportedReturnType        = errors.New("native: invalid result layout")
)
