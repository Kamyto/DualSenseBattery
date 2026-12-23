// SPDX-License-Identifier: Apache-2.0
// Time estimates: the controller only reports 10% steps, so we time how long
// one step takes and multiply by the steps left. One estimator measures the
// discharge (time left), another the charge (time to full).

package main

import (
	"fmt"
	"time"

	"golang.org/x/sys/windows/registry"
)

const (
	// A step outside this range is not real use (e.g. PC asleep): ignore it.
	minStep = 2 * time.Minute
	maxStep = 4 * time.Hour
	// No readings for this long means the controller was off or away:
	// the step in progress can't be timed.
	maxGap = 2 * time.Minute
	// Weight of the newest measured step in the running average.
	emaWeight = 0.3
)

type estimator struct {
	charging  bool      // false: times discharge steps (level going down); true: charge steps (going up)
	regValue  string    // registry value that keeps the average between sessions
	lastLevel int       // last level seen in the tracked state (0-10), -1 if none
	lastStep  time.Time // when the level last moved by one step in the tracked direction
	timing    bool      // lastStep marks the start of a step we can time
	lastSeen  time.Time // last good reading
	stepSec   float64   // average seconds per 10% step (0 = unknown)
}

func newEstimator(charging bool) *estimator {
	e := &estimator{charging: charging, regValue: "StepSeconds", lastLevel: -1}
	if charging {
		e.regValue = "ChargeStepSeconds"
	}
	if k, err := registry.OpenKey(registry.CURRENT_USER, settingsKey, registry.QUERY_VALUE); err == nil {
		if v, _, err := k.GetIntegerValue(e.regValue); err == nil {
			e.stepSec = float64(v)
		}
		k.Close()
	}
	return e
}

func (e *estimator) save() {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, settingsKey, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	_ = k.SetDWordValue(e.regValue, uint32(e.stepSec))
}

func (e *estimator) tracked(r reading) bool {
	if e.charging {
		return r.state == stateCharging
	}
	return r.state == stateDischarging
}

// observe updates the estimate with a good reading.
func (e *estimator) observe(r reading, now time.Time) {
	gap := !e.lastSeen.IsZero() && now.Sub(e.lastSeen) > maxGap
	e.lastSeen = now
	if !e.tracked(r) || gap {
		// Other state or a long pause: start over.
		e.lastLevel, e.timing = -1, false
		if !e.tracked(r) {
			return
		}
	}
	level := r.percent / 10
	dir := -1 // discharging: one step = level goes down by one
	if e.charging {
		dir = 1
	}
	switch {
	case e.lastLevel < 0 || (level-e.lastLevel)*dir < 0:
		e.timing = false // first reading, or moving the wrong way: wait for a step
	case level != e.lastLevel:
		if e.timing && level == e.lastLevel+dir {
			d := now.Sub(e.lastStep)
			if d >= minStep && d <= maxStep {
				if e.stepSec == 0 {
					e.stepSec = d.Seconds()
				} else {
					e.stepSec = emaWeight*d.Seconds() + (1-emaWeight)*e.stepSec
				}
				e.save()
			}
		}
		e.lastStep, e.timing = now, true
	}
	e.lastLevel = level
}

// position says where the battery really is inside the current 10% step.
// The controller only reports the step (level 6 = 60-69%), but right after a
// step change we know the charge sits at its edge (69% going down, 60% going
// up), and the measured step time tells how fast it moves from there. Without
// that, it assumes the middle of the step. exact feeds the time estimate;
// shown is the whole percent to display, always inside the reported step.
func (e *estimator) position(r reading, now time.Time) (exact float64, shown int) {
	level := r.percent / 10
	if level >= maxPowerLevel {
		return 100, 100
	}
	lo := level * 10
	exact, shown = float64(lo)+5, lo+5
	if e.stepSec > 0 && e.timing && e.lastLevel == level && e.tracked(r) {
		f := now.Sub(e.lastStep).Seconds() / e.stepSec * 10 // points moved since the edge
		if f > 9.99 {
			f = 9.99 // slower than usual: wait at the step's far end
		}
		if e.charging {
			exact, shown = float64(lo)+f, lo+int(f)
		} else {
			exact, shown = float64(lo)+10-f, lo+9-int(f)
		}
	}
	if shown < 1 {
		shown = 1
	}
	return exact, shown
}

// remaining returns the estimated time left (discharge) or to full (charge),
// or false if it can't tell yet.
func (e *estimator) remaining(r reading, now time.Time) (time.Duration, bool) {
	if e.stepSec == 0 || !e.tracked(r) {
		return 0, false
	}
	exact, _ := e.position(r, now)
	steps := exact / 10
	if e.charging {
		steps = (100 - exact) / 10
	}
	sec := steps * e.stepSec
	if sec < 60 {
		sec = 60
	}
	return time.Duration(sec) * time.Second, true
}

// shownPercent is the percentage to display for a reading.
func shownPercent(r reading, est, chg *estimator, now time.Time) int {
	switch r.state {
	case stateDischarging:
		_, p := est.position(r, now)
		return p
	case stateCharging:
		_, p := chg.position(r, now)
		return p
	case stateComplete:
		return 100
	}
	return r.percent
}

// formatLeft gives a compact h:mm, rounded to 5 minutes: "3:20", "0:45", "<0:05".
func formatLeft(d time.Duration) string {
	if d < 5*time.Minute {
		return "<0:05"
	}
	m := int((d + 150*time.Second) / (5 * time.Minute) * 5) // nearest 5 min
	return fmt.Sprintf("%d:%02d", m/60, m%60)
}
