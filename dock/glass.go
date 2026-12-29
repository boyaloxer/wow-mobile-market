// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

// Glass for the player's own pictures. The phone is made of clear pieces that show the background out of focus, but the game can't blur a
// picture, or see one. So it is worked out here when a picture is added: two softer copies of it, and the colors that go with it. The
// phone's own backgrounds get the same from tools/make_glass.py in its repository; what is changed here belongs there too.

import (
	"fmt"
	"image"
	"math"
	"math/rand"
	"sort"
	"strings"
)

const glassMade = 1 // counts up when the copies are made another way: then all of them are made anew

type rgb [3]float64

type glassLook struct {
	Made                                      int
	Ink, Head, Acc, On, Hi, Mark, Cover, Back rgb
	Shade                                     float64
}

// ---- colors, in OKLab, where equal steps look equal

func linear(c float64) float64 {
	if c <= .04045 {
		return c / 12.92
	}
	return math.Pow((c+.055)/1.055, 2.4)
}
func gamma(c float64) float64 {
	if c <= .0031308 {
		return c * 12.92
	}
	return 1.055*math.Pow(c, 1/2.4) - .055
}
func (c rgb) lab() (l, a, b float64) {
	r, g, bl := linear(c[0]), linear(c[1]), linear(c[2])
	x := math.Cbrt(.4122214708*r + .5363325363*g + .0514459929*bl)
	y := math.Cbrt(.2119034982*r + .6806995451*g + .1073969566*bl)
	z := math.Cbrt(.0883024619*r + .2817188376*g + .6299787005*bl)
	return .2104542553*x + .7936177850*y - .0040720468*z, 1.9779984951*x - 2.4285922050*y + .4505937099*z, .0259040371*x + .7827717662*y - .8086757660*z
}

// lightness, how much color, which hue: with as much of the color as a screen can show
func shade(l, c, h float64) rgb {
	for {
		a, b := c*math.Cos(h), c*math.Sin(h)
		x, y, z := l+.3963377774*a+.2158037573*b, l-.1055613458*a-.0638541728*b, l-.0894841775*a-1.2914855480*b
		x, y, z = x*x*x, y*y*y, z*z*z
		o := rgb{gamma(4.0767416621*x - 3.3077115913*y + .2309699292*z), gamma(-1.2684380046*x + 2.6097574011*y - .3413193965*z), gamma(-.0041960863*x - .7034186147*y + 1.7076147010*z)}
		if min(o[0], o[1], o[2]) > -.002 && max(o[0], o[1], o[2]) < 1.002 || c < .002 {
			for i := range o {
				o[i] = max(0, min(1, o[i]))
			}
			return o
		}
		c *= .95
	}
}
func (c rgb) lum() float64          { return .2126*linear(c[0]) + .7152*linear(c[1]) + .0722*linear(c[2]) }
func contrast(a, b float64) float64 { return (max(a, b) + .05) / (min(a, b) + .05) }
func (c rgb) mix(d rgb, k float64) rgb {
	for i := range c {
		c[i] = c[i]*(1-k) + d[i]*k
	}
	return c
}
func percentile(v []float64, p float64) float64 { // sorts v
	if len(v) == 0 {
		return 0
	}
	sort.Float64s(v)
	at := p / 100 * float64(len(v)-1)
	i := int(at)
	if i+1 >= len(v) {
		return v[len(v)-1]
	}
	return v[i] + (v[i+1]-v[i])*(at-float64(i))
}

// the least contrast there is on these points, but for the worst few of 100
func least(px []rgb, on rgb, few float64) float64 {
	l, v := on.lum(), make([]float64, len(px))
	for i, c := range px {
		v[i] = contrast(c.lum(), l)
	}
	return percentile(v, few)
}

// how much cover it takes until 98 of 100 points behind the words are readable on
func needCover(px []rgb, cover, ink rgb, goal float64) float64 {
	q := make([]rgb, len(px))
	for a := 0.0; a < .92; a += .02 {
		for i, c := range px {
			q[i] = c.mix(cover, a)
		}
		if least(q, ink, 2) >= goal {
			return a
		}
	}
	return .92
}

// ---- a picture in numbers

type pane struct {
	w, h int
	px   []rgb
}

func paneOf(img *image.NRGBA) pane {
	f := pane{img.Rect.Dx(), img.Rect.Dy(), nil}
	f.px = make([]rgb, f.w*f.h)
	for i := range f.px {
		f.px[i] = rgb{float64(img.Pix[i*4]) / 255, float64(img.Pix[i*4+1]) / 255, float64(img.Pix[i*4+2]) / 255}
	}
	return f
}

