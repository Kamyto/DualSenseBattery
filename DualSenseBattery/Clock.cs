// SPDX-License-Identifier: Apache-2.0
// Based on go-dualsense-battery, copyright 2025 the go-dualsense-battery authors.

using System;
using System.Diagnostics;

namespace DualSenseBattery
{
    /// <summary>Time since the app started. Unlike the time of day, nobody can change it.</summary>
    internal static class Clock
    {
        private static readonly Stopwatch s_watch = Stopwatch.StartNew();

        public static TimeSpan Now => s_watch.Elapsed;
    }
}
