-- Live: real prices, from the file the companion writes (WoWMobile_MarketData, loaded before this addon).
-- When it is there it takes the place of the sample prices in Prices.lua. What isn't known stays unknown: no price is made up.
local _, M = ...
local D = rawget(_G, "WoWMobile_MarketData")
if type(D) ~= "table" or D.v ~= 1 or type(D.items) ~= "table" or not next(D.items) then return end
M.SAMPLE, M.LIVE = false, true
M.at = tonumber(D.at) or 0

local REALM = { pvp = "PvP", pve = "PvE", rp = "RP", rppvp = "RP PvP", ["rp-pvp"] = "RP PvP" }
do
	local kind, region = tostring(D.realm):match("^(.-)%-forever%-(%a+)$")
	M.house = (kind and (REALM[kind] or kind) .. " " .. region:upper() or tostring(D.realm)) .. " " .. tostring(D.faction):gsub("^%l", string.upper)
end

M.items, M.byID = {}, {}
for id, r in pairs(D.items) do
	if type(id) == "number" and type(r) == "table" and tonumber(r.p) and tonumber(r.t) then
		local it = { id = id, name = tostring(r.n or id), live = r }
		M.items[#M.items + 1], M.byID[id] = it, it
	end
end
table.sort(M.items, function(a, b) return a.id < b.id end)
D.items = nil

-- an item's points, read when they are first needed: times, prices, amounts (false: not known)
local function points(it)
	local h = it.points
	if h then return h end
	h = { t = {}, p = {}, q = {} }
	for t, p, q in tostring(it.live.h or ""):gmatch("(%d+),(%d+),(%-?%d+)") do
		local n = #h.t + 1
		h.t[n], h.p[n], q = tonumber(t), tonumber(p), tonumber(q)
		h.q[n] = q >= 0 and q or false
	end
	if #h.t == 0 then h.t[1], h.p[1], h.q[1] = it.live.t, it.live.p, it.live.q end
	it.points, it.live.h = h, nil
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
	local h = points(it)
	return math.max(1, math.min(hours + math.max(0, time() - h.t[#h.t]) / 3600, M.Span(it)))
end
function M.Known(it, hours, amounts) -- how many points lie in the last hours
	local h, from, n = points(it), time() - hours * 3600, 0
	for i, t in ipairs(h.t) do if t >= from and (not amounts or h.q[i]) then n = n + 1 end end
	return n
end
-- the change over some hours, or nil when nobody knows the price that long ago
function M.Move(it, hours)
	local h = points(it)
	local then_, near = h.t[#h.t] - hours * 3600, nil
	for i, t in ipairs(h.t) do
		local d = math.abs(t - then_)
		if i < #h.t and d <= math.max(2, hours * .12) * 3600 and (not near or d < near[1]) then near = { d, h.p[i] } end
	end
	return near and near[2] > 0 and h.p[#h.p] / near[2] - 1 or nil
end
function M.Day(it, d, from, to) -- what was measured then, or nil
	local a, b = from or d * 24, to or d * 24 + 24
	local h, now = points(it), time()
	local o
	for i, t in ipairs(h.t) do
		local ago = (now - t) / 3600
		if ago >= a and ago < b then
			local p = h.p[i]
			o = o or { low = p, high = p, open = p, sum = 0, n = 0, many = 0, m = 0 }
			o.low, o.high, o.close, o.sum, o.n = math.min(o.low, p), math.max(o.high, p), p, o.sum + p, o.n + 1
			if h.q[i] then o.many, o.m = o.many + h.q[i], o.m + 1 end
		end
	end
	if not o then return end
	o.usual, o.listed = o.sum / o.n, o.m > 0 and o.many / o.m or nil
	return o
end
M.RANGES = { { "1D", 24, "today" }, { "1W", 168, "this week" }, { "1M", 720, "this month" } }

function M.Ago(t)
	local m = math.max(0, math.floor((time() - t) / 60))
	if m < 1 then return "just now" elseif m < 90 then return m .. " min ago" elseif m < 2880 then return math.floor(m / 60 + .5) .. " hours ago" end
	return math.floor(m / 1440 + .5) .. " days ago"
end
function M.Note()
	local s = "Prices from wowauctions.net, " .. M.house .. ", " .. M.Ago(M.at) .. "."
	if time() - M.at > 4 * 3600 then s = s .. " If they stay this old, check that the companion is running." end
	return s
end
