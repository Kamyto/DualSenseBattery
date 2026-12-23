// SPDX-License-Identifier: Apache-2.0
// Left-click flyout (design "B v3"): 10-segment ring with the controller in
// the middle, then two lines: controller name and value. Drawn with GDI+,
// follows the Windows light/dark theme, closes on click outside or Esc.

package main

import (
	"math"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	gdiplus = windows.NewLazySystemDLL("gdiplus.dll")
	gdi32   = windows.NewLazySystemDLL("gdi32.dll")
	dwmapi  = windows.NewLazySystemDLL("dwmapi.dll")

	pGdiplusStartup                        = gdiplus.NewProc("GdiplusStartup")
	pGdipCreateBitmapFromScan0             = gdiplus.NewProc("GdipCreateBitmapFromScan0")
	pGdipGetImageGraphicsContext           = gdiplus.NewProc("GdipGetImageGraphicsContext")
	pGdipDisposeImage                      = gdiplus.NewProc("GdipDisposeImage")
	pGdipDeleteGraphics                    = gdiplus.NewProc("GdipDeleteGraphics")
	pGdipFlush                             = gdiplus.NewProc("GdipFlush")
	pGdipSetSmoothingMode                  = gdiplus.NewProc("GdipSetSmoothingMode")
	pGdipSetPixelOffsetMode                = gdiplus.NewProc("GdipSetPixelOffsetMode")
	pGdipSetTextRenderingHint              = gdiplus.NewProc("GdipSetTextRenderingHint")
	pGdipGraphicsClear                     = gdiplus.NewProc("GdipGraphicsClear")
	pGdipCreatePen1                        = gdiplus.NewProc("GdipCreatePen1")
	pGdipSetPenStartCap                    = gdiplus.NewProc("GdipSetPenStartCap")
	pGdipSetPenEndCap                      = gdiplus.NewProc("GdipSetPenEndCap")
	pGdipSetPenLineJoin                    = gdiplus.NewProc("GdipSetPenLineJoin")
	pGdipDeletePen                         = gdiplus.NewProc("GdipDeletePen")
	pGdipAddPathArc                        = gdiplus.NewProc("GdipAddPathArc")
	pGdipGetGenericFontFamilySansSerif     = gdiplus.NewProc("GdipGetGenericFontFamilySansSerif")
	pGdipCreateSolidFill                   = gdiplus.NewProc("GdipCreateSolidFill")
	pGdipDeleteBrush                       = gdiplus.NewProc("GdipDeleteBrush")
	pGdipCreatePath                        = gdiplus.NewProc("GdipCreatePath")
	pGdipDeletePath                        = gdiplus.NewProc("GdipDeletePath")
	pGdipStartPathFigure                   = gdiplus.NewProc("GdipStartPathFigure")
	pGdipClosePathFigure                   = gdiplus.NewProc("GdipClosePathFigure")
	pGdipAddPathLine                       = gdiplus.NewProc("GdipAddPathLine")
	pGdipAddPathBezier                     = gdiplus.NewProc("GdipAddPathBezier")
	pGdipFillPath                          = gdiplus.NewProc("GdipFillPath")
	pGdipDrawPath                          = gdiplus.NewProc("GdipDrawPath")
	pGdipFillEllipse                       = gdiplus.NewProc("GdipFillEllipse")
	pGdipFillRectangle                     = gdiplus.NewProc("GdipFillRectangle")
	pGdipCreateFontFamilyFromName          = gdiplus.NewProc("GdipCreateFontFamilyFromName")
	pGdipCreateFont                        = gdiplus.NewProc("GdipCreateFont")
	pGdipDeleteFont                        = gdiplus.NewProc("GdipDeleteFont")
	pGdipDeleteFontFamily                  = gdiplus.NewProc("GdipDeleteFontFamily")
	pGdipDeleteStringFormat                = gdiplus.NewProc("GdipDeleteStringFormat")
	pGdipStringFormatGetGenericTypographic = gdiplus.NewProc("GdipStringFormatGetGenericTypographic")
	pGdipCloneStringFormat                 = gdiplus.NewProc("GdipCloneStringFormat")
	pGdipSetStringFormatFlags              = gdiplus.NewProc("GdipSetStringFormatFlags")
	pGdipDrawString                        = gdiplus.NewProc("GdipDrawString")
	pGdipMeasureString                     = gdiplus.NewProc("GdipMeasureString")

	pCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	pCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	pSelectObject       = gdi32.NewProc("SelectObject")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pDeleteDC           = gdi32.NewProc("DeleteDC")
	pBitBlt             = gdi32.NewProc("BitBlt")
	pGetDeviceCaps      = gdi32.NewProc("GetDeviceCaps")

	pBeginPaint             = user32.NewProc("BeginPaint")
	pEndPaint               = user32.NewProc("EndPaint")
	pInvalidateRect         = user32.NewProc("InvalidateRect")
	pShowWindow             = user32.NewProc("ShowWindow")
	pSetWindowPos           = user32.NewProc("SetWindowPos")
	pIsWindowVisible        = user32.NewProc("IsWindowVisible")
	pPostMessage            = user32.NewProc("PostMessageW")
	pGetDC                  = user32.NewProc("GetDC")
	pReleaseDC              = user32.NewProc("ReleaseDC")
	pMonitorFromPoint       = user32.NewProc("MonitorFromPoint")
	pGetMonitorInfoW        = user32.NewProc("GetMonitorInfoW")
	pSystemParametersInfoW  = user32.NewProc("SystemParametersInfoW")
	pShellNotifyIconGetRect = shell32.NewProc("Shell_NotifyIconGetRect")
	pDwmSetWindowAttribute  = dwmapi.NewProc("DwmSetWindowAttribute")
	pDwmFlush               = dwmapi.NewProc("DwmFlush")
	pFindWindowW            = user32.NewProc("FindWindowW")
	pSetWindowCompAttr      = user32.NewProc("SetWindowCompositionAttribute")
	pDwmExtendFrame         = dwmapi.NewProc("DwmExtendFrameIntoClientArea")
	pUpdateWindow           = user32.NewProc("UpdateWindow")
	pGetForegroundWindow    = user32.NewProc("GetForegroundWindow")
	pGetSysColor            = user32.NewProc("GetSysColor")
	pSetWinEventHook        = user32.NewProc("SetWinEventHook")
	pAttachThreadInput      = user32.NewProc("AttachThreadInput")
	pGetWindowThreadProcId  = user32.NewProc("GetWindowThreadProcessId")
	pBringWindowToTop       = user32.NewProc("BringWindowToTop")
	pGetDpiForMonitor       = windows.NewLazySystemDLL("shcore.dll").NewProc("GetDpiForMonitor")

	taskbarClass, _ = windows.UTF16PtrFromString("Shell_TrayWnd")
)

