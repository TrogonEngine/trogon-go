// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonnative && !android

#include "go_asm.h"
#include "textflag.h"

// Entered from asmcgocall on the system stack. Load DI last. A callback
// can move the goroutine stack once control reaches the native function.
// Tail-jump to preserve the System V stack alignment and return address.
TEXT runtime·trogonHandleTrampoline(SB),NOSPLIT|NOFRAME,$0-0
	MOVQ	trogonHandleArgs_fn(DI), AX
	MOVL	trogonHandleArgs_a(DI), SI
	MOVL	trogonHandleArgs_b(DI), DX
	MOVL	trogonHandleArgs_c(DI), CX
	MOVL	trogonHandleArgs_d(DI), R8
	MOVL	trogonHandleArgs_e(DI), R9
	MOVQ	trogonHandleArgs_handle(DI), DI
	JMP	AX

// Go ABIInternal AX,BX,CX,DI,SI,R8,R9 to SysV DI,SI,DX,CX,R8,R9.
// Verified targets cannot adjust SP or write BP, R14, X15 or other
// preserved registers. RET returns directly to the Go call site.
TEXT runtime·trogonJumpLeaf<ABIInternal>(SB), NOSPLIT|NOFRAME, $0-0
    MOVL DI, DX
    MOVQ BX, DI
    MOVL CX, R10
    MOVL SI, CX
    MOVL R10, SI
    JMP AX
