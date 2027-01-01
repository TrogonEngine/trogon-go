//go:build windows && (amd64 || arm64)

package native

import (
	"syscall"
	"unsafe"
)

func LoadLibrary(name string) (unsafe.Pointer, error) {
	h, err := syscall.LoadLibrary(name)
	return *(*unsafe.Pointer)(unsafe.Pointer(&h)), err
}

func GetSymbol(handle unsafe.Pointer, name string) (unsafe.Pointer, error) {
	p, err := syscall.GetProcAddress(syscall.Handle(uintptr(handle)), name)
	return *(*unsafe.Pointer)(unsafe.Pointer(&p)), err
}

func FreeLibrary(handle unsafe.Pointer) error {
	if handle == nil {
		return nil
	}
	return syscall.FreeLibrary(syscall.Handle(uintptr(handle)))
}
