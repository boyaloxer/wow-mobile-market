-- Market: what things sell for, and what they used to.
local _, M = ...
local UI = WoWMobile.UI
local app = WoWMobile:RegisterApp({ id = "market", name = "Market", icon = "Interface\\AddOns\\WoWMobile_Market\\icon", color = { .05, .3, .2 }, version = "0.1", author = "WoW Mobile", start = "main",
	onInit = function(app)
		app.db.range = app.db.range or "1W"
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
		app:RegisterEvent("BAG_UPDATE_DELAYED", function() if app:IsOpen() and app.Refresh then app.Refresh() end end)
	end })
M.app = app
app:SetTabs({ { screen = "main", label = "Market", glyph = "star" }, { screen = "browse", label = "Browse", glyph = "list" } })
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

local function range() for _, r in ipairs(M.RANGES) do if r[1] == app.db.range then return r end end return M.RANGES[2] end
local function change(now, before) local p = (now / before - 1) * 100 return p, p >= 0 and "good" or "danger" end
local function percent(p) return ("%s%.1f%%"):format(p >= 0 and "+" or "-", math.abs(p)) end
local function watched(it) for i, n in ipairs(app.db.watch) do if n == it.id then return i end end end

-- a row: picture, name, small line, price and change
local function itemRow(parent)
	local b = UI.Button(parent, { text = "", style = "plain", width = W, height = 60, onClick = function(self) app:Open("item", self.it) end })
	local pic = face(b, 38)
	pic:SetPoint("LEFT", b, "LEFT", 0, 0)
	local name = UI.Text(b, "", { size = 14, weight = "medium", width = 162 })
	name:SetPoint("LEFT", b, "LEFT", 48, 9)
	local sub = UI.Text(b, "", { size = 11, color = "sub", width = 162 })
	sub:SetPoint("LEFT", b, "LEFT", 48, -10)
	local spark = M.Spark(b, 40, 24)
	spark:SetPoint("LEFT", b, "LEFT", 213, 0)
	local price = UI.Text(b, "", { size = 14, weight = "medium", justify = "RIGHT", width = 72 })
	price:SetPoint("RIGHT", b, "RIGHT", 0, 9)
	local move = UI.Text(b, "", { size = 12, weight = "medium", justify = "RIGHT", width = 72 })
	move:SetPoint("RIGHT", b, "RIGHT", 0, -10)
	function b:Set(it, hours)
		self.it = it
		local now = M.Price(it, 0)
		local p, col = change(now, M.Price(it, hours))
		local own = M.Own(it)
		setFace(pic, it)
		name:SetText(M.Name(it))
		sub:SetText(own > 0 and "You have " .. own or M.Listed(it, 0) .. " listed")
		price:SetText(M.Money(now))
		move:SetText(percent(p))
		UI.Paint(move, "SetTextColor", col)
		spark:Set(M.Series(function(h) return M.Price(it, h) end, hours, spark.n), col)
	end
	return b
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
	local seg = {}
	for i, r in ipairs(M.RANGES) do seg[i] = { r[1], r[1] } end
	local pick = UI.Segment(box, { options = seg, width = W, get = function() return app.db.range end, set = function(v) app.db.range = v box:Draw(true) end })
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

