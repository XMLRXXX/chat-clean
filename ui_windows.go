//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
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

func logf(format string, a ...any) {
	f, err := os.OpenFile(filepath.Join(dataDir(), "run.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s  %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, a...))
}

func runUI(url string) {
	logf("ui start, url=%s", url)
	if launchNative(url) {
		logf("ui end (native)")
		return
	}
	logf("native unavailable, fallback to chromium --app")
	runEdge(url)
	logf("ui end (edge)")
}

// launchNative 起一个子进程跑 WebView2 窗口。
// WebView2 初始化失败时底层库会直接退出进程，所以必须放在子进程里，
// 退出了还能兜底，不会像以前那样整个程序没了只剩一个报错页面。
func launchNative(url string) bool {
	self, err := os.Executable()
	if err != nil {
		return false
	}
	cmd := exec.Command(self, "--native-ui", url)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	start := time.Now()
	if err := cmd.Start(); err != nil {
		logf("native start failed: %v", err)
		return false
	}
	err = cmd.Wait()
	d := time.Since(start)
	if err == nil {
		logf("native closed normally after %v", d.Round(time.Second))
		return true
	}
	logf("native exited after %v: %v", d.Round(time.Second), err)
	// 用了很久才退出的，说明窗口是真打开了，别再补一个浏览器窗口
	return d > 5*time.Second
}

// runNativeUI 在子进程里跑，正常关窗后返回
func runNativeUI(url string) {
	defer func() {
		if r := recover(); r != nil {
			logf("webview2 panic: %v", r)
			os.Exit(3)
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
			IconId: 1,
			Center: true,
		},
	})
	if w == nil {
		logf("webview2 init failed")
		os.Exit(2)
	}
	defer w.Destroy()
	w.Navigate(url)
	w.Run()
	os.Exit(0)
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

// runEdge 是兜底：用 Chromium 的 --app 模式开无地址栏窗口
func runEdge(url string) {
	exe := findChromium()
	if exe == "" {
		logf("no chromium found")
		messageBox(appTitle, "没找到 WebView2，也没找到 Edge 或 Chrome。\n\n用浏览器打开这个地址一样能用：\n"+url)
		time.Sleep(90 * time.Second)
		return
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
		messageBox(appTitle, "浏览器没起来："+err.Error())
		return
	}
	_ = cmd.Wait()
	logf("browser process exited, idle-wait")

	// Chromium 有时把地址转交给已有窗口后启动进程立刻退出，
	// 这时还不能关服务，等页面彻底没请求了再退。
	for idleFor() < 90*time.Second {
		time.Sleep(3 * time.Second)
	}
}