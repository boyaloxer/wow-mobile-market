package main

// What is known about one auction house, and the file the addon reads.

import (
	"encoding/json"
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

type point struct {
	T int64 `json:"t"` // unix seconds
	P int64 `json:"p"` // average price
	Q int64 `json:"q"` // listed; -1: not known
}

type item struct {
	Name         string `json:"name"`
	Avg, Min     int64
	Quantity     int64
	Seen         int64 // when the site last saw it
	Read         int64 // when we last read its own page
	Gone         bool  // it has no page
	Listed       bool  // the main list or its own page has shown it
	D1, D7, D30  *float64
	Median       int64
	Low, High    int64
	PerDay, Rate *float64
	Cost, Profit *int64
	History      []point
}

type store struct {
	House  string
	Items  map[int]*item
	Crafts map[string]int64 // profession -> when read
	List   int64            // when the main list was read
}

func newStore(house string) *store {
	return &store{House: house, Items: map[int]*item{}, Crafts: map[string]int64{}}
}

func (s *store) item(id int, name string) *item {
	it := s.Items[id]
	if it == nil {
		it = &item{}
		s.Items[id] = it
	}
	if name != "" {
		it.Name = name
	}
	return it
}

func copper(f float64) int64 {
	if math.IsNaN(f) || f < 0 || f > 1e14 {
		return 0
	}
	return int64(f + .5)
}

func (it *item) now(avg, low, many float64, seen time.Time) {
	t := seen.Unix()
	if avg <= 0 || t < it.Seen || t > time.Now().Add(time.Hour).Unix() {
		return
	}
	it.Avg, it.Min, it.Quantity, it.Seen, it.Listed = copper(avg), copper(low), copper(many), t, true
	it.add(point{t, it.Avg, it.Quantity})
}

// one point an hour. A measured one (with an amount) wins over one worked out from a change.
func (it *item) add(p point) {
	if p.P <= 0 {
		return
	}
	for i, o := range it.History {
		if o.T/3600 == p.T/3600 {
			if p.Q >= 0 || o.Q < 0 {
				it.History[i] = p
			}
			return
		}
	}
	it.History = append(it.History, p)
	sort.Slice(it.History, func(a, b int) bool { return it.History[a].T < it.History[b].T })
}

// two days by the hour, two weeks by six hours, then by the day, for 90 days
func (it *item) thin(now int64) {
	kept := map[int64]int{}
	var out []point
	for _, p := range it.History {
		age, slot := now-p.T, int64(3600)
		switch {
		case age > 90*86400:
			continue
		case age > 14*86400:
			slot = 86400
		case age > 2*86400:
			slot = 6 * 3600
		}
		k := p.T/slot*10 + map[int64]int64{3600: 0, 6 * 3600: 1, 86400: 2}[slot]
		if i, ok := kept[k]; ok {
			if p.Q >= 0 || out[i].Q < 0 {
				out[i] = p
			}
			continue
		}
		kept[k] = len(out)
		out = append(out, p)
	}
	it.History = out
}

func (s *store) takeList(p *listPage) error {
	if len(p.Browse.Initial.Data.Items) == 0 {
		return fmt.Errorf("the list came without items")
	}
	for _, r := range p.Browse.Initial.Data.Items {
		if r.ID > 0 && r.Variant == 0 {
			s.item(r.ID, r.Name).now(r.Avg, r.Min, r.Quantity, r.Seen)
		}
	}
	s.List = time.Now().Unix()
	return nil
}

func (s *store) takeItem(id int, p *itemPage) error {
	if p.Item.Info.Entry != 0 && p.Item.Info.Entry != id {
		return fmt.Errorf("asked for item %d and got %d", id, p.Item.Info.Entry)
	}
	it := s.item(id, p.Item.Info.Name)
	it.Read = time.Now().Unix()
	r := p.V2.Row
	if r == nil { // not on this auction house
		return nil
	}
	it.now(r.Avg, r.Min, r.Quantity, r.Seen)
	if !r.Latest {
		it.Quantity = 0
	}
	if r.Sales != nil {
		it.PerDay, it.Rate = &r.Sales.PerDay, &r.Sales.Rate
	}
	if st := r.Stats; st != nil {
		it.D1, it.D7, it.D30 = st.D1, st.D7, st.D30
		it.Median, it.Low, it.High = copper(st.Median), copper(st.Low), copper(st.High)
		for days, c := range map[int64]*float64{1: st.D1, 7: st.D7, 30: st.D30} { // the price then, from the change since
			if c != nil && *c > -99 && r.Avg > 0 {
				it.add(point{r.Seen.Unix() - days*86400, copper(r.Avg / (1 + *c/100)), -1})
			}
		}
	}
	return nil
}

func (s *store) takeCrafts(name string, p *craftPage) error {
	if len(p.Initial.Recipes) == 0 {
		return fmt.Errorf("%s came without recipes", name)
	}
	for _, r := range p.Initial.Recipes {
		if r.Output.ID <= 0 {
			continue
		}
		it := s.item(r.Output.ID, r.Output.Name)
		if r.Cost != nil && *r.Cost > 0 {
			c := copper(*r.Cost)
			it.Cost, it.Profit = &c, nil
			if r.Profit != nil && math.Abs(*r.Profit) < 1e14 {
				v := int64(math.Round(*r.Profit))
				it.Profit = &v
			}
		}
		for _, g := range r.Reagents {
			if g.ID > 0 && g.Source == "ah" {
				s.item(g.ID, g.Name)
			}
		}
	}
	s.Crafts[name] = time.Now().Unix()
	return nil
}

func writeFile(path string, b []byte) error {
	tmp := path + ".new"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
func (s *store) save(path string) error {
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return writeFile(path, b)
}
func loadStore(path, house string) *store {
	s := newStore(house)
	if b, err := os.ReadFile(path); err == nil {
		o := newStore(house)
		if json.Unmarshal(b, o) == nil && o.House == house && o.Items != nil && o.Crafts != nil {
			return o
		}
	}
	return s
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
	var at int64
	ids := []int{}
	for id, it := range s.Items {
		if it.Listed && it.Avg > 0 {
			ids = append(ids, id)
			at = max(at, it.Seen)
		}
	}
	sort.Ints(ids)
	fmt.Fprintf(&b, "-- Written by the WoW Mobile companion. Prices: wowauctions.net\nWoWMobile_MarketData = { v = 1, source = \"wowauctions.net\", realm = %s, faction = %s, at = %d, items = {\n", luaText(h.Realm), luaText(h.Faction), at)
	num := func(k string, v int64, ok bool) {
		if ok {
			b.WriteString("," + k + "=" + strconv.FormatInt(v, 10))
		}
	}
	dec := func(k string, v *float64) {
		if v != nil && !math.IsNaN(*v) && math.Abs(*v) < 1e9 {
			b.WriteString("," + k + "=" + strconv.FormatFloat(*v, 'f', 2, 64))
		}
	}
	for _, id := range ids {
		it := s.Items[id]
		fmt.Fprintf(&b, "[%d]={n=%s,p=%d,m=%d,q=%d,t=%d", id, luaText(it.Name), it.Avg, it.Min, it.Quantity, it.Seen)
		num("md", it.Median, it.Median > 0)
		num("lo", it.Low, it.Low > 0)
		num("hi", it.High, it.High > 0)
		dec("s", it.PerDay)
		dec("r", it.Rate)
		if it.Cost != nil {
			num("k", *it.Cost, true)
			if it.Profit != nil {
				num("f", *it.Profit, true)
			}
		}
		b.WriteString(`,h="`)
		for i, p := range it.History { // time, price, listed
			if i > 0 {
				b.WriteByte(';')
			}
			fmt.Fprintf(&b, "%d,%d,%d", p.T, p.P, p.Q)
		}
		b.WriteString("\"},\n")
	}
	b.WriteString("} }\n")
	return []byte(b.String())
}

func (s *store) export(addons string, h house) error {
	if st, err := os.Stat(addons); err != nil || !st.IsDir() || !strings.EqualFold(filepath.Base(addons), "AddOns") {
		return fmt.Errorf("the AddOns folder isn't there: %s", addons)
	}
	dir := filepath.Join(addons, dataAddon)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	toc := "## Interface: 16001\n## Title: WoW Mobile: Market prices\n## Notes: Prices from wowauctions.net, written by the WoW Mobile companion.\n## Version: " + version + "\n\nData.lua\n"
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
	list := regexp.MustCompile(`\[\d+\]\s*=`).ReplaceAllString(m[1], "")
	for _, d := range digits.FindAllString(list, 20) {
		if n, err := strconv.Atoi(d); err == nil && n > 0 {
			ids = append(ids, n)
		}
	}
	return ids
}

func readStars(addons string) (ids []int) {
	files, _ := filepath.Glob(filepath.Join(filepath.Dir(filepath.Dir(addons)), "WTF", "Account", "*", "SavedVariables", "WoWMobile.lua"))
	had := map[int]bool{}
	for _, f := range files {
		if b, err := os.ReadFile(f); err == nil {
			for _, id := range starred(string(b)) {
				if !had[id] {
					had[id] = true
					ids = append(ids, id)
				}
			}
		}
	}
	return ids
}
