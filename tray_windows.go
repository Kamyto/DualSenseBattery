// SPDX-License-Identifier: Apache-2.0
// Minimal Win32 tray icon: icon + tooltip, right-click menu with Exit,
// balloon/toast notifications, re-adds itself if Explorer restarts.

package main

import (
	"encoding/binary"
	"os"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	pRegisterClassExW         = user32.NewProc("RegisterClassExW")
	pCreateWindowExW          = user32.NewProc("CreateWindowExW")
	pDefWindowProcW           = user32.NewProc("DefWindowProcW")
	pDestroyWindow            = user32.NewProc("DestroyWindow")
	pGetMessageW              = user32.NewProc("GetMessageW")
	pTranslateMessage         = user32.NewProc("TranslateMessage")
	pDispatchMessageW         = user32.NewProc("DispatchMessageW")
	pPostQuitMessage          = user32.NewProc("PostQuitMessage")
	pPostMessageW             = user32.NewProc("PostMessageW")
	pRegisterWindowMessageW   = user32.NewProc("RegisterWindowMessageW")
	pCreatePopupMenu          = user32.NewProc("CreatePopupMenu")
	pAppendMenuW              = user32.NewProc("AppendMenuW")
	pTrackPopupMenu           = user32.NewProc("TrackPopupMenu")
	pGetCursorPos             = user32.NewProc("GetCursorPos")
	pSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	pCreateIconFromResourceEx = user32.NewProc("CreateIconFromResourceEx")
	pGetSystemMetrics         = user32.NewProc("GetSystemMetrics")
	pShellNotifyIconW         = shell32.NewProc("Shell_NotifyIconW")
	pGetModuleHandleW         = kernel32.NewProc("GetModuleHandleW")
)

const (
	wmNull          = 0x0000
	wmDestroy       = 0x0002
	wmEndSession    = 0x0016
	wmClose         = 0x0010
	wmSettingChange = 0x001A
	wmContextMenu   = 0x007B
	wmRButtonUp     = 0x0205
	wmTrayCallback  = 0x8000 + 1 // WM_APP + 1

	nimAdd    = 0
	nimModify = 1
	nimDelete = 2

	nifMessage = 0x01
	nifIcon    = 0x02
	nifTip     = 0x04
	nifInfo    = 0x10

	niifUser      = 0x04
	niifLargeIcon = 0x20

	tpmRightButton = 0x0002
	tpmNoNotify    = 0x0080
	tpmReturnCmd   = 0x0100

	smCxIcon   = 11
	smCxSmIcon = 49

	cmdExit = 1
)

type point struct{ X, Y int32 }

type msg struct {
	Hwnd    windows.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Private uint32
}

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   windows.Handle
	Icon       windows.Handle
	Cursor     windows.Handle
	Background windows.Handle
	MenuName   *uint16
	ClassName  *uint16
	IconSm     windows.Handle
}

type notifyIconData struct {
	Size            uint32
	Wnd             windows.Handle
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            windows.Handle
	Tip             [128]uint16
	State           uint32
	StateMask       uint32
	Info            [256]uint16
	Version         uint32
	InfoTitle       [64]uint16
	InfoFlags       uint32
	GUIDItem        windows.GUID
	BalloonIcon     windows.Handle
}

type tray struct {
	mu             sync.Mutex
	hwnd           windows.Handle
	nid            notifyIconData
	menu           uintptr
	taskbarCreated uint32
	closed         bool
	added          bool // the icon is in the tray
	onExit         func()
	wake           chan struct{} // signalled when Windows settings (e.g. theme) change
}

var theTray = &tray{}

// copyUTF16 writes s into a fixed-size, NUL-terminated buffer, truncating if needed.
func copyUTF16(dst []uint16, s string) {
	u, _ := windows.UTF16FromString(s)
	if len(u) > len(dst) {
		u = u[:len(dst)]
		u[len(u)-1] = 0
	}
	for i := range dst {
		dst[i] = 0
	}
	copy(dst, u)
}

func smallIconSize() int {
	n, _, _ := pGetSystemMetrics.Call(smCxSmIcon)
	if n == 0 {
		return 16
	}
	return int(n)
}

