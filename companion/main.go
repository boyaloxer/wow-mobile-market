// The WoW Mobile companion: reads auction prices from wowauctions.net, a few pages an hour, and writes them where the
// Market app on the phone can see them.
package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	mrand "math/rand"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

const version = "0.1"
const home = "https://www.wowauctions.net"
const port = "47616"

//go:embed page.html
var pageHTML string

var professions = []string{"alchemy", "blacksmithing", "cooking", "enchanting", "engineering", "first-aid", "leatherworking", "mining", "tailoring"}

type house struct{ Server, Realm, Faction string }

func (h house) path() string { return h.Server + "/" + h.Realm + "/" + h.Faction }

var slug = regexp.MustCompile(`^[a-z0-9-]{1,60}$`)

// the address of any page of an auction house on the site
func parseHouse(s string) (h house, err error) {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil || (u.Host != "www.wowauctions.net" && u.Host != "wowauctions.net") {
		return h, errors.New("paste the address of your auction house on www.wowauctions.net")
	}
	p := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(p) < 4 || p[0] != "auctionHouse" || !slug.MatchString(p[1]) || !slug.MatchString(p[2]) || (p[3] != "alliance" && p[3] != "horde" && p[3] != "neutral") {
		return h, errors.New("that address should end in /alliance, /horde or /neutral")
	}
	return house{p[1], p[2], p[3]}, nil
}

type settings struct {
	House  house
	AddOns string
	Hourly int // pages an hour
	Paused bool
	Until  int64 // the site asked us to stay away until then
}

type app struct {
	sync.Mutex
	dir      string
	set      settings
	store    *store
	site     *site
	state    string // for the page: "", "blocked", "trouble"
	why      string
	next     time.Time
	fast     int // pages left of the first round
	fails    int
	reads    []time.Time
	log      []string
	wrote    time.Time
	writeErr string
	wake     chan struct{}
}

func (a *app) say(f string, v ...any) {
	a.log = append([]string{time.Now().Format("15:04") + "  " + fmt.Sprintf(f, v...)}, a.log...)
	if len(a.log) > 12 {
		a.log = a.log[:12]
	}
}

type job struct {
	kind, name string
	id         int
}

// what to read next: the list each hour, every profession once a day, then items: starred ones first, then whichever is longest ago
func (a *app) choose(stars []int, now int64) *job {
	s := a.store
	if now-s.List > 3500 {
		return &job{kind: "list"}
	}
	old := func(id int) int64 {
		if it := s.Items[id]; it != nil {
			if it.Gone {
				return -1
			}
			return now - it.Read
		}
		return now
	}
	var best *job
	var age int64 = 3500
	for _, id := range stars {
		if o := old(id); o > age {
			best, age = &job{kind: "item", id: id}, o
		}
	}
	// the starred ones never take more than every other page
	if best != nil && (len(a.reads)%2 == 0 || a.fast > 0) {
		return best
	}
	for _, p := range professions {
		if now-s.Crafts[p] > 86400 {
			return &job{kind: "craft", name: p}
		}
	}
	ids := make([]int, 0, len(s.Items))
	for id := range s.Items {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(x, y int) bool { // what is on the list before what only a recipe names
		p, q := s.Items[ids[x]], s.Items[ids[y]]
		if p.Listed != q.Listed {
			return p.Listed
		}
		return ids[x] < ids[y]
	})
	var pick *job
	age = 6 * 3600
	for _, id := range ids {
		if o := old(id); o > age {
			pick, age = &job{kind: "item", id: id}, o
		}
	}
	if pick != nil {
		return pick
	}
	return best
}

func (a *app) read(j *job) (string, error) {
	h := a.set.House
	site := a.site
	a.Unlock()
	var list listPage
	var it itemPage
	var craft craftPage
	var err error
	switch j.kind {
	case "list":
		err = site.page("/auctionHouse/"+h.path(), &list)
	case "item":
		err = site.page(fmt.Sprintf("/auctionHouse/%s/item-%d", h.path(), j.id), &it)
	case "craft":
		err = site.page("/professions/"+h.path()+"/"+j.name, &craft)
	}
	a.Lock()
	if h != a.set.House { // changed meanwhile
		return "", nil
	}
	if err == errGone && j.kind == "item" {
		a.store.item(j.id, "").Gone = true
		return "", nil
	}
	if err != nil {
		return "", err
	}
	switch j.kind {
	case "list":
		return "Read the most traded items", a.store.takeList(&list)
	case "item":
		err = a.store.takeItem(j.id, &it)
		return "Read " + a.store.item(j.id, "").Name, err
	}
	return "Read " + j.name, a.store.takeCrafts(j.name, &craft)
}

