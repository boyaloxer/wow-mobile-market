// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// a slip in the page's script leaves the window empty
func TestPageScript(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no node")
	}
	_, s, _ := strings.Cut(pageHTML, "<script>")
	s, _, _ = strings.Cut(s, "</script>")
	f := filepath.Join(t.TempDir(), "page.js")
	os.WriteFile(f, []byte(s), 0o644)
	if out, err := exec.Command("node", "--check", f).CombinedOutput(); err != nil {
		t.Fatal(string(out[max(0, len(out)-300):]))
	}
}
