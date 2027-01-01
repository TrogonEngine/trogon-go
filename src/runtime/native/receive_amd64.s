// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (linux && !android) || darwin || freebsd || netbsd

#include "go_asm.h"
#include "textflag.h"

// MOV EAX,imm32 followed by a near jump. Leave the native caller's
// return address untouched, including on machines with a shadow stack.
TEXT ·callbackTable(SB),NOSPLIT|NOFRAME,$0-0
#define ENTRY(i) BYTE $0xb8; LONG $(i); JMP capture<>(SB)
#include "slots.h"
	UNDEF

TEXT capture<>(SB),NOSPLIT|NOFRAME,$0
	LEAQ	8(SP), R11
	ADJSP	$incoming__size
	MOVQ	DI, 0(SP)
	MOVQ	SI, 8(SP)
	MOVQ	DX, 16(SP)
	MOVQ	CX, 24(SP)
	MOVQ	R8, 32(SP)
	MOVQ	R9, 40(SP)
	MOVQ	X0, registers_F+0(SP)
	MOVQ	X1, registers_F+8(SP)
	MOVQ	X2, registers_F+16(SP)
	MOVQ	X3, registers_F+24(SP)
	MOVQ	X4, registers_F+32(SP)
	MOVQ	X5, registers_F+40(SP)
	MOVQ	X6, registers_F+48(SP)
	MOVQ	X7, registers_F+56(SP)
	MOVQ	R11, incoming_Stack(SP)
	MOVQ	AX, incoming_Slot(SP)
	MOVQ	·receivePC(SB), DI
	MOVQ	SP, SI
	MOVL	$incoming__size, DX
	XORL	CX, CX
	CALL	crosscall2(SB)
	MOVQ	0(SP), AX
	MOVQ	8(SP), DX
	MOVQ	registers_F+0(SP), X0
	MOVQ	registers_F+8(SP), X1
	ADJSP	$-incoming__size
	RET
