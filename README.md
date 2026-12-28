# WoW Mobile: Market

**The auction house as a stocks app. An app for [WoW Mobile](https://github.com/boyaloxer/wow-mobile), in World of Warcraft: Forever.**
See what's rising, follow an item's price over time, and keep a watchlist.

![Top movers, and an item's price over a week](docs/market.jpg)

## What it does

![The app's pages, on sample prices](docs/screens.png)

- **Top movers:** the biggest price rises over a day, a week, a month or since launch. A noise filter hides odd listings and
  things that hardly sell.
- **Charts and history:** price as a line or candles, how many are listed, lows and highs, and how today compares with the usual
  price.
- **Browse:** the auction house's own categories, and a search.
- **Watchlist and alerts:** star the items you follow, and get a notification when a price moves.
- **The right auction house:** it knows your region, ruleset and faction, and tells you when the prices are for another one.
- **Details:** point at an item for the game's own tooltip.

## What you need

| | What it is | Do you need it? |
|---|---|---|
| **[WoW Mobile](https://github.com/boyaloxer/wow-mobile)** | The framework this app runs on | **Yes.** Market doesn't load without it |
| **Market** (this repository) | The app | **Yes** |
| **[Charging Dock (WoW Mobile Companion App)](dock)** | A program for Windows and Mac (macOS 13 or newer) that brings in real prices | **For real prices, yes.** Without it you only see made-up samples |

## Install

1. Install [WoW Mobile](https://github.com/boyaloxer/wow-mobile).
2. Put this folder in `World of Warcraft/_forever_/Interface/AddOns`, next to `WoWMobile`, and name it `WoWMobile_Market`. The game
   only finds it under exactly that name, so a folder called `wow-mobile-market-main` has to be renamed.
3. Get the Charging Dock (WoW Mobile Companion App) and open it. It follows the character you play: after you log out once, it knows which auction house is yours.
   You can also pick it by hand on the page that comes up.
4. Restart the game, type `/phone` and open Market.

## The Charging Dock (WoW Mobile Companion App)

An addon can't go online, so the dock does it: once an hour it gets your auction house's prices and writes them where Market can
read them. Leave it running while you play. In the game, `/reload` brings in newer prices.

Its code and how to build it are in [dock/](dock). The Mac version hasn't been tried on a real Mac yet.

**Prices: data by [Umbral Market](https://umbralmarket.com/forever).** Every player's dock fetches its own, so please don't
share the `WoWMobile_MarketData` folder it makes.

## Working on it

| | |
|---|---|
| `Market.lua` | The app's screens |
| `Live.lua`, `Prices.lua` | Real prices, and the samples |
| `Categories.lua`, `Chart.lua` | The auction house's categories, and the charts |
| `dock/` | The program that brings the prices, in Go |

- `python3 tools/test.py` runs the app in the phone's simulated game. It needs the phone's repository, [wow-mobile](https://github.com/boyaloxer/wow-mobile), beside this one.
- `go test ./...` in `dock` checks the dock. `python3 dock/package.py` makes its two downloads.

## License

[GPL-2.0-only](LICENSE)
