# WoW Mobile: Market

**The auction house as a stocks app, on your phone in World of Warcraft: Forever.**
See what's rising, follow an item's price over time, and keep a watchlist.

![Top movers, an item's chart, the auction house's categories and the watchlist, on sample prices](docs/screens.png)

## What it does

- **Top movers:** the biggest price rises over a day, a week, a month or since launch. A noise filter hides odd listings and
  things that hardly sell.
- **Charts and history:** price as a line or candles, how many are listed, lows and highs, and how today compares with the usual
  price.
- **Browse:** the auction house's own categories, and a search.
- **Watchlist and alerts:** star the items you follow, and get a notification when a price moves.
- **Details:** point at an item for the game's own tooltip.

## Install

1. Install the **WoW Mobile** addon. Market is an app for its phone and doesn't run without it.
2. Put this folder in `World of Warcraft/_forever_/Interface/AddOns` and name it `WoWMobile_Market`.
3. Restart the game, type `/phone` and open Market.

It starts with made-up sample prices, and says so. For real ones you need the companion.

## Real prices: the companion

An addon can't go online. The companion is a small program for **Windows** and **Mac** (macOS 13 or newer) that gets your auction
house's prices once an hour and writes them where Market can read them. You choose your region, realm type and faction.
In the game, `/reload` brings in newer prices.

Its code and how to build it are in [companion/](companion). The Mac version hasn't been tried on a real Mac yet.

**Prices: data by [Umbral Market](https://umbralmarket.com/forever).** Every player's companion fetches its own, so please don't
share the `WoWMobile_MarketData` folder it makes.

## Working on it

| | |
|---|---|
| `Market.lua` | The app's screens |
| `Live.lua`, `Prices.lua` | Real prices, and the samples |
| `Categories.lua`, `Chart.lua` | The auction house's categories, and the charts |
| `companion/` | The program that brings the prices, in Go |

- `python3 tools/test.py` runs the app in the phone's simulated game. It needs the phone's repository, `wow-mobile`, beside this one.
- `go test ./...` in `companion` checks the companion. `python3 companion/package.py` makes its two downloads.

## License

[GPL-2.0-only](LICENSE)