const (
	wmPaint      = 0x000F
	wmEraseBkgnd = 0x0014
	wmActivate   = 0x0006
	wmKeyDown    = 0x0100
	wmDpiChanged = 0x02E0
	wmLButtonUp  = 0x0202
	wmFlyRefresh = 0x8000 + 2 // WM_APP + 2: new data from the poller
	vkEscape     = 0x1B

	wsPopup        = 0x80000000
	wsExToolWindow = 0x00000080
	wsExTopmost    = 0x00000008
	swHide         = 0
	swpShowWindow  = 0x0040
	swpNoActivate  = 0x0010
	swpNoSize      = 0x0001
	swpNoMove      = 0x0002
	swpNoZOrder    = 0x0004
	hwndTopmost    = ^uintptr(0) // (HWND)-1

	pulsePeriod = 1600 * time.Millisecond

	// Size in 96-dpi pixels (from the design: 280 x 250 panel, 152 px ring).
	flyW, flyH           = 280, 250
	ringSize, ringTop    = 152, 18
	line1Mid, line2Mid   = 192, 219
	nameSize, valueSize  = 15, 20
	hangGap              = 6
	ringR, ringStroke    = 66, 12 // in the 168-unit ring box
	ringBox              = 168
	segGapDeg            = 5
	padWidth             = 58
	trackDarkA, trackLtA = 36, 43 // alpha of off segments: 0.14 white / 0.17 black
	errorAlpha           = 89     // 0.35
)

// What the flyout shows.
const (
	flyOff = iota
	flyDischarging
	flyCharging
	flyFull
	flyError
)

type flyState struct {
	kind    int
	pct     int
	name    string
	bt      bool
	left    time.Duration
	hasLeft bool
}

// flyout state. Only st is shared with the poller (under mu); the rest is
// used on the UI thread alone.
type flyout struct {
	mu   sync.Mutex
	st   flyState
	hwnd windows.Handle

	busy      bool    // an open/close animation is running
	acrylic   bool    // background is the Windows acrylic material
	dark      bool    // theme used for the current opening
	anim      bool    // Windows animations on (read at each opening)
	scale     float32 // DPI scale of the current opening
	sx, sy    int32   // hidden position (behind the taskbar / off screen)
	x, y      int32   // open position
	hiddenAt  time.Time
	start     time.Time   // pulse phase
	hc        bool        // Windows high contrast is on
	animating atomic.Bool // pulse loop running
	buf       backBuffer
}

// backBuffer is the off-screen bitmap the flyout is drawn into. It lives only
// while the flyout is open and is reused for every frame of the pulse.
type backBuffer struct {
	w, h          int32
	mem, bmp, old uintptr // GDI memory DC and its 32-bit DIB
	img, g        uintptr // GDI+ bitmap over the same pixels, and its graphics
}

