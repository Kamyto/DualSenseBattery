// SPDX-License-Identifier: Apache-2.0
// Based on go-dualsense-battery, copyright 2025 the go-dualsense-battery authors.

using System;
using System.IO;
using System.Linq;

namespace DualSenseBattery
{
    /// <summary>The icons for a dark or a light taskbar.</summary>
    internal sealed class TrayIcons
    {
        private static readonly Lazy<TrayIcons> s_dark = new Lazy<TrayIcons>(() => new TrayIcons("dark"));
        private static readonly Lazy<TrayIcons> s_light = new Lazy<TrayIcons>(() => new TrayIcons("light"));

        private readonly IntPtr _error;
        private readonly IntPtr[] _inUse;    // red, orange, yellow, green
        private readonly IntPtr[] _charging; // from empty to full

        private TrayIcons(string theme)
        {
            int small = GetSize(Native.SM_CXSMICON, 16);
            NotConnected = Load(theme, "not_connected", small);
            _error = Load(theme, "alert", small);
            _inUse = Enumerable.Range(0, 4).Select(i => Load(theme, $"not_charging_{i}", small)).ToArray();
            _charging = Enumerable.Range(0, 5).Select(i => Load(theme, $"charging_{i}", small)).ToArray();
            LargeLow = Load(theme, "not_charging_0", GetSize(Native.SM_CXICON, 32));
        }

        /// <summary>The set for the current theme of the taskbar.</summary>
        public static TrayIcons Current => (Settings.IsTaskbarDark ? s_dark : s_light).Value;

        public IntPtr NotConnected { get; }

        /// <summary>For the low battery notification.</summary>
        public IntPtr LargeLow { get; }

        public IntPtr Choose(BatteryStatus status)
        {
            switch (status.Kind)
            {
                case StatusKind.Disconnected: return NotConnected;
                case StatusKind.Discharging:
                case StatusKind.Full: return _inUse[status.ColorIndex]; // blue is only for charging
                case StatusKind.Charging: return _charging[status.Percent / 10 * 10 * _charging.Length / 101];
                default: return _error;
            }
        }

        private static int GetSize(int metric, int usual)
        {
            int size = Native.GetSystemMetrics(metric);
            return size != 0 ? size : usual;
        }

        private static IntPtr Load(string theme, string name, int size)
        {
            using (Stream stream = typeof(TrayIcons).Assembly.GetManifestResourceStream($"{theme}/{name}"))
            using (var reader = new BinaryReader(stream))
            {
                byte[] image = ReadBestImage(reader, size);
                return Native.CreateIconFromResourceEx(image, image.Length, true, 0x00030000, size, size, 0);
            }
        }

        /// <summary>Picks the picture that best matches the size: exact, else the next larger one, else the largest.</summary>
        private static byte[] ReadBestImage(BinaryReader reader, int size)
        {
            reader.ReadInt32(); // reserved, type
            var images = Enumerable.Range(0, reader.ReadUInt16()).Select(i =>
            {
                int width = reader.ReadByte();
                reader.ReadBytes(7); // height, colors, planes, bits
                return new { Width = width != 0 ? width : 256, Length = reader.ReadInt32(), Offset = reader.ReadInt32() };
            }).OrderBy(image => image.Width).ToList();

            var best = images.FirstOrDefault(image => image.Width >= size) ?? images.Last();
            reader.BaseStream.Position = best.Offset;
            return reader.ReadBytes(best.Length);
        }
    }
}
