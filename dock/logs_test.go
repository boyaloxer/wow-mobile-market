// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Warcraft Logs, pretended: two players, a guild and a fight, all invented. With WCL_SAMPLE (a folder of the sampler's answers) it is the real shape.
type fakeWcl struct {
	*httptest.Server
	asked []string
	spent float64
	fail  int
	bad   string
}

func sample(name string, path ...string) any {
	b, err := os.ReadFile(filepath.Join(os.Getenv("WCL_SAMPLE"), name+".json"))
	if err != nil {
		return nil
	}
	var v struct{ Data any }
	json.Unmarshal(b, &v)
	return dig(v.Data, path...)
}
func parsed(s string) (v any) {
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		panic(err.Error() + s)
	}
	return v
}

var made = map[string]any{
	"zones":   parsed(`[{"id":2,"name":"Summit","encounters":[{"id":201,"name":"Big \"Boss\""},{"id":202,"name":"Other"}]},{"id":9,"name":"Empty","encounters":[]}]`),
	"classes": parsed(`[{"id":8,"name":"Rogue"},{"id":4,"name":"Mage"}]`),
	"ranks":   parsed(`{"rankings":[{"name":"Bo Crow","class":"Mage","spec":"Frost","amount":1800.12,"duration":170000,"startTime":1798000000000,"bracketData":62,"report":{"code":"abc","fightID":11},"guild":{"id":5,"name":"Oak"},"server":{"name":"PvP","region":"US"}}]}`),
	"char":    parsed(`{"name":"Ana Bell","classID":8,"level":60,"server":{"name":"PvP","slug":"pvp","region":{"slug":"US"}},"guilds":[{"id":5,"name":"Oak"}]}`),
	"zone":    parsed(`{"bestPerformanceAverage":88.5,"medianPerformanceAverage":70.25,"metric":"dps","allStars":[{"points":1369,"possiblePoints":1560,"rank":719,"regionRank":362,"serverRank":295,"spec":"Combat"}],"rankings":[{"encounter":{"id":201},"rankPercent":99.4,"medianPercent":79,"totalKills":2,"fastestKill":170000,"bestAmount":964,"spec":"Combat","allStars":{"points":110,"rank":7}},{"encounter":{"id":202},"totalKills":0}]}`),
	"boss":    parsed(`{"ranks":[{"rankPercent":99.4,"startTime":1798000000000,"duration":171000,"amount":964,"bracketData":62,"spec":"Combat","report":{"code":"abc","fightID":11},"guild":{"name":"Oak"}},{"rankPercent":30,"startTime":1797000000000,"duration":181000,"amount":700,"bracketData":60,"spec":"Combat","report":{"code":"old","fightID":2}}]}`),
	"guild":   parsed(`{"id":5,"name":"Oak","faction":{"name":"Alliance"},"server":{"name":"PvP","region":{"slug":"US"}},"members":{"total":2,"data":[{"name":"Ana Bell","classID":8,"guildRank":1},{"name":"Bo Crow","classID":4,"guildRank":2}]}}`),
	"gzone":   parsed(`{"progress":{"worldRank":{"number":3010,"color":"uncommon"},"regionRank":{"number":1260,"color":"uncommon"},"serverRank":{"number":759,"color":"rare"}},"speed":null,"completeRaidSpeed":null}`),
	"report":  parsed(`{"code":"abc","title":"Friday","startTime":1798000000000,"endTime":1798003600000,"zone":{"id":2,"name":"Summit"},"owner":{"name":"bo"},"guild":{"id":5,"name":"Oak"},"fights":[{"id":11,"encounterID":201,"name":"Big Boss","kill":true,"startTime":1000,"endTime":172000,"size":20}]}`),
	"rk":      parsed(`{"data":[{"deaths":0,"fightID":11,"encounter":{"id":201},"roles":{"dps":{"characters":[{"name":"Ana Bell","rankPercent":99,"spec":"Combat"},{"name":"Bo Crow","rankPercent":40,"spec":"Frost"},{"name":"A Guest","class":"Mage","rankPercent":70,"amount":9}]},"healers":{"characters":[{"name":"Bo Crow","class":"Mage","rankPercent":12,"amount":300}]}}}]}`),
	"dmg":     parsed(`{"data":{"entries":[{"id":14,"name":"Ana Bell","type":"Rogue","icon":"Rogue-Combat","itemLevel":62,"total":164700,"activeTime":170000,"abilities":[{"guid":10,"name":"Stab (Rank 4)","icon":"a.jpg","total":90000}]},{"id":2,"name":"Bo Crow","type":"Mage","icon":"Mage-Frost","total":90000},{"id":30,"name":"Wolf","type":"Pet","total":5}]}}`),
	"actors":  parsed(`{"actors":[{"id":14,"name":"Ana Bell"},{"id":50,"name":"Big Boss"}],"abilities":[{"gameID":10,"name":"Stab (Rank 4)","icon":"a.jpg"},{"gameID":11,"name":"Poison","icon":"b.jpg"},{"gameID":20,"name":"Roar","icon":"c.jpg"}]}`),
	"casts":   parsed(`{"data":[{"timestamp":3300,"type":"cast","abilityGameID":10,"targetID":50},{"timestamp":5000,"type":"begincast","abilityGameID":10},{"timestamp":6000,"type":"cast","abilityGameID":11,"targetID":50}]}`),
	"bcasts":  parsed(`{"data":[{"timestamp":13000,"type":"cast","abilityGameID":20,"targetID":14}]}`),
	"buffs":   parsed(`{"data":[{"timestamp":1000,"type":"applybuff","abilityGameID":30,"targetID":14}]}`),
	"hits":    parsed(`{"data":[{"timestamp":8000,"type":"damage","tick":true,"abilityGameID":11},{"timestamp":11000,"type":"damage","tick":true,"abilityGameID":11},{"timestamp":40000,"type":"damage","tick":true,"abilityGameID":11},{"timestamp":43000,"type":"damage","tick":true,"abilityGameID":11}]}`),
	"done":    parsed(`{"data":{"entries":[{"guid":11,"name":"Poison","abilityIcon":"b.jpg","total":5,"tickCount":4,"uptime":85500},{"guid":10,"name":"Stab","abilityIcon":"a.jpg","total":90000,"uses":3,"hitCount":3,"critHitCount":1}]}}`),
	"on":      parsed(`{"data":{"auras":[{"guid":32,"name":"Blessing","abilityIcon":"f.jpg","totalUptime":171000,"totalUses":1,"bands":[{"startTime":0,"endTime":190000}]},{"guid":30,"name":"Haste","abilityIcon":"e.jpg","totalUptime":85500,"totalUses":1,"bands":[{"startTime":1000,"endTime":86500}]}]}}`),
	"off":     parsed(`{"data":{"auras":[]}}`),
}

