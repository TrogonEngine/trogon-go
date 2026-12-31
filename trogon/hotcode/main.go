// Command hotcode compares static instruction counts from two go tool
// objdump listings. An absent symbol can be inlined, dead or renamed.
package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

type counts struct {
	instructions, calls, bounds, growth, stack int
}

func parse(input io.Reader) (map[string]counts, error) {
	out := map[string]counts{}
	var name string
	s := bufio.NewScanner(input)
	for n := 1; s.Scan(); n++ {
		line := s.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		if rest, ok := strings.CutPrefix(line, "TEXT "); ok {
			symbol, _, ok := strings.Cut(rest, "(SB)")
			if !ok || symbol == "" {
				return nil, fmt.Errorf("line %d: invalid symbol", n)
			}
			if _, dup := out[symbol]; dup {
				return nil, fmt.Errorf("line %d: duplicate symbol %q", n, symbol)
			}
			name = symbol
			out[name] = counts{}
			continue
		}
		// Source paths may contain spaces, so locate the instruction by its PC.
		fields := strings.Fields(line)
		for len(fields) > 0 && !strings.HasPrefix(fields[0], "0x") {
			fields = fields[1:]
		}
		if name == "" || len(fields) < 3 {
			return nil, fmt.Errorf("line %d: expected go tool objdump output", n)
		}
		if _, err := strconv.ParseUint(fields[0][2:], 16, 64); err != nil {
			return nil, fmt.Errorf("line %d: invalid PC", n)
		}
		value := out[name]
		value.instructions++
		if strings.Contains(line, "(SP)") || strings.Contains(line, "(RSP)") {
			value.stack++
		}
		if fields[2] == "CALL" || fields[2] == "BL" || fields[2] == "BLR" {
			value.calls++
			if strings.Contains(line, "runtime.panicBounds") || strings.Contains(line, "runtime.panicIndex") || strings.Contains(line, "runtime.panicSlice") {
				value.bounds++
			}
			if strings.Contains(line, "runtime.growslice(") {
				value.growth++
			}
		}
		out[name] = value
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no TEXT symbols in listing")
	}
	for k, v := range out {
		if v.instructions == 0 {
			return nil, fmt.Errorf("empty listing for %q", k)
		}
	}
	return out, nil
}

func read(path string) (map[string]counts, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return parse(f)
}

func write(w io.Writer, a, b map[string]counts) error {
	keys := make([]string, 0, len(a)+len(b))
	for k := range a {
		keys = append(keys, k)
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	out := csv.NewWriter(w)
	if err := out.Write(strings.Fields("symbol base_instructions new_instructions delta base_calls new_calls base_bounds new_bounds base_growslice new_growslice base_stack_refs new_stack_refs")); err != nil {
		return err
	}
	for _, key := range keys {
		x, hasX := a[key]
		y, hasY := b[key]
		row := []string{key}
		add := func(v int, valid bool) {
			if valid {
				row = append(row, strconv.Itoa(v))
			} else {
				row = append(row, "")
			}
		}
		add(x.instructions, hasX)
		add(y.instructions, hasY)
		add(y.instructions-x.instructions, hasX && hasY)
		for _, pair := range [][2]int{{x.calls, y.calls}, {x.bounds, y.bounds}, {x.growth, y.growth}, {x.stack, y.stack}} {
			add(pair[0], hasX)
			add(pair[1], hasY)
		}
		if err := out.Write(row); err != nil {
			return err
		}
	}
	out.Flush()
	return out.Error()
}

func main() {
	log.SetFlags(0)
	if len(os.Args) != 3 {
		log.Fatal("usage: hotcode BASE.asm NEW.asm")
	}
	a, err := read(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	b, err := read(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}
	if err := write(os.Stdout, a, b); err != nil {
		log.Fatal(err)
	}
}