func (b *backBuffer) ensure(hdc uintptr, w, h int32) bool {
	if b.g != 0 && b.w == w && b.h == h {
		return true
	}
	b.free()
	var bi struct {
		size                 uint32
		width, height        int32
		planes, bitCount     uint16
		compression, imgSize uint32
		xppm, yppm           int32
		clrUsed, clrImp      uint32
	}
	bi.size = uint32(unsafe.Sizeof(bi))
	bi.width, bi.height, bi.planes, bi.bitCount = w, -h, 1, 32 // top-down, with alpha
	var bits uintptr
	b.mem, _, _ = pCreateCompatibleDC.Call(hdc)
	b.bmp, _, _ = pCreateDIBSection.Call(b.mem, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if b.bmp == 0 {
		b.free()
		return false
	}
	b.old, _, _ = pSelectObject.Call(b.mem, b.bmp)
	pGdipCreateBitmapFromScan0.Call(uintptr(w), uintptr(h), uintptr(w*4), 0xE200B /*PixelFormat32bppPARGB*/, bits, uintptr(unsafe.Pointer(&b.img)))
	if b.img != 0 {
		pGdipGetImageGraphicsContext.Call(b.img, uintptr(unsafe.Pointer(&b.g)))
	}
	if b.g == 0 {
		b.free()
		return false
	}
	pGdipSetSmoothingMode.Call(b.g, 4 /*AntiAlias*/)
	pGdipSetPixelOffsetMode.Call(b.g, 4 /*Half*/)
	b.w, b.h = w, h
	return true
}

func (b *backBuffer) free() {
	if b.g != 0 {
		pGdipDeleteGraphics.Call(b.g)
	}
	if b.img != 0 {
		pGdipDisposeImage.Call(b.img)
	}
	if b.old != 0 {
		pSelectObject.Call(b.mem, b.old)
	}
	if b.bmp != 0 {
		pDeleteObject.Call(b.bmp)
	}
	if b.mem != 0 {
		pDeleteDC.Call(b.mem)
	}
	*b = backBuffer{}
}

var fly = &flyout{st: flyState{kind: flyOff, name: "DualSense"}}

// Colors from the design (dark theme = base palette; light theme = a bit darker).
var levelDark = [5]uint32{0xE8262B, 0xF47B20, 0xFBBC14, 0x43B02A, 0x2E8BFF}
var levelLight = [5]uint32{0xC82125, 0xD26A1C, 0xC99610, 0x3A9724, 0x2878DB}

type flyTheme struct {
	panel, text, sub, track uint32 // track includes alpha
	levels                  [5]uint32
}

// highContrast reports whether a Windows high contrast theme is on.
func highContrast() bool {
	hc := struct {
		size, flags uint32
		scheme      uintptr
	}{}
	hc.size = uint32(unsafe.Sizeof(hc))
	pSystemParametersInfoW.Call(0x0042 /*SPI_GETHIGHCONTRAST*/, uintptr(hc.size), uintptr(unsafe.Pointer(&hc)), 0)
	return hc.flags&1 != 0 // HCF_HIGHCONTRASTON
}

// sysColor turns a Windows system colour (0x00BBGGRR) into opaque ARGB.
func sysColor(index uintptr) uint32 {
	c, _, _ := pGetSysColor.Call(index)
	return 0xFF000000 | uint32(c&0xFF)<<16 | uint32(c&0xFF00) | uint32(c>>16&0xFF)
}

// themeOf picks the colours: high contrast uses the system's own colours only
// (one highlight colour for the ring), otherwise the light or dark set.
func themeOf(dark, hc bool) flyTheme {
	if hc {
		hl := sysColor(13 /*COLOR_HIGHLIGHT*/)
		return flyTheme{panel: sysColor(5 /*COLOR_WINDOW*/), text: sysColor(8 /*COLOR_WINDOWTEXT*/),
			sub: sysColor(8), track: sysColor(17 /*COLOR_GRAYTEXT*/), levels: [5]uint32{hl, hl, hl, hl, hl}}
	}
	return themeFor(dark)
}

func themeFor(dark bool) flyTheme {
	if dark {
		return flyTheme{panel: 0xFF2B2B2B, text: 0xFFFFFFFF, sub: 0xFFC8C8C8, track: trackDarkA<<24 | 0xFFFFFF, levels: levelDark}
	}
	return flyTheme{panel: 0xFFF9F9F9, text: 0xFF1A1A1A, sub: 0xFF5C5C5C, track: trackLtA << 24, levels: levelLight}
}

func argb(rgb uint32, a uint32) uint32 { return a<<24 | rgb&0xFFFFFF }

func f32(v float32) uintptr { return uintptr(math.Float32bits(v)) }

func gdipStart() bool {
	input := struct {
		Version  uint32
		Callback uintptr
		NoThread int32
		NoCodecs int32
	}{Version: 1}
	var token uintptr
	r, _, _ := pGdiplusStartup.Call(uintptr(unsafe.Pointer(&token)), uintptr(unsafe.Pointer(&input)), 0)
	return r == 0
}

// ---------- drawing helpers ----------

func brush(color uint32) uintptr {
	var b uintptr
	pGdipCreateSolidFill.Call(uintptr(color), uintptr(unsafe.Pointer(&b)))
	return b
}

type canvas struct {
	g     uintptr
	scale float32
}

func (c *canvas) px(v float32) float32 { return v * c.scale }

// arc draws one ring segment as a single filled shape (outer arc, rounded
// end, inner arc, rounded start), so translucent segments have no overlaps.
func (c *canvas) arc(color uint32, cx, cy, r, width, start, sweep float32) {
	ro, ri, hw := r+width/2, r-width/2, width/2
	end := start + sweep
	pt := func(rad, deg float32) (float32, float32) {
		a := float64(deg) * math.Pi / 180
		return cx + rad*float32(math.Cos(a)), cy + rad*float32(math.Sin(a))
	}
	var p uintptr
	pGdipCreatePath.Call(1, uintptr(unsafe.Pointer(&p)))
	pGdipAddPathArc.Call(p, f32(cx-ro), f32(cy-ro), f32(2*ro), f32(2*ro), f32(start), f32(sweep))
	ex, ey := pt(r, end)
	pGdipAddPathArc.Call(p, f32(ex-hw), f32(ey-hw), f32(width), f32(width), f32(end), f32(180))
	pGdipAddPathArc.Call(p, f32(cx-ri), f32(cy-ri), f32(2*ri), f32(2*ri), f32(end), f32(-sweep))
	sx, sy := pt(r, start)
	pGdipAddPathArc.Call(p, f32(sx-hw), f32(sy-hw), f32(width), f32(width), f32(start+180), f32(180))
	pGdipClosePathFigure.Call(p)
	b := brush(color)
	pGdipFillPath.Call(c.g, b, p)
	pGdipDeleteBrush.Call(b)
	pGdipDeletePath.Call(p)
}

type gpath struct{ p uintptr }

func newPath() *gpath {
	var p uintptr
	pGdipCreatePath.Call(1 /*FillModeWinding*/, uintptr(unsafe.Pointer(&p)))
	return &gpath{p}
}
func (p *gpath) line(x1, y1, x2, y2 float32) {
	pGdipAddPathLine.Call(p.p, f32(x1), f32(y1), f32(x2), f32(y2))
}
func (p *gpath) bezier(x1, y1, x2, y2, x3, y3, x4, y4 float32) {
	pGdipAddPathBezier.Call(p.p, f32(x1), f32(y1), f32(x2), f32(y2), f32(x3), f32(y3), f32(x4), f32(y4))
}
func (p *gpath) close()     { pGdipClosePathFigure.Call(p.p) }
func (p *gpath) newFigure() { pGdipStartPathFigure.Call(p.p) }
func (p *gpath) free()      { pGdipDeletePath.Call(p.p) }

// polyline adds connected straight segments; pts are pairs in a 16-unit icon box.
func (p *gpath) polyline(ox, oy, k float32, pts ...float32) {
	for i := 0; i+3 < len(pts); i += 2 {
		p.line(ox+pts[i]*k, oy+pts[i+1]*k, ox+pts[i+2]*k, oy+pts[i+3]*k)
	}
}

func (c *canvas) fill(p *gpath, color uint32) {
	b := brush(color)
	pGdipFillPath.Call(c.g, b, p.p)
	pGdipDeleteBrush.Call(b)
}

func (c *canvas) stroke(p *gpath, color uint32, width float32) {
	var pen uintptr
	pGdipCreatePen1.Call(uintptr(color), f32(width), 2, uintptr(unsafe.Pointer(&pen)))
	pGdipSetPenStartCap.Call(pen, 2)
	pGdipSetPenEndCap.Call(pen, 2)
	pGdipSetPenLineJoin.Call(pen, 2 /*LineJoinRound*/)
	pGdipDrawPath.Call(c.g, pen, p.p)
	pGdipDeletePen.Call(pen)
}

func (c *canvas) ellipse(color uint32, cx, cy, r float32) {
	b := brush(color)
	pGdipFillEllipse.Call(c.g, b, f32(cx-r), f32(cy-r), f32(2*r), f32(2*r))
	pGdipDeleteBrush.Call(b)
}

func (c *canvas) rect(color uint32, x, y, w, h float32) {
	b := brush(color)
	pGdipFillRectangle.Call(c.g, b, f32(x), f32(y), f32(w), f32(h))
	pGdipDeleteBrush.Call(b)
}

// controller silhouette, width w (px), top-left x, y.
func (c *canvas) controller(color uint32, x, y, w float32) {
	k := w / 104 // design viewBox: -2 -2 104 74
	X := func(v float32) float32 { return x + (v+2)*k }
	Y := func(v float32) float32 { return y + (v+2)*k }
	p := newPath()
	cx, cy := padStart[0], padStart[1]
	for _, s := range padCurves {
		p.bezier(X(cx), Y(cy), X(s[0]), Y(s[1]), X(s[2]), Y(s[3]), X(s[4]), Y(s[5]))
		cx, cy = s[4], s[5]
	}
	p.close()
	c.fill(p, color)
	p.free()
}

// Icons drawn in a 16-unit box at (x, y) with size px.
func (c *canvas) iconBluetooth(color uint32, x, y, size float32) {
	k := size / 16
	p := newPath()
	p.polyline(x, y, k, 4.5, 4.8, 11, 10.8, 8, 13.5, 8, 2.5, 11, 5.2, 4.5, 11.2)
	c.stroke(p, color, 1.4*k)
	p.free()
}

func (c *canvas) iconUSB(color uint32, x, y, size float32) {
	k := size / 16
	t := newPath() // arrow head
	t.polyline(x, y, k, 6.5, 3.6, 8, 1.2, 9.5, 3.6)
	t.close()
	c.fill(t, color)
	c.stroke(t, color, 0.6*k)
	t.free()
	p := newPath()
	p.polyline(x, y, k, 8, 3.2, 8, 12)
	p.newFigure()
	p.polyline(x, y, k, 8, 8.6, 4.8, 7, 4.8, 5.6)
	p.newFigure()
	p.polyline(x, y, k, 8, 10, 11.2, 8.4, 11.2, 7)
	c.stroke(p, color, 1.3*k)
	p.free()
	c.rect(color, x+3.8*k, y+3.8*k, 2*k, 2*k)
	c.ellipse(color, x+11.2*k, y+5.9*k, 1.1*k)
	c.ellipse(color, x+8*k, y+13.2*k, 1.7*k)
}

func (c *canvas) iconBolt(color uint32, x, y, size float32) {
	k := size / 16
	p := newPath()
	p.polyline(x, y, k, 9.4, 1.2, 3.6, 9.1, 7.4, 9.1, 6.4, 14.8, 12.4, 6.8, 8.6, 6.8)
	p.close()
	c.fill(p, color)
	c.stroke(p, color, 0.8*k)
	p.free()
}

// ---------- text ----------

type fonts struct {
	name, value uintptr
	format      uintptr
	scale       float32
}

var fontCache *fonts

func makeFont(families []string, size float32, style int) uintptr {
	var font uintptr
	for _, f := range families {
		name, _ := windows.UTF16PtrFromString(f)
		var fam uintptr
		if r, _, _ := pGdipCreateFontFamilyFromName.Call(uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&fam))); r != 0 {
			continue
		}
		r, _, _ := pGdipCreateFont.Call(fam, f32(size), 0, 2 /*UnitPixel*/, uintptr(unsafe.Pointer(&font)))
		pGdipDeleteFontFamily.Call(fam) // the font keeps what it needs
		if r == 0 {
			return font
		}
	}
	// None of the Segoe fonts: the system's default sans-serif.
	var fam uintptr
	pGdipGetGenericFontFamilySansSerif.Call(uintptr(unsafe.Pointer(&fam)))
	pGdipCreateFont.Call(fam, f32(size), uintptr(style), 2, uintptr(unsafe.Pointer(&font)))
	return font
}

