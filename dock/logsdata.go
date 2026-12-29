// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

// What the Logs app reads: Warcraft Logs' answers made small. The addon's Data.lua says what is in it.

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type obj = map[string]any
type list = []any

func r1(f float64) float64 { return math.Round(f*10) / 10 }
func r2(f float64) float64 { return math.Round(f*100) / 100 }
func secs(ms float64) any  { return r1(ms / 1000) }
func when(ms float64) any  { return math.Floor(ms / 1000) }
func or(v any, more ...any) any {
	for _, m := range append(list{v}, more...) {
		if m != nil && m != "" {
			return m
		}
	}
	return nil
}
func id(f float64) string { return strconv.FormatInt(int64(f), 10) }

// as the game's own lower() does it: only a to z
func low(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}
func charKey(name, server, region string) string { return low(name + "@" + server + "-" + region) }
func slug(server string) string                  { return strings.ReplaceAll(low(server), " ", "-") }

var rankIn = regexp.MustCompile(` \(Rank \d+\)$`)

func ability(ab obj, guid float64, name, icon string) {
	if k := id(guid); ab[k] == nil && name != "" {
		ab[k] = list{rankIn.ReplaceAllString(name, ""), or(strings.TrimSuffix(icon, ".jpg"))}
	}
}

func zonesOf(d any) (out list) {
	for _, z := range arr(d, "worldData", "zones") {
		bosses := list{}
		for _, e := range arr(z, "encounters") {
			bosses = append(bosses, list{num(e, "id"), str(e, "name")})
		}
		if len(bosses) > 0 && len(out) < 3 { // the newest three
			out = append(out, obj{"id": num(z, "id"), "name": str(z, "name"), "bosses": bosses})
		}
	}
	return out
}

func ranksOf(rankings any, speed bool, most int) list {
	rows := list{}
	for _, k := range arr(rankings, "rankings") {
		if len(rows) >= most {
			break
		}
		row := obj{"server": dig(k, "server", "name"), "region": dig(k, "server", "region"), "code": dig(k, "report", "code"), "f": dig(k, "report", "fightID"), "t": when(num(k, "startTime")), "s": secs(num(k, "duration")), "g": dig(k, "guild", "name"), "gid": dig(k, "guild", "id")}
		if speed {
			row["deaths"] = dig(k, "deaths")
		} else {
			row["name"], row["class"], row["spec"], row["v"], row["ilvl"] = dig(k, "name"), dig(k, "class"), dig(k, "spec"), r1(num(k, "amount")), dig(k, "bracketData")
		}
		rows = append(rows, row)
	}
	return rows
}

// c: the character with an answer to zoneRankings for each zone (z<id>). Its key and what is known.
func characterOf(c any, zones list, classes map[int]string) (string, obj) {
	region := low(str(c, "server", "region", "slug"))
	out := obj{"name": dig(c, "name"), "class": classes[int(num(c, "classID"))], "server": dig(c, "server", "name"), "region": region, "level": dig(c, "level"), "zones": obj{}, "bosses": obj{}}
	if g := arr(c, "guilds"); len(g) > 0 {
		out["g"], out["gid"] = dig(g[0], "name"), dig(g[0], "id")
	}
	for _, z := range zones {
		r := dig(c, "z"+id(num(z, "id")))
		rows := obj{}
		for _, e := range arr(r, "rankings") {
			if num(e, "totalKills") == 0 {
				continue
			}
			rows[id(num(e, "encounter", "id"))] = obj{"best": dig(e, "rankPercent"), "med": dig(e, "medianPercent"), "kills": dig(e, "totalKills"), "v": dig(e, "bestAmount"), "fast": secs(num(e, "fastestKill")), "points": dig(e, "allStars", "points"), "rank": dig(e, "allStars", "rank"), "spec": dig(e, "spec")}
		}
		if len(rows) == 0 {
			continue
		}
		var a any
		if l := arr(r, "allStars"); len(l) > 0 {
			a = l[0]
		}
		out["zones"].(obj)[id(num(z, "id"))] = obj{"best": or(dig(r, "bestPerformanceAverage"), 0.0), "med": or(dig(r, "medianPerformanceAverage"), 0.0), "metric": dig(r, "metric"), "points": dig(a, "points"), "most": dig(a, "possiblePoints"), "rank": dig(a, "rank"), "regionrank": dig(a, "regionRank"), "serverrank": dig(a, "serverRank"), "bosses": rows}
		out["spec"] = or(out["spec"], dig(a, "spec"))
	}
	return charKey(str(c, "name"), str(c, "server", "name"), region), out
}
func parsesOf(e any) list {
	out := list{}
	for _, x := range arr(e, "ranks") {
		out = append(out, obj{"p": num(x, "rankPercent"), "t": when(num(x, "startTime")), "v": dig(x, "amount"), "s": secs(num(x, "duration")), "ilvl": dig(x, "bracketData"), "spec": dig(x, "spec"), "code": dig(x, "report", "code"), "f": dig(x, "report", "fightID"), "g": dig(x, "guild", "name")})
	}
	return out
}