func largeIconSize() int {
	n, _, _ := pGetSystemMetrics.Call(smCxIcon)
	if n == 0 {
		return 32
	}
	return int(n)
}

// loadIcon creates an HICON from .ico file bytes, picking the entry that best
// matches size (exact, else the smallest larger one, else the largest).
func loadIcon(ico []byte, size int) windows.Handle {
	if len(ico) < 6 {
		return 0
	}
	count := int(binary.LittleEndian.Uint16(ico[4:6]))
	if count == 0 || len(ico) < 6+16*count {
		return 0
	}
	best, bestW := -1, 0
	for i := 0; i < count; i++ {
		w := int(ico[6+16*i])
		if w == 0 {
			w = 256
		}
		if best == -1 || (bestW < size && w > bestW) || (w >= size && w < bestW) {
			best, bestW = i, w
		}
	}
	e := ico[6+16*best:]
	n := binary.LittleEndian.Uint32(e[8:12])
	off := binary.LittleEndian.Uint32(e[12:16])
	if n == 0 || uint64(off)+uint64(n) > uint64(len(ico)) {
		return 0
	}
	h, _, _ := pCreateIconFromResourceEx.Call(
		uintptr(unsafe.Pointer(&ico[off])), uintptr(n), 1, 0x00030000,
		uintptr(size), uintptr(size), 0)
	return windows.Handle(h)
}

func shellNotify(op uintptr, nid *notifyIconData) bool {
	r, _, _ := pShellNotifyIconW.Call(op, uintptr(unsafe.Pointer(nid)))
	return r != 0
}

// add (re-)creates the tray icon. Caller holds t.mu.
func (t *tray) add() bool {
	n := t.nid
	n.Flags = nifMessage | nifIcon | nifTip
	t.added = shellNotify(nimAdd, &n)
	return t.added
}

// Update sets the tray icon and tooltip. Safe to call from any goroutine.
func (t *tray) Update(icon windows.Handle, tip string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return
	}
	var newTip [128]uint16
	copyUTF16(newTip[:], tip)
	if t.added && icon == t.nid.Icon && newTip == t.nid.Tip {
		return // nothing changed: spare Explorer the update
	}
	t.nid.Icon, t.nid.Tip = icon, newTip
	n := t.nid
	n.Flags = nifIcon | nifTip
	if shellNotify(nimModify, &n) {
		t.added = true
	} else {
		t.add() // icon missing (e.g. added before Explorer was ready): add it again
	}
}

// Notify shows a Windows notification attached to the tray icon.
func (t *tray) Notify(title, text string, icon windows.Handle) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return
	}
	n := t.nid
	n.Flags = nifInfo
	copyUTF16(n.InfoTitle[:], title)
	copyUTF16(n.Info[:], text)
	n.InfoFlags = niifUser | niifLargeIcon
	n.BalloonIcon = icon
	shellNotify(nimModify, &n)
}

func (t *tray) showMenu() {
	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	// Required so the menu closes when clicking elsewhere.
	pSetForegroundWindow.Call(uintptr(t.hwnd))
	cmd, _, _ := pTrackPopupMenu.Call(t.menu, tpmRightButton|tpmReturnCmd|tpmNoNotify,
		uintptr(pt.X), uintptr(pt.Y), 0, uintptr(t.hwnd), 0)
	pPostMessageW.Call(uintptr(t.hwnd), wmNull, 0, 0)
	if cmd == cmdExit {
		t.quit()
	}
}

func (t *tray) quit() {
	fly.hide()
	t.mu.Lock()
	t.closed = true
	n := t.nid
	shellNotify(nimDelete, &n)
	t.mu.Unlock()
	if t.onExit != nil {
		t.onExit() // must not hold t.mu: the poller may be calling Update
	}
	pDestroyWindow.Call(uintptr(t.hwnd))
}

