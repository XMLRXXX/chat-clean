//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")

	pRegisterClassExW   = user32.NewProc("RegisterClassExW")
	pCreateWindowExW    = user32.NewProc("CreateWindowExW")
	pDefWindowProcW     = user32.NewProc("DefWindowProcW")
	pShowWindow         = user32.NewProc("ShowWindow")
	pUpdateWindow       = user32.NewProc("UpdateWindow")
	pGetMessageW        = user32.NewProc("GetMessageW")
	pTranslateMessage   = user32.NewProc("TranslateMessage")
	pDispatchMessageW   = user32.NewProc("DispatchMessageW")
	pPostQuitMessage    = user32.NewProc("PostQuitMessage")
	pSendMessageW       = user32.NewProc("SendMessageW")
	pPostMessageW       = user32.NewProc("PostMessageW")
	pSetWindowTextW     = user32.NewProc("SetWindowTextW")
	pGetWindowTextW     = user32.NewProc("GetWindowTextW")
	pGetClientRect      = user32.NewProc("GetClientRect")
	pMoveWindow         = user32.NewProc("MoveWindow")
	pInvalidateRect     = user32.NewProc("InvalidateRect")
	pBeginPaint         = user32.NewProc("BeginPaint")
	pEndPaint           = user32.NewProc("EndPaint")
	pGetDC              = user32.NewProc("GetDC")
	pReleaseDC          = user32.NewProc("ReleaseDC")
	pLoadCursorW        = user32.NewProc("LoadCursorW")
	pLoadImageW         = user32.NewProc("LoadImageW")
	pSetCursor          = user32.NewProc("SetCursor")
	pGetSystemMetrics   = user32.NewProc("GetSystemMetrics")
	pMessageBoxW        = user32.NewProc("MessageBoxW")
	pDrawTextW          = user32.NewProc("DrawTextW")
	pFillRect           = user32.NewProc("FillRect")
	pGetDlgCtrlID       = user32.NewProc("GetDlgCtrlID")
	pEnableWindow       = user32.NewProc("EnableWindow")
	pSetFocus           = user32.NewProc("SetFocus")
	pDragAcceptFiles    = shell32.NewProc("DragAcceptFiles")
	pDragQueryFileW     = shell32.NewProc("DragQueryFileW")
	pDragFinish         = shell32.NewProc("DragFinish")
	pCreateMutexW       = kernel32.NewProc("CreateMutexW")
	pFindWindowW        = user32.NewProc("FindWindowW")
	pSetForegroundWnd   = user32.NewProc("SetForegroundWindow")
	pAdjustWindowRectEx = user32.NewProc("AdjustWindowRectEx")
	pGetFocus           = user32.NewProc("GetFocus")
	pGetNextDlgTabItem  = user32.NewProc("GetNextDlgTabItem")
	pGetDpiForWindow    = user32.NewProc("GetDpiForWindow")
	pGetKeyState        = user32.NewProc("GetKeyState")
	pSetBkColor         = gdi32.NewProc("SetBkColor")

	pCreateFontW      = gdi32.NewProc("CreateFontW")
	pSetBkMode        = gdi32.NewProc("SetBkMode")
	pSetTextColor     = gdi32.NewProc("SetTextColor")
	pCreateSolidBrush = gdi32.NewProc("CreateSolidBrush")
	pCreatePen        = gdi32.NewProc("CreatePen")
	pSelectObject     = gdi32.NewProc("SelectObject")
	pDeleteObject     = gdi32.NewProc("DeleteObject")
	pRoundRect        = gdi32.NewProc("RoundRect")

	pCommDlgExtendedError = comdlg32.NewProc("CommDlgExtendedError")
	pGetOpenFileNameW     = comdlg32.NewProc("GetOpenFileNameW")
	pGetSaveFileNameW     = comdlg32.NewProc("GetSaveFileNameW")

	pShellExecuteW = shell32.NewProc("ShellExecuteW")
)

const (
	wsOverlappedWindow = 0x00CF0000
	wsChild            = 0x40000000
	wsVisible          = 0x10000000
	wsVScroll          = 0x00200000
	wsClipChildren     = 0x02000000
	wsClipSiblings     = 0x04000000
	wsBorder           = 0x00800000
	wsExAppWindow      = 0x00040000
	wsExControlParent  = 0x00010000
	wsTabstop          = 0x00010000

	vkTab   = 0x09
	vkShift = 0x10

	bsOwnerDraw   = 0x0000000B
	esMultiline   = 0x00000004
	esAutoVScroll = 0x00000040
	esAutoHScroll = 0x00000080
	esReadOnly    = 0x00000800
	esNumber      = 0x00002000

	dtLeft        = 0x00000000
	dtCenter      = 0x00000001
	dtRight       = 0x00000002
	dtVCenter     = 0x00000004
	dtSingleLine  = 0x00000020
	dtWordBreak   = 0x00000010
	dtNoPrefix    = 0x00000800
	dtEndEllipsis = 0x00008000

	wmCreate         = 0x0001
	wmDestroy        = 0x0002
	wmSize           = 0x0005
	wmPaint          = 0x000F
	wmClose          = 0x0010
	wmQuit           = 0x0012
	wmEraseBkgnd     = 0x0014
	wmGetMinMaxInfo  = 0x0024
	wmDrawItem       = 0x002B
	wmSetFont        = 0x0030
	wmCommand        = 0x0111
	wmKeyDown        = 0x0100
	wmCtlColorEdit   = 0x0133
	wmCtlColorBtn    = 0x0135
	wmCtlColorStatic = 0x0138
	wmDropFiles      = 0x0233
	wmDpiChanged     = 0x02E0
	wmAppDone        = 0x8001

	swShow    = 5
	swRestore = 9

	idcArrow = 32512

	mbOK        = 0x00000000
	mbIconInfo  = 0x00000040
	mbIconError = 0x00000010

	ofnReadOnly        = 0x00000001
	ofnOverwritePrompt = 0x00000002
	ofnNoChangeDir     = 0x00000008
	ofnPathMustExist   = 0x00000800
	ofnFileMustExist   = 0x00001000
	ofnExplorer        = 0x00080000

	imageIcon     = 1
	lrShared      = 0x00008000
	lrDefaultSize = 0x00000040

	transparent = 1
)

