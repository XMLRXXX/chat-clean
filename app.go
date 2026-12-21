//go:build windows

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"tinytools/chat-clean/core"
)

const (
	idDrop = 1001 + iota
	idRoleAll
	idRoleMe
	idRoleAi
	idChkThink
	idChkDedupe
	idChkTime
	idSize
	idMin
	idAction
	idStatus
	idPreview
	idOpen
	idGear
	idHelpBtn
	idVerChip

	idSBack
	idSSaveAsk
	idSSaveFixed
	idSSaveLast
	idSPickDir
	idSDir
	idSNameBase
	idSAddDate
	idSAutoOpen
	idSOverwrite
	idSDefAll
	idSDefMe
	idSDefAi
	idSDefSize
	idSDefMin
	idSDefThink
	idSDefDedupe
	idSDefTime
	idSZoom100
	idSZoom110
	idSZoom125
	idSRemember
	idSReset
	idSDone

	idHelpBack

	idSThemeSys
	idSThemeLight
	idSThemeDark
)

const timerRecompute = 1

// 界面是按 100% 缩放画在 1000x780 的逻辑画布上的
const (
	designW = 1000
	designH = 780
)

type settings struct {
	Theme       string `json:"theme"`
	SaveMode    string `json:"saveMode"`
	SaveDir     string `json:"saveDir"`
	LastDir     string `json:"lastDir"`
	NameBase    string `json:"nameBase"`
	AddDate     bool   `json:"addDate"`
	AutoOpen    bool   `json:"autoOpen"`
	Overwrite   bool   `json:"overwrite"`
	DefRole     int    `json:"defRole"`
	DefSize     int    `json:"defSize"`
	DefMin      int    `json:"defMin"`
	DefThink    bool   `json:"defThink"`
	DefDedupe   bool   `json:"defDedupe"`
	DefTime     bool   `json:"defTime"`
	Zoom        int    `json:"zoom"`
	RememberWin bool   `json:"rememberWin"`
	WinX        int32  `json:"winX"`
	WinY        int32  `json:"winY"`
	WinW        int32  `json:"winW"`
	WinH        int32  `json:"winH"`
}

func defaultSettings() settings {
	return settings{
		Theme:    "system",
		SaveMode: "ask", NameBase: "对话记录_纯净版打包",
		DefSize: 3000, DefMin: 20,
		DefThink: true, DefDedupe: true,
		Zoom: 100, RememberWin: true,
	}
}

func settingsPath() string { return filepath.Join(dataDir(), "settings.json") }

func loadSettings() settings {
	s := defaultSettings()
	b, err := os.ReadFile(settingsPath())
	if err != nil {
		return s
	}
	// 记事本/脚本存的 JSON 常带 BOM，不剥掉就永远解析失败
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		b = b[3:]
	}
	if json.Unmarshal(b, &s) != nil {
		return defaultSettings()
	}
	if s.NameBase == "" {
		s.NameBase = "对话记录_纯净版打包"
	}
	switch s.Theme {
	case "system", "light", "dark":
	default:
		s.Theme = "system"
	}
	switch s.SaveMode {
	case "ask", "fixed", "last":
	default:
		s.SaveMode = "ask"
	}
	if s.Zoom != 100 && s.Zoom != 110 && s.Zoom != 125 {
		s.Zoom = 100
	}
	if s.DefSize < 200 || s.DefSize > 20000 {
		s.DefSize = 3000
	}
	if s.DefMin < 10 || s.DefMin > 500 {
		s.DefMin = 20
	}
	if s.DefRole < 0 || s.DefRole > 2 {
		s.DefRole = 0
	}
	return s
}

func saveSettings(s settings) {
	if os.MkdirAll(dataDir(), 0755) != nil {
		return
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return
	}
	os.WriteFile(settingsPath(), b, 0644)
}

type app struct {
	hwnd  uintptr
	scale float64
	dpi   uint32
	zoom  int

	fontTitle uintptr
	fontPage  uintptr
	fontH1    uintptr
	fontH2    uintptr
	fontBody  uintptr
	fontSmall uintptr
	fontNum   uintptr
	fontBtn   uintptr
	fontMono  uintptr

	brBg    uintptr
	brPanel uintptr
	brEdit  uintptr

	ctl  map[int]uintptr
	page int // 0 主页 1 设置 2 帮助

	st settings

	path     string
	res      *core.Result
	opts     core.Opts
	roleIdx  int
	thinkOn  bool
	dedupeOn bool
	timeOn   bool
	statusCl uint32
	lastOut  string

	busy   bool // 后台正在写 zip，期间不再接受新的打包点击
	modal  bool // 正开着系统对话框：挡住连点产生的第二个、第三个对话框
	expMu  sync.Mutex
	expOut string
	expErr error
}

var theApp *app

// shotMode 仅在 --shot 离屏截图时为 true：不恢复上次窗口大小，固定按 1000×780 设计尺寸渲染
var shotMode bool

func (a *app) s(v float64) int32 { return int32(v*a.scale + 0.5) }

type mainGeo struct {
	left, right        rect
	h1, sub, drop      rect
	opts               [3]rect
	sizeLab, sizeBox   rect
	minLab, minBox     rect
	roleLab, seg       rect
	segBtn             [3]rect
	action, status     rect
	head               rect
	statTile           [4]rect
	sampleLab, preview rect
	foot               rect
}

type setGeo struct {
	card                rect
	col1, col2          int32
	segSave             rect
	segSaveBtn          [3]rect
	dirPath, pick       rect
	nameEdit            rect
	addDate             rect
	autoOpen, overwrite rect
	segTheme            rect
	segThemeBtn         [3]rect
	segZoom             rect
	segZoomBtn          [3]rect
	remember            rect
	segRole             rect
	segRoleBtn          [3]rect
	sizeEdit, minEdit   rect
	defChk              [3]rect
	reset, done         rect
}

func (a *app) fitWindow(lw, lh int32) {
	r := rect{0, 0, a.s(float64(lw)), a.s(float64(lh))}
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r)), wsOverlappedWindow, 0, wsExAppWindow)
	pSetWindowPos.Call(a.hwnd, 0, 0, 0, uintptr(r.w()), uintptr(r.h()), 0x0002|0x0004)
}

// designOuterSize 设计尺寸（客户区 1000×780）对应的完整外框尺寸。
// 界面是固定像素布局：左栏按钮和设置页底部低于 780 逻辑高度就会裁切/重叠，
// 所以最小窗口尺寸不能拍脑袋写 880×680，必须按设计客户区换算非客户区。
func (a *app) designOuterSize() (int32, int32) {
	r := rect{0, 0, a.s(designW), a.s(designH)}
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r)), wsOverlappedWindow, 0, wsExAppWindow)
	return r.w(), r.h()
}

// applyScale 算缩放，但先问一句屏幕放不放得下：
// 150% 缩放下 1000x780 会变成 1500x1170，1080p 笔记本上底部按钮就被切到屏幕外，
// 用户看不到「打包保存 ZIP」，会以为软件坏了。放不下就整体缩到刚好放得下。
func (a *app) applyScale() {
	base := float64(a.dpi) / 96.0 * float64(a.zoom) / 100.0
	var wa rect
	if okc, _, _ := pSystemParametersInfo.Call(0x0030, 0, uintptr(unsafe.Pointer(&wa)), 0); okc != 0 && wa.w() > 0 && wa.h() > 0 {
		maxH := float64(wa.h()-44) / float64(designH)
		maxW := float64(wa.w()-24) / float64(designW)
		cap := maxH
		if maxW < cap {
			cap = maxW
		}
		if cap < 0.62 {
			cap = 0.62
		}
		if base > cap {
			logf("scale capped %.2f -> %.2f (workarea %dx%d)", base, cap, wa.w(), wa.h())
			base = cap
		}
	}
	a.scale = base
}

func (a *app) create() {
	logf("create: hwnd=%x", a.hwnd)
	pOleInitialize.Call(0)
	a.st = loadSettings()
	if shotMode {
		if v := strings.TrimSpace(os.Getenv("CC_SHOT_THEME")); v == "light" || v == "dark" || v == "system" {
			a.st.Theme = v
		}
		a.st.Zoom = 100
		a.st.RememberWin = false
	}
	dark := applyThemeColors(a.st.Theme, systemPrefersLight())
	setDarkTitleBar(a.hwnd, dark)
	v, _, _ := pGetDpiForWindow.Call(a.hwnd)
	if v == 0 {
		v = 96
	}
	a.dpi = uint32(v)
	a.zoom = a.st.Zoom
	a.applyScale()
	logf("dpi=%d zoom=%d scale=%.2f", a.dpi, a.zoom, a.scale)

	a.buildFonts()
	a.buildBrushes()
	a.createChildren()
	restored := false
	if !shotMode {
		restored = a.restoreWindow()
	}
	if !restored {
		a.fitWindow(1000, 780)
		if !shotMode {
			a.centerWindow()
		}
	}
	pDragAcceptFiles.Call(a.hwnd, 1)
	a.setPage(0)
	if initialPath != "" {
		a.takeFile(initialPath)
	}
}

func (a *app) buildFonts() {
	for _, h := range []uintptr{a.fontTitle, a.fontPage, a.fontH1, a.fontH2, a.fontBody, a.fontSmall, a.fontNum, a.fontBtn, a.fontMono} {
		if h != 0 {
			pDeleteObject.Call(h)
		}
	}
	face := "Microsoft YaHei UI"
	a.fontTitle = createFontFace(float64(a.s(17)), 700, face)
	a.fontPage = createFontFace(float64(a.s(26)), 700, face)
	a.fontH1 = createFontFace(float64(a.s(24)), 700, face)
	a.fontH2 = createFontFace(float64(a.s(15)), 600, face)
	a.fontBody = createFontFace(float64(a.s(14)), 400, face)
	a.fontSmall = createFontFace(float64(a.s(12)), 400, face)
	a.fontNum = createFontFace(float64(a.s(30)), 700, face)
	a.fontBtn = createFontFace(float64(a.s(14)), 600, face)
	a.fontMono = createFontFace(float64(a.s(13)), 400, "Consolas")
}

