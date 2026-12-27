package manager

import (
	_ "embed"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

//go:embed patch/desktop.cjs
var desktop string
var managerFile = sync.OnceValues(func() ([]byte, error) {
	exe, e := os.Executable()
	if e != nil {
		return nil, e
	}
	return readFile(exe)
})

func writeHelper(root string) error {
	data, e := managerFile()
	if e != nil {
		return e
	}
	dir := filepath.Dir(asar(root))
	suffix := ".exe"
	if mac {
		dir = filepath.Dir(macCopy())
		suffix = ""
	}
	name := filepath.Join(dir, "AG-UI-"+hash(data)+suffix)
	if e = keep(name, data); e != nil {
		return e
	}
	if mac {
		return os.Chmod(name, 0755)
	}
	return nil
}
func desktopRemove(root string) error {
	if mac {
		if filepath.Clean(root) != macCopy() {
			return errors.New("不是本工具创建的应用副本")
		}
	} else if root == "" || normalize(root) == "" {
		return errors.New("无效的安装目录")
	}
	// The desktop asks for confirmation first. Wait for its normal shutdown.
	for i := 0; i < 30; i++ {
		busy, e := running(root)
		if e != nil {
			return e
		}
		if !busy {
			if mac {
				return applyMac(Target{}, "remove")
			}
			return apply(inspect(root), "remove")
		}
		time.Sleep(time.Second)
	}
	return errors.New("应用仍在运行，已取消卸载")
}
func notifyFailure() {
	if mac {
		run("/usr/bin/osascript", "-e", `display alert "Antigravity UI" message "卸载未完成，请退出应用后使用独立管理器。"`)
	} else {
		ps(`Add-Type -AssemblyName System.Windows.Forms; [System.Windows.Forms.MessageBox]::Show('Uninstall did not finish. Close Antigravity and use the standalone manager.','Antigravity UI')`)
	}
}
