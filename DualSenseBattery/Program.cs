// SPDX-License-Identifier: Apache-2.0
// Based on go-dualsense-battery, copyright 2025 the go-dualsense-battery authors.

using System;
using System.Threading;

namespace DualSenseBattery
{
    internal static class Program
    {
        [STAThread]
        private static void Main()
        {
            // Only one copy at a time (avoids two icons if started twice).
            using (new Mutex(false, @"Local\DualSenseBatteryTray", out bool isFirst))
            {
                if (!isFirst)
                {
                    return;
                }
                AppDomain.CurrentDomain.UnhandledException += (sender, e) => Log.Write("Fatal error", e.ExceptionObject);

                using (var tray = new Tray(TrayIcons.Current.NotConnected, "Not connected"))
                {
                    var monitor = new BatteryMonitor(tray);
                    tray.SettingsChanged += monitor.CheckTheme;
                    monitor.Start();
                    tray.Run();
                    monitor.Stop();
                }
            }
        }
    }
}
