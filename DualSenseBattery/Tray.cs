// SPDX-License-Identifier: Apache-2.0
// Based on go-dualsense-battery, copyright 2025 the go-dualsense-battery authors.

using System;
using System.Runtime.InteropServices;
using System.Threading;

namespace DualSenseBattery
{
    /// <summary>The tray icon with its tooltip, menu and notifications. It comes back if Explorer restarts.</summary>
    internal sealed class Tray : Window
    {
        private const int IconId = 1;
        private const int ExitCommand = 1;
        private const int IconMessage = Native.WM_APP + 1;

        private readonly object _lock = new object(); // the monitor calls Show and Notify from its thread
        private readonly int _taskbarCreated = Native.RegisterWindowMessage("TaskbarCreated");
        private readonly IntPtr _menu;
        private readonly Panel _panel;
        private Native.NOTIFYICONDATA _icon;
        private bool _isAdded;
        private bool _isClosed;

        // A normal (never shown) window, not a message-only one: those miss TaskbarCreated.
        public Tray(IntPtr icon, string tooltip) : base("DualSenseBatteryTray", 0, 0, 0)
        {
            FollowDarkMenus();
            _menu = Native.CreatePopupMenu();
            Native.AppendMenu(_menu, 0, (IntPtr)ExitCommand, "Exit");
            _panel = new Panel();

            _icon = new Native.NOTIFYICONDATA
            {
                cbSize = Marshal.SizeOf(typeof(Native.NOTIFYICONDATA)),
                hWnd = Handle,
                uID = IconId,
                uCallbackMessage = IconMessage,
                hIcon = icon,
                szTip = tooltip,
                szInfo = "",
                szInfoTitle = ""
            };
            // At logon Explorer may not be ready yet: retry for a few seconds.
            for (int i = 0; i < 10 && !Add(); i++)
            {
                Thread.Sleep(1000);
            }
        }

        /// <summary>A Windows setting changed, for example the light or dark theme.</summary>
        public event Action SettingsChanged;

        /// <summary>Handles the messages of the app until Exit is chosen.</summary>
        public void Run()
        {
            while (Native.GetMessage(out Native.MSG message, IntPtr.Zero, 0, 0) > 0)
            {
                Native.TranslateMessage(ref message);
                Native.DispatchMessage(ref message);
            }
        }

        /// <summary>Updates the icon, the tooltip and the panel. Any thread can call it.</summary>
        public void Show(BatteryStatus status)
        {
            _panel.Show(status);
            IntPtr icon = TrayIcons.Current.Choose(status);
            string tooltip = status.Tooltip;
            lock (_lock)
            {
                if (_isClosed || (_isAdded && icon == _icon.hIcon && tooltip == _icon.szTip))
                {
                    return; // nothing changed: spare Explorer the update
                }
                _icon.hIcon = icon;
                _icon.szTip = tooltip;
                _isAdded = Send(Native.NIM_MODIFY, Native.NIF_ICON | Native.NIF_TIP);
                if (!_isAdded)
                {
                    Add(); // the icon is missing (e.g. Explorer was not ready): add it again
                }
            }
        }

        /// <summary>Shows a Windows notification.</summary>
        public void Notify(string title, string text)
        {
            lock (_lock)
            {
                if (_isClosed)
                {
                    return;
                }
                _icon.szInfoTitle = title;
                _icon.szInfo = text;
                _icon.dwInfoFlags = Native.NIIF_USER | Native.NIIF_LARGE_ICON;
                _icon.hBalloonIcon = TrayIcons.Current.LargeLow;
                Send(Native.NIM_MODIFY, Native.NIF_INFO);
            }
        }

        protected override bool OnMessage(int message, IntPtr wParam, IntPtr lParam)
        {
            switch (message)
            {
                case IconMessage:
                    OnIconMessage((int)lParam);
                    return true;
                case Native.WM_CLOSE:
                    // Sent by other programs (cleaners, some launchers), and Windows would
                    // close the app: only the Exit menu item may do it.
                    return true;
                case Native.WM_DESTROY:
                    Native.PostQuitMessage(0);
                    return true;
                case Native.WM_ENDSESSION:
                    if (wParam != IntPtr.Zero)
                    {
                        Remove(); // Windows is logging off or shutting down
                    }
                    return true;
                case Native.WM_SETTINGCHANGE:
                    FlushMenuThemes();
                    _panel?.RefreshTheme();
                    SettingsChanged?.Invoke();
                    return false;
            }
            if (message == _taskbarCreated && message != 0)
            {
                lock (_lock)
                {
                    if (!_isClosed)
                    {
                        Add(); // Explorer restarted and the icon is gone
                    }
                }
                return true;
            }
            return false;
        }

        private void OnIconMessage(int mouse)
        {
            switch (mouse)
            {
                case Native.WM_LBUTTONUP:
                    _panel.Toggle(Handle, IconId);
                    break;
                case Native.WM_RBUTTONUP:
                case Native.WM_CONTEXTMENU:
                    _panel.Hide();
                    ShowMenu();
                    break;
            }
        }

        private void ShowMenu()
        {
            Native.GetCursorPos(out Native.POINT mouse);
            Native.SetForegroundWindow(Handle); // or the menu stays open when clicking elsewhere
            int command = Native.TrackPopupMenu(_menu, Native.TPM_RIGHTBUTTON | Native.TPM_RETURNCMD | Native.TPM_NONOTIFY,
                mouse.X, mouse.Y, 0, Handle, IntPtr.Zero);
            Native.PostMessage(Handle, Native.WM_NULL, IntPtr.Zero, IntPtr.Zero);
            if (command == ExitCommand)
            {
                Remove();
                Native.PostQuitMessage(0);
            }
        }

        private bool Add()
        {
            _isAdded = Send(Native.NIM_ADD, Native.NIF_MESSAGE | Native.NIF_ICON | Native.NIF_TIP);
            return _isAdded;
        }

        private void Remove()
        {
            lock (_lock)
            {
                _isClosed = true;
                Send(Native.NIM_DELETE, 0);
            }
        }

        private bool Send(int operation, int flags)
        {
            _icon.uFlags = flags;
            return Native.Shell_NotifyIcon(operation, ref _icon);
        }

        // Classic menus follow the dark theme only through functions that Windows
        // doesn't document. Where they are missing, the menu stays light.
        private static void FollowDarkMenus()
        {
            try
            {
                Native.SetPreferredAppMode(Native.AllowDarkMode);
                Native.FlushMenuThemes();
            }
            catch (EntryPointNotFoundException)
            {
            }
        }

        private static void FlushMenuThemes()
        {
            try
            {
                Native.FlushMenuThemes();
            }
            catch (EntryPointNotFoundException)
            {
            }
        }
    }
}
