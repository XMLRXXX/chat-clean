package main

// 统一桌面主题：Apple HIG 纸面层级 + Spotify Desktop 的克制中性色。
// 与 MusicSorter 2.7 / PhoneRemote 1.10 同源；TinyTools 各仓库独立维护一份。

type themeMode string

const (
	modeSystem themeMode = "system"
	modeLight  themeMode = "light"
	modeDark   themeMode = "dark"
)

type theme struct {
	bg, surface, surface2, hover, active, line uint32
	input, text, muted, muted2, muted3         uint32
	accent, accentFill, accentHover, onAccent  uint32
	accentSoft, accent2, segSel                uint32
	ok, warn, bad                              uint32
}

func rgb(r, g, b byte) uint32 { return uint32(r) | uint32(g)<<8 | uint32(b)<<16 }

var lightTheme = theme{
	bg:          rgb(0xF5, 0xF5, 0xF7),
	surface:     rgb(0xFF, 0xFF, 0xFF),
	surface2:    rgb(0xFA, 0xFA, 0xFC),
	hover:       rgb(0xF0, 0xF1, 0xF4),
	active:      rgb(0xE8, 0xE9, 0xED),
	line:        rgb(0xDD, 0xDD, 0xE3),
	input:       rgb(0xFF, 0xFF, 0xFF),
	text:        rgb(0x1D, 0x1D, 0x1F),
	muted:       rgb(0x6E, 0x6E, 0x73),
	muted2:      rgb(0x55, 0x55, 0x5A),
	muted3:      rgb(0x86, 0x86, 0x8C),
	accent:      rgb(0x0A, 0x84, 0xFF),
	accentFill:  rgb(0x00, 0x66, 0xCC),
	accentHover: rgb(0x00, 0x71, 0xE3),
	onAccent:    rgb(0xFF, 0xFF, 0xFF),
	accentSoft:  rgb(0xE7, 0xF2, 0xFF),
	accent2:     rgb(0x2A, 0x96, 0xFF),
	segSel:      rgb(0xFF, 0xFF, 0xFF),
	ok:          rgb(0x24, 0x8A, 0x3D),
	warn:        rgb(0xB2, 0x50, 0x00),
	bad:         rgb(0xD7, 0x00, 0x15),
}

var darkTheme = theme{
	bg:          rgb(0x0D, 0x0D, 0x10),
	surface:     rgb(0x18, 0x18, 0x1C),
	surface2:    rgb(0x20, 0x20, 0x24),
	hover:       rgb(0x24, 0x24, 0x28),
	active:      rgb(0x2C, 0x2C, 0x30),
	line:        rgb(0x30, 0x30, 0x36),
	input:       rgb(0x0F, 0x0F, 0x12),
	text:        rgb(0xF5, 0xF5, 0xF7),
	muted:       rgb(0xA1, 0xA1, 0xA6),
	muted2:      rgb(0xC7, 0xC7, 0xCC),
	muted3:      rgb(0x86, 0x86, 0x8C),
	accent:      rgb(0x40, 0x9C, 0xFF),
	accentFill:  rgb(0x40, 0x9C, 0xFF),
	accentHover: rgb(0x5A, 0xAE, 0xFF),
	onAccent:    rgb(0x06, 0x12, 0x1F),
	accentSoft:  rgb(0x13, 0x28, 0x3E),
	accent2:     rgb(0x64, 0xAE, 0xFF),
	segSel:      rgb(0x2C, 0x2C, 0x30),
	ok:          rgb(0x30, 0xD1, 0x58),
	warn:        rgb(0xFF, 0x9F, 0x0A),
	bad:         rgb(0xFF, 0x45, 0x3A),
}

var th = lightTheme

// 兼容原有绘制代码的颜色变量；切换主题时整体同步。
var (
	colBg, colSurface, colInset, colLine, colLine2          uint32
	colText, colMuted, colMuted2, colFaint                  uint32
	colAccent, colAccent2, colAccentL, colInk               uint32
	colWarn, colErr, colOK, colGreen, colSegOn, colCyan     uint32
	colTipBg, colTipLine, colDropBg                         uint32
	colHover, colActive, colField, colAccentFill, colAccentHover, colSegSel uint32
)

func syncColors() {
	colBg = th.bg
	colSurface = th.surface
	colInset = th.surface2
	colLine = th.line
	colLine2 = th.line
	colText = th.text
	colMuted = th.muted
	colMuted2 = th.muted2
	colFaint = th.muted3
	colAccent = th.accent
	colAccent2 = th.accent2
	colAccentL = th.accent
	colInk = th.onAccent
	colWarn = th.warn
	colErr = th.bad
	colOK = th.ok
	colGreen = th.ok
	colSegOn = th.accentSoft
	colCyan = th.accent2
	colTipBg = th.surface2
	colTipLine = th.line
	colDropBg = th.surface2
	colHover = th.hover
	colActive = th.active
	colField = th.input
	colAccentFill = th.accentFill
	colAccentHover = th.accentHover
	colSegSel = th.segSel
}

func parseThemeMode(s string) themeMode {
	switch s {
	case "light":
		return modeLight
	case "dark":
		return modeDark
	default:
		return modeSystem
	}
}

func themeLabel(m themeMode) string {
	switch m {
	case modeLight:
		return "浅色"
	case modeDark:
		return "深色"
	default:
		return "跟随系统"
	}
}

func resolveTheme(m themeMode, systemLight bool) (theme, bool) {
	switch m {
	case modeLight:
		return lightTheme, false
	case modeDark:
		return darkTheme, true
	default:
		if systemLight {
			return lightTheme, false
		}
		return darkTheme, true
	}
}

// applyThemeColors 按偏好解析主题并同步颜色变量，返回是否深色。
func applyThemeColors(mode string, systemLight bool) bool {
	t, dark := resolveTheme(parseThemeMode(mode), systemLight)
	th = t
	syncColors()
	return dark
}

func init() { syncColors() }
