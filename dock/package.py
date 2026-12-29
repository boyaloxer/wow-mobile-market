# Copyright (C) 2026 boyaloxer
# SPDX-License-Identifier: GPL-2.0-only
"""Makes the two downloads. python3 package.py [folder]   (needs go and pillow; rcodesign, if there, signs the Mac app ad hoc)"""
import io, os, re, shutil, struct, subprocess, sys, tempfile, zipfile
from PIL import Image
HERE = os.path.dirname(os.path.abspath(__file__)); OUT = os.path.abspath(sys.argv[1] if len(sys.argv) > 1 else "dist")
NAME = "Charging Dock (WoW Mobile Companion App)"; VERSION = re.search(r'version = "(.+?)"', open(os.path.join(HERE, "main.go")).read())[1]
ABOUT = """Charging Dock %s (WoW Mobile Companion App)

Keeps the apps on your WoW Mobile phone charged with what an addon can't get by itself: prices for the Market app, and
Warcraft Logs for the Logs app. You need the WoW Mobile addon, and the apps you want from these two.

%s
Its window opens. Check in the settings that it has the right AddOns folder.
Market: play once and log out. The dock sees which auction house is yours and gets its prices.
Logs: press Allow, then Add API key. It is a V2 client of your free Warcraft Logs account and has two parts. To get one:
   - Open https://forever.warcraftlogs.com/api/clients and press Create Client. Any name, http://localhost as the redirect
     URL, and "Public Client" left unchecked.
   - Copy the client secret right away: it is only shown this once. Lost it? Create a new client.
   - Copy the client ID, the long code with dashes. The "V1" key in your profile is an older kind and doesn't work here.
Start WoW again. From then on, /reload in the game brings in what is new.

Custom Art: add pictures for behind your phone's screen, or a frame around it. Restart WoW to see new ones.

You can close the window: the dock keeps running. Open it again to get the window back. "Quit" is in the settings.

Prices by Umbral Market, https://umbralmarket.com/forever
Logs by Warcraft Logs, https://www.warcraftlogs.com

Copyright (C) 2026 boyaloxer. Free software under the GPL-2.0-only: see License.txt.
Source: https://github.com/boyaloxer/wow-mobile-market
"""
WIN = """1. Put "Charging Dock (WoW Mobile Companion App).exe" anywhere you like and open it.
2. The first time, Windows may say "Windows protected your PC", because the program isn't signed.
   Click "More info", then "Run anyway".
"""
MAC = """Needs macOS 13 or newer.

1. Drag "Charging Dock (WoW Mobile Companion App)" to your Applications folder and open it.
2. The first time, your Mac will stop it, because the app isn't signed with Apple. Close that message, open
   System Settings > Privacy & Security, scroll down and click "Open Anyway" next to the dock's name.
"""
LICENSE = open(next(p for p in (os.path.join(HERE, "LICENSE"), os.path.join(HERE, "..", "LICENSE")) if os.path.exists(p))).read()
def build(system, arch, to, flags=""):
    subprocess.run(["go", "build", "-trimpath", "-ldflags", "-s -w " + flags, "-o", to, "."], cwd=HERE, check=True, env={**os.environ, "GOOS": system, "GOARCH": arch, "CGO_ENABLED": "0"}); return open(to, "rb").read()
def resource(): # the icon and name Windows shows for the program; go build picks the .syso up by itself
    if not shutil.which("x86_64-w64-mingw32-windres"): return print("no windres: keeping icon_windows_amd64.syso as it is")
    with tempfile.TemporaryDirectory() as t:
        Image.open(os.path.join(HERE, "icon.png")).save(t + "/icon.ico", sizes=[(n, n) for n in (16, 24, 32, 48, 64, 128, 256)])
        v = VERSION.replace(".", ",") + ",0,0"
        open(t + "/r.rc", "w").write(f'''1 ICON "{t}/icon.ico"
1 VERSIONINFO
FILEVERSION {v}
PRODUCTVERSION {v}
BEGIN
BLOCK "StringFileInfo" BEGIN BLOCK "040904B0" BEGIN
VALUE "FileDescription", "{NAME}"
VALUE "ProductName", "{NAME}"
VALUE "FileVersion", "{VERSION}"
VALUE "LegalCopyright", "Copyright (C) 2026 boyaloxer, GPL-2.0-only"
END END
BLOCK "VarFileInfo" BEGIN VALUE "Translation", 0x409, 1200 END
END
''')
        subprocess.run(["x86_64-w64-mingw32-windres", "--preprocessor=gcc", "--preprocessor-arg=-E", "--preprocessor-arg=-xc", "--preprocessor-arg=-DRC_INVOKED", t + "/r.rc", "-O", "coff", "-o", os.path.join(HERE, "icon_windows_amd64.syso")], check=True)
