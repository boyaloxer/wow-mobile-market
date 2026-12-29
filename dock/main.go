// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

// The Charging Dock (WoW Mobile Companion App): an addon can't go online, so this brings WoW Mobile's apps what they need from there. So far that is
// auction prices from Umbral Market for the Market app, and Warcraft Logs, with the player's own key, for the Logs app.
package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	mrand "math/rand"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const version = "0.20"
const home = "https://umbralmarket.com"
const port = "47616"

//go:embed page.html
var pageHTML string

//go:embed art
var art embed.FS

type house struct{ Region, Ruleset, Faction string }

func (h house) path() string { return h.Region + "/" + h.Ruleset + "/" + h.Faction }
func (h house) name() string {
	names := map[string]string{"us": "US", "eu": "EU", "kr": "KR", "tw": "TW", "cn": "CN", "pvp": "PvP", "normal": "Normal", "rp": "Roleplay", "rppvp": "Roleplay PvP", "hardcore": "Hardcore",
		"alliance": "Alliance", "horde": "Horde", "neutral": "Blackwater"}
	return names[h.Region] + " " + names[h.Ruleset] + " " + names[h.Faction]
}
func (h house) valid() bool {
	in := func(v string, l ...string) bool {
		for _, x := range l {
			if v == x {
				return true
			}
		}
		return false
	}
	return in(h.Region, "us", "eu") && in(h.Ruleset, "pvp", "normal", "rp", "rppvp") && in(h.Faction, "alliance", "horde", "neutral")
}

type settings struct {
	House           house // none until it is known: nothing is read for a guess
	Follow          bool  // the house of the character played last
	AddOns          string
	Paused          bool
	Made            int64 // when the prices' addon first came into the AddOns folder: the game sees it after a restart
	Until           int64 // we were asked to stay away until then
	Off             bool  // no prices, please
	Boot            bool  // start with the computer
	AutoUpdate      bool  // new versions of the dock come without asking
	LogsOn, LogsOff bool  // Warcraft Logs: allowed to go online; turned off
}

type app struct {
	sync.Mutex
	dir   string
	set   settings
	store *store
	site  *site
	state string // for the page: "", "blocked", "trouble"
	why   string
	busy  bool
	doing string // what it is busy with
	next  time.Time
	last  time.Time // the last round
	fails int
	reads []time.Time
	j     *journal
	read  bool // told about the prices' file

	writeErr string
	wake     chan struct{}
	newest   int64  // the window that was opened last
	phone    string // what is in the AddOns folder, looked up every few seconds
	apps     []extension
	looked   time.Time
	runID    string // another one after each start: an open page then loads itself again
	logs     *logs
	art      *gallery
	update   *updater
	seen     house // where the last character plays, as the game wrote it down
}

func (a *app) tell(what string) { // the page shows it at once
	a.Lock()
	a.doing = what
	a.Unlock()
}
func (a *app) say(kind, f string, v ...any) { a.j.add("market", kind, f, v...) }

// every house has a file of its own: going back to one doesn't ask for the same prices again
func (a *app) storePath() string {
	return filepath.Join(a.dir, "prices-"+strings.ReplaceAll(a.set.House.path(), "/", "-")+".dat")
}

// goes on with another house. Call it with the lock held.
func (a *app) move(h house) {
	a.set.House = h
	old := a.store
	a.store = loadStore(a.storePath(), h.path())
	if len(a.store.Recipes) == 0 && old != nil && !a.busy { // they are the same everywhere
		a.store.Recipes, a.store.RecipAt = old.Recipes, old.RecipAt
	}
	a.counted()
	a.why, a.fails = "", 0
	if a.state != "blocked" {
		a.state = ""
	}
	a.say("info", "Now using the prices of %s.", h.name())
}

// looks where the last character plays, and goes along. The game writes it down on logout and /reload. True: it is another house.
func (a *app) follow() bool {
	a.Lock()
	defer a.Unlock()
	a.seen = readPlaying(a.set.AddOns)
	if !a.set.Follow || !a.seen.valid() || a.seen == a.set.House {
		return false
	}
	a.move(a.seen)
	a.saveSettings()
	return true
}

