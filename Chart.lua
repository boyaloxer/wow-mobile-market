-- Copyright (C) 2026 boyaloxer
-- SPDX-License-Identifier: GPL-2.0-only
-- Chart: a price line with light under it, or candles. It is read by pointing at it. New data flows in from the old.
local _, M = ...
local UI = WoWMobile.UI
local WHITE, LINE, RAMP = "Interface\\Buttons\\WHITE8X8", "Interface\\AddOns\\WoWMobile_Market\\line", "Interface\\AddOns\\WoWMobile\\Media\\cam\\ramp"
local N = 83 -- points
local function circle(parent, size)
	local t = parent:CreateTexture(nil, "OVERLAY")
	t:SetTexture("Interface\\AddOns\\WoWMobile\\Media\\circle")
	t:SetSize(size, size)
	t:SetPoint("CENTER")
	return t
end

local function line(parent, thick, layer)
	local l = parent:CreateLine(nil, layer or "ARTWORK")
	l:SetTexture(LINE) -- soft along its sides, so a slope has no steps
	l:SetThickness(thick * 1.5)
	return l
end

-- a small one, for lists
function M.Spark(parent, w, h)
	local f = CreateFrame("Frame", nil, parent)
	f:SetSize(w, h)
	local n, ls = 23, {}
	for i = 1, n - 1 do ls[i] = line(f, 1.4) end
	function f:Set(v, col)
		local lo, hi = math.huge, -math.huge
		for i = 1, n do lo, hi = math.min(lo, v[i]), math.max(hi, v[i]) end
		local function y(i) return hi > lo and (v[i] - lo) / (hi - lo) * h or h / 2 end
		for i, l in ipairs(ls) do
			l:SetStartPoint("BOTTOMLEFT", f, (i - 1) / (n - 1) * w, y(i))
			l:SetEndPoint("BOTTOMLEFT", f, i / (n - 1) * w, y(i + 1))
			UI.Paint(l, "SetVertexColor", col)
		end
	end
	f.n = n
	return f
end

