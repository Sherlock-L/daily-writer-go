@echo off

echo 开始编译不同平台的二进制文件...

:: 创建输出目录
mkdir output 2>nul

:: 编译 Linux amd64
echo 编译 Linux amd64...
set GOOS=linux
set GOARCH=amd64
go build -o output/daily-writer-linux-amd64 .

:: 编译 Linux arm64
echo 编译 Linux arm64...
set GOOS=linux
set GOARCH=arm64
go build -o output/daily-writer-linux-arm64 .

:: 编译 Windows amd64
echo 编译 Windows amd64...
set GOOS=windows
set GOARCH=amd64
go build -o output/daily-writer-windows-amd64.exe .

:: 编译 macOS amd64
echo 编译 macOS amd64...
set GOOS=darwin
set GOARCH=amd64
go build -o output/daily-writer-darwin-amd64 .

:: 编译 macOS arm64 (M系列芯片)
echo 编译 macOS arm64...
set GOOS=darwin
set GOARCH=arm64
go build -o output/daily-writer-darwin-arm64 .

echo 编译完成！所有二进制文件已保存到 output 目录

:: 查看输出目录内容
dir output
