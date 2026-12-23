@echo off
rem Rebuilds DualSenseBattery.exe. Needs Go (https://go.dev/dl/) and a MinGW gcc in PATH (see README).
cd /d "%~dp0"
where go >nul 2>&1 || (echo Go not found: install it from https://go.dev/dl/ and reopen this window. & pause & exit /b 1)
where gcc >nul 2>&1 || (echo gcc not found: install WinLibs or w64devkit, see README, and reopen this window. & pause & exit /b 1)
set CGO_ENABLED=1
set GOOS=windows
set GOARCH=amd64
taskkill /im DualSenseBattery.exe >nul 2>&1
where windres >nul 2>&1 && (
  pushd winres
  windres app.rc -O coff -o ..\rsrc_windows_amd64.syso
  popd
)
go build -ldflags "-s -w -H=windowsgui" -o DualSenseBattery.exe .
if errorlevel 1 (echo Build failed. & pause & exit /b 1)
echo Done: DualSenseBattery.exe
pause
