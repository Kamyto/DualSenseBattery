// SPDX-License-Identifier: Apache-2.0
// Based on go-dualsense-battery, copyright 2025 the go-dualsense-battery authors.

using System;
using System.Threading;

namespace DualSenseBattery
{
    /// <summary>Reads the controller now and then, on its own thread, and updates the tray.</summary>
    internal sealed class BatteryMonitor
    {
        // The battery moves in 10% steps over hours: no need to read it more often.
        private static readonly TimeSpan s_connectedInterval = TimeSpan.FromSeconds(10);

        // While no controller is found, look again sooner so connecting shows up fast.
        private static readonly TimeSpan s_searchingInterval = TimeSpan.FromSeconds(3);

        // One failed read is often a hiccup: only show "not connected" after two.
        private const int MissesToDisconnect = 2;

        // Notify once when the battery reaches this level while not charging.
        private const int LowBatteryPercent = 10;

        private readonly Tray _tray;
        private readonly Thread _thread;
        private readonly ManualResetEvent _stop = new ManualResetEvent(false);
        private readonly AutoResetEvent _themeCheck = new AutoResetEvent(false);
        private readonly Estimator _discharge = new Estimator(PowerState.Discharging);
        private readonly Estimator _charge = new Estimator(PowerState.Charging);

        private Reading _last; // last good reading, null when not connected
        private string _lastName = Settings.LastController;
        private int _misses;
        private bool _hasNotified;

        public BatteryMonitor(Tray tray)
        {
            _tray = tray;
            _thread = new Thread(Run) { IsBackground = true, Name = "Battery" };
            _tray.Show(CreateStatus());
        }

        public void Start() => _thread.Start();

        public void Stop()
        {
            _stop.Set();
            _thread.Join(TimeSpan.FromSeconds(1));
        }

        /// <summary>Follows a light/dark switch of the taskbar at once.</summary>
        public void CheckTheme() => _themeCheck.Set();

        private void Run()
        {
            var signals = new WaitHandle[] { _stop, _themeCheck };
            bool isFirst = true;
            while (true)
            {
                Reading reading = null;
                Try(() =>
                {
                    reading = Controller.Read(_stop);
                    Handle(reading);
                });
                if (isFirst)
                {
                    isFirst = false;
                    Native.TrimMemory(); // what only the startup needed
                }

                TimeSpan next = Clock.Now + (reading != null ? s_connectedInterval : s_searchingInterval);
                int signal;
                while ((signal = WaitHandle.WaitAny(signals, Max(next - Clock.Now, TimeSpan.Zero))) != WaitHandle.WaitTimeout)
                {
                    if (signal == 0)
                    {
                        return;
                    }
                    Try(() => Show()); // the theme may have changed: use the right icons
                }
            }
        }

        /// <summary>An unexpected error must not end the app: write it down and try again next time.</summary>
        private static void Try(Action action)
        {
            try
            {
                action();
            }
            catch (Exception e)
            {
                Log.Write("Updating the battery failed", e);
            }
        }

        private static TimeSpan Max(TimeSpan a, TimeSpan b) => a > b ? a : b;

        private void Handle(Reading reading)
        {
            if (reading != null)
            {
                _last = reading;
                _misses = 0;
                _discharge.Observe(reading, Clock.Now);
                _charge.Observe(reading, Clock.Now);
                if (reading.Name != _lastName)
                {
                    _lastName = reading.Name;
                    Settings.LastController = _lastName;
                }
            }
            else if (++_misses >= MissesToDisconnect)
            {
                _last = null;
            }

            BatteryStatus status = Show();
            if (status.Kind != StatusKind.Discharging)
            {
                _hasNotified = false; // charging, or gone: next time the battery is low, notify again
            }
            else if (reading != null && status.Percent <= LowBatteryPercent && !_hasNotified)
            {
                _tray.Notify($"{status.Name} - {status.Percent}%", "Low battery, please charge it.");
                _hasNotified = true;
            }
        }

        private BatteryStatus Show()
        {
            BatteryStatus status = CreateStatus();
            _tray.Show(status);
            return status;
        }

        private BatteryStatus CreateStatus()
        {
            if (_last == null)
            {
                return new BatteryStatus { Kind = StatusKind.Disconnected, Name = _lastName };
            }
            TimeSpan now = Clock.Now;
            var status = new BatteryStatus { Name = _last.Name, IsBluetooth = _last.IsBluetooth };
            switch (_last.State)
            {
                case PowerState.Discharging:
                    status.Kind = StatusKind.Discharging;
                    status.Percent = _discharge.GetPercent(_last, now);
                    status.Remaining = _discharge.GetRemaining(_last, now);
                    break;
                case PowerState.Charging:
                    status.Kind = StatusKind.Charging;
                    status.Percent = _charge.GetPercent(_last, now);
                    status.Remaining = _charge.GetRemaining(_last, now);
                    break;
                case PowerState.Full:
                    status.Kind = StatusKind.Full;
                    status.Percent = 100;
                    break;
                default:
                    status.Kind = StatusKind.Error;
                    break;
            }
            return status;
        }
    }
}