func pick(name, file string, path ...string) any {
	if os.Getenv("WCL_SAMPLE") != "" {
		return sample(file, path...)
	}
	return made[name]
}
func with(v any, more map[string]any) map[string]any {
	out := map[string]any{}
	if m, ok := v.(map[string]any); ok {
		for k, x := range m {
			out[k] = x
		}
	}
	for k, x := range more {
		out[k] = x
	}
	return out
}

var alias = regexp.MustCompile(`\b([zb])(\d+): (zoneRankings|zoneRanking|encounterRankings)`)

func newFakeWcl(t *testing.T) *fakeWcl {
	f := &fakeWcl{spent: 10}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if f.fail > 0 {
			w.WriteHeader(f.fail)
			return
		}
		if r.URL.Path == "/oauth/token" {
			if u, p, _ := r.BasicAuth(); u != "my-id" || p != "my-secret" {
				w.WriteHeader(401)
				return
			}
			fmt.Fprint(w, `{"access_token":"tok"}`)
			return
		}
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(401)
			return
		}
		var in struct {
			Query     string
			Variables map[string]any
		}
		json.NewDecoder(r.Body).Decode(&in)
		q := in.Query
		f.asked = append(f.asked, q)
		f.spent += 2
		if strings.Count(q, "{") != strings.Count(q, "}") {
			t.Error("braces don't match:", q)
		}
		out := map[string]any{"rateLimitData": map[string]any{"limitPerHour": 1000, "pointsSpentThisHour": f.spent, "pointsResetIn": 1800}}
		more := map[string]any{}
		for _, m := range alias.FindAllStringSubmatch(q, -1) {
			switch m[3] {
			case "zoneRankings":
				more[m[1]+m[2]] = pick("zone", "character-zone-"+m[2], "characterData", "character", "zoneRankings")
			case "zoneRanking":
				if m[2] == "3002" || m[2] == "2" {
					more[m[1]+m[2]] = pick("gzone", "guild-zone", "guildData", "guild", "zoneRanking")
				}
			case "encounterRankings":
				if m[2] == "3345" || m[2] == "201" {
					more[m[1]+m[2]] = pick("boss", "character-boss", "characterData", "character", "encounterRankings")
				}
			}
		}
		rep := []string{"reportData", "report"}
		in2 := func(file, last string) []string { return append(append([]string{}, rep...), last) }
		name, _ := in.Variables["n"].(string)
		known := low(name) == "ana bell" || os.Getenv("WCL_WHO") != "" && low(name) == low(os.Getenv("WCL_WHO"))
		switch {
		case strings.Contains(q, "zones {"):
			out["worldData"] = map[string]any{"zones": pick("zones", "world", "worldData", "zones")}
			out["gameData"] = map[string]any{"classes": pick("classes", "classes", "gameData", "classes")}
		case strings.Contains(q, "encounter(id"):
			e := in.Variables["e"].(float64)
			out["worldData"] = map[string]any{"encounter": map[string]any{"id": e, "dps": pick("ranks", fmt.Sprintf("rankings-%.0f", e), "worldData", "encounter", "characterRankings"), "hps": pick("ranks", "rankings-hps", "worldData", "encounter", "characterRankings"), "speed": pick("ranks", "rankings-speed", "worldData", "encounter", "fightRankings")}}
		case strings.Contains(q, "c0: character"):
			o := map[string]any{}
			if known {
				o["c0"] = map[string]any{"id": 1, "name": name}
			}
			out["characterData"] = o
		case strings.Contains(q, "g0: guild"):
			out["guildData"] = map[string]any{"g0": map[string]any{"id": pick("guild", "guild", "guildData", "guild").(map[string]any)["id"]}}
		case strings.Contains(q, "character(name"):
			out["characterData"] = map[string]any{"character": nil}
			if known {
				out["characterData"] = map[string]any{"character": with(pick("char", "character", "characterData", "character"), more)}
			}
		case strings.Contains(q, "guild(id"):
			out["guildData"] = map[string]any{"guild": with(pick("guild", "guild", "guildData", "guild"), more)}
		case strings.Contains(q, "reports(guildID"):
			if os.Getenv("WCL_SAMPLE") != "" {
				out["reportData"] = sample("guild-reports", "reportData")
			} else {
				out["reportData"] = map[string]any{"reports": map[string]any{"data": []any{made["report"]}}}
			}
		case strings.Contains(q, "r0: report"): // several at once
			o := map[string]any{}
			for _, m := range regexp.MustCompile(`(r\d+): report\(code: "(\w+)"\) \{ dps: rankings\(fightIDs: \[\d`).FindAllStringSubmatch(q, -1) {
				if m[2] == "abc" || m[2] == "WbwZ24gCpFcJKnDM" {
					o[m[1]] = map[string]any{"dps": pick("rk", "fight-rankings", in2("", "rankings")...), "hps": pick("rk", "fight-rankings", in2("", "rankings")...)}
				}
			}
			out["reportData"] = o
		case strings.Contains(q, "report(code"):
			c := in.Variables["c"].(string)
			if c != "abc" && c != "WbwZ24gCpFcJKnDM" {
				out["reportData"] = map[string]any{"report": nil}
				break
			}
			x := with(pick("report", "report", rep...), nil)
			if ids, ok := in.Variables["f"].([]any); ok {
				one := []any{}
				for _, y := range arr(x, "fights") {
					if num(y, "id") == ids[0] {
						one = append(one, y)
					}
				}
				x["fights"] = one
			}
			if strings.Contains(q, "dmg:") {
				x["rankings"], x["dmg"], x["heal"], x["taken"] = pick("rk", "fight-rankings", in2("", "rankings")...), pick("dmg", "fight-damagedone", in2("", "table")...), pick("off", "fight-healing", in2("", "table")...), pick("off", "fight-damagetaken", in2("", "table")...)
			}
			if strings.Contains(q, "casts:") {
				if os.Getenv("WCL_SAMPLE") == "" {
					x["masterData"] = made["actors"]
				}
				for k, p := range map[string][3]string{"casts": {"casts", "events-casts", "events"}, "boss": {"bcasts", "events-boss", "events"}, "buffs": {"buffs", "events-buffs", "events"}, "hits": {"hits", "events-damagedone", "events"}, "done": {"done", "player-damagedone", "table"}, "on": {"on", "player-buffs", "table"}, "off": {"off", "player-debuffs", "table"}} {
					x[k] = pick(p[0], p[1], in2("", p[2])...)
				}
			}
			out["reportData"] = map[string]any{"report": x}
		default:
			t.Error("an unknown question:", q)
		}
		if f.bad != "" {
			fmt.Fprintf(w, `{"data":null,"errors":[{"message":%q}]}`, f.bad)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"data": out})
	}))
	t.Cleanup(f.Close)
	return f
}

