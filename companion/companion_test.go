package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func page(props string) string {
	return `<!DOCTYPE html><html><body><p>hi</p><script id="__NEXT_DATA__" type="application/json" crossorigin="">{"props":{"pageProps":` + props + `},"page":"/x"}</script></body></html>`
}

// the shape and numbers of real pages, read on 2026-12-27
func fake(t *testing.T, seen time.Time, hits *[]string, answer func(w http.ResponseWriter, r *http.Request) bool) *httptest.Server {
	at := seen.UTC().Format(time.RFC3339)
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*hits = append(*hits, r.URL.Path)
		if !strings.HasPrefix(r.UserAgent(), "WoWMobileCompanion/") {
			t.Error("doesn't say who it is:", r.UserAgent())
		}
		if answer != nil && answer(w, r) {
			return
		}
		switch {
		case r.URL.Path == "/robots.txt":
			fmt.Fprint(w, "User-agent: AhrefsBot\nDisallow: /\n\nUser-agent: *\nAllow: /\n")
		case strings.HasSuffix(r.URL.Path, "/alliance"):
			fmt.Fprint(w, page(`{"browse":{"initial":{"data":{"total":7484,"items":[{"avg_price":987,"class_id":7,"item_id":8838,"min_buyout":932,"name":"Sungrass","quantity":7500,"seen_at":"`+at+`","variant":0},{"avg_price":24,"item_id":248695,"min_buyout":1,"name":"Evil\"] = os.exit() --\\","quantity":5859,"seen_at":"`+at+`","variant":0},{"avg_price":5,"item_id":8838,"min_buyout":5,"name":"Sungrass of the Bear","quantity":1,"seen_at":"`+at+`","variant":7}]}}}}`))
		case strings.HasSuffix(r.URL.Path, "item-13468"):
			fmt.Fprint(w, page(`{"item":{"item_info":{"entry":13468,"name":"Black Lotus"}},"v2":{"row":{"avg_price":60040,"in_latest_scan":true,"min_buyout":60030,"quantity":885,"sales_7d":{"sell_through_pct":59.7,"sold_per_day":3010.9},"seen_at":"`+at+`","stats":{"change_1d_pct":9.600044,"change_30d_pct":-33.940674,"change_7d_pct":-15.518722,"max_30d":178119,"median_30d":133518,"min_30d":47596}}}}`))
		case strings.Contains(r.URL.Path, "/professions/"):
			fmt.Fprint(w, page(`{"initial":{"recipes":[{"cost":502,"profit":768,"output":{"item_id":3577,"name":"Gold Bar"},"reagents":[{"item_id":3575,"name":"Iron Bar","price_source":"ah"},{"item_id":3371,"name":"Empty Vial","price_source":"vendor"}]},{"cost":null,"profit":null,"output":{"item_id":19931,"name":"Gurubashi Mojo Madness"},"reagents":[]}]}}`))
		default:
			http.NotFound(w, r)
		}
	}))
}

func ready(t *testing.T, base string) *app {
	dir := t.TempDir()
	addons := filepath.Join(dir, "Interface", "AddOns")
	os.MkdirAll(addons, 0o755)
	acc := filepath.Join(dir, "WTF", "Account", "ME", "SavedVariables")
	os.MkdirAll(acc, 0o755)
	os.WriteFile(filepath.Join(acc, "WoWMobile.lua"), []byte("WoWMobileDB = {\n[\"apps\"] = {\n[\"camera\"] = {\n[\"watch\"] = {\n1, -- [1]\n},\n},\n[\"market\"] = {\n[\"range\"] = \"1W\",\n[\"watch\"] = {\n13468, -- [1]\n99999, -- [2]\n},\n},\n},\n}\n"), 0o644)
	a := newApp(filepath.Join(dir), base)
	a.set.AddOns = addons
	return a
}

