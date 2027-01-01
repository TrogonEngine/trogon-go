//go:build amd64 || arm64

package native

import _ "unsafe"

//go:cgo_import_dynamic tn_dlopen dlopen "libc.so"
//go:cgo_import_dynamic tn_dlsym dlsym "libc.so"
//go:cgo_import_dynamic tn_dlerror dlerror "libc.so"
//go:cgo_import_dynamic tn_dlclose dlclose "libc.so"

const (
	localFlags    = 2 | 0x200
	providerFlags = 2 | 0x100
	defaultScope  = ^uintptr(1)
)

//go:cgo_import_dynamic tn_errno __errno "libc.so"

//go:cgo_import_dynamic tn_create pthread_create "libpthread.so"
//go:cgo_import_dynamic tn_detach pthread_detach "libpthread.so"
//go:cgo_import_dynamic tn_mask pthread_sigmask "libpthread.so"
//go:cgo_import_dynamic tn_attrinit pthread_attr_init "libpthread.so"
//go:cgo_import_dynamic tn_destroy pthread_attr_destroy "libpthread.so"
//go:cgo_import_dynamic tn_setenv setenv "libc.so"
//go:cgo_import_dynamic tn_unsetenv unsetenv "libc.so"
//go:cgo_import_dynamic tn_malloc malloc "libc.so"
//go:cgo_import_dynamic tn_free free "libc.so"
//go:cgo_import_dynamic tn_abort abort "libc.so"
//go:cgo_import_dynamic tn_defaultsize pthread_attr_getstacksize "libpthread.so"
//go:cgo_import_dynamic tn_altstack __sigaltstack14 "libc.so"

// The NetBSD C runtime expects these executable symbols even when
// the Go linker provides startup instead of crt0.
//
//go:linkname environment environ
var environment uintptr

//go:linkname programName __progname
var programName uintptr

//go:linkname processStrings __ps_strings
var processStrings uintptr
