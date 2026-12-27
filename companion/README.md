# WoW Mobile companion

A small Windows program that keeps the prices in the phone's **Market** app up to date. An addon can't go online, so this
gets the prices and writes them to a file the game loads.

**Data by [Umbral Market](https://umbralmarket.com/forever)**, from its free [price API](https://umbralmarket.com/forever/developers).
Its terms, as kept here: one request per auction house an hour, whole houses instead of single items, a User-Agent that names
the tool, a visible credit wherever prices show (in the Market app and on the companion's page), and the data isn't sold or
published again: every companion gets its own, so never ship a `Data.lua`.

- Each hour: one small request, and the house's prices when there are new ones. Once a day: the daily history. Once a week: the
  recipes. For starred items the last week by the hour, once and again after a gap.
- When asked to wait it waits, also after a restart. When something fails it tries again later and later.
- Writes only the addon folder `WoWMobile_MarketData` (about 6 MB). The game loads it when the Market app is opened.
  It reads the starred items from the phone's saved settings.
- Its own page (http://127.0.0.1:47616) can only be reached from this computer. Settings are in `%AppData%\WoWMobileCompanion`.

WoW reads newer prices after `/reload`. Items with random suffixes ("of the Bear") are left out.

Build: `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui" -o "WoW Mobile Companion.exe" .`
Test: `go test ./...`
