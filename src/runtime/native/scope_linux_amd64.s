// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonnative && !android

#include "go_asm.h"
#include "textflag.h"

TEXT ·scopeEntry(SB), NOSPLIT|NOFRAME, $0-0
    MOVQ scopeFrame_entry(DI), AX
    MOVQ scopeFrame_args+8(DI), SI
    MOVQ scopeFrame_args+16(DI), DX
    MOVQ scopeFrame_args+24(DI), CX
    MOVQ scopeFrame_args+32(DI), R8
    MOVQ scopeFrame_args+40(DI), R9
    MOVQ scopeFrame_args(DI), DI
    JMP AX
