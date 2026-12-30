-- Copyright (C) 2026 boyaloxer
-- SPDX-License-Identifier: GPL-2.0-only
-- Categories: the auction house's own tree, in its order and words (Blizzard_AuctionHouseUI/Camelot/Blizzard_AuctionData.lua).
-- It is built here again because the game only loads its own at an auctioneer, and loading that early could break it.
-- The names come from the game, in the player's language; the English ones are for a client that has none.
local _, M = ...
local WEAPON, ARMOR, BAG, QUIVER = 2, 4, 1, 11
local EN = {
	[0] = { [0] = "Explosives and Devices", "Potions", "Elixirs", "Flasks", "Scrolls", "Food & Drink", "Item Enhancement", "Bandages", "Other" },
	[1] = { [0] = "Bag", "Soul Bag", "Herb Bag", "Enchanting Bag", "Engineering Bag", [6] = "Mining Bag", [7] = "Leatherworking Bag", [9] = "Tackle Box", [10] = "Cooking Bag", [11] = "Reagent Bag" },
	[2] = { [0] = "One-Handed Axes", "Two-Handed Axes", "Bows", "Guns", "One-Handed Maces", "Two-Handed Maces", "Polearms", "One-Handed Swords", "Two-Handed Swords", [10] = "Staves", [13] = "Fist Weapons", [15] = "Daggers", [16] = "Thrown", [18] = "Crossbows", [19] = "Wands", [20] = "Fishing Poles" },
	[4] = { [0] = "Miscellaneous", "Cloth", "Leather", "Mail", "Plate", [6] = "Shields", [7] = "Librams", [8] = "Idols", [9] = "Totems" },
	[6] = { [2] = "Arrow", [3] = "Bullet" },
	[7] = { [1] = "Parts", [5] = "Cloth", [6] = "Leather", [7] = "Metal & Stone", [8] = "Cooking", [9] = "Herb", [10] = "Elemental", [11] = "Other", [12] = "Enchanting" },
	[9] = { [0] = "Book", "Leatherworking", "Tailoring", "Engineering", "Blacksmithing", "Cooking", "Alchemy", "First Aid", "Enchanting", "Fishing" },
	[11] = { [2] = "Quiver", [3] = "Ammo Pouch" },
	[15] = { [0] = "Junk", "Reagent", "Companion Pets", "Holiday", "Other", "Mount" },
}
local SLOT = { "Head", "Neck", "Shoulder", "Shirt", "Chest", "Waist", "Legs", "Feet", "Wrist", "Hands", "Finger", "Trinket", [16] = "Back", [23] = "Held In Off-hand", [28] = "Relic" }
local function word(key, en) local v = rawget(_G, key) return type(v) == "string" and v ~= "" and v or en end
local function call(space, name, ...)
	local C = rawget(_G, space)
	if not (C and C[name]) then return end
	local ok, v = pcall(C[name], ...)
	return ok and v or nil
end
local function subName(class, sub) local n = call("C_Item", "GetItemSubClassInfo", class, sub) return type(n) == "string" and n ~= "" and n or EN[class] and EN[class][sub] end
local function slotName(slot) local n = call("C_Item", "GetItemInventorySlotInfo", slot) return type(n) == "string" and n ~= "" and n or SLOT[slot] end

