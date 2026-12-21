//go:build windows

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"tinytools/chat-clean/core"
)

var version = "dev"

var initialPath string

const (
	appTitle     = "ChatClean 对话清洗"
	appID        = "ChatClean"
	wndClass     = "ChatCleanNativeWnd"
	timerID      = 1
	wmExportDone = 0x8001 // 后台 zip 写完，通知 UI 线程收尾
	wmBeat       = 0x8002 // 看门狗心跳
)

var (
	pSetWindowPos     = user32.NewProc("SetWindowPos")
	pDestroyWindow    = user32.NewProc("DestroyWindow")
	pKillTimer        = user32.NewProc("KillTimer")
	pSetTimer         = user32.NewProc("SetTimer")
	pGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
)

func main() {
	// 窗口的消息队列属于「创建它的那个系统线程」。Go 调度器会把 goroutine 换到别的线程上跑，
	// 一旦主 goroutine 被挪走，GetMessage 就在一个空队列上永远阻塞——界面还在，但点什么都没反应，
	// 标题变成「(未响应)」。这一行把消息循环焊死在主线程上，是这类卡死的根因。
	runtime.LockOSThread()

	for _, a := range os.Args[1:] {
		switch a {
		case "--version", "-v":
			msgBox(appTitle, appTitle+" v"+version)
			return
		case "--clean":
			if err := os.RemoveAll(dataDir()); err != nil {
				msgErr(appTitle, "清理失败，可能还有窗口开着：\n"+err.Error())
			} else {
				msgBox(appTitle, "缓存和日志已清理：\n"+dataDir())
			}
			return
		}
	}
	if len(os.Args) >= 4 && os.Args[1] == "--selftest" {
		runSelfTest(os.Args[2], os.Args[3])
		return
	}
	if len(os.Args) >= 4 && os.Args[1] == "--export" {
		runExport(os.Args[2], os.Args[3])
		return
	}
	if len(os.Args) >= 3 && os.Args[1] == "--shot" {
		runShot(os.Args[2])
		return
	}

	// 拖到 exe 上、或者「打开方式」传进来的文件，窗口起来就自动读
	for _, a := range os.Args[1:] {
		if st, err := os.Stat(a); err == nil && !st.IsDir() {
			initialPath = a
			break
		}
	}

	if !singleInstance() {
		if h, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(utf16p(wndClass))), 0); h != 0 {
			pShowWindow.Call(h, swRestore)
			pSetForegroundWnd.Call(h)
		}
		return
	}

	run()
}

// runExport 纯命令行导出：--export 对话.json 输出.zip
func runExport(in, out string) {
	raw, err := os.ReadFile(in)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读文件失败：%v\n", err)
		os.Exit(1)
	}
	o := core.Opts{Size: 3000, Min: 20, DropThink: true, Dedupe: true, Role: "all"}
	res, err := core.Analyze(string(raw), o)
	if err != nil {
		fmt.Fprintf(os.Stderr, "解析失败：%v\n", err)
		os.Exit(1)
	}
	if len(res.Chunks) == 0 {
		fmt.Fprintln(os.Stderr, "没有可用正文，未写出文件")
		os.Exit(1)
	}
	if err := core.WriteZip(out, res.Chunks); err != nil {
		fmt.Fprintf(os.Stderr, "写 zip 失败：%v\n", err)
		os.Exit(1)
	}
	fmt.Printf("ok %s chunks=%d total=%d\n", filepath.Base(out), len(res.Chunks), res.TotalChars)
}

func singleInstance() bool {
	h, _, err := pCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(utf16p("Local\\ChatCleanNative"))))
	if h == 0 {
		return true
	}
	if errno, ok := err.(syscall.Errno); ok && errno == 183 { // ERROR_ALREADY_EXISTS
		return false
	}
	return true
}

