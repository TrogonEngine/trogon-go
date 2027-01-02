// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonnative && !android

#include "go_asm.h"
#include "textflag.h"

// SysV requires two outgoing stack words and 16-byte alignment before CALL.
// Never access the Go frame after a callback could have moved it.
TEXT ·eightEntry(SB), NOSPLIT|NOFRAME, $0-0
	ADJSP $24
	MOVQ EightCall_Entry(DI), R11
	MOVOU EightCall_Args+48(DI), X0
	MOVOU X0, 0(SP)
	MOVQ EightCall_Args+8(DI), SI
	MOVQ EightCall_Args+16(DI), DX
	MOVQ EightCall_Args+24(DI), CX
	MOVQ EightCall_Args+32(DI), R8
	MOVQ EightCall_Args+40(DI), R9
	MOVQ EightCall_Args(DI), DI
	CALL R11
	ADJSP $-24
	RET
