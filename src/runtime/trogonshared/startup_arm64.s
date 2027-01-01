// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonshared && linux && arm64 && !cgo

#include "go_asm.h"
#include "textflag.h"

#include "../trogon_thread_arm64.h"

// Preserve all three incoming arguments while waiting outside Go.
// FUTEX_WAIT_PRIVATE atomically checks ready before sleeping, including
// when Register races this call. Retry on EAGAIN, EINTR or spurious wake.
// Never wait in the ELF constructor itself (it holds the loader lock).
TEXT trogonSharedEntry(SB),NOSPLIT|NOFRAME,$0
	SUB	$64, RSP
	MOVD	R30, 56(RSP)
	MOVD	R0, frame_activity(RSP)
	MOVD	R1, frame_state(RSP)
	MOVD	R2, frame_size(RSP)
wait:
	MOVD	$·ready(SB), R0
	LDARW	(R0), R9
	CBNZW	R9, enter
	MOVD	$128, R1 // FUTEX_WAIT_PRIVATE
	MOVD	ZR, R2
	MOVD	$30, R3
	MOVD	R3, 32(RSP)
	MOVD	ZR, 40(RSP)
	ADD	$32, RSP, R3
	MOVD	$98, R8 // SYS_futex on Linux/arm64
	SVC
	CBZ	R0, wait
	CMN	$4, R0 // EINTR
	BEQ	wait
	CMN	$11, R0 // EAGAIN
	BEQ	wait
	// A missing registration or broken wait must not stall startup.
	BL	trogon_abort(SB)
	UNDEF
enter:
	MOVD	·entryPC(SB), R0
	MOVD	RSP, R1
	MOVD	$frame__size, R2
	MOVD	ZR, R3
	BL	crosscall2(SB)
	MOVW	frame_status(RSP), R0
	MOVD	56(RSP), R30
	ADD	$64, RSP
	RET