def fat(*slices): # one Mac program for both kinds of Mac
    head, body, at = struct.pack(">II", 0xCAFEBABE, len(slices)), b"", 1 << 14
    for cpu, sub, b in slices:
        head += struct.pack(">5I", cpu, sub, at, len(b), 14); pad = -len(b) % (1 << 14); body += b + bytes(pad); at += len(b) + pad
    return head + bytes((1 << 14) - len(head)) + body
def pack(file, items):
    with zipfile.ZipFile(os.path.join(OUT, file), "w", zipfile.ZIP_DEFLATED) as z:
        for name, data, mode in items:
            i = zipfile.ZipInfo(name, (2026, 1, 1, 0, 0, 0)); i.create_system = 3; i.external_attr = (0o100000 | mode) << 16; i.compress_type = zipfile.ZIP_DEFLATED; z.writestr(i, data)
    print(file, os.path.getsize(os.path.join(OUT, file)) // 1024, "KB")

resource()
os.makedirs(OUT, exist_ok=True)
with tempfile.TemporaryDirectory() as t:
    exe = build("windows", "amd64", t + "/w.exe", "-H windowsgui")
    pack(f"Charging-Dock-{VERSION}-Windows.zip", [(NAME + ".exe", exe, 0o755), ("Read me.txt", (ABOUT % (VERSION, WIN)).replace("\n", "\r\n"), 0o644), ("License.txt", LICENSE.replace("\n", "\r\n"), 0o644)])
    app = f"{t}/{NAME}.app"; os.makedirs(app + "/Contents/MacOS"); os.makedirs(app + "/Contents/Resources")
    main = app + "/Contents/MacOS/dock"
    open(main, "wb").write(fat((0x01000007, 3, build("darwin", "amd64", t + "/x")), (0x0100000C, 0, build("darwin", "arm64", t + "/a")))); os.chmod(main, 0o755)
    b = io.BytesIO(); Image.open(os.path.join(HERE, "icon.png")).convert("RGBA").resize((512, 512), Image.LANCZOS).save(b, "ICNS"); open(app + "/Contents/Resources/icon.icns", "wb").write(b.getvalue())
    keys = {"CFBundleName": NAME, "CFBundleDisplayName": NAME, "CFBundleIdentifier": "io.github.boyaloxer.wowmobile.charger", "CFBundleExecutable": "dock", "CFBundleIconFile": "icon", "CFBundlePackageType": "APPL",
            "CFBundleShortVersionString": VERSION, "CFBundleVersion": VERSION, "LSMinimumSystemVersion": "13.0", "NSHumanReadableCopyright": "Copyright (C) 2026 boyaloxer, GPL-2.0-only"}
    open(app + "/Contents/Info.plist", "w").write('<?xml version="1.0" encoding="UTF-8"?>\n<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">\n<plist version="1.0"><dict>\n'
        + "".join(f"<key>{k}</key><string>{v}</string>\n" for k, v in keys.items()) + "<key>LSUIElement</key><true/>\n</dict></plist>\n")
    if shutil.which("rcodesign"): subprocess.run(["rcodesign", "sign", app], check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    else: print("no rcodesign: the Mac app is not signed at all, and newer Macs may call it damaged")
    files = [os.path.join(d, f) for d, _, fs in os.walk(app) for f in fs]
    pack(f"Charging-Dock-{VERSION}-Mac.zip", [(os.path.relpath(f, t), open(f, "rb").read(), 0o755 if f == main else 0o644) for f in sorted(files)] + [("Read me.txt", ABOUT % (VERSION, MAC), 0o644), ("License.txt", LICENSE, 0o644)])
import hashlib
names = sorted(n for n in os.listdir(OUT) if n.endswith(f"-{VERSION}-Windows.zip") or n.endswith(f"-{VERSION}-Mac.zip"))
open(os.path.join(OUT, "checksums.txt"), "w", newline="\n").write("".join(f"{hashlib.sha256(open(os.path.join(OUT, n), 'rb').read()).hexdigest()}  {n}\n" for n in names))
print("checksums.txt")
