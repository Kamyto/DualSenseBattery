// SPDX-License-Identifier: Apache-2.0
// Based on go-dualsense-battery, copyright 2025 the go-dualsense-battery authors.

using System;
using System.Threading;

namespace DualSenseBattery
{
    /// <summary>
    /// The panel that a left click on the tray icon opens. It slides out from behind the taskbar, and closes
    /// with a click elsewhere, with Esc, or when another app becomes active.
    /// </summary>
    internal sealed class Panel : Window
    {
        private const int StatusMessage = Native.WM_APP + 2;
        private const int Margin = 12;

        // The tint of the acrylic, as 0xAABBGGRR: the one of the Windows 11 panels.
        private const uint DarkTint = 0x8C343434;
        private const uint LightTint = 0xD1F3F3F3;

        private static readonly TimeSpan s_openTime = TimeSpan.FromMilliseconds(250);
        private static readonly TimeSpan s_closeTime = TimeSpan.FromMilliseconds(160);
        private static readonly TimeSpan s_pulseTime = TimeSpan.FromMilliseconds(1600);

        // A click on the icon while the panel is open closes it as a click elsewhere: don't open it again.
        private static readonly TimeSpan s_reopenTime = TimeSpan.FromMilliseconds(300);

        private readonly Native.WinEventProc _onForeground; // kept here because Windows calls it
        private volatile BatteryStatus _status = new BatteryStatus { Name = Settings.LastController };
        private volatile Thread _pulse; // running while a segment blinks on screen
        private BackBuffer _buffer;     // these two live only while the panel is open
        private PanelPainter _painter;
        private PanelTheme _theme;
        private bool _isAcrylic;
        private bool _isAnimated;       // animations are on in Windows
        private bool _isMoving;         // opening or closing: ignore clicks and focus changes
        private Native.POINT _open;     // positions
        private Native.POINT _hidden;
        private TimeSpan _openedAt;
        private TimeSpan? _hiddenAt;

        public Panel() : base("DualSenseBatteryPanel", Native.WS_POPUP, Native.WS_EX_TOOLWINDOW | Native.WS_EX_TOPMOST, 1)
        {
            // Windows 11: rounded corners, border and shadow like the system panels.
            SetAttribute(Native.DWMWA_WINDOW_CORNER_PREFERENCE, Native.DWMWCP_ROUND);
            // The whole window uses the transparency of what is drawn, for the acrylic.
            var margins = new Native.MARGINS { Left = -1, Right = -1, Top = -1, Bottom = -1 };
            Native.DwmExtendFrameIntoClientArea(Handle, ref margins);
            _onForeground = OnForeground;
            Native.SetWinEventHook(Native.EVENT_SYSTEM_FOREGROUND, Native.EVENT_SYSTEM_FOREGROUND, IntPtr.Zero, _onForeground, 0, 0, 0);
        }

        private bool IsVisible => Native.IsWindowVisible(Handle);

        /// <summary>Sets what to show. Any thread can call it.</summary>
        public void Show(BatteryStatus status)
        {
            _status = status;
            Native.PostMessage(Handle, StatusMessage, IntPtr.Zero, IntPtr.Zero);
        }

        /// <summary>Opens the panel above the tray icon, or closes it.</summary>
        public void Toggle(IntPtr iconWindow, int iconId)
        {
            if (_isMoving)
            {
                return;
            }
            if (IsVisible)
            {
                Hide();
            }
            else if (!(Clock.Now - _hiddenAt < s_reopenTime))
            {
                Open(PanelPlace.Find(iconWindow, iconId, Margin));
            }
        }

        public void Hide()
        {
            if (!IsVisible || _isMoving)
            {
                return;
            }
            _isMoving = true;
            try
            {
                _pulse = null;
                Slide(_open, _hidden, s_closeTime, isOpening: false);
                Native.ShowWindow(Handle, Native.SW_HIDE);
            }
            finally
            {
                _isMoving = false;
            }
            _hiddenAt = Clock.Now;
            FreeDrawing();
            Native.TrimMemory();
        }

