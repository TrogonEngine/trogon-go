// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !linux || cmd_go_bootstrap

package cache

import "os"

func (*DiskCache) cloneExecutable(string, *os.File) (OutputID, int64, bool) {
	return OutputID{}, 0, false
}
