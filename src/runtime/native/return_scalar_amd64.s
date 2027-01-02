// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonscalar && ((linux && !android) || darwin || freebsd || netbsd || windows)

#include "go_asm.h"
#include "textflag.h"

// R12 owns the frame across foreign calls. The incoming SP is 8 mod 16.
// The outgoing area includes Microsoft's four home slots when required.
#ifdef GOOS_windows
#define FIRST CX
#else
#define FIRST DI
#endif

// A fixed scalar result never requires HFA, vector or spill handling.
// Preserve the pooled frame across callbacks and return errno in AX.
TEXT ·invokeScalar(SB),NOSPLIT|NOFRAME,$0-0
	PUSHQ R12
	MOVQ FIRST, R12
	MOVQ scalarFrame_PC(R12), R11
#ifdef GOOS_windows
	ADJSP $32
	MOVQ scalarFrame_Args(R12), CX
	MOVQ scalarFrame_Args+8(R12), DX
	MOVQ scalarFrame_Args+16(R12), R8
	MOVQ scalarFrame_Args+24(R12), R9
	MOVQ 0x30(GS), R10
	MOVL $0, 0x68(R10)
#else
	MOVQ scalarFrame_Args(R12), DI
	MOVQ scalarFrame_Args+8(R12), SI
	MOVQ scalarFrame_Args+16(R12), DX
	MOVQ scalarFrame_Args+24(R12), CX
	MOVQ scalarFrame_Args+32(R12), R8
	MOVQ scalarFrame_Args+40(R12), R9
	XORL AX, AX
#endif
	CALL R11
	MOVQ AX, scalarFrame_Args(R12)
#ifdef GOOS_windows
	MOVQ 0x30(GS), AX
	MOVL 0x68(AX), AX
	ADJSP $-32
#else
	CALL tn_errno(SB)
	MOVL (AX), AX
#endif
	POPQ R12
	RET
