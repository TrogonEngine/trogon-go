package main

import "testing"

func TestWalkDeadlines(t *testing.T) {
	const d = int64(1_000_000_000 / 60)
	w := walk{Route: "delivery", Width: 1920, Height: 1080, Culling: "shadows", Presents: 601,
		Intervals: make([]interval, 600), Misses: 2, LongestStreak: 2, ExcessNS: 2}
	for i := range w.Intervals {
		ns := d
		if i == 0 || i == 1 {
			ns++
		}
		w.ElapsedNS += ns
		w.Intervals[i] = interval{Present: i + 2, Frame: i + 2, ElapsedNS: w.ElapsedNS, IntervalNS: ns,
			Eye: [3]float32{float32(i)}, StagesValid: true, DrawNS: ns - 3, ShadowValid: true, DepthPasses: 10,
			Shadow: culling{Dispatches: 1, Candidates: 22, Layers: 30}}
	}
	if err := w.score("shadows"); err != nil {
		t.Fatal(err)
	}
	if err := w.score("both"); err == nil {
		t.Fatal("accepted wrong mode")
	}
	w.Misses--
	if err := w.score("shadows"); err == nil {
		t.Fatal("lost a deadline")
	}
	w.Misses++
	w.Intervals[2].Present++
	if err := w.score("shadows"); err == nil {
		t.Fatal("lost a present")
	}
	w.Intervals[2].Present--
	for i := range w.Intervals {
		w.Intervals[i].Shadow = culling{}
	}
	if err := w.score("shadows"); err == nil {
		t.Fatal("GPU silently disabled")
	}
}

func TestWalkTraceCoverage(t *testing.T) {
	w := walk{TraceMode: "gpu", Intervals: []interval{{Frame: 1, Trace: &trace{}}}}
	if err := w.scoreTrace(100); err == nil {
		t.Fatal("accepted missing GPU times")
	}
	w.TraceMode = "host"
	if err := w.scoreTrace(100); err != nil {
		t.Fatal(err)
	}
	w.Intervals[0].Trace.Submit.WallNS = -1
	if err := w.scoreTrace(100); err == nil {
		t.Fatal("accepted a negative submit duration")
	}
	w.Intervals[0].Trace = nil
	if err := w.scoreTrace(100); err == nil {
		t.Fatal("accepted empty trace")
	}
}
