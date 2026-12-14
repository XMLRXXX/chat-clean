@echo off
setlocal
where go >nul 2>nul || (echo 需要先装 Go 1.21 以上 & exit /b 1)
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
rem 不要加 -s -w：剥掉符号表容易被杀软当成加壳木马
go build -trimpath -ldflags "-H=windowsgui -X main.version=1.5.2" -o ChatClean.exe .
if errorlevel 1 exit /b 1
echo 好了：ChatClean.exe
