package darwin

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"
)

// Each generated app/Composer icon must stay in sync with the approved series.
func TestModelRouterAppIcons(t *testing.T) {
	read := func(path string) []byte {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	source := func(size int) []byte {
		return read(filepath.Join("..", "icon", "model-router", fmt.Sprintf("icon-%d.png", size)))
	}
	for _, size := range []int{16, 32, 64, 128, 256, 512, 1024} {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(source(size)))
		if err != nil || cfg.Width != size || cfg.Height != size {
			t.Fatalf("%dpx app icon: %dx%d, %v", size, cfg.Width, cfg.Height, err)
		}
	}
	for _, item := range []struct {
		path string
		size int
	}{
		{"AppIcon.icon/Assets/magpie.png", 1024},
		{"../../internal/gui/icon-1024.png", 1024},
		{"../../internal/gui/icon-256.png", 256},
	} {
		if !bytes.Equal(read(item.path), source(item.size)) {
			t.Errorf("%s differs from the approved %dpx source", item.path, item.size)
		}
	}
	icns := read("magpie.icns")
	if len(icns) < 8 || string(icns[:4]) != "icns" {
		t.Fatal("magpie.icns is not an ICNS container")
	}
}
