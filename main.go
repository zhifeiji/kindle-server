package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type Book struct {
	Name    string
	ModTime time.Time
	Size    int64
}

type Store struct {
	mu    sync.RWMutex
	books []Book
}

func (s *Store) Set(books []Book) {
	s.mu.Lock()
	s.books = books
	s.mu.Unlock()
}

func (s *Store) List() []Book {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Book, len(s.books))
	copy(result, s.books)
	return result
}

var (
	store    = &Store{}
	loginTpl = template.Must(template.New("login").Parse(`
<!doctype html>
<html lang="zh-CN">
<head>
	<meta charset="utf-8">
	<meta name="viewport" content="width=device-width, initial-scale=1">
	<title>登录 - Kindle 传书</title>
	<style>
		body {
			font-family: -apple-system, BlinkMacSystemFont, "Helvetica Neue", Arial, sans-serif;
			margin: 0;
			background: #f7f7f7;
			color: #222;
			display: flex;
			align-items: center;
			justify-content: center;
			height: 100vh;
		}
		.login-box {
			background: #fff;
			padding: 32px;
			border-radius: 8px;
			box-shadow: 0 4px 12px rgba(0,0,0,0.1);
			width: 100%;
			max-width: 320px;
		}
		h1 {
			font-size: 24px;
			margin-top: 0;
			margin-bottom: 24px;
			text-align: center;
		}
		.form-group {
			margin-bottom: 16px;
		}
		label {
			display: block;
			margin-bottom: 8px;
			font-weight: 500;
		}
		input[type="text"], input[type="password"] {
			width: 100%;
			padding: 10px;
			border: 1px solid #ccc;
			border-radius: 4px;
			box-sizing: border-box;
			font-size: 14px;
		}
		button {
			width: 100%;
			padding: 12px;
			background: #007aff;
			color: #fff;
			border: none;
			border-radius: 4px;
			font-size: 16px;
			cursor: pointer;
		}
		button:hover {
			background: #005bb5;
		}
		.error {
			color: #ff3b30;
			margin-bottom: 16px;
			text-align: center;
			font-size: 14px;
		}
	</style>
</head>
<body>
	<div class="login-box">
		<h1>登录</h1>
		{{if .Error}}
		<div class="error">{{.Error}}</div>
		{{end}}
		<form method="POST" action="/login">
			<div class="form-group">
				<label>账号</label>
				<input type="text" name="username" required>
			</div>
			<div class="form-group">
				<label>密码</label>
				<input type="password" name="password" required>
			</div>
			<button type="submit">登录</button>
		</form>
	</div>
</body>
</html>
`))

	tpl = template.Must(template.New("index").Parse(`
<!doctype html>
<html lang="zh-CN">
<head>
	<meta charset="utf-8">
	<meta name="viewport" content="width=device-width, initial-scale=1">
	<title>Kindle 传书</title>
	<style>
		body {
			font-family: -apple-system, BlinkMacSystemFont, "Helvetica Neue", Arial, sans-serif;
			margin: 20px;
			background: #f7f7f7;
			color: #222;
		}
		h1 {
			font-size: 24px;
			margin-bottom: 16px;
		}
		.tabs {
			display: flex;
			flex-wrap: wrap;
			gap: 8px;
		}
		.tab {
			display: inline-block;
			padding: 10px 14px;
			background: #fff;
			border: 1px solid #ccc;
			border-radius: 8px 8px 0 0;
			text-decoration: none;
			color: #222;
			font-size: 15px;
			max-width: 100%;
			overflow: hidden;
			text-overflow: ellipsis;
			white-space: nowrap;
		}
		.tab:hover {
			background: #ececec;
		}
		.panel {
			background: #fff;
			border: 1px solid #ccc;
			padding: 16px;
			margin-top: 12px;
			border-radius: 0 8px 8px 8px;
		}
		.empty {
			padding: 16px;
			background: #fff;
			border: 1px solid #ccc;
			border-radius: 8px;
		}
	</style>
</head>
<body>
	<h1>Kindle 传书</h1>

	{{if .Books}}
	<div class="tabs">
		{{range .Books}}
		<a class="tab" href="/download?name={{.Name}}">{{.Name}}</a>
		{{end}}
	</div>

	<div class="panel">
		<div>点击上面的文件名即可下载。</div>
	</div>
	{{else}}
	<div class="empty">
		<div>暂无可下载的电子书。</div>
	</div>
	{{end}}
</body>
</html>
`))
)

func main() {
	loadConfig()

	if err := os.MkdirAll(appConfig.DocsDir, 0o755); err != nil {
		log.Fatalf("create docs dir failed: %v", err)
	}

	refreshBooks()
	go scanLoop()

	http.HandleFunc("/login", handleLogin)
	http.HandleFunc("/", authMiddleware(handleIndex))
	http.HandleFunc("/download", authMiddleware(handleDownload))

	addr := ":" + appConfig.Port
	log.Printf("server started at http://0.0.0.0%s", addr)
	log.Printf("put .azw3 or .mobi files into ./%s", appConfig.DocsDir)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}

func scanLoop() {
	ticker := time.NewTicker(time.Duration(appConfig.ScanInterval) * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		refreshBooks()
	}
}

func refreshBooks() {
	entries, err := os.ReadDir(appConfig.DocsDir)
	if err != nil {
		log.Printf("scan docs failed: %v", err)
		return
	}

	var books []Book
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if !isSupported(name) {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		books = append(books, Book{
			Name:    name,
			ModTime: info.ModTime(),
			Size:    info.Size(),
		})
	}

	sort.Slice(books, func(i, j int) bool {
		return books[i].Name < books[j].Name
	})

	store.Set(books)
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	data := struct {
		Books []Book
	}{
		Books: store.List(),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tpl.Execute(w, data); err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
		return
	}
}

func handleDownload(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "missing file name", http.StatusBadRequest)
		return
	}

	if filepath.Base(name) != name {
		http.Error(w, "invalid file name", http.StatusBadRequest)
		return
	}

	if !isSupported(name) {
		http.Error(w, "unsupported file type", http.StatusBadRequest)
		return
	}

	fullPath := filepath.Join(appConfig.DocsDir, name)
	info, err := os.Stat(fullPath)
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	http.ServeFile(w, r, fullPath)
}

func isSupported(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".azw3" || ext == ".mobi"
}
