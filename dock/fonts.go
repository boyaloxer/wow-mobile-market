// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

// The player's own fonts. The phone is laid out for the font Inter, so every other font is measured against it: how large it may be drawn
// so that no text is wider than in Inter, and where its lines lie. Both are written into the copy the game gets, so on the phone every
// font has the same sizes. The letters keep their shape; only their hints go, which are for the size they had.

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf16"
)

// what the phone's texts look like, as in Custom Art's tools/make_fonts.py, and how wide they are in Inter (in font sizes)
var fontTexts = [3]string{"The quick brown fox jumps over the lazy dog and settles down for the night", "Auction House Prices Settings Watchlist Notifications Black Lotus", "0123456789 1,284g 73s 62c +13.0% -4.1% 160g 71s 23,190"}
var interWide = map[string][3]float64{"regular": {35.7681, 30.939, 28.189}, "medium": {36.0781, 31.3379, 28.5093}, "bold": {36.689, 32.1221, 29.1416}}

const interSmall, interUp, interDown = .5459, .9688, .2412 // how tall an x is, and the room above and below the line

var fontSlots = []string{"regular", "medium", "bold"}

type fontFile struct {
	tables   map[string][]byte
	em       float64
	family   string
	slot     string
	cyrillic bool
	fit      float64 // by how much to scale it to take Inter's place
}

func be16(b []byte, at int) int {
	if at < 0 || at+2 > len(b) {
		return 0
	}
	return int(binary.BigEndian.Uint16(b[at:]))
}
func be32(b []byte, at int) int {
	if at < 0 || at+4 > len(b) {
		return 0
	}
	return int(binary.BigEndian.Uint32(b[at:]))
}

func readFont(b []byte) (*fontFile, error) {
	bad := errors.New("that isn't a font I can read")
	if len(b) < 12 {
		return nil, bad
	}
	switch string(b[:4]) {
	case "\x00\x01\x00\x00", "true":
	case "OTTO", "ttcf", "wOFF", "wOF2":
		return nil, errors.New("the game needs a .ttf font, and this is another kind. Many fonts are offered as both")
	default:
		return nil, bad
	}
	f := &fontFile{tables: map[string][]byte{}}
	for i := 0; i < be16(b, 4); i++ {
		at := 12 + i*16
		if at+16 > len(b) {
			return nil, bad
		}
		from, size := be32(b, at+8), be32(b, at+12)
		if from+size > len(b) {
			return nil, bad
		}
		f.tables[string(b[at:at+4])] = b[from : from+size]
	}
	for _, n := range []string{"head", "hhea", "hmtx", "maxp", "cmap", "glyf", "loca"} {
		if len(f.tables[n]) == 0 {
			return nil, bad
		}
	}
	head, hhea, hmtx, os2 := f.tables["head"], f.tables["hhea"], f.tables["hmtx"], f.tables["OS/2"]
	if len(head) < 54 || len(hhea) < 36 || be16(head, 18) < 16 {
		return nil, bad
	}
	f.em = float64(be16(head, 18))
	glyph := f.letters()
	if glyph == nil {
		return nil, bad
	}
	for c := rune('!'); c <= '~'; c++ {
		if glyph(c) == 0 {
			return nil, fmt.Errorf("this font has no %q, so it can't be used for a whole phone", string(c))
		}
	}
	f.cyrillic = glyph('ж') != 0 && glyph('Я') != 0
	f.family, f.slot = f.names(), "regular"
	if len(os2) >= 64 {
		if w := be16(os2, 4); w >= 600 {
			f.slot = "bold"
		} else if w >= 500 {
			f.slot = "medium"
		}
		if be16(os2, 62)&1 != 0 {
			f.family += " Italic"
		}
	}
	// how wide its texts are
	many := be16(hhea, 34)
	if many < 1 {
		return nil, bad
	}
	f.fit = 3
	for i, t := range fontTexts {
		w := 0.
		for _, c := range t {
			w += float64(be16(hmtx, min(glyph(c), many-1)*4))
		}
		if w <= 0 {
			return nil, bad
		}
		f.fit = min(f.fit, interWide[f.slot][i]*f.em/w)
	}
	// and how tall its small letters: no taller than Inter's
	x, loca, glyf := glyph('x'), f.tables["loca"], f.tables["glyf"]
	at := be16(loca, x*2) * 2
	if be16(head, 50) == 1 {
		at = be32(loca, x*4)
	}
	if up := int16(be16(glyf, at+8)); up > 0 {
		f.fit = min(f.fit, interSmall*f.em/float64(up))
	}
	f.fit = max(.4, f.fit)
	return f, nil
}

