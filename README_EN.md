# Vintage Diary – Return to the Essence of Writing
✍️ The Vision

In this era of information overload, we're surrounded by "efficient," "smart," and "feature-rich" note-taking apps—yet we've slowly forgotten the raw emotion of keeping a diary.

**Vintage Diary** was born from a simple desire: **to reclaim the purity of pen-and-paper journaling**. No bloated features, no flashy interfaces—just you and your words, like the quiet, focused freedom of writing on aged paper.

![Project Screenshot](demo.png)
![Project Screenshot](overview.png)
![Project Screenshot](list.png)
![Project Screenshot](detail.png)
[![Chinese](https://img.shields.io/badge/中文-README-green.svg)](README.md) [![English](https://img.shields.io/badge/English-README-blue.svg)](README_EN.md)

## 1. Project Features
- **Go Language Implementation**：Developed in Go, compiled into a single executable file
- **Embedded Frontend**：Web frontend embedded into the executable using Go's embed feature
- **SQLite Database**：Uses local SQLite database, no MySQL installation required
- **Cross-Platform**：Supports Windows, Linux, macOS, and other operating systems
- **Zero Dependencies**：Download the executable and run it directly, no additional dependencies needed

## 2. Quick Start

### Method 1: Direct Run (Recommended)
1. Download the executable file for your platform
2. Double-click `daily-writer.exe` (Windows) or run `./daily-writer` (Linux/macOS)
3. Open your browser and visit: http://127.0.0.1:9898/

### Method 2: Compile from Source
1. Clone the project: `git clone https://github.com/Sherlock-L/daily-writer-go.git`
2. Enter the project directory: `cd daily-writer-go`
3. Compile the project: `go build -o daily-writer .`
4. Run: `./daily-writer`

## 3. Configuration Options
The executable supports the following command-line parameters:

- `-addr`：Set the HTTP service listening address (default: 127.0.0.1:9898)
  Example: `./daily-writer -addr=0.0.0.0:8080`

- `-db`：Set the SQLite database file path (default: diary.db in the same directory as the executable)
  Example: `./daily-writer -db=/path/to/diary.db`

## 4. Project Structure
```
daily-writer-go/
├── internal/           # Internal packages
│   ├── api/           # API handlers
│   └── store/         # Data storage
├── web/               # Frontend resources
│   ├── css/           # CSS files
│   ├── js/            # JavaScript files
│   └── *.html         # HTML pages
├── main.go            # Main entry point
├── go.mod             # Go module file
└── daily-writer.exe   # Compiled executable
```

## 5. Technology Stack
- **Backend**：Go 1.20+
- **Frontend**：HTML5, CSS3, JavaScript
- **Database**：SQLite

## 6. Data Storage
- Data is stored by default in `diary.db` file in the same directory as the executable
- SQLite database files can be backed up and migrated to other devices

## 7. Security Note
- The application runs only locally, data is stored in local SQLite database
- No data is uploaded to the cloud, ensuring data privacy and security