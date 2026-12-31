// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cmd_go_bootstrap

package cache

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestExecutableSnapshot(t *testing.T) {
	c, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	data := bytes.Repeat([]byte("Go binary\x00"), 120000)
	src := filepath.Join(t.TempDir(), "source")
	if err := os.WriteFile(src, data, 0o600); err != nil {
		t.Fatal(err)
	}
	want := OutputID(sha256.Sum256(data))
	put := func(i int, offset int64) {
		f, err := os.Open(src)
		if err != nil {
			t.Error(err)
			return
		}
		defer f.Close()
		if _, err := f.Seek(offset, 0); err != nil {
			t.Error(err)
			return
		}
		id := ActionID(dummyID(i))
		out, size, err := c.PutExecutable(id, "game", f)
		if err != nil || out != want || size != int64(len(data)) {
			t.Errorf("PutExecutable returned %x %d %v", out, size, err)
			return
		}
		if got, _, err := GetBytes(c, id); err != nil || !bytes.Equal(got, data) {
			t.Errorf("incomplete executable for action %d: %v", i, err)
		}
	}
	var wg sync.WaitGroup
	for i := 1; i <= 4; i++ {
		wg.Go(func() { put(i, 0) })
	}
	wg.Wait()
	// A nonzero starting offset must still cache the entire input.
	put(0, 123)
	path := c.OutputFile(want)
	if filepath.Base(path) != "game" {
		t.Fatal(path)
	}
	if err := os.WriteFile(src, []byte("edited"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, data) {
		t.Fatalf("editing the source changed the cached executable: %v", err)
	}
}
