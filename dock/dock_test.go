// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type fake struct {
	*httptest.Server
	hits    []string
	updated int64
	answer  func(w http.ResponseWriter, r *http.Request) bool
}

// answers in the documented form (developers.txt, openapi.json, the examples on GitHub), as big as the real thing
func newFake(t *testing.T, many int) *fake {
	f := &fake{updated: time.Now().Unix() - 1200}
	price := func(id int, ago float64) float64 { return math.Round(60000 * (1 + .3*math.Sin(ago/90+float64(id)))) }
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.hits = append(f.hits, r.URL.RequestURI())
		if !strings.HasPrefix(r.UserAgent(), "WoWMobileChargingDock/") {
			t.Error("doesn't name itself:", r.UserAgent())
		}
		if f.answer != nil && f.answer(w, r) {
			return
		}
		q, out := r.URL.Query(), map[string]any{"credit": "Data by Umbral Market"}
		switch strings.TrimPrefix(r.URL.Path, "/api/forever/v1") {
		case "/houses":
			out["updated"] = f.updated
			out["sets"] = []any{map[string]any{"set": "A", "ruleset": "pvp", "label": "PvP", "houses": map[string]int{"alliance": 110, "horde": 111, "neutral": 112}}, map[string]any{"set": "B", "ruleset": "normal", "label": "PvE", "houses": map[string]int{"alliance": 113}}, map[string]any{"set": "C", "ruleset": "", "empty": true, "houses": map[string]int{}}}
		case "/items":
			if q.Get("set") != "A" || q.Get("faction") != "alliance" || q.Get("region") != "us" {
				t.Error("the wrong house:", r.URL)
			}
			out["fields"] = []string{"id", "bkey", "sfx", "name", "q", "icon", "cls", "sub", "ilvl", "req", "minp", "mkt", "med", "qty", "n", "chg24", "inv", "sold_per_day", "sale_rate", "avg_sale"}
			rows := []any{
				[]any{13468, "", "", "Black Lotus", 2, "x", 7, 9, 60, 0, 60000, 60040, 61050, 666, 167, 3.2, 0, 468, .71, 94400},
				[]any{13510, "", "", "Flask of the Titans", 1, "x", 0, 3, 60, 0, 150000, 154000, 155000, 80, 20, nil, 0, nil, nil, nil},
				[]any{13463, "", "", `Dream"] = os.exit() --\foil`, 1, "x", 7, 9, 54, 0, 3819, 3825, 3900, 12939, 357, -1.6, 0, 6542, .8, 4000},
				[]any{13468, "1482:5", "of the Bear", "Black Lotus", 2, "x", 7, 9, 60, 0, 1, 1, 1, 1, 1, 0, 0, 0, 0, 0}}
			for i := 0; i < many; i++ {
				rows = append(rows, []any{20000 + i, "", "", fmt.Sprintf("Item number %d", i), 2, "x", 4, 2, 60, 0, price(i, 0) - 500, price(i, 0), price(i, 0), 40, 9, 1.5, 0, 3, .4, 1})
			}
			for i := 0; i < many*3; i++ {
				rows = append(rows, []any{20000 + i%many, fmt.Sprint(i), "of the Owl", "Suffixed", 2, "x", 4, 2, 60, 0, 1, 1, 1, 1, 1, 0, 0, 0, 0, 0})
			}
			out["rows"] = rows
		case "/history":
			if q.Get("house") != "110" {
				t.Error("history of the wrong house")
			}
			days, items := []int64{}, map[string]any{}
			today := time.Now().Unix() / 86400 * 86400
			for d := 47; d >= 0; d-- {
				days = append(days, today-int64(d)*86400)
			}
			line := func(id int) []any {
				l := []any{}
				for d := 47; d >= 0; d-- {
					if id == 13510 && d%5 == 0 {
						l = append(l, nil)
						continue
					}
					l = append(l, []any{price(id, float64(d*24)) - 700, price(id, float64(d*24)), price(id, float64(d*24)), 500 + d})
				}
				return l
			}
			items["13468"], items["13510"] = line(13468), line(13510)
			for i := 0; i < many; i++ {
				items[fmt.Sprint(20000+i)] = line(20000 + i)
			}
			out["days"], out["fields"], out["items"] = days, []string{"minp", "mkt", "med", "qty"}, items
		case "/history/13468":
			pts := []any{}
			for h := 167; h >= 0; h-- {
				pts = append(pts, []any{f.updated - int64(h)*3600, price(13468, float64(h)) - 300, price(13468, float64(h)), 1, 700 + h})
			}
			out["fields"], out["points"], out["res"] = []string{"ts", "minp", "mkt", "med", "qty"}, pts, "1h"
		case "/recipes":
			out["recipes"] = []any{map[string]any{"product": 13510, "qty": 1, "reagents": []any{[]any{13468, 1}, []any{13463, 10}}}, map[string]any{"product": 13510, "qty": 1, "reagents": []any{[]any{999, 1}}}, map[string]any{"product": nil, "qty": 1, "reagents": []any{[]any{13463, 1}}}}
		default:
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(out)
	}))
	t.Cleanup(f.Close)
	return f
}