func getFonts(scale float32) *fonts {
	if fontCache != nil && fontCache.scale == scale {
		return fontCache
	}
	if o := fontCache; o != nil { // DPI changed: drop the old sizes
		pGdipDeleteFont.Call(o.name)
		pGdipDeleteFont.Call(o.value)
		pGdipDeleteStringFormat.Call(o.format)
	}
	f := &fonts{scale: scale}
	f.name = makeFont([]string{"Segoe UI Variable Text", "Segoe UI"}, nameSize*scale, 0)
	f.value = makeFont([]string{"Segoe UI Variable Text Semibold", "Segoe UI Semibold"}, valueSize*scale, 1 /*bold*/)
	var generic uintptr
	pGdipStringFormatGetGenericTypographic.Call(uintptr(unsafe.Pointer(&generic)))
	pGdipCloneStringFormat.Call(generic, uintptr(unsafe.Pointer(&f.format)))
	pGdipSetStringFormatFlags.Call(f.format, 0x00000800|0x00001000) // MeasureTrailingSpaces | NoWrap
	fontCache = f
	return f
}

type rectF struct{ X, Y, W, H float32 }

func (c *canvas) measure(font, format uintptr, s string) (w, h float32) {
	u, _ := windows.UTF16FromString(s)
	layout := rectF{0, 0, 10000, 10000}
	var box rectF
	pGdipMeasureString.Call(c.g, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), font,
		uintptr(unsafe.Pointer(&layout)), format, uintptr(unsafe.Pointer(&box)), 0, 0)
	return box.W, box.H
}

