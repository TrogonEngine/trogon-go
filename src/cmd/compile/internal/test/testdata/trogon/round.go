// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Check implicit and explicit rounding, including a partial SIMD group.
package main

import "math"

//go:noinline
func gravity(v, g, dt float32) float32 { return v - g*dt }

//go:noinline
func muladd(x, y, z float64) float64 { return x*y + z }

//go:noinline
func fused(x, y, z float64) float64 { return math.FMA(x, y, z) }

//go:noinline
func step(v, g [7]float32, dt float32) [7]float32 {
	for i := range v {
		v[i] = v[i] - g[i]*dt
	}
	return v
}

//go:noinline
func blend(x, y [9]float64, scale float64) (out [9]float64) {
	for i := range out {
		out[i] = x[i]*scale + y[i]
	}
	return
}

func main() {
	const e = 0x1p-27
	if muladd(1+e, 1-e, -1) != 0 || fused(1+e, 1-e, -1) != -e*e {
		panic("float64 multiply-add")
	}
	if gravity(1.0/3, 20, 1.0/60) != 0 {
		panic("float32 gravity")
	}
	v := [7]float32{1.0 / 3, 2, -4, 6, 8, -10, 1.0 / 3}
	g := [7]float32{20, 60, 0, 120, 0, 60, 20}
	if step(v, g, 1.0/60) != [7]float32{0, 1, -4, 4, 8, -11, 0} {
		panic("in-place float32 tail")
	}
	x := [9]float64{0: 1 + e, 3: 2, 7: 1 + e, 8: 1 + e}
	y := [9]float64{0: -1, 3: 1, 7: -1, 8: -1}
	if blend(x, y, 1-e) != [9]float64{3: 3 - 2*e} {
		panic("float64 tail")
	}
}
