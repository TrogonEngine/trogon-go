// Command harborimports maps Harbor's SDK imports for a live development build.
// The game and its release workspace remain untouched.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const sdk = "github.com/trogonengine/trogon/"

func moved(path string) string {
	pkg, ok := strings.CutPrefix(path, sdk)
	if !ok {
		return path
	}
	first, rest, _ := strings.Cut(pkg, "/")
	switch first {
	case "core":
		return sdk + "foundation/" + pkg
	case "physics":
		return sdk + "simulation/" + pkg
	case "render":
		sub, _, _ := strings.Cut(rest, "/")
		var group string
		switch sub {
		case "", "window":
			return sdk + "graphics/" + pkg
		case "dynamicgi", "environment":
			group = "lighting"
		case "landform", "shapes", "surfaces":
			group = "scene"
		case "virtualtexture":
			group = "resources"
		case "wgpu", "null":
			group = "backend"
		default:
			return path
		}
		return sdk + "graphics/render/" + group + "/" + rest
	}
	return path
}

func rewrite(file string, src []byte) ([]byte, error) {
	set := token.NewFileSet()
	f, err := parser.ParseFile(set, file, src, parser.ImportsOnly)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	offset := 0
	for _, spec := range f.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, err
		}
		if to := moved(path); to != path {
			buf.Write(src[offset:set.PositionFor(spec.Path.Pos(), false).Offset])
			buf.WriteString(strconv.Quote(to))
			offset = set.PositionFor(spec.Path.End(), false).Offset
		}
	}
	if offset == 0 {
		return nil, nil
	}
	buf.Write(src[offset:])
	return buf.Bytes(), nil
}

func overlay(src, out string) error {
	files := make(map[string]string)
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != src && (strings.HasPrefix(d.Name(), ".") || d.Name() == "vendor") {
				return filepath.SkipDir
			}
			if path != src {
				if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
					return filepath.SkipDir
				} else if !os.IsNotExist(err) {
					return err
				}
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || !d.Type().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		updated, err := rewrite(path, data)
		if err != nil || updated == nil {
			return err
		}
		dst := filepath.Join(out, fmt.Sprintf("%d.go", len(files)))
		if err = os.WriteFile(dst, updated, 0600); err != nil {
			return err
		}
		files[path] = dst
		return nil
	})
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return nil
	}
	data, err := json.Marshal(struct{ Replace map[string]string }{files})
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "overlay.json"), data, 0600)
}

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: harborimports game-directory temporary-directory")
	}
	if err := overlay(os.Args[1], os.Args[2]); err != nil {
		log.Fatal(err)
	}
}
