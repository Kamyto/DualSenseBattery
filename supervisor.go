// SPDX-License-Identifier: Apache-2.0
// Supervisor: the program runs as two processes. The first one only watches
// the second (the real tray app) and starts it again if it dies unexpectedly.
// Crash details go to %LOCALAPPDATA%\DualSenseBattery\log.txt.

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	childFlag = "--run"
	// Give up if it keeps dying: more than this many restarts in the window.
	maxRestarts   = 5
	restartWindow = 10 * time.Minute
)

func openLog() *os.File {
	dir, err := os.UserCacheDir() // %LOCALAPPDATA%
	if err != nil {
		return nil
	}
	dir = filepath.Join(dir, "DualSenseBattery")
	_ = os.MkdirAll(dir, 0o755)
	path := filepath.Join(dir, "log.txt")
	if st, err := os.Stat(path); err == nil && st.Size() > 512*1024 {
		_ = os.Remove(path) // keep the log small
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil
	}
	return f
}

func logLine(f *os.File, format string, args ...any) {
	if f != nil {
		fmt.Fprintf(f, "%s  %s\r\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, args...))
	}
}

// killChildrenWithMe puts this process in a job that Windows closes when the
// supervisor exits, so the tray app never outlives it.
func killChildrenWithMe() {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return
	}
	var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		return
	}
	_ = windows.AssignProcessToJobObject(job, windows.CurrentProcess())
	// The job handle is kept open on purpose until this process ends.
}

// supervise runs the tray app as a child process and restarts it after a crash.
func supervise() {
	exe, err := os.Executable()
	if err != nil {
		runApp() // can't relaunch ourselves: just run directly
		return
	}
	killChildrenWithMe()
	f := openLog()
	var crashes []time.Time
	for {
		cmd := exec.Command(exe, childFlag)
		err := cmd.Run()
		if err == nil {
			return // closed from the menu
		}
		code := -1
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code = ee.ExitCode()
		}
		logLine(f, "tray app stopped unexpectedly (exit code %d, 0x%X): restarting", code, uint32(code))

		now := time.Now()
		crashes = append(crashes, now)
		for len(crashes) > 0 && now.Sub(crashes[0]) > restartWindow {
			crashes = crashes[1:]
		}
		if len(crashes) > maxRestarts {
			logLine(f, "too many restarts in %v: giving up", restartWindow)
			return
		}
		time.Sleep(2 * time.Second)
	}
}

// captureCrashes sends Go panics and fatal errors (normally invisible in a
// windowless program) to the log file.
func captureCrashes() {
	if f := openLog(); f != nil {
		logLine(f, "tray app started")
		_ = debug.SetCrashOutput(f, debug.CrashOptions{})
	}
}
