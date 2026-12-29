// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

// Custom Art: the player's own pictures, made into what the game can show. The page hands them over as PNG; the originals are kept
// beside the settings, so everything can be changed again. The game gets TGA files in an addon of their own (WoWMobile_ArtData).

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	artAddon = "WoWMobile_ArtData"
	artSide  = 2048 // the largest picture that is taken; the page makes larger ones smaller
	artMost  = 60
)

type box [4]int // left, top, right, bottom

func (b box) w() int { return b[2] - b[0] }
func (b box) h() int { return b[3] - b[1] }

type picture struct {
	ID, Name, Kind string // Kind: wall, frame or font
	W, H           int    // of the original
	Found          bool   // a frame: it has a hole of its own
	Hole           box    // where that is
	Hand           bool   // the player drew the screen's place
	Screen         box
	Round          int                // how round its corners are
	Clear          bool               // take the plain background around it away
	Version        int                // counts up when what the game gets changes: a new file name, so nothing old is shown
	Family         string             // a font: what it calls itself,
	Weights        map[string]float64 // its files, and how large each may be drawn,
	Scale          float64            // the least of these
	Cyrillic       bool
	Glass          *glassLook `json:",omitempty"` // a background: the colors that go with it (glass.go)
	Out            struct {
		W, H   int
		Screen box
		Corner int
		Mask   bool
	}
}

type gallery struct {
	sync.Mutex
	a    *app
	dir  string
	pics []*picture
	bad  string
	made int64 // when the game was last given something new
}

func newGallery(a *app, dir string) *gallery {
	g := &gallery{a: a, dir: filepath.Join(dir, "art")}
	if b, err := os.ReadFile(filepath.Join(g.dir, "art.json")); err == nil {
		json.Unmarshal(b, &g.pics)
	}
	return g
}
func (g *gallery) say(kind, f string, v ...any) { g.a.j.add("art", kind, f, v...) }
func (g *gallery) save() {
	b, _ := json.MarshalIndent(g.pics, "", " ")
	writeFile(filepath.Join(g.dir, "art.json"), b)
}
func (g *gallery) find(id string) *picture {
	for _, p := range g.pics {
		if p.ID == id {
			return p
		}
	}
	return nil
}
func (g *gallery) original(p *picture) string { return filepath.Join(g.dir, p.ID+".png") }

func (g *gallery) load(p *picture) (*image.NRGBA, error) {
	b, err := os.ReadFile(g.original(p))
	if err != nil {
		return nil, err
	}
	return readPng(b)
}
func readPng(b []byte) (*image.NRGBA, error) {
	c, err := png.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return nil, errors.New("that isn't a picture I can read")
	}
	if c.Width < 16 || c.Height < 16 || c.Width > artSide || c.Height > artSide {
		return nil, fmt.Errorf("the picture is %d by %d; it can be 16 to %d", c.Width, c.Height, artSide)
	}
	in, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, errors.New("that isn't a picture I can read")
	}
	out := image.NewNRGBA(image.Rect(0, 0, c.Width, c.Height))
	draw.Draw(out, out.Bounds(), in, in.Bounds().Min, draw.Src)
	return out, nil
}

func (g *gallery) add(kind, name string, b []byte) (*picture, error) {
	if kind == "font" {
		return g.addFont(name, b)
	}
	if kind != "wall" && kind != "frame" {
		return nil, errors.New("neither a background nor a frame")
	}
	img, err := readPng(b)
	if err != nil {
		return nil, err
	}
	g.Lock()
	defer g.Unlock()
	p, err := g.fresh(kind, name)
	if err != nil {
		return nil, err
	}
	p.W, p.H = img.Rect.Dx(), img.Rect.Dy()
	if kind == "frame" {
		p.look(img)
	}
	if err := os.MkdirAll(g.dir, 0o755); err != nil {
		return nil, err
	}
	if err := writeFile(g.original(p), b); err != nil {
		return nil, err
	}
	g.pics = append(g.pics, p)
	g.say("ok", "Added %s, %d by %d.", p.Name, p.W, p.H)
	if kind == "frame" {
		if p.Found {
			g.say("info", "%s has a hole for the screen, at %d, %d, %d wide and %d high.", p.Name, p.Hole[0], p.Hole[1], p.Hole.w(), p.Hole.h())
		} else {
			g.say("info", "%s has no hole, so the screen's place has to be drawn.", p.Name)
		}
	}
	return p, g.give(p)
}
func (g *gallery) fresh(kind, name string) (*picture, error) {
	if len(g.pics) >= artMost {
		return nil, fmt.Errorf("there are %d already; remove one first", artMost)
	}
	k := make([]byte, 4)
	rand.Read(k)
	return &picture{ID: hex.EncodeToString(k), Name: cleanName(name), Kind: kind}, nil
}
func cleanName(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < 32 || r == '|' {
			return -1
		}
		return r
	}, s)
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > 30 {
		s = strings.TrimSpace(string(r[:30]))
	}
	if s == "" {
		s = "My picture"
	}
	return s
}

