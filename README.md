# ChatClean 对话清洗

把对话导出的 JSON 洗成干净的 txt：只留正文，去掉思考过程、系统提示和重复段，切块打包。

Windows 单文件 exe，6.0MB。文件不出本机。

[![release](https://img.shields.io/github/v/release/XMLRXXX/chat-clean?label=release)](https://github.com/XMLRXXX/chat-clean/releases/latest)
[![downloads](https://img.shields.io/github/downloads/XMLRXXX/chat-clean/total?label=downloads)](https://github.com/XMLRXXX/chat-clean/releases)
[![platform](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-0078D6)](https://github.com/XMLRXXX/chat-clean/releases/latest)
[![license](https://img.shields.io/github/license/XMLRXXX/chat-clean?label=license)](LICENSE)

<img src="docs/screenshot.png" alt="主界面">

## 解决什么

导出的记录里有大量用不上的东西：模型的思考、系统的 TIP、内容安全审查。两万字的对话，正文可能只有八千。

这些噪音不集中在某一段，而是散在几百个片段里，手删不现实。这个工具按字段筛，一分钟出结果。

## 功能

- 只保留 `REQUEST` / `RESPONSE`，加「【我】:」「【AI】:」前缀
- 跳过 `THINK` / `TIP` / `CONTENT_RISK`
- **去重**：超过 20 字的段落一字不差出现多次，只留第一次
- **分块**：按字数切（默认 3000 字一块），打包成 ZIP

去重的门槛是 20 字，为的是放过「好的」「继续」这类正常反复出现的短句。

## 安装

1. 下载 [ChatClean.exe](https://github.com/XMLRXXX/chat-clean/releases/latest/download/ChatClean.exe)
2. 双击就能用，单文件，不用装运行时

窗口是自己的原生窗口：自己的图标、自己的标题栏、任务栏里单独一个图标，不是拿浏览器套的。

Win10 1903 以后和 Win11 基本都自带 WebView2 运行时（装过 Office、微信、QQ 的机器一般都有）。万一没有，会自动退回系统 Edge 的应用模式，功能一样。

没买代码签名证书，Windows 可能提示"未知发布者"。从 GitHub 下载的 exe 记得右键 → 属性 → 勾「解除锁定」→ 确定。

真出问题看 `%LOCALAPPDATA%\TinyTools\ChatClean\run.log`。

## 用法

拖 JSON 进去 → 两个勾按需选 → 改字数（不常用）→ 点按钮 → 浏览器下载 `对话记录_纯净版打包.zip`。

跑完状态行会写 `DONE · N 块 · M 字`。这个 M 有用：明显少于你以为的正文量，多半是结构不匹配，正文根本没被认出来，去查 JSON 里的 `type` 取值，别反复重跑。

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

结构对不上会提示解析失败，不会写出空文件骗你。

## 常见问题

**结果只有一块、字数很少。**
`type` 的取值不是 `REQUEST` / `RESPONSE`，或者正文不在 `content` 里。打开 JSON 看一个片段就知道了。

**去重会不会把我正常的内容删掉。**
只删 20 字以上、并且一字不差的整段重复。改过一个字就不算重复。

**块被切在句子中间。**
是按字符数硬切的，会切断句子和代码块。要按段落切，得改代码里分块那一段：先按段落切小单元，再往里累加。

**文件会不会被上传。**
不会。纯前端处理，不上传，不联网。

## 自己编译

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags "-s -w -H=windowsgui" -o ChatClean.exe .
```

前端用 FileReader + JSZip + FileSaver，库都放在 `web/vendor/`，不加载 CDN。

## License

[MIT](LICENSE)