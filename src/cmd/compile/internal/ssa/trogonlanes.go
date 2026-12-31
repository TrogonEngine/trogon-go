// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/base"
	"cmd/compile/internal/ir"
	"cmd/compile/internal/types"
)

// trogonLanes exposes constant components of small float arrays to SSA
// after inlining. Arrays with dynamic indexes still use their usual memory
// representation. Do not change CanSSA, argument passing or array layout.
func trogonLanes(f *Func) {
	if base.Debug.TrogonLanes == 0 || !f.Config.optimize || f.Config.SoftFloat || f.Config.PtrSize != 8 {
		return
	}
	for _, b := range f.Blocks {
		for _, v := range b.Values {
			if v.Op == OpMove && trogonLocalVector(v.Args[0]) {
				t, ok := v.Aux.(*types.Type)
				if ok && t == v.Args[0].Type.Elem() && t.Size() == v.AuxInt {
					trogonSplitVector(v, t)
				}
			}
		}
	}
	for _, b := range f.Blocks {
		for _, v := range b.Values {
			if v.Op == OpLoad && v.Type.IsFloat() {
				trogonForwardLane(v)
			}
		}
	}
}

func trogonLocalVector(a *Value) bool {
	if a.Op != OpLocalAddr || !a.Type.IsPtr() {
		return false
	}
	n, ok := a.Aux.(*ir.Name)
	if !ok || n.Class != ir.PAUTO || n.Addrtaken() {
		return false
	}
	t := a.Type.Elem()
	return t.IsArray() && t.NumElem() >= 2 && t.NumElem() <= 4 && t.Elem().IsFloat()
}

func trogonSplitVector(v *Value, t *types.Type) {
	dst, src, mem := v.Args[0], v.Args[1], v.Args[2]
	b, et := v.Block, t.Elem()
	ptr := types.NewPtr(et)
	m := mem
	for off := int64(0); off < t.Size(); off += et.Size() {
		// Read every lane from the original memory, including for a
		// self-copy. Never reuse a load across the move's writes.
		from := b.NewValue1I(v.Pos, OpOffPtr, ptr, off, src)
		x := b.NewValue2(v.Pos, OpLoad, et, from, mem)
		to := b.NewValue1I(v.Pos, OpOffPtr, ptr, off, dst)
		if off+et.Size() == t.Size() {
			v.reset(OpStore)
			v.Aux = et
			v.AddArg3(to, x, m)
			return
		}
		m = b.NewValue3A(v.Pos, OpStore, types.TypeMem, et, to, x, m)
	}
}

// The generic rules see only a few intervening stores. A pair of Vec3s
// plus a zero-initialized result can already hide the first operand.
// Stop at aliasing writes, calls, memory phis and all other barriers.
func trogonForwardLane(v *Value) {
	p, m := v.Args[0], v.Args[1]
	if p.Op != OpOffPtr || !trogonLocalVector(p.Args[0]) {
		return
	}
	size := v.Type.Size()
	for range 24 {
		var n int64
		switch m.Op {
		case OpStore:
			n = m.Aux.(*types.Type).Size()
			if n == size && isSamePtr(p, m.Args[0]) && copyCompatibleType(v.Type, m.Args[1].Type) {
				v.copyOf(m.Args[1])
				return
			}
		case OpZero, OpMove:
			n = m.AuxInt
		default:
			return
		}
		if !disjoint(p, size, m.Args[0], n) {
			return
		}
		m = m.MemoryArg()
	}
}
