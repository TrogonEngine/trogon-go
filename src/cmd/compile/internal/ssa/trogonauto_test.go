// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"testing"
)

func TestTrogonMatchLimits(t *testing.T) {
	elem := testTypes.Float32
	entry := &Block{}
	body := &Block{Func: &Func{Entry: entry}}
	add := func(x, y *Value) *Value {
		return &Value{Op: OpAdd32F, Type: elem, Block: body, Args: []*Value{x, y}}
	}
	round := func(x *Value) *Value {
		return &Value{Op: OpRound32F, Type: elem, Block: body, Args: []*Value{x}}
	}
	leaf := func(depth int) *Value {
		v := &Value{Op: OpArgFloatReg, Type: elem, Block: entry}
		for ; depth < 5; depth++ {
			v = round(v)
		}
		return v
	}

	// Maximize the postorder plan by placing all four binary operations
	// near the root, then filling in every remaining level with rounding.
	left := add(add(leaf(3), leaf(3)), leaf(2))
	right := add(leaf(2), leaf(2))
	root := add(left, right)
	p := trogonPack{body: body, elem: elem}
	if index := p.match(root, 0); int(index) != len(p.order)-1 {
		t.Fatalf("root index = %d, want %d", index, len(p.order)-1)
	}
	p = trogonPack{body: body, elem: elem}
	if p.match(round(root), 0) >= 0 {
		t.Fatal("accepted expression exceeding depth limit")
	}
	p = trogonPack{body: body, elem: elem}
	index := p.match(add(left, left), 0)
	if index < 0 || p.order[index].x != p.order[index].y || p.arithmetic != 3 {
		t.Fatal("duplicate steps for a shared operand")
	}
}

// Measure compiler work separately from running the resulting program. The
// matcher must visit both products and preserve their explicit rounding.
func BenchmarkTrogonMatch(b *testing.B) {
	c := testConfig(b)
	t := c.config.Types
	elem := t.Float32
	array := types.NewArray(elem, 9)
	fn := c.Fun("entry",
		Bloc("entry",
			Valu("init", OpInitMem, types.TypeMem, 0, nil),
			Valu("sp", OpSP, t.Uintptr, 0, nil),
			Valu("a", OpLocalAddr, array.PtrTo(), 0, c.Temp(array), "sp", "init"),
			Valu("b", OpLocalAddr, array.PtrTo(), 0, c.Temp(array), "sp", "init"),
			Valu("u", OpArgFloatReg, elem, 0, nil),
			Valu("v", OpArgFloatReg, elem, 1, nil),
			Valu("offset", OpConst64, t.Int64, 0, nil),
			Goto("body")),
		Bloc("body",
			Valu("p", OpAddPtr, elem.PtrTo(), 0, nil, "a", "offset"),
			Valu("q", OpAddPtr, elem.PtrTo(), 0, nil, "b", "offset"),
			Valu("x", OpLoad, elem, 0, nil, "p", "init"),
			Valu("y", OpLoad, elem, 0, nil, "q", "init"),
			Valu("xu", OpMul32F, elem, 0, nil, "x", "u"),
			Valu("yv", OpMul32F, elem, 0, nil, "y", "v"),
			Valu("left", OpRound32F, elem, 0, nil, "xu"),
			Valu("right", OpRound32F, elem, 0, nil, "yv"),
			Valu("blend", OpAdd32F, elem, 0, nil, "left", "right"),
			Exit("init")))
	body, mem := fn.blocks["body"], fn.values["init"]
	dst, off, expr := fn.values["p"], fn.values["offset"], fn.values["blend"]
	b.ReportAllocs()
	for b.Loop() {
		p := trogonPack{body: body, mem: mem, offset: off, elem: elem, n: 9}
		if !p.address(dst) || p.match(expr, 0) < 0 || p.arithmetic != 3 {
			b.Fatal("failed to match blend")
		}
	}
}
