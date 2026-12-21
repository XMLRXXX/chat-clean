//go:build windows

package main

import "unsafe"

// systemPrefersLight 读取 Windows「应用」深浅色开关，读不到时默认浅色。
func systemPrefersLight() bool {
	var val uint32
	var size uint32 = 4
	r, _, _ := pRegGetValueW.Call(
		hkeyCurrentUser,
		uintptr(unsafe.Pointer(utf16p(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`))),
		uintptr(unsafe.Pointer(utf16p("AppsUseLightTheme"))),
		0, rrfRtRegDWORD, uintptr(unsafe.Pointer(&val)), uintptr(unsafe.Pointer(&size)),
	)
	if r != 0 {
		return true
	}
	return val != 0
}

// setDarkTitleBar 让 Windows 10/11 的标题栏跟随内容深浅色；旧系统失败时静默忽略。
func setDarkTitleBar(hwnd uintptr, dark bool) {
	if hwnd == 0 {
		return
	}
	var v uintptr
	if dark {
		v = 1
	}
	for _, attr := range []uintptr{20, 19} {
		if r, _, _ := pDwmSetWindowAttribute.Call(hwnd, attr, uintptr(unsafe.Pointer(&v)), 4); r == 0 {
			return
		}
	}
}

func (a *app) applyThemeRuntime(recompute bool) {
	dark := applyThemeColors(a.st.Theme, systemPrefersLight())
	setDarkTitleBar(a.hwnd, dark)
	a.buildBrushes()
	if a.res == nil {
		a.statusCl = colMuted
	}
	if recompute && a.path != "" {
		a.recompute()
	}
	a.repaintAll()
}