// what the page can change
type artChange struct {
	ID, Name string
	Screen   *box
	Round    *int
	Clear    *bool
	Auto     bool // the hole again, instead of what was drawn
}

func (g *gallery) change(c artChange) error {
	g.Lock()
	defer g.Unlock()
	p := g.find(c.ID)
	if p == nil {
		return errors.New("that picture is gone")
	}
	was, _ := json.Marshal(p)
	if c.Name != "" {
		p.Name = cleanName(c.Name)
	}
	if p.Kind == "frame" {
		if c.Clear != nil {
			p.Clear = *c.Clear
		}
		if c.Round != nil {
			p.Round = max(0, min(*c.Round, artSide/2))
		}
		if c.Screen != nil {
			s := *c.Screen
			s = box{max(0, s[0]), max(0, s[1]), min(p.W, s[2]), min(p.H, s[3])}
			if s.w() < 16 || s.h() < 16 {
				return errors.New("the screen is too small")
			}
			p.Hand = p.Hand || !p.Found || s != p.Hole
			p.Screen = s
		}
		if c.Auto && p.Found {
			p.Hand, p.Screen = false, p.Hole
		}
	}
	if now, _ := json.Marshal(p); bytes.Equal(was, now) {
		return nil
	}
	return g.give(p)
}
func (g *gallery) remove(id string) error {
	g.Lock()
	defer g.Unlock()
	for i, p := range g.pics {
		if p.ID == id {
			g.pics = append(g.pics[:i], g.pics[i+1:]...)
			os.Remove(g.original(p))
			for s := range p.Weights {
				os.Remove(g.fontFile(p, s))
			}
			g.say("info", "Removed %s.", p.Name)
			g.save()
			return g.export()
		}
	}
	return errors.New("that picture is gone")
}

// ---- a frame: where is the screen?

func at(img *image.NRGBA, x, y int) []byte { i := img.PixOffset(x, y); return img.Pix[i : i+4 : i+4] }

const seen = 128 // from this alpha on something is there

// looks for the hole: the largest see-through part that doesn't reach the picture's edge
func (p *picture) look(img *image.NRGBA) {
	p.Found, p.Hole, p.Round = false, box{}, 0
	mark, b, n := hole(img)
	if mark != nil && n > p.W*p.H/50 && b.w() >= 16 && b.h() >= 16 {
		p.Found, p.Hole = true, b
		p.Round = roundness(p.W, mark, b)
		p.Screen = b
		return
	}
	// a first guess for the player to drag
	p.Screen = box{p.W / 5, p.H / 6, p.W * 4 / 5, p.H * 5 / 6}
	p.Round = p.W / 40
	p.Clear = plain(img) != nil
}

// -> which pixels are in it, the box around it and how many they are
func hole(img *image.NRGBA) ([]bool, box, int) {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	been := make([]bool, w*h)
	var best []int32
	for start := 0; start < w*h; start++ {
		if been[start] || img.Pix[start*4+3] >= seen {
			continue
		}
		list, edge := []int32{int32(start)}, false
		been[start] = true
		for i := 0; i < len(list); i++ {
			q := int(list[i])
			x, y := q%w, q/w
			if x == 0 || y == 0 || x == w-1 || y == h-1 {
				edge = true
			}
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				nx, ny := x+d[0], y+d[1]
				if nx < 0 || ny < 0 || nx >= w || ny >= h {
					continue
				}
				if k := ny*w + nx; !been[k] && img.Pix[k*4+3] < seen {
					been[k] = true
					list = append(list, int32(k))
				}
			}
		}
		if !edge && len(list) > len(best) {
			best = list
		}
	}
	if best == nil {
		return nil, box{}, 0
	}
	in, b := make([]bool, w*h), box{w, h, 0, 0}
	for _, q := range best {
		x, y := int(q)%w, int(q)/w
		in[q] = true
		b = box{min(b[0], x), min(b[1], y), max(b[2], x+1), max(b[3], y+1)}
	}
	return in, b, len(best)
}