func ready(t *testing.T, base string) *app {
	dir := t.TempDir()
	addons := filepath.Join(dir, "Interface", "AddOns")
	os.MkdirAll(addons, 0o755)
	acc := filepath.Join(dir, "WTF", "Account", "ME", "SavedVariables")
	os.MkdirAll(acc, 0o755)
	os.WriteFile(filepath.Join(acc, "WoWMobile.lua"), []byte("WoWMobileDB = {\n[\"apps\"] = {\n[\"camera\"] = {\n[\"watch\"] = {\n1, -- [1]\n},\n},\n[\"market\"] = {\n[\"range\"] = \"1W\",\n[\"watch\"] = {\n13468, -- [1]\n99999, -- [2]\n},\n},\n},\n}\n"), 0o644)
	a := newApp(dir, base)
	a.set.AddOns = addons
	a.set.House = house{"us", "pvp", "alliance"}
	a.store = loadStore(a.storePath(), a.set.House.path())
	a.saveSettings()
	return a
}

// the player logs out, on this kind of character
func (a *app) played(account, region, ruleset, faction string, at int) {
	d := filepath.Join(filepath.Dir(filepath.Dir(a.set.AddOns)), "WTF", "Account", account, "SavedVariables")
	os.MkdirAll(d, 0o755)
	os.WriteFile(filepath.Join(d, "WoWMobile.lua"), []byte(fmt.Sprintf("WoWMobileDB = {\r\n[\"server\"] = {\r\n[\"region\"] = \"%s\",\r\n[\"ruleset\"] = \"%s\",\r\n[\"at\"] = %d,\r\n[\"faction\"] = \"%s\",\r\n},\r\n[\"apps\"] = {\r\n[\"other\"] = {\r\n[\"server\"] = {\r\n[\"name\"] = \"x\",\r\n},\r\n},\r\n},\r\n}\r\n", region, ruleset, at, faction)), 0o644)
}

func TestFollows(t *testing.T) {
	f := newFake(t, 50)
	a := ready(t, f.URL)
	if a.follow() {
		t.Error("nothing is known yet")
	}
	a.played("ME", "us", "pvp", "alliance", 100)
	if a.follow() {
		t.Error("the same house")
	}
	a.step()
	if a.state != "" || len(a.store.Items) == 0 {
		t.Fatal(a.why)
	}
	n := len(f.hits)
	a.played("TWO", "eu", "rppvp", "horde", 200) // another account, later
	if !a.follow() || a.set.House != (house{"eu", "rppvp", "horde"}) || len(a.store.Items) != 0 || len(a.store.Recipes) == 0 {
		t.Error("didn't go along", a.set.House)
	}
	a.played("ME", "us", "pvp", "alliance", 300)
	if !a.follow() || len(a.store.Items) == 0 {
		t.Error("the prices it had are gone")
	}
	if w := a.step(); len(f.hits) != n || w > 25*time.Minute || a.state != "" {
		t.Error("asked for the same prices twice", f.hits[n:], w)
	}
	b, _ := os.ReadFile(filepath.Join(a.set.AddOns, dataAddon, "Data.lua"))
	if !strings.Contains(string(b[:300]), `ruleset = "pvp"`) {
		t.Error("the game still has the other house")
	}
	a.played("ME", "us", "hardcore", "alliance", 400) // not covered
	if a.follow() || a.view().Covered || a.view().Seen != "US Hardcore Alliance" {
		t.Error("followed to nowhere")
	}
	a.played("ME", "eu", "normal", "horde", 500)
	a.change(map[string]any{"follow": false})
	if a.follow() || a.set.House.Region != "us" {
		t.Error("followed though it shouldn't")
	}
	if a.change(map[string]any{"follow": true}); a.set.House != (house{"eu", "normal", "horde"}) {
		t.Error("doesn't go along at once")
	}
}

func TestNoGuess(t *testing.T) {
	f := newFake(t, 50)
	a := newApp(t.TempDir(), f.URL)
	if a.step(); len(f.hits) != 0 || a.state != "choose" {
		t.Error("read a house nobody chose", f.hits)
	}
	if a.change(map[string]any{"region": "eu"}) == nil {
		t.Error("half a house")
	}
	if err := a.change(map[string]any{"region": "us", "ruleset": "pvp", "faction": "alliance"}); err != nil {
		t.Error(err)
	}
	if a.step(); len(f.hits) == 0 || a.state != "" {
		t.Error(a.state, a.why)
	}
}

