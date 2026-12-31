// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/base"
	"cmd/compile/internal/types"
)

// trogonAuto runs immediately before lowering, after bounds check elimination.
// Only recognize complete, unit-stride loops over local float arrays. Avoid
// reassociating expressions, reducing lanes or assuming slices do not overlap.
func trogonAuto(f *Func) {
	if base.Debug.TrogonAuto == 0 || !f.Config.optimize || f.Config.SoftFloat ||
		(f.Config.arch != "amd64" && f.Config.arch != "arm64") {
		return
	}
	changed := false
	amd64 := f.Config.arch == "amd64"
	for _, h := range f.Blocks {
		if amd64 {
			for _, v := range h.Values {
				if v.Op == OpMove {
					trogonCallCopy(v)
				}
			}
		}
		// Most blocks aren't even candidate loop headers. Avoid entering
		// the matcher (and setting up its scratch space) for those.
		if h.Kind == BlockIf && len(h.Preds) == 2 && len(h.Values) == 3 && trogonArrayLoop(h) {
			changed = true
		}
	}
	if changed {
		f.invalidateCFG()
		deadcode(f)
	}
}

// Inlined math.Float32bits and Float64bits leave a temporary stack store
// until elimUnreadAutos. When only the bit transfer remains, load straight
// into an integer register. Keep the original block, memory, offset and
// index so the access cannot cross a write or change a faulting address.
func trogonBitLoads(f *Func) {
	if base.Debug.TrogonAuto == 0 || f.Config.arch != "amd64" || !f.Config.optimize || f.Config.SoftFloat {
		return
	}
	for _, b := range f.Blocks {
		for _, v := range b.Values {
			if v.Op != OpAMD64MOVLf2i && v.Op != OpAMD64MOVQf2i {
				continue
			}
			x := v.Args[0]
			if x.Uses != 1 || x.Type.Size() != v.Type.Size() || !v.Type.IsInteger() {
				continue
			}
			switch x.Op {
			case OpAMD64MOVSSload:
				x.Op = OpAMD64MOVLload
			case OpAMD64MOVSSloadidx1:
				x.Op = OpAMD64MOVLloadidx1
			case OpAMD64MOVSSloadidx4:
				x.Op = OpAMD64MOVLloadidx4
			case OpAMD64MOVSDload:
				x.Op = OpAMD64MOVQload
			case OpAMD64MOVSDloadidx1:
				x.Op = OpAMD64MOVQloadidx1
			case OpAMD64MOVSDloadidx8:
				x.Op = OpAMD64MOVQloadidx8
			default:
				continue
			}
			x.Type = v.Type
			v.copyOf(x)
		}
	}
}

// Keep copies into and out of ABI stack slots aligned with the groups
// written by trogonArrayLoop. A last, overlapping MOVUPS can otherwise
// span two preceding stores and stall the caller on store forwarding.
func trogonCallCopy(v *Value) {
	size := v.AuxInt
	if size < 8 || size > 128 || size%16 == 0 {
		return
	}
	t, _ := v.Aux.(*types.Type)
	if t == nil || !t.IsArray() || !t.Elem().IsFloat() || t.NumElem() > 16 || t.Size() != size {
		return
	}
	dst, src, mem := v.Args[0], v.Args[1], v.Args[2]
	slot := func(a *Value) bool { return a.Op == OpOffPtr && a.Args[0].Op == OpSP }
	if !slot(dst) && !slot(src) {
		return
	}
	b, m := v.Block, mem
	off := int64(0)
	// All reads use the original memory, even when a move can overlap.
	for ; off+16 <= size; off += 16 {
		x := b.NewValue2I(v.Pos, OpAMD64MOVOload, types.TypeInt128, off, src, mem)
		m = b.NewValue3I(v.Pos, OpAMD64MOVOstore, types.TypeMem, off, dst, x, m)
	}
	load, store, typ := OpAMD64MOVLload, OpAMD64MOVLstore, types.Types[types.TUINT32]
	if t.Elem().Size() == 8 {
		load, store, typ = OpAMD64MOVQload, OpAMD64MOVQstore, types.Types[types.TUINT64]
	}
	for ; off < size; off += t.Elem().Size() {
		x := b.NewValue2I(v.Pos, load, typ, off, src, mem)
		m = b.NewValue3I(v.Pos, store, types.TypeMem, off, dst, x, m)
	}
	v.copyOf(m)
}