// how round the corners are: from how far in, on the diagonal, the hole begins. The least round of the four.
func roundness(w int, in []bool, b box) int {
	least := math.Inf(1)
	for _, c := range [4][4]int{{b[0], b[1], 1, 1}, {b[2] - 1, b[1], -1, 1}, {b[0], b[3] - 1, 1, -1}, {b[2] - 1, b[3] - 1, -1, -1}} {
		d := 0
		for d < min(b.w(), b.h())/2 && !in[(c[1]+c[3]*d)*w+c[0]+c[2]*d] {
			d++
		}
		least = min(least, float64(d)/(1-math.Sqrt2/2))
	}
	return int(min(least, float64(min(b.w(), b.h()))/2))
}

// the color of a plain background, when the picture has one: all four corners nearly the same, and nothing see-through there
func plain(img *image.NRGBA) []byte {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	c := at(img, 0, 0)
	for _, q := range [][]byte{c, at(img, w-1, 0), at(img, 0, h-1), at(img, w-1, h-1)} {
		if q[3] < 250 || far(q, c) > 24 {
			return nil
		}
	}
	return append([]byte{}, c...)
}
func far(a, b []byte) int {
	d := 0
	for i := 0; i < 3; i++ {
		d = max(d, int(a[i])-int(b[i]), int(b[i])-int(a[i]))
	}
	return d
}

// takes away what looks like that color, from the edges inwards; softly where the picture itself begins
func clearAround(img *image.NRGBA, c []byte) {
	const same, near = 30, 70
	w, h := img.Rect.Dx(), img.Rect.Dy()
	been, list := make([]bool, w*h), []int32{}
	push := func(x, y int) {
		if k := y*w + x; !been[k] {
			been[k] = true
			d := far(img.Pix[k*4:k*4+3], c)
			if d < same {
				img.Pix[k*4+3] = 0
				list = append(list, int32(k))
			} else if d < near {
				img.Pix[k*4+3] = uint8(255 * (d - same) / (near - same))
			}
		}
	}
	for x := 0; x < w; x++ {
		push(x, 0)
		push(x, h-1)
	}
	for y := 0; y < h; y++ {
		push(0, y)
		push(w-1, y)
	}
	for i := 0; i < len(list); i++ {
		x, y := int(list[i])%w, int(list[i])/w
		if x > 0 {
			push(x-1, y)
		}
		if x < w-1 {
			push(x+1, y)
		}
		if y > 0 {
			push(x, y-1)
		}
		if y < h-1 {
			push(x, y+1)
		}
	}
}

// 0 to 1: how much of this pixel lies in the box with round corners
func inRound(x, y int, b box, r float64) float64 {
	px, py := float64(x)+.5, float64(y)+.5
	l, t, rt, bt := float64(b[0]), float64(b[1]), float64(b[2]), float64(b[3])
	r = min(r, (rt-l)/2, (bt-t)/2)
	qx, qy := math.Abs(px-(l+rt)/2)-(rt-l)/2+r, math.Abs(py-(t+bt)/2)-(bt-t)/2+r
	d := math.Hypot(max(qx, 0), max(qy, 0)) + min(max(qx, qy), 0) - r
	return max(0, min(1, .5-d))
}

