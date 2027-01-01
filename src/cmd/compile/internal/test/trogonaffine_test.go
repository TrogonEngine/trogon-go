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

const affinePoint = `
//go:noinline
func point(m *Mat, c Vec) Vec {
	return Vec{
		m[0]*c[0]+m[4]*c[1]+m[8]*c[2]+m[12],
		m[1]*c[0]+m[5]*c[1]+m[9]*c[2]+m[13],
		m[2]*c[0]+m[6]*c[1]+m[10]*c[2]+m[14],
	}
}
`

const affineInputs = `package main

type Mat [16]float32
type Vec [3]float32

//go:noinline
func direction(m *Mat, c Vec) (float32,float32,float32) {
	return m[0]*c[0]+m[4]*c[1]+m[8]*c[2],
		m[1]*c[0]+m[5]*c[1]+m[9]*c[2],
		m[2]*c[0]+m[6]*c[1]+m[10]*c[2]
}

//go:noinline
func bounds(m *Mat, x,y,z float32) (float32,float32,float32,float32) {
	return m[0]*x+m[4]*y+m[8]*z+m[12],
		m[1]*x+m[5]*y+m[9]*z+m[13],
		m[2]*x+m[6]*y+m[10]*z+m[14], m[0]*m[0]+m[1]*m[1]
}

//go:noinline
func snapshot(m *Mat, c Vec) (float32,float32,float32) {
	x:=m[0]*c[0]+m[4]*c[1]+m[8]*c[2]
	m[1]=100
	return x,m[1]*c[0]+m[5]*c[1]+m[9]*c[2],
		m[2]*c[0]+m[6]*c[1]+m[10]*c[2]
}
`

const affineCheck = `package main
import "math"

func equal(got,want float32) {
	if math.Float32bits(got)!=math.Float32bits(want) && !(got!=got && want!=want) {
		println(math.Float32bits(got),math.Float32bits(want))
		panic("changed component")
	}
}
func check(m *Mat,c Vec) {
	p:=point(m,c)
	x,y,z:=direction(m,c)
	d:=Vec{x,y,z}
	x,y,z,w:=bounds(m,c[0],c[1],c[2])
	b:=Vec{x,y,z}
	equal(w,float32(m[0]*m[0])+float32(m[1]*m[1]))
	for i:=range 3 {
		want:=float32(m[i]*c[0])
		for j:=1;j<3;j++ {want+=float32(m[4*j+i]*c[j])}
		equal(d[i],want)
		equal(p[i],want+m[12+i])
		equal(b[i],want+m[12+i])
	}
}
func main() {
	var m Mat
	c:=Vec{.25,-.5,1.5}
	for _,bits:=range []uint32{0,1,0x7fffff,0x800000,0x3f800000,0x7f7fffff,0x7f800000,0x7f800001,0x7fc00321} {
		for _,sign:=range []uint32{0,0x80000000} {
			for k:=range m {
				m=Mat{}
				m[k]=math.Float32frombits(bits|sign)
				check(&m,c)
			}
		}
	}
	for i:=range m {m[i]=math.Float32frombits(0x80000000)}
	check(&m,Vec{1,1,1})
	// The third term must be added after the first two cancel.
	m=Mat{0:1<<26,4:-(1<<26),8:1}
	check(&m,Vec{1,1,1})
	state:=uint32(333)
	next:=func()float32{
		state=1664525*state+1013904223
		return math.Float32frombits(state)
	}
	for range 10000 {
		for i:=range m {m[i]=next()}
		check(&m,Vec{next(),next(),next()})
	}
	defer func(){if recover()==nil{panic("lost nil check")}}()
	point(nil,c)
}
`

