//go:build windows

package main

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"
	"log"
	"math"
	"syscall"
	"time"
	"unsafe"
)

const (
	wmPaint        = 0x000F
	wmClose        = 0x0010
	wmDestroy      = 0x0002
	wmEraseBkgnd   = 0x0014
	wmTimer        = 0x0113
	wmCommand      = 0x0111
	wmContextMenu  = 0x007B
	wmRButtonUp    = 0x0205
	wmApp          = 0x8000
	wmAppQuit      = wmApp + 1
	wmAppRestart   = wmApp + 2
	trayCallbackID = wmApp + 42
	wsPopup        = 0x80000000
	wsVisible      = 0x10000000
	swShow         = 5
	wsExLayered    = 0x00080000
	wsExToolWnd    = 0x00000080
	wsExTopmost    = 0x00000008
	ulwAlpha       = 0x00000002
	nimAdd         = 0x00000000
	nimModify      = 0x00000001
	nimDelete      = 0x00000002
	nimSetVersion  = 0x00000004
	nifMessage     = 0x00000001
	nifIcon        = 0x00000002
	nifTip         = 0x00000004
	nifShowTip     = 0x00000080
	mfSeparator    = 0x00000800
	tpmRightButton = 0x0002
	tpmBottomAlign = 0x0020
	iconSmall      = 16
	iconBig        = 32
	idMenuToggle   = 1001
	idMenuRestart  = 1002
	idMenuExit     = 1003
)

var (
	user32                   = syscall.NewLazyDLL("user32.dll")
	gdi32                    = syscall.NewLazyDLL("gdi32.dll")
	shell32                  = syscall.NewLazyDLL("shell32.dll")
	procRegisterClassExW     = user32.NewProc("RegisterClassExW")
	procCreateWindowExW      = user32.NewProc("CreateWindowExW")
	procDefWindowProcW       = user32.NewProc("DefWindowProcW")
	procDestroyWindow        = user32.NewProc("DestroyWindow")
	procShowWindow           = user32.NewProc("ShowWindow")
	procUpdateWindow         = user32.NewProc("UpdateWindow")
	procGetMessageW          = user32.NewProc("GetMessageW")
	procTranslateMessage     = user32.NewProc("TranslateMessage")
	procDispatchMessageW     = user32.NewProc("DispatchMessageW")
	procPostQuitMessage      = user32.NewProc("PostQuitMessage")
	procPostMessageW         = user32.NewProc("PostMessageW")
	procSetTimer             = user32.NewProc("SetTimer")
	procKillTimer            = user32.NewProc("KillTimer")
	procInvalidateRect       = user32.NewProc("InvalidateRect")
	procGetClientRect        = user32.NewProc("GetClientRect")
	procBeginPaint           = user32.NewProc("BeginPaint")
	procEndPaint             = user32.NewProc("EndPaint")
	procGetDC                = user32.NewProc("GetDC")
	procReleaseDC            = user32.NewProc("ReleaseDC")
	procSetProcessDPIAware   = user32.NewProc("SetProcessDPIAware")
	procSystemParametersInfo = user32.NewProc("SystemParametersInfoW")
	procLoadImageW           = user32.NewProc("LoadImageW")
	procLoadIconW            = user32.NewProc("LoadIconW")
	procLoadCursorW          = user32.NewProc("LoadCursorW")
	procMessageBoxW          = user32.NewProc("MessageBoxW")
	procSetForegroundWindow  = user32.NewProc("SetForegroundWindow")
	procGetCursorPos         = user32.NewProc("GetCursorPos")
	procCreatePopupMenu      = user32.NewProc("CreatePopupMenu")
	procAppendMenuW          = user32.NewProc("AppendMenuW")
	procTrackPopupMenu       = user32.NewProc("TrackPopupMenu")
	procDestroyMenu          = user32.NewProc("DestroyMenu")
	procUpdateLayeredWindow  = user32.NewProc("UpdateLayeredWindow")
	procStretchDIBits        = gdi32.NewProc("StretchDIBits")
	procDeleteObject         = gdi32.NewProc("DeleteObject")
	procGetDeviceCaps        = gdi32.NewProc("GetDeviceCaps")
	procSelectObject         = gdi32.NewProc("SelectObject")
	procCreateDIBSection     = gdi32.NewProc("CreateDIBSection")
	procCreateCompatDC       = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC             = gdi32.NewProc("DeleteDC")
	msimg32                  = syscall.NewLazyDLL("msimg32.dll")
	procAlphaBlend           = msimg32.NewProc("AlphaBlend")
	procShellNotifyIconW     = shell32.NewProc("Shell_NotifyIconW")
	makeSplashProc           = syscall.NewCallback(splashWndProc)
	makeTrayProc             = syscall.NewCallback(trayWndProc)
	splashState              *splashWindow
	activeTray               *tray
)