// text draws s with its left edge at x (or centered on x when center is
// set), vertically centered on midY; it returns the left edge used.
func (c *canvas) text(font, format uintptr, s string, x, midY float32, color uint32, center bool) float32 {
	w, h := c.measure(font, format, s)
	if center {
		x -= w / 2
	}
	u, _ := windows.UTF16FromString(s)
	layout := rectF{x, midY - h/2, 10000, h}
	b := brush(color)
	pGdipDrawString.Call(c.g, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), font,
		uintptr(unsafe.Pointer(&layout)), format, b)
	pGdipDeleteBrush.Call(b)
	return x
}

// ---------- painting ----------

func pulseAlpha(now, start time.Time, anim bool) float64 {
	if !anim {
		return 0.6
	}
	t := now.Sub(start).Seconds() / pulsePeriod.Seconds()
	return 0.25 + 0.75*(0.5-0.5*math.Cos(2*math.Pi*t))
}

func animationsOn() bool {
	var on int32 = 1
	pSystemParametersInfoW.Call(0x1042 /*SPI_GETCLIENTAREAANIMATION*/, 0, uintptr(unsafe.Pointer(&on)), 0)
	return on != 0
}

// ringPlan returns, for each of the 10 segments, its color (with alpha), and
// whether the boundary segment pulses.
func ringPlan(st flyState, th flyTheme) (cols [10]uint32, pulseIdx int) {
	pulseIdx = -1
	for i := range cols {
		cols[i] = th.track
	}
	switch st.kind {
	case flyFull:
		for i := range cols {
			cols[i] = argb(th.levels[4], 255)
		}
	case flyError:
		for i := range cols {
			cols[i] = argb(th.levels[0], errorAlpha)
			if f := fly; f.hc {
				cols[i] = th.track // high contrast: no translucent colours
			}
		}
	case flyDischarging, flyCharging:
		// Blue is only for charging; in use the colour follows colorLevel.
		color := th.levels[4]
		if st.kind == flyDischarging {
			color = th.levels[colorLevel(st.pct)]
		}
		full := st.pct / 10
		for i := 0; i < full && i < 10; i++ {
			cols[i] = argb(color, 255)
		}
		if full < 10 {
			// The 10% step in progress (e.g. 70% = 70-79%) blinks: the one
			// draining in use, the one filling while charging.
			cols[full] = argb(color, 255)
			pulseIdx = full
		}
	}
	return
}

func (f *flyout) paint(hdc uintptr, st flyState, now time.Time) {
	scale := f.scale
	th := themeOf(f.dark, f.hc)
	w, h := int32(flyW*scale+0.5), int32(flyH*scale+0.5)
	if !f.buf.ensure(hdc, w, h) {
		return
	}
	g := f.buf.g
	if f.acrylic {
		// Left transparent, the acrylic background (blurred desktop + tint) shows through.
		pGdipSetTextRenderingHint.Call(g, 3 /*AntiAliasGridFit: ClearType needs an opaque background*/)
		pGdipGraphicsClear.Call(g, 0)
	} else {
		pGdipSetTextRenderingHint.Call(g, 5 /*ClearTypeGridFit*/)
		pGdipGraphicsClear.Call(g, uintptr(th.panel))
	}
	c := &canvas{g: g, scale: scale}

	// Ring: 10 rounded segments, clockwise from the top.
	k := float32(ringSize) / ringBox
	cx := c.px(flyW / 2)
	cy := c.px(ringTop + ringSize/2)
	r := c.px(ringR * k)
	sw := c.px(ringStroke * k)
	capDeg := float32((ringStroke / 2.0) / ringR * 180 / math.Pi)
	span := 36 - segGapDeg - 2*capDeg
	cols, pulseIdx := ringPlan(st, th)
	pa := pulseAlpha(now, f.start, f.anim)
	for i := 0; i < 10; i++ {
		col := cols[i]
		if i == pulseIdx {
			col = argb(col, uint32(255*pa))
		}
		a0 := float32(-90+i*36) + segGapDeg/2.0 + capDeg
		c.arc(col, cx, cy, r, sw, a0, span)
	}

	// Controller in the middle (gray when disconnected).
	padCol := th.text
	if st.kind == flyOff {
		padCol = th.sub
	}
	pw := c.px(padWidth)
	c.controller(padCol, cx-pw/2, cy-pw*74/104/2, pw)

	// Line 1: controller name, link icon hanging on the left (none when disconnected).
	fs := getFonts(scale)
	y1, y2 := c.px(line1Mid), c.px(line2Mid)
	left := c.text(fs.name, fs.format, st.name, cx, y1, th.sub, true)
	is := c.px(16)
	if st.kind != flyOff {
		ix := left - c.px(hangGap) - is
		if st.bt {
			c.iconBluetooth(th.sub, ix, y1-is/2, is)
		} else {
			c.iconUSB(th.sub, ix, y1-is/2, is)
		}
	}

	// Line 2: the value; tilde or bolt hangs on the left.
	value, hang := "", ""
	bolt := false
	switch st.kind {
	case flyOff:
		value = "Disconnected"
	case flyFull:
		value = "Fully Charged"
	case flyError:
		value = "Charging Error"
	case flyDischarging:
		if st.hasLeft {
			value, hang = formatLeft(st.left), "~ "
		} else {
			value = "~:~"
		}
	case flyCharging:
		bolt = true
		value = "Charging"
		if st.hasLeft {
			value = formatLeft(st.left)
		}
	}
	left = c.text(fs.value, fs.format, value, cx, y2, th.text, true)
	if hang != "" {
		hw, _ := c.measure(fs.value, fs.format, hang)
		c.text(fs.value, fs.format, hang, left-c.px(hangGap)-hw, y2, th.text, false)
	}
	if bolt {
		bs := c.px(18)
		c.iconBolt(th.text, left-c.px(hangGap)-bs, y2-bs/2, bs)
	}

	pGdipFlush.Call(g, 1 /*FlushIntentionSync*/)
	pBitBlt.Call(hdc, 0, 0, uintptr(w), uintptr(h), f.buf.mem, 0, 0, 0x00CC0020 /*SRCCOPY*/)
}

