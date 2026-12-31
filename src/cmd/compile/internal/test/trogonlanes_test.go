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

const laneProgram = `package main

type vec [3]float32
func diff(a,b vec) vec {return vec{a[0]-b[0],a[1]-b[1],a[2]-b[2]}}
func dot(a,b vec) float32 {return float32(a[0]*b[0])+float32(a[1]*b[1])+float32(a[2]*b[2])}
//go:noinline
func distance(a,b *vec) float32 {
    d:=diff(*a,*b)
    return dot(d,d)
}
//go:noinline
func replace(p *vec) {p[1]=-7}
//go:noinline
func dynamic(a *vec,i int) float32 {
    v:=*a
    v[i]=9
    return v[1]
}
//go:noinline
func alias(a *vec) float32 {v:=*a;replace(&v);return v[1]}
//go:noinline
func snapshot(a,b *[4]float64) float64 {
    saved:=*a
    b[1]=5
    return saved[1]+saved[3]+b[1]
}
//go:noinline
func branch(a *[2]float32,b bool) float32 {
    v:=*a
    if b { v[1]=42 }
    return v[1]
}
//go:noinline
func choose(dst []vec, a *vec, mask uint) float32 {
    d:=*a
    if mask&1!=0 && mask&2==0 {
        d[0]*=2
        d[1]+=4
        d[2]-=1
    }
    if mask&4!=0 {dst[0]=d}
    return d[0]+d[1]*2+d[2]*4
}
//go:noinline
func writeLocal(a *vec, i int, cond bool) float32 {
    d:=*a
    if cond {d[i]=17}
    return d[1]
}
//go:noinline
func iterative(a *vec, n int) float32 {
    d:=*a
    for i:=0;i<n;i++ {d[0]+=d[1];d[1]+=d[2]}
    return d[0]
}
//go:noinline
func branch64(v *[4]float64, k int) float64 {
    d:=*v
    switch k {case 0:d[3]=1;case 1:d[3]=2;case 2:d[3]=3;default:d[3]=4}
    return d[3]
}
func panicOrder() (caught bool) {
    defer func(){caught=recover()!=nil}()
    writeLocal(&vec{},42,true)
    return
}
func main(){
    a,b:=vec{2,4,8},vec{1,2,4}
    for mask:=uint(0);mask<8;mask++ {
        dst:=[1]vec{a}
        want:=a
        if mask&3==1 {want=vec{4,8,7}}
        if choose(dst[:],&dst[0],mask)!=want[0]+want[1]*2+want[2]*4 {panic("merged lanes")}
        if (mask&4==0 && dst[0]!=a) || (mask&4!=0 && dst[0]!=want) {panic("store")}
    }
    if writeLocal(&a,1,true)!=17 || writeLocal(&a,2,true)!=4 || writeLocal(&a,42,false)!=4 || !panicOrder() {panic("conditional index")}
    if iterative(&a,3)!=38 || iterative(&a,0)!=2 {panic("loop")}
    for i:=0;i<4;i++ {if branch64(&[4]float64{},i)!=float64(i+1) {panic("switch")}}
    if distance(&a,&b)!=21 || distance(&a,&a)!=0 {panic("distance")}
    if dynamic(&a,0)!=4 || dynamic(&a,1)!=9 || alias(&a)!=-7 || a[1]!=4 {panic("write")}
    x:=[4]float64{1,2,3,4}
    if snapshot(&x,&x)!=11 {panic("snapshot")}
    p:=[2]float32{3,4}
    if branch(&p,true)!=42 || branch(&p,false)!=4 {panic("phi")}
}`

func TestTrogonLanes(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "lanes.go")
	if err := os.WriteFile(src, []byte(laneProgram), 0600); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"0", "1", "2"} {
		flags := "-d=trogonlanes=" + mode + ",ssa/check/on"
		cmd := testenv.Command(t, testenv.GoToolPath(t), "run", "-gcflags="+flags, src)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("mode %s: %v: %s", mode, err, out)
		}
	}
	for _, arch := range []string{"amd64", "arm64"} {
		cmd := testenv.Command(t, testenv.GoToolPath(t), "tool", "compile", "-S", "-d=trogonlanes=3,ssa/check/on", "-o", filepath.Join(dir, "lanes.o"), src)
		cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH="+arch)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v: %s", arch, err, out)
		}
		// The inlined diff and dot should no longer spill array copies.
		if !strings.Contains(string(out), "trogon lanes: merged") {
			t.Errorf("%s: conditional lane forwarding did not trigger", arch)
		}
		_, body, ok := strings.Cut(string(out), "main.distance STEXT")
		if !ok || !strings.Contains(strings.SplitN(body, "\n", 2)[0], "locals=0x0 ") {
			t.Errorf("%s: expected a frameless distance function. %.170s", arch, body)
		}
	}
}
