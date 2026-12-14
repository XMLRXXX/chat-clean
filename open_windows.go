//go:build windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	u32        = syscall.NewLazyDLL("user32.dll")
	pMessageBox = u32.NewProc("MessageBoxW")
)

func messageBox(title, text string) {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	pMessageBox.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x10)
}

func candidates() []string {
	var out []string
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		base := os.Getenv(env)
		if base == "" {
			continue
		}
		out = append(out,
			filepath.Join(base, `Microsoft\Edge\Application\msedge.exe`),
			filepath.Join(base, `Google\Chrome\Application\chrome.exe`),
		)
	}
	return out
}

func profileDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.TempDir()
	}
	d := filepath.Join(base, "TinyTools", profile)
	_ = os.MkdirAll(d, 0o755)
	return d
}

// openApp 用 Chromium 的 --app 模式开一个没有地址栏的窗口，阻塞到窗口关闭
func openApp(url string) error {
	var exe string
	for _, c := range candidates() {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			exe = c
			break
		}
	}
	if exe == "" {
		return errors.New("no chromium browser")
	}

	cmd := exec.Command(exe,
		"--app="+url,
		"--window-size=1440,940",
		"--user-data-dir="+profileDir(),
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-background-mode",
		"--disable-features=Translate,msEdgeSidebarV2",
		"--disable-component-update",
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Wait()
}