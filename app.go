//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"tinytools/chat-clean/core"
)

// 配色跟网页版同一套（COLORREF 是 0x00BBGGRR，不是 RGB）
const (
	colBg       = 0x100A07 // #070a10
	colSurface  = 0x1F150F // #0f151f
	colBorder   = 0x32251D // #1d2532
	colText     = 0xF7EEE8 // #e8eef7
	colDim      = 0xB8A08E // #8ea0b8
	colFaint    = 0x6E5F52 // #525f6e
	colAccent   = 0xEED322 // #22d3ee
	colPrimary  = 0xD84E1D // #1d4ed8
	colPrimary2 = 0xEB6325 // #2563eb
	colWarn     = 0x4AA4E0 // #e0a44a
	colOK       = 0x99D334 // #34d399
	colErr      = 0x7171F8 // #f87171
	colBtn      = 0x251B15 // #151b25
	colBtnB     = 0x392B22 // #222b39
)

const (
	idFile = 1001 + iota
	idPath
	idRoleAll
	idRoleMe
	idRoleAi
	idChkThink
	idChkDedupe
	idChkTime
	idSize
	idMin
	idAction
	idOpen
	idStatus
	idPreview
	idFoot
	idAdapter
)

const timerRecompute = 1

type app struct {
	hwnd  uintptr
	scale float64
	dpi   uint32

	fontTitle uintptr
	fontH     uintptr
	fontBody  uintptr
	fontSmall uintptr
	fontNum   uintptr
	fontBtn   uintptr

	brBg    uintptr
	brPanel uintptr
	brEdit  uintptr
	brBtn   uintptr

	fileBtn, pathLabel, roleAll, roleMe, roleAi uintptr
	chkThink, chkDedupe, chkTime                uintptr
	sizeEdit, minEdit                           uintptr
	actionBtn, openBtn, statusLabel, preview    uintptr
	footLabel, adapterLabel                     uintptr

	path     string
	res      *core.Result
	opts     core.Opts
	roleIdx  int
	thinkOn  bool
	dedupeOn bool
	timeOn   bool
	statusCl uint32
	lastOut  string
}

var theApp *app

func (a *app) s(v float64) int32 { return int32(v*a.scale + 0.5) }

type geo struct {
	header, left, right     rect
	fileTitle, fileBtn      rect
	pathLabel               rect
	statTitle               rect
	stats                   [4]rect
	adapter                 rect
	optTitle, seg           rect
	segBtn                  [3]rect
	checks                  [3]rect
	sizeLab, sizeBox        rect
	minLab, minBox          rect
	action, openBtn, status rect
	previewTitle, preview   rect
	foot                    rect
}

// fitWindow 按逻辑客户区尺寸调整窗口（含边框）
func (a *app) fitWindow(lw, lh int32) {
	r := rect{0, 0, int32(float64(lw) * a.scale), int32(float64(lh) * a.scale)}
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r)), wsOverlappedWindow, 0, wsExAppWindow)
	pSetWindowPos.Call(a.hwnd, 0, 0, 0, uintptr(r.w()), uintptr(r.h()), 0x0002|0x0004)
}

