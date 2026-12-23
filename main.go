// SPDX-License-Identifier: Apache-2.0
// Copyright 2025 the go-dualsense-battery authors
// DualSenseBattery: slimmed-down version with DualSense Edge support,
// low-battery notification, light/dark taskbar icons and a native Win32 tray.

package main

import (
	"embed"
	"errors"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"time"

	"github.com/sstallion/go-hid"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	// https://controllers.fandom.com/wiki/Sony_DualSense
	vendorID     = 0x054C
	pidDualSense = 0x0CE6
	pidEdge      = 0x0DF2

	// Battery moves in 10% steps over hours: no need to read it more often.
	intervalConnected = 10 * time.Second
	// While no controller is found, look again sooner so connecting shows up fast.
	intervalSearching = 3 * time.Second
	// Total time allowed for one read (includes the Bluetooth wake-up below).
	readWindow = 2 * time.Second

	// Notify once when the battery reaches this level while not charging.
	lowBatteryPercent = 10

	bufferSizeBT   = 78
	bufferSizeUSB  = 64
	offsetPowerUSB = 53
	offsetPowerBT  = 54
	reportIDUSB    = 0x01
	reportIDBT     = 0x31 // full Bluetooth report (has battery data)
	calibrationFR  = 0x05 // reading this feature report switches BT to the full report
	maxPowerLevel  = 0x0A

	stateDischarging = 0x00
	stateCharging    = 0x01
	stateComplete    = 0x02

	levels = 5 // icons per state: 0-20, 30-40, 50-60, 70-80, 90-100
)

// Square icons: one set for a light taskbar and one for a dark taskbar.
//
//go:embed assets/square/*/*.ico
var iconFS embed.FS

type iconSet struct {
	notConnected, alert, lowLarge windows.Handle
	discharging, charging         [levels]windows.Handle
}

func loadSet(theme string) *iconSet {
	small, large := smallIconSize(), largeIconSize()
	load := func(name string, size int) windows.Handle {
		b, err := iconFS.ReadFile("assets/square/" + theme + "/" + name + ".ico")
		if err != nil {
			return 0
		}
		return loadIcon(b, size)
	}
	s := &iconSet{
		notConnected: load("not_connected", small),
		alert:        load("alert", small),
		lowLarge:     load("not_charging_0", large),
	}
	for i := 0; i < levels; i++ {
		s.charging[i] = load(fmt.Sprintf("charging_%d", i), small)
	}
	// Blue is only for charging: in use, 90-100% shows the green icon.
	for i := 0; i < levels-1; i++ {
		s.discharging[i] = load(fmt.Sprintf("not_charging_%d", i), small)
	}
	s.discharging[levels-1] = s.discharging[levels-2]
	return s
}

// colorLevel picks the colour while in use (blue is only for charging), from
// the controller's 10% step, i.e. the ring segments: 1 red (0-9%), 2-3 orange
// (10-29%), 4-5 yellow (30-49%), 6-10 green (50-100%).
func colorLevel(percent int) int {
	switch level := percent / 10; {
	case level == 0:
		return 0
	case level <= 2:
		return 1
	case level <= 4:
		return 2
	default:
		return 3
	}
}

// personalize reads an on/off value of Windows' Personalize settings.
// Missing (older Windows) counts as on.
func personalize(name string) bool {
	k, err := registry.OpenKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return true
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue(name)
	return err != nil || v != 0
}

// darkTaskbar reports whether the taskbar uses the dark theme (the Windows default).
func darkTaskbar() bool { return !personalize("SystemUsesLightTheme") }

var lightSet, darkSet *iconSet

const settingsKey = `Software\DualSenseBattery`

func setFor(dark bool) *iconSet {
	if dark {
		return darkSet
	}
	return lightSet
}

func currentSet() *iconSet { return setFor(darkTaskbar()) }

