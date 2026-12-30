# WoW Mobile: Market

The auction house as a stocks app: see what's rising, follow an item's price, keep a watchlist. An app for
[WoW Mobile](https://github.com/boyaloxer/wow-mobile), in World of Warcraft: Forever.

![Market: top movers, and the price of one item](docs/market.jpg)

- **Top movers.** The biggest rises over a day, a week, a month or since launch. A filter hides odd listings and things that hardly sell.
- **Price history.** As a line or candles, with lows, highs, how many are listed and the usual price.
- **Browse and search.** The auction house's own categories.
- **Watchlist and alerts.** Star an item, and hear about it when its price moves.
- **Your auction house.** It knows your region, ruleset and faction.

## Install

1. Install [WoW Mobile](https://github.com/boyaloxer/wow-mobile).
2. Press **Code**, then **Download ZIP**. Put the folder from it in `World of Warcraft/_forever_/Interface/AddOns` and rename it to `WoWMobile_Market`.
3. Restart the game, type `/phone` and open Market.

Until the Charging Dock has brought your prices, Market shows the steps to get them. You can also try it with made-up sample prices.

## Real prices

An addon can't go online, so a small program does it: the **[Charging Dock (WoW Mobile Companion App)](https://github.com/boyaloxer/wow-mobile-charging-dock)**, for Windows and Mac. Once an hour it gets the
prices of your auction house.

1. Open the Charging Dock.
2. Log out to the character screen once, so it knows which auction house is yours.
3. When the dock says that your prices are ready, quit WoW and start it again. The game only finds them when it starts.

After that, leave the dock open while you play, and type `/reload` in the game to see newer prices.

**[Download the Charging Dock](https://github.com/boyaloxer/wow-mobile-charging-dock/releases/latest)** (Windows and Mac). On a Mac, allow it under System Settings > Privacy & Security the first time.

Prices: data by [Umbral Market](https://umbralmarket.com/forever). Every dock gets its own, so please don't share the `WoWMobile_MarketData` folder it makes.

## For developers

`python3 tools/test.py` runs the app in a simulated game. It needs [wow-mobile](https://github.com/boyaloxer/wow-mobile) in the folder beside this one.

## License

Copyright (C) 2026 boyaloxer. Free software under the [GPL-2.0-only](LICENSE).

Forks are welcome. The license asks you to keep the copyright notices, say what you changed, and share your version's source under the same license.
Please also link back here and give your version a name and an icon of its own, so nobody mistakes it for this one.

Not affiliated with Umbral Market or Blizzard Entertainment.
