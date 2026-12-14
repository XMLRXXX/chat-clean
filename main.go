package main

import (
	"embed"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

//go:embed web
var assets embed.FS

const appName = "ChatClean"
const profile = "chat-clean"

func noCache(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		h.ServeHTTP(w, r)
	})
}

func main() {
	sub, err := fs.Sub(assets, "web")
	if err != nil {
		fail("资源加载失败：" + err.Error())
		return
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fail("本机端口起不来，可能被安全软件拦了。")
		return
	}
	port := ln.Addr().(*net.TCPAddr).Port
	url := fmt.Sprintf("http://127.0.0.1:%d/", port)

	srv := &http.Server{Handler: noCache(http.FileServer(http.FS(sub)))}
	go func() { _ = srv.Serve(ln) }()

	// 等服务真的起来再开窗口
	for i := 0; i < 40; i++ {
		c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 120*time.Millisecond)
		if err == nil {
			c.Close()
			break
		}
		time.Sleep(25 * time.Millisecond)
	}

	if err := openApp(url); err != nil {
		fail("没找到 Edge 或 Chrome。\n\n装一个 Microsoft Edge 就能用，或者手动在浏览器打开：\n" + url)
		// 浏览器没起来时留住服务，别让用户啥也看不到
		select {}
	}
	os.Exit(0)
}

func fail(msg string) {
	msg = strings.ReplaceAll(msg, "\n", "\r\n")
	messageBox(appName, msg)
}