// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

// Warcraft Logs' API (v2), with the player's own key. https://www.warcraftlogs.com/v2-api-docs/warcraft/

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const wclHome = "https://forever.warcraftlogs.com"

type wcl struct {
	sync.Mutex
	base, id, secret, token string
	client                  *http.Client
	limit, spent            float64 // points in this hour
	reset                   time.Time
}

func newWcl(base string) *wcl {
	home, _ := url.Parse(base)
	return &wcl{base: base, client: &http.Client{Timeout: 100 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if r.URL.Host != home.Host || r.URL.Scheme != home.Scheme || len(via) > 3 { // the key goes nowhere else
			return errors.New("sent to another address")
		}
		return nil
	}}}
}

var errKey = errors.New("Warcraft Logs didn't accept the key")

// nothing that is shown or written may hold the key
func (w *wcl) clean(s string) string {
	for _, k := range []string{w.secret, w.token, w.id} {
		if k != "" {
			s = strings.ReplaceAll(s, k, "[key]")
		}
	}
	if len(s) > 200 {
		s = s[:200]
	}
	return s
}

func (w *wcl) send(req *http.Request) ([]byte, error) {
	req.Header.Set("User-Agent", agent)
	res, err := w.client.Do(req)
	if err != nil {
		return nil, errors.New("no connection to Warcraft Logs")
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 64<<20))
	switch {
	case res.StatusCode == 401 || res.StatusCode == 400 && strings.HasSuffix(req.URL.Path, "/oauth/token"):
		return nil, errKey
	case res.StatusCode == 429 || res.StatusCode == 403 || res.StatusCode == 503:
		wait := time.Hour
		if n, e := strconv.Atoi(res.Header.Get("Retry-After")); e == nil && n > 0 {
			wait = min(time.Duration(n)*time.Second, 24*time.Hour)
		}
		if res.StatusCode == 429 && time.Until(w.reset) > 0 {
			wait = time.Until(w.reset) + 5*time.Second
		}
		return nil, &blocked{fmt.Sprintf("Warcraft Logs asked the dock to wait (%d)", res.StatusCode), wait}
	case res.StatusCode != 200:
		return nil, fmt.Errorf("Warcraft Logs answered %d", res.StatusCode)
	case err != nil:
		return nil, errors.New("the connection to Warcraft Logs broke off")
	}
	return b, nil
}

func (w *wcl) login() error {
	if w.id == "" || w.secret == "" {
		return errKey
	}
	req, err := http.NewRequest("POST", w.base+"/oauth/token", strings.NewReader("grant_type=client_credentials"))
	if err != nil {
		return err
	}
	req.SetBasicAuth(w.id, w.secret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	b, err := w.send(req)
	if err != nil {
		return err
	}
	var t struct {
		Token string `json:"access_token"`
	}
	if json.Unmarshal(b, &t) != nil || t.Token == "" {
		return errKey
	}
	w.token = t.Token
	return nil
}

// asks a question. What part of it has an answer comes back; an error only when none has.
func (w *wcl) ask(query string, vars map[string]any) (map[string]any, error) {
	w.Lock()
	defer w.Unlock()
	fresh := w.token == ""
	if fresh {
		if err := w.login(); err != nil {
			return nil, err
		}
	}
	body, _ := json.Marshal(map[string]any{"query": strings.TrimSuffix(strings.TrimSpace(query), "}") + " rateLimitData { limitPerHour pointsSpentThisHour pointsResetIn } }", "variables": vars})
	try := func() ([]byte, error) {
		req, err := http.NewRequest("POST", w.base+"/api/v2/client", bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+w.token)
		req.Header.Set("Content-Type", "application/json")
		return w.send(req)
	}
	b, err := try()
	if err == errKey && !fresh { // a token lives for a while only
		if err = w.login(); err == nil {
			b, err = try()
		}
	}
	if err != nil {
		if err == errKey {
			w.token = ""
		}
		return nil, err
	}
	var out struct {
		Data   map[string]any `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if json.Unmarshal(b, &out) != nil {
		return nil, errors.New("Warcraft Logs' answer couldn't be read")
	}
	if l := dig(out.Data, "rateLimitData"); l != nil {
		w.limit, w.spent, w.reset = num(l, "limitPerHour"), num(l, "pointsSpentThisHour"), time.Now().Add(time.Duration(num(l, "pointsResetIn"))*time.Second)
	}
	some := false
	for k, v := range out.Data {
		some = some || v != nil && k != "rateLimitData"
	}
	if !some && len(out.Errors) > 0 {
		return nil, errors.New("Warcraft Logs said: " + w.clean(out.Errors[0].Message))
	}
	return out.Data, nil
}

// how much of this hour's points is used, 0 to 1
func (w *wcl) used() float64 {
	w.Lock()
	defer w.Unlock()
	if w.limit <= 0 || time.Now().After(w.reset) {
		return 0
	}
	return w.spent / w.limit
}
func (w *wcl) points() float64 {
	w.Lock()
	defer w.Unlock()
	return w.spent
}