// the frame as the game gets it: the picture and the shape of its screen. Fills in p.Out.
func (p *picture) frame(img *image.NRGBA) (*image.NRGBA, *image.Alpha) {
	w, h, s := p.W, p.H, p.Screen
	var in []bool
	if p.Found {
		in, _, _ = hole(img)
	}
	if c := plain(img); p.Clear && c != nil {
		clearAround(img, c)
	}
	corner := p.Round
	if p.Hand { // cut out what was drawn. A hole that is larger is closed around it, dark like the glass of a phone
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				q := at(img, x, y)
				if in != nil && in[y*w+x] || q[3] < 255 && in != nil && x > p.Hole[0]-3 && x < p.Hole[2]+3 && y > p.Hole[1]-3 && y < p.Hole[3]+3 && near(in, w, h, x, y) {
					a := int(q[3])
					q[0], q[1], q[2], q[3] = uint8((int(q[0])*a+9*(255-a))/255), uint8((int(q[1])*a+10*(255-a))/255), uint8((int(q[2])*a+13*(255-a))/255), 255
				}
				if x >= s[0]-1 && x <= s[2] && y >= s[1]-1 && y <= s[3] {
					q[3] = uint8(float64(q[3]) * (1 - inRound(x, y, s, float64(corner))))
				}
			}
		}
		in = nil
	}
	// the screen's shape, a little larger than the hole, so that its edge lies under the frame
	grow := max(2, s.w()/90)
	shape := image.NewAlpha(image.Rect(0, 0, s.w(), s.h()))
	if in != nil {
		copyIn := make([]bool, w*h)
		copy(copyIn, in)
		spread(copyIn, w, h, grow)
		for y := 0; y < s.h(); y++ {
			for x := 0; x < s.w(); x++ {
				if copyIn[(y+s[1])*w+x+s[0]] {
					shape.Pix[y*shape.Stride+x] = 255
				}
			}
		}
	} else {
		big := box{-grow, -grow, s.w() + grow, s.h() + grow}
		for y := 0; y < s.h(); y++ {
			for x := 0; x < s.w(); x++ {
				shape.Pix[y*shape.Stride+x] = uint8(255 * inRound(x, y, big, float64(corner+grow)))
			}
		}
	}
	// nothing around it: the frame is as large as what can be seen of it
	c := s
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if at(img, x, y)[3] > 8 {
				c = box{min(c[0], x), min(c[1], y), max(c[2], x+1), max(c[3], y+1)}
			}
		}
	}
	cut := image.NewNRGBA(image.Rect(0, 0, c.w(), c.h()))
	draw.Draw(cut, cut.Rect, img, image.Pt(c[0], c[1]), draw.Src)
	p.Out.W, p.Out.H, p.Out.Corner, p.Out.Mask = c.w(), c.h(), corner, true
	p.Out.Screen = box{s[0] - c[0], s[1] - c[1], s[2] - c[0], s[3] - c[1]}
	return cut, shape
}
func near(in []bool, w, h, x, y int) bool {
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			if nx, ny := x+dx, y+dy; nx >= 0 && ny >= 0 && nx < w && ny < h && in[ny*w+nx] {
				return true
			}
		}
	}
	return false
}

// makes a shape n pixels larger on every side
func spread(in []bool, w, h, n int) {
	line := func(from, step, count int) {
		left := make([]int, count)
		d := n + 1
		for i := 0; i < count; i++ {
			if d++; in[from+i*step] {
				d = 0
			}
			left[i] = d
		}
		d = n + 1
		for i := count - 1; i >= 0; i-- {
			if d++; in[from+i*step] {
				d = 0
			}
			left[i] = min(left[i], d)
		}
		for i := 0; i < count; i++ {
			in[from+i*step] = left[i] <= n
		}
	}
	for y := 0; y < h; y++ {
		line(y*w, 1, w)
	}
	for x := 0; x < w; x++ {
		line(x, w, h)
	}
}

// ---- to another size: every new pixel is the mean of what it covers, or lies between two old ones. Colors count by how much is there.
func resize(img *image.NRGBA, w, h int) *image.NRGBA {
	sw, sh := img.Rect.Dx(), img.Rect.Dy()
	type part struct {
		from   int
		weight []float32
	}
	plan := func(from, to int) []part {
		out, k := make([]part, to), float64(from)/float64(to)
		r := max(1, k)
		for i := range out {
			c := (float64(i)+.5)*k - .5
			a, b := max(0, int(math.Ceil(c-r))), min(from-1, int(math.Floor(c+r)))
			var sum float64
			ws := make([]float32, 0, b-a+1)
			for j := a; j <= b; j++ {
				v := max(0, 1-math.Abs(float64(j)-c)/r)
				ws, sum = append(ws, float32(v)), sum+v
			}
			for j := range ws {
				ws[j] /= float32(sum)
			}
			out[i] = part{a, ws}
		}
		return out
	}
	xs, ys := plan(sw, w), plan(sh, h)
	mid := make([]float32, w*sh*4)
	for y := 0; y < sh; y++ {
		for x, p := range xs {
			var v [4]float32
			for i, k := range p.weight {
				q := at(img, p.from+i, y)
				a := float32(q[3]) * k
				v[0], v[1], v[2], v[3] = v[0]+float32(q[0])*a, v[1]+float32(q[1])*a, v[2]+float32(q[2])*a, v[3]+a
			}
			copy(mid[(y*w+x)*4:], v[:])
		}
	}
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y, p := range ys {
		for x := 0; x < w; x++ {
			var v [4]float32
			for i, k := range p.weight {
				m := mid[((p.from+i)*w+x)*4:]
				for c := range v {
					v[c] += m[c] * k
				}
			}
			if v[3] > .2 {
				q := at(out, x, y)
				q[0], q[1], q[2], q[3] = uint8(min(255, v[0]/v[3]+.5)), uint8(min(255, v[1]/v[3]+.5)), uint8(min(255, v[2]/v[3]+.5)), uint8(min(255, v[3]+.5))
			}
		}
	}
	return out
}