// ---------- window ----------

// monitorScale is the display scale of a monitor (the app is per-monitor DPI
// aware, so a monitor at 150% next to one at 100% gets a sharp panel).
func monitorScale(mon uintptr) float32 {
	var dx, dy uint32
	if r, _, _ := pGetDpiForMonitor.Call(mon, 0 /*MDT_EFFECTIVE_DPI*/, uintptr(unsafe.Pointer(&dx)), uintptr(unsafe.Pointer(&dy))); r == 0 && dx > 0 {
		return float32(dx) / 96
	}
	dc, _, _ := pGetDC.Call(0)
	dpi, _, _ := pGetDeviceCaps.Call(dc, 88 /*LOGPIXELSX*/)
	pReleaseDC.Call(0, dc)
	if dpi == 0 {
		dpi = 96
	}
	return float32(dpi) / 96
}

func flyoutProc(hwnd, umsg, wparam, lparam uintptr) uintptr {
	f := fly
	switch uint32(umsg) {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		var ps [72]byte // PAINTSTRUCT
		hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps[0])))
		f.mu.Lock()
		st := f.st
		f.mu.Unlock()
		f.paint(hdc, st, time.Now())
		pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps[0])))
		return 0
	case wmActivate:
		if wparam&0xFFFF == 0 { // WA_INACTIVE: clicked elsewhere
			f.hide()
		}
		return 0
	case wmKeyDown:
		if wparam == vkEscape {
			f.hide()
		}
		return 0
	case wmDpiChanged:
		return 0 // the size is set for the target monitor at each opening
	case wmFlyRefresh:
		if f.visible() {
			pInvalidateRect.Call(hwnd, 0, 0)
			f.updateTimer()
		}
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, umsg, wparam, lparam)
	return r
}

func (f *flyout) create(inst uintptr) {
	className := registerClass("DualSenseBatteryFlyout", flyoutProc, inst)
	h, _, _ := pCreateWindowExW.Call(wsExToolWindow|wsExTopmost, uintptr(unsafe.Pointer(className)), 0,
		wsPopup, 0, 0, 1, 1, 0, 0, inst, 0)
	f.hwnd = windows.Handle(h)
	if h != 0 {
		// Windows 11: rounded corners, border and shadow like the system flyouts.
		pref := int32(2) // DWMWCP_ROUND
		pDwmSetWindowAttribute.Call(h, 33 /*DWMWA_WINDOW_CORNER_PREFERENCE*/, uintptr(unsafe.Pointer(&pref)), 4)
		// The whole window uses the alpha of what we paint (for the acrylic).
		margins := [4]int32{-1, -1, -1, -1}
		pDwmExtendFrame.Call(h, uintptr(unsafe.Pointer(&margins)))
		// Close the panel as soon as another window becomes active (a game,
		// another app), like the Windows 11 panels: it never stays hidden behind.
		pSetWinEventHook.Call(3, 3 /*EVENT_SYSTEM_FOREGROUND*/, 0, windows.NewCallback(onForeground), 0, 0, 0 /*WINEVENT_OUTOFCONTEXT*/)
	}
}

// onForeground runs on the UI thread whenever the active window changes.
func onForeground(hook, event, hwnd, obj, child, thread, ms uintptr) uintptr {
	if f := fly; hwnd != uintptr(f.hwnd) && f.visible() && !f.busy {
		f.hide()
	}
	return 0
}

// activate makes the panel the active window. Windows may refuse a plain
// SetForegroundWindow when another app (a game) holds the focus; joining that
// app's input queue for a moment is the usual way around it.
func (f *flyout) activate() {
	h := uintptr(f.hwnd)
	pSetForegroundWindow.Call(h)
	if fg, _, _ := pGetForegroundWindow.Call(); fg == h || fg == 0 {
		return
	}
	fg, _, _ := pGetForegroundWindow.Call()
	other, _, _ := pGetWindowThreadProcId.Call(fg, 0)
	me := uintptr(windows.GetCurrentThreadId())
	pAttachThreadInput.Call(me, other, 1)
	pBringWindowToTop.Call(h)
	pSetForegroundWindow.Call(h)
	pAttachThreadInput.Call(me, other, 0)
}