// one round: what the site has that is new. Whole houses only: the prices each hour, the daily history once a day, the
// recipes once a week, and the last week by the hour for starred items (once, and again only after a gap).
func (a *app) round(h house, s *store, stars []int) (string, error) {
	now := time.Now().Unix()
	a.tell("Asking for newer prices")
	var hs housesAnswer
	if err := a.site.get("/houses?region="+h.Region, &hs); err != nil {
		return "", err
	}
	set, id := "", 0
	for _, x := range hs.Sets { // by its name: letters and numbers may change
		if x.Ruleset == h.Ruleset && !x.Empty {
			set, id = x.Set, x.Houses[h.Faction]
		}
	}
	if set == "" || id == 0 {
		return "", errors.New("Umbral Market has no prices for this auction house right now")
	}
	if hs.Updated <= 0 || hs.Updated > now+3600 {
		hs.Updated = now
	}
	text := "Looked: no newer prices yet"
	if hs.Updated > s.Updated || len(s.Items) == 0 {
		gap := hs.Updated - s.Updated
		a.tell("Getting the prices")
		var it itemsAnswer
		if err := a.site.get("/items?region="+h.Region+"&set="+url.QueryEscape(set)+"&faction="+h.Faction, &it); err != nil {
			return "", err
		}
		if err := s.takeItems(&it, hs.Updated); err != nil {
			return "", err
		}
		text = fmt.Sprintf("New prices for %d items", len(s.Items))
		if gap > 3*3600 { // the computer was off: starred items get their missing hours
			s.FineAt = map[int]int64{}
		}
	}
	if now-s.DailyAt > 20*3600 {
		a.tell("Getting the price history")
		var hi historyAnswer
		if err := a.site.get(fmt.Sprintf("/history?region=%s&house=%d", h.Region, id), &hi); err != nil {
			return "", err
		}
		if err := s.takeHistory(&hi); err != nil {
			return "", err
		}
		text += fmt.Sprintf(", %d days of history", len(s.Days))
	}
	if now-s.RecipAt > 7*86400 {
		a.tell("Getting the recipes")
		var r recipesAnswer
		if err := a.site.get("/recipes", &r); err != nil {
			return "", err
		}
		if err := s.takeRecipes(&r); err != nil {
			return "", err
		}
	}
	keep := map[int]bool{}
	for _, star := range stars {
		keep[star] = true
		if s.Items[star] == nil || s.FineAt[star] > 0 {
			continue
		}
		a.tell("Getting your starred items, hour by hour")
		time.Sleep(a.pause())
		var p pointsAnswer
		if err := a.site.get(fmt.Sprintf("/history/%d?region=%s&house=%d&period=7d", star, h.Region, id), &p); err != nil {
			return "", err
		}
		if err := s.takeFine(star, &p); err != nil {
			return "", err
		}
	}
	for x := range s.Fine {
		if !keep[x] {
			delete(s.Fine, x)
			delete(s.FineAt, x)
		}
	}
	return text, nil
}

func (a *app) pause() time.Duration {
	if a.site.base != home {
		return 0 // the tests
	}
	return time.Second
}

// a round if one is due. Returns how long to wait for the next.
func (a *app) step() time.Duration {
	a.Lock()
	if a.set.Paused || a.set.Off {
		a.Unlock()
		return time.Hour
	}
	if left := time.Until(time.Unix(a.set.Until, 0)); left > 0 { // also after the dock was closed and started again
		a.state = "blocked"
		if a.why == "" {
			a.why = "Umbral Market asked the dock to wait"
		}
		a.Unlock()
		return left
	}
	if !a.set.House.valid() {
		a.state = "choose"
		a.Unlock()
		return time.Hour
	}
	if a.state == "choose" {
		a.state = ""
	}
	if left := time.Until(time.Unix(a.store.Checked, 0).Add(25 * time.Minute)); left > 0 && left <= 25*time.Minute { // read a moment ago: back from another house, or started again
		a.export()
		a.Unlock()
		return left
	}
	h, s, stars := a.set.House, a.store, readStars(a.set.AddOns)
	a.busy = true
	a.Unlock()
	began := time.Now()
	text, err := a.round(h, s, stars) // only this goroutine touches a store's insides, the page gets counts taken below
	a.Lock()
	defer a.Unlock()
	a.busy, a.doing, a.last = false, "", time.Now()
	if h != a.set.House { // changed meanwhile: start on the new one
		return time.Second
	}
	if err == nil {
		s.Checked = time.Now().Unix()
	}
	if len(s.Items) > 0 { // also when only a later part failed
		if e := s.save(a.storePath()); e != nil {
			a.say("bad", "Couldn't save the prices: %v.", e)
		}
		a.export()
	}
	a.counted()
	if err != nil {
		a.fails++
		a.why = err.Error()
		var b *blocked
		if errors.As(err, &b) {
			a.state = "blocked"
			a.set.Until = time.Now().Add(b.wait).Unix()
			a.saveSettings()
			a.say("warn", "%s. Trying again at %s.", err, clock(time.Now().Add(b.wait)))
			return b.wait
		}
		a.state = "trouble"
		wait := min(6*time.Hour, time.Duration(5<<min(a.fails, 7))*time.Minute)
		a.say("bad", "%s. Trying again at %s.", sentence(err.Error()), clock(time.Now().Add(wait)))
		return wait
	}
	a.fails, a.state, a.why = 0, "", ""
	a.say(map[bool]string{true: "info", false: "ok"}[strings.HasPrefix(text, "Looked")], "%s, in %s.", text, took(time.Since(began)))
	// Blizzard publishes once an hour, Umbral Market looks every 5 minutes; spread out, so not everyone asks at once
	due := time.Until(time.Unix(s.Updated, 0).Add(68 * time.Minute))
	return max(25*time.Minute, min(70*time.Minute, due)) + time.Duration(mrand.Intn(300))*time.Second
}

