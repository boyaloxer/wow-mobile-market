-- Prices: SAMPLE PRICES, made up by a formula, so the app can be used before players share real ones. Only this file knows that:
-- the screens ask for M.items, M.Price, M.Listed, M.Day, M.Series and M.Own. Icons, names, bag counts and dates are the game's.
local _, M = ...
local DIR = "Interface\\AddOns\\WoWMobile_Market\\icons\\"
M.SAMPLE = true
M.items, M.byID = {}, {}
-- item id, name, kind (and what it is, if not that), copper, how lively, trend a day, usually listed, our own picture
for i, r in ipairs({
	{ 13468, "Black Lotus", "Herbs", 1420000, 1.25, .004, 22, pic = "lotus" },
	{ 13463, "Dreamfoil", "Herbs", 11800, .8, -.002, 940, pic = "leaf" },
	{ 13465, "Mountain Silversage", "Herbs", 16400, .8, .003, 610, pic = "sage" },
	{ 8838, "Sungrass", "Herbs", 5200, .8, .001, 720, pic = "leaf" },
	{ 3821, "Goldthorn", "Herbs", 3900, .8, .002, 480, pic = "leaf" },
	{ 3356, "Kingsblood", "Herbs", 1700, .8, -.001, 650, pic = "lotus" },
	{ 2447, "Peacebloom", "Herbs", 310, .9, -.003, 1500, pic = "sage" },
	{ 12360, "Arcanite Bar", "Metal", 486000, .7, .002, 74, pic = "arcanite" },
	{ 12363, "Arcane Crystal", "Metal", 431000, .75, .002, 58, pic = "crystal" },
	{ 12359, "Thorium Bar", "Metal", 7900, .75, -.001, 1310, pic = "thorium" },
	{ 3860, "Mithril Bar", "Metal", 4300, .75, .001, 980, pic = "arcanite" },
	{ 3575, "Iron Bar", "Metal", 2100, .75, .001, 870, pic = "thorium" },
	{ 2840, "Copper Bar", "Metal", 420, .8, -.002, 1900, pic = "thorium" },
	{ 14342, "Mooncloth", "Cloth", 158000, .8, .001, 96, pic = "moon" },
	{ 14047, "Runecloth", "Cloth", 1150, .7, -.003, 5200, pic = "cloth" },
	{ 4338, "Mageweave Cloth", "Cloth", 980, .7, -.002, 3900, pic = "cloth" },
	{ 4306, "Silk Cloth", "Cloth", 640, .7, -.001, 4400, pic = "cloth" },
	{ 2592, "Wool Cloth", "Cloth", 520, .75, .001, 2700, pic = "cloth" },
	{ 2589, "Linen Cloth", "Cloth", 190, .8, -.002, 5100, pic = "cloth" },
	{ 8170, "Rugged Leather", "Cloth", 1900, .7, -.001, 2100, what = "Leather", pic = "cloth" },
	{ 4304, "Thick Leather", "Cloth", 1300, .7, .001, 1800, what = "Leather", pic = "cloth" },
	{ 2318, "Light Leather", "Cloth", 260, .8, -.001, 2500, what = "Leather", pic = "cloth" },
	{ 13510, "Flask of the Titans", "Potions", 1180000, .8, .002, 18, what = "Flask", pic = "heal" },
	{ 13452, "Elixir of the Mongoose", "Potions", 39000, .75, .003, 340, what = "Elixir", pic = "leaf" },
	{ 13444, "Major Mana Potion", "Potions", 28500, .7, .003, 430, pic = "mana" },
	{ 13446, "Major Healing Potion", "Potions", 17600, .7, .001, 520, pic = "heal" },
	{ 929, "Healing Potion", "Potions", 1400, .8, -.001, 610, pic = "heal" },
	{ 7078, "Essence of Fire", "Magic", 214000, 1.1, .003, 44, pic = "fire" },
	{ 7080, "Essence of Water", "Magic", 168000, 1, .002, 51, pic = "mana" },
	{ 7076, "Essence of Earth", "Magic", 121000, .9, -.001, 63, pic = "thorium" },
	{ 12803, "Living Essence", "Magic", 93000, .9, .001, 70, pic = "leaf" },
	{ 14344, "Large Brilliant Shard", "Magic", 62000, .85, -.002, 260, pic = "shard" },
	{ 16203, "Greater Eternal Essence", "Magic", 88000, .85, .001, 190, pic = "crystal" },
	{ 16204, "Illusion Dust", "Magic", 14500, .8, -.002, 840, pic = "shard" },
	{ 10940, "Strange Dust", "Magic", 900, .85, -.003, 1700, pic = "shard" },
}) do
	local it = { n = i, id = r[1], name = r[2], kind = r[3], what = r.what or r[3], base = r[4], lively = r[5], trend = r[6], many = r[7], pic = DIR .. r.pic }
	M.items[i], M.byID[it.id] = it, it
