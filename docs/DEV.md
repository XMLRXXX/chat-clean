# ChatClean 开发与构建

写给要改代码、自己编译或看控件 ID 排查日志的人；普通使用看仓库根目录的 [README](../README.md)。

## 自己编译

原生版（2.0.0）：

Windows 上双击 `build.bat` 就出包，版本号从 `VERSION` 读。手动敲：

```bash
# 需要 Go 1.21+，以及 goversioninfo（生成图标/清单/版本资源）
go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@latest
goversioninfo -64 -o rsrc_windows_amd64.syso -icon build/icon.ico -manifest build/app.manifest build/versioninfo.json

GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags "-H=windowsgui -X main.version=$(cat VERSION)" -o ChatClean.exe .
```

`rsrc_windows_amd64.syso` 要留在根目录——Go 只自动链接包目录下的 `.syso`。

**不要加 `-s -w`**：剥掉符号表的 Go 程序容易被国产杀软按「代码混淆器」判掉，火绒实测会直接删文件。

## 结构

```
main.go      入口、窗口过程、单实例、命令行
app.go       窗口状态、布局、绘制、交互、导入导出
async.go     日志、设置落盘、打包线程、看门狗
w32.go       user32/gdi32/comdlg32/shell32 的 syscall 封装 + GDI 绘制助手
theme.go     浅/深色 token、颜色变量同步与主题解析（与 MusicSorter 2.7 同源）
theme_windows.go 系统深浅色读取、DWM 标题栏同步与运行时换肤
core/        洗对话的全部逻辑（解析 / 过滤 / 去重 / 切块 / 打包），纯 Go，无界面依赖
build/       app.manifest、icon.ico、versioninfo.json
docs/        截图
```

`core/core_test.go` 拿一份真实样本断言数字（豆包 / 20 段 / 272 / 3782 / 381 / 201 / 3 段 / 2 块），改逻辑前后跑一遍就知道有没有跑偏：

```bash
go test ./core
```

## 控件 ID（排查日志用）

| ID | 控件 | ID | 控件 |
|---|---|---|---|
| 1001 | 投放区（选文件） | 1019 | 固定目录 |
| 1002/1003/1004 | 全部 / 只留我 / 只留 AI | 1020 | 沿用上次 |
| 1005/1006/1007 | 剔除思考 / 去重 / 时间戳 | 1021 | 选择目录 |
| 1008/1009 | 每块字数 / 去重门槛 | 1022 | 目录文本 |
| 1010 | 打包保存 ZIP | 1023/1024 | 文件名前缀 / 加日期 |
| 1011 | 状态行 | 1025/1026 | 导出后打开 / 同名覆盖 |
| 1012/1013 | 样例预览 / 打开文件夹 | 1027-1029 | 默认档位 |
| 1014/1015/1016 | 设置 / 帮助 / 版本 | 1030/1031 | 默认字数 / 默认门槛 |
| 1017 | 设置页返回 | 1032-1034 | 默认三项勾选 |
| 1018 | 每次问我 | 1035-1037 | 缩放 100/110/125 |
| 1038/1039/1040/1041 | 记住窗口 / 恢复默认 / 完成 / 帮助返回 | | |

## 组成与引用

- **自身实现**：对话 JSON 清洗逻辑（解析 / 过滤 / 去重 / 切块 / 打包）、原生 Win32 + GDI 界面、设置与导出。
- **引用的同系列代码**：无。不引用 FrameGrab / FrameToolbox / PhoneRemote 的代码，同系列仅 README 互链。
- **历史实现**：1.6.0 及更早的 WebView2 网页外壳已归档到 XMLRXXX 存档库，不在本仓库；1.9.x 起为纯原生 Go 界面。
- **第三方组件**：只用 Go 标准库，无第三方 Go 依赖、无内置外部程序。


