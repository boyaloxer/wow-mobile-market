# Charging Dock (WoW Mobile Companion App)

A small program for Windows and Mac (macOS 13 or newer) that keeps the apps on your [WoW Mobile](https://github.com/boyaloxer/wow-mobile) phone charged.
An addon can't go online or open your own files, so this does it and writes what an app needs into your AddOns folder.

| App | What it brings |
|---|---|
| **[Market](https://github.com/boyaloxer/wow-mobile-market)** | Your auction house's prices, once an hour. Data by [Umbral Market](https://umbralmarket.com/forever) |
| **[Logs](https://github.com/boyaloxer/wow-mobile-logs#your-warcraft-logs-key)** | Rankings, players, guilds and fights, with your own free key. Data by [Warcraft Logs](https://www.warcraftlogs.com) |
| **[Custom Art](https://github.com/boyaloxer/wow-mobile-custom-art#adding-your-own)** | Your own pictures and fonts, turned into what the game can show, with glass in the colors of each picture. Nothing goes online |

Leave it open while you play. The game sees new data after `/reload`, and new pictures after a restart.

**There is no download yet.** Until the first release you have to [build it](#building-it). The Mac version hasn't been tried on a real Mac.

## Good to know

- **Your key is yours.** It stays on this computer, goes to Warcraft Logs only, and is never shown again. On Windows it has the protection Windows uses for
  its own passwords.
- **Only you can open its page.** `http://127.0.0.1:47616` can't be reached from another computer.
- **It writes only its own folders** in AddOns, all starting with `WoWMobile_`, and reads what your phone saved: starred items, what Logs asked for and
  where you play.
- **Something isn't working?** Each app has a `#log` page that says what happened, with a button to copy it. Your key is never in it.
- Its settings are in `%AppData%\WoWMobileChargingDock`, on a Mac in `~/Library/Application Support/WoWMobileChargingDock`.

## Building it

You need [Go](https://go.dev/dl/). In this folder, `go build` makes the program for the computer you are on, and `go test ./...` checks it.

<details>
<summary><b>For maintainers: releases and rules</b></summary>

**A release.** `python3 package.py` puts both downloads in `dist`. It needs Go, Pillow, and [rcodesign](https://github.com/indygreg/apple-platform-rs/releases)
for the Mac app; with MinGW's `windres` it also renews the icon and version of the Windows program. Then make a release in `wow-mobile-charging-dock` with the
tag `v` and the version, such as `v0.19`, and upload all three files: both downloads and `checksums.txt`. Without `checksums.txt` nobody is offered the
update. Neither program is signed by a known publisher, so Windows and macOS warn the first time.

**Umbral Market's terms.** One request per auction house an hour, whole houses and not single items, a User-Agent that names the tool, a credit wherever
prices show, and the data isn't sold or published again: never ship a `Data.lua`.

**Warcraft Logs.** Nothing before the player pressed Allow. With half of the hour's points used it gets nothing ahead of time, and it stops before they run out.

</details>
