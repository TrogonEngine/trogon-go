//go:build amd64 || arm64

package native

import _ "unsafe"

//go:cgo_import_dynamic tn_dlopen dlopen "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic tn_dlsym dlsym "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic tn_dlerror dlerror "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic tn_dlclose dlclose "/usr/lib/libSystem.B.dylib"

const (
	localFlags    = 2 | 4
	providerFlags = 2 | 8
	defaultScope  = ^uintptr(1)
)

//go:cgo_import_dynamic tn_errno __error "/usr/lib/libSystem.B.dylib"

//go:cgo_import_dynamic tn_create pthread_create "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic tn_detach pthread_detach "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic tn_mask pthread_sigmask "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic tn_self pthread_self "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic tn_attrinit pthread_attr_init "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic tn_destroy pthread_attr_destroy "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic tn_setenv setenv "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic tn_unsetenv unsetenv "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic tn_malloc malloc "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic tn_free free "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic tn_abort abort "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic tn_top pthread_get_stackaddr_np "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic tn_size pthread_get_stacksize_np "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic tn_setsize pthread_attr_setstacksize "/usr/lib/libSystem.B.dylib"
