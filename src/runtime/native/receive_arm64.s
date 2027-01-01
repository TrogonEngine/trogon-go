// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build linux || darwin || freebsd || netbsd

#include "go_asm.h"
#include "textflag.h"

// MOVZ X17,#index followed by a branch preserves the host LR.
TEXT ·callbackTable(SB),NOSPLIT|NOFRAME,$0-0
#define ENTRY(i) WORD $(0xd2800011 | ((i)<<5)); JMP capture<>(SB)
#include "slots.h"
	UNDEF

TEXT capture<>(SB),NOSPLIT|NOFRAME,$0
	MOVD	RSP, R9
	SUB	$160, RSP
	STP	(R0, R1), 0(RSP)
	STP	(R2, R3), 16(RSP)
	STP	(R4, R5), 32(RSP)
	STP	(R6, R7), 48(RSP)
	MOVD	R8, 64(RSP)
	FSTPD	(F0, F1), registers_F+0(RSP)
	FSTPD	(F2, F3), registers_F+16(RSP)
	FSTPD	(F4, F5), registers_F+32(RSP)
	FSTPD	(F6, F7), registers_F+48(RSP)
	MOVD	R9, incoming_Stack(RSP)
	MOVD	R17, incoming_Slot(RSP)
	MOVD	R30, 152(RSP)
	MOVD	·receivePC(SB), R0
	MOVD	RSP, R1
	MOVD	$incoming__size, R2
	MOVD	ZR, R3
	CALL	crosscall2(SB)
	LDP	0(RSP), (R0, R1)
	FLDPD	registers_F+0(RSP), (F0, F1)
	FLDPD	registers_F+16(RSP), (F2, F3)
	MOVD	152(RSP), R30
	ADD	$160, RSP
	RET
