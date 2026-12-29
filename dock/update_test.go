// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdate(t *testing.T) {
	was := canUpdate
	canUpdate = true
	defer func() { canUpdate = was }()
	pack := func(name, inside string) []byte {
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		w, _ := z.Create(name)
		w.Write([]byte(inside))
		z.Close()
		return b.Bytes()
	}
	const file = "Charging-Dock-9.1-Windows.zip"
	tag, body, sum := "v9.1", pack("Charging Dock.exe", "MZ the new one"), ""
	var s *httptest.Server
	s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			if tag == "" {
				http.NotFound(w, r)
				return
			}
			fmt.Fprintf(w, `{"tag_name":%q,"html_url":"https://github.com/x","assets":[{"name":%q,"browser_download_url":"%s/%s"},{"name":"checksums.txt","browser_download_url":"%s/checksums.txt"}]}`, tag, file, s.URL, file, s.URL)
		case "/" + file:
			w.Write(body)
		case "/checksums.txt":
			if sum == "" {
				fmt.Fprintf(w, "%x  %s\n", sha256.Sum256(body), file)
			} else {
				fmt.Fprintf(w, "%s  %s\n", sum, file)
			}
		}
	}))
	defer s.Close()
	a := newApp(t.TempDir(), "http://127.0.0.1:1")
	u := a.update
	u.from, u.suffix, u.exe = s.URL+"/latest", "-Windows.zip", filepath.Join(t.TempDir(), "Dock.exe")
	started := 0
	u.start = func(string) error { started++; return nil }
	is := func(want string) {
		t.Helper()
		if b, _ := os.ReadFile(u.exe); string(b) != want {
			t.Fatalf("the program is %q, not %q", b, want)
		}
		if _, err := os.Stat(u.exe + ".new"); err == nil {
			t.Fatal("left something behind")
		}
	}
	os.WriteFile(u.exe, []byte("MZ this one"), 0o755)

	for _, none := range []string{"", "v" + version, "v0.1", "nightly"} { // no release, the same, an older, something else
		if tag = none; u.look() != nil || u.view().Found != "" {
			t.Fatal("found an update in", none)
		}
	}
	tag = "v9.1"
	if err := u.look(); err != nil || u.view().Found != "9.1" {
		t.Fatal("not found", err)
	}
	sum = strings.Repeat("0", 64)
	if u.install() == nil || started != 0 || u.view().Bad == "" {
		t.Fatal("used a download with the wrong sum")
	}
	is("MZ this one")
	sum = ""
	for _, bad := range [][]byte{[]byte("no zip"), pack("readme.txt", "x"), pack("a.exe", "no program"), pack("../a.exe", "MZ outside")} {
		if body = bad; u.install() == nil {
			t.Fatal("used a broken download")
		}
		is("MZ this one")
	}
	body = pack("Charging Dock.exe", "MZ the new one")
	u.start = func(string) error { return errors.New("no") }
	if u.install() == nil {
		t.Fatal("the new one didn't start")
	}
	is("MZ this one")
	u.start = func(string) error { started++; return nil }
	if err := u.install(); err != nil || started != 1 {
		t.Fatal(err)
	}
	is("MZ the new one")
	if b, _ := os.ReadFile(u.exe + ".old"); string(b) != "MZ this one" {
		t.Fatal("the older one isn't kept until the next start")
	}
	// the real one trusts GitHub only
	r := newUpdater(a)
	for _, x := range []string{"http://github.com/a", "https://github.com.evil.example/a", "https://evil.example/a", "https://notgithub.com/a"} {
		if _, err := r.get(x, 10); err == nil || !strings.Contains(err.Error(), "isn't on GitHub") {
			t.Fatal("went to", x)
		}
	}
}