type winRect struct {
	Left, Top, Right, Bottom int32
}
type winPoint struct {
	X, Y int32
}
type winSize struct {
	CX, CY int32
}
type winMsg struct {
	Hwnd     uintptr
	Message  uint32
	WParam   uintptr
	LParam   uintptr
	Time     uint32
	Pt       winPoint
	LPrivate uint32
}
type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}
type paintStruct struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     winRect
	FRestore    int32
	FIncUpdate  int32
	RGBReserved [32]byte
}
type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}
type rgbQuad struct {
	Blue, Green, Red, Reserved byte
}
type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [1]rgbQuad
}
type notifyIconData struct {
	Size             uint32
	Wnd              uintptr
	ID               uint32
	Flags            uint32
	CallbackMessage  uint32
	Icon             uintptr
	Tip              [128]uint16
	State            uint32
	StateMask        uint32
	Info             [256]uint16
	TimeoutOrVersion uint32
	InfoTitle        [64]uint16
	InfoFlags        uint32
	GuidItem         syscall.GUID
	BalloonIcon      uintptr
}

func setDPIAware() {
	procSetProcessDPIAware.Call()
}
func messageBox(title, text string, flags uintptr) int {
	titlePtr, _ := syscall.UTF16PtrFromString(title)
	textPtr, _ := syscall.UTF16PtrFromString(text)
	ret, _, _ := procMessageBoxW.Call(
		0,
		uintptr(unsafe.Pointer(textPtr)),
		uintptr(unsafe.Pointer(titlePtr)),
		flags,
	)
	return int(ret)
}
func showError(title, text string) {
	messageBox(title, text, 0x00000010)
}
func loadAppIcon(size int) uintptr {
	if size <= 0 {
		size = iconBig
	}
	instance, _, _ := procGetModuleHandleW.Call(0)
	h, _, _ := procLoadImageW.Call(
		instance,
		1,
		1,
		uintptr(size),
		uintptr(size),
		0x8000,
	)
	if h == 0 {
		h, _, _ = procLoadIconW.Call(instance, 1)
	}
	if h == 0 {
		h, _, _ = procLoadIconW.Call(0, 32512)
	}
	return h
}
func registerWindowClass(name string, wndProc uintptr) error {
	instance, _, _ := procGetModuleHandleW.Call(0)
	className, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	class := wndClassEx{
		Size:       uint32(unsafe.Sizeof(wndClassEx{})),
		Style:      0x0001 | 0x0002,
		WndProc:    wndProc,
		Instance:   instance,
		Icon:       loadAppIcon(iconBig),
		Cursor:     loadCursor(32512),
		Background: 0,
		ClassName:  className,
		IconSm:     loadAppIcon(iconSmall),
	}
	atom, _, callErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&class)))
	if atom == 0 {
		if errno, ok := callErr.(syscall.Errno); ok && errno == 1410 {
			return nil
		}
		return callErr
	}
	return nil
}
func loadCursor(id uintptr) uintptr {
	cursor, _, _ := procLoadCursorW.Call(0, id)
	return cursor
}
func runMessageLoop() {
	var msg winMsg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			return
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}
func dpiScale() float64 {
	hdc, _, _ := procGetDC.Call(0)
	if hdc == 0 {
		return 1
	}
	dpi, _, _ := procGetDeviceCaps.Call(hdc, 88)
	procReleaseDC.Call(0, hdc)
	if dpi == 0 {
		return 1
	}
	scale := float64(dpi) / 96.0
	if scale < 1 {
		scale = 1
	}
	if scale > 1.5 {
		scale = 1.5
	}
	return scale
}

type splashWindow struct {
	hwnd      uintptr
	image     []byte
	imgW      int
	imgH      int
	base      []byte
	frame     []byte
	winW      int
	winH      int
	winX      int
	winY      int
	memDC     uintptr
	hbmp      uintptr
	screenDC  uintptr
	duration  time.Duration
	started   time.Time
	progress  float64
	finishing bool
}
type blendFunction struct {
	BlendOp             byte
	BlendFlags          byte
	SourceConstantAlpha byte
	AlphaFormat         byte
}

