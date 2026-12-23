<p align="center">
  <img src="docs/icon.png" width="128" height="128" alt="DualSenseBattery icon">
</p>

<h1 align="center">DualSenseBattery</h1>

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
Version 2.0.0 is a full rewrite in C#. It calls Windows directly, without WPF or
Windows Forms, to stay light.

## Requirements
Windows 10 or 11. There is nothing to install: the .NET Framework it uses is part of Windows.

## Tray icons

| State | Dark taskbar | Light taskbar |
|---|---|---|
| 50-100% | <img src="docs/tray-green-dark.png" width="48" height="48" alt="Green, dark taskbar"> | <img src="docs/tray-green-light.png" width="48" height="48" alt="Green, light taskbar"> |
| 30-49% | <img src="docs/tray-yellow-dark.png" width="48" height="48" alt="Yellow, dark taskbar"> | <img src="docs/tray-yellow-light.png" width="48" height="48" alt="Yellow, light taskbar"> |
| 10-29% | <img src="docs/tray-orange-dark.png" width="48" height="48" alt="Orange, dark taskbar"> | <img src="docs/tray-orange-light.png" width="48" height="48" alt="Orange, light taskbar"> |
| 0-9% | <img src="docs/tray-red-dark.png" width="48" height="48" alt="Red, dark taskbar"> | <img src="docs/tray-red-light.png" width="48" height="48" alt="Red, light taskbar"> |
| Charging, from low to full | <img src="docs/tray-charging-dark.png" width="208" height="48" alt="Charging levels, dark taskbar"> | <img src="docs/tray-charging-light.png" width="208" height="48" alt="Charging levels, light taskbar"> |
| Not connected | <img src="docs/tray-not-connected-dark.png" width="48" height="48" alt="Not connected, dark taskbar"> | <img src="docs/tray-not-connected-light.png" width="48" height="48" alt="Not connected, light taskbar"> |
| Error | <img src="docs/tray-error-dark.png" width="48" height="48" alt="Error, dark taskbar"> | <img src="docs/tray-error-light.png" width="48" height="48" alt="Error, light taskbar"> |

## Build (rebuild the exe yourself)
1. Install the .NET SDK 8 or later: https://dotnet.microsoft.com/download
   (or in a terminal: `winget install Microsoft.DotNet.SDK.8`).
2. Double-click `build.cmd`.

The first build needs an internet connection, to download the .NET Framework
reference assemblies from NuGet.

## Start with Windows
`Win+R` → `shell:startup` → put a shortcut to `DualSenseBattery.exe` there.

## Settings and log
- The last controller and the measured times are kept in the registry, under
  `HKEY_CURRENT_USER\Software\DualSenseBattery`.
- Unexpected errors are written to `%LOCALAPPDATA%\DualSenseBattery\log.txt`,
  and the app keeps running.