const phoneFile = `
WoWMobileDB = {
["apps"] = {
["logs"] = {
["metric"] = "dps",
["ask"] = {
%s
},
},
},
["server"] = {
["ruleset"] = "pvp",
["at"] = 1798436861,
["faction"] = "alliance",
["region"] = "us",
%s},
}
`

func logsAt(t *testing.T, f *fakeWcl) (*app, *logs, func(asks, name string)) {
	root := t.TempDir()
	addons := filepath.Join(root, "Interface", "AddOns")
	sv := filepath.Join(root, "WTF", "Account", "ME", "SavedVariables")
	os.MkdirAll(addons, 0o755)
	os.MkdirAll(sv, 0o755)
	for n, toc := range map[string]string{"WoWMobile": "## Title: WoW Mobile\n## Version: 3", "WoWMobile_Logs": "## Title: WoW Mobile: Logs\n## Version: 0.7\n## Dependencies: WoWMobile\n## IconTexture: Interface\\AddOns\\WoWMobile_Logs\\icon", "Somebodys": "\ufeff## Title: |cffff0000Fish|r Finder\r\n## RequiredDeps: Other, WoWMobile\r\n", "Else": "## Title: Not for the phone\n## OptionalDeps: WoWMobile", "_old_WoWMobile": "## Dependencies: WoWMobile"} {
		os.MkdirAll(filepath.Join(addons, n), 0o755)
		os.WriteFile(filepath.Join(addons, n, n+".toc"), []byte(toc), 0o644)
	}
	pic := append([]byte{0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 0, 1, 0, 32, 0x28}, 10, 20, 200, 255, 0, 0, 0, 0)
	if p := os.Getenv("WCL_ICON"); p != "" {
		pic, _ = os.ReadFile(p)
	}
	os.WriteFile(filepath.Join(addons, "WoWMobile_Logs", "icon.tga"), pic, 0o644)
	for i, n := range []string{"Old-Alt", "Ana-Bell"} {
		d := filepath.Join(root, "WTF", "Account", "ME", "91", n)
		os.MkdirAll(d, 0o755)
		p := filepath.Join(d, "AddOns.txt")
		os.WriteFile(p, nil, 0o644)
		at := time.Now().Add(time.Duration(i-5) * time.Hour)
		os.Chtimes(p, at, at)
	}
	a := newApp(filepath.Join(root), home)
	a.set.AddOns, a.set.LogsOn = addons, true
	a.logs = newLogs(a, f.URL)
	a.logs.pause = 0
	n := 0
	return a, a.logs, func(asks, name string) {
		p := filepath.Join(sv, "WoWMobile.lua")
		os.WriteFile(p, []byte(fmt.Sprintf(phoneFile, asks, name)), 0o644)
		n++
		at := time.Now().Add(time.Duration(n) * time.Millisecond)
		os.Chtimes(p, at, at)
	}
}
func all(l *logs) (n int) {
	for l.step() {
		if n++; n > 300 {
			panic("never ends")
		}
	}
	return n
}

