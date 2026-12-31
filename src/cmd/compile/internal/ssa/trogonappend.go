// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/base"
	"cmd/compile/internal/ir"
	"cmd/compile/internal/types"
)

// A large struct literal in append is materialized in an autotmp before
// the capacity test. Both paths then copy it into the final slot. Retain
// the SSA values evaluated before growslice and write them at the Move,
// avoiding a stack round trip. Dead auto elimination removes the staging
// stores. No change to evaluation order, length updates or the grow path.
func trogonAppend(f *Func) {
	mode := base.Debug.TrogonAppend
	if mode == 0 || !f.Config.optimize || (f.Config.arch != "amd64" && f.Config.arch != "arm64") {
		return
	}
	// Uses counts a single SSA address. Exclude any temp for which the
	// frontend emitted another live address, even in a different block.
	addresses := make(map[*ir.Name]int)
	var moves []*Value
	for _, b := range f.Blocks {
		for _, v := range b.Values {
			switch v.Op {
			case OpLocalAddr:
				addresses[v.Aux.(*ir.Name)]++
			case OpMove:
				if v.Args[0].Op == OpAddPtr && v.Args[1].Op == OpLocalAddr {
					moves = append(moves, v)
				}
			}
		}
	}
	for _, v := range moves {
		n := v.Args[1].Aux.(*ir.Name)
		size := v.AuxInt
		reason := trogonAppendSlot(v, n, addresses[n])
		if reason == "" && mode >= 2 {
			f.Warnl(v.Pos, "trogonappend %s: direct %d-byte literal", f.Name, size)
		} else if reason != "" && mode >= 3 {
			f.Warnl(v.Pos, "trogonappend %s: skipped %d-byte move (%s)", f.Name, size, reason)
		}
	}
}

func trogonAppendSlot(v *Value, n *ir.Name, addresses int) string {
	dst, src, mem := v.Args[0], v.Args[1], v.Args[2]
	t, ok := v.Aux.(*types.Type)
	if !ok || !t.IsStruct() || t.NotInHeap() || t.HasPointers() || v.AuxInt < 16 || v.AuxInt > 128 || t.Size() != v.AuxInt ||
		!dst.Type.IsPtr() || dst.Type.Elem() != t || n.Type() != t {
		return "type or size"
	}
	if n.Class != ir.PAUTO || !n.AutoTemp() || n.Addrtaken() || addresses != 1 {
		return "shared or named source"
	}
	// In-place append writes the new length after joining the normal
	// and grow paths. The literal must dominate both and be constructed
	// in the block that tested capacity.
	join := mem
	if join.Op == OpStore && join.Args[1].Type.IsInteger() && join.Block == v.Block {
		join = join.MemoryArg()
	}
	if join.Op != OpPhi || join.Block != v.Block || len(join.Args) != 2 ||
		src.Block.Kind != BlockIf || !v.Block.Func.Sdom().IsAncestorEq(src.Block, v.Block) {
		return "capacity check"
	}
	var m *Value
	for i, pred := range join.Block.Preds {
		if pred.b == src.Block {
			m = join.Args[i]
		}
	}
	if m == nil {
		return "nonlocal initialization"
	}
	// Account for *every* address use: one zero, one copy and one
	// single-use OffPtr per scalar field. No escaping address, alias,
	// dynamic index, additional load, call or intervening write.
	var fields [8]*Value
	k := 0
	for m.Op == OpStore && m.Block == src.Block {
		addr, val := m.Args[0], m.Args[1]
		if k == len(fields) || addr.Op != OpOffPtr || addr.Args[0] != src || addr.Uses != 1 ||
			(!val.Type.IsInteger() && !val.Type.IsFloat() && !val.Type.IsBoolean()) ||
			!copyCompatibleType(m.Aux.(*types.Type), val.Type) || addr.AuxInt < 0 || addr.AuxInt > v.AuxInt-val.Type.Size() {
			return "non-scalar or shared field"
		}
		fields[k] = m
		k++
		m = m.MemoryArg()
	}
	if m.Op != OpZero || m.Block != src.Block || m.Args[0] != src || m.AuxInt != v.AuxInt ||
		m.Aux != t || src.Uses != int32(k+2) {
		return "incomplete initialization or extra use"
	}
	// The destination is computed only after the capacity test. Use the
	// original memory input here, retaining the order of field writes.
	b := v.Block
	out := b.NewValue2IA(v.Pos, OpZero, types.TypeMem, v.AuxInt, t, dst, mem)
	for k > 0 {
		k--
		st := fields[k]
		addr := st.Args[0]
		to := b.NewValue1I(v.Pos, OpOffPtr, addr.Type, addr.AuxInt, dst)
		out = b.NewValue3A(v.Pos, OpStore, types.TypeMem, st.Aux, to, st.Args[1], out)
	}
	v.copyOf(out)
	return ""
}
