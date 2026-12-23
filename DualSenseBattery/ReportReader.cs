// SPDX-License-Identifier: Apache-2.0
// Based on go-dualsense-battery, copyright 2025 the go-dualsense-battery authors.

using System;
using System.Runtime.InteropServices;
using System.Threading;
using Microsoft.Win32.SafeHandles;

namespace DualSenseBattery
{
    internal enum ReportResult
    {
        Received,
        TimedOut,
        Failed,
        Stopped
    }

    /// <summary>Reads the reports of a HID device, each with a time limit.</summary>
    internal sealed class ReportReader : IDisposable
    {
        private readonly SafeFileHandle _device;
        private readonly int _length;
        private readonly ManualResetEvent _done = new ManualResetEvent(false);
        private readonly WaitHandle[] _signals;

        // Windows writes here while a read is running, so the memory must not move.
        private readonly IntPtr _buffer;
        private readonly IntPtr _overlapped;
        private bool _isPending;

        public ReportReader(SafeFileHandle device, int length, WaitHandle stop)
        {
            _device = device;
            _length = length;
            _signals = new[] { stop, _done };
            _buffer = Marshal.AllocHGlobal(length);
            _overlapped = Marshal.AllocHGlobal(Marshal.SizeOf(typeof(NativeOverlapped)));
            var overlapped = new NativeOverlapped { EventHandle = _done.SafeWaitHandle.DangerousGetHandle() };
            Marshal.StructureToPtr(overlapped, _overlapped, false);
        }

        public byte Buffer(int index) => Marshal.ReadByte(_buffer, index);

        /// <summary>Waits for the next report. After a time out, the next call goes on waiting for the same one.</summary>
        public ReportResult Read(TimeSpan time, out int length)
        {
            length = 0;
            if (!_isPending)
            {
                _done.Reset();
                if (!Native.ReadFile(_device, _buffer, _length, IntPtr.Zero, _overlapped)
                    && Marshal.GetLastWin32Error() != Native.ERROR_IO_PENDING)
                {
                    return ReportResult.Failed;
                }
                _isPending = true;
            }
            switch (WaitHandle.WaitAny(_signals, time))
            {
                case 0:
                    return ReportResult.Stopped;
                case WaitHandle.WaitTimeout:
                    return ReportResult.TimedOut;
            }
            _isPending = false;
            return Native.GetOverlappedResult(_device, _overlapped, out length, false) ? ReportResult.Received : ReportResult.Failed;
        }

        public void Dispose()
        {
            if (_isPending)
            {
                // The memory can only be freed when Windows has finished with it.
                Native.CancelIoEx(_device, _overlapped);
                Native.GetOverlappedResult(_device, _overlapped, out _, true);
            }
            Marshal.FreeHGlobal(_overlapped);
            Marshal.FreeHGlobal(_buffer);
            _done.Dispose();
        }
    }
}
