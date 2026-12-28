package main

import "os/exec"

func wowPlaces() []string {
	return []string{`C:\Program Files (x86)`, `C:\Program Files`, `C:\Games`, `C:\`, `D:\`, `D:\Games`, `D:\Program Files (x86)`, `E:\`, `E:\Games`}
}

func openBrowser(u string) { exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start() }

func standAlone() bool { return false }