func run() {
	defer func() {
		if r := recover(); r != nil {
			logf("panic: %v", r)
			msgErr(appTitle, fmt.Sprintf("启动失败：%v\n日志：%s", r, logPath()))
		}
	}()
	logf("run start v%s args=%v", version, os.Args)
	rotateLog()
	startLogWriter()
	startSettingsWriter()
	hInst, _, _ := pGetModuleHandleW.Call(0)
	theApp = &app{}

	cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
	icon, _, _ := pLoadImageW.Call(hInst, 1, imageIcon, 0, 0, lrDefaultSize|lrShared)
	if icon == 0 {
		icon, _, _ = pLoadImageW.Call(0, 32512, imageIcon, 0, 0, lrDefaultSize|lrShared) // IDI_APPLICATION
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
		msgErr(appTitle, "窗口类注册失败："+err.Error())
		return
	}

	W, H := int32(1000), int32(780)
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	x := (int32(sw) - W) / 2
	y := (int32(sh) - H) / 2

	hwnd, _, err := pCreateWindowExW.Call(
		wsExAppWindow|wsExControlParent,
		uintptr(unsafe.Pointer(utf16p(wndClass))),
		uintptr(unsafe.Pointer(utf16p(appTitle))),
		wsOverlappedWindow|wsClipChildren,
		uintptr(x), uintptr(y), uintptr(W), uintptr(H),
		0, 0, hInst, 0)
	if hwnd == 0 {
		msgErr(appTitle, "窗口创建失败："+err.Error())
		return
	}
	logf("window created hwnd=%x", hwnd)
	pShowWindow.Call(hwnd, swShow)
	pUpdateWindow.Call(hwnd)

	var m msgStruct
	startWatchdog(hwnd)
	for {
		pumpBeat()
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		// Tab / Shift+Tab 在控件间移动焦点（不用 IsDialogMessage，它对普通窗口会卡死消息循环）
		if m.Message == wmKeyDown && m.WParam == vkTab {
			prev := uintptr(0)
			if st, _, _ := pGetKeyState.Call(vkShift); int32(st) < 0 {
				prev = 1
			}
			f, _, _ := pGetFocus.Call()
			n, _, _ := pGetNextDlgTabItem.Call(hwnd, f, prev)
			if n != 0 {
				pSetFocus.Call(n)
			}
			continue
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func wndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	a := theApp
	switch msg {
	case wmCreate:
		a.hwnd = hwnd
		a.create()
		return 0
	case wmSize:
		if a != nil {
			a.applyLayout()
			pInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case wmPaint:
		if a != nil {
			a.paint()
			return 0
		}
	case wmPrintClient:
		if a != nil {
			a.paintTo(uintptr(wParam))
			return 0
		}
	case wmEraseBkgnd:
		return 1
	case wmGetMinMaxInfo:
		if a == nil || a.scale <= 0 {
			r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
			return r
		}
		mmi := (*minMaxInfo)(unsafe.Pointer(lParam))
		minW, minH := a.designOuterSize()
		var wa rect // 高缩放下最小尺寸可能比屏幕还大，按工作区收一收
		if ok, _, _ := pSystemParametersInfo.Call(0x0030, 0, uintptr(unsafe.Pointer(&wa)), 0); ok != 0 {
			if lim := wa.w() - a.s(16); lim > a.s(560) && minW > lim {
				minW = lim
			}
			if lim := wa.h() - a.s(16); lim > a.s(460) && minH > lim {
				minH = lim
			}
		}
		mmi.PtMinTrackSize = point{minW, minH}
		return 0
	case wmDpiChanged:
		if a != nil {
			a.onDpiChanged(wParam, lParam)
		}
		return 0
	case wmSettingChange, wmDwmColorChanged:
		if a != nil && a.st.Theme == "system" && !a.modal {
			a.applyThemeRuntime(true)
		}
		return 0
	case wmCtlColorStatic:
		if a != nil {
			return a.onCtlColor(wParam, lParam, false)
		}
	case wmCtlColorEdit:
		if a != nil {
			return a.onCtlColor(wParam, lParam, true)
		}
	case wmCtlColorBtn:
		return a.brPanel
	case wmDrawItem:
		d := (*drawItemStruct)(unsafe.Pointer(lParam))
		a.onDrawItem(d)
		return 1
	case wmCommand:
		id := int(wParam & 0xFFFF)
		code := int((wParam >> 16) & 0xFFFF)
		if a != nil {
			// 点一下先记一笔，真卡死时 run.log 最后一行就是那个按钮
			if code == 0 { // 只记真正的点击，编辑框的 EN_CHANGE 太吵
				logAsync("click id=%d", id)
			}
			t0 := time.Now()
			a.onCommand(id, code)
			if d := time.Since(t0); d > 150*time.Millisecond {
				logAsync("cmd id=%d slow %dms", id, d.Milliseconds())
			}
		}
		return 0
	case wmExportDone:
		if a != nil {
			a.finishExport()
		}
		return 0
	case wmBeat: // 看门狗每秒塞一条，UI 线程能处理说明还活着
		pumpBeat()
		return 0
	case 0x0113: // WM_TIMER
		pKillTimer.Call(hwnd, timerRecompute)
		if a != nil {
			a.recompute()
		}
		return 0
	case wmDropFiles:
		n, _, _ := pDragQueryFileW.Call(wParam, 0xFFFFFFFF, 0, 0)
		if n > 0 {
			buf := make([]uint16, 1024)
			pDragQueryFileW.Call(wParam, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
			a.takeFile(syscall.UTF16ToString(buf))
		}
		pDragFinish.Call(wParam)
		return 0
	case wmClose:
		if a != nil {
			a.saveWindow()
		}
		pDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func ctlID(h uintptr) int {
	r, _, _ := pGetDlgCtrlID.Call(h)
	return int(r)
}

// ---------- 无界面自检（给自动化验证用） ----------

func runSelfTest(in, out string) {
	raw, err := os.ReadFile(in)
	if err != nil {
		os.WriteFile(out, []byte("error: "+err.Error()), 0644)
		return
	}
	res, err := core.Analyze(string(raw), core.Opts{Size: 3000, Min: 20, DropThink: true, Dedupe: true, Role: "all"})
	if err != nil {
		os.WriteFile(out, []byte("error: "+err.Error()), 0644)
		return
	}
	payload := map[string]any{
		"adapter": res.Adapter, "rows": res.Rows,
		"me": res.MeChars, "ai": res.AiChars, "think": res.ThinkChars,
		"dupChars": res.RemovedChars, "dupParas": res.RemovedParas,
		"chunks": len(res.Chunks), "total": res.TotalChars,
		"version": version,
	}
	b, _ := json.MarshalIndent(payload, "", "  ")
	os.WriteFile(out, b, 0644)
}

// ---------- 日志与目录 ----------

func dataDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.TempDir()
	}
	return filepath.Join(base, "TinyTools", appID)
}

func logPath() string { return filepath.Join(dataDir(), "run.log") }

func logf(format string, args ...any) {
	if err := os.MkdirAll(dataDir(), 0755); err != nil {
		return
	}
	f, err := os.OpenFile(logPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s ", nowStamp())
	fmt.Fprintf(f, format, args...)
	fmt.Fprintln(f)
}

func nowStamp() string { return time.Now().Format("2006-01-02 15:04:05") }
