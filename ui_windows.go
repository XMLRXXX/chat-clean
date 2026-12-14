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
	if f, err := os.OpenFile(filepath.Join(os.TempDir(), "TinyTools-"+appID+".log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		_, _ = f.WriteString(line)
		_ = f.Close()
	}
}

func runUI(url string) {
	logf("ui start, url=%s", url)

	// 8 秒内页面一次都没被请求过，说明窗口没起来，改用默认浏览器
	go func() {
		time.Sleep(8 * time.Second)
		if idleFor() >= 7*time.Second {
			logf("no page request in 8s, opening default browser")
			openDefault(url)
		}
	}()

	exe := findChromium()
	if exe == "" {
		logf("no chromium, opening default browser")
		openDefault(url)
		time.Sleep(120 * time.Second)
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
		logf("start failed: %v, fallback browser", err)
		openDefault(url)
		time.Sleep(120 * time.Second)
		return
	}
	_ = cmd.Wait()
	logf("browser launcher exited, keep serving while page is alive")

	// 浏览器有时把地址转交给已有窗口后启动进程立刻退出，
	// 这时服务必须继续活着，等页面彻底不请求了再退。
	for idleFor() < 60*time.Second {
		time.Sleep(3 * time.Second)
	}
	logf("idle 60s, exit")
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
