# WoW Mobile Phone Charger

A small program for Windows and Mac (macOS 13 or newer) that keeps the apps on your WoW Mobile phone charged. An addon can't go online,
so this gets what an app needs and writes it to a file the game loads. So far it serves **Market** with auction prices, and **Logs** with Warcraft Logs.

## Market

**Data by [Umbral Market](https://umbralmarket.com/forever)**, from its free [price API](https://umbralmarket.com/forever/developers).
Its terms, as kept here: one request per auction house an hour, whole houses instead of single items, a User-Agent that names
the tool, a visible credit wherever prices show (in the Market app and on the charger's page), and the data isn't sold or
published again: every charger gets its own, so never ship a `Data.lua`.

- Each hour: one small request, and the house's prices when there are new ones. Once a day: the daily history. Once a week: the
  recipes. For starred items the last week by the hour, once and again after a gap.
- Follows the character played last: the phone writes down its region, ruleset and faction, and the game saves that on logout and
  `/reload`. Or pick the auction house by hand. Each one's prices are kept, so going back to one doesn't ask for them again.
- When asked to wait it waits, also after a restart. When something fails it tries again later and later.
- Writes only the addon folder `WoWMobile_MarketData` (about 6 MB). The game loads it when the Market app is opened.
  It reads the starred items and where you play from the phone's saved settings.

## Logs

**Data by [Warcraft Logs](https://www.warcraftlogs.com)**, from its API, with the player's own free key (a client ID and a client secret).

- Goes online only after the player pressed Allow. The key is tried once, kept on this computer (on Windows with the protection Windows
  uses for its own passwords), sent to Warcraft Logs only, and never shown again, not even on the charger's own page.
- Each hour: the page of the character played last, and of their guild. Once a day: the rankings. Everything else when the phone asks
  for it: **Get it** and **Check** in the Logs app. Of a player's best kills it gets the timelines ahead of time.
- Keeps an eye on the key's points: with half of the hour's used it gets nothing ahead of time, and it stops before they run out.
- Writes `WoWMobile_LogsData` (all of it) and `WoWMobile_LogsNew` (what came in since the last `/reload`).

## The program

- Its page says where things stand: whose prices, when they came and when it looks next, and whether the game has them yet.
- Opening a newer version closes an older one that is still running.
- Its own page (http://127.0.0.1:47616) can only be reached from this computer. Settings are in
  `%AppData%\WoWMobilePhoneCharger`, on a Mac `~/Library/Application Support/WoWMobilePhoneCharger`.

WoW reads newer prices after `/reload`. Items with random suffixes ("of the Bear") are left out.

Both downloads: `python3 package.py` puts them in `dist`. It needs Go and Pillow, and
[rcodesign](https://github.com/indygreg/apple-platform-rs/releases) for the Mac app; with MinGW's `windres` it also renews the icon and version in the Windows program. Neither one is signed by a known publisher,
so Windows and macOS warn the first time; the read-me in each says what to click. CurseForge takes no programs in addon files:
offer these somewhere else, such as GitHub's releases.

Test: `go test ./...`
