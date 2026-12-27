package manager

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Target struct {
	Root, Version, State, Detail, ID string
	Install, Remove                  bool
	before                           string
	original, patched                []byte
}

func (t *Target) fail(e error) Target {
	t.State = "无法操作"
	t.Detail = e.Error()
	t.Install = false
	t.Remove = false
	return *t
}
func inspect(root string) Target {
	t := Target{Root: root}
	path := asar(root)
	b, e := readFile(path)
	if e != nil {
		return t.fail(e)
	}
	a, e := parse(b)
	if e != nil {
		return t.fail(e)
	}
	t.Version = a.version
	t.before = hash(b)
	t.ID = hash([]byte(root + t.before))
	installed := false
	if mac {
		if exists(macCopy()) {
			v, e := readFile(asar(macCopy()))
			if e != nil {
				return t.fail(e)
			}
			installed = true
			t.ID = hash([]byte(t.ID + hash(v)))
			record, e := readFile(macCopy() + ".ag-ui")
			if e != nil || string(record) != hash(v) {
				return t.fail(errors.New("同名副本不属于本工具或已被修改，已保留"))
			}
			if len(v) > 0 {
				t.Remove = true
			}
		}
	} else {
		record := path + ".ag-ui-" + t.before + ".txt"
		if exists(record) || t.before == legacy {
			source := ""
			backup := ""
			if t.before == legacy {
				source = legacyBase
				backup = path + ".ag-ui-original"
			} else {
				r, e := readFile(record)
				if e != nil {
					return t.fail(e)
				}
				source = string(r)
				if len(source) != 64 || strings.Trim(source, "0123456789abcdef") != "" {
					return t.fail(errors.New("安装记录损坏"))
				}
				backup = path + ".ag-ui-" + source + ".bak"
			}
			b, e = readFile(backup)
			if e != nil || hash(b) != source {
				return t.fail(errors.New("原始备份缺失或校验失败，未覆盖应用"))
			}
			a, e = parse(b)
			if e != nil {
				return t.fail(e)
			}
			if a.version != t.Version {
				return t.fail(errors.New("备份版本不匹配"))
			}
			installed = true
		}
	}
	t.original = b
	t.patched, e = a.patch()
	if e != nil {
		return t.fail(e)
	}
	t.State = "未安装"
	t.Detail = "已通过兼容性检查"
	t.Install = true
	if installed {
		t.State = "已安装"
		t.Remove = true
		t.Detail = "补丁已是当前版本"
		t.Install = false
		if !mac && t.before != hash(t.patched) {
			t.Install = true
			t.State = "可更新"
			t.Detail = "已识别旧补丁，更新会保留原始备份"
		}
		if mac {
			v, _ := readFile(asar(macCopy()))
			if hash(v) != hash(t.patched) {
				t.State = "可更新"
				t.Detail = "请先卸载旧副本，再安装新版"
			}
		}
	}
	return t
}

var errBusy = errors.New("应用仍在运行，请先正常退出")

func apply(t Target, action string) error {
	if action == "install" && !t.Install || action == "remove" && !t.Remove || action != "install" && action != "remove" {
		return errors.New("当前状态不支持此操作")
	}
	root := t.Root
	if mac {
		if busy, e := running(root); e != nil {
			return e
		} else if busy {
			return errBusy
		}
		root = macCopy()
	}
	busy, e := running(root)
	if e != nil {
		return e
	}
	if busy {
		return errBusy
	}
	if mac {
		return applyMac(t, action)
	}
	return applyArchive(t, action)
}
func applyArchive(t Target, action string) error {
	path := asar(t.Root)
	data := t.original
	if action == "install" {
		if e := writeHelper(t.Root); e != nil {
			return e
		}
		source := hash(data)
		if e := keep(path+".ag-ui-"+source+".bak", data); e != nil {
			return e
		}
		data = t.patched
		if e := keep(path+".ag-ui-"+hash(data)+".txt", []byte(source)); e != nil {
			return e
		}
	}
	if e := save(path, data, t.before); e != nil {
		return e
	}
	actual, e := readFile(path)
	if e != nil || hash(actual) != hash(data) {
		return errors.New("安装后校验失败，请保留备份")
	}
	return nil
}
func applyMac(t Target, action string) error {
	dest := macCopy()
	receipt := dest + ".ag-ui"
	if action == "remove" {
		data, e := readFile(asar(dest))
		if e != nil {
			return e
		}
		r, e := readFile(receipt)
		if e != nil || string(r) != hash(data) {
			return errors.New("副本已改变，已停止移除")
		}
		trash := filepath.Join(userHome(), ".Trash", fmt.Sprintf("Antigravity UI-%d.app", time.Now().UnixNano()))
		if e = os.Rename(dest, trash); e != nil {
			return e
		}
		return os.Remove(receipt)
	}
	if exists(dest) {
		return errors.New("目标已存在，未覆盖")
	}
	if e := os.MkdirAll(filepath.Dir(dest), 0755); e != nil {
		return e
	}
	if e := writeHelper(t.Root); e != nil {
		return e
	}
	tmp, e := os.MkdirTemp(filepath.Dir(dest), ".ag-ui-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	cp := filepath.Join(tmp, "Antigravity UI.app")
	if _, e = run("/usr/bin/ditto", t.Root, cp); e != nil {
		return e
	}
	if e = save(asar(cp), t.patched, t.before); e != nil {
		return e
	}
	info := filepath.Join(cp, "Contents", "Info.plist")
	const key = ":ElectronAsarIntegrity:Resources/app.asar:hash"
	if _, e = run("/usr/libexec/PlistBuddy", "-c", "Print "+key, info); e == nil {
		n := binary.LittleEndian.Uint32(t.patched[12:])
		if _, e = run("/usr/libexec/PlistBuddy", "-c", "Set "+key+" "+hash(t.patched[16:16+n]), info); e != nil {
			return e
		}
	}
	if _, e = run("/usr/bin/codesign", "--force", "--sign", "-", "--preserve-metadata=identifier,entitlements", cp); e != nil {
		return e
	}
	if _, e = run("/usr/bin/codesign", "--verify", "--strict", cp); e != nil {
		return e
	}
	data, e := readFile(asar(cp))
	if e != nil || hash(data) != hash(t.patched) {
		return errors.New("副本校验失败")
	}
	if e = keep(receipt, []byte(hash(data))); e != nil {
		return e
	}
	if exists(dest) {
		return errors.New("同名应用已存在")
	}
	return os.Rename(cp, dest)
}
