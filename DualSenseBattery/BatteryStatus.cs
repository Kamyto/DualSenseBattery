// SPDX-License-Identifier: Apache-2.0
// Based on go-dualsense-battery, copyright 2025 the go-dualsense-battery authors.

using System;

namespace DualSenseBattery
{
    internal enum StatusKind
    {
        Disconnected,
        Discharging,
        Charging,
        Full,
        Error
    }

    /// <summary>What the tray icon and the panel show.</summary>
    internal sealed class BatteryStatus
    {
        public StatusKind Kind { get; set; }
        public string Name { get; set; }
        public int Percent { get; set; }
        public bool IsBluetooth { get; set; }

        /// <summary>Time left, or to full while charging. Null while still measuring.</summary>
        public TimeSpan? Remaining { get; set; }

        /// <summary>The colour while in use: red 0-9%, orange 10-29%, yellow 30-49%, green 50-100%.</summary>
        public int ColorIndex => Percent < 10 ? 0 : Percent < 30 ? 1 : Percent < 50 ? 2 : 3;

        public string Tooltip
        {
            get
            {
                switch (Kind)
                {
                    case StatusKind.Disconnected: return "Not connected";
                    case StatusKind.Discharging: return $"{Name}\n{Percent}% - {(Remaining is TimeSpan left ? Format(left) : "--:--")}";
                    case StatusKind.Charging: return $"{Name}\n{Percent}% - Charging";
                    case StatusKind.Full: return $"{Name}\n{Percent}%";
                    default: return $"{Name}\nCharging error";
                }
            }
        }

        /// <summary>A compact h:mm, rounded to 5 minutes: "3:20", "0:45", "&lt;0:05".</summary>
        public static string Format(TimeSpan time)
        {
            if (time < TimeSpan.FromMinutes(5))
            {
                return "<0:05";
            }
            int minutes = (int)((time.TotalSeconds + 150) / 300) * 5;
            return $"{minutes / 60}:{minutes % 60:00}";
        }
    }
}