func init() {
	// The tray window and its message loop must stay on one OS thread.
	runtime.LockOSThread()
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == childFlag {
		captureCrashes()
		runApp()
		return
	}

	// Only one copy at a time (avoids two icons if started twice).
	name, _ := windows.UTF16PtrFromString(`Local\DualSenseBatteryTray`)
	m, err := windows.CreateMutex(nil, false, name)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return
	}
	if m != 0 {
		defer windows.CloseHandle(m)
	}
	supervise()
}

// runApp is the real tray app (run by the supervisor as a child process).
func runApp() {
	// A tray app holds little data: collect garbage sooner to stay small.
	debug.SetGCPercent(25)
	lightSet, darkSet = loadSet("light"), loadSet("dark")

	runTray(currentSet().notConnected, "Not connected", func(t *tray) {
		stop := make(chan struct{})
		done := make(chan struct{})
		t.onExit = func() {
			close(stop)
			select {
			case <-done:
			case <-time.After(readWindow + time.Second):
			}
		}
		go poll(t, stop, done)
	})
}

type reading struct {
	ok      bool
	name    string
	percent int
	state   byte
	bt      bool // connected over Bluetooth (else USB)
}

// poll reads the controller periodically and updates the tray.
// All HID calls happen on this single, locked OS thread (the original app
// could crash at random when they hopped between threads).
func poll(t *tray, stop <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	runtime.LockOSThread()

	if err := hid.Init(); err != nil {
		t.Update(currentSet().alert, "HID error")
		return
	}
	defer hid.Exit()

	var last reading           // last good reading, shown while connected
	est := newEstimator(false) // time left
	chg := newEstimator(true)  // time to full
	lastName := loadLastName()
	misses := 0
	notified := false
	dark := darkTaskbar()

	// draw shows the current state with the icon set for the current theme.
	draw := func() {
		set := setFor(dark)
		if last.ok {
			show(t, last, set, est, chg)
		} else if misses >= 2 {
			t.Update(set.notConnected, "Not connected")
		}
		fly.set(flyStateFor(last, lastName, est, chg))
	}

	for {
		r := readController()
		interval := intervalConnected
		if r.ok {
			last, misses = r, 0
			est.observe(r, time.Now())
			chg.observe(r, time.Now())
			if r.name != lastName {
				lastName = r.name
				saveLastName(r.name)
			}
			pct := shownPercent(r, est, chg, time.Now())
			low := r.state == stateDischarging && pct <= lowBatteryPercent
			if low && !notified {
				set := setFor(dark)
				t.Notify(fmt.Sprintf("%s - %d%%", r.name, pct),
					"Low battery, please charge it.", set.lowLarge)
				notified = true
			} else if r.state != stateDischarging {
				notified = false // re-arm after charging
			}
		} else {
			misses++
			// One failed read is often a hiccup: only show "not connected" after two.
			if misses >= 2 {
				last = reading{}
				notified = false // next time it connects with a low battery, notify again
			}
			interval = intervalSearching
		}
		draw()

		// Wait for the next read; meanwhile follow light/dark theme changes at once.
		timer := time.NewTimer(interval)
	wait:
		for {
			select {
			case <-stop:
				timer.Stop()
				return
			case <-t.wake:
				// Theme changed in Windows: redraw with the other icon set.
				if d := darkTaskbar(); d != dark {
					dark = d
					draw()
				}
			case <-timer.C:
				break wait
			}
		}
	}
}

// flyStateFor turns the latest reading into what the left-click flyout shows.
func flyStateFor(r reading, lastName string, est, chg *estimator) flyState {
	if !r.ok {
		return flyState{kind: flyOff, name: lastName}
	}
	now := time.Now()
	st := flyState{name: r.name, pct: shownPercent(r, est, chg, now), bt: r.bt}
	switch r.state {
	case stateDischarging:
		st.kind = flyDischarging
		st.left, st.hasLeft = est.remaining(r, now)
	case stateCharging:
		st.kind = flyCharging
		st.left, st.hasLeft = chg.remaining(r, now)
	case stateComplete:
		st.kind = flyFull
	default:
		st.kind = flyError
	}
	return st
}

