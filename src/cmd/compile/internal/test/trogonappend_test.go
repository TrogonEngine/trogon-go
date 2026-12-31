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

const appendLiteralProgram = `
package main
type item struct {
	Kind byte
	Slot uint32
	ID, Offset uint64
	Count, First uint32
	Data [2]uint64
}
type queue struct { list []item }
//go:noinline
func put(q *queue, id uint64) {
	q.list = append(q.list, item{Kind: 5, ID: id, Slot: 2})
}
//go:noinline
func reuse(q *queue, x *item) {
	q.list = append(q.list, item{Kind: x.Kind, ID: x.Offset, Offset: x.ID})
}
type ptrItem struct { P *int; F [4]uint64 }
//go:noinline
func pointer(a []ptrItem, p *int) []ptrItem {
	return append(a, ptrItem{P:p})
}
//go:noinline
func named(q *queue, x item, i int) {
	x.Data[i] = 17
	q.list = append(q.list, x)
}
//go:noinline
func checkPanic(q *queue) {
	defer func(){ if recover() == nil {panic("missing panic")} }()
	q.list = append(q.list, item{Kind: 7, ID: q.list[len(q.list)].ID})
}
func main() {
	for _, capacity := range []int{0,1,2,31,257} {
		q := queue{make([]item, capacity)}
		for i:=range q.list {q.list[i]=item{Kind:77,ID:99,Offset:123,Data:[2]uint64{5,9}}}
		q.list=q.list[:0]
		if capacity>0 {
			reuse(&q, &q.list[:1][0])
			if q.list[0] != (item{Kind:77, ID:123, Offset:99}) { panic("alias") }
			q.list=q.list[:0]
		}
		for i:=0;i<257;i++ {put(&q,uint64(i+1))}
		for i,x := range q.list {
			if x != (item{Kind:5,ID:uint64(i+1),Slot:2}) {panic("bad literal")}
		}
		checkPanic(&q)
		if len(q.list)!=257 {panic("length")}
		named(&q,q.list[0],1)
		if q.list[257].Data[1]!=17 || q.list[0].Data[1]!=0 {panic("snapshot")}
	}
	i:=12
	if pointer(nil,&i)[0].P != &i {panic("pointer")}
}
`

func TestTrogonAppend(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "append.go")
	if err := os.WriteFile(src, []byte(appendLiteralProgram), 0600); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"0", "1"} {
		flags := "-gcflags=-d=trogonappend=" + mode + ",ssa/check/on"
		if out, err := testenv.Command(t, testenv.GoToolPath(t), "run", flags, src).CombinedOutput(); err != nil {
			t.Fatalf("mode %s: %v: %s", mode, err, out)
		}
	}
	for _, arch := range []string{"amd64", "arm64"} {
		cmd := testenv.Command(t, testenv.GoToolPath(t), "tool", "compile", "-d=trogonappend=3,ssa/check/on", "-o", filepath.Join(dir, "append.o"), src)
		cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH="+arch)
		out, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(out), "put: direct 48-byte literal") ||
			strings.Contains(string(out), "pointer: direct") || strings.Contains(string(out), "named: direct") {
			t.Fatalf("%s: %v: %s", arch, err, out)
		}
	}
}