func TestOldPricesAreKept(t *testing.T) {
	f := newFake(t, 50)
	a := ready(t, f.URL)
	a.step()
	os.Rename(a.storePath(), filepath.Join(a.dir, "prices.dat"))
	if b := newApp(a.dir, f.URL); len(b.store.Items) == 0 {
		t.Error("lost")
	}
}

func TestRound(t *testing.T) {
	f := newFake(t, 7500)
	f.updated -= 54 * 3600
	a := ready(t, f.URL)
	wait := a.step()
	if a.state != "" {
		t.Fatal(a.why)
	}
	if len(f.hits) != 5 { // houses, items, history, recipes, one starred item
		t.Error(f.hits)
	}
	if wait < 25*time.Minute || wait > 76*time.Minute {
		t.Error("next round in", wait)
	}
	it := a.store.Items[13468]
	if it.Price != 60040 || it.Listed != 666 || it.Rate != 71 {
		t.Errorf("%+v", it)
	}
	if c := a.store.costs()[13510]; c != 60040+38250 {
		t.Error("cost to craft:", c)
	}
	if a.store.Items[13510].HasChange || a.store.Items[13510].PerDay != -1 {
		t.Error("something unknown became a number")
	}
	b, err := os.ReadFile(filepath.Join(a.set.AddOns, dataAddon, "Data.lua"))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d items, file %.1f MB", len(a.store.Items), float64(len(b))/1e6)
	if strings.Contains(string(b), `\`) || strings.Contains(string(b), `"] =`) {
		t.Error("a name got out of its quotes")
	}

	// nothing new: one small request. An hour later: two. Never the big ones again.
	f.hits, a.store.Checked = nil, 0
	a.step()
	if len(f.hits) != 1 {
		t.Error("nothing new:", f.hits)
	}
	for h := 0; h < 30; h++ {
		f.hits, f.updated, a.store.Checked = nil, f.updated+3600, 0
		if a.step(); len(f.hits) != 2 {
			t.Error("an hour later:", f.hits)
		}
	}
	if n := len(a.store.Hours); n < 26 || n > 29 {
		t.Error("hours kept:", n)
	}
	for id, h := range a.store.Hourly {
		if len(h) != len(a.store.Hours) {
			t.Fatal("columns don't line up", id)
		}
	}
	if n := len(a.store.Fine[13468]); n < 180 || n > 200 {
		t.Error("a starred item's week:", n)
	}
	// the computer was off for a day: the starred item's hours are asked for again
	f.hits, f.updated, a.store.Checked = nil, f.updated+86400, 0
	if a.step(); len(f.hits) != 3 || !strings.Contains(f.hits[2], "/history/13468") {
		t.Error("after a gap:", f.hits)
	}
	b, _ = os.ReadFile(filepath.Join(a.set.AddOns, dataAddon, "Data.lua"))
	t.Logf("later: %.1f MB", float64(len(b))/1e6)
	os.WriteFile("/tmp/Data.lua", b, 0o644)
	if again := loadStore(a.storePath(), a.set.House.path()); len(again.Items) != len(a.store.Items) || len(again.Days) != 48 {
		t.Error("not kept")
	}
	if other := loadStore(a.storePath(), "eu/pvp/horde"); len(other.Items) != 0 {
		t.Error("prices of another house")
	}
}

func TestStopsWhenAsked(t *testing.T) {
	for code, least := range map[int]time.Duration{403: 5 * time.Hour, 429: 2 * time.Hour, 503: 50 * time.Minute} {
		f := newFake(t, 200)
		f.answer = func(w http.ResponseWriter, r *http.Request) bool {
			if code == 429 {
				w.Header().Set("Retry-After", "7200")
			}
			w.WriteHeader(code)
			return true
		}
		a := ready(t, f.URL)
		if w := a.step(); w < least || a.state != "blocked" {
			t.Error(code, w, a.state)
		}
		a.step()
		b := newApp(a.dir, f.URL) // closed and started again
		b.step()
		if len(f.hits) != 1 {
			t.Error("asked again too soon", f.hits)
		}
	}
}

func TestTrouble(t *testing.T) {
	f := newFake(t, 200)
	a := ready(t, f.URL)
	a.step()
	f.updated, a.store.Checked = f.updated+3600, 0
	f.answer = func(w http.ResponseWriter, r *http.Request) bool {
		if strings.HasPrefix(r.URL.Path, "/api/forever/v1/items") {
			fmt.Fprint(w, `{"fields":["id","something"],"rows":[]}`)
			return true
		}
		return false
	}
	w1, w2 := a.step(), a.step()
	if a.state != "trouble" || w2 <= w1 || len(a.store.Items) != 203 {
		t.Error(a.state, w1, w2, len(a.store.Items))
	}
	f.answer = nil
	if a.step(); a.state != "" {
		t.Error(a.why)
	}
}