// the game mixes neighbors without asking whether they can be seen: give the hidden ones beside an edge its color
func bleed(img *image.NRGBA) {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	for n := 0; n < 3; n++ {
		old := append([]byte{}, img.Pix...)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				i := (y*w + x) * 4
				if old[i+3] != 0 || old[i]|old[i+1]|old[i+2] != 0 {
					continue
				}
				var r, g, b, c int
				for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					nx, ny := x+d[0], y+d[1]
					if nx < 0 || ny < 0 || nx >= w || ny >= h {
						continue
					}
					if j := (ny*w + nx) * 4; old[j+3] != 0 || old[j]|old[j+1]|old[j+2] != 0 {
						r, g, b, c = r+int(old[j]), g+int(old[j+1]), b+int(old[j+2]), c+1
					}
				}
				if c > 0 {
					img.Pix[i], img.Pix[i+1], img.Pix[i+2] = uint8(r/c), uint8(g/c), uint8(b/c)
				}
			}
		}
	}
}

func toTga(img *image.NRGBA) []byte {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	out := make([]byte, 18, 18+w*h*4)
	out[2], out[12], out[13], out[14], out[15], out[16], out[17] = 2, byte(w), byte(w>>8), byte(h), byte(h>>8), 32, 0x28 // from the top left
	for i := 0; i < len(img.Pix); i += 4 {
		out = append(out, img.Pix[i+2], img.Pix[i+1], img.Pix[i], img.Pix[i+3])
	}
	return out
}

// the game wants sides of 256, 512, 1024...
func side(n int) int {
	for _, k := range []int{256, 512} {
		if n <= k*5/4 {
			return k
		}
	}
	return 1024
}

// ---- into the game's folder

func (p *picture) first() string { // one of its files in the game's folder
	if p.Kind == "font" {
		_, s := p.weights()
		return p.file() + "-" + s + ".ttf"
	}
	return p.file() + ".tga"
}
func (p *picture) file() string { return fmt.Sprintf("%s-%d", p.ID, p.Version) }

// is all of it in the game's folder?
func (g *gallery) there(p *picture, dir string) bool {
	files := []string{p.first()}
	if p.Kind == "wall" {
		if p.Glass == nil || p.Glass.Made != glassMade {
			return false
		}
		files = append(files, p.file()+"g.tga", p.file()+"p.tga")
	}
	for _, f := range files {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			return false
		}
	}
	return true
}