func (a *app) layout() geo {
	var cr rect
	pGetClientRect.Call(a.hwnd, uintptr(unsafe.Pointer(&cr)))
	W, H := cr.Right, cr.Bottom
	pad := a.s(20)
	headerH := a.s(52)
	leftW := a.s(360)
	g := geo{}
	g.header = rect{0, 0, W, headerH}
	g.left = rect{pad, headerH + a.s(10), pad + leftW, H - a.s(10)}
	g.right = rect{g.left.Right + a.s(18), headerH + a.s(10), W - pad, H - a.s(10)}

	x := g.left.Left
	y := g.left.Top
	g.fileTitle = rect{x, y, g.left.Right, y + a.s(18)}
	y += a.s(24)
	g.fileBtn = rect{x, y, x + a.s(132), y + a.s(40)}
	g.pathLabel = rect{g.fileBtn.Right + a.s(12), y + a.s(5), g.left.Right, y + a.s(36)}

	y = g.fileBtn.Bottom + a.s(16)
	g.statTitle = rect{x, y, g.left.Right, y + a.s(18)}
	y += a.s(24)
	cw := (leftW - a.s(12)) / 2
	ch := a.s(74)
	g.stats[0] = rect{x, y, x + cw, y + ch}
	g.stats[1] = rect{x + cw + a.s(12), y, g.left.Right, y + ch}
	g.stats[2] = rect{x, y + ch + a.s(12), x + cw, y + 2*ch + a.s(12)}
	g.stats[3] = rect{x + cw + a.s(12), y + ch + a.s(12), g.left.Right, y + 2*ch + a.s(12)}
	y += 2*ch + a.s(12) + a.s(8)
	g.adapter = rect{x, y, g.left.Right, y + a.s(18)}

	y = g.adapter.Bottom + a.s(14)
	g.optTitle = rect{x, y, g.left.Right, y + a.s(18)}
	y += a.s(24)
	g.seg = rect{x, y, g.left.Right, y + a.s(36)}
	bw := (leftW - a.s(12)) / 3
	g.segBtn[0] = rect{x, y, x + bw, y + a.s(36)}
	g.segBtn[1] = rect{x + bw + a.s(6), y, x + 2*bw + a.s(6), y + a.s(36)}
	g.segBtn[2] = rect{x + 2*bw + a.s(12), y, g.left.Right, y + a.s(36)}

	y = g.seg.Bottom + a.s(12)
	for i := 0; i < 3; i++ {
		g.checks[i] = rect{x, y, x + a.s(250), y + a.s(26)}
		y += a.s(30)
	}

	y += a.s(6)
	g.sizeLab = rect{x, y, x + a.s(70), y + a.s(32)}
	g.sizeBox = rect{x + a.s(74), y, x + a.s(150), y + a.s(32)}
	g.minLab = rect{x + a.s(176), y, x + a.s(246), y + a.s(32)}
	g.minBox = rect{x + a.s(250), y, x + a.s(326), y + a.s(32)}

	actTop := g.minBox.Bottom + a.s(22)
	g.action = rect{x, actTop, g.left.Right - a.s(112), actTop + a.s(48)}
	g.openBtn = rect{g.action.Right + a.s(8), g.action.Top, g.left.Right, g.action.Bottom}
	stTop := g.action.Bottom + a.s(8)
	if stTop > g.left.Bottom-a.s(20) {
		stTop = g.left.Bottom - a.s(20)
	}
	g.status = rect{x, stTop, g.left.Right, stTop + a.s(20)}

	g.previewTitle = rect{g.right.Left, g.right.Top, g.right.Right, g.right.Top + a.s(18)}
	g.preview = rect{g.right.Left, g.right.Top + a.s(24), g.right.Right, g.right.Bottom - a.s(44)}
	g.foot = rect{g.right.Left, g.right.Bottom - a.s(34), g.right.Right, g.right.Bottom}
	return g
}

func inset(r rect, n int32) rect {
	return rect{r.Left + n, r.Top + n, r.Right - n, r.Bottom - n}
}

func (a *app) applyLayout() {
	g := a.layout()
	put := func(h uintptr, r rect) {
		pMoveWindow.Call(h, uintptr(r.Left), uintptr(r.Top), uintptr(r.w()), uintptr(r.h()), 1)
	}
	put(a.fileBtn, g.fileBtn)
	put(a.pathLabel, g.pathLabel)
	put(a.roleAll, g.segBtn[0])
	put(a.roleMe, g.segBtn[1])
	put(a.roleAi, g.segBtn[2])
	put(a.chkThink, g.checks[0])
	put(a.chkDedupe, g.checks[1])
	put(a.chkTime, g.checks[2])
	put(a.sizeEdit, inset(g.sizeBox, a.s(1)))
	put(a.minEdit, inset(g.minBox, a.s(1)))
	put(a.actionBtn, g.action)
	put(a.openBtn, g.openBtn)
	put(a.statusLabel, g.status)
	put(a.preview, inset(g.preview, a.s(1)))
	put(a.footLabel, g.foot)
	put(a.adapterLabel, g.adapter)
}

