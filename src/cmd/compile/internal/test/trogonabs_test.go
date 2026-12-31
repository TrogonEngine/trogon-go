// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package test

import (
	"internal/testenv"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const absProgram = `package main
import "math"

//go:noinline
func magnitude(x float32) float32 { return float32(math.Abs(float64(x))) }

//go:noinline
func wide(x float64) float32 { return float32(math.Abs(x)) }

func check(bits uint32) {
	want := bits & 0x7fffffff
	if want > 0x7f800000 {
		want |= 0x00400000 // the widening conversion quiets signaling NaNs
	}
	if got := math.Float32bits(magnitude(math.Float32frombits(bits))); got != want {
		println(bits, got, want)
		panic("wrong magnitude")
	}
}

func main() {
	for _, bits := range []uint32{0, 1, 0x007fffff, 0x00800000, 0x3f800000, 0x7f7fffff,
		0x7f800000, 0x7f800001, 0x7fbfffff, 0x7fc00000, 0x7fffffff} {
		check(bits)
		check(bits | 0x80000000)
	}
	for x := uint32(1); x != 0; x <<= 1 {
		check(x | 0xff800001)
	}
	if wide(-1.5) != 1.5 { panic("wide") }
}`

func TestTrogonAbs(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	if runtime.GOARCH != "amd64" {
		t.Skip("checks AMD64 conversion and NaN behavior")
	}
	src := filepath.Join(t.TempDir(), "abs.go")
	if err := os.WriteFile(src, []byte(absProgram), 0600); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"0", "1"} {
		flags := "-gcflags=-S -d=trogonabs=" + mode + ",ssa/check/on"
		cmd := testenv.Command(t, testenv.GoToolPath(t), "run", flags, src)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("mode %s: %v: %s", mode, err, out)
		}
		for _, name := range []string{"magnitude", "wide"} {
			_, tail, ok := strings.Cut(string(out), "main."+name+" STEXT")
			if !ok {
				t.Fatalf("missing assembly for %s", name)
			}
			body, _, _ := strings.Cut(tail, "RET\n")
			wantMask := name == "magnitude" && mode == "1"
			if strings.Contains(body, "ANDPS") != wantMask ||
				strings.Contains(body, "CVTSD2SS") == wantMask {
				t.Errorf("%s mode %s: unexpected assembly\n%s", name, mode, body)
			}
		}
	}
}
