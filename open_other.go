//go:build !windows

package main

import (
	"fmt"
	"os/exec"
	"time"
)

func messageBox(title, text string) {
	fmt.Println(title + ": " + text)
}

// 非 Windows 只用于开发调试：起服务后打印地址，15 秒后退出
func openApp(url string) error {
	_ = exec.Command("xdg-open", url).Start()
	fmt.Println("打开:", url)
	time.Sleep(15 * time.Second)
	return nil
}