func guildOf(g any, zones list, classes map[int]string) obj {
	three := func(x any) any {
		if x == nil {
			return nil
		}
		l := list{}
		for _, w := range []string{"worldRank", "regionRank", "serverRank"} {
			l = append(l, list{or(dig(x, w, "number"), false), or(dig(x, w, "color"), false)})
		}
		return l
	}
	out := obj{"name": dig(g, "name"), "server": dig(g, "server", "name"), "region": low(str(g, "server", "region", "slug")), "faction": dig(g, "faction", "name"), "size": dig(g, "members", "total"), "ranks": obj{}}
	for _, z := range zones {
		if r := dig(g, "z"+id(num(z, "id"))); num(r, "progress", "worldRank", "number") > 0 || num(r, "speed", "worldRank", "number") > 0 {
			out["ranks"].(obj)[id(num(z, "id"))] = obj{"progress": three(dig(r, "progress")), "speed": three(dig(r, "speed")), "raid": three(dig(r, "completeRaidSpeed"))}
		}
	}
	members := list{}
	for _, page := range []string{"members", "m2", "m3"} {
		for _, m := range arr(g, page, "data") {
			members = append(members, list{dig(m, "name"), or(classes[int(num(m, "classID"))], false), dig(m, "guildRank")})
		}
	}
	out["members"] = members
	return out
}
func reportOf(x any) obj {
	fights := list{}
	for _, f := range arr(x, "fights") {
		if num(f, "encounterID") > 0 {
			fights = append(fights, obj{"id": dig(f, "id"), "b": dig(f, "encounterID"), "name": dig(f, "name"), "kill": dig(f, "kill") == true, "t": when(num(x, "startTime") + num(f, "startTime")), "s": secs(num(f, "endTime") - num(f, "startTime")), "left": dig(f, "fightPercentage"), "size": dig(f, "size")})
		}
	}
	return obj{"title": dig(x, "title"), "t": when(num(x, "startTime")), "zone": dig(x, "zone", "id"), "zname": dig(x, "zone", "name"), "owner": dig(x, "owner", "name"), "g": dig(x, "guild", "name"), "gid": dig(x, "guild", "id"), "fights": fights}
}

// who did how well in the kills of a report: { boss, fight, 1 for healing, name, class, spec, parse, amount }
func parsesIn(r any) list {
	out := list{}
	for i, m := range []string{"dps", "hps"} {
		for _, f := range arr(r, m, "data") {
			for _, role := range []string{"tanks", "healers", "dps"} {
				if (role == "healers") != (m == "hps") {
					continue
				}
				for _, p := range arr(f, "roles", role, "characters") {
					if n := str(p, "name"); n != "" && dig(p, "rankPercent") != nil {
						out = append(out, list{num(f, "encounter", "id"), num(f, "fightID"), float64(i), n, str(p, "class"), str(p, "spec"), num(p, "rankPercent"), r1(num(p, "amount"))})
					}
				}
			}
		}
	}
	return out
}

// the best parse of each member on each boss: { [boss] = { dps = { { name, class, spec, parse, amount, code, fight }, ... }, hps = the same } }
func guildRanks(reports map[string]list, members list, size int) obj {
	in := map[string]bool{}
	for _, m := range members {
		in[low(m.(list)[0].(string))] = true
	}
	all := len(members) >= size // else a member could be missing from the list, and nobody is left out
	best := map[string]map[string]list{}
	for code, x := range reports {
		for _, e := range x {
			p := e.(list)
			name := p[3].(string)
			if all && !in[low(name)] {
				continue
			}
			k := id(p[0].(float64)) + ":" + []string{"dps", "hps"}[int(p[2].(float64))]
			if best[k] == nil {
				best[k] = map[string]list{}
			}
			was := best[k][name]
			if was == nil || p[6].(float64) > was[3].(float64) || p[6] == was[3] && p[7].(float64) > was[4].(float64) {
				best[k][name] = list{name, p[4], p[5], p[6], p[7], code, p[1]}
			}
		}
	}
	out := obj{}
	for k, who := range best {
		boss, metric, _ := strings.Cut(k, ":")
		rows := list{}
		for _, p := range who {
			rows = append(rows, p)
		}
		sort.Slice(rows, func(i, j int) bool {
			x, y := rows[i].(list), rows[j].(list)
			if x[3] != y[3] {
				return x[3].(float64) > y[3].(float64)
			}
			return x[4].(float64) > y[4].(float64) || x[4] == y[4] && x[0].(string) < y[0].(string)
		})
		if out[boss] == nil {
			out[boss] = obj{}
		}
		out[boss].(obj)[metric] = rows
	}
	return out
}