func TestPageIsPrivate(t *testing.T) {
	a := ready(t, "http://127.0.0.1:1")
	h := a.handler("127.0.0.1:47616", "k", func() {})
	try := func(method, host, path, key, body string) int {
		r := httptest.NewRequest(method, "http://"+host+path, strings.NewReader(body))
		r.Header.Set("X-Key", key)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if try("GET", "evil.com", "/state", "", "") != 403 || try("POST", "127.0.0.1:47616", "/set", "", `{}`) != 403 || try("GET", "127.0.0.1:47616", "/", "", "") != 200 || try("GET", "127.0.0.1:47616", "/state", "", "") != 200 {
		t.Error("open to others")
	}
	if try("POST", "127.0.0.1:47616", "/set", "k", `{"region":"../x"}`) != 400 || try("POST", "127.0.0.1:47616", "/set", "k", `{"addons":"/etc"}`) != 400 {
		t.Error("takes anything")
	}
	if try("POST", "127.0.0.1:47616", "/set", "k", `{"region":"eu","ruleset":"rp","faction":"horde"}`) != 200 || a.set.House != (house{"eu", "rp", "horde"}) {
		t.Error("settings")
	}
}

func TestTellsWhatIsGoingOn(t *testing.T) {
	f := newFake(t, 50)
	a := ready(t, f.URL)
	var doing []string
	f.answer = func(w http.ResponseWriter, r *http.Request) bool {
		doing = append(doing, a.view().Doing) // the page can ask in the middle of it
		return false
	}
	a.step()
	if len(doing) != 5 || doing[1] != "Getting the prices" || a.view().Doing != "" {
		t.Error(doing)
	}
	v := a.view()
	if v.Phone || v.Market || v.Made == 0 || v.Wrote == 0 || v.Saved == 0 {
		t.Errorf("%+v", v)
	}
	for _, n := range []string{"WoWMobile", "WoWMobile_Market"} {
		os.MkdirAll(filepath.Join(a.set.AddOns, n), 0o755)
		os.WriteFile(filepath.Join(a.set.AddOns, n, n+".toc"), nil, 0o644)
	}
	if v = a.view(); !v.Phone || !v.Market {
		t.Error("the addons are there")
	}
}

func TestNewVersionTakesOver(t *testing.T) {
	a := ready(t, "http://127.0.0.1:1")
	quit := 0
	s := httptest.NewServer(nil)
	defer s.Close()
	s.Config.Handler = a.handler(strings.TrimPrefix(s.URL, "http://"), "ab12", func() { quit++ })
	if takeOver(s.URL, version) || quit != 0 {
		t.Error("the same version was thrown out")
	}
	if !takeOver(s.URL, "9.0") || quit != 1 {
		t.Error("an old version stayed")
	}
	if newer("0.4", "0.5") || !newer("0.10", "0.9") || !newer("1.0", "0.9") {
		t.Error("versions")
	}
}

func TestOldNames(t *testing.T) {
	conf := t.TempDir()
	os.MkdirAll(filepath.Join(conf, "WoWMobilePhoneCharger"), 0o755)
	os.WriteFile(filepath.Join(conf, "WoWMobilePhoneCharger", "settings.json"), []byte("{}"), 0o644)
	dir := settingsDir(conf)
	if _, err := os.Stat(filepath.Join(dir, "settings.json")); err != nil || filepath.Base(dir) != "WoWMobileChargingDock" {
		t.Fatal("the settings didn't come along", dir, err)
	}
	if settingsDir(conf) != dir || filepath.Base(settingsDir(t.TempDir())) != "WoWMobileChargingDock" {
		t.Fatal("another folder the second time, or for somebody new")
	}
}

func TestGameIcon(t *testing.T) {
	game := t.TempDir()
	addons := filepath.Join(game, "Interface", "AddOns")
	os.MkdirAll(addons, 0o755)
	if b, _ := gameIcon(addons); b != nil {
		t.Fatal("an icon out of nothing")
	}
	os.WriteFile(filepath.Join(game, "WowBroken.exe"), []byte("MZ no program"), 0o644)
	if b, _ := gameIcon(addons); b != nil {
		t.Fatal("an icon out of a broken program")
	}
	exe := os.Getenv("ICON_EXE") // a Windows program with an icon, such as the dock itself
	if exe == "" {
		t.Skip("no ICON_EXE")
	}
	b, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(game, "WowForever.exe"), b, 0o644)
	icon, kind := gameIcon(addons)
	if len(icon) < 1000 {
		t.Fatal("no icon", len(icon), kind)
	}
	if out := os.Getenv("ICON_OUT"); out != "" {
		os.WriteFile(out, icon, 0o644)
	}
}
