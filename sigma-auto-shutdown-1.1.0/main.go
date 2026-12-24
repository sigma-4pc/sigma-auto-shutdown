// Sigma Auto Shutdown 1.1.0 - native Win32 rebuild (no BAT wrapper).
// Schedules/cancels a system shutdown through the Windows API
// (InitiateShutdownW / AbortSystemShutdownW with SeShutdownPrivilege).
//
// Images are composited into the back buffer by pure Go code (see the
// render package) and the finished frame is blitted with BitBlt; GDI is
// used only for the text on top of that buffer.
package main

import (
	"runtime"
	"syscall"
	"unsafe"

	"sigmaautoshutdown/render"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")

	pRegisterClassExW  = user32.NewProc("RegisterClassExW")
	pCreateWindowExW   = user32.NewProc("CreateWindowExW")
	pDefWindowProcW    = user32.NewProc("DefWindowProcW")
	pShowWindow        = user32.NewProc("ShowWindow")
	pUpdateWindow      = user32.NewProc("UpdateWindow")
	pGetMessageW       = user32.NewProc("GetMessageW")
	pTranslateMessage  = user32.NewProc("TranslateMessage")
	pDispatchMessageW  = user32.NewProc("DispatchMessageW")
	pPostQuitMessage   = user32.NewProc("PostQuitMessage")
	pLoadCursorW       = user32.NewProc("LoadCursorW")
	pLoadImageW        = user32.NewProc("LoadImageW")
	pSetCursor         = user32.NewProc("SetCursor")
	pBeginPaint        = user32.NewProc("BeginPaint")
	pEndPaint          = user32.NewProc("EndPaint")
	pInvalidateRect    = user32.NewProc("InvalidateRect")
	pGetClientRect     = user32.NewProc("GetClientRect")
	pAdjustWindowRect  = user32.NewProc("AdjustWindowRect")
	pSendMessageW      = user32.NewProc("SendMessageW")
	pMessageBoxW       = user32.NewProc("MessageBoxW")
	pDestroyWindow     = user32.NewProc("DestroyWindow")
	pGetCursorPos      = user32.NewProc("GetCursorPos")
	pScreenToClient    = user32.NewProc("ScreenToClient")
	pTrackMouseEvent   = user32.NewProc("TrackMouseEvent")

	pCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	pCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	pSelectObject       = gdi32.NewProc("SelectObject")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pDeleteDC           = gdi32.NewProc("DeleteDC")
	pSetTextColor       = gdi32.NewProc("SetTextColor")
	pSetBkMode          = gdi32.NewProc("SetBkMode")
	pCreateFontW        = gdi32.NewProc("CreateFontW")
	pTextOutW           = gdi32.NewProc("TextOutW")
	pSetTextAlign       = gdi32.NewProc("SetTextAlign")
	pBitBlt             = gdi32.NewProc("BitBlt")

	pOpenProcessToken      = advapi32.NewProc("OpenProcessToken")
	pLookupPrivilegeValueW = advapi32.NewProc("LookupPrivilegeValueW")
	pAdjustTokenPrivileges = advapi32.NewProc("AdjustTokenPrivileges")
	pInitiateShutdownW     = advapi32.NewProc("InitiateShutdownW")
	pAbortSystemShutdownW  = advapi32.NewProc("AbortSystemShutdownW")

	pGetModuleHandleW  = kernel32.NewProc("GetModuleHandleW")
	pGetCurrentProcess = kernel32.NewProc("GetCurrentProcess")
	pCloseHandle       = kernel32.NewProc("CloseHandle")

	pInitCommonControlsEx = comctl32.NewProc("InitCommonControlsEx")
	pShellExecuteW        = shell32.NewProc("ShellExecuteW")
)

// ---------------------------------------------------------------- win32 types

type point struct{ X, Y int32 }
type rect struct{ Left, Top, Right, Bottom int32 }
type msg struct {
	Hwnd    syscall.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}