// which glyph a character has (0: none), from the font's Unicode table
func (f *fontFile) letters() func(rune) int {
	b := f.tables["cmap"]
	best, at := 0, 0
	for i := 0; i < be16(b, 2); i++ {
		p, e, o := be16(b, 4+i*8), be16(b, 6+i*8), be32(b, 8+i*8)
		rank := 0
		switch k := be16(b, o); {
		case (p == 3 && e == 10 || p == 0) && k == 12:
			rank = 2
		case (p == 3 && e == 1 || p == 0) && k == 4:
			rank = 1
		}
		if rank > best {
			best, at = rank, o
		}
	}
	if best == 2 {
		n := be32(b, at+12)
		return func(c rune) int {
			i := sort.Search(n, func(i int) bool { return be32(b, at+20+i*12) >= int(c) })
			if q := at + 16 + i*12; i < n && be32(b, q) <= int(c) {
				return be32(b, q+8) + int(c) - be32(b, q)
			}
			return 0
		}
	}
	if best == 1 {
		n := be16(b, at+6) / 2
		return func(c rune) int {
			for i := 0; i < n; i++ {
				if be16(b, at+14+i*2) < int(c) {
					continue
				}
				from, delta, q := be16(b, at+16+n*2+i*2), be16(b, at+16+n*4+i*2), at+16+n*6+i*2
				if from > int(c) {
					return 0
				}
				r := be16(b, q)
				if r == 0 {
					return (int(c) + delta) & 0xffff
				}
				if g := be16(b, q+r+(int(c)-from)*2); g != 0 {
					return (g + delta) & 0xffff
				}
				return 0
			}
			return 0
		}
	}
	return nil
}

// the family's name
func (f *fontFile) names() string {
	b, found := f.tables["name"], map[int]string{}
	for i := 0; i < be16(b, 2); i++ {
		r := 6 + i*12
		id, from, size := be16(b, r+6), be16(b, 4)+be16(b, r+10), be16(b, r+8)
		if be16(b, r) != 3 || be16(b, r+4) != 0x409 || from+size > len(b) {
			continue
		}
		var u []uint16
		for k := 0; k+1 < size; k += 2 {
			u = append(u, uint16(be16(b, from+k)))
		}
		found[id] = string(utf16.Decode(u))
	}
	if found[16] != "" {
		return cleanName(found[16])
	}
	if found[1] != "" {
		return cleanName(found[1])
	}
	return ""
}

