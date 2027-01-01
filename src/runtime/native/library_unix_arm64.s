// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (linux || darwin || freebsd || netbsd) && (amd64 || arm64) && !(android && amd64)

#include "go_asm.h"
#include "textflag.h"

TEXT ·scalar(SB),NOSPLIT|NOFRAME,$0-0
	MOVD	scalarArgs_fn(R0), R16
	MOVWU	scalarArgs_arg(R0), R0
	JMP	(R16)

TEXT ·loader(SB),NOSPLIT|NOFRAME,$0-0
	SUB	$32, RSP
	STP	(R19, R30), (RSP)
	MOVD	R0, R19
	MOVD	request_op(R19), R9
	CMP	$const_errorOp, R9
	BEQ	err
	CMP	$const_openOp, R9
	BEQ	open
	MOVD	request_target(R19), R0
	CMP	$const_closeOp, R9
	BEQ	close
	CMP	$const_outputOp, R9
	BEQ	output
	MOVD	request_name(R19), R1
	CMP	$const_procOp, R9
	BEQ	proc
	MOVD	request_handle(R19), R0
	BL	tn_dlsym(SB)
	B	store
output:
	MOVD	R0, R16
	MOVW	ZR, 16(RSP)
	ADD	$16, RSP, R0
	BL	(R16)
	MOVWU	16(RSP), R1
	MOVW	R1, request_value(R19)
	B	done
proc:
	MOVD	R0, R16
	MOVD	request_handle(R19), R0
	BL	(R16)
	B	store
open:
	MOVD	request_name(R19), R0
	MOVD	request_handle(R19), R1
	BL	tn_dlopen(SB)
	B	store
close:
	BL	tn_dlclose(SB)
	B	done
err:
	BL	tn_dlerror(SB)
store:
	MOVD	R0, request_result(R19)
done:
	LDP	(RSP), (R19, R30)
	ADD	$32, RSP
	RET
