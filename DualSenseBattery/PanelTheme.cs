// SPDX-License-Identifier: Apache-2.0
// Based on go-dualsense-battery, copyright 2025 the go-dualsense-battery authors.

using System;
using System.Drawing;
using System.Linq;
using System.Runtime.InteropServices;

namespace DualSenseBattery
{
    /// <summary>The colors of the panel.</summary>
    internal sealed class PanelTheme
    {
        private static readonly PanelTheme s_dark = new PanelTheme
        {
            Background = Color.FromArgb(0x2B, 0x2B, 0x2B),
            Text = Color.White,
            SecondText = Color.FromArgb(0xC8, 0xC8, 0xC8),
            Track = Color.FromArgb(36, Color.White),
            Error = Color.FromArgb(89, 0xE8, 0x26, 0x2B),
            Levels = Parse(0xE8262B, 0xF47B20, 0xFBBC14, 0x43B02A),
            Charging = Parse(0x2E8BFF)[0]
        };

        private static readonly PanelTheme s_light = new PanelTheme
        {
            Background = Color.FromArgb(0xF9, 0xF9, 0xF9),
            Text = Color.FromArgb(0x1A, 0x1A, 0x1A),
            SecondText = Color.FromArgb(0x5C, 0x5C, 0x5C),
            Track = Color.FromArgb(43, Color.Black),
            Error = Color.FromArgb(89, 0xC8, 0x21, 0x25),
            Levels = Parse(0xC82125, 0xD26A1C, 0xC99610, 0x3A9724),
            Charging = Parse(0x2878DB)[0]
        };

        public Color Background { get; private set; }
        public Color Text { get; private set; }
        public Color SecondText { get; private set; }

        /// <summary>The segments of the ring that are off.</summary>
        public Color Track { get; private set; }
        public Color Error { get; private set; }

        /// <summary>Red, orange, yellow, green: see <see cref="BatteryStatus.ColorIndex"/>.</summary>
        public Color[] Levels { get; private set; }
        public Color Charging { get; private set; }

        /// <summary>A contrast theme of Windows is on.</summary>
        public static bool IsHighContrast
        {
            get
            {
                var contrast = new Native.HIGHCONTRAST { cbSize = Marshal.SizeOf(typeof(Native.HIGHCONTRAST)) };
                Native.SystemParametersInfo(Native.SPI_GETHIGHCONTRAST, contrast.cbSize, ref contrast, 0);
                return (contrast.dwFlags & Native.HCF_HIGHCONTRASTON) != 0;
            }
        }

        public static PanelTheme Get(bool isDark, bool isHighContrast) =>
            isHighContrast ? CreateHighContrast() : isDark ? s_dark : s_light;

        // Only colors of the system, none of them translucent.
        private static PanelTheme CreateHighContrast()
        {
            Color highlight = GetSystemColor(Native.COLOR_HIGHLIGHT);
            Color text = GetSystemColor(Native.COLOR_WINDOWTEXT);
            Color gray = GetSystemColor(Native.COLOR_GRAYTEXT);
            return new PanelTheme
            {
                Background = GetSystemColor(Native.COLOR_WINDOW),
                Text = text,
                SecondText = text,
                Track = gray,
                Error = gray,
                Levels = Enumerable.Repeat(highlight, 4).ToArray(),
                Charging = highlight
            };
        }

        private static Color GetSystemColor(int index)
        {
            int color = Native.GetSysColor(index); // 0x00BBGGRR
            return Color.FromArgb(color & 0xFF, color >> 8 & 0xFF, color >> 16 & 0xFF);
        }

        private static Color[] Parse(params int[] colors) =>
            colors.Select(color => Color.FromArgb(255, Color.FromArgb(color))).ToArray();
    }
}
