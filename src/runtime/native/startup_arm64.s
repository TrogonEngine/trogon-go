// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cgo && (linux || darwin || freebsd || netbsd)

#include "go_asm.h"
#include "textflag.h"
#include "../cgo/abi_arm64.h"

// AAPCS64 on a native stack. No Go code until the TLS setter has run.
TEXT trogonNativeInit(SB),NOSPLIT|NOFRAME,$0
	MOVD	R1, ·setg(SB)
#ifndef GOOS_netbsd
	SUB	$16, RSP
	STP	(R0, R30), (RSP)
	BL	stackBase<>(SB)
	LDP	(RSP), (R1, R30)
	MOVD	R0, stackBounds_lo(R1)
	ADD	$16, RSP
#endif
	RET

TEXT trogonNativeBounds(SB),NOSPLIT|NOFRAME,$0
	SUB	$16, RSP
	STP	(R0, R30), (RSP)
	BL	stackBase<>(SB)
	LDP	(RSP), (R2, R30)
	STP	(R0, R1), (R2)
	ADD	$16, RSP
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

// Return [base, limit) in R0 and R1.
// 128 bytes for pthread_attr_t followed by address and size.
TEXT stackBase<>(SB),NOSPLIT|NOFRAME,$0
#ifdef GOOS_darwin
	SUB	$16, RSP
	MOVD	R30, 8(RSP)
	CALL	tn_self(SB)
	CALL	tn_top(SB)
	MOVD	R0, 0(RSP)
	CALL	tn_self(SB)
	CALL	tn_size(SB)
	LDP	(RSP), (R1, R30)
	SUB	R0, R1, R0
	ADD	$16, RSP
	RET
#else
#ifdef GOOS_netbsd
	MOVD	ZR, R0
	MOVD	ZR, R1
	RET
#else
	SUB	$160, RSP
	MOVD	R30, 152(RSP)
	MOVD	RSP, R0
	BL	tn_attrinit(SB)
	CBNZW	R0, fail
	BL	tn_self(SB)
	MOVD	RSP, R1
	BL	tn_getattr(SB)
	CBNZW	R0, fail
	MOVD	RSP, R0
	ADD	$128, RSP, R1
	ADD	$136, RSP, R2
	BL	tn_stack(SB)
	CBNZW	R0, fail
	MOVD	RSP, R0
	BL	tn_destroy(SB)
	LDP	128(RSP), (R0, R1)
	ADD	R0, R1, R1
	MOVD	152(RSP), R30
	ADD	$160, RSP
	RET
fail:
	BL	tn_abort(SB)
	UNDEF

// Preserve the parent's mask and block signals in the child until
// mstart installs the signal stack. Each glibc sigset_t is 128 bytes.
#endif
#endif

TEXT trogonNativeStart(SB),NOSPLIT|NOFRAME,$0
	SUB	$288, RSP
	STP	(R0, R30), 256(RSP)
	MOVD	$16, R0
	BL	tn_malloc(SB)
	CBZ	R0, fail
	MOVD	256(RSP), R1
	MOVD	threadStart_g0(R1), R2
	MOVD	threadStart_fn(R1), R3
	STP	(R2, R3), (R0)
	MOVD	R0, 256(RSP)
	MOVD	RSP, R0
#ifdef USE_LINUX_MASK
	BL	tn_fill(SB)
#else
	MOVD	$-1, R1
	STP	(R1, R1), (RSP)
#endif
	MOVD	$SETMASK, R0 // SIG_SETMASK
	MOVD	RSP, R1
	ADD	$128, RSP, R2
	BL	tn_mask(SB)
	CBNZW	R0, fail
#ifdef GOOS_darwin
	MOVD	RSP, R0
	CALL	tn_attrinit(SB)
	CBNZW	R0, fail
	CALL	tn_self(SB)
	CALL	tn_size(SB)
	MOVD	R0, R1
	MOVD	RSP, R0
	CALL	tn_setsize(SB)
	CBNZW	R0, fail
	MOVD	RSP, R1
#else
	MOVD	ZR, R1
#endif
	ADD	$272, RSP, R0
	MOVD	$threadEntry<>(SB), R2
	MOVD	256(RSP), R3
	BL	tn_create(SB)
	CBNZW	R0, fail
#ifdef GOOS_darwin
	MOVD	RSP, R0
	CALL	tn_destroy(SB)
#endif
	MOVD	272(RSP), R0
	BL	tn_detach(SB)
	CBNZW	R0, fail
	MOVD	$SETMASK, R0
	ADD	$128, RSP, R1
	MOVD	ZR, R2
	BL	tn_mask(SB)
	CBNZW	R0, fail
	MOVD	264(RSP), R30
	ADD	$288, RSP
	RET
fail:
	BL	tn_abort(SB)
	UNDEF

TEXT threadEntry<>(SB),NOSPLIT|NOFRAME,$0
	SUB	$160, RSP
	SAVE_R19_TO_R28(0)
	SAVE_F8_TO_F15(80)
	STP	(R29, R30), 144(RSP)
	LDP	(R0), (R19, R20)
	BL	tn_free(SB)
#ifdef GOOS_netbsd
	SUB	$144, RSP
	STP	(ZR, ZR), (RSP)
	MOVD	$4, R1
	MOVD	R1, 16(RSP)
	MOVD	RSP, R0
	MOVD	ZR, R1
	CALL	tn_altstack(SB)
	CBNZW	R0, badattr
	MOVD	RSP, R0
	CALL	tn_attrinit(SB)
	CBNZW	R0, badattr
	MOVD	RSP, R0
	ADD	$128, RSP, R1
	CALL	tn_defaultsize(SB)
	CBNZW	R0, badattr
	MOVD	RSP, R0
	CALL	tn_destroy(SB)
	MOVD	128(RSP), R1
	ADD	$144, RSP
#else
	BL	stackBase<>(SB)
	SUB	R0, RSP, R1
#endif
	MOVD	R1, stackBounds_hi(R19) // mstart0 consumes size with lo == 0
	MOVD	R19, R0
	MOVD	·setg(SB), R16
	BL	(R16)
	BL	(R20)
	RESTORE_R19_TO_R28(0)
	RESTORE_F8_TO_F15(80)
	LDP	144(RSP), (R29, R30)
	ADD	$160, RSP
	MOVD	ZR, R0
	RET

#ifdef GOOS_netbsd
badattr:
	CALL	tn_abort(SB)
	UNDEF
#endif

TEXT trogonNativeSetenv(SB),NOSPLIT|NOFRAME,$0
	LDP	(R0), (R0, R1)
	MOVD	$1, R2
	JMP	tn_setenv(SB)

TEXT trogonNativeUnsetenv(SB),NOSPLIT|NOFRAME,$0
	MOVD	(R0), R0
	JMP	tn_unsetenv(SB)

TEXT trogonNativeReady(SB),NOSPLIT|NOFRAME,$0
	RET

// As in runtime/cgo/asm_arm64.s. runtime.cgocallback loads g from TLS.
TEXT crosscall2(SB),NOSPLIT|NOFRAME,$0
	SUB	$192, RSP
	STP	(R0, R1), 8(RSP)
	MOVD	R3, 24(RSP)
	SAVE_R19_TO_R28(32)
	SAVE_F8_TO_F15(112)
	STP	(R29, R30), 176(RSP)
	BL	runtime·cgocallback(SB)
	RESTORE_R19_TO_R28(32)
	RESTORE_F8_TO_F15(112)
	LDP	176(RSP), (R29, R30)
	ADD	$192, RSP
	RET
