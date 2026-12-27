package manager

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

//go:embed web/index.html
var page string

//go:embed patch/Lucide-LICENSE.txt
var license string

type manager struct {
	sync.Mutex
	origin, key, manual string
	roots               map[string]string
	done                chan struct{}
}

func open(url string) error {
	if mac {
		return exec.Command("/usr/bin/open", url).Start()
	}
	return exec.Command(os.Getenv("SystemRoot")+"\\System32\\rundll32.exe", "url.dll,FileProtocolHandler", url).Start()
}
func (m *manager) scan() []Target {
	m.roots = map[string]string{}
	out := []Target{}
	for _, root := range discover(m.manual) {
		t := inspect(root)
		m.roots[t.ID] = root
		t.patched = nil
		t.original = nil
		out = append(out, t)
	}
	return out
}
func (m *manager) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'nonce-"+m.key+"'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'")
	if "http://"+r.Host != m.origin {
		http.Error(w, "Invalid host", 403)
		return
	}
	if r.Method == "GET" && r.URL.Path == "/" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, strings.ReplaceAll(page, "NONCE_VALUE", m.key))
		return
	}
	if r.Method != "POST" || r.URL.Path != "/api" || r.Header.Get("Origin") != m.origin || r.Header.Get("X-AG-UI") != m.key {
		http.Error(w, "Forbidden", 403)
		return
	}
	var req struct{ Action, ID string }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req) != nil {
		http.Error(w, "Bad request", 400)
		return
	}
	m.Lock()
	defer m.Unlock()
	response := obj{"mac": mac}
	var err error
	switch req.Action {
	case "close":
		select {
		case m.done <- struct{}{}:
		default:
		}
	case "license":
		response["license"] = license
	case "scan":
		response["apps"] = m.scan()
	case "pick":
		var path string
		path, err = choose()
		if err == nil && path != "" {
			if normalize(path) == "" {
				err = errors.New("未找到 Antigravity 桌面应用包")
			} else {
				m.manual = path
				response["apps"] = m.scan()
			}
		}
	case "install", "remove":
		root, ok := m.roots[req.ID]
		if !ok {
			err = errors.New("请重新扫描")
		} else {
			t := inspect(root)
			if t.ID != req.ID {
				err = errors.New("应用状态已变化，请重新扫描")
			} else {
				err = apply(t, req.Action)
			}
			if err == nil {
				response["apps"] = m.scan()
			}
		}
	default:
		err = errors.New("未知操作")
	}
	if err != nil {
		response["error"] = err.Error()
		response["busy"] = errors.Is(err, errBusy)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Run starts the manager or executes the requested CLI action.
func Run() {
	dir := flag.String("app", "", "Antigravity 安装目录或应用包")
	action := flag.String("action", "gui", "gui / scan / install / remove")
	headless := flag.Bool("no-open", false, "不自动打开浏览器")
	flag.Parse()
	if *action == "desktop-remove" {
		if e := desktopRemove(*dir); e != nil {
			notifyFailure()
			os.Exit(1)
		}
		return
	}
	key := make([]byte, 24)
	if _, e := rand.Read(key); e != nil {
		panic(e)
	}
	m := &manager{manual: *dir, key: hex.EncodeToString(key), done: make(chan struct{}, 1)}
	if *dir != "" && normalize(*dir) == "" {
		fmt.Fprintln(os.Stderr, "应用路径无效")
		os.Exit(1)
	}
	if *action != "gui" {
		if *action == "scan" {
			json.NewEncoder(os.Stdout).Encode(m.scan())
			return
		}
		root := normalize(*dir)
		if root == "" {
			fmt.Fprintln(os.Stderr, "请用 -app 指定安装目录")
			os.Exit(1)
		}
		if e := apply(inspect(root), *action); e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
		fmt.Println(inspect(root).State)
		return
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		panic(e)
	}
	m.origin = "http://" + ln.Addr().String()
	srv := &http.Server{Handler: m, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	go srv.Serve(ln)
	fmt.Println(m.origin)
	if !*headless {
		if e = open(m.origin); e != nil {
			fmt.Fprintln(os.Stderr, e)
		}
	}
	select {
	case <-m.done:
		time.Sleep(300 * time.Millisecond)
	case <-time.After(30 * time.Minute):
	}
	m.Lock()
	defer m.Unlock()
	srv.Close()
}
