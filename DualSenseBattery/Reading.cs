// SPDX-License-Identifier: Apache-2.0
// Based on go-dualsense-battery, copyright 2025 the go-dualsense-battery authors.

namespace DualSenseBattery
{
    internal enum PowerState
    {
        Discharging = 0,
        Charging = 1,
        Full = 2
        // Any other value is a charging error.
    }

    /// <summary>One good reading of the controller.</summary>
    internal sealed class Reading
    {
        private const int HighestLevel = 10;

        /// <param name="power">The battery byte of the report: state in the high half, level (0-10) in the low half.</param>
        public Reading(byte power, string name, bool isBluetooth)
        {
            Name = name;
            IsBluetooth = isBluetooth;
            State = (PowerState)(power >> 4);
            int level = power & 0x0F;
            Level = State == PowerState.Full || level > HighestLevel ? HighestLevel : level;
        }

        public string Name { get; }
        public bool IsBluetooth { get; }
        public PowerState State { get; }

        /// <summary>The 10% step the controller reports: 6 means 60-69%, 10 means 100%.</summary>
        public int Level { get; }
    }
}
