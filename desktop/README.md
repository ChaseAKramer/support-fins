# PrintFins desktop (Windows)

**[Download PrintFins.exe](https://github.com/ChaseAKramer/support-fins/releases/latest/download/PrintFins.exe)**
(64-bit Windows, about 14 MB)

Runs the Support Fins web app as a local program: one file, no install, works offline.
It isn't code-signed, so Windows SmartScreen may ask first: More info > Run anyway.

This is an unofficial addition in a fork of
[gittrahan/support-fins](https://github.com/gittrahan/support-fins) (MIT).

## Updates

At each start it checks the original project's `live` branch, the version printfins.com
runs. If that is newer, it downloads in the background and is used the next time you
open the program. Without internet, it runs the version it has.

Downloaded versions are kept in `%LocalAppData%\PrintFins\versions`. Delete that folder
to go back to the built-in one. The launcher itself does not update: for a new
launcher, download the .exe again.

## Speedup

`fill-speedup.patch` changes how `web/fins/fill.js` groups and sorts overhang points. An
upright auger (59,364 triangles, many stacked flights) went from 200 s to 17 s in Auto
on one test machine, with bit-identical fins. The patch is applied as the file is served,
to downloaded versions too. If upstream changes that code so that it no longer fits,
upstream's own file is used unchanged.

## Build

Install [Go](https://go.dev/dl/) and run `build.bat`. It packs this fork's `web/` folder.
`main` can be ahead of the released version; the download above packs `live`.

## How it works

- Serves the app at `127.0.0.1:47831`, reachable from this computer only. If that
  port is taken it tries the next nine; saved settings belong to the port.
- Opens a window in Chrome, Edge or Brave (else the default browser), with its
  own profile in `%LocalAppData%\PrintFins`.
- Quits about 15 seconds after the last window closes.
