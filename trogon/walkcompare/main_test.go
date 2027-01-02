package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestMeasurement(t *testing.T) {
	w := walk{Route: "delivery", Culling: "shadows", Width: 1920, Height: 1080, Presents: 501, Misses: 500, ElapsedNS: 10e9, End: counter{AllocatedBytes: 500 * 1024, Cycles: 3}}
	for range 500 {
		w.Intervals = append(w.Intervals, struct{ IntervalNS int64 }{20e6})
	}
	want := metrics{50, 100, 20, 20, 20, 1, 1, 3}
	if got, err := w.measure(1024); err != nil || got != want {
		t.Fatal(got, err)
	}
	w.TraceMode = "gpu"
	if _, err := w.measure(1024); err == nil {
		t.Fatal("accepted traced run")
	}
	w.TraceMode = ""
	w.Misses--
	if _, err := w.measure(1024); err == nil {
		t.Fatal("accepted inconsistent missed frame counter")
	}
}

func TestMedian(t *testing.T) {
	if got := median([]metrics{{1, 4}, {9, 1}, {3, 5}, {2, 3}}); got != (metrics{2.5, 3.5}) {
		t.Fatal(got)
	}
}

func TestLoadWalk(t *testing.T) {
	dir := t.TempDir()
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	w := walk{GoVersion: "test", Route: "delivery", Culling: "shadows", Width: 1920, Height: 1080, Presents: 626, ElapsedNS: 10e9}
	for range 625 {
		w.Intervals = append(w.Intervals, struct{ IntervalNS int64 }{16e6})
	}
	data, err := json.Marshal(w)
	if err != nil {
		t.Fatal(err)
	}
	write("frames.json", string(data))
	write("resources.txt", "peak_kib=2048 user_s=12 sys_s=1\n")
	host := "time\nworkers=20 culling=shadows GOMAXPROCS=auto\nfps=72 profile=0\ntrace=off\n"
	write("host.txt", host)
	if _, _, err := load(dir, 20); err == nil {
		t.Fatal("accepted incomplete walk")
	}
	write("summary.txt", "scored\n")
	if m, version, err := load(dir, 20); err != nil || version != "test" || m != (metrics{62.5, 0, 16, 16, 16, 2, 0, 0}) {
		t.Fatal(m, version, err)
	}
	if _, _, err := load(dir, 0); err == nil {
		t.Fatal("accepted wrong load")
	}
	for _, bad := range []string{"fps=0 profile=0\ntrace=off", "fps=72 profile=1\ntrace=off", "fps=72 profile=0\ntrace=host"} {
		write("host.txt", "time\nworkers=20 culling=shadows GOMAXPROCS=auto\n"+bad+"\n")
		if _, _, err := load(dir, 20); err == nil {
			t.Fatal("accepted incompatible walk", bad)
		}
	}
}