// r: a report with one fight, its rankings, and the tables dmg, heal and taken
func fightOf(r any, ab obj, classes map[int]string) obj {
	l := arr(r, "fights")
	if len(l) == 0 {
		return nil
	}
	f := l[0]
	t0, t1 := num(f, "startTime"), num(f, "endTime")
	var rk any
	if d := arr(r, "rankings", "data"); len(d) > 0 {
		rk = d[0]
	}
	type score struct{ p, spec any }
	parse := map[string]score{}
	for _, role := range []string{"tanks", "healers", "dps"} {
		for _, p := range arr(rk, "roles", role, "characters") {
			if parse[str(p, "name")].p == nil {
				parse[str(p, "name")] = score{dig(p, "rankPercent"), dig(p, "spec")}
			}
		}
	}
	known := map[string]bool{}
	for _, c := range classes {
		known[c] = true
	}
	players, order := map[float64]obj{}, list{}
	for _, t := range [][2]string{{"dmg", "dmg"}, {"heal", "heal"}, {"taken", "taken"}} {
		for _, e := range arr(r, t[1], "data", "entries") {
			if !known[str(e, "type")] {
				continue // pets and such
			}
			p := players[num(e, "id")]
			if p == nil {
				p = obj{"id": dig(e, "id"), "name": dig(e, "name"), "class": dig(e, "type"), "ilvl": dig(e, "itemLevel"), "active": obj{}, "p": parse[str(e, "name")].p}
				players[num(e, "id")] = p
				order = append(order, p)
			}
			if _, spec, ok := strings.Cut(str(e, "icon"), "-"); ok {
				p["spec"] = or(p["spec"], spec)
			}
			p["spec"] = or(p["spec"], parse[str(e, "name")].spec)
			p[t[0]] = num(e, "total")
			p["active"].(obj)[t[0]] = secs(num(e, "activeTime"))
			if t[0] == "dmg" {
				most := list{}
				for _, a := range arr(e, "abilities") {
					ability(ab, num(a, "guid"), str(a, "name"), str(a, "icon"))
					most = append(most, list{num(a, "guid"), num(a, "total")})
				}
				p["ab"] = most
			}
		}
	}
	return obj{"b": dig(f, "encounterID"), "name": dig(f, "name"), "code": dig(r, "code"), "f": dig(f, "id"), "kill": dig(f, "kill") == true, "t": when(num(r, "startTime") + t0), "s": secs(t1 - t0), "size": dig(f, "size"), "g": dig(r, "guild", "name"), "gid": dig(r, "guild", "id"), "deaths": dig(rk, "deaths"), "players": order}
}

