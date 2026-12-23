// SPDX-License-Identifier: Apache-2.0
// Based on go-dualsense-battery, copyright 2025 the go-dualsense-battery authors.

using System;
using System.Runtime.InteropServices;

namespace DualSenseBattery
{
    /// <summary>Where the panel goes: next to the tray icon, on its monitor, at the scale of that monitor.</summary>
    internal sealed class PanelPlace
    {
        public float Scale { get; private set; }
        public int Width { get; private set; }
        public int Height { get; private set; }
        public Native.POINT Open { get; private set; }

        /// <summary>Just past the edge of the screen, on the side of the taskbar.</summary>
        public Native.POINT Hidden { get; private set; }

        public static PanelPlace Find(IntPtr iconWindow, int iconId, int margin)
        {
            Native.POINT icon = FindIcon(iconWindow, iconId);
            IntPtr monitor = Native.MonitorFromPoint(icon, Native.MONITOR_DEFAULTTONEAREST);
            var info = new Native.MONITORINFO { cbSize = Marshal.SizeOf(typeof(Native.MONITORINFO)) };
            Native.GetMonitorInfo(monitor, ref info);
            return Calculate(icon, info.rcMonitor, info.rcWork, GetScale(monitor), margin);
        }

        /// <param name="work">The monitor without the taskbar.</param>
        internal static PanelPlace Calculate(Native.POINT icon, Native.RECT screen, Native.RECT work, float scale, int margin)
        {
            int width = (int)(PanelPainter.Width * scale + 0.5f);
            int height = (int)(PanelPainter.Height * scale + 0.5f);
            int gap = (int)(margin * scale);
            int left = work.Left + gap;
            int top = work.Top + gap;
            int right = work.Right - width - gap;
            int bottom = work.Bottom - height - gap;

            int x = Limit(icon.X - width / 2, left, right);
            int y = Limit(icon.Y - height / 2, top, bottom);
            Native.POINT hidden;
            if (icon.Y >= work.Bottom) // the taskbar is at the bottom, as usual
            {
                y = bottom;
                hidden = new Native.POINT(x, screen.Bottom);
            }
            else if (icon.Y <= work.Top)
            {
                y = top;
                hidden = new Native.POINT(x, screen.Top - height);
            }
            else if (icon.X <= work.Left)
            {
                x = left;
                hidden = new Native.POINT(screen.Left - width, y);
            }
            else if (icon.X >= work.Right)
            {
                x = right;
                hidden = new Native.POINT(screen.Right, y);
            }
            else // the icon is among the hidden ones: just above it
            {
                y = Limit(icon.Y - height - gap, top, bottom);
                hidden = new Native.POINT(x, screen.Bottom);
            }
            return new PanelPlace { Scale = scale, Width = width, Height = height, Open = new Native.POINT(x, y), Hidden = hidden };
        }

        private static int Limit(int value, int lowest, int highest) => Math.Max(Math.Min(value, highest), lowest);

        private static Native.POINT FindIcon(IntPtr window, int id)
        {
            var icon = new Native.NOTIFYICONIDENTIFIER
            {
                cbSize = Marshal.SizeOf(typeof(Native.NOTIFYICONIDENTIFIER)),
                hWnd = window,
                uID = id
            };
            if (Native.Shell_NotifyIconGetRect(ref icon, out Native.RECT place) == 0)
            {
                return new Native.POINT((place.Left + place.Right) / 2, (place.Top + place.Bottom) / 2);
            }
            Native.GetCursorPos(out Native.POINT mouse); // Windows can't tell: the click was here
            return mouse;
        }

        private static float GetScale(IntPtr monitor) =>
            Native.GetDpiForMonitor(monitor, 0, out int dpi, out _) == 0 && dpi > 0 ? dpi / 96f : 1;
    }
}
