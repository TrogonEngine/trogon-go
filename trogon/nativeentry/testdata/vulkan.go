// Query the system Vulkan loader without the SDK or any Go module.
// Run with Trogon Go on Linux/amd64 or Linux/arm64 with glibc.
package main

import (
	"fmt"
	"os"
	"runtime/native"
)

func queryVersion() (err error) {
	lib, err := native.Open("libvulkan.so.1")
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := lib.Close(); err == nil {
			err = closeErr
		}
	}()
	resolve, err := lib.Lookup("vkGetInstanceProcAddr")
	if err != nil {
		return err
	}
	fn, err := lib.ProcAddress(resolve, 0, "vkEnumerateInstanceVersion")
	if err != nil {
		return err
	}
	if fn == nil {
		return fmt.Errorf("vkEnumerateInstanceVersion requires a Vulkan 1.1 or newer loader")
	}
	version, status, err := lib.CallUint32Out(fn)
	if err != nil {
		return err
	}
	if status != 0 || version == 0 {
		return fmt.Errorf("vkEnumerateInstanceVersion returned %d, version %#x", status, version)
	}
	fmt.Printf("Vulkan loader API %d.%d.%d\n", (version>>22)&127, (version>>12)&1023, version&4095)
	return nil
}

func main() {
	if err := queryVersion(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