-- a branch: name, parent, kids, and filters { class, sub, slot } that also count for the branches above it
local function branch(parent, name)
	local b = { name = name, parent = parent, kids = {}, filters = {} }
	if parent.kids then parent.kids[#parent.kids + 1] = b else parent[#parent + 1] = b end
	return b
end
local function filter(b, class, sub, slot)
	while b and b.filters do b.filters[#b.filters + 1] = { class, sub, slot } b = b.parent end
end
local function leaf(parent, class, sub, slot, name)
	name = name or slot and slotName(slot) or subName(class, sub)
	if not name then return end -- this client has no such thing
	local b = branch(parent, name)
	filter(b, class, sub, slot)
	return b
end
local function subs(class) -- the game's list, in its order
	local l = call("C_AuctionHouse", "GetAuctionItemSubClasses", class)
	if type(l) == "table" and #l > 0 then return l end
	l = {}
	for i = 0, 20 do if EN[class][i] then l[#l + 1] = i end end
	return l
end

function M.Tree()
	if M.tree then return M.tree end
	local t = {}
	local w = branch(t, word("AUCTION_CATEGORY_WEAPONS", "Weapons"))
	local function set(parent, key, en, class, list) local b = branch(parent, word(key, en)) for _, s in ipairs(list) do leaf(b, class, s) end return b end
	set(w, "AUCTION_SUBCATEGORY_ONE_HANDED", "One-Handed", WEAPON, { 0, 4, 7, 15, 13, 19 })
	set(w, "AUCTION_SUBCATEGORY_TWO_HANDED", "Two-Handed", WEAPON, { 1, 5, 8, 6, 10 })
	set(w, "AUCTION_SUBCATEGORY_RANGED", "Ranged", WEAPON, { 2, 18, 3, 16 })
	leaf(set(w, "AUCTION_SUBCATEGORY_MISCELLANEOUS", "Miscellaneous", WEAPON, { 20 }), WEAPON, 14, nil, word("AUCTION_SUBCATEGORY_OTHER", "Other"))

	local a = branch(t, word("AUCTION_CATEGORY_ARMOR", "Armor"))
	for _, s in ipairs({ 4, 3, 2, 1 }) do
		local b = branch(a, subName(ARMOR, s))
		for _, slot in ipairs({ 1, 3, 5, 6, 7, 8, 9, 10, 28 }) do
			local c = leaf(b, ARMOR, s, slot)
			if slot == 5 and c then filter(c, ARMOR, s, 20) end -- robes
		end
	end
	set(a, "AUCTION_SUBCATEGORY_RELIC", "Relic", ARMOR, { 8, 7, 9 })
	local m = branch(a, subName(ARMOR, 0))
	leaf(m, ARMOR, 0, 2)
	leaf(m, ARMOR, 1, 16, word("AUCTION_SUBCATEGORY_CLOAK", "Cloak"))
	for _, slot in ipairs({ 11, 12, 23 }) do leaf(m, ARMOR, 0, slot) end
	leaf(m, ARMOR, 6)
	leaf(m, ARMOR, 0, 4)

	local c = branch(t, word("AUCTION_CATEGORY_CONTAINERS", "Containers"))
	set(c, "AUCTION_SUBCATEGORY_STANDARD_CONTAINER", "Standard", BAG, { 0, 1 })
	set(c, "AUCTION_SUBCATEGORY_AMMO_CONTAINER", "Ammo", QUIVER, { 2, 3 })
	set(c, "AUCTION_SUBCATEGORY_REAGENT_CONTAINER", "Reagent", BAG, { 2, 3, 4, 6, 7, 9, 10, 11 })

	local function whole(key, en, class)
		local b = branch(t, word(key, en))
		b.class = class -- also what no branch below names
		return b
	end
	local e = type(Enum) == "table" and Enum.ItemConsumableSubclass or {}
	local lasting, brief, bandage = e.Itemenhancement or 6, e.ItemenhancementTemporary, e.Bandage or 7
	local k = whole("AUCTION_CATEGORY_CONSUMABLES", "Consumables", 0)
	for _, s in ipairs(subs(0)) do
		if s ~= lasting and s ~= brief then leaf(k, 0, s) end
		if s == bandage then
			local b = branch(k, word("AUCTION_SUBCATEGORY_ITEM_ENHANCEMENT", "Item Enhancement"))
			leaf(b, 0, lasting)
			if brief then leaf(b, 0, brief) end
			if #b.kids == 1 then b.kids = {} end
		end
	end
	for _, q in ipairs({ { "AUCTION_CATEGORY_TRADE_GOODS", "Trade Goods", 7 }, { "AUCTION_CATEGORY_PROJECTILE", "Projectiles", 6 }, { "AUCTION_CATEGORY_RECIPES", "Recipes", 9 }, { "AUCTION_CATEGORY_QUEST_ITEMS", "Quest Items", 12 }, { "AUCTION_CATEGORY_MISCELLANEOUS", "Miscellaneous", 15 } }) do
		local b = whole(q[1], q[2], q[3])
		if q[3] ~= 12 then for _, s in ipairs(subs(q[3])) do leaf(b, q[3], s) end end
		if q[3] == 9 and #b.kids > 1 then -- books last, as the game has it
			for i, x in ipairs(b.kids) do if x.filters[1][2] == 0 then table.insert(b.kids, table.remove(b.kids, i)) break end end
		end
	end
	-- a picture for each of the big ones, in their order
	local PIC = { "INV_Sword_04", "INV_Chest_Chain", "INV_Misc_Bag_08", "INV_Potion_54", "INV_Fabric_Linen_01", "INV_Ammo_Arrow_02", "INV_Scroll_03", "INV_Misc_Note_01", "INV_Misc_Rune_01" }
	for i, b in ipairs(t) do b.pic = PIC[i] and "Interface\\Icons\\" .. PIC[i] end
	M.tree = t
	return t
end
function M.In(b, it)
	if b.class == it.class then return true end
	for _, f in ipairs(b.filters) do if f[1] == it.class and (f[2] == nil or f[2] == it.sub) and (f[3] == nil or f[3] == it.slot) then return true end end
	return false
end
-- the items of a branch. Items of the same class, subclass and slot are looked at once, not one by one.
local groups
function M.Under(b)
	if b.items then return b.items end
	if not groups then
		groups = {}
		local at = {}
		for _, it in ipairs(M.items) do
			local key = ("%s.%s.%s"):format(tostring(it.class), tostring(it.sub), tostring(it.slot))
			if not at[key] then at[key] = {} groups[#groups + 1] = at[key] end
			table.insert(at[key], it)
		end
	end
	b.items = {}
	for _, g in ipairs(groups) do if M.In(b, g[1]) then for _, it in ipairs(g) do b.items[#b.items + 1] = it end end end
	return b.items
end
function M.Count(b) return #M.Under(b) end
-- "Trade Goods > Herb"
function M.Place(it)
	local list, out = M.Tree(), {}
	while list do
		local at
		for _, b in ipairs(list) do if M.In(b, it) then at = b break end end
		if not at then break end
		out[#out + 1], list = at.name, at.kids
	end
	return table.concat(out, " > ")
end
