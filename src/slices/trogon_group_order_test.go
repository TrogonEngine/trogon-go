// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonorder

package slices_test

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestTrogonGroupOrder(t *testing.T) {
	type key [4]uint64
	compare := func(a, b key) int { return slices.Compare(a[:], b[:]) }
	o := slices.NewTrogonGroupOrder(compare)
	r := rand.New(rand.NewPCG(25, 76))
	for _, n := range []int{0, 1, 2, 3, 47, 400, 8, 0, 5} {
		keys := make([]key, n)
		values := make([]int32, 5*n)
		of := make([]int32, len(values))
		for i := range keys {
			keys[i] = key{uint64(r.IntN(3)), uint64(i % 5)}
		}
		for i := range values {
			values[i], of[i] = int32(r.Uint32()), int32(r.IntN(n))
		}
		for step := range 12 {
			// Reuse the same storage, changing just one dependency at a time.
			if n > 0 {
				switch step % 4 {
				case 1:
					values[len(values)-1]++
				case 2:
					of[len(of)-1] = int32(r.IntN(n))
				case 3:
					keys[n-1][3]++
				}
			}
			groups := make([]int, n)
			for i := range groups {
				groups[i] = i
			}
			slices.SortStableFunc(groups, func(a, b int) int { return compare(keys[a], keys[b]) })
			want := make([]int32, 0, len(values))
			got := slices.Clone(values)
			o.Sort(got, keys, of)
			for i, g := range groups {
				for j, id := range of {
					if int(id) == g {
						want = append(want, values[j])
					}
				}
				if end := o.GroupEnd(i); end != len(want) {
					t.Fatalf("size %d step %d group %d ends at %d, want %d", n, step, i, end, len(want))
				}
			}
			if !slices.Equal(got, want) {
				t.Fatalf("size %d step %d: incorrect order", n, step)
			}
		}
	}
}

func TestTrogonGroupOrderReuse(t *testing.T) {
	calls := 0
	o := slices.NewTrogonGroupOrder(func(a, b uint64) int {
		calls++
		return cmp.Compare(a, b)
	})
	keys := []uint64{9, 1, 2}
	of := []int32{0, 1, 0, 2}
	input := []int32{10, 20, 30, 40}
	out := make([]int32, len(input))
	run := func() {
		copy(out, input)
		o.Sort(out, keys, of)
	}
	run()
	calls = 0
	if allocs := testing.AllocsPerRun(100, run); allocs != 0 {
		t.Fatalf("cache hit allocated %v times", allocs)
	}
	if !slices.Equal(out, []int32{20, 40, 10, 30}) {
		t.Fatal(out)
	}
	of[0] = 1
	input[3] = -1
	run()
	if calls != 0 || !slices.Equal(out, []int32{10, 20, -1, 30}) {
		t.Fatalf("unchanged keys: %d comparisons, %v", calls, out)
	}
	keys[0] = 0
	run()
	if calls == 0 || !slices.Equal(out, []int32{30, 10, 20, -1}) {
		t.Fatalf("changed key: %d comparisons, %v", calls, out)
	}
}

func TestTrogonGroupOrderRecovery(t *testing.T) {
	o := slices.NewTrogonGroupOrder(cmp.Compare[int])
	keys := []int{3, 1}
	for _, bad := range [][]int32{{0}, {-1, 1}, {0, 2}} {
		v := []int32{4, 5}
		func() {
			defer func() {
				if recover() == nil {
					t.Fatal("invalid membership accepted", bad)
				}
			}()
			o.Sort(v, keys, bad)
		}()
		o.Sort(v, keys, []int32{0, 1})
		if !slices.Equal(v, []int32{5, 4}) || o.GroupEnd(0) != 1 {
			t.Fatal("stale result after panic", v)
		}
	}
}

func TestTrogonGroupOrderFloatEquality(t *testing.T) {
	calls := 0
	o := slices.NewTrogonGroupOrder(func(a, b float64) int {
		calls++
		return cmp.Compare(a, b)
	})
	keys := []float64{1, math.NaN()}
	for range 2 {
		calls = 0
		v := []int32{4, 5}
		o.Sort(v, keys, []int32{0, 1})
		if calls == 0 || !slices.Equal(v, []int32{5, 4}) {
			t.Fatal("NaN key treated as bitwise equal")
		}
	}
}