// the copy for the game, in Inter's measure
func (f *fontFile) level(scale float64) ([]byte, error) {
	put := func(b []byte, at int, v float64) {
		if at+2 <= len(b) {
			binary.BigEndian.PutUint16(b[at:], uint16(int16(max(-32768, min(32767, v)))))
		}
	}
	em := max(16, min(16384, math.Round(f.em/scale))) // as many units to a size as make the letters that much larger
	out := map[string][]byte{}
	for n, t := range f.tables {
		switch n { // a signature that no longer fits, line heights and widths for the old sizes, and the hints
		case "DSIG", "VDMX", "hdmx", "LTSH", "fpgm", "prep", "cvt ", "gasp":
		default:
			out[n] = t
		}
	}
	h := append([]byte{}, f.tables["hhea"]...)
	put(h, 4, interUp*em)
	put(h, 6, -interDown*em)
	put(h, 8, 0)
	out["hhea"] = h
	if o := append([]byte{}, f.tables["OS/2"]...); len(o) >= 78 {
		put(o, 68, interUp*em)
		put(o, 70, -interDown*em)
		put(o, 72, 0)
		put(o, 74, interUp*em)
		put(o, 76, interDown*em)
		out["OS/2"] = o
	}
	head := append([]byte{}, f.tables["head"]...)
	binary.BigEndian.PutUint32(head[8:], 0)
	put(head, 18, em)
	put(head, 50, 1)
	out["head"] = head
	var err error
	if out["glyf"], out["loca"], err = f.unhinted(); err != nil {
		return nil, err
	}
	return packFont(out), nil
}

// the glyphs without their hints, and where each one is now
func (f *fontFile) unhinted() (glyf, loca []byte, err error) {
	g, l, many := f.tables["glyf"], f.tables["loca"], be16(f.tables["maxp"], 4)
	where := func(i int) int {
		if be16(f.tables["head"], 50) == 1 {
			return be32(l, i*4)
		}
		return be16(l, i*2) * 2
	}
	bad := errors.New("one of the font's letters can't be read")
	for i := 0; i < many; i++ {
		loca = binary.BigEndian.AppendUint32(loca, uint32(len(glyf)))
		from, to := where(i), where(i+1)
		if from == to {
			continue
		}
		if from > to || to > len(g) || to-from < 10 {
			return nil, nil, bad
		}
		b := g[from:to]
		if n := int(int16(be16(b, 0))); n >= 0 {
			at := 10 + n*2 // the length of the hints, then the hints
			if at+2 > len(b) || at+2+be16(b, at) > len(b) {
				return nil, nil, bad
			}
			glyf = append(append(append(glyf, b[:at]...), 0, 0), b[at+2+be16(b, at):]...)
		} else { // made of other glyphs; hints may follow the last of them
			at := 10
			start := len(glyf)
			for more := true; more; {
				if at+4 > len(b) {
					return nil, nil, bad
				}
				flags := be16(b, at)
				size := 4 + 2
				if flags&1 != 0 {
					size += 2
				}
				if flags&8 != 0 {
					size += 2
				} else if flags&0x40 != 0 {
					size += 4
				} else if flags&0x80 != 0 {
					size += 8
				}
				at, more = at+size, flags&0x20 != 0
			}
			if at > len(b) {
				return nil, nil, bad
			}
			glyf = append(glyf, b[:at]...)
			for q, more := 10, true; more; { // and none of them says so any more
				flags := be16(b, q)
				binary.BigEndian.PutUint16(glyf[start+q:], uint16(flags&^0x100))
				size := 6
				if flags&1 != 0 {
					size += 2
				}
				if flags&8 != 0 {
					size += 2
				} else if flags&0x40 != 0 {
					size += 4
				} else if flags&0x80 != 0 {
					size += 8
				}
				q, more = q+size, flags&0x20 != 0
			}
		}
		for len(glyf)%4 != 0 {
			glyf = append(glyf, 0)
		}
	}
	return glyf, binary.BigEndian.AppendUint32(loca, uint32(len(glyf))), nil
}

