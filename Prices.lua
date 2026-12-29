-- Copyright (C) 2026 boyaloxer
-- SPDX-License-Identifier: GPL-2.0-only
-- Prices: SAMPLE PRICES, made up by a formula, so the app can be used before players share real ones. Only this file knows that:
-- the screens ask for M.items, M.Price, M.Listed, M.Day, M.Series and M.Sorted. Icons, names, categories and dates are the game's.
local _, M = ...
local DIR = "Interface\\AddOns\\WoWMobile_Market\\icons\\"
M.SAMPLE = true
M.items, M.byID = {}, {}
-- item id, name, class, subclass, slot (these three only for a client that can't tell), copper, how lively, trend a day, usually
-- listed, our own picture (likewise)
for _, r in ipairs({
	-- weapons
	{ 871, "Flurry Axe", 2, 0, 13, 9200000, 1, .003, 3, "arcanite" }, { 810, "Hammer of the Northern Wind", 2, 4, 13, 6100000, 1, .001, 2, "arcanite" }, { 868, "Ardent Custodian", 2, 4, 13, 3400000, 1, .002, 4, "arcanite" },
	{ 1728, "Teebu's Blazing Longsword", 2, 7, 13, 21000000, 1.1, .004, 1, "arcanite" }, { 2244, "Krol Blade", 2, 7, 13, 7800000, 1, -.001, 4, "arcanite" }, { 1482, "Shadowfang", 2, 7, 13, 1900000, 1.1, .003, 5, "arcanite" },
	{ 2164, "Gut Ripper", 2, 15, 13, 1300000, 1, .001, 6, "arcanite" }, { 1935, "Assassin's Blade", 2, 15, 13, 980000, 1.1, -.002, 5, "arcanite" }, { 11288, "Greater Magic Wand", 2, 19, 26, 5200, .8, -.003, 88, "arcanite" },
	{ 12784, "Arcanite Reaper", 2, 1, 17, 6900000, .8, .002, 9, "arcanite" }, { 2291, "Kang the Decapitator", 2, 1, 17, 5200000, 1, .001, 3, "arcanite" }, { 1263, "Brain Hacker", 2, 1, 17, 8800000, 1, .002, 2, "arcanite" },
	{ 1721, "Viking Warhammer", 2, 5, 17, 740000, 1, -.001, 6, "arcanite" }, { 12790, "Arcanite Champion", 2, 8, 17, 5600000, .8, -.001, 7, "arcanite" }, { 647, "Destiny", 2, 8, 17, 7300000, 1, .002, 3, "arcanite" },
	{ 873, "Staff of Jordan", 2, 10, 17, 11500000, 1.1, .003, 2, "arcanite" }, { 2825, "Bow of Searing Arrows", 2, 2, 15, 2700000, 1, .001, 4, "arcanite" }, { 2099, "Dwarven Hand Cannon", 2, 3, 26, 3900000, 1, .002, 3, "arcanite" },
	-- armor
	{ 12640, "Lionheart Helm", 4, 4, 1, 12500000, .8, .003, 5, "thorium" }, { 14551, "Edgemaster's Handguards", 4, 3, 10, 24000000, 1.1, .004, 1, "thorium" }, { 15063, "Devilsaur Gauntlets", 4, 2, 10, 860000, .8, .001, 21, "cloth" }, { 15062, "Devilsaur Leggings", 4, 2, 7, 1240000, .8, .002, 18, "cloth" },
	{ 14152, "Robe of the Archmage", 4, 1, 20, 4900000, .9, .001, 6, "moon" }, { 14153, "Robe of the Void", 4, 1, 20, 4600000, .9, -.001, 5, "moon" }, { 14154, "Truefaith Vestments", 4, 1, 20, 4700000, .9, .002, 6, "moon" },
	{ 1168, "Skullflame Shield", 4, 6, 14, 8300000, 1, .003, 2, "thorium" }, { 1204, "The Green Tower", 4, 6, 14, 3100000, 1, .001, 3, "thorium" }, { 942, "Freezing Band", 4, 0, 11, 6600000, 1.1, .003, 2, "moon" }, { 1980, "Underworld Band", 4, 0, 11, 2300000, 1, .001, 4, "moon" }, { 1443, "Jeweled Amulet of Cainwyn", 4, 0, 2, 5800000, 1, .002, 3, "moon" }, { 19288, "Darkmoon Card: Blue Dragon", 4, 0, 12, 9400000, 1, -.002, 4, "moon" },
	-- containers
	{ 14155, "Mooncloth Bag", 1, 0, 18, 620000, .7, .001, 31, "cloth" }, { 14046, "Runecloth Bag", 1, 0, 18, 78000, .6, -.001, 143, "cloth" }, { 4500, "Traveler's Backpack", 1, 0, 18, 410000, .8, .001, 12, "cloth" }, { 14156, "Bottomless Bag", 1, 0, 18, 3300000, .8, .002, 4, "cloth" },
	-- consumables
	{ 13444, "Major Mana Potion", 0, 1, 0, 28500, .7, .003, 430, "mana" }, { 13446, "Major Healing Potion", 0, 1, 0, 17600, .7, .001, 520, "heal" }, { 929, "Healing Potion", 0, 1, 0, 1400, .8, -.001, 610, "heal" },
	{ 13452, "Elixir of the Mongoose", 0, 2, 0, 39000, .75, .003, 340, "leaf" }, { 13510, "Flask of the Titans", 0, 3, 0, 1180000, .8, .002, 18, "heal" }, { 10310, "Scroll of Strength IV", 0, 4, 0, 6200, .9, .001, 75, "cloth" },
	{ 13931, "Nightfin Soup", 0, 5, 0, 4800, .8, .002, 390, "heal" }, { 18254, "Runn Tum Tuber Surprise", 0, 5, 0, 7100, .8, .001, 260, "heal" }, { 14530, "Heavy Runecloth Bandage", 0, 7, 0, 2300, .7, -.002, 880, "cloth" },
	{ 12404, "Dense Sharpening Stone", 0, 6, 0, 3100, .7, .001, 310, "thorium" }, { 18262, "Elemental Sharpening Stone", 0, 6, 0, 71000, .9, .002, 60, "fire" }, { 10646, "Goblin Sapper Charge", 0, 0, 0, 19800, .8, .002, 210, "fire" },
	-- trade goods
	{ 13468, "Black Lotus", 7, 9, 0, 1420000, 1.25, .004, 22, "lotus" }, { 13463, "Dreamfoil", 7, 9, 0, 11800, .8, -.002, 940, "leaf" }, { 13465, "Mountain Silversage", 7, 9, 0, 16400, .8, .003, 610, "sage" }, { 8838, "Sungrass", 7, 9, 0, 5200, .8, .001, 720, "leaf" },
	{ 3821, "Goldthorn", 7, 9, 0, 3900, .8, .002, 480, "leaf" }, { 3356, "Kingsblood", 7, 9, 0, 1700, .8, -.001, 650, "lotus" }, { 2447, "Peacebloom", 7, 9, 0, 310, .9, -.003, 1500, "sage" },
	{ 12360, "Arcanite Bar", 7, 7, 0, 486000, .7, .002, 74, "arcanite" }, { 12363, "Arcane Crystal", 7, 7, 0, 431000, .75, .002, 58, "crystal" }, { 12359, "Thorium Bar", 7, 7, 0, 7900, .75, -.001, 1310, "thorium" }, { 10620, "Thorium Ore", 7, 7, 0, 6800, .75, .001, 1640, "thorium" },
	{ 3860, "Mithril Bar", 7, 7, 0, 4300, .75, .001, 980, "arcanite" }, { 3575, "Iron Bar", 7, 7, 0, 2100, .75, .001, 870, "thorium" }, { 2840, "Copper Bar", 7, 7, 0, 420, .8, -.002, 1900, "thorium" },
	{ 14342, "Mooncloth", 7, 5, 0, 158000, .8, .001, 96, "moon" }, { 14047, "Runecloth", 7, 5, 0, 1150, .7, -.003, 5200, "cloth" }, { 4338, "Mageweave Cloth", 7, 5, 0, 980, .7, -.002, 3900, "cloth" }, { 4306, "Silk Cloth", 7, 5, 0, 640, .7, -.001, 4400, "cloth" }, { 2592, "Wool Cloth", 7, 5, 0, 520, .75, .001, 2700, "cloth" }, { 2589, "Linen Cloth", 7, 5, 0, 190, .8, -.002, 5100, "cloth" },
	{ 8170, "Rugged Leather", 7, 6, 0, 1900, .7, -.001, 2100, "cloth" }, { 4304, "Thick Leather", 7, 6, 0, 1300, .7, .001, 1800, "cloth" }, { 2318, "Light Leather", 7, 6, 0, 260, .8, -.001, 2500, "cloth" },
	{ 7078, "Essence of Fire", 7, 10, 0, 214000, 1.1, .003, 44, "fire" }, { 7080, "Essence of Water", 7, 10, 0, 168000, 1, .002, 51, "mana" }, { 7076, "Essence of Earth", 7, 10, 0, 121000, .9, -.001, 63, "thorium" }, { 12803, "Living Essence", 7, 10, 0, 93000, .9, .001, 70, "leaf" },
	{ 14344, "Large Brilliant Shard", 7, 12, 0, 62000, .85, -.002, 260, "shard" }, { 16203, "Greater Eternal Essence", 7, 12, 0, 88000, .85, .001, 190, "crystal" }, { 16204, "Illusion Dust", 7, 12, 0, 14500, .8, -.002, 840, "shard" }, { 10940, "Strange Dust", 7, 12, 0, 900, .85, -.003, 1700, "shard" },
	{ 12811, "Righteous Orb", 7, 11, 0, 192000, .9, .002, 47, "crystal" }, { 13422, "Stonescale Eel", 7, 8, 0, 9600, .9, .002, 310, "mana" },
	-- projectiles, recipes, the rest
	{ 3030, "Razor Arrow", 6, 2, 24, 60, .7, .001, 940, "leaf" }, { 15997, "Thorium Shells", 6, 3, 24, 240, .7, .001, 520, "thorium" },
	{ 16252, "Formula: Enchant Weapon - Crusader", 9, 8, 0, 6400000, 1, .002, 4, "cloth" }, { 13519, "Recipe: Flask of the Titans", 9, 6, 0, 8900000, 1, .001, 2, "cloth" }, { 14513, "Pattern: Robe of the Archmage", 9, 2, 0, 2900000, 1, -.002, 5, "cloth" }, { 12717, "Plans: Lionheart Helm", 9, 4, 0, 9700000, 1, .003, 2, "cloth" },
	{ 2725, "Green Hills of Stranglethorn - Page 1", 12, 0, 0, 2600, 1, .001, 34, "cloth" },
	{ 8494, "Parrot Cage (Hyacinth Macaw)", 15, 2, 0, 18800000, 1.1, .004, 1, "leaf" }, { 8499, "Tiny Crimson Whelpling", 15, 2, 0, 7600000, 1, .002, 2, "fire" },
}) do
	local it = { id = r[1], name = r[2], class = r[3], sub = r[4], slot = r[5], base = r[6], lively = r[7], trend = r[8], many = r[9], pic = DIR .. r[10] }
	M.items[#M.items + 1], M.byID[it.id] = it, it
	it.n = #M.items
end

-- what the game knows about an item
local function ask(name, ...)
	local C = rawget(_G, "C_Item")
	local fn = C and C[name]
	if not fn then return end
	local out = { pcall(fn, ...) }
	if out[1] and not (issecretvalue and issecretvalue(out[2])) then return unpack(out, 2) end
end
-- once, before the first screen: the game's own class of each item, and only items this game has
function M.Learn()
	if M.learnt then return end
	M.learnt = true
	M.LoadLive()
	if M.Learnt then M.Learnt() end
	local C = rawget(_G, "C_Item")
	if not (C and C.GetItemInfoInstant) then return end
	for i = #M.items, 1, -1 do
		local it = M.items[i]
		local id, _, _, _, icon, class, sub = ask("GetItemInfoInstant", it.id)
		if id and class then
			it.icon, it.class, it.sub = icon, class, sub
			it.slot = tonumber((ask("GetItemInventoryTypeByID", it.id))) or it.slot
			it.slot = it.slot or 0
			if not ask("GetItemNameByID", it.id) and not (M.LIVE and GetLocale() == "enUS") then ask("RequestLoadItemDataByID", it.id) end -- its name in the player's language
		else
			table.remove(M.items, i)
			M.byID[it.id] = nil
		end
	end
end
function M.Name(it)
	if not it.said then
		local n = ask("GetItemNameByID", it.id)
		if type(n) ~= "string" or n == "" then return it.name end
		it.said = n
	end
	return it.said
end
function M.Icon(it) if it.icon then return it.icon, true end return it.pic, false end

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
-- the same questions Live.lua answers from real prices
function M.Span() return math.huge end
function M.Back(_, hours) return hours end
function M.Known() return 1000 end
function M.Move(it, hours) return M.Price(it, 0) / M.Price(it, hours) - 1 end
function M.Note() return "These are sample prices, made up to try the app. Run the Charging Dock on your computer for real ones." end

-- How much noise Top movers leaves out. listed, sold (a day, as the region goes) and worth (copper, before and after): at least.
-- held: the price has to have been up for longer than the last scan, too
M.NOISE = {
	[0] = { name = "Off", listed = 0, sold = 0, worth = 0, text = "Every rise, even from one odd listing" },
	{ name = "Low", listed = 5, sold = 2, worth = 200, text = "Hides things hardly anyone buys" },
	{ name = "Medium", listed = 20, sold = 20, worth = 1000, held = true, text = "Lasting rises of things that sell 20+ a day" },
	{ name = "High", listed = 30, sold = 75, worth = 1000, held = true, text = "Lasting rises of things that sell 75+ a day" },
	{ name = "Max", listed = 50, sold = 250, worth = 1000, held = true, text = "Lasting rises of things that sell 250+ a day" },
}
function M.Real() return true end -- (sample prices have no noise)

-- items sorted. how: "up" (the biggest rise first), "down", "price" or "name". list: which (all, when left out)
-- test: only those it lets through. Real prices stay the same until they are loaded anew, so an order is kept once it is made.
local kept = {}
function M.Sorted(hours, how, list, test)
	list = list or M.items
	local key = hours .. how
	if M.LIVE and not test then
		kept[list] = kept[list] or {}
		if kept[list][key] then return kept[list][key] end
	end
	local l = {}
	for _, it in ipairs(list) do
		if not test or test(it) then
			l[#l + 1] = { it = it, id = it.id, now = M.Price(it, 0), move = M.Move(it, hours), name = how == "name" and M.Name(it) or "" }
		end
	end
	table.sort(l, function(a, b)
		if a.name ~= b.name then return a.name < b.name end
		if how == "price" and a.now ~= b.now then return a.now > b.now end
		if a.move ~= b.move then
			if not a.move or not b.move then return a.move ~= nil end -- unknown ones last
			if how == "down" then return a.move < b.move end
			return a.move > b.move
		end
		return a.id < b.id
	end)
	if M.LIVE and not test then kept[list][key] = l end
	return l
end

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
