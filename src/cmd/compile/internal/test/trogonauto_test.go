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

const trogonArrayProgram = `package main

//go:noinline
func add(a, b [4]float32) (z [4]float32) {
	for i := range z { z[i] = a[i]+b[i] }
	return
}

//go:noinline
func inplace(a, b [4]float32) [4]float32 {
	for i := range a { a[i] -= b[i] }
	return a
}

//go:noinline
func inplace64(a, b [4]float64) [4]float64 {
	for i := range a { a[i] -= b[i] }
	return a
}

//go:noinline
func liveOut(a, b [4]float32) (z [4]float32, i int) {
	for i = 0; i < len(z); i++ { z[i] = a[i]+b[i] }
	return
}

//go:noinline
func escape(a, b [4]float32) (z [4]float32, p *int) {
	var i int
	for i = 0; i < len(z); i++ { z[i] = a[i]+b[i] }
	return z, &i
}

//go:noinline
func sub(a, b [9]float32) (z [9]float32) {
	for i := range z { z[i] = a[i]-b[i] }
	return
}

// Keep both sides of the stack argument and result copies visible.
var left, right, result [9]float32

//go:noinline
func pass() { result = sub(left, right) }

//go:noinline
func mul(a, b [16]float32) (z [16]float32) {
	for i := range z { z[i] = a[i]*b[i] }
	return
}

//go:noinline
func add64(a, b [2]float64) (z [2]float64) {
	for i := range z { z[i] = a[i]+b[i] }
	return
}

//go:noinline
func sub64(a, b [3]float64) [3]float64 {
	for i := range a { a[i] -= b[i] }
	return a
}

//go:noinline
func mul64(a, b [4]float64) (z [4]float64) {
	for i := range z { z[i] = a[i]*b[i] }
	return
}

//go:noinline
func tiny(a, b [3]float32) (z [3]float32) {
	for i := range z { z[i] = a[i]+b[i] }
	return
}

//go:noinline
func alias(z, a, b *[4]float32) {
	for i := range z { z[i] = a[i]+b[i] }
}

//go:noinline
func shifted(a, b [4]float32) (z [4]float32) {
	for i := range z { z[i] = a[(i+1)&3]+b[i] }
	return
}

var visits int

//go:noinline
func effect(a, b [4]float32) (z [4]float32) {
	for i := range z { visits++; z[i] = a[i]+b[i] }
	return
}

//go:noinline
func scale(a [8]float32, k float32) (out [8]float32) {
	for i := range out { out[i] = a[i] * k }
	return
}

//go:noinline
func inverse(a [6]float64, k float64) [6]float64 {
	for i := range a { a[i] = k - a[i] }
	return a
}

//go:noinline
func half(a [8]float32) (out [8]float32) {
	for i := range out { out[i] = 0.5 * a[i] }
	return
}

//go:noinline
func blend(a,b [4]float32, x,y float32) (out [4]float32) {
	for i := range out { out[i] = float32(a[i]*x) + float32(b[i]*y) }
	return
}

//go:noinline
func delta(a,b,c [12]float32) (out [12]float32) {
	for i := range out { out[i] = (a[i]-b[i])*c[i] }
	return
}

//go:noinline
func squared(a,b [4]float32) (out [4]float32) {
	for i := range out {
		d := a[i]-b[i]
		out[i] = d*d
	}
	return
}

// These expressions must keep the backend's contraction decision and
// avoid excessive unrolling, respectively.
//go:noinline
func contract(a,b,c [4]float32) (out [4]float32) {
	for i := range out { out[i] = a[i]*b[i]+c[i] }
	return
}

//go:noinline
func longChain(a,b [4]float32) (out [4]float32) {
	for i := range out { out[i] = ((((a[i]-b[i])*a[i])*b[i])*a[i])*b[i] }
	return
}

func main() {
	a, b := [4]float32{1, 2, 3, 4}, [4]float32{4, 5, 6, 7}
	f := [8]float32{1, -2, 3, -4, 5, -6, 7, -8}
	if scale(f, -3) != [8]float32{-3,6,-9,12,-15,18,-21,24} { panic("scale") }
	if half(f) != [8]float32{.5,-1,1.5,-2,2.5,-3,3.5,-4} { panic("constant") }
	if inverse([6]float64{1,2,3,4,5,6}, 3.5) != [6]float64{2.5,1.5,.5,-.5,-1.5,-2.5} { panic("inverse") }
	if blend(a,b,2,-1) != [4]float32{-2,-1,0,1} { panic("blend") }
	const epsilon = 1.0 / (1 << 13)
	if blend([4]float32{1+epsilon}, [4]float32{-1}, 1-epsilon, 1)[0] != 0 { panic("round") }
	if delta([12]float32{0:4, 6:7, 11:8}, [12]float32{0:7, 6:6, 11:1}, [12]float32{0:2, 6:-4, 11:3}) !=
		[12]float32{0:-6, 6:-4, 11:21} { panic("delta") }
	if squared(a,b) != [4]float32{9,9,9,9} { panic("shared expression") }
	if contract(a,b,a) != [4]float32{5,12,21,32} { panic("contraction") }
	if longChain(a,b) != [4]float32{-48,-300,-972,-2352} { panic("long chain") }
	if add(a,b) != [4]float32{5, 7, 9, 11} { panic("add") }
	if inplace(a,b) != [4]float32{-3,-3,-3,-3} { panic("inplace") }
	if inplace64([4]float64{1,2,3,4},[4]float64{5,4,3,2}) != [4]float64{-4,-2,0,2} { panic("inplace64") }
	if v,i := liveOut(a,b); i != 4 || v != add(a,b) { panic("live index") }
	if v,p := escape(a,b); *p != 4 || v != add(a,b) { panic("heap index") }
	left, right = [9]float32{0:1, 6:7, 8:3}, [9]float32{0:9, 5:2, 8:8}
	pass()
	if result != [9]float32{0:-8, 5:-2, 6:7, 8:-5} { panic("sub") }
	if mul([16]float32{0:2, 5:3, 9:5, 15:7}, [16]float32{0:4, 5:2, 9:3, 15:6}) !=
		[16]float32{0:8, 5:6, 9:15, 15:42} { panic("mul") }
	if add64([2]float64{1, -2}, [2]float64{4, 3}) != [2]float64{5, 1} { panic("add64") }
	if sub64([3]float64{1, 2, 3}, [3]float64{4, 6, 8}) != [3]float64{-3, -4, -5} { panic("sub64") }
	if mul64([4]float64{1, -2, 3, 4}, [4]float64{4, 3, 2, 3}) != [4]float64{4, -6, 6, 12} { panic("mul64") }
	if tiny([3]float32{1, 2, 3}, [3]float32{4, 3, 1}) != [3]float32{5, 5, 4} { panic("tiny") }
	s := [5]float32{1}
	alias((*[4]float32)(s[1:]), (*[4]float32)(s[:]), &a)
	if s != [5]float32{1, 2, 4, 7, 11} { panic("alias") }
	if shifted(a,b) != [4]float32{6, 8, 10, 8} { panic("stride") }
	if effect(a,b) != [4]float32{5, 7, 9, 11} || visits != 4 { panic("effect") }
}
`

