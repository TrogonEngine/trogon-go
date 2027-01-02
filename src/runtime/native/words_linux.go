// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonnative && !android && (amd64 || arm64)

package native

// VoidCall is an unchecked ABI frame for generated bindings to fixed void
// functions taking up to ten integer or pointer words on Linux. PC must
// be a live native entry. Fill Args in order, extending signed values.
// Unused words must be zero. Keep pointer targets alive and at stable
// addresses until return, including across callbacks. Do not pass Go
// pointers that the callee can retain. Use Call for runtime signatures.
type VoidCall voidFrame

// Invoke issues one synchronous call and reports whether it ran.
// The trampoline consumes every word before any callback can move the stack.
func (c *VoidCall) Invoke() bool {
	if c.PC == 0 {
		return false
	}
	voidTransition(voidPC, (*voidFrame)(c))
	return true
}
