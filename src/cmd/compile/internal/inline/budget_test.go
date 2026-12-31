// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package inline

import (
	"cmd/compile/internal/base"
	"cmd/compile/internal/ir"
	"cmd/compile/internal/pgoir"
	"cmd/compile/internal/typecheck"
	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"cmd/internal/src"
	"cmd/internal/sys"
	"testing"
)

func init() {
	types.PtrSize, types.RegSize, types.MaxWidth = 8, 8, 1<<50
	base.Ctxt = &obj.Link{Arch: &obj.LinkArch{Arch: &sys.Arch{Alignment: 1, CanMergeLoads: true}}}
	typecheck.InitUniverse()
}

func budgetCall(t testing.TB) (*ir.CallExpr, *ir.Func, *ir.Func) {
	mode, edges := base.Debug.TrogonVec, candHotEdgeMap
	t.Cleanup(func() { base.Debug.TrogonVec, candHotEdgeMap = mode, edges })
	base.Debug.TrogonVec = 1
	candHotEdgeMap = make(map[pgoir.CallSiteInfo]struct{})
	file := src.NewFileBase("math.go", "math.go")
	pos := func(line uint) src.XPos {
		return base.Ctxt.PosTable.XPos(src.MakePos(file, line, 1))
	}
	caller := ir.NewFunc(pos(10), pos(10), &types.Sym{Name: "caller"}, types.NewSignature(nil, nil, nil))
	vec := types.NewArray(types.Types[types.TFLOAT32], 3)
	params := []*types.Field{
		types.NewField(pos(1), nil, types.NewSlice(vec)),
		types.NewField(pos(1), nil, types.Types[types.TINT]),
		types.NewField(pos(1), nil, vec),
	}
	callee := ir.NewFunc(pos(1), pos(1), &types.Sym{Name: "shift"}, types.NewSignature(nil, params, nil))
	callee.Inl = new(ir.Inline)
	return ir.NewCallExpr(pos(13), ir.OCALLFUNC, callee.Nname, nil), caller, callee
}

func TestInlineCostBudget(t *testing.T) {
	n, caller, callee := budgetCall(t)
	edge := pgoir.CallSiteInfo{Caller: caller, LineOffset: 3}
	check := func(cost int32, big, once, wantHot bool, rejectAt int32) {
		t.Helper()
		callee.Inl.Cost = cost
		ok, limit, metric, hot := inlineCostOK(n, caller, callee, big, once)
		if ok != (rejectAt == 0) || limit != rejectAt || metric != cost || hot != wantHot {
			t.Errorf("cost=%d big=%t once=%t got (%t, %d, %d, %t), want limit=%d hot=%t", cost, big, once, ok, limit, metric, hot, rejectAt, wantHot)
		}
	}
	check(80, false, false, false, 0)
	check(120, false, false, false, 0)
	check(121, false, false, false, 120)
	check(21, true, false, false, 20)
	candHotEdgeMap[edge] = struct{}{}
	check(20, true, false, true, 0)
	check(21, true, false, false, 20)
	base.Debug.TrogonVec = 2
	check(320, false, false, true, 0)
	check(321, false, false, false, 320)
	saved := inlineHotMaxBudget
	t.Cleanup(func() { inlineHotMaxBudget = saved })
	inlineHotMaxBudget = 200
	check(201, false, false, false, 200)
	delete(candHotEdgeMap, edge)
	base.Debug.TrogonVec = 1
	callee.ClosureParent = caller
	check(160, false, false, false, 0)
	check(800, true, true, false, 0)
	callee.ClosureVars = []*ir.Name{ir.NewNameAt(n.Pos(), &types.Sym{Name: "captured"}, types.TypeVec128)}
	check(1280, false, false, false, 0)
	// SIMD parameters take precedence over both math arrays and captures.
	callee.Type().Params()[0].Type = callee.Type().Params()[2].Type
	callee.Type().Params()[2].Type = types.TypeVec128
	check(241, false, false, false, 240)
}

func BenchmarkInlineCostBudget(b *testing.B) {
	n, caller, callee := budgetCall(b)
	for _, tc := range []struct {
		name string
		cost int32
	}{{"Cheap", 35}, {"Vector", 100}, {"Rejected", 150}} {
		b.Run(tc.name, func(b *testing.B) {
			callee.Inl.Cost = tc.cost
			for b.Loop() {
				inlineCostOK(n, caller, callee, false, false)
			}
		})
	}
}
