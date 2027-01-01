// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonnative && !android

#include "go_asm.h"
#include "textflag.h"

// asmcgocall supplies the frame in R0 on the system stack. Consume it
// before the tail call so a callback can move the goroutine stack.
// The AAPCS64 callee reads the low 32 bits of each integer argument.
TEXT runtime·trogonHandleTrampoline(SB),NOSPLIT|NOFRAME,$0-0
	MOVD	trogonHandleArgs_fn(R0), R16
	MOVWU	trogonHandleArgs_a(R0), R1
	MOVWU	trogonHandleArgs_b(R0), R2
	MOVWU	trogonHandleArgs_c(R0), R3
	MOVWU	trogonHandleArgs_d(R0), R4
	MOVWU	trogonHandleArgs_e(R0), R5
	MOVD	trogonHandleArgs_handle(R0), R0
	JMP	(R16)

// Preserve LR and the Go stack. The verified target returns to our caller.
TEXT runtime·trogonJumpLeaf<ABIInternal>(SB), NOSPLIT|NOFRAME, $0-0
    MOVD R0, R16
    MOVD R1, R0
    MOVW R2, R1
    MOVW R3, R2
    MOVW R4, R3
    MOVW R5, R4
    MOVW R6, R5
    JMP (R16)
