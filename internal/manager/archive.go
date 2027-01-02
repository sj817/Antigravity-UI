package manager

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

//go:embed patch/ui.js
var ui string

const marker = "/* ag-ui:managed-v1 */"
const legacyBase = "8f9bc53c9069bb8d97568f45016224e7e7b937028272543bd6f58c816e7703d2"
const legacy = "0627de4aed70d95991c865f87e13b31464e77674032163bdf99332f3868c33b2"

func hash(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

type obj = map[string]any
type archive struct {
	data    []byte
	index   obj
	base    int
	preload obj
	version string
}

func child(m obj, k string) obj { v, _ := m[k].(obj); return v }
func entry(m obj, path string) obj {
	for _, k := range strings.Split(path, "/") {
		m = child(child(m, "files"), k)
	}
	return m
}
func span(f obj, total int) (int, int, error) {
	start, e := strconv.Atoi(fmt.Sprint(f["offset"]))
	size, e2 := strconv.Atoi(fmt.Sprint(f["size"]))
	if e != nil || e2 != nil || start < 0 || start > total || size < 0 || size > total-start {
		return 0, 0, errors.New("ASAR 文件索引无效")
	}
	return start, start + size, nil
}
func (a *archive) read(f obj) ([]byte, error) {
	i, j, e := span(f, len(a.data)-a.base)
	if e != nil {
		return nil, e
	}
	b := a.data[a.base+i : a.base+j]
	if x := child(f, "integrity"); x != nil && (x["algorithm"] != "SHA256" || x["hash"] != hash(b)) {
		return nil, errors.New("ASAR 内容校验失败")
	}
	return b, nil
}
func parse(b []byte) (*archive, error) {
	if len(b) < 16 {
		return nil, errors.New("无效的应用包")
	}
	u := binary.LittleEndian
	base := 8 + int(u.Uint32(b[4:]))
	end := 16 + int(u.Uint32(b[12:]))
	if base < end || base > len(b) || u.Uint32(b) != 4 || int(u.Uint32(b[8:])) != base-12 {
		return nil, errors.New("不支持的 ASAR 头部")
	}
	a := &archive{data: b, base: base}
	dec := json.NewDecoder(bytes.NewReader(b[16:end]))
	dec.UseNumber()
	if e := dec.Decode(&a.index); e != nil {
		return nil, e
	}
	pkg, e := a.read(entry(a.index, "package.json"))
	if e != nil {
		return nil, e
	}
	var info struct{ Name, Version, Main string }
	if json.Unmarshal(pkg, &info) != nil || !strings.EqualFold(info.Name, "antigravity") || info.Version == "" || info.Main != "dist/main.js" {
		return nil, errors.New("不是受支持的 Antigravity 桌面版")
	}
	a.version = info.Version
	a.preload = entry(a.index, "dist/preload.js")
	if _, e = a.read(entry(a.index, "dist/main.js")); e != nil {
		return nil, e
	}
	_, e = a.read(a.preload)
	return a, e
}
func (a *archive) verify() error {
	var walk func(obj) error
	walk = func(m obj) error {
		for _, v := range child(m, "files") {
			f, ok := v.(obj)
			if !ok {
				return errors.New("未知 ASAR 索引")
			}
			if f["files"] != nil {
				if e := walk(f); e != nil {
					return e
				}
			} else if f["offset"] != nil {
				if _, e := a.read(f); e != nil {
					return e
				}
			}
		}
		return nil
	}
	return walk(a.index)
}
func (a *archive) isPatched() bool {
	old, e := a.read(a.preload)
	return e == nil && (bytes.Contains(old, []byte("function agUi(")) || bytes.Contains(old, []byte(marker)))
}
func (a *archive) patch() ([]byte, error) {
	old, e := a.read(a.preload)
	if e != nil {
		return nil, e
	}
	for _, anchor := range []string{"const isRemoteWindow", "electron_1.contextBridge.exposeInMainWorld('electronNative'", "revealInFilePicker:", "openExternal:", "showContextMenu:"} {
		if !bytes.Contains(old, []byte(anchor)) {
			return nil, errors.New("预加载接口变化，已停止以保护原版")
		}
	}
	if a.isPatched() {
		return nil, errors.New("已有补丁，未找到可验证的原版备份")
	}
	if e = a.verify(); e != nil {
		return nil, e
	}
	preloadHook := "\n;" + marker + "\nif(!isRemoteWindow && process.isMainFrame && location.hostname==='127.0.0.1'){\n const syncGuard=mode=>electron_1.ipcRenderer.invoke('ag-ui:guard',mode).then(s=>{if(!s?.label)return;document.documentElement.dataset.aguGuard=s.label;const b=document.querySelector('[data-testid=settings-sidebar] #agu-guard b');if(b)b.textContent=s.label}).catch(()=>{});\n window.addEventListener('click',e=>{if(!e.isTrusted)return;if(e.target?.closest?.('[data-testid=settings-sidebar] #agu-guard')){e.preventDefault();e.stopImmediatePropagation();void syncGuard('cycle')}else if(e.target?.closest?.('[data-testid=settings-sidebar] #agu-remove')){e.preventDefault();e.stopImmediatePropagation();void electron_1.ipcRenderer.invoke('ag-ui:remove')}},true);\n window.addEventListener('DOMContentLoaded',()=>{void syncGuard('status');try{electron_1.contextBridge.executeInMainWorld({func: " + ui + " });}catch(error){console.warn('AG UI',error)}},{once:true})\n}\n"
	code := append(bytes.Clone(old), []byte(preloadHook)...)
	mainEntry := entry(a.index, "dist/main.js")
	mainCode, e := a.read(mainEntry)
	if e != nil {
		return nil, e
	}
	binaryFile, e := managerFile()
	if e != nil {
		return nil, e
	}
	mainCode = append(bytes.Clone(mainCode), []byte("\n"+strings.ReplaceAll(desktop, "__AG_MANAGER_SHA256__", hash(binaryFile)))...)
	payload := bytes.Clone(a.data[a.base:])
	add := func(f obj, code []byte) error {

		integrity := child(f, "integrity")
		if integrity == nil {
			return errors.New("主进程或预加载文件缺少完整性信息")
		}
		block, e := strconv.Atoi(fmt.Sprint(integrity["blockSize"]))
		if e != nil || block < 1024 {
			return errors.New("不支持的完整性分块")
		}
		var blocks []string
		for i := 0; i < len(code); i += block {
			blocks = append(blocks, hash(code[i:min(i+block, len(code))]))
		}
		integrity["blocks"] = blocks
		integrity["hash"] = hash(code)
		// Append a new entry payload, retaining the original offsets and unpacked metadata.
		f["offset"] = strconv.Itoa(len(payload))
		f["size"] = len(code)

		payload = append(payload, code...)
		return nil
	}
	if e = add(a.preload, code); e != nil {
		return nil, e
	}
	if e = add(mainEntry, mainCode); e != nil {
		return nil, e
	}
	index, e := json.Marshal(a.index)
	if e != nil {
		return nil, e
	}
	size := 16 + (len(index)+3)/4*4
	out := make([]byte, size, size+len(payload))
	for i, v := range []int{4, size - 8, size - 12, len(index)} {
		binary.LittleEndian.PutUint32(out[4*i:], uint32(v))
	}
	copy(out[16:], index)
	out = append(out, payload...)
	check, e := parse(out)
	if e != nil {
		return nil, e
	}
	return out, check.verify()
}
func readFile(path string) ([]byte, error) {
	st, e := os.Lstat(path)
	if e != nil {
		return nil, e
	}
	if !st.Mode().IsRegular() || st.Size() > 512<<20 {
		return nil, errors.New("只支持本地常规文件，大小上限 512 MB")
	}
	return os.ReadFile(path)
}
func save(path string, data []byte, previous string) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".ag-ui-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(data); e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	b, e := readFile(f.Name())
	if e != nil || !bytes.Equal(b, data) {
		return errors.New("写入校验失败")
	}
	if previous == "" {
		return os.Link(f.Name(), path)
	}
	current, e := readFile(path)
	if e != nil || hash(current) != previous {
		return errors.New("应用已发生变化，请重新扫描")
	}
	if st, e := os.Stat(path); e == nil {
		if e = os.Chmod(f.Name(), st.Mode().Perm()); e != nil {
			return e
		}
	}
	return os.Rename(f.Name(), path)
}
func keep(path string, b []byte) error {
	old, e := readFile(path)
	if os.IsNotExist(e) {
		return save(path, b, "")
	}
	if e != nil || !bytes.Equal(old, b) {
		return errors.New("备份或安装记录冲突，请检查 " + path)
	}
	return nil
}