func (a *app) dpiScale() float64 {
	v, _, _ := pGetDpiForWindow.Call(a.hwnd)
	if v == 0 {
		return 1
	}
	return float64(v) / 96.0
}

func (a *app) buildFonts() {
	for _, h := range []uintptr{a.fontTitle, a.fontH, a.fontBody, a.fontSmall, a.fontNum, a.fontBtn} {
		if h != 0 {
			pDeleteObject.Call(h)
		}
	}
	a.fontTitle = createFont(a.s(19), 600)
	a.fontH = createFont(a.s(12), 600)
	a.fontBody = createFont(a.s(13), 400)
	a.fontSmall = createFont(a.s(11), 400)
	a.fontNum = createFont(a.s(25), 600)
	a.fontBtn = createFont(a.s(13), 500)
}

func (a *app) buildBrushes() {
	for _, h := range []uintptr{a.brBg, a.brPanel, a.brEdit, a.brBtn} {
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
	a.brEdit = mk(colBg)
	a.brBtn = mk(colBtn)
}

func (a *app) createChildren() {
	mk := func(class, text string, style uint32, id int) uintptr {
		h, _, _ := pCreateWindowExW.Call(0,
			uintptr(unsafe.Pointer(utf16p(class))),
			uintptr(unsafe.Pointer(utf16p(text))),
			uintptr(style|wsChild|wsVisible),
			0, 0, 10, 10, a.hwnd, uintptr(id), 0, 0)
		if h != 0 {
			pSendMessageW.Call(h, wmSetFont, a.fontBody, 1)
		}
		return h
	}
	a.fileBtn = mk("BUTTON", "选择文件", bsOwnerDraw|wsTabstop, idFile)
	a.pathLabel = mk("STATIC", "还没选文件 · 也可以把文件拖进窗口", 0x0080, idPath)
	a.roleAll = mk("BUTTON", "全部", bsOwnerDraw|wsTabstop, idRoleAll)
	a.roleMe = mk("BUTTON", "只留我", bsOwnerDraw|wsTabstop, idRoleMe)
	a.roleAi = mk("BUTTON", "只留 AI", bsOwnerDraw|wsTabstop, idRoleAi)
	a.chkThink = mk("BUTTON", "去掉思考过程", bsOwnerDraw|wsTabstop, idChkThink)
	a.chkDedupe = mk("BUTTON", "删除重复段", bsOwnerDraw|wsTabstop, idChkDedupe)
	a.chkTime = mk("BUTTON", "保留时间戳", bsOwnerDraw|wsTabstop, idChkTime)
	a.sizeEdit = mk("EDIT", "3000", esNumber|esAutoHScroll|wsTabstop, idSize)
	a.minEdit = mk("EDIT", "20", esNumber|esAutoHScroll|wsTabstop, idMin)
	a.actionBtn = mk("BUTTON", "打包保存 ZIP", bsOwnerDraw|wsTabstop, idAction)
	a.openBtn = mk("BUTTON", "打开文件夹", bsOwnerDraw|wsTabstop, idOpen)
	a.statusLabel = mk("STATIC", "选一个文件，左边会自动试算", 0x0080, idStatus)
	a.preview = mk("EDIT", "", esMultiline|esAutoVScroll|esReadOnly|wsVScroll|wsTabstop, idPreview)
	a.footLabel = mk("STATIC", "", 0x0080, idFoot)
	a.adapterLabel = mk("STATIC", "识别为 —", 0x0080, idAdapter)

	a.thinkOn = true
	a.dedupeOn = true
	a.roleIdx = 0
	a.statusCl = colDim

	pSendMessageW.Call(a.preview, wmSetFont, a.fontBody, 1)
	pEnableWindow.Call(a.actionBtn, 0)
	pEnableWindow.Call(a.openBtn, 0)
}

func (a *app) create() {
	logf("create: hwnd=%x", a.hwnd)
	a.scale = a.dpiScale()
	logf("scale=%.2f", a.scale)
	a.buildFonts()
	a.buildBrushes()
	a.createChildren()
	a.applyLayout()
	a.fitWindow(1000, 780)
	pDragAcceptFiles.Call(a.hwnd, 1)
	logf("children ok")
	if initialPath != "" {
		a.takeFile(initialPath)
		logf("initial file loaded: %s", initialPath)
	}
}

// ---------- 绘制 ----------

func (a *app) paint() {
	var ps paintStruct
	hdc, _, _ := pBeginPaint.Call(a.hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	g := &gfx{hdc: hdc}
	var cr rect
	pGetClientRect.Call(a.hwnd, uintptr(unsafe.Pointer(&cr)))
	g.fillRect(cr, colBg)
	lay := a.layout()

	g.text("ChatClean 对话清洗", rect{lay.header.Left + a.s(20), a.s(11), lay.header.Right - a.s(320), a.s(40)},
		a.fontTitle, colText, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.text("v"+version, rect{lay.header.Right - a.s(90), a.s(15), lay.header.Right - a.s(20), a.s(38)},
		a.fontSmall, colFaint, dtRight|dtSingleLine|dtVCenter|dtNoPrefix)
	g.text("本地处理 · 文件不上传", rect{lay.header.Right - a.s(330), a.s(15), lay.header.Right - a.s(100), a.s(38)},
		a.fontSmall, colFaint, dtRight|dtSingleLine|dtVCenter|dtNoPrefix)
	g.fillRect(rect{0, lay.header.Bottom - 1, cr.Right, lay.header.Bottom}, colBorder)

	section := func(label string, r rect) {
		g.text(label, r, a.fontH, colAccent, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	}
	section("① 选文件", lay.fileTitle)
	section("② 试算", lay.statTitle)
	section("③ 选项", lay.optTitle)
	section("④ 预览", lay.previewTitle)

	vals := []string{"0", "0", "0", "0"}
	labels := []string{"我 · 字", "AI · 字", "思考 · 丢弃", "重复 · 删除"}
	warn := []bool{false, false, a.res != nil && a.res.ThinkChars > 0, a.res != nil && a.res.RemovedChars > 0}
	if a.res != nil {
		vals = []string{fmtNum(a.res.MeChars), fmtNum(a.res.AiChars), fmtNum(a.res.ThinkChars), fmtNum(a.res.RemovedChars)}
	}
	for i := 0; i < 4; i++ {
		r := lay.stats[i]
		g.roundRect(r, a.s(10), colSurface, colBorder)
		c := uint32(colText)
		if warn[i] {
			c = colWarn
		}
		g.text(vals[i], rect{r.Left + a.s(14), r.Top + a.s(6), r.Right - a.s(10), r.Top + a.s(44)},
			a.fontNum, c, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
		g.text(labels[i], rect{r.Left + a.s(14), r.Top + a.s(46), r.Right - a.s(10), r.Bottom - a.s(6)},
			a.fontSmall, colDim, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	}

	g.roundRect(lay.preview, a.s(12), colSurface, colBorder)
	// 数字输入框的边框：控件是 1px 内缩的，外面这圈就是它的框
	g.roundRect(lay.sizeBox, a.s(8), colBg, colBtnB)
	g.roundRect(lay.minBox, a.s(8), colBg, colBtnB)
	g.text("每块字数", lay.sizeLab, a.fontSmall, colDim, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
	g.text("去重门槛", lay.minLab, a.fontSmall, colDim, dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)

	pEndPaint.Call(a.hwnd, uintptr(unsafe.Pointer(&ps)))
}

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

func (a *app) dlgText(h uintptr) string {
	buf := make([]uint16, 256)
	n, _, _ := pGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), 255)
	return syscall.UTF16ToString(buf[:n])
}

func (a *app) drawButton(d *drawItemStruct, primary, selected, disabled bool) {
	g := &gfx{hdc: d.HDC}
	r := d.RcItem
	bg, bd, fg := uint32(colBtn), uint32(colBtnB), uint32(colText)
	if primary || selected {
		bg, bd = colPrimary, colPrimary2
	}
	if d.ItemState&0x0001 != 0 { // ODS_SELECTED
		bg = darken(bg)
	}
	if disabled {
		bg, bd, fg = colSurface, colBorder, colFaint
	}
	g.roundRect(r, a.s(9), bg, bd)
	g.text(a.dlgText(d.HwndItem), r, a.fontBtn, fg, dtCenter|dtSingleLine|dtVCenter|dtNoPrefix)
}

func (a *app) drawCheck(d *drawItemStruct) {
	g := &gfx{hdc: d.HDC}
	r := d.RcItem
	on := false
	switch d.CtlID {
	case idChkThink:
		on = a.thinkOn
	case idChkDedupe:
		on = a.dedupeOn
	case idChkTime:
		on = a.timeOn
	}
	box := a.s(18)
	br := rect{r.Left, (r.Top + r.Bottom - box) / 2, r.Left + box, (r.Top + r.Bottom + box) / 2}
	if on {
		g.roundRect(br, a.s(4), colPrimary, colPrimary)
		g.text("✓", br, a.fontBtn, colText, dtCenter|dtSingleLine|dtVCenter|dtNoPrefix)
	} else {
		g.roundRect(br, a.s(4), colBg, colBtnB)
	}
	g.text(a.dlgText(d.HwndItem), rect{br.Right + a.s(9), r.Top, r.Right, r.Bottom}, a.fontBody, colDim,
		dtLeft|dtSingleLine|dtVCenter|dtNoPrefix)
}

func (a *app) onDrawItem(d *drawItemStruct) {
	switch d.CtlID {
	case idFile:
		a.drawButton(d, false, false, false)
	case idRoleAll:
		a.drawButton(d, false, a.roleIdx == 0, false)
	case idRoleMe:
		a.drawButton(d, false, a.roleIdx == 1, false)
	case idRoleAi:
		a.drawButton(d, false, a.roleIdx == 2, false)
	case idAction:
		a.drawButton(d, true, false, a.res == nil || len(a.res.Chunks) == 0)
	case idOpen:
		a.drawButton(d, false, false, a.lastOut == "")
	case idChkThink, idChkDedupe, idChkTime:
		a.drawCheck(d)
	}
}

// ---------- 状态与动作 ----------

func (a *app) setStatus(s string, color uint32) {
	a.statusCl = color
	pSetWindowTextW.Call(a.statusLabel, uintptr(unsafe.Pointer(utf16p(s))))
	pInvalidateRect.Call(a.statusLabel, 0, 1)
}

func (a *app) readOpts() {
	a.opts.Size = atoiDefault(getText(a.sizeEdit), 3000)
	a.opts.Min = atoiDefault(getText(a.minEdit), 20)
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

func atoiDefault(s string, def int) int {
	n := 0
	got := false
	for _, c := range strings.TrimSpace(s) {
		if c < '0' || c > '9' {
			return def
		}
		n = n*10 + int(c-'0')
		got = true
	}
	if !got || n == 0 {
		return def
	}
	return n
}

func getText(h uintptr) string {
	buf := make([]uint16, 512)
	n, _, _ := pGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf[:n])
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
		pSetWindowTextW.Call(a.preview, uintptr(unsafe.Pointer(utf16p(""))))
		pEnableWindow.Call(a.actionBtn, 0)
		a.lastOut = ""
		pEnableWindow.Call(a.openBtn, 0)
		pInvalidateRect.Call(a.hwnd, 0, 0)
		return
	}
	a.res = res
	pSetWindowTextW.Call(a.adapterLabel, uintptr(unsafe.Pointer(utf16p(
		fmt.Sprintf("识别为 %s · 认出 %d 段 · 源 %d KB", res.Adapter, res.Rows, res.SrcBytes/1024)))))
	pSetWindowTextW.Call(a.preview, uintptr(unsafe.Pointer(utf16p(res.Snippet))))
	pSetWindowTextW.Call(a.footLabel, uintptr(unsafe.Pointer(utf16p(res.Foot))))
	if res.TotalChars == 0 {
		a.setStatus("没有正文，换个文件或调整选项", colWarn)
		pEnableWindow.Call(a.actionBtn, 0)
	} else {
		a.setStatus("试算完成，可以保存 ZIP", colOK)
		pEnableWindow.Call(a.actionBtn, 1)
	}
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

func (a *app) pickFile() {
	buf := make([]uint16, 4096)
	ofn := openFileName{
		File:    &buf[0],
		MaxFile: uint32(len(buf)),
		Filter:  utf16p("对话文件 (*.json;*.txt;*.md)\x00*.json;*.txt;*.md\x00所有文件 (*.*)\x00*.*\x00\x00"),
		Title:   utf16p("选一个对话导出文件"),
		Flags:   ofnFileMustExist | ofnPathMustExist | ofnExplorer | ofnNoChangeDir,
	}
	ofn.StructSize = uint32(unsafe.Sizeof(ofn))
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
	pSetWindowTextW.Call(a.pathLabel, uintptr(unsafe.Pointer(utf16p(
		fmt.Sprintf("%s · %.1f KB", filepath.Base(path), float64(size)/1024)))))
	if size > 32*1024*1024 {
		a.setStatus("文件超过 32MB，可能有点慢", colWarn)
	}
	a.lastOut = ""
	pEnableWindow.Call(a.openBtn, 0)
	a.recompute()
}

func (a *app) exportZip() {
	if a.res == nil || len(a.res.Chunks) == 0 {
		return
	}
	buf := make([]uint16, 4096)
	copy(buf, syscall.StringToUTF16("对话记录_纯净版打包.zip"))
	ofn := openFileName{
		File:      &buf[0],
		MaxFile:   uint32(len(buf)),
		Filter:    utf16p("ZIP 压缩包 (*.zip)\x00*.zip\x00\x00"),
		Title:     utf16p("保存打包结果"),
		DefExtPtr: utf16p("zip"),
		Flags:     ofnOverwritePrompt | ofnPathMustExist | ofnExplorer | ofnNoChangeDir,
	}
	ofn.StructSize = uint32(unsafe.Sizeof(ofn))
	r, _, _ := pGetSaveFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		if ec, _, _ := pCommDlgExtendedError.Call(); ec != 0 {
			a.setStatus(fmt.Sprintf("打开保存框失败，错误码 0x%X", ec), colErr)
		}
		return
	}
	out := syscall.UTF16ToString(buf)
	if !strings.HasSuffix(strings.ToLower(out), ".zip") {
		out += ".zip"
	}
	a.setStatus("正在打包…", colDim)
	if err := core.WriteZip(out, a.res.Chunks); err != nil {
		a.setStatus("写文件失败："+err.Error(), colErr)
		return
	}
	a.lastOut = out
	pEnableWindow.Call(a.openBtn, 1)
	a.setStatus(fmt.Sprintf("DONE · %d 块 · 已保存到 %s", len(a.res.Chunks), filepath.Base(out)), colOK)
	pInvalidateRect.Call(a.openBtn, 0, 1)
}

func (a *app) openFolder() {
	if a.lastOut == "" {
		return
	}
	pShellExecuteW.Call(a.hwnd,
		uintptr(unsafe.Pointer(utf16p("open"))),
		uintptr(unsafe.Pointer(utf16p("explorer.exe"))),
		uintptr(unsafe.Pointer(utf16p("/select,"+a.lastOut))),
		0, swShow)
}