func loadLastName() string {
	if k, err := registry.OpenKey(registry.CURRENT_USER, settingsKey, registry.QUERY_VALUE); err == nil {
		defer k.Close()
		if v, _, err := k.GetStringValue("LastController"); err == nil && v != "" {
			return v
		}
	}
	return "DualSense"
}

func saveLastName(name string) {
	if k, _, err := registry.CreateKey(registry.CURRENT_USER, settingsKey, registry.SET_VALUE); err == nil {
		_ = k.SetStringValue("LastController", name)
		k.Close()
	}
}

func show(t *tray, r reading, set *iconSet, est, chg *estimator) {
	now := time.Now()
	pct := shownPercent(r, est, chg, now)
	idx := r.percent * levels / 101 // charging fill: 0-20, 30-40, 50-60, 70-80, 90-100
	switch r.state {
	case stateDischarging, stateComplete:
		// Two lines: device name, then the details.
		tip := fmt.Sprintf("%s\n%d%%", r.name, pct)
		if r.state == stateDischarging {
			if left, ok := est.remaining(r, now); ok {
				tip += " - " + formatLeft(left)
			} else {
				tip += " - --:--" // still measuring
			}
		}
		t.Update(set.discharging[colorLevel(r.percent)], tip)
	case stateCharging:
		t.Update(set.charging[idx], fmt.Sprintf("%s\n%d%% - Charging", r.name, pct))
	default:
		t.Update(set.alert, r.name+"\nCharging error")
	}
}

// openController returns the first DualSense Edge or DualSense found.
func openController() (*hid.Device, string) {
	if d, err := hid.OpenFirst(vendorID, pidEdge); err == nil {
		return d, "DualSense Edge"
	}
	if d, err := hid.OpenFirst(vendorID, pidDualSense); err == nil {
		return d, "DualSense"
	}
	return nil, ""
}

func readController() reading {
	d, name := openController()
	if d == nil {
		return reading{}
	}
	defer d.Close()

	info, err := d.GetDeviceInfo()
	if err != nil {
		return reading{}
	}
	bt := info.BusType == hid.BusBluetooth
	size, offset, wantID := bufferSizeUSB, offsetPowerUSB, byte(reportIDUSB)
	if bt {
		size, offset, wantID = bufferSizeBT, offsetPowerBT, byte(reportIDBT)
	}

	b := make([]byte, size)
	asked := false
	prev := -1 // battery byte of the previous valid report
	deadline := time.Now().Add(readWindow)
	for time.Now().Before(deadline) {
		n, err := d.ReadWithTimeout(b, 500*time.Millisecond)
		if err == nil && n > offset && b[0] == wantID {
			// Trust the value only when two reports in a row agree: guards
			// against a corrupted or half-initialized report.
			if int(b[offset]) == prev {
				rd := parse(b[offset], name)
				rd.bt = bt
				return rd
			}
			prev = int(b[offset])
			continue
		}
		if err != nil && !errors.Is(err, hid.ErrTimeout) {
			break // device went away
		}
		// Bluetooth starts in a short report without battery data (or sends
		// nothing while idle): ask once for the full report, then keep reading.
		if bt && !asked {
			f := make([]byte, 64)
			f[0] = calibrationFR
			_, _ = d.GetFeatureReport(f)
			asked = true
		}
	}
	if prev >= 0 {
		rd := parse(byte(prev), name) // only one report arrived in time: use it
		rd.bt = bt
		return rd
	}
	return reading{}
}

func parse(v byte, name string) reading {
	level := v & 0x0F
	state := v >> 4
	if state == stateComplete {
		level = maxPowerLevel
	}
	if level > maxPowerLevel {
		level = maxPowerLevel
	}
	percent := int(level) * 10
	if percent == 0 {
		// Level 0 means "somewhere between 0 and 9%": a working controller
		// is never at a true 0%, so show the middle of the range.
		percent = 5
	}
	return reading{ok: true, name: name, percent: percent, state: state}
}
