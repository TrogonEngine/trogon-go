// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// AAPCS64, no g or Go stack yet. R0 is runtime.rt0_lib_go.
// Use the native stack for pthread_t and the saved return address.
TEXT trogonThreadStart(SB),NOSPLIT|NOFRAME,$0
	SUB	$16, RSP
	MOVD	R30, 8(RSP)
	MOVD	R0, R2
	MOVD	RSP, R0
	MOVD	ZR, R1
	MOVD	ZR, R3
	BL	trogon_pthread_create(SB)
	CBNZW	R0, failed
	MOVD	(RSP), R0
	BL	trogon_pthread_detach(SB)
	CBNZW	R0, failed
	MOVD	8(RSP), R30
	ADD	$16, RSP
	RET
failed:
	BL	trogon_abort(SB)
	UNDEF
