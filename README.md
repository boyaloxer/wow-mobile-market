# WoW Mobile: Market

The auction house as a stocks app: see what's rising, follow an item's price, keep a watchlist. An app for
[WoW Mobile](https://github.com/boyaloxer/wow-mobile), in World of Warcraft: Forever.

![Top movers, an item's price and the watchlist](docs/market.jpg)

- **Top movers.** The biggest rises over a day, a week, a month or since launch. A filter hides odd listings and things that hardly sell.
- **Price history.** As a line or candles, with lows, highs, how many are listed and the usual price.
- **Browse and search.** The auction house's own categories.
- **Watchlist and alerts.** Star an item, and hear about it when its price moves.
- **Your auction house.** It knows your region, ruleset and faction.

## Install

1. Install [WoW Mobile](https://github.com/boyaloxer/wow-mobile).
2. Press **Code**, then **Download ZIP**. Put the folder from it in `World of Warcraft/_forever_/Interface/AddOns` and rename it to `WoWMobile_Market`.
3. Restart the game, type `/phone` and open Market.

You'll see made-up sample prices until the Charging Dock brings the real ones.

## Real prices

An addon can't go online, so a small program does it: the **[Charging Dock (WoW Mobile Companion App)](dock)**, for Windows and Mac. Once an hour it gets the
prices of your auction house. Leave it open while you play, and type `/reload` in the game to see newer ones.

**It has no download yet.** Until its first release you have to [build it yourself](dock#building-it).

Prices: data by [Umbral Market](https://umbralmarket.com/forever). Every dock gets its own, so please don't share the `WoWMobile_MarketData` folder it makes.

## For developers

`python3 tools/test.py` runs the app in a simulated game. It needs [wow-mobile](https://github.com/boyaloxer/wow-mobile) in the folder beside this one.

[GPL-2.0-only](LICENSE)
