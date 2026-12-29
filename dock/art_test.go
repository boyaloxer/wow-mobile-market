// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func drawn(w, h int, at func(x, y int) color.NRGBA) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, at(x, y))
		}
	}
	var b bytes.Buffer
	png.Encode(&b, img)
	return b.Bytes()
}

func pixel(t *testing.T, tga string, fx, fy float64) color.NRGBA {
	b, err := os.ReadFile(tga)
	if err != nil {
		t.Fatal(err)
	}
	p, err := tgaToPng(b)
	if err != nil {
		t.Fatal(err)
	}
	img, _ := readPng(p)
	return img.NRGBAAt(int(fx*float64(img.Rect.Dx())), int(fy*float64(img.Rect.Dy())))
}

func TestArt(t *testing.T) {
	a := newApp(t.TempDir(), "http://127.0.0.1:1")
	a.set.AddOns = filepath.Join(t.TempDir(), "AddOns")
	os.MkdirAll(a.set.AddOns, 0o755)
	g, dir := a.art, filepath.Join(a.set.AddOns, artAddon)
	red, white, none := color.NRGBA{200, 30, 30, 255}, color.NRGBA{255, 255, 255, 255}, color.NRGBA{}

	// a frame with a hole whose corners are 30 round, and 40 of nothing around it
	hole := box{140, 160, 460, 860}
	p, err := g.add("frame", `Red "one"|`, drawn(600, 1000, func(x, y int) color.NRGBA {
		if x < 40 || y < 40 || x >= 560 || y >= 960 || inRound(x, y, hole, 30) > .5 {
			return none
		}
		return red
	}))
	if err != nil {
		t.Fatal(err)
	}
	if !p.Found || p.Hole != hole || p.Round < 24 || p.Round > 36 {
		t.Fatalf("the hole: %+v", p)
	}
	if p.Out.W != 520 || p.Out.H != 920 || p.Out.Screen != (box{100, 120, 420, 820}) {
		t.Fatalf("without the nothing around it: %+v", p.Out)
	}
	f := filepath.Join(dir, p.file())
	if c := pixel(t, f+".tga", .5, .5); c.A != 0 {
		t.Fatal("the hole is closed", c)
	}
	if c := pixel(t, f+".tga", .05, .5); c.A != 255 || c.R < 195 {
		t.Fatal("the frame is gone", c)
	}
	if pixel(t, f+"m.tga", .5, .5).A != 255 || pixel(t, f+"m.tga", 0, 0).A != 0 {
		t.Fatal("the screen's shape")
	}
	data, _ := os.ReadFile(filepath.Join(dir, "Data.lua"))
	if !strings.Contains(string(data), `name="Red one"`) || !strings.Contains(string(data), "screen={100,120,420,820}") {
		t.Fatal(string(data))
	}

	// no hole, on white: the player draws the screen, and the white goes
	q, err := g.add("frame", "", drawn(400, 400, func(x, y int) color.NRGBA {
		if x < 50 || y < 50 || x >= 350 || y >= 350 {
			return white
		}
		return red
	}))
	if err != nil || q.Found || !q.Clear {
		t.Fatalf("%v %+v", err, q)
	}
	s, round := box{100, 100, 300, 250}, 10
	was := q.file()
	if err := g.change(artChange{ID: q.ID, Screen: &s, Round: &round}); err != nil {
		t.Fatal(err)
	}
	if q.Out.W != 300 || q.Out.H != 300 || q.Out.Screen != (box{50, 50, 250, 200}) || !q.Hand {
		t.Fatalf("%+v", q)
	}
	f = filepath.Join(dir, q.file())
	if pixel(t, f+".tga", .5, .4).A != 0 || pixel(t, f+".tga", .5, .9).A != 255 {
		t.Fatal("the drawn screen isn't open")
	}
	if _, err := os.Stat(filepath.Join(dir, was+".tga")); err == nil {
		t.Fatal("the older file is still there")
	}

	// inside a hole that is larger: closed around the drawn screen
	s = box{200, 300, 400, 700}
	if err := g.change(artChange{ID: p.ID, Screen: &s}); err != nil {
		t.Fatal(err)
	}
	f = filepath.Join(dir, p.file())
	if pixel(t, f+".tga", .5, .5).A != 0 || pixel(t, f+".tga", (150.-40)/520, .5).A != 255 {
		t.Fatal("not closed around it")
	}
	if err := g.change(artChange{ID: p.ID, Auto: true}); err != nil || p.Hand || p.Screen != hole {
		t.Fatal("the hole again", err, p)
	}

	w, err := g.add("wall", "Sky", drawn(900, 300, func(x, y int) color.NRGBA { return color.NRGBA{0, uint8(x / 4), 200, 255} }))
	if err != nil {
		t.Fatal(err)
	}
	if c := pixel(t, filepath.Join(dir, w.file()+".tga"), .5, .5); c.B != 200 || c.G < 108 || c.G > 116 {
		t.Fatal(c)
	}
	for _, bad := range [][]byte{nil, []byte("no picture"), drawn(4, 4, func(x, y int) color.NRGBA { return red })} {
		if _, err := g.add("wall", "x", bad); err == nil {
			t.Fatal("took something that is no picture")
		}
	}
	// the game's folder was emptied: made again. A file that isn't ours is left alone.
	os.RemoveAll(dir)
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "mine.tga"), []byte("x"), 0o644)
	g.check()
	if pixel(t, filepath.Join(dir, w.file()+".tga"), .5, .5).B != 200 {
		t.Fatal("not made again")
	}
	if _, err := os.Stat(filepath.Join(dir, "mine.tga")); err != nil {
		t.Fatal("deleted somebody else's file")
	}
	if g2 := newGallery(a, a.dir); len(g2.pics) != 3 || g2.pics[0].Hole != hole {
		t.Fatal("forgot them")
	}
	if g.remove(w.ID) != nil || g.remove(w.ID) == nil || len(g.pics) != 2 {
		t.Fatal("remove")
	}
	a.set.AddOns = "/nowhere/AddOns"
	if _, err := g.add("wall", "later", drawn(20, 20, func(x, y int) color.NRGBA { return red })); err == nil || g.bad == "" || len(g.pics) != 3 {
		t.Fatal("without the game's folder it is kept, and says so", err)
	}
}

