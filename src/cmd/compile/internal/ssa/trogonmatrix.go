// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/base"
	"cmd/compile/internal/ir"
	"cmd/compile/internal/types"
	"internal/buildcfg"
)

// trogonMatrix recognizes straight-line column-major products A*B where
// A has four rows and four columns and B has one to four columns. Vectorize
// across rows, never across the terms of a dot product. Keep the ordinary
// lowering when it could contract an add and a multiply.
func trogonMatrix(f *Func) {
	if base.Debug.TrogonMatrix == 0 || !f.Config.optimize || f.Config.SoftFloat ||
		f.Config.arch != "amd64" || len(f.Blocks) != 1 ||
		(buildcfg.GOAMD64 >= 3 && base.Debug.TrogonNoFMA == 0) {
		return
	}
	b := f.Entry
	if b.Kind != BlockRet || b.Controls[0].Op != OpMakeResult || len(b.Controls[0].Args) != 1 {
		return
	}
	ret := b.Controls[0]
	// There may be loads interleaved with the stores. Restrict the entire
	// function to two independent by-value inputs and one by-value result.
	// No calls, user pointers, side effects, or reads from the result slot.
	var a, rhs, dst *Value
	for _, v := range b.Values {
		switch v.Op {
		case OpInitMem, OpSP, OpMakeResult, OpOffPtr, OpMul32F, OpAdd32F, OpRound32F, OpZero, OpStore:
		case OpLocalAddr:
			n, ok := v.Aux.(*ir.Name)
			if !ok || n.Addrtaken() || !v.Type.IsPtr() || v.Type.Elem() != n.Type() {
				return
			}
			t := n.Type()
			if !t.IsArray() || t.Elem().Kind() != types.TFLOAT32 || t.NumElem() < 4 || t.NumElem() > 16 || t.NumElem()%4 != 0 {
				return
			}
			switch {
			case n.Class == ir.PPARAM && a == nil:
				a = v
			case n.Class == ir.PPARAM && rhs == nil:
				rhs = v
			case n.Class == ir.PPARAMOUT && dst == nil:
				dst = v
			default:
				return
			}
		case OpLoad:
			p := v.Args[0]
			if p.Op != OpOffPtr || p.Args[0].Op != OpLocalAddr || p.Args[0].Aux.(*ir.Name).Class != ir.PPARAM || v.Type.Kind() != types.TFLOAT32 {
				return
			}
		default:
			return
		}
	}
	if a == nil || rhs == nil || dst == nil {
		return
	}
	// Walk the memory chain, independent of the order of b.Values.
	n := int(dst.Type.Elem().NumElem())
	var results [16]*Value
	mem := ret.Args[0]
	for i := n - 1; i >= 0; i-- {
		if mem.Op != OpStore || mem.Aux.(*types.Type).Kind() != types.TFLOAT32 || !matrixOffset(mem.Args[0], dst, i) {
			return
		}
		results[i] = mem.Args[1]
		mem = mem.Args[2]
	}
	if mem.Op == OpZero && mem.Args[0] == dst && mem.AuxInt == int64(4*n) {
		mem = mem.Args[1]
	}
	if mem.Op != OpInitMem {
		return
	}
	if !matrixProduct(results[:n], a, rhs) {
		a, rhs = rhs, a
		if !matrixProduct(results[:n], a, rhs) {
			return
		}
	}
	if base.Debug.TrogonMatrix >= 2 {
		// Count arithmetic operations only. The scheduler and register
		// allocator still decide how many moves and spills are needed.
		f.Warnl(results[0].Pos, "trogonmatrix %s: 4x4 * 4x%d, %d scalar ops -> %d MULPS + %d ADDPS", f.Name, n/4, 7*n, n, 3*n/4)
	}

	// All four lanes are in bounds. Reuse A's four columns for the whole
	// product. A shuffle selects the scalar coefficient from B's column.
	vec := types.TypeInt128
	var cols [4]*Value
	for k := range cols {
		cols[k] = b.NewValue2I(results[k].Pos, OpAMD64MOVOload, vec, int64(k*16), a, mem)
	}
	store := mem
	for col := 0; col < n; col += 4 {
		pos := results[col].Pos
		off := int64(col * 4)
		weights := b.NewValue2I(pos, OpAMD64MOVOload, vec, off, rhs, mem)
		var sum *Value
		for k, column := range cols {
			w := b.NewValue1I(pos, OpAMD64PSHUFD, vec, uint8ToAuxInt(uint8(0x55*k)), weights)
			product := b.NewValue2(pos, OpAMD64MULPS, vec, w, column)
			if k == 0 {
				sum = product
			} else {
				sum = b.NewValue2(pos, OpAMD64ADDPS, vec, sum, product)
			}
		}
		store = b.NewValue3I(pos, OpAMD64MOVOstore, types.TypeMem, off, dst, sum, store)
	}
	ret.SetArg(0, store)
	deadcode(f)
}

func matrixOffset(ptr, array *Value, i int) bool {
	return ptr.Op == OpOffPtr && ptr.Args[0] == array && ptr.AuxInt == int64(i*4)
}

func matrixUnround(v *Value) *Value {
	if v.Op == OpRound32F {
		return v.Args[0]
	}
	return v
}

// Commutative operations may have their operands swapped by CSE. Match
// both orders, but reject reassociation, subtractions and shifted indices.
func matrixProduct(results []*Value, a, rhs *Value) bool {
	if a.Type.Elem().NumElem() != 16 || rhs.Type.Elem().NumElem() != int64(len(results)) {
		return false
	}
	for i, sum := range results {
		row, col := i%4, i&^3
		term := func(v *Value, k int) bool {
			v = matrixUnround(v)
			if v.Op != OpMul32F || v.Args[0].Op != OpLoad || v.Args[1].Op != OpLoad {
				return false
			}
			x, y := v.Args[0].Args[0], v.Args[1].Args[0]
			return matrixOffset(x, a, 4*k+row) && matrixOffset(y, rhs, col+k) ||
				matrixOffset(y, a, 4*k+row) && matrixOffset(x, rhs, col+k)
		}
		for k := 3; k > 0; k-- {
			sum = matrixUnround(sum)
			if sum.Op != OpAdd32F {
				return false
			}
			switch {
			case term(sum.Args[0], k):
				sum = sum.Args[1]
			case term(sum.Args[1], k):
				sum = sum.Args[0]
			default:
				return false
			}
		}
		if !term(sum, 0) {
			return false
		}
	}
	return true
}
