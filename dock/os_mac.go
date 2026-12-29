// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

//go:build !windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func wowPlaces() []string {
	at := []string{"/Applications", "/Applications/Games"}
	if h, err := os.UserHomeDir(); err == nil {
		at = append(at, filepath.Join(h, "Applications"), filepath.Join(h, "Games"))
	}
	more, _ := filepath.Glob("/Volumes/*") // WoW on another disk
	for _, v := range more {
		at = append(at, v, filepath.Join(v, "Applications"), filepath.Join(v, "Games"))
	}
	return at
}

func openBrowser(u string) { exec.Command("/usr/bin/open", u).Start() }

// Finder doesn't start an app that is still running, so a second double-click would do nothing. The app therefore starts the
// dock as a program of its own and is done: every double-click brings up the page. True: this was the app.
func standAlone() bool {
	if len(os.Args) > 1 && os.Args[1] == "-stay" {
		return false
	}
	me, err := os.Executable()
	if err != nil {
		return false
	}
	c := exec.Command(me, "-stay")
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return c.Start() == nil
}

const canBoot = false

var canUpdate = false // the page shows where to get it

const updateFile = "-Mac.zip"

func startWithComputer(bool) error { return nil }
func startsWithComputer() bool     { return false }
func keepBoot()                    {}

func showFile(p string) { exec.Command("/usr/bin/open", "-R", p).Start() }
