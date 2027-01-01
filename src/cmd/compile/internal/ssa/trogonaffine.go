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

// trogonAffine packs three rows of a column-major transform. The matrix
// has four floats per column, but neither the input nor output vector
// needs a fourth element. Preserve the original dot product grouping.
func trogonAffine(f *Func) {
	if base.Debug.TrogonAffine == 0 || !f.Config.optimize || f.Config.SoftFloat ||
		f.Config.arch != "amd64" || len(f.Blocks) != 1 ||
		(buildcfg.GOAMD64 >= 3 && base.Debug.TrogonNoFMA == 0) {
		return
	}
	b := f.Entry
	if b.Kind != BlockRet || b.Controls[0].Op != OpMakeResult {
		return
	}
	ret := b.Controls[0]
	var a affineTransform
	if !a.outputs(ret) {
		return
	}
	for _, v := range b.Values {
		// Only a checked, direct pointer argument to a complete matrix.
		// In particular, never widen a load through a slice or a [15]float32.
		if v.Op == OpNilCheck && v.Args[0].Op == OpArgIntReg && v.Type.IsPtr() {
			t := v.Type.Elem()
			if t.IsArray() && t.NumElem() == 16 && t.Elem().Kind() == types.TFLOAT32 {
				if a.matrix != nil {
					return
				}
				a.matrix = v
			}
		}
	}
	if a.matrix == nil || !a.match() {
		return
	}
	if base.Debug.TrogonAffine >= 2 {
		f.Warnl(a.rows[0].Pos, "trogonaffine %s: 3 MULPS, %d ADDPS", f.Name, a.columns-1)
	}

	vec := types.TypeInt128
	pos := a.rows[0].Pos
	var sum *Value
	var basis [3]*Value
	for k := 0; k < a.columns; k++ {
		if k < 3 && a.dst == nil && a.matrix.MemoryArg().Op == OpInitMem {
			a.mem[k] = affineBasisMemory(a.mem[k])
		}
		col := b.NewValue2I(pos, OpAMD64MOVOload, vec, int64(16*k), a.matrix, a.mem[k])
		term := col
		if k < 3 {
			basis[k] = col
			w := b.NewValue1I(pos, OpAMD64PSHUFD, vec, 0, a.weight[k])
			term = b.NewValue2(pos, OpAMD64MULPS, vec, col, w)
		}
		if k == 0 {
			sum = term
		} else {
			sum = b.NewValue2(pos, OpAMD64ADDPS, vec, sum, term)
		}
	}
	a.packLengths(b, basis)
	lane := func(k int) *Value {
		return b.NewValue1I(pos, OpAMD64PSHUFD, a.rows[k].Type, uint8ToAuxInt(uint8(0x55*k)), sum)
	}
	if a.dst != nil {
		// Exactly 12 bytes. A 16-byte store would clobber the next slot.
		store := b.NewValue3I(pos, OpAMD64MOVSDstore, types.TypeMem, 0, a.dst, sum, a.before[0])
		store = b.NewValue3I(pos, OpAMD64MOVSSstore, types.TypeMem, 8, a.dst, lane(2), store)
		ret.SetArg(0, store)
	} else {
		for i := range a.rows {
			ret.SetArg(i, lane(i))
		}
	}
	deadcode(f)
}

// Inlined bit casts store the squared lengths in local float32 temporaries.
// The checked matrix is a direct pointer argument, so it cannot point to
// an automatic in this invocation. Only step over a short chain of those
// stores back to the entry nil check. Never cross calls or indirect writes.
func affineBasisMemory(m *Value) *Value {
	p := m
	for range 3 {
		if p.Op != OpStore || p.Args[0].Op != OpLocalAddr ||
			p.Args[0].Aux.(*ir.Name).Class != ir.PAUTO || p.Args[1].Type.Kind() != types.TFLOAT32 {
			break
		}
		p = p.Args[2]
		if p.Op == OpInitMem {
			return p
		}
	}
	return m
}

// A transform's scale often uses the squared lengths of its basis vectors.
// Reuse the column already loaded for the point, but only for an identical
// memory snapshot. Reduce the first three squares in the original order.
func (a *affineTransform) packLengths(b *Block, basis [3]*Value) {
	for _, v := range b.Values {
		if v.Op != OpAdd32F {
			continue
		}
		pair, z := v.Args[0], v.Args[1]
		if pair.Op != OpAdd32F {
			pair, z = z, pair
		}
		if pair.Op != OpAdd32F || pair.Uses != 1 {
			continue
		}
		k := a.squareColumn(z, 2)
		if k < 0 {
			continue
		}
		x, y := pair.Args[0], pair.Args[1]
		if !(a.squareColumn(x, 0) == k && a.squareColumn(y, 1) == k ||
			a.squareColumn(y, 0) == k && a.squareColumn(x, 1) == k) {
			continue
		}
		sq := b.NewValue2(v.Pos, OpAMD64MULPS, types.TypeInt128, basis[k], basis[k])
		second := b.NewValue1I(v.Pos, OpAMD64PSHUFD, v.Type, 0x55, sq)
		third := b.NewValue1I(v.Pos, OpAMD64PSHUFD, v.Type, uint8ToAuxInt(0xaa), sq)
		// ADDSS reads only the low lane. Never include the homogeneous row.
		xy := b.NewValue2(v.Pos, OpAMD64ADDSS, v.Type, sq, second)
		v.reset(OpAMD64ADDSS)
		v.AddArg2(xy, third)
		if base.Debug.TrogonAffine >= 2 {
			b.Func.Warnl(v.Pos, "trogonaffine %s: reused basis column %d", b.Func.Name, k)
		}
	}
}

