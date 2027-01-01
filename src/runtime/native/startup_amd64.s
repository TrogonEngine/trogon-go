// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cgo && (linux || darwin || freebsd || netbsd) && !android

#include "go_asm.h"
#include "textflag.h"
#include "../cgo/abi_amd64.h"

// All functions below are entered on a native stack using System V.
// No Go call is safe on a new pthread until setg has installed its TLS.
TEXT trogonNativeInit(SB),NOSPLIT|NOFRAME,$0
	MOVQ	SI, ·setg(SB)
#ifndef GOOS_netbsd
	ADJSP	$8
	MOVQ	DI, (SP)
	CALL	stackBase<>(SB)
	MOVQ	(SP), DI
	MOVQ	AX, stackBounds_lo(DI)
	ADJSP	$-8
#endif
	RET

TEXT trogonNativeBounds(SB),NOSPLIT|NOFRAME,$0
	ADJSP	$8
	MOVQ	DI, (SP)
	CALL	stackBase<>(SB)
	MOVQ	(SP), DI
	MOVQ	AX, stackBounds_lo(DI)
	MOVQ	DX, stackBounds_hi(DI)
	ADJSP	$-8
	RET

#ifdef GOOS_ios
#define GOOS_darwin
#endif
#ifdef GOOS_android
#define USE_LINUX_MASK
#endif
#ifdef GOOS_linux
#define USE_LINUX_MASK
#endif
#ifdef USE_LINUX_MASK
#define SETMASK 2
#else
#define SETMASK 3
#endif

// Return [base, limit) in AX and DX.
// Reserve 128 aligned bytes for pthread_attr_t and two output words.
TEXT stackBase<>(SB),NOSPLIT|NOFRAME,$0
#ifdef GOOS_darwin
	ADJSP	$8
	CALL	tn_self(SB)
	MOVQ	AX, DI
	CALL	tn_top(SB)
	MOVQ	AX, (SP)
	CALL	tn_self(SB)
	MOVQ	AX, DI
	CALL	tn_size(SB)
	MOVQ	(SP), DX
	NEGQ	AX
	ADDQ	DX, AX
	ADJSP	$-8
	RET
#else
#ifdef GOOS_netbsd
 // No portable query for an existing thread. Ask Go to estimate
 // foreign stack bounds. A new pthread uses the default size below.
	XORL	AX, AX
	XORL	DX, DX
	RET
#else
	ADJSP	$152
	MOVQ	SP, DI
	CALL	tn_attrinit(SB)
	TESTL	AX, AX
	JNE	fail
	CALL	tn_self(SB)
	MOVQ	AX, DI
	MOVQ	SP, SI
	CALL	tn_getattr(SB)
	TESTL	AX, AX
	JNE	fail
	MOVQ	SP, DI
	LEAQ	128(SP), SI
	LEAQ	136(SP), DX
	CALL	tn_stack(SB)
	TESTL	AX, AX
	JNE	fail
	MOVQ	SP, DI
	CALL	tn_destroy(SB)
	MOVQ	128(SP), AX
	MOVQ	136(SP), DX
	ADDQ	AX, DX
	ADJSP	$-152
	RET
fail:
	CALL	tn_abort(SB)
	UD2

#endif
#endif

// Block signals until the new thread has a runtime signal stack. Reserve
// space for two masks of up to 128 bytes.
TEXT trogonNativeStart(SB),NOSPLIT|NOFRAME,$0
	ADJSP	$280
	MOVQ	DI, 256(SP)
	MOVL	$16, DI
	CALL	tn_malloc(SB)
	TESTQ	AX, AX
	JE	fail
	MOVQ	256(SP), DI
	MOVQ	threadStart_g0(DI), CX
	MOVQ	CX, (AX)
	MOVQ	threadStart_fn(DI), CX
	MOVQ	CX, 8(AX)
	MOVQ	AX, 256(SP)
	MOVQ	SP, DI
#ifdef USE_LINUX_MASK
	CALL	tn_fill(SB)
#else
	MOVQ	$-1, (SP)
	MOVQ	$-1, 8(SP)
