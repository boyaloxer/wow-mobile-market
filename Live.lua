-- Copyright (C) 2026 boyaloxer
-- SPDX-License-Identifier: GPL-2.0-only
-- Live: real prices, from the file the dock writes (the addon WoWMobile_MarketData, loaded when the Market app is opened).
-- When it is there it takes the place of the sample prices in Prices.lua. What isn't known stays unknown: no price is made up.
-- When it isn't, the app says what to do (Setup in Market.lua). Samples only show when the player asks for them.
local _, M = ...
local DATA = "WoWMobile_MarketData"
local RULES = { pvp = "PvP", normal = "Normal", rp = "Roleplay", rppvp = "Roleplay PvP", hardcore = "Hardcore" }
local HOUSE = { alliance = "Alliance", horde = "Horde", neutral = "Blackwater" }
local function called(region, ruleset, faction) return ("%s %s %s"):format(tostring(region):upper(), RULES[ruleset] or tostring(ruleset), HOUSE[faction] or tostring(faction)) end

-- has the game found the prices' addon? It looks for new ones only when it starts. nil: this client can't tell
function M.Found()
	local there = C_AddOns and C_AddOns.DoesAddOnExist
	if there then return there(DATA) and true or false end
end
function M.LoadLive()
	if M.tried then return M.LIVE end
	M.tried = true
	local load = C_AddOns and C_AddOns.LoadAddOn or LoadAddOn
	if load then
		local ok, loaded, why = pcall(load, DATA)
		if ok and not loaded then M.why = why end -- "DISABLED" and the like
	end
	local D = rawget(_G, DATA)
	if type(D) ~= "table" or D.v ~= 2 or type(D.items) ~= "table" or not next(D.items) then return false end
	local days, hours, at = D.days or {}, D.hours or {}, tonumber(D.at) or 0
	M.SAMPLE, M.LIVE, M.at = false, true, at
	M.house = called(D.region, D.ruleset, D.faction)
	-- the auction house of this character, when the prices are for another one. (Blackwater is open to both sides.)
	local me = WoWMobile.GetServer and WoWMobile:GetServer()
	if me and me.region and me.ruleset and me.faction and (me.region ~= D.region or me.ruleset ~= D.ruleset or me.faction ~= D.faction and D.faction ~= "neutral") then
		M.mine = called(me.region, me.ruleset, me.faction)
	end
	M.items, M.byID = {}, {}
	for id, r in pairs(D.items) do
		if type(id) == "number" and type(r) == "table" and tonumber(r.p) then
			local it = { id = id, name = tostring(r.n or id), live = r }
			M.items[#M.items + 1], M.byID[id] = it, it
		end
	end
	table.sort(M.items, function(a, b) return a.id < b.id end)
	_G[DATA] = nil

	-- "3,,4" ending at the newest of n columns: calls fn(column, value) for the known ones
	local function each(row, n, fn)
		if not row then return end
		local _, commas = row:gsub(",", "")
		local i = n - commas
		for v in (row .. ","):gmatch("(%d*),") do
			if v ~= "" and i >= 1 then fn(i, tonumber(v)) end
			i = i + 1
		end
	end
	-- the newest eight days of an item, today first: read from the end of its row, without taking the whole row apart
	local today = days[#days] == math.floor(at / 86400) * 86400
	local function recent(it)
		if it.recent then return it.recent end
		local l, d = {}, it.live.d or ""
		local stop = #d
		for i = 1, 8 do
			if stop < 1 then break end
			local from = stop
			while from > 0 and d:byte(from) ~= 44 do from = from - 1 end -- back to the comma
			l[i] = tonumber(d:sub(from + 1, stop)) or false
			stop = from - 1
			if from == 0 then break end
		end
		if not today then table.insert(l, 1, false) end
		it.recent = l
		return l
	end
	-- an item's points, read when they are first needed: times, prices, amounts and the day's lowest (false: not known)
	local function points(it)
		local h = it.points
		if h then return h end
		h = { t = {}, p = {}, q = {}, l = {} }
		it.points = h
		recent(it)
		if it.six == nil then it.six = M.Six(it) or false end
		local r = it.live
		local fine = {} -- the newest part, by the hour
		if r.w then
			for t, p, q in r.w:gmatch("(%d+),(%d+),(%d+)") do fine[#fine + 1] = { tonumber(t), tonumber(p), tonumber(q) } end
		else
			local by = {}
			each(r.h, #hours, function(i, v) by[i] = { hours[i], v, false } end)
			each(r.hq, #hours, function(i, v) if by[i] then by[i][3] = v end end)
			for i = 1, #hours do if by[i] then fine[#fine + 1] = by[i] end end
		end
		if not fine[1] or fine[#fine][1] < at then fine[#fine + 1] = { at, r.p, r.q } end
		if r.c and fine[1][1] > at - 82800 then -- the price a day ago, from the change since
			table.insert(fine, 1, { at - 86400, math.floor(r.p / (1 + r.c / 100) + .5), false })
		end
		-- before that by the day: a day's price stands at its noon
		local by = {}
		each(r.d, #days, function(i, v) by[i] = { days[i] + 43200, v, false, false } end)
		each(r.dq, #days, function(i, v) if by[i] then by[i][3] = v end end)
		each(r.dl, #days, function(i, v) if by[i] then by[i][4] = v end end)
		local function add(e) local n = #h.t + 1 h.t[n], h.p[n], h.q[n], h.l[n] = e[1], e[2], e[3], e[4] or false end
		for i = 1, #days do if by[i] and by[i][1] < fine[1][1] - 7200 then add(by[i]) end end
		for _, e in ipairs(fine) do add(e) end
		r.d, r.dq, r.dl, r.h, r.hq, r.w = nil, nil, nil, nil, nil, nil
		return h
	end
	-- the last point at or before a time (0: it is older than all)
	local function before(h, t)
		local lo, hi = 0, #h.t
		while lo < hi do
			local mid = math.floor((lo + hi + 1) / 2)
			if h.t[mid] <= t then lo = mid else hi = mid - 1 end
		end
		return lo
	end

	function M.Price(it, ago) -- between two known points: on the line from one to the other
		if ago <= 0 then return it.live.p end
		local h, t = points(it), time() - ago * 3600
		local i = before(h, t)
		if i == 0 then return h.p[1] elseif i == #h.t then return h.p[i] end
		return h.p[i] + (h.p[i + 1] - h.p[i]) * (t - h.t[i]) / (h.t[i + 1] - h.t[i])
	end
	function M.Listed(it, ago)
		if not ago or ago <= 0 then return tonumber(it.live.q) or 0 end
		local h, t = points(it), time() - ago * 3600
		local best, off
		for i, q in ipairs(h.q) do
			local d = q and math.abs(h.t[i] - t)
			if d and (not off or d < off) then best, off = q, d end
		end
		return best or 0
	end
	function M.Span(it) return (time() - points(it).t[1]) / 3600 end -- hours that are known
	function M.Back(it, hours) -- a range counts back from the last scan, and no further than is known
		return math.max(1, math.min(hours + math.max(0, time() - at) / 3600, M.Span(it)))
	end
	function M.Known(it, hours, amounts) -- how many points lie in the last hours
		local h, from, n = points(it), time() - hours * 3600, 0
		for i, t in ipairs(h.t) do if t >= from and (not amounts or h.q[i]) then n = n + 1 end end
		return n
	end
	-- the change over some hours, or nil when nobody knows the price that long ago
	function M.Move(it, hours)
		local r = it.live
		local c = hours <= 24 and r.c or hours <= 168 and hours > 24 and r.c7 or hours > 168 and hours <= 720 and r.c30 or hours > 720 and r.ca
		return c and c / 100 or nil
	end
	local function middle(l, from, to)
		local v = {}
		for i = from, math.min(to, #l) do if l[i] then v[#v + 1] = l[i] end end
		table.sort(v)
		return v[math.floor(#v / 2) + 1], #v
	end
	function M.Six(it) -- the middle of our own scans in the last six hours, once there are three
		local v, r = {}, it.live
		if r.h and #hours >= 3 then
			local i = #hours - select(2, r.h:gsub(",", ""))
			for p in (r.h .. ","):gmatch("(%d*),") do
				if p ~= "" and hours[i] and hours[i] >= at - 6 * 3600 then v[#v + 1] = tonumber(p) end
				i = i + 1
			end
		end
		if #v >= 3 then return (middle(v, 1, #v)) end
	end
	-- is a rise more than noise? n: one of M.NOISE
	function M.Real(it, hours_, move, n)
		local r = it.live
		if r.q < n.listed or (r.s or 0) < n.sold or r.p < n.worth then return false end
		local was = r.p / (1 + move)
		if was < n.worth then return false end
		if not n.held then return true end
		local l = recent(it)
		if hours_ <= 24 then
			local now, usual, known = l[1] or nil, middle(l, 2, 8)
			it.six = it.six == nil and (M.Six(it) or false) or it.six
			if now and now <= was or it.six and it.six <= was then return false end -- up in this scan only
			return known < 3 or r.p > usual * 1.03 -- and not just back from a cheap day
		end
		local usual, known = middle(l, 1, hours_ <= 168 and 3 or 7)
		return known == 0 or usual > was
	end
	function M.Day(it, d, from, to) -- what was measured then, or nil
		local a, b = from or d * 24, to or d * 24 + 24
		local h, now = points(it), time()
		local o
		for i, t in ipairs(h.t) do
			local ago = (now - t) / 3600
			if ago >= a and ago < b then
				local p, l = h.p[i], h.l[i] or h.p[i]
				o = o or { low = l, high = p, open = p, sum = 0, n = 0, many = 0, m = 0 }
				o.low, o.high, o.close, o.sum, o.n = math.min(o.low, l), math.max(o.high, p), p, o.sum + p, o.n + 1
				if h.q[i] then o.many, o.m = o.many + h.q[i], o.m + 1 end
			end
		end
		if not o then return end
		o.usual, o.listed = o.sum / o.n, o.m > 0 and o.many / o.m or nil
		return o
	end
	-- lowest, highest and usual (the middle one of the days) in the last 30 days
	function M.Month(it)
		local h, lo, hi, mid = points(it), math.huge, 0, {}
		for i, t in ipairs(h.t) do
			if t >= at - 30.6 * 86400 then
				lo, hi = math.min(lo, h.l[i] or h.p[i]), math.max(hi, h.p[i])
				if i == #h.t or math.floor(t / 86400) ~= math.floor(h.t[i + 1] / 86400) then mid[#mid + 1] = h.p[i] end
			end
		end
		if #mid < 5 then return end
		table.sort(mid)
		return math.min(lo, it.live.m or lo), hi, mid[math.floor(#mid / 2) + 1]
	end
	M.RANGES = { { "1D", 24, "today" }, { "1W", 168, "this week" }, { "1M", 720, "this month" }, { "All", math.max(744, days[1] and (at - days[1]) / 3600 or 0), "since " .. M.DayName(days[1] and math.floor((time() - days[1]) / 86400) or 31) } }
	function M.Note()
		local s = "Data by Umbral Market (umbralmarket.com/forever), " .. M.house .. ", " .. M.Ago(at) .. "."
		if time() - at > 4 * 3600 then s = s .. " If prices stay this old, check that the dock is running." end
		return s
	end
	return true
end

function M.Ago(t)
	local m = math.max(0, math.floor((time() - t) / 60))
	if m < 1 then return "just now" elseif m < 90 then return m .. " min ago" elseif m < 2880 then return math.floor(m / 60 + .5) .. " hours ago" end
	return math.floor(m / 1440 + .5) .. " days ago"
end
