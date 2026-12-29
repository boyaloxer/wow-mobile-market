// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

// Umbral Market's price API: made for tools like this one, no key. https://umbralmarket.com/forever/developers
// Its terms, as kept here: one request per auction house an hour, whole houses instead of single items, a User-Agent that
// names the tool, "Data by Umbral Market" wherever prices show, and the data isn't passed on (every player's dock asks
// for its own).

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const agent = "WoWMobileChargingDock/" + version + " (brings World of Warcraft addons their data)"

type site struct {
	base   string
	client *http.Client
	count  func() // called for every request
}

// blocked: we are asked to stay away for a while
type blocked struct {
	why  string
	wait time.Duration
}

func (b *blocked) Error() string { return b.why }

func newSite(base string) *site {
	home, _ := url.Parse(base)
	return &site{base: base, count: func() {}, client: &http.Client{Timeout: 90 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if r.URL.Host != home.Host || r.URL.Scheme != home.Scheme || len(via) > 3 {
			return errors.New("Umbral Market sent the dock to another address")
		}
		return nil
	}}}
}

func (s *site) get(path string, into any) error {
	req, err := http.NewRequest("GET", s.base+"/api/forever/v1"+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", agent)
	s.count()
	res, err := s.client.Do(req) // asks for gzip by itself
	if err != nil {
		return errors.New("no connection to Umbral Market")
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == 429 || res.StatusCode == 403 || res.StatusCode == 503:
		wait := time.Hour
		if res.StatusCode == 403 {
			wait = 6 * time.Hour
		}
		if n, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && n > 0 {
			wait = max(wait, min(time.Duration(n)*time.Second, 7*24*time.Hour))
		}
		return &blocked{fmt.Sprintf("Umbral Market asked the dock to wait (%d)", res.StatusCode), wait}
	case res.StatusCode != 200:
		return fmt.Errorf("Umbral Market answered %d", res.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 128<<20)).Decode(into); err != nil {
		return errors.New("Umbral Market's answer couldn't be read")
	}
	return nil
}

type housesAnswer struct {
	Sets []struct {
		Set     string         `json:"set"`
		Ruleset string         `json:"ruleset"`
		Houses  map[string]int `json:"houses"`
		Empty   bool           `json:"empty"`
	} `json:"sets"`
	Updated int64 `json:"updated"`
}
type itemsAnswer struct {
	Fields []string `json:"fields"`
	Rows   [][]any  `json:"rows"`
}
type historyAnswer struct {
	Days   []int64                `json:"days"`
	Fields []string               `json:"fields"`
	Items  map[string][][]float64 `json:"items"`
}
type pointsAnswer struct {
	Fields []string    `json:"fields"`
	Points [][]float64 `json:"points"`
	Res    string      `json:"res"`
}
type recipesAnswer struct {
	Recipes []struct {
		Product  *int         `json:"product"`
		Qty      float64      `json:"qty"`
		Reagents [][2]float64 `json:"reagents"`
	} `json:"recipes"`
}

func columns(fields []string, need ...string) (map[string]int, error) {
	at := map[string]int{}
	for i, f := range fields {
		at[f] = i
	}
	for _, n := range need {
		if _, ok := at[n]; !ok {
			return nil, fmt.Errorf("Umbral Market's answer has changed (no %s): the dock needs an update", n)
		}
	}
	return at, nil
}
