// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonshared && linux && !android && arm64 && !cgo

package trogonshared

import _ "unsafe"

//go:cgo_import_dynamic trogon_pthread_create pthread_create "libpthread.so.0"
//go:cgo_import_dynamic trogon_pthread_detach pthread_detach "libpthread.so.0"
//go:cgo_import_dynamic trogon_abort abort "libc.so.6"
//go:cgo_export_dynamic trogonSharedEntry TrogonSharedEntry
