// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (linux && !android) || darwin || freebsd || netbsd || windows

#include "go_asm.h"
#include "textflag.h"

// R12 owns the frame across foreign calls. The incoming SP is 8 mod 16.
// The outgoing area includes Microsoft's four home slots when required.
#ifdef GOOS_windows
#define FIRST CX
#define HOME 32
#else
#define FIRST DI
#define HOME 0
#endif

TEXT ·invoke(SB),NOSPLIT|NOFRAME,$0-0
	PUSHQ	R12
	MOVQ	FIRST, R12
	MOVQ	outbound_Count(R12), R10
	LEAQ	(HOME+15)(R10), R11
	ANDQ	$-16, R11
	SUBQ	R11, SP
	TESTQ	R10, R10
	JE	launch
spill:
	SUBQ	$8, R10
	MOVQ	outbound_Stack(R12)(R10*1), AX
	MOVQ	AX, HOME(SP)(R10*1)
	JNE	spill
launch:
	MOVQ	outbound_PC(R12), R11
	MOVQ	registers_F+0(R12), X0
	MOVQ	registers_F+8(R12), X1
	MOVQ	registers_F+16(R12), X2
	MOVQ	registers_F+24(R12), X3
#ifdef GOOS_windows
	MOVQ	0(R12), CX
	MOVQ	8(R12), DX
	MOVQ	16(R12), R8
	MOVQ	24(R12), R9
	MOVQ	0x30(GS), R10
	MOVL	$0, 0x68(R10)
#else
	MOVQ	registers_F+32(R12), X4
	MOVQ	registers_F+40(R12), X5
	MOVQ	registers_F+48(R12), X6
	MOVQ	registers_F+56(R12), X7
	MOVQ	0(R12), DI
	MOVQ	8(R12), SI
	MOVQ	16(R12), DX
	MOVQ	24(R12), CX
	MOVQ	32(R12), R8
	MOVQ	40(R12), R9
	MOVQ	outbound_Vectors(R12), AX
#endif
	CALL	R11
	MOVQ	AX, 0(R12)
	MOVQ	DX, 8(R12)
	MOVQ	X0, registers_F+0(R12)
	MOVQ	X1, registers_F+8(R12)
#ifdef GOOS_windows
	MOVQ	0x30(GS), AX
	MOVL	0x68(AX), AX
#else
	CALL	tn_errno(SB)
	MOVL	(AX), AX
#endif
	MOVQ	AX, outbound_Error(R12)
	MOVQ	outbound_Count(R12), R11
	ADDQ	$(HOME+15), R11
	ANDQ	$-16, R11
	ADDQ	R11, SP
	POPQ	R12
	RET

// The record cursor and exclusive end survive the call in nonvolatile
// registers. No address into the Go stack survives the initial loads.
TEXT ·playback(SB),NOSPLIT|NOFRAME,$0-0
	PUSHQ	R12
	PUSHQ	R13
#ifdef GOOS_windows
	ADJSP	$72
#else
	ADJSP	$24
#endif
	MOVQ	sequence_First(FIRST), R12
	MOVQ	sequence_N(FIRST), R13
	IMULQ	$BatchCall__size, R13
	ADDQ	R12, R13
next:
	MOVQ	BatchCall_Fn(R12), R11
#ifdef GOOS_windows
	MOVQ	8(R12), CX
	MOVQ	16(R12), DX
	MOVQ	24(R12), R8
	MOVQ	32(R12), R9
	MOVQ	40(R12), AX
	MOVQ	AX, 32(SP)
	MOVQ	48(R12), AX
	MOVQ	AX, 40(SP)
	MOVQ	56(R12), AX
	MOVQ	AX, 48(SP)
	MOVQ	64(R12), AX
	MOVQ	AX, 56(SP)
#else
	MOVQ	8(R12), DI
	MOVQ	16(R12), SI
	MOVQ	24(R12), DX
	MOVQ	32(R12), CX
	MOVQ	40(R12), R8
	MOVQ	48(R12), R9
	MOVQ	56(R12), AX
	MOVQ	AX, 0(SP)
	MOVQ	64(R12), AX
	MOVQ	AX, 8(SP)
	XORL	AX, AX
#endif
	CALL	R11
	ADDQ	$BatchCall__size, R12
	CMPQ	R12, R13
	JNE	next
#ifdef GOOS_windows
	ADJSP	$-72
#else
	ADJSP	$-24
#endif
	POPQ	R13
	POPQ	R12
	RET

// Consume the stack frame before entering the target. FIRST is loaded last.
// The fixed frame always has ten initialized words. Copy the last four
// (six on Win64) into the outgoing stack, beyond the Windows home area.
// Any unused trailing slots are ignored by the fixed-signature callee.
#ifdef GOOS_windows
#define VOID_AREA 88
#else
#define VOID_AREA 40
#endif
TEXT ·invokeVoid(SB),NOSPLIT|NOFRAME,$0-0
	ADJSP	$VOID_AREA
	MOVQ	voidFrame_PC(FIRST), R11
	MOVOU	voidFrame_Args+48(FIRST), X0
	MOVOU	voidFrame_Args+64(FIRST), X2
#ifdef GOOS_windows
	MOVOU	voidFrame_Args+32(CX), X1
	MOVOU	X1, 32(SP)
	MOVOU	X0, 48(SP)
	MOVOU	X2, 64(SP)
	MOVQ	voidFrame_Args+8(CX), DX
	MOVQ	voidFrame_Args+16(CX), R8
	MOVQ	voidFrame_Args+24(CX), R9
	MOVQ	voidFrame_Args(CX), CX
	MOVQ	0x30(GS), R10
	MOVL	$0, 0x68(R10)
	CALL	R11
	MOVQ	0x30(GS), AX
	MOVL	0x68(AX), AX
#else
	MOVOU	X0, 0(SP)
	MOVOU	X2, 16(SP)
	MOVQ	voidFrame_Args+8(DI), SI
	MOVQ	voidFrame_Args+16(DI), DX
	MOVQ	voidFrame_Args+24(DI), CX
	MOVQ	voidFrame_Args+32(DI), R8
	MOVQ	voidFrame_Args+40(DI), R9
	MOVQ	voidFrame_Args(DI), DI
	CALL	R11
	CALL	tn_errno(SB)
	MOVL	(AX), AX
#endif
	ADJSP	$-VOID_AREA
	RET
