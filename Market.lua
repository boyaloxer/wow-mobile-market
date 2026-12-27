-- Market: what things sell for, and what they used to.
local _, M = ...
local UI = WoWMobile.UI
local app = WoWMobile:RegisterApp({ id = "market", name = "Market", icon = "Interface\\AddOns\\WoWMobile_Market\\icon", color = { .05, .3, .2 }, version = "0.2", author = "WoW Mobile", start = "main",
	onInit = function(app)
		app.db.range = app.db.range or "1D"
		app.db.watch = app.db.watch or { 13468, 12360, 14047, 13444, 7078 }
		app.db.bells = app.db.bells or {} -- item id -> the price when it was set
		app:Every(60, function()
			for id, was in pairs(app.db.bells) do
				local it = M.byID[id]
				local now = it and M.Price(it, 0)
				if now and math.abs(now / was - 1) >= .05 then
					app.db.bells[id] = now
					app:Notify({ title = M.Name(it) .. (now > was and " is up" or " is down"), text = "Now " .. M.Money(now) .. ", was " .. M.Money(was) .. ". (Sample price)", screen = "item", arg = it })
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
app:SetTabs({ { screen = "main", label = "Top movers", glyph = "signal" }, { screen = "browse", label = "Browse", glyph = "list" }, { screen = "watch", label = "Watchlist", glyph = "star" } })
local W = 328
local function face(parent, size) -- an item's picture, with round corners
	local t = parent:CreateTexture(nil, "ARTWORK")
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
local function change(now, before) local p = (now / before - 1) * 100 return p, p >= 0 and "good" or "danger" end
local function percent(p) return ("%s%.1f%%"):format(p >= 0 and "+" or "-", math.abs(p)) end
local function watched(it) for i, n in ipairs(app.db.watch) do if n == it.id then return i end end end

-- a row: picture, name, small line, price and change
local function itemRow(parent)
	local b = UI.Button(parent, { text = "", style = "plain", width = W, height = 60, onClick = function(self) app:Open("item", self.it) end })
	local pic = face(b, 38)
	pic:SetPoint("LEFT", b, "LEFT", 0, 0)
	local name = UI.Text(b, "", { size = 14, weight = "medium", width = 204 })
	name:SetPoint("LEFT", b, "LEFT", 48, 9)
	local sub = UI.Text(b, "", { size = 11, color = "sub", width = 84 })
	sub:SetPoint("LEFT", b, "LEFT", 48, -10)
	local spark = M.Spark(b, 92, 15)
	spark:SetPoint("LEFT", b, "LEFT", 146, -11)
	local price = UI.Text(b, "", { size = 14, weight = "medium", justify = "RIGHT", width = 72 })
	price:SetPoint("RIGHT", b, "RIGHT", 0, 9)
	local move = UI.Text(b, "", { size = 12, weight = "medium", justify = "RIGHT", width = 72 })
	move:SetPoint("RIGHT", b, "RIGHT", 0, -10)
	function b:Set(it, hours)
		self.it = it
		local now = M.Price(it, 0)
		local p, col = change(now, M.Price(it, hours))
		setFace(pic, it)
		name:SetText(M.Name(it))
		sub:SetText(M.Listed(it, 0) .. " listed")
		price:SetText(M.Money(now))
		move:SetText(percent(p))
		UI.Paint(move, "SetTextColor", col)
		spark:Set(M.Series(function(h) return M.Price(it, h) end, hours, spark.n), col)
	end
	return b
end

-- time ranges, as wide as the page
local function ranges(parent, redraw)
	local seg = {}
	for i, r in ipairs(M.RANGES) do seg[i] = { r[1], r[1] } end
	return UI.Segment(parent, { options = seg, width = W, get = function() return app.db.range end, set = function(v) app.db.range = v redraw(true) end })
end
-- a big price that follows the finger, over a chart, with the time ranges under it
local function priceChart(scroll, height, get)
	local box = CreateFrame("Frame", nil, scroll.body)
	box:SetSize(W, height + 128)
	local big = UI.Text(box, "", { size = 32, weight = "bold" })
	big:SetPoint("TOPLEFT", box, "TOPLEFT", 0, 0)
	local move = UI.Text(box, "", { size = 14, weight = "medium" })
	move:SetPoint("TOPLEFT", box, "TOPLEFT", 1, -42)
	local chart, series
	local function head(v, ago, bar)
		local now, first, r = v or series[#series], series[1], range()
		local p, col = change(now, first)
		big:SetText(M.Money(now))
		if bar then
			move:SetText("Low " .. M.Money(bar.low) .. "   High " .. M.Money(bar.high))
			UI.Paint(move, "SetTextColor", "sub")
		else
			move:SetText((p >= 0 and "+" or "-") .. M.Money(math.abs(now - first)) .. "  (" .. percent(p) .. ")" .. (v and "" or "  " .. r[3]))
			UI.Paint(move, "SetTextColor", col)
		end
	end
	chart = M.Chart(box, W, height, head)
	chart:SetPoint("TOPLEFT", box, "TOPLEFT", 0, -80)
	local pick = ranges(box, function() box:Draw(true) end)
	pick:SetPoint("TOPLEFT", chart, "BOTTOMLEFT", 0, -12)
	function box:Draw(animate)
		local r = range()
		local price, it = get()
		series = M.Series(price, r[2], 83)
		local _, col = change(series[83], series[1])
		local bars
		if self.candles and it then
			bars = {}
			for i = 1, 24 do bars[i] = M.Day(it, 0, r[2] * (24 - i) / 24, r[2] * (25 - i) / 24) end
		end
		chart:Set({ values = series, bars = bars, color = col, hours = r[2] }, animate)
		pick:Refresh()
		if self.onDraw then self.onDraw(r, it) end
	end
	box.chart, box.pick = chart, pick
	return box
end

local SAMPLE = "These are sample prices, made up to try the app. Real ones come when players can share their scans."
-- a list of items that grows as it needs to: 30, then 30 more
local function itemList(s, since)
	-- which time the changes are over, where the page doesn't say
	local note = since and s:Add(UI.Text(s.body, "", { size = 12, color = "sub", justify = "RIGHT", width = W }), 14)
	local rows, list, most = {}, {}, 30
	local more
	local l = {}
	local function draw()
		local hours = range()[2]
		for i = 1, math.max(#rows, math.min(#list, most)) do
			local b, e = rows[i], i <= most and list[i]
			if not b then
				b = s:Add(itemRow(s.body), i == 1 and 6 or 0)
				table.insert(s.items, #s.items - #l.after, table.remove(s.items)) -- before what stands under the list
				rows[i] = b
			end
			b:SetShown(e and true or false)
			if e then b:Set(e.it, hours) end
		end
		more:SetShown(#list > most)
		if note then note:SetShown(#list > 0) note:SetText("Change " .. range()[3]) end
		s:Layout()
	end
	more = s:Add(UI.Button(s.body, { text = "Show more", style = "soft", onClick = function() most = most + 30 draw() end }), 10)
	l.after = { more, s:Paragraph(SAMPLE) }
	function l:Set(new, fresh) list = new if fresh then most = 30 end draw() end
	return l
end

---------------------------------------------------------------------------
-- What rose the most
---------------------------------------------------------------------------
app:AddScreen("main", { title = "Top movers", build = function(body)
	M.Learn()
	local s = UI.Scroll(body)
	local pick = s:Add(ranges(s.body, function(a) body.Draw(a) end), 4)
	-- the first one large, with its chart
	local card = CreateFrame("Button", nil, s.body)
	card:SetSize(W, 196)
	UI.Box(card, 16, "surface")
	local pic = face(card, 40)
	pic:SetPoint("TOPLEFT", card, "TOPLEFT", 14, -14)
	local name = UI.Text(card, "", { size = 14, weight = "bold", width = 178 })
	name:SetPoint("TOPLEFT", card, "TOPLEFT", 64, -16)
	local place = UI.Text(card, "", { size = 11, color = "sub", width = 150 })
	place:SetPoint("TOPLEFT", card, "TOPLEFT", 64, -38)
	local rise = UI.Text(card, "", { size = 18, weight = "bold", justify = "RIGHT", width = 76 })
	rise:SetPoint("TOPRIGHT", card, "TOPRIGHT", -14, -14)
	local price = UI.Text(card, "", { size = 12, color = "sub", justify = "RIGHT", width = 100 })
	price:SetPoint("TOPRIGHT", card, "TOPRIGHT", -14, -38)
	local chart
	local first
	chart = M.Chart(card, W - 28, 96, function(v, ago)
		if not chart or not chart.d then return end
		local now = v or chart.d.values[#chart.d.values]
		local p, col = change(now, chart.d.values[1])
		rise:SetText(percent(p))
		UI.Paint(rise, "SetTextColor", col)
		price:SetText(M.Money(now))
	end)
	chart:SetPoint("BOTTOMLEFT", card, "BOTTOMLEFT", 14, 14)
	card:RegisterForClicks("LeftButtonUp")
	card:SetScript("OnClick", function() if first then app:Open("item", first) end end)
	chart:SetScript("OnMouseUp", function() if first then app:Open("item", first) end end)
	s:Add(card, 14)
	local list = itemList(s)
	function body.Draw(fresh)
		local r = range()
		local up = M.Sorted(r[2], "up")
		while up[1] and up[#up].move <= 0 do up[#up] = nil end -- only what rose
		card:SetShown(up[1] ~= nil)
		if up[1] then
			local it = table.remove(up, 1).it
			local same = first == it
			first = it
			setFace(pic, it)
			name:SetText(M.Name(it))
			place:SetText(M.Place(it):match("[^>]+$"):gsub("^ ", "") .. "")
			local v = M.Series(function(h) return M.Price(it, h) end, r[2], 83)
			chart:Set({ values = v, color = "good", hours = r[2] }, fresh and same)
		end
		pick:Refresh()
		list:Set(up, fresh)
	end
	body.scroll, body.chart = s, chart
end, onShow = function(body) app.Refresh = function() if not body.chart.pointed then body.Draw() end end body.Draw() end })

---------------------------------------------------------------------------
-- Watched items
---------------------------------------------------------------------------
app:AddScreen("watch", { title = "Watchlist", build = function(body)
	M.Learn()
	local s = UI.Scroll(body)
	local pick = s:Add(ranges(s.body, function() body.Draw() end), 4)
	local none = s:Paragraph("Nothing here yet. Open any item and tap its star to follow it.")
	local list = itemList(s)
	function body.Draw()
		local l = {}
		for _, id in ipairs(app.db.watch) do if M.byID[id] then l[#l + 1] = { it = M.byID[id] } end end
		none:SetShown(#l == 0)
		pick:Refresh()
		list:Set(l)
	end
end, onShow = function(body) app.Refresh = body.Draw body.Draw() end })

---------------------------------------------------------------------------
app:AddScreen("item", { title = "", build = function(body)
	local s = UI.Scroll(body)
	body.scroll = s
	local headline = CreateFrame("Frame", nil, s.body)
	headline:SetSize(W, 40)
	local pic = face(headline, 38)
	pic:SetPoint("LEFT")
	local kind = UI.Text(headline, "", { size = 13, color = "sub", width = 170 })
	kind:SetPoint("LEFT", headline, "LEFT", 48, 0)
	local function tool(glyph, x, fn)
		local b = UI.IconButton(headline, { glyph = glyph, size = 34, color = "sub", background = "raised", onClick = fn })
		b:SetPoint("RIGHT", headline, "RIGHT", x, 0)
		return b
	end
	local star, bell
	local function marks()
		UI.Paint(star.glyph, "SetVertexColor", watched(body.it) and "warn" or "sub")
		UI.Paint(bell.glyph, "SetVertexColor", app.db.bells[body.it.id] and "accent" or "sub")
	end
	star = tool("star", 0, function() local i = watched(body.it) if i then table.remove(app.db.watch, i) elseif #app.db.watch >= 20 then app:Notify({ title = "Your watchlist is full", text = "It holds 20. Take one off first.", silent = true }) else table.insert(app.db.watch, body.it.id) end marks() end)
	bell = tool("bell", -42, function() 
		local id = body.it.id
		app.db.bells[id] = not app.db.bells[id] and M.Price(body.it, 0) or nil
		marks()
		if app.db.bells[id] then app:Notify({ title = "Alert on", text = "You'll hear when " .. M.Name(body.it) .. " moves 5% or more.", silent = true }) end
	 end)
	s:Add(headline, 2)

	local top = s:Add(priceChart(s, 190, function() local it = body.it return function(h) return M.Price(it, h) end, it end), 10)
	body.top = top
	local style = UI.Segment(top, { options = { { false, "Line" }, { true, "Candles" } }, width = 132, get = function() return top.candles or false end, set = function(v) top.candles = v top:Draw() end })
	style:SetPoint("TOPRIGHT", top, "TOPRIGHT", 0, -2)

	local lh = CreateFrame("Frame", nil, s.body)
	lh:SetSize(W, 18)
	UI.Text(lh, "Listed", { size = 12, weight = "medium", color = "sub" }):SetPoint("LEFT")
	local many = UI.Text(lh, "", { size = 12, color = "sub", justify = "RIGHT" })
	many:SetPoint("RIGHT")
	s:Add(lh, 14)
	local bars = s:Add(M.Bars(s.body, W, 38, 41), 4)

	-- the numbers, two by two
	local card = CreateFrame("Frame", nil, s.body)
	card:SetSize(W, 84)
	UI.Box(card, 14, "surface")
	local num = {}
	for i, label in ipairs({ "Low", "High", "Usual price", "Now against usual" }) do
		local x, y = (i - 1) % 2 * 164 + 14, -math.floor((i - 1) / 2) * 35 - 10
		UI.Text(card, label, { size = 11, color = "sub" }):SetPoint("TOPLEFT", card, "TOPLEFT", x, y)
		num[i] = UI.Text(card, "", { size = 14, weight = "medium" })
		num[i]:SetPoint("TOPLEFT", card, "TOPLEFT", x, y - 14)
	end
	s:Add(card, 16)

	-- day by day
	s:Heading("Price history")
	local tab = CreateFrame("Frame", nil, s.body)
	local DAYS = 14
	tab:SetSize(W, 34 + DAYS * 36)
	UI.Box(tab, 14, "surface")
	local X = { { 14, "LEFT", 70 }, { 68, "RIGHT", 72 }, { 142, "RIGHT", 72 }, { 218, "RIGHT", 44 }, { 266, "RIGHT", 50 } }
	local function cells(y, size, color)
		local r = {}
		for i, q in ipairs(X) do
			r[i] = UI.Text(tab, "", { size = size, color = color or i == 1 and "sub" or "text", justify = q[2], width = q[3] })
			r[i]:SetPoint("TOPLEFT", tab, "TOPLEFT", q[1], y)
		end
		return r
	end
	for i, t in ipairs({ "Day", "Lowest", "Usual", "Listed", "" }) do cells(-10, 11, "sub")[i]:SetText(t) end
	local days = {}
	for d = 1, DAYS do days[d] = cells(-34 - (d - 1) * 36 - 8, 12) end
	s:Add(tab, 6)
	s:Paragraph(SAMPLE)

	top.onDraw = function(r, it)
		local v = {}
		for i = 1, 41 do v[i] = M.Listed(it, r[2] * (41 - i) / 40) end
		bars:Set(v)
		many:SetText(M.Listed(it, 0) .. " right now")
		local all = M.Day(it, 0, 0, r[2])
		local now = M.Price(it, 0)
		for i = 0, 82 do -- the same moments the chart shows
			local q = M.Price(it, r[2] * i / 82)
			all.low, all.high = math.min(all.low, q), math.max(all.high, q)
		end
		num[1]:SetText(M.Money(all.low))
		num[2]:SetText(M.Money(all.high))
		num[3]:SetText(M.Money(all.usual))
		local p, col = change(now, all.usual)
		num[4]:SetText(percent(p))
		UI.Paint(num[4], "SetTextColor", col)
	end
	function body.Fill()
		local it = body.it
		body:SetTitle(M.Name(it))
		setFace(pic, it)
		kind:SetText(M.Place(it):match("[^>]+$"):gsub("^ ", "") .. "\nSample prices")
		for d, r in ipairs(days) do
			local a, b = M.Day(it, d - 1), M.Day(it, d)
			local p, col = change(a.usual, b.usual)
			r[1]:SetText(M.DayName(d - 1))
			r[2]:SetText(M.Money(a.low)) r[3]:SetText(M.Money(a.usual)) r[4]:SetText(("%d"):format(a.listed)) r[5]:SetText(percent(p))
			UI.Paint(r[5], "SetTextColor", col)
		end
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
	local g = s:Add(UI.Group(s.body), 14)
	local rows = {}
	function g:Fill(list)
		for i = 1, math.max(#rows, #list) do
			local b, r = list[i], rows[i]
			if not r then
				r = g:Row({ title = "", value = "", chevron = true, height = 48, onClick = function(self) app:Open("cat" .. depth, self.node) end })
				rows[i] = r
			end
			r.node = b
			r:SetShown(b ~= nil)
			if b then
				local n = M.Count(b)
				r:Set({ title = b.name, value = n > 0 and tostring(n) or "" })
				UI.Paint(r.title, "SetTextColor", n > 0 and "text" or "faint") -- nothing in it yet
			end
		end
		g:SetShown(#list > 0)
		g:Layout()
	end
	return g
end

app:AddScreen("browse", { title = "Browse", build = function(body)
	M.Learn()
	local text = ""
	local area = CreateFrame("Frame", nil, body)
	area:SetPoint("TOPLEFT", body, "TOPLEFT", 0, -52)
	area:SetSize(body:GetWidth(), body:GetHeight() - 52)
	local s = UI.Scroll(area)
	local none = s:Paragraph("No item by that name.")
	local card = branchCard(s, 1)
	local list = itemList(s, true)
	function body.Draw(fresh)
		local want = strtrim(text):lower()
		local found = want ~= "" and M.Sorted(range()[2], "up", function(it) return M.Name(it):lower():find(want, 1, true) end) or {}
		card:Fill(want == "" and M.Tree() or {})
		none:SetShown(want ~= "" and #found == 0)
		list:Set(found, fresh)
	end
	UI.Input(body, { hint = "Search for an item", max = 40, onChange = function(t) text = t if body.Draw then body.Draw(true) end end }):SetPoint("TOP", body, "TOP", 0, -4)
end, onShow = function(body) app.Refresh = body.Draw body.Draw() end })

for depth = 1, 3 do
	app:AddScreen("cat" .. depth, { title = "", build = function(body)
		local s = UI.Scroll(body)
		local card = branchCard(s, depth + 1)
		local head = s:Add(UI.Segment(s.body, { options = { { "up", "Rising" }, { "down", "Falling" }, { "price", "Price" }, { "name", "A to Z" } }, width = W,
			get = function() return app.db.sort or "up" end, set = function(v) app.db.sort = v body.Draw(true) end }), 18)
		local none = s:Paragraph("No sample items in here yet.")
		local list = itemList(s, true)
		function body.Draw(fresh)
			local b = body.node
			local found = M.Sorted(range()[2], app.db.sort or "up", function(it) return M.In(b, it) end)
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