func wndProc(hwnd, umsg, wparam, lparam uintptr) uintptr {
	t := theTray
	switch uint32(umsg) {
	case wmTrayCallback:
		switch uint32(lparam) {
		case wmRButtonUp, wmContextMenu:
			fly.hide()
			t.showMenu()
		case wmLButtonUp:
			fly.toggle(t)
		}
		return 0
	case wmClose:
		// Sent by other programs ("close all windows" tools, cleaners, some
		// launchers). The default handling would silently quit the app:
		// only the Exit menu item may close it.
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	case wmEndSession:
		if wparam != 0 {
			// Windows is logging off or shutting down: leave cleanly (exit
			// code 0), so the supervisor doesn't restart the app meanwhile.
			n := t.nid
			shellNotify(nimDelete, &n)
			os.Exit(0)
		}
		return 0
	case wmSettingChange:
		if pFlushMenuThemes != 0 {
			syscallN(pFlushMenuThemes) // menus pick up a light/dark switch
		}
		fly.refreshTheme()
		// Light/dark theme may have changed: let the poller re-check (never block here).
		select {
		case t.wake <- struct{}{}:
		default:
		}
	}
	if t.taskbarCreated != 0 && uint32(umsg) == t.taskbarCreated {
		// Explorer restarted: the icon is gone, add it back.
		t.mu.Lock()
		if !t.closed {
			t.add()
		}
		t.mu.Unlock()
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, umsg, wparam, lparam)
	return r
}

// uxtheme exports (by ordinal only) that let classic Win32 menus follow the
// Windows dark/light app theme. Missing on old Windows: then menus stay light.
var pFlushMenuThemes uintptr

func enableDarkMenus() {
	h, err := windows.LoadLibraryEx("uxtheme.dll", 0, windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil {
		return
	}
	if setPreferredAppMode, err := windows.GetProcAddressByOrdinal(h, 135); err == nil {
		syscallN(setPreferredAppMode, 1) // 1 = AllowDark: follow the system setting
	}
	if flush, err := windows.GetProcAddressByOrdinal(h, 136); err == nil {
		pFlushMenuThemes = flush
		syscallN(flush)
	}
}

// runTray creates the hidden window and tray icon, calls start, and runs the
// message loop until Exit is chosen. Must be called from the main goroutine.
func runTray(icon windows.Handle, tip string, start func(t *tray)) {
	t := theTray
	t.wake = make(chan struct{}, 1)
	enableDarkMenus()
	inst, _, _ := pGetModuleHandleW.Call(0)

	className := registerClass("DualSenseBatteryTray", wndProc, inst)

	tbc, _ := windows.UTF16PtrFromString("TaskbarCreated")
	r, _, _ := pRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(tbc)))
	t.taskbarCreated = uint32(r)

	// A normal (never shown) window, not message-only: those miss TaskbarCreated.
	h, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(className)),
		0, 0, 0, 0, 0, 0, 0, inst, 0)
	if h == 0 {
		return
	}
	t.hwnd = windows.Handle(h)

	if gdipStart() {
		fly.create(inst)
	}

	t.menu, _, _ = pCreatePopupMenu.Call()
	exit, _ := windows.UTF16PtrFromString("Exit")
	pAppendMenuW.Call(t.menu, 0, cmdExit, uintptr(unsafe.Pointer(exit)))

	t.mu.Lock()
	t.nid.Size = uint32(unsafe.Sizeof(t.nid))
	t.nid.Wnd = t.hwnd
	t.nid.ID = 1
	t.nid.CallbackMessage = wmTrayCallback
	t.nid.Icon = icon
	copyUTF16(t.nid.Tip[:], tip)
	// At logon Explorer may not be ready yet: retry for a few seconds.
	for i := 0; i < 10 && !t.add(); i++ {
		time.Sleep(time.Second)
	}
	t.mu.Unlock()

	start(t)

	var m msg
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

// registerClass registers a window class for proc and returns its name.
func registerClass(name string, proc func(hwnd, umsg, wparam, lparam uintptr) uintptr, inst uintptr) *uint16 {
	className, _ := windows.UTF16PtrFromString(name)
	wc := wndClassEx{WndProc: windows.NewCallback(proc), Instance: windows.Handle(inst), ClassName: className}
	wc.Size = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	return className
}

func syscallN(fn uintptr, args ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(fn, args...)
	return r
}
