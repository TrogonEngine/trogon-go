// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build trogonshared && android && arm64 && !cgo

package trogonshared

import _ "unsafe"

//go:cgo_import_dynamic trogon_pthread_create pthread_create "libc.so"
//go:cgo_import_dynamic trogon_pthread_detach pthread_detach "libc.so"
//go:cgo_import_dynamic trogon_abort abort "libc.so"
//go:cgo_export_dynamic trogonSharedEntry ANativeActivity_onCreate