// makes the files of one picture and the list anew
func (g *gallery) give(p *picture) error {
	p.Version++
	err := g.make(p)
	g.save()
	if err == nil {
		err = g.export()
	}
	return err
}
func (g *gallery) make(p *picture) error {
	dir, err := g.folder()
	if err != nil {
		return g.failed(err)
	}
	if p.Kind == "font" {
		return g.failed(g.makeFont(p, dir))
	}
	img, err := g.load(p)
	if err != nil {
		return g.failed(err)
	}
	if p.Kind == "wall" {
		back := image.NewNRGBA(img.Rect)
		draw.Draw(back, back.Rect, image.NewUniform(color.NRGBA{0, 0, 0, 255}), image.Point{}, draw.Src)
		draw.Draw(back, back.Rect, img, image.Point{}, draw.Over)
		p.Out.W, p.Out.H = p.W, p.H
		if err := writeFile(filepath.Join(dir, p.file()+".tga"), toTga(resize(back, side(p.W), side(p.H)))); err != nil {
			return g.failed(err)
		}
		look := &glassLook{}
		glass, page := look.make(back)
		if err := writeFile(filepath.Join(dir, p.file()+"g.tga"), toTga(glass)); err != nil {
			return g.failed(err)
		}
		if err := writeFile(filepath.Join(dir, p.file()+"p.tga"), toTga(page)); err != nil {
			return g.failed(err)
		}
		p.Glass = look
		return g.failed(nil)
	}
	cut, shape := p.frame(img)
	small := resize(cut, side(p.Out.W), side(p.Out.H))
	bleed(small)
	if err := writeFile(filepath.Join(dir, p.file()+".tga"), toTga(small)); err != nil {
		return g.failed(err)
	}
	m := image.NewNRGBA(shape.Rect)
	for i, a := range shape.Pix {
		m.Pix[i*4], m.Pix[i*4+1], m.Pix[i*4+2], m.Pix[i*4+3] = 255, 255, 255, a
	}
	m = resize(m, 256, 256)
	for i := 0; i < len(m.Pix); i += 4 {
		m.Pix[i], m.Pix[i+1], m.Pix[i+2] = 255, 255, 255
	}
	return g.failed(writeFile(filepath.Join(dir, p.file()+"m.tga"), toTga(m)))
}
func (g *gallery) failed(err error) error {
	if err == nil {
		g.bad = ""
	} else if g.bad != err.Error() {
		g.bad = err.Error()
		g.say("bad", "%s.", sentence(g.bad))
	}
	return err
}
func (g *gallery) folder() (string, error) {
	g.a.Lock()
	addons := g.a.set.AddOns
	g.a.Unlock()
	if st, err := os.Stat(addons); err != nil || !st.IsDir() || !strings.EqualFold(filepath.Base(addons), "AddOns") {
		return "", fmt.Errorf("there is no AddOns folder at %s", addons)
	}
	dir := filepath.Join(addons, artAddon)
	return dir, os.MkdirAll(dir, 0o755)
}

func (g *gallery) export() error {
	dir, err := g.folder()
	if err != nil {
		return g.failed(err)
	}
	keep := map[string]bool{"Data.lua": true, artAddon + ".toc": true}
	var walls, frames, fonts strings.Builder
	for _, p := range g.pics {
		f := p.file()
		if !g.there(p, dir) { // another folder, somebody tidied up, or a picture from before there was glass
			old := p.Kind == "wall" && p.Glass == nil
			if g.make(p) != nil {
				continue
			}
			g.save()
			if old {
				g.say("ok", "Made the glass for %s. Restart WoW to see it.", p.Name)
			}
		}
		if p.Kind == "font" {
			have, _ := p.weights()
			for _, s := range have {
				keep[f+"-"+s+".ttf"] = true
			}
			fonts.WriteString(p.fontLua())
			continue
		}
		keep[f+".tga"] = true
		if p.Kind == "wall" {
			keep[f+"g.tga"], keep[f+"p.tga"] = true, true
			fmt.Fprintf(&walls, "{id=%s,name=%s,file=%s,w=%d,h=%d,glass=%s,page=%s,look=%s},\n", luaText(p.ID), luaText(p.Name), luaText(f), p.Out.W, p.Out.H, luaText(f+"g"), luaText(f+"p"), p.Glass.lua())
			continue
		}
		keep[f+"m.tga"] = true
		s := p.Out.Screen
		fmt.Fprintf(&frames, "{id=%s,name=%s,file=%s,mask=%s,w=%d,h=%d,screen={%d,%d,%d,%d},corner=%d},\n", luaText(p.ID), luaText(p.Name), luaText(f), luaText(f+"m"), p.Out.W, p.Out.H, s[0], s[1], s[2], s[3], p.Out.Corner)
	}
	toc := "## Interface: 16001\n## Title: WoW Mobile: Your pictures\n## Notes: For the Custom Art app. Written by the Charging Dock (WoW Mobile Companion App).\n## Version: " + version + "\n## IconTexture: Interface\\AddOns\\WoWMobile_CustomArt\\icon\n## LoadOnDemand: 1\n\nData.lua\n"
	if err := writeFile(filepath.Join(dir, artAddon+".toc"), []byte(toc)); err != nil {
		return g.failed(err)
	}
	if err := writeFile(filepath.Join(dir, "Data.lua"), []byte("-- Written by the Charging Dock\nWoWMobile_ArtData={v=1,walls={\n"+walls.String()+"},frames={\n"+frames.String()+"},fonts={\n"+fonts.String()+"}}\n")); err != nil {
		return g.failed(err)
	}
	old, _ := os.ReadDir(dir) // files of pictures that are gone or were changed. Only our own kind of name.
	for _, e := range old {
		if n := e.Name(); !keep[n] && len(n) > 9 && n[8] == '-' && (strings.HasSuffix(n, ".tga") || strings.HasSuffix(n, ".ttf")) {
			os.Remove(filepath.Join(dir, n))
		}
	}
	g.made = time.Now().Unix()
	return g.failed(nil)
}

