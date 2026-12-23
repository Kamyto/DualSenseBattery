// SPDX-License-Identifier: Apache-2.0
// Based on go-dualsense-battery, copyright 2025 the go-dualsense-battery authors.

using System;
using System.Runtime.InteropServices;

namespace DualSenseBattery
{
    /// <summary>A plain Win32 window. Much lighter than loading WPF or Windows Forms for a tray icon.</summary>
    internal abstract class Window : IDisposable
    {
        private readonly Native.WndProc _procedure; // kept here because Windows calls it

        protected Window(string className, uint style, uint extendedStyle, int size)
        {
            _procedure = Process;
            IntPtr instance = Native.GetModuleHandle(null);
            var windowClass = new Native.WNDCLASSEX
            {
                cbSize = Marshal.SizeOf(typeof(Native.WNDCLASSEX)),
                lpfnWndProc = _procedure,
                hInstance = instance,
                lpszClassName = className
            };
            Native.RegisterClassEx(ref windowClass);
            Handle = Native.CreateWindowEx(extendedStyle, className, className, style, 0, 0, size, size,
                IntPtr.Zero, IntPtr.Zero, instance, IntPtr.Zero);
        }

        public IntPtr Handle { get; }

        public void Dispose() => Native.DestroyWindow(Handle);

        /// <summary>Returns true if the message needs nothing more from Windows.</summary>
        protected abstract bool OnMessage(int message, IntPtr wParam, IntPtr lParam);

        private IntPtr Process(IntPtr window, int message, IntPtr wParam, IntPtr lParam)
        {
            try
            {
                // No handle yet: still inside the constructor.
                if (Handle != IntPtr.Zero && OnMessage(message, wParam, lParam))
                {
                    return IntPtr.Zero;
                }
            }
            catch (Exception e)
            {
                Log.Write("Handling a window message failed", e);
            }
            return Native.DefWindowProc(window, message, wParam, lParam);
        }
    }
}
