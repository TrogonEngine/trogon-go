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

func TestTrogonBitLoads(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "bits.go")
	const program = `package main
import "math"

//go:noinline
func bits(a *[4]float32, b *[4]float64, i int) (uint32, uint64, uint32, uint64) {
	return math.Float32bits(a[1]), math.Float64bits(b[2]), math.Float32bits(a[i]), math.Float64bits(b[i])
}

//go:noinline
func shared(p *float32) (uint32, float32) {
	x := *p
	*p = 3
	return math.Float32bits(x), x + 1
}

func main() {
	a := [4]float32{1, math.Float32frombits(1<<31), math.Float32frombits(0x7fc00123), 2}
	b := [4]float64{2, math.Float64frombits(0x7ff8000000000123), math.Float64frombits(1<<63), 1}
	for i := range a {
		x,y,z,w := bits(&a, &b, i)
		if x != 1<<31 || y != 1<<63 || z != math.Float32bits(a[i]) || w != math.Float64bits(b[i]) {
			panic("incorrect float bits")
		}
	}
	if x, y := shared(&a[3]); x != 0x40000000 || y != 3 || a[3] != 3 {
		panic("shared float load")
	}
}
`
	if err := os.WriteFile(src, []byte(program), 0600); err != nil {
		t.Fatal(err)
	}
	for _, auto := range []string{"0", "1"} {
		cmd := testenv.Command(t, testenv.GoToolPath(t), "build", "-gcflags=-S -d=trogonauto="+auto+",ssa/check/on", "-o", filepath.Join(dir, "bits"), src)
		cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=0")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		_, rest, ok := strings.Cut(string(out), "main.bits STEXT")
		if !ok {
			t.Fatal("missing bits function")
		}
		asm, _, _ := strings.Cut(rest, "\nmain.")
		for _, op := range []string{"MOVSS", "MOVSD"} {
			if strings.Contains(asm, "\t"+op+"\t") != (auto == "0") {
				t.Errorf("unexpected %s usage with trogonauto=%s\n%s", op, auto, asm)
			}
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
