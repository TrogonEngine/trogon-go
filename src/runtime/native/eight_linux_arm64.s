// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonnative && !android

#include "go_asm.h"
#include "textflag.h"

// AAPCS64 fits all eight words in registers. Return directly to the
// runtime trampoline on the system stack.
TEXT ·eightEntry(SB), NOSPLIT|NOFRAME, $0-0
	MOVD EightCall_Entry(R0), R16
	LDP EightCall_Args+16(R0), (R2, R3)
	LDP EightCall_Args+32(R0), (R4, R5)
	LDP EightCall_Args+48(R0), (R6, R7)
	LDP EightCall_Args(R0), (R0, R1)
	JMP (R16)