type wndClassEx struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     syscall.Handle
	HIcon         syscall.Handle
	HCursor       syscall.Handle
	HbrBackground syscall.Handle
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       syscall.Handle
}
type paintStruct struct {
	Hdc         syscall.Handle
	FErase      int32
	RcPaint     rect
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}
type bitmapInfoHeader struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}
type bitmapInfo struct {
	BmiHeader bitmapInfoHeader
	BmiColors [1]uint32
}
type toolInfoW struct {
	CbSize     uint32
	UFlags     uint32
	Hwnd       syscall.Handle
	UId        uintptr
	Rect       rect
	Hinst      syscall.Handle
	LpszText   *uint16
	LParam     uintptr
	LpReserved uintptr
}
type luid struct {
	LowPart  uint32
	HighPart int32
}
type luidAndAttributes struct {
	Luid       luid
	Attributes uint32
}
type tokenPrivileges struct {
	PrivilegeCount uint32
	Privileges     [1]luidAndAttributes
}
type initCommonControlsEx struct {
	DwSize uint32
	DwICC  uint32
}
type trackMouseEvent struct {
	CbSize      uint32
	DwFlags     uint32
	HwndTrack   syscall.Handle
	DwHoverTime uint32
}
type minMaxInfo struct {
	PtReserved     point
	PtMaxSize      point
	PtMaxPosition  point
	PtMinTrackSize point
	PtMaxTrackSize point
}

// ---------------------------------------------------------------- constants

const (
	wmDestroy       = 0x0002
	wmPaint         = 0x000F
	wmClose         = 0x0010
	wmEraseBkgnd    = 0x0014
	wmSetCursor     = 0x0020
	wmGetMinMaxInfo = 0x0024
	wmMouseMove     = 0x0200
	wmLButtonDown   = 0x0201
	wmLButtonUp     = 0x0202
	wmMouseLeave    = 0x02A3

	wsOverlappedWindow = 0x00CF0000
	wsThickFrame       = 0x00040000
	wsPopup            = 0x80000000
	wsExTopmost        = 0x00000008

	swShow         = 5
	cwUseDefault   = 0x80000000
	idcArrow       = 32512
	idcHand        = 32649
	imageIcon      = 1
	lrDefaultColor = 0

	ttsAlwaysTip      = 0x0001
	ttsNoPrefix       = 0x0002
	ttfSubclass       = 0x0010
	ttmAddTool        = 0x0400 + 50
	ttmActivate       = 0x0400 + 1
	ttmSetMaxTipWidth = 0x0400 + 37

	transparent = 1
	srccopy     = 0x00CC0020

	taLeft     = 0
	taCenter   = 6
	taBaseline = 24

	fwBold         = 700
	defaultCharset = 1
	outTTPPrecis   = 4
	clipDefault    = 2
	clearTypeQual  = 5

	tokenAdjustPrivileges = 0x0020
	tokenQuery            = 0x0008
	sePrivilegeEnabled    = 0x00000002

	shutdownForceOthers = 0x00000001
	shutdownForceSelf   = 0x00000002

	iccStandard = 0x0000FFFF
	tmeLeave    = 0x00000002

	mbIconError = 0x00000010
	mbIconWarning = 0x00000030

	clientW = render.Width
	clientH = render.Height
)

// ---------------------------------------------------------------- state

type backBuffer struct {
	dc   syscall.Handle
	bmp  syscall.Handle
	old  syscall.Handle
	bits []byte
	w, h int32
}

var (
	hInstance     syscall.Handle
	hWnd          syscall.Handle
	hTip          syscall.Handle
	back          *backBuffer
	fontLabel     syscall.Handle
	fontCancel    syscall.Handle
	fontTitle     syscall.Handle
	cursorHand    syscall.Handle
	hoverIdx      = -1
	pressIdx      = -1
	trackingLeave bool
	reportedErr   bool
)

func newBackBuffer(w, h int32) (*backBuffer, error) {
	dc, _, _ := pCreateCompatibleDC.Call(0)
	if dc == 0 {
		return nil, errString("CreateCompatibleDC failed")
	}
	bi := bitmapInfo{}
	bi.BmiHeader.BiSize = uint32(unsafe.Sizeof(bi.BmiHeader))
	bi.BmiHeader.BiWidth = w
	bi.BmiHeader.BiHeight = -h // top-down
	bi.BmiHeader.BiPlanes = 1
	bi.BmiHeader.BiBitCount = 32
	bi.BmiHeader.BiCompression = 0
	var bits unsafe.Pointer
	bmp, _, _ := pCreateDIBSection.Call(dc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		return nil, errString("CreateDIBSection failed")
	}
	old, _, _ := pSelectObject.Call(dc, bmp)
	if old == 0 {
		return nil, errString("SelectObject failed")
	}
	return &backBuffer{
		dc:   syscall.Handle(dc),
		bmp:  syscall.Handle(bmp),
		old:  syscall.Handle(old),
		bits: unsafe.Slice((*byte)(bits), int(w)*int(h)*4),
		w:    w,
		h:    h,
	}, nil
}