        /// <summary>Follows a change of the Windows theme while open.</summary>
        public void RefreshTheme()
        {
            if (IsVisible && !_isMoving)
            {
                ApplyTheme();
                Redraw();
            }
        }

        protected override bool OnMessage(int message, IntPtr wParam, IntPtr lParam)
        {
            switch (message)
            {
                case Native.WM_ERASEBKGND:
                case Native.WM_DPICHANGED: // the size is set for the monitor at each opening
                    return true;
                case Native.WM_PAINT:
                    IntPtr target = Native.BeginPaint(Handle, out Native.PAINTSTRUCT paint);
                    try
                    {
                        Paint(target);
                    }
                    finally
                    {
                        Native.EndPaint(Handle, ref paint);
                    }
                    return true;
                case Native.WM_ACTIVATE:
                    if (((int)(long)wParam & 0xFFFF) == Native.WA_INACTIVE)
                    {
                        Hide(); // clicked elsewhere
                    }
                    return true;
                case Native.WM_KEYDOWN:
                    if ((int)wParam == Native.VK_ESCAPE)
                    {
                        Hide();
                    }
                    return true;
                case Native.WM_CLOSE: // Alt+F4: the window is needed again for the next opening
                    Hide();
                    return true;
                case StatusMessage:
                    if (IsVisible)
                    {
                        Redraw();
                        UpdatePulse();
                    }
                    return true;
                default:
                    return false;
            }
        }

        private void Open(PanelPlace place)
        {
            _isMoving = true;
            try
            {
                FreeDrawing();
                _painter = new PanelPainter(place.Scale);
                _buffer = new BackBuffer(place.Width, place.Height);
                _open = place.Open;
                _hidden = place.Hidden;
                _isAnimated = Native.AreAnimationsOn();
                _openedAt = Clock.Now;

                // Draw it completely while cloaked (invisible) at its final place: off the screen Windows
                // would skip the drawing. Then move it to the hidden start, reveal it, take the focus
                // (so a click elsewhere closes it) and slide in.
                ApplyTheme();
                SetAttribute(Native.DWMWA_CLOAK, 1);
                Native.SetWindowPos(Handle, Native.HWND_TOPMOST, _open.X, _open.Y, place.Width, place.Height,
                    Native.SWP_SHOWWINDOW | Native.SWP_NOACTIVATE);
                Redraw();
                Native.UpdateWindow(Handle);
                Native.SetWindowPos(Handle, IntPtr.Zero, _hidden.X, _hidden.Y, 0, 0,
                    Native.SWP_NOSIZE | Native.SWP_NOZORDER | Native.SWP_NOACTIVATE);
                Native.DwmFlush();
                SetAttribute(Native.DWMWA_CLOAK, 0);
                Activate();
                Slide(_hidden, _open, s_openTime, isOpening: true);

                // From now on it stays above everything, including the taskbar.
                Native.SetWindowPos(Handle, Native.HWND_TOPMOST, 0, 0, 0, 0,
                    Native.SWP_NOMOVE | Native.SWP_NOSIZE | Native.SWP_NOACTIVATE);
            }
            finally
            {
                _isMoving = false;
            }
            if (Native.GetForegroundWindow() != Handle)
            {
                Hide(); // a click elsewhere during the slide
                return;
            }
            UpdatePulse();
        }

