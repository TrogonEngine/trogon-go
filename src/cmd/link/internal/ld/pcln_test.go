// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ld

import (
	"cmd/link/internal/loader"
	"slices"
	"testing"
)

func TestWalkFuncsOrder(t *testing.T) {
	ldr := loader.NewLoader(0, &loader.ErrorReporter{})
	ctxt := &Link{loader: ldr}
	// Include sparse symbols on either side of a bitmap word boundary.
	// The name table relies on visiting symbols in first-use order.
	var syms [101]loader.Sym
	for i := range syms {
		syms[i] = ldr.CreateExtSym("", 0)
	}
	in := []loader.Sym{syms[100], syms[31], syms[30], syms[100], syms[0], syms[31]}
	want := []loader.Sym{syms[100], syms[31], syms[30], syms[0]}
	var got []loader.Sym
	walkFuncs(ctxt, in, func(s loader.Sym) { got = append(got, s) })
	if !slices.Equal(got, want) {
		t.Fatalf("walkFuncs visited %v, want %v", got, want)
	}
}
