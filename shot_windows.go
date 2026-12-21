//go:build windows

package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"sort"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type shotBmpHeader struct {
	Size     uint32
	Width    int32
	Height   int32
	Planes   uint16
	BitCount uint16
	Compress uint32
	SizeImg  uint32
	XPPM     int32
	YPPM     int32
	ClrUsed  uint32
	ClrImp   uint32
}

type shotBmpInfo struct {
	Hdr    shotBmpHeader
	Colors [3]uint32
}

// runShot 是隐藏的离屏截图入口：--shot out.png
// 在屏幕外 (-32000,-32000) 创建真实窗口，让原生子控件一起绘制，再用 PrintWindow 抓客户区。
// 不激活窗口、不投屏到可见区域，不会抢焦点。可用环境变量：
//
//	CC_SHOT_PAGE=main|settings|help   页面（默认 main）
//	CC_SHOT_THEME=light|dark|system   覆盖主题（默认读 settings.json）
func runShot(path string) {
	shotMode = true
	hInst, _, _ := pGetModuleHandleW.Call(0)
	theApp = &app{}

	cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
	icon, _, _ := pLoadImageW.Call(hInst, 1, imageIcon, 0, 0, lrDefaultSize|lrShared)
	if icon == 0 {
		icon, _, _ = pLoadImageW.Call(0, 32512, imageIcon, 0, 0, lrDefaultSize|lrShared)
	}
	wc := wndClassEx{
		LpfnWndProc:   syscall.NewCallback(wndProc),
		HInstance:     hInst,
		HIcon:         icon,
		HCursor:       cursor,
		HbrBackground: 0,
		LpszClassName: utf16p(wndClass),
		HIconSm:       icon,
	}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	if r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		fmt.Fprintln(os.Stderr, "shot: register class:", err)
		os.Exit(1)
	}

	off := int32(-32000)
	hwnd, _, err := pCreateWindowExW.Call(
		wsExAppWindow|wsExControlParent,
		uintptr(unsafe.Pointer(utf16p(wndClass))),
		uintptr(unsafe.Pointer(utf16p(appTitle))),
		wsOverlappedWindow|wsClipChildren,
		uintptr(off), uintptr(off), 1000, 780,
		0, 0, hInst, 0)
	if hwnd == 0 {
		fmt.Fprintln(os.Stderr, "shot: create window:", err)
		os.Exit(1)
	}
	a := theApp
	if a == nil {
		fmt.Fprintln(os.Stderr, "shot: app not created")
		os.Exit(1)
	}

	switch strings.ToLower(strings.TrimSpace(os.Getenv("CC_SHOT_PAGE"))) {
	case "settings", "1":
		a.setPage(1)
	case "help", "2":
		a.setPage(2)
	default:
		a.setPage(0)
	}
	if f := strings.TrimSpace(os.Getenv("CC_SHOT_FILE")); f != "" {
		a.takeFile(f)
	}

	// 移出屏幕后以「不激活」方式显示，让 GDI 子控件完成布局与绘制。
	// 首帧字体/画刷/子控件创建较慢，给足 800ms 并持续泵消息，避免抓到画了一半的界面。
	pShowWindow.Call(hwnd, 4) // SW_SHOWNOACTIVATE
	pUpdateWindow.Call(hwnd)
	var m msgStruct
	deadline := time.Now().Add(800 * time.Millisecond)
	for time.Now().Before(deadline) {
		for {
			if r, _, _ := pPeekMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, 1); r == 0 {
				break
			}
			pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
		time.Sleep(12 * time.Millisecond)
	}
	pUpdateWindow.Call(hwnd)

	if err := captureWindowClient(hwnd, path); err != nil {
		fmt.Fprintln(os.Stderr, "shot:", err)
		pDestroyWindow.Call(hwnd)
		os.Exit(1)
	}
	pShowWindow.Call(hwnd, swHide)
	pDestroyWindow.Call(hwnd)
}

