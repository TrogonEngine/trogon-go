// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonnative && !android

#include "go_asm.h"
#include "textflag.h"

TEXT ·scopeEntry(SB), NOSPLIT|NOFRAME, $0-0
    MOVD RegisterCall_Entry(R0), R16
    MOVD RegisterCall_Args+8(R0), R1
    MOVD RegisterCall_Args+16(R0), R2
    MOVD RegisterCall_Args+24(R0), R3
    MOVD RegisterCall_Args+32(R0), R4
    MOVD RegisterCall_Args+40(R0), R5
    MOVD RegisterCall_Args(R0), R0
    JMP (R16)
