// Command walkscore validates a delivery walk and scores every interval
// between successive present returns. It never discards the first second.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"slices"
)

type counters struct {
	Cycles, AllocatedBytes, DirectHandoffs, FallbackHandoffs uint64
}

type culling struct {
	Dispatches, Candidates, Layers int64
}

type span struct {
	WallNS, RunnableNS int64
	CPUValid           bool
}

type trace struct {
	Extract, Throttle, Encode, Submit span
	GPU                               *struct {
		TotalNS    int64
		Incomplete bool
		Error      string
	}
}

type interval struct {
	Present, Frame                      int
	ElapsedNS, IntervalNS               int64
	Eye                                 [3]float32
	StagesValid, ShadowValid            bool
	ThroughAcquireNS, DrawNS, PresentNS int64
	Camera, Shadow                      culling
	DepthPasses                         int64
	Trace                               *trace
}

type walk struct {
	Route, Culling, GoVersion string
	TraceMode                 string
	Seed                      uint64
	Width, Height, Presents   int
	ElapsedNS, ExcessNS       int64
	Misses, LongestStreak     int
	Start, End                counters
	Intervals                 []interval
}

func main() {
	log.SetFlags(0)
	if len(os.Args) != 3 {
		log.Fatal("usage: score frames.json shadows|camera|both|off")
	}
	file, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	var w walk
	if err = json.NewDecoder(file).Decode(&w); err != nil {
		log.Fatal(err)
	}
	if err = w.score(os.Args[2]); err != nil {
		log.Fatal(err)
	}
}

func (w *walk) score(mode string) error {
	const deadline = int64(1_000_000_000 / 60)
	n := len(w.Intervals)
	if w.Route != "delivery" || w.Width != 1920 || w.Height != 1080 || w.Seed != 0 || w.Culling != mode ||
		n == 0 || w.Presents != n+1 || w.ElapsedNS < 9_500_000_000 || w.ElapsedNS > 10_500_000_000 {
		return fmt.Errorf("unexpected route, surface, duration or present count")
	}
	var elapsed, excess, layers, passes, dispatch, camera, candidates, instances, skew int64
	var misses, streak, longest, worst, samples int
	durations := make([]int64, n)
	for i, r := range w.Intervals {
		d := r.IntervalNS
		elapsed += d
		if d <= 0 || elapsed != r.ElapsedNS || r.Present != i+2 {
			return fmt.Errorf("missing or inconsistent interval %d", i+1)
		}
		// Present-to-present uses Go's monotonic clock. Acquire and draw
		// cross threads as Unix timestamps. Record any discrepancy without
		// changing the deadline test or throwing away an outlier.
		if r.StagesValid {
			delta := d - r.ThroughAcquireNS - r.DrawNS - r.PresentNS
			skew = max(skew, delta, -delta)
		}
		durations[i] = d
		if d > durations[worst] {
			worst = i
		}
		if d > deadline {
			misses++
			streak++
			longest = max(longest, streak)
			excess += d - deadline
		} else {
			streak = 0
		}
		if r.ShadowValid {
			samples++
			layers += r.Shadow.Layers
			passes += r.DepthPasses
			dispatch += r.Shadow.Dispatches
			candidates += r.Shadow.Candidates
			camera += r.Camera.Dispatches
			instances += r.Camera.Candidates
		}
	}
	if w.Intervals[0].Eye == w.Intervals[n-1].Eye || w.ElapsedNS != elapsed || w.ExcessNS != excess ||
		w.Misses != misses || w.LongestStreak != longest || samples < max(1, n-1) {
		return fmt.Errorf("stationary camera or inconsistent frame report")
	}
	shadows := mode == "both" || mode == "shadows"
	views := mode == "both" || mode == "camera"
	if !shadows && !views && mode != "off" || shadows != (dispatch > 0) || shadows != (candidates > 0) ||
		views != (camera > 0) || views != (instances > 0) || passes <= 0 {
		return fmt.Errorf("requested culling or depth counters unavailable in %s mode", mode)
	}
	slices.Sort(durations)
	if w.TraceMode != "" {
		if err := w.scoreTrace(deadline); err != nil {
			return err
		}
	}
	ms := func(q int) float64 { return float64(durations[(n*q-1)/100]) / 1e6 }
	fmt.Printf("%s  %.2f FPS  late %d/%d (%.2f%%)  streak %d  excess %.2f ms\n",
		w.GoVersion, float64(n)*1e9/float64(elapsed), misses, n, 100*float64(misses)/float64(n), longest, float64(excess)/1e6)
	r := w.Intervals[worst]
	fmt.Printf("ms  p50 %.3f  p95 %.3f  p99 %.3f  max %.3f at frame %d, eye %v\n", ms(50), ms(95), ms(99), ms(100), r.Frame, r.Eye)
	fmt.Printf("Maximum clock difference between interval and stage sum %d ns\n", skew)
	fmt.Printf("GPU samples %d  camera candidates %d dispatches %d  shadow candidates %d dispatches %d layers %d  physical depth passes %d\n",
		samples, instances, camera, candidates, dispatch, layers, passes)
	fmt.Printf("GC cycles %d  allocated %d bytes  direct handoffs %d  fallbacks %d\n", w.End.Cycles-w.Start.Cycles,
		w.End.AllocatedBytes-w.Start.AllocatedBytes, w.End.DirectHandoffs-w.Start.DirectHandoffs, w.End.FallbackHandoffs-w.Start.FallbackHandoffs)
	return nil
}

// CPU queue waits are a subset of host wall time. GPU times can overlap
// the following frame, so never add them to the wall or queue columns.
func (w *walk) scoreTrace(deadline int64) error {
	if w.TraceMode != "gpu" && w.TraceMode != "host" {
		return fmt.Errorf("invalid trace mode %q", w.TraceMode)
	}
	var sampled, queued, waited, timed, over int
	var total int64
	for _, r := range w.Intervals {
		v := r.Trace
		if v == nil {
			continue
		}
		sampled++
		var wait int64
		valid := true
		for _, s := range [...]span{v.Extract, v.Throttle, v.Encode, v.Submit} {
			if s.WallNS < 0 || s.RunnableNS < 0 {
				return fmt.Errorf("negative trace time on frame %d", r.Frame)
			}
			wait += s.RunnableNS
			valid = valid && s.CPUValid
		}
		if valid && r.IntervalNS > deadline {
			queued++
			total += wait
			if wait > 2_000_000 {
				waited++
			}
		}
		if g := v.GPU; g != nil && !g.Incomplete && g.Error == "" && g.TotalNS > 0 {
			timed++
			if g.TotalNS > deadline {
				over++
			}
		}
	}
	if sampled == 0 || (w.TraceMode == "gpu" && timed == 0) {
		return fmt.Errorf("no usable %s trace samples", w.TraceMode)
	}
	fmt.Printf("Diagnostic %s trace, host samples %d/%d, complete GPU samples %d, GPU over budget %d\n", w.TraceMode, sampled, len(w.Intervals), timed, over)
	if queued > 0 {
		fmt.Printf("Late frames with scheduler counters %d/%d, mean runnable wait %.3f ms, over 2 ms %d\n", queued, w.Misses, float64(total)/1e6/float64(queued), waited)
	}
	return nil
}
