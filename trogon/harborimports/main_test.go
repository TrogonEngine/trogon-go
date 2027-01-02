package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportsOnly(t *testing.T) {
	src := "package game\nimport (\n r \"" + sdk + "render\"\n _ \"" + sdk + "render/wgpu\"\n)\n// " + sdk + "core\nconst name = \"" + sdk + "render\"\n"
	got, err := rewrite("game.go", []byte(src))
	want := strings.Replace(src, sdk+"render", sdk+"graphics/render", 1)
	want = strings.Replace(want, sdk+"render/wgpu", sdk+"graphics/render/backend/wgpu", 1)
	if err != nil || string(got) != want {
		t.Fatalf("%v %s", err, got)
	}
	if data, err := rewrite("game.go", got); err != nil || data != nil {
		t.Fatal("rewrote current imports")
	}
}

func TestPackages(t *testing.T) {
	for from, to := range map[string]string{
		"core/contracts/gfx": "foundation/core/contracts/gfx", "physics/cloth": "simulation/physics/cloth",
		"render/environment": "graphics/render/lighting/environment", "render/dynamicgi/windfield": "graphics/render/lighting/dynamicgi/windfield",
		"render/surfaces": "graphics/render/scene/surfaces", "render/virtualtexture": "graphics/render/resources/virtualtexture",
		"render/window": "graphics/render/window", "render/unknown": "render/unknown", "coreutils": "coreutils",
	} {
		if got := moved(sdk + from); got != sdk+to {
			t.Errorf("%s became %s", from, got)
		}
	}
}

func TestNestedModule(t *testing.T) {
	src, out := t.TempDir(), t.TempDir()
	nested := filepath.Join(src, "studio")
	if err := os.Mkdir(nested, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"go.mod", "bad.go"} {
		if err := os.WriteFile(filepath.Join(nested, name), []byte("invalid"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := overlay(src, out); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "overlay.json")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}
