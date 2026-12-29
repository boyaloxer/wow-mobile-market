// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

// Which addons are apps for the phone: those that say in their .toc that they need WoWMobile. So anybody's app is found, not only ours.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type extension struct {
	Folder, Name, Version string
	Icon                  bool
	icon                  string
}

var colors = regexp.MustCompile(`\|c[0-9a-fA-F]{8}|\|r|\|T[^|]*\|t|\|A[^|]*\|a`)

func readToc(path string) map[string]string {
	b, err := os.ReadFile(path)
	if err != nil || len(b) > 1<<20 {
		return nil
	}
	out := map[string]string{}
	for _, line := range strings.Split(strings.TrimPrefix(string(b), "\ufeff"), "\n") {
		if k, v, ok := strings.Cut(strings.TrimPrefix(strings.TrimSpace(line), "##"), ":"); ok && strings.HasPrefix(line, "##") {
			out[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
		}
	}
	return out
}

// the phone's version ("" when it isn't there) and its apps, by name
func extensions(addons string) (phone string, apps []extension) {
	dirs, _ := os.ReadDir(addons)
	for _, d := range dirs {
		if !d.IsDir() || strings.HasPrefix(d.Name(), "_") {
			continue
		}
		toc := readToc(filepath.Join(addons, d.Name(), d.Name()+".toc"))
		if toc == nil {
			continue
		}
		if d.Name() == "WoWMobile" {
			if phone = toc["version"]; phone == "" {
				phone = "?"
			}
			continue
		}
		needs := false
		for k, v := range toc {
			if k == "requireddeps" || strings.HasPrefix(k, "dep") {
				for _, x := range strings.Split(v, ",") {
					needs = needs || strings.TrimSpace(x) == "WoWMobile"
				}
			}
		}
		if !needs {
			continue
		}
		name := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(colors.ReplaceAllString(toc["title"], "")), "WoW Mobile:"))
		if name == "" {
			name = d.Name()
		}
		e := extension{Folder: d.Name(), Name: name, Version: toc["version"]}
		in := strings.ReplaceAll(toc["icontexture"], "\\", "/") // only a picture of its own: the game's are inside the game
		if own := "interface/addons/" + strings.ToLower(d.Name()) + "/"; strings.HasPrefix(strings.ToLower(in), own) && !strings.Contains(in, "..") {
			p := filepath.Join(addons, d.Name(), filepath.FromSlash(in[len(own):]))
			if filepath.Ext(p) == "" {
				p += ".tga"
			}
			if st, err := os.Stat(p); err == nil && st.Size() < 5<<20 && strings.EqualFold(filepath.Ext(p), ".tga") {
				e.icon, e.Icon = p, true
			}
		}
		apps = append(apps, e)
	}
	sort.Slice(apps, func(i, j int) bool { return strings.ToLower(apps[i].Name) < strings.ToLower(apps[j].Name) })
	return phone, apps
}

// a TGA, as addons have them, as a PNG
func tgaToPng(b []byte) ([]byte, error) {
	bad := errors.New("not a picture we can show")
	if len(b) < 18 || b[1] != 0 || b[2] != 2 && b[2] != 10 || b[16] != 24 && b[16] != 32 {
		return nil, bad
	}
	w, h, n := int(binary.LittleEndian.Uint16(b[12:])), int(binary.LittleEndian.Uint16(b[14:])), int(b[16])/8
	if w < 1 || h < 1 || w > 1024 || h > 1024 {
		return nil, bad
	}
	rest, img := b[min(len(b), 18+int(b[0])):], image.NewNRGBA(image.Rect(0, 0, w, h))
	at := 0
	put := func(p []byte) {
		x, y := at%w, at/w
		if b[17]&0x20 == 0 { // the last line first
			y = h - 1 - y
		}
		c := color.NRGBA{p[2], p[1], p[0], 255}
		if n == 4 {
			c.A = p[3]
		}
		img.SetNRGBA(x, y, c)
		at++
	}
	for at < w*h {
		count, same := w*h, false
		if b[2] == 10 {
			if len(rest) < 1 {
				return nil, bad
			}
			count, same, rest = int(rest[0]&0x7f)+1, rest[0]&0x80 != 0, rest[1:]
		}
		for i := 0; i < count && at < w*h; i++ {
			if len(rest) < n {
				return nil, bad
			}
			put(rest)
			if !same || i == count-1 {
				rest = rest[n:]
			}
		}
	}
	var out bytes.Buffer
	err := png.Encode(&out, img)
	return out.Bytes(), err
}