func (a *app) export() {
	_, had := os.Stat(filepath.Join(a.set.AddOns, dataAddon))
	if err := a.store.export(a.set.AddOns, a.set.House); err != nil {
		if a.writeErr != err.Error() {
			a.say("bad", "Couldn't write the prices for the game: %v.", err)
		}
		a.writeErr = err.Error()
		return
	}
	a.writeErr = ""
	if had != nil {
		a.set.Made = time.Now().Unix()
		a.saveSettings()
	}
}

func (a *app) run() {
	for {
		a.follow()
		wait := a.step()
		a.Lock()
		a.next = time.Now().Add(wait)
		a.Unlock()
		for due, on := time.After(wait), true; on; {
			select {
			case <-due:
				on = false
			case <-a.wake:
				on = false
			case <-time.After(10 * time.Second):
				on = !a.follow()
			}
		}
	}
}
func (a *app) nudge() {
	select {
	case a.wake <- struct{}{}:
	default:
	}
}

func (a *app) saveSettings() {
	b, _ := json.MarshalIndent(a.set, "", "  ")
	if err := writeFile(filepath.Join(a.dir, "settings.json"), b); err != nil {
		a.say("bad", "Couldn't save the settings: %v.", err)
	}
}

// where WoW Forever keeps its addons: the usual places, or else the likeliest one for the player to correct
func findAddOns() string {
	at := wowPlaces()
	for _, p := range at {
		p = filepath.Join(p, "World of Warcraft", "_forever_", "Interface", "AddOns")
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
	}
	return filepath.Join(at[0], "World of Warcraft", "_forever_", "Interface", "AddOns")
}

func newApp(dir, base string) *app {
	a := &app{dir: dir, j: newJournal(dir), site: newSite(base), wake: make(chan struct{}, 1)}
	a.site.count = func() {
		a.Lock()
		a.reads = append(a.reads, time.Now())
		for time.Since(a.reads[0]) > time.Hour {
			a.reads = a.reads[1:]
		}
		a.Unlock()
	}
	a.set = settings{Follow: true, AddOns: findAddOns()}
	if b, err := os.ReadFile(filepath.Join(dir, "settings.json")); err == nil {
		s := a.set
		if json.Unmarshal(b, &s) == nil && (s.House.valid() || s.House == house{}) {
			a.set = s
		}
	}
	if old := filepath.Join(dir, "prices.dat"); a.set.House.valid() { // (before 0.4 there was one file for all)
		if _, err := os.Stat(a.storePath()); os.IsNotExist(err) {
			os.Rename(old, a.storePath())
		}
	}
	a.store = loadStore(a.storePath(), a.set.House.path())
	a.counted()
	a.logs = newLogs(a, wclHome)
	a.art = newGallery(a, dir)
	a.update = newUpdater(a)
	if canBoot {
		a.set.Boot = startsWithComputer() // as it really is
	}
	return a
}

