// run

//go:build amd64 && goexperiment.simd

// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"math"
	"simd/archsimd"
)

//go:noinline
func load(p *float32) archsimd.Float32x8 {
	return archsimd.BroadcastFloat32x8(*p)
}

//go:noinline
func scalar32(x float32) archsimd.Float32x8 {
	return archsimd.BroadcastFloat32x8(x)
}

//go:noinline
func scalar64(x float64) archsimd.Float64x4 {
	return archsimd.BroadcastFloat64x4(x)
}

//go:noinline
func beforeStore(p *uint64, dst *uint64) archsimd.Uint64x4 {
	x := *p
	*dst = 0
	return archsimd.BroadcastUint64x4(x)
}

//go:noinline
func twice(p *float64) (archsimd.Float64x4, float64) {
	x := *p
	return archsimd.BroadcastFloat64x4(x), x
}

func checkNil() {
	defer func() {
		if recover() == nil {
			panic("missing nil pointer panic")
		}
	}()
	v := load(nil)
	var a [8]float32
	v.Store(a[:])
}

func main() {
	if !archsimd.X86.AVX2() {
		return
	}
	checkNil()
	for _, bits := range []uint32{0, 0x80000000, 0x7fc10452, 0x7f800000, 1, 0xdeadbeef} {
		input := [2]float32{42, math.Float32frombits(bits)}
		var a [8]float32
		load(&input[1]).Store(a[:])
		var regs [8]float32
		scalar32(input[1]).Store(regs[:])
		for i, x := range a {
			if math.Float32bits(x) != bits || math.Float32bits(regs[i]) != bits {
				panic("broadcast changed a lane")
			}
		}
	}
	for _, bits := range []uint64{0, 1 << 63, 0x7ff80000000abcde, 0xfff0000000000000, 1} {
		var regs [4]float64
		scalar64(math.Float64frombits(bits)).Store(regs[:])
		for _, x := range regs {
			if math.Float64bits(x) != bits {
				panic("scalar broadcast changed a lane")
			}
		}
	}
	x := uint64(0xff00112233445566)
	var b [4]uint64
	beforeStore(&x, &x).Store(b[:])
	if x != 0 {
		panic("lost store")
	}
	for _, v := range b {
		if v != 0xff00112233445566 {
			panic("load crossed an aliasing store")
		}
	}
	y := math.Float64frombits(0x8000000000000000)
	v, scalar := twice(&y)
	var c [4]float64
	v.Store(c[:])
	if math.Float64bits(scalar) != 1<<63 {
		panic("lost scalar use")
	}
	for _, v := range c {
		if math.Float64bits(v) != 1<<63 {
			panic("lost sign bit")
		}
	}
}
