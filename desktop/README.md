# PrintFins desktop (Windows)

A small launcher that runs the Support Fins web app as a local program. The
whole `web/` folder is embedded in one `PrintFins.exe`: no install, no Python,
and it works offline.

This is an unofficial addition in a fork of
[gittrahan/support-fins](https://github.com/gittrahan/support-fins) (MIT).
The app itself is unchanged.

## Build

Install [Go](https://go.dev/dl/), then run `build.bat`. To update, sync the
fork with upstream and run it again.

## How it works

- Serves the app at `127.0.0.1:47831`, reachable from this computer only. If that
  port is taken it tries the next nine; saved settings belong to the port.
- Opens a window in Chrome, Edge or Brave (else the default browser), with its
  own profile in `%LocalAppData%\PrintFins`.
- Quits about 15 seconds after the last window closes.

Going online is only needed for the Plugins menu and outside links.
