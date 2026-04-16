# 1. 项目简介：复古日记 —— 回归书写的本质
✍️ 初心

在这个信息爆炸的时代，我们被各种「高效」「智能」「多功能」的笔记软件包围，却渐渐忘记了写日记最原始的感动。

**复古日记**的诞生，源于一个简单的愿望：**找回纸笔写日记的纯粹**。没有繁杂的功能，没有花哨的界面，只有你与文字之间的对话，就像从前在泛黄纸页上落笔时那样，安静、专注、自由。

![项目效果图](demo.png)
![项目效果图](overview.png)
![项目效果图](list.png)
![项目效果图](detail.png)
[![Chinese](https://img.shields.io/badge/中文-README-green.svg)](README.md) [![English](https://img.shields.io/badge/English-README-blue.svg)](README_EN.md)

# 2. 项目特点
- **Go语言实现**：使用Go语言开发，编译为单一可执行文件
- **内置前端**：Web前端通过Go的embed功能嵌入到可执行文件中
- **SQLite数据库**：使用SQLite本地数据库，无需安装MySQL
- **跨平台**：支持Windows、Linux、macOS等操作系统
- **零依赖**：下载可执行文件即可运行，无需安装额外依赖

# 3. 快速开始

## 方法一：直接运行（推荐）
1. 下载对应平台的可执行文件
2. 双击运行 `daily-writer-windows-amd64.exe`（Windows）或 `./daily-writer-linux-amd64`/`./daily-writer-darwin-amd64`（Linux/macOS）
3. 打开浏览器访问：http://127.0.0.1:9898/

## 方法二：从源码编译
1. 克隆项目：`git clone https://github.com/Sherlock-L/daily-writer-go.git`
2. 进入项目目录：`cd daily-writer-go`
3. 编译项目：`go build -o daily-writer .`
4. 运行：`./daily-writer`

## 方法三：编译多平台二进制文件
1. 克隆项目：`git clone https://github.com/Sherlock-L/daily-writer-go.git`
2. 进入项目目录：`cd daily-writer-go`
3. 运行编译脚本：
   - Windows (PowerShell)：
     ```powershell
     mkdir output -Force; $env:GOOS='linux'; $env:GOARCH='amd64'; go build -o output/daily-writer-linux-amd64 .; $env:GOOS='linux'; $env:GOARCH='arm64'; go build -o output/daily-writer-linux-arm64 .; $env:GOOS='windows'; $env:GOARCH='amd64'; go build -o output/daily-writer-windows-amd64.exe .; $env:GOOS='darwin'; $env:GOARCH='amd64'; go build -o output/daily-writer-darwin-amd64 .; $env:GOOS='darwin'; $env:GOARCH='arm64'; go build -o output/daily-writer-darwin-arm64 .
     ```
   - Linux/macOS (Bash)：
     ```bash
     mkdir -p output && GOOS=linux GOARCH=amd64 go build -o output/daily-writer-linux-amd64 . && GOOS=linux GOARCH=arm64 go build -o output/daily-writer-linux-arm64 . && GOOS=windows GOARCH=amd64 go build -o output/daily-writer-windows-amd64.exe . && GOOS=darwin GOARCH=amd64 go build -o output/daily-writer-darwin-amd64 . && GOOS=darwin GOARCH=arm64 go build -o output/daily-writer-darwin-arm64 .
     ```
4. 编译后的二进制文件将保存在 `output` 目录中

# 4. 配置选项
可执行文件支持以下命令行参数：

- `-addr`：设置HTTP服务监听地址（默认：127.0.0.1:9898）
  示例：`./daily-writer -addr=0.0.0.0:8080`

- `-db`：设置SQLite数据库文件路径（默认：可执行文件同目录下的 diary.db）
  示例：`./daily-writer -db=/path/to/diary.db`

# 5. 项目结构
```
daily-writer-go/
├── internal/           # 内部包
│   ├── api/           # API处理
│   └── store/         # 数据存储
├── web/               # 前端资源
│   ├── css/           # 样式文件
│   ├── js/            # JavaScript文件
│   └── *.html         # HTML页面
├── output/            # 编译后的多平台二进制文件
│   ├── daily-writer-linux-amd64     # Linux x86-64
│   ├── daily-writer-linux-arm64     # Linux ARM64
│   ├── daily-writer-windows-amd64.exe # Windows x86-64
│   ├── daily-writer-darwin-amd64    # macOS x86-64
│   └── daily-writer-darwin-arm64    # macOS ARM64 (M系列芯片)
├── main.go            # 主入口
├── go.mod             # Go模块文件
└── build-all.bat      # Windows编译脚本
```

# 6. 技术栈
- **后端**：Go 1.20+
- **前端**：HTML5, CSS3, JavaScript
- **数据库**：SQLite

# 7. 数据存储
- 数据默认存储在可执行文件同目录下的 `diary.db` 文件中
- SQLite数据库文件可以备份和迁移到其他设备

# 8. 安全说明
- 应用仅在本地运行，数据存储在本地SQLite数据库中
- 不会上传任何数据到云端，保证数据隐私安全