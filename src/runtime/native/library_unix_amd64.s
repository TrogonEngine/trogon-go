// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (linux || darwin || freebsd || netbsd) && (amd64 || arm64) && !(android && amd64)

#include "go_asm.h"
#include "textflag.h"

TEXT ·scalar(SB),NOSPLIT|NOFRAME,$0-0
	MOVQ	scalarArgs_fn(DI), AX
	MOVL	scalarArgs_arg(DI), DI
	JMP	AX

TEXT ·loader(SB),NOSPLIT|NOFRAME,$0-0
	ADJSP	$24
	MOVQ	BX, (SP)
	MOVQ	DI, BX
	MOVQ	request_op(BX), AX
	CMPQ	AX, $const_errorOp
	JE	err
	CMPQ	AX, $const_openOp
	JE	open
	MOVQ	request_target(BX), DI
	CMPQ	AX, $const_closeOp
	JE	close
	CMPQ	AX, $const_outputOp
	JE	output
	MOVQ	request_name(BX), SI
	CMPQ	AX, $const_procOp
	JE	proc
	MOVQ	request_handle(BX), DI
	CALL	tn_dlsym(SB)
	JMP	store
output:
	MOVQ	DI, AX
	MOVL	$0, 8(SP)
	LEAQ	8(SP), DI
	CALL	AX
	MOVL	8(SP), CX
	MOVL	CX, request_value(BX)
	JMP	done
proc:
	MOVQ	DI, AX
	MOVQ	request_handle(BX), DI
	CALL	AX
	JMP	store
open:
	MOVQ	request_name(BX), DI
	MOVQ	request_handle(BX), SI
	CALL	tn_dlopen(SB)
	JMP	store
close:
	CALL	tn_dlclose(SB)
	JMP	done
err:
	CALL	tn_dlerror(SB)
store:
	MOVQ	AX, request_result(BX)
done:
	MOVQ	(SP), BX
	ADJSP	$-24
	RET
