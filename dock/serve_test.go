// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"net/http"
	"os"
	"testing"
	"time"
)

// SERVE=1 go test -run TestServe: the page to look at, with the pretended Warcraft Logs behind it (key: my-id, my-secret)
func TestServe(t *testing.T) {
	if os.Getenv("SERVE") == "" {
		t.Skip()
	}
	a, l, phone := logsAt(t, newFakeWcl(t))
	a.set.LogsOn, a.runID, a.set.House = false, "x", house{"us", "pvp", "alliance"}
	who := "Ana Bell"
	if os.Getenv("WCL_SAMPLE") != "" {
		who = os.Getenv("WCL_WHO")
	}
	phone("", `["name"] = "`+who+`",`)
	go l.run()
	s := &http.Server{Addr: "127.0.0.1:47999", Handler: a.handler("127.0.0.1:47999", "k", func() {})}
	go s.ListenAndServe()
	time.Sleep(100 * time.Second)
	s.Close()
}