// out of focus: sx and sy are how far, in pixels
func (f pane) blur(sx, sy float64) pane {
	pass := func(in []rgb, n, lines, step, next int, s float64) []rgb {
		if s < .05 {
			return in
		}
		r := int(4*s + .5)
		k, sum := make([]float64, r+1), 0.0
		for i := range k {
			k[i] = math.Exp(-.5 * float64(i*i) / s / s)
			sum += k[i]
			if i > 0 {
				sum += k[i]
			}
		}
		out := make([]rgb, len(in))
		for l := 0; l < lines; l++ {
			for i := 0; i < n; i++ {
				var v rgb
				for d := -r; d <= r; d++ {
					q := in[l*next+max(0, min(n-1, i+d))*step]
					w := k[max(d, -d)] / sum
					v[0], v[1], v[2] = v[0]+q[0]*w, v[1]+q[1]*w, v[2]+q[2]*w
				}
				out[l*next+i*step] = v
			}
		}
		return out
	}
	return pane{f.w, f.h, pass(pass(f.px, f.w, f.h, 1, f.w, sx), f.h, f.w, f.w, 1, sy)}
}

// every so many-th point of a part of it, from 0 to 1
func (f pane) part(l, t, r, b float64, most int) []rgb {
	x0, x1, y0, y1 := int(l*float64(f.w)), int(r*float64(f.w)), int(t*float64(f.h)), int(b*float64(f.h))
	step := max(1, int(math.Sqrt(float64((x1-x0)*(y1-y0))/float64(most))))
	var o []rgb
	for y := y0; y < y1; y += step {
		for x := x0; x < x1; x += step {
			o = append(o, f.px[y*f.w+x])
		}
	}
	return o
}

// covers it, and hides the steps between the colors in a little noise
func (f pane) covered(cover rgb, k float64) (pane, *image.NRGBA) {
	o, img, r := pane{f.w, f.h, make([]rgb, len(f.px))}, image.NewNRGBA(image.Rect(0, 0, f.w, f.h)), rand.New(rand.NewSource(1))
	for i, c := range f.px {
		c = c.mix(cover, k)
		o.px[i] = c
		for j := range c {
			img.Pix[i*4+j] = uint8(max(0, min(255, c[j]*255+r.Float64())))
		}
		img.Pix[i*4+3] = 255
	}
	return o, img
}

// ---- which colors go with it

func (g *glassLook) choose(soft []rgb) {
	n := len(soft)
	L, C, H, bright := make([]float64, n), make([]float64, n), make([]float64, n), make([]float64, n)
	var wide [72]float64
	var sum, all, base float64
	for i, c := range soft {
		l, a, b := c.lab()
		L[i], C[i], H[i], bright[i] = l, math.Hypot(a, b), math.Atan2(b, a), c.lum()
		wide[min(71, int((H[i]+math.Pi)/(2*math.Pi)*72))] += math.Pow(C[i], 2.3) * l // the hue that catches the eye, not the one that covers most
		sum, all, base = sum+C[i], all+C[i]+1e-4, base+H[i]*(C[i]+1e-4)
	}
	base /= all
	best, hue := -1.0, 0.0
	for i := range wide {
		v := 0.0
		for d, k := range [7]float64{.1, .2, .4, .6, .4, .2, .1} {
			v += wide[(i+d-3+72)%72] * k
		}
		if v > best {
			best, hue = v, (float64(i)+.5)/72*2*math.Pi-math.Pi
		}
	}
	var close []float64
	for i := range C {
		if math.Abs(math.Remainder(H[i]-hue, 2*math.Pi)) < .45 {
			close = append(close, C[i])
		}
	}
	chroma, tone := percentile(close, 85), min(sum/float64(n), .03)
	light, page := percentile(L, 50) > .68, percentile(bright, 50)
	grey, c := chroma < .022, max(.07, min(.13, chroma*1.15))
	if grey {
		c = 0
	}
	white := rgb{1, 1, 1}
	if light {
		g.Ink, g.Cover = shade(.24, min(tone, .025), base), shade(.95, min(tone, .012), base)
	} else {
		g.Ink, g.Cover = shade(.97, min(tone, .012), base), shade(.16, tone, base)
	}
	pale, deep := shade(.78, c, hue), shade(.50, c, hue)
	switch {
	case grey:
		g.Acc = g.Ink
	case light && contrast(deep.lum(), page) > 1.35:
		g.Acc = deep
	case light:
		g.Acc = shade(.42, c, hue)
	case contrast(pale.lum(), page) > 1.9 || contrast(pale.lum(), page) > contrast(deep.lum(), page):
		g.Acc = pale
	default:
		g.Acc = deep
	}
	g.On = shade(.2, min(c, .03), hue)
	if contrast(1, g.Acc.lum()) >= 4.5 {
		g.On = white
	}
	if contrast(g.On.lum(), g.Acc.lum()) < 4.5 {
		g.Acc, g.On = shade(.50, c, hue), white
	}
	a := max(needCover(soft, g.Cover, g.Ink, 4.6), .1)
	behind := make([]rgb, n)
	for i, q := range soft {
		behind[i] = q.mix(g.Cover, a)
	}
	from, to, step := .80, .985, .01
	if light {
		from, to, step = .48, .205, -.01
	}
	for l := from; (l-to)*step <= 0; l += step {
		if g.Hi = shade(l, c, hue); least(behind, g.Hi, 4) >= 4.5 {
			break
		}
	}
}

