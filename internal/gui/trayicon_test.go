//go:build !nogui

package gui

import (
	"bytes"
	"embed"
	"image"
	"image/png"
	"io/fs"
	"strings"
	"testing"
)

// The menu bar's own glyphs are about 18pt in its 22pt: a bird drawn to the
// canvas's edges looked too big beside them (@SherlockYoYo), and its flap
// frames were cut off at the sides.
func TestTrayIconSize(t *testing.T) {
	files := map[string][]byte{"tray.png": trayIcon}
	for _, frames := range []embed.FS{trayFlap, trayLoop} {
		names, _ := fs.Glob(frames, "*/*.png")
		for _, n := range names {
			b, _ := frames.ReadFile(n)
			files[n] = b
		}
	}
	if len(files) < 1+29+12 {
		t.Fatalf("%d tray images, want the still bird, the flap's and the beat's", len(files))
	}
	for n, b := range files {
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		box := image.Rectangle{Min: img.Bounds().Max, Max: img.Bounds().Min}
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
				if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
					box = box.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		for y := 0; y < 44; y++ {
			for x := 0; x < 22; x++ {
				_, _, _, a := img.At(x, y).RGBA()
				_, _, _, mirrored := img.At(43-x, y).RGBA()
				if d := int(a)-int(mirrored); d < -8*257 || d > 8*257 {
					t.Errorf("%s: frame is not symmetric at %d,%d", n, x, y)
					break
				}
			}
		}
		if img.Bounds().Dx() != 44 || img.Bounds().Dy() != 44 || box.Empty() || box.Dx() > 36 || box.Dy() > 36 || box.Min.X < 2 || box.Max.X > 42 {
			t.Errorf("%s: glyph %v in %v, want at most 36px (18pt) and clear of the sides", n, box, img.Bounds())
		}
	}
}

func TestModelRouterBrandMarks(t *testing.T) {
	page, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	mark := "M3 8 L12 8 L22 19 L32 8 L41 8 L41 36 L31 36 L31 20 L22 30 L13 20 L13 36 L3 36 Z"
	html := string(page)
	if !strings.Contains(html, `class="model-mark" fill="url(#model-router-gradient)" d="`+mark+`"`) || strings.Contains(html, `<g class="bird"><use class="whole"`) {
		t.Fatal("the visible main-window and panel brand must be the M, not the bird")
	}
	favicon, err := assets.ReadFile("assets/icons/favicon.svg")
	if err != nil || !strings.Contains(string(favicon), mark) {
		t.Fatal("the favicon must use the same M")
	}
	loop, err := trayLoop.ReadFile("trayloop/loop-00.png")
	if err != nil || !bytes.Equal(trayIcon, loop) {
		t.Fatal("the first busy frame must exactly match the still M")
	}
}
