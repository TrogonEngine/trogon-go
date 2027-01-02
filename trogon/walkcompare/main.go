// Command walkcompare summarizes complete, alternated Harbor comparisons.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type counter struct {
	AllocatedBytes, Cycles uint64
}

type walk struct {
	Route, Culling, TraceMode, GoVersion  string
	Width, Height, Seed, Presents, Misses int
	ElapsedNS                             int64
	Start, End                            counter
	Intervals                             []struct{ IntervalNS int64 }
}

type metrics [8]float64

func (w walk) measure(rssKiB int64) (metrics, error) {
	n := len(w.Intervals)
	if w.Route != "delivery" || w.Culling != "shadows" || w.TraceMode != "" || w.Width != 1920 || w.Height != 1080 || w.Seed != 0 ||
		n == 0 || n+1 != w.Presents || w.ElapsedNS < 9500000000 || w.ElapsedNS > 10500000000 || rssKiB <= 0 ||
		w.End.Cycles < w.Start.Cycles || w.End.AllocatedBytes < w.Start.AllocatedBytes {
		return metrics{}, fmt.Errorf("invalid or instrumented walk")
	}
	ns := make([]int64, n)
	var total int64
	misses := 0
	for i, f := range w.Intervals {
		if f.IntervalNS <= 0 {
			return metrics{}, fmt.Errorf("bad frame %d", i)
		}
		ns[i] = f.IntervalNS
		total += f.IntervalNS
		if f.IntervalNS > 1_000_000_000/60 {
			misses++
		}
	}
	if total != w.ElapsedNS || misses != w.Misses {
		return metrics{}, fmt.Errorf("inconsistent frame counters")
	}
	slices.Sort(ns)
	q := func(p int) float64 { return float64(ns[(p*n-1)/100]) / 1e6 }
	return metrics{1e9 * float64(n) / float64(total), 100 * float64(misses) / float64(n), q(50), q(95), q(99), float64(rssKiB) / 1024, float64(w.End.AllocatedBytes-w.Start.AllocatedBytes) / 1024 / float64(n), float64(w.End.Cycles - w.Start.Cycles)}, nil
}

func median(samples []metrics) (out metrics) {
	v := make([]float64, len(samples))
	for i := range out {
		for j, m := range samples {
			v[j] = m[i]
		}
		slices.Sort(v)
		out[i] = (v[(len(v)-1)/2] + v[len(v)/2]) / 2
	}
	return out
}

func load(dir string, workers int) (metrics, string, error) {
	read := func(name string) ([]byte, error) { return os.ReadFile(filepath.Join(dir, name)) }
	var result metrics
	host, err := read("host.txt")
	if err != nil {
		return result, "", err
	}
	if !strings.Contains(string(host), fmt.Sprintf("\nworkers=%d culling=shadows ", workers)) || !strings.Contains(string(host), "\nfps=72 profile=0\ntrace=off\n") {
		return result, "", fmt.Errorf("incorrect load, cap or instrumentation")
	}
	if b, err := read("summary.txt"); err != nil || len(b) == 0 {
		return result, "", fmt.Errorf("walk has no score")
	}
	res, err := read("resources.txt")
	if err != nil {
		return result, "", err
	}
	var peak int64
	if _, err = fmt.Sscanf(string(res), "peak_kib=%d", &peak); err != nil {
		return result, "", err
	}
	data, err := read("frames.json")
	if err != nil {
		return result, "", err
	}
	var w walk
	if err = json.Unmarshal(data, &w); err != nil {
		return result, "", err
	}
	result, err = w.measure(peak)
	return result, w.GoVersion, err
}

func main() {
	log.SetFlags(0)
	if len(os.Args) != 3 {
		log.Fatal("usage: walkcompare dir blocks")
	}
	blocks, err := strconv.Atoi(os.Args[2])
	if err != nil || blocks < 1 || blocks > 99 {
		log.Fatal("invalid block count")
	}
	var version string
	var output strings.Builder
	fmt.Fprintln(&output, "workers variant n fps late_pct p50_ms p95_ms p99_ms peak_MiB alloc_KiB_per_frame gc_cycles")
	for _, w := range []int{0, 20} {
		var samples [2][]metrics
		for b := 1; b <= blocks; b++ {
			for i, k := range []int{0, 1, 1, 0} {
				if b%2 == 0 {
					k = 1 - k
				}
				dir := filepath.Join(os.Args[1], []string{"draws", "both"}[k], fmt.Sprintf("w%db%d-%d", w, b, i+1))
				m, ver, err := load(dir, w)
				if err != nil {
					log.Fatalf("%s: %v", dir, err)
				}
				if ver == "" || version != "" && version != ver {
					log.Fatalf("%s: toolchain mismatch", dir)
				}
				version = ver
				samples[k] = append(samples[k], m)
			}
		}
		for i, v := range []string{"draws", "both"} {
			fmt.Fprintf(&output, "%d %s %d", w, v, len(samples[i]))
			for _, x := range median(samples[i]) {
				fmt.Fprintf(&output, " %.3f", x)
			}
			fmt.Fprintln(&output)
		}
	}
	fmt.Print(output.String())
}
