// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonscalar && (linux || darwin || freebsd || netbsd || windows)

#include "go_asm.h"
#include "textflag.h"

// Only fixed integer register arguments and one integer result.
TEXT ·invokeScalar(SB),NOSPLIT|NOFRAME,$0-0
	SUB $32, RSP
	MOVD R19, 0(RSP)
	STP (R29, R30), 16(RSP)
	MOVD R0, R19
	MOVD scalarFrame_PC(R19), R16
	LDP scalarFrame_Args(R19), (R0, R1)
	LDP scalarFrame_Args+16(R19), (R2, R3)
	LDP scalarFrame_Args+32(R19), (R4, R5)
	LDP scalarFrame_Args+48(R19), (R6, R7)
#ifdef GOOS_windows
	MOVW ZR, 0x68(R18_PLATFORM)
#endif
	CALL (R16)
	MOVD R0, scalarFrame_Args(R19)
#ifdef GOOS_windows
	MOVWU 0x68(R18_PLATFORM), R0
#else
	CALL tn_errno(SB)
	MOVWU (R0), R0
#endif
	MOVD 0(RSP), R19
	LDP 16(RSP), (R29, R30)
	ADD $32, RSP
	RET