type errString string

func (e errString) Error() string { return string(e) }

// ---------------------------------------------------------------- painting

func drawText(hdc syscall.Handle, font syscall.Handle, s string, x, baseline int32, color uintptr, center bool) {
	pSelectObject.Call(uintptr(hdc), uintptr(font))
	pSetTextColor.Call(uintptr(hdc), color)
	align := uintptr(taLeft | taBaseline)
	if center {
		align = taCenter | taBaseline
	}
	pSetTextAlign.Call(uintptr(hdc), align)
	txt, err := syscall.UTF16FromString(s)
	if err != nil {
		return
	}
	pTextOutW.Call(uintptr(hdc), uintptr(x), uintptr(baseline), uintptr(unsafe.Pointer(&txt[0])), uintptr(len(txt)-1))
}

func paint(hdc syscall.Handle) {
	if back == nil {
		return
	}
	// 1. background and every image, composited by our own code
	if err := render.Frame(back.bits, clientW*4, clientW, clientH, hoverIdx, pressIdx); err != nil {
		reportOnce("تعذر رسم الواجهة: " + err.Error())
		return
	}
	// 2. text on top of the same buffer
	pSetBkMode.Call(uintptr(back.dc), transparent)
	for i := range render.Buttons {
		b := render.Buttons[i]
		if b.Label == "" {
			continue
		}
		font := fontLabel
		if b.Kind == render.KindRed {
			font = fontCancel
		}
		drawText(back.dc, font, b.Label, int32(b.X+b.W/2), int32(b.LabelBaseline()), 0x000000, true)
	}
	drawText(back.dc, fontTitle, "Sigma Auto Shutdown", render.TitleX, render.TitleBaseline, 0x00333333, false)

	// 3. blit the finished frame
	r, _, _ := pBitBlt.Call(uintptr(hdc), 0, 0, clientW, clientH, uintptr(back.dc), 0, 0, srccopy)
	if r == 0 {
		reportOnce("تعذر عرض الواجهة (BitBlt).")
	}
}

func reportOnce(text string) {
	if reportedErr {
		return
	}
	reportedErr = true
	showMessage(text, mbIconWarning)
}

func showMessage(text string, icon uintptr) {
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString("Sigma Auto Shutdown")
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), icon)
}

// ---------------------------------------------------------------- shutdown

func enableShutdownPrivilege() bool {
	h, _, _ := pGetCurrentProcess.Call()
	var tok syscall.Handle
	r, _, _ := pOpenProcessToken.Call(h, tokenAdjustPrivileges|tokenQuery, uintptr(unsafe.Pointer(&tok)))
	if r == 0 {
		return false
	}
	defer pCloseHandle.Call(uintptr(tok))
	name, _ := syscall.UTF16PtrFromString("SeShutdownPrivilege")
	var id luid
	r, _, _ = pLookupPrivilegeValueW.Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&id)))
	if r == 0 {
		return false
	}
	tp := tokenPrivileges{PrivilegeCount: 1}
	tp.Privileges[0].Luid = id
	tp.Privileges[0].Attributes = sePrivilegeEnabled
	r, _, _ = pAdjustTokenPrivileges.Call(uintptr(tok), 0, uintptr(unsafe.Pointer(&tp)), 0, 0, 0)
	return r != 0
}

func scheduleShutdown(seconds uint32, force bool) bool {
	if !enableShutdownPrivilege() {
		return false
	}
	empty, _ := syscall.UTF16PtrFromString("")
	var flags uintptr
	if force {
		flags = shutdownForceOthers | shutdownForceSelf
	}
	r, _, _ := pInitiateShutdownW.Call(0, uintptr(unsafe.Pointer(empty)), uintptr(seconds), flags, 0)
	return r != 0
}

func abortShutdown() bool {
	if !enableShutdownPrivilege() {
		return false
	}
	r, _, _ := pAbortSystemShutdownW.Call(0)
	return r != 0
}

func openURL(u string) {
	op, _ := syscall.UTF16PtrFromString("open")
	target, _ := syscall.UTF16PtrFromString(u)
	pShellExecuteW.Call(0, uintptr(unsafe.Pointer(op)), uintptr(unsafe.Pointer(target)), 0, 0, 1)
}

