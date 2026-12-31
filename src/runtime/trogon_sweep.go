//go:build trogonruntime

package runtime

// TrogonSweepIdle helps finish an existing sweep during a frame's idle
// interval. The time budget is advisory: sweeping a span is indivisible.
// Returns spans swept and pages freed, without starting another GC cycle.
func TrogonSweepIdle(budgetNS int64) (spans uint32, pages uint64) {
	if budgetNS <= 0 || isSweepDone() {
		return
	}
	deadline := nanotime() + min(budgetNS, 250000)
	for spans < 32 && nanotime() < deadline {
		n := sweepone()
		if n == ^uintptr(0) {
			break
		}
		spans++
		pages += uint64(n)
	}
	return
}
