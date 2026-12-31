// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ld

import (
	"bytes"
	"cmd/link/internal/loader"
	"internal/testenv"
	"math/rand/v2"
	"path/filepath"
	"testing"
)

func TestDeadcodeQueue(t *testing.T) {
	// Compare every visit with the previous one-symbol-per-entry heap.
	// Include group boundaries, duplicate visits and refilling an empty
	// group with a symbol below the current minimum.
	q := newDeadcodeQueue(16385)
	var want heap
	push := func(s loader.Sym) {
		want.push(s)
		q.push(s)
	}
	pop := func() {
		t.Helper()
		if q.empty() {
			t.Fatal("queue emptied too early")
		}
		if got, next := q.pop(), want.pop(); got != next {
			t.Fatalf("popped %d, want %d", got, next)
		}
		if q.empty() != want.empty() {
			t.Fatal("inconsistent empty state")
		}
	}
	for _, s := range []loader.Sym{16384, 128, 63, 64, 128, 127, 64, 1, 64} {
		push(s)
	}
	pop()
	pop()
	push(1)
	r := rand.New(rand.NewPCG(1, 2))
	for range 10000 {
		push(loader.Sym(1 + r.IntN(16384)))
		if r.IntN(3) != 0 {
			pop()
		}
	}
	for !want.empty() {
		pop()
	}
}

func TestDeadcode(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	t.Parallel()

	tmpdir := t.TempDir()

	tests := []struct {
		src      string
		pos, neg []string // positive and negative patterns
	}{
		{"reflectcall", nil, []string{"main.T.M"}},
		{"typedesc", nil, []string{"type:main.T"}},
		{"ifacemethod", nil, []string{"main.T.M"}},
		{"ifacemethod2", []string{"main.T.M"}, nil},
		{"ifacemethod3", []string{"main.S.M"}, nil},
		{"ifacemethod4", nil, []string{"main.T.M"}},
		{"ifacemethod5", []string{"main.S.M"}, nil},
		{"ifacemethod6", []string{"main.S.M"}, []string{"main.S.N"}},
		{"structof_funcof", []string{"main.S.M"}, []string{"main.S.N"}},
		{"globalmap", []string{"main.small", "main.effect"},
			[]string{"main.large"}},
	}
	for _, test := range tests {
		t.Run(test.src, func(t *testing.T) {
			t.Parallel()
			src := filepath.Join("testdata", "deadcode", test.src+".go")
			exe := filepath.Join(tmpdir, test.src+".exe")
			cmd := testenv.Command(t, testenv.GoToolPath(t), "build", "-ldflags=-dumpdep", "-o", exe, src)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%v: %v:\n%s", cmd.Args, err, out)
			}
			for _, pos := range test.pos {
				if !bytes.Contains(out, []byte(pos+"\n")) {
					t.Errorf("%s should be reachable. Output:\n%s", pos, out)
				}
			}
			for _, neg := range test.neg {
				if bytes.Contains(out, []byte(neg+"\n")) {
					t.Errorf("%s should not be reachable. Output:\n%s", neg, out)
				}
			}
		})
	}
}