func pngToBGRA(data []byte) ([]byte, int, int, error) {
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, 0, 0, err
	}
	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(rgba, rgba.Bounds(), src, bounds.Min, draw.Src)
	bgra := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		srcRow := y * rgba.Stride
		dstRow := y * w * 4
		for x := 0; x < w; x++ {
			srcOff := srcRow + x*4
			dstOff := dstRow + x*4
			bgra[dstOff+0] = rgba.Pix[srcOff+2]
			bgra[dstOff+1] = rgba.Pix[srcOff+1]
			bgra[dstOff+2] = rgba.Pix[srcOff+0]
			bgra[dstOff+3] = 0xFF
		}
	}
	return bgra, w, h, nil
}
func showSplash(data []byte, duration time.Duration) error {
	bgra, w, h, err := pngToBGRA(data)
	if err != nil {
		return err
	}
	if duration <= 0 {
		duration = 2 * time.Second
	}
	if err := registerWindowClass("NFS13RPCSplash", makeSplashProc); err != nil {
		return err
	}
	instance, _, _ := procGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString("NFS13RPCSplash")
	title, _ := syscall.UTF16PtrFromString("NFS13RPC")
	winW, winH := w, h
	var work winRect
	procSystemParametersInfo.Call(0x0030, 0, uintptr(unsafe.Pointer(&work)), 0)
	workW := int(work.Right - work.Left)
	workH := int(work.Bottom - work.Top)
	if workW <= 0 || workH <= 0 {
		workW, workH = 1920, 1080
	}
	x := int(work.Left) + (workW-winW)/2
	y := int(work.Top) + (workH-winH)/2
	hwnd, _, callErr := procCreateWindowExW.Call(
		wsExLayered|wsExToolWnd|wsExTopmost,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		wsPopup,
		uintptr(x),
		uintptr(y),
		uintptr(winW),
		uintptr(winH),
		0,
		0,
		instance,
		0,
	)
	if hwnd == 0 {
		return callErr
	}
	screenDC, _, _ := procGetDC.Call(0)
	if screenDC == 0 {
		procDestroyWindow.Call(hwnd)
		return syscall.EINVAL
	}
	info := bitmapInfo{}
	info.Header.Size = uint32(unsafe.Sizeof(bitmapInfoHeader{}))
	info.Header.Width = int32(winW)
	info.Header.Height = -int32(winH)
	info.Header.Planes = 1
	info.Header.BitCount = 32
	var bits unsafe.Pointer
	hbmp, _, _ := procCreateDIBSection.Call(
		screenDC,
		uintptr(unsafe.Pointer(&info)),
		0,
		uintptr(unsafe.Pointer(&bits)),
		0,
		0,
	)
	if hbmp == 0 || bits == nil {
		procReleaseDC.Call(0, screenDC)
		procDestroyWindow.Call(hwnd)
		return syscall.EINVAL
	}
	memDC, _, _ := procCreateCompatDC.Call(screenDC)
	if memDC == 0 {
		procDeleteObject.Call(hbmp)
		procReleaseDC.Call(0, screenDC)
		procDestroyWindow.Call(hwnd)
		return syscall.EINVAL
	}
	oldBitmap, _, _ := procSelectObject.Call(memDC, hbmp)
	splashState = &splashWindow{
		hwnd:     hwnd,
		image:    bgra,
		imgW:     w,
		imgH:     h,
		winW:     winW,
		winH:     winH,
		winX:     x,
		winY:     y,
		memDC:    memDC,
		hbmp:     hbmp,
		screenDC: screenDC,
		duration: duration,
		started:  time.Now(),
	}
	splashState.frame = unsafe.Slice((*byte)(bits), winW*winH*4)
	splashState.base = make([]byte, winW*winH*4)
	splashState.renderBase()
	splashState.render()
	splashState.present()
	procShowWindow.Call(hwnd, swShow)
	procSetTimer.Call(hwnd, 1, 16, 0)
	runMessageLoop()
	procSelectObject.Call(memDC, oldBitmap)
	procDeleteDC.Call(memDC)
	procDeleteObject.Call(hbmp)
	procReleaseDC.Call(0, screenDC)
	splashState = nil
	return nil
}
func splashWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		return 0
	case wmTimer:
		if splashState != nil {
			splashState.onTimer(hwnd, wParam)
		}
		return 0
	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return ret
}
func (s *splashWindow) onTimer(hwnd uintptr, timerID uintptr) {
	switch timerID {
	case 1:
		if s.finishing {
			return
		}
		elapsed := time.Since(s.started)
		progress := float64(elapsed) / float64(s.duration)
		if progress > 1 {
			progress = 1
		}
		if progress != s.progress {
			s.progress = progress
			s.render()
			s.present()
		}
		if elapsed >= s.duration {
			s.finishing = true
			s.progress = 1
			s.render()
			s.present()
			procKillTimer.Call(hwnd, 1)
			procSetTimer.Call(hwnd, 2, 220, 0)
		}
	case 2:
		procKillTimer.Call(hwnd, 2)
		procDestroyWindow.Call(hwnd)
	}
}
func (s *splashWindow) renderBase() {
	radius := float64(s.winW) / 22
	if radius < 10 {
		radius = 10
	}
	if radius > 28 {
		radius = 28
	}
	w, h := float64(s.winW), float64(s.winH)
	for py := 0; py < s.winH; py++ {
		pyf := float64(py) + 0.5
		for px := 0; px < s.winW; px++ {
			cov := roundedRectCoverage(float64(px)+0.5, pyf, w, h, radius)
			if cov <= 0 {
				continue
			}
			off := (py*s.winW + px) * 4
			s.base[off+0] = byte(float64(s.image[off+0])*cov + 0.5)
			s.base[off+1] = byte(float64(s.image[off+1])*cov + 0.5)
			s.base[off+2] = byte(float64(s.image[off+2])*cov + 0.5)
			s.base[off+3] = byte(255*cov + 0.5)
		}
	}
}
func (s *splashWindow) render() {
	copy(s.frame, s.base)
	margin := s.winW / 11
	if margin < 20 {
		margin = 20
	}
	barH := s.winH / 30
	if barH < 12 {
		barH = 12
	}
	if barH > 32 {
		barH = 32
	}
	barW := s.winW - 2*margin
	if barW < 20 {
		barW = s.winW - 20
		margin = 10
	}
	y := s.winH - margin - barH
	radius := float64(barH) / 2
	if radius < 2 {
		radius = 2
	}
	s.blendRoundRect(float64(margin), float64(y), float64(barW), float64(barH), radius, 0x30, 0x30, 0x30)
	fill := float64(barW) * s.progress
	if fill > 0 {
		if fill < 2*radius {
			fill = 2 * radius
		}
		if fill > float64(barW) {
			fill = float64(barW)
		}
		s.blendRoundRect(float64(margin), float64(y), fill, float64(barH), radius, 0xFF, 0xFF, 0xFF)
	}
}
func (s *splashWindow) blendRoundRect(x0, y0, w, h, radius float64, r, g, b byte) {
	if w <= 0 || h <= 0 {
		return
	}
	left := int(math.Floor(x0))
	top := int(math.Floor(y0))
	right := int(math.Ceil(x0 + w))
	bottom := int(math.Ceil(y0 + h))
	if left < 0 {
		left = 0
	}
	if top < 0 {
		top = 0
	}
	if right > s.winW {
		right = s.winW
	}
	if bottom > s.winH {
		bottom = s.winH
	}
	sr, sg, sb := float64(r), float64(g), float64(b)
	for py := top; py < bottom; py++ {
		localY := float64(py) + 0.5 - y0
		for px := left; px < right; px++ {
			localX := float64(px) + 0.5 - x0
			cov := roundedRectCoverage(localX, localY, w, h, radius)
			if cov <= 0 {
				continue
			}
			inv := 1 - cov
			off := (py*s.winW + px) * 4
			s.frame[off+0] = byte(sb*cov + float64(s.frame[off+0])*inv + 0.5)
			s.frame[off+1] = byte(sg*cov + float64(s.frame[off+1])*inv + 0.5)
			s.frame[off+2] = byte(sr*cov + float64(s.frame[off+2])*inv + 0.5)
			s.frame[off+3] = byte(255*cov + float64(s.frame[off+3])*inv + 0.5)
		}
	}
}
func (s *splashWindow) present() {
	var dst winPoint
	dst.X, dst.Y = int32(s.winX), int32(s.winY)
	var src winPoint
	var size winSize
	size.CX, size.CY = int32(s.winW), int32(s.winH)
	fn := blendFunction{SourceConstantAlpha: 255, AlphaFormat: 1}
	procUpdateLayeredWindow.Call(
		s.hwnd,
		s.screenDC,
		uintptr(unsafe.Pointer(&dst)),
		uintptr(unsafe.Pointer(&size)),
		s.memDC,
		uintptr(unsafe.Pointer(&src)),
		0,
		uintptr(unsafe.Pointer(&fn)),
		ulwAlpha,
	)
}
func roundedRectCoverage(px, py, w, h, radius float64) float64 {
	halfW, halfH := w/2, h/2
	rr := radius
	if rr > halfW {
		rr = halfW
	}
	if rr > halfH {
		rr = halfH
	}
	dx := math.Abs(px-halfW) - (halfW - rr)
	if dx < 0 {
		dx = 0
	}
	dy := math.Abs(py-halfH) - (halfH - rr)
	if dy < 0 {
		dy = 0
	}
	distance := math.Sqrt(dx*dx+dy*dy) - rr
	coverage := 0.5 - distance
	if coverage <= 0 {
		return 0
	}
	if coverage > 1 {
		return 1
	}
	return coverage
}

