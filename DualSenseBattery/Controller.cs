// SPDX-License-Identifier: Apache-2.0
// Based on go-dualsense-battery, copyright 2025 the go-dualsense-battery authors.

using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Threading;
using Microsoft.Win32.SafeHandles;

namespace DualSenseBattery
{
    /// <summary>Finds a DualSense Edge or a DualSense and reads its battery, over USB or Bluetooth.</summary>
    internal static class Controller
    {
        public const string StandardName = "DualSense";
        private const string EdgeName = "DualSense Edge";

        // https://controllers.fandom.com/wiki/Sony_DualSense
        private const ushort SonyId = 0x054C;
        private const ushort StandardId = 0x0CE6;
        private const ushort EdgeId = 0x0DF2;

        private const int UsbReportId = 0x01;
        private const int UsbPowerOffset = 53;
        private const int UsbReportLength = 64;
        private const int BluetoothReportId = 0x31; // the full report, with the battery
        private const int BluetoothPowerOffset = 54;
        private const byte CalibrationReportId = 0x05; // reading it switches Bluetooth to the full report
        private const int FeatureBufferLength = 64;

        // Total time allowed for one reading (includes the Bluetooth wake-up).
        private static readonly TimeSpan s_readingTime = TimeSpan.FromSeconds(2);
        private static readonly TimeSpan s_reportTime = TimeSpan.FromMilliseconds(500);

        /// <summary>Returns null if there is no controller or it doesn't answer.</summary>
        /// <param name="stop">Ends the reading at once when set.</param>
        public static Reading Read(WaitHandle stop)
        {
            List<string> paths = FindGamepads();
            return Read(paths, EdgeId, EdgeName, stop) ?? Read(paths, StandardId, StandardName, stop);
        }

        private static Reading Read(List<string> paths, ushort productId, string name, WaitHandle stop)
        {
            foreach (string path in paths)
            {
                using (SafeFileHandle device = Open(path, productId))
                {
                    if (device != null)
                    {
                        return Read(device, name, stop);
                    }
                }
            }
            return null;
        }

        /// <summary>Lists the connected Sony devices, without opening any device of other brands.</summary>
        private static List<string> FindGamepads()
        {
            var found = new List<string>();
            Native.HidD_GetHidGuid(out Guid hid);
            char[] buffer;
            int result;
            do
            {
                if (Native.CM_Get_Device_Interface_List_Size(out int length, ref hid, null, 0) != 0 || length < 2)
                {
                    return found;
                }
                buffer = new char[length];
                result = Native.CM_Get_Device_Interface_List(ref hid, null, buffer, length, 0);
            }
            while (result == Native.CR_BUFFER_SMALL); // a device arrived between the two calls

            if (result == 0)
            {
                foreach (string path in new string(buffer).Split(new[] { '\0' }, StringSplitOptions.RemoveEmptyEntries))
                {
                    // USB paths contain "vid_054c", Bluetooth ones "vid&0002054c".
                    if (path.IndexOf("054c", StringComparison.OrdinalIgnoreCase) >= 0)
                    {
                        found.Add(path);
                    }
                }
            }
            return found;
        }

        private static SafeFileHandle Open(string path, ushort productId)
        {
            SafeFileHandle device = Native.CreateFile(path, Native.GENERIC_READ | Native.GENERIC_WRITE,
                Native.FILE_SHARE_READ | Native.FILE_SHARE_WRITE, IntPtr.Zero, Native.OPEN_EXISTING, Native.FILE_FLAG_OVERLAPPED, IntPtr.Zero);
            var attributes = new Native.HIDD_ATTRIBUTES { Size = Marshal.SizeOf(typeof(Native.HIDD_ATTRIBUTES)) };
            if (!device.IsInvalid && Native.HidD_GetAttributes(device, ref attributes)
                && attributes.VendorID == SonyId && attributes.ProductID == productId)
            {
                return device;
            }
            device.Dispose();
            return null;
        }

        private static Reading Read(SafeFileHandle device, string name, WaitHandle stop)
        {
            if (!GetReportLengths(device, out int inputLength, out int featureLength))
            {
                return null;
            }
            // USB reports are 64 bytes long, Bluetooth ones 78.
            bool isBluetooth = inputLength > UsbReportLength;
            int reportId = isBluetooth ? BluetoothReportId : UsbReportId;
            int powerOffset = isBluetooth ? BluetoothPowerOffset : UsbPowerOffset;

            using (var reports = new ReportReader(device, inputLength, stop))
            {
                bool hasAskedFullReport = false;
                byte? previous = null; // battery byte of the previous valid report
                TimeSpan end = Clock.Now + s_readingTime;
                while (Clock.Now < end)
                {
                    ReportResult result = reports.Read(s_reportTime, out int length);
                    if (result == ReportResult.Stopped)
                    {
                        return null;
                    }
                    if (result == ReportResult.Failed)
                    {
                        break; // the device went away
                    }
                    if (result == ReportResult.Received && length > powerOffset && reports.Buffer(0) == reportId)
                    {
                        // Trust the value only when two reports in a row agree: guards against
                        // a corrupted or half-initialized report.
                        byte power = reports.Buffer(powerOffset);
                        if (power == previous)
                        {
                            return new Reading(power, name, isBluetooth);
                        }
                        previous = power;
                        continue;
                    }
                    // Bluetooth starts with a short report without the battery (or sends nothing
                    // while idle): ask once for the full report, then keep reading.
                    if (isBluetooth && !hasAskedFullReport)
                    {
                        var feature = new byte[Math.Max(FeatureBufferLength, featureLength)];
                        feature[0] = CalibrationReportId;
                        Native.HidD_GetFeature(device, feature, feature.Length);
                        hasAskedFullReport = true;
                    }
                }
                // Only one report arrived in time: use it.
                return previous is byte last ? new Reading(last, name, isBluetooth) : null;
            }
        }

        private static bool GetReportLengths(SafeFileHandle device, out int input, out int feature)
        {
            input = feature = 0;
            if (!Native.HidD_GetPreparsedData(device, out IntPtr data))
            {
                return false;
            }
            try
            {
                if (Native.HidP_GetCaps(data, out Native.HIDP_CAPS caps) != Native.HIDP_STATUS_SUCCESS)
                {
                    return false;
                }
                input = caps.InputReportByteLength;
                feature = caps.FeatureReportByteLength;
                return input > 0;
            }
            finally
            {
                Native.HidD_FreePreparsedData(data);
            }
        }
    }
}
