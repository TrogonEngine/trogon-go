// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonnative && !android

#include "go_asm.h"
#include "textflag.h"

TEXT ·scopeEntry(SB), NOSPLIT|NOFRAME, $0-0
    MOVQ RegisterCall_Entry(DI), AX
    MOVQ RegisterCall_Args+8(DI), SI
    MOVQ RegisterCall_Args+16(DI), DX
    MOVQ RegisterCall_Args+24(DI), CX
    MOVQ RegisterCall_Args+32(DI), R8
    MOVQ RegisterCall_Args+40(DI), R9
    MOVQ RegisterCall_Args(DI), DI
    JMP AX