func TestLogs(t *testing.T) {
	f := newFakeWcl(t)
	a, l, phone := logsAt(t, f)
	who := "Ana Bell"
	if os.Getenv("WCL_SAMPLE") != "" {
		who = os.Getenv("WCL_WHO")
	}
	phone("", `["name"] = "`+who+`",`)
	if l.step() || len(f.asked) > 0 {
		t.Fatal("it went online without a key")
	}
	if err := l.setKey("my-id", "wrong"); err == nil || l.key != "" {
		t.Fatal("a wrong key was taken")
	}
	if err := l.setKey(" my-id ", "my-secret\n"); err != nil {
		t.Fatal(err)
	}
	n := all(l)
	t.Log(n, "steps,", len(f.asked), "questions")
	b, err := os.ReadFile(filepath.Join(a.set.AddOns, logsAddon, "Data.lua"))
	if err != nil {
		t.Fatal(err)
	}
	if to := os.Getenv("WCL_OUT"); to != "" {
		os.WriteFile(to, b, 0o644)
	}
	d := readLua(string(b), logsAddon)
	me := str(d, "me")
	if me != low(who)+"@pvp-us" || str(d, "characters", me, "name") != who || len(l.s.Guilds) != 1 || len(l.s.Fights) != 1 || len(l.s.Logs) != 1 {
		t.Fatal("not all of the player is there:", me, len(l.s.Guilds), len(l.s.Fights), len(l.s.Logs), a.j.of("logs"))
	}
	for _, x := range []string{"my-id", "my-secret", "tok"} {
		for _, p := range []string{filepath.Join(a.set.AddOns, logsAddon, "Data.lua"), l.file} {
			if b, _ := os.ReadFile(p); strings.Contains(string(b), `"`+x) {
				t.Error("the key is in", p)
			}
		}
		if v, _ := json.Marshal(a.view()); strings.Contains(string(v), x) {
			t.Error("the page can see the key")
		}
	}
	if os.Getenv("WCL_SAMPLE") != "" {
		return
	}
	g := dig(d, "logs", "abc:11:14")
	if num(g, "casts", "1", "1") != 2.3 || str(g, "casts", "1", "3") != "Big Boss" || num(g, "dots", "11", "1", "2") != 10 || num(g, "dots", "11", "2", "1") != 39 || dig(g, "auras", "1", "own") != true || num(g, "auras", "1", "up") != 50 || str(d, "abilities", "10", "1") != "Stab" || str(d, "zones", "1", "bosses", "1", "2") != "Big Boss" {
		t.Fatal("the fight isn't as it was:", string(b))
	}
	if g := dig(d, "guilds", "5", "rankings", "201"); str(g, "dps", "1", "1") != "Ana Bell" || num(g, "dps", "1", "4") != 99 || str(g, "dps", "1", "6") != "abc" || dig(g, "dps", "3") != nil || num(g, "hps", "1", "5") != 300 {
		t.Error("the guild's rankings:", g)
	}
	if b, _ := os.ReadFile(a.j.path); !strings.Contains(string(b), " logs ok Got ") || !strings.Contains(string(b), "Playing "+who) || strings.Contains(string(b), "my-secret") || strings.Contains(string(b), "my-id") {
		t.Error("the log:", string(b))
	} else if again := newJournal(a.dir).of("logs"); len(again) != len(a.j.of("logs")) || again[len(again)-1] != a.j.of("logs")[len(again)-1] {
		t.Error("the log isn't read again as it was")
	}
	// asked for from the phone
	time.Sleep(10 * time.Millisecond)
	ask := func(kind, key, more string) string {
		return fmt.Sprintf("{\n[\"kind\"] = %q,\n[\"key\"] = %q,\n[\"at\"] = %d,\n%s},\n", kind, key, now()+1, more)
	}
	before := len(f.asked)
	phone(ask("player", "Nobody Here", "")+ask("fight", "abc:11", `["who"] = "Bo Crow",`)+ask("guild", "oak", "")+ask("report", "gone", "")+ask("log", "abc:11:14", ""), `["name"] = "Ana Bell",`)
	all(l)
	for k, want := range map[string]string{"player:Nobody Here": nothing.Error(), "fight:abc:11": "", "guild:oak": "", "report:gone": nothing.Error(), "log:abc:11:14": ""} {
		if x := l.s.Done[k]; x == nil || x.None != want {
			t.Errorf("%s: %+v", k, x)
		}
	}
	if l.s.Logs["abc:11:2"] == nil || len(f.asked)-before > 12 {
		t.Error("the one it was opened for is missing, or it asked too much:", len(f.asked)-before)
	}
	fresh, _ := os.ReadFile(filepath.Join(a.set.AddOns, newAddon, "Data.lua"))
	if s := string(fresh); !strings.Contains(s, "abc:11:2") || !strings.Contains(s, `["player:Nobody Here"]={`) {
		t.Error("what came in since isn't in the small file:", s)
	}
	// a guild that is asked for isn't done before its rankings are there
	delete(l.s.Guilds, "5")
	l.s.Reports = map[string]*kept{}
	l.tries = map[string]int{}
	l.s.Me = ""
	l.me = person{}
	l.wishes = []wish{{kind: "guild", key: "5", at: now() + 5}}
	for l.s.Done["guild:5"] == nil && l.step() {
	}
	fresh, _ = os.ReadFile(filepath.Join(a.set.AddOns, newAddon, "Data.lua"))
	if g := dig(readLua(string(fresh), newAddon), "guilds", "5", "rankings", "201"); str(g, "dps", "1", "1") != "Ana Bell" {
		t.Error("the guild came without its rankings")
	}
	l.s.Me, l.me = me, person{"Ana Bell", "us", "pvp"}
	l.wishes, l.dirty = nil, true
	all(l)
	if n = len(f.asked); all(l) != 0 || len(f.asked) != n {
		t.Error("it asks for the same again")
	}
	// started again: the key and everything else is still there
	l2 := newLogs(a, f.URL)
	l2.pause, a.logs = 0, l2
	if l2.key != "new" || l2.s.Me != me || all(l2) != 0 {
		t.Error("after a restart:", l2.key, l2.s.Me, a.j.of("logs"))
	}
}
func TestLogsTrouble(t *testing.T) {
	f := newFakeWcl(t)
	a, l, phone := logsAt(t, f)
	phone("", "")
	if err := l.setKey("my-id", "my-secret"); err != nil {
		t.Fatal(err)
	}
	f.fail = 500
	l.step()
	if l.why == "" || l.until.IsZero() {
		t.Error("trouble isn't told")
	}
	f.fail, l.until = 429, time.Time{}
	l.step()
	if time.Until(l.until) < 20*time.Minute {
		t.Error("it doesn't stay away", l.until)
	}
	f.fail, l.until = 0, time.Time{}
	f.spent = 600 // more than half is gone: nothing ahead of time, and with more gone, nothing by itself
	all(l)
	if l.me.name != "Ana Bell" || len(l.s.Fights) > 0 || len(l.s.Rankings) == 0 {
		t.Error("points:", l.me, len(l.s.Fights), len(l.s.Rankings))
	}
	f.spent = 2000
	l.s.ZonesAt = 0
	l.step()
	if l.step() || l.why == "" {
		t.Error("over the limit it goes on")
	}
	l.until, f.fail, f.spent = time.Time{}, 401, 0
	l.w.reset, l.s.ZonesAt = time.Time{}, 0
	l.step()
	if l.key != "bad" {
		t.Error("a key that doesn't work any more:", l.key)
	}
	l.dropKey()
	if _, err := os.Stat(l.keyFile); err == nil || l.key != "" {
		t.Error("the key is still there")
	}
	a.set.LogsOff = true
	if l.step() {
		t.Error("it is off")
	}
}
func TestReadLua(t *testing.T) {
	v := readLua("X = 1\nWoWMobileDB = { -- [1]\n[\"a\"] = { 1, \"b\\\"}\\n\", { [\"c\"] = -2.5, }, }, [5] = true, [\"e\"] = nil }\n", "WoWMobileDB")
	if num(v, "a", "1") != 1 || str(v, "a", "2") != "b\"}\n" || num(v, "a", "3", "c") != -2.5 || dig(v, "5") != true {
		t.Fatal(v)
	}
	for _, s := range []string{"WoWMobileDB = {", "WoWMobileDB = { [", "WoWMobileDB = \"", "WoWMobileDB", "WoWMobileDB = { [\"a\"", "WoWMobileDB = ]]"} {
		readLua(s, "WoWMobileDB")
	}
}

func TestExtensions(t *testing.T) {
	a, _, _ := logsAt(t, newFakeWcl(t))
	phone, apps := extensions(a.set.AddOns)
	if phone != "3" || len(apps) != 2 || apps[0].Name != "Fish Finder" || apps[1].Name != "Logs" || !apps[1].Icon || apps[0].Icon {
		t.Fatal(phone, apps)
	}
	b, _ := os.ReadFile(apps[1].icon)
	p, err := tgaToPng(b)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(p))
	if r, g, _, _ := img.At(0, 0).RGBA(); err != nil || r>>8 != 200 || g>>8 != 20 {
		t.Error("wrong colors", r>>8, g>>8, err)
	}
	for i := range b {
		tgaToPng(b[:i])
	}
	if _, apps := extensions(filepath.Join(a.set.AddOns, "nowhere")); apps != nil {
		t.Error("apps out of nothing")
	}
}
