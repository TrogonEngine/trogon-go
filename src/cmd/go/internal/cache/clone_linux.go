// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cmd_go_bootstrap

package cache

import (
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"golang.org/x/sys/unix"
)

// cloneExecutable hashes a private copy-on-write snapshot of a large binary.
// The file we hash is exactly the file we publish, so we don't need to hash
// the source twice. If cloning isn't available, use the regular copy path.
func (c *DiskCache) cloneExecutable(name string, src *os.File) (OutputID, int64, bool) {
	info, err := src.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() < 1<<20 {
		return OutputID{}, 0, false
	}
	if pos, err := src.Seek(0, io.SeekCurrent); err != nil || pos != 0 {
		return OutputID{}, 0, false
	}

	// Keep temporary files outside the output directory. OutputFile expects
	// exactly one entry there. The -d suffix lets Trim clean up after crashes.
	tmp, err := os.MkdirTemp(filepath.Join(c.dir, "00"), "clone-*-d")
	if err != nil {
		return OutputID{}, 0, false
	}
	defer os.RemoveAll(tmp)
	path := filepath.Join(tmp, "exe")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o777)
	if err != nil {
		return OutputID{}, 0, false
	}
	err = unix.IoctlFileClone(int(f.Fd()), int(src.Fd()))
	runtime.KeepAlive(src)
	if err != nil {
		f.Close()
		return OutputID{}, 0, false
	}

	h := sha256.New()
	size, err := io.Copy(h, f)
	if closeErr := f.Close(); err != nil || closeErr != nil || size != info.Size() {
		return OutputID{}, 0, false
	}
	var out OutputID
	h.Sum(out[:0])
	dir := c.fileName(out, "d")
	if err := os.Mkdir(dir, 0o777); err != nil && !os.IsExist(err) {
		return OutputID{}, 0, false
	}
	// Publish only after close so concurrent readers see complete bytes and
	// can execute the file immediately, even while another writer is active.
	dst := filepath.Join(dir, name)
	// Replacing an existing name can make concurrent ReadDir calls miss
	// or repeat the entry. Verify an existing file via the usual path.
	err = unix.Renameat2(unix.AT_FDCWD, path, unix.AT_FDCWD, dst, unix.RENAME_NOREPLACE)
	if err == unix.EEXIST {
		return out, size, c.copyFile(src, name, out, size, 0o777) == nil
	}
	if err != nil {
		return OutputID{}, 0, false
	}
	os.Chtimes(dst, c.now(), c.now())
	return out, size, true
}
