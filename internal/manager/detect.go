package manager

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const mac = runtime.GOOS == "darwin"

func exists(p string) bool { _, e := os.Stat(p); return e == nil }
func run(bin string, args ...string) (string, error) {
	c := exec.Command(bin, args...)
	hide(c)
	b, e := c.Output()
	if e != nil {
		if er, ok := e.(*exec.ExitError); ok && len(er.Stderr) > 0 {
			return "", errors.New(strings.TrimSpace(string(er.Stderr)))
		}
		return "", e
	}
	return strings.TrimSpace(string(b)), nil
}
func ps(script string) (string, error) {
	return run(filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-STA", "-Command", "[Console]::OutputEncoding=[Text.UTF8Encoding]::new();"+script)
}

const registry = `
$roots=@('HKCU:\Software','HKLM:\Software','HKLM:\Software\WOW6432Node','HKCU:\Software\WOW6432Node')
$paths=foreach($root in $roots){
 $p="$root\Microsoft\Windows\CurrentVersion"
 (Get-ItemProperty -LiteralPath "$p\App Paths\Antigravity.exe" -ErrorAction SilentlyContinue).'(default)'
 Get-ItemProperty "$p\Uninstall\*" -ErrorAction SilentlyContinue | Where-Object {$_.DisplayName -match '^(Google )?Antigravity( \d| \(User\)|$)'} | ForEach-Object {
   $_.InstallLocation
   $_.DisplayIcon -replace ',\s*-?\d+$',''
   if($_.UninstallString -match '^"([^"]+\.exe)"'){Split-Path -Parent $Matches[1]}
 }
}
ConvertTo-Json -Compress -InputObject @($paths | Where-Object {$_} | Sort-Object -Unique)`

func userHome() string { v, _ := os.UserHomeDir(); return v }
func macCopy() string  { return filepath.Join(userHome(), "Applications", "Antigravity UI.app") }
func asar(root string) string {
	if mac {
		return filepath.Join(root, "Contents", "Resources", "app.asar")
	}
	return filepath.Join(root, "resources", "app.asar")
}
func normalize(p string) string {
	p = strings.Trim(strings.TrimSpace(p), "\"")
	if !filepath.IsAbs(p) {
		return ""
	}
	p = filepath.Clean(p)
	if strings.EqualFold(filepath.Base(p), "app.asar") {
		p = filepath.Dir(filepath.Dir(p))
		if mac {
			p = filepath.Dir(p)
		}
	} else if strings.EqualFold(filepath.Ext(p), ".exe") {
		p = filepath.Dir(p)
	}
	if v, e := filepath.EvalSymlinks(p); e == nil {
		p = v
	} else {
		return ""
	}
	if !exists(asar(p)) {
		return ""
	}
	if mac {
		if !strings.HasSuffix(p, ".app") || !exists(filepath.Join(p, "Contents", "Info.plist")) || p == macCopy() {
			return ""
		}
	} else if !exists(filepath.Join(p, "Antigravity.exe")) {
		return ""
	}
	return p
}
func discover(manual string) []string {
	var candidates []string
	if manual != "" {
		candidates = append(candidates, manual)
	}
	if mac {
		candidates = append(candidates, "/Applications/Antigravity.app", filepath.Join(userHome(), "Applications", "Antigravity.app"))
		if s, e := run("/usr/bin/mdfind", "kMDItemFSName == 'Antigravity.app'c"); e == nil {
			candidates = append(candidates, strings.Split(s, "\n")...)
		}
	} else {
		if s, e := ps(registry); e == nil {
			var paths []string
			if json.Unmarshal([]byte(s), &paths) == nil {
				candidates = append(candidates, paths...)
			}
		}
		for _, base := range []string{filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs"), os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramW6432")} {
			if base != "" {
				candidates = append(candidates, filepath.Join(base, "Antigravity"), filepath.Join(base, "Google", "Antigravity"))
			}
		}
		if exe, e := exec.LookPath("Antigravity.exe"); e == nil {
			candidates = append(candidates, exe)
		}
	}
	seen := map[string]bool{}
	out := []string{}
	for _, p := range candidates {
		p = normalize(p)
		k := strings.ToLower(p)
		if p != "" && !seen[k] {
			seen[k] = true
			out = append(out, p)
		}
	}
	return out
}
func choose() (string, error) {
	if mac {
		return run("/usr/bin/osascript", "-e", `try
return POSIX path of (choose file of type {"com.apple.application-bundle"} with prompt "选择 Antigravity.app")
on error number -128
return ""
end try`)
	}
	return ps(`Add-Type -AssemblyName System.Windows.Forms;$d=[System.Windows.Forms.OpenFileDialog]::new();$d.Filter='Antigravity|Antigravity.exe';if($d.ShowDialog() -eq 'OK'){$d.FileName}`)
}
func running(root string) (bool, error) {
	if mac {
		s, e := run("/bin/ps", "-ax", "-o", "comm=")
		return strings.Contains(s, root+"/Contents/"), e
	}
	s, e := ps(`@(Get-Process -Name Antigravity -ErrorAction SilentlyContinue) | ForEach-Object { if($_.Path){$_.Path}else{'?'} };exit 0`)
	if e != nil {
		return false, e
	}
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "?" || strings.EqualFold(line, filepath.Join(root, "Antigravity.exe")) {
			return true, nil
		}
	}
	return false, nil
}
