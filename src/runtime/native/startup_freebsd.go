//go:build !cgo && freebsd && (amd64 || arm64)

package native

import _ "unsafe"

// The fork can declare its own native exports without a host object.
//
//go:cgo_export_dynamic environ
//go:cgo_export_dynamic __progname
//go:linkname environment environ
var environment uintptr

//go:linkname programName __progname
var programName uintptr
