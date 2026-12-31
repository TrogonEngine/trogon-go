//go:build trogonruntime

package runtime

type trogonAllocState struct {
	objects uint64
	bytes   uint64
}

//go:nosplit
func trogonAccountMalloc(size uintptr) {
	gp := getg()
	gp.trogonAlloc.objects++
	gp.trogonAlloc.bytes += uint64(size)
}

// TrogonAllocations returns nonzero heap requests and requested bytes on
// this goroutine. Take differences on the same goroutine. Stack allocations,
// size-class padding and work delegated to other goroutines are excluded.
func TrogonAllocations() (objects, bytes uint64) {
	c := getg().trogonAlloc
	return c.objects, c.bytes
}