func TestTrogonAuto(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "arrays.go")
	if err := os.WriteFile(src, []byte(trogonArrayProgram), 0600); err != nil {
		t.Fatal(err)
	}
	for _, arch := range []string{"amd64", "arm64"} {
		for _, tc := range []struct{ auto, separate string }{{"0", "0"}, {"1", "0"}, {"1", "1"}} {
			t.Run(arch+"/auto"+tc.auto+"/nofma"+tc.separate, func(t *testing.T) {
				cmd := testenv.Command(t, testenv.GoToolPath(t), "tool", "compile", "-S",
					"-d=trogonauto="+tc.auto+",trogonnofma="+tc.separate+",ssa/check/on", "-o", filepath.Join(dir, "arrays.o"), src)
				cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH="+arch)
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("%v: %s", err, out)
				}
				// sub and sub64 each end with one scalar lane. The contract
				// loop is eligible only when implicit fusion is disabled.
				extra := 0
				if tc.separate == "1" {
					extra = 1
				}
				want := map[string]int{"ADDPS": 2 + extra, "SUBPS": 7, "MULPS": 14 + extra, "ADDPD": 1, "SUBPD": 6, "MULPD": 2, "PSHUFD": 5}
				if arch == "arm64" {
					want = map[string]int{"VFADD": 3 + extra, "VFSUB": 13, "VFMUL": 16 + extra, "VDUP": 5}
				}
				asm := string(out)
				if arch == "amd64" && tc.auto == "1" {
					// The ninth float must use a 4-byte copy in both directions.
					// An overlapping 16-byte load can stall on the last store.
					for _, name := range []string{"left", "right", "result"} {
						found := false
						for line := range strings.Lines(asm) {
							if strings.Contains(line, "\tMOVL\t") && strings.Contains(line, "main."+name+"+32(SB)") {
								found = true
								break
							}
						}
						if !found {
							t.Errorf("missing scalar copy of %s[8]", name)
						}
					}
				}
				for op, n := range want {
					if tc.auto == "0" {
						n = 0
					}
					if got := strings.Count(asm, "\t"+op+"\t"); got != n {
						t.Errorf("%s count = %d, want %d", op, got, n)
					}
				}
			})
		}
	}
	t.Run("execute", func(t *testing.T) {
		testenv.MustHaveGoRun(t)
		cmd := testenv.Command(t, testenv.GoToolPath(t), "run", "-gcflags=-d=trogonauto=1,ssa/check/on", src)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	})
}