func createFontFace(px float64, weight int32, face string) uintptr {
	h, _, _ := pCreateFontW.Call(
		uintptr(-int32(px+0.5)), 0, 0, 0, uintptr(weight), 0, 0, 0,
		1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(utf16p(face))),
	)
	return h
}

func (a *app) buildBrushes() {
	for _, h := range []uintptr{a.brBg, a.brPanel, a.brEdit} {
		if h != 0 {
			pDeleteObject.Call(h)
		}
	}
	mk := func(c uint32) uintptr {
		h, _, _ := pCreateSolidBrush.Call(uintptr(c))
		return h
	}
	a.brBg = mk(colBg)
	a.brPanel = mk(colSurface)
	a.brEdit = mk(colField)
}

// ---------- 控件 ----------

func (a *app) createChildren() {
	a.ctl = map[int]uintptr{}
	mk := func(id int, class, text string, style uint32) {
		h, _, _ := pCreateWindowExW.Call(0,
			uintptr(unsafe.Pointer(utf16p(class))),
			uintptr(unsafe.Pointer(utf16p(text))),
			uintptr(style|wsChild|wsVisible),
			0, 0, 10, 10, a.hwnd, uintptr(id), 0, 0)
		if h == 0 {
			logf("create control failed id=%d class=%s", id, class)
			return
		}
		pSendMessageW.Call(h, wmSetFont, a.fontBody, 1)
		a.ctl[id] = h
	}

	mk(idDrop, "BUTTON", "点击选择文件", bsOwnerDraw|wsTabstop)
	mk(idRoleAll, "BUTTON", "全部", bsOwnerDraw|wsTabstop)
	mk(idRoleMe, "BUTTON", "只留我", bsOwnerDraw|wsTabstop)
	mk(idRoleAi, "BUTTON", "只留 AI", bsOwnerDraw|wsTabstop)
	mk(idChkThink, "BUTTON", "剔除思考过程", bsOwnerDraw|wsTabstop)
	mk(idChkDedupe, "BUTTON", "智能去重", bsOwnerDraw|wsTabstop)
	mk(idChkTime, "BUTTON", "保留时间戳", bsOwnerDraw|wsTabstop)
	mk(idSize, "EDIT", strconv.Itoa(a.st.DefSize), esNumber|esAutoHScroll|wsTabstop)
	mk(idMin, "EDIT", strconv.Itoa(a.st.DefMin), esNumber|esAutoHScroll|wsTabstop)
	mk(idAction, "BUTTON", "打包保存 ZIP", bsOwnerDraw|wsTabstop)
	mk(idStatus, "STATIC", "选一个导出文件，右边立刻试算", 0x0080)
	mk(idPreview, "EDIT", "", esMultiline|esAutoVScroll|esReadOnly|wsTabstop)
	mk(idOpen, "BUTTON", "打开文件夹", bsOwnerDraw|wsTabstop)
	mk(idGear, "BUTTON", "设置", bsOwnerDraw|wsTabstop)
	mk(idHelpBtn, "BUTTON", "帮助", bsOwnerDraw|wsTabstop)
	mk(idVerChip, "BUTTON", "v"+version, bsOwnerDraw|wsTabstop)

	mk(idSSaveAsk, "BUTTON", "每次问我", bsOwnerDraw|wsTabstop)
	mk(idSSaveFixed, "BUTTON", "固定目录", bsOwnerDraw|wsTabstop)
	mk(idSSaveLast, "BUTTON", "沿用上次", bsOwnerDraw|wsTabstop)
	mk(idSPickDir, "BUTTON", "选择…", bsOwnerDraw|wsTabstop)
	mk(idSDir, "STATIC", "", 0x0080)
	mk(idSNameBase, "EDIT", a.st.NameBase, esAutoHScroll|wsTabstop)
	mk(idSAddDate, "BUTTON", "文件名加日期", bsOwnerDraw|wsTabstop)
	mk(idSAutoOpen, "BUTTON", "导出后打开文件夹", bsOwnerDraw|wsTabstop)
	mk(idSOverwrite, "BUTTON", "同名文件直接覆盖", bsOwnerDraw|wsTabstop)
	mk(idSDefAll, "BUTTON", "全部", bsOwnerDraw|wsTabstop)
	mk(idSDefMe, "BUTTON", "只留我", bsOwnerDraw|wsTabstop)
	mk(idSDefAi, "BUTTON", "只留 AI", bsOwnerDraw|wsTabstop)
	mk(idSDefSize, "EDIT", strconv.Itoa(a.st.DefSize), esNumber|esAutoHScroll|wsTabstop)
	mk(idSDefMin, "EDIT", strconv.Itoa(a.st.DefMin), esNumber|esAutoHScroll|wsTabstop)
	mk(idSDefThink, "BUTTON", "", bsOwnerDraw|wsTabstop)
	mk(idSDefDedupe, "BUTTON", "", bsOwnerDraw|wsTabstop)
	mk(idSDefTime, "BUTTON", "", bsOwnerDraw|wsTabstop)
	mk(idSZoom100, "BUTTON", "100%", bsOwnerDraw|wsTabstop)
	mk(idSZoom110, "BUTTON", "110%", bsOwnerDraw|wsTabstop)
	mk(idSZoom125, "BUTTON", "125%", bsOwnerDraw|wsTabstop)
	mk(idSRemember, "BUTTON", "记住窗口大小和位置", bsOwnerDraw|wsTabstop)
	mk(idSReset, "BUTTON", "恢复默认设置", bsOwnerDraw|wsTabstop)
	mk(idSDone, "BUTTON", "完成", bsOwnerDraw|wsTabstop)

	mk(idHelpBack, "BUTTON", "← 返回", bsOwnerDraw|wsTabstop)
	mk(idSThemeSys, "BUTTON", "跟随系统", bsOwnerDraw|wsTabstop)
	mk(idSThemeLight, "BUTTON", "浅色", bsOwnerDraw|wsTabstop)
	mk(idSThemeDark, "BUTTON", "深色", bsOwnerDraw|wsTabstop)

	a.roleIdx = a.st.DefRole
	a.thinkOn = a.st.DefThink
	a.dedupeOn = a.st.DefDedupe
	a.timeOn = a.st.DefTime
	a.statusCl = colMuted

	if h := a.ctl[idPreview]; h != 0 {
		pSendMessageW.Call(h, wmSetFont, a.fontBody, 1)
	}
	pEnableWindow.Call(a.ctl[idAction], 0)
	pEnableWindow.Call(a.ctl[idOpen], 0)
	a.refreshSettingsTexts()
}

func (a *app) show(id int, on bool) {
	h := a.ctl[id]
	if h == 0 {
		return
	}
	if on {
		pShowWindow.Call(h, swShow)
	} else {
		pShowWindow.Call(h, swHide)
	}
}