func captureWindowClient(hwnd uintptr, path string) error {
	var cr rect
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&cr)))
	Wc, Hc := cr.Right, cr.Bottom
	if Wc <= 0 || Hc <= 0 {
		return fmt.Errorf("empty client %dx%d", Wc, Hc)
	}
	screen, _, _ := pGetDC.Call(0)
	if screen == 0 {
		return fmt.Errorf("GetDC failed")
	}
	memDC, _, _ := pCreateCompatibleDC.Call(screen)
	pReleaseDC.Call(0, screen)
	if memDC == 0 {
		return fmt.Errorf("CreateCompatibleDC failed")
	}
	defer pDeleteDC.Call(memDC)

	bi := shotBmpInfo{}
	bi.Hdr.Size = uint32(unsafe.Sizeof(bi.Hdr))
	bi.Hdr.Width = Wc
	bi.Hdr.Height = -Hc // 自上而下
	bi.Hdr.Planes = 1
	bi.Hdr.BitCount = 32
	bi.Hdr.Compress = 0
	var bits unsafe.Pointer
	bmp, _, _ := pCreateDIBSection.Call(memDC, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		return fmt.Errorf("CreateDIBSection failed")
	}
	old, _, _ := pSelectObject.Call(memDC, bmp)
	defer func() {
		pSelectObject.Call(memDC, old)
		pDeleteObject.Call(bmp)
	}()

	// 不依赖 PrintWindow：BS_OWNERDRAW 按钮经 WM_PRINT 转发时不会触发父窗口的
	// WM_DRAWITEM，DeepSeek/PrintWindow 都会漏字或留白块。这里直接在内存 DC 上按真实
	// 绘制路径合成：先画整页自绘内容，再对可见子控件逐个调用 onDrawItem（自绘按钮）
	// 或转发 WM_PRINT（原生 EDIT/STATIC），坐标取自真实控件矩形。
	a := theApp
	if a == nil {
		return fmt.Errorf("app is nil")
	}
	a.paintTo(memDC)
	a.drawShotChildren(memDC)

	img := image.NewRGBA(image.Rect(0, 0, int(Wc), int(Hc)))
	src := unsafe.Slice((*uint32)(bits), int(Wc)*int(Hc))
	for y := 0; y < int(Hc); y++ {
		dstRow := y * img.Stride
		for x := 0; x < int(Wc); x++ {
			v := src[y*int(Wc)+x]
			i := dstRow + x*4
			img.Pix[i+0] = byte(v >> 16)
			img.Pix[i+1] = byte(v >> 8)
			img.Pix[i+2] = byte(v)
			img.Pix[i+3] = 255
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// isNativeShotControl 返回在截图合成时需要走系统 WM_PRINT 的控件（其余可见子控件都是
// BS_OWNERDRAW 按钮，直接调用 onDrawItem）。
func isNativeShotControl(id int) bool {
	switch id {
	case idSize, idMin, idPreview, idStatus, idSDir, idSNameBase, idSDefSize, idSDefMin:
		return true
	}
	return false
}

// drawShotChildren 把 a.ctl 中所有可见子控件画进 memDC（坐标已是物理像素）。
func (a *app) drawShotChildren(memDC uintptr) {
	if memDC == 0 || len(a.ctl) == 0 {
		return
	}
	var origin point
	pClientToScreen.Call(a.hwnd, uintptr(unsafe.Pointer(&origin)))
	ids := make([]int, 0, len(a.ctl))
	for id := range a.ctl {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		h := a.ctl[id]
		if h == 0 {
			continue
		}
		if vis, _, _ := pIsWindowVisible.Call(h); vis == 0 {
			continue
		}
		var wr rect
		if ok, _, _ := pGetWindowRect.Call(h, uintptr(unsafe.Pointer(&wr))); ok == 0 {
			continue
		}
		r := rect{wr.Left - origin.X, wr.Top - origin.Y, wr.Right - origin.X, wr.Bottom - origin.Y}
		if r.w() <= 0 || r.h() <= 0 {
			continue
		}
		if isNativeShotControl(id) {
			shotNativeControl(memDC, h, r)
			continue
		}
		d := drawItemStruct{CtlID: uint32(id), HwndItem: h, HDC: memDC, RcItem: r}
		a.onDrawItem(&d)
	}
}

// shotNativeControl 把原生 EDIT/STATIC 画到一张与控件同尺寸的临时位图（DC 原点在
// 控件左上角），再整块 BitBlt 回主位图。直接把主位图的视口原点挪到控件位置再转发
// WM_PRINT 时，STATIC 内部会再设置一次窗口原点，导致左上角残留一小块文字残影。
func shotNativeControl(memDC, h uintptr, r rect) {
	w, hh := int(r.w()), int(r.h())
	if w <= 0 || hh <= 0 {
		return
	}
	dc, _, _ := pCreateCompatibleDC.Call(memDC)
	if dc == 0 {
		return
	}
	defer pDeleteDC.Call(dc)
	bmp, _, _ := pCreateCompatibleBitmap.Call(memDC, uintptr(w), uintptr(hh))
	if bmp == 0 {
		return
	}
	old, _, _ := pSelectObject.Call(dc, bmp)
	pFillRect.Call(dc, uintptr(unsafe.Pointer(&rect{0, 0, int32(w), int32(hh)})), theApp.brPanel)
	pSendMessageW.Call(h, wmPrint, dc, 2|4|8) // PRF_NONCLIENT|PRF_CLIENT|PRF_ERASEBKGND
	pBitBlt.Call(memDC, uintptr(r.Left), uintptr(r.Top), uintptr(w), uintptr(hh), dc, 0, 0, 0x00CC0020)
	pSelectObject.Call(dc, old)
	pDeleteObject.Call(bmp)
}
