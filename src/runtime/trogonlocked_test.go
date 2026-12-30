// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !wasm

package runtime_test

import (
	"internal/testenv"
	"os"
	"runtime"
	"testing"
	"time"
)

// The debug setting is read at process startup. Use an isolated process
// so the scheduler changes and repeated resizing do not affect other tests.
func TestTrogonLocked(t *testing.T) {
	const child = "GO_TEST_TROGON_LOCKED"
	if os.Getenv(child) != "1" {
		testenv.MustHaveExec(t)
		cmd := testenv.Command(t, testenv.Executable(t), "-test.run=^TestTrogonLocked$", "-test.timeout=45s")
		cmd.Env = append(os.Environ(), child+"=1", "GODEBUG="+os.Getenv("GODEBUG")+",trogonlocked=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("locked scheduler: %v\n%s", err, out)
		}
		return
	}
	// The one-P case must still progress through the ordinary run queue.
	// Leave both threads live while changing the size of the idle P list.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	frames := make(chan int, 1)
	result := make(chan int, 1)
	quit, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		runtime.LockOSThread()
		runtime.UnlockOSThread()
		for {
			select {
			case n := <-frames:
				if n%17 == 0 {
					time.Sleep(time.Microsecond)
				}
				if n%29 == 0 {
					runtime.Gosched()
				}
				if !runtime.LockedOSThread() {
					panic("lost render thread lock")
				}
				result <- n
			case <-quit:
				return
			}
		}
	}()
	for _, procs := range []int{1, 2, 4, 2, 1, 4} {
		runtime.GOMAXPROCS(procs)
		for i := 0; i < 128; i++ {
			if i%64 == 0 {
				runtime.GC()
			}
			frames <- i
			if n := <-result; n != i || !runtime.LockedOSThread() {
				t.Fatalf("got %d, want %d on locked thread", n, i)
			}
		}
	}
	close(quit)
	<-done
}

// Benchmark the handoff separately from any renderer or OS CPU pressure.
// Compare the same test executable with GODEBUG=trogonlocked=0 and =1.
func BenchmarkTrogonLocked(b *testing.B) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	req, reply := make(chan struct{}, 1), make(chan struct{}, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(reply)
		for range req {
			reply <- struct{}{}
		}
	}()
	for b.Loop() {
		req <- struct{}{}
		<-reply
	}
	close(req)
	<-reply
}