func trogonArrayLoop(h *Block) bool {
	// for i := 0; i < len(z); i++ { z[i] = expression(x[i], y[i], ...) }
	body := h.Succs[0].b
	if body.Kind != BlockPlain || len(body.Preds) != 1 || body.Succs[0].b != h {
		return false
	}
	back := body.Succs[0].i
	test := h.Controls[0]
	if test.Op != OpLess64 || test.Block != h {
		return false
	}
	i, limit := test.Args[0], test.Args[1]
	// The index must be used only by the comparison, step and address
	// offset. Leave escaping indices and other live-out values alone.
	if i.Op != OpPhi || i.Block != h || i.Uses != 3 || limit.Op != OpConst64 {
		return false
	}
	if limit.AuxInt < 2 || limit.AuxInt > 16 {
		return false
	}
	init, inc := i.Args[1-back], i.Args[back]
	if init.Op != OpConst64 || init.AuxInt != 0 || inc.Op != OpAdd64 ||
		inc.Args[0] != i || inc.Args[1].Op != OpConst64 || inc.Args[1].AuxInt != 1 {
		return false
	}
	var mem *Value
	for _, v := range h.Values {
		if v.Op == OpPhi && v.Type.IsMemory() {
			mem = v
		}
	}
	if mem == nil {
		return false
	}
	store := mem.Args[back]
	if store.Op != OpStore || store.Block != body || store.Args[2] != mem {
		return false
	}

	dst, op := store.Args[0], store.Args[1]
	t := op.Type
	if !t.IsFloat() || store.Aux != t || dst.Op != OpAddPtr {
		return false
	}
	size := limit.AuxInt * t.Size()
	offset := dst.Args[1]
	if offset.Op != OpLsh64x64 || offset.Args[0] != i || offset.Args[1].Op != OpConst64 ||
		1<<uint64(offset.Args[1].AuxInt) != t.Size() {
		return false
	}
	// Build a short postorder list before emitting any instructions. A failed
	// match must leave the original loop intact.
	arm := h.Func.Config.arch == "arm64"
	p := trogonPack{body: body, mem: mem, offset: offset, elem: t, n: limit.AuxInt, arm: arm}
	if !p.address(dst) {
		return false
	}
	root := p.match(op, 0)
	if root < 0 || !p.hasLoad || p.arithmetic == 0 {
		return false
	}
	// The backedge must not hide instrumentation, extra stores or calls.
	for _, v := range body.Values {
		if v != inc && v != store && v != offset && v != dst && v.Op != OpConst64 && !p.used(v) {
			return false
		}
	}

	m := mem.Args[1-back]
	load, write, vec := OpAMD64MOVOload, OpAMD64MOVOstore, types.TypeInt128
	if arm {
		load, write, vec = OpARM64FMOVQload, OpARM64FMOVQstore, types.TypeVec128
	}
	off := int64(0)
	for ; off+16 <= size; off += 16 {
		for j := range p.count {
			step := &p.order[j]
			v := step.src
			switch v.Op {
			case OpArgFloatReg, OpConst32F, OpConst64F:
				// Broadcast the invariant once, then reuse it for every chunk.
				if off == 0 {
					step.result = trogonBroadcast(h, v, vec, arm)
				}
			case OpLoad:
				step.result = h.NewValue2I(v.Pos, load, vec, off, v.Args[0].Args[0], m)
			case OpRound32F, OpRound64F:
				// Every vector operation already rounds at the element width.
				step.result = p.order[step.x].result
			default:
				step.result = h.NewValue2(v.Pos, step.packed, vec, p.order[step.x].result, p.order[step.y].result)
			}
		}
		m = h.NewValue3I(store.Pos, write, types.TypeMem, off, dst.Args[0], p.order[root].result, m)
	}
	// Use exact-width loads and stores for an incomplete group. In
	// particular, never load past a three-component vector or re-read
	// already updated lanes of an in-place operation.
	for ; off < size; off += t.Size() {
		for j := range p.count {
			step := &p.order[j]
			v := step.src
			switch v.Op {
			case OpArgFloatReg, OpConst32F, OpConst64F:
				step.result = v
			case OpLoad:
				a := v.Args[0]
				ptr := h.NewValue1I(a.Pos, OpOffPtr, a.Type, off, a.Args[0])
				step.result = h.NewValue2(v.Pos, OpLoad, t, ptr, m)
			case OpRound32F, OpRound64F:
				step.result = h.NewValue1(v.Pos, v.Op, t, p.order[step.x].result)
			default:
				step.result = h.NewValue2(v.Pos, v.Op, t, p.order[step.x].result, p.order[step.y].result)
			}
		}
		ptr := h.NewValue1I(dst.Pos, OpOffPtr, dst.Type, off, dst.Args[0])
		m = h.NewValue3A(store.Pos, OpStore, types.TypeMem, t, ptr, p.order[root].result, m)
	}
	i.copyOf(limit)
	mem.copyOf(m)
	removeBranch(h, positive)
	h.Likely = BranchUnknown
	return true
}

