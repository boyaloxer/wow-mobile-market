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

func startsWithComputer() bool {
	c := exec.Command("reg", "query", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "WoW Mobile Phone Charger")
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c.Run() == nil
}

func startWithComputer(on bool) error { // Windows' own list for this user
	const list, name = `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "WoW Mobile Phone Charger"
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	c := exec.Command("reg", "add", list, "/v", name, "/t", "REG_SZ", "/d", `"`+exe+`" -quiet`, "/f")
	if !on {
		c = exec.Command("reg", "delete", list, "/v", name, "/f")
	}
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c.Run()
}

func standAlone() bool { return false }

func showFile(p string) { exec.Command("explorer", "/select,"+p).Start() }
