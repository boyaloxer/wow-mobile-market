// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

// What is known about one auction house, and the file the addon reads.

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type item struct {
	Name           string
	Min, Price     int64 // the lowest buyout; the market value (the cheapest 15%)
	Median, Listed int64
	Change         float64 // in the last 24 hours, percent
	HasChange      bool
	PerDay, Rate   float64 // sold a day and percent sold, averages of the region; -1: not known
}
type day struct{ Min, Price, Listed int64 } // zeros: nothing was listed
type point struct{ T, P, Q int64 }
type recipe struct {
	Product  int
	Makes    float64
	Reagents [][2]float64
}

const hoursKept = 27

type store struct {
	House   string
	Updated int64 // when Blizzard published what we have
	Checked int64 // when we last asked for newer ones
	Items   map[int]*item
	Days    []int64
	Daily   map[int][]day
	DailyAt int64
	Hours   []int64 // the last scans we read ourselves
	Hourly  map[int][][2]int64
	Fine    map[int][]point // starred items: every hour of the last week
	FineAt  map[int]int64
	Recipes []recipe
	RecipAt int64
}

func newStore(house string) *store {
	return &store{House: house, Items: map[int]*item{}, Daily: map[int][]day{}, Hourly: map[int][][2]int64{}, Fine: map[int][]point{}, FineAt: map[int]int64{}}
}

func number(v any) (float64, bool) {
	f, ok := v.(float64)
	return f, ok && !math.IsNaN(f) && !math.IsInf(f, 0)
}
func copper(v any) int64 {
	if f, ok := number(v); ok && f > 0 && f < 1e13 {
		return int64(f + .5)
	}
	return 0
}

func (s *store) takeItems(a *itemsAnswer, updated int64) error {
	c, err := columns(a.Fields, "id", "bkey", "name", "minp", "mkt", "med", "qty")
	if err != nil {
		return err
	}
	opt := func(row []any, name string) (float64, bool) {
		if i, ok := c[name]; ok && i < len(row) {
			return number(row[i])
		}
		return 0, false
	}
	items := map[int]*item{}
	for _, row := range a.Rows {
		if len(row) < len(a.Fields) {
			continue
		}
		if k, _ := row[c["bkey"]].(string); k != "" { // "of the Bear" and the like
			continue
		}
		id, _ := number(row[c["id"]])
		name, _ := row[c["name"]].(string)
		it := &item{Name: name, Min: copper(row[c["minp"]]), Price: copper(row[c["mkt"]]), Median: copper(row[c["med"]]), Listed: copper(row[c["qty"]]), PerDay: -1, Rate: -1}
		if id < 1 || id > 1e8 || it.Price == 0 {
			continue
		}
		it.Change, it.HasChange = opt(row, "chg24")
		if v, ok := opt(row, "sold_per_day"); ok {
			it.PerDay = v
		}
		if v, ok := opt(row, "sale_rate"); ok {
			if v <= 1 { // a share, not a percentage
				v *= 100
			}
			it.Rate = v
		}
		items[int(id)] = it
	}
	if len(items) < 100 && len(items) < len(s.Items)/2 || len(items) == 0 {
		return errors.New("Umbral Market sent almost no items")
	}
	s.Items = items
	if updated > s.Updated {
		s.Updated = updated
		s.addHour(updated)
	}
	return nil
}

// this scan becomes the newest column of the hourly table; old ones fall out
func (s *store) addHour(t int64) {
	s.Hours = append(s.Hours, t)
	n := len(s.Hours)
	for id, it := range s.Items {
		h := s.Hourly[id]
		for len(h) < n-1 {
			h = append(h, [2]int64{})
		}
		s.Hourly[id] = append(h, [2]int64{it.Price, it.Listed})
	}
	drop := 0
	for drop < n && s.Hours[drop] < t-hoursKept*3600 {
		drop++
	}
	s.Hours = append([]int64(nil), s.Hours[drop:]...)
	for id, h := range s.Hourly {
		if len(h) < n || drop > 0 {
			for len(h) < n {
				h = append(h, [2]int64{})
			}
			h = append([][2]int64(nil), h[drop:]...)
		}
		alive := false
		for _, p := range h {
			alive = alive || p[0] > 0
		}
		if alive {
			s.Hourly[id] = h
		} else {
			delete(s.Hourly, id)
		}
	}
	for id, f := range s.Fine { // starred ones go on from here
		if it := s.Items[id]; it != nil {
			s.Fine[id] = append(f, point{t, it.Price, it.Listed})
		}
		for len(s.Fine[id]) > 0 && s.Fine[id][0].T < t-8*86400 {
			s.Fine[id] = s.Fine[id][1:]
		}
	}
}

