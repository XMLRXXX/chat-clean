@echo off
setlocal
where go >nul 2>nul || (echo 需要先装 Go 1.21 以上 & exit /b 1)
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -trimpath -ldflags "-s -w -H=windowsgui" -o ChatClean.exe .
if errorlevel 1 exit /b 1
echo 好了：ChatClean.exe
