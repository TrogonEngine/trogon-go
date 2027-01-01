// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonentry && linux && !android && !cgo

#include "go_asm.h"
#include "textflag.h"

// System V. The incoming stack has a return address, so a 24-byte frame
// aligns SP for crosscall2(dispatchPC, frame, sizeof(frame), 0).
TEXT TrogonEntry(SB),NOSPLIT|NOFRAME,$0
	MOVQ	·entryPC(SB), AX
	TESTQ	AX, AX
	JZ	unavailable
	ADJSP	$entryFrame__size
	MOVQ	DI, entryFrame_context(SP)
	MOVQ	SI, entryFrame_length(SP)
	MOVQ	AX, DI
	MOVQ	SP, SI
	MOVL	$entryFrame__size, DX
	XORL	CX, CX
	CALL	crosscall2(SB)
	MOVL	entryFrame_status(SP), AX
	ADJSP	$-entryFrame__size
	RET
unavailable:
	MOVL	$-1, AX
	RET