// ---- the page in the browser: only this computer can reach it, and only our own page can change anything
type view struct {
	Version, State, Why, Region, Ruleset, Faction, AddOns, WriteErr, House, Seen, Doing, Run string
	Items, Days, Hour                                                                        int
	Paused, Busy, Follow, Covered                                                            bool
	Prices, Next                                                                             int64
	Log                                                                                      []note
	Phone, Market                                                                            bool // are the two addons there
	Off, Boot, CanBoot                                                                       bool
	Logs                                                                                     logsView
	Art                                                                                      artView
	Update                                                                                   updateView
	AutoUpdate                                                                               bool
	Newest, Last                                                                             int64
	Folder                                                                                   bool // is the AddOns folder there
	PhoneVersion                                                                             string
	Apps                                                                                     []extension
	Wrote, Saved, Made                                                                       int64 // when the prices were written, when the game last saved (logout or /reload), when their addon was made
}

// numbers for the page, taken while the store is at rest
var counts struct {
	items, days int
	updated     int64
}

func (a *app) counted() {
	counts.items, counts.days, counts.updated = len(a.store.Items), len(a.store.Days), a.store.Updated
}

func (a *app) view() view {
	a.Lock()
	addons, on, off := a.set.AddOns, a.set.LogsOn, a.set.LogsOff
	a.Unlock()
	logs, pics := a.logs.view(addons, on, off), a.art.view(addons)
	a.Lock()
	defer a.Unlock()
	v := view{Version: version, State: a.state, Why: a.why, Region: a.set.House.Region, Ruleset: a.set.House.Ruleset, Faction: a.set.House.Faction, AddOns: a.set.AddOns, WriteErr: a.writeErr,
		Paused: a.set.Paused, Busy: a.busy, Next: a.next.Unix(), Log: a.j.of("market"), Last: a.last.Unix(), Items: counts.items, Days: counts.days, Prices: counts.updated, Follow: a.set.Follow, Covered: a.seen.valid()}
	if a.set.House.valid() {
		v.House = a.set.House.name()
	}
	v.Art, v.Update, v.AutoUpdate = pics, a.update.view(), a.set.AutoUpdate
	v.Logs, v.Off, v.Boot, v.CanBoot = logs, a.set.Off, a.set.Boot, canBoot
	v.Doing, v.Run, v.Made = a.doing, a.runID, a.set.Made
	when := func(path ...string) int64 {
		if st, err := os.Stat(filepath.Join(path...)); err == nil {
			return st.ModTime().Unix()
		}
		return 0
	}
	v.Phone, v.Market = when(a.set.AddOns, "WoWMobile", "WoWMobile.toc") > 0, when(a.set.AddOns, "WoWMobile_Market", "WoWMobile_Market.toc") > 0
	v.Wrote = when(a.set.AddOns, dataAddon, "Data.lua")
	st, err := os.Stat(a.set.AddOns)
	v.Folder = err == nil && st.IsDir()
	if time.Since(a.looked) > 5*time.Second {
		a.phone, a.apps = extensions(a.set.AddOns)
		a.looked = time.Now()
	}
	v.PhoneVersion, v.Apps = a.phone, a.apps
	for _, f := range phoneData(a.set.AddOns) {
		v.Saved = max(v.Saved, when(f))
	}
	if a.seen != (house{}) {
		v.Seen = a.seen.name()
	}
	for _, t := range a.reads {
		if time.Since(t) < time.Hour {
			v.Hour++
		}
	}
	return v
}

