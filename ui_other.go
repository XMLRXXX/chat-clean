//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"time"
)

func logf(format string, a ...any) {}

func runNativeUI(url string) {
	fmt.Println("native ui:", url)
	os.Exit(0)
}

func messageBox(title, text string) {
	fmt.Println(title + ": " + text)
}

// 非 Windows 只用于本地验证服务能不能起来
func runUI(url string) {
	fmt.Println("URL " + url)
	_ = exec.Command("xdg-open", url).Start()
	time.Sleep(25 * time.Second)
}