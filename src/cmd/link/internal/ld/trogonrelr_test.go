// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ld

import (
	"slices"
	"testing"
)

func TestTrogonRELR(t *testing.T) {
	for _, tc := range []struct {
		name           string
		offsets, words []uint64
	}{
		{"empty", nil, nil},
		{"literal", []uint64{0x18}, []uint64{0x18}},
		{"firstLast", []uint64{0, 8, 504}, []uint64{0, 1<<63 | 3}},
		{"chain", []uint64{16, 520, 528, 1024}, []uint64{16, 1<<63 | 1, 1<<63 | 3}},
		{"gap", []uint64{0, 512, 536, 4096}, []uint64{0, 512, 9, 4096}},
		{"wide", []uint64{1 << 32, 1<<32 + 8, 1<<32 + 16}, []uint64{1 << 32, 7}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []uint64
			encodeRELR(tc.offsets, func(word uint64) { got = append(got, word) })
			if !slices.Equal(got, tc.words) {
				t.Fatalf("encodeRELR(%#x) = %#x, want %#x", tc.offsets, got, tc.words)
			}
		})
	}
}

func TestTrogonRELRFallback(t *testing.T) {
	var syms ArchSyms
	if syms.PackRelative(1, 0) {
		t.Fatal("packing enabled without a table")
	}
	syms.relr = new(relrTable)
	if syms.PackRelative(1, 4) || !syms.PackRelative(1, 8) || len(syms.relr.sites) != 1 {
		t.Fatal("expected only the aligned word to use RELR")
	}
}
