//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows/registry"
)

var (
	u32         = syscall.NewLazyDLL("user32.dll")
	pMessageBox = u32.NewProc("MessageBoxW")
)

func messageBox(title, text string) {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	pMessageBox.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x10)
}

func dataDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.TempDir()
	}
	d := filepath.Join(base, "TinyTools", appID)
	_ = os.MkdirAll(d, 0o755)
	return d
}

func logPath() string { return filepath.Join(dataDir(), "run.log") }

func logf(format string, a ...any) {
	line := fmt.Sprintf("%s  %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, a...))
	if f, err := os.OpenFile(logPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		_, _ = f.WriteString(line)
		_ = f.Close()
	}
}

func runUI(url string) {
	logf("ui start, url=%s", url)

	// 兜底：10 秒内页面一次都没被请求，说明窗口没真正渲染，交给默认浏览器
	go func() {
		time.Sleep(10 * time.Second)
		if idleFor() >= 9*time.Second {
			logf("no page request in 10s, opening default browser")
			openDefault(url)
		}
	}()

	if !hasWebView2() {
		logf("webview2 runtime not found, fallback")
		runEdgeApp(url)
		return
	}

	winW, winH := windowSize()
	logf("creating webview2 window %dx%d (dpi %.2f)", winW, winH, dpiScale())

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		DataPath:  filepath.Join(dataDir(), "EBWebView"),
		WindowOptions: webview2.WindowOptions{
			Title:  appTitle,
			Width:  winW,
			Height: winH,
			IconId: 2,
			Center: true,
		},
	})
	if w == nil {
		logf("webview2 window failed, fallback to edge app")
		runEdgeApp(url)
		return
	}
	logf("webview2 window up, navigating")
	w.Navigate(url)
	w.Run()
	logf("window closed")
}

// runEdgeApp 没有 WebView2 时用 Edge/Chrome 的应用模式顶一下
func runEdgeApp(url string) {
	exe := findChromium()
	if exe == "" {
		logf("no chromium either, opening default browser")
		openDefault(url)
		time.Sleep(120 * time.Second)
		return
	}

	logf("launch %s", exe)
	cmd := exec.Command(exe,
		"--app="+url,
		"--window-size=1440,940",
		"--user-data-dir="+filepath.Join(dataDir(), "browser"),
		"--no-first-run",
		"--no-default-browser-check",
		"--no-proxy-server",
		"--disable-background-mode",
		"--disable-component-update",
	)
	// 注意：绝对不要设 SysProcAttr.HideWindow。
	// STARTF_USESHOWWINDOW=SW_HIDE 会把浏览器自己的窗口一起藏掉，
	// 表现就是进程起来了、任务管理器里一堆，但桌面上什么都没有。
	if err := cmd.Start(); err != nil {
		logf("start failed: %v, fallback browser", err)
		openDefault(url)
		time.Sleep(120 * time.Second)
		return
	}
	_ = cmd.Wait()
	logf("browser launcher exited, keep serving while page alive")

	for idleFor() < 60*time.Second {
		time.Sleep(3 * time.Second)
	}
}

func openDefault(url string) {
	if err := exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start(); err != nil {
		logf("default browser failed: %v", err)
		messageBox(appTitle, "窗口起不来，浏览器也打不开。\n\n日志："+logPath())
	}
}

func findChromium() string {
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		base := os.Getenv(env)
		if base == "" {
			continue
		}
		for _, rel := range []string{
			`Microsoft\Edge\Application\msedge.exe`,
			`Google\Chrome\Application\chrome.exe`,
		} {
			p := filepath.Join(base, rel)
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p
			}
		}
	}
	return ""
}

// dpiScale 屏幕缩放比，125% 就是 1.25
func dpiScale() float64 {
	if p := u32.NewProc("GetDpiForSystem"); p.Find() == nil {
		if dpi, _, _ := p.Call(); dpi >= 96 {
			return float64(dpi) / 96.0
		}
	}
	return 1
}

// windowSize 窗口按设计尺寸乘上缩放比，再夹到桌面工作区内
func windowSize() (uint, uint) {
	scale := dpiScale()
	w := uint(1440 * scale)
	h := uint(940 * scale)

	var r struct{ Left, Top, Right, Bottom int32 }
	if ret, _, _ := u32.NewProc("SystemParametersInfoW").Call(0x0030, 0, uintptr(unsafe.Pointer(&r)), 0); ret != 0 {
		availW := uint(r.Right - r.Left)
		availH := uint(r.Bottom - r.Top)
		if availW > 80 && w > availW-60 {
			w = availW - 60
		}
		if availH > 80 && h > availH-60 {
			h = availH - 60
		}
	}
	return w, h
}

// hasWebView2 查注册表里的运行时版本号，再确认主程序真在硬盘上
func hasWebView2() bool {
	keys := []struct {
		root registry.Key
		path string
	}{
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`},
		{registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`},
		{registry.CURRENT_USER, `SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`},
	}

	version := ""
	for _, k := range keys {
		key, err := registry.OpenKey(k.root, k.path, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		v, _, err := key.GetStringValue("pv")
		_ = key.Close()
		if err == nil && strings.TrimSpace(v) != "" {
			version = strings.TrimSpace(v)
			break
		}
	}
	if version == "" {
		logf("webview2 registry: none")
		return false
	}
	logf("webview2 registry version=%s", version)

	candidates := []string{
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "EdgeWebView", "Application", version, "msedgewebview2.exe"),
		filepath.Join(os.Getenv("ProgramFiles"), "Microsoft", "EdgeWebView", "Application", version, "msedgewebview2.exe"),
	}
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return true
		}
	}
	logf("webview2 exe not at %v", candidates)
	return false
}