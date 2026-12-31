// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !wasm

package runtime_test

import (
	"internal/testenv"
	"os"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"testing"
)

// Keep the heap policy and external thread locks local to the child.
// A one-P allocator with a pointer-rich live set needs real mark assists.
func TestTrogonGC(t *testing.T) {
	const child = "GO_TEST_TROGON_GC"
	mode := os.Getenv(child)
	if mode == "" {
		testenv.MustHaveExec(t)
		for _, m := range []string{"0", "1", "2"} {
			cmd := testenv.Command(t, testenv.Executable(t), "-test.run=^TestTrogonGC$", "-test.timeout=45s")
			cmd.Env = append(os.Environ(), child+"="+m, "GOMAXPROCS=1", "GODEBUG="+os.Getenv("GODEBUG")+",trogongc="+m)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("trogongc=%s: %v\n%s", m, err, out)
			}
		}
		return
	}
	const limit = 48 << 20
	debug.SetMemoryLimit(limit)
	debug.SetGCPercent(25)
	samples := []metrics.Sample{{Name: "/gc/trogon/short-assists:events"}, {Name: "/gc/cycles/total:gc-cycles"}}
	read := func() (uint64, uint64) {
		metrics.Read(samples)
		return samples[0].Value.Uint64(), samples[1].Value.Uint64()
	}
	type node struct{ p [128]*int }
	live := make([]*node, 8192)
	values := make([]int, len(live))
	for _, locked := range []bool{false, true, false} {
		if locked {
			runtime.LockOSThread()
		}
		start, cycles := read()
		for i := 0; i < 4*len(live); i++ {
			slot := i % len(live)
			values[slot] = slot
			n := new(node)
			n.p[slot%128] = &values[slot]
			live[slot] = n
		}
		end, after := read()
		if locked {
			runtime.UnlockOSThread()
		}
		if after <= cycles || (end > start) != (mode == "1" && locked) {
			t.Fatalf("locked=%v, short assists=%d cycles=%d", locked, end-start, after-cycles)
		}
		runtime.GC()
		for i, n := range live {
			if n.p[i%128] != &values[i] || *n.p[i%128] != i {
				t.Fatalf("live pointer %d lost", i)
			}
		}
	}
	if debug.SetMemoryLimit(-1) != limit {
		t.Fatal("memory limit changed")
	}
}