        /// <summary>
        /// Moves the window one step per screen refresh. It stays just behind the taskbar,
        /// so it seems to come out from behind it.
        /// </summary>
        private void Slide(Native.POINT from, Native.POINT to, TimeSpan time, bool isOpening)
        {
            IntPtr taskbar = Native.FindWindow("Shell_TrayWnd", null);
            IntPtr above = taskbar != IntPtr.Zero ? taskbar : Native.HWND_TOPMOST;
            TimeSpan start = Clock.Now;
            double part;
            while (_isAnimated && (part = (Clock.Now - start).TotalMilliseconds / time.TotalMilliseconds) < 1)
            {
                // Slow down at the end when opening, speed up when closing.
                double eased = isOpening ? 1 - Math.Pow(1 - part, 3) : Math.Pow(part, 3);
                MoveTo(from.X + (int)((to.X - from.X) * eased), from.Y + (int)((to.Y - from.Y) * eased));
                WaitForNextFrame();
            }
            MoveTo(to.X, to.Y);

            void MoveTo(int x, int y)
            {
                Native.SetWindowPos(Handle, above, x, y, 0, 0, Native.SWP_NOSIZE | Native.SWP_NOACTIVATE);
                Native.UpdateWindow(Handle); // draw what just came into view: no message arrives during the slide
            }
        }

        private void Paint(IntPtr target)
        {
            if (_buffer == null)
            {
                return;
            }
            double turns = (Clock.Now - _openedAt).TotalSeconds / s_pulseTime.TotalSeconds;
            double pulse = _isAnimated ? 0.25 + 0.75 * (0.5 - 0.5 * Math.Cos(2 * Math.PI * turns)) : 0.6;
            _painter.Draw(_buffer.Graphics, _status, _theme, pulse, _isAcrylic);
            _buffer.CopyTo(target);
        }

        private void Redraw() => Native.InvalidateRect(Handle, IntPtr.Zero, false);

        /// <summary>Runs the blinking only while there is a segment that blinks on screen.</summary>
        private void UpdatePulse()
        {
            bool isNeeded = _isAnimated && IsVisible && PanelPainter.GetPulsingSegment(_status) >= 0;
            if (!isNeeded)
            {
                _pulse = null;
            }
            else if (_pulse == null)
            {
                _pulse = new Thread(Pulse) { IsBackground = true, Name = "Pulse" };
                _pulse.Start();
            }
        }

        private void Pulse()
        {
            while (_pulse == Thread.CurrentThread)
            {
                WaitForNextFrame();
                Redraw();
            }
        }

        private static void WaitForNextFrame()
        {
            TimeSpan start = Clock.Now;
            // It returns at once when Windows composes nothing (a fullscreen game).
            if (Native.DwmFlush() != 0 || Clock.Now - start < TimeSpan.FromMilliseconds(1))
            {
                Thread.Sleep(15);
            }
        }

        private void ApplyTheme()
        {
            bool isDark = Settings.IsTaskbarDark;
            bool isHighContrast = PanelTheme.IsHighContrast;
            bool isAcrylic = Settings.IsTransparencyOn && !isHighContrast;
            _theme = PanelTheme.Get(isDark, isHighContrast);
            // The official backdrop of Windows 11 comes out flat gray on this kind of window.
            _isAcrylic = Native.SetAcrylic(Handle, isAcrylic, isDark ? DarkTint : LightTint) && isAcrylic;
        }

        /// <summary>
        /// Windows may refuse the focus while another app (a game) holds it: joining the
        /// input of that app for a moment is the usual way around it.
        /// </summary>
        private void Activate()
        {
            Native.SetForegroundWindow(Handle);
            IntPtr active = Native.GetForegroundWindow();
            if (active == Handle || active == IntPtr.Zero)
            {
                return;
            }
            int other = Native.GetWindowThreadProcessId(active, IntPtr.Zero);
            int current = Native.GetCurrentThreadId();
            Native.AttachThreadInput(current, other, true);
            Native.BringWindowToTop(Handle);
            Native.SetForegroundWindow(Handle);
            Native.AttachThreadInput(current, other, false);
        }

        private void OnForeground(IntPtr hook, int eventId, IntPtr window, int objectId, int childId, int thread, int time)
        {
            if (window != Handle)
            {
                Hide();
            }
        }

        private void SetAttribute(int attribute, int value) =>
            Native.DwmSetWindowAttribute(Handle, attribute, ref value, sizeof(int));

        private void FreeDrawing()
        {
            _buffer?.Dispose();
            _painter?.Dispose();
            _buffer = null;
            _painter = null;
        }
    }
}
