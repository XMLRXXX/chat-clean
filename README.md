# ChatClean 对话清洗

把对话导出的 JSON 洗成干净的 txt：只留正文，去掉思考过程、系统提示和重复段，切块打包。

Windows 单文件 exe，约 9MB。文件不出本机。

[![release](https://img.shields.io/github/v/release/XMLRXXX/chat-clean?label=release)](https://github.com/XMLRXXX/chat-clean/releases/latest)
[![downloads](https://img.shields.io/github/downloads/XMLRXXX/chat-clean/total?label=downloads)](https://github.com/XMLRXXX/chat-clean/releases)
[![platform](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-0078D6)](https://github.com/XMLRXXX/chat-clean/releases/latest)
[![license](https://img.shields.io/github/license/XMLRXXX/chat-clean?label=license)](LICENSE)

<img src="docs/screenshot.png" alt="主界面">

## 解决什么

导出的记录里有大量用不上的东西：模型的思考、系统的 TIP、内容安全审查。两万字的对话，正文可能只有八千。

这些噪音不集中在某一段，而是散在几百个片段里，手删不现实。这个工具按字段筛，几秒钟出结果。

## 功能

- 只保留 `REQUEST` / `RESPONSE`，加「【我】:」「【AI】:」前缀
- 跳过 `THINK` / `TIP` / `CONTENT_RISK`
- **先试算再导出**：选完文件右边直接给出「认出多少段、我/AI 各多少字、思考丢了多少、重复删了多少、将切几块」
- **保留谁说的**：全部 / 只留我 / 只留 AI，攒提示词库或语料库用
- **去重**：按角色 + 段落判重，门槛可调（默认 20 字），一字不差的才删
- **分块不拆代码**：优先在段落之间切，单段超长退回句号切，` ``` ` 代码块整块搬走
- **每块带头**：`# 第 1 / 8 块`，拼回去不会错位

## 安装

1. 下载 [ChatClean.exe](https://github.com/XMLRXXX/chat-clean/releases/latest/download/ChatClean.exe)
2. 双击就能用，单文件，不用装运行时

窗口是自己的原生窗口：自己的图标、自己的标题栏、任务栏里单独一个图标，不是拿浏览器套的。

Win10 1903 以后和 Win11 基本都自带 WebView2 运行时（装过 Office、微信、QQ 的机器一般都有）。万一没有，会自动退回系统 Edge 的应用模式，功能一样。

没买代码签名证书，Windows 可能提示“未知发布者”。从 GitHub 下载的 exe 记得右键 → 属性 → 勾「解除锁定」→ 确定。

真出问题看 `%LOCALAPPDATA%\TinyTools\ChatClean\run.log`。

## 操作大全

界面就一页，左边设置、右边看结果。

| 控件 | 怎么用 | 说明 |
|---|---|---|
| 虚线框 /「点击选择文件」 | 点一下选文件，或把文件拖进来 | 认 `.json` / `.md` / `.txt`，一次一个文件 |
| 剔除思考过程 | 默认勾上 | 勾上=丢掉思考；去掉=把思考过程也写进 txt，用 `〔思考过程〕` 标出来 |
| 智能去重 | 默认勾上 | 同角色、同段落、一字不差、且≥门槛才删；只删后出现的 |
| 保留时间戳 | 默认不勾 | 源文件带时间时，每条前面加一行 `〔2026-01-01 10:00〕` |
| 每块字数 | 默认 3000 | 200–20000，改完立刻重算块数 |
| 去重门槛（字） | 默认 20 | 10–500，调小删得狠，调大只删大段 |
| 全部 / 只留我 / 只留 AI | 默认全部 | 只留我 = 只要你的提问；只留 AI = 只要回答。纯文本没有角色，这档不生效 |
| 打包下载 ZIP | 主按钮 | 按右边试算的结果打包，文件名固定 `对话记录_纯净版打包.zip` |
| 看一段样例 | 结果卡里的折叠项 | 展开看第一块开头 300 字，确认格式对不对 |

右上角 `v1.6.0` 可以点，弹「关于」：版本、WebView2 版本、数据目录、日志路径。

## 用法

拖文件进去 → 右边先看试算 → 不合适就调「保留谁说的」、每块字数、去重门槛（改完自动重算）→ 点「打包下载 ZIP」。

跑完状态行写 `DONE · N 块 · 已下载`。这个 N 有用：明显少于你以为的块数，多半是结构不匹配，正文根本没被认出来，去查 JSON 里的 `type` 取值，别反复重跑。

右边「认出 N 段 · 源 X KB」也能帮你判断：源文件 2MB、只认出 5 段，说明格式没吃对。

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

豆包、ChatGPT、Claude、通用 `{role, content}`、纯文本 / Markdown 都能认。结构对不上会提示解析失败，不会写出空文件骗你。

## 常见问题

**结果只有一块、字数很少。**
`type` 的取值不是 `REQUEST` / `RESPONSE`，或者正文不在 `content` 里。看右边的「认出 N 段」，再打开 JSON 看一个片段就知道。

**去重会不会把我正常的内容删掉。**
只删同一角色、同一段落、一字不差的重复，而且长度要过门槛。改过一个字就不算重复。数字在右边「重复 · 删除」里，删多了就把门槛调大，或者把勾去掉。

**块被切在句子中间。**
不会。块优先在段落之间切；单段本身就超过块大小时，才退回按句号切，句号也找不到才硬切。` ``` ` 包起来的代码块整块搬走，哪怕超过字数上限也不拆——宁可贵一块，不让代码断在半截。

**纯文本选了「只留我」没反应。**
纯文本没有角色信息，筛选对它不起作用，右边会写一行提示。要筛选得用带 `role` 的 JSON。

**文件会不会被上传。**
不会。纯前端处理，不上传，不联网。

## 自己编译

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags "-H=windowsgui -X main.version=1.6.0" -o ChatClean.exe .
```

`-H=windowsgui` 是为了不弹黑窗口。**不要加 `-s -w`**：剥掉符号表的 Go 程序容易被国产杀软按「代码混淆器」判掉，火绒实测会直接删文件（1.5.2 起就不再这么编）。

前端用 FileReader + JSZip + FileSaver，库都放在 `web/vendor/`，不加载 CDN。

## License

[MIT](LICENSE)