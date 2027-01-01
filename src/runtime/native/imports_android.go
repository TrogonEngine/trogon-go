//go:build arm64

package native

import _ "unsafe"

//go:cgo_import_dynamic tn_dlopen dlopen "libdl.so"
//go:cgo_import_dynamic tn_dlsym dlsym "libdl.so"
//go:cgo_import_dynamic tn_dlerror dlerror "libdl.so"
//go:cgo_import_dynamic tn_dlclose dlclose "libdl.so"

const (
	localFlags    = 2
	providerFlags = 2 | 0x1000
	defaultScope  = 0
)

//go:cgo_import_dynamic tn_errno __errno "libc.so"

//go:cgo_import_dynamic tn_create pthread_create "libc.so"
//go:cgo_import_dynamic tn_detach pthread_detach "libc.so"
//go:cgo_import_dynamic tn_mask pthread_sigmask "libc.so"
//go:cgo_import_dynamic tn_self pthread_self "libc.so"
//go:cgo_import_dynamic tn_getattr pthread_getattr_np "libc.so"
//go:cgo_import_dynamic tn_attrinit pthread_attr_init "libc.so"
//go:cgo_import_dynamic tn_destroy pthread_attr_destroy "libc.so"
//go:cgo_import_dynamic tn_stack pthread_attr_getstack "libc.so"
//go:cgo_import_dynamic tn_fill sigfillset "libc.so"
//go:cgo_import_dynamic tn_setenv setenv "libc.so"
//go:cgo_import_dynamic tn_unsetenv unsetenv "libc.so"
//go:cgo_import_dynamic tn_malloc malloc "libc.so"
//go:cgo_import_dynamic tn_free free "libc.so"
//go:cgo_import_dynamic tn_abort abort "libc.so"
