// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package test

import (
	"internal/testenv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Keep the body between the default and extended budgets. Both callee
// eligibility and the decision at the call site must agree on the credit.
func TestTrogonVecInline(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "vector.go")
	const program = `package vector
type V TYPE
func shift(p []V, i int, d V) {
    p[i][0] += d[0]
    p[i][1] += d[1]
    p[i+1][0] -= d[0]
    p[i+1][1] -= d[1]
    p[i+2][0] += d[0]
    p[i+2][1] += d[1]
    p[i+3][0] -= d[0]
    p[i+3][1] -= d[1]
}
func apply(p []V,d V){shift(p,0,d)}
`
	for _, tc := range []struct {
		typ, flag string
		want      bool
	}{
		{"[3]float32", "0", false},
		{"[3]float32", "1", true},
		{"[2]float64", "1", true},
		{"[4]float32", "1", true},
		{"[9]float64", "1", true},
		{"[16]float32", "1", true},
		{"[16]float32", "2", false},
		{"[5]float32", "1", false},
		{"[3]int32", "1", false},
		{"[]float32", "1", false},
	} {
		if err := os.WriteFile(src, []byte(strings.ReplaceAll(program, "TYPE", tc.typ)), 0600); err != nil {
			t.Fatal(err)
		}
		cmd := testenv.Command(t, testenv.GoToolPath(t), "tool", "compile", "-m=2", "-d=trogonvec="+tc.flag, "-o", filepath.Join(dir, "vector.o"), src)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		if strings.Contains(string(out), "inlining call to shift") != tc.want {
			t.Errorf("%s with trogonvec=%s: want inline=%v\n%s", tc.typ, tc.flag, tc.want, out)
		}
	}
}

// Give only hot -> shift a profile edge. The same helper at a cold site
// must not inherit the extra credit. A much larger body must stay out of
// line in profile mode, even when the default PGO budget would accept it.
func TestTrogonVecProfile(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "math.go")
	profile := filepath.Join(dir, "hot.profile")
	if err := os.WriteFile(profile, []byte("GO PREPROFILE V1\nvector.hot\nvector.shift\n0 100\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		typ, flag   string
		count, want int
	}{
		{"[16]float32", "2", 10, 1},
		{"[16]float32", "2", 45, 0},
		{"[16]float32", "0", 45, 1},
		{"[4][4]float32", "2", 45, 0},
		{"[3][3]float64", "2", 45, 0},
		{"[3][4]float64", "2", 45, 1},
	} {
		stmt := "p[i][0] += d[0]\n"
		if strings.Contains(tc.typ, "][") {
			stmt = "p[i][0][0] += d[0][0]\n"
		}
		program := "package vector\ntype V " + tc.typ + "\nfunc shift(p []V, i int, d V) {\n" +
			strings.Repeat(stmt, tc.count) + "}\n" +
			"func hot(p []V,d V){shift(p,0,d)}\nfunc cold(p []V,d V){shift(p,1,d)}\n"
		if err := os.WriteFile(src, []byte(program), 0600); err != nil {
			t.Fatal(err)
		}
		cmd := testenv.Command(t, testenv.GoToolPath(t), "tool", "compile", "-p", "vector", "-m",
			"-d=trogonvec="+tc.flag, "-pgoprofile="+profile, "-o", filepath.Join(dir, "vector.o"), src)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		if got := strings.Count(string(out), "inlining call to shift"); got != tc.want {
			t.Errorf("%+v: got %d inlined calls\n%s", tc, got, out)
		}
	}
}
