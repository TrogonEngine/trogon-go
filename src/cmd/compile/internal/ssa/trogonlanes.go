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

// A scalar lane can stay in a register across a conditional assignment if
// every incoming edge supplies its value. Never insert a speculative load.
// Level 1 retains the original straight-line search. Level 2 also follows
// two small joins, with a single work limit for the complete load.
func trogonForwardLane(v *Value) {
	p, m := v.Args[0], v.Args[1]
	if p.Op != OpOffPtr || !trogonLocalVector(p.Args[0]) {
		return
	}
	q := trogonLaneSearch{ptr: p, typ: v.Type, left: 24}
	depth := 0
	if base.Debug.TrogonLanes >= 2 {
		q.left = 96
		depth = 2
	}
	if src := q.find(m, depth); src != nil {
		v.copyOf(src)
	}
}

type trogonLaneSearch struct {
	ptr  *Value
	typ  *types.Type
	left int
	// A later join often reaches the same earlier phi through two
	// chains of unrelated stores. Reuse that result within this load.
	joined, value *Value
}

func (q *trogonLaneSearch) find(m *Value, depth int) *Value {
	size := q.typ.Size()
	for range 24 {
		if q.left == 0 {
			return nil
		}
		q.left--
		var n int64
		switch m.Op {
		case OpStore:
			n = m.Aux.(*types.Type).Size()
			if n == size && isSamePtr(q.ptr, m.Args[0]) && copyCompatibleType(q.typ, m.Args[1].Type) {
				return m.Args[1]
			}
		case OpZero, OpMove:
			n = m.AuxInt
		case OpPhi:
			if m == q.joined {
				return q.value
			}
			if depth == 0 || len(m.Args) < 2 || len(m.Args) > 4 || len(m.Args) != len(m.Block.Preds) {
				return nil
			}
			var inputs [4]*Value
			dom := m.Block.Func.Sdom()
			same := true
			for i, mem := range m.Args {
				pred := m.Block.Preds[i].Block()
				if dom.IsAncestorEq(m.Block, pred) {
					return nil
				}
				x := q.find(mem, depth-1)
				if x == nil || !dom.IsAncestorEq(x.Block, pred) {
					return nil
				}
				inputs[i] = x
				same = same && x == inputs[0]
			}
			if same {
				return inputs[0]
			}
			// Preserve the memory phi's predecessor ordering. Existing
			// loads along each edge retain their original memory input.
			phi := m.Block.NewValue0(m.Pos, OpPhi, q.typ)
			phi.AddArgs(inputs[:len(m.Args)]...)
			q.joined, q.value = m, phi
			if base.Debug.TrogonLanes >= 3 {
				m.Block.Func.Warnl(m.Pos, "trogon lanes: merged %d incoming values for byte offset %d", len(m.Args), q.ptr.AuxInt)
			}
			return phi
		default:
			return nil
		}
		if !disjoint(q.ptr, size, m.Args[0], n) {
			if base.Debug.TrogonLanes < 2 || !trogonArgumentElement(m.Args[0]) {
				return nil
			}
		}
		m = m.MemoryArg()
	}
	return nil
}

// A slice passed into this function cannot contain the storage of a
// non-address-taken local in this frame. Only follow a direct slice
// argument. Slices constructed here may point at a local array.
func trogonArgumentElement(p *Value) bool {
	for p.Op == OpOffPtr {
		p = p.Args[0]
	}
	if p.Op == OpAddPtr {
		p = p.Args[0]
	}
	return p.Op == OpSlicePtr && p.Args[0].Op == OpArg && p.Args[0].Type.IsSlice()
}