// Acrylic tint, the same AudioMix uses to match the Windows 11 panels:
// dark #343434 at 55%, light #F3F3F3 at 82%.
const (
	tintDark  = 0x8C343434
	tintLight = 0xD1F3F3F3
)

// transparencyOn reports Windows' "Transparency effects" setting.
func transparencyOn() bool { return personalize("EnableTransparency") }

// applyBackground sets the acrylic (blurred, tinted) background, or a solid
// one when transparency effects are off in Windows.
func (f *flyout) applyBackground() {
	dark, acr, hc := darkTaskbar(), transparencyOn(), highContrast()
	f.hc = hc
	if hc {
		acr = false // high contrast: solid system colours only
	}
	// Acrylic through the accent policy, with the AudioMix tint. (The official
	// Windows 11 backdrop, DWMSBT_TRANSIENTWINDOW, came out flat grey on this
	// popup window, so it is not used.)
	tint := uint32(tintLight)
	if dark {
		tint = tintDark
	}
	// The accent wants the colour as ABGR; the tint is grey, so only alpha moves.
	accent := struct {
		state, flags int32
		color        uint32
		animID       int32
	}{0, 0, tint, 0}
	if acr {
		accent.state = 4 // ACCENT_ENABLE_ACRYLICBLURBEHIND
	}
	data := struct {
		attrib int32
		_      int32
		data   uintptr
		size   uintptr
	}{19 /*WCA_ACCENT_POLICY*/, 0, uintptr(unsafe.Pointer(&accent)), unsafe.Sizeof(accent)}
	r, _, _ := pSetWindowCompAttr.Call(uintptr(f.hwnd), uintptr(unsafe.Pointer(&data)))
	f.acrylic, f.dark = acr && r != 0, dark
}

// cloak hides the window from the screen while it stays "shown", so it can be
// fully drawn before it appears (no empty frame first).
func (f *flyout) cloak(on bool) {
	v := int32(0)
	if on {
		v = 1
	}
	pDwmSetWindowAttribute.Call(uintptr(f.hwnd), 13 /*DWMWA_CLOAK*/, uintptr(unsafe.Pointer(&v)), 4)
}

func (f *flyout) visible() bool {
	if f.hwnd == 0 {
		return false
	}
	r, _, _ := pIsWindowVisible.Call(uintptr(f.hwnd))
	return r != 0
}

func (f *flyout) hide() {
	if !f.visible() || f.busy {
		return
	}
	f.animating.Store(false)
	// Close like AudioMix: slide back behind the taskbar, accelerating.
	f.slide(f.x, f.y, f.sx, f.sy, closeTime, false)
	pShowWindow.Call(uintptr(f.hwnd), swHide)
	f.hiddenAt = time.Now()
	f.buf.free()
	go debug.FreeOSMemory() // give back what drawing used while open
}

type rect32 struct{ L, T, R, B int32 }

const (
	openTime  = 250 * time.Millisecond // slide in, slowing down at the end
	closeTime = 160 * time.Millisecond // slide out, speeding up
)

// slide moves the window from (x0,y0) to (x1,y1), one step per screen refresh
// (DwmFlush waits for the next frame, so it follows the monitor's real rate).
// The window stays just behind the taskbar in the Z order, so it appears to
// come out from behind it.
func (f *flyout) slide(x0, y0, x1, y1 int32, d time.Duration, open bool) {
	after := hwndTopmost
	if tb, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(taskbarClass)), 0); tb != 0 {
		after = tb
	}
	move := func(x, y int32) {
		pSetWindowPos.Call(uintptr(f.hwnd), after, uintptr(x), uintptr(y), 0, 0, swpNoSize|swpNoActivate)
		// Paint any part just come into view now: the loop below keeps the
		// message queue waiting until the slide is over.
		pUpdateWindow.Call(uintptr(f.hwnd))
	}
	if !f.anim {
		move(x1, y1)
		return
	}
	f.busy = true
	defer func() { f.busy = false }()
	start := time.Now()
	for {
		t := float64(time.Since(start)) / float64(d)
		if t >= 1 {
			break
		}
		e := t * t * t // close: ease-in
		if open {
			e = 1 - (1-t)*(1-t)*(1-t) // open: ease-out
		}
		move(x0+int32(float64(x1-x0)*e), y0+int32(float64(y1-y0)*e))
		pDwmFlush.Call()
	}
	move(x1, y1)
}

