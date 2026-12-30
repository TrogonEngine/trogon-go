// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime_test

import (
	"runtime"
	"testing"
	"unsafe"
)

var trogonStatic [64]byte
var trogonKeep [2][]byte

func TestTrogonHeap(t *testing.T) {
	var stack [64]byte
	for _, p := range []unsafe.Pointer{nil, unsafe.Pointer(&trogonStatic[0]), unsafe.Pointer(&stack[0])} {
		if _, ok := runtime.TrogonBlockFor(p); ok {
			t.Fatal("non-heap memory was counted as an allocation")
		}
	}
	// Keep buffers on the heap throughout the capture.
	trogonKeep = [2][]byte{make([]byte, 103), make([]byte, 103)}
	defer func() { trogonKeep = [2][]byte{} }()
	first := unsafe.Pointer(&trogonKeep[0][0])
	last := unsafe.Pointer(&trogonKeep[0][102])
	other := unsafe.Pointer(&trogonKeep[1][0])
	b, ok := runtime.TrogonBlockFor(first)
	if !ok || b.Bytes < 103 || b.MayPack || !b.Contains(last) || b.Contains(other) {
		t.Fatal("incorrect block bounds")
	}
	interior, ok := runtime.TrogonBlockFor(last)
	if !ok || b.ID() != interior.ID() {
		t.Fatal("lost identity of interior pointer")
	}
	separate, ok := runtime.TrogonBlockFor(other)
	if !ok || b.ID() == separate.ID() {
		t.Fatal("merged independent buffers")
	}
}