func (s *store) takeHistory(a *historyAnswer) error {
	c, err := columns(a.Fields, "minp", "mkt", "qty")
	if err != nil {
		return err
	}
	if len(a.Days) == 0 || len(a.Days) > 400 || len(a.Items) == 0 {
		return errors.New("Umbral Market sent an empty history")
	}
	daily := map[int][]day{}
	for key, rows := range a.Items {
		id, err := strconv.Atoi(key)
		if err != nil || id < 1 || len(rows) != len(a.Days) {
			continue
		}
		list := make([]day, len(rows))
		for i, r := range rows {
			if len(r) >= len(a.Fields) {
				list[i] = day{copper(r[c["minp"]]), copper(r[c["mkt"]]), copper(r[c["qty"]])}
			}
		}
		daily[id] = list
	}
	s.Days, s.Daily, s.DailyAt = a.Days, daily, time.Now().Unix()
	return nil
}

func (s *store) takeFine(id int, a *pointsAnswer) error {
	c, err := columns(a.Fields, "ts", "mkt", "qty")
	if err != nil {
		return err
	}
	var list []point
	for _, r := range a.Points {
		if len(r) >= len(a.Fields) {
			if p := (point{int64(r[c["ts"]]), copper(r[c["mkt"]]), copper(r[c["qty"]])}); p.P > 0 && p.T > 0 {
				list = append(list, p)
			}
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].T < list[j].T })
	s.Fine[id], s.FineAt[id] = list, time.Now().Unix()
	return nil
}

func (s *store) takeRecipes(a *recipesAnswer) error {
	if len(a.Recipes) == 0 {
		return errors.New("Umbral Market sent no recipes")
	}
	s.Recipes = nil
	for _, r := range a.Recipes {
		if r.Product != nil && r.Qty > 0 && len(r.Reagents) > 0 {
			s.Recipes = append(s.Recipes, recipe{*r.Product, r.Qty, r.Reagents})
		}
	}
	s.RecipAt = time.Now().Unix()
	return nil
}

// what one of each item costs to make, by its cheapest recipe. Left out when a reagent isn't on the auction house.
func (s *store) costs() map[int]int64 {
	out := map[int]int64{}
	for _, r := range s.Recipes {
		sum := 0.0
		for _, g := range r.Reagents {
			it := s.Items[int(g[0])]
			if it == nil {
				sum = -1
				break
			}
			sum += float64(it.Price) * g[1]
		}
		if sum <= 0 {
			continue
		}
		if c := int64(sum/r.Makes + .5); out[r.Product] == 0 || c < out[r.Product] {
			out[r.Product] = c
		}
	}
	return out
}

func writeFile(path string, b []byte) error {
	tmp := path + ".new"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
func (s *store) save(path string) error {
	var b bytes.Buffer
	if err := gob.NewEncoder(&b).Encode(s); err != nil {
		return err
	}
	return writeFile(path, b.Bytes())
}
func loadStore(path, house string) *store {
	if b, err := os.ReadFile(path); err == nil {
		o := newStore(house)
		if gob.NewDecoder(bytes.NewReader(b)).Decode(o) == nil && o.House == house {
			return o
		}
	}
	return newStore(house)
}

// Lua runs what is in the file, so a name from the web is only ever text: no quotes, backslashes or control characters.
func luaText(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 32 || r == 127 || r == '"' || r == '\\' || r == '|' || r == 0xFFFD || b.Len() > 90 {
			continue
		}
		b.WriteRune(r)
	}
	return `"` + b.String() + `"`
}

