# Charging Dock (WoW Mobile Companion App)

A small program for Windows and Mac (macOS 13 or newer) that keeps the apps on your WoW Mobile phone charged. An addon can't go online,
so this gets what an app needs and writes it to a file the game loads. So far it serves **Market** with auction prices, and **Logs** with Warcraft Logs.

## Getting your Warcraft Logs key

A Warcraft Logs account is free, and so is the key. It is a **V2 client**, which has two parts: a client ID and a client secret.

1. Sign in and open **[forever.warcraftlogs.com/api/clients](https://forever.warcraftlogs.com/api/clients)**.
2. Press **Create Client**. Any name works. The redirect URL can be `http://localhost`. Leave "Public Client" unchecked.
3. Copy the **client secret** right away. **It is only shown this once.**
4. Copy the **client ID**, the long code with dashes. It stays visible on that page.
5. In the Charging Dock open **Logs**, press **Allow**, then **Add API key**, and paste both.

Good to know:

- Already have a client, but not its secret? The site can't show it again. Create a new client.
- The "V1 client name" and "V1 client key" in your profile are an older kind of key. They don't work here.
- The client's name isn't its ID.
- The key is yours alone. Don't post it or send it to anybody. The dock keeps it on your computer.

## Market

**Data by [Umbral Market](https://umbralmarket.com/forever)**, from its free [price API](https://umbralmarket.com/forever/developers).
Its terms, as kept here: one request per auction house an hour, whole houses instead of single items, a User-Agent that names
the tool, a visible credit wherever prices show (in the Market app and on the dock's page), and the data isn't sold or
published again: every dock gets its own, so never ship a `Data.lua`.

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
  uses for its own passwords), sent to Warcraft Logs only, and never shown again, not even on the dock's own page.
- Each hour: the page of the character played last, and of their guild. The guild's rankings are the best parses of its members in its own newest logs. Once a day: the rankings. Everything else when the phone asks
  for it: **Get it** and **Check** in the Logs app. Of a player's best kills it gets the timelines ahead of time.
- Keeps an eye on the key's points: with half of the hour's used it gets nothing ahead of time, and it stops before they run out.
- Writes `WoWMobile_LogsData` (all of it) and `WoWMobile_LogsNew` (what came in since the last `/reload`).

## The program

- Keeps a log of what it does, for each app: what the game asked for, what it got, how long that took, what it wrote and what went wrong.
  It is in the app's `#log` channel, with a button to copy it, and in `dock.log` beside the settings. Never the API key. Send it along when
  something doesn't work.
- Its page says where things stand: whose prices, when they came and when it looks next, and whether the game has them yet.
- Opening a newer version closes an older one that is still running.
- Its own page (http://127.0.0.1:47616) can only be reached from this computer. Settings are in
  `%AppData%\WoWMobileChargingDock`, on a Mac `~/Library/Application Support/WoWMobileChargingDock`.

WoW reads newer prices after `/reload`. Items with random suffixes ("of the Bear") are left out.

Both downloads: `python3 package.py` puts them in `dist`. It needs Go and Pillow, and
[rcodesign](https://github.com/indygreg/apple-platform-rs/releases) for the Mac app; with MinGW's `windres` it also renews the icon and version in the Windows program. Neither one is signed by a known publisher,
so Windows and macOS warn the first time; the read-me in each says what to click. CurseForge takes no programs in addon files:
offer these somewhere else, such as GitHub's releases.

Test: `go test ./...`

## Custom Art

Pictures are added on the **Custom Art** page: backgrounds, and frames for the phone. A frame's screen is the largest see-through hole in it; without one
the player draws the place. The originals stay in `art` beside the settings. The game gets TGA files and a list in `WoWMobile_ArtData`, which the
[Custom Art](https://github.com/boyaloxer/wow-mobile-custom-art) app reads. Nothing here goes online.

Fonts (`.ttf`) are measured against Inter, the font the phone is laid out for (`fonts.go`): how large they may be drawn, and where their lines lie.

## Releases and updates

Once a day the dock asks GitHub for the newest release of `wow-mobile-charging-dock` and offers it (`update.go`). On Windows one click puts it in place;
on a Mac it opens the download. To release: `python3 package.py`, then make a release with the tag `v` and the version, such as `v0.19`, and upload all
three files: the two downloads and `checksums.txt`. Without `checksums.txt` nobody is offered the update.