type tray struct {
	hwnd    uintptr
	nid     notifyIconData
	visible bool
	app     *app
}

func newTray(a *app) *tray {
	return &tray{app: a}
}
func (t *tray) add() error {
	if err := registerWindowClass("NFS13RPCTray", makeTrayProc); err != nil {
		return err
	}
	instance, _, _ := procGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString("NFS13RPCTray")
	title, _ := syscall.UTF16PtrFromString("NFS13RPC")
	hwnd, _, callErr := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		0, 0, 0, 0, 0,
		0, 0, instance, 0,
	)
	if hwnd == 0 {
		return callErr
	}
	t.hwnd = hwnd
	activeTray = t
	t.nid = notifyIconData{
		Size:            uint32(unsafe.Sizeof(notifyIconData{})),
		Wnd:             hwnd,
		ID:              1,
		Flags:           nifMessage | nifIcon | nifTip | nifShowTip,
		CallbackMessage: trayCallbackID,
		Icon:            loadAppIcon(iconSmall),
	}
	copy(t.nid.Tip[:], syscall.StringToUTF16("NFS13RPC - Running"))
	ret, _, callErr := procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&t.nid)))
	if ret == 0 {
		log.Printf("Shell_NotifyIcon(NIM_ADD) failed: %v", callErr)
		return nil
	}
	t.visible = true
	version := t.nid
	version.TimeoutOrVersion = 4
	procShellNotifyIconW.Call(nimSetVersion, uintptr(unsafe.Pointer(&version)))
	return nil
}
func (t *tray) setTip(tip string) {
	t.nid.Tip = [128]uint16{}
	copy(t.nid.Tip[:], syscall.StringToUTF16(tip))
	if !t.visible {
		return
	}
	nid := t.nid
	nid.Flags = nifTip
	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
}
func (t *tray) remove() {
	if t.visible {
		procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&t.nid)))
		t.visible = false
	}
}
func (t *tray) showMenu() {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)
	label := "Disable"
	if !t.app.rpcEnabled.Load() {
		label = "Enable"
	}
	appendMenu(menu, 0, idMenuToggle, label)
	appendMenu(menu, mfSeparator, 0, "")
	appendMenu(menu, 0, idMenuRestart, "Restart")
	appendMenu(menu, 0, idMenuExit, "Exit")
	var pt winPoint
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(t.hwnd)
	procTrackPopupMenu.Call(
		menu,
		tpmRightButton|tpmBottomAlign,
		uintptr(pt.X),
		uintptr(pt.Y),
		0,
		t.hwnd,
		0,
	)
	procPostMessageW.Call(t.hwnd, 0, 0, 0)
}
func appendMenu(menu uintptr, flags uintptr, id uintptr, text string) {
	var textPtr *uint16
	if text != "" {
		textPtr, _ = syscall.UTF16PtrFromString(text)
	}
	procAppendMenuW.Call(menu, flags, id, uintptr(unsafe.Pointer(textPtr)))
}
func (t *tray) run() {
	runMessageLoop()
}
func trayWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case trayCallbackID:
		event := uint32(lParam & 0xFFFF)
		if event == wmContextMenu || event == wmRButtonUp {
			if activeTray != nil {
				activeTray.showMenu()
			}
		}
		return 0
	case wmCommand:
		if activeTray != nil {
			switch int(wParam & 0xFFFF) {
			case idMenuToggle:
				activeTray.app.toggleRPC()
			case idMenuRestart:
				activeTray.app.requestRestart()
			case idMenuExit:
				activeTray.app.requestQuit()
			}
		}
		return 0
	case wmAppQuit:
		if activeTray != nil {
			activeTray.app.finishQuit()
		}
		return 0
	case wmAppRestart:
		if activeTray != nil {
			activeTray.app.finishRestart()
		}
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return ret
}
