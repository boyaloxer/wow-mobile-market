// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func wowPlaces() []string {
	return []string{`C:\Program Files (x86)`, `C:\Program Files`, `C:\Games`, `C:\`, `D:\`, `D:\Games`, `D:\Program Files (x86)`, `E:\`, `E:\Games`}
}

// a window of its own, by Edge, which every Windows has; else the browser
func openBrowser(u string) {
	for _, p := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles")} {
		edge := filepath.Join(p, "Microsoft", "Edge", "Application", "msedge.exe")
		if _, err := os.Stat(edge); p != "" && err == nil && exec.Command(edge, "--app="+u, "--window-size=1240,800").Start() == nil {
			return
		}
	}
	exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start()
}

const canBoot = true

var canUpdate = true

const updateFile = "-Windows.zip"

const bootList, bootName = `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "Charging Dock"

func reg(arg ...string) error {
	c := exec.Command("reg", arg...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c.Run()
}

func startsWithComputer() bool { return reg("query", bootList, "/v", bootName) == nil }

// before 0.16 it stood in that list under its older name: who wanted that still does
func keepBoot() {
	const was = "WoW Mobile Phone Charger"
	if reg("query", bootList, "/v", was) == nil && startWithComputer(true) == nil {
		reg("delete", bootList, "/v", was, "/f")
	}
}

func startWithComputer(on bool) error { // Windows' own list for this user
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if !on {
		return reg("delete", bootList, "/v", bootName, "/f")
	}
	return reg("add", bootList, "/v", bootName, "/t", "REG_SZ", "/d", `"`+exe+`" -quiet`, "/f")
}

func standAlone() bool { return false }

func showFile(p string) { exec.Command("explorer", "/select,"+p).Start() }
