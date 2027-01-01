// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !android && !cgo && (amd64 || arm64)

package native

import _ "unsafe"

//go:cgo_import_dynamic tn_create pthread_create "libpthread.so.0"
//go:cgo_import_dynamic tn_detach pthread_detach "libpthread.so.0"
//go:cgo_import_dynamic tn_mask pthread_sigmask "libpthread.so.0"
//go:cgo_import_dynamic tn_self pthread_self "libpthread.so.0"
//go:cgo_import_dynamic tn_getattr pthread_getattr_np "libpthread.so.0"
//go:cgo_import_dynamic tn_attrinit pthread_attr_init "libpthread.so.0"
//go:cgo_import_dynamic tn_destroy pthread_attr_destroy "libpthread.so.0"
//go:cgo_import_dynamic tn_stack pthread_attr_getstack "libpthread.so.0"
//go:cgo_import_dynamic tn_fill sigfillset "libc.so.6"
//go:cgo_import_dynamic tn_setenv setenv "libc.so.6"
//go:cgo_import_dynamic tn_unsetenv unsetenv "libc.so.6"
//go:cgo_import_dynamic tn_malloc malloc "libc.so.6"
//go:cgo_import_dynamic tn_free free "libc.so.6"
//go:cgo_import_dynamic tn_abort abort "libc.so.6"