func TestFonts(t *testing.T) {
	at := os.Getenv("FONTS") // a folder with .ttf files; the phone's own by default
	if at == "" {
		at = "../../wow-mobile/Media/fonts"
	}
	regular, err := os.ReadFile(filepath.Join(at, "Inter-Regular.ttf"))
	if err != nil {
		t.Skip("no fonts here")
	}
	bold, _ := os.ReadFile(filepath.Join(at, "Inter-Bold.ttf"))
	a := newApp(t.TempDir(), "http://127.0.0.1:1")
	a.set.AddOns = filepath.Join(t.TempDir(), "AddOns")
	os.MkdirAll(a.set.AddOns, 0o755)
	g, dir := a.art, filepath.Join(a.set.AddOns, artAddon)
	p, err := g.add("font", "file name", regular)
	if err != nil || p.Name != "Inter" || p.Scale < .998 || p.Scale > 1.002 {
		t.Fatalf("Inter must fit itself: %v %+v", err, p)
	}
	if q, err := g.add("font", "", bold); err != nil || q != p || len(p.Weights) != 2 || len(g.pics) != 1 || p.Scale < .998 {
		t.Fatalf("the bold one belongs to it: %v %+v", err, q)
	}
	made, err := os.ReadFile(filepath.Join(dir, p.file()+"-bold.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	if f, err := readFont(made); err != nil || f.slot != "bold" || f.fit < .998 || f.fit > 1.002 {
		t.Fatal("what comes out can't be read", err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "Data.lua"))
	if !strings.Contains(string(data), "fonts={\n{id=") || !strings.Contains(string(data), ",bold=") {
		t.Fatal(string(data))
	}
	if files, _ := os.ReadDir(dir); len(files) != 4 {
		t.Fatal("older files left behind", files)
	}
	for _, bad := range [][]byte{nil, []byte("OTTO00000000000000"), regular[:200], regular[:len(regular)/2], append([]byte{0, 1, 0, 0, 0xff, 0xff}, make([]byte, 90)...)} {
		if _, err := g.add("font", "x", bad); err == nil {
			t.Fatal("took a broken font")
		}
	}
	for i := 0; i < 4000; i++ { // broken in some place: an error or a font, never a crash
		b, reach := append([]byte{}, regular...), len(regular)
		if i%2 == 0 { // the list of tables
			reach = 400
		}
		for k := 0; k < 1+i%4; k++ {
			b[(i*7919+k*104729)%reach] ^= byte(i*31 + k*17 + 1)
		}
		if f, err := readFont(b); err == nil {
			f.level(1.1)
		}
	}
	if g.remove(p.ID) != nil {
		t.Fatal("remove")
	}
	if files, _ := os.ReadDir(g.dir); len(files) != 1 {
		t.Fatal("originals left behind", files)
	}
}