func TestRound(t *testing.T) {
	var hits []string
	srv := fake(t, time.Now().Add(-20*time.Minute), &hits, nil)
	defer srv.Close()
	a := ready(t, srv.URL)
	for i := 0; i < 20; i++ {
		a.step()
	}
	t.Log(hits)
	if a.state != "" || a.fails != 0 {
		t.Fatal(a.why)
	}
	if hits[0] != "/robots.txt" || !strings.HasSuffix(hits[1], "/alliance") || !strings.HasSuffix(hits[2], "item-13468") {
		t.Error("rules first, then the list, then starred items")
	}
	seen := map[string]int{}
	for _, h := range hits {
		seen[h]++
		if seen[h] > 1 {
			t.Error("asked twice:", h)
		}
	}
	it := a.store.Items[13468]
	if it.Avg != 60040 || it.Quantity != 885 || it.Median != 133518 || len(it.History) != 4 {
		t.Errorf("%+v", it)
	}
	if p := it.History[0].P; p < 90800 || p > 90950 { // the real price that hour a month earlier was about 91,000
		t.Error("30 days ago:", p)
	}
	if a.store.Items[8838].Avg != 987 {
		t.Error("a variant took the item's place")
	}
	if g := a.store.Items[3577]; *g.Cost != 502 || *g.Profit != 768 {
		t.Error("crafting")
	}
	b, err := os.ReadFile(filepath.Join(a.set.AddOns, dataAddon, "Data.lua"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), `\`) || strings.Contains(string(b), `"] =`) {
		t.Error("a name got out of its quotes")
	}
	os.WriteFile("/tmp/Data.lua", b, 0o644)
	if again := loadStore(a.storePath(), a.set.House.path()); len(again.Items) != len(a.store.Items) || again.Items[13468].Avg != 60040 {
		t.Error("not kept")
	}
	if w := a.step(); w < 4*time.Minute || w > 6*time.Minute {
		t.Error("the wait between pages at 12 an hour:", w)
	}
}

func TestStopsWhenAsked(t *testing.T) {
	for _, code := range []int{403, 429, 503} {
		var hits []string
		srv := fake(t, time.Now(), &hits, func(w http.ResponseWriter, r *http.Request) bool {
			if r.URL.Path == "/robots.txt" {
				return false
			}
			w.WriteHeader(code)
			return true
		})
		a := ready(t, srv.URL)
		if w := a.step(); w < 5*time.Hour || a.state != "blocked" {
			t.Error(code, w, a.state)
		}
		n := len(hits)
		a.step()
		b := newApp(a.dir, srv.URL) // closed and started again
		if w := b.step(); w < 5*time.Hour || len(hits) != n {
			t.Error("asked again too soon", hits)
		}
		srv.Close()
	}
}

func TestRobots(t *testing.T) {
	var hits []string
	srv := fake(t, time.Now(), &hits, func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == "/robots.txt" {
			fmt.Fprint(w, "User-agent: *\nDisallow: /auctionHouse/\n")
			return true
		}
		return false
	})
	defer srv.Close()
	a := ready(t, srv.URL)
	a.step()
	if len(hits) != 1 || a.state != "blocked" {
		t.Error(hits, a.state)
	}
	if len(robots("User-agent: *\nDisallow: /\n")) != 1 || len(robots("User-agent: SemrushBot\nDisallow: /\n\nUser-agent: *\nAllow: /")) != 0 || len(robots("User-agent: *\nDisallow:\n")) != 0 {
		t.Error("rules read wrong")
	}
}

func TestChangedPage(t *testing.T) {
	var hits []string
	srv := fake(t, time.Now(), &hits, func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == "/robots.txt" {
			return false
		}
		fmt.Fprint(w, "<html>something else</html>")
		return true
	})
	defer srv.Close()
	a := ready(t, srv.URL)
	w1 := a.step()
	w2 := a.step()
	if a.state != "trouble" || w1 < 8*time.Minute || w2 < 16*time.Minute {
		t.Error(a.state, w1, w2)
	}
}

func TestThin(t *testing.T) {
	it, now := &item{}, time.Now().Unix()
	for h := int64(0); h < 24*120; h++ {
		it.add(point{now - h*3600, 100 + h, 5})
	}
	it.thin(now)
	if n := len(it.History); n > 185 || n < 160 {
		t.Error(n)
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
	if try("GET", "evil.com", "/state", "", "") != 403 || try("POST", "127.0.0.1:47616", "/set", "", `{}`) != 403 || try("GET", "127.0.0.1:47616", "/", "", "") != 200 {
		t.Error("open to others")
	}
	if try("POST", "127.0.0.1:47616", "/set", "k", `{"house":"https://evil.com/auctionHouse/a/b/alliance"}`) != 400 || try("POST", "127.0.0.1:47616", "/set", "k", `{"addons":"/etc"}`) != 400 {
		t.Error("takes anything")
	}
	if try("POST", "127.0.0.1:47616", "/set", "k", `{"house":"https://www.wowauctions.net/auctionHouse/forever-us/pvp-forever-us/horde/black-lotus-13468","hourly":5}`) != 200 || a.set.House.Faction != "horde" || a.set.Hourly != 5 {
		t.Error("settings")
	}
}
