// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

// The log: what the dock did, for the player to look at and for finding out what went wrong. It is a plain text file, one line for
// each thing, and it is still there after the dock was closed. Never anything of the API key.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type note struct {
	At   int64
	Kind string // ok, info, game, warn, bad
	Text string
}

const notesShown, stamp = 250, "2006-01-02 15:04:05"

type journal struct {
	sync.Mutex
	path  string
	notes map[string][]note // of each app, the oldest first
}

func newJournal(dir string) *journal {
	j := &journal{path: filepath.Join(dir, "dock.log"), notes: map[string][]note{}}
	b, _ := os.ReadFile(j.path)
	for _, line := range strings.Split(string(b[max(0, len(b)-256<<10):]), "\n") {
		if len(line) < len(stamp)+3 {
			continue
		}
		t, err := time.ParseInLocation(stamp, line[:len(stamp)], time.Local)
		f := strings.SplitN(strings.TrimSpace(line[len(stamp):]), " ", 3)
		if err == nil && len(f) == 3 {
			j.keep(f[0], note{t.Unix(), f[1], f[2]})
		}
	}
	return j
}
func (j *journal) keep(app string, n note) {
	l := append(j.notes[app], n)
	j.notes[app] = l[max(0, len(l)-notesShown):]
}
func (j *journal) add(app, kind, f string, v ...any) {
	text := strings.Join(strings.Fields(fmt.Sprintf(f, v...)), " ")
	j.Lock()
	defer j.Unlock()
	t := time.Now()
	j.keep(app, note{t.Unix(), kind, text})
	if st, err := os.Stat(j.path); err == nil && st.Size() > 2<<20 { // the one before stays as well
		os.Rename(j.path, strings.TrimSuffix(j.path, ".log")+".old.log")
	}
	if w, err := os.OpenFile(j.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
		fmt.Fprintf(w, "%s %s %s %s\n", t.Format(stamp), app, kind, text)
		w.Close()
	}
}
func (j *journal) of(app string) []note {
	j.Lock()
	defer j.Unlock()
	return append([]note{}, j.notes[app]...)
}
func sentence(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
func took(d time.Duration) string { return fmt.Sprintf("%.1f s", d.Seconds()) }
func size(n int) string {
	if n < 1<<20 {
		return fmt.Sprintf("%d KB", (n+1023)>>10)
	}
	return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
}
func clock(t time.Time) string { return t.Format("3:04 PM") }
