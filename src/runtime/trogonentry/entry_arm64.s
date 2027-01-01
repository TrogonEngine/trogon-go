// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonentry && linux && !android && !cgo

#include "go_asm.h"
#include "textflag.h"

// AAPCS64. Keep the native return address above the argument frame
// and the stack aligned to 16 bytes across the call to crosscall2.
TEXT TrogonEntry(SB),NOSPLIT|NOFRAME,$0
	MOVD	$·entryPC(SB), R9
	LDAR	(R9), R9
	CBZ	R9, unavailable
	SUB	$32, RSP
	MOVD	R30, 24(RSP)
	MOVD	R0, entryFrame_context(RSP)
	MOVD	R1, entryFrame_length(RSP)
	MOVD	R9, R0
	MOVD	RSP, R1
	MOVD	$entryFrame__size, R2
	MOVD	ZR, R3
	BL	crosscall2(SB)
	MOVW	entryFrame_status(RSP), R0
	MOVD	24(RSP), R30
	ADD	$32, RSP
	RET
unavailable:
	MOVD	$-1, R0
	RET
