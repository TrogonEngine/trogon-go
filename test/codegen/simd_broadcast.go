// asmcheck

// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build goexperiment.simd && amd64

package codegen

import "simd/archsimd"

// A scalar broadcast must read only the requested element, including
// when it is the final element in a buffer.

func broadcastLoadFloat32x4(p *float32) archsimd.Float32x4 {
	// amd64:`VBROADCASTSS \([A-Z0-9]+\), X[0-9]+`
	return archsimd.BroadcastFloat32x4(*p)
}

func broadcastLoadFloat32x8(p *float32) archsimd.Float32x8 {
	// amd64:`VBROADCASTSS \([A-Z0-9]+\), Y[0-9]+`
	return archsimd.BroadcastFloat32x8(*p)
}

func broadcastLoadFloat32x16(p *float32) archsimd.Float32x16 {
	// amd64:`VBROADCASTSS \([A-Z0-9]+\), Z[0-9]+`
	return archsimd.BroadcastFloat32x16(*p)
}

func broadcastLoadFloat64x2(p *float64) archsimd.Float64x2 {
	// amd64:`VPBROADCASTQ \([A-Z0-9]+\), X[0-9]+`
	return archsimd.BroadcastFloat64x2(*p)
}

func broadcastLoadFloat64x4(p *float64) archsimd.Float64x4 {
	// amd64:`VBROADCASTSD \([A-Z0-9]+\), Y[0-9]+`
	return archsimd.BroadcastFloat64x4(*p)
}

func broadcastLoadFloat64x8(p *float64) archsimd.Float64x8 {
	// amd64:`VBROADCASTSD \([A-Z0-9]+\), Z[0-9]+`
	return archsimd.BroadcastFloat64x8(*p)
}

func broadcastLoadUint32x4(p *uint32) archsimd.Uint32x4 {
	// amd64:`VPBROADCASTD \([A-Z0-9]+\), X[0-9]+`
	return archsimd.BroadcastUint32x4(*p)
}

func broadcastLoadUint32x8(p *uint32) archsimd.Uint32x8 {
	// amd64:`VPBROADCASTD \([A-Z0-9]+\), Y[0-9]+`
	return archsimd.BroadcastUint32x8(*p)
}

func broadcastLoadUint32x16(p *uint32) archsimd.Uint32x16 {
	// amd64:`VPBROADCASTD \([A-Z0-9]+\), Z[0-9]+`
	return archsimd.BroadcastUint32x16(*p)
}

func broadcastLoadInt64x2(p *int64) archsimd.Int64x2 {
	// amd64:`VPBROADCASTQ \([A-Z0-9]+\), X[0-9]+`
	return archsimd.BroadcastInt64x2(*p)
}

func broadcastLoadInt64x4(p *int64) archsimd.Int64x4 {
	// amd64:`VPBROADCASTQ \([A-Z0-9]+\), Y[0-9]+`
	return archsimd.BroadcastInt64x4(*p)
}

func broadcastLoadInt64x8(p *int64) archsimd.Int64x8 {
	// amd64:`VPBROADCASTQ \([A-Z0-9]+\), Z[0-9]+`
	return archsimd.BroadcastInt64x8(*p)
}

func broadcastArgFloat32x4(x float32) archsimd.Float32x4 {
	// amd64:`VBROADCASTSS X[0-9]+, X[0-9]+` -`VMOVSS`
	return archsimd.BroadcastFloat32x4(x)
}

func broadcastArgFloat32x8(x float32) archsimd.Float32x8 {
	// amd64:`VBROADCASTSS X[0-9]+, Y[0-9]+` -`VMOVSS`
	return archsimd.BroadcastFloat32x8(x)
}

func broadcastArgFloat32x16(x float32) archsimd.Float32x16 {
	// amd64:`VBROADCASTSS X[0-9]+, Z[0-9]+` -`VMOVSS`
	return archsimd.BroadcastFloat32x16(x)
}

func broadcastArgFloat64x2(x float64) archsimd.Float64x2 {
	// amd64:`VPBROADCASTQ X[0-9]+, X[0-9]+` -`VMOVSD`
	return archsimd.BroadcastFloat64x2(x)
}

func broadcastArgFloat64x4(x float64) archsimd.Float64x4 {
	// amd64:`VBROADCASTSD X[0-9]+, Y[0-9]+` -`VMOVSD`
	return archsimd.BroadcastFloat64x4(x)
}

func broadcastArgFloat64x8(x float64) archsimd.Float64x8 {
	// amd64:`VBROADCASTSD X[0-9]+, Z[0-9]+` -`VMOVSD`
	return archsimd.BroadcastFloat64x8(x)
}
