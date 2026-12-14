package main

import (
	"embed"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
)

//go:embed web
var assets embed.FS

const (
	appTitle = "ChatClean 对话清洗"
	appID    = "ChatClean"
)

var lastHit atomic.Int64

func main() {
	runtime.LockOSThread()

	logf("=== start, args=%v", os.Args)
	defer func() {
		if r := recover(); r != nil {
			logf("main panic: %v", r)
			fatal("启动失败，日志已写到：\n" + logPath())
		}
	}()

	sub, err := fs.Sub(assets, "web")
	if err != nil {
		fatal("内置页面读不出来：" + err.Error())
		return
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fatal("本机端口起不来，可能被安全软件拦了。")
		return
	}
	port := ln.Addr().(*net.TCPAddr).Port
	url := fmt.Sprintf("http://127.0.0.1:%d/", port)

	lastHit.Store(time.Now().UnixNano())
	static := http.FileServer(http.FS(sub))
	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			lastHit.Store(time.Now().UnixNano())
			w.Header().Set("Cache-Control", "no-store")
			static.ServeHTTP(w, r)
		}),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() { _ = srv.Serve(ln) }()

	if !waitReady(port, 3*time.Second) {
		fatal("本机服务没起来，可能被杀毒软件拦了。")
		return
	}

	logf("listen ok port=%d", port)
	runUI(url)

	_ = srv.Close()
	os.Exit(0)
}

func waitReady(port int, d time.Duration) bool {
	deadline := time.Now().Add(d)
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	for time.Now().Before(deadline) {
		if c, err := net.DialTimeout("tcp", addr, 120*time.Millisecond); err == nil {
			_ = c.Close()
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}

// idleFor 距离上一次页面请求过了多久
func idleFor() time.Duration {
	return time.Since(time.Unix(0, lastHit.Load()))
}

func fatal(msg string) {
	messageBox(appTitle, strings.ReplaceAll(msg, "\n", "\r\n"))
}