function M.Chart(parent, w, h, onPoint)
	local c = CreateFrame("Frame", nil, parent)
	c:SetSize(w, h)
	c:EnableMouse(true)
	local plot = CreateFrame("Frame", nil, c)
	plot:SetPoint("BOTTOMLEFT", c, "BOTTOMLEFT", 0, 0)
	plot:SetSize(w, h)
	local lines, cols, candles, grid = {}, {}, {}, {}
	for i = 1, N - 1 do lines[i] = line(plot, 1.7) end
	for i = 1, w / 2 do
		local t = plot:CreateTexture(nil, "BACKGROUND", nil, 1)
		t:SetTexture(RAMP)
		t:SetWidth(2)
		t:SetPoint("BOTTOMLEFT", plot, "BOTTOMLEFT", (i - 1) * 2, 0)
		cols[i] = t
	end
	for i = 1, 3 do -- the high and the low, written over and under the line at the left, and a fine line in the middle
		local g = plot:CreateTexture(nil, "BACKGROUND", nil, 0)
		g:SetTexture(WHITE)
		UI.Paint(g, "SetVertexColor", "line")
		g:SetSize(w, 1)
		local t = UI.Text(plot, "", { size = 11, color = "sub" })
		grid[i] = { g, t }
	end
	-- pointing at it
	local hair = plot:CreateTexture(nil, "ARTWORK", nil, 3)
	hair:SetTexture(WHITE)
	hair:SetSize(1, h)
	UI.Paint(hair, "SetVertexColor", "text", .45)
	local over = CreateFrame("Frame", nil, plot)
	over:SetFrameLevel(plot:GetFrameLevel() + 2)
	over:SetSize(1, 1)
	local halo, dot = circle(over, 18), circle(over, 7)
	local tag = UI.Text(over, "", { size = 11, weight = "medium", color = "text", justify = "CENTER" })
	c.at = {} -- where the line is now, 0..1

	local function shape(at)
		for i, l in ipairs(lines) do
			l:SetStartPoint("BOTTOMLEFT", plot, (i - 1) / (N - 1) * w, at[i] * h)
			l:SetEndPoint("BOTTOMLEFT", plot, i / (N - 1) * w, at[i + 1] * h)
		end
		for i, t in ipairs(cols) do
			local x = (i - .5) / #cols * (N - 1) + 1
			local a = math.floor(x)
			local y = at[a] + ((at[a + 1] or at[a]) - at[a]) * (x - a)
			t:SetHeight(math.max(1, y * h))
			t:SetTexCoord(0, 1, math.max(.01, y), 0)
		end
	end
	local function dots(i, y)
		over:ClearAllPoints()
		over:SetPoint("CENTER", plot, "BOTTOMLEFT", (i - 1) / (N - 1) * w, y * h)
	end

	-- d: values (N), bars (candles: open, close, low, high), color, hours, bar
	function c:Set(d, animate)
		self.d = d
		local lo, hi = math.huge, -math.huge
		for _, v in ipairs(d.values) do lo, hi = math.min(lo, v), math.max(hi, v) end
		if d.bars then for _, b in ipairs(d.bars) do lo, hi = math.min(lo, b.low), math.max(hi, b.high) end end
		local pad = (hi - lo) * .1
		local function y(v) return hi > lo and (v - lo + pad) / (hi - lo + 2 * pad) or .5 end
		self.y = y
		for i, v in ipairs({ hi, (hi + lo) / 2, lo }) do
			local g = grid[i]
			g[1]:SetPoint("BOTTOMLEFT", plot, "BOTTOMLEFT", 0, y(v) * h)
			g[1]:SetShown(d.bars ~= nil) -- candles need something to be read against
			g[2]:SetText(i ~= 2 and M.Money(v) or "")
			g[2]:SetPoint(i == 1 and "BOTTOMLEFT" or "TOPLEFT", plot, i == 1 and "TOPLEFT" or "BOTTOMLEFT", 0, i == 1 and -2 or 0)
		end
		local to = {}
		for i, v in ipairs(d.values) do to[i] = y(v) end
		local from = #self.at == N and { unpack(self.at) } or to
		for _, l in ipairs(lines) do l:SetShown(not d.bars) UI.Paint(l, "SetVertexColor", d.color) end
		for _, t in ipairs(cols) do t:SetShown(not d.bars) UI.Paint(t, "SetVertexColor", d.color, .30) end
		self.go = (self.go or 0) + 1
		local mine, start = self.go, GetTime()
		local function step()
			if self.go ~= mine then return true end
			local k = animate and math.min(1, (GetTime() - start) / .38) or 1
			k = 1 - (1 - k) ^ 3
			for i = 1, N do self.at[i] = from[i] + (to[i] - from[i]) * k end
			shape(self.at)
			if not self.pointed then dots(N, self.at[N]) end
			return k >= 1
		end
		self.step = not step() and step or nil
		for i = 1, math.max(#candles, d.bars and #d.bars or 0) do
			local b, t = d.bars and d.bars[i], candles[i]
			if not t then
				t = { plot:CreateTexture(nil, "ARTWORK", nil, 1), plot:CreateTexture(nil, "ARTWORK", nil, 2) }
				for _, q in ipairs(t) do q:SetTexture(WHITE) end
				candles[i] = t
			end
			for _, q in ipairs(t) do q:SetShown(b ~= nil) end
			if b then
				local slot = w / #d.bars
				local x, col = (i - .5) * slot, b.close >= b.open and "up" or "down"
				t[1]:SetSize(1.4, math.max(1, (y(b.high) - y(b.low)) * h))
				t[1]:SetPoint("BOTTOM", plot, "BOTTOMLEFT", x, y(b.low) * h)
				t[2]:SetSize(slot * .62, math.max(2, math.abs(y(b.close) - y(b.open)) * h))
				t[2]:SetPoint("BOTTOM", plot, "BOTTOMLEFT", x, math.min(y(b.close), y(b.open)) * h)
				for _, q in ipairs(t) do UI.Paint(q, "SetVertexColor", col) end
			end
		end
		UI.Paint(dot, "SetVertexColor", d.color)
		UI.Paint(halo, "SetVertexColor", d.color, .28)
		self:Point(nil)
	end
	-- x: 0..1 across, or nil
	function c:Point(x)
		self.pointed = x ~= nil
		hair:SetShown(x ~= nil)
		tag:SetShown(x ~= nil)
		grid[1][2]:SetShown(x == nil) -- the time stands there now
		local d = self.d
		dot:SetShown(x ~= nil or not d.bars)
		halo:SetShown(dot:IsShown())
		if not x then
			if self.at[N] then dots(N, self.at[N]) end
			if onPoint then onPoint(nil) end
			return
		end
		local i = math.floor(x * (N - 1) + .5) + 1
		local v, px = d.values[i], (i - 1) / (N - 1) * w
		local b
		if d.bars then
			local k = math.min(#d.bars, math.floor(x * #d.bars) + 1)
			b = d.bars[k]
			v, px = b.close, (k - .5) * w / #d.bars
			i = px / w * (N - 1) + 1
		end
		hair:SetPoint("BOTTOM", plot, "BOTTOMLEFT", px, 0)
		dots(i, self.y(v))
		local ago = d.hours * (1 - px / w)
		tag:SetText(M.When(ago))
		tag:ClearAllPoints()
		tag:SetPoint("BOTTOM", plot, "TOPLEFT", math.max(48, math.min(w - 48, px)), 3)
		if onPoint then onPoint(v, ago, b) end
	end
	c:SetScript("OnUpdate", function(self)
		if self.step and self.step() then self.step = nil end
		if self.over and self.d then
			local x = (GetCursorPosition() / self:GetEffectiveScale() - self:GetLeft()) / w
			x = math.max(0, math.min(1, x))
			if x ~= self.x then self.x = x self:Point(x) end
		end
	end)
	c:SetScript("OnEnter", function(self) self.over = true end)
	c:SetScript("OnLeave", function(self) self.over, self.x = false, nil self:Point(nil) end)
	return c
end

-- bars that share the chart's time: how many are listed
function M.Bars(parent, w, h, n)
	local f = CreateFrame("Frame", nil, parent)
	f:SetSize(w, h)
	local ts, wide = {}, w / n - 2.6
	for i = 1, n do -- with round ends; the last one is now
		local b = CreateFrame("Frame", nil, f)
		b:SetPoint("BOTTOMLEFT", f, "BOTTOMLEFT", (i - 1) * w / n + 1.3, 0)
		b:SetWidth(wide)
		UI.Box(b, math.min(2, wide / 2), i == n and "up" or "text", i == n and 1 or .3)
		ts[i] = b
	end
	function f:Set(v)
		local top = 0
		for i = 1, n do top = math.max(top, v[i]) end
		for i, b in ipairs(ts) do b:SetHeight(math.max(4, v[i] / top * h)) end
	end
	return f
end
