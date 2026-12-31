-- Copyright (C) 2026 boyaloxer
-- SPDX-License-Identifier: GPL-2.0-only
-- Market: what things sell for, and what they used to.
local _, M = ...
local UI = WoWMobile.UI
local app = WoWMobile:RegisterApp({ id = "market", name = "Market", icon = "Interface\\AddOns\\WoWMobile_Market\\icon", mark = "Interface\\AddOns\\WoWMobile_Market\\mark", marks = true, color = { .184, .471, .4 }, version = "0.22", author = "WoW Mobile", tablet = true, start = "main",
	onInit = function(app)
		if not M.NOISE[app.db.noise] then app.db.noise = 2 end
		app.db.range = app.db.range or "1D"
		app.db.watch = app.db.watch or {}
		-- until 0.10 a new watchlist came with five items nobody had asked for
		if table.concat(app.db.watch, ",") == "13468,12360,14047,13444,7078" then app.db.watch = {} end
		app.db.bells = app.db.bells or {} -- item id -> the price when it was set
		app.db.found = M.Found() -- for the dock: it asks for a restart until this is true
		M.Learnt = function()
			if not M.Ready() then return end -- no prices: alerts wait for them
			if M.LIVE then app.db.samples = nil end
			if app.db.live ~= (M.LIVE and M.house or 1) then -- from sample prices to real ones, or to another auction house: alerts start over
				app.db.live = M.LIVE and M.house or 1
				for id in pairs(app.db.bells) do app.db.bells[id] = M.byID[id] and M.Price(M.byID[id], 0) or nil end
			end
		end
		if next(app.db.bells) then app:After(8, M.Learn) end -- alerts need the prices; otherwise they load with the first screen
		app:Every(60, function()
			if not M.learnt or M.mine or not M.Ready() then return end -- (not about an auction house that isn't yours)
			for id, was in pairs(app.db.bells) do
				local it = M.byID[id]
				local now = it and M.Price(it, 0)
				if now and math.abs(now / was - 1) >= .05 then
					app.db.bells[id] = now
					app:Notify({ title = M.Name(it) .. (now > was and " is up" or " is down"), text = "Now " .. M.Money(now) .. ", was " .. M.Money(was) .. (M.LIVE and "." or ". (Sample price)"), screen = "item", arg = it })
				end
			end
		end)
		-- keep what is on screen up to date
		app:Every(30, function() if app:IsOpen() and app.Refresh then app.Refresh() end end)
		local due -- names arrive one by one: draw again once, when they have
		app:RegisterEvent("ITEM_DATA_LOAD_RESULT", function()
			if due or not app:IsOpen() then return end
			due = true
			app:After(.5, function() due = nil if app.Refresh then app.Refresh() end end)
		end)
	end })
M.app, app.market = app, M
-- is there anything to show? Real prices, or the samples because the player asked for them
function M.Ready() return M.LIVE or app.db.samples == true end
app:SetTabs({ { screen = "main", label = "Top movers", glyph = "signal" }, { screen = "browse", label = "Browse", glyph = "list" }, { screen = "watch", label = "Watchlist", glyph = "star" } })
local W = 328 -- how wide a page's things are: more on a tablet (each page sets it first)
local function room(body) W = body:GetWidth() - 32 end
local function face(parent, size) -- an item's picture, with round corners
	if UI.Icon then return UI.Icon(parent, size) end
	local t = parent:CreateTexture(nil, "ARTWORK") -- (a phone before alpha27)
	t:SetSize(size, size)
	local m = parent.CreateMaskTexture and parent:CreateMaskTexture()
	if m then
		m:SetTexture("Interface\\AddOns\\WoWMobile\\Media\\squircle", "CLAMPTOBLACKADDITIVE", "CLAMPTOBLACKADDITIVE")
		m:SetAllPoints(t)
		t:AddMaskTexture(m)
	end
	return t
end
local function setFace(t, it)
	local icon, game = M.Icon(it)
	t:SetTexture(icon)
	if game then t:SetTexCoord(.08, .92, .08, .92) else t:SetTexCoord(0, 1, 0, 1) end -- the game's icons have a border
end

local function range() for _, r in ipairs(M.RANGES) do if r[1] == app.db.range then return r end end return M.RANGES[1] end
local function change(now, before) local p = (now / before - 1) * 100 return p, p >= 0 and "up" or "down" end
local function percent(p)
	if not p then return "-" end
	local sign, a = p >= 0 and "+" or "-", math.abs(p)
	return sign .. (a < 100 and ("%.1f"):format(a) or BreakUpLargeNumbers(math.floor(a + .5))) .. "%"
end
local function kindOf(it) return (M.Place(it):match("([^>]+)$") or "Item"):gsub("^ ", "") .. "" end -- the last step: "Herb"
local function watched(it) for i, n in ipairs(app.db.watch) do if n == it.id then return i end end end
local MOST = 20 -- the dock asks for the whole last week of each of these
local function watch(it, on) -- -> true when it is as asked
	local i = watched(it)
	if (i ~= nil) == on then return true end
	if i then table.remove(app.db.watch, i) return true end
	if #app.db.watch >= MOST then
		app:Notify({ title = "Your watchlist is full", text = "It holds " .. MOST .. ". Take one off first.", silent = true })
		return false
	end
	table.insert(app.db.watch, it.id)
	return true
end

-- pointing at an item shows the game's own tooltip: what it is, what it does, what a recipe makes
local function tips(f, which)
	f:HookScript("OnEnter", function(self)
		local it = which()
		if not it or not GameTooltip.SetItemByID then return end
		GameTooltip:SetOwner(self, "ANCHOR_RIGHT")
		if pcall(GameTooltip.SetItemByID, GameTooltip, it.id) then GameTooltip:Show() else GameTooltip:Hide() end
		self.tip = true
	end)
	local function away(self) if self.tip then self.tip = nil GameTooltip:Hide() end end
	f:HookScript("OnLeave", away)
	f:HookScript("OnHide", away)
end

-- a row: picture, name, small line, price and change. A long name takes two lines and the row grows with it.
-- knob(it) -> glyph, color, fn: a round button in front, for lists that are being changed. nil: none
local EDGE = 14 -- from the card's side to what is on it
local function itemRow(parent, knob)
	local b = UI.Button(parent, { text = "", style = "plain", width = W, height = 60, onClick = function(self) app:Open("item", self.it) end })
	b.line = b:CreateTexture(nil, "BORDER") -- between it and the one above
	b.line:SetTexture("Interface\\Buttons\\WHITE8X8")
	UI.Paint(b.line, "SetVertexColor", "line")
	if UI.Hair then UI.Hair(b.line) else b.line:SetHeight(1) end
	b.line:SetPoint("TOPRIGHT", b, "TOPRIGHT", -EDGE, 0)
	local pic = face(b, 38)
	tips(b, function() return b.it end)
	local name = UI.Text(b, "", { size = 14, weight = "medium", width = W - 150, lines = 3 })
	local sub = UI.Text(b, "", { size = 11, color = "sub", width = 84 })
	local spark = M.Spark(b, W - 252, 15)
	spark:SetPoint("BOTTOMLEFT", b, "BOTTOMLEFT", 152, 12)
	local price = UI.Text(b, "", { size = 14, weight = "medium", justify = "RIGHT", width = 72 })
	price:SetPoint("RIGHT", b, "RIGHT", -EDGE, 9)
	local move = UI.Text(b, "", { size = 12, weight = "medium", justify = "RIGHT", width = 72 })
	move:SetPoint("RIGHT", b, "RIGHT", -EDGE, -10)
	local button
	function b:Set(it, hours)
		self.it = it
		local glyph, color, fn
		if knob then glyph, color, fn = knob(it) end
		local x = EDGE + (glyph and 36 or 0)
		if glyph and not button then
			button = UI.IconButton(self, { glyph = "plus", size = 26, glyphSize = 14, color = "text", background = "raised", onClick = function() self.fn() end })
			button:SetPoint("LEFT", self, "LEFT", EDGE - 1, 0)
		end
		if button then
			button:SetShown(glyph ~= nil)
			if glyph then
				button:SetGlyph(glyph)
				button:Lit(color == "accent")
				if color ~= "accent" then UI.Paint(button.glyph, "SetVertexColor", color) end
				self.fn = fn
			end
		end
		pic:SetPoint("LEFT", self, "LEFT", x, 0)
		name:SetPoint("TOPLEFT", self, "TOPLEFT", 48 + x, -12)
		name:SetWidth(W - 48 - 86 - x)
		self.line:SetPoint("TOPLEFT", self, "TOPLEFT", 48 + x, 0)
		sub:SetPoint("BOTTOMLEFT", self, "BOTTOMLEFT", 48 + x, 13)
		local now = M.Price(it, 0)
		local p = M.Move(it, hours)
		local col = not p and "sub" or p >= 0 and "up" or "down"
		p = p and p * 100
		local seen = M.Back(it, hours)
		setFace(pic, it)
		name:SetText(M.Name(it))
		self:SetHeight(43 + math.max(17, name:GetStringHeight() + (name:GetStringHeight() > 25 and 3 or 0)))
		sub:SetText(BreakUpLargeNumbers(M.Listed(it, 0)) .. " listed")
		price:SetText(M.Money(now))
		move:SetText(percent(p))
		UI.Paint(move, "SetTextColor", col)
		spark:SetShown(not glyph and M.Known(it, seen + .1) > 1)
		spark:Set(M.Series(function(h) return M.Price(it, h) end, seen, spark.n), col)
	end
	return b
end

-- time ranges, as wide as the page
local function ranges(parent, redraw)
	local seg = {}
	for i, r in ipairs(M.RANGES) do seg[i] = { r[1], r[1] } end
	return UI.Segment(parent, { options = seg, width = W, get = function() return range()[1] end, set = function(v) app.db.range = v redraw(true) end })
end
-- a big price that follows the finger, over a chart, with the time ranges under it
local function priceChart(scroll, height, get)
	local box = CreateFrame("Frame", nil, scroll.body)
	box:SetSize(W, height + 140)
	local big = UI.Text(box, "", { size = 30, weight = "bold" })
	big:SetPoint("TOPLEFT", box, "TOPLEFT", 0, 0)
	local move = UI.Text(box, "", { size = 14, weight = "medium" })
	move:SetPoint("TOPLEFT", box, "TOPLEFT", 1, -40)
	local chart, series
	local function head(v, ago, bar)
		local now, first, r = v or series[#series], series[1], range()
		if not v and box.move then first = now / (1 + box.move) end -- the same change the lists show
		local p, col = change(now, first)
		big:SetText(M.Money(now))
		if box.alone then
			move:SetText("No earlier price yet")
			UI.Paint(move, "SetTextColor", "sub")
		elseif bar then
			move:SetText("Low " .. M.Money(bar.low) .. "   High " .. M.Money(bar.high))
			UI.Paint(move, "SetTextColor", "sub")
		else
			move:SetText((p >= 0 and "+" or "-") .. M.Money(math.abs(now - first)) .. "  (" .. percent(p) .. ")" .. (v and "" or "  " .. (box.since or r[3])))
			UI.Paint(move, "SetTextColor", col)
		end
	end
	local card = CreateFrame("Frame", nil, box)
	card:SetSize(W, height + 18)
	card:SetPoint("TOPLEFT", box, "TOPLEFT", 0, -68)
	UI.Box(card, 20, "surface")
	chart = M.Chart(card, W - 32, height - 48, head)
	chart:SetPoint("TOPLEFT", card, "TOPLEFT", 14, -34)
	local pick = ranges(box, function() box:Draw(true) end)
	pick:SetPoint("TOPLEFT", card, "BOTTOMLEFT", 0, -14)
	function box:Draw(animate)
		local r = range()
		local price, it = get()
		local hours = M.Back(it, r[2])
		self.move = not (hours < r[2] * .88) and M.Move(it, r[2]) or nil
		self.alone = M.Known(it, hours + .1) < 2
		self.since = hours < r[2] * .88 and "since " .. M.When(hours):gsub("^%a", string.lower, hours < 48 and 1 or 0) or nil
		series = M.Series(price, hours, 83)
		local _, col = change(series[83], series[1])
		if self.move then col = self.move >= 0 and "up" or "down" end
		if self.alone then col = "sub" end
		local bars
		if self.candles and M.Known(it, hours) >= 20 then
			bars = {}
			for i = 1, 24 do bars[#bars + 1] = M.Day(it, 0, hours * (24 - i) / 24, hours * (25 - i) / 24) end
			if #bars < 22 then bars = nil end -- with holes they would stand at the wrong time
		end
		chart:Set({ values = series, bars = bars, color = col, hours = hours }, animate)
		pick:Refresh()
		if self.onDraw then self.onDraw(r, it, hours) end
	end
	box.chart, box.pick = chart, pick
	return box
end

-- for coming back to a page after a /reload: what was typed, and which category it was
local function typed(_, body) return nil, body and body.input and body.input:GetText() or "" end
local function typeAgain(body, text) if text ~= "" and body.input then body.input:SetText(text) end end
local function stepsTo(b, list, steps) -- the names on the way to it
	for _, x in ipairs(list or M.Tree()) do
		local way = {}
		for i, n in ipairs(steps or {}) do way[i] = n end
		way[#way + 1] = x.name
		if x == b then return way end
		local found = stepsTo(b, x.kids or {}, way)
		if found then return found end
	end
end
local function follow(steps)
	M.Learn()
	if not M.Ready() then return nil end
	local list, at = M.Tree(), nil
	for _, n in ipairs(steps) do
		at = nil
		for _, x in ipairs(list) do if x.name == n then at = x break end end
		if not at then return nil end
		list = at.kids or {}
	end
	return at
end

-- under each page: where the prices are from. New ones are read when the game loads its files, so there is a button for that.
local function foot(s)
	local text = s:Paragraph(M.Note())
	local again = s:Add(UI.Button(s.body, { text = "Load newer prices", style = "soft", onClick = function() ReloadUI() end }), 8)
	return { text, again, Draw = function()
		text:SetText(M.Note())
		again:SetShown(M.LIVE and (M.mine or time() - M.at > 3900) and not InCombatLockdown())
	end }
end
-- at the top of a page, when the prices are for an auction house this character can't use, or none at all
local function warn(s)
	if not M.LIVE then
		local room = CreateFrame("Frame", nil, s.body)
		local box = CreateFrame("Frame", nil, room)
		box:SetPoint("TOPLEFT")
		UI.Box(box, 20, "surface")
		local head = UI.Text(box, "Sample prices, not real ones", { size = 13, weight = "bold", color = "warn", width = W - 32, lines = 2 })
		head:SetPoint("TOPLEFT", box, "TOPLEFT", 16, -14)
		local text = UI.Text(box, "A few items with made-up prices, to try the app.", { size = 12, color = "sub", width = W - 32, lines = 3 })
		text:SetPoint("TOPLEFT", head, "BOTTOMLEFT", 0, -5)
		local b = UI.Button(box, { text = "Get real prices", style = "soft", width = W - 32, height = 36, size = 13, onClick = function() app:Open("setup") end })
		b:SetPoint("TOPLEFT", text, "BOTTOMLEFT", 0, -12)
		box:SetSize(W, head:GetStringHeight() + text:GetStringHeight() + 82)
		room:SetSize(W, box:GetHeight() + 12)
		s:Add(room, 8)
		return
	end
	if not M.mine then return end
	local room = CreateFrame("Frame", nil, s.body) -- the notice and some air under it
	local box = CreateFrame("Frame", nil, room)
	box:SetPoint("TOPLEFT")
	UI.Box(box, 20, "surface")
	local head = UI.Text(box, "Not your auction house", { size = 13, weight = "bold", color = "warn", width = W - 32 })
	head:SetPoint("TOPLEFT", box, "TOPLEFT", 16, -14)
	local text = UI.Text(box, ("These prices are for %s. You play on %s. Type /reload, wait a few minutes for the Charging Dock, then /reload again."):format(M.house, M.mine), { size = 12, color = "sub", width = W - 32, lines = 5 })
	text:SetPoint("TOPLEFT", head, "BOTTOMLEFT", 0, -5)
	box:SetSize(W, text:GetStringHeight() + 52)
	room:SetSize(W, box:GetHeight() + 12)
	s:Add(room, 8)
end
-- Without prices: what to do to get them. An addon can't see whether the dock runs, so these are all the steps. Only when the
-- prices' addon is there and didn't load can it say what is wrong.
local REPO = "github.com/boyaloxer/\nwow-mobile-charging-dock" -- (too long for one line)
local function steps(parent, try)
	local s = UI.Scroll(parent)
	local function card(n, title, text)
		local box = CreateFrame("Frame", nil, s.body)
		UI.Box(box, 20, "surface")
		local x = n and 48 or 16
		if n then UI.Text(box, tostring(n), { size = 20, weight = "bold", color = "accent", width = 24, justify = "CENTER" }):SetPoint("TOPLEFT", box, "TOPLEFT", 14, -13) end
		local head = UI.Text(box, title, { size = 14, weight = "bold", color = not n and "warn" or nil, width = W - x - 16, lines = 3 })
		head:SetPoint("TOPLEFT", box, "TOPLEFT", x, -14)
		local more = UI.Text(box, text, { size = 12, color = "sub", width = W - x - 16, lines = 8 })
		more:SetPoint("TOPLEFT", head, "BOTTOMLEFT", 0, -5)
		box:SetSize(W, head:GetStringHeight() + more:GetStringHeight() + 34)
		s:Add(box, 10)
	end
	if M.Found() and M.why == "DISABLED" then
		card(nil, "Your prices are turned off", "On the character screen open AddOns, tick \"WoW Mobile: Market prices\", and log in again.")
	elseif M.Found() then
		card(nil, "Your prices are here, but couldn't be read", "Make sure that Market and the Charging Dock are both the newest version, wait for the dock's next prices, then type /reload." .. (M.why and " (" .. tostring(M.why) .. ")" or ""))
	else
		s:Paragraph("Market has no prices yet. An addon can't go online, so a small free program on your computer gets them.")
		card(1, "Open the Charging Dock", "Free, for Windows and Mac, from\n" .. REPO)
		card(2, "Log out once", "To the character screen is enough. That tells the dock which auction house is yours.")
		card(3, "Quit WoW and start it again", "Do this once the dock says that your prices are ready. The game only finds them when it starts: this first time, /reload isn't enough.")
	end
	if try then s:Add(UI.Button(s.body, { text = "Try it with sample prices", style = "soft", onClick = try }), 16) end
end
-- a page that needs prices. Without them it has the steps instead, and is built when there is something to show.
local function page(name, def)
	local build, onShow = def.build, def.onShow
	local function fill(body)
		if body.steps then body.steps:Hide() end
		body.filled = true
		build(body)
	end
	def.build = function(body)
		M.Learn()
		if M.Ready() then return fill(body) end
		room(body)
		body.steps = CreateFrame("Frame", nil, body)
		body.steps:SetAllPoints(body)
		body.steps:SetSize(body:GetWidth(), body:GetHeight())
		steps(body.steps, function()
			app.db.samples = true
			M.Learnt()
			def.onShow(body)
		end)
	end
	def.onShow = function(body, arg)
		if not body.filled then
			if not M.Ready() then
				app.Refresh = nil
				if def.title == "" then body:SetTitle("Market") end
				return
			end
			fill(body) -- the samples were turned on, here or on another page
		end
		onShow(body, arg)
	end
	app:AddScreen(name, def)
end
app:AddScreen("setup", { title = "Get real prices", build = function(body) room(body) steps(body) end, onShow = function() app.Refresh = nil end })
-- a list of items that grows as it needs to: 30, then 30 more
local function itemList(s, since, knob)
	-- which time the changes are over, where the page doesn't say
	local note = since and s:Add(UI.Text(s.body, "", { size = 12, color = "sub", justify = "RIGHT", width = W - 4 }), 14)
	local rows, list, most = {}, {}, 30
	local more, under, tail
	local card = CreateFrame("Frame", nil, s.body) -- they all lie on it
	card:SetFrameLevel(s.body:GetFrameLevel())
	UI.Box(card, 20, "surface")
	local l = {}
	local function draw()
		local hours = range()[2]
		for i = 1, math.max(#rows, math.min(#list, most)) do
			local b, e = rows[i], i <= most and list[i]
			if not b then
				b = s:Add(itemRow(s.body, knob), i == 1 and 16 or 0)
				b:SetFrameLevel(card:GetFrameLevel() + 2)
				b.line:SetShown(i > 1)
				table.insert(s.items, #s.items - #l.after, table.remove(s.items)) -- before what stands under the list
				rows[i] = b
			end
			b:SetShown(e and true or false)
			if e then b:Set(e.it, hours) end
		end
		more:SetShown(#list > most)
		local n = math.min(#list, most)
		card:SetShown(n > 0)
		tail:SetShown(n > 0)
		if n > 0 then
			card:SetPoint("TOPLEFT", rows[1], "TOPLEFT", 0, 4)
			card:SetPoint("BOTTOMRIGHT", rows[n], "BOTTOMRIGHT", 0, -4)
		end
		under.Draw()
		if note then note:SetShown(#list > 0) note:SetText("Change " .. range()[3]) end
		s:Layout()
	end
	tail = s:Add(CreateFrame("Frame", nil, s.body), 0) -- the card's lower edge
	tail:SetSize(W, 6)
	more = s:Add(UI.Button(s.body, { text = "Show more", style = "soft", onClick = function() most = most + 30 draw() end }), 10)
	under = foot(s)
	l.after = { tail, more, under[1], under[2] }
	function l:Set(new, fresh) list = new if fresh then most = 30 end draw() end
	return l
end

---------------------------------------------------------------------------
-- What rose the most
---------------------------------------------------------------------------
page("main", { title = "Top movers", build = function(body)
	M.Learn()
	room(body)
	local s = UI.Scroll(body)
	warn(s)
	local pick = s:Add(ranges(s.body, function(a) body.Draw(a) end), 4)
	-- how much noise to leave out
	local box = CreateFrame("Frame", nil, s.body)
	box:SetSize(W, 74)
	UI.Text(box, "Noise filter", { size = 13, weight = "medium" }):SetPoint("TOPLEFT", box, "TOPLEFT", 2, 0)
	local level = UI.Text(box, "", { size = 13, color = "accent", weight = "medium", justify = "RIGHT", width = 120 })
	level:SetPoint("TOPRIGHT", box, "TOPRIGHT", -2, 0)
	local slide = UI.Slider(box, { width = W, min = 0, max = #M.NOISE, step = 1, get = function() return app.db.noise end, set = function(v) app.db.noise = v body.Draw("noise") end })
	slide:SetPoint("TOPLEFT", box, "TOPLEFT", 0, -20)
	local about = UI.Text(box, "", { size = 11, color = "sub", width = W - 4 })
	about:SetPoint("TOPLEFT", box, "TOPLEFT", 2, -52)
	if M.LIVE then s:Add(box, 14) else box:Hide() end
	-- the first one large, with its chart
	local first
	local card = CreateFrame("Button", nil, s.body)
	card:SetSize(W, 196)
	UI.Box(card, 20, "surface")
	local pic = face(card, 40)
	pic:SetPoint("TOPLEFT", card, "TOPLEFT", 14, -14)
	tips(card, function() return first end)
	local name = UI.Text(card, "", { size = 14, weight = "bold", width = W - 162, lines = 3 })
	name:SetPoint("TOPLEFT", card, "TOPLEFT", 64, -16)
	local place = UI.Text(card, "", { size = 11, color = "sub", width = 150 })
	place:SetPoint("TOPLEFT", name, "BOTTOMLEFT", 0, -5)
	local rise = UI.Text(card, "", { size = 18, weight = "bold", justify = "RIGHT", width = 76 })
	rise:SetPoint("TOPRIGHT", card, "TOPRIGHT", -14, -14)
	local price = UI.Text(card, "", { size = 12, color = "sub", justify = "RIGHT", width = 100 })
	price:SetPoint("TOPRIGHT", card, "TOPRIGHT", -14, -38)
	local chart
	chart = M.Chart(card, W - 34, 84, function(v, ago)
		if not chart or not chart.d then return end
		local now = v or chart.d.values[#chart.d.values]
		local p, col = change(now, chart.d.values[1])
		local m = not v and first and M.Move(first, range()[2])
		if m then p, col = m * 100, m >= 0 and "up" or "down" end
		rise:SetText(percent(p))
		UI.Paint(rise, "SetTextColor", col)
		price:SetText(M.Money(now))
	end)
	chart:SetPoint("BOTTOMLEFT", card, "BOTTOMLEFT", 16, 32)
	card:RegisterForClicks("LeftButtonUp")
	card:SetScript("OnClick", function() if first then app:Open("item", first) end end)
	chart:SetScript("OnMouseUp", function() if first then app:Open("item", first) end end)
	s:Add(card, 14)
	local none = s:Paragraph("Nothing to show. Slide the noise filter to the left to see more.")
	local list = itemList(s)
	function body.Draw(fresh)
		local r = range()
		local up = {}
		local n = M.NOISE[app.db.noise]
		level:SetText(n.name)
		if slide.value ~= app.db.noise then slide:Refresh() end
		about:SetText(n.text)
		for _, e in ipairs(M.Sorted(r[2], "up")) do -- only what rose
			if (e.move or 0) <= 0 or #up >= 300 then break end
			if M.Real(e.it, r[2], e.move, n) then up[#up + 1] = e end
		end
		card:SetShown(up[1] ~= nil)
		none:SetShown(up[1] == nil)
		none:SetText(app.db.noise > 0 and M.LIVE and "Nothing to show. Slide the noise filter to the left to see more." or "Nothing has gone up in this time.")
		if up[1] then
			local it = table.remove(up, 1).it
			local same = first == it
			first = it
			setFace(pic, it)
			name:SetText(M.Name(it))
			card:SetHeight(192 + math.max(17, name:GetStringHeight()))
			place:SetText(kindOf(it))
			local hours = M.Back(it, r[2])
			chart:Set({ values = M.Series(function(h) return M.Price(it, h) end, hours, 83), color = "up", hours = hours }, fresh == true and same)
		end
		pick:Refresh()
		list:Set(up, fresh)
	end
	body.scroll, body.chart = s, chart
end, onShow = function(body) app.Refresh = function() if not body.chart.pointed then body.Draw() end end body.Draw() end })

---------------------------------------------------------------------------
-- Watched items
---------------------------------------------------------------------------
-- Typing in the field finds items to add; Edit puts a button in front of each to take it off.
page("watch", { title = "Watchlist", keep = typed, returned = typeAgain, build = function(body)
	M.Learn()
	room(body)
	local text, editing = "", false
	local area = CreateFrame("Frame", nil, body)
	area:SetPoint("TOPLEFT", body, "TOPLEFT", 0, -52)
	area:SetSize(body:GetWidth(), body:GetHeight() - 52)
	local s = UI.Scroll(area)
	warn(s)
	local pick = s:Add(ranges(s.body, function() body.Draw() end), 10)
	local none = s:Paragraph("")
	local list = itemList(s, false, function(it)
		if text ~= "" then
			if watched(it) then return "check", "accent", function() watch(it, false) body.Draw() end end
			return "plus", "accent", function() watch(it, true) body.Draw() end
		elseif editing then
			return "minus", "danger", function() watch(it, false) body.Draw() end
		end
	end)
	local change = UI.Button(body, { text = "Edit", style = UI.IsGlass() and "soft" or "plain", width = 62, height = 30, size = 13, onClick = function() editing = not editing body.Draw() end })
	change:SetPoint("BOTTOMRIGHT", body, "TOPRIGHT", -16, 11)
	change:SetFrameLevel(body:GetFrameLevel() + 20)
	function body.Draw(fresh)
		local l = {}
		local n = #app.db.watch
		if n == 0 then editing = false end
		if text ~= "" then
			local want = text:lower()
			l = M.Sorted(range()[2], "name", nil, function(it) return M.Name(it):lower():find(want, 1, true) end)
			none:SetText(M.LIVE and "No item by that name." or "No sample item by that name. Real prices have every item in your auction house.")
			none:SetShown(#l == 0)
		else
			for _, id in ipairs(app.db.watch) do if M.byID[id] then l[#l + 1] = { it = M.byID[id] } end end
			local wait = n - #l
			none:SetShown(#l == 0 or wait > 0)
			none:SetText(n == 0 and "Nothing here yet. Search for an item above to add it, or tap the star on any item's page." or wait .. (wait == 1 and " item on your list is" or " items on your list are") .. " not for sale right now.")
		end
		change:SetShown(n > 0 and text == "")
		change:SetText(editing and "Done" or "Edit")
		pick:SetShown(#l > 0 and text == "")
		pick:Refresh()
		list:Set(l, fresh)
		if fresh then s:ScrollTo(0, true) end
	end
	body.input = UI.Input(body, { hint = "Add an item", search = true, max = 40, clear = true, onChange = function(t) text = strtrim(t) if body.Draw then body.Draw(true) end end })
	body.input:SetPoint("TOP", body, "TOP", 0, -4)
end, onShow = function(body) app.Refresh = body.Draw body.Draw() end })

---------------------------------------------------------------------------
page("item", { title = "", keep = function(it, body) it = it or body.it return it and it.id end, restore = function(id) M.Learn() return M.Ready() and M.byID[id] or nil end, build = function(body)
	M.Learn()
	room(body)
	local s = UI.Scroll(body)
	warn(s)
	body.scroll = s
	local headline = CreateFrame("Frame", nil, s.body)
	headline:SetSize(W, 46)
	local pic = face(headline, 46)
	pic:SetPoint("TOPLEFT", headline, "TOPLEFT", 0, 0)
	local name = UI.Text(headline, "", { size = 16, weight = "bold", width = W - 156, lines = 4 })
	name:SetPoint("TOPLEFT", headline, "TOPLEFT", 58, -4)
	local kind = UI.Text(headline, "", { size = 13, color = "sub", width = W - 156 })
	kind:SetPoint("TOPLEFT", name, "BOTTOMLEFT", 0, -4)
	headline:EnableMouse(true)
	tips(headline, function() return body.it end)
	local function tool(glyph, x, fn)
		local b = UI.IconButton(headline, { glyph = glyph, size = 42, color = "text", background = "raised", onClick = fn })
		b:SetPoint("TOPRIGHT", headline, "TOPRIGHT", x, -2)
		return b
	end
	local star, bell
	local function marks()
		star:Lit(watched(body.it) ~= nil) -- lit: on your watchlist, or its alert is on
		bell:Lit(app.db.bells[body.it.id] ~= nil)
	end
	star = tool("star", 0, function() watch(body.it, not watched(body.it)) marks() end)
	bell = tool("bell", -50, function() 
		local id = body.it.id
		app.db.bells[id] = not app.db.bells[id] and M.Price(body.it, 0) or nil
		marks()
		if app.db.bells[id] then app:Notify({ title = "Alert on", text = "You'll hear when " .. M.Name(body.it) .. " moves 5% or more.", silent = true }) end
	 end)
	s:Add(headline, 2)

	local top = s:Add(priceChart(s, 148, function() local it = body.it return function(h) return M.Price(it, h) end, it end), 14)
	body.top = top
	local style = UI.Segment(top, { options = { { false, "Line" }, { true, "Candles" } }, width = 148, height = 34, get = function() return top.candles or false end, set = function(v) top.candles = v top:Draw() end })
	style:SetPoint("TOPRIGHT", top, "TOPRIGHT", 0, 0)

	local few = s:Paragraph("")
	local lh = CreateFrame("Frame", nil, s.body)
	lh:SetSize(W, 92)
	UI.Box(lh, 20, "surface")
	UI.Text(lh, "Listed", { size = 14, weight = "medium" }):SetPoint("TOPLEFT", 16, -13)
	local many = UI.Text(lh, "", { size = 13, color = "sub", justify = "RIGHT" })
	many:SetPoint("TOPRIGHT", -16, -13)
	s:Add(lh, 14)
	local bars = M.Bars(lh, W - 32, 34, 41)
	bars:SetPoint("BOTTOMLEFT", lh, "BOTTOMLEFT", 16, 14)

	-- the numbers, two by two
	local card = CreateFrame("Frame", nil, s.body)
	card:SetSize(W, M.LIVE and 246 or 124)
	UI.Box(card, 20, "surface")
	local num = {}
	for i, label in ipairs(M.LIVE and { "Lowest in 30 days", "Highest in 30 days", "Usual price", "Now against usual", "Sold a day", "Auctions that sell", "Cost to craft", "Profit from crafting" } or { "Low", "High", "Usual price", "Now against usual" }) do
		local x, y = (i - 1) % 2 * W / 2 + 16, -math.floor((i - 1) / 2) * 61 - 14
		if i % 2 == 1 and i > 1 then
			local line = card:CreateTexture(nil, "ARTWORK")
			line:SetTexture("Interface\\Buttons\\WHITE8X8")
			UI.Paint(line, "SetVertexColor", "line")
			line:SetWidth(W - 32)
			if UI.Hair then UI.Hair(line) else line:SetHeight(1) end
			line:SetPoint("TOPLEFT", card, "TOPLEFT", 16, y + 14)
		end
		UI.Text(card, label, { size = 13, color = "sub" }):SetPoint("TOPLEFT", card, "TOPLEFT", x, y)
		num[i] = UI.Text(card, "", { size = 16, weight = "medium" })
		num[i]:SetPoint("TOPLEFT", card, "TOPLEFT", x, y - 17)
	end
	s:Add(card, 14)

	-- day by day
	local dayHead = s:Heading("Price history")
	local tab = CreateFrame("Frame", nil, s.body)
	local DAYS = 14
	tab:SetSize(W, 34 + DAYS * 36)
	UI.Box(tab, 20, "surface")
	local X = { { 14, "LEFT", 70 }, { 68, "RIGHT", 72 }, { 142, "RIGHT", 72 }, { 218, "RIGHT", 44 }, { 266, "RIGHT", 48 } }
	for _, q in ipairs(X) do local k = W / 328 if q[2] == "RIGHT" then q[1] = (q[1] + q[3]) * k - q[3] end end
	local function cells(y, size, color)
		local r = {}
		for i, q in ipairs(X) do
			r[i] = UI.Text(tab, "", { size = size, color = color or i == 1 and "sub" or "text", justify = q[2], width = q[3] })
			r[i]:SetPoint("TOPLEFT", tab, "TOPLEFT", q[1], y)
		end
		return r
	end
	local lines = {}
	for d = 1, DAYS do
		lines[d] = tab:CreateTexture(nil, "BORDER")
		lines[d]:SetTexture("Interface\\Buttons\\WHITE8X8")
		UI.Paint(lines[d], "SetVertexColor", "line")
		lines[d]:SetWidth(W - 28)
		if UI.Hair then UI.Hair(lines[d]) else lines[d]:SetHeight(1) end
		lines[d]:SetPoint("TOPLEFT", tab, "TOPLEFT", 14, -34 - (d - 1) * 36)
	end
	for i, t in ipairs({ "Day", "Lowest", "Usual", "Listed", "" }) do cells(-10, 11, "sub")[i]:SetText(t) end
	local days = {}
	for d = 1, DAYS do days[d] = cells(-34 - (d - 1) * 36 - 8, 12) end
	s:Add(tab, 6)
	local under = foot(s)

	top.onDraw = function(r, it, hours)
		local n = M.Known(it, hours + .1)
		few:SetShown(n < 6)
		few:SetText(n < 2 and "Only one price is known yet." or "Drawn from " .. n .. " known prices." .. (hours < 30 and " Star this item to get every hour of the last week." or ""))
		style:SetShown(n >= 20)
		local v = {}
		local full = M.Known(it, hours + .1, true) >= 8
		bars:SetShown(full)
		lh:SetHeight(full and 92 or 44)
		if full then
			for i = 1, 41 do v[i] = M.Listed(it, hours * (41 - i) / 40) end
			bars:Set(v)
		end
		many:SetText(BreakUpLargeNumbers(M.Listed(it, 0)) .. " right now")
		local now = M.Price(it, 0)
		local low, high, usual
		if M.LIVE then
			local d = it.live
			low, high, usual = M.Month(it)
			num[5]:SetText(d.s and (d.s >= 10 and "about " .. BreakUpLargeNumbers(math.floor(d.s + .5)) or ("%.1f"):format(d.s)) or "-")
			num[6]:SetText(d.r and ("%d%%"):format(d.r + .5) or "-")
			num[7]:SetText(d.k and M.Money(d.k) or "-")
			local gain = d.k and d.p * .95 - d.k -- the auction house keeps 5%
			num[8]:SetText(gain and (gain < 0 and "-" or "") .. M.Money(math.abs(gain)) or "-")
			UI.Paint(num[8], "SetTextColor", not gain and "text" or gain >= 0 and "up" or "down")
		else
			local all = M.Day(it, 0, 0, r[2])
			for i = 0, 82 do -- the same moments the chart shows
				local q = M.Price(it, r[2] * i / 82)
				all.low, all.high = math.min(all.low, q), math.max(all.high, q)
			end
			low, high, usual = all.low, all.high, all.usual
		end
		num[1]:SetText(low and M.Money(low) or "-")
		num[2]:SetText(high and M.Money(high) or "-")
		num[3]:SetText(usual and M.Money(usual) or "-")
		local p, col = nil, "text"
		if usual then p, col = change(now, usual) end
		if p and math.abs(p) < .05 then p, col = nil, "text" num[4]:SetText("The same")
		else num[4]:SetText(p and percent(math.abs(p)):sub(2) .. (p >= 0 and " above" or " below") or "-") end
		UI.Paint(num[4], "SetTextColor", col)
		under.Draw()
		s:Layout()
	end
	function body.Fill()
		local it = body.it
		body:SetTitle(kindOf(it))
		name:SetText(M.Name(it))
		headline:SetHeight(math.max(46, name:GetStringHeight() + 26))
		setFace(pic, it)
		kind:SetText(M.LIVE and "Price from " .. M.Ago(M.at) or "Sample prices")
		-- the days that are known, newest first
		local list, d = {}, 0
		while #list <= DAYS and d < 90 do
			local day = M.Day(it, d)
			if day then day.d = d list[#list + 1] = day end
			d = d + 1
		end
		for i, r in ipairs(days) do
			local a, b = list[i], list[i + 1]
			for _, c in ipairs(r) do c:SetShown(a ~= nil) end
			lines[i]:SetShown(a ~= nil)
			if a then
				local p, col = nil, "sub"
				if b then p, col = change(a.usual, b.usual) end
				r[1]:SetText(M.DayName(a.d))
				r[2]:SetText(M.Money(a.low)) r[3]:SetText(M.Money(a.usual)) r[4]:SetText(a.listed and ("%d"):format(a.listed) or "-") r[5]:SetText(p and math.abs(p) >= 10 and ("%+d%%"):format(p >= 0 and p + .5 or p - .5) or percent(p)) -- (a narrow column)
				UI.Paint(r[5], "SetTextColor", col)
			end
		end
		tab:SetHeight(34 + math.min(DAYS, #list) * 36)
		marks()
	end
end, onShow = function(body, it)
	local new = it and it ~= body.it
	body.it = it or body.it
	app.Refresh = function() if not body.top.chart.pointed then body.Fill() body.top:Draw() end end
	body.Fill()
	body.top:Draw()
	if new then body.scroll:ScrollTo(0, true) end
end })

---------------------------------------------------------------------------
-- Browse: the auction house's categories, one page for each step down
---------------------------------------------------------------------------
local function branchCard(s, depth)
	local g = s:Add(UI.Group(s.body), depth == 1 and 10 or 8)
	local rows = {}
	function g:Fill(list)
		for i = 1, math.max(#rows, #list) do
			local b, r = list[i], rows[i]
			if not r then
				r = g:Row({ picture = b.pic, title = "", value = "", chevron = true, height = 48, onClick = function(self) app:Open("cat" .. depth, self.node) end })
				rows[i] = r
			end
			r.node = b
			r:SetShown(b ~= nil)
			if b then
				local n = M.Count(b)
				r:Set({ picture = b.pic, title = b.name, value = n > 0 and BreakUpLargeNumbers(n) or "" })
				UI.Paint(r.title, "SetTextColor", n > 0 and "text" or "faint") -- nothing in it yet
			end
		end
		g:SetShown(#list > 0)
		g:Layout()
	end
	return g
end

page("browse", { title = "Browse", keep = typed, returned = typeAgain, build = function(body)
	M.Learn()
	room(body)
	local text = ""
	local area = CreateFrame("Frame", nil, body)
	area:SetPoint("TOPLEFT", body, "TOPLEFT", 0, -52)
	area:SetSize(body:GetWidth(), body:GetHeight() - 52)
	local s = UI.Scroll(area)
	warn(s)
	local none = s:Paragraph(M.LIVE and "No item by that name." or "No sample item by that name. Real prices have every item in your auction house.")
	local card = branchCard(s, 1)
	local list = itemList(s, true)
	function body.Draw(fresh)
		local want = strtrim(text):lower()
		local found = want ~= "" and M.Sorted(range()[2], "up", nil, function(it) return M.Name(it):lower():find(want, 1, true) end) or {}
		card:Fill(want == "" and M.Tree() or {})
		none:SetShown(want ~= "" and #found == 0)
		list:Set(found, fresh)
	end
	body.input = UI.Input(body, { hint = "Search for an item", search = true, max = 40, clear = true, onChange = function(t) text = t if body.Draw then body.Draw(true) end end })
	body.input:SetPoint("TOP", body, "TOP", 0, -4)
end, onShow = function(body) app.Refresh = body.Draw body.Draw() end })

for depth = 1, 3 do
	page("cat" .. depth, { title = "", keep = function(b, body) return stepsTo(b or body.node) end, restore = follow, build = function(body)
		M.Learn()
		room(body)
		local s = UI.Scroll(body)
		local card = branchCard(s, depth + 1)
		local head = s:Add(UI.Segment(s.body, { options = { { "up", "Rising" }, { "down", "Falling" }, { "price", "Price" }, { "name", "A to Z" } }, width = W,
			get = function() return app.db.sort or "up" end, set = function(v) app.db.sort = v body.Draw(true) end }), 18)
		local none = s:Paragraph(M.LIVE and "No prices in here yet." or "No sample items in here yet.")
		local list = itemList(s, true)
		function body.Draw(fresh)
			local b = body.node
			local found = M.Sorted(range()[2], app.db.sort or "up", M.Under(b))
			body:SetTitle(b.name)
			card:Fill(b.kids)
			head:SetShown(#found > 1)
			head:Refresh()
			none:SetShown(#found == 0)
			list:Set(found, fresh)
			if fresh == "new" then s:ScrollTo(0, true) end
		end
	end, onShow = function(body, node)
		local new = node and node ~= body.node -- not on the way back
		body.node = node or body.node
		app.Refresh = body.Draw
		body.Draw(new and "new")
	end })
end
