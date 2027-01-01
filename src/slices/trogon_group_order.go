// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonorder

package slices

import (
	"cmp"
	"internal/abi"
	"internal/bytealg"
	"unsafe"
)

// TrogonGroupOrder sorts indices belonging to groups that change infrequently.
// It retains one snapshot, including its keys, and reuses storage up to the
// largest input seen. It must not be copied or used concurrently.
type TrogonGroupOrder[K comparable] struct {
	compare func(K, K) int
	keys    []K
	groups  []int
	offsets []int
	of      []int32
	input   []int32
	output  []int32
	valid   bool
}

// NewTrogonGroupOrder constructs an ordering with a fixed key comparison.
// compare must be a strict weak ordering and depend only on the values of
// its arguments. Keys equal under == must be interchangeable in compare.
func NewTrogonGroupOrder[K comparable](compare func(K, K) int) *TrogonGroupOrder[K] {
	return &TrogonGroupOrder[K]{compare: compare}
}

// Sort reorders indices in place. Before sorting, indices[i] belongs to
// group of[i]. Groups are ordered by keys[group], then by group number.
// The order of indices within a group is preserved. The lengths of of and
// indices must agree, and every group number must index keys.
func (o *TrogonGroupOrder[K]) Sort(indices []int32, keys []K, of []int32) {
	if len(indices) != len(of) {
		panic("slices.TrogonGroupOrder: mismatched index and group counts")
	}
	sameCount := o.valid && len(keys) == len(o.groups)
	sameKeys := sameCount && trogonEqual(o.keys, keys)
	if sameKeys && trogonEqual(o.of, of) && trogonEqual(o.input, indices) {
		copy(indices, o.output)
		return
	}

	// A panic in the comparator or an invalid group must not publish a
	// partial result, even if the caller recovers and reuses this order.
	o.valid = false
	if !sameKeys {
		if len(keys) < len(o.keys) {
			clear(o.keys[len(keys):])
		}
		o.keys = append(o.keys[:0], keys...)
		// The previous permutation often remains nearly sorted after
		// a key change. Sort it again with the new keys. The group
		// number breaks ties independently of the starting order.
		if !sameCount {
			o.groups = Grow(o.groups[:0], len(keys))[:len(keys)]
			for i := range o.groups {
				o.groups[i] = i
			}
		}
		SortFunc(o.groups, func(a, b int) int {
			if c := o.compare(keys[a], keys[b]); c != 0 {
				return c
			}
			return cmp.Compare(a, b)
		})
	}
	o.offsets = Grow(o.offsets[:0], len(keys))[:len(keys)]
	clear(o.offsets)
	for _, g := range of {
		o.offsets[g]++
	}
	start := 0
	for _, g := range o.groups {
		n := o.offsets[g]
		o.offsets[g] = start
		start += n
	}
	o.input = append(o.input[:0], indices...)
	o.of = append(o.of[:0], of...)
	o.output = Grow(o.output[:0], len(indices))[:len(indices)]
	for i, g := range of {
		o.output[o.offsets[g]] = indices[i]
		o.offsets[g]++
	}
	copy(indices, o.output)
	o.valid = true
}

// GroupEnd returns the exclusive end of the i-th group in sorted order
// after Sort. Empty groups have the same end as the preceding group.
func (o *TrogonGroupOrder[K]) GroupEnd(i int) int {
	if !o.valid {
		panic("slices.TrogonGroupOrder: no completed sort")
	}
	return o.offsets[o.groups[i]]
}

// Use the architecture's vectorized equality routine only for types whose
// Go equality is bitwise. Floats, strings, padding and interfaces take the
// ordinary element-by-element path.
func trogonEqual[E comparable](a, b []E) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 {
		return true
	}
	if abi.TypeFor[E]().TFlag&abi.TFlagRegularMemory == 0 {
		return Equal(a, b)
	}
	n := uintptr(len(a)) * unsafe.Sizeof(a[0])
	return bytealg.Equal(unsafe.Slice((*byte)(unsafe.Pointer(&a[0])), n),
		unsafe.Slice((*byte)(unsafe.Pointer(&b[0])), n))
}