func (a *app) setPage(p int) {
	a.page = p
	mainIDs := []int{idDrop, idRoleAll, idRoleMe, idRoleAi, idChkThink, idChkDedupe, idChkTime,
		idSize, idMin, idAction, idStatus, idPreview, idOpen, idHelpBtn, idVerChip}
	setIDs := []int{idSSaveAsk, idSSaveFixed, idSSaveLast, idSPickDir, idSDir, idSNameBase, idSAddDate,
		idSAutoOpen, idSOverwrite, idSDefAll, idSDefMe, idSDefAi, idSDefSize, idSDefMin, idSDefThink, idSDefDedupe,
		idSDefTime, idSZoom100, idSZoom110, idSZoom125, idSRemember, idSReset, idSDone,
		idSThemeSys, idSThemeLight, idSThemeDark}
	for _, id := range mainIDs {
		a.show(id, p == 0)
	}
	for _, id := range setIDs {
		a.show(id, p == 1)
	}
	a.show(idHelpBack, p == 2)
	if h := a.ctl[idGear]; h != 0 {
		label := "设置"
		if p == 1 {
			label = "← 返回"
		}
		pSetWindowTextW.Call(h, uintptr(unsafe.Pointer(utf16p(label))))
		pInvalidateRect.Call(h, 0, 1)
	}
	a.applyLayout()
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

func (a *app) refreshSettingsTexts() {
	set := func(id int, s string) {
		if h := a.ctl[id]; h != 0 {
			pSetWindowTextW.Call(h, uintptr(unsafe.Pointer(utf16p(s))))
		}
	}
	set(idSNameBase, a.st.NameBase)
	set(idSDefSize, strconv.Itoa(a.st.DefSize))
	set(idSDefMin, strconv.Itoa(a.st.DefMin))
	txt := a.st.SaveDir
	if txt == "" {
		txt = "（未选：固定目录模式下每次都会问我）"
	}
	set(idSDir, txt)
	a.repaintAll()
}

func (a *app) repaintAll() {
	for _, id := range []int{idRoleAll, idRoleMe, idRoleAi, idChkThink, idChkDedupe, idChkTime, idAction,
		idSSaveAsk, idSSaveFixed, idSSaveLast, idSAddDate, idSAutoOpen, idSOverwrite, idSDefAll, idSDefMe, idSDefAi,
		idSDefThink, idSDefDedupe, idSDefTime, idSZoom100, idSZoom110, idSZoom125, idSRemember, idGear, idHelpBtn, idVerChip,
		idSThemeSys, idSThemeLight, idSThemeDark} {
		if h := a.ctl[id]; h != 0 {
			pInvalidateRect.Call(h, 0, 1)
		}
	}
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

// ---------- 布局 ----------

func (a *app) applyLayout() {
	put := func(id int, r rect) {
		h := a.ctl[id]
		if h == 0 {
			return
		}
		pMoveWindow.Call(h, uintptr(r.Left), uintptr(r.Top), uintptr(r.w()), uintptr(r.h()), 1)
	}
	var cr rect
	pGetClientRect.Call(a.hwnd, uintptr(unsafe.Pointer(&cr)))
	W := cr.Right

	gearW := a.s(74)
	helpW := a.s(64)
	verW := a.s(64)
	gx := W - a.s(22) - verW
	hx := gx - a.s(8) - helpW
	gearX := hx - a.s(8) - gearW
	put(idVerChip, rect{gx, a.s(18), gx + verW, a.s(46)})
	put(idHelpBtn, rect{hx, a.s(18), hx + helpW, a.s(46)})
	put(idGear, rect{gearX, a.s(18), gearX + gearW, a.s(46)})

	switch a.page {
	case 0:
		g := a.mainGeo(cr)
		put(idDrop, g.drop)
		for i, id := range []int{idChkThink, idChkDedupe, idChkTime} {
			put(id, g.opts[i])
		}
		put(idSize, inset(g.sizeBox, a.s(1)))
		put(idMin, inset(g.minBox, a.s(1)))
		put(idRoleAll, g.segBtn[0])
		put(idRoleMe, g.segBtn[1])
		put(idRoleAi, g.segBtn[2])
		put(idAction, g.action)
		put(idStatus, g.status)
		put(idPreview, inset(g.preview, a.s(1)))
		put(idOpen, rect{g.right.Right - a.s(22) - a.s(116), g.right.Bottom - a.s(46), g.right.Right - a.s(22), g.right.Bottom - a.s(12)})
	case 1:
		g := a.setGeo(cr)
		put(idSSaveAsk, g.segSaveBtn[0])
		put(idSSaveFixed, g.segSaveBtn[1])
		put(idSSaveLast, g.segSaveBtn[2])
		put(idSDir, g.dirPath)
		put(idSPickDir, g.pick)
		put(idSNameBase, inset(g.nameEdit, a.s(1)))
		put(idSAddDate, g.addDate)
		put(idSAutoOpen, g.autoOpen)
		put(idSOverwrite, g.overwrite)
		put(idSZoom100, g.segZoomBtn[0])
		put(idSZoom110, g.segZoomBtn[1])
		put(idSZoom125, g.segZoomBtn[2])
		put(idSRemember, g.remember)
		put(idSDefAll, g.segRoleBtn[0])
		put(idSDefMe, g.segRoleBtn[1])
		put(idSDefAi, g.segRoleBtn[2])
		put(idSDefSize, inset(g.sizeEdit, a.s(1)))
		put(idSDefMin, inset(g.minEdit, a.s(1)))
		for i, id := range []int{idSDefThink, idSDefDedupe, idSDefTime} {
			put(id, g.defChk[i])
		}
		put(idSThemeSys, g.segThemeBtn[0])
		put(idSThemeLight, g.segThemeBtn[1])
		put(idSThemeDark, g.segThemeBtn[2])
		put(idSReset, g.reset)
		put(idSDone, g.done)
	case 2:
		var cr2 rect
		pGetClientRect.Call(a.hwnd, uintptr(unsafe.Pointer(&cr2)))
		put(idHelpBack, rect{cr2.Right - a.s(22) - a.s(140), cr2.Bottom - a.s(62), cr2.Right - a.s(22), cr2.Bottom - a.s(22)})
	}
}

func inset(r rect, d int32) rect { return rect{r.Left + d, r.Top + d, r.Right - d, r.Bottom - d} }

func (a *app) mainGeo(cr rect) mainGeo {
	var g mainGeo
	pad := a.s(22)
	top := a.s(64) + a.s(14)
	bottom := cr.Bottom - a.s(20)
	left := rect{pad, top, pad + a.s(540), bottom}
	right := rect{left.Right + a.s(18), top, cr.Right - pad, bottom}
	g.left, g.right = left, right

	cx := left.Left + a.s(24)
	cw := left.w() - a.s(48)
	y := left.Top + a.s(24)
	g.h1 = rect{cx, y, cx + cw, y + a.s(28)}
	y += a.s(28)
	g.sub = rect{cx, y, cx + cw, y + a.s(42)}
	y += a.s(42)
	g.drop = rect{cx, y, cx + cw, y + a.s(132)}
	y = g.drop.Bottom + a.s(14)
	h := a.s(54)
	gp := a.s(9)
	for i := 0; i < 3; i++ {
		g.opts[i] = rect{cx, y, cx + cw, y + h}
		y += h + gp
	}
	y += a.s(5)
	fw := (cw - a.s(20)) / 2
	g.sizeLab = rect{cx, y, cx + fw, y + a.s(16)}
	g.sizeBox = rect{cx, y + a.s(16), cx + fw, y + a.s(52)}
	g.minLab = rect{cx + fw + a.s(20), y, cx + cw, y + a.s(16)}
	g.minBox = rect{cx + fw + a.s(20), y + a.s(16), cx + cw, y + a.s(52)}
	y += a.s(52) + a.s(14)
	g.roleLab = rect{cx, y, cx + cw, y + a.s(18)}
	g.seg = rect{cx, y + a.s(18), cx + cw, y + a.s(56)}
	segW := (cw - a.s(8)) / 3
	g.segBtn[0] = rect{cx + a.s(2), y + a.s(18), cx + a.s(2) + segW, y + a.s(56)}
	g.segBtn[1] = rect{cx + a.s(4) + segW, y + a.s(18), cx + a.s(4) + 2*segW, y + a.s(56)}
	g.segBtn[2] = rect{cx + a.s(6) + 2*segW, y + a.s(18), cx + a.s(6) + 3*segW, y + a.s(56)}
	y += a.s(56) + a.s(16)
	g.action = rect{cx, y, cx + cw, y + a.s(46)}
	y += a.s(46) + a.s(8)
	g.status = rect{cx, y, cx + cw, y + a.s(22)}

	rx := right.Left + a.s(22)
	rw := right.w() - a.s(44)
	g.head = rect{rx, a.s(102), right.Right - a.s(22), a.s(124)}
	tw := (rw - a.s(10)) / 2
	th := a.s(74)
	for i := 0; i < 4; i++ {
		c := int32(i % 2)
		rwRow := int32(i / 2)
		g.statTile[i] = rect{rx + c*(tw+a.s(10)), a.s(130) + rwRow*(th+a.s(8)), 0, 0}
		g.statTile[i].Right = g.statTile[i].Left + tw
		g.statTile[i].Bottom = g.statTile[i].Top + th
	}
	g.sampleLab = rect{rx, a.s(294), right.Right - a.s(22), a.s(310)}
	g.preview = rect{rx, a.s(314), right.Right - a.s(22), bottom - a.s(56)}
	g.foot = rect{rx, bottom - a.s(50), right.Right - a.s(22) - a.s(124), bottom - a.s(10)}
	return g
}

func (a *app) setGeo(cr rect) setGeo {
	var g setGeo
	pad := a.s(22)
	g.card = rect{pad, a.s(80), cr.Right - pad, cr.Bottom - a.s(20)}
	cardL := g.card.Left + a.s(24)
	cardR := g.card.Right - a.s(24)
	colW := (cardR - cardL - a.s(32)) / 2
	g.col1 = cardL
	g.col2 = cardL + colW + a.s(32)
	T := g.card.Top

	segW := (colW - a.s(8)) / 3
	g.segSave = rect{g.col1, T + a.s(112), g.col1 + colW, T + a.s(150)}
	g.segSaveBtn[0] = rect{g.col1 + a.s(2), T + a.s(114), g.col1 + a.s(2) + segW, T + a.s(148)}
	g.segSaveBtn[1] = rect{g.col1 + a.s(4) + segW, T + a.s(114), g.col1 + a.s(4) + 2*segW, T + a.s(148)}
	g.segSaveBtn[2] = rect{g.col1 + a.s(6) + 2*segW, T + a.s(114), g.col1 + a.s(6) + 3*segW, T + a.s(148)}
	g.dirPath = rect{g.col1, T + a.s(186), g.col1 + colW - a.s(114), T + a.s(218)}
	g.pick = rect{g.col1 + colW - a.s(110), T + a.s(186), g.col1 + colW, T + a.s(218)}
	g.nameEdit = rect{g.col1, T + a.s(252), g.col1 + colW, T + a.s(286)}
	g.addDate = rect{g.col1, T + a.s(294), g.col1 + colW, T + a.s(326)}
	g.autoOpen = rect{g.col1, T + a.s(330), g.col1 + colW, T + a.s(362)}
	g.overwrite = rect{g.col1, T + a.s(366), g.col1 + colW, T + a.s(398)}

	g.segTheme = rect{g.col1, T + a.s(456), g.col1 + colW, T + a.s(494)}
	g.segThemeBtn[0] = rect{g.col1 + a.s(2), T + a.s(458), g.col1 + a.s(2) + segW, T + a.s(492)}
	g.segThemeBtn[1] = rect{g.col1 + a.s(4) + segW, T + a.s(458), g.col1 + a.s(4) + 2*segW, T + a.s(492)}
	g.segThemeBtn[2] = rect{g.col1 + a.s(6) + 2*segW, T + a.s(458), g.col1 + a.s(6) + 3*segW, T + a.s(492)}
	g.segZoom = rect{g.col1, T + a.s(520), g.col1 + colW, T + a.s(558)}
	zw := (colW - a.s(8)) / 3
	g.segZoomBtn[0] = rect{g.col1 + a.s(2), T + a.s(522), g.col1 + a.s(2) + zw, T + a.s(556)}
	g.segZoomBtn[1] = rect{g.col1 + a.s(4) + zw, T + a.s(522), g.col1 + a.s(4) + 2*zw, T + a.s(556)}
	g.segZoomBtn[2] = rect{g.col1 + a.s(6) + 2*zw, T + a.s(522), g.col1 + a.s(6) + 3*zw, T + a.s(556)}
	g.remember = rect{g.col1, T + a.s(568), g.col1 + colW, T + a.s(600)}

	g.segRole = rect{g.col2, T + a.s(112), g.col2 + colW, T + a.s(150)}
	g.segRoleBtn[0] = rect{g.col2 + a.s(2), T + a.s(114), g.col2 + a.s(2) + segW, T + a.s(148)}
	g.segRoleBtn[1] = rect{g.col2 + a.s(4) + segW, T + a.s(114), g.col2 + a.s(4) + 2*segW, T + a.s(148)}
	g.segRoleBtn[2] = rect{g.col2 + a.s(6) + 2*segW, T + a.s(114), g.col2 + a.s(6) + 3*segW, T + a.s(148)}
	fw := (colW - a.s(20)) / 2
	g.sizeEdit = rect{g.col2, T + a.s(186), g.col2 + fw, T + a.s(220)}
	g.minEdit = rect{g.col2 + fw + a.s(20), T + a.s(186), g.col2 + colW, T + a.s(220)}
	for i := 0; i < 3; i++ {
		g.defChk[i] = rect{g.col2, T + a.s(254) + int32(i)*a.s(34), g.col2 + colW, T + a.s(284) + int32(i)*a.s(34)}
	}
	g.reset = rect{cardL, g.card.Bottom - a.s(60), cardL + a.s(180), g.card.Bottom - a.s(20)}
	g.done = rect{cardR - a.s(180), g.card.Bottom - a.s(60), cardR, g.card.Bottom - a.s(20)}
	return g
}

// ---------- 绘制 ----------

func (a *app) paint() {
	var ps paintStruct
	hdc, _, _ := pBeginPaint.Call(a.hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	a.paintTo(hdc)
	pEndPaint.Call(a.hwnd, uintptr(unsafe.Pointer(&ps)))
}

// paintTo 把整页自绘内容画到指定 HDC：正常 WM_PAINT 和截图用的 WM_PRINTCLIENT 共用
func (a *app) paintTo(hdc uintptr) {
	if hdc == 0 {
		return
	}
	g := &gfx{hdc: hdc}
	var cr rect
	pGetClientRect.Call(a.hwnd, uintptr(unsafe.Pointer(&cr)))
	a.drawBackdrop(g, cr)
	a.drawHeader(g, cr)
	switch a.page {
	case 0:
		a.paintMain(g, cr)
	case 1:
		a.paintSettings(g, cr)
	case 2:
		a.paintHelp(g, cr)
	}
	g.text("所有处理都在本机完成，文件不上传 · TinyTools",
		rect{0, cr.Bottom - a.s(16), cr.Right, cr.Bottom - a.s(2)}, a.fontSmall, colFaint,
		dtCenter|dtSingleLine|dtVCenter|dtNoPrefix)
}

func (a *app) drawBackdrop(g *gfx, cr rect) {
	g.fillRect(cr, colBg)
}

func (a *app) drawHeader(g *gfx, cr rect) {
	hh := a.s(64)
	markR := a.s(28)
	mr := rect{a.s(24), (hh - markR) / 2, a.s(24) + markR, (hh + markR) / 2}
	// 平铺品牌蓝方块，不再用青绿渐变
	g.roundRect(mr, a.s(8), colAccentFill, colAccentFill)
	ix := mr.Left + a.s(8)
	iy := mr.Top + a.s(8)
	g.line(ix, iy, ix+a.s(12), iy, colInk, 2)
	g.line(ix, iy+a.s(5), ix+a.s(12), iy+a.s(5), colInk, 2)
	g.line(ix, iy+a.s(10), ix+a.s(8), iy+a.s(10), colInk, 2)

	g.text("对话 JSON 清洗", rect{mr.Right + a.s(10), a.s(12), mr.Right + a.s(190), a.s(36)},
		a.fontTitle, colText, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.text("CHATCLEAN", rect{mr.Right + a.s(10), a.s(35), mr.Right + a.s(190), a.s(51)},
		a.fontSmall, colMuted, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)

	px := mr.Right + a.s(170)
	pillW := a.s(90)
	if px+pillW < a.s(560) {
		pr := rect{px, a.s(21), px + pillW, a.s(43)}
		g.roundRect(pr, a.s(11), colSurface, colLine)
		g.dot(pr.Left+a.s(13), (pr.Top+pr.Bottom)/2, a.s(3), colGreen)
		g.text("离线运行", rect{pr.Left + a.s(21), pr.Top, pr.Right - a.s(6), pr.Bottom},
			a.fontSmall, colMuted, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	}
	g.fillRect(rect{0, hh - 1, cr.Right, hh}, colLine)
}

func (a *app) paintMain(g *gfx, cr rect) {
	lay := a.mainGeo(cr)
	a.card(g, lay.left)
	a.card(g, lay.right)

	cx := lay.left.Left + a.s(24)
	g.text("把导出的对话洗成干净的 txt", lay.h1, a.fontH1, colText, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.text("只留「我」和「AI」的正文，丢掉思考过程、提示语和重复段落，\n按字数分块打包成 ZIP。",
		lay.sub, a.fontBody, colMuted, dtLeft|dtWordBreak|dtNoPrefix)

	fw := (lay.left.w() - a.s(48) - a.s(20)) / 2
	g.text("每块字数", rect{cx, lay.sizeBox.Top - a.s(16), cx + fw, lay.sizeBox.Top}, a.fontSmall,
		colMuted, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.text("去重门槛（字）", rect{cx + fw + a.s(20), lay.sizeBox.Top - a.s(16), cx + fw*2 + a.s(20), lay.sizeBox.Top},
		a.fontSmall, colMuted, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.text("保留谁说的", rect{cx, lay.seg.Top - a.s(20), cx + a.s(200), lay.seg.Top - a.s(2)}, a.fontSmall,
		colMuted, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)

	g.roundRect(lay.sizeBox, a.s(10), colField, colLine)
	g.roundRect(lay.minBox, a.s(10), colField, colLine)
	g.roundRect(lay.seg, a.s(10), colInset, colLine)
	g.roundRect(lay.preview, a.s(12), colField, colLine)

	rx := lay.right.Left + a.s(22)
	adapter, rows, kb := "—", 0, 0
	if a.res != nil {
		adapter, rows, kb = a.res.Adapter, a.res.Rows, a.res.SrcBytes/1024
	}
	aw := measureText(g.hdc, a.fontH2, adapter)
	g.text("识别为", rect{rx, lay.head.Top, rx + a.s(50), lay.head.Bottom}, a.fontSmall, colMuted,
		dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.text(adapter, rect{rx + a.s(50), lay.head.Top, rx + a.s(56) + aw, lay.head.Bottom}, a.fontH2, colAccent,
		dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.text(fmt.Sprintf("认出 %d 段 · 源 %d KB", rows, kb), lay.head, a.fontSmall, colMuted,
		dtRight|dtSingleLine|dtVCenter|dtNoPrefix)

	vals := []string{"0", "0", "0", "0"}
	labels := []string{"我 · 字", "AI · 字", "思考 · 丢弃", "重复 · 删除"}
	warn := []bool{false, false, a.res != nil && a.res.ThinkChars > 0, a.res != nil && a.res.RemovedChars > 0}
	if a.res != nil {
		vals = []string{fmtNum(a.res.MeChars), fmtNum(a.res.AiChars), fmtNum(a.res.ThinkChars), fmtNum(a.res.RemovedChars)}
	}
	for i := 0; i < 4; i++ {
		r := lay.statTile[i]
		g.roundRect(r, a.s(14), colInset, colInset)
		c := uint32(colText)
		if warn[i] {
			c = colWarn
		}
		g.text(vals[i], rect{r.Left + a.s(14), r.Top + a.s(8), r.Right - a.s(10), r.Top + a.s(48)},
			a.fontNum, c, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
		g.text(labels[i], rect{r.Left + a.s(14), r.Top + a.s(48), r.Right - a.s(10), r.Bottom - a.s(6)},
			a.fontSmall, colMuted, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	}

	g.text("看一段样例（第一块开头 300 字）", lay.sampleLab, a.fontSmall, colMuted,
		dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)

	foot := "选完文件，右边自动试算"
	if a.res != nil && a.res.Foot != "" {
		foot = a.res.Foot
	}
	g.text(foot, lay.foot, a.fontSmall, colMuted, dtLeft|dtWordBreak|dtNoPrefix)
}

func (a *app) paintSettings(g *gfx, cr rect) {
	lay := a.setGeo(cr)
	a.card(g, lay.card)
	cx := lay.card.Left + a.s(24)
	g.text("设置", rect{cx, a.s(88), cx + a.s(110), a.s(124)}, a.fontPage, colText,
		dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.text("改完立刻生效 · 存在 settings.json", rect{cx + a.s(92), a.s(98), cx + a.s(460), a.s(118)},
		a.fontSmall, colMuted, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)

	group := func(x, y int32, title string) {
		g.fillRect(rect{x, y + a.s(3), x + a.s(3), y + a.s(17)}, colAccentFill)
		g.text(title, rect{x + a.s(11), y, x + a.s(300), y + a.s(21)}, a.fontH2, colText,
			dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	}

	y1 := lay.card.Top + a.s(56)
	group(lay.col1, y1, "导出")
	g.text("ZIP 保存位置", rect{lay.col1, lay.segSave.Top - a.s(18), lay.col1 + a.s(300), lay.segSave.Top},
		a.fontSmall, colMuted, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.roundRect(lay.segSave, a.s(10), colInset, colLine)
	g.text("目录", rect{lay.col1, lay.dirPath.Top - a.s(16), lay.col1 + a.s(200), lay.dirPath.Top}, a.fontSmall,
		colMuted, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.text("文件名（默认前缀）", rect{lay.col1, lay.nameEdit.Top - a.s(16), lay.col1 + a.s(300), lay.nameEdit.Top},
		a.fontSmall, colMuted, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.roundRect(lay.nameEdit, a.s(10), colField, colLine)

	y2 := lay.card.Top + a.s(416)
	group(lay.col1, y2, "界面")
	g.text("外观（默认跟随系统）", rect{lay.col1, lay.segTheme.Top - a.s(18), lay.col1 + a.s(260), lay.segTheme.Top},
		a.fontSmall, colMuted, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.roundRect(lay.segTheme, a.s(10), colInset, colLine)
	g.text("缩放", rect{lay.col1, lay.segZoom.Top - a.s(18), lay.col1 + a.s(200), lay.segZoom.Top}, a.fontSmall,
		colMuted, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.roundRect(lay.segZoom, a.s(10), colInset, colLine)

	y3 := lay.card.Top + a.s(56)
	group(lay.col2, y3, "默认参数")
	g.text("默认档位", rect{lay.col2, lay.segRole.Top - a.s(18), lay.col2 + a.s(200), lay.segRole.Top}, a.fontSmall,
		colMuted, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.roundRect(lay.segRole, a.s(10), colInset, colLine)
	g.text("每块字数", rect{lay.col2, lay.sizeEdit.Top - a.s(16), lay.col2 + a.s(200), lay.sizeEdit.Top}, a.fontSmall,
		colMuted, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.text("去重门槛（字）", rect{lay.minEdit.Left, lay.minEdit.Top - a.s(16), lay.minEdit.Left + a.s(220), lay.minEdit.Top},
		a.fontSmall, colMuted, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.roundRect(lay.sizeEdit, a.s(10), colField, colLine)
	g.roundRect(lay.minEdit, a.s(10), colField, colLine)
	g.text("默认勾选", rect{lay.col2, lay.defChk[0].Top - a.s(18), lay.col2 + a.s(200), lay.defChk[0].Top}, a.fontSmall,
		colMuted, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)

	ay := lay.card.Top + a.s(390)
	group(lay.col2, ay, "关于")
	g.text(fmt.Sprintf("版本 v%s · 原生界面 2.0", version), rect{lay.col2, ay + a.s(26), lay.col2 + a.s(430), ay + a.s(42)},
		a.fontSmall, colMuted2, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.text("配置 "+settingsPath(), rect{lay.col2, ay + a.s(44), lay.col2 + a.s(430), ay + a.s(60)}, a.fontSmall,
		colMuted, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix|dtEndEllipsis)
	g.text("日志 "+logPath(), rect{lay.col2, ay + a.s(62), lay.col2 + a.s(430), ay + a.s(78)}, a.fontSmall,
		colMuted, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix|dtEndEllipsis)
}

func (a *app) paintHelp(g *gfx, cr rect) {
	pad := a.s(24)
	card := rect{pad, a.s(80), cr.Right - pad, cr.Bottom - a.s(78)}
	a.card(g, card)
	x := card.Left + a.s(28)
	y := card.Top + a.s(20)
	g.text("怎么用", rect{x, y, x + a.s(300), y + a.s(34)}, a.fontPage, colText,
		dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	y += a.s(46)

	steps := [][2]string{
		{"把对话导出的文件丢进来", "JSON / Markdown / 纯文本都认；点虚线框或者直接把文件拖进窗口"},
		{"先看试算", "右边会给出认出多少段、我/AI 各多少字、思考丢了多少、重复删了多少、切几块"},
		{"保留谁说的", "全部 / 只留我 / 只留 AI。只留我可以攒提示词，只留 AI 可以攒语料"},
		{"改参数立刻重算", "每块字数 200–20000，去重门槛 10–500，改完不用点按钮"},
		{"打包保存", "默认问你存哪；在设置里可以改成固定目录，并让导出后自动打开文件夹"},
	}
	for i, st := range steps {
		cy := y + a.s(10)
		g.circle(rect{x, cy - a.s(9), x + a.s(18), cy + a.s(9)}, colSegOn, colSegOn)
		g.text(strconv.Itoa(i+1), rect{x, cy - a.s(9), x + a.s(18), cy + a.s(9)}, a.fontSmall, colAccent,
			dtCenter|dtSingleLine|dtVCenter|dtNoPrefix)
		g.text(st[0], rect{x + a.s(28), y, x + a.s(560), y + a.s(20)}, a.fontBody, colText,
			dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
		g.text(st[1], rect{x + a.s(28), y + a.s(21), card.Right - a.s(28), y + a.s(43)}, a.fontSmall, colMuted,
			dtLeft|dtSingleLine|dtVCenter|dtNoPrefix|dtEndEllipsis)
		y += a.s(52)
	}

	tip := rect{x, y + a.s(6), card.Right - a.s(28), y + a.s(122)}
	g.roundRect(tip, a.s(12), colInset, colLine)
	tx := tip.Left + a.s(14)
	tw := tip.w() - a.s(28)
	g.text("切块规则", rect{tx, tip.Top + a.s(10), tx + tw, tip.Top + a.s(27)}, a.fontH2, colAccent,
		dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.text("优先在段落之间切；单段超过上限才退回句号切；``` 代码块整块搬走，超字数也不拆。",
		rect{tx, tip.Top + a.s(30), tx + tw, tip.Top + a.s(48)}, a.fontSmall, colMuted2,
		dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.text("自动识别：豆包 / ChatGPT / Claude / 通用 {role, content} / Markdown / 纯文本。认不出来直接报错，不写空文件。",
		rect{tx, tip.Top + a.s(49), tx + tw, tip.Top + a.s(67)}, a.fontSmall, colMuted2,
		dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.text("键盘：Tab 换焦点，空格按下按钮或勾选，方向键滚动预览，Ctrl+A 全选。",
		rect{tx, tip.Top + a.s(68), tx + tw, tip.Top + a.s(86)}, a.fontSmall, colMuted2,
		dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.text("设置在哪：右上角「设置」，可以改外观、ZIP 默认位置、默认参数、缩放和窗口记忆。",
		rect{tx, tip.Top + a.s(87), tx + tw, tip.Top + a.s(105)}, a.fontSmall, colMuted2,
		dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
}

func (a *app) card(g *gfx, r rect) { g.roundRect(r, a.s(16), colSurface, colLine) }

// ---------- 自绘控件 ----------

func (a *app) onDrawItem(d *drawItemStruct) {
	g := &gfx{hdc: d.HDC}
	r := d.RcItem
	text := a.dlgText(d.HwndItem)
	pressed := d.ItemState&0x0001 != 0
	hot := d.ItemState&0x0040 != 0
	switch d.CtlID {
	case idDrop:
		a.drawDrop(g, r, hot)
	case idRoleAll, idRoleMe, idRoleAi:
		sel := (d.CtlID == idRoleAll && a.roleIdx == 0) || (d.CtlID == idRoleMe && a.roleIdx == 1) ||
			(d.CtlID == idRoleAi && a.roleIdx == 2)
		a.drawSegBtn(g, r, text, sel, d.ItemState)
	case idChkThink, idChkDedupe, idChkTime:
		on, title, desc := false, "", ""
		switch d.CtlID {
		case idChkThink:
			on, title, desc = a.thinkOn, "剔除思考过程", "跳过 THINK / TIP / CONTENT_RISK 和各种 thinking、reasoning 块"
		case idChkDedupe:
			on, title, desc = a.dedupeOn, "智能去重", "重复出现的大段只留第一次，20 字以上才判定"
		case idChkTime:
			on, title, desc = a.timeOn, "保留时间戳", "导出里带时间的话，每条前面加一行时间"
		}
		a.drawOptRow(g, r, on, title, desc, hot)
	case idAction:
		disabled := a.res == nil || len(a.res.Chunks) == 0
		if disabled {
			g.roundRect(r, a.s(10), colInset, colLine)
			g.text(text, r, a.fontBtn, colFaint, dtCenter|dtSingleLine|dtVCenter|dtNoPrefix)
		} else {
			fill := uint32(colAccentFill)
			if hot || pressed {
				fill = colAccentHover
			}
			g.roundRect(r, a.s(10), fill, fill)
			g.text(text, r, a.fontBtn, colInk, dtCenter|dtSingleLine|dtVCenter|dtNoPrefix)
		}
	case idOpen:
		disabled := a.lastOut == ""
		if disabled {
			g.roundRect(r, a.s(10), colSurface, colLine)
			g.text(text, r, a.fontSmall, colFaint, dtCenter|dtSingleLine|dtVCenter|dtNoPrefix)
		} else {
			fill := uint32(colSurface)
			if hot {
				fill = colHover
			}
			if pressed {
				fill = colActive
			}
			g.roundRect(r, a.s(10), fill, colLine)
			g.text(text, r, a.fontSmall, colMuted2, dtCenter|dtSingleLine|dtVCenter|dtNoPrefix)
		}
	case idGear, idHelpBtn, idVerChip:
		fill := uint32(colSurface)
		if hot {
			fill = colHover
		}
		if pressed {
			fill = colActive
		}
		g.roundRect(r, a.s(10), fill, colLine)
		c := uint32(colMuted)
		if d.CtlID == idVerChip {
			c = colMuted
		}
		g.text(text, r, a.fontSmall, c, dtCenter|dtSingleLine|dtVCenter|dtNoPrefix)
	case idSSaveAsk, idSSaveFixed, idSSaveLast:
		sel := (d.CtlID == idSSaveAsk && a.st.SaveMode == "ask") ||
			(d.CtlID == idSSaveFixed && a.st.SaveMode == "fixed") ||
			(d.CtlID == idSSaveLast && a.st.SaveMode == "last")
		a.drawSegBtn(g, r, text, sel, d.ItemState)
	case idSDefAll, idSDefMe, idSDefAi:
		sel := (d.CtlID == idSDefAll && a.st.DefRole == 0) || (d.CtlID == idSDefMe && a.st.DefRole == 1) ||
			(d.CtlID == idSDefAi && a.st.DefRole == 2)
		a.drawSegBtn(g, r, text, sel, d.ItemState)
	case idSZoom100, idSZoom110, idSZoom125:
		sel := (d.CtlID == idSZoom100 && a.st.Zoom == 100) || (d.CtlID == idSZoom110 && a.st.Zoom == 110) ||
			(d.CtlID == idSZoom125 && a.st.Zoom == 125)
		a.drawSegBtn(g, r, text, sel, d.ItemState)
	case idSThemeSys, idSThemeLight, idSThemeDark:
		sel := (d.CtlID == idSThemeSys && a.st.Theme == "system") || (d.CtlID == idSThemeLight && a.st.Theme == "light") ||
			(d.CtlID == idSThemeDark && a.st.Theme == "dark")
		a.drawSegBtn(g, r, text, sel, d.ItemState)
	case idSAddDate:
		a.drawChkLine(g, r, a.st.AddDate, text)
	case idSAutoOpen:
		a.drawChkLine(g, r, a.st.AutoOpen, text)
	case idSOverwrite:
		a.drawChkLine(g, r, a.st.Overwrite, text)
	case idSRemember:
		a.drawChkLine(g, r, a.st.RememberWin, text)
	case idSDefThink:
		a.drawChkLine(g, r, a.st.DefThink, "默认勾上「剔除思考过程」")
	case idSDefDedupe:
		a.drawChkLine(g, r, a.st.DefDedupe, "默认勾上「智能去重」")
	case idSDefTime:
		a.drawChkLine(g, r, a.st.DefTime, "默认勾上「保留时间戳」")
	case idSDone:
		fill := uint32(colAccentFill)
		if hot || pressed {
			fill = colAccentHover
		}
		g.roundRect(r, a.s(10), fill, fill)
		g.text(text, r, a.fontBtn, colInk, dtCenter|dtSingleLine|dtVCenter|dtNoPrefix)
	case idSBack, idHelpBack, idSReset, idSPickDir:
		fill := uint32(colSurface)
		if hot {
			fill = colHover
		}
		if pressed {
			fill = colActive
		}
		g.roundRect(r, a.s(10), fill, colLine)
		g.text(text, r, a.fontSmall, colMuted2, dtCenter|dtSingleLine|dtVCenter|dtNoPrefix)
	}
}

func (a *app) drawDrop(g *gfx, r rect, hot bool) {
	border := uint32(colLine2)
	fill := uint32(colDropBg)
	if hot {
		border = colAccent
		fill = colHover
	}
	g.dashRoundRect(r, a.s(14), fill, border)
	icoSize := a.s(46)
	ic := rect{r.Left + (r.w()-icoSize)/2, r.Top + a.s(16), 0, 0}
	ic.Right = ic.Left + icoSize
	ic.Bottom = ic.Top + icoSize
	g.roundRect(ic, a.s(12), colSurface, colLine)
	cx := (ic.Left + ic.Right) / 2
	g.line(cx, ic.Top+a.s(30), cx, ic.Top+a.s(16), colAccent, 2)
	g.line(cx-a.s(5), ic.Top+a.s(21), cx, ic.Top+a.s(16), colAccent, 2)
	g.line(cx+a.s(5), ic.Top+a.s(21), cx, ic.Top+a.s(16), colAccent, 2)
	g.line(ic.Left+a.s(13), ic.Top+a.s(34), ic.Right-a.s(13), ic.Top+a.s(34), colAccent, 2)

	g.text("点击选择文件", rect{r.Left, ic.Bottom + a.s(7), r.Right, ic.Bottom + a.s(25)}, a.fontBtn, colText,
		dtCenter|dtSingleLine|dtVCenter|dtNoPrefix)
	hint := "也可以直接把文件拖进来"
	if a.path != "" {
		hint = "换一个文件"
	}
	g.text(hint, rect{r.Left, ic.Bottom + a.s(25), r.Right, ic.Bottom + a.s(41)}, a.fontSmall, colMuted,
		dtCenter|dtSingleLine|dtVCenter|dtNoPrefix)
	if a.path != "" {
		fi, err := os.Stat(a.path)
		size := int64(0)
		if err == nil {
			size = fi.Size()
		}
		name := fmt.Sprintf("%s · %.1f KB", filepath.Base(a.path), float64(size)/1024)
		g.text(name, rect{r.Left + a.s(14), r.Bottom - a.s(25), r.Right - a.s(14), r.Bottom - a.s(5)},
			a.fontMono, colAccent, dtCenter|dtSingleLine|dtVCenter|dtNoPrefix|dtEndEllipsis)
	}
}

func (a *app) drawSegBtn(g *gfx, r rect, text string, sel bool, state uint32) {
	if sel {
		g.roundRect(r, a.s(8), colSegSel, colLine)
	}
	if state&0x0040 != 0 && !sel {
		g.roundRect(r, a.s(8), colHover, colHover)
	}
	if state&0x0001 != 0 {
		g.roundRect(r, a.s(8), colActive, colActive)
	}
	c := uint32(colMuted2)
	if sel {
		c = colAccent
	}
	g.text(text, r, a.fontBtn, c, dtCenter|dtSingleLine|dtVCenter|dtNoPrefix)
}

func (a *app) drawOptRow(g *gfx, r rect, on bool, title, desc string, hot bool) {
	if hot {
		g.roundRect(r, a.s(8), colHover, colHover)
	}
	box := a.s(18)
	br := rect{r.Left + a.s(4), r.Top + (r.h()-box)/2, 0, 0}
	br.Right = br.Left + box
	br.Bottom = br.Top + box
	if on {
		g.roundRect(br, a.s(5), colAccentFill, colAccentFill)
		g.text("✓", br, a.fontSmall, colInk, dtCenter|dtSingleLine|dtVCenter|dtNoPrefix)
	} else {
		g.roundRect(br, a.s(5), colField, colLine2)
	}
	tx := br.Right + a.s(12)
	g.text(title, rect{tx, r.Top + a.s(6), r.Right - a.s(8), r.Top + a.s(27)}, a.fontBody, colText,
		dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.text(desc, rect{tx, r.Top + a.s(27), r.Right - a.s(8), r.Bottom - a.s(4)}, a.fontSmall, colMuted,
		dtLeft|dtSingleLine|dtVCenter|dtNoPrefix|dtEndEllipsis)
	g.line(r.Left, r.Bottom, r.Right, r.Bottom, colLine, 1)
}

func (a *app) drawChkLine(g *gfx, r rect, on bool, text string) {
	box := a.s(18)
	br := rect{r.Left, r.Top + (r.h()-box)/2, 0, 0}
	br.Right = br.Left + box
	br.Bottom = br.Top + box
	if on {
		g.roundRect(br, a.s(5), colAccentFill, colAccentFill)
		g.text("✓", br, a.fontSmall, colInk, dtCenter|dtSingleLine|dtVCenter|dtNoPrefix)
	} else {
		g.roundRect(br, a.s(5), colField, colLine2)
	}
	g.text(text, rect{br.Right + a.s(10), r.Top, r.Right, r.Bottom}, a.fontBody, colText,
		dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
}

// ---------- 命令 ----------

func (a *app) onCommand(id, code int) {
	switch id {
	case idGear:
		if a.page == 1 {
			a.commitSettings()
			a.setPage(0)
		} else {
			a.setPage(1)
		}
	case idHelpBtn, idVerChip:
		a.setPage(2)
	case idHelpBack, idSBack:
		a.setPage(0)
	case idSDone:
		a.commitSettings()
		a.setPage(0)
	case idDrop:
		if a.modal {
			return
		}
		a.modal = true
		a.pickFile()
		a.modal = false
	case idRoleAll, idRoleMe, idRoleAi:
		switch id {
		case idRoleAll:
			a.roleIdx = 0
		case idRoleMe:
			a.roleIdx = 1
		default:
			a.roleIdx = 2
		}
		a.repaintSeg()
		a.recompute()
	case idChkThink:
		a.thinkOn = !a.thinkOn
		pInvalidateRect.Call(a.ctl[idChkThink], 0, 1)
		a.recompute()
	case idChkDedupe:
		a.dedupeOn = !a.dedupeOn
		pInvalidateRect.Call(a.ctl[idChkDedupe], 0, 1)
		a.recompute()
	case idChkTime:
		a.timeOn = !a.timeOn
		pInvalidateRect.Call(a.ctl[idChkTime], 0, 1)
		a.recompute()
	case idAction:
		a.exportZip()
	case idOpen:
		a.openFolder()
	case idSize, idMin:
		if code == 0x0300 {
			pKillTimer.Call(a.hwnd, timerRecompute)
			pSetTimer.Call(a.hwnd, timerRecompute, 250, 0)
		}
	case idSSaveAsk:
		a.st.SaveMode = "ask"
		a.saveAndRepaint()
	case idSSaveFixed:
		a.st.SaveMode = "fixed"
		a.saveAndRepaint()
	case idSSaveLast:
		a.st.SaveMode = "last"
		a.saveAndRepaint()
	case idSPickDir:
		if a.modal {
			return
		}
		a.modal = true
		d := chooseFolder(a.hwnd, "选一个默认保存 ZIP 的文件夹")
		a.modal = false
		if d != "" {
			a.st.SaveDir = d
			a.st.SaveMode = "fixed"
			pSetWindowTextW.Call(a.ctl[idSDir], uintptr(unsafe.Pointer(utf16p(d))))
			a.saveAndRepaint()
		}
	case idSAddDate:
		a.st.AddDate = !a.st.AddDate
		a.saveAndRepaint()
	case idSAutoOpen:
		a.st.AutoOpen = !a.st.AutoOpen
		a.saveAndRepaint()
	case idSOverwrite:
		a.st.Overwrite = !a.st.Overwrite
		a.saveAndRepaint()
	case idSDefAll:
		a.st.DefRole = 0
		a.saveAndRepaint()
	case idSDefMe:
		a.st.DefRole = 1
		a.saveAndRepaint()
	case idSDefAi:
		a.st.DefRole = 2
		a.saveAndRepaint()
	case idSDefThink:
		a.st.DefThink = !a.st.DefThink
		a.saveAndRepaint()
	case idSDefDedupe:
		a.st.DefDedupe = !a.st.DefDedupe
		a.saveAndRepaint()
	case idSDefTime:
		a.st.DefTime = !a.st.DefTime
		a.saveAndRepaint()
	case idSThemeSys:
		a.st.Theme = "system"
		a.saveAsync()
		a.applyThemeRuntime(true)
	case idSThemeLight:
		a.st.Theme = "light"
		a.saveAsync()
		a.applyThemeRuntime(true)
	case idSThemeDark:
		a.st.Theme = "dark"
		a.saveAsync()
		a.applyThemeRuntime(true)
	case idSZoom100:
		a.setZoom(100)
	case idSZoom110:
		a.setZoom(110)
	case idSZoom125:
		a.setZoom(125)
	case idSRemember:
		a.st.RememberWin = !a.st.RememberWin
		a.saveAndRepaint()
	case idSReset:
		win := [4]int32{a.st.WinX, a.st.WinY, a.st.WinW, a.st.WinH}
		a.st = defaultSettings()
		a.st.WinX, a.st.WinY, a.st.WinW, a.st.WinH = win[0], win[1], win[2], win[3]
		a.roleIdx = a.st.DefRole
		a.thinkOn, a.dedupeOn, a.timeOn = a.st.DefThink, a.st.DefDedupe, a.st.DefTime
		a.refreshSettingsTexts()
		a.applyThemeRuntime(false)
		a.setZoom(a.st.Zoom)
	case idSDefSize, idSDefMin, idSNameBase:
		if code == 0x0200 {
			a.commitSettings()
		}
	}
}

func (a *app) saveAndRepaint() {
	a.saveAsync() // 不在这里写盘：磁盘慢/杀软扫描会把窗口拖成 (未响应)
	a.repaintAll()
}

func (a *app) commitSettings() {
	a.st.NameBase = strings.TrimSpace(getText(a.ctl[idSNameBase]))
	if a.st.NameBase == "" {
		a.st.NameBase = "对话记录_纯净版打包"
		pSetWindowTextW.Call(a.ctl[idSNameBase], uintptr(unsafe.Pointer(utf16p(a.st.NameBase))))
	}
	if n := atoiDefault(getText(a.ctl[idSDefSize]), a.st.DefSize); n >= 200 && n <= 20000 {
		a.st.DefSize = n
	}
	if n := atoiDefault(getText(a.ctl[idSDefMin]), a.st.DefMin); n >= 10 && n <= 500 {
		a.st.DefMin = n
	}
	a.saveAsync()
}

func (a *app) setZoom(z int) {
	a.st.Zoom = z
	a.zoom = z
	a.applyScale()
	a.buildFonts()
	a.buildBrushes()
	for _, h := range a.ctl {
		pSendMessageW.Call(h, wmSetFont, a.fontBody, 1)
	}
	a.applyLayout()
	a.fitWindow(1000, 780)
	pInvalidateRect.Call(a.hwnd, 0, 0)
	a.saveAndRepaint()
}

func (a *app) onDpiChanged(wParam, lParam uintptr) {
	a.dpi = uint32(wParam & 0xFFFF)
	a.applyScale()
	a.buildFonts()
	a.buildBrushes()
	a.applyLayout()
	r := (*rect)(unsafe.Pointer(lParam))
	pSetWindowPos.Call(a.hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.w()), uintptr(r.h()), 0x0004)
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

// ---------- 业务 ----------

func (a *app) repaintSeg() {
	for _, id := range []int{idRoleAll, idRoleMe, idRoleAi} {
		pInvalidateRect.Call(a.ctl[id], 0, 1)
	}
}

func (a *app) setStatus(s string, color uint32) {
	a.statusCl = color
	pSetWindowTextW.Call(a.ctl[idStatus], uintptr(unsafe.Pointer(utf16p(s))))
	pInvalidateRect.Call(a.ctl[idStatus], 0, 1)
}

func (a *app) readOpts() {
	a.opts.Size = atoiDefault(getText(a.ctl[idSize]), a.st.DefSize)
	a.opts.Min = atoiDefault(getText(a.ctl[idMin]), a.st.DefMin)
	a.opts.DropThink = a.thinkOn
	a.opts.Dedupe = a.dedupeOn
	a.opts.KeepTime = a.timeOn
	switch a.roleIdx {
	case 1:
		a.opts.Role = "me"
	case 2:
		a.opts.Role = "ai"
	default:
		a.opts.Role = "all"
	}
	a.opts.Normalize()
}

func (a *app) recompute() {
	if a.path == "" {
		return
	}
	raw, err := os.ReadFile(a.path)
	if err != nil {
		a.res = nil
		a.setStatus("读不了这个文件："+err.Error(), colErr)
		return
	}
	a.readOpts()
	res, err := core.Analyze(string(raw), a.opts)
	if err != nil {
		a.res = nil
		a.setStatus("失败："+err.Error(), colErr)
		pSetWindowTextW.Call(a.ctl[idPreview], uintptr(unsafe.Pointer(utf16p(""))))
		pEnableWindow.Call(a.ctl[idAction], 0)
		a.lastOut = ""
		pEnableWindow.Call(a.ctl[idOpen], 0)
		pInvalidateRect.Call(a.hwnd, 0, 0)
		return
	}
	a.res = res
	pSetWindowTextW.Call(a.ctl[idPreview], uintptr(unsafe.Pointer(utf16p(res.Snippet))))
	if res.TotalChars == 0 {
		a.setStatus("没有正文，换个文件或调整选项", colWarn)
		pEnableWindow.Call(a.ctl[idAction], 0)
	} else {
		a.setStatus(fmt.Sprintf("试算完成 · 将切 %d 块 · 正文 %d 字", len(res.Chunks), res.TotalChars), colOK)
		pEnableWindow.Call(a.ctl[idAction], 1)
	}
	pInvalidateRect.Call(a.hwnd, 0, 0)
	pInvalidateRect.Call(a.ctl[idAction], 0, 1)
}

func (a *app) pickFile() {
	buf := make([]uint16, 4096)
	ofn := openFileName{
		StructSize: uint32(unsafe.Sizeof(openFileName{})),
		Owner:      a.hwnd,
		File:       &buf[0],
		MaxFile:    uint32(len(buf)),
		Filter:     utf16p("对话文件 (*.json;*.txt;*.md)\x00*.json;*.txt;*.md\x00所有文件 (*.*)\x00*.*\x00\x00"),
		Title:      utf16p("选一个对话导出文件"),
		Flags:      ofnFileMustExist | ofnPathMustExist | ofnExplorer | ofnNoChangeDir,
	}
	r, _, _ := pGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		if ec, _, _ := pCommDlgExtendedError.Call(); ec != 0 {
			a.setStatus(fmt.Sprintf("打开选择框失败，错误码 0x%X", ec), colErr)
		}
		return
	}
	a.takeFile(syscall.UTF16ToString(buf))
}

func (a *app) takeFile(path string) {
	a.path = path
	fi, err := os.Stat(path)
	size := int64(0)
	if err == nil {
		size = fi.Size()
	}
	if size > 32*1024*1024 {
		a.setStatus("文件超过 32MB，可能有点慢", colWarn)
	}
	a.lastOut = ""
	pEnableWindow.Call(a.ctl[idOpen], 0)
	pInvalidateRect.Call(a.ctl[idDrop], 0, 1)
	a.recompute()
}

func (a *app) defaultOutName() string {
	base := strings.TrimSpace(a.st.NameBase)
	if base == "" {
		base = "对话记录_纯净版打包"
	}
	if a.st.AddDate {
		base += "_" + time.Now().Format("20060102")
	}
	return base + ".zip"
}

func (a *app) exportZip() {
	if a.res == nil || len(a.res.Chunks) == 0 {
		return
	}
	if a.busy {
		a.setStatus("上一单还在写，等它写完再来", colWarn)
		return
	}
	dir := ""
	switch a.st.SaveMode {
	case "fixed":
		dir = a.st.SaveDir
	case "last":
		dir = a.st.LastDir
	}
	var out string
	if dir != "" && dirExists(dir) {
		out = uniquePath(filepath.Join(dir, a.defaultOutName()), a.st.Overwrite)
	} else {
		out = a.askSavePath()
	}
	if out == "" {
		return
	}
	chunks := a.res.Chunks
	a.busy = true
	pEnableWindow.Call(a.ctl[idAction], 0)
	pInvalidateRect.Call(a.ctl[idAction], 0, 1)
	a.setStatus("正在打包…", colMuted)
	go func() {
		err := core.WriteZip(out, chunks)
		a.expMu.Lock()
		a.expOut, a.expErr = out, err
		a.expMu.Unlock()
		pPostMessageW.Call(a.hwnd, wmExportDone, 0, 0)
	}()
}

// finishExport 在 UI 线程上收尾：后台写完以后由 wmExportDone 叫进来。
func (a *app) finishExport() {
	a.expMu.Lock()
	out, err := a.expOut, a.expErr
	a.expMu.Unlock()
	a.busy = false
	pEnableWindow.Call(a.ctl[idAction], 1)
	pInvalidateRect.Call(a.ctl[idAction], 0, 1)
	if err != nil {
		a.lastOut = ""
		pEnableWindow.Call(a.ctl[idOpen], 0)
		pInvalidateRect.Call(a.ctl[idOpen], 0, 1)
		a.setStatus("写文件失败："+err.Error(), colErr)
		return
	}
	a.lastOut = out
	a.st.LastDir = filepath.Dir(out)
	a.saveAsync()
	pEnableWindow.Call(a.ctl[idOpen], 1)
	pInvalidateRect.Call(a.ctl[idOpen], 0, 1)
	a.setStatus(fmt.Sprintf("DONE · %d 块 · 已保存到 %s", len(a.res.Chunks), filepath.Base(out)), colOK)
	if a.st.AutoOpen {
		openInExplorer(out)
	}
}

func (a *app) askSavePath() string {
	buf := make([]uint16, 4096)
	copy(buf, syscall.StringToUTF16(a.defaultOutName()))
	initDir := a.st.LastDir
	if initDir == "" {
		initDir = a.st.SaveDir
	}
	ofn := openFileName{
		StructSize: uint32(unsafe.Sizeof(openFileName{})),
		Owner:      a.hwnd,
		File:       &buf[0],
		MaxFile:    uint32(len(buf)),
		Filter:     utf16p("ZIP 压缩包 (*.zip)\x00*.zip\x00\x00"),
		Title:      utf16p("保存打包结果"),
		DefExtPtr:  utf16p("zip"),
		InitialDir: utf16p(initDir),
		Flags:      ofnOverwritePrompt | ofnPathMustExist | ofnExplorer | ofnNoChangeDir,
	}
	r, _, _ := pGetSaveFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		if ec, _, _ := pCommDlgExtendedError.Call(); ec != 0 {
			a.setStatus(fmt.Sprintf("打开保存框失败，错误码 0x%X", ec), colErr)
		}
		return ""
	}
	out := syscall.UTF16ToString(buf)
	if !strings.HasSuffix(strings.ToLower(out), ".zip") {
		out += ".zip"
	}
	return out
}

func (a *app) openFolder() {
	if a.lastOut == "" {
		return
	}
	openInExplorer(a.lastOut)
}

func openInExplorer(path string) {
	verb := utf16p("open")
	file := utf16p(path)
	pShellExecuteW.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(file)), 0, 0, swShow)
}

// ---------- 窗口位置 ----------

func (a *app) restoreWindow() bool {
	if !a.st.RememberWin || a.st.WinW < 600 || a.st.WinH < 400 {
		return false
	}
	x, y := a.st.WinX, a.st.WinY
	w, h := a.st.WinW, a.st.WinH
	// 上次可能在副屏/分辨率变了，超出工作区就拉回来
	var wa rect
	ok, _, _ := pSystemParametersInfo.Call(0x0030, 0, uintptr(unsafe.Pointer(&wa)), 0)
	if ok != 0 {
		// 屏幕比上次小（换显示器/改缩放）时先压高度，别让窗口钻到任务栏下面
		if maxH := wa.Bottom - wa.Top; maxH > 400 && h > maxH {
			h = maxH
		}
		if maxW := wa.Right - wa.Left; maxW > 600 && w > maxW {
			w = maxW
		}
		// 记住的尺寸可能比当前缩放需要的还小（换过缩放/显示器），放不下就按设计外框来
		needW, needH := a.designOuterSize()
		if w < needW {
			w = needW
		}
		if h < needH {
			h = needH
		}
		if x < wa.Left {
			x = wa.Left
		}
		if y < wa.Top {
			y = wa.Top
		}
		if x+w > wa.Right {
			x = wa.Right - w
		}
		if y+h > wa.Bottom {
			y = wa.Bottom - h
		}
		if x < wa.Left {
			x = wa.Left
		}
		if y < wa.Top {
			y = wa.Top
		}
	}
	pSetWindowPos.Call(a.hwnd, 0, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0x0004)
	return true
}

// centerWindow 首启时窗口按逻辑 1000×780 建，缩放后尺寸变大，要重新居中
func (a *app) centerWindow() {
	var wa, wr rect
	if ok, _, _ := pSystemParametersInfo.Call(0x0030, 0, uintptr(unsafe.Pointer(&wa)), 0); ok == 0 {
		return
	}
	pGetWindowRect.Call(a.hwnd, uintptr(unsafe.Pointer(&wr)))
	w, h := wr.w(), wr.h()
	// 小屏/远程桌面里整窗放不下时先压一压，别让底部状态行跑到屏幕外面
	if maxW := wa.w() - a.s(24); maxW > a.s(600) && w > maxW {
		w = maxW
	}
	if maxH := wa.h() - a.s(24); maxH > a.s(500) && h > maxH {
		h = maxH
	}
	x := wa.Left + (wa.w()-w)/2
	y := wa.Top + (wa.h()-h)/2
	if y < wa.Top {
		y = wa.Top
	}
	pSetWindowPos.Call(a.hwnd, 0, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0x0004)
}

func (a *app) saveWindow() {
	if a.st.RememberWin {
		var r rect
		pGetWindowRect.Call(a.hwnd, uintptr(unsafe.Pointer(&r)))
		a.st.WinX, a.st.WinY = r.Left, r.Top
		a.st.WinW, a.st.WinH = r.w(), r.h()
		a.saveAsync()
	}
	flushSettings() // 关窗口前必须真写完，否则改过的设置会丢
}

// ---------- 颜色回调 ----------

func (a *app) onCtlColor(hdc, hwnd uintptr, isEdit bool) uintptr {
	if isEdit {
		pSetBkMode.Call(hdc, transparent)
		pSetBkColor.Call(hdc, uintptr(colField))
		pSetTextColor.Call(hdc, uintptr(colText))
		return a.brEdit
	}
	id := ctlID(hwnd)
	pSetBkMode.Call(hdc, transparent)
	pSetBkColor.Call(hdc, uintptr(colSurface))
	switch id {
	case idStatus:
		pSetTextColor.Call(hdc, uintptr(a.statusCl))
	case idSDir:
		pSetTextColor.Call(hdc, uintptr(colMuted))
	default:
		pSetTextColor.Call(hdc, uintptr(colMuted))
	}
	return a.brPanel
}

// ---------- 小工具 ----------

func fmtNum(n int) string {
	if n >= 10000 {
		return fmt.Sprintf("%.1f 万", float64(n)/10000)
	}
	return fmt.Sprintf("%d", n)
}

func darken(c uint32) uint32 {
	r := (c & 0xFF) * 82 / 100
	g := ((c >> 8) & 0xFF) * 82 / 100
	b := ((c >> 16) & 0xFF) * 82 / 100
	return r | g<<8 | b<<16
}

func lerpColor(a, b uint32, t float64) uint32 {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	ar, ag, ab := float64(a&0xFF), float64((a>>8)&0xFF), float64((a>>16)&0xFF)
	br, bg, bb := float64(b&0xFF), float64((b>>8)&0xFF), float64((b>>16)&0xFF)
	return uint32(ar+(br-ar)*t) | uint32(ag+(bg-ag)*t)<<8 | uint32(ab+(bb-ab)*t)<<16
}

func (a *app) dlgText(h uintptr) string {
	if h == 0 {
		return ""
	}
	buf := make([]uint16, 512)
	n, _, _ := pGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), 511)
	return syscall.UTF16ToString(buf[:n])
}

func getText(h uintptr) string {
	if h == 0 {
		return ""
	}
	buf := make([]uint16, 512)
	n, _, _ := pGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), 511)
	return syscall.UTF16ToString(buf[:n])
}

func atoiDefault(s string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return def
	}
	return n
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func uniquePath(p string, overwrite bool) string {
	if overwrite {
		return p
	}
	if _, err := os.Stat(p); err != nil {
		return p
	}
	ext := filepath.Ext(p)
	base := strings.TrimSuffix(p, ext)
	for i := 1; i < 1000; i++ {
		cand := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if _, err := os.Stat(cand); err != nil {
			return cand
		}
	}
	return p
}

func chooseFolder(owner uintptr, title string) string {
	var bi browseInfo
	bi.Owner = owner
	bi.Title = utf16p(title)
	bi.Flags = 0x00000001 | 0x00000010
	pidl, _, _ := pSHBrowseForFolder.Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return ""
	}
	defer pCoTaskMemFree.Call(pidl)
	buf := make([]uint16, 1024)
	ok, _, _ := pSHGetPathFromIDList.Call(pidl, uintptr(unsafe.Pointer(&buf[0])))
	if ok == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}