func TestTrogonAffine(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	dir := t.TempDir()
	src, driver := filepath.Join(dir, "affine.go"), filepath.Join(dir, "main.go")
	program := affineInputs + affinePoint
	bad := []struct{ name, from, to string }{
		{"short", "*Mat", "*[15]float32"},
		{"offset", "m[14]", "m[13]"},
		{"weight", "m[6]*c[1]", "m[6]*c[0]"},
		{"minus", "+m[10]", "-m[10]"},
		{"order", "m[0]*c[0]+m[4]*c[1]+m[8]*c[2]", "m[0]*c[0]+(m[4]*c[1]+m[8]*c[2])"},
		{"write", "return Vec", "m[0]++; return Vec"},
	}
	for _, c := range bad {
		fn := strings.Replace(affinePoint, c.from, c.to, 1)
		if fn == affinePoint {
			t.Fatal("unchanged case", c.name)
		}
		program += strings.Replace(fn, "point(", c.name+"(", 1)
	}
	for path, s := range map[string]string{src: program, driver: affineCheck} {
		if err := os.WriteFile(path, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		arch, level, flags string
		packed             bool
	}{
		{"amd64", "v1", "trogonaffine=0", false},
		{"amd64", "v1", "trogonaffine=2", true},
		{"amd64", "v2", "trogonaffine=1", true},
		{"amd64", "v3", "trogonaffine=2", false},
		{"amd64", "v3", "trogonaffine=2,trogonnofma=1", true},
		{"amd64", "v4", "trogonaffine=2", false},
		{"arm64", "v1", "trogonaffine=2", false},
	} {
		cmd := testenv.Command(t, testenv.GoToolPath(t), "tool", "compile", "-S", "-d="+tc.flags+",ssa/check/on", "-o", filepath.Join(dir, "affine.o"), src)
		cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH="+tc.arch, "GOAMD64="+tc.level)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%+v: %v: %s", tc, err, out)
		}
		asm := string(out)
		check := func(fn string, adds int) {
			t.Helper()
			_, tail, ok := strings.Cut(asm, "main."+fn+" STEXT")
			body, _, _ := strings.Cut(tail, "\tRET\n")
			want := tc.packed && adds > 0
			if !ok || strings.Contains(asm, "trogonaffine "+fn+":") != (want && strings.HasPrefix(tc.flags, "trogonaffine=2")) {
				t.Errorf("%+v %s: unexpected match", tc, fn)
			}
			muls := 0
			if want {
				muls = 3
			} else {
				adds = 0
			}
			if strings.Count(body, "\tMULPS\t") != muls || strings.Count(body, "\tADDPS\t") != adds {
				t.Errorf("%+v %s: unexpected arithmetic\n%s", tc, fn, body)
			}
		}
		check("point", 3)
		check("direction", 2)
		check("bounds", 3)
		check("snapshot", 0)
		for _, c := range bad {
			check(c.name, 0)
		}
	}
	cmd := testenv.Command(t, testenv.GoToolPath(t), "run", "-gcflags=-d=trogonaffine=1,trogonnofma=1,ssa/check/on", src, driver)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}

//go:noinline
func trogonPoint(m *[16]float32, c [3]float32) [3]float32 {
	return [3]float32{
		m[0]*c[0] + m[4]*c[1] + m[8]*c[2] + m[12],
		m[1]*c[0] + m[5]*c[1] + m[9]*c[2] + m[13],
		m[2]*c[0] + m[6]*c[1] + m[10]*c[2] + m[14],
	}
}

func BenchmarkTrogonAffine(b *testing.B) {
	var matrices [4096][16]float32
	var out [4096][3]float32
	for i := range matrices {
		for k := range matrices[i] {
			matrices[i][k] = float32((i+k*k+3)%107-51) / 19
		}
	}
	c := [3]float32{.2, -.3, .35}
	b.ReportAllocs()
	for b.Loop() {
		for i := range matrices {
			out[i] = trogonPoint(&matrices[i], c)
		}
	}
	if out[0] == out[1] {
		b.Fatal("identical transformed points")
	}
}
