// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

// The dock updates itself: once a day it asks GitHub for the newest release. With the player's click (or by itself, if they chose that)
// it downloads the program, checks it against the release's checksums, puts it in the place of this one and starts it. The new one then
// takes over from this one, as it does when somebody opens it by hand (takeOver in main.go).

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	releases  = "https://api.github.com/repos/boyaloxer/wow-mobile-charging-dock/releases/latest"
	aDownload = 100 << 20 // no more than this is read
)

type updater struct {
	sync.Mutex
	a       *app
	from    string // where the newest release is described
	exe     string // the file to replace
	suffix  string // which download is for this system
	start   func(exe string) error
	client  *http.Client
	found   string // a newer version; "" when there is none
	page    string // its page, for getting it by hand
	pack    string // its download, and the checksums
	sums    string
	working bool
	bad     string
}

type updateView struct {
	Found, Page, Bad string
	Working, Can     bool
}

func newUpdater(a *app) *updater {
	exe, _ := os.Executable()
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	u := &updater{a: a, from: releases, exe: exe, suffix: updateFile, client: &http.Client{Timeout: 5 * time.Minute}}
	u.client.CheckRedirect = func(r *http.Request, via []*http.Request) error {
		if len(via) > 5 || !u.trusted(r.URL) {
			return errors.New("the download led somewhere else")
		}
		return nil
	}
	u.start = func(exe string) error { return exec.Command(exe, "-quiet").Start() } // (the open window loads itself again)
	return u
}

// only GitHub, and only encrypted. (Tests have a server of their own.)
func (u *updater) trusted(at *url.URL) bool {
	if home, err := url.Parse(u.from); err == nil && u.from != releases {
		return at.Host == home.Host
	}
	h := at.Hostname()
	return at.Scheme == "https" && (h == "github.com" || strings.HasSuffix(h, ".github.com") || strings.HasSuffix(h, ".githubusercontent.com"))
}

var errNone = errors.New("nothing there")

func (u *updater) get(at string, most int64) ([]byte, error) {
	where, err := url.Parse(at)
	if err != nil || !u.trusted(where) {
		return nil, errors.New("the download isn't on GitHub")
	}
	req, err := http.NewRequest("GET", at, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", agent)
	res, err := u.client.Do(req)
	if err != nil {
		return nil, errors.New("no connection to GitHub")
	}
	defer res.Body.Close()
	if res.StatusCode == 404 {
		return nil, errNone
	}
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub answered %d", res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, most+1))
	if err != nil {
		return nil, errors.New("the connection broke off")
	}
	if int64(len(b)) > most {
		return nil, errors.New("the download is far too large")
	}
	return b, nil
}

var tagged = regexp.MustCompile(`^v?(\d+\.\d+)$`)

// is there a newer one?
func (u *updater) look() error {
	b, err := u.get(u.from, 4<<20)
	if errors.Is(err, errNone) {
		return nil // no release yet
	}
	if err != nil {
		return err
	}
	var r struct {
		Tag    string `json:"tag_name"`
		Page   string `json:"html_url"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if json.Unmarshal(b, &r) != nil {
		return errors.New("GitHub's answer couldn't be read")
	}
	m := tagged.FindStringSubmatch(r.Tag)
	if m == nil || !newer(m[1], version) {
		u.Lock()
		u.found = ""
		u.Unlock()
		return nil
	}
	var pack, sums string
	for _, x := range r.Assets {
		if strings.HasSuffix(x.Name, u.suffix) {
			pack = x.URL
		} else if x.Name == "checksums.txt" {
			sums = x.URL
		}
	}
	if pack == "" || sums == "" { // still being uploaded
		return nil
	}
	u.Lock()
	fresh := u.found != m[1]
	u.found, u.page, u.pack, u.sums, u.bad = m[1], r.Page, pack, sums, ""
	u.Unlock()
	if fresh {
		u.a.j.add("market", "info", "Version %s of the Charging Dock is out.", m[1])
	}
	return nil
}

// downloads it, checks it, puts it in place and starts it
func (u *updater) install() error {
	u.Lock()
	if u.working || u.found == "" {
		u.Unlock()
		return nil
	}
	u.working, u.bad = true, ""
	found, pack, sums := u.found, u.pack, u.sums
	u.Unlock()
	err := u.replace(found, pack, sums)
	u.Lock()
	u.working = false
	if err != nil {
		u.bad = err.Error()
	}
	u.Unlock()
	if err != nil {
		u.a.j.add("market", "bad", "The update to %s didn't work: %s.", found, err)
	}
	return err
}

func (u *updater) replace(found, pack, sums string) error {
	if !canUpdate {
		return errors.New("here a new version has to be downloaded by hand")
	}
	list, err := u.get(sums, 1<<20)
	if err != nil {
		return err
	}
	b, err := u.get(pack, aDownload)
	if err != nil {
		return err
	}
	name, sum := pack[strings.LastIndex(pack, "/")+1:], sha256.Sum256(b)
	right := false
	for _, line := range strings.Split(string(list), "\n") {
		if f := strings.Fields(line); len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			right = strings.EqualFold(f[0], hex.EncodeToString(sum[:]))
		}
	}
	if !right {
		return errors.New("the download isn't what it should be, so it wasn't used")
	}
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return errors.New("the download can't be opened")
	}
	var program []byte
	for _, f := range z.File {
		if strings.HasSuffix(f.Name, ".exe") && !strings.ContainsAny(f.Name, `/\`) && f.UncompressedSize64 < aDownload {
			r, err := f.Open()
			if err != nil {
				return err
			}
			program, err = io.ReadAll(io.LimitReader(r, aDownload))
			r.Close()
			if err != nil {
				return errors.New("the download can't be opened")
			}
		}
	}
	if !bytes.HasPrefix(program, []byte("MZ")) {
		return errors.New("there is no program in the download")
	}
	// Windows lets a running program be renamed, but not overwritten
	fresh, was := u.exe+".new", u.exe+".old"
	if err := os.WriteFile(fresh, program, 0o755); err != nil {
		os.Remove(fresh)
		return errors.New("the dock may not change files in its own folder")
	}
	os.Remove(was)
	if err := os.Rename(u.exe, was); err != nil {
		os.Remove(fresh)
		return errors.New("the dock may not change files in its own folder")
	}
	if err := os.Rename(fresh, u.exe); err != nil {
		os.Rename(was, u.exe)
		os.Remove(fresh)
		return errors.New("the new version couldn't be put in place")
	}
	if err := u.start(u.exe); err != nil { // then this one stays
		os.Remove(u.exe)
		os.Rename(was, u.exe)
		return errors.New("the new version didn't start")
	}
	u.a.j.add("market", "ok", "Updated from %s to %s.", version, found)
	return nil
}

func (u *updater) run() {
	time.Sleep(20 * time.Second)
	os.Remove(u.exe + ".old") // of the update before
	for {
		u.a.Lock()
		paused, auto := u.a.set.Paused, u.a.set.AutoUpdate
		u.a.Unlock()
		if !paused && u.look() == nil && auto && canUpdate {
			u.install()
		}
		time.Sleep(24 * time.Hour)
	}
}

func (u *updater) view() updateView {
	u.Lock()
	defer u.Unlock()
	return updateView{Found: u.found, Page: u.page, Bad: u.bad, Working: u.working, Can: canUpdate}
}
