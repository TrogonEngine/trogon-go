// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonindices

package slices

import (
	"internal/abi"
	"math/bits"
	"unsafe"
)

const trogonIndices = true

// Resource trackers often sort a set of small, distinct indices when a
// render pass ends. Check the kind as well as the width: a named uint32
// has the same layout and ordering, but int32 and float32 do not.
func trogonSortIndices[E any](x []E) bool {
	if len(x) < 32 || len(x) > 1024 || unsafe.Sizeof(x[0]) != 4 || abi.TypeFor[E]().Kind() != abi.Uint32 {
		return false
	}
	return trogonSortUint32(unsafe.Slice((*uint32)(unsafe.Pointer(&x[0])), len(x)))
}

// Keep the bitmap in a separate stack frame so short and unrelated sorts
// don't pay for clearing it. Validate the entire input before writing any
// element: the ordinary sort must see the original data on fallback.
func trogonSortUint32(x []uint32) bool {
	var seen [16]uint64
	for _, v := range x {
		if v >= 64*uint32(len(seen)) {
			return false
		}
		mask := uint64(1) << (v & 63)
		if seen[v>>6]&mask != 0 {
			return false
		}
		seen[v>>6] |= mask
	}
	i := 0
	for word := range seen {
		for m := seen[word]; m != 0; m &= m - 1 {
			x[i] = uint32(64*word + bits.TrailingZeros64(m))
			i++
		}
	}
	return true
}
