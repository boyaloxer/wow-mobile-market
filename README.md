# WoW Mobile: Market

An auction house app for the WoW Mobile phone: top movers, charts and price history for WoW Forever, a watchlist and price alerts.
It needs the **WoW Mobile** addon.

- **The addon** is this folder. Install it as `Interface/AddOns/WoWMobile_Market`, next to `WoWMobile`.
- **The companion** ([companion/](companion)) is a small program for Windows and Mac that brings in real prices once an hour.
  Without it the app shows sample prices.

Prices: **Data by [Umbral Market](https://umbralmarket.com/forever)**. Each player's companion fetches its own, so never publish a
`WoWMobile_MarketData` folder.

## Working on it

- `python3 tools/test.py` runs the app in the phone's simulated WoW. It needs the `wow-mobile` repository beside this one.
- `go test ./...` in `companion` checks the companion, and `python3 companion/package.py` makes its two downloads.
- How apps are made: `DEVELOPERS.md` in the `wow-mobile` repository.

License: GPL-2.0-only
