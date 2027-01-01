// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !android && !cgo && (amd64 || arm64)

package native_test

import (
	"os"
	"runtime"
	"runtime/native"
	"strings"
	"sync"
	"testing"
)

func libc(t testing.TB) *native.Library {
	t.Helper()
	lib, err := native.Open("libc.so.6")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := lib.Close(); err != nil && err != native.ErrClosed {
			t.Error(err)
		}
	})
	return lib
}

func TestLibrary(t *testing.T) {
	for _, path := range []string{"", "libc.so.6\x00suffix", "/nonexistent/trogon/missing.so"} {
		if l, err := native.Open(path); err == nil {
			l.Close()
			t.Fatalf("opened %q", path)
		}
	}
	l := libc(t)
	for _, name := range []string{"", "getpid\x00suffix", "missing_trogon_symbol"} {
		if _, err := l.Lookup(name); err == nil {
			t.Fatalf("resolved %q", name)
		}
	}
	if _, err := l.ProcAddress(nil, 0, "name"); err == nil {
		t.Fatal("accepted nil resolver")
	}
	abs, err := l.BindInt32Arg("abs")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := abs(-123456789); err != nil || got != 123456789 {
		t.Fatal(got, err)
	}
	getpid, err := l.BindInt32("getpid")
	if err != nil {
		t.Fatal(err)
	}
	want := int32(os.Getpid())
	if n := testing.AllocsPerRun(1000, func() {
		if got, err := getpid(); err != nil || got != want {
			t.Fatal(got, err)
		}
	}); n != 0 {
		t.Fatalf("got %v allocations per bound call", n)
	}
	copyOfLibrary := *l
	if err := copyOfLibrary.Close(); err != nil {
		t.Fatal(err)
	}
	if err := l.Close(); err != native.ErrClosed {
		t.Fatal(err)
	}
	if _, err := l.Lookup("getpid"); err != native.ErrClosed {
		t.Fatal(err)
	}
	if _, err := getpid(); err != native.ErrClosed {
		t.Fatal(err)
	}
	if _, err := abs(-1); err != native.ErrClosed {
		t.Fatal(err)
	}
}

func TestNativeThreads(t *testing.T) {
	l := libc(t)
	getpid, err := l.BindInt32("getpid")
	if err != nil {
		t.Fatal(err)
	}
	var wg, ready sync.WaitGroup
	ready.Add(12)
	for i := range 12 {
		wg.Go(func() {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			ready.Done()
			ready.Wait()
			name := "trogon_missing_" + string(rune('a'+i))
			for range 20 {
				if _, err := l.Lookup(name); err == nil || !strings.Contains(err.Error(), name) {
					t.Errorf("lookup %q: %v", name, err)
					return
				}
				if got, err := getpid(); err != nil || int(got) != os.Getpid() {
					t.Error(got, err)
					return
				}
			}
			runtime.GC()
		})
	}
	wg.Wait()
}

func BenchmarkBoundInt32(b *testing.B) {
	getpid, err := libc(b).BindInt32("getpid")
	if err != nil {
		b.Fatal(err)
	}
	want := int32(os.Getpid())
	b.ReportAllocs()
	for b.Loop() {
		if got, err := getpid(); err != nil || got != want {
			b.Fatal(got, err)
		}
	}
}
