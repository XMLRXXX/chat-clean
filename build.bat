@echo off
setlocal
rem 需要 Go 1.21+ 和 goversioninfo（go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@latest）
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
rem 生成 exe 资源（图标 + 清单 + 版本信息），已带 rsrc_windows_amd64.syso 时可跳过这行
goversioninfo -64 -o rsrc_windows_amd64.syso -icon icon.ico -manifest app.manifest versioninfo.json
if errorlevel 1 exit /b 1
rem 不要加 -s -w：剥掉符号表容易被杀软当成加壳木马
go build -trimpath -ldflags "-H=windowsgui -X main.version=1.8.0" -o ChatClean.exe .
if errorlevel 1 exit /b 1
echo 好了：ChatClean.exe（原生界面）
rem 旧版 WebView2 界面，想回退时编这个
go build -trimpath -ldflags "-H=windowsgui -X main.version=1.6.0" -o ChatClean-legacy.exe ./legacy
if errorlevel 1 exit /b 1
echo 好了：ChatClean-legacy.exe（旧版界面）
