//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows/registry"
)

var (
	u32         = syscall.NewLazyDLL("user32.dll")
	pMessageBox = u32.NewProc("MessageBoxW")
	ready       atomic.Bool
)

const wv2ClientGUID = `{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`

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
	if f, err := os.OpenFile(filepath.Join(os.TempDir(), "TinyTools-"+appID+".log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		_, _ = f.WriteString(line)
		_ = f.Close()
	}
}

// hasWebView2 先看注册表，没有运行时就不去碰 WebView2 的那套接口
func hasWebView2() bool {
	paths := []string{
		`SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\` + wv2ClientGUID,
		`SOFTWARE\Microsoft\EdgeUpdate\Clients\` + wv2ClientGUID,
	}
	for _, p := range paths {
		for _, root := range []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER} {
			k, err := registry.OpenKey(root, p, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			v, _, err := k.GetStringValue("pv")
			_ = k.Close()
			if err == nil && v != "" && v != "0.0.0.0" {
				logf("webview2 runtime %s", v)
				return true
			}
		}
	}
	logf("webview2 runtime not found in registry")
	return false
}

func runUI(url string) {
	logf("ui start, url=%s", url)

	// 兜底：十秒还没看到窗口，就用默认浏览器打开，别让人对着空气
	go func() {
		time.Sleep(10 * time.Second)
		if ready.Load() {
			return
		}
		logf("watchdog: window not ready in 10s, opening browser")
		_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	}()

	if hasWebView2() {
		if runNative(url) {
			logf("ui end (native)")
			return
		}
		logf("native failed")
	}

	logf("trying chromium --app")
	if runEdge(url) {
		logf("ui end (edge)")
		return
	}

	logf("opening default browser")
	if err := exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start(); err != nil {
		logf("default browser failed: %v", err)
		messageBox(appTitle, "窗口起不来，浏览器也打不开。\n\n日志："+logPath())
		return
	}
	ready.Store(true)
	time.Sleep(120 * time.Second)
}

// runNative 在本进程里开 WebView2 窗口；窗口没建起来返回 false
func runNative(url string) (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			logf("native panic: %v", r)
			ok = false
		}
	}()

	// 页面只在本机，关掉代理，免得系统代理把 127.0.0.1 也劫走
	_ = os.Setenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS", "--no-proxy-server")

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		DataPath:  dataDir(),
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  appTitle,
			Width:  1440,
			Height: 940,
			IconId: 2,
			Center: true,
		},
	})
	if w == nil {
		logf("webview2 init returned nil")
		return false
	}
	ready.Store(true)
	logf("window ok")
	defer w.Destroy()
	w.Navigate(url)
	w.Run()
	return true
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

// runEdge 兜底：Chromium 的 --app 模式
func runEdge(url string) bool {
	exe := findChromium()
	if exe == "" {
		logf("no chromium found")
		return false
	}
	logf("launch %s", exe)

	cmd := exec.Command(exe,
		"--app="+url,
		"--window-size=1440,940",
		"--user-data-dir="+dataDir(),
		"--no-first-run",
		"--no-default-browser-check",
		"--no-proxy-server",
		"--disable-background-mode",
		"--disable-component-update",
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Start(); err != nil {
		logf("start failed: %v", err)
		return false
	}
	ready.Store(true)
	_ = cmd.Wait()
	logf("browser process exited, idle-wait")

	for idleFor() < 90*time.Second {
		time.Sleep(3 * time.Second)
	}
	return true
}