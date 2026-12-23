# DualSenseBattery

Tray icon showing the battery of a DualSense **or DualSense Edge** over Bluetooth or USB.

- Hover the icon: device name (DualSense Edge or DualSense), then percentage and estimated time left (h:mm), e.g. `70% - 3:20`, or `70% - Charging`.
  The controller only reports 10% steps; right after a step change the app knows
  the edge (69% going down, 60% going up) and moves the number 1% at a time at
  the measured pace, never leaving the real step. Time and percentage use the
  same estimate, remembered between sessions.
- Colours while in use: red 0-9%, orange 10-29%, yellow 30-49%, green 50-100%.
  Blue is only for charging and fully charged.
- Icons follow the taskbar theme (light or dark), switching at once when it changes.
- Windows notification once when the battery reaches 10% while not charging
  (re-armed after charging).
- Left-click the icon: a Windows 11 style panel (acrylic background, slides in
  from behind the taskbar) with a 10-segment ring, the controller name with its
  connection (Bluetooth/USB) and the time left, or the time to full while
  charging. The step in progress blinks. It follows the light/dark theme and
  closes when you click elsewhere or press Esc.
- Acrylic background tinted like the Windows 11 panels. Sharp on every monitor
  (per-monitor DPI), system colours in high contrast, pulse paced by the
  screen refresh.
- Right-click menu like Windows 11: Exit (dark when Windows uses dark mode).
- Checks every 10 s while connected, every 3 s while searching.
- Only one copy runs at a time.

Based on https://github.com/neolit123/go-dualsense-battery (Apache 2.0).
The tray uses plain Win32 calls (no systray library).

## Build (rebuild the exe yourself)
1. Install Go: https://go.dev/dl/ (or in a terminal: `winget install GoLang.Go`).
2. Install a C compiler (needed by the controller library), for example WinLibs:
   `winget install BrechtSanders.WinLibs.POSIX.UCRT`, or w64devkit
   (https://github.com/skeeto/w64devkit, then add its `bin` folder to PATH).
3. Close and reopen the terminal (so PATH is updated), then double-click `build.cmd`.

The first build downloads two Go libraries from the internet (go-hid and
golang.org/x/sys), so it needs a connection. The icon and version info are in
`rsrc_windows_amd64.syso`, already included; `build.cmd` remakes it from
`winres/` only if `windres` is available.

## Start with Windows
`Win+R` → `shell:startup` → put a shortcut to `DualSenseBattery.exe` there.

## Reliability
The program runs as two processes: a small supervisor and the tray app. If the
tray app stops unexpectedly, the supervisor starts it again after 2 seconds
(it gives up after more than 5 restarts in 10 minutes). Crash details are
written to `%LOCALAPPDATA%\DualSenseBattery\log.txt`.
