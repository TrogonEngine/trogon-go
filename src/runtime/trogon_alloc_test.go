//go:build trogonruntime

package runtime_test

import (
	"runtime"
	"sync/atomic"
	"testing"
)

var trogonTiny *byte
var trogonPointers *[3]*byte
var trogonLarge []byte

func TestTrogonAllocations(t *testing.T) {
	const size = 65537
	// Keep the objects on the heap and exercise all three allocator paths.
	n, b := runtime.TrogonAllocations()
	trogonTiny = new(byte)
	trogonPointers = new([3]*byte)
	trogonLarge = make([]byte, size)
	n2, b2 := runtime.TrogonAllocations()
	if n2-n != 3 || b2-b != size+1+3*uint64(runtime.PtrSize) {
		t.Fatalf("got %d requests, %d bytes", n2-n, b2-b)
	}
	// A channel wait can itself allocate a sudog on the waiting goroutine.
	var start, done atomic.Bool
	go func() {
		for !start.Load() {
			runtime.Gosched()
		}
		for range 128 {
			trogonTiny = new(byte)
		}
		done.Store(true)
	}()
	n, b = runtime.TrogonAllocations()
	start.Store(true)
	for !done.Load() {
		runtime.Gosched()
	}
	n2, b2 = runtime.TrogonAllocations()
	if n2 != n || b2 != b {
		t.Fatalf("another goroutine charged %d requests, %d bytes", n2-n, b2-b)
	}
}

func TestTrogonSweepIdle(t *testing.T) {
	if n, p := runtime.TrogonSweepIdle(0); n != 0 || p != 0 {
		t.Fatal("swept with no slack")
	}
	for range 10 {
		trogonLarge = make([]byte, 256<<10)
		runtime.GC()
		if n, _ := runtime.TrogonSweepIdle(1 << 62); n > 32 {
			t.Fatalf("exceeded work limit: %d", n)
		}
	}
}