func packFont(tables map[string][]byte) []byte {
	var names []string
	for n := range tables {
		names = append(names, n)
	}
	sort.Strings(names)
	n, power, log := len(names), 1, 0
	for power*2 <= n {
		power, log = power*2, log+1
	}
	b := make([]byte, 12+n*16)
	copy(b, "\x00\x01\x00\x00")
	for i, v := range []int{n, power * 16, log, n*16 - power*16} {
		binary.BigEndian.PutUint16(b[4+i*2:], uint16(v))
	}
	sum := func(t []byte) (s uint32) {
		for i := 0; i < len(t); i += 4 {
			var q [4]byte
			copy(q[:], t[i:])
			s += binary.BigEndian.Uint32(q[:])
		}
		return s
	}
	head := 0
	for i, name := range names {
		t, at := tables[name], 12+i*16
		if name == "head" {
			head = len(b)
		}
		copy(b[at:], name)
		binary.BigEndian.PutUint32(b[at+4:], sum(t))
		binary.BigEndian.PutUint32(b[at+8:], uint32(len(b)))
		binary.BigEndian.PutUint32(b[at+12:], uint32(len(t)))
		b = append(b, t...)
		for len(b)%4 != 0 {
			b = append(b, 0)
		}
	}
	binary.BigEndian.PutUint32(b[head+8:], 0xB1B0AFBA-sum(b))
	return b
}

// ---- in the gallery

func (g *gallery) fontFile(p *picture, slot string) string {
	return filepath.Join(g.dir, p.ID+"-"+slot+".ttf")
}

// A font has up to three weights, each a file of its own. A file goes to the font of the same family, when that lacks its weight.
func (g *gallery) addFont(name string, b []byte) (*picture, error) {
	f, err := readFont(b)
	if err != nil {
		return nil, err
	}
	if _, _, err := f.unhinted(); err != nil {
		return nil, err
	}
	if f.family == "" {
		f.family = cleanName(name)
	}
	g.Lock()
	defer g.Unlock()
	var p *picture
	for _, q := range g.pics {
		if q.Kind == "font" && q.Family == f.family {
			p = q
		}
	}
	if p == nil {
		if p, err = g.fresh("font", f.family); err != nil {
			return nil, err
		}
		p.Family, p.Weights, p.Cyrillic = f.family, map[string]float64{}, true
	}
	if err := os.MkdirAll(g.dir, 0o755); err != nil {
		return nil, err
	}
	if err := writeFile(g.fontFile(p, f.slot), b); err != nil {
		return nil, err
	}
	p.Weights[f.slot], p.Cyrillic = f.fit, p.Cyrillic && f.cyrillic
	p.Scale = 3
	for _, k := range p.Weights { // one size for the whole family
		p.Scale = min(p.Scale, k)
	}
	if g.find(p.ID) == nil {
		g.pics = append(g.pics, p)
	}
	g.say("ok", "Added the font %s, %s. It is drawn at %d%% to fit.", f.family, f.slot, int(p.Scale*100+.5))
	return p, g.give(p)
}

func (g *gallery) makeFont(p *picture, dir string) error {
	for _, slot := range fontSlots {
		if _, ok := p.Weights[slot]; !ok {
			continue
		}
		b, err := os.ReadFile(g.fontFile(p, slot))
		if err != nil {
			return err
		}
		f, err := readFont(b)
		if err != nil {
			return err
		}
		made, err := f.level(p.Scale)
		if err != nil {
			return err
		}
		if err := writeFile(filepath.Join(dir, p.file()+"-"+slot+".ttf"), made); err != nil {
			return err
		}
	}
	return nil
}

// the files a font has: every weight that is there, and what stands in for the first when it isn't
func (p *picture) weights() (have []string, first string) {
	for _, s := range fontSlots {
		if _, ok := p.Weights[s]; ok {
			have = append(have, s)
		}
	}
	if len(have) > 0 {
		first = have[0]
	}
	return have, first
}
func (p *picture) fontLua() string {
	have, first := p.weights()
	var b strings.Builder
	fmt.Fprintf(&b, "{id=%s,name=%s,cyrillic=%t,regular=%s", luaText(p.ID), luaText(p.Name), p.Cyrillic, luaText(p.file()+"-"+first+".ttf"))
	for _, s := range have {
		if s != "regular" {
			fmt.Fprintf(&b, ",%s=%s", s, luaText(p.file()+"-"+s+".ttf"))
		}
	}
	return b.String() + "},\n"
}
