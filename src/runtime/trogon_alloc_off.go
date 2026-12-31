//go:build !trogonruntime

package runtime

type trogonAllocState struct{}

func trogonAccountMalloc(size uintptr) {}