func (a *app) change(in map[string]any) error {
	a.Lock()
	defer a.Unlock()
	text := func(k, old string) string {
		if v, ok := in[k].(string); ok {
			return v
		}
		return old
	}
	h := house{text("region", a.set.House.Region), text("ruleset", a.set.House.Ruleset), text("faction", a.set.House.Faction)}
	if v, ok := in["follow"].(bool); ok {
		if a.set.Follow = v; v && a.seen.valid() {
			h = a.seen
		}
	}
	if !h.valid() && h != a.set.House {
		return errors.New("pick a region, a ruleset and a faction")
	}
	if v, ok := in["addons"].(string); ok {
		v = filepath.Clean(strings.Trim(strings.TrimSpace(v), `"`))
		if st, err := os.Stat(v); err != nil || !st.IsDir() || !strings.EqualFold(filepath.Base(v), "AddOns") {
			return errors.New("that isn't an AddOns folder")
		}
		if v != a.set.AddOns {
			a.set.AddOns, a.looked = v, time.Time{}
			go a.art.check()
			for _, x := range []string{"market", "logs", "art"} {
				a.j.add(x, "info", "The AddOns folder is now %s", v)
			}
			if !a.busy && len(a.store.Items) > 0 {
				a.export()
			}
		}
	}
	if h != a.set.House {
		a.move(h)
	}
	if v, ok := in["paused"].(bool); ok {
		if a.set.Paused != v {
			for _, x := range []string{"market", "logs", "art"} {
				a.j.add(x, "info", "%s", map[bool]string{true: "Paused: nothing goes online.", false: "Going on after the pause."}[v])
			}
		}
		a.set.Paused = v
	}
	if v, ok := in["autoUpdate"].(bool); ok {
		a.set.AutoUpdate = v
	}
	if v, ok := in["boot"].(bool); ok && canBoot {
		if err := startWithComputer(v); err != nil {
			return errors.New("that couldn't be changed")
		}
		a.set.Boot = v
	}
	for k, to := range map[string]*bool{"off": &a.set.Off, "logsOn": &a.set.LogsOn, "logsOff": &a.set.LogsOff} {
		if v, ok := in[k].(bool); ok {
			if *to != v {
				a.j.add(map[bool]string{true: "market", false: "logs"}[k == "off"], "info", "%s", map[string]string{"offtrue": "Turned off.", "offfalse": "Turned on.", "logsOntrue": "Allowed to go online.", "logsOnfalse": "Not allowed online any more.", "logsOfftrue": "Turned off.", "logsOfffalse": "Turned on."}[fmt.Sprint(k, v)])
			}
			*to = v
		}
	}
	a.saveSettings()
	return nil
}

func (a *app) handler(host, key string, quit func()) http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' https://umbralmarket.com https://assets.rpglogs.com; connect-src 'self'; font-src 'self'; frame-ancestors 'none'")
		fmt.Fprint(w, strings.NewReplacer("{{KEY}}", key, "{{VER}}", version).Replace(pageHTML))
	})
	m.HandleFunc("GET /art/{name}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, art, "art/"+r.PathValue("name"))
	})
	m.HandleFunc("GET /icon/{folder}", func(w http.ResponseWriter, r *http.Request) { // of an app somebody made
		a.Lock()
		path := ""
		for _, e := range a.apps {
			if e.Folder == r.PathValue("folder") {
				path = e.icon
			}
		}
		a.Unlock()
		if b, err := os.ReadFile(path); path != "" && err == nil {
			if b, err = tgaToPng(b); err == nil {
				w.Header().Set("Content-Type", "image/png")
				w.Header().Set("Cache-Control", "no-cache")
				w.Write(b)
				return
			}
		}
		http.NotFound(w, r)
	})
	m.HandleFunc("GET /game-icon", func(w http.ResponseWriter, r *http.Request) { // World of Warcraft's, from the game itself
		a.Lock()
		addons := a.set.AddOns
		a.Unlock()
		if b, kind := gameIcon(addons); b != nil {
			w.Header().Set("Content-Type", kind)
			w.Header().Set("Cache-Control", "max-age=86400")
			w.Write(b)
			return
		}
		http.NotFound(w, r)
	})
	a.art.serve(m)
	m.HandleFunc("GET /state", func(w http.ResponseWriter, r *http.Request) {
		v := a.view()
		if born, err := strconv.ParseInt(r.URL.Query().Get("born"), 10, 64); err == nil && born < time.Now().UnixMilli()+60000 {
			a.Lock()
			a.newest = max(a.newest, born)
			v.Newest = a.newest
			a.Unlock()
		}
		json.NewEncoder(w).Encode(v)
	})
	m.HandleFunc("POST /set", func(w http.ResponseWriter, r *http.Request) {
		in := map[string]any{}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&in); err != nil {
			http.Error(w, "unreadable", 400)
			return
		}
		a.Lock()
		before := a.set.House
		a.Unlock()
		if err := a.change(in); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		a.nudgeIfDue(before)
		a.logs.nudge()
	})
	m.HandleFunc("POST /key", func(w http.ResponseWriter, r *http.Request) { // it is tried, kept on this computer, and never given out again
		var in struct{ ID, Secret string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in) != nil {
			http.Error(w, "unreadable", 400)
			return
		}
		if err := a.logs.setKey(in.ID, in.Secret); err != nil {
			http.Error(w, err.Error(), 400)
		}
	})
	m.HandleFunc("POST /dropkey", func(w http.ResponseWriter, r *http.Request) { a.logs.dropKey() })
	m.HandleFunc("POST /openlog", func(w http.ResponseWriter, r *http.Request) { showFile(a.j.path) })
	m.HandleFunc("POST /update", func(w http.ResponseWriter, r *http.Request) { // look: only see whether there is one
		err := a.update.look()
		if err == nil && !r.URL.Query().Has("look") {
			err = a.update.install()
		}
		if err != nil {
			http.Error(w, err.Error(), 400)
		}
	})
	m.HandleFunc("POST /quit", func(w http.ResponseWriter, r *http.Request) { quit() })
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host || r.Method != "GET" && r.Header.Get("X-Key") != key {
			http.Error(w, "no", 403)
			return
		}
		m.ServeHTTP(w, r)
	})
}

