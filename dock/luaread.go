// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

// Reads what the game saves (SavedVariables): only plain values, nothing is run.

import (
	"regexp"
	"strconv"
	"strings"
)

var bareKey = regexp.MustCompile(`^[A-Za-z_]\w* *=`)

type luaReader struct {
	s  string
	at int
}

func (r *luaReader) space() {
	for r.at < len(r.s) {
		switch c := r.s[r.at]; {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == ',' || c == ';':
			r.at++
		case strings.HasPrefix(r.s[r.at:], "--"):
			if n := strings.IndexByte(r.s[r.at:], '\n'); n >= 0 {
				r.at += n
			} else {
				r.at = len(r.s)
			}
		default:
			return
		}
	}
}
func (r *luaReader) text() string {
	q := r.s[r.at]
	r.at++
	var b strings.Builder
	for r.at < len(r.s) && r.s[r.at] != q {
		c := r.s[r.at]
		r.at++
		if c != '\\' || r.at >= len(r.s) {
			b.WriteByte(c)
			continue
		}
		c = r.s[r.at]
		r.at++
		switch {
		case c == 'n':
			b.WriteByte('\n')
		case c == 'r':
			b.WriteByte('\r')
		case c == 't':
			b.WriteByte('\t')
		case c >= '0' && c <= '9':
			n := int(c - '0')
			for i := 0; i < 2 && r.at < len(r.s) && r.s[r.at] >= '0' && r.s[r.at] <= '9'; i++ {
				n = n*10 + int(r.s[r.at]-'0')
				r.at++
			}
			b.WriteByte(byte(n))
		default:
			b.WriteByte(c)
		}
	}
	r.at++
	return b.String()
}
func (r *luaReader) word() string {
	from := r.at
	for r.at < len(r.s) && !strings.ContainsRune(" \t\r\n,;={}[]\"'", rune(r.s[r.at])) {
		r.at++
	}
	if r.at == from {
		r.at++ // never stands still
	}
	return r.s[from:min(r.at, len(r.s))]
}

// a table comes back as a map: its keys as text, a list's from "1" on
func (r *luaReader) value(deep int) any {
	r.space()
	if r.at >= len(r.s) || deep > 40 {
		r.at = len(r.s)
		return nil
	}
	switch c := r.s[r.at]; c {
	case '"', '\'':
		return r.text()
	case '{':
		r.at++
		t, n := map[string]any{}, 0
		for {
			r.space()
			if r.at >= len(r.s) {
				return t
			}
			if r.s[r.at] == '}' {
				r.at++
				return t
			}
			key := ""
			if r.s[r.at] == '[' {
				r.at++
				switch k := r.value(deep + 1).(type) {
				case string:
					key = k
				case float64:
					key = strconv.FormatFloat(k, 'f', -1, 64)
				}
				r.space()
				if r.at < len(r.s) && r.s[r.at] == ']' {
					r.at++
				}
				r.space()
				if r.at < len(r.s) && r.s[r.at] == '=' {
					r.at++
				}
			} else if m := bareKey.FindString(r.s[r.at:min(len(r.s), r.at+60)]); m != "" {
				key = strings.TrimRight(m, " =")
				r.at += len(m)
			} else {
				n++
				key = strconv.Itoa(n)
			}
			t[key] = r.value(deep + 1)
		}
	}
	switch w := r.word(); w {
	case "true":
		return true
	case "false":
		return false
	default:
		if f, err := strconv.ParseFloat(w, 64); err == nil {
			return f
		}
	}
	return nil
}

// the value of one saved variable
func readLua(text, name string) any {
	for from := 0; ; {
		i := strings.Index(text[from:], name)
		if i < 0 {
			return nil
		}
		i += from
		from = i + len(name)
		if i > 0 && text[i-1] != '\n' {
			continue
		}
		r := &luaReader{s: text, at: from}
		r.space()
		if r.at < len(text) && text[r.at] == '=' {
			r.at++
			return r.value(0)
		}
	}
}

func dig(v any, path ...string) any {
	for _, p := range path {
		m, _ := v.(map[string]any)
		v = m[p]
	}
	return v
}
func str(v any, path ...string) string  { s, _ := dig(v, path...).(string); return s }
func num(v any, path ...string) float64 { f, _ := dig(v, path...).(float64); return f }
func arr(v any, path ...string) []any   { l, _ := dig(v, path...).([]any); return l }
