# ChatClean 对话清洗

把对话导出的 JSON 洗成干净的 txt：只留正文，去掉思考过程、系统提示和重复段，切块打包。

Windows 单文件 exe，约 3.9MB，不装运行时、不联网、不上传。

[![release](https://img.shields.io/github/v/release/XMLRXXX/chat-clean?label=release)](https://github.com/XMLRXXX/chat-clean/releases/latest)
[![downloads](https://img.shields.io/github/downloads/XMLRXXX/chat-clean/total?label=downloads)](https://github.com/XMLRXXX/chat-clean/releases)
[![platform](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-0078D6)](https://github.com/XMLRXXX/chat-clean/releases/latest)
[![license](https://img.shields.io/github/license/XMLRXXX/chat-clean?label=license)](LICENSE)

<img src="docs/screenshot.png" alt="主界面">

> **1.8.1 换了界面技术**：从 WebView2 网页外壳改成本机原生窗口（Win32 + GDI 自绘），不依赖 WebView2 运行时，冷启动更快、内存更低、体积从 9MB 降到 3.9MB。洗对话的逻辑重写成 Go，和旧版逐字对齐（同一份样本：20 段 / 我 272 字 / AI 3782 字 / 思考 381 字 / 重复 201 字 3 段 / 切 2 块，两版完全一致）。
> 旧界面没有删，完整留在仓库 `legacy/` 目录，随时能编回来，见下面「回退到旧界面」。

## 两个版本，怎么选

| | 新版 1.8.1（默认） | 旧版 1.6.0（legacy） |
|---|---|---|
| 界面 | 本机原生窗口，深色自绘控件 | WebView2 网页外壳 |
| 依赖 | 无，双击就跑 | 需要 WebView2 运行时（Win10 1903+ 多数自带） |
| 体积 | 3.9MB | 9.1MB |
| 功能 | 全部保留，另加拖放提示、Tab 键、命令行 `--export` | 原样 |
| 适合 | 一般使用 | 新版有显示问题时的退路 |

### 回退到旧界面

两种方式，任选：

1. 直接用 `ChatClean-legacy.exe`（Release 里一起发，或本地编 `go build ./legacy`）。两个 exe 可以放在同一个文件夹，互不影响，数据目录也是同一个。
2. 想彻底回到旧版：仓库根目录执行 `git checkout v1.6.0`，然后按老办法 `go build`。

**不需要改代码、不需要重装**。新版只是多了一套实现，旧实现原封不动在 `legacy/` 里。

## 安装

1. 下载 `ChatClean.exe`
2. 双击就能用，单文件，不用装任何运行时

没买代码签名证书，Windows 可能提示「未知发布者」，点「更多信息 → 仍要运行」。
从浏览器下载的 exe 如果被 SmartScreen 拦住，右键 → 属性 → 勾「解除锁定」→ 确定。

出问题先看日志：`%LOCALAPPDATA%\TinyTools\ChatClean\run.log`。

## 界面导览

窗口 1000×780（逻辑像素，高分屏自动放大），左边设置、右边看结果。

```
┌─ ChatClean 对话清洗 ─────────────────────────── 本地处理·文件不上传  v1.8.1 ┐
│ ① 选文件   [选择文件]  sample.json · 11.4 KB                               │
│ ② 试算     ┌ 272 ┐ ┌ 3782 ┐                                                │
│            │ 我·字│ │ AI·字│           ④ 预览（只读，首块前 300 字）       │
│            └ 381 ┘ └ 201 ┘                                                 │
│            识别为 豆包 · 认出 20 段 · 源 11 KB                              │
│ ③ 选项     [全部][只留我][只留 AI]                                          │
│            ☑ 去掉思考过程  ☑ 删除重复段  ☐ 保留时间戳                       │
│            每块字数 [3000]  去重门槛 [20]                                   │
│            [打包保存 ZIP] [打开文件夹]       将切 2 块 · 正文 4155 字 …      │
│            试算完成，可以保存 ZIP                                           │
└────────────────────────────────────────────────────────────────────────────┘
```

## 操作大全

界面只一页，从左到右、从上到下按 ①②③④ 走一遍就行。

| 控件 | 怎么用 | 说明 |
|---|---|---|
| 「选择文件」按钮 | 点一下，选 JSON / MD / TXT | 一次一个文件；也支持把文件直接拖进窗口，或把文件拖到 exe 图标上 |
| 文件路径那一行 | 只读 | 显示文件名和大小；没选文件时提示「也可以把文件拖进窗口」 |
| 四张数字卡 | 只读，选完文件自动算 | 我·字 / AI·字 / 思考·丢弃 / 重复·删除。灰色小字是口径 |
| 「识别为 豆包 · 认出 N 段 · 源 X KB」 | 只读 | 第一项是认出来的格式。认错格式或段落数明显偏少，多半是 JSON 结构不匹配，别急着导出 |
| 「全部 / 只留我 / 只留 AI」 | 点一下切换，蓝色是当前档 | 只留我 = 只要你的提问；只留 AI = 只要回答；纯文本没有角色，这档不生效，界面会说明 |
| 「去掉思考过程」勾选框 | 点一下切换 | 勾上 = 丢掉 THINK；去掉 = 思考也写进 txt，用 `〔思考过程〕` 标出来 |
| 「删除重复段」勾选框 | 点一下切换 | 同角色、同段落、一字不差、且长度过门槛才删，只删后出现的 |
| 「保留时间戳」勾选框 | 点一下切换 | 源文件带时间时，每条前加一行 `〔2026-01-01 10:00〕` |
| 「每块字数」输入框 | 直接改数字 | 默认 3000，有效 200–20000，改完立刻重算块数 |
| 「去重门槛」输入框 | 直接改数字 | 默认 20，有效 10–500。调小删得狠，调大只删大段 |
| 「打包保存 ZIP」主按钮 | 点一下，选保存位置 | 按当前试算结果打包，默认文件名 `对话记录_纯净版打包.zip`；没选文件时是灰的 |
| 「打开文件夹」按钮 | 点一下 | 打开上一次保存 ZIP 的目录；还没保存过时是灰的 |
| 右边「④ 预览」 | 只读多行框，可选中复制 | 显示第一块开头 300 字，用来确认格式对不对 |
| 底部两行文字 | 只读 | 上一行是切块结果概览，下一行是状态（成功绿色、失败红色） |

### 键盘

| 按键 | 作用 |
|---|---|
| `Tab` / `Shift+Tab` | 在控件之间前后移动焦点（顺序：选择文件 → 三个档位 → 三个勾选 → 两个数字框 → 打包 → 打开文件夹 → 预览） |
| `空格` | 焦点在按钮/勾选框上时，等同点一下 |
| `方向键` | 焦点在数字框里时加减数字；在预览框里上下滚动 |
| `Ctrl+A` / `Ctrl+C` | 在数字框、预览框里全选 / 复制 |

没有做全局快捷键，也没做托盘。

### 窗口行为

- 窗口最小 880×680，再小会挡住按钮，程序会拦住
- 高分屏按系统缩放自动放大（150% 就是 1.5 倍），字体和控件一起缩，不是模糊拉伸
- 从 100% 屏拖到 150% 屏会自动重建字体、重排控件（`WM_DPICHANGED`）
- 只能开一个窗口：重复双击会把已有窗口叫到前面，不会开第二个
- 关窗口就退出，没有后台常驻进程

## 命令行

```
ChatClean.exe                      打开界面
ChatClean.exe 文件.json            打开界面并自动读这个文件
ChatClean.exe --export 入.json 出.zip   不开界面，直接按默认设置导出（全部角色、去思考、去重 20 字、每块 3000 字）
ChatClean.exe --selftest 入.json 结果.json   跑一遍试算并把数字写成 JSON，用来核对格式适配
ChatClean.exe --version            弹版本号
ChatClean.exe --clean              清掉日志和缓存目录
```

`--export` 成功时输出 `ok 文件名 chunks=块数 total=总字数`，失败返回非 0 并在 stderr 写原因。

## 试算数字怎么读

- **认出 N 段**：从 JSON 里真正取到的消息条数。源文件 2MB 只认出 5 段，说明结构没吃对。
- **思考·丢弃**：被丢掉的 THINK/TIP 字数。这个数很大是正常的，说明筛生效了。
- **重复·删除**：被判重删掉的字数和段数，括号里是段数。
- **将切 N 块**：按「每块字数」切出来的块数。跟预期差太多，先看上面两项。

## 导出的 ZIP 里是什么

```
对话记录_纯净版打包.zip
├─ 纯净对话_001.txt   # 第 1 / 2 块
└─ 纯净对话_002.txt   # 第 2 / 2 块
```

每块开头一行 `# 第 i / n 块`，拼回去不会错位。正文里 `【我】:` / `【AI】:` 前缀保留，段落之间空一行。

## 认识的格式

```json
{
  "messages": [
    { "fragments": [
        { "type": "REQUEST",  "content": "..." },
        { "type": "THINK",    "content": "..." },
        { "type": "RESPONSE", "content": "..." }
    ]}
  ]
}
```

豆包、ChatGPT（`mapping` 树）、Claude、通用 `{role, content}` 数组、纯文本 / Markdown 都能认。
结构对不上会直接报「解析失败」，不会写出空文件骗你。

## 常见问题

**结果只有一块、字数很少。**
`type` 的取值不是 `REQUEST` / `RESPONSE`，或者正文不在 `content` 里。看「认出 N 段」，再打开 JSON 看一个片段就知道。也可以 `--selftest` 跑一遍，把数字发出来。

**去重会不会删掉正常内容。**
只删同一角色、同一段落、一字不差的重复，且长度过门槛。改过一个字就不算。删多了就把门槛调大或去掉勾。

**块会不会切在句子中间。**
不会。优先在段落之间切；单段本身就超长，才退回按句号切；` ``` ` 围起来的代码块整块搬走，超字数也不拆。

**纯文本选「只留我」没反应。**
纯文本没有角色信息，筛选对它不生效，界面会写一行提示。要筛就用带 `role` 的 JSON。

**文件会不会上传。**
不会。全程本地，不联网。

**新版界面字有点糊 / 位置不对。**
先看系统缩放是不是非整数（125%、175%）。整数倍（100/150/200）没问题；非整数倍下 GDI 自绘会有半像素误差，能看清就先用，觉得别扭就换 `ChatClean-legacy.exe`，功能一样。

**点「选择文件」没反应 / 窗口卡住。**
1.8.0 有这个毛病：文件对话框的结构体少写了一个字段，`lStructSize` 传成 160（正确 152），Windows 直接不认，窗口就卡在等对话框返回。1.8.1 修了，并加了错误码提示——再出问题底部会写 `打开选择框失败，错误码 0x...`，把这个码发出来就行。

**杀软报毒。**
没签名、Go 编译的程序常被误判。1.5.2 起就不加 `-s -w` 剥符号表了（剥了更容易被判「代码混淆器」）。加白名单即可。

## 自己编译

原生版（1.8.1）：

```bash
# 需要 Go 1.21+，以及 goversioninfo（生成图标/清单/版本资源）
go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@latest
goversioninfo -64 -o rsrc_windows_amd64.syso -icon icon.ico -manifest app.manifest versioninfo.json

GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags "-H=windowsgui -X main.version=1.8.1" -o ChatClean.exe .
```

旧版（WebView2）：

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags "-H=windowsgui -X main.version=1.6.0" -o ChatClean-legacy.exe ./legacy
```

Windows 上直接跑 `build.bat` 会一次编出两个。

**不要加 `-s -w`**：剥掉符号表的 Go 程序容易被国产杀软按「代码混淆器」判掉，火绒实测会直接删文件。

## 结构

```
core/        洗对话的全部逻辑（解析 / 过滤 / 去重 / 切块 / 打包），纯 Go，无界面依赖，有等价测试
w32.go       user32/gdi32/comdlg32/shell32 的 syscall 封装 + GDI 绘制助手
app.go       窗口状态、布局、绘制、交互、导入导出
main.go      入口、窗口过程、单实例、命令行
legacy/      旧版 WebView2 实现（原样保留，可单独编译）
web/         legacy 用的页面（在 legacy/web/）
```

`core/core_test.go` 拿一份真实样本断言数字（豆包 / 20 段 / 272 / 3782 / 381 / 201 / 3 段 / 2 块），改逻辑前后跑一遍就知道有没有跑偏：

```bash
go test ./core
```

## License

[MIT](LICENSE)