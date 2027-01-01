// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !cgo && (linux || darwin || freebsd || netbsd) && (amd64 || arm64) && !(android && amd64)

package native

import _ "unsafe"

// Importing native installs one pthread provider before rt0_go. This is
// the runtime's existing foreign-call protocol. The linknames must match
// runtime/cgo.go and runtime/env_posix.go. A second provider would define
// these same symbols. Link only one provider per program.
//
//go:linkname foreignThreads runtime.iscgo
var foreignThreads = true

//go:linkname initPC trogonNativeInit
var initPC byte

//go:linkname initHook _cgo_init
var initHook = &initPC

//go:linkname startPC trogonNativeStart
var startPC byte

//go:linkname startHook _cgo_thread_start
var startHook = &startPC

// Supply the actual stack interval when cgocallback attaches a pthread.
//
//go:linkname boundsPC trogonNativeBounds
var boundsPC byte

//go:linkname boundsHook _cgo_getstackbound
var boundsHook = &boundsPC

//go:linkname envPC trogonNativeSetenv
var envPC byte

//go:linkname envHook runtime._cgo_setenv
var envHook = &envPC

//go:linkname unsetPC trogonNativeUnsetenv
var unsetPC byte

//go:linkname unsetHook runtime._cgo_unsetenv
var unsetHook = &unsetPC

// The native entry points wait for registration and cgocallback waits
// for package init. There is no separate C initialization queue.
//
//go:linkname readyPC trogonNativeReady
var readyPC byte

//go:linkname readyHook _cgo_notify_runtime_init_done
var readyHook = &readyPC

// Foreign threads borrow an M for each callback. A zero key tells the
// runtime to drop it on return instead of waiting for a TLS destructor.
var noKey uintptr

//go:linkname keyHook _cgo_pthread_key_created
var keyHook = &noKey

// Assembly calls crosscall2 directly. No C function pointer needs patching.
//
//go:linkname setCrosscall runtime.set_crosscall2
var setCrosscall = func() {}

// rt0_go supplies its native-ABI TLS setter before creating any threads.
var setg uintptr

// Mirrors the leading fields used by runtime.newm1 and mstart0. Only
// the stable g0 and function addresses cross to the child. The start record
// belongs to the creating thread and expires when the hook returns.
type threadStart struct{ g0, tls, fn uintptr }
type stackBounds struct{ lo, hi uintptr }
