// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonnative && !android

package runtime

import "unsafe"

// Only W1..W17 / X1..X17 may be modified. X0 remains the native
// handle. No writeback, LR, SP, vector state, branches or system calls.
func trogonLeafCode(code []byte) bool {
	if len(code)%4 != 0 || uintptr(unsafe.Pointer(&code[0]))%4 != 0 {
		return false
	}
	words := unsafe.Slice((*uint32)(unsafe.Pointer(&code[0])), len(code)/4)
	for _, w := range words[:len(words)-1] {
		d, n, m := w&31, w>>5&31, w>>16&31
		if d == 0 || d > 17 {
			return false
		}
		switch {
		case w&0xbfbffc00 == 0xb9000000:
			// 32/64 bit LDR/STR, no offset.
			if n != 0 {
				return false
			}
		case w&0x3f200000 == 0x0b000000:
			// ADD/SUB shifted register.
			if n == 0 || n > 17 || m == 0 || m > 17 || w>>22&3 == 3 || w>>31 == 0 && w>>15&1 != 0 {
				return false
			}
		case w&0xffe0fc00 == 0x8b204000:
			// ADD Xd, Xn, Wm, UXTW
			if n == 0 || n > 17 || m == 0 || m > 17 {
				return false
			}
		default:
			return false
		}
	}
	return words[len(words)-1] == 0xd65f03c0 // RET X30
}
