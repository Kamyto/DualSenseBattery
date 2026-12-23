// SPDX-License-Identifier: Apache-2.0
// Based on go-dualsense-battery, copyright 2025 the go-dualsense-battery authors.

using System;

namespace DualSenseBattery
{
    /// <summary>
    /// The controller only reports 10% steps, so this times how long one step takes and multiplies it by the
    /// steps left. One estimator measures the discharge (time left), another the charge (time to full).
    /// All times are <see cref="Clock"/> times.
    /// </summary>
    internal sealed class Estimator
    {
        // A step outside this range is not real use (e.g. PC asleep): ignore it.
        private static readonly TimeSpan s_shortestStep = TimeSpan.FromMinutes(2);
        private static readonly TimeSpan s_longestStep = TimeSpan.FromHours(4);

        // No readings for this long means the controller was off or away: the step in progress can't be timed.
        private static readonly TimeSpan s_longestGap = TimeSpan.FromMinutes(2);

        // Weight of the newest measured step in the running average.
        private const double NewestWeight = 0.3;

        private readonly PowerState _tracked;
        private readonly string _settingName;
        private double _stepSeconds;    // average per 10% step, 0 if unknown
        private int _lastLevel = -1;    // last level seen in the tracked state, -1 if none
        private TimeSpan _lastStep;     // when the level last moved by one step in the tracked direction
        private bool _isTiming;         // _lastStep marks the start of a step we can time
        private TimeSpan? _lastSeen;

        public Estimator(PowerState tracked)
        {
            _tracked = tracked;
            _settingName = IsCharging ? "ChargeStepSeconds" : "StepSeconds";
            _stepSeconds = Settings.ReadSeconds(_settingName);
        }

        private bool IsCharging => _tracked == PowerState.Charging;

        /// <summary>Updates the estimate with a new reading.</summary>
        public void Observe(Reading reading, TimeSpan now)
        {
            bool isGap = now - _lastSeen > s_longestGap;
            _lastSeen = now;
            if (reading.State != _tracked || isGap)
            {
                // Other state or a long pause: start over.
                _lastLevel = -1;
                _isTiming = false;
                if (reading.State != _tracked)
                {
                    return;
                }
            }

            int direction = IsCharging ? 1 : -1;
            int moved = (reading.Level - _lastLevel) * direction;
            if (_lastLevel < 0 || moved < 0)
            {
                _isTiming = false; // first reading, or moving the wrong way: wait for a step
            }
            else if (moved > 0)
            {
                TimeSpan step = now - _lastStep;
                if (_isTiming && moved == 1 && step >= s_shortestStep && step <= s_longestStep)
                {
                    _stepSeconds = _stepSeconds == 0
                        ? step.TotalSeconds
                        : NewestWeight * step.TotalSeconds + (1 - NewestWeight) * _stepSeconds;
                    Settings.SaveSeconds(_settingName, _stepSeconds);
                }
                _lastStep = now;
                _isTiming = true;
            }
            _lastLevel = reading.Level;
        }

        /// <summary>The whole percent to show, always inside the reported step.</summary>
        public int GetPercent(Reading reading, TimeSpan now)
        {
            GetPosition(reading, now, out _, out int shown);
            return shown;
        }

        /// <summary>The time left (discharge) or to full (charge), or null if it can't tell yet.</summary>
        public TimeSpan? GetRemaining(Reading reading, TimeSpan now)
        {
            if (_stepSeconds == 0 || reading.State != _tracked)
            {
                return null;
            }
            GetPosition(reading, now, out double exact, out _);
            double steps = (IsCharging ? 100 - exact : exact) / 10;
            return TimeSpan.FromSeconds(Math.Floor(Math.Max(steps * _stepSeconds, 60)));
        }

        /// <summary>
        /// Says where the battery really is inside the current 10% step. Right after a step change the charge
        /// sits at the edge of the step (69% going down, 60% going up), and the measured step time tells how
        /// fast it moves from there. Without that, it assumes the middle of the step.
        /// </summary>
        private void GetPosition(Reading reading, TimeSpan now, out double exact, out int shown)
        {
            if (reading.Level >= 10)
            {
                exact = shown = 100;
                return;
            }
            int low = reading.Level * 10;
            exact = shown = low + 5;
            if (_stepSeconds > 0 && _isTiming && _lastLevel == reading.Level && reading.State == _tracked)
            {
                // Points moved since the edge. Slower than usual: wait at the step's far end.
                double moved = Math.Min((now - _lastStep).TotalSeconds / _stepSeconds * 10, 9.99);
                exact = IsCharging ? low + moved : low + 10 - moved;
                shown = IsCharging ? low + (int)moved : low + 9 - (int)moved;
            }
            shown = Math.Max(shown, 1);
        }
    }
}
