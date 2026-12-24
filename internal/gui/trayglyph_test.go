//go:build !nogui

package gui

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"slices"
	"testing"

	"github.com/godbus/dbus/v5"
)

// ylorn on Discord: a Linux bar's tray icon was the app's icon, a bird on
// an opaque white tile, which a bar tinting its icons by their alpha
// turned into a solid block. It is the bird's silhouette alone, in one
// colour on transparency, light unless the desktop prefers light; the Mac
// keeps its template and Windows the app's icon.
func TestTrayIconPerOS(t *testing.T) {
	for _, c := range []struct {
		light bool
		want  color.NRGBA
	}{{false, trayGlyphLight}, {true, trayGlyphDark}} {
		icon, template := trayIconFor("linux", c.light)
		if template {
			t.Errorf("linux: a template icon, which no Linux bar tints")
		}
		img, err := png.Decode(bytes.NewReader(icon))
		if err != nil {
			t.Fatal(err)
		}
		big, _ := trayLinux.ReadFile("traylinux/bird-64.png")
		glyph, _ := png.Decode(bytes.NewReader(big))
		if glyph == nil || img.Bounds() != glyph.Bounds() {
			t.Fatalf("linux: %v, want the largest Linux bird's", img.Bounds())
		}
		b := img.Bounds()
		shown := 0
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				p := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
				g := color.NRGBAModel.Convert(glyph.At(x, y)).(color.NRGBA)
				if p.A != g.A {
					t.Fatalf("linux light=%v: alpha %d at %d,%d, want the bird's %d (a tile or another shape)", c.light, p.A, x, y, g.A)
				}
				if p.A > 0 {
					shown++
					if p.R != c.want.R || p.G != c.want.G || p.B != c.want.B {
						t.Fatalf("linux light=%v: %v at %d,%d, want every pixel %v", c.light, p, x, y, c.want)
					}
				}
			}
		}
		if shown == 0 || shown == b.Dx()*b.Dy() {
			t.Fatalf("linux: %d of %d pixels shown, want the silhouette on transparency", shown, b.Dx()*b.Dy())
		}
	}
	if icon, template := trayIconFor("darwin", false); !template || !bytes.Equal(icon, trayIcon) {
		t.Errorf("darwin: want the template bird")
	}
	if icon, template := trayIconFor("windows", false); template || !bytes.Equal(icon, winTrayIcon) {
		t.Errorf("windows: want the Windows tile")
	}
	if img, _ := png.Decode(bytes.NewReader(trayGlyph(trayGlyphLight))); img == nil || img.ColorModel() != color.NRGBAModel {
		t.Errorf("trayGlyph: want an NRGBA png, got %T", img)
	}
}

// Every native M mark stays symmetric, readable and transparent outside
// the silhouette, including the smallest Linux pixmap.
func TestTrayModelMarkLegible(t *testing.T) {
	birds := linuxTrayBirds(trayGlyphLight)
	var sizes []int
	imgs := map[string]image.Image{}
	for _, b := range birds {
		n := b.Bounds().Dx()
		sizes = append(sizes, n)
		imgs[fmt.Sprintf("linux %dpx", n)] = b
	}
	for _, want := range []int{16, 22, 24, 32, 44, 48} {
		if !slices.Contains(sizes, want) {
			t.Errorf("Linux tray sizes %v: missing %dpx", sizes, want)
		}
	}
	if !slices.IsSorted(sizes) {
		t.Error("Linux tray sizes are not sorted")
	}
	mac, err := png.Decode(bytes.NewReader(trayIcon))
	if err != nil {
		t.Fatal(err)
	}
	imgs["tray.png"] = mac
	for name, img := range imgs {
		b := img.Bounds()
		n := b.Dx()
		alpha := func(x, y int) int {
			return int(color.NRGBAModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.NRGBA).A)
		}
		for y := 0; y < n; y++ {
			for x := 0; x < n/2; x++ {
				d := alpha(x, y) - alpha(n-1-x, y)
				if d < -8 || d > 8 {
					t.Fatalf("%s is not symmetric at %d,%d", name, x, y)
				}
			}
		}
		if alpha(n/2, n/4) > 16 || alpha(n/2, 3*n/4) > 16 || alpha(n/2, n/2) < 200 {
			t.Errorf("%s: M must have open top and bottom valleys and a solid center", name)
		}
	}
}

// The portal's color-scheme: 1 prefers dark, 2 light, 0 neither; Read
// wraps it in a second variant, ReadOne and SettingChanged don't.
func TestPortalLight(t *testing.T) {
	for _, c := range []struct {
		v    dbus.Variant
		want bool
	}{
		{dbus.MakeVariant(uint32(2)), true},
		{dbus.MakeVariant(dbus.MakeVariant(uint32(2))), true},
		{dbus.MakeVariant(uint32(1)), false},
		{dbus.MakeVariant(dbus.MakeVariant(uint32(0))), false},
		{dbus.MakeVariant("light"), false},
	} {
		if got := portalLight(c.v); got != c.want {
			t.Errorf("portalLight(%v) = %v, want %v", c.v, got, c.want)
		}
	}
}