func (a *affineTransform) squareColumn(v *Value, row int64) int {
	if v.Op != OpMul32F || v.Uses != 1 || v.Args[0] != v.Args[1] {
		return -1
	}
	x := v.Args[0]
	if x.Op != OpLoad {
		return -1
	}
	p := x.Args[0]
	if p.Op != OpOffPtr || p.Args[0] != a.matrix || p.AuxInt < 0 || p.AuxInt >= 48 || p.AuxInt%16 != 4*row {
		return -1
	}
	k := int(p.AuxInt / 16)
	if a.mem[k] != x.Args[1] {
		return -1
	}
	return k
}

type affineTransform struct {
	matrix, dst          *Value
	rows, weight, before [3]*Value
	mem                  [4]*Value
	columns              int
}

// Accept three scalar results (possibly followed by a scale) or the
// three stores of a private, non-address-taken array result.
func (a *affineTransform) outputs(ret *Value) bool {
	switch len(ret.Args) {
	case 4, 5:
		copy(a.rows[:], ret.Args)
		for _, r := range a.rows {
			if r.Op != OpAdd32F {
				return false
			}
		}
		return true
	case 1:
		m := ret.Args[0]
		for i := 2; i >= 0; i-- {
			if m.Op != OpStore || m.Aux.(*types.Type).Kind() != types.TFLOAT32 {
				return false
			}
			p := m.Args[0]
			if p.Op != OpOffPtr || p.AuxInt != int64(4*i) {
				return false
			}
			if a.dst == nil {
				a.dst = p.Args[0]
			}
			if p.Args[0] != a.dst {
				return false
			}
			a.rows[i], a.before[i] = m.Args[1], m.Args[2]
			m = m.Args[2]
		}
		if a.dst.Op != OpLocalAddr || m.Op != OpZero || m.Args[0] != a.dst || m.AuxInt != 12 || m.Args[1].Op != OpInitMem {
			return false
		}
		n := a.dst.Aux.(*ir.Name)
		t := n.Type()
		return n.Class == ir.PPARAMOUT && !n.Addrtaken() && t.IsArray() && t.NumElem() == 3 && t.Elem().Kind() == types.TFLOAT32
	}
	return false
}

func (a *affineTransform) match() bool {
	for row, r := range a.rows {
		sum := matrixUnround(r)
		if sum.Op != OpAdd32F {
			return false
		}
		cols := 3
		if sum.Args[0].Op == OpLoad || sum.Args[1].Op == OpLoad {
			cols++
		}
		if row == 0 {
			a.columns = cols
		} else if cols != a.columns {
			return false
		}
		// CSE can commute a binary operation. Peel terms from the end
		// without accepting a different grouping of the additions.
		for k := cols - 1; k > 0; k-- {
			if sum.Op != OpAdd32F {
				return false
			}
			if a.term(sum.Args[0], row, k) {
				sum = matrixUnround(sum.Args[1])
			} else if a.term(sum.Args[1], row, k) {
				sum = matrixUnround(sum.Args[0])
			} else {
				return false
			}
		}
		if !a.term(sum, row, 0) {
			return false
		}
	}
	return true
}

func (a *affineTransform) term(v *Value, row, k int) bool {
	v = matrixUnround(v)
	var weight *Value
	if k < 3 {
		if v.Op != OpMul32F {
			return false
		}
		x, y := v.Args[0], v.Args[1]
		if x.Op != OpLoad || !matrixOffset(x.Args[0], a.matrix, 4*k+row) {
			x, y = y, x
		}
		v, weight = x, y
	}
	if v.Op != OpLoad || !matrixOffset(v.Args[0], a.matrix, 4*k+row) {
		return false
	}
	// Rows must agree on the matrix snapshot. The only intervening
	// writes allowed for array results are the private result stores.
	m := v.Args[1]
	if a.dst != nil {
		if m != a.before[row] {
			return false
		}
		m = a.before[0]
		if weight != nil && weight.Op != OpArgFloatReg && (weight.Op != OpLoad || weight.Args[1] != m) {
			return false
		}
	}
	if row == 0 {
		a.mem[k] = m
		if k < 3 {
			a.weight[k] = weight
		}
	}
	return a.mem[k] == m && (k == 3 || a.weight[k] == weight)
}