// Resolve operand indices and target instructions once, then reuse the
// same postorder plan for every vector group and scalar tail element.
type trogonStep struct {
	src, result *Value
	packed      Op
	x, y        int8
}

type trogonPack struct {
	body        *Block
	mem, offset *Value
	elem        *types.Type
	n           int64
	arm         bool
	hasLoad     bool
	arithmetic  int
	// Four binary operations give at most five leaves. At depths 0..5
	// there are at most 1, 2, 4, 5, 5, 5 distinct nodes respectively.
	order [22]trogonStep
	count int8
}

// Include matched load addresses when checking the rest of the loop body.
func (p *trogonPack) used(v *Value) bool {
	for i := range p.count {
		src := p.order[i].src
		if src == v || src.Op == OpLoad && src.Args[0] == v {
			return true
		}
	}
	return false
}

func (p *trogonPack) address(addr *Value) bool {
	if addr.Op != OpAddPtr || addr.Args[1] != p.offset {
		return false
	}
	// Local roots with identical indexing are either disjoint or identical.
	// Never assume that pointer parameters or shifted windows do not alias.
	root := addr.Args[0]
	if root.Op != OpLocalAddr || !root.Type.IsPtr() {
		return false
	}
	a := root.Type.Elem()
	return a.IsArray() && a.NumElem() == p.n && a.Elem() == p.elem
}

// match returns the step computing v, or -1 for an unsupported expression.
func (p *trogonPack) match(v *Value, depth int) int8 {
	if v.Type != p.elem || depth > 5 {
		return -1
	}
	for i := range p.count {
		if p.order[i].src == v {
			return i
		}
	}
	step := trogonStep{src: v}
	switch v.Op {
	case OpArgFloatReg, OpConst32F, OpConst64F:
		if v.Block != p.body.Func.Entry {
			return -1
		}
	case OpLoad:
		if v.Args[1] != p.mem || !p.address(v.Args[0]) {
			return -1
		}
		p.hasLoad = true
	case OpRound32F, OpRound64F:
		step.x = p.match(v.Args[0], depth+1)
		if step.x < 0 {
			return -1
		}
	default:
		step.packed = trogonPackedOp(v.Op, p.arm)
		if v.Block != p.body || step.packed == OpInvalid {
			return -1
		}
		// Bound code growth and leave implicit multiply-add contraction to
		// the regular backend. Explicit rounding permits a separate product.
		p.arithmetic++
		if p.arithmetic > 4 {
			return -1
		}
		if base.Debug.TrogonNoFMA == 0 && v.Op != OpMul32F && v.Op != OpMul64F {
			for _, arg := range v.Args {
				if arg.Op == OpMul32F || arg.Op == OpMul64F {
					return -1
				}
			}
		}
		step.x = p.match(v.Args[0], depth+1)
		if step.x < 0 {
			return -1
		}
		step.y = p.match(v.Args[1], depth+1)
		if step.y < 0 {
			return -1
		}
	}
	if int(p.count) == len(p.order) {
		return -1
	}
	index := p.count
	p.order[index] = step
	p.count++
	return index
}

func trogonPackedOp(op Op, arm bool) Op {
	var sse, neon Op
	switch op {
	case OpAdd32F:
		sse, neon = OpAMD64ADDPS, OpARM64VFADD4S
	case OpSub32F:
		sse, neon = OpAMD64SUBPS, OpARM64VFSUB4S
	case OpMul32F:
		sse, neon = OpAMD64MULPS, OpARM64VFMUL4S
	case OpAdd64F:
		sse, neon = OpAMD64ADDPD, OpARM64VFADD2D
	case OpSub64F:
		sse, neon = OpAMD64SUBPD, OpARM64VFSUB2D
	case OpMul64F:
		sse, neon = OpAMD64MULPD, OpARM64VFMUL2D
	default:
		return OpInvalid
	}
	if arm {
		return neon
	}
	return sse
}

func trogonBroadcast(h *Block, v *Value, vec *types.Type, arm bool) *Value {
	op, imm := OpAMD64PSHUFD, int64(0)
	if arm {
		op = OpARM64VDUPSbcast
		if v.Type.Size() == 8 {
			op = OpARM64VDUPDbcast
		}
	} else if v.Type.Size() == 8 {
		imm = 0x44 // Repeat the two low 32-bit words in order.
	}
	return h.NewValue1I(v.Pos, op, vec, imm, v)
}
