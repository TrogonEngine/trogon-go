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
func main(){
    a,b:=vec{2,4,8},vec{1,2,4}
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
	for _, mode := range []string{"0", "1"} {
		flags := "-d=trogonlanes=" + mode + ",ssa/check/on"
		cmd := testenv.Command(t, testenv.GoToolPath(t), "run", "-gcflags="+flags, src)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("mode %s: %v: %s", mode, err, out)
		}
	}
	for _, arch := range []string{"amd64", "arm64"} {
		cmd := testenv.Command(t, testenv.GoToolPath(t), "tool", "compile", "-S", "-d=trogonlanes=1,ssa/check/on", "-o", filepath.Join(dir, "lanes.o"), src)
		cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH="+arch)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v: %s", arch, err, out)
		}
		// The inlined diff and dot should no longer spill array copies.
		_, body, ok := strings.Cut(string(out), "main.distance STEXT")
		if !ok || !strings.Contains(strings.SplitN(body, "\n", 2)[0], "locals=0x0 ") {
			t.Errorf("%s: expected a frameless distance function. %.170s", arch, body)
		}
	}
}
