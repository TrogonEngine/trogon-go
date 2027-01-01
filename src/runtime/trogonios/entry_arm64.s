// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonios && ios && arm64 && !cgo

#include "go_asm.h"
#include "textflag.h"
#include "../trogon_thread_arm64.h"

// int TrogonMain(int argc, char **argv). The Mach-O initializer has
// already launched Go on a pthread. Wait here outside the loader lock
// until Go can attach this thread. Preserve R19 across the native call.
TEXT TrogonMain(SB),NOSPLIT|NOFRAME,$0
	SUB	$48, RSP
	STP	(R19, R30), 32(RSP)
	MOVW	R0, frame_argc(RSP)
	MOVD	R1, frame_argv(RSP)
	MOVD	$30000, R19
wait:
	MOVD	$·entryPC(SB), R9
	LDAR	(R9), R0
	CBNZ	R0, enter
	MOVD	$1000, R0
	BL	trogon_usleep(SB)
	SUB	$1, R19
	CBNZ	R19, wait
	MOVW	$1, R0
	B	done
enter:
	MOVD	RSP, R1
	MOVD	$frame__size, R2
	MOVD	ZR, R3
	BL	crosscall2(SB)
	MOVW	frame_status(RSP), R0
done:
	LDP	32(RSP), (R19, R30)
	ADD	$48, RSP
	RET
