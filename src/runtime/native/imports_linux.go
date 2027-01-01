//go:build !android && (amd64 || arm64)

package native

import _ "unsafe"

//go:cgo_import_dynamic tn_dlopen dlopen "libdl.so.2"
//go:cgo_import_dynamic tn_dlsym dlsym "libdl.so.2"
//go:cgo_import_dynamic tn_dlerror dlerror "libdl.so.2"
//go:cgo_import_dynamic tn_dlclose dlclose "libdl.so.2"

const (
	localFlags    = 2
	providerFlags = 2 | 0x100
	defaultScope  = 0
)

//go:cgo_import_dynamic tn_errno __errno_location "libc.so.6"
