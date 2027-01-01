//go:build amd64 || arm64

package native

import _ "unsafe"

//go:cgo_import_dynamic tn_dlopen dlopen "libc.so.7"
//go:cgo_import_dynamic tn_dlsym dlsym "libc.so.7"
//go:cgo_import_dynamic tn_dlerror dlerror "libc.so.7"
//go:cgo_import_dynamic tn_dlclose dlclose "libc.so.7"

const (
	localFlags    = 2
	providerFlags = 2 | 0x100
	defaultScope  = ^uintptr(1)
)

//go:cgo_import_dynamic tn_errno __error "libc.so.7"

//go:cgo_import_dynamic tn_create pthread_create "libthr.so.3"
//go:cgo_import_dynamic tn_detach pthread_detach "libthr.so.3"
//go:cgo_import_dynamic tn_mask pthread_sigmask "libthr.so.3"
//go:cgo_import_dynamic tn_self pthread_self "libthr.so.3"
//go:cgo_import_dynamic tn_getattr pthread_attr_get_np "libthr.so.3"
//go:cgo_import_dynamic tn_attrinit pthread_attr_init "libthr.so.3"
//go:cgo_import_dynamic tn_destroy pthread_attr_destroy "libthr.so.3"
//go:cgo_import_dynamic tn_stack pthread_attr_getstack "libthr.so.3"
//go:cgo_import_dynamic tn_setenv setenv "libc.so.7"
//go:cgo_import_dynamic tn_unsetenv unsetenv "libc.so.7"
//go:cgo_import_dynamic tn_malloc malloc "libc.so.7"
//go:cgo_import_dynamic tn_free free "libc.so.7"
//go:cgo_import_dynamic tn_abort abort "libc.so.7"