// toggle opens the flyout above the tray icon, or closes it.
func (f *flyout) toggle(t *tray) {
	if f.hwnd == 0 || f.busy {
		return
	}
	if f.visible() {
		f.hide()
		return
	}
	if time.Since(f.hiddenAt) < 300*time.Millisecond { // closed by this very click
		return
	}

	// Anchor: the tray icon, or the mouse if Windows can't tell.
	var icon rect32
	id := struct {
		Size uint32
		Wnd  windows.Handle
		ID   uint32
		GUID windows.GUID
	}{Wnd: t.hwnd, ID: 1}
	id.Size = uint32(unsafe.Sizeof(id))
	var ax, ay int32
	if r, _, _ := pShellNotifyIconGetRect.Call(uintptr(unsafe.Pointer(&id)), uintptr(unsafe.Pointer(&icon))); r == 0 {
		ax, ay = (icon.L+icon.R)/2, (icon.T+icon.B)/2
	} else {
		var pt point
		pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
		ax, ay = pt.X, pt.Y
	}
	mon, _, _ := pMonitorFromPoint.Call(uintptr(uint32(ax))|uintptr(uint32(ay))<<32, 2 /*NEAREST*/)
	mi := struct {
		Size    uint32
		Monitor rect32
		Work    rect32
		Flags   uint32
	}{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
	wa := mi.Work

	scale := monitorScale(mon)
	f.scale, f.anim = scale, animationsOn()
	w, h := int32(flyW*scale+0.5), int32(flyH*scale+0.5)
	margin := int32(12 * scale)

	clamp := func(v, lo, hi int32) int32 {
		if v > hi {
			v = hi
		}
		if v < lo {
			v = lo
		}
		return v
	}
	x := clamp(ax-w/2, wa.L+margin, wa.R-w-margin)
	y := clamp(ay-h/2, wa.T+margin, wa.B-h-margin)
	switch {
	case ay >= wa.B: // taskbar at the bottom (default)
		y = wa.B - h - margin
	case ay <= wa.T: // at the top
		y = wa.T + margin
	case ax <= wa.L: // on the left
		x = wa.L + margin
	case ax >= wa.R: // on the right
		x = wa.R - w - margin
	default: // icon in the overflow area: just above it
		y = clamp(ay-h-margin, wa.T+margin, wa.B-h-margin)
	}

	// Hidden position: just past the screen edge on the taskbar's side.
	mr := mi.Monitor
	sx, sy := x, mr.B // bottom (default)
	switch {
	case ay <= wa.T:
		sy = mr.T - h
	case ax <= wa.L:
		sx, sy = mr.L-w, y
	case ax >= wa.R:
		sx, sy = mr.R, y
	}
	f.x, f.y, f.sx, f.sy = x, y, sx, sy
	f.start = time.Now()
	// Draw it completely while cloaked (invisible) at its final place: off the
	// screen Windows would skip the drawing. Then move it to the hidden start,
	// reveal it, take the focus (so a click elsewhere closes it) and slide in.
	f.applyBackground()
	f.cloak(true)
	pSetWindowPos.Call(uintptr(f.hwnd), hwndTopmost, uintptr(x), uintptr(y), uintptr(w), uintptr(h), swpShowWindow|swpNoActivate)
	pInvalidateRect.Call(uintptr(f.hwnd), 0, 0)
	pUpdateWindow.Call(uintptr(f.hwnd))
	pSetWindowPos.Call(uintptr(f.hwnd), 0, uintptr(sx), uintptr(sy), 0, 0, swpNoSize|swpNoZOrder|swpNoActivate)
	pDwmFlush.Call()
	f.cloak(false)
	f.activate()
	f.slide(sx, sy, x, y, openTime, true)
	// Settled: always on top, above everything including the taskbar (like AudioMix).
	pSetWindowPos.Call(uintptr(f.hwnd), hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
	// A click elsewhere during the slide was ignored (busy): close now.
	if fg, _, _ := pGetForegroundWindow.Call(); fg != uintptr(f.hwnd) {
		f.hide()
		return
	}
	f.updateTimer()
}

// set stores what to show. Called by the poller (another thread): the redraw
// is left to the UI thread, which owns the window and its timer.
func (f *flyout) set(st flyState) {
	f.mu.Lock()
	f.st = st
	f.mu.Unlock()
	if f.hwnd != 0 {
		pPostMessage.Call(uintptr(f.hwnd), wmFlyRefresh, 0, 0)
	}
}

// refreshTheme follows a light/dark or transparency change while open.
func (f *flyout) refreshTheme() {
	if f.visible() && !f.busy {
		f.applyBackground()
		pInvalidateRect.Call(uintptr(f.hwnd), 0, 0)
	}
}

// updateTimer runs the pulse animation only while something pulses on screen.
// It redraws once per screen refresh (DwmFlush waits for the next frame), like
// the slide, instead of a fixed timer.
func (f *flyout) updateTimer() {
	f.mu.Lock()
	_, pulseIdx := ringPlan(f.st, themeFor(true))
	f.mu.Unlock()
	want := f.visible() && pulseIdx >= 0 && f.anim
	if want == f.animating.Load() {
		return
	}
	f.animating.Store(want)
	if want {
		go func() {
			for f.animating.Load() {
				t := time.Now()
				// DwmFlush returns at once when nothing is composed (a fullscreen game).
				if r, _, _ := pDwmFlush.Call(); r != 0 || time.Since(t) < time.Millisecond {
					time.Sleep(15 * time.Millisecond)
				}
				pInvalidateRect.Call(uintptr(f.hwnd), 0, 0)
			}
		}()
	}
}

var padStart = [2]float32{10.9, 69.3}
var padCurves = [][6]float32{
	{2.2, 68.2, -1.5, 58.4, 0.6, 41.9},
	{1.9, 31.1, 5.1, 19.9, 9.3, 11.2},
	{12.5, 4.6, 17.8, 0.7, 24.2, 0.1},
	{28.1, -0.2, 31.1, 0.7, 36.1, 3.8},
	{38, 5, 37.6, 4.9, 39.5, 4.8},
	{46, 4.3, 58.7, 4.4, 61.8, 4.8},
	{62.1, 4.9, 62.4, 4.7, 64.1, 3.7},
	{68.6, 0.9, 70.9, 0.1, 74.3, 0.1},
	{81.5, 0.1, 87.1, 3.9, 90.7, 11.2},
	{94.9, 19.9, 98.1, 31.1, 99.5, 42.4},
	{101.5, 59, 97.3, 69.2, 88.3, 69.2},
	{83.4, 69.2, 79.6, 65.4, 74.4, 55.3},
	{72.2, 51.1, 71.7, 50.4, 70.4, 49.6},
	{69.1, 48.8, 70.6, 48.8, 50, 48.8},
	{29.4, 48.8, 30.9, 48.8, 29.6, 49.6},
	{28.3, 50.4, 27.8, 51.1, 26.1, 54.4},
	{22.7, 60.9, 21.1, 63.4, 18.4, 66},
	{16.2, 68.2, 13.3, 69.6, 11.4, 69.4},
	{11.4, 69.3, 11.1, 69.3, 10.9, 69.3},
}
