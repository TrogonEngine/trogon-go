// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build linux || darwin || freebsd || netbsd || windows

#include "go_asm.h"
#include "textflag.h"

TEXT ·invoke(SB),NOSPLIT|NOFRAME,$0-0
	SUB	$32, RSP
	STP	(R19, R20), 0(RSP)
	STP	(R29, R30), 16(RSP)
	MOVD	RSP, R20
	MOVD	R0, R19
	MOVD	outbound_Count(R19), R10
	CBZ	R10, launch
	ADD	$15, R10, R11
	AND	$-16, R11
	SUB	R11, RSP
	ADD	$outbound_Stack, R19, R12
	MOVD	RSP, R13
spill:
	MOVD.P	8(R12), R14
	MOVD.P	R14, 8(R13)
	SUB	$8, R10
	CBNZ	R10, spill
launch:
#ifdef GOOS_windows
	MOVW	ZR, 0x68(R18_PLATFORM)
#endif
	MOVD	outbound_PC(R19), R16
	FLDPD	registers_F+0(R19), (F0, F1)
	FLDPD	registers_F+16(R19), (F2, F3)
	FLDPD	registers_F+32(R19), (F4, F5)
	FLDPD	registers_F+48(R19), (F6, F7)
	LDP	0(R19), (R0, R1)
	LDP	16(R19), (R2, R3)
	LDP	32(R19), (R4, R5)
	LDP	48(R19), (R6, R7)
	MOVD	64(R19), R8
	CALL	(R16)
	STP	(R0, R1), 0(R19)
	FSTPD	(F0, F1), registers_F+0(R19)
	FSTPD	(F2, F3), registers_F+16(R19)
#ifdef GOOS_windows
	MOVWU	0x68(R18_PLATFORM), R0
#else
	CALL	tn_errno(SB)
	MOVWU	(R0), R0
#endif
	MOVD	R0, outbound_Error(R19)
	MOVD	R20, RSP
	LDP	0(RSP), (R19, R20)
	LDP	16(RSP), (R29, R30)
	ADD	$32, RSP
	RET

TEXT ·playback(SB),NOSPLIT|NOFRAME,$0-0
	SUB	$96, RSP
	STP	(R19, R20), 64(RSP)
	STP	(R29, R30), 80(RSP)
	LDP	(R0), (R19, R20)
next:
#ifdef GOOS_ios
#define GOOS_darwin
#endif
#ifdef GOOS_darwin
	MOVD	BatchCall_FixedArgs(R19), R10
	CBZ	R10, dispatch
	ADD	$BatchCall_Args, R19, R11
	MOVD	RSP, R12
tail:
	CMP	$8, R10
	BEQ	dispatch
	MOVD	(R11)(R10<<3), R13
	MOVD.P	R13, 8(R12)
	ADD	$1, R10
	JMP	tail
dispatch:
#endif
	MOVD	BatchCall_Fn(R19), R16
	LDP	8(R19), (R0, R1)
	LDP	24(R19), (R2, R3)
	LDP	40(R19), (R4, R5)
	LDP	56(R19), (R6, R7)
	CALL	(R16)
	ADD	$BatchCall__size, R19
	SUB	$1, R20
	CBNZ	R20, next
	LDP	64(RSP), (R19, R20)
	LDP	80(RSP), (R29, R30)
	ADD	$96, RSP
	RET

// Save the frame record above two outgoing words. The adapter
// consumes every argument before a callback can move the Go stack.
TEXT ·invokeVoid(SB),NOSPLIT|NOFRAME,$0-0
	SUB	$32, RSP
	STP	(R29, R30), 16(RSP)
	MOVD	voidFrame_PC(R0), R16
	LDP	voidFrame_Args+64(R0), (R9, R10)
	STP	(R9, R10), 0(RSP)
	LDP	voidFrame_Args+16(R0), (R2, R3)
	LDP	voidFrame_Args+32(R0), (R4, R5)
	LDP	voidFrame_Args+48(R0), (R6, R7)
	LDP	voidFrame_Args(R0), (R0, R1)
#ifdef GOOS_windows
	MOVW	ZR, 0x68(R18_PLATFORM)
	CALL	(R16)
	MOVWU	0x68(R18_PLATFORM), R0
#else
	CALL	(R16)
	CALL	tn_errno(SB)
	MOVWU	(R0), R0
#endif
	LDP	16(RSP), (R29, R30)
	ADD	$32, RSP
	RET