#endif
	MOVL	$SETMASK, DI // SIG_SETMASK
	MOVQ	SP, SI
	LEAQ	128(SP), DX
	CALL	tn_mask(SB)
	TESTL	AX, AX
	JNE	fail
#ifdef GOOS_darwin
	MOVQ	SP, DI
	CALL	tn_attrinit(SB)
	TESTL	AX, AX
	JNE	fail
	CALL	tn_self(SB)
	MOVQ	AX, DI
	CALL	tn_size(SB)
	MOVQ	AX, SI
	MOVQ	SP, DI
	CALL	tn_setsize(SB)
	TESTL	AX, AX
	JNE	fail
	MOVQ	SP, SI
#else
	XORL	SI, SI
#endif
	LEAQ	264(SP), DI
	MOVQ	$threadEntry<>(SB), DX
	MOVQ	256(SP), CX
	CALL	tn_create(SB)
	TESTL	AX, AX
	JNE	fail
#ifdef GOOS_darwin
	MOVQ	SP, DI
	CALL	tn_destroy(SB)
#endif
	MOVQ	264(SP), DI
	CALL	tn_detach(SB)
	TESTL	AX, AX
	JNE	fail
	MOVL	$SETMASK, DI
	LEAQ	128(SP), SI
	XORL	DX, DX
	CALL	tn_mask(SB)
	TESTL	AX, AX
	JNE	fail
	ADJSP	$-280
	RET
fail:
	CALL	tn_abort(SB)
	UD2

TEXT threadEntry<>(SB),NOSPLIT|NOFRAME,$0
	PUSH_REGS_HOST_TO_ABI0()
	ADJSP	$8
	MOVQ	(DI), BX
	MOVQ	8(DI), R12
	CALL	tn_free(SB)
#ifdef GOOS_netbsd
	ADJSP	$144
	MOVQ	$0, (SP)
	MOVQ	$0, 8(SP)
	MOVQ	$4, 16(SP)
	MOVQ	SP, DI
	XORL	SI, SI
	CALL	tn_altstack(SB)
	TESTL	AX, AX
	JNE	badattr
	MOVQ	SP, DI
	CALL	tn_attrinit(SB)
	TESTL	AX, AX
	JNE	badattr
	MOVQ	SP, DI
	LEAQ	128(SP), SI
	CALL	tn_defaultsize(SB)
	TESTL	AX, AX
	JNE	badattr
	MOVQ	SP, DI
	CALL	tn_destroy(SB)
	MOVQ	128(SP), CX
	ADJSP	$-144
#else
	CALL	stackBase<>(SB)
	MOVQ	SP, CX
	SUBQ	AX, CX
#endif
	MOVQ	BX, DI
	MOVQ	CX, stackBounds_hi(DI) // mstart0 consumes size with lo == 0
	MOVQ	·setg(SB), AX
	CALL	AX
	CALL	R12
	XORL	AX, AX
	ADJSP	$-8
	POP_REGS_HOST_TO_ABI0()
	RET

#ifdef GOOS_netbsd
badattr:
	CALL	tn_abort(SB)
	UNDEF
#endif

TEXT trogonNativeSetenv(SB),NOSPLIT|NOFRAME,$0
	MOVQ	8(DI), SI
	MOVQ	(DI), DI
	MOVL	$1, DX
	JMP	tn_setenv(SB)

TEXT trogonNativeUnsetenv(SB),NOSPLIT|NOFRAME,$0
	MOVQ	(DI), DI
	JMP	tn_unsetenv(SB)

TEXT trogonNativeReady(SB),NOSPLIT|NOFRAME,$0
	RET

// Same register save area and ABI0 argument layout as runtime/cgo/asm_amd64.s.
TEXT crosscall2(SB),NOSPLIT|NOFRAME,$0
	PUSH_REGS_HOST_TO_ABI0()
	ADJSP	$24
	MOVQ	DI, 0(SP)
	MOVQ	SI, 8(SP)
	MOVQ	CX, 16(SP)
	CALL	runtime·cgocallback(SB)
	ADJSP	$-24
	POP_REGS_HOST_TO_ABI0()
	RET
