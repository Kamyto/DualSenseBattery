// SPDX-License-Identifier: Apache-2.0
// Based on go-dualsense-battery, copyright 2025 the go-dualsense-battery authors.

using Microsoft.Win32;

namespace DualSenseBattery
{
    /// <summary>What the app remembers between sessions, in the registry, and the Windows settings it follows.</summary>
    internal static class Settings
    {
        private const string AppKey = @"HKEY_CURRENT_USER\Software\DualSenseBattery";
        private const string PersonalizeKey = @"HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize";

        /// <summary>The taskbar uses the dark theme (the Windows default).</summary>
        public static bool IsTaskbarDark => !IsPersonalizeOn("SystemUsesLightTheme");

        /// <summary>"Transparency effects" are on.</summary>
        public static bool IsTransparencyOn => IsPersonalizeOn("EnableTransparency");

        public static string LastController
        {
            get => Registry.GetValue(AppKey, "LastController", null) is string name && name != "" ? name : Controller.StandardName;
            set => Registry.SetValue(AppKey, "LastController", value);
        }

        public static double ReadSeconds(string name) =>
            Registry.GetValue(AppKey, name, null) is int seconds && seconds > 0 ? seconds : 0;

        public static void SaveSeconds(string name, double seconds) =>
            Registry.SetValue(AppKey, name, (int)seconds, RegistryValueKind.DWord);

        // Missing (older Windows) counts as on.
        private static bool IsPersonalizeOn(string name) =>
            !(Registry.GetValue(PersonalizeKey, name, null) is int value) || value != 0;
    }
}
