# 参与贡献

ChatClean 是 TinyTools 系列中的一个独立仓库，欢迎提 Issue、修 Bug、补文档。

## 提 Issue

- 先搜一下已有 Issue，避免重复。
- Bug 请写清：Windows 版本、软件版本、导出文件来源（豆包 / ChatGPT / Claude / 其它）与大致结构、复现步骤、期望结果、实际结果；**不要直接上传包含隐私的完整对话**，可以删改内容后保留结构，或只贴日志 `%LOCALAPPDATA%\TinyTools\ChatClean\run.log` 相关几行。
- 功能建议直接说明使用场景，不用先写实现方案。

## 提 PR

1. 从 `main` 切分支，一个 PR 只做一件事。
2. 保持现有代码风格，不顺手格式化无关文件。
3. 改了清洗规则（解析 / 过滤 / 去重 / 切块）时，务必补 `core/core_test.go` 用例。
4. 提交前至少跑一遍：

```bash
go test ./core

# Windows 本机完整构建
build.bat
```

5. PR 描述写清楚「改了什么、为什么改、怎么验证的」。

## 提交信息

用一句短句说明改动，例如 `fix: 支持新的豆包导出结构`、`docs: 补充常见问题`。

## 许可

提交代码即表示同意按本仓库的 MIT License 发布。