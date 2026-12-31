// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package slices_test

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestTrogonIndexSort(t *testing.T) {
	type index uint32
	type indices []index
	r := rand.New(rand.NewPCG(42, 53))
	for _, size := range []int{0, 1, 31, 32, 33, 63, 64, 65, 511, 1023, 1024, 1025} {
		for trial := range 40 {
			values := make(indices, size+2)
			values[0], values[size+1] = 5000, 6000
			x := values[1 : size+1]
			for i := range x {
				x[i] = index(i)
			}
			r.Shuffle(size, func(i, j int) { x[i], x[j] = x[j], x[i] })
			if size >= 2 {
				switch trial % 5 {
				case 1:
					x[size-1] = x[0] // last value is a duplicate
				case 2:
					x[size-1] = 1024
				case 3:
					x[size-1] = ^index(0)
				case 4:
					for i, v := range x {
						x[i] = 1023 - v
					}
				}
			}
			want := slices.Clone(x)
			slices.SortFunc(want, cmp.Compare[index])
			slices.Sort(x)
			if !slices.Equal(x, want) || values[0] != 5000 || values[size+1] != 6000 {
				t.Fatalf("size %d, trial %d: incorrect order, multiplicity or bounds", size, trial)
			}
		}
	}
}

func TestTrogonIndexOtherKinds(t *testing.T) {
	var signed [64]int32
	var floats [64]float32
	for i := range signed {
		signed[i] = 31 - int32(i)
		floats[i] = float32(signed[i])
	}
	floats[63] = float32(math.NaN())
	slices.Sort(signed[:])
	slices.Sort(floats[:])
	if !slices.IsSorted(signed[:]) || !slices.IsSorted(floats[:]) || !math.IsNaN(float64(floats[0])) {
		t.Fatal("unexpected signed or floating-point order")
	}
}
