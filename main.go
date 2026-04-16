package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/Sherlock-L/daily-writer-go/internal/api"
	"github.com/Sherlock-L/daily-writer-go/internal/store"
)

//go:embed all:web
var webRoot embed.FS

func main() {
	addr := flag.String("addr", "127.0.0.1:9898", "HTTP 监听地址")
	dbPath := flag.String("db", "", "SQLite 数据库文件路径（默认：可执行文件同目录下的 diary.db）")
	flag.Parse()

	path := *dbPath
	if path == "" {
		exe, err := os.Executable()
		if err != nil {
			log.Fatal(err)
		}
		path = filepath.Join(filepath.Dir(exe), "diary.db")
	}

	st, err := store.Open(path)
	if err != nil {
		log.Fatalf("打开数据库 %s: %v", path, err)
	}
	defer st.Close()

	fsys, err := fs.Sub(webRoot, "web")
	if err != nil {
		log.Fatal(err)
	}

	h := &api.Handler{Store: st}
	mux := http.NewServeMux()
	mux.Handle("/api/", h)
	mux.Handle("/", http.FileServer(http.FS(fsys)))

	log.Printf("复古日记已启动：http://%s/", *addr)
	log.Printf("数据文件：%s", path)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatal(err)
	}
}
