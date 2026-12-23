@echo off
rem Rebuilds DualSenseBattery.exe. Needs the .NET SDK 8 or later (https://dotnet.microsoft.com/download).
cd /d "%~dp0"
where dotnet >nul 2>&1 || (echo .NET SDK not found: install it from https://dotnet.microsoft.com/download and reopen this window. & pause & exit /b 1)
taskkill /im DualSenseBattery.exe /f >nul 2>&1
dotnet build DualSenseBattery\DualSenseBattery.csproj -c Release
if errorlevel 1 (echo Build failed. & pause & exit /b 1)
copy /y DualSenseBattery\bin\Release\DualSenseBattery.exe . >nul
echo Done: DualSenseBattery.exe
pause