// r: a report with one fight, its actors and abilities, the events casts, boss, buffs and hits, and the tables done, on and off of one player
func logOf(r any, who float64, ab obj) obj {
	l := arr(r, "fights")
	if len(l) == 0 {
		return nil
	}
	t0, t1 := num(l[0], "startTime"), num(l[0], "endTime")
	long := t1 - t0
	rel := func(t float64) float64 { return r1((t - t0) / 1000) }
	names, spells := map[float64]string{}, map[float64]any{}
	for _, a := range arr(r, "masterData", "actors") {
		names[num(a, "id")] = str(a, "name")
	}
	for _, a := range arr(r, "masterData", "abilities") {
		spells[num(a, "gameID")] = a
	}
	know := func(a float64) { ability(ab, a, str(spells[a], "name"), str(spells[a], "icon")) }
	casts := func(what string) (out list) {
		for _, e := range arr(r, what, "data") {
			if str(e, "type") == "cast" {
				a := num(e, "abilityGameID")
				know(a)
				c := list{rel(num(e, "timestamp")), a}
				if n := names[num(e, "targetID")]; n != "" {
					c = append(c, n)
				}
				out = append(out, c)
			}
		}
		return out
	}
	out := obj{"casts": casts("casts"), "boss": casts("boss")}
	damage := append(list{}, arr(r, "done", "data", "entries")...)
	sort.SliceStable(damage, func(i, j int) bool { return num(damage[i], "total") > num(damage[j], "total") })
	for i, e := range damage {
		ability(ab, num(e, "guid"), str(e, "name"), str(e, "abilityIcon"))
		row := obj{"a": num(e, "guid"), "v": num(e, "total"), "uses": dig(e, "uses"), "n": num(e, "hitCount") + num(e, "tickCount"), "crit": num(e, "critHitCount") + num(e, "critTickCount"), "miss": num(e, "missCount") + num(e, "tickMissCount"), "ticks": num(e, "tickCount") > num(e, "hitCount")}
		if u := num(e, "uptime"); u > 0 && long > 0 {
			row["up"] = math.Round(100 * u / long)
		}
		damage[i] = row
	}
	out["damage"] = damage
	own := map[float64]bool{}
	for _, e := range arr(r, "buffs", "data") {
		if num(e, "targetID") == who {
			own[num(e, "abilityGameID")] = true
		}
	}
	auras := list{}
	for _, k := range [][2]string{{"buff", "on"}, {"debuff", "off"}} {
		for _, a := range arr(r, k[1], "data", "auras") {
			ability(ab, num(a, "guid"), str(a, "name"), str(a, "abilityIcon"))
			on := list{}
			for _, b := range arr(a, "bands") {
				on = append(on, list{max(0, rel(num(b, "startTime"))), min(r1(long/1000), rel(num(b, "endTime")))})
			}
			row := obj{"a": num(a, "guid"), "kind": k[0], "up": math.Round(100 * num(a, "totalUptime") / max(1, long)), "n": num(a, "totalUses"), "on": on}
			if k[0] == "buff" && own[num(a, "guid")] {
				row["own"] = true
			}
			auras = append(auras, row)
		}
	}
	sort.SliceStable(auras, func(i, j int) bool {
		x, y := auras[i].(obj), auras[j].(obj)
		if (x["own"] != nil) != (y["own"] != nil) {
			return x["own"] != nil
		}
		return x["up"].(float64) > y["up"].(float64)
	})
	out["auras"] = auras
	// damage over time: from the cast to its last tick
	ticks, pressed := map[float64][]float64{}, map[float64][]float64{}
	for _, e := range arr(r, "hits", "data") {
		if dig(e, "tick") == true {
			ticks[num(e, "abilityGameID")] = append(ticks[num(e, "abilityGameID")], rel(num(e, "timestamp")))
		}
	}
	c, _ := out["casts"].(list)
	for _, x := range c {
		l := x.(list)
		pressed[l[1].(float64)] = append(pressed[l[1].(float64)], l[0].(float64))
	}
	dots := obj{}
	for a, ts := range ticks {
		know(a)
		var on [][2]float64
		cs := pressed[a]
		if len(cs) > 0 && len(ts) <= len(cs)+1 { // one hit at the end
			for _, from := range cs {
				to := from
				for _, t := range ts {
					if t >= from {
						to = t
						break
					}
				}
				on = append(on, [2]float64{from, to})
			}
		} else {
			step := 4.0
			if len(cs) > 0 {
				step = 3.6
			}
			marks := append(append([]float64{}, cs...), ts...)
			sort.Float64s(marks)
			for _, t := range marks {
				if n := len(on); n > 0 && r1(t-on[n-1][1]) <= step {
					on[n-1][1] = t
				} else {
					on = append(on, [2]float64{t, t})
				}
			}
		}
		out1 := list{}
		for _, b := range on {
			if b[1] > b[0] {
				out1 = append(out1, list{b[0], b[1]})
			}
		}
		if len(out1) > 0 {
			dots[id(a)] = out1
		}
	}
	out["dots"] = dots
	return out
}

var plainKey, allDigits = regexp.MustCompile(`^[a-z]\w*$`), regexp.MustCompile(`^[1-9]\d{0,14}$`)

func luaValue(b *strings.Builder, v any) {
	switch x := v.(type) {
	case nil:
		b.WriteString("nil")
	case bool:
		fmt.Fprint(b, x)
	case string:
		b.WriteString(luaText(x))
	case int64:
		b.WriteString(strconv.FormatInt(x, 10))
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			x = 0
		}
		b.WriteString(strconv.FormatFloat(r2(x), 'f', -1, 64))
	case list:
		b.WriteByte('{')
		for i, e := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			luaValue(b, e)
		}
		b.WriteByte('}')
	case obj:
		keys := make([]string, 0, len(x))
		for k, e := range x {
			if e != nil {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		b.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				b.WriteByte(',')
			}
			switch {
			case allDigits.MatchString(k):
				b.WriteString("[" + k + "]=")
			case plainKey.MatchString(k):
				b.WriteString(k + "=")
			default:
				b.WriteString("[" + luaText(k) + "]=")
			}
			luaValue(b, x[k])
		}
		b.WriteByte('}')
	default:
		b.WriteString("nil")
	}
}
