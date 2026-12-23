// SPDX-License-Identifier: Apache-2.0
// Based on go-dualsense-battery, copyright 2025 the go-dualsense-battery authors.

using System;
using System.IO;

namespace DualSenseBattery
{
    /// <summary>Writes unexpected errors to %LOCALAPPDATA%\DualSenseBattery\log.txt.</summary>
    internal static class Log
    {
        private const long LargestSize = 512 * 1024;

        private static readonly object s_lock = new object();
        private static string s_last;

        public static void Write(string what, object error)
        {
            lock (s_lock)
            {
                string text = $"{what}: {error}";
                if (text == s_last)
                {
                    return; // the same error again and again would only fill the disk
                }
                s_last = text;
                try
                {
                    string folder = Path.Combine(
                        Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData), "DualSenseBattery");
                    Directory.CreateDirectory(folder);
                    var file = new FileInfo(Path.Combine(folder, "log.txt"));
                    if (file.Exists && file.Length > LargestSize)
                    {
                        file.Delete();
                    }
                    File.AppendAllText(file.FullName, $"{DateTime.Now:yyyy-MM-dd HH:mm:ss}  {text}\r\n");
                }
                catch (Exception e) when (e is IOException || e is UnauthorizedAccessException)
                {
                    // No log then: the app goes on without it.
                }
            }
        }
    }
}