// -> what lies behind a piece of glass, and behind the pages of apps
func (g *glassLook) make(img *image.NRGBA) (glass, page *image.NRGBA) {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	unit := max(360/float64(w), 760/float64(h)) // how large a pixel of it is on the phone, which it fills
	gw, gh := max(64, side(w)/2), max(64, side(h)/2)
	small := paneOf(resize(img, gw, gh))
	at := func(f pane, units float64) pane {
		s := units / unit
		return f.blur(s*float64(f.w)/float64(w), s*float64(f.h)/float64(h))
	}
	const all = 4000
	g.Made = glassMade
	g.choose(at(small, 8).part(0, 0, 1, 1, all))
	light := g.Ink.lum() < .5

	soft := at(small, 6)
	seen, glass := soft.covered(g.Cover, max(needCover(soft.part(0, 0, 1, 1, all), g.Cover, g.Ink, 4.6), .10))
	far := at(paneOf(resize(img, max(64, gw/2), max(64, gh/2))), 18)
	back, page := far.covered(g.Cover, max(needCover(far.part(0, 0, 1, 1, all), g.Cover, g.Ink, 5.6), .06))
	g.Back = rgb{}
	for _, c := range back.px {
		for i := range c {
			g.Back[i] += c[i] / float64(len(back.px))
		}
	}

	// words on the bare picture, where the phone shows it: the date may need the other ink, the names of the apps get a shade behind them
	fx, fy := min(1, 360/unit/float64(w)), min(1, 760/unit/float64(h))
	spot := func(t, b float64) []rgb {
		return small.part(.5+(.04-.5)*fx, .5+(t-.5)*fy, .5+(.96-.5)*fx, .5+(b-.5)*fy, all)
	}
	g.Head = g.Ink
	other := rgb{.984, .984, .988}
	if !light {
		other = rgb{.106, .114, .133}
	}
	top := spot(.015, .17)
	if needCover(top, rgb{1 - other[0], 1 - other[1], 1 - other[2]}, other, 4.5) < needCover(top, g.Cover, g.Ink, 4.5)-.12 {
		g.Head = other
	}
	g.Shade = needCover(spot(.40, .92), g.Cover, g.Ink, 3.2)

	// the main color for print on a page: as much of it as can still be read there
	g.Mark = g.Hi
	if !light {
		l, a, b := g.Acc.lab()
		c, hue := math.Hypot(a, b), math.Atan2(b, a)
		if c > .03 {
			c = max(c, .1)
		}
		on, under := back.part(0, 0, 1, 1, all), seen.part(0, 0, 1, 1, all)
		for l = max(l, .74); l < .985; l += .01 {
			if g.Mark = shade(l, c, hue); least(on, g.Mark, 3) >= 4.5 && least(under, g.Mark, 10) >= 3 {
				break
			}
		}
	}
	return glass, page
}

func (g *glassLook) lua() string {
	var b strings.Builder
	for _, e := range []struct {
		n string
		c rgb
	}{{"ink", g.Ink}, {"head", g.Head}, {"acc", g.Acc}, {"on", g.On}, {"hi", g.Hi}, {"mark", g.Mark}, {"cover", g.Cover}, {"back", g.Back}} {
		fmt.Fprintf(&b, "%s={%.3f,%.3f,%.3f},", e.n, e.c[0], e.c[1], e.c[2])
	}
	return fmt.Sprintf("{%sshade=%.2f}", b.String(), g.Shade)
}
