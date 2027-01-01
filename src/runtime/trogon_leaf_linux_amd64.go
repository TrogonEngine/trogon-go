// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonnative && !android

package runtime

// Only integer scratch and argument registers. DI must stay the native
// handle. No stack, callee saves, segment overrides, vector state or calls.
func trogonScratch(r byte) bool {
	return r <= 2 || r == 6 || r >= 8 && r <= 11
}

func trogonLeafCode(code []byte) bool {
	for len(code) > 1 {
		var rex byte
		if code[0]&0xf0 == 0x40 {
			rex = code[0]
			code = code[1:]
		}
		if len(code) < 3 {
			return false
		}
		op, m := code[0], code[1]
		code = code[2:]
		reg := m>>3&7 | (rex&4)<<1
		rm := m&7 | (rex&1)<<3
		if !trogonScratch(reg) {
			return false
		}
		if op == 0x8d {
			// LEA with base+index, no displacement, no RIP-relative access.
			if m&0xc7 != 4 || len(code) < 2 {
				return false
			}
			sib := code[0]
			code = code[1:]
			if !trogonScratch(sib&7|(rex&1)<<3) || !trogonScratch(sib>>3&7|(rex&2)<<2) {
				return false
			}
			continue
		}
		switch op {
		case 0x89, 0x8b, 0x01, 0x03, 0x29, 0x2b, 0x31, 0x33, 0x21, 0x23, 0x09, 0x0b:
		default:
			return false
		}
		switch m >> 6 {
		case 3:
			if !trogonScratch(rm) {
				return false
			}
		case 0, 1:
			// Only [DI] and [DI+nonnegative disp8].
			if rm != 7 {
				return false
			}
			if m>>6 == 1 {
				if len(code) < 2 || code[0] >= 128 {
					return false
				}
				code = code[1:]
			}
		default:
			return false
		}
	}
	return len(code) == 1 && code[0] == 0xc3
}