func runAction(i int) {
	b := render.Buttons[i]
	switch b.Action {
	case render.ActSchedule:
		if !scheduleShutdown(b.Seconds, false) {
			showMessage("Windows did not accept the shutdown request.", mbIconWarning)
		}
	case render.ActForce:
		if !scheduleShutdown(0, true) {
			showMessage("Windows did not accept the shutdown request.", mbIconWarning)
		}
	case render.ActAbort:
		abortShutdown()
	case render.ActOpenLink:
		openURL(b.URL)
	}
}

// ---------------------------------------------------------------- window proc

func hitTest(x, y int32) int {
	for i := range render.Buttons {
		b := render.Buttons[i]
		if x >= int32(b.X) && x < int32(b.X+b.W) && y >= int32(b.Y) && y < int32(b.Y+b.H) {
			return i
		}
	}
	return -1
}

func wndProc(h syscall.Handle, m uint32, w, l uintptr) uintptr {
	switch m {
	case wmPaint:
		var ps paintStruct
		hdc, _, _ := pBeginPaint.Call(uintptr(h), uintptr(unsafe.Pointer(&ps)))
		paint(syscall.Handle(hdc))
		pEndPaint.Call(uintptr(h), uintptr(unsafe.Pointer(&ps)))
		return 0
	case wmEraseBkgnd:
		return 1
	case wmMouseMove:
		x := int32(int16(l & 0xFFFF))
		y := int32(int16((l >> 16) & 0xFFFF))
		idx := hitTest(x, y)
		if idx != hoverIdx {
			hoverIdx = idx
			pInvalidateRect.Call(uintptr(h), 0, 0)
		}
		if !trackingLeave {
			tme := trackMouseEvent{CbSize: uint32(unsafe.Sizeof(trackMouseEvent{})), DwFlags: tmeLeave}
			pTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
			trackingLeave = true
		}
		return 0
	case wmMouseLeave:
		trackingLeave = false
		if hoverIdx != -1 {
			hoverIdx = -1
			pInvalidateRect.Call(uintptr(h), 0, 0)
		}
		return 0
	case wmLButtonDown:
		x := int32(int16(l & 0xFFFF))
		y := int32(int16((l >> 16) & 0xFFFF))
		idx := hitTest(x, y)
		if idx >= 0 {
			pressIdx = idx
			pInvalidateRect.Call(uintptr(h), 0, 0)
		}
		return 0
	case wmLButtonUp:
		x := int32(int16(l & 0xFFFF))
		y := int32(int16((l >> 16) & 0xFFFF))
		idx := hitTest(x, y)
		pressed := pressIdx
		pressIdx = -1
		pInvalidateRect.Call(uintptr(h), 0, 0)
		if idx >= 0 && idx == pressed {
			runAction(idx)
		}
		return 0
	case wmSetCursor:
		if l&0xFFFF == 1 { // HTCLIENT
			var pt point
			pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
			pScreenToClient.Call(uintptr(h), uintptr(unsafe.Pointer(&pt)))
			if hitTest(pt.X, pt.Y) >= 0 {
				pSetCursor.Call(uintptr(cursorHand))
			} else {
				arrow, _, _ := pLoadCursorW.Call(0, idcArrow)
				pSetCursor.Call(arrow)
			}
			return 1
		}
		return 0
	case wmGetMinMaxInfo:
		mmi := (*minMaxInfo)(unsafe.Pointer(l))
		var rc rect
		rc.Right = clientW
		rc.Bottom = clientH
		pAdjustWindowRect.Call(uintptr(unsafe.Pointer(&rc)), wsOverlappedWindow&^wsThickFrame, 0)
		ww := rc.Right - rc.Left
		hh := rc.Bottom - rc.Top
		mmi.PtMinTrackSize = point{ww, hh}
		mmi.PtMaxTrackSize = point{ww, hh}
		mmi.PtMaxSize = point{ww, hh}
		return 0
	case wmClose:
		pDestroyWindow.Call(uintptr(h))
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(uintptr(h), uintptr(m), w, l)
	return r
}

func createFont(height int32, face string) syscall.Handle {
	name, _ := syscall.UTF16PtrFromString(face)
	f, _, _ := pCreateFontW.Call(
		uintptr(uint32(height)), 0, 0, 0, fwBold, 0, 0, 0,
		defaultCharset, outTTPPrecis, clipDefault, clearTypeQual, 0,
		uintptr(unsafe.Pointer(name)))
	return syscall.Handle(f)
}

func setupTooltips() {
	cls, _ := syscall.UTF16PtrFromString("tooltips_class32")
	h, _, _ := pCreateWindowExW.Call(wsExTopmost, uintptr(unsafe.Pointer(cls)), 0,
		wsPopup|ttsAlwaysTip|ttsNoPrefix, 0, 0, 0, 0, uintptr(hWnd), 0, uintptr(hInstance), 0)
	if h == 0 {
		return
	}
	hTip = syscall.Handle(h)
	pSendMessageW.Call(uintptr(hTip), ttmSetMaxTipWidth, 0, 800)
	for i := range render.Buttons {
		b := render.Buttons[i]
		txt, _ := syscall.UTF16FromString(b.Tip)
		ti := toolInfoW{
			UFlags:   ttfSubclass,
			Hwnd:     hWnd,
			UId:      uintptr(i + 1),
			Rect:     rect{int32(b.X), int32(b.Y), int32(b.X + b.W), int32(b.Y + b.H)},
			Hinst:    hInstance,
			LpszText: &txt[0],
		}
		ti.CbSize = uint32(unsafe.Sizeof(ti))
		pSendMessageW.Call(uintptr(hTip), ttmAddTool, 0, uintptr(unsafe.Pointer(&ti)))
	}
	pSendMessageW.Call(uintptr(hTip), ttmActivate, 1, 0)
}

func main() {
	runtime.LockOSThread()

	icc := initCommonControlsEx{DwSize: uint32(unsafe.Sizeof(initCommonControlsEx{})), DwICC: iccStandard}
	pInitCommonControlsEx.Call(uintptr(unsafe.Pointer(&icc)))

	hm, _, _ := pGetModuleHandleW.Call(0)
	hInstance = syscall.Handle(hm)

	if err := render.Load(); err != nil {
		showMessage("تعذر تحميل صور الواجهة: "+err.Error(), mbIconError)
		return
	}

	var err error
	back, err = newBackBuffer(clientW, clientH)
	if err != nil {
		showMessage("تعذر تجهيز مساحة الرسم: "+err.Error(), mbIconError)
		return
	}

	fontLabel = createFont(-21, "Verdana")
	fontCancel = createFont(-22, "Verdana")
	fontTitle = createFont(-25, "Calibri")

	ch, _, _ := pLoadCursorW.Call(0, idcHand)
	cursorHand = syscall.Handle(ch)
	arrow, _, _ := pLoadCursorW.Call(0, idcArrow)

	className, _ := syscall.UTF16PtrFromString("SigmaAutoShutdownWnd")
	title, _ := syscall.UTF16PtrFromString("Sigma Auto Shutdown")
	icon, _, _ := pLoadImageW.Call(uintptr(hInstance), 1, imageIcon, 32, 32, lrDefaultColor)
	iconSm, _, _ := pLoadImageW.Call(uintptr(hInstance), 1, imageIcon, 16, 16, lrDefaultColor)

	wc := wndClassEx{
		Style:         0x0002 | 0x0001, // CS_HREDRAW | CS_VREDRAW
		LpfnWndProc:   syscall.NewCallback(wndProc),
		HInstance:     hInstance,
		HIcon:         syscall.Handle(icon),
		HCursor:       syscall.Handle(arrow),
		HbrBackground: 0,
		LpszClassName: className,
		HIconSm:       syscall.Handle(iconSm),
	}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	if r, _, _ := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		showMessage("تعذر إنشاء نافذة البرنامج (RegisterClassEx).", mbIconError)
		return
	}

	rc := rect{0, 0, clientW, clientH}
	style := uintptr(wsOverlappedWindow &^ wsThickFrame)
	pAdjustWindowRect.Call(uintptr(unsafe.Pointer(&rc)), style, 0)
	ww := rc.Right - rc.Left
	hh := rc.Bottom - rc.Top

	h, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(title)),
		style, cwUseDefault, cwUseDefault, uintptr(ww), uintptr(hh), 0, 0, uintptr(hInstance), 0)
	if h == 0 {
		showMessage("تعذر إنشاء نافذة البرنامج (CreateWindowEx).", mbIconError)
		return
	}
	hWnd = syscall.Handle(h)

	setupTooltips()

	pShowWindow.Call(h, swShow)
	pUpdateWindow.Call(h)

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
