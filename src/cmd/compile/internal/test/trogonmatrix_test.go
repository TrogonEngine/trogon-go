// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package test

import (
	"fmt"
	"internal/testenv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTrogonMatrix(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "matrix.go")
	var program strings.Builder
	program.WriteString("package main\ntype M [16]float32\n")
	for _, n := range []int{4, 8, 12, 16} {
		fmt.Fprintf(&program, "//go:noinline\nfunc product%d(a M, b [%d]float32) [%d]float32 { return [%d]float32{\n", n, n, n, n)
		for i := range n {
			for k := range 4 {
				if k != 0 {
					program.WriteByte('+')
				}
				fmt.Fprintf(&program, "a[%d]*b[%d]", i%4+4*k, i/4*4+k)
			}
			program.WriteString(",\n")
		}
		program.WriteString("}}\n")
	}
	// Near matches must not lose a sign, an index, or an observable store.
	vec := strings.SplitN(program.String(), "//go:noinline", 3)[1]
	for _, bad := range []struct{ name, old, replacement string }{
		{"shifted", "a[15]*b[3]", "a[14]*b[3]"},
		{"minus", "+a[8]", "-a[8]"},
		{"effect", "{ return", "{ count++; return"},
		{"grouping", "a[0]*b[0]+a[4]*b[1]+a[8]*b[2]", "a[0]*b[0]+(a[4]*b[1]+a[8]*b[2])"},
	} {
		code := strings.Replace(vec, bad.old, bad.replacement, 1)
		if code == vec {
			t.Fatalf("missing test pattern %q", bad.old)
		}
		program.WriteString("//go:noinline" + strings.Replace(code, "product4", bad.name, 1))
	}
	program.WriteString(`
var count int
func main() {
	var a, b M
	for i := range a {
		a[i]=float32(7*i-25)/11
		b[i]=float32(9*i-49)/13
	}
	x:=product4(a,[4]float32(b[:4]))
	y:=product8(a,[8]float32(b[:8]))
	z:=product12(a,[12]float32(b[:12]))
	w:=product16(a,b)
	for _, out:=range [][]float32{x[:],y[:],z[:],w[:]} {
		for i, got:=range out {
			want:=float32(a[i%4]*b[i/4*4])
			for k:=1;k<4;k++ {
				want+=float32(a[i%4+4*k]*b[i/4*4+k])
			}
			if got!=want {panic("wrong component")}
		}
	}
	effect(a,[4]float32{})
	if count!=1 {panic("lost side effect")}
}`)
	if err := os.WriteFile(src, []byte(program.String()), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		level, flags string
		packed       bool
	}{
		{"v1", "trogonmatrix=0", false},
		{"v1", "trogonmatrix=1", true},
		{"v2", "trogonmatrix=2", true},
		{"v3", "trogonmatrix=1", false},
		{"v3", "trogonmatrix=1,trogonnofma=1", true},
		{"v4", "trogonmatrix=1", false},
	} {
		cmd := testenv.Command(t, testenv.GoToolPath(t), "tool", "compile", "-S", "-d="+tc.flags+",ssa/check/on", "-o", filepath.Join(dir, "matrix.o"), src)
		cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH=amd64", "GOAMD64="+tc.level)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %s: %v: %s", tc.level, tc.flags, err, out)
		}
		asm := string(out)
		verbose := tc.flags == "trogonmatrix=2"
		for i, fn := range []string{"product4", "product8", "product12", "product16", "shifted", "minus", "effect", "grouping"} {
			_, tail, ok := strings.Cut(asm, "main."+fn+" STEXT")
			body, _, _ := strings.Cut(tail, "\tRET\n")
			want := tc.packed && strings.HasPrefix(fn, "product")
			if strings.Contains(asm, "trogonmatrix "+fn+":") != (verbose && want) {
				t.Errorf("%s %s %s: unexpected diagnostic", tc.level, tc.flags, fn)
			}
			cols := 0
			if want {
				cols = i + 1
			}
			if !ok || strings.Count(body, "\tMULPS\t") != 4*cols || strings.Count(body, "\tADDPS\t") != 3*cols ||
				want && (strings.Contains(body, "\tMULSS\t") || strings.Contains(body, "\tADDSS\t")) {
				t.Errorf("%s %s %s: unexpected code\n%s", tc.level, tc.flags, fn, body)
			}
		}
	}
	cmd := testenv.Command(t, testenv.GoToolPath(t), "run", "-gcflags=-d=trogonmatrix=1,trogonnofma=1,ssa/check/on", src)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}