func (a *app) storePath() string { return filepath.Join(a.dir, "prices.json") }

// one page. Returns how long to wait for the next.
func (a *app) step() time.Duration {
	a.Lock()
	defer a.Unlock()
	if a.set.Paused {
		return time.Hour
	}
	if left := time.Until(time.Unix(a.set.Until, 0)); left > 0 { // also after the companion was closed and started again
		a.state = "blocked"
		if a.why == "" {
			a.why = "the site asked us to wait"
		}
		return left
	}
	gap := time.Hour / time.Duration(a.set.Hourly)
	gap += time.Duration((mrand.Float64() - .5) * .3 * float64(gap))
	j := a.choose(readStars(a.set.AddOns), time.Now().Unix())
	if j == nil {
		a.fast = 0
		return gap
	}
	a.reads = append(a.reads, time.Now())
	for len(a.reads) > 0 && time.Since(a.reads[0]) > time.Hour {
		a.reads = a.reads[1:]
	}
	text, err := a.read(j)
	if a.fast > 0 {
		a.fast--
	}
	if err != nil {
		a.fails++
		a.fast = 0
		a.why = err.Error()
		var b *blocked
		if errors.As(err, &b) {
			a.state = "blocked"
			a.say("Stopped: %s", b.why)
			if a.fails >= 3 { // told three times: only a person starts it again
				a.set.Paused = true
			}
			a.set.Until = time.Now().Add(b.wait).Unix()
			a.saveSettings()
			return b.wait
		}
		a.state = "trouble"
		a.say("Didn't work: %v", err)
		if j.kind == "item" {
			a.store.item(j.id, "").Read = time.Now().Unix() // not the same one again at once
		}
		return min(6*time.Hour, time.Duration(float64(gap)*math.Pow(2, float64(min(a.fails, 8)))))
	}
	a.fails, a.state, a.why = 0, "", ""
	if text != "" {
		a.say("%s", text)
	}
	for _, it := range a.store.Items {
		it.thin(time.Now().Unix())
	}
	if err := a.store.save(a.storePath()); err != nil {
		a.say("Couldn't save: %v", err)
	}
	a.export()
	if a.fast > 0 {
		return time.Duration(8+mrand.Intn(5)) * time.Second
	}
	return gap
}

func (a *app) export() {
	if err := a.store.export(a.set.AddOns, a.set.House); err != nil {
		a.writeErr = err.Error()
		return
	}
	a.writeErr, a.wrote = "", time.Now()
}

