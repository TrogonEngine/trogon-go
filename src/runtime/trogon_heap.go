// Experimental local addition for the Trogon profiler, Go 1.27.1.
package runtime

import "unsafe"

// TrogonBlock identifies one allocation slot while its original references
// stay alive. Never persist these keys or compare them between snapshots.
// Bytes includes allocator rounding and inline metadata. MayPack is true
// for the pointer-free class also used for tiny allocations.
type TrogonBlock struct {
	base    uintptr
	Bytes   uintptr
	MayPack bool
}

// TrogonBlockFor accepts only a valid pointer into live Go data.
// Stack, static data and user arenas have no supported slot here.
// Read fixed span metadata without sampling, walking or changing the heap.
// Keep the source alive through the call and through any use as an identity.
//
//go:nosplit
func TrogonBlockFor(p unsafe.Pointer) (TrogonBlock, bool) {
	if p == nil || heapObjectsCanMove() {
		return TrogonBlock{}, false
	}
	addr := uintptr(p)
	s := spanOfHeap(addr)
	if s == nil || s.isUserArenaChunk {
		return TrogonBlock{}, false
	}
	b := TrogonBlock{base: s.objBase(addr), Bytes: s.elemsize, MayPack: s.spanclass.noscan() && s.spanclass.sizeclass() == tinySizeClass}
	KeepAlive(p)
	return b, true
}

// TrogonBlockID is an opaque one-word key. Only compare identities from
// the same capture while the original references are kept alive.
type TrogonBlockID struct{ base uintptr }

func (b TrogonBlock) ID() TrogonBlockID { return TrogonBlockID{b.base} }

// Contains tests another live pointer against a previously resolved slot.
// A zero block cannot match. Do not use this across captures or a mutation.
func (b TrogonBlock) Contains(p unsafe.Pointer) bool {
	return uintptr(p)-b.base < b.Bytes
}
