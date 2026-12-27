# WoW Mobile companion

A small Windows program that keeps the prices in the phone's **Market** app up to date. An addon can't go online, so this
reads the prices and writes them to a file the game loads.

- Reads ordinary pages on [wowauctions.net](https://www.wowauctions.net), 12 an hour by default (1 to 30), spread out evenly.
  The first time it reads about 20 pages in a few minutes, so there is something to see.
- Reads the main list every hour, starred items first, each profession once a day, then whichever item was read longest ago.
- Says who it is (User-Agent), follows robots.txt, never asks `api.wowauctions.net` (its robots.txt keeps programs out), and
  stops for at least 6 hours when the site turns it away. After three times only you can start it again.
- Writes only the addon folder `WoWMobile_MarketData`. It reads the starred items from the phone's saved settings.
- Its own page (http://127.0.0.1:47616) can only be reached from this computer. Settings are in `%AppData%\WoWMobileCompanion`.

WoW reads new prices at login or on `/reload`.

Build: `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui" -o "WoW Mobile Companion.exe" .`
Test: `go test ./...`
