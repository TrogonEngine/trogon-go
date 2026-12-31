package main

import (
	"strings"
	"testing"
)

func TestCompare(t *testing.T) {
	base, err := parse(strings.NewReader("TEXT pkg.x(SB) /dir with spaces/file.go\n  file.go:1  0x10  90  NOPL 0(SP)\n  file.go:2 0x11 e8 CALL runtime.panicIndexU(SB)\nTEXT pkg.y(SB)\n  y.go:1 0x20 00 CALL runtime.growslice(SB)\n"))
	if err != nil {
		t.Fatal(err)
	}
	next, err := parse(strings.NewReader("TEXT pkg.x(SB)\n  x.go:1 0x10 abcd MOVD 8(RSP), R1\nTEXT pkg.z(SB)\n z.go:5 0x20 abcd BL runtime.panicBounds(SB)\n"))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := write(&out, base, next); err != nil {
		t.Fatal(err)
	}
	for _, row := range []string{"pkg.x,2,1,-1,1,0,1,0,0,0,1,1\n", "pkg.y,1,,,1,,0,,1,,0,\n", "pkg.z,,1,,,1,,1,,0,,0\n"} {
		if !strings.Contains(out.String(), row) {
			t.Errorf("missing %q in %q", row, out.String())
		}
	}
}

func TestInvalidListing(t *testing.T) {
	for _, input := range []string{"", "TEXT f(SB)", "TEXT (SB)\n", "TEXT f(SB)\nfile:2 0xINVALID ff CALL f(SB)", "TEXT f(SB)\nTEXT f(SB)\n", "x:2 0x11 ff RET"} {
		if _, err := parse(strings.NewReader(input)); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
}
