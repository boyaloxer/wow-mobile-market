// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"image/color"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGlass(t *testing.T) {
	wave := func(x, y int, a, b color.NRGBA) color.NRGBA {
		k := .5 + .5*math.Sin(float64(x)/37)*math.Cos(float64(y)/53)
		m := func(p, q uint8) uint8 { return uint8(float64(p)*(1-k) + float64(q)*k) }
		return color.NRGBA{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B), 255}
	}
	for name, c := range map[string]struct {
		a, b        color.NRGBA
		light, grey bool
	}{
		"night": {a: color.NRGBA{10, 14, 40, 255}, b: color.NRGBA{40, 80, 190, 255}},
		"paper": {a: color.NRGBA{250, 244, 230, 255}, b: color.NRGBA{225, 190, 150, 255}, light: true},
		"stone": {a: color.NRGBA{40, 40, 40, 255}, b: color.NRGBA{120, 120, 120, 255}, grey: true},
		"loud":  {a: color.NRGBA{255, 0, 60, 255}, b: color.NRGBA{0, 255, 120, 255}},
	} {
		for _, s := range [][2]int{{500, 1100}, {1000, 400}} {
			img, err := readPng(drawn(s[0], s[1], func(x, y int) color.NRGBA { return wave(x, y, c.a, c.b) }))
			if err != nil {
				t.Fatal(err)
			}
			g := &glassLook{}
			glass, page := g.make(img)
			if (g.Ink.lum() < .5) != c.light {
				t.Errorf("%s: the words are %v", name, g.Ink)
			}
			if _, a, b := g.Acc.lab(); (math.Hypot(a, b) < .02) != c.grey {
				t.Errorf("%s: the main color is %v", name, g.Acc)
			}
			if contrast(g.On.lum(), g.Acc.lum()) < 4.4 {
				t.Errorf("%s: words on the main color can't be read", name)
			}
			g1, p1 := paneOf(glass).part(0, 0, 1, 1, 9000), paneOf(page).part(0, 0, 1, 1, 9000)
			if a, b := least(g1, g.Ink, 3), least(p1, g.Ink, 3); a < 4.3 || b < 5 {
				t.Errorf("%s: words can't be read, %.1f on glass and %.1f on a page", name, a, b)
			}
			if a := least(p1, g.Mark, 5); a < 4.2 {
				t.Errorf("%s: the main color can't be read on a page, %.1f", name, a)
			}
			for _, k := range []int{glass.Rect.Dx(), glass.Rect.Dy(), page.Rect.Dx(), page.Rect.Dy()} {
				if k&(k-1) != 0 {
					t.Errorf("%s: %d isn't a size the game takes", name, k)
				}
			}
		}
	}

	// a picture from before: its glass is made at the next start, under the same name
	a := newApp(t.TempDir(), "http://127.0.0.1:1")
	a.set.AddOns = filepath.Join(t.TempDir(), "AddOns")
	os.MkdirAll(a.set.AddOns, 0o755)
	p, err := a.art.add("wall", "Old", drawn(300, 600, func(x, y int) color.NRGBA { return color.NRGBA{20, 60, 120, 255} }))
	if err != nil {
		t.Fatal(err)
	}
	dir, f := filepath.Join(a.set.AddOns, artAddon), p.file()
	p.Glass = nil
	a.art.save()
	os.Remove(filepath.Join(dir, f+"g.tga"))
	g := newGallery(a, a.dir)
	g.check()
	data, _ := os.ReadFile(filepath.Join(dir, "Data.lua"))
	for _, n := range []string{"", "g", "p"} {
		if _, err := os.Stat(filepath.Join(dir, f+n+".tga")); err != nil {
			t.Fatal(err)
		}
	}
	if !strings.Contains(string(data), `glass="`+f+`g"`) || !strings.Contains(string(data), "look={ink={") || newGallery(a, a.dir).pics[0].Glass == nil {
		t.Fatal(string(data))
	}
	if g.remove(p.ID) != nil {
		t.Fatal("remove")
	}
	if l, _ := filepath.Glob(filepath.Join(dir, "*.tga")); len(l) != 0 {
		t.Fatal("left behind", l)
	}
}
