package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

//go:embed image-browser.html
var htmlFS embed.FS

var imageExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true,
	".webp": true, ".bmp": true, ".svg": true, ".avif": true,
	".jfif": true, ".tiff": true, ".tif": true, ".ico": true,
}

type Entry struct {
	Name         string `json:"name"`
	Path         string `json:"path"`
	IsDir        bool   `json:"isDir"`
	Size         int64  `json:"size,omitempty"`
	LastModified int64  `json:"lastModified,omitempty"`
	ImageCount   int    `json:"imageCount,omitempty"`
}

func main() {
	root, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			data, _ := htmlFS.ReadFile("image-browser.html")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(data)
			return
		}
		http.FileServer(http.Dir(root)).ServeHTTP(w, r)
	})

	mux.HandleFunc("/api/list", func(w http.ResponseWriter, r *http.Request) {
		relDir := r.URL.Query().Get("dir")
		absDir := filepath.Join(root, relDir)

		if !strings.HasPrefix(filepath.Clean(absDir), filepath.Clean(root)) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}

		entries, err := os.ReadDir(absDir)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		var result []Entry
		for _, e := range entries {
			name := e.Name()
			if strings.HasPrefix(name, ".") {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}

			entryPath := filepath.Join(relDir, name)
			entryPath = filepath.ToSlash(entryPath)

			if e.IsDir() {
				cnt := countImages(filepath.Join(root, entryPath))
				if cnt > 0 {
					result = append(result, Entry{
						Name:       name,
						Path:       entryPath,
						IsDir:      true,
						ImageCount: cnt,
					})
				}
			} else {
				ext := strings.ToLower(filepath.Ext(name))
				if imageExts[ext] {
					result = append(result, Entry{
						Name:         name,
						Path:         entryPath,
						IsDir:        false,
						Size:         info.Size(),
						LastModified: info.ModTime().UnixMilli(),
					})
				}
			}
		}

		sort.Slice(result, func(i, j int) bool {
			if result[i].IsDir != result[j].IsDir {
				return result[i].IsDir
			}
			return result[i].Name < result[j].Name
		})

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})

	mux.HandleFunc("/api/delete", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			Path string `json:"path"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}

		absPath := filepath.Join(root, req.Path)
		if !strings.HasPrefix(filepath.Clean(absPath), filepath.Clean(root)) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}

		info, err := os.Stat(absPath)
		if err != nil {
			http.Error(w, "file not found", http.StatusNotFound)
			return
		}
		if info.IsDir() {
			http.Error(w, "cannot delete directory", http.StatusBadRequest)
			return
		}

		if err := os.Remove(absPath); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		fmt.Printf("已删除: %s\n", req.Path)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	})

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	addr := listener.Addr().(*net.TCPAddr)
	url := fmt.Sprintf("http://127.0.0.1:%d", addr.Port)

	fmt.Printf("图像浏览器已启动: %s\n", url)
	fmt.Printf("目录: %s\n", root)
	fmt.Println("按 Ctrl+C 退出")

	go func() {
		time.Sleep(200 * time.Millisecond)
		openBrowser(url)
	}()

	if err := http.Serve(listener, mux); err != nil {
		log.Fatal(err)
	}
}

func countImages(dir string) int {
	count := 0
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() {
			ext := strings.ToLower(filepath.Ext(d.Name()))
			if imageExts[ext] {
				count++
			}
		}
		return nil
	})
	return count
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	name := "cmd"
	args := []string{"/c", "start", "", url}
	if _, err := exec.LookPath("xdg-open"); err == nil {
		name = "xdg-open"
		args = []string{url}
	} else if _, err := exec.LookPath("open"); err == nil {
		name = "open"
		args = []string{url}
	}
	cmd = exec.Command(name, args...)
	cmd.Start()
}
