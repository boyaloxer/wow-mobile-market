// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

// The game's own icon, out of the game on this computer: from its .exe on Windows, from its .app on a Mac.

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
)

var pngHead = []byte("\x89PNG\r\n\x1a\n")

// a picture the page can show, and what kind it is. nil: there is none
func gameIcon(addons string) ([]byte, string) {
	game := filepath.Dir(filepath.Dir(addons)) // _forever_, from _forever_/Interface/AddOns
	var best string
	var most int64
	exes, _ := filepath.Glob(filepath.Join(game, "*.exe"))
	for _, p := range exes {
		if st, err := os.Stat(p); err == nil && strings.HasPrefix(strings.ToLower(filepath.Base(p)), "wow") && st.Size() > most {
			best, most = p, st.Size()
		}
	}
	if best != "" {
		if b, kind := exeIcon(best); b != nil {
			return b, kind
		}
	}
	icons, _ := filepath.Glob(filepath.Join(game, "*.app", "Contents", "Resources", "*.icns"))
	for _, p := range icons {
		if b := icnsIcon(p); b != nil {
			return b, "image/png"
		}
	}
	return nil, ""
}

// the largest picture of the first icon in a Windows program
func exeIcon(path string) ([]byte, string) {
	f, err := pe.Open(path)
	if err != nil {
		return nil, ""
	}
	defer f.Close()
	s := f.Section(".rsrc")
	if s == nil || s.Size > 64<<20 {
		return nil, ""
	}
	b, err := s.Data()
	if err != nil {
		return nil, ""
	}
	le := binary.LittleEndian
	type entry struct{ id, at uint32 }
	list := func(at uint32) (out []entry) { // one folder of the resources
		if int(at)+16 > len(b) {
			return nil
		}
		n := uint32(le.Uint16(b[at+12:])) + uint32(le.Uint16(b[at+14:]))
		for i := uint32(0); i < n && int(at+16+i*8)+8 <= len(b); i++ {
			out = append(out, entry{le.Uint32(b[at+16+i*8:]), le.Uint32(b[at+20+i*8:])})
		}
		return out
	}
	read := func(kind, id uint32) []byte { // id 0: the first there is. Below it are the languages; any will do
		for _, k := range list(0) {
			if k.id != kind || k.at>>31 == 0 {
				continue
			}
			for _, e := range list(k.at &^ (1 << 31)) {
				if id != 0 && e.id != id || e.at>>31 == 0 {
					continue
				}
				l := list(e.at &^ (1 << 31))
				if len(l) == 0 || l[0].at>>31 != 0 || int(l[0].at)+8 > len(b) {
					return nil
				}
				from, size := int64(le.Uint32(b[l[0].at:]))-int64(s.VirtualAddress), int64(le.Uint32(b[l[0].at+4:]))
				if from < 0 || size > 4<<20 || from+size > int64(len(b)) {
					return nil
				}
				return b[from : from+size]
			}
		}
		return nil
	}
	group := read(14, 0)
	if len(group) < 6 {
		return nil, ""
	}
	var pick []byte
	size := 0
	for i := 0; i < int(le.Uint16(group[4:])) && 6+i*14+14 <= len(group); i++ {
		e := group[6+i*14:]
		w := int(e[0])
		if w == 0 {
			w = 256
		}
		if w > size || w == size && le.Uint16(e[6:]) > le.Uint16(pick[6:]) {
			pick, size = e[:14], w
		}
	}
	if pick == nil {
		return nil, ""
	}
	img := read(3, uint32(le.Uint16(pick[12:])))
	if len(img) == 0 {
		return nil, ""
	}
	if bytes.HasPrefix(img, pngHead) {
		return img, "image/png"
	}
	head := append([]byte{0, 0, 1, 0, 1, 0}, pick[:12]...) // an .ico with just this one
	return append(binary.LittleEndian.AppendUint32(head, 22), img...), "image/x-icon"
}

// the largest PNG in a Mac icon
func icnsIcon(path string) (best []byte) {
	b, err := os.ReadFile(path)
	if err != nil || len(b) < 8 || len(b) > 32<<20 || string(b[:4]) != "icns" {
		return nil
	}
	for at := 8; at+8 <= len(b); {
		n := int(binary.BigEndian.Uint32(b[at+4:]))
		if n < 8 || at+n > len(b) {
			break
		}
		if d := b[at+8 : at+n]; bytes.HasPrefix(d, pngHead) && len(d) > len(best) {
			best = d
		}
		at += n
	}
	return best
}