func TestTrogonImplicitFMA(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "fp.go")
	const program = `package fp
func muladd(x, y, z float64) float64 { return x*y+z }
func gravity(v, g, dt float32) float32 { return v-g*dt }
`
	if err := os.WriteFile(src, []byte(program), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		arch            string
		fused, separate []string
	}{
		{"amd64", []string{"VFMADD"}, []string{"MULSD", "ADDSD"}},
		{"arm64", []string{"FMADDD", "FMSUBS"}, []string{"FMULD", "FADDD", "FMULS", "FSUBS"}},
	} {
		for _, mode := range []string{"0", "1"} {
			t.Run(tc.arch+"/nofma"+mode, func(t *testing.T) {
				cmd := testenv.Command(t, testenv.GoToolPath(t), "tool", "compile", "-S",
					"-d=trogonnofma="+mode+",ssa/check/on", "-o", filepath.Join(dir, "fp.o"), src)
				cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH="+tc.arch, "GOAMD64=v3", "GOFMAHASH=")
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("%v: %s", err, out)
				}
				check := func(ops []string, want bool) {
					t.Helper()
					for _, op := range ops {
						if strings.Contains(string(out), "\t"+op) != want {
							t.Errorf("expected %s present=%t\n%s", op, want, out)
						}
					}
				}
				check(tc.fused, mode == "0")
				check(tc.separate, mode == "1")
			})
		}
	}
}

func TestTrogonNoFMA(t *testing.T) {
	testenv.MustHaveGoRun(t)
	for _, mode := range []string{"0", "1"} {
		cmd := testenv.Command(t, testenv.GoToolPath(t), "run",
			"-gcflags=-d=trogonnofma=1,trogonauto="+mode+",ssa/check/on", "testdata/trogon/round.go")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("trogonauto=%s: %v: %s", mode, err, out)
		}
	}
}

// Compare these with and without -gcflags=-d=trogonauto=1. Keep the result
// copy in the benchmark as unaligned tails may affect the caller too.
var (
	trogonV3a, trogonV3b, trogonV3out [3]float32
	trogonV4a, trogonV4b, trogonV4out [4]float32
	trogonF3a, trogonF3b, trogonF3out [9]float32
	trogonM3a, trogonM3b, trogonM3out [9]float64
	trogonM4a, trogonM4b, trogonM4out [16]float32
)

//go:noinline
func trogonAdd3(a, b [3]float32) (out [3]float32) {
	for i := range out {
		out[i] = a[i] + b[i]
	}
	return
}

//go:noinline
func trogonSub9F32(a, b [9]float32) (out [9]float32) {
	for i := range out {
		out[i] = a[i] - b[i]
	}
	return
}

//go:noinline
func trogonAdd4(a, b [4]float32) (out [4]float32) {
	for i := range out {
		out[i] = a[i] + b[i]
	}
	return
}

//go:noinline
func trogonBlend4(a, b [4]float32, u, v float32) (out [4]float32) {
	for i := range out {
		out[i] = float32(a[i]*u) + float32(b[i]*v)
	}
	return
}

//go:noinline
func trogonScale16(a [16]float32, s float32) (out [16]float32) {
	for i := range out {
		out[i] = a[i] * s
	}
	return
}

//go:noinline
func trogonSub9(a, b [9]float64) (out [9]float64) {
	for i := range out {
		out[i] = a[i] - b[i]
	}
	return
}

//go:noinline
func trogonMul16(a, b [16]float32) (out [16]float32) {
	for i := range out {
		out[i] = a[i] * b[i]
	}
	return
}

func BenchmarkTrogonAuto(b *testing.B) {
	b.Run("Add3", func(b *testing.B) {
		for b.Loop() {
			trogonV3out = trogonAdd3(trogonV3a, trogonV3b)
		}
	})
	b.Run("Sub9F32", func(b *testing.B) {
		for b.Loop() {
			trogonF3out = trogonSub9F32(trogonF3a, trogonF3b)
		}
	})
	b.Run("Add4", func(b *testing.B) {
		for b.Loop() {
			trogonV4out = trogonAdd4(trogonV4a, trogonV4b)
		}
	})
	b.Run("Blend4", func(b *testing.B) {
		for b.Loop() {
			trogonV4out = trogonBlend4(trogonV4a, trogonV4b, .25, .75)
		}
	})
	b.Run("Scale16", func(b *testing.B) {
		for b.Loop() {
			trogonM4out = trogonScale16(trogonM4a, 1.5)
		}
	})
	b.Run("Sub9", func(b *testing.B) {
		for b.Loop() {
			trogonM3out = trogonSub9(trogonM3a, trogonM3b)
		}
	})
	b.Run("Mul16", func(b *testing.B) {
		for b.Loop() {
			trogonM4out = trogonMul16(trogonM4a, trogonM4b)
		}
	})
}
