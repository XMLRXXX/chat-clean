<div align="center">
  <img src="build/icon.png" width="112" alt="ChatClean 图标">
  <h1>ChatClean 对话清洗</h1>
  <p>把对话导出的 JSON 洗成干净的 txt：只留正文，去掉思考过程、系统提示和重复段，切块打包成 ZIP。</p>
  <p>Windows 单文件 exe，约 4.0MB，不装运行时、不联网、不上传。</p>
  <p>
    <a href="https://github.com/XMLRXXX/chat-clean/releases/latest"><img src="https://img.shields.io/github/v/release/XMLRXXX/chat-clean?label=release" alt="release"></a>
    <a href="https://github.com/XMLRXXX/chat-clean/releases"><img src="https://img.shields.io/github/downloads/XMLRXXX/chat-clean/total?label=downloads" alt="downloads"></a>
    <img src="https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-0078D6" alt="platform">
    <a href="LICENSE"><img src="https://img.shields.io/github/license/XMLRXXX/chat-clean?label=license" alt="license"></a>
    <img src="https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white" alt="Go 1.23">
    <a href="https://github.com/XMLRXXX/chat-clean/actions/workflows/ci.yml"><img src="https://github.com/XMLRXXX/chat-clean/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  </p>
  <p><a href="https://github.com/XMLRXXX/chat-clean/releases/latest/download/ChatClean.exe"><b>下载最新版 ChatClean.exe</b></a></p>
</div>

> **TinyTools 系列**：[MusicSorter 歌单整理（桌面 / 安卓）](https://github.com/XMLRXXX/music-playlist-sorter) · [FrameToolbox 本地工具箱](https://github.com/XMLRXXX/frame-toolbox) · [FrameGrab 视频抽帧](https://github.com/XMLRXXX/frame-grab) · [ChatClean 对话清洗](https://github.com/XMLRXXX/chat-clean) · [PhoneRemote 手机遥控](https://github.com/XMLRXXX/phone-remote) · [旧版存档](https://github.com/XMLRXXX/tinytools-archive)

---

## 应用截图

<img src="docs/screenshot.png" alt="ChatClean 主界面">

## 核心特性

- **自动识别对话格式**：支持豆包、ChatGPT（`mapping` 树）、Claude、通用 `{role, content}` 数组、纯文本与 Markdown。
- **只留干净正文**：默认剔除思考过程、系统提示；可按「全部 / 只留我 / 只留 AI」筛选角色，也可选择保留时间戳。
- **智能去重**：同一角色、同一段落、一字不差且超过门槛时才删除，只删后出现的内容。
- **按字数切块**：默认每块 3000 字，优先在段落之间切；单段过长才按句号切，代码块整块保留不拆。
- **实时试算与预览**：选文件后立即显示「我·字 / AI·字 / 思考·丢弃 / 重复·删除」四张数字卡，以及第一块开头 300 字预览。
- **本地离线**：所有处理都在本机完成，不联网、不上传；单文件 exe，不依赖 WebView2 或运行时。
- **设置与导出**：支持固定保存目录、默认前缀、文件名加日期、同名覆盖策略、界面缩放与窗口记忆。
- **键盘与命令行**：完整支持 Tab 导航；提供 `--export`、`--selftest`、`--version`、`--clean` 等命令行参数。

## 快速开始

| 平台 | 文件 | 系统要求 |
|---|---|---|
| Windows 桌面版 | Release 附件 [`ChatClean.exe`](https://github.com/XMLRXXX/chat-clean/releases/latest/download/ChatClean.exe)（约 4.0MB，单文件） | Windows 10 / 11 64 位 |

下载时可同时下载 [`SHA256SUMS.txt`](https://github.com/XMLRXXX/chat-clean/releases/latest/download/SHA256SUMS.txt) 核对文件。

1. 下载 `ChatClean.exe`，双击运行；单文件，不用安装任何运行时。
2. 点虚线投放区或把 JSON / MD / TXT 拖进窗口，右侧会显示识别到的格式与试算结果。
3. 按需切换「全部 / 只留我 / 只留 AI」、勾选剔除思考 / 智能去重 / 保留时间戳，点「打包保存 ZIP」。

没买代码签名证书，Windows 可能提示「未知发布者」：点「更多信息 → 仍要运行」；如果被 SmartScreen 拦住，右键 → 属性 → 勾「解除锁定」→ 确定。

## 使用说明

1. 在左栏选择文件（或直接拖入），确认「识别为 … · 认出 N 段」与右侧试算数字正常。
2. 按需调整角色档位、剔除思考、智能去重、时间戳、每块字数与去重门槛。
3. 看右栏样例预览和底部「将切 N 块 · 正文 X 字」，确认无误后点「打包保存 ZIP」。
4. 需要长期固定输出目录、默认参数或界面缩放时，点顶栏「设置」修改；日志在 `%LOCALAPPDATA%\TinyTools\ChatClean\run.log`。

完整的界面导览、操作大全、设置页、命令行、常见问题、旧版回退与历史问题说明见 **[docs/USAGE.md](docs/USAGE.md)**。

## 技术栈

- **语言**：Go 1.23，核心清洗逻辑为纯 Go
- **界面**：Win32 + GDI 自绘，不依赖 WebView2
- **打包与运行**：单文件 dist 构建，约 4.0MB，本地离线运行

## 开发与构建

自己编译、代码结构、组成与引用、测试与控件 ID 排查表整理在 [docs/DEV.md](docs/DEV.md)。每个版本改了什么见 [CHANGELOG.md](CHANGELOG.md)，历史版本与下载在 [Releases](https://github.com/XMLRXXX/chat-clean/releases)。

欢迎提 Issue 或 PR，提交前请看 [CONTRIBUTING.md](CONTRIBUTING.md)；遇到安全问题请按 [SECURITY.md](SECURITY.md) 私下反馈。

## 免责声明

- 本项目为个人开发的本地工具，与任何对话平台或其关联公司无官方关联。
- 软件按「现状」提供，去重 / 清洗 / 打包结果可能因输入格式差异而不准确，操作前请备份原始对话文件，导出后请自行检查。
- 对话内容可能包含个人隐私或敏感信息，请妥善保管导出 ZIP 与原始文件，不要随意外传；因使用本工具造成的数据丢失、隐私泄露或其他损失，作者不承担责任。
- 请遵守相关平台条款与法律法规，仅处理自己有权使用的数据。

## License

[MIT](LICENSE)