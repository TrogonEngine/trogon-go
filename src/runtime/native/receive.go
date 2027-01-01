// Copyright 2027 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (linux || darwin || freebsd || netbsd) && (amd64 || arm64) && !(android && amd64)

package native

import (
	"errors"
	"internal/abi"
	"reflect"
	"runtime"
	"runtime/native/types"
	"sync/atomic"
	"unsafe"
)

// A slot is never recycled. Native callers may hold the address beyond
// the lifetime of the Go object which first registered it.
const maxCallbacks = 2000

type incoming struct {
	Reg   registers
	Stack unsafe.Pointer
	Slot  uintptr
}
type receiver func(*incoming)

var listeners [maxCallbacks]atomic.Pointer[receiver]
var used atomic.Uint32
var receivePC = abi.FuncPCABIInternal(receive)

func callbackTable()
func trampolineEntryAddr(i int) uintptr {
	stride := uintptr(10)
	if arm {
		stride = 8
	}
	return abi.FuncPCABI0(callbackTable) + uintptr(i)*stride
}
func CallbackCount() int { return int(used.Load()) }

func publish(fn receiver) (uintptr, error) {
	for {
		i := used.Load()
		if i == maxCallbacks {
			return 0, ErrCallbackLimit
		}
		if used.CompareAndSwap(i, i+1) {
			listeners[i].Store(&fn)
			return trampolineEntryAddr(int(i)), nil
		}
	}
}

func receive(ptr unsafe.Pointer) {
	f := (*incoming)(ptr)
	if f.Slot >= maxCallbacks {
		f.Reg = registers{}
		return
	}
	fn := listeners[f.Slot].Load()
	if fn == nil {
		f.Reg = registers{}
		return
	}
	(*fn)(f)
}

func (f *incoming) finish(v valuePlan, ret unsafe.Pointer) {
	if v.indirect {
		idx := v.parts[0].location / 8
		dest := *(*unsafe.Pointer)(unsafe.Pointer(&f.Reg.I[idx]))
		moveBytes(dest, ret, v.size)
		f.Reg.I[0] = uintptr(dest)
	} else if v.size != 0 {
		writeValue(unsafe.Pointer(&f.Reg), v, ret)
	}
}

// NewClosure publishes an entry with a prepared, non-variadic native ABI.
// Both the storage and the argument vector are local to one invocation.
func NewClosure(sig *types.CallInterface, fn ClosureFunc) (uintptr, error) {
	if sig == nil || fn == nil || sig.FixedArgCount != 0 {
		return 0, ErrClosureUnsupported
	}
	p, ok := sig.Program.(*program)
	if !ok || !p.matches(sig) {
		return 0, errors.New("native: invalid closure signature")
	}
	return publish(func(f *incoming) {
		args := make([]unsafe.Pointer, len(p.in))
		for i, v := range p.in {
			args[i] = unsafe.Pointer(&make([]byte, v.size)[0])
			readValue(args[i], v, &f.Reg, f.Stack)
		}
		var ret unsafe.Pointer
		if p.result.size != 0 {
			ret = unsafe.Pointer(&make([]byte, p.result.size)[0])
		}
		fn(ret, args)
		f.finish(p.result, ret)
	})
}

func reflected(t reflect.Type) *descriptor {
	switch t.Kind() {
	case reflect.Bool, reflect.Uint8:
		return types.UInt8TypeDescriptor
	case reflect.Uint16:
		return types.UInt16TypeDescriptor
	case reflect.Uint32:
		return types.UInt32TypeDescriptor
	case reflect.Uint64, reflect.Uint, reflect.Uintptr:
		return types.UInt64TypeDescriptor
	case reflect.Int8:
		return types.SInt8TypeDescriptor
	case reflect.Int16:
		return types.SInt16TypeDescriptor
	case reflect.Int32:
		return types.SInt32TypeDescriptor
	case reflect.Int64, reflect.Int:
		return types.SInt64TypeDescriptor
	case reflect.Pointer, reflect.UnsafePointer:
		return types.PointerTypeDescriptor
	case reflect.Float32:
		return types.FloatTypeDescriptor
	case reflect.Float64:
		return types.DoubleTypeDescriptor
	case reflect.Struct, reflect.Array:
		d := &descriptor{Kind: types.StructType, Size: t.Size(), Alignment: uintptr(t.Align())}
		if t.Kind() == reflect.Struct {
			for i := range t.NumField() {
				d.Members = append(d.Members, reflected(t.Field(i).Type))
			}
		} else {
			if t.Len() > 65536 {
				panic(ErrTooManyArguments)
			}
			child := reflected(t.Elem())
			for range t.Len() {
				d.Members = append(d.Members, child)
			}
		}
		return d
	default:
		panic("native: unsupported callback type " + t.String())
	}
}

// NewCallback reserves a permanent native address for a Go function.
// It accepts scalar and fixed-layout aggregate arguments and at most one
// result. Callbacks must return normally and must never return Go pointers.
func NewCallback(fn any) uintptr {
	value := reflect.ValueOf(fn)
	if value.Kind() != reflect.Func || value.IsNil() {
		panic("native: expected a function")
	}
	t := value.Type()
	if t.IsVariadic() || t.NumOut() > 1 {
		panic(ErrClosureUnsupported)
	}
	inputs := make([]*descriptor, t.NumIn())
	for i := range inputs {
		inputs[i] = reflected(t.In(i))
	}
	out := types.VoidTypeDescriptor
	if t.NumOut() != 0 {
		out = reflected(t.Out(0))
	}
	var sig types.CallInterface
	if err := Prepare(&sig, types.DefaultCall, out, inputs); err != nil {
		panic(err)
	}
	p := sig.Program.(*program)
	handler := func(f *incoming) {
		args := make([]reflect.Value, len(p.in))
		for i, v := range p.in {
			x := reflect.New(t.In(i))
			readValue(x.UnsafePointer(), v, &f.Reg, f.Stack)
			args[i] = x.Elem()
		}
		got := value.Call(args)
		if len(got) != 0 {
			storage := reflect.New(t.Out(0))
			storage.Elem().Set(got[0])
			f.finish(p.result, storage.UnsafePointer())
			runtime.KeepAlive(storage)
		}
	}
	// Avoid reflection and allocation on common event and audio signatures.
	switch call := fn.(type) {
	case func(uintptr) uintptr:
		handler = func(f *incoming) { f.Reg.I[0] = call(f.Reg.I[0]) }
	case func(uintptr, uintptr) uintptr:
		handler = func(f *incoming) { a := &f.Reg.I; a[0] = call(a[0], a[1]) }
	case func(uintptr, uintptr, uintptr) uintptr:
		handler = func(f *incoming) { a := &f.Reg.I; a[0] = call(a[0], a[1], a[2]) }
	case func(uintptr, uintptr, uintptr, uintptr) uintptr:
		handler = func(f *incoming) { a := &f.Reg.I; a[0] = call(a[0], a[1], a[2], a[3]) }
	case func(uintptr, uintptr, uintptr, uintptr, uintptr) uintptr:
		handler = func(f *incoming) { a := &f.Reg.I; a[0] = call(a[0], a[1], a[2], a[3], a[4]) }
	case func(uintptr, uintptr, uintptr):
		handler = func(f *incoming) { a := &f.Reg.I; call(a[0], a[1], a[2]) }
	}
	pc, err := publish(handler)
	if err != nil {
		panic(err)
	}
	return pc
}
