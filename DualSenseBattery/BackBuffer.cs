// SPDX-License-Identifier: Apache-2.0
// Based on go-dualsense-battery, copyright 2025 the go-dualsense-battery authors.

using System;
using System.Drawing;
using System.Drawing.Drawing2D;
using System.Drawing.Imaging;
using System.Runtime.InteropServices;

namespace DualSenseBattery
{
    /// <summary>A picture in memory, with transparency, that can be copied to a window in one go.</summary>
    internal sealed class BackBuffer : IDisposable
    {
        private readonly int _width;
        private readonly int _height;
        private readonly IntPtr _context;
        private readonly IntPtr _pixels;
        private readonly IntPtr _previous;
        private readonly Bitmap _bitmap;

        public BackBuffer(int width, int height)
        {
            _width = width;
            _height = height;
            var header = new Native.BITMAPINFOHEADER
            {
                biSize = Marshal.SizeOf(typeof(Native.BITMAPINFOHEADER)),
                biWidth = width,
                biHeight = -height, // the first row is the top one
                biPlanes = 1,
                biBitCount = 32
            };
            _context = Native.CreateCompatibleDC(IntPtr.Zero);
            _pixels = Native.CreateDIBSection(_context, ref header, 0, out IntPtr bits, IntPtr.Zero, 0);
            if (_pixels == IntPtr.Zero)
            {
                Native.DeleteDC(_context);
                throw new InvalidOperationException("Windows could not create the picture of the panel.");
            }
            _previous = Native.SelectObject(_context, _pixels);
            _bitmap = new Bitmap(width, height, width * 4, PixelFormat.Format32bppPArgb, bits);
            Graphics = Graphics.FromImage(_bitmap);
        }

        public Graphics Graphics { get; }

        public void CopyTo(IntPtr target)
        {
            Graphics.Flush(FlushIntention.Sync);
            Native.BitBlt(target, 0, 0, _width, _height, _context, 0, 0, Native.SRCCOPY);
        }

        public void Dispose()
        {
            Graphics.Dispose();
            _bitmap.Dispose();
            Native.SelectObject(_context, _previous);
            Native.DeleteObject(_pixels);
            Native.DeleteDC(_context);
        }
    }
}