type wndClassEx struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type rect struct{ Left, Top, Right, Bottom int32 }

func (r rect) w() int32 { return r.Right - r.Left }
func (r rect) h() int32 { return r.Bottom - r.Top }

type point struct{ X, Y int32 }

type msgStruct struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type paintStruct struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     rect
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type drawItemStruct struct {
	CtlType    uint32
	CtlID      uint32
	ItemID     uint32
	ItemAction uint32
	ItemState  uint32
	HwndItem   uintptr
	HDC        uintptr
	RcItem     rect
	ItemData   uintptr
}

type minMaxInfo struct {
	PtReserved     point
	PtMaxSize      point
	PtMaxPosition  point
	PtMinTrackSize point
	PtMaxTrackSize point
}

type openFileName struct {
	StructSize    uint32
	Owner         uintptr
	Instance      uintptr
	Filter        *uint16
	CustomFilter  *uint16
	MaxCustFilter uint32
	FilterIndex   uint32
	File          *uint16
	MaxFile       uint32
	FileTitle     *uint16
	MaxFileTitle  uint32
	InitialDir    *uint16
	Title         *uint16
	Flags         uint32
	FileOffset    uint16
	FileExtension uint16
	DefExtPtr     *uint16
	CustData      uintptr
	FnHook        uintptr
	TemplateName  *uint16
	PvReserved    uintptr
	DwReserved    uint32
	FlagsEx       uint32
}

func utf16p(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		return nil
	}
	return p
}

func rgb(r, g, b byte) uint32 {
	return uint32(r) | uint32(g)<<8 | uint32(b)<<16
}

func rgbHex(v uint32) uint32 {
	return rgb(byte(v>>16), byte(v>>8), byte(v))
}

func msgBox(title, text string) {
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(utf16p(text))), uintptr(unsafe.Pointer(utf16p(title))), mbOK|mbIconInfo)
}

func msgErr(title, text string) {
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(utf16p(text))), uintptr(unsafe.Pointer(utf16p(title))), mbOK|mbIconError)
}

func createFont(px int32, weight int32) uintptr {
	h, _, _ := pCreateFontW.Call(
		uintptr(-px), 0, 0, 0, uintptr(weight), 0, 0, 0,
		1,          // DEFAULT_CHARSET（中文才不乱码）
		0, 0, 5, 0, // CLEARTYPE_QUALITY
		uintptr(unsafe.Pointer(utf16p("Microsoft YaHei UI"))),
	)
	return h
}

type gfx struct {
	hdc   uintptr
	brush uintptr
	pen   uintptr
}

func (g *gfx) fillRect(r rect, color uint32) {
	br, _, _ := pCreateSolidBrush.Call(uintptr(color))
	pFillRect.Call(g.hdc, uintptr(unsafe.Pointer(&r)), br)
	pDeleteObject.Call(br)
}

func (g *gfx) roundRect(r rect, radius int32, fill, border uint32) {
	br, _, _ := pCreateSolidBrush.Call(uintptr(fill))
	pen, _, _ := pCreatePen.Call(0, 1, uintptr(border))
	oldB, _, _ := pSelectObject.Call(g.hdc, br)
	oldP, _, _ := pSelectObject.Call(g.hdc, pen)
	pRoundRect.Call(g.hdc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom),
		uintptr(radius*2), uintptr(radius*2))
	pSelectObject.Call(g.hdc, oldB)
	pSelectObject.Call(g.hdc, oldP)
	pDeleteObject.Call(br)
	pDeleteObject.Call(pen)
}

func (g *gfx) text(s string, r rect, font uintptr, color uint32, flags uint32) {
	old, _, _ := pSelectObject.Call(g.hdc, font)
	pSetBkMode.Call(g.hdc, transparent)
	pSetTextColor.Call(g.hdc, uintptr(color))
	u := syscall.StringToUTF16(s)
	pDrawTextW.Call(g.hdc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1),
		uintptr(unsafe.Pointer(&r)), uintptr(flags))
	pSelectObject.Call(g.hdc, old)
}