---------------------------------------------------------------------------
app:AddScreen("main", { title = "Market", build = function(body)
	local s = UI.Scroll(body)
	local what = s:Add(UI.Text(s.body, "", { size = 13, color = "sub" }), 2)
	local top = s:Add(priceChart(s, 128, function()
		local count = {}
		for _, it in ipairs(M.items) do local n = M.Own(it) if n > 0 then count[it] = n end end
		what:SetText("What you're carrying is worth")
		if not next(count) then
			what:SetText("One of each item you're watching")
			for _, id in ipairs(app.db.watch) do if M.byID[id] then count[M.byID[id]] = 1 end end
		end
		if not next(count) then what:SetText(M.Name(M.items[1])) count[M.items[1]] = 1 end
		return M.Worth(count)
	end), 4)
	local watching = s:Heading("Watching")
	local rows = {}
	for i = 1, 20 do rows[i] = s:Add(itemRow(s.body), i == 1 and 4 or 0) end
	s:Heading("Biggest moves")
	local moves = {}
	for i = 1, 4 do moves[i] = s:Add(itemRow(s.body), i == 1 and 4 or 0) end
	s:Paragraph("These are sample prices, made up to try the app. Real ones come when players can share their scans.")
	top.onDraw = function(r)
		for i, b in ipairs(rows) do
			local it = M.byID[app.db.watch[i] or 0]
			b:SetShown(it ~= nil)
			if it then b:Set(it, r[2]) end
		end
		watching:SetShown(#app.db.watch > 0)
		local l = {}
		for i, it in ipairs(M.items) do l[i] = { it, math.abs(M.Price(it, 0) / M.Price(it, r[2]) - 1) } end
		table.sort(l, function(a, b) return a[2] > b[2] end)
		for i, b in ipairs(moves) do b:Set(l[i][1], r[2]) end
		s:Layout()
	end
	body.scroll, body.top = s, top
end, onShow = function(body) app.Refresh = function() if not body.top.chart.pointed then body.top:Draw() end end body.top:Draw() end })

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
	card:SetSize(W, 118)
	UI.Box(card, 14, "surface")
	local num = {}
	for i, label in ipairs({ "Low", "High", "Usual price", "Now against usual", "You have", "Worth" }) do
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
	s:Paragraph("These are sample prices, made up to try the app. Real ones come when players can share their scans.")

	top.onDraw = function(r, it)
		local v = {}
		for i = 1, 41 do v[i] = M.Listed(it, r[2] * (41 - i) / 40) end
		bars:Set(v)
		many:SetText(M.Listed(it, 0) .. " right now")
		local own = M.Own(it)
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
		num[5]:SetText(own > 0 and tostring(own) or "None")
		num[6]:SetText(own > 0 and M.Money(own * now) or "-")
	end
	function body.Fill()
		local it = body.it
		body:SetTitle(M.Name(it))
		setFace(pic, it)
		kind:SetText(it.what .. "\nSample prices")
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
	body.it = it or body.it
	app.Refresh = function() if not body.top.chart.pointed then body.Fill() body.top:Draw() end end
	body.Fill()
	body.top:Draw()
	if it then body.scroll:ScrollTo(0, true) end
end })

---------------------------------------------------------------------------
app:AddScreen("browse", { title = "Browse", build = function(body)
	local rows, want = {}, "All"
	local area = CreateFrame("Frame", nil, body)
	area:SetPoint("TOPLEFT", body, "TOPLEFT", 0, -100)
	area:SetSize(body:GetWidth(), body:GetHeight() - 100)
	local s = UI.Scroll(area)
	local text = ""
	function body.Fill()
		for i, it in ipairs(M.items) do
			local ok = (want == "All" or it.kind == want) and M.Name(it):lower():find(text:lower(), 1, true)
			rows[i]:SetShown(ok and true or false)
			if ok then rows[i]:Set(it, range()[2]) end
		end
		s:Layout()
	end
	for i = 1, #M.items do rows[i] = s:Add(itemRow(s.body), i == 1 and 2 or 0) end
	UI.Input(body, { hint = "Search for an item", max = 40, onChange = function(t) text = t body.Fill() end }):SetPoint("TOP", body, "TOP", 0, -4)
	local seg = UI.Segment(body, { options = { { "All", "All" }, { "Herbs", "Herbs" }, { "Metal", "Metal" }, { "Cloth", "Cloth" }, { "Potions", "Potions" }, { "Magic", "Magic" } }, width = W, get = function() return want end, set = function(v) want = v body.Fill() end })
	seg:SetPoint("TOP", body, "TOP", 0, -58)
end, onShow = function(body) app.Refresh = body.Fill body.Fill() end })