const dataAddon = "WoWMobile_MarketData"

func (s *store) lua(h house) []byte {
	var b strings.Builder
	ids := make([]int, 0, len(s.Items))
	for id := range s.Items {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	list := func(v []int64) string {
		o := make([]string, len(v))
		for i, n := range v {
			o[i] = strconv.FormatInt(n, 10)
		}
		return strings.Join(o, ",")
	}
	// a row of numbers that ends at the newest column; empty places are unknown, and leading ones are left out
	row := func(key string, n int, at func(i int) int64) {
		from := 0
		for from < n && at(from) == 0 {
			from++
		}
		if from == n {
			return
		}
		b.WriteString("," + key + `="`)
		for i := from; i < n; i++ {
			if i > from {
				b.WriteByte(',')
			}
			if v := at(i); v != 0 {
				b.WriteString(strconv.FormatInt(v, 10))
			}
		}
		b.WriteByte('"')
	}
	fmt.Fprintf(&b, "-- Data by Umbral Market, https://umbralmarket.com/forever. Written by the Charging Dock (WoW Mobile Companion App).\nWoWMobile_MarketData = { v = 2, region = %s, ruleset = %s, faction = %s, at = %d,\ndays = {%s},\nhours = {%s},\nitems = {\n",
		luaText(h.Region), luaText(h.Ruleset), luaText(h.Faction), s.Updated, list(s.Days), list(s.Hours))
	costs := s.costs()
	nd, nh := len(s.Days), len(s.Hours)
	for _, id := range ids {
		it := s.Items[id]
		fmt.Fprintf(&b, "[%d]={n=%s,p=%d,m=%d,q=%d", id, luaText(it.Name), it.Price, it.Min, it.Listed)
		if it.HasChange && it.Change > -99 && math.Abs(it.Change) < 1e6 {
			fmt.Fprintf(&b, ",c=%.2f", it.Change)
		}
		if it.PerDay >= 0 && it.PerDay < 1e9 {
			fmt.Fprintf(&b, ",s=%.1f", it.PerDay)
		}
		if it.Rate >= 0 && it.Rate <= 100 {
			fmt.Fprintf(&b, ",r=%.0f", it.Rate)
		}
		if c := costs[id]; c > 0 {
			fmt.Fprintf(&b, ",k=%d", c)
		}
		if d := s.Daily[id]; len(d) == nd && nd > 0 {
			// the change since a week and a month ago, and since the first day: worked out here so the game needn't, for thousands of items
			for _, c := range []struct {
				key  string
				back int64
			}{{"c7", 7}, {"c30", 30}, {"ca", 0}} {
				var then int64
				if c.back == 0 {
					for i := 0; i < nd-1 && then == 0; i++ {
						then = d[i].Price
					}
				} else {
					best := (c.back + 3) / 6 * 86400 // how far off a known day may be
					best = max(best, 86400)
					for i := 0; i < nd-1; i++ {
						off := s.Days[i] + 43200 - (s.Updated - c.back*86400)
						if off < 0 {
							off = -off
						}
						if d[i].Price > 0 && off <= best {
							then, best = d[i].Price, off
						}
					}
				}
				if then > 0 {
					fmt.Fprintf(&b, ",%s=%.1f", c.key, (float64(it.Price)/float64(then)-1)*100)
				}
			}
			row("d", nd, func(i int) int64 { return d[i].Price })
			row("dq", nd, func(i int) int64 { return d[i].Listed })
			row("dl", nd, func(i int) int64 {
				if i < nd-31 {
					return 0
				}
				return d[i].Min
			})
		}
		if f := s.Fine[id]; len(f) > 1 {
			b.WriteString(`,w="`)
			for i, p := range f {
				if i > 0 {
					b.WriteByte(';')
				}
				fmt.Fprintf(&b, "%d,%d,%d", p.T, p.P, p.Q)
			}
			b.WriteByte('"')
		} else if o := s.Hourly[id]; len(o) == nh {
			row("h", nh, func(i int) int64 { return o[i][0] })
			row("hq", nh, func(i int) int64 { return o[i][1] })
		}
		b.WriteString("},\n")
	}
	b.WriteString("} }\n")
	return []byte(b.String())
}

func (s *store) export(addons string, h house) error {
	if st, err := os.Stat(addons); err != nil || !st.IsDir() || !strings.EqualFold(filepath.Base(addons), "AddOns") {
		return fmt.Errorf("there is no AddOns folder at %s", addons)
	}
	dir := filepath.Join(addons, dataAddon)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	// LoadOnDemand: the game reads the file only when the Market app is opened
	toc := "## Interface: 16001\n## Title: WoW Mobile: Market prices\n## Notes: Data by Umbral Market (umbralmarket.com/forever), written by the Charging Dock (WoW Mobile Companion App).\n## X-Website: https://umbralmarket.com/forever\n## Version: " + version + "\n## IconTexture: Interface\\AddOns\\WoWMobile_Market\\icon\n## LoadOnDemand: 1\n\nData.lua\n"
	if old, _ := os.ReadFile(filepath.Join(dir, dataAddon+".toc")); string(old) != toc {
		if err := writeFile(filepath.Join(dir, dataAddon+".toc"), []byte(toc)); err != nil {
			return err
		}
	}
	return writeFile(filepath.Join(dir, "Data.lua"), s.lua(h))
}

// The items starred in the phone, from the file the game saves on logout and /reload. It is only read.
var (
	luaNote  = regexp.MustCompile(`--[^\n]*`)
	marketAt = regexp.MustCompile(`\["market"\]\s*=\s*\{`)
	watchAt  = regexp.MustCompile(`\["watch"\]\s*=\s*\{([^{}]*)\}`)
	luaKey   = regexp.MustCompile(`\[\d+\]\s*=`)
	digits   = regexp.MustCompile(`\d+`)
)

func starred(text string) (ids []int) {
	text = luaNote.ReplaceAllString(text, "")
	at := marketAt.FindStringIndex(text)
	if at == nil {
		return nil
	}
	m := watchAt.FindStringSubmatch(text[at[1]:])
	if m == nil {
		return nil
	}
	for _, d := range digits.FindAllString(luaKey.ReplaceAllString(m[1], ""), 20) {
		if n, err := strconv.Atoi(d); err == nil && n > 0 {
			ids = append(ids, n)
		}
	}
	return ids
}

// the files the game saves the phone's data in, one for each account
func phoneData(addons string) []string {
	files, _ := filepath.Glob(filepath.Join(filepath.Dir(filepath.Dir(addons)), "WTF", "Account", "*", "SavedVariables", "WoWMobile.lua"))
	return files
}

var (
	serverAt = regexp.MustCompile(`\["server"\]\s*=\s*\{([^{}]*)\}`)
	field    = regexp.MustCompile(`\["(region|ruleset|faction|at)"\]\s*=\s*"?(\w+)"?`)
)

// where a character plays, from the phone's data, and when that was
func playing(text string) (h house, at int64) {
	for _, m := range serverAt.FindAllStringSubmatch(luaNote.ReplaceAllString(text, ""), -1) {
		f := map[string]string{}
		for _, x := range field.FindAllStringSubmatch(m[1], -1) {
			f[x[1]] = x[2]
		}
		n, _ := strconv.ParseInt(f["at"], 10, 64)
		if f["region"] != "" && f["ruleset"] != "" && f["faction"] != "" && n > at {
			h, at = house{f["region"], f["ruleset"], f["faction"]}, n
		}
	}
	return h, at
}
func readPlaying(addons string) (h house) { // of all accounts, the character played last
	var last int64
	for _, f := range phoneData(addons) {
		if b, err := os.ReadFile(f); err == nil {
			if x, at := playing(string(b)); at > last {
				h, last = x, at
			}
		}
	}
	return h
}

func readStars(addons string) (ids []int) {
	had := map[int]bool{}
	for _, f := range phoneData(addons) {
		if b, err := os.ReadFile(f); err == nil {
			for _, id := range starred(string(b)) {
				if !had[id] && len(ids) < 40 {
					had[id] = true
					ids = append(ids, id)
				}
			}
		}
	}
	return ids
}
