// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build amd64 || arm64

package native

import (
	"reflect"
	"runtime/native/types"
	"sync/atomic"
	"syscall"
)

var callbacks atomic.Int32

func CallbackCount() int                                            { return int(callbacks.Load()) }
func NewClosure(*types.CallInterface, ClosureFunc) (uintptr, error) { return 0, ErrClosureUnsupported }

// Windows owns its callback table. Supply a zero status for void handlers.
func NewCallback(fn any) uintptr {
	v := reflect.ValueOf(fn)
	if v.Kind() != reflect.Func || v.IsNil() {
		panic("native: expected a function")
	}
	t := v.Type()
	if t.NumOut() == 0 {
		args := make([]reflect.Type, t.NumIn())
		for i := range args {
			args[i] = t.In(i)
		}
		ret := reflect.ValueOf(uintptr(0))
		fn = reflect.MakeFunc(reflect.FuncOf(args, []reflect.Type{ret.Type()}, false), func(a []reflect.Value) []reflect.Value {
			v.Call(a)
			return []reflect.Value{ret}
		}).Interface()
	}
	addr := syscall.NewCallback(fn)
	callbacks.Add(1)
	return addr
}