// a new house, or going on after a pause, starts at once: but not over and over
func (a *app) nudgeIfDue(before house) {
	a.Lock()
	due := !a.set.Paused && !a.set.Off && !a.busy && (a.set.House != before || time.Since(a.last) > time.Hour)
	a.Unlock()
	if due {
		a.nudge()
	}
}

func newer(a, b string) bool { // is version a newer than b
	var a1, a2, b1, b2 int
	fmt.Sscanf(a, "%d.%d", &a1, &a2)
	fmt.Sscanf(b, "%d.%d", &b1, &b2)
	return a1 > b1 || a1 == b1 && a2 > b2
}

var keyIn = regexp.MustCompile(`key="([0-9a-f]+)"`)

// asks an older one that is still running to quit, so opening a new version is all it takes to update
func takeOver(at, mine string) bool {
	c := http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{}} // (never through a proxy)
	read := func(path string) []byte {
		res, err := c.Get(at + path)
		if err != nil {
			return nil
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
		return b
	}
	var old struct{ Version string }
	if json.Unmarshal(read("/state"), &old) != nil || old.Version == "" || !newer(mine, old.Version) {
		return false
	}
	k := keyIn.FindSubmatch(read("/"))
	if k == nil {
		return false
	}
	q, _ := http.NewRequest("POST", at+"/quit", nil)
	q.Header.Set("X-Key", string(k[1]))
	res, err := c.Do(q)
	if err != nil {
		return false
	}
	res.Body.Close()
	return res.StatusCode == 200
}

// It was called the companion before 0.6 and the Phone Charger before 0.16: the settings, the key and the prices come along.
func settingsDir(conf string) string {
	dir := filepath.Join(conf, "WoWMobileChargingDock")
	for _, old := range []string{"WoWMobilePhoneCharger", "WoWMobileCompanion"} {
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			break
		}
		from := filepath.Join(conf, old)
		if _, err := os.Stat(from); err != nil {
			continue
		}
		for i := 0; i < 10; i++ { // the older one may still be closing its files
			if os.Rename(from, dir) == nil {
				break
			}
			time.Sleep(300 * time.Millisecond)
		}
		if _, err := os.Stat(dir); err != nil {
			return from // better the old name than none of the settings
		}
	}
	return dir
}

func main() {
	if standAlone() {
		return
	}
	conf, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	addr := "127.0.0.1:" + port
	l, err := net.Listen("tcp", addr)
	if err != nil && takeOver("http://"+addr, version) { // an older version made room
		for i := 0; i < 30 && err != nil; i++ {
			time.Sleep(200 * time.Millisecond)
			l, err = net.Listen("tcp", addr)
		}
	}
	if err != nil { // it is running already: show it
		openBrowser("http://" + addr)
		return
	}
	dir := settingsDir(conf)
	keepBoot()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatal(err)
	}
	k := make([]byte, 16)
	rand.Read(k)
	a := newApp(dir, home)
	a.runID = fmt.Sprint(time.Now().UnixNano())
	for _, x := range []string{"market", "logs", "art"} {
		a.j.add(x, "info", "Charging Dock %s started.", version)
	}
	go a.run()
	go a.logs.run()
	go a.art.check()
	go a.update.run()
	if len(os.Args) < 2 || os.Args[1] != "-quiet" { // (started with the computer: no window)
		openBrowser("http://" + addr)
	}
	log.Fatal(http.Serve(l, a.handler(addr, hex.EncodeToString(k), func() {
		go func() { time.Sleep(200 * time.Millisecond); os.Exit(0) }()
	})))
}