// at the start, and when the AddOns folder changed: is everything there?
func (g *gallery) check() {
	g.Lock()
	defer g.Unlock()
	if len(g.pics) == 0 {
		return
	}
	dir, err := g.folder()
	if err == nil {
		for _, p := range g.pics {
			if !g.there(p, dir) {
				err = os.ErrNotExist
			}
		}
		if _, e := os.Stat(filepath.Join(dir, "Data.lua")); e != nil {
			err = e
		}
	}
	if err != nil {
		made := g.made
		if g.export() != nil {
			g.made = made
		}
	}
}

// ---- for the page

type artView struct {
	Addon bool
	Bad   string
	Made  int64
	Pics  []picture
	Log   []note
}

func (g *gallery) view(addons string) artView {
	g.Lock()
	defer g.Unlock()
	v := artView{Bad: g.bad, Made: g.made, Log: g.a.j.of("art")}
	for _, p := range g.pics {
		v.Pics = append(v.Pics, *p)
	}
	_, err := os.Stat(filepath.Join(addons, "WoWMobile_CustomArt", "WoWMobile_CustomArt.toc"))
	v.Addon = err == nil
	return v
}

func (g *gallery) serve(m *http.ServeMux) {
	fail := func(w http.ResponseWriter, err error) {
		if err != nil {
			http.Error(w, err.Error(), 400)
		}
	}
	// ?made: as the game gets it, not the original
	m.HandleFunc("GET /picture/{id}", func(w http.ResponseWriter, r *http.Request) {
		g.Lock()
		defer g.Unlock()
		p := g.find(r.PathValue("id"))
		if p == nil {
			http.NotFound(w, r)
			return
		}
		if p.Kind == "font" {
			_, first := p.weights()
			w.Header().Set("Content-Type", "font/ttf")
			w.Header().Set("Cache-Control", "max-age=86400")
			http.ServeFile(w, r, g.fontFile(p, first))
			return
		}
		b, err := os.ReadFile(g.original(p))
		if r.URL.Query().Has("made") && p.Kind == "frame" && err == nil {
			if img, e := readPng(b); e == nil {
				q := *p
				cut, _ := q.frame(img)
				var out bytes.Buffer
				k := min(1, 700/float64(max(q.Out.W, q.Out.H)))
				png.Encode(&out, resize(cut, max(1, int(float64(q.Out.W)*k)), max(1, int(float64(q.Out.H)*k))))
				b = out.Bytes()
			}
		}
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "max-age=86400") // (the page asks with the picture's version)
		w.Write(b)
	})
	m.HandleFunc("POST /art/add", func(w http.ResponseWriter, r *http.Request) {
		var b bytes.Buffer
		if _, err := b.ReadFrom(http.MaxBytesReader(w, r.Body, 40<<20)); err != nil {
			fail(w, errors.New("the file is too large"))
			return
		}
		p, err := g.add(r.URL.Query().Get("kind"), r.URL.Query().Get("name"), b.Bytes())
		if p != nil { // it is kept, even if the game's folder can't be reached now
			json.NewEncoder(w).Encode(p)
			return
		}
		fail(w, err)
	})
	m.HandleFunc("POST /art/change", func(w http.ResponseWriter, r *http.Request) {
		var c artChange
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&c) != nil {
			fail(w, errors.New("unreadable"))
			return
		}
		fail(w, g.change(c))
	})
	m.HandleFunc("POST /art/remove", func(w http.ResponseWriter, r *http.Request) {
		var c artChange
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&c) != nil {
			fail(w, errors.New("unreadable"))
			return
		}
		fail(w, g.remove(c.ID))
	})
}
