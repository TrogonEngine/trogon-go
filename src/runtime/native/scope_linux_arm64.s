// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonnative && !android

#include "go_asm.h"
#include "textflag.h"

TEXT ·scopeEntry(SB), NOSPLIT|NOFRAME, $0-0
    MOVD scopeFrame_entry(R0), R16
    MOVD scopeFrame_args+8(R0), R1
    MOVD scopeFrame_args+16(R0), R2
    MOVD scopeFrame_args+24(R0), R3
    MOVD scopeFrame_args+32(R0), R4
    MOVD scopeFrame_args+40(R0), R5
    MOVD scopeFrame_args(R0), R0
    JMP (R16)