end

-- what the game knows about an item. A name can come late, so it is asked again each time.
local function ask(name, ...)
	local C = rawget(_G, "C_Item")
	local fn = C and C[name]
	if not fn then return end
	local ok, v = pcall(fn, ...)
	if ok and not (issecretvalue and issecretvalue(v)) then return v end
end
function M.Name(it) local n = ask("GetItemNameByID", it.id) return type(n) == "string" and n ~= "" and n or it.name end
function M.Icon(it) local n = ask("GetItemIconByID", it.id) if n then return n, true end return it.pic, false end
function M.Own(it) return tonumber((ask("GetItemCount", it.id, true))) or 0 end -- bags and bank

local function hash(a, b) local v = math.sin(a * 127.1 + b * 311.7) * 43758.5453 return v - math.floor(v) end
local function noise(seed, x)
	local i = math.floor(x)
	local f = x - i
	f = f * f * (3 - 2 * f)
	return (hash(seed, i) + (hash(seed, i + 1) - hash(seed, i)) * f) * 2 - 1
end
local function hour(h) return time() / 3600 - 494000 - h end -- the real clock: the same past every time you look, and it moves on
-- copper, h hours ago
function M.Price(it, h)
	local x, s = hour(h), it.n * 17
	local v = noise(s, x / 610) * .3 + noise(s + 1, x / 170) * .17 + noise(s + 2, x / 47) * .085 + noise(s + 3, x / 13) * .04 + noise(s + 4, x / 3.1) * .018 + noise(s + 5, x) * .008
	return math.floor(it.base * math.exp(v * it.lively - it.trend * h / 24))
end
function M.Listed(it, h)
	local x, s = hour(h), it.n * 31
	return math.max(1, math.floor(it.many * math.exp(noise(s, x / 90) * .5 + noise(s + 1, x / 9) * .25 + noise(s + 2, x / 2) * .12)))
end
-- the day at d days ago: low, high, open, close, usual, listed
function M.Day(it, d, from, to)
	local lo, hi, sum, n, many = math.huge, 0, 0, 0, 0
	local a, b = from or d * 24, to or d * 24 + 24
	local step = math.max(.25, (b - a) / 24)
	for h = a, b - .01, step do
		local p = M.Price(it, h)
		lo, hi, sum, n, many = math.min(lo, p), math.max(hi, p), sum + p, n + 1, many + M.Listed(it, h)
	end
	return { low = lo, high = hi, open = M.Price(it, b), close = M.Price(it, a), usual = sum / n, listed = many / n }
end
local LAUNCH = 1793833200 -- November 4, 2026: there is no older price
M.RANGES = { { "1D", 24, "today" }, { "1W", 168, "this week" }, { "1M", 720, "this month" }, { "All", math.max(800, math.floor((time() - LAUNCH) / 3600)), "since launch" } }
function M.Series(price, hours, n)
	local out = {}
	for i = 1, n do out[i] = price(hours * (n - i) / (n - 1)) end
	return out
end
-- what the player has, or without any of it one of each watched item. count: { item = how many }
function M.Worth(count) return function(h) local v = 0 for it, n in pairs(count) do v = v + n * M.Price(it, h) end return v end end

-- 1420000 -> "142g"   28550 -> "2g 85s"   short: "2.8g"
function M.Money(c)
	c = math.floor(c + .5)
	local g, s = math.floor(c / 10000), math.floor(c / 100) % 100
	if g >= 1000 then return (("%d"):format(g):reverse():gsub("(%d%d%d)", "%1,"):reverse():gsub("^,", "")) .. "g" end
	if g >= 100 then return g .. "g" .. (s > 0 and " " .. s .. "s" or "") end
	if g > 0 then return g .. "g " .. s .. "s" end
	return s .. "s " .. c % 100 .. "c"
end
local MONTH = { "Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec" }
function M.DayName(d) -- d days ago
	if d == 0 then return "Today" elseif d == 1 then return "Yesterday" end
	local t = date("*t", time() - d * 86400)
	return MONTH[t.month] .. " " .. t.day
end
function M.When(h) -- a moment, in words
	if h < .1 then return "Now" end
	local now = date("*t")
	local clock = now.hour + now.min / 60 - h
	local d = math.max(0, -math.floor(clock / 24))
	local day = M.DayName(d)
	clock = clock % 24
	return d < 8 and ("%s, %d:%02d"):format(day, math.floor(clock), math.floor(clock * 60) % 60) or day
end