func (a *app) run() {
	for {
		wait := a.step()
		a.Lock()
		a.next = time.Now().Add(wait)
		a.Unlock()
		select {
		case <-time.After(wait):
		case <-a.wake:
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
		a.say("Couldn't save the settings: %v", err)
	}
}

func findAddOns() string {
	for _, d := range []string{`C:\Program Files (x86)`, `C:\Program Files`, `C:\Games`, `C:`, `D:`, `D:\Games`, `D:\Program Files (x86)`, `E:`, `E:\Games`} {
		p := d + `\World of Warcraft\_forever_\Interface\AddOns`
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
	}
	return `C:\Program Files (x86)\World of Warcraft\_forever_\Interface\AddOns`
}

func newApp(dir, base string) *app {
	a := &app{dir: dir, site: newSite(base), wake: make(chan struct{}, 1)}
	a.set = settings{House: house{"forever-us", "pvp-forever-us", "alliance"}, AddOns: findAddOns(), Hourly: 12}
	if b, err := os.ReadFile(filepath.Join(dir, "settings.json")); err == nil {
		s := a.set
		if json.Unmarshal(b, &s) == nil && slug.MatchString(s.House.Server) && slug.MatchString(s.House.Realm) && slug.MatchString(s.House.Faction) {
			a.set = s
		}
	}
	a.set.Hourly = max(1, min(30, a.set.Hourly))
	a.open()
	return a
}
func (a *app) open() {
	a.store = loadStore(a.storePath(), a.set.House.path())
	a.fast = 0
	if len(a.store.Items) < 60 {
		a.fast = 20
	}
	for _, it := range a.store.Items { // what was read a short while ago stays; the hourly round goes on from there
		it.thin(time.Now().Unix())
	}
}

// ---- the page in the browser: only this computer can reach it, and only our own page can change anything
type view struct {
	Version, State, Why, House, Realm, Faction, AddOns, WriteErr string
	Hourly, Items, Read, Hour, Stars                             int
	Paused                                                       bool
	Prices, Wrote, Next                                          int64
	Log                                                          []string
}

func (a *app) view() view {
	a.Lock()
	defer a.Unlock()
	v := view{Version: version, State: a.state, Why: a.why, House: home + "/auctionHouse/" + a.set.House.path(), Realm: a.set.House.Realm, Faction: a.set.House.Faction, AddOns: a.set.AddOns, WriteErr: a.writeErr, Hourly: a.set.Hourly, Paused: a.set.Paused, Next: a.next.Unix(), Log: append([]string{}, a.log...), Stars: len(readStars(a.set.AddOns))}
	for _, it := range a.store.Items {
		if it.Listed {
			v.Items++
			v.Prices = max(v.Prices, it.Seen)
		}
		if it.Read > 0 && it.Listed {
			v.Read++
		}
	}
	for _, t := range a.reads {
		if time.Since(t) < time.Hour {
			v.Hour++
		}
	}
	if !a.wrote.IsZero() {
		v.Wrote = a.wrote.Unix()
	}
	return v
}

func (a *app) change(in map[string]any) error {
	a.Lock()
	defer a.Unlock()
	if v, ok := in["house"].(string); ok {
		h, err := parseHouse(v)
		if err != nil {
			return err
		}
		if h != a.set.House {
			a.store.save(a.storePath())
			a.set.House = h
			a.open()
			a.say("Now following %s, %s", h.Realm, h.Faction)
		}
	}
	if v, ok := in["addons"].(string); ok {
		v = filepath.Clean(strings.Trim(strings.TrimSpace(v), `"`))
		if st, err := os.Stat(v); err != nil || !st.IsDir() || !strings.EqualFold(filepath.Base(v), "AddOns") {
			return errors.New("that isn't an AddOns folder")
		}
		a.set.AddOns = v
		a.export()
	}
	if v, ok := in["hourly"].(float64); ok {
		a.set.Hourly = max(1, min(30, int(v)))
	}
	if v, ok := in["paused"].(bool); ok {
		if a.set.Paused && !v {
			a.fails = 0
		}
		a.set.Paused = v
	}
	a.saveSettings()
	return nil
}

func (a *app) handler(host, key string, quit func()) http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'")
		fmt.Fprint(w, strings.Replace(pageHTML, "{{KEY}}", key, 1))
	})
	m.HandleFunc("GET /state", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(a.view()) })
	m.HandleFunc("POST /set", func(w http.ResponseWriter, r *http.Request) {
		in := map[string]any{}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&in); err != nil {
			http.Error(w, "unreadable", 400)
			return
		}
		if err := a.change(in); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		a.nudgeIfDue(in)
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

// a new house or going on after a pause starts at once; other changes wait their turn, so clicking can't hurry the site
func (a *app) nudgeIfDue(in map[string]any) {
	a.Lock()
	recent := len(a.reads) > 0 && time.Since(a.reads[len(a.reads)-1]) < 5*time.Second
	stuck := a.state == "blocked"
	a.Unlock()
	_, h := in["house"]
	p, ok := in["paused"].(bool)
	if (h || ok && !p) && !recent && !stuck {
		a.nudge()
	}
}

func openBrowser(u string) {
	if runtime.GOOS == "windows" {
		exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start()
	}
}

func main() {
	conf, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	addr := "127.0.0.1:" + port
	l, err := net.Listen("tcp", addr)
	if err != nil { // it is running already: show it
		openBrowser("http://" + addr)
		return
	}
	dir := filepath.Join(conf, "WoWMobileCompanion")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatal(err)
	}
	k := make([]byte, 16)
	rand.Read(k)
	a := newApp(dir, home)
	go a.run()
	openBrowser("http://" + addr)
	log.Fatal(http.Serve(l, a.handler(addr, hex.EncodeToString(k), func() {
		go func() { time.Sleep(200 * time.Millisecond); os.Exit(0) }()
	})))
}
