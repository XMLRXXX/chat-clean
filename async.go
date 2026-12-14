//go:build windows

package main

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

// 这一段是「别让界面线程干脏活」的全部实现。
// 起因：用户点「沿用上次」偶发 (未响应)。点击处理里唯一会阻塞的东西就是写 settings.json
// 和写 zip 这两处磁盘 I/O（杀软实时扫描、网络盘、休眠中的机械盘都会拖几秒到几十秒），
// 所以把这两件事全部挪出 UI 线程；再加一个看门狗，真卡住时把栈打进 run.log 当黑匣子。

// ---------- 异步日志（UI 线程调它只做一次 channel 发送） ----------

var logCh = make(chan string, 512)

func startLogWriter() {
	go func() {
		for s := range logCh {
			logf("%s", s)
		}
	}()
}

func logAsync(format string, args ...any) {
	s := nowStamp() + " " + fmt.Sprintf(format, args...)
	select {
	case logCh <- s:
	default: // 队列满就丢，日志不能反过来拖慢界面
	}
}

// ---------- 异步保存设置 ----------

var (
	saveSignal   = make(chan struct{}, 1)
	saveMu       sync.Mutex
	savePending  settings
	saveHasPend  bool
	writerOnce   sync.Once
	dirtyFlushed int32
)

func startSettingsWriter() {
	writerOnce.Do(func() {
		go func() {
			for range saveSignal {
				saveMu.Lock()
				s := savePending
				saveMu.Unlock()
				saveSettings(s)
				atomic.StoreInt32(&dirtyFlushed, 1)
			}
		}()
	})
}

// saveAsync 立刻把设置交出去，界面线程马上返回，不等磁盘。
func (a *app) saveAsync() {
	saveMu.Lock()
	savePending = a.st
	saveHasPend = true
	saveMu.Unlock()
	atomic.StoreInt32(&dirtyFlushed, 0)
	select {
	case saveSignal <- struct{}{}:
	default:
	}
}

// flushSettings 只在关窗口时用：把还没落盘的设置同步写完，防止丢配置。
func flushSettings() {
	saveMu.Lock()
	pending := savePending
	has := saveHasPend && atomic.LoadInt32(&dirtyFlushed) == 0
	saveMu.Unlock()
	if has {
		saveSettings(pending)
	}
}

// ---------- 看门狗：界面线程超过 3 秒不泵消息就抓栈 ----------

var lastPump int64

func pumpBeat() { atomic.StoreInt64(&lastPump, time.Now().UnixMilli()) }

func startWatchdog(hwnd uintptr) {
	atomic.StoreInt64(&lastPump, time.Now().UnixMilli())
	go func() {
		reported := 0
		for {
			time.Sleep(time.Second)
			// 每秒往队列里塞一条心跳：界面线程能处理就说明没卡死
			pPostMessageW.Call(hwnd, wmBeat, 0, 0)
			gap := time.Now().UnixMilli() - atomic.LoadInt64(&lastPump)
			if gap < 1000 {
				reported = 0
				continue
			}
			if gap > 3000 && reported < 3 {
				reported++
				buf := make([]byte, 1<<20)
				n := runtime.Stack(buf, true)
				logAsync("STALL %dms since last message. goroutine dump:\n%s", gap, string(buf[:n]))
			}
		}
	}()
}

// rotateLog 启动时把超过 1MB 的日志收掉，避免无限长。
func rotateLog() {
	if fi, err := os.Stat(logPath()); err == nil && fi.Size() > 1<<20 {
		os.Remove(logPath())
	}